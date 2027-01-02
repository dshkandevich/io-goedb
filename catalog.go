package ioedb

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/ncruces/go-sqlite3"
	ioerrors "gitlab.p0w.ru/adm/go-libs/go-ioerrors"
)

// ComparisonMode selects complete or required-subset manifest compatibility.
type ComparisonMode uint8

const (
	Strict ComparisonMode = iota
	Required
)

// Difference is safe structural metadata, never a document value.
type Difference struct {
	Scope, Kind      string
	Expected, Actual string
}

// Manifest is immutable after composition. It contains no executable snapshot.
type Manifest struct{ collections []collectionDef }
type collectionDef struct {
	Namespace, Name, Description, NamespaceDescription string
	Schema                                             descriptor
	model                                              reflect.Type
}
type descriptor struct {
	TTL              TTLPolicy
	Indexes          []IndexSpec
	validatorRuntime *ValidatorRegistration
	Version          uint32
	Fields           []fieldDescriptor
	Description      string
	Validator        string
	ValidatorVersion uint32
}
type fieldDescriptor struct {
	Protection                    *protectedSpec `json:",omitempty"`
	Wire                          string
	Capabilities                  CodecCapabilities
	runtime                       *codecBinding
	Bits                          int
	MinFloat, MaxFloat            *float64
	Path, Kind, Codec             string
	CodecVersion                  uint32
	Parameters                    string
	Required, Nullable, Immutable bool
	Min, Max                      *int64
	MinLength, MaxLength          int
	Enum                          []string
	Default                       json.RawMessage `json:",omitempty"`
	Description                   string
	Children                      []fieldDescriptor
}
type catalogCollection struct {
	Indexes     map[string]catalogIndex
	NamespaceID NamespaceID
	ID          CollectionID
	SchemaID    SchemaID
	Fields      map[string]FieldID
	Def         collectionDef
	Physical    string
	Fingerprint string
}

const namespaceDDL = `CREATE TABLE _ioedb_namespaces (id BLOB PRIMARY KEY CHECK(length(id)=16), name TEXT NOT NULL UNIQUE, description TEXT NOT NULL) STRICT`
const collectionDDL = `CREATE TABLE _ioedb_collections (id BLOB PRIMARY KEY CHECK(length(id)=16), namespace_id BLOB NOT NULL REFERENCES _ioedb_namespaces(id), name TEXT NOT NULL, physical_name TEXT NOT NULL UNIQUE, schema_id BLOB NOT NULL UNIQUE, description TEXT NOT NULL, UNIQUE(namespace_id,name)) STRICT`
const schemaDDL = `CREATE TABLE _ioedb_schemas (id BLOB PRIMARY KEY CHECK(length(id)=16), collection_id BLOB NOT NULL UNIQUE REFERENCES _ioedb_collections(id), version INTEGER NOT NULL, descriptor TEXT NOT NULL, fingerprint TEXT NOT NULL) STRICT`
const fieldDDL = `CREATE TABLE _ioedb_fields (id BLOB PRIMARY KEY CHECK(length(id)=16), schema_id BLOB NOT NULL REFERENCES _ioedb_schemas(id), path TEXT NOT NULL, description TEXT NOT NULL, UNIQUE(schema_id,path)) STRICT`

func recordDDL(name string) string {
	return `CREATE TABLE ` + name + ` (id BLOB PRIMARY KEY CHECK(length(id)=16), revision BLOB NOT NULL CHECK(length(revision)=16), created_at INTEGER NOT NULL, updated_at INTEGER NOT NULL, schema_version INTEGER NOT NULL, expires_at INTEGER, payload TEXT NOT NULL CHECK(json_valid(payload))) STRICT`
}

