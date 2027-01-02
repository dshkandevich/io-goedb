package ioedb

import (
	"context"
	engine "github.com/dshkandevich/io-goedb/internal/sqlite"
	"github.com/ncruces/go-sqlite3"
	"sync/atomic"
	"time"
)

// Options configures an owned database. ReadWrite is the only supported mode.
// Zero Readers selects two; an explicit value must be between one and eight.
type Options struct {
	KeyProvider       KeyProvider
	Cleanup           CleanupOptions
	Clock             Clock
	MaxClockSkew      time.Duration
	Resources         ResourceOptions
	Observer          chan<- CommitMetadata
	Registry          Registry
	Name, Description string
	Readers           int
	Mode              string
	Manifest          Manifest
	Comparison        ComparisonMode
}

// Database owns a private directory and bounded connections until Close drains.
// It must not be copied. Lifecycle errors never authorize automatic write replay.
type Database struct {
	migrationNativeFault func(*sqlite3.Conn, string) error // private native DDL failure seam for bounded tests
	migrationFault       func(string) error                // bounded test-only phase seam; no application callback
	backupFault          func(string) error                // bounded test-only phase fault seam; never a public callback
	keys                 keyPolicyState
	cleanup              cleanupState
	cleanupOptions       CleanupOptions
	clock                clockState
	storageFull          atomic.Bool
	maintenance          maintenanceState
	resources            ResourceOptions
	readers              int
	observer             chan<- CommitMetadata
	observerDropped      atomic.Uint64
	engine               *engine.DB
	catalog              map[string]catalogCollection
	differences          []Difference
	registry             Registry
}

// Metadata is a detached, non-secret format and identity snapshot.
type Metadata = engine.Metadata

func (o Options) engineOptions() engine.Options {
	return engine.Options{Resources: o.Resources.Connections, Name: o.Name, Description: o.Description, Readers: o.Readers, Mode: o.Mode, Format: 4, Bootstrap: func(c *sqlite3.Conn) error { return initializeCatalog(c, o.Manifest) }, Validate: func(c *sqlite3.Conn) error {
		actual, e := loadCatalog(c)
		if e != nil {
			return e
		}
		for _, x := range actual {
			if _, e = bindDescriptor(x.Def.Schema, o.Registry, nil); e != nil {
				return e
			}
		}
		return nil
	}}
}

// Create explicitly creates a new database; it never adopts or overwrites a path.
func Create(ctx context.Context, path string, o Options) (*Database, error) {
	return startDatabase(ctx, path, o, true)
}

// Open opens a compatible Core format without creation, migration or repair.
func Open(ctx context.Context, path string, o Options) (*Database, error) {
	return startDatabase(ctx, path, o, false)
}
func startDatabase(ctx context.Context, path string, o Options, create bool) (*Database, error) {
	o, e := normalizeOptions(o)
	if e != nil {
		return nil, e
	}
	if o.MaxClockSkew == 0 {
		o.MaxClockSkew = time.Second
	}
	if o.MaxClockSkew < time.Microsecond || o.MaxClockSkew > time.Minute {
		return nil, rejection("EDB_CLOCK_OPTIONS")
	}
	o.Cleanup, e = normalizeCleanup(o.Cleanup, o.Resources.BatchRecords)
	if e != nil {
		return nil, e
	}
	m, e := Compose(o.Manifest)
	if e != nil {
		return nil, e
	}
	for i := range m.collections {
		bound, err := bindDescriptor(m.collections[i].Schema, o.Registry, m.collections[i].model)
		if err != nil {
			return nil, err
		}
		m.collections[i].Schema = bound
	}
	o.Manifest = m
	if o.Comparison != Strict && o.Comparison != Required {
		return nil, rejection("INVALID_ARGUMENT")
	}
	var eng *engine.DB
	if create {
		eng, e = engine.Create(ctx, path, o.engineOptions())
	} else {
		eng, e = engine.Open(ctx, path, o.engineOptions())
	}
	if e != nil {
		return nil, e
	}
	d := &Database{engine: eng, registry: o.Registry, observer: o.Observer, resources: o.Resources, readers: o.Readers}
	source := o.Clock
	if source == nil {
		source = systemClock{time.Now()}
	}
	d.cleanupOptions = o.Cleanup
	d.clock = clockState{source: source, explicit: o.Clock != nil, maxSkew: o.MaxClockSkew}
	if e = bindCatalog(ctx, d, m, o.Comparison); e != nil {
		cleanup, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		if ce := eng.Close(cleanup); ce != nil {
			return nil, ce
		}
		return nil, e
	}
	if e = d.initKeys(ctx, o.KeyProvider); e != nil {
		cleanup, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		if ce := eng.Close(cleanup); ce != nil {
			return nil, ce
		}
		return nil, e
	}
	d.startCleanup()
	return d, nil
}

// Inspect performs offline owned read-only metadata preflight, not full verification.
// An active owner prevents inspection. SQLite may maintain runtime sidecars.
func Inspect(ctx context.Context, path string) (Metadata, error) { return engine.Inspect(ctx, path) }

// Metadata returns a detached identity and format snapshot, including after Close.
func (d *Database) Metadata() Metadata { return d.engine.Metadata() }

// Close withdraws admission and drains operations before releasing ownership.
// A timeout or BUSY preserves ownership; callers may retry Close.
func (d *Database) Close(ctx context.Context) error {
	if e := rejectReentry(ctx, d); e != nil {
		return e
	}
	if len(d.keys.required) > 0 {
		d.keys.blocked.Store(true)
		bounded, cancel := context.WithTimeout(ctx, d.transactionTimeout())
		defer cancel()
		for !d.keys.mu.TryLock() {
			select {
			case <-bounded.Done():
				return bounded.Err()
			case <-time.After(time.Millisecond):
			}
		}
		defer d.keys.mu.Unlock()
	}
	if e := d.stopCleanup(ctx); e != nil {
		return e
	}
	if e := d.engine.Close(ctx); e != nil {
		return e
	}
	for i := range d.keys.snapshot.Keys {
		for j := range d.keys.snapshot.Keys[i].Bytes {
			d.keys.snapshot.Keys[i].Bytes[j] = 0
		}
	}
	d.keys.snapshot = KeySnapshot{}
	d.keys.seen = nil
	return nil
}
