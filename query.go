package ioedb

import (
	"encoding/json"
	"reflect"
	"strconv"
	"strings"
)

// Filter is an immutable bounded typed AST, never a SQL/JSON-path expression.
// Zero is invalid; use All explicitly. Values are snapshotted at construction.
type Filter struct{ n *filterNode }
type filterNode struct {
	op, path string
	values   []queryValue
	children []Filter
}
type queryValue struct {
	raw     json.RawMessage
	typ     reflect.Type
	invalid bool
}

func queryLiteral(v any) queryValue {
	if v == nil {
		return queryValue{invalid: true}
	}
	b, e := json.Marshal(v)
	return queryValue{append([]byte(nil), b...), reflect.TypeOf(v), e != nil || len(b) > MaxDocumentBytes}
}
func atom(op, path string, values ...any) Filter {
	n := &filterNode{op: op, path: path}
	for _, v := range values {
		n.values = append(n.values, queryLiteral(v))
	}
	return Filter{n}
}
func All() Filter                            { return atom("All", "") }
func Eq(p string, v any) Filter              { return atom("Eq", p, v) }
func Ne(p string, v any) Filter              { return atom("Ne", p, v) }
func Lt(p string, v any) Filter              { return atom("Lt", p, v) }
func Lte(p string, v any) Filter             { return atom("Lte", p, v) }
func Gt(p string, v any) Filter              { return atom("Gt", p, v) }
func Gte(p string, v any) Filter             { return atom("Gte", p, v) }
func Between(p string, a, b any) Filter      { return atom("Between", p, a, b) }
func In(p string, v ...any) Filter           { return atom("In", p, v...) }
func NotIn(p string, v ...any) Filter        { return atom("NotIn", p, v...) }
func ExistsField(p string) Filter            { return atom("Exists", p) }
func IsMissing(p string) Filter              { return atom("IsMissing", p) }
func IsNull(p string) Filter                 { return atom("IsNull", p) }
func IsNotNull(p string) Filter              { return atom("IsNotNull", p) }
func StartsWith(p string, v string) Filter   { return atom("StartsWith", p, v) }
func Contains(p string, v string) Filter     { return atom("Contains", p, v) }
func EndsWith(p string, v string) Filter     { return atom("EndsWith", p, v) }
func ContainsElement(p string, v any) Filter { return atom("ContainsElement", p, v) }
func Any(p string, child Filter) Filter {
	return Filter{&filterNode{op: "Any", path: p, children: []Filter{child}}}
}
func And(children ...Filter) Filter {
	return Filter{&filterNode{op: "And", children: append([]Filter(nil), children...)}}
}
func Or(children ...Filter) Filter {
	return Filter{&filterNode{op: "Or", children: append([]Filter(nil), children...)}}
}
func Not(child Filter) Filter { return Filter{&filterNode{op: "Not", children: []Filter{child}}} }

type compiledFilter struct {
	sql   string
	args  []any
	paths []string
	scan  bool
	shape any
}

