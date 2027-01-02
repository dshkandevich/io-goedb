# EDB-SPRINT-001-R1 — Targeted Findings Closure

Дата: 2027-01-02. **EDB-SPRINT-001-R1 — TECHNICAL PASS — G0–G5 / 18 AC**. Owner Acceptance **PENDING**.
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
| R1-AC-15 | PASS | G0–G4 evidence + G5 final matrix on frozen SHA |
| R1-AC-16 | PASS | G5 matrices: 4 CLOSED / 9 reopened PASS / all8 S01 PASS; historical blobs unchanged |
| R1-AC-17 | PASS | single independent r1_final_review PASS on80030c14; no unresolved mandatory findings |
| R1-AC-18 | PASS subject to publication readback | full report/status docs; final containing SHA and remote equality/byte readback confirmed in handoff |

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

## G5 — единый corrected candidate и финальная матрица

Frozen/reviewed source candidate: **`80030c14d135359d5eac0d339f6ab3e445acf563`**,
G4 опубликован/readback и clean перед запуском. Это единственный source для всех
проверок ниже и единственного независимого review R1; после него только docs/status.
Все команды `GOTOOLCHAIN=go1.27.5 GOWORK=off`, native `linux/amd64` / `x86_64`.
В normal/race собственные отдельные TemporaryDirectory fixtures под `/var/tmp`,
statfs **ext2/ext3** (локальная ext-family FS). Build binaries в owned temp,
удалены через TemporaryDirectory lifecycle. Нет provisioning/root/production/PoC.

| Команда / среда | Exit / result | Wall / package evidence |
| --- | --- | --- |
| CGO0 `go test ./... -count=1 -timeout 120s` | 0 PASS | 1.287s; root1.013s, identity0.002s, engine0.495s; retained TestSprintComposition + FDN/Core + all R1 |
| CGO1 `go test -race ./... -count=1 -timeout 180s` | 0 PASS | 7.242s; root4.915s, identity1.013s, engine3.742s; CGO instrumentation only |
| CGO0 `go vet ./...` | 0 PASS | 0.146s |
| `go mod verify` | 0 PASS | 0.261s, all modules verified |
| CGO0 GOOS=linux GOARCH=amd64 `go build ./...` | 0 PASS | 0.218s |
| Same `go test -c -o <owned-temp>/amd64/ ./...` | 0 PASS | 0.374s; root/identity/sqlite: statically linked x86-64 ELF |
| CGO0 GOOS=linux GOARCH=arm64 `go build ./...` | 0 PASS | 0.281s |
| Same `go test -c -o <owned-temp>/arm64/ ./...` | 0 PASS | 1.026s; statically linked ARM aarch64 ELF |
| Native arm64 runtime | NOT_RUN (allowed) | target не предоставлен; accepted FDN limitation, QA-003 mandatory |
| CGO0 `go test ./internal/sqlite -run '^TestRuntimeAndRoleConfiguration$' -v -count=1 -timeout 30s` | 0 PASS | wall0.253s / package0.004s; runtime/roles ниже |
| `go list -deps -f '{{if not .Standard}}{{.ImportPath}}{{end}}' .` | 0 PASS | 0.062s; actual root graph ниже |
| `go list -m all` | 0 PASS | 0.010s; unchanged upstream module graph |
| `gofmt -l .` / `git diff --check` | 0 PASS | no output; 0.036s /0.002s |

Точная toolchain **go1.27.5 linux/amd64**, directive `go 1.26.0`. Root module
`github.com/dshkandevich/io-goedb`. Pins unchanged byte-for-byte в go.mod/go.sum:
ncruces/go-sqlite3 **v0.39.1**, go-ioerrors **v0.1.1**, go-sqlite3-wasm/v6
**v6.9.35500**, julianday **v1.0.0**, x/sys **v0.51.0**. Runtime SQLite **3.55.0**:
`2026-12-07 14:18:39 c63252be05c68d554991a6c822b67595ea358916c16f2c27d1c611000e56a985`.
JSON/STRICT, THREADSAFE=0/MUTEX_OMIT, OMIT_LOAD_EXTENSION/SHARED_CACHE,
API_ARMOR. Managed role WAL/FULL overrides native DEFAULT_WAL_SYNCHRONOUS=1,
retained fresh/reused connection resource tests PASS в full suite.
Actual nonstdlib root graph: ioedb/internal identity/sqlite, ncruces generated/vfs/
helpers, julianday, x/sys/unix и единственный mandatory IOFabric SDK go-ioerrors.
Upstream module graph содержит unused extension/tool modules, не root imports;
нет другого driver/SDK/adapters/permanent replace/workspace или изменения pins.

