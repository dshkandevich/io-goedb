package ioedb

import (
	"bytes"
	"context"
	"encoding/json"
	"path/filepath"
	"time"

	engine "github.com/dshkandevich/io-goedb/internal/sqlite"
)

// ReplacementPolicy permits retention of unverified/corrupt original evidence.
// LastKnown is caller-trusted identity, never inferred from corrupt file contents.
type ReplacementPolicy struct {
	LastKnown                Metadata
	RetainUnverifiedEvidence bool
}
type ReplacementPlan struct {
	restore      RestorePlan
	retained     string
	evidenceOnly bool
}

func (p ReplacementPlan) ID() OperationID { return p.restore.ID() }
func (ReplacementPlan) String() string {
	return "ReplacementPlan[offline explicit destructive approval required]"
}
func (p ReplacementPlan) GoString() string     { return p.String() }
func (p ReplacementPlan) RetainedPath() string { return p.retained }

type ReplacementApproval struct{ approval RestoreApproval }

func ApproveReplacement(p ReplacementPlan, a RestoreAcknowledgement) (ReplacementApproval, error) {
	v, e := ApproveRestore(p.restore, a)
	return ReplacementApproval{v}, e
}

// PlanReplacement requires stopped local ownership. Unverifiable originals require
// explicit last-known identity and retention; missing data is never synthesized.
func PlanReplacement(ctx context.Context, proof VerifiedBackup, path string, trust ArtifactTrust, policy ReplacementPolicy) (out ReplacementPlan, retErr error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	var trustErr error
	trust, trustErr = normalizeTrust(trust)
	if trustErr != nil {
		return out, trustErr
	}
	if !proof.restoreTested || proof.ID() != trust.ExpectedID || proof.digest != trust.ExpectedManifestSHA256 || !filepath.IsAbs(path) || filepath.Clean(path) != path || pathWithin(proof.path, path) {
		return out, rejection("EDB_REPLACEMENT_PLAN")
	}
	if _, _, e := VerifyBackup(ctx, proof.path, trust); e != nil {
		return out, e
	}
	a, e := engine.OpenArtifactDirectory(path)
	if e != nil {
		return out, e
	}
	defer func() {
		if e := a.Close(); retErr == nil {
			retErr = e
		}
	}()
	for _, name := range []string{"artifact.marker", "source.fenced", "restore.pending", "replace.pending", "recovery.ready"} {
		present, e := a.Exists(name)
		if e != nil {
			return out, e
		}
		if present {
			return out, rejection("EDB_RECOVERY_UNAVAILABLE")
		}
	}
	state, e := sourceState(ctx, a, trust.MaxBytes)
	if e != nil {
		return out, e
	}
	current, e := a.Metadata(ctx)
	evidenceOnly := false
	if e != nil {
		if !policy.RetainUnverifiedEvidence || !policy.LastKnown.DatabaseID.Valid() || !policy.LastKnown.GenerationID.Valid() {
			return out, rejection("EDB_RECOVERY_LAST_KNOWN_REQUIRED")
		}
		current = policy.LastKnown
		evidenceOnly = true
	} else if policy.LastKnown.DatabaseID.Valid() && current != policy.LastKnown {
		return out, rejection("EDB_RESTORE_PLAN_STALE")
	}
	if current.DatabaseID != proof.Source().DatabaseID {
		return out, rejection("EDB_RECOVERY_IDENTITY")
	}
	if !evidenceOnly {
		candidate, err := openCapturedOwned(ctx, "", trust.Options, a)
		if err == nil {
			report, ve := candidate.Verify(ctx, FullVerify, 100000)
			ce := candidate.Close(ctx)
			if ve != nil {
				err = ve
			} else if ce != nil {
				err = ce
			} else if !report.Passed {
				err = rejection("EDB_ARTIFACT_VERIFY")
			}
		}
		if err != nil {
			if !policy.RetainUnverifiedEvidence {
				return out, err
			}
			evidenceOnly = true
		}
	}
	// Every original byte is retained, whether or not its payload is recoverable.
	id, e := NewOperationID()
	if e != nil {
		return out, e
	}
	g, e := NewStorageGenerationID()
	if e != nil {
		return out, e
	}
	if g == current.GenerationID || g == proof.Source().GenerationID {
		return out, rejection("EDB_RECOVERY_GENERATION")
	}
	r := RestorePlan{data: restorePlanData{ID: id, Original: path, Target: path, Current: current, SourceBytes: state, Backup: proof.ID(), ManifestSHA256: proof.digest, Generation: g, Contract: trust.Options.Manifest.Fingerprint()}, reference: proof}
	r.fingerprint = hash(r.data)
	return ReplacementPlan{restore: r, retained: filepath.Join(path, ".edb-retained-"+id.String()), evidenceOnly: evidenceOnly}, nil
}
func replacementMarker(p ReplacementPlan, a ReplacementApproval) engine.RecoveryMarker {
	r := p.restore
	return engine.RecoveryMarker{Version: 1, Kind: "offline-replacement", SourcePath: r.data.Original, TargetPath: r.data.Target, Plan: r.ID().String(), Artifact: r.data.Backup.String(), Approval: a.approval.ack.ReconciliationID.String(), DatabaseID: r.data.Current.DatabaseID, SourceGeneration: r.data.Current.GenerationID, TargetGeneration: r.Generation()}
}
func replacementStage(p ReplacementPlan) string {
	return filepath.Join(filepath.Dir(p.restore.data.Target), ".edb-replace-"+p.ID().String()+".incomplete")
}
func validReplacement(p ReplacementPlan, a ReplacementApproval, t ArtifactTrust) bool {
	r := p.restore
	return r.ID().Valid() && r.fingerprint == hash(r.data) && a.approval.plan == r.fingerprint && a.approval.ack.ReconciliationID.Valid() && t.ExpectedID == r.data.Backup && t.ExpectedManifestSHA256 == r.data.ManifestSHA256 && t.Options.Manifest.Fingerprint() == r.data.Contract && p.retained == filepath.Join(r.data.Original, ".edb-retained-"+r.ID().String())
}

