# EDB-CORE-007 — Provision, Migration & Compatibility

2027-01-02. **TECHNICAL PASS /G0–G5 /25 AC**.
Owner Acceptance PENDING AT SPRINT LEVEL. Prerequisite CORE006 TECHNICAL PASS,6 gates/
29 AC, source3a7802628b54ec79a5114d68b3659c46db328775, complete report/readback commit
`ecf5149728179d88ff71f89bc3677506db997ded` (step starting SHA).
Read current AGENTS/TZ, Foundation §26 in full, ADR090–099/165/216 and related native
catalog/registry/ownership/admission/recovery source/tests. No full architecture/FDN rerun.

## G0 — read-only compatibility and pure typed registry

CompatibilityAxes separates unpublished library candidate, pinned driver/actual qualified
SQLite, system format, catalog revision and native/logical artifact versions. Known
historical experimental formats1–3 explicitly unsupported for migration; future/invalid
formats reject, current4 only. No fabricated release/API compatibility or inferred upgrade.
DiffManifest uses actual pinned read snapshot + metadata/catalog validation; resolved
current collection/field IDs and explicit path, schema/version/drift/index/codec/capability/
description/addition/removal diagnostics. Strict vs required extras, informational
only descriptions, no inferred rename/drop. Additive provision and migration/destructive/
unsupported action classification is diagnostic only, never executable authorization.

RegisterTransform[S,T] freezes explicit source/target schema identities, stable name/
version/canonical parameters and pure typed bounded callback. NewMigrationRegistry
rejects duplicate executable identities. Metadata fingerprints exclude Go pointers;
arbitrary Go function purity/equivalence cannot be proven from name/hash and remains
trusted application contract. Decoded detached input/envelope, copied expiry and fixed
parameters/time; panic/errors sanitized. No scripts, raw SQL or provider/network IO.
Actual execution/preflight/determinism checks follow G1/G2, not implemented stubs.

Pinned GOTOOLCHAIN=go1.27.5 GOWORK=off CGO0:
`go test . -run '^TestMigration(ReadOnly|Transform)' -count=1 -timeout 30s`: exit0
PASS0.007s. Tests prove actual diff leaves data/revision unchanged, descriptions,
strict/required extras and additive classifications; actual typed transform result,
duplicate registry and panic sanitation. No full suite/reviewer. gofmt/diff PASS.

## Complete step matrix — 25 AC

