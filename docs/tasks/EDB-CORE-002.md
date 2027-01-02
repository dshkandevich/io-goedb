# EDB-CORE-002 — Indexes, Query & Transactions (Sprint 01 / step 01.2)

Date: 2026-12-31. Status: **PASS AFTER R1 / OWNER ACCEPTED AT SPRINT LEVEL / CLOSED**. Parent batch: [EDB-SPRINT-001](EDB-SPRINT-001.md). This is an execution specification; accepted ADR remain authoritative. Exact Go API signatures may be selected within their contracts; document decisions and avoid public stability claim.

## Goal and prerequisite
Prerequisite CORE-001 published technical PASS. Extend its same public API, catalog, codec and mutation executor. Implement native typed queries and transactional mutation semantics, not a separate query/storage engine.

## Normative references
[Foundation §§20–22](../architecture/EDB-FOUNDATION-DESIGN.md), ADR-031–059, 150, 153–159, 169–178, 179–188, 190–191, 207, [ADR Register](../architecture/ADR-REGISTER.md).

## Implementation boundary
Native single/unique/composite/nested scalar/sort and deterministic partial indexes; declared descriptors and actual native DDL agree. Full typed query AST, semantics below, keyset and bounded ReadTx/WriteTx/CAS/GetMany/Batch/GetOrCreate. Visibility seam centrally enforced, TTL fully activated only in 004: until then reject unsupported TTL operations, no expired-row reuse claim. Initial record guard retained from 001. No Watch, History, durable outbox, Patch, Singleton, KV, arbitrary SQL, FTS/Multikey, cross-DB joins, aggregate engine or full migration/provision/rebuild workflow. No automatic arbitrary index creation on Open.

## Checkpoints and acceptance criteria

### G0 — Native index catalog and constraints

| ID | Required acceptance evidence |
| --- | --- |
| C002-AC-01 | Stable UUIDv7 IndexID, versioned descriptor with logical name/path/collation/presence/order/partial predicate/description; descriptions excluded from semantic fingerprint. |
| C002-AC-02 | Canonical schema-path expression generator shared by DDL/query, parameterized values and safely generated identifiers; actual catalog/SQLite index definitions match, failure on drift with no implicit reindex. |
| C002-AC-03 | Native B-tree single, nested scalar, composite and sort index; actual representative EXPLAIN plan proves intended acceleration, no mandatory optimizer/index hint. |
| C002-AC-04 | Native unique constraints across same collection, composite tuple, separate null/missing/presence policy; BINARY default, explicit supported ASCII NOCASE; no invented null-equal guarantee. |
| C002-AC-05 | Deterministic bounded partial predicate (no clock/SQL fragment), canonical values and codec capability match DDL/filter/order/unique. Reject unsupported projection, collation/operator/index or ambiguous declaration. |
| C002-AC-06 | Test native conflict including composite/partial/nullable cases and rollback; immutable field guard on current value in same CAS-guarded Tx incl removal/null; no precheck-outside-Tx authority. |

### G1 — Query AST, operators & oracle

| ID | Required acceptance evidence |
| --- | --- |
| C002-AC-07 | Immutable typed bounded collection query AST, validated schema/meta paths, no arbitrary SQL/JSON path, user parameter binding; mandatory visibility outside NOT/OR, scan policy/context/limits. |
| C002-AC-08 | Scalar Eq/Ne/In/NotIn, Lt/Lte/Gt/Gte/Between, And/Or/Not, presence operators per ADR-042; exact compatible types, inclusive Between, explicit empty-list and empty-filter semantics. |
| C002-AC-09 | Two-valued truth table for missing/null/zero/false/empty, Ne distinct from Not(Eq); presence via json_type or equivalent; no SQL three-valued leakage. |
| C002-AC-10 | Literal prefix and supported bounded contains/suffix (escaped wildcard); bounded array ContainsElement/correlated Any with same-element semantics, no Multikey acceleration or arbitrary nested traversal. |
| C002-AC-11 | Independent small in-memory predicate oracle for representative typed/nested/null/missing/array and negative injection cases; real SQLite results agree, no giant combinatorial test campaign. |

### G2 — Result API & cursor

| ID | Required acceptance evidence |
| --- | --- |
| C002-AC-12 | Get/Exists/Find/FindOne (exactly one), deterministic FindFirst, Count, bounded Iterate; safe not-found/multiple distinction, no implicit count or query bulk write. |
| C002-AC-13 | Deterministic default ID asc and stable ID tie-break, supported scalar sort and declared presence/collation semantics; reject unqualified mixed/optional sort rather than wrong results. |
| C002-AC-14 | Forward keyset cursor bounded version, DB/collection/generation/schema/query/filter/sort binding and typed last tuple; malformed/mismatched/stale rejected, not auth token; safe handling of sensitive keys. |
| C002-AC-15 | Multi-page reference oracle on static dataset, distinct correct rows incl ties; per-page new snapshot documented, no held Tx between requests; actual cancellation/limit/injection checks. |

### G3 — Transactions, CAS & common executor

