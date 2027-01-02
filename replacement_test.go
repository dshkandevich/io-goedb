package ioedb

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func approvedReplacement(t *testing.T, p ReplacementPlan) ReplacementApproval {
	t.Helper()
	id, _ := NewOperationID()
	a, e := ApproveReplacement(p, RestoreAcknowledgement{ReconciliationID: id, OriginalWriterStopped: true, OtherWritersExcluded: true, ApplicationReconciled: true, AcceptSnapshotLoss: true})
	if e != nil {
		t.Fatal(e)
	}
	return a
}
func TestReplacementJournalBoundariesAndReconcile(t *testing.T) {
	for _, phase := range []string{"pending-durable", "retained-database.edb-wal", "retained-database.edb-shm", "retained-database.edb", "installed-before-verification", "verified-before-ready"} {
		t.Run(phase, func(t *testing.T) {
			ctx := context.Background()
			d, c, path, options := basicDatabase(t)
			r, e := c.Insert(ctx, basicModel{Name: "captured"}, InsertOptions{})
			if e != nil {
				t.Fatal(e)
			}
			proof, trust := rehearseFixture(t, d, options)
			if _, err := PlanReplacement(ctx, proof, path, trust, ReplacementPolicy{}); err == nil {
				t.Fatal("active original accepted")
			}
			if _, e = c.Replace(ctx, r.ID, r.Revision, basicModel{Name: "captured", Value: 1}, MutationContext{}); e != nil {
				t.Fatal(e)
			}
			if e = d.Close(ctx); e != nil {
				t.Fatal(e)
			}
			before, e := os.ReadFile(filepath.Join(path, "database.edb"))
			if e != nil {
				t.Fatal(e)
			}
			lock, _ := os.Stat(filepath.Join(path, "owner.lock"))
			plan, e := PlanReplacement(ctx, proof, path, trust, ReplacementPolicy{})
			if e != nil {
				t.Fatal(e)
			}
			approval := approvedReplacement(t, plan)
			if _, r, err := ReplaceOffline(ctx, plan, ReplacementApproval{}, trust); err == nil || r.Activated {
				t.Fatal("unapproved replacement")
			}
			sentinel := errors.New("synthetic boundary interruption")
			active, result, e := replaceOffline(ctx, plan, approval, trust, false, func(p string) error {
				if p == phase {
					return sentinel
				}
				return nil
			})
			if !errors.Is(e, sentinel) || active != nil || result.Activated {
				t.Fatal("fault not observed", result.State, e)
			}
			if _, e = Open(ctx, path, options); e == nil {
				t.Fatal("pending recovery admitted normal writer")
			}
			inspect, e := InspectRecovery(ctx, path)
			if e != nil || inspect.State != "replace.pending" {
				t.Fatal("inspection", inspect.State, e)
			}
			// Discard in-memory authority; reconstruct from bounded durable journal.
			ack := approval.approval.ack
			plan, e = LoadReplacementPlan(ctx, path, proof, trust)
			if e != nil {
				t.Fatal("reload durable plan", e)
			}
			approval, e = ApproveReplacement(plan, ack)
			if e != nil {
				t.Fatal(e)
			}
			recovered, result, e := ReconcileReplacement(ctx, plan, approval, trust)
			if e != nil || !result.Activated {
				t.Fatal("reconcile", result.State, e)
			}
			rc, e := BindCollection(recovered, "one", "items", basicSchema(t))
			if e != nil {
				t.Fatal(e)
			}
			got, e := rc.Get(ctx, r.ID)
			if e != nil || got.Value.Name != "captured" || recovered.Metadata().GenerationID == proof.Source().GenerationID {
				t.Fatal("wrong recovered snapshot", e)
			}
			if e = recovered.Close(ctx); e != nil {
				t.Fatal(e)
			}
			after, e := os.ReadFile(filepath.Join(plan.RetainedPath(), "database.edb"))
			if e != nil || string(before) != string(after) {
				t.Fatal("old evidence changed", e)
			}
			if _, e = Open(ctx, plan.RetainedPath(), options); e == nil {
				t.Fatal("retained evidence writable")
			}
			reopened, e := Open(ctx, path, options)
			if e != nil {
				t.Fatal("normal reopen", e)
			}
			reopened.Close(ctx)
			afterLock, _ := os.Stat(filepath.Join(path, "owner.lock"))
			if lock.Sys().(*syscall.Stat_t).Ino != afterLock.Sys().(*syscall.Stat_t).Ino {
				t.Fatal("lock replaced")
			}
		})
	}
}
func TestReplacementCorruptRetentionAndMissingUnavailable(t *testing.T) {
	ctx := context.Background()
	d, c, path, options := basicDatabase(t)
	if _, e := c.Insert(ctx, basicModel{Name: "valid backup"}, InsertOptions{}); e != nil {
		t.Fatal(e)
	}
	proof, trust := rehearseFixture(t, d, options)
	last := d.Metadata()
	if e := d.Close(ctx); e != nil {
		t.Fatal(e)
	}
	corrupt := []byte("synthetic damaged database bytes")
	if e := os.WriteFile(filepath.Join(path, "database.edb"), corrupt, 0600); e != nil {
		t.Fatal(e)
	}
	if _, e := os.Stat(filepath.Join(path, "database.edb-wal")); e == nil {
		if e = os.WriteFile(filepath.Join(path, "database.edb-wal"), []byte("synthetic damaged WAL bytes"), 0600); e != nil {
			t.Fatal(e)
		}
	}
	inspect, e := InspectRecovery(ctx, path)
	if e != nil || inspect.State != "CorruptOrUnverifiable" {
		t.Fatal(inspect.State, e)
	}
	if _, e = PlanReplacement(ctx, proof, path, trust, ReplacementPolicy{}); e == nil {
		t.Fatal("guessed corrupt identity")
	}
	plan, e := PlanReplacement(ctx, proof, path, trust, ReplacementPolicy{LastKnown: last, RetainUnverifiedEvidence: true})
	if e != nil {
		t.Fatal(e)
	}
	active, result, e := ReplaceOffline(ctx, plan, approvedReplacement(t, plan), trust)
	if e != nil || !result.Activated {
		t.Fatal("replacement", result.State, e)
	}
	active.Close(ctx)
	bytes, e := os.ReadFile(filepath.Join(plan.RetainedPath(), "database.edb"))
	if e != nil || string(bytes) != string(corrupt) {
		t.Fatal("corrupt evidence lost", e)
	}
	missing := filepath.Join(t.TempDir(), "missing")
	if e = os.Mkdir(missing, 0700); e != nil {
		t.Fatal(e)
	}
	// A managed missing-state fixture includes a stable lock; never adopt arbitrary dirs.
	f, e := os.OpenFile(filepath.Join(missing, "owner.lock"), os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600)
	if e != nil {
		t.Fatal(e)
	}
	f.Close()
	inspect, e = InspectRecovery(ctx, missing)
	if e != nil || inspect.State != "MissingUnavailable" {
		t.Fatal(inspect.State, e)
	}
	if _, e = PlanReplacement(ctx, proof, missing, trust, ReplacementPolicy{LastKnown: last, RetainUnverifiedEvidence: true}); e == nil {
		t.Fatal("missing data silently reset")
	}
}