| ID | Status | Evidence |
| --- | --- | --- |
| C007-AC-01 | PASS | G0 actual diff/axes/typed registry tests; execution remains next checkpoints |
| C007-AC-02 | PASS | G0 actual diff/axes/typed registry tests; execution remains next checkpoints |
| C007-AC-03 | PASS | G0 actual diff/axes/typed registry tests; execution remains next checkpoints |
| C007-AC-04 | PASS | G0 actual diff/axes/typed registry tests; execution remains next checkpoints |
| C007-AC-05 | PASS | G1 actual additive apply/reopen, read-only bounded preflight and generation guard fixtures; migration apply integration G2 |
| C007-AC-06 | PASS | G1 actual additive apply/reopen, read-only bounded preflight and generation guard fixtures; migration apply integration G2 |
| C007-AC-07 | PASS | G1 actual additive apply/reopen, read-only bounded preflight and generation guard fixtures; migration apply integration G2 |
| C007-AC-08 | PASS | G1 actual additive apply/reopen, read-only bounded preflight and generation guard fixtures; migration apply integration G2 |
| C007-AC-09 | PASS | G1 actual additive apply/reopen, read-only bounded preflight and generation guard fixtures; migration apply integration G2 |
| C007-AC-10 | PASS | G2 real exact-source native capture/rehearsal, atomic schema/index/codec/ledger, rollback and stale generation tests |
| C007-AC-11 | PASS | G2 real exact-source native capture/rehearsal, atomic schema/index/codec/ledger, rollback and stale generation tests |
| C007-AC-12 | PASS | G2 real exact-source native capture/rehearsal, atomic schema/index/codec/ledger, rollback and stale generation tests |
| C007-AC-13 | PASS | G2 real exact-source native capture/rehearsal, atomic schema/index/codec/ledger, rollback and stale generation tests |
| C007-AC-14 | PASS | G2 real exact-source native capture/rehearsal, atomic schema/index/codec/ledger, rollback and stale generation tests |
| C007-AC-15 | PASS | G3 durable unknown-ack reconciliation, conflict/no replay, prior confirmed sequence stage and forward-only snapshot tests |
| C007-AC-16 | PASS | G3 durable unknown-ack reconciliation, conflict/no replay, prior confirmed sequence stage and forward-only snapshot tests |
| C007-AC-17 | PASS | G3 durable unknown-ack reconciliation, conflict/no replay, prior confirmed sequence stage and forward-only snapshot tests |
| C007-AC-18 | PASS | G3 durable unknown-ack reconciliation, conflict/no replay, prior confirmed sequence stage and forward-only snapshot tests |
| C007-AC-19 | PASS | G4 actual mixed/expired rekey, independent durable reservations, rollback/unknown/failure and retained dependencies |
| C007-AC-20 | PASS | G4 actual mixed/expired rekey, independent durable reservations, rollback/unknown/failure and retained dependencies |
| C007-AC-21 | PASS | G4 actual mixed/expired rekey, independent durable reservations, rollback/unknown/failure and retained dependencies |
| C007-AC-22 | PASS | G4 actual mixed/expired rekey, independent durable reservations, rollback/unknown/failure and retained dependencies |
| C007-AC-23 | PASS | G5 external public API example, actual compatibility matrix and integrated evidence |
| C007-AC-24 | PASS | G5 external public API example, actual compatibility matrix and integrated evidence |
| C007-AC-25 | PASS | source4c0ca6fdc0a72bb926f2f0701517b05664af48ba published/readback, complete report/matrix/build/pins; closure docs-only |

## G1 — additive apply, immutable plans and generation-bound approval

G0 source/readback `8ad71cef349f800ede46330d220b18930eacee4b`.
PlanProvision freezes actual identity/generation/catalog revision+catalog fingerprint,
complete supported target and additive-only objects. ApplyProvision requires exact
application maintenance acknowledgement, kernel-owned whole-DB exclusive admission,
source revalidation before native consistent backup + full verification/copied rehearsal,
fresh target protected-purpose policy, then one managed native transaction for empty
DDL/descriptor/index/FK publication and catalog revision advance. Reuses initial catalog
entry builder and existing namespace IDs; no existing schema/index/data overwrite,
implicit seed/drop or description mutation. After confirmed catalog transition old
handle is withdrawn/closed; explicit Open(target Options) required, old handles cannot
continue. Backup/preflight failure leaves unchanged source Ready. Native uncertain
cleanup keeps ownership; failed close not rollback. Protected provider reference retained
when initially no protected fields so later explicit provision can validate configured
new purposes; no new IO or mandatory SDK on ordinary unprotected Open.

CatalogRevision now accepts positive revisions and remains actual-handle-bound during
Verify; previously fixed1 was initial-catalog limit. Explicit provision increments it;
ordinary Open never changes it. Older binaries expecting1 reject before writable Open.
Logical metadata verification accepts positive catalog revision accordingly. Format4/
base capabilities/pins unchanged, R1 actual metadata checks preserved.

PlanMigration has UUIDv7 MigrationPlanID, frozen ordered scope/field mappings and
resolved planned FieldIDs, exact source format/catalog/schema/index/codec/crypto
fingerprints + DatabaseID/generation, target structural fingerprint, transform refs
including name/version/canonical parameters/source/target, fixed trusted migration UTC
time, destructive classification and hard row/byte/duration limits. Optional Description
excluded from plan semantics. Unknown/downgrade/same-version schema drift/unmapped
scope/unsupported protected AAD type changes fail. Pure index-only or envelope stamping
supported; explicit typed transforms conservatively potentially irreversible and require
AcceptDestructive. No Go pointer hash or arbitrary script/SQL. Explicit field mapping
preserves ID only when qualified type/AAD context permits it; incompatible protection
changes reject rather than fabricate reseal. Key-only migration qualification G4.

