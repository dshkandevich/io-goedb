package sqlite

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"syscall"
	"time"

	ioedb "github.com/dshkandevich/io-goedb/internal/identity"
	"github.com/ncruces/go-sqlite3"
)

const operationTimeout = 5 * time.Second

type Options struct {
	StagingOperation string // internal logical-import pending fence, never public options

	Resources         Resources
	Mode              string // Only empty/ReadWrite is supported by ordinary Foundation Open.
	Name, Description string
	Readers           int
	Format            int
	Bootstrap         func(*sqlite3.Conn) error
	Validate          func(*sqlite3.Conn) error
}
type Outcome uint8

const (
	NotApplied Outcome = iota
	Committed
	Unknown
)

type DB struct {
	recoveryFence                 *ownership
	borrowedOwnership             bool
	maintenance, readOnly         bool
	resources                     Resources
	coreResources                 bool
	pending                       chan struct{}
	waits                         time.Duration
	readerStarted                 map[*sqlite3.Conn]time.Time
	mu                            sync.Mutex
	owner                         *ownership
	writer                        chan *sqlite3.Conn
	readers                       chan *sqlite3.Conn
	conns                         []*sqlite3.Conn
	meta                          Metadata
	stopping                      chan struct{}
	drained                       chan struct{}
	closing                       chan struct{}
	active                        int
	draining, closed, unavailable bool
}

func Create(ctx context.Context, path string, o Options) (*DB, error) {
	return start(ctx, path, o, true)
}
func Open(ctx context.Context, path string, o Options) (*DB, error) {
	return start(ctx, path, o, false)
}

