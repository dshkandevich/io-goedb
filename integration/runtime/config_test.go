package runtime

import (
	edb "github.com/dshkandevich/io-goedb"
	config "gitlab.p0w.ru/adm/go-libs/go-ioconfig"
	"path/filepath"
	"testing"
)

func TestConfigSnapshot(t *testing.T) {
	v := Settings{Path: filepath.Join(t.TempDir(), "db")}
	r, e := config.NewRuntime(config.Spec[Settings]{Defaults: &v})
	if e != nil {
		t.Fatal(e)
	}
	p, o, e := MapSnapshot(r.Current(), edb.Options{})
	if e != nil || p != v.Path || o.Readers != 2 {
		t.Fatal(e)
	}
	if _, _, e = MapSnapshot(r.Current(), edb.Options{Readers: 4}); e == nil {
		t.Fatal("conflict")
	}
	if _, _, e = MapSnapshot(nil, edb.Options{}); e == nil {
		t.Fatal("nil")
	}
	if !SameSettings(r.Current(), r.Current()) {
		t.Fatal("noop")
	}
	v.Readers = 3
	r2, e := config.NewRuntime(config.Spec[Settings]{Defaults: &v})
	if e != nil || SameSettings(r.Current(), r2.Current()) {
		t.Fatal("restart classification")
	}
}