Dry-run uses one actual read snapshot, retained expired rows, bounded canonical/codec/
validator/envelope/crypto verification, declared pure typed transform twice (mismatch
fails determinism), target constraints, rows/bytes/workspace estimates and native SQLite
partial/presence expression evaluation for unique keys. Bounded digest key set only,
no whole payload materialization or SQL mutation/temp tables. Native numeric equality,
BINARY/ASCII-NOCASE incl embedded NUL semantics qualified against actual SQLite
comparisons. Estimates are engineering bounds, not QA003 footprint/performance proof.
CheckMigrationApproval repeats source guard + actual current-data preflight after
exclusive admission before any backup/apply; same-generation compatible data drift
allowed within approved bounds, no full-data hash. Real ApplyMigration G2 reuses these
same guards; no placeholder apply declared here. Plan registry purity remains caller
contract, not sandbox proof for arbitrary Go side effects.

TestProvisionAtomicAdditiveAndExplicitReopen: actual empty new collection/index/catalog,
existing data/revisions/IDs retained, namespace reused, revision2, old handle denied,
new explicit Open works. TestProvisionStaleCatalogPlanRejectedBeforeBackup: another
applied provision invalidates old approval before backup path exists.
TestProvisionBackupBudgetFailureKeepsSourceReady: unverified/budget-exceeded exact-source
backup prevents new catalog, no partial Ready. TestMigrationGenerationApprovalInvalidAfterRestore:
actual CORE006 fenced recovery same DatabaseID/descriptors/catalog hash but fresh
StorageGenerationID rejects old plan/approval; guard creates no backup, fresh plan/
approval passes. G2 will also invoke full apply with stale approval negative.
TestMigrationDryRunConstraintsBoundsAndNoSourceMutation: row limit, native unique
collision, target validation and nondeterminism fail without backup or row/catalog
changes. TestMigrationSameGenerationDriftRepeatsActualPreflight passes compatible
mutable-data change. TestMigrationUniqueKeyMatchesNativeEquality checks actual numeric
precision/NOCASE/UTF8/NUL parity. No partial source transformation/stamping.

Pinned CGO0 combined targeted checks:
`go test . ./internal/sqlite -run 'TestProvision|TestMigration|TestR1Verify|TestPublic|TestSchema|TestManifest' -count=1 -timeout 45s`: exit0 PASS root0.223s/engine0.002s (final estimate-only fields rerun below).
CGO1 `go test -race . -run 'TestProvision|TestMigrationGeneration|TestMigrationSameGeneration' -count=1 -timeout 60s`: exit0 PASS1.645s.
Initial test used Filter where Count requires Query and one helper had unused import;
fixed before behavioural checks. No full suite/reviewer. No applied migration ledger/
new format/automatic upgrade yet; G2/G3 implement/qualify actual atomic version switch.

Final G1 estimate/fingerprint fields rerun, same targeted CGO0 selector: PASS root0.234s/engine0.002s.

## G2 — exact-source recovery и atomic bounded migration

G1 опубликован/readback `47baf27c3289309a976a92643ea288aee9df55f4`.
ApplyMigration выполняет явно составленные ordered scopes как один ограниченный
логический atomic step, до16 разных коллекций; скрытых chunk commits нет. После
exclusive admission: точные source bindings и current-data preflight, пространство/
WAL/resource bounds, native backup всей БД и full verification + копированная rehearsal
CORE006. Сверяются точные source metadata/catalog, а не произвольный старый artifact.
Тот же guard/preflight повторяется в authoritative write Tx перед изменениями.
Устаревший generation/неподходящие данные отказывают до создания backup.

В одном managed SQLite Tx: ограниченный обход всех retained rows, strict typed
transform/validation/crypto, shadow table, native constrained copy/rebuilt indexes,
DDL/catalog/schema/FieldID switch и applied ledger. Source table сохраняется до
transactional cutover. Используется повторное создание точного canonical DDL и
INSERT SELECT внутри того же Tx; ALTER RENAME меняет текст DDL кавычками и здесь
не нужен. FK/STRICT/native unique не отключаются. Любая ошибка возвращает прежние
records/catalog/indexes/ledger вместе. Native stats и инженерная консервативная
оценка workspace/WAL ограничивают операцию; измерения footprint/performance — QA003.
Превышение лимита не превращается в chunking или ослабление durability.

