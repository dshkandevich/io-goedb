package ioedb

import (
	"context"
	"encoding/json"
	"time"

	"github.com/dshkandevich/io-goedb/internal/identity"
	engine "github.com/dshkandevich/io-goedb/internal/sqlite"
	"github.com/ncruces/go-sqlite3"
)

type migrationIDKind struct{}
type MigrationPlanID = identity.ID[migrationIDKind]

func NewMigrationPlanID() (MigrationPlanID, error) { return identity.New[migrationIDKind]() }
func ParseMigrationPlanID(s string) (MigrationPlanID, error) {
	return identity.Parse[migrationIDKind](s)
}

type maintenanceSource struct {
	Metadata Metadata
	Catalog  string
}

func sourceOn(c *sqlite3.Conn) (maintenanceSource, map[string]catalogCollection, error) {
	m, e := engine.MetadataOn(c)
	if e != nil {
		return maintenanceSource{}, nil, e
	}
	actual, e := loadCatalog(c)
	if e != nil {
		return maintenanceSource{}, nil, e
	}
	return maintenanceSource{m, hash(actual)}, actual, nil
}
func sourceMatches(want, actual maintenanceSource) bool { return want == actual }

type MaintenanceAcknowledgement struct {
	WindowID                                                     OperationID
	ApplicationQuiesced, OtherWritersExcluded, AcceptDestructive bool
}
type MaintenanceApproval struct {
	id          MigrationPlanID
	fingerprint string
	source      maintenanceSource
	ack         MaintenanceAcknowledgement
}

func (MaintenanceApproval) String() string {
	return "MaintenanceApproval[exact plan and source generation]"
}
func (a MaintenanceApproval) GoString() string { return a.String() }

type MaintenanceOptions struct {
	PlanID                    MigrationPlanID // optional stable application-supplied migration identity
	BackupPath, RehearsalPath string
	AllowOrdinaryCleartext    bool
	MaxRows                   int
	MaxBytes                  int64
	Timeout                   time.Duration
}

func normalizeMaintenance(o MaintenanceOptions) (MaintenanceOptions, error) {
	if o.MaxRows == 0 {
		o.MaxRows = 10000
	}
	if o.MaxBytes == 0 {
		o.MaxBytes = 64 << 20
	}
	if o.Timeout == 0 {
		o.Timeout = 5 * time.Second
	}
	if o.PlanID != (MigrationPlanID{}) && !o.PlanID.Valid() {
		return o, rejection("EDB_INVALID_IDENTITY")
	}
	if o.MaxRows < 1 || o.MaxRows > 100000 || o.MaxBytes < 4096 || o.MaxBytes > 1<<30 || o.Timeout < time.Millisecond || o.Timeout > time.Minute || !o.AllowOrdinaryCleartext || o.BackupPath == "" || o.RehearsalPath == "" || o.BackupPath == o.RehearsalPath {
		return o, rejection("EDB_MIGRATION_OPTIONS")
	}
	return o, nil
}

type MaintenanceResult struct {
	ConfirmedScopes           int
	LastConfirmedPlan         MigrationPlanID
	Plan                      MigrationPlanID
	Execution                 OperationID
	State                     string
	Backup                    BackupID
	ManifestSHA256            string
	Rows                      int
	Committed, ReopenRequired bool
}

// ProvisionPlan contains only additive empty catalog objects. Existing contracts
// are verified and preserved; description diffs never implicitly edit metadata.
type ProvisionPlan struct {
	id          MigrationPlanID
	source      maintenanceSource
	target      Manifest
	added       Manifest
	fingerprint string
}

