package ioedb

import (
	"context"
	"testing"
	"time"
)

func TestSprintComposition(t *testing.T) {
	ctx := context.Background()
	schema, e := basicSchema(t).WithIndexes(IndexSpec{Name: "by_value", Fields: []IndexField{{Path: "value"}}})
	if e != nil {
		t.Fatal(e)
	}
	schema, e = schema.WithTTL(TTLPolicy{DefaultTTL: 10 * time.Second})
	if e != nil {
		t.Fatal(e)
	}
	manifest, e := schema.Manifest("app", "items")
	if e != nil {
		t.Fatal(e)
	}
	clock := &fakeClock{now: time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC), trusted: true}
	o := Options{Name: "composition", Manifest: manifest, Clock: clock}
	path := t.TempDir() + "/db"
	d, e := Create(ctx, path, o)
	if e != nil {
		t.Fatal(e)
	}
	c, e := BindCollection(d, "app", "items", schema)
	if e != nil {
		t.Fatal(e)
	}
	r, e := c.Insert(ctx, basicModel{Name: "whole", Value: 1}, InsertOptions{})
	if e != nil {
		t.Fatal(e)
	}
	page, e := c.Find(ctx, Select(Eq("value", int64(1))))
	if e != nil || len(page.Items) != 1 {
		t.Fatal("indexed query", e)
	}
	r, e = c.Replace(ctx, r.ID, r.Revision, basicModel{Name: "whole", Value: 2}, MutationContext{})
	if e != nil {
		t.Fatal(e)
	}
	outcome, e := d.WriteTx(ctx, MutationContext{}, func(scoped context.Context, tx *WriteTx) error {
		tc, e := Bind(tx, c)
		if e != nil {
			return e
		}
		got, e := tc.Get(scoped, r.ID)
		if e != nil {
			return e
		}
		got.Value.Value = 3
		r, e = tc.Replace(scoped, got.ID, got.Revision, got.Value, MutationContext{})
		return e
	})
	if e != nil || outcome != Committed {
		t.Fatal("Tx composition", e)
	}
	if count, e := c.Count(ctx, Select(Eq("value", int64(3)))); e != nil || count != 1 {
		t.Fatal("index update", e)
	}
	r, e = c.Touch(ctx, r.ID, r.Revision, time.Second, MutationContext{})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = d.Checkpoint(ctx, Passive); e != nil {
		t.Fatal(e)
	}
	if _, e = d.Stats(ctx); e != nil {
		t.Fatal(e)
	}
	check, e := d.Verify(ctx, FullVerify, 10)
	if e != nil || !check.Passed {
		t.Fatal("verify", check, e)
	}
	clock.advance(time.Second)
	if _, e = c.Get(ctx, r.ID); !isMissingError(e) {
		t.Fatal("expiry composition", e)
	}
	cleanup, e := d.CleanupExpired(ctx, 2)
	if e != nil || cleanup.Deleted != 1 {
		t.Fatal("cleanup composition", e)
	}
	identity := d.Metadata()
	if e = d.Close(ctx); e != nil {
		t.Fatal(e)
	}
	d, e = Open(ctx, path, o)
	if e != nil {
		t.Fatal(e)
	}
	defer d.Close(ctx)
	if d.Metadata() != identity {
		t.Fatal("reopen identity")
	}
	check, e = d.Verify(ctx, FullVerify, 10)
	if e != nil || !check.Passed || check.Records != 0 {
		t.Fatal("reopen composition", check, e)
	}
}
