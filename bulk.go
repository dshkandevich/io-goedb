package ioedb

import (
	"context"
	engine "github.com/dshkandevich/io-goedb/internal/sqlite"
	"github.com/ncruces/go-sqlite3"
	"strings"
)

// ManyResult distinguishes missing from a real read/integrity error.
type ManyResult[T any] struct {
	Found  bool
	Record Record[T]
}

func (c *Collection[T]) GetMany(ctx context.Context, ids []RecordID) ([]ManyResult[T], error) {
	if e := rejectReentry(ctx, c.db); e != nil {
		return nil, e
	}
	if len(ids) > c.db.resources.BatchRecords {
		return nil, rejection("EDB_BATCH_LIMIT")
	}
	frozen := append([]RecordID(nil), ids...)
	out := make([]ManyResult[T], len(ids))
	e := c.db.engine.Read(ctx, func(conn *sqlite3.Conn) error {
		now, e := c.db.visibilityTime(c.binding)
		if e != nil {
			return e
		}
		bytes := 0
		for i, id := range frozen {
			if !id.Valid() {
				return rejection("INVALID_ARGUMENT")
			}
			stored, e := c.db.visibleStored(conn, c.binding, id, now)
			if isMissingError(e) {
				continue
			}
			if e != nil {
				return e
			}
			record, e := decodeRecord(c.schema, stored)
			if e != nil {
				return e
			}
			bytes += len(stored.raw)
			if bytes > c.db.resources.ResultBytes {
				return rejection("EDB_RESULT_LIMIT")
			}
			out[i] = ManyResult[T]{true, record}
		}
		return nil
	})
	if e != nil {
		return nil, e
	}
	return out, nil
}

// Operation is a typed prepared document mutation, never a public SQL/callback hook.
type Operation struct {
	db      *Database
	request mutationRequest
	err     error
}

// MutationResult contains committed metadata only. Batch returns none on failure/unknown.
type MutationResult struct {
	ID       RecordID
	Revision Revision
}

// BatchError safely identifies the failed zero-based operation without payload/SQL.
type BatchError struct {
	Index int
	cause error
}

func (e *BatchError) Error() string { return "atomic batch operation rejected" }
func (e *BatchError) Unwrap() error { return e.cause }
func InsertOp[T any](c *Collection[T], id RecordID, value T, expiry ...ExpiryOptions) Operation {
	var ex ExpiryOptions
	if len(expiry) > 1 {
		return Operation{err: rejection("EDB_EXPIRY_OPTIONS")}
	}
	if len(expiry) == 1 {
		ex = freezeExpiry(expiry[0])
	}
	raw, e := c.schema.Encode(value, true)
	if id == (RecordID{}) && e == nil {
		id, e = NewRecordID()
	}
	return Operation{c.db, mutationRequest{kind: insertMutation, binding: c.binding, id: id, raw: raw, expiry: ex}, e}
}
func ReplaceOp[T any](c *Collection[T], id RecordID, guard Revision, value T) Operation {
	raw, e := c.schema.Encode(value, false)
	return Operation{c.db, mutationRequest{kind: replaceMutation, binding: c.binding, id: id, guard: guard, raw: raw}, e}
}
func DeleteOp[T any](c *Collection[T], id RecordID, guard Revision) Operation {
	return Operation{db: c.db, request: mutationRequest{kind: deleteMutation, binding: c.binding, id: id, guard: guard}}
}
func (d *Database) Batch(ctx context.Context, mc MutationContext, operations ...Operation) ([]MutationResult, Outcome, error) {
	if e := d.bulkPreflight(ctx, len(operations)); e != nil {
		return nil, NotApplied, e
	}
	frozen := append([]Operation(nil), operations...)
	seen := map[string]bool{}
	bytes := 0
	for i, op := range frozen {
		if e := ctx.Err(); e != nil {
			return nil, NotApplied, e
		}
		if op.err != nil {
			return nil, NotApplied, &BatchError{i, op.err}
		}
		if op.db != d {
			return nil, NotApplied, &BatchError{i, rejection("EDB_TX_SCOPE")}
		}
		if !op.request.id.Valid() {
			return nil, NotApplied, &BatchError{i, rejection("INVALID_ARGUMENT")}
		}
		key := op.request.binding.ID.String() + "/" + op.request.id.String()
		if seen[key] {
			return nil, NotApplied, &BatchError{i, rejection("EDB_BATCH_DUPLICATE")}
		}
		seen[key] = true
		if len(op.request.raw) > d.resources.BatchBytes-bytes {
			return nil, NotApplied, rejection("EDB_BATCH_LIMIT")
		}
		bytes += len(op.request.raw)
	}
	provisional := make([]MutationResult, len(frozen))
	outcome, e := d.WriteTx(ctx, mc, func(scoped context.Context, tx *WriteTx) error {
		for i, op := range frozen {
			r, err := d.applyMutation(tx.state.conn, op.request)
			if err != nil {
				return &BatchError{i, engine.SafeError(err)}
			}
			provisional[i] = MutationResult{r.id, r.revision}
			if op.request.kind != replaceMutation || r.revision != op.request.guard {
				tx.state.changes++
			}
		}
		return nil
	})
	if e != nil || outcome != Committed {
		return nil, outcome, e
	}
	return provisional, outcome, nil
}

