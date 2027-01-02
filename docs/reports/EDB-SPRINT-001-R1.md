# EDB-SPRINT-001-R1 — Targeted Findings Closure

Дата: 2027-01-02. **IN PROGRESS — G4 PASS / G5 PENDING**. Owner Acceptance **PENDING**.
SPRINT-002 / CORE-005 NOT STARTED / NOT AUTHORIZED. STOP после G5.
Основное [ТЗ](../tasks/EDB-SPRINT-001-R1.md); исторический
[FAIL](EDB-SPRINT-001.md) не переписывается. Scope только R-01–04, без изменения
ADR/API/format4/pins и повторной Foundation qualification.

## G0 — baseline и воспроизведение

Pre-sync: checkout `/add/global/projects/go-libs/go-ioedb`, origin
`git@github.com:dshkandevich/io-goedb.git`, branch main; чистый starting local HEAD
`406ff812bb371eb42b9b696778560f4dd2ce262a`, behind1. Fetch/compare `1 0`, безопасный
FF до authorization/baseline `2f5e6170e9c095526c1ae492f0858f4ca14709e8`.
Tracked Go/go.mod/go.sum byte-equivalent reviewed source
`63bde7fc66ce3f2ca79e1db923a30023aabfc859`. Неожиданного source drift/WIP нет.
Прочитаны AGENTS/roadmap/R1 и Sprint01 TZ, CORE002/003 TZ/reports, original FAIL,
применимые Foundation §§21.3/21.4/22.2/24.2, ADR042/052/174/185/186/198,
исходные query/Tx/bulk/metadata/Verify, соответствующие tests и pins.

Локальные будущие regression tests (не исправления production) выполнены на baseline:
`GOTOOLCHAIN=go1.27.5 GOWORK=off CGO_ENABLED=0 go test . -run '^TestR1' -count=1 -timeout 30s`.
Ожидаемый **exit1 / RED**, package0.331s, wall1.582s. Каждый finding воспроизведён:

| Finding / severity | Expected | Actual baseline | Постоянное покрытие |
| --- | --- | --- | --- |
| R-01 HIGH | EDB_TX_REENTRY до admission | GetMany в ReadTx readers1 deadline; readers2 разрешён; в WriteTx stale old value и missing provisional insert; RecheckStorage deadline100ms | TestR1Reentry (ReadTx/WriteTx × readers1/2), ordinary/Tx-bound/outcome checks |
| R-02 HIGH | обе Verify modes FAIL metadata | missing singleton: Quick и Full Passed=true, native/catalog PASS | TestR1VerifyMetadata с матрицей corruption/identity/schema, valid/reopen/read-only/budget |
| R-03 MEDIUM | oversized count, zero encodes | 3 items при BatchRecords2: error лишь после 12 codec calls | TestR1BulkPreflight + incremental counts/bytes/cancel/error/boundary/rollback |
| R-04 MEDIUM | Go literal prefix/suffix | persisted abc-NUL-tail: suffix tail false, suffix abc true, prefix abc-NUL-t false | TestR1QueryNUL + shared Go oracle Contains/prefix/suffix, composed queries/presence |

Первый запуск test compile FAIL из-за неверного имени constructor NewQuery;
исправлен только test fixture на действующий Select до behavioural run.
Никакая production correction в G0 не выполнялась. Красные файлы временно удержаны
в owned `/var/tmp/edb-r1-x01ht7v3`, будут опубликованы только с соответствующим fix;
intentionally failing commits не создаются. Fixtures synthetic/private/local, timeout
30s и отдельные100ms для self-wait, без инфраструктуры/production.

## Матрица R1 — 18 AC (обновляется по evidence)

| ID | Status | Evidence |
| --- | --- | --- |
| R1-AC-01 | PASS | G0 pre-sync/source equivalence, historical blobs ниже |
| R1-AC-02 | PASS | G0 четыре baseline RED, контракты и план permanent coverage |
| R1-AC-03 | PASS | G1 TestR1Reentry/OtherScopedEntrypoints + retained Tx/bulk/focused race |
| R1-AC-04 | PASS | G1 TestR1Reentry/OtherScopedEntrypoints + retained Tx/bulk/focused race |
| R1-AC-05 | PASS | G1 TestR1Reentry/OtherScopedEntrypoints + retained Tx/bulk/focused race |
| R1-AC-06 | PASS | G2 TestR1VerifyMetadata/ValidReopenAndBudget + retained Verify |
| R1-AC-07 | PASS | G2 TestR1VerifyMetadata/ValidReopenAndBudget + retained Verify |
| R1-AC-08 | PASS | G2 TestR1VerifyMetadata/ValidReopenAndBudget + retained Verify |
| R1-AC-09 | PASS | G3 TestR1BulkPreflight/CountCancellationAndReentry/IncrementalPreparation/BoundariesAndAtomicity |
| R1-AC-10 | PASS | G3 TestR1BulkPreflight/CountCancellationAndReentry/IncrementalPreparation/BoundariesAndAtomicity |
| R1-AC-11 | PASS | G3 TestR1BulkPreflight/CountCancellationAndReentry/IncrementalPreparation/BoundariesAndAtomicity |
| R1-AC-12 | PASS | G4 TestR1QueryNUL/LiteralOracle + shared query oracle/index tests |
| R1-AC-13 | PASS | G4 TestR1QueryNUL/LiteralOracle + shared query oracle/index tests |
| R1-AC-14 | PASS | G4 TestR1QueryNUL/LiteralOracle + shared query oracle/index tests |
| R1-AC-15 | NOT_RUN | G5 |
| R1-AC-16 | NOT_RUN | G5 |
| R1-AC-17 | NOT_RUN | G5 |
| R1-AC-18 | NOT_RUN | G5 publication |

