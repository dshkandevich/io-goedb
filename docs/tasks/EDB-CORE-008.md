# EDB-CORE-008 — IOFabric Adapters & Developer Testkit (Sprint 02 / step 02.4)

Date: 2026-12-31. Status: **TECHNICAL BLOCKED / G0–G2 PASS / G3 B-008-01 / G4 NOT_STARTED**. Parent batch: [EDB-SPRINT-002](EDB-SPRINT-002.md). This is an execution specification; accepted ADR remain authoritative. Exact API signatures may be selected within their contracts; document design choices and avoid public stability or production readiness claims.

## Goal and prerequisite
Prerequisite CORE-007 technical PASS with report. Provide independent, opt-in IOFabric integration modules over actual qualified go-ioedb root contracts, lightweight native testkit and application composition. No reimplementation of upstream libraries or mandatory application platform.

## Normative references
[Foundation §29](../architecture/EDB-FOUNDATION-DESIGN.md), ADR-120–129, 104–105, 150, 158–159, 169–178, 179–188, 198, 207–208, [209–215](../architecture/ADR-209-215.md).

## Implementation boundary
Mandatory for P0 delivery yet optional in dependency graph: integration/health, runtime, telemetry, resource, secrets as independent nested Go modules; ioconfig mapping/example (separate module only when a real reusable contract justifies it). Root only go-ioerrors mandatory IOFabric dependency, no upstream edits, generic provider framework, server, IAM/Centrix/Artifact, Watch/History/durable audit/outbox engine or global init. Check actual released upstream APIs and exact canonical module paths/tags; report missing contract as blocker, not guessed implementation. Pre-release root cannot be fetched at a non-existent tag; temporary explicit local candidate composition via external temporary workspace/modfile or replace allowed for development verification only, never committed/permanent or mislabeled as cold release proof; QA-004/REL-001 close real publication checks at appropriate stage.

## Checkpoints and acceptance criteria

### G0 — Versioned module isolation and compatibility

| ID | Required acceptance evidence |
| --- | --- |
| C008-AC-01 | Read accepted current root and actual published go-iohealth/ioruntime/iosignal/ioresource/iosecrets/ioconfig API docs/go.mod/versions; exact canonical paths, release commits/tags, checksums/licenses and toolchain compatibility recorded, no invented version/API or mirror substitute. |
| C008-AC-02 | Five separate opt-in nested Go modules with own go.mod/go.sum/tests/docs, correct import direction adapter -> root, no root imports or hidden transitive mandatory optional SDK, no global registration/init side effects. |
| C008-AC-03 | Root module graph and CGO-free build unchanged in required dependencies; independent candidate consumers and combined graph inspect actual Go MVS selection and runtime+IOSignal version compatibility, no unauthorized dependency bump. |
| C008-AC-04 | Record adapter/root compatibility matrix, actual candidate resolution and required release order (root then adapters); no tags, real cold published root consumer evidence deferred, no tracked temporary replace/go.work. |

### G1 — Health and Runtime

| ID | Required acceptance evidence |
| --- | --- |
| C008-AC-05 | Native bounded DB state/stats/health snapshot with no full integrity scan/repair/backup per probe; health adapter maps actual readiness/liveness/degraded semantics to iohealth caller-registered checks, app owns aggregation. |
| C008-AC-06 | Typed health checks bounded/cancellable, optional/mandatory probes and error redaction; no implicit network or mutation, distinguish process liveness and unavailable DB. |
| C008-AC-07 | Runtime adapter explicit single lifecycle owner and caller-selected factory, start exact existing DB with required keys/manifest, no implicit Create/Migration; startup failure not Ready. |
| C008-AC-08 | Drainer withdraws admission, waits users then Close, respects cancellation/BUSY/unknown cleanup; no duplicated TTL/maintenance workers or process signals, idempotent defined lifecycle and app stop order. |
| C008-AC-09 | Reload contract explicit supported tunables vs immutable path/schema/crypto/durability requiring maintenance/restart; validate prepare/apply/failure state or reject unsupported reload, no implicit DB switch/restore. |

### G2 — Telemetry, audit seam and application config

| ID | Required acceptance evidence |
| --- | --- |
| C008-AC-10 | Adapter uses caller-owned IOSignal runtime, translates bounded confirmed operation/outcome/health/maintenance/backup metadata using existing MutationContext/postcommit observer; no-init/no-op default root. |
| C008-AC-11 | Low-cardinality allowlisted attrs, no record IDs/arbitrary names/path/SQL/values/keys/ciphertext, safe error projections; distinct confirmed commit/rollback/unknown, no network/blocking arbitrary observer while writer held. |
| C008-AC-12 | Nil/disabled/slow/error/panic/overflow tests preserve durable outcome and admission, bounded drop/backpressure explicit, no auto replay; IOSignal audit mapping is best-effort, not durable audit or Watch. |
| C008-AC-13 | Config example uses actual go-ioconfig typed snapshot and explicit Options mapping with validated defaults and conflict/reload/restart classification; no YAML/env discovery/watch or secret resolution inside root. |
| C008-AC-14 | Document application-owned IAM/authorization, workflow, durable receipt/outbox, artifact remote transport; no mandatory corresponding SDK or service. |

### G3 — Resource adapter — lossless persistence and all guards