ID/CreatedAt/абсолютный ExpiresAt сохраняются, expired rows физически преобразуются,
но не оживают. Переписанный payload/schema envelope получает свежий opaque Revision;
чистый index-only переход сохраняет токены. UpdatedAtPolicy Logical (default) применяет
фиксированное migration UTC time к реальным изменениям; явный Mechanical сохраняет
business UpdatedAt для codec/layout преобразования. Смысл mechanical — приложение,
не доказательство эквивалентности произвольной Go-функции. После commit старый handle
withdrawn/closed, target открывается явно; прежние typed handles/cursors/CAS не обходят
новый контракт. StorageGeneration не меняется обычной миграцией.

Applied ledger v1 вводится только явной успешной миграцией и атомарно с target:
MigrationPlanID/fingerprint/execution, source generation/contracts, target refs,
transform contracts, backup ID/digest/required key refs, время/duration/count/result,
bounded optional description; никаких records/plaintext/raw keys. Append-only API,
не более1024 entries/8MiB, entry≤64KiB; отказ вместо pruning. Exact DDL/strict JSON/
identities/native refs проверяются при Open/Verify. Capability migrations.v1 вводится
в том же commit, older readers без неё fail closed до writable Open. Format4, pins
и принятые ADR не меняются; source без ledger открывается без upgrade. Outcome/status
и отдельное reconciliation API квалифицируются G3.

Связанный corrective finding G2: CORE006 ciphertext export выбранного namespace/
collection ранее ошибочно получал whole-DB RecoveryComplete. Исправлен без изменения
контракта: completeness привязана к целой БД, omissions явные, partial cipher export
по-прежнему требует auth/reseal, PrepareLogicalRecovery отказывает до workspace.
TestLogicalPartialRecoveryScopeNeverWholeDatabaseReady закрепляет негативный сценарий.
Исторический CORE006 отчёт не переписан; correction фиксируется здесь и в итоговой QA.
При introduced ledger native recovery сохраняет его как SQLite data; полный logical
recovery включает immutable ledger, default/partial явно помечают omission. Clone
новой identity не выдаёт чужую applied history за свою. Metadata bounds проверяются
до publication, self-generated неподдерживаемый manifest не публикуется complete.

Permanent tests:
- TestMigrationAtomicSchemaIndexLedgerAndStaleAccess: реальный typed transform,
new schema/unique index/envelope/ledger, oracle значений/IDs/time/expiry, stale access,
FullVerify target и сохранный точный pre-migration artifact.
- TestMigrationRollbackCatalogRecordsIndexesAndLedger: ошибки after-shadow/before-ledger/
before-commit, реальная SQLite DDL error в owned fixture, cancellation; полный rollback,
источник Ready и проверенный preimage остаётся.
- TestMigrationApplyRepeatsDriftAndGenerationBeforeBackup: новые unique collisions и
реальный restore в новый generation отказывают до backup/apply.
- TestMigrationStampAndIndexOnlyPreserveMetadata: retained expired, чистый stamping/
index-only, корректные revision/time/deadline и cursor guards.
- TestMigrationActualCodecWireTransition: реальный codec v1 string -> v2 integer,
тот же domain value, explicit Mechanical, свежий Revision/сохранный UpdatedAt.
- TestMigrationExclusiveAdmissionDuringQualifiedBackup: канал barrier после rehearsal,
обычные чтения/bind отклонены, другая независимая БД работает, затем atomic commit.
- TestMigrationLedgerSurvivesNativeAndLogicalRecovery: реальные native и logical
restore, immutable history/IDs/данные сохранены без fabricated new execution.

