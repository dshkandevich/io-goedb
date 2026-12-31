# go-ioedb — Foundation Roadmap v1.7

Date 2026-12-31. Status: **DEVELOPMENT AUTHORIZED / EDB-FDN-001 NOT STARTED**. [ADR-140](architecture/ADR-140.md): SQLite/ncruces is the selected sole production driver; no separate PoC or Engine Gate. [Foundation Design v1.7](architecture/EDB-FOUNDATION-DESIGN.md), [ADR Register](architecture/ADR-REGISTER.md), [EDB-FDN-001](tasks/EDB-FDN-001.md). [ADR-141–151](architecture/ADR-141-151.md) accepted: format/catalog, UUIDv7 identities, managed directory/ownership and interactive CLI architectural boundary. [ADR-152](architecture/ADR-152.md) adds optional descriptive catalog metadata (not structural fingerprint). [ADR-153–159](architecture/ADR-153-159.md) accepts unified mutation pipeline; FDN supplies existing seam only, executor in Core. [ADR-160–168](architecture/ADR-160-168.md) accepts explicit Application Bootstrap & Schema Manifest in existing Core stages. [ADR-169–178](architecture/ADR-169-178.md) accepts versioned core codecs and explicit registry; optional infrastructure extensions outside mandatory FDN/P0 gate. [ADR-179–188](architecture/ADR-179-188.md) accepts Practical CRUD API & Developer Experience; P0 refinements in CORE-001/002/004, post-P0 convenience backlog only. Root mandatory IOFabric dependency go-ioerrors only. Exact pins established during FDN. No technical qualification or release claim.

## Rules and dependency graph

- This roadmap fixes task identities, ordering and gates, not implementation authorization or effort estimate. Every execution gets approved written TZ (scope/prerequisites/AC/checkpoints), explicit owner launch, pre-sync, atomic commits/push and readback. Technical status separate from owner acceptance. A checkpoint reports evidence and PASS/PARTIAL/FAIL/BLOCKED/NOT_APPLICABLE (conditional only with justification); subsequent dependent stages stop on mandatory FAIL/BLOCKED. No skipped required test counted PASS; never alter evidence to make gates pass. Keep previously failed attempts referenced. After owner acceptance, next task still requires authorization; no chain auto-launch.
- EDB-FDN-001 is direct implementation of the reusable foundation plus focused permanent integration tests. After technical PASS and owner acceptance, separately authorize CORE-001. Full P0 conformance belongs to Core and QA; deployment-specific power/storage claims require actual target evidence. No comparative qualification or mandatory PoC.
- Core 001–004 preserve IDs; old draft CORE-005 (Backup+Migrations) and CORE-006 (Integrations incl. Watch) never executed and are renumbered/split 005 Security, 006 Backup, 007 Migrations, 008 Integration. Controlled scope split supplies Security before Backup and Backup before Migration; Watch moved out of Core in accordance with ADR-080. No deletion/rewriting of accepted decision.
- Git docs include task/status/ADR/test mapping in future increments; large traces/DBs/VM images external checksummed evidence (not source). No secrets/real production workloads. Do not change upstream go-libs or existing products without separate project approval.

## Phase A — Foundation implementation (1 active item)

| Task | Scope / gate | Status |
| --- | --- | --- |
| [EDB-FDN-001](tasks/EDB-FDN-001.md) | Reusable module/internal ncruces integration, exact pins, format marker, minimal catalog with optional Database Description, UUIDv7 primitive, private managed directory and owner lock, explicit lifecycle/admission, WAL/FULL, minimal CRUD/Tx/concurrency/crash/backup smoke, CGO-free builds, Git/evidence — 6 checkpoints, 30 AC | AUTHORIZED / NOT STARTED |

Historical EDB-POC-001, EDB-POC-002, EDB-POC-003, EDB-POC-004 and EDB-GATE-001: **CANCELLED / SUPERSEDED (never started)** per ADR-140. No execution, comparative harness or alternate driver fallback.

## Phase B — Core P0 (8 planned implementation stages)

All depend transitively on accepted EDB-FDN-001 and each previous stage accepted, unless later explicitly re-planned. Contracts named here are mandatory; code design/signatures, optimizations and budgets must be derived in each stage TZ. Public experimental APIs not marked stable until release. Each Core task includes unit/integration/negative tests for changed scope, race where supported, vet, metadata and reproducible evidence.

