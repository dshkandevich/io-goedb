package ioedb

import (
	"context"
	"encoding/json"
	"time"
	"unicode/utf8"

	"github.com/dshkandevich/io-goedb/internal/identity"
	engine "github.com/dshkandevich/io-goedb/internal/sqlite"
	"github.com/ncruces/go-sqlite3"
	ioerrors "gitlab.p0w.ru/adm/go-libs/go-ioerrors"
)

// ActorID is optional caller-supplied correlation, never inferred authentication.
type ActorID = identity.ID[identity.ActorKind]

// NewActorID generates a UUIDv7 actor identity; the application owns its meaning.
func NewActorID() (ActorID, error) { return identity.New[identity.ActorKind]() }

// ParseActorID validates a caller-supplied actor identity.
func ParseActorID(s string) (ActorID, error) { return identity.Parse[identity.ActorKind](s) }

// MutationContext is bounded correlation metadata, copied at the transaction boundary.
// Zero OperationID requests a generated ID. It is not durable deduplication.
// ActorID is optional and is never fabricated. Do not put secrets in these fields.
type MutationContext struct {
	ActorKind                   string
	Description                 string
	OperationID                 OperationID
	ActorID                     ActorID
	Source, Reason, Correlation string
}

func freezeMutationContext(m MutationContext) (MutationContext, error) {
	if m.OperationID == (OperationID{}) {
		var e error
		m.OperationID, e = NewOperationID()
		if e != nil {
			return MutationContext{}, rejection("EDB_IDENTITY_UNAVAILABLE")
		}
	}
	if m.ActorKind != "" && m.ActorKind != "Unknown" && m.ActorKind != "User" && m.ActorKind != "Service" && m.ActorKind != "System" {
		return MutationContext{}, rejection("INVALID_ARGUMENT")
	}
	if !m.OperationID.Valid() || m.ActorID != (ActorID{}) && !m.ActorID.Valid() {
		return MutationContext{}, rejection(ioerrors.CodeInvalidArgument)
	}
	for _, s := range []string{m.Source, m.Reason, m.Correlation, m.Description} {
		if len(s) > 256 || !utf8.ValidString(s) {
			return MutationContext{}, rejection(ioerrors.CodeInvalidArgument)
		}
		for _, r := range s {
			if r < 32 || r == 127 {
				return MutationContext{}, rejection(ioerrors.CodeInvalidArgument)
			}
		}
	}
	return m, nil
}

// String redacts correlation content; it is deliberately not a detailed logger.
func (m MutationContext) String() string { return "MutationContext{redacted}" }

// Revision is an opaque generation-fenced, non-reused CAS token. Zero is invalid.
// It is neither a timestamp nor an application revision. Persist/transport via text.
type Revision struct {
	generation StorageGenerationID
	token      RecordID
}

func (r Revision) String() string {
	if !r.Valid() {
		return ""
	}
	return r.generation.String() + "/" + r.token.String()
}
func (r Revision) Valid() bool { return r.generation.Valid() && r.token.Valid() }
func (r Revision) MarshalText() ([]byte, error) {
	if !r.Valid() {
		return nil, rejection("EDB_INVALID_REVISION")
	}
	return []byte(r.String()), nil
}
func (r *Revision) UnmarshalText(raw []byte) error {
	v, e := ParseRevision(string(raw))
	if e == nil {
		*r = v
	}
	return e
}
func (r Revision) MarshalJSON() ([]byte, error) {
	b, e := r.MarshalText()
	if e != nil {
		return nil, e
	}
	return json.Marshal(string(b))
}
func (r *Revision) UnmarshalJSON(raw []byte) error {
	var s string
	if json.Unmarshal(raw, &s) != nil {
		return rejection("EDB_INVALID_REVISION")
	}
	return r.UnmarshalText([]byte(s))
}

// ParseRevision parses the bounded opaque token; it grants no access rights.
func ParseRevision(s string) (Revision, error) {
	if len(s) != 73 || s[36] != '/' {
		return Revision{}, rejection("EDB_INVALID_REVISION")
	}
	g, e := ParseStorageGenerationID(s[:36])
	if e != nil {
		return Revision{}, rejection("EDB_INVALID_REVISION")
	}
	t, e := ParseRecordID(s[37:])
	if e != nil {
		return Revision{}, rejection("EDB_INVALID_REVISION")
	}
	return Revision{g, t}, nil
}

