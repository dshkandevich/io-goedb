package sqlite

import (
	"errors"
	"strconv"
	"unicode/utf8"

	ioedb "github.com/dshkandevich/io-goedb/internal/identity"
	"github.com/ncruces/go-sqlite3"
)

// ApplicationID is ASCII "ioED"; checked against SQLite's public registry.
const ApplicationID = 0x696f4544
const FormatVersion = 1
const capability = `["foundation.v1"]`
const catalogSQL = `CREATE TABLE _ioedb_database (
 singleton INTEGER PRIMARY KEY CHECK(singleton=1),
 database_id BLOB NOT NULL CHECK(length(database_id)=16),
 generation_id BLOB NOT NULL CHECK(length(generation_id)=16),
 name TEXT NOT NULL,
 format_version INTEGER NOT NULL,
 created_at INTEGER NOT NULL,
 created_by TEXT NOT NULL,
 catalog_revision INTEGER NOT NULL,
 required_capabilities TEXT NOT NULL,
 description TEXT NOT NULL
) STRICT`

type Metadata struct {
	DatabaseID           ioedb.DatabaseID
	GenerationID         ioedb.StorageGenerationID
	Name                 string
	FormatVersion        int
	CreatedAt            int64 // UTC Unix microseconds.
	CreatedBy            string
	CatalogRevision      int64
	RequiredCapabilities string
	Description          string
}

func validDescription(s string) bool { return utf8.ValidString(s) && len(s) <= 4096 }
func validName(s string) bool        { return len(s) > 0 && len(s) <= 128 && utf8.ValidString(s) }

func scalar(c *sqlite3.Conn, q string) (string, error) {
	s, _, e := c.Prepare(q)
	if e != nil {
		return "", e
	}
	defer s.Close()
	if !s.Step() {
		if e = s.Err(); e != nil {
			return "", e
		}
		return "", errors.New("missing scalar")
	}
	v := s.ColumnText(0)
	if s.Step() {
		return "", errors.New("multiple scalar rows")
	}
	return v, s.Err()
}

func readMetadata(c *sqlite3.Conn) (m Metadata, err error) {
	id, e := scalar(c, "PRAGMA application_id")
	if e != nil || id != strconv.Itoa(ApplicationID) {
		return m, fail("EDB_INVALID_FORMAT")
	}
	version, e := scalar(c, "PRAGMA user_version")
	if e != nil || (version != "1" && version != "2" && version != "3" && version != "4") {
		return m, fail("EDB_UNSUPPORTED_FORMAT")
	}
	ddl, e := scalar(c, "SELECT sql FROM sqlite_schema WHERE name='_ioedb_database' AND type='table'")
	if e != nil || ddl != catalogSQL {
		return m, fail("EDB_INVALID_CATALOG")
	}
	s, _, e := c.Prepare(`SELECT database_id,generation_id,name,format_version,created_at,created_by,catalog_revision,required_capabilities,description FROM _ioedb_database WHERE singleton=1`)
	if e != nil {
		return m, safeError(e)
	}
	defer s.Close()
	if !s.Step() {
		return m, fail("EDB_INVALID_CATALOG")
	}
	if s.ColumnType(0) != sqlite3.BLOB || s.ColumnType(1) != sqlite3.BLOB {
		return m, fail("EDB_INVALID_IDENTITY")
	}
	if m.DatabaseID.UnmarshalBinary(s.ColumnBlob(0, nil)) != nil || m.GenerationID.UnmarshalBinary(s.ColumnBlob(1, nil)) != nil {
		return m, fail("EDB_INVALID_IDENTITY")
	}
	m.Name = s.ColumnText(2)
	m.FormatVersion = s.ColumnInt(3)
	m.CreatedAt = s.ColumnInt64(4)
	m.CreatedBy = s.ColumnText(5)
	m.CatalogRevision = s.ColumnInt64(6)
	m.RequiredCapabilities = s.ColumnText(7)
	m.Description = s.ColumnText(8)
	if s.Step() || s.Err() != nil || !validName(m.Name) || (m.FormatVersion < 1 || m.FormatVersion > 4) || m.CreatedAt <= 0 || m.CreatedBy != map[int]string{1: "fdn-001", 2: "core-001", 3: "core-002", 4: "core-004"}[m.FormatVersion] || m.CatalogRevision < 1 || !validDescription(m.Description) {
		return Metadata{}, fail("EDB_INVALID_CATALOG")
	}
	if version != strconv.Itoa(m.FormatVersion) || (m.RequiredCapabilities != map[int]string{1: capability, 2: `["core.v1"]`, 3: `["core.v1","indexes.v1"]`, 4: `["core.v1","indexes.v1","ttl.v1"]`}[m.FormatVersion] && !(m.FormatVersion == 4 && m.RequiredCapabilities == `["core.v1","indexes.v1","ttl.v1","migrations.v1"]`)) {
		return Metadata{}, fail("EDB_UNSUPPORTED_CAPABILITY")
	}

	return m, nil
}

// ValidateMetadata checks current metadata with Open's validator on the caller's
// managed verification snapshot, then fences it against this handle's identity.
// It never reopens, repairs or substitutes cached metadata for the actual read.
func (d *DB) ValidateMetadata(c *sqlite3.Conn) error {
	actual, err := readMetadata(c)
	if err != nil {
		return err
	}
	if actual.DatabaseID != d.meta.DatabaseID || actual.GenerationID != d.meta.GenerationID || actual.FormatVersion != d.meta.FormatVersion || actual.CatalogRevision != d.meta.CatalogRevision || actual.RequiredCapabilities != d.meta.RequiredCapabilities {
		return fail("EDB_METADATA_MISMATCH")
	}
	return nil
}

// MetadataOn reads actual native metadata under caller managed ownership/snapshot.
func MetadataOn(c *sqlite3.Conn) (Metadata, error) { return readMetadata(c) }
