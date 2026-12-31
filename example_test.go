package ioedb_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	ioedb "github.com/dshkandevich/io-goedb"
)

func ExampleCollection() {
	type Item struct {
		Name    string `json:"name"`
		Enabled bool   `json:"enabled"`
	}
	schema, err := ioedb.NewSchema[Item](1).Field("name", ioedb.FieldOptions{Required: true, MinLength: 1}).Field("enabled", ioedb.FieldOptions{Required: true}).Build()
	if err != nil {
		panic(err)
	}
	manifest, err := schema.Manifest("app", "items")
	if err != nil {
		panic(err)
	}
	temp, err := os.MkdirTemp("", "ioedb-example-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(temp)
	ctx := context.Background()
	db, err := ioedb.Create(ctx, filepath.Join(temp, "db"), ioedb.Options{Name: "example", Manifest: manifest})
	if err != nil {
		panic(err)
	}
	defer db.Close(ctx)
	items, err := ioedb.BindCollection(db, "app", "items", schema)
	if err != nil {
		panic(err)
	}
	record, err := items.Insert(ctx, Item{Name: "first", Enabled: false}, ioedb.InsertOptions{})
	if err != nil {
		panic(err)
	}
	record.Value.Enabled = true
	record, err = items.Replace(ctx, record.ID, record.Revision, record.Value, ioedb.MutationContext{})
	if err != nil {
		panic(err)
	}
	fmt.Println(record.Value.Name, record.Value.Enabled)
	// Output: first true
}
