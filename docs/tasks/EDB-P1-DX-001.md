# EDB-P1-DX-001 — Practical CRUD API & Developer Experience (Sprint 04 / step 04.3)

Дата: 2027-01-02. Статус: **SPECIFIED / NOT STARTED / LAUNCH NOT AUTHORIZED**. Parent batch: [EDB-SPRINT-004](EDB-SPRINT-004.md). Документационная проработка после принятия структуры Sprint04–07; это не разрешение на выполнение. Вход — фактически опубликованный и Owner Accepted P0 v0.1.0 / Sprint03, затем отдельный launch всего Sprint04. Не предполагать будущие API, формат или граф Sprint02/03 до их завершения.

## Goal and scope

Prerequisite P1-003 technical PASS within batch, not a feature dependency. Implement accepted post-P0 DX convenience backlog [ADR-181–183/188](../architecture/ADR-179-188.md): Atomic Patch, Singleton, typed KV and UpdateFunc. Existing P0 Create/Open/CRUD/Query/CAS/GetOrCreate/Batch/Tx/TTL remain authoritative. No new storage engine, ORM, arbitrary SQL/JSON paths, query-wide mutation, blind Set or upsert, chunked/partial batch, universal idempotency receipts, automatic callback retry/replay, array mutation operations, PatchMany (deferred separate scope after Patch). Go signatures illustrative; choose minimal idiomatic typed APIs based on actual P0 implementation, existing errors, schema, codecs and mutation pipeline.

All conveniences pass through same writer/admission, generation-fenced CAS, schema/immutable/validator/uniqueness/TTL/protected-field guards, known commit/rollback/unknown outcome, History and Watch semantics where enabled. Do not duplicate mutation executor or bypass ordinary CRUD constraints via helper or raw import. New descriptor policies only where accepted, explicit provision/migration/compatibility, no implicit reset/migration. Mandatory root dependency boundary unchanged.

## Checkpoints / AC

### G0 — API, descriptor and shared mutation design (4 AC)

| ID | Acceptance criterion |
| --- | --- |
| DX-AC-01 | Inspect actual P0 and prior Sprint04 mutation/query/guard, history/watch call sites; define public typed API/error mapping and P0-compatible extension plan covering CAS, no-op, poison, generation/identity and protection; no new unconditional write or duplicated executor. |
| DX-AC-02 | Define bounded Patch path/operator/value budgets, deterministic validation and numeric semantics per declared codec/type, singleton/cardinality and KV canonical key descriptor, explicit defaults and compatibility/migration treatment. Validate options fail closed prior to mutation. |
| DX-AC-03 | Public helper entrypoints reject scoped-context reentry early, honour cancellation/admission/closed handle and Tx-bound semantics; choose supported Tx composition without arbitrary nested Tx or goroutine access, no external IO in writer, no callback replay. |
| DX-AC-04 | Targeted tests prove P0 typed handles/CRUD/GetOrCreate/Batch semantics unchanged, explicit manifest/catalog/capability changes validated, no silent upgrade to existing DB or weakening of prior release/candidate invariants. |

### G1 — Atomic Patch (6 AC)

| ID | Acceptance criterion |
| --- | --- |
| DX-AC-05 | Typed or schema-bound bounded Patch supports only Set, Unset (missing), SetNull (explicit null) and exact declared numeric Increment. Reject duplicate/overlapping/ambiguous/undeclared paths, unsupported operators, immutable/system fields and arbitrary JSON path/SQL, invalid operand/type/size or numeric overflow before commit. |
| DX-AC-06 | Within one admitted writer Tx perform fenced CAS, read/modify full candidate, apply operations deterministically and validate canonical codec/schema/field constraints/validators/uniqueness before unified executor publishes atomic record/index/envelope change. Absent vs null preserved, no implicit defaults/TTL refresh on patch except existing declared mutation policy. |
| DX-AC-07 | Ordinary Patch cannot modify protected fields through raw paths or parent-container replacement/unset bypass; preserve unaffected protection/ciphertext only where existing AAD/key contract permits; use approved protected API or reject. No plaintext leak in patch errors, history, Watch, artifacts or logs. |
| DX-AC-08 | Valid guards checked before no-op classification; true no-op leaves revision/UpdatedAt/index/history/watch unchanged; TTL/meta changes only explicit existing API, no new TTL mutation; failure/unknown outcome handled per P0 without replay. |
| DX-AC-09 | Actual regression oracle compares canonical final records for field/nested/null/missing/numeric boundaries/overflow/Unicode+NUL/codec custom paths; CAS conflict, duplicate/overlap, immutable/system/protected ancestor bypass, validation/unique failure and rollback/poison leave record/history/index state unchanged. |
| DX-AC-10 | Successful Patch within supported Tx/namespaces produces correct final History version and net ChangeSet when enabled; disabled history/watch still work, no partial write or double notification, bounded preparation and error details safe. |

### G2 — Schema-enforced Singleton (5 AC)

