# go-ioedb

Embedded document database for DVUE / IOFabric Go applications.

**Status:** FOUNDATION COMPLETE — ADR-140–217 accepted; EDB-FDN-001 Technical PASS / Owner Acceptance ACCEPTED; SPRINT-001 IN PROGRESS / OWNER LAUNCHED 2026-12-31; documentation audit OWNER ACCEPTED (launch hold released). No separate PoC.

- Library name: `go-ioedb`; repository: `dshkandevich/io-goedb`.
- SQLite + `github.com/ncruces/go-sqlite3`: selected sole driver; Foundation integration verified on native Linux amd64, arm64 cross-build verified; full Core/QA qualification pending.
- Hybrid JSON document model with a physical table per collection.
- Database / Namespace / Collection / Record hierarchy (ADR-012–023 accepted).
- Schema & Type System (ADR-024–030): accepted; separate Schema Builder.
- Index Management (ADR-031–039): accepted; Multikey is a separate P1 stage.
- Query Engine (ADR-040–049): accepted.
- Transactions / Concurrency / CAS / Batch (ADR-050–059): accepted.
- TTL / Expiration / Cleanup (ADR-060–069): accepted.
- RAM / Disk / Page Cache / WAL / Checkpoint / Maintenance (ADR-070–079): accepted; RAM-only is a separate P1 stage.
- Watch / ChangeSet / Notifications (ADR-080–089): accepted; Watch is a separate P1 stage.
- Migrations / Versioning (ADR-090–099): accepted; Resumable Migration is a separate P1 stage.
- Security / Encryption / Secret Integration (ADR-100–109): accepted; Blind Index and Advanced Key Management are two separate P1 stages.
- Backup / Restore / Logical Export / Recovery (ADR-110–119): accepted.
- IOFabric Integration (ADR-120–129): accepted.
- Engine Qualification (ADR-130–139): historical; comparative clauses superseded by ADR-140.
- Final SQLite Driver Selection (ADR-140): accepted; direct implementation authorized.
- Database Format / System Catalog / UUIDv7 Identity / Managed Ownership / Interactive CLI (ADR-141–151): accepted; FDN owns minimum foundation, not CLI implementation.
- Description & Descriptive Metadata (ADR-152): accepted; optional catalog documentation, no structural fingerprint changes.
- Unified Mutation Pipeline (ADR-153–159): accepted; one authoritative mutation path, Core implementation, no speculative middleware.
- Application Bootstrap & Schema Manifest (ADR-160–168): accepted; declarative structure, explicit Create/Open/Provision, no implicit migration.
- Codec Extension Contract (ADR-169–178): accepted; versioned core codecs, explicit registry, optional infrastructure types.

- Practical CRUD API & Developer Experience (ADR-179–188): accepted; atomic GetOrCreate/Batch and typed transactions in P0, Patch/Singleton/KV/UpdateFunc post-P0.

- Data Integrity, Constraints & Relationships (ADR-189–198): accepted; P0 constraints/validators/verification, Strong References/RESTRICT/Where Used post-P0.

- Revision History / Watch / Audit Integration (ADR-199–208): accepted; P0 mutation context/observer, P1 independent Watch and History, optional IOSignal audit mapping.

- Final architecture baseline (ADR-209–215): optional Backup Manager/CLI, resource profiles, testkit and compatibility boundaries; independent docs review completed and accepted.

- Review closure (ADR-216–217): generation-bound migration approval and same-incarnation History Restore; FDN launch authorized.

## Architecture

