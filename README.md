# go-ioedb

Embedded document database for Go applications in DVUE / IOFabric.

**Status:** Sprint 01 implementation complete (CORE-001–004, 95 step AC submitted);
**Historical S-G1 FAIL; R1 OWNER AUTHORIZED / NOT STARTED; Owner Acceptance PENDING**. Experimental,
no release, production readiness or complete P0 claim. Accepted FDN remains Owner Accepted.

- Typed schema/manifest/catalog/codecs and explicit owned Create/Open/Inspect/Close.
- Canonical JSON payload per collection, independent UUIDv7 envelope/revision/CAS.
- Native indexes, bounded typed queries/keyset, scoped Tx/atomic Batch/GetMany/GetOrCreate.
- Resource/admission budgets, WAL/FULL, explicit checkpoint/stat/health/Quick/Full verification.
- Absolute TTL/trusted clock/visibility/expiry CAS/Consume/exact expired reuse/indexed cleanup.
- Sole SQLite driver ncruces v0.39.1; mandatory IOFabric dependency go-ioerrors v0.1.1 only.

Module `github.com/dshkandevich/io-goedb`, package `ioedb`, toolchain Go1.27.5.
Linux amd64 native; arm64 cross-build is not native QA. Current experimental Core
format4; no automatic upgrade of earlier formats. No public raw SQL, hidden migration,
external daemon, default scheduler, Watch/History/protected fields or release.

See [developer guide](docs/DEVELOPMENT.md), executable `ExampleCollection` and
`TestSprintComposition`. [Foundation Design](docs/architecture/EDB-FOUNDATION-DESIGN.md)
and [ADR001–217](docs/architecture/ADR-REGISTER.md) are normative architecture;
[Roadmap](docs/ROADMAP.md) records sequencing. [Sprint01 specification](docs/tasks/EDB-SPRINT-001.md),
step reports [001](docs/reports/EDB-CORE-001.md), [002](docs/reports/EDB-CORE-002.md),
[003](docs/reports/EDB-CORE-003.md), [004](docs/reports/EDB-CORE-004.md).
[FDN acceptance](docs/tasks/EDB-FDN-001.md#5-owner-acceptance) and
[accepted documentation review](docs/reports/EDB-ARCH-REVIEW-001.md) retained.

Four unresolved mandatory findings (2 HIGH, 2 MEDIUM): Tx reentry, Verify metadata,
bulk preparation budgets and NUL prefix/suffix semantics. See the
[final cumulative report](docs/reports/EDB-SPRINT-001.md). Next: [EDB-SPRINT-001-R1 targeted correction](docs/tasks/EDB-SPRINT-001-R1.md) (G0–G5 / 18 AC), authorized 2027-01-02; findings remain OPEN until verified. **Sprint02 / CORE-005,
releases/tags and P1 not authorized.**

R1 execution: G0 baseline/reproduction PASS, R-01–04 still OPEN; see
[current corrective evidence](docs/reports/EDB-SPRINT-001-R1.md). Owner Acceptance PENDING.