func start(ctx context.Context, path string, o Options, create bool) (_ *DB, retErr error) {
	if e := ctx.Err(); e != nil {
		return nil, safeError(e)
	}
	if o.Mode != "" && o.Mode != "ReadWrite" {
		return nil, fail("EDB_UNSUPPORTED_MODE")
	}
	if o.Readers == 0 {
		o.Readers = 2
	}
	if o.Readers < 1 || o.Readers > 8 || !validDescription(o.Description) || (create && !validName(o.Name)) {
		return nil, fail("EDB_INVALID_OPTIONS")
	}
	if o.Format == 0 {
		o.Format = 1
	}
	if o.Format < 1 || o.Format > 4 {
		return nil, fail("EDB_UNSUPPORTED_FORMAT")
	}
	if o.Format >= 2 && (o.Validate == nil || (create && o.Bootstrap == nil)) {
		return nil, fail("EDB_INVALID_OPTIONS")
	}
	resources, e := NormalizeResources(o.Resources)
	if e != nil {
		return nil, e
	}
	owner, e := own(path, create)
	if e != nil {
		return nil, e
	}
	d := &DB{owner: owner, writer: make(chan *sqlite3.Conn, 1), readers: make(chan *sqlite3.Conn, o.Readers), stopping: make(chan struct{}), drained: make(chan struct{}), closing: make(chan struct{}, 1)}
	// Registry roots ownership and native resources, including failed cleanup.
	// Do not let an os.File finalizer release a lock while SQLite may remain open.
	d.resources = resources
	d.coreResources = o.Format >= 2
	d.pending = make(chan struct{}, resources.Pending)
	d.readerStarted = map[*sqlite3.Conn]time.Time{}
	owner.retained = d
	// No connection may outlive ownership, including a failed startup.
	defer func() {
		if retErr != nil {
			for _, c := range d.conns {
				if e := c.Close(); e != nil {
					retErr = fail("EDB_STARTUP_CLEANUP_UNCERTAIN")
					return
				}
			}
			if e := owner.protectSidecars(); e != nil {
				retErr = e
			}
			if d.recoveryFence != nil {
				d.recoveryFence.release()
			}
			owner.release()
		}
	}()
	if !create {
		marker, err := privateFile(owner.dir, "artifact.marker", syscall.O_RDONLY)
		if err == nil {
			marker.Close()
			return nil, fail("EDB_ARTIFACT_NOT_DATABASE")
		}
		if !errors.Is(err, syscall.ENOENT) {
			return nil, err
		}
	}
	if !create {
		d.recoveryFence, e = recoveryOpenFence(ctx, path, owner)
		if e != nil {
			return nil, e
		}
	}
	if create && o.StagingOperation != "" {
		if !validRecoveryUUID(o.StagingOperation) {
			return nil, fail("EDB_INVALID_IDENTITY")
		}
		a := &ArtifactDirectory{owner: owner}
		f, err := a.CreateFile("import.pending")
		if err != nil {
			return nil, err
		}
		_, err = f.WriteString(o.StagingOperation)
		if err == nil {
			err = f.Sync()
		}
		ce := f.Close()
		if err == nil {
			err = ce
		}
		if err != nil {
			return nil, safeError(err)
		}
		if err = owner.dir.Sync(); err != nil {
			return nil, safeError(err)
		}
	}
	flags := syscall.O_RDWR
	if create {
		flags |= syscall.O_CREAT | syscall.O_EXCL
	}
	file, e := privateFile(owner.dir, "database.edb", flags)
	if e != nil {
		return nil, e
	}
	if e = file.Close(); e != nil {
		return nil, safeError(e)
	}
	// An anchored parent descriptor avoids resolving a replaced root pathname.
	filename := fmt.Sprintf("/proc/self/fd/%d/database.edb", owner.dir.Fd())
	ctx, cancel := context.WithTimeout(ctx, d.timeout())
	defer cancel()
	if !create {
		c, e := sqlite3.OpenFlags(filename, sqlite3.OPEN_READONLY)
		if e != nil {
			return nil, safeError(e)
		}
		d.conns = append(d.conns, c)
		c.SetInterrupt(ctx)
		m, err := readMetadata(c)
		if err != nil {
			return nil, safeError(err)
		}
		if e = validateRecoveryMetadata(owner, m, path); e != nil {
			return nil, e
		}
		if m.FormatVersion != o.Format {
			return nil, fail("EDB_UNSUPPORTED_FORMAT")
		}
		if o.Validate != nil {
			if err = o.Validate(c); err != nil {
				return nil, safeError(err)
			}
		}
		d.meta = m
		if e = c.Close(); e != nil {
			return nil, safeError(e)
		}
		d.conns = nil
	}
	c, e := sqlite3.OpenFlags(filename, sqlite3.OPEN_READWRITE)
	if e != nil {
		return nil, safeError(e)
	}
	d.conns = append(d.conns, c)
	c.SetInterrupt(ctx)
	if create {
		if _, e = scalar(c, "PRAGMA journal_mode=WAL"); e != nil {
			return nil, safeError(e)
		}
	}
	if e = d.roleConfigure(c, false); e != nil {
		return nil, safeError(e)
	}
	if create {
		id, e := ioedb.NewDatabaseID()
		if e != nil {
			return nil, safeError(e)
		}
		generation, e := ioedb.NewStorageGenerationID()
		if e != nil {
			return nil, safeError(e)
		}
		if e = c.Exec("BEGIN IMMEDIATE"); e != nil {
			return nil, safeError(e)
		}
		if e = c.Exec(fmt.Sprintf("PRAGMA application_id=%d; PRAGMA user_version=%d;", ApplicationID, o.Format) + catalogSQL); e != nil {
			return nil, safeError(e)
		}
		s, _, e := c.Prepare("INSERT INTO _ioedb_database VALUES(1,?,?,?,?,?,?,?,?,?)")
		if e != nil {
			return nil, safeError(e)
		}
		bindErr := errors.Join(s.BindBlob(1, id[:]), s.BindBlob(2, generation[:]), s.BindText(3, o.Name), s.BindInt(4, o.Format), s.BindInt64(5, time.Now().UTC().UnixMicro()), s.BindText(6, map[int]string{1: "fdn-001", 2: "core-001", 3: "core-002", 4: "core-004"}[o.Format]), s.BindInt64(7, 1), s.BindText(8, map[int]string{1: capability, 2: `["core.v1"]`, 3: `["core.v1","indexes.v1"]`, 4: `["core.v1","indexes.v1","ttl.v1"]`}[o.Format]), s.BindText(9, o.Description))
		if bindErr == nil {
			bindErr = s.Exec()
		}
		closeErr := s.Close()
		if e = errors.Join(bindErr, closeErr); e != nil {
			return nil, safeError(e)
		}
		if o.Bootstrap != nil {
			if e = c.Exec("PRAGMA defer_foreign_keys=ON"); e != nil {
				return nil, safeError(e)
			}
			if e = o.Bootstrap(c); e != nil {
				return nil, safeError(e)
			}
			if e = o.Validate(c); e != nil {
				return nil, safeError(e)
			}
		}
		if e = ctx.Err(); e != nil {
			return nil, safeError(e)
		}
		if e = c.Exec("COMMIT"); e != nil {
			return nil, fail("EDB_COMMIT_OUTCOME_UNKNOWN")
		}
		// Persist directory entries before returning a successfully created owner.
		if e = owner.dir.Sync(); e != nil {
			return nil, safeError(e)
		}
		parent, e := os.Open(path + "/..")
		if e != nil {
			return nil, safeError(e)
		}
		e = parent.Sync()
		ce := parent.Close()
		if e = errors.Join(e, ce); e != nil {
			return nil, safeError(e)
		}
	}
	d.meta, e = readMetadata(c)
	if e != nil {
		return nil, e
	}
	c.SetInterrupt(context.Background())
	d.writer <- c
	for range o.Readers {
		r, err := sqlite3.OpenFlags(filename, sqlite3.OPEN_READONLY)
		if err != nil {
			return nil, safeError(err)
		}
		d.conns = append(d.conns, r)
		r.SetInterrupt(ctx)
		if e = d.roleConfigure(r, true); e != nil {
			return nil, safeError(e)
		}
		r.SetInterrupt(context.Background())
		d.readers <- r
	}
	if e = owner.protectSidecars(); e != nil {
		return nil, e
	}
	return d, nil
}

