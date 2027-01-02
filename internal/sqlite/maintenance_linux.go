package sqlite

import (
	"context"
	"time"
)

type exclusiveContext struct{}

// Exclusive withdraws normal admission and drains all acquired/queued operations.
// The owned maintenance lease itself keeps Close from releasing kernel ownership.
func (d *DB) Exclusive(ctx context.Context, fn func(context.Context) error) error {
	if fn == nil || ctx.Value(exclusiveContext{}) == d {
		return fail("EDB_MAINTENANCE_SCOPE")
	}
	ctx, cancel := context.WithTimeout(ctx, d.timeout())
	defer cancel()
	d.mu.Lock()
	if d.draining || d.closed || d.unavailable || d.maintenance {
		d.mu.Unlock()
		return fail("EDB_MAINTENANCE_BUSY")
	}
	d.maintenance = true
	d.active++
	d.mu.Unlock()
	defer func() {
		d.mu.Lock()
		d.maintenance = false
		d.active--
		if d.draining && d.active == 0 {
			close(d.drained)
		}
		d.mu.Unlock()
	}()
	ticker := time.NewTicker(time.Millisecond)
	defer ticker.Stop()
	for {
		d.mu.Lock()
		ready := d.active == 1
		unavailable := d.draining || d.closed || d.unavailable
		d.mu.Unlock()
		if unavailable {
			return fail("EDB_CLOSED_OR_UNAVAILABLE")
		}
		if ready {
			break
		}
		select {
		case <-ctx.Done():
			return safeError(ctx.Err())
		case <-ticker.C:
		}
	}
	return safeError(fn(context.WithValue(ctx, exclusiveContext{}, d)))
}

// Withdraw keeps a committed incompatible transition unavailable until explicit Close/Open.
func (d *DB) Withdraw() { d.markUnavailable() }
