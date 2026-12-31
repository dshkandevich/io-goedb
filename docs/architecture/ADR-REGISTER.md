# go-ioedb — Consolidated ADR Register v2.1

Date 2026-12-31. Source: [Foundation Design v2.1](EDB-FOUNDATION-DESIGN.md). **217 unique IDs, ADR-001 through ADR-217, no gaps.** ADR-011–217 accepted by owner (207); initial ADR-001–010 original statuses preserved. ADR-140 supersedes comparison-only clauses; ADR-141–151 refine format, identity (UUIDv7), ownership/lifecycle and CLI; ADR-152 accepts descriptive metadata policy; ADR-153–159 refine unified mutation execution; ADR-160–168 accept application Manifest/bootstrap; ADR-169–178 accept Codec Extension Contract; ADR-179–188 accept Practical CRUD API & Developer Experience; ADR-189–198 accept Data Integrity, Constraints & Relationships; ADR-199–208 accept Revision History, Watch & Audit Integration; ADR-209–215 accept final BackupManager/CLI/operational boundaries; ADR-216–217 close F-01/F-02 of accepted review; original history retained. ncruces selected; implementation authorized but NOT STARTED (docs audit accepted, hold released); no runtime qualification claim.

Canonical source is the corresponding numbered section of Foundation Design; this register provides the exact decision summary, not a substitute for its detailed constraints. If discrepancy exists, stop and resolve via explicit ADR; do not silently override. P1 acceptance means design intent/priority, not launch authorization. Exact pins remain to be established in FDN; numerical budgets remain provisional, driver selected by ADR-140. 

| Range | Area | Source |
| --- | --- | --- |
| ADR-001–011 | Initial foundation and Hybrid Model | §2–3 |
| ADR-012–023 | Hierarchy | §18 |
| ADR-024–030 | Schema & Type System | §19 |
| ADR-031–039 | Index Management | §20 |
| ADR-040–049 | Query Engine | §21 |
| ADR-050–059 | Transactions / Concurrency | §22 |
| ADR-060–069 | TTL | §23 |
| ADR-070–079 | Resource Management / WAL | §24 |
| ADR-080–089 | Watch | §25 |
| ADR-090–099 | Migrations | §26 |
| ADR-100–109 | Security | §27 |
| ADR-110–119 | Backup / Restore / Logical Export / Recovery | §28 |
| ADR-120–129 | IOFabric Integration | §29 |
| ADR-130–139 | Historical Engine Qualification (comparison superseded) | §30 |
| [ADR-140](ADR-140.md) | Final selection and direct implementation | [ADR-140](ADR-140.md) / §32 |
| ADR-141–151 | Format/catalog/UUIDv7/ownership/interactive CLI | [ADR-141–151](ADR-141-151.md) / §33 |
| [ADR-152](ADR-152.md) | Description & descriptive metadata | §34 |
| ADR-153–159 | Unified Mutation Pipeline | [ADR-153–159](ADR-153-159.md) / §35 |
| ADR-160–168 | Application Bootstrap & Schema Manifest | [ADR-160–168](ADR-160-168.md) / §36 |
| ADR-169–178 | Codec Extension Contract & Infrastructure Types | [ADR-169–178](ADR-169-178.md) / §37 |
| ADR-179–188 | Practical CRUD API & Developer Experience | [ADR-179–188](ADR-179-188.md) / §38 |
| ADR-189–198 | Data Integrity, Constraints & Relationships | [ADR-189–198](ADR-189-198.md) / §39 |
| ADR-199–208 | Revision History, Watch / ChangeSet & Audit Integration | [ADR-199–208](ADR-199-208.md) / §40 |
| ADR-209–215 | Final Architecture Baseline | [ADR-209–215](ADR-209-215.md) / §41 |
| ADR-216–217 | Review Findings Closure | [ADR-216–217](ADR-216-217.md) / §42 |

## Initial decisions (original statuses preserved)

