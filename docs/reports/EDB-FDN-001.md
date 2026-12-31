# EDB-FDN-001 — Foundation implementation report

Дата: 2026-12-31, Europe/Moscow. Technical status: **PASS** (AC-18: native arm64 NOT_RUN allowed). Owner Acceptance: **PENDING**.
CORE-001 NOT STARTED / NOT AUTHORIZED. No release tags.

## Provenance

Approved baseline: `9c46c9bfaa1bc1e8a951a424d22e1703dd7e6b1d`.
Actual starting HEAD: `dbca249f8b7ec0b2f23e184ec0309ff6027ebad1`, main,
origin `git@github.com:dshkandevich/io-goedb.git`. The sole additional commit
adds AGENTS.md; no code or TZ divergence. Clean starting tree; fetch and
`git rev-list --left-right --count origin/main...main` = `0 0`.
All required sources read; no inherited architecture hold remains.

Module decision and exact pins/provenance: [developer notes](../DEVELOPMENT.md).
At G0 the host compiler was `go1.27.5-X:nodwarf5 linux/amd64`; the official
`go1.27.5` download was pending at that checkpoint. G0 UUID checks initially ran
with that recorded host variant and were rerun with the official compiler at G1.
All subsequent and final build/runtime evidence selects official `go1.27.5`.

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

G0 historical publication protocol: Each completed checkpoint will be committed,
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

### G5 / FDN-C05 — PASS

G4 published/read back: `a3c8e8de7ffd060ca1e48fe0215a190b0f0ac256`.
Выполнена одна cumulative self-review всего source/dependency/test/docs diff
против starting HEAD, актуального ТЗ v3.0 и 30 AC. Отдельных reviewer/gate loops
не было. Исправлен обнаруженный при чтении cleanup gap: registry теперь держит
сами ownership/native resources, а не только boolean marker. Это предотвращает
освобождение lock через os.File finalizer при забытом handle или неуверенном
startup/inspection Close. Неуспешный cleanup сохраняет resources/ownership
fail closed; обычный успешный Close удаляет запись. Не добавлен recovery framework.
Проверка Close BUSY дополнена реальным child-process отказом по kernel lock;
ранний in-process отказ теперь не может маскировать ошибочное освобождение flock.
Нативный Close-failure injection в startup/snapshot не проводился; hardening
проверен статически, а реально воспроизводимый BUSY/drain lifecycle — тестами.

После этого единственного self-review изменения source проверены:

- `GOTOOLCHAIN=go1.27.5 GOWORK=off CGO_ENABLED=0 go test ./... -timeout 60s`: PASS, engine 0.099s.
- `... CGO_ENABLED=0 go test ./internal/sqlite -run TestCloseBusyRetainsOwnership -count=1 -timeout 30s`: PASS, 0.006s, включая child kernel-lock check.
- `... CGO_ENABLED=1 go test -race ./... -timeout 120s`: PASS, engine 3.402s.
- Final source `CGO_ENABLED=0 GOOS=linux GOARCH=amd64/arm64 go build ./...` + `go test -c -o <owned-temp>/<arch>/ ./...`: PASS для обоих targets, временные binaries удалены владельцем TemporaryDirectory.
- Final native ext-family fixtures: `CGO_ENABLED=0 go test ./... -count=1 -timeout 60s` с TMPDIR в отдельном `/var/tmp/ioedb-fdn-final-disk-*`: PASS, identity 0.002s / engine 0.383s; cleanup выполнен.
- Final `go vet ./...`, `go mod verify`: PASS / all modules verified.

Повтор build/regression обоснован изменением ownership cleanup после G4;
benchmark, soak, full upstream suite, PoC или новая qualification stage не запускались.
Первоначальный shell-wrapper cross-build был отклонён инструментом до выполнения
из-за формы cleanup command; те же build/test-binary команды успешно выполнены
с безопасным Python TemporaryDirectory, без запроса дополнительных полномочий.

## Полная матрица FDN-AC-01–30

PASS относится только к foundation scope. AC-18 содержит явно допускаемый
NOT_RUN второго native target; остальные обязательные проверки выполнены.
Publication AC-24 замыкается фактическим remote readback финального commit в
handoff; собственный self-referential SHA в файл не встраивается.

