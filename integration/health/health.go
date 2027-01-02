package health

import (
	"context"
	"errors"
	edb "github.com/dshkandevich/io-goedb"
	sdk "gitlab.p0w.ru/adm/go-libs/go-iohealth"
	"time"
)

var unavailable = errors.New("database unavailable")

// Check constructs a caller-registered readiness check. Liveness is deliberately absent.
// acquire must be a nonblocking application-owned handle snapshot, never an opener.
func Check(name string, acquire func() *edb.Database, required bool, timeout time.Duration) (sdk.CheckSpec, error) {
	if acquire == nil || timeout <= 0 || timeout > 5*time.Second {
		return sdk.CheckSpec{}, errors.New("invalid database check")
	}
	impact := sdk.ImpactOptional
	if required {
		impact = sdk.ImpactRequired
	}
	c := sdk.CheckSpec{Name: name, Timeout: timeout, Readiness: impact, Check: func(ctx context.Context) sdk.Result {
		ctx, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()
		d := acquire()
		if d == nil {
			return sdk.Unhealthy(unavailable)
		}
		h, e := d.Health(ctx)
		if e != nil || !h.Ready {
			return sdk.Unhealthy(unavailable)
		}
		if h.Pressure != "Normal" || h.ObserverDropped > 0 {
			return sdk.Degraded(errors.New("database pressure"))
		}
		return sdk.Healthy()
	}}
	if _, e := sdk.New(sdk.Spec{Checks: []sdk.CheckSpec{c}}); e != nil {
		return sdk.CheckSpec{}, errors.New("invalid database check")
	}
	return c, nil
}
