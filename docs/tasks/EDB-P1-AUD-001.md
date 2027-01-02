# EDB-P1-AUD-001 — Optional IOSignal Mutation / Audit Mapping (Sprint 04 / step 04.4)

Дата: 2027-01-02. Статус: **SPECIFIED / NOT STARTED / LAUNCH NOT AUTHORIZED**. Parent batch: [EDB-SPRINT-004](EDB-SPRINT-004.md). Документационная проработка после принятия структуры Sprint04–07; это не разрешение на выполнение. Вход — фактически опубликованный и Owner Accepted P0 v0.1.0 / Sprint03, затем отдельный launch всего Sprint04. Не предполагать будущие API, формат или граф Sprint02/03 до их завершения.

## Goal and scope

Prerequisite P1-DX-001 PASS in delivery order only. Implement explicitly opted-in mapping of safe confirmed-mutation metadata to the actual existing optional IOSignal integration, according to [ADR-207–208](../architecture/ADR-199-208.md), ADR-125, [Foundation §29.5](../architecture/EDB-FOUNDATION-DESIGN.md). No native Audit Engine, durable outbox, broker, event log, external storage, IAM/auth, reliable audit promise or production service integration. Root mandatory dependency remains go-ioerrors; use actual P0 adapter module boundary and exact released upstream API, not a second telemetry SDK or new global runtime. Root without opt-in never starts audit delivery. Watch/History not prerequisites of mapping; optional actual committed HistoryVersionID correlation where available and authorized.

Distinguish business audit ("who/when/why") from operational telemetry and history. Caller supplies verified domain identity; library does not authenticate or authorize actor. App controls permission/classification, sink/retention, rejected-attempt auditing, durable same-DB application-owned outbox/receipt and reconciliation. Postcommit mapping is best effort, may lose on process crash or overflow; no exactly-once/at-least-once claims. No arbitrary user callback under writer; failures cannot alter SQLite outcome. Do not send sensitive payload, protected values, raw SQL/bind arguments, filesystem paths, error causes/strings or unrestricted context. Default telemetry disallows identifiers as metric labels and arbitrary name/path/ID exposure; dedicated explicitly classified audit mapping may carry bounded permitted identifiers only through explicitly configured application-owned sink, not general telemetry labels/log defaults. Exact API/availability verified at execution; if upstream lacks necessary contract, stop and propose separate change, do not edit go-iosignal.

## Checkpoints / AC

### G0 — Actual integration API, policy and mapping contract (4 AC)

| ID | Acceptance criterion |
| --- | --- |
| AUD-AC-01 | Inspect actual P0 observer and IOSignal module/API, exact module path/version/tag/graph and host ownership; map normative ADR-207/208/125 to implementable safe adapter; no upstream edit, new root dependency or assumed capability. |
| AUD-AC-02 | Define explicit opt-in mapping configuration, safe bounded allowlist/classification for actor kind/ActorID, OperationID, source, correlation, reason/description, committed outcome/time, operation and optional HistoryVersionID; sensitive IDs/text default excluded unless explicitly permitted in dedicated sink. No identifiers as high-cardinality metric labels, no protected values or arbitrary attributes. |
| AUD-AC-03 | Define accurate confirmed commit vs rollback/unknown/observer failures contract, no failed/unknown as successful audit or fabricated identity; freeze/copy permitted MutationContext metadata and selected actual committed record correlation outside writer; absence/disabled status explicit. |
| AUD-AC-04 | Define finite budgets, dispatch/lifecycle/drop/error/panic behavior and app-owned sink responsibilities; document best-effort loss, no durable audit claim, independent root/Watch/History capabilities; tests/fixtures require no real auth/log/collector service. |

### G1 — Adapter implementation and metadata accuracy (4 AC)

| ID | Acceptance criterion |
| --- | --- |
| AUD-AC-05 | Optional mapping uses existing bounded confirmed postcommit observer seam, actual accepted IOSignal API and caller-owned runtime; no direct raw writer hook, network/IO or arbitrary exporter callback inside SQLite transaction/writer admission. No implicit init/start/stop/flush of shared global telemetry. |
| AUD-AC-06 | Map only allowlisted classified actual committed metadata; preserve caller-supplied actor kind/identity or Unknown, no fake actor/time/correlation, stable operation/result categories and optional committed HistoryVersionID when available. Multi-record Tx metadata explicitly defined and bounded, no intermediate events or fabricated net effects. |
| AUD-AC-07 | Confirmed rollback/failed CAS/validation/no-op do not generate committed audit events. Unknown outcome gets distinct safe operational diagnostic/reconciliation indication (not durable audit success); protected/maintenance/TTL operations follow actual accepted mutation semantics. |
| AUD-AC-08 | Fake/controlled sink tests prove confirmed commit outside writer, correct metadata and safe omission, History/Watch on/off independence, no event before commit/rollback or for stale/failed/no-op, no callback replay and no misleading success after unknown. |

