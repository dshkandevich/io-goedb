# go-ioedb

Embedded document database for DVUE / IOFabric Go applications.

**Status:** FOUNDATION ARCHITECTURE CONSOLIDATED — ADR-011–139 accepted; EDB-FDN-001 specification ready, execution not started. No implementation or PoC started.

- Library name: `go-ioedb`; repository: `dshkandevich/io-goedb`.
- SQLite + `modernc.org/sqlite`: approved primary candidate, production qualification pending.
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
- Engine Qualification / PoC Design (ADR-130–139): accepted; qualification pending.

## Architecture

- [Foundation Design v1.0 — architecture baseline](docs/architecture/EDB-FOUNDATION-DESIGN.md)
- [Consolidated ADR Register — ADR-001–139](docs/architecture/ADR-REGISTER.md)
- [Foundation Roadmap v1.0](docs/ROADMAP.md)
- [EDB-FDN-001 — detailed specification / 8 checkpoints, 48 AC](docs/tasks/EDB-FDN-001.md)
- [Native Backup API / Embedded Backup Policy discussion](docs/architecture/BACKUP-API-DISCUSSION.md) — native backup/restore P0; optional managed backup policy for later discussion.

No Go module, driver version or release has been initialized. Implementation, PoC and sprint execution require separate owner authorization.
