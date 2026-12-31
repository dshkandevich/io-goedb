package ioedb

import (
	"context"
	"sync"
	"testing"
	"time"
)

type fakeClock struct {
	mu      sync.Mutex
	now     time.Time
	elapsed time.Duration
	trusted bool
}

func (c *fakeClock) Observe() TimeObservation {
	c.mu.Lock()
	defer c.mu.Unlock()
	return TimeObservation{c.now, c.elapsed, c.trusted}
}
func (c *fakeClock) advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
	c.elapsed += d
}
func (c *fakeClock) jump(d time.Duration) { c.mu.Lock(); defer c.mu.Unlock(); c.now = c.now.Add(d) }
func ttlFixture(t *testing.T, p TTLPolicy) (*Database, *Collection[basicModel], *fakeClock, string, Options) {
	t.Helper()
	clock := &fakeClock{now: time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC), trusted: true}
	schema, e := basicSchema(t).WithTTL(p)
	if e != nil {
		t.Fatal(e)
	}
	m, _ := schema.Manifest("app", "items")
	o := Options{Name: "ttl", Manifest: m, Clock: clock}
	path := t.TempDir() + "/db"
	d, e := Create(context.Background(), path, o)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { d.Close(context.Background()) })
	c, e := BindCollection(d, "app", "items", schema)
	if e != nil {
		t.Fatal(e)
	}
	return d, c, clock, path, o
}
func TestTTLPolicyClockAndAbsoluteDeadline(t *testing.T) {
	ctx := context.Background()
	d, c, clock, path, o := ttlFixture(t, TTLPolicy{DefaultTTL: time.Second})
	r, e := c.Insert(ctx, basicModel{Name: "ttl"}, InsertOptions{})
	if e != nil || r.ExpiresAt == nil || !r.ExpiresAt.Equal(clock.Observe().Wall.Add(time.Second)) {
		t.Fatal("absolute default", e)
	}
	clock.advance(500 * time.Millisecond)
	before, e := c.Get(ctx, r.ID)
	if e != nil || !before.ExpiresAt.Equal(*r.ExpiresAt) {
		t.Fatal("read reset deadline")
	}
	updated, e := c.Replace(ctx, r.ID, r.Revision, basicModel{Name: "ttl", Value: 2}, MutationContext{})
	if e != nil || updated.CreatedAt != r.CreatedAt || !updated.ExpiresAt.Equal(*r.ExpiresAt) {
		t.Fatal("replace reset deadline", e)
	}
	clock.advance(500 * time.Millisecond)
	if _, e = c.Get(ctx, r.ID); !isMissingError(e) {
		t.Fatal("deadline boundary visible", e)
	}
	if _, e = c.Touch(ctx, r.ID, updated.Revision, time.Second, MutationContext{}); e == nil {
		t.Fatal("expired touch resurrected")
	}
	if e = d.Close(ctx); e != nil {
		t.Fatal(e)
	}
	reopened, e := Open(ctx, path, o)
	if e != nil {
		t.Fatal(e)
	}
	defer reopened.Close(ctx)
	rebound, e := BindCollection(reopened, "app", "items", c.schema)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = rebound.Get(ctx, r.ID); !isMissingError(e) {
		t.Fatal("reopen reset expiry", e)
	}
	clock.jump(5 * time.Second)
	if _, e = rebound.Get(ctx, r.ID); e == nil {
		t.Fatal("untrusted jump accepted")
	}
	if reopened.ClockReady() {
		t.Fatal("clock status")
	}
	if e = reopened.ReauthorizeClock(); e != nil {
		t.Fatal(e)
	}
	for _, o := range []ExpiryOptions{{TTL: -time.Second}, {TTL: time.Second, NoExpiry: true}, {TTL: time.Nanosecond}} {
		if _, e = expiryAt(TTLPolicy{Mode: "Optional"}, o, clock.Observe().Wall, clock.Observe().Wall); e == nil {
			t.Fatal("bad expiry options")
		}
	}
}
func TestTTLVisibilityAllPathsAndExpiryCAS(t *testing.T) {
	ctx := context.Background()
	d, c, clock, _, _ := ttlFixture(t, TTLPolicy{})
	r, e := c.Insert(ctx, basicModel{Name: "expire"}, InsertOptions{Expiry: ExpiryOptions{TTL: time.Second}})
	if e != nil {
		t.Fatal(e)
	}
	clock.advance(500 * time.Millisecond)
	r2, e := c.Touch(ctx, r.ID, r.Revision, 2*time.Second, MutationContext{})
	if e != nil || r2.Revision == r.Revision || r2.CreatedAt != r.CreatedAt {
		t.Fatal("touch", e)
	}
	if _, e = c.ClearExpiry(ctx, r.ID, r.Revision, MutationContext{}); e == nil {
		t.Fatal("stale expiry CAS")
	}
	persistent, e := c.ClearExpiry(ctx, r2.ID, r2.Revision, MutationContext{})
	if e != nil || persistent.ExpiresAt != nil {
		t.Fatal(e)
	}
	deadline := clock.Observe().Wall.Add(time.Second)
	r3, e := c.SetExpiry(ctx, persistent.ID, persistent.Revision, deadline, MutationContext{})
	if e != nil {
		t.Fatal(e)
	}
	clock.advance(time.Second)
	if yes, e := c.Exists(ctx, r.ID); yes || e != nil {
		t.Fatal("expired Exists")
	}
	many, e := c.GetMany(ctx, []RecordID{r.ID})
	if e != nil || many[0].Found {
		t.Fatal("GetMany visibility", e)
	}
	q := Select(Not(Eq("value", int64(100)))).AllowScan()
	page, e := c.Find(ctx, q)
	if e != nil || len(page.Items) != 0 {
		t.Fatal("Boolean visibility", e)
	}
	count, e := c.Count(ctx, q)
	if e != nil || count != 0 {
		t.Fatal("Count visibility")
	}
	if _, e = c.FindFirst(ctx, q); !isMissingError(e) {
		t.Fatal("First visibility")
	}
	if _, e = c.FindOne(ctx, q); !isMissingError(e) {
		t.Fatal("One visibility")
	}
	if _, e = c.Consume(ctx, r3.ID, r3.Revision, MutationContext{}); e == nil {
		t.Fatal("expired consume")
	}
	if e = d.ReadTx(ctx, func(scoped context.Context, tx *ReadTx) error {
		tc, e := Bind(tx, c)
		if e != nil {
			return e
		}
		_, e = tc.Get(scoped, r.ID)
		if !isMissingError(e) {
			t.Error("snapshot visibility")
		}
		return nil
	}); e != nil {
		t.Fatal(e)
	}
}

