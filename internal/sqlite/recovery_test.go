package sqlite

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/ncruces/go-sqlite3"
)

func TestProcessCrashAndOwnershipRecovery(t *testing.T) {
	d, p := testDB(t)
	fixture(t, d)
	before := d.Metadata()
	closeDB(t, d)
	lockBefore, e := os.Stat(filepath.Join(p, "owner.lock"))
	if e != nil {
		t.Fatal(e)
	}
	exe, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	ctx := testContext(t)
	cmd := exec.CommandContext(ctx, exe, "-test.run=^TestCrashChild$")
	cmd.Env = append(os.Environ(), "IOEDB_CRASH_CHILD=1", "IOEDB_FIXTURE_PATH="+p)
	stdout, e := cmd.StdoutPipe()
	if e != nil {
		t.Fatal(e)
	}
	if e = cmd.Start(); e != nil {
		t.Fatal(e)
	}
	waited := false
	defer func() {
		if !waited {
			cmd.Process.Kill()
			cmd.Wait()
		}
	}()
	lines := make(chan string, 4)
	go func() {
		defer close(lines)
		scanner := bufio.NewScanner(stdout)
		for scanner.Scan() {
			select {
			case lines <- scanner.Text():
			case <-ctx.Done():
				return
			}
		}
	}()
	for _, want := range []string{"COMMITTED", "UNCOMMITTED"} {
		select {
		case got, ok := <-lines:
			if !ok || got != want {
				t.Fatalf("barrier %q expected %q", got, want)
			}
		case <-ctx.Done():
			t.Fatal("child barrier timeout")
		}
	}
	if got, e := Open(ctx, p, Options{}); e == nil {
		got.Close(ctx)
		t.Fatal("child ownership not held")
	}
	if e = cmd.Process.Kill(); e != nil {
		t.Fatal(e)
	}
	e = cmd.Wait()
	waited = true
	var exit *exec.ExitError
	if !errors.As(e, &exit) {
		t.Fatalf("not a killed child: %v", e)
	}
	status, ok := exit.Sys().(syscall.WaitStatus)
	if !ok || status.Signal() != syscall.SIGKILL {
		t.Fatal("not SIGKILL")
	}
	reopened, e := Open(ctx, p, Options{})
	if e != nil {
		t.Fatal(e)
	}
	defer closeDB(t, reopened)
	if reopened.Metadata() != before {
		t.Fatal("identity changed on crash recovery")
	}
	if readValue(t, reopened, "SELECT count(*) FROM fixture WHERE id=2") != "1" || readValue(t, reopened, "SELECT count(*) FROM fixture WHERE id=3") != "0" {
		t.Fatal("committed/uncommitted marker mismatch")
	}
	lockAfter, e := os.Stat(filepath.Join(p, "owner.lock"))
	if e != nil || !os.SameFile(lockBefore, lockAfter) {
		t.Fatal("lock removed/replaced")
	}
}

func TestCrashChild(t *testing.T) {
	if os.Getenv("IOEDB_CRASH_CHILD") != "1" {
		t.Skip("subprocess helper")
	}
	d, e := Open(testContext(t), os.Getenv("IOEDB_FIXTURE_PATH"), Options{})
	if e != nil {
		t.Fatal(e)
	}
	execWrite(t, d, `INSERT INTO fixture VALUES(2,2,2,'{}')`)
	fmt.Println("COMMITTED")
	ctx := testContext(t)
	_, e = d.Write(ctx, func(c *sqlite3.Conn) error {
		if e := c.Exec(`INSERT INTO fixture VALUES(3,3,3,'{}')`); e != nil {
			return e
		}
		fmt.Println("UNCOMMITTED")
		<-ctx.Done()
		return ctx.Err()
	})
	t.Fatalf("child was not killed: %v", e)
}

func TestNativeOnlineSnapshot(t *testing.T) {
	d, p := testDB(t)
	fixture(t, d)
	ctx := testContext(t)
	metadata := d.Metadata()
	entered, finish := make(chan struct{}), make(chan struct{})
	result := make(chan error, 1)
	var once sync.Once
	defer once.Do(func() { close(finish) })
	go func() {
		_, e := d.Write(ctx, func(c *sqlite3.Conn) error {
			if e := c.Exec(`UPDATE fixture SET a=5,b=5; INSERT INTO fixture VALUES(2,2,2,'{}')`); e != nil {
				return e
			}
			close(entered)
			return gate(ctx, finish)
		})
		result <- e
	}()
	waitSignal(t, entered)
	destination := filepath.Join(t.TempDir(), "snapshot")
	captured, e := d.Snapshot(ctx, destination)
	if e != nil {
		t.Fatal(e)
	}
	if captured != metadata {
		t.Fatal("snapshot metadata mismatch")
	}
	once.Do(func() { close(finish) })
	if e = waitError(t, result); e != nil {
		t.Fatal(e)
	}
	if readValue(t, d, "SELECT a FROM fixture WHERE id=1") != "5" {
		t.Fatal("source writer failed")
	}
	if _, e = d.Snapshot(ctx, destination); e == nil {
		t.Fatal("overwrote destination")
	}
	// An offline read-only inspection, never writable restore activation.
	o, e := own(destination, false)
	if e != nil {
		t.Fatal(e)
	}
	defer o.release()
	c, e := sqlite3.OpenFlags(filepath.Join(destination, "database.edb"), sqlite3.OPEN_READONLY)
	if e != nil {
		t.Fatal(e)
	}
	defer c.Close()
	c.SetInterrupt(ctx)
	for _, q := range []struct{ sql, want string }{{"PRAGMA integrity_check", "ok"}, {"SELECT count(*) FROM fixture", "1"}, {"SELECT a FROM fixture WHERE id=1", "0"}} {
		got, e := scalar(c, q.sql)
		if e != nil || got != q.want {
			t.Fatalf("snapshot content: %q %v", got, e)
		}
	}
	m, e := readMetadata(c)
	if e != nil || m != metadata {
		t.Fatal("snapshot identity")
	}
	if d.Metadata() != metadata {
		t.Fatal("backup changed source identity")
	}
	if _, e = os.Stat(filepath.Join(p, "owner.lock")); e != nil {
		t.Fatal(e)
	}
}

