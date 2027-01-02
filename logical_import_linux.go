package ioedb

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"sync/atomic"
	"time"

	engine "github.com/dshkandevich/io-goedb/internal/sqlite"
	"github.com/ncruces/go-sqlite3"
)

// ImportOptions makes independent-clone identity mapping and reseal explicit.
// Reprovision is trusted application code invoked before SQLite writer admission;
// it receives only the declared redacted wire DTO, never decrypted protected data.
type ImportOptions struct {
	Trust                ExportTrust
	RecordIdentity       string // Preserve or Generate; new database/catalog identities always
	AllowProtectedReseal bool
	Reprovision          func(context.Context, ImportPreparation, PortableRecord) (any, error)
}
type ImportResult struct {
	ID            OperationID
	State         string
	Published     bool
	DatabaseID    DatabaseID
	RecordMapping map[string]RecordID
}

func initializeRecoveryCatalog(c *sqlite3.Conn, contracts []catalogCollection) error {
	for _, q := range []string{namespaceDDL, collectionDDL, schemaDDL, fieldDDL, indexDDL} {
		if e := c.Exec(q); e != nil {
			return e
		}
	}
	namespaces := map[string]NamespaceID{}
	for _, b := range contracts {
		if previous, ok := namespaces[b.Def.Namespace]; ok {
			if previous != b.NamespaceID {
				return rejection("EDB_EXPORT_MANIFEST")
			}
		} else {
			namespaces[b.Def.Namespace] = b.NamespaceID
			if e := execBound(c, "INSERT INTO _ioedb_namespaces VALUES(?,?,?)", b.NamespaceID[:], b.Def.Namespace, b.Def.NamespaceDescription); e != nil {
				return e
			}
		}
		if e := execBound(c, "INSERT INTO _ioedb_collections VALUES(?,?,?,?,?,?)", b.ID[:], b.NamespaceID[:], b.Def.Name, b.Physical, b.SchemaID[:], b.Def.Description); e != nil {
			return e
		}
		raw, e := json.Marshal(b.Def.Schema)
		if e != nil {
			return rejection("EDB_EXPORT_MANIFEST")
		}
		if e = execBound(c, "INSERT INTO _ioedb_schemas VALUES(?,?,?,?,?)", b.SchemaID[:], b.ID[:], int64(b.Def.Schema.Version), string(raw), b.Fingerprint); e != nil {
			return e
		}
		if e = visitFields(b.Def.Schema.Fields, func(f fieldDescriptor) error {
			id := b.Fields[f.Path]
			return execBound(c, "INSERT INTO _ioedb_fields VALUES(?,?,?,?)", id[:], b.SchemaID[:], f.Path, f.Description)
		}); e != nil {
			return e
		}
		if e = c.Exec(recordDDL(b.Physical)); e != nil {
			return e
		}
		if b.Def.Schema.TTL.Mode != "Disabled" {
			if e = c.Exec(ttlIndexDDL(b.Physical)); e != nil {
				return e
			}
		}
		for _, x := range b.Indexes {
			q, e := indexSQL(x.Physical, b.Physical, x.Spec, b.Def.Schema.Fields)
			if e != nil {
				return e
			}
			if e = c.Exec(q); e != nil {
				return e
			}
			raw, _ := json.Marshal(x.Spec)
			if e = execBound(c, "INSERT INTO _ioedb_indexes VALUES(?,?,?,?,?)", x.ID[:], b.ID[:], x.Spec.Name, string(raw), x.Physical); e != nil {
				return e
			}
		}
	}
	return nil
}
func createImportDatabase(ctx context.Context, stage string, o Options, m ExportManifest, id OperationID, recovery bool) (*Database, error) {
	o, e := normalizeOptions(o)
	if e != nil {
		return nil, e
	}
	o.Cleanup = CleanupOptions{}
	manifest, e := Compose(o.Manifest)
	if e != nil {
		return nil, e
	}
	o.Manifest = manifest
	eo := o.engineOptions()
	eo.StagingOperation = id.String()
	if recovery {
		generation, e := NewStorageGenerationID()
		if e != nil {
			return nil, e
		}
		if generation == m.Source.GenerationID {
			return nil, rejection("EDB_RECOVERY_GENERATION")
		}
		eo.Name = m.Source.Name
		eo.Description = m.Source.Description
		eo.Bootstrap = func(c *sqlite3.Conn) error {
			if e := initializeRecoveryCatalog(c, m.Contracts); e != nil {
				return e
			}
			if e := execBound(c, "UPDATE _ioedb_database SET database_id=?,generation_id=?,created_at=?,catalog_revision=? WHERE singleton=1", m.Source.DatabaseID[:], generation[:], m.Source.CreatedAt, m.Source.CatalogRevision); e != nil {
				return e
			}
			for _, entry := range m.Ledger {
				if e := insertAppliedMigration(c, entry); e != nil {
					return e
				}
			}
			return nil
		}
	}
	eng, e := engine.Create(ctx, stage, eo)
	if e != nil {
		return nil, e
	}
	d := &Database{engine: eng, registry: o.Registry, resources: o.Resources, readers: o.Readers}
	source := o.Clock
	if source == nil {
		source = systemClock{time.Now()}
	}
	if o.MaxClockSkew == 0 {
		o.MaxClockSkew = time.Second
	}
	d.clock = clockState{source: source, explicit: o.Clock != nil, maxSkew: o.MaxClockSkew}
	if e = bindCatalog(ctx, d, manifest, Strict); e == nil {
		e = d.initKeys(ctx, o.KeyProvider)
	}
	if e != nil {
		cleanup, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		if ce := d.Close(cleanup); ce != nil {
			return nil, ce
		}
		return nil, e
	}
	return d, nil
}

