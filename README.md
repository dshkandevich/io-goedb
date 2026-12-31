# go-ioedb

Embedded document database for DVUE / IOFabric Go applications.

**Status:** DISCOVERY — architecture design; no implementation or PoC started.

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
- Engine Qualification / PoC Design (ADR-130–139): proposed, not yet approved; PoC not started.

## Architecture

[Foundation Design v0.14 — ADR, requirements, discussion, roadmap and planned qualification](docs/architecture/EDB-FOUNDATION-DESIGN.md)

No Go module, driver version or release has been initialized. Implementation, PoC and sprint execution require separate owner authorization.
