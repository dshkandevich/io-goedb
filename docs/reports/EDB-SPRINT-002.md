# EDB-SPRINT-002 — Production Capabilities & Functional QA

2027-01-02. **TECHNICAL BLOCKED / STOP**. **Owner Acceptance: PENDING.**

Полный batch не завершён: CORE-005/006/007 имеют опубликованный step technical PASS; CORE-008 остановлен на обязательном G3 из-за **B-008-01 / HIGH / CONFIRMED**. G4, QA-001/002 и S-G1 не запускались. Это factual blocked handoff, не cumulative QA/reviewer PASS и не production/release qualification.

## Результат и границы

| Шаг | Checkpoints | Step AC PASS | Статус / полный отчёт |
| --- | --- | --- | --- |
| CORE-005 | G0–G4 PASS | 24/24 | [TECHNICAL PASS](EDB-CORE-005.md) |
| CORE-006 | G0–G5 PASS | 29/29 | [TECHNICAL PASS](EDB-CORE-006.md) |
| CORE-007 | G0–G5 PASS | 25/25 | [TECHNICAL PASS](EDB-CORE-007.md) |
| CORE-008 | G0–G2 PASS; G3 BLOCKED; G4 NOT_STARTED | 14/26 | [TECHNICAL BLOCKED](EDB-CORE-008.md) |
| QA-001 | G0–G4 NOT_RUN | 0/21 | [BLOCKED prerequisite / NOT_STARTED](EDB-QA-001.md) |
| QA-002 | G0–G4 NOT_RUN | 0/24 | [BLOCKED prerequisite / NOT_STARTED](EDB-QA-002.md) |

**92/149 step AC PASS; 57 non-PASS. 20/32 step checkpoints PASS, 1 BLOCKED, 11 NOT_STARTED.** S-G1 — 33-й checkpoint — NOT_HELD; восемь Sprint AC disposition ниже. 157 AC — не 157 отдельных запусков. Документационная публикация blocked handoff (S02-AC-08) отдельно от функционального PASS.

CORE005: opaque Protected[T], standard AES-256-GCM/random nonce, canonical identity/type/key AAD, explicit Seal/Reveal, leased injected key policy, independently durable reservation contract and fail-closed verification/refresh. CORE006: native immutable bundle/capture/trust/verify/copied rehearsal, new-generation fenced restore, stable-lock retained-evidence replacement/reconciliation, streamed logical redacted/recovery/clone transfer. CORE007: explicit diff/additive provision, generation-bound immutable migration plan/approval, exact-source backup, bounded atomic schema/index/catalog/ledger steps, re-encryption and retirement dependency facts. CORE008: separate optional modules and actual canonical SDK resolution, bounded health/runtime drain/restart-only reload, IOSignal observer dispatcher and typed ioconfig mapping. Resource/secrets modules are **scaffolds**, native developer testkit/full typed composition not delivered.

Нет смены accepted ADR, engine, root module path/dependency pins, implicit migration/restore/reset, upstream edits, tags/releases/production access, PoC/FDN rerun или P1. Owner future-planning commits сохранены и не дают launch authority. Старые FDN/Sprint01/R1 и CORE005–007 reports не переписаны.

## B-008-01 — единственный установленный открытый blocker

| Поле | Evidence / disposition |
| --- | --- |
| Severity / type / confidence | **HIGH / released upstream API integration incompatibility / CONFIRMED, high confidence** |
| Reviewed ioEDB source | G2 `7778f7eeba9dec81cb56bd6e9026b741723fb1bd`; retained diagnostic/stopped source **`8659bf15109e172a01297d322159f045211a0469`** |
| Exact upstream | `gitlab.p0w.ru/adm/go-libs/go-ioresource v0.1.0`, release `3de12c8833637eb48a7204855cc404e20f3690ee`, zip `h1:Vyr7dKvgIS+MTp2ev49pinWpC2RjfXQbZnsrPh0yFZg=` |
| Evidence | SDK `mutation.go:183–198` increments Generation and retains Status; `model.go:170–179` RestoreResource rejects present observedGeneration != current Generation; `status.go:54–56` same-value SetStatus no-op; `raw.go:368` raw decode uses RestoreResource. Repo `integration/resource/compatibility_test.go::TestReleasedStatusGenerationRoundtripBlocker`. |
| Required contract | Foundation §29.6 / ADR-120–129; CORE008 G3 AC-15/18/19: supported lossless rehydrate and preserve independently mutable parts/semantic no-op. |
| Scenario | Valid generation1 Resource → SetStatus observed1 → effective ReplaceDefinition Spec change → generation2 with unchanged present Status observed1 → exact public-getter snapshot RestoreResource rejected. Positive generation1 restore succeeds. Same-value SetStatus at ExpectedGeneration2 is no-op, still observed1. |
| Impact | Supported lossless Resource persistence cannot be completed; naive adapter could make its successfully updated record unreadable or corrupt status meaning to bypass restore. No Resource store was delivered/record committed, no actual user-data loss claimed. |
| Minimal correction | Separate upstream contract/change request + qualified published release with successful mutation/restore roundtrip regression. Determine coherent status semantics there; then exact Owner-approved pin/resume. Do not silently clear status/rewrite observedGeneration, use private-field reflection or fabricate history. |
| Affected stage | CORE008 G3; ordered G4/step exit, QA001/002 and S-G1 prerequisites. |
| Owner decision | **YES**: upstream contract/release coordination and exact pin/resumption scope. No automatic upstream edit or unapproved version change. |

