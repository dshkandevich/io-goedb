package ioedb

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

type codecToken string
type registryModel struct {
	Token codecToken `json:"token"`
	Min   int64      `json:"min"`
	Max   int64      `json:"max"`
}

func registryFixture(t *testing.T) (Schema[registryModel], Registry) {
	t.Helper()
	caps := CodecCapabilities{Equality: true, Index: true}
	c, e := RegisterCodec(Codec[codecToken]{Name: "token", Version: 1, Parameters: `{"case":"lower"}`, Wire: "string", Capabilities: caps, Validate: func(v codecToken) error {
		if len(v) < 1 || len(v) > 16 || strings.ToLower(string(v)) != string(v) {
			return errors.New("synthetic-sensitive-text")
		}
		return nil
	}, Encode: func(v codecToken) (json.RawMessage, error) { return json.Marshal(string(v)) }, Decode: func(b json.RawMessage) (codecToken, error) {
		var s string
		e := json.Unmarshal(b, &s)
		return codecToken(s), e
	}})
	if e != nil {
		t.Fatal(e)
	}
	v, e := RegisterValidator("ordered", 1, func(v registryModel) error {
		if v.Min > v.Max {
			return errors.New("synthetic-private-value")
		}
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	r, e := NewRegistry([]Registration{c}, []ValidatorRegistration{v})
	if e != nil {
		t.Fatal(e)
	}
	s, e := NewSchema[registryModel](1).Field("token", FieldOptions{Required: true, Codec: "token", CodecVersion: 1, Parameters: `{"case":"lower"}`, Wire: "string", Capabilities: caps}).Field("min", FieldOptions{Required: true}).Field("max", FieldOptions{Required: true}).Validator("ordered", 1).Build()
	if e != nil {
		t.Fatal(e)
	}
	return s, r
}
func TestRegistryTypedWireAndValidator(t *testing.T) {
	s, r := registryFixture(t)
	if _, e := s.Encode(registryModel{"abc", 1, 2}, true); e == nil {
		t.Fatal("missing registry")
	}
	bound, e := s.WithRegistry(r)
	if e != nil {
		t.Fatal(e)
	}
	raw, e := bound.Encode(registryModel{"abc", 1, 2}, true)
	if e != nil {
		t.Fatal(e)
	}
	got, e := bound.Decode(raw)
	if e != nil || got.Token != "abc" || got.Min != 1 {
		t.Fatal("custom roundtrip")
	}
	for _, v := range []registryModel{{"ABC", 1, 2}, {"abc", 3, 2}} {
		if _, e = bound.Encode(v, true); e == nil || strings.Contains(e.Error(), "synthetic-") {
			t.Fatal("validation/secret leak")
		}
	}
	if _, e = bound.CanonicalJSON([]byte(`{"token":"ABC","min":1,"max":2}`), true); e == nil {
		t.Fatal("raw codec bypass")
	}
	// Returned data and errors do not retain caller-owned mutable wire buffers.
	raw[0] = 'x'
	if _, e = bound.Encode(got, true); e != nil {
		t.Fatal(e)
	}
	if StandardCapabilities("bytes").Order || StandardCapabilities("array").Index || !StandardCapabilities("int").Order {
		t.Fatal("capabilities")
	}
}
func TestRegistryManifestOpenCompatibility(t *testing.T) {
	ctx := context.Background()
	s, r := registryFixture(t)
	m, e := s.Manifest("app", "custom")
	if e != nil {
		t.Fatal(e)
	}
	p := filepath.Join(t.TempDir(), "db")
	if d, e := Create(ctx, p, Options{Name: "missing", Manifest: m}); e == nil {
		d.Close(ctx)
		t.Fatal("missing executable Ready")
	}
	d, e := Create(ctx, p, Options{Name: "registry", Manifest: m, Registry: r})
	if e != nil {
		t.Fatal(e)
	}
	d.Close(ctx)
	if d, e := Open(ctx, p, Options{Manifest: m}); e == nil {
		d.Close(ctx)
		t.Fatal("missing required codec/validator")
	}
	d, e = Open(ctx, p, Options{Manifest: m, Registry: r})
	if e != nil {
		t.Fatal(e)
	}
	d.Close(ctx)
	changed := s
	changed.desc.ValidatorVersion = 2
	wrong, _ := changed.Manifest("app", "custom")
	if d, e = Open(ctx, p, Options{Manifest: wrong, Registry: r}); e == nil {
		d.Close(ctx)
		t.Fatal("unknown validator version")
	}
	changed = s
	changed.desc.Fields = append([]fieldDescriptor(nil), s.desc.Fields...)
	for i := range changed.desc.Fields {
		if changed.desc.Fields[i].Codec != "" {
			changed.desc.Fields[i].Parameters = `{"case":"upper"}`
		}
	}
	wrong, _ = changed.Manifest("app", "custom")
	if d, e = Open(ctx, p, Options{Manifest: wrong, Registry: r}); e == nil {
		d.Close(ctx)
		t.Fatal("codec parameters mismatch")
	}
}
func TestRegistryDuplicatesAndMismatch(t *testing.T) {
	s, r := registryFixture(t)
	var c Registration
	for _, v := range r.codecs {
		c = Registration{v}
	}
	if _, e := NewRegistry([]Registration{c, c}, nil); e == nil {
		t.Fatal("duplicates")
	}
	wrong, e := RegisterCodec(Codec[string]{Name: "token", Version: 1, Parameters: `{"case":"lower"}`, Wire: "string", Capabilities: CodecCapabilities{Equality: true, Index: true}, Validate: func(string) error { return nil }, Encode: func(v string) (json.RawMessage, error) { return json.Marshal(v) }, Decode: func(b json.RawMessage) (string, error) { var v string; e := json.Unmarshal(b, &v); return v, e }})
	if e != nil {
		t.Fatal(e)
	}
	validators := []ValidatorRegistration{}
	for _, v := range r.validators {
		validators = append(validators, v)
	}
	bad, e := NewRegistry([]Registration{wrong}, validators)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.WithRegistry(bad); e == nil {
		t.Fatal("wrong typed codec")
	}
	if _, e := RegisterCodec(Codec[string]{Name: "decimal", Version: 1, Wire: "arbitrary-SQL"}); e == nil {
		t.Fatal("unsupported wire")
	}
}
