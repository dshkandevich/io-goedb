package ioedb

import (
	"context"
	"errors"
	"testing"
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
