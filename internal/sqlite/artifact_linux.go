package sqlite

import (
	"context"
	"fmt"
	"github.com/ncruces/go-sqlite3"
	"golang.org/x/sys/unix"
	"io"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

// ArtifactDirectory anchors operations to a private, exclusively owned directory.
// Internal only: it is not an alternate application SQL or filesystem API.
type ArtifactDirectory struct{ owner *ownership }

func CreateArtifactDirectory(path string) (*ArtifactDirectory, error) {
	o, e := own(path, true)
	if e != nil {
		return nil, e
	}
	return &ArtifactDirectory{o}, nil
}
func OpenArtifactDirectory(path string) (*ArtifactDirectory, error) {
	o, e := own(path, false)
	if e != nil {
		return nil, e
	}
	return &ArtifactDirectory{o}, nil
}
func (a *ArtifactDirectory) Close() error {
	if a.owner == nil || a.owner.dir == nil {
		return nil
	}
	if a.owner.retained != nil {
		return fail("EDB_CLEANUP_UNCERTAIN")
	}
	err := a.owner.protectSidecars()
	if ce := a.owner.release(); err == nil {
		err = ce
	}
	return err
}
func (a *ArtifactDirectory) Sync() error { return safeError(a.owner.dir.Sync()) }
func (a *ArtifactDirectory) CreateFile(name string) (*os.File, error) {
	if filepath.Base(name) != name {
		return nil, fail("EDB_UNSAFE_PATH")
	}
	return privateFile(a.owner.dir, name, syscall.O_WRONLY|syscall.O_CREAT|syscall.O_EXCL)
}
func (a *ArtifactDirectory) ReadFile(name string, limit int64) ([]byte, error) {
	if filepath.Base(name) != name || limit < 1 {
		return nil, fail("EDB_UNSAFE_PATH")
	}
	f, e := privateFile(a.owner.dir, name, syscall.O_RDONLY)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil || st.Size() > limit {
		return nil, fail("EDB_ARTIFACT_LIMIT")
	}
	raw, e := io.ReadAll(io.LimitReader(f, limit+1))
	if e != nil {
		return nil, safeError(e)
	}
	if int64(len(raw)) > limit {
		return nil, fail("EDB_ARTIFACT_LIMIT")
	}
	return raw, nil
}

// PublishArtifact never replaces a path; rename and parent sync are separate
// outcome boundaries. A sync error after rename must be reconciled, not retried.
func PublishArtifact(stage, target string) (bool, error) {
	return PublishArtifactBoundary(stage, target, nil)
}
func PublishArtifactBoundary(stage, target string, afterRename func() error) (bool, error) {
	if filepath.Dir(stage) != filepath.Dir(target) || filepath.Clean(stage) != stage || filepath.Clean(target) != target || stage == target {
		return false, fail("EDB_UNSAFE_PATH")
	}
	parent, e := openPath(filepath.Dir(target), false)
	if e != nil {
		return false, e
	}
	defer parent.Close()
	if e = unix.Renameat2(int(parent.Fd()), filepath.Base(stage), int(parent.Fd()), filepath.Base(target), unix.RENAME_NOREPLACE); e != nil {
		return false, safeError(e)
	}
	if afterRename != nil {
		if e = afterRename(); e != nil {
			return true, safeError(e)
		}
	}
	if e = parent.Sync(); e != nil {
		return true, safeError(e)
	}
	return true, nil
}

// OpenSnapshot is an internal read-only managed handle for a standalone immutable
// captured file. It cannot admit writes, including accidental internal write calls.
func OpenSnapshot(ctx context.Context, path string, o Options) (*DB, error) {
	return openSnapshot(ctx, path, o, nil)
}

// OpenOwnedSnapshot borrows a held recovery fence; Close drains native resources
// without releasing or replacing the caller's original lock.
func OpenOwnedSnapshot(ctx context.Context, a *ArtifactDirectory, o Options) (*DB, error) {
	if a == nil || a.owner == nil || a.owner.dir == nil || a.owner.retained != nil {
		return nil, fail("EDB_OWNED")
	}
	return openSnapshot(ctx, "", o, a.owner)
}
func openSnapshot(ctx context.Context, path string, o Options, borrowed *ownership) (_ *DB, retErr error) {
	resources, e := NormalizeResources(o.Resources)
	o.Resources = resources
	if e != nil {
		return nil, e
	}
	if o.Format < 1 || o.Format > 4 || o.Format >= 2 && o.Validate == nil {
		return nil, fail("EDB_INVALID_OPTIONS")
	}
	owner := borrowed
	if owner == nil {
		owner, e = own(path, false)
		if e != nil {
			return nil, e
		}
	}
	d := &DB{owner: owner, borrowedOwnership: borrowed != nil, readOnly: true, resources: o.Resources, coreResources: true, pending: make(chan struct{}, o.Resources.Pending), readerStarted: make(map[*sqlite3.Conn]time.Time), writer: make(chan *sqlite3.Conn, 1), readers: make(chan *sqlite3.Conn, 1), stopping: make(chan struct{}), drained: make(chan struct{}), closing: make(chan struct{}, 1)}
	probe, e := privateFile(owner.dir, "database.edb", syscall.O_RDONLY)
	if e != nil {
		if borrowed == nil {
			owner.release()
		}
		return nil, e
	}
	probe.Close()
	owner.retained = d
	defer func() {
		if retErr != nil {
			for _, c := range d.conns {
				if e := c.Close(); e != nil {
					retErr = fail("EDB_CLEANUP_UNCERTAIN")
					return
				}
			}
			if borrowed == nil {
				_ = owner.release()
			} else {
				owner.retained = nil
			}
		}
	}()
	c, e := sqlite3.OpenFlags(fmt.Sprintf("/proc/self/fd/%d/database.edb", owner.dir.Fd()), sqlite3.OPEN_READONLY)
	if e != nil {
		return nil, safeError(e)
	}
	d.conns = append(d.conns, c)
	c.SetInterrupt(ctx)
	d.meta, e = readMetadata(c)
	if e != nil {
		return nil, e
	}
	if d.meta.FormatVersion != o.Format {
		return nil, fail("EDB_UNSUPPORTED_FORMAT")
	}
	if o.Validate != nil {
		if e = o.Validate(c); e != nil {
			return nil, safeError(e)
		}
	}
	if e = d.roleConfigure(c, true); e != nil {
		return nil, safeError(e)
	}
	if e = owner.protectSidecars(); e != nil {
		return nil, e
	}
	c.SetInterrupt(context.Background())
	d.readers <- c
	return d, nil
}

func (a *ArtifactDirectory) OpenReadFile(name string) (*os.File, error) {
	if filepath.Base(name) != name {
		return nil, fail("EDB_UNSAFE_PATH")
	}
	return privateFile(a.owner.dir, name, syscall.O_RDONLY)
}
func MarkSnapshot(path, artifactID string) error {
	o, e := own(path, false)
	if e != nil {
		return e
	}
	defer o.release()
	f, e := privateFile(o.dir, "artifact.marker", syscall.O_WRONLY|syscall.O_CREAT|syscall.O_EXCL)
	if e != nil {
		return e
	}
	if _, e = f.WriteString(artifactID); e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e != nil {
		return safeError(e)
	}
	if ce != nil {
		return safeError(ce)
	}
	return safeError(o.dir.Sync())
}

func (a *ArtifactDirectory) AvailableBytes() (uint64, error) {
	var fs syscall.Statfs_t
	if e := syscall.Fstatfs(int(a.owner.dir.Fd()), &fs); e != nil {
		return 0, safeError(e)
	}
	return uint64(fs.Bavail) * uint64(fs.Bsize), nil
}

func SyncArtifactParent(path string) error {
	if !filepath.IsAbs(path) || filepath.Clean(path) != path {
		return fail("EDB_UNSAFE_PATH")
	}
	parent, e := openPath(filepath.Dir(path), false)
	if e != nil {
		return e
	}
	defer parent.Close()
	return safeError(parent.Sync())
}
