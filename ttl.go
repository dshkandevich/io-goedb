package ioedb

import (
	"context"
	"sync"
	"time"

	"github.com/ncruces/go-sqlite3"
)

// TTLPolicy is a versioned immutable collection contract. Zero selects Optional.
// Time constraints are explicit opt-ins; changing an existing policy requires migration.
type TTLPolicy struct {
	Mode                                    string
	Version                                 uint32
	DefaultTTL, MinTTL, MaxTTL, MaxLifetime time.Duration
	Strict                                  bool
}

func normalizeTTL(p TTLPolicy) (TTLPolicy, error) {
	if p.Mode == "" {
		p.Mode = "Optional"
	}
	if p.Version == 0 {
		p.Version = 1
	}
	if p.Version != 1 || p.Mode != "Optional" && p.Mode != "Required" && p.Mode != "Disabled" {
		return p, rejection("EDB_TTL_POLICY")
	}
	for _, d := range []time.Duration{p.DefaultTTL, p.MinTTL, p.MaxTTL, p.MaxLifetime} {
		if d < 0 || d%time.Microsecond != 0 {
			return p, rejection("EDB_TTL_POLICY")
		}
	}
	if p.MaxTTL > 0 && p.MinTTL > p.MaxTTL || p.DefaultTTL > 0 && (p.DefaultTTL < p.MinTTL || p.MaxTTL > 0 && p.DefaultTTL > p.MaxTTL) || p.Mode == "Disabled" && (p.DefaultTTL != 0 || p.MinTTL != 0 || p.MaxTTL != 0 || p.MaxLifetime != 0) {
		return p, rejection("EDB_TTL_POLICY")
	}
	return p, nil
}
func (s Schema[T]) WithTTL(p TTLPolicy) (Schema[T], error) {
	var e error
	p, e = normalizeTTL(p)
	if e != nil {
		return Schema[T]{}, e
	}
	s.desc.TTL = p
	return s, nil
}

// TimeObservation separates wall time from monotonic elapsed and application trust.
// Elapsed must be nondecreasing within this open handle. Trust is application-owned.
type TimeObservation struct {
	Wall    time.Time
	Elapsed time.Duration
	Trusted bool
}
type Clock interface{ Observe() TimeObservation }
type systemClock struct{ start time.Time }

func (c systemClock) Observe() TimeObservation {
	return TimeObservation{time.Now(), time.Since(c.start), true}
}

type clockState struct {
	lastElapsed time.Duration
	mu          sync.Mutex
	source      Clock
	explicit    bool
	maxSkew     time.Duration
	started     bool
	anchor      time.Time
	elapsed     time.Duration
	last        time.Time
	uncertain   bool
}

func (d *Database) effectiveTime(strict bool) (time.Time, error) {
	s := &d.clock
	s.mu.Lock()
	defer s.mu.Unlock()
	o := observeClock(s.source)
	wall := o.Wall.UTC().Truncate(time.Microsecond)
	if strict && !s.explicit || !o.Trusted || o.Elapsed < 0 || wall.Year() < 1 || wall.Year() > 9999 {
		s.uncertain = true
		return time.Time{}, rejection("EDB_CLOCK_UNCERTAIN")
	}
	if !s.started {
		s.started = true
		s.anchor = wall
		s.elapsed = o.Elapsed
		s.last = wall
	}
	expected := s.anchor.Add(o.Elapsed - s.elapsed)
	delta := wall.Sub(expected)
	if o.Elapsed < s.lastElapsed || delta > s.maxSkew || delta < -s.maxSkew {
		s.uncertain = true
	}
	if s.uncertain {
		return time.Time{}, rejection("EDB_CLOCK_UNCERTAIN")
	}
	if wall.Before(s.last) {
		wall = s.last
	}
	s.last = wall
	s.lastElapsed = o.Elapsed
	return wall, nil
}

// ReauthorizeClock is explicit application acknowledgement after restored trusted
// readiness. It never rewrites deadlines. No persistent floor/universal rollback proof.
func (d *Database) ReauthorizeClock() error {
	s := &d.clock
	s.mu.Lock()
	defer s.mu.Unlock()
	o := observeClock(s.source)
	if !o.Trusted || o.Wall.Year() < 1 || o.Wall.Year() > 9999 || o.Elapsed < 0 {
		return rejection("EDB_CLOCK_UNCERTAIN")
	}
	wall := o.Wall.UTC().Truncate(time.Microsecond)
	if s.started && wall.Before(s.last) {
		return rejection("EDB_CLOCK_UNCERTAIN")
	}
	s.started = true
	s.anchor = wall
	s.elapsed = o.Elapsed
	s.lastElapsed = o.Elapsed
	s.last = wall
	s.uncertain = false
	return nil
}
func (d *Database) ClockReady() bool { _, e := d.effectiveTime(false); return e == nil }

// ExpiryOptions is a mutually exclusive explicit insertion policy; zero uses default.
// Duration precision is microseconds. Deadlines are stored as absolute UTC microseconds.
type ExpiryOptions struct {
	TTL       time.Duration
	ExpiresAt *time.Time
	NoExpiry  bool
}