Pinned CGO0 `go test . ./internal/sqlite -run 'TestMigration|TestProvision|TestLogical|TestRestore|TestR1Verify' -count=1 -timeout 60s`:
exit0 PASS root0.771s/engine0.002s.
CGO1 `go test -race . -run 'TestMigrationAtomic|TestMigrationRollback|TestMigrationExclusive|TestMigrationApplyRepeats|TestLogicalPartialRecovery' -count=1 -timeout 60s`:
exit0 PASS2.529s. Дополнительный targeted race ledger/recovery/codec ниже.
Никакой полной suite, FDN rerun, independent reviewer, releases, P1 или физического
power-loss claim. Bounded fault seams приватны тестам, не public SQL/callback API.

CGO1 `go test -race . -run 'TestMigrationLedgerSurvivesNativeAndLogicalRecovery|TestMigrationActualCodecWireTransition' -count=1 -timeout 60s`: exit0 PASS1.869s.

## G3 — durable outcomes, identity и reconciliation

G2 опубликован/readback `3c7c783417c94613ccc09c8080bcb6834d111a2c`.
Добавлены MigrationHistory, MigrationStatus, ReconcileMigration и declarative plan
Snapshot/RestoreMigrationPlan. Snapshot содержит только bounded metadata; отдельно
доверенный fingerprint обязателен, executable registry/target manifest предоставляет
приложение. Source generation/identity/scope/budgets/resolved IDs/transform refs остаются
immutable. Runtime заново проверяет constructor invariants: доверенный metadata hash
не разрешает downgrade, drift, замену stable ID, незаявленный scope или снятие
обязательного destructive acknowledgement. Native source guard остаётся до backup.

Optional stable MaintenanceOptions.PlanID позволяет приложению коррелировать переход.
Повтор applied ID не исполняется и не создаёт новый backup; несовпадающий fingerprint —
IdentityConflict. Известный rollback, confirmed commit и unknown ack разделены;
ConfirmedScopes и LastConfirmedPlan не выдают provisional scope за подтверждённый.
Группа scopes одного plan — один atomic step. Для явной последовательности отдельных
планов сохраняется точный предыдущий ledger stage при следующем failure; скрытого
оркестратора/retry/partial mixed-schema режима нет, quiesce последовательности — app.

Reconciliation использует один snapshot: actual metadata/catalog/native integrity,
все bounded retained records/codecs/crypto и durable ledger. Matching applied record
подтверждает execution, отсутствие record без source plan — только NotRecorded.
Exact source + отсутствие record => NotApplied; divergent state => BlockedDivergent.
После restore старый applied record остаётся HistoricalAppliedAfterRecovery и не
авторизует старое approval в новом generation. Source или target не восстанавливаются
автоматически, corrections только новым явным forward plan либо CORE006 recovery.

Description-only path дополнительно квалифицирован по ADR152: обновляет metadata в
одном Tx без копирования records или пересоздания native tables/indexes; schema/
codec versions, record Revision/CreatedAt/UpdatedAt и index root pages сохранены.
Пустой metadata/no-op plan отказывает вместо искусственного CatalogRevision bump.
Apply resource bounds должны точно совпадать с утверждёнными plan bounds; иной scope
лимитов требует нового plan, caller context может ограничить время дополнительно.

TestMigrationUnknownAcknowledgementDurableReconciliation: реальный native commit,
инъекция lost ack, явное reopen, восстановленный metadata-only plan и matching ledger
подтверждают outcome; duplicate apply делает ноль нового artifact work.
TestMigrationConflictingIdentityAndPartialSequenceProgress: первый plan commit, второй
known rollback, точный LastConfirmedPlan/единственная immutable history; reuse ID с
другой definition отказывает. TestMigrationPlanSnapshotTrustAndHistoricalRecoveryStatus:
неверный trusted fingerprint/missing executable fail, actual восстановленная БД нового
generation сохраняет исторический receipt, старое approval отклонено до backup.
TestMigrationReloadedSnapshotCannotBypassForwardOnly: специально сформированный trusted
metadata fixture не обходит runtime запрет downgrade. TestMigrationDescriptionOnlyPreservesPhysicalIndexesAndNoop:
реальные root pages native tables/indexes и record envelope неизменны, пустой plan запрещён.

