# EDB-CORE-001 — Document Core, Schema & Bootstrap (Sprint 01 / step 01.1)

Date: 2026-12-31. Status: **PASS AFTER R1 / OWNER ACCEPTED AT SPRINT LEVEL / CLOSED**. Parent batch: [EDB-SPRINT-001](EDB-SPRINT-001.md). This is an execution specification; accepted ADR remain authoritative. Exact Go API signatures may be selected within their contracts; document decisions and avoid public stability claim.

## Goal and prerequisite
Use accepted FDN implementation a354e734644b6d49ef373bad8285d31761acbe30 and its later governance commits; extend in place. Deliver independently usable typed database/collection APIs and canonical document persistence on one SQLite engine.

## Normative references
[Foundation §§18–19, 32–39](../architecture/EDB-FOUNDATION-DESIGN.md); [ADR Register](../architecture/ADR-REGISTER.md) ADR-011–030, 101, 120–122; [ADR-141–151](../architecture/ADR-141-151.md), [152](../architecture/ADR-152.md), [153–159](../architecture/ADR-153-159.md), [160–168](../architecture/ADR-160-168.md), [169–178](../architecture/ADR-169-178.md), [179–188](../architecture/ADR-179-188.md), [189–198](../architecture/ADR-189-198.md), [199–208](../architecture/ADR-199-208.md) (207 context seam).

## Implementation boundary
Keep FDN engine and tests; remove internal SQLite dependency on root before root imports it (shared internal typed identity primitives). Public Create/Open/Close/Inspect/options and bounded typed collection binding. Full scope in this step: core database/namespace/collection/schema/field registries; index descriptor/physical index agreement in 002; migration ledger/apply in Sprint 02. New Core format must not silently upgrade minimal FDN databases; explicit unsupported format/open rejection when needed, use new synthetic DBs and document compatibility. Index, TTL and protected declarations that cannot yet be enforced must be rejected or handled only in non-operational structural planning; never publish Ready with weakened declared constraints. Intra-sprint evolving experimental formats are not a public migration guarantee. No query engine/native secondary indices/Batch until 002, TTL until 004, protection/migrations/backup manager/optional modules later. Basic Replace/Delete require precondition already (do not introduce blind API to remove later); full CAS/ABA/Tx matrix 002. No history/incarnation table, Watch, CLI, strong refs or P1 helpers.

## Checkpoints and acceptance criteria

### G0 — Package boundary & lifecycle

| ID | Required acceptance evidence |
| --- | --- |
| C001-AC-01 | Pre-sync accepted baseline, report module graph and package direction; public ioedb imports internal engine without cycle, common internal identity types, no duplicate UUID implementation. |
| C001-AC-02 | Root Options/lifecycle programmatic, Create/Open/Close and safe Inspect; no raw SQL exposure, no auto creation, overwrite, reset, upgrade, ownership bypass or unsupported mode presented as working. |
| C001-AC-03 | Explicit ownership/permissions/independent DB/close drain semantics retained via public API; typed safe go-ioerrors mapping and documented error taxonomy (invalid, unavailable, not found, conflict, incompatible, cancellation). |
| C001-AC-04 | Retain and pass focused FDN lifecycle, identity and engine regressions relevant to refactor; no pins changed. |

### G1 — System Catalog & record layout

| ID | Required acceptance evidence |
| --- | --- |
| C001-AC-05 | One authoritative catalog; stable UUIDv7 BLOB16 database/namespace/collection/schema/field IDs with canonical text, scoped unique logical keys, deterministic validated physical names separate from user names; ID roundtrip across reopen. |
| C001-AC-06 | Persist immutable versioned schema descriptors, resolve persisted identities before semantic fingerprint, explicit format/capability metadata; actual sqlite_schema matches catalog, missing/foreign/drift fails without repair. |
| C001-AC-07 | One physical table per collection, canonical JSON payload plus independent envelope (ID, revision, created/updated, schema version, expiry seam); system fields inaccessible via payload; correct scoped isolation and no second store. |
| C001-AC-08 | Optional bounded descriptions for namespace/collection/schema/field, preserved on reopen, no hash/identity or compatibility change; duplicate/invalid names rejected with safe details. |
| C001-AC-09 | Create allocates and writes catalog plus required supported physical structure atomically under owner lock; injected DDL/catalog failure cannot publish partial Ready; existing FDN file not silently upgraded. |

### G2 — Schema Builder & strict core types

| ID | Required acceptance evidence |
| --- | --- |
| C001-AC-10 | Typed Go model + separate builder; bounded canonical paths, nested shapes, declared fields only, deterministic immutable descriptor; reject ambiguous tags/paths, unsupported type or duplicate declaration. |
| C001-AC-11 | Required/optional/nullable/default independent; distinguish missing/null/false/zero/empty, reject duplicate JSON keys/unknown fields/type mismatches; presence-aware representation where needed. |
| C001-AC-12 | Strict scalar core types incl exact signed int and bounded unsigned subset, finite float, bool, UTF-8 string, bounded Base64 bytes, UTC time fixed precision, signed duration nanos, UUIDv7, enum/alias, typed objects/arrays/string-key maps; no implicit float conversion/overflow/truncation. |
| C001-AC-13 | Enforce declared range/length (units documented), enum, array/depth/document limits and supported deterministic constraints; unsupported pattern/strong reference rejected, typed soft reference makes no existence promise. |
| C001-AC-14 | Static typed defaults only missing at create, not explicit null/zero or Replace/read. Pure versioned document validator registered by stable name/version; missing validator rejects open; invalid cross-field candidate no write. |