| ADR | Decision | Original status | Resolution/reference |
| --- | --- | --- | --- |
| ADR-001 | Название `go-ioedb`, самостоятельная библиотека IOFabric | Согласовано владельцем | Name accepted; README |
| ADR-002 | SQLite как основной кандидат embedded-движка | Согласовано владельцем | Final SQLite selection; ADR-140 |
| ADR-003 | `modernc.org/sqlite` как основной кандидат Go-драйвера без CGO | Согласовано владельцем | Superseded by ncruces selection; ADR-140 |
| ADR-004 | Полное In-Memory хранение не является обязательным | Согласованное направление | ADR-079/140: RAM-only P1, no control |
| ADR-005 | `ncruces/go-sqlite3` — альтернативный драйвер для сравнения | Предложено | ADR-140: selected sole driver |
| ADR-006 | bbolt — лёгкая контрольная реализация, go-memdb — опциональный RAM-инструмент | Предложено | ADR-140: controls excluded |
| ADR-007 | Any Store v2 — наблюдение/эксперимент, без доверия критичным данным до квалификации | Предложено по итогам анализа | ADR-130: outside critical path |
| ADR-008 | Один основной production provider после Foundation Gate, без обязательной поддержки нескольких движков | Предложено | ADR-140: sole driver selected; no separate gate |
| ADR-009 | `go-ioresource` остаётся независимой моделью, интеграция через опциональный адаптер | Согласованное направление | ADR-126: optional first-class P0 adapter |
| ADR-010 | Существующие архитектуры ioKeryx, ioSynodos, ioCorax и иных продуктов не пересматриваются автоматически | Ограничение scope | ADR-129: application-owned adoption; no automatic migration |

## ADR-011–011 — Initial foundation and Hybrid Model (§2–3)

| ADR | Decision | Status |
| --- | --- | --- |
| ADR-011 | Hybrid Document Model: JSON payload, метаданные в SQL-колонках, отдельная физическая таблица на коллекцию, нативные индексы SQLite, транзакции между коллекциями одной базы, без собственного ORM и движка | ACCEPTED (владелец) |

## ADR-012–023 — Hierarchy (§18)

| ADR | Decision | Status |
| --- | --- | --- |
| ADR-012 | Четыре уровня Database / Namespace / Collection / Record | ACCEPTED |
| ADR-013 | Один persistent Database — один основной SQLite-файл в managed directory (ADR-147) | ACCEPTED |
| ADR-014 | Независимые Database в одном приложении | ACCEPTED |
| ADR-015 | Плоский Namespace с собственным UUIDv7 (ADR-145) | ACCEPTED |
| ADR-016 | Typed Collection с отдельной таблицей; физический layout уже принят ADR-011 | ACCEPTED |
| ADR-017 | Логические имена отдельно от физических имён | ACCEPTED |
| ADR-018 | Record Envelope, независимый от payload | ACCEPTED |
| ADR-019 | Автоматический либо явный строго UUIDv7 Record ID (ADR-145; ранее произвольная строка superseded) | ACCEPTED |
| ADR-020 | Обязательный Revision/CAS, защита от ABA | ACCEPTED (детализация P0) |
| ADR-021 | TTL записи плюс default policy коллекции | ACCEPTED |
| ADR-022 | Встроенный System Catalog | ACCEPTED |
| ADR-023 | Явное создание, открытие, schema changes | ACCEPTED |

## ADR-024–030 — Schema & Type System (§19)

| ADR | Decision | Status |
| --- | --- | --- |
| ADR-024 | Hybrid schema definition: Go struct + отдельный Schema Builder (вариант B) | ACCEPTED |
| ADR-025 | Immutable persisted descriptor, stable JSON contract + version + fingerprint | ACCEPTED |
| ADR-026 | Строгий ограниченный portable type system и versioned codecs | ACCEPTED |
| ADR-027 | Required, optional, nullable, default — независимые политики | ACCEPTED |
| ADR-028 | Единый validation pipeline для typed/raw/import и transactional guards | ACCEPTED |
| ADR-029 | Explicit schema migration; unknown/drift schema fail closed | ACCEPTED |
| ADR-030 | Schema introspection; никакого ORM, schema-less core или произвольного SQL API v0.1 | ACCEPTED |

## ADR-031–039 — Index Management (§20)

| ADR | Decision | Status |
| --- | --- | --- |
| ADR-031 | Native SQLite indexing; mandatory PK/system TTL and explicit declared secondary indexes | ACCEPTED |
| ADR-032 | Versioned Index Descriptor in Schema Builder/catalog, stable IndexID, explicit lifecycle | ACCEPTED |
| ADR-033 | Canonical typed field paths and expression generator for DDL/query; expression native baseline | ACCEPTED |
| ADR-034 | Single/unique/composite/nested scalar/sort indexes in P0 | ACCEPTED |
| ADR-035 | Explicit presence/collation/partial predicates and unique/TTL semantics, no time-dependent index | ACCEPTED |
| ADR-036 | Scalar multikey as P1 SQLite projections; atomic maintenance and bounded fan-out | ACCEPTED |
| ADR-037 | Object array correlation separately; composite/unique multikey deferred | ACCEPTED |
| ADR-038 | Explicit index migration/rebuild, drift detection, plan diagnostics and qualification | ACCEPTED |
| ADR-039 | FTS5 optional P1; spatial/vector/custom index engine out of v0.1 scope | ACCEPTED |

## ADR-040–049 — Query Engine (§21)

