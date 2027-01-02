package ioedb

import (
	"context"
	"sync"
	"sync/atomic"
	"time"

	engine "github.com/dshkandevich/io-goedb/internal/sqlite"
	"github.com/ncruces/go-sqlite3"
	ioerrors "gitlab.p0w.ru/adm/go-libs/go-ioerrors"
)

// Outcome distinguishes known no effect, confirmed commit and unknown outcome.
type Outcome = engine.Outcome

const (
	NotApplied = engine.NotApplied
	Committed  = engine.Committed
	Unknown    = engine.Unknown
)

// CommitMetadata is bounded best-effort correlation, not an audit or durable event.
// It intentionally carries no payload, query values or caller metadata strings.
type CommitMetadata struct {
	Reason      string
	DatabaseID  DatabaseID
	OperationID OperationID
	Mutations   int
}
type txContextKey struct{}
type txFailure struct{ err error }
type txState struct {
	firstFailure               atomic.Pointer[txFailure]
	readTime                   time.Time
	mu                         sync.Mutex
	db                         *Database
	conn                       *sqlite3.Conn
	ctx                        context.Context
	write, closed              bool
	poison                     error
	operations, bytes, changes int
	mutation                   MutationContext
}

// ReadTx is callback-scoped; never retain it, reenter the DB or use parallel goroutines.
type ReadTx struct{ state *txState }

// WriteTx exposes provisional operations finalized only on confirmed transaction commit.
type WriteTx struct{ state *txState }

// Transaction is a sealed scoped connection capability; external implementations cannot exist.
type Transaction interface{ transaction() *txState }

func (t *ReadTx) transaction() *txState  { return t.state }
func (t *WriteTx) transaction() *txState { return t.state }

// TxCollection binds a collection to one scoped managed snapshot/transaction.
type TxCollection[T any] struct {
	collection *Collection[T]
	state      *txState
}

// Bind rejects cross-DB collections; callback context must be used for all methods.
func Bind[T any](tx Transaction, c *Collection[T]) (*TxCollection[T], error) {
	if tx == nil || c == nil {
		return nil, rejection("EDB_TX_INVALID")
	}
	s := tx.transaction()
	if s == nil || s.db != c.db {
		return nil, rejection("EDB_TX_SCOPE")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil, rejection("EDB_TX_CLOSED")
	}
	return &TxCollection[T]{c, s}, nil
}
func rejectReentry(ctx context.Context, d *Database) error {
	if s, ok := ctx.Value(txContextKey{}).(*txState); ok && s.db == d {
		return rejection("EDB_TX_REENTRY")
	}
	return nil
}
func (s *txState) enter(ctx context.Context, write bool) (func(), error) {
	if ctx.Value(txContextKey{}) != s {
		return nil, rejection("EDB_TX_CONTEXT")
	}
	if !s.mu.TryLock() {
		return nil, rejection("EDB_TX_CONCURRENT")
	}
	if s.closed {
		s.mu.Unlock()
		return nil, rejection("EDB_TX_CLOSED")
	}
	if e := ctx.Err(); e != nil {
		s.mu.Unlock()
		return nil, e
	}
	if write && !s.write {
		s.mu.Unlock()
		return nil, rejection("EDB_TX_READ_ONLY")
	}
	if failure := s.firstFailure.Load(); failure != nil {
		s.mu.Unlock()
		return nil, failure.err
	}
	if s.poison != nil {
		s.mu.Unlock()
		return nil, s.poison
	}
	return s.mu.Unlock, nil
}
func (d *Database) ReadTx(ctx context.Context, fn func(context.Context, *ReadTx) error) error {
	if fn == nil {
		return rejection("INVALID_ARGUMENT")
	}
	if e := rejectReentry(ctx, d); e != nil {
		return e
	}
	return d.engine.Read(ctx, func(conn *sqlite3.Conn) error {
		bounded, cancel := context.WithTimeout(ctx, d.transactionTimeout())
		defer cancel()
		state := &txState{db: d, conn: conn}
		state.ctx = context.WithValue(bounded, txContextKey{}, state)
		defer func() { state.mu.Lock(); state.closed = true; state.mu.Unlock() }()
		return fn(state.ctx, &ReadTx{state})
	})
}
func (d *Database) WriteTx(ctx context.Context, mc MutationContext, fn func(context.Context, *WriteTx) error) (Outcome, error) {
	if fn == nil {
		return NotApplied, rejection("INVALID_ARGUMENT")
	}
	if e := rejectReentry(ctx, d); e != nil {
		return NotApplied, e
	}
	unlock, e := d.writerKeyPolicy(ctx)
	if e != nil {
		return NotApplied, e
	}
	defer unlock()
	frozen, e := freezeMutationContext(mc)
	if e != nil {
		return NotApplied, e
	}
	var state *txState
	outcome, e := d.engine.Write(ctx, func(conn *sqlite3.Conn) error {
		bounded, cancel := context.WithTimeout(ctx, d.transactionTimeout())
		defer cancel()
		state = &txState{db: d, conn: conn, write: true, mutation: frozen}
		state.ctx = context.WithValue(bounded, txContextKey{}, state)
		defer func() { state.mu.Lock(); state.closed = true; state.mu.Unlock() }()
		err := fn(state.ctx, &WriteTx{state})
		state.mu.Lock()
		defer state.mu.Unlock()
		if err != nil {
			return err
		}
		if failure := state.firstFailure.Load(); failure != nil {
			return failure.err
		}
		return state.poison
	})
	if ioerrors.CodeOf(e) == "EDB_STORAGE_FULL" {
		d.storageFull.Store(true)
	}
	if outcome == Committed && e == nil && state != nil && state.changes > 0 {
		d.observe(frozen, state.changes)
	}
	return outcome, e
}
func (d *Database) observe(mc MutationContext, n int) {
	if d.observer == nil || n == 0 {
		return
	}
	defer func() {
		if recover() != nil {
			d.observerDropped.Add(1)
		}
	}()
	select {
	case d.observer <- CommitMetadata{Reason: observerReason(mc), DatabaseID: d.Metadata().DatabaseID, OperationID: mc.OperationID, Mutations: n}:
	default:
		d.observerDropped.Add(1)
	}
}