| AC | Результат | Фактическое evidence |
| --- | --- | --- |
| FDN-AC-01 | PASS | Approved baseline 9c46c9b, starting dbca249, чистый main/origin, AGENTS.md-only delta; обязательные источники/границы подтверждены G0 |
| FDN-AC-02 | PASS | go.mod, root package ioedb, identity/internal sqlite layout; repository-derived module decision записан до go.mod; official Go 1.27.5, без release tag/stability claim |
| FDN-AC-03 | PASS | ncruces v0.39.1 / canonical private IOErrors v0.1.1 + go.sum, release commit origin и go mod verify; без replace/go.work/alternate driver/SDK |
| FDN-AC-04 | PASS | Generated v6.9.35500 source script/hash + SQLite upstream release source ID и WAL-reset fixed lineage; MIT/public-domain sources; runtime identity реально получена G1 |
| FDN-AC-05 | PASS | CGO-free native build/runtime, sqlite_version 3.55.0 / exact source ID, JSON=42, STRICT/catalog/Tx capabilities; G1 TestRuntimeAndRoleConfiguration |
| FDN-AC-06 | PASS | Create/Open explicit, openat NOFOLLOW, private managed directory, existing/absent/foreign/corrupt rejection; lifecycle/catalog/unsafe-path tests, no overwrite/reset |
| FDN-AC-07 | PASS | configure per newly opened role and every checkout, WAL/FULL=2, FK/read-only guards/busy context; altered setting on reused connection restored; fixed bounded pool |
| FDN-AC-08 | PASS | Close drain/cancel/BUSY retry, ownership held through live callback/statement, no use-after-close, child kernel-lock refusal, sanitized ioerrors/typed causes; resources rooted until safe close |
| FDN-AC-09 | PASS | TestFixtureCRUDReopenAndRollback: synthetic SQL fixture insert/read/update/delete/reopen; нет public document API |
| FDN-AC-10 | PASS | Forced multi-row rollback leaves previous rows; TestCommitVisibilityAndSnapshot hides uncommitted changes and exposes confirmed commit |
| FDN-AC-11 | PASS | 8x20 serialized committed writes, 4 readers, exact final counters 160/160, pinned snapshot, queue deadline rejects callback; following operation works |
| FDN-AC-12 | PASS | Retained deterministic regression, TempDir/owned TemporaryDirectory, bounded contexts/timeouts, explicit channels, controlled child cleanup; no sleeps as correctness oracle |
| FDN-AC-13 | PASS | TestProcessCrashAndOwnershipRecovery: explicit COMMITTED/UNCOMMITTED barriers, actual SIGKILL, committed marker retained/uncommitted absent; process crash only |
| FDN-AC-14 | PASS | Missing/incompatible/invalid storage path and unrecoverable corrupt closed DB/WAL set fail closed, repeated Open preserves main bytes; no reset/power claim |
| FDN-AC-15 | PASS | Internal Snapshot uses native BackupInit/Step(16)/Close, pinned read snapshot, 5s context bound and per-step checks; active source writer, cancelled admission and source reuse tested |
| FDN-AC-16 | PASS | TestNativeOnlineSnapshot: isolated read-only integrity_check=ok, expected rows, captured IDs/generation unchanged, source commits normally, existing target not overwritten; no restore activation |
| FDN-AC-17 | PASS | Final CGO_ENABLED=0 Linux amd64+arm64 go build and test-binary compilation; ELF static architecture evidence G4; final rebuilt after G5 source change |
| FDN-AC-18 | PASS с разрешённым NOT_RUN | Native Linux amd64 normal suites на tmpfs и ext-family; native Linux arm64 NOT_RUN (не предоставлен), mandatory QA-003 follow-up; cross-build не runtime |
| FDN-AC-19 | PASS | Final normal suite, race (CGO instrumentation only), vet, mod verify, gofmt/diff checks; обязательных skips нет |
| FDN-AC-20 | PASS | go list -deps: 135 packages, единственный IOFabric package canonical go-ioerrors; direct sole ncruces, без optional imports/custom VFS/driver abstractions |
| FDN-AC-21 | PASS | docs/DEVELOPMENT.md содержит фактические commands, pins, format, internal interfaces и limitations; README/status обновлены, no production/performance promise |
| FDN-AC-22 | PASS | Эта полная матрица 30 уникальных AC и G0–G5 commands/evidence; старые PoC coverage распределены ниже, пропуски не скрыты |
| FDN-AC-23 | PASS | Один cumulative self-review, staged source/docs-only diff, inventory/link/format/dependency checks, failed attempts сохранены; нет DB/binary/secrets в tracked outputs |
| FDN-AC-24 | PASS при подтверждённом финальном readback | Каждый G0–G4 commit pushed/read back; G5 containing commit/remote exact SHA/blob, clean worktree подтверждаются handoff; Owner Acceptance PENDING, STOP перед CORE |
| FDN-AC-25 | PASS | Shared CSPRNG UUIDv7 generic primitive с distinct typed Database/StorageGeneration IDs, canonical text/JSON/BLOB16, invalid Nil/version/variant/shape/binary rejects; TestUUIDv7 |
| FDN-AC-26 | PASS | Atomic minimal catalog/bootstrap/application_id 0x696f4544/format 1/capability, persisted UUIDv7 IDs; optional bounded description empty/roundtrip; foreign/future/incomplete rejects без data mutation |
| FDN-AC-27 | PASS | Independent DB writers, duplicate same/cross-process owner denial, symlink/ancestor/hardlink/permissions negative cases; stable lock, private root/main/WAL/SHM/lock modes |
| FDN-AC-28 | PASS | Crash frees kernel ownership, same lock inode retained, IDs/generation unchanged; repeated failed Open cleans resources; active/BUSY driver cannot cause premature ownership release |
| FDN-AC-29 | PASS | TestInspectBinaryIdentityAndUnsupportedModes queries actual BLOB type/16 bytes/hex order; offline Inspect preserves main and IDs, no missing create/live bypass; unsupported modes explicit |
| FDN-AC-30 | PASS | Developer notes describe directory/lock/generation/Description/capability/lifecycle boundaries; traceability below includes ADR-141–217; no auto restore/P1 claimed implemented |

