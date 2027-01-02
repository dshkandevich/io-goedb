package ioedb

import (
	"context"
	"encoding/json"
	"errors"
	ioerrors "gitlab.p0w.ru/adm/go-libs/go-ioerrors"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

type r1Token string
type r1BulkModel struct {
	Token r1Token `json:"token"`
}

func r1BulkFixture(t *testing.T, encode func(r1Token) (json.RawMessage, error), resources ResourceOptions) (*Database, *Collection[r1BulkModel]) {
	t.Helper()
	caps := CodecCapabilities{Equality: true}
	registration, e := RegisterCodec(Codec[r1Token]{Name: "r1token", Version: 1, Wire: "string", Capabilities: caps, Validate: func(r1Token) error { return nil }, Encode: encode, Decode: func(b json.RawMessage) (r1Token, error) {
		var s string
		e := json.Unmarshal(b, &s)
		return r1Token(s), e
	}})
	if e != nil {
		t.Fatal(e)
	}
	registry, e := NewRegistry([]Registration{registration}, nil)
	if e != nil {
		t.Fatal(e)
	}
	schema, e := NewSchema[r1BulkModel](1).Field("token", FieldOptions{Required: true, Codec: "r1token", CodecVersion: 1, Wire: "string", Capabilities: caps}).Build()
	if e != nil {
		t.Fatal(e)
	}
	m, _ := schema.Manifest("app", "items")
	d, e := Create(context.Background(), filepath.Join(t.TempDir(), "db"), Options{Name: "r1bulk", Manifest: m, Registry: registry, Resources: resources})
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		if e := d.Close(context.Background()); e != nil {
			t.Error(e)
		}
	})
	c, e := BindCollection(d, "app", "items", schema)
	if e != nil {
		t.Fatal(e)
	}
	return d, c
}
func TestR1BulkPreflight(t *testing.T) {
	var calls atomic.Int64
	_, c := r1BulkFixture(t, func(v r1Token) (json.RawMessage, error) { calls.Add(1); return json.Marshal(string(v)) }, ResourceOptions{BatchRecords: 2})
	calls.Store(0)
	_, e := c.InsertMany(context.Background(), []InsertItem[r1BulkModel]{{Value: r1BulkModel{"a"}}, {Value: r1BulkModel{"b"}}, {Value: r1BulkModel{"c"}}}, MutationContext{})
	if e == nil || calls.Load() != 0 {
		t.Fatalf("oversized bulk: error=%v codec calls=%d, expected zero", e, calls.Load())
	}
}

func TestR1BulkCountCancellationAndReentry(t *testing.T) {
	var calls atomic.Int64
	d, c := r1BulkFixture(t, func(v r1Token) (json.RawMessage, error) { calls.Add(1); return json.Marshal(string(v)) }, ResourceOptions{BatchRecords: 2})
	insert := make([]InsertItem[r1BulkModel], 3)
	replace := make([]ReplaceItem[r1BulkModel], 3)
	del := make([]DeleteItem, 3)
	for i := range insert {
		insert[i].Value = r1BulkModel{"a"}
		replace[i].Value = r1BulkModel{"a"}
	}
	run := func(ctx context.Context, count int, want string) {
		t.Helper()
		checks := []func() error{func() error { _, e := c.InsertMany(ctx, insert[:count], MutationContext{}); return e }, func() error { _, e := c.ReplaceMany(ctx, replace[:count], MutationContext{}); return e }, func() error { return c.DeleteMany(ctx, del[:count], MutationContext{}) }}
		for _, check := range checks {
			calls.Store(0)
			e := check()
			if want == "canceled" {
				if !errors.Is(e, context.Canceled) {
					t.Errorf("expected cancellation: %v", e)
				}
			} else if ioerrors.CodeOf(e) != ioerrors.Code(want) {
				t.Errorf("expected %s: %v", want, e)
			}
			if calls.Load() != 0 {
				t.Errorf("early rejection encoded %d times", calls.Load())
			}
		}
	}
	run(context.Background(), 3, "EDB_BATCH_LIMIT")
	run(context.Background(), 0, "EDB_BATCH_LIMIT")
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	run(canceled, 2, "canceled")
	out, e := d.WriteTx(context.Background(), MutationContext{}, func(sc context.Context, _ *WriteTx) error { run(sc, 2, "EDB_TX_REENTRY"); return nil })
	if e != nil || out != Committed {
		t.Fatalf("reentry outcome %v %v", out, e)
	}
	if n, e := c.Count(context.Background(), Select(All()).AllowScan()); e != nil || n != 0 {
		t.Fatalf("rejection wrote %d %v", n, e)
	}
}

