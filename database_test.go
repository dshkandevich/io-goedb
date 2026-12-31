package ioedb_test

import (
	"context"
	ioedb "github.com/dshkandevich/io-goedb"
	"path/filepath"
	"testing"
)

func TestPublicLifecycle(t *testing.T) {
	ctx := context.Background()
	p := filepath.Join(t.TempDir(), "db")
	if _, e := ioedb.Open(ctx, p, ioedb.Options{}); e == nil {
		t.Fatal("Open created missing database")
	}
	d, e := ioedb.Create(ctx, p, ioedb.Options{Name: "public", Description: "description"})
	if e != nil {
		t.Fatal(e)
	}
	m := d.Metadata()
	if !m.DatabaseID.Valid() || !m.GenerationID.Valid() {
		t.Fatal("invalid IDs")
	}
	if _, e = ioedb.Inspect(ctx, p); e == nil {
		t.Fatal("inspection bypassed owner")
	}
	if _, e = ioedb.Open(ctx, p, ioedb.Options{}); e == nil {
		t.Fatal("second owner")
	}
	other, e := ioedb.Create(ctx, filepath.Join(t.TempDir(), "db"), ioedb.Options{Name: "other"})
	if e != nil {
		t.Fatal(e)
	}
	if e = other.Close(ctx); e != nil {
		t.Fatal(e)
	}
	if e = d.Close(ctx); e != nil {
		t.Fatal(e)
	}
	if e = d.Close(ctx); e != nil {
		t.Fatal(e)
	}
	got, e := ioedb.Inspect(ctx, p)
	if e != nil || got != m {
		t.Fatalf("inspect: %v", e)
	}
	d, e = ioedb.Open(ctx, p, ioedb.Options{})
	if e != nil {
		t.Fatal(e)
	}
	if d.Metadata() != m {
		t.Fatal("identity changed")
	}
	if e = d.Close(ctx); e != nil {
		t.Fatal(e)
	}
	if _, e = ioedb.Open(ctx, p, ioedb.Options{Mode: "ReadOnly"}); e == nil {
		t.Fatal("unsupported mode")
	}
}
