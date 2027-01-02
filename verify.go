package ioedb

import (
	"context"
	"fmt"

	"github.com/ncruces/go-sqlite3"
)

// VerifyMode selects a bounded native/catalog check or explicit actual-record scan.
type VerifyMode uint8

const (
	Quick VerifyMode = iota
	FullVerify
)

// CheckResult uses PASS/FAIL/NOT_CHECKED, with safe symbolic details only.
type CheckResult struct{ Name, Status, Detail string }
type VerifyReport struct {
	Mode    VerifyMode
	Checks  []CheckResult
	Records int
	Passed  bool
}

// Verify uses one consistent read snapshot, never repairs or mutates records/catalog.
// FullVerify scans at most maxRecords (1–100000); exceeding it is not a full PASS.
func (d *Database) Verify(ctx context.Context, mode VerifyMode, maxRecords int) (VerifyReport, error) {
	out := VerifyReport{Mode: mode}
	if mode > FullVerify || maxRecords < 1 || maxRecords > 100000 {
		return out, rejection("EDB_VERIFY_OPTIONS")
	}
	if e := rejectReentry(ctx, d); e != nil {
		return out, e
	}
	unlock, e := d.writerKeyPolicy(ctx)
	if e != nil {
		return out, e
	}
	defer unlock()
	catalogOK := false
	protectedOK := false
	e = d.engine.Read(ctx, func(c *sqlite3.Conn) error {
		if e := d.engine.ValidateMetadata(c); e != nil {
			out.Checks = append(out.Checks, CheckResult{"DatabaseMetadata", "FAIL", "format/capabilities/identity validation"})
			return nil
		}
		out.Checks = append(out.Checks, CheckResult{"DatabaseMetadata", "PASS", "actual metadata and bound identity in snapshot"})
		pragma := "quick_check"
		if mode == FullVerify {
			pragma = "integrity_check"
		}
		s, _, e := c.Prepare("PRAGMA " + pragma)
		if e != nil {
			return e
		}
		nativeOK := true
		rows := 0
		for s.Step() {
			rows++
			if s.ColumnText(0) != "ok" {
				nativeOK = false
			}
		}
		e = s.Err()
		s.Close()
		if e != nil {
			return e
		}
		if rows != 1 {
			nativeOK = false
		}
		status := "PASS"
		if !nativeOK {
			status = "FAIL"
		}
		out.Checks = append(out.Checks, CheckResult{"SQLite", status, "native " + pragma})
		actual, e := loadCatalog(c)
		if e != nil {
			out.Checks = append(out.Checks, CheckResult{"Catalog", "FAIL", "physical/catalog disagreement"})
			return nil
		}
		catalogOK = true
		out.Checks = append(out.Checks, CheckResult{"Catalog", "PASS", "descriptors/identity/table/index definitions"})
		for key, b := range actual {
			desc, e := bindDescriptor(b.Def.Schema, d.registry, nil)
			if e != nil {
				out.Checks = append(out.Checks, CheckResult{"RuntimeContracts", "FAIL", "codec/validator unavailable"})
				return nil
			}
			b.Def.Schema = desc
			actual[key] = b
		}
		out.Checks = append(out.Checks, CheckResult{"RuntimeContracts", "PASS", "required named versions/capabilities"})
		if mode == Quick {
			if e := d.checkProtectedKeysOn(ctx, c, actual, maxRecords); e != nil {
				out.Checks = append(out.Checks, CheckResult{"ProtectedKeys", "FAIL", "bounded protected authentication incomplete"})
				return nil
			}
			protectedOK = true
			out.Checks = append(out.Checks, CheckResult{"Records", "NOT_CHECKED", "Quick does not scan payloads"})
			return nil
		}
		for _, b := range actual {
			s, _, e := c.Prepare(fmt.Sprintf("SELECT id FROM %s LIMIT %d", b.Physical, maxRecords-out.Records+1))
			if e != nil {
				return e
			}
			recordFailed := false
			for s.Step() {
				if e = ctx.Err(); e != nil {
					s.Close()
					return e
				}
				if out.Records >= maxRecords {
					s.Close()
					out.Checks = append(out.Checks, CheckResult{"Records", "NOT_CHECKED", "record budget exceeded"})
					return nil
				}
				var id RecordID
				if id.UnmarshalBinary(s.ColumnBlob(0, nil)) != nil {
					recordFailed = true
					break
				}
				record, err := readStored(c, b, id, d.Metadata().GenerationID)
				if err == nil {
					err = d.authenticateProtected(b, id, record.raw, record.raw)
				}
				if err != nil {
					recordFailed = true
					break
				}
				out.Records++
			}
			e = s.Err()
			s.Close()
			if e != nil {
				return e
			}
			if recordFailed {
				out.Checks = append(out.Checks, CheckResult{"Records", "FAIL", "envelope/schema/canonical codec validation"})
				return nil
			}
		}
		protectedOK = true
		out.Checks = append(out.Checks, CheckResult{"Records", "PASS", "all actual records in snapshot validated"})
		return nil
	})
	if e != nil {
		return out, e
	}
	ttl := CheckResult{"TTL", "NOT_CHECKED", "metadata/catalog validation incomplete"}
	if catalogOK {
		ttl = CheckResult{"TTL", "PASS", "policy/system index; Full also validates record envelope"}
	}
	keys := CheckResult{"ProtectedKeys", "NOT_CHECKED", "metadata/catalog/record validation incomplete"}
	if protectedOK {
		keys = CheckResult{"ProtectedKeys", "PASS", "applicable ciphertext authenticated in snapshot"}
	}
	out.Checks = append(out.Checks, ttl, keys)
	out.Passed = true
	for _, c := range out.Checks {
		if c.Status == "FAIL" || mode == FullVerify && c.Name == "Records" && c.Status != "PASS" {
			out.Passed = false
		}
	}
	return out, nil
}

// MaintenanceMode selects controlled operations; vacuum requires later verified
// backup/exclusive workflow and explicitly fails before those prerequisites exist.
type MaintenanceMode uint8

const (
	Optimize MaintenanceMode = iota
	Vacuum
	IncrementalVacuum
	RebuildIndexes
)

func (d *Database) Maintain(ctx context.Context, mode MaintenanceMode) error {
	if e := rejectReentry(ctx, d); e != nil {
		return e
	}
	if mode != Optimize {
		return rejection("EDB_MAINTENANCE_PREREQUISITE")
	}
	return d.engine.WithWriterConnection(ctx, func(c *sqlite3.Conn) error { return c.Exec("PRAGMA analysis_limit=100; PRAGMA optimize") })
}