## Architecture / build / runtime coverage

| Target / layer | Результат | Предел evidence |
| --- | --- | --- |
| Linux amd64, Go 1.27.5, CGO=0 | Native runtime/build/regression PASS | Kernel 6.18.68-1-MANJARO; synthetic local fixtures, tmpfs и ext-family /var/tmp |
| Linux amd64, CGO=1 race instrumentation | PASS | Race helper processes реально запускаются; нет production CGO dependency |
| Linux arm64, CGO=0 | Build + test-binary compilation PASS | Native execution NOT_RUN; нет эмуляции/провижининга, QA-003 до support/release |
| Process crash | PASS | SIGKILL after acknowledged commit + uncommitted Tx; не OS/power crash |
| WAL/checkpoint/native backup | Focused smoke PASS | Не rare upstream fault reproduction, не full public artifact/restore workflow |
| OS/power/device flush / ENOSPC injection / performance | NOT_RUN — outside FDN | Core/QA/product target gates сохраняются, гарантии не заявлены |
| Public CRUD/schema/query/TTL/security/migration/Watch/History/CLI/adapters | NOT_IMPLEMENTED — outside scope | CORE-001 и последующие стадии не запускались |

## Traceability и отсутствие scope creep

- ADR-140 / former PoC AC-01/02 → FDN pins/build, QA-003 native обоих targets. AC-03/04/05/06 → FDN SQL/Tx/concurrency smoke, полная schema/index/query/CAS conformance CORE-001/002 + QA. AC-07/08 → CORE-004/QA TTL/Consume, не FDN.
- Former AC-09 → FDN process-crash smoke и QA-002 actual product contract; AC-10 distinct OS/power → QA/product target, без FDN VM. AC-11/12 → FDN basic negative и CORE-003/006/QA-002 full failure/recovery. AC-13 → FDN native snapshot smoke и CORE-006/QA full artifact/activation. AC-14–16 → CORE-005/006/007 + QA export/migration/protection, не FDN. AC-17 resources → CORE-003/QA-003 actual EDB; AC-18 selection закрыта ADR-140, production acceptance только QA/release.
- ADR-141–151: реализованы только минимальный format/catalog, typed UUIDv7, managed ownership, explicit basic lifecycle/admission/preflight. Полные public modes/catalog registries/maintenance и CLI не реализованы.
- ADR-152: только optional Database Description, no structural semantics; остальные descriptor descriptions в Core.
- ADR-153–159: только internal connection/transaction/admission seam. Нет full mutation executor, public middleware/CRUD hooks или speculative projections.
- ADR-160–168: минимальное безопасное Create, но нет full Manifest/Bootstrap/Provision engine.
- ADR-169–178: только общие UUIDv7/system timestamp primitives; full codec registry/type/query matrix и optional infrastructure codecs остаются Core/later.
- ADR-179–198: SQL test fixture не является document CRUD/Batch/GetOrCreate/constraints/QuickFull API; это будущие Core deliverables. Strong References/Where Used deferred.
- ADR-199–208: не создавались History/incarnation tables, capture queues, Watch или observer/audit implementation. Текущий seam не обещает public exactly-once/idempotency/poisoned-mutation API.
- ADR-209–215: нет BackupManager/CLI/scheduler/optional SDK; minimal tests не developer testkit будущих capabilities; full support matrix Core/QA.
- ADR-216/217: уже имеющийся StorageGeneration metadata сохранён; нет migration approval API или incarnation scaffolding. Проверки generation-bound migration и History Restore только CORE-007/QA-002/P1-007.

