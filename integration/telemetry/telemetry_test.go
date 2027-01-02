package telemetry

import (
	"context"
	"errors"
	edb "github.com/dshkandevich/io-goedb"
	sdk "gitlab.p0w.ru/adm/go-libs/go-iosignal"
	"path/filepath"
	"testing"
	"time"
)

func TestBoundedDispatcher(t *testing.T) {
	a, _ := New(nil, 1)
	a.Close(context.Background())
	a, _ = New(nil, 1)
	// Install fault seam before any sample is submitted; release gates, no sleeps.
	entered := make(chan struct{})
	release := make(chan struct{})
	a.emit = func(sample) error { close(entered); <-release; return errors.New("synthetic") }
	a.Outcome(Mutation, edb.Committed)
	<-entered
	if !a.Outcome(Backup, edb.NotApplied) || a.Outcome(Health, edb.Unknown) {
		t.Fatal("bounded overflow")
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Millisecond)
	defer cancel()
	if a.Close(ctx) == nil {
		t.Fatal("slow exporter")
	}
	close(release)
	a.Close(context.Background())
	if a.Dropped() < 2 {
		t.Fatal("drops")
	}
}
func TestNativeCommitUnaffected(t *testing.T) {
	a, _ := New(nil, 1)
	a.emit = func(sample) error { panic("synthetic") }
	defer a.Close(context.Background())
	type Item struct {
		Name string `json:"name"`
	}
	s, e := edb.NewSchema[Item](1).Field("name", edb.FieldOptions{Required: true}).Build()
	if e != nil {
		t.Fatal(e)
	}
	m, _ := s.Manifest("app", "items")
	d, e := edb.Create(context.Background(), filepath.Join(t.TempDir(), "db"), edb.Options{Name: "native", Manifest: m, Observer: a.Observer()})
	if e != nil {
		t.Fatal(e)
	}
	defer d.Close(context.Background())
	c, e := edb.BindCollection(d, "app", "items", s)
	if e != nil {
		t.Fatal(e)
	}
	r, e := c.Insert(context.Background(), Item{"synthetic"}, edb.InsertOptions{})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = c.Get(context.Background(), r.ID); e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 1000; i++ {
		a.Outcome(Mutation, edb.Unknown)
	}
}
func TestDisabledSDK(t *testing.T) {
	f := false
	r, e := sdk.Init(context.Background(), sdk.UserConfig{Enabled: &f})
	if e != nil {
		t.Fatal(e)
	}
	defer r.Shutdown(context.Background())
	a, _ := New(r, 2)
	a.Outcome(Mutation, edb.NotApplied)
	a.Outcome(Mutation, edb.Unknown)
	if e = a.Close(context.Background()); e != nil {
		t.Fatal(e)
	}
	var n *Adapter
	if !n.Outcome(Mutation, edb.Committed) {
		t.Fatal("nil")
	}
}
