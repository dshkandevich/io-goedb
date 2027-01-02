package ioedb

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/ncruces/go-sqlite3"
)

type migrationV2 struct {
	Name  string           `json:"name"`
	Value int64            `json:"value"`
	Note  Presence[string] `json:"note"`
	Label string           `json:"label"`
}

func migrationSchemaV2(t *testing.T) Schema[migrationV2] {
	t.Helper()
	s, e := NewSchema[migrationV2](2).Field("name", FieldOptions{Required: true, MinLength: 1, Immutable: true}).Field("value", FieldOptions{Required: true}).Field("note", FieldOptions{Nullable: true}).Field("label", FieldOptions{Required: true, MinLength: 1}).Build()
	if e != nil {
		t.Fatal(e)
	}
	s, e = s.WithIndexes(IndexSpec{Name: "unique_value", Fields: []IndexField{{Path: "value"}}, Unique: true})
	if e != nil {
		t.Fatal(e)
	}
	return s
}
func migrationFixture(t *testing.T, d *Database) (MigrationPlan, MaintenanceApproval, MaintenanceOptions, Manifest) {
	t.Helper()
	target := migrationSchemaV2(t)
	one, e := target.Manifest("one", "items")
	if e != nil {
		t.Fatal(e)
	}
	other, _ := basicSchema(t).Manifest("two", "items")
	manifest, e := Compose(one, other)
	if e != nil {
		t.Fatal(e)
	}
	registration, e := RegisterTransform(basicSchema(t), target, TransformContract[basicModel, migrationV2]{Name: "v1-to-v2", Version: 1, Parameters: `{"delta":10}`, Apply: func(v basicModel, c TransformContext) (migrationV2, error) {
		return migrationV2{Name: v.Name, Value: v.Value + 10, Note: v.Note, Label: "migrated"}, nil
	}})
	if e != nil {
		t.Fatal(e)
	}
	registry, e := NewMigrationRegistry(registration)
	if e != nil {
		t.Fatal(e)
	}
	options := maintenanceFixture(t)
	plan, e := d.PlanMigration(context.Background(), manifest, []MigrationStep{{Namespace: "one", Collection: "items", Transform: "v1-to-v2", TransformVersion: 1}}, registry, options, "qualified bounded transform")
	if e != nil {
		t.Fatal("plan", e)
	}
	approval, e := ApproveMigration(plan, maintenanceAck(t))
	if e != nil {
		t.Fatal(e)
	}
	return plan, approval, options, manifest
}
func TestMigrationAtomicSchemaIndexLedgerAndStaleAccess(t *testing.T) {
	ctx := context.Background()
	d, c, path, o := basicDatabase(t)
	original := []Record[basicModel]{}
	for i := 0; i < 2; i++ {
		r, e := c.Insert(ctx, basicModel{Name: "retained", Value: int64(i), Note: Presence[string]{Present: true, Null: true}}, InsertOptions{Expiry: ExpiryOptions{TTL: time.Hour}})
		if e != nil {
			t.Fatal(e)
		}
		original = append(original, r)
	}
	page, e := c.Find(ctx, Select(All()).Limit(1).AllowScan())
	if e != nil || page.NextCursor == "" {
		t.Fatal(e)
	}
	plan, approval, options, target := migrationFixture(t, d)
	result, e := d.ApplyMigration(ctx, plan, approval, options)
	if e != nil || !result.Committed || !result.ReopenRequired || result.Rows != 2 {
		t.Fatal("apply", result.State, e)
	}
	if _, e = c.Get(ctx, original[0].ID); e == nil {
		t.Fatal("stale handle after schema switch")
	}
	if _, e = Open(ctx, path, o); e == nil {
		t.Fatal("old manifest opened target")
	}
	o.Manifest = target
	current, e := Open(ctx, path, o)
	if e != nil {
		t.Fatal("open target", e)
	}
	defer current.Close(ctx)
	collection, e := BindCollection(current, "one", "items", migrationSchemaV2(t))
	if e != nil {
		t.Fatal(e)
	}
	if current.Metadata().DatabaseID != plan.data.Source.Metadata.DatabaseID || current.Metadata().GenerationID != plan.data.Source.Metadata.GenerationID || current.Metadata().CatalogRevision != 2 || current.Metadata().RequiredCapabilities != migrationCapabilities {
		t.Fatal("migration identity/version axes")
	}
	for _, old := range original {
		got, e := collection.Get(ctx, old.ID)
		if e != nil || got.Value.Value != old.Value.Value+10 || got.Value.Label != "migrated" || got.Value.Note != old.Value.Note || !got.CreatedAt.Equal(old.CreatedAt) || !got.ExpiresAt.Equal(*old.ExpiresAt) || !got.UpdatedAt.Equal(plan.data.Time) || got.Revision == old.Revision || collection.ID() != c.ID() || collection.SchemaID() != c.SchemaID() {
			t.Fatal("oracle/envelope", e)
		}
		if _, e = collection.Replace(ctx, old.ID, old.Revision, got.Value, MutationContext{}); e == nil {
			t.Fatal("old CAS survived rewritten row")
		}
	}
	if _, e = collection.Find(ctx, Select(All()).Limit(1).AllowScan().After(page.NextCursor)); e == nil {
		t.Fatal("old cursor survived schema switch")
	}
	report, e := current.Verify(ctx, FullVerify, 10)
	if e != nil || !report.Passed {
		t.Fatal("actual target full verification", e)
	}
	e = current.engine.Read(ctx, func(c *sqlite3.Conn) error {
		entries, present, e := loadMigrationLedger(c)
		if e != nil {
			return e
		}
		if !present || len(entries) != 1 || entries[0].Plan != plan.ID() || entries[0].Fingerprint != plan.Fingerprint() || entries[0].Execution != result.Execution || entries[0].Backup != result.Backup || entries[0].Rows != 2 {
			t.Fatal("ledger not atomically bound")
		}
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	// The exact pre-migration native artifact remains externally trusted/restorable.
	trust := ArtifactTrust{ExpectedID: result.Backup, ExpectedManifestSHA256: result.ManifestSHA256, AllowOrdinaryCleartext: true, Options: Options{Manifest: planToSourceManifest(t)}, MaxBytes: options.MaxBytes, MaxRecords: options.MaxRows}
	if _, r, e := VerifyBackup(ctx, options.BackupPath, trust); e != nil || !r.Passed {
		t.Fatal("prior artifact lost", e)
	}
}
func planToSourceManifest(t *testing.T) Manifest {
	t.Helper()
	one, _ := basicSchema(t).Manifest("one", "items")
	two, _ := basicSchema(t).Manifest("two", "items")
	m, e := Compose(one, two)
	if e != nil {
		t.Fatal(e)
	}
	return m
}
func TestMigrationRollbackCatalogRecordsIndexesAndLedger(t *testing.T) {
	for _, phase := range []string{"after-shadow-records", "before-ledger", "before-commit", "native-ddl", "cancel"} {
		t.Run(phase, func(t *testing.T) {
			ctx := context.Background()
			d, c, _, o := basicDatabase(t)
			r, e := c.Insert(ctx, basicModel{Name: "unchanged", Value: 1}, InsertOptions{})
			if e != nil {
				t.Fatal(e)
			}
			plan, approval, options, _ := migrationFixture(t, d)
			applyCtx, cancel := context.WithCancel(ctx)
			defer cancel()
			sentinel := errors.New("synthetic boundary interruption")
			if phase == "native-ddl" {
				d.migrationNativeFault = func(c *sqlite3.Conn, _ string) error {
					return c.Exec("CREATE UNIQUE INDEX synthetic_failure ON nonexistent_relation(value)")
				}
			} else {
				d.migrationFault = func(p string) error {
					if phase == "cancel" && p == "before-commit" {
						cancel()
						return nil
					}
					if p == phase {
						return sentinel
					}
					return nil
				}
			}
			result, e := d.ApplyMigration(applyCtx, plan, approval, options)
			if e == nil || result.Committed || result.ReopenRequired || result.State != "RolledBack" {
				t.Fatal("not known rollback", result.State, e)
			}
			got, e := c.Get(ctx, r.ID)
			if e != nil || got.Revision != r.Revision || got.Value != r.Value {
				t.Fatal("partial record rewrite", e)
			}
			diff, e := d.DiffManifest(ctx, o.Manifest, Strict)
			if e != nil || !diff.Compatible || d.Metadata().CatalogRevision != 1 {
				t.Fatal("partial catalog switch", e)
			}
			e = d.engine.Read(ctx, func(c *sqlite3.Conn) error {
				entries, present, e := loadMigrationLedger(c)
				if e != nil {
					return e
				}
				if present || len(entries) > 0 {
					t.Fatal("rolled back ledger applied")
				}
				return nil
			})
			if e != nil {
				t.Fatal(e)
			}
			if _, e = os.Stat(options.BackupPath); e != nil {
				t.Fatal("verified preimage not retained", e)
			}
		})
	}
}
func TestMigrationApplyRepeatsDriftAndGenerationBeforeBackup(t *testing.T) {
	ctx := context.Background()
	d, c, path, o := basicDatabase(t)
	r1, e := c.Insert(ctx, basicModel{Name: "one", Value: 1}, InsertOptions{})
	if e != nil {
		t.Fatal(e)
	}
	r2, e := c.Insert(ctx, basicModel{Name: "two", Value: 2}, InsertOptions{})
	if e != nil {
		t.Fatal(e)
	}
	s, e := basicSchema(t).WithIndexes(IndexSpec{Name: "future_unique", Fields: []IndexField{{Path: "value"}}, Unique: true})
	if e != nil {
		t.Fatal(e)
	}
	one, _ := s.Manifest("one", "items")
	other, _ := basicSchema(t).Manifest("two", "items")
	target, _ := Compose(one, other)
	options := maintenanceFixture(t)
	plan, e := d.PlanMigration(ctx, target, []MigrationStep{{Namespace: "one", Collection: "items"}}, MigrationRegistry{}, options, "")
	if e != nil {
		t.Fatal(e)
	}
	approval, e := ApproveMigration(plan, maintenanceAck(t))
	if e != nil {
		t.Fatal(e)
	}
	if _, e = c.Replace(ctx, r2.ID, r2.Revision, basicModel{Name: "two", Value: r1.Value.Value}, MutationContext{}); e != nil {
		t.Fatal(e)
	}
	if _, e = d.ApplyMigration(ctx, plan, approval, options); e == nil {
		t.Fatal("new native unique collision ignored")
	}
	if _, e = os.Stat(options.BackupPath); !os.IsNotExist(e) {
		t.Fatal("backup before failed data preflight")
	}
	proof, trust := rehearseFixture(t, d, o)
	d.Close(ctx)
	rp, e := PlanRestore(ctx, proof, path, filepath.Join(t.TempDir(), "restored"), trust)
	if e != nil {
		t.Fatal(e)
	}
	restored, _, e := RestoreToNewPath(ctx, rp, approveRecovery(t, rp), trust)
	if e != nil {
		t.Fatal(e)
	}
	defer restored.Close(ctx)
	if _, e = restored.ApplyMigration(ctx, plan, approval, options); e == nil {
		t.Fatal("stale restore-generation approval applied")
	}
	if _, e = os.Stat(options.BackupPath); !os.IsNotExist(e) {
		t.Fatal("stale generation approval created backup")
	}
}

func TestMigrationStampAndIndexOnlyPreserveMetadata(t *testing.T) {
	for _, kind := range []string{"stamp", "index"} {
		t.Run(kind, func(t *testing.T) {
			ctx := context.Background()
			clock := &fakeClock{now: time.Date(2027, 1, 2, 12, 0, 0, 0, time.UTC), trusted: true}
			source := basicSchema(t)
			m, _ := source.Manifest("app", "items")
			o := Options{Name: "mechanical", Manifest: m, Clock: clock}
			path := filepath.Join(t.TempDir(), "db")
			d, e := Create(ctx, path, o)
			if e != nil {
				t.Fatal(e)
			}
			defer d.Close(ctx)
			c, e := BindCollection(d, "app", "items", source)
			if e != nil {
				t.Fatal(e)
			}
			records := []Record[basicModel]{}
			for i := 0; i < 3; i++ {
				options := InsertOptions{}
				if i == 0 {
					options.Expiry.TTL = time.Second
				}
				r, e := c.Insert(ctx, basicModel{Name: "retained", Value: int64(i)}, options)
				if e != nil {
					t.Fatal(e)
				}
				records = append(records, r)
			}
			page, e := c.Find(ctx, Select(All()).Limit(1).AllowScan())
			if e != nil || page.NextCursor == "" {
				t.Fatal(e)
			}
			clock.advance(2 * time.Second)
			target := source
			if kind == "stamp" {
				target.desc.Version = 2
			} else {
				target, e = target.WithIndexes(IndexSpec{Name: "by_value", Fields: []IndexField{{Path: "value"}}, Unique: true})
				if e != nil {
					t.Fatal(e)
				}
			}
			manifest, _ := target.Manifest("app", "items")
			options := maintenanceFixture(t)
			plan, e := d.PlanMigration(ctx, manifest, []MigrationStep{{Namespace: "app", Collection: "items"}}, MigrationRegistry{}, options, "")
			if e != nil {
				t.Fatal(e)
			}
			approval, e := ApproveMigration(plan, maintenanceAck(t))
			if e != nil {
				t.Fatal(e)
			}
			result, e := d.ApplyMigration(ctx, plan, approval, options)
			if e != nil || !result.Committed || result.Rows != 3 {
				t.Fatal("mechanical apply", result.State, e)
			}
			o.Manifest = manifest
			current, e := Open(ctx, path, o)
			if e != nil {
				t.Fatal(e)
			}
			defer current.Close(ctx)
			next, e := BindCollection(current, "app", "items", target)
			if e != nil {
				t.Fatal(e)
			}
			if _, e = next.Get(ctx, records[0].ID); !isMissingError(e) {
				t.Fatal("expired row revived", e)
			}
			e = current.engine.Read(ctx, func(c *sqlite3.Conn) error {
				for _, old := range records {
					got, e := readStored(c, next.binding, old.ID, current.Metadata().GenerationID)
					if e != nil {
						return e
					}
					if got.created != old.CreatedAt.UnixMicro() || got.updated != old.UpdatedAt.UnixMicro() || kind == "stamp" && got.revision == old.Revision || kind == "index" && got.revision != old.Revision {
						t.Fatal("mechanical metadata policy")
					}
					if old.ExpiresAt != nil && (got.expiry == nil || *got.expiry != old.ExpiresAt.UnixMicro()) {
						t.Fatal("absolute deadline changed")
					}
				}
				return nil
			})
			if e != nil {
				t.Fatal(e)
			}
			if _, e = next.Find(ctx, Select(All()).Limit(1).AllowScan().After(page.NextCursor)); e == nil {
				t.Fatal("stale cursor accepted after schema/index contract switch")
			}
		})
	}
}

type migrationCode string
type migrationCodecModel struct {
	Code migrationCode `json:"code"`
}

func migrationCodec(t *testing.T, version uint32) Registration {
	t.Helper()
	wire := "string"
	if version == 2 {
		wire = "int"
	}
	r, e := RegisterCodec(Codec[migrationCode]{Name: "migration-code", Version: version, Wire: wire, Capabilities: CodecCapabilities{Equality: true, Order: true, Index: true}, Validate: func(v migrationCode) error {
		if v != "alpha" && v != "beta" {
			return errors.New("synthetic invalid domain value")
		}
		return nil
	}, Encode: func(v migrationCode) (json.RawMessage, error) {
		if version == 1 {
			return json.Marshal(string(v))
		}
		if v == "alpha" {
			return []byte("1"), nil
		}
		return []byte("2"), nil
	}, Decode: func(raw json.RawMessage) (migrationCode, error) {
		if version == 1 {
			var s string
			e := json.Unmarshal(raw, &s)
			return migrationCode(s), e
		}
		var number int
		if e := json.Unmarshal(raw, &number); e != nil {
			return "", e
		}
		switch number {
		case 1:
			return "alpha", nil
		case 2:
			return "beta", nil
		}
		return "", errors.New("synthetic invalid code")
	}})
	if e != nil {
		t.Fatal(e)
	}
	return r
}
func TestMigrationActualCodecWireTransition(t *testing.T) {
	ctx := context.Background()
	registry, e := NewRegistry([]Registration{migrationCodec(t, 1), migrationCodec(t, 2)}, nil)
	if e != nil {
		t.Fatal(e)
	}
	schema := func(version uint32) Schema[migrationCodecModel] {
		wire := "string"
		if version == 2 {
			wire = "int"
		}
		s, e := NewSchema[migrationCodecModel](version).Field("code", FieldOptions{Required: true, Codec: "migration-code", CodecVersion: version, Wire: wire, Capabilities: CodecCapabilities{Equality: true, Order: true, Index: true}}).Build()
		if e != nil {
			t.Fatal(e)
		}
		s, e = s.WithRegistry(registry)
		if e != nil {
			t.Fatal(e)
		}
		s, e = s.WithIndexes(IndexSpec{Name: "unique_code", Fields: []IndexField{{Path: "code"}}, Unique: true})
		if e != nil {
			t.Fatal(e)
		}
		return s
	}
	source, target := schema(1), schema(2)
	manifest, _ := source.Manifest("app", "codes")
	o := Options{Name: "codec-transition", Manifest: manifest, Registry: registry}
	path := filepath.Join(t.TempDir(), "db")
	d, e := Create(ctx, path, o)
	if e != nil {
		t.Fatal(e)
	}
	defer d.Close(ctx)
	c, e := BindCollection(d, "app", "codes", source)
	if e != nil {
		t.Fatal(e)
	}
	r, e := c.Insert(ctx, migrationCodecModel{Code: "alpha"}, InsertOptions{})
	if e != nil {
		t.Fatal(e)
	}
	registration, e := RegisterTransform(source, target, TransformContract[migrationCodecModel, migrationCodecModel]{Name: "codec-wire", Version: 1, Apply: func(v migrationCodecModel, _ TransformContext) (migrationCodecModel, error) { return v, nil }})
	if e != nil {
		t.Fatal(e)
	}
	transforms, e := NewMigrationRegistry(registration)
	if e != nil {
		t.Fatal(e)
	}
	next, _ := target.Manifest("app", "codes")
	options := maintenanceFixture(t)
	plan, e := d.PlanMigration(ctx, next, []MigrationStep{{Namespace: "app", Collection: "codes", Transform: "codec-wire", TransformVersion: 1, UpdatedAtPolicy: "Mechanical"}}, transforms, options, "")
	if e != nil {
		t.Fatal(e)
	}
	approval, e := ApproveMigration(plan, maintenanceAck(t))
	if e != nil {
		t.Fatal(e)
	}
	result, e := d.ApplyMigration(ctx, plan, approval, options)
	if e != nil || !result.Committed {
		t.Fatal("codec apply", result.State, e)
	}
	o.Manifest = next
	current, e := Open(ctx, path, o)
	if e != nil {
		t.Fatal(e)
	}
	defer current.Close(ctx)
	collection, e := BindCollection(current, "app", "codes", target)
	if e != nil {
		t.Fatal(e)
	}
	got, e := collection.Get(ctx, r.ID)
	if e != nil || got.Value.Code != "alpha" || !got.UpdatedAt.Equal(r.UpdatedAt) || got.Revision == r.Revision {
		t.Fatal("logical codec/mechanical timestamp oracle", e)
	}
	e = current.engine.Read(ctx, func(c *sqlite3.Conn) error {
		stored, e := readStored(c, collection.binding, r.ID, current.Metadata().GenerationID)
		if e != nil {
			return e
		}
		if string(stored.raw) != `{"code":1}` {
			t.Fatal("wire did not change")
		}
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
}

func TestMigrationExclusiveAdmissionDuringQualifiedBackup(t *testing.T) {
	ctx := context.Background()
	d, c, path, o := basicDatabase(t)
	r, e := c.Insert(ctx, basicModel{Name: "exclusive", Value: 1}, InsertOptions{})
	if e != nil {
		t.Fatal(e)
	}
	independent, other, _, _ := basicDatabase(t)
	_ = independent
	plan, approval, options, target := migrationFixture(t, d)
	entered, proceed := make(chan struct{}), make(chan struct{})
	d.migrationFault = func(phase string) error {
		if phase == "after-exact-source-rehearsal" {
			close(entered)
			select {
			case <-proceed:
			case <-time.After(time.Second):
				return errors.New("synthetic test handshake timeout")
			}
		}
		return nil
	}
	type completion struct {
		result MaintenanceResult
		err    error
	}
	done := make(chan completion, 1)
	go func() { result, e := d.ApplyMigration(ctx, plan, approval, options); done <- completion{result, e} }()
	select {
	case <-entered:
	case value := <-done:
		t.Fatal("apply finished before barrier", value.result.State, value.err)
	case <-time.After(2 * time.Second):
		t.Fatal("maintenance barrier timeout")
	}
	if _, e = c.Get(ctx, r.ID); e == nil {
		t.Fatal("normal read admitted during incompatible migration")
	}
	if _, e = BindCollection(d, "one", "items", basicSchema(t)); e == nil {
		t.Fatal("typed handle bound during maintenance")
	}
	if _, e = other.Insert(ctx, basicModel{Name: "independent"}, InsertOptions{}); e != nil {
		t.Fatal("unrelated DB blocked", e)
	}
	close(proceed)
	value := <-done
	if value.err != nil || !value.result.Committed {
		t.Fatal(value.result.State, value.err)
	}
	o.Manifest = target
	current, e := Open(ctx, path, o)
	if e != nil {
		t.Fatal(e)
	}
	current.Close(ctx)
}

func TestMigrationLedgerSurvivesNativeAndLogicalRecovery(t *testing.T) {
	ctx := context.Background()
	d, c, path, o := basicDatabase(t)
	row, e := c.Insert(ctx, basicModel{Name: "history", Value: 1}, InsertOptions{})
	if e != nil {
		t.Fatal(e)
	}
	plan, approval, options, target := migrationFixture(t, d)
	if _, e = d.ApplyMigration(ctx, plan, approval, options); e != nil {
		t.Fatal(e)
	}
	o.Manifest = target
	current, e := Open(ctx, path, o)
	if e != nil {
		t.Fatal(e)
	}
	defer current.Close(ctx)
	logical, logicalTrust := exportFixture(t, current, o, true)
	if len(logical.manifest.Ledger) != 1 || logical.manifest.Ledger[0].Plan != plan.ID() {
		t.Fatal("logical recovery omitted immutable ledger")
	}
	logicalNative, logicalPolicy, e := PrepareLogicalRecovery(ctx, logical, filepath.Join(t.TempDir(), "logical-workspace"), logicalTrust)
	if e != nil {
		t.Fatal("logical history preparation", e)
	}
	native, nativePolicy := rehearseFixture(t, current, o)
	if e = current.Close(ctx); e != nil {
		t.Fatal(e)
	}
	nativePath := filepath.Join(t.TempDir(), "native-restored")
	rp, e := PlanRestore(ctx, native, path, nativePath, nativePolicy)
	if e != nil {
		t.Fatal(e)
	}
	restored, _, e := RestoreToNewPath(ctx, rp, approveRecovery(t, rp), nativePolicy)
	if e != nil {
		t.Fatal("native history restore", e)
	}
	check := func(db *Database) {
		t.Helper()
		if e := db.engine.Read(ctx, func(c *sqlite3.Conn) error {
			entries, present, e := loadMigrationLedger(c)
			if e != nil {
				return e
			}
			if !present || len(entries) != 1 || entries[0].Plan != plan.ID() || entries[0].Fingerprint != plan.Fingerprint() {
				t.Fatal("immutable ledger lost")
			}
			return nil
		}); e != nil {
			t.Fatal(e)
		}
	}
	check(restored)
	if e = restored.Close(ctx); e != nil {
		t.Fatal(e)
	}
	logicalPath := filepath.Join(t.TempDir(), "logical-restored")
	rp, e = PlanRestore(ctx, logicalNative, nativePath, logicalPath, logicalPolicy)
	if e != nil {
		t.Fatal(e)
	}
	logicalRestored, _, e := RestoreToNewPath(ctx, rp, approveRecovery(t, rp), logicalPolicy)
	if e != nil {
		t.Fatal("logical history restore", e)
	}
	defer logicalRestored.Close(ctx)
	check(logicalRestored)
	collection, e := BindCollection(logicalRestored, "one", "items", migrationSchemaV2(t))
	if e != nil {
		t.Fatal(e)
	}
	got, e := collection.Get(ctx, row.ID)
	if e != nil || got.Value.Value != 11 {
		t.Fatal("logical restored data", e)
	}
}
