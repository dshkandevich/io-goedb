package ioedb

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	engine "github.com/dshkandevich/io-goedb/internal/sqlite"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// RestorePlan is immutable and bound to the exact current stopped source, trusted
// artifact, new destination and fresh generation. Source must remain locally fenced;
// other/legacy deployment writers are explicitly the application's responsibility.
type RestorePlan struct {
	data        restorePlanData
	reference   VerifiedBackup
	fingerprint string
}
type restorePlanData struct {
	ID               OperationID
	Original, Target string
	Current          Metadata
	SourceBytes      string
	Backup           BackupID
	ManifestSHA256   string
	Generation       StorageGenerationID
	Contract         string
}

func (p RestorePlan) ID() OperationID                 { return p.data.ID }
func (p RestorePlan) Generation() StorageGenerationID { return p.data.Generation }
func (RestorePlan) String() string                    { return "RestorePlan[explicit recovery approval required]" }
func (p RestorePlan) GoString() string                { return p.String() }

type RestoreAcknowledgement struct {
	ReconciliationID                                                                       OperationID
	OriginalWriterStopped, OtherWritersExcluded, ApplicationReconciled, AcceptSnapshotLoss bool
}
type RestoreApproval struct {
	plan string
	ack  RestoreAcknowledgement
}
type RestoreResult struct {
	Plan                               OperationID
	Generation                         StorageGenerationID
	State                              string
	SourceFenced, Published, Activated bool
}

func pathWithin(parent, child string) bool {
	rel, e := filepath.Rel(parent, child)
	return e == nil && (rel == "." || rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)))
}
func sourceState(ctx context.Context, a *engine.ArtifactDirectory, limit int64) (string, error) {
	values := map[string]any{}
	for _, name := range []string{"database.edb", "database.edb-wal"} {
		exists, e := a.Exists(name)
		if e != nil {
			return "", e
		}
		if !exists {
			if name == "database.edb" {
				return "", rejection("EDB_RECOVERY_SOURCE")
			}
			values[name] = []any{int64(0), hex.EncodeToString(sha256.New().Sum(nil))}
			continue
		}
		f, e := a.OpenReadFile(name)
		if e != nil {
			return "", e
		}
		st, e := f.Stat()
		if e != nil || st.Size() > limit {
			f.Close()
			return "", rejection("EDB_ARTIFACT_LIMIT")
		}
		h := sha256.New()
		n, e := io.Copy(h, io.LimitReader(artifactContextReader{ctx, f}, limit+1))
		ce := f.Close()
		if e == nil {
			e = ce
		}
		if e != nil {
			return "", engine.SafeError(e)
		}
		if n != st.Size() || n > limit {
			return "", rejection("EDB_ARTIFACT_LIMIT")
		}
		values[name] = []any{n, hex.EncodeToString(h.Sum(nil))}
	}
	return hash(values), nil
}

