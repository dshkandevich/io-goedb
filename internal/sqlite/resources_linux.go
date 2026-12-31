package sqlite

import (
	"context"
	"fmt"
	"strconv"
	"syscall"
	"time"

	"github.com/ncruces/go-sqlite3"
)

// Resources is validated before ownership. Zero fields select conservative defaults.
// CacheKiB is a per-connection suggestion, not RSS. Pending bounds caller admission.
type Resources struct {
	CacheKiB, Pending, AutoCheckpoint int
	Busy, Timeout                     time.Duration
	MaxPages                          int64
}

func NormalizeResources(r Resources) (Resources, error) {
	if r.CacheKiB == 0 {
		r.CacheKiB = 1024
	}
	if r.Pending == 0 {
		r.Pending = 32
	}
	if r.AutoCheckpoint == 0 {
		r.AutoCheckpoint = 1000
	}
	if r.Busy == 0 {
		r.Busy = 100 * time.Millisecond
	}
	if r.Timeout == 0 {
		r.Timeout = 5 * time.Second
	}
	if r.CacheKiB < 64 || r.CacheKiB > 65536 || r.Pending < 1 || r.Pending > 256 || r.AutoCheckpoint < 1 || r.AutoCheckpoint > 100000 || r.Busy < time.Millisecond || r.Busy > time.Second || r.Timeout < time.Millisecond || r.Timeout > 30*time.Second || r.Busy > r.Timeout || r.MaxPages < 0 || r.MaxPages > 1<<30 {
		return r, fail("EDB_INVALID_OPTIONS")
	}
	return r, nil
}
func configureResources(c *sqlite3.Conn, readonly bool, r Resources) error {
	if e := configure(c, readonly); e != nil {
		return e
	}
	if e := c.BusyTimeout(r.Busy); e != nil {
		return e
	}
	q := fmt.Sprintf("PRAGMA cache_size=-%d; PRAGMA temp_store=FILE;", r.CacheKiB)
	if !readonly {
		q += fmt.Sprintf("PRAGMA wal_autocheckpoint=%d;", r.AutoCheckpoint)
	}
	if e := c.Exec(q); e != nil {
		return e
	}
	for _, x := range []struct{ q, want string }{{"cache_size", strconv.Itoa(-r.CacheKiB)}, {"temp_store", "1"}, {"mmap_size", "0"}} {
		got, e := scalar(c, "PRAGMA "+x.q)
		if e != nil || got != x.want {
			return fail("EDB_CONNECTION_CONFIG")
		}
	}
	if !readonly {
		got, e := scalar(c, "PRAGMA wal_autocheckpoint")
		if e != nil || got != strconv.Itoa(r.AutoCheckpoint) {
			return fail("EDB_CONNECTION_CONFIG")
		}
		if r.MaxPages > 0 {
			pages, e := scalar(c, "PRAGMA page_count")
			if e != nil {
				return e
			}
			n, e := strconv.ParseInt(pages, 10, 64)
			if e != nil || n > r.MaxPages {
				return fail("EDB_PAGE_LIMIT")
			}
			got, e = scalar(c, fmt.Sprintf("PRAGMA max_page_count=%d", r.MaxPages))
			if e != nil || got != strconv.FormatInt(r.MaxPages, 10) {
				return fail("EDB_PAGE_LIMIT")
			}
		}
	}
	return nil
}

// WithWriterConnection coordinates explicit maintenance outside active SQL Tx.
// It reuses managed writer admission; no additional pool or worker is allocated.
func (d *DB) WithWriterConnection(ctx context.Context, fn func(*sqlite3.Conn) error) error {
	ctx, cancel := context.WithTimeout(ctx, d.timeout())
	defer cancel()
	c, release, e := d.acquire(ctx, true)
	if e != nil {
		return e
	}
	defer release()
	if !c.GetAutocommit() {
		return fail("EDB_ACTIVE_TRANSACTION")
	}
	return safeError(fn(c))
}
func (d *DB) timeout() time.Duration {
	if d.resources.Timeout != 0 {
		return d.resources.Timeout
	}
	return operationTimeout
}
func (d *DB) roleConfigure(c *sqlite3.Conn, ro bool) error {
	if d.coreResources {
		return configureResources(c, ro, d.resources)
	}
	return configure(c, ro)
}

// StorageStats is a bounded metadata snapshot; it never checkpoints or scans records.
type StorageStats struct {
	MainBytes, WALBytes, SHMBytes, FreeBytes uint64
	PageCount, PageSize, FreePages, MaxPages int64
	Active                                   int
	WriterWait, OldestRead                   time.Duration
}

func (d *DB) StorageStats(ctx context.Context) (StorageStats, error) {
	var out StorageStats
	e := d.Read(ctx, func(c *sqlite3.Conn) error { var err error; out, err = d.StorageStatsOn(c); return err })
	return out, e
}

// StorageStatsOn requires an already admitted connection owned by this DB.
func (d *DB) StorageStatsOn(c *sqlite3.Conn) (StorageStats, error) {
	var out StorageStats
	e := func() error {
		for _, x := range []struct {
			name string
			dst  *int64
		}{{"page_count", &out.PageCount}, {"page_size", &out.PageSize}, {"freelist_count", &out.FreePages}, {"max_page_count", &out.MaxPages}} {
			text, e := scalar(c, "PRAGMA "+x.name)
			if e != nil {
				return e
			}
			n, e := strconv.ParseInt(text, 10, 64)
			if e != nil {
				return e
			}
			*x.dst = n
		}
		var st syscall.Statfs_t
		if e := syscall.Fstatfs(int(d.owner.dir.Fd()), &st); e != nil {
			return e
		}
		out.FreeBytes = st.Bavail * uint64(st.Bsize)
		for _, x := range []struct {
			name string
			dst  *uint64
		}{{"database.edb", &out.MainBytes}, {"database.edb-wal", &out.WALBytes}, {"database.edb-shm", &out.SHMBytes}} {
			var stat syscall.Stat_t
			fd, e := syscall.Openat(int(d.owner.dir.Fd()), x.name, syscall.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
			if e == syscall.ENOENT {
				continue
			}
			if e != nil {
				return e
			}
			e = syscall.Fstat(fd, &stat)
			syscall.Close(fd)
			if e != nil {
				return e
			}
			if stat.Size > 0 {
				*x.dst = uint64(stat.Size)
			}
		}
		d.mu.Lock()
		out.Active = d.active
		out.WriterWait = d.waits
		now := time.Now()
		for _, started := range d.readerStarted {
			age := now.Sub(started)
			if age > out.OldestRead {
				out.OldestRead = age
			}
		}
		d.mu.Unlock()
		return nil
	}()
	return out, e
}