func (p ProvisionPlan) ID() MigrationPlanID { return p.id }
func (ProvisionPlan) String() string        { return "ProvisionPlan[explicit additive maintenance]" }
func (p ProvisionPlan) GoString() string    { return p.String() }
func provisionFingerprint(p ProvisionPlan) string {
	return hash([]any{uint32(1), p.id, p.source, p.target.Fingerprint(), p.added.Fingerprint(), "add-empty"})
}
func (d *Database) PlanProvision(ctx context.Context, target Manifest) (out ProvisionPlan, retErr error) {
	if e := rejectReentry(ctx, d); e != nil {
		return out, e
	}
	target, e := Compose(target)
	if e != nil {
		return out, e
	}
	for _, v := range target.collections {
		if _, e = bindDescriptor(v.Schema, d.registry, v.model); e != nil {
			return out, e
		}
	}
	e = d.engine.Read(ctx, func(c *sqlite3.Conn) error {
		var actual map[string]catalogCollection
		var err error
		out.source, actual, err = sourceOn(c)
		if err != nil {
			return err
		}
		changes := diffCatalog(actual, target, Strict)
		for _, v := range changes {
			if !v.Informational && v.Action != "AdditiveProvision" {
				return rejection("EDB_PROVISION_NONADDITIVE")
			}
		}
		for _, v := range target.collections {
			if _, exists := actual[v.Namespace+"/"+v.Name]; !exists {
				out.added.collections = append(out.added.collections, v)
			}
		}
		if len(out.added.collections) == 0 {
			return rejection("EDB_PROVISION_EMPTY")
		}
		out.target = target
		return nil
	})
	if e != nil {
		return ProvisionPlan{}, e
	}
	out.id, e = NewMigrationPlanID()
	if e != nil {
		return ProvisionPlan{}, e
	}
	out.fingerprint = provisionFingerprint(out)
	return out, nil
}
func ApproveProvision(p ProvisionPlan, ack MaintenanceAcknowledgement) (MaintenanceApproval, error) {
	if !p.id.Valid() || p.fingerprint != provisionFingerprint(p) || !ack.WindowID.Valid() || !ack.ApplicationQuiesced || !ack.OtherWritersExcluded {
		return MaintenanceApproval{}, rejection("EDB_MIGRATION_APPROVAL")
	}
	return MaintenanceApproval{id: p.id, fingerprint: p.fingerprint, source: p.source, ack: ack}, nil
}
func matchingApproval(id MigrationPlanID, fingerprint string, source maintenanceSource, a MaintenanceApproval) bool {
	return id.Valid() && a.id == id && a.fingerprint == fingerprint && a.source == source && a.ack.WindowID.Valid() && a.ack.ApplicationQuiesced && a.ack.OtherWritersExcluded
}
func (d *Database) exactRecoveryArtifact(ctx context.Context, o MaintenanceOptions) (VerifiedBackup, BackupResult, error) {
	captured, e := d.Backup(ctx, o.BackupPath, BackupOptions{AllowOrdinaryCleartext: o.AllowOrdinaryCleartext, MaxBytes: o.MaxBytes, MaxRecords: o.MaxRows, Timeout: o.Timeout})
	if e != nil {
		return VerifiedBackup{}, captured, e
	}
	trust := ArtifactTrust{ExpectedID: captured.ID, ExpectedManifestSHA256: captured.ManifestSHA256, AllowOrdinaryCleartext: o.AllowOrdinaryCleartext, Options: d.artifactOptions(), MaxBytes: o.MaxBytes, MaxRecords: o.MaxRows}
	proof, _, e := VerifyBackup(ctx, o.BackupPath, trust)
	if e != nil {
		return VerifiedBackup{}, captured, e
	}
	proof, _, e = RehearseBackup(ctx, proof, o.RehearsalPath, trust)
	return proof, captured, e
}
func (d *Database) ApplyProvision(ctx context.Context, p ProvisionPlan, a MaintenanceApproval, o MaintenanceOptions) (result MaintenanceResult, retErr error) {
	result = MaintenanceResult{Plan: p.id, State: "NotApplied"}
	if p.fingerprint != provisionFingerprint(p) || !matchingApproval(p.id, p.fingerprint, p.source, a) {
		return result, rejection("EDB_MIGRATION_APPROVAL")
	}
	if e := rejectReentry(ctx, d); e != nil {
		return result, e
	}
	o, e := normalizeMaintenance(o)
	if e != nil {
		return result, e
	}
	if o.PlanID.Valid() {
		return result, rejection("EDB_PROVISION_OPTIONS")
	}
	ctx, cancel := context.WithTimeout(ctx, o.Timeout)
	defer cancel()
	e = d.engine.Exclusive(ctx, func(mc context.Context) error {
		if err := d.engine.Read(mc, func(c *sqlite3.Conn) error {
			current, _, err := sourceOn(c)
			if err != nil {
				return err
			}
			if !sourceMatches(p.source, current) {
				return rejection("EDB_MIGRATION_STALE")
			}
			return nil
		}); err != nil {
			return err
		}
		// New protected purposes must be provisionable under the current external policy.
		targetCatalog := map[string]catalogCollection{}
		for _, v := range p.target.collections {
			targetCatalog[v.Namespace+"/"+v.Name] = catalogCollection{Def: v}
		}
		required := protectedPurposes(targetCatalog)
		if len(required) > 0 {
			if d.keys.provider == nil {
				return rejection("EDB_KEY_UNAVAILABLE")
			}
			s, err := providerSnapshot(mc, d.keys.provider)
			if err != nil {
				return err
			}
			s, err = freezeKeys(s, required)
			if err != nil {
				return err
			}
			eraseSnapshot(&s)
		}
		_, capture, err := d.exactRecoveryArtifact(mc, o)
		result.Backup = capture.ID
		result.ManifestSHA256 = capture.ManifestSHA256
		if err != nil {
			return err
		}
		unlock, err := d.writerKeyPolicy(mc)
		if err != nil {
			return err
		}
		defer unlock()
		execution, err := NewOperationID()
		if err != nil {
			return err
		}
		result.Execution = execution
		outcome, err := d.engine.Write(mc, func(c *sqlite3.Conn) error {
			current, _, e := sourceOn(c)
			if e != nil {
				return e
			}
			if !sourceMatches(p.source, current) {
				return rejection("EDB_MIGRATION_STALE")
			}
			if e = c.Exec("PRAGMA defer_foreign_keys=ON"); e != nil {
				return e
			}
			if e = initializeCatalogEntries(c, p.added); e != nil {
				return e
			}
			if e = execBound(c, "UPDATE _ioedb_database SET catalog_revision=catalog_revision+1 WHERE singleton=1"); e != nil {
				return e
			}
			_, actual, e := sourceOn(c)
			if e != nil {
				return e
			}
			for _, change := range diffCatalog(actual, p.target, Strict) {
				if !change.Informational {
					return rejection("EDB_PROVISION_VERIFY")
				}
			}
			return nil
		})
		if outcome == engine.Committed {
			result.Committed = true
			result.ReopenRequired = true
			result.State = "AppliedReopenRequired"
			d.engine.Withdraw()
		} else if outcome == engine.Unknown {
			result.State = "OutcomeUnknown"
			result.ReopenRequired = true
			d.engine.Withdraw()
		} else {
			result.State = "RolledBack"
		}
		return err
	})
	if result.ReopenRequired {
		cleanup, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		if ce := d.Close(cleanup); ce != nil {
			return result, ce
		}
	}
	return result, e
}