// PlanRestore is read-only. It never stops an active owner, guesses a missing
// source identity or writes into an existing destination.
func PlanRestore(ctx context.Context, reference VerifiedBackup, original, target string, policy ArtifactTrust) (out RestorePlan, retErr error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	var policyErr error
	policy, policyErr = normalizeTrust(policy)
	if policyErr != nil {
		return out, policyErr
	}
	if !reference.ID().Valid() || !reference.restoreTested || reference.digest != policy.ExpectedManifestSHA256 || reference.ID() != policy.ExpectedID {
		return out, rejection("EDB_RESTORE_REHEARSAL")
	}
	if !filepath.IsAbs(original) || filepath.Clean(original) != original || !filepath.IsAbs(target) || filepath.Clean(target) != target || pathWithin(original, target) || pathWithin(reference.path, target) {
		return out, rejection("EDB_UNSAFE_PATH")
	}
	if _, e := os.Lstat(target); e == nil {
		return out, rejection("EDB_TARGET_EXISTS")
	} else if !os.IsNotExist(e) {
		return out, engine.SafeError(e)
	}
	if _, _, e := VerifyBackup(ctx, reference.path, policy); e != nil {
		return out, e
	}
	source, e := engine.OpenArtifactDirectory(original)
	if e != nil {
		return out, e
	}
	defer func() {
		if e := source.Close(); retErr == nil {
			retErr = e
		}
	}()
	for _, name := range []string{"artifact.marker", "source.fenced", "restore.pending"} {
		present, e := source.Exists(name)
		if e != nil {
			return out, e
		}
		if present {
			return out, rejection("EDB_RECOVERY_SOURCE")
		}
	}
	state, e := sourceState(ctx, source, policy.MaxBytes)
	if e != nil {
		return out, e
	}
	metadata, e := source.Metadata(ctx)
	if e != nil {
		return out, e
	}
	if metadata.DatabaseID != reference.Source().DatabaseID {
		return out, rejection("EDB_RECOVERY_IDENTITY")
	}
	id, e := NewOperationID()
	if e != nil {
		return out, e
	}
	generation, e := NewStorageGenerationID()
	if e != nil {
		return out, e
	}
	if generation == metadata.GenerationID || generation == reference.Source().GenerationID {
		return out, rejection("EDB_RECOVERY_GENERATION")
	}
	out.data = restorePlanData{ID: id, Original: original, Target: target, Current: metadata, SourceBytes: state, Backup: reference.ID(), ManifestSHA256: reference.digest, Generation: generation, Contract: policy.Options.Manifest.Fingerprint()}
	out.reference = reference
	out.fingerprint = hash(out.data)
	return out, nil
}

// ApproveRestore records explicit application reconciliation and exclusion of all
// other writers. It is not IAM or proof that application revocation occurred.
func ApproveRestore(plan RestorePlan, ack RestoreAcknowledgement) (RestoreApproval, error) {
	if !plan.data.ID.Valid() || plan.fingerprint != hash(plan.data) || !ack.ReconciliationID.Valid() || !ack.OriginalWriterStopped || !ack.OtherWritersExcluded || !ack.ApplicationReconciled || !ack.AcceptSnapshotLoss {
		return RestoreApproval{}, rejection("EDB_RESTORE_APPROVAL")
	}
	return RestoreApproval{plan: plan.fingerprint, ack: ack}, nil
}
func copyArtifactMain(ctx context.Context, source string, target *engine.ArtifactDirectory, limit int64) (retErr error) {
	data, e := engine.OpenArtifactDirectory(source)
	if e != nil {
		return e
	}
	defer func() {
		if e := data.Close(); retErr == nil {
			retErr = e
		}
	}()
	input, e := data.OpenReadFile("database.edb")
	if e != nil {
		return e
	}
	defer func() {
		if e := input.Close(); retErr == nil {
			retErr = engine.SafeError(e)
		}
	}()
	output, e := target.CreateFile("database.edb")
	if e != nil {
		return e
	}
	n, e := io.Copy(output, io.LimitReader(artifactContextReader{ctx, input}, limit+1))
	if e == nil && n > limit {
		e = rejection("EDB_ARTIFACT_LIMIT")
	}
	if e == nil {
		e = output.Sync()
	}
	ce := output.Close()
	if e == nil {
		e = ce
	}
	if e != nil {
		return engine.SafeError(e)
	}
	return target.Sync()
}

