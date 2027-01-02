# EDB-QA-002 — BLOCKED / NOT_STARTED

Technical status: **BLOCKED (prerequisite unmet; execution NOT_STARTED)**. Owner Acceptance: **PENDING AT SPRINT LEVEL**. Date: 2027-01-02.

Prerequisite `QA-001` technical PASS is absent. [CORE-008 report](EDB-CORE-008.md) documents **B-008-01 / HIGH / CONFIRMED**: canonical released go-ioresource v0.1.0 cannot losslessly RestoreResource after its own successful generation-changing ReplaceDefinition with present Status. Source/diagnostic commit `8659bf15109e172a01297d322159f045211a0469`. This is the actual stopped source, **not a QA-verified candidate**. No separate QA source candidate or reviewer SHA exists.

Sprint02 launch `1c5d6e4a37fb2d200ad584c29e23b3214a3871dd`; accepted Sprint01/R1 source `80030c14d135359d5eac0d339f6ab3e445acf563`. This is a completed factual blocked-handoff report, not a pre-created empty PASS report. Ordered prerequisite/mandatory-blocker STOP follows Sprint02 §3/§7/§8 and this step execution boundary. No gate was bypassed.

## Checkpoints

| Checkpoint | Scope | Result |
| --- | --- | --- |
| G0 | Failure matrix preflight / original data preservation | NOT_RUN — blocked prerequisite |
| G1 | Backup publication and restore cutover fault matrix | NOT_RUN — blocked prerequisite |
| G2 | Migration and approval recovery | NOT_RUN — blocked prerequisite |
| G3 | Security/key lifecycle and protected recovery | NOT_RUN — blocked prerequisite |
| G4 | Failure evidence, regression impact and step exit | NOT_RUN — blocked prerequisite |

## Full acceptance matrix

| AC | Required scope | Actual result / evidence |
| --- | --- | --- |
| Q002-AC-01 | Pin QA-001 verified candidate SHA, exact native FS/arch/driver/config, owned temp roots, independent expected images/row oracle and hashes where appropriate; map failure stages to explicit safety invariants and fixture cleanup. | NOT_RUN — blocked prerequisite B-008-01; no PASS claim. |
| Q002-AC-02 | Actual pre/post acknowledged commit process-crash/reopen preserves committed markers and rejects uncommitted; kernel owner lock releases only after process exit, stable lock retained, no automatic reset. | NOT_RUN — blocked prerequisite B-008-01; no PASS claim. |
| Q002-AC-03 | Bound storage limits/cancel/drain/long reader or scoped IO failure: typed StorageFull/IO/Unknown, no silent durability downgrade or live deletion; committed source unchanged, recovery after resolved safe pressure. | NOT_RUN — blocked prerequisite B-008-01; no PASS claim. |
| Q002-AC-04 | Negative invalid/corrupt/missing/incompatible DB/catalog/index/sidecar cases fail closed without repair/overwrite; explicit unavailable/quarantine retains evidence; ordinary valid WAL recovery distinguished. | NOT_RUN — blocked prerequisite B-008-01; no PASS claim. |
| Q002-AC-05 | Real concurrent capture with active writer and deterministic expected snapshot, artifact trust/manifest/digest/required key failures; no complete state before verification or source mutation. | NOT_RUN — blocked prerequisite B-008-01; no PASS claim. |
| Q002-AC-06 | Failure/cancellation during staging/write/verify/sync and ambiguous publish boundary using actual owned files and controlled fault seam; distinguish absent/incomplete vs published-unknown, reconcile exact BackupID, no blind overwrite/delete. | NOT_RUN — blocked prerequisite B-008-01; no PASS claim. |
| Q002-AC-07 | Controlled offline replacement with stable lock and retained prior evidence: test actual child process termination/restart at relevant durable cutover phases before/after staging/marker/publication and activation; record exact phases, real observed paths/identity and verified state. | NOT_RUN — blocked prerequisite B-008-01; no PASS claim. |
| Q002-AC-08 | Every cutover failure opens only verified intended generation when safe or remains unavailable for explicit recovery; no mixing main/WAL, loser still fenced, no lock unlink/guess/automatic fallback; old evidence/backup preserved. | NOT_RUN — blocked prerequisite B-008-01; no PASS claim. |
| Q002-AC-09 | Successful restored same identity fresh generation denies old CAS/cursor/handles and stale resource observation; preserved absolute TTL, required caller reconciliation and clock trust, source writer fencing and key budget external. | NOT_RUN — blocked prerequisite B-008-01; no PASS claim. |
| Q002-AC-10 | Logical import malformed/truncated/duplicate/wrong schema/codec/protected redacted or clone mismatch mid-stream never partially publishes Ready; cleanup only owned staging. | NOT_RUN — blocked prerequisite B-008-01; no PASS claim. |
| Q002-AC-11 | ADR-216 stale immutable plan/approval against same ID/fingerprints after fresh generation restore rejects before backup/apply; new plan+approval required, ordinary data drift within generation repeats bounded preflight. | NOT_RUN — blocked prerequisite B-008-01; no PASS claim. |
| Q002-AC-12 | Wrong/unverified/non-exact source artifact, changed fingerprints/approval scope, disappeared key or insufficient workspace blocks before mutation; no implicit downgrade/provision or mixed active schema. | NOT_RUN — blocked prerequisite B-008-01; no PASS claim. |
| Q002-AC-13 | Actual controlled migration failure/child crash before and after logical atomic commit; authoritative records/index/catalog/ledger reconcile as all old or all confirmed target per step, no partial schema/ledger or guessed repeat. | NOT_RUN — blocked prerequisite B-008-01; no PASS claim. |
| Q002-AC-14 | Unknown commit fault seam records outcome without callback replay and verifies reconciliation from ledger/current state, preserve prior backup; repeated plan with changed fingerprint rejected. | NOT_RUN — blocked prerequisite B-008-01; no PASS claim. |
| Q002-AC-15 | Invalid transform/unique conflict/immutable policy/expired/codec failure and re-encryption interruption roll back applicable atomic step, preserve logical metadata and stale revision guards. | NOT_RUN — blocked prerequisite B-008-01; no PASS claim. |
| Q002-AC-16 | Wrong key/version/tag/AAD/tampered ciphertext, cross-context copy, invalid/expired/revoked snapshot and missing historical key across normal access/verification/restore/clone: typed fail-closed, no plaintext/zero success or readiness. | NOT_RUN — blocked prerequisite B-008-01; no PASS claim. |
| Q002-AC-17 | External reservation/usage accounting not reset by rollback, unknown, child restart or database restore; exhausted budget rejects; no nonce reuse or accidental writer policy downgrade across independent copies. | NOT_RUN — blocked prerequisite B-008-01; no PASS claim. |
| Q002-AC-18 | Bounded offline re-encryption and retirement evidence: current live/expired plus retained backup/export requirements, old artifact restore with permitted historical key succeeds, unauthorized/missing key fails; no auto key destruction. | NOT_RUN — blocked prerequisite B-008-01; no PASS claim. |
| Q002-AC-19 | Sensitive marker/key material not visible in tested ordinary API/JSON/log/metrics/report/main/WAL/staging redacted export; recovery ciphertext and clone reseal safe; classify unsupported hostile process/memory/power threats honestly. | NOT_RUN — blocked prerequisite B-008-01; no PASS claim. |
| Q002-AC-20 | TTL clock backward/forward uncertainty and restored expired/consumed record behavior: strict policy fails closed, no silent revive/cleanup, app recovery reconciliation required; no revocation/exactly-once guarantee. | NOT_RUN — blocked prerequisite B-008-01; no PASS claim. |
| Q002-AC-21 | Map all actual mandatory recovery/safety scenarios to ADR and explicit failure outcome, preserve previous attempts and current candidate SHA; differentiate real process failures from injected phase faults, QA-003 target qualification limitations. | NOT_RUN — blocked prerequisite B-008-01; no PASS claim. |
| Q002-AC-22 | If source changed after QA-001, run affected regressions including race/build when applicable and invalidate/re-establish cumulative candidate evidence when necessary; no full suite rerun absent invalidated evidence. | NOT_RUN — blocked prerequisite B-008-01; no PASS claim. |
| Q002-AC-23 | Restore/close and cleanup only task-owned fixtures, verify no active child/lock/retained source modified; publish all AC and independent recovery matrices/commands, no raw DB/log/secrets tracked. | NOT_RUN — blocked prerequisite B-008-01; no PASS claim. |
| Q002-AC-24 | Technical PASS only if all mandatory invariants satisfied; otherwise FAIL/PARTIAL/BLOCKED with exact findings and no Sprint 03 launch. Hand off to parent final cumulative review gate S-G1. | NOT_RUN — blocked prerequisite B-008-01; no PASS claim. |

