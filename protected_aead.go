package ioedb

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"reflect"
	"strings"
	"time"
)

func protectedField(fields []fieldDescriptor, path string) (fieldDescriptor, error) {
	parts := strings.Split(path, ".")
	for i, part := range parts {
		f, ok := findField(fields, part)
		if !ok {
			return fieldDescriptor{}, rejection("EDB_PROTECTED_PATH")
		}
		if i == len(parts)-1 {
			if f.Kind != "protected" || !validProtectedSpec(f.Protection) {
				break
			}
			return f, nil
		}
		if f.Kind != "object" {
			break
		}
		fields = f.Children
	}
	return fieldDescriptor{}, rejection("EDB_PROTECTED_PATH")
}
func protectedModelType(model reflect.Type, path string) reflect.Type {
	for _, part := range strings.Split(path, ".") {
		if model.Kind() != reflect.Struct {
			return nil
		}
		found := false
		for i := 0; i < model.NumField(); i++ {
			name, skip, e := fieldName(model.Field(i))
			if e == nil && !skip && name == part {
				model = unwrapPresence(model.Field(i).Type)
				found = true
				break
			}
		}
		if !found {
			return nil
		}
	}
	if !model.Implements(protectedType) {
		return nil
	}
	return reflect.Zero(model).Interface().(protectedValue).protectedLogical()
}
func keyAEAD(k KeyMaterial) (cipher.AEAD, error) {
	block, e := aes.NewCipher(k.Bytes)
	if e != nil {
		return nil, rejection("EDB_KEY_POLICY")
	}
	aead, e := cipher.NewGCMWithRandomNonce(block)
	if e != nil {
		return nil, rejection("EDB_KEY_POLICY")
	}
	return aead, nil
}
func keyFor(s KeySnapshot, purpose string, id KeyID, write bool) (KeyMaterial, error) {
	if !s.ExpiresAt.After(time.Now()) {
		return KeyMaterial{}, rejection("EDB_KEY_POLICY")
	}
	for _, k := range s.Keys {
		if k.Purpose == purpose && (!id.Valid() || k.ID == id) && ((write && k.State == "Active") || (!write && (k.State == "Active" || k.State == "DecryptOnly"))) {
			return k, nil
		}
	}
	return KeyMaterial{}, rejection("EDB_KEY_UNAVAILABLE")
}

// Type binding excludes mutable field names, revision, timestamps and TTL. Nested
// member names remain part of the declared logical subtree codec contract.
func protectedTypeContract(f fieldDescriptor) any {
	children := make([]any, len(f.Children))
	for i, child := range f.Children {
		children[i] = []any{leaf(child.Path), protectedTypeContract(child)}
	}
	return []any{uint32(1), f.Kind, f.Bits, f.Codec, f.CodecVersion, f.Wire, f.Parameters, children}
}
func (d *Database) protectedAAD(b catalogCollection, id RecordID, f fieldDescriptor, key KeyID) []byte {
	return protectedAADFor(d.Metadata(), b, id, f, key)
}
func protectedAADFor(meta Metadata, b catalogCollection, id RecordID, f fieldDescriptor, key KeyID) []byte {
	databaseID := meta.DatabaseID
	fieldID := b.Fields[f.Path]
	chunks := [][]byte{[]byte("ioEDB/protected/v1/AES-256-GCM"), databaseID[:], b.NamespaceID[:], b.ID[:], id[:], fieldID[:], key[:], []byte(hash(protectedTypeContract(f.Protection.Logical)))}
	var out []byte
	for _, p := range chunks {
		out = binary.BigEndian.AppendUint32(out, uint32(len(p)))
		out = append(out, p...)
	}
	return out
}
func reserveSeal(ctx context.Context, p KeyProvider, epoch OperationID, key KeyID, size uint64) error {
	_, e := reserveSeals(ctx, p, epoch, key, 1, size)
	return e
}
func reserveSeals(ctx context.Context, p KeyProvider, epoch OperationID, key KeyID, attempts, size uint64) (out UsageReservation, err error) {
	defer func() {
		if recover() != nil {
			out = UsageReservation{}
			err = rejection("EDB_USAGE_UNKNOWN")
		}
	}()
	if !epoch.Valid() || !key.Valid() || attempts < 1 || attempts > MaxKeySealAttempts || size > MaxKeySealBytes || p == nil {
		return out, rejection("EDB_USAGE_UNKNOWN")
	}
	id, e := NewOperationID()
	if e != nil {
		return out, rejection("EDB_USAGE_UNKNOWN")
	}
	r, e := p.Reserve(ctx, id, key, attempts, size)
	if e != nil {
		return out, rejection("EDB_USAGE_UNKNOWN")
	}
	if !r.Durable || r.ID != id || r.Epoch != epoch || r.Key != key || r.Attempts < attempts || r.Attempts > MaxKeySealAttempts || r.Bytes < size || r.Bytes > MaxKeySealBytes {
		return out, rejection("EDB_USAGE_UNKNOWN")
	}
	return r, nil
}

