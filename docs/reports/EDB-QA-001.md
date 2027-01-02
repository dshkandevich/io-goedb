# EDB-QA-001 — BLOCKED / NOT_STARTED

Technical status: **BLOCKED (prerequisite unmet; execution NOT_STARTED)**. Owner Acceptance: **PENDING AT SPRINT LEVEL**. Date: 2027-01-02.

Prerequisite `CORE-008` technical PASS is absent. [CORE-008 report](EDB-CORE-008.md) documents **B-008-01 / HIGH / CONFIRMED**: canonical released go-ioresource v0.1.0 cannot losslessly RestoreResource after its own successful generation-changing ReplaceDefinition with present Status. Source/diagnostic commit `8659bf15109e172a01297d322159f045211a0469`. This is the actual stopped source, **not a QA-verified candidate**. No separate QA source candidate or reviewer SHA exists.

Sprint02 launch `1c5d6e4a37fb2d200ad584c29e23b3214a3871dd`; accepted Sprint01/R1 source `80030c14d135359d5eac0d339f6ab3e445acf563`. This is a completed factual blocked-handoff report, not a pre-created empty PASS report. Ordered prerequisite/mandatory-blocker STOP follows Sprint02 §3/§7/§8 and this step execution boundary. No gate was bypassed.

## Checkpoints

| Checkpoint | Scope | Result |
| --- | --- | --- |
| G0 | Coverage mapping and final functional candidate | NOT_RUN — blocked prerequisite |
| G1 | Public database, schema, query and mutations | NOT_RUN — blocked prerequisite |
| G2 | Security, recovery and migration functional composition | NOT_RUN — blocked prerequisite |
| G3 | Adapters and one cumulative normal/race suite | NOT_RUN — blocked prerequisite |
| G4 | Boundary and report | NOT_RUN — blocked prerequisite |

## Full acceptance matrix

| AC | Required scope | Actual result / evidence |
| --- | --- | --- |
| Q001-AC-01 | Pin actual cumulative P0 candidate SHA/tree, verify all eight Core reports and Sprint 01 acceptance; derive complete ADR-to-AC-to-regression matrix (accepted P0 vs deferred/superseded explicitly), no claim every ADR implemented. | NOT_RUN — blocked prerequisite B-008-01; no PASS claim. |
| Q001-AC-02 | Inventory root and nested modules and public API/manifest/format versions, exact pins/module graphs; no unresolved mandatory capability, hidden raw SQL or future scope masquerading as supported. | NOT_RUN — blocked prerequisite B-008-01; no PASS claim. |
| Q001-AC-03 | Map original FDN regression plus Core test evidence to current candidate; preserve prior failure chronology. Identify genuine missing conformance evidence and add only focused deterministic regression tests; no large speculative harness. | NOT_RUN — blocked prerequisite B-008-01; no PASS claim. |
| Q001-AC-04 | Actual typed end-to-end Database/Namespace/Collection/Catalog/Manifest create/reopen and independent DB isolation, strict/required, versioned schema/codec/validator, UUIDv7 BLOB16 and descriptions not structural; unsafe path/foreign/drift reject without mutation. | NOT_RUN — blocked prerequisite B-008-01; no PASS claim. |
| Q001-AC-05 | Exact type/precision/missing/null/default/immutable constraints, canonical codecs and field path bounds, safe errors/SQL injection negatives; no direct raw public SQL or protected paths. | NOT_RUN — blocked prerequisite B-008-01; no PASS claim. |
| Q001-AC-06 | Independent query oracle matches actual SQLite typed comparisons/Boolean/presence/nested/array/native unique/composite/partial, deterministic keyset, malformed cursors, bounded scans; no P1 multikey/FTS. | NOT_RUN — blocked prerequisite B-008-01; no PASS claim. |
| Q001-AC-07 | Real atomic multi-collection Tx, read snapshot/read-your-writes, poison/rollback/no-op, CAS/ABA/stale generation, ordered Batch/GetMany/GetOrCreate and concurrent unique conflict; no partial success, unknown distinct. | NOT_RUN — blocked prerequisite B-008-01; no PASS claim. |
| Q001-AC-08 | Real TTL visibility for all reads before cleanup, clock/time policy, Touch and Consume concurrency, expiry/unique reuse and rollback; resource/writer/read lifecycle, maintenance and integrity evidence. | NOT_RUN — blocked prerequisite B-008-01; no PASS claim. |
| Q001-AC-09 | Controlled fuzz/negative inputs on parsers, schema/codec/query/cursor/artifact decoding with fixed seeds/bounded time; crash/unsafe retention no broad random destructive test, minimized failing seeds retained safe. | NOT_RUN — blocked prerequisite B-008-01; no PASS claim. |
| Q001-AC-10 | Protected fields explicit reveal/redaction, authenticated binding, immutable injected provider and independent budget/rotation policy; no protected index/query/plaintext fallback; key-aware integrity coverage. | NOT_RUN — blocked prerequisite B-008-01; no PASS claim. |
| Q001-AC-11 | Actual successful native capture/verify/isolated restore and logical redacted/recovery/clone export/import, identity/generation/TTL/current-time/reconciliation and artifact trust boundaries; not fault matrix here. | NOT_RUN — blocked prerequisite B-008-01; no PASS claim. |
| Q001-AC-12 | Actual successful additive provision and approved bounded migrations/re-encryption from verified source, atomic catalog/index/ledger, stale handles and plan generation fence; no automatic schema change or replay. | NOT_RUN — blocked prerequisite B-008-01; no PASS claim. |
| Q001-AC-13 | Public error taxonomy and safe diagnostics across all normal operations, MutationContext/observer confirmed metadata only and no external side effect guarantee; bounded testkit uses real available contracts. | NOT_RUN — blocked prerequisite B-008-01; no PASS claim. |
| Q001-AC-14 | Execute root full normal deterministic regression with actual local storage and bounded timeouts, including retained FDN and 001–008 tests; report toolchain/arch/runtime SQLite identity, commands/exit/actual results. | NOT_RUN — blocked prerequisite B-008-01; no PASS claim. |
| Q001-AC-15 | Each separate integration module normal tests (root ./... does not cover nested), actual candidate consumer graph and combined adapter compatibility, resource all-guard/CAS/current domain state, lifecycle/health/telemetry/secrets/config outcomes. | NOT_RUN — blocked prerequisite B-008-01; no PASS claim. |
| Q001-AC-16 | One cumulative supported native race suite root plus nested modules, CGO only race instrumentation; vet, mod verify, gofmt/diff, exact root and optional dependency graph. Any toolchain limitation explicit; mandatory result not skipped. | NOT_RUN — blocked prerequisite B-008-01; no PASS claim. |
| Q001-AC-17 | CGO-free root and supported integration module build/test-binary compilation on Linux amd64/arm64; native amd64 verified, native arm64 if provided otherwise NOT_RUN with QA-003 mandatory; no tagging or cross-build-as-runtime. | NOT_RUN — blocked prerequisite B-008-01; no PASS claim. |
| Q001-AC-18 | Record full verification candidate and test/command mapping; if QA-002 later corrects source, affected checks and any necessary invalidated broad regression rerun once on final candidate, not routine duplicated suites. | NOT_RUN — blocked prerequisite B-008-01; no PASS claim. |
| Q001-AC-19 | Explicit P1/deferred boundary matrix: no Watch/History/Blind Index/advanced KMS/RAM-only/multikey/resumable migration/CLI/BackupManager/Patch/Singleton/KV/strong refs or production release enabled. | NOT_RUN — blocked prerequisite B-008-01; no PASS claim. |
| Q001-AC-20 | All accepted P0 functional contracts covered with evidence or concrete mandatory FAIL/BLOCKED; no hidden skips, report full matrix, limitations and actual candidate provenance; no independent reviewer before QA-002/final gate. | NOT_RUN — blocked prerequisite B-008-01; no PASS claim. |
| Q001-AC-21 | Publish separate QA-001 report and safe progress docs; next QA-002 only upon technical PASS. | NOT_RUN — blocked prerequisite B-008-01; no PASS claim. |

