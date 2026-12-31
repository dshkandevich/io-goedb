# EDB-ARCH-REVIEW-001 — независимая ревизия архитектурной документации

Дата: 2026-12-31 (Europe/Moscow). Reviewed commit: **82cfafeda9d96cc8063744ee2d002e2a846a68b1**.

**Результат: REVIEW COMPLETE — документационная ревизия. Owner Acceptance: PENDING.**

## 1. Заключение и рекомендация Owner

Прочитаны целиком все 17 отслеживаемых документов baseline: 2 864 строки, включая Foundation Design v2.0, ADR-001–215, Roadmap v2.0, EDB-FDN-001 v2.9 и обязательное ТЗ ревизии. Пропущенных или нечитаемых документов нет. Это независимый статический анализ контрактов; реализация, runtime qualification и production readiness не проверялись и не объявляются PASS.

Выделены **3 замечания: BLOCKER 0, HIGH 0, MEDIUM 2, LOW 1, INFO 0**. Два MEDIUM — недостаточно явные границы проверки для будущих Migration/History API; это возможные сценарии ошибочной реализации, а не установленные дефекты существующего кода. LOW — оставшиеся устаревшие назначения scope и сводки в основном документе. Принятые ограничения не включены в эти числа.

**Реальные архитектурные FDN blockers по прочитанному baseline: не обнаружены. Рекомендация: READY FOR OWNER DECISION для EDB-FDN-001, только в существующем scope и с существующими 30 AC.** Наличие документационного отчёта не снимает launch hold. FDN не запускался; решение о снятии hold принимает Owner отдельно. Неустановленные pins, module path, application_id и отсутствие native второго target сейчас являются предусмотренными входными решениями/будущими проверками FDN, а не доказательствами невозможности FDN.

Рекомендуемые решения:

1. Перед CORE-007 уточнить привязку migration approval к StorageGenerationID (F-01), сохранив уже принятый отказ от stale plans.
2. Перед P1-007 явно запретить обычный History Restore между разными record incarnations (F-02) либо отдельно согласовать такую операцию; не добавлять её в P0.
3. Разрешить отдельно узкое исправление устаревших scope-ссылок и сводок (F-03), без изменения принятых архитектурных решений. В рамках этой ревизии исходные документы не исправлялись.
4. Решить, снимать ли hold для существующего FDN. Следующая возможная работа — только EDB-FDN-001 после решения Owner; ни Core, ни дополнительный PoC не предлагаются к автоматическому запуску.

## 2. Provenance, метод и полное покрытие

### Git и границы работы

| Проверка | Наблюдение |
| --- | --- |
| Workspace | `/add/global/projects/go-libs/go-ioedb` |
| Repository / origin | `dshkandevich/io-goedb`; `git@github.com:dshkandevich/io-goedb.git` для fetch/push |
| Ветка | `main` |
| Начальный локальный HEAD | `82cfafeda9d96cc8063744ee2d002e2a846a68b1` |
| Remote baseline | После `git fetch origin main` origin/main совпал с HEAD; отдельно `git ls-remote --heads origin refs/heads/main` вернул тот же SHA |
| Начальное дерево | `git status --short`: пустой вывод; unrelated изменений нет |
| Правила | Проверены AGENTS.md от `/` до рабочего каталога: отсутствуют; среди tracked files и внутри репозитория AGENTS.md нет. Действуют ТЗ ревизии и правила Roadmap, раздел Rules and dependency graph |
| Единственное разрешённое изменение | `docs/reports/EDB-ARCH-REVIEW-001.md` |
| Не выполнялось | Go/module edits, downloads зависимостей, PoC, Go tests/vet/race/fuzz, benchmarks, инфраструктура, release/tag, исправление ADR, запуск FDN/Core/P1 |

Инвентаризация: `git ls-files`, `git ls-tree -r --name-only HEAD`, `wc -l`. Полные тексты читались последовательными диапазонами; Foundation — строки 1–1789, включая исторические §§14/30, а не только §§32–41. Усечённые ответы дочитывались отдельными диапазонами. Статические подсчёты и проверка ссылок выполнялись короткими read-only Python-командами по Markdown; это не выполнение тестов проекта. Upstream repositories, внешние сервисы, linked product snapshots и сайты не проверялись: они не входят в tracked documentation inventory. Их упоминания рассматриваются как исторические утверждения baseline, не как подтверждённое текущее состояние внешних библиотек.

### Coverage inventory

Все диапазоны ниже прочитаны целиком на reviewed commit. SHA-256 — байты файла из чистого baseline, до добавления отчёта. Все tracked files baseline являются Markdown; отдельных архивов, Go-файлов, go.mod или иных tracked инструкций нет.