Это не самостоятельная повторная архитектурная ревизия upstream и не решение, какую из upstream-семантик изменить. Сознательно принятые пределы угроз/arm64/historical formats не объявлены дефектами. Полное evidence/команды/повторы — [CORE008 G3](EDB-CORE-008.md).

Finding counts: **CRITICAL 0; HIGH 1; MEDIUM 0; LOW 0** (новые открытые findings этой execution-остановки; independent review не проводился). Реальный blocker один: B-008-01. Принятый FDN не переоткрыт; native arm64 NOT_RUN — известный будущий обязательный QA003, не причина текущей остановки.

## Checkpoints — все 33 disposition

| Шаг / checkpoint | Результат | Published commit / reason |
| --- | --- | --- |
| CORE-005 / G0 | PASS | `e4b394534254555b12ea4c2f1dd53de11fe7fdd9` |
| CORE-005 / G1 | PASS | `cb73ae516a2141e13b46683da83a63107e1906fe` |
| CORE-005 / G2 | PASS | `d2854282bb1df1158739c6e8bbf5b0b39b227566` |
| CORE-005 / G3 | PASS | `27af2dc828b3236bddc72163cb51f6519a8c1c2c` |
| CORE-005 / G4 | PASS | `87a9cb725392809c3ba551405b6cc2d066f1cd30` |
| CORE-006 / G0 | PASS | `d5d848b2d8fe457dabe6a5434b0d595a0167660a` |
| CORE-006 / G1 | PASS | `1cf18fb5604095cdc750eb10db178d399662fae1` |
| CORE-006 / G2 | PASS | `8488e8d4482e07d47d51e7a6acefa1913bf585ce` |
| CORE-006 / G3 | PASS | `b1cc7a3b00b0a33e8815f92b1f9bda183ff2a282` |
| CORE-006 / G4 | PASS | `734dfef2b691729e5e0790f15a27cd159b76cf24` |
| CORE-006 / G5 | PASS | `3a7802628b54ec79a5114d68b3659c46db328775` |
| CORE-007 / G0 | PASS | `8ad71cef349f800ede46330d220b18930eacee4b` |
| CORE-007 / G1 | PASS | `47baf27c3289309a976a92643ea288aee9df55f4` |
| CORE-007 / G2 | PASS | `3c7c783417c94613ccc09c8080bcb6834d111a2c` |
| CORE-007 / G3 | PASS | `6f63ff9466bf6a903d8d8465b627be60c42c5f31` |
| CORE-007 / G4 | PASS | `9bf74fdc88d3125053bb7577d862e9803d40d250` |
| CORE-007 / G5 | PASS | `4c0ca6fdc0a72bb926f2f0701517b05664af48ba` |
| CORE-008 / G0 | PASS | `291571656dcc652f9cce8a02ef17a221c13efda1` |
| CORE-008 / G1 | PASS | `d7f1ae96e1797d9a9869dfde489177ec10d14bd2` |
| CORE-008 / G2 | PASS | `7778f7eeba9dec81cb56bd6e9026b741723fb1bd` |
| CORE-008 / G3 | BLOCKED (diagnostic reproduced) | `8659bf15109e172a01297d322159f045211a0469` |
| CORE-008 / G4 | NOT_STARTED / BLOCKED | B-008-01 / ordered prerequisite unmet |
| QA-001 / G0 | NOT_STARTED / BLOCKED | B-008-01 / ordered prerequisite unmet |
| QA-001 / G1 | NOT_STARTED / BLOCKED | B-008-01 / ordered prerequisite unmet |
| QA-001 / G2 | NOT_STARTED / BLOCKED | B-008-01 / ordered prerequisite unmet |
| QA-001 / G3 | NOT_STARTED / BLOCKED | B-008-01 / ordered prerequisite unmet |
| QA-001 / G4 | NOT_STARTED / BLOCKED | B-008-01 / ordered prerequisite unmet |
| QA-002 / G0 | NOT_STARTED / BLOCKED | B-008-01 / ordered prerequisite unmet |
| QA-002 / G1 | NOT_STARTED / BLOCKED | B-008-01 / ordered prerequisite unmet |
| QA-002 / G2 | NOT_STARTED / BLOCKED | B-008-01 / ordered prerequisite unmet |
| QA-002 / G3 | NOT_STARTED / BLOCKED | B-008-01 / ordered prerequisite unmet |
| QA-002 / G4 | NOT_STARTED / BLOCKED | B-008-01 / ordered prerequisite unmet |
| Sprint02 / S-G1 | NOT_HELD / BLOCKED | QA001/002 not passed; reviewer NOT_RUN |