func TestSnapshotCancellationAndFailure(t *testing.T) {
	d, _ := testDB(t)
	fixture(t, d)
	ctx, cancel := context.WithCancel(testContext(t))
	cancel()
	target := filepath.Join(t.TempDir(), "cancelled")
	if m, e := d.Snapshot(ctx, target); e == nil || m.DatabaseID.Valid() {
		t.Fatal("cancelled backup complete")
	}
	if _, e := os.Stat(target); !errors.Is(e, os.ErrNotExist) {
		t.Fatal("cancelled backup created target")
	}
	target = filepath.Join(t.TempDir(), "existing")
	if e := os.WriteFile(target, []byte("synthetic evidence"), 0600); e != nil {
		t.Fatal(e)
	}
	if m, e := d.Snapshot(testContext(t), target); e == nil || m.DatabaseID.Valid() {
		t.Fatal("failed backup complete")
	}
	contents, e := os.ReadFile(target)
	if e != nil || string(contents) != "synthetic evidence" {
		t.Fatal("overwrote evidence")
	}
	// Saturate the real reader pool. A backup deadline during admission must unwind.
	held := make([]func(), 0, cap(d.readers))
	for range cap(d.readers) {
		_, release, e := d.acquire(testContext(t), false)
		if e != nil {
			t.Fatal(e)
		}
		held = append(held, release)
	}
	defer func() {
		for _, release := range held {
			release()
		}
	}()
	short, cancel := context.WithTimeout(testContext(t), 10*time.Millisecond)
	defer cancel()
	if m, e := d.Snapshot(short, filepath.Join(t.TempDir(), "waiting")); !errors.Is(e, context.DeadlineExceeded) || m.DatabaseID.Valid() {
		t.Fatalf("admission cancel: %v", e)
	}
	for _, release := range held {
		release()
	}
	held = nil
	execWrite(t, d, "UPDATE fixture SET a=1,b=1")
}

func TestCorruptAndUnsuccessfulOpenPreservesEvidence(t *testing.T) {
	d, p := testDB(t)
	closeDB(t, d)
	main := filepath.Join(p, "database.edb")
	corrupt := make([]byte, 4096)
	for i := range corrupt {
		corrupt[i] = 0x7f
	}
	if e := os.WriteFile(main, corrupt, 0600); e != nil {
		t.Fatal(e)
	}
	// A valid retained WAL can legitimately repair a damaged main header. This
	// fixture corrupts the closed owned WAL too, so no intact recovery set exists.
	if _, err := os.Stat(filepath.Join(p, "database.edb-wal")); err == nil {
		if err = os.WriteFile(filepath.Join(p, "database.edb-wal"), corrupt, 0600); err != nil {
			t.Fatal(err)
		}
	}
	for range 2 {
		if got, e := Open(testContext(t), p, Options{}); e == nil {
			got.Close(testContext(t))
			t.Fatal("corruption accepted")
		}
	}
	actual, e := os.ReadFile(main)
	if e != nil || string(actual) != string(corrupt) {
		t.Fatal("evidence reset")
	}
	regular := filepath.Join(t.TempDir(), "not-directory")
	if e = os.WriteFile(regular, []byte("fixture"), 0600); e != nil {
		t.Fatal(e)
	}
	if got, e := Open(testContext(t), regular, Options{}); e == nil {
		got.Close(testContext(t))
		t.Fatal("regular path accepted")
	}
}

// Focused selected-driver integration regression, not a full upstream fault
// reproducer: one bounded test-owned maintenance connection checkpoints while
// the existing managed writer changes the same local WAL database.
func TestConcurrentWriterPassiveCheckpoint(t *testing.T) {
	d, p := testDB(t)
	fixture(t, d)
	ctx := testContext(t)
	checkpoint, e := sqlite3.OpenFlags(filepath.Join(p, "database.edb"), sqlite3.OPEN_READWRITE)
	if e != nil {
		t.Fatal(e)
	}
	defer checkpoint.Close()
	checkpoint.SetInterrupt(ctx)
	if e = configure(checkpoint, false); e != nil {
		t.Fatal(e)
	}
	done := make(chan error, 1)
	started := make(chan struct{})
	go func() {
		close(started)
		for range 32 {
			if e := checkpoint.Exec("PRAGMA wal_checkpoint(PASSIVE)"); e != nil {
				done <- e
				return
			}
		}
		done <- nil
	}()
	waitSignal(t, started)
	for range 32 {
		execWrite(t, d, "UPDATE fixture SET a=a+1,b=b+1")
	}
	if e = waitError(t, done); e != nil {
		t.Fatal(e)
	}
	if readValue(t, d, "SELECT a FROM fixture") != "32" || readValue(t, d, "PRAGMA integrity_check") != "ok" {
		t.Fatal("checkpoint/write mismatch")
	}
}
