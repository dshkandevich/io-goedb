package ioedb

import (
	"context"
	"errors"
	ioerrors "gitlab.p0w.ru/adm/go-libs/go-ioerrors"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func rehearseFixture(t *testing.T, d *Database, options Options) (VerifiedBackup, ArtifactTrust) {
	t.Helper()
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "bundle")
	capture, e := d.Backup(ctx, path, BackupOptions{AllowOrdinaryCleartext: true})
	if e != nil {
		t.Fatal(e)
	}
	policy := ArtifactTrust{ExpectedID: capture.ID, ExpectedManifestSHA256: capture.ManifestSHA256, AllowOrdinaryCleartext: true, Options: options}
	proof, _, e := VerifyBackup(ctx, path, policy)
	if e != nil {
		t.Fatal(e)
	}
	proof, _, e = RehearseBackup(ctx, proof, filepath.Join(t.TempDir(), "rehearsal"), policy)
	if e != nil {
		t.Fatal(e)
	}
	return proof, policy
}
func approveRecovery(t *testing.T, plan RestorePlan) RestoreApproval {
	t.Helper()
	id, e := NewOperationID()
	if e != nil {
		t.Fatal(e)
	}
	approval, e := ApproveRestore(plan, RestoreAcknowledgement{ReconciliationID: id, OriginalWriterStopped: true, OtherWritersExcluded: true, ApplicationReconciled: true, AcceptSnapshotLoss: true})
	if e != nil {
		t.Fatal(e)
	}
	return approval
}
func TestRestoreNewPathFencingGenerationAndReadback(t *testing.T) {
	ctx := context.Background()
	d, c, path, options := basicDatabase(t)
	var first Record[basicModel]
	for i := 0; i < 3; i++ {
		r, e := c.Insert(ctx, basicModel{Name: "retained", Value: int64(i)}, InsertOptions{})
		if e != nil {
			t.Fatal(e)
		}
		if i == 0 {
			first = r
		}
	}
	page, e := c.Find(ctx, Select(All()).Limit(1).AllowScan())
	if e != nil || page.NextCursor == "" {
		t.Fatal("cursor fixture", e)
	}
	proof, policy := rehearseFixture(t, d, options)
	target := filepath.Join(t.TempDir(), "restored")
	if _, e = PlanRestore(ctx, proof, path, target, policy); e == nil {
		t.Fatal("active original owner not fenced")
	}
	if e = d.Close(ctx); e != nil {
		t.Fatal(e)
	}
	original, e := os.ReadFile(filepath.Join(path, "database.edb"))
	if e != nil {
		t.Fatal(e)
	}
	lockBefore, e := os.Stat(filepath.Join(path, "owner.lock"))
	if e != nil {
		t.Fatal(e)
	}
	plan, e := PlanRestore(ctx, proof, path, target, policy)
	if e != nil {
		t.Fatal(e)
	}
	if _, _, e = RestoreToNewPath(ctx, plan, RestoreApproval{}, policy); e == nil {
		t.Fatal("unapproved activation")
	}
	if _, e = os.Stat(target); !os.IsNotExist(e) {
		t.Fatal("unapproved target published")
	}
	restored, result, e := RestoreToNewPath(ctx, plan, approveRecovery(t, plan), policy)
	if e != nil || restored == nil || !result.Activated || !result.SourceFenced || !result.Published {
		t.Fatal("restore", result.State, ioerrors.CodeOf(e), e)
	}
	if restored.Metadata().DatabaseID != proof.Source().DatabaseID || restored.Metadata().GenerationID == proof.Source().GenerationID || restored.Metadata().GenerationID != plan.Generation() {
		t.Fatal("identity/generation")
	}
	collection, e := BindCollection(restored, "one", "items", basicSchema(t))
	if e != nil {
		t.Fatal(e)
	}
	got, e := collection.Get(ctx, first.ID)
	if e != nil || got.Value != first.Value || !got.CreatedAt.Equal(first.CreatedAt) || !got.UpdatedAt.Equal(first.UpdatedAt) {
		t.Fatal("logical metadata lost", e)
	}
	if _, e = collection.Replace(ctx, first.ID, first.Revision, got.Value, MutationContext{}); e == nil {
		t.Fatal("stale CAS accepted")
	}
	if _, e = collection.Find(ctx, Select(All()).Limit(1).AllowScan().After(page.NextCursor)); e == nil {
		t.Fatal("stale cursor accepted")
	}
	if _, e = c.Get(ctx, first.ID); e == nil {
		t.Fatal("stale original handle usable")
	}
	if _, e = Open(ctx, path, options); e == nil {
		t.Fatal("simultaneous writable original")
	}
	if e = restored.Close(ctx); e != nil {
		t.Fatal(e)
	}
	if _, e = Open(ctx, path, options); e == nil {
		t.Fatal("persistent original fence lost after Close")
	}
	reopened, e := Open(ctx, target, options)
	if e != nil {
		t.Fatal("restored reopen", e)
	}
	if reopened.Metadata().GenerationID != plan.Generation() {
		t.Fatal("restore changed generation on normal Open")
	}
	if e = reopened.Close(ctx); e != nil {
		t.Fatal(e)
	}
	after, e := os.ReadFile(filepath.Join(path, "database.edb"))
	if e != nil || string(after) != string(original) {
		t.Fatal("original data changed", e)
	}
	lockAfter, _ := os.Stat(filepath.Join(path, "owner.lock"))
	if lockBefore.Sys().(*syscall.Stat_t).Ino != lockAfter.Sys().(*syscall.Stat_t).Ino {
		t.Fatal("owner lock inode replaced")
	}
}
func TestRestorePlanStaleDataAndExpiredProtected(t *testing.T) {
	ctx := context.Background()
	clock := &fakeClock{now: time.Date(2027, 1, 2, 12, 0, 0, 0, time.UTC), trusted: true}
	schema := protectedSchema(t)
	m, _ := schema.Manifest("app", "items")
	provider := provisionUsage(t, testKeys(t).snapshot, 2)
	options := Options{Name: "recovery", Manifest: m, KeyProvider: provider, Clock: clock}
	path := filepath.Join(t.TempDir(), "original")
	d, e := Create(ctx, path, options)
	if e != nil {
		t.Fatal(e)
	}
	defer d.Close(ctx)
	c, e := BindCollection(d, "app", "items", schema)
	if e != nil {
		t.Fatal(e)
	}
	id, _ := NewRecordID()
	sealed, e := Seal(ctx, c, id, "secret", "protected-recovery")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = c.Insert(ctx, protectedModel{Name: "expiry", Secret: sealed}, InsertOptions{ID: id, Expiry: ExpiryOptions{TTL: time.Second}}); e != nil {
		t.Fatal(e)
	}
	proof, policy := rehearseFixture(t, d, options)
	if e = d.Close(ctx); e != nil {
		t.Fatal(e)
	}
	clock.advance(2 * time.Second)
	target := filepath.Join(t.TempDir(), "restored")
	plan, e := PlanRestore(ctx, proof, path, target, policy)
	if e != nil {
		t.Fatal(e)
	}
	restored, _, e := RestoreToNewPath(ctx, plan, approveRecovery(t, plan), policy)
	if e != nil {
		t.Fatal(ioerrors.CodeOf(e), e)
	}
	defer restored.Close(ctx)
	c, e = BindCollection(restored, "app", "items", schema)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = c.Get(ctx, id); !isMissingError(e) {
		t.Fatal("restored expired row revived", e)
	}
	if used := provider.usage(t); used.Attempts != 1 {
		t.Fatal("restore reset/reserved nonce budget", used.Attempts)
	}
	next, _ := NewRecordID()
	if _, e = Seal(ctx, c, next, "secret", "next"); e != nil {
		t.Fatal(e)
	}
	if used := provider.usage(t); used.Attempts != 2 {
		t.Fatal("external budget continuity", used.Attempts)
	}
}
func TestRestoreRejectsStalePlanBeforeStaging(t *testing.T) {
	ctx := context.Background()
	d, c, path, options := basicDatabase(t)
	r, e := c.Insert(ctx, basicModel{Name: "source"}, InsertOptions{})
	if e != nil {
		t.Fatal(e)
	}
	proof, policy := rehearseFixture(t, d, options)
	if e = d.Close(ctx); e != nil {
		t.Fatal(e)
	}
	target := filepath.Join(t.TempDir(), "restored")
	plan, e := PlanRestore(ctx, proof, path, target, policy)
	if e != nil {
		t.Fatal(e)
	}
	approval := approveRecovery(t, plan)
	changed, e := Open(ctx, path, options)
	if e != nil {
		t.Fatal(e)
	}
	collection, e := BindCollection(changed, "one", "items", basicSchema(t))
	if e != nil {
		t.Fatal(e)
	}
	if _, e = collection.Replace(ctx, r.ID, r.Revision, basicModel{Name: "source", Value: 7}, MutationContext{}); e != nil {
		t.Fatal(e)
	}
	if e = changed.Close(ctx); e != nil {
		t.Fatal(e)
	}
	if _, _, e = RestoreToNewPath(ctx, plan, approval, policy); e == nil {
		t.Fatal("stale data plan accepted")
	}
	if _, e = os.Stat(target); !os.IsNotExist(e) {
		t.Fatal("stale target published")
	}
}

