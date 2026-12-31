# EDB-SPRINT-001 — cumulative evidence

Дата задания: 2026-12-31. Статус: **S-G1 FAIL / STOP — 4 unresolved mandatory findings**.
**Owner Acceptance PENDING.** Sprint02 / CORE-005 / releases / P1 не запускать.

## Объём и результаты шагов

Owner авторизовал весь Sprint01; четыре шага выполнены последовательно с отдельными
checkpoint commit/push/readback и отчётами. Технические PASS шагов — собственные
целевые проверки до cumulative gate, не независимое принятие всей архитектуры.

| Шаг | Checkpoints | AC | Отчёт | Опубликованный G4 |
| --- | --- | --- | --- | --- |
| CORE-001 | G0–G4 | 24 | [полная матрица](EDB-CORE-001.md) | 0ec4a66bb092fd048548d573e62996d38c74ab37 |
| CORE-002 | G0–G4 | 27 | [полная матрица](EDB-CORE-002.md) | ed3a6bcfef6846aa2833cdaccf5d64edea21e7fb |
| CORE-003 | G0–G4 | 20 | [полная матрица](EDB-CORE-003.md) | b16c53f6de7c3a91d0cd1a937331118c8b926079 |
| CORE-004 | G0–G4 | 24 | [полная матрица](EDB-CORE-004.md) | 2b5fb99c16e99bfcbf660f84744dfa0a63c76386 |

95 уникальных step AC /20 checkpoints представлены в исторических step reports.
Это не 95 принятых cumulative AC: замечания R-01–04 вновь открывают перечисленные
ниже требования CORE-002/003. Исторические отчёты сохранены без переписывания.
Код: explicit public lifecycle, catalog/manifest/schema/registry/CRUD, native indexes/
query/cursor, Tx/CAS/bulk/GetOrCreate/observer, resources/checkpoint/verification,
TTL/clock/Consume/reuse/cleanup. Root dependencies/pins без изменений; accepted ADR
не изменены. FDN принят ранее, не повторялся отдельным этапом. Нормативные решения
не переписаны: текущая реализация сверяется cumulative review.

## Известные failed attempts и исправления до reviewer

- CORE001 G0 selector не включил UUID test; исправленный TestUUIDv7 отдельно PASS.
- CORE001 G2 синтаксис отрицательной границы `<-` исправлен, targeted PASS.
- CORE001 G4 finalizer не вызывался; тест обнаружил нулевой результат/неоткат.
  Вызов перенесён внутрь Tx до COMMIT, те же проверки PASS.
- CORE002 G1 oracle обнаружил absent Default→JSON null при catalog roundtrip,
  меняющий missing nullable field. Исправлен omitempty; добавлена проверка presence
  после публичной записи. Исходный CORE001 report сохранён как историческое evidence.
- Перед S-G1 дополнительно исправлен poison при failed mutation до входа/context/
  concurrency; atomic first failure сохраняется, ignored wrong-context test rollback
  PASS. Compatibility differences включают safe expected/actual version/hash;
  availability taxonomy уточнена. Targeted Tx/TTL checks и focused race PASS.
- Негативная duplicate-json-tag fixture задана reflect.StructOf, чтобы штатный vet
  не считал намеренно некорректный статический test struct ошибкой исходников.

Это обычные локальные исправления до единственного reviewer; отдельных циклов
review/fix/re-review не было. После immutable reviewed candidate source не меняется.

## S-G1 — итоговая матрица 8 AC

