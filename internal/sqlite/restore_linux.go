package sqlite

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"syscall"

	ioedb "github.com/dshkandevich/io-goedb/internal/identity"
	"github.com/ncruces/go-sqlite3"
)

// RecoveryMarker is internal durable, bounded recovery state. No raw key/payload.
type RecoveryMarker struct {
	Version                                                uint32
	Kind, SourcePath, TargetPath, Plan, Artifact, Approval string
	DatabaseID                                             ioedb.DatabaseID
	SourceGeneration, TargetGeneration                     ioedb.StorageGenerationID
}
type adoptRecoveryFence struct{}

func (a *ArtifactDirectory) Metadata(ctx context.Context) (Metadata, error) {
	return inspectFile(ctx, fmt.Sprintf("/proc/self/fd/%d/database.edb", a.owner.dir.Fd()), a.owner)
}
func (a *ArtifactDirectory) Exists(name string) (bool, error) {
	f, e := a.OpenReadFile(name)
	if e == nil {
		f.Close()
		return true, nil
	}
	if errors.Is(e, syscall.ENOENT) {
		return false, nil
	}
	return false, e
}
func (a *ArtifactDirectory) WriteRecoveryMarker(name string, m RecoveryMarker) error {
	raw, e := json.Marshal(m)
	if e != nil || len(raw) > 16384 {
		return fail("EDB_RECOVERY_MARKER")
	}
	f, e := a.CreateFile(name)
	if e != nil {
		return e
	}
	if _, e = f.Write(raw); e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e == nil {
		e = ce
	}
	if e != nil {
		return safeError(e)
	}
	return a.Sync()
}
func readRecoveryMarker(o *ownership, name string) (RecoveryMarker, bool, error) {
	var m RecoveryMarker
	f, e := privateFile(o.dir, name, syscall.O_RDONLY)
	if errors.Is(e, syscall.ENOENT) {
		return m, false, nil
	}
	if e != nil {
		return m, false, e
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil || st.Size() < 1 || st.Size() > 16384 {
		return m, true, fail("EDB_RECOVERY_MARKER")
	}
	raw := make([]byte, st.Size())
	if _, e = f.ReadAt(raw, 0); e != nil {
		return m, true, safeError(e)
	}
	shape := json.NewDecoder(bytes.NewReader(raw))
	if tok, err := shape.Token(); err != nil || tok != json.Delim('{') {
		return m, true, fail("EDB_RECOVERY_MARKER")
	}
	seen := map[string]bool{}
	for shape.More() {
		token, err := shape.Token()
		key, ok := token.(string)
		if err != nil || !ok || seen[key] {
			return m, true, fail("EDB_RECOVERY_MARKER")
		}
		seen[key] = true
		var v json.RawMessage
		if shape.Decode(&v) != nil {
			return m, true, fail("EDB_RECOVERY_MARKER")
		}
	}
	if tok, e := shape.Token(); e != nil || tok != json.Delim('}') {
		return m, true, fail("EDB_RECOVERY_MARKER")
	}
	if _, e := shape.Token(); e != io.EOF {
		return m, true, fail("EDB_RECOVERY_MARKER")
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&m) != nil || m.Version != 1 || !m.DatabaseID.Valid() || !m.TargetGeneration.Valid() || !m.SourceGeneration.Valid() || m.TargetGeneration == m.SourceGeneration || !validRecoveryUUID(m.Plan) || !validRecoveryUUID(m.Approval) || !validRecoveryUUID(m.Artifact) || !filepath.IsAbs(m.SourcePath) || filepath.Clean(m.SourcePath) != m.SourcePath || !filepath.IsAbs(m.TargetPath) || filepath.Clean(m.TargetPath) != m.TargetPath {
		return m, true, fail("EDB_RECOVERY_MARKER")
	}
	return m, true, nil
}
func validRecoveryUUID(s string) bool {
	id, e := ioedb.Parse[ioedb.OperationKind](s)
	return e == nil && id.String() == s
}
func recoveryOpenFence(ctx context.Context, path string, o *ownership) (*ownership, error) {
	if f, e := privateFile(o.dir, "import.pending", syscall.O_RDONLY); e == nil {
		f.Close()
		return nil, fail("EDB_IMPORT_PENDING")
	} else if !errors.Is(e, syscall.ENOENT) {
		return nil, e
	}

	if _, present, e := readRecoveryMarker(o, "source.fenced"); e != nil || present {
		if e != nil {
			return nil, e
		}
		return nil, fail("EDB_RECOVERY_FENCED")
	}
	if _, present, e := readRecoveryMarker(o, "replace.pending"); e != nil || present {
		if e != nil {
			return nil, e
		}
		return nil, fail("EDB_RECOVERY_PENDING")
	}
	if _, present, e := readRecoveryMarker(o, "restore.pending"); e != nil || present {
		if e != nil {
			return nil, e
		}
		return nil, fail("EDB_RECOVERY_PENDING")
	}
	m, present, e := readRecoveryMarker(o, "recovery.ready")
	if e != nil || !present {
		return nil, e
	}
	if m.Kind == "offline-replacement" {
		if m.SourcePath != path || m.TargetPath != path {
			return nil, fail("EDB_RECOVERY_MARKER")
		}
		return nil, nil
	}
	if m.Kind != "new-path" || m.TargetPath != path || m.SourcePath == path || !filepath.IsAbs(m.SourcePath) || filepath.Clean(m.SourcePath) != m.SourcePath {
		return nil, fail("EDB_RECOVERY_MARKER")
	}
	var source *ownership
	if adopted, ok := ctx.Value(adoptRecoveryFence{}).(*ArtifactDirectory); ok {
		source = adopted.owner
		if source == nil || source.dir == nil {
			return nil, fail("EDB_RECOVERY_FENCE")
		}
		check, err := openDirectory(m.SourcePath)
		if err != nil {
			return nil, err
		}
		var st syscall.Stat_t
		err = syscall.Fstat(int(check.Fd()), &st)
		check.Close()
		if err != nil || source.key != (physicalID{uint64(st.Dev), st.Ino}) {
			return nil, fail("EDB_RECOVERY_FENCE")
		}
	} else {
		source, e = own(m.SourcePath, false)
		if e != nil {
			return nil, e
		}
	}
	fence, ok, e := readRecoveryMarker(source, "source.fenced")
	if e != nil || !ok || fence != m {
		if _, adopted := ctx.Value(adoptRecoveryFence{}).(*ArtifactDirectory); !adopted {
			source.release()
		}
		if e != nil {
			return nil, e
		}
		return nil, fail("EDB_RECOVERY_MARKER")
	}
	if adopted, ok := ctx.Value(adoptRecoveryFence{}).(*ArtifactDirectory); ok {
		adopted.owner = nil
	}
	return source, nil
}

// RecoveryContext transfers an existing held fence into normal startup without
// releasing ownership between publication and activation. Internal capability only.
func RecoveryContext(ctx context.Context, fence *ArtifactDirectory) context.Context {
	return context.WithValue(ctx, adoptRecoveryFence{}, fence)
}
func validateRecoveryMetadata(o *ownership, m Metadata, path string) error {
	ready, present, e := readRecoveryMarker(o, "recovery.ready")
	if e != nil {
		return e
	}
	if present && (ready.DatabaseID != m.DatabaseID || ready.TargetGeneration != m.GenerationID || ready.TargetPath != path) {
		return fail("EDB_RECOVERY_GENERATION")
	}
	return nil
}

// PrepareRestore changes generation only on an isolated owned copy. No writable
// Ready is exposed; pending marker is mandatory until verification/reconciliation.
func PrepareRestore(ctx context.Context, path string, g ioedb.StorageGenerationID) (result Metadata, retErr error) {
	if !g.Valid() {
		return result, fail("EDB_INVALID_IDENTITY")
	}
	o, e := own(path, false)
	if e != nil {
		return result, e
	}
	defer func() {
		if o.retained == nil {
			if e := o.release(); retErr == nil {
				retErr = e
			}
		}
	}()
	if _, present, e := readRecoveryMarker(o, "restore.pending"); e != nil || !present {
		if e != nil {
			return result, e
		}
		return result, fail("EDB_RECOVERY_MARKER")
	}
	c, e := sqlite3.OpenFlags(fmt.Sprintf("/proc/self/fd/%d/database.edb", o.dir.Fd()), sqlite3.OPEN_READWRITE)
	if e != nil {
		return result, safeError(e)
	}
	o.retained = c
	defer func() {
		if e := c.Close(); e != nil {
			retErr = safeError(e)
		} else {
			o.retained = nil
		}
	}()
	c.SetInterrupt(ctx)
	if e = configure(c, false); e != nil {
		return result, safeError(e)
	}
	source, e := readMetadata(c)
	if e != nil {
		return result, e
	}
	if source.GenerationID == g {
		return result, fail("EDB_RECOVERY_GENERATION")
	}
	if e = c.Exec("BEGIN IMMEDIATE"); e != nil {
		return result, safeError(e)
	}
	defer func() {
		if !c.GetAutocommit() {
			_ = rollback(c)
		}
	}()
	s, _, e := c.Prepare("UPDATE _ioedb_database SET generation_id=? WHERE singleton=1")
	if e != nil {
		return result, safeError(e)
	}
	e = s.BindBlob(1, g[:])
	if e == nil {
		e = s.Exec()
	}
	ce := s.Close()
	if e == nil {
		e = ce
	}
	if e != nil {
		return result, safeError(e)
	}
	if e = ctx.Err(); e != nil {
		return result, safeError(e)
	}
	if e = c.Exec("COMMIT"); e != nil {
		return result, fail("EDB_COMMIT_OUTCOME_UNKNOWN")
	}
	if _, _, e = c.WALCheckpoint("main", sqlite3.CHECKPOINT_TRUNCATE); e != nil {
		return result, safeError(e)
	}
	if e = o.protectSidecars(); e != nil {
		return result, e
	}
	result, e = readMetadata(c)
	if e != nil {
		return result, e
	}
	f, e := privateFile(o.dir, "database.edb", syscall.O_RDONLY)
	if e != nil {
		return result, e
	}
	e = f.Sync()
	ce = f.Close()
	if e == nil {
		e = ce
	}
	if e != nil {
		return result, safeError(e)
	}
	return result, safeError(o.dir.Sync())
}

// CompleteRestore removes only the owned pending phase after durable ready marker.
func (a *ArtifactDirectory) CompleteRestore() error {
	if _, present, e := readRecoveryMarker(a.owner, "recovery.ready"); e != nil || !present {
		if e != nil {
			return e
		}
		return fail("EDB_RECOVERY_MARKER")
	}
	if e := syscall.Unlinkat(int(a.owner.dir.Fd()), "restore.pending"); e != nil {
		return safeError(e)
	}
	return a.Sync()
}

// CompleteImport removes only the owned staging marker after caller full checks.
func (a *ArtifactDirectory) CompleteImport(ctx context.Context) error {
	if _, e := a.Metadata(ctx); e != nil {
		return e
	}
	if e := syscall.Unlinkat(int(a.owner.dir.Fd()), "import.pending"); e != nil {
		return safeError(e)
	}
	return a.Sync()
}
