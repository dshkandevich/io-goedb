package ioedb

import (
	"context"
	"time"

	engine "github.com/dshkandevich/io-goedb/internal/sqlite"
)

// KeyDependency is an explicit caller-supplied retained local dependency. There is
// no filesystem discovery or assumption that off-host/unknown copies do not exist.
type KeyDependency struct {
	Kind, Path   string // Native, Logical, RecoveryStaging, ImportStaging
	Native       ArtifactTrust
	Logical      ExportTrust
	ExpectedPlan OperationID
	Options      Options
}

func (KeyDependency) String() string     { return "KeyDependency[explicit trusted local reference]" }
func (d KeyDependency) GoString() string { return d.String() }

type KeyDependencyUse struct {
	Kind, ID   string
	Referenced bool
}
type KeyRetirementInspection struct {
	Key                                              KeyID
	Current                                          KeyUsageReport
	Dependencies                                     []KeyDependencyUse
	HistoricalBackupMentions                         []BackupID
	ProvidedDependenciesComplete                     bool
	UnknownExternalDependencies, OwnerActionRequired bool
	AutomaticRetirementAllowed                       bool
}

func (d *Database) InspectKeyRetirement(ctx context.Context, key KeyID, dependencies []KeyDependency, limit int) (out KeyRetirementInspection, retErr error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	out = KeyRetirementInspection{Key: key, UnknownExternalDependencies: true, OwnerActionRequired: true}
	if e := rejectReentry(ctx, d); e != nil {
		return out, e
	}
	if !key.Valid() || len(dependencies) > 128 || limit < 1 || limit > 100000 {
		return out, rejection("EDB_KEY_SCAN_LIMIT")
	}
	usage, e := d.KeyUsage(ctx, limit)
	if e != nil {
		return out, e
	}
	out.Current = usage
	history, e := d.MigrationHistory(ctx, maxMigrationEntries)
	if e != nil {
		return out, e
	}
	for _, entry := range history {
		for _, ref := range entry.BackupRequiredKeys {
			if ref == key {
				out.HistoricalBackupMentions = append(out.HistoricalBackupMentions, entry.Backup)
				break
			}
		}
	}
	for _, dependency := range dependencies {
		use := KeyDependencyUse{Kind: dependency.Kind}
		switch dependency.Kind {
		case "Native":
			proof, _, e := VerifyBackup(ctx, dependency.Path, dependency.Native)
			if e != nil {
				return out, e
			}
			use.ID = proof.ID().String()
			for _, ref := range proof.manifest.RequiredKeys {
				use.Referenced = use.Referenced || ref == key
			}
		case "Logical":
			proof, e := VerifyExport(ctx, dependency.Path, dependency.Logical)
			if e != nil {
				return out, e
			}
			use.ID = proof.ID().String()
			for _, ref := range proof.manifest.RequiredKeys {
				use.Referenced = use.Referenced || ref == key
			}
		case "RecoveryStaging", "ImportStaging":
			referenced, e := inspectRecoveryKeyDependency(ctx, dependency, key, limit)
			if e != nil {
				return out, e
			}
			use.ID = dependency.ExpectedPlan.String()
			use.Referenced = referenced
		default:
			return out, rejection("EDB_KEY_DEPENDENCY_KIND")
		}
		out.Dependencies = append(out.Dependencies, use)
	}
	out.ProvidedDependenciesComplete = true
	return out, nil
}
func inspectRecoveryKeyDependency(ctx context.Context, dependency KeyDependency, key KeyID, limit int) (referenced bool, retErr error) {
	if !dependency.ExpectedPlan.Valid() {
		return false, rejection("EDB_KEY_DEPENDENCY_TRUST")
	}
	a, e := engine.OpenArtifactDirectory(dependency.Path)
	if e != nil {
		return false, e
	}
	defer func() {
		if e := a.Close(); retErr == nil {
			retErr = e
		}
	}()
	matched := false
	if dependency.Kind == "ImportStaging" {
		raw, e := a.ReadFile("import.pending", 36)
		if e != nil {
			return false, e
		}
		if string(raw) != dependency.ExpectedPlan.String() {
			return false, rejection("EDB_KEY_DEPENDENCY_TRUST")
		}
		matched = true
	}
	for _, name := range []string{"restore.pending", "replace.pending", "source.fenced", "recovery.ready"} {
		marker, present, e := a.RecoveryMarker(name)
		if e != nil {
			return false, e
		}
		if present {
			if marker.Plan != dependency.ExpectedPlan.String() {
				return false, rejection("EDB_KEY_DEPENDENCY_TRUST")
			}
			matched = true
		}
	}
	if !matched {
		return false, rejection("EDB_KEY_DEPENDENCY_TRUST")
	}
	captured, e := openCapturedOwned(ctx, "", dependency.Options, a)
	if e != nil {
		return false, e
	}
	defer func() {
		cleanup, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		if e := captured.Close(cleanup); retErr == nil {
			retErr = e
		}
	}()
	verification, e := captured.Verify(ctx, FullVerify, limit)
	if e != nil {
		return false, e
	}
	if !verification.Passed {
		return false, rejection("EDB_ARTIFACT_VERIFY")
	}
	usage, e := captured.KeyUsage(ctx, limit)
	if e != nil {
		return false, e
	}
	for _, ref := range usage.Keys {
		if ref.Key == key {
			referenced = true
		}
	}
	return referenced, nil
}
