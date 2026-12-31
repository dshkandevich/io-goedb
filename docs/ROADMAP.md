# go-ioedb — Foundation Roadmap v1.0

Date 2026-12-31. Status: **PLANNING BASELINE / NOT STARTED**. Owner accepted ADR-130–139 and requested consolidation, roadmap and EDB-FDN-001 specification, not execution. [Foundation Design v1.0](architecture/EDB-FOUNDATION-DESIGN.md), [ADR Register](architecture/ADR-REGISTER.md), [EDB-FDN-001](tasks/EDB-FDN-001.md). One production engine/driver after EDB-GATE-001; SQLite/modernc remains primary candidate, ncruces mandatory challenger. Root mandatory IOFabric dependency go-ioerrors only. No public module path/version, pins, hardware or production performance claims until qualified. All tasks NOT STARTED; no Go module/code/PoC/tests/benchmarks/VM launched in this publication.

## Rules and dependency graph

- This roadmap fixes task identities, ordering and gates, not implementation authorization or effort estimate. Every execution gets approved written TZ (scope/prerequisites/AC/checkpoints), explicit owner launch, pre-sync, atomic commits/push and readback. Technical status separate from owner acceptance. A checkpoint reports evidence and PASS/PARTIAL/FAIL/BLOCKED/NOT_APPLICABLE (conditional only with justification); subsequent dependent stages stop on mandatory FAIL/BLOCKED. No skipped required test counted PASS; never alter evidence to make gates pass. Keep previously failed attempts referenced. After owner acceptance, next task still requires authorization; no chain auto-launch.
- EDB-FDN-001 is design/read-only source preflight, not PoC. C0 technical completion + owner approval freezes test contract, pins, target profiles/thresholds, then separate gate to execute only named PoC. C1–C8 from §30.8 map to subsequent tasks. Full P0 conformance belongs to Core and QA, deployment-specific power/storage qualification belongs to target product gate. Do not equate PoC with release.
- Core 001–004 preserve IDs; old draft CORE-005 (Backup+Migrations) and CORE-006 (Integrations incl. Watch) never executed and are renumbered/split 005 Security, 006 Backup, 007 Migrations, 008 Integration. Controlled scope split supplies Security before Backup and Backup before Migration; Watch moved out of Core in accordance with ADR-080. No deletion/rewriting of accepted decision.
- Git docs include task/status/ADR/test mapping in future increments; large traces/DBs/VM images external checksummed evidence (not source). No secrets/real production workloads. Do not change upstream go-libs or existing products without separate project approval.

## Phase A — Foundation / engine qualification (6 planned items, one conditional)

| Task | Prerequisite | Scope and exit gate | Status |
| --- | --- | --- | --- |
| [EDB-FDN-001](tasks/EDB-FDN-001.md) | explicit start | Docs/preflight C0: immutable ADR/AC mapping, candidate pins/provenance, hardware/test profiles, budgets, harness/fault plan, PoC task drafts, approval packet | NOT STARTED; TZ READY |
| EDB-POC-001 | C0 owner acceptance + explicit start | C1 capabilities/build/smoke amd64/arm64; C2 same hybrid vertical slice modernc and ncruces; C3 paired conformance/benchmark and controlled layout/cache sensitivity | NOT STARTED |
| EDB-POC-002 | qualified comparative contract and applicable C1–C3 results | C4 bbolt raw native KV vs equivalent minimum JSON/index/CAS/TTL; BadgerDB only separately justified; no full provider implementation | NOT STARTED |
| EDB-POC-003 | measured unresolved RAM need and explicit approval | C5 optional RAM control: if no demonstrated need, owner-recorded NOT_APPLICABLE, not PASS; RAM-only production still P1 | NOT STARTED / CONDITIONAL |
| EDB-POC-004 | approved candidates from prior stages and C5 disposition | C6 systematic fault/durability/cross-arch/resource/soak; C7 backup/migration/security primitives, no production API claim; independent oracle and real distinction process/VM/media | NOT STARTED |
| EDB-GATE-001 | C1–C7 evidence/dispositions | C8 decision packet with all applicable AC and blockers; no performance compensation for correctness; owner selects exact engine/driver/pins/scope; rejects or blocks alternatively | NOT STARTED |

If a candidate fails, allowed remaining candidate comparisons proceed only within authorized scope; dependent steps for failed candidate halt. Required ARM or storage fault evidence absent = honest PARTIAL/BLOCKED, no claim of qualification. If neither candidate passes, stop; no implicit bbolt fallback.

## Phase B — Core P0 (8 planned implementation stages)

All depend transitively on approved EDB-GATE-001 and each previous stage accepted, unless later explicitly re-planned. Contracts named here are mandatory; code design/signatures, optimizations and budgets must be derived in each stage TZ. Public experimental APIs not marked stable until release. Each Core task includes unit/integration/negative tests for changed scope, race where supported, vet, metadata and reproducible evidence.

