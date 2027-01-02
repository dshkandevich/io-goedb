# EDB-QA-002 — Failure, Recovery & Security Boundary QA (Sprint 02 / step 02.6)

Date: 2026-12-31. Status: **BLOCKED / NOT_STARTED — CORE-008 B-008-01**. Parent batch: [EDB-SPRINT-002](EDB-SPRINT-002.md). This is an execution specification; accepted ADR remain authoritative. Exact API signatures may be selected within their contracts; document design choices and avoid public stability or production readiness claims.

## Goal and prerequisite
Prerequisite QA-001 technical PASS with report. Verify actual P0 behavior under controlled failure and recovery, emphasizing native storage/cutover, migration, protected fields, key usage and explicit no-reset/unknown outcomes. This is the second distinct portion of final Sprint 02 verification, not a repeated full functional suite.

## Normative references
[Foundation §§22–28](../architecture/EDB-FOUNDATION-DESIGN.md), ADR-050–078, 090–119, 141–150, 153–159, 165, 187, 198, [ADR-216](../architecture/ADR-216-217.md); CORE-005–007 and QA-001 evidence.

## Implementation boundary
Use owned local native filesystem disposable fixtures, real controlled child process SIGKILL where applicable, deterministic phase synchronization and bounded fault seams for precise storage/commit/publication uncertainty. No physical power loss, real shared disk exhaustion, hostile UID/root, production secret/data or external VM. Do not equate simulated fault branch with actual device crash; record which physical/native behavior observed vs injected. No P1/shadow generation/resumable salvage or release qualification. No repeated independent reviewer. Stop on mandatory safety failure.

## Checkpoints and acceptance criteria

### G0 — Failure matrix preflight / original data preservation

| ID | Required acceptance evidence |
| --- | --- |
| Q002-AC-01 | Pin QA-001 verified candidate SHA, exact native FS/arch/driver/config, owned temp roots, independent expected images/row oracle and hashes where appropriate; map failure stages to explicit safety invariants and fixture cleanup. |
| Q002-AC-02 | Actual pre/post acknowledged commit process-crash/reopen preserves committed markers and rejects uncommitted; kernel owner lock releases only after process exit, stable lock retained, no automatic reset. |
| Q002-AC-03 | Bound storage limits/cancel/drain/long reader or scoped IO failure: typed StorageFull/IO/Unknown, no silent durability downgrade or live deletion; committed source unchanged, recovery after resolved safe pressure. |
| Q002-AC-04 | Negative invalid/corrupt/missing/incompatible DB/catalog/index/sidecar cases fail closed without repair/overwrite; explicit unavailable/quarantine retains evidence; ordinary valid WAL recovery distinguished. |

### G1 — Backup publication and restore cutover fault matrix

| ID | Required acceptance evidence |
| --- | --- |
| Q002-AC-05 | Real concurrent capture with active writer and deterministic expected snapshot, artifact trust/manifest/digest/required key failures; no complete state before verification or source mutation. |
| Q002-AC-06 | Failure/cancellation during staging/write/verify/sync and ambiguous publish boundary using actual owned files and controlled fault seam; distinguish absent/incomplete vs published-unknown, reconcile exact BackupID, no blind overwrite/delete. |
| Q002-AC-07 | Controlled offline replacement with stable lock and retained prior evidence: test actual child process termination/restart at relevant durable cutover phases before/after staging/marker/publication and activation; record exact phases, real observed paths/identity and verified state. |
| Q002-AC-08 | Every cutover failure opens only verified intended generation when safe or remains unavailable for explicit recovery; no mixing main/WAL, loser still fenced, no lock unlink/guess/automatic fallback; old evidence/backup preserved. |
| Q002-AC-09 | Successful restored same identity fresh generation denies old CAS/cursor/handles and stale resource observation; preserved absolute TTL, required caller reconciliation and clock trust, source writer fencing and key budget external. |
| Q002-AC-10 | Logical import malformed/truncated/duplicate/wrong schema/codec/protected redacted or clone mismatch mid-stream never partially publishes Ready; cleanup only owned staging. |

### G2 — Migration and approval recovery

| ID | Required acceptance evidence |
| --- | --- |
| Q002-AC-11 | ADR-216 stale immutable plan/approval against same ID/fingerprints after fresh generation restore rejects before backup/apply; new plan+approval required, ordinary data drift within generation repeats bounded preflight. |
| Q002-AC-12 | Wrong/unverified/non-exact source artifact, changed fingerprints/approval scope, disappeared key or insufficient workspace blocks before mutation; no implicit downgrade/provision or mixed active schema. |
| Q002-AC-13 | Actual controlled migration failure/child crash before and after logical atomic commit; authoritative records/index/catalog/ledger reconcile as all old or all confirmed target per step, no partial schema/ledger or guessed repeat. |
| Q002-AC-14 | Unknown commit fault seam records outcome without callback replay and verifies reconciliation from ledger/current state, preserve prior backup; repeated plan with changed fingerprint rejected. |
| Q002-AC-15 | Invalid transform/unique conflict/immutable policy/expired/codec failure and re-encryption interruption roll back applicable atomic step, preserve logical metadata and stale revision guards. |