func freezeExpiry(o ExpiryOptions) ExpiryOptions {
	if o.ExpiresAt != nil {
		v := *o.ExpiresAt
		o.ExpiresAt = &v
	}
	return o
}
func expiryAt(p TTLPolicy, o ExpiryOptions, now, created time.Time) (*int64, error) {
	count := 0
	if o.TTL != 0 {
		count++
	}
	if o.ExpiresAt != nil {
		count++
	}
	if o.NoExpiry {
		count++
	}
	if count > 1 {
		return nil, rejection("EDB_EXPIRY_OPTIONS")
	}
	ttl := o.TTL
	if count == 0 {
		ttl = p.DefaultTTL
	}
	var deadline time.Time
	if ttl != 0 {
		if ttl <= 0 || ttl%time.Microsecond != 0 {
			return nil, rejection("EDB_EXPIRY_OPTIONS")
		}
		deadline = now.Add(ttl)
	} else if o.ExpiresAt != nil {
		deadline = o.ExpiresAt.UTC()
		if deadline.Nanosecond()%1000 != 0 {
			return nil, rejection("EDB_EXPIRY_OPTIONS")
		}
	}
	if p.Mode == "Disabled" && !deadline.IsZero() {
		return nil, rejection("EDB_TTL_DISABLED")
	}
	if deadline.IsZero() {
		if p.Mode == "Required" {
			return nil, rejection("EDB_EXPIRY_REQUIRED")
		}
		return nil, nil
	}
	remaining := deadline.Sub(now)
	if !deadline.After(now) || deadline.Year() < 1 || deadline.Year() > 9999 || remaining < p.MinTTL || p.MaxTTL > 0 && remaining > p.MaxTTL || p.MaxLifetime > 0 && deadline.After(created.Add(p.MaxLifetime)) {
		return nil, rejection("EDB_EXPIRY_RANGE")
	}
	v := deadline.UnixMicro()
	return &v, nil
}
func ttlIndexName(table string) string { return "t_" + table[2:] }
func ttlIndexDDL(table string) string {
	return "CREATE INDEX " + ttlIndexName(table) + " ON " + table + " (expires_at,id) WHERE expires_at IS NOT NULL"
}
func visibleAt(r storedRecord, now time.Time) bool {
	return r.expiry == nil || *r.expiry > now.UnixMicro()
}
func (d *Database) visibilityTime(b catalogCollection) (time.Time, error) {
	return d.effectiveTime(b.Def.Schema.TTL.Strict)
}
func (d *Database) visibleStored(conn *sqlite3.Conn, b catalogCollection, id RecordID, now time.Time) (storedRecord, error) {
	r, e := readStored(conn, b, id, d.Metadata().GenerationID)
	if e != nil {
		return r, e
	}
	if !visibleAt(r, now) {
		return storedRecord{}, rejection("NOT_FOUND")
	}
	return r, nil
}

func (d *Database) readTime(ctx context.Context, b catalogCollection) (time.Time, error) {
	if s, ok := ctx.Value(txContextKey{}).(*txState); ok && s.db == d && !s.write {
		if b.Def.Schema.TTL.Strict {
			return time.Time{}, rejection("EDB_STRICT_SNAPSHOT")
		}
		if _, e := d.visibilityTime(b); e != nil {
			return time.Time{}, e
		}
		if s.readTime.IsZero() {
			var e error
			s.readTime, e = d.visibilityTime(b)
			if e != nil {
				return time.Time{}, e
			}
		}
		return s.readTime, nil
	}
	return d.visibilityTime(b)
}

func (c *Collection[T]) changeExpiry(ctx context.Context, id RecordID, guard Revision, o ExpiryOptions, mc MutationContext) (Record[T], error) {
	var result Record[T]
	_, e := c.db.executeMutation(ctx, mutationRequest{kind: expiryMutation, binding: c.binding, id: id, guard: guard, expiry: freezeExpiry(o)}, mc, func(r storedRecord) error { var err error; result, err = decodeRecord(c.schema, r); return err })
	if e != nil {
		return Record[T]{}, e
	}
	return result, nil
}
func (c *Collection[T]) Touch(ctx context.Context, id RecordID, guard Revision, ttl time.Duration, mc MutationContext) (Record[T], error) {
	if ttl <= 0 {
		return Record[T]{}, rejection("EDB_EXPIRY_OPTIONS")
	}
	return c.changeExpiry(ctx, id, guard, ExpiryOptions{TTL: ttl}, mc)
}
func (c *Collection[T]) SetExpiry(ctx context.Context, id RecordID, guard Revision, at time.Time, mc MutationContext) (Record[T], error) {
	return c.changeExpiry(ctx, id, guard, ExpiryOptions{ExpiresAt: &at}, mc)
}
func (c *Collection[T]) ClearExpiry(ctx context.Context, id RecordID, guard Revision, mc MutationContext) (Record[T], error) {
	return c.changeExpiry(ctx, id, guard, ExpiryOptions{NoExpiry: true}, mc)
}

// Consume validates current CAS/visibility and returns the detached payload only
// after known physical delete commit. External effects/revocation remain app-owned.
func (c *Collection[T]) Consume(ctx context.Context, id RecordID, guard Revision, mc MutationContext) (Record[T], error) {
	var result Record[T]
	_, e := c.db.executeMutation(ctx, mutationRequest{kind: deleteMutation, binding: c.binding, id: id, guard: guard}, mc, func(r storedRecord) error { var err error; result, err = decodeRecord(c.schema, r); return err })
	if e != nil {
		return Record[T]{}, e
	}
	return result, nil
}

func observeClock(c Clock) (o TimeObservation) {
	defer func() {
		if recover() != nil {
			o = TimeObservation{}
		}
	}()
	return c.Observe()
}
