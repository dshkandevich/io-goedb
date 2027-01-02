package ioedb

import (
	bytespkg "bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func exportFixture(t *testing.T, d *Database, o Options, recovery bool) (VerifiedExport, ExportTrust) {
	t.Helper()
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "export")
	r, e := d.Export(ctx, path, ExportOptions{Recovery: recovery, AllowOrdinaryCleartext: true})
	if e != nil {
		t.Fatal("export", e)
	}
	trust := ExportTrust{ExpectedID: r.ID, ExpectedManifestSHA256: r.ManifestSHA256, AllowOrdinaryCleartext: true, Options: o}
	verified, e := VerifyExport(ctx, path, trust)
	if e != nil {
		t.Fatal("verify export", e)
	}
	return verified, trust
}
func TestLogicalOrdinaryCloneAndRecoveryRoundtrip(t *testing.T) {
	ctx := context.Background()
	d, c, path, options := basicDatabase(t)
	original, e := c.Insert(ctx, basicModel{Name: "portable", Value: 42, Note: Presence[string]{Present: true, Null: true}}, InsertOptions{})
	if e != nil {
		t.Fatal(e)
	}
	proof, trust := exportFixture(t, d, options, true)
	target := filepath.Join(t.TempDir(), "clone")
	clone, result, e := ImportClone(ctx, proof, target, ImportOptions{Trust: trust, RecordIdentity: "Generate"})
	if e != nil {
		t.Fatal("clone", result.State, e)
	}
	if clone.Metadata().DatabaseID == d.Metadata().DatabaseID {
		t.Fatal("clone retained source database identity")
	}
	cc, e := BindCollection(clone, "one", "items", basicSchema(t))
	if e != nil {
		t.Fatal(e)
	}
	mapped := result.RecordMapping["one/items/"+original.ID.String()]
	got, e := cc.Get(ctx, mapped)
	if e != nil || got.Value != original.Value || !got.CreatedAt.Equal(original.CreatedAt) || !got.UpdatedAt.Equal(original.UpdatedAt) {
		t.Fatal("clone data/metadata", e)
	}
	if cc.ID() == c.ID() || mapped == original.ID {
		t.Fatal("clone identity mapping not applied")
	}
	clone.Close(ctx)
	native, policy, e := PrepareLogicalRecovery(ctx, proof, filepath.Join(t.TempDir(), "recovery-workspace"), trust)
	if e != nil {
		t.Fatal("logical recovery preparation", e)
	}
	if native.Source().DatabaseID != d.Metadata().DatabaseID {
		t.Fatal("recovery source identity changed")
	}
	d.Close(ctx)
	restoredPath := filepath.Join(t.TempDir(), "restored")
	plan, e := PlanRestore(ctx, native, path, restoredPath, policy)
	if e != nil {
		t.Fatal(e)
	}
	restored, _, e := RestoreToNewPath(ctx, plan, approveRecovery(t, plan), policy)
	if e != nil {
		t.Fatal(e)
	}
	defer restored.Close(ctx)
	rc, e := BindCollection(restored, "one", "items", basicSchema(t))
	if e != nil {
		t.Fatal(e)
	}
	got, e = rc.Get(ctx, original.ID)
	if e != nil || got.Value != original.Value || rc.ID() != c.ID() || !got.CreatedAt.Equal(original.CreatedAt) {
		t.Fatal("logical recovery lost identity/values", e)
	}
}
func TestLogicalProtectedRedactionResealAndExpiry(t *testing.T) {
	ctx := context.Background()
	clock := &fakeClock{now: time.Date(2027, 1, 2, 12, 0, 0, 0, time.UTC), trusted: true}
	schema := protectedSchema(t)
	manifest, _ := schema.Manifest("app", "items")
	provider := provisionUsage(t, testKeys(t).snapshot, 10)
	options := Options{Name: "logical-protected", Manifest: manifest, KeyProvider: provider, Clock: clock}
	path := filepath.Join(t.TempDir(), "db")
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
	secret, e := Seal(ctx, c, id, "secret", "portable secret")
	if e != nil {
		t.Fatal(e)
	}
	r, e := c.Insert(ctx, protectedModel{Name: "protected", Secret: secret}, InsertOptions{ID: id})
	if e != nil {
		t.Fatal(e)
	}
	expiredID, _ := NewRecordID()
	expired, e := Seal(ctx, c, expiredID, "secret", "expired portable")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = c.Insert(ctx, protectedModel{Name: "expired", Secret: expired}, InsertOptions{ID: expiredID, Expiry: ExpiryOptions{TTL: time.Second}}); e != nil {
		t.Fatal(e)
	}
	clock.advance(2 * time.Second)
	redacted, redactionTrust := exportFixture(t, d, options, false)
	if redacted.manifest.Records != 1 || redacted.manifest.OmittedExpired != 1 || redacted.manifest.RedactedFields != 1 || redacted.manifest.RecoveryComplete {
		t.Fatal("default export completeness")
	}
	bytes, e := os.ReadFile(filepath.Join(redacted.path, "records.ndjson"))
	if e != nil {
		t.Fatal(e)
	}
	var row PortableRecord
	if e = json.Unmarshal(bytes, &row); e != nil {
		t.Fatal(e)
	}
	var raw map[string]any
	if e = json.Unmarshal(row.Payload, &raw); e != nil {
		t.Fatal(e)
	}
	if _, present := raw["secret"]; present {
		t.Fatal("protected leaked into default export")
	}
	target := filepath.Join(t.TempDir(), "denied")
	if _, _, e = ImportClone(ctx, redacted, target, ImportOptions{Trust: redactionTrust, RecordIdentity: "Preserve"}); e == nil {
		t.Fatal("missing required reprovision allowed")
	}
	if _, e = os.Stat(target); !os.IsNotExist(e) {
		t.Fatal("invalid import activated")
	}
	var retained ImportPreparation
	clone, _, e := ImportClone(ctx, redacted, filepath.Join(t.TempDir(), "reprovisioned"), ImportOptions{Trust: redactionTrust, RecordIdentity: "Preserve", Reprovision: func(ctx context.Context, p ImportPreparation, r PortableRecord) (any, error) {
		retained = p
		sealed, e := SealImport(ctx, p, "secret", "explicit replacement")
		return protectedModel{Name: "protected", Secret: sealed}, e
	}})
	if e != nil {
		t.Fatal("reprovision", e)
	}
	cc, e := BindCollection(clone, "app", "items", schema)
	if e != nil {
		t.Fatal(e)
	}
	got, e := cc.Get(ctx, id)
	if e != nil {
		t.Fatal(e)
	}
	plaintext, e := Reveal(ctx, cc, id, "secret", got.Value.Secret)
	if e != nil || plaintext != "explicit replacement" {
		t.Fatal("reprovision oracle", e)
	}
	clone.Close(ctx)
	if _, e = SealImport(ctx, retained, "secret", "late"); e == nil {
		t.Fatal("expired preparation capability")
	}
	recovery, trust := exportFixture(t, d, options, true)
	if recovery.manifest.Records != 2 || len(recovery.manifest.RequiredKeys) != 1 {
		t.Fatal("recovery omitted history")
	}
	if _, _, e = ImportClone(ctx, recovery, filepath.Join(t.TempDir(), "unapproved"), ImportOptions{Trust: trust, RecordIdentity: "Preserve"}); e == nil {
		t.Fatal("implicit reseal")
	}
	clone, result, e := ImportClone(ctx, recovery, filepath.Join(t.TempDir(), "resealed"), ImportOptions{Trust: trust, RecordIdentity: "Generate", AllowProtectedReseal: true})
	if e != nil {
		t.Fatal("reseal", result.State, e)
	}
	defer clone.Close(ctx)
	cc, e = BindCollection(clone, "app", "items", schema)
	if e != nil {
		t.Fatal(e)
	}
	newID := result.RecordMapping["app/items/"+id.String()]
	got, e = cc.Get(ctx, newID)
	if e != nil || !got.UpdatedAt.Equal(r.UpdatedAt) {
		t.Fatal(e)
	}
	plaintext, e = Reveal(ctx, cc, newID, "secret", got.Value.Secret)
	if e != nil || plaintext != "portable secret" {
		t.Fatal("new AAD oracle", e)
	}
	if _, e = Reveal(ctx, cc, newID, "secret", secret); e == nil {
		t.Fatal("source ciphertext accepted in clone context")
	}
	if _, e = cc.Get(ctx, result.RecordMapping["app/items/"+expiredID.String()]); !isMissingError(e) {
		t.Fatal("clone renewed expired TTL", e)
	}
	source, e := c.Get(ctx, id)
	if e != nil || source.Revision != r.Revision || source.Value.Secret.wire != secret.wire {
		t.Fatal("clone modified source", e)
	}
	missing := trust
	missing.Options.KeyProvider = nil
	if _, e = VerifyExport(ctx, recovery.path, missing); e == nil {
		t.Fatal("recovery verified without historical keys")
	}
	budget := provider.usage(t).Attempts
	native, policy, e := PrepareLogicalRecovery(ctx, recovery, filepath.Join(t.TempDir(), "protected-recovery"), trust)
	if e != nil {
		t.Fatal(e)
	}
	if e = d.Close(ctx); e != nil {
		t.Fatal(e)
	}
	plan, e := PlanRestore(ctx, native, path, filepath.Join(t.TempDir(), "protected-restored"), policy)
	if e != nil {
		t.Fatal(e)
	}
	restored, _, e := RestoreToNewPath(ctx, plan, approveRecovery(t, plan), policy)
	if e != nil {
		t.Fatal(e)
	}
	defer restored.Close(ctx)
	rc, e := BindCollection(restored, "app", "items", schema)
	if e != nil {
		t.Fatal(e)
	}
	retainedRecord, e := rc.Get(ctx, id)
	if e != nil || retainedRecord.Value.Secret.wire != secret.wire {
		t.Fatal("logical recovery changed ciphertext", e)
	}
	value, e := Reveal(ctx, rc, id, "secret", retainedRecord.Value.Secret)
	if e != nil || value != "portable secret" {
		t.Fatal("logical recovery authentication", e)
	}
	if _, e = rc.Get(ctx, expiredID); !isMissingError(e) {
		t.Fatal("recovery revived expired record", e)
	}
	if provider.usage(t).Attempts != budget {
		t.Fatal("logical recovery reset/spent nonce budget")
	}
}