| ID | Статус | Evidence / ограничение |
| --- | --- | --- |
| S01-AC-01 | FAIL | 4 отчёта/95 ID/20 checkpoints опубликованы, но обязательные требования CORE-002/003 вновь открыты R-01–04; текущий all-step PASS не подтверждён |
| S01-AC-02 | PASS | Full persistent regression native Linux amd64 на ext-family /var/tmp; TestSprintComposition |
| S01-AC-03 | PASS | Full race/vet/mod verify/gofmt/actual root graph/runtime identity, unchanged pins |
| S01-AC-04 | PASS с разрешённым NOT_RUN | CGO0 amd64/arm64 build/test binaries; native amd64 PASS, native arm64 NOT_RUN/QA003 |
| S01-AC-05 | FAIL | Cumulative contract check: R-01–04, Tx/query/resource/integrity contracts не соблюдены полностью |
| S01-AC-06 | FAIL | Единственный independent reviewer: FAIL; 2 HIGH + 2 MEDIUM mandatory, все OPEN; STOP выполнен |
| S01-AC-07 | PASS | README/Roadmap/AGENTS/TZ/developer guide отражают FAIL/STOP и известные пробелы, retained GoDoc/examples проверены regression; accepted ADR без изменений |
| S01-AC-08 | PASS при подтверждённом handoff | Этот docs-only report/status commit публикуется main; фактический SHA/remote HEAD/byte readback/clean tree приводятся после публикации в handoff. Ошибка публикации отменяет PASS этого AC |

## Проверки и ограничения

Immutable source/reviewed candidate: `63bde7fc66ce3f2ca79e1db923a30023aabfc859`.
Опубликован/readback/clean до запуска S-G1. Source после этого SHA не менялся;
финальная публикация изменяет только документацию/status/evidence.

Все команды: `GOTOOLCHAIN=go1.27.5 GOWORK=off`, native host Linux x86_64.

| Проверка | Результат | Фактическое evidence |
| --- | --- | --- |
| CGO0 `go test ./... -count=1 -timeout 120s` | PASS /exit0 | owned TemporaryDirectory в /var/tmp, statfs ext2/ext3; root0.688s, identity0.002s, engine0.555s; total1.063s |
| CGO1 `go test -race ./... -count=1 -timeout 180s` | PASS /exit0 | separate owned local-disk fixtures, root2.841s, identity1.012s, engine3.693s; total5.838s |
| `go vet ./...` | PASS /exit0 | 0.274s |
| `go mod verify` | PASS /exit0 | all modules verified,0.190s |
| CGO0 Linux amd64 `go build ./...` / `go test -c -o <owned-temp>/ ./...` | PASS /exit0 | 0.335s/0.433s, file: statically linked x86-64 ELF |
| CGO0 Linux arm64 те же команды | PASS /exit0 | 0.314s/0.947s, file: statically linked AArch64 ELF |
| Native arm64 runtime | NOT_RUN, разрешено | native target не предоставлен, provisioning не выполнялся; QA003 обязательно |
| Runtime metadata focused retained test | PASS /exit0 | SQLite3.55.0 / source ID ниже; fresh/reused role checks |
| gofmt / diff / tracked Markdown targets / artifacts / pins | PASS | no formatting output, diff check; no tracked DB/WAL/SHM/lock/binaries/logs; go.mod/go.sum unchanged |

Официальный `go version go1.27.5 linux/amd64`, go directive1.26.0.
Pins: ncruces0.39.1, go-sqlite3-wasm/v6 6.9.35500, go-ioerrors0.1.1,
julianday1.0.0, x/sys0.51.0. Runtime SQLite source:
`2026-12-07 14:18:39 c63252be05c68d554991a6c822b67595ea358916c16f2c27d1c611000e56a985`.
THREADSAFE=0/MUTEX_OMIT, OMIT_LOAD_EXTENSION/SHARED_CACHE, API_ARMOR, JSON/STRICT;
managed WAL/FULL verified. Actual root non-stdlib package graph: internal packages,
ncruces/native generated code/julianday/x/sys and sole mandatory IOFabric go-ioerrors.
Expanded upstream module graph includes unused extension/tool modules and не выдаётся
за actual root imports. No alternate SQLite driver, permanent replace/workspace,
adapter/SDK/module migration. Cross outputs удалены owning TemporaryDirectory lifecycle.

Static Markdown check сначала ошибочно интерпретировал bare generic Go signatures как
links; подписи оформлены inline code в developer guide, повторный target check PASS.
Source не изменён. Отдельный Git Guard отсутствует; выполнен ручной scoped index/diff/
artifact review по AGENTS. Full suites запущены по одному разу, не на каждом шаге.

