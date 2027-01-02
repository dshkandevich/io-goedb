package ioedb

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/ncruces/go-sqlite3"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestMigrationUnknownAcknowledgementDurableReconciliation(t *testing.T) {
	ctx := context.Background()
	d, c, path, o := basicDatabase(t)
	if _, e := c.Insert(ctx, basicModel{Name: "unknown-ack", Value: 1}, InsertOptions{}); e != nil {
		t.Fatal(e)
	}
	plan, approval, options, target := migrationFixture(t, d)
	raw, e := plan.Snapshot()
	if e != nil {
		t.Fatal(e)
	}
	loaded, e := RestoreMigrationPlan(raw, plan.Fingerprint(), target, plan.registry)
	if e != nil || loaded.Fingerprint() != plan.Fingerprint() {
		t.Fatal("declarative plan reload", e)
	}
	if _, e = RestoreMigrationPlan(raw, plan.Fingerprint(), target, MigrationRegistry{}); e == nil {
		t.Fatal("downloaded/missing executable accepted")
	}
	d.migrationFault = func(phase string) error {
		if phase == "after-commit-before-ack" {
			return errors.New("synthetic lost acknowledgement")
		}
		return nil
	}
	result, e := d.ApplyMigration(ctx, plan, approval, options)
	if e == nil || result.Committed || result.State != "OutcomeUnknown" || result.ConfirmedScopes != 0 {
		t.Fatal("unknown acknowledgement classification", result.State, e)
	}
	o.Manifest = target
	current, e := Open(ctx, path, o)
	if e != nil {
		t.Fatal(e)
	}
	defer current.Close(ctx)
	outcome, e := current.ReconcileMigration(ctx, loaded)
	if e != nil || outcome.State != "Applied" || !outcome.KnownApplied || outcome.Execution != result.Execution || !outcome.CurrentContractMatches {
		t.Fatal("durable reconciliation", outcome.State, e)
	}
	status, e := current.MigrationStatus(ctx, plan.ID(), plan.Fingerprint())
	if e != nil || status.State != "Applied" || status.LastConfirmedPlan != plan.ID() {
		t.Fatal("restart receipt", status.State, e)
	}
	retryOptions := maintenanceFixture(t)
	retry, e := current.ApplyMigration(ctx, loaded, approval, retryOptions)
	if e == nil || retry.Committed || retry.State != "AlreadyAppliedReconcileRequired" {
		t.Fatal("duplicate migration replayed", retry.State, e)
	}
	if _, e = os.Stat(retryOptions.BackupPath); !os.IsNotExist(e) {
		t.Fatal("duplicate did artifact work")
	}
	history, e := current.MigrationHistory(ctx, 10)
	if e != nil || len(history) != 1 || history[0].Plan != plan.ID() {
		t.Fatal("duplicate immutable ledger entry", e)
	}
}
func TestMigrationConflictingIdentityAndPartialSequenceProgress(t *testing.T) {
	ctx := context.Background()
	d, c, path, o := basicDatabase(t)
	if _, e := c.Insert(ctx, basicModel{Name: "first", Value: 1}, InsertOptions{}); e != nil {
		t.Fatal(e)
	}
	first, approval, options, target := migrationFixture(t, d)
	firstResult, e := d.ApplyMigration(ctx, first, approval, options)
	if e != nil || firstResult.ConfirmedScopes != 1 || firstResult.LastConfirmedPlan != first.ID() {
		t.Fatal(e)
	}
	o.Manifest = target
	current, e := Open(ctx, path, o)
	if e != nil {
		t.Fatal(e)
	}
	defer current.Close(ctx)
	third := migrationSchemaV2(t)
	third.desc.Version = 3
	one, _ := third.Manifest("one", "items")
	other, _ := basicSchema(t).Manifest("two", "items")
	manifest, _ := Compose(one, other)
	conflictOptions := maintenanceFixture(t)
	conflictOptions.PlanID = first.ID()
	conflict, e := current.PlanMigration(ctx, manifest, []MigrationStep{{Namespace: "one", Collection: "items"}}, MigrationRegistry{}, conflictOptions, "")
	if e != nil {
		t.Fatal(e)
	}
	ca, e := ApproveMigration(conflict, maintenanceAck(t))
	if e != nil {
		t.Fatal(e)
	}
	denied, e := current.ApplyMigration(ctx, conflict, ca, conflictOptions)
	if e == nil || denied.State != "IdentityConflict" {
		t.Fatal("identity redefined", denied.State, e)
	}
	if _, e = os.Stat(conflictOptions.BackupPath); !os.IsNotExist(e) {
		t.Fatal("conflict performed backup")
	}
	secondOptions := maintenanceFixture(t)
	second, e := current.PlanMigration(ctx, manifest, []MigrationStep{{Namespace: "one", Collection: "items"}}, MigrationRegistry{}, secondOptions, "")
	if e != nil {
		t.Fatal(e)
	}
	sa, e := ApproveMigration(second, maintenanceAck(t))
	if e != nil {
		t.Fatal(e)
	}
	current.migrationFault = func(phase string) error {
		if phase == "before-commit" {
			return errors.New("synthetic second-step interruption")
		}
		return nil
	}
	secondResult, e := current.ApplyMigration(ctx, second, sa, secondOptions)
	if e == nil || secondResult.Committed || secondResult.ConfirmedScopes != 0 || secondResult.LastConfirmedPlan != first.ID() {
		t.Fatal("incorrect last confirmed sequence stage", secondResult.State, e)
	}
	outcome, e := current.ReconcileMigration(ctx, second)
	if e != nil || outcome.State != "NotApplied" || outcome.KnownApplied || outcome.LastConfirmedPlan != first.ID() {
		t.Fatal("known rollback reconciliation", outcome.State, e)
	}
	history, e := current.MigrationHistory(ctx, 10)
	if e != nil || len(history) != 1 || history[0].Plan != first.ID() {
		t.Fatal("previous committed step lost", e)
	}
}
func TestMigrationPlanSnapshotTrustAndHistoricalRecoveryStatus(t *testing.T) {
	ctx := context.Background()
	d, c, path, o := basicDatabase(t)
	if _, e := c.Insert(ctx, basicModel{Name: "historical", Value: 1}, InsertOptions{}); e != nil {
		t.Fatal(e)
	}
	plan, approval, options, target := migrationFixture(t, d)
	snapshot, e := plan.Snapshot()
	if e != nil {
		t.Fatal(e)
	}

	wrong := plan.Fingerprint()
	if wrong[0] == '0' {
		wrong = "1" + wrong[1:]
	} else {
		wrong = "0" + wrong[1:]
	}
	if _, e = RestoreMigrationPlan(snapshot, wrong, target, plan.registry); e == nil {
		t.Fatal("untrusted fingerprint accepted")
	}
	result, e := d.ApplyMigration(ctx, plan, approval, options)
	if e != nil || !result.Committed {
		t.Fatal(e)
	}
	o.Manifest = target
	current, e := Open(ctx, path, o)
	if e != nil {
		t.Fatal(e)
	}
	proof, trust := rehearseFixture(t, current, o)
	if e = current.Close(ctx); e != nil {
		t.Fatal(e)
	}
	rp, e := PlanRestore(ctx, proof, path, filepath.Join(t.TempDir(), "restored"), trust)
	if e != nil {
		t.Fatal(e)
	}
	restored, _, e := RestoreToNewPath(ctx, rp, approveRecovery(t, rp), trust)
	if e != nil {
		t.Fatal(e)
	}
	defer restored.Close(ctx)
	state, e := restored.MigrationStatus(ctx, plan.ID(), plan.Fingerprint())
	if e != nil || state.State != "HistoricalAppliedAfterRecovery" || !state.KnownApplied {
		t.Fatal("historical execution falsely current", state.State, e)
	}
	retryOptions := maintenanceFixture(t)
	if _, e = restored.ApplyMigration(ctx, plan, approval, retryOptions); e == nil {
		t.Fatal("old generation approval replayed historical plan")
	}
	if _, e = os.Stat(retryOptions.BackupPath); !os.IsNotExist(e) {
		t.Fatal("stale historical approval performed backup")
	}
}

