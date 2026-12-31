package ioedb

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	ioerrors "gitlab.p0w.ru/adm/go-libs/go-ioerrors"
)

type basicModel struct {
	Name  string           `json:"name"`
	Value int64            `json:"value"`
	Note  Presence[string] `json:"note"`
}

func basicSchema(t *testing.T) Schema[basicModel] {
	t.Helper()
	s, e := NewSchema[basicModel](1).Field("name", FieldOptions{Required: true, MinLength: 1, Immutable: true}).Field("value", FieldOptions{Required: true}).Field("note", FieldOptions{Nullable: true}).Build()
	if e != nil {
		t.Fatal(e)
	}
	return s
}
func basicDatabase(t *testing.T) (*Database, *Collection[basicModel], string, Options) {
	t.Helper()
	s := basicSchema(t)
	m, e := s.Manifest("one", "items")
	if e != nil {
		t.Fatal(e)
	}
	other, e := s.Manifest("two", "items")
	if e != nil {
		t.Fatal(e)
	}
	m, e = Compose(m, other)
	if e != nil {
		t.Fatal(e)
	}
	o := Options{Name: "public-crud", Manifest: m}
	p := filepath.Join(t.TempDir(), "db")
	d, e := Create(context.Background(), p, o)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		if e := d.Close(ctx); e != nil {
			t.Error(e)
		}
	})
	c, e := BindCollection(d, "one", "items", s)
	if e != nil {
		t.Fatal(e)
	}
	return d, c, p, o
}
func TestPublicCRUDIsolationCASReopen(t *testing.T) {
	ctx := context.Background()
	d, c, p, o := basicDatabase(t)
	other, e := BindCollection(d, "two", "items", basicSchema(t))
	if e != nil {
		t.Fatal(e)
	}
	r, e := c.Insert(ctx, basicModel{Name: "item", Value: 1}, InsertOptions{})
	if e != nil {
		t.Fatal(e)
	}
	if !r.ID.Valid() || !r.Revision.Valid() || !r.CreatedAt.Equal(r.UpdatedAt) || r.SchemaVersion != 1 || r.ExpiresAt != nil {
		t.Fatal("envelope")
	}
	if yes, e := other.Exists(ctx, r.ID); yes || e != nil {
		t.Fatal("cross namespace leakage")
	}
	r.Value.Name = "detached"
	got, e := c.Get(ctx, r.ID)
	if e != nil || got.Value.Name != "item" {
		t.Fatal("not detached")
	}
	if _, e = c.Insert(ctx, basicModel{Name: "replacement"}, InsertOptions{ID: r.ID}); ioerrors.CodeOf(e) != ioerrors.CodeConflict {
		t.Fatal("duplicate overwritten", e)
	}
	if _, e = c.Replace(ctx, r.ID, r.Revision, basicModel{Name: "different", Value: 3}, MutationContext{}); e == nil {
		t.Fatal("immutable mutation")
	}
	updated, e := c.Replace(ctx, r.ID, r.Revision, basicModel{Name: "item", Value: 2}, MutationContext{Source: "test"})
	if e != nil {
		t.Fatal(e)
	}
	if updated.Revision == r.Revision || updated.CreatedAt != r.CreatedAt {
		t.Fatal("metadata")
	}
	if _, e = c.Replace(ctx, r.ID, r.Revision, basicModel{Name: "item", Value: 3}, MutationContext{}); e == nil {
		t.Fatal("stale CAS")
	}
	if e = c.Delete(ctx, r.ID, r.Revision, MutationContext{}); e == nil {
		t.Fatal("stale delete")
	}
	before := d.catalog["one/items"].ID
	if e = d.Close(ctx); e != nil {
		t.Fatal(e)
	}
	if _, e = c.Get(ctx, r.ID); e == nil {
		t.Fatal("closed handle")
	}
	if _, e = BindCollection(d, "one", "items", basicSchema(t)); e == nil {
		t.Fatal("closed bind")
	}
	reopened, e := Open(ctx, p, o)
	if e != nil {
		t.Fatal(e)
	}
	defer reopened.Close(ctx)
	c, e = BindCollection(reopened, "one", "items", basicSchema(t))
	if e != nil {
		t.Fatal(e)
	}
	if c.ID() != before {
		t.Fatal("collection ID changed")
	}
	got, e = c.Get(ctx, r.ID)
	if e != nil || got.Value.Value != 2 || got.Revision != updated.Revision {
		t.Fatal("reopen record")
	}
	text, e := got.Revision.MarshalText()
	if e != nil {
		t.Fatal(e)
	}
	parsed, e := ParseRevision(string(text))
	if e != nil || parsed != got.Revision {
		t.Fatal("token transport")
	}
	if e = c.Delete(ctx, got.ID, got.Revision, MutationContext{}); e != nil {
		t.Fatal(e)
	}
	if yes, e := c.Exists(ctx, got.ID); yes || e != nil {
		t.Fatal("delete")
	}
	again, e := c.Insert(ctx, basicModel{Name: "new incarnation"}, InsertOptions{ID: got.ID})
	if e != nil {
		t.Fatal(e)
	}
	if again.Revision == got.Revision {
		t.Fatal("ABA token reused")
	}
	if e = c.Delete(ctx, again.ID, got.Revision, MutationContext{}); e == nil {
		t.Fatal("ABA stale token accepted")
	}
}
func TestPublicMutationValidationCancelAndRollback(t *testing.T) {
	ctx := context.Background()
	d, c, _, _ := basicDatabase(t)
	id, _ := NewRecordID()
	if _, e := c.Insert(ctx, basicModel{Name: ""}, InsertOptions{ID: id}); e == nil {
		t.Fatal("invalid write")
	}
	if yes, e := c.Exists(ctx, id); yes || e != nil {
		t.Fatal("incidental invalid write")
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, e := c.Insert(cancelled, basicModel{Name: "cancel"}, InsertOptions{ID: id}); !errors.Is(e, context.Canceled) {
		t.Fatal("cancel cause", e)
	}
	if yes, _ := c.Exists(ctx, id); yes {
		t.Fatal("cancelled write")
	}
	wire, e := c.schema.Encode(basicModel{Name: "rolled-back"}, true)
	if e != nil {
		t.Fatal(e)
	}
	_, e = d.executeMutation(ctx, mutationRequest{kind: insertMutation, binding: c.binding, id: id, raw: wire}, MutationContext{}, func(storedRecord) error { return rejection("EDB_SYNTHETIC_FINALIZE_FAILURE") })
	if e == nil {
		t.Fatal("failed finalize committed")
	}
	if yes, e := c.Exists(ctx, id); yes || e != nil {
		t.Fatal("native INSERT rollback failed")
	}
	if _, e = c.Insert(ctx, basicModel{Name: "valid"}, InsertOptions{ID: id, Mutation: MutationContext{Source: string(make([]byte, 257))}}); e == nil {
		t.Fatal("context limit")
	}
	if yes, _ := c.Exists(ctx, id); yes {
		t.Fatal("context validation write")
	}
	r, e := c.Insert(ctx, basicModel{Name: "valid"}, InsertOptions{ID: id})
	if e != nil {
		t.Fatal(e)
	}
	otherGeneration, _ := NewStorageGenerationID()
	wrong := r.Revision
	wrong.generation = otherGeneration
	if _, e = c.Replace(ctx, id, wrong, basicModel{Name: "valid"}, MutationContext{}); e == nil {
		t.Fatal("generation fence")
	}
	type wrongType struct {
		Name  string           `json:"name"`
		Value int64            `json:"value"`
		Note  Presence[string] `json:"note"`
	}
	s, e := NewSchema[wrongType](1).Field("name", FieldOptions{Required: true, MinLength: 1, Immutable: true}).Field("value", FieldOptions{Required: true}).Field("note", FieldOptions{Nullable: true}).Build()
	if e != nil {
		t.Fatal(e)
	}
	if _, e = BindCollection(d, "one", "items", s); e == nil {
		t.Fatal("wrong model bound")
	}
}
func TestPublicValidatorMutationNoWrite(t *testing.T) {
	ctx := context.Background()
	s, reg := registryFixture(t)
	m, e := s.Manifest("app", "custom")
	if e != nil {
		t.Fatal(e)
	}
	d, e := Create(ctx, filepath.Join(t.TempDir(), "db"), Options{Name: "validators", Manifest: m, Registry: reg})
	if e != nil {
		t.Fatal(e)
	}
	defer d.Close(ctx)
	c, e := BindCollection(d, "app", "custom", s)
	if e != nil {
		t.Fatal(e)
	}
	r, e := c.Insert(ctx, registryModel{"abc", 1, 2}, InsertOptions{})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = c.Replace(ctx, r.ID, r.Revision, registryModel{"abc", 3, 2}, MutationContext{}); e == nil {
		t.Fatal("cross-field invalid candidate")
	}
	got, e := c.Get(ctx, r.ID)
	if e != nil || got.Revision != r.Revision || got.Value.Min != 1 {
		t.Fatal("validator incidental write")
	}
}