// insertImported is the controlled transfer branch of the mutation pipeline:
// canonical schema/validator/envelope/crypto and growth checks precede native
// constrained insert. Preserved historical metadata never goes through ordinary
// Insert's new-record timestamp/default-TTL semantics.
func (d *Database) insertImported(c *sqlite3.Conn, b catalogCollection, r PortableRecord) error {
	token, e := NewRecordID()
	if e != nil {
		return e
	}
	return d.insertControlledRecord(c, b, r, token)
}
func (d *Database) insertControlledRecord(c *sqlite3.Conn, b catalogCollection, r PortableRecord, token RecordID) error {
	if e := validatePortableEnvelope(b, r); e != nil {
		return e
	}
	raw, e := canonicalCandidate(r.Payload, b.Def.Schema, false)
	if e != nil {
		return e
	}
	if string(raw) != string(r.Payload) {
		return rejection("EDB_EXPORT_RECORD")
	}
	if e = d.checkRecordSize(raw); e != nil {
		return e
	}
	if e = d.authenticateProtected(b, r.ID, raw, raw); e != nil {
		return e
	}
	if e = d.growthPreflight(c, len(raw)); e != nil {
		return e
	}
	if !token.Valid() {
		return rejection("EDB_INVALID_REVISION")
	}
	if e = execBound(c, "INSERT INTO "+b.Physical+"(id,revision,created_at,updated_at,schema_version,expires_at,payload) VALUES(?,?,?,?,?,?,?)", r.ID[:], token[:], r.CreatedAt, r.UpdatedAt, int64(r.SchemaVersion), expiryBind(r.ExpiresAt), string(raw)); e != nil {
		return e
	}
	_, e = readStored(c, b, r.ID, d.Metadata().GenerationID)
	return e
}
func validatePortableEnvelope(b catalogCollection, r PortableRecord) error {
	if !r.ID.Valid() || r.SchemaVersion != b.Def.Schema.Version || r.CreatedAt <= 0 || r.CreatedAt > 253402300799999999 || r.UpdatedAt < r.CreatedAt || r.UpdatedAt > 253402300799999999 {
		return rejection("EDB_EXPORT_RECORD")
	}
	p := b.Def.Schema.TTL
	if p.Mode == "Disabled" && r.ExpiresAt != nil || p.Mode == "Required" && r.ExpiresAt == nil {
		return rejection("EDB_EXPORT_RECORD")
	}
	if r.ExpiresAt != nil && (*r.ExpiresAt <= 0 || *r.ExpiresAt > 253402300799999999 || p.MaxLifetime > 0 && time.UnixMicro(*r.ExpiresAt).After(time.UnixMicro(r.CreatedAt).Add(p.MaxLifetime))) {
		return rejection("EDB_EXPORT_RECORD")
	}
	return nil
}
func resealImported(ctx context.Context, d *Database, source Metadata, old, newBinding catalogCollection, oldID, newID RecordID, raw []byte, snapshot KeySnapshot) ([]byte, error) {
	v, e := strictJSON(raw)
	if e != nil {
		return nil, e
	}
	values := v.(map[string]any)
	e = walkProtectedValues(values, old.Def.Schema.Fields, func(f fieldDescriptor, wire string) (string, error) {
		plaintext, e := openProtectedFor(source, old, oldID, f, wire, snapshot)
		if e != nil {
			return "", e
		}
		defer func() {
			for i := range plaintext {
				plaintext[i] = 0
			}
		}()
		target, e := protectedField(newBinding.Def.Schema.Fields, f.Path)
		if e != nil {
			return "", e
		}
		s := d.keys.snapshot
		k, e := keyFor(s, target.Protection.Purpose, KeyID{}, true)
		if e != nil {
			return "", e
		}
		if e = reserveSeal(ctx, d.keys.provider, s.Epoch, k.ID, uint64(len(plaintext))); e != nil {
			return "", e
		}
		if e = ctx.Err(); e != nil {
			return "", e
		}
		if !s.ExpiresAt.After(time.Now()) || d.keys.blocked.Load() {
			return "", rejection("EDB_KEY_POLICY")
		}
		aead, e := keyAEAD(k)
		if e != nil {
			return "", e
		}
		sealed := aead.Seal(nil, nil, plaintext, d.protectedAAD(newBinding, newID, target, k.ID))
		data := append([]byte{1}, k.ID[:]...)
		data = append(data, sealed...)
		return base64.StdEncoding.EncodeToString(data), nil
	})
	if e != nil {
		return nil, e
	}
	return json.Marshal(values)
}
func stageLogical(ctx context.Context, proof VerifiedExport, stage string, o ImportOptions, recovery bool) (database *Database, result ImportResult, retErr error) {
	t, e := normalizeExportTrust(o.Trust)
	if e != nil {
		return nil, result, e
	}
	if proof.ID() != t.ExpectedID || proof.digest != t.ExpectedManifestSHA256 {
		return nil, result, rejection("EDB_ARTIFACT_TRUST")
	}
	verified, e := VerifyExport(ctx, proof.path, t)
	if e != nil {
		return nil, result, e
	}
	m := verified.manifest
	if recovery && !m.RecoveryComplete {
		return nil, result, rejection("EDB_EXPORT_INCOMPLETE")
	}
	if !recovery && o.RecordIdentity != "Preserve" && o.RecordIdentity != "Generate" {
		return nil, result, rejection("EDB_IMPORT_MAPPING")
	}
	if !recovery && m.ProtectedPolicy == "ciphertext" && len(m.RequiredKeys) > 0 && !o.AllowProtectedReseal {
		return nil, result, rejection("EDB_IMPORT_RESEAL_APPROVAL")
	}
	if !recovery && m.RedactedFields > 0 && o.Reprovision == nil {
		return nil, result, rejection("EDB_IMPORT_REPROVISION_REQUIRED")
	}
	id, e := NewOperationID()
	if e != nil {
		return nil, result, e
	}
	result.ID = id
	result.State = "Staging"
	result.RecordMapping = map[string]RecordID{}
	d, e := createImportDatabase(ctx, stage, t.Options, m, id, recovery)
	if e != nil {
		return nil, result, e
	}
	defer func() {
		if retErr != nil {
			cleanup, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			if ce := d.Close(cleanup); ce != nil {
				retErr = ce
			}
		}
	}()
	stats, e := d.engine.StorageStats(ctx)
	if e != nil {
		return nil, result, e
	}
	if stats.FreeBytes < d.resources.ReserveBytes+uint64(m.Bytes)*4+(16<<20) {
		return nil, result, rejection("EDB_DISK_PRESSURE")
	}
	result.DatabaseID = d.Metadata().DatabaseID
	unlock, e := d.writerKeyPolicy(ctx)
	if e != nil {
		return nil, result, e
	}
	defer unlock()
	// Snapshot is separately copied and erased; no source key material is persisted.
	snapshot := KeySnapshot{}
	if !recovery && len(m.RequiredKeys) > 0 {
		snapshot, e = providerSnapshot(ctx, t.Options.KeyProvider)
		if e == nil {
			snapshot, e = freezeKeys(snapshot, protectedPurposes(d.catalog))
		}
		if e != nil {
			return nil, result, e
		}
		defer eraseSnapshot(&snapshot)
	}
	a, e := engine.OpenArtifactDirectory(proof.path)
	if e != nil {
		return nil, result, e
	}
	defer func() {
		if e := a.Close(); retErr == nil {
			retErr = e
		}
	}()
	sources := map[string]catalogCollection{}
	for _, b := range m.Contracts {
		sources[b.Def.Namespace+"/"+b.Def.Name] = b
	}
	e = walkExport(ctx, a, m, t.MaxBytes, func(r PortableRecord) error {
		name := r.Namespace + "/" + r.Collection
		b, ok := d.catalog[name]
		if !ok {
			return rejection("EDB_SCHEMA_MISMATCH")
		}
		oldID := r.ID
		if !recovery && o.RecordIdentity == "Generate" {
			r.ID, e = NewRecordID()
			if e != nil {
				return e
			}
		}
		if !recovery && len(r.Redacted) > 0 {
			if o.Reprovision == nil {
				return rejection("EDB_IMPORT_REPROVISION_REQUIRED")
			}
			// Preserve the authoritative envelope; application may supply payload only.
			r.Payload, e = callReprovision(ctx, o.Reprovision, r, d, b)
			if e != nil {
				return e
			}
			r.Payload, e = canonicalCandidate(r.Payload, b.Def.Schema, true)
			if e != nil {
				return e
			}
			r.Redacted = nil
		} else if !recovery && len(m.RequiredKeys) > 0 {
			r.Payload, e = resealImported(ctx, d, m.Source, sources[name], b, oldID, r.ID, r.Payload, snapshot)
			if e != nil {
				return e
			}
		}
		outcome, e := d.engine.Write(ctx, func(c *sqlite3.Conn) error { return d.insertImported(c, b, r) })
		if e != nil {
			return e
		}
		if outcome != engine.Committed {
			return rejection("EDB_COMMIT_OUTCOME_UNKNOWN")
		}
		result.RecordMapping[name+"/"+oldID.String()] = r.ID
		return nil
	})
	if e != nil {
		return nil, result, e
	}
	// Verify uses the same policy lock recursively: read locks are safe here because
	// the isolated handle cannot admit a RefreshKeys writer or application calls.
	report, e := d.Verify(ctx, FullVerify, t.MaxRecords)
	if e != nil {
		return nil, result, e
	}
	if !report.Passed {
		return nil, result, rejection("EDB_ARTIFACT_VERIFY")
	}
	result.State = "StagedVerified"
	return d, result, nil
}

