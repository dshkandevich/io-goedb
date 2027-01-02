package ioedb

import (
	"context"
	"encoding/json"
	"time"

	"github.com/ncruces/go-sqlite3"
)

type MigrationOutcome struct {
	Plan                                 MigrationPlanID
	Execution                            OperationID
	State                                string
	KnownApplied, CurrentContractMatches bool
	Rows                                 int
	LastConfirmedPlan                    MigrationPlanID
}

func (d *Database) MigrationHistory(ctx context.Context, limit int) (out []AppliedMigration, retErr error) {
	if e := rejectReentry(ctx, d); e != nil {
		return nil, e
	}
	if limit < 1 || limit > maxMigrationEntries {
		return nil, rejection("EDB_MIGRATION_LEDGER_LIMIT")
	}
	e := d.engine.Read(ctx, func(c *sqlite3.Conn) error {
		if e := d.engine.ValidateMetadata(c); e != nil {
			return e
		}
		entries, _, e := loadMigrationLedger(c)
		if e != nil {
			return e
		}
		if len(entries) > limit {
			return rejection("EDB_MIGRATION_LEDGER_LIMIT")
		}
		out = entries
		return nil
	})
	return out, e
}
func (d *Database) validateMigrationRecordsOn(ctx context.Context, c *sqlite3.Conn, actual map[string]catalogCollection) error {
	if result, e := readText(c, "PRAGMA integrity_check"); e != nil || result != "ok" {
		return rejection("EDB_MIGRATION_RECONCILIATION_REQUIRED")
	}
	count := 0
	for _, b := range actual {
		desc, e := bindDescriptor(b.Def.Schema, d.registry, nil)
		if e != nil {
			return e
		}
		b.Def.Schema = desc
		s, _, e := c.Prepare("SELECT id FROM " + b.Physical + " LIMIT 100001")
		if e != nil {
			return e
		}
		for s.Step() {
			count++
			if count > 100000 {
				s.Close()
				return rejection("EDB_VERIFY_LIMIT")
			}
			if e = ctx.Err(); e != nil {
				s.Close()
				return e
			}
			var id RecordID
			if id.UnmarshalBinary(s.ColumnBlob(0, nil)) != nil {
				s.Close()
				return rejection("EDB_INVALID_RECORD")
			}
			r, e := readStored(c, b, id, d.Metadata().GenerationID)
			if e == nil {
				e = d.authenticateProtected(b, id, r.raw, r.raw)
			}
			if e != nil {
				s.Close()
				return e
			}
		}
		e = s.Err()
		ce := s.Close()
		if e == nil {
			e = ce
		}
		if e != nil {
			return e
		}
	}
	return nil
}
func (d *Database) migrationOutcome(ctx context.Context, id MigrationPlanID, fingerprint string, plan *MigrationPlan) (out MigrationOutcome, retErr error) {
	out.Plan = id
	out.State = "Unavailable"
	if e := rejectReentry(ctx, d); e != nil {
		return out, e
	}
	if !id.Valid() || !validDigest(fingerprint) {
		return out, rejection("EDB_MIGRATION_IDENTITY")
	}
	unlock, e := d.writerKeyPolicy(ctx)
	if e != nil {
		return out, e
	}
	defer unlock()
	e = d.engine.Read(ctx, func(c *sqlite3.Conn) error {
		if e := d.engine.ValidateMetadata(c); e != nil {
			return e
		}
		current, actual, e := sourceOn(c)
		if e != nil {
			return e
		}
		entries, _, e := loadMigrationLedger(c)
		if e != nil {
			return e
		}
		if len(entries) > 0 {
			out.LastConfirmedPlan = entries[len(entries)-1].Plan
		}
		if e = d.validateMigrationRecordsOn(ctx, c, actual); e != nil {
			return e
		}
		for _, entry := range entries {
			if entry.Plan != id {
				continue
			}
			if entry.Fingerprint != fingerprint {
				out.State = "IdentityConflict"
				return rejection("EDB_MIGRATION_ID_CONFLICT")
			}
			out.KnownApplied = true
			out.Execution = entry.Execution
			out.Rows = entry.Rows
			out.CurrentContractMatches = entry.TargetCatalog == current.Catalog
			if entry.Source.Metadata.GenerationID != current.Metadata.GenerationID {
				out.State = "HistoricalAppliedAfterRecovery"
			} else if out.CurrentContractMatches {
				out.State = "Applied"
			} else {
				out.State = "HistoricalApplied"
			}
			return nil
		}
		if plan != nil {
			if plan.data.Source == current {
				out.State = "NotApplied"
				return nil
			}
			out.State = "BlockedDivergent"
			return rejection("EDB_MIGRATION_RECONCILIATION_REQUIRED")
		}
		out.State = "NotRecorded"
		return nil
	})
	return out, e
}

