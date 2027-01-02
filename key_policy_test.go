package ioedb

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/ncruces/go-sqlite3"
	"io"
	"os"
	"path/filepath"
	"sync"
	"syscall"
	"testing"
	"time"
)

// Synthetic externally provisioned accounting, physically separate from each DB.
// A missing/corrupt counter is unknown, never a request to recreate a zero budget.
// Sync precedes reservation acknowledgement; interrupted writes fail closed.
type fileUsageProvider struct {
	snapshot KeySnapshot
	path     string
	max      uint64
}
type testUsage struct{ Attempts, Bytes uint64 }

func (p *fileUsageProvider) Snapshot(context.Context) (KeySnapshot, error) { return p.snapshot, nil }
func (p *fileUsageProvider) Reserve(ctx context.Context, id OperationID, key KeyID, attempts, bytes uint64) (UsageReservation, error) {
	if e := ctx.Err(); e != nil {
		return UsageReservation{}, e
	}
	file, e := os.OpenFile(p.path, os.O_RDWR, 0600)
	if e != nil {
		return UsageReservation{}, e
	}
	defer file.Close()
	if e = syscall.Flock(int(file.Fd()), syscall.LOCK_EX); e != nil {
		return UsageReservation{}, e
	}
	defer syscall.Flock(int(file.Fd()), syscall.LOCK_UN)
	raw, e := io.ReadAll(io.LimitReader(file, 4097))
	if e != nil || len(raw) > 4096 {
		return UsageReservation{}, errors.New("usage unavailable")
	}
	var u testUsage
	if json.Unmarshal(raw, &u) != nil {
		return UsageReservation{}, errors.New("usage corrupt")
	}
	if u.Attempts > p.max || u.Bytes > MaxKeySealBytes || attempts > p.max-u.Attempts || bytes > MaxKeySealBytes-u.Bytes {
		return UsageReservation{}, errors.New("budget exhausted")
	}
	u.Attempts += attempts
	u.Bytes += bytes
	raw, e = json.Marshal(u)
	if e != nil {
		return UsageReservation{}, e
	}
	if _, e = file.Seek(0, 0); e != nil {
		return UsageReservation{}, e
	}
	if e = file.Truncate(0); e != nil {
		return UsageReservation{}, e
	}
	if _, e = file.Write(raw); e != nil {
		return UsageReservation{}, e
	}
	if e = file.Sync(); e != nil {
		return UsageReservation{}, e
	}
	return UsageReservation{ID: id, Epoch: p.snapshot.Epoch, Key: key, Attempts: u.Attempts, Bytes: u.Bytes, Durable: true}, nil
}
func provisionUsage(t *testing.T, s KeySnapshot, max uint64) *fileUsageProvider {
	t.Helper()
	path := filepath.Join(t.TempDir(), "external-usage.json")
	if e := os.WriteFile(path, []byte(`{"Attempts":0,"Bytes":0}`), 0600); e != nil {
		t.Fatal(e)
	}
	return &fileUsageProvider{s, path, max}
}
func (p *fileUsageProvider) usage(t *testing.T) testUsage {
	t.Helper()
	raw, e := os.ReadFile(p.path)
	if e != nil {
		t.Fatal(e)
	}
	var u testUsage
	if e = json.Unmarshal(raw, &u); e != nil {
		t.Fatal(e)
	}
	return u
}
func createProtectedWith(t *testing.T, p KeyProvider) (*Database, *Collection[protectedModel], string, Options) {
	t.Helper()
	s := protectedSchema(t)
	m, _ := s.Manifest("app", "items")
	options := Options{Name: "usage", Manifest: m, KeyProvider: p}
	path := filepath.Join(t.TempDir(), "db")
	d, e := Create(context.Background(), path, options)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { d.Close(context.Background()) })
	c, e := BindCollection(d, "app", "items", s)
	if e != nil {
		t.Fatal(e)
	}
	return d, c, path, options
}
func TestProtectedExternalUsageAcrossWritersRestartRollback(t *testing.T) {
	ctx := context.Background()
	provider := provisionUsage(t, testKeys(t).snapshot, 4)
	d, c, path, options := createProtectedWith(t, provider)
	_, other, _, _ := createProtectedWith(t, &fileUsageProvider{provider.snapshot, provider.path, 4})
	id, _ := NewRecordID()
	sealed, e := Seal(ctx, c, id, "secret", "spent-on-rollback")
	if e != nil {
		t.Fatal(e)
	}
	out, e := d.WriteTx(ctx, MutationContext{}, func(sc context.Context, tx *WriteTx) error {
		bound, e := Bind(tx, c)
		if e != nil {
			return e
		}
		if _, e = bound.Insert(sc, protectedModel{Name: "rollback", Secret: sealed}, InsertOptions{ID: id}); e != nil {
			return e
		}
		return errors.New("synthetic rollback")
	})
	if e == nil || out != NotApplied {
		t.Fatal("rollback", out, e)
	}
	var wg sync.WaitGroup
	errCh := make(chan error, 2)
	for _, target := range []*Collection[protectedModel]{c, other} {
		wg.Add(1)
		go func(c *Collection[protectedModel]) {
			defer wg.Done()
			id, _ := NewRecordID()
			_, e := Seal(ctx, c, id, "secret", "shared-budget")
			errCh <- e
		}(target)
	}
	wg.Wait()
	close(errCh)
	for e := range errCh {
		if e != nil {
			t.Fatal(e)
		}
	}
	if u := provider.usage(t); u.Attempts != 3 {
		t.Fatal("shared attempted accounting", u.Attempts)
	}
	if e = d.Close(ctx); e != nil {
		t.Fatal(e)
	}
	options.KeyProvider = &fileUsageProvider{provider.snapshot, provider.path, 4}
	d, e = Open(ctx, path, options)
	if e != nil {
		t.Fatal(e)
	}
	defer d.Close(ctx)
	c, e = BindCollection(d, "app", "items", protectedSchema(t))
	if e != nil {
		t.Fatal(e)
	}
	id, _ = NewRecordID()
	if _, e = Seal(ctx, c, id, "secret", "restart"); e != nil {
		t.Fatal(e)
	}
	if u := provider.usage(t); u.Attempts != 4 {
		t.Fatal("reset budget on restart", u.Attempts)
	}
	id, _ = NewRecordID()
	if _, e = Seal(ctx, c, id, "secret", "exhausted"); e == nil {
		t.Fatal("exhaustion accepted")
	}
	if _, e = c.Get(ctx, id); !isMissingError(e) {
		t.Fatal("exhausted mutation", e)
	}
}
func TestProtectedUsageUnknownCommitAndUnknownCounter(t *testing.T) {
	ctx := context.Background()
	provider := provisionUsage(t, testKeys(t).snapshot, 3)
	d, c, _, _ := createProtectedWith(t, provider)
	id, _ := NewRecordID()
	sealed, e := Seal(ctx, c, id, "secret", "unknown")
	if e != nil {
		t.Fatal(e)
	}
	if e := d.engine.WithWriterConnection(ctx, func(conn *sqlite3.Conn) error { conn.CommitHook(func() bool { return false }); return nil }); e != nil {
		t.Fatal(e)
	}
	_, e = c.Insert(ctx, protectedModel{Name: "unknown", Secret: sealed}, InsertOptions{ID: id})
	if e == nil {
		t.Fatal("expected commit unknown")
	}
	if u := provider.usage(t); u.Attempts != 1 {
		t.Fatal("unknown refunded", u.Attempts)
	}
	// Counter corruption never silently resets accounting or admits a new seal.
	if e = os.WriteFile(provider.path, []byte("broken"), 0600); e != nil {
		t.Fatal(e)
	}
	_, other, _, _ := createProtectedWith(t, provider)
	id, _ = NewRecordID()
	if _, e = Seal(ctx, other, id, "secret", "unknown-counter"); e == nil {
		t.Fatal("unknown accounting accepted")
	}
}
func TestProtectedPolicyFenceAndHistoricalOpen(t *testing.T) {
	ctx := context.Background()
	d, c, p, path, options := protectedDatabase(t)
	id, _ := NewRecordID()
	sealed, e := Seal(ctx, c, id, "secret", "historical")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = c.Insert(ctx, protectedModel{Name: "history", Secret: sealed}, InsertOptions{ID: id, Expiry: ExpiryOptions{TTL: time.Microsecond}}); e != nil {
		t.Fatal(e)
	}
	original := p.snapshot
	changed := original
	changed.Keys = append([]KeyMaterial(nil), original.Keys...)
	changed.Keys[0].Bytes = append([]byte(nil), changed.Keys[0].Bytes...)
	changed.Keys[0].Bytes[0] ^= 1
	p.snapshot = changed
	if e = d.RefreshKeys(ctx); e == nil {
		t.Fatal("reused key identity")
	}
	if _, e = Reveal(ctx, c, id, "secret", sealed); e == nil {
		t.Fatal("failed refresh retained available reveal policy")
	}
	p.snapshot = original
	if e = d.RefreshKeys(ctx); e != nil {
		t.Fatal(e)
	}
	// A known revocation fails closed; only a successful explicit refresh clears it.
	p.snapshot.ExpiresAt = time.Now().Add(-time.Second)
	if e = d.RefreshKeys(ctx); e == nil {
		t.Fatal("expired policy accepted")
	}
	if _, e = c.Replace(ctx, id, Revision{}, protectedModel{}, MutationContext{}); e == nil {
		t.Fatal("expired admitted write")
	}
	p.snapshot = original
	if e = d.RefreshKeys(ctx); e != nil {
		t.Fatal(e)
	}
	if e = d.Close(ctx); e != nil {
		t.Fatal(e)
	}
	missing := testKeys(t)
	options.KeyProvider = missing
	if _, e = Open(ctx, path, options); e == nil {
		t.Fatal("retained expired ciphertext ignored missing historical key")
	}
	options.KeyProvider = p
	reopened, e := Open(ctx, path, options)
	if e != nil {
		t.Fatal(e)
	}
	defer reopened.Close(ctx)
}

