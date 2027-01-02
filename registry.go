package ioedb

import (
	"encoding/json"
	"reflect"
	"strconv"
)

// CodecCapabilities explicitly qualifies canonical scalar comparison/index use.
// A capability never grants arbitrary SQL or a custom comparison implementation.
type CodecCapabilities struct{ Equality, Order, Index bool }

// Codec defines a pure versioned typed scalar wire contract. Functions must be
// bounded, deterministic and side-effect-free, with no DB, provider or external IO.
type Codec[T any] struct {
	Name         string
	Version      uint32
	Parameters   string
	Wire         string // string, int, float or bool; canonical standard scalar representation.
	Capabilities CodecCapabilities
	Encode       func(T) (json.RawMessage, error)
	Decode       func(json.RawMessage) (T, error)
	Validate     func(T) error
}

// Registration is an immutable runtime codec registration; use RegisterCodec.
type Registration struct{ binding *codecBinding }
type codecBinding struct {
	name             string
	version          uint32
	parameters, wire string
	capabilities     CodecCapabilities
	model            reflect.Type
	encode           func(reflect.Value) (any, error)
	decode           func(any, reflect.Value) error
}

// ValidatorRegistration is a pure versioned typed document validator.
type ValidatorRegistration struct {
	name     string
	version  uint32
	model    reflect.Type
	validate func(map[string]any, descriptor) error
}

// Registry is immutable per-Database configuration, not a global plugin loader.
// Its zero value supports standard core types and no custom executables.
type Registry struct {
	codecs     map[string]*codecBinding
	validators map[string]ValidatorRegistration
}

func runtimeKey(name string, version uint32) string {
	return name + "/" + strconv.FormatUint(uint64(version), 10)
}

// RegisterCodec freezes a typed versioned scalar contract. Parameters must be
// canonical JSON or empty (no parameters). Runtime errors/panics are sanitized.
func RegisterCodec[T any](c Codec[T]) (Registration, error) {
	if !validKey(c.Name) || c.Version == 0 || c.Encode == nil || c.Decode == nil || c.Validate == nil || !wireSupported(c.Wire) || len(c.Parameters) > 4096 || c.Capabilities.Order && !c.Capabilities.Equality || c.Capabilities.Index && !c.Capabilities.Equality {
		return Registration{}, rejection("EDB_CODEC_INVALID")
	}
	if c.Parameters != "" {
		v, e := strictJSON([]byte(c.Parameters))
		if e != nil {
			return Registration{}, e
		}
		b, e := json.Marshal(v)
		if e != nil || string(b) != c.Parameters {
			return Registration{}, rejection("EDB_CODEC_INVALID")
		}
	}
	b := &codecBinding{name: c.Name, version: c.Version, parameters: c.Parameters, wire: c.Wire, capabilities: c.Capabilities, model: reflect.TypeFor[T]()}
	b.encode = func(v reflect.Value) (out any, err error) {
		defer func() {
			if recover() != nil {
				out = nil
				err = rejection("EDB_CODEC_FAILED")
			}
		}()
		if v.Type() != b.model {
			return nil, rejection("EDB_CODEC_MISMATCH")
		}
		typed := v.Interface().(T)
		if c.Validate(typed) != nil {
			return nil, rejection("EDB_VALIDATION_FAILED")
		}
		raw, e := c.Encode(typed)
		if e != nil {
			return nil, rejection("EDB_CODEC_FAILED")
		}
		wire, e := strictJSON(raw)
		if e != nil {
			return nil, e
		}
		if e = validateValue(wire, wireDescriptor(c.Wire), false); e != nil {
			return nil, e
		}
		// Roundtrip must preserve canonical wire; never coerce a lossy decoder.
		decoded, e := c.Decode(raw)
		if e != nil || c.Validate(decoded) != nil {
			return nil, rejection("EDB_CODEC_FAILED")
		}
		again, e := c.Encode(decoded)
		if e != nil {
			return nil, rejection("EDB_CODEC_FAILED")
		}
		parsed, e := strictJSON(again)
		if e != nil || hash(parsed) != hash(wire) {
			return nil, rejection("EDB_CODEC_FAILED")
		}
		return wire, nil
	}
	b.decode = func(wire any, dst reflect.Value) (err error) {
		defer func() {
			if recover() != nil {
				err = rejection("EDB_CODEC_FAILED")
			}
		}()
		if dst.Type() != b.model {
			return rejection("EDB_CODEC_MISMATCH")
		}
		raw, e := json.Marshal(wire)
		if e != nil {
			return rejection("EDB_CODEC_FAILED")
		}
		typed, e := c.Decode(raw)
		if e != nil || c.Validate(typed) != nil {
			return rejection("EDB_CODEC_FAILED")
		}
		encoded, e := b.encode(reflect.ValueOf(typed))
		if e != nil || hash(encoded) != hash(wire) {
			return rejection("EDB_CODEC_FAILED")
		}
		dst.Set(reflect.ValueOf(typed))
		return nil
	}
	return Registration{b}, nil
}
func wireSupported(s string) bool             { return s == "string" || s == "int" || s == "float" || s == "bool" }
func wireDescriptor(s string) fieldDescriptor { return fieldDescriptor{Kind: s, Bits: 64} }

