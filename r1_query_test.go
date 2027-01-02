package ioedb

import (
	"context"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

func TestR1QueryNUL(t *testing.T) {
	_, c, _, _ := queryFixture(t)
	ctx := context.Background()
	r, e := c.Insert(ctx, queryModel{Text: "abc\x00tail", Tags: []string{}, Children: []queryChild{}}, InsertOptions{})
	if e != nil {
		t.Fatal(e)
	}
	for _, tc := range []struct {
		name string
		f    Filter
		want bool
	}{{"suffix after NUL", EndsWith("text", "tail"), true}, {"false suffix before NUL", EndsWith("text", "abc"), false}, {"prefix including NUL", StartsWith("text", "abc\x00t"), true}} {
		t.Run(tc.name, func(t *testing.T) {
			page, e := c.Find(ctx, Select(tc.f).AllowScan())
			if e != nil {
				t.Fatal(e)
			}
			found := false
			for _, item := range page.Items {
				if item.ID == r.ID {
					found = true
				}
			}
			if found != tc.want {
				t.Fatalf("literal query mismatch count=%d want=%t", len(page.Items), tc.want)
			}
		})
	}
}

type r1TextModel struct {
	Text Presence[string] `json:"text"`
}

// Reference results depend only on Go string predicates and explicit presence,
// never on compiled SQL or SQLite's extraction/comparison implementation.
func TestR1QueryLiteralOracle(t *testing.T) {
	ctx := context.Background()
	schema, e := NewSchema[r1TextModel](1).Field("text", FieldOptions{Nullable: true}).Build()
	if e != nil {
		t.Fatal(e)
	}
	m, _ := schema.Manifest("app", "items")
	d, e := Create(ctx, filepath.Join(t.TempDir(), "db"), Options{Name: "r1strings", Manifest: m})
	if e != nil {
		t.Fatal(e)
	}
	defer d.Close(ctx)
	c, e := BindCollection(d, "app", "items", schema)
	if e != nil {
		t.Fatal(e)
	}
	values := []r1TextModel{{}, {Text: Presence[string]{Present: true, Null: true}}}
	for _, s := range []string{"", "abc", "ABC", "abc\x00tail", "\x00abc", "ab\x00", "\x00", "a\x00b\x00c", "ёж\x00尾", "é尾", "%_\\literal", "x');DROP TABLE nope;--"} {
		values = append(values, r1TextModel{Presence[string]{Present: true, Value: s}})
	}
	ids := make([]RecordID, len(values))
	for i, v := range values {
		r, e := c.Insert(ctx, v, InsertOptions{})
		if e != nil {
			t.Fatal(e)
		}
		ids[i] = r.ID
		got, e := c.Get(ctx, r.ID)
		if e != nil || got.Value != v {
			t.Fatalf("NUL/domain roundtrip: %v", e)
		}
	}
	ops := []struct {
		name  string
		make  func(string, string) Filter
		match func(string, string) bool
	}{{"prefix", StartsWith, strings.HasPrefix}, {"suffix", EndsWith, strings.HasSuffix}, {"contains", Contains, strings.Contains}}
	literals := []string{"", "a", "A", "abc", "tail", "abc\x00t", "\x00", "\x00a", "\x00tail", "\x00c", "ёж", "尾", "%_\\", "');DROP"}
	for _, op := range ops {
		for n, literal := range literals {
			t.Run(fmt.Sprintf("%s/%d", op.name, n), func(t *testing.T) {
				f := op.make("text", literal)
				for _, variant := range []string{"direct", "composed", "not"} {
					actualFilter := f
					if variant == "composed" {
						actualFilter = And(IsNotNull("text"), Or(f, Eq("text", "impossible")))
					} else if variant == "not" {
						actualFilter = Not(f)
					}
					page, e := c.Find(ctx, Select(actualFilter).AllowScan())
					if e != nil {
						t.Fatal(e)
					}
					var got, want []string
					for _, r := range page.Items {
						got = append(got, r.ID.String())
					}
					for i, v := range values {
						matches := v.Text.Present && !v.Text.Null && op.match(v.Text.Value, literal)
						if variant == "not" {
							matches = !matches
						}
						if matches {
							want = append(want, ids[i].String())
						}
					}
					sort.Strings(got)
					sort.Strings(want)
					if strings.Join(got, ",") != strings.Join(want, ",") {
						t.Fatalf("%s oracle mismatch: got %d want %d", variant, len(got), len(want))
					}
					count, e := c.Count(ctx, Select(actualFilter).AllowScan())
					if e != nil || count != int64(len(want)) {
						t.Fatalf("%s count %d want %d: %v", variant, count, len(want), e)
					}
				}
			})
		}
	}
	for _, f := range []Filter{Contains("unknown", "x"), Eq("text", int64(1))} {
		if _, e := c.Find(ctx, Select(f).AllowScan()); e == nil {
			t.Fatal("invalid path/type accepted")
		}
	}
}
