package sqlite

import (
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ncruces/go-sqlite3"
	ioerrors "gitlab.p0w.ru/adm/go-libs/go-ioerrors"
)

func TestInspectBinaryIdentityAndUnsupportedModes(t *testing.T) {
	d, p := testDB(t)
	m := d.Metadata()
	if e := d.Read(testContext(t), func(c *sqlite3.Conn) error {
		s, _, e := c.Prepare("SELECT typeof(database_id),length(database_id),hex(database_id),typeof(generation_id),length(generation_id),hex(generation_id) FROM _ioedb_database")
		if e != nil {
			return e
		}
		defer s.Close()
		if !s.Step() {
			return errors.New("missing metadata")
		}
		if s.ColumnText(0) != "blob" || s.ColumnInt(1) != 16 || strings.ToLower(s.ColumnText(2)) != hex.EncodeToString(m.DatabaseID[:]) || s.ColumnText(3) != "blob" || s.ColumnInt(4) != 16 || strings.ToLower(s.ColumnText(5)) != hex.EncodeToString(m.GenerationID[:]) {
			return errors.New("noncanonical physical identity")
		}
		return s.Err()
	}); e != nil {
		t.Fatal(e)
	}
	if _, e := Inspect(testContext(t), p); e == nil {
		t.Fatal("Inspect bypassed active ownership")
	}
	closeDB(t, d)
	before, e := os.ReadFile(filepath.Join(p, "database.edb"))
	if e != nil {
		t.Fatal(e)
	}
	got, e := Inspect(testContext(t), p)
	if e != nil || got != m {
		t.Fatalf("inspect: %v", e)
	}
	after, e := os.ReadFile(filepath.Join(p, "database.edb"))
	if e != nil || string(after) != string(before) {
		t.Fatal("Inspect mutated main")
	}
	for _, mode := range []string{"ReadOnly", "Inspect", "Maintenance", "Recovery", "unknown"} {
		if db, e := Open(testContext(t), p, Options{Mode: mode}); e == nil || ioerrors.CodeOf(e) != "EDB_UNSUPPORTED_MODE" {
			if db != nil {
				db.Close(testContext(t))
			}
			t.Fatalf("mode %s: %v", mode, e)
		}
	}
	missing := filepath.Join(t.TempDir(), "absent")
	if _, e := Inspect(testContext(t), missing); e == nil {
		t.Fatal("missing inspected")
	}
	if _, e := os.Stat(missing); !errors.Is(e, os.ErrNotExist) {
		t.Fatal("Inspect created directory")
	}
	reopened, e := Open(testContext(t), p, Options{Mode: "ReadWrite"})
	if e != nil {
		t.Fatal(e)
	}
	closeDB(t, reopened)
}
