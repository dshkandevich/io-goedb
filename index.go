package ioedb

import (
	"encoding/hex"
	"encoding/json"
	"reflect"
	"sort"
	"strings"

	"github.com/ncruces/go-sqlite3"
)

// IndexField declares ordered scalar keys. NOCASE is ASCII-only, explicitly opt-in.
type IndexField struct {
	Path       string
	Descending bool
	Collation  string
}

// PartialPredicate is a bounded deterministic conjunction term. Operators are
// Eq/Ne/Lt/Lte/Gt/Gte/Exists/IsNull/IsMissing; no SQL, clock or callbacks.
type PartialPredicate struct {
	Path, Operator string
	Value          json.RawMessage
}

// IndexSpec is a versioned native scalar B-tree declaration. Presence is AllValues,
// PresentOnly or NonNullOnly. Native UNIQUE treats SQL NULLs as distinct.
type IndexSpec struct {
	Name        string
	Version     uint32
	Fields      []IndexField
	Unique      bool
	Presence    string
	Partial     []PartialPredicate
	Description string
}
type catalogIndex struct {
	ID       IndexID
	Spec     IndexSpec
	Physical string
}

const indexDDL = `CREATE TABLE _ioedb_indexes (id BLOB PRIMARY KEY CHECK(length(id)=16), collection_id BLOB NOT NULL REFERENCES _ioedb_collections(id), name TEXT NOT NULL, descriptor TEXT NOT NULL, physical_name TEXT NOT NULL UNIQUE, UNIQUE(collection_id,name)) STRICT`

// Partial creates a static typed partial-index term. Invalid values fail schema binding.
func Partial(path, operator string, value any) PartialPredicate {
	b, e := json.Marshal(value)
	if e != nil {
		b = nil
	}
	return PartialPredicate{path, operator, b}
}

