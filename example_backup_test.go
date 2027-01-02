package ioedb_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	edb "github.com/dshkandevich/io-goedb"
)

// A standalone local application needs no scheduler or optional adapter. It must
// retain the expected manifest digest in a separately trusted application record.
func ExampleDatabase_Backup() {
	ctx := context.Background()
	type item struct {
		Name string `json:"name"`
	}
	schema, err := edb.NewSchema[item](1).Field("name", edb.FieldOptions{Required: true}).Build()
	mustBackupExample(err)
	manifest, err := schema.Manifest("app", "items")
	mustBackupExample(err)
	options := edb.Options{Name: "standalone", Manifest: manifest}
	root, err := os.MkdirTemp("", "ioedb-example-")
	mustBackupExample(err)
	defer os.RemoveAll(root)
	db, err := edb.Create(ctx, filepath.Join(root, "database"), options)
	mustBackupExample(err)
	defer db.Close(ctx)
	collection, err := edb.BindCollection(db, "app", "items", schema)
	mustBackupExample(err)
	_, err = collection.Insert(ctx, item{Name: "example"}, edb.InsertOptions{})
	mustBackupExample(err)
	captured, err := db.Backup(ctx, filepath.Join(root, "backup"), edb.BackupOptions{AllowOrdinaryCleartext: true})
	mustBackupExample(err)
	policy := edb.ArtifactTrust{ExpectedID: captured.ID, ExpectedManifestSHA256: captured.ManifestSHA256, AllowOrdinaryCleartext: true, Options: options}
	verified, report, err := edb.VerifyBackup(ctx, filepath.Join(root, "backup"), policy)
	mustBackupExample(err)
	rehearsed, _, err := edb.RehearseBackup(ctx, verified, filepath.Join(root, "rehearsal"), policy)
	mustBackupExample(err)
	fmt.Println(report.Passed, rehearsed.RestoreTested())
	// Output: true true
}
func mustBackupExample(err error) {
	if err != nil {
		panic(err)
	}
}
