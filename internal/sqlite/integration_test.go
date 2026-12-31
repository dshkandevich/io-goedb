package sqlite

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ncruces/go-sqlite3"
)

const fixtureDDL = `CREATE TABLE fixture(id INTEGER PRIMARY KEY, a INTEGER NOT NULL, b INTEGER NOT NULL, payload TEXT NOT NULL CHECK(json_valid(payload))) STRICT`

func fixture(t *testing.T, d *DB) {
	t.Helper()
	execWrite(t, d, fixtureDDL+`; INSERT INTO fixture VALUES(1,0,0,'{"value":"synthetic"}');`)
}
func readValue(t *testing.T, d *DB, q string) string {
	t.Helper()
	var v string
	if e := d.Read(testContext(t), func(c *sqlite3.Conn) error { var e error; v, e = scalar(c, q); return e }); e != nil {
		t.Fatal(e)
	}
	return v
}
func waitSignal(t *testing.T, ch <-chan struct{}) {
	t.Helper()
	select {
	case <-ch:
	case <-testContext(t).Done():
		t.Fatal("synchronization deadline")
	}
}
func waitError(t *testing.T, ch <-chan error) error {
	t.Helper()
	select {
	case e := <-ch:
		return e
	case <-testContext(t).Done():
		t.Fatal("operation deadline")
		return nil
	}
}
func gate(ctx context.Context, ch <-chan struct{}) error {
	select {
	case <-ch:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func TestFixtureCRUDReopenAndRollback(t *testing.T) {
	d, p := testDB(t)
	fixture(t, d)
	execWrite(t, d, `INSERT INTO fixture VALUES(2,2,2,'{"value":"second"}'); UPDATE fixture SET a=3,b=3 WHERE id=1; DELETE FROM fixture WHERE id=2;`)
	if got := readValue(t, d, "SELECT a FROM fixture WHERE id=1"); got != "3" {
		t.Fatal(got)
	}
	out, e := d.Write(testContext(t), func(c *sqlite3.Conn) error {
		if e := c.Exec("UPDATE fixture SET a=99,b=99; INSERT INTO fixture VALUES(2,2,2,'{}')"); e != nil {
			return e
		}
		return errors.New("synthetic forced rollback")
	})
	if e == nil || out != NotApplied {
		t.Fatal("rollback classification")
	}
	if readValue(t, d, "SELECT a FROM fixture WHERE id=1") != "3" || readValue(t, d, "SELECT count(*) FROM fixture") != "1" {
		t.Fatal("partial write")
	}
	closeDB(t, d)
	d, e = Open(testContext(t), p, Options{})
	if e != nil {
		t.Fatal(e)
	}
	defer closeDB(t, d)
	if readValue(t, d, "SELECT json_extract(payload,'$.value') FROM fixture WHERE id=1") != "synthetic" {
		t.Fatal("reopen mismatch")
	}
}

func TestCommitVisibilityAndSnapshot(t *testing.T) {
	d, _ := testDB(t)
	fixture(t, d)
	ctx := testContext(t)
	changed, finish := make(chan struct{}), make(chan struct{})
	result := make(chan error, 1)
	var once sync.Once
	defer once.Do(func() { close(finish) })
	go func() {
		_, e := d.Write(ctx, func(c *sqlite3.Conn) error {
			if e := c.Exec("UPDATE fixture SET a=1,b=1 WHERE id=1"); e != nil {
				return e
			}
			close(changed)
			return gate(ctx, finish)
		})
		result <- e
	}()
	waitSignal(t, changed)
	if readValue(t, d, "SELECT a FROM fixture") != "0" {
		t.Fatal("dirty read")
	}
	once.Do(func() { close(finish) })
	if e := waitError(t, result); e != nil {
		t.Fatal(e)
	}
	if readValue(t, d, "SELECT a FROM fixture") != "1" {
		t.Fatal("committed value absent")
	}
	snapshot, advance := make(chan struct{}), make(chan struct{})
	result = make(chan error, 1)
	var advanceOnce sync.Once
	defer advanceOnce.Do(func() { close(advance) })
	go func() {
		result <- d.Read(ctx, func(c *sqlite3.Conn) error {
			first, e := scalar(c, "SELECT a FROM fixture")
			if e != nil {
				return e
			}
			close(snapshot)
			if e = gate(ctx, advance); e != nil {
				return e
			}
			second, e := scalar(c, "SELECT a FROM fixture")
			if e == nil && second != first {
				return errors.New("inconsistent snapshot")
			}
			return e
		})
	}()
	waitSignal(t, snapshot)
	execWrite(t, d, "UPDATE fixture SET a=2,b=2 WHERE id=1")
	advanceOnce.Do(func() { close(advance) })
	if e := waitError(t, result); e != nil {
		t.Fatal(e)
	}
	if readValue(t, d, "SELECT a FROM fixture") != "2" {
		t.Fatal("new snapshot stale")
	}
}

func TestConcurrentReadersSerializedWriters(t *testing.T) {
	d, _ := testDB(t)
	fixture(t, d)
	ctx := testContext(t)
	const writers = 8
	const writes = 20
	results := make(chan error, writers+4)
	for range writers {
		go func() {
			for range writes {
				out, e := d.Write(ctx, func(c *sqlite3.Conn) error {
					if e := c.Exec("UPDATE fixture SET a=a+1"); e != nil {
						return e
					}
					return c.Exec("UPDATE fixture SET b=b+1")
				})
				if e != nil || out != Committed {
					results <- fmt.Errorf("write outcome %d: %w", out, e)
					return
				}
			}
			results <- nil
		}()
	}
	for range 4 {
		go func() {
			for range 40 {
				e := d.Read(ctx, func(c *sqlite3.Conn) error {
					v, e := scalar(c, "SELECT a=b FROM fixture")
					if e == nil && v != "1" {
						return errors.New("partial state")
					}
					return e
				})
				if e != nil {
					results <- e
					return
				}
			}
			results <- nil
		}()
	}
	for range writers + 4 {
		if e := waitError(t, results); e != nil {
			t.Fatal(e)
		}
	}
	if readValue(t, d, "SELECT a FROM fixture") != "160" || readValue(t, d, "SELECT b FROM fixture") != "160" {
		t.Fatal("lost write")
	}
}

func TestWriterCancellationAndPanicRollback(t *testing.T) {
	d, _ := testDB(t)
	fixture(t, d)
	ctx := testContext(t)
	entered, finish := make(chan struct{}), make(chan struct{})
	result := make(chan error, 1)
	var once sync.Once
	defer once.Do(func() { close(finish) })
	go func() {
		_, e := d.Write(ctx, func(*sqlite3.Conn) error { close(entered); return gate(ctx, finish) })
		result <- e
	}()
	waitSignal(t, entered)
	short, cancel := context.WithTimeout(ctx, 10*time.Millisecond)
	defer cancel()
	out, e := d.Write(short, func(*sqlite3.Conn) error { t.Error("cancelled admission callback ran"); return nil })
	if !errors.Is(e, context.DeadlineExceeded) || out != NotApplied {
		t.Fatalf("queue cancellation: %v %v", out, e)
	}
	once.Do(func() { close(finish) })
	if e := waitError(t, result); e != nil {
		t.Fatal(e)
	}
	func() {
		defer func() {
			if recover() == nil {
				t.Error("panic not propagated")
			}
		}()
		_, _ = d.Write(ctx, func(c *sqlite3.Conn) error {
			if e := c.Exec("UPDATE fixture SET a=9,b=9"); e != nil {
				t.Fatal(e)
			}
			panic("synthetic panic")
		})
	}()
	if readValue(t, d, "SELECT a FROM fixture") != "0" {
		t.Fatal("panic committed")
	}
	execWrite(t, d, "UPDATE fixture SET a=1,b=1")
}

func TestIndependentDatabasesAndOwners(t *testing.T) {
	a, _ := testDB(t)
	b, p := testDB(t)
	fixture(t, a)
	fixture(t, b)
	ctx := testContext(t)
	entered, finish := make(chan struct{}), make(chan struct{})
	result := make(chan error, 1)
	var once sync.Once
	defer once.Do(func() { close(finish) })
	go func() {
		_, e := a.Write(ctx, func(*sqlite3.Conn) error { close(entered); return gate(ctx, finish) })
		result <- e
	}()
	waitSignal(t, entered)
	execWrite(t, b, "UPDATE fixture SET a=1,b=1")
	exe, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	child := exec.CommandContext(ctx, exe, "-test.run=^TestOwnerChild$")
	child.Env = append(os.Environ(), "IOEDB_OWNER_CHILD=1", "IOEDB_FIXTURE_PATH="+p)
	output, e := child.CombinedOutput()
	if e != nil || !strings.Contains(string(output), "OWNER_DENIED") {
		t.Fatalf("child owner: %v %s", e, output)
	}
	once.Do(func() { close(finish) })
	if e = waitError(t, result); e != nil {
		t.Fatal(e)
	}
	for _, path := range []string{p, filepath.Join(p, "database.edb"), filepath.Join(p, "owner.lock"), filepath.Join(p, "database.edb-wal"), filepath.Join(p, "database.edb-shm")} {
		info, e := os.Stat(path)
		if e != nil {
			t.Fatal(e)
		}
		want := os.FileMode(0600)
		if path == p {
			want = 0700
		}
		if info.Mode().Perm() != want {
			t.Fatalf("private mode: %s", info.Mode())
		}
	}
}

func TestOwnerChild(t *testing.T) {
	if os.Getenv("IOEDB_OWNER_CHILD") != "1" {
		t.Skip("subprocess helper")
	}
	d, e := Open(testContext(t), os.Getenv("IOEDB_FIXTURE_PATH"), Options{})
	if e == nil {
		d.Close(testContext(t))
		t.Fatal("acquired parent's owner")
	}
	fmt.Println("OWNER_DENIED")
}

func TestRejectUnsafePathsAndPermissions(t *testing.T) {
	for _, kind := range []string{"directory_symlink", "ancestor_symlink", "main_symlink", "main_hardlink", "lock_symlink", "lock_hardlink", "unsafe_mode"} {
		t.Run(kind, func(t *testing.T) {
			d, p := testDB(t)
			closeDB(t, d)
			target := p
			switch kind {
			case "directory_symlink":
				target = filepath.Join(t.TempDir(), "link")
				if e := os.Symlink(p, target); e != nil {
					t.Fatal(e)
				}
			case "ancestor_symlink":
				parent := filepath.Join(t.TempDir(), "parent")
				if e := os.Symlink(filepath.Dir(p), parent); e != nil {
					t.Fatal(e)
				}
				target = filepath.Join(parent, "db")
			case "main_symlink", "lock_symlink":
				name := "database.edb"
				if kind == "lock_symlink" {
					name = "owner.lock"
				}
				original := filepath.Join(p, name)
				saved := filepath.Join(t.TempDir(), name)
				if e := os.Rename(original, saved); e != nil {
					t.Fatal(e)
				}
				if e := os.Symlink(saved, original); e != nil {
					t.Fatal(e)
				}
			case "main_hardlink", "lock_hardlink":
				name := "database.edb"
				if kind == "lock_hardlink" {
					name = "owner.lock"
				}
				if e := os.Link(filepath.Join(p, name), filepath.Join(t.TempDir(), "alias")); e != nil {
					t.Fatal(e)
				}
			case "unsafe_mode":
				if e := os.Chmod(filepath.Join(p, "database.edb"), 0644); e != nil {
					t.Fatal(e)
				}
			}
			if got, e := Open(testContext(t), target, Options{}); e == nil {
				got.Close(testContext(t))
				t.Fatal("unsafe path accepted")
			}
		})
	}
	parent := t.TempDir()
	link := filepath.Join(t.TempDir(), "link")
	if e := os.Symlink(parent, link); e != nil {
		t.Fatal(e)
	}
	if d, e := Create(testContext(t), filepath.Join(link, "newdb"), Options{Name: "fixture"}); e == nil {
		closeDB(t, d)
		t.Fatal("created via ancestor symlink")
	}
	if _, e := os.Stat(filepath.Join(parent, "newdb")); !errors.Is(e, os.ErrNotExist) {
		t.Fatal("unsafe Create touched destination")
	}
}