CGO0 `go test . ./internal/sqlite -run 'TestMigration|TestProvision|TestLogical|TestRestore' -count=1 -timeout 60s`:
exit0 PASS root0.797s/engine0.002s. CGO1 focused unknown/conflict/snapshot race PASS2.277s;
окончательный metadata-path/runtime-guard race ниже. No full suite/reviewer; это
scoped boundary injection + actual native commit/reopen/ledger evidence, не SIGKILL
или physical power matrix (QA002 отдельно).

Final CGO1 `go test -race . -run 'TestMigrationUnknownAcknowledgement|TestMigrationConflictingIdentity|TestMigrationReloadedSnapshot|TestMigrationDescriptionOnly' -count=1 -timeout 60s`: exit0 PASS2.005s.

G3 Git guard остановил публикацию до commit: origin/main сдвинулся на Owner docs-only
`914d2136675c35075f0aa6bd0b8a0e3c89b14861` (план Sprint04–07). Проверен полный diff
AGENTS/README/Roadmap, paths не пересекаются с staged G3; safe fast-forward сохранил
индекс без reset/stash/rebase/force. Актуальный AGENTS прочитан. Source не менялся,
применимость targeted evidence сохранена. Новые P1 задачи только specified/planned,
launch NOT AUTHORIZED, scope Sprint02 не расширен.

## G4 — bounded offline protected re-encryption и retirement inspection

G3 опубликован/readback `6f63ff9466bf6a903d8d8465b627be60c42c5f31` после сохранённого
Owner docs-only FF914d213. PlanReencrypt задаёт конкретные namespace/collection/field,
source KeyIDs, target active KeyID и policy Epoch, прежние exact generation/catalog/
backup/resource bindings. Снимок входных slices/maps detached; нулевой/unknown/
decrypt-only target, absent history, changed epoch, empty source usage fail closed.
Re-encryption key-only: schema/type/AAD IDs неизменны, нет lazy rotation или P1 KMS.

После quiesce и exact verified/rehearsed backup повторно сканируется фактический usage.
Все attempted seals/canonical plaintext bytes резервируются в независимо durable
KeyProvider ДО managed writer admission; batches проверяют точный request/epoch/key/
cumulative limits2^24/2^34. В writer — только bounded authenticated decrypt и стандартный
AES-GCM random-nonce reseal, final ciphertext до SQL bind. Внутренний unforgeable
allowance ограничивает каждый seal заранее зарезервированными attempts/bytes. Raw keys/
plaintext не сохраняются в SQL, temp/backup, ledger, telemetry или reports; buffers
best-effort zeroed. Rollback/unused/unknown не возвращают внешний reservation.

Применяется общий atomic migration: retained expired также переписаны, exact IDs/
CreatedAt/ExpiresAt/UpdatedAt сохранены; только реально переписанный wire получает
свежий Revision, already-active values неизменны. Ledger содержит bounded declarative
key-domain/epoch, reservation metadata и backup key refs, не material. Schema ledger
entries без новых optional fields остаются поддерживаемой v1 историей; unknown forms
reject, immutable applied history не обновляется. Public CheckMigrationApproval теперь
использует тот же full guard, включая key policy/usage/workspace, что и Apply.

InspectKeyRetirement аутентифицирует current live/expired usage и явно предоставленные
trusted native backups, logical exports, actual private recovery/import pending stages
по expected plan IDs/полной read-only verification. Historical ledger backup mentions
отдельны от доказательства существования retained artifact. Не сканирует неизвестные
пути/off-host copies и не считает отсутствие supplied refs глобальной гарантией:
UnknownExternalDependencies=true, OwnerActionRequired=true, automatic retirement=false.
Никакого key deletion, автоматической retention или сброса counters. Общая bounded
inspection10s, данные stages остаются pending/не Ready; uncertain cleanup удерживает
ownership. KeyUsage теперь подтверждает authentication, а не только envelope headers.