type MigrationStep struct {
	UpdatedAtPolicy                  string // Logical (default) or explicit Mechanical; domain semantics application-owned
	Namespace, Collection, Transform string
	TransformVersion                 uint32
	FieldMapping                     map[string]string
}
type TransformReference struct {
	Name                       string
	Version                    uint32
	Parameters, Source, Target string
}
type migrationPlanData struct {
	Intent      string
	Indexes     map[string]map[string]IndexID
	UniqueKeys  int
	Workspace   int64
	Transforms  []TransformReference
	Fields      map[string]map[string]FieldID
	MaxRows     int
	MaxBytes    int64
	Timeout     time.Duration
	ID          MigrationPlanID
	Source      maintenanceSource
	Target      string
	Steps       []MigrationStep
	Destructive bool
	Rows        int
	Bytes       int64
	Time        time.Time
}
type MigrationPlan struct {
	data                     migrationPlanData
	target                   Manifest
	registry                 MigrationRegistry
	fingerprint, description string
}

func (p MigrationPlan) ID() MigrationPlanID { return p.data.ID }
func (p MigrationPlan) Fingerprint() string { return p.fingerprint }
func (MigrationPlan) String() string {
	return "MigrationPlan[explicit generation-bound approval required]"
}
func (p MigrationPlan) GoString() string          { return p.String() }
func migrationFingerprint(p MigrationPlan) string { return hash([]any{uint32(1), p.data}) }

