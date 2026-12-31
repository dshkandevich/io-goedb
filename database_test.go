package ioedb

import (
	"context"
	"path/filepath"
	"testing"
)

func TestPublicLifecycle(t *testing.T) {
	ctx := context.Background()
	mfest := testManifest(t)
	p := filepath.Join(t.TempDir(), "db")
	if _, e := Open(ctx, p, Options{Manifest: mfest}); e == nil {
		t.Fatal("Open created missing database")
	}
	d, e := Create(ctx, p, Options{Manifest: mfest, Name: "public", Description: "description"})
	if e != nil {
		t.Fatal(e)
	}
	m := d.Metadata()
	if !m.DatabaseID.Valid() || !m.GenerationID.Valid() {
		t.Fatal("invalid IDs")
	}
	if _, e = Inspect(ctx, p); e == nil {
		t.Fatal("inspection bypassed owner")
	}
	if _, e = Open(ctx, p, Options{Manifest: mfest}); e == nil {
		t.Fatal("second owner")
	}
	other, e := Create(ctx, filepath.Join(t.TempDir(), "db"), Options{Manifest: mfest, Name: "other"})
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
	got, e := Inspect(ctx, p)
	if e != nil || got != m {
		t.Fatalf("inspect: %v", e)
	}
	d, e = Open(ctx, p, Options{Manifest: mfest})
	if e != nil {
		t.Fatal(e)
	}
	if d.Metadata() != m {
		t.Fatal("identity changed")
	}
	if e = d.Close(ctx); e != nil {
		t.Fatal(e)
	}
	if _, e = Open(ctx, p, Options{Manifest: mfest, Mode: "ReadOnly"}); e == nil {
		t.Fatal("unsupported mode")
	}
}

func testManifest(t *testing.T) Manifest {
	t.Helper()
	m, e := Compose(Manifest{collections: []collectionDef{{Namespace: "app", Name: "items", Schema: descriptor{Version: 1, Fields: []fieldDescriptor{{Path: "value", Kind: "string", Required: true}}}}}})
	if e != nil {
		t.Fatal(e)
	}
	return m
}