// prepareReplacement never touches original data. All generation mutation occurs
// on a private immutable-artifact copy and completes before the pending cutover.
func prepareReplacement(ctx context.Context, p ReplacementPlan, m engine.RecoveryMarker, t ArtifactTrust) error {
	stage := replacementStage(p)
	a, e := engine.CreateArtifactDirectory(stage)
	if e != nil {
		return e
	}
	defer a.Close()
	free, e := a.AvailableBytes()
	if e != nil {
		return e
	}
	if free < uint64(p.restore.reference.manifest.Bytes)+(16<<20) {
		return rejection("EDB_DISK_PRESSURE")
	}
	if e = a.WriteRecoveryMarker("restore.pending", m); e != nil {
		return e
	}
	if e = copyArtifactMain(ctx, filepath.Join(p.restore.reference.path, "snapshot"), a, t.MaxBytes); e != nil {
		return e
	}
	if e = a.Close(); e != nil {
		return e
	}
	if _, e = engine.PrepareRestore(ctx, stage, p.restore.Generation()); e != nil {
		return e
	}
	return verifyRecoveryPath(ctx, stage, t)
}
func verifyRecoveryPath(ctx context.Context, path string, t ArtifactTrust) error {
	d, e := openCaptured(ctx, path, t.Options)
	if e != nil {
		return e
	}
	r, e := d.Verify(ctx, FullVerify, t.MaxRecords)
	ce := d.Close(ctx)
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	if !r.Passed {
		return rejection("EDB_ARTIFACT_VERIFY")
	}
	return nil
}

// ReplaceOffline uses a durable journal while retaining the original lock inode.
// fault is an internal seam used by retained tests, never a public callback.
func ReplaceOffline(ctx context.Context, p ReplacementPlan, a ReplacementApproval, t ArtifactTrust) (*Database, RestoreResult, error) {
	return replaceOffline(ctx, p, a, t, false, nil)
}