| ADR | Decision | Status |
| --- | --- | --- |
| ADR-040 | Typed Collection Query Builder + immutable validated AST; no arbitrary SQL/ORM | ACCEPTED |
| ADR-041 | Shared schema/path/type/SQL expression compiler and parameter binding; SQLite planner | ACCEPTED |
| ADR-042 | Explicit operator matrix and two-valued predicate semantics, missing/null distinct | ACCEPTED |
| ADR-043 | Mandatory visibility/TTL outside user AST; one collection scope per query | ACCEPTED |
| ADR-044 | Nested scalar + bounded array membership/correlated Any; Multikey acceleration P1 | ACCEPTED |
| ADR-045 | Deterministic sorting and ID tie-breaker; forward keyset pagination primary | ACCEPTED |
| ADR-046 | Versioned validated cursor; per-page snapshot by default; bounded explicit ReadTx for snapshot | ACCEPTED |
| ADR-047 | Bounded query execution, explicit scan policy, cancellation and safe diagnostics | ACCEPTED |
| ADR-048 | Typed Get/Find/FindFirst/FindOne/Exists/Count and bounded Iterate; no implicit count/bulk mutation | ACCEPTED |
| ADR-049 | Projection/aggregate/advanced search P1 by use case; no cross-DB joins/custom optimizer v0.1 | ACCEPTED |

## ADR-050–059 — Transactions / Concurrency (§22)

| ADR | Decision | Status |
| --- | --- | --- |
| ADR-050 | WAL baseline with single active writer per Database, bounded concurrent readers and explicit P0 owner contract | ACCEPTED |
| ADR-051 | Context-aware bounded writer admission and backpressure; shared maintenance admission | ACCEPTED |
| ADR-052 | ReadTx/WriteTx callback API; same pinned connection, transaction-bound collections, no nested/escalation P0 | ACCEPTED |
| ADR-053 | Atomic multi-collection/namespace mutations in one DB; rollback on failure/panic and poisoned Tx | ACCEPTED |
| ADR-054 | Durable acknowledgement after confirmed commit; explicit known rollback vs unknown outcome, no callback replay | ACCEPTED |
| ADR-055 | Mandatory guarded mutation (CAS / expected absence); opaque non-reused Revision, ABA/restore protection | ACCEPTED |
| ADR-056 | Atomic ordered bounded Batch; separate explicit non-atomic/import semantics | ACCEPTED |
| ADR-057 | Snapshot isolation and bounded read lifetime; no implicit long-lived snapshot cursor; TTL reference policy detailed next | ACCEPTED |
| ADR-058 | Explicit lifecycle/cancellation/error mapping and resource/health metrics | ACCEPTED |
| ADR-059 | After-commit notifications only, no exactly-once external effect; optional application idempotency/outbox | ACCEPTED |

## ADR-060–069 — TTL (§23)

| ADR | Decision | Status |
| --- | --- | --- |
| ADR-060 | Absolute nullable per-record ExpiresAt; logical expiration independent of physical cleanup | ACCEPTED |
| ADR-061 | Collection TTL policy and explicit insert-time default/override, never renew on restart | ACCEPTED |
| ADR-062 | CAS-protected Touch/Set/Clear expiry, preserve expiry on Update; no implicit sliding reads P0 | ACCEPTED |
| ADR-063 | Central TTL visibility guard on all ordinary queries and explicit snapshot/write time contract | ACCEPTED |
| ADR-064 | Injectable clock, in-process nondecreasing reference, restart floor candidate, strict fail-closed time policy and no false guarantees | ACCEPTED |
| ADR-065 | Single bounded indexed TTL worker per Database and explicit cleanup API sharing writer admission | ACCEPTED |
| ADR-066 | Transactional expired ID/unique reuse with native constraints and safe conflict fallback | ACCEPTED |
| ADR-067 | Atomic CAS/TTL-protected Consume with confirmed commit result; no exactly-once external side effects | ACCEPTED |
| ADR-068 | Cleanup metadata/metrics/after-commit notification; TTL not external revocation/audit/secure erase | ACCEPTED |
| ADR-069 | Explicit TTL qualification (clock, restart, concurrency, crash, restore, resources); no async sliding P0 | ACCEPTED |

## ADR-070–079 — Resource Management / WAL (§24)