Архитектурная сверка узкая по corrective diff: действующие root exported signatures,
format4/catalog/index DDL/UUIDv7/revisions/WAL/FULL и ownership не изменены;
existing mutation/admission paths сохранены. Only internal validator helper added,
никакого public raw SQL или repair/reopen; byte expressions не меняют persisted data.
Accepted ADR/Foundation неизменны. Исторические пять report blobs сверяются с baseline.

### Итоговые closure matrices (independent reviewer PASS)

| Finding | Severity | Implementation/test evidence | Final disposition |
| --- | --- | --- | --- |
| R-01 | HIGH | G1, bulk.go GetMany / maintenance RecheckStorage / early public guards; TestR1Reentry/OtherScopedEntrypoints | CLOSED |
| R-02 | HIGH | G2, internal/sqlite/catalog.go:110 ValidateMetadata / verify.go:39; 30 negative cases + fresh/reopen/budget/no-write | CLOSED |
| R-03 | MEDIUM | G3, bulk.go:170/196 prepareBulk/bulkPreflight; counting codec early stop + count/bytes/rollback | CLOSED |
| R-04 | MEDIUM | G4, query.go:246–258; real persisted NUL/query + independent Go reference predicates | CLOSED |

| Reopened AC | Evidence supplement on corrected candidate | Status |
| --- | --- | --- |
| C002-AC-10 | R-04 prefix/suffix/contains NUL, retained bounded arrays/scans | PASS |
| C002-AC-11 | new literal Go oracle + retained TestQueryIndependentOracle | PASS |
| C002-AC-16 | R-01 reentry, legitimate bound read/write, retained snapshot/poison/scope | PASS |
| C002-AC-24 | R-03 early count/bytes/context/error, ordinal and rollback + retained native constraint batch | PASS |
| C003-AC-01 | R-03 early budget enforcement + retained resource options/limits | PASS |
| C003-AC-04 | R-03 cancellation/preparation admission + retained invalid/profile/admission checks | PASS |
| C003-AC-13 | R-02 metadata check in same bounded Quick/Full snapshot, retained stats/inspect | PASS |
| C003-AC-14 | R-02 Open-shared actual metadata/identity/format/capabilities + retained actual records/index/codec checks | PASS |
| C003-AC-15 | R-02 negative metadata matrix and main/WAL no-write + retained payload drift/no-repair | PASS |

### Актуальная S01 матрица (original FAIL неизменен)

| ID | Original | Corrected candidate | Evidence |
| --- | --- | --- | --- |
| S01-AC-01 | FAIL | PASS | 4 исторических step reports/95 AC/20 checkpoints сохраняются, 9 reopened AC выше; оставшиеся86 подтверждены retained final regression, без повторного исполнения20 gates |
| S01-AC-02 | PASS | PASS | G5 полный persistent regression + TestSprintComposition на corrected candidate |
| S01-AC-03 | PASS | PASS | G5 race/vet/mod/format/runtime/pins/root graph |
| S01-AC-04 | PASS with limitation | PASS with same limitation | G5 CGO-free builds/test binaries amd64/arm64, native amd64; native arm64 NOT_RUN/QA003 |
| S01-AC-05 | FAIL | PASS | G1–G4 correction + узкая invariant/diff check G5, no scope drift |
| S01-AC-06 | FAIL | PASS | единственный independent corrective reviewer ниже; original cumulative review не повторялся |
| S01-AC-07 | PASS | PASS | developer/README/roadmap/AGENTS/TZ current statuses, accepted architecture immutable |
| S01-AC-08 | PASS | PASS subject to readback | R1 report supplements original; final docs-only commit/readback в handoff |

### Independent risk review — ровно одна

