# EDB-CORE-007 — Provision, Migration & Compatibility (Sprint 02 / step 02.3)

Date: 2026-12-31. Status: **TECHNICAL PASS /G0–G5 /25 AC; OWNER ACCEPTANCE PENDING AT SPRINT LEVEL**. Parent batch: [EDB-SPRINT-002](EDB-SPRINT-002.md). This is an execution specification; accepted ADR remain authoritative. Exact API signatures may be selected within their contracts; document design choices and avoid public stability or production readiness claims.

## Goal and prerequisite
Prerequisite CORE-006 technical PASS with report. Implement explicit bounded reconciliation of desired manifest vs authoritative actual catalog, controlled additive provisioning, planned atomic migrations and bounded offline protected re-encryption using verified recovery artifact.

## Normative references
[Foundation §26](../architecture/EDB-FOUNDATION-DESIGN.md), ADR-090–099, 105, 110–119, 142–146, 152–168, 178, 190–192, 198, 215 and [ADR-216](../architecture/ADR-216-217.md).

## Implementation boundary
No implicit upgrade/downgrade/provision/repair on Open, online mixed/rolling schemas, silent record drop, unbounded/chunked migration, hidden retries, arbitrary SQL/scripts, P1 resumable or automatic key retirement. Explicit authorized plans executed only under maintenance; use existing typed schema/codec/constraints and safe atomic storage primitives. Separate migration identity, source generation, immutable plan/approval, execution ledger and app semantics. Format/API compatibility claims limited to actual support matrix; source FDN experimental format not assumed compatible unless explicit qualified migration.

## Checkpoints and acceptance criteria

### G0 — Version axes and compatibility/diff

| ID | Required acceptance evidence |
| --- | --- |
| C007-AC-01 | Independent library/engine/format/catalog/schema/index/codec/artifact versions and typed compatibility classification; normal Create/Open/Inspect never auto-upgrades or mutates, unsupported/foreign/incomplete fail closed. |
| C007-AC-02 | Structured read-only manifest/schema diff by resolved identity/path, missing/extra/version/fingerprint/index/capability/description; strict/required semantics, description-only informational, no automatic inferred rename/drop. |
| C007-AC-03 | Classify additive provision, compatible schema/data transform, destructive change, codec/index and nontransactional physical format operations; unsupported modes explicitly reject; preserve identities via explicit mapping. |
| C007-AC-04 | Pure deterministic declared transform registry with stable name/version/parameters, immutable source/target descriptor identities, no external IO, scripts, Go pointer identity or arbitrary SQL. |

### G1 — Provision and generation-bound plan/approval

| ID | Required acceptance evidence |
| --- | --- |
| C007-AC-05 | Plan/ApplyProvision only explicitly authorized additive new empty namespaces/collections+complete supported descriptors+required indexes; no existing schema/index mutation or implicit seed/drop; atomic catalog/DDL publication. |
| C007-AC-06 | MigrationPlanID and execution UUIDv7 where service identity applicable, immutable fingerprint includes ordered steps/transform identities, source and target format/catalog/schema/index/codec contracts, DatabaseID, exact StorageGenerationID and required scope; optional description excluded from structural semantics. |
| C007-AC-07 | Explicit approval binds exact source generation and immutable plan ID/fingerprint/approved scope/destructive acknowledgement. Dry-run read-only identifies bounded resources, incompatible records, uniqueness/codec collisions; no data/schemas changed. |
| C007-AC-08 | After exclusive maintenance admission verify actual source identity/generation/fingerprints/approval before backup/apply; repeat current data preflight even if same generation ordinary drift, reject changed assumptions; no full-data hash requirement. |
| C007-AC-09 | Mandatory ADR-216 fixture: restore same DatabaseID and identical descriptors/fingerprints to fresh generation; old plan/approval invalidated, new plan+approval required; verify no backup/apply under stale approval. |

### G2 — Exact backup and atomic bounded apply

| ID | Required acceptance evidence |
| --- | --- |
| C007-AC-10 | Migration requires verified consistent exact-source artifact from CORE-006 and isolated restore rehearsal matching approved source while exclusive policy prevents conflicting mutation; explicit evidence binds generation/plan, not arbitrary stale backup. |
| C007-AC-11 | Preflight rows/bytes/duration/workspace/WAL/maintenance limits with bounded traversal; over-budget refuse/rollback without silent chunking, constraint disabling or mixed schemas; owner lock held, no live use during incompatible migration. |
| C007-AC-12 | Each logical step one managed transaction (where supported): target payload validation, transform, physical DDL/native index/constraints, catalog/schema switch and immutable applied ledger atomic; no nontransactional operation hidden in step. |
| C007-AC-13 | RecordID/CreatedAt/absolute ExpiresAt preserved, correct UpdatedAt policy and fresh revision when rewritten, stale handles/cursors/CAS invalidated; protected AAD identity changes require authenticated reseal, no plaintext SQL. |
| C007-AC-14 | Actual schema/index/codec change fixture with known oracle, invalid transform/uniqueness conflict/cancel/DDL failure rolls back records, catalogue, indexes and ledger together, no partial Ready. |