| ADR | Decision | Status |
| --- | --- | --- |
| ADR-070 | Persistent WAL/FULL default, resource profile separate from durability; no silent downgrade or alternate storage | ACCEPTED |
| ADR-071 | Per-connection page cache and bounded pool, no mandatory whole-DB RAM/cache, explicit advisory memory accounting | ACCEPTED |
| ADR-072 | Edge/Balanced/Server/Custom profile candidates; app-level process budget, no global runtime overrides | ACCEPTED |
| ADR-073 | Controlled local file layout/page size and verified connection PRAGMAs; mmap off baseline, bounded temp workload | ACCEPTED |
| ADR-074 | Coordinated auto-checkpoint/PASSIVE baseline, managed modes explicit, no manual WAL/SHM deletion | ACCEPTED |
| ADR-075 | WAL pressure and long-reader controls, physical vs logical WAL telemetry, no false hard cap | ACCEPTED |
| ADR-076 | Main DB page ceiling + disk reserve/admission, explicit quota/ENOSPC/IO failure policy | ACCEPTED |
| ADR-077 | Reuse freelist, auto_vacuum NONE candidate; incremental opt-in, full VACUUM explicit qualified maintenance | ACCEPTED |
| ADR-078 | Bounded maintenance scheduler and typed diagnostics/optimization/integrity operations; no automatic destructive repair | ACCEPTED |
| ADR-079 | RAM-only SQLite separate P1 mode with explicit volatile semantics and qualified lifecycle; resource benchmarks/gates | ACCEPTED |

## ADR-080–089 — Watch (§25)

| ADR | Decision | Status |
| --- | --- | --- |
| ADR-080 | Process-local optional Watch/ChangeSet P1; P0 commit integration boundary only, not durable CDC/event bus | ACCEPTED |
| ADR-081 | Confirmed post-commit publication, discard rollback, unknown outcome -> resync; notification failure cannot change confirmed commit | ACCEPTED |
| ADR-082 | Per-Database runtime epoch and local commit ordering/sequence; no resume, history or cross-DB ordering | ACCEPTED |
| ADR-083 | Atomic metadata-only net ChangeSet per transaction with explicit filtered projection and scope invalidation for oversized/ambiguous detail | ACCEPTED |
| ADR-084 | Stable-ID Database/Namespace/Collection/Record subscription scope, default coalesced invalidation and opt-in detailed Changes; typed local pull API | ACCEPTED |
| ADR-085 | Bounded capture, queues, subscriptions and dispatch; nonblocking producer, explicit sticky resync on loss; no silent drop of detail | ACCEPTED |
| ADR-086 | Subscribe-before-read reconciliation, dirty generation, fresh snapshot on resync/reopen; no exact snapshot/stream barrier or durable cursor | ACCEPTED |
| ADR-087 | TTL visibility independent of Watch; Expired only on confirmed cleanup; structural changes invalidate and physical maintenance is silent | ACCEPTED |
| ADR-088 | Subscription lifecycle, cancellation, shutdown, scope and payload privacy, bounded diagnostics and qualification | ACCEPTED |
| ADR-089 | Business reconciliation and durable outbox owned by application; optional IOFabric adapters, no built-in reliable delivery/network broker | ACCEPTED |

## ADR-090–099 — Migrations (§26)

| ADR | Decision | Status |
| --- | --- | --- |
| ADR-090 | Independent library, engine, system format, collection schema, index manifest, codec and revision/version contracts | ACCEPTED |
| ADR-091 | Explicit compatibility matrix and fail-closed Open/Register/Inspect; no implicit upgrade/downgrade/reset | ACCEPTED |
| ADR-092 | Separate Migration Builder/Registry, immutable source/target-bound plan and typed deterministic transforms; system vs application responsibilities | ACCEPTED |
| ADR-093 | Read-only preflight/dry-run, exclusive Database maintenance admission, verified consistent recovery artifact and explicit destructive approval | ACCEPTED |
| ADR-094 | P0 bounded atomic migration step with catalog/records/indexes/ledger together; no implicit chunking/mixed schemas; explicit multi-step progress | ACCEPTED |
| ADR-095 | Preserve identity/CreatedAt/ExpiresAt, fresh Revision for rewritten payload/envelope; defined UpdatedAt, stale handle/cursor/CAS guards and strict target validation | ACCEPTED |
| ADR-096 | Immutable applied migration ledger, plan identity/fingerprint conflict detection and explicit outcome reconciliation; no automatic replay on unknown commit | ACCEPTED |
| ADR-097 | Forward-only default; rollback of uncommitted steps, validated restoration or separately approved correction after commit; no implicit downgrade | ACCEPTED |
| ADR-098 | Separate P1 resumable large offline shadow-generation migrations; no online mixed-schema/dual-write or rolling shared-file upgrade in initial scope | ACCEPTED |
| ADR-099 | Migration readiness/diagnostics and qualification across versions, resource limits, crash, compatibility and recovery; Watch integration only postcommit | ACCEPTED |

## ADR-100–109 — Security (§27)