### G3 — Security/key lifecycle and protected recovery

| ID | Required acceptance evidence |
| --- | --- |
| Q002-AC-16 | Wrong key/version/tag/AAD/tampered ciphertext, cross-context copy, invalid/expired/revoked snapshot and missing historical key across normal access/verification/restore/clone: typed fail-closed, no plaintext/zero success or readiness. |
| Q002-AC-17 | External reservation/usage accounting not reset by rollback, unknown, child restart or database restore; exhausted budget rejects; no nonce reuse or accidental writer policy downgrade across independent copies. |
| Q002-AC-18 | Bounded offline re-encryption and retirement evidence: current live/expired plus retained backup/export requirements, old artifact restore with permitted historical key succeeds, unauthorized/missing key fails; no auto key destruction. |
| Q002-AC-19 | Sensitive marker/key material not visible in tested ordinary API/JSON/log/metrics/report/main/WAL/staging redacted export; recovery ciphertext and clone reseal safe; classify unsupported hostile process/memory/power threats honestly. |
| Q002-AC-20 | TTL clock backward/forward uncertainty and restored expired/consumed record behavior: strict policy fails closed, no silent revive/cleanup, app recovery reconciliation required; no revocation/exactly-once guarantee. |

### G4 — Failure evidence, regression impact and step exit

| ID | Required acceptance evidence |
| --- | --- |
| Q002-AC-21 | Map all actual mandatory recovery/safety scenarios to ADR and explicit failure outcome, preserve previous attempts and current candidate SHA; differentiate real process failures from injected phase faults, QA-003 target qualification limitations. |
| Q002-AC-22 | If source changed after QA-001, run affected regressions including race/build when applicable and invalidate/re-establish cumulative candidate evidence when necessary; no full suite rerun absent invalidated evidence. |
| Q002-AC-23 | Restore/close and cleanup only task-owned fixtures, verify no active child/lock/retained source modified; publish all AC and independent recovery matrices/commands, no raw DB/log/secrets tracked. |
| Q002-AC-24 | Technical PASS only if all mandatory invariants satisfied; otherwise FAIL/PARTIAL/BLOCKED with exact findings and no Sprint 03 launch. Hand off to parent final cumulative review gate S-G1. |

**Total: 5 checkpoints, 24 AC.**

## Execution and evidence
- Execute only after explicit launch of [EDB-SPRINT-002](EDB-SPRINT-002.md) and accepted Sprint 01. The launch covers six ordered steps, not Sprint 03. Read synchronized AGENTS.md, applicable ADR, current Sprint 01 acceptance and previous step report/actual source. Retain accepted root module, pins and engine; changes require owner decision. No production service/data, VM provisioning, privilege or unapproved network/host changes. Qualified existing published IOFabric packages may be resolved through normal authorized module access for CORE-008 only; no upstream edits.
- At each checkpoint: focused deterministic positive/negative checks, changed-scope compile/format/diff, relevant AC evidence, atomic commit/push/readback for logical changes. No repeated broad regression or reviewer per step; QA-001/002 perform distinct required final sprint verification; targeted race where changed concurrency warrants. Use retained tests/synthetic owned temp dirs, safe bounded fault seams and explicit timeouts; no fake PASS, no destructive tests on shared/retained storage. Record actual commands/exit, test identifiers, observed vs expected, limitations and SHA; never secrets or large artifacts in Git.
- At step exit: publish separate report with EVERY assigned AC, checkpoints, technical status, prerequisite/prior commit, exact candidate/pins, changed paths, ADR coverage, tests and deferred boundaries; update roadmap/TZ/docs, commit/push/readback. Owner Acceptance PENDING AT SPRINT LEVEL; published technical PASS authorizes next step under batch launch. Mandatory failure after focused correction stops dependent work; publish honest findings; no skipped mandatory AC counted as PASS. No separate independent review or repeated full suite; no next sprint, tag or release.

## Deliverables and step exit
Persistent targeted failure/recovery tests, deterministic child crash and bounded fault evidence, exact backup/cutover/migration/key/TTL safety matrix and step report.

Report: `docs/reports/EDB-QA-002.md` (created by executor, not a pre-existing report). Step technical PASS requires applicable mandatory AC and confirmed publication; not release or independent Owner Acceptance. Preserve historical reports; later regressions recorded in QA/sprint report.

Execution handoff 2027-01-02: prerequisite unmet; all five checkpoints and 24 AC NOT_RUN. [Blocked report](../reports/EDB-QA-002.md). No QA execution or reviewer. Owner Acceptance PENDING; resume requires resolution of CORE-008 B-008-01.