## Все 149 step AC — сводная уникальная матрица

PASS здесь означает scoped step evidence из соответствующего отчёта, **не повторную квалификацию всей текущей cumulative source**. Статус не переносится автоматически в неисполненные QA. На каждый AC команда/actual result/limitation находятся в полном шаговом отчёте; CORE008 final matrix supersedes его промежуточные записи.

| Unique AC | Disposition | Evidence |
| --- | --- | --- |
| C005-AC-01 | PASS | [EDB-CORE-005](EDB-CORE-005.md) |
| C005-AC-02 | PASS | [EDB-CORE-005](EDB-CORE-005.md) |
| C005-AC-03 | PASS | [EDB-CORE-005](EDB-CORE-005.md) |
| C005-AC-04 | PASS | [EDB-CORE-005](EDB-CORE-005.md) |
| C005-AC-05 | PASS | [EDB-CORE-005](EDB-CORE-005.md) |
| C005-AC-06 | PASS | [EDB-CORE-005](EDB-CORE-005.md) |
| C005-AC-07 | PASS | [EDB-CORE-005](EDB-CORE-005.md) |
| C005-AC-08 | PASS | [EDB-CORE-005](EDB-CORE-005.md) |
| C005-AC-09 | PASS | [EDB-CORE-005](EDB-CORE-005.md) |
| C005-AC-10 | PASS | [EDB-CORE-005](EDB-CORE-005.md) |
| C005-AC-11 | PASS | [EDB-CORE-005](EDB-CORE-005.md) |
| C005-AC-12 | PASS | [EDB-CORE-005](EDB-CORE-005.md) |
| C005-AC-13 | PASS | [EDB-CORE-005](EDB-CORE-005.md) |
| C005-AC-14 | PASS | [EDB-CORE-005](EDB-CORE-005.md) |
| C005-AC-15 | PASS | [EDB-CORE-005](EDB-CORE-005.md) |
| C005-AC-16 | PASS | [EDB-CORE-005](EDB-CORE-005.md) |
| C005-AC-17 | PASS | [EDB-CORE-005](EDB-CORE-005.md) |
| C005-AC-18 | PASS | [EDB-CORE-005](EDB-CORE-005.md) |
| C005-AC-19 | PASS | [EDB-CORE-005](EDB-CORE-005.md) |
| C005-AC-20 | PASS | [EDB-CORE-005](EDB-CORE-005.md) |
| C005-AC-21 | PASS | [EDB-CORE-005](EDB-CORE-005.md) |
| C005-AC-22 | PASS | [EDB-CORE-005](EDB-CORE-005.md) |
| C005-AC-23 | PASS | [EDB-CORE-005](EDB-CORE-005.md) |
| C005-AC-24 | PASS | [EDB-CORE-005](EDB-CORE-005.md) |
| C006-AC-01 | PASS | [EDB-CORE-006](EDB-CORE-006.md) |
| C006-AC-02 | PASS | [EDB-CORE-006](EDB-CORE-006.md) |
| C006-AC-03 | PASS | [EDB-CORE-006](EDB-CORE-006.md) |
| C006-AC-04 | PASS | [EDB-CORE-006](EDB-CORE-006.md) |
| C006-AC-05 | PASS | [EDB-CORE-006](EDB-CORE-006.md) |
| C006-AC-06 | PASS | [EDB-CORE-006](EDB-CORE-006.md) |
| C006-AC-07 | PASS | [EDB-CORE-006](EDB-CORE-006.md) |
| C006-AC-08 | PASS | [EDB-CORE-006](EDB-CORE-006.md) |
| C006-AC-09 | PASS | [EDB-CORE-006](EDB-CORE-006.md) |
| C006-AC-10 | PASS | [EDB-CORE-006](EDB-CORE-006.md) |
| C006-AC-11 | PASS | [EDB-CORE-006](EDB-CORE-006.md) |
| C006-AC-12 | PASS | [EDB-CORE-006](EDB-CORE-006.md) |
| C006-AC-13 | PASS | [EDB-CORE-006](EDB-CORE-006.md) |
| C006-AC-14 | PASS | [EDB-CORE-006](EDB-CORE-006.md) |
| C006-AC-15 | PASS | [EDB-CORE-006](EDB-CORE-006.md) |
| C006-AC-16 | PASS | [EDB-CORE-006](EDB-CORE-006.md) |
| C006-AC-17 | PASS | [EDB-CORE-006](EDB-CORE-006.md) |
| C006-AC-18 | PASS | [EDB-CORE-006](EDB-CORE-006.md) |
| C006-AC-19 | PASS | [EDB-CORE-006](EDB-CORE-006.md) |
| C006-AC-20 | PASS | [EDB-CORE-006](EDB-CORE-006.md) |
| C006-AC-21 | PASS | [EDB-CORE-006](EDB-CORE-006.md) |
| C006-AC-22 | PASS | [EDB-CORE-006](EDB-CORE-006.md) |
| C006-AC-23 | PASS | [EDB-CORE-006](EDB-CORE-006.md) |
| C006-AC-24 | PASS | [EDB-CORE-006](EDB-CORE-006.md) |
| C006-AC-25 | PASS | [EDB-CORE-006](EDB-CORE-006.md) |
| C006-AC-26 | PASS | [EDB-CORE-006](EDB-CORE-006.md) |
| C006-AC-27 | PASS | [EDB-CORE-006](EDB-CORE-006.md) |
| C006-AC-28 | PASS | [EDB-CORE-006](EDB-CORE-006.md) |
| C006-AC-29 | PASS | [EDB-CORE-006](EDB-CORE-006.md) |
| C007-AC-01 | PASS | [EDB-CORE-007](EDB-CORE-007.md) |
| C007-AC-02 | PASS | [EDB-CORE-007](EDB-CORE-007.md) |
| C007-AC-03 | PASS | [EDB-CORE-007](EDB-CORE-007.md) |
| C007-AC-04 | PASS | [EDB-CORE-007](EDB-CORE-007.md) |
| C007-AC-05 | PASS | [EDB-CORE-007](EDB-CORE-007.md) |
| C007-AC-06 | PASS | [EDB-CORE-007](EDB-CORE-007.md) |
| C007-AC-07 | PASS | [EDB-CORE-007](EDB-CORE-007.md) |
| C007-AC-08 | PASS | [EDB-CORE-007](EDB-CORE-007.md) |
| C007-AC-09 | PASS | [EDB-CORE-007](EDB-CORE-007.md) |
| C007-AC-10 | PASS | [EDB-CORE-007](EDB-CORE-007.md) |
| C007-AC-11 | PASS | [EDB-CORE-007](EDB-CORE-007.md) |
| C007-AC-12 | PASS | [EDB-CORE-007](EDB-CORE-007.md) |
| C007-AC-13 | PASS | [EDB-CORE-007](EDB-CORE-007.md) |
| C007-AC-14 | PASS | [EDB-CORE-007](EDB-CORE-007.md) |
| C007-AC-15 | PASS | [EDB-CORE-007](EDB-CORE-007.md) |
| C007-AC-16 | PASS | [EDB-CORE-007](EDB-CORE-007.md) |
| C007-AC-17 | PASS | [EDB-CORE-007](EDB-CORE-007.md) |
| C007-AC-18 | PASS | [EDB-CORE-007](EDB-CORE-007.md) |
| C007-AC-19 | PASS | [EDB-CORE-007](EDB-CORE-007.md) |
| C007-AC-20 | PASS | [EDB-CORE-007](EDB-CORE-007.md) |
| C007-AC-21 | PASS | [EDB-CORE-007](EDB-CORE-007.md) |
| C007-AC-22 | PASS | [EDB-CORE-007](EDB-CORE-007.md) |
| C007-AC-23 | PASS | [EDB-CORE-007](EDB-CORE-007.md) |
| C007-AC-24 | PASS | [EDB-CORE-007](EDB-CORE-007.md) |
| C007-AC-25 | PASS | [EDB-CORE-007](EDB-CORE-007.md) |
| C008-AC-01 | PASS | [EDB-CORE-008](EDB-CORE-008.md) |
| C008-AC-02 | PASS | [EDB-CORE-008](EDB-CORE-008.md) |
| C008-AC-03 | PASS | [EDB-CORE-008](EDB-CORE-008.md) |
| C008-AC-04 | PASS | [EDB-CORE-008](EDB-CORE-008.md) |
| C008-AC-05 | PASS | [EDB-CORE-008](EDB-CORE-008.md) |
| C008-AC-06 | PASS | [EDB-CORE-008](EDB-CORE-008.md) |
| C008-AC-07 | PASS | [EDB-CORE-008](EDB-CORE-008.md) |
| C008-AC-08 | PASS | [EDB-CORE-008](EDB-CORE-008.md) |
| C008-AC-09 | PASS | [EDB-CORE-008](EDB-CORE-008.md) |
| C008-AC-10 | PASS | [EDB-CORE-008](EDB-CORE-008.md) |
| C008-AC-11 | PASS | [EDB-CORE-008](EDB-CORE-008.md) |
| C008-AC-12 | PASS | [EDB-CORE-008](EDB-CORE-008.md) |
| C008-AC-13 | PASS | [EDB-CORE-008](EDB-CORE-008.md) |
| C008-AC-14 | PASS | [EDB-CORE-008](EDB-CORE-008.md) |
| C008-AC-15 | BLOCKED — B-008-01 | [EDB-CORE-008](EDB-CORE-008.md) |
| C008-AC-16 | NOT_RUN — blocked prerequisite | [EDB-CORE-008](EDB-CORE-008.md) |
| C008-AC-17 | NOT_RUN — blocked prerequisite | [EDB-CORE-008](EDB-CORE-008.md) |
| C008-AC-18 | BLOCKED — B-008-01 | [EDB-CORE-008](EDB-CORE-008.md) |
| C008-AC-19 | BLOCKED — B-008-01 | [EDB-CORE-008](EDB-CORE-008.md) |
| C008-AC-20 | NOT_RUN — blocked prerequisite | [EDB-CORE-008](EDB-CORE-008.md) |
| C008-AC-21 | NOT_RUN — blocked prerequisite | [EDB-CORE-008](EDB-CORE-008.md) |
| C008-AC-22 | NOT_RUN — blocked prerequisite | [EDB-CORE-008](EDB-CORE-008.md) |
| C008-AC-23 | NOT_RUN — blocked prerequisite | [EDB-CORE-008](EDB-CORE-008.md) |
| C008-AC-24 | PARTIAL / NOT_PASS | [EDB-CORE-008](EDB-CORE-008.md) |
| C008-AC-25 | PARTIAL / NOT_PASS | [EDB-CORE-008](EDB-CORE-008.md) |
| C008-AC-26 | BLOCKED — B-008-01 | [EDB-CORE-008](EDB-CORE-008.md) |
| Q001-AC-01 | NOT_RUN — blocked prerequisite | [EDB-QA-001](EDB-QA-001.md) |
| Q001-AC-02 | NOT_RUN — blocked prerequisite | [EDB-QA-001](EDB-QA-001.md) |
| Q001-AC-03 | NOT_RUN — blocked prerequisite | [EDB-QA-001](EDB-QA-001.md) |
| Q001-AC-04 | NOT_RUN — blocked prerequisite | [EDB-QA-001](EDB-QA-001.md) |
| Q001-AC-05 | NOT_RUN — blocked prerequisite | [EDB-QA-001](EDB-QA-001.md) |
| Q001-AC-06 | NOT_RUN — blocked prerequisite | [EDB-QA-001](EDB-QA-001.md) |
| Q001-AC-07 | NOT_RUN — blocked prerequisite | [EDB-QA-001](EDB-QA-001.md) |
| Q001-AC-08 | NOT_RUN — blocked prerequisite | [EDB-QA-001](EDB-QA-001.md) |
| Q001-AC-09 | NOT_RUN — blocked prerequisite | [EDB-QA-001](EDB-QA-001.md) |
| Q001-AC-10 | NOT_RUN — blocked prerequisite | [EDB-QA-001](EDB-QA-001.md) |
| Q001-AC-11 | NOT_RUN — blocked prerequisite | [EDB-QA-001](EDB-QA-001.md) |
| Q001-AC-12 | NOT_RUN — blocked prerequisite | [EDB-QA-001](EDB-QA-001.md) |
| Q001-AC-13 | NOT_RUN — blocked prerequisite | [EDB-QA-001](EDB-QA-001.md) |
| Q001-AC-14 | NOT_RUN — blocked prerequisite | [EDB-QA-001](EDB-QA-001.md) |
| Q001-AC-15 | NOT_RUN — blocked prerequisite | [EDB-QA-001](EDB-QA-001.md) |
| Q001-AC-16 | NOT_RUN — blocked prerequisite | [EDB-QA-001](EDB-QA-001.md) |
| Q001-AC-17 | NOT_RUN — blocked prerequisite | [EDB-QA-001](EDB-QA-001.md) |
| Q001-AC-18 | NOT_RUN — blocked prerequisite | [EDB-QA-001](EDB-QA-001.md) |
| Q001-AC-19 | NOT_RUN — blocked prerequisite | [EDB-QA-001](EDB-QA-001.md) |
| Q001-AC-20 | NOT_RUN — blocked prerequisite | [EDB-QA-001](EDB-QA-001.md) |
| Q001-AC-21 | NOT_RUN — blocked prerequisite | [EDB-QA-001](EDB-QA-001.md) |
| Q002-AC-01 | NOT_RUN — blocked prerequisite | [EDB-QA-002](EDB-QA-002.md) |
| Q002-AC-02 | NOT_RUN — blocked prerequisite | [EDB-QA-002](EDB-QA-002.md) |
| Q002-AC-03 | NOT_RUN — blocked prerequisite | [EDB-QA-002](EDB-QA-002.md) |
| Q002-AC-04 | NOT_RUN — blocked prerequisite | [EDB-QA-002](EDB-QA-002.md) |
| Q002-AC-05 | NOT_RUN — blocked prerequisite | [EDB-QA-002](EDB-QA-002.md) |
| Q002-AC-06 | NOT_RUN — blocked prerequisite | [EDB-QA-002](EDB-QA-002.md) |
| Q002-AC-07 | NOT_RUN — blocked prerequisite | [EDB-QA-002](EDB-QA-002.md) |
| Q002-AC-08 | NOT_RUN — blocked prerequisite | [EDB-QA-002](EDB-QA-002.md) |
| Q002-AC-09 | NOT_RUN — blocked prerequisite | [EDB-QA-002](EDB-QA-002.md) |
| Q002-AC-10 | NOT_RUN — blocked prerequisite | [EDB-QA-002](EDB-QA-002.md) |
| Q002-AC-11 | NOT_RUN — blocked prerequisite | [EDB-QA-002](EDB-QA-002.md) |
| Q002-AC-12 | NOT_RUN — blocked prerequisite | [EDB-QA-002](EDB-QA-002.md) |
| Q002-AC-13 | NOT_RUN — blocked prerequisite | [EDB-QA-002](EDB-QA-002.md) |
| Q002-AC-14 | NOT_RUN — blocked prerequisite | [EDB-QA-002](EDB-QA-002.md) |
| Q002-AC-15 | NOT_RUN — blocked prerequisite | [EDB-QA-002](EDB-QA-002.md) |
| Q002-AC-16 | NOT_RUN — blocked prerequisite | [EDB-QA-002](EDB-QA-002.md) |
| Q002-AC-17 | NOT_RUN — blocked prerequisite | [EDB-QA-002](EDB-QA-002.md) |
| Q002-AC-18 | NOT_RUN — blocked prerequisite | [EDB-QA-002](EDB-QA-002.md) |
| Q002-AC-19 | NOT_RUN — blocked prerequisite | [EDB-QA-002](EDB-QA-002.md) |
| Q002-AC-20 | NOT_RUN — blocked prerequisite | [EDB-QA-002](EDB-QA-002.md) |
| Q002-AC-21 | NOT_RUN — blocked prerequisite | [EDB-QA-002](EDB-QA-002.md) |
| Q002-AC-22 | NOT_RUN — blocked prerequisite | [EDB-QA-002](EDB-QA-002.md) |
| Q002-AC-23 | NOT_RUN — blocked prerequisite | [EDB-QA-002](EDB-QA-002.md) |
| Q002-AC-24 | NOT_RUN — blocked prerequisite | [EDB-QA-002](EDB-QA-002.md) |

