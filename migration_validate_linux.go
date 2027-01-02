package ioedb

// validateMigrationRuntime repeats constructor invariants for declarative reloaded
// plans. A trusted snapshot fingerprint is not permission to bypass forward-only
// versions, stable identity, scope, protection or destructive acknowledgement.
func validateMigrationRuntime(actual map[string]catalogCollection, p MigrationPlan, registry Registry) error {
	if (p.data.Intent != "Schema" || p.data.Reencrypt != nil) && (p.data.Intent != "Reencrypt" || p.data.Reencrypt == nil) {
		return rejection("EDB_MIGRATION_INTENT")
	}
	if len(actual) != len(p.target.collections) || len(p.data.Fields) != len(actual) || len(p.data.Indexes) != len(actual) {
		return rejection("EDB_MIGRATION_SCOPE")
	}
	targets, e := migrationTargets(actual, p, registry)
	if e != nil {
		return e
	}
	declared := map[string]bool{}
	sourceFields := map[FieldID]bool{}
	sourceIndexes := map[IndexID]bool{}
	for _, b := range actual {
		for _, id := range b.Fields {
			sourceFields[id] = true
		}
		for _, x := range b.Indexes {
			sourceIndexes[x.ID] = true
		}
	}
	allFields := map[FieldID]bool{}
	allIndexes := map[IndexID]bool{}
	destructive := false
	refIndex := 0
	for _, step := range p.data.Steps {
		name := step.Namespace + "/" + step.Collection
		if declared[name] || !validKey(step.Namespace) || !validKey(step.Collection) || step.UpdatedAtPolicy != "" && step.UpdatedAtPolicy != "Logical" && step.UpdatedAtPolicy != "Mechanical" {
			return rejection("EDB_MIGRATION_STEPS")
		}
		declared[name] = true
		old, ok := actual[name]
		next, exists := targets[name]
		if !ok || !exists {
			return rejection("EDB_MIGRATION_SCOPE")
		}
		if next.Def.Schema.Version < old.Def.Schema.Version {
			return rejection("EDB_MIGRATION_DOWNGRADE")
		}
		if hash(descriptorWithoutIndexes(next.Def.Schema)) != hash(descriptorWithoutIndexes(old.Def.Schema)) && next.Def.Schema.Version == old.Def.Schema.Version {
			return rejection("EDB_SCHEMA_DRIFT")
		}
		if step.Transform != "" {
			destructive = true
			b := p.registry.transforms[runtimeKey(step.Transform, step.TransformVersion)]
			if b == nil || b.source != hash(semantic(old.Def.Schema)) || b.target != hash(semantic(next.Def.Schema)) {
				return rejection("EDB_TRANSFORM_MISMATCH")
			}
			if refIndex >= len(p.data.Transforms) || p.data.Transforms[refIndex] != (TransformReference{b.name, b.version, b.parameters, b.source, b.target}) {
				return rejection("EDB_TRANSFORM_MISMATCH")
			}
			refIndex++
		}
	}
	if refIndex != len(p.data.Transforms) {
		return rejection("EDB_TRANSFORM_MISMATCH")
	}
	for name, next := range targets {
		old := actual[name]
		mappings := map[string]string{}
		for _, step := range p.data.Steps {
			if step.Namespace+"/"+step.Collection == name {
				mappings = step.FieldMapping
			}
		}
		count := 0
		if e = visitFields(next.Def.Schema.Fields, func(f fieldDescriptor) error {
			count++
			id := next.Fields[f.Path]
			if !id.Valid() || allFields[id] {
				return rejection("EDB_MIGRATION_FIELD_MAPPING")
			}
			allFields[id] = true
			source := f.Path
			if mapped, ok := mappings[f.Path]; ok {
				source = mapped
			}
			expected, existed := old.Fields[source]
			if existed {
				if id != expected {
					return rejection("EDB_MIGRATION_FIELD_MAPPING")
				}
			} else {
				if _, mapped := mappings[f.Path]; mapped || sourceFields[id] {
					return rejection("EDB_MIGRATION_FIELD_MAPPING")
				}
			}
			if f.Kind == "protected" {
				sourceField, e := protectedField(old.Def.Schema.Fields, source)
				if e != nil || sourceField.Protection.Purpose != f.Protection.Purpose || hash(protectedTypeContract(sourceField.Protection.Logical)) != hash(protectedTypeContract(f.Protection.Logical)) {
					return rejection("EDB_PROTECTED_MIGRATION_UNSUPPORTED")
				}
			}
			return nil
		}); e != nil {
			return e
		}
		if count != len(next.Fields) {
			return rejection("EDB_MIGRATION_FIELD_MAPPING")
		}
		for path := range mappings {
			if _, ok := next.Fields[path]; !ok {
				return rejection("EDB_MIGRATION_FIELD_MAPPING")
			}
		}
		if len(next.Indexes) != len(next.Def.Schema.Indexes) {
			return rejection("EDB_MIGRATION_INDEX_ID")
		}
		for _, spec := range next.Def.Schema.Indexes {
			x := next.Indexes[spec.Name]
			if !x.ID.Valid() || allIndexes[x.ID] {
				return rejection("EDB_MIGRATION_INDEX_ID")
			}
			allIndexes[x.ID] = true
			if previous, ok := old.Indexes[spec.Name]; ok {
				if x.ID != previous.ID {
					return rejection("EDB_MIGRATION_INDEX_ID")
				}
			} else if sourceIndexes[x.ID] {
				return rejection("EDB_MIGRATION_INDEX_ID")
			}
		}
	}
	changes := diffCatalog(actual, p.target, Strict)
	if len(changes) == 0 && refIndex == 0 && p.data.Reencrypt == nil {
		return rejection("EDB_MIGRATION_EMPTY")
	}
	for _, change := range changes {
		if !change.Informational && !declared[change.Scope] {
			return rejection("EDB_MIGRATION_SCOPE")
		}
		destructive = destructive || change.Destructive
	}
	if destructive && !p.data.Destructive {
		return rejection("EDB_MIGRATION_DESTRUCTIVE_PLAN")
	}
	return nil
}