| ID | Acceptance criterion |
| --- | --- |
| DX-AC-11 | Explicit declared singleton slot/name in schema/Manifest, native uniqueness and descriptor cardinality invariant apply to ordinary CRUD, helper, Batch/Tx and provision/import/migration/restore as applicable; logical slot separate from valid UUIDv7 RecordID/incarnation. No bypass to insert multiple records. |
| DX-AC-12 | Typed Get, Create-if-absent/GetOrCreate, generation/revision-guarded Replace/Delete where policy permits; no implicit defaults on error, automatic reset, blind overwrite, phantom created flag, no-op changes or TTL renewal; TTL off by default, any explicitly supported TTL policy obeys existing constraints or is rejected. |
| DX-AC-13 | Atomic concurrent create/GetOrCreate uses native guard within admitted writer, returns existing visible record unchanged or confirmed-only newly created record; provisional inside Tx, unknown outcome distinct, no replay; recreate has fresh identity as required. |
| DX-AC-14 | Catalog/format and explicit provision/migration validation rejects invalid/duplicate singleton data, incompatible schema, undeclared slots and ordinary CRUD bypass; backup/restore/logical transfer maintain exactly declared invariant without silent repair. |
| DX-AC-15 | Permanent tests cover concurrent create, failure, stale CAS/generation, rollback, restore, allowed deletion/recreation, no-op and policy restrictions; ordinary CRUD/History/Watch use common semantics and no bypass. |

### G3 — Typed KV Helpers (5 AC)

| ID | Acceptance criterion |
| --- | --- |
| DX-AC-16 | Explicit schema-bound typed KV collection with declared canonical unique application key and typed value, independent UUIDv7 RecordID, existing codec/normalization/unique index and actual descriptor invariants. No separate cache, freeform schemaless key store or hidden collection creation. |
| DX-AC-17 | Typed Get/Create/Replace/Delete/GetOrCreate/Exists/Touch (if policy permits) using existing guards; existing-record writes require correct generation/revision, Create requires absence, no blind Set/unconditional Put or automatic default on storage error. Stable mapping and explicit result/unknown commit. |
| DX-AC-18 | Correct canonical key uniqueness/normalization, expiry visibility, exact expired-key reuse and fresh RecordID/incarnation/non-reused revision, no resurrection or logical key mistaken for service ID. No implicit TTL renewal, key/path validation and safe errors. |
| DX-AC-19 | Real race/negative fixtures test concurrent unique GetOrCreate, invalid keys/types, canonical collision, expired/recreate/Touch, stale generation/CAS, rollback, unknown outcome, no-op and protected/validator/constraint behavior; no partial mutation. |
| DX-AC-20 | Ordinary API + helper roundtrip, backup/restore/logical transfer/provision/migration preserve KV descriptor/index/identity invariants; History and Watch effects match normal mutation and no helper-only bypass. |

### G4 — UpdateFunc, composition, DX docs and handoff (5 AC)

| ID | Acceptance criterion |
| --- | --- |
| DX-AC-21 | Bounded pure UpdateFunc read/modify/write callback with current fenced CAS checked inside admitted writer; callback invoked at most once only on eligible record, no automatic retry/replay, no network/IO/reentry/background use; validate full final candidate through shared executor. Document cooperative cancellation/time limit, no forced interruption of arbitrary application code. |
| DX-AC-22 | Callback returns error/panic/cancellation or invalid candidate according to existing safe Tx policy; no committed change, failure poisons Tx when required, unknown commit distinct, no success/replay, no old mutable detached data leak. Test counting callback, conflict, cancellation, rollback, no-op, reentry and supported Tx-bound composition. |
| DX-AC-23 | Integrated example Patch/Singleton/KV/UpdateFunc using real typed schemas with constraints, protected boundary, history/watch on/off, generation restore/stale guards; focused normal/race tests of changed paths with no unbounded prep or separate mutation executor. |
| DX-AC-24 | Document actual signatures, limits and examples, canonical key/slot semantics, explicit guard/error/outcome/compatibility policy, no blind Set, no P0 behavior regressions or new dependencies. Explicitly defer PatchMany/array operations/chunked mutations/receipt store. |
| DX-AC-25 | Publish individual report with 5 checkpoints/25 AC, ADR mapping, exact candidate/test evidence, compatibility decisions, failed attempts, Git provenance; sync docs/status and commit/push/readback, PASS -> IOSignal mapping. |


## Execution / report

Выполнять только после явного launch Sprint04 и успешного предыдущего step (если есть). Pre-sync по AGENTS, actual checkout/source/pins, read applicable ADR and predecessor report. Целевые deterministic проверки с bounded synthetic fixtures, gofmt/compile/diff и focused race там, где необходим; не повторять full suite или independent reviewer на каждом checkpoint/step. Evidence: точные SHA, команды/exit/result, фактические AC, ограничения, failed attempts, изменённые paths, commit/push/readback на каждом checkpoint с изменениями. На step exit отдельный отчёт, статус roadmap/TZ и confirmed publication; PASS только при выполненных обязательных AC. Owner Acceptance PENDING AT SPRINT LEVEL; PASS -> следующий шаг внутри разрешённого batch без промежуточного Owner decision. Mandatory FAIL/BLOCKED после ограниченной локальной диагностики -> STOP зависимые работы, фактический отчёт, без пропуска AC/переопределения ADR или циклов review. Исторические P0 reports/tags не изменять. No release, no actual product data/infrastructure/upstream go-libs edits, no P1 outside Sprint04.
Отчёт: `docs/reports/EDB-P1-DX-001.md`. 5 checkpoints / 25 AC. This is a new delivery ID for previously accepted unnumbered DX backlog, not a new numbered ADR or P0 task.
