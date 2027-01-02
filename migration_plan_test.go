package ioedb

import (
	"context"
	"github.com/ncruces/go-sqlite3"
	"os"
	"path/filepath"
	"testing"
)

func maintenanceFixture(t *testing.T) MaintenanceOptions {
	t.Helper()
	return MaintenanceOptions{BackupPath: filepath.Join(t.TempDir(), "backup"), RehearsalPath: filepath.Join(t.TempDir(), "rehearsal"), AllowOrdinaryCleartext: true}
}
func maintenanceAck(t *testing.T) MaintenanceAcknowledgement {
	t.Helper()
	id, e := NewOperationID()
	if e != nil {
		t.Fatal(e)
	}
	return MaintenanceAcknowledgement{WindowID: id, ApplicationQuiesced: true, OtherWritersExcluded: true, AcceptDestructive: true}
}
func TestProvisionAtomicAdditiveAndExplicitReopen(t *testing.T) {
	ctx := context.Background()
	d, c, path, o := basicDatabase(t)
	r, e := c.Insert(ctx, basicModel{Name: "retained"}, InsertOptions{})
	if e != nil {
		t.Fatal(e)
	}
	extra, _ := basicSchema(t).Manifest("one", "added")
	target, e := Compose(o.Manifest, extra)
	if e != nil {
		t.Fatal(e)
	}
	plan, e := d.PlanProvision(ctx, target)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = d.PlanProvision(ctx, extra); e == nil {
		t.Fatal("implicit existing drop")
	}
	if _, e = d.ApplyProvision(ctx, plan, MaintenanceApproval{}, maintenanceFixture(t)); e == nil {
		t.Fatal("unapproved provision")
	}
	approval, e := ApproveProvision(plan, maintenanceAck(t))
	if e != nil {
		t.Fatal(e)
	}
	result, e := d.ApplyProvision(ctx, plan, approval, maintenanceFixture(t))
	if e != nil || !result.Committed || !result.ReopenRequired || !result.Backup.Valid() {
		t.Fatal("provision", result.State, e)
	}
	if _, e = c.Get(ctx, r.ID); e == nil {
		t.Fatal("old handle admitted after catalog transition")
	}
	o.Manifest = target
	reopened, e := Open(ctx, path, o)
	if e != nil {
		t.Fatal(e)
	}
	defer reopened.Close(ctx)
	old, e := BindCollection(reopened, "one", "items", basicSchema(t))
	if e != nil {
		t.Fatal(e)
	}
	got, e := old.Get(ctx, r.ID)
	if e != nil || got.Value != r.Value || got.Revision != r.Revision || old.ID() != c.ID() {
		t.Fatal("existing data/identity changed", e)
	}
	added, e := BindCollection(reopened, "one", "added", basicSchema(t))
	if e != nil {
		t.Fatal(e)
	}
	if added.binding.NamespaceID != old.binding.NamespaceID {
		t.Fatal("existing namespace identity replaced")
	}
	if n, e := added.Count(ctx, Select(All()).AllowScan()); e != nil || n != 0 {
		t.Fatal("new collection not empty", e)
	}
	if reopened.Metadata().CatalogRevision != 2 {
		t.Fatal("catalog revision did not advance")
	}
}
func TestProvisionStaleCatalogPlanRejectedBeforeBackup(t *testing.T) {
	ctx := context.Background()
	d, _, path, o := basicDatabase(t)
	one, _ := basicSchema(t).Manifest("one", "newone")
	two, _ := basicSchema(t).Manifest("one", "newtwo")
	first, _ := Compose(o.Manifest, one)
	second, _ := Compose(o.Manifest, two)
	p1, e := d.PlanProvision(ctx, first)
	if e != nil {
		t.Fatal(e)
	}
	p2, e := d.PlanProvision(ctx, second)
	if e != nil {
		t.Fatal(e)
	}
	a1, e := ApproveProvision(p1, maintenanceAck(t))
	if e != nil {
		t.Fatal(e)
	}
	a2, e := ApproveProvision(p2, maintenanceAck(t))
	if e != nil {
		t.Fatal(e)
	}
	if _, e = d.ApplyProvision(ctx, p1, a1, maintenanceFixture(t)); e != nil {
		t.Fatal(e)
	}
	o.Manifest = first
	current, e := Open(ctx, path, o)
	if e != nil {
		t.Fatal(e)
	}
	defer current.Close(ctx)
	options := maintenanceFixture(t)
	if _, e = current.ApplyProvision(ctx, p2, a2, options); e == nil {
		t.Fatal("stale catalog approval accepted")
	}
	if _, e = os.Stat(options.BackupPath); !os.IsNotExist(e) {
		t.Fatal("backup ran under stale approval")
	}
}
func TestMigrationGenerationApprovalInvalidAfterRestore(t *testing.T) {
	ctx := context.Background()
	d, c, path, o := basicDatabase(t)
	if _, e := c.Insert(ctx, basicModel{Name: "same schema"}, InsertOptions{}); e != nil {
		t.Fatal(e)
	}
	schema := basicSchema(t)
	schema.desc.Version = 2
	target, _ := schema.Manifest("one", "items")
	other, _ := basicSchema(t).Manifest("two", "items")
	target, _ = Compose(target, other)
	options := maintenanceFixture(t)
	plan, e := d.PlanMigration(ctx, target, []MigrationStep{{Namespace: "one", Collection: "items"}}, MigrationRegistry{}, options, "")
	if e != nil {
		t.Fatal(e)
	}
	approval, e := ApproveMigration(plan, maintenanceAck(t))
	if e != nil {
		t.Fatal(e)
	}
	if e = d.CheckMigrationApproval(ctx, plan, approval); e != nil {
		t.Fatal(e)
	}
	proof, trust := rehearseFixture(t, d, o)
	if e = d.Close(ctx); e != nil {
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
	if restored.Metadata().DatabaseID != plan.data.Source.Metadata.DatabaseID || hash(restored.catalog) != plan.data.Source.Catalog {
		t.Fatal("fixture did not preserve source identity/descriptors")
	}
	if e = restored.CheckMigrationApproval(ctx, plan, approval); e == nil {
		t.Fatal("ADR216 stale generation approval accepted")
	}
	if _, e = os.Stat(options.BackupPath); !os.IsNotExist(e) {
		t.Fatal("guard performed migration backup")
	}
	newPlan, e := restored.PlanMigration(ctx, target, []MigrationStep{{Namespace: "one", Collection: "items"}}, MigrationRegistry{}, maintenanceFixture(t), "")
	if e != nil {
		t.Fatal(e)
	}
	newApproval, e := ApproveMigration(newPlan, maintenanceAck(t))
	if e != nil {
		t.Fatal(e)
	}
	if e = restored.CheckMigrationApproval(ctx, newPlan, newApproval); e != nil {
		t.Fatal(e)
	}
}

func TestMigrationDryRunConstraintsBoundsAndNoSourceMutation(t *testing.T) {
	for _, name := range []string{"rows", "unique", "invalid", "nondeterministic"} {
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			d, c, _, o := basicDatabase(t)
			records := make([]Record[basicModel], 2)
			for i := range records {
				r, e := c.Insert(ctx, basicModel{Name: "valid", Value: 0}, InsertOptions{})
				if e != nil {
					t.Fatal(e)
				}
				records[i] = r
			}
			schema := basicSchema(t)
			options := maintenanceFixture(t)
			step := MigrationStep{Namespace: "one", Collection: "items"}
			registry := MigrationRegistry{}
			if name == "rows" {
				options.MaxRows = 1
				schema.desc.Version = 2
			}
			if name == "unique" {
				var e error
				schema, e = schema.WithIndexes(IndexSpec{Name: "new_unique", Fields: []IndexField{{Path: "value"}}, Unique: true})
				if e != nil {
					t.Fatal(e)
				}
			}
			if name == "invalid" || name == "nondeterministic" {
				schema.desc.Version = 2
				counter := 0
				registration, e := RegisterTransform(basicSchema(t), schema, TransformContract[basicModel, basicModel]{Name: "fixture", Version: 1, Apply: func(v basicModel, _ TransformContext) (basicModel, error) {
					if name == "invalid" {
						v.Name = ""
					} else {
						counter++
						v.Value = int64(counter)
					}
					return v, nil
				}})
				if e != nil {
					t.Fatal(e)
				}
				registry, e = NewMigrationRegistry(registration)
				if e != nil {
					t.Fatal(e)
				}
				step.Transform = "fixture"
				step.TransformVersion = 1
			}
			next, _ := schema.Manifest("one", "items")
			other, _ := basicSchema(t).Manifest("two", "items")
			target, _ := Compose(next, other)
			if _, e := d.PlanMigration(ctx, target, []MigrationStep{step}, registry, options, ""); e == nil {
				t.Fatal("bad dry-run passed")
			}
			if _, e := os.Stat(options.BackupPath); !os.IsNotExist(e) {
				t.Fatal("dry-run wrote backup")
			}
			for _, r := range records {
				got, e := c.Get(ctx, r.ID)
				if e != nil || got.Revision != r.Revision || got.Value != r.Value {
					t.Fatal("dry-run changed source", e)
				}
			}
			diff, e := d.DiffManifest(ctx, o.Manifest, Strict)
			if e != nil || !diff.Compatible {
				t.Fatal("dry-run changed catalog", e)
			}
		})
	}
}
func TestMigrationSameGenerationDriftRepeatsActualPreflight(t *testing.T) {
	ctx := context.Background()
	d, c, _, _ := basicDatabase(t)
	r, e := c.Insert(ctx, basicModel{Name: "drift", Value: 1}, InsertOptions{})
	if e != nil {
		t.Fatal(e)
	}
	schema := basicSchema(t)
	schema.desc.Version = 2
	one, _ := schema.Manifest("one", "items")
	two, _ := basicSchema(t).Manifest("two", "items")
	target, _ := Compose(one, two)
	plan, e := d.PlanMigration(ctx, target, []MigrationStep{{Namespace: "one", Collection: "items"}}, MigrationRegistry{}, maintenanceFixture(t), "")
	if e != nil {
		t.Fatal(e)
	}
	approval, e := ApproveMigration(plan, maintenanceAck(t))
	if e != nil {
		t.Fatal(e)
	}
	if _, e = c.Replace(ctx, r.ID, r.Revision, basicModel{Name: "drift", Value: 2}, MutationContext{}); e != nil {
		t.Fatal(e)
	}
	if e = d.CheckMigrationApproval(ctx, plan, approval); e != nil {
		t.Fatal("ordinary drift invalidated compatible plan", e)
	}
}