func TestTTLStrictSnapshotAndQueuedWriterTime(t *testing.T) {
	ctx := context.Background()
	d, c, clock, _, _ := ttlFixture(t, TTLPolicy{DefaultTTL: time.Second, Strict: true})
	r, e := c.Insert(ctx, basicModel{Name: "strict"}, InsertOptions{})
	if e != nil {
		t.Fatal(e)
	}
	if e = d.ReadTx(ctx, func(scoped context.Context, tx *ReadTx) error {
		tc, e := Bind(tx, c)
		if e != nil {
			return e
		}
		if _, e = tc.Get(scoped, r.ID); e == nil {
			t.Error("strict historical expiry snapshot accepted")
		}
		return nil
	}); e != nil {
		t.Fatal(e)
	}
	if rows, e := c.GetMany(ctx, []RecordID{r.ID}); e != nil || !rows[0].Found {
		t.Fatal("ordinary strict GetMany", e)
	}
	entered := make(chan struct{})
	release := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		_, e := d.WriteTx(ctx, MutationContext{}, func(context.Context, *WriteTx) error { close(entered); <-release; return nil })
		done <- e
	}()
	<-entered
	result := make(chan Record[basicModel], 1)
	errs := make(chan error, 1)
	go func() { r, e := c.Insert(ctx, basicModel{Name: "queued"}, InsertOptions{}); result <- r; errs <- e }()
	clock.advance(5 * time.Second)
	close(release)
	if e = <-done; e != nil {
		t.Fatal(e)
	}
	queued := <-result
	if e = <-errs; e != nil {
		t.Fatal(e)
	}
	if queued.ExpiresAt == nil || !queued.ExpiresAt.Equal(clock.Observe().Wall.Add(time.Second)) {
		t.Fatal("TTL computed before writer admission")
	}
	clock.mu.Lock()
	clock.trusted = false
	clock.mu.Unlock()
	if _, e = c.Get(ctx, queued.ID); e == nil {
		t.Fatal("untrusted strict read")
	}
	if _, e = c.Consume(ctx, queued.ID, queued.Revision, MutationContext{}); e == nil {
		t.Fatal("untrusted consume")
	}
}
func TestTTLPolicyRequiredDisabledAndSnapshot(t *testing.T) {
	ctx := context.Background()
	_, required, _, _, _ := ttlFixture(t, TTLPolicy{Mode: "Required"})
	if _, e := required.Insert(ctx, basicModel{Name: "missing expiry"}, InsertOptions{}); e == nil {
		t.Fatal("required bypass")
	}
	if _, e := required.Insert(ctx, basicModel{Name: "no expiry"}, InsertOptions{Expiry: ExpiryOptions{NoExpiry: true}}); e == nil {
		t.Fatal("NoExpiry required bypass")
	}
	_, disabled, _, _, _ := ttlFixture(t, TTLPolicy{Mode: "Disabled"})
	if _, e := disabled.Insert(ctx, basicModel{Name: "expiry"}, InsertOptions{Expiry: ExpiryOptions{TTL: time.Second}}); e == nil {
		t.Fatal("disabled bypass")
	}
	d, c, clock, _, _ := ttlFixture(t, TTLPolicy{})
	r, e := c.Insert(ctx, basicModel{Name: "snapshot"}, InsertOptions{Expiry: ExpiryOptions{TTL: time.Second}})
	if e != nil {
		t.Fatal(e)
	}
	if e = d.ReadTx(ctx, func(scoped context.Context, tx *ReadTx) error {
		tc, e := Bind(tx, c)
		if e != nil {
			return e
		}
		if _, e = tc.Get(scoped, r.ID); e != nil {
			return e
		}
		clock.advance(time.Second)
		if _, e = tc.Get(scoped, r.ID); e != nil {
			return e
		}
		return nil
	}); e != nil {
		t.Fatal("bounded point time snapshot", e)
	}
	if _, e = c.Get(ctx, r.ID); !isMissingError(e) {
		t.Fatal("fresh read did not recheck time")
	}
}