func TestLogicalRejectsMalformedAndUntrustedArtifacts(t *testing.T) {
	for _, name := range []string{"untrusted", "tamper", "version", "duplicate", "unknown", "schema", "expiry", "required", "generation"} {
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			d, c, _, options := basicDatabase(t)
			if _, e := c.Insert(ctx, basicModel{Name: "valid"}, InsertOptions{}); e != nil {
				t.Fatal(e)
			}
			proof, trust := exportFixture(t, d, options, true)
			recordsPath := filepath.Join(proof.path, "records.ndjson")
			bytes, e := os.ReadFile(recordsPath)
			if e != nil {
				t.Fatal(e)
			}
			var record PortableRecord
			if e = json.Unmarshal(bytes, &record); e != nil {
				t.Fatal(e)
			}
			m := proof.manifest
			switch name {
			case "untrusted":
				trust.ExpectedManifestSHA256 = ""
			case "tamper":
				bytes = append(bytes, []byte("invalid")...)
			case "version":
				m.Version = 99
			case "duplicate":
				bytes = append(bytes, bytes...)
				m.Records = 2
			case "unknown":
				bytes = append([]byte(`{"unknown":true,`), bytes[1:]...)
			case "schema":
				m.Contracts[0].Def.Schema.Version++
			case "expiry":
				v := int64(-1)
				record.ExpiresAt = &v
				bytes, _ = json.Marshal(record)
				bytes = append(bytes, '\n')
			case "required":
				record.Payload = []byte(`{"value":0}`)
				bytes, _ = json.Marshal(record)
				bytes = append(bytes, '\n')
			case "generation":
				record.Revision.generation, _ = NewStorageGenerationID()
				bytes, _ = json.Marshal(record)
				bytes = append(bytes, '\n')
			}
			if name != "tamper" && name != "untrusted" {
				sum := sha256.Sum256(bytes)
				m.RecordsSHA256 = hex.EncodeToString(sum[:])
				m.Bytes = int64(len(bytes))
				raw, _ := json.Marshal(m)
				sum = sha256.Sum256(raw)
				trust.ExpectedManifestSHA256 = hex.EncodeToString(sum[:])
				if e = os.WriteFile(filepath.Join(proof.path, "manifest.json"), raw, 0600); e != nil {
					t.Fatal(e)
				}
			}
			if e = os.WriteFile(recordsPath, bytes, 0600); e != nil {
				t.Fatal(e)
			}
			if _, e = VerifyExport(ctx, proof.path, trust); e == nil {
				t.Fatal("malformed artifact verified")
			}
			target := filepath.Join(t.TempDir(), "target")
			if _, _, e = ImportClone(ctx, proof, target, ImportOptions{Trust: trust, RecordIdentity: "Preserve"}); e == nil {
				t.Fatal("invalid import activated")
			}
			if _, e = os.Stat(target); !os.IsNotExist(e) {
				t.Fatal("invalid target published")
			}
		})
	}
}
func TestLogicalImportUniqueConstraintAndPendingIsolation(t *testing.T) {
	ctx := context.Background()
	s, e := basicSchema(t).WithIndexes(IndexSpec{Name: "unique_value", Fields: []IndexField{{Path: "value"}}, Unique: true})
	if e != nil {
		t.Fatal(e)
	}
	m, _ := s.Manifest("app", "items")
	o := Options{Name: "unique-import", Manifest: m}
	d, e := Create(ctx, filepath.Join(t.TempDir(), "source"), o)
	if e != nil {
		t.Fatal(e)
	}
	defer d.Close(ctx)
	c, e := BindCollection(d, "app", "items", s)
	if e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 2; i++ {
		if _, e = c.Insert(ctx, basicModel{Name: "valid", Value: int64(i)}, InsertOptions{}); e != nil {
			t.Fatal(e)
		}
	}
	proof, trust := exportFixture(t, d, o, true)
	bytes, e := os.ReadFile(filepath.Join(proof.path, "records.ndjson"))
	if e != nil {
		t.Fatal(e)
	}
	rows := bytespkg.Split(bytes, []byte{'\n'})
	var second PortableRecord
	if e = json.Unmarshal(rows[1], &second); e != nil {
		t.Fatal(e)
	}
	var first PortableRecord
	if e = json.Unmarshal(rows[0], &first); e != nil {
		t.Fatal(e)
	}
	second.Payload = append(json.RawMessage(nil), first.Payload...)
	rows[1], _ = json.Marshal(second)
	bytes = bytespkg.Join(rows, []byte{'\n'})
	manifest := proof.manifest
	sum := sha256.Sum256(bytes)
	manifest.RecordsSHA256 = hex.EncodeToString(sum[:])
	manifest.Bytes = int64(len(bytes))
	raw, _ := json.Marshal(manifest)
	sum = sha256.Sum256(raw)
	trust.ExpectedManifestSHA256 = hex.EncodeToString(sum[:])
	proof.digest = trust.ExpectedManifestSHA256
	if e = os.WriteFile(filepath.Join(proof.path, "records.ndjson"), bytes, 0600); e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(filepath.Join(proof.path, "manifest.json"), raw, 0600); e != nil {
		t.Fatal(e)
	}
	// Wire/schema verification succeeds; native index enforces cross-record uniqueness.
	proof, e = VerifyExport(ctx, proof.path, trust)
	if e != nil {
		t.Fatal(e)
	}
	parent := t.TempDir()
	target := filepath.Join(parent, "target")
	if _, _, e = ImportClone(ctx, proof, target, ImportOptions{Trust: trust, RecordIdentity: "Preserve"}); e == nil {
		t.Fatal("unique conflict imported")
	}
	if _, e = os.Stat(target); !os.IsNotExist(e) {
		t.Fatal("partial target published")
	}
	entries, e := os.ReadDir(parent)
	if e != nil || len(entries) != 1 {
		t.Fatal("owned incomplete evidence", e)
	}
	if _, e = Open(ctx, filepath.Join(parent, entries[0].Name()), o); e == nil {
		t.Fatal("incomplete stage exposed Ready")
	}
}

