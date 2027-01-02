package ioedb

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	ioerrors "gitlab.p0w.ru/adm/go-libs/go-ioerrors"
	"time"

	engine "github.com/dshkandevich/io-goedb/internal/sqlite"
	"github.com/ncruces/go-sqlite3"
)

func (d *Database) checkMigrationOn(ctx context.Context, c *sqlite3.Conn, p MigrationPlan) (map[string]catalogCollection, MigrationPreflight, error) {
	current, actual, e := sourceOn(c)
	if e != nil {
		return nil, MigrationPreflight{}, e
	}
	if current.Metadata.DatabaseID != p.data.Source.Metadata.DatabaseID || current.Metadata.GenerationID != p.data.Source.Metadata.GenerationID {
		return nil, MigrationPreflight{}, rejection("EDB_MIGRATION_STALE")
	}
	entries, _, e := loadMigrationLedger(c)
	if e != nil {
		return nil, MigrationPreflight{}, e
	}
	for _, entry := range entries {
		if entry.Plan == p.ID() {
			if entry.Fingerprint != p.fingerprint {
				return nil, MigrationPreflight{}, rejection("EDB_MIGRATION_ID_CONFLICT")
			}
			return nil, MigrationPreflight{}, rejection("EDB_MIGRATION_ALREADY_APPLIED")
		}
	}
	if !sourceMatches(p.data.Source, current) {
		return nil, MigrationPreflight{}, rejection("EDB_MIGRATION_STALE")
	}
	if e = validateMigrationRuntime(actual, p, d.registry); e != nil {
		return nil, MigrationPreflight{}, e
	}
	if p.data.Reencrypt != nil {
		if e = d.validateReencrypt(actual, p); e != nil {
			return nil, MigrationPreflight{}, e
		}
		usage, err := d.reencryptUsageOn(ctx, c, p, actual)
		if err != nil {
			return nil, MigrationPreflight{}, err
		}
		total := uint64(0)
		for _, v := range usage {
			total += v.Attempts
		}
		if total == 0 {
			return nil, MigrationPreflight{}, rejection("EDB_REKEY_EMPTY")
		}
	}
	report, e := d.preflightMigrationOn(ctx, c, p, actual)
	if e != nil {
		return nil, report, e
	}
	stats, e := d.engine.StorageStatsOn(c)
	if e != nil {
		return nil, report, e
	}
	workspace := uint64(report.EstimatedWorkspace)
	if stats.FreeBytes <= d.resources.ReserveBytes || workspace > stats.FreeBytes-d.resources.ReserveBytes || stats.WALBytes >= d.resources.MaxWALBytes || workspace > d.resources.MaxWALBytes-stats.WALBytes {
		return nil, report, rejection("EDB_MIGRATION_WORKSPACE_LIMIT")
	}
	return actual, report, nil
}