| Файл | Строки | ADR / назначение | Покрытие | SHA-256 |
| --- | ---: | --- | --- | --- |
| `README.md` | 1–47 | Статус, навигация, launch hold | FULL | `d5dfc5444ef5d9a2a8bffb6e92c103bfc90f687a235929dcd0d238b454119a1a` |
| `docs/ROADMAP.md` | 1–76 | Все FDN/Core/QA/release/P1/tooling stages | FULL | `21a1e6406719692323384bd8b6b975ad9ab3b7389e7fe46ec119ab015b77ad5e` |
| `docs/architecture/EDB-FOUNDATION-DESIGN.md` | 1–1789 | Все §§1–41; детальные ADR-001–139 и ссылки на последующие нормативные решения | FULL | `f82ed35c3a39e8edd73724caf17b77af1f27f3984a60deeeff71d9064d853394` |
| `docs/architecture/ADR-REGISTER.md` | 1–399 | Каждая строка ADR-001–215 и статусы | FULL | `1bd12ca420f506e9554cdc541d5e888da9543544337a1d30fad135ac2379d746` |
| `docs/architecture/ADR-140.md` | 1–40 | Выбор драйвера, supersession, старые AC | FULL | `d7eaa5a2be0fab08b2cbceb56b04deec5fdf3f2fb710ff5a86c1eecd2a9c1cda` |
| `docs/architecture/ADR-141-151.md` | 1–53 | Format/catalog/UUIDv7/ownership/lifecycle/CLI | FULL | `2b7cece09ed4fca09d62e339f311f36be50cbe93ce7cca4e8cc25c7c99dc0781` |
| `docs/architecture/ADR-152.md` | 1–15 | Description | FULL | `a3be91ef0907802c1a7bdc15053d20dff1a9b859fe31d32b0bc6b68f21ec0ada` |
| `docs/architecture/ADR-153-159.md` | 1–46 | Mutation pipeline | FULL | `9cebbc6ed2b83e81440d0772f5eb53c68652e4379f228a627637b9736012ca65` |
| `docs/architecture/ADR-160-168.md` | 1–44 | Manifest/bootstrap/provisioning | FULL | `8cde5b062ef6445e32205dae5e34dfd13a2785ef5a2e77b2189bd81b4a289921` |
| `docs/architecture/ADR-169-178.md` | 1–40 | Все codec contracts | FULL | `33f83c408464298125b181b174cc213da0e587cd1dd4c6019f6d800a6604e559` |
| `docs/architecture/ADR-179-188.md` | 1–39 | CRUD/CAS/no-op/GetMany/Batch/Tx/DX | FULL | `b6b92997846e6c49b072a4ed5a575048bc1f1e8d81065ba663c82315ba4f7aab` |
| `docs/architecture/ADR-189-198.md` | 1–39 | Constraints/references/verification | FULL | `c9e012bb440f5f07dac8ec0cdec166f265e4817b5ac9ad1fa0b5ffeec28ac4a2` |
| `docs/architecture/ADR-199-208.md` | 1–41 | History/Watch/observer/audit | FULL | `da64c21f4232c53456caed2c86ed1cec7a3b265a7b18e6db8022018ac60a96ce` |
| `docs/architecture/ADR-209-215.md` | 1–29 | BackupManager/CLI/profiles/testkit/compatibility | FULL | `b3841e9abf7f68acfa17db2e9c5cf95b6084cb98333c80098ba85c14ff436386` |
| `docs/architecture/BACKUP-API-DISCUSSION.md` | 1–38 | Историческая дискуссия и последующая граница | FULL | `67d120ca8925c7d79ff72142ac9a7f1338f8f70cca522137ee2843393657b47e` |
| `docs/tasks/EDB-FDN-001.md` | 1–87 | v2.9: scope, все 6 checkpoints и 30 AC | FULL | `72831dca126d803c8c607e92f04a30e26070ebb0b478321b5bb1dafd94f2ad9b` |
| `docs/tasks/EDB-ARCH-REVIEW-001.md` | 1–42 | Scope ревизии, G0–G3, AC-01–12 | FULL | `7e9d77f703d5023b2015c674c363acd80e78ec86826ab6c65305c96fbe08fdd8` |

Статически подтверждены 215 уникальных ADR-строк реестра, последовательность 001–215 без пропусков. ADR-011–215 — 205 accepted решений; начальные десять имеют исходные, неодинаковые статусы. Проверены 109 относительных Markdown link targets вне fenced code: отсутствующих файлов нет. Единственный локальный fragment в BACKUP-API-DISCUSSION соответствует заголовку §28 Foundation. Внешние URL и работоспособность внешнего hosting не проверены. Go generic-вызовы `](...)` внутри code fences не считаются Markdown links.

### Карта нормативности и supersession

