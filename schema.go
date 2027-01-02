package ioedb

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"io"
	"math"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const MaxDocumentBytes = 65536
const maxDepth = 16
const maxElements = 1024
const timeLayout = "2006-01-02T15:04:05.000000Z"

// Presence preserves missing, null and a present zero independently.
// Use it for optional nullable fields; ordinary pointers are deliberately rejected.
type Presence[T any] struct {
	Present, Null bool
	Value         T
}

func (Presence[T]) presenceMarker() {}

var presenceType = reflect.TypeFor[interface{ presenceMarker() }]()
var timeType = reflect.TypeFor[time.Time]()
var durationType = reflect.TypeFor[time.Duration]()

// FieldOptions declares policies independently of Go zero values and omitempty.
// Length uses UTF-8 bytes, decoded bytes or container element count.
// Default must be a static typed value; nil means no default.
type FieldOptions struct {
	// ProtectedPurpose requires Protected[T]; plaintext defaults are forbidden.
	ProtectedPurpose              string
	Wire                          string
	Capabilities                  CodecCapabilities
	Required, Nullable, Immutable bool
	Min, Max                      *int64
	MinFloat, MaxFloat            *float64
	MinLength, MaxLength          int
	Enum                          []string
	Default                       any
	Description                   string
	Codec                         string
	CodecVersion                  uint32
	Parameters                    string
	// Unsupported declarations are rejected, never treated as hints.
	Pattern, StrongReference string
}

// Schema is an immutable model/descriptor pair. Its zero value is invalid.
type Schema[T any] struct {
	desc  descriptor
	model reflect.Type
}

// SchemaBuilder derives shape from explicit JSON tags and separately adds policy.
type SchemaBuilder[T any] struct {
	version                uint32
	options                map[string]FieldOptions
	err                    error
	description, validator string
	validatorVersion       uint32
}

// NewSchema starts a strict object schema. Version must be positive.
func NewSchema[T any](version uint32) *SchemaBuilder[T] {
	return &SchemaBuilder[T]{version: version, options: map[string]FieldOptions{}}
}

// Field declares a bounded canonical dot path. Duplicate declarations are errors.
func (b *SchemaBuilder[T]) Field(path string, o FieldOptions) *SchemaBuilder[T] {
	if _, ok := b.options[path]; ok {
		b.err = rejection("EDB_SCHEMA_INVALID")
	}
	b.options[path] = o
	return b
}

// Describe sets nonstructural schema documentation.
func (b *SchemaBuilder[T]) Describe(s string) *SchemaBuilder[T] { b.description = s; return b }

// Validator binds a pure document validator by stable name/version, not function identity.
func (b *SchemaBuilder[T]) Validator(name string, version uint32) *SchemaBuilder[T] {
	b.validator = name
	b.validatorVersion = version
	return b
}

// Build compiles and freezes the shape and all supplied static field options.
func (b *SchemaBuilder[T]) Build() (Schema[T], error) {
	var zero Schema[T]
	if b.err != nil {
		return zero, b.err
	}
	t := reflect.TypeFor[T]()
	if b.version == 0 || t.Kind() != reflect.Struct || t == timeType || !descriptionOK(b.description) || ((b.validator == "") != (b.validatorVersion == 0)) || b.validator != "" && !validKey(b.validator) {
		return zero, rejection("EDB_SCHEMA_INVALID")
	}
	used := map[string]bool{}
	fields, e := compileObject(t, "", b.options, used, map[reflect.Type]bool{}, 0)
	if e != nil {
		return zero, e
	}
	if len(used) != len(b.options) {
		return zero, rejection("EDB_SCHEMA_INVALID")
	}
	return Schema[T]{descriptor{TTL: TTLPolicy{Mode: "Optional", Version: 1}, Version: b.version, Fields: fields, Description: b.description, Validator: b.validator, ValidatorVersion: b.validatorVersion}, t}, nil
}

// Manifest declares one schema-bound collection; Compose combines explicit modules.
func (s Schema[T]) Manifest(namespace, name string) (Manifest, error) {
	if s.model == nil {
		return Manifest{}, rejection("EDB_SCHEMA_INVALID")
	}
	return Compose(Manifest{collections: []collectionDef{{Namespace: namespace, Name: name, Schema: s.desc, model: s.model}}})
}

