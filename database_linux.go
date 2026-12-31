package ioedb

import (
	"context"
	engine "github.com/dshkandevich/io-goedb/internal/sqlite"
)

// Options configures an owned database. ReadWrite is the only supported mode.
// Zero Readers selects two; an explicit value must be between one and eight.
type Options struct {
	Name, Description string
	Readers           int
	Mode              string
}

// Database owns a private directory and bounded connections until Close drains.
// It must not be copied. Lifecycle errors never authorize automatic write replay.
type Database struct{ engine *engine.DB }

// Metadata is a detached, non-secret format and identity snapshot.
type Metadata = engine.Metadata

func (o Options) engineOptions() engine.Options {
	return engine.Options{Name: o.Name, Description: o.Description, Readers: o.Readers, Mode: o.Mode}
}

// Create explicitly creates a new database; it never adopts or overwrites a path.
func Create(ctx context.Context, path string, o Options) (*Database, error) {
	d, e := engine.Create(ctx, path, o.engineOptions())
	if e != nil {
		return nil, e
	}
	return &Database{engine: d}, nil
}

// Open opens an existing compatible database under exclusive cooperating ownership.
// It does not create, migrate, repair or reset a database.
func Open(ctx context.Context, path string, o Options) (*Database, error) {
	d, e := engine.Open(ctx, path, o.engineOptions())
	if e != nil {
		return nil, e
	}
	return &Database{engine: d}, nil
}

// Inspect performs offline owned read-only metadata preflight, not full verification.
// An active owner prevents inspection. SQLite may maintain runtime sidecars.
func Inspect(ctx context.Context, path string) (Metadata, error) { return engine.Inspect(ctx, path) }

// Metadata returns a detached identity and format snapshot, including after Close.
func (d *Database) Metadata() Metadata { return d.engine.Metadata() }

// Close withdraws admission and drains operations before releasing ownership.
// A timeout or BUSY preserves ownership; callers may retry Close.
func (d *Database) Close(ctx context.Context) error { return d.engine.Close(ctx) }
