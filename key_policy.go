package ioedb

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"github.com/dshkandevich/io-goedb/internal/identity"
	"github.com/ncruces/go-sqlite3"
	"sync"
	"sync/atomic"
	"time"
)

type keyKind struct{}

// KeyID is an immutable provider-assigned UUIDv7 version identity, never key bytes.
type KeyID = identity.ID[keyKind]

func NewKeyID() (KeyID, error) { return identity.New[keyKind]() }

// KeyMaterial is caller-owned input. Database copies it and never serializes it.
// A provider must never assign different bytes to an existing KeyID.
type KeyMaterial struct {
	ID      KeyID
	Purpose string
	Bytes   []byte
	State   string
}

func (KeyMaterial) String() string               { return "KeyMaterial[redacted]" }
func (k KeyMaterial) GoString() string           { return k.String() }
func (KeyMaterial) MarshalJSON() ([]byte, error) { return []byte(`{"keyMaterial":"redacted"}`), nil }

// KeySnapshot is an immutable leased policy. Active/DecryptOnly are the only
// authorized states. Known revocation is applied through coordinated RefreshKeys.
type KeySnapshot struct {
	Epoch     OperationID
	ExpiresAt time.Time
	Keys      []KeyMaterial
}

func (KeySnapshot) String() string               { return "KeySnapshot[redacted]" }
func (k KeySnapshot) GoString() string           { return k.String() }
func (KeySnapshot) MarshalJSON() ([]byte, error) { return []byte(`{"keyPolicy":"redacted"}`), nil }

// KeyProvider resolves a bounded snapshot outside writer admission. Reserve must
// durably spend attempts/bytes across processes/clones/rollback before returning.
// Provider implementations must be bounded, context-aware, and never reenter DB.
type KeyProvider interface {
	Snapshot(context.Context) (KeySnapshot, error)
	Reserve(context.Context, OperationID, KeyID, uint64, uint64) (UsageReservation, error)
}

// UsageReservation confirms independently durable one-use budget consumption.
// Counters cover the whole key, never committed rows or a restorable DB counter.
type UsageReservation struct {
	ID              OperationID
	Epoch           OperationID
	Key             KeyID
	Attempts, Bytes uint64
	Durable         bool
}

const MaxKeySealAttempts uint64 = 1 << 24
const MaxKeySealBytes uint64 = 1 << 34

type keyIdentityFact struct {
	purpose     string
	fingerprint [32]byte
}
type keyPolicyState struct {
	seen     map[KeyID]keyIdentityFact
	blocked  atomic.Bool
	mu       sync.RWMutex
	provider KeyProvider
	snapshot KeySnapshot
	required map[string]bool
}

func protectedPurposes(catalog map[string]catalogCollection) map[string]bool {
	out := map[string]bool{}
	for _, c := range catalog {
		_ = visitFields(c.Def.Schema.Fields, func(f fieldDescriptor) error {
			if f.Kind == "protected" && f.Protection != nil {
				out[f.Protection.Purpose] = true
			}
			return nil
		})
	}
	return out
}
func freezeKeys(snapshot KeySnapshot, required map[string]bool) (KeySnapshot, error) {
	if !snapshot.Epoch.Valid() || len(snapshot.Keys) > 64 || len(snapshot.Keys) == 0 || !snapshot.ExpiresAt.After(time.Now()) || snapshot.ExpiresAt.After(time.Now().Add(time.Hour)) {
		return KeySnapshot{}, rejection("EDB_KEY_POLICY")
	}
	out := snapshot
	out.Keys = nil
	seen := map[KeyID]bool{}
	active := map[string]bool{}
	for _, k := range snapshot.Keys {
		if !k.ID.Valid() || !validKey(k.Purpose) || len(k.Bytes) != 32 || seen[k.ID] || (k.State != "Active" && k.State != "DecryptOnly") {
			return KeySnapshot{}, rejection("EDB_KEY_POLICY")
		}
		seen[k.ID] = true
		if k.State == "Active" {
			if active[k.Purpose] {
				return KeySnapshot{}, rejection("EDB_KEY_POLICY")
			}
			active[k.Purpose] = true
		}
		k.Bytes = append([]byte(nil), k.Bytes...)
		out.Keys = append(out.Keys, k)
	}
	for purpose := range required {
		if !active[purpose] {
			return KeySnapshot{}, rejection("EDB_KEY_UNAVAILABLE")
		}
	}
	return out, nil
}
func providerSnapshot(ctx context.Context, p KeyProvider) (out KeySnapshot, err error) {
	defer func() {
		if recover() != nil {
			out = KeySnapshot{}
			err = rejection("EDB_KEY_UNAVAILABLE")
		}
	}()
	out, err = p.Snapshot(ctx)
	if err != nil {
		return KeySnapshot{}, rejection("EDB_KEY_UNAVAILABLE")
	}
	return out, nil
}
func (d *Database) initKeys(ctx context.Context, p KeyProvider) error {
	required := protectedPurposes(d.catalog)
	d.keys.required = required
	d.keys.provider = p
	if len(required) == 0 {
		return nil
	}
	if p == nil {
		return rejection("EDB_KEY_UNAVAILABLE")
	}
	s, e := providerSnapshot(ctx, p)
	if e != nil {
		return e
	}
	s, e = freezeKeys(s, required)
	if e != nil {
		return e
	}
	d.keys.provider = p
	if e = d.rememberKeyIdentities(s); e != nil {
		return e
	}
	d.keys.snapshot = s
	return d.checkProtectedKeys(ctx)
}

