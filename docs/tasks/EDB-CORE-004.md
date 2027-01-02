# EDB-CORE-004 — TTL, Expiry & Atomic Consume (Sprint 01 / step 01.4)

Date: 2026-12-31. Status: **PASS AFTER R1 / OWNER ACCEPTED AT SPRINT LEVEL / CLOSED**. Parent batch: [EDB-SPRINT-001](EDB-SPRINT-001.md). This is an execution specification; accepted ADR remain authoritative. Exact Go API signatures may be selected within their contracts; document decisions and avoid public stability claim.

## Goal and prerequisite
Prerequisite CORE-003 published technical PASS. Integrate absolute expiry, visibility/clock, transactional reuse and bounded cleanup into the SAME catalog/query/mutation/admission architecture; no side TTL engine.

## Normative references
[Foundation §23](../architecture/EDB-FOUNDATION-DESIGN.md), ADR-021, 031/035, 043/046, 050–069, 153–159, 179–188, 198, 207; [ADR Register](../architecture/ADR-REGISTER.md).

## Implementation boundary
Optional/Required/Disabled TTL policy, absolute nullable UTC expiry, trusted clock with conservative fail-closed uncertainty, explicit Touch/Set/Clear and Consume, all query paths visibility, one bounded cleanup lifecycle. Integrate existing unique/cursor/CAS/Tx/observer/integrity. No implicit sliding, TTL-based external resource revocation or exactly-once effect, no history/Watch/audit engine, no independent timer per record, no recovery activation/restore generation changes (CORE-006), no application secret policy implementation.

## Checkpoints and acceptance criteria

### G0 — Descriptor, clock & absolute deadlines

| ID | Required acceptance evidence |
| --- | --- |
| C004-AC-01 | Persist versioned TTL collection policies Optional/Required/Disabled, explicit default and opt-in limits; compatibility validated, unsupported existing policy changes rejected (migration later). |
| C004-AC-02 | Mutually exclusive TTL/absolute/no-expiry options, validate already-expired/overflow/range/min/max/lifetime; default only new insertion, relative time calculated after writer admission. |
| C004-AC-03 | Store absolute UTC microseconds with exact precision policy and indexed nullable expiry; no duration reset, no default on read/replace/reopen; CreatedAt preserved for existing mutation. |
| C004-AC-04 | Injectable clock and bounded nondecreasing effective process time/readiness policy; detect backward/forward uncertainty, safe status, no untrusted cleanup; no system clock changes in tests. |
| C004-AC-05 | Strict trusted-time policy denies expiry-sensitive reads/mutations/reuse/cleanup when uncertainty unresolved incl restart; document continuity assumptions and floor/watermark limits, no universal resurrection guarantee. |

### G1 — Visibility, transactions & expiry mutations

| ID | Required acceptance evidence |
| --- | --- |
| C004-AC-06 | One effective time per ordinary read/snapshot: expired row invisible before cleanup on all Get/Exists/GetMany/Find/FindOne/First/Count/Iterate/array and keyset paths, visibility outside Boolean AST. |
| C004-AC-07 | Bounded ReadTx point-in-time semantics documented and tested; strict security normal auth path forbids unsafe historical expiry mode; per-page new time, no implicit validity beyond return. |
| C004-AC-08 | Same admitted writer Tx reads/checks current revision and expiry for normal Replace/Delete/Batch/GetOrCreate and applies effective temporal guard; no stale read resurrection or hidden renewal. |
| C004-AC-09 | Explicit CAS Touch/SetExpiry/ClearExpiry per policy; fresh revision/UpdatedAt on actual expiry change, no silent clamp; existing payload and CreatedAt preserved, no implicit sliding reads. |
| C004-AC-10 | Clock fixture demonstrates before/at/after deadline, false/null, default/override, drift/restart and fresh time under queued writer; conditional guards at stated eligibility point, not promise of commit before deadline. |

### G2 — Expired key reuse & Consume

| ID | Required acceptance evidence |
| --- | --- |
| C004-AC-11 | Guarded create/eligible unique-changing update considers exact expired primary/unique conflicts in same Tx with same collation/presence/partial rules; no deletion of live conflicts. |
| C004-AC-12 | Bounded recheck clock/expiry/revision, remove only truly expired conflicting rows then execute candidate via common executor/native unique final authority; unknown/ambiguous/budget failure fail safely. |
| C004-AC-13 | Multiple unique constraints, competing live conflict, partial membership/null, rollback after failed insert/update prove existing rows preserved; new incarnation semantics non-reused revision + fresh created timestamp, stale token fails. |
| C004-AC-14 | Atomic Consume validates ID/revision/TTL inside Tx and conditionally deletes (or explicitly approved consumed state), return payload only after known commit; failed/unknown never success/no blind retry. |
| C004-AC-15 | Controlled N concurrent Consume at most one committed success per incarnation, expiry race, restart absence and stale-token rejection; no exactly-once external effect or restore revocation claim. |

