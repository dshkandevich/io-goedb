package sqlite

import (
	"context"
	"fmt"
	"strconv"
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