| Task | Scope / ADR mapping | Exit evidence |
| --- | --- | --- |
| EDB-CORE-001 | Extend FDN module/internal engine; go-ioerrors, public Options/lifecycle and owned files; full catalog registries, stable typed UUIDv7 Database/Namespace/Collection/Record identities, versioned schema descriptors/fingerprint, schema builder/type system, manifest composition/structural fingerprint, explicit bootstrap and compatibility binding, strict base types, versioned typed codecs/registry, optional Namespace/Collection/Schema/Field descriptions per ADR-152, bounded basic typed CRUD and typed handles (ADR-011–030, 101, 120–122, 179); single minimal internal mutation executor (ADR-153–156), no final API stability claim | Create/Open explicit, no silent reset; type/codec/schema/identity and path permission tests, root dependency/cgo checks |
| EDB-CORE-002 | Native indices and manifest/physical index agreement, declared codec operator/index capability checks, optional index descriptions, bounded typed query compiler, visibility hook, keyset cursors, Tx/ReadTx/WriteTx/CAS/Batch/admission, conditional mutations/no-op, bounded GetMany, atomic GetOrCreate (ADR-180, 184–187), known commit/rollback/unknown, confirmed post-commit boundary, transactional guards, common executor and shared admission (ADR-031–059, 150, 153–159) | Independent query oracle; scope/uniqueness/null/missing/compound, atomic multi-collection, CAS/ABA, ordered batch rollback, GetMany missing semantics, concurrent unique GetOrCreate, no-op and cancellation/errors/unknown outcome; no Watch implementation |
| EDB-CORE-003 | Durable WAL/FULL, verified per-connection config and pool, disk/RAM budgets, coordinated checkpoint/maintenance/health snapshot, fail-closed open/crash/error mapping (ADR-070–078, 101, 123) | Typed maintenance and safe admission, long reader/space/I/O cases, safe close/connection recycling and documented limitations |
| EDB-CORE-004 | Absolute TTL, trusted clock, visibility across all read paths, CAS Touch/Consume, bounded indexed cleanup via common mutation executor sharing writer; no foreground implicit TTL renewal (ADR-060–069) | Expiry/clock/restart/ABA/unique re-use, consume race and cleanup/resource evidence; no mandatory new SDK |
| EDB-CORE-005 | Security and Protected Fields, strict query/path restrictions, standard AEAD candidate, AAD, injected KeyProvider, independent key-use accounting, bounded key lifecycle primitive and fail-closed crypto through common mutation executor (ADR-100–109) | No plaintext via ordinary API/SQL/WAL/logs, wrong key/tag/context failure, provider readiness and nonce policy. Full protected re-encryption workflow gated on verified backup + migration lifecycle in 006/007; no Blind Index/Advanced KMS |
| EDB-CORE-006 | **Native Backup / Verify / Restore / Logical Export / Import / Recovery in root** (ADR-110–119, 108); complete local immutable artifact, optional artifact description and descriptive catalog export policy, online/quiesced, trust/verification, isolated restore, offline crash-safe replacement inside stable owned directory, new UUIDv7 generation, TTL/key/security and staged import reusing applicable mutation invariants | Standalone API usable without optional modules; concurrent backup consistent, restore drill, artifact verification/faults, stale CAS fence, absolute TTL, protected export modes, no auto reset/overwrite; restore readiness requires caller reconciliation |
| EDB-CORE-007 | Explicit Migration Manager, controlled additive Provision/Schema Diff and compatibility plan, optional descriptor description, immutable plans/fingerprints, verified exact-source backup from 006, atomic bounded steps/ledger, strict schema/codec/index evolution, generation/revision semantics, bounded offline re-encryption workflow from 005, no resumable stage (ADR-090–099, 105) | Rehearsal, dry-run, migration/backup ordering, crash/unknown/compatibility, key retirement/restore test; no implicit schema change, no destructive defaults |
| EDB-CORE-008 | IOFabric integration (ADR-120–129): isolated health/runtime/telemetry/resource/secrets optional Go modules, ioconfig mapping/example, native diagnostics/testkit and documentation | Separate consumer graphs and versions, resource all-guard CAS/existing semantics, lifecycle ownership, sanitized bounded telemetry, key provider/secret policy; root standalone, no mandatory external runtime, no Watch/P1 |

## Phase C — QA / release (5 planned items)

