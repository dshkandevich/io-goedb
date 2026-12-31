package sqlite

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ncruces/go-sqlite3"
	ioerrors "gitlab.p0w.ru/adm/go-libs/go-ioerrors"
)

func testContext(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	t.Cleanup(cancel)
	return ctx
}
func testDB(t *testing.T) (*DB, string) {
	t.Helper()
	p := filepath.Join(t.TempDir(), "db")
	d, e := Create(testContext(t), p, Options{Name: "fixture"})
	if e != nil {
		t.Fatalf("%s: %v", ioerrors.CodeOf(e), e)
	}
	t.Cleanup(func() {
		if e := d.Close(testContext(t)); e != nil {
			t.Error(e)
		}
	})
	return d, p
}
func closeDB(t *testing.T, d *DB) {
	t.Helper()
	if e := d.Close(testContext(t)); e != nil {
		t.Fatalf("%s: %v", ioerrors.CodeOf(e), e)
	}
}
func execWrite(t *testing.T, d *DB, sql string) {
	t.Helper()
	out, e := d.Write(testContext(t), func(c *sqlite3.Conn) error { return c.Exec(sql) })
	if e != nil || out != Committed {
		t.Fatalf("write outcome %v: %v", out, e)
	}
}

func TestCreateOpenLifecycle(t *testing.T) {
	for _, description := range []string{"", "optional description"} {
		t.Run(description, func(t *testing.T) {
			p := filepath.Join(t.TempDir(), "db")
			d, e := Create(testContext(t), p, Options{Name: "fixture", Description: description})
			if e != nil {
				t.Fatalf("%s: %v", ioerrors.CodeOf(e), e)
			}
			initial := d
			t.Cleanup(func() { initial.Close(testContext(t)) })
			original := d.Metadata()
			if !original.DatabaseID.Valid() || !original.GenerationID.Valid() || original.Description != description || original.FormatVersion != 1 || original.RequiredCapabilities != capability {
				t.Fatal("metadata")
			}
			if _, e = Create(testContext(t), p, Options{Name: "other"}); e == nil {
				t.Fatal("overwrote existing")
			}
			if _, e = Open(testContext(t), p, Options{}); e == nil {
				t.Fatal("duplicate owner")
			}
			if e = d.Read(testContext(t), func(c *sqlite3.Conn) error { return c.Exec("CREATE TABLE forbidden(x)") }); e == nil || ioerrors.CodeOf(e) != "EDB_READ_ONLY" {
				t.Fatalf("readonly: %v", e)
			}
			closeDB(t, d)
			closeDB(t, d)
			if _, e = d.Write(testContext(t), func(*sqlite3.Conn) error { t.Fatal("closed callback invoked"); return nil }); e == nil {
				t.Fatal("write after close")
			}
			d, e = Open(testContext(t), p, Options{})
			if e != nil {
				t.Fatalf("%s: %v", ioerrors.CodeOf(e), e)
			}
			defer closeDB(t, d)
			if d.Metadata() != original {
				t.Fatal("identity/metadata changed on reopen")
			}
			if _, e = os.Stat(filepath.Join(p, "owner.lock")); e != nil {
				t.Fatal("lock removed")
			}
		})
	}
}

func TestRuntimeAndRoleConfiguration(t *testing.T) {
	d, _ := testDB(t)
	e := d.Read(testContext(t), func(c *sqlite3.Conn) error {
		for _, q := range []string{"SELECT sqlite_version()", "SELECT sqlite_source_id()", "SELECT json_extract('{\"a\":42}', '$.a')", "PRAGMA compile_options"} {
			s, _, e := c.Prepare(q)
			if e != nil {
				return e
			}
			for s.Step() {
				t.Log(q, s.ColumnText(0))
			}
			e = errors.Join(s.Err(), s.Close())
			if e != nil {
				return e
			}
		}
		return nil
	})
	if e != nil {
		t.Fatalf("%s: %v", ioerrors.CodeOf(e), e)
	}
	// Verify every newly created role and then its reused configuration. The
	// internal-only callback intentionally changes a connection-local setting.
	for _, write := range []bool{false, true} {
		for i := 0; i < 5; i++ {
			c, release, e := d.acquire(testContext(t), write)
			if e != nil {
				t.Fatalf("%s: %v", ioerrors.CodeOf(e), e)
			}
			for _, p := range []struct{ k, v string }{{"synchronous", "2"}, {"journal_mode", "wal"}, {"foreign_keys", "1"}} {
				got, e := scalar(c, "PRAGMA "+p.k)
				if e != nil || got != p.v {
					t.Errorf("%s=%s: %v", p.k, got, e)
				}
			}
			if e = c.Exec("PRAGMA synchronous=NORMAL"); e != nil {
				t.Fatalf("%s: %v", ioerrors.CodeOf(e), e)
			}
			release()
		}
	}
}

