package ioedb

import (
	"context"
	"errors"
	"sync"
	"testing"

	ioerrors "gitlab.p0w.ru/adm/go-libs/go-ioerrors"
)

func TestTransactionsSnapshotPoisonAndScope(t *testing.T) {
	ctx := context.Background()
	d, c, _, _ := basicDatabase(t)
	other, e := BindCollection(d, "two", "items", basicSchema(t))
	if e != nil {
		t.Fatal(e)
	}
	r, e := c.Insert(ctx, basicModel{Name: "item", Value: 1}, InsertOptions{})
	if e != nil {
		t.Fatal(e)
	}
	var escaped *TxCollection[basicModel]
	var escapedCtx context.Context
	outcome, e := d.WriteTx(ctx, MutationContext{}, func(scoped context.Context, tx *WriteTx) error {
		tc, err := Bind(tx, c)
		if err != nil {
			return err
		}
		escaped = tc
		escapedCtx = scoped
		to, err := Bind(tx, other)
		if err != nil {
			return err
		}
		if _, err = c.Get(scoped, r.ID); ioerrors.CodeOf(err) != "EDB_TX_REENTRY" {
			return errors.New("ordinary reentry accepted")
		}
		if _, err = d.WriteTx(scoped, MutationContext{}, func(context.Context, *WriteTx) error { return nil }); err == nil {
			return errors.New("nested accepted")
		}
		got, err := tc.Get(scoped, r.ID)
		if err != nil {
			return err
		}
		got.Value.Value = 2
		if _, err = tc.Replace(scoped, got.ID, got.Revision, got.Value, MutationContext{}); err != nil {
			return err
		}
		own, err := tc.Get(scoped, r.ID)
		if err != nil || own.Value.Value != 2 {
			return errors.New("no read own writes")
		}
		if _, err = to.Insert(scoped, basicModel{Name: "rollback"}, InsertOptions{}); err != nil {
			return err
		}
		_, _ = tc.Insert(scoped, basicModel{Name: "invalid"}, InsertOptions{ID: r.ID})
		return nil
	})
	if e == nil || outcome != NotApplied {
		t.Fatal("ignored mutation did not poison", outcome, e)
	}
	got, e := c.Get(ctx, r.ID)
	if e != nil || got.Value.Value != 1 {
		t.Fatal("partial multi-collection commit")
	}
	if _, e = escaped.Get(escapedCtx, r.ID); e == nil {
		t.Fatal("escaped scope")
	}
	firstRead := make(chan struct{})
	writerDone := make(chan struct{})
	writerErr := make(chan error, 1)
	go func() {
		<-firstRead
		_, err := c.Replace(ctx, r.ID, r.Revision, basicModel{Name: "item", Value: 3}, MutationContext{})
		writerErr <- err
		close(writerDone)
	}()
	e = d.ReadTx(ctx, func(scoped context.Context, tx *ReadTx) error {
		tc, err := Bind(tx, c)
		if err != nil {
			return err
		}
		before, err := tc.Get(scoped, r.ID)
		if err != nil {
			return err
		}
		close(firstRead)
		<-writerDone
		after, err := tc.Get(scoped, r.ID)
		if err != nil {
			return err
		}
		if before.Value.Value != after.Value.Value {
			return errors.New("unstable read snapshot")
		}
		if _, err = tc.Insert(scoped, basicModel{Name: "no"}, InsertOptions{}); err == nil {
			return errors.New("read escalation")
		}
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	if e = <-writerErr; e != nil {
		t.Fatal(e)
	}
}
func TestCASNoopConcurrentAndObserver(t *testing.T) {
	ctx := context.Background()
	d, c, _, _ := basicDatabase(t)
	events := make(chan CommitMetadata, 1)
	d.observer = events
	r, e := c.Insert(ctx, basicModel{Name: "item", Value: 1}, InsertOptions{})
	if e != nil {
		t.Fatal(e)
	}
	<-events
	noOp, e := c.Replace(ctx, r.ID, r.Revision, r.Value, MutationContext{})
	if e != nil || noOp.Revision != r.Revision || noOp.UpdatedAt != r.UpdatedAt {
		t.Fatal("no-op", e)
	}
	select {
	case <-events:
		t.Fatal("no-op event")
	default:
	}
	var wg sync.WaitGroup
	results := make(chan error, 8)
	for n := range 8 {
		wg.Go(func() {
			_, e := c.Replace(ctx, r.ID, r.Revision, basicModel{Name: "item", Value: int64(n + 2)}, MutationContext{})
			results <- e
		})
	}
	wg.Wait()
	close(results)
	wins := 0
	for e := range results {
		if e == nil {
			wins++
		}
	}
	if wins != 1 {
		t.Fatal("CAS winners", wins)
	}
	<-events
	close(events)
	got, e := c.Get(ctx, r.ID)
	if e != nil {
		t.Fatal(e)
	}
	if e = c.Delete(ctx, got.ID, got.Revision, MutationContext{}); e != nil {
		t.Fatal("observer reclassified commit", e)
	}
	if d.ObserverDropped() != 1 {
		t.Fatal("closed observer drop")
	}
}
func TestTransactionCommitUnknownNoReplay(t *testing.T) {
	ctx := context.Background()
	d, c, _, _ := basicDatabase(t)
	events := make(chan CommitMetadata, 4)
	d.observer = events
	id, _ := NewRecordID()
	calls := 0
	outcome, e := d.WriteTx(ctx, MutationContext{}, func(scoped context.Context, tx *WriteTx) error {
		calls++
		tc, err := Bind(tx, c)
		if err != nil {
			return err
		}
		if _, err = tc.Insert(scoped, basicModel{Name: "unknown"}, InsertOptions{ID: id}); err != nil {
			return err
		}
		tx.state.conn.CommitHook(func() bool { return false })
		return nil
	})
	if outcome != Unknown || e == nil || calls != 1 {
		t.Fatal("unknown/replay", outcome, e, calls)
	}
	select {
	case <-events:
		t.Fatal("unknown event")
	default:
	}
	if _, e = c.Get(ctx, id); e == nil {
		t.Fatal("unavailable admission not withdrawn")
	}
}

func TestTransactionCrossDBPanicAndExpectedMissing(t *testing.T) {
	ctx := context.Background()
	d, c, _, _ := basicDatabase(t)
	_, foreign, _, _ := basicDatabase(t)
	id, _ := NewRecordID()
	outcome, e := d.WriteTx(ctx, MutationContext{}, func(scoped context.Context, tx *WriteTx) error {
		if _, e := Bind(tx, foreign); e == nil {
			return errors.New("cross DB accepted")
		}
		tc, e := Bind(tx, c)
		if e != nil {
			return e
		}
		if _, e = tc.Get(scoped, id); !isMissingError(e) {
			return errors.New("not expected missing")
		}
		_, e = tc.Insert(scoped, basicModel{Name: "new"}, InsertOptions{ID: id})
		return e
	})
	if e != nil || outcome != Committed {
		t.Fatal("handled missing poisoned", e)
	}
	second, _ := NewRecordID()
	func() {
		defer func() {
			if recover() == nil {
				t.Error("panic not propagated")
			}
		}()
		_, _ = d.WriteTx(ctx, MutationContext{}, func(scoped context.Context, tx *WriteTx) error {
			tc, e := Bind(tx, c)
			if e != nil {
				return e
			}
			if _, e = tc.Insert(scoped, basicModel{Name: "rollback"}, InsertOptions{ID: second}); e != nil {
				return e
			}
			panic("synthetic")
		})
	}()
	if yes, e := c.Exists(ctx, second); e != nil || yes {
		t.Fatal("panic partial commit")
	}
}

func TestIgnoredWrongContextMutationPoisonsTransaction(t *testing.T) {
	ctx := context.Background()
	d, c, _, _ := basicDatabase(t)
	id, _ := NewRecordID()
	outcome, e := d.WriteTx(ctx, MutationContext{}, func(scoped context.Context, tx *WriteTx) error {
		tc, e := Bind(tx, c)
		if e != nil {
			return e
		}
		if _, e = tc.Insert(scoped, basicModel{Name: "must rollback"}, InsertOptions{ID: id}); e != nil {
			return e
		}
		_, _ = tc.Insert(ctx, basicModel{Name: "invalid context"}, InsertOptions{})
		return nil
	})
	if outcome != NotApplied || e == nil {
		t.Fatal("wrong-context failed mutation not poisoned")
	}
	if yes, e := c.Exists(ctx, id); e != nil || yes {
		t.Fatal("partial commit")
	}
}