// RestoreToNewPath never activates an unfenced copy. Recovery acknowledgement is
// explicit; absolute deadlines/IDs remain, generation changes before writable Ready.
func RestoreToNewPath(ctx context.Context, plan RestorePlan, approval RestoreApproval, policy ArtifactTrust) (*Database, RestoreResult, error) {
	return restoreToNewPath(ctx, plan, approval, policy, nil)
}
func restoreToNewPath(ctx context.Context, plan RestorePlan, approval RestoreApproval, policy ArtifactTrust, fault func(string) error) (database *Database, result RestoreResult, retErr error) {
	result = RestoreResult{Plan: plan.ID(), Generation: plan.Generation(), State: "NotApplied"}
	if !plan.ID().Valid() || plan.fingerprint != hash(plan.data) || approval.plan != plan.fingerprint || !approval.ack.ReconciliationID.Valid() || policy.ExpectedID != plan.data.Backup || policy.ExpectedManifestSHA256 != plan.data.ManifestSHA256 || policy.Options.Manifest.Fingerprint() != plan.data.Contract {
		return nil, result, rejection("EDB_RESTORE_APPROVAL")
	}
	policy, e := normalizeTrust(policy)
	if e != nil {
		return nil, result, e
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	source, e := engine.OpenArtifactDirectory(plan.data.Original)
	if e != nil {
		return nil, result, e
	}
	adopted := false
	defer func() {
		if !adopted {
			if e := source.Close(); e != nil {
				database = nil
				retErr = e
			}
		}
	}()
	for _, name := range []string{"artifact.marker", "source.fenced", "restore.pending"} {
		present, e := source.Exists(name)
		if e != nil {
			return nil, result, e
		}
		if present {
			return nil, result, rejection("EDB_RECOVERY_SOURCE")
		}
	}
	state, e := sourceState(ctx, source, policy.MaxBytes)
	if e != nil {
		return nil, result, e
	}
	current, e := source.Metadata(ctx)
	if e != nil {
		return nil, result, e
	}
	if current != plan.data.Current || state != plan.data.SourceBytes {
		return nil, result, rejection("EDB_RESTORE_PLAN_STALE")
	}
	if _, _, e = VerifyBackup(ctx, plan.reference.path, policy); e != nil {
		return nil, result, e
	}
	result.State = "SourceValidated"
	stage := filepath.Join(filepath.Dir(plan.data.Target), ".edb-restore-"+plan.ID().String()+".incomplete")
	target, e := engine.CreateArtifactDirectory(stage)
	if e != nil {
		return nil, result, e
	}
	closed := false
	defer func() {
		if !closed {
			if e := target.Close(); e != nil {
				database = nil
				retErr = e
			}
		}
	}()
	free, e := target.AvailableBytes()
	if e != nil {
		return nil, result, e
	}
	if free < uint64(plan.reference.manifest.Bytes)+(16<<20) {
		return nil, result, rejection("EDB_DISK_PRESSURE")
	}
	marker := engine.RecoveryMarker{Version: 1, Kind: "new-path", SourcePath: plan.data.Original, TargetPath: plan.data.Target, Plan: plan.ID().String(), Artifact: plan.data.Backup.String(), Approval: approval.ack.ReconciliationID.String(), DatabaseID: plan.data.Current.DatabaseID, SourceGeneration: plan.data.Current.GenerationID, TargetGeneration: plan.Generation()}
	if e = target.WriteRecoveryMarker("restore.pending", marker); e != nil {
		return nil, result, e
	}
	if e = copyArtifactMain(ctx, filepath.Join(plan.reference.path, "snapshot"), target, policy.MaxBytes); e != nil {
		return nil, result, e
	}
	if e = target.Close(); e != nil {
		return nil, result, e
	}
	closed = true
	result.State = "CopiedPending"
	metadata, e := engine.PrepareRestore(ctx, stage, plan.Generation())
	if e != nil {
		return nil, result, e
	}
	if metadata.DatabaseID != plan.reference.Source().DatabaseID || metadata.GenerationID != plan.Generation() {
		return nil, result, rejection("EDB_RECOVERY_IDENTITY")
	}
	result.State = "GenerationPrepared"
	candidate, e := openCaptured(ctx, stage, policy.Options)
	if e != nil {
		return nil, result, e
	}
	verified, verifyErr := candidate.Verify(ctx, FullVerify, policy.MaxRecords)
	ce := candidate.Close(ctx)
	if verifyErr != nil {
		return nil, result, verifyErr
	}
	if ce != nil {
		return nil, result, ce
	}
	if !verified.Passed {
		return nil, result, rejection("EDB_ARTIFACT_VERIFY")
	}
	result.State = "StagedVerified"
	target, e = engine.OpenArtifactDirectory(stage)
	if e != nil {
		return nil, result, e
	}
	closed = false
	if e = target.WriteRecoveryMarker("recovery.ready", marker); e != nil {
		return nil, result, e
	}
	raw, err := json.Marshal(plan.data)
	if err != nil || len(raw) > 16384 {
		return nil, result, rejection("EDB_RECOVERY_PLAN")
	}
	if e = writeArtifactFile(source, "restore-"+plan.ID().String()+".json", raw); e != nil {
		return nil, result, e
	}
	if e = source.WriteRecoveryMarker("source.fenced", marker); e != nil {
		return nil, result, e
	}
	result.SourceFenced = true
	result.State = "StagedSourceFenced"
	if fault != nil {
		if e = fault("source-fenced-before-publication"); e != nil {
			return nil, result, e
		}
	}
	if e = target.CompleteRestore(); e != nil {
		return nil, result, e
	}
	if e = target.Close(); e != nil {
		return nil, result, e
	}
	closed = true
	published, e := engine.PublishArtifact(stage, plan.data.Target)
	result.Published = published
	if e != nil {
		if published {
			result.State = "PublicationUnknown"
		}
		return nil, result, e
	}
	result.State = "PublishedActivationPending"
	if fault != nil {
		if e = fault("published-before-activation"); e != nil {
			return nil, result, e
		}
	}
	database, e = Open(engine.RecoveryContext(ctx, source), plan.data.Target, policy.Options)
	if e != nil {
		return nil, result, e
	}
	adopted = true
	result.State = "Ready"
	result.Activated = true
	return database, result, nil
}

// LoadRestorePlan reconstructs the exact source-fenced plan after restart. The
// application must resupply the trusted rehearsed artifact and persisted approval.
func LoadRestorePlan(ctx context.Context, sourcePath string, proof VerifiedBackup, t ArtifactTrust) (out RestorePlan, retErr error) {
	if !proof.restoreTested || proof.ID() != t.ExpectedID || proof.digest != t.ExpectedManifestSHA256 {
		return out, rejection("EDB_RESTORE_REHEARSAL")
	}
	if _, _, e := VerifyBackup(ctx, proof.path, t); e != nil {
		return out, e
	}
	a, e := engine.OpenArtifactDirectory(sourcePath)
	if e != nil {
		return out, e
	}
	defer func() {
		if e := a.Close(); retErr == nil {
			retErr = e
		}
	}()
	marker, present, e := a.RecoveryMarker("source.fenced")
	if e != nil {
		return out, e
	}
	if !present || marker.Kind != "new-path" || marker.SourcePath != sourcePath || marker.Artifact != t.ExpectedID.String() {
		return out, rejection("EDB_RECOVERY_PLAN")
	}
	raw, e := a.ReadFile("restore-"+marker.Plan+".json", 16384)
	if e != nil {
		return out, e
	}
	if e = decodePortable(raw, &out.data); e != nil {
		return out, e
	}
	p := out.data
	if p.ID.String() != marker.Plan || p.Original != sourcePath || p.Target != marker.TargetPath || p.Current.DatabaseID != marker.DatabaseID || p.Current.GenerationID != marker.SourceGeneration || p.Generation != marker.TargetGeneration || p.Backup != t.ExpectedID || p.ManifestSHA256 != t.ExpectedManifestSHA256 || p.Contract != t.Options.Manifest.Fingerprint() || len(p.SourceBytes) != 64 {
		return RestorePlan{}, rejection("EDB_RECOVERY_PLAN")
	}
	out.reference = proof
	out.fingerprint = hash(p)
	return out, nil
}

// ReconcileRestore is explicit completion of an already source-fenced exact plan,
// including publication with unknown acknowledgement. No source revival or replay.
func ReconcileRestore(ctx context.Context, plan RestorePlan, approval RestoreApproval, t ArtifactTrust) (database *Database, result RestoreResult, retErr error) {
	result = RestoreResult{Plan: plan.ID(), Generation: plan.Generation(), State: "ReconciliationPending"}
	if !plan.ID().Valid() || plan.fingerprint != hash(plan.data) || approval.plan != plan.fingerprint || !approval.ack.ReconciliationID.Valid() || t.ExpectedID != plan.data.Backup || t.ExpectedManifestSHA256 != plan.data.ManifestSHA256 || t.Options.Manifest.Fingerprint() != plan.data.Contract {
		return nil, result, rejection("EDB_RESTORE_APPROVAL")
	}
	t, e := normalizeTrust(t)
	if e != nil {
		return nil, result, e
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	source, e := engine.OpenArtifactDirectory(plan.data.Original)
	if e != nil {
		return nil, result, e
	}
	defer func() {
		if e := source.Close(); retErr == nil {
			retErr = e
		}
	}()
	marker, exists, e := source.RecoveryMarker("source.fenced")
	if e != nil {
		return nil, result, e
	}
	expected := engine.RecoveryMarker{Version: 1, Kind: "new-path", SourcePath: plan.data.Original, TargetPath: plan.data.Target, Plan: plan.ID().String(), Artifact: plan.data.Backup.String(), Approval: approval.ack.ReconciliationID.String(), DatabaseID: plan.data.Current.DatabaseID, SourceGeneration: plan.data.Current.GenerationID, TargetGeneration: plan.Generation()}
	if !exists || marker != expected {
		return nil, result, rejection("EDB_RECOVERY_RECONCILIATION")
	}
	result.SourceFenced = true
	state, e := sourceState(ctx, source, t.MaxBytes)
	if e != nil {
		return nil, result, e
	}
	if state != plan.data.SourceBytes {
		return nil, result, rejection("EDB_RESTORE_PLAN_STALE")
	}
	if _, _, e = VerifyBackup(ctx, plan.reference.path, t); e != nil {
		return nil, result, e
	}
	stage := filepath.Join(filepath.Dir(plan.data.Target), ".edb-restore-"+plan.ID().String()+".incomplete")
	path := stage
	if _, e = os.Lstat(plan.data.Target); e == nil {
		path = plan.data.Target
		result.Published = true
	} else if !os.IsNotExist(e) {
		return nil, result, engine.SafeError(e)
	}
	target, e := engine.OpenArtifactDirectory(path)
	if e != nil {
		return nil, result, e
	}
	defer target.Close()
	ready, present, e := target.RecoveryMarker("recovery.ready")
	if e != nil {
		return nil, result, e
	}
	if !present || ready != marker {
		return nil, result, rejection("EDB_RECOVERY_MARKER")
	}
	candidate, e := openCapturedOwned(ctx, "", t.Options, target)
	if e != nil {
		return nil, result, e
	}
	meta := candidate.Metadata()
	report, ve := candidate.Verify(ctx, FullVerify, t.MaxRecords)
	ce := candidate.Close(ctx)
	if ve != nil {
		return nil, result, ve
	}
	if ce != nil {
		return nil, result, ce
	}
	if !report.Passed || meta.DatabaseID != marker.DatabaseID || meta.GenerationID != marker.TargetGeneration {
		return nil, result, rejection("EDB_RECOVERY_GENERATION")
	}
	pending, present, e := target.RecoveryMarker("restore.pending")
	if e != nil {
		return nil, result, e
	}
	if present {
		if pending != marker {
			return nil, result, rejection("EDB_RECOVERY_MARKER")
		}
		if e = target.CompleteRestore(); e != nil {
			return nil, result, e
		}
	}
	if e = target.Close(); e != nil {
		return nil, result, e
	}
	if !result.Published {
		result.Published, e = engine.PublishArtifact(stage, plan.data.Target)
		if e != nil {
			return nil, result, e
		}
	} else if e = engine.SyncArtifactParent(plan.data.Target); e != nil {
		return nil, result, e
	}
	database, e = Open(engine.RecoveryContext(ctx, source), plan.data.Target, t.Options)
	if e != nil {
		return nil, result, e
	}
	result.State = "Ready"
	result.Activated = true
	return database, result, nil
}
