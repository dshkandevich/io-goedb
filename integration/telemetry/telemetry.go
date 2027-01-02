package telemetry

import (
	"context"
	"errors"
	edb "github.com/dshkandevich/io-goedb"
	sdk "gitlab.p0w.ru/adm/go-libs/go-iosignal"
	"sync/atomic"
)

// Kind is a fixed, low cardinality operation category.
type Kind uint8

const (
	Mutation Kind = iota + 1
	Health
	Maintenance
	Backup
)

type sample struct {
	kind    Kind
	outcome edb.Outcome
}

// Adapter owns one bounded dispatcher, never the caller-owned SDK runtime.
// Channels must never be closed by the application; shutdown occurs after DB.
type Adapter struct {
	commits    chan edb.CommitMetadata
	events     chan sample
	stop, done chan struct{}
	stopped    atomic.Bool
	dropped    atomic.Uint64
	emit       func(sample) error
}

func New(rt *sdk.Runtime, capacity int) (*Adapter, error) {
	if capacity < 1 || capacity > 128 {
		return nil, errors.New("invalid telemetry capacity")
	}
	a := &Adapter{commits: make(chan edb.CommitMetadata, capacity), events: make(chan sample, capacity), stop: make(chan struct{}), done: make(chan struct{})}
	a.emit = func(s sample) error {
		k := map[Kind]string{Mutation: "mutation", Health: "health", Maintenance: "maintenance", Backup: "backup"}[s.kind]
		o := "unknown"
		if s.outcome == edb.Committed {
			o = "committed"
		}
		if s.outcome == edb.NotApplied {
			o = "not_applied"
		}
		rt.Log(context.Background(), sdk.LevelInfo, "ioedb.operation", sdk.StringAttr("operation", k), sdk.StringAttr("outcome", o))
		return nil
	}
	go a.run()
	return a, nil
}
func (a *Adapter) run() {
	defer close(a.done)
	for {
		select {
		case <-a.stop:
			return
		case <-a.commits:
			a.send(sample{Mutation, edb.Committed})
		case s := <-a.events:
			a.send(s)
		}
	}
}
func (a *Adapter) send(s sample) {
	defer func() {
		if recover() != nil {
			a.dropped.Add(1)
		}
	}()
	if a.emit(s) != nil {
		a.dropped.Add(1)
	}
}
func (a *Adapter) Observer() chan<- edb.CommitMetadata { return a.commits }

// Outcome accepts only bounded categories; no error, IDs, strings, payload or
// caller context is projected. Call after the operation returns. Never replay.
func (a *Adapter) Outcome(k Kind, o edb.Outcome) bool {
	if a == nil {
		return true
	}
	if k < Mutation || k > Backup || o > edb.Unknown || a.stopped.Load() {
		a.dropped.Add(1)
		return false
	}
	select {
	case a.events <- sample{k, o}:
		return true
	default:
		a.dropped.Add(1)
		return false
	}
}
func (a *Adapter) Dropped() uint64 {
	if a == nil {
		return 0
	}
	return a.dropped.Load()
}

// Close bounds only this waiter. A noncooperative external exporter may retain
// the single dispatcher until it returns, never DB admission or durable outcome.
// Pending best-effort samples may be discarded, not flushed or replayed.
func (a *Adapter) Close(ctx context.Context) error {
	if a == nil {
		return nil
	}
	if a.stopped.CompareAndSwap(false, true) {
		close(a.stop)
	}
	select {
	case <-a.done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