## S-G1 — все восемь Sprint AC

S-G1 не проводился: запускать reviewer до QA002 PASS означало бы нарушить установленную последовательность. Ни один scoped compile/targeted race не выдан за cumulative QA.

| AC | Disposition | Evidence |
| --- | --- | --- |
| S02-AC-01 | BLOCKED | Шесть factual reports опубликованы, но не все 149 step AC/32 checkpoints PASS: 92 step PASS, B-008-01. |
| S02-AC-02 | NOT_RUN / BLOCKED | QA001 не запущен; full root+nested normal/race/vet/mod/cross matrix отсутствует. |
| S02-AC-03 | NOT_RUN / BLOCKED | QA002 не запущен; новый child-crash/fault/security matrix отсутствует. |
| S02-AC-04 | PARTIAL / NOT_PASS | Scoped boundaries/test evidence CORE005–008; full cumulative invariant check/reviewer не выполнены. Root pins/ADR unchanged Git check. |
| S02-AC-05 | PARTIAL / NOT_PASS | Five independent module graphs and combined MVS compile есть; Resource/secrets/testkit/полная typed composition не завершены. |
| S02-AC-06 | NOT_RUN / BLOCKED | Single final independent cumulative reviewer NOT_RUN; prerequisites unmet, verdict/required reviewer SHA **NONE**. Не заменён per-step reviewer. |
| S02-AC-07 | PARTIAL / NOT_PASS | Фактические docs/examples/statuses синхронизированы; весь обещанный functionality/doc coverage пока отсутствует. |
| S02-AC-08 | PASS — blocked handoff publication only | This report + six step reports, source chain, limitations/Owner PENDING/STOP; docs-only nonforce main commit/push/readback recorded in final Git handoff. Это не S-G1 technical PASS. |

