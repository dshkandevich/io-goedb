# EDB-CORE-003 — Resource Budgets, WAL & Maintenance (Sprint 01 / step 01.3)

Date: 2026-12-31. Status: **PASS AFTER R1 / OWNER ACCEPTED AT SPRINT LEVEL / CLOSED**. Parent batch: [EDB-SPRINT-001](EDB-SPRINT-001.md). This is an execution specification; accepted ADR remain authoritative. Exact Go API signatures may be selected within their contracts; document decisions and avoid public stability claim.

## Goal and prerequisite
Prerequisite CORE-002 published technical PASS. Turn retained persistent engine and admission primitives into bounded, inspectable operations; preserve WAL/FULL and all public transaction contracts.

## Normative references
[Foundation §24](../architecture/EDB-FOUNDATION-DESIGN.md), ADR-070–078, 101, 123, 147–150, 198, 213; [ADR Register](../architecture/ADR-REGISTER.md).

## Implementation boundary
Validated programmatic resource options and measured/explicit profile parameters, bounded checkpoints, disk-pressure handling, safe diagnostics, explicit Quick/Full verification and supported maintenance (no automatic destructive repair). Full VACUUM and incremental vacuum only if prerequisites can actually be met; full artifact/verified backup and index rebuild/migration belong CORE-006/007; fail closed for absent prerequisites, no fake supported result. No production benchmark tournament, hard RSS claim, power-loss claim, physical disk fill, root privileges, RAM-only or dynamic durability downgrade.

## Checkpoints and acceptance criteria

### G0 — Resource configuration & accounting

| ID | Required acceptance evidence |
| --- | --- |
| C003-AC-01 | Validated bounded pool/cache/busy/deadline/record/batch/result limits, explicit profile options with documented actual selected defaults as engineering choices, not measured SLA. |
| C003-AC-02 | Effective WAL/FULL, foreign keys, query-only roles, mmap/temp/cache and auto-checkpoint settings verified for fresh and reused connections; no global umask/GOMEMLIMIT/runtime overrides. |
| C003-AC-03 | Account per connection + scheduler/maintenance/backup workspace estimate, independent DBs, no mandatory RAM copy; separate estimated SQLite cache from RSS and OS page cache. |
| C003-AC-04 | Conflicting/unsafe/out-of-range profile rejected; context-aware admission, bounded queue policy and observable writer wait/read age; no silent degradation or unbounded extra resources. |

### G1 — WAL and checkpoint coordination

| ID | Required acceptance evidence |
| --- | --- |
| C003-AC-05 | Single per-DB coordinated maintenance/admission, native auto-checkpoint verified or explicitly qualified managed policy; never disable both, no overlapping incompatible work. |
| C003-AC-06 | Typed PASSIVE and explicit bounded FULL/RESTART/TRUNCATE with correct busy/progress/deferred semantics; no active Tx bypass, waits bounded, no manual WAL/SHM unlink. |
| C003-AC-07 | Actual controlled long reader/writer overlap demonstrates partial checkpoint/backlog, safe admission and progress after reader release; committed snapshot and data intact. |
| C003-AC-08 | Stats distinguish physical WAL bytes/logical frames/backlog, checkpoint result/time, writer wait and oldest read, no heavy checkpoint on every stats call; WAL size target not hard cap. |

### G2 — Disk and fault policy

| ID | Required acceptance evidence |
| --- | --- |
| C003-AC-09 | Main DB max_page_count checked with actual engine value, cannot lower under existing pages; distinct disk free/reserve/WAL/temp targets and configurable bounded growth admission, not whole-disk quota. |
| C003-AC-10 | Normal/warning/critical states from safe metrics; restrict risky new growth work but preserve safe reads/maintenance where possible, no automatic cleanup of live data or weaker durability. |
| C003-AC-11 | Deterministic disposable bounded page-limit StorageFull scenario or approved scoped fault seam; correct error/outcome/health, unchanged acknowledged data, no actual host exhaustion. |
| C003-AC-12 | Map typed IO/corruption/closed/cancel/unknown outcomes and resource accounting on restart/failure; fail closed without reset, no automatic replay. Actual local FS evidence with temp test only, hardware/power/ENOSPC injection deferred QA. |

### G3 — Integrity & controlled maintenance

