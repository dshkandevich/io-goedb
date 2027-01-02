# EDB-SPRINT-001-R1 — Targeted Findings Closure

Date: 2027-01-02. Status: **TECHNICAL PASS / OWNER ACCEPTED / CLOSED / G0–G5 / 18 AC**. Owner accepted the corrected Sprint01 baseline. Follow-up to [EDB-SPRINT-001 S-G1 FAIL](../reports/EDB-SPRINT-001.md); no new functional stage, no ADR or architectural change. Sprint01/R1 accepted 2027-01-02; Sprint02 separately OWNER AUTHORIZED / NOT STARTED.

## 1. Baseline, scope and invariants

- Repository `dshkandevich/io-goedb`, branch main, canonical owner checkout `/add/global/projects/go-libs/go-ioedb`. Reviewed source candidate `63bde7fc66ce3f2ca79e1db923a30023aabfc859`; original FAIL report/status parent of this authorization `406ff812bb371eb42b9b696778560f4dd2ce262a`. Original report blob `31bfbc9afba7fd18fadee0a18b175a7bf16be6a0`. Verify actual starting main after pre-sync; later docs-only owner changes can be preserved; unexpected source drift or conflicting WIP requires STOP before correction.
- Read [AGENTS.md](../../AGENTS.md), [roadmap](../ROADMAP.md), [Sprint 01 TZ](EDB-SPRINT-001.md), [CORE-002](EDB-CORE-002.md), [CORE-003](EDB-CORE-003.md), their reports, original cumulative report, relevant Foundation/ADR sections and actual source/tests. Do not reread unrelated 217 ADR or rerun Foundation as a task.
- Correct exactly R-01–04, with permanent regression tests and necessary local documentation. Keep accepted API contracts, UUIDv7, experimental format4, sole ncruces v0.39.1, go-ioerrors v0.1.1, Go 1.27.5, SQLite 3.55.0/source ID, WAL/FULL, ownership, common mutation/admission, limits, atomicity and semantic error safety. No format/API break, dependency/pin changes, broad refactor, new feature or AC waiver. No external infrastructure, actual product data, privileged host changes, additional PoC, benchmarks, releases/tags, Sprint02/CORE-005 or P1.
- Reopened step AC: C002-AC-10/11/16/24, C003-AC-01/04/13/14/15. Original 95 step AC and original 8 S01 AC remain normative; original 20 checkpoints and five historical reports are not rewritten/re-executed. R1 is a correction to Sprint 01, not a fourth development sprint.

## 2. Execution rules

One launch covers G0–G5 / 18 mandatory R1 AC. Execute sequentially, with scoped deterministic tests, changed-scope compile/format/diff, evidence, atomic commit/push/readback per checkpoint with changes. G0 can record evidence in the evolving R1 report; no empty commits. Use bounded local synthetic/private fixtures and explicit timeouts, retain negative regression tests, no actual hostile live DB changes. Avoid publishing intentionally failing test-only commits; capture pre-fix failure on the baseline and publish tests with the fix. Record evidence per checkpoint in one report, not six additional reports. Continue automatically after each checkpoint PASS; no per-checkpoint Owner Approval or independent reviewer/full regression. If a mandatory requirement remains FAIL/BLOCKED after reasonable focused diagnosis, stop dependent work, publish safe progress and report. No silent skip, severity downgrade or changes to accepted contracts.

One final full regression matrix and one independent reviewer at G5 only. Review is the delta from previously reviewed source to frozen corrected candidate plus mapped R-01–04 closures and regression evidence. No repeat broad architecture review, no automated correction/re-review loop. If reviewer unavailable BLOCKED; if unresolved mandatory finding/FAIL STOP, with exact evidence and recommendation. Do not modify source after the reviewed candidate; status/report-only final commit is separate.

## 3. Checkpoints and acceptance criteria

### G0 — Baseline and reproduction (2 AC)

Verify Git preflight and baseline identity. Inspect actual paths, call graph and prior evidence, design regression tests for each finding. Obtain bounded pre-fix behavioral evidence on the original code (red test or isolated diagnostic) for all four; if a scenario cannot reproduce, report exact command, observation and reason, demonstrate the violated contract with concrete source/test evidence; a non-reproduction is not closure or permission to waive. No production/source correction in G0.