type invalidReservationProvider struct {
	*testKeyProvider
	kind string
}

func (p invalidReservationProvider) Reserve(ctx context.Context, id OperationID, key KeyID, attempts, bytes uint64) (UsageReservation, error) {
	r, e := p.testKeyProvider.Reserve(ctx, id, key, attempts, bytes)
	switch p.kind {
	case "durability":
		r.Durable = false
	case "id":
		r.ID = OperationID{}
	case "epoch":
		r.Epoch = OperationID{}
	case "key":
		r.Key = KeyID{}
	case "attempts":
		r.Attempts = MaxKeySealAttempts + 1
	case "bytes":
		r.Bytes = MaxKeySealBytes + 1
	case "error":
		return UsageReservation{}, errors.New("synthetic-sensitive-error")
	}
	return r, e
}
func TestProtectedInvalidReservations(t *testing.T) {
	for _, kind := range []string{"durability", "id", "epoch", "key", "attempts", "bytes", "error"} {
		t.Run(kind, func(t *testing.T) {
			provider := invalidReservationProvider{testKeys(t), kind}
			_, c, _, _ := createProtectedWith(t, provider)
			id, _ := NewRecordID()
			if _, e := Seal(context.Background(), c, id, "secret", "value"); e == nil {
				t.Fatal("invalid reservation accepted")
			}
		})
	}
}