// WithDescriptions returns a detached manifest copy with bounded catalog documentation.
func (m Manifest) WithDescriptions(namespace, collection string) (Manifest, error) {
	out := Manifest{collections: append([]collectionDef(nil), m.collections...)}
	for i := range out.collections {
		out.collections[i].NamespaceDescription = namespace
		out.collections[i].Description = collection
	}
	return Compose(out)
}

func isPresence(t reflect.Type) bool { return t.Kind() == reflect.Struct && t.Implements(presenceType) }
func unwrapPresence(t reflect.Type) reflect.Type {
	if isPresence(t) {
		f, _ := t.FieldByName("Value")
		return f.Type
	}
	return t
}
func fieldName(f reflect.StructField) (string, bool, error) {
	tag, ok := f.Tag.Lookup("json")
	if !ok || f.Anonymous || f.PkgPath != "" {
		return "", false, rejection("EDB_SCHEMA_INVALID")
	}
	parts := strings.Split(tag, ",")
	if parts[0] == "-" {
		if len(parts) != 1 {
			return "", false, rejection("EDB_SCHEMA_INVALID")
		}
		return "", true, nil
	}
	if !validKey(parts[0]) || len(parts) > 2 || len(parts) == 2 && parts[1] != "omitempty" {
		return "", false, rejection("EDB_SCHEMA_INVALID")
	}
	return parts[0], false, nil
}
func compileObject(t reflect.Type, prefix string, options map[string]FieldOptions, used map[string]bool, stack map[reflect.Type]bool, depth int) ([]fieldDescriptor, error) {
	if depth > maxDepth || stack[t] {
		return nil, rejection("EDB_SCHEMA_INVALID")
	}
	stack[t] = true
	defer delete(stack, t)
	var fields []fieldDescriptor
	names := map[string]bool{}
	for i := 0; i < t.NumField(); i++ {
		sf := t.Field(i)
		name, skip, e := fieldName(sf)
		if e != nil {
			return nil, e
		}
		if skip {
			continue
		}
		if names[name] {
			return nil, rejection("EDB_SCHEMA_INVALID")
		}
		names[name] = true
		path := name
		if prefix != "" {
			path = prefix + "." + name
		}
		if len(path) > 512 {
			return nil, rejection("EDB_SCHEMA_INVALID")
		}
		o, declared := options[path]
		if o.Immutable && (strings.Contains(path, "[]") || strings.Contains(path, "{}")) {
			return nil, rejection("EDB_SCHEMA_IMMUTABLE_PATH")
		}
		if declared {
			used[path] = true
		}
		if o.Pattern != "" || o.StrongReference != "" || !descriptionOK(o.Description) || o.MinLength < 0 || o.MaxLength < 0 || o.MinLength > o.MaxLength && o.MaxLength != 0 {
			return nil, rejection("EDB_SCHEMA_INVALID")
		}
		f, e := compileType(unwrapPresence(sf.Type), path, options, used, stack, depth+1, o)
		if e != nil {
			return nil, e
		}
		f.Required = o.Required
		f.Nullable = o.Nullable
		f.Immutable = o.Immutable
		f.Description = o.Description
		f.Min = copyInt(o.Min)
		f.Max = copyInt(o.Max)
		f.MinFloat = copyFloat(o.MinFloat)
		f.MaxFloat = copyFloat(o.MaxFloat)
		f.MinLength = o.MinLength
		f.MaxLength = o.MaxLength
		f.Enum = append([]string(nil), o.Enum...)
		sort.Strings(f.Enum)
		if sf.Type.Kind() == reflect.Pointer || !isPresence(sf.Type) && (!o.Required || o.Nullable) {
			return nil, rejection("EDB_SCHEMA_PRESENCE_REQUIRED")
		}
		if f.Min != nil && f.Max != nil && *f.Min > *f.Max || f.MinFloat != nil && (!finite(*f.MinFloat) || f.MaxFloat != nil && *f.MinFloat > *f.MaxFloat) || f.MaxFloat != nil && !finite(*f.MaxFloat) {
			return nil, rejection("EDB_SCHEMA_INVALID")
		}
		policyKind := f.Kind
		if f.Kind == "protected" {
			policyKind = f.Protection.Logical.Kind
		}
		if (f.Min != nil || f.Max != nil) && policyKind != "int" && policyKind != "uint" && policyKind != "duration" || (f.MinFloat != nil || f.MaxFloat != nil) && policyKind != "float" || len(f.Enum) > 0 && policyKind != "string" {
			return nil, rejection("EDB_SCHEMA_INVALID")
		}
		for j, x := range f.Enum {
			if !utf8.ValidString(x) || j > 0 && f.Enum[j-1] == x {
				return nil, rejection("EDB_SCHEMA_INVALID")
			}
		}
		if o.Default != nil {
			if reflect.TypeOf(o.Default) != unwrapPresence(sf.Type) {
				return nil, rejection("EDB_SCHEMA_INVALID")
			}
			v, e := encodeValue(reflect.ValueOf(o.Default), f)
			if e != nil {
				return nil, e
			}
			if e = validateValue(v, f, false); e != nil {
				return nil, e
			}
			f.Default, e = json.Marshal(v)
			if e != nil {
				return nil, rejection("EDB_SCHEMA_INVALID")
			}
		}
		if f.Kind == "protected" {
			logical := f.Protection.Logical
			logical.Min = f.Min
			logical.Max = f.Max
			logical.MinFloat = f.MinFloat
			logical.MaxFloat = f.MaxFloat
			logical.MinLength = f.MinLength
			logical.MaxLength = f.MaxLength
			logical.Enum = append([]string(nil), f.Enum...)
			spec := *f.Protection
			spec.Logical = logical
			f.Protection = &spec
		}
		fields = append(fields, f)
	}
	if len(fields) == 0 || len(fields) > 128 {
		return nil, rejection("EDB_SCHEMA_INVALID")
	}
	sort.Slice(fields, func(i, j int) bool { return fields[i].Path < fields[j].Path })
	return fields, nil
}
func copyInt(p *int64) *int64 {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}
func copyFloat(p *float64) *float64 {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}
func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
func compileType(t reflect.Type, path string, opts map[string]FieldOptions, used map[string]bool, stack map[reflect.Type]bool, depth int, o FieldOptions) (fieldDescriptor, error) {
	f := fieldDescriptor{Path: path}
	if t.Implements(protectedType) {
		if !validKey(o.ProtectedPurpose) || strings.ContainsAny(path, "[]{}") || o.Default != nil {
			return f, rejection("EDB_PROTECTED_SCHEMA")
		}
		logicalType := reflect.Zero(t).Interface().(protectedValue).protectedLogical()
		logicalOptions := o
		logicalOptions.ProtectedPurpose = ""
		logical, e := compileType(logicalType, path, opts, used, stack, depth+1, logicalOptions)
		if e != nil {
			return f, e
		}
		var nested bool
		_ = visitFields([]fieldDescriptor{logical}, func(x fieldDescriptor) error {
			if x.Kind == "protected" || len(x.Default) > 0 {
				nested = true
			}
			return nil
		})
		if nested {
			return f, rejection("EDB_PROTECTED_SCHEMA")
		}
		f.Kind = "protected"
		f.Protection = &protectedSpec{1, "AES-256-GCM", o.ProtectedPurpose, logical}
		return f, nil
	}
	if o.ProtectedPurpose != "" {
		return f, rejection("EDB_PROTECTED_SCHEMA")
	}
	if depth > maxDepth {
		return f, rejection("EDB_SCHEMA_INVALID")
	}
	if o.Codec != "" {
		if !validKey(o.Codec) || o.CodecVersion == 0 || len(o.Parameters) > 4096 {
			return f, rejection("EDB_SCHEMA_INVALID")
		}
		f.Kind = "custom"
		if !wireSupported(o.Wire) {
			return f, rejection("EDB_CODEC_INVALID")
		}
		f.Wire = o.Wire
		f.Capabilities = o.Capabilities
		f.Codec = o.Codec
		f.CodecVersion = o.CodecVersion
		f.Parameters = o.Parameters
		return f, nil
	}
	if o.CodecVersion != 0 || o.Parameters != "" || o.Wire != "" || o.Capabilities != (CodecCapabilities{}) {
		return f, rejection("EDB_SCHEMA_INVALID")
	}
	if t == timeType {
		f.Kind = "time"
		return f, nil
	}
	if t == durationType {
		f.Kind = "duration"
		f.Bits = 64
		return f, nil
	}
	if t.Kind() == reflect.Array && t.Len() == 16 && t.Implements(reflect.TypeFor[interface {
		Valid() bool
		MarshalText() ([]byte, error)
	}]()) {
		f.Kind = "uuid"
		return f, nil
	}
	switch t.Kind() {
	case reflect.String:
		f.Kind = "string"
	case reflect.Bool:
		f.Kind = "bool"
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		f.Kind = "int"
		f.Bits = t.Bits()
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		f.Kind = "uint"
		f.Bits = t.Bits()
	case reflect.Float32, reflect.Float64:
		f.Kind = "float"
		f.Bits = t.Bits()
	case reflect.Struct:
		f.Kind = "object"
		var e error
		f.Children, e = compileObject(t, path, opts, used, stack, depth)
		return f, e
	case reflect.Slice:
		if t.Elem().Kind() == reflect.Uint8 && t.Elem() == reflect.TypeFor[byte]() {
			f.Kind = "bytes"
			break
		}
		f.Kind = "array"
		child, e := compileType(t.Elem(), path+"[]", opts, used, stack, depth+1, FieldOptions{})
		if e != nil {
			return f, e
		}
		f.Children = []fieldDescriptor{child}
	case reflect.Map:
		if t.Key().Kind() != reflect.String {
			return f, rejection("EDB_SCHEMA_INVALID")
		}
		f.Kind = "map"
		child, e := compileType(t.Elem(), path+"{}", opts, used, stack, depth+1, FieldOptions{})
		if e != nil {
			return f, e
		}
		f.Children = []fieldDescriptor{child}
	default:
		return f, rejection("EDB_SCHEMA_UNSUPPORTED_TYPE")
	}
	return f, nil
}
func leaf(path string) string {
	p := strings.LastIndex(path, ".")
	if p >= 0 {
		return path[p+1:]
	}
	return path
}
func findField(fields []fieldDescriptor, name string) (fieldDescriptor, bool) {
	for _, f := range fields {
		if leaf(f.Path) == name {
			return f, true
		}
	}
	return fieldDescriptor{}, false
}