func TestMigrationReloadedSnapshotCannotBypassForwardOnly(t *testing.T) {
	ctx := context.Background()
	d, c, path, o := basicDatabase(t)
	if _, e := c.Insert(ctx, basicModel{Name: "forward", Value: 1}, InsertOptions{}); e != nil {
		t.Fatal(e)
	}
	first, approval, options, target := migrationFixture(t, d)
	if _, e := d.ApplyMigration(ctx, first, approval, options); e != nil {
		t.Fatal(e)
	}
	o.Manifest = target
	current, e := Open(ctx, path, o)
	if e != nil {
		t.Fatal(e)
	}
	defer current.Close(ctx)
	registration, e := RegisterTransform(migrationSchemaV2(t), basicSchema(t), TransformContract[migrationV2, basicModel]{Name: "unsupported-down", Version: 1, Apply: func(v migrationV2, _ TransformContext) (basicModel, error) {
		return basicModel{Name: v.Name, Value: v.Value, Note: v.Note}, nil
	}})
	if e != nil {
		t.Fatal(e)
	}
	registry, e := NewMigrationRegistry(registration)
	if e != nil {
		t.Fatal(e)
	}
	// A deliberately constructed trusted-metadata fixture must not weaken runtime
	// invariants. No public constructor authorizes this downgrade.
	forged := MigrationPlan{target: planToSourceManifest(t), registry: registry}
	forged.data.Intent = "Schema"
	forged.data.ID, _ = NewMigrationPlanID()
	forged.data.Target = forged.target.Fingerprint()
	forged.data.Steps = []MigrationStep{{Namespace: "one", Collection: "items", Transform: "unsupported-down", TransformVersion: 1}}
	forged.data.Destructive = true
	forged.data.MaxRows = 10000
	forged.data.MaxBytes = 64 << 20
	forged.data.Timeout = 5 * time.Second
	forged.data.Time = time.Now().UTC().Truncate(time.Microsecond)
	e = current.engine.Read(ctx, func(c *sqlite3.Conn) error {
		var actual map[string]catalogCollection
		var err error
		forged.data.Source, actual, err = sourceOn(c)
		if err != nil {
			return err
		}
		_, err = prepareMigrationBindings(actual, &forged, current.registry)
		return err
	})
	if e != nil {
		t.Fatal(e)
	}
	b := registration.binding
	forged.data.Transforms = []TransformReference{{b.name, b.version, b.parameters, b.source, b.target}}
	forged.fingerprint = migrationFingerprint(forged)
	raw, e := forged.Snapshot()
	if e != nil {
		t.Fatal(e)
	}
	loaded, e := RestoreMigrationPlan(raw, forged.Fingerprint(), forged.target, registry)
	if e != nil {
		t.Fatal(e)
	}
	ack, e := ApproveMigration(loaded, maintenanceAck(t))
	if e != nil {
		t.Fatal(e)
	}
	attempt := maintenanceFixture(t)
	if _, e = current.ApplyMigration(ctx, loaded, ack, attempt); e == nil {
		t.Fatal("snapshot bypassed forward-only contract")
	}
	if _, e = os.Stat(attempt.BackupPath); !os.IsNotExist(e) {
		t.Fatal("unsupported downgrade performed backup")
	}
}