func rejection(code ioerrors.Code) error {
	kind := ioerrors.KindValidation
	switch code {
	case "EDB_REVISION_CONFLICT", "EDB_IMMUTABLE_CONFLICT":
		kind = ioerrors.KindConflict
	case "EDB_KEY_UNAVAILABLE", "EDB_USAGE_UNKNOWN", "EDB_BACKUP_PUBLICATION_UNKNOWN", "EDB_ARTIFACT_VERIFY", "EDB_INVALID_RECORD", "EDB_INVALID_CATALOG", "EDB_COMMIT_OUTCOME_UNKNOWN", "EDB_CLOCK_UNAVAILABLE", "EDB_CLOCK_UNCERTAIN", "EDB_IDENTITY_UNAVAILABLE", "EDB_CLOSED_OR_UNAVAILABLE", "EDB_STORAGE_FULL", "EDB_DISK_PRESSURE":
		kind = ioerrors.KindAvailability
	}
	if code == ioerrors.CodeNotFound {
		kind = ioerrors.KindNotFound
	}
	if code == ioerrors.CodeConflict {
		kind = ioerrors.KindConflict
	}
	return ioerrors.New(code, "database operation rejected", ioerrors.WithKind(kind), ioerrors.WithPublicMessage("database operation rejected"))
}
func validKey(s string) bool {
	if len(s) < 1 || len(s) > 128 || !utf8.ValidString(s) || strings.HasPrefix(s, "_ioedb_") {
		return false
	}
	for _, c := range s {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '-') {
			return false
		}
	}
	return true
}
func descriptionOK(s string) bool { return len(s) <= 4096 && utf8.ValidString(s) }
func hash(v any) string {
	b, _ := json.Marshal(v)
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}
func semantic(d descriptor) descriptor {
	d.Description = ""
	d.Indexes = append([]IndexSpec(nil), d.Indexes...)
	for i := range d.Indexes {
		d.Indexes[i].Description = ""
	}
	d.Fields = append([]fieldDescriptor(nil), d.Fields...)
	var clean func([]fieldDescriptor) []fieldDescriptor
	clean = func(in []fieldDescriptor) []fieldDescriptor {
		out := append([]fieldDescriptor(nil), in...)
		for i := range out {
			out[i].Description = ""
			out[i].Children = clean(out[i].Children)
			if out[i].Protection != nil {
				spec := *out[i].Protection
				logical := spec.Logical
				logical.Description = ""
				logical.Children = clean(logical.Children)
				spec.Logical = logical
				out[i].Protection = &spec
			}
		}
		return out
	}
	d.Fields = clean(d.Fields)
	return d
}
func structural(c collectionDef) string {
	return hash(struct {
		Namespace, Name string
		Schema          descriptor
	}{c.Namespace, c.Name, semantic(c.Schema)})
}

// Snapshot returns deterministic non-executable JSON describing this manifest.
func (m Manifest) Snapshot() ([]byte, error) { return json.Marshal(m.collections) }

// Fingerprint excludes descriptions, runtime options, Go names and local IDs.
func (m Manifest) Fingerprint() string {
	a := make([]string, len(m.collections))
	for i, c := range m.collections {
		a[i] = structural(c)
	}
	return hash(a)
}