| ID | Required acceptance evidence |
| --- | --- |
| C002-AC-16 | ReadTx/WriteTx callback pinned connection, same Database multi-collection/namespace, snapshot/read-your-writes, scoped Tx handles; reject nested/reentry/cross-DB/use-after-close/background use. |
| C002-AC-17 | One writer bounded context-aware admission shared with engine, cancellation/panic/rollback; poison transaction on failed mutation even if ignored, expected negative read can be handled. |
| C002-AC-18 | Create-only vs guarded replace/delete (and guarded upsert only if supported); exact generation-fenced opaque non-reused revision, stale CAS and ABA after delete/reinsert rejected; not timestamp/counter reset. |
| C002-AC-19 | Canonical no-op after valid guard preserves revision/updated time/indexes and notification; full candidate validation, immutable/native unique guards and same Tx index updates; no blind overwrite. |
| C002-AC-20 | Confirmed COMMIT vs known rollback vs unknown distinct, no success or callback replay on unknown; safe errors incl operation index where appropriate; targeted fault seam or reproducible failure evidence, no forced real hardware crash. |
| C002-AC-21 | MutationContext frozen at Tx boundary; minimal optional bounded post-commit metadata observer outside writer/admission, no-op default; cancellation/panic/error/slow observer cannot change durable outcome; no committed event on rollback/unknown. |

### G4 — Bulk API and GetOrCreate

| ID | Required acceptance evidence |
| --- | --- |
| C002-AC-22 | GetMany bounded same snapshot, input order including duplicate requests, per-key missing vs actual IO/integrity errors; limits enforced. |
| C002-AC-23 | InsertMany/ReplaceMany/DeleteMany and ordered atomic Batch share executor; per-record guard, duplicate target IDs in homogeneous conveniences reject, explicit sequential Tx allowed. |
| C002-AC-24 | One failed member rolls back all previous mutations; error includes safe operation index; batches limited by record/count/bytes/time, no implicit chunking. |
| C002-AC-25 | GetOrCreate only ID or declared unique key/tuple, within same admitted write Tx; existing row unchanged, absent uses common create; result finalized on commit, no lazy external callback. |
| C002-AC-26 | Controlled concurrent writers GetOrCreate unique result, competing CAS exactly one expected winner, multi-collection rollback and read visibility; existing missing/failed paths preserve data. |
| C002-AC-27 | Focused regression of changed root API, query oracle, transactions and FDN ownership integration; graph/build, actual test evidence and limits, report every AC and published step exit. |

**Total: 5 checkpoints, 27 AC.**

## Execution and evidence
- Execute only after explicit launch of [EDB-SPRINT-001](EDB-SPRINT-001.md); its batch approval covers all four steps in order, not another sprint. Read AGENTS.md, current roadmap, applicable ADR and previous step report. Use pinned Go 1.27.5, ncruces v0.39.1, go-ioerrors v0.1.1 and existing module path; changes require owner decision. No external service, VM, real data or new dependency without scope.
- At each checkpoint: focused deterministic checks for changed scope, format/diff, relevant AC evidence, atomic commit/push/readback. Do not rerun full suite/race or independent reviewer per checkpoint/step; run targeted race only when changed concurrency requires it. No fake/mock success for actual required behavior. Reuse normal persistent regression tests; no duplicate harness. Report actual command, exit result, fixture/expected/observed, limitations and SHA; no secrets or raw artifacts in Git.
- At step exit: write the specified step report, map EVERY assigned AC, give technical status, outstanding dependencies, exact pins, tests, changed paths, ADR coverage and previous checkpoint SHAs; update step/sprint status in roadmap and linked docs, commit/push/readback. No separate Owner Acceptance; PENDING AT SPRINT LEVEL. Mandatory failure after focused correction stops dependent work; publish honest findings; no skipped mandatory AC counted as PASS. Successful published step permits next step under batch launch. Final cumulative regression/reviewer only in sprint final gate. No next sprint launch.

## Deliverables and step exit
Native index registry/DDL, typed compiler/query APIs/cursor, Tx/CAS/Batch/GetMany/GetOrCreate, single executor with observer seam. Tests with independent expected results. Update public GoDoc and catalog/codec docs.

Report: `docs/reports/EDB-CORE-002.md` (to be created by executor, not a pre-existing report). Step exit only after all mandatory AC and publication; technical PASS is not owner acceptance or release. Preserve previous reports; any later regression findings belong to sprint report or authorized correction, not silent historical rewrite.

Owner launched Sprint 01; predecessor published PASS at `0ec4a66`. [Implementation evidence](../reports/EDB-CORE-002.md).

Current cumulative status (R1 2027-01-02): **PASS AFTER R1 / OWNER ACCEPTED AT SPRINT LEVEL / CLOSED**. Historical step report and original Sprint01 FAIL remain unchanged. [R1 report](../reports/EDB-SPRINT-001-R1.md) closes R-01–04, nine reopened AC and all8 current S01 AC on source80030c14d135359d5eac0d339f6ab3e445acf563 with single corrective reviewer PASS. [Owner acceptance](EDB-SPRINT-001.md#10-owner-acceptance) granted 2027-01-02. Sprint02 separately authorized; no further work on this step.
