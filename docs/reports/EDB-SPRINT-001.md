# EDB-SPRINT-001 — cumulative evidence

Дата задания: 2026-12-31. Статус: **IMPLEMENTATION COMPLETE / S-G1 IN PROGRESS**.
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

95 уникальных step AC /20 checkpoints, проверены наличием всех ID в отчётах.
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

## S-G1 — 8 AC (текущее evidence)

| ID | Статус | Evidence / ограничение |
| --- | --- | --- |
| S01-AC-01 | PASS по step evidence | 4 опубликованных отчёта, 95 уникальных AC/20 checkpoint; cumulative correctness ещё reviewer |
| S01-AC-02 | NOT_RUN | Единая полная native local-disk regression запланирована после source freeze; TestSprintComposition сохранён |
| S01-AC-03 | NOT_RUN | Полные race/vet/mod verify/graph/runtime identity после source freeze |
| S01-AC-04 | NOT_RUN | CGO0 amd64/arm64 build + test binaries; native arm64 отсутствует, QA003 обязательно |
| S01-AC-05 | PENDING | Cumulative contract check на final source candidate |
| S01-AC-06 | PENDING | Один независимый cumulative reviewer после source freeze; mandatory FAIL → STOP |
| S01-AC-07 | PASS по подготовке | README/Roadmap/AGENTS/TZ/developer guide приведены к состоянию S-G1 pending, GoDoc/examples |
| S01-AC-08 | PENDING | Финальный отчёт/commit/push/remote readback после gate/reviewer |

## Проверки и ограничения

Полная regression/race matrix здесь будет записана после фактического запуска.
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
зафиксированы в следующем отчёте/этом handoff. Source freeze/pre-review correction
containing SHA будет указан после commit; self-referential SHA не выдумывается.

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
```

Финальный reviewed candidate / reviewer evidence / remote final SHA будут добавлены
по факту. Следующий разрешённый шаг сейчас — только единый S-G1 текущего спринта.