## Git provenance / historical preservation

Все G0–G5 commits atomic main, fetch expected-parent перед push, fetch/remote equality
и byte readback после; собственный containing SHA сообщается в следующем checkpoint/
handoff. Ни force/reset/rebase/stash, ни tags/releases. Исторические blob IDs baseline:

| Report | Git blob |
| --- | --- |
| CORE-001 | ede3de63f81e7c07c1aeab3649705e9e4e5f013b |
| CORE-002 | 8780ccbfcac0b1096be2d41148759a271a879250 |
| CORE-003 | 1feb2bbf4ed58de283640b2055905304d25700eb |
| CORE-004 | a053dfd907fa3192e8417939eed77c7aec014e02 |
| SPRINT-001 | 31bfbc9afba7fd18fadee0a18b175a7bf16be6a0 |

## G1 — R-01 correction / PASS

G0 published/readback `921bd2f62a08bdbe63d790ab46c79df5ded929e5`.
GetMany/RecheckStorage используют существующий rejectReentry до preparation/admission.
Ограниченный просмотр public entrypoints: Get/Find/Count/Stats/Health/Verify/Maintain/
Checkpoint/ReadTx/WriteTx/common mutation уже защищали admission; bindCatalog вызывается
только lifecycle bootstrap, не публичный повторный admission. Закрыты одинаковые поздние
preparation guards Batch/Many/GetOrCreate/Insert/Replace, CleanupExpired (включая
пустой catalog) и Close (self-drain callback). Tx-bound views и контракты не менялись.

Permanent `TestR1Reentry`: readers1/2 × ReadTx/WriteTx, actual pinned read,
provisional insert/replace/read-your-writes, reentry вместо deadline/stale snapshot,
обычные GetMany/RecheckStorage после Tx и отсутствие утечки admission.
`TestR1OtherScopedEntrypoints`: early guard всех перечисленных путей, handle остаётся
ready; разрешённая bound Insert коммитится, отсутствуют посторонние записи.
R-01 HIGH: implementation/test closure подтверждена, final CLOSED зависит от G5.
C002-AC-16 дополнен этими tests, retained poison/rollback/outcome/scope tests сохранены.

Все команды pinned GOTOOLCHAIN=go1.27.5 GOWORK=off:
- CGO0 `go test . -run 'TestR1Reentry|TestR1OtherScopedEntrypoints|TestTransactions|TestTransactionCrossDB|TestCASNoop|TestBulkSnapshot' -count=1 -timeout 30s`: exit0 PASS0.032s.
- CGO1 `go test -race . -run 'TestR1Reentry|TestR1OtherScopedEntrypoints' -count=1 -timeout 60s`: exit0 PASS1.126s.
- gofmt changed source/tests и diff check PASS. Полная suite/reviewer не запускались.

## G2 — R-02 correction / PASS

G1 published/readback `b9e2cb4f60e13cbaa30d4524d494713b7222fea8`.
Внутренний engine.ValidateMetadata вызывает тот же readMetadata, что Open, на
переданном snapshot connection Verify. Проверяет app/user/format, exact metadata DDL,
singleton, UUIDv7, capabilities/creator/revision/description; actual identity/generation/
format/capabilities сравниваются с bound handle. Никакого reopen/new connection/cache-only
validation/repair. Root public API и storage format не менялись.
DatabaseMetadata отдельный PASS/FAIL с символическими safe details. При провале
ранней metadata/catalog validation TTL теперь NOT_CHECKED, не ложный PASS.

TestR1VerifyMetadata: 15 isolated cases × обе modes (30), missing singleton,
malformed database/generation UUID, different valid database/generation UUID,
app/user/format mismatch/unsupported, coherent previous format, missing/invalid/unknown
capabilities, exact DDL drift; main+WAL bytes до/после неизменны. Valid fresh/reopened
Quick/Full PASS и explicit record-budget non-PASS сохранены; retained actual payload
negative/no-repair fixture PASS. Контракты C003-AC-13/14/15 подтверждены дополнительно.
R-02 HIGH implementation/test closure, окончательно после G5 reviewer.

