package ioedb

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"github.com/ncruces/go-sqlite3"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestProtectedRotationFenceUsageAndVerification(t *testing.T) {
	ctx := context.Background()
	schema := protectedSchema(t)
	m, _ := schema.Manifest("app", "items")
	p := testKeys(t)
	clock := &fakeClock{now: time.Date(2027, 1, 2, 12, 0, 0, 0, time.UTC), trusted: true}
	d, e := Create(ctx, filepath.Join(t.TempDir(), "db"), Options{Name: "rotation", Manifest: m, KeyProvider: p, Clock: clock})
	if e != nil {
		t.Fatal(e)
	}
	defer d.Close(ctx)
	c, e := BindCollection(d, "app", "items", schema)
	if e != nil {
		t.Fatal(e)
	}
	oldID := p.snapshot.Keys[0].ID
	expiredID, _ := NewRecordID()
	oldSeal, e := Seal(ctx, c, expiredID, "secret", "retained-secret")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = c.Insert(ctx, protectedModel{Name: "expired", Secret: oldSeal}, InsertOptions{ID: expiredID, Expiry: ExpiryOptions{TTL: time.Second}}); e != nil {
		t.Fatal(e)
	}
	clock.advance(2 * time.Second)
	liveID, _ := NewRecordID()
	pending, e := Seal(ctx, c, liveID, "secret", "in-flight")
	if e != nil {
		t.Fatal(e)
	}
	started := make(chan struct{})
	release := make(chan struct{})
	written := make(chan error, 1)
	go func() {
		_, e := d.WriteTx(ctx, MutationContext{}, func(sc context.Context, tx *WriteTx) error {
			close(started)
			<-release
			bound, e := Bind(tx, c)
			if e != nil {
				return e
			}
			_, e = bound.Insert(sc, protectedModel{Name: "live", Secret: pending}, InsertOptions{ID: liveID})
			return e
		})
		written <- e
	}()
	<-started
	next := p.snapshot
	next.Keys = append([]KeyMaterial(nil), next.Keys...)
	next.Keys[0].State = "DecryptOnly"
	key, e := NewKeyID()
	if e != nil {
		t.Fatal(e)
	}
	material := make([]byte, 32)
	if _, e = rand.Read(material); e != nil {
		t.Fatal(e)
	}
	next.Keys = append(next.Keys, KeyMaterial{ID: key, Purpose: "secrets", Bytes: material, State: "Active"})
	next.Epoch, _ = NewOperationID()
	p.snapshot = next
	refreshed := make(chan error, 1)
	go func() { refreshed <- d.RefreshKeys(ctx) }()
	deadline := time.Now().Add(time.Second)
	for !d.keys.blocked.Load() && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if !d.keys.blocked.Load() {
		close(release)
		t.Fatal("refresh not fenced")
	}
	freshID, _ := NewRecordID()
	if _, e = Seal(ctx, c, freshID, "secret", "must-block"); e == nil {
		close(release)
		t.Fatal("old policy admitted")
	}
	select {
	case e := <-refreshed:
		close(release)
		t.Fatalf("refresh ignored in-flight lease: %v", e)
	default:
	}
	close(release)
	if e := <-written; e != nil {
		t.Fatal(e)
	}
	if e := <-refreshed; e != nil {
		t.Fatal(e)
	}
	fresh, e := Seal(ctx, c, freshID, "secret", "new-active")
	if e != nil {
		t.Fatal(e)
	}
	wire, e := protectedEnvelope(fresh.wire)
	if e != nil {
		t.Fatal(e)
	}
	var actual KeyID
	if actual.UnmarshalBinary(wire[1:17]) != nil || actual != key {
		t.Fatal("not new active key")
	}
	if _, e = c.Insert(ctx, protectedModel{Name: "new", Secret: fresh}, InsertOptions{ID: freshID}); e != nil {
		t.Fatal(e)
	}
	if value, e := Reveal(ctx, c, expiredID, "secret", oldSeal); e != nil || value != "retained-secret" {
		t.Fatal("historical key", e)
	}
	usage, e := d.KeyUsage(ctx, 10)
	if e != nil || !usage.Complete || usage.ExternalDependenciesKnown || len(usage.Keys) != 2 {
		t.Fatal("usage scope", e)
	}
	for _, u := range usage.Keys {
		if u.Key == oldID && (u.Live != 1 || u.Expired != 1) {
			t.Fatalf("old use counts %d %d", u.Live, u.Expired)
		}
	}
	for _, mode := range []VerifyMode{Quick, FullVerify} {
		report, e := d.Verify(ctx, mode, 10)
		if e != nil || !report.Passed {
			t.Fatal("valid auth verification", e)
		}
		keyPassed := false
		for _, c := range report.Checks {
			if c.Name == "ProtectedKeys" && c.Status == "PASS" {
				keyPassed = true
			}
		}
		if !keyPassed {
			t.Fatal("keys not checked")
		}
	}
	// Missing history cannot be adopted even if only expired ciphertext refers to it.
	prior := p.snapshot
	p.snapshot.Keys = []KeyMaterial{next.Keys[1]}
	if e = d.RefreshKeys(ctx); e == nil {
		t.Fatal("history removal accepted")
	}
	if _, e = d.Verify(ctx, FullVerify, 10); e == nil {
		t.Fatal("failed refresh full verified")
	}
	p.snapshot = prior
	if e = d.RefreshKeys(ctx); e != nil {
		t.Fatal(e)
	}
	// Actual retained ciphertext corruption is authenticated by both verification modes.
	tampered, e := protectedEnvelope(oldSeal.wire)
	if e != nil {
		t.Fatal(e)
	}
	tampered[len(tampered)-1] ^= 1
	bad := Protected[string]{wire: base64.StdEncoding.EncodeToString(tampered)}
	raw, e := json.Marshal(map[string]any{"name": "expired", "secret": bad.wire})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = d.engine.Write(ctx, func(conn *sqlite3.Conn) error {
		return execBound(conn, "UPDATE "+c.binding.Physical+" SET payload=? WHERE id=?", string(raw), expiredID[:])
	}); e != nil {
		t.Fatal(e)
	}
	for _, mode := range []VerifyMode{Quick, FullVerify} {
		report, e := d.Verify(ctx, mode, 10)
		if e != nil || report.Passed {
			t.Fatal("tamper verified", report.Passed, e)
		}
	}
}
func TestProtectedSafePublicFormatting(t *testing.T) {
	d, c, p, _, o := protectedDatabase(t)
	id, _ := NewRecordID()
	marker := "synthetic-secret-marker-0f4e3aca"
	value, e := Seal(context.Background(), c, id, "secret", marker)
	if e != nil {
		t.Fatal(e)
	}
	for _, v := range []any{d, c, o, p.snapshot, p.snapshot.Keys[0], value} {
		for _, text := range []string{fmt.Sprintf("%v", v), fmt.Sprintf("%+v", v), fmt.Sprintf("%#v", v)} {
			if strings.Contains(text, marker) || strings.Contains(text, value.wire) {
				t.Fatal("diagnostic leak")
			}
		}
	}
}
