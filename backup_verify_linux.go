package ioedb

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	engine "github.com/dshkandevich/io-goedb/internal/sqlite"
	"io"
	"path/filepath"
	"time"
)

// ArtifactTrust supplies caller-trusted identity/digest and actual application
// contract. A digest stored beside untrusted data is not an authenticity policy.
type ArtifactTrust struct {
	ExpectedID             BackupID
	ExpectedManifestSHA256 string
	AllowOrdinaryCleartext bool
	Options                Options
	MaxBytes               int64
	MaxRecords             int
}
type BackupVerification struct {
	ID      BackupID
	State   ArtifactState
	Passed  bool
	Source  Metadata
	Records int
	Checks  []CheckResult
}

// VerifiedBackup cannot be forged through exported fields. Every later use still
// revalidates the bytes/trust, rather than trusting a stale path or an old boolean.
type VerifiedBackup struct {
	path, digest  string
	manifest      BackupManifest
	restoreTested bool
	rehearsal     OperationID
}

func (v VerifiedBackup) ID() BackupID        { return v.manifest.ID }
func (v VerifiedBackup) Source() Metadata    { return v.manifest.Source }
func (v VerifiedBackup) RestoreTested() bool { return v.restoreTested }
func (VerifiedBackup) String() string        { return "VerifiedBackup[immutable reference]" }
func (v VerifiedBackup) GoString() string    { return v.String() }
func normalizeTrust(p ArtifactTrust) (ArtifactTrust, error) {
	if !p.ExpectedID.Valid() || !p.AllowOrdinaryCleartext {
		return p, rejection("EDB_ARTIFACT_TRUST")
	}
	digest, e := hex.DecodeString(p.ExpectedManifestSHA256)
	if e != nil || len(digest) != 32 || hex.EncodeToString(digest) != p.ExpectedManifestSHA256 {
		return p, rejection("EDB_ARTIFACT_TRUST")
	}
	if p.MaxBytes == 0 {
		p.MaxBytes = 1 << 30
	}
	if p.MaxRecords == 0 {
		p.MaxRecords = 100000
	}
	if p.MaxBytes < 4096 || p.MaxBytes > 1<<40 || p.MaxRecords < 1 || p.MaxRecords > 100000 {
		return p, rejection("EDB_ARTIFACT_LIMIT")
	}
	return p, nil
}
func readArtifactManifest(a *engine.ArtifactDirectory, p ArtifactTrust) (BackupManifest, []byte, error) {
	var m BackupManifest
	raw, e := a.ReadFile("manifest.json", 1<<20)
	if e != nil {
		return m, nil, e
	}
	digest := sha256.Sum256(raw)
	if hex.EncodeToString(digest[:]) != p.ExpectedManifestSHA256 {
		return m, nil, rejection("EDB_ARTIFACT_TRUST")
	}
	shape := json.NewDecoder(bytes.NewReader(raw))
	shape.UseNumber()
	if _, e := parseJSON(shape, 0); e != nil {
		return m, nil, rejection("EDB_ARTIFACT_MANIFEST")
	}
	if _, e := shape.Token(); e != io.EOF {
		return m, nil, rejection("EDB_ARTIFACT_MANIFEST")
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&m) != nil {
		return m, nil, rejection("EDB_ARTIFACT_MANIFEST")
	}
	var extra any
	if decoder.Decode(&extra) != io.EOF {
		return m, nil, rejection("EDB_ARTIFACT_MANIFEST")
	}
	if m.Version != 1 || m.ID != p.ExpectedID || !m.Complete || m.Kind != "ioedb-physical" || (m.Method != "native-online" && m.Method != "native-quiesced") || m.OrdinaryDataPolicy != "private-local-cleartext" || m.Bytes < 4096 || m.Bytes > p.MaxBytes || m.CatalogFingerprint == "" || !m.Source.DatabaseID.Valid() || !m.Source.GenerationID.Valid() || m.StartedAt.IsZero() || m.CompletedAt.Before(m.StartedAt) || !descriptionOK(m.Description) || len(m.Contracts) > 1024 || len(m.RequiredKeys) > 64 {
		return m, nil, rejection("EDB_ARTIFACT_MANIFEST")
	}
	return m, raw, nil
}

