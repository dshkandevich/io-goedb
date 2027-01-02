package sqlite

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"syscall"

	"github.com/ncruces/go-sqlite3"
)

// Snapshot is the internal native backup smoke primitive, not a public artifact
// or restore API. It exclusively creates owned isolated staging and returns
// captured metadata only after successful native finish and verification.
// A failed destination is retained as incomplete evidence, never activated.
func (d *DB) Snapshot(ctx context.Context, target string) (Metadata, error) {
	return d.SnapshotBudget(ctx, target, 1<<40)
}
func (d *DB) SnapshotBudget(ctx context.Context, target string, maxBytes int64) (metadata Metadata, retErr error) {
	if maxBytes < 4096 || maxBytes > 1<<40 {
		return Metadata{}, fail("EDB_ARTIFACT_LIMIT")
	}

	ctx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	c, release, e := d.acquire(ctx, false)
	if e != nil {
		return Metadata{}, e
	}
	defer release()
	o, e := own(target, true)
	if e != nil {
		return Metadata{}, e
	}
	defer func() {
		if o.retained != nil {
			metadata = Metadata{}
			retErr = fail("EDB_SNAPSHOT_CLEANUP_UNCERTAIN")
			return
		}
		if e := o.protectSidecars(); retErr == nil {
			retErr = e
		}
		if e := o.release(); retErr == nil {
			retErr = e
		}
		if retErr != nil {
			metadata = Metadata{}
		}
	}()
	f, e := privateFile(o.dir, "database.edb", syscall.O_RDWR|syscall.O_CREAT|syscall.O_EXCL)
	if e != nil {
		return Metadata{}, e
	}
	if e = f.Close(); e != nil {
		return Metadata{}, safeError(e)
	}
	filename := fmt.Sprintf("/proc/self/fd/%d/database.edb", o.dir.Fd())
	u := url.URL{Scheme: "file", Path: filename}
	q := url.Values{"mode": {"rw"}, "_pragma": {"synchronous(FULL)"}}
	u.RawQuery = q.Encode()
	if e = c.Exec("BEGIN DEFERRED"); e != nil {
		return Metadata{}, safeError(e)
	}
	defer func() {
		if !c.GetAutocommit() && rollback(c) != nil {
			d.markUnavailable()
		}
	}()
	// Establish the exact source read snapshot before initializing native backup.
	captured, e := readMetadata(c)
	if e != nil {
		return Metadata{}, e
	}
	pagesText, e := scalar(c, "PRAGMA page_count")
	if e != nil {
		return Metadata{}, e
	}
	sizeText, e := scalar(c, "PRAGMA page_size")
	if e != nil {
		return Metadata{}, e
	}
	pages, e := strconv.ParseInt(pagesText, 10, 64)
	if e != nil {
		return Metadata{}, fail("EDB_ARTIFACT_LIMIT")
	}
	size, e := strconv.ParseInt(sizeText, 10, 64)
	if e != nil || pages < 1 || size < 512 || size > 65536 || pages > maxBytes/size {
		return Metadata{}, fail("EDB_ARTIFACT_LIMIT")
	}
	var fs syscall.Statfs_t
	if e = syscall.Fstatfs(int(o.dir.Fd()), &fs); e != nil {
		return Metadata{}, safeError(e)
	}
	if uint64(fs.Bavail)*uint64(fs.Bsize) < uint64(pages*size)+(16<<20) {
		return Metadata{}, fail("EDB_DISK_PRESSURE")
	}
	b, e := c.BackupInit("main", u.String())
	if e != nil {
		return Metadata{}, safeError(e)
	}
	for {
		if e = ctx.Err(); e != nil {
			break
		}
		var done bool
		done, e = b.Step(16)
		if e != nil || done {
			break
		}
	}
	e = errors.Join(e, b.Close())
	if e != nil {
		return Metadata{}, safeError(e)
	}
	if e = c.Exec("COMMIT"); e != nil {
		return Metadata{}, safeError(e)
	}
	verified, e := inspectFile(ctx, filename, o)
	if e != nil {
		return Metadata{}, e
	}
	if verified != captured {
		return Metadata{}, fail("EDB_SNAPSHOT_IDENTITY_MISMATCH")
	}
	f, e = privateFile(o.dir, "database.edb", syscall.O_RDONLY)
	if e != nil {
		return Metadata{}, e
	}
	e = f.Sync()
	ce := f.Close()
	if e = errors.Join(e, ce); e != nil {
		return Metadata{}, safeError(e)
	}
	if e = o.dir.Sync(); e != nil {
		return Metadata{}, safeError(e)
	}
	if e = ctx.Err(); e != nil {
		return Metadata{}, safeError(e)
	}
	return verified, nil
}

func inspectFile(ctx context.Context, path string, owner *ownership) (_ Metadata, retErr error) {
	c, e := sqlite3.OpenFlags(path, sqlite3.OPEN_READONLY)
	if e != nil {
		return Metadata{}, safeError(e)
	}
	owner.retained = c
	defer func() {
		if e := c.Close(); e != nil {
			retErr = safeError(e)
			return
		}
		owner.retained = nil
	}()
	c.SetInterrupt(ctx)
	m, e := readMetadata(c)
	if e != nil {
		return Metadata{}, e
	}
	check, e := scalar(c, "PRAGMA integrity_check")
	if e != nil {
		return Metadata{}, safeError(e)
	}
	if check != "ok" {
		return Metadata{}, fail("EDB_INTEGRITY_FAILURE")
	}
	return m, nil
}
