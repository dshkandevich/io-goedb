package ioedb

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	engine "github.com/dshkandevich/io-goedb/internal/sqlite"
	"github.com/ncruces/go-sqlite3"
)

func reencryptFixture(t *testing.T, max uint64) (*Database, *Collection[protectedModel], string, Options, *fileUsageProvider, KeyID, KeyID, []Record[protectedModel]) {
	t.Helper()
	ctx := context.Background()
	schema := protectedSchema(t)
	manifest, _ := schema.Manifest("app", "items")
	provider := provisionUsage(t, testKeys(t).snapshot, max)
	clock := &fakeClock{now: time.Date(2027, 1, 2, 12, 0, 0, 0, time.UTC), trusted: true}
	o := Options{Name: "offline-rekey", Manifest: manifest, KeyProvider: provider, Clock: clock}
	path := filepath.Join(t.TempDir(), "db")
	d, e := Create(ctx, path, o)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { d.Close(ctx) })
	c, e := BindCollection(d, "app", "items", schema)
	if e != nil {
		t.Fatal(e)
	}
	old := provider.snapshot.Keys[0].ID
	records := []Record[protectedModel]{}
	for i := 0; i < 2; i++ {
		id, _ := NewRecordID()
		wire, e := Seal(ctx, c, id, "secret", "retained logical value")
		if e != nil {
			t.Fatal(e)
		}
		options := InsertOptions{ID: id}
		if i == 0 {
			options.Expiry.TTL = time.Second
		}
		r, e := c.Insert(ctx, protectedModel{Name: "retained", Secret: wire}, options)
		if e != nil {
			t.Fatal(e)
		}
		records = append(records, r)
	}
	clock.advance(2 * time.Second)
	next := testKeys(t).snapshot.Keys[0]
	provider.snapshot.Keys = append([]KeyMaterial(nil), provider.snapshot.Keys...)
	provider.snapshot.Keys[0].State = "DecryptOnly"
	provider.snapshot.Keys = append(provider.snapshot.Keys, next)
	provider.snapshot.Epoch, _ = NewOperationID()
	if e = d.RefreshKeys(ctx); e != nil {
		t.Fatal(e)
	}
	// Mixed keys: already-active record must retain its revision/wire.
	id, _ := NewRecordID()
	wire, e := Seal(ctx, c, id, "secret", "already active")
	if e != nil {
		t.Fatal(e)
	}
	r, e := c.Insert(ctx, protectedModel{Name: "active", Secret: wire}, InsertOptions{ID: id})
	if e != nil {
		t.Fatal(e)
	}
	records = append(records, r)
	return d, c, path, o, provider, old, next.ID, records
}
func reencryptPlan(t *testing.T, d *Database, old, next KeyID) (MigrationPlan, MaintenanceApproval, MaintenanceOptions) {
	t.Helper()
	options := maintenanceFixture(t)
	plan, e := d.PlanReencrypt(context.Background(), []ReencryptTarget{{Namespace: "app", Collection: "items", Path: "secret", SourceKeys: []KeyID{old}, TargetKey: next}}, options, "explicit bounded key-only transition")
	if e != nil {
		t.Fatal("key plan", e)
	}
	approval, e := ApproveMigration(plan, maintenanceAck(t))
	if e != nil {
		t.Fatal(e)
	}
	return plan, approval, options
}
func TestReencryptMixedExpiredMetadataBudgetAndHistoricalRestore(t *testing.T) {
	ctx := context.Background()
	d, _, path, o, provider, old, next, records := reencryptFixture(t, 20)
	logical, logicalTrust := exportFixture(t, d, o, true)
	plan, approval, options := reencryptPlan(t, d, old, next)
	before := provider.usage(t).Attempts
	result, e := d.ApplyMigration(ctx, plan, approval, options)
	if e != nil || !result.Committed || result.ReservationState != "Reserved" || len(result.Reservations) != 1 || result.Reservations[0].Attempts != 2 {
		t.Fatal("reencrypt", result.State, e)
	}
	if used := provider.usage(t).Attempts; used != before+2 {
		t.Fatal("external attempted accounting", used)
	}
	current, e := Open(ctx, path, o)
	if e != nil {
		t.Fatal(e)
	}
	defer current.Close(ctx)
	c, e := BindCollection(current, "app", "items", protectedSchema(t))
	if e != nil {
		t.Fatal(e)
	}
	if _, e = c.Get(ctx, records[0].ID); !isMissingError(e) {
		t.Fatal("expired row resurrected", e)
	}
	e = current.engine.Read(ctx, func(cn *sqlite3.Conn) error {
		for i, original := range records {
			stored, e := readStored(cn, c.binding, original.ID, current.Metadata().GenerationID)
			if e != nil {
				return e
			}
			decoded, e := decodeRecord(c.schema, stored)
			if e != nil {
				return e
			}
			if !decoded.CreatedAt.Equal(original.CreatedAt) || !decoded.UpdatedAt.Equal(original.UpdatedAt) || i < 2 && decoded.Revision == original.Revision || i == 2 && decoded.Revision != original.Revision {
				t.Fatal("key-only envelope policy")
			}
			if i < 2 && decoded.Value.Secret.wire == original.Value.Secret.wire || i == 2 && decoded.Value.Secret.wire != original.Value.Secret.wire {
				t.Fatal("mixed rewrite selection")
			}
			value, e := Reveal(ctx, c, original.ID, "secret", decoded.Value.Secret)
			if e != nil || i < 2 && value != "retained logical value" || i == 2 && value != "already active" {
				t.Fatal("logical oracle", e)
			}
		}
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	trust := ArtifactTrust{ExpectedID: result.Backup, ExpectedManifestSHA256: result.ManifestSHA256, AllowOrdinaryCleartext: true, Options: o, MaxBytes: options.MaxBytes, MaxRecords: options.MaxRows}
	stagePath := filepath.Join(t.TempDir(), "pending-recovery")
	stage, e := engine.CreateArtifactDirectory(stagePath)
	if e != nil {
		t.Fatal(e)
	}
	planID, _ := NewOperationID()
	approvalID, _ := NewOperationID()
	generation, _ := NewStorageGenerationID()
	marker := engine.RecoveryMarker{Version: 1, Kind: "new-path", SourcePath: path, TargetPath: stagePath + "-activation", Plan: planID.String(), Artifact: result.Backup.String(), Approval: approvalID.String(), DatabaseID: current.Metadata().DatabaseID, SourceGeneration: current.Metadata().GenerationID, TargetGeneration: generation}
	if e = stage.WriteRecoveryMarker("restore.pending", marker); e != nil {
		t.Fatal(e)
	}
	if e = copyArtifactMain(ctx, filepath.Join(options.BackupPath, "snapshot"), stage, plan.data.MaxBytes); e != nil {
		t.Fatal(e)
	}
	if e = stage.Close(); e != nil {
		t.Fatal(e)
	}
	importPath := filepath.Join(t.TempDir(), "import-staging")
	importStage, e := engine.CreateArtifactDirectory(importPath)
	if e != nil {
		t.Fatal(e)
	}
	defer importStage.Close()
	importID, _ := NewOperationID()
	if e = writeArtifactFile(importStage, "import.pending", []byte(importID.String())); e != nil {
		t.Fatal(e)
	}
	if e = copyArtifactMain(ctx, filepath.Join(options.BackupPath, "snapshot"), importStage, plan.data.MaxBytes); e != nil {
		t.Fatal(e)
	}
	if e = importStage.Close(); e != nil {
		t.Fatal(e)
	}
	inspection, e := current.InspectKeyRetirement(ctx, old, []KeyDependency{{Kind: "Native", Path: options.BackupPath, Native: trust}, {Kind: "Logical", Path: logical.path, Logical: logicalTrust}, {Kind: "RecoveryStaging", Path: stagePath, ExpectedPlan: planID, Options: o}, {Kind: "ImportStaging", Path: importPath, ExpectedPlan: importID, Options: o}}, 100)
	if e != nil || !inspection.ProvidedDependenciesComplete || !inspection.UnknownExternalDependencies || !inspection.OwnerActionRequired || inspection.AutomaticRetirementAllowed || !inspection.Dependencies[0].Referenced {
		t.Fatal("retirement falsely safe", e)
	}
	if len(inspection.Dependencies) != 4 || !inspection.Dependencies[1].Referenced || !inspection.Dependencies[2].Referenced || !inspection.Dependencies[3].Referenced {
		t.Fatal("known export/recovery staging dependency omitted")
	}
	for _, usage := range inspection.Current.Keys {
		if usage.Key == old {
			t.Fatal("retained expired old ciphertext skipped")
		}
	}
	proof, _, e := VerifyBackup(ctx, options.BackupPath, trust)
	if e != nil {
		t.Fatal(e)
	}
	proof, _, e = RehearseBackup(ctx, proof, filepath.Join(t.TempDir(), "old-rehearsal"), trust)
	if e != nil {
		t.Fatal(e)
	}
	current.Close(ctx)
	rp, e := PlanRestore(ctx, proof, path, filepath.Join(t.TempDir(), "old-restored"), trust)
	if e != nil {
		t.Fatal(e)
	}
	restored, _, e := RestoreToNewPath(ctx, rp, approveRecovery(t, rp), trust)
	if e != nil {
		t.Fatal("authorized historical restore", e)
	}
	defer restored.Close(ctx)
	rc, e := BindCollection(restored, "app", "items", protectedSchema(t))
	if e != nil {
		t.Fatal(e)
	}
	retained, e := rc.Get(ctx, records[1].ID)
	if e != nil {
		t.Fatal(e)
	}
	value, e := Reveal(ctx, rc, retained.ID, "secret", retained.Value.Secret)
	if e != nil || value != "retained logical value" {
		t.Fatal(e)
	}
	if provider.usage(t).Attempts != before+2 {
		t.Fatal("historical restore reset nonce counter")
	}
}
func TestReencryptRollbackUnknownAndBudgetFailure(t *testing.T) {
	for _, kind := range []string{"rollback", "unknown", "budget", "policy", "reseal"} {
		t.Run(kind, func(t *testing.T) {
			ctx := context.Background()
			max := uint64(20)
			if kind == "budget" {
				max = 4
			}
			d, c, path, o, p, old, next, records := reencryptFixture(t, max)
			plan, approval, options := reencryptPlan(t, d, old, next)
			before := p.usage(t).Attempts
			if kind == "rollback" {
				d.migrationFault = func(phase string) error {
					if phase == "before-commit" {
						return errors.New("synthetic rollback")
					}
					return nil
				}
			}
			if kind == "unknown" {
				d.migrationFault = func(phase string) error {
					if phase == "after-commit-before-ack" {
						return errors.New("synthetic lost acknowledgement")
					}
					return nil
				}
			}
			if kind == "reseal" {
				d.migrationFault = func(phase string) error {
					if phase == "after-key-reservations" {
						d.keys.blocked.Store(true)
					}
					return nil
				}
			}
			if kind == "policy" {
				p.snapshot.Epoch, _ = NewOperationID()
				if e := d.RefreshKeys(ctx); e != nil {
					t.Fatal(e)
				}
			}
			result, e := d.ApplyMigration(ctx, plan, approval, options)
			if e == nil || result.Committed {
				t.Fatal("failure did not fail", result.State, e)
			}
			if kind == "unknown" {
				current, e := Open(ctx, path, o)
				if e != nil {
					t.Fatal(e)
				}
				defer current.Close(ctx)
				state, e := current.ReconcileMigration(ctx, plan)
				if e != nil || !state.KnownApplied {
					t.Fatal("unknown rekey reconciliation", state.State, e)
				}
			} else {
				if kind == "reseal" {
					if e = d.RefreshKeys(ctx); e != nil {
						t.Fatal(e)
					}
				}
				got, e := c.Get(ctx, records[1].ID)
				if e != nil || got.Revision != records[1].Revision || got.Value.Secret.wire != records[1].Value.Secret.wire {
					t.Fatal("failed rekey changed source", e)
				}
			}
			used := p.usage(t).Attempts
			if kind == "rollback" || kind == "unknown" || kind == "reseal" {
				if used != before+2 {
					t.Fatal("rollback refunded external reservation")
				}
			} else if used != before {
				t.Fatal("known rejected reservation/policy spent unexpected attempts")
			}
		})
	}
}

func TestReencryptUnavailableWrongKeyAndSnapshot(t *testing.T) {
	ctx := context.Background()
	d, _, _, _, provider, old, next, _ := reencryptFixture(t, 20)
	options := maintenanceFixture(t)
	unknown, _ := NewKeyID()
	for _, target := range []ReencryptTarget{{Namespace: "app", Collection: "items", Path: "secret", SourceKeys: []KeyID{old}, TargetKey: KeyID{}}, {Namespace: "app", Collection: "items", Path: "secret", SourceKeys: []KeyID{unknown}, TargetKey: next}, {Namespace: "app", Collection: "items", Path: "secret", SourceKeys: []KeyID{next}, TargetKey: old}} {
		if _, e := d.PlanReencrypt(ctx, []ReencryptTarget{target}, options, ""); e == nil {
			t.Fatal("unavailable/decrypt-only target accepted")
		}
	}
	plan, _, _ := reencryptPlan(t, d, old, next)
	snapshot, e := plan.Snapshot()
	if e != nil {
		t.Fatal(e)
	}
	loaded, e := RestoreMigrationPlan(snapshot, plan.Fingerprint(), plan.target, MigrationRegistry{})
	if e != nil || loaded.data.Reencrypt == nil {
		t.Fatal("key plan snapshot lost immutable policy", e)
	}
	saved := provider.snapshot.Keys
	provider.snapshot.Keys = append([]KeyMaterial(nil), saved[1:]...)
	provider.snapshot.Epoch, _ = NewOperationID()
	if e = d.RefreshKeys(ctx); e == nil {
		t.Fatal("missing historical key accepted with retained ciphertext")
	}
	if _, e = d.PlanReencrypt(ctx, []ReencryptTarget{{Namespace: "app", Collection: "items", Path: "secret", SourceKeys: []KeyID{old}, TargetKey: next}}, options, ""); e == nil {
		t.Fatal("failed policy used stale fallback")
	}
	provider.snapshot.Keys = saved
	provider.snapshot.Epoch, _ = NewOperationID()
	if e = d.RefreshKeys(ctx); e != nil {
		t.Fatal(e)
	}
}
