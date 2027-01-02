package ioedb

import (
	"bytes"
	"context"
	"encoding/hex"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/ncruces/go-sqlite3"
)

type MigrationPreflight struct {
	Rows                      int
	Bytes, EstimatedWorkspace int64
	UniqueKeys                int
}

func (p MigrationPlan) Preflight() MigrationPreflight {
	return MigrationPreflight{Rows: p.data.Rows, Bytes: p.data.Bytes, EstimatedWorkspace: p.data.Workspace, UniqueKeys: p.data.UniqueKeys}
}
func prepareMigrationBindings(actual map[string]catalogCollection, p *MigrationPlan, registry Registry) (map[string]catalogCollection, error) {
	targets := map[string]catalogCollection{}
	p.data.Fields = map[string]map[string]FieldID{}
	p.data.Indexes = map[string]map[string]IndexID{}
	for _, next := range p.target.collections {
		name := next.Namespace + "/" + next.Name
		old, ok := actual[name]
		if !ok {
			return nil, rejection("EDB_MIGRATION_SCOPE")
		}
		var bindErr error
		next.Schema, bindErr = bindDescriptor(next.Schema, registry, next.model)
		if bindErr != nil {
			return nil, bindErr
		}
		// Preserve all stable collection/schema/namespace identities. New field IDs are
		// selected during planning and bind the immutable executable fingerprint.
		b := old
		b.Def = next
		b.Fields = map[string]FieldID{}
		mappings := map[string]string{}
		for _, step := range p.data.Steps {
			if step.Namespace+"/"+step.Collection == name {
				mappings = step.FieldMapping
			}
		}
		used := map[FieldID]bool{}
		if e := visitFields(next.Schema.Fields, func(f fieldDescriptor) error {
			source := f.Path
			if mapped, ok := mappings[f.Path]; ok {
				source = mapped
			}
			id, exists := old.Fields[source]
			if !exists {
				if _, explicit := mappings[f.Path]; explicit {
					return rejection("EDB_MIGRATION_FIELD_MAPPING")
				}
				var e error
				id, e = NewFieldID()
				if e != nil {
					return e
				}
			}
			if used[id] {
				return rejection("EDB_MIGRATION_FIELD_MAPPING")
			}
			used[id] = true
			b.Fields[f.Path] = id
			if f.Kind == "protected" {
				sourceField, e := protectedField(old.Def.Schema.Fields, source)
				if e != nil || sourceField.Protection.Purpose != f.Protection.Purpose || hash(protectedTypeContract(sourceField.Protection.Logical)) != hash(protectedTypeContract(f.Protection.Logical)) {
					return rejection("EDB_PROTECTED_MIGRATION_UNSUPPORTED")
				}
			}
			return nil
		}); e != nil {
			return nil, e
		}
		for newPath := range mappings {
			if _, ok := b.Fields[newPath]; !ok {
				return nil, rejection("EDB_MIGRATION_FIELD_MAPPING")
			}
		}
		indexes := map[string]IndexID{}
		for _, spec := range next.Schema.Indexes {
			id := old.Indexes[spec.Name].ID
			if !id.Valid() {
				var e error
				id, e = NewIndexID()
				if e != nil {
					return nil, e
				}
			}
			indexes[spec.Name] = id
		}
		p.data.Indexes[name] = indexes
		p.data.Fields[name] = b.Fields
		targets[name] = b
	}
	return targets, nil
}
func migrationTargets(actual map[string]catalogCollection, p MigrationPlan, registry Registry) (map[string]catalogCollection, error) {
	out := map[string]catalogCollection{}
	for _, next := range p.target.collections {
		name := next.Namespace + "/" + next.Name
		b, ok := actual[name]
		if !ok {
			return nil, rejection("EDB_MIGRATION_SCOPE")
		}
		bound, e := bindDescriptor(next.Schema, registry, next.model)
		if e != nil {
			return nil, e
		}
		next.Schema = bound
		b.Def = next
		b.Fields = p.data.Fields[name]
		b.Indexes = map[string]catalogIndex{}
		for _, spec := range next.Schema.Indexes {
			id := p.data.Indexes[name][spec.Name]
			if !id.Valid() {
				return nil, rejection("EDB_MIGRATION_INDEX_ID")
			}
			b.Indexes[spec.Name] = catalogIndex{ID: id, Spec: spec, Physical: "i_" + hex.EncodeToString(id[:])}
		}
		out[name] = b
	}
	return out, nil
}
func migrationRow(p MigrationPlan, step MigrationStep, source, target catalogCollection, r storedRecord) (PortableRecord, error) {
	out := PortableRecord{Namespace: target.Def.Namespace, Collection: target.Def.Name, ID: r.id, Revision: r.revision, SchemaVersion: target.Def.Schema.Version, CreatedAt: r.created, UpdatedAt: r.updated, ExpiresAt: r.expiry, Payload: r.raw}
	if step.Transform != "" {
		binding := p.registry.transforms[runtimeKey(step.Transform, step.TransformVersion)]
		if binding == nil {
			return out, rejection("EDB_TRANSFORM_MISMATCH")
		}
		var expiry *time.Time
		if r.expiry != nil {
			v := time.UnixMicro(*r.expiry).UTC()
			expiry = &v
		}
		meta := TransformContext{ID: r.id, CreatedAt: time.UnixMicro(r.created).UTC(), UpdatedAt: time.UnixMicro(r.updated).UTC(), ExpiresAt: expiry, Time: p.data.Time}
		raw, e := binding.apply(r.raw, meta)
		if e != nil {
			return out, e
		}
		second, e := binding.apply(r.raw, meta)
		if e != nil || !bytes.Equal(raw, second) {
			return out, rejection("EDB_TRANSFORM_NONDETERMINISTIC")
		}
		out.Payload = raw
	}
	raw, e := canonicalCandidate(out.Payload, target.Def.Schema, false)
	if e != nil {
		return out, e
	}
	out.Payload = raw
	if !bytes.Equal(raw, r.raw) && step.UpdatedAtPolicy != "Mechanical" {
		if p.data.Time.UnixMicro() < r.updated {
			return out, rejection("EDB_MIGRATION_TIME_STALE")
		}
		out.UpdatedAt = p.data.Time.UnixMicro()
	}
	return out, validatePortableEnvelope(target, out)
}
func (d *Database) preflightMigrationOn(ctx context.Context, c *sqlite3.Conn, p MigrationPlan, actual map[string]catalogCollection) (out MigrationPreflight, retErr error) {
	targets, e := migrationTargets(actual, p, d.registry)
	if e != nil {
		return out, e
	}
	seen := map[string]bool{}
	for _, step := range p.data.Steps {
		name := step.Namespace + "/" + step.Collection
		source := actual[name]
		source.Def.Schema, e = bindDescriptor(source.Def.Schema, d.registry, nil)
		if e != nil {
			return out, e
		}
		target := targets[name]
		s, _, e := c.Prepare("SELECT id FROM " + source.Physical + " ORDER BY id")
		if e != nil {
			return out, e
		}
		for s.Step() {
			if e = ctx.Err(); e != nil {
				s.Close()
				return out, e
			}
			out.Rows++
			if out.Rows > p.data.MaxRows {
				s.Close()
				return out, rejection("EDB_MIGRATION_LIMIT")
			}
			var id RecordID
			if id.UnmarshalBinary(s.ColumnBlob(0, nil)) != nil {
				s.Close()
				return out, rejection("EDB_INVALID_RECORD")
			}
			r, e := readStored(c, source, id, p.data.Source.Metadata.GenerationID)
			if e == nil {
				e = d.authenticateProtected(source, id, r.raw, r.raw)
			}
			if e != nil {
				s.Close()
				return out, e
			}
			candidate, e := migrationRow(p, step, source, target, r)
			if e != nil {
				s.Close()
				return out, e
			}
			if e = d.authenticateProtected(target, id, candidate.Payload, candidate.Payload); e != nil {
				s.Close()
				return out, e
			}
			out.Bytes += int64(len(r.raw) + len(candidate.Payload))
			if out.Bytes > p.data.MaxBytes {
				s.Close()
				return out, rejection("EDB_MIGRATION_LIMIT")
			}
			for _, index := range target.Def.Schema.Indexes {
				if !index.Unique {
					continue
				}
				key, applicable, e := migrationUniqueKey(c, index, target.Def.Schema.Fields, candidate.Payload)
				if e != nil {
					s.Close()
					return out, e
				}
				if !applicable {
					continue
				}
				key = hash([]string{name, index.Name, key})
				if seen[key] {
					s.Close()
					return out, rejection("EDB_MIGRATION_UNIQUE_CONFLICT")
				}
				seen[key] = true
				out.UniqueKeys++
				if int64(out.UniqueKeys)*192 > p.data.MaxBytes {
					s.Close()
					return out, rejection("EDB_MIGRATION_LIMIT")
				}
			}
		}
		e = s.Err()
		ce := s.Close()
		if e == nil {
			e = ce
		}
		if e != nil {
			return out, e
		}
	}
	maxIndexes := 0
	for _, b := range targets {
		if len(b.Def.Schema.Indexes) > maxIndexes {
			maxIndexes = len(b.Def.Schema.Indexes)
		}
	}
	out.EstimatedWorkspace = out.Bytes*int64(5+2*maxIndexes) + int64(out.UniqueKeys)*192 + int64(len(p.data.Steps))*(1<<20)
	return out, nil
}

