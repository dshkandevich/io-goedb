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

G2–G5: NOT_RUN at this checkpoint. Each completed checkpoint will be committed,
pushed and read back before the next, without intermediate Owner Acceptance.
Own containing commit SHA is recorded after commit in the next report increment
and final handoff; no self-referential SHA is invented.

### G1 / FDN-C01 — PASS

G0 published/read back: `4a4e2287be0c66f3d04dda11466c3765f591b3f0`.
Official downloaded toolchain now reports `go version go1.27.5 linux/amd64`;
subsequent commands explicitly select `GOTOOLCHAIN=go1.27.5 GOWORK=off`.
AC-05–08/26: internal Create/Open, no implicit reset, typed metadata, strict
preflight, private managed ownership, WAL/FULL per role/reuse, bounded admission,
read-only guards and retryable drain/Close implemented.

Runtime (actual SQL): SQLite **3.55.0**, source ID
`2026-12-07 14:18:39 c63252be05c68d554991a6c822b67595ea358916c16f2c27d1c611000e56a985`.
It exactly matches [upstream release identity](https://sqlite.org/releaselog/3_55_0.html)
and generated-module source selection. Required JSON extraction returns 42;
transaction/STRICT catalog/WAL and native role settings work. Compile options
include THREADSAFE=0/MUTEX_OMIT (single goroutine per connection required),
OMIT_LOAD_EXTENSION, OMIT_SHARED_CACHE, ENABLE_API_ARMOR, ENABLE_STAT4,
DEFAULT_PAGE_SIZE=4096, DEFAULT_WAL_AUTOCHECKPOINT=1000,
DEFAULT_WAL_SYNCHRONOUS=1 (overridden and verified FULL=2), MAX_VARIABLE_NUMBER=32766,
TEMP_STORE=1 (connection setting MEMORY), DQS=0, DEFAULT_FOREIGN_KEYS.
Full options are reproducible with TestRuntimeAndRoleConfiguration; no FTS/P1
capability is required or claimed.

Commands/results:

- `GOTOOLCHAIN=go1.27.5 GOWORK=off CGO_ENABLED=0 go test -v ./internal/sqlite -timeout 60s`: PASS (0.031s), lifecycle/reopen, nil/roundtrip descriptions, foreign/incomplete/future catalog rejection byte-preserves main file, settings on all reader/writer reused connections, Close drain/cancel, read-only and sanitized errors.
- `... go test ./internal/sqlite -run TestCloseBusyRetainsOwnership -timeout 30s`: PASS; live prepared statement makes Close fail without releasing ownership, then retry succeeds.
- `... go test ./internal/identity`: PASS on official toolchain.
- `... go mod verify`: all modules verified. `go mod tidy` records actual package-required indirect pins/checksums; upstream extension packages not imported.

Failed attempts preserved: initial lifecycle run rejected reopen because upstream
VFS made WAL/SHM 0644 under host umask. Diagnosed native sidecar creation; fixed
ownership-scoped mode verification/tightening inside private 0700 directory,
without weakening rejection of unsafe pre-existing children or changing global
umask/VFS. The failing test cleanup also captured a subsequently reassigned nil
handle; cleanup now retains the original handle. Focused rerun and full G1 group
then passed. No accepted invariant waived; no benchmark or upstream suite run.