// RegisterValidator registers a pure cross-field validator. Its identity is
// name/version; changing semantics requires a new explicit contract version.
func RegisterValidator[T any](name string, version uint32, fn func(T) error) (ValidatorRegistration, error) {
	if !validKey(name) || version == 0 || fn == nil {
		return ValidatorRegistration{}, rejection("EDB_VALIDATOR_INVALID")
	}
	return ValidatorRegistration{name, version, reflect.TypeFor[T](), func(m map[string]any, d descriptor) (err error) {
		defer func() {
			if recover() != nil {
				err = rejection("EDB_VALIDATION_FAILED")
			}
		}()
		v := reflect.New(reflect.TypeFor[T]()).Elem()
		if e := decodeObject(m, v, d.Fields); e != nil {
			return e
		}
		if fn(v.Interface().(T)) != nil {
			return rejection("EDB_VALIDATION_FAILED")
		}
		return nil
	}}, nil
}

// NewRegistry freezes selected registrations and rejects duplicates, including
// identical duplicate identities. No dynamic code is loaded from storage.
func NewRegistry(codecs []Registration, validators []ValidatorRegistration) (Registry, error) {
	r := Registry{codecs: map[string]*codecBinding{}, validators: map[string]ValidatorRegistration{}}
	for _, c := range codecs {
		if c.binding == nil {
			return Registry{}, rejection("EDB_CODEC_INVALID")
		}
		key := runtimeKey(c.binding.name, c.binding.version)
		if r.codecs[key] != nil {
			return Registry{}, rejection("EDB_CODEC_DUPLICATE")
		}
		copy := *c.binding
		r.codecs[key] = &copy
	}
	for _, v := range validators {
		key := runtimeKey(v.name, v.version)
		if v.validate == nil {
			return Registry{}, rejection("EDB_VALIDATOR_INVALID")
		}
		if _, ok := r.validators[key]; ok {
			return Registry{}, rejection("EDB_VALIDATOR_DUPLICATE")
		}
		r.validators[key] = v
	}
	return r, nil
}
func bindFields(fields []fieldDescriptor, r Registry) ([]fieldDescriptor, error) {
	out := append([]fieldDescriptor(nil), fields...)
	for i := range out {
		f := &out[i]
		switch f.Kind {
		case "protected":
			if !validProtectedSpec(f.Protection) {
				return nil, rejection("EDB_PROTECTED_SCHEMA")
			}
			logical, e := bindFields([]fieldDescriptor{f.Protection.Logical}, r)
			if e != nil {
				return nil, e
			}
			spec := *f.Protection
			spec.Logical = logical[0]
			f.Protection = &spec
		case "string", "bool", "bytes", "time", "uuid", "object", "array", "map":
		case "int", "uint", "float", "duration":
			if f.Bits != 8 && f.Bits != 16 && f.Bits != 32 && f.Bits != 64 {
				return nil, rejection("EDB_SCHEMA_INVALID")
			}
		case "custom":
			b := r.codecs[runtimeKey(f.Codec, f.CodecVersion)]
			if b == nil || b.parameters != f.Parameters || b.wire != f.Wire || b.capabilities != f.Capabilities {
				return nil, rejection("EDB_CODEC_MISMATCH")
			}
			f.runtime = b
		default:
			return nil, rejection("EDB_SCHEMA_UNSUPPORTED_TYPE")
		}
		var e error
		f.Children, e = bindFields(f.Children, r)
		if e != nil {
			return nil, e
		}
	}
	return out, nil
}
func bindDescriptor(d descriptor, r Registry, model reflect.Type) (descriptor, error) {
	fields, e := bindFields(d.Fields, r)
	if e != nil {
		return descriptor{}, e
	}
	d.Fields = fields
	if model != nil {
		if e = checkModelFields(model, fields); e != nil {
			return descriptor{}, e
		}
	}
	if d.Validator != "" {
		v, ok := r.validators[runtimeKey(d.Validator, d.ValidatorVersion)]
		if !ok || model != nil && v.model != model {
			return descriptor{}, rejection("EDB_VALIDATOR_MISMATCH")
		}
		d.validatorRuntime = &v
	}
	return d, nil
}
func runValidator(m map[string]any, d descriptor) error {
	if d.Validator == "" {
		return nil
	}
	if d.validatorRuntime == nil {
		return rejection("EDB_VALIDATOR_MISMATCH")
	}
	return d.validatorRuntime.validate(m, d)
}

