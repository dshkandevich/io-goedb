# go-ioedb

Embedded document database for Go applications in DVUE / IOFabric.

**Status:** Sprint 01 implementation complete (CORE-001–004, 95 step AC submitted);
**Sprint 01 PASS AFTER R1 / OWNER ACCEPTED / CLOSED; Sprint 02 TECHNICAL BLOCKED / CORE-008 B-008-01**. Experimental,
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

R1 closed all four mandatory findings (2 HIGH, 2 MEDIUM): Tx reentry, Verify metadata,
bulk preparation budgets and NUL literal queries. Full regression and one independent
corrective review PASS. [Current report and matrices](docs/reports/EDB-SPRINT-001-R1.md)
supplement the unchanged [historical S-G1 FAIL](docs/reports/EDB-SPRINT-001.md).
Sprint01/R1 accepted 2027-01-02 on corrected source `80030c14d135359d5eac0d339f6ab3e445acf563` ([decision](docs/tasks/EDB-SPRINT-001.md#10-owner-acceptance)). Native arm64 remains NOT_RUN / mandatory QA-003.
[Sprint02](docs/tasks/EDB-SPRINT-002.md) BLOCKED: CORE-005/006/007 step PASS; CORE-008 G0–G2 PASS, G3 blocked by released Resource mutation/restore incompatibility; G4 and QA-001/002 NOT_STARTED. Sprint03, releases/tags and P1 NOT AUTHORIZED.

Sprint02 execution 2027-01-02: CORE-005 G0–G4 /24 AC published PASS; CORE-006 G0–G5 /29 AC published PASS; CORE-007 G0–G5 /25 AC published PASS; CORE-008 G0–G2 completed; G3 B-008-01 blocked. [Cumulative evidence](docs/reports/EDB-SPRINT-002.md). Owner Acceptance PENDING AT SPRINT LEVEL.

[Sprint03 — Qualification & Release](docs/tasks/EDB-SPRINT-003.md) specified only, NOT STARTED / NOT AUTHORIZED. Requires Sprint02 Owner Acceptance and separate launch; actual native amd64/arm64 runtime and separate release approval before tags remain mandatory.

CORE-005 implemented: opaque protected values, standard AES-256-GCM, explicit Seal/Reveal, injected independently accountable key policy, bounded key-aware verification and rotation fence. Experimental; full Sprint02 QA and Owner Acceptance pending.

CORE006 final source `3a7802628b54ec79a5114d68b3659c46db328775`: native backup/trust/rehearsal, fenced new-path restore/reconciliation, journaled offline replacement and streaming logical staged clone/recovery. [CORE006 report](docs/reports/EDB-CORE-006.md). Full Sprint02 QA/Owner Acceptance pending.

Post-P0 [roadmap Sprint04–07](docs/ROADMAP.md): [Sprint04 — Change Intelligence & Developer Experience](docs/tasks/EDB-SPRINT-004.md) specified (History, Watch, Practical CRUD DX and opt-in IOSignal mapping; 23 checkpoints / 108 AC), NOT STARTED / NOT AUTHORIZED. Sprint05–07 planned only; require qualified P0 release and separate launch/acceptance. No P1 capabilities claimed implemented by planning.

CORE007 TECHNICAL PASS /6 checkpoints /25 AC, source `4c0ca6fdc0a72bb926f2f0701517b05664af48ba`: explicit provisioning/diff, generation-bound plan/approval, exact-source backup/rehearsal, atomic schema/index/codec/ledger migration and bounded key-only rewrite. [Report](docs/reports/EDB-CORE-007.md). Sprint02 QA and Owner Acceptance pending.

Sprint02 handoff: **TECHNICAL BLOCKED**, [report](docs/reports/EDB-SPRINT-002.md). CORE008 14/26 AC PASS; canonical go-ioresource v0.1.0 ReplaceDefinition can return a present Status/Generation state rejected by RestoreResource. Lossless adapter is blocked pending separate upstream contract/release and Owner-approved exact pin/resume. Five modules exist, but resource/secrets are scaffolds; native testkit/full typed composition pending. QA-001/002 and single final reviewer/gate NOT_RUN. Root remains standalone; required pins unchanged. Owner Acceptance **PENDING**; no production/release readiness. Sprint03/QA003 NOT_STARTED / NOT_AUTHORIZED.