| Task | Prerequisite | Scope / mandatory closure |
| --- | --- | --- |
| EDB-QA-001 | Core 001–008 accepted | Complete accepted P0 conformance matrix, race/fuzz/negative and query semantics; concurrency, CAS/TTL and no partial writes; P1 boundary proof |
| EDB-QA-002 | QA-001 accepted | Focused failure/recovery cases for actual P0 implementation, migration, protected fields, backup publication and restore cutover; verified recovery and no silent reset |
| EDB-QA-003 | QA-002 accepted | Representative actual EDB resource/durability checks, CGO-free builds and native runtime smoke on amd64/arm64, actual supported FS/target limitations, reproducibility; no comparative driver benchmarks or claims beyond evidence |
| EDB-QA-004 | QA-003 accepted | Security/compatibility/license/SBOM, module graph/version matrix, developer/user/API docs, examples/testkit, release hardening; independent cumulative review and all mandatory findings closed, release candidate approved |
| EDB-REL-001 | QA-004 + separate release approval | Publish root v0.1.0 then independent supported adapters against approved root; immutable tags/provenance, module checksums and cold consumers GOWORK=off without replace, normal/race/vet as applicable, actual remote tag+commit identity and readback. Publication and Owner Acceptance separate; no automatic tag beforehand |

Result: 14 active P0-path items (1 Foundation + 8 Core + 5 QA/release); 5 former PoC/Gate IDs cancelled. Six independent P1 stages remain. FDN authorized, execution NOT STARTED; all other active tasks NOT STARTED, require separate authorization. Core/QA AC drafted for their own implementation scope.

## Phase D — six independent P1 stages (after qualified P0 release)

| ID | Stage | Prerequisites / boundary |
| --- | --- | --- |
| EDB-P1-001 | Multikey | ADR-036–037; bounded scalar array projections in same Tx, dedup/TTL/CAS/query equivalence; object array correlation/unique/composite separately assessed |
| EDB-P1-002 | RAM-only Database | ADR-079; explicit volatile mode, no durable commit, no silent disk/RAM switch |
| EDB-P1-003 | Watch / ChangeSet | ADR-080–089; bounded process-local commit notifications, epoch/resync, no durable CDC/outbox |
| EDB-P1-004 | Resumable Migration | ADR-098; large offline shadow generation, restart/cutover/failure qualification, not rolling mixed schema |
| EDB-P1-005 | Blind Index | ADR-106; explicitly opt-in equality, leakage, HMAC domain/collision/rotation semantics, no generic protected-field search |
| EDB-P1-006 | Advanced Key Management | ADR-105; separate KMS/TPM/envelope/KEK-DEK/rewrap/resumable re-encryption qualification, no dependency on Blind Index launch |

P1 numbering is identity not mandatory total order; owner selects work independently; shared key contracts and actual dependencies qualify before execution. No P1 code or release tags in P0 merely because architecture is accepted.

## Additional tooling and deferred research (not mandatory stages)

- **ioedb-cli** (ADR-151): interactive query and meta/admin console, read-only by default, public API only, offline under ownership or verified artifacts; future optional local active-owner transport. Syntax and dedicated implementation stage to be separately approved after Core; does not add a P0 FDN deliverable.
- Application Bootstrap/Schema Manifest accepted in ADR-160–168; Codec Extension Contract accepted in ADR-169–178; Practical CRUD API accepted in ADR-179–188 (P1 DX backlog: Patch/Singleton/KV/UpdateFunc; later chunking/receipts/array ops; no new mandatory stage), Data Integrity/Relationships pending discussion; Unified Mutation Pipeline accepted in ADR-153–159; no new mandatory work from discussion alone. ADR-152 Description is scoped to existing FDN/Core tasks, no additional stage.

- [Native Backup API follow-up](architecture/BACKUP-API-DISCUSSION.md) — P0 local API mandatory by ADR-110–119/CORE-006; **future embedded backup scheduling / local retention convenience** separately discuss, with app-owned scheduling/retention current normative contract. No automatic backup/deletion or restore from config unless explicitly approved by subsequent ADR. Incremental/differential/PITR, live merge, salvage/manual recovery research, external artifact bridge independent. No blocking P0 by extra automation.
- FTS5, advanced query/projection/aggregation, broader multikey; optional hardware/whole-file security and future storage integrations only after use-case/qualification.
- Any Store v2, BadgerDB and alternate RAM engines are not mandatory release implementations. Production integration ioKeryx/Corax/Kleis/Synodos/Thesa is separate scope and gate.

## Current authorization

ADR-140–188 and roadmap/spec updates approved; EDB-FDN-001 implementation authorized. No runtime execution or tests implied by this documentation commit. Execute FDN only, publish evidence and stop with Owner Acceptance PENDING. No separate PoC, CORE-001 auto-launch, release/tag or product changes.