Итого: 1/8 governance AC PASS, 7 non-PASS; объединённый disposition 93/157 PASS **включая только публикацию blocked handoff**, 64 non-PASS. Функциональные/шаговые PASS — 92/149. S-G1 и Sprint02 **не PASS**.

## Команды и применимость evidence

CORE005–007 reports содержат полные actual targeted test/race/build commands, exit/results/failed attempts и исправления; их scoped evidence сохранено. Root actual native diagnostics ранее в CORE006/007: SQLite **3.55.0**, source `2026-12-07 14:18:39 c63252be05c68d554991a6c822b67595ea358916c16f2c27d1c611000e56a985`. Это не новый full QA run. Toolchain **go1.27.5**, module Go1.26, GOWORK=off; native Linux amd64. CGO0 production/focused builds, CGO1 только race instrumentation.

CORE008 actual focused evidence:

- Canonical `go mod download -json` exact releases/root pseudo-version; own-module tidy + `go test ./... -run TestModuleBoundary -count=1 -timeout=45s` все пять PASS (0.002s each); root CGO0 `go build ./...` PASS. Это module compile, не функциональность scaffolds.
- External combined consumer `go mod tidy`, CGO0 `go build ./...`, `go list -m all` PASS; actual MVS IOSignal v0.2.9 поверх runtime dependency v0.1.0, IOErrors v0.1.1, x/sys v0.51.0. Temporary adapter replacements только вне repo; root реально downloaded source candidate, не фиктивный tag/release consumer.
- health `go test ./... -run TestReadiness -count=1 -timeout=20s` PASS 0.007s; runtime `-run 'TestLifecycle|TestStartup'` PASS 0.008s, same CGO1 race PASS1.048s. Deadline/retained owner tested on native DB. Первый флаг `-timeout20s` был отвергнут до тестов; corrected commands проходят, не скрыто.
- runtime `-run TestConfigSnapshot` PASS0.002s; telemetry `-run 'TestBounded|TestNative|TestDisabled'` PASS0.007s, same CGO1 race PASS1.035s. Slow/error/panic/overflow preserves confirmed native write. SDK runtime caller-owned, fixed attrs only.
- resource `go test ./... -run TestReleasedStatusGenerationRoundtripBlocker -v -count=1 -timeout=20s` PASS0.002s; same `-count=5` PASS0.002s. **PASS diagnostic = подтверждение blocker**, не AC-15 PASS. Synthetic pure SDK API sequence; нет production data, upstream writes или нового engine PoC.

