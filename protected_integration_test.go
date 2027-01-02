package ioedb

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestProtectedLogicalConstraintsAndSubtree(t *testing.T) {
	type detail struct {
		Count int64  `json:"count"`
		Text  string `json:"text"`
	}
	type model struct {
		Secret Protected[detail]     `json:"secret"`
		Code   Protected[codecToken] `json:"code"`
		Small  Protected[string]     `json:"small"`
	}
	_, registry := registryFixture(t)
	schema, e := NewSchema[model](1).Field("secret", FieldOptions{Required: true, ProtectedPurpose: "secrets"}).Field("secret.count", FieldOptions{Required: true}).Field("secret.text", FieldOptions{Required: true, MaxLength: 20}).Field("code", FieldOptions{Required: true, ProtectedPurpose: "secrets", Codec: "token", CodecVersion: 1, Parameters: `{"case":"lower"}`, Wire: "string", Capabilities: CodecCapabilities{Equality: true, Index: true}}).Field("small", FieldOptions{Required: true, ProtectedPurpose: "secrets", MinLength: 2, MaxLength: 4}).Build()
	if e != nil {
		t.Fatal(e)
	}
	m, _ := schema.Manifest("app", "items")
	path := filepath.Join(t.TempDir(), "db")
	options := Options{Name: "typed", Manifest: m, Registry: registry, KeyProvider: testKeys(t)}
	ctx := context.Background()
	d, e := Create(ctx, path, options)
	if e != nil {
		t.Fatal(e)
	}
	defer d.Close(ctx)
	c, e := BindCollection(d, "app", "items", schema)
	if e != nil {
		t.Fatal(e)
	}
	id, _ := NewRecordID()
	whole, e := Seal(ctx, c, id, "secret", detail{7, "logical"})
	if e != nil {
		t.Fatal(e)
	}
	token, e := Seal(ctx, c, id, "code", codecToken("lower"))
	if e != nil {
		t.Fatal(e)
	}
	small, e := Seal(ctx, c, id, "small", "ok")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = Seal(ctx, c, id, "small", "x"); e == nil {
		t.Fatal("logical minimum skipped")
	}
	if _, e = Seal(ctx, c, id, "code", codecToken("UPPER")); e == nil {
		t.Fatal("custom validation skipped")
	}
	if _, e = Seal(ctx, c, id, "secret", detail{7, strings.Repeat("x", 21)}); e == nil {
		t.Fatal("logical subtree validation skipped")
	}
	r, e := c.Insert(ctx, model{whole, token, small}, InsertOptions{ID: id})
	if e != nil {
		t.Fatal(e)
	}
	if got, e := Reveal(ctx, c, id, "secret", r.Value.Secret); e != nil || got != (detail{7, "logical"}) {
		t.Fatal("subtree roundtrip", e)
	}
	if _, e = c.Find(ctx, Select(Eq("secret.count", int64(7))).AllowScan()); e == nil {
		t.Fatal("inner path exposure")
	}
	if e = d.Close(ctx); e != nil {
		t.Fatal(e)
	}
	reopened, e := Open(ctx, path, options)
	if e != nil {
		t.Fatal(e)
	}
	defer reopened.Close(ctx)
	c, e = BindCollection(reopened, "app", "items", schema)
	if e != nil {
		t.Fatal(e)
	}
	r, e = c.Get(ctx, id)
	if e != nil {
		t.Fatal(e)
	}
	if v, e := Reveal(ctx, c, id, "code", r.Value.Code); e != nil || v != "lower" {
		t.Fatal("codec reopened", e)
	}
}
func TestProtectedCancellationCloseAndHealth(t *testing.T) {
	ctx := context.Background()
	d, c, p, _, _ := protectedDatabase(t)
	id, _ := NewRecordID()
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	count := p.attempts
	if _, e := Seal(canceled, c, id, "secret", "value"); !errors.Is(e, context.Canceled) {
		t.Fatal("pre-cancel", e)
	}
	if p.attempts != count {
		t.Fatal("cancel reserved budget")
	}
	d.keys.mu.Lock()
	bounded, cancel := context.WithTimeout(ctx, 5*time.Millisecond)
	defer cancel()
	_, e := Seal(bounded, c, id, "secret", "value")
	d.keys.mu.Unlock()
	if !errors.Is(e, context.DeadlineExceeded) {
		t.Fatal("key lease wait ignored deadline", e)
	}
	if _, e := protectedEnvelope(strings.Repeat("A", MaxDocumentBytes+1)); e == nil {
		t.Fatal("oversized ciphertext")
	}
	healthy, e := d.Health(ctx)
	if e != nil || !healthy.Ready {
		t.Fatal("healthy baseline", e)
	}
	p.snapshot.ExpiresAt = time.Now().Add(-time.Second)
	if e = d.RefreshKeys(ctx); e == nil {
		t.Fatal("invalid policy accepted")
	}
	health, e := d.Health(ctx)
	if e != nil || health.Ready {
		t.Fatal("stale Ready after failed key policy", e)
	}
	if e = d.Close(ctx); e != nil {
		t.Fatal(e)
	}
	if _, e := Seal(ctx, c, id, "secret", "closed"); e == nil {
		t.Fatal("seal after Close")
	}
}

func TestProtectedLogicalDescriptionCompatibility(t *testing.T) {
	type content struct {
		Text string `json:"text"`
	}
	type model struct {
		Secret Protected[content] `json:"secret"`
	}
	build := func(description string) Schema[model] {
		s, e := NewSchema[model](1).Field("secret", FieldOptions{Required: true, ProtectedPurpose: "secrets"}).Field("secret.text", FieldOptions{Required: true, Description: description}).Build()
		if e != nil {
			t.Fatal(e)
		}
		return s
	}
	ctx := context.Background()
	first := build("first")
	m, _ := first.Manifest("app", "items")
	path := filepath.Join(t.TempDir(), "db")
	options := Options{Name: "descriptions", Manifest: m, KeyProvider: testKeys(t)}
	d, e := Create(ctx, path, options)
	if e != nil {
		t.Fatal(e)
	}
	if e = d.Close(ctx); e != nil {
		t.Fatal(e)
	}
	second := build("edited documentation")
	options.Manifest, _ = second.Manifest("app", "items")
	d, e = Open(ctx, path, options)
	if e != nil {
		t.Fatal("logical description treated as structural", e)
	}
	defer d.Close(ctx)
	if _, e = BindCollection(d, "app", "items", second); e != nil {
		t.Fatal(e)
	}
}

func TestProtectedNoKeyIdentityReuseAfterRemoval(t *testing.T) {
	ctx := context.Background()
	d, _, p, _, _ := protectedDatabase(t)
	old := p.snapshot
	next := testKeys(t).snapshot
	p.snapshot = next
	if e := d.RefreshKeys(ctx); e != nil {
		t.Fatal(e)
	}
	reused := old
	reused.Keys = append([]KeyMaterial(nil), old.Keys...)
	reused.Keys[0].Bytes = append([]byte(nil), old.Keys[0].Bytes...)
	reused.Keys[0].Bytes[0] ^= 1
	p.snapshot = reused
	if e := d.RefreshKeys(ctx); e == nil {
		t.Fatal("removed identity reused with different key bytes")
	}
}
