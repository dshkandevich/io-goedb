package ioedb

import (
	"encoding/hex"
	"encoding/json"
	"time"

	engine "github.com/dshkandevich/io-goedb/internal/sqlite"
	"github.com/ncruces/go-sqlite3"
)

const migrationCapabilities = `["core.v1","indexes.v1","ttl.v1","migrations.v1"]`
const migrationLedgerDDL = `CREATE TABLE _ioedb_migrations (plan_id BLOB PRIMARY KEY CHECK(length(plan_id)=16), fingerprint TEXT NOT NULL, execution_id BLOB NOT NULL UNIQUE CHECK(length(execution_id)=16), applied_at INTEGER NOT NULL, record TEXT NOT NULL CHECK(json_valid(record))) STRICT`
const maxMigrationEntries = 1024
const maxMigrationLedgerBytes = 8 << 20

type AppliedMigration struct {
	Reencrypt                        *reencryptSpec           `json:",omitempty"`
	Kind                             string                   `json:",omitempty"`
	KeyReservations                  []KeyReservationMetadata `json:",omitempty"`
	BackupRequiredKeys               []KeyID
	Version                          uint32
	Duration                         time.Duration
	Plan                             MigrationPlanID
	Fingerprint                      string
	Execution                        OperationID
	Source                           maintenanceSource
	TargetCatalog, TargetManifest    string
	SourceContracts, TargetContracts []ArtifactContract
	Steps                            []MigrationStep
	Transforms                       []TransformReference
	Backup                           BackupID
	BackupManifestSHA256             string
	AppliedAt, MigrationTime         time.Time
	Description                      string
	Rows                             int
	Result                           string
}