// Compose selects explicit modules; duplicates are errors, never last-wins.
func Compose(modules ...Manifest) (Manifest, error) {
	var out Manifest
	seen := map[string]bool{}
	nsDescriptions := map[string]string{}
	for _, m := range modules {
		for _, c := range m.collections {
			var ttlErr error
			c.Schema.TTL, ttlErr = normalizeTTL(c.Schema.TTL)
			if ttlErr != nil {
				return Manifest{}, ttlErr
			}
			k := c.Namespace + "/" + c.Name
			if !validKey(c.Namespace) || !validKey(c.Name) || seen[k] || !descriptionOK(c.Description) || !descriptionOK(c.NamespaceDescription) {
				return Manifest{}, rejection(ioerrors.CodeInvalidArgument)
			}
			if s, ok := nsDescriptions[c.Namespace]; ok && s != c.NamespaceDescription {
				return Manifest{}, rejection(ioerrors.CodeConflict)
			}
			nsDescriptions[c.Namespace] = c.NamespaceDescription
			seen[k] = true
			out.collections = append(out.collections, c)
		}
	}
	if len(out.collections) < 1 || len(out.collections) > 128 {
		return Manifest{}, rejection(ioerrors.CodeInvalidArgument)
	}
	sort.Slice(out.collections, func(i, j int) bool {
		a, b := out.collections[i], out.collections[j]
		return a.Namespace+"/"+a.Name < b.Namespace+"/"+b.Name
	})
	return out, nil
}
func execBound(c *sqlite3.Conn, q string, args ...any) error {
	s, _, e := c.Prepare(q)
	if e != nil {
		return e
	}
	defer s.Close()
	for i, v := range args {
		switch x := v.(type) {
		case nil:
			e = s.BindNull(i + 1)
		case string:
			e = s.BindText(i+1, x)
		case []byte:
			e = s.BindBlob(i+1, x)
		case int64:
			e = s.BindInt64(i+1, x)
		default:
			return rejection(ioerrors.CodeInvalidArgument)
		}
		if e != nil {
			return e
		}
	}
	return s.Exec()
}
func visitFields(fields []fieldDescriptor, fn func(fieldDescriptor) error) error {
	for _, f := range fields {
		if e := fn(f); e != nil {
			return e
		}
		if e := visitFields(f.Children, fn); e != nil {
			return e
		}
	}
	return nil
}
func initializeCatalog(c *sqlite3.Conn, m Manifest) error {
	for _, q := range []string{namespaceDDL, collectionDDL, schemaDDL, fieldDDL, indexDDL} {
		if e := c.Exec(q); e != nil {
			return e
		}
	}
	return initializeCatalogEntries(c, m)
}
func initializeCatalogEntries(c *sqlite3.Conn, m Manifest) error {
	ns := map[string]NamespaceID{}
	s, _, e := c.Prepare("SELECT id,name FROM _ioedb_namespaces")
	if e != nil {
		return e
	}
	for s.Step() {
		var id NamespaceID
		if id.UnmarshalBinary(s.ColumnBlob(0, nil)) != nil {
			s.Close()
			return rejection("EDB_INVALID_CATALOG")
		}
		ns[s.ColumnText(1)] = id
	}
	e = s.Err()
	s.Close()
	if e != nil {
		return e
	}
	for _, d := range m.collections {
		n, ok := ns[d.Namespace]
		if !ok {
			var e error
			n, e = NewNamespaceID()
			if e != nil {
				return e
			}
			ns[d.Namespace] = n
			if e = execBound(c, "INSERT INTO _ioedb_namespaces VALUES(?,?,?)", n[:], d.Namespace, d.NamespaceDescription); e != nil {
				return e
			}
		}
		id, e := NewCollectionID()
		if e != nil {
			return e
		}
		sid, e := NewSchemaID()
		if e != nil {
			return e
		}
		physical := "c_" + hex.EncodeToString(id[:])
		fields := map[string]FieldID{}
		if e = visitFields(d.Schema.Fields, func(f fieldDescriptor) error {
			fid, err := NewFieldID()
			if err != nil {
				return err
			}
			fields[f.Path] = fid
			return execBound(c, "INSERT INTO _ioedb_fields VALUES(?,?,?,?)", fid[:], sid[:], f.Path, f.Description)
		}); e != nil {
			return e
		}
		// Field foreign keys require schema first; deferred validation is scoped to bootstrap.
		if e = execBound(c, "INSERT INTO _ioedb_collections VALUES(?,?,?,?,?,?)", id[:], n[:], d.Name, physical, sid[:], d.Description); e != nil {
			return e
		}
		raw, e := json.Marshal(d.Schema)
		if e != nil {
			return e
		}
		fingerprint := hash(struct {
			Schema descriptor
			ID     SchemaID
			Fields map[string]FieldID
		}{semantic(d.Schema), sid, fields})
		if e = execBound(c, "INSERT INTO _ioedb_schemas VALUES(?,?,?,?,?)", sid[:], id[:], int64(d.Schema.Version), string(raw), fingerprint); e != nil {
			return e
		}
		if e = c.Exec(recordDDL(physical)); e != nil {
			return e
		}
		if d.Schema.TTL.Mode != "Disabled" {
			if e = c.Exec(ttlIndexDDL(physical)); e != nil {
				return e
			}
		}
		if e = initializeIndexes(c, id, physical, d.Schema); e != nil {
			return e
		}
	}
	return nil
}

