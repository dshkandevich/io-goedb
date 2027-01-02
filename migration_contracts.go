package ioedb

import (
	"context"
	"encoding/json"
	"reflect"
	"sort"
	"time"

	"github.com/ncruces/go-sqlite3"
)

// CompatibilityAxes keeps storage, application, artifact and engine axes distinct.
// Library identifies an unpublished candidate, never a fabricated release tag.
type CompatibilityAxes struct {
	Library, Driver, SQLite         string
	Format                          int
	CatalogRevision                 int64
	NativeArtifact, LogicalArtifact uint32
}

func (d *Database) Compatibility() CompatibilityAxes {
	return CompatibilityAxes{Library: "experimental-unreleased", Driver: "ncruces/go-sqlite3@v0.39.1", SQLite: "3.55.0", Format: d.Metadata().FormatVersion, CatalogRevision: d.Metadata().CatalogRevision, NativeArtifact: 1, LogicalArtifact: 1}
}

type CompatibilityClass string

const (
	Compatible            CompatibilityClass = "Compatible"
	HistoricalUnsupported CompatibilityClass = "HistoricalUnsupported"
	FutureUnsupported     CompatibilityClass = "FutureUnsupported"
	InvalidCompatibility  CompatibilityClass = "Invalid"
)

// ClassifyFormat does not authorize an upgrade. Historical experimental formats
// have no qualified migration path in this candidate; Inspect is metadata-only.
func ClassifyFormat(format int) CompatibilityClass {
	switch {
	case format == 4:
		return Compatible
	case format >= 1 && format < 4:
		return HistoricalUnsupported
	case format > 4:
		return FutureUnsupported
	default:
		return InvalidCompatibility
	}
}

type ManifestChange struct {
	Scope, Path, Kind, Action  string
	Collection                 CollectionID
	Field                      FieldID
	Expected, Actual           string
	Informational, Destructive bool
}
type ManifestDiff struct {
	Source            Metadata
	TargetFingerprint string
	Compatible        bool
	Changes           []ManifestChange
}

// DiffManifest reads actual catalog under a pinned snapshot. A diff never becomes
// executable approval and never infers an identity-preserving rename or data drop.
func (d *Database) DiffManifest(ctx context.Context, target Manifest, mode ComparisonMode) (out ManifestDiff, retErr error) {
	if e := rejectReentry(ctx, d); e != nil {
		return out, e
	}
	if mode != Strict && mode != Required {
		return out, rejection("INVALID_ARGUMENT")
	}
	target, e := Compose(target)
	if e != nil {
		return out, e
	}
	out.Source = d.Metadata()
	out.TargetFingerprint = target.Fingerprint()
	out.Compatible = true
	e = d.engine.Read(ctx, func(c *sqlite3.Conn) error {
		if e := d.engine.ValidateMetadata(c); e != nil {
			return e
		}
		actual, e := loadCatalog(c)
		if e != nil {
			return e
		}
		out.Changes = diffCatalog(actual, target, mode)
		for _, v := range out.Changes {
			if !v.Informational {
				out.Compatible = false
			}
		}
		return nil
	})
	return out, e
}
func descriptorWithoutIndexes(d descriptor) descriptor { d = semantic(d); d.Indexes = nil; return d }
func diffCatalog(actual map[string]catalogCollection, target Manifest, mode ComparisonMode) []ManifestChange {
	changes := []ManifestChange{}
	wanted := map[string]bool{}
	for _, want := range target.collections {
		name := want.Namespace + "/" + want.Name
		wanted[name] = true
		got, ok := actual[name]
		if !ok {
			changes = append(changes, ManifestChange{Scope: name, Kind: "Missing", Action: "AdditiveProvision", Expected: structural(want)})
			continue
		}
		if structural(want) == structural(got.Def) {
			if hash(want.Schema) != hash(got.Def.Schema) || want.Description != got.Def.Description || want.NamespaceDescription != got.Def.NamespaceDescription {
				changes = append(changes, ManifestChange{Scope: name, Collection: got.ID, Kind: "DescriptionOnly", Action: "ExplicitMetadata", Informational: true})
			}
			continue
		}
		if want.Schema.Version < got.Def.Schema.Version {
			changes = append(changes, ManifestChange{Scope: name, Collection: got.ID, Kind: "Downgrade", Action: "Unsupported", Expected: fmtInt(int(want.Schema.Version)), Actual: fmtInt(int(got.Def.Schema.Version))})
			continue
		}
		onlyIndexes := hash(descriptorWithoutIndexes(want.Schema)) == hash(descriptorWithoutIndexes(got.Def.Schema))
		kind, action := "SchemaChanged", "TypedTransform"
		if onlyIndexes {
			kind, action = "IndexesChanged", "IndexMigration"
		} else if want.Schema.Version == got.Def.Schema.Version {
			kind, action = "SchemaDrift", "Unsupported"
		}
		changes = append(changes, ManifestChange{Scope: name, Collection: got.ID, Kind: kind, Action: action, Expected: structural(want), Actual: structural(got.Def)})
		current := map[string]fieldDescriptor{}
		_ = visitFields(got.Def.Schema.Fields, func(f fieldDescriptor) error { current[f.Path] = f; return nil })
		_ = visitFields(want.Schema.Fields, func(f fieldDescriptor) error {
			old, exists := current[f.Path]
			change := "FieldAdded"
			if exists {
				delete(current, f.Path)
				if hash(old) == hash(f) {
					return nil
				}
				change = "FieldChanged"
				if old.Codec != f.Codec || old.CodecVersion != f.CodecVersion || old.Wire != f.Wire || old.Capabilities != f.Capabilities {
					change = "CodecOrCapabilityChanged"
				}
			}
			changes = append(changes, ManifestChange{Scope: name, Path: f.Path, Collection: got.ID, Field: got.Fields[f.Path], Kind: change, Action: action})
			return nil
		})
		for path := range current {
			changes = append(changes, ManifestChange{Scope: name, Path: path, Collection: got.ID, Field: got.Fields[path], Kind: "FieldRemoved", Action: action, Destructive: true})
		}
		for _, old := range got.Def.Schema.Indexes {
			if !old.Unique {
				continue
			}
			found := false
			for _, next := range want.Schema.Indexes {
				if next.Name == old.Name && next.Unique && hash(next) == hash(old) {
					found = true
				}
			}
			if !found {
				changes = append(changes, ManifestChange{Scope: name, Collection: got.ID, Kind: "UniqueGuaranteeRemoved", Action: "IndexMigration", Destructive: true})
			}
		}
	}
	for name, b := range actual {
		if wanted[name] {
			continue
		}
		changes = append(changes, ManifestChange{Scope: name, Collection: b.ID, Kind: "Extra", Action: "NoInferredDrop", Informational: mode == Required, Destructive: mode == Strict})
	}
	sort.Slice(changes, func(i, j int) bool {
		a, b := changes[i], changes[j]
		if a.Scope != b.Scope {
			return a.Scope < b.Scope
		}
		if a.Path != b.Path {
			return a.Path < b.Path
		}
		return a.Kind < b.Kind
	})
	return changes
}

