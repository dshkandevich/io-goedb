# EDB-SPRINT-001 — Database Core & Storage

Date: 2026-12-31. Status: **PASS AFTER R1 / OWNER ACCEPTED / CLOSED**. Parent batch for existing CORE-001–004; no new functional stage or ADR. Scope approved by owner as the delivery organization; execution begins only on separate owner launch of this entire TZ. FDN-001 PASS / OWNER ACCEPTED; accepted implementation commit `a354e734644b6d49ef373bad8285d31761acbe30`, acceptance commit `401b8fa7b94de97a4cfdd3c5378bf8f1aedc503c`. Read current main, not a stale baseline. [FDN acceptance](EDB-FDN-001.md#5-owner-acceptance); [roadmap](../ROADMAP.md); [AGENTS.md](../../AGENTS.md); [Foundation](../architecture/EDB-FOUNDATION-DESIGN.md); [ADR register](../architecture/ADR-REGISTER.md).

## 1. Goal

Deliver a reusable public embedded document DB with explicit owned lifecycle, typed catalog/schema/manifest/codecs, CRUD, native indexes/query, CAS/Tx/Batch/GetOrCreate, bounded resources/maintenance/health/integrity and absolute TTL/cleanup/Consume. Retain the single ncruces engine, WAL/FULL, strict UUIDv7 identities, root go-ioerrors-only mandatory IOFabric dependency and one authoritative mutation path. This is an experimental DEV-capable subset, not production release or complete P0. No module migration, new dependencies or pin changes without owner decision. No separate PoC, benchmark tournament or FDN rewrite.

## 2. Ordered implementation steps

| Step | Specification (normative execution TZ) | Checkpoints | AC | Required separate report (created during execution) |
| --- | --- | --- | --- | --- |
| 01.1 | [EDB-CORE-001 — Document Core, Schema & Bootstrap](EDB-CORE-001.md) | G0–G4 | 24 | `docs/reports/EDB-CORE-001.md` |
| 01.2 | [EDB-CORE-002 — Indexes, Query & Transactions](EDB-CORE-002.md) | G0–G4 | 27 | `docs/reports/EDB-CORE-002.md` |
| 01.3 | [EDB-CORE-003 — Resource Budgets, WAL & Maintenance](EDB-CORE-003.md) | G0–G4 | 20 | `docs/reports/EDB-CORE-003.md` |
| 01.4 | [EDB-CORE-004 — TTL, Expiry & Atomic Consume](EDB-CORE-004.md) | G0–G4 | 24 | `docs/reports/EDB-CORE-004.md` |

20 implementation checkpoints / 95 step AC; one final sprint gate S-G1 / 8 sprint AC. Total 21 technical checkpoints / 103 AC (not 103 separate test runs). A single test may support several AC with explicit mapping. Checkpoint IDs scoped by CORE ID. Status per step maintained in roadmap and step TZ/report; no duplicate tracker. All four steps execute strictly sequentially once batch launch approved. Each step reads its predecessor report and actual source; continue from current main, not forked prototypes. A step is technically PASS only when all mandatory assigned AC met and report published. No separate owner approval between steps.

## 3. Execution protocol (token-efficient batch)

1. Git preflight per AGENTS: check repo, branch main, clean or preserved unrelated changes, remote, HEAD, fast-forward only; read synchronized specifications, applicable ADR and retained FDN engine and tests. Record starting SHA in first step report. Check owner launch for this batch. Do not start from planning status alone.
2. Within each step follow its own TZ G0–G4. Implement a coherent slice, focused deterministic positive/negative checks, build changed packages and document evidence; repeat only necessary checks after a local fix. Keep tests in normal regression suite. Each completed checkpoint with changes gets atomic commit/push/readback; no empty commits. No full Go suite, complete race suite, all-target cross-build matrix, cumulative architecture reviewer or benchmark after each checkpoint or step. A focused race test is appropriate when changed concurrency requires it. Required actual behavior/AC never replaced by a superficial static assertion.
3. At each step exit write its separate report, update roadmap and step status/documentation, confirm scoped diff, publish and read back. Report PASS → next authorized step without asking owner. Record step Owner Acceptance as PENDING AT SPRINT LEVEL (not independently accepted). If real required AC fails after bounded diagnosis/fix, record FAIL/PARTIAL/BLOCKED, publish safe evidence and stop dependent steps; no automatic reduction of AC or endless retries. Independent work only if genuinely safe and explicitly within current step; no jumping past failed prerequisites.
4. After 01.4 report, run S-G1 exactly as below. One full regression matrix and one independent cumulative risk review for the entire four-step batch, not per step. The reviewer must inspect the cumulative candidate from starting SHA through final source candidate against ADR/TZ and all four reports; do not generate redundant reviews. If reviewer unavailable record BLOCKED; if unresolved mandatory finding/FAIL, STOP and return concrete finding, evidence, impact and minimal correction for a separate follow-up; no automated correction/re-review loop. Ordinary targeted fixes before reviewer are allowed; rerun affected checks after source change. No source changes after reviewed candidate if claiming reviewer PASS; docs-only final report/status commit identified separately.
5. Owner Acceptance pending at final handoff. No EDB-SPRINT-002/CORE-005 start. No tags, releases, deployment or CI/CD, no actual product data or external infrastructure. Use owned synthetic local fixtures and bounded tests; no root/VM/physical power or host resource changes. No FDN rerun as separate task; retained FDN tests participate in normal final regression.

## 4. Every step report (mandatory)

Each of the four reports must contain: task ID, step/technical result, PENDING AT SPRINT LEVEL, actual start/end candidate SHA (containing commit is reported after push; never invent self-referential SHA), dependency/prerequisite result, per-checkpoint chronology with commands/exit/result/duration as useful, full step AC matrix with direct evidence/test identifier, changed APIs/files, ADR mapping, pins/architecture, failed attempts and focused fixes, explicit deferred scope, current blockers and next permitted action. Record synthetic evidence compactly; large traces/DBs outside Git with checksum/path if needed. No secrets or raw sensitive payloads. Publication/readback must be confirmed in next report or final handoff. At step completion report + roadmap/TZ status updated and published; previous report preserved (later regression findings in sprint report). On FAIL/PARTIAL/BLOCKED still publish honest report if access permits; otherwise report local SHA and publication blocker. No pre-created empty reports and no separate reviewer reports for each step.

## 5. Final sprint gate S-G1 — only once after four technical PASS reports

| ID | Acceptance criterion |
| --- | --- |
| S01-AC-01 | All four step reports present with 95 unique AC, 20 checkpoints, actual evidence and technical PASS; no mandatory skip or unsupported capability activated. Verify earlier report publication, current status and boundaries. |
| S01-AC-02 | Final candidate normal persistent regression (FDN + CORE-001–004): `GOTOOLCHAIN=go1.27.5 GOWORK=off CGO_ENABLED=0 go test ./... -count=1` with bounded timeouts, including native local disk fixtures; focused end-to-end typed Create/manifest/CRUD/query/CAS/Tx/TTL/maintenance/Close/reopen verifies composition without recreating prior tests. |
| S01-AC-03 | Final race on supported native toolchain (CGO allowed only as instrumentation), vet, mod verify, gofmt and clean diff; exact pins and actual runtime SQLite version/source ID, root package graph sole SQLite ncruces & go-ioerrors-only mandatory IOFabric SDK, no permanent replace/workspace. |
| S01-AC-04 | CGO-free build and test-binary compilation Linux amd64/arm64; actual native amd64 evidence; native arm64 if provided without provisioning, otherwise explicit NOT_RUN per FDN accepted limitation and mandatory QA-003; no cross-build-as-runtime or release claim. |
| S01-AC-05 | Cumulative contract/evidence check: versioned format/manifest/catalog physical agreement, UUIDv7/ownership, schema+codec validation, shared mutation guard, index/query oracle and CAS/Tx poison/outcomes, WAL+limits, TTL visibility/clock/reuse/cleanup; security/backup/migration/adapters and P1 still deferred. No raw public SQL, hidden migration/scheduler or durability waiver. |
| S01-AC-06 | One independent cumulative risk reviewer across all four steps, final candidate SHA and actual diff, report evidence and dispositions (blockers, high and material mandatory contract findings closed before PASS). No independent reviewer per step, no loops. If not executable or unresolved mandatory finding, status BLOCKED/FAIL and stop for owner. |
| S01-AC-07 | Developer/user GoDoc and reproducible minimal examples reflect implemented APIs, defaults, errors, lifecycle/clock/maintenance limits; README/roadmap/AGENTS and all four step statuses consistent; accepted ADR unchanged unless owner separately approved. No secrets/raw artifacts in tracked tree; no speculative scaffolding. |
| S01-AC-08 | Publish cumulative report `docs/reports/EDB-SPRINT-001.md` with 8 AC + links to four full matrices and immutable reviewed candidate SHA, testing/reviewer dispositions, known limitations, entire sprint Git provenance; commit/push main/readback and clean worktree or disclose unrelated preserved edits. Technical result separate from Owner Acceptance PENDING; STOP before CORE-005. |

Use the same normal final test run to satisfy overlapping AC, not duplicate broad suites. Cross-build outputs in owned temp only, clean up. Test timeouts explicit; do not claim native arm64, power-loss, production SLA, release stability or complete P0 beyond evidence. If actual mandatory checks fail, no technical PASS.

## 6. Out of scope and decision gates

Sprint 02: CORE-005 protected/encrypted values, CORE-006 full root Backup/Verify/Restore/Export/Import/Recovery (FDN internal backup not full workflow), CORE-007 provisioning/migration + generation-bound approval, CORE-008 optional IOFabric adapters/testkit integration, then QA-001/002. Sprint 03: QA-003/004 and REL-001 with separate owner release approval before tags. P1 Watch/History/Blind Index/Advanced Key Management/Multikey/RAM-only/resumable migration and deferred CLI/BackupManager/Patch/Singleton/KV/strong refs remain out of Sprint 01. No claim of durable audit/outbox, no external process access or consumer deployment. Unknown/incompatible formats/capabilities fail closed rather than partial supported mode.

## 7. Handoff

Once separately authorized, Codex executes the entire Sprint 01 in order on current main, following all four step TZ and writing four independent implementation reports plus one sprint report. No per-step owner acceptance; stop only at real blocker or at final sprint gate for owner. **Historical execution 2026-12-31: Owner launched Sprint01; CORE-001–004 historical self-verified PASS reports published. S-G1 FAIL: four unresolved mandatory findings. Owner Acceptance PENDING.** STOP before Sprint02/Core005.

Execution update 2026-12-31: Owner launched all of Sprint01; all 20 checkpoints and four separate reports published. One final regression matrix PASS; one independent cumulative review FAIL (2 HIGH / 2 MEDIUM mandatory OPEN). No source corrections after review. Earlier launch/progress text is historical. Owner Acceptance PENDING; STOP for separate Owner decision.

Final matrix: 5 PASS / 3 FAIL subject to confirmed publication/readback; [review findings and evidence](../reports/EDB-SPRINT-001.md). No acceptance or next batch launch implied.

## 8. Owner decision 2027-01-02 — R1

Owner authorizes [EDB-SPRINT-001-R1](EDB-SPRINT-001-R1.md) only: G0–G5 / 18 AC, targeted correction R-01–04, one final full regression and one independent corrective-diff review. Original S-G1 FAIL, original five reports and original AC remain unchanged. R1 report reconciles nine reopened step AC and eight S01 AC on corrected candidate. Technical PASS and separate Owner Acceptance required before any next sprint authorization. Sprint02 / CORE-005 NOT STARTED / NOT AUTHORIZED. No automatic R2, FDN/PoC rerun, ADR/pin change or release.


## 9. R1 technical result 2027-01-02

[EDB-SPRINT-001-R1 report](../reports/EDB-SPRINT-001-R1.md): G0–G5 /18 AC TECHNICAL
PASS, four findings CLOSED, nine reopened step AC and all eight current S01 AC PASS
on source80030c14d135359d5eac0d339f6ab3e445acf563. Historical five reports/FAIL unchanged.
One corrective independent reviewer PASS; no further source changes or review loop.
Sprint01/R1 technical handoff had Owner Acceptance PENDING; final decision below.

## 10. Owner acceptance

2027-01-02: Owner accepts EDB-SPRINT-001-R1 (6/6 checkpoints, 18/18 AC, R-01–04 CLOSED, 9/9 reopened AC and 8/8 current S01 AC PASS) and EDB-SPRINT-001 (CORE-001–004) as PASS AFTER R1 / OWNER ACCEPTED / CLOSED. Accepted source `80030c14d135359d5eac0d339f6ab3e445acf563`; final evidence commit `702ef692c919faf66d229fa0f237040a906997c2`. Historical S-G1 FAIL and all six reports remain immutable. Native arm64 NOT_RUN remains an accepted limitation; QA-003 mandatory. No R2, FDN/PoC rerun, release or P1.

2027-01-02: Following Sprint01/R1 Owner Acceptance, Owner explicitly authorizes EDB-SPRINT-002 in its entirety (CORE-005–008, QA-001–002, S-G1; 32 step checkpoints + one final gate / 149 step AC + 8 sprint AC). OWNER AUTHORIZED / NOT STARTED; no execution by this documentation commit. Execute sequentially with existing mandatory AC and reports; no intermediate owner acceptance or extra review loops. STOP after final gate for Owner Acceptance, or on an unresolved mandatory blocker. Sprint03/QA-003, releases/tags and P1 NOT AUTHORIZED.