func readText(c *sqlite3.Conn, q string) (string, error) {
	s, _, e := c.Prepare(q)
	if e != nil {
		return "", e
	}
	defer s.Close()
	if !s.Step() {
		return "", rejection("EDB_INVALID_CATALOG")
	}
	v := s.ColumnText(0)
	if s.Step() || s.Err() != nil {
		return "", rejection("EDB_INVALID_CATALOG")
	}
	return v, nil
}
func checkDDL(c *sqlite3.Conn, name, want string) error {
	s, _, e := c.Prepare("SELECT sql FROM sqlite_schema WHERE name=? AND type='table'")
	if e != nil {
		return e
	}
	defer s.Close()
	if e = s.BindText(1, name); e != nil {
		return e
	}
	if !s.Step() || s.ColumnText(0) != want {
		return rejection("EDB_INVALID_CATALOG")
	}
	if s.Step() {
		return rejection("EDB_INVALID_CATALOG")
	}
	return s.Err()
}

func loadCatalog(c *sqlite3.Conn) (map[string]catalogCollection, error) {
	for _, x := range []struct{ name, ddl string }{{"_ioedb_namespaces", namespaceDDL}, {"_ioedb_collections", collectionDDL}, {"_ioedb_schemas", schemaDDL}, {"_ioedb_fields", fieldDDL}} {
		if e := checkDDL(c, x.name, x.ddl); e != nil {
			return nil, e
		}
	}
	s, _, e := c.Prepare(`SELECT n.id,n.name,n.description,c.id,c.name,c.physical_name,c.schema_id,c.description,s.version,s.descriptor,s.fingerprint FROM _ioedb_namespaces n JOIN _ioedb_collections c ON c.namespace_id=n.id JOIN _ioedb_schemas s ON s.id=c.schema_id AND s.collection_id=c.id ORDER BY n.name,c.name`)
	if e != nil {
		return nil, e
	}
	defer s.Close()
	out := map[string]catalogCollection{}
	namespaceIDs := map[NamespaceID]bool{}
	totalFields := 0
	for s.Step() {
		var x catalogCollection
		if x.NamespaceID.UnmarshalBinary(s.ColumnBlob(0, nil)) != nil || x.ID.UnmarshalBinary(s.ColumnBlob(3, nil)) != nil || x.SchemaID.UnmarshalBinary(s.ColumnBlob(6, nil)) != nil {
			return nil, rejection("EDB_INVALID_CATALOG")
		}
		x.Def.Namespace = s.ColumnText(1)
		x.Def.NamespaceDescription = s.ColumnText(2)
		x.Def.Name = s.ColumnText(4)
		x.Physical = s.ColumnText(5)
		x.Def.Description = s.ColumnText(7)
		if json.Unmarshal([]byte(s.ColumnText(9)), &x.Def.Schema) != nil || int64(x.Def.Schema.Version) != s.ColumnInt64(8) || x.Def.Schema.Version < 1 || !validKey(x.Def.Namespace) || !validKey(x.Def.Name) || !descriptionOK(x.Def.Description) || !descriptionOK(x.Def.NamespaceDescription) || x.Physical != "c_"+hex.EncodeToString(x.ID[:]) {
			return nil, rejection("EDB_INVALID_CATALOG")
		}
		if e = checkDDL(c, x.Physical, recordDDL(x.Physical)); e != nil {
			return nil, e
		}
		f, _, err := c.Prepare("SELECT id,path,description FROM _ioedb_fields WHERE schema_id=? ORDER BY path")
		if err != nil {
			return nil, err
		}
		if err = f.BindBlob(1, x.SchemaID[:]); err != nil {
			f.Close()
			return nil, err
		}
		x.Fields = map[string]FieldID{}
		descs := map[string]string{}
		for f.Step() {
			var id FieldID
			if id.UnmarshalBinary(f.ColumnBlob(0, nil)) != nil {
				f.Close()
				return nil, rejection("EDB_INVALID_CATALOG")
			}
			x.Fields[f.ColumnText(1)] = id
			descs[f.ColumnText(1)] = f.ColumnText(2)
		}
		err = f.Err()
		f.Close()
		if err != nil {
			return nil, err
		}
		count := 0
		if e = visitFields(x.Def.Schema.Fields, func(fd fieldDescriptor) error {
			count++
			if _, ok := x.Fields[fd.Path]; !ok || descs[fd.Path] != fd.Description {
				return rejection("EDB_INVALID_CATALOG")
			}
			return nil
		}); e != nil || count != len(x.Fields) {
			return nil, rejection("EDB_INVALID_CATALOG")
		}
		x.Fingerprint = s.ColumnText(10)
		if x.Fingerprint != hash(struct {
			Schema descriptor
			ID     SchemaID
			Fields map[string]FieldID
		}{semantic(x.Def.Schema), x.SchemaID, x.Fields}) {
			return nil, rejection("EDB_INVALID_CATALOG")
		}
		namespaceIDs[x.NamespaceID] = true
		totalFields += len(x.Fields)
		out[x.Def.Namespace+"/"+x.Def.Name] = x
	}
	if e = s.Err(); e != nil {
		return nil, e
	}
	if len(out) < 1 || len(out) > 128 {
		return nil, rejection("EDB_INVALID_CATALOG")
	}
	// No invisible orphan rows, foreign tables, triggers, views or extra indexes.
	for _, q := range []string{`SELECT count(*) FROM _ioedb_collections`, `SELECT count(*) FROM _ioedb_schemas`} {
		n, err := readText(c, q)
		if err != nil || n != fmtInt(len(out)) {
			return nil, rejection("EDB_INVALID_CATALOG")
		}
	}
	for _, x := range []struct {
		q string
		n int
	}{{"SELECT count(*) FROM _ioedb_namespaces", len(namespaceIDs)}, {"SELECT count(*) FROM _ioedb_fields", totalFields}} {
		n, err := readText(c, x.q)
		if err != nil || n != fmtInt(x.n) {
			return nil, rejection("EDB_INVALID_CATALOG")
		}
	}
	indexNames, err := loadIndexes(c, out)
	if err != nil {
		return nil, err
	}
	for _, b := range out {
		policy, err := normalizeTTL(b.Def.Schema.TTL)
		if err != nil || policy != b.Def.Schema.TTL {
			return nil, rejection("EDB_TTL_POLICY")
		}
		if policy.Mode != "Disabled" {
			name := ttlIndexName(b.Physical)
			q, err := readText(c, "SELECT sql FROM sqlite_schema WHERE name="+sqlQuote(name)+" AND type='index'")
			if err != nil || q != ttlIndexDDL(b.Physical) {
				return nil, rejection("EDB_TTL_INDEX_DRIFT")
			}
			indexNames[name] = true
		}
	}
	_, hasLedger, ledgerErr := loadMigrationLedger(c)
	if ledgerErr != nil {
		return nil, ledgerErr
	}
	allowed := map[string]bool{"_ioedb_indexes": true, "_ioedb_database": true, "_ioedb_namespaces": true, "_ioedb_collections": true, "_ioedb_schemas": true, "_ioedb_fields": true}
	if hasLedger {
		allowed["_ioedb_migrations"] = true
	}
	for _, x := range out {
		allowed[x.Physical] = true
	}
	objects, _, e := c.Prepare("SELECT name,type,sql FROM sqlite_schema WHERE name NOT LIKE 'sqlite_%'")
	if e != nil {
		return nil, e
	}
	defer objects.Close()
	for objects.Step() {
		if (objects.ColumnText(1) != "table" || !allowed[objects.ColumnText(0)]) && (objects.ColumnText(1) != "index" || !indexNames[objects.ColumnText(0)]) {
			return nil, rejection("EDB_INVALID_CATALOG")
		}
	}
	if e = objects.Err(); e != nil {
		return nil, e
	}
	fk, _, e := c.Prepare("PRAGMA foreign_key_check")
	if e != nil {
		return nil, e
	}
	defer fk.Close()
	if fk.Step() {
		return nil, rejection("EDB_INVALID_CATALOG")
	}
	return out, fk.Err()
}
func fmtInt(n int) string { return strconv.Itoa(n) }