func TestLogicalSelectionBoundsAndCancellation(t *testing.T) {
	ctx := context.Background()
	d, c, _, o := basicDatabase(t)
	for i := 0; i < 2; i++ {
		if _, e := c.Insert(ctx, basicModel{Name: "bounded", Value: int64(i)}, InsertOptions{}); e != nil {
			t.Fatal(e)
		}
	}
	parent := t.TempDir()
	target := filepath.Join(parent, "export")
	if _, e := d.Export(ctx, target, ExportOptions{AllowOrdinaryCleartext: true, MaxRecords: 1}); e == nil {
		t.Fatal("record cap ignored")
	}
	if _, e := os.Stat(target); !os.IsNotExist(e) {
		t.Fatal("failed export published")
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, e := d.Export(cancelled, filepath.Join(parent, "cancelled"), ExportOptions{AllowOrdinaryCleartext: true}); e == nil {
		t.Fatal("cancelled export")
	}
	selected, e := d.Export(ctx, filepath.Join(parent, "selected"), ExportOptions{Namespace: "one", Collection: "items", AllowOrdinaryCleartext: true})
	if e != nil {
		t.Fatal(e)
	}
	manifest, _ := basicSchema(t).Manifest("one", "items")
	o.Manifest = manifest
	proof, e := VerifyExport(ctx, filepath.Join(parent, "selected"), ExportTrust{ExpectedID: selected.ID, ExpectedManifestSHA256: selected.ManifestSHA256, AllowOrdinaryCleartext: true, Options: o})
	if e != nil || len(proof.manifest.Contracts) != 1 || proof.manifest.Records != 2 {
		t.Fatal("selection", e)
	}
}

func TestLogicalPartialRecoveryScopeNeverWholeDatabaseReady(t *testing.T) {
	ctx := context.Background()
	d, c, _, _ := basicDatabase(t)
	if _, e := c.Insert(ctx, basicModel{Name: "selected"}, InsertOptions{}); e != nil {
		t.Fatal(e)
	}
	path := filepath.Join(t.TempDir(), "partial")
	capture, e := d.Export(ctx, path, ExportOptions{Namespace: "one", Collection: "items", Recovery: true, AllowOrdinaryCleartext: true})
	if e != nil {
		t.Fatal(e)
	}
	m, _ := basicSchema(t).Manifest("one", "items")
	trust := ExportTrust{ExpectedID: capture.ID, ExpectedManifestSHA256: capture.ManifestSHA256, AllowOrdinaryCleartext: true, Options: Options{Name: "scope", Manifest: m}}
	proof, e := VerifyExport(ctx, path, trust)
	if e != nil {
		t.Fatal(e)
	}
	if proof.manifest.RecoveryComplete || proof.manifest.ProtectedPolicy != "ciphertext" {
		t.Fatal("partial scope claimed whole database recovery")
	}
	workspace := filepath.Join(t.TempDir(), "refused")
	if _, _, e = PrepareLogicalRecovery(ctx, proof, workspace, trust); e == nil {
		t.Fatal("incomplete database activated for recovery")
	}
	if _, e = os.Stat(workspace); !os.IsNotExist(e) {
		t.Fatal("partial recovery staged before completeness guard")
	}
}