| ADR | Decision | Status |
| --- | --- | --- |
| ADR-100 | Explicit threat model and layered security; application auth/RBAC, independent trust domains; full-file encryption separate research/OS deployment, no false guarantee | ACCEPTED |
| ADR-101 | Secure filesystem ownership/path/sidecar/temp/backup baseline, typed SQL/AST validation, restricted driver features and bounded inputs | ACCEPTED |
| ADR-102 | P0 schema-declared protected fields with explicit reveal/redaction/SecretRef semantics; no implicit plaintext fallback or public secret exposure | ACCEPTED |
| ADR-103 | Versioned standard AEAD codec (AES-256-GCM candidate), canonical stable-context AAD, nonce and global key-use policy, atomic integration | ACCEPTED |
| ADR-104 | Injected key provider, separated keys/Database domains and optional go-iosecrets resolver adapter; no raw key persisted or unbounded remote calls under writer | ACCEPTED |
| ADR-105 | Explicit active/historical key lifecycle and bounded P0 re-encryption, fail closed on key/crypto errors; P1 advanced KMS/envelope/resumable rotation | ACCEPTED |
| ADR-106 | No ordinary indexes/filters/sort on protected fields; optional equality-only Blind Index separate P1 with leakage and rotation qualification | ACCEPTED |
| ADR-107 | Reversible secrets vs external references vs password/token verifiers; auth and revocation business policies app-owned, no built-in Vault/IAM | ACCEPTED |
| ADR-108 | Confidential backup/export/recovery boundaries, privacy-preserving Watch/errors/metrics, no secure erase or Go memory zeroization guarantee | ACCEPTED |
| ADR-109 | Security qualification across file/driver/crypto/rotation/CAS/TTL/restore and performance; fail-closed readiness and documented limitations | ACCEPTED |

## ADR-110–119 — Backup / Restore / Logical Export / Recovery (§28)

| ADR | Decision | Status |
| --- | --- | --- |
| ADR-110 | Separate physical Backup/Restore, logical Export/Import and Recovery; local Database-level contracts, app-owned scheduling/retention/RPO/RTO | ACCEPTED |
| ADR-111 | Consistent complete physical backup via qualified SQLite Online Backup API; bounded online and quiesced modes, no live .db copy | ACCEPTED |
| ADR-112 | Versioned immutable artifact/manifest, bounded secure staging, durable no-replace publication and explicit authenticity policy | ACCEPTED |
| ADR-113 | Explicit verification levels, independent integrity/schema/codec/key checks and restore rehearsal; no false complete/verified status | ACCEPTED |
| ADR-114 | Restore to new path default; explicit offline replacement with fenced ownership, crash-recoverable cutover and retained previous evidence | ACCEPTED |
| ADR-115 | Fresh persistent restore generation fences stale CAS; absolute TTL, Watch resync, app-owned revocation/anti-resurrection, external key usage policy | ACCEPTED |
| ADR-116 | Versioned portable streaming logical export, explicit selection and completeness; redacted vs ciphertext-preserving recovery, no plaintext protected fields | ACCEPTED |
| ADR-117 | Validated staged import with schema/codec identity, rebuilt indexes, explicit recovery vs independent clone; no live implicit merge | ACCEPTED |
| ADR-118 | Normal WAL recovery, explicit corruption quarantine and verified restore; salvage/not-ready separate P1, no silent reset | ACCEPTED |
| ADR-119 | Fault/compatibility/security/resource qualification, operation reports and app-owned restore drills; incremental/PITR deferred | ACCEPTED |

## ADR-120–129 — IOFabric Integration (§29)

| ADR | Decision | Status |
| --- | --- | --- |
| ADR-120 | Minimal root: only go-ioerrors mandatory IOFabric dependency; programmatic use and native lifecycle independent of app stack | ACCEPTED |
| ADR-121 | First-class opt-in adapters as independently versioned nested Go modules; one-way dependency, no global init, explicit release/compatibility matrix | ACCEPTED |
| ADR-122 | go-ioerrors semantic codes/kinds/retry hints, safe causes/public projection; no transport mapping or automatic unknown-outcome retry | ACCEPTED |
| ADR-123 | Optional go-iohealth adapter, bounded side-effect-free state/checks, app selects aggregation and probes | ACCEPTED |
| ADR-124 | Optional go-ioruntime adapter, one lifecycle owner, drain/close/reload boundaries; no duplicated workers or implicit migration/restore | ACCEPTED |
| ADR-125 | Optional go-iosignal telemetry adapter with no-op default, caller-owned runtime and safe bounded hooks; not Watch/outbox/audit | ACCEPTED |
| ADR-126 | First-class optional go-ioresource persistence adapter: pure domain contracts, atomic all-condition CommitGuard/CAS, independent domain/storage versions, postcommit Resource Event semantics | ACCEPTED |
| ADR-127 | go-ioconfig application boundary and explicit options mapping; separate adapter only if real reusable code warrants, no YAML/reload in root | ACCEPTED |
| ADR-128 | Optional go-iosecrets resolver adapter, explicit qualified EDB KeyProvider/key-use policy remains independent; no claimed Vault/rotation/AEAD from resolver | ACCEPTED |
| ADR-129 | IAM/Centrix/Artifact and future components app-owned; independent compatibility, security, resource and cold-consumer gate for adapters | ACCEPTED |