| Источник | Действующая сила / предел |
| --- | --- |
| Foundation §§1–17 | Цели, исходные решения, illustrative layout/API и ранние сводки. Не все перечисления scope обновлены: F-03. SQL `id TEXT`, integer revision, string IDs в примерах не заменяют поздние UUIDv7/CAS contracts |
| Foundation §§18–29 | Детальные нормативные требования ADR-012–129, уточнённые поздними ADR. Предложения и явно отложенные физические детали не превращаются в выбранные defaults |
| Foundation §§14/30, ADR-130–139 | Исторические PoC/selection gates. ADR-140 отменяет comparative части, старые C0–C8, 20% materiality, alternate drivers. Некомпаративные correctness/durability/source provenance сохраняются в актуальных implementation/QA gates |
| ADR-140 / Foundation §32 | SQLite/ncruces выбран; selection не certification. EDB-POC-001–004 и GATE-001 cancelled, never started |
| ADR-141–178 / Foundation §§33–37 | Полные отдельные ADR прямо названы normative: format/UUIDv7, ownership, Description, executor, manifest, codecs. Поздние refinements заменяют конфликтующие ранние proposals |
| ADR-179–215 / Foundation §§38–41 | Поздние CRUD/no-op/constraints/History/tooling refinements. P1 acceptance не implementation authorization. §41/ADR-215 сохраняют review hold |
| ADR-REGISTER | Полный индекс/summary, не подмена деталей. Его общее указание на Foundation canonical source читается вместе с явными ссылками Foundation §§32–41 на полные normative ADR; произвольное разрешение реального конфликта не допускается |
| Roadmap v2.0 | Канонические stage IDs, ordering и gates; не самостоятельное разрешение запуска. FDN v2.9 задаёт конкретный текущий scope/30 AC |
| Backup discussion | Исторические вопросы сохранены. Pending architecture superseded ADR-209–211; optional manager post-P0, native backup P0 CORE-006 |
| ТЗ ревизии | Разрешает только этот отчёт и атомарную публикацию в main; accepted ADR не изменяются |

ADR-176 уже фиксирует UTC Unix microseconds для системных timestamps; рекомендованные milliseconds в ранних §§6/23 не являются равноправной новой альтернативой. ADR-180 уточняет более ранний открытый no-op вопрос в ADR-156. Сохранение старой формулировки само по себе не доказывает два одновременно действующих контракта.

## 3. Реестр замечаний

Все evidence ниже относятся строго к **reviewed commit `82cfafeda9d96cc8063744ee2d002e2a846a68b1`**. Severity показывает риск нерешённого вопроса на затронутом этапе, а не статус текущей реализации. BLOCKER означает невозможность указанного этапа без решения; отсутствие BLOCKER не означает разрешение запуска. MEDIUM GAP требует уточнения инварианта до соответствующей реализации. LOW означает устранимую документационную несогласованность при уже понятном приоритете источников.

| ID | Severity | Type | Evidence @ reviewed SHA | Конкретный сценарий и последствия | Минимальное предлагаемое исправление | Блокирует какой этап | Owner decision | Confidence |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| F-01 | MEDIUM | GAP | `docs/architecture/EDB-FOUNDATION-DESIGN.md` §26.2, L1343 (перечень binding migration plan); §26.3, L1347 (revalidation); §28.6 (restore сохраняет DatabaseID, меняет generation). Для сравнения: `docs/architecture/ADR-160-168.md` ADR-165, L20–21 прямо включает generation в provisioning plan. SHA: `82cfafeda9d96cc8063744ee2d002e2a846a68b1` | План разрушительной миграции одобрен для generation A. До Apply выполнен разрешённый restore в generation B с теми же DatabaseID и source structural fingerprints. Реализация, проверяющая только перечисленные bindings и текущую валидность данных, может принять старое approval. Новый exact-source backup позволит recovery, но не подтверждает согласие Owner на изменение другой ветви восстановленного состояния. Общая фраза «Any changed source ... invalidates prior approval» задаёт правильное намерение; явного обязательного generation binding в migration plan нет. Это пробел конкретизации проверки, не доказанное разрешение stale migration | В CORE-007 TZ явно включить StorageGenerationID в source identity/approval и проверять под exclusive admission перед backup/apply; смена generation требует нового plan/approval. Различить допустимый обычный data drift с повторным preflight и недопустимую смену restore branch. Не вводить full-data hash или новый stage | Не FDN. Закрыть уточнение перед CORE-007 acceptance и QA-002 migration/restore closure | Да: утвердить нормативное уточнение; исходные ADR сейчас не менять | MEDIUM: отсутствие явного поля подтверждено; опасная реализация условна, общий stale-source запрет уже есть |
| F-02 | MEDIUM | GAP | `docs/architecture/ADR-199-208.md` ADR-200 L8–9, ADR-201 L11–12, ADR-202 L14–15; Foundation §22.4 L929 допускает ABA-safe delete/recreate одного ID. SHA: `82cfafeda9d96cc8063744ee2d002e2a846a68b1` | Историческая версия принадлежит incarnation A записи R. R удалена, затем корректно создана incarnation B с тем же caller-supplied UUIDv7. У B есть действующий CAS; её schema/immutable/unique/TTL проверки проходят для старого обычного payload. ADR-202 требует existing record и CAS, но прямо не требует равенство incarnation исторического источника и текущей записи. Реализация, проверяющая только RecordID, может перенести данные удалённой сущности в новую и обойти границу «Recovery of deleted records deferred». ADR-201 уже требует record/incarnation для чтения; это снижает риск, но не фиксирует отдельный precondition операции Restore | В P1-007 TZ/уточнении ADR-202 требовать точное совпадение Database/Collection/Record/incarnation у source version и target в той же guarded Tx. Cross-incarnation restore явно unsupported; если нужен, отдельное решение и сценарий. Сохранить запрет автоматического deleted recovery, никаких P0 incarnation/history scaffolds | Только P1-007 History Restore; не FDN, не Core/P0 release | Да: принять запрет или отдельно определить разрешённую cross-incarnation операцию | MEDIUM: source/target проверка не перечислена явно; корректная реализация может уже вывести её из ADR-200/201 |
| F-03 | LOW | CONTRADICTION | `docs/architecture/EDB-FOUNDATION-DESIGN.md` §21.8 L835 и §22.7 L969 поручают thresholds/budgets FDN; §29.9 L1626 поручает FDN P0 adapter API/version matrix. Против: `docs/tasks/EDB-FDN-001.md` §§1–3, `docs/ROADMAP.md` CORE-003/008 и QA-003/004, `docs/architecture/ADR-209-215.md` ADR-213/215. Связанные stale summaries: Foundation §4 L89–93, §13 L269, §31 L1745–1747, §33 L1755. SHA: `82cfafeda9d96cc8063744ee2d002e2a846a68b1` | Исполнитель, следуя длинным accepted разделам буквально, добавляет в FDN performance budgets/полный adapter contract или относит P0 resource limits/Batch к P1. Сводки §13/31 всё ещё ссылаются на Roadmap v1.1/v1.6, FDN v2.5 и шесть P1 при текущих v2.0/v2.9/семи P1. Возникают scope creep и разные трактовки closure; содержательный действующий scope уже однозначно задан поздними ADR/Roadmap/FDN | Отдельным разрешённым docs-only изменением заменить устаревшие stage destinations на Core/QA и актуализировать текущие сводки; для исторических чисел добавить «на момент решения», не переписывать историю. Ничего не добавлять в 30 FDN AC. Не считать старые comparative требования §14/30 новыми дефектами | Технически FDN не блокирует: актуальное ТЗ явно уже ограничивает scope. Устранить перед использованием Foundation как единственного execution handoff; желательно до Core TZ | Отдельное разрешение на правку исходных документов; новое архитектурное решение для простой редакционной синхронизации не требуется | HIGH для расхождения текста; LOW severity из-за явного актуального приоритета |