// Seal validates and encrypts before SQLite admission. The caller supplies the
// future RecordID; ciphertext may only be reused in this exact stable context.
// A reservation is spent even if the caller never writes or a later Tx rolls back.
func Seal[V, T any](ctx context.Context, c *Collection[T], id RecordID, path string, value V) (Protected[V], error) {
	var zero Protected[V]
	if e := rejectReentry(ctx, c.db); e != nil {
		return zero, e
	}
	if e := ctx.Err(); e != nil {
		return zero, e
	}
	if !id.Valid() {
		return zero, rejection("INVALID_ARGUMENT")
	}
	f, e := protectedField(c.schema.desc.Fields, path)
	if e != nil {
		return zero, e
	}
	if protectedModelType(c.schema.model, path) != reflect.TypeFor[V]() {
		return zero, rejection("EDB_PROTECTED_TYPE")
	}
	logical := f.Protection.Logical
	v, e := encodeValue(reflect.ValueOf(value), logical)
	if e != nil {
		return zero, e
	}
	if e = validateValue(v, logical, false); e != nil {
		return zero, e
	}
	raw, e := json.Marshal(v)
	if e != nil || len(raw) > (MaxDocumentBytes-256)*3/4 {
		return zero, rejection("EDB_PROTECTED_LIMIT")
	}
	d := c.db
	unlock, e := d.writerKeyPolicy(ctx)
	if e != nil {
		return zero, e
	}
	defer unlock()
	if !d.engine.Ready() {
		return zero, rejection("EDB_CLOSED_OR_UNAVAILABLE")
	}
	if d.keys.blocked.Load() {
		return zero, rejection("EDB_KEY_POLICY")
	}
	s := d.keys.snapshot
	k, e := keyFor(s, f.Protection.Purpose, KeyID{}, true)
	if e != nil {
		return zero, e
	}
	if d.keys.provider == nil {
		return zero, rejection("EDB_KEY_UNAVAILABLE")
	}
	if e = reserveSeal(ctx, d.keys.provider, s.Epoch, k.ID, uint64(len(raw))); e != nil {
		return zero, e
	}
	if e = ctx.Err(); e != nil {
		return zero, e
	}
	if d.keys.blocked.Load() || !s.ExpiresAt.After(time.Now()) {
		return zero, rejection("EDB_KEY_POLICY")
	}
	aead, e := keyAEAD(k)
	if e != nil {
		return zero, e
	}
	sealed := aead.Seal(nil, nil, raw, d.protectedAAD(c.binding, id, f, k.ID))
	for i := range raw {
		raw[i] = 0
	}
	wire := append([]byte{1}, k.ID[:]...)
	wire = append(wire, sealed...)
	return Protected[V]{base64.StdEncoding.EncodeToString(wire)}, nil
}
func (d *Database) openProtected(b catalogCollection, id RecordID, f fieldDescriptor, wire string, s KeySnapshot) ([]byte, error) {
	return openProtectedFor(d.Metadata(), b, id, f, wire, s)
}
func openProtectedFor(meta Metadata, b catalogCollection, id RecordID, f fieldDescriptor, wire string, s KeySnapshot) ([]byte, error) {
	data, e := protectedEnvelope(wire)
	if e != nil {
		return nil, e
	}
	var key KeyID
	if key.UnmarshalBinary(data[1:17]) != nil {
		return nil, rejection("EDB_PROTECTED_ENVELOPE")
	}
	k, e := keyFor(s, f.Protection.Purpose, key, false)
	if e != nil {
		return nil, e
	}
	aead, e := keyAEAD(k)
	if e != nil {
		return nil, e
	}
	raw, e := aead.Open(nil, nil, data[17:], protectedAADFor(meta, b, id, f, key))
	if e != nil {
		return nil, rejection("EDB_PROTECTED_AUTH")
	}
	v, e := strictJSON(raw)
	if e != nil {
		return nil, rejection("EDB_PROTECTED_AUTH")
	}
	if e = validateValue(v, f.Protection.Logical, false); e != nil {
		return nil, rejection("EDB_PROTECTED_AUTH")
	}
	canonical, e := json.Marshal(v)
	if e != nil || string(canonical) != string(raw) {
		return nil, rejection("EDB_PROTECTED_AUTH")
	}
	return raw, nil
}