// PlanMigration is read-only. Execution always repeats current-data preflight after
// quiesce; ordinary data drift alone is not a generation/source-contract conflict.
func (d *Database) PlanMigration(ctx context.Context, target Manifest, steps []MigrationStep, registry MigrationRegistry, o MaintenanceOptions, description string) (MigrationPlan, error) {
	return d.planMigration(ctx, target, steps, registry, o, description, false)
}
func (d *Database) planMigration(ctx context.Context, target Manifest, steps []MigrationStep, registry MigrationRegistry, o MaintenanceOptions, description string, allowIdentity bool) (out MigrationPlan, retErr error) {
	if e := rejectReentry(ctx, d); e != nil {
		return out, e
	}
	if !descriptionOK(description) {
		return out, rejection("EDB_MIGRATION_OPTIONS")
	}
	o, budgetErr := normalizeMaintenance(o)
	if budgetErr != nil {
		return out, budgetErr
	}
	ctx, cancel := context.WithTimeout(ctx, o.Timeout)
	defer cancel()
	unlock, keyErr := d.writerKeyPolicy(ctx)
	if keyErr != nil {
		return out, keyErr
	}
	defer unlock()
	target, e := Compose(target)
	if e != nil {
		return out, e
	}
	out.data.MaxRows = o.MaxRows
	out.data.MaxBytes = o.MaxBytes
	out.data.Timeout = o.Timeout
	if len(steps) < 1 || len(steps) > 16 {
		return out, rejection("EDB_MIGRATION_STEPS")
	}
	// Freeze nested maps; caller mutation must not change an approved plan.
	raw, e := json.Marshal(steps)
	if e != nil || len(raw) > 65536 {
		return out, rejection("EDB_MIGRATION_STEPS")
	}
	if json.Unmarshal(raw, &out.data.Steps) != nil {
		return out, rejection("EDB_MIGRATION_STEPS")
	}
	out.data.Intent = "Schema"
	if allowIdentity {
		out.data.Intent = "Reencrypt"
	}
	out.target = target
	out.registry = registry
	out.description = description
	out.data.Target = target.Fingerprint()
	out.data.Time = time.Now().UTC().Truncate(time.Microsecond)
	e = d.engine.Read(ctx, func(c *sqlite3.Conn) error {
		var actual map[string]catalogCollection
		var err error
		out.data.Source, actual, err = sourceOn(c)
		if err != nil {
			return err
		}
		strictClock := false
		for _, next := range out.target.collections {
			strictClock = strictClock || next.Schema.TTL.Strict
		}
		for _, b := range actual {
			strictClock = strictClock || b.Def.Schema.TTL.Strict
		}
		out.data.Time, err = d.effectiveTime(strictClock)
		if err != nil {
			return err
		}
		declared := map[string]bool{}
		targets := map[string]collectionDef{}
		for _, v := range target.collections {
			targets[v.Namespace+"/"+v.Name] = v
		}
		if len(actual) != len(targets) {
			return rejection("EDB_MIGRATION_SCOPE")
		}
		for _, step := range out.data.Steps {
			if step.UpdatedAtPolicy != "" && step.UpdatedAtPolicy != "Logical" && step.UpdatedAtPolicy != "Mechanical" {
				return rejection("EDB_MIGRATION_TIMESTAMP_POLICY")
			}
			name := step.Namespace + "/" + step.Collection
			if declared[name] {
				return rejection("EDB_MIGRATION_STEPS")
			}
			declared[name] = true
			b, ok := actual[name]
			next, exists := targets[name]
			if !ok || !exists {
				return rejection("EDB_MIGRATION_SCOPE")
			}
			if next.Schema.Version < b.Def.Schema.Version {
				return rejection("EDB_MIGRATION_DOWNGRADE")
			}
			unchangedSchema := hash(descriptorWithoutIndexes(next.Schema)) == hash(descriptorWithoutIndexes(b.Def.Schema))
			if !unchangedSchema && next.Schema.Version == b.Def.Schema.Version {
				return rejection("EDB_SCHEMA_DRIFT")
			}
			if step.Transform != "" {
				out.data.Destructive = true // arbitrary declared transforms are potentially irreversible
				binding := registry.transforms[runtimeKey(step.Transform, step.TransformVersion)]
				if binding == nil || binding.source != hash(semantic(b.Def.Schema)) || binding.target != hash(semantic(next.Schema)) {
					return rejection("EDB_TRANSFORM_MISMATCH")
				}
				out.data.Transforms = append(out.data.Transforms, TransformReference{binding.name, binding.version, binding.parameters, binding.source, binding.target})
			} else if !unchangedSchema && next.Schema.Version == b.Def.Schema.Version {
				return rejection("EDB_TRANSFORM_REQUIRED")
			}
		}
		changes := diffCatalog(actual, target, Strict)
		hasTransform := false
		for _, step := range out.data.Steps {
			hasTransform = hasTransform || step.Transform != ""
		}
		if len(changes) == 0 && !hasTransform && !allowIdentity {
			return rejection("EDB_MIGRATION_EMPTY")
		}
		for _, change := range diffCatalog(actual, target, Strict) {
			if !change.Informational && !declared[change.Scope] {
				return rejection("EDB_MIGRATION_SCOPE")
			}
			out.data.Destructive = out.data.Destructive || change.Destructive
		}
		if _, e := prepareMigrationBindings(actual, &out, d.registry); e != nil {
			return e
		}
		report, e := d.preflightMigrationOn(ctx, c, out, actual)
		if e != nil {
			return e
		}
		out.data.Rows = report.Rows
		out.data.Bytes = report.Bytes
		out.data.UniqueKeys = report.UniqueKeys
		out.data.Workspace = report.EstimatedWorkspace

		return nil
	})
	if e != nil {
		return MigrationPlan{}, e
	}
	if o.PlanID.Valid() {
		out.data.ID = o.PlanID
	} else {
		out.data.ID, e = NewMigrationPlanID()
		if e != nil {
			return MigrationPlan{}, e
		}
	}
	out.fingerprint = migrationFingerprint(out)
	return out, nil
}
func ApproveMigration(p MigrationPlan, ack MaintenanceAcknowledgement) (MaintenanceApproval, error) {
	if !p.data.ID.Valid() || p.fingerprint != migrationFingerprint(p) || !ack.WindowID.Valid() || !ack.ApplicationQuiesced || !ack.OtherWritersExcluded || p.data.Destructive && !ack.AcceptDestructive {
		return MaintenanceApproval{}, rejection("EDB_MIGRATION_APPROVAL")
	}
	return MaintenanceApproval{id: p.data.ID, fingerprint: p.fingerprint, source: p.data.Source, ack: ack}, nil
}

// CheckMigrationApproval uses actual exclusive source binding before any backup or
// apply. Apply reuses this guard and then repeats bounded current-data preflight.
func (d *Database) CheckMigrationApproval(ctx context.Context, p MigrationPlan, a MaintenanceApproval) error {
	if e := rejectReentry(ctx, d); e != nil {
		return e
	}
	if p.fingerprint != migrationFingerprint(p) || !matchingApproval(p.data.ID, p.fingerprint, p.data.Source, a) {
		return rejection("EDB_MIGRATION_APPROVAL")
	}
	return d.engine.Exclusive(ctx, func(mc context.Context) error {
		unlock, e := d.writerKeyPolicy(mc)
		if e != nil {
			return e
		}
		defer unlock()
		return d.engine.Read(mc, func(c *sqlite3.Conn) error {
			current, actual, e := sourceOn(c)
			if e != nil {
				return e
			}
			if !sourceMatches(p.data.Source, current) {
				return rejection("EDB_MIGRATION_STALE")
			}
			if e = validateMigrationRuntime(actual, p, d.registry); e != nil {
				return e
			}
			_, e = d.preflightMigrationOn(mc, c, p, actual)
			return e
		})
	})
}
