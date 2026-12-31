package ioedb

import (
	"encoding/json"
	"math"
	"reflect"
	"strings"
	"testing"
	"time"
)

type schemaNested struct {
	Label string `json:"label"`
}
type schemaFixture struct {
	Count    int64            `json:"count"`
	Small    int8             `json:"small"`
	Unsigned uint64           `json:"unsigned"`
	Ratio    float64          `json:"ratio"`
	Enabled  bool             `json:"enabled"`
	Text     string           `json:"text"`
	Bytes    []byte           `json:"bytes"`
	When     time.Time        `json:"when"`
	Duration time.Duration    `json:"duration"`
	Ref      RecordID         `json:"ref"`
	Nested   schemaNested     `json:"nested"`
	Array    []int32          `json:"array"`
	Map      map[string]bool  `json:"map"`
	Optional Presence[string] `json:"optional,omitempty"`
	Default  Presence[int64]  `json:"default"`
}

func fixtureSchema(t *testing.T) Schema[schemaFixture] {
	t.Helper()
	b := NewSchema[schemaFixture](1)
	for _, path := range []string{"count", "small", "unsigned", "ratio", "enabled", "text", "bytes", "when", "duration", "ref", "nested", "nested.label", "array", "map"} {
		b.Field(path, FieldOptions{Required: true})
	}
	b.Field("optional", FieldOptions{Nullable: true}).Field("default", FieldOptions{Default: int64(7)})
	s, e := b.Build()
	if e != nil {
		t.Fatal(e)
	}
	return s
}
func fixtureValue(t *testing.T) schemaFixture {
	t.Helper()
	id, e := NewRecordID()
	if e != nil {
		t.Fatal(e)
	}
	return schemaFixture{Count: math.MaxInt64, Small: -128, Unsigned: math.MaxInt64, Ratio: 1.25, Text: "", Bytes: []byte{}, When: time.Date(2026, 1, 1, 3, 0, 0, 123000, time.FixedZone("offset", 10800)), Duration: -42, Ref: id, Nested: schemaNested{"nested"}, Array: []int32{}, Map: map[string]bool{"zero": false}}
}
func TestSchemaExactTypesAndPresence(t *testing.T) {
	s := fixtureSchema(t)
	v := fixtureValue(t)
	raw, e := s.Encode(v, true)
	if e != nil {
		t.Fatal(e)
	}
	if !strings.Contains(string(raw), `9223372036854775807`) || !strings.Contains(string(raw), `2026-01-01T00:00:00.000123Z`) {
		t.Fatal("lost exact wire")
	}
	got, e := s.Decode(raw)
	if e != nil {
		t.Fatal(e)
	}
	if got.Count != v.Count || got.Unsigned != v.Unsigned || got.Duration != v.Duration || got.Optional.Present || got.Default.Value != 7 || !got.Default.Present || !got.When.Equal(v.When) || got.Enabled {
		t.Fatal("roundtrip/presence")
	}
	v.Optional = Presence[string]{Present: true, Null: true}
	v.Default = Presence[int64]{Present: true, Value: 0}
	raw, e = s.Encode(v, true)
	if e != nil {
		t.Fatal(e)
	}
	got, e = s.Decode(raw)
	if e != nil || !got.Optional.Present || !got.Optional.Null || got.Default.Value != 0 {
		t.Fatal("null/zero")
	}
	v.Optional = Presence[string]{Present: true, Value: ""}
	v.Default = Presence[int64]{}
	raw, e = s.Encode(v, false)
	if e != nil {
		t.Fatal(e)
	}
	got, e = s.Decode(raw)
	if e != nil || got.Default.Present || !got.Optional.Present || got.Optional.Null || got.Optional.Value != "" {
		t.Fatal("read/replace default")
	}
	for _, mutate := range []func(*schemaFixture){func(v *schemaFixture) { v.Unsigned = math.MaxUint64 }, func(v *schemaFixture) { v.Ratio = math.Inf(1) }, func(v *schemaFixture) { v.Ratio = math.NaN() }, func(v *schemaFixture) { v.When = v.When.Add(time.Nanosecond) }, func(v *schemaFixture) { v.Text = string([]byte{0xff}) }, func(v *schemaFixture) { v.Ref = RecordID{} }, func(v *schemaFixture) { v.Array = nil }} {
		bad := fixtureValue(t)
		mutate(&bad)
		if _, e = s.Encode(bad, true); e == nil {
			t.Fatal("invalid typed value accepted")
		}
	}
}
func TestSchemaRawValidation(t *testing.T) {
	s := fixtureSchema(t)
	base, e := s.Encode(fixtureValue(t), false)
	if e != nil {
		t.Fatal(e)
	}
	for _, raw := range []string{`{"count":1,"count":2}`, `[]`, `null`, string(base) + ` {}`, strings.Replace(string(base), `"count":9223372036854775807`, `"count":9223372036854775808`, 1), strings.Replace(string(base), `"count":9223372036854775807`, `"count":1.0`, 1), strings.Replace(string(base), `"small":-128`, `"small":-129`, 1), strings.Replace(string(base), `"enabled":false`, `"enabled":0`, 1), strings.Replace(string(base), `"text":""`, `"text":null`, 1), strings.Replace(string(base), `"text":""`, `"unknown":""`, 1), strings.Replace(string(base), `"bytes":""`, `"bytes":"bad!"`, 1), strings.Replace(string(base), `"nested":{"label":"nested"}`, `"nested":{"label":1}`, 1), strings.Replace(string(base), `"array":[]`, `"array":[2147483648]`, 1), strings.Replace(string(base), `"map":{"zero":false}`, `"map":{"zero":null}`, 1)} {
		if _, e = s.CanonicalJSON([]byte(raw), false); e == nil {
			t.Fatalf("accepted invalid case %d", len(raw))
		}
	}
	if _, e = s.CanonicalJSON([]byte(strings.Repeat(" ", MaxDocumentBytes+1)), false); e == nil {
		t.Fatal("size")
	}
	nested := `{"x":` + strings.Repeat(`[`, maxDepth+1) + `0` + strings.Repeat(`]`, maxDepth+1) + `}`
	if _, e = strictJSON([]byte(nested)); e == nil {
		t.Fatal("depth")
	}
}
func TestSchemaBuilderConstraints(t *testing.T) {
	type model struct {
		Name   string   `json:"name"`
		N      int16    `json:"n"`
		Values []string `json:"values"`
	}
	min, max := int64(1), int64(3)
	s, e := NewSchema[model](2).Field("name", FieldOptions{Required: true, MinLength: 1, MaxLength: 4, Enum: []string{"ok", "yes"}}).Field("n", FieldOptions{Required: true, Min: &min, Max: &max}).Field("values", FieldOptions{Required: true, MaxLength: 2}).Build()
	if e != nil {
		t.Fatal(e)
	}
	min = 100
	max = -1 // Caller option pointers must be frozen.
	if _, e = s.Encode(model{"ok", 2, []string{"a"}}, true); e != nil {
		t.Fatal(e)
	}
	for _, v := range []model{{"no", 2, []string{}}, {"ok", 0, []string{}}, {"ok", 4, []string{}}, {"ok", 2, []string{"a", "b", "c"}}} {
		if _, e = s.Encode(v, true); e == nil {
			t.Fatal("constraint")
		}
	}
	if _, e = NewSchema[model](1).Field("name", FieldOptions{Required: true, Pattern: ".*"}).Build(); e == nil {
		t.Fatal("pattern silently ignored")
	}
	if _, e = NewSchema[model](1).Field("name", FieldOptions{Required: true, StrongReference: "target"}).Build(); e == nil {
		t.Fatal("strong ref silently soft")
	}
	if _, e = NewSchema[model](1).Field("name", FieldOptions{}).Field("name", FieldOptions{}).Build(); e == nil {
		t.Fatal("duplicate declaration")
	}
	ambiguous := reflect.StructOf([]reflect.StructField{{Name: "A", Type: reflect.TypeFor[string](), Tag: `json:"same"`}, {Name: "B", Type: reflect.TypeFor[string](), Tag: `json:"same"`}})
	if _, e := compileObject(ambiguous, "", map[string]FieldOptions{}, map[string]bool{}, map[reflect.Type]bool{}, 0); e == nil {
		t.Fatal("duplicate tags")
	}

	type unsupported struct {
		Any any `json:"any"`
	}
	if _, e := NewSchema[unsupported](1).Build(); e == nil {
		t.Fatal("any")
	}
	type ptr struct {
		A *string `json:"a"`
	}
	if _, e := NewSchema[ptr](1).Field("a", FieldOptions{Required: true, Nullable: true}).Build(); e == nil {
		t.Fatal("pointer loses presence")
	}
	type untagged struct{ A string }
	if _, e := NewSchema[untagged](1).Build(); e == nil {
		t.Fatal("missing tag")
	}
}
func TestSchemaManifestImmutability(t *testing.T) {
	type A struct {
		Value int64 `json:"value"`
	}
	type B struct {
		Renamed int64 `json:"value"`
	}
	a, e := NewSchema[A](1).Field("value", FieldOptions{Required: true}).Build()
	if e != nil {
		t.Fatal(e)
	}
	b, e := NewSchema[B](1).Field("value", FieldOptions{Required: true}).Build()
	if e != nil {
		t.Fatal(e)
	}
	ma, _ := a.Manifest("app", "items")
	mb, _ := b.Manifest("app", "items")
	if ma.Fingerprint() != mb.Fingerprint() {
		t.Fatal("Go name changes wire identity")
	}
	raw, _ := ma.Snapshot()
	var doc []map[string]json.RawMessage
	if e = json.Unmarshal(raw, &doc); e != nil || len(doc) != 1 {
		t.Fatal("snapshot")
	}
	value := A{Value: 42}
	wire, e := a.Encode(value, true)
	if e != nil {
		t.Fatal(e)
	}
	got, e := a.Decode(wire)
	if e != nil || !reflect.DeepEqual(got, value) {
		t.Fatal("roundtrip")
	}
}