Final docs closure: Git diff/whitespace/link/matrix/changed-file scope/readback checks; Go tests не повторяются на docs-only commit. **Full cumulative normal/race/vet/modverify/cross-build/test binary matrix QA001 NOT_RUN; QA002 SIGKILL/fault campaign NOT_RUN; independent cumulative reviewer NOT_RUN.** Earlier CORE captured/injected faults or accepted FDN crash smoke не выданы за QA002/physical power qualification.

CORE007 G2 обнаружил и исправил фактическую CORE006 completeness ошибку: selected ciphertext logical export больше не объявляет whole-DB RecoveryComplete; explicit omissions и rejection partial same-identity recovery сохранены permanent tests. Это закрытая correction, не новый открытый blocker и не переписывание CORE006 historical PASS. См. CORE007 report; финальная cumulative QA этого исправления ещё не выполнена.

## Совместимость, риски и deferred gates

Root remains `github.com/dshkandevich/io-goedb`; one engine ncruces v0.39.1, WASM v6.9.35500, julianday v1.0.0, IOErrors v0.1.1, x/sys v0.51.0. Root go.mod/go.sum byte-identical to authorization commit. Exact optional canonical versions/release commits/checksums/MIT/toolchain and root source resolution — [compatibility matrix](../development/integrations.md). Runtime transitive optional SDKs остаются в optional graph, не mandatory root.