**0/21 executed AC PASS.** All mandatory criteria remain open; preparing this blocked report does not satisfy the execution/technical-PASS criteria.

## Commands, failures and evidence

No EDB-QA-001 runtime commands were run: full normal regression, cumulative race/vet/mod verification, cross-build/test binaries and QA source conformance were **NOT_RUN** here. QA-002 child SIGKILL/fault/recovery/security campaign likewise **NOT_RUN**. Earlier CORE focused tests and earlier accepted FDN/Sprint01 reports are historical scoped evidence, not substitutes for this unexecuted gate. Actual B-008-01 public-API diagnostic commands/results, exact qualified SDK checksum/source and limits are in CORE-008 report. No process crash or physical power-loss qualification is claimed.

No QA implementation, source correction, release, tag, PoC, Foundation requalification, upstream edit, pin/architecture change, host/network provisioning or production access. No independent reviewer was run; prescribed single cumulative reviewer belongs after QA-002 PASS and is **NOT_RUN / blocked**, not silently waived. Native arm64 remains future mandatory QA-003; no cross-build-as-runtime claim. QA-004/REL-001 release/security/license/cold-consumer gates remain pending.

## Provenance and next action

Starting/observed source HEAD `8659bf15109e172a01297d322159f045211a0469` on main, confirmed origin/main and remote byte readback at CORE-008 G3. This report is a docs-only closure on that source; its own publication commit is recorded by Git/final handoff, never fabricated inside its bytes. Root module pins and accepted historical reports unchanged. See [cumulative report](EDB-SPRINT-002.md) for all checkpoint SHAs and 157-AC accounting.

Resume only after Owner resolves B-008-01 through separate upstream contract/release/approved exact pin and authorizes continuation at CORE-008 G3. Then complete CORE-008 G4 and technical exit before QA-001; QA-002 only after QA-001 PASS. **No automatic corrective stage or next sprint. SPRINT-003 / QA-003 NOT_STARTED / NOT_AUTHORIZED. STOP.**
