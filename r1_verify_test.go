package ioedb

import (
	"context"
	"fmt"
	"github.com/ncruces/go-sqlite3"
	"os"
	"path/filepath"
	"testing"
)

func TestR1VerifyMetadata(t *testing.T) {
	// Each fixture changes only a disposable owned DB through the retained test
	// seam. No verification write/repair, raw public API or tamper guarantee.
	cases := []struct{ name, sql string }{
		{"missing singleton", "DELETE FROM _ioedb_database"},
		{"invalid ID", "UPDATE _ioedb_database SET database_id=zeroblob(16)"},
		{"invalid generation", "UPDATE _ioedb_database SET generation_id=zeroblob(16)"},
		{"coherent previous format", `PRAGMA user_version=3; UPDATE _ioedb_database SET format_version=3,created_by='core-002',required_capabilities='["core.v1","indexes.v1"]'`},
		{"different DatabaseID", ""}, {"different GenerationID", ""},
		{"application ID", "PRAGMA application_id=1"},
		{"unsupported user version", "PRAGMA user_version=999"},
		{"supported but mismatched user version", "PRAGMA user_version=3"},
		{"invalid format version", "UPDATE _ioedb_database SET format_version=999"},
		{"mismatched format version", "UPDATE _ioedb_database SET format_version=3,created_by='core-002',required_capabilities='[\"core.v1\",\"indexes.v1\"]'"},
		{"missing capabilities", "UPDATE _ioedb_database SET required_capabilities='[]'"},
		{"invalid capabilities", "UPDATE _ioedb_database SET required_capabilities='invalid'"},
		{"unknown capability", "UPDATE _ioedb_database SET required_capabilities='[\"unknown.v1\"]'"},
		{"metadata schema mismatch", "ALTER TABLE _ioedb_database ADD COLUMN drift TEXT"},
	}
	for _, tc := range cases {
		for _, mode := range []VerifyMode{Quick, FullVerify} {
			t.Run(fmt.Sprintf("%s/mode%d", tc.name, mode), func(t *testing.T) {
				ctx := context.Background()
				d, _, path, _ := basicDatabase(t)
				sql := tc.sql
				switch tc.name {
				case "different DatabaseID":
					id, e := NewDatabaseID()
					if e != nil {
						t.Fatal(e)
					}
					sql = fmt.Sprintf("UPDATE _ioedb_database SET database_id=x'%x'", id[:])
				case "different GenerationID":
					id, e := NewStorageGenerationID()
					if e != nil {
						t.Fatal(e)
					}
					sql = fmt.Sprintf("UPDATE _ioedb_database SET generation_id=x'%x'", id[:])
				}
				if _, e := d.engine.Write(ctx, func(c *sqlite3.Conn) error { return c.Exec(sql) }); e != nil {
					t.Fatal(e)
				}
				before, e := os.ReadFile(filepath.Join(path, "database.edb"))
				if e != nil {
					t.Fatal(e)
				}
				walBefore, e := os.ReadFile(filepath.Join(path, "database.edb-wal"))
				if e != nil {
					t.Fatal(e)
				}
				report, e := d.Verify(ctx, mode, 10)
				if e != nil {
					t.Fatal(e)
				}
				if report.Passed {
					t.Fatalf("invalid metadata yielded PASS: %+v", report)
				}
				metadataFailed := false
				for _, check := range report.Checks {
					if check.Name == "DatabaseMetadata" && check.Status == "FAIL" {
						metadataFailed = true
					}
					if check.Name == "TTL" && check.Status == "PASS" {
						t.Fatal("TTL falsely passed before catalog check")
					}
				}
				if !metadataFailed {
					t.Fatalf("no explicit metadata failure: %+v", report)
				}
				after, e := os.ReadFile(filepath.Join(path, "database.edb"))
				if e != nil || string(before) != string(after) {
					t.Fatalf("Verify mutated main %v", e)
				}
				walAfter, e := os.ReadFile(filepath.Join(path, "database.edb-wal"))
				if e != nil || string(walBefore) != string(walAfter) {
					t.Fatalf("Verify mutated WAL %v", e)
				}

			})
		}
	}
}

func TestR1VerifyValidReopenAndBudget(t *testing.T) {
	ctx := context.Background()
	d, c, path, options := basicDatabase(t)
	for i := 0; i < 2; i++ {
		if _, e := c.Insert(ctx, basicModel{Name: fmt.Sprintf("valid%d", i)}, InsertOptions{}); e != nil {
			t.Fatal(e)
		}
	}
	check := func(d *Database) {
		t.Helper()
		for _, mode := range []VerifyMode{Quick, FullVerify} {
			report, e := d.Verify(ctx, mode, 2)
			if e != nil || !report.Passed {
				t.Fatalf("valid verify %+v %v", report, e)
			}
			metadataPassed := false
			for _, check := range report.Checks {
				if check.Name == "DatabaseMetadata" && check.Status == "PASS" {
					metadataPassed = true
				}
			}
			if !metadataPassed {
				t.Fatal("metadata not checked")
			}
		}
		report, e := d.Verify(ctx, FullVerify, 1)
		if e != nil || report.Passed {
			t.Fatalf("budget not enforced %+v %v", report, e)
		}
	}
	check(d)
	if e := d.Close(ctx); e != nil {
		t.Fatal(e)
	}
	reopened, e := Open(ctx, path, options)
	if e != nil {
		t.Fatal(e)
	}
	defer reopened.Close(ctx)
	check(reopened)
}
