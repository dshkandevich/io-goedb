package ioedb

import (
	"context"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/ncruces/go-sqlite3"
)

type queryChild struct {
	A int64 `json:"a"`
	B int64 `json:"b"`
}
type queryModel struct {
	X        Presence[int64] `json:"x"`
	Text     string          `json:"text"`
	Tags     []string        `json:"tags"`
	Children []queryChild    `json:"children"`
	Enabled  bool            `json:"enabled"`
}

func querySchema(t *testing.T) Schema[queryModel] {
	t.Helper()
	s, e := NewSchema[queryModel](1).Field("x", FieldOptions{Nullable: true}).Field("text", FieldOptions{Required: true}).Field("tags", FieldOptions{Required: true}).Field("children", FieldOptions{Required: true}).Field("children[].a", FieldOptions{Required: true}).Field("children[].b", FieldOptions{Required: true}).Field("enabled", FieldOptions{Required: true}).Build()
	if e != nil {
		t.Fatal(e)
	}
	return s
}
func queryFixture(t *testing.T) (*Database, *Collection[queryModel], []queryModel, []RecordID) {
	t.Helper()
	ctx := context.Background()
	s := querySchema(t)
	m, _ := s.Manifest("app", "items")
	d, e := Create(ctx, filepath.Join(t.TempDir(), "db"), Options{Name: "query", Manifest: m})
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { d.Close(ctx) })
	c, e := BindCollection(d, "app", "items", s)
	if e != nil {
		t.Fatal(e)
	}
	values := []queryModel{{X: Presence[int64]{Present: true, Value: 5}, Text: "%_literal", Tags: []string{"a", "b"}, Children: []queryChild{{1, 2}, {2, 1}}, Enabled: false}, {X: Presence[int64]{Present: true, Value: 7}, Text: "prefix-tail", Tags: []string{}, Children: []queryChild{{1, 1}}, Enabled: true}, {X: Presence[int64]{Present: true, Null: true}, Text: "", Tags: []string{"a"}, Children: []queryChild{}, Enabled: false}, {Text: "x');DROP TABLE nope;--", Tags: []string{}, Children: []queryChild{}, Enabled: true}, {X: Presence[int64]{Present: true, Value: 0}, Text: "plain", Tags: []string{}, Children: []queryChild{}, Enabled: false}}
	ids := make([]RecordID, len(values))
	for i, v := range values {
		r, e := c.Insert(ctx, v, InsertOptions{})
		if e != nil {
			t.Fatal(e)
		}
		if r.Value.X.Present != v.X.Present || r.Value.X.Null != v.X.Null {
			t.Fatal("catalog changed missing/null")
		}
		ids[i] = r.ID
	}
	return d, c, values, ids
}
func filterIDs(t *testing.T, d *Database, c *Collection[queryModel], f Filter) []string {
	t.Helper()
	compiled, e := compileFilter(f, c.schema.desc.Fields)
	if e != nil {
		t.Fatal(e)
	}
	var out []string
	if e = d.engine.Read(context.Background(), func(conn *sqlite3.Conn) error {
		s, _, e := conn.Prepare("SELECT hex(id) FROM " + c.binding.Physical + " WHERE " + compiled.sql)
		if e != nil {
			return e
		}
		defer s.Close()
		for i, v := range compiled.args {
			switch x := v.(type) {
			case string:
				e = s.BindText(i+1, x)
			case int64:
				e = s.BindInt64(i+1, x)
			case float64:
				e = s.BindFloat(i+1, x)
			}
			if e != nil {
				return e
			}
		}
		for s.Step() {
			out = append(out, s.ColumnText(0))
		}
		return s.Err()
	}); e != nil {
		t.Fatal(e)
	}
	sort.Strings(out)
	return out
}
func TestQueryIndependentOracle(t *testing.T) {
	d, c, values, ids := queryFixture(t)
	type testCase struct {
		f      Filter
		oracle func(queryModel) bool
	}
	present := func(v queryModel) bool { return v.X.Present && !v.X.Null }
	cases := []testCase{
		{Eq("x", int64(5)), func(v queryModel) bool { return present(v) && v.X.Value == 5 }},
		{Ne("x", int64(5)), func(v queryModel) bool { return present(v) && v.X.Value != 5 }},
		{Not(Eq("x", int64(5))), func(v queryModel) bool { return !(present(v) && v.X.Value == 5) }},
		{ExistsField("x"), func(v queryModel) bool { return v.X.Present }}, {IsNull("x"), func(v queryModel) bool { return v.X.Present && v.X.Null }}, {IsMissing("x"), func(v queryModel) bool { return !v.X.Present }},
		{Between("x", int64(0), int64(5)), func(v queryModel) bool { return present(v) && v.X.Value >= 0 && v.X.Value <= 5 }},
		{NotIn("x"), present}, {In("x"), func(queryModel) bool { return false }}, {And(), func(queryModel) bool { return true }}, {Or(), func(queryModel) bool { return false }},
		{And(Gt("x", int64(0)), Lt("x", int64(7))), func(v queryModel) bool { return present(v) && v.X.Value > 0 && v.X.Value < 7 }},
		{Or(Eq("enabled", false), Eq("x", int64(7))), func(v queryModel) bool { return !v.Enabled || present(v) && v.X.Value == 7 }},
		{StartsWith("text", ""), func(v queryModel) bool { return strings.HasPrefix(v.Text, "") }},
		{Contains("text", ""), func(v queryModel) bool { return strings.Contains(v.Text, "") }},
		{EndsWith("text", ""), func(v queryModel) bool { return strings.HasSuffix(v.Text, "") }},
		{StartsWith("text", "%_"), func(v queryModel) bool { return strings.HasPrefix(v.Text, "%_") }}, {Contains("text", "');DROP"), func(v queryModel) bool { return strings.Contains(v.Text, "');DROP") }}, {EndsWith("text", "tail"), func(v queryModel) bool { return strings.HasSuffix(v.Text, "tail") }},
		{ContainsElement("tags", "a"), func(v queryModel) bool {
			for _, x := range v.Tags {
				if x == "a" {
					return true
				}
			}
			return false
		}},
		{Any("children", And(Eq("a", int64(1)), Eq("b", int64(1)))), func(v queryModel) bool {
			for _, x := range v.Children {
				if x.A == 1 && x.B == 1 {
					return true
				}
			}
			return false
		}},
	}
	for n, tc := range cases {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			got := filterIDs(t, d, c, tc.f)
			var want []string
			for i, v := range values {
				if tc.oracle(v) {
					want = append(want, strings.ToUpper(fmt.Sprintf("%x", ids[i][:])))
				}
			}
			sort.Strings(want)
			if strings.Join(got, ",") != strings.Join(want, ",") {
				t.Fatalf("oracle got %v want %v", got, want)
			}
		})
	}
	for _, f := range []Filter{{}, Eq("x", nil), Eq("x", 1.0), Eq("enabled", 0), Eq("x');DROP", 5), Any("children", Any("nested", All())), Contains("x", "x")} {
		if _, e := compileFilter(f, c.schema.desc.Fields); e == nil {
			t.Fatal("invalid query accepted")
		}
	}
}