### G3 — Ledger, outcomes and reconciliation

| ID | Required acceptance evidence |
| --- | --- |
| C007-AC-15 | Append-only applied ledger binds plan/fingerprint, execution ID, generation/source/target version and bounded result; same identity different plan rejected; duplicate applied operation reconciled not silently replayed. |
| C007-AC-16 | Known rollback/confirmed commit/unknown outcome distinct; reconcile durable ledger/catalog under ownership; no retry on unknown, no implicit downgrade, partial multi-step progress reported as exact last confirmed stage. |
| C007-AC-17 | Forward-only default; committed failure correction via separately explicit plan or verified restore procedure, never automatic older schema activation; maintenance readiness/health accurately reported. |
| C007-AC-18 | Focused process-crash/reopen or scoped boundary fault evidence for applied/unapplied consistency; no claim full fault matrix until QA-002. |

### G4 — Bounded offline protected re-encryption

| ID | Required acceptance evidence |
| --- | --- |
| C007-AC-19 | Explicit key-only maintenance plan binds source/target permitted key versions, exact generation/backup, trusted provider/safe usage budget, domain and bounded traversal; no lazy/read-time rotation. |
| C007-AC-20 | Authenticated decrypt/reseal final ciphertext before SQLite bind within controlled atomic migration; preserve logical data/metadata per ADR-105/095, fresh revision for rewritten envelope, no plaintext temp/log/backup and nonce attempts accounted outside rollback. |
| C007-AC-21 | Qualify mixed historical/active keys, wrong/unavailable key, failed reseal/limit/rollback/unknown; preserve prior verified artifact, no destructive retirement or automatic replays. |
| C007-AC-22 | Retirement inspection covers live/expired ciphertext and known retained backup/export/staging/recovery dependencies; verify authorized historical restore under key policy, report unknown external dependencies and require explicit owner action, no key deletion. |

### G5 — Compatibility evidence and step exit

| ID | Required acceptance evidence |
| --- | --- |
| C007-AC-23 | Actual provision/migration/restore-generation/re-encryption integration through public typed API and focused tests, no direct app raw SQL, no silent drift or fake disabled mode. |
| C007-AC-24 | Document exact supported source/target and format/API/codec/index compatibility, plan/approval/backup/ledger semantics, rollback and unsupported cases; QA-004 final release policy still pending. |
| C007-AC-25 | Publish step report all AC, exact backup/rehearsal and stale approval evidence, root graph/build and deferred P1; next CORE-008 only. |

**Total: 6 checkpoints, 25 AC.**

## Execution and evidence
- Execute only after explicit launch of [EDB-SPRINT-002](EDB-SPRINT-002.md) and accepted Sprint 01. The launch covers six ordered steps, not Sprint 03. Read synchronized AGENTS.md, applicable ADR, current Sprint 01 acceptance and previous step report/actual source. Retain accepted root module, pins and engine; changes require owner decision. No production service/data, VM provisioning, privilege or unapproved network/host changes. Qualified existing published IOFabric packages may be resolved through normal authorized module access for CORE-008 only; no upstream edits.
- At each checkpoint: focused deterministic positive/negative checks, changed-scope compile/format/diff, relevant AC evidence, atomic commit/push/readback for logical changes. No repeated broad regression or reviewer per step; QA-001/002 perform distinct required final sprint verification; targeted race where changed concurrency warrants. Use retained tests/synthetic owned temp dirs, safe bounded fault seams and explicit timeouts; no fake PASS, no destructive tests on shared/retained storage. Record actual commands/exit, test identifiers, observed vs expected, limitations and SHA; never secrets or large artifacts in Git.
- At step exit: publish separate report with EVERY assigned AC, checkpoints, technical status, prerequisite/prior commit, exact candidate/pins, changed paths, ADR coverage, tests and deferred boundaries; update roadmap/TZ/docs, commit/push/readback. Owner Acceptance PENDING AT SPRINT LEVEL; published technical PASS authorizes next step under batch launch. Mandatory failure after focused correction stops dependent work; publish honest findings; no skipped mandatory AC counted as PASS. No separate independent review or repeated full suite; no next sprint, tag or release.

## Deliverables and step exit
Explicit manifest diff/provision/migration manager, immutable plans/approval with generation binding, atomic ledger and bounded transform/re-encryption workflow, actual compatibility/rollback/recovery tests and docs.

Report: `docs/reports/EDB-CORE-007.md` (created by executor, not a pre-existing report). Step technical PASS requires applicable mandatory AC and confirmed publication; not release or independent Owner Acceptance. Preserve historical reports; later regressions recorded in QA/sprint report.

2027-01-02: [complete execution report](../reports/EDB-CORE-007.md), exact validated source `4c0ca6fdc0a72bb926f2f0701517b05664af48ba`, published/readback. Next CORE008 within authorized Sprint02.