| ID | Acceptance criterion |
| --- | --- |
| R1-AC-01 | Verified synchronized main, starting SHA, branch/remote/worktree and source equivalence to reviewed candidate (or approved baseline); original report and step evidence preserved, no other authorized work active in scope. |
| R1-AC-02 | For R-01–04 record exact baseline evidence, affected contracts/step AC, expected behavior, bounded reproduction outcomes and planned permanent regression coverage; no finding silently dismissed. |

### G1 — R-01 HIGH: scoped transaction reentry (3 AC)

Evidence: bulk.go GetMany, transaction.go rejectReentry, maintenance_linux.go RecheckStorage; ADR-052/186. Reuse existing scoped context guard before any preparation or acquiring reader/writer/maintenance admission. Check other existing public entrypoints for identical bypass in this limited scope; no new transaction framework or goroutine-local detection. Respect legitimate Tx-bound handles and existing cooperative callback semantics.

| ID | Acceptance criterion |
| --- | --- |
| R1-AC-03 | GetMany called through non-Tx handle with the same DB scoped context rejects promptly with existing EDB_TX_REENTRY in ReadTx and WriteTx, for configurations with one and two readers (including self-wait/different snapshot and provisional insert/replace scenario); error is not a deadline or stale read, no unintended admission or mutation. |
| R1-AC-04 | RecheckStorage called with same-DB WriteTx scoped context rejects promptly with EDB_TX_REENTRY before writer admission; inspect other existing public admission paths, fix/document any identical guard gap within R-01; no new bypass. |
| R1-AC-05 | Permanent targeted tests prove valid ordinary GetMany/RecheckStorage, legitimate supported Tx-bound reads/writes and transaction outcome semantics still work; rejection does not deadlock/leak admission or change committed state; focused race where warranted. C002-AC-16 evidence linked. |

### G2 — R-02 HIGH: Verify validates actual database metadata (3 AC)

Evidence: verify.go, catalog.go, internal/sqlite/catalog.go readMetadata; ADR-198. Share existing metadata validator or its common logic with Open; within Verify's same read snapshot check actual app_id/user_version, physical metadata schema, valid singleton, identity, format/version and required capabilities, compare actual DatabaseID/StorageGenerationID to bound open identity. No stale cached metadata as verification evidence, separate connection/snapshot, reopen, mutation/repair or hostile-tampering guarantee. Distinct check status and safe diagnostics; preserve Quick/Full distinction, existing budgets and error/report contract.

| ID | Acceptance criterion |
| --- | --- |
| R1-AC-06 | Quick and Full validate actual current metadata and bound identity/generation in the same verification snapshot; missing/invalid metadata never yields successful PASS. Common validation rules with Open; no write/repair or cached-only substitution; explicit metadata check status (or safe failure per existing error contract). |
| R1-AC-07 | Isolated negative fixtures for missing singleton, malformed ID, different valid DatabaseID and StorageGenerationID, incompatible app/user/format version and missing/invalid required capabilities (and metadata schema mismatch where applicable) prove both modes reject or Passed=false even with otherwise valid registries/native integrity; no raw sensitive diagnostics. |
| R1-AC-08 | Valid Quick/Full still PASS, retained catalog/record integrity and bounded verification behavior remain correct; fresh/reopened valid DB and read-only verification behavior checked. C003-AC-13/14/15 evidence linked. |

### G3 — R-03 MEDIUM: bounded bulk preparation (3 AC)

Evidence: bulk.go InsertMany/ReplaceMany/DeleteMany and many; Foundation §24.2. Count/context/reentry before proportional allocation/encoding, cumulative bytes checked during preparation with overflow-safe arithmetic and stop before further encoding. Keep existing limit values, counting definition, errors, atomicity and result order; do not claim that library can bound arbitrary caller-provided codec internals or interrupt an uncooperative codec.

