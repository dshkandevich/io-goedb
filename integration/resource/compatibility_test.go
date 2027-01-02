package resource

import (
	sdk "gitlab.p0w.ru/adm/go-libs/go-ioresource"
	"testing"
	"time"
)

type spec struct {
	Size int `json:"size"`
}
type status struct {
	Ready bool `json:"ready"`
}

// TestReleasedStatusGenerationRoundtripBlocker is a diagnostic contract test,
// not evidence of a working adapter. It pins the released incompatibility:
// an ordinary public mutation returns a state that public restore rejects.
// A future qualified SDK fix must update this diagnostic and add successful
// lossless persistence tests before C008-AC-15/18/19 can pass.
func TestReleasedStatusGenerationRoundtripBlocker(t *testing.T) {
	typ, e := sdk.ParseType("example.io/v1", "Widget")
	if e != nil {
		t.Fatal(e)
	}
	d, e := sdk.NewDescriptor[spec, status](sdk.DescriptorConfig[spec, status]{Type: typ, ScopeLevel: sdk.ScopeLevelGlobal, StatusMode: sdk.StatusOptional,
		Spec:   sdk.SpecContract[spec]{Clone: func(v spec) spec { return v }, Validate: func(spec) sdk.ValidationResult { return sdk.ValidationResult{} }},
		Status: sdk.StatusContract[status]{Enabled: true, Clone: func(v status) status { return v }, Validate: func(status) sdk.ValidationResult { return sdk.ValidationResult{} }},
	})
	if e != nil {
		t.Fatal(e)
	}
	name, _ := sdk.ParseName("fixture")
	md, e := sdk.NewDefinitionMetadata(name, sdk.GlobalScope(), sdk.Labels{}, sdk.Annotations{})
	if e != nil {
		t.Fatal(e)
	}
	def, issues, e := d.PrepareDefinition(sdk.DefinitionData[spec]{Type: typ, Metadata: md, Spec: spec{Size: 1}})
	if e != nil || issues.HasErrors() {
		t.Fatal("prepare", e)
	}
	sh, e := sdk.HashSpec(def)
	if e != nil {
		t.Fatal(e)
	}
	dh, e := sdk.HashDefinition(def)
	if e != nil {
		t.Fatal(e)
	}
	id, e := sdk.NewID()
	if e != nil {
		t.Fatal(e)
	}
	rev, e := sdk.NewRevisionID()
	if e != nil {
		t.Fatal(e)
	}
	now := time.Date(2027, 1, 2, 12, 0, 0, 0, time.UTC)
	r, issues, e := sdk.RestoreResource(d, sdk.ResourceSnapshotData[spec, status]{ID: id, Definition: def, Generation: 1, RevisionID: rev, SpecHash: sh, DefinitionHash: dh, CreatedAt: now, DefinitionUpdatedAt: now})
	if e != nil || issues.HasErrors() {
		t.Fatal("initial restore", e)
	}
	zero := r.Status().Version()
	r, _, issues, e = sdk.SetStatus(d, r, sdk.StatusData[status]{Value: status{Ready: true}}, sdk.StatusPreconditions{ExpectedStatusVersion: &zero, ExpectedGeneration: 1}, sdk.StatusMutationContext{Now: now.Add(time.Second)}, sdk.DiffOptions{})
	if e != nil || issues.HasErrors() {
		t.Fatal("set status", e)
	}
	snapshot := func(r sdk.Resource[spec, status]) sdk.ResourceSnapshotData[spec, status] {
		value, _ := r.Status().Value()
		observed, _ := r.Status().ObservedGeneration()
		requested, _ := r.Lifecycle().DeletionRequestedAt()
		return sdk.ResourceSnapshotData[spec, status]{ID: r.ID(), Definition: r.Definition(), Generation: r.Generation(), RevisionID: r.RevisionID(), SpecHash: r.SpecHash(), DefinitionHash: r.DefinitionHash(), CreatedAt: r.CreatedAt(), DefinitionUpdatedAt: r.DefinitionUpdatedAt(), Owners: r.Owners(), OwnershipVersion: r.OwnershipVersion(), Status: sdk.StatusSnapshotData[status]{Present: r.Status().Present(), Version: r.Status().Version(), ObservedGeneration: observed, UpdatedAt: r.Status().UpdatedAt(), Hash: r.Status().Hash(), Value: value}, Lifecycle: sdk.LifecycleSnapshotData{State: r.Lifecycle().State(), Version: r.Lifecycle().Version(), DeletionRequestedAt: requested, Guards: r.Lifecycle().Guards()}}
	}
	if _, issues, e = sdk.RestoreResource(d, snapshot(r)); e != nil || issues.HasErrors() {
		t.Fatal("positive same-generation roundtrip", e)
	}
	nextRev, e := sdk.NewRevisionID()
	if e != nil {
		t.Fatal(e)
	}
	updated, revision, result, issues, e := sdk.ReplaceDefinition(d, r, sdk.DefinitionData[spec]{Type: typ, Metadata: md, Spec: spec{Size: 2}}, sdk.DefinitionPreconditions{}, sdk.DefinitionMutationContext{NewRevisionID: nextRev, Now: now.Add(2 * time.Second)}, sdk.DiffOptions{})
	if e != nil || issues.HasErrors() || result.Noop() || revision == nil {
		t.Fatal("ordinary definition mutation", e)
	}
	observed, ok := updated.Status().ObservedGeneration()
	if updated.Generation() != 2 || !ok || observed != 1 || !updated.Status().Present() || updated.Status().Version() != r.Status().Version() || updated.Status().Hash() != r.Status().Hash() {
		t.Fatal("release no longer has the diagnosed transition; requalify")
	}
	_, _, e = sdk.RestoreResource(d, snapshot(updated))
	if e == nil {
		t.Fatal("release no longer rejects the lossless snapshot; requalify")
	}
	t.Log("CONFIRMED: generation=2, present status observedGeneration=1; lossless RestoreResource rejected")
	version := updated.Status().Version()
	noop, noopResult, issues, e := sdk.SetStatus(d, updated, sdk.StatusData[status]{Value: status{Ready: true}}, sdk.StatusPreconditions{ExpectedStatusVersion: &version, ExpectedGeneration: 2}, sdk.StatusMutationContext{Now: now.Add(3 * time.Second)}, sdk.DiffOptions{})
	if e != nil || issues.HasErrors() || !noopResult.Noop() {
		t.Fatal("same-value status diagnostic", e)
	}
	if observed, _ = noop.Status().ObservedGeneration(); observed != 1 {
		t.Fatal("same-value semantics changed; requalify")
	}
	t.Log("CONFIRMED: same-value SetStatus is no-op and retains observedGeneration=1")
}
