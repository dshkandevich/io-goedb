# go-ioedb — Foundation Design & Architecture Decisions

**Экосистема:** DVUE / IOFabric\
**Документ:** EDB-FOUNDATION-DESIGN\
**Версия:** 2.1\
**Дата:** 2026-12-31\
**Статус:** DEVELOPMENT AUTHORIZED — SQLite/ncruces selected, EDB-FDN-001 implementation NOT STARTED / review OWNER ACCEPTED, launch hold released. No separate PoC.\
**Репозиторий:** [dshkandevich/io-goedb](https://github.com/dshkandevich/io-goedb)\
**Назначение:** актуальная архитектурная база для обсуждения. Имя библиотеки — go-ioedb; имя Go-пакета предварительно ioedb; module path не утверждён. Документ v2.1 актуализирует v2.0 по ADR-216–217, сохраняет ADR-140–215 и синхронизирует F-03.

> Главная договорённость владельца: SQLite + `github.com/ncruces/go-sqlite3` — единственный выбранный движок/драйвер по [ADR-140](ADR-140.md). Сравнительный PoC отменён. [ADR-141–151](ADR-141-151.md) утверждают format/catalog, строго UUIDv7, managed directory, exclusive owner и границы ioedb-cli. Реализация EDB-FDN-001 разрешена; техническая квалификация впереди. Исторические сравнительные требования §14/30 не исполняются.

## 1. Зачем создаём go-ioedb

DVUE развивает линейку Go-продуктов: ioKeryx (корпоративный маршрутизатор и Edge), ioKeryxOS, ioKleis (IdP, SSO и администрирование LDAP), ioCorax (webmail), ioSynodos (коммуникации), ioThesa (реестр артефактов) и другие приложения. У них повторяются задачи управления объектами, персистентным состоянием, временными данными, конфигурацией, ревизиями и локальными индексами.

Цель — переиспользуемая embedded-библиотека прикладного хранения, обеспечивающая согласованный API, транзакции, типизированные коллекции, TTL и интеграцию с `go-ioresource`. СУБД должна запускаться внутри Go-процесса и не требовать отдельного сервера, контейнера, сетевого протокола или внешнего оркестратора.

Основной принцип: использовать зрелый готовый движок для низкоуровневой дисковой надёжности и сосредоточить собственный код на контрактах IOFabric. Не разрабатывать собственную СУБД, WAL, B-Tree или Pager без доказанной необходимости.

## 2. Согласованные решения и границы

| ID      | Решение                                                                                                 | Статус                       |
| ------- | ------------------------------------------------------------------------------------------------------- | ---------------------------- |
| ADR-001 | Название `go-ioedb`, самостоятельная библиотека IOFabric                                              | Согласовано владельцем       |
| ADR-002 | SQLite как основной кандидат embedded-движка                                                            | Согласовано владельцем       |
| ADR-003 | `modernc.org/sqlite` как основной кандидат Go-драйвера без CGO                                          | Согласовано владельцем       |
| ADR-004 | Полное In-Memory хранение не является обязательным                                                      | Согласованное направление    |
| ADR-005 | `ncruces/go-sqlite3` — альтернативный драйвер для сравнения                                             | Предложено                   |
| ADR-006 | bbolt — лёгкая контрольная реализация, go-memdb — опциональный RAM-инструмент                           | Предложено                   |
| ADR-007 | Any Store v2 — наблюдение/эксперимент, без доверия критичным данным до квалификации                     | Предложено по итогам анализа |
| ADR-008 | Один основной production provider после Foundation Gate, без обязательной поддержки нескольких движков  | Предложено                   |
| ADR-009 | `go-ioresource` остаётся независимой моделью, интеграция через опциональный адаптер                     | Согласованное направление    |
| ADR-010 | Существующие архитектуры ioKeryx, ioSynodos, ioCorax и иных продуктов не пересматриваются автоматически | Ограничение scope            |
| ADR-011 | Hybrid Document Model: JSON payload, метаданные в SQL-колонках, отдельная физическая таблица на коллекцию, нативные индексы SQLite, транзакции между коллекциями одной базы, без собственного ORM и движка | ACCEPTED (владелец) |

Начальные ADR-001–010 сохранены с исходными статусами; ADR-140 окончательно выбирает SQLite/ncruces и заменяет сравнительный PoC. ADR-011 hybrid layout остаётся нормативным. Версия драйвера, конкретные API и численные бюджеты уточняются в реализации/QA.

## 3. Почему SQLite, а не собственный RAM + Disk Engine

### 3.1 Рассмотренная эволюция

1. `BuntDB` — RAM, native TTL, индексы и AOF; функционально близко. При просмотре исходников были обнаружены игнорирование ошибки `file.Sync()` в `Always` и отсутствие явной границы транзакции в AOF. Риск частичного восстановления многоключевой записи при обрыве журнала требует воспроизведения на зафиксированной версии. Не принимаем заявленный ACID без проверки этих сценариев.
2. `go-memdb` — отличный RAM-движок, MVCC, typed Go objects, watches, составные индексы, `Txn.Snapshot()`, `TrackChanges()`/`Changes()`. Нет durability и native TTL. Форк для этих функций не обязателен: публичного API достаточно для прототипа.
3. `go-memdb + Disk Snapshots` — собственная атомарная замена файлов, поколение, контрольная сумма, `fsync` файла и директории, обработка неопределённого результата, защита от устаревшего Flush. Простая модель для редко изменяемой небольшой конфигурации, но полное сохранение увеличивает дисковую нагрузку.
4. `go-memdb + bbolt` — RAM-индексы и объектная модель плюс инкрементальная транзакционная персистентность. Требует координатора: disk commit до RAM publish, обработка падения между двумя Commit, Dirty Set, запрет устаревшего Flush, восстановление индексов, контроль памяти. Сложность оправдана только при доказанном выигрыше.
5. `BadgerDB` — зрелый KV с native TTL и транзакциями; отдельный RAM-only режим без дисковой персистентности; вторичные прикладные индексы собственные. LSM, compaction и память требуют квалификации для малых Edge.
6. `NutsDB`, `CloverDB`, `BoltHold`, `BadgerHold`, `Pebble` и другие — изучены как альтернативы; не входят в действующий roadmap. Обёртки с отдельными индексами требуют проверки атомарности и TTL.
7. `SQLite + ncruces` — готовые транзакции, индексы, запросы, WAL, backup API, переносимый формат. Нет автоматического TTL, но его реализация на индексированном `expires_at` гораздо проще разработки собственного дискового движка.

### 3.2 Сравнение

| Свойство                     | SQLite                           | go-memdb + snapshots       | go-memdb + bbolt             | BadgerDB                    | Any Store v2                 |
| ---------------------------- | -------------------------------- | -------------------------- | ---------------------------- | --------------------------- | ---------------------------- |
| Без сервера и CGO            | Да через ncruces                 | Да                         | Да                           | Да                          | Да (заявлено)                |
| Дисковая транзакционность    | Готовая                          | Собственный протокол       | bbolt + координатор          | Готовая                     | Собственный движок Any Store |
| Полнотекстовый/JSON поиск    | SQLite JSON, FTS5 проверить      | Доп. индекс                | Доп. индекс                  | Доп. индекс                 | Заявлен                      |
| Вторичные/составные индексы  | Готовые                          | memdb                      | memdb                        | Собственные                 | Готовые                      |
| TTL                          | Прикладной                       | Прикладной                 | Прикладной                   | Native                      | Не выявлен в документации    |
| RAM-only                     | Отдельный экземпляр              | Да                         | Volatile                     | Отдельный режим             | Заявлен                      |
| Сложность реализации Storage | Низкая–средняя                   | Средняя                    | Высокая                      | Средняя                     | Низкая–средняя               |
| Главный риск                 | Драйвер, WAL/настройки, нагрузка | Собственный crash recovery | Согласованность двух движков | Ресурсы, прикладные индексы | Молодой дисковый движок      |

Для SQLite читающие транзакции могут выполняться одновременно с писателем в WAL-режиме; писатель один. Размер RAM и скорость в наших окружениях пока не измерены. SQLite сохраняет страницы, а WAL нуждается в checkpoint; это не гарантия минимального write amplification при любой нагрузке.

### 3.3 Почему Any Store v2 пока эксперимент

Any Store v2 функционально очень интересен: документная модель, compound/unique/multikey индексы, Mongo-like query, поиск, backup, шифрование. Однако v2 использует собственный B-Tree/Pager/WAL с собственным форматом, а не оригинальный SQLite engine. В ноябре–декабре 2026 наблюдались изменения формата и исправления ошибок транзакций, целостности и совместимости. Особенно важны [PR #335](https://github.com/anyproto/any-store/pull/335) (частичный commit после двойного сбоя write/rollback) и [PR #338](https://github.com/anyproto/any-store/pull/338) (проверки B-Tree и повреждённых страниц), принятые 30 декабря. Это свидетельства конкретных исправленных сценариев, а не доказательство неизбежной потери данных в любой эксплуатации. Репозиторий активен; сроки будущей поддержки и независимая квалификация не установлены.

Вывод: не хотим принимать на себя сопровождение альтернативного низкоуровневого дискового движка. Оставляем Any Store для изучения, не ставим на критический путь v0.1.

## 4. Требования к go-ioedb

### P0 — контракт первой квалифицированной версии

- Embedded, Go, Linux amd64/arm64, сборка `CGO_ENABLED=0` и один поставляемый бинарник приложения.
- Локальное постоянное хранилище, ACID, атомарные многоколлекционные изменения в одном экземпляре Store.
- Typed CRUD, `Database / Namespace / Collection / Record`, безопасная регистрация схемы и индексов.
- Уникальные, вторичные и составные индексы; поиск по зарегистрированным индексам и ограниченные выборки.
- Конкурентное чтение, управляемое ожидание writer, отмена через context, понятные ошибки; atomic Batch, bounded query/pagination в CORE-002.
- P0 resource limits, maintenance/checkpoint, diagnostics/optional telemetry, codec/schema evolution and representative qualification per relevant Core/QA (not FDN full qualification).
- Optimistic concurrency / CAS (expected revision), отсутствие потерянных обновлений.
- TTL, абсолютный `ExpiresAt`, исключение истёкших записей из чтения и транзакционная физическая очистка.
- Определённые гарантии durable commit; явное поведение при I/O, ENOSPC и неопределённом исходе.
- Backup/Restore, независимый логический экспорт/импорт, определение повреждения, запрет молчаливого reset.
- Версионирование формата и схем, проверяемые миграции.
- Интеграционный адаптер go-ioresource, health/errors/lifecycle contracts; не привязывать generic storage к доменной модели.
- Защищённые секреты для интеграции с ioKleis, проверки файловых прав, исключение plaintext из логов и экспорта.

### P1 — после базовой квалификации

- Watch / ChangeSet / notifications (локальная сигнализация, без обещания надёжной доставки).
- Расширенные query operators, additional bulk/DX convenience (beyond P0 atomic Batch), multikey and optional tooling only by accepted scope/use case.
- Revision History and other independent P1 features per current Roadmap; full P0 resource limits, maintenance, bounded query and telemetry are not deferred to P1.
- Опциональный RAM-only Store и воспроизводимые кэши; deferred writes только при наличии use case и чёткой семантике.
- CLI диагностики, экспорта и восстановления. FTS5 — опциональная возможность после проверки драйвера, не блокирует v0.1.

### Вне scope v0.1

Репликация/кластер/HA, распределённые транзакции, собственный SQL/NoSQL parser или ORM общего назначения, собственные WAL/B-Tree/Pager, сетевой DB server, автоматическое failover между провайдерами, замена PostgreSQL/Central DB в действующих продуктах, файловое хранилище артефактов/почтовых вложений, полноценный аудит.

## 5. Архитектура и зоны ответственности

```text
                  DVUE applications
                         |
              +----------+----------+
              |                     |
        Typed Collections     Resource Adapter
              |                 go-ioresource
              +----------+----------+
                         |
               go-ioedb contracts
   namespace / CRUD / Tx / CAS / TTL / watch / backup
                         |
            SQLite provider (internal)
                 ncruces/go-sqlite3
                         |
              store.db (+ WAL / SHM)
```

- SQLite — единственный authoritative источник постоянных данных. SQLite и OS управляют page cache; нет обязательной копии всех записей в Go heap.
- Application — доменная логика, RBAC, reconciliation, применение конфигурации, политика TTL, аудит и пользовательские сценарии.
- Store — транзакционная целостность, регистрация и соблюдение схем, логические метаданные, TTL, ревизии хранения, переносимость и диагностика.
- Provider — выполнение SQL и lifecycle соединений, параметры SQLite, backup, контроль PostgreSQL-подобного SQL наружу не экспортируем.
- Volatile cache — отдельный опциональный механизм, восстанавливаем из authoritative данных. Не используем двойную запись на критическом пути. Не обещаем общей атомарности через два экземпляра Store или RAM-cache.

Предлагаемый layout (уточняется в Foundation):

```text
go-ioedb/
  store.go
  collection.go
  transaction.go
  options.go
  errors.go
  internal/sqlite/
  internal/ttl/
  internal/codec/
  internal/migration/
  resource/         # опциональный адаптер, возможно отдельный Go module
  backup/
  observability/
  examples/
  benchmarks/
  tests/conformance/
  tests/crash/
  docs/architecture/
  docs/contracts/
  docs/adr/
  docs/poc/
  docs/roadmap/
```

Не раскрывать `*sql.DB` или `*sql.Tx` в стабильном прикладном API, чтобы все операции проходили единый контракт. Не создавать общий абстрактный SQL DSL ради гипотетического нового провайдера; минимальный внутренний interface определяется по реальному поведению v0.1.

## 6. Модель коллекций, документный формат и индексы

Концептуально объект содержит stable ID, namespace, collection, storage revision, created/updated timestamp, optional expires_at и типизированный payload. Рассматриваем JSON (UTF-8) как переносимый формат, BLOB/другие codecs — при доказанной необходимости. Схемы регистрируются при открытии; произвольные SQL identifiers/expressions от пользователя запрещены, значения параметризуются. `namespace` — логическое разделение, само по себе не является security boundary/RBAC.

Иллюстрация минимальной схемы выбранного per-collection layout (не утверждённая миграция). Namespace и логическое имя коллекции находятся в каталоге, не дублируются в каждой строке:

```sql
CREATE TABLE c_example (
    id TEXT NOT NULL,
    revision INTEGER NOT NULL CHECK (revision > 0),
    created_at INTEGER NOT NULL,
    updated_at INTEGER NOT NULL,
    expires_at INTEGER,
    payload TEXT NOT NULL CHECK (json_valid(payload)),
    PRIMARY KEY (id)
) STRICT;
CREATE INDEX c_example_expiry ON c_example (expires_at)
    WHERE expires_at IS NOT NULL;
CREATE INDEX c_example_email ON c_example (
    json_extract(payload, '$.email')
);
```

Единицы timestamp и правила UTC фиксируем отдельно (например, Unix milliseconds). JSON expressions требуют согласованности типов и collation. Для уникальных email и иных индексов нужна явная нормализация и политика истечения записей; cleanup внутри транзакции либо документированный конфликт до удаления, но не динамический индекс на текущем времени. Выбран отдельный физический SQL-table на каждую коллекцию (ADR-011). Сравнение с общей records table остаётся baseline для квалификации производительности, DDL и миграций. Пример revision INTEGER не фиксирует публичный CAS-токен; требуется защита от ABA после удаления и повторного создания ID. Для resource payload используем утверждённый codec моделей ioresource, без дублирования её canonical hashing и версионирования.

## 7. Предварительный Go API

Примеры концептуальны, не являются обещанием финальных имён и сигнатур. Go не позволяет объявлять собственные type parameters у методов обычного типа, поэтому регистрация через generic top-level function.

```go
store, err := ioedb.Open(ctx, ioedb.Options{
    Path: "/var/lib/myapp/store.db",
})
if err != nil { /* handle */ }
defer store.Close()

users, err := ioedb.NewCollection[User](store, ioedb.CollectionOptions{
    Namespace: "identity",
    Name: "users",
    SchemaVersion: 1,
})
if err != nil { /* handle */ }

err = users.Put(ctx, user)
record, err := users.Get(ctx, user.ID)
err = users.CompareAndSwap(ctx, user.ID, record.Revision, newUser)
err = users.Delete(ctx, user.ID)
```

Нужны явные Insert/Update/Upsert, List/Query, Batch и transactional access. Все write-операции в одном Store поддерживают общий Tx и проверяют CAS в этой же транзакции. Не допускаются вложенные произвольные транзакции с отдельным соединением внутри callback. Валидация и подготовка могут происходить заранее, commit guards проверяются внутри Tx. Ошибки callback приводят к rollback. Закрытие Tx и ошибки Commit обрабатываются явно, без слепого retry при неопределённом результате. Идемпотентность и внешние побочные эффекты остаются ответственностью вызывающего приложения.

## 8. Персистентность и SQLite operational contract

Предварительный baseline производственной квалификации — WAL, `synchronous=FULL` для постоянных критичных данных, `foreign_keys=ON` там, где используются FK, проверяемые `busy_timeout`, page cache, pool sizes и checkpoint policy. Параметры, имеющие connection scope, применяются ко всем соединениям. Не полагаться на случайно установленный PRAGMA в одном соединении пула. Проверять активные параметры при startup, pin выбранные версии SQLite/ncruces и Go зависимостей. WAL предполагает локальную файловую систему с корректными locks/fsync; не использовать сетевой FS без отдельной квалификации.

Семантика трех ранее обсуждённых режимов пересмотрена для одного дискового движка:

| Режим               | Семантика                                                                          | Первая версия                    |
| ------------------- | ---------------------------------------------------------------------------------- | -------------------------------- |
| Critical/Persistent | Успех после durable commit в заданной конфигурации                                 | P0                               |
| Volatile            | Потеря данных при перезапуске допустима; отдельно от authoritative DB              | Опционально                      |
| Deferred Persistent | Буфер/батч с явно ограниченной потерей, отдельные подтверждения accepted и durable | Отложить до измерений и use case |

Не переключать `synchronous` на лету ради отдельных коллекций; не выдавать асинхронно принятые изменения за сохранённые. При необходимости батчить несколько операций одной durable transaction. Нельзя обещать одинаковую crash-атомарность между SQLite на диске и независимым RAM-only Store. `Flush()` в будущих deferred API означает согласованный flush, а SQLite checkpoint не является заменой durable commit.

При `SQLITE_BUSY` — ограниченная стратегия ожидания с context. При `SQLITE_FULL`, `SQLITE_IOERR`, corruption и неопределённом Commit — структурированная ошибка, health state, запрет опасных новых мутаций до reconciliation при необходимости. При отсутствии файла открытие существующего Store не должно незаметно создать пустую базу; различить Create и OpenExisting. Нельзя автоматически откатываться на старую копию, если это возвращает отозванные ключи/права или теряет подтверждённую конфигурацию.

## 9. TTL, ревизии и события

TTL используется как политика записи в коллекции, а не как гарантия выполнения бизнес-действия по таймеру. Хранить абсолютный `ExpiresAt` в UTC, проверять на GET/LIST/QUERY независимо от фоновой очистки. Время истечения не обновляется при чтении, если отдельно не включён sliding TTL. Удалять пакетами, с recheck условия истечения в write transaction; продление и истечение не должны удалять обновлённую запись. Учитывать смену wall clock/NTP после reboot, определить security-sensitive политику fail-closed. Истёкшие записи могут оставаться физически до GC; запросы не должны их возвращать. Восстановление не оживляет истёкшие данные. Для временных firewall-прав и других ресурсов с внешним эффектом удаление записи не означает снятие правила: владелец обеспечивает reconciliation, даже после рестарта.

Storage revision служит CAS и отделяется от resource revision и schema version. Monotonic generation Store при необходимости служит для диагностики и согласованных экспортов, но не должна заменять revision отдельного ресурса.

Watch — уведомление перечитать актуальное состояние после завершения сделки. Защитить от медленных потребителей, не исполнять callback под writer lock, определить порядок и отмену при Close. Watch не является durable queue/audit и может объединять события. Если бизнес-требованию нужен reliable delivery, приложение создаёт transactional outbox отдельно либо использует иной утверждённый компонент; не обещаем exactly-once.

## 10. Интеграция IOFabric

| Библиотека       | Точка интеграции                                                                          | Ограничение                                                                      |
| ---------------- | ----------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------- |
| go-ioresource    | Resource Adapter, descriptor, immutable values, guards, canonical hash, Resource Event V1 | Не добавлять persistence внутрь ioresource; не дублировать ревизии домена        |
| go-ioerrors      | Маппинг ошибок драйвера, retryability, conflict, unavailable, corruption                  | Сохранить исходную cause и не логировать секреты                                 |
| go-iohealth      | Health/readiness, ошибки хранения, TTL/maintenance, backup status                         | Состояние health не заменяет проверку integrity                                  |
| go-ioruntime     | Start/Stop, graceful Close, TTL worker, контекст                                          | Не навязывать полноценный runtime generic store                                  |
| go-ioconfig      | Совместимые опции, валидация конфигурации DB                                              | Никакой обязательной YAML-конфигурации                                           |
| go-iosignal      | Traces / metrics / structured logs (не delivery или Watch)                                 | Не использовать как durable outbox; телеметрия не является журналом транзакций  |
| go-iosecrets     | Явное разрешение ссылок на ключевой материал, опциональный resolver adapter (ADR-104)      | AEAD, key policy/rotation не предоставляются resolver v0.1.0; см. §27 и §29      |
| go-iologs (план) | Не требуется для интеграции; structured logs уже входят в IOSignal                         | Аудит — отдельная продуктовая ответственность; отсутствие plaintext              |

Предварительная карта; утверждённые dependency tiers и verified release contracts — §29 (ACCEPTED). В generic package зависимости должны быть минимальными. Resource Adapter должен recheck commit guard внутри транзакции и публиковать события после Commit; не изменяет внешние системные ресурсы сам.

## 11. Безопасность, резервные копии и переносимость

- SQLite стандартной сборки не обеспечивает шифрование всего файла. Для ioKleis обязательное шифрование MFA seeds, private signing keys и иных секретов до передачи в DB; AEAD через собственный узкий криптографический контракт на стандартной криптографии Go и внедряемый KeyProvider (опциональный адаптер go-iosecrets как resolver, см. ADR-103–104), версия ключа и уникальные nonce, associated data привязать к идентификатору/типу секретного поля. Не индексировать plaintext секреты и не дублировать их в незашифрованные колонки.
- Access/refresh token storage — предпочтительно hashes/digests, где подходит; одноразовое потребление и ротация транзакционные. Политику сессий, replay и revocation определяет ioKleis. Возврат старых credential/sessions из backup не должен автоматически активировать их.
- Права файлов/каталогов, WAL/SHM/temp/backup; защита ключей отдельно; не обещать физическое стирание старых данных с SSD/WAL. Логи и диагностика не выводят secret payload.
- Online Backup API или другой документированный согласованный механизм SQLite; не копировать один активный `.db` без WAL. Проверенные backup-файлы, generation, timestamp, checksum, schema version и manifest; проверка целостности и тестовое восстановление. Restore в новый временный путь, проверка, затем контролируемая замена при остановленном владельце и отсутствии старых handle. Никакого blind fallback.
- Логический export/import — версия формата, идентичность namespace/collection/ID, revision/expiry/codec, manifest, checksum, ограничения размеров и валидация. Секреты исключены либо экспортируются в отдельно согласованном защищённом формате. Тест переносимости между версиями/архитектурами, идентичность объектов и индексов после импорта.
- Миграция выполняется эксклюзивно и с предварительным backup, контроль совместимости, отказ при неизвестной схеме; backward compatibility или explicit downgrade protocol. Служебная DB schema version отдельно от schema version ресурса.

## 12. Применимость по продуктам

| Продукт             | Потенциальные сценарии                                                                                            | Что не меняем сейчас                                                                                             |
| ------------------- | ----------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------- |
| ioKleis             | OIDC clients, keys, MFA/passkeys, refresh tokens, временные права, persistent sessions по политике                | OpenLDAP остаётся источником пользователей/групп, OIDC `zitadel/oidc/v3` — кандидат; интеграцию IdP не запускаем |
| ioKeryx / ioKeryxOS | Edge configuration, inventory, локальные ресурсы, DHCP leases, LKG/recovery markers (при соответствии контрактам) | Действующий iokeryx-store, утверждённые snapshot contracts и roadmap без изменений; Central DB отдельно          |
| ioCorax             | Локальные настройки, метаданные и временные состояния                                                             | Не заменяем текущую почтовую архитектуру, upstream и индексаторы                                                 |
| ioSynodos           | Go Core metadata, локальные настройки и краткоживущие записи                                                      | Matrix/Synapse/LiveKit/PostgreSQL не пересматриваем                                                              |
| ioThesa             | Локальные metadata и upload state при необходимости                                                               | Не хранить большие артефакты в DB автоматически                                                                  |

Для ioKleis 100–500 пользователей — исходный масштаб, не предел библиотеки. Цель \~30–50 МБ RAM относится ко всему сервису, не к одной DB; подтверждается отдельным интеграционным измерением. Кэш LDAP graph, OTP challenges, rate limiters и временные структуры могут быть in-memory; конкретная политика должна учитывать brute force после reboot и отзыв доступа. Для ioKeryxOS тестируем eMMC/Flash-профили и startup/recovery, но внедрение — отдельный архитектурный gate.

## 13. Roadmap — от Foundation до v0.1.0

Канонический план: [ROADMAP.md](../ROADMAP.md). P0: EDB-FDN-001 → CORE-001..008 → QA-001..004 → REL-001. EDB-POC-001..004 и EDB-GATE-001 отменены до старта по ADR-140. FDN authorized / NOT STARTED, все последующие стадии требуют отдельного разрешения. CORE-005 Security, CORE-006 native Backup/Restore/Export/Recovery, CORE-007 Migrations, CORE-008 Integration; отдельные P1 по текущему Roadmap. No production readiness from selection alone.

## 14. Общий тестовый контракт PoC (historical)

> Historical original test contract; no standalone execution. ADR-140 maps applicable coverage to implementation and QA; comparative workloads and approval gates are retired.

### Dataset и workloads

- 1 000, 10 000, 100 000 объектов; 1 000 000 — stress, не обязательный production объём.
- Payload 256 B, 1 KiB, 4 KiB; отдельно реалистичные вложенные документы и JSON arrays.
- 1/3/5 индексов, unique и composite; точный поиск, диапазоны, list/pagination.
- 99/1, 90/10, 50/50 read/write; concurrency 1/4/16/32, batch size 1/10/100; отдельный TTL churn.
- Реалистичный small-IdP (100–500 пользователей; несколько сессий на человека, разные TTL, OIDC token rotation); Edge config/DHCP (предварительные размеры проверить по ioKeryx требованиям).
- Одинаковая семантика durable acknowledgement и индексных запросов во всех сравнительных вариантах; фиксировать seed, версии, OS/kernel/filesystem, storage, GOOS/GOARCH, CPU/RAM limits и параметры cache. Измерять cold/warm и повторяемость; не сравнивать fsync-enabled с fsync-disabled как одинаковые.
- Опциональная отдельная конфигурация RAM-only без durability измеряется отдельно.

### Метрики

| Категория  | Измерения                                                                                               |
| ---------- | ------------------------------------------------------------------------------------------------------- |
| Latency    | p50/p95/p99 GET/QUERY/PUT/COMMIT; старт, backup/restore, TTL cleanup                                    |
| Throughput | ops/s, mixed workload, durable commits/s, batch effect                                                  |
| RAM        | heap, allocs/op, RSS/PSS, cgroup memory.current, peak при recovery/backup                               |
| CPU        | CPU time, GC, shutdown, startup, background maintenance                                                 |
| Disk       | bytes written, write amplification относительно payload, IOPS, рост DB/WAL, checkpoint, свободное место |
| Release    | CGO_ENABLED=0, amd64/arm64, размер бинарника, воспроизводимая сборка                                    |

Пороговые значения утверждаются до финального сравнения в EDB-FDN-001 по реальным бюджетам продуктов. Низкая latency сама по себе не подтверждает пригодность движка для критичных данных.

### Checkpoints / Acceptance Criteria (проект)

| ID         | Сценарий                         | Критерий PASS                                                                                                                             |
| ---------- | -------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------- |
| G0 / AC-01 | Версии, окружение, test fixture  | Воспроизводимый запуск из pin/lock; одинаковые данные, параметры и режимы durability                                                      |
| G1 / AC-02 | Build                            | Успешная сборка CGO_ENABLED=0 под linux/amd64, linux/arm64; как минимум выполнение smoke на обеих архитектурах                            |
| G2 / AC-03 | CRUD, namespaces, schema, codecs | Корректная запись/чтение/удаление, отсутствие утечки между namespaces и неверной типизации                                                |
| G2 / AC-04 | Indexes                          | Unique/compound/field/SARGable query, результаты совпадают с эталоном; план запроса и отсутствие случайного full scan на целевых запросах |
| G3 / AC-05 | Multi-record transactions        | При ошибке нет частичного подтверждённого изменения; после Commit все изменения видимы согласованно                                       |
| G3 / AC-06 | CAS/concurrency                  | Нет lost update; конфликты предсказуемы; context cancellation и busy/lock deadline                                                        |
| G4 / AC-07 | TTL                              | Просроченные объекты не читаются до GC, продление не теряется, restart не оживляет истёкшие записи                                        |
| G4 / AC-08 | Одноразовые записи               | Конкурентный consume успешен только один раз; после подтверждённого durable consume повтор невозможен после reboot                        |
| G5 / AC-09 | Process crash                    | Child-process kill в разных фазах транзакции/checkpoint: нет частичных транзакций, подтверждённые операции сохранены                      |
| G5 / AC-10 | Power-loss / OS crash            | Отдельный fault harness/VM сценарий, не подменять SIGKILL; результат проверяется относительно подтверждённых commit                       |
| G6 / AC-11 | ENOSPC и I/O failure             | Ошибки возвращаются, нет ложного подтверждения, база консистентна либо явно недоступна с диагностикой                                     |
| G6 / AC-12 | Повреждение/отсутствие файла     | Ошибка/операторский recovery, отсутствие silent reset и неконтролируемого fallback                                                        |
| G7 / AC-13 | Backup/restore                   | Согласованный backup во время записей; restore в новый путь; integrity и логическое сравнение                                             |
| G7 / AC-14 | Logical export/import            | Все допустимые объекты, метаданные и expiry воспроизводимы; конфиденциальный экспорт соблюдает правила                                    |
| G8 / AC-15 | Migration                        | Прогон forward migration с проверкой данных и совместимости; unknown format отклонён                                                      |
| G8 / AC-16 | Secret storage                   | Нет открытых секретов в DB/WAL/temp/логах/обычном экспорте тестового сценария; проверяем rotation и encrypted backup сценарий             |
| G9 / AC-17 | Resource profile                 | Отчёт latency/throughput/RAM/CPU/IO/size по профилям; пороги из Foundation соблюдены или задокументирован blocker                         |
| G9 / AC-18 | Engine decision                  | ADR и evidence содержат все PASS/PARTIAL/FAIL/BLOCKED, ограничения и выбранный provider/driver; решение владельца                         |

Проверка I/O failures должна различать искусственное возвращение ошибки и реальный аварийный сценарий накопителя. Если конкретная машина не позволяет корректный power-loss тест, AC-10 остаётся PARTIAL/BLOCKED, не превращаем его в PASS по результатам kill. Нельзя объявить Foundation Gate закрытым, если критичные AC не выполнены. Режим `synchronous=FULL` не защищает от ненадёжного hardware, который ложно подтверждает flush; проверять целевое окружение и явно описать пределы гарантии.

## 15. Текущий статус и следующие решения

[ADR-REGISTER.md](ADR-REGISTER.md): 217 IDs, 207 detailed ADR-011–217 accepted, initial status preserved. Sole driver ncruces selected; [EDB-FDN-001](../tasks/EDB-FDN-001.md) direct implementation authorized. No runtime evidence yet. Separate Core/QA/release approvals. [Backup Manager discussion](BACKUP-API-DISCUSSION.md) historical, optional manager scope accepted by ADR-209–211; native backup P0 remains mandatory.

## 16. Источники и пределы текущего анализа

Справочные ссылки для изучения в новом чате. Выводы сделаны по документации, публичным исходникам и истории разработки, просмотренным в ходе обсуждения 31 декабря 2026 года. Числа производительности не выдавались за реальные замеры. Версии остаются подлежащими pinning; проверить актуальные security advisories, platform support, license и driver API в Foundation.

- SQLite: [WAL](https://www.sqlite.org/wal.html), [JSON](https://www.sqlite.org/json1.html), [Online Backup](https://www.sqlite.org/backup.html), [Long Term Support](https://www.sqlite.org/lts.html), [TH3](https://www.sqlite.org/th3.html) — намерение долгосрочной поддержки SQLite до 2050 года не является гарантией поддержки каждого Go-драйвера.
- [modernc.org/sqlite](https://pkg.go.dev/modernc.org/sqlite) — CGO-free порт SQLite.
- [ncruces/go-sqlite3](https://github.com/ncruces/go-sqlite3), [переход с wazero](https://github.com/ncruces/go-sqlite3/discussions/361) — проверить выбранную версию и её VFS/locking.
- [hashicorp/go-memdb](https://github.com/hashicorp/go-memdb), [публичный API](https://pkg.go.dev/github.com/hashicorp/go-memdb).
- [etcd-io/bbolt](https://github.com/etcd-io/bbolt), [API](https://pkg.go.dev/go.etcd.io/bbolt).
- [tidwall/buntdb](https://github.com/tidwall/buntdb), [исходник](https://github.com/tidwall/buntdb/blob/master/buntdb.go) — замечания из просмотра ветки, не выполненный fault injection на pinned release.
- [dgraph-io/badger](https://github.com/dgraph-io/badger), [nutsdb](https://github.com/nutsdb/nutsdb), [CloverDB](https://github.com/ostafen/clover), [Pebble](https://github.com/cockroachdb/pebble).
- [Any Store](https://github.com/anyproto/any-store), [release history](https://github.com/anyproto/any-store/releases), [PR #335](https://github.com/anyproto/any-store/pull/335), [PR #338](https://github.com/anyproto/any-store/pull/338).
- [go-ioresource](https://github.com/dshkandevich/go-ioresource), [go-ioerrors](https://github.com/dshkandevich/go-ioerrors), [go-iosignal](https://github.com/dshkandevich/go-iosignal).

## 17. Передача контекста в новый чат

> Продолжаем go-ioedb DVUE/IOFabric, Foundation v2.1: ADR-140–217 ACCEPTED, SQLite/ncruces sole driver, documentation audit OWNER ACCEPTED, EDB-FDN-001 only authorized with hold released. No separate PoC. Read [ADR-REGISTER](ADR-REGISTER.md), [ROADMAP](../ROADMAP.md), [EDB-FDN-001](../tasks/EDB-FDN-001.md). Stop after FDN; separate Core authorization. Native Backup/Restore P0; optional Backup Manager post-P0 tooling.

## 18. Database / Namespace / Collection / Record — архитектурное обсуждение

Дата: 2026-12-31. Статус: ACCEPTED — владелец явно утвердил все ADR-012–023 без исключений. Иллюстративные API, форматы и дополнительные детали, обозначенные как кандидаты, не становятся утверждёнными сигнатурами.

### 18.1. Иерархия и идентичность

```text
Database (SQLite database + catalog)
  Namespace (logical module)
    Collection (typed document schema, dedicated SQLite table)
      Record (metadata envelope + JSON payload)
```

| Уровень | Логическая модель | Физическое представление |
| --- | --- | --- |
| Database | Независимая база приложения | Managed Database directory: один главный SQLite-файл, штатные WAL/SHM sidecars, owner.lock |
| Namespace | Плоская логическая область | Запись системного каталога |
| Collection | Типизированное множество документов | Отдельная SQL-таблица |
| Record | Документ + системные метаданные | Строка таблицы |

ADR-145: все служебные ID строго UUIDv7 (Database, Namespace, Collection, Record, Index, Field, Schema, StorageGeneration и остальные service entity IDs), физически BLOB16 стандартного порядка байтов, внешний канонический UUID-текст. RecordID неизменяем, генерируется либо явно передаётся валидный UUIDv7. Имена и внешние доменные идентификаторы отдельно от служебной идентичности, допускаются в payload и индексах. Полный адрес: Database / Namespace / Collection / Record ID.

### 18.2. Database

- Управляет открытием, закрытием, пулом соединений, транзакциями, каталогом, миграциями, TTL worker, WAL/checkpoint, backup/restore, health и статистикой.
- Несколько независимых экземпляров в одном процессе допустимы. Например, config.db, state.db и recovery.db для ioKeryx; отдельная volatile база — опциональное будущее расширение. Это примеры, не изменение текущей архитектуры продукта.
- ACID между коллекциями одной базы, но не между независимыми Database. Данные, требующие единой транзакции, размещаются в одной базе.
- Create: ошибка, если база существует; Open: ошибка, если не существует. Никакого silent reset/implicit create. Explicit Create/Open only in initial FDN; OpenOrCreate not required.
- Метаданные: DatabaseID, Name, FormatVersion, CreatedAt, системная SchemaVersion; StorageGenerationID (UUIDv7) обязателен, сохраняется при Open/Close, обновляется при активации restore, новый DatabaseID для независимого clone; DatabaseID не зависит от пути файла. ADR-142/145/115.
- Конфигурация durability и ресурсов задаётся на уровне базы, не переключается на лету между коллекциями.
- ADR-147–150: private managed directory, persistent owner.lock / Linux flock и локальная identity registry, one cooperating owner, explicit Open modes/lifecycle, unified per-DB maintenance admission.

### 18.3. Namespace

- Полноценная сущность каталога: NamespaceID, Name (уникальное в Database), Description, CreatedAt, опциональные прикладные Metadata.
- Логически группирует модули приложения: oidc, security, system; одинаковые имена коллекций в разных Namespace допустимы и соответствуют независимым таблицам.
- Предлагается плоская модель. Имена вроде identity.ldap допустимы как логическая конвенция, не как дерево с наследованием.
- Namespace не является security boundary, не содержит IAM, ACL, RBAC или наследования прав. Политики доступа относятся к приложению и, при необходимости, go-ioiam; строгая изоляция — отдельная база в сочетании с файловыми правами, отдельными ключами и процессной изоляцией.
- API-кандидаты: CreateNamespace, Namespace, ListNamespaces; правила rename/drop и допустимые имена определить отдельно.

### 18.4. Collection

- Collection имеет стабильный CollectionID, логическое Name, NamespaceID, type/schema descriptor, SchemaVersion, индексы, валидаторы, политику TTL, ограничения размеров и метаданные.
- Физическая таблица формируется безопасно из внутреннего ID (например c_<UUID без дефисов>), а не из пользовательских имён. Логическое переименование не требует физического переименования таблицы; каталог хранит сопоставление.
- Регистрация типизированной схемы проверяет совместимость с сохранённой схемой. Не выполнять несовместимые изменения автоматически при startup.
- Типизированный доступ через generic top-level function; Collection[T]. Один устойчивый storage schema contract на коллекцию. Runtime Go type checking не заменяет проверку persisted schema.
- Предлагаемые операции управления: Create, Register, Open, Describe, List, Rename, Drop, Stats, Migrate. Destructive операции требуют собственных явных контрактов; Drop не входит автоматически в обычный CRUD.
- Raw Collection рассматривается как будущий инструмент CLI, диагностики и логического экспорта; не должен обходить schema/validation, CAS, TTL или системные ограничения. Публичный arbitrary SQL v0.1 не предусмотрен.

### 18.5. Record Envelope

Доменные модели не обязаны импортировать ioedb или содержать технические поля storage. Концептуально:

```go
type Record[T any] struct {
    ID            RecordID
    Revision      Revision
    SchemaVersion uint32
    CreatedAt     time.Time
    UpdatedAt     time.Time
    ExpiresAt     *time.Time
    Value         T
}
```

- ID — типизированный UUIDv7; automatic or caller-supplied valid UUIDv7 only. BLOB16 physical, canonical UUID text externally, independent of SQLite rowid; immutable. Domain natural names/legacy IDs in payload/indexes, not service ID.
- Revision — непрозрачный CAS-токен; обновление и проверка expected revision в одной транзакции. Не совпадает с доменной revision, schema version или временем.
- ABA: удаление/истечение записи и повторное создание с тем же ID не должно позволять старому CAS-токену обновить новую запись. Физический формат токена и поведение после restore уточнить.
- CreatedAt, UpdatedAt, SchemaVersion, ExpiresAt и Revision управляются библиотекой; приложение владеет payload. Импорт/миграция — отдельные проверяемые пути.
- Absolute ExpiresAt; возможный WithTTL и WithExpiresAt; DefaultTTL на уровне Collection. Обычный Update сохраняет срок истечения, если явно не передана новая политика. Подробные правила TTL, uniqueness после логического истечения и clock rollback ещё подлежат согласованию.
- Поддерживать обычные Go structs и вложенные JSON-документы; schema/type system, массивы, null/missing, encoding, query types и constraints являются следующим архитектурным блоком.

Пример API (иллюстрация, не публичный контракт):

```go
type FirewallRule struct {
    Name     string   `json:"name"`
    Action   string   `json:"action"`
    Sources  []string `json:"sources"`
    Enabled  bool     `json:"enabled"`
    Priority int      `json:"priority"`
}

ns, err := db.Namespace("firewall")
rules, err := ioedb.RegisterCollection[FirewallRule](
    ctx, ns, ioedb.CollectionOptions{
        Name: "rules",
        SchemaVersion: 1,
    },
)
record, err := rules.Insert(ctx, rule)
record, err = rules.Get(ctx, record.ID)
err = rules.Update(ctx, record.ID, record.Revision, record.Value)
```

Имена, параметры, ошибки и результат операций уточняются; пример не является компилируемым приложением.

### 18.6. System Catalog

ADR-144 reserves _ioedb_ and stores the catalog with collection tables; FDN only minimal bootstrap, full catalog in Core:

| Таблица-кандидат | Назначение |
| --- | --- |
| _ioedb_database | Метаданные базы |
| _ioedb_namespaces | Реестр Namespace |
| _ioedb_collections | Реестр Collection, mapping логического имени к физической таблице |
| _ioedb_schemas | Versioned schema descriptors separate from collection identity |
| _ioedb_indexes | Декларации индексов |
| _ioedb_migrations | История миграций |
| c_<collection UUID> | Отдельная физическая таблица коллекции |

Каталог и transactional DDL/data changes атомарны; drift несовместимой структуры SQLite не исправляется обычным Open. Пользовательские операции не могут изменять системный каталог напрямую.

### 18.7. ADR register — решения владельца

| ADR | Решение | Статус |
| --- | --- | --- |
| ADR-012 | Четыре уровня Database / Namespace / Collection / Record | ACCEPTED |
| ADR-013 | Один persistent Database — один основной SQLite-файл внутри managed directory | ACCEPTED |
| ADR-014 | Независимые Database в одном приложении | ACCEPTED |
| ADR-015 | Плоский Namespace с собственным UUID | ACCEPTED |
| ADR-016 | Typed Collection с отдельной таблицей; физический layout уже принят ADR-011 | ACCEPTED |
| ADR-017 | Логические имена отдельно от физических имён | ACCEPTED |
| ADR-018 | Record Envelope, независимый от payload | ACCEPTED |
| ADR-019 | Автоматический либо явный Record ID | ACCEPTED |
| ADR-020 | Обязательный Revision/CAS, защита от ABA | ACCEPTED (детализация P0) |
| ADR-021 | TTL записи плюс default policy коллекции | ACCEPTED |
| ADR-022 | Встроенный System Catalog | ACCEPTED |
| ADR-023 | Явное создание, открытие, schema changes | ACCEPTED |

### 18.8. Очерёдность дальнейшего архитектурного обсуждения

1. Hybrid Document Model — ACCEPTED.
2. Database / Namespace / Collection / Record — ACCEPTED (ADR-012–023).
3. Schema & Type System — ACCEPTED (ADR-024–030, отдельный Schema Builder).
4. Index Management — ACCEPTED (ADR-031–039, Multikey отдельно P1).
5. Query Engine — ACCEPTED (ADR-040–049).
6. Transactions / Concurrency / CAS / Batch — ACCEPTED (ADR-050–059).
7. TTL / Expiration / Cleanup — ACCEPTED (ADR-060–069).
8. RAM / Disk / Page Cache / WAL / Checkpoint / Maintenance — ACCEPTED (ADR-070–079); RAM-only — отдельный P1.
9. Watch / ChangeSet / Notifications — ACCEPTED (ADR-080–089); Watch — отдельный P1.
10. Migrations / Versioning — ACCEPTED (ADR-090–099); Resumable Migration — отдельный P1.
11. Security / Encryption / Secret Integration — ACCEPTED (ADR-100–109); Blind Index и Advanced Key Management — два отдельных P1-этапа.
12. Backup / Restore / logical export / recovery — ACCEPTED (ADR-110–119).
13. IOFabric integration (go-ioresource и другие библиотеки) — ACCEPTED (ADR-120–129).
14. Engine qualification (ADR-130–139) historical; ADR-140 final decision, no comparative PoC.
15. Foundation package EDB-FDN-001 и консолидированный roadmap — подготовлены; выполнение требует отдельного разрешения.

Публикация архитектуры не является техническим выполнением; актуальная авторизация — ADR-140.

## 19. Schema & Type System — архитектурное решение

Статус: ACCEPTED — владелец утвердил все ADR-024–030 и вариант B, отдельный Schema Builder, 2026-12-31. Это не разрешение на реализацию. Цель: стабильная типизированная документная схема без ORM, SQL-генерации для каждого поля или отдельного языка описания для обычных Go structs.

### 19.1. Schema-first contracts, derived from Go

Согласованный гибрид: Go struct является удобным источником типов и JSON-имён, а явный descriptor задаёт правила required/optional/nullable, ограничения, codec, индексы и версию. Вариант B: Go struct и стандартные json tags определяют shape и JSON paths; отдельный Schema Builder / декларативный descriptor определяет правила хранения. Специальные ioedb struct tags не вводятся, двух конкурирующих источников правил нет. Builder может использовать Go generics и возвращает проверенный immutable descriptor; окончательные сигнатуры не утверждены. Reflection/compile descriptor — при регистрации; затем immutable cached descriptor. Не обещать zero-reflection кодеки до измерений. Сохранять независимый от Go type name стабильный schema descriptor и fingerprint формата, версии и параметров; не включать случайные значения, адреса функций или порядок обхода map. Алгоритм canonicalization/hash — отдельный контракт. Изменение Go package path или Go-поля при неизменном JSON contract не требует миграции. Не хранить Go-имена как единственную идентичность схемы.

Для P0 в обычном режиме: JSON object root, явные стабильные json tags, запрет конфликтующих имён, неизвестных и дублирующихся ключей, silent conversions и неоднозначных embedded fields. Исключить json:"-" из схемы; omitempty управляет сериализацией, не является правилом бизнес-валидации. Не считать, что обычный encoding/json сам обеспечивает strict schema. Пользовательские codecs требуют известного ID/version и объявленного wire contract; неизвестные отклонять. Schema-less режим не является P0.

### 19.2. Типы и правила wire contract

| Логический тип | Представление | Ограничения-кандидаты |
| --- | --- | --- |
| String | JSON string | UTF-8, max length, явно определённые comparison/collation |
| Bool | JSON boolean | Никакого неявного преобразования из 0/1 или строки |
| Int | JSON number integer | Signed 64-bit диапазон, точность без float64 round-trip; int8/16/32 проверять по диапазону |
| Uint | JSON number integer | В P0 предел MaxInt64 для нативно индексируемого integer; полный uint64 через отдельный согласованный codec |
| Float | JSON number | Только конечные значения, не гарантировать decimal precision |
| Time | Canonical UTC JSON string | Единый формат и точность, индекс по нормализованному значению, контракт времени уточнить |
| Object | JSON object | Типизированные вложенные structs и зарегистрированные пути |
| Array | JSON array | Тип элементов, ограничения длины, nil/empty явно различать при необходимости |
| Map | JSON object | Только string keys и явно типизированные values/область расширений; не обещать произвольные динамические индексы |
| Bytes | Base64 JSON string | Опциональный явный codec и размер; не хранилище больших файлов |
| Enum / domain alias | underlying type | Явное множество значений или validator; alias не создаёт неявный wire type |
| Decimal | explicit codec | Не хранить деньги в float и не обещать числовую сортировку строк |
| any / interface / arbitrary polymorphism | — | Не по умолчанию в P0; отдельный подтверждённый codec/extension |

Объявить семантику поля отдельно: required (наличие), nullable (разрешён JSON null), optional (допустимо отсутствие), default (явное правило при insert/migration, не случайная подстановка при read). Ноль, false, пустая строка и пустой массив — значения; nil, JSON null и отсутствующее поле не считать одинаковыми. Для обычного *T без дополнительного presence-wrapper missing и null неразличимы при декодировании, поэтому разрешать такую модель только если контракт их не различает или использовать Optional/Nullable presence-aware representation. Проверять ограничения на wire values до потери precision/presence. Индексация и фильтрация должны следовать logical type; SQLite JSON extraction возвращает SQL-типы, а missing и null оба могут представляться SQL NULL, поэтому отдельные операции требуют json_type или эквивалентного строгого механизма.

### 19.3. Validation flow

1. Проверка registration и совместимости persisted descriptor.
2. Кодирование / разбор документа с лимитами bytes/depth/array length.
3. Проверка JSON wire формы, имён, null/presence, типа и числового диапазона.
4. Ограничения полей (min/max, enum, length, pattern при доказанном use case).
5. Опциональный application-supplied document validator (cross-field invariants).
6. Внутри транзакции — CAS, uniqueness и другие storage guards. Внешние побочные эффекты в validator запрещены; междокументные инварианты проверяются транзакционно, не произвольным валидатором вне Tx.
7. Save payload + metadata атомарно, commit acknowledgement по durability policy.

Ошибки: стабильные категории SchemaMismatch, ValidationFailed, UnsupportedType, UnknownField, MissingRequired, Conflict (имена предварительны); field path, safe details, cause, без secret payload. Read/Raw/import обязаны соблюдать свою declared schema/version и не превращать corrupt/unknown data в Go zero values. Tooling — диагностический доступ отдельно.

### 19.4. Schema evolution

- SchemaVersion отдельна от StorageRevision, SystemFormatVersion и application domain version.
- При Register совпадение версии и fingerprint обязательно. Та же версия с другим fingerprint = SchemaMismatch. Более новая неизвестная версия = отказ от штатной записи; downgrade отдельно.
- Add optional field, rename, delete, type change, default, tightened constraints: классифицировать для операторов. Даже совместимые изменения не применять молча; явная migration/upgrade. Для P0 предпочтительна управляемая миграция без постоянного смешения схем и lazy rewrite.
- При миграции проверить preflight, backup, validation всех преобразованных records, invariants/indices и атомарное переключение schema version. Для крупных объёмов протокол и бюджеты отдельно.
- Переименование Go-поля при прежнем json tag не меняет schema. Переименование JSON-ключа — миграция. Не пропускать неизвестные поля при типизированном read-modify-write, иначе теряются данные. Unknown/mismatched schema не допускает обычной записи.
- Сохранить Record ID и CreatedAt; правила Revision/UpdatedAt при миграции и restore уточнить отдельно (нельзя допустить stale CAS).
- Schema Descriptor доступен для diagnostics/CLI и export; библиотека не превращается в ORM и не требует отдельной SQL-схемы для доменного struct.

### 19.5. Пример API (не окончательный)

```go
type Interface struct {
    Name    string   `json:"name"`
    Enabled bool     `json:"enabled"`
    MTU     int      `json:"mtu"`
    Tags    []string `json:"tags"`
}

interfaces, err := ioedb.RegisterCollection[Interface](
    ctx, network, ioedb.CollectionOptions{
        Name: "interfaces",
        SchemaVersion: 1,
        // Proposed: schema policies keyed by stable JSON field paths.
    },
)
```

Name: required, nonempty string, length limit; Enabled: required bool (false valid); MTU: bounded integer (application supplies bounds); Tags: array of strings, explicit empty/null rules. Не встраивать бизнес-правила конкретного интерфейса в generic ioedb.

### 19.6. ADR register — решения владельца

| ADR | Решение | Статус |
| --- | --- | --- |
| ADR-024 | Hybrid schema definition: Go struct + отдельный Schema Builder (вариант B) | ACCEPTED |
| ADR-025 | Immutable persisted descriptor, stable JSON contract + version + fingerprint | ACCEPTED |
| ADR-026 | Строгий ограниченный portable type system и versioned codecs | ACCEPTED |
| ADR-027 | Required, optional, nullable, default — независимые политики | ACCEPTED |
| ADR-028 | Единый validation pipeline для typed/raw/import и transactional guards | ACCEPTED |
| ADR-029 | Explicit schema migration; unknown/drift schema fail closed | ACCEPTED |
| ADR-030 | Schema introspection; никакого ORM, schema-less core или произвольного SQL API v0.1 | ACCEPTED |

Field policies: отдельный Schema Builder утверждён. Открытые детали реализации: допустимые map/bytes/custom codecs P0, точность time, presence-wrapper, canonical hashing, ограничения вложенности и семантика миграции. Далее — Index Management (раздел 20).

Справочные источники: [SQLite JSON functions](https://www.sqlite.org/json1.html), [Go encoding/json](https://pkg.go.dev/encoding/json). Production-поведение и поддержка версий проверяются на pinned dependencies в relevant Core/QA.

## 20. Index Management — архитектурное решение

Дата: 2026-12-31. Статус: ACCEPTED — владелец утвердил ADR-031–039 без исключений; Multikey закреплён как отдельный P1-этап. Детали API, лимиты и физический формат подлежат квалификации. Не является разрешением на реализацию/PoC. Основной принцип ADR-011: использовать нативные B-tree/index/query planner SQLite. Индексы являются производными от authoritative JSON payload и системных метаданных; отдельного storage engine, отдельной БД индексов, Go RAM-index и dual-write нет.

### 20.1. Типы индексов и предлагаемая очередность

| Возможность | Физический механизм | Предложенная фаза |
| --- | --- | --- |
| Primary | Primary key Record ID в таблице Collection | P0 mandatory |
| System TTL | Частичный индекс expires_at IS NOT NULL | P0 mandatory для TTL-enabled |
| Single-field secondary | Expression index на типизированный scalar JSON path | P0 |
| Unique | Native UNIQUE index с явной missing/null policy | P0 |
| Composite | Native ordered multi-column/expression index | P0 |
| Nested scalar | Те же expression indexes по registered nested path | P0 |
| Sorted / order | ASC/DESC, типизированная сортировка и tie-breaker ID | P0 |
| Sparse | Частичный index с явной presence/null policy | P0 |
| Partial | Restricted deterministic predicate AST, native WHERE | P0, ограниченный набор |
| Multikey scalar array | Вспомогательная SQLite table и native index; bounded fan-out | P1, отдельный gate |
| Multikey object array | Индексная projection одной array traversal; correlated predicates | P1+ после scalar |
| Composite multikey / unique multikey | Требует чёткого контракта correlation и uniqueness | Deferred |
| Full-text | FTS5, отдельная квалификация ncruces build/options | P1 research |
| Spatial / vector / custom expressions | Только по конкретному use case | Out of v0.1 scope |

Обычный scalar/unique/compound index не поддерживается вручную в Go: SQLite атомарно обслуживает его на write path. Не считать каждый JSON leaf автоматически индексированным. Все дополнительные индексные структуры создаются явно.

### 20.2. Index Descriptor и Schema Builder

Отдельный Schema Builder может регистрировать IndexSpec (пример API, не утверждённые имена):
- IndexID (устойчивый UUID), Name (unique в Collection), CollectionID, ordered Fields (FieldPath, logical type, ASC/DESC), Unique, mode (scalar/multikey), PresencePolicy, Collation/normalization ID+version, Predicate (optional restricted AST), descriptor version/fingerprint.
- Logical path привязан к canonical JSON schema, не к Go field name. Проверять поле, тип, array traversal, допустимость сортировки, collation, predicate, максимальные размеры. Не принимать SQL, произвольные JSON path expressions или callback с внешними эффектами.
- Schema fingerprint и индексный manifest/fingerprint можно хранить раздельно, но Register проверяет оба. Любое несовпадение требует explicit catalog migration/maintenance; не выполнять скрытые DDL при Open. Нативный UNIQUE — storage invariant, его нельзя автоматически обойти/удалить ради производительности.
- Physical name безопасно формируется из opaque IndexID (например i_<UUID>); индексы и sidecar таблицы принадлежат конкретной Collection, зарегистрированы в _ioedb_indexes. Переименование не меняет identity.

Conceptual Go:
```go
schema := ioedb.Schema[DHCPLease]().
    Index(ioedb.Index("ip_unique").Field("ip").Unique()).
    Index(ioedb.Index("by_network_state_expiry").
        Field("network_id").Field("state").Asc("lease_until")).
    Index(ioedb.Index("hostname").Field("client.hostname"))
```

Name/ID/TTL metadata paths имеют отдельное явное пространство имён (например meta.id, meta.expires_at); не смешивать с пользовательскими JSON ключами. Синтаксис meta/payload уточнить. Index declarations включены в контракт регистрации, но не требуют разворачивать все поля JSON в таблице.

### 20.3. Physical design и query compatibility

Предварительный default: прямые SQLite expression indexes по нормализованным scalar JSON expressions. Generated VIRTUAL columns — сравнительный вариант при подтверждённой пользе (например для повторного использования expressions), STORED не принимать по умолчанию. Одинаковая canonical expression generator для DDL и WHERE/ORDER BY; SQLite сопоставляет выражения в запросе и индексе по их форме, значит тестировать EXPLAIN QUERY PLAN для declared workload. Путь берётся из validated descriptor и safely quoted literal; значения запросов — bind parameters, не строить строку из пользовательского SQL.

Пример (иллюстрация SQL, не финальная схема):
```sql
CREATE UNIQUE INDEX i_ip_unique
ON c_leases (json_extract(payload, '$.ip'));

CREATE INDEX i_network_state_expiry
ON c_leases (
  json_extract(payload, '$.network_id'),
  json_extract(payload, '$.state'),
  json_extract(payload, '$.lease_until')
);

CREATE INDEX i_expiry
ON c_leases (expires_at)
WHERE expires_at IS NOT NULL;
```

Composite порядок полей значим: equality prefix, range/sort suffix и tie-breaker — согласовать с query engine. Не обещать оптимизацию любого запроса или произвольного suffix. Сравнить native planner, index prefix usage и sort costs; индекс на каждой колонке не является заменой composite index.

### 20.4. Uniqueness, typed comparison, NULL/missing и TTL

- Uniqueness по отдельной Collection, для composite по tuple, check и write в одной транзакции. Не реализовывать uniqueness через SELECT-before-INSERT вне транзакции; обрабатывать native constraint errors через safe error details, без payload/secrets.
- BINARY / case-sensitive как default; ASCII NOCASE отдельно и явно (не Unicode folding). Unicode/IDNA/email/IP canonicalization — versioned policy или нормализованное поле; не lower-case всех строк автоматически. Изменение policy = rebuild/migration. Locale-sensitive и arbitrary Go comparators не P0. Для IP/CIDR нужна отдельная canonical representation (string equality не означает network ordering), numeric/temporal index values canonical и typed; не преобразовывать integers через float64.
- Required non-null unique — обычный native unique index. Optional/nullable требует explicit presence policy: AllValues, PresentOnly, NonNullOnly (названия-кандидаты). SQL NULL считается distinct в native UNIQUE; политика null-equal/unique-null не объявляется универсальной в P0. Для distinguishing missing/null использовать json_type или эквивалент; sparse index — частичный index, не просто использование nullable column. Unique sparse NonNullOnly исключает missing и null, но не false/zero/empty string.
- Partial predicate только deterministic validated AST с типизированными literals, без now(), subquery, SQL fragments или динамической внешней логики. SQLite partial planner требует proof соответствия predicate; проверять целевые запросы. Partial unique, например уникальность только active=true, не означает глобальную уникальность.
- TTL: логически expired документ невидим чтениям, но может оставаться в native index до физического удаления. Не применять clock-dependent index predicate. Предложить reuse через проверку conflicting expired records и их транзакционную физическую очистку + insert в той же write Tx (если подтверждены clock/TTL policy и корректность всех unique constraints; recheck и rollback). Смена clock, cleanup events, CAS/ABA и budget отдельно в TTL design. До квалификации безопасное поведение — явный conflict, а не silent overwrite. Не обещать reuse до согласованной семантики.

### 20.5. Multikey: индексирование массивов без второго движка

Обычный native B-tree index на JSON array индексирует одно выражение на строку, а не каждый элемент массива. Для array membership запрос json_each/EXISTS корректен при bounded scan, но не является произвольным native multikey index.

Утверждённое направление P1 (физический формат предварительный): отдельная внутренняя SQLite relation per multikey index:
```text
Record r1: tags = ["wan", "active", "edge"]
Record r2: tags = ["lan", "active"]
Derived index relation: typed_key | record_id
active | r1
active | r2
edge   | r1
lan    | r2
wan    | r1
```
- Native B-tree on (typed_key, record_id); index on record_id for maintenance; FK to parent Record with tested cascade/deletion behavior. For scalar membership set semantics deduplicate equal keys per record. Keep payload original (order/duplicates preserved). Results are distinct documents; query recheck if needed.
- Parent record and projections updated in same SQLite database and same write transaction. Insert/Update/Delete/TTL cleanup/import/restore/migration follow invariant: either both committed or neither; no asynchronous publish, no in-memory authoritative sidecar. Update delta vs rebuild per record benchmark. FK enabled/verified on all connections when used.
- Fan-out limits on entries per record, key bytes, array length, indexed paths, total indexes, rebuild transaction/resource budgets. Reject oversized writes before partial publish.
- Arrays of objects need same-element correlation, e.g. addresses[].ip and addresses[].prefix in a single Any() must match one array element, not two. Model one projection per matching element with element ordinal or stable correlation key, dedup document IDs after matching. No parallel-array Cartesian product in v0.1; unique multikey semantics deferred.
- Sidecar data included in consistent SQLite snapshot/backup and regenerated from payload for logical export/import; validate equality with authoritative data. Fault/recovery/TTL/concurrent CAS qualification required before production. Native scalar indexes remain P0, no mandatory multikey cost.

### 20.6. Management, observability and safety

Proposed explicit API: ListIndexes/DescribeIndex, CreateIndex/DropIndex/RenameIndex/RebuildIndex via maintenance/migration, ValidateIndexes, Explain(query), Analyze/statistics (diagnostic P1 where applicable). Stable IndexID + descriptor saved in catalog; preflight duplicate scan and actual UNIQUE DDL with transactional guard. Failed create/rebuild cannot publish READY or replace prior valid index. No automatic index drops, auto-index creation or schema drift repair at normal Open. Detect missing/mismatched native index/sidecar, classify as unavailable/drift, fail closed for invariant-bearing indexes; operator-approved repair only. Native SQLite integrity checks + catalog/descriptor consistency + sidecar logical check. Never expose raw SQL or secrets in diagnostics.

Index creation / rebuild can block writers and use space; maintenance windows, cancellation, disk budgets and no half-visible index; no claim of online concurrent builds without proven mechanism. Native planner decides exact plan. Non-indexed queries correctness preserved if approved bounded full scan; expensive scans explicit / budgeted, never silently unbounded. No custom optimizer P0. Metrics: index bytes/keys where supported, build duration, failures, query plans, write amplification, WAL growth and memory; avoid per-query high-cardinality/secret labels.

### 20.7. Qualification

- Compare exact reference results with native indexed/unindexed queries, scalar/nested types, null/missing/empty/false/zero, collation, duplicate unique tuple and partial predicates.
- Verify query plans on representative datasets and expected sort/cursor workloads, not result latency alone.
- Concurrent unique race + CAS; failed write/DDL, rollback, ENOSPC, crash, backup/restore and schema drift.
- Multikey separately: duplicate array values, updates/removals/empty arrays, scoped membership, same-element correlation, fan-out limit, no orphan/missing index entry after restart, atomic TTL cleanup and restore.
- Measure read vs write cost, database/WAL size, build peak memory/latency (1000/10000/100000 docs and representative key counts); thresholds set during relevant Core/QA. No performance numbers asserted before measurement.

### 20.8. ADR register — решения владельца

| ADR | Decision | Status |
| --- | --- | --- |
| ADR-031 | Native SQLite indexing; mandatory PK/system TTL and explicit declared secondary indexes | ACCEPTED |
| ADR-032 | Versioned Index Descriptor in Schema Builder/catalog, stable IndexID, explicit lifecycle | ACCEPTED |
| ADR-033 | Canonical typed field paths and expression generator for DDL/query; expression native baseline | ACCEPTED |
| ADR-034 | Single/unique/composite/nested scalar/sort indexes in P0 | ACCEPTED |
| ADR-035 | Explicit presence/collation/partial predicates and unique/TTL semantics, no time-dependent index | ACCEPTED |
| ADR-036 | Scalar multikey as P1 SQLite projections; atomic maintenance and bounded fan-out | ACCEPTED |
| ADR-037 | Object array correlation separately; composite/unique multikey deferred | ACCEPTED |
| ADR-038 | Explicit index migration/rebuild, drift detection, plan diagnostics and qualification | ACCEPTED |
| ADR-039 | FTS5 optional P1; spatial/vector/custom index engine out of v0.1 scope | ACCEPTED |

Reference: [SQLite expression indexes](https://www.sqlite.org/expridx.html), [partial indexes](https://www.sqlite.org/partialindex.html), [CREATE INDEX](https://sqlite.org/lang_createindex.html), [query planner](https://www.sqlite.org/queryplanner.html), [collations](https://www.sqlite.org/datatype3.html), [JSON functions](https://www.sqlite.org/json1.html). Confirm behavior and options on pinned ncruces version during qualification.

Next: Query Engine / typed filters / sorting / pagination (раздел 21).

## 21. Query Engine — архитектурное решение

Дата: 2026-12-31. Статус: ACCEPTED — владелец явно утвердил все ADR-040–049. Детали API, лимиты и физический формат подлежат квалификации. Не является разрешением на реализацию, PoC или спринты. Query Engine — безопасный типизированный документный API над SQLite, не собственный SQL parser, ORM, query optimizer, MongoDB compatibility layer или выполнение пользовательского SQL.

### 21.1. Architecture

```text
Go application / typed Collection[T]
  Query Builder + immutable Filter AST + Sort / Page / Options
    Validate against registered Schema & Index Manifest
    Resolve typed payload/metadata paths, normalize values
    Compile deterministic SQL + bound parameters (shared Index Compiler)
    Apply mandatory collection scope + visibility/TTL predicate
    Check query policy / limits / context
      SQLite native planner & executor
    Decode, validate Record[T], release Rows/statement
    Return typed page / cursor / count / controlled error
```

AST structural nodes, not SQL fragments or callbacks; inputs type-checked against persisted schema. Field paths only registered (including nested scalars); distinct explicit metadata paths. Avoid ambiguous dotted JSON key syntax via canonical segment representation or reject ambiguous names in P0. User values bound as arguments; internal identifiers/path literals emitted only from validated registry with proper escaping. Do not execute SQL from query input. Use existing expression generator from ADR-033 so native expression indexes match WHERE and ORDER BY. SQLite decides physical plan; do not build own optimizer. No auto-index creation.

### 21.2. Query API and operations

Illustrative, not final signatures:
```go
q := ioedb.Query().
    Where(ioedb.And(
        ioedb.Eq("network_id", "office"),
        ioedb.Eq("state", "active"),
        ioedb.Gte("lease_until", deadline),
    )).
    OrderBy(ioedb.Asc("lease_until")).
    Limit(50)

page, err := leases.Find(ctx, q)
next, err := leases.Find(ctx, q.After(page.NextCursor))
```

Prefer a small composable typed Go builder (not fluent mutable shared state). Query is a declarative immutable value/spec; typed Collection[T] returns Record[T]. P0 runtime query-field/type validation, generics type the results; compile-time field refs/codegen optionally later. Query building errors explicit; never silently ignore invalid filter. Public query and cursor format versioned if serialized later; no public JSON/Mongo/SQL query parser P0.

| Operation | Contract / priority |
| --- | --- |
| Get(ID) | Primary-key exact record; NotFound if missing/expired |
| Find(query) / List | Bounded page of typed Records; empty result not error |
| FindFirst(query) | First by explicit/default deterministic order; NotFound if none |
| FindOne(query) | Exactly one visible match (zero NotFound, >1 MultipleResults); no silent arbitrary first; limit 2 internally, not caller-limit shortcut |
| Exists(filter) | Boolean, stop at first visible match; same predicate semantics |
| Count(filter) | Exact visible count, separate explicit budgeted operation; not page size or estimated count |
| Iterate(query, callback) | Candidate P0 bounded lifetime, backpressure/close on error, explicit read Tx if snapshot needed |
| Projection (selected fields), aggregates/grouping/distinct | P1 based on workload |
| Update/DeleteMany | Deferred; P0 explicit per-record CAS within Tx/Batch |
| Joins, cross-DB query, arbitrary SQL, group analytics engine | Out of scope P0; use app/domain services or future separately qualified features |

No automatic Count on every Find; page has Items, HasMore/NextCursor (lookahead limit+1) and optional safe diagnostics. Each query is bound to a single collection and the current Database/Namespace/Collection handle. No implicit cross-collection joins; app composes reads in one Tx if atomic snapshot needed. Namespace is not RBAC; application authorizes filters/sort fields before exposing query to end users.

### 21.3. Operator contract and priorities

| Category | Operators/candidates | Phase |
| --- | --- | --- |
| Equality | Eq, Ne, In, NotIn | P0 scalar |
| Comparison | Lt, Lte, Gt, Gte, Between (inclusive) | P0 ordered scalar |
| Logic | And, Or, Not | P0 |
| Presence | ExistsField, IsMissing, IsNull, IsNotNull | P0 |
| String | StartsWith, exact equality; Contains/EndsWith if explicit bounded scan | P0 limited |
| Array | ContainsElement, Any with correlated element filter; bounded json_each equivalent | P0 correctness candidate, no multikey acceleration |
| Array extended | All/None, length, complex nested array traversals | P1 based on use cases |
| Text search | FTS5 lexical search | P1 after qualification |
| Aggregates, regex, fuzzy, geo/IP range operators | Deferred by actual need |

Between inclusive; empty In -> false, empty NotIn -> true for present non-null comparable value; empty And/Or semantics explicit (true/false) with public invalid empty accidental/no-filter protection via explicit All()/List. Null comparisons use presence operators, not Eq(path,nil); incompatible operand types rejected, no implicit string-to-int/bool or int-to-float round trips. Type-specific operator matrix, string/BINARY and explicit collations per descriptor. Prefix/substring literal matching: escape wildcard/escape characters or use equivalent safe implementation, no automatic regex/LIKE user patterns. Validate exact case/collation; no promise prefix acceleration unless measured.

### 21.4. Missing / null / two-valued Boolean semantics

Proposed deterministic document semantics instead of leaking SQL three-valued logic: every public atomic predicate returns true/false. Eq/Ne/ordered comparisons apply only to present non-null compatible scalar values. Not(P) is logical complement on visible documents; Ne is not alias of Not(Eq) for absent/null fields. ExistsField includes explicit null; IsNull matches only explicit JSON null; IsMissing matches absent path (including absent ancestor); IsNotNull means present and non-null. Distinguish field presence from result Exists. Never confuse false, 0, empty string, empty array with null/missing. JSON extraction SQL NULL may be ambiguous; use json_type and guarded predicates as necessary; avoid coalescing types/values in a way that changes key semantics or defeats indexes. A compiler may use index-friendly SQL in positive contexts and explicitly totalize comparisons under NOT; verify equivalence with reference evaluator.

| State of field x | Eq(x,5) | Ne(x,5) | Not(Eq(x,5)) | ExistsField(x) | IsNull(x) | IsMissing(x) |
| --- | --- | --- | --- | --- | --- | --- |
| 5 | T | F | F | T | F | F |
| 7 | F | T | T | T | F | F |
| null | F | F | T | T | T | F |
| absent | F | F | T | F | F | T |

TTL/visibility is outside user Boolean AST: mandatory visibility AND (user filter), never negate visibility via Not/Or. Read time obtained from agreed clock policy once per operation/read Tx; exact clock rollback/security behavior deferred to TTL contract. Expired records excluded by Get/Find/FindOne/Exists/Count/Iterate and array result joins. Administrative diagnostics are separate, not a bypass in normal Query.

### 21.5. Arrays and nested document queries

Support registered nested scalar paths as P0. For scalar array membership and Any over object array, propose bounded correct evaluation using correlated SQLite json_each/EXISTS; not claiming accelerated array membership before P1 Multikey. Empty/null/missing array -> Any false, validate schema/path before traversal; wrong type is schema violation, not silent coercion. Any predicates evaluate within one element scope. Example:
```go
ioedb.Any("addresses", ioedb.And(
    ioedb.Eq("ip", "192.168.10.1"),
    ioedb.Eq("prefix", 24),
))
```
Both conditions must match same object. Multiple independent Any calls may match different objects. No implicit array flattening or Cartesian expansion; complex traversals deferred. Return unique documents not duplicated array rows. When P1 projections become available optimizer selection may accelerate same logical predicate, with reference equivalence tests; API semantics unchanged. Array scans explicit/budgeted; no mandatory P1 dependency for scalar P0.

### 21.6. Ordering, keyset pagination and cursor

Default OrderBy Record ID ascending (UUIDv7 canonical BLOB byte order, not commit order); all explicit sort append ID as deterministic tie-breaker unless already present. Sort only declared scalar/meta paths with supported comparison policy; array/object order unsupported P0. Proposed for optional sort fields: explicit Missing/Null bucket after present values by default, distinct ordering within bucket (null before missing), direction applies to present values; alternate policy may be deferred. Keyset support for optional/mixed direction requires correct lexicographic predicates with identical type, presence, collation, sort direction and tie-breaker; qualify plan. If not qualified, reject unsupported sort rather than silently produce invalid cursor. Do not use naive tuple comparison on mixed directions/NULL.

Cursor-based/keyset pagination primary:
```text
ORDER BY priority ASC, id ASC
last key = (100, "rule-002")
next = priority > 100 OR (priority = 100 AND id > "rule-002")
```
Simple homogeneous non-null tuple comparison may be compiled into SQLite row-value comparison, otherwise expanded conditions. Keyset cursor carries format version, Database/Collection identity, schema/index-query contract version, normalized filter/sort fingerprint, typed last sort tuple and ID (plus restore generation if applicable). Validate mismatch, tampering and decoded limits; local opaque cursor is not authorization/security token, base64 alone does not provide integrity or confidentiality. If crossing trust boundary, app signs/encrypts via approved mechanism or uses server-side opaque handle; avoid exposing sensitive sort keys. Default forward-only P0; reverse and bounded OFFSET optional P1. Page size limits configurable; do not confuse LIMIT with scanned rows. Lookahead limit+1, HasMore advisory under concurrent change.

Consistency: each page is a new bounded read snapshot, not repeatable multi-page snapshot. Concurrent inserts/deletes/sort updates and expiry can change membership, cause skips/repeats. Re-evaluate visibility under clock policy at each page. Explicit bounded ReadTx/iterator for snapshot when required; Tx/TTL interactions to be specified in later blocks. Do not keep SQLite read transactions open between web requests, due to WAL/long-lived-reader pressure. Cursor invalidated on relevant incompatible schema/query contract changes; restore semantics to be finalized.

### 21.7. Execution policies and resource budgets

Proposed policy modes: IndexedPreferred (default: validate and accept compatible declared indexed query shapes, allow tightly bounded list by primary key); explicit AllowScan with deadline and bounded admission. Index eligibility is not guarantee engine selects index; even index use may scan many keys. No hard claim about scanned-row counts unless verified instrumentation. LIMIT restricts returned rows, not query work. For large scans, sorting, Count, substring and array traversal require policy, deadlines/context cancellation and configured resource limits. A narrow table or bounded scan can be legitimate; no mandatory force-index hint. Validate predicate depth, total nodes, In list size, array traversal count, fields/sort keys, result row/byte budget, cursor length, connection occupancy; choose defaults after qualification. Statement cancellation/interrupt semantics with pinned ncruces must be tested including cleanup and next connection use. No background query that ignores caller cancellation. No automatic retries of semantically ambiguous operation.

Explain(query) returns safe diagnostics: eligible declared indexes, engine plan summary where available, query shape and reason for scan; no raw sensitive arguments, payload, tokens or secrets. SQLite EXPLAIN QUERY PLAN is debugging/qualification, output unstable; do not make parsing free-text plan a correctness/safety dependency. Optional version-pinned instrumentation/normalized plan adapter only after tests. Metrics duration, result count/bytes, timeouts, scan admission, failure class; low-cardinality labels, no raw query values. Prepared statement caching bounded and keyed by schema/shape; measure before adding.

### 21.8. Acceptance / qualification

- Reference evaluator vs compiled SQLite results (types, null/missing, nested paths, boolean truth tables incl NOT/OR, empty In, injection strings, wildcard literal, collation, TTL, invalid paths/operand).
- Native expression/compound/partial index plan and matched results for real workloads; EQP evidence only pinned versions. Indexed and scan result equivalence; no unbounded scans accidentally permitted.
- Any correlation, duplicate arrays, empty arrays and TTL; P1 multikey same result contract, independent gate.
- Pagination on repeated keys/mixed ASC DESC/null buckets, exact stable order with no gaps or duplicate results on immutable dataset; reject invalid/incompatible cursor, document concurrent mutations and TTL behavior.
- FindOne zero/one/multiple, Count vs actual, result cap failures, ctx deadline/cancel, statement/Rows finalization, read transaction/WAL impact; no leaked connections.
- Injection adversarial tests including field names/path/predicate/cursor, no interpolation of user values, no secret logs, no query bypass of visibility.
- Benchmarks 1k/10k/100k documents for indexed filters, combined sort/page, array scans, count and write contention; representative scope/thresholds defined in CORE-002/003 and QA-003, not Foundation; no measured performance asserted.

### 21.9. ADR register — решения владельца

| ADR | Decision | Status |
| --- | --- | --- |
| ADR-040 | Typed Collection Query Builder + immutable validated AST; no arbitrary SQL/ORM | ACCEPTED |
| ADR-041 | Shared schema/path/type/SQL expression compiler and parameter binding; SQLite planner | ACCEPTED |
| ADR-042 | Explicit operator matrix and two-valued predicate semantics, missing/null distinct | ACCEPTED |
| ADR-043 | Mandatory visibility/TTL outside user AST; one collection scope per query | ACCEPTED |
| ADR-044 | Nested scalar + bounded array membership/correlated Any; Multikey acceleration P1 | ACCEPTED |
| ADR-045 | Deterministic sorting and ID tie-breaker; forward keyset pagination primary | ACCEPTED |
| ADR-046 | Versioned validated cursor; per-page snapshot by default; bounded explicit ReadTx for snapshot | ACCEPTED |
| ADR-047 | Bounded query execution, explicit scan policy, cancellation and safe diagnostics | ACCEPTED |
| ADR-048 | Typed Get/Find/FindFirst/FindOne/Exists/Count and bounded Iterate; no implicit count/bulk mutation | ACCEPTED |
| ADR-049 | Projection/aggregate/advanced search P1 by use case; no cross-DB joins/custom optimizer v0.1 | ACCEPTED |

References: [SQLite row values](https://www.sqlite.org/rowvalue.html), [SELECT / ORDER BY](https://www.sqlite.org/lang_select.html), [SQLite JSON functions](https://www.sqlite.org/json1.html), [EXPLAIN QUERY PLAN](https://www.sqlite.org/eqp.html), [expression indexes](https://www.sqlite.org/expridx.html). Behavior verified against pinned ncruces in future qualification.

Next: Transactions / Concurrency / CAS / Batch (раздел 22).

## 22. Transactions / Concurrency / CAS / Batch — архитектурное решение

Дата: 2026-12-31. Статус: ACCEPTED — владелец явно утвердил все ADR-050–059. Детали API, лимиты и физический формат подлежат квалификации. Не разрешение на реализацию/PoC/спринты. Основные инварианты из ADR-011–023, ADR-031–039 и ADR-040–049 сохраняются: SQLite — единственный authoritative engine; одна транзакция охватывает несколько коллекций/namespace одной Database; CAS и native unique constraints; mutation/metadata/index projection atomically. Не обещать транзакции между независимыми Database, внешними системами или RAM cache.

### 22.1. Один writer, несколько readers

```text
Go goroutines
  reads -> bounded read pool -> independent read snapshots
  writes -> bounded, context-aware writer admission
      -> one active write Tx, dedicated/pinned logical connection
      -> SQLite WAL + native constraints
  TTL cleanup / migration / maintenance -> same admission (bounded chunks/gates)
```

- Baseline qualification: persistent WAL with synchronous=FULL on correctly behaving local filesystem/storage, connection-scoped PRAGMAs verified on every appropriate connection, foreign_keys=ON when used, read_uncommitted=OFF. Separate logical pools/roles with bounded concurrency, one active writer per Database plus limited reader connections. No global process-wide writer mutex across independent Database.
- P0 one owning process/one writable Database handle per physical database, explicit detection/protection against accidental duplicate owners/aliases (including symlinks, path variations; ADR-147–148: stable managed-directory owner.lock flock and process-local physical identity registry). External raw writes/multiprocess writable access unsupported in P0. Read-only inspection only under explicitly safe documented procedure. SQLite locks remain authoritative; admission is not a replacement for them.
- No async accepted-as-durable queue. Caller waits for commit result, admission supplies backpressure; FIFO-style fairness as policy candidate, not hard order guarantee; no unbounded goroutine/queue, context cancel while waiting must not enter callback after rejection. Pending/active/closing state, bounded admission capacity and wait limits; queue-full/timeout classified. Default capacity/read pool size set after Edge/server benchmark.
- TTL/maintenance batches release writer between chunks; no unbounded background transaction or default priority inversion/starvation. Migrations use exclusive managed lifecycle and cannot interleave incompatible schema operations. Checkpoint policy defined separately; long read transactions can pin WAL.
- BEGIN IMMEDIATE-equivalent for planned writes (verify ncruces/database/sql behavior on pinned version, do not mix pooled calls and manual transaction SQL). ReadTx uses read-only connection/semantic guard; no escalation read -> write; attempting write fails. A write Tx can read and write on same pinned connection, sees own changes. SQLite WAL snapshots hide uncommitted changes from independent readers; new reads after confirmed commit see committed data absent later changes.

### 22.2. Transaction API and lifecycle

P0 callback-based transaction, automatic commit on successful callback + all guards, rollback on failure or panic. Conceptual API:
```go
err := db.WriteTx(ctx, func(tx *ioedb.WriteTx) error {
    // Bind typed collections to this transaction; generic top-level function.
    rulesTx, err := ioedb.Bind(tx, rules)
    if err != nil { return err }
    routesTx, err := ioedb.Bind(tx, routes)
    if err != nil { return err }

    old, err := rulesTx.Get(ctx, "rule-001")
    if err != nil { return err }
    old.Value.Enabled = false
    if _, err := rulesTx.Update(ctx, old.ID, old.Revision, old.Value); err != nil {
        return err
    }
    return routesTx.Delete(ctx, routeID, expectedRouteRevision)
})
```

- ReadTx/WriteTx distinct capabilities; typed collection transaction view bound by Database identity, no foreign handles. Callback gets transaction-scoped context/handle; all queries, metadata/index changes and constraints use same pinned SQL Tx. No public raw sql.DB/Tx; single-record calls outside explicit Tx internally use same managed mutation pipeline.
- Callback invoked once after successful acquisition. No automatic replay of callback. Do not call ordinary db/collection methods for same DB from inside Tx; use bound views. Do not open nested WriteTx/ReadTx or use Tx from parallel goroutines. Fail fast for detectable reentry/mismatched context; no promise of goroutine-local detection, deadline safeguards and documented discipline. No premature handle escape, use after closure fails. Bound Tx lifetime includes all cursors/rows; release even on errors/panic. Panic rollback then propagate panic according to Go convention, log safe diagnostics.
- Unexpected engine/validation/mutation errors poison WriteTx (first failure retained); even if callback ignores mutation error and returns nil, commit forbidden. Expected read NotFound/Exists false may be handled without poisoning; other recoverable cases explicitly documented. No partial commit. Context cancellation before commit start => rollback/no new commit; while commit is in flight use actual driver outcome (known success must not be reported canceled/failed). Context + deadlines are cooperative, arbitrary Go callback cannot forcibly stop; no external I/O, sleep or unbounded processing in callback. Cleanup via bounded internal context, discard/quarantine connection if state unsafe.
- Read snapshots established by first SQLite read, not merely creation of Go handle; capture a single visibility reference time at transaction/snapshot establishment as candidate for stable read semantics. Within WriteTx capture visibility reference and recheck time-sensitive guard when necessary; exact TTL semantics/security clock rollback/consume at commit in next block. Snapshot is not authorization freshness guarantee; security-sensitive services need current policy checks.
- No public manual Begin/Commit/Rollback, nested Tx/Savepoint in P0; P1 if clear use case. Inner savepoint release not durable commit. No cross-database or external system transaction, no callback side effects; use app reconciliation/transactional outbox where required.

### 22.3. Commit outcome and durability

| Outcome | Meaning / caller contract |
| --- | --- |
| Committed | Driver confirms commit under qualified durability policy; only now publish result/revision/notifications |
| RolledBack / NotApplied | Verified no mutation committed (including rejected before transaction); safe to decide retry based on business semantics |
| UnknownCommitOutcome | Cannot prove committed vs rolled back; never auto-replay; reconcile/read-back using caller-known stable IDs, operation marker or application idempotency |
| Conflict | CAS/unique/invariant rejection; transaction rolled back confirmed, reload and intentional retry where appropriate |
| Unavailable/Corruption | Health state, controlled fail-closed; do not silently reset/fallback |

- On error after COMMIT begins do not assume all errors imply rollback: classify using verified SQLite extended codes, tx state and ncruces API behavior, not arbitrary strings. If COMMIT busy leaves engine transaction active, safe retry of the same COMMIT only if exact state and deadline verified; never rerun body. If cleanup/rollback unconfirmed, close/discard unsafe connection, degrade/block mutation admission when uncertainty/IO/corruption warrants. Return known success even if cancellation arrives after commit; distinguish no effect vs unknown. Crash between commit and caller receipt can leave durable change even without acknowledgement. No guarantee that unacknowledged writes are absent.
- Persistent baseline WAL + synchronous=FULL; commit durable only subject to filesystem/OS/hardware honoring flush. NORMAL would weaken across-power-loss durability and requires separately named opt-in profile, not silently enabled. Checkpoint is not commit acknowledgement; committed WAL content is part of DB. Backup/recovery later. No automatic default write-behind/async success.
- Write event published only after confirmed commit; local Watch non-durable, may be missed after crash. Transactional outbox application-specific; no exactly-once external side effects. Provisional results/tokens inside callback must not escape as committed; API may return typed committed result outside closure through carefully designed generic helper.

### 22.4. CAS and revision token

- All normal Update/Replace/Delete of an existing document require expected opaque Revision. Insert is create-only, unique ID checked in SQLite. Upsert only explicitly guarded (ExpectedAbsent or ExpectedRevision), no blind overwrite by default.
- Compare revision and mutate under one Tx/one conditional SQL; new token generated on every successful mutation, including TTL change (no token reuse). Example conceptual:
```sql
UPDATE c_example
SET payload = ?, revision_token = ?, updated_at = ?
WHERE id = ? AND revision_token = ?
  AND (expires_at IS NULL OR expires_at > ?);
```
0 affected rows classified NotFound/Expired vs Conflict using same transaction and policy; do not leak nonexistent/expired payload. Unique constraint failure -> conflict with safe details. Mutations never use unconditional update on unknown stale read.
- Token candidate: cryptographically random opaque 128-bit-or-wider per mutation (bounded collision risk; no claim absolute collision impossibility), optionally storage incarnation/counter and restore-generation binding. Alternative monotonic generation allocator with non-reuse and incarnation; exact physical model qualify. Plain per-record integer restarted on recreate is unacceptable (ABA). Do not expose aborted provisional token as committed; prevent stale tokens matching after delete/reinsert/TTL reuse or supported restore (restore-generation design in recovery block). Separate storage revision from schema version and domain revision. No timestamp-based CAS.
- Read-modify-write inside WriteTx protects cross-record invariants from concurrent writers; if record was obtained before Tx, expected CAS still required. Multiple records in Tx use per-record guards; no lost updates, no partial success. If mutation touches one record multiple times in one Tx, use current provisional revision internally, only commit result authoritative.
- Optional application idempotency record with unique operation ID and payload digest can be written atomically along with app records for reconciliation. Built-in durable receipt/idempotency service postponed unless clear need; generated ID alone unavailable to caller after ambiguous return, so use caller-supplied ID or app marker for critical retry-sensitive operations. CAS is not exactly-once/idempotency by itself. After UnknownCommitOutcome, no blind retry or assuming compare conflict proves this operation committed.

### 22.5. Mutation and Batch API

| Operation | Semantics |
| --- | --- |
| Insert | Create-only, existing visible duplicate -> conflict; expired ID reuse governed by TTL policy |
| Replace / Update | Replace typed payload, require expected Revision; preserve expiry unless explicitly modified |
| Delete | Require expected Revision; no implicit missing-as-success, explicit idempotent variant later if needed |
| ConditionalUpsert | Explicit ExpectedAbsent / ExpectedRevision; no last-write-wins default |
| Batch | Ordered bounded set of mutations in one WriteTx; all or none |
| Bulk import / maintenance | Dedicated explicitly authorized protocol with limits/atomicity contract |

P0 Batch Builder candidate: immutable/prepared ordered operation set across collections of same Database using type-safe generic constructors, optional homogeneous InsertMany/UpdateMany helpers. Validate sizes, schema, target handles before admission; recheck guards and uniqueness inside Tx. Do not execute arbitrary SQL or split an atomic batch silently. Simplify P0 by rejecting ambiguous duplicate targets in declarative Batch unless explicit supported semantics; sequential operations with provisional revisions available through WriteTx. Batch result only after confirmed commit (ordered per-op results; failure reports operation ordinal and safe reason, no successful subset). Best-effort/non-atomic chunking separate explicit future mode with resumability/partial status, not default Batch. Require configured max operations, payload bytes, write duration, index expansion, WAL/space budgets. Dynamic SQL bind limits verified on pinned driver; internal statement chunking may still be one Tx if bounded. For large imports define separate migration/import policy; no unlimited write lock.

Example:
```go
batch := ioedb.NewBatch().
    Add(ioedb.InsertOp(routes, routeID, route)).
    Add(ioedb.UpdateOp(rules, ruleID, expectedRevision, rule)).
    Add(ioedb.DeleteOp(leases, leaseID, expectedLeaseRevision))
result, err := db.ApplyBatch(ctx, batch)
```
API illustrative, no final signatures. No automatic combining concurrent independent write requests for throughput in P0; grouped commit only when application explicitly submits atomic Batch or separate future qualified accepted/durable split.

### 22.6. State, errors, lifecycle and resource budgets

- Database Open -> Closing -> Closed; optional Degraded/ReadOnly/Unavailable health states (state machine later). Close rejects new work, cancels or drains admitted operations according to explicit policy, bounds wait, never reports rollback for committed operation. A pending callback that ignores context cannot be killed by library; report shutdown timeout and prevent unsafe connection reuse. Do not force-close underneath active Tx without qualified behavior.
- Error taxonomy candidate: TxClosed, WrongDatabase, ReadOnlyTx, NestedTx, WriteQueueFull, WriteQueueTimeout, Conflict, UniqueConflict, ValidationFailed, CanceledBeforeCommit, UnknownCommitOutcome, StorageFull, StorageIO, Corruption, Unavailable. Original SQLite extended error wrapped, safe metadata only; map to go-ioerrors after contract verification. Distinguish business conflict vs transient busy vs unknown commit. No retry loop on integrity/ENOSPC.
- Metrics: queue depth/wait, write/read Tx durations, commit latency/outcome, rollback cause category, busy, cancellation, CAS conflicts, batch size, reader occupancy, WAL/checkpoint pressure. Avoid payload/index keys/secret labels. Expose read/write health and structured diagnostics. No hard performance numbers without benchmarks.
- Budgets: max active readers, pending writers, max queue wait, max Tx duration, query/page limits, max batch operations/bytes, maintenance chunk/time budget, max WAL pressure; defaults determined by profiles. Prefer bounded caller admission and no custom scheduler until evidence. No guarantee of instantaneous cancellation while OS/driver/user callback blocks.

### 22.7. Qualification / proposed acceptance

- Conformance: concurrent ReadTx snapshots, no dirty read, own writes visible in WriteTx, cross-collection/namespace atomic commit and rollback; reject cross-Database/nested/read escalation, stale/closed handles, duplicate owner and path aliases.
- CAS: N simultaneous expected-revision updates exactly one successful commit, update/delete races, ABA delete/recreate, expiration reuse, provisional token rollback, restore epoch; no blind overwrite or unique race. Verify semantic zero-row classification.
- Batch: all-or-nothing on mid-operation validation/unique/CAS/IO errors, ignored error poison, callback error/panic, context cancel in queue/Tx/commit phases, no leaked connection or partial publish. Benchmark batch of 1/10/100 operations and separate vs batched commits with identical durability.
- Crash/fault: process kill before/during/after commit and before acknowledgement, ENOSPC, IOERR, rollback failure, ambiguous commit/receipt; classify known/unknown outcomes and verify authoritative post-reopen state. Actual power-loss test separate from process kill. FULL/TX config on every connection. Verify WATCH publication only after commit and no external replay.
- Resource: queue saturation and cancellation, fairness/starvation, foreground vs TTL maintenance, reader pool and long-reader/WAL pressure, shutdown with blocked callback, restart after errors. Measure median/p95/p99 wait/commit, throughput, RSS, WAL growth; bounded foundation checks only in FDN; full budgets/profiles in CORE-003 and QA-003 before production gate. No test yet executed.

### 22.8. ADR register — решения владельца

| ADR | Decision | Status |
| --- | --- | --- |
| ADR-050 | WAL baseline with single active writer per Database, bounded concurrent readers and explicit P0 owner contract | ACCEPTED |
| ADR-051 | Context-aware bounded writer admission and backpressure; shared maintenance admission | ACCEPTED |
| ADR-052 | ReadTx/WriteTx callback API; same pinned connection, transaction-bound collections, no nested/escalation P0 | ACCEPTED |
| ADR-053 | Atomic multi-collection/namespace mutations in one DB; rollback on failure/panic and poisoned Tx | ACCEPTED |
| ADR-054 | Durable acknowledgement after confirmed commit; explicit known rollback vs unknown outcome, no callback replay | ACCEPTED |
| ADR-055 | Mandatory guarded mutation (CAS / expected absence); opaque non-reused Revision, ABA/restore protection | ACCEPTED |
| ADR-056 | Atomic ordered bounded Batch; separate explicit non-atomic/import semantics | ACCEPTED |
| ADR-057 | Snapshot isolation and bounded read lifetime; no implicit long-lived snapshot cursor; TTL reference policy detailed next | ACCEPTED |
| ADR-058 | Explicit lifecycle/cancellation/error mapping and resource/health metrics | ACCEPTED |
| ADR-059 | After-commit notifications only, no exactly-once external effect; optional application idempotency/outbox | ACCEPTED |

References: [SQLite isolation](https://www.sqlite.org/isolation.html), [transactions](https://www.sqlite.org/lang_transaction.html), [WAL](https://www.sqlite.org/wal.html), [synchronous pragma](https://www.sqlite.org/pragma.html#pragma_synchronous), [savepoints](https://www.sqlite.org/lang_savepoint.html). Verify driver transaction/error/cancellation semantics on pinned ncruces during qualification.

Next: TTL / Expiration / Cleanup (раздел 23).

## 23. TTL / Expiration / Cleanup — архитектурное решение

Дата: 2026-12-31. Статус: ACCEPTED — владелец явно утвердил все ADR-060–069. Детали API, лимиты и физический формат подлежат квалификации. Не разрешение на реализацию, PoC или спринты. Основа: accepted ADR-021, ADR-031/035, ADR-043/046, ADR-050–059. SQLite остаётся единственным authoritative источником; никакой второй TTL-базы или обязательного RAM registry. TTL управляет видимостью и физическим освобождением записи, не внешним бизнес-ресурсом.

### 23.1. Модель: logical expiry != physical cleanup

Каждая Record может иметь абсолютный ExpiresAt в системных SQL-метаданных (не в payload). NULL означает постоянную запись. Предлагаемый storage contract: nullable signed INTEGER Unix milliseconds UTC; Go time.Time в API, канонизация до ms единообразна; точные границы/overflow, fractional precision и минимальный TTL квалифицировать. Для conversion с большей точностью не округлять expiry вперёд без явной политики; относительные TTL с суб-ms точностью/недопустимым диапазоном отклонять либо явно нормализовать до согласованного формата. No zero-time sentinel, negative/nonpositive relative TTL or already-expired normal insert rejected; never interpret TTL=0 silently as no expiry.

Visibility at reference t: visible iff expires_at IS NULL OR expires_at > t; expired iff expires_at IS NOT NULL AND expires_at <= t. Expired logically NotFound в обычном API, независимо от background worker; no resurrection via normal Update/Touch, no implicit reset expiry on read/restart.

```text
ACTIVE -> logical expiry at deadline -> EXPIRED (invisible, physically present)
  -> indexed bounded cleanup transaction -> REMOVED
```

Record Revision changes on accepted expiry mutation(s), not automatically at elapsed deadline (no mandatory write at expiration). Cleanup removes physical row + all derived index structures atomically; native B-tree maintained by SQLite; P1 Multikey projection same Tx. Logical removal not cryptographic erase; WAL/free pages/SSD/backup may retain previous bytes.

### 23.2. Collection policy and write API

Policy declared via separate Schema Builder / Collection descriptor, persisted and versioned:
- Optional (default): persistent and expiring records allowed; DefaultTTL optionally set on create.
- Required: every record must have expiry; cannot override with NoExpiry; registration/migration validates existing data.
- Disabled (optional policy): reject setting expiry in this collection; no reinterpretation of existing expired records.
- DefaultTTL applies only on insert/new incarnation at admission/actual write, not Update, read, startup or schema change. Explicit WithTTL(duration), WithExpiresAt(absolute), WithNoExpiry() (if policy allows), mutually exclusive; absent option uses default or persistent. Already expired input rejected on normal write, except explicit controlled import/migration with distinct contract. No silent clamp on max TTL; reject invalid.
- Optional MinTTL/MaxTTL and MaxLifetime (hard limit from creation) only explicit policy; application defines security semantics; limits based on current reference time and checked absolute deadline. Existing records unaffected by changes to DefaultTTL unless explicit migration; tightening policy preflight.
- Update/Replace normal preserves expiry. Explicit expiry changes use CAS and visibility guard; Touch(ID, expectedRevision, TTL) sets new absolute deadline from current effective time; SetExpiry(ID, expectedRevision, date), ClearExpiry(ID, expectedRevision) provided only if policy permits. Later ExtendBy may be distinct (from existing expiry); no overloaded ambiguous meaning. Every successful expiry mutation changes storage Revision & UpdatedAt, no change to CreatedAt.
- No implicit sliding-on-read in P0: Get/Find are read-only and do not contend for writer. Sliding session lifetime implemented by explicit Touch on app-approved activity, optional throttled touch/automatic sliding P1 after real workload; hard max lifetime and revocation policy remain explicit.

Illustrative API:
```go
rec, err := sessions.Insert(ctx, session, ioedb.WithTTL(30*time.Minute))
rec, err = sessions.Touch(ctx, rec.ID, rec.Revision, 30*time.Minute)
rec, err = sessions.SetExpiry(ctx, rec.ID, rec.Revision, deadline)
// ClearExpiry only for Optional policy.
```
Names, signatures and options not approved API.

### 23.3. TTL visibility, snapshots and temporal write guards

Mandatory predicate injected outside user AST into Get/Find/FindOne/Exists/Count/Iterate and all normal reads, including array projection queries. No direct IncludeExpired switch in normal query API. Explicit maintenance/admin diagnostic API may count or inspect expired rows with safe output, no ordinary mutation of expired document.

Ordinary live reads use one effective time captured at operation/snapshot establishment, consistent for all predicates and result count. Explicit bounded ReadTx may offer point-in-time state + expiry reference; historical visibility does not imply current validity (record can expire while snapshot is open). For strict security collection reject historical-expiry snapshot mode in normal auth path, use fresh/time-checked operation and application revalidate at actual use; no guarantee validity after result is returned. Per-page live pagination re-evaluates time, never extends expiry by cursor.

Writes calculate relative deadline after writer admission, not when entering queue. Normal updates, Touch, CAS, Delete/Consume of existing live docs re-read/check expiry with effective time inside write Tx, not just stale preflight snapshot; pre-commit guard candidate for time-sensitive operations and new deadline (must stay valid at validation/guard point) when relevant. Do not promise actual disk commit occurs before deadline: check has explicit linearization/eligibility point within Tx, slow sync can finish later; app must recheck current time before external security effect. Known rollback vs ambiguous commit per ADR-054. If time uncertainty prevents recheck, fail closed. Batch uses same admission and guarded time policy; no artificial extending life due to queue wait or retry.

### 23.4. Clock model, restart and fail-closed

Wall clock UTC needed for elapsed downtime. Go monotonic time only process-local and not serialized, and platform suspend behavior can vary. Proposed injectable Clock abstraction for deterministic tests and platform integrations: wall UTC, elapsed/monotonic observations, optional trusted/ready/uncertain state and measured skew. Not a new NTP service or guaranteed time attestation.

- P0 general baseline: stable effective nondecreasing expiry reference within running process (trusted wall anchor + monotonic elapsed/sanity checks; do not blindly allow backward jump to revive expired records; qualify suspend/resume and forward jump). On suspected large forward/backward discontinuity classify ClockUncertain; avoid destructive cleanup based on untrusted forward jump, suspend expiry-sensitive mutations as appropriate until operator/time source resolves. Thresholds, time-source signal, recovery/reauthorization policy are explicit config and qualification, not arbitrary trust in wall time.
- Persistent time floor/watermark candidate in catalog, atomically captured on durable progress/cleanup and periodically bounded; detects some rollback after reboot. Cannot prove last read-time expiration observed before abrupt crash without persisted evidence; watermark alone cannot establish trustworthy real time after reboot. Do not claim universal no-resurrection with arbitrary wrong clock or VM rollback. Avoid fsync each read by default.
- Strict time policy for security-sensitive TTL (OIDC session, one-time challenge, temporary credentials): require app/OS trusted time readiness and continuity appropriate to deployment; deny expiry-sensitive reads, Touch/Consume/reuse/cleanup while clock trust unresolved. Persist safe floor where useful; if trust/continuity cannot be re-established after reboot/restore, fail closed, invalidate security epoch/session via application policy or require operator approval. Do not silently downgrade strict policy. Time trust signals cannot mathematically guarantee real current time; document assumptions and qualify actual target. No unsupported promises against rollback of both DB and clocks.
- On restart, no recomputation/reset of TTL from original duration. Expiry is absolute deadline; once trustworthy time is available, all past-deadline rows invisible immediately even before cleanup. Restore uses same stored deadline, never restores remaining duration as new TTL; revocation/restore-generation security requirements belong to Backup & Recovery and application. On suspicion of clock shift, use health/degraded status not silent deletion or resurrection.
- Clock independently injected for tests: fixed, forward/backward drift, suspend/downtime, uncertain transition; monotonic source for worker scheduling and deadlines where appropriate. No dependency on periodic worker to establish logical visibility.

### 23.5. TTL Worker and cleanup

- Single worker/scheduler per Database (no goroutine/timer per document); schedule configurable periodic bounded cleanup; wake on startup once time policy ready, optional wake hint when earlier deadline inserted. Time budget, batch size, max idle interval, fairness across TTL-enabled collections, writer admission shared with foreground. Frequency only determines physical lag, not logical expiry. No busy loop, no automatic VACUUM on every deletion.
- System index candidate `(expires_at, id) WHERE expires_at IS NOT NULL` per TTL-enabled collection. Scan due keys in deterministic order, LIMIT; acquire WriteTx in bounded admission, reselect/recheck exact expiry + Revision or equivalent guard at trusted current time within Tx. Select and delete inside same writer Tx preferred. Never delete using stale candidates without condition recheck.
- Select candidate IDs with ordered indexed SELECT LIMIT, then conditional DELETE by ID/revision/expiry in same Tx; do not depend on DELETE ORDER BY LIMIT optional SQLite compile feature. Native indexes updated transactionally; P1 sidecars in same Tx. On partial failure entire batch rollback; release writer between chunks. Unknown outcome reconcile; don't report count as committed if not known. Avoid holding writer over sleep/network/external callbacks.
- Explicit CleanupExpired(ctx, policy) maintenance API uses same admission/clock/limits. Return safe stats scanned/eligible/deleted only if measurable/confirmed, duration, remaining backlog indicator, error/unknown; not expose raw sensitive data. Health: oldest expired backlog age, known deleted count, work execution latency, writer queue waits, last success, time trust; no high-cardinality payload keys.
- After confirmed physical deletion, optional local Watch reason Expired (not a durable event or exact deadline notification); no event merely because time crossed deadline unless separately scheduled business mechanism. Sidecar/Watch/TTL all preserve CAS/Tx invariants. External resource reconciliation (firewall rule withdrawal, revocation) owned by app, with its own scheduling/outbox if needed.

### 23.6. Expired unique-value reuse

Native unique index may still contain logically expired rows. Proposed P0 transactional reuse:
1. During guarded create (or eligible unique-changing update), evaluate target primary ID and all affected declared unique constraints/partial-index membership with same canonical typed expressions, collation, presence policy. Existing live conflicting row -> conflict, never remove it.
2. If conflicting rows are truly expired according to trusted effective time, select bounded exact conflicts and recheck in same WriteTx. Only remove matching expired rows (no broad cleanup).
3. Physically delete expired rows + projections; insert new record or apply guarded update with fresh Revision/incarnation.
4. Native UNIQUE constraint remains final invariant. If any validation/other unique conflict/IO/commit failure occurs, rollback entire operation where known; no partial deletion. If clock uncertain, conflict set ambiguous, or preflight budget exceeded, fail safely; no blind delete or stealing value. Unknown commit handled per transaction contract.
5. New incarnation has new CreatedAt and non-reused Revision. No resurrection of prior expired payload, no extension via stale CAS; separate explicit recovery/import protocol. Partial membership, nullable/sparse and multiple constraints qualified. Algorithm exactness and performance in Core/QA; secure uniqueness may have app policy reserving identifier beyond TTL (e.g. do not reuse token IDs), database must not substitute for revocation policy.

No clock-dependent partial index WHERE expires_at > now(); expiry checked in read/write predicate, physical membership static until mutation/cleanup.

### 23.7. Atomic one-time consumption

P0 candidate first-class Consume(ID, expectedRevision) for one-time records (OIDC code, nonce, OTP challenge reference, temp task): validate app/domain conditions and TTL under one WriteTx; conditional delete/mark consumed according to explicit API (default delete; persistent audit/receipt separate app record); return consumed Record only after known commit. Can read expected revision and consume in same WriteTx for convenience. N concurrent callers -> at most one committed consume for same incarnation. If deadline passed at guard, fail; if late commit after eligibility check, external security operation must validate its own deadline. Never return payload as success on UnknownCommitOutcome or failed rollback. No built-in exactly-once token issuance/external effect; persist durable app receipt/outbox atomically when requirement needs reconciliation. Token secret handling/hash/revocation remains ioKleis policy, not generic TTL. Prevent repeated use after normal restart; restore older backup requires application epoch/revocation handling, not guarantee from deletion alone.

```go
consumed, err := codes.Consume(ctx, codeID, expectedRevision)
// Use only if confirmed; app validates token semantics/current time separately.
```

### 23.8. Qualification

- Boundary tests at before/at/after deadline, NULL, zero/negative duration, overflow and ms precision. DefaultTTL and explicit options, policy modes, no implicit touch, preserve expiry/CAS revision, schema policy migration/reopen.
- Get/Find/Count/Exists/Iterate/nested/array/Not OR cannot bypass expiry, snapshot and page clock semantics, strict historical read rejection. Relative deadline measured after queue, write time checks, no stale renewal/delete; rollback/unknown commit behavior.
- Deterministic fake clock + real boot/suspend/NTP profiles: forward/backward jump, reboot with elapsed downtime, absent time readiness, persisted floor rollback, uncertain clock -> fail closed and no destructive cleanup, restored DB cannot silently renew. Do not accept impossible universal rollback guarantee; explicit assumption/evidence on target platform.
- Cleanup ordered index selection, no full scan at workload, multiple batches/fairness, live record protected against stale candidates, failed batch rollback, crash/ENOSPC, queue pressure, P1 multikey derived tables, watch only after confirmed change.
- Reuse of expired ID/unique/compound/partial/sparse keys, multiple conflicts (live + expired), rollback leaves old state, concurrent recreation and stale tokens denied; no broad deletion.
- Consume concurrency/restart at-most-once per incarnation, expiry race, failed commit/unknown acknowledgement, receipt/reconciliation scenarios; backup rollback threat tested separately.
- Benchmark 1k/10k/100k docs, mixed permanent/TTL, churn, expiry backlog, batch sizes and writer contention, WAL IO/space/RSS; define budgets in CORE-004/QA. No performance/evidence asserted before measurement.

### 23.9. ADR register — решения владельца

| ADR | Decision | Status |
| --- | --- | --- |
| ADR-060 | Absolute nullable per-record ExpiresAt; logical expiration independent of physical cleanup | ACCEPTED |
| ADR-061 | Collection TTL policy and explicit insert-time default/override, never renew on restart | ACCEPTED |
| ADR-062 | CAS-protected Touch/Set/Clear expiry, preserve expiry on Update; no implicit sliding reads P0 | ACCEPTED |
| ADR-063 | Central TTL visibility guard on all ordinary queries and explicit snapshot/write time contract | ACCEPTED |
| ADR-064 | Injectable clock, in-process nondecreasing reference, restart floor candidate, strict fail-closed time policy and no false guarantees | ACCEPTED |
| ADR-065 | Single bounded indexed TTL worker per Database and explicit cleanup API sharing writer admission | ACCEPTED |
| ADR-066 | Transactional expired ID/unique reuse with native constraints and safe conflict fallback | ACCEPTED |
| ADR-067 | Atomic CAS/TTL-protected Consume with confirmed commit result; no exactly-once external side effects | ACCEPTED |
| ADR-068 | Cleanup metadata/metrics/after-commit notification; TTL not external revocation/audit/secure erase | ACCEPTED |
| ADR-069 | Explicit TTL qualification (clock, restart, concurrency, crash, restore, resources); no async sliding P0 | ACCEPTED |

References: [Go time and monotonic clocks](https://pkg.go.dev/time), [SQLite partial indexes](https://www.sqlite.org/partialindex.html), [SQLite DELETE](https://www.sqlite.org/lang_delete.html), [SQLite transactions](https://www.sqlite.org/lang_transaction.html). pinned ncruces behavior and real clock/storage assumptions must be qualified.

Next: RAM / Disk / Page Cache / WAL / Checkpoint / Maintenance (раздел 24, ACCEPTED).

## 24. RAM / Disk / Page Cache / WAL / Checkpoint / Maintenance — согласованная архитектура

Дата: 2026-12-31. Статус: ACCEPTED — владелец явно утвердил все ADR-070–079; RAM-only закреплён как отдельный P1-этап. Численные профили и детали API остаются кандидатами до квалификации. Не разрешение на реализацию, PoC или спринты. Основа: ADR-002–004, ADR-011, ADR-013–014, ADR-047, ADR-050–059, ADR-060–069. Цель — predictable bounded-resource embedded DB для Edge и Server без собственного storage engine, без обязательной RAM-copy всех документов, без ослабления durability ради производительности.

### 24.1. Storage modes and durability separate from resource profiles

| Mode / policy | Contract | Phase |
| --- | --- | --- |
| Persistent + Durable | Local SQLite file, WAL, synchronous=FULL, confirmed durable commit subject to qualified storage/fsync | P0 default |
| Persistent + relaxed durability | WAL/NORMAL candidate; acknowledged commits may be lost after OS/power crash; never used silently | Future opt-in P1 qualification |
| Volatile / RAM-only | SQLite in-memory, MEMORY journal, ACID while process alive, all data lost on close/crash/reboot; no durable acknowledgement | P1 optional |
| Deferred persistent | Accepted vs durable explicit distinct contract, separate bounded loss policy | Deferred until proven need |
| Rebuildable application cache | Separate application-owned optional cache, not authoritative | Outside mandatory Core |

Resource profile (Edge/Balanced/Server/Custom) does not change durability flags or TTL/security semantics. No silent auto-switch from file to RAM, FULL to NORMAL, memory to disk on resource pressure, or database reset. OFF/MEMORY journal for persistent critical file not supported. No mandatory whole DB warm-up / second in-memory index; memory scales with active workload/cache, not only file size (verify).

One independent persistent Database = private stable managed directory with one main database.edb, standard -wal/-shm sidecars and permanent owner.lock, controlled temp and backup artifacts per ADR-147; local qualified filesystem with correct locks and flush, no network FS or sync-folder assumptions. Database identity, format and configuration validation on Create/Open; no silent PRAGMA failure. Page size candidate 4096 bytes on create, evaluate alternatives 4096/8192 etc. Page size not adjustable hot in WAL, format migration explicit; no change without owner/space/backup preflight.

### 24.2. Memory accounting and limits

```text
Go process:
  application data / goroutines / runtime heap
  ioedb schema cache + query AST / encoded-decode buffers / results
  ncruces SQLite connection(s), private page caches, statements, temp sorter,
  tx dirty pages and WAL-index mappings
OS:
  filesystem page cache (DB/WAL/temp), reclaimable under pressure where possible
  possible swap / kernel accounting / cgroup resource charge
Disk:
  SQLite DB + WAL + SHM + temp + backup/maintenance workspace
```

- Distinguish Go heap, RSS/PSS, anonymous/file-backed memory, VIRT/mmap, OS page cache and cgroup memory.current/peak/stat. Do not sum overlapping metrics or equate RSS to entire machine charge. ncruces CGO-free does not imply all allocations visible in Go heap; measure actual driver implementation/version. Cache_size target not an absolute memory cap, pinned/dirty pages, result objects, sort/index builds, WAL mappings, memory DB and application heap may exceed it.
- SQLite page cache per connection / database file: size in KiB via negative PRAGMA cache_size (suggested pages, actual allocation on demand). Each reader, writer and any separate maintenance/backup connection budgeted. No assumption one cache for whole DB, no shared cache persistent baseline. Keep pool bounded and reuse connections; configure and verify on new/recreated connections. Do not eagerly load entire database. No application-level document cache P0; optional reconstructible cache only with measured hit ratio and invalidation/TTL contract later.
- Advisory per-DB ResourceBudget + admission controls: max readers/pending writers, cache target per role, max document size/depth, batch ops/bytes, query AST/IN/page/result bytes, max read/write Tx lifetime, temp/maintenance budget. Hard limits only where implementation can enforce; no promise max RSS, max dirty pages or instantaneous cancellation. Avoid decoding entire result sets or batch (beyond explicit bounded result), streaming/iterator with lifetime and byte accounting.
- Go GOMEMLIMIT is runtime-wide soft limit and excludes some memory; library must not change GOMEMLIMIT, GOGC, runtime/debug.SetMemoryLimit or SQLite global heap limits / global config implicitly. App/operator sets process/cgroup budget including all DBs; cgroup limits may trigger OOM, not graceful application memory limit. Optional resource monitor external or pluggable; not mandatory procfs/cgroup dependency on non-supported OS. Release reusable caches/idle connections only by policy; no periodic forced GC/drop OS caches. Budget pressure returns structured resource error/admission throttling, no hidden durability downgrade.
- mmap_size=0 baseline, evaluate bounded mmap only after performance and IO/corruption fault tests; mapping does not mean all bytes resident and write copies still necessary. mmap errors have platform/VFS implications. temp_store FILE or qualified default on constrained persistent profile, with bounded query/DDL and controlled temp permissions/location; MEMORY opt-in only after measured peak and policy; temp store is not security erase. No process-global temp-dir changes silently. Cache_spill default enabled/qualified, not disabled wholesale to hide IO; avoid pinning giant dirty transactions.

### 24.3. Resource profiles — initial benchmark candidates, not measured defaults

| Profile | Readers | Writer page cache | Per-reader cache | Sum suggested page cache (writer + readers only) | Use |
| --- | --- | --- | --- | --- | --- |
| Edge | 2 | 2 MiB | 1 MiB | 4 MiB | Low resource ioKeryxOS |
| Balanced | 4 | 4 MiB | 2 MiB | 12 MiB | General local service |
| Server | 4 | 16 MiB | 8 MiB | 48 MiB | Larger working sets / SSD |
| Custom | Explicit | Explicit | Explicit | Computed | Workload specific |

Values are proposals for benchmark, not production RAM targets or guaranteed consumption; additional maintenance/backup connections budget separately, no extra unbounded pool. Test reader counts 1/2/4/8 and cache sizes sweep. Multiple Database resource budgets additive as admission estimates, actual process/OS footprint measured. Keep persistent WAL + FULL all profiles. Default selection after relevant Core/QA. No app assumption all Edge devices same RAM or storage. Example options: StorageMode, Durability, ResourceProfile, ReaderConnections, WriterCacheKiB, ReaderCacheKiB, MaxRecordBytes, MaxBatchBytes, MaxResultBytes, CheckpointPolicy, DiskPolicy. Not final API.

### 24.4. WAL lifecycle / Checkpoint Manager

WAL append/commit acknowledges confirmed durable Tx under FULL; checkpoint copies committed content from WAL into main file, then WAL may be reused/reset when safe. Checkpoint is not required on each commit and is not replacement for durable commit or backup. A main .db without associated needed WAL is not necessarily latest consistent state. Never manually truncate/remove -wal/-shm, reinterpret them as temporary garbage, copy active file alone or switch journaling modes on pressure.

- P0 conservative baseline: SQLite native auto-checkpoint configured/verified (initial candidate 1000 pages, at 4 KiB approximately 4 MiB of page payload + overhead; not hard max). One per-DB coordinated maintenance scheduler also requests bounded PASSIVE checkpoint during idle/lag/pressure if justified, avoiding overlapping attempts with auto-checkpoint/each other, not inside active SQL Tx. Native auto-checkpoint may add commit tail latency; benchmark vs managed periodic PASSIVE. Only disable auto-checkpoint after proving managed policy liveness, crash/restart behavior, no starvation; never turn off both. Auto-checkpoint is connection-scoped so writer initialization includes setting/verification. Dedicated maintenance connection if needed, counted in budget and coordinated by admission; no unbounded write scheduler.
- Long-lived read snapshot may prevent checkpoint completion or WAL reset; bound lifetime, track oldest reader duration and existing resource policy. No promise force arbitrary Go callback cancellation; pressure can reject new read/WriteTx as policy, request cooperative cancellation, enter degraded/controlled admission. SQLite locks authoritative. Do not terminate active commit/reader unsafely; no indefinite busy loop.
- Distinguish WAL file physical allocated bytes from logical active frames / uncheckpointed frames from native checkpoint result (where supported). Reused WAL can remain physically large even when caught up. Use frame counts as diagnostic, not exact retained bytes or stable monotonic counter, handles reset. Do not perform heavy checkpoint as cheap metric per operation. journal_size_limit only retention after safe reset/checkpoint, not hard maximum during active WAL. Low/high/critical pressure thresholds may admit/restrict new work; not hard filesystem cap. Measure physical size and disk free plus checkpoint progress/blocked; configured MaxWALBytes is admission target, not absolute bound. Space reserve and Tx bytes limit needed; one large Tx may exceed target.
- Checkpoint modes:
  - PASSIVE default online: make progress without waiting for active conflicting readers/writers as documented; may be incomplete, not zero IO/zero latency. Return progress / deferred status, not treat incomplete as corruption.
  - FULL: explicit managed mode, may wait and block writers; bounded busy/cancel policy verified.
  - RESTART: explicit maintenance, prepare WAL restart when readers permit; may wait and block writers.
  - TRUNCATE: explicit controlled maintenance to physically reduce WAL when safe, not after each commit; no assumption instant success with live readers.
- Startup SQLite normal WAL recovery/open on consistent database set; no manual replay/deletion. Checkpoint on graceful close candidate, bounded and failure reported; do not claim clean/fully checkpointed if blocked. Correct durable data need not be fully checkpointed. Backup/recovery via approved consistent mechanism next block, no ad hoc copying.
- WAL stats include bytes, log/checkpointed frames, estimated backlog (supported), checkpoint duration/result, oldest reader, writer wait, progress timestamp, pressure level. SQLite result semantics / support version pinned. Health no metrics from untrusted filename/secret payload.

### 24.5. Disk space, quota and ENOSPC

- Main DB logical pages = page_count * page_size (engine figure); freelist count estimates reusable free pages, not exact logical payload/file allocation. Compute actual allocated/apparent sizes for DB/WAL/SHM/temp where platform supports; storage budget includes backup/maintenance temporary workspace and OS safety reserve, not just .db.
- MaxDatabaseBytes candidate converted to SQLite max_page_count (only main DB logical page ceiling, check actual returned value, cannot lower below existing size); verify scope/persistence on each pinned driver connection. Not a total disk quota. Separate per-DB admission target MaxWALBytes and temp/workspace budgets; actual hard filesystem quota/volume limit operator setting with qualified failure behavior. Disk free via supported filesystem API/check before large work; race/external writes can invalidate estimate; no guarantee capacity reserved using stat alone. Config MaxDocumentBytes/MaxBatchBytes and measured overhead, not exact WAL amplification predictor.
- Pressure state: Normal -> Warning -> Critical (reject new growth-producing writes, allow safe reads where health permits; allow controlled cleanup/checkpoint only with qualified space/IO and bounded admission). StorageFull/IOErr/UnknownCommitOutcome propagate and health degrade; no auto reset, delete live docs, rotate/truncate WAL by hand, modify durability, swallow errors or automatically repair corruption. Even deletes can require WAL/temp space and fail when full; do not promise cleanup always succeeds. Operator frees unrelated space/adds quota safely, then verified recovery; preserve committed data.
- Avoid massive write amplification on Edge: bounded explicit Batch, update only needed records, no unconditional Touch on reads (ADR-062), no frequent checkpoint/truncate/VACUUM or full snapshot rewrite, avoid excess indexes. FULL durability default; compare eMMC/SSD/NVMe and actual fsync behavior with equal acknowledgement guarantees. Monitor physical writes per payload, WAL bytes, checkpoint IO and latency, disk available, errors; no endurance claims from logical bytes alone.

### 24.6. VACUUM and Maintenance

Deletion/TTL removes logical rows but SQLite can retain free pages for future reuse; physical file need not shrink. Default P0 auto_vacuum=NONE candidate for low churn/Edge and reuse; compare INCREMENTAL mode configured at Create if storage reclamation needed (explicit capped incremental_vacuum, pointer-map overhead); FULL auto-vacuum affects each relevant commit and may increase fragmentation/write load; not default. Change mode requiring rebuild via explicit migration, never hot silent. No automatic full VACUUM; not every deletion or threshold triggers full compaction. VACUUM needs managed maintenance window, no active incompatible readers/writes, outside ordinary WriteTx, safe preflight, known backup and sufficient free space (SQLite documents up to roughly twice original DB size in free space for ordinary VACUUM; allow additionally WAL/temp/application safety reserve, evaluate pinned mode); don't use as emergency disk-full recovery. Physical space reclaim not secure erase (WAL/backup/SSD). If process stops mid-maintenance, rely on qualified SQLite recovery, report outcome, verify integrity; no automatic copy replacement.

Maintenance manager explicit typed operations: Stats/DescribeStorage, Checkpoint(mode), CleanupExpired (existing TTL), Optimize (PRAGMA optimize where supported, bounded), QuickCheck/IntegrityCheck (full explicit potentially expensive), ForeignKeyCheck separately where relevant, RebuildIndex (explicit migration), IncrementalVacuum (only configured), Vacuum (explicit managed window). No arbitrary pragma/SQL in stable API. Automatic lightweight tasks bounded and configured; no mandatory full integrity scan each startup, no forced repair/reindex/reset on corruption. Detect schema/index drift, report health, fail closed according to prior ADR. Optimize updates planner statistics using engine operations, no custom optimizer, after schema change/periodic maintenance if qualified; do not equate with compaction. No overlapping heavy operations, common maintenance admission, respect foreground/backpressure, no runtime durability downgrade. Explicit plan/preflight showing scope, approximate peak workspace, potential blocking, prerequisites, result and diagnostics; backup/restore contract separately.

### 24.7. RAM-only optional P1

Separate explicitly volatile Database via SQLite in-memory; same logical schema/query/CAS/TTL/transaction API as qualified, not a mandatory P0 mode. Default candidate single pinned connection, serialized access (do not reuse P0 WAL concurrent-reader guarantee). Plain :memory: is isolated per physical connection and destroyed on close; avoid connection pool silently creating independent databases or losing data on recycling. No persistent WAL support for in-memory (MEMORY journal, not OFF), no durable acknowledgement. Named shared-cache multi-connection mode not default, separate testing/isolation contract if real need. Strong resource limits/admission; cannot evict authoritative documents silently; memory exhaustion explicit or process OOM unavoidable caveat. If strict no-disk requirement, qualify temp_store, swap/core dumps/OS behavior; RAM-only does not imply no possible disk artifacts. Backup/export explicitly optional and consistent, not implicit persistence; no silent fallback to file. Keep separate Database for rebuildable temporary state; critical tokens/revocation/config choose persistent as domain policy. No combined atomicity between persistent and RAM-only DB. Restore/resume explicit; new volatile instance identity and contents reset.

### 24.8. Qualification

- Pin ncruces/SQLite and report compile capabilities, actual page_size, journal_mode, synchronous, cache_size, mmap_size, temp_store, max_page_count, auto_vacuum, auto-checkpoint on role connections and recycled connections; fail on unsupported required policy. Test local FS/storage sync behavior, crash/power loss separate.
- Edge/Balanced/Server: profile 1/2/4/8 readers, cache size sweep, record/page/batch limits, 1k/10k/100k+ documents on actual relevant dataset, cold/warm reads, mixed workload, TTL churn, large query and index build/backup peaks. Record heap/RSS/PSS/cgroup/OS and CPU/GC, p50/95/99, IO bytes/IOPS, WAL/DB allocation; compare same durability.
- WAL: sustained writes, pinned long snapshot, checkpoint incomplete/progress/reset, auto vs managed policy, busy/cancel, close/reopen/crash, physical file vs frame backlog, pressure admission no data loss; verify no commit depends on completed checkpoint and no manual deletion.
- Space: max page count, volume/quota/ENOSPC from DB/WAL/temp/maintenance, low free/disk races, no false ack, rollback/unknown outcome, recovery and health, even cleanup failure. Filesystem reserve not inferred as hard guarantee.
- Maintenance: freelist reuse, NONE/INCREMENTAL/FULL comparisons, bounded incremental vs explicit full vacuum, interrupted operations, preflight insufficient space rejects, index/schema consistency, quick/integrity/FK checks and metrics.
- RAM-only P1: one connection lifecycle, no pooled independent DB, loss on close/restart, rollback/CAS, temp/swap qualification, hard/soft memory pressure; separate release gate.
- No acceptance numbers yet; CORE-003/QA-003 define threshold profiles and actual qualification before production release. No benchmarks, PoC or changes to runtime performed here.

### 24.9. Accepted ADRs

| ADR | Decision | Status |
| --- | --- | --- |
| ADR-070 | Persistent WAL/FULL default, resource profile separate from durability; no silent downgrade or alternate storage | ACCEPTED |
| ADR-071 | Per-connection page cache and bounded pool, no mandatory whole-DB RAM/cache, explicit advisory memory accounting | ACCEPTED |
| ADR-072 | Edge/Balanced/Server/Custom profile candidates; app-level process budget, no global runtime overrides | ACCEPTED |
| ADR-073 | Controlled local file layout/page size and verified connection PRAGMAs; mmap off baseline, bounded temp workload | ACCEPTED |
| ADR-074 | Coordinated auto-checkpoint/PASSIVE baseline, managed modes explicit, no manual WAL/SHM deletion | ACCEPTED |
| ADR-075 | WAL pressure and long-reader controls, physical vs logical WAL telemetry, no false hard cap | ACCEPTED |
| ADR-076 | Main DB page ceiling + disk reserve/admission, explicit quota/ENOSPC/IO failure policy | ACCEPTED |
| ADR-077 | Reuse freelist, auto_vacuum NONE candidate; incremental opt-in, full VACUUM explicit qualified maintenance | ACCEPTED |
| ADR-078 | Bounded maintenance scheduler and typed diagnostics/optimization/integrity operations; no automatic destructive repair | ACCEPTED |
| ADR-079 | RAM-only SQLite separate P1 mode with explicit volatile semantics and qualified lifecycle; resource benchmarks/gates | ACCEPTED |

References: [SQLite PRAGMA](https://www.sqlite.org/pragma.html), [WAL](https://www.sqlite.org/wal.html), [memory-mapped IO](https://www.sqlite.org/mmap.html), [VACUUM](https://www.sqlite.org/lang_vacuum.html), [in-memory databases](https://www.sqlite.org/inmemorydb.html), [Go runtime memory limit](https://pkg.go.dev/runtime). pinned ncruces capabilities and actual target IO/RAM are qualification subjects; no production defaults inferred solely from docs.

Next: Watch / ChangeSet / Notifications (раздел 25).


## 25. Watch / ChangeSet / Notifications — согласованная архитектура

Дата: 2026-12-31. Статус: ACCEPTED — владелец явно утвердил все ADR-080–089; Watch закреплён как отдельный P1-этап. Детали API и лимиты подлежат квалификации. Не разрешение на реализацию, PoC или спринты. Основа: §4 P1, §9, ADR-013–014/018/020–021, ADR-050–059, ADR-060–069, ADR-070–079. Watch сохраняется как P1 после базовой квалификации: P0 только фиксирует внутреннюю границу confirmed commit, rollback/unknown outcome и возможность дальнейшего подключения notifications без изменения CRUD/Tx semantics. До включения P1 не собирать журналы изменений и не создавать очереди/воркеры ради будущих подписок. EDB-CORE-008 (прежний предварительный EDB-CORE-006) excludes Watch implementation; see consolidated ROADMAP.

### 25.1. Purpose, boundaries and delivery semantics

SQLite remains the sole source of truth. Watch is process-local, optional, bounded, post-commit notification for cache/UI invalidation and reconciliation, not replication, CDC, domain event bus, durable audit, durable queue, scheduler, or guaranteed delivery. One dispatcher per active Database runtime (lazy/disabled without subscribers), no global broker. Only authoritative mutations mediated by its ioedb engine are covered; direct SQL, external process or independently opened handle writes are not observed by this contract. Do not silently advertise cross-process observation; require the supported ownership model or explicitly document unsupported writes. Different Database instances have independent ordering, transactions and subscriptions. No promise of exactly-once, at-least-once, crash-safe replay, or immediate delivery; always reread authoritative current state. Transactional outbox is an application-owned pattern using an ordinary collection in the same Database and WriteTx, with its own idempotency, retries, retention and worker; not a built-in engine log or external delivery guarantee.

Two candidate modes, both P1: Invalidate (default, coalesced dirty scope, no record history; best for UI/cache/controller) and Changes (bounded metadata ChangeSet per affected commit, explicit ResyncRequired on loss/oversize; for fine-grained reread). No synchronous listener callback in writer, no blocking producer on slow subscribers, no event delivery inside a user Tx callback. No event merely from read. Disabled Watch must have no unbounded per-commit capture effort; measure overhead with/without subscribers.

### 25.2. Commit boundary and ordering

```text
WriteTx / Batch / CRUD / TTL cleanup
  -> capture bounded provisional logical metadata (only if needed)
  -> SQLite commit
     confirmed success -> finalize ChangeSet / invalidation
                        -> ordered nonblocking handoff before writer admission released
                        -> asynchronous delivery outside writer lock
     confirmed rollback/failure -> discard staged changes
     unknown outcome -> invalidate affected scopes or entire Database, ResyncRequired
```

Actual commit classification is inherited from ADR-050–059. Do not invent a successful event on unknown outcome, replay the write, or turn a confirmed successful commit into failed write because notification allocation/enqueue/consumer failed. Resource pressure can degrade to scope/database invalidation or terminate affected subscriptions with sticky resync state; no silent drop within live detailed stream. Notification failure is separate diagnostic/health status. Use logical mutation paths, not native SQLite hook events as the authoritative application contract; sidecar/index/catalog writes are internal, not user record events. Stage no full payload; bounded bytes/record count; if stage exceeds budget switch to invalidation rather than rejecting an otherwise valid transaction. Publication must be serialized with the existing single writer; a short bounded internal handoff, no callback/user IO, no wait for subscriber, no new SQLite transaction. If a reader sees the commit before notification, that is legal. No relationship between notification arrival and exact availability of intermediate states.

A runtime epoch changes on each DB open/reopen/restore/reinitialization; database UUID stable per persistent identity. Commit sequence (candidate uint64, monotonically increasing within epoch, never wrap; rotate with resync if exhausted) assigned once per confirmed commit that logically changes covered user state, including schema invalidation; gaps are normal for a filtered subscription and are not themselves proof of loss. No persisted counter, no resume cursor, no cross-DB ordering and no replacement for record incarnation/revision, CAS, schema version or time. Epoch+sequence is informational local correlation, not an external event ID with replay semantics. A subscription receives matching transactions in order while healthy; invalidation mode may merge. Notifications may be lost at crash even after durable SQLite ack.

### 25.3. ChangeSet and net changes

Illustrative shape (not approved Go API): ChangeSet { DatabaseID, RuntimeEpoch, CommitSequence, CommittedAt, Changes[], Scope, Filtered, Kind }; CommittedAt is advisory clock, not ordering key; Kind: Changes / Invalidate / ResyncRequired. Each Change { NamespaceID, CollectionID, RecordID, Operation, Reason, BeforeRevision?, AfterRevision? }; revision tokens follow existing CAS/incarnation contract, not payload versions. Stable IDs used for filters; namespace/collection names optional presentation metadata, no reliance on rename. Default and initial P1 metadata only, no payload, old/new document snapshot, diff or field values; even identifiers can be sensitive, never automatically log them or propagate to untrusted users. Payload-bearing streams, field-level diffs and explicit audit are separately designed only for confirmed use cases.

One ChangeSet represents net committed effects of one transaction, not intermediate write calls. Coalesce per stable record identity (respect incarnation): Insert+Update -> Created(final revision); Update+Update -> Updated(first before, final after); Update+Delete -> Deleted; Insert+Delete of newly created incarnation -> no surviving record change; Delete+Create same ID -> Replaced with old/new incarnation/revision, or invalidate if precise metadata unavailable. A write changing revision/TTL is a change even if payload equal; genuine no-op without metadata mutation emits nothing. Reasons: explicit mutation, TTL touch, Consume, Expired cleanup, etc. If mixed reasons cannot represent exact net operation, use generic CommittedMutation / invalidation rather than fabricate detail. Deterministic ordering within ChangeSet (candidate first affected order) is presentation only, not intermediate chronology. Rolled back mutations never emitted. If specific subscription matches only part of transaction, deliver matching projection as one unit marked filtered; it is not the complete transaction history. Never split one transaction into falsely complete per-record notifications; oversized result -> invalidate/resync, not partial ChangeSet.

### 25.4. Scope and APIs

WatchSpec candidate: database / explicit NamespaceID / CollectionID / optional RecordID, mode, bounded queue options, operation filter only in detailed mode if qualified. No arbitrary SQL, field filters or exact incremental Query Watch in first P1. Database scope covers all namespaces for trusted in-process producer; no automatic tenant RBAC, application must authorize subscription and scope exposure. Namespace/collection rename, schema change/drop, catalog changes and future import/restore trigger invalidation or terminal scope-removed/resync after confirmed mutation; no artificial record-level events for structural rewrite. Use stable IDs; drop/recreate not same scope. VACUUM, checkpoint, index internal rebuild without logical change, read, and maintenance bookkeeping do not emit record events. Large bulk schema/import paths may only invalidate scope/database. Restore/replacement requires epoch change, closure of old subscriptions and fresh reads.

Candidate:
```go
sub, err := db.Subscribe(ctx, WatchSpec{
    CollectionID: collectionID,
    Mode:         WatchInvalidate,
})
// err checked; close on exit
defer sub.Close()
for {
    event, err := sub.Next(ctx)
    if err != nil {
        // distinguish cancellation, closure, resync required
        break
    }
    // read current state and reconcile outside write transaction
    _ = event
}
```
Typed API may wrap scope construction with Collection[T]. Nonblocking writer, pull-style Next(ctx), no public raw writer hook; concurrent consumption same subscription either disallowed or explicitly qualified, single consumer baseline. Subscribe registration must be serialized with notification handoff; after success receives eligible subsequent publications, no historical replay. Context cancellation, Close(idempotent), database shutdown, scope invalidation and subscribers removal must release all resources; cancelled Next alone need not cancel subscription, lifecycle contract explicitly specified. No subscription created inside active WriteTx as a reentry path. No per-record goroutine/unbounded per-event goroutine. Subscription terminal status must be observable independently of queue capacity (including full mailbox); closure cannot appear as ordinary healthy empty stream.

### 25.5. Initial read, overflow and reconciliation

Subscribe BEFORE initial bounded authoritative read, not read then subscribe. Treat all retained notifications during/after initial read as dirty and reconcile again; if invalidated, disconnected, overflowed or epoch changed, discard incremental assumptions, establish fresh subscription and read again. Use an application generation/dirty token so notification arriving during a refresh causes another refresh; no lost wakeup when clearing dirty flag. Repeat with bounded work/backoff, honor cancellation. This is eventual reconciliation while activity permits, not a linearizable snapshot+stream barrier; no guarantee snapshot and sequence denote exact same version. Exact snapshot handoff, checkpointed replay, persistent cursors are not initial P1 requirements. A newly connected client always obtains current state, not "resume from sequence N". For query result/top-N/paged results reread the query because insert/delete/update can change membership/order beyond the updated row. Do not promise immutable paging/snapshot semantics beyond Query ADRs.

Invalidate mode: one/few bounded dirty scopes, merge, widen to subscribed scope if budget exceeded; signal sticky dirty state instead of enqueuing every mutation. Changes mode: bounded queue by event count AND bytes, per-commit capture budget, maximum subscribers per DB, aggregate queue byte budget, bounded matching/dispatch work. If queue full or detail unavailable, invalidate affected scope and set ResyncRequired as out-of-band terminal state (even if no buffer slot); stop detailed delivery, release stale queue, caller resubscribes/read current state. If central handoff loses detail, conservatively invalidate all potentially affected subscribers; never silently skip and continue as reliable stream. Do not reject or block valid commit for slow observer. No unbounded retries/backlog/spool on disk; admission failure on new subscriptions explicit. Numeric defaults/profile bounds by qualification. Telemetry: active subscriptions, queue bytes/count, high water, notification/coalescing/resync/overflow counts, dispatch lag, lifecycle failures, dropped detail; bounded labels/no identifiers/payloads by default. Observer degradation separate from durable storage health.

### 25.6. TTL, business reconciliation and IOFabric

Expiry at wall clock changes read visibility without write; no exact-time Watch event. Successful physical cleanup may emit Deleted(Expired), may be late/missed/coalesced, and no event if cleanup rolled back. TTL-aware cache/UI must use ExpiresAt/local timer/periodic revalidation independently of Watch, consistent with clock/security policy; Watch never governs access validity. Touch/Renew, explicit Consume/Delete follow mutation contract only after commit. For ioKeryx, change configuration -> wake controller -> read desired state -> reconcile actual firewall/routes/DHCP independently with retry and startup/full periodic reconciliation. For ioKleis, token/secret validity decisions require authoritative expiration/revocation checks; notifications are an optimization, not security authority. For ioCorax/ioSynodos, UI cache refresh, not delivery of business messages. No automatic server push/WebSocket/SSE, external queue or network bridge in ioedb. Optional go-iosignal or go-ioresource adapter can consume local API outside locks and map domain events explicitly; verify integration library actual API before committing dependency, no mandatory dependency added by this proposal. Domain event IDs, authorization, payload, audit/outbox, retry and external side effects are application contracts.

### 25.7. Qualification

- Confirmed commit across multiple namespaces/collections -> one logical ChangeSet; no event before commit, rollback, read, no-op, failed CAS/constraint or transaction poisoning. Correct net changes/incarnation, projected subscription, large batch -> invalidation, no partial set.
- Concurrent writers through admission; order among eligible events, no false global ordering, independent DBs, no changing confirmed commit outcome on event failure. Unknown outcome and injected postcommit failure -> explicit resync or terminal status, no replay/fabricated success. Crash/reopen -> new epoch/current read, no historical promise.
- Subscribe/read race, commit/read/dispatch interleavings, dirty state race, query top-N membership, rename/drop/recreate, restore, raw/external writes outside contract. Start/stop/cancel/concurrent Close, consumers never read, full queue terminal marker, no deadlock/leak, go test -race.
- TTL visibility before cleanup, consume/touch/cleanup races, expiry without physical deletion/notification; physical maintenance no user events. Sensitive data never serialized/logged; scope exposure checked in integrations.
- Benchmark disabled vs enabled, 0/1/many subscribers, slow consumers, Tx burst & large batch, bounded queue/capture/matching memory, CPU/writer p95/p99 overhead and cancellation/shutdown. Acceptance thresholds and numerical defaults set in the separate Watch P1 stage, not guessed here. No runtime tests/PoC yet.

### 25.8. Accepted ADRs

| ADR | Decision | Status |
| --- | --- | --- |
| ADR-080 | Process-local optional Watch/ChangeSet P1; P0 commit integration boundary only, not durable CDC/event bus | ACCEPTED |
| ADR-081 | Confirmed post-commit publication, discard rollback, unknown outcome -> resync; notification failure cannot change confirmed commit | ACCEPTED |
| ADR-082 | Per-Database runtime epoch and local commit ordering/sequence; no resume, history or cross-DB ordering | ACCEPTED |
| ADR-083 | Atomic metadata-only net ChangeSet per transaction with explicit filtered projection and scope invalidation for oversized/ambiguous detail | ACCEPTED |
| ADR-084 | Stable-ID Database/Namespace/Collection/Record subscription scope, default coalesced invalidation and opt-in detailed Changes; typed local pull API | ACCEPTED |
| ADR-085 | Bounded capture, queues, subscriptions and dispatch; nonblocking producer, explicit sticky resync on loss; no silent drop of detail | ACCEPTED |
| ADR-086 | Subscribe-before-read reconciliation, dirty generation, fresh snapshot on resync/reopen; no exact snapshot/stream barrier or durable cursor | ACCEPTED |
| ADR-087 | TTL visibility independent of Watch; Expired only on confirmed cleanup; structural changes invalidate and physical maintenance is silent | ACCEPTED |
| ADR-088 | Subscription lifecycle, cancellation, shutdown, scope and payload privacy, bounded diagnostics and qualification | ACCEPTED |
| ADR-089 | Business reconciliation and durable outbox owned by application; optional IOFabric adapters, no built-in reliable delivery/network broker | ACCEPTED |

Next: Migrations / Versioning (раздел 26).


## 26. Migrations / Versioning — согласованная архитектура

Дата: 2026-12-31. Статус: ACCEPTED — владелец утвердил все ADR-090–099; Resumable Migration закреплена как отдельный P1-этап. Детали API, лимиты и физический протокол подлежат квалификации. Не разрешение на реализацию, PoC или спринты. Основа: ADR-011–023, ADR-024–030, ADR-031–039, ADR-040–049, ADR-050–059, ADR-060–069, ADR-070–079, ADR-080–089. Migration Manager is P0 for bounded, explicit, exclusive, atomic steps; resumable large migrations are a separate accepted P1 stage, not a prerequisite for small embedded deployments. SQLite remains sole authoritative storage. No ORM, own storage engine, generic SQL migration runner, always-on dual-write, automatic destructive repair or mixed-schema lazy migration.

### 26.1. Independent version axes and compatibility

| Axis | Scope / meaning |
| --- | --- |
| LibraryVersion | Go module SemVer / public API; not on-disk compatibility by itself |
| EngineVersion | pinned ncruces / SQLite build and supported capabilities; not application schema |
| SystemFormatVersion | One Database, canonical internal catalog, envelope and physical-format contract |
| CollectionSchemaVersion | Per stable CollectionID, logical persisted descriptor version and fingerprint |
| IndexManifestVersion | Per collection index descriptor set, fingerprint; per-index stable ID/version as needed |
| CodecID + CodecVersion | Persisted versioned wire/normalization contract; no silent substitution |
| Record.SchemaVersion | Persisted envelope identifying payload schema; all visible physical rows match active descriptor after qualified migration |
| Record.Revision | Opaque CAS, not schema/version counter |
| ApplicationVersion / DomainVersion | Owned by application; not a storage compatibility decision |
| MigrationID + plan fingerprint | Stable identity of an applied transition, not schema version or module release |

DatabaseID and CollectionID stable across normal migrations, independent of names/files, no format change from Go package or field rename with unchanged JSON contract. Format and schema versions monotonic for ordinary forward transitions, explicit ordered supported paths (no guessing/silent integer increment or overflow). Exact version/fingerprint match at typed registration, including codec and index contracts; equal version with different fingerprint is drift, not an upgrade. Index-only transition increments index manifest, need not change logical payload schema. Version changes are explicit, not tied to every library release. Catalog is authoritative for versions; any SQLite header marker (application_id/user_version candidates) may be used for bounded recognition/bootstrap with consistency checks only, no duplicate competing authority. Library publishes compatibility matrix (reader/writer format, supported migration paths, engine capabilities, feature gates) per release; pin driver and validate capabilities. Scope normal Open to known supported format and lifecycle; exact descriptor at Register/OpenCollection. Older format requiring upgrade -> typed MigrationRequired, future/unknown format -> UnsupportedFormat, descriptor collision -> SchemaMismatch/SchemaDrift, unfinished migration -> MaintenanceRequired. No ordinary reads/writes of unsupported state; limited read-only Inspect may expose only recognized safe metadata; unknown layout must not be interpreted by guessing. Read-only mode cannot bypass schema compatibility. No silent create/reset, implicit migration, index rebuild, default insertion, codec upgrades, PRAGMA format rewrite or file replacement on normal Open.

### 26.2. Migration types, classification and explicit API

System migrations (internal built-in registry controlled by library, change SystemFormatVersion), collection schema migrations (application-supplied descriptor/transform), index-only migrations (typed index management), and explicit combined multi-collection steps in same Database. Application owns semantic transforms and domain invariants. No cross-Database atomic transition. A sequence of steps is not a single atomic migration unless explicitly composed and budgeted into one transaction; each completed step remains committed if subsequent step fails, Database unavailable to normal app until target compatible state or approved recovery.

| Change | Candidate execution |
| --- | --- |
| Go rename / package move, same canonical JSON contract | No migration |
| Logical Namespace/Collection rename | Explicit catalog operation, stable ID, no payload rewrite |
| Optional field added with valid existing payloads | Explicit descriptor/envelope version transition, no JSON payload rewrite if source validation proves compatibility; envelope stamping as needed |
| Required field/default, JSON key rename, type/codec change, split/merge | Explicit typed transform with declared source/target descriptors, validate every retained row |
| Tighten required/nullable/constraints, normalization or unique index | Validate existing values and collisions; no silent data fix/deletion |
| Add/remove/rename/rebuild index | Explicit index plan; enforce native invariants; no automatic removal of uniqueness |
| Remove field/collection, irreversible transform | Mark destructive, explicit approval independent of ordinary apply; verified backup, impact report |
| Internal catalog/envelope/physical format | Library-owned supported step; transactional engine operations only in P0; nontransactional physical maintenance separate |

Separate Migration Builder/Registry from Schema Builder. Candidate typed API: Inspect(ctx, path), Plan(ctx, targetManifest, registry), Apply(ctx, approvedPlan, options), Status/History, Verify(ctx, planID). These are illustrative, not final signatures. Explicit migration lifecycle through dedicated maintenance open/handle, not ordinary CRUD callback or Open auto-upgrade option. Plan immutable and binds DatabaseID, StorageGenerationID (ADR-216), exact source format/catalog/schema/index/codec fingerprints, target, ordered step IDs, transform contract IDs/versions, action classification, estimated row/byte/space budget, backup requirement, irreversible flags. Fingerprint canonical plan and descriptors using versioned algorithm. A transform ID/version and optional verified artifact/build identity track deployed code, do not claim a hash of metadata proves equivalence of arbitrary Go function behavior; never fingerprint function pointers. Reuse migration ID with changed definition is conflict, no edit of applied historical migration. Any changed source or target plan invalidates prior approval. Application bundles transforms explicitly in binary, no arbitrary SQL/script download or injection, no public generic SQL executor.

### 26.3. Preflight, exclusive lifecycle and readiness

Proposed sequence: Inspect -> Plan/DryRun -> approve plan -> exclusive admission/quiesce -> revalidate exact source including StorageGenerationID (new generation invalidates prior approval; ADR-216) and current data under ownership -> create/verify consistent recovery artifact -> Apply -> Verify -> normal Open/register target -> Ready. DryRun is read-only, reports estimated workspace/records, index conflicts, validation failures, required backup, affected scopes, reversibility, locks and expected downtime, errors redacted. DryRun is not proof of success; data can change prior to exclusive admission, repeat correctness checks in actual migration. No dry-run mutation of target or production metadata; optional rehearsal on isolated verified backup copy separately named and owned.

P0 exclusive whole-Database maintenance window, including schema/index-only steps. Stop new normal transaction admission, drain bounded active reads/writes (or fail/cancel per existing lifecycle), stop TTL cleanup, checkpoint/backup jobs as applicable; one controlled owner; do not hold writer across arbitrary user callbacks or external IO except specifically bounded migration transform contract. No concurrent independently opened process writing or reading incompatible schema: require verified supported ownership/fencing protocol of deployment, reject if exclusivity cannot be established; a process-local mutex does not prove cross-process exclusivity. No rolling mixed-version writes against same file, no file lock bypass or manually deleting lock/WAL sidecar. Separate independent Databases remain operational within resource budget. Stale collection handles, compiled queries, cached descriptors/codecs and pagination cursors invalidated by schema/manifest generation; normal readiness withheld until target registered/verified. Watch P1: terminate affected subscriptions or publish scope invalidation only after known commit, restart subscribers with fresh read; no fabricated per-row events for internal rewrite. Exclusive mode and system format compatibility apply even when Watch disabled.

### 26.4. P0 atomic bounded execution

One logical migration step = one managed SQLite transaction where supported (including user record transforms, envelope, indexes, catalog descriptor/version switch and applied ledger entry). Prepare DDL plan and validate source/fingerprints under admission, deterministic stable traversal in bounded pages inside transaction, validate target strict JSON/codec/constraints, update projections, validate uniqueness and invariants, write target metadata and applied history as one atomic commit. Do not retain all docs in RAM. Streaming pages within one Tx bound memory but not WAL/disk/time, enforce explicit MaxMigrationRows/Bytes/Duration/peak workspace/admission limits and operator plan, measure with actual datasets. If beyond qualified atomic budget, refuse before mutation or rollback; do not split silently, weaken durability or disable constraints. Larger workloads can use separately designed P1 or explicit application-managed offline export/import with its own acceptance protocol (not equivalent to transparent atomic migration). Table rebuild when necessary uses controlled internal staging, native constraints and qualified transactional cutover with old table retained until successful atomic transition; exact SQLite DDL and index-name strategy verified on pinned driver. Nontransactional operations (such as physical format changes requiring separate maintenance) excluded from atomic step; separately planned and recovery-tested. Do not put unrelated VACUUM/checkpoint or external effects in transaction. No arbitrary callbacks/network/side effects in transforms, no automatic retries; transform is deterministic typed/pure bounded function, inputs source document/envelope, migration-scoped explicit fixed parameters/time if required. Validate malformed source and sensitive data safely, never skip failed record or drop unknown fields without declared transformation. All included physical rows validated/stamped; no committed mixed document schemas in P0, no lazy read rewrite.

### 26.5. Record metadata, CAS, TTL and constraints

Preserve Database/Namespace/Collection/Record IDs, incarnation and CreatedAt for retained records. Preserve exact absolute ExpiresAt unless explicitly authorized domain migration with separately stated TTL rules; default TTL/new insert policy must not run on existing rows. Previously expired rows must not become visible through migration: default preserve physical expired rows, transform/stamp as needed, enforce same read visibility and unique semantics; if plan explicitly purges eligible expired rows, use prior TTL guard/qualified clock and report purge, never revive or silently delete a malformed row by treating it as expired. Security-sensitive clock policy unchanged. No resurrection due to restore (separate recovery discussion).

For every row whose payload or envelope schema/TTL metadata is rewritten, allocate fresh opaque Revision; UpdatedAt = declared migration UTC time for actual logical payload/TTL changes, preserve UpdatedAt for purely mechanical schema/envelope stamping or physical layout rewrite so business update timestamp not fabricated. Migration ledger carries separate migration time; Revision can change without UpdatedAt. Unchanged rows in pure index/namespace rename or layout-only transition retain Revision and timestamps. Schema/manifest generation invalidates stale handles/cursors, and to prevent stale CAS from old schema use schema-bound mutation precondition at typed handle/request boundary plus fresh token on rewritten rows; no old-schema CAS across version switch even if payload equal. Do not equate CAS with domain revision. Record split/merge/new identity is application-specific explicitly destructive data migration, mapping/ID creation and reference invariants declared; not ordinary automatic ID preservation exception. Cross-collection invariants may be validated within same step; no external resource side effects. Preserve source/target constraints as applicable, validate native indexes under target contract; new UNIQUE conflicts are explicit blockers, no "last wins", delete, merge or arbitrary normalization. Secret transformation must follow codec/encryption policy, no plaintext logging/history/temp artifacts beyond the qualified security contract.

### 26.6. Migration ledger, outcome and recovery

System catalog keeps immutable applied records: MigrationID, kind/scope, source and target versions/fingerprints, plan fingerprint, transform contract IDs/version, optional artifact identity, applied time, safe counts, duration, backup reference/verification state, result. Applied entry and target state committed together; no separate success flag from app log. No full payload, raw secret, arbitrary error text or unbounded per-row ledger. Failed attempt diagnostics separate bounded record/log, not proof of applied transition; ledger retention/size qualified (never prune information required for identity/compatibility). For P0, optional external attempt report not atomic; cannot mark APPLIED unless commit known/reconciled.

- Before commit failure or known rollback -> source remains (for current step), verify and report; no automatic retry. If previous steps committed, report exact last confirmed version and keep maintenance.
- Unknown commit outcome (I/O/timeout/cancel/crash) -> stop, quarantine maintenance path, reopen safely per existing recovery contract, compare actual descriptor/catalog/indexes and applied ledger against plan. Matching target + matching ledger with validated invariants -> applied; matching source + absence of applied record -> not applied; any divergent/ambiguous state -> BLOCKED, no automatic replay/reset/repair. Recovered result is not proof that caller previously got acknowledgement.
- Committed but post-verification fails -> keep unavailable, no false rollback claim; operator recovery via verified backup or explicit corrective forward migration.
- Cancellation honored within configured bounded work; commit classification inherited from Tx ADRs, cancellation after commit not reason to undo completed state.

Mandatory verified consistent recovery artifact before persistent version-changing/structural migration (candidate per approved plan, coverage of entire DB including relevant WAL state, source identity/version, checksum/integrity and restore test evidence according to Backup/Restore block). No copying live main file alone. External destination ownership/available space and backup policy validated; if absent/unverified, refuse. Backup must represent exact source state after quiesce or proven equivalent; no concurrent drift. Destructive and irreversible transitions explicitly confirmed. Restore and in-place downgrade are not synonyms: default forward-only; rollback of uncommitted step via SQLite; after commit, recovery with pre-upgrade backup and matching old binary or explicit separately approved corrective forward step. Restoring snapshot may lose post-backup writes and resurrect security-sensitive state; restore generation/CAS and domain revocation/reconciliation handled in Backup/Restore and security blocks, not assumed safe from this ADR. No automatic reverse migration or decrementing versions, no downgrade compatibility implied by SemVer. For volatile RAM-only P1, separate export/recovery/loss policy must be qualified; no promise of persistent backup for ephemeral mode.

### 26.7. P1 resumable large offline migration (separate accepted stage)

When one atomic step cannot fit WAL/time/disk budget, candidate offline shadow generation inside same authoritative Database: persistent migration manifest/state machine, source immutable under exclusive maintenance ownership, copy/transform in bounded commits into inaccessible staging tables, progress checkpoint and row writes atomic per chunk, verify count/identity/constraints and full target validation, then short atomic cutover of active generation/catalog + applied record. Pre-cutover source remains authoritative; staging never exposed in ordinary queries, same CollectionID logically, physical generation explicitly cataloged. Old generation cleanup separate bounded controlled maintenance after verified cutover. No normal writes/reads against incomplete state, no dual-write, no mixed schemas, no cross-file atomic swap claim. Reopen detects manifest and remains maintenance-only; resume requires exact plan/transform artifact identity, source generation, validated progress, explicit operator authorization, idempotent chunk contract and qualified replay rules; ambiguous chunk state blocks until reconciled. Abort before cutover cleans only verified staging with source intact; after cutover no automatic rollback. Staging/disk/WAL amplification, duplicate constraints, TTL snapshot behavior, crash at every durable boundary, pending cleanup all qualified. Online expand/contract, rolling versions sharing file, multi-process CDC, concurrent dual-write migrations, arbitrary reverse transforms and zero-downtime upgrades outside initial scope.

### 26.8. Qualification

- Supported format matrix, future/old/incompatible versions, same-version fingerprint drift, unknown codecs/features, corrupted/foreign DB, failed Open no mutation/reset; read-only Inspect safe. Go rename stable JSON no migration; optional field, defaults, required constraints, rename/type/codec change, destructive field removal and index-only migration.
- Atomic catalog + record + index + history, multi-collection step, multi-step partial progress exact reporting, duplicate migration ID conflict, stale plan/source/backup rejection, strict validation all rows including expired, uniqueness collision, metadata/CAS/TTL invariants, stale handle/cursor, watch invalidation only after commit.
- Exclusive owner/admission/drain, competing process/handle, cancellation, concurrent TTL/backup/checkpoint, lock timeout, failed preflight, memory/disk/time limits, ENOSPC, crash before/during/after commit and unknown acknowledgement; no silent partial migration or false success. Reopen old/target binary and verification, isolated recovery rehearsal, restore-generation/security qualification separately.
- Benchmark 1k/10k/100k+ and actual application data, metadata-only vs envelope stamp vs payload transform vs index rebuild, bounded RAM, peak WAL/DB/temp/backup/disk, elapsed/blocked time, read/write fitness after migration, failure injection pinned driver. Resource limits and acceptance thresholds set during relevant Core/QA. P1 shadow migration separate gate with cutover/restart/abort/cleanup tests. No runtime tests, PoC, final signatures or numeric production limits approved here.

### 26.9. Accepted ADRs

| ADR | Decision | Status |
| --- | --- | --- |
| ADR-090 | Independent library, engine, system format, collection schema, index manifest, codec and revision/version contracts | ACCEPTED |
| ADR-091 | Explicit compatibility matrix and fail-closed Open/Register/Inspect; no implicit upgrade/downgrade/reset | ACCEPTED |
| ADR-092 | Separate Migration Builder/Registry, immutable source/target-bound plan and typed deterministic transforms; system vs application responsibilities | ACCEPTED |
| ADR-093 | Read-only preflight/dry-run, exclusive Database maintenance admission, verified consistent recovery artifact and explicit destructive approval | ACCEPTED |
| ADR-094 | P0 bounded atomic migration step with catalog/records/indexes/ledger together; no implicit chunking/mixed schemas; explicit multi-step progress | ACCEPTED |
| ADR-095 | Preserve identity/CreatedAt/ExpiresAt, fresh Revision for rewritten payload/envelope; defined UpdatedAt, stale handle/cursor/CAS guards and strict target validation | ACCEPTED |
| ADR-096 | Immutable applied migration ledger, plan identity/fingerprint conflict detection and explicit outcome reconciliation; no automatic replay on unknown commit | ACCEPTED |
| ADR-097 | Forward-only default; rollback of uncommitted steps, validated restoration or separately approved correction after commit; no implicit downgrade | ACCEPTED |
| ADR-098 | Separate P1 resumable large offline shadow-generation migrations; no online mixed-schema/dual-write or rolling shared-file upgrade in initial scope | ACCEPTED |
| ADR-099 | Migration readiness/diagnostics and qualification across versions, resource limits, crash, compatibility and recovery; Watch integration only postcommit | ACCEPTED |

Next: Security / Encryption / Secret Integration (раздел 27).


## 27. Security / Encryption / Secret Integration — архитектурное решение

Дата: 2026-12-31. Статус: ACCEPTED — владелец утвердил ADR-100–109; Blind Index и Advanced Key Management закреплены как два отдельных P1-этапа, не блокирующих P0. Численные параметры и конкретные API остаются кандидатами до квалификации. Не разрешение на реализацию, PoC или спринты. Основа: §4, §10–11, ADR-011–030, ADR-031–049, ADR-050–069, ADR-070–079, ADR-080–089, ADR-090–099. Цель: predictable embedded security baseline on pure Go SQLite/ncruces selected driver for Edge/server, no custom cryptographic primitives, no embedded Vault, IAM or SQL server. P0: file/path hardening, strict schema/query API, protected field codec and external key-provider contract, fail-closed behavior, explicit bounded key rotation/re-encryption, privacy-safe diagnostics/export boundary. P1: optional blind indexes, advanced provider/envelope integrations and resumable re-encryption if justified; full-file encryption is separate research/qualification, not assumed or release dependency. Threat model and product-specific requirements determine policy; do not promise blanket encryption.

### 27.1. Threat model, storage and responsibility boundaries

| Threat / requirement | Protection / limitation |
| --- | --- |
| Copy of database, WAL, temp, backup files without keys | AEAD protected field ciphertext; public fields, identifiers, lengths, schema/index metadata remain visible |
| Theft of powered-off Edge disk | Qualified OS/volume encryption (e.g. LUKS2, optionally external TPM/unlock policy) plus protected fields; not a library-managed filesystem |
| Another OS user/service | Private directory, ownership, permissions, service isolation; not protection against same UID/root with access |
| SQL injection / malicious document/query input | Typed AST and bound parameters, generated identifiers, strict validation/limits, no public arbitrary SQL, no dangerous arbitrary driver options/extensions |
| Ciphertext bit tamper or substitution between record/field contexts | AEAD authentication + stable AAD, fail closed; not whole-DB integrity/authenticity |
| Deletion, rollback, replay, same-context old ciphertext, malicious catalog/TTL/revision modification | Not prevented by field AEAD alone; external trust, backup/recovery and product-specific anti-rollback/revocation required |
| Compromised application process, root, RAM dump, keys or provider | Out of field-encryption guarantee; minimize exposure, OS hardening, incident response and app auth |
| External callers / tenants | App-owned authentication/authorization/RBAC/scope and audit; Database/Namespace is logical separation, not a security sandbox |

No role/user/password subsystem in go-ioedb core, no direct network listener, no automatic RBAC from Namespace, no promise hostile processes cannot read/mutate file. If different trust domains must be cryptographically/operationally separated, prefer independent Database + credentials/key domains and OS identities/containers as deployment requires; same-process code can access what process can access. SQLite integrity checks detect structural issues, not proof of authenticity. Standard SQLite baseline not whole-file encrypted; SEE is a separate add-on, compatibility/licensing and pure-Go requirement not assumed. No fake encryption pragma, no custom VFS crypto or silently substitute SQLCipher, no opening existing encrypted format as plain DB. Optional OS-level volume encryption protects powered-off media in its threat model but not application-readable data on unlocked volume. For mandatory whole-file protection, product deployment must supply qualified disk encryption or separately approve a supported encrypted backend after research. RAM-only P1 is not secure erase / no-disk guarantee (swap/core dump/temp); same secret policy as relevant.

### 27.2. Filesystem, input, lifecycle and query hardening

For Linux amd64/arm64 baseline: app-owned private storage directory candidate 0700, database and sensitive files 0600, correct owner, no public/shared/group-writable directory by default; controlled root/path, no user-controlled path traversal, symlink/unsafe hardlink/alias/device/path replacement risk, handle race-safe creation/open under supported platform ownership model, verify actual file/dir permissions and all generated WAL/SHM/journal/temp/backup/migration workspaces, fail closed on unsafe ownership/access; explicit separately qualified sharing policy, never silent chmod/chown another owner's files. Account for umask, driver/VFS sidecar permissions, ACL/mount/service context, pre-existing files, same-UID attacker limits; do not mutate global process umask/temp settings invisibly. Secure temp directory/OS policy qualified for pinned driver; no assumption temp_store=MEMORY removes all disk traces. Never directly delete WAL sidecars; preserve recovery semantics. No secret keys in filename, DSN, URI query, command line, metrics tags or Git.

Strict canonical document/schema validation, bounded parser/record/ciphertext/decryption sizes, typed query and whitelisted operators/JSON paths, generated physical SQL identifiers, parameters for values; user inputs not interpolated into SQL. Disable/avoid extension loading and arbitrary ATTACH, unsafe schema features, arbitrary PRAGMA/SQL/DSN passthrough via stable API; verify defensive/trusted-schema and relevant SQLite settings on pinned build where available, fail if required control unsupported. No trusting arbitrary foreign DB as safe just because file opens; qualified format/catalog checks, import separately. Resource isolation, context/timeouts, transaction limits, error redaction, no verbose query bind dumps. No claim SQL-safe API protects against hostile application code already holding driver/file. Dependencies pinned, SBOM/vulnerability review candidate, build/driver capability and security regression gates.

### 27.3. Data classification, SecretRef and protected-field model

Distinguish public/ordinary sensitive operational metadata (not automatically encrypted), reversible secrets, application verifiers/digests, and references to external secrets. Schema Builder declares encrypted fields explicitly with stable FieldID, key purpose/domain, codec version, nullable/presence rules; stable persisted descriptor has logical plaintext type and physical protected wire type, no conflicting policy from Go tags. Candidate protected typed wrapper Protected[T] or equivalent explicit secret accessor; normal Get/List/Query never silently exposes plaintext, cannot return a zero-filled field as if valid typed record. Ordinary typed result contains opaque protected value or requires explicit allowed projection; reveal is distinct deliberate action via key context/provider, app authorizes it. No implicit json.Marshal/String/GoString/log/reflection serialization to plaintext; qualify common formatting/JSON/error paths, but no guarantee against hostile in-process inspection or app explicitly leaking returned plaintext. Writes distinguish unchanged protected value (preserve ciphertext under valid CAS and same stable context), explicit replacement and explicit removal subject to schema. No generic plaintext fallback if provider unavailable, ciphertext malformed, field missing contrary to schema, or unsupported codec. P0 protect declared scalar field or explicitly defined whole subtree as a single value; no field-level encryption of arbitrary dynamic array positions/multikey elements until qualified stable identity/semantics; no querying inner encrypted object. Absence/null semantics must be declared, can leak presence; no automatic secret detection across arbitrary Go structs. Application chooses classification and minimization.

Prefer SecretRef (opaque reference, not resolved plaintext) for externally owned credentials/configuration, e.g. vault://... or file://... only as application/provider references under allowlisted explicit configuration; no auto-resolve user payload or arbitrary URI from database (SSRF/file-read risk). References may themselves reveal metadata; redact in diagnostics. Application resolves as required; library does not become secret registry. Use reversible protection only when actual secret needed (MFA seed, locally required private key, VPN PSK, mailbox credentials if policy permits). User passwords should use a qualified slow password verifier owned by auth layer, not reversible encryption; random high-entropy tokens that only require lookup/verification use application-defined digest or keyed HMAC with separate key/domain, never raw bearer token. No built-in password hashing/auth/token issuing/revocation semantics in database. External signing key preferably stays in KMS/HSM if supported; store reference/public metadata as applicable. Ordinary fields can still be sensitive; application controls exposure, backups and volume encryption.

### 27.4. Encryption codec, AAD and transactional integration

P0 candidate AES-256-GCM AEAD from Go standard crypto (pin Go version; NewGCMWithRandomNonce candidate if supported). No homemade cipher/MAC, no deterministic encryption for equality, no CBC/ECB, no custom nonce from RecordID/timestamp/revision. CSPRNG nonce per encryption, 96-bit random nonce candidate, standard full authentication tag. Format envelope versioned, bounded, algorithm allowlist; example logical physical value { version, algorithm, keyID/keyVersion, ciphertext } where nonce/tag either embedded per codec or separate canonical representation, not duplicated ambiguously. Binary envelope in JSON via canonical encoding (e.g. base64); base64 is not encryption. No raw key in record, schema, SQLite, WAL or backup. Plaintext type validated before seal and after authenticated open, storage representation validated independently; encryption occurs before SQLite parameters or index projection creation; read decrypt only outside engine via trusted Go codec/explicit reveal. Limits on ciphertext, decoded length, allocation, total row/batch and AAD; no unbounded compression or plaintext auto-cache.

AAD canonical length-delimited/domain-separated encoding (versioned) binds DatabaseID, NamespaceID, CollectionID, RecordID, stable FieldID, logical codec/type version, encryption format/algorithm and key identity; optionally permanent record incarnation if qualified. Stable IDs not names/paths alone; assign RecordID before encryption. Do not bind mutable UpdatedAt, Revision, TTL or whole schema version indiscriminately (Touch or compatible metadata changes would invalidate existing ciphertext); changing bound context/codec requires authenticated decrypt + reseal, including clone/new DB ID or moving field/record. Field rename can preserve FieldID if semantic identity and codec unchanged. No acceptance of arbitrary attacker-provided AAD; derive from expected schema/record context and validated envelope. AEAD detects ciphertext/AAD mismatch but does not prevent same-context old ciphertext replay, unauthorized alteration of other metadata, deletion or DB rollback; no general authenticity/anti-replay claim. Treat malicious DB source as untrusted; security-sensitive product checks external trust, TTL/revocation authoritative app policies. No exposing plaintext on authentication error, no fallback to previous algorithms/keys by guessing.

All protected record writes, metadata and applicable projections atomic in existing WriteTx/CAS; encryption failure poisons/fails transaction per existing ADR, no partial write, no notification before confirmed commit. Nonce usage includes failed/rolled back/unknown attempts (do not reuse after rollback). Random-nonce AES-GCM requires key-wide encryption volume bound (Go documentation upper limit 2^32 per key, operational limit lower and also qualified byte/message limits). Count/reserve across all writers/processes/clones and attempts, not just committed rows. Candidate provider issues bounded usage reservations outside writer or fresh independent durable key versions for qualified write epochs; rollback/restore of DB must never reset accounting. No production guarantee based on in-memory count or row count, or static shared key reused indefinitely. Key lifecycle/reservation contract and failure/restore tests mandatory before enabling provider in production; fail closed if safe budget unknown or exhausted. Numerical profile/crypto policy qualification pending, no claim of FIPS validation.

### 27.5. Key provider and IOFabric integration

Core consumes narrow dependency-injected KeyProvider / resolved immutable keyring snapshot (candidate purpose + KeyID/version, allowed operations, active write key, historical decrypt-only keys, bounded lifetime/usage policy). No mandatory Vault/remote daemon or network call for every write, no key resolution in SQLite callbacks or while holding writer admission; resolve/validate configuration and required material before operation/maintenance, local bounded cryptographic use with qualified snapshot and expiry/revocation semantics, explicit refresh/reopen or controlled rotation, fail closed when snapshot invalid/expired/revoked by known policy. Provider/KMS using remote cryptography per operation is separate qualification and does not inherit local transaction latency guarantees. In-flight operation policy explicit: no newly admitted use of retired snapshot, drain/fence for retirement, cannot promise instantaneous revocation of keys already loaded into process or plaintext already revealed. No raw key serialization in ordinary config, descriptor, errors or telemetry. Keys independent by purpose (data encryption, token digest, blind index, backup wrapping), per-DB/domain isolation preferred; avoid one master raw key across all ioXXX products. No generated unprotected fallback key, no unqualified password-as-key or hardcoded key; approved random generation/KDF handled by provider if needed. Minimize copies, lifetime and caches; best-effort clearing owned byte buffers, Go GC/strings/runtime copies mean no reliable memory zeroization or swap/core dump prevention claim.

go-iosecrets is existing resolver integration candidate (local file, env if operator knowingly accepts exposure, Vault refs, etc. only where actual installed provider supports); verify its real API and capabilities before dependency/adaptor approval. Do not claim existing AEAD/KMS/key-versioning/rotation support without inspecting library. Core policy/crypto provider separate from resolution, optional integration package (e.g. integration/secrets) consumes explicit resolved key material/metadata, no duplicate general URI resolver, no circular dependency, no runtime dependency for normal unencrypted databases. Edge candidate locally provisioned protected key file outside DB directory/backup set or device-backed key; corporate candidate Vault/KMS handles/resolver with local availability policy. Remote outage at startup/refresh with missing required keys -> typed KeyUnavailable/KeyPolicyViolation and readiness failure for protected operations; no decryption error converted to empty value, no plaintext storage. Normal full Open for protected Database requires authorized key policy and required accessible active/historical keys (including retained expired ciphertext when needed), metadata-only Inspect allowed with safe bounded metadata; separate independently opened unprotected Database unaffected. If future partial public-only read mode, explicit separate contract, not default and no writes that can overwrite opaque fields.

Optional KEK/DEK envelope encryption and KMS/TPM adapter qualification separately P1: random independent DEK, wrapped DEK may coexist with ciphertext, external KEK never stored with data in plaintext; authenticated key metadata, separate purpose and provider policy, distinguish rewrap KEK vs reencrypt data DEK. Not mandatory P0, no custom key vault inside sqlite. Product's secret storage/auth/authorization lifecycle belongs to caller.

### 27.6. Key rotation and migration

Separate key rotation from schema version and library releases. Key IDs immutable, same ID/version must not be assigned different bytes. Candidate logical lifecycle Active (encrypt/decrypt), Retired/DecryptOnly, Disabled/Revoked (no normal decrypt), Destroyed (irrecoverable); provider owns states, DB stores references/codec metadata only. Rotate active write version explicitly under managed admission and fence old writer snapshots; new writes use new version, existing ciphertext identifies old version and can be decrypted with authorized historical key. Mixed key versions permitted (not mixed schema versions), no lazy unbounded rewrite on reads. P0 bounded offline re-encryption as explicit maintenance plan governed by ADR-090–099 with verified backup, source/target permitted key versions and protected domain, preflight key availability/limits and authenticated decrypt/reseal, atomic step, no plaintext intermediate SQL/temp/backup, preserve RecordID/CreatedAt/ExpiresAt and logical UpdatedAt; fresh Revision when protected envelope rewritten under ADR-095, invalidate handles/Watch scope as applicable. Unknown commit reconciled, no automatic re-encryption replay/new nonce reuse. Large/resumable re-encryption P1 separate qualification. Key-only transition records safe manifest/history, independent from schema migration unless codec changes.

Before retiring ability to decrypt old key, inspect live ciphertext, retained expired rows, staging, WAL/backup/export/recovery dependencies and required retention; report counts/remaining dependencies, verify restore with eligible key policy, explicit authorization for retirement/destruction. Do not automatically delete keys after current database rotation, don't make irreversible actions based only on row counts. If key compromised, rotate and coordinate app incident response; old copies already obtained may remain decryptable, rotation cannot undo exposure. For restored/cloned DB preserve source AAD identity only in explicitly authorized recovery mode, fresh writer key/usage reservation policy, verify restore generation/CAS and product anti-resurrection; new DB identity import requires authorized re-encryption, not ciphertext copy with different AAD. Restore older credentials/tokens can resurrect authorization, handled by application invalidation/revocation not storage CAS alone.

### 27.7. Index and query behavior; Blind Index P1

P0: reject ordinary primary/secondary/unique/composite/multikey/FTS index, range/sort/group, equality filter, pattern search and arbitrary path extraction on protected fields or descendants. No plaintext shadow columns, no automatic decrypt-and-full-scan, no deterministic encryption or ciphertext equality semantics. Record ID and non-secret metadata may remain indexed (classification responsibility); encrypted payload may be found using approved public identifier, then explicit reveal. Structural presence/null filters on protected data excluded baseline (can leak), optional later policy. Application-owned high-entropy token verifier field may be explicitly ordinary indexed digest under independent key and policy; not transparent encryption search. Query cursor, explain, diagnostics and error must not contain secret plaintext or derived sensitive verifier values.

P1 optional Blind Index for narrowly scoped exact equality: candidate full-length HMAC-SHA-256 of canonical typed normalized value, independent key/domain separated by DB/collection/field and index contract version (no RecordID in equality scope), computed in trusted Go before SQL, only keyed digest stored in indexed projection, ciphertext remains randomized. Query computes same digest; confirm candidate matches with authenticated decrypted value/canonical comparison before returning if enabled (collision/normalization correctness); no generic unique guarantee until collision/conflict/rotation semantics qualified, initial candidate nonunique equality only. No ranges/order/LIKE/full-text/prefix, no cross-scope linking by shared key. Equality/frequency, null/presence, query/access patterns and length can leak; low-entropy values susceptible to guessing if key/service compromised; not anonymous/zero knowledge/homomorphic. Explicit per-field opt-in and threat assessment, never default for MFA seeds, passwords or private keys. Key separation and rotation (bounded controlled rebuild, no mixed-key false negatives/unique holes, cutover atomic), index consistency transaction, no data leakage via metrics/bind logs, qualification before release. If cannot meet threat model, don't add index.

### 27.8. Backup/export, logs, diagnostics and memory

Physical backup: protected fields remain ciphertext, ordinary data/catalog/index metadata not encrypted by field codec; protect entire backup artifact with approved external/optional qualified streaming authenticated encryption and independent key policy as required by product; no promise DB field encryption alone protects backup. No plaintext key material beside backup. Exact Backup/Restore artifact formats, consistency, manifest/authenticity, key access and restore/clone semantics to be separately approved (§28); no unencrypted export of protected fields through ordinary public export. Logical export default redacts/omits protected values explicitly with manifest marking omissions/non-restorable as full backup, or explicit ciphertext-preserving recovery export with source IDs/AAD/key references and compatible import contract; no silent zero values. Plaintext export excluded stable P0 library path, future only separate reviewed authorized workflow if needed, not debug flag. Recovery export is not interchangeable with portable plaintext data. Import to different identity reencrypt with explicit authorization, no raw secret in logs, temp spool, migration artifact. Avoid writing keys to backup manifests; key ID/version metadata can be sensitive and redacted in user diagnostics.

Redaction by construction: safe structured error taxonomy (KeyUnavailable, KeyPolicyViolation, DecryptionFailed/IntegrityFailure, ProtectedFieldQueryUnsupported, SecurityPolicyViolation; candidate names), no SQL bind values, raw driver error that may contain inputs, URI credentials, key bytes, decrypted payload, ciphertext/verifier dumps or secret IDs as unrestricted labels. Preserve cause only through internal sanitized policy boundary, no leaking error via fmt/wrapping. Watch ChangeSet metadata only per ADR-083, diagnostics counters bounded labels (failure classes, key-policy readiness, rotation counts/remaining, crypto latency) without record/secret identifiers by default, health not full audit or access log. Application owns auth audit, access decisions, external signals; no full payload/audit key logging. Explicit plaintext reveal affects application trust boundary; returned values may leak through user code. No claim secure deletion after TTL/Delete/VACUUM, ciphertext/old plaintext may persist in WAL/freelist/backup/SSD; encrypt prospectively before first write, migrating an existing plaintext database requires separately planned sanitized destination/data retirement/recovery policy, no claim in-place encryption erases old copies. Secure memory hardening by deployment (swap/dump restrictions, process privileges), bounded secret retention and best-effort cleanup; no universal Go RAM erasure guarantee.

### 27.9. Qualification and source references

- Linux permissions/ACL/path alias/symlink/hardlink/ownership/pre-existing insecure files and race attacks under supported threat model, WAL/SHM/temp/backup permissions, handling unsupported VFS/driver defense controls, injection/unsafe query/JSON/DSN, resource/size/cancellation. Verify no hidden plaintext in SQLite parameters, DB/WAL/journal/temp/index/backup test canary bytes for protected fields (test evidence not proof of absence across all possible environments); public metadata explicitly remains.
- Known-answer/roundtrip AEAD, nonce randomness/size and usage accounting including failed attempts/restart/restore/clone, malformed/truncated/oversized ciphertext, wrong key/version, corrupt tag/AAD, cross-record/field/DB ciphertext swap, absence/null, unsupported algorithm, moved/renamed field stable ID, rollback threat documented. No bogus assertions of anti-replay, key-memory wipe or audit security.
- P0 typed protected field JSON/fmt/error/log/telemetry/query cursor/export/exceptions, no plaintext fallback or false typed values, no secret query/unique/FTS, CAS/Tx/TTL/migration/unknown outcome, key provider missing/wrong/revoked/expired, no network resolution in writer, concurrency/refresh/rotation and restore historical keys, failure policy, key retirement blockers, startup/readiness and independent DB isolation. app-level authorization/revocation checks separate.
- Resource benchmarks crypto encode/decode, plaintext/ciphertext overhead, CPU/RAM, batch/rotation WAL/IO and key snapshot startup vs standard profile; acceptance and numeric thresholds relevant Core/QA. P1 blind index leakage and equality/normalization/collisions/rotation/cutover and provider/envelope/resumable tiers separately qualified. No production key policy, actual provider implementation, encrypted backend or PoC approved here.
- References: [Go crypto/cipher](https://pkg.go.dev/crypto/cipher), [OWASP Cryptographic Storage](https://cheatsheetseries.owasp.org/cheatsheets/Cryptographic_Storage_Cheat_Sheet.html), [OWASP Password Storage](https://cheatsheetseries.owasp.org/cheatsheets/Password_Storage_Cheat_Sheet.html), [SQLite SEE](https://www.sqlite.org/com/see.html), [SQLite temporary files](https://www.sqlite.org/tempfiles.html). Official documentation informs candidate design; pinned ncruces/Go behavior, host permissions and actual go-iosecrets contracts require verification before implementation.

### 27.10. Accepted ADRs

| ADR | Decision | Status |
| --- | --- | --- |
| ADR-100 | Explicit threat model and layered security; application auth/RBAC, independent trust domains; full-file encryption separate research/OS deployment, no false guarantee | ACCEPTED |
| ADR-101 | Secure filesystem ownership/path/sidecar/temp/backup baseline, typed SQL/AST validation, restricted driver features and bounded inputs | ACCEPTED |
| ADR-102 | P0 schema-declared protected fields with explicit reveal/redaction/SecretRef semantics; no implicit plaintext fallback or public secret exposure | ACCEPTED |
| ADR-103 | Versioned standard AEAD codec (AES-256-GCM candidate), canonical stable-context AAD, nonce and global key-use policy, atomic integration | ACCEPTED |
| ADR-104 | Injected key provider, separated keys/Database domains and optional go-iosecrets resolver adapter; no raw key persisted or unbounded remote calls under writer | ACCEPTED |
| ADR-105 | Explicit active/historical key lifecycle and bounded P0 re-encryption, fail closed on key/crypto errors; P1 advanced KMS/envelope/resumable rotation | ACCEPTED |
| ADR-106 | No ordinary indexes/filters/sort on protected fields; optional equality-only Blind Index separate P1 with leakage and rotation qualification | ACCEPTED |
| ADR-107 | Reversible secrets vs external references vs password/token verifiers; auth and revocation business policies app-owned, no built-in Vault/IAM | ACCEPTED |
| ADR-108 | Confidential backup/export/recovery boundaries, privacy-preserving Watch/errors/metrics, no secure erase or Go memory zeroization guarantee | ACCEPTED |
| ADR-109 | Security qualification across file/driver/crypto/rotation/CAS/TTL/restore and performance; fail-closed readiness and documented limitations | ACCEPTED |

Next: Backup / Restore / Logical Export / Recovery (раздел 28).


## 28. Backup / Restore / Logical Export / Recovery — архитектурное решение

Дата: 2026-12-31. Статус: ACCEPTED — владелец утвердил ADR-110–119. P0 scope accepted; concrete APIs, formats, limits and pinned driver behavior require qualification. No implementation/PoC/sprint authorization. Builds on ADR-013–014, ADR-020, ADR-050–079, ADR-080–109, especially restore-generation, absolute TTL, fail-closed opening, key policy and migration recovery artifact.

### 28.1. Four different operations and responsibility boundary

- Physical Backup: complete, consistent, restorable snapshot of one persistent Database (system catalog, namespace/collection/record data including retained expired rows, SQL indexes, migrations, ciphertext, metadata). No independent namespace/collection physical backup and no cross-Database atomic snapshot guarantee.
- Physical Restore: recover an explicitly chosen verified snapshot into an isolated destination, or explicitly authorized replacement of a stopped Database, not automatic rollback/fallback.
- Logical Export/Import: versioned engine-independent canonical document stream, schema/catalog/index descriptors and identity metadata; import reconstructs physical layout and indexes using approved schema and codecs. Portable redacted export is not a full restore artifact; ciphertext-preserving recovery export distinct and scope/omissions explicit.
- Recovery: normal SQLite crash/WAL recovery first; corruption, missing key, incompatible format, insufficient disk and unknown commit outcomes are separate cases. No automatic repair/salvage/reset. Library supplies local operations and evidence, not scheduler, cloud storage, replication, retention service or distributed backup system. Applications/orchestrators own schedule, off-host storage, retention, access/audit, tested RPO/RTO and cross-service coordination.

### 28.2. Consistent physical backup

SQLite Online Backup API primary candidate through pinned ncruces integration, bounded page steps, distinct bounded source/destination connections, explicit context/deadline/retries/progress, proper finish and destination close. SQLite can restart copy on concurrent source updates, so avoid promising a snapshot at invocation timestamp or bounded completion under sustained write load. Successful artifact is one consistent committed database image; manifest source metadata must be read from final isolated snapshot, record start/end window and capture method; exact point requires proven read snapshot or quiesced source. Never copy a live main file alone, delete sidecars, or implement own incremental WAL replay. A bounded quiesced backup mode uses common maintenance gate, drains competing operations and captures exact source state (mandatory for migration), no normal admission during it; online mode allows ordinary CRUD with explicit resource/latency policy, serializes conflicting heavy maintenance (migration/restore/re-encryption), cancellation and busy/locked bounded. Abort rather than stall indefinitely or weaken durability. Qualify page-size, WAL, source/destination fsync behavior, no dependence on missing sidecars, close and reopening standalone artifact. VACUUM INTO is alternative research, not P0 dependency. Multiple databases are separately captured unless the application establishes a coordinated quiesce/checkpoint boundary.

### 28.3. Artifact and publication

Candidate local immutable bundle directory per BackupID: manifest.json, data.sqlite (or separately qualified protected container), optional safe verification receipt. Manifest version, BackupID, artifact kind and completeness, source DatabaseID, storage incarnation/generation, source format/schema/catalog/index/codec fingerprints read from snapshot, required key references/versions (never raw keys), method, start/end UTC and consistency scope, engine/library build/version, payload sizes and SHA-256, confidentiality policy, status/verification evidence. No plaintext secret metadata; sensitive IDs access-restricted. Hash detects accidental damage but not hostile replacement; trusted expected digest/authenticated manifest or independently qualified authenticated wrapping and trusted source needed for untrusted transport. Do not promise tamper protection using self-contained SHA alone. No automatic plaintext backup of classified ordinary fields if policy requires encryption; require caller-provided secure staging/transport or qualified external wrapper, fail closed. No archive traversal or arbitrary names; restrict paths/permissions/symlinks/hardlinks, size limits and decompression bounds.

Write only to private staging on target filesystem; verify close/checksum/standalone open, fsync required files/directories, publish by qualified atomic no-replace rename of complete bundle and fsync parent. No mutable latest file, no overwrite by default. Failure/cancellation leaves no verified published backup; ambiguous publication after rename/fsync failure is reconciled by BackupID, not blindly retried or deleted. Partial staging never listed as complete; controlled cleanup only owned artifacts. No claim cross-filesystem rename atomic. Local creation P0; transport/storage via caller and existing integrations after qualification, reverify after transfer.

### 28.4. Verification

Separate states for captured, verified, restore-tested, failed and publication-unknown (exact type names candidates). Verify expected artifact trust policy, byte size and hash, bounded read-only/isolated open, SQLite integrity_check and foreign_key_check (where applicable), catalog/format/schema/index fingerprints, strict row/codec/identity/TTL/uniqueness invariants, protected envelope and authorized historical key availability/authentication (including retained expired ciphertext when relevant). A structural-only check with unavailable keys is explicitly not full verified/ready. Migration/replacement gate requires full verification and isolated restore rehearsal matching approved policy and exact snapshot; periodic operational drills recommended. Report stage-specific errors/redacted counts without arbitrary driver content. A checksum or quick_check alone is insufficient. Verify against expected external app/schema contract; database content cannot authenticate itself.

### 28.5. Physical restore and lifecycle

Default RestoreToNewPath: private staging, refuse existing targets/source alias, validate manifest/trust, supported format/key policy, available space; copy/decrypt under policy, verify; prepare fresh persistent restore-generation before writable normal Open, require app recovery acknowledgement for security-sensitive DB; publish only fully staged destination, no mutation of original or backup. Same DatabaseID/NamespaceID/CollectionID/RecordID and protected AAD identities preserved for explicitly authorized recovery. A simultaneous independent writable clone has a new DatabaseID and must use logical re-encryption import; recovery rehearsal remains isolated/fenced and never serves prod traffic.

ReplaceExisting is explicit destructive plan: preflight exact target identity and last-known state, acknowledge post-snapshot data loss, preserve verified old state where healthy (otherwise quarantine intact DB/WAL/SHM evidence), stop owner/drain all handles and competing maintenance, prove cross-process exclusive ownership, stage/verify new generation on same filesystem; controlled recoverable cutover with durable phase/identity markers, not replace live .db beside old WAL. Candidate owned generation directory, or explicitly qualified journaled offline replacement for existing path; exact mechanism selected in CORE-006; refuse if exclusivity/crash safety cannot be established. Never delete old sidecars manually to make restart succeed, retain prior generation until explicit verified activation/retirement. On crash reconcile stage/active generation using durable cutover metadata, no guessing, no automatic restore of older backup. On failed validation keep unavailable/quarantined, not Ready. Old application binary compatibility or explicit forward migration required; no implicit downgrade. Recovery artifacts immutable, no direct in-place open of backup for writes.

### 28.6. Restore identity, CAS, TTL and security

Persistent fresh UUIDv7 StorageGenerationID for each authorized restore/replacement (qualified non-reuse contract) separate from stable DatabaseID and runtime Watch epoch. Effective public Revision candidate combines persistent generation plus opaque per-record mutation token; snapshot can preserve internal stored tokens but all stale effective revisions from before restore rejected, including unaffected records, without bulk rewriting ciphertext. Never use restore generation bound to backed-up historical counter alone; generate new on staging, persist before activation; no guarantee against out-of-band file rollback or attacker rolling back external trust. If same-identity recovery at another location, fence original writer; key usage reservation/active writer policy external to snapshot, fresh qualified reservation or fresh key version, do not reset nonce accounting. Absolute ExpiresAt, CreatedAt and logical UpdatedAt preserved, current trusted time determines visibility, not backup time; strict TTL fails closed when time trust unresolved. Restore cannot magically know post-snapshot revocations/consumed codes/deleted records: application must invalidate/reconcile security epochs, tokens, sessions, revocation and external effects before writable Ready. No replay of Watch, new runtime epoch and resync, stale handles/cursors invalidated. Same data identity vs independently writable clone explicitly distinguished.

### 28.7. Logical export and import

P0 streaming, versioned documented manifest and records candidate UTF-8 NDJSON (one bounded record/object per line; exact canonical number/time/binary/custom codec rules, duplicate JSON key rejection, explicit missing/null semantics). Per collection descriptors, stable identity, required codec/schema/index manifests, record metadata, completeness, row counts, content digests; no SQL dump, raw SQLite internals or opaque Go serialization. Full export from consistent single read snapshot with bounded duration/space/WAL pressure, or quiesced exact snapshot; selection explicit Database/Namespace/Collection, report omitted scopes/dependencies and expiry mode. Default portable export omits/redacts protected fields with explicit per-schema omission markers, no plaintext, never advertised as complete recovery. Default include logical nonexpired records at declared trusted snapshot reference, explicit recovery export may retain physically expired rows with absolute deadlines and ciphertext. Redacted export import only with explicit mapping/defaults/reprovisioning approved by caller and strict validation, never fabricate required secrets. Recovery export explicitly preserves ciphertext/source AAD IDs and historical key references; same-identity recovery validated accordingly, new-identity clone requires authorized decrypt/reseal before any SQL write with destination key/AAD. No general plaintext protected-field export P0.

Import default create new isolated Database, validate artifact trust, versions, descriptors, size/record depth, identities, registered codec/schema, duplicate IDs and all constraints. Rebuild derived indexes from authoritative records, preserve exact logical values and metadata permitted by mode, new restore generation/revisions as required. Streaming bounded transactions permitted in private staging, never partially visible as live Database; final validation then qualified publication. Unsupported version, schema conflict, missing keys, duplicate ID or integrity failure fail closed; no ignore/overwrite/upsert-by-default. P0 no arbitrary merge into live DB; selective transfer into existing database or resumable large imports can be separately designed P1. If preserve original identity, enforce recovery fencing; independent clone new DatabaseID and explicit identity mapping, not silent copying of encrypted AAD. No cross-database atomicity.

### 28.8. Recovery, diagnostics and qualification

Normal crash: SQLite standard recovery using intact DB/WAL set; validate format and safe readiness, no homemade WAL parser. Uncertain commit: reconcile using existing transaction/migration identity contracts; backup not proof of an individual commit acknowledgment. Corruption: deny ordinary writes/unsafe reads, quarantine evidence incl. sidecars, inspect bounded read-only copy; prefer verified backup restored to new path. Best-effort salvage via upstream SQLite recovery tooling is separate P1 research/manual forensic workflow; can resurrect deleted records or return defective data, never automatically Ready or serve as trusted backup. Missing keys -> KeyUnavailable with metadata-only Inspect allowed, incompatible format -> compatibility error and explicit recovery/migration; disk errors -> preserve state, avoid retries that mutate source. No automatic empty DB creation or fallback to older generations.

Proposed P0 API separation: Backup/VerifyBackup/PlanRestore/Restore/Export/PlanImport/Import/InspectRecovery, typed options/results, context, stage/status, progress, bytes/page/record counters, safe errors/health and immutable operation ID; candidate signatures only. Qualification: concurrent multi-collection writes, TTL/cleanup/crypto/migration/backup interleavings, busy/deadline/cancel, high write restart/starvation/WAL limits, 1k/10k/100k+ and actual workload, memory/disk/IO/latency and recovery time; fault injection ENOSPC, write/fsync/rename/close failure, kill at every publish/cutover boundary, unknown outcome, interrupted export/import, missing WAL, corruption/truncation/hash or manifest substitution, wrong identity/key/auth tag, wrong/unknown format, stale CAS/cursors/handle, expired rows and clock trust, security credential resurrection, nonce reservation after restore, isolated recovery and new identity import, amd64/arm64 portability with pinned driver. Verify old generation remains intact and no partial artifact/target can become Ready. Numerical limits, RPO/RTO targets by product, reproducible evidence at relevant Core/QA. No managed remote service, incremental/differential backup, PITR, replication or automatic failover in P0; independent P1 assessment if measured need.

References: [SQLite Online Backup API](https://www.sqlite.org/backup.html), [Backup API semantics](https://www.sqlite.org/c3ref/backup_finish.html), [SQLite PRAGMA checks](https://www.sqlite.org/pragma.html), [SQLite corruption recovery limitations](https://www.sqlite.org/recovery.html). pinned ncruces access and actual filesystem guarantees require qualification.

### 28.9. Accepted ADRs

| ADR | Decision | Status |
| --- | --- | --- |
| ADR-110 | Separate physical Backup/Restore, logical Export/Import and Recovery; local Database-level contracts, app-owned scheduling/retention/RPO/RTO | ACCEPTED |
| ADR-111 | Consistent complete physical backup via qualified SQLite Online Backup API; bounded online and quiesced modes, no live .db copy | ACCEPTED |
| ADR-112 | Versioned immutable artifact/manifest, bounded secure staging, durable no-replace publication and explicit authenticity policy | ACCEPTED |
| ADR-113 | Explicit verification levels, independent integrity/schema/codec/key checks and restore rehearsal; no false complete/verified status | ACCEPTED |
| ADR-114 | Restore to new path default; explicit offline replacement with fenced ownership, crash-recoverable cutover and retained previous evidence | ACCEPTED |
| ADR-115 | Fresh persistent restore generation fences stale CAS; absolute TTL, Watch resync, app-owned revocation/anti-resurrection, external key usage policy | ACCEPTED |
| ADR-116 | Versioned portable streaming logical export, explicit selection and completeness; redacted vs ciphertext-preserving recovery, no plaintext protected fields | ACCEPTED |
| ADR-117 | Validated staged import with schema/codec identity, rebuilt indexes, explicit recovery vs independent clone; no live implicit merge | ACCEPTED |
| ADR-118 | Normal WAL recovery, explicit corruption quarantine and verified restore; salvage/not-ready separate P1, no silent reset | ACCEPTED |
| ADR-119 | Fault/compatibility/security/resource qualification, operation reports and app-owned restore drills; incremental/PITR deferred | ACCEPTED |

Next: IOFabric integration (раздел 29).



## 29. IOFabric Integration — архитектурное решение

Дата: 2026-12-31. Статус: ACCEPTED — владелец утвердил ADR-120–129. Builds on §4/§10, ADR-011–119. We design an embedded reusable database, not a DVUE service runtime. Dependency tiers accepted; candidate adapter APIs, versions and release gates require qualification. Do not initialize modules, modify upstream libraries, launch PoC or execute roadmap tasks based on this discussion.

### 29.1. Dependency architecture and release evidence

Exactly one mandatory IOFabric root dependency: **go-ioerrors**. Go standard library and qualified SQLite driver (ncruces selected) provide engine, context, crypto and IO. Root must be independently usable via programmatic options, Create/Open/Close, native Tx/CRUD, TTL/maintenance, backup/import/restore, Inspect and explicit injected key/telemetry interfaces; no HTTP server, runtime graph, YAML, default secret resolver, OTEL SDK, network exporter, workflow engine, IAM or artifact backend required. P0 protected-field encryption when configured requires qualified key-provider policy, not a particular external library. A first-class supported adapter can be P0 deliverable while its dependency remains optional for root consumers. P1 Watch remains separate and never becomes IOSignal telemetry.

Source basis: December 17 go-libs inventory (10 repositories, 28 go.mod; PROJECT_STATUS.md and MODULE_VERSIONS.md); this discussion re-read README and go.mod from seven published-release commit snapshots in GitHub mirrors. Candidate versions from that evidence, not fresh GitLab tag/ZIP validation or locked go.mod. Canonical existing module paths are gitlab.p0w.ru/adm/go-libs/<library>, not mirror imports. Module path, final toolchain and versions of go-ioedb await Foundation qualification. Evidence for remaining three libraries is the dated inventory, exact mirror commits unavailable on this turn; do not treat as new upstream audit.

| Existing library | Candidate root release | Proposed dependency tier |
| --- | --- | --- |
| [go-ioerrors](https://github.com/dshkandevich/go-ioerrors/tree/b7e78f9e10c343113816b3a98635272ef5871b74) | v0.1.1 | Mandatory root; stdlib-only |
| [go-iohealth](https://github.com/dshkandevich/go-iohealth/tree/c0000327cfbff8359c657e9a3bbfaf238937870f) | v0.1.0 | Optional first-class P0 health adapter |
| [go-ioruntime](https://github.com/dshkandevich/go-ioruntime/tree/45d00e6a6c2c) | v0.1.1 | Optional first-class P0 lifecycle adapter |
| [go-iosignal](https://github.com/dshkandevich/go-iosignal/tree/59029ad590d7) | v0.2.9 | Optional first-class P0 telemetry adapter; explicit opt-in |
| [go-ioresource](https://github.com/dshkandevich/go-ioresource/tree/3de12c8833637eb48a7204855cc404e20f3690ee) | v0.1.0 | Optional first-class P0 resource persistence adapter |
| [go-iosecrets](https://github.com/dshkandevich/go-iosecrets/tree/1c6ee93b1b3e43a7029e89350e68d038c72265ac) | v0.1.0 | Optional first-class P0 resolver adapter (not KMS/AEAD) |
| [go-ioconfig](https://github.com/dshkandevich/go-ioconfig/tree/b323799290bc) | v0.1.1 | Optional composition/mapping at application boundary; separate adapter if reusable mapping warrants it |
| go-ioiam | v0.1.2 (inventory) | Application-owned; not EDB core or initial adapter |
| go-iocentrix | v0.4.1 (inventory) | Application-owned durable orchestration; not EDB dependency |
| go-ioartifact | v0.1.0 (inventory) | Application-owned artifact publishing, optional future bridge after qualification |
| go-iocentrix-admin, go-ioauth, go-ioevent, go-ioflow and related future components | not validated here | No mandatory or initial adapter dependency; evaluate real contracts/use cases later |

Do not import go-ioruntime into root: its released go.mod already requires config, errors, health, secrets and iosignal (v0.1.0 in that manifest) plus transitive SDKs/YAML. IOSignal root v0.2.9 includes OTel packages; no need to force that into a tiny embedded utility. go-ioconfig requires YAML/fsnotify plus secrets/errors; go-ioresource requires errors and YAML. These are valid in their scopes, not necessary in generic data storage. Optional adapter modules may themselves have transitive requirements; no promise that choosing runtime adapter means health/telemetry SDKs will never be in the module graph.

### 29.2. Physical module isolation and dependency direction

Candidate layout: root go.mod and package ioedb; separate nested Go modules integration/health, integration/runtime, integration/telemetry, integration/resource, integration/secrets (each owns go.mod, tests, version and public docs). integration/config only if a real reusable IOConfig-specific contract justifies it; otherwise typed programmatic Options and application composition/example suffice. No root imports of integration packages or their upstream dependencies, no reverse adapter dependency, no implicit adapter bundle import, no build tags to mask mandatory module graph, no global init registering provider, runtime or network output. A mere folder in the same root module does not isolate go.mod/module resolution requirements. Both adapter and application import root; adapters must not need internal raw SQL/unsafe bypass. Use minimal explicit interfaces for owned DB capabilities; no framework service locator. Avoid adapter-to-adapter dependencies unless actual contract requires and versions separately qualified.

Release independent nested modules only after compatible root published, with compatible version matrix, exact tags e.g. integration/health/v0.1.0 (candidate, not issued), stable import paths, GOWORK=off cold consumers, no production replace/workspace checkout shortcuts. Go module MVS selects actual combined graph: verify compatibility with app versions, especially runtime + IOSignal and standalone vs transitive dependency combinations. Current mirrors show canonical private GitLab module paths, so publication/discovery authentication and checksum gates must be proven at relevant release, not inferred from mirror source. Foundation provides criteria; no new dependencies pinned in Git today.

### 29.3. go-ioerrors — mandatory P0

Use existing semantic error frame, standard Go errors.Is/As/Unwrap, stable Code, built-in Kind taxonomy, explicit tri-state RetryHint, safe PublicView. Map typed SQLite result codes at engine boundary to semantic domain conditions, not error-text parsing. Preserve sanitized necessary cause/classification; never wrap raw secret-bearing diagnostics into public or normal telemetry; PublicView is explicit projection, not heuristic redactor and Error() is internal diagnostic string. Use common codes where semantics match and EDB-specific codes for material distinctions (candidate: EDB_REVISION_CONFLICT, EDB_COMMIT_OUTCOME_UNKNOWN, EDB_STORAGE_FULL, EDB_CORRUPTION_DETECTED, EDB_KEY_UNAVAILABLE, EDB_DECRYPTION_FAILED, EDB_SCHEMA_INCOMPATIBLE, EDB_RESTORE_REQUIRED). No new Kind, no raw DSN/SQL/bind values/keys, no HTTP/gRPC/Temporal mapping in DB root. Retry hints do not authorize actual retry: only bounded safe engine/admission retries per ADR-050–059; read cancellation terminal; CAS failure requires reread/recompute caller policy, unknown outcome must reconcile, no auto replay of writes or generic retry wrapper. Preserve context cancellation/deadline distinction and rollback/unknown commit result; stable error catalog and safe details used by every adapter.

### 29.4. Health and Runtime — application-owned lifecycle

Core owns its intrinsic state machine (created/open/closing/closed, safe admission, in-flight drains, maintenance/TTL workers, DB resource state; exact names candidate), controlled Close and context; basic HealthSnapshot/Stats/Inspect or equivalent typed bounded diagnostics available without iohealth. No library-owned HTTP endpoint or monitoring loop. Health adapter converts snapshots/checks into caller-registered iohealth.CheckSpec/CheckFunc, uses stable per-instance names, no auto registration/global engine. Startup checks required schema/format/key/durable storage readiness; readiness refuses incompatible/unknown/corrupt/key-unavailable/maintenance-admission state when operation unavailable; local disk pressure or backup freshness may be degraded depending application policy. Liveness describes process and must not automatically restart a process for recoverable DB fault. No full integrity_check, checkpoint, backup, file repair, or key/network resolution on every probe; separate bounded diagnostic operation. iohealth v0.1.0 on-demand evaluation, Status vs Passing, no monitoring/repair, cooperative cancellation and no guarantee of stopping arbitrary blocked callbacks. Independent DB health and optional/required aggregation selected by app.

Runtime adapter wraps caller-owned or factory-owned Database (one explicit lifecycle owner), Start validates and opens exact existing path (creation separately authorized), dependencies e.g. keys ready before protected DB; Drainer withdraws admission and drains active operations; Shutdown invokes one idempotent/defined Close, waits workers/checks according to accepted lifecycle, reports incomplete close instead of falsely stopped. Do not start duplicate TTL/maintenance workers in runtime if already DB-owned; external scheduler may request bounded operations only. Stop order app users/controllers first, DB second, keys/telemetry provider later as required. No runtime.Init or process signal handler inside DB. Runtime v0.1.1 supervises local tasks, not durable execution; Stopped terminal, new Runtime for restart. Reload classification: programmatic supported bounded tuning (after qualification) can prepare/commit/rollback; immutable path/engine/durability/schema/crypto policy changes require explicit maintenance or restart, never auto switch DB through YAML. Migration/restore/rotation not general runtime rollback. Config/secret reload publication is distinct from DB apply; failure leaves explicitly reported state; no automatic rollback of their already published snapshots. No external callbacks capable of reentry/blocking inside writer; respect admission and lock ordering.

### 29.5. IOSignal telemetry

Root provides opt-in small telemetry observer contract/counters/snapshots or equivalent explicit hooks; no-op default without OTEL SDK. Adapter receives caller-owned iosignal runtime, translates stable operation categories, bounded durations, outcomes and safe attributes into traces, metrics and structured logs; no Init/Shutdown/Flush of global/shared telemetry from DB. App controls transports/config/sampling, collector/Alloy, export, logs backend. Use existing IOSignal capabilities, not a new go-iologs dependency. Candidate counters/metrics: operation latency/count by stable operation/outcome, writer wait, reader/writer pool/admission, known commit/rollback/unknown outcome distinct, WAL/DB/maintenance sizes, cleanup/backups/restore/migration outcomes, crypto failure classes and key readiness (not key IDs), slow operation category without SQL, health. Restrict cardinality: no record IDs, arbitrary names/paths, ciphertext/plaintext, DSN, query/bind data, error strings; explicitly allowlisted bounded dimensions; do not rely solely on IOSignal denylist. Context correlation optional; avoid holding transaction writer while arbitrary observer/exporter calls or synchronous network I/O; collect bounded metadata and publish outside critical sections, failure/drop/panic contained, no durable state outcome depends on telemetry. No observer-owned hidden queue in default root. Telemetry separate from ADR-080–089 Watch/ChangeSet, resource events, durable outbox and audit; no semantics of delivery from spans/logs. Generic IOSignal SQL adapter not mandatory: December 17 inventory records SQL F-05/F-06/F-12 open; do not use wrapper around pinned ncruces until independent result/transaction/cancel/driver-extension/backup API compatibility qualified. Recheck actual selected versions and known findings; no claim all current issues persist or are fixed.

### 29.6. go-ioresource first-class persistence adapter

go-ioresource remains pure domain contract: frozen typed Descriptor/Registry, immutable Resource values, definition/status/ownership/lifecycle, canonical hashes, validation result, independent revision/generation/version tokens, CommitGuard and Resource Event V1. go-ioedb supplies storage, Tx/CAS, typed collections, indexes, TTL, backup; adapter owns mapping between contracts, not controller/business state, orchestration, IAM, transport, external effects. Generic Data/Collection must not require every record to implement resource contracts.

Candidate resource store: explicit descriptor registration and typed codec for lossless definition/spec/status/ownership/lifecycle and revision history/tombstone as applicable; mappings ResourceID to stable RecordID where qualified or explicit mapping, unique logical address incl. full scope and type per resource model, no automatic TTL of authoritative resources/history, explicit deletion/finalizer guard and domain retention. Verify canonical rehydration/roundtrip/strict codecs and hash stability; never assume generic JSON serialization captures unexported immutable fields. Do not change go-ioresource contract to persist; use supported codec APIs; if missing, separate upstream change request. Resource versions (RevisionID, Generation, StatusVersion, OwnershipVersion, LifecycleVersion, schema Version) stay independent from EDB row Revision/StorageGeneration. Under one managed WriteTx: read current authoritative resource, evaluate all populated CommitGuard conditions and unique logical address/creation absence against current state, preserve unrelated independently mutable parts, CAS current storage row, persist new resource and applicable immutable definition revision/tombstone, optional caller-owned event/outbox record atomically if same Database, commit known; semantic no-op no artificial event/revision. A row-level CAS can conservatively conflict unrelated concurrent updates; if supporting independent status/definition updates, re-read/re-evaluate documented domain guards and merge intended fields, never overwrite whole stale resource or auto replay unknown commit. Equal payload hash does not replace guard. Restore generation fences stale resource mutation candidates as well; adapters expose generation-bound observation/commit token in addition to original CommitGuard, including events/revision handles where applicable; never rewrite domain RevisionID just to fence stale storage. No cross-DB atomic operation.

Resource Event V1 constructed from actual accepted semantic transition, not generic Watch event; no external event considered valid before confirmed commit, unknown result reconcile from durable state/outbox; publisher/transport/durable delivery app-owned. An app needing reliable event publication writes its explicit outbox in same Database Tx with unique operation/EventID and explicit recovery policy (no exactly-once claim). Do not build generic audit/outbox subsystem in adapter; optional application extension contract only if guard atomicity preserved. Never put protected field values in ChangeSet/Event hashes/diffs/diagnostics without approved classification (canonical hashes may leak low-entropy values); descriptors and secret handling reviewed explicitly. No resource preconditions reduced to a single generic row revision. Resource Adapter is optional for applications but proposed first-class P0 implementation/qualification target, not P1 add-on.

### 29.7. Config and Secrets

Core Options and validation independent from config parser. Application uses go-ioconfig v0.1.1 for fixed defaults/YAML/env/code composition and defensive typed snapshot, converts explicit DB options, validates conflicts/limits before create/open and permitted reload. No YAML file discovery or watch in root, no config source resolution on Tx path. Avoid redundant config library. If repeated mapping requires adapter, separate integration/config module only then; otherwise documented example suffices in P0. Options/source provenance belongs app; not store secrets in config.

go-iosecrets v0.1.0 is a reference resolver (env/file/custom registered provider), successful cache and explicit Reload; failed reload preserves last-known-good, not proof key still authorized. Vault reserved, no automatic rotation/leases, no AEAD, KMS or nonce reservation contract. Optional integration/secrets converts allowlisted explicit application configured references to resolved material used by injected EDB KeyProvider/immutable snapshot. Core standard crypto/AEAD and key lifecycle/budget/encryption operation policy remain ADR-100–109; provider owns authorization, versions, usage reservation, revocation/fencing, rotation; resolver alone is not qualified production KeyProvider. Never automatically resolve a reference read from arbitrary documents. No network resolution under writer. Require provider file mode/owner/path checks beyond published file provider if needed, explicit env exposure policy, bound bytes/key format, keep key material outside DB/backup; no raw key logs or ordinary config. Explicit refresh/reopen or managed rotation after validation, fail closed for newly admitted operations if policy invalid/expired/revoked/unknown, never downgrade to plaintext. Advanced KMS/envelope/resumable key management remains standalone P1 per ADR-105; no mandatory go-iosecrets dependency for protected DB using other qualified provider.

### 29.8. Higher-level components and boundaries

go-ioiam owns identity, scope/authorization, audit/outbox and its persistence contract. EDB Namespace is storage partition, not auth tenant. App can store its own data and call IAM authorize/visibility; do not replace existing IAM SQLite/PostgreSQL backend, duplicate RBAC in EDB or claim direct EDB writes enforce IAM. Future IAM storage adapter requires separate IAM contract/gate. go-iocentrix orchestrates durable maintenance (scheduled backup, verification drills, retry-safe upload, migration approval) at service boundary; use EDB local operation IDs, acknowledge retries must be idempotent and unknown outcomes reconciled; no Temporal SDK in standard/adapter modules, no workflow or scheduler inside EDB. go-ioartifact can accept verified immutable Backup/Export artifacts via app publisher; EDB local publication and verification independent, no direct storage of external artifact lifecycle, no auto remote retention/delete; integrity reverify after transfer. Published v0.1.0 and evolving RC API/qualification differ per inventory, future bridge requires separate approval/evidence, not new release claim. ioThesa/backup products may orchestrate external transfer using their APIs with distinct credentials. go-iocentrix-admin/flow/auth/event, NATS, OTLP and transports belong at host boundary, not imported by embedded DB. No automatic migration or adoption by existing ioKeryx, ioCorax, ioKleis, ioSynodos, ioThesa.

### 29.9. Integration qualification and deliverables

Define explicit P0 adapter API requirements, independent release/version/dependency matrix and owner responsibilities in CORE-008 and QA-004 per Roadmap/TZ; FDN only verifies root dependency boundary. Source qualification includes exact released commits/tags, go.mod/Go toolchain requirements, dependency licenses/checksums, independent consumer with GOWORK=off no replace, module graph checks/go list -deps (root has only approved IOFabric dependency, no optional SDK/HTTP server or exporter unexpectedly brought by selected graph), CGO_ENABLED=0 Linux amd64/arm64 builds, measured binary size/RSS startup/read/write/maintenance with root and each adapter and combined service profile. Existing runtime may transitively select different iosignal versions: test MVS graph combinations no upgrade-by-surprise, do not modify released upstream libs silently. Adapter tests: health purity/timeout/required vs optional; runtime ownership/drain/cancel/reload and rollback readiness; telemetry nil/disabled/panic/full/slow hooks, no secrets and unknown outcomes distinct; config valid/invalid/reload/restart classification; secrets provider unavailable/wrong version/reload stale/revoked and nonce policy bounds; resource guards, ID/schema codec roundtrip, independent status/definition conflicts, lifecycle/deletion, no-op, applicable revision token semantics (full Revision History only P1-007), restore-generation stale candidate, known/unknown outcomes and same-DB atomic outbox; one app passing app-owned auth/orchestration and another standalone utility with zero optional modules. No production service access, local/test fixtures only. Roadmap, adapter release ordering, exact signatures/budgets subject to owner approval and measured qualification. No implementation authorized.

### 29.10. Accepted ADRs

| ADR | Decision | Status |
| --- | --- | --- |
| ADR-120 | Minimal root: only go-ioerrors mandatory IOFabric dependency; programmatic use and native lifecycle independent of app stack | ACCEPTED |
| ADR-121 | First-class opt-in adapters as independently versioned nested Go modules; one-way dependency, no global init, explicit release/compatibility matrix | ACCEPTED |
| ADR-122 | go-ioerrors semantic codes/kinds/retry hints, safe causes/public projection; no transport mapping or automatic unknown-outcome retry | ACCEPTED |
| ADR-123 | Optional go-iohealth adapter, bounded side-effect-free state/checks, app selects aggregation and probes | ACCEPTED |
| ADR-124 | Optional go-ioruntime adapter, one lifecycle owner, drain/close/reload boundaries; no duplicated workers or implicit migration/restore | ACCEPTED |
| ADR-125 | Optional go-iosignal telemetry adapter with no-op default, caller-owned runtime and safe bounded hooks; not Watch/outbox/audit | ACCEPTED |
| ADR-126 | First-class optional go-ioresource persistence adapter: pure domain contracts, atomic all-condition CommitGuard/CAS, independent domain/storage versions, postcommit Resource Event semantics | ACCEPTED |
| ADR-127 | go-ioconfig application boundary and explicit options mapping; separate adapter only if real reusable code warrants, no YAML/reload in root | ACCEPTED |
| ADR-128 | Optional go-iosecrets resolver adapter, explicit qualified EDB KeyProvider/key-use policy remains independent; no claimed Vault/rotation/AEAD from resolver | ACCEPTED |
| ADR-129 | IAM/Centrix/Artifact and future components app-owned; independent compatibility, security, resource and cold-consumer gate for adapters | ACCEPTED |

Historical next topic: Engine Qualification (§30), superseded by ADR-140.



## 30. Engine Qualification / PoC Design — historical architecture

> HISTORICAL ONLY: comparative candidate requirements, checkpoints C0–C8, 20% decision rule and pre-development gating superseded by [ADR-140](ADR-140.md). Original decisions preserved; applicable implementation correctness and durability retained in active roadmap. Do not execute this section.

Дата: 2026-12-31. Статус: ACCEPTED — владелец утвердил ADR-130–139. Методика согласована; конкретные pins, стенды и численные пределы подлежат фиксации в EDB-FDN-001. Только архитектурная методика; не разрешение на выполнение EDB-FDN-001, PoC, реализацию, развёртывание VM, download/build/test/benchmark, теги либо спринты. Никаких новых measurements; profiles, durations, rates and thresholds below are discussion candidates. Approved architecture ADR-011–129 is the oracle contract, not evidence of passing implementation. §13–14 remain existing roadmap and AC register; this section refines qualification before their final consolidation. Final engine/driver/versions/profile/scope requires EDB-GATE-001 owner approval after reproducible evidence.

### 30.1. Objective, candidates and qualification levels

Decision hierarchy: hard correctness/durability/security/portability gates first; then fixed product profile constraints; then measured performance, footprint, operational simplicity, dependency/upstream risk. No weighted throughput score can compensate for corruption/lost acknowledged writes. Goal select exactly one default production engine/driver, not ship a multi-provider database. SQLite + modernc remains primary candidate, not preselected winner. ncruces is the only mandatory full challenger for SQLite driver comparison, not a second production provider. bbolt is mandatory control for common semantics and cost of document/index layer, not a full production port; BadgerDB conditional control only if specific evidence on write-heavy workload warrants, go-memdb + persistence/snapshots conditional only for demonstrated unresolved RAM use case (EDB-POC-003 can be NOT_APPLICABLE with justification/approval, never fake PASS), RAM-only SQLite separate P1; Any Store v2 stays research backlog outside critical path. No new custom B-tree/WAL/LSM/ORM/SQL parser.

Separate 3 qualification levels:
1. Engine/driver vertical slice (PoC): raw DB capability probes, SQL layout/query, CRUD/Tx/CAS/TTL, minimal backup/restore/format and crypto envelope tests, error mapping and decisive fault/pressure supportability. Thin test-only harness, not a production library.
2. Core implementation conformance (Phase B/C): all P0 ADR semantics, typed APIs, migrations, complete Backup/Restore/Export/Recovery, key policy and P0 adapters. PoC cannot claim full future API compliance.
3. Product/deployment qualification: actual target filesystems/hardware/VM flush guarantees, resource budgets and security configuration; each product adopts separately. No production service/LDAP/VPN/real secrets in PoC.

### 30.2. G0 Pinning, upstream risk and capability manifest

Prior to execution EDB-FDN-001 fixes exact released Go module tags, module paths, checksums/modules graph, Go toolchain/GOOS/GOARCH, compile options, actual sqlite_version() and sqlite_source_id(), vendored engine lineage and patches, licensing/SBOM, known issues/security advisories, regression coverage, maintenance activity/upgrade plan. No floating latest, no local replace except explicitly labeled diagnostic fork (never release evidence). modernc.org/sqlite is cgo-free transpiled SQLite; documentation explicitly requires matching qualified modernc.org/libc version to selected driver go.mod; check actual MVS version with IOFabric optional combinations, no silent overrule. ncruces/go-sqlite3 documentation describes Wasm SQLite translated via wasm2go and Go VFS (older versions used wazero); pin actual variant and measure its memory, startup/locking/cancellation, don't infer overhead or correctness. Both documented backup APIs require successful qualification using controlled connection and cleanup. SQLite WAL-reset bug upstream documentation: rare corruption race, SQLite 3.51.3+ and specified older backports (3.44.6, 3.50.7) fixed. Require independently documented fix lineage in vendored code and concurrent writer/checkpoint regression; not claim version string alone proves all patches or absence of other bugs. Audit selected versions freshly before run; no version selected today. Sources: [modernc docs](https://pkg.go.dev/modernc.org/sqlite), [ncruces docs](https://github.com/ncruces/go-sqlite3), [ncruces API](https://pkg.go.dev/github.com/ncruces/go-sqlite3), [SQLite WAL-reset](https://sqlite.org/wal.html#the_wal_reset_bug), [SQLite PRAGMA](https://sqlite.org/pragma.html), [bbolt](https://github.com/etcd-io/bbolt).

Probe each actual binary/connection: CGO_ENABLED=0 Linux amd64/arm64; version/source/compile options; JSON support including strict type extraction, generated/expression/partial/unique/compound indexes as actually used, query plan, transaction mode/RETURNING if required, native typed error code, context interrupt/cancel and connection reuse, online backup API and finish/close, checkpoint and integrity/FK operations, authorizer/restricted API enforcement strategy, secure path/VFS behavior. Check per-connection effective PRAGMAs on writer/readers/recycled and backup/maintenance connection; unsupported required capability fails (unknown pragma may silently be ignored). Do not require FTS5, multikey, RAM-only, Watch, Blind Index, Advanced Key Mgmt, resumable migrations, remote storage or optional extensions for P0 engine decision. Pin feature choices in manifest. Cross-compile is not runtime test; real amd64 + arm64 required for final support claim, emulation labeled smoke, no performance acceptance based only on emulation.

### 30.3. Harness architecture / fairness

Test-only separate isolated modules/workspaces per candidate so global driver registration, MVS and binary size do not cross-contaminate; reproducible common fixture/config/seed/test protocol and coordinator. Native driver microbench (raw prepared SQL/KV, costs of engine/driver) distinct from minimal EDB semantic vertical slice (typed JSON + SQL metadata per collection, generated/projection indexes as defined by exact approved type contract, native transaction/CAS/TTL, bounded result decode). Shared oracle built independently (in-memory reference model for sequential runs and legal concurrent history / invariant checker for small histories); oracle isn't production storage and not included in timed worker. For layout, compare authoritative hybrid table-per-collection vs single-table shared collection_id baseline only to validate prior ADR-011 cost/benefit; alternate does not replace accepted design without owner decision. Include catalog/table counts (1, 10, 100, stress 500 collections), realistic size/skew and index migration overhead.

bbolt two tracks: native KV only vs equivalent minimal semantics with transactionally maintained secondary/unique/composite/TTL projection buckets, same canonical JSON encode/decode, key bounds, expiry visibility, CAS and same returned data; do not compare bare Get to filtered document query as winning result. Explicit unsupported capability in control, not zero ms/throughput or PASS. No architecture decision for control solely on quick KV results; include implementation effort/risk, write amplification, long readers and mmap/file charge. Equivalent native transactional write/ack sync settings (bbolt NoSync=false candidate; Badger SyncWrites qualification if authorized), no batching advantage hidden; report native/synthetic and equivalent comparison separately, input traces identical with precomputed deterministic schedules. Minimal wrapper time included in semantic runs; no global caches/telemetry unless separate overhead experiment. Modernc and ncruces use same SQLite version family/compile options when possible; if differ report confound, verify engine capabilities and avoid causal attribution to driver alone. Optional native C SQLite diagnostic reference only if needed and separately approved; not a deployable candidate as CGO-free mandatory.

SQLite persistent baseline on local qualified FS: WAL + synchronous FULL every committed writer, 4096-byte page, mmap_size=0, cache role profiles from §24.3, temp_store FILE or qualified equivalent, auto_vacuum NONE and auto-checkpoint 1000 pages initially, one managed writer and bounded reader pool. Verify on all physical conns/reconnect. Sweep reader 1/2/4/8 and page size 4/8 KiB/ cache only controlled secondary experiments; compare automatic vs coordinated PASSIVE checkpoint with resource and failure validation. No disabling fsync/using NORMAL for P0 ranking; alternative nondurable measurements explicitly isolated and never evidence for durable contract. Test same SQLite file across drivers only in an explicitly closed/compatible read/restore cross-check, not hot mixed driver concurrency or automatic runtime failover.

### 30.4. Environment / resource envelopes and draft acceptance targets

Candidate isolated Linux VM/bare metal qualification matrix, using planned ioKeryxOS Linux amd64/arm64 and AlmaLinux development hosts; version/kernel/FS/storage/cgroup topology and guest/host caching fixed and logged. Only disposable DEV data volumes; never touch production or use live product creds. VM profile limits (CPU/memory) are test allocations, not actual device inventory or production budgets. Source hardware profile, QEMU/Proxmox disk cache modes, host disk type, filesystem ext4 baseline / XFS server comparison, disk free reserve, virtualization, CPU governor, swap, GOMAXPROCS, GOMEMLIMIT/GOGC (if set by harness), cgroups settings, CPU IO contention, clock source and host utilization recorded. Native ARM64 performance requires actual hardware; if unavailable gate BLOCKED/PARTIAL, no equivalent claims. Avoid synthetic throttling claimed as actual eMMC; if low-end storage target unavailable mark target evidence missing. Use dedicated local storage and record host cache behavior; cold means verified process restart and separately OS cache/cold-file method in disposable env, never drop caches globally on shared host.

Draft budgets to approve/revise before PoC execution (not measured): root-only test worker (all DB overhead including Go runtime, no optional SDK) on profiles:
| Profile | VM/cgroup envelope candidate | Readers / suggested caches (§24.3) | Fixed offered mix 90/10 ops/s | Steady worker RSS target / peak maintenance RSS target |
| --- | --- | --- | ---: | --- |
| Edge | 1 vCPU / 512 MiB | 2; 2 MiB writer + 1 MiB per reader | 100 | <= 96 / 192 MiB |
| Balanced | 2 vCPU / 1 GiB | 4; 4 MiB writer + 2 MiB per reader | 500 | <= 192 / 384 MiB |
| Server | 4 vCPU / 4 GiB | 4; 16 MiB writer + 8 MiB per reader | 2,000 | <= 512 / 1024 MiB |

Additional optional sensitivity Edge 256 MiB only after measured need, not design gate now. Suggested common p95 GET <= 5 ms, indexed page <= 20 ms, single-record durable write <= 30 ms; p99 <= 20/80/100 ms respectively at fixed offered rates on qualified SSD test profile, query page 50 rows, payload 1 KiB, 3 indexes, 10k Edge / 100k Balanced and Server, steady 90/10. These are engineering targets for discussion not SLA, not guaranteed on all media; validate against representative storage and product use. Report p95/p99 per operation, actual offered and completed successful rate, queue/timeout/conflict/late/error rates. Require no lost/duplicated acknowledged writes, no unexpected errors or OOM; expected CAS/TTL/not-found/pressure outcomes counted separately, no hiding latency by rejecting load. Proposed sustained successful offered throughput >= 99% at gate profile excluding explicitly expected semantic rejections (count all); cap overload queue and return typed admission error, not false PASS. Separate long/maintenance workloads report peak RAM/time/disk/foreground disruption with budgets agreed before actual run; cumulative cgroup memory.current/peak/stat, RSS/PSS/heap and FS cache are overlapping accounting not additive. No cgroup OOM or unbounded growth; memory target not page-cache cap. Quantify app baseline/overhead in separate combined adapter profile. Disk budget targets based on measured dataset and required working space (DB+WAL+SHM+temp+staging+backup+retained old generation), do not force arbitrary ratio over input or hard WAL max. Record peak and steady and quota/failure tests; set reserve and Maintenance RTO before release. Product owner defines actual SLO/RPO/RTO, not library's generic promise. Threshold modifications after results are explicit versioned owner-approved reruns, not post-hoc acceptance.

### 30.5. Workload matrix, fixture and staged coverage

Fixed seed and versioned generator; 1k/10k/100k docs, 1M stress optional unless product requirement makes it mandatory. 256 B/1 KiB/4 KiB plus 16 KiB selected sensitivity and nested fields/nullable/absent/arrays for codec tests; same canonical content and returned row/bytes cardinality. Index 0/1/3/5 (0 only cost baseline), unique and compound, mixed skew/duplicate conflicts. Workloads: PK Get existing/missing, insert/update/delete; equality/ordered compound range/list page (limit 10/50/100, keyset/cursor), query match selectivity 0.1/1/10/100% with bounded returned results and no forced unindexed scan for comparable baseline; multi-collection atomic batch 1/10/100, CAS competing updates/ABA, long reader/short writer, constrained mixed 99/1,90/10,50/50 and pure writes; burst vs sustained; TTL with 0/10/50% expire plus churn, strict clock discontinuity and single consume; concurrent snapshot backup/restore, migration/index build and re-encryption representative small bounded steps; synthetic secret canaries/AEAD envelope. Query correctness/size limits and plan shape before performance; evaluate EXPLAIN QUERY PLAN for intended registered-index use, not brittle text match or demand index when full scan legitimately chosen. Record data distribution/selectivity, stats and inserts randomness.

App-like synthetic scenarios:
- Edge router: config objects/interfaces/routes/firewall/DHCP leases; boot read/reconcile, periodic lease update TTL, transaction applying related configuration, bounded bursts, expiry sweep. Starting 10k objects + TTL subset, no actual network/firewall changes.
- Small IdP: 500 simulated identities, sessions/challenges/code consumption, rotated tokens and protected fields (fake only); atomic single-use and expiry/restart, explicit revocation reconciliation after old snapshot restore.
- Local service: 100k catalog/jobs/metadata with 3 indexes, paginated list, update/CAS, steady churn and maintenance. Distinct multi-DB process isolation and aggregate memory case; 1M stress diagnostic only.
Do not run full Cartesian product: Gate matrix baseline per driver and profile, targeted one-factor sensitivity and risk combinations (long reader+checkpoint+write churn; TTL+CAS; backup+write; migration+ENOSPC). FDN creates machine-readable test cases with required/conditional classifications, immutable IDs, semantic expectations and scope. No skipped required scenario becomes PASS.

### 30.6. Benchmark methodology / report

Pre-generate operations/fixture outside timed loop, separate initial load/index build from steady, report startup and boot separately; no measuring test fixture creation as CRUD, no hidden differing serialization or result count. Same seed, initial DB state and trace, unique fresh worker and directory per replicate. Warmup candidate 30 s, fixed offered rate sample 120 s x 5 independent runs, sustained churn 30 min per selected driver/profile (soak 2–4 h on finalists separately subject to resource budget), use same durations and alternating/randomized run order, no hidden noisy retries, no best-run cherry pick. Cold start 5 fresh workers; optional verified separate cold cache runs, exact cache scope. Validate result correctness every timed run through sampled/bounded validation plus final full oracle reconciliation outside timed path; conformance all results checked. Measure both closed-loop saturation sweep and fixed-rate/open-loop scheduled arrival including queue wait/late/timeouts (avoid coordinated omission); measure per-operation client-observed latency, plus engine/codec/writer/commit stages, documented timing clock/histogram accuracy, raw histogram/CSV/JSON per trial, median of replicate metrics and min/max/spread; aggregate percentiles correctly from samples, not average p99. Report throughput in logical ops/s and confirmed durable transactions/s/batch record count; CPU user/system time/allocs, Go heap+GC, RSS/PSS/cgroup memory.stat and peak, disk logical payload bytes/DB/WAL/temp allocated blocks, process/block-device I/O bytes and IOPS (scope explicitly, exclude unrelated activity; write amp bytes written / logical bytes successfully committed; not SSD internal NAND write amp), binary size/build duration, recovery startup and backup time, tail latency under maintenance. Sparse/dedup/host cache confound explicitly. No proof of performance from upstream marketing microbenchmark.

### 30.7. Correctness and durability oracle / fault injection

Separate worker writing candidate DB and independent controller/oracle with durable acknowledgement journal (outside faulted filesystem; external host for guest/host power scenarios). Assign unique operation/transaction ID before invocation, record intent and expected versions/values, data invariants across collections plus transaction marker committed in same transaction where harness supports. Record which successful acknowledgement was actually observed independently, known rollback, and UNKNOWN/missing ACK distinction; not equate return timeout with known rollback. After recovery validate exact lawful state/operation history, considering later acknowledged overwrites/deletes, never ask all prior values to exist forever. Every observed durable committed effect must be represented in a legal history; transaction all-or-nothing; known rollback must have no effect; in-flight unknown may either be fully committed or fully absent (reconcile ID/marker, no auto replay). For concurrent tests use controlled interleavings/gates and small-history checker plus high-volume invariant/read visibility checks; don't infer global order just from arrival or ACK timestamp. Test reopen allowed state and absence of silent reset, stale CAS restore, schema integrity and keys/TTL; run SQLite integrity_check and appropriate FK/app invariants. Test fixture shouldn't hide driver bugs by wrapping all checks in same transaction model.

Fault levels: (A) deterministic SQL/driver/IO errors and interrupt/by phase, verify actual triggered code and which path, not fake mocking result after successful commit; (B) process SIGKILL child while live writer/read/checkpoint/backup/migration/import/cutover, independent parent observes; (C) guest kernel/VM crash or abrupt test VM stop, not graceful shutdown; record hypervisor/cache behavior; (D) approved power-loss equivalent storage fault harness (flush ordering/discard unflushed writes, torn/short writes, delayed EIO) plus on-target hardware/power testing where product requires; VM stop alone not physical power-cut proof. Distinguish application-controlled mock fail vs VFS/block layer injection and physical conditions, no claim of actual media fault unless evidenced. Do not fork/vendor modify production driver to gain fault injection silently; test-only instrumentation or isolated fault FS/block device with exact provenance and rerun unmodified binary where appropriate. No shared / production disk. Candidate fault matrix includes ENOSPC separately DB/WAL/temp/backup/destination, EIO/short write/fsync/open/close/rename failure, BUSY/LOCKED and cancellation at writer admission/SQL/commit, long reader checkpoint starvation, process kill before/at/after commit and ACK, checkpoint reset/write concurrency, partial backup publication/restore generation, import interruption, corrupt page/header/catalog/WAL or missing sidecar in disposable copy, permissions/symlink/alias, invalid schema/codec/key/tag/AAD and source/restore key-use budgets; known-key canary checks DB/WAL/temp/log/export, not proof universal absence. Strict expected fail-closed classification not silent recreate/fallback. Corruption injected may be unrecoverable; success = explicit refuse/quarantine + verified restore, not recover any arbitrary bits. No manual WAL deletion/replay or relaxing durability. Report exact seed, point hit, repetitions, matched oracle/invariants, failures and limitations; candidate minimum 100 process kills mixed seeded timings plus at least 10 hits of every reachable declared critical deterministic boundary; candidate focused 10 guest abrupt stops per selected profile where safe, actual layer test counts fixed in FDN. Repetition alone does not prove correctness; verify fault injected and relevant branch observed. Mandatory coverage cannot be replaced by random high iteration count. If platform/harness cannot exercise required layer, mark BLOCKED/PARTIAL and escalate before gate; do not claim kill PASS for physical storage power-loss.

### 30.8. Qualification stages, checkpoints and evidence

Retain previous phase IDs, refine within them (no new execution command):
| Stage | Required output / checkpoint | Scope |
| --- | --- | --- |
| EDB-FDN-001 | C0 approved qualification contract, frozen candidate pins/config, workload and AC matrix/fault plan, environments/approval | design/preflight only, separately authorized |
| EDB-POC-001 | C1 engine caps/build/runtime; C2 same hybrid vertical slice conformance (both); C3 paired metrics, layout and connection sweep baseline | modernc vs ncruces |
| EDB-POC-002 | C4 bbolt native + equivalent minimal compare; conditional Badger only with justification | control, not feature parity production |
| EDB-POC-003 | C5 explicit NOT_APPLICABLE or separately authorized RAM baseline depending on measured need | no default RAM research |
| EDB-POC-004 | C6 systematic fault/durability/cross-arch/resource/soak; C7 backup/migration/security proof of critical primitive feasibility; comparative report | decisive candidates that pass earlier gates; reject with evidence, no silent skip |
| EDB-GATE-001 | C8 decision packet mapping AC-01–18 and subcases, explicit per-candidate/target statuses, owner selection | no auto Core launch |

Checkpoint artifacts in Git under candidate docs/qualification (exact path final FDN): test contract/version/pin checksums; environment and fixture manifest; AC matrix with required/conditional, reference to harness commit/build ID and tool output; raw sanitized metrics/histograms/trace summaries, fault log and acknowledgement/oracle summary; comparison charts/table, blockers, limitations and reproducible commands. Large raw DB dumps, cores, credentials, secret fixture material, VM images, caches not Git; reference external evidence with checksum and retention if necessary. Commits checkpoints atomic, pre-sync/readback, no amend of reviewed immutable evidence or overwriting prior failures; technical status per candidate AC PASS/FAIL/PARTIAL/BLOCKED/NOT_APPLICABLE (conditional approved only); distinguish not-run from unsupported or failed. Hard gate FAIL/BLOCKED stops dependent destructive/performance stages for that candidate and reports minimal repro, permitted alternative candidate tests only within approved scope. No correction/review loops automatically. Separate actual build/release tags later; no driver installation, test VM or execution now.

### 30.9. Decision rules and accepted ADRs

Both drivers get identical shared hard-gate scope at entry. Must pass all mandatory applicable correctness/durable/security feasibility, target architecture/build/runtime, cancellation/backup/permission/disk/fault and resource gates for claim. No compensating hard FAIL with benchmarks; unresolved fix lineage, unsupported API, unverified required ARM/power/IO scenario => gate BLOCKED/PARTIAL, no production recommendation yet. If modernc passes and is within fixed resource/latency/throughput thresholds, prefer it absent a proven material benefit or operational risk that favors ncruces; proposed materiality candidate >=20% improvement in declared relevant p95/p99 latency, RSS or CPU/IO, reproducible across repeated selected representative workloads, no material regression in other mandatory budgets and no additional significant operational risk, not mandatory arbitrary speedup. If modernc fails mandatory and ncruces passes, recommend ncruces with evidence; if neither passes stop, targeted remediation or explicit redesign, don't default to bbolt based on KV numbers. If both pass and materially trade off, compare documented risks (VFS, lock/interrupt, engine/driver maintenance, version graph, upstream patch latency, deployment footprint) and present to owner; no mechanical selection. One production driver chosen, PoC test shims not general public pluggable provider. Record exact version/compile/source IDs, resolved Go graph, supported hardware/FS/durability profile, limitations, update/regression policy. Full final P0 API, P1 stages and adapters qualify in Core/QA own gates before release. No PoC or Core execution implied by approval of method.

| ADR | Decision | Status |
| --- | --- | --- |
| ADR-130 | Qualification tiers, one production engine, modernc primary/ncruces full challenger, bbolt control; conditional other research not critical path | ACCEPTED |
| ADR-131 | Exact pinning and runtime SQLite source/compile/fix provenance, actual dependency graph/security/license and required amd64/arm64 capabilities | ACCEPTED |
| ADR-132 | Isolated deterministic minimal test harness, shared independent oracle, raw-vs-semantic fairness and controlled physical layout comparison | ACCEPTED |
| ADR-133 | WAL/FULL durable baseline and verified per-connection settings; local qualified target storage, controlled one-factor sensitivity | ACCEPTED |
| ADR-134 | Edge/Balanced/Server resource envelopes and proposed benchmark targets agreed before run; no production guarantees from VM profile | ACCEPTED |
| ADR-135 | Versioned fixture/workload matrix incl. real product-like synthetic workloads, bounded query/TTL/CAS/maintenance cases and risk combinations | ACCEPTED |
| ADR-136 | Repeatable fixed-rate and saturation methodology, tail/queue/errors, cold/warm, actual process/OS/IO accounting with raw evidence | ACCEPTED |
| ADR-137 | Independent acknowledgement/history oracle; deterministic fault injection, process/VM/storage-power evidence distinct; fail closed | ACCEPTED |
| ADR-138 | Existing EDB-FDN/POC/GATE stages refined with explicit checkpoints, evidence and required/conditional AC statuses, no auto execution | ACCEPTED |
| ADR-139 | Non-compensating correctness/resource gates and reproducible materiality decision, owner-selected single driver, Core/QA remain separate | ACCEPTED |

Historical at ADR-130–139 selection time: Next was [EDB-FDN-001](../tasks/EDB-FDN-001.md) — separately authorized design/preflight task (superseded by ADR-140 direct implementation); [ROADMAP](../ROADMAP.md) and [ADR register](ADR-REGISTER.md) published. PoC is NOT STARTED; no implementation, build, benchmark or VM launch authorized.

## 31. Consolidated baseline and roadmap

- [ADR Register](ADR-REGISTER.md) contains ADR-001–217; historical statuses preserved.
- [Roadmap](../ROADMAP.md) is authoritative for 14 active P0-path items and seven independent P1.
- [EDB-FDN-001](../tasks/EDB-FDN-001.md) is authorized direct foundation implementation; review accepted and hold released; no separate PoC.
- [Backup API follow-up](BACKUP-API-DISCUSSION.md): native root Backup/Verify/Restore and Export/Import/recovery remain P0 (CORE-006); optional local scheduling/retention/policy boundary accepted in ADR-209–211; separate tooling TZ and authorization.

## 32. ADR-140 — Final SQLite Driver Selection & Simplified Qualification

**ACCEPTED (Owner).** [Full normative decision](ADR-140.md). SQLite/ncruces sole selected driver; direct implementation with permanent focused integration tests; comparative PoC/Gate cancelled, never executed. No alternative runtime provider, custom VFS or comparative benchmark requirement. Prior conflicting comparison clauses explicitly superseded. All actual P0 safety and release requirements remain. FDN implementation authorized, execution NOT STARTED.

## 33. ADR-141–151 — Database Format / System Catalog / UUIDv7 / Ownership / ioedb-cli

**ACCEPTED (Owner).** Normative details in [ADR-141–151](ADR-141-151.md), superseding older conflicting proposals (especially arbitrary string RecordID, file-only open and unresolved ownership). Strict UUIDv7 for all service entity IDs with standard BLOB16 physical representation; domain keys independent; opaque revisions are not service IDs. Format marker + minimal catalog, actual required capabilities, stable private managed directory, permanent OS owner.lock, basic lifecycle and per-Database maintenance admission seam in FDN. Full catalog/manifest, codec/fingerprint, index/backup/migrations per Core; no root multi-owner server. ioedb-cli interactive query/meta/admin console after Core; exact language/task separately approved. Description semantics resolved by ADR-152 below. Current FDN has 6 checkpoints, 30 AC; no independent PoC or technical PASS.

## 34. ADR-152 — Description & Descriptive Metadata Policy

**ACCEPTED (Owner).** [ADR-152](ADR-152.md) is normative: optional plain bounded UTF-8 descriptions at Database/Namespace/Collection/Schema/Field/Index/Migration; optional Backup description; no service Description on Record Envelope. Descriptive properties excluded from structural compatibility/fingerprint/record revisions. Explicit catalog metadata changes update CatalogRevision, not SchemaVersion; no ordinary Open/Register mutation, no immutable history rewrite. Typed Inspect and future ioedb-cli, export policy and artifact integrity preserved. FDN minimal optional Database Description covered by existing 30 AC; remaining entities in existing Core tasks. Unified Mutation Pipeline accepted by ADR-153–159 below; no new FDN gates.

## 35. ADR-153–159 — Unified Mutation Pipeline

**ACCEPTED (Owner).** [ADR-153–159](ADR-153-159.md) normative: one internal authoritative ordinary mutation executor, independently prepared input and state-dependent transactional guards, single pinned transaction, shared admission, record envelope and atomic codec/encryption/index updates. Dedicated controlled maintenance/import/migration paths reuse applicable invariants, not raw CRUD bypass. Known committed/rollback/unknown outcomes and post-commit boundary; no arbitrary hooks, speculative middleware, replay or external IO under writer. FDN has basic existing seam only; CORE-001/002 implements executor, later features extend it. No extra FDN AC or new task. Application Bootstrap & Schema Manifest accepted by ADR-160–168 below.

## 36. ADR-160–168 — Application Bootstrap & Schema Manifest

**ACCEPTED (Owner).** [ADR-160–168](ADR-160-168.md) normative: explicit typed modular expected manifest separate from runtime options and authoritative actual catalog, stable logical declaration keys resolved to persisted UUIDv7, deterministic structural fingerprint, Create/Bootstrap and Open/compatibility binding, structured diff, explicit additive Provision vs Migration, Strict/Required mode without dropping extras, separate app-owned initial data, serializable non-executable snapshot and later CLI. No implicit schema changes/reseed, global registry, alternate executable manifest or extra FDN gates. FDN minimal owned catalog, full manifest in existing Core. Codec Extension Contract accepted by ADR-169–178 below.

## 37. ADR-169–178 — Codec Extension Contract & Infrastructure Types

**ACCEPTED (Owner).** [ADR-169–178](ADR-169-178.md) normative: distinct logical/wire/index representation; strict standard typed codecs and explicit immutable Registry with stable versioned identity; deterministic normalization, declared query/index capabilities and no arbitrary SQL; native P0 indexes and optional qualified atomic projections; first optional network codecs, exact numeric/time/duration policies, SecretRef vs protected value, versioned manifest/export/migration compatibility. FDN existing UUIDv7/minimal system timestamps only, no extra AC; actual core contracts CORE-001/002, optional extensions later. Practical CRUD API & Developer Experience accepted by ADR-179–188 below.

## 38. ADR-179–188 — Practical CRUD API & Developer Experience

**ACCEPTED (Owner).** [ADR-179–188](ADR-179-188.md) normative: typed Manifest-bound collection handles, detached Record Envelope, CAS conditional mutations and verified no-op, atomic GetOrCreate by declared unique key, bounded GetMany and ordered atomic Batch, typed multi-collection transaction composition, commit outcome/error/idempotency boundaries. P1 convenience: Atomic Patch, Singleton, typed KV, UpdateFunc through same executor. Later chunked ops/receipts/array operations only by use case; no query-wide bulk mutation, ORM, unguarded write or new mandatory stage. Existing CORE-001/002/004 implement P0; FDN trace only. Data Integrity, Constraints & Relationships accepted by ADR-189–198 below.

## 39. ADR-189–198 — Data Integrity, Constraints & Relationships

**ACCEPTED (Owner).** [ADR-189–198](ADR-189-198.md) normative: strict Field Constraints, static create defaults and immutable transactional guards, native unique/composite/partial indexes, explicit versioned pure document validators, soft references P0; strong references P1 with stable collection UUIDv7 binding, indexed transactional existence and RESTRICT checks, non-TTL target, physical expired source dependencies, bounded Where Used. Cascade/set-null later, no graph/ORM. Explicit Quick/Full integrity verification in existing Core, per-check scope and honest not-checked, read-only verification and separate controlled repair. No FDN gates or new mandatory stages. Data Change Tracking, Audit & Revision History accepted by ADR-199–208 below.

## 40. ADR-199–208 — Revision History, Watch / ChangeSet & Audit Integration

**ACCEPTED (Owner).** [ADR-199–208](ADR-199-208.md) normative: opt-in collection history, same-Tx independent snapshots or metadata, distinct UUIDv7 version/incarnation identity, bounded list/get/diff, guarded restore as new revision, privacy/retention/TTL and backup/migration compatibility. Independent P1 History EDB-P1-007 and Watch EDB-P1-003; prior ADR-080–089 preserved, process-local bounded metadata-only notification, resync on loss/unknown, optional history version reference. P0 MutationContext and bounded best-effort postcommit observer seam, optional IOSignal adapter, no durable audit guarantee or root external SDK; application-owned same-Tx outbox if reliable audit required. No extra FDN gate or P0 stage. Seven separate P1 stages; roadmap defines execution authority, not automatic launch.

## 41. ADR-209–215 — Final Architecture Baseline

**ACCEPTED (Owner).** [ADR-209–215](ADR-209-215.md) normative architectural boundaries: optional explicitly enabled local BackupManager on native P0 API, safe retention/lifecycle/verification, independent CLI with SQL-like logical grammar over public API, operational profiles/budgets in Core, testkit and compatibility/release contract. Exact scheduling/profile/CLI details remain feature TZ; no P0 expansion. [EDB-ARCH-REVIEW-001](../tasks/EDB-ARCH-REVIEW-001.md) was the independent documentation-only audit; owner accepted report and released hold in §42; no code/tests/PoC or new qualification gate.

## 42. ADR-216–217 — Review Findings Closure and Owner Acceptance

**ACCEPTED (Owner).** [ADR-216–217](ADR-216-217.md) normative: StorageGenerationID-bound migration plan and approval with exclusive revalidation (CORE-007/QA-002); same-incarnation guarded History Restore only (P1-007). EDB-ARCH-REVIEW-001 REVIEW COMPLETE / OWNER ACCEPTED; 12/12 documentation AC, no FDN blockers; F-03 editorial stage/scope sync. FDN authorized NOT STARTED with hold released; execute only six checkpoints/30 AC and stop for Owner Acceptance. No additional P0 stage, PoC, runtime evidence or CORE-001 launch.

**End of document.**