Actual root source download for adapters: `v0.0.0-20270102154227-4c0ca6fdc0a7` / `4c0ca6fdc0a72bb926f2f0701517b05664af48ba`, not v0.1.0. Root publication precedes adapter release; cold release consumers QA004/REL001 pending. Five nested modules with no permanent replace/go.work, global init, servers or auto-registration. Canonical published IOSignal snapshot used; unrelated upstream checkout WIP preserved untouched.

Known accepted limits: trusted/cooperating local app/owner and external immutable key/usage authority; no same-UID/root, RAM or full-DB antirollback protection; memory clearing best effort; application owns off-host key/backup copies, auth/reconciliation and other-writer exclusion. Pure migration callbacks are trusted/bounded, metadata fingerprint does not prove arbitrary Go implementation identity. Historical experimental formats1–3 have no qualified migration path. Local truthful-sync FS assumption, no physical power/RPO/RTO guarantee. No external service/KMS or new production provider certification. Exporter noncooperation can retain one bounded dispatcher, never hold DB writer; Close bounds waiter and may discard best-effort samples.

Mandatory future QA003 native amd64/arm64 + footprint/target FS/resource checks; native arm64 NOT_RUN here does not waive it. QA004 security/compatibility/license/SBOM/cold release and REL001 exact separate owner release approval pending. No benchmarks/VM/infrastructure/power tests/tags were run. Full P0/production readiness is **not established**.