Не заявлено ни одного доказанного corruption/security/concurrency runtime defect: такого evidence в документационном baseline нет. F-01/F-02 не обосновывают расширение FDN и не требуют отдельного PoC. Не обнаружено действующего противоречия, требующего вернуть comparative engine gate или поменять выбранный драйвер.

## 4. Риски, принятые ограничения и нерешённые решения

Таблица отделяет уже принятый компромисс от нового замечания. «Qualification pending» означает будущую обязательную проверку реализации, а не finding или PASS.

| Область / сценарий | Статус и существующая защита | Остаточный предел / следующий этап |
| --- | --- | --- |
| CAS/ABA, commit неизвестен, callback подавил mutation error | Принятые обязательные guards, non-reused token + restore generation, poison, single pinned Tx; no replay. Foundation §§22.2–22.5; ADR-154–158/180/186–187 | Формат токена и typed committed result ещё выбрать в CORE-001/002. Unknown commit требует app receipt/readback; универсальная durable dedup не обещана. Не finding |
| Writer admission, deadlock/reentry, Close с callback, игнорирующим context | Запрет nested/reentrant/parallel Tx; bounded admission, cooperative cancel, quarantine unsafe connection, ownership release после drain. §§22.1–22.6; ADR-148–150 | Нельзя принудительно остановить произвольный Go callback. Bounded timeout не равен завершению callback; Close timeout не освобождает lock, пока driver ещё активен. Проверить FDN lifecycle, затем CORE-002/003; не finding |
| Path aliases, stable lock и restore cutover при crash | ADR-147/148: private stable root, identity registry, flock вне заменяемых данных; ADR-114/CORE-006: durable phases и no live sidecar mixing | Cooperative single-owner, local qualified FS. Same-UID/root/hostile raw SQLite и копии на других hosts не защищены. Протокол journaled replacement внутри stable directory выбрать CORE-006; это явно отложенная деталь, не FDN missing feature |
| Durable Create и bootstrap; incomplete catalog / disk full | ADR-141/FDN-AC-06/26 запрещают overwrite/неполный Ready, AC-14 fail closed; WAL/FULL и private owned creation обязательны | Не смешивать атомарность catalog transaction и crash durability публикации каталога/пути. Конкретный безопасный порядок Create и cleanup следует описать при FDN G1; OS/power evidence — позднее CORE-003/QA-002/003. Нынешний smoke ничего об этом не доказывает; дополнительный FDN power test не требуется |
| TTL часы, snapshot, reuse, Consume | §§23.1–23.8: absolute expiry, trusted clock, current write guards, indexed bounded cleanup, strict fail-closed при uncertainty, rollback всего reuse | Нельзя доказать реальные часы после rollback DB+clock; validity на eligibility point не гарантирует validity после медленного fsync/внешнего эффекта. App rechecks/revocation. CORE-004 + QA, accepted limitation |
| Unique + expired rows + несколько conflicts | Native uniqueness окончательна; bounded same-Tx removal только точно expired conflicts, live conflict не удаляется; безопасный conflict fallback, §23.6/ADR-191 | До CORE-004 reuse нельзя обещать только из-за логической невидимости строки. Partial predicates не зависят от now(); null distinct/native policy — явно ограничено. Не дефект сознательно выбранного fallback |
| Типы, null/missing, precision, validators, query/index equivalence | §§19–21, ADR-169–178/189–192: строгий wire до потери presence/precision, capability matrix, один expression compiler, independent oracle | Wrapper/presence representation, canonical fingerprints, реальные limits и поддержанные sort/partial shapes выбрать CORE-001/002. Неподдержанные shapes reject, не silently scan/coerce. Отсутствие зафиксированных Go signatures сейчас не finding |
| WAL pressure, ENOSPC, долгий reader, memory | §24: page cache advisory; max_page_count только main DB, WAL target не hard cap, reserve/preflight не гарантируют свободное место, delete тоже может отказать | Один writer — известный scalability ceiling; long readers могут удерживать WAL. Нет SLA/RSS cap или гарантии cleanup на полном диске. CORE-003/QA-003 устанавливают измеримые профили; release claims по реальному storage. Не finding |
| Protected data/AAD, старые ключи, failed attempts и restore | §§27.3–27.6: encrypt before SQL, stable-ID AAD, no fallback, bounded key snapshots, independent usage policy вне откатываемого DB-state; retirement учитывает backups/expired rows | Resolver не квалифицированный KeyProvider. Конкретный production provider и учёт key use — обязательное решение CORE-005; без него protected operations fail closed. Rotation workflow только после CORE-006/007. No full-file secrecy/secure erase/anti-replay guarantee. Не новая нехватка P0 KMS |
| Backup trust, path/space, replay старого artifact, clone | §§28.2–28.7: complete snapshot, manifest из снимка, trusted expected hash/authenticity policy, secure staging/fsync/no-replace, full applicable checks, separate clone/reseal | Self-contained checksum не аутентифицирует источник. Restore generation не отменяет отозванные sessions и не fencing другого host. Caller reconciliation до Ready, external key accounting и off-host copies app-owned. CORE-006/QA-002; F-01 отдельно про старое migration approval |
| Migration old schema/codec, crash/unknown, backup dependency | §26: exclusive maintenance, verified exact-source backup, bounded atomic step + ledger, no mixed schema, source/target reconciliation | Размер, не вмещающийся в один qualified step, — отказ либо будущий P1-004, не скрытое chunking. Multi-step план не одна атомарная транзакция. P0 backup-before-migration ordering соблюдён. F-01 — единственный выделенный gap этой области |
| History retention, старый codec/key, TTL | ADR-199–204: независимые snapshots, protected excluded default, incomplete flag, Snapshot запрещён для TTL-enabled, hard limit может reject mutation, historical descriptors сохраняются | MetadataOnly/retention не secure erase и не tamper-proof archive; old backups retention не переписывает. Точные baseline/retention/migration policies в P1-007, без P0 work. F-02 — отдельный Restore precondition |
| Watch missed notification, overflow, unknown commit | §25/ADR-205–206: subscribe-before-read, dirty generation, sticky terminal resync вне queue, epoch reset, bounded capture | Eventual reconciliation, не durable CDC/outbox и не linearizable snapshot-stream barrier. Нет события в точный момент TTL expiry. Правильный accepted tradeoff; P1-003 отдельно от History |
| Observer/IOSignal и надёжный audit | ADR-207–208: best effort outside writer, panic/slow/drop contained, committed result не меняется; application same-DB outbox при reliable audit | Процесс может упасть после commit до handoff. OperationID — correlation, actor supplied/verified приложением. Не security audit authority, auth/rejected-attempt audit app-owned. CORE-001/002/008; не finding |
| IOFabric lifecycle/module graph | §§29.1–29.9: root только go-ioerrors из IOFabric, отдельные nested modules, one lifecycle owner, no auto init/network, adapters public API | MVS/transitive SDKs и реальные APIs старых snapshots требуют свежего подтверждения в CORE-008/QA-004/release; не доказаны текущим обзором. P0 adapters опциональны для consumer, обязательность их delivery не отменена |

