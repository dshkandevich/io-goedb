package ioedb

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"github.com/ncruces/go-sqlite3"
	ioerrors "gitlab.p0w.ru/adm/go-libs/go-ioerrors"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
)

func TestBackupNativeArtifactAndNoReplace(t *testing.T) {
	ctx := context.Background()
	d, c, _, _ := basicDatabase(t)
	r, e := c.Insert(ctx, basicModel{Name: "captured", Value: 7}, InsertOptions{})
	if e != nil {
		t.Fatal(e)
	}
	target := filepath.Join(t.TempDir(), "bundle")
	result, e := d.Backup(ctx, target, BackupOptions{AllowOrdinaryCleartext: true})
	if e != nil || result.State != Verified || !result.Published || !result.ID.Valid() {
		t.Fatal("backup", result.State, e)
	}
	raw, e := os.ReadFile(filepath.Join(target, "manifest.json"))
	if e != nil {
		t.Fatal(e)
	}
	digest := sha256.Sum256(raw)
	if hex.EncodeToString(digest[:]) != result.ManifestSHA256 {
		t.Fatal("manifest digest")
	}
	var manifest BackupManifest
	if json.Unmarshal(raw, &manifest) != nil || manifest.ID != result.ID || manifest.Source.DatabaseID != d.Metadata().DatabaseID || manifest.Source.GenerationID != d.Metadata().GenerationID || !manifest.Complete {
		t.Fatal("manifest identity")
	}
	options := d.artifactOptions()
	snap, e := openCaptured(ctx, filepath.Join(target, "snapshot"), options)
	if e != nil {
		t.Fatal(e)
	}
	binding := snap.catalog["one/items"]
	e = snap.engine.Read(ctx, func(conn *sqlite3.Conn) error {
		record, e := readStored(conn, binding, r.ID, snap.Metadata().GenerationID)
		if e != nil {
			return e
		}
		got, e := decodeRecord(c.schema, record)
		if e != nil {
			return e
		}
		if got.Value.Value != 7 {
			t.Fatal("copied row missing")
		}
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = snap.engine.Write(ctx, func(*sqlite3.Conn) error { return nil }); e == nil {
		t.Fatal("read-only artifact admitted writes")
	}
	if e = snap.Close(ctx); e != nil {
		t.Fatal(e)
	}
	if _, e = Open(ctx, filepath.Join(target, "snapshot"), options); e == nil {
		t.Fatal("ordinary writable artifact Open")
	}
	if _, e = d.Backup(ctx, target, BackupOptions{AllowOrdinaryCleartext: true}); e == nil {
		t.Fatal("backup overwrote target")
	}
	after, _ := os.ReadFile(filepath.Join(target, "manifest.json"))
	if string(after) != string(raw) {
		t.Fatal("immutable manifest changed")
	}
	if _, e = d.Backup(ctx, filepath.Join(t.TempDir(), "unsafe"), BackupOptions{}); e == nil {
		t.Fatal("ordinary data confidentiality policy missing")
	}
}
func TestBackupQuiescedLimitsAndCancellation(t *testing.T) {
	ctx := context.Background()
	d, c, _, _ := basicDatabase(t)
	record, e := c.Insert(ctx, basicModel{Name: "state"}, InsertOptions{})
	if e != nil {
		t.Fatal(e)
	}
	target := filepath.Join(t.TempDir(), "quiesced")
	r, e := d.Backup(ctx, target, BackupOptions{AllowOrdinaryCleartext: true, Quiesced: true})
	if e != nil || !r.Published {
		t.Fatal("quiesced", e)
	}
	limited := filepath.Join(t.TempDir(), "limited")
	if _, e := d.Backup(ctx, limited, BackupOptions{AllowOrdinaryCleartext: true, MaxBytes: 4096}); e == nil {
		t.Fatal("byte budget ignored")
	}
	if _, e := os.Stat(limited); !os.IsNotExist(e) {
		t.Fatal("limited artifact published")
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	target = filepath.Join(t.TempDir(), "canceled")
	if _, e := d.Backup(canceled, target, BackupOptions{AllowOrdinaryCleartext: true}); e == nil {
		t.Fatal("cancellation ignored")
	}
	if _, e := os.Stat(target); !os.IsNotExist(e) {
		t.Fatal("canceled publication")
	}
	var called bool
	if e := d.engine.Exclusive(ctx, func(sc context.Context) error {
		called = true
		if d.engine.Ready() {
			t.Fatal("maintenance reports Ready")
		}
		if _, e := c.Get(ctx, record.ID); ioerrors.CodeOf(e) != "EDB_MAINTENANCE_BUSY" {
			t.Fatal("ordinary admission under maintenance")
		}
		return d.engine.Read(sc, func(*sqlite3.Conn) error { return nil })
	}); e != nil || !called {
		t.Fatal("exclusive lease", e)
	}
}

func TestBackupConcurrentAtomicImageAndUnknownPublication(t *testing.T) {
	ctx := context.Background()
	d, c, _, _ := basicDatabase(t)
	other, e := BindCollection(d, "two", "items", basicSchema(t))
	if e != nil {
		t.Fatal(e)
	}
	a, e := c.Insert(ctx, basicModel{Name: "atomic"}, InsertOptions{})
	if e != nil {
		t.Fatal(e)
	}
	b, e := other.Insert(ctx, basicModel{Name: "atomic"}, InsertOptions{})
	if e != nil {
		t.Fatal(e)
	}
	stop := make(chan struct{})
	done := make(chan error, 1)
	var committed atomic.Int64
	go func() {
		for n := int64(1); ; n++ {
			select {
			case <-stop:
				done <- nil
				return
			default:
			}
			_, e := d.WriteTx(ctx, MutationContext{}, func(sc context.Context, tx *WriteTx) error {
				one, e := Bind(tx, c)
				if e != nil {
					return e
				}
				two, e := Bind(tx, other)
				if e != nil {
					return e
				}
				old, e := one.Get(sc, a.ID)
				if e != nil {
					return e
				}
				if _, e = one.Replace(sc, a.ID, old.Revision, basicModel{Name: "atomic", Value: n}, MutationContext{}); e != nil {
					return e
				}
				old, e = two.Get(sc, b.ID)
				if e != nil {
					return e
				}
				_, e = two.Replace(sc, b.ID, old.Revision, basicModel{Name: "atomic", Value: n}, MutationContext{})
				return e
			})
			if e != nil {
				done <- e
				return
			}
			committed.Store(n)
		}
	}()
	target := filepath.Join(t.TempDir(), "concurrent")
	result, e := d.Backup(ctx, target, BackupOptions{AllowOrdinaryCleartext: true})
	close(stop)
	writerErr := <-done
	if e != nil || writerErr != nil || committed.Load() == 0 {
		t.Fatal("concurrent capture", e, writerErr)
	}
	captured, e := openCaptured(ctx, filepath.Join(target, "snapshot"), d.artifactOptions())
	if e != nil {
		t.Fatal(e)
	}
	defer captured.Close(ctx)
	var values [2]int64
	if e = captured.engine.Read(ctx, func(conn *sqlite3.Conn) error {
		for i, x := range []struct {
			binding catalogCollection
			id      RecordID
		}{{captured.catalog["one/items"], a.ID}, {captured.catalog["two/items"], b.ID}} {
			r, e := readStored(conn, x.binding, x.id, captured.Metadata().GenerationID)
			if e != nil {
				return e
			}
			decoded, e := decodeRecord(c.schema, r)
			if e != nil {
				return e
			}
			values[i] = decoded.Value.Value
		}
		return nil
	}); e != nil {
		t.Fatal(e)
	}
	if values[0] != values[1] || values[0] > committed.Load() {
		t.Fatal("torn native image")
	}
	if !result.ID.Valid() {
		t.Fatal("backup identity")
	}
	unknownPath := filepath.Join(t.TempDir(), "unknown")
	d.backupFault = func(phase string) error {
		if phase == "after-rename-before-parent-sync" {
			return errors.New("synthetic publication acknowledgement fault")
		}
		return nil
	}
	unknown, e := d.Backup(ctx, unknownPath, BackupOptions{AllowOrdinaryCleartext: true})
	d.backupFault = nil
	if e == nil || unknown.State != PublicationUnknown || !unknown.Published {
		t.Fatal("unknown outcome", unknown.State, e)
	}
	raw, e := os.ReadFile(filepath.Join(unknownPath, "manifest.json"))
	if e != nil {
		t.Fatal(e)
	}
	var manifest BackupManifest
	if json.Unmarshal(raw, &manifest) != nil || manifest.ID != unknown.ID {
		t.Fatal("reconcile exact BackupID")
	}
	proof, verification, e := VerifyBackup(ctx, unknownPath, ArtifactTrust{ExpectedID: unknown.ID, ExpectedManifestSHA256: unknown.ManifestSHA256, AllowOrdinaryCleartext: true, Options: d.artifactOptions()})
	if e != nil || !verification.Passed || proof.ID() != unknown.ID {
		t.Fatal("public exact publication reconciliation", e)
	}
	if _, e = d.Backup(ctx, unknownPath, BackupOptions{AllowOrdinaryCleartext: true}); e == nil {
		t.Fatal("blind replay overwrote published-unknown")
	}
}
