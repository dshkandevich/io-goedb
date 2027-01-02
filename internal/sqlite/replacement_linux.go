package sqlite

import (
	"context"
	"errors"
	"syscall"

	"golang.org/x/sys/unix"
)

// MoveRecoveryFile only moves known data files between held ownership roots.
// A durable pending marker must already fence the replacement root. Lock files
// and directories are never replaced. Both directory entries are synchronized.
func (a *ArtifactDirectory) MoveRecoveryFile(to *ArtifactDirectory, name string) error {
	if name != "database.edb" && name != "database.edb-wal" && name != "database.edb-shm" {
		return fail("EDB_UNSAFE_PATH")
	}
	f, e := a.OpenReadFile(name)
	if e != nil {
		return e
	}
	if e = f.Close(); e != nil {
		return safeError(e)
	}
	if e = unix.Renameat2(int(a.owner.dir.Fd()), name, int(to.owner.dir.Fd()), name, unix.RENAME_NOREPLACE); e != nil {
		return safeError(e)
	}
	if e = a.Sync(); e != nil {
		return e
	}
	return to.Sync()
}
func (a *ArtifactDirectory) RecoveryMarker(name string) (RecoveryMarker, bool, error) {
	if name != "replace.pending" && name != "recovery.ready" && name != "source.fenced" && name != "restore.pending" {
		return RecoveryMarker{}, false, fail("EDB_RECOVERY_MARKER")
	}
	return readRecoveryMarker(a.owner, name)
}

// FinishReplacement is called only after actual full candidate verification. The
// pending marker remains across every data-file move and any uncertain outcome.
func (a *ArtifactDirectory) FinishReplacement(ctx context.Context, m RecoveryMarker) error {
	pending, ok, e := readRecoveryMarker(a.owner, "replace.pending")
	if e != nil {
		return e
	}
	if !ok || pending != m || m.Kind != "offline-replacement" {
		return fail("EDB_RECOVERY_MARKER")
	}
	actual, e := a.Metadata(ctx)
	if e != nil {
		return e
	}
	if actual.DatabaseID != m.DatabaseID || actual.GenerationID != m.TargetGeneration {
		return fail("EDB_RECOVERY_GENERATION")
	}
	ready, present, e := readRecoveryMarker(a.owner, "recovery.ready")
	if e != nil {
		return e
	}
	if present {
		if ready != m {
			return fail("EDB_RECOVERY_MARKER")
		}
	} else if e = a.WriteRecoveryMarker("recovery.ready", m); e != nil {
		return e
	}
	if e = syscall.Unlinkat(int(a.owner.dir.Fd()), "replace.pending"); e != nil && !errors.Is(e, syscall.ENOENT) {
		return safeError(e)
	}
	return a.Sync()
}