### G3 — Codec Registry & Manifest

| ID | Required acceptance evidence |
| --- | --- |
| C001-AC-15 | Explicit immutable per-DB registry with name/version/parameters and canonical wire contract; standard codecs plus explicit custom typed codec roundtrip, no global init or executable SQL/provider IO. |
| C001-AC-16 | Required codec/validator mismatch or unknown capability fails closed; explicit capabilities matrix for comparison/index use, no guessed string order. Unsupported optional infrastructure/decimal/protected types not silently coerced. |
| C001-AC-17 | Deterministic manifest composition with explicit selected modules, duplicate/conflict detection, stable structural fingerprint independent of declaration order, local IDs, descriptions, runtime options; semantic change differs. |
| C001-AC-18 | Create validates entire supported manifest before Ready; Open compares expected and actual structurally, maps typed handles to persisted IDs, checks physical agreement and reports safe structured missing/version/hash/extra/description differences. |
| C001-AC-19 | Strict vs Required comparison modes, compatible untouched extras only; disabled module never dropped, description changes informational; deterministic serializable non-executable snapshot, no hidden seed/provision/migration. |

### G4 — Basic typed Document API & mutation seam

| ID | Required acceptance evidence |
| --- | --- |
| C001-AC-20 | Typed handles bind DB/collection/schema identity; no wrong type, cross DB or closed-handle use; detached values cannot mutate disk. Insert generates or accepts valid UUIDv7, create-only; Get/Exists consistent and typed errors. |
| C001-AC-21 | Replace/Delete of an existing document use expected opaque generation/revision guard inside same writer Tx (baseline safety); complete candidate validation, metadata update and canonical payload atomic; failure no partial write. |
| C001-AC-22 | Single internal mutation entry/executor shared by basic mutations, no public hook or raw SQL. Bounded typed MutationContext with UUIDv7 OperationID and optional ActorID, source/reason/correlation, copied/frozen, safe redaction; no fabricated identity or dedup promise. |
| C001-AC-23 | Actual integration tests via public API for two namespaces/collections, reopen, valid and invalid data, conflict/no incidental write, rollback, context cancellation; schema and codec retained unit tests; documented experimental examples. |
| C001-AC-24 | Report + targeted build/graph check root sole ncruces and IOErrors; no new dependencies/optional adapters/code outside scope; report all 24 AC and step commits. |

**Total: 5 checkpoints, 24 AC.**

## Execution and evidence
- Execute only after explicit launch of [EDB-SPRINT-001](EDB-SPRINT-001.md); its batch approval covers all four steps in order, not another sprint. Read AGENTS.md, current roadmap, applicable ADR and previous step report. Use pinned Go 1.27.5, ncruces v0.39.1, go-ioerrors v0.1.1 and existing module path; changes require owner decision. No external service, VM, real data or new dependency without scope.
- At each checkpoint: focused deterministic checks for changed scope, format/diff, relevant AC evidence, atomic commit/push/readback. Do not rerun full suite/race or independent reviewer per checkpoint/step; run targeted race only when changed concurrency requires it. No fake/mock success for actual required behavior. Reuse normal persistent regression tests; no duplicate harness. Report actual command, exit result, fixture/expected/observed, limitations and SHA; no secrets or raw artifacts in Git.
- At step exit: write the specified step report, map EVERY assigned AC, give technical status, outstanding dependencies, exact pins, tests, changed paths, ADR coverage and previous checkpoint SHAs; update step/sprint status in roadmap and linked docs, commit/push/readback. No separate Owner Acceptance; PENDING AT SPRINT LEVEL. Mandatory failure after focused correction stops dependent work; publish honest findings; no skipped mandatory AC counted as PASS. Successful published step permits next step under batch launch. Final cumulative regression/reviewer only in sprint final gate. No next sprint launch.

## Deliverables and step exit
Root Go API, internal identity/engine/catalog/codec/manifest/mutation code and focused tests, GoDoc/examples and developer notes. Index/TTL/protected capabilities only as safely applicable in current step, no unsupported operational declaration.

Report: `docs/reports/EDB-CORE-001.md` (to be created by executor, not a pre-existing report). Step exit only after all mandatory AC and publication; technical PASS is not owner acceptance or release. Preserve previous reports; any later regression findings belong to sprint report or authorized correction, not silent historical rewrite.

## Execution evidence

Owner launched Sprint 01 on 2026-12-31. Starting main `7ccc4098636d02cc8af04fb02f25eea739e4a80c`. G0 lifecycle/package boundary implemented; see [step report](../reports/EDB-CORE-001.md). Owner Acceptance PENDING AT SPRINT LEVEL.

Step completed: all 24 AC PASS; [full report](../reports/EDB-CORE-001.md). G4 publication checked before CORE-002.

Current cumulative status (R1 2027-01-02): **PASS AFTER R1 / OWNER ACCEPTED AT SPRINT LEVEL / CLOSED**. Historical step report and original Sprint01 FAIL remain unchanged. [R1 report](../reports/EDB-SPRINT-001-R1.md) closes R-01–04, nine reopened AC and all8 current S01 AC on source80030c14d135359d5eac0d339f6ab3e445acf563 with single corrective reviewer PASS. [Owner acceptance](EDB-SPRINT-001.md#10-owner-acceptance) granted 2027-01-02. Sprint02 separately authorized; no further work on this step.