func configure(c *sqlite3.Conn, readonly bool) error {
	if e := c.BusyTimeout(100 * time.Millisecond); e != nil {
		return e
	}
	for _, x := range []struct {
		k sqlite3.DBConfig
		v bool
	}{{sqlite3.DBCONFIG_DEFENSIVE, true}, {sqlite3.DBCONFIG_TRUSTED_SCHEMA, false}} {
		got, e := c.Config(x.k, x.v)
		if e != nil || got != x.v {
			return fail("EDB_CONNECTION_CONFIG")
		}
	}
	if e := c.Exec("PRAGMA synchronous=FULL; PRAGMA foreign_keys=ON; PRAGMA read_uncommitted=OFF; PRAGMA mmap_size=0; PRAGMA cache_size=-1024; PRAGMA temp_store=MEMORY;"); e != nil {
		return e
	}
	q := "OFF"
	if readonly {
		q = "ON"
	}
	if e := c.Exec("PRAGMA query_only=" + q); e != nil {
		return e
	}
	if !readonly {
		if e := c.Exec("PRAGMA wal_autocheckpoint=1000"); e != nil {
			return e
		}
	}
	for _, x := range []struct{ q, want string }{{"journal_mode", "wal"}, {"synchronous", "2"}, {"foreign_keys", "1"}, {"read_uncommitted", "0"}, {"query_only", map[bool]string{true: "1", false: "0"}[readonly]}} {
		got, e := scalar(c, "PRAGMA "+x.q)
		if e != nil || got != x.want {
			return fail("EDB_CONNECTION_CONFIG")
		}
	}
	return nil
}

func (d *DB) Metadata() Metadata { return d.meta }

func (d *DB) acquire(ctx context.Context, write bool) (*sqlite3.Conn, func(), error) {
	if e := ctx.Err(); e != nil {
		return nil, nil, safeError(e)
	}
	d.mu.Lock()
	if write && d.readOnly {
		d.mu.Unlock()
		return nil, nil, fail("EDB_READ_ONLY")
	}
	if d.maintenance && ctx.Value(exclusiveContext{}) != d {
		d.mu.Unlock()
		return nil, nil, fail("EDB_MAINTENANCE_BUSY")
	}
	if d.draining || d.closed || d.unavailable {
		d.mu.Unlock()
		return nil, nil, fail("EDB_CLOSED_OR_UNAVAILABLE")
	}
	select {
	case d.pending <- struct{}{}:
	default:
		d.mu.Unlock()
		return nil, nil, fail("EDB_ADMISSION_FULL")
	}
	d.active++
	d.mu.Unlock()
	waitStart := time.Now()
	done := func() {
		d.mu.Lock()
		<-d.pending
		d.active--
		if d.draining && d.active == 0 {
			close(d.drained)
		}
		d.mu.Unlock()
	}
	pool := d.readers
	if write {
		pool = d.writer
	}
	var c *sqlite3.Conn
	select {
	case <-ctx.Done():
		done()
		return nil, nil, safeError(ctx.Err())
	case <-d.stopping:
		done()
		return nil, nil, fail("EDB_DRAINING")
	case c = <-pool:
	}
	d.mu.Lock()
	if write {
		d.waits += time.Since(waitStart)
	} else {
		d.readerStarted[c] = time.Now()
	}
	d.mu.Unlock()
	release := func() {
		c.SetInterrupt(context.Background())
		d.mu.Lock()
		delete(d.readerStarted, c)
		d.mu.Unlock()
		pool <- c
		done()
	}
	d.mu.Lock()
	reject := d.draining || d.unavailable
	d.mu.Unlock()
	if reject {
		release()
		return nil, nil, fail("EDB_DRAINING")
	}
	c.SetInterrupt(ctx)
	if e := ctx.Err(); e != nil {
		release()
		return nil, nil, safeError(e)
	}
	if e := d.roleConfigure(c, !write); e != nil {
		release()
		return nil, nil, safeError(e)
	}
	return c, release, nil
}

