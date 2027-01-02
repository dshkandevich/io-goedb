package ioedb

import (
	"context"
	"sort"
	"sync"
	"time"
)

// CleanupOptions enables one worker only when Interval>0; zero disables automatic
// work. CleanupExpired remains explicit and bounded independently of logical expiry.
type CleanupOptions struct {
	Interval, Timeout time.Duration
	Limit             int
}
type CleanupResult struct {
	Deleted   int
	OldestLag time.Duration
	At        time.Time
	Duration  time.Duration
}
type cleanupState struct {
	mu           sync.Mutex
	next         int
	last         CleanupResult
	knownDeleted uint64
	cancel       context.CancelFunc
	done         chan struct{}
}

func normalizeCleanup(o CleanupOptions, max int) (CleanupOptions, error) {
	if o.Timeout == 0 {
		o.Timeout = 50 * time.Millisecond
	}
	if o.Limit == 0 {
		o.Limit = 32
		if max < 32 {
			o.Limit = max
		}
	}
	if o.Interval < 0 || o.Interval > time.Hour || o.Interval > 0 && o.Interval < 10*time.Millisecond || o.Timeout < time.Millisecond || o.Timeout > time.Second || o.Limit < 1 || o.Limit > max {
		return o, rejection("EDB_CLEANUP_OPTIONS")
	}
	return o, nil
}
func (d *Database) CleanupExpired(ctx context.Context, limit int) (CleanupResult, error) {
	if e := rejectReentry(ctx, d); e != nil {
		return CleanupResult{}, e
	}
	start := time.Now()
	var result CleanupResult
	if limit < 1 || limit > d.resources.BatchRecords {
		return result, rejection("EDB_CLEANUP_LIMIT")
	}
	bounded, cancel := context.WithTimeout(ctx, d.cleanupOptions.Timeout)
	defer cancel()
	keys := make([]string, 0, len(d.catalog))
	for k, b := range d.catalog {
		if b.Def.Schema.TTL.Mode != "Disabled" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	d.cleanup.mu.Lock()
	offset := d.cleanup.next
	d.cleanup.mu.Unlock()
	if len(keys) == 0 {
		return result, nil
	}
	offset %= len(keys)
	outcome, e := d.WriteTx(bounded, MutationContext{Reason: "Expired", ActorKind: "System"}, func(scoped context.Context, tx *WriteTx) error {
		bytes := 0
		for n := 0; n < len(keys) && result.Deleted < limit; n++ {
			b := d.catalog[keys[(offset+n)%len(keys)]]
			now, e := d.visibilityTime(b)
			if e != nil {
				return e
			}
			s, _, e := tx.state.conn.Prepare("SELECT id,expires_at FROM " + b.Physical + " WHERE expires_at IS NOT NULL AND expires_at<=? ORDER BY expires_at,id LIMIT ?")
			if e != nil {
				return e
			}
			if e = s.BindInt64(1, now.UnixMicro()); e != nil {
				s.Close()
				return e
			}
			if e = s.BindInt(2, limit-result.Deleted); e != nil {
				s.Close()
				return e
			}
			var ids []RecordID
			for s.Step() {
				var id RecordID
				if id.UnmarshalBinary(s.ColumnBlob(0, nil)) != nil {
					s.Close()
					return rejection("EDB_INVALID_RECORD")
				}
				ids = append(ids, id)
				lag := now.Sub(time.UnixMicro(s.ColumnInt64(1)))
				if lag > result.OldestLag {
					result.OldestLag = lag
				}
			}
			e = s.Err()
			s.Close()
			if e != nil {
				return e
			}
			for _, id := range ids {
				r, e := readStored(tx.state.conn, b, id, d.Metadata().GenerationID)
				if e != nil {
					return e
				}
				bytes += len(r.raw)
				if bytes > d.resources.BatchBytes {
					return rejection("EDB_CLEANUP_LIMIT")
				}
				if _, e = d.applyMutation(tx.state.conn, mutationRequest{kind: expireMutation, binding: b, id: id, guard: r.revision}); e != nil {
					return e
				}
				result.Deleted++
				tx.state.changes++
			}
		}
		return nil
	})
	if e != nil || outcome != Committed {
		return CleanupResult{}, e
	}
	result.At = time.Now().UTC()
	result.Duration = time.Since(start)
	d.cleanup.mu.Lock()
	d.cleanup.last = result
	d.cleanup.knownDeleted += uint64(result.Deleted)
	d.cleanup.next = (offset + 1) % len(keys)
	d.cleanup.mu.Unlock()
	return result, nil
}

// CleanupStats returns known committed physical deletions and the last bounded
// selected-backlog lag, not an instantaneous full backlog count or deadline event.
func (d *Database) CleanupStats() (CleanupResult, uint64) {
	d.cleanup.mu.Lock()
	defer d.cleanup.mu.Unlock()
	return d.cleanup.last, d.cleanup.knownDeleted
}
func (d *Database) startCleanup() {
	if d.cleanupOptions.Interval == 0 {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	d.cleanup.cancel = cancel
	d.cleanup.done = make(chan struct{})
	go func() {
		defer close(d.cleanup.done)
		ticker := time.NewTicker(d.cleanupOptions.Interval)
		defer ticker.Stop()
		for {
			_, _ = d.CleanupExpired(ctx, d.cleanupOptions.Limit)
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
		}
	}()
}
func (d *Database) stopCleanup(ctx context.Context) error {
	if d.cleanup.cancel == nil {
		return nil
	}
	d.cleanup.cancel()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-d.cleanup.done:
		return nil
	}
}