| Task | Scope / ADR mapping | Exit evidence |
| --- | --- | --- |
| EDB-CORE-001 | Root/module scaffolding after engine selection; go-ioerrors, Options/lifecycle and owned files; catalog, stable Database/Namespace/Collection/Record identity, schema builder/type system, codecs, bounded basic typed CRUD (ADR-011–030, 101, 120–122); provisional internal write path, no final API stability claim | Create/Open explicit, no silent reset; type/codec/schema/identity and path permission tests, root dependency/cgo checks |
| EDB-CORE-002 | Native indices, bounded typed query compiler, visibility hook, keyset cursors, Tx/ReadTx/WriteTx/CAS/Batch/admission, known commit/rollback/unknown, confirmed post-commit boundary (ADR-031–059) | Independent query oracle; scope/uniqueness/null/missing/compound, atomic multi-collection, CAS/ABA, cancellation/errors/unknown outcome; no Watch implementation |
| EDB-CORE-003 | Durable WAL/FULL, verified per-connection config and pool, disk/RAM budgets, coordinated checkpoint/maintenance/health snapshot, fail-closed open/crash/error mapping (ADR-070–078, 101, 123) | Typed maintenance and safe admission, long reader/space/I/O cases, safe close/connection recycling and documented limitations |
| EDB-CORE-004 | Absolute TTL, trusted clock, visibility across all read paths, CAS Touch/Consume, bounded indexed cleanup sharing writer; no foreground implicit TTL renewal (ADR-060–069) | Expiry/clock/restart/ABA/unique re-use, consume race and cleanup/resource evidence; no mandatory new SDK |
| EDB-CORE-005 | Security and Protected Fields, strict query/path restrictions, standard AEAD candidate, AAD, injected KeyProvider, independent key-use accounting, bounded key lifecycle primitive and fail-closed crypto (ADR-100–109) | No plaintext via ordinary API/SQL/WAL/logs, wrong key/tag/context failure, provider readiness and nonce policy. Full protected re-encryption workflow gated on verified backup + migration lifecycle in 006/007; no Blind Index/Advanced KMS |
| EDB-CORE-006 | **Native Backup / Verify / Restore / Logical Export / Import / Recovery in root** (ADR-110–119, 108); complete local immutable artifact, online/quiesced, trust/verification, isolated restore, offline crash-safe replacement, new generation, TTL/key/security and staged import | Standalone API usable without optional modules; concurrent backup consistent, restore drill, artifact verification/faults, stale CAS fence, absolute TTL, protected export modes, no auto reset/overwrite; restore readiness requires caller reconciliation |
| EDB-CORE-007 | Explicit Migration Manager, immutable plans/fingerprints, verified exact-source backup from 006, atomic bounded steps/ledger, strict schema/codec/index evolution, generation/revision semantics, bounded offline re-encryption workflow from 005, no resumable stage (ADR-090–099, 105) | Rehearsal, dry-run, migration/backup ordering, crash/unknown/compatibility, key retirement/restore test; no implicit schema change, no destructive defaults |
| EDB-CORE-008 | IOFabric integration (ADR-120–129): isolated health/runtime/telemetry/resource/secrets optional Go modules, ioconfig mapping/example, native diagnostics/testkit and documentation | Separate consumer graphs and versions, resource all-guard CAS/existing semantics, lifecycle ownership, sanitized bounded telemetry, key provider/secret policy; root standalone, no mandatory external runtime, no Watch/P1 |

## Phase C — QA / release (5 planned items)

| Task | Prerequisite | Scope / mandatory closure |
| --- | --- | --- |
| EDB-QA-001 | Core 001–008 accepted | Complete accepted P0 conformance matrix, race/fuzz/negative and query semantics; concurrency, CAS/TTL and no partial writes; P1 boundary proof |
| EDB-QA-002 | QA-001 accepted | Systematic independent fault/crash model for actual P0 implementation, migration, protected fields, backup publication and restore cutover; verified recovery and no silent reset |
| EDB-QA-003 | QA-002 accepted | Same durability/resource budgets, representative Edge/Balanced/Server profiles, CGO-free native amd64/arm64, actual supported FS/target limitations, reproducibility; no claims beyond evidence |
| EDB-QA-004 | QA-003 accepted | Security/compatibility/license/SBOM, module graph/version matrix, developer/user/API docs, examples/testkit, release hardening; independent cumulative review and all mandatory findings closed, release candidate approved |
| EDB-REL-001 | QA-004 + separate release approval | Publish root v0.1.0 then independent supported adapters against approved root; immutable tags/provenance, module checksums and cold consumers GOWORK=off without replace, normal/race/vet as applicable, actual remote tag+commit identity and readback. Publication and Owner Acceptance separate; no automatic tag beforehand |

Result: 19 planned P0-path items (6 Foundation/PoC/Gate + 8 Core + 5 QA/release); 18 non-conditional + optional EDB-POC-003. Some tasks are gates/design, not implementation sprints. All are NOT STARTED. Concrete Core/QA task AC are drafted after gate, not executed or fabricated now.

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

## Deferred research / discussion (not mandatory stages)

- [Native Backup API follow-up](architecture/BACKUP-API-DISCUSSION.md) — P0 local API mandatory by ADR-110–119/CORE-006; **future embedded backup scheduling / local retention convenience** separately discuss, with app-owned scheduling/retention current normative contract. No automatic backup/deletion or restore from config unless explicitly approved by subsequent ADR. Incremental/differential/PITR, live merge, salvage/manual recovery research, external artifact bridge independent. No blocking P0 by extra automation.
- FTS5, advanced query/projection/aggregation, broader multikey; optional hardware/whole-file security and future storage integrations only after use-case/qualification.
- Any Store v2, BadgerDB and alternate RAM engines are not mandatory release implementations. Production integration ioKeryx/Corax/Kleis/Synodos/Thesa is separate scope and gate.

## Current authorization

Only documentation publication requested. EDB-FDN-001 specification prepared; FDN execution, PoC, implementation, build, benchmark, environment creation, tests and release are NOT STARTED and not authorized by roadmapping. Next: owner reviews task and separately authorizes EDB-FDN-001 only. End that execution with evidence and Owner Acceptance PENDING; do not start EDB-POC-001 automatically.