// Reveal deliberately returns plaintext to the authorized application, never to
// the SQL engine, ordinary JSON, observer or diagnostics. Caller owns that value.
func Reveal[V, T any](ctx context.Context, c *Collection[T], id RecordID, path string, value Protected[V]) (V, error) {
	var zero V
	if e := rejectReentry(ctx, c.db); e != nil {
		return zero, e
	}
	if e := ctx.Err(); e != nil {
		return zero, e
	}
	if !id.Valid() {
		return zero, rejection("INVALID_ARGUMENT")
	}
	f, e := protectedField(c.schema.desc.Fields, path)
	if e != nil {
		return zero, e
	}
	if protectedModelType(c.schema.model, path) != reflect.TypeFor[V]() {
		return zero, rejection("EDB_PROTECTED_TYPE")
	}
	unlock, e := c.db.writerKeyPolicy(ctx)
	if e != nil {
		return zero, e
	}
	defer unlock()
	if !c.db.engine.Ready() {
		return zero, rejection("EDB_CLOSED_OR_UNAVAILABLE")
	}
	if c.db.keys.blocked.Load() {
		return zero, rejection("EDB_KEY_POLICY")
	}
	raw, e := c.db.openProtected(c.binding, id, f, value.wire, c.db.keys.snapshot)
	if e != nil {
		return zero, e
	}
	defer func() {
		for i := range raw {
			raw[i] = 0
		}
	}()
	v, e := strictJSON(raw)
	if e != nil {
		return zero, rejection("EDB_PROTECTED_AUTH")
	}
	out := reflect.New(reflect.TypeFor[V]()).Elem()
	if e = decodeValue(v, out, f.Protection.Logical); e != nil {
		return zero, rejection("EDB_PROTECTED_AUTH")
	}
	return out.Interface().(V), nil
}