Pinned CGO0:
- `go test . ./internal/sqlite -run 'TestR1Verify|TestVerifyActualRecords|TestCoreCatalogDrift|TestInspect|TestCreateOpenLifecycle' -count=1 -timeout 30s`: exit0 PASS root0.121s/engine0.014s.
- После усиления no-write check main+WAL и coherent-format cases: `go test . -run 'TestR1Verify|TestVerifyActualRecords' -count=1 -timeout 30s`: exit0 PASS0.100s.
- gofmt/diff PASS; no full suite/reviewer. Snapshot scope проверен call graph:
единственный engine.Read callback содержит metadata/native/catalog/record checks.

G2 publication preflight обнаружил параллельный owner docs-only commit
`f61468f` (developer guide R1 authorization sync), не пересекающий staged G2.
До commit публикация остановлена, diff проверен; FF включил его с сохранением
собственных staged changes, без stash/reset/rebase/force. Source candidate baseline
не изменился; exact owner SHA ниже в provenance G5.

## G3 — R-03 correction / PASS

G2 published/readback `3cf2090caaf029fb7a800398fb6f9523f75541fe`, parent owner
`f61468fb8cde43a404a59a4784c840c1efbe57b2`. После успешного push post-push fetch
завис в SSH; прерван только его transport, fetch/readback повторены с bounded
ConnectTimeout/ServerAlive. Live remote HEAD, local/origin и пять файлов совпали,
worktree clean. Это transport failure, не test PASS или source defect.

Many helpers используют private prepareBulk: reentry/context/count до proportional
allocation; per-item context до/после cooperative Encode, codec error с safe ordinal,
bytes через `len(raw) > limit - used` до сохранения item. used всегда в [0,limit],
поэтому integer addition не переполняется. Тот же preflight/context/overflow-safe
accounting у Batch/many. Count/byte значения, empty-input rejection, result order,
CAS/all-or-nothing/common mutation и публичные сигнатуры не менялись.
Не обещается interrupt одного произвольного codec или bound caller-owned input.

Permanent tests: zero encodes при oversize/pre-cancelled/scoped context для
InsertMany/ReplaceMany; DeleteMany early error; empty contract. При budget overflow
второго item третий не кодируется; при cancellation/codec error первого не кодируется
оставшийся вход; errors safe/ordinal, DB count0 и writer usable. Boundary2 items и
ровно256 raw bytes PASS, result order Insert/Replace, failed second CAS Replace/Delete
откатывает первый, успешный Delete освобождает все. Retained native constraint Batch
rollback сохраняется. R-03 MEDIUM implementation/test closure, final G5 pending.
Затронутые C002-AC-24 / C003-AC-01/04 дополнены actual early-preparation evidence.

Pinned CGO0 `go test . -run 'TestR1Bulk|TestBulk|TestResourceOptions|TestR1OtherScoped' -count=1 -timeout 30s`: exit0 PASS0.035s.
Первый test compile выявил различие ioerrors.Code/string в assertion; исправлен
только cast в test, повторный запуск выше PASS. gofmt/diff PASS; no full suite/reviewer.

## G4 — R-04 correction / PASS; source freeze boundary

G3 published/readback `32477f599d110b01259d05e0f9b9b43377ec4e36`.
StartsWith/EndsWith используют byte-oriented BLOB substr/length с CAST bound operands;
Contains использует согласованный BLOB instr. Без wildcard grammar/case folding,
с прежним presence/type guard, parameterization, AST/scan bounds. Пустой suffix
сохраняет прежнюю true-for-present-string семантику. JSON extraction и binding
проверены actual pinned SQLite, CAST сохраняет accepted NUL bytes.

TestR1QueryNUL сохраняет три baseline failures теперь PASS. Новый shared-style
Go reference oracle: 14 persisted states (missing/null и12 строк), 14 literals ×
3 predicates, direct/composed/Not, Find и Count; includes NUL start/middle/end/after
NUL, repeated NUL, empty, Unicode, case, literal wildcard/escape/injection. Get
подтверждает полное сохранение NUL/string domain. Existing TestQueryIndependentOracle
дополнен empty literal cases; старые null/missing/array/type/injection/index/format
checks остаются. Публичный API/format/native index DDL не менялись.
R-04 MEDIUM implementation/test closure, окончательный CLOSED только после G5.
C002-AC-10/11 новые реальные oracle/query evidence.

Pinned CGO0 `go test . -run 'TestR1Query|TestQuery|TestNativeIndexes|TestIndexDrift' -count=1 -timeout 30s`: exit0 PASS0.054s.
gofmt/diff PASS. Полная suite/reviewer не запускались до G5.
G4 containing commit — единый corrected source candidate для G5; exact SHA записывается
после commit/readback. После freeze исходники/тесты больше не изменять.
