package ioedb

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"sort"
	"time"

	"github.com/ncruces/go-sqlite3"
)

// ReencryptTarget is an explicit key-only field domain. IDs and logical type stay
// fixed; incompatible AAD/type changes require a separately qualified transition.
type ReencryptTarget struct {
	Namespace, Collection, Path string
	SourceKeys                  []KeyID
	TargetKey                   KeyID
}
type reencryptSpec struct {
	Epoch   OperationID
	Targets []ReencryptTarget
}
type keyBudget struct{ Attempts, Bytes uint64 }
type reencryptBudgetContext struct{}
type KeyReservationMetadata struct {
	Request         OperationID
	Key             KeyID
	Attempts, Bytes uint64
}

func (d *Database) PlanReencrypt(ctx context.Context, targets []ReencryptTarget, o MaintenanceOptions, description string) (out MigrationPlan, retErr error) {
	if e := rejectReentry(ctx, d); e != nil {
		return out, e
	}
	if len(targets) < 1 || len(targets) > 128 {
		return out, rejection("EDB_REKEY_SCOPE")
	}
	raw, e := json.Marshal(targets)
	if e != nil || len(raw) > 65536 {
		return out, rejection("EDB_REKEY_SCOPE")
	}
	var frozen []ReencryptTarget
	if json.Unmarshal(raw, &frozen) != nil {
		return out, rejection("EDB_REKEY_SCOPE")
	}
	scopes := map[string]bool{}
	steps := []MigrationStep{}
	for _, v := range frozen {
		name := v.Namespace + "/" + v.Collection
		if !scopes[name] {
			scopes[name] = true
			steps = append(steps, MigrationStep{Namespace: v.Namespace, Collection: v.Collection, UpdatedAtPolicy: "Mechanical"})
		}
	}
	out, e = d.planMigration(ctx, d.artifactOptions().Manifest, steps, MigrationRegistry{}, o, description, true)
	if e != nil {
		return MigrationPlan{}, e
	}
	unlock, e := d.writerKeyPolicy(ctx)
	if e != nil {
		return MigrationPlan{}, e
	}
	defer unlock()
	out.data.Reencrypt = &reencryptSpec{Epoch: d.keys.snapshot.Epoch, Targets: frozen}
	e = d.engine.Read(ctx, func(c *sqlite3.Conn) error {
		current, actual, e := sourceOn(c)
		if e != nil {
			return e
		}
		if current != out.data.Source {
			return rejection("EDB_MIGRATION_STALE")
		}
		if e = d.validateReencrypt(actual, out); e != nil {
			return e
		}
		usage, e := d.reencryptUsageOn(ctx, c, out, actual)
		if e != nil {
			return e
		}
		count := uint64(0)
		for _, v := range usage {
			count += v.Attempts
		}
		if count == 0 {
			return rejection("EDB_REKEY_EMPTY")
		}
		return nil
	})
	if e != nil {
		return MigrationPlan{}, e
	}
	out.fingerprint = migrationFingerprint(out)
	return out, nil
}
func (d *Database) validateReencrypt(actual map[string]catalogCollection, p MigrationPlan) error {
	spec := p.data.Reencrypt
	if spec == nil || p.data.Intent != "Reencrypt" || spec.Epoch != d.keys.snapshot.Epoch || !spec.Epoch.Valid() || len(spec.Targets) < 1 || len(spec.Targets) > 128 {
		return rejection("EDB_REKEY_POLICY_STALE")
	}
	manifest := Manifest{}
	for _, b := range actual {
		manifest.collections = append(manifest.collections, b.Def)
	}
	manifest, e := Compose(manifest)
	if e != nil || manifest.Fingerprint() != p.data.Target {
		return rejection("EDB_REKEY_CONTRACT")
	}
	scope := map[string]bool{}
	for _, step := range p.data.Steps {
		if step.Transform != "" || step.UpdatedAtPolicy != "Mechanical" || len(step.FieldMapping) > 0 {
			return rejection("EDB_REKEY_SCOPE")
		}
		scope[step.Namespace+"/"+step.Collection] = true
	}
	seen := map[string]bool{}
	for _, target := range spec.Targets {
		name := target.Namespace + "/" + target.Collection
		b, ok := actual[name]
		if !ok || !target.TargetKey.Valid() || !scope[name] || seen[name+"/"+target.Path] || len(target.SourceKeys) < 1 || len(target.SourceKeys) > 64 {
			return rejection("EDB_REKEY_SCOPE")
		}
		seen[name+"/"+target.Path] = true
		f, e := protectedField(b.Def.Schema.Fields, target.Path)
		if e != nil {
			return e
		}
		if _, e = keyFor(d.keys.snapshot, f.Protection.Purpose, target.TargetKey, true); e != nil {
			return e
		}
		keys := map[KeyID]bool{}
		for _, key := range target.SourceKeys {
			if !key.Valid() || key == target.TargetKey || keys[key] {
				return rejection("EDB_REKEY_KEYS")
			}
			keys[key] = true
			if _, e = keyFor(d.keys.snapshot, f.Protection.Purpose, key, false); e != nil {
				return e
			}
		}
	}
	return nil
}
func (d *Database) reencryptDocument(ctx context.Context, p MigrationPlan, b catalogCollection, id RecordID, raw []byte, seal bool) ([]byte, map[KeyID]keyBudget, error) {
	usage := map[KeyID]keyBudget{}
	v, e := strictJSON(raw)
	if e != nil {
		return nil, nil, e
	}
	values := v.(map[string]any)
	e = walkProtectedValues(values, b.Def.Schema.Fields, func(f fieldDescriptor, wire string) (string, error) {
		var selected *ReencryptTarget
		for i := range p.data.Reencrypt.Targets {
			t := &p.data.Reencrypt.Targets[i]
			if t.Namespace == b.Def.Namespace && t.Collection == b.Def.Name && t.Path == f.Path {
				selected = t
				break
			}
		}
		if selected == nil {
			return wire, nil
		}
		encoded, e := protectedEnvelope(wire)
		if e != nil {
			return "", e
		}
		var old KeyID
		if old.UnmarshalBinary(encoded[1:17]) != nil {
			return "", rejection("EDB_PROTECTED_ENVELOPE")
		}
		eligible := false
		for _, key := range selected.SourceKeys {
			eligible = eligible || key == old
		}
		if !eligible {
			return wire, nil
		}
		plaintext, e := d.openProtected(b, id, f, wire, d.keys.snapshot)
		if e != nil {
			return "", e
		}
		defer func() {
			for i := range plaintext {
				plaintext[i] = 0
			}
		}()
		budget := usage[selected.TargetKey]
		budget.Attempts++
		budget.Bytes += uint64(len(plaintext))
		usage[selected.TargetKey] = budget
		if !seal {
			return wire, nil
		}
		if e = ctx.Err(); e != nil {
			return "", e
		}
		if d.keys.blocked.Load() || !d.keys.snapshot.ExpiresAt.After(time.Now()) {
			return "", rejection("EDB_KEY_POLICY")
		}
		allowance, ok := ctx.Value(reencryptBudgetContext{}).(map[KeyID]keyBudget)
		if !ok {
			return "", rejection("EDB_REKEY_RESERVATION_REQUIRED")
		}
		remaining := allowance[selected.TargetKey]
		if remaining.Attempts < 1 || remaining.Bytes < uint64(len(plaintext)) {
			return "", rejection("EDB_REKEY_RESERVATION_REQUIRED")
		}
		remaining.Attempts--
		remaining.Bytes -= uint64(len(plaintext))
		allowance[selected.TargetKey] = remaining
		key, e := keyFor(d.keys.snapshot, f.Protection.Purpose, selected.TargetKey, true)
		if e != nil {
			return "", e
		}
		aead, e := keyAEAD(key)
		if e != nil {
			return "", e
		}
		ciphertext := aead.Seal(nil, nil, plaintext, d.protectedAAD(b, id, f, key.ID))
		data := append([]byte{1}, key.ID[:]...)
		data = append(data, ciphertext...)
		return base64.StdEncoding.EncodeToString(data), nil
	})
	if e != nil {
		return nil, nil, e
	}
	if !seal {
		return raw, usage, nil
	}
	out, e := json.Marshal(values)
	if e != nil || len(out) > MaxDocumentBytes {
		return nil, nil, rejection("EDB_PROTECTED_LIMIT")
	}
	return out, usage, nil
}
func (d *Database) reencryptUsageOn(ctx context.Context, c *sqlite3.Conn, p MigrationPlan, actual map[string]catalogCollection) (map[KeyID]keyBudget, error) {
	out := map[KeyID]keyBudget{}
	rows := 0
	bytes := int64(0)
	for _, step := range p.data.Steps {
		b := actual[step.Namespace+"/"+step.Collection]
		var e error
		b.Def.Schema, e = bindDescriptor(b.Def.Schema, d.registry, nil)
		if e != nil {
			return nil, e
		}
		s, _, e := c.Prepare("SELECT id FROM " + b.Physical + " ORDER BY id")
		if e != nil {
			return nil, e
		}
		for s.Step() {
			rows++
			if rows > p.data.MaxRows {
				s.Close()
				return nil, rejection("EDB_MIGRATION_LIMIT")
			}
			if e = ctx.Err(); e != nil {
				s.Close()
				return nil, e
			}
			var id RecordID
			if id.UnmarshalBinary(s.ColumnBlob(0, nil)) != nil {
				s.Close()
				return nil, rejection("EDB_INVALID_RECORD")
			}
			r, e := readStored(c, b, id, p.data.Source.Metadata.GenerationID)
			if e != nil {
				s.Close()
				return nil, e
			}
			bytes += int64(len(r.raw))
			if bytes > p.data.MaxBytes {
				s.Close()
				return nil, rejection("EDB_MIGRATION_LIMIT")
			}
			_, usage, e := d.reencryptDocument(ctx, p, b, id, r.raw, false)
			if e != nil {
				s.Close()
				return nil, e
			}
			for key, value := range usage {
				total := out[key]
				total.Attempts += value.Attempts
				total.Bytes += value.Bytes
				if total.Attempts > MaxKeySealAttempts || total.Bytes > MaxKeySealBytes {
					s.Close()
					return nil, rejection("EDB_KEY_USAGE_LIMIT")
				}
				out[key] = total
			}
		}
		e = s.Err()
		ce := s.Close()
		if e == nil {
			e = ce
		}
		if e != nil {
			return nil, e
		}
	}
	return out, nil
}