// ObserverDropped counts best-effort handoff drops (including closed consumer channel).
func (d *Database) ObserverDropped() uint64 { return d.observerDropped.Load() }

func (c *TxCollection[T]) Get(ctx context.Context, id RecordID) (Record[T], error) {
	unlock, e := c.state.enter(ctx, false)
	if e != nil {
		return Record[T]{}, e
	}
	defer unlock()
	if !id.Valid() {
		return Record[T]{}, rejection("INVALID_ARGUMENT")
	}
	now, e := c.state.db.readTime(ctx, c.collection.binding)
	if e != nil {
		return Record[T]{}, e
	}
	r, e := c.state.db.visibleStored(c.state.conn, c.collection.binding, id, now)
	if e != nil {
		return Record[T]{}, e
	}
	return decodeRecord(c.collection.schema, r)
}
func (c *TxCollection[T]) Exists(ctx context.Context, id RecordID) (bool, error) {
	_, e := c.Get(ctx, id)
	if isMissingError(e) {
		return false, nil
	}
	return e == nil, e
}
func (c *TxCollection[T]) Find(ctx context.Context, q Query) (Page[T], error) {
	unlock, e := c.state.enter(ctx, false)
	if e != nil {
		return Page[T]{}, e
	}
	defer unlock()
	return c.collection.findOn(ctx, c.state.conn, q)
}
func (c *TxCollection[T]) mutate(ctx context.Context, kind mutationKind, id RecordID, guard Revision, value *T, expiry ExpiryOptions) (Record[T], error) {
	unlock, e := c.state.enter(ctx, true)
	if e != nil {
		c.state.failMutation(e)
		return Record[T]{}, e
	}
	defer unlock()
	s := c.state
	fail := func(err error) (Record[T], error) { s.failMutation(err); s.poison = err; return Record[T]{}, err }
	s.operations++
	if s.operations > s.db.resources.BatchRecords {
		return fail(rejection("EDB_BATCH_LIMIT"))
	}
	if kind == insertMutation && id == (RecordID{}) {
		id, e = NewRecordID()
		if e != nil {
			return fail(e)
		}
	}
	var raw []byte
	if value != nil {
		raw, e = c.collection.schema.Encode(*value, kind == insertMutation)
		if e != nil {
			return fail(e)
		}
		s.bytes += len(raw)
		if s.bytes > s.db.resources.BatchBytes {
			return fail(rejection("EDB_BATCH_LIMIT"))
		}
	}
	r, e := s.db.applyMutation(s.conn, mutationRequest{kind: kind, binding: c.collection.binding, id: id, guard: guard, raw: raw, expiry: expiry})
	if e != nil {
		return fail(e)
	}
	if kind == deleteMutation {
		s.changes++
		return Record[T]{}, nil
	}
	result, e := decodeRecord(c.collection.schema, r)
	if e != nil {
		return fail(e)
	}
	// applyMutation marks no-op by returning the unchanged original revision.
	if kind == insertMutation || r.revision != guard {
		s.changes++
	}
	return result, nil
}
func (c *TxCollection[T]) Insert(ctx context.Context, value T, o InsertOptions) (Record[T], error) {
	if o.Mutation != (MutationContext{}) {
		e := rejection("EDB_TX_MUTATION_CONTEXT")
		c.state.failMutation(e)
		return Record[T]{}, e
	}
	return c.mutate(ctx, insertMutation, o.ID, Revision{}, &value, freezeExpiry(o.Expiry))
}
func (c *TxCollection[T]) Replace(ctx context.Context, id RecordID, guard Revision, value T, mc MutationContext) (Record[T], error) {
	if mc != (MutationContext{}) {
		e := rejection("EDB_TX_MUTATION_CONTEXT")
		c.state.failMutation(e)
		return Record[T]{}, e
	}
	return c.mutate(ctx, replaceMutation, id, guard, &value, ExpiryOptions{})
}
func (c *TxCollection[T]) Delete(ctx context.Context, id RecordID, guard Revision, mc MutationContext) error {
	if mc != (MutationContext{}) {
		e := rejection("EDB_TX_MUTATION_CONTEXT")
		c.state.failMutation(e)
		return e
	}
	_, e := c.mutate(ctx, deleteMutation, id, guard, nil, ExpiryOptions{})
	return e
}

func isMissingError(e error) bool { return ioerrors.CodeOf(e) == ioerrors.CodeNotFound }

func observerReason(mc MutationContext) string {
	if mc.Reason == "Expired" {
		return "Expired"
	}
	return "Mutation"
}

func (s *txState) failMutation(e error) {
	if s.write && e != nil {
		s.firstFailure.CompareAndSwap(nil, &txFailure{e})
	}
}