// authenticateProtected validates in Go before any SQLite bind. It returns no
// plaintext. Historical ciphertext is retained only unchanged in the same context.
func (d *Database) authenticateProtected(b catalogCollection, id RecordID, raw, previous []byte) error {
	if len(d.keys.required) == 0 {
		return nil
	}
	v, e := strictJSON(raw)
	if e != nil {
		return e
	}
	candidate, ok := v.(map[string]any)
	if !ok {
		return rejection("EDB_PROTECTED_AUTH")
	}
	var old map[string]any
	if len(previous) > 0 {
		v, e := strictJSON(previous)
		if e != nil {
			return e
		}
		old, _ = v.(map[string]any)
	}
	var walk func(map[string]any, map[string]any, []fieldDescriptor) error
	walk = func(m, prior map[string]any, fields []fieldDescriptor) error {
		for _, f := range fields {
			value, present := m[leaf(f.Path)]
			if !present || value == nil {
				continue
			}
			if f.Kind == "protected" {
				wire, ok := value.(string)
				if !ok {
					return rejection("EDB_PROTECTED_ENVELOPE")
				}
				data, e := protectedEnvelope(wire)
				if e != nil {
					return e
				}
				var key KeyID
				if key.UnmarshalBinary(data[1:17]) != nil {
					return rejection("EDB_PROTECTED_ENVELOPE")
				}
				if prior[leaf(f.Path)] != wire {
					if _, e = keyFor(d.keys.snapshot, f.Protection.Purpose, key, true); e != nil {
						return e
					}
				}
				plaintext, e := d.openProtected(b, id, f, wire, d.keys.snapshot)
				if e != nil {
					return e
				}
				for i := range plaintext {
					plaintext[i] = 0
				}
			} else if f.Kind == "object" {
				nested, _ := value.(map[string]any)
				p, _ := prior[leaf(f.Path)].(map[string]any)
				if e := walk(nested, p, f.Children); e != nil {
					return e
				}
			}
		}
		return nil
	}
	return walk(candidate, old, b.Def.Schema.Fields)
}
func (d *Database) writerKeyPolicy(ctx context.Context) (func(), error) {
	if len(d.keys.required) == 0 {
		return func() {}, nil
	}
	bounded, cancel := context.WithTimeout(ctx, d.transactionTimeout())
	for !d.keys.mu.TryRLock() {
		select {
		case <-bounded.Done():
			cancel()
			return nil, bounded.Err()
		case <-time.After(time.Millisecond):
		}
	}
	cancel()
	if e := ctx.Err(); e != nil {
		d.keys.mu.RUnlock()
		return nil, e
	}
	if d.keys.blocked.Load() || !d.keys.snapshot.ExpiresAt.After(time.Now()) {
		d.keys.mu.RUnlock()
		return nil, rejection("EDB_KEY_POLICY")
	}
	return d.keys.mu.RUnlock, nil
}

// A fresh seal of the same logical value is still a semantic no-op. Authenticate
// both before preserving the old wire; budget already spent is never refunded.
func (d *Database) retainProtectedWire(b catalogCollection, id RecordID, raw, previous []byte) ([]byte, error) {
	if len(d.keys.required) == 0 || len(previous) == 0 {
		return raw, nil
	}
	v, e := strictJSON(raw)
	if e != nil {
		return nil, e
	}
	m, _ := v.(map[string]any)
	v, e = strictJSON(previous)
	if e != nil {
		return nil, e
	}
	old, _ := v.(map[string]any)
	var walk func(map[string]any, map[string]any, []fieldDescriptor) error
	walk = func(candidate, prior map[string]any, fields []fieldDescriptor) error {
		for _, f := range fields {
			name := leaf(f.Path)
			if f.Kind == "protected" {
				a, aok := candidate[name].(string)
				z, zok := prior[name].(string)
				if !aok || !zok || a == z {
					continue
				}
				one, e := d.openProtected(b, id, f, a, d.keys.snapshot)
				if e != nil {
					return e
				}
				two, e := d.openProtected(b, id, f, z, d.keys.snapshot)
				if e != nil {
					return e
				}
				equal := string(one) == string(two)
				for i := range one {
					one[i] = 0
				}
				for i := range two {
					two[i] = 0
				}
				if equal {
					candidate[name] = z
				}
			} else if f.Kind == "object" {
				a, _ := candidate[name].(map[string]any)
				z, _ := prior[name].(map[string]any)
				if a != nil && z != nil {
					if e := walk(a, z, f.Children); e != nil {
						return e
					}
				}
			}
		}
		return nil
	}
	if e = walk(m, old, b.Def.Schema.Fields); e != nil {
		return nil, e
	}
	return json.Marshal(m)
}
