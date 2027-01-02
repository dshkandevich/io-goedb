package ioedb

import (
	"context"
	"testing"
	"time"
)

func TestMigrationReadOnlyDiffAndVersionAxes(t *testing.T) {
	ctx := context.Background()
	d, c, _, o := basicDatabase(t)
	r, e := c.Insert(ctx, basicModel{Name: "unchanged"}, InsertOptions{})
	if e != nil {
		t.Fatal(e)
	}
	axes := d.Compatibility()
	if axes.Format != 4 || axes.CatalogRevision != 1 || axes.NativeArtifact != 1 || axes.LogicalArtifact != 1 || ClassifyFormat(1) != HistoricalUnsupported || ClassifyFormat(5) != FutureUnsupported {
		t.Fatal("version axes")
	}
	diff, e := d.DiffManifest(ctx, o.Manifest, Strict)
	if e != nil || !diff.Compatible || len(diff.Changes) != 0 {
		t.Fatal(diff, e)
	}
	target := o.Manifest
	target.collections = append([]collectionDef(nil), target.collections...)
	target.collections[0].Description = "document only"
	diff, e = d.DiffManifest(ctx, target, Strict)
	if e != nil || !diff.Compatible || len(diff.Changes) != 1 || !diff.Changes[0].Informational {
		t.Fatal("description", e)
	}
	single, _ := basicSchema(t).Manifest("one", "items")
	diff, e = d.DiffManifest(ctx, single, Required)
	if e != nil || !diff.Compatible || len(diff.Changes) != 1 || diff.Changes[0].Action != "NoInferredDrop" {
		t.Fatal("required extra", e)
	}
	diff, e = d.DiffManifest(ctx, single, Strict)
	if e != nil || diff.Compatible || !diff.Changes[0].Destructive {
		t.Fatal("strict extra", e)
	}
	more, _ := basicSchema(t).Manifest("three", "items")
	target, e = Compose(o.Manifest, more)
	if e != nil {
		t.Fatal(e)
	}
	diff, e = d.DiffManifest(ctx, target, Strict)
	if e != nil || diff.Compatible || diff.Changes[0].Action != "AdditiveProvision" {
		t.Fatal("provision diff", e)
	}
	got, e := c.Get(ctx, r.ID)
	if e != nil || got.Revision != r.Revision || got.Value != r.Value {
		t.Fatal("read-only diff mutated data", e)
	}
}
func TestMigrationTransformTypedRegistryAndPurityContract(t *testing.T) {
	source := basicSchema(t)
	target := source
	target.desc.Version = 2
	registration, e := RegisterTransform(source, target, TransformContract[basicModel, basicModel]{Name: "increment", Version: 1, Parameters: `{"delta":1}`, Apply: func(v basicModel, c TransformContext) (basicModel, error) { v.Value++; return v, nil }})
	if e != nil {
		t.Fatal(e)
	}
	registry, e := NewMigrationRegistry(registration)
	if e != nil || len(registry.transforms) != 1 {
		t.Fatal(e)
	}
	if _, e = NewMigrationRegistry(registration, registration); e == nil {
		t.Fatal("duplicate transform identity")
	}
	raw, e := source.Encode(basicModel{Name: "typed", Value: 7}, false)
	if e != nil {
		t.Fatal(e)
	}
	id, _ := NewRecordID()
	now := time.Now().UTC().Truncate(time.Microsecond)
	out, e := registration.binding.apply(raw, TransformContext{ID: id, Time: now})
	if e != nil {
		t.Fatal(e)
	}
	got, e := target.Decode(out)
	if e != nil || got.Value != 8 {
		t.Fatal("typed transform", e)
	}
	panicRegistration, e := RegisterTransform(source, target, TransformContract[basicModel, basicModel]{Name: "panic", Version: 1, Apply: func(basicModel, TransformContext) (basicModel, error) { panic("synthetic sensitive text") }})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = panicRegistration.binding.apply(raw, TransformContext{}); e == nil || e.Error() == "synthetic sensitive text" {
		t.Fatal("panic sanitation")
	}
}
