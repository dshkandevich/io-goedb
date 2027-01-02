package ioedb

import (
	"context"
	"fmt"
	ioerrors "gitlab.p0w.ru/adm/go-libs/go-ioerrors"
	"path/filepath"
	"testing"
	"time"
)

func TestR1Reentry(t *testing.T) {
	for _, readers := range []int{1, 2} {
		for _, write := range []bool{false, true} {
			t.Run(fmt.Sprintf("readers%d/write%t", readers, write), func(t *testing.T) {
				ctx := context.Background()
				schema := basicSchema(t)
				m, _ := schema.Manifest("app", "items")
				d, e := Create(ctx, filepath.Join(t.TempDir(), "db"), Options{Name: "r1", Manifest: m, Readers: readers})
				if e != nil {
					t.Fatal(e)
				}
				t.Cleanup(func() {
					if e := d.Close(ctx); e != nil {
						t.Error(e)
					}
				})
				c, e := BindCollection(d, "app", "items", schema)
				if e != nil {
					t.Fatal(e)
				}
				old, e := c.Insert(ctx, basicModel{Name: "old", Value: 1}, InsertOptions{})
				if e != nil {
					t.Fatal(e)
				}
				check := func(scoped context.Context, tx Transaction) error {
					bound, e := Bind(tx, c)
					if e != nil {
						return e
					}
					ids := []RecordID{old.ID}
					if write {
						replacement, e := bound.Replace(scoped, old.ID, old.Revision, basicModel{Name: "old", Value: 2}, MutationContext{})
						if e != nil {
							return e
						}
						inserted, e := bound.Insert(scoped, basicModel{Name: "new"}, InsertOptions{})
						if e != nil {
							return e
						}
						ids = append(ids, inserted.ID)
						got, e := bound.Get(scoped, replacement.ID)
						if e != nil || got.Value.Value != 2 {
							t.Fatalf("bound read-your-writes: %v", e)
						}
					} else {
						if _, e := bound.Get(scoped, old.ID); e != nil {
							return e
						}
					}
					bounded, cancel := context.WithTimeout(scoped, 100*time.Millisecond)
					defer cancel()
					got, e := c.GetMany(bounded, ids)
					if ioerrors.CodeOf(e) != "EDB_TX_REENTRY" {
						t.Errorf("GetMany expected reentry, got found=%v error=%v", got, e)
					}
					if write {
						bounded, cancel := context.WithTimeout(scoped, 100*time.Millisecond)
						defer cancel()
						if e := d.RecheckStorage(bounded); ioerrors.CodeOf(e) != "EDB_TX_REENTRY" {
							t.Errorf("RecheckStorage expected reentry, got %v", e)
						}
					}
					return nil
				}
				if write {
					out, e := d.WriteTx(ctx, MutationContext{}, func(sc context.Context, tx *WriteTx) error { return check(sc, tx) })
					if e != nil || out != Committed {
						t.Fatalf("outcome %v %v", out, e)
					}
				} else {
					if e := d.ReadTx(ctx, func(sc context.Context, tx *ReadTx) error { return check(sc, tx) }); e != nil {
						t.Fatal(e)
					}
				}
				got, e := c.GetMany(ctx, []RecordID{old.ID, old.ID})
				if e != nil || len(got) != 2 || !got[0].Found || got[0].Record.ID != got[1].Record.ID {
					t.Fatalf("ordinary GetMany: %v", e)
				}
				if e := d.RecheckStorage(ctx); e != nil {
					t.Fatal(e)
				}
			})
		}
	}
}

// Existing public entrances must reject the detectable scope before preparation
// or admission, including Close's drain of the callback that is invoking it.
func TestR1OtherScopedEntrypoints(t *testing.T) {
	ctx := context.Background()
	d, c, _, _ := basicDatabase(t)
	out, e := d.WriteTx(ctx, MutationContext{}, func(sc context.Context, tx *WriteTx) error {
		checks := []struct {
			name string
			call func() error
		}{
			{"Batch", func() error { _, _, e := d.Batch(sc, MutationContext{}); return e }},
			{"InsertMany", func() error { _, e := c.InsertMany(sc, nil, MutationContext{}); return e }},
			{"ReplaceMany", func() error { _, e := c.ReplaceMany(sc, nil, MutationContext{}); return e }},
			{"DeleteMany", func() error { return c.DeleteMany(sc, nil, MutationContext{}) }},
			{"GetOrCreate", func() error { _, _, e := c.GetOrCreate(sc, RecordID{}, basicModel{}, MutationContext{}); return e }},
			{"Insert", func() error { _, e := c.Insert(sc, basicModel{}, InsertOptions{}); return e }},
			{"Replace", func() error { _, e := c.Replace(sc, RecordID{}, Revision{}, basicModel{}, MutationContext{}); return e }},
			{"CleanupExpired", func() error { _, e := d.CleanupExpired(sc, 1); return e }},
			{"Close", func() error { return d.Close(sc) }},
		}
		for _, check := range checks {
			if e := check.call(); ioerrors.CodeOf(e) != "EDB_TX_REENTRY" {
				t.Errorf("%s: %v", check.name, e)
			}
		}
		bound, e := Bind(tx, c)
		if e != nil {
			return e
		}
		_, e = bound.Insert(sc, basicModel{Name: "retained"}, InsertOptions{})
		return e
	})
	if e != nil || out != Committed {
		t.Fatalf("handled reentry changed outcome: %v %v", out, e)
	}
	page, e := c.Find(ctx, Select(All()).AllowScan())
	if e != nil || len(page.Items) != 1 || page.Items[0].Value.Name != "retained" {
		t.Fatalf("unexpected committed state %v", e)
	}
}
