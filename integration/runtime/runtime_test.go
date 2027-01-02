package runtime

import (
	"context"
	edb "github.com/dshkandevich/io-goedb"
	sdk "gitlab.p0w.ru/adm/go-libs/go-ioruntime"
	"path/filepath"
	"testing"
	"time"
)

func fixture(t *testing.T) (string, edb.Options) {
	t.Helper()
	s, e := edb.NewSchema[struct {
		Name string `json:"name"`
	}](1).Field("name", edb.FieldOptions{Required: true}).Build()
	if e != nil {
		t.Fatal(e)
	}
	m, e := s.Manifest("app", "items")
	if e != nil {
		t.Fatal(e)
	}
	p := filepath.Join(t.TempDir(), "db")
	o := edb.Options{Manifest: m, Name: "fixture"}
	d, e := edb.Create(context.Background(), p, o)
	if e != nil {
		t.Fatal(e)
	}
	if e = d.Close(context.Background()); e != nil {
		t.Fatal(e)
	}
	return p, o
}

func TestLifecycle(t *testing.T) {
	p, o := fixture(t)
	c, _ := New(func(ctx context.Context) (*edb.Database, error) { return edb.Open(ctx, p, o) })
	if e := c.Start(context.Background()); e != nil {
		t.Fatal(e)
	}
	d := c.Database()
	if d == nil {
		t.Fatal("not ready")
	}
	entered := make(chan struct{})
	release := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		d.ReadTx(context.Background(), func(context.Context, *edb.ReadTx) error { close(entered); <-release; return nil })
	}()
	<-entered
	ctx, cancel := context.WithTimeout(context.Background(), time.Millisecond)
	defer cancel()
	if c.Drain(ctx) == nil {
		t.Fatal("must retain busy owner")
	}
	if c.Database() != nil {
		t.Fatal("admission")
	}
	if _, e := edb.Open(context.Background(), p, o); e == nil {
		t.Fatal("owner escaped")
	}
	close(release)
	<-done
	if e := c.Shutdown(context.Background()); e != nil {
		t.Fatal(e)
	}
	if e := c.Shutdown(context.Background()); e != nil {
		t.Fatal(e)
	}
	if c.Start(context.Background()) == nil {
		t.Fatal("restart")
	}
	_, decision, e := (RestartChange{}).Prepare(context.Background())
	if e != nil || decision != sdk.ReloadRestartRequired {
		t.Fatal("reload")
	}
}
func TestStartupFailure(t *testing.T) {
	c, _ := New(func(ctx context.Context) (*edb.Database, error) {
		return edb.Open(ctx, filepath.Join(t.TempDir(), "missing"), edb.Options{})
	})
	if c.Start(context.Background()) == nil || c.Database() != nil {
		t.Fatal("implicit create/ready")
	}
}