Не выдавать targeted suites предыдущих шагов за final regression. Все fixtures
локальные synthetic/private/bounded; ни production, ни VM, ни physical power/disk fill.
Cross-build не native arm64 runtime. Native arm64 NOT_RUN допустим по принятому FDN,
обязателен QA003. Cache/WAL/disk targets не hard RSS/quota/SLA. Clock general baseline
доверяет корректному OS времени, strict требует injected trust/continuity; persistent
floor/универсальная защита rollback не реализована и не обещается. Callback contracts
cooperative, Go не может насильно остановить произвольный application code.
Core format4 experimental, старые Core2/3/FDN1 public Open отвергает без upgrade.
No protected fields/full artifact Backup/Restore/migration/adapters/Watch/History/P1.
Owner Acceptance PENDING независимо от технического результата.

## Git provenance

Checkout `/add/global/projects/go-libs/go-ioedb`, origin
`git@github.com:dshkandevich/io-goedb.git`, branch main.
До pre-sync HEAD `a354e734644b6d49ef373bad8285d31761acbe30`; чистый main отставал2,
fast-forward baseline `7ccc4098636d02cc8af04fb02f25eea739e4a80c`.
В ходе G2 CORE001 безопасно включён owner documentation commit
`51964cabb9c1b30d558bf6c67a4469a548065caf` о Sprint02; это не его launch.
Никаких force/reset/stash/rebase/PR/tag/release. Все checkpoint publication readbacks
зафиксированы в следующем отчёте/этом handoff. Source freeze/pre-review correction commit: `63bde7fc66ce3f2ca79e1db923a30023aabfc859`.
Он же parent финального docs-only commit; его собственный published SHA сообщается
после commit в handoff, self-referential SHA не выдумывается.

```text
5bcd2191ebe070d36692c39d1aa29007a894edb4 feat(core-001): expose owned lifecycle and shared identity domains (G0)
fc218857e2b416c1ba237cca24c0f2787c0ca60b feat(core-001): atomically bootstrap versioned catalog and physical collections (G1)
51964cabb9c1b30d558bf6c67a4469a548065caf docs: specify EDB-SPRINT-002 production capabilities and functional QA
1f13e62d9988cb60c3ee6eb2e0215f23eb478fe1 feat(core-001): compile strict typed schemas and canonical wire validation (G2)
e161b8bda7f4f7effe6b5906aa21d467553b0553 feat(core-001): bind explicit codec and validator registries to manifests (G3)
0ec4a66bb092fd048548d573e62996d38c74ab37 feat(core-001): deliver guarded typed CRUD and complete step evidence (G4)
408bd0d78462f25507868fb881ccc5ba53d843d8 feat(core-002): register and verify native scalar indexes and constraints (G0)
b0ec7fd5f930e550036e4f772e8ce5966b98a8d3 feat(core-002): compile bounded two-valued query AST and oracle (G1)
cb6849f2aee3383abb689cfd59be67d8aac8860c feat(core-002): add bounded result APIs and generation-bound keyset cursors (G2)
590ac03e377d39a838d55fe8557e483a655840fc feat(core-002): add scoped transactions, poisoned rollback and commit observation (G3)
ed3a6bcfef6846aa2833cdaccf5d64edea21e7fb feat(core-002): deliver atomic bulk and unique GetOrCreate with step evidence (G4)
092e3200bea04974dbfe1bcb1cf7a5190a3938fb feat(core-003): enforce resource profiles and bounded shared admission (G0)
27041507827dd22b6f261e59c5f17bfc4da443b7 feat(core-003): coordinate bounded native checkpoints and storage stats (G1)
f94e786e4db4f42d57e75a02ae493bf414f60354 feat(core-003): guard disk growth and qualify bounded native StorageFull (G2)
22b1db2dc2faaf6a6f198eb2b634f2e9bc107cad feat(core-003): verify native catalog and actual record integrity without repair (G3)
b16c53f6de7c3a91d0cd1a937331118c8b926079 feat(core-003): verify maintenance drain and complete resource step evidence (G4)
db5cd371315e3e209f441e7bfe4f54301a993905 feat(core-004): persist TTL policies and enforce trusted absolute deadlines (G0)
242063a9452b59a484e10fb4b59529186221a429 feat(core-004): qualify fresh visibility, strict clock and expiry CAS (G1)
37044f430e0ee3e7d9c4b1475375830795c17b08 feat(core-004): reuse exact expired unique conflicts and atomically consume (G2)
519ab44e8fc58d42a6505762c67e71148e5b93b1 feat(core-004): add indexed bounded cleanup and opt-in worker lifecycle (G3)
2b5fb99c16e99bfcbf660f84744dfa0a63c76386 feat(core-004): verify TTL composition and complete step evidence (G4)
63bde7fc66ce3f2ca79e1db923a30023aabfc859 final source candidate: pre-review hardening and cumulative evidence
```