func compileFilter(f Filter, fields []fieldDescriptor) (compiledFilter, error) {
	count := 0
	return compileNode(f, fields, "payload", 0, &count, false)
}
func compileNode(filter Filter, fields []fieldDescriptor, source string, depth int, count *int, inArray bool) (compiledFilter, error) {
	var out compiledFilter
	n := filter.n
	if n == nil || depth > 12 || *count >= 128 {
		return out, rejection("EDB_QUERY_INVALID")
	}
	*count++
	if len(n.values) > 64 {
		return out, rejection("EDB_QUERY_LIMIT")
	}
	switch n.op {
	case "All":
		out.sql = "1"
		out.shape = "All"
		return out, nil
	case "And", "Or", "Not":
		if n.op == "Not" && len(n.children) != 1 {
			return out, rejection("EDB_QUERY_INVALID")
		}
		join := " AND "
		identity := "1"
		if n.op == "Or" {
			join = " OR "
			identity = "0"
		}
		var clauses []string
		var shapes []any
		for _, child := range n.children {
			c, e := compileNode(child, fields, source, depth+1, count, inArray)
			if e != nil {
				return out, e
			}
			clauses = append(clauses, "("+c.sql+")")
			out.args = append(out.args, c.args...)
			out.paths = append(out.paths, c.paths...)
			out.scan = out.scan || c.scan
			shapes = append(shapes, c.shape)
		}
		if n.op == "Not" {
			out.sql = "NOT (" + clauses[0] + ")"
			out.scan = true
		} else if len(clauses) == 0 {
			out.sql = identity
		} else {
			out.sql = strings.Join(clauses, join)
		}
		out.shape = []any{n.op, shapes}
		return out, nil
	}
	expr, typ, fd, e := scalarExpression(fields, n.path, source)
	if e != nil {
		return out, e
	}
	out.paths = []string{n.path}
	switch n.op {
	case "Exists":
		out.sql = typ + " IS NOT NULL"
	case "IsMissing":
		out.sql = typ + " IS NULL"
	case "IsNull":
		out.sql = "COALESCE(" + typ + "='null',0)"
	case "IsNotNull":
		out.sql = "(" + typ + " IS NOT NULL AND " + typ + "!='null')"
	}
	if out.sql != "" {
		out.shape = []any{n.op, n.path}
		return out, nil
	}
	if n.op == "Any" || n.op == "ContainsElement" {
		if inArray || fd.Kind != "array" || len(fd.Children) != 1 {
			return out, rejection("EDB_QUERY_ARRAY")
		}
		alias := "a" + strconv.Itoa(depth)
		var child compiledFilter
		if n.op == "Any" {
			if fd.Children[0].Kind != "object" || len(n.children) != 1 {
				return out, rejection("EDB_QUERY_ARRAY")
			}
			child, e = compileNode(n.children[0], fd.Children[0].Children, alias+".value", depth+1, count, true)
		} else {
			if len(n.values) != 1 {
				return out, rejection("EDB_QUERY_INVALID")
			}
			v, err := operand(n.values[0], fd.Children[0])
			if err != nil {
				return out, err
			}
			if !capabilities(fd.Children[0]).Equality {
				return out, rejection("EDB_QUERY_OPERATOR")
			}
			child.sql = alias + ".value=?"
			child.args = []any{bindValue(v)}
			child.shape = []any{"ContainsElement", n.path, v}
		}
		if e != nil {
			return out, e
		}
		out.sql = "COALESCE(" + typ + "='array' AND EXISTS (SELECT 1 FROM json_each(" + source + "," + sqlQuote(jsonPath(n.path)) + ") AS " + alias + " WHERE " + child.sql + "),0)"
		out.args = child.args
		out.shape = []any{n.op, n.path, child.shape}
		out.scan = true
		return out, nil
	}
	if !capabilities(fd).Equality {
		return out, rejection("EDB_QUERY_OPERATOR")
	}
	var values []any
	for _, v := range n.values {
		x, err := operand(v, fd)
		if err != nil {
			return out, err
		}
		values = append(values, x)
		out.args = append(out.args, bindValue(x))
	}
	guard := typ + " IS NOT NULL AND " + typ + "!='null' AND "
	operator := ""
	switch n.op {
	case "Eq":
		operator = "="
	case "Ne":
		operator = "!="
	case "Lt":
		operator = "<"
	case "Lte":
		operator = "<="
	case "Gt":
		operator = ">"
	case "Gte":
		operator = ">="
	}
	if operator != "" {
		if len(values) != 1 {
			return out, rejection("EDB_QUERY_INVALID")
		}
		if operator != "=" && operator != "!=" && !capabilities(fd).Order {
			return out, rejection("EDB_QUERY_OPERATOR")
		}
		out.sql = "(" + guard + expr + operator + "?)"
	} else {
		switch n.op {
		case "Between":
			if len(values) != 2 || !capabilities(fd).Order {
				return out, rejection("EDB_QUERY_OPERATOR")
			}
			out.sql = "(" + guard + expr + " BETWEEN ? AND ?)"
		case "In", "NotIn":
			if len(values) == 0 {
				out.sql = "0"
				if n.op == "NotIn" {
					out.sql = "(" + typ + " IS NOT NULL AND " + typ + "!='null')"
				}
			} else {
				op := " IN "
				if n.op == "NotIn" {
					op = " NOT IN "
				}
				out.sql = "(" + guard + expr + op + "(" + strings.TrimSuffix(strings.Repeat("?,", len(values)), ",") + "))"
			}
		case "StartsWith", "Contains", "EndsWith":
			if fd.Kind != "string" || len(values) != 1 {
				return out, rejection("EDB_QUERY_OPERATOR")
			}
			literal := values[0].(string)
			out.args = nil
			// Compare UTF-8 bytes literally. SQLite TEXT length/substr stop at NUL;
			// BLOB operations preserve the full extracted value and bound operand.
			bytes := "CAST(" + expr + " AS BLOB)"
			switch n.op {
			case "StartsWith":
				out.sql = "substr(" + bytes + ",1,length(CAST(? AS BLOB)))=CAST(? AS BLOB)"
				out.args = []any{literal, literal}
			case "Contains":
				out.sql = "instr(" + bytes + ",CAST(? AS BLOB))>0"
				out.args = []any{literal}
			case "EndsWith":
				if literal == "" {
					out.sql = "1"
				} else {
					out.sql = "substr(" + bytes + ",-length(CAST(? AS BLOB)))=CAST(? AS BLOB)"
					out.args = []any{literal, literal}
				}
			}
			out.sql = "(" + guard + out.sql + ")"
			out.scan = true
		default:
			return out, rejection("EDB_QUERY_OPERATOR")
		}
	}
	out.shape = []any{n.op, n.path, values}
	return out, nil
}
func operand(v queryValue, f fieldDescriptor) (any, error) {
	if v.invalid || v.typ == nil {
		return nil, rejection("EDB_QUERY_TYPE")
	}
	value := reflect.New(v.typ)
	if json.Unmarshal(v.raw, value.Interface()) != nil {
		return nil, rejection("EDB_QUERY_TYPE")
	}
	value = value.Elem()
	// Enforce logical families before reflect access; no string/number coercion.
	k := value.Kind()
	switch f.Kind {
	case "string":
		if k != reflect.String {
			return nil, rejection("EDB_QUERY_TYPE")
		}
	case "bool":
		if k != reflect.Bool {
			return nil, rejection("EDB_QUERY_TYPE")
		}
	case "int", "duration":
		if k < reflect.Int || k > reflect.Int64 {
			return nil, rejection("EDB_QUERY_TYPE")
		}
	case "uint":
		if k < reflect.Uint || k > reflect.Uint64 {
			return nil, rejection("EDB_QUERY_TYPE")
		}
	case "float":
		if k != reflect.Float32 && k != reflect.Float64 {
			return nil, rejection("EDB_QUERY_TYPE")
		}
	case "time":
		if v.typ != timeType {
			return nil, rejection("EDB_QUERY_TYPE")
		}
	case "uuid":
		if !v.typ.Implements(reflect.TypeFor[interface{ MarshalText() ([]byte, error) }]()) {
			return nil, rejection("EDB_QUERY_TYPE")
		}
	case "bytes":
		if k != reflect.Slice || value.Type().Elem() != reflect.TypeFor[byte]() {
			return nil, rejection("EDB_QUERY_TYPE")
		}
	case "custom":
		if f.runtime == nil || v.typ != f.runtime.model {
			return nil, rejection("EDB_QUERY_TYPE")
		}
	default:
		return nil, rejection("EDB_QUERY_TYPE")
	}
	x, e := encodeValue(value, f)
	if e != nil || x == nil {
		return nil, rejection("EDB_QUERY_TYPE")
	}
	if e = validateValue(x, f, false); e != nil {
		return nil, e
	}
	return normalizeValue(x, f), nil
}
func bindValue(v any) any {
	switch x := v.(type) {
	case json.Number:
		if n, e := x.Int64(); e == nil {
			return n
		}
		n, _ := x.Float64()
		return n
	case bool:
		if x {
			return int64(1)
		}
		return int64(0)
	default:
		return x
	}
}