// Record is a detached payload plus independent library-owned envelope.
type Record[T any] struct {
	ID                   RecordID
	Revision             Revision
	SchemaVersion        uint32
	CreatedAt, UpdatedAt time.Time
	ExpiresAt            *time.Time
	Value                T
}

// InsertOptions selects an optional explicit UUIDv7 ID and correlation metadata.
type InsertOptions struct {
	Expiry   ExpiryOptions
	ID       RecordID
	Mutation MutationContext
}

// Collection is an immutable schema-bound handle; it must not be copied by value.
type Collection[T any] struct {
	db      *Database
	binding catalogCollection
	schema  Schema[T]
}

// BindCollection binds an existing declared collection; it never creates structure.
func BindCollection[T any](db *Database, namespace, name string, s Schema[T]) (*Collection[T], error) {
	if db == nil || s.model == nil {
		return nil, rejection(ioerrors.CodeInvalidArgument)
	}
	if !db.engine.Ready() {
		return nil, rejection("EDB_CLOSED_OR_UNAVAILABLE")
	}
	x, ok := db.catalog[namespace+"/"+name]
	if !ok {
		return nil, rejection(ioerrors.CodeNotFound)
	}
	if x.Def.model != s.model || structural(collectionDef{Namespace: namespace, Name: name, Schema: s.desc}) != structural(x.Def) {
		return nil, rejection("EDB_SCHEMA_MISMATCH")
	}
	s.desc = x.Def.Schema
	return &Collection[T]{db, x, s}, nil
}

// ID returns the persisted collection identity.
func (c *Collection[T]) ID() CollectionID { return c.binding.ID }

// SchemaID returns the persisted schema identity.
func (c *Collection[T]) SchemaID() SchemaID { return c.binding.SchemaID }

type storedRecord struct {
	id               RecordID
	revision         Revision
	created, updated int64
	schema           uint32
	expiry           *int64
	raw              []byte
}

func readStored(c *sqlite3.Conn, b catalogCollection, id RecordID, g StorageGenerationID) (storedRecord, error) {
	var r storedRecord
	s, _, e := c.Prepare("SELECT id,revision,created_at,updated_at,schema_version,expires_at,CASE WHEN length(CAST(payload AS BLOB))<=65536 THEN payload ELSE NULL END FROM " + b.Physical + " WHERE id=?")
	if e != nil {
		return r, e
	}
	defer s.Close()
	if e = s.BindBlob(1, id[:]); e != nil {
		return r, e
	}
	if !s.Step() {
		if e = s.Err(); e != nil {
			return r, e
		}
		return r, rejection(ioerrors.CodeNotFound)
	}
	if s.ColumnType(0) != sqlite3.BLOB || s.ColumnType(1) != sqlite3.BLOB || r.id.UnmarshalBinary(s.ColumnBlob(0, nil)) != nil || r.revision.token.UnmarshalBinary(s.ColumnBlob(1, nil)) != nil {
		return r, rejection("EDB_INVALID_RECORD")
	}
	r.revision.generation = g
	r.created = s.ColumnInt64(2)
	r.updated = s.ColumnInt64(3)
	r.schema = uint32(s.ColumnInt64(4))
	if r.created <= 0 || r.created > 253402300799999999 || r.updated > 253402300799999999 || r.updated < r.created || s.ColumnInt64(4) != int64(b.Def.Schema.Version) {
		return r, rejection("EDB_INVALID_RECORD")
	}
	if s.ColumnType(5) != sqlite3.NULL {
		v := s.ColumnInt64(5)
		r.expiry = &v
	}
	if s.ColumnType(6) != sqlite3.TEXT {
		return r, rejection("EDB_INVALID_RECORD")
	}
	r.raw = []byte(s.ColumnText(6))
	canonical, err := canonicalCandidate(r.raw, b.Def.Schema, false)
	if err != nil || string(canonical) != string(r.raw) {
		return r, rejection("EDB_INVALID_RECORD")
	}
	if b.Def.Schema.TTL.Mode == "Disabled" && r.expiry != nil || b.Def.Schema.TTL.Mode == "Required" && r.expiry == nil {
		return r, rejection("EDB_INVALID_RECORD")
	}
	if r.expiry != nil && b.Def.Schema.TTL.MaxLifetime > 0 && time.UnixMicro(*r.expiry).After(time.UnixMicro(r.created).Add(b.Def.Schema.TTL.MaxLifetime)) {
		return r, rejection("EDB_INVALID_RECORD")
	}
	if r.expiry != nil && (*r.expiry <= 0 || *r.expiry > 253402300799999999) {
		return r, rejection("EDB_INVALID_RECORD")
	}
	if len(r.raw) > MaxDocumentBytes {
		return r, rejection("EDB_INVALID_RECORD")
	}
	if s.Step() {
		return r, rejection("EDB_INVALID_RECORD")
	}
	return r, s.Err()
}
func decodeRecord[T any](s Schema[T], r storedRecord) (Record[T], error) {
	value, e := s.Decode(r.raw)
	if e != nil {
		return Record[T]{}, rejection("EDB_INVALID_RECORD")
	}
	var expiry *time.Time
	if r.expiry != nil {
		x := time.UnixMicro(*r.expiry).UTC()
		expiry = &x
	}
	return Record[T]{r.id, r.revision, r.schema, time.UnixMicro(r.created).UTC(), time.UnixMicro(r.updated).UTC(), expiry, value}, nil
}