| ID | Required acceptance evidence |
| --- | --- |
| C003-AC-13 | Typed bounded Stats/Health/Inspect and Quick/Full explicit verification with stated snapshot and scope; Quick limited native/catalog checks, Full checks actual records. |
| C003-AC-14 | Verify applicable physical SQLite integrity, catalog and actual tables/indices, envelope UUIDv7/metadata, descriptor/codec/validator, canonical payload and native index agreement; each check PASS/FAIL/NOT_CHECKED with safe details. |
| C003-AC-15 | Corrupt/drift synthetic fixture negative verification, no repair or mutation by verification (runtime sidecars allowed under ownership); unsupported key/TTL checks not reported PASS; 004 adds TTL, 005+ protection. |
| C003-AC-16 | Explicit optimize/maintenance preflight where available, ownership/exclusive admission for incompatible work; reuse freelist, no auto VACUUM or emergency compaction; unsupported modes or missing verified backup prerequisites fail explicitly. |

### G4 — Lifecycle & step closure

| ID | Required acceptance evidence |
| --- | --- |
| C003-AC-17 | Bounded scheduler lifecycle, admission withdrawal/drain/cancel before connection and owner lock release; no worker leak or detached callbacks; timeout/BUSY preserves safety and documented retry. |
| C003-AC-18 | Controlled independent DBs and concurrent read/write/maintenance, pressure resolution, restart and safe cancellation tests; deterministic gates, no long soak. |
| C003-AC-19 | Document actual supported options, stats meanings, limits, FS native evidence, integrity/maintenance prerequisites and deferred operations; update developer examples. |
| C003-AC-20 | Targeted changed-scope Go tests/graph/build; retain FDN and Core regressions for final sprint full run; publish step report, 20 AC and evidence without extra independent review. |

**Total: 5 checkpoints, 20 AC.**

## Execution and evidence
- Execute only after explicit launch of [EDB-SPRINT-001](EDB-SPRINT-001.md); its batch approval covers all four steps in order, not another sprint. Read AGENTS.md, current roadmap, applicable ADR and previous step report. Use pinned Go 1.27.5, ncruces v0.39.1, go-ioerrors v0.1.1 and existing module path; changes require owner decision. No external service, VM, real data or new dependency without scope.
- At each checkpoint: focused deterministic checks for changed scope, format/diff, relevant AC evidence, atomic commit/push/readback. Do not rerun full suite/race or independent reviewer per checkpoint/step; run targeted race only when changed concurrency requires it. No fake/mock success for actual required behavior. Reuse normal persistent regression tests; no duplicate harness. Report actual command, exit result, fixture/expected/observed, limitations and SHA; no secrets or raw artifacts in Git.
- At step exit: write the specified step report, map EVERY assigned AC, give technical status, outstanding dependencies, exact pins, tests, changed paths, ADR coverage and previous checkpoint SHAs; update step/sprint status in roadmap and linked docs, commit/push/readback. No separate Owner Acceptance; PENDING AT SPRINT LEVEL. Mandatory failure after focused correction stops dependent work; publish honest findings; no skipped mandatory AC counted as PASS. Successful published step permits next step under batch launch. Final cumulative regression/reviewer only in sprint final gate. No next sprint launch.

## Deliverables and step exit
Typed resource/maintenance/stat/health APIs, bounded coordinator and tests (native modes/limits and diagnostic integrity), docs. No new scheduler dependency.

Report: `docs/reports/EDB-CORE-003.md` (to be created by executor, not a pre-existing report). Step exit only after all mandatory AC and publication; technical PASS is not owner acceptance or release. Preserve previous reports; any later regression findings belong to sprint report or authorized correction, not silent historical rewrite.

Owner launched Sprint 01; predecessor published PASS at `ed3a6bc`. [Evidence](../reports/EDB-CORE-003.md).

Current cumulative status (R1 2027-01-02): **PASS AFTER R1 / OWNER ACCEPTED AT SPRINT LEVEL / CLOSED**. Historical step report and original Sprint01 FAIL remain unchanged. [R1 report](../reports/EDB-SPRINT-001-R1.md) closes R-01–04, nine reopened AC and all8 current S01 AC on source80030c14d135359d5eac0d339f6ab3e445acf563 with single corrective reviewer PASS. [Owner acceptance](EDB-SPRINT-001.md#10-owner-acceptance) granted 2027-01-02. Sprint02 separately authorized; no further work on this step.