func TestR1BulkIncrementalPreparation(t *testing.T) {
	for _, kind := range []string{"insert", "replace"} {
		for _, stop := range []string{"bytes", "cancel", "codec"} {
			t.Run(kind+"/"+stop, func(t *testing.T) {
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				calls := map[r1Token]int{}
				encode := func(v r1Token) (json.RawMessage, error) {
					calls[v]++
					if stop == "cancel" {
						cancel()
					}
					if stop == "codec" {
						return nil, errors.New("private-codec-failure")
					}
					return json.Marshal(string(v))
				}
				d, c := r1BulkFixture(t, encode, ResourceOptions{RecordBytes: 256, BatchBytes: 256, BatchRecords: 3})
				values := []r1Token{r1Token(strings.Repeat("a", 150)), r1Token(strings.Repeat("b", 150)), r1Token(strings.Repeat("c", 150))}
				var e error
				if kind == "insert" {
					_, e = c.InsertMany(ctx, []InsertItem[r1BulkModel]{{Value: r1BulkModel{values[0]}}, {Value: r1BulkModel{values[1]}}, {Value: r1BulkModel{values[2]}}}, MutationContext{})
				} else {
					_, e = c.ReplaceMany(ctx, []ReplaceItem[r1BulkModel]{{Value: r1BulkModel{values[0]}}, {Value: r1BulkModel{values[1]}}, {Value: r1BulkModel{values[2]}}}, MutationContext{})
				}
				if e == nil {
					t.Fatal("expected rejection")
				}
				if stop == "bytes" {
					if ioerrors.CodeOf(e) != "EDB_BATCH_LIMIT" || calls[values[0]] == 0 || calls[values[1]] == 0 || calls[values[2]] != 0 {
						t.Fatalf("byte stop: %v calls=%v", e, calls)
					}
				} else {
					if calls[values[0]] == 0 || calls[values[1]] != 0 || calls[values[2]] != 0 {
						t.Fatalf("early stop: %v calls=%v", e, calls)
					}
					if stop == "cancel" && !errors.Is(e, context.Canceled) {
						t.Fatalf("cancellation cause %v", e)
					}
					if stop == "codec" {
						var batch *BatchError
						if !errors.As(e, &batch) || batch.Index != 0 || strings.Contains(e.Error(), "private") {
							t.Fatalf("unsafe/missing operation index %v", e)
						}
					}
				}
				if n, e := c.Count(context.Background(), Select(All()).AllowScan()); e != nil || n != 0 {
					t.Fatalf("partial write %d %v", n, e)
				}
				// Writer remains usable after rejection, including preparation-time cancellation.
				if e := d.RecheckStorage(context.Background()); e != nil {
					t.Fatal(e)
				}
			})
		}
	}
}

func TestR1BulkBoundariesAndAtomicity(t *testing.T) {
	ctx := context.Background()
	_, c := r1BulkFixture(t, func(v r1Token) (json.RawMessage, error) { return json.Marshal(string(v)) }, ResourceOptions{RecordBytes: 256, BatchBytes: 256, BatchRecords: 2})
	empty, e := c.schema.Encode(r1BulkModel{""}, true)
	if e != nil {
		t.Fatal(e)
	}
	a := r1BulkModel{r1Token(strings.Repeat("a", 128-len(empty)))}
	b := r1BulkModel{r1Token(strings.Repeat("b", 128-len(empty)))}
	raw, e := c.schema.Encode(a, true)
	if e != nil || len(raw) != 128 {
		t.Fatalf("fixture byte size %d %v", len(raw), e)
	}
	rows, e := c.InsertMany(ctx, []InsertItem[r1BulkModel]{{Value: a}, {Value: b}}, MutationContext{})
	if e != nil || len(rows) != 2 || rows[0].Value != a || rows[1].Value != b {
		t.Fatalf("boundary/order: %v", e)
	}
	replaced, e := c.ReplaceMany(ctx, []ReplaceItem[r1BulkModel]{{ID: rows[1].ID, Revision: rows[1].Revision, Value: a}, {ID: rows[0].ID, Revision: rows[0].Revision, Value: b}}, MutationContext{})
	if e != nil || len(replaced) != 2 || replaced[0].ID != rows[1].ID || replaced[1].ID != rows[0].ID {
		t.Fatalf("replace order %v", e)
	}
	_, e = c.ReplaceMany(ctx, []ReplaceItem[r1BulkModel]{{ID: replaced[0].ID, Revision: replaced[0].Revision, Value: b}, {ID: replaced[1].ID, Value: a}}, MutationContext{})
	var batch *BatchError
	if !errors.As(e, &batch) || batch.Index != 1 {
		t.Fatalf("rollback error index %v", e)
	}
	got, e := c.Get(ctx, replaced[0].ID)
	if e != nil || got.Revision != replaced[0].Revision || got.Value != a {
		t.Fatalf("partial replace %v", e)
	}
	e = c.DeleteMany(ctx, []DeleteItem{{replaced[0].ID, replaced[0].Revision}, {replaced[1].ID, Revision{}}}, MutationContext{})
	if !errors.As(e, &batch) || batch.Index != 1 {
		t.Fatalf("delete rollback %v", e)
	}
	if _, e := c.Get(ctx, replaced[0].ID); e != nil {
		t.Fatal("partial delete", e)
	}
	if e := c.DeleteMany(ctx, []DeleteItem{{replaced[0].ID, replaced[0].Revision}, {replaced[1].ID, replaced[1].Revision}}, MutationContext{}); e != nil {
		t.Fatal(e)
	}
	if n, e := c.Count(ctx, Select(All()).AllowScan()); e != nil || n != 0 {
		t.Fatalf("final count %d %v", n, e)
	}
}