TestReencryptMixedExpiredMetadataBudgetAndHistoricalRestore: mixed active/history +
expired, реальный key-only commit, exact logical/envelope oracle, два внешних attempts,
четыре реальные retained dependency формы, отсутствие current old wire, author-approved
historical native restore с прежними keys и непрерывным counter.
TestReencryptRollbackUnknownAndBudgetFailure: before-commit rollback, postcommit lost
ack + ledger reconciliation, insufficient budget, stale epoch, rejected reseal после
reservation; no source mutation on failure и no refund.
TestReencryptUnavailableWrongKeyAndSnapshot: zero/unknown/decrypt-only target/source,
metadata-only key plan reload, failed missing-history refresh не использует fallback.

В первом staging fixture передан ненормализованный options.MaxBytes=0 вместо plan
budget; guard закономерно отказал copy. Исправлен fixture на утверждённый limit,
guard не ослаблен. Проверка explicit target KeyID также закреплена negative test,
нулевой ID никогда не используется как counter domain.
Pinned CGO0 `go test . ./internal/sqlite -run 'TestReencrypt|TestProtected|TestMigration|TestLogical|TestRestore' -count=1 -timeout 60s`:
exit0 PASS root0.983s/engine0.002s. Focused race result ниже. No full suite/reviewer,
no crypto certification/power/KMS/remote-retirement claim, accepted pins/ADR unchanged.

Final CGO1 `go test -race . -run 'TestReencrypt|TestProtectedExternal|TestProtectedInvalidReservations' -count=1 -timeout 60s`: exit0 PASS2.427s.

## G5 — integrated compatibility и step exit candidate

G4 опубликован/readback `9bf74fdc88d3125053bb7577d862e9803d40d250`.
Внешний package ioedb_test ExampleDatabase_PlanMigration компилирует и выполняет
полный public workflow: source Create/Insert, read-only plan, explicit approval,
exact-source backup/rehearsal, atomic apply, явный target Open/Bind/Get, durable
reconciliation. Output `true Applied 2`; optional SDK не нужен. Самостоятельность
root подтверждается actual package/module graph, не permanent replace/workspace.

TestMigrationLedgerLegacyV1AndUnknownVersion квалифицирует предыдущую v1 wire form
без новых optional key fields и fail-closed unknown version на FullVerify/Open.
Disposable owned native fixture только для compatibility/corruption; production
append-only API не даёт обновлять applied records. TestCoreRejectFoundationAndAtomicBootstrap
подтверждает отказ от неявной FDN adoption/upgrade на действительном source format1.

### Точная текущая матрица поддержки

| Axis/path | Поддержка и evidence |
| --- | --- |
| Library/API | unpublished experimental candidate, не SemVer/release promise; public external examples PASS |
| Engine | единственный pinned ncruces0.39.1 / SQLite3.55.0 / wasm6.9.35500; source ID сохранён из native diagnostic CORE006 |
| System format | текущий4, base core/indexes/ttl capabilities; explicit migrations.v1 после первого apply, обычный Open без upgrade |
| Historical formats1–3 | safe recognized metadata Inspect only; qualified migration/adoption path отсутствует, Root Open rejects |
| Future/foreign/unknown capability/ledger | fail closed, без downgrade/repair/guess |
| Catalog revision | positive, exact source bound, increment явным catalog commit; old fixed1 client не считается supported current writer |
| Schema | Strict/Required actual contract; description informational; forward explicit stamping/typed transform, no same-version drift/downgrade |
| Index | current typed descriptor v1, explicit native atomic rebuild/change, NOCASE/NUL/numeric preflight parity; description-only no physical rebuild |
| Codec/validator | exact named/versioned executable registry + wire/parameters/capabilities; actual string->int codec transition PASS, no script download |
| Migration | ≤16 distinct composed scopes /one atomic logical step, approved bounds default10000 rows/64MiB/5s plus resource limits; no hidden chunking/resumable/online mixed schema |
| Sequence/outcome | app-controlled explicit plans, exact LastConfirmedPlan; rollback/commit/unknown + durable reconciliation, never auto replay |
| Ledger | version1, strict native/metadata integrity,1024 entries/8MiB/64KiB entry, immutable history; previous v1 optional-field form accepted, unknown rejected |
| Native/logical artifact | v1, exact-source full verify/copied rehearsal; complete whole-DB recovery only, explicit trusted fingerprint/digest/keys |
| Protected | wire1 AES-256-GCM, preserved logical AAD/type/IDs; explicit bounded key-only re-encryption, external durable reservation, no automatic retirement |
| Incompatible physical upgrade, rename/drop, new protected logical type/AAD | not inferred; unavailable modes reject, require separately qualified explicit contract/path; no public raw SQL |
| Native target coverage | development Linux amd64; arm64 runtime NOT_RUN, QA003 still mandatory; full root/nested cross/race matrix QA001 |

