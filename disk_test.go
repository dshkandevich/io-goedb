package ioedb

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	ioerrors "gitlab.p0w.ru/adm/go-libs/go-ioerrors"
)

func TestBoundedNativePageLimitStorageFull(t *testing.T) {
	ctx := context.Background()
	schema := basicSchema(t)
	m, _ := schema.Manifest("app", "items")
	o := Options{Name: "full", Manifest: m, Resources: ResourceOptions{Connections: ConnectionResources{MaxPages: 64}}}
	p := filepath.Join(t.TempDir(), "db")
	d, e := Create(ctx, p, o)
	if e != nil {
		t.Fatal(e)
	}
	c, e := BindCollection(d, "app", "items", schema)
	if e != nil {
		t.Fatal(e)
	}
	var acknowledged []Record[basicModel]
	failed := RecordID{}
	foundFull := false
	for range 16 {
		id, _ := NewRecordID()
		r, e := c.Insert(ctx, basicModel{Name: strings.Repeat("a", 60000)}, InsertOptions{ID: id})
		if e != nil {
			if ioerrors.CodeOf(e) != "EDB_STORAGE_FULL" {
				t.Fatal("wrong full classification", e)
			}
			failed = id
			foundFull = true
			break
		}
		acknowledged = append(acknowledged, r)
	}
	if !foundFull || len(acknowledged) == 0 {
		t.Fatal("did not exercise bounded native FULL")
	}
	for _, r := range acknowledged {
		got, e := c.Get(ctx, r.ID)
		if e != nil || got.Revision != r.Revision {
			t.Fatal("acknowledged data lost")
		}
	}
	if yes, e := c.Exists(ctx, failed); e != nil || yes {
		t.Fatal("failed insertion visible")
	}
	health, e := d.Health(ctx)
	if e != nil || health.Ready || health.Pressure != "Critical" {
		t.Fatal("full health", health, e)
	}
	if e = d.Close(ctx); e != nil {
		t.Fatal(e)
	}
	d, e = Open(ctx, p, o)
	if e != nil {
		t.Fatal(e)
	}
	defer d.Close(ctx)
	c, e = BindCollection(d, "app", "items", schema)
	if e != nil {
		t.Fatal(e)
	}
	for _, r := range acknowledged {
		if _, e = c.Get(ctx, r.ID); e != nil {
			t.Fatal(e)
		}
	}
}
func TestCriticalPressurePreservesReadsAndMaintenance(t *testing.T) {
	ctx := context.Background()
	d, c, _, _ := basicDatabase(t)
	r, e := c.Insert(ctx, basicModel{Name: "retained"}, InsertOptions{})
	if e != nil {
		t.Fatal(e)
	}
	saved := d.resources
	d.resources.CriticalFreeBytes = ^uint64(0)
	d.resources.WarningFreeBytes = ^uint64(0)
	if _, e = c.Insert(ctx, basicModel{Name: "new"}, InsertOptions{}); ioerrors.CodeOf(e) != "EDB_DISK_PRESSURE" {
		t.Fatal("growth pressure admission", e)
	}
	if _, e = c.Get(ctx, r.ID); e != nil {
		t.Fatal("safe reads denied")
	}
	if _, e = d.Checkpoint(ctx, Passive); e != nil {
		t.Fatal("maintenance denied", e)
	}
	d.resources = saved
	if e = d.RecheckStorage(ctx); e != nil {
		t.Fatal(e)
	}
	if _, e = c.Insert(ctx, basicModel{Name: "after-pressure"}, InsertOptions{}); e != nil {
		t.Fatal(e)
	}
}