func TestMigrationUniqueKeyMatchesNativeEquality(t *testing.T) {
	ctx := context.Background()
	d, _, _, _ := basicDatabase(t)
	cases := []struct{ name, one, two, collation, kind string }{
		{"ascii", `{"name":"Alpha"}`, `{"name":"ALPHA"}`, "NOCASE", "string"},
		{"binary-nul", `{"name":"a\u0000x"}`, `{"name":"a\u0000y"}`, "BINARY", "string"},
		{"nocase-nul", `{"name":"a\u0000x"}`, `{"name":"A\u0000y"}`, "NOCASE", "string"},
		{"nocase-nul-length", `{"name":"a\u0000x"}`, `{"name":"A\u0000yy"}`, "NOCASE", "string"},
		{"unicode", `{"name":"Ä"}`, `{"name":"ä"}`, "NOCASE", "string"},
		{"numeric-equal", `{"name":1}`, `{"name":1.0}`, "BINARY", "float"},
		{"numeric-precision", `{"name":9007199254740993}`, `{"name":9007199254740992.0}`, "BINARY", "float"},
	}
	for _, fixture := range cases {
		t.Run(fixture.name, func(t *testing.T) {
			if e := d.engine.Read(ctx, func(c *sqlite3.Conn) error {
				fields := []fieldDescriptor{{Path: "name", Kind: fixture.kind, Bits: 64}}
				index := IndexSpec{Name: "key", Version: 1, Unique: true, Presence: "AllValues", Fields: []IndexField{{Path: "name", Collation: fixture.collation}}}
				a, aa, e := migrationUniqueKey(c, index, fields, []byte(fixture.one))
				if e != nil {
					return e
				}
				b, bb, e := migrationUniqueKey(c, index, fields, []byte(fixture.two))
				if e != nil {
					return e
				}
				q := "SELECT (json_extract(?,'$.name') COLLATE " + fixture.collation + ")=(json_extract(?,'$.name') COLLATE " + fixture.collation + ")"
				s, _, e := c.Prepare(q)
				if e != nil {
					return e
				}
				defer s.Close()
				if e = s.BindText(1, fixture.one); e != nil {
					return e
				}
				if e = s.BindText(2, fixture.two); e != nil {
					return e
				}
				if !s.Step() {
					return s.Err()
				}
				equal := s.ColumnInt(0) == 1
				if !aa || !bb || (a == b) != equal {
					t.Fatal("dry-run key differs from actual SQLite equality")
				}
				return nil
			}); e != nil {
				t.Fatal(e)
			}
		})
	}
}

