package sqlite

import (
	"context"
	"fmt"
	"syscall"

	"github.com/ncruces/go-sqlite3"
)

// Inspect performs offline owned read-only format/catalog preflight. It is not
// full integrity verification or an alternate public operational Open mode.
func Inspect(ctx context.Context, path string) (metadata Metadata, retErr error) {
	ctx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	if e := ctx.Err(); e != nil {
		return Metadata{}, safeError(e)
	}
	o, e := own(path, false)
	if e != nil {
		return Metadata{}, e
	}
	var c *sqlite3.Conn
	defer func() {
		if c != nil {
			if e := c.Close(); e != nil {
				retErr = safeError(e)
				metadata = Metadata{}
				return
			}
		}
		o.retained = nil
		if e := o.protectSidecars(); retErr == nil {
			retErr = e
		}
		if e := o.release(); retErr == nil {
			retErr = e
		}
		if retErr != nil {
			metadata = Metadata{}
		}
	}()
	f, e := privateFile(o.dir, "database.edb", syscall.O_RDONLY)
	if e != nil {
		return Metadata{}, e
	}
	if e = f.Close(); e != nil {
		return Metadata{}, safeError(e)
	}
	c, e = sqlite3.OpenFlags(fmt.Sprintf("/proc/self/fd/%d/database.edb", o.dir.Fd()), sqlite3.OPEN_READONLY)
	if e != nil {
		return Metadata{}, safeError(e)
	}
	o.retained = c
	c.SetInterrupt(ctx)
	if e = c.Exec("PRAGMA query_only=ON"); e != nil {
		return Metadata{}, safeError(e)
	}
	metadata, e = readMetadata(c)
	if e != nil {
		return Metadata{}, e
	}
	return metadata, nil
}
