package ioedb

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"strings"

	"github.com/ncruces/go-sqlite3"
	ioerrors "gitlab.p0w.ru/adm/go-libs/go-ioerrors"
)

// Sort selects a qualified required non-null scalar field, with ID tie-breaker.
type Sort struct {
	Path       string
	Descending bool
	Collation  string
}

// Query is an immutable specification. Builder methods return detached values.
type Query struct {
	filter Filter
	sort   []Sort
	limit  int
	scan   bool
	after  string
}

func Select(f Filter) Query             { return Query{filter: f, limit: 100} }
func (q Query) OrderBy(s ...Sort) Query { q.sort = append([]Sort(nil), s...); return q }
func (q Query) Limit(n int) Query       { q.limit = n; return q }

// AllowScan explicitly admits context-bounded scans; LIMIT is not a work bound.
func (q Query) AllowScan() Query          { q.scan = true; return q }
func (q Query) After(cursor string) Query { q.after = cursor; return q }

// Page contains a bounded result and forward cursor; no implicit count is executed.
// Each page uses a new read snapshot; concurrent changes can cause gaps/repeats.
type Page[T any] struct {
	Items      []Record[T]
	NextCursor string
	HasMore    bool
}
type cursorData struct {
	Version       int
	Database      DatabaseID
	Collection    CollectionID
	Generation    StorageGenerationID
	Schema, Query string
	Last          []json.RawMessage
}
type sortKey struct {
	expr  string
	desc  bool
	field fieldDescriptor
	id    bool
}