### G2 — Privacy, redaction and bounded delivery (4 AC)

| ID | Acceptance criterion |
| --- | --- |
| AUD-AC-09 | Default disabled/no-op and explicit field allowlisting enforced; synthetic canaries for protected field, key/plaintext/SecretRef, arbitrary reason/description/correlation/path/SQL/error and IDs prove forbidden values absent from default telemetry and configured audit outputs except explicitly permitted bounded fields in dedicated sink. No unrestricted context serialization. |
| AUD-AC-10 | Bounded handoff/queues or existing bounded observer contract, explicit dropped/overflow/slow/error/panic diagnostic separate from storage outcome; no unbounded backlog, per-record goroutine, hidden retries, disk spool or producer wait on consumer under writer. |
| AUD-AC-11 | Cancellation/Close/drain ownership and runtime/telemetry failure handling ensure no admission deadlock or resource leak; app retains sink/runtime lifecycle, failed observer never changes confirmed commit, no forced interruption of arbitrary callback. |
| AUD-AC-12 | Focused race/fault tests with slow/never-reading/panicking/error/full sink, disable/close/reopen, protected metadata and large Tx; actual confirmed data persists and root mutation outcomes unchanged, bounded diagnostic behavior explicitly observable. |

### G3 — Module isolation and application integration (4 AC)

| ID | Acceptance criterion |
| --- | --- |
| AUD-AC-13 | Existing optional IOSignal adapter module or explicitly justified isolated submodule only; exact approved upstream dependencies/MVS graph audited, root imports no IOSignal or mandatory new SDK, no permanent replace/workspace/upstream edits. |
| AUD-AC-14 | Standalone root consumer and optional telemetry+audit/combined supported adapter consumers using actual candidate wiring with GOWORK=off; demonstrate coexistence without duplicate delivery/lifecycle ownership or implicit enable, document candidate vs real published proof. |
| AUD-AC-15 | Runnable example maps verified app actor/operation context after commit to controlled sink, and separate same-DB receipt/outbox pattern explaining durable audit responsibility, no built-in reliable delivery or external service required; no rejected-attempt or domain auth assertion. |
| AUD-AC-16 | Explicit optional HistoryVersionID correlation may be missing/pruned, no pinning or lookup inside writer and no Watch requirement; tests include all optional configurations, stable privacy-safe mapping and explicit loss semantics, no new durable dependency. |

### G4 — Docs, regression and step handoff (4 AC)

| ID | Acceptance criterion |
| --- | --- |
| AUD-AC-17 | Focused adapter/root API normal/race/vet/mod/graph checks of changed modules, bounded resource/latency observation for disabled vs opt-in using actual controlled sink; no material unexplained writer/admission regression, no extra broad suite before final sprint gate. |
| AUD-AC-18 | Document clearly audit vs History vs Watch vs IOSignal, actor verification/app-owned authorization, allowlist/privacy, explicit opt-in configuration, failures/loss and outbox guidance, no promise of tamper-proof/durable audit. |
| AUD-AC-19 | Reconcile all 20 AC and linked applicable ADR, actual code and integration API/graph; no upstream library edits, unsupported capability or new root dependency accepted silently. |
| AUD-AC-20 | Publish individual report with 5 checkpoints/20 AC, command evidence/candidate/graph/privacy tests/restrictions/failed attempts/Git provenance, sync docs/status and commit/push/readback; step PASS -> final S-G1 only. |


## Execution / report

Выполнять только после явного launch Sprint04 и успешного предыдущего step (если есть). Pre-sync по AGENTS, actual checkout/source/pins, read applicable ADR and predecessor report. Целевые deterministic проверки с bounded synthetic fixtures, gofmt/compile/diff и focused race там, где необходим; не повторять full suite или independent reviewer на каждом checkpoint/step. Evidence: точные SHA, команды/exit/result, фактические AC, ограничения, failed attempts, изменённые paths, commit/push/readback на каждом checkpoint с изменениями. На step exit отдельный отчёт, статус roadmap/TZ и confirmed publication; PASS только при выполненных обязательных AC. Owner Acceptance PENDING AT SPRINT LEVEL; PASS -> следующий шаг внутри разрешённого batch без промежуточного Owner decision. Mandatory FAIL/BLOCKED после ограниченной локальной диагностики -> STOP зависимые работы, фактический отчёт, без пропуска AC/переопределения ADR или циклов review. Исторические P0 reports/tags не изменять. No release, no actual product data/infrastructure/upstream go-libs edits, no P1 outside Sprint04.
Отчёт: `docs/reports/EDB-P1-AUD-001.md`. 5 checkpoints / 20 AC. This is a new delivery ID for previously accepted optional IOSignal mapping, not a mandatory default runtime dependency or native Audit Engine.