// Get returns a validated detached record from a bounded read snapshot.
func (c *Collection[T]) Get(ctx context.Context, id RecordID) (Record[T], error) {
	if e := rejectReentry(ctx, c.db); e != nil {
		return Record[T]{}, e
	}
	if !id.Valid() {
		return Record[T]{}, rejection(ioerrors.CodeInvalidArgument)
	}
	var result Record[T]
	e := c.db.engine.Read(ctx, func(conn *sqlite3.Conn) error {
		now, e := c.db.readTime(ctx, c.binding)
		if e != nil {
			return e
		}
		r, e := c.db.visibleStored(conn, c.binding, id, now)
		if e != nil {
			return e
		}
		result, e = decodeRecord(c.schema, r)
		return e
	})
	if e != nil {
		return Record[T]{}, e
	}
	return result, nil
}

// Exists distinguishes normal missing records from actual validation/storage errors.
func (c *Collection[T]) Exists(ctx context.Context, id RecordID) (bool, error) {
	_, e := c.Get(ctx, id)
	if ioerrors.CodeOf(e) == ioerrors.CodeNotFound {
		return false, nil
	}
	return e == nil, e
}

type mutationKind uint8

const (
	insertMutation mutationKind = iota
	replaceMutation
	deleteMutation
	expiryMutation
	expireMutation
)

type mutationRequest struct {
	expiry  ExpiryOptions
	kind    mutationKind
	binding catalogCollection
	id      RecordID
	guard   Revision
	raw     []byte
}

func canonicalCandidate(raw []byte, d descriptor, create bool) ([]byte, error) {
	v, e := strictJSON(raw)
	if e != nil {
		return nil, e
	}
	m, ok := v.(map[string]any)
	if !ok {
		return nil, rejection("EDB_VALIDATION_FAILED")
	}
	if e = validateObject(m, d.Fields, create); e != nil {
		return nil, e
	}
	normalizeObject(m, d.Fields)
	if e = runValidator(m, d); e != nil {
		return nil, e
	}
	b, e := json.Marshal(m)
	if e != nil || len(b) > MaxDocumentBytes {
		return nil, rejection("EDB_LIMIT")
	}
	return b, nil
}

