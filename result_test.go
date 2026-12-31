package ioedb

import (
	"context"
	"errors"
	"sort"
	"testing"

	ioerrors "gitlab.p0w.ru/adm/go-libs/go-ioerrors"
)

func TestQueryPagesAndResults(t *testing.T) {
	_, c, values, ids := queryFixture(t)
	ctx := context.Background()
	q := Select(All()).OrderBy(Sort{Path: "text", Descending: true}).Limit(2).AllowScan()
	want := append([]RecordID(nil), ids...)
	sort.Slice(want, func(i, j int) bool {
		var ai, aj int
		for k, id := range ids {
			if id == want[i] {
				ai = k
			}
			if id == want[j] {
				aj = k
			}
		}
		if values[ai].Text != values[aj].Text {
			return values[ai].Text > values[aj].Text
		}
		return want[i].String() < want[j].String()
	})
	var got []RecordID
	for range 4 {
		p, e := c.Find(ctx, q)
		if e != nil {
			t.Fatal(e)
		}
		for _, r := range p.Items {
			got = append(got, r.ID)
		}
		if !p.HasMore {
			break
		}
		if p.NextCursor == "" {
			t.Fatal("missing cursor")
		}
		q = q.After(p.NextCursor)
	}
	if len(got) != len(want) {
		t.Fatal("page length")
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatal("keyset oracle")
		}
	}
	p, e := c.Find(ctx, Select(All()).Limit(2))
	if e != nil || len(p.Items) != 2 || !p.HasMore {
		t.Fatal("default ID page", e)
	}
	if _, e = c.Find(ctx, Select(All()).Limit(2).After(p.NextCursor+"!")); e == nil {
		t.Fatal("malformed cursor")
	}
	if _, e = c.Find(ctx, Select(Eq("enabled", false)).AllowScan().After(p.NextCursor)); e == nil {
		t.Fatal("query mismatch cursor")
	}
	if _, e = c.Find(ctx, Select(All()).OrderBy(Sort{Path: "x"}).AllowScan()); e == nil {
		t.Fatal("optional sort")
	}
	if _, e = c.Find(ctx, Select(Eq("enabled", false))); e == nil {
		t.Fatal("implicit scan")
	}
	if _, e = c.FindOne(ctx, Select(All()).AllowScan().Limit(1)); ioerrors.CodeOf(e) != "EDB_MULTIPLE_RESULTS" {
		t.Fatal("FindOne used user limit", e)
	}
	if _, e = c.FindOne(ctx, Select(Eq("text", "absent")).AllowScan()); ioerrors.CodeOf(e) != ioerrors.CodeNotFound {
		t.Fatal("missing")
	}
	r, e := c.FindOne(ctx, Select(Eq("text", values[0].Text)).AllowScan())
	if e != nil || r.ID != ids[0] {
		t.Fatal("FindOne exactly one", e)
	}
	count, e := c.Count(ctx, Select(All()).AllowScan())
	if e != nil || count != int64(len(values)) {
		t.Fatal("Count", e)
	}
	seen := 0
	if e = c.Iterate(ctx, Select(All()).Limit(3), func(Record[queryModel]) error { seen++; return nil }); e != nil || seen != 3 {
		t.Fatal("Iterate bounded")
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, e = c.Find(cancelled, Select(All())); !errors.Is(e, context.Canceled) {
		t.Fatal("cancel", e)
	}
}