// ImportPreparation only allows bounded Seal for the current prospective context.
// It exposes no read/write database handle and expires when callback returns.
type ImportPreparation struct {
	db      *Database
	binding catalogCollection
	id      RecordID
	active  *atomic.Bool
}

func (p ImportPreparation) GoString() string   { return p.String() }
func (ImportPreparation) String() string       { return "ImportPreparation[scoped seal only]" }
func (p ImportPreparation) RecordID() RecordID { return p.id }
func SealImport[V any](ctx context.Context, p ImportPreparation, path string, value V) (Protected[V], error) {
	if p.active == nil || !p.active.Load() {
		return Protected[V]{}, rejection("EDB_IMPORT_PREPARATION_EXPIRED")
	}
	c := &Collection[any]{db: p.db, binding: p.binding, schema: Schema[any]{desc: p.binding.Def.Schema, model: p.binding.Def.model}}
	return Seal(ctx, c, p.id, path, value)
}
func callReprovision(ctx context.Context, fn func(context.Context, ImportPreparation, PortableRecord) (any, error), r PortableRecord, d *Database, b catalogCollection) (out json.RawMessage, err error) {
	active := &atomic.Bool{}
	active.Store(true)
	defer active.Store(false)
	defer func() {
		if recover() != nil {
			out = nil
			err = rejection("EDB_IMPORT_REPROVISION_FAILED")
		}
	}()
	value, e := fn(ctx, ImportPreparation{db: d, binding: b, id: r.ID, active: active}, r)
	if e != nil {
		return nil, rejection("EDB_IMPORT_REPROVISION_FAILED")
	}
	if reflect.TypeOf(value) != b.Def.model {
		return nil, rejection("EDB_IMPORT_REPROVISION_TYPE")
	}
	values, e := encodeObject(reflect.ValueOf(value), b.Def.Schema.Fields)
	if e != nil {
		return nil, e
	}
	raw, e := json.Marshal(values)
	if e != nil {
		return nil, rejection("EDB_IMPORT_REPROVISION_FAILED")
	}
	return raw, nil
}