// ApplyMigration executes the explicitly composed ordered scopes as one bounded
// atomic logical step. No hidden chunk commits or mixed-schema application use.
// A committed transition closes the old handle; caller explicitly Opens the target.
func (d *Database) ApplyMigration(ctx context.Context, p MigrationPlan, a MaintenanceApproval, o MaintenanceOptions) (result MaintenanceResult, retErr error) {
	result = MaintenanceResult{Plan: p.ID(), State: "NotApplied"}
	if e := rejectReentry(ctx, d); e != nil {
		return result, e
	}
	if p.fingerprint != migrationFingerprint(p) || !matchingApproval(p.ID(), p.fingerprint, p.data.Source, a) || p.data.Destructive && !a.ack.AcceptDestructive {
		return result, rejection("EDB_MIGRATION_APPROVAL")
	}
	o, e := normalizeMaintenance(o)
	if e != nil {
		return result, e
	}
	if o.PlanID.Valid() && o.PlanID != p.ID() {
		return result, rejection("EDB_MIGRATION_IDENTITY")
	}
	if o.MaxRows != p.data.MaxRows || o.MaxBytes != p.data.MaxBytes || o.Timeout != p.data.Timeout {
		return result, rejection("EDB_MIGRATION_APPROVED_LIMIT")
	}
	ctx, cancel := context.WithTimeout(ctx, o.Timeout)
	defer cancel()
	e = d.engine.Exclusive(ctx, func(mc context.Context) error {
		unlock, err := d.writerKeyPolicy(mc)
		if err != nil {
			return err
		}
		defer unlock()
		var source map[string]catalogCollection
		var preflight MigrationPreflight
		if err = d.engine.Read(mc, func(c *sqlite3.Conn) error {
			var e error
			entries, _, e := loadMigrationLedger(c)
			if e != nil {
				return e
			}
			if len(entries) > 0 {
				result.LastConfirmedPlan = entries[len(entries)-1].Plan
			}
			source, preflight, e = d.checkMigrationOn(mc, c, p)
			return e
		}); err != nil {
			return err
		}
		// Source guard/current-data preflight precede all artifact work, including a
		// stale restore-generation approval with otherwise identical descriptors.
		proof, capture, err := d.exactRecoveryArtifact(mc, o)
		result.Backup = capture.ID
		result.ManifestSHA256 = capture.ManifestSHA256
		if err != nil {
			return err
		}
		if !proof.RestoreTested() || proof.Source() != p.data.Source.Metadata || proof.manifest.CatalogFingerprint != p.data.Source.Catalog {
			return rejection("EDB_MIGRATION_BACKUP_SOURCE")
		}
		previousConfirmed := result.LastConfirmedPlan
		executionStarted := time.Now()
		execution, err := NewOperationID()
		if err != nil {
			return err
		}
		result.Execution = execution
		if d.migrationFault != nil {
			if err = d.migrationFault("after-exact-source-rehearsal"); err != nil {
				return err
			}
		}
		if p.data.Reencrypt != nil {
			result.ReservationState = "UnknownOrPartial"
			result.Reservations, err = d.reserveReencrypt(mc, p)
			if err != nil {
				return err
			}
			result.ReservationState = "Reserved"
			if d.migrationFault != nil {
				if err = d.migrationFault("after-key-reservations"); err != nil {
					return err
				}
			}
		}
		writeCtx := mc
		if p.data.Reencrypt != nil {
			allowance := map[KeyID]keyBudget{}
			for _, r := range result.Reservations {
				allowance[r.Key] = keyBudget{Attempts: r.Attempts, Bytes: r.Bytes}
			}
			writeCtx = context.WithValue(mc, reencryptBudgetContext{}, allowance)
		}
		outcome, err := d.engine.Write(mc, func(c *sqlite3.Conn) error {
			// Revalidate in the actual authoritative transaction, even after dry-run.
			actual, report, e := d.checkMigrationOn(mc, c, p)
			if e != nil {
				return e
			}
			result.Rows = report.Rows
			targets, e := migrationTargets(actual, p, d.registry)
			if e != nil {
				return e
			}
			for _, step := range p.data.Steps {
				name := step.Namespace + "/" + step.Collection
				old := actual[name]
				old.Def.Schema, e = bindDescriptor(old.Def.Schema, d.registry, nil)
				if e != nil {
					return e
				}
				next := targets[name]
				if e = d.applyMigrationScope(writeCtx, c, p, step, old, next); e != nil {
					return e
				}
			}
			targetCatalog, e := loadCatalog(c)
			if e != nil {
				return e
			}
			for _, change := range diffCatalog(targetCatalog, p.target, Strict) {
				if !change.Informational {
					return rejection("EDB_MIGRATION_TARGET_VERIFY")
				}
			}
			entry := AppliedMigration{Reencrypt: p.data.Reencrypt, KeyReservations: result.Reservations, Kind: p.data.Intent, BackupRequiredKeys: proof.manifest.RequiredKeys, Version: 1, Duration: time.Since(executionStarted), Plan: p.ID(), Fingerprint: p.fingerprint, Execution: execution, Source: p.data.Source, TargetCatalog: hash(targetCatalog), TargetManifest: p.data.Target, SourceContracts: artifactContracts(source), TargetContracts: artifactContracts(targetCatalog), Steps: p.data.Steps, Transforms: p.data.Transforms, Backup: capture.ID, BackupManifestSHA256: capture.ManifestSHA256, AppliedAt: time.Now().UTC().Truncate(time.Microsecond), MigrationTime: p.data.Time, Description: p.description, Rows: report.Rows, Result: "Applied"}
			if d.migrationFault != nil {
				if e = d.migrationFault("before-ledger"); e != nil {
					return e
				}
			}
			if e = insertAppliedMigration(c, entry); e != nil {
				return e
			}
			if e = execBound(c, "UPDATE _ioedb_database SET catalog_revision=catalog_revision+1 WHERE singleton=1"); e != nil {
				return e
			}
			if _, _, e = sourceOn(c); e != nil {
				return e
			}
			if d.migrationFault != nil {
				if e = d.migrationFault("before-commit"); e != nil {
					return e
				}
			}
			return nil
		})
		result.Rows = preflight.Rows
		if outcome == engine.Committed {
			result.Committed = true
			result.ConfirmedScopes = len(p.data.Steps)
			result.LastConfirmedPlan = p.ID()
			result.ReopenRequired = true
			result.State = "AppliedReopenRequired"
			d.engine.Withdraw()
			if d.migrationFault != nil {
				if fault := d.migrationFault("after-commit-before-ack"); fault != nil {
					result.Committed = false
					result.ConfirmedScopes = 0
					result.LastConfirmedPlan = previousConfirmed
					result.State = "OutcomeUnknown"
					return rejection("EDB_COMMIT_OUTCOME_UNKNOWN")
				}
			}
		} else if outcome == engine.Unknown {
			result.ReopenRequired = true
			result.State = "OutcomeUnknown"
			d.engine.Withdraw()
		} else {
			result.State = "RolledBack"
		}
		return err
	})
	if ioerrors.CodeOf(e) == "EDB_MIGRATION_ALREADY_APPLIED" {
		result.State = "AlreadyAppliedReconcileRequired"
	}
	if ioerrors.CodeOf(e) == "EDB_MIGRATION_ID_CONFLICT" {
		result.State = "IdentityConflict"
	}
	if result.ReopenRequired {
		cleanup, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		if ce := d.Close(cleanup); ce != nil {
			return result, ce
		}
	}
	return result, e
}
func (d *Database) applyMigrationScope(ctx context.Context, c *sqlite3.Conn, p MigrationPlan, step MigrationStep, old, next catalogCollection) error {
	if structural(old.Def) == structural(next.Def) && step.Transform == "" && p.data.Reencrypt == nil {
		return writeMigrationMetadata(c, next)
	}
	shadow := "m_" + hex.EncodeToString(p.data.ID[:]) + "_" + old.Physical
	if e := c.Exec(recordDDL(shadow)); e != nil {
		return e
	}
	staging := next
	staging.Physical = shadow
	s, _, e := c.Prepare("SELECT id FROM " + old.Physical + " ORDER BY id")
	if e != nil {
		return e
	}
	for s.Step() {
		if e = ctx.Err(); e != nil {
			s.Close()
			return e
		}
		var id RecordID
		if id.UnmarshalBinary(s.ColumnBlob(0, nil)) != nil {
			s.Close()
			return rejection("EDB_INVALID_RECORD")
		}
		r, e := readStored(c, old, id, p.data.Source.Metadata.GenerationID)
		if e != nil {
			s.Close()
			return e
		}
		candidate, e := migrationRow(p, step, old, next, r)
		if e != nil {
			s.Close()
			return e
		}
		if p.data.Reencrypt != nil {
			candidate.Payload, _, e = d.reencryptDocument(ctx, p, next, id, candidate.Payload, true)
			if e != nil {
				s.Close()
				return e
			}
		}
		token := r.revision.token
		if r.schema != candidate.SchemaVersion || !bytes.Equal(r.raw, candidate.Payload) {
			token, e = NewRecordID()
			if e != nil {
				s.Close()
				return e
			}
		}
		if e = d.insertControlledRecord(c, staging, candidate, token); e != nil {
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
	if d.migrationFault != nil {
		if e = d.migrationFault("after-shadow-records"); e != nil {
			return e
		}
	}
	// Keep exact canonical DDL (SQLite ALTER RENAME adds quoting). All copies and
	// index validation stay in this transaction; failure restores the original.
	if d.migrationNativeFault != nil {
		if e = d.migrationNativeFault(c, "before-target-ddl"); e != nil {
			return e
		}
	}
	if e = c.Exec("DROP TABLE " + old.Physical); e != nil {
		return e
	}
	if e = c.Exec(recordDDL(next.Physical)); e != nil {
		return e
	}
	if next.Def.Schema.TTL.Mode != "Disabled" {
		if e = c.Exec(ttlIndexDDL(next.Physical)); e != nil {
			return e
		}
	}
	if e = execBound(c, "DELETE FROM _ioedb_indexes WHERE collection_id=?", next.ID[:]); e != nil {
		return e
	}
	for _, spec := range next.Def.Schema.Indexes {
		x := next.Indexes[spec.Name]
		q, e := indexSQL(x.Physical, next.Physical, spec, next.Def.Schema.Fields)
		if e != nil {
			return e
		}
		if e = c.Exec(q); e != nil {
			return e
		}
		raw, _ := json.Marshal(spec)
		if e = execBound(c, "INSERT INTO _ioedb_indexes VALUES(?,?,?,?,?)", x.ID[:], next.ID[:], spec.Name, string(raw), x.Physical); e != nil {
			return e
		}
	}
	if e = c.Exec("INSERT INTO " + next.Physical + " SELECT * FROM " + shadow); e != nil {
		return e
	}
	if e = c.Exec("DROP TABLE " + shadow); e != nil {
		return e
	}
	if e = execBound(c, "DELETE FROM _ioedb_fields WHERE schema_id=?", next.SchemaID[:]); e != nil {
		return e
	}
	if e = visitFields(next.Def.Schema.Fields, func(f fieldDescriptor) error {
		id := next.Fields[f.Path]
		return execBound(c, "INSERT INTO _ioedb_fields VALUES(?,?,?,?)", id[:], next.SchemaID[:], f.Path, f.Description)
	}); e != nil {
		return e
	}
	return writeMigrationMetadata(c, next)
}
func writeMigrationMetadata(c *sqlite3.Conn, next catalogCollection) error {
	if e := execBound(c, "UPDATE _ioedb_collections SET description=? WHERE id=?", next.Def.Description, next.ID[:]); e != nil {
		return e
	}
	if e := execBound(c, "UPDATE _ioedb_namespaces SET description=? WHERE id=?", next.Def.NamespaceDescription, next.NamespaceID[:]); e != nil {
		return e
	}
	if e := visitFields(next.Def.Schema.Fields, func(f fieldDescriptor) error {
		id := next.Fields[f.Path]
		return execBound(c, "UPDATE _ioedb_fields SET description=? WHERE id=?", f.Description, id[:])
	}); e != nil {
		return e
	}
	for _, spec := range next.Def.Schema.Indexes {
		raw, e := json.Marshal(spec)
		if e != nil {
			return e
		}
		id := next.Indexes[spec.Name].ID
		if e = execBound(c, "UPDATE _ioedb_indexes SET descriptor=? WHERE id=?", string(raw), id[:]); e != nil {
			return e
		}
	}
	raw, e := json.Marshal(next.Def.Schema)
	if e != nil {
		return rejection("EDB_MIGRATION_DESCRIPTOR")
	}
	fingerprint := hash(struct {
		Schema descriptor
		ID     SchemaID
		Fields map[string]FieldID
	}{semantic(next.Def.Schema), next.SchemaID, next.Fields})
	return execBound(c, "UPDATE _ioedb_schemas SET version=?,descriptor=?,fingerprint=? WHERE id=?", int64(next.Def.Schema.Version), string(raw), fingerprint, next.SchemaID[:])
}