func TestProvisionBackupBudgetFailureKeepsSourceReady(t *testing.T) {
	ctx := context.Background()
	d, c, _, o := basicDatabase(t)
	for i := 0; i < 2; i++ {
		if _, e := c.Insert(ctx, basicModel{Name: "budget"}, InsertOptions{}); e != nil {
			t.Fatal(e)
		}
	}
	more, _ := basicSchema(t).Manifest("one", "added")
	target, _ := Compose(o.Manifest, more)
	plan, e := d.PlanProvision(ctx, target)
	if e != nil {
		t.Fatal(e)
	}
	approval, e := ApproveProvision(plan, maintenanceAck(t))
	if e != nil {
		t.Fatal(e)
	}
	options := maintenanceFixture(t)
	options.MaxRows = 1
	result, e := d.ApplyProvision(ctx, plan, approval, options)
	if e == nil || result.Committed || result.ReopenRequired {
		t.Fatal("unverified source backup permitted provision")
	}
	diff, e := d.DiffManifest(ctx, o.Manifest, Strict)
	if e != nil || !diff.Compatible || d.Metadata().CatalogRevision != 1 {
		t.Fatal("source not retained", e)
	}
	if _, e = BindCollection(d, "one", "added", basicSchema(t)); e == nil {
		t.Fatal("failed provision exposed new collection")
	}
}