type InsertItem[T any] struct {
	Expiry ExpiryOptions
	ID     RecordID
	Value  T
}
type ReplaceItem[T any] struct {
	ID       RecordID
	Revision Revision
	Value    T
}
type DeleteItem struct {
	ID       RecordID
	Revision Revision
}

// prepareBulk enforces library-owned preparation budgets before proportional
// allocation and between documents. User codecs remain cooperative within one
// Encode; cancellation is checked again before retaining its result.
func (d *Database) prepareBulk(ctx context.Context, count int, prepare func(int) Operation) ([]Operation, error) {
	if e := d.bulkPreflight(ctx, count); e != nil {
		return nil, e
	}
	ops := make([]Operation, count)
	bytes := 0
	for i := range ops {
		if e := ctx.Err(); e != nil {
			return nil, e
		}
		op := prepare(i)
		if op.err != nil {
			return nil, &BatchError{i, op.err}
		}
		if e := ctx.Err(); e != nil {
			return nil, e
		}
		// Subtraction is safe because bytes is maintained in [0, BatchBytes].
		if len(op.request.raw) > d.resources.BatchBytes-bytes {
			return nil, rejection("EDB_BATCH_LIMIT")
		}
		bytes += len(op.request.raw)
		ops[i] = op
	}
	return ops, nil
}
func (d *Database) bulkPreflight(ctx context.Context, count int) error {
	if e := rejectReentry(ctx, d); e != nil {
		return e
	}
	if e := ctx.Err(); e != nil {
		return e
	}
	if count < 1 || count > d.resources.BatchRecords {
		return rejection("EDB_BATCH_LIMIT")
	}
	return nil
}
func (c *Collection[T]) InsertMany(ctx context.Context, items []InsertItem[T], mc MutationContext) ([]Record[T], error) {
	ops, e := c.db.prepareBulk(ctx, len(items), func(i int) Operation { x := items[i]; return InsertOp(c, x.ID, x.Value, x.Expiry) })
	if e != nil {
		return nil, e
	}
	return c.many(ctx, ops, mc)
}
func (c *Collection[T]) ReplaceMany(ctx context.Context, items []ReplaceItem[T], mc MutationContext) ([]Record[T], error) {
	ops, e := c.db.prepareBulk(ctx, len(items), func(i int) Operation { x := items[i]; return ReplaceOp(c, x.ID, x.Revision, x.Value) })
	if e != nil {
		return nil, e
	}
	return c.many(ctx, ops, mc)
}
func (c *Collection[T]) DeleteMany(ctx context.Context, items []DeleteItem, mc MutationContext) error {
	ops, e := c.db.prepareBulk(ctx, len(items), func(i int) Operation { x := items[i]; return DeleteOp(c, x.ID, x.Revision) })
	if e != nil {
		return e
	}
	_, _, e = c.db.Batch(ctx, mc, ops...)
	return e
}
func (c *Collection[T]) many(ctx context.Context, ops []Operation, mc MutationContext) ([]Record[T], error) {
	if e := c.db.bulkPreflight(ctx, len(ops)); e != nil {
		return nil, e
	}
	seen := map[RecordID]bool{}
	bytes := 0
	for i, o := range ops {
		if e := ctx.Err(); e != nil {
			return nil, e
		}
		if o.err != nil {
			return nil, &BatchError{i, o.err}
		}
		if seen[o.request.id] {
			return nil, rejection("EDB_BATCH_DUPLICATE")
		}
		seen[o.request.id] = true
		if len(o.request.raw) > c.db.resources.BatchBytes-bytes {
			return nil, rejection("EDB_BATCH_LIMIT")
		}
		bytes += len(o.request.raw)
	}
	provisional := make([]Record[T], len(ops))
	outcome, e := c.db.WriteTx(ctx, mc, func(scoped context.Context, tx *WriteTx) error {
		for i, o := range ops {
			r, e := c.db.applyMutation(tx.state.conn, o.request)
			if e != nil {
				return &BatchError{i, engine.SafeError(e)}
			}
			provisional[i], e = decodeRecord(c.schema, r)
			if e != nil {
				return &BatchError{i, engine.SafeError(e)}
			}
			if o.request.kind != replaceMutation || r.revision != o.request.guard {
				tx.state.changes++
			}
		}
		return nil
	})
	if e != nil || outcome != Committed {
		return nil, e
	}
	return provisional, nil
}

// GetOrCreate is atomic by explicit RecordID. Existing visible row is unchanged.
func (c *Collection[T]) GetOrCreate(ctx context.Context, id RecordID, value T, mc MutationContext) (Record[T], bool, error) {
	return c.getOrCreate(ctx, id, "", nil, value, mc)
}