func encodeObject(v reflect.Value, fields []fieldDescriptor) (map[string]any, error) {
	out := map[string]any{}
	for i := 0; i < v.NumField(); i++ {
		name, skip, e := fieldName(v.Type().Field(i))
		if e != nil {
			return nil, e
		}
		if skip {
			continue
		}
		f, ok := findField(fields, name)
		if !ok {
			return nil, rejection("EDB_SCHEMA_INVALID")
		}
		fv := v.Field(i)
		if isPresence(fv.Type()) {
			if !fv.FieldByName("Present").Bool() {
				continue
			}
			if fv.FieldByName("Null").Bool() {
				out[name] = nil
				continue
			}
			fv = fv.FieldByName("Value")
		}
		x, e := encodeValue(fv, f)
		if e != nil {
			return nil, e
		}
		out[name] = x
	}
	return out, nil
}
func encodeValue(v reflect.Value, f fieldDescriptor) (any, error) {
	if f.Kind == "protected" {
		p, ok := v.Interface().(protectedValue)
		if !ok {
			return nil, rejection("EDB_PROTECTED_INPUT")
		}
		wire := p.protectedWire()
		if _, e := protectedEnvelope(wire); e != nil {
			return nil, e
		}
		return wire, nil
	}

	switch f.Kind {
	case "custom":
		if f.runtime == nil {
			return nil, rejection("EDB_CODEC_UNAVAILABLE")
		}
		return f.runtime.encode(v)
	case "time":
		t := v.Interface().(time.Time)
		if t.Year() < 1 || t.Year() > 9999 || t.Nanosecond()%1000 != 0 {
			return nil, rejection("EDB_VALIDATION_FAILED")
		}
		return t.UTC().Format(timeLayout), nil
	case "uuid":
		b, e := v.Interface().(interface{ MarshalText() ([]byte, error) }).MarshalText()
		if e != nil {
			return nil, rejection("EDB_VALIDATION_FAILED")
		}
		return string(b), nil
	case "string":
		if len(v.String()) > MaxDocumentBytes || !utf8.ValidString(v.String()) {
			return nil, rejection("EDB_VALIDATION_FAILED")
		}
		return v.String(), nil
	case "bool":
		return v.Bool(), nil
	case "int", "duration":
		return json.Number(strconv.FormatInt(v.Int(), 10)), nil
	case "uint":
		if v.Uint() > math.MaxInt64 {
			return nil, rejection("EDB_VALIDATION_FAILED")
		}
		return json.Number(strconv.FormatUint(v.Uint(), 10)), nil
	case "float":
		if !finite(v.Float()) {
			return nil, rejection("EDB_VALIDATION_FAILED")
		}
		return json.Number(strconv.FormatFloat(v.Float(), 'g', -1, v.Type().Bits())), nil
	case "bytes":
		if v.Len() > MaxDocumentBytes/2 {
			return nil, rejection("EDB_LIMIT")
		}
		if v.IsNil() {
			return nil, nil
		}
		return base64.StdEncoding.EncodeToString(v.Bytes()), nil
	case "object":
		return encodeObject(v, f.Children)
	case "array":
		if v.IsNil() {
			return nil, nil
		}
		if v.Len() > maxElements {
			return nil, rejection("EDB_LIMIT")
		}
		out := make([]any, v.Len())
		for i := range out {
			a, e := encodeValue(v.Index(i), f.Children[0])
			if e != nil {
				return nil, e
			}
			out[i] = a
		}
		return out, nil
	case "map":
		if v.IsNil() {
			return nil, nil
		}
		if v.Len() > maxElements {
			return nil, rejection("EDB_LIMIT")
		}
		out := map[string]any{}
		iter := v.MapRange()
		for iter.Next() {
			key := iter.Key().String()
			if !utf8.ValidString(key) || len(key) > 512 {
				return nil, rejection("EDB_VALIDATION_FAILED")
			}
			a, e := encodeValue(iter.Value(), f.Children[0])
			if e != nil {
				return nil, e
			}
			out[key] = a
		}
		return out, nil
	}
	return nil, rejection("EDB_VALIDATION_FAILED")
}
func strictJSON(raw []byte) (any, error) {
	if len(raw) > MaxDocumentBytes || !utf8.Valid(raw) {
		return nil, rejection("EDB_LIMIT")
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	v, e := parseJSON(dec, 0)
	if e != nil {
		return nil, rejection("EDB_VALIDATION_FAILED")
	}
	if _, e = dec.Token(); e != io.EOF {
		return nil, rejection("EDB_VALIDATION_FAILED")
	}
	return v, nil
}
func parseJSON(d *json.Decoder, depth int) (any, error) {
	if depth > maxDepth {
		return nil, rejection("EDB_LIMIT")
	}
	tok, e := d.Token()
	if e != nil {
		return nil, e
	}
	switch x := tok.(type) {
	case json.Delim:
		switch x {
		case '{':
			m := map[string]any{}
			for d.More() {
				key, e := d.Token()
				if e != nil {
					return nil, e
				}
				k, ok := key.(string)
				if !ok {
					return nil, rejection("EDB_VALIDATION_FAILED")
				}
				if _, ok = m[k]; ok || len(m) >= maxElements {
					return nil, rejection("EDB_VALIDATION_FAILED")
				}
				v, e := parseJSON(d, depth+1)
				if e != nil {
					return nil, e
				}
				m[k] = v
			}
			end, e := d.Token()
			if e != nil || end != json.Delim('}') {
				return nil, rejection("EDB_VALIDATION_FAILED")
			}
			return m, nil
		case '[':
			var a []any
			for d.More() {
				if len(a) >= maxElements {
					return nil, rejection("EDB_LIMIT")
				}
				v, e := parseJSON(d, depth+1)
				if e != nil {
					return nil, e
				}
				a = append(a, v)
			}
			end, e := d.Token()
			if e != nil || end != json.Delim(']') {
				return nil, rejection("EDB_VALIDATION_FAILED")
			}
			if a == nil {
				a = []any{}
			}
			return a, nil
		}
		return nil, rejection("EDB_VALIDATION_FAILED")
	default:
		return x, nil
	}
}
func validateObject(m map[string]any, fields []fieldDescriptor, create bool) error {
	for k := range m {
		if _, ok := findField(fields, k); !ok {
			return rejection("EDB_UNKNOWN_FIELD")
		}
	}
	for _, f := range fields {
		k := leaf(f.Path)
		v, ok := m[k]
		if !ok && create && len(f.Default) > 0 {
			var e error
			v, e = strictJSON(f.Default)
			if e != nil {
				return e
			}
			m[k] = v
			ok = true
		}
		if !ok {
			if f.Required {
				return rejection("EDB_MISSING_REQUIRED")
			}
			continue
		}
		if e := validateValue(v, f, create); e != nil {
			return e
		}
	}
	return nil
}
func lengthOK(n int, f fieldDescriptor) bool {
	return n >= f.MinLength && (f.MaxLength == 0 || n <= f.MaxLength)
}
func validateValue(v any, f fieldDescriptor, create bool) error {
	invalid := rejection("EDB_VALIDATION_FAILED")
	if v == nil {
		if f.Nullable {
			return nil
		}
		return invalid
	}
	switch f.Kind {
	case "protected":
		_, e := protectedEnvelope(v)
		return e
	case "custom":
		if f.runtime == nil {
			return rejection("EDB_CODEC_UNAVAILABLE")
		}
		wire := f
		wire.Kind = f.Wire
		wire.Bits = 64
		if e := validateValue(v, wire, false); e != nil {
			return e
		}
		return f.runtime.decode(v, reflect.New(f.runtime.model).Elem())
	case "bool":
		if _, ok := v.(bool); !ok {
			return invalid
		}
	case "string", "bytes", "time", "uuid":
		s, ok := v.(string)
		if !ok || !utf8.ValidString(s) {
			return invalid
		}
		switch f.Kind {
		case "string":
			if !lengthOK(len(s), f) {
				return invalid
			}
			if len(f.Enum) > 0 {
				j := sort.SearchStrings(f.Enum, s)
				if j == len(f.Enum) || f.Enum[j] != s {
					return invalid
				}
			}
		case "bytes":
			b, e := base64.StdEncoding.Strict().DecodeString(s)
			if e != nil || base64.StdEncoding.EncodeToString(b) != s || !lengthOK(len(b), f) {
				return invalid
			}
		case "time":
			t, e := time.Parse(timeLayout, s)
			if e != nil || t.Format(timeLayout) != s {
				return invalid
			}
		case "uuid":
			if _, e := ParseRecordID(s); e != nil {
				return invalid
			}
			if strings.ToLower(s) != s {
				return invalid
			}
		}
	case "int", "uint", "duration":
		n, ok := v.(json.Number)
		if !ok || strings.ContainsAny(string(n), ".eE+") {
			return invalid
		}
		i, e := strconv.ParseInt(string(n), 10, 64)
		if e != nil || strconv.FormatInt(i, 10) != string(n) {
			return invalid
		}
		if f.Kind == "uint" {
			if i < 0 || f.Bits < 64 && uint64(i) > uint64(1)<<f.Bits-1 {
				return invalid
			}
		} else if f.Bits < 64 && (i < -(int64(1)<<(f.Bits-1)) || i > (int64(1)<<(f.Bits-1))-1) {
			return invalid
		}
		if f.Min != nil && i < *f.Min || f.Max != nil && i > *f.Max {
			return invalid
		}
	case "float":
		n, ok := v.(json.Number)
		if !ok {
			return invalid
		}
		x, e := strconv.ParseFloat(string(n), f.Bits)
		if e != nil || !finite(x) || f.MinFloat != nil && x < *f.MinFloat || f.MaxFloat != nil && x > *f.MaxFloat {
			return invalid
		}
	case "object":
		m, ok := v.(map[string]any)
		if !ok {
			return invalid
		}
		return validateObject(m, f.Children, create)
	case "array":
		a, ok := v.([]any)
		if !ok || len(a) > maxElements || !lengthOK(len(a), f) {
			return invalid
		}
		for _, x := range a {
			if e := validateValue(x, f.Children[0], create); e != nil {
				return e
			}
		}
	case "map":
		m, ok := v.(map[string]any)
		if !ok || len(m) > maxElements || !lengthOK(len(m), f) {
			return invalid
		}
		for k, x := range m {
			if !utf8.ValidString(k) || len(k) > 512 {
				return invalid
			}
			if e := validateValue(x, f.Children[0], create); e != nil {
				return e
			}
		}
	default:
		return invalid
	}
	return nil
}

// CanonicalJSON strictly validates a bounded document and returns detached canonical
// wire JSON. Defaults apply only when create is true, never to explicit null/zero.
func (s Schema[T]) CanonicalJSON(raw []byte, create bool) ([]byte, error) {
	if s.model == nil {
		return nil, rejection("EDB_SCHEMA_INVALID")
	}
	v, e := strictJSON(raw)
	if e != nil {
		return nil, e
	}
	m, ok := v.(map[string]any)
	if !ok {
		return nil, rejection("EDB_VALIDATION_FAILED")
	}
	if e = validateObject(m, s.desc.Fields, create); e != nil {
		return nil, e
	}
	normalizeObject(m, s.desc.Fields)
	if e = runValidator(m, s.desc); e != nil {
		return nil, e
	}
	b, e := json.Marshal(m)
	if e != nil || len(b) > MaxDocumentBytes {
		return nil, rejection("EDB_LIMIT")
	}
	return b, nil
}

// Encode validates typed values with explicit presence and canonical wire rules.
func (s Schema[T]) Encode(value T, create bool) ([]byte, error) {
	if s.model == nil {
		return nil, rejection("EDB_SCHEMA_INVALID")
	}
	m, e := encodeObject(reflect.ValueOf(value), s.desc.Fields)
	if e != nil {
		return nil, e
	}
	raw, e := json.Marshal(m)
	if e != nil {
		return nil, rejection("EDB_VALIDATION_FAILED")
	}
	return s.CanonicalJSON(raw, create)
}

// Decode validates canonical wire state before constructing a detached typed value.
// Defaults are never supplied on read.
func (s Schema[T]) Decode(raw []byte) (T, error) {
	var out T
	if s.model == nil {
		return out, rejection("EDB_SCHEMA_INVALID")
	}
	v, e := strictJSON(raw)
	if e != nil {
		return out, e
	}
	m, ok := v.(map[string]any)
	if !ok {
		return out, rejection("EDB_VALIDATION_FAILED")
	}
	if e = validateObject(m, s.desc.Fields, false); e != nil {
		return out, e
	}
	normalizeObject(m, s.desc.Fields)
	if e = runValidator(m, s.desc); e != nil {
		return out, e
	}
	dst := reflect.New(s.model).Elem()
	if e = decodeObject(m, dst, s.desc.Fields); e != nil {
		return out, e
	}
	return dst.Interface().(T), nil
}
func decodeObject(m map[string]any, dst reflect.Value, fields []fieldDescriptor) error {
	for i := 0; i < dst.NumField(); i++ {
		name, skip, e := fieldName(dst.Type().Field(i))
		if e != nil {
			return e
		}
		if skip {
			continue
		}
		fd, ok := findField(fields, name)
		if !ok {
			return rejection("EDB_SCHEMA_INVALID")
		}
		v, present := m[name]
		fv := dst.Field(i)
		if isPresence(fv.Type()) {
			fv.FieldByName("Present").SetBool(present)
			fv.FieldByName("Null").SetBool(present && v == nil)
			fv = fv.FieldByName("Value")
		}
		if !present || v == nil {
			continue
		}
		if e = decodeValue(v, fv, fd); e != nil {
			return e
		}
	}
	return nil
}
func decodeValue(v any, dst reflect.Value, f fieldDescriptor) error {
	if f.Kind == "protected" {
		setter, ok := dst.Addr().Interface().(interface{ setProtectedWire(string) })
		if !ok {
			return rejection("EDB_PROTECTED_INPUT")
		}
		setter.setProtectedWire(v.(string))
		return nil
	}

	switch f.Kind {
	case "custom":
		if f.runtime == nil {
			return rejection("EDB_CODEC_UNAVAILABLE")
		}
		return f.runtime.decode(v, dst)
	case "time":
		t, e := time.Parse(timeLayout, v.(string))
		if e != nil {
			return rejection("EDB_VALIDATION_FAILED")
		}
		dst.Set(reflect.ValueOf(t))
	case "uuid":
		if e := dst.Addr().Interface().(interface{ UnmarshalText([]byte) error }).UnmarshalText([]byte(v.(string))); e != nil {
			return rejection("EDB_VALIDATION_FAILED")
		}
	case "string":
		dst.SetString(v.(string))
	case "bool":
		dst.SetBool(v.(bool))
	case "int", "duration":
		n, e := strconv.ParseInt(string(v.(json.Number)), 10, 64)
		if e != nil {
			return rejection("EDB_VALIDATION_FAILED")
		}
		dst.SetInt(n)
	case "uint":
		n, e := strconv.ParseUint(string(v.(json.Number)), 10, 64)
		if e != nil {
			return rejection("EDB_VALIDATION_FAILED")
		}
		dst.SetUint(n)
	case "float":
		n, e := strconv.ParseFloat(string(v.(json.Number)), dst.Type().Bits())
		if e != nil {
			return rejection("EDB_VALIDATION_FAILED")
		}
		dst.SetFloat(n)
	case "bytes":
		b, e := base64.StdEncoding.Strict().DecodeString(v.(string))
		if e != nil {
			return rejection("EDB_VALIDATION_FAILED")
		}
		dst.SetBytes(b)
	case "object":
		return decodeObject(v.(map[string]any), dst, f.Children)
	case "array":
		a := v.([]any)
		dst.Set(reflect.MakeSlice(dst.Type(), len(a), len(a)))
		for i, x := range a {
			if e := decodeValue(x, dst.Index(i), f.Children[0]); e != nil {
				return e
			}
		}
	case "map":
		m := v.(map[string]any)
		dst.Set(reflect.MakeMapWithSize(dst.Type(), len(m)))
		for key, x := range m {
			value := reflect.New(dst.Type().Elem()).Elem()
			if e := decodeValue(x, value, f.Children[0]); e != nil {
				return e
			}
			k := reflect.New(dst.Type().Key()).Elem()
			k.SetString(key)
			dst.SetMapIndex(k, value)
		}
	default:
		return rejection("EDB_SCHEMA_INVALID")
	}
	return nil
}

func normalizeObject(m map[string]any, fields []fieldDescriptor) {
	for _, f := range fields {
		k := leaf(f.Path)
		if v, ok := m[k]; ok {
			m[k] = normalizeValue(v, f)
		}
	}
}
func normalizeValue(v any, f fieldDescriptor) any {
	if v == nil {
		return nil
	}
	switch f.Kind {
	case "float":
		x, _ := strconv.ParseFloat(string(v.(json.Number)), f.Bits)
		if x == 0 {
			x = 0
		}
		return json.Number(strconv.FormatFloat(x, 'g', -1, f.Bits))
	case "object":
		normalizeObject(v.(map[string]any), f.Children)
	case "array":
		a := v.([]any)
		for i := range a {
			a[i] = normalizeValue(a[i], f.Children[0])
		}
	case "map":
		m := v.(map[string]any)
		for k, x := range m {
			m[k] = normalizeValue(x, f.Children[0])
		}
	case "custom":
		wire := f
		wire.Kind = f.Wire
		wire.Bits = 64
		return normalizeValue(v, wire)
	}
	return v
}