## Единственная независимая cumulative risk review

Reviewer: отдельный agent `/root/sprint_final_review`, не исполнитель реализации.
Reviewed commit всех evidence ниже: `63bde7fc66ce3f2ca79e1db923a30023aabfc859`;
диапазон от baseline `7ccc4098636d02cc8af04fb02f25eea739e4a80c`.
Reviewer проверил cumulative Go source/tests, четыре полных step reports, ТЗ и
применимые нормативные контракты. Полученные от исполнителя regression/race/vet/
mod/cross-build результаты учтены отдельно; reviewer дополнительных тестов и
runtime reproduction не запускал, файлов не менял. Verdict **FAIL**, четыре
обязательных замечания **OPEN**. Один review, без correction/re-review loop.
Ни одно замечание не исправлялось после verdict; все исходники остались candidate.

| Severity | Количество | Disposition |
| --- | --- | --- |
| CRITICAL | 0 | — |
| HIGH | 2 | R-01/R-02 OPEN mandatory |
| MEDIUM | 2 | R-03/R-04 OPEN mandatory |
| LOW | 0 | — |

### R-01 — HIGH: scoped Tx reentry через GetMany/RecheckStorage

Тип: concurrency / snapshot correctness / admission. Confidence HIGH.
Evidence: [bulk.go:16–22](../../bulk.go), [transaction.go:80](../../transaction.go),
[maintenance_linux.go:140](../../maintenance_linux.go); ADR-052/186.
GetMany не вызывает существующий rejectReentry и открывает другой reader.
Вызов `GetMany(scopedCtx, ids)` внутри WriteTx после provisional Insert возвращает
missing, после provisional Replace — прежнее committed значение. В ReadTx при
двух readers возникает другая snapshot; при одном reader — ожидание собственного
занятого pool до deadline. RecheckStorage внутри собственного WriteTx аналогично
ждёт занятый writer. Scoped context позволяет обнаружить нарушение; это не принятая
оговорка об отсутствии goroutine-local detection.
Последствия: нарушение scoped Tx semantics, противоречивое чтение и self-wait.
Минимальное исправление: общий reentry guard до admission/preparation; targeted
negative cases для GetMany внутри ReadTx/WriteTx с одним/двумя readers и
RecheckStorage внутри WriteTx. Затронуты C002-AC-16, S01-AC-05/06.
Owner: требуется отдельный допуск follow-up после STOP; изменения контракта не нужны.

### R-02 — HIGH: ложный PASS Quick/Full Verify без database metadata