// All durable reservations occur before managed writer admission. Rollback, crash
// or unused capacity cannot refund them; no restorable DB nonce counter exists.
func (d *Database) reserveReencrypt(ctx context.Context, p MigrationPlan) (out []KeyReservationMetadata, retErr error) {
	var usage map[KeyID]keyBudget
	e := d.engine.Read(ctx, func(c *sqlite3.Conn) error {
		current, actual, e := sourceOn(c)
		if e != nil {
			return e
		}
		if current != p.data.Source {
			return rejection("EDB_MIGRATION_STALE")
		}
		if e = d.validateReencrypt(actual, p); e != nil {
			return e
		}
		usage, e = d.reencryptUsageOn(ctx, c, p, actual)
		return e
	})
	if e != nil {
		return nil, e
	}
	keys := make([]KeyID, 0, len(usage))
	for key := range usage {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i].String() < keys[j].String() })
	for _, key := range keys {
		budget := usage[key]
		reservation, e := reserveSeals(ctx, d.keys.provider, d.keys.snapshot.Epoch, key, budget.Attempts, budget.Bytes)
		if e != nil {
			return out, e
		}
		out = append(out, KeyReservationMetadata{Request: reservation.ID, Key: key, Attempts: budget.Attempts, Bytes: budget.Bytes})
	}
	return out, nil
}