## ADR-130–139 — Historical Engine Qualification (§30)

Original decisions preserved; comparative clauses superseded by ADR-140. Non-comparative production correctness, pinning and durability principles remain active.

| ADR | Decision | Status |
| --- | --- | --- |
| ADR-130 | Qualification tiers, one production engine, modernc primary/ncruces full challenger, bbolt control; conditional other research not critical path | ACCEPTED |
| ADR-131 | Exact pinning and runtime SQLite source/compile/fix provenance, actual dependency graph/security/license and required amd64/arm64 capabilities | ACCEPTED |
| ADR-132 | Isolated deterministic minimal test harness, shared independent oracle, raw-vs-semantic fairness and controlled physical layout comparison | ACCEPTED |
| ADR-133 | WAL/FULL durable baseline and verified per-connection settings; local qualified target storage, controlled one-factor sensitivity | ACCEPTED |
| ADR-134 | Edge/Balanced/Server resource envelopes and proposed benchmark targets agreed before run; no production guarantees from VM profile | ACCEPTED |
| ADR-135 | Versioned fixture/workload matrix incl. real product-like synthetic workloads, bounded query/TTL/CAS/maintenance cases and risk combinations | ACCEPTED |
| ADR-136 | Repeatable fixed-rate and saturation methodology, tail/queue/errors, cold/warm, actual process/OS/IO accounting with raw evidence | ACCEPTED |
| ADR-137 | Independent acknowledgement/history oracle; deterministic fault injection, process/VM/storage-power evidence distinct; fail closed | ACCEPTED |
| ADR-138 | Existing EDB-FDN/POC/GATE stages refined with explicit checkpoints, evidence and required/conditional AC statuses, no auto execution | ACCEPTED |
| ADR-139 | Non-compensating correctness/resource gates and reproducible materiality decision, owner-selected single driver, Core/QA remain separate | ACCEPTED |

## ADR-140 — Final driver selection (§32)

| ADR | Decision | Status |
| --- | --- | --- |
| ADR-140 | SQLite/ncruces sole driver; cancel separate PoC/Gate and comparative controls; FDN implementation with focused normal regression; preserve Core/QA/P1 contracts | ACCEPTED |

## ADR-141–151 — Format / identity / ownership / CLI (§33)

| ADR | Decision | Status |
| --- | --- | --- |
| ADR-141 | ioEDB application format, application_id plus catalog verification, explicit no-overwrite Create and fail-closed Open | ACCEPTED |
| ADR-142 | Canonical database metadata, stable DatabaseID and fresh UUIDv7 StorageGenerationID on restore activation | ACCEPTED |
| ADR-143 | Persist actually required versioned capabilities, reject unsupported ordinary access | ACCEPTED |
| ADR-144 | System Catalog, separate schema registry, atomically consistent physical structure, explicit drift/maintenance | ACCEPTED |
| ADR-145 | Strict RFC 9562 UUIDv7 typed service/entity IDs, BLOB16 canonical byte order, no string/natural-key service ID, generated physical names | ACCEPTED |
| ADR-146 | Independent format/schema/index/codec/backup/export versions, deterministic canonical fingerprints | ACCEPTED |
| ADR-147 | Private managed Database directory, one active main SQLite file, stable owner.lock, portable independent backup | ACCEPTED |
| ADR-148 | Exclusive cooperative Linux OS ownership lock plus process-local identity registry, no stale-lock unlink | ACCEPTED |
| ADR-149 | Explicit open modes and lifecycle, safe offline/verified artifact external inspection; no live direct multi-owner access | ACCEPTED |
| ADR-150 | Unified per-Database maintenance/admission and drain boundary, no global mutex or speculative scheduler | ACCEPTED |
| ADR-151 | ioedb-cli interactive query/meta/admin console through public APIs; separate syntax/task after Core; optional future active-owner transport | ACCEPTED |

Normative details: [ADR-141–151](ADR-141-151.md). Description policy resolved in ADR-152 below.

## ADR-152 — Description & Descriptive Metadata (§34)

| ADR | Decision | Status |
| --- | --- | --- |
| ADR-152 | Optional bounded description on catalog descriptors, not Record Envelope; descriptive metadata excluded from structural fingerprint, explicit catalog edit; immutable historical artifacts; typed Inspect/CLI | ACCEPTED |

[Normative details](ADR-152.md).