// TransformContext contains fixed declared parameters/time and a detached envelope.
// Transforms must be pure, bounded and deterministic. No DB/provider/network IO.
type TransformContext struct {
	ID                   RecordID
	CreatedAt, UpdatedAt time.Time
	ExpiresAt            *time.Time
	Time                 time.Time
	Parameters           string
}
type TransformContract[S, T any] struct {
	Name       string
	Version    uint32
	Parameters string
	Apply      func(S, TransformContext) (T, error)
}
type TransformRegistration struct{ binding *transformBinding }
type transformBinding struct {
	name                       string
	version                    uint32
	parameters, source, target string
	sourceModel, targetModel   reflect.Type
	apply                      func([]byte, TransformContext) ([]byte, error)
}
type MigrationRegistry struct{ transforms map[string]*transformBinding }

// RegisterTransform records executable identity by declared name/version/parameters
// and source/target schema. It does not claim metadata hashes prove Go-code purity.
func RegisterTransform[S, T any](source Schema[S], target Schema[T], contract TransformContract[S, T]) (TransformRegistration, error) {
	if source.model == nil || target.model == nil || !validKey(contract.Name) || contract.Version == 0 || contract.Apply == nil || len(contract.Parameters) > 4096 {
		return TransformRegistration{}, rejection("EDB_TRANSFORM_INVALID")
	}
	if contract.Parameters != "" {
		v, e := strictJSON([]byte(contract.Parameters))
		if e != nil {
			return TransformRegistration{}, e
		}
		raw, e := json.Marshal(v)
		if e != nil || string(raw) != contract.Parameters {
			return TransformRegistration{}, rejection("EDB_TRANSFORM_INVALID")
		}
	}
	b := &transformBinding{name: contract.Name, version: contract.Version, parameters: contract.Parameters, source: hash(semantic(source.desc)), target: hash(semantic(target.desc)), sourceModel: source.model, targetModel: target.model}
	b.apply = func(raw []byte, meta TransformContext) (out []byte, err error) {
		defer func() {
			if recover() != nil {
				out = nil
				err = rejection("EDB_TRANSFORM_FAILED")
			}
		}()
		value, e := source.Decode(raw)
		if e != nil {
			return nil, e
		}
		meta.Parameters = contract.Parameters
		if meta.ExpiresAt != nil {
			copy := *meta.ExpiresAt
			meta.ExpiresAt = &copy
		}
		next, e := contract.Apply(value, meta)
		if e != nil {
			return nil, rejection("EDB_TRANSFORM_FAILED")
		}
		return target.Encode(next, false)
	}
	return TransformRegistration{b}, nil
}
func NewMigrationRegistry(registrations ...TransformRegistration) (MigrationRegistry, error) {
	r := MigrationRegistry{transforms: map[string]*transformBinding{}}
	for _, v := range registrations {
		if v.binding == nil {
			return MigrationRegistry{}, rejection("EDB_TRANSFORM_INVALID")
		}
		key := runtimeKey(v.binding.name, v.binding.version)
		if _, exists := r.transforms[key]; exists {
			return MigrationRegistry{}, rejection("EDB_TRANSFORM_CONFLICT")
		}
		r.transforms[key] = v.binding
	}
	return r, nil
}