func (AppliedMigration) String() string     { return "AppliedMigration[bounded metadata]" }
func (v AppliedMigration) GoString() string { return v.String() }
func validDigest(s string) bool {
	if len(s) != 64 {
		return false
	}
	raw, e := hex.DecodeString(s)
	return e == nil && len(raw) == 32
}
func validateAppliedMigration(v AppliedMigration, db DatabaseID) error {
	if (v.Kind != "" && v.Kind != "Schema" && v.Kind != "Reencrypt") || len(v.KeyReservations) > 64 || v.Version != 1 || v.Duration < 0 || v.Duration > time.Minute || !v.Plan.Valid() || !validDigest(v.Fingerprint) || !v.Execution.Valid() || v.Source.Metadata.DatabaseID != db || !v.Source.Metadata.GenerationID.Valid() || v.Source.Metadata.FormatVersion != 4 || v.Source.Metadata.CatalogRevision < 1 || !validDigest(v.Source.Catalog) || !validDigest(v.TargetCatalog) || !validDigest(v.TargetManifest) || !v.Backup.Valid() || !validDigest(v.BackupManifestSHA256) || v.AppliedAt.IsZero() || v.MigrationTime.IsZero() || v.Rows < 0 || v.Rows > 100000 || v.Result != "Applied" || !descriptionOK(v.Description) || len(v.Steps) < 1 || len(v.Steps) > 16 || len(v.BackupRequiredKeys) > 64 || len(v.Transforms) > 16 || len(v.SourceContracts) > 128 || len(v.TargetContracts) > 128 {
		return rejection("EDB_INVALID_MIGRATION_LEDGER")
	}

	if v.Source.Metadata.RequiredCapabilities != `["core.v1","indexes.v1","ttl.v1"]` && v.Source.Metadata.RequiredCapabilities != migrationCapabilities {
		return rejection("EDB_INVALID_MIGRATION_LEDGER")
	}
	for _, refs := range [][]ArtifactContract{v.SourceContracts, v.TargetContracts} {
		seen := map[CollectionID]bool{}
		for _, ref := range refs {
			if !ref.Namespace.Valid() || !ref.Collection.Valid() || seen[ref.Collection] || !ref.Schema.Valid() || ref.Version < 1 || !validDigest(ref.Fingerprint) || len(ref.Indexes) > 16 || len(ref.Codecs) > 1024 {
				return rejection("EDB_INVALID_MIGRATION_LEDGER")
			}
			seen[ref.Collection] = true
			for _, index := range ref.Indexes {
				if !index.Valid() {
					return rejection("EDB_INVALID_MIGRATION_LEDGER")
				}
			}
			for _, format := range ref.ProtectionFormats {
				if format != 1 {
					return rejection("EDB_INVALID_MIGRATION_LEDGER")
				}
			}
		}
	}
	if v.Kind == "Reencrypt" && (v.Reencrypt == nil || !v.Reencrypt.Epoch.Valid() || len(v.Reencrypt.Targets) < 1 || len(v.Reencrypt.Targets) > 128) || v.Kind != "Reencrypt" && v.Reencrypt != nil {
		return rejection("EDB_INVALID_MIGRATION_LEDGER")
	}
	if v.Reencrypt != nil {
		for _, target := range v.Reencrypt.Targets {
			if !validKey(target.Namespace) || !validKey(target.Collection) || len(target.Path) < 1 || len(target.Path) > 512 || !target.TargetKey.Valid() || len(target.SourceKeys) < 1 || len(target.SourceKeys) > 64 {
				return rejection("EDB_INVALID_MIGRATION_LEDGER")
			}
			seen := map[KeyID]bool{}
			for _, key := range target.SourceKeys {
				if !key.Valid() || key == target.TargetKey || seen[key] {
					return rejection("EDB_INVALID_MIGRATION_LEDGER")
				}
				seen[key] = true
			}
		}
	}
	if v.Kind == "Reencrypt" && len(v.KeyReservations) == 0 || v.Kind != "Reencrypt" && len(v.KeyReservations) > 0 {
		return rejection("EDB_INVALID_MIGRATION_LEDGER")
	}
	for _, r := range v.KeyReservations {
		if !r.Request.Valid() || !r.Key.Valid() || r.Attempts < 1 || r.Attempts > MaxKeySealAttempts || r.Bytes > MaxKeySealBytes {
			return rejection("EDB_INVALID_MIGRATION_LEDGER")
		}
	}
	for _, key := range v.BackupRequiredKeys {
		if !key.Valid() {
			return rejection("EDB_INVALID_MIGRATION_LEDGER")
		}
	}
	for _, ref := range v.Transforms {
		if !validKey(ref.Name) || ref.Version < 1 || len(ref.Parameters) > 4096 || !validDigest(ref.Source) || !validDigest(ref.Target) {
			return rejection("EDB_INVALID_MIGRATION_LEDGER")
		}
	}
	return nil
}
func loadMigrationLedger(c *sqlite3.Conn) ([]AppliedMigration, bool, error) {
	m, e := engine.MetadataOn(c)
	if e != nil {
		return nil, false, e
	}
	s, _, e := c.Prepare("SELECT count(*) FROM sqlite_schema WHERE name='_ioedb_migrations' AND type='table'")
	if e != nil {
		return nil, false, e
	}
	if !s.Step() {
		s.Close()
		return nil, false, rejection("EDB_INVALID_CATALOG")
	}
	present := s.ColumnInt(0) == 1
	s.Close()
	if present != (m.RequiredCapabilities == migrationCapabilities) {
		return nil, false, rejection("EDB_INVALID_MIGRATION_LEDGER")
	}
	if !present {
		return nil, false, nil
	}
	if e = checkDDL(c, "_ioedb_migrations", migrationLedgerDDL); e != nil {
		return nil, true, e
	}
	s, _, e = c.Prepare("SELECT plan_id,fingerprint,execution_id,applied_at,CASE WHEN length(CAST(record AS BLOB))<=65536 THEN record ELSE NULL END FROM _ioedb_migrations ORDER BY rowid LIMIT 1025")
	if e != nil {
		return nil, true, e
	}
	defer s.Close()
	entries := []AppliedMigration{}
	total := 0
	for s.Step() {
		if len(entries) >= maxMigrationEntries || s.ColumnType(4) != sqlite3.TEXT {
			return nil, true, rejection("EDB_MIGRATION_LEDGER_LIMIT")
		}
		raw := []byte(s.ColumnText(4))
		total += len(raw)
		if total > maxMigrationLedgerBytes {
			return nil, true, rejection("EDB_MIGRATION_LEDGER_LIMIT")
		}
		var entry AppliedMigration
		if e = decodePortable(raw, &entry); e != nil {
			return nil, true, e
		}
		if e = validateAppliedMigration(entry, m.DatabaseID); e != nil {
			return nil, true, e
		}
		var id MigrationPlanID
		var execution OperationID
		if id.UnmarshalBinary(s.ColumnBlob(0, nil)) != nil || execution.UnmarshalBinary(s.ColumnBlob(2, nil)) != nil || id != entry.Plan || execution != entry.Execution || s.ColumnText(1) != entry.Fingerprint || s.ColumnInt64(3) != entry.AppliedAt.UnixMicro() {
			return nil, true, rejection("EDB_INVALID_MIGRATION_LEDGER")
		}
		entries = append(entries, entry)
	}
	if e = s.Err(); e != nil {
		return nil, true, e
	}
	if len(entries) < 1 {
		return nil, true, rejection("EDB_INVALID_MIGRATION_LEDGER")
	}
	return entries, true, nil
}
func insertAppliedMigration(c *sqlite3.Conn, entry AppliedMigration) error {
	m, e := engine.MetadataOn(c)
	if e != nil {
		return e
	}
	if e = validateAppliedMigration(entry, m.DatabaseID); e != nil {
		return e
	}
	entries, exists, e := loadMigrationLedger(c)
	if e != nil {
		return e
	}
	if len(entries) >= maxMigrationEntries {
		return rejection("EDB_MIGRATION_LEDGER_LIMIT")
	}
	total := 0
	for _, v := range entries {
		if v.Plan == entry.Plan {
			if v.Fingerprint != entry.Fingerprint {
				return rejection("EDB_MIGRATION_ID_CONFLICT")
			}
			return rejection("EDB_MIGRATION_ALREADY_APPLIED")
		}
		raw, _ := json.Marshal(v)
		total += len(raw)
	}
	raw, e := json.Marshal(entry)
	if e != nil || len(raw) > 65536 || total+len(raw) > maxMigrationLedgerBytes {
		return rejection("EDB_MIGRATION_LEDGER_LIMIT")
	}
	if !exists {
		if e = c.Exec(migrationLedgerDDL); e != nil {
			return e
		}
		if e = execBound(c, "UPDATE _ioedb_database SET required_capabilities=? WHERE singleton=1", migrationCapabilities); e != nil {
			return e
		}
	}
	return execBound(c, "INSERT INTO _ioedb_migrations VALUES(?,?,?,?,?)", entry.Plan[:], entry.Fingerprint, entry.Execution[:], entry.AppliedAt.UnixMicro(), string(raw))
}