func TestRestoreInterruptedPublicationReconciliation(t *testing.T) {
	for _, phase := range []string{"source-fenced-before-publication", "published-before-activation"} {
		t.Run(phase, func(t *testing.T) {
			ctx := context.Background()
			d, c, path, options := basicDatabase(t)
			r, e := c.Insert(ctx, basicModel{Name: "exact-source"}, InsertOptions{})
			if e != nil {
				t.Fatal(e)
			}
			proof, trust := rehearseFixture(t, d, options)
			if e = d.Close(ctx); e != nil {
				t.Fatal(e)
			}
			target := filepath.Join(t.TempDir(), "target")
			plan, e := PlanRestore(ctx, proof, path, target, trust)
			if e != nil {
				t.Fatal(e)
			}
			approval := approveRecovery(t, plan)
			ack := approval.ack
			interrupted := errors.New("synthetic restore boundary interruption")
			active, result, e := restoreToNewPath(ctx, plan, approval, trust, func(p string) error {
				if p == phase {
					return interrupted
				}
				return nil
			})
			if !errors.Is(e, interrupted) || active != nil || result.Activated || !result.SourceFenced {
				t.Fatal("fault", result.State, e)
			}
			if _, e = Open(ctx, path, options); e == nil {
				t.Fatal("original revived")
			}
			plan, e = LoadRestorePlan(ctx, path, proof, trust)
			if e != nil {
				t.Fatal("reload restore plan", e)
			}
			approval, e = ApproveRestore(plan, ack)
			if e != nil {
				t.Fatal(e)
			}
			active, result, e = ReconcileRestore(ctx, plan, approval, trust)
			if e != nil || !result.Activated {
				t.Fatal("restore reconciliation", result.State, e)
			}
			defer active.Close(ctx)
			rc, e := BindCollection(active, "one", "items", basicSchema(t))
			if e != nil {
				t.Fatal(e)
			}
			got, e := rc.Get(ctx, r.ID)
			if e != nil || got.Value.Name != "exact-source" || active.Metadata().GenerationID != plan.Generation() {
				t.Fatal("wrong generation/source", e)
			}
		})
	}
}
