package ioedb

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ncruces/go-sqlite3"
	ioerrors "gitlab.p0w.ru/adm/go-libs/go-ioerrors"
)

type indexModel struct {
	Key      string           `json:"key"`
	Group    int64            `json:"group"`
	Active   bool             `json:"active"`
	Optional Presence[string] `json:"optional"`
	Nested   schemaNested     `json:"nested"`
}

func indexSchema(t *testing.T) Schema[indexModel] {
	t.Helper()
	s, e := NewSchema[indexModel](1).Field("key", FieldOptions{Required: true}).Field("group", FieldOptions{Required: true}).Field("active", FieldOptions{Required: true}).Field("optional", FieldOptions{Nullable: true}).Field("nested", FieldOptions{Required: true}).Field("nested.label", FieldOptions{Required: true}).Build()
	if e != nil {
		t.Fatal(e)
	}
	s, e = s.WithIndexes(IndexSpec{Name: "by_group", Fields: []IndexField{{Path: "group"}}}, IndexSpec{Name: "unique_active", Fields: []IndexField{{Path: "key", Collation: "NOCASE"}, {Path: "group"}}, Unique: true, Partial: []PartialPredicate{Partial("active", "Eq", true)}}, IndexSpec{Name: "nested_sort", Fields: []IndexField{{Path: "nested.label", Descending: true}}}, IndexSpec{Name: "optional_unique", Fields: []IndexField{{Path: "optional"}}, Unique: true, Presence: "NonNullOnly"})
	if e != nil {
		t.Fatal(e)
	}
	return s
}
func TestNativeIndexesConstraintsAndPlan(t *testing.T) {
	ctx := context.Background()
	schema := indexSchema(t)
	m, e := schema.Manifest("app", "items")
	if e != nil {
		t.Fatal(e)
	}
	p := filepath.Join(t.TempDir(), "db")
	d, e := Create(ctx, p, Options{Name: "indexes", Manifest: m})
	if e != nil {
		t.Fatal(e)
	}
	defer d.Close(ctx)
	c, e := BindCollection(d, "app", "items", schema)
	if e != nil {
		t.Fatal(e)
	}
	value := indexModel{Key: "Key", Group: 1, Active: true, Nested: schemaNested{"z"}}
	r, e := c.Insert(ctx, value, InsertOptions{})
	if e != nil {
		t.Fatal(e)
	}
	value.Key = "KEY"
	if _, e = c.Insert(ctx, value, InsertOptions{}); ioerrors.CodeOf(e) != ioerrors.CodeConflict {
		t.Fatal("NOCASE composite native unique", e)
	}
	value.Active = false
	if _, e = c.Insert(ctx, value, InsertOptions{}); e != nil {
		t.Fatal("partial excluded", e)
	}
	value.Active = true
	value.Group = 2
	if _, e = c.Insert(ctx, value, InsertOptions{}); e != nil {
		t.Fatal("distinct tuple", e)
	}
	value.Group = 3
	value.Optional = Presence[string]{Present: true, Null: true}
	if _, e = c.Insert(ctx, value, InsertOptions{}); e != nil {
		t.Fatal(e)
	}
	value.Group = 4
	if _, e = c.Insert(ctx, value, InsertOptions{}); e != nil {
		t.Fatal("native null distinct", e)
	}
	value.Group = 5
	value.Optional = Presence[string]{Present: true, Value: ""}
	if _, e = c.Insert(ctx, value, InsertOptions{}); e != nil {
		t.Fatal(e)
	}
	value.Group = 6
	if _, e = c.Insert(ctx, value, InsertOptions{}); ioerrors.CodeOf(e) != ioerrors.CodeConflict {
		t.Fatal("empty is not null", e)
	}
	got, e := c.Get(ctx, r.ID)
	if e != nil || got.Revision != r.Revision {
		t.Fatal("conflict corrupted row")
	}
	planned := false
	if e = d.engine.Read(ctx, func(conn *sqlite3.Conn) error {
		expr, _, _, e := scalarExpression(schema.desc.Fields, "group", "")
		if e != nil {
			return e
		}
		s, _, e := conn.Prepare("EXPLAIN QUERY PLAN SELECT id FROM " + c.binding.Physical + " WHERE " + expr + "=1")
		if e != nil {
			return e
		}
		defer s.Close()
		for s.Step() {
			if strings.Contains(s.ColumnText(3), c.binding.Indexes["by_group"].Physical) {
				planned = true
			}
		}
		return s.Err()
	}); e != nil || !planned {
		t.Fatal("native plan did not select index", e)
	}
	ids := map[string]IndexID{}
	for k, x := range c.binding.Indexes {
		if !x.ID.Valid() {
			t.Fatal("index ID")
		}
		ids[k] = x.ID
	}
	if e = d.Close(ctx); e != nil {
		t.Fatal(e)
	}
	d, e = Open(ctx, p, Options{Manifest: m})
	if e != nil {
		t.Fatal(e)
	}
	defer d.Close(ctx)
	for k, id := range ids {
		if d.catalog["app/items"].Indexes[k].ID != id {
			t.Fatal("index ID changed")
		}
	}
}
func TestIndexDriftAndInvalidDeclarations(t *testing.T) {
	ctx := context.Background()
	s := indexSchema(t)
	m, _ := s.Manifest("app", "items")
	p := filepath.Join(t.TempDir(), "db")
	d, e := Create(ctx, p, Options{Name: "drift", Manifest: m})
	if e != nil {
		t.Fatal(e)
	}
	name := d.catalog["app/items"].Indexes["by_group"].Physical
	if _, e = d.engine.Write(ctx, func(c *sqlite3.Conn) error { return c.Exec("DROP INDEX " + name) }); e != nil {
		t.Fatal(e)
	}
	d.Close(ctx)
	if db, e := Open(ctx, p, Options{Manifest: m}); e == nil {
		db.Close(ctx)
		t.Fatal("missing index silently rebuilt")
	}
	for _, x := range []IndexSpec{{Name: "bad", Fields: []IndexField{{Path: "key", Collation: "LOCALE"}}}, {Name: "bad", Fields: []IndexField{{Path: "nested"}}}, {Name: "bad", Fields: []IndexField{{Path: "key);DROP TABLE x"}}}, {Name: "bad", Fields: []IndexField{{Path: "group"}}, Partial: []PartialPredicate{Partial("group", "SQL", 1)}}} {
		if _, e = s.WithIndexes(x); e == nil {
			t.Fatal("unsupported declaration")
		}
	}
}