// ImportClone activates only an independent new identity after complete staging.
// No live merge or existing-path overwrite. Expiry/timestamps remain absolute.
func ImportClone(ctx context.Context, proof VerifiedExport, target string, o ImportOptions) (database *Database, result ImportResult, retErr error) {
	if !filepath.IsAbs(target) || filepath.Clean(target) != target || pathWithin(proof.path, target) {
		return nil, result, rejection("EDB_UNSAFE_PATH")
	}
	if _, e := os.Lstat(target); !os.IsNotExist(e) {
		return nil, result, rejection("EDB_TARGET_EXISTS")
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	id, e := NewOperationID()
	if e != nil {
		return nil, result, e
	}
	stage := filepath.Join(filepath.Dir(target), ".edb-import-"+id.String()+".incomplete")
	d, result, e := stageLogical(ctx, proof, stage, o, false)
	if e != nil {
		return nil, result, e
	}
	if e = d.Close(ctx); e != nil {
		return nil, result, e
	}
	a, e := engine.OpenArtifactDirectory(stage)
	if e != nil {
		return nil, result, e
	}
	e = a.CompleteImport(ctx)
	ce := a.Close()
	if e == nil {
		e = ce
	}
	if e != nil {
		return nil, result, e
	}
	published, e := engine.PublishArtifact(stage, target)
	result.Published = published
	if e != nil {
		result.State = "PublicationUnknown"
		return nil, result, e
	}
	database, e = Open(ctx, target, o.Trust.Options)
	if e != nil {
		result.State = "PublishedActivationPending"
		return nil, result, e
	}
	result.State = "Ready"
	return database, result, nil
}

// PrepareLogicalRecovery reconstructs portable records into an isolated native
// artifact, not a writable recovery destination. The returned full rehearsed proof
// must pass normal PlanRestore/ApproveRestore/RestoreToNewPath identity fencing.
func PrepareLogicalRecovery(ctx context.Context, proof VerifiedExport, workspace string, t ExportTrust) (out VerifiedBackup, policy ArtifactTrust, retErr error) {
	if !proof.manifest.RecoveryComplete {
		return out, policy, rejection("EDB_EXPORT_INCOMPLETE")
	}
	if !filepath.IsAbs(workspace) || filepath.Clean(workspace) != workspace || pathWithin(proof.path, workspace) {
		return out, policy, rejection("EDB_UNSAFE_PATH")
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	a, e := engine.CreateArtifactDirectory(workspace)
	if e != nil {
		return out, policy, e
	}
	if e = a.Close(); e != nil {
		return out, policy, e
	}
	stage := filepath.Join(workspace, "logical-staging")
	d, _, e := stageLogical(ctx, proof, stage, ImportOptions{Trust: t}, true)
	if e != nil {
		return out, policy, e
	}
	defer func() {
		cleanup, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		if e := d.Close(cleanup); retErr == nil {
			retErr = e
		}
	}()
	capture, e := d.Backup(ctx, filepath.Join(workspace, "native-bundle"), BackupOptions{AllowOrdinaryCleartext: t.AllowOrdinaryCleartext, MaxBytes: t.MaxBytes, MaxRecords: t.MaxRecords})
	if e != nil {
		return out, policy, e
	}
	policy = ArtifactTrust{ExpectedID: capture.ID, ExpectedManifestSHA256: capture.ManifestSHA256, AllowOrdinaryCleartext: t.AllowOrdinaryCleartext, Options: t.Options, MaxBytes: t.MaxBytes, MaxRecords: t.MaxRecords}
	out, _, e = VerifyBackup(ctx, filepath.Join(workspace, "native-bundle"), policy)
	if e != nil {
		return out, policy, e
	}
	out, _, e = RehearseBackup(ctx, out, filepath.Join(workspace, "native-rehearsal"), policy)
	return out, policy, e
}