func guaranteedPath(fields []fieldDescriptor, path string) bool {
	parts := strings.Split(path, ".")
	for i, p := range parts {
		f, ok := findField(fields, p)
		if !ok || !f.Required || f.Nullable {
			return false
		}
		if i < len(parts)-1 {
			if f.Kind != "object" {
				return false
			}
			fields = f.Children
		}
	}
	return true
}
func sortKeys(b catalogCollection, specs []Sort) ([]sortKey, error) {
	if len(specs) > 2 {
		return nil, rejection("EDB_QUERY_SORT")
	}
	var out []sortKey
	seen := map[string]bool{}
	for _, s := range specs {
		if s.Path == "$id" {
			if len(specs) != 1 || s.Collation != "" {
				return nil, rejection("EDB_QUERY_SORT")
			}
			return []sortKey{{expr: "id", desc: s.Descending, id: true}}, nil
		}
		expr, _, f, e := scalarExpression(b.Def.Schema.Fields, s.Path, "")
		if e != nil || !guaranteedPath(b.Def.Schema.Fields, s.Path) || !capabilities(f).Order || seen[s.Path] {
			return nil, rejection("EDB_QUERY_SORT")
		}
		seen[s.Path] = true
		col := s.Collation
		if col == "" {
			col = "BINARY"
		}
		if col != "BINARY" && (col != "NOCASE" || f.Kind != "string") {
			return nil, rejection("EDB_QUERY_SORT")
		}
		out = append(out, sortKey{expr: expr + " COLLATE " + col, desc: s.Descending, field: f})
	}
	return append(out, sortKey{expr: "id", id: true}), nil
}
func indexedFilter(f Filter, b catalogCollection) bool {
	if f.n == nil {
		return false
	}
	n := f.n
	if n.op == "And" {
		for _, c := range n.children {
			if indexedFilter(c, b) {
				return true
			}
		}
		return false
	}
	if n.op == "Or" {
		if len(n.children) == 0 {
			return false
		}
		for _, c := range n.children {
			if !indexedFilter(c, b) {
				return false
			}
		}
		return true
	}
	switch n.op {
	case "Eq", "Ne", "Lt", "Lte", "Gt", "Gte", "Between", "In", "NotIn":
	default:
		return false
	}
	for _, x := range b.Indexes {
		if len(x.Spec.Fields) > 0 && x.Spec.Fields[0].Path == n.path && len(x.Spec.Partial) == 0 && x.Spec.Presence == "AllValues" {
			return true
		}
	}
	return false
}
func bindStatement(s *sqlite3.Stmt, args []any) error {
	for i, v := range args {
		var e error
		switch x := v.(type) {
		case string:
			e = s.BindText(i+1, x)
		case int64:
			e = s.BindInt64(i+1, x)
		case float64:
			e = s.BindFloat(i+1, x)
		case []byte:
			e = s.BindBlob(i+1, x)
		default:
			return rejection("EDB_QUERY_TYPE")
		}
		if e != nil {
			return e
		}
	}
	return nil
}
func cursorLast(r storedRecord, keys []sortKey) ([]json.RawMessage, error) {
	v, e := strictJSON(r.raw)
	if e != nil {
		return nil, e
	}
	m := v.(map[string]any)
	var last []json.RawMessage
	for _, k := range keys {
		var x any
		if k.id {
			x = r.id.String()
		} else {
			x = pathValue(m, k.field.Path)
		}
		raw, e := json.Marshal(x)
		if e != nil {
			return nil, e
		}
		last = append(last, raw)
	}
	return last, nil
}
func pathValue(v any, path string) any {
	for _, p := range strings.Split(path, ".") {
		m, ok := v.(map[string]any)
		if !ok {
			return nil
		}
		v = m[p]
	}
	return v
}
func cursorPredicate(cur cursorData, keys []sortKey) (string, []any, error) {
	if len(cur.Last) != len(keys) {
		return "", nil, rejection("EDB_CURSOR_INVALID")
	}
	var values []any
	for i, k := range keys {
		v, e := strictJSON(cur.Last[i])
		if e != nil {
			return "", nil, e
		}
		if k.id {
			s, ok := v.(string)
			if !ok {
				return "", nil, rejection("EDB_CURSOR_INVALID")
			}
			id, e := ParseRecordID(s)
			if e != nil {
				return "", nil, rejection("EDB_CURSOR_INVALID")
			}
			values = append(values, append([]byte(nil), id[:]...))
		} else {
			if e = validateValue(v, k.field, false); e != nil {
				return "", nil, rejection("EDB_CURSOR_INVALID")
			}
			values = append(values, bindValue(v))
		}
	}
	var clauses []string
	var args []any
	for i, k := range keys {
		var prefix []string
		for j := 0; j < i; j++ {
			prefix = append(prefix, keys[j].expr+"=?")
			args = append(args, values[j])
		}
		op := ">"
		if k.desc {
			op = "<"
		}
		prefix = append(prefix, k.expr+op+"?")
		args = append(args, values[i])
		clauses = append(clauses, "("+strings.Join(prefix, " AND ")+")")
	}
	return "(" + strings.Join(clauses, " OR ") + ")", args, nil
}
func (c *Collection[T]) findOn(ctx context.Context, conn *sqlite3.Conn, q Query) (Page[T], error) {
	var out Page[T]
	if q.limit < 1 || q.limit > c.db.resources.ResultRows {
		return out, rejection("EDB_QUERY_LIMIT")
	}
	cf, e := compileFilter(q.filter, c.schema.desc.Fields)
	if e != nil {
		return out, e
	}
	keys, e := sortKeys(c.binding, q.sort)
	if e != nil {
		return out, e
	}
	if !q.scan && (cf.scan || q.filter.n.op != "All" && !indexedFilter(q.filter, c.binding) || len(q.sort) > 0) {
		return out, rejection("EDB_SCAN_REQUIRED")
	}
	now, e := c.db.readTime(ctx, c.binding)
	if e != nil {
		return out, e
	}
	queryHash := hash([]any{cf.shape, q.sort})
	where := cf.sql
	args := append([]any(nil), cf.args...)
	if q.after != "" {
		if len(q.after) > 8192 {
			return out, rejection("EDB_CURSOR_INVALID")
		}
		raw, e := base64.RawURLEncoding.DecodeString(q.after)
		if e != nil {
			return out, rejection("EDB_CURSOR_INVALID")
		}
		if _, e = strictJSON(raw); e != nil {
			return out, rejection("EDB_CURSOR_INVALID")
		}
		var cur cursorData
		if json.Unmarshal(raw, &cur) != nil || cur.Version != 1 || cur.Database != c.db.Metadata().DatabaseID || cur.Collection != c.binding.ID || cur.Generation != c.db.Metadata().GenerationID || cur.Schema != c.binding.Fingerprint || cur.Query != queryHash {
			return out, rejection("EDB_CURSOR_MISMATCH")
		}
		predicate, more, e := cursorPredicate(cur, keys)
		if e != nil {
			return out, e
		}
		where = "(" + where + ") AND " + predicate
		args = append(args, more...)
	}
	where = "(" + where + ") AND (expires_at IS NULL OR expires_at>?)"
	args = append(args, now.UnixMicro())
	var order []string
	for _, k := range keys {
		direction := " ASC"
		if k.desc {
			direction = " DESC"
		}
		order = append(order, k.expr+direction)
	}
	// Visibility is added outside the Boolean AST here; CORE-004 activates expiry.
	s, _, e := conn.Prepare("SELECT id FROM " + c.binding.Physical + " WHERE (" + where + ") ORDER BY " + strings.Join(order, ",") + " LIMIT ?")
	if e != nil {
		return out, e
	}
	defer s.Close()
	args = append(args, int64(q.limit+1))
	if e = bindStatement(s, args); e != nil {
		return out, e
	}
	out.Items = []Record[T]{}
	bytes := 0
	var last storedRecord
	for s.Step() {
		if e = ctx.Err(); e != nil {
			return Page[T]{}, e
		}
		if len(out.Items) == q.limit {
			out.HasMore = true
			break
		}
		var id RecordID
		if id.UnmarshalBinary(s.ColumnBlob(0, nil)) != nil {
			return Page[T]{}, rejection("EDB_INVALID_RECORD")
		}
		r, e := readStored(conn, c.binding, id, c.db.Metadata().GenerationID)
		if e != nil {
			return Page[T]{}, e
		}
		bytes += len(r.raw)
		if bytes > c.db.resources.ResultBytes {
			return Page[T]{}, rejection("EDB_RESULT_LIMIT")
		}
		item, e := decodeRecord(c.schema, r)
		if e != nil {
			return Page[T]{}, e
		}
		out.Items = append(out.Items, item)
		last = r
	}
	if e = s.Err(); e != nil {
		return Page[T]{}, e
	}
	if out.HasMore {
		tuple, e := cursorLast(last, keys)
		if e != nil {
			return Page[T]{}, e
		}
		cur := cursorData{1, c.db.Metadata().DatabaseID, c.binding.ID, c.db.Metadata().GenerationID, c.binding.Fingerprint, queryHash, tuple}
		raw, e := json.Marshal(cur)
		if e != nil || len(raw) > 6000 {
			return Page[T]{}, rejection("EDB_CURSOR_LIMIT")
		}
		out.NextCursor = base64.RawURLEncoding.EncodeToString(raw)
	}
	return out, nil
}
func (c *Collection[T]) Find(ctx context.Context, q Query) (Page[T], error) {
	if e := rejectReentry(ctx, c.db); e != nil {
		return Page[T]{}, e
	}
	var out Page[T]
	e := c.db.engine.Read(ctx, func(conn *sqlite3.Conn) error { var err error; out, err = c.findOn(ctx, conn, q); return err })
	if e != nil {
		return Page[T]{}, e
	}
	return out, nil
}
func (c *Collection[T]) FindFirst(ctx context.Context, q Query) (Record[T], error) {
	q.limit = 1
	page, e := c.Find(ctx, q)
	if e != nil {
		return Record[T]{}, e
	}
	if len(page.Items) == 0 {
		return Record[T]{}, rejection(ioerrors.CodeNotFound)
	}
	return page.Items[0], nil
}
func (c *Collection[T]) FindOne(ctx context.Context, q Query) (Record[T], error) {
	q.limit = 2
	q.after = ""
	page, e := c.Find(ctx, q)
	if e != nil {
		return Record[T]{}, e
	}
	if len(page.Items) == 0 {
		return Record[T]{}, rejection(ioerrors.CodeNotFound)
	}
	if len(page.Items) != 1 || page.HasMore {
		return Record[T]{}, rejection("EDB_MULTIPLE_RESULTS")
	}
	return page.Items[0], nil
}
func (c *Collection[T]) ExistsWhere(ctx context.Context, q Query) (bool, error) {
	_, e := c.FindFirst(ctx, q)
	if ioerrors.CodeOf(e) == ioerrors.CodeNotFound {
		return false, nil
	}
	return e == nil, e
}