**0/24 executed AC PASS.** All mandatory criteria remain open; preparing this blocked report does not satisfy the execution/technical-PASS criteria.

## Commands, failures and evidence

No EDB-QA-002 runtime commands were run: full normal regression, cumulative race/vet/mod verification, cross-build/test binaries and QA source conformance were **NOT_RUN** here. QA-002 child SIGKILL/fault/recovery/security campaign likewise **NOT_RUN**. Earlier CORE focused tests and earlier accepted FDN/Sprint01 reports are historical scoped evidence, not substitutes for this unexecuted gate. Actual B-008-01 public-API diagnostic commands/results, exact qualified SDK checksum/source and limits are in CORE-008 report. No process crash or physical power-loss qualification is claimed.

No QA implementation, source correction, release, tag, PoC, Foundation requalification, upstream edit, pin/architecture change, host/network provisioning or production access. No independent reviewer was run; prescribed single cumulative reviewer belongs after QA-002 PASS and is **NOT_RUN / blocked**, not silently waived. Native arm64 remains future mandatory QA-003; no cross-build-as-runtime claim. QA-004/REL-001 release/security/license/cold-consumer gates remain pending.

## Provenance and next action

Starting/observed source HEAD `8659bf15109e172a01297d322159f045211a0469` on main, confirmed origin/main and remote byte readback at CORE-008 G3. This report is a docs-only closure on that source; its own publication commit is recorded by Git/final handoff, never fabricated inside its bytes. Root module pins and accepted historical reports unchanged. See [cumulative report](EDB-SPRINT-002.md) for all checkpoint SHAs and 157-AC accounting.

Resume only after Owner resolves B-008-01 through separate upstream contract/release/approved exact pin and authorizes continuation at CORE-008 G3. Then complete CORE-008 G4 and technical exit before QA-001; QA-002 only after QA-001 PASS. **No automatic corrective stage or next sprint. SPRINT-003 / QA-003 NOT_STARTED / NOT_AUTHORIZED. STOP.**