func TestMigrationDescriptionOnlyPreservesPhysicalIndexesAndNoop(t *testing.T) {
	ctx := context.Background()
	schema, e := basicSchema(t).WithIndexes(IndexSpec{Name: "by_value", Fields: []IndexField{{Path: "value"}}})
	if e != nil {
		t.Fatal(e)
	}
	m, _ := schema.Manifest("app", "items")
	o := Options{Name: "description", Manifest: m}
	path := filepath.Join(t.TempDir(), "db")
	d, e := Create(ctx, path, o)
	if e != nil {
		t.Fatal(e)
	}
	defer d.Close(ctx)
	c, e := BindCollection(d, "app", "items", schema)
	if e != nil {
		t.Fatal(e)
	}
	r, e := c.Insert(ctx, basicModel{Name: "unchanged", Value: 1}, InsertOptions{})
	if e != nil {
		t.Fatal(e)
	}
	roots := func(db *Database) map[string]int64 {
		t.Helper()
		out := map[string]int64{}
		if e := db.engine.Read(ctx, func(c *sqlite3.Conn) error {
			s, _, e := c.Prepare("SELECT name,rootpage FROM sqlite_schema WHERE name LIKE 'c_%' OR name LIKE 'i_%'")
			if e != nil {
				return e
			}
			defer s.Close()
			for s.Step() {
				out[s.ColumnText(0)] = s.ColumnInt64(1)
			}
			return s.Err()
		}); e != nil {
			t.Fatal(e)
		}
		return out
	}
	before := roots(d)
	options := maintenanceFixture(t)
	if _, e = d.PlanMigration(ctx, m, []MigrationStep{{Namespace: "app", Collection: "items"}}, MigrationRegistry{}, options, ""); e == nil {
		t.Fatal("empty metadata no-op became applied migration")
	}
	next := schema
	next.desc.Description = "schema documentation"
	next.desc.Fields = append([]fieldDescriptor(nil), next.desc.Fields...)
	next.desc.Fields[0].Description = "field documentation"
	next.desc.Indexes = append([]IndexSpec(nil), next.desc.Indexes...)
	next.desc.Indexes[0].Description = "index documentation"
	target, _ := next.Manifest("app", "items")
	plan, e := d.PlanMigration(ctx, target, []MigrationStep{{Namespace: "app", Collection: "items"}}, MigrationRegistry{}, options, "")
	if e != nil {
		t.Fatal(e)
	}
	ack, e := ApproveMigration(plan, maintenanceAck(t))
	if e != nil {
		t.Fatal(e)
	}
	if _, e = d.ApplyMigration(ctx, plan, ack, options); e != nil {
		t.Fatal(e)
	}
	o.Manifest = target
	current, e := Open(ctx, path, o)
	if e != nil {
		t.Fatal(e)
	}
	defer current.Close(ctx)
	after := roots(current)
	if !reflect.DeepEqual(before, after) {
		t.Fatal("description edit rebuilt physical tables/indexes")
	}
	collection, e := BindCollection(current, "app", "items", next)
	if e != nil {
		t.Fatal(e)
	}
	got, e := collection.Get(ctx, r.ID)
	if e != nil || got.Revision != r.Revision || !got.UpdatedAt.Equal(r.UpdatedAt) || !got.CreatedAt.Equal(r.CreatedAt) || got.Value != r.Value {
		t.Fatal("description edit rewrote record", e)
	}
}