### Решения Owner и момент закрытия

| Приоритет | Решение | Когда | Последствие отсутствия решения |
| --- | --- | --- | --- |
| Сейчас | Принять/отклонить отчёт; отдельно оставить или снять FDN hold | После этого отчёта | Никакие implementation stages не запускаются |
| До соответствующего TZ | F-01 generation-bound migration approval | CORE-007 | Уточнение остаётся открытым, нельзя заявить закрытый сценарий stale approval после restore |
| До optional feature | F-02 same-incarnation History Restore | P1-007 | Не выпускать неоднозначную Restore semantics; P0 не зависит |
| Документационная гигиена | F-03 узкое устранение stale scope/summaries | Отдельно до Core handoff; без новой стадии | Пользоваться совместно актуальными Roadmap/FDN и late ADR, не одиночной старой сводкой |
| По действующему плану | Canonical module path/pins/application_id; измеримые profiles, поддержанные OS/FS; qualified key-provider policy; API/support matrix | FDN G0/G1; CORE-003/005/007; QA-003/004 | Это уже предусмотренные решения, не добавленные замечания и не разрешение выбрать произвольные defaults |

## 5. ADR → Roadmap / AC traceability и scope

Полнота чтения ADR не означает наличие отдельного физического файла на каждый ID: 001–139 раскрыты в Foundation и реестре, 140–215 также в полных отдельных ADR. Все интервалы сопоставлены ниже; исходные статусы 001–010 сохранены.

