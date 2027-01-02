package ioedb

import (
	"context"
	"encoding/json"
	"github.com/dshkandevich/io-goedb/internal/identity"
	"sync"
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

type keyPolicyState struct {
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
	d.keys.snapshot = s
	return nil
}

// Avoid accidentally exposing provider errors through ordinary JSON projections.
var _ json.Marshaler = KeySnapshot{}