## ADR-153–159 — Unified Mutation Pipeline (§35)

| ADR | Decision | Status |
| --- | --- | --- |
| ADR-153 | Single internal authoritative ordinary mutation path; dedicated controlled maintenance paths reuse invariants | ACCEPTED |
| ADR-154 | Typed internal operation, prepared independent checks, pinned transaction execution, poisoning and explicit outcomes | ACCEPTED |
| ADR-155 | Transactional state-dependent guards and shared per-Database admission | ACCEPTED |
| ADR-156 | Record envelope, stable UUIDv7 identity, revision and expiry semantics, no implicit no-op policy | ACCEPTED |
| ADR-157 | Atomic validation/codec/encryption/index integration, no async inconsistency or plaintext fallback | ACCEPTED |
| ADR-158 | Confirmed post-commit boundary, no replay/false success, future Watch/observer isolation | ACCEPTED |
| ADR-159 | Restricted extension contracts, no arbitrary CRUD hooks or speculative middleware | ACCEPTED |

[Normative details](ADR-153-159.md). No new FDN acceptance gates; actual executor in CORE-001/002.

## ADR-160–168 — Application Bootstrap & Schema Manifest (§36)

| ADR | Decision | Status |
| --- | --- | --- |
| ADR-160 | Typed declarative expected schema manifest separate from actual catalog and runtime options | ACCEPTED |
| ADR-161 | Explicit modular deterministic composition, no global registry or hidden override | ACCEPTED |
| ADR-162 | Stable logical declaration keys mapped to persisted UUIDv7; deterministic semantic fingerprint, explicit rename mapping | ACCEPTED |
| ADR-163 | Explicit owned atomic bootstrap and read-only compatibility check on Open, no implicit migration | ACCEPTED |
| ADR-164 | Structured compatibility/diff report, descriptive differences informational | ACCEPTED |
| ADR-165 | Explicit additive Provision under admission; existing structure changes via Migration Manager | ACCEPTED |
| ADR-166 | Strict/Required comparison, extra objects reported without automatic removal | ACCEPTED |
| ADR-167 | Separate app-owned transactional initializer/seed; no implicit reexecution | ACCEPTED |
| ADR-168 | Serializable introspection snapshot and future CLI through public API, not executable alternate schema | ACCEPTED |

[Normative details](ADR-160-168.md). FDN stays 30 AC; Manifest in existing Core stages.

## ADR-169–178 — Codec Extension Contract (§37)

| ADR | Decision | Status |
| --- | --- | --- |
| ADR-169 | Separate logical type, canonical wire/storage and index representation | ACCEPTED |
| ADR-170 | Versioned typed bounded side-effect-free codec contract, optional capabilities, no raw SQL | ACCEPTED |
| ADR-171 | Explicit immutable per-Database codec registry, no dynamic/global registration | ACCEPTED |
| ADR-172 | Deterministic canonical values and explicit comparison/normalization semantics | ACCEPTED |
| ADR-173 | Explicit supported query operators, native indexes and optional atomic projections | ACCEPTED |
| ADR-174 | Strict standard core types, exact numeric range, canonical UTC/duration, UUIDv7 identity | ACCEPTED |
| ADR-175 | Optional network/infrastructure codecs, standard Go types and explicit canonical policy | ACCEPTED |
| ADR-176 | Exact numeric/timestamp/duration contracts, optional fixed-scale decimal | ACCEPTED |
| ADR-177 | SecretRef opaque reference vs protected AEAD values, no automatic resolution | ACCEPTED |
| ADR-178 | Persist exact codec contracts, compatible manifest/backup/import, explicit migration/reindex | ACCEPTED |

[Normative details](ADR-169-178.md). No new FDN AC; optional extension backlog only.

## ADR-179–188 — Practical CRUD API & Developer Experience (§38)

| ADR | Decision | Status |
|---|---|---|
| ADR-179 | Typed CRUD and schema-bound collection handles | ACCEPTED |
| ADR-180 | CAS conditional mutations and verified no-op semantics | ACCEPTED |
| ADR-181 | Atomic Patch through common executor (P1) | ACCEPTED |
| ADR-182 | Schema-enforced Singleton and UUIDv7 identity (P1) | ACCEPTED |
| ADR-183 | Typed KV helpers and unique application keys (P1) | ACCEPTED |
| ADR-184 | Atomic GetOrCreate by identity/declared unique key | ACCEPTED |
| ADR-185 | Bounded GetMany and atomic ordered batch | ACCEPTED |
| ADR-186 | Typed transaction composition and callback lifecycle | ACCEPTED |
| ADR-187 | Error and commit outcome contract; explicit idempotency boundary | ACCEPTED |
| ADR-188 | DX convenience scope and P0/P1 boundary | ACCEPTED |