### G3 — Bounded Cleanup and observer

| ID | Required acceptance evidence |
| --- | --- |
| C004-AC-16 | Native system expiry index per TTL-enabled collection, deterministic indexed due selection with LIMIT and confirmed plan; no clock-dependent partial index or optional SQLite DELETE ORDER BY LIMIT reliance. |
| C004-AC-17 | One bounded worker per DB (or existing coordinator) explicit lifecycle/clock readiness, configurable interval/size/time/fairness; bounded chunks release shared writer and obey cancellation/pressure. |
| C004-AC-18 | CleanupExpired uses same coordinator/mutation guards and Tx expiry/revision recheck; stale candidates cannot delete touched/live record; failure whole batch rollback, unknown count not success. |
| C004-AC-19 | Safe stats (known deleted, lag/oldest backlog, last success, duration, clock trust); observer metadata only after confirmed physical deletion with explicit Expired reason, no event at mere deadline crossing. |
| C004-AC-20 | Deterministic cleanup, Touch/cleanup interleaving, active writer fairness, stop/drain/reopen and independent DB tests; no sleep-only timing or per-record goroutine. |

### G4 — Integration and step exit

| ID | Required acceptance evidence |
| --- | --- |
| C004-AC-21 | Quick/Full verification incorporates applicable TTL policy/index/envelope invariants; no destructive repair, no false protected/key checks. |
| C004-AC-22 | Absolute deadline persists on actual native reopen, expired row invisible without worker and preserved committed source state; physical process/power/restore security limits explicitly reported (full restore QA later). |
| C004-AC-23 | Targeted cross-feature regression: unique GetOrCreate/Batch/CAS, query cursor/snapshot, pressure and lifecycle in CORE-001–004; update API and clock/time/TTL docs. |
| C004-AC-24 | All 24 AC evidenced, no optional backlog/P1/CORE-005 changes, no independent per-step reviewer; publish report and hand off to parent final sprint gate, NOT Sprint 02. |

**Total: 5 checkpoints, 24 AC.**

## Execution and evidence
- Execute only after explicit launch of [EDB-SPRINT-001](EDB-SPRINT-001.md); its batch approval covers all four steps in order, not another sprint. Read AGENTS.md, current roadmap, applicable ADR and previous step report. Use pinned Go 1.27.5, ncruces v0.39.1, go-ioerrors v0.1.1 and existing module path; changes require owner decision. No external service, VM, real data or new dependency without scope.
- At each checkpoint: focused deterministic checks for changed scope, format/diff, relevant AC evidence, atomic commit/push/readback. Do not rerun full suite/race or independent reviewer per checkpoint/step; run targeted race only when changed concurrency requires it. No fake/mock success for actual required behavior. Reuse normal persistent regression tests; no duplicate harness. Report actual command, exit result, fixture/expected/observed, limitations and SHA; no secrets or raw artifacts in Git.
- At step exit: write the specified step report, map EVERY assigned AC, give technical status, outstanding dependencies, exact pins, tests, changed paths, ADR coverage and previous checkpoint SHAs; update step/sprint status in roadmap and linked docs, commit/push/readback. No separate Owner Acceptance; PENDING AT SPRINT LEVEL. Mandatory failure after focused correction stops dependent work; publish honest findings; no skipped mandatory AC counted as PASS. Successful published step permits next step under batch launch. Final cumulative regression/reviewer only in sprint final gate. No next sprint launch.

## Deliverables and step exit
TTL descriptors, clock and state, bounded worker/cleanup API, Touch/Set/Clear/Consume, integrated visibility, reuse, observer and integrity. Deterministic clock tests and real SQLite integration.

Report: `docs/reports/EDB-CORE-004.md` (to be created by executor, not a pre-existing report). Step exit only after all mandatory AC and publication; technical PASS is not owner acceptance or release. Preserve previous reports; any later regression findings belong to sprint report or authorized correction, not silent historical rewrite.

Owner launched Sprint 01; predecessor published PASS at `b16c53f`. [Evidence](../reports/EDB-CORE-004.md).

Current cumulative status (R1 2027-01-02): **PASS AFTER R1 / OWNER ACCEPTED AT SPRINT LEVEL / CLOSED**. Historical step report and original Sprint01 FAIL remain unchanged. [R1 report](../reports/EDB-SPRINT-001-R1.md) closes R-01–04, nine reopened AC and all8 current S01 AC on source80030c14d135359d5eac0d339f6ab3e445acf563 with single corrective reviewer PASS. [Owner acceptance](EDB-SPRINT-001.md#10-owner-acceptance) granted 2027-01-02. Sprint02 separately authorized; no further work on this step.