// Count explicitly counts the complete match, not a result page. AllowScan or a
// qualified index predicate is required. Caller deadline and managed timeout bound work.
func (c *Collection[T]) Count(ctx context.Context, q Query) (int64, error) {
	if e := rejectReentry(ctx, c.db); e != nil {
		return 0, e
	}
	var count int64
	e := c.db.engine.Read(ctx, func(conn *sqlite3.Conn) error {
		cf, e := compileFilter(q.filter, c.schema.desc.Fields)
		if e != nil {
			return e
		}
		if !q.scan && (cf.scan || !indexedFilter(q.filter, c.binding)) {
			return rejection("EDB_SCAN_REQUIRED")
		}
		now, e := c.db.readTime(ctx, c.binding)
		if e != nil {
			return e
		}
		cf.args = append(cf.args, now.UnixMicro())
		s, _, e := conn.Prepare("SELECT count(*) FROM " + c.binding.Physical + " WHERE (" + cf.sql + ") AND (expires_at IS NULL OR expires_at>?)")
		if e != nil {
			return e
		}
		defer s.Close()
		if e = bindStatement(s, cf.args); e != nil {
			return e
		}
		if !s.Step() {
			return s.Err()
		}
		count = s.ColumnInt64(0)
		return s.Err()
	})
	return count, e
}

// Iterate invokes a bounded page callback outside connection admission. The page
// is detached; each invocation has the same result/byte limits as Find.
func (c *Collection[T]) Iterate(ctx context.Context, q Query, fn func(Record[T]) error) error {
	if fn == nil {
		return rejection("INVALID_ARGUMENT")
	}
	p, e := c.Find(ctx, q)
	if e != nil {
		return e
	}
	for _, r := range p.Items {
		if e = ctx.Err(); e != nil {
			return e
		}
		if e = fn(r); e != nil {
			return e
		}
	}
	return nil
}