func TestRejectInvalidCatalogWithoutMutation(t *testing.T) {
	for _, change := range []string{
		"PRAGMA application_id=0", "PRAGMA user_version=9", "DROP TABLE _ioedb_database", "DELETE FROM _ioedb_database", "UPDATE _ioedb_database SET required_capabilities='[\"future.v9\"]'", "UPDATE _ioedb_database SET format_version=2", "UPDATE _ioedb_database SET database_id=zeroblob(16)",
	} {
		t.Run(change, func(t *testing.T) {
			d, p := testDB(t)
			closeDB(t, d)
			c, e := sqlite3.OpenFlags(filepath.Join(p, "database.edb"), sqlite3.OPEN_READWRITE)
			if e != nil {
				t.Fatalf("%s: %v", ioerrors.CodeOf(e), e)
			}
			if e = c.Exec(change); e != nil {
				t.Fatalf("%s: %v", ioerrors.CodeOf(e), e)
			}
			if e = c.Close(); e != nil {
				t.Fatalf("%s: %v", ioerrors.CodeOf(e), e)
			}
			before, e := os.ReadFile(filepath.Join(p, "database.edb"))
			if e != nil {
				t.Fatalf("%s: %v", ioerrors.CodeOf(e), e)
			}
			for range 2 {
				if got, e := Open(testContext(t), p, Options{}); e == nil {
					got.Close(testContext(t))
					t.Fatal("invalid database accepted")
				}
			}
			after, e := os.ReadFile(filepath.Join(p, "database.edb"))
			if e != nil || string(before) != string(after) {
				t.Fatal("invalid database changed")
			}
		})
	}
	p := filepath.Join(t.TempDir(), "missing")
	if _, e := Open(testContext(t), p, Options{}); e == nil {
		t.Fatal("missing accepted")
	}
	if _, e := os.Stat(p); !errors.Is(e, os.ErrNotExist) {
		t.Fatal("Open created path")
	}
}

func TestCloseDrainTimeoutRetainsOwnership(t *testing.T) {
	d, p := testDB(t)
	entered, finish := make(chan struct{}), make(chan struct{})
	result := make(chan error, 1)
	go func() {
		_, e := d.Write(testContext(t), func(*sqlite3.Conn) error { close(entered); <-finish; return nil })
		result <- e
	}()
	<-entered
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if e := d.Close(ctx); !errors.Is(e, context.Canceled) {
		t.Fatalf("close: %v", e)
	}
	if _, e := Open(testContext(t), p, Options{}); e == nil {
		t.Fatal("ownership released before drain")
	}
	close(finish)
	if e := <-result; e != nil {
		t.Fatalf("%s: %v", ioerrors.CodeOf(e), e)
	}
	closeDB(t, d)
	other, e := Open(testContext(t), p, Options{})
	if e != nil {
		t.Fatalf("%s: %v", ioerrors.CodeOf(e), e)
	}
	closeDB(t, other)
}

func TestErrorRedaction(t *testing.T) {
	d, _ := testDB(t)
	e := d.Read(testContext(t), func(c *sqlite3.Conn) error { return c.Exec("SELECT very_sensitive_fixture_value") })
	if e == nil || strings.Contains(e.Error(), "very_sensitive_fixture_value") || ioerrors.CodeOf(e) == ioerrors.CodeUnknown {
		t.Fatalf("unsafe or unclassified error: %v", e)
	}
	if e = CreateInvalidOptions(t); e == nil {
		t.Fatal("invalid options accepted")
	}
}
func CreateInvalidOptions(t *testing.T) error {
	_, e := Create(testContext(t), filepath.Join(t.TempDir(), "db"), Options{Name: "n", Description: strings.Repeat("x", 4097)})
	return e
}

func TestCloseBusyRetainsOwnership(t *testing.T) {
	d, p := testDB(t)
	var held *sqlite3.Stmt
	if e := d.Read(testContext(t), func(c *sqlite3.Conn) error { var e error; held, _, e = c.Prepare("SELECT 1"); return e }); e != nil {
		t.Fatal(e)
	}
	if e := d.Close(testContext(t)); e == nil {
		t.Fatal("reported close with live statement")
	}
	if _, e := Open(testContext(t), p, Options{}); e == nil {
		t.Fatal("released ownership on busy close")
	}
	exe, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	child := exec.CommandContext(testContext(t), exe, "-test.run=^TestOwnerChild$")
	child.Env = append(os.Environ(), "IOEDB_OWNER_CHILD=1", "IOEDB_FIXTURE_PATH="+p)
	output, e := child.CombinedOutput()
	if e != nil || !strings.Contains(string(output), "OWNER_DENIED") {
		t.Fatalf("kernel owner after busy close: %v %s", e, output)
	}

	if e := held.Close(); e != nil {
		t.Fatal(e)
	}
	closeDB(t, d)
	reopened, e := Open(testContext(t), p, Options{})
	if e != nil {
		t.Fatal(e)
	}
	closeDB(t, reopened)
}