// Evaluate presence/partial expressions using the same managed SQLite snapshot;
// only bounded digest keys remain in Go. No temp SQL mutation during dry-run.
func migrationUniqueKey(c *sqlite3.Conn, x IndexSpec, fields []fieldDescriptor, raw []byte) (string, bool, error) {
	var expressions, predicates []string
	for _, key := range x.Fields {
		expr, typ, _, e := scalarExpression(fields, key.Path, "payload")
		if e != nil {
			return "", false, e
		}
		expressions = append(expressions, expr)
		switch x.Presence {
		case "AllValues":
		case "PresentOnly":
			predicates = append(predicates, typ+" IS NOT NULL")
		case "NonNullOnly":
			predicates = append(predicates, typ+" IS NOT NULL AND "+typ+"!='null'")
		default:
			return "", false, rejection("EDB_INDEX_PRESENCE")
		}
	}
	for _, term := range x.Partial {
		expr, typ, f, e := scalarExpression(fields, term.Path, "payload")
		if e != nil {
			return "", false, e
		}
		q, e := partialSQL(expr, typ, f, term)
		if e != nil {
			return "", false, e
		}
		predicates = append(predicates, q)
	}
	q := "SELECT " + strings.Join(expressions, ",") + " FROM (SELECT ? AS payload)"
	if len(predicates) > 0 {
		q += " WHERE (" + strings.Join(predicates, ") AND (") + ")"
	}
	s, _, e := c.Prepare(q)
	if e != nil {
		return "", false, e
	}
	defer s.Close()
	if e = s.BindText(1, string(raw)); e != nil {
		return "", false, e
	}
	if !s.Step() {
		return "", false, s.Err()
	}
	parts := make([]any, len(x.Fields))
	for i, field := range x.Fields {
		switch s.ColumnType(i) {
		case sqlite3.NULL:
			return "", false, nil
		case sqlite3.INTEGER:
			parts[i] = []any{"number", strconv.FormatInt(s.ColumnInt64(i), 10)}
		case sqlite3.FLOAT:
			v := s.ColumnFloat(i)
			if v >= math.MinInt64 && v < float64(math.MaxInt64) && math.Trunc(v) == v {
				parts[i] = []any{"number", strconv.FormatInt(int64(v), 10)}
			} else {
				parts[i] = []any{"real", strconv.FormatFloat(v, 'g', -1, 64)}
			}
		case sqlite3.TEXT:
			value := s.ColumnText(i)
			length := len(value)
			if field.Collation == "NOCASE" {
				if n := strings.IndexByte(value, 0); n >= 0 {
					value = value[:n]
				}
				b := []byte(value)
				for j := range b {
					if b[j] >= 'A' && b[j] <= 'Z' {
						b[j] += 'a' - 'A'
					}
				}
				value = string(b)
				parts[i] = []any{"nocase", length, hex.EncodeToString([]byte(value))}
			} else {
				parts[i] = []any{"text", hex.EncodeToString([]byte(value))}
			}
		default:
			return "", false, rejection("EDB_INDEX_INVALID")
		}
	}
	return hash(parts), true, nil
}