Нормативные ADR, Foundation Design, ADR Register, AGENTS.md и принятый предыдущий
архитектурный отчёт не менялись: новый нормативный контракт не принимался,
review acceptance/history не переписывались. Фактический execution status обновлён
в README, Roadmap, текущем ТЗ и этом отчёте. Их исходные NOT STARTED формулировки
в датированном architectural baseline не являются текущим implementation status.

## Ограничения и остаточные gates

- Native arm64 не выполнен, QA-003 обязателен. FDN не qualification/release v0.1.0; Owner Acceptance отдельно.
- Linux procfs, local filesystem allowlist и cooperating private owner обязательны. Сторонние raw SQLite/same-UID/root, external path replacement, bind/mount hostile operations не защищаются и не тестировались. Это не RBAC/hostile-process sandbox.
- Библиотека не меняет process umask/GOMEMLIMIT. Sidecars, созданные нативным VFS внутри уже private root, получают 0600 до Ready. Проверены реальные file modes, но не полный ACL/SELinux/mount/hardware matrix.
- Read-only inspection не пишет catalog/data; native runtime SHM может создаваться/обновляться под ownership. Full integrity scan не выполняется каждым обычным Open.
- Arbitrary Go callback невозможно принудительно остановить. Close timeout/BUSY сохраняет ownership; нужен release callback/statement и повтор Close. Если startup/inspection cleanup неуверен, resources остаются rooted/quarantined; нет auto unlock/reset. Fault injection всех native close/fsync/unknown-commit ветвей не проводился и не выдаётся за PASS этих будущих QA cases.
- Snapshot errors могут оставить неполное owned staging evidence. Нет immutable bundle publication protocol, retention/remote upload/restore generation activation или caller reconciliation workflow: CORE-006. Snapshot не permission для открытия recovery clone как независимого writable DB.
- Public CRUD/Tx poison/CAS/TTL/type/security contracts начинаются в Core; internal SQL callbacks доверенные и не предназначены для app hooks. Idempotency/outbox/production security не заявлены.
- Размеры cache/pool/timeout заданы и проверены для foundation smoke, не SLA/RSS/disk hard caps. Никаких performance чисел или power-loss гарантий из коротких test timings не выводится.

## Git publication / final handoff

| Checkpoint | Commit | Публикация / readback |
| --- | --- | --- |
| G0 | `4a4e2287be0c66f3d04dda11466c3765f591b3f0` | main push/fetch/HEAD + published content verified |
| G1 | `2b82026e6b7a7355537a7f6beca0ec4189e1b5c8` | main push/fetch/HEAD + changed files byte readback PASS |
| G2 | `9b79de3e2ac85cc916c38811932e7e99c238638b` | main push/fetch/HEAD + changed files byte readback PASS |
| G3 | `61c1f2afb893fd839fb3c472b4ac5748bec73a25` | main push/fetch/HEAD + changed files byte readback PASS |
| G4 | `a3c8e8de7ffd060ca1e48fe0215a190b0f0ac256` | main push/fetch/HEAD + changed files byte readback PASS |
| G5 | Containing commit of this report; parent `a3c8e8de7ffd060ca1e48fe0215a190b0f0ac256` | Exact published/final HEAD and blob hashes returned after commit/readback in handoff |

Starting HEAD: `dbca249f8b7ec0b2f23e184ec0309ff6027ebad1`; branch main; approved
architecture baseline `9c46c9bfaa1bc1e8a951a424d22e1703dd7e6b1d`. Final HEAD —
содержащий этот отчёт G5 commit (точный SHA после публикации в handoff, не
выдуманный hash внутри собственных bytes). Публикация fast-forward, без force,
amend/history rewrite и EDB tags. Каждый предыдущий checkpoint завершён до
перехода к следующему. Final readback сравнивает remote ref, commit, все changed
file bytes/blob IDs, report/go.mod, отсутствие артефактов и clean worktree.

**Technical PASS. Owner Acceptance PENDING. CORE-001 NOT STARTED / NOT AUTHORIZED.
STOP: следующие работы только после Owner Acceptance и отдельного launch.**