// applyMutation is the single internal authoritative document mutation executor.
// Bootstrap/maintenance are separate controlled paths; no public raw SQL exists.
func (d *Database) applyMutation(conn *sqlite3.Conn, q mutationRequest) (storedRecord, error) {
	var zero storedRecord
	if !q.id.Valid() {
		return zero, rejection(ioerrors.CodeInvalidArgument)
	}
	var current storedRecord
	nowTime, e := d.visibilityTime(q.binding)
	if e != nil {
		return zero, e
	}
	if q.kind != insertMutation {
		if !q.guard.Valid() || q.guard.generation != d.Metadata().GenerationID {
			return zero, rejection("EDB_REVISION_CONFLICT")
		}
		current, e = readStored(conn, q.binding, q.id, d.Metadata().GenerationID)
		if e != nil {
			return zero, e
		}
		if (q.kind == expireMutation && visibleAt(current, nowTime)) || (q.kind != expireMutation && !visibleAt(current, nowTime)) {
			return zero, rejection("NOT_FOUND")
		}
		if current.revision != q.guard {
			return zero, rejection("EDB_REVISION_CONFLICT")
		}
	}
	if q.kind == deleteMutation || q.kind == expireMutation {
		e = execBound(conn, "DELETE FROM "+q.binding.Physical+" WHERE id=?", q.id[:])
		return current, e
	}
	if q.kind == expiryMutation {
		q.raw = current.raw
	}
	if e = d.checkRecordSize(q.raw); e != nil {
		return zero, e
	}
	raw, e := canonicalCandidate(q.raw, q.binding.Def.Schema, q.kind == insertMutation)
	if e != nil {
		return zero, e
	}
	if q.kind == replaceMutation {
		raw, e = d.retainProtectedWire(q.binding, q.id, raw, current.raw)
		if e != nil {
			return zero, e
		}
		old, err := strictJSON(current.raw)
		if err != nil {
			return zero, rejection("EDB_INVALID_RECORD")
		}
		candidate, err := strictJSON(raw)
		if err != nil {
			return zero, err
		}
		if err = checkImmutable(old, candidate, q.binding.Def.Schema.Fields); err != nil {
			return zero, err
		}
	}
	if e = d.authenticateProtected(q.binding, q.id, raw, current.raw); e != nil {
		return zero, e
	}
	var expiry *int64
	if q.kind == insertMutation {
		expiry, e = expiryAt(q.binding.Def.Schema.TTL, q.expiry, nowTime, nowTime)
	} else {
		expiry = current.expiry
		if q.kind == expiryMutation {
			expiry, e = expiryAt(q.binding.Def.Schema.TTL, q.expiry, nowTime, time.UnixMicro(current.created))
		}
	}
	if e != nil {
		return zero, e
	}
	sameExpiry := expiry == nil && current.expiry == nil || expiry != nil && current.expiry != nil && *expiry == *current.expiry
	if q.kind != insertMutation && string(raw) == string(current.raw) && sameExpiry {
		return current, nil
	}
	if e = d.growthPreflight(conn, len(raw)); e != nil {
		return zero, e
	}
	if q.kind == insertMutation || q.kind == replaceMutation {
		if e = d.removeExpiredConflicts(conn, q, raw, nowTime); e != nil {
			return zero, e
		}
	}
	token, e := NewRecordID()
	if e != nil {
		return zero, rejection("EDB_IDENTITY_UNAVAILABLE")
	}
	now := nowTime.UnixMicro()
	if now <= 0 {
		return zero, rejection("EDB_CLOCK_UNAVAILABLE")
	}
	r := storedRecord{id: q.id, revision: Revision{d.Metadata().GenerationID, token}, created: now, updated: now, schema: q.binding.Def.Schema.Version, raw: raw, expiry: expiry}
	if q.kind == insertMutation {
		e = execBound(conn, "INSERT INTO "+q.binding.Physical+"(id,revision,created_at,updated_at,schema_version,expires_at,payload) VALUES(?,?,?,?,?,?,?)", r.id[:], token[:], r.created, r.updated, int64(r.schema), expiryBind(r.expiry), string(raw))
	} else {
		r.created = current.created
		r.expiry = expiry
		if now < current.updated {
			r.updated = current.updated
		}
		e = execBound(conn, "UPDATE "+q.binding.Physical+" SET revision=?,updated_at=?,expires_at=?,payload=? WHERE id=?", token[:], r.updated, expiryBind(r.expiry), string(raw), r.id[:])
	}
	return r, e
}
func (d *Database) executeMutation(ctx context.Context, q mutationRequest, mc MutationContext, finalize func(storedRecord) error) (storedRecord, error) {
	if e := rejectReentry(ctx, d); e != nil {
		return storedRecord{}, e
	}
	unlock, e := d.writerKeyPolicy(ctx)
	if e != nil {
		return storedRecord{}, e
	}
	defer unlock()
	frozen, e := freezeMutationContext(mc)
	if e != nil {
		return storedRecord{}, e
	}
	var provisional storedRecord
	outcome, e := d.engine.Write(ctx, func(conn *sqlite3.Conn) error {
		var err error
		provisional, err = d.applyMutation(conn, q)
		if err == nil && finalize != nil {
			err = finalize(provisional)
		}
		return err
	})
	if ioerrors.CodeOf(e) == "EDB_STORAGE_FULL" {
		d.storageFull.Store(true)
	}
	if e != nil || outcome != engine.Committed {
		if e == nil {
			e = rejection("EDB_COMMIT_OUTCOME_UNKNOWN")
		}
		return storedRecord{}, e
	}
	if q.kind == insertMutation || q.kind == deleteMutation || provisional.revision != q.guard {
		d.observe(frozen, 1)
	}
	return provisional, nil
}

