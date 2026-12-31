package ioedb

import (
	"time"

	engine "github.com/dshkandevich/io-goedb/internal/sqlite"
)

// ConnectionResources configures bounded managed connection/admission budgets.
type ConnectionResources = engine.Resources

// ResourceOptions are engineering budgets, not measured RSS/SLA or filesystem quotas.
// Zero values select documented defaults. Profiles never weaken WAL/FULL.
type ResourceOptions struct {
	Profile                                                                                         string
	Connections                                                                                     ConnectionResources
	RecordBytes, BatchRecords, BatchBytes, ResultRows, ResultBytes                                  int
	ReserveBytes, WarningFreeBytes, CriticalFreeBytes, MaxWALBytes, TempTargetBytes, WorkspaceBytes uint64
}

func normalizeOptions(o Options) (Options, error) {
	r := o.Resources
	switch r.Profile {
	case "", "Balanced":
		if o.Readers == 0 {
			o.Readers = 2
		}
	case "Edge", "Server":
		if r.Connections != (ConnectionResources{}) || o.Readers != 0 {
			return o, rejection("EDB_PROFILE_CONFLICT")
		}
		if r.Profile == "Edge" {
			o.Readers = 1
			r.Connections.CacheKiB = 512
			r.Connections.Pending = 16
		} else {
			o.Readers = 4
			r.Connections.CacheKiB = 4096
			r.Connections.Pending = 64
		}
	case "Custom":
	default:
		return o, rejection("EDB_PROFILE_INVALID")
	}
	if o.Readers == 0 {
		o.Readers = 2
	}
	if o.Readers < 1 || o.Readers > 8 {
		return o, rejection("EDB_RESOURCE_LIMIT_INVALID")
	}
	var e error
	r.Connections, e = engine.NormalizeResources(r.Connections)
	if e != nil {
		return o, e
	}
	if r.RecordBytes == 0 {
		r.RecordBytes = MaxDocumentBytes
	}
	if r.BatchRecords == 0 {
		r.BatchRecords = 128
	}
	if r.BatchBytes == 0 {
		r.BatchBytes = 1024 * 1024
	}
	if r.ResultRows == 0 {
		r.ResultRows = 1000
	}
	if r.ResultBytes == 0 {
		r.ResultBytes = 1024 * 1024
	}
	if r.RecordBytes < 256 || r.RecordBytes > MaxDocumentBytes || r.BatchRecords < 1 || r.BatchRecords > 128 || r.BatchBytes < r.RecordBytes || r.BatchBytes > 1024*1024 || r.ResultRows < 1 || r.ResultRows > 1000 || r.ResultBytes < r.RecordBytes || r.ResultBytes > 1024*1024 {
		return o, rejection("EDB_RESOURCE_LIMIT_INVALID")
	}
	if r.ReserveBytes == 0 {
		r.ReserveBytes = 16 << 20
	}
	if r.WarningFreeBytes == 0 {
		r.WarningFreeBytes = 64 << 20
	}
	if r.CriticalFreeBytes == 0 {
		r.CriticalFreeBytes = r.ReserveBytes
	}
	if r.MaxWALBytes == 0 {
		r.MaxWALBytes = 64 << 20
	}
	if r.TempTargetBytes == 0 {
		r.TempTargetBytes = 16 << 20
	}
	if r.WorkspaceBytes == 0 {
		r.WorkspaceBytes = 1 << 20
	}
	if r.CriticalFreeBytes < r.ReserveBytes || r.CriticalFreeBytes > r.WarningFreeBytes || r.MaxWALBytes < 4096 || r.WorkspaceBytes < 4096 {
		return o, rejection("EDB_RESOURCE_LIMIT_INVALID")
	}
	o.Resources = r
	return o, nil
}

// ResourceEstimate reports suggested managed caches plus explicit operation workspace.
// It excludes Go runtime/application heap, native allocations, RSS and OS page cache.
type ResourceEstimate struct {
	AdditionalBackupConnections                            int
	BackupCacheEstimateBytes, BackupWorkspaceEstimateBytes uint64
	Connections                                            int
	SuggestedCacheBytes, OperationWorkspaceBytes           uint64
	TempTargetBytes                                        uint64
}

func (d *Database) ResourceEstimate() ResourceEstimate {
	return ResourceEstimate{Connections: d.readers + 1, SuggestedCacheBytes: uint64(d.readers+1) * uint64(d.resources.Connections.CacheKiB) * 1024, OperationWorkspaceBytes: d.resources.WorkspaceBytes, TempTargetBytes: d.resources.TempTargetBytes, AdditionalBackupConnections: 1, BackupCacheEstimateBytes: 2000 * 1024, BackupWorkspaceEstimateBytes: 16 * 4096}
}
func (d *Database) transactionTimeout() time.Duration { return d.resources.Connections.Timeout }
func (d *Database) checkRecordSize(raw []byte) error {
	if len(raw) > d.resources.RecordBytes {
		return rejection("EDB_RECORD_LIMIT")
	}
	return nil
}

// With bounded native operations, context remains cooperative; Go callbacks must
// return. No process-wide GC, GOMEMLIMIT, umask or environment mutation is performed.
