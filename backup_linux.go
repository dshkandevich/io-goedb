package ioedb

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	engine "github.com/dshkandevich/io-goedb/internal/sqlite"
	"io"
	"os"
	"path/filepath"
	"sort"
	"time"
)

// ArtifactState is separate from transaction outcome. A published-unknown result
// must be reconciled by exact BackupID; never replay or overwrite blindly.
type ArtifactState string

const (
	Captured           ArtifactState = "Captured"
	Verified           ArtifactState = "Verified"
	RestoreTested      ArtifactState = "RestoreTested"
	PublicationUnknown ArtifactState = "PublicationUnknown"
)

type BackupOptions struct {
	Description                      string
	Quiesced, AllowOrdinaryCleartext bool
	MaxBytes                         int64
	MaxRecords                       int
	Timeout                          time.Duration
}
type BackupResult struct {
	ID             BackupID
	State          ArtifactState
	ManifestSHA256 string
	Bytes          int64
	Published      bool
}
type ArtifactContract struct {
	Namespace         NamespaceID
	Collection        CollectionID
	Schema            SchemaID
	Version           uint32
	Fingerprint       string
	Indexes           []IndexID
	Codecs            []string
	ProtectionFormats []uint32
}
type BackupManifest struct {
	Contracts              []ArtifactContract
	Version                uint32
	ID                     BackupID
	Kind, Method           string
	Complete               bool
	Source                 Metadata
	CatalogFingerprint     string
	RequiredKeys           []KeyID
	StartedAt, CompletedAt time.Time
	Bytes                  int64
	DataSHA256             string
	Description            string
	OrdinaryDataPolicy     string
}

func normalizeBackup(o BackupOptions) (BackupOptions, error) {
	if o.MaxBytes == 0 {
		o.MaxBytes = 1 << 30
	}
	if o.MaxRecords == 0 {
		o.MaxRecords = 100000
	}
	if o.Timeout == 0 {
		o.Timeout = 10 * time.Second
	}
	if !o.AllowOrdinaryCleartext || !descriptionOK(o.Description) || o.MaxBytes < 4096 || o.MaxBytes > 1<<40 || o.MaxRecords < 1 || o.MaxRecords > 100000 || o.Timeout < time.Millisecond || o.Timeout > time.Minute {
		return o, rejection("EDB_BACKUP_POLICY")
	}
	return o, nil
}
func (d *Database) artifactOptions() Options {
	m := Manifest{}
	for _, c := range d.catalog {
		m.collections = append(m.collections, c.Def)
	}
	resources := d.resources
	resources.Profile = "Custom"
	return Options{Manifest: m, Registry: d.registry, KeyProvider: d.keys.provider, Clock: d.clock.source, MaxClockSkew: d.clock.maxSkew, Resources: resources, Readers: 1, Comparison: Strict}
}