| ADR | Нормативная область | Доставка и проверка |
| --- | --- | --- |
| 001–010 | Имя/engine history/границы продуктов | ADR-140 selection; FDN-AC-01–05/20; product adoption отдельно |
| 011–023 | Hybrid, hierarchy, envelope, catalog, CAS/TTL foundations | FDN минимальный engine; CORE-001/002/004; QA-001/002; UUIDv7 refinement 145 |
| 024–030 | Schema Builder, strict types/presence | CORE-001, evolution CORE-007, QA-001 |
| 031–039 | Native indexes/unique/partial, multikey/FTS separation | CORE-002; QA-001; P1-001 scalar multikey, FTS/advanced unnumbered research |
| 040–049 | Query oracle, visibility, bounded scan, cursor | CORE-002/004; QA-001/003; advanced query backlog |
| 050–059 | Tx/CAS/Batch/admission/outcome | FDN-AC-07–13 basic smoke only; CORE-002/003; QA-001/002 |
| 060–069 | Clock/expiry/reuse/cleanup/Consume | CORE-004 + QA-001/002/003; FDN TTL не реализует |
| 070–079 | WAL/FULL/cache/space/maintenance/RAM-only | FDN-AC-07/08 basic connection/lifecycle; CORE-003, QA-002/003; P1-002 RAM-only |
| 080–089 | Watch | P0 confirmed commit seam CORE-002, full Watch только P1-003 |
| 090–099 | Versions/explicit bounded migration/ledger | CORE-007 после native backup CORE-006; QA-001/002; P1-004 resumable |
| 100–109 | Security/protection/key provider/rotation | Filesystem subset FDN-AC-06/08/27; CORE-005; full rotation CORE-007 после 006; QA-002/004; P1-005 Blind Index и P1-006 Advanced Key Management независимы |
| 110–119 | Native Backup/Verify/Restore/Export/Import/Recovery | FDN-AC-15/16 snapshot smoke не writable activation; CORE-006; QA-002/003; incremental/PITR/salvage/live merge deferred |
| 120–129 | Root/adapter graphs, lifecycle, errors, resource guards | Root FDN-AC-03/08/20; CORE-008/QA-004; REL-001 root then adapters |
| 130–139 | Историческая qualification method | Comparative части отменены 140. Source/fix provenance FDN-AC-04/05, correctness Core/QA, native обоих targets QA-003; никаких старых PoC acceptance gates |
| 140 | Sole ncruces, focused retained foundation | FDN G0–G5, FDN-AC-01–24; selection отдельно от qualification |
| 141–151 | Format/UUIDv7/managed ownership/open modes/CLI | FDN-AC-06/08/25–29/30 и lifecycle seam. Полный catalog CORE-001/002/007, cutover CORE-006; CLI tooling после Core отдельно |
| 152 | Nonstructural Description | FDN-AC-26/30 только Database; CORE-001/002/006/007 остальные descriptors/artifacts |
| 153–159 | Shared executor, guards, outcomes, maintenance exceptions | FDN только internal transaction/admission seam; CORE-001/002 executor, 003–008 расширяют применимые инварианты |
| 160–168 | Manifest/desired vs actual/explicit Create/Open/Provision | CORE-001 bootstrap/binding, 002 indexes, 004/005 policies, 007 provision/diff, 008 composition. Не новый FDN manifest engine |
| 169–178 | Logical/wire/index codecs | FDN UUIDv7/system time; CORE-001/002 registry/operators, 005/008 SecretRef, 006/007 versioned artifacts/evolution. Network/decimal optional |
| 179–188 | Guarded CRUD/no-op/GetMany/Batch/GetOrCreate/typed Tx | CORE-001/002/004 P0; Patch/Singleton/KV/UpdateFunc unnumbered post-P0 DX |
| 189–198 | Constraints/defaults/validators/verification/references | CORE-001/002, Quick/Full 003/005/006; strong refs/RESTRICT/Where Used unnumbered post-P0; cascade/set-null later |
| 199–208 | Context/observer vs History/Watch vs audit | CORE-001/002/008 only P0 seams/telemetry; P1-003 Watch, P1-007 History independent; IOSignal mutation mapping later; durable audit app-owned |
| 209–215 | Manager/CLI/profiles/testkit/support policy/hold | Optional manager/CLI unnumbered post-P0; profiles CORE-003, testkit CORE/QA, compatibility CORE-007/QA-004; FDN hold пока Owner не решит |

### Подсчёт и dependency checks

