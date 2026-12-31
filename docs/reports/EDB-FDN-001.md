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

G5: NOT_RUN at this checkpoint. Each completed checkpoint will be committed,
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

### G2 / FDN-C02 — PASS

G1 published/read back: `2b82026e6b7a7355537a7f6beca0ec4189e1b5c8`.
AC-09–12/27: retained SQL-only fixture (not a public document collection API),
CRUD/reopen, multi-row rollback and observer visibility, consistent snapshots,
concurrent writers/readers, cancellation/reuse, ownership and unsafe paths.

Command:
`GOTOOLCHAIN=go1.27.5 GOWORK=off CGO_ENABLED=0 go test -v ./internal/sqlite -run 'Test(Fixture|CommitVisibility|Concurrent|WriterCancellation|Independent|RejectUnsafe)' -timeout 60s`
— PASS, 0.039s.

Evidence: eight concurrent writers each commit 20 two-column updates; four
concurrent readers reject partially changed state; final counters both exactly
160. Channels establish precommit/read and snapshot/write interleavings. Forced
rollback and panic leave prior state. A blocked writer makes a second attempt
expire without invoking its callback; subsequent mutation succeeds. Independent
DB B commits while A's writer is held. Child process receives OWNER_DENIED;
same-process duplicate owner already tested G1. Modes 0700/0600 checked for
root/main/lock/WAL/SHM. Directory/ancestor/main/lock symlinks, main/lock hardlinks
and insecure existing mode rejected; Create through linked ancestor touches no
destination. Permanent owner.lock is retained. All fixtures use t.TempDir,
bounded contexts and channels, not sleep as a correctness oracle.

### G3 / FDN-C03 — PASS

G2 published/read back: `9b79de3` (full commit in final provenance table).
AC-13–16/28: child barriers after confirmed commit and pending Tx; actual
SIGKILL; intact DB/WAL recovery preserves committed marker, rejects uncommitted
marker, preserves DatabaseID/generation and same owner.lock inode; new owner
acquires kernel lock after child death. Native online backup uses a pinned source
read snapshot with concurrent uncommitted writer; isolated read-only integrity
and fixture oracle prove consistent old state, source commits afterward. Snapshot
captures IDs/generation unchanged, no writable restore activation.

Command:
`GOTOOLCHAIN=go1.27.5 GOWORK=off CGO_ENABLED=0 go test -v ./internal/sqlite -run 'Test(ProcessCrash|NativeOnline|SnapshotCancellation|CorruptAnd|ConcurrentWriterPassive)' -timeout 60s`
— PASS, 0.029s.

Cancellation before backup and deadline while real reader admission is saturated
return no completed metadata; subsequent writes work. Existing destination is
byte-preserved, no overwrite. Corrupt closed owned DB/WAL set fails twice without
main reset; invalid open path fails. Focused 32 passive checkpoints overlap 32
managed writer transactions, final counter 32 and integrity_check=ok. This is
small retained integration regression, not exhaustive upstream testing or rare
WAL-reset reproduction.

Failed attempt: corruption of main alone was accepted because a retained valid
WAL supplied a valid recoverable image. This is correct SQLite recovery, not
silent reset. The negative fixture now also corrupts the closed test-owned WAL
(no sidecar unlink); repeated Open rejects the unrecoverable input and preserves
main bytes. The process-crash case separately keeps and uses valid native WAL.
No physical-power/OS crash, ENOSPC injection, full backup artifact/cutover or
production durability claim is made by this smoke.

### G4 / FDN-C04 — PASS (conditional native arm64 NOT_RUN)

G3 published/read back: `61c1f2afb893fd839fb3c472b4ac5748bec73a25`.
AC-17–20/29: physical BLOB16 and exact byte order queried from actual catalog,
read-only offline Inspect preserves main bytes/identity, missing paths not created,
live owner not bypassed, unsupported Open modes explicitly rejected. Local FS
admission whitelist added; no network FS silently accepted.

All commands use official `GOTOOLCHAIN=go1.27.5 GOWORK=off`:

- `CGO_ENABLED=0 go test ./... -timeout 60s`: PASS; identity 0.002s, engine 0.101s; helper-only functions skip in parent and execute in child-specific tests, not skipped feature coverage.
- `go vet ./...`: PASS.
- `go mod verify`: all modules verified.
- `CGO_ENABLED=1 go test -race ./... -timeout 120s`: PASS; identity 1.016s, engine 2.397s; gcc available. CGO is race instrumentation only.
- For each `GOOS=linux GOARCH=amd64` and `arm64`, `CGO_ENABLED=0 go build ./...` and `CGO_ENABLED=0 go test -c -o <owned-temp>/<arch>/ ./...`: PASS. `file` confirms statically linked x86-64 and ARM aarch64 ELF test executables. Python TemporaryDirectory owns and removes artifacts; no binaries in Git.
- `go list -deps -f '{{.ImportPath}}' ./...`: 135 packages; only IOFabric package is canonical go-ioerrors; no driver alternatives, database/sql adapter, optional SDK/adapters, encryption VFS or custom VFS imported. Root go.mod contains only actual package-required indirect pins: generated SQLite v6.9.35500, julianday v1.0.0, x/sys v0.51.0. Upstream module graph also lists unused extension/tools requirements; not EDB feature implementations.
- `gofmt -l` on all tracked/new Go source and `git diff --check`: clean.
- Additional actual-storage evidence: Python TemporaryDirectory under `/var/tmp` sets TMPDIR only for `CGO_ENABLED=0 go test ./internal/sqlite -count=1 -timeout 60s`: PASS, 0.374s, including process crash/native backup. Default /tmp is tmpfs; /var/tmp/workspace/home report ext-family filesystem. This justified second run checks local file storage, not a benchmark or power-loss claim.

Native Linux amd64 runtime: PASS. Native Linux arm64: **NOT_RUN**, no native
second target provided and no provisioning authorized; QA-003 remains mandatory.
Cross-build is not runtime PASS. This is the explicit AC-18 permitted limitation,
not an FDN blocker. Race is executed, not skipped. No other mandatory G4 check skipped.
