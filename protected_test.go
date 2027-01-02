package ioedb

import (
	"context"
	"crypto/rand"
	"encoding/base64"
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
type testKeyProvider struct {
	snapshot        KeySnapshot
	attempts, bytes uint64
}

func (p *testKeyProvider) Snapshot(context.Context) (KeySnapshot, error) { return p.snapshot, nil }
func (p *testKeyProvider) Reserve(_ context.Context, id OperationID, key KeyID, attempts, bytes uint64) (UsageReservation, error) {
	p.attempts += attempts
	p.bytes += bytes
	return UsageReservation{ID: id, Epoch: p.snapshot.Epoch, Key: key, Attempts: p.attempts, Bytes: p.bytes, Durable: true}, nil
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
	material := make([]byte, 32)
	if _, e := rand.Read(material); e != nil {
		t.Fatal(e)
	}
	return &testKeyProvider{snapshot: KeySnapshot{Epoch: epoch, ExpiresAt: time.Now().Add(time.Minute), Keys: []KeyMaterial{{ID: id, Purpose: "secrets", Bytes: material, State: "Active"}}}}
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

func protectedDatabase(t *testing.T) (*Database, *Collection[protectedModel], *testKeyProvider, string, Options) {
	t.Helper()
	ctx := context.Background()
	schema := protectedSchema(t)
	m, _ := schema.Manifest("app", "items")
	provider := testKeys(t)
	options := Options{Name: "security", Manifest: m, KeyProvider: provider}
	path := filepath.Join(t.TempDir(), "db")
	d, e := Create(ctx, path, options)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		if e := d.Close(ctx); e != nil {
			t.Error(e)
		}
	})
	c, e := BindCollection(d, "app", "items", schema)
	if e != nil {
		t.Fatal(e)
	}
	return d, c, provider, path, options
}
func TestProtectedAEADAndMutation(t *testing.T) {
	ctx := context.Background()
	d, c, _, path, _ := protectedDatabase(t)
	id, _ := NewRecordID()
	marker := "synthetic-protected-marker-7a9c4258cce4a2b9"
	sealed, e := Seal(ctx, c, id, "secret", marker)
	if e != nil {
		t.Fatal(e)
	}
	value, e := Reveal(ctx, c, id, "secret", sealed)
	if e != nil || value != marker {
		t.Fatal("roundtrip", e)
	}
	r, e := c.Insert(ctx, protectedModel{Name: "public", Secret: sealed}, InsertOptions{ID: id})
	if e != nil {
		t.Fatal(e)
	}
	if r.Value.Secret.wire != sealed.wire {
		t.Fatal("ciphertext changed")
	}
	got, e := c.Get(ctx, id)
	if e != nil {
		t.Fatal(e)
	}
	b, _ := json.Marshal(got)
	if strings.Contains(string(b), marker) || strings.Contains(string(b), sealed.wire) {
		t.Fatal("ordinary JSON leak")
	}
	for _, file := range []string{"database.edb", "database.edb-wal", "database.edb-shm", "owner.lock"} {
		raw, e := os.ReadFile(filepath.Join(path, file))
		if e == nil && strings.Contains(string(raw), marker) {
			t.Fatal("plaintext in file", file)
		}
	}
	touched, e := c.Touch(ctx, id, r.Revision, time.Minute, MutationContext{})
	if e != nil || touched.Value.Secret.wire != sealed.wire {
		t.Fatal("TTL invalidated protected context", e)
	}
	again, e := Reveal(ctx, c, id, "secret", touched.Value.Secret)
	if e != nil || again != marker {
		t.Fatal("touch reveal", e)
	}
	same, e := c.Replace(ctx, id, touched.Revision, touched.Value, MutationContext{})
	if e != nil || same.Revision != touched.Revision || same.Value.Secret.wire != sealed.wire {
		t.Fatal("no-op", e)
	}
	fresh, e := Seal(ctx, c, id, "secret", marker)
	if e != nil {
		t.Fatal(e)
	}
	replacement := same.Value
	replacement.Secret = fresh
	noOp, e := c.Replace(ctx, id, same.Revision, replacement, MutationContext{})
	if e != nil || noOp.Revision != same.Revision || noOp.Value.Secret.wire != same.Value.Secret.wire {
		t.Fatal("logical protected no-op", e)
	}
	other, _ := NewRecordID()
	if _, e := Reveal(ctx, c, other, "secret", sealed); e == nil {
		t.Fatal("cross-record reveal")
	}
	if _, e := Reveal(ctx, c, id, "note", sealed); e == nil {
		t.Fatal("cross-field reveal")
	}
	_, otherC, _, _, _ := protectedDatabase(t)
	if _, e := Reveal(ctx, otherC, id, "secret", sealed); e == nil {
		t.Fatal("cross-DB reveal")
	}
	if _, e := c.Insert(ctx, protectedModel{Name: "copy", Secret: sealed}, InsertOptions{ID: other}); e == nil {
		t.Fatal("cross-record mutation")
	}
	for _, kind := range []string{"tag", "nonce", "version", "truncated", "key"} {
		t.Run(kind, func(t *testing.T) {
			raw, e := protectedEnvelope(sealed.wire)
			if e != nil {
				t.Fatal(e)
			}
			switch kind {
			case "tag":
				raw[len(raw)-1] ^= 1
			case "nonce":
				raw[17] ^= 1
			case "version":
				raw[0] = 255
			case "truncated":
				raw = raw[:12]
			case "key":
				raw[1] ^= 1
			}
			bad := Protected[string]{wire: base64.StdEncoding.EncodeToString(raw)}
			if _, e := Reveal(ctx, c, id, "secret", bad); e == nil {
				t.Fatal("tamper accepted")
			}
		})
	}
	// Same immutable key identity with different material is rejected by authentication.
	original := d.keys.snapshot.Keys[0].Bytes
	wrong := append([]byte(nil), original...)
	wrong[0] ^= 1
	d.keys.snapshot.Keys[0].Bytes = wrong
	if _, e := Reveal(ctx, c, id, "secret", sealed); e == nil {
		t.Fatal("wrong key accepted")
	}
	d.keys.snapshot.Keys[0].Bytes = original
	// All crypto/provider work for these inputs occurred before the writer callback.
	first, _ := NewRecordID()
	good, e := Seal(ctx, c, first, "secret", "rollback")
	if e != nil {
		t.Fatal(e)
	}
	outcome, e := d.WriteTx(ctx, MutationContext{}, func(sc context.Context, tx *WriteTx) error {
		bound, e := Bind(tx, c)
		if e != nil {
			return e
		}
		if _, e = bound.Insert(sc, protectedModel{Name: "first", Secret: good}, InsertOptions{ID: first}); e != nil {
			return e
		}
		_, _ = bound.Insert(sc, protectedModel{Name: "bad", Secret: sealed}, InsertOptions{ID: other})
		return nil
	})
	if e == nil || outcome != NotApplied {
		t.Fatal("failed protected mutation not poisoned", outcome, e)
	}
	if _, e := c.Get(ctx, first); !isMissingError(e) {
		t.Fatal("partial write", e)
	}
}
