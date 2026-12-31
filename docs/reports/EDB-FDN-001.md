# EDB-FDN-001 — Foundation implementation report

Дата: 2026-12-31, Europe/Moscow. Status: IN PROGRESS. Owner Acceptance: PENDING.
CORE-001 NOT STARTED / NOT AUTHORIZED. No release tags.

## Provenance

Approved baseline: `9c46c9bfaa1bc1e8a951a424d22e1703dd7e6b1d`.
Actual starting HEAD: `dbca249f8b7ec0b2f23e184ec0309ff6027ebad1`, main,
origin `git@github.com:dshkandevich/io-goedb.git`. The sole additional commit
adds AGENTS.md; no code or TZ divergence. Clean starting tree; fetch and
`git rev-list --left-right --count origin/main...main` = `0 0`.
All required sources read; no inherited architecture hold remains.

Module decision and exact pins/provenance: [developer notes](../DEVELOPMENT.md).
Initial host compiler is `go1.27.5-X:nodwarf5 linux/amd64`; official released
`go1.27.5` toolchain download is pending, not silently equated with the host
variant. G0 UUID checks below ran using the recorded host compiler.

## Checkpoints and commands

### G0 / FDN-C00 — PASS

AC-01–04, AC-25 satisfied: module/internal layout, exact released driver/error
pins, checksum verification, shared typed UUIDv7 generator/parser, strict
version/variant and JSON/text/BLOB16 roundtrip. Root exposes only experimental
identity primitives, no document API. No permanent replace or workspace.

Commands (working directory is repository root):

- `GOWORK=off GOPRIVATE=gitlab.p0w.ru go list -m -json gitlab.p0w.ru/adm/go-libs/go-ioerrors@v0.1.1`: canonical path/tag/commit resolved.
- `GOWORK=off go mod download -json github.com/ncruces/go-sqlite3@v0.39.1`: release tag/commit/checksums resolved; generated SQLite dependency/source script inspected.
- `GOWORK=off GOPRIVATE=gitlab.p0w.ru go mod download`: PASS.
- `GOWORK=off GOPRIVATE=gitlab.p0w.ru go mod verify`: all modules verified.
- `GOWORK=off GOPRIVATE=gitlab.p0w.ru go list -m all`: only go-ioerrors from IOFabric; driver upstream graph includes extension-only requirements, no EDB imports of those extensions. Package dependency graph is checked after engine integration.
- `GOWORK=off CGO_ENABLED=0 go test ./internal/identity`: PASS, 0.002s; 256 generated IDs and invalid format/version/variant/Nil/binary/JSON cases.
- `gofmt` on new Go files: complete.

Upstream fix basis: selected generated-module download script pins SQLite 3.55.0
and its source SHA3-256; upstream WAL documentation identifies 3.51.3 as fixed
lineage. Runtime source reconciliation belongs to G1. Licenses inspected: MIT
(driver/generated module/IOErrors), SQLite public domain. No driver fork/custom VFS.

G1–G5: NOT_RUN at this checkpoint. Each completed checkpoint will be committed,
pushed and read back before the next, without intermediate Owner Acceptance.
Own containing commit SHA is recorded after commit in the next report increment
and final handoff; no self-referential SHA is invented.