// WithIndexes returns a detached schema with explicitly selected native indexes.
func (s Schema[T]) WithIndexes(specs ...IndexSpec) (Schema[T], error) {
	if len(specs) > 16 {
		return Schema[T]{}, rejection("EDB_INDEX_INVALID")
	}
	raw, e := json.Marshal(specs)
	if e != nil {
		return Schema[T]{}, rejection("EDB_INDEX_INVALID")
	}
	var frozen []IndexSpec
	if json.Unmarshal(raw, &frozen) != nil {
		return Schema[T]{}, rejection("EDB_INDEX_INVALID")
	}
	names := map[string]bool{}
	for i := range frozen {
		x := &frozen[i]
		if x.Version == 0 {
			x.Version = 1
		}
		if x.Presence == "" {
			x.Presence = "AllValues"
		}
		if !validKey(x.Name) || names[x.Name] || !descriptionOK(x.Description) || x.Version != 1 || len(x.Fields) < 1 || len(x.Fields) > 4 || len(x.Partial) > 8 {
			return Schema[T]{}, rejection("EDB_INDEX_INVALID")
		}
		names[x.Name] = true
		if _, e = indexSQL("i_validation", "c_validation", *x, s.desc.Fields); e != nil {
			return Schema[T]{}, e
		}
	}
	sort.Slice(frozen, func(i, j int) bool { return frozen[i].Name < frozen[j].Name })
	s.desc.Indexes = frozen
	return s, nil
}
func schemaPath(fields []fieldDescriptor, path string) (fieldDescriptor, error) {
	parts := strings.Split(path, ".")
	if len(parts) > maxDepth || len(path) > 512 {
		return fieldDescriptor{}, rejection("EDB_QUERY_PATH")
	}
	current := fields
	for i, p := range parts {
		if !validKey(p) {
			return fieldDescriptor{}, rejection("EDB_QUERY_PATH")
		}
		f, ok := findField(current, p)
		if !ok {
			return fieldDescriptor{}, rejection("EDB_QUERY_PATH")
		}
		if f.Kind == "protected" {
			return fieldDescriptor{}, rejection("EDB_PROTECTED_QUERY")
		}
		if i == len(parts)-1 {
			return f, nil
		}
		if f.Kind != "object" {
			return fieldDescriptor{}, rejection("EDB_QUERY_PATH")
		}
		current = f.Children
	}
	return fieldDescriptor{}, rejection("EDB_QUERY_PATH")
}
func jsonPath(path string) string {
	parts := strings.Split(path, ".")
	return `$."` + strings.Join(parts, `"."`) + `"`
}
func sqlQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }
func scalarExpression(fields []fieldDescriptor, path, source string) (string, string, fieldDescriptor, error) {
	f, e := schemaPath(fields, path)
	if e != nil {
		return "", "", f, e
	}
	if source == "" {
		source = "payload"
	}
	p := sqlQuote(jsonPath(path))
	return "json_extract(" + source + "," + p + ")", "json_type(" + source + "," + p + ")", f, nil
}
func capabilities(f fieldDescriptor) CodecCapabilities {
	if f.Kind == "custom" {
		return f.Capabilities
	}
	return StandardCapabilities(f.Kind)
}
func indexSQL(name, table string, x IndexSpec, fields []fieldDescriptor) (string, error) {
	if x.Version != 1 || !validKey(x.Name) || !descriptionOK(x.Description) || len(x.Fields) < 1 || len(x.Fields) > 4 || len(x.Partial) > 8 {
		return "", rejection("EDB_INDEX_INVALID")
	}
	var keys, predicates []string
	seen := map[string]bool{}
	for _, key := range x.Fields {
		expr, typ, f, e := scalarExpression(fields, key.Path, "")
		if e != nil || !capabilities(f).Index || seen[key.Path] {
			return "", rejection("EDB_INDEX_INVALID")
		}
		seen[key.Path] = true
		col := key.Collation
		if col == "" {
			col = "BINARY"
		}
		if col != "BINARY" && (col != "NOCASE" || f.Kind != "string") {
			return "", rejection("EDB_INDEX_COLLATION")
		}
		expr += " COLLATE " + col
		if key.Descending {
			expr += " DESC"
		} else {
			expr += " ASC"
		}
		keys = append(keys, expr)
		switch x.Presence {
		case "AllValues":
		case "PresentOnly":
			predicates = append(predicates, typ+" IS NOT NULL")
		case "NonNullOnly":
			predicates = append(predicates, typ+" IS NOT NULL AND "+typ+"!='null'")
		default:
			return "", rejection("EDB_INDEX_PRESENCE")
		}
	}
	for _, p := range x.Partial {
		expr, typ, f, e := scalarExpression(fields, p.Path, "")
		if e != nil {
			return "", e
		}
		q, e := partialSQL(expr, typ, f, p)
		if e != nil {
			return "", e
		}
		predicates = append(predicates, q)
	}
	unique := ""
	if x.Unique {
		unique = "UNIQUE "
	}
	q := "CREATE " + unique + "INDEX " + name + " ON " + table + " (" + strings.Join(keys, ",") + ")"
	if len(predicates) > 0 {
		q += " WHERE (" + strings.Join(predicates, ") AND (") + ")"
	}
	return q, nil
}
func partialSQL(expr, typ string, f fieldDescriptor, p PartialPredicate) (string, error) {
	switch p.Operator {
	case "Exists":
		return typ + " IS NOT NULL", nil
	case "IsMissing":
		return typ + " IS NULL", nil
	case "IsNull":
		return typ + "='null'", nil
	}
	v, e := strictJSON(p.Value)
	if e != nil || validateValue(v, f, false) != nil || v == nil || !capabilities(f).Equality {
		return "", rejection("EDB_INDEX_PREDICATE")
	}
	literal, e := sqlLiteral(v)
	if e != nil {
		return "", e
	}
	op := ""
	switch p.Operator {
	case "Eq":
		op = "="
	case "Ne":
		op = "!="
	case "Lt":
		op = "<"
	case "Lte":
		op = "<="
	case "Gt":
		op = ">"
	case "Gte":
		op = ">="
	default:
		return "", rejection("EDB_INDEX_PREDICATE")
	}
	if op != "=" && op != "!=" && !capabilities(f).Order {
		return "", rejection("EDB_INDEX_PREDICATE")
	}
	return expr + op + literal, nil
}
func sqlLiteral(v any) (string, error) {
	switch x := v.(type) {
	case string:
		return sqlQuote(x), nil
	case bool:
		if x {
			return "1", nil
		}
		return "0", nil
	case json.Number:
		return string(x), nil
	}
	return "", rejection("EDB_INDEX_PREDICATE")
}
func initializeIndexes(c *sqlite3.Conn, id CollectionID, physical string, d descriptor) error {
	for _, x := range d.Indexes {
		indexID, e := NewIndexID()
		if e != nil {
			return e
		}
		name := "i_" + hex.EncodeToString(indexID[:])
		q, e := indexSQL(name, physical, x, d.Fields)
		if e != nil {
			return e
		}
		if e = c.Exec(q); e != nil {
			return e
		}
		raw, _ := json.Marshal(x)
		if e = execBound(c, "INSERT INTO _ioedb_indexes VALUES(?,?,?,?,?)", indexID[:], id[:], x.Name, string(raw), name); e != nil {
			return e
		}
	}
	return nil
}
func loadIndexes(c *sqlite3.Conn, actual map[string]catalogCollection) (map[string]bool, error) {
	if e := checkDDL(c, "_ioedb_indexes", indexDDL); e != nil {
		return nil, e
	}
	allowed := map[string]bool{}
	total := 0
	for key, b := range actual {
		b.Indexes = map[string]catalogIndex{}
		s, _, e := c.Prepare("SELECT id,name,descriptor,physical_name FROM _ioedb_indexes WHERE collection_id=?")
		if e != nil {
			return nil, e
		}
		if e = s.BindBlob(1, b.ID[:]); e != nil {
			s.Close()
			return nil, e
		}
		for s.Step() {
			var x catalogIndex
			if x.ID.UnmarshalBinary(s.ColumnBlob(0, nil)) != nil || json.Unmarshal([]byte(s.ColumnText(2)), &x.Spec) != nil || x.Spec.Name != s.ColumnText(1) {
				s.Close()
				return nil, rejection("EDB_INVALID_CATALOG")
			}
			x.Physical = s.ColumnText(3)
			if x.Physical != "i_"+hex.EncodeToString(x.ID[:]) {
				s.Close()
				return nil, rejection("EDB_INVALID_CATALOG")
			}
			q, e := indexSQL(x.Physical, b.Physical, x.Spec, b.Def.Schema.Fields)
			if e != nil {
				s.Close()
				return nil, e
			}
			check, _, e := c.Prepare("SELECT sql FROM sqlite_schema WHERE name=? AND type='index'")
			if e != nil {
				s.Close()
				return nil, e
			}
			if e = check.BindText(1, x.Physical); e != nil {
				check.Close()
				s.Close()
				return nil, e
			}
			if !check.Step() || check.ColumnText(0) != q {
				check.Close()
				s.Close()
				return nil, rejection("EDB_INDEX_DRIFT")
			}
			err := check.Err()
			check.Close()
			if err != nil {
				s.Close()
				return nil, err
			}
			b.Indexes[x.Spec.Name] = x
			allowed[x.Physical] = true
			total++
		}
		e = s.Err()
		s.Close()
		if e != nil {
			return nil, e
		}
		if len(b.Indexes) != len(b.Def.Schema.Indexes) {
			return nil, rejection("EDB_INDEX_DRIFT")
		}
		for _, x := range b.Def.Schema.Indexes {
			got, ok := b.Indexes[x.Name]
			if !ok || !reflect.DeepEqual(got.Spec, x) {
				return nil, rejection("EDB_INDEX_DRIFT")
			}
		}
		actual[key] = b
	}
	n, e := readText(c, "SELECT count(*) FROM _ioedb_indexes")
	if e != nil || n != fmtInt(total) {
		return nil, rejection("EDB_INVALID_CATALOG")
	}
	return allowed, nil
}