// MigrationStatus confirms only a matching durable applied record. Absence without
// source plan is NotRecorded, never proof that an unknown operation did not apply.
func (d *Database) MigrationStatus(ctx context.Context, id MigrationPlanID, expectedFingerprint string) (MigrationOutcome, error) {
	return d.migrationOutcome(ctx, id, expectedFingerprint, nil)
}
func (d *Database) ReconcileMigration(ctx context.Context, p MigrationPlan) (MigrationOutcome, error) {
	if p.fingerprint != migrationFingerprint(p) {
		return MigrationOutcome{}, rejection("EDB_MIGRATION_PLAN")
	}
	return d.migrationOutcome(ctx, p.ID(), p.fingerprint, &p)
}

type migrationSnapshot struct {
	Version                  uint32
	Data                     migrationPlanData
	Fingerprint, Description string
}

// Snapshot contains declarative bounded metadata only; no executable transform,
// provider, payload or raw key. Retain fingerprint in a separate trusted app record.
func (p MigrationPlan) Snapshot() ([]byte, error) {
	if !p.ID().Valid() || p.fingerprint != migrationFingerprint(p) {
		return nil, rejection("EDB_MIGRATION_PLAN")
	}
	raw, e := json.Marshal(migrationSnapshot{1, p.data, p.fingerprint, p.description})
	if e != nil || len(raw) > 65536 {
		return nil, rejection("EDB_MIGRATION_PLAN_LIMIT")
	}
	var checked migrationSnapshot
	if e = decodePortable(raw, &checked); e != nil {
		return nil, e
	}
	return raw, nil
}
func RestoreMigrationPlan(raw []byte, expectedFingerprint string, target Manifest, registry MigrationRegistry) (out MigrationPlan, retErr error) {
	if !validDigest(expectedFingerprint) || len(raw) > 65536 {
		return out, rejection("EDB_MIGRATION_PLAN")
	}
	var snapshot migrationSnapshot
	if e := decodePortable(raw, &snapshot); e != nil {
		return out, e
	}
	p := snapshot.Data
	if snapshot.Version != 1 || snapshot.Fingerprint != expectedFingerprint || !p.ID.Valid() || !p.Source.Metadata.DatabaseID.Valid() || !p.Source.Metadata.GenerationID.Valid() || p.Source.Metadata.FormatVersion != 4 || p.Source.Metadata.CatalogRevision < 1 || !validDigest(p.Source.Catalog) || !validDigest(p.Target) || p.MaxRows < 1 || p.MaxRows > 100000 || p.MaxBytes < 4096 || p.MaxBytes > 1<<30 || p.Timeout < time.Millisecond || p.Timeout > time.Minute || p.Time.IsZero() || len(p.Steps) < 1 || len(p.Steps) > 16 || !descriptionOK(snapshot.Description) {
		return out, rejection("EDB_MIGRATION_PLAN")
	}
	composed, e := Compose(target)
	if e != nil {
		return out, e
	}
	if composed.Fingerprint() != p.Target {
		return out, rejection("EDB_MIGRATION_TARGET")
	}
	for _, ref := range p.Transforms {
		binding := registry.transforms[runtimeKey(ref.Name, ref.Version)]
		if binding == nil || binding.parameters != ref.Parameters || binding.source != ref.Source || binding.target != ref.Target {
			return out, rejection("EDB_TRANSFORM_MISMATCH")
		}
	}
	out = MigrationPlan{data: p, target: composed, registry: registry, fingerprint: snapshot.Fingerprint, description: snapshot.Description}
	if out.fingerprint != migrationFingerprint(out) {
		return MigrationPlan{}, rejection("EDB_MIGRATION_PLAN_TRUST")
	}
	return out, nil
}