// GetOrCreateUnique targets exactly one declared native unique key/tuple. Nil or
// absent key operands are invalid; supplied default must match the key/predicate.
func (c *Collection[T]) GetOrCreateUnique(ctx context.Context, index string, key []any, value T, mc MutationContext) (Record[T], bool, error) {
	return c.getOrCreate(ctx, RecordID{}, index, key, value, mc)
}
func (c *Collection[T]) getOrCreate(ctx context.Context, id RecordID, indexName string, key []any, value T, mc MutationContext) (Record[T], bool, error) {
	if e := rejectReentry(ctx, c.db); e != nil {
		return Record[T]{}, false, e
	}
	raw, e := c.schema.Encode(value, true)
	if e != nil {
		return Record[T]{}, false, e
	}
	var query string
	var args []any
	if indexName != "" {
		x, ok := c.binding.Indexes[indexName]
		if !ok || !x.Spec.Unique || len(key) != len(x.Spec.Fields) {
			return Record[T]{}, false, rejection("EDB_UNIQUE_KEY_INVALID")
		}
		var clauses []string
		candidate, _ := strictJSON(raw)
		for i, k := range x.Spec.Fields {
			expr, _, fd, err := scalarExpression(c.schema.desc.Fields, k.Path, "")
			if err != nil {
				return Record[T]{}, false, err
			}
			v, err := operand(queryLiteral(key[i]), fd)
			if err != nil {
				return Record[T]{}, false, err
			}
			if hash(pathValue(candidate, k.Path)) != hash(v) {
				return Record[T]{}, false, rejection("EDB_UNIQUE_KEY_MISMATCH")
			}
			col := k.Collation
			if col == "" {
				col = "BINARY"
			}
			clauses = append(clauses, expr+" COLLATE "+col+"=?")
			args = append(args, bindValue(v))
		}
		for _, p := range x.Spec.Partial {
			expr, typ, fd, err := scalarExpression(c.schema.desc.Fields, p.Path, "")
			if err != nil {
				return Record[T]{}, false, err
			}
			clause, err := partialSQL(expr, typ, fd, p)
			if err != nil {
				return Record[T]{}, false, err
			}
			clauses = append(clauses, clause)
		}
		query = "SELECT id FROM " + c.binding.Physical + " WHERE " + strings.Join(clauses, " AND ") + " LIMIT 2"
		// Candidate membership is checked with SQLite using the identical native predicate.
		if len(x.Spec.Partial) > 0 {
			for _, p := range x.Spec.Partial {
				fd, err := schemaPath(c.schema.desc.Fields, p.Path)
				if err != nil {
					return Record[T]{}, false, err
				}
				v := pathValue(candidate, p.Path)
				if p.Operator == "Eq" {
					want, _ := strictJSON(p.Value)
					if hash(v) != hash(want) {
						return Record[T]{}, false, rejection("EDB_UNIQUE_KEY_MISMATCH")
					}
				} else {
					_ = fd
					return Record[T]{}, false, rejection("EDB_UNIQUE_KEY_PREDICATE_UNSUPPORTED")
				}
			}
		}
	} else if !id.Valid() {
		return Record[T]{}, false, rejection("INVALID_ARGUMENT")
	}
	var provisional Record[T]
	created := false
	outcome, e := c.db.WriteTx(ctx, mc, func(scoped context.Context, tx *WriteTx) error {
		target := id
		if query != "" {
			s, _, err := tx.state.conn.Prepare(query)
			if err != nil {
				return err
			}
			if err = bindStatement(s, args); err != nil {
				s.Close()
				return err
			}
			if s.Step() {
				if target.UnmarshalBinary(s.ColumnBlob(0, nil)) != nil {
					s.Close()
					return rejection("EDB_INVALID_RECORD")
				}
				if s.Step() {
					s.Close()
					return rejection("EDB_UNIQUE_KEY_AMBIGUOUS")
				}
			}
			err = s.Err()
			s.Close()
			if err != nil {
				return err
			}
		}
		if target.Valid() {
			now, err := c.db.visibilityTime(c.binding)
			if err != nil {
				return err
			}
			r, err := c.db.visibleStored(tx.state.conn, c.binding, target, now)
			if err == nil {
				provisional, err = decodeRecord(c.schema, r)
				return err
			}
			if !isMissingError(err) {
				return err
			}
		}
		if indexName != "" {
			var err error
			target, err = NewRecordID()
			if err != nil {
				return err
			}
		}
		r, err := c.db.applyMutation(tx.state.conn, mutationRequest{kind: insertMutation, binding: c.binding, id: target, raw: raw})
		if err != nil {
			return err
		}
		provisional, err = decodeRecord(c.schema, r)
		if err == nil {
			created = true
			tx.state.changes++
		}
		return err
	})
	if e != nil || outcome != Committed {
		return Record[T]{}, false, e
	}
	return provisional, created, nil
}