- [Foundation Design v2.1 — architecture baseline](docs/architecture/EDB-FOUNDATION-DESIGN.md)
- [Consolidated ADR Register — ADR-001–217](docs/architecture/ADR-REGISTER.md)
- [Foundation Roadmap v2.2 (sprint batching)](docs/ROADMAP.md)
- [EDB-FDN-001 — detailed specification / 6 checkpoints, 30 AC](docs/tasks/EDB-FDN-001.md)
- [EDB-SPRINT-001 — Database Core & Storage](docs/tasks/EDB-SPRINT-001.md): CORE-001–004, four detailed step specifications/reports, one final sprint review; in progress, see execution update.
- [EDB-SPRINT-002 — Production Capabilities & Functional QA](docs/tasks/EDB-SPRINT-002.md): CORE-005–008 and QA-001–002, six step specifications/reports, one cumulative reviewer; requires Sprint 01 acceptance and separate launch.
- [EDB-ARCH-REVIEW-001 — documentation-only architecture audit](docs/tasks/EDB-ARCH-REVIEW-001.md)
- [Native Backup API / Embedded Backup Policy discussion](docs/architecture/BACKUP-API-DISCUSSION.md) — native backup/restore P0; optional managed backup policy accepted in ADR-209–211, details deferred.

[ADR-216–217 — Review Findings Closure](docs/architecture/ADR-216-217.md). [ADR-209–215 — Final Architecture Baseline](docs/architecture/ADR-209-215.md). [ADR-199–208 — Revision History, Watch & Audit](docs/architecture/ADR-199-208.md). [ADR-189–198 — Data Integrity](docs/architecture/ADR-189-198.md). [ADR-179–188 — Practical CRUD API](docs/architecture/ADR-179-188.md). [ADR-169–178 — Codec Extension Contract](docs/architecture/ADR-169-178.md). [ADR-160–168 — Application Bootstrap & Schema Manifest](docs/architecture/ADR-160-168.md). [ADR-153–159 — Unified Mutation Pipeline](docs/architecture/ADR-153-159.md). [ADR-152 — Description & Metadata](docs/architecture/ADR-152.md). [ADR-141–151 — Database Format & Ownership](docs/architecture/ADR-141-151.md). [ADR-140 — Final driver selection](docs/architecture/ADR-140.md). Foundation module/UUIDv7 primitives and exact pins initialized; see [developer notes](docs/DEVELOPMENT.md) and [FDN evidence](docs/reports/EDB-FDN-001.md). No release published. EDB-ARCH-REVIEW-001 [report](docs/reports/EDB-ARCH-REVIEW-001.md) REVIEW COMPLETE / OWNER ACCEPTED. EDB-FDN-001 completed and [Owner Accepted as PASS on 2026-12-31](docs/tasks/EDB-FDN-001.md#5-owner-acceptance): G0–G5 / 30 AC, with native arm64 runtime NOT_RUN as permitted by AC-18; QA-003 remains mandatory. Sprint 01 and later batches require explicit launch approval; no separate owner acceptance for steps within a launched batch.

Execution update 2026-12-31: Owner explicitly launched all of Sprint 01. CORE-001 G0 complete, remaining checkpoints pending; CORE-002–004 wait for predecessor PASS. Earlier planning launch restrictions above are historical; no intermediate owner gate inside this authorized batch. Owner Acceptance PENDING.

Sprint 01: CORE-001 implemented (24/24 AC), experimental typed schema/manifest/catalog/codec/CRUD APIs; see [report](docs/reports/EDB-CORE-001.md) and executable `ExampleCollection`. Remaining steps pending; no full Sprint/QA/release claim. Owner Acceptance PENDING AT SPRINT LEVEL.

CORE-002 implemented: native indexes, bounded typed query/keyset, scoped Tx/CAS/Batch/GetMany/GetOrCreate ([evidence](docs/reports/EDB-CORE-002.md)); experimental format3, no migration/stability claim. CORE-003/004 remain pending.

CORE-003 implemented: validated resources/admission, native checkpoint/stat/health, bounded Quick/Full verification and explicit maintenance prerequisites ([report](docs/reports/EDB-CORE-003.md)). CORE-004 pending; no full Sprint/QA/production claim.

CORE-004 implemented: absolute TTL/trusted clock/visibility/CAS expiry/Consume/exact expired reuse/indexed bounded cleanup ([report](docs/reports/EDB-CORE-004.md)). All four steps submitted for single Sprint Gate; regression/reviewer and Owner Acceptance PENDING. Current experimental Core format4; no automatic upgrade.
