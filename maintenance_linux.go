package ioedb

import (
	"context"
	"errors"
	"sync"
	"time"

	engine "github.com/dshkandevich/io-goedb/internal/sqlite"
	"github.com/ncruces/go-sqlite3"
)

// CheckpointMode selects one native bounded checkpoint; it is never a commit/backup.
type CheckpointMode uint8

const (
	Passive CheckpointMode = iota
	Full
	Restart
	Truncate
)

// CheckpointResult distinguishes logical progress/deferred work from physical size.
// A busy checkpoint can make partial progress; it is not corruption.
type CheckpointResult struct {
	LogFrames, CheckpointedFrames int
	Deferred                      bool
	At                            time.Time
	Duration                      time.Duration
}

// Stats is bounded metadata, with cached checkpoint progress explicitly timestamped.
// Calling Stats never performs a checkpoint or full record scan.
type Stats struct {
	Storage         engine.StorageStats
	LastCheckpoint  CheckpointResult
	ObserverDropped uint64
	Resources       ResourceEstimate
	Pressure        string
}
type maintenanceState struct {
	mu   sync.Mutex
	last CheckpointResult
}

func (d *Database) Checkpoint(ctx context.Context, mode CheckpointMode) (CheckpointResult, error) {
	var out CheckpointResult
	if e := rejectReentry(ctx, d); e != nil {
		return out, e
	}
	if mode > Truncate {
		return out, rejection("EDB_MAINTENANCE_UNSUPPORTED")
	}
	start := time.Now()
	e := d.engine.WithWriterConnection(ctx, func(c *sqlite3.Conn) error {
		log, done, err := c.WALCheckpoint("main", sqlite3.CheckpointMode(mode))
		out.LogFrames = log
		out.CheckpointedFrames = done
		out.Deferred = log > done
		if errors.Is(err, sqlite3.BUSY) || errors.Is(err, sqlite3.LOCKED) {
			out.Deferred = true
			return nil
		}
		return err
	})
	out.At = time.Now().UTC()
	out.Duration = time.Since(start)
	if e == nil {
		d.maintenance.mu.Lock()
		d.maintenance.last = out
		d.maintenance.mu.Unlock()
	}
	return out, e
}
func (d *Database) Stats(ctx context.Context) (Stats, error) {
	if e := rejectReentry(ctx, d); e != nil {
		return Stats{}, e
	}
	s, e := d.engine.StorageStats(ctx)
	if e != nil {
		return Stats{}, e
	}
	d.maintenance.mu.Lock()
	last := d.maintenance.last
	d.maintenance.mu.Unlock()
	return Stats{s, last, d.ObserverDropped(), d.ResourceEstimate(), d.pressure(s)}, nil
}
func (d *Database) pressure(s engine.StorageStats) string {
	if s.FreeBytes <= d.resources.CriticalFreeBytes || s.WALBytes >= d.resources.MaxWALBytes {
		return "Critical"
	}
	if s.FreeBytes <= d.resources.WarningFreeBytes || s.WALBytes >= d.resources.MaxWALBytes*3/4 {
		return "Warning"
	}
	return "Normal"
}

// Health reports operational pressure/admission, not proof of record integrity.
type Health struct {
	ClockReady      bool
	Ready           bool
	Pressure        string
	ObserverDropped uint64
}

func (d *Database) Health(ctx context.Context) (Health, error) {
	s, e := d.Stats(ctx)
	if e != nil {
		return Health{}, e
	}
	if d.storageFull.Load() {
		s.Pressure = "Critical"
	}
	clockReady := d.ClockReady()
	for _, b := range d.catalog {
		if b.Def.Schema.TTL.Strict && !d.clock.explicit {
			clockReady = false
		}
	}
	return Health{ClockReady: clockReady, Ready: d.engine.Ready() && d.keysReady() && !d.storageFull.Load() && clockReady && s.Pressure != "Critical", Pressure: s.Pressure, ObserverDropped: s.ObserverDropped}, nil
}

func (d *Database) growthPreflight(c *sqlite3.Conn, bytes int) error {
	if d.storageFull.Load() {
		return rejection("EDB_STORAGE_FULL")
	}
	stats, e := d.engine.StorageStatsOn(c)
	if e != nil {
		return e
	}
	estimate := uint64(bytes)*4 + 16384
	if d.pressure(stats) == "Critical" || stats.FreeBytes <= d.resources.ReserveBytes || stats.FreeBytes-d.resources.ReserveBytes < estimate || stats.WALBytes+estimate > d.resources.MaxWALBytes {
		return rejection("EDB_DISK_PRESSURE")
	}
	return nil
}

// RecheckStorage clears a retained StorageFull admission fault only after explicit
// safe metrics check. It never deletes data, changes page limit or replays writes.
func (d *Database) RecheckStorage(ctx context.Context) error {
	if e := rejectReentry(ctx, d); e != nil {
		return e
	}
	return d.engine.WithWriterConnection(ctx, func(c *sqlite3.Conn) error {
		s, e := d.engine.StorageStatsOn(c)
		if e != nil {
			return e
		}
		if d.pressure(s) == "Critical" || d.resources.Connections.MaxPages > 0 && s.PageCount >= d.resources.Connections.MaxPages && s.FreePages == 0 {
			return rejection("EDB_DISK_PRESSURE")
		}
		d.storageFull.Store(false)
		return nil
	})
}