func bindCatalog(ctx context.Context, d *Database, m Manifest, mode ComparisonMode) error {
	if mode != Strict && mode != Required {
		return rejection(ioerrors.CodeInvalidArgument)
	}
	return d.engine.Read(ctx, func(c *sqlite3.Conn) error {
		actual, e := loadCatalog(c)
		if e != nil {
			return e
		}
		for k, x := range actual {
			bound, err := bindDescriptor(x.Def.Schema, d.registry, nil)
			if err != nil {
				return err
			}
			x.Def.Schema = bound
			actual[k] = x
		}
		d.catalog = actual
		d.differences = nil
		selected := map[string]bool{}
		for _, want := range m.collections {
			k := want.Namespace + "/" + want.Name
			selected[k] = true
			got, ok := actual[k]
			if !ok {
				d.differences = append(d.differences, Difference{Scope: k, Kind: "Missing"})
				continue
			}
			if want.Schema.Version != got.Def.Schema.Version {
				d.differences = append(d.differences, Difference{Scope: k, Kind: "VersionMismatch", Expected: fmtInt(int(want.Schema.Version)), Actual: fmtInt(int(got.Def.Schema.Version))})
				continue
			}
			if structural(want) != structural(got.Def) {
				d.differences = append(d.differences, Difference{Scope: k, Kind: "FingerprintMismatch", Expected: structural(want), Actual: structural(got.Def)})
				continue
			}
			if hash(want.Schema) != hash(got.Def.Schema) || want.Description != got.Def.Description || want.NamespaceDescription != got.Def.NamespaceDescription {
				d.differences = append(d.differences, Difference{Scope: k, Kind: "DescriptionChanged"})
			}
			got.Def.model = want.model
			actual[k] = got
		}
		for k := range actual {
			if !selected[k] {
				d.differences = append(d.differences, Difference{Scope: k, Kind: "Extra"})
			}
		}
		sort.Slice(d.differences, func(i, j int) bool { return d.differences[i].Scope < d.differences[j].Scope })
		for _, diff := range d.differences {
			if diff.Kind != "DescriptionChanged" && (diff.Kind != "Extra" || mode == Strict) {
				return &CompatibilityError{details: append([]Difference(nil), d.differences...), cause: rejection("EDB_MANIFEST_MISMATCH")}
			}
		}
		return nil
	})
}

// Differences returns detached compatibility information, without modifying storage.
func (d *Database) Differences() []Difference { return append([]Difference(nil), d.differences...) }

// CompatibilityError exposes safe structural differences on a failed Open.
// It unwraps to the stable go-ioerrors schema error; it is not an executable plan.
type CompatibilityError struct {
	details []Difference
	cause   error
}

func (e *CompatibilityError) Error() string { return "database manifest incompatible" }
func (e *CompatibilityError) Unwrap() error { return e.cause }
func (e *CompatibilityError) Differences() []Difference {
	return append([]Difference(nil), e.details...)
}
