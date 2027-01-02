# EDB-SPRINT-001-R1 — Targeted Findings Closure

Дата: 2027-01-02. **IN PROGRESS — G0 PASS**. Owner Acceptance **PENDING**.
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
| R1-AC-03 | NOT_RUN | G1 |
| R1-AC-04 | NOT_RUN | G1 |
| R1-AC-05 | NOT_RUN | G1 |
| R1-AC-06 | NOT_RUN | G2 |
| R1-AC-07 | NOT_RUN | G2 |
| R1-AC-08 | NOT_RUN | G2 |
| R1-AC-09 | NOT_RUN | G3 |
| R1-AC-10 | NOT_RUN | G3 |
| R1-AC-11 | NOT_RUN | G3 |
| R1-AC-12 | NOT_RUN | G4 |
| R1-AC-13 | NOT_RUN | G4 |
| R1-AC-14 | NOT_RUN | G4 |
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