- **14 P0-path items:** 1 FDN + CORE-001–008 (8) + QA-001–004 (4) + REL-001 (1). Review — preparatory docs task, не пятнадцатый implementation/qualification gate.
- **Семь numbered P1:** Multikey, RAM-only, Watch, Resumable Migration, Blind Index, Advanced Key Management, Revision History. P1 numbering не total ordering. DX/strong references/BackupManager/CLI и research не превращаются в дополнительные mandatory stages.
- **Шесть FDN checkpoints:** G0–G5 / C00–C05. **30 уникальных AC**, 01–30 без пропусков. Добавленные AC-25–30 интегрированы в исходные checkpoints; scope не расширять.
- FDN first target runtime — available native Linux; CGO-free cross-build/test-binary для amd64/arm64 обязателен. Отсутствие второго native target допускается только с честным NOT_RUN и обязательным QA-003 runtime обоих; cross-build не runtime PASS. Race conditional по toolchain, CGO только instrumentation, не production dependency.
- FDN backup сохраняет captured generation при snapshot inspection; это прямо не activation. Fresh generation — CORE-006, противоречия FDN-AC-16 с ADR-115 нет.
- Security CORE-005 стоит перед Backup CORE-006, Backup перед Migration CORE-007. Полный re-encryption workflow отнесён к 007; CORE-005 не должен требовать готовый Migration Manager для своего промежуточного closure. Циклической stage dependency в актуальном Roadmap не найдено.
- Core stages принимаются последовательно и не являются квалифицированным P0 release по отдельности. CORE-001 basic CRUD не означает разрешённый обход поздних CAS/constraints; публичная стабильность до release не обещана.
- QA-004 требует cumulative review/closure mandatory findings и support matrix; REL-001 отдельно разрешается Owner, публикует root до adapters, проверяет cold consumers/tags/provenance. Ни architecture acceptance, ни текущая ревизия не заменяют эти gates.

### Измеримость и границы AC

FDN AC заданы проверяемыми результатами: identities roundtrip, reject foreign/incomplete format, role connection settings, bounded concurrency/rollback, confirmed-commit crash marker, consistent snapshot, exact build/runtime evidence и чистая Git публикация. No fake PASS для unsupported modes, skipped second native target или race limitation. Проверка process crash в AC-13/28 не выдаётся за power-loss, а schema/crypto/TTL semantics не возлагаются на test-only SQL fixture AC-09.

Численные busy/connection/timeout/description limits ещё не зафиксированы. Это явно разрешённые implementation choices: FDN должен записать фактические выбранные значения и bounded evidence в своём отчёте. Их отсутствие до FDN не основание изобретать benchmark gate. Полные Core/QA TZ и подробные AC ещё не утверждены: здесь проверены их архитектурные обязанности и ordering, не будущие несуществующие acceptance документы. До их запуска должны появиться утверждённые measurable TZ, как уже требует Roadmap.

## 6. Упрощение и порядок дальнейших действий

Архитектура велика по числу контрактов, но наличие 215 ADR само по себе не доказывает overengineering. Реальные предохранители уже приняты: один драйвер/один writer per DB, один executor для ordinary mutations, bounded dedicated maintenance paths, native indexes/planner, programmatic manifest, immutable registry, root без обязательного runtime/SDK и отсутствие универсального middleware/plugin/ORM/outbox engine. Дублированные summaries создают maintenance cost — это F-03, а не основание пересоздавать архитектуру.

Минимальные рекомендации без новой работы в P0:

1. При последующей разрешённой синхронизации docs оставить stage routing в Roadmap и ссылки из Foundation, избегая копий номеров версий и P1 counts. Сохранить исторические решения с явной датированной областью действия.
2. Описать F-01 в существующем CORE-007 TZ и F-02 в существующем P1-007 TZ; не создавать отдельный stage/test/research project под каждый finding.
3. Сохранить отдельные logical manifest fingerprint и resolved identity/schema binding checks: они обслуживают разные задачи, их слияние может ошибочно сделать reusable manifest DB-specific. Description не включать в structural hash ради упрощения.
4. Сохранить нативный backup без BackupManager/CLI зависимостей. Не добавлять history queues/tables, refs machinery, specialized codec projections или speculative interfaces в FDN «на будущее».

Здесь не найдено обоснованного нового high-value mandatory P0 capability, без которого невозможно исполнить согласованный embedded scope. HA, remote backup orchestration, PITR, reliable audit, online migrations, whole-file crypto, graph traversal и arbitrary SQL сознательно вынесены за его пределы.

## 7. G0–G3, AC-01–12 и публикация

PASS в этой матрице означает выполнение **документационной проверки**, а не отсутствие findings и не прохождение тестов реализации. Для AC-12 завершённость Git части подтверждается фактическим readback в сопроводительном итоговом сообщении; внутри атомарно опубликованного файла нельзя честно записать собственный commit SHA и результат последующей сетевой операции заранее.