Agent `/root/r1_final_review` (не implementer), READ-ONLY, exact reviewed candidate
80030c14d135359d5eac0d339f6ab3e445acf563. Объём только corrective delta от
63bde7fc66ce3f2ca79e1db923a30023aabfc859, closure R-01–04, new regressions и
непосредственно связанные контракты/reopened AC; не повторный architecture/FDN review.
Verdict **PASS — no unresolved mandatory findings**. Проверены production delta,
retained call paths, regression strength и связанные Foundation/ADR contracts.
Reviewer подтвердил R-01–04 CLOSED с прежними severity (2 HIGH / 2 MEDIUM),
R1-AC-03–14/17 и все девять reopened AC. Просмотрел supplied cumulative command evidence,
полную suite повторно не запускал; файлов/source не менял. Подтвердил неизменность
ADR/pins/public signatures/format и пяти historical reports относительно authorization.
Новых обязательных замечаний нет (CRITICAL/HIGH/MEDIUM/LOW OPEN: 0/0/0/0).
Ровно один независимый corrective review, без per-checkpoint reviewer или source
correction/re-review после candidate. Historical original review FAIL сохраняется.

Итог: **6/6 checkpoints, 18/18 R1 AC, 4/4 findings CLOSED, 9/9 reopened step AC,
8/8 current S01 AC PASS**, при успешной финальной publication/readback по handoff.
Sprint01 eligible for Owner Acceptance, автоматически не принят. Все required
checks выполнены; native arm64 NOT_RUN — только разрешённое исключение выше.
Финальная docs-only проверка: relative targets/AC IDs/index/artifacts/historical
blobs/source freeze PASS; фактическое завершение Git publication после commit
подтверждается в handoff. Если publication не подтверждена, AC18/S01-AC08 не PASS.

### Ограничения / Owner gate

Native arm64 NOT_RUN — accepted conditional limitation, не defect; QA-003 остаётся.
Cross-build не runtime. Cooperative callbacks/codecs не forcibly interruptible;
нет hard RSS/quota/SLA или physical power-loss/production readiness claims. Clock
trust/continuity, experimental format4 и deferred P0/P1 limitations прежние. Format,
API domain strings/NUL, budgets и semantic error safety не сужались для closure.
FDN previously Owner Accepted, отдельная повторная qualification не проводилась.
Owner Acceptance Sprint01/R1 PENDING; next safe step только Owner decision.
SPRINT-002 / CORE-005 NOT STARTED / NOT AUTHORIZED. No automatic R2/release/P1.

### Публикации checkpoints / immutable provenance

| Checkpoint / event | Commit SHA | Readback |
| --- | --- | --- |
| G0 baseline evidence | 921bd2f62a08bdbe63d790ab46c79df5ded929e5 | PASS |
| G1 R-01 | b9e2cb4f60e13cbaa30d4524d494713b7222fea8 | PASS |
| Owner guide sync | f61468fb8cde43a404a59a4784c840c1efbe57b2 | safe FF preserved; docs-only |
| G2 R-02 | 3cf2090caaf029fb7a800398fb6f9523f75541fe | PASS, post-push transport retry documented |
| G3 R-03 | 32477f599d110b01259d05e0f9b9b43377ec4e36 | PASS |
| G4 R-04 / frozen G5 source | 80030c14d135359d5eac0d339f6ab3e445acf563 | PASS |

G5 final docs-only publication parent — frozen candidate выше; containing SHA/actual
remote HEAD и readback сообщаются после commit в handoff, не self-referential hash.

Финальная сверка документов: README/roadmap/AGENTS, Sprint01/R1 TZ и текущие статусы
CORE001–004, developer guide обновлены. Нормативные ADR/Foundation, go.mod/go.sum,
исторические CORE001–004/Sprint01 reports намеренно не редактировались. Подробная
история failed attempts и transport interruption выше не удалена. Остаточных blockers
для технического R1 PASS нет; Owner Acceptance Sprint01/R1 **PENDING**. **STOP.**

Final static check сначала ошибочно включил private prepareBulk в public-signature regex
из-за вложенной callback signature. Ограничен только parser receiver в disposable
checker; повторная сверка signatures/18+9+8 matrices/relative targets PASS.
Исходники и тесты не изменялись, повторная Go suite не требовалась.