## Git provenance

Repository `dshkandevich/io-goedb`, owner cwd `/add/global/projects/go-libs/go-ioedb`, branch main, origin `git@github.com:dshkandevich/io-goedb.git`. Start `702ef692c919faf66d229fa0f237040a906997c2`, clean pre-sync FF → launch `1c5d6e4a37fb2d200ad584c29e23b3214a3871dd`. Accepted Sprint01 source `80030c14d135359d5eac0d339f6ab3e445acf563`. Scoped completed own commits nonforce pushed/read back; two nonoverlapping Owner docs-only moves inspected and FF-preserved: Sprint03 `5e55e4cb03262501025cd23007bb5098c02c11d5`, future Sprint04–07 `914d2136675c35075f0aa6bd0b8a0e3c89b14861`. They authorize planning only.

| Boundary | Exact SHA |
| --- | --- |
| CORE005 published step source/exit | `87a9cb725392809c3ba551405b6cc2d066f1cd30` |
| CORE006 source | `3a7802628b54ec79a5114d68b3659c46db328775` |
| CORE006 docs closure/readback | `ecf5149728179d88ff71f89bc3677506db997ded` |
| CORE007 source | `4c0ca6fdc0a72bb926f2f0701517b05664af48ba` |
| CORE007 docs closure/readback | `b538460c15b05a9af728cf0614671588679eb9cc` |
| CORE008 G0 | `291571656dcc652f9cce8a02ef17a221c13efda1` |
| CORE008 G1 | `d7f1ae96e1797d9a9869dfde489177ec10d14bd2` |
| CORE008 G2 | `7778f7eeba9dec81cb56bd6e9026b741723fb1bd` |
| CORE008 G3 exact stopped source/diagnostic | `8659bf15109e172a01297d322159f045211a0469` |
| QA001/002 verified candidate | **NONE / NOT_RUN** |
| Independent reviewer candidate/verdict | **NONE / NOT_RUN — unmet prerequisites** |
| Final governance closure | Docs-only child of stopped source; exact SHA is Git commit containing this report, confirmed after push/readback in final handoff. No circular self-SHA fabricated. |

Full checkpoint SHA matrix above, immutable reports preserve actual chronology. Final commit scope only documentation/statuses/reports; source unchanged from stopped candidate. Final remote proof: nonforce push → fetch → local HEAD=origin/main=live ls-remote; published bytes read back for every changed path, clean worktree. Containing commit cannot be embedded into its own bytes; obtain `git log -1 --format=%H -- docs/reports/EDB-SPRINT-002.md` or final handoff. No force/stash/reset/foreign WIP changes, tags or release publication.

## Решение для Owner и STOP

1. Принять к сведению BLOCKED disposition и B-008-01; согласовать отдельный upstream contract/change request и qualified release с regression для указанного status/generation roundtrip.
2. После upstream решения отдельно утвердить exact SDK pin и разрешить resume CORE008 G3, не расширяя P0/не ослабляя lossless AC. Сначала закончить G3/G4 и step exit, затем QA001 → QA002 → один S-G1 cumulative reviewer.
3. До этого не запускать автоматический corrective stage или зависимые gates. Owner Acceptance **PENDING**. **SPRINT-003 / QA-003 NOT_STARTED / NOT_AUTHORIZED. Releases/tags/P1 STOP.**