// Avoid accidentally exposing provider errors through ordinary JSON projections.
var _ json.Marshaler = KeySnapshot{}

// RefreshKeys resolves externally before admission coordination, then drains old
// leases. Revocation becomes known at this explicit fence; no instantaneous
// revocation of already revealed application plaintext is promised.
func (d *Database) RefreshKeys(ctx context.Context) error {
	if e := rejectReentry(ctx, d); e != nil {
		return e
	}
	if len(d.keys.required) == 0 {
		return nil
	}
	d.keys.blocked.Store(true)
	bounded, cancel := context.WithTimeout(ctx, d.transactionTimeout())
	defer cancel()
	s, e := providerSnapshot(bounded, d.keys.provider)
	if e != nil {
		return e
	}
	s, e = freezeKeys(s, d.keys.required)
	if e != nil {
		return e
	}
	for !d.keys.mu.TryLock() {
		select {
		case <-bounded.Done():
			return bounded.Err()
		case <-time.After(time.Millisecond):
		}
	}
	defer d.keys.mu.Unlock()
	if e := bounded.Err(); e != nil {
		return e
	}
	if e = d.rememberKeyIdentities(s); e != nil {
		return e
	}

	prior := d.keys.snapshot
	d.keys.snapshot = s
	if e = d.checkProtectedKeys(bounded); e != nil {
		d.keys.snapshot = prior
		return e
	}
	d.keys.blocked.Store(false)
	return nil
}

// Caller holds the key policy lease or exclusive refresh fence. All physical rows,
// including retained expired ciphertext, are checked. No provider IO under reader.
func (d *Database) checkProtectedKeys(ctx context.Context) error {
	if len(d.keys.required) == 0 {
		return nil
	}
	return d.engine.Read(ctx, func(conn *sqlite3.Conn) error { return d.checkProtectedKeysOn(ctx, conn, d.catalog, 100000) })
}
func (d *Database) checkProtectedKeysOn(ctx context.Context, conn *sqlite3.Conn, catalog map[string]catalogCollection, limit int) error {
	checked := 0
	for _, b := range catalog {
		if len(protectedPurposes(map[string]catalogCollection{"scope": b})) == 0 {
			continue
		}
		s, _, e := conn.Prepare("SELECT id,CASE WHEN length(CAST(payload AS BLOB))<=65536 THEN payload ELSE NULL END FROM " + b.Physical)
		if e != nil {
			return e
		}
		for s.Step() {
			if e = ctx.Err(); e != nil {
				s.Close()
				return e
			}
			checked++
			if checked > limit {
				s.Close()
				return rejection("EDB_KEY_SCAN_LIMIT")
			}
			var id RecordID
			if id.UnmarshalBinary(s.ColumnBlob(0, nil)) != nil {
				s.Close()
				return rejection("EDB_INVALID_RECORD")
			}
			if s.ColumnType(1) != sqlite3.TEXT {
				s.Close()
				return rejection("EDB_RECORD_LIMIT")
			}
			raw := []byte(s.ColumnText(1))
			if e = d.authenticateProtected(b, id, raw, raw); e != nil {
				s.Close()
				return e
			}
		}
		e = s.Err()
		s.Close()
		if e != nil {
			return e
		}
	}
	return nil
}

func (d *Database) keysReady() bool {
	if len(d.keys.required) == 0 {
		return true
	}
	if d.keys.blocked.Load() || !d.keys.mu.TryRLock() {
		return false
	}
	defer d.keys.mu.RUnlock()
	return d.keys.snapshot.ExpiresAt.After(time.Now())
}

func (d *Database) rememberKeyIdentities(s KeySnapshot) error {
	if d.keys.seen == nil {
		d.keys.seen = map[KeyID]keyIdentityFact{}
	}
	for _, k := range s.Keys {
		fact := keyIdentityFact{k.Purpose, sha256.Sum256(k.Bytes)}
		if old, ok := d.keys.seen[k.ID]; ok && old != fact {
			return rejection("EDB_KEY_ID_REUSED")
		}
	}
	for _, k := range s.Keys {
		if _, ok := d.keys.seen[k.ID]; !ok && len(d.keys.seen) >= 256 {
			return rejection("EDB_KEY_POLICY")
		}
		d.keys.seen[k.ID] = keyIdentityFact{k.Purpose, sha256.Sum256(k.Bytes)}
	}
	return nil
}
