# EDB-QA-001 — Complete P0 Functional Conformance (Sprint 02 / step 02.5)

Date: 2026-12-31. Status: **BLOCKED / NOT_STARTED — CORE-008 B-008-01**. Parent batch: [EDB-SPRINT-002](EDB-SPRINT-002.md). This is an execution specification; accepted ADR remain authoritative. Exact API signatures may be selected within their contracts; document design choices and avoid public stability or production readiness claims.

## Goal and prerequisite
Prerequisite CORE-008 technical PASS with report plus accepted Sprint 01. QA-001 is the broad functional regression portion of the final Sprint 02 verification. Execute retained tests once across actual root and all nested modules, close coverage gaps with focused tests on the same candidate; do not relaunch architecture or comparative driver study.

## Normative references
[Foundation](../architecture/EDB-FOUNDATION-DESIGN.md), [ADR Register](../architecture/ADR-REGISTER.md) all accepted P0 contracts ADR-001–217 (superseded PoC/qualification provisions and P1 excluded), [EDB-SPRINT-001](EDB-SPRINT-001.md), [ADR-216–217](../architecture/ADR-216-217.md), CORE-001–008 specifications/reports.

## Implementation boundary
Independent expected-result oracle/negative tests of actual API (test-only internal fault seams only where relevant). Complete applicable accepted P0 matrix by ADR, not one new test per ADR and not retesting already evidenced same candidate gratuitously. No production workload, comparative benchmark, native second architecture provisioning, full fault recovery campaign (QA-002), release candidate approval (QA-004), P1 or actual product integration. Existing FDN arm64 runtime gap remains QA-003. If source changes in QA, record candidate change and rerun affected checks; final gate reuses QA-001/002 verified candidate evidence, not duplicate broad suite.

## Checkpoints and acceptance criteria

### G0 — Coverage mapping and final functional candidate

| ID | Required acceptance evidence |
| --- | --- |
| Q001-AC-01 | Pin actual cumulative P0 candidate SHA/tree, verify all eight Core reports and Sprint 01 acceptance; derive complete ADR-to-AC-to-regression matrix (accepted P0 vs deferred/superseded explicitly), no claim every ADR implemented. |
| Q001-AC-02 | Inventory root and nested modules and public API/manifest/format versions, exact pins/module graphs; no unresolved mandatory capability, hidden raw SQL or future scope masquerading as supported. |
| Q001-AC-03 | Map original FDN regression plus Core test evidence to current candidate; preserve prior failure chronology. Identify genuine missing conformance evidence and add only focused deterministic regression tests; no large speculative harness. |

### G1 — Public database, schema, query and mutations

| ID | Required acceptance evidence |
| --- | --- |
| Q001-AC-04 | Actual typed end-to-end Database/Namespace/Collection/Catalog/Manifest create/reopen and independent DB isolation, strict/required, versioned schema/codec/validator, UUIDv7 BLOB16 and descriptions not structural; unsafe path/foreign/drift reject without mutation. |
| Q001-AC-05 | Exact type/precision/missing/null/default/immutable constraints, canonical codecs and field path bounds, safe errors/SQL injection negatives; no direct raw public SQL or protected paths. |
| Q001-AC-06 | Independent query oracle matches actual SQLite typed comparisons/Boolean/presence/nested/array/native unique/composite/partial, deterministic keyset, malformed cursors, bounded scans; no P1 multikey/FTS. |
| Q001-AC-07 | Real atomic multi-collection Tx, read snapshot/read-your-writes, poison/rollback/no-op, CAS/ABA/stale generation, ordered Batch/GetMany/GetOrCreate and concurrent unique conflict; no partial success, unknown distinct. |
| Q001-AC-08 | Real TTL visibility for all reads before cleanup, clock/time policy, Touch and Consume concurrency, expiry/unique reuse and rollback; resource/writer/read lifecycle, maintenance and integrity evidence. |
| Q001-AC-09 | Controlled fuzz/negative inputs on parsers, schema/codec/query/cursor/artifact decoding with fixed seeds/bounded time; crash/unsafe retention no broad random destructive test, minimized failing seeds retained safe. |

### G2 — Security, recovery and migration functional composition

| ID | Required acceptance evidence |
| --- | --- |
| Q001-AC-10 | Protected fields explicit reveal/redaction, authenticated binding, immutable injected provider and independent budget/rotation policy; no protected index/query/plaintext fallback; key-aware integrity coverage. |
| Q001-AC-11 | Actual successful native capture/verify/isolated restore and logical redacted/recovery/clone export/import, identity/generation/TTL/current-time/reconciliation and artifact trust boundaries; not fault matrix here. |
| Q001-AC-12 | Actual successful additive provision and approved bounded migrations/re-encryption from verified source, atomic catalog/index/ledger, stale handles and plan generation fence; no automatic schema change or replay. |
| Q001-AC-13 | Public error taxonomy and safe diagnostics across all normal operations, MutationContext/observer confirmed metadata only and no external side effect guarantee; bounded testkit uses real available contracts. |

