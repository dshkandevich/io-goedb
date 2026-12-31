package ioedb

import (
	"context"
	"errors"
	"sync"
	"testing"
)

func TestBulkSnapshotOrderAtomicAndGetOrCreate(t *testing.T) {
	ctx := context.Background()
	d, c, _, _ := basicDatabase(t)
	id, _ := NewRecordID()
	rows, e := c.InsertMany(ctx, []InsertItem[basicModel]{{ID: id, Value: basicModel{Name: "a", Value: 1}}, {Value: basicModel{Name: "b", Value: 2}}}, MutationContext{})
	if e != nil || len(rows) != 2 {
		t.Fatal(e)
	}
	missing, _ := NewRecordID()
	many, e := c.GetMany(ctx, []RecordID{rows[1].ID, missing, id, id})
	if e != nil || len(many) != 4 || many[1].Found || many[0].Record.ID != rows[1].ID || many[2].Record.ID != id || many[3].Record.ID != id {
		t.Fatal("GetMany order/missing", e)
	}
	_, e = c.ReplaceMany(ctx, []ReplaceItem[basicModel]{{id, rows[0].Revision, basicModel{Name: "a", Value: 3}}, {rows[1].ID, Revision{}, basicModel{Name: "b", Value: 4}}}, MutationContext{})
	if e == nil {
		t.Fatal("partial batch")
	}
	got, e := c.Get(ctx, id)
	if e != nil || got.Value.Value != 1 {
		t.Fatal("rollback")
	}
	if _, e = c.InsertMany(ctx, []InsertItem[basicModel]{{ID: missing, Value: basicModel{Name: "x"}}, {ID: missing, Value: basicModel{Name: "x"}}}, MutationContext{}); e == nil {
		t.Fatal("duplicate targets")
	}
	_, _, e = d.Batch(ctx, MutationContext{}, ReplaceOp(c, id, rows[0].Revision, basicModel{Name: "a", Value: 9}), DeleteOp(c, rows[1].ID, Revision{}))
	var be *BatchError
	if !errors.As(e, &be) || be.Index != 1 {
		t.Fatal("operation index", e)
	}
	got, _ = c.Get(ctx, id)
	if got.Value.Value != 1 {
		t.Fatal("batch atomicity")
	}
	existing, created, e := c.GetOrCreate(ctx, id, basicModel{Name: "default"}, MutationContext{})
	if e != nil || created || existing.Revision != rows[0].Revision {
		t.Fatal("existing changed", e)
	}
	newRow, created, e := c.GetOrCreate(ctx, missing, basicModel{Name: "new"}, MutationContext{})
	if e != nil || !created || newRow.ID != missing {
		t.Fatal("absent create", e)
	}
	if e = c.DeleteMany(ctx, []DeleteItem{{rows[0].ID, rows[0].Revision}, {rows[1].ID, rows[1].Revision}}, MutationContext{}); e != nil {
		t.Fatal(e)
	}
}
func TestConcurrentUniqueGetOrCreate(t *testing.T) {
	ctx := context.Background()
	s := indexSchema(t)
	m, _ := s.Manifest("app", "items")
	d, e := Create(ctx, t.TempDir()+"/db", Options{Name: "unique", Manifest: m})
	if e != nil {
		t.Fatal(e)
	}
	defer d.Close(ctx)
	c, e := BindCollection(d, "app", "items", s)
	if e != nil {
		t.Fatal(e)
	}
	var wg sync.WaitGroup
	results := make(chan RecordID, 8)
	errs := make(chan error, 8)
	createdCount := make(chan bool, 8)
	for range 8 {
		wg.Go(func() {
			r, created, e := c.GetOrCreateUnique(ctx, "unique_active", []any{"KEY", int64(1)}, indexModel{Key: "KEY", Group: 1, Active: true, Nested: schemaNested{"same"}}, MutationContext{})
			results <- r.ID
			errs <- e
			createdCount <- created
		})
	}
	wg.Wait()
	close(results)
	close(errs)
	close(createdCount)
	for e := range errs {
		if e != nil {
			t.Fatal(e)
		}
	}
	var first RecordID
	for id := range results {
		if first == (RecordID{}) {
			first = id
		}
		if id != first {
			t.Fatal("different unique result")
		}
	}
	n := 0
	for created := range createdCount {
		if created {
			n++
		}
	}
	if n != 1 {
		t.Fatal("create winners", n)
	}
}

func TestBulkNativeConstraintOperationIndex(t *testing.T) {
	ctx := context.Background()
	schema := indexSchema(t)
	m, _ := schema.Manifest("app", "items")
	d, e := Create(ctx, t.TempDir()+"/db", Options{Name: "native-batch", Manifest: m})
	if e != nil {
		t.Fatal(e)
	}
	defer d.Close(ctx)
	c, e := BindCollection(d, "app", "items", schema)
	if e != nil {
		t.Fatal(e)
	}
	value := indexModel{Key: "same", Group: 1, Active: true, Nested: schemaNested{"same"}}
	_, e = c.InsertMany(ctx, []InsertItem[indexModel]{{Value: value}, {Value: value}}, MutationContext{})
	var be *BatchError
	if !errors.As(e, &be) || be.Index != 1 {
		t.Fatal("native safe operation index", e)
	}
	n, e := c.Count(ctx, Select(All()).AllowScan())
	if e != nil || n != 0 {
		t.Fatal("native batch partial commit", n, e)
	}
}