func openCaptured(ctx context.Context, path string, o Options) (*Database, error) {
	return openCapturedOwned(ctx, path, o, nil)
}
func openCapturedOwned(ctx context.Context, path string, o Options, owned *engine.ArtifactDirectory) (*Database, error) {
	o, e := normalizeOptions(o)
	if e != nil {
		return nil, e
	}
	o.Cleanup = CleanupOptions{}
	m, e := Compose(o.Manifest)
	if e != nil {
		return nil, e
	}
	o.Manifest = m
	var eng *engine.DB
	if owned == nil {
		eng, e = engine.OpenSnapshot(ctx, path, o.engineOptions())
	} else {
		eng, e = engine.OpenOwnedSnapshot(ctx, owned, o.engineOptions())
	}
	if e != nil {
		return nil, e
	}
	d := &Database{engine: eng, registry: o.Registry, resources: o.Resources, readers: 1}
	source := o.Clock
	if source == nil {
		source = systemClock{time.Now()}
	}
	if o.MaxClockSkew == 0 {
		o.MaxClockSkew = time.Second
	}
	d.clock = clockState{source: source, explicit: o.Clock != nil, maxSkew: o.MaxClockSkew}
	if e = bindCatalog(ctx, d, m, o.Comparison); e == nil {
		e = d.initKeys(ctx, o.KeyProvider)
	}
	if e != nil {
		cleanup, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		if ce := eng.Close(cleanup); ce != nil {
			return nil, ce
		}
		return nil, e
	}
	return d, nil
}
func digestFile(ctx context.Context, a *engine.ArtifactDirectory, name string, limit int64) (string, int64, error) {
	f, e := a.OpenReadFile(name)
	if e != nil {
		return "", 0, e
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil || st.Size() < 1 || st.Size() > limit {
		return "", 0, rejection("EDB_ARTIFACT_LIMIT")
	}
	h := sha256.New()
	n, e := io.Copy(h, io.LimitReader(artifactContextReader{ctx, f}, limit+1))
	if e != nil {
		return "", 0, engine.SafeError(e)
	}
	if n != st.Size() || n > limit {
		return "", 0, rejection("EDB_ARTIFACT_LIMIT")
	}
	return hex.EncodeToString(h.Sum(nil)), n, nil
}

// Backup captures one complete native snapshot, verifies it read-only and publishes
// a private immutable bundle by no-replace rename. Ordinary data is not encrypted;
// explicit local cleartext policy is required even when protected fields exist.
func (d *Database) Backup(ctx context.Context, target string, o BackupOptions) (out BackupResult, retErr error) {
	if e := rejectReentry(ctx, d); e != nil {
		return out, e
	}
	o, e := normalizeBackup(o)
	if e != nil {
		return out, e
	}
	if !filepath.IsAbs(target) || filepath.Clean(target) != target || target == "/" {
		return out, rejection("EDB_UNSAFE_PATH")
	}
	if _, e := os.Lstat(target); e == nil {
		return out, rejection("EDB_TARGET_EXISTS")
	} else if !os.IsNotExist(e) {
		return out, engine.SafeError(e)
	}
	ctx, cancel := context.WithTimeout(ctx, o.Timeout)
	defer cancel()
	unlock, e := d.writerKeyPolicy(ctx)
	if e != nil {
		return out, e
	}
	defer unlock()
	out.ID, e = NewBackupID()
	if e != nil {
		return out, e
	}
	stage := filepath.Join(filepath.Dir(target), ".edb-"+out.ID.String()+".incomplete")
	bundle, e := engine.CreateArtifactDirectory(stage)
	if e != nil {
		return out, e
	}
	defer func() {
		if e := bundle.Close(); e != nil {
			if out.Published {
				out.State = PublicationUnknown
			}
			retErr = e
		}
	}()
	manifest := BackupManifest{Version: 1, ID: out.ID, Kind: "ioedb-physical", Method: "native-online", Complete: true, StartedAt: time.Now().UTC(), Description: o.Description, OrdinaryDataPolicy: "private-local-cleartext"}
	capture := func(sc context.Context) error {
		var e error
		manifest.Source, e = d.engine.SnapshotBudget(sc, filepath.Join(stage, "snapshot"), o.MaxBytes)
		return e
	}
	if o.Quiesced {
		manifest.Method = "native-quiesced"
		e = d.engine.Exclusive(ctx, capture)
	} else {
		e = capture(ctx)
	}
	if e != nil {
		return out, e
	}
	out.State = Captured
	snapshotPath := filepath.Join(stage, "snapshot")
	captured, e := openCaptured(ctx, snapshotPath, d.artifactOptions())
	if e != nil {
		return out, e
	}
	report, verifyErr := captured.Verify(ctx, FullVerify, o.MaxRecords)
	if verifyErr != nil || !report.Passed {
		captured.Close(context.Background())
		if verifyErr != nil {
			return out, verifyErr
		}
		return out, rejection("EDB_ARTIFACT_VERIFY")
	}
	manifest.CatalogFingerprint = hash(captured.catalog)
	manifest.Contracts = artifactContracts(captured.catalog)
	uses, e := captured.KeyUsage(ctx, o.MaxRecords)
	if e == nil {
		for _, u := range uses.Keys {
			manifest.RequiredKeys = append(manifest.RequiredKeys, u.Key)
		}
	}
	if ce := captured.Close(ctx); ce != nil {
		return out, ce
	}
	if e != nil {
		return out, e
	}
	data, e := engine.OpenArtifactDirectory(snapshotPath)
	if e != nil {
		return out, e
	}
	manifest.DataSHA256, manifest.Bytes, e = digestFile(ctx, data, "database.edb", o.MaxBytes)
	if ce := data.Close(); e == nil {
		e = ce
	}
	if e != nil {
		return out, e
	}
	manifest.CompletedAt = time.Now().UTC()
	if e = engine.MarkSnapshot(snapshotPath, out.ID.String()); e != nil {
		return out, e
	}
	raw, e := json.Marshal(manifest)
	if e != nil {
		return out, rejection("EDB_ARTIFACT_MANIFEST")
	}
	if len(raw) > 1<<20 {
		return out, rejection("EDB_ARTIFACT_LIMIT")
	}
	shape := json.NewDecoder(bytes.NewReader(raw))
	shape.UseNumber()
	if _, e := parseJSON(shape, 0); e != nil {
		return out, rejection("EDB_ARTIFACT_LIMIT")
	}
	f, e := bundle.CreateFile("manifest.json")
	if e != nil {
		return out, e
	}
	if _, e = f.Write(raw); e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e == nil {
		e = ce
	}
	if e != nil {
		return out, engine.SafeError(e)
	}
	readback, e := bundle.ReadFile("manifest.json", 1<<20)
	if e != nil || string(readback) != string(raw) {
		return out, rejection("EDB_ARTIFACT_MANIFEST")
	}
	if e = bundle.Sync(); e != nil {
		return out, e
	}
	sum := sha256.Sum256(raw)
	out.ManifestSHA256 = hex.EncodeToString(sum[:])
	out.Bytes = manifest.Bytes
	out.State = Verified
	if e = ctx.Err(); e != nil {
		return out, e
	}
	published, e := engine.PublishArtifactBoundary(stage, target, func() error {
		if d.backupFault != nil {
			return d.backupFault("after-rename-before-parent-sync")
		}
		return nil
	})
	out.Published = published
	if e != nil {
		if published {
			out.State = PublicationUnknown
			return out, rejection("EDB_BACKUP_PUBLICATION_UNKNOWN")
		}
		return out, e
	}
	return out, nil
}

func artifactContracts(catalog map[string]catalogCollection) []ArtifactContract {
	var contracts []ArtifactContract
	for _, b := range catalog {
		contract := ArtifactContract{Namespace: b.NamespaceID, Collection: b.ID, Schema: b.SchemaID, Version: b.Def.Schema.Version, Fingerprint: b.Fingerprint}
		for _, x := range b.Indexes {
			contract.Indexes = append(contract.Indexes, x.ID)
		}
		sort.Slice(contract.Indexes, func(i, j int) bool { return contract.Indexes[i].String() < contract.Indexes[j].String() })
		var collect func([]fieldDescriptor)
		collect = func(fields []fieldDescriptor) {
			for _, f := range fields {
				if f.Kind == "custom" {
					contract.Codecs = append(contract.Codecs, runtimeKey(f.Codec, f.CodecVersion))
				}
				if f.Kind == "protected" {
					contract.ProtectionFormats = append(contract.ProtectionFormats, f.Protection.Version)
					collect([]fieldDescriptor{f.Protection.Logical})
				}
				collect(f.Children)
			}
		}
		collect(b.Def.Schema.Fields)
		sort.Strings(contract.Codecs)
		contracts = append(contracts, contract)
	}
	sort.Slice(contracts, func(i, j int) bool {
		return contracts[i].Collection.String() < contracts[j].Collection.String()
	})
	return contracts
}