Тип: integrity / format validation. Confidence HIGH.
Evidence: [verify.go:67](../../verify.go), [catalog.go:330,446](../../catalog.go),
[internal/sqlite/catalog.go:63](../../internal/sqlite/catalog.go); ADR-198.
Verify вызывает loadCatalog, проверяющий collection/schema/index registries,
но не актуальные `_ioedb_database`, application/user version и required capabilities.
Таблица database лишь разрешена whitelist, а records сверяются с cached GenerationID.
Сценарий: после Open потерян singleton metadata row либо повреждены DatabaseID/
required capabilities, остальные registries и native integrity валидны. Verify
способен вернуть Passed=true, хотя повторный Open отвергнет БД.
Последствия: ложное подтверждение целостности и несовместимость Verify/Open.
Это недостаточная verification, не обещание защиты от hostile tampering.
Минимальное исправление: в той же snapshot проверить актуальные database metadata/
format/capabilities и соответствие открытой identity/generation; отдельный check
status и negative fixtures. Затронуты C003-AC-13/14/15, S01-AC-05/06.
Owner: отдельный follow-up после STOP; расширение архитектуры не требуется.

### R-03 — MEDIUM: bulk budget применяется после неограниченной подготовки

Тип: mandatory resource contract / cancellation. Confidence HIGH.
Evidence: [bulk.go:161,168,175,183](../../bulk.go); Foundation §24.2.
InsertMany/ReplaceMany сначала выделяют Operation[len(items)], кодируют весь вход
и сохраняют raw buffers, затем many проверяет count/bytes. DeleteMany также
выделяет весь массив до проверки Batch. При произвольно превышенном BatchRecords
или уже отменённом context library-owned preparation не ограничена.
Последствия: длительная обработка и OOM вместо bounded rejection; eventual error
на трёх элементах в тесте не доказывает раннее соблюдение бюджета.
Минимальное исправление: count/context до allocation; инкрементальная bounded
preparation с bytes/error/cancellation stop до кодирования оставшегося входа.
Затронуты C002-AC-24, C003-AC-01/04, S01-AC-05/06.
Owner: отдельный follow-up после STOP; не поднимать лимиты ради обхода finding.

### R-04 — MEDIUM: literal prefix/suffix неверны для UTF-8 строк с NUL

Тип: mandatory query correctness. Confidence HIGH (статический анализ, без runtime PoC).
Evidence: [query.go:247,256](../../query.go), [schema.go:418](../../schema.go);
ADR-042/174; reviewer дополнительно прочитал _lengthFunc/_substrFunc локального
закреплённого go-sqlite3-wasm/v6@v6.9.35500.
Строка `"abc\u0000tail"` допустима schema contract, но TEXT substr/length SQLite
останавливаются на U+0000. EndsWith(text, tail) пропускает строку, тогда как
EndsWith(text, abc) может включить её; StartsWith с NUL в literal также расходится
с literal prefix semantics. Последствия: ложноположительные/ложноотрицательные
результаты запросов на допустимых данных; существующий oracle не покрывает случай.
Минимальное исправление: NUL-safe literal comparison (например, согласованные
byte-oriented BLOB expressions) и oracle fixtures для NUL в operand/payload.
Затронуты C002-AC-10/11, S01-AC-05/06.
Owner: отдельно разрешить follow-up; сужение принятого string contract требует
явного архитектурного решения Owner и не выполнено.

## Disposition и решения Owner

S-G1 **FAIL**, итог матрицы при подтверждённой публикации: **5 PASS / 3 FAIL**.
Шаговые reports остаются историческим собственным evidence: их первоначальные PASS
не закрывают вновь выявленные обязательные дефекты. Реальные текущие blockers —
R-01–04. FDN ранее Owner Accepted; повторный FDN и новый FDN blocker не объявляются.
Native arm64/QA-003, cooperative callbacks, clock continuity, experimental format и
deferred features — принятые ограничения, не дополнительные дефекты.

Рекомендация Owner: отдельным решением разрешить ограниченную коррекцию R-01–04
в Sprint01 scope с целевыми regression fixtures и последующей явно согласованной
приёмкой. Этот handoff не запускает коррекцию, повторную review или Sprint02.
Отклонение finding/изменение принятого контракта должно быть явным решением Owner,
не молчаливым downgrade severity или исключением AC. Accepted ADR не менялись.
Owner Acceptance **PENDING**. STOP перед CORE-005/Sprint02/releases/P1.
