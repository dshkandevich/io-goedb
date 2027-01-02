package ioedb

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func capturedFixture(t *testing.T) (*Database, string, BackupResult, ArtifactTrust) {
	t.Helper()
	d, c, _, _ := basicDatabase(t)
	if _, e := c.Insert(context.Background(), basicModel{Name: "backup-value", Value: 42}, InsertOptions{}); e != nil {
		t.Fatal(e)
	}
	path := filepath.Join(t.TempDir(), "bundle")
	result, e := d.Backup(context.Background(), path, BackupOptions{AllowOrdinaryCleartext: true})
	if e != nil {
		t.Fatal(e)
	}
	return d, path, result, ArtifactTrust{ExpectedID: result.ID, ExpectedManifestSHA256: result.ManifestSHA256, AllowOrdinaryCleartext: true, Options: d.artifactOptions()}
}
func TestVerifyBackupTrustAndCopiedRehearsal(t *testing.T) {
	ctx := context.Background()
	_, path, result, policy := capturedFixture(t)
	before, e := os.ReadFile(filepath.Join(path, "snapshot", "database.edb"))
	if e != nil {
		t.Fatal(e)
	}
	proof, report, e := VerifyBackup(ctx, path, policy)
	if e != nil || !report.Passed || report.State != Verified || report.Records != 1 || proof.ID() != result.ID || proof.RestoreTested() {
		t.Fatal("verify", report.State, e)
	}
	workspace := filepath.Join(t.TempDir(), "rehearsal")
	rehearsed, report, e := RehearseBackup(ctx, proof, workspace, policy)
	if e != nil || !rehearsed.RestoreTested() || report.State != RestoreTested || report.Records != 1 {
		t.Fatal("copied rehearsal", report.State, e)
	}
	actual, e := os.ReadFile(filepath.Join(workspace, "snapshot", "database.edb"))
	if e != nil || string(actual) != string(before) {
		t.Fatal("rehearsal did not copy exact bytes", e)
	}
	after, _ := os.ReadFile(filepath.Join(path, "snapshot", "database.edb"))
	if string(after) != string(before) {
		t.Fatal("verify/rehearsal modified source artifact")
	}
	if _, e = Open(ctx, filepath.Join(workspace, "snapshot"), policy.Options); e == nil {
		t.Fatal("rehearsal activated writable copy")
	}
	for _, kind := range []string{"no trust", "digest", "id", "confidentiality", "contract"} {
		t.Run(kind, func(t *testing.T) {
			bad := policy
			switch kind {
			case "no trust":
				bad.ExpectedManifestSHA256 = ""
			case "digest":
				bad.ExpectedManifestSHA256 = hex.EncodeToString(make([]byte, 32))
			case "id":
				bad.ExpectedID, _ = NewBackupID()
			case "confidentiality":
				bad.AllowOrdinaryCleartext = false
			case "contract":
				bad.Options.Manifest = Manifest{}
			}
			if _, report, e := VerifyBackup(ctx, path, bad); e == nil || report.Passed {
				t.Fatal("untrusted/incorrect policy verified")
			}
		})
	}
}
func TestVerifyBackupCorruptionAndManifestBounds(t *testing.T) {
	for _, kind := range []string{"data", "version", "incomplete", "manifest extra", "duplicate", "metadata", "missing file", "symlink"} {
		t.Run(kind, func(t *testing.T) {
			_, path, _, policy := capturedFixture(t)
			manifestPath := filepath.Join(path, "manifest.json")
			raw, e := os.ReadFile(manifestPath)
			if e != nil {
				t.Fatal(e)
			}
			switch kind {
			case "data":
				f, e := os.OpenFile(filepath.Join(path, "snapshot", "database.edb"), os.O_RDWR, 0600)
				if e != nil {
					t.Fatal(e)
				}
				if _, e = f.WriteAt([]byte("corrupt"), 100); e != nil {
					t.Fatal(e)
				}
				f.Close()
			case "missing file":
				if e = os.Rename(filepath.Join(path, "snapshot", "database.edb"), filepath.Join(path, "snapshot", "missing.evidence")); e != nil {
					t.Fatal(e)
				}
			case "symlink":
				original := filepath.Join(path, "snapshot", "database.edb")
				evidence := filepath.Join(path, "snapshot", "original.evidence")
				if e = os.Rename(original, evidence); e != nil {
					t.Fatal(e)
				}
				if e = os.Symlink(evidence, original); e != nil {
					t.Fatal(e)
				}
			default:
				var m map[string]any
				if json.Unmarshal(raw, &m) != nil {
					t.Fatal("fixture")
				}
				switch kind {
				case "version":
					m["Version"] = 999
				case "incomplete":
					m["Complete"] = false
				case "manifest extra":
					m["unknown"] = true
				case "metadata":
					source := m["Source"].(map[string]any)
					source["Name"] = "wrong-source"
				}
				raw, e = json.Marshal(m)
				if e != nil {
					t.Fatal(e)
				}
				if kind == "duplicate" {
					raw = append([]byte(`{"Version":1,`), raw[1:]...)
				}
				if e = os.WriteFile(manifestPath, raw, 0600); e != nil {
					t.Fatal(e)
				}
				digest := sha256.Sum256(raw)
				policy.ExpectedManifestSHA256 = hex.EncodeToString(digest[:])
			}
			if _, report, e := VerifyBackup(context.Background(), path, policy); e == nil || report.Passed {
				t.Fatal("invalid artifact verified")
			}
		})
	}
}
func TestVerifyProtectedBackupRequiresHistoricalKey(t *testing.T) {
	ctx := context.Background()
	d, c, _, _, _ := protectedDatabase(t)
	id, _ := NewRecordID()
	value, e := Seal(ctx, c, id, "secret", "synthetic-backup-secret")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = c.Insert(ctx, protectedModel{Name: "protected", Secret: value}, InsertOptions{ID: id}); e != nil {
		t.Fatal(e)
	}
	path := filepath.Join(t.TempDir(), "protected")
	result, e := d.Backup(ctx, path, BackupOptions{AllowOrdinaryCleartext: true})
	if e != nil {
		t.Fatal(e)
	}
	policy := ArtifactTrust{ExpectedID: result.ID, ExpectedManifestSHA256: result.ManifestSHA256, AllowOrdinaryCleartext: true, Options: d.artifactOptions()}
	if _, report, e := VerifyBackup(ctx, path, policy); e != nil || !report.Passed {
		t.Fatal("protected verify", e)
	}
	policy.Options.KeyProvider = testKeys(t)
	if _, report, e := VerifyBackup(ctx, path, policy); e == nil || report.Passed {
		t.Fatal("missing historical key verified")
	}
}