| ID | Required acceptance evidence |
| --- | --- |
| C008-AC-15 | Use actual released go-ioresource contracts/codec APIs (inspect immutable values/unexported fields), explicit registry and lossless roundtrip for definition/spec/status/ownership/lifecycle, canonical hashes and scoped logical address; no generic JSON assumption. |
| C008-AC-16 | ResourceID/RecordID mapping explicit and stable, independent domain RevisionID/Generation/StatusVersion/OwnershipVersion/LifecycleVersion/schema and EDB revision/generation; no automatic TTL of authoritative resources or generic EDB revision history. |
| C008-AC-17 | All populated CommitGuard conditions and unique logical address/creation absence against authoritative current state inside one WriteTx plus generation-fenced storage CAS; no guard reduced to generic row revision/hash. |
| C008-AC-18 | Preserve unrelated independently mutable parts and correct semantic no-op, lifecycle/finalizer/deletion and definition revision/tombstone as supported by upstream domain contract; no stale overwrite or implicit replay. |
| C008-AC-19 | Actual concurrent definition/status/ownership/lifecycle guards, wrong/missing guard, uniqueness, no-op and lossless rehydrate tests, stale restore-generation observation rejected even if domain versions identical. |
| C008-AC-20 | Construct actual Resource Event V1 only after confirmed commit, unknown reconciliation and no fabricated event; demonstrate optional caller-owned same-DB atomic receipt/outbox record where needed, no new durable publisher or general audit store. |

### G4 — Secrets, Testkit, independent consumers and step exit

| ID | Required acceptance evidence |
| --- | --- |
| C008-AC-21 | Secrets adapter resolves only allowlisted explicitly configured references using actual go-iosecrets released API; bounded key format/ownership/file mode, no user payload resolution, no IO under writer; root KeyProvider independent. |
| C008-AC-22 | Provider failure, stale last-known-good vs revoked/expired/wrong version, reload and budget tests fail closed with no plaintext fallback; resolver not KMS/AEAD/nonce-accounting substitute. |
| C008-AC-23 | Native testkit owned temporary DB/cleanup, manifest/fixtures, injectable clock, CAS/rollback and backup/migration helpers for available APIs; no fake Watch/History or extra dependency. |
| C008-AC-24 | Standalone root utility and app composed with optional adapters compile and exercise actual typed calls in isolated candidate consumers; per-module focused tests and combined MVS graph, distinguish unpublished candidate vs release consumer. |
| C008-AC-25 | Documentation integration usage, ownership, failure/compat limits, exact dependency versions, safe sample configuration and testkit examples; record final resource/footprint qualification in QA-003, security/license/cold release in QA-004/REL-001. |
| C008-AC-26 | Publish all AC and step report, preserve accepted root graph and no tags/upstream updates; next QA-001 only. |

**Total: 5 checkpoints, 26 AC.**

## Execution and evidence
- Execute only after explicit launch of [EDB-SPRINT-002](EDB-SPRINT-002.md) and accepted Sprint 01. The launch covers six ordered steps, not Sprint 03. Read synchronized AGENTS.md, applicable ADR, current Sprint 01 acceptance and previous step report/actual source. Retain accepted root module, pins and engine; changes require owner decision. No production service/data, VM provisioning, privilege or unapproved network/host changes. Qualified existing published IOFabric packages may be resolved through normal authorized module access for CORE-008 only; no upstream edits.
- At each checkpoint: focused deterministic positive/negative checks, changed-scope compile/format/diff, relevant AC evidence, atomic commit/push/readback for logical changes. No repeated broad regression or reviewer per step; QA-001/002 perform distinct required final sprint verification; targeted race where changed concurrency warrants. Use retained tests/synthetic owned temp dirs, safe bounded fault seams and explicit timeouts; no fake PASS, no destructive tests on shared/retained storage. Record actual commands/exit, test identifiers, observed vs expected, limitations and SHA; never secrets or large artifacts in Git.
- At step exit: publish separate report with EVERY assigned AC, checkpoints, technical status, prerequisite/prior commit, exact candidate/pins, changed paths, ADR coverage, tests and deferred boundaries; update roadmap/TZ/docs, commit/push/readback. Owner Acceptance PENDING AT SPRINT LEVEL; published technical PASS authorizes next step under batch launch. Mandatory failure after focused correction stops dependent work; publish honest findings; no skipped mandatory AC counted as PASS. No separate independent review or repeated full suite; no next sprint, tag or release.

## Deliverables and step exit
Five first-class nested modules, config mapping example, native testkit, per-module and combined consumer tests, API/version/license/ownership compatibility documentation.

Report: `docs/reports/EDB-CORE-008.md` (created by executor, not a pre-existing report). Step technical PASS requires applicable mandatory AC and confirmed publication; not release or independent Owner Acceptance. Preserve historical reports; later regressions recorded in QA/sprint report.

Execution 2027-01-02: 14/26 AC PASS; released go-ioresource v0.1.0 mutation/restore incompatibility confirmed by retained diagnostic. [Report](../reports/EDB-CORE-008.md). Mandatory lossless G3 blocked; no upstream/pin/contract edits; QA-001 not started. Owner Acceptance PENDING; resume requires explicit resolution of B-008-01.
