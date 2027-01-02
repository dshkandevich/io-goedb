package health

import (
	"context"
	edb "github.com/dshkandevich/io-goedb"
	sdk "gitlab.p0w.ru/adm/go-libs/go-iohealth"
	"path/filepath"
	"strings"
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

func TestReadiness(t *testing.T) {
	p, o := fixture(t)
	d, e := edb.Open(context.Background(), p, o)
	if e != nil {
		t.Fatal(e)
	}
	c, e := Check("database", func() *edb.Database { return d }, true, time.Second)
	if e != nil {
		t.Fatal(e)
	}
	if c.Liveness != sdk.ImpactNone || c.Check(context.Background()).Status() != sdk.StatusHealthy {
		t.Fatal("readiness")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	r := c.Check(ctx)
	if r.Status() != sdk.StatusUnhealthy || strings.Contains(r.Err().Error(), p) {
		t.Fatal("cancel/redaction")
	}
	d.Close(context.Background())
	if c.Check(context.Background()).Status() != sdk.StatusUnhealthy {
		t.Fatal("closed")
	}
	c, e = Check("optional", func() *edb.Database { return nil }, false, time.Second)
	if e != nil || c.Readiness != sdk.ImpactOptional {
		t.Fatal(e)
	}
}