| ID | Acceptance criterion |
| --- | --- |
| R1-AC-09 | InsertMany/ReplaceMany/DeleteMany reject oversized count or pre-cancelled context before proportional library-owned allocation/preparation and codec work; counting codec proves zero encodes on invalid input where applicable. Existing reentry behavior remains correct. |
| R1-AC-10 | Incremental byte accounting prevents preparing the remaining input after first over-budget item, cancellation or codec error; overflow-safe, existing limits unchanged. Counting codec/controlled cancellation and error cases prove early termination, with no partial mutation or partial success. |
| R1-AC-11 | Boundary-valid count/bytes, empty input and normal bulk results/order/atomic rollback tested against existing contract; rejected bulk leaves DB unchanged, no writer/admission leak. C002-AC-24 and C003-AC-01/04 evidence linked. |

### G4 — R-04 MEDIUM: NUL-safe literal query semantics (3 AC)

Evidence: query.go StartsWith/EndsWith, schema.go valid UTF-8 acceptance; ADR-042/174. Use literal semantics for all accepted UTF-8 strings including embedded U+0000; byte-oriented expressions are a candidate, not a required design. Prove actual pinned SQLite JSON extraction/bind/expression path preserves NUL; if CAST alone is insufficient, correct within existing format and parameterized compiler contract. Check Contains for the same class of issue. Do not forbid NUL, coerce types, introduce wildcard matching, change collation semantics or add raw SQL.

| ID | Acceptance criterion |
| --- | --- |
| R1-AC-12 | StartsWith/EndsWith match Go strings.HasPrefix/HasSuffix for accepted payloads and literals including NUL at start/middle/end and after NUL, with both positive and negative outcomes; test actual persisted/query path using pinned engine, not just SQL string inspection. |
| R1-AC-13 | Extend shared query oracle for Contains (strings.Contains) and prefix/suffix edge cases: empty strings/operands, missing/null, Unicode, case, literal wildcard/metacharacters and NUL operand/payload combinations; preserve documented null/missing and type behavior, parameterization and bounded compiler. Correct analogous Contains gap only if present. |
| R1-AC-14 | Permanent targeted query regression (including composed/filter result API where relevant) passes; previous valid query behavior, accepted schema string domain, index/format and error contracts unchanged. C002-AC-10/11 evidence linked. |

### G5 — Final regression, targeted independent review and closure (4 AC)

Freeze corrected source candidate SHA after G1–G4 and local targeted checks. Reuse evidence for overlapping AC on identical SHA; do not rerun whole suites simply to fill a matrix. Before independent reviewer, one cumulative normal/race/vet/mod/build/format/dependency validation using retained tests and new tests:
- `GOTOOLCHAIN=go1.27.5 GOWORK=off CGO_ENABLED=0 go test ./... -count=1 -timeout 120s` on native Linux amd64 with representative owned local disk fixtures; include retained TestSprintComposition.
- Same toolchain/workspace, `CGO_ENABLED=1 go test -race ./... -count=1 -timeout 180s` (CGO only for race instrumentation); `go vet ./...`, `go mod verify`, gofmt/diff, runtime SQLite identity, effective WAL/FULL and actual root dependency graph.
- `CGO_ENABLED=0 GOOS=linux GOARCH=amd64/arm64 go build ./...` and `go test -c -o <owned-temp-directory>/ ./...` for each arch; clean outputs. Native amd64 mandatory. Native arm64 if provided without provisioning; otherwise NOT_RUN under existing accepted FDN limitation, still mandatory QA-003. No cross-build-as-native claim.

