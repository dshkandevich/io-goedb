package ioedb_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	edb "github.com/dshkandevich/io-goedb"
)

func ExampleDatabase_PlanMigration() {
	ctx := context.Background()
	type item struct {
		Name string `json:"name"`
	}
	source, err := edb.NewSchema[item](1).Field("name", edb.FieldOptions{Required: true}).Build()
	mustBackupExample(err)
	target, err := edb.NewSchema[item](2).Field("name", edb.FieldOptions{Required: true}).Build()
	mustBackupExample(err)
	sourceManifest, err := source.Manifest("app", "items")
	mustBackupExample(err)
	targetManifest, err := target.Manifest("app", "items")
	mustBackupExample(err)
	root, err := os.MkdirTemp("", "ioedb-migration-example-")
	mustBackupExample(err)
	defer os.RemoveAll(root)
	path := filepath.Join(root, "database")
	options := edb.Options{Name: "explicit-migration", Manifest: sourceManifest}
	db, err := edb.Create(ctx, path, options)
	mustBackupExample(err)
	defer db.Close(ctx)
	collection, err := edb.BindCollection(db, "app", "items", source)
	mustBackupExample(err)
	row, err := collection.Insert(ctx, item{Name: "preserved"}, edb.InsertOptions{})
	mustBackupExample(err)
	maintenance := edb.MaintenanceOptions{BackupPath: filepath.Join(root, "backup"), RehearsalPath: filepath.Join(root, "rehearsal"), AllowOrdinaryCleartext: true}
	plan, err := db.PlanMigration(ctx, targetManifest, []edb.MigrationStep{{Namespace: "app", Collection: "items"}}, edb.MigrationRegistry{}, maintenance, "")
	mustBackupExample(err)
	// The application establishes its maintenance window and excludes all other
	// deployment writers; these booleans are acknowledgements, not distributed IAM.
	window, err := edb.NewOperationID()
	mustBackupExample(err)
	approval, err := edb.ApproveMigration(plan, edb.MaintenanceAcknowledgement{WindowID: window, ApplicationQuiesced: true, OtherWritersExcluded: true})
	mustBackupExample(err)
	result, err := db.ApplyMigration(ctx, plan, approval, maintenance)
	mustBackupExample(err)
	options.Manifest = targetManifest
	current, err := edb.Open(ctx, path, options)
	mustBackupExample(err)
	defer current.Close(ctx)
	migrated, err := edb.BindCollection(current, "app", "items", target)
	mustBackupExample(err)
	got, err := migrated.Get(ctx, row.ID)
	mustBackupExample(err)
	state, err := current.ReconcileMigration(ctx, plan)
	mustBackupExample(err)
	fmt.Println(result.Committed, state.State, got.SchemaVersion)
	// Output: true Applied 2
}