| Checkpoint / AC | Результат | Evidence / практический предел |
| --- | --- | --- |
| G0 / AC-01 | PASS | §2: identity/remote/main/clean baseline проверены; tracked inventory; запрещённые работы не запускались |
| G0 / AC-02 | PASS | §2: FULL для всех 17 файлов, Foundation 1–1789; все ADR-001–215, нет unreadable/missing content |
| G0 / AC-03 | PASS | §2 precedence map, §3 F-03, §5 scope/исторические различия; relative targets существуют, counts проверены |
| G1 / AC-04 | PASS | §§3–5: format/catalog/UUIDv7, lock/ownership/restore generation, lifecycle, manifest/schema/codecs/query, precision/null/unique/typed API; нет runtime claims |
| G1 / AC-05 | PASS | §4: common mutation/CAS/ABA/no-op/outcomes/Tx/admission/deadlock/cancel/resources/durability, TTL/reuse, constraints/batch/import и same-DB atomicity |
| G1 / AC-06 | PASS | §4: threat model/AAD/key lifecycle/use accounting/redaction; backup trust/path/space/cutover/migration; History/Watch/observer/audit, replay/clock/retention boundaries; F-01/F-02 |
| G1 / AC-07 | PASS | §§4–6: IOFabric/root/adapter graphs, standalone/one lifecycle owner, native backup vs manager/CLI, profiles/testkit/support/scalability, complexity assessment |
| G2 / AC-08 | PASS | §5: all ADR ranges routed; 14 P0, 7 P1, 6 FDN checkpoints/30 AC, no PoC/P1 creep, platform/race/cross-build/release gates; F-03 stale routing явно отделён |
| G2 / AC-09 | PASS | §3: каждый finding имеет scenario, stage, fix, owner/confidence; FDN blocker не подменён Core/P1 вопросом; отдельные stages не добавлены |
| G2 / AC-10 | PASS | §§1/4/6: accepted limitations отдельно, owner decisions/priorities; READY FOR OWNER DECISION только FDN, никакого self-authorization |
| G3 / AC-11 | PASS | §§2–5: полная coverage/risk/findings/traceability матрица с reviewed SHA и точным evidence; implementation qualification NOT RUN |
| G3 / AC-12 | PASS — self-review; Git readback в итоговой передаче | Один cumulative self-review отчёта против inventory/baseline, ограничения записаны. Публикация одного файла одним commit с последующим remote HEAD/blob readback — процедура и проверяемые условия ниже; точный результат записывается в итоговой передаче, без второго self-referential commit |

### Git publication contract и проверяемая идентичность

До commit повторно проверяется remote `refs/heads/main`: ожидается reviewed baseline `82cfafeda9d96cc8063744ee2d002e2a846a68b1`. Публикация разрешена только fast-forward, без force/amend/tag и без включения других файлов. Если remote изменился, baseline не подменяется: публикация требует reconciliation, результат не считается проверенным по старому SHA.

Единственный новый commit должен иметь parent = reviewed baseline и менять только этот отчёт. Собственный commit hash не встраивается в файл, поскольку hash зависит от его bytes. Его точные SHA, report blob ID/SHA-256 и результат remote readback предоставляются вместе с финальным ответом. Не нужны второй commit или изменение task status/README для записи уже совершённого push.

Воспроизводимые readback проверки после публикации (Git/static operations, не тесты проекта):

```sh
git -C /add/global/projects/go-libs/go-ioedb rev-parse HEAD
git -C /add/global/projects/go-libs/go-ioedb ls-remote --heads origin refs/heads/main
git -C /add/global/projects/go-libs/go-ioedb fetch origin main
git -C /add/global/projects/go-libs/go-ioedb rev-parse origin/main
git -C /add/global/projects/go-libs/go-ioedb rev-parse origin/main:docs/reports/EDB-ARCH-REVIEW-001.md
git -C /add/global/projects/go-libs/go-ioedb show origin/main:docs/reports/EDB-ARCH-REVIEW-001.md
git -C /add/global/projects/go-libs/go-ioedb diff --name-status 82cfafeda9d96cc8063744ee2d002e2a846a68b1 origin/main
git -C /add/global/projects/go-libs/go-ioedb status --short
```

Требуемый readback результат: remote HEAD = published local commit; remote report bytes = локальные утверждённые bytes; diff baseline→published содержит только добавление этого отчёта; worktree clean. Применённые проверочные команды и их фактические результаты сообщаются при передаче. До такого подтверждения Git publication не следует трактовать как PASS только из содержания данного файла.

### Ограничения ревизии и остановка

Один агент, один полный проход документации и один cumulative self-review отчёта; отдельных reviewer/fix/re-review циклов не было. Выводы ограничены указанным reviewed commit; внешние claims о driver fixes, версиях IOFabric или hardware не переаттестованы. Проверка ссылок статическая, внешние URL не проверены. Никаких утверждений о выполнении FDN/Core/QA/P1 или production safety нет. Возможные сценарии F-01/F-02 требуют решения контракта и будущей проверки на реализации; они не воспроизводились.

**REVIEW COMPLETE. Owner Acceptance PENDING. EDB-FDN-001 NOT STARTED; launch hold сохраняется до отдельного решения Owner. Следующие работы не запускать автоматически.**
