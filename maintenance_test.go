package ioedb

import (
	"context"
	"errors"
	"github.com/ncruces/go-sqlite3"
	"testing"
	"time"
)

func TestCheckpointReaderBacklogAndStats(t *testing.T) {
	ctx := context.Background()
	d, c, _, _ := basicDatabase(t)
	r, e := c.Insert(ctx, basicModel{Name: "reader", Value: 1}, InsertOptions{})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = d.Checkpoint(ctx, Truncate); e != nil {
		t.Fatal(e)
	}
	entered := make(chan struct{})
	release := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		done <- d.ReadTx(ctx, func(scoped context.Context, tx *ReadTx) error {
			tc, e := Bind(tx, c)
			if e != nil {
				return e
			}
			before, e := tc.Get(scoped, r.ID)
			if e != nil {
				return e
			}
			close(entered)
			<-release
			after, e := tc.Get(scoped, r.ID)
			if e != nil {
				return e
			}
			if after.Revision != before.Revision {
				return errors.New("reader snapshot changed")
			}
			return nil
		})
	}()
	<-entered
	if _, e = c.Replace(ctx, r.ID, r.Revision, basicModel{Name: "reader", Value: 2}, MutationContext{}); e != nil {
		t.Fatal(e)
	}
	cp, e := d.Checkpoint(ctx, Passive)
	if e != nil || !cp.Deferred || cp.LogFrames <= cp.CheckpointedFrames {
		t.Fatal("expected partial checkpoint", cp, e)
	}
	stats, e := d.Stats(ctx)
	if e != nil || stats.Storage.WALBytes == 0 || stats.Storage.OldestRead <= 0 || stats.LastCheckpoint.At.IsZero() {
		t.Fatal("stats", e)
	}
	close(release)
	if e = <-done; e != nil {
		t.Fatal(e)
	}
	cp, e = d.Checkpoint(ctx, Truncate)
	if e != nil || cp.Deferred {
		t.Fatal("checkpoint after drain", cp, e)
	}
	if _, e = d.Checkpoint(ctx, CheckpointMode(255)); e == nil {
		t.Fatal("unsupported mode")
	}
}

func TestMaintenanceDrainAndIndependentDatabases(t *testing.T) {
	ctx := context.Background()
	d, c, p, o := basicDatabase(t)
	other, otherCollection, _, _ := basicDatabase(t)
	entered := make(chan struct{})
	release := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		done <- d.engine.WithWriterConnection(ctx, func(*sqlite3.Conn) error { close(entered); <-release; return nil })
	}()
	<-entered
	if _, e := other.Checkpoint(ctx, Passive); e != nil {
		t.Fatal("independent checkpoint", e)
	}
	if _, e := otherCollection.Insert(ctx, basicModel{Name: "independent"}, InsertOptions{}); e != nil {
		t.Fatal(e)
	}
	deadline, cancel := context.WithTimeout(ctx, 10*time.Millisecond)
	defer cancel()
	if e := d.Close(deadline); !errors.Is(e, context.DeadlineExceeded) {
		t.Fatal("drain did not timeout", e)
	}
	if db, e := Open(ctx, p, o); e == nil {
		db.Close(ctx)
		t.Fatal("ownership released before maintenance drained")
	}
	if _, e := c.Insert(ctx, basicModel{Name: "after drain"}, InsertOptions{}); e == nil {
		t.Fatal("admission not withdrawn")
	}
	close(release)
	if e := <-done; e != nil {
		t.Fatal(e)
	}
	if e := d.Close(ctx); e != nil {
		t.Fatal(e)
	}
	reopened, e := Open(ctx, p, o)
	if e != nil {
		t.Fatal(e)
	}
	if e = reopened.Close(ctx); e != nil {
		t.Fatal(e)
	}
}