[Normative details](ADR-179-188.md). No new FDN AC or mandatory P0 stage.

## ADR-189–198 — Data Integrity, Constraints & Relationships (§39)

| ADR | Decision | Status |
|---|---|---|
| ADR-189 | Typed field constraints and validation | ACCEPTED |
| ADR-190 | Static create defaults and transactional immutable fields | ACCEPTED |
| ADR-191 | Native unique/composite/partial constraint contract | ACCEPTED |
| ADR-192 | Explicit versioned pure document validators | ACCEPTED |
| ADR-193 | Soft reference P0; declared strong references P1 | ACCEPTED |
| ADR-194 | Stable catalog relationship identity and indexed enforcement | ACCEPTED |
| ADR-195 | Referential integrity RESTRICT; cascade/set-null deferred | ACCEPTED |
| ADR-196 | Strong target non-TTL; physical source cleanup policy | ACCEPTED |
| ADR-197 | Bounded dependency inspection / Where Used | ACCEPTED |
| ADR-198 | Explicit integrity verification; separate repair authority | ACCEPTED |

[Normative details](ADR-189-198.md). No new FDN AC or mandatory P0 stage.

## ADR-199–208 — Revision History, Watch / ChangeSet & Audit Integration (§40)

| ADR | Decision | Status |
|---|---|---|
| ADR-199 | Collection-level opt-in metadata/snapshot history policy | ACCEPTED |
| ADR-200 | Version UUIDv7 and atomic history persistence | ACCEPTED |
| ADR-201 | Bounded history query and structured diff | ACCEPTED |
| ADR-202 | Prior version restore as new guarded mutation | ACCEPTED |
| ADR-203 | History privacy, retention and TTL limits | ACCEPTED |
| ADR-204 | History backup/export/migration compatibility | ACCEPTED |
| ADR-205 | Watch scope, modes and net ChangeSet refinements | ACCEPTED |
| ADR-206 | Watch backpressure, resync and optional history correlation | ACCEPTED |
| ADR-207 | Mutation Context and bounded postcommit observer | ACCEPTED |
| ADR-208 | Optional IOSignal integration and app-owned durable audit | ACCEPTED |

[Normative details](ADR-199-208.md). EDB-P1-007 independent History stage; no new FDN AC or P0 stage.

## ADR-209–215 — Final Architecture Baseline (§41)

| ADR | Decision | Status |
|---|---|---|
| ADR-209 | Optional embedded local BackupManager boundary | ACCEPTED |
| ADR-210 | Backup policy/lifecycle/status; exact scheduling details later | ACCEPTED |
| ADR-211 | Explicit safe retention and recovery boundaries | ACCEPTED |
| ADR-212 | ioedb-cli REPL, logical query and administrative API | ACCEPTED |
| ADR-213 | Operational resource profiles, exact budgets in Core | ACCEPTED |
| ADR-214 | Testkit alongside implemented capabilities | ACCEPTED |
| ADR-215 | Compatibility axes and documentation audit hold | ACCEPTED |

[Normative details](ADR-209-215.md). [EDB-ARCH-REVIEW-001](../tasks/EDB-ARCH-REVIEW-001.md) documentation-only review; no new FDN AC/P0 implementation stage.

## ADR-216–217 — Review Findings Closure (§42)

| ADR | Decision | Status |
|---|---|---|
| ADR-216 | StorageGenerationID-bound migration plan and approval (F-01; CORE-007) | ACCEPTED |
| ADR-217 | Same-incarnation History Restore (F-02; P1-007) | ACCEPTED |

[Normative details](ADR-216-217.md). Review accepted, F-03 editorial sync, FDN hold released. No additional FDN AC or stage.

## Separate P1 / research decisions

- ADR-036–039: Multikey first-class separate P1; object-array acceleration, composite/unique Multikey and FTS5 subject to further qualification.
- ADR-049 advanced projection/aggregation/search by use case; ADR-079 RAM-only; ADR-080–089 Watch; ADR-098 Resumable Migration; ADR-105 Advanced Key Management; ADR-106 Blind Index. ADR-199–204 Revision History adds independent EDB-P1-007. Seven independent P1 implementation stages are scheduled in [Roadmap](../ROADMAP.md), other research not auto-committed.
- ADR-110–119: native P0 Backup/Restore/Export/Recovery; incremental/PITR, salvage and live merge are deferred research. [Backup follow-up](BACKUP-API-DISCUSSION.md) retains historical discussion; ADR-209–211 accept optional local convenience with explicit opt-in, detailed policy TZ later.
- ADR-140: FDN implementation authorized; historical EDB-POC-001–004 and EDB-GATE-001 cancelled, never run. No runtime proof now.