### G3 — Adapters and one cumulative normal/race suite

| ID | Required acceptance evidence |
| --- | --- |
| Q001-AC-14 | Execute root full normal deterministic regression with actual local storage and bounded timeouts, including retained FDN and 001–008 tests; report toolchain/arch/runtime SQLite identity, commands/exit/actual results. |
| Q001-AC-15 | Each separate integration module normal tests (root ./... does not cover nested), actual candidate consumer graph and combined adapter compatibility, resource all-guard/CAS/current domain state, lifecycle/health/telemetry/secrets/config outcomes. |
| Q001-AC-16 | One cumulative supported native race suite root plus nested modules, CGO only race instrumentation; vet, mod verify, gofmt/diff, exact root and optional dependency graph. Any toolchain limitation explicit; mandatory result not skipped. |
| Q001-AC-17 | CGO-free root and supported integration module build/test-binary compilation on Linux amd64/arm64; native amd64 verified, native arm64 if provided otherwise NOT_RUN with QA-003 mandatory; no tagging or cross-build-as-runtime. |
| Q001-AC-18 | Record full verification candidate and test/command mapping; if QA-002 later corrects source, affected checks and any necessary invalidated broad regression rerun once on final candidate, not routine duplicated suites. |

### G4 — Boundary and report

| ID | Required acceptance evidence |
| --- | --- |
| Q001-AC-19 | Explicit P1/deferred boundary matrix: no Watch/History/Blind Index/advanced KMS/RAM-only/multikey/resumable migration/CLI/BackupManager/Patch/Singleton/KV/strong refs or production release enabled. |
| Q001-AC-20 | All accepted P0 functional contracts covered with evidence or concrete mandatory FAIL/BLOCKED; no hidden skips, report full matrix, limitations and actual candidate provenance; no independent reviewer before QA-002/final gate. |
| Q001-AC-21 | Publish separate QA-001 report and safe progress docs; next QA-002 only upon technical PASS. |

**Total: 5 checkpoints, 21 AC.**

## Execution and evidence
- Execute only after explicit launch of [EDB-SPRINT-002](EDB-SPRINT-002.md) and accepted Sprint 01. The launch covers six ordered steps, not Sprint 03. Read synchronized AGENTS.md, applicable ADR, current Sprint 01 acceptance and previous step report/actual source. Retain accepted root module, pins and engine; changes require owner decision. No production service/data, VM provisioning, privilege or unapproved network/host changes. Qualified existing published IOFabric packages may be resolved through normal authorized module access for CORE-008 only; no upstream edits.
- At each checkpoint: focused deterministic positive/negative checks, changed-scope compile/format/diff, relevant AC evidence, atomic commit/push/readback for logical changes. No repeated broad regression or reviewer per step; QA-001/002 perform distinct required final sprint verification; targeted race where changed concurrency warrants. Use retained tests/synthetic owned temp dirs, safe bounded fault seams and explicit timeouts; no fake PASS, no destructive tests on shared/retained storage. Record actual commands/exit, test identifiers, observed vs expected, limitations and SHA; never secrets or large artifacts in Git.
- At step exit: publish separate report with EVERY assigned AC, checkpoints, technical status, prerequisite/prior commit, exact candidate/pins, changed paths, ADR coverage, tests and deferred boundaries; update roadmap/TZ/docs, commit/push/readback. Owner Acceptance PENDING AT SPRINT LEVEL; published technical PASS authorizes next step under batch launch. Mandatory failure after focused correction stops dependent work; publish honest findings; no skipped mandatory AC counted as PASS. No separate independent review or repeated full suite; no next sprint, tag or release.

## Deliverables and step exit
Full functional P0 acceptance/ADR coverage matrix and one cumulative root + nested-module regression/race/build result, focused added tests if necessary, candidate provenance and explicit exclusions.

Report: `docs/reports/EDB-QA-001.md` (created by executor, not a pre-existing report). Step technical PASS requires applicable mandatory AC and confirmed publication; not release or independent Owner Acceptance. Preserve historical reports; later regressions recorded in QA/sprint report.

Execution handoff 2027-01-02: prerequisite unmet; all five checkpoints and 21 AC NOT_RUN. [Blocked report](../reports/EDB-QA-001.md). No QA execution or reviewer. Owner Acceptance PENDING; resume requires resolution of CORE-008 B-008-01.
