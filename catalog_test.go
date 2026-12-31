package ioedb

import (
	"context"
	"errors"
	engine "github.com/dshkandevich/io-goedb/internal/sqlite"
	"github.com/ncruces/go-sqlite3"
	"os"
	"path/filepath"
	"testing"
)

func TestCoreCatalogBindings(t *testing.T) {
	ctx := context.Background()
	m := testManifest(t)
	second := m.collections[0]
	second.Namespace = "other"
	second.Name = "items"
	second.NamespaceDescription = "second namespace"
	second.Description = "collection docs"
	second.Schema.Description = "schema docs"
	second.Schema.Fields[0].Description = "field docs"
	m, e := Compose(m, Manifest{collections: []collectionDef{second}})
	if e != nil {
		t.Fatal(e)
	}
	p := filepath.Join(t.TempDir(), "core")
	d, e := Create(ctx, p, Options{Name: "test", Manifest: m})
	if e != nil {
		t.Fatal(e)
	}
	if len(d.catalog) != 2 {
		t.Fatal("wrong collection count")
	}
	ids := map[string]catalogCollection{}
	for k, x := range d.catalog {
		ids[k] = x
		if !x.ID.Valid() || !x.SchemaID.Valid() || !x.NamespaceID.Valid() || len(x.Fields) != 1 || !x.Fields["value"].Valid() {
			t.Fatal("binding")
		}
	}
	if e = d.Close(ctx); e != nil {
		t.Fatal(e)
	}
	d, e = Open(ctx, p, Options{Manifest: m})
	if e != nil {
		t.Fatal(e)
	}
	for k, x := range ids {
		got := d.catalog[k]
		if got.ID != x.ID || got.SchemaID != x.SchemaID || got.NamespaceID != x.NamespaceID || got.Fields["value"] != x.Fields["value"] || got.Fingerprint != x.Fingerprint {
			t.Fatal("bindings changed")
		}
	}
	if e = d.Close(ctx); e != nil {
		t.Fatal(e)
	}
	changed := m
	changed.collections = append([]collectionDef(nil), m.collections...)
	changed.collections[0].Description = "new documentation"
	d, e = Open(ctx, p, Options{Manifest: changed})
	if e != nil {
		t.Fatal(e)
	}
	if len(d.Differences()) != 1 || d.Differences()[0].Kind != "DescriptionChanged" {
		t.Fatal("description compatibility")
	}
	d.Close(ctx)
	subset := Manifest{collections: m.collections[:1]}
	if _, e = Open(ctx, p, Options{Manifest: subset}); e == nil {
		t.Fatal("strict accepted extras")
	}
	d, e = Open(ctx, p, Options{Manifest: subset, Comparison: Required})
	if e != nil {
		t.Fatal(e)
	}
	if len(d.catalog) != 2 {
		t.Fatal("extra removed")
	}
	d.Close(ctx)
}
func TestCoreCatalogDriftNoRepair(t *testing.T) {
	for _, q := range []string{"DROP TABLE _ioedb_fields", "CREATE TABLE foreign_table(x)", "ALTER TABLE _ioedb_namespaces ADD COLUMN drift TEXT", "UPDATE _ioedb_schemas SET fingerprint='wrong'"} {
		t.Run(q, func(t *testing.T) {
			ctx := context.Background()
			p := filepath.Join(t.TempDir(), "core")
			m := testManifest(t)
			d, e := Create(ctx, p, Options{Name: "drift", Manifest: m})
			if e != nil {
				t.Fatal(e)
			}
			if _, e = d.engine.Write(ctx, func(c *sqlite3.Conn) error { return c.Exec(q) }); e != nil {
				t.Fatal(e)
			}
			if e = d.Close(ctx); e != nil {
				t.Fatal(e)
			}
			before, e := os.ReadFile(filepath.Join(p, "database.edb"))
			if e != nil {
				t.Fatal(e)
			}
			for range 2 {
				if db, err := Open(ctx, p, Options{Manifest: m}); err == nil {
					db.Close(ctx)
					t.Fatal("accepted drift")
				}
			}
			after, e := os.ReadFile(filepath.Join(p, "database.edb"))
			if e != nil || string(before) != string(after) {
				t.Fatal("preflight changed main")
			}
		})
	}
}
func TestCoreRejectFoundationAndAtomicBootstrap(t *testing.T) {
	ctx := context.Background()
	p := filepath.Join(t.TempDir(), "fdn")
	f, e := engine.Create(ctx, p, engine.Options{Name: "foundation"})
	if e != nil {
		t.Fatal(e)
	}
	if e = f.Close(ctx); e != nil {
		t.Fatal(e)
	}
	before, _ := os.ReadFile(filepath.Join(p, "database.edb"))
	if _, e = Open(ctx, p, Options{Manifest: testManifest(t)}); e == nil {
		t.Fatal("implicit upgrade")
	}
	after, _ := os.ReadFile(filepath.Join(p, "database.edb"))
	if string(before) != string(after) {
		t.Fatal("changed foundation")
	}
	p = filepath.Join(t.TempDir(), "failed")
	o := Options{Name: "failure", Manifest: testManifest(t)}.engineOptions()
	init := o.Bootstrap
	o.Bootstrap = func(c *sqlite3.Conn) error {
		if e := init(c); e != nil {
			return e
		}
		return c.Exec("CREATE TABLE _ioedb_fields(duplicate)")
	}
	if d, e := engine.Create(ctx, p, o); e == nil {
		d.Close(ctx)
		t.Fatal("partial Ready")
	}
	if d, e := Open(ctx, p, Options{Manifest: testManifest(t)}); e == nil {
		d.Close(ctx)
		t.Fatal("failed catalog became Ready")
	}
}
func TestManifestComposition(t *testing.T) {
	m := testManifest(t)
	if _, e := Compose(m, m); e == nil {
		t.Fatal("duplicate accepted")
	}
	second := m.collections[0]
	second.Namespace = "other"
	a, e := Compose(m, Manifest{collections: []collectionDef{second}})
	if e != nil {
		t.Fatal(e)
	}
	b, e := Compose(Manifest{collections: []collectionDef{second}}, m)
	if e != nil {
		t.Fatal(e)
	}
	if a.Fingerprint() != b.Fingerprint() {
		t.Fatal("order affects hash")
	}
	second.Description = "docs"
	c, e := Compose(m, Manifest{collections: []collectionDef{second}})
	if e != nil || a.Fingerprint() != c.Fingerprint() {
		t.Fatal("description affects hash")
	}
	snap, e := a.Snapshot()
	if e != nil || len(snap) == 0 {
		t.Fatal(e)
	}
}

func TestManifestStructuredMismatch(t *testing.T) {
	ctx := context.Background()
	d, _, p, o := basicDatabase(t)
	if e := d.Close(ctx); e != nil {
		t.Fatal(e)
	}
	changed := o.Manifest
	changed.collections = append([]collectionDef(nil), changed.collections...)
	changed.collections[0].Schema.Version++
	_, e := Open(ctx, p, Options{Manifest: changed})
	var mismatch *CompatibilityError
	if !errors.As(e, &mismatch) {
		t.Fatal("missing structured mismatch", e)
	}
	diff := mismatch.Differences()
	if len(diff) == 0 || diff[0].Kind != "VersionMismatch" {
		t.Fatal("version mismatch detail")
	}
	diff[0].Kind = "mutated"
	if mismatch.Differences()[0].Kind == "mutated" {
		t.Fatal("mutable diagnostic")
	}
}