// ReconcileReplacement explicitly resumes the exact approved journal. It never
// selects an older backup or revives retained original data automatically.
func ReconcileReplacement(ctx context.Context, p ReplacementPlan, a ReplacementApproval, t ArtifactTrust) (*Database, RestoreResult, error) {
	return replaceOffline(ctx, p, a, t, true, nil)
}
func replaceOffline(ctx context.Context, p ReplacementPlan, approval ReplacementApproval, t ArtifactTrust, resume bool, fault func(string) error) (database *Database, result RestoreResult, retErr error) {
	result = RestoreResult{Plan: p.ID(), Generation: p.restore.Generation(), State: "NotApplied"}
	if !validReplacement(p, approval, t) {
		return nil, result, rejection("EDB_RESTORE_APPROVAL")
	}
	t, e := normalizeTrust(t)
	if e != nil {
		return nil, result, e
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	original, e := engine.OpenArtifactDirectory(p.restore.data.Original)
	if e != nil {
		return nil, result, e
	}
	defer func() {
		if e := original.Close(); retErr == nil {
			retErr = e
		}
	}()
	marker := replacementMarker(p, approval)
	pending, present, e := original.RecoveryMarker("replace.pending")
	if e != nil {
		return nil, result, e
	}
	if resume {
		if !present || pending != marker {
			return nil, result, rejection("EDB_RECOVERY_RECONCILIATION")
		}
	} else {
		if present {
			return nil, result, rejection("EDB_RECOVERY_PENDING")
		}
		state, e := sourceState(ctx, original, t.MaxBytes)
		if e != nil {
			return nil, result, e
		}
		if state != p.restore.data.SourceBytes {
			return nil, result, rejection("EDB_RESTORE_PLAN_STALE")
		}
		for _, name := range []string{"source.fenced", "restore.pending", "artifact.marker", "recovery.ready"} {
			yes, e := original.Exists(name)
			if e != nil {
				return nil, result, e
			}
			if yes {
				return nil, result, rejection("EDB_RECOVERY_UNAVAILABLE")
			}
		}
		if _, _, e = VerifyBackup(ctx, p.restore.reference.path, t); e != nil {
			return nil, result, e
		}
		if e = prepareReplacement(ctx, p, marker, t); e != nil {
			return nil, result, e
		}
		retained, e := engine.CreateArtifactDirectory(p.retained)
		if e != nil {
			return nil, result, e
		}
		e = retained.WriteRecoveryMarker("artifact.marker", marker)
		ce := retained.Close()
		if e == nil {
			e = ce
		}
		if e != nil {
			return nil, result, e
		}
		raw, err := json.Marshal(p.restore.data)
		if err != nil || len(raw) > 16384 {
			return nil, result, rejection("EDB_RECOVERY_PLAN")
		}
		file, err := original.CreateFile("replace-" + p.ID().String() + ".json")
		if err != nil {
			return nil, result, err
		}
		_, err = file.Write(raw)
		if err == nil {
			err = file.Sync()
		}
		fileClose := file.Close()
		if err == nil {
			err = fileClose
		}
		if err != nil {
			return nil, result, engine.SafeError(err)
		}
		if e = original.Sync(); e != nil {
			return nil, result, e
		}
		if e = original.WriteRecoveryMarker("replace.pending", marker); e != nil {
			return nil, result, e
		}
	}
	result.SourceFenced = true
	result.State = "ReplacementPending"
	if fault != nil {
		if e = fault("pending-durable"); e != nil {
			return nil, result, e
		}
	}
	retained, e := engine.OpenArtifactDirectory(p.retained)
	if e != nil {
		return nil, result, e
	}
	defer retained.Close()
	stage, e := engine.OpenArtifactDirectory(replacementStage(p))
	if e != nil {
		return nil, result, e
	}
	defer stage.Close()
	staged, e := stage.Exists("database.edb")
	if e != nil {
		return nil, result, e
	}
	if staged {
		for _, name := range []string{"database.edb-wal", "database.edb-shm", "database.edb"} {
			exists, e := original.Exists(name)
			if e != nil {
				return nil, result, e
			}
			saved, e := retained.Exists(name)
			if e != nil {
				return nil, result, e
			}
			if exists && saved {
				return nil, result, rejection("EDB_RECOVERY_AMBIGUOUS")
			}
			if exists {
				if e = original.MoveRecoveryFile(retained, name); e != nil {
					return nil, result, e
				}
			}
			if fault != nil {
				if e = fault("retained-" + name); e != nil {
					return nil, result, e
				}
			}
		}
		if e = stage.MoveRecoveryFile(original, "database.edb"); e != nil {
			return nil, result, e
		}
		if fault != nil {
			if e = fault("installed-before-verification"); e != nil {
				return nil, result, e
			}
		}
	}
	result.State = "InstalledPending"
	// The original lock remains held throughout full candidate verification.
	candidate, e := openCapturedOwned(ctx, "", t.Options, original)
	if e != nil {
		return nil, result, e
	}
	verified, ve := candidate.Verify(ctx, FullVerify, t.MaxRecords)
	ce := candidate.Close(ctx)
	if ve != nil {
		return nil, result, ve
	}
	if ce != nil {
		return nil, result, ce
	}
	if !verified.Passed {
		return nil, result, rejection("EDB_ARTIFACT_VERIFY")
	}
	actual, e := original.Metadata(ctx)
	if e != nil {
		return nil, result, e
	}
	if actual.DatabaseID != marker.DatabaseID || actual.GenerationID != marker.TargetGeneration {
		return nil, result, rejection("EDB_RECOVERY_GENERATION")
	}
	if fault != nil {
		if e = fault("verified-before-ready"); e != nil {
			return nil, result, e
		}
	}
	if e = original.FinishReplacement(ctx, marker); e != nil {
		return nil, result, e
	}
	result.State = "ReplacedActivationPending"
	result.Published = true
	if e = original.Close(); e != nil {
		return nil, result, e
	}
	database, e = Open(ctx, p.restore.data.Original, t.Options)
	if e != nil {
		return nil, result, e
	}
	result.State = "Ready"
	result.Activated = true
	return database, result, nil
}

type RecoveryInspection struct {
	State   string
	Marker  engine.RecoveryMarker
	HasMain bool
}

// InspectRecovery observes only bounded local state under stable ownership. It
// never repairs WAL, unlinks a pending journal or guesses an absent identity.
func InspectRecovery(ctx context.Context, path string) (out RecoveryInspection, retErr error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	a, e := engine.OpenArtifactDirectory(path)
	if e != nil {
		return out, e
	}
	defer func() {
		if e := a.Close(); retErr == nil {
			retErr = e
		}
	}()
	out.HasMain, e = a.Exists("database.edb")
	if e != nil {
		return out, e
	}
	for _, name := range []string{"replace.pending", "restore.pending", "source.fenced", "recovery.ready"} {
		m, present, e := a.RecoveryMarker(name)
		if e != nil {
			return out, e
		}
		if present {
			out.State = name
			out.Marker = m
			return out, nil
		}
	}
	if !out.HasMain {
		out.State = "MissingUnavailable"
		return out, nil
	}
	if _, e = sourceState(ctx, a, 1<<30); e != nil {
		return out, e
	}
	if _, e = a.Metadata(ctx); e != nil {
		out.State = "CorruptOrUnverifiable"
		return out, nil
	}
	out.State = "UnverifiedPresent"
	return out, nil
}

// LoadReplacementPlan reconstructs the exact pending plan after process restart.
// Trusted artifact/rehearsal and external application approval are still required.
func LoadReplacementPlan(ctx context.Context, path string, proof VerifiedBackup, t ArtifactTrust) (out ReplacementPlan, retErr error) {
	if !proof.restoreTested || proof.ID() != t.ExpectedID || proof.digest != t.ExpectedManifestSHA256 {
		return out, rejection("EDB_RESTORE_REHEARSAL")
	}
	if _, _, e := VerifyBackup(ctx, proof.path, t); e != nil {
		return out, e
	}
	a, e := engine.OpenArtifactDirectory(path)
	if e != nil {
		return out, e
	}
	defer func() {
		if e := a.Close(); retErr == nil {
			retErr = e
		}
	}()
	m, present, e := a.RecoveryMarker("replace.pending")
	if e != nil {
		return out, e
	}
	if !present || m.Kind != "offline-replacement" || m.SourcePath != path || m.TargetPath != path || m.Artifact != proof.ID().String() {
		return out, rejection("EDB_RECOVERY_PLAN")
	}
	raw, e := a.ReadFile("replace-"+m.Plan+".json", 16384)
	if e != nil {
		return out, e
	}
	shape := json.NewDecoder(bytes.NewReader(raw))
	shape.UseNumber()
	if _, e = parseJSON(shape, 0); e != nil {
		return out, rejection("EDB_RECOVERY_PLAN")
	}
	var data restorePlanData
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&data) != nil {
		return out, rejection("EDB_RECOVERY_PLAN")
	}
	if data.ID.String() != m.Plan || data.Original != path || data.Target != path || data.Current.DatabaseID != m.DatabaseID || data.Current.GenerationID != m.SourceGeneration || data.Generation != m.TargetGeneration || data.Backup != t.ExpectedID || data.ManifestSHA256 != t.ExpectedManifestSHA256 || data.Contract != t.Options.Manifest.Fingerprint() || len(data.SourceBytes) != 64 {
		return out, rejection("EDB_RECOVERY_PLAN")
	}
	out.restore = RestorePlan{data: data, reference: proof, fingerprint: hash(data)}
	out.retained = filepath.Join(path, ".edb-retained-"+data.ID.String())
	return out, nil
}
