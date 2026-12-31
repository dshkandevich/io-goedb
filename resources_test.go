package ioedb

import (
	"context"
	"errors"
	"github.com/ncruces/go-sqlite3"
	"path/filepath"
	"testing"
	"time"
)

func TestResourceOptionsAndLimits(t *testing.T) {
	s := basicSchema(t)
	m, _ := s.Manifest("app", "items")
	ctx := context.Background()
	o := Options{Name: "limits", Manifest: m, Resources: ResourceOptions{Profile: "Edge", RecordBytes: 256, BatchRecords: 2, BatchBytes: 512, ResultRows: 2, ResultBytes: 512}}
	d, e := Create(ctx, filepath.Join(t.TempDir(), "db"), o)
	if e != nil {
		t.Fatal(e)
	}
	defer d.Close(ctx)
	estimate := d.ResourceEstimate()
	if estimate.Connections != 2 || estimate.SuggestedCacheBytes != 1024*1024 {
		t.Fatal("cache accounting")
	}
	c, e := BindCollection(d, "app", "items", s)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = c.InsertMany(ctx, []InsertItem[basicModel]{{Value: basicModel{Name: "a"}}, {Value: basicModel{Name: "b"}}, {Value: basicModel{Name: "c"}}}, MutationContext{}); e == nil {
		t.Fatal("batch limit")
	}
	if _, e = c.Find(ctx, Select(All()).Limit(3)); e == nil {
		t.Fatal("result limit")
	}
	for _, r := range []ResourceOptions{{Profile: "Unknown"}, {Profile: "Edge", Connections: ConnectionResources{CacheKiB: 1024}}, {Connections: ConnectionResources{CacheKiB: 1}}, {Connections: ConnectionResources{Busy: time.Second, Timeout: time.Millisecond}}, {CriticalFreeBytes: 100, ReserveBytes: 200, WarningFreeBytes: 300}} {
		if _, e = normalizeOptions(Options{Resources: r}); e == nil {
			t.Fatal("invalid resource accepted")
		}
	}
}

func TestResourceAdmissionAndConnectionReuse(t *testing.T) {
	ctx := context.Background()
	schema := basicSchema(t)
	m, _ := schema.Manifest("app", "items")
	d, e := Create(ctx, t.TempDir()+"/db", Options{Name: "roles", Manifest: m, Resources: ResourceOptions{Connections: ConnectionResources{Pending: 1, CacheKiB: 512, AutoCheckpoint: 32}}})
	if e != nil {
		t.Fatal(e)
	}
	defer d.Close(ctx)
	for range 2 {
		if _, e = d.engine.Write(ctx, func(c *sqlite3.Conn) error {
			for _, x := range []struct{ q, w string }{{"synchronous", "2"}, {"cache_size", "-512"}, {"temp_store", "1"}, {"wal_autocheckpoint", "32"}, {"foreign_keys", "1"}} {
				s, _, e := c.Prepare("PRAGMA " + x.q)
				if e != nil {
					return e
				}
				if !s.Step() || s.ColumnText(0) != x.w {
					s.Close()
					return errors.New("effective role configuration")
				}
				s.Close()
			}
			return c.Exec("PRAGMA cache_size=-128;PRAGMA temp_store=MEMORY")
		}); e != nil {
			t.Fatal(e)
		}
	}
	entered := make(chan struct{})
	release := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		_, e := d.WriteTx(ctx, MutationContext{}, func(context.Context, *WriteTx) error { close(entered); <-release; return nil })
		done <- e
	}()
	<-entered
	if _, e = d.WriteTx(ctx, MutationContext{}, func(context.Context, *WriteTx) error { return nil }); e == nil {
		t.Fatal("unbounded admission")
	}
	close(release)
	if e = <-done; e != nil {
		t.Fatal(e)
	}
}

func TestNativeInterruptAndConnectionReuse(t *testing.T) {
	ctx := context.Background()
	d, c, _, _ := basicDatabase(t)
	bounded, cancel := context.WithTimeout(ctx, 5*time.Millisecond)
	defer cancel()
	e := d.engine.Read(bounded, func(conn *sqlite3.Conn) error {
		s, _, e := conn.Prepare("WITH RECURSIVE x(n) AS (VALUES(0) UNION ALL SELECT n+1 FROM x WHERE n<1000000000) SELECT sum(n) FROM x")
		if e != nil {
			return e
		}
		defer s.Close()
		s.Step()
		return s.Err()
	})
	if !errors.Is(e, context.DeadlineExceeded) {
		t.Fatal("native interrupt lost context", e)
	}
	if _, e = c.Insert(ctx, basicModel{Name: "after interrupt"}, InsertOptions{}); e != nil {
		t.Fatal("writer reuse", e)
	}
	if _, e = c.Find(ctx, Select(All())); e != nil {
		t.Fatal("reader reuse", e)
	}
}
