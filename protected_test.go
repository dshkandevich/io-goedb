package ioedb

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type protectedModel struct {
	Name   string                      `json:"name"`
	Secret Protected[string]           `json:"secret"`
	Note   Presence[Protected[string]] `json:"note"`
}
type testKeyProvider struct{ snapshot KeySnapshot }

func (p *testKeyProvider) Snapshot(context.Context) (KeySnapshot, error) { return p.snapshot, nil }
func (p *testKeyProvider) Reserve(context.Context, OperationID, KeyID, uint64, uint64) (UsageReservation, error) {
	return UsageReservation{}, rejection("EDB_USAGE_UNKNOWN")
}
func protectedSchema(t *testing.T) Schema[protectedModel] {
	t.Helper()
	s, e := NewSchema[protectedModel](1).Field("name", FieldOptions{Required: true}).Field("secret", FieldOptions{Required: true, ProtectedPurpose: "secrets"}).Field("note", FieldOptions{Nullable: true, ProtectedPurpose: "secrets"}).Build()
	if e != nil {
		t.Fatal(e)
	}
	return s
}
func testKeys(t *testing.T) *testKeyProvider {
	t.Helper()
	id, e := NewKeyID()
	if e != nil {
		t.Fatal(e)
	}
	epoch, e := NewOperationID()
	if e != nil {
		t.Fatal(e)
	}
	return &testKeyProvider{KeySnapshot{Epoch: epoch, ExpiresAt: time.Now().Add(time.Minute), Keys: []KeyMaterial{{ID: id, Purpose: "secrets", Bytes: make([]byte, 32), State: "Active"}}}}
}
func TestProtectedSchemaAndOpaque(t *testing.T) {
	s := protectedSchema(t)
	m, e := s.Manifest("app", "items")
	if e != nil {
		t.Fatal(e)
	}
	provider := testKeys(t)
	options := Options{Name: "security", Manifest: m, KeyProvider: provider}
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "db")
	d, e := Create(ctx, path, options)
	if e != nil {
		t.Fatal(e)
	}
	c, e := BindCollection(d, "app", "items", s)
	if e != nil {
		t.Fatal(e)
	}
	field := c.binding.Fields["secret"]
	if !field.Valid() {
		t.Fatal("missing field identity")
	}
	if _, e := c.Insert(ctx, protectedModel{Name: "uninitialized"}, InsertOptions{}); e == nil {
		t.Fatal("uninitialized protected value accepted")
	}
	for _, f := range []Filter{Eq("secret", "x"), IsNull("secret"), IsMissing("note"), ExistsField("secret"), Eq("secret.inner", "x")} {
		if _, e := c.Find(ctx, Select(f).AllowScan()); e == nil {
			t.Fatal("protected query accepted")
		}
	}
	if _, e := s.WithIndexes(IndexSpec{Name: "secret", Fields: []IndexField{{Path: "secret"}}}); e == nil {
		t.Fatal("protected index")
	}
	if _, e := c.Find(ctx, Select(All()).OrderBy(Sort{Path: "secret"}).AllowScan()); e == nil {
		t.Fatal("protected sort")
	}
	if e := d.Close(ctx); e != nil {
		t.Fatal(e)
	}
	without := options
	without.KeyProvider = nil
	if _, e := Open(ctx, path, without); e == nil {
		t.Fatal("missing provider accepted")
	}
	d, e = Open(ctx, path, options)
	if e != nil {
		t.Fatal(e)
	}
	defer d.Close(ctx)
	c, e = BindCollection(d, "app", "items", s)
	if e != nil || c.binding.Fields["secret"] != field {
		t.Fatal("field identity changed", e)
	}
	for _, file := range []string{"database.edb", "owner.lock", "database.edb-wal", "database.edb-shm"} {
		info, e := os.Stat(filepath.Join(path, file))
		if e == nil && info.Mode().Perm() != 0600 {
			t.Errorf("unsafe mode %s %o", file, info.Mode().Perm())
		}
	}
	marker := "synthetic-high-entropy-marker"
	p := Protected[string]{wire: marker}
	b, _ := json.Marshal(p)
	for _, text := range []string{string(b), fmt.Sprint(p), fmt.Sprintf("%#v", p), fmt.Sprintf("%+v", p)} {
		if strings.Contains(text, marker) {
			t.Fatal("opaque formatting disclosed wire")
		}
	}
	if e := json.Unmarshal([]byte(`"ciphertext"`), &p); e == nil {
		t.Fatal("implicit unmarshal")
	}
	if _, e := NewSchema[struct {
		X []Protected[string] `json:"x"`
	}](1).Field("x", FieldOptions{Required: true}).Build(); e == nil {
		t.Fatal("dynamic positions")
	}
}