func TestMigrationLedgerLegacyV1AndUnknownVersion(t *testing.T) {
	for _, kind := range []string{"legacy", "unknown"} {
		t.Run(kind, func(t *testing.T) {
			ctx := context.Background()
			d, c, path, o := basicDatabase(t)
			if _, e := c.Insert(ctx, basicModel{Name: "compat", Value: 1}, InsertOptions{}); e != nil {
				t.Fatal(e)
			}
			plan, approval, options, target := migrationFixture(t, d)
			if _, e := d.ApplyMigration(ctx, plan, approval, options); e != nil {
				t.Fatal(e)
			}
			o.Manifest = target
			current, e := Open(ctx, path, o)
			if e != nil {
				t.Fatal(e)
			}
			history, e := current.MigrationHistory(ctx, 10)
			if e != nil || len(history) != 1 {
				t.Fatal(e)
			}
			entry := history[0]
			entry.Kind = ""
			entry.KeyReservations = nil
			entry.Reencrypt = nil
			if kind == "unknown" {
				entry.Version = 999
			}
			raw, e := json.Marshal(entry)
			if e != nil {
				t.Fatal(e)
			}
			// Earlier v1 wire form / unsupported version in this disposable owned fixture.
			if _, e = current.engine.Write(ctx, func(c *sqlite3.Conn) error {
				return execBound(c, "UPDATE _ioedb_migrations SET record=? WHERE plan_id=?", string(raw), entry.Plan[:])
			}); e != nil {
				t.Fatal(e)
			}
			report, e := current.Verify(ctx, FullVerify, 100)
			if kind == "legacy" {
				if e != nil || !report.Passed {
					t.Fatal("qualified earlier v1 rejected", e)
				}
			} else if e == nil && report.Passed {
				t.Fatal("unknown ledger version verified")
			}
			if e = current.Close(ctx); e != nil {
				t.Fatal(e)
			}
			reopened, e := Open(ctx, path, o)
			if kind == "legacy" {
				if e != nil {
					t.Fatal(e)
				}
				reopened.Close(ctx)
			} else if e == nil {
				reopened.Close(ctx)
				t.Fatal("unknown ledger auto adopted")
			}
		})
	}
}