Pinned CGO0 combined relevant scope:
`go test . ./internal/sqlite -run 'ExampleDatabase_(PlanMigration|Backup)|TestMigration|TestProvision|TestReencrypt|TestProtected|TestLogical|TestRestore|TestR1Verify|TestCoreRejectFoundation' -count=1 -timeout 60s`:
exit0 PASS root1.208s/engine0.002s. `go build ./...`: exit0 PASS.
`go list -m all`: root go.mod/go.sum/pins unchanged; only go-ioerrors mandatory IOFabric.
Go directive1.26.0/toolchain1.27.5, ncruces0.39.1, wasm6.9.35500, julianday1.0.0,
x-sys0.51.0, go-ioerrors0.1.1. Focused new compatibility/example race below.
Не повторялись full suite, vet/mod/cross matrix или independent reviewer; QA001/002 и
единственный S-G1 reviewer остаются обязательными. No FDN/PoC rerun, tags, releases,
P1, infrastructure или upstream modification. Следующий разрешённый step CORE008
только после final step report publication/readback.

## Checkpoints/provenance

| Gate | Published/readback SHA |
| --- | --- |
| G0 | 8ad71cef349f800ede46330d220b18930eacee4b |
| G1 | 47baf27c3289309a976a92643ea288aee9df55f4 |
| G2 | 3c7c783417c94613ccc09c8080bcb6834d111a2c |
| Owner docs FF | 914d2136675c35075f0aa6bd0b8a0e3c89b14861 |
| G3 | 6f63ff9466bf6a903d8d8465b627be60c42c5f31 |
| G4 | 9bf74fdc88d3125053bb7577d862e9803d40d250 |
| G5 source | 4c0ca6fdc0a72bb926f2f0701517b05664af48ba |

Root remains standalone. Trusted app pure callbacks/code equivalence and legacy/remote
writer exclusion are application contracts, not sandbox/global IAM guarantees. Native
sync assumptions local only; injected boundary fault != process crash != power loss.
No physical storage/performance/release readiness claimed. Retained key dependencies
outside supplied local objects remain unknown; Owner decides retirement/retention.
Historical FDN/Sprint01/R1/CORE005/006 reports preserved; CORE006 scope-completeness
correction explicitly recorded in G2 and final QA. Owner Acceptance PENDING AT SPRINT LEVEL.

CGO1 `go test -race . -run 'TestMigrationLedgerLegacyV1AndUnknownVersion|ExampleDatabase_PlanMigration' -count=1 -timeout 60s`: exit0 PASS1.641s.

## Final closure

**TECHNICAL PASS —6 checkpoints /25 of25 AC PASS. Owner Acceptance PENDING AT SPRINT LEVEL.**
Exact validated source candidate `4c0ca6fdc0a72bb926f2f0701517b05664af48ba`:
nonforce push, fetch, local/origin/live HEAD equality, all changed files byte readback,
clean worktree confirmed. This final closure changes docs only; its own publication
SHA belongs next-step provenance/handoff, no self-reference invented. Starting step
`ecf5149728179d88ff71f89bc3677506db997ded`, authorized Sprint02 baseline1c5d6e4...;
Owner docs-only914d213 preserved. Root source/pins/accepted historical reports retained.
Next CORE008 under existing batch launch, no intermediate Owner gate. Sprint03/04–07,
QA003/004, release/tags and P1 NOT STARTED / NOT AUTHORIZED.