// Insert is create-only. Zero ID requests a new UUIDv7; duplicates never overwrite.
func (c *Collection[T]) Insert(ctx context.Context, value T, o InsertOptions) (Record[T], error) {
	if e := rejectReentry(ctx, c.db); e != nil {
		return Record[T]{}, e
	}
	raw, e := c.schema.Encode(value, true)
	if e != nil {
		return Record[T]{}, e
	}
	id := o.ID
	if id == (RecordID{}) {
		id, e = NewRecordID()
		if e != nil {
			return Record[T]{}, rejection("EDB_IDENTITY_UNAVAILABLE")
		}
	}
	var result Record[T]
	_, e = c.db.executeMutation(ctx, mutationRequest{kind: insertMutation, binding: c.binding, id: id, raw: raw, expiry: freezeExpiry(o.Expiry)}, o.Mutation, func(r storedRecord) error { var err error; result, err = decodeRecord(c.schema, r); return err })
	if e != nil {
		return Record[T]{}, e
	}
	return result, nil
}

// Replace validates the complete candidate and checks the generation/revision
// against authoritative state in the same writer transaction. It preserves expiry.
func (c *Collection[T]) Replace(ctx context.Context, id RecordID, guard Revision, value T, mc MutationContext) (Record[T], error) {
	if e := rejectReentry(ctx, c.db); e != nil {
		return Record[T]{}, e
	}
	raw, e := c.schema.Encode(value, false)
	if e != nil {
		return Record[T]{}, e
	}
	var result Record[T]
	_, e = c.db.executeMutation(ctx, mutationRequest{kind: replaceMutation, binding: c.binding, id: id, guard: guard, raw: raw}, mc, func(r storedRecord) error { var err error; result, err = decodeRecord(c.schema, r); return err })
	if e != nil {
		return Record[T]{}, e
	}
	return result, nil
}

// Delete requires the exact current opaque guard; it never blindly deletes.
func (c *Collection[T]) Delete(ctx context.Context, id RecordID, guard Revision, mc MutationContext) error {
	_, e := c.db.executeMutation(ctx, mutationRequest{kind: deleteMutation, binding: c.binding, id: id, guard: guard}, mc, nil)
	return e
}

func checkImmutable(old, candidate any, fields []fieldDescriptor) error {
	oldObject, oldOK := old.(map[string]any)
	newObject, newOK := candidate.(map[string]any)
	for _, f := range fields {
		k := leaf(f.Path)
		a, aok := oldObject[k]
		b, bok := newObject[k]
		if !oldOK {
			aok = false
		}
		if !newOK {
			bok = false
		}
		if f.Immutable && (aok != bok || hash(a) != hash(b)) {
			return rejection("EDB_IMMUTABLE_CONFLICT")
		}
		if f.Kind == "object" {
			if e := checkImmutable(a, b, f.Children); e != nil {
				return e
			}
		}
	}
	return nil
}

func expiryBind(p *int64) any {
	if p == nil {
		return nil
	}
	return *p
}
