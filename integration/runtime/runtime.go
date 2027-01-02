package runtime

import (
	"context"
	"errors"
	edb "github.com/dshkandevich/io-goedb"
	sdk "gitlab.p0w.ru/adm/go-libs/go-ioruntime"
	"sync"
)

// Component owns exactly one existing database. It is not restartable.
// Factory must only Open, with application-provided manifest and keys; it must
// honor ctx and clean up its own partial startup failure. No worker is added.
type Component struct {
	mu                sync.Mutex
	factory           func(context.Context) (*edb.Database, error)
	db                *edb.Database
	started, draining bool
	gate              chan struct{}
}

func New(factory func(context.Context) (*edb.Database, error)) (*Component, error) {
	if factory == nil {
		return nil, errors.New("nil database factory")
	}
	c := &Component{factory: factory, gate: make(chan struct{}, 1)}
	c.gate <- struct{}{}
	return c, nil
}
func (c *Component) enter(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-c.gate:
		return nil
	}
}
func (c *Component) leave() { c.gate <- struct{}{} }
func (c *Component) Start(ctx context.Context) error {
	if e := c.enter(ctx); e != nil {
		return e
	}
	defer c.leave()
	c.mu.Lock()
	done := c.started || c.draining
	c.mu.Unlock()
	if done {
		return errors.New("database lifecycle already started")
	}
	d, e := c.factory(ctx)
	if e != nil {
		return e
	}
	if d == nil {
		return errors.New("nil database")
	}
	h, e := d.Health(ctx)
	if e != nil || !h.Ready {
		cleanup := d.Close(ctx)
		if cleanup != nil {
			c.mu.Lock()
			c.db = d
			c.draining = true
			c.mu.Unlock()
		}
		return errors.New("database not ready")
	}
	c.mu.Lock()
	c.db = d
	c.started = true
	c.mu.Unlock()
	return nil
}

// Database withdraws the handle as soon as Drain starts. Already issued handles
// are fenced by root admission; Close cancellation retains ownership for retry.
func (c *Component) Database() *edb.Database {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.draining {
		return nil
	}
	return c.db
}
func (c *Component) Drain(ctx context.Context) error {
	if e := c.enter(ctx); e != nil {
		return e
	}
	defer c.leave()
	c.mu.Lock()
	c.draining = true
	d := c.db
	c.mu.Unlock()
	if d == nil {
		return nil
	}
	if e := d.Close(ctx); e != nil {
		return e
	}
	c.mu.Lock()
	c.db = nil
	c.mu.Unlock()
	return nil
}
func (c *Component) Shutdown(ctx context.Context) error { return c.Drain(ctx) }

// RestartChange explicitly rejects in-place configuration replacement. All root
// options are immutable in this adapter; no partial apply or implicit switch.
type RestartChange struct{}

func (RestartChange) Name() string { return "database" }
func (RestartChange) Prepare(context.Context) (sdk.PreparedReloadChange, sdk.ReloadDecision, error) {
	return nil, sdk.ReloadRestartRequired, nil
}

var _ sdk.Component = (*Component)(nil)
var _ sdk.Drainer = (*Component)(nil)
var _ sdk.ReloadChange = RestartChange{}