| ID | Acceptance criterion |
| --- | --- |
| R1-AC-15 | All mandatory G0–G4 checks/evidence complete and final corrected source passes the single cumulative regression matrix above: exact pins/runtime/graph unchanged, formatting and no tracked build/DB artifacts; record commands, exit codes, environment, timings, architecture evidence and allowed limitations. |
| R1-AC-16 | Explicit closure matrix R-01–04 (severity unchanged, CLOSED only with evidence) and nine reopened step AC; reconcile all eight S01 AC on corrected candidate, including original five PASS with current applicable evidence and original three FAIL with closure evidence. Historical reports and original FAIL remain unchanged; no mandatory waiver, no scope/ADR/API/format drift. |
| R1-AC-17 | Exactly one independent risk reviewer (not implementer) checks corrective diff from original reviewed source to frozen corrected source, regression strength, R-01–04 and affected AC, no regression or guard weakening; provides verdict and concrete evidence. PASS requires no unresolved mandatory finding. Unavailable reviewer BLOCKED, reviewer FAIL STOP; no source changes after reviewed SHA, no in-session correction/re-review loop. |
| R1-AC-18 | Publish complete R1 report, 18 AC + checkpoint evidence, findings/step/S01 matrices, candidate/reviewer SHA, limitations and Git provenance; synchronize roadmap, AGENTS, README, relevant TZ/current developer status (historical reports immutable); scoped commit/push main and byte readback/remote HEAD; clean worktree or disclose unrelated preserved edits. Technical PASS only when all mandatory AC and reviewer PASS with publication confirmed. Owner Acceptance PENDING; STOP before Sprint02/CORE005. |

## 4. Report and exit

Single mandatory report: `docs/reports/EDB-SPRINT-001-R1.md`. Record G0–G5 checkpoints with actions, targeted commands/results, exact SHA and readback, failed attempts, all 18 AC and mapped R-01–04/step AC/S01 closure matrix, candidate SHA and review verdict, known limitations (including native arm64/QA-003). Include Git baseline, checkpoints and frozen source, separate final docs-only commit provenance; report final commit SHA/remote equality/readback in handoff after publication, no self-referential SHA. Historical four CORE reports and original Sprint01 report stay byte-identical. Record technical PASS/FAIL/BLOCKED/PARTIAL honestly; if execution stops early mark later AC NOT_RUN. R1 PASS makes Sprint01 eligible for Owner Acceptance, not automatically accepted. Upon R1 PASS owner must separately accept Sprint01/R1 and separately authorize Sprint02. On FAIL/BLOCKED stop and present exact outstanding findings; no automatic R2. No tags, release, P1 or other work.

## 5. Owner authorization

2027-01-02: Owner explicitly authorizes EDB-SPRINT-001-R1 with 6 checkpoints and 18 AC, correction R-01–04 only. Initial S-G1 FAIL is retained, Owner Acceptance PENDING. Sprint02 launch hold unchanged. This TZ publication is not implementation or a technical result.


## 6. Technical execution result 2027-01-02

**TECHNICAL PASS**, [complete evidence](../reports/EDB-SPRINT-001-R1.md): 6 checkpoints,
18 R1 AC, R-01–04 CLOSED, nine reopened step AC and all eight current S01 AC PASS.
Frozen source `80030c14d135359d5eac0d339f6ab3e445acf563`, single cumulative regression
matrix and single independent corrective review PASS. Final publication/readback
confirmed by executor handoff. Native arm64 NOT_RUN per accepted limitation/QA-003.
Technical handoff had Owner Acceptance PENDING; final decision below.

## 7. Owner acceptance

2027-01-02: Owner accepts EDB-SPRINT-001-R1 (6/6 checkpoints, 18/18 AC, R-01–04 CLOSED, 9/9 reopened AC and 8/8 current S01 AC PASS) and EDB-SPRINT-001 (CORE-001–004) as PASS AFTER R1 / OWNER ACCEPTED / CLOSED. Accepted source `80030c14d135359d5eac0d339f6ab3e445acf563`; final evidence commit `702ef692c919faf66d229fa0f237040a906997c2`. Historical S-G1 FAIL and all six reports remain immutable. Native arm64 NOT_RUN remains an accepted limitation; QA-003 mandatory. No R2, FDN/PoC rerun, release or P1.

2027-01-02: Following Sprint01/R1 Owner Acceptance, Owner explicitly authorizes EDB-SPRINT-002 in its entirety (CORE-005–008, QA-001–002, S-G1; 32 step checkpoints + one final gate / 149 step AC + 8 sprint AC). OWNER AUTHORIZED / NOT STARTED; no execution by this documentation commit. Execute sequentially with existing mandatory AC and reports; no intermediate owner acceptance or extra review loops. STOP after final gate for Owner Acceptance, or on an unresolved mandatory blocker. Sprint03/QA-003, releases/tags and P1 NOT AUTHORIZED.
