package ioedb

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/ncruces/go-sqlite3"
)

func TestVerifyActualRecordsAndNoRepair(t *testing.T) {
	ctx := context.Background()
	d, c, p, _ := basicDatabase(t)
	if _, e := c.Insert(ctx, basicModel{Name: "valid", Value: 1}, InsertOptions{}); e != nil {
		t.Fatal(e)
	}
	quick, e := d.Verify(ctx, Quick, 10)
	if e != nil || !quick.Passed {
		t.Fatal("quick", quick, e)
	}
	full, e := d.Verify(ctx, FullVerify, 10)
	if e != nil || !full.Passed || full.Records != 1 {
		t.Fatal("full", full, e)
	}
	if e = d.Maintain(ctx, Optimize); e != nil {
		t.Fatal(e)
	}
	for _, mode := range []MaintenanceMode{Vacuum, IncrementalVacuum, RebuildIndexes, MaintenanceMode(255)} {
		if e = d.Maintain(ctx, mode); e == nil {
			t.Fatal("missing prereq accepted")
		}
	}
	if _, e = d.engine.Write(ctx, func(conn *sqlite3.Conn) error {
		return conn.Exec("UPDATE " + c.binding.Physical + " SET payload='{\"name\":123,\"value\":1}'")
	}); e != nil {
		t.Fatal(e)
	}
	before, e := os.ReadFile(filepath.Join(p, "database.edb"))
	if e != nil {
		t.Fatal(e)
	}
	full, e = d.Verify(ctx, FullVerify, 10)
	if e != nil || full.Passed {
		t.Fatal("corrupt logical record accepted", full, e)
	}
	after, _ := os.ReadFile(filepath.Join(p, "database.edb"))
	if string(before) != string(after) {
		t.Fatal("verification repaired/mutated main")
	}
}