func (d *DB) markUnavailable() { d.mu.Lock(); d.unavailable = true; d.mu.Unlock() }

// Read and Write are internal connection seams. Callbacks must not escape handles,
// reenter the DB, retain statements, ignore errors, or perform external effects.
func (d *DB) Read(ctx context.Context, fn func(*sqlite3.Conn) error) error {
	ctx, cancel := context.WithTimeout(ctx, d.timeout())
	defer cancel()
	c, release, e := d.acquire(ctx, false)
	if e != nil {
		return e
	}
	defer release()
	if e = c.Exec("BEGIN DEFERRED"); e != nil {
		return safeError(e)
	}
	defer func() {
		if !c.GetAutocommit() && rollback(c) != nil {
			d.markUnavailable()
		}
	}()
	if e = fn(c); e != nil {
		if ctx.Err() != nil {
			return safeError(ctx.Err())
		}
		return safeError(e)
	}
	if e = ctx.Err(); e != nil {
		return safeError(e)
	}
	return safeError(c.Exec("COMMIT"))
}

func rollback(c *sqlite3.Conn) error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	old := c.SetInterrupt(ctx)
	defer c.SetInterrupt(old)
	return c.Exec("ROLLBACK")
}

func (d *DB) Write(ctx context.Context, fn func(*sqlite3.Conn) error) (Outcome, error) {
	ctx, cancel := context.WithTimeout(ctx, d.timeout())
	defer cancel()
	c, release, e := d.acquire(ctx, true)
	if e != nil {
		return NotApplied, e
	}
	defer release()
	if e = c.Exec("BEGIN IMMEDIATE"); e != nil {
		return NotApplied, safeError(e)
	}
	defer func() {
		if !c.GetAutocommit() && rollback(c) != nil {
			d.markUnavailable()
		}
	}()
	if e = fn(c); e == nil {
		e = ctx.Err()
	}
	if e != nil {
		if ctx.Err() != nil {
			e = ctx.Err()
		}
		if !c.GetAutocommit() {
			if r := rollback(c); r != nil {
				d.markUnavailable()
				return Unknown, fail("EDB_ROLLBACK_UNCONFIRMED")
			}
		}
		return NotApplied, safeError(e)
	}
	if e = c.Exec("COMMIT"); e != nil {
		d.markUnavailable()
		return Unknown, fail("EDB_COMMIT_OUTCOME_UNKNOWN")
	}
	return Committed, nil
}

// Close can be retried after a drain timeout or a BUSY connection close.
// Ownership stays held until every connection has actually closed.
func (d *DB) Close(ctx context.Context) error {
	d.mu.Lock()
	if d.closed {
		d.mu.Unlock()
		return nil
	}
	if !d.draining {
		d.draining = true
		close(d.stopping)
		if d.active == 0 {
			close(d.drained)
		}
	}
	d.mu.Unlock()
	select {
	case <-ctx.Done():
		return safeError(ctx.Err())
	case <-d.drained:
	}
	select {
	case <-ctx.Done():
		return safeError(ctx.Err())
	case d.closing <- struct{}{}:
	}
	defer func() { <-d.closing }()
	d.mu.Lock()
	closed := d.closed
	d.mu.Unlock()
	if closed {
		return nil
	}
	for i, c := range d.conns {
		if c != nil {
			if e := c.Close(); e != nil {
				return safeError(e)
			}
			d.conns[i] = nil
		}
	}
	if e := d.owner.protectSidecars(); e != nil {
		return e
	}
	var e error
	if d.recoveryFence != nil {
		e = d.recoveryFence.release()
		d.recoveryFence = nil
	}
	if d.borrowedOwnership {
		d.owner.retained = nil
	} else if ce := d.owner.release(); e == nil {
		e = ce
	}
	d.mu.Lock()
	d.closed = true
	d.mu.Unlock()
	return e
}

// Ready reports admission state for internal public-handle binding.
func (d *DB) Ready() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return !d.draining && !d.closed && !d.unavailable && !d.maintenance
}