// VerifyBackup is local read-only verification, including actual records and
// applicable historical-key authentication. It never restores or repairs anything.
func VerifyBackup(ctx context.Context, path string, policy ArtifactTrust) (proof VerifiedBackup, report BackupVerification, retErr error) {
	policy, e := normalizeTrust(policy)
	if e != nil {
		return proof, report, e
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	bundle, e := engine.OpenArtifactDirectory(path)
	if e != nil {
		return proof, report, e
	}
	defer func() {
		if e := bundle.Close(); e != nil {
			proof = VerifiedBackup{}
			report.Passed = false
			retErr = e
		}
	}()
	m, _, e := readArtifactManifest(bundle, policy)
	if e != nil {
		return proof, report, e
	}
	report.ID = m.ID
	report.State = Captured
	report.Source = m.Source
	report.Checks = append(report.Checks, CheckResult{"TrustManifest", "PASS", "trusted expected digest/identity and supported complete kind"})
	data, e := engine.OpenArtifactDirectory(filepath.Join(path, "snapshot"))
	if e != nil {
		return proof, report, e
	}
	digest, size, e := digestFile(ctx, data, "database.edb", policy.MaxBytes)
	if ce := data.Close(); e == nil {
		e = ce
	}
	if e != nil {
		return proof, report, e
	}
	if digest != m.DataSHA256 || size != m.Bytes {
		return proof, report, rejection("EDB_ARTIFACT_DIGEST")
	}
	report.Checks = append(report.Checks, CheckResult{"DataDigest", "PASS", "exact standalone file size/SHA256"})
	snapshot, e := openCaptured(ctx, filepath.Join(path, "snapshot"), policy.Options)
	if e != nil {
		return proof, report, e
	}
	defer func() {
		if snapshot != nil {
			if e := snapshot.Close(context.Background()); e != nil {
				proof = VerifiedBackup{}
				report.Passed = false
				retErr = e
			}
		}
	}()
	if snapshot.Metadata() != m.Source || hash(snapshot.catalog) != m.CatalogFingerprint || hash(artifactContracts(snapshot.catalog)) != hash(m.Contracts) {
		return proof, report, rejection("EDB_ARTIFACT_CONTRACT")
	}
	actual, e := snapshot.Verify(ctx, FullVerify, policy.MaxRecords)
	report.Checks = append(report.Checks, actual.Checks...)
	report.Records = actual.Records
	if e != nil {
		return proof, report, e
	}
	if !actual.Passed {
		return proof, report, rejection("EDB_ARTIFACT_VERIFY")
	}
	usage, e := snapshot.KeyUsage(ctx, policy.MaxRecords)
	if e != nil {
		return proof, report, e
	}
	var keys []KeyID
	for _, u := range usage.Keys {
		keys = append(keys, u.Key)
	}
	if hash(keys) != hash(m.RequiredKeys) {
		return proof, report, rejection("EDB_ARTIFACT_CONTRACT")
	}
	if e = snapshot.Close(ctx); e != nil {
		return proof, report, e
	}
	snapshot = nil
	proof = VerifiedBackup{path: path, digest: policy.ExpectedManifestSHA256, manifest: m}
	report.Passed = true
	report.State = Verified
	return proof, report, nil
}

// RehearseBackup copies a trusted immutable artifact into a new private workspace,
// then checks its actual rows/contract read-only. This is not writable activation.
// Workspace is retained evidence; caller may remove only this task-owned copy.
func RehearseBackup(ctx context.Context, reference VerifiedBackup, workspace string, policy ArtifactTrust) (proof VerifiedBackup, report BackupVerification, retErr error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if !reference.ID().Valid() || reference.path == workspace || !filepath.IsAbs(workspace) || filepath.Clean(workspace) != workspace {
		return VerifiedBackup{}, report, rejection("EDB_ARTIFACT_TRUST")
	}
	if policy.ExpectedID != reference.ID() || policy.ExpectedManifestSHA256 != reference.digest {
		return VerifiedBackup{}, report, rejection("EDB_ARTIFACT_TRUST")
	}
	verified, _, e := VerifyBackup(ctx, reference.path, policy)
	if e != nil {
		return VerifiedBackup{}, report, e
	}
	policy, e = normalizeTrust(policy)
	if e != nil {
		return VerifiedBackup{}, report, e
	}
	source, e := engine.OpenArtifactDirectory(reference.path)
	if e != nil {
		return VerifiedBackup{}, report, e
	}
	defer func() {
		if e := source.Close(); e != nil {
			proof = VerifiedBackup{}
			report.Passed = false
			retErr = e
		}
	}()
	_, manifestRaw, e := readArtifactManifest(source, policy)
	if e != nil {
		return VerifiedBackup{}, report, e
	}
	target, e := engine.CreateArtifactDirectory(workspace)
	if e != nil {
		return VerifiedBackup{}, report, e
	}
	snapshotPath := filepath.Join(workspace, "snapshot")
	targetData, e := engine.CreateArtifactDirectory(snapshotPath)
	if e != nil {
		target.Close()
		return VerifiedBackup{}, report, e
	}
	sourceData, e := engine.OpenArtifactDirectory(filepath.Join(reference.path, "snapshot"))
	if e != nil {
		targetData.Close()
		target.Close()
		return VerifiedBackup{}, report, e
	}
	input, e := sourceData.OpenReadFile("database.edb")
	if e != nil {
		sourceData.Close()
		targetData.Close()
		target.Close()
		return VerifiedBackup{}, report, e
	}
	output, e := targetData.CreateFile("database.edb")
	if e == nil {
		_, e = io.Copy(output, io.LimitReader(artifactContextReader{ctx, input}, policy.MaxBytes+1))
		if e == nil {
			e = output.Sync()
		}
		ce := output.Close()
		if e == nil {
			e = ce
		}
	}
	ce := input.Close()
	if e == nil {
		e = ce
	}
	ce = sourceData.Close()
	if e == nil {
		e = ce
	}
	ce = targetData.Sync()
	if e == nil {
		e = ce
	}
	ce = targetData.Close()
	if e == nil {
		e = ce
	}
	if e == nil {
		e = engine.MarkSnapshot(snapshotPath, reference.ID().String())
	}
	if e != nil {
		target.Close()
		return VerifiedBackup{}, report, engine.SafeError(e)
	}
	f, e := target.CreateFile("manifest.json")
	if e == nil {
		_, e = f.Write(manifestRaw)
		if e == nil {
			e = f.Sync()
		}
		ce := f.Close()
		if e == nil {
			e = ce
		}
	}
	if e == nil {
		e = target.Sync()
	}
	ce = target.Close()
	if e == nil {
		e = ce
	}
	if e != nil {
		return VerifiedBackup{}, report, engine.SafeError(e)
	}
	_, report, e = VerifyBackup(ctx, workspace, policy)
	if e != nil {
		return VerifiedBackup{}, report, e
	}
	verified.restoreTested = true
	verified.rehearsal, e = NewOperationID()
	if e != nil {
		return VerifiedBackup{}, report, e
	}
	report.State = RestoreTested
	return verified, report, nil
}

type artifactContextReader struct {
	ctx    context.Context
	source io.Reader
}

func (r artifactContextReader) Read(p []byte) (int, error) {
	if e := r.ctx.Err(); e != nil {
		return 0, e
	}
	return r.source.Read(p)
}