// WithRegistry binds a schema to a detached immutable registry for standalone
// encode/decode. Database options independently bind their own registry at Open.
func (s Schema[T]) WithRegistry(r Registry) (Schema[T], error) {
	d, e := bindDescriptor(s.desc, r, s.model)
	if e != nil {
		return Schema[T]{}, e
	}
	s.desc = d
	return s, nil
}

func checkModelFields(t reflect.Type, fields []fieldDescriptor) error {
	for i := 0; i < t.NumField(); i++ {
		name, skip, e := fieldName(t.Field(i))
		if e != nil {
			return e
		}
		if skip {
			continue
		}
		f, ok := findField(fields, name)
		if !ok {
			return rejection("EDB_SCHEMA_INVALID")
		}
		if e = checkModelType(unwrapPresence(t.Field(i).Type), f); e != nil {
			return e
		}
	}
	return nil
}
func checkModelType(t reflect.Type, f fieldDescriptor) error {
	if f.Kind == "protected" {
		if !t.Implements(protectedType) {
			return rejection("EDB_PROTECTED_SCHEMA")
		}
		return checkModelType(reflect.Zero(t).Interface().(protectedValue).protectedLogical(), f.Protection.Logical)
	}

	switch f.Kind {
	case "custom":
		if f.runtime == nil || f.runtime.model != t {
			return rejection("EDB_CODEC_MISMATCH")
		}
	case "object":
		return checkModelFields(t, f.Children)
	case "array", "map":
		return checkModelType(t.Elem(), f.Children[0])
	}
	return nil
}

// StandardCapabilities reports qualified scalar semantics. Container membership
// is independently compiled; containers and bytes have no implicit sort order.
func StandardCapabilities(kind string) CodecCapabilities {
	switch kind {
	case "string", "int", "uint", "float", "duration", "time", "uuid":
		return CodecCapabilities{true, true, true}
	case "bool", "bytes":
		return CodecCapabilities{true, false, true}
	default:
		return CodecCapabilities{}
	}
}
