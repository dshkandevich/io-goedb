# EDB-FDN-001 — Foundation Qualification Contract & PoC Readiness Design

Version 1.0 · 2026-12-31 · **TZ READY / EXECUTION NOT STARTED**  
Project: go-ioedb / DVUE / IOFabric.  
Normative: [Foundation Design v1.0](../architecture/EDB-FOUNDATION-DESIGN.md), [ADR Register](../architecture/ADR-REGISTER.md), [Roadmap v1.0](../ROADMAP.md), [Backup API follow-up](../architecture/BACKUP-API-DISCUSSION.md).  
Prerequisite: separate owner instruction to execute EDB-FDN-001. This document publication is not that instruction. Subsequent owner acceptance and a separate explicit launch are prerequisites to any EDB-POC-001 execution.

## 1. Objective / Definition of Done

Produce a reproducible **design-only** qualification contract and exact, separately executable future PoC task specifications; freeze assumptions and decisions before experiments. Prove internal consistency, availability/provenance of selected candidate releases/metadata, transparent unresolved inputs, traceability of every mandatory P0 technical decision to future evidence; not engine correctness/performance. EDB-FDN-001 executes no PoC, no test harness implementation and no hardware changes. C0 is design gate only; eventual engine selection C8 is owner-controlled after real evidence. Future critical runtime AC are NOT_RUN until their designated stage; do not report them as PASS here. Every mandatory FDN AC must have evidence; if any mandatory source/constraint unresolved, status BLOCKED/PARTIAL and owner review, not PASS. Technical PASS requires design AC success; Owner Acceptance separately PENDING until explicit owner approves exact contract, frozen candidate/version/limits and readiness to execute named future task. Proposed values must not silently become production defaults.

## 2. Scope / prohibitions

Allowed on later explicit FDN execution: read repo/remote docs and released source metadata, upstream release tags/commits/go.mod/license/security/release notes, public technical references; isolated read-only metadata/checksum verification as available (no Go build/run/test; no production credential exposure, no go.mod initialization or dependency changes in root). Read-only environment inventory with owner authorization and no SSH to production; request owner for missing intended platform/limits, no creation or mutation of VM/storage/network. Work only docs/qualification and task drafts/roadmap/ADR register consistency updates within allowed scope; architecture changes require separate decision, record discrepancy rather than silently modify approved ADR. If stable pin/checksum/auth/target evidence cannot be verified, explicitly BLOCKED with missing item and next question. Public repo mirror not proof of actual private GitLab publication. Do not select candidates via benchmark claims.

Forbidden: implementing go-ioedb, creating/compiling/running test modules/harness or fixtures, download/installation for running drivers, go test/race/vet/build/benchmark, executing fault injection or restore/drills, launching/resizing VM or touching data, provisioning a network/disks, using real secrets, modifying existing ioXXX or upstream go-libs, starting EDB-POC-001/002/003/004, EDB-GATE-001 or Core/QA/P1, release/tag/CI activation. No hidden command execution as part of document validation. Only static document/link/schema/traceability verification. No automatic progression to PoC even if all FDN AC PASS.

## 3. Deliverables (produce on execution, not created now)

Under docs/qualification/edb-fdn-001/ (relative to repo, filenames exact for task):
- CONTRACT.md — decision hierarchy, PoC boundaries, three qualification tiers and engine comparison roles; signed-off scope.
- ADR-TRACEABILITY.md — ADR-001–139 coverage table, earlier source status/resolution, stage/AC and evidence references; accepted P1 not baked into P0; unresolved decisions and assumptions register.
- CANDIDATE-PINS.md and candidate-pins.json — exact driver/root/control/Go/SQLite lineage, expected compile options, source URLs/refs/checksums/license/MVS, evidence status, known-risk/remediation; actual runtime compile/source IDs remain NOT_RUN until PoC.
- ENVIRONMENTS.md and profiles.json — named intended targets, host/guest/ARM distinction, resource limits, FS/cache/IO/clock topology, privacy and approval status, resource/latency/throughput thresholds.
- FIXTURES-WORKLOADS.md and workloads.json — deterministic seed/schema/dataset/distribution/operations, canonical keys and SQL layout comparison, native vs semantic tests, product-like scenarios and fixed workloads.
- HARNESS-DESIGN.md — test-only candidate modules, process controller, correctness reference model, operation/ACK history checker, measurement and evidence format.
- FAULT-MATRIX.md and fault-matrix.json — injected point, trigger evidence, expected result by phase, fault-layer/target/repetition, independent oracle and safe guard, future AC.
- POC-AC-MATRIX.md and poc-ac-matrix.json — original §14 AC-01–18 mapped to future tasks/checkpoints and uniquely keyed subcases; requirement level, targets, preconditions, oracle, proof, expected/NOT_RUN; conditional N/A approval.
- BACKUP-QUALIFICATION.md — native root backup requirements and primitive qualification, future full Core/QA coverage, no schedule redesign without ADR.
- EDB-POC-001-DRAFT.md / EDB-POC-002-DRAFT.md / EDB-POC-003-DRAFT.md / EDB-POC-004-DRAFT.md / EDB-GATE-001-DRAFT.md — future independent TZ candidate packages; include prerequisites, exact test design and run procedure, checkpoints/AC, stop conditions, cleanup plan and explicit NOT_AUTHORIZED. EDB-POC-003 conditional, not a launch command. No runnable harness code.
- CHECKPOINTS.md, FDN-AC-MATRIX.md, REPORT.md — evidence refs/current commit identity, pass/fail/blocked summary, unresolved owner choices, final status, next step. Document-only validation report and Git provenance readback; avoid self-referential final hash (report records content commit/checkpoint, final commit verified externally and in final response).

JSON manifests are inert machine-readable plans with format version, stable IDs, units, source provenance and status; schema/field descriptions and deterministic parse/duplicate/crossref checks (static metadata only). No secret bytes or unrestricted paths. Use relative links; immutable evidence references and timestamps. If some package cannot be completed, publish truthful partial checkpoint and STOP after mandatory failure, retain prior evidence.

## 4. Checkpoint / gate protocol

Pre-sync read-only: verify repository identity, current branch and remote, clean worktree or preserve unrelated changes and stop on conflict. Record starting HEAD/tree and baseline docs; do not rewrite history. Plan checkpoints FDN-C00–C07 (C0 external Foundation checkpoint is accomplished only after technical PASS + owner acceptance, not confused with PoC C1–C8). For each checkpoint: inspect prerequisite, deliver files, static validate, map AC and evidence, atomic commit/push allowed docs to main (or owner-approved branch if required), verify remote equality, then continue only if mandatory AC PASS. If user-owned changes appear or remote advanced unexpectedly, stop or reconcile explicitly without force/overwrite; no unrelated edits. Failure checkpoint may contain partial outputs and exact blocker, not false PASS. Final single cumulative static review of architecture/traceability before REPORT. No repeated costly review loops or spawning independent agents unless specifically authorized. Git publication and owner acceptance distinct. 

## 5. Acceptance criteria (48 mandatory design AC)

All AC below qualify the **documents/plan only**; an AC that describes a future test requires a complete test design, not executing it. No actual AC PASS now. 8 gates × 6 AC. Checkpoints stop on mandatory FAIL/BLOCKED; no auto-fix loop or waiver. If owner cannot provide required evidence, report concrete blocker. Technical PASS is all 48 FDN AC PASS, not the 18 future PoC AC, with Owner Acceptance PENDING.

### G0 / FDN-C00 — Baseline and boundaries

Checkpoint outputs: CONTRACT.md, CHECKPOINTS.md.

| ID | Criterion | PASS evidence |
| --- | --- | --- |
| FDN-AC-01 | Repository provenance | Record actual remote, branch, starting commit/tree and baseline version; no unreviewed mutation or unrelated diff. |
| FDN-AC-02 | Authorization boundary | Explicit design-only scope and stop list, no implementation/test/VM/PoC tags; execution only after separate task instruction. |
| FDN-AC-03 | ADR inventory | All 139 unique IDs, continuous 001–139, 129 detailed accepted and initial 10 status/resolution preserved. |
| FDN-AC-04 | Authority and drift | Cross-reference canonical sections, detect conflicts and document exact proposed resolution; no unilateral change to accepted ADR. |
| FDN-AC-05 | Qualification tiers | Distinguish PoC primitives, full Core/QA and product deployment; no runtime qualification claim from document. |
| FDN-AC-06 | Roadmap consistency | Map C0–C8 and P0/P1 IDs, 6 Foundation (one conditional), 8 Core, 5 QA/release, 6 separate P1; no automatic continuation. |

### G1 / FDN-C01 — Exact candidates and upstream provenance

Checkpoint outputs: CANDIDATE-PINS.md, candidate-pins.json.

| ID | Criterion | PASS evidence |
| --- | --- | --- |
| FDN-AC-07 | Modernc pins | Select exact released modernc candidate with tag/commit/module checksum/provenance, Go and libc manifest match; verify source or BLOCKED. |
| FDN-AC-08 | Ncruces pins | Select exact released challenger with tag/commit/module checksum/provenance and actual Wasm translation/VFS lineage; no guessed dependencies. |
| FDN-AC-09 | SQLite lineage | Document embedded SQLite version/source lineage expected for both, WAL-reset fix/backport provenance and current relevant upstream issues; actual runtime probe pending. |
| FDN-AC-10 | Control and conditional research | Pin bbolt control; document equivalent durable settings and common semantics, Badger/RAM/Any Store conditional/research reasons. |
| FDN-AC-11 | Dependency and license | Record expected resolved module graph and Go toolchain constraints, go-ioerrors candidate and relevant IOFabric adapter graph risk; licenses and hash evidence; no mandatory optional stack. |
| FDN-AC-12 | Runtime capabilities plan | List future CGO-free build/native amd64/arm64 smoke, compile options/source ID, JSON/index/query/Tx/interrupt/backup/checkpoint/type error probes; none executed. |

### G2 / FDN-C02 — Environments and numerical budgets

Checkpoint outputs: ENVIRONMENTS.md, profiles.json.

| ID | Criterion | PASS evidence |
| --- | --- | --- |
| FDN-AC-13 | Target inventory | Document intended isolated AMD64/ARM64 targets, actual availability/evidence, owners and permission requirements; missing critical input explicit BLOCKED; no provision. |
| FDN-AC-14 | Platform reproducibility | Record proposed OS/kernel, FS/local disk, guest/host caching, CPU/cgroup/clock, safety reserve, no global cache dropping; no performance from emulation. |
| FDN-AC-15 | Edge/Balanced/Server profiles | Restate baseline 1/512MiB, 2/1GiB, 4/4GiB; reader/cache per §24.3, explicit scopes/units and candidate vs final thresholds. |
| FDN-AC-16 | Performance targets | Specify target fixed offered mix/rates 100/500/2000 ops/s and provisional p95/p99 GET 5/20, query 20/80, write 30/100 ms or owner-approved revision, exact selectivity/page/payload/index config. |
| FDN-AC-17 | Resource budgets | Specify RSS steady/peak 96/192, 192/384, 512/1024 MiB candidates, separate heap/PSS/cgroup/cache/IO; define WAL/temp/backup/disk headroom and maintenance time thresholds or explicit unresolved owner choices. |
| FDN-AC-18 | Threshold freeze | Owner decision packet lists all numeric/capability/media constraints; no retroactive tuning, production SLA claims or unstated waiver. Rejected/overloaded/late requests counted, target completion rule explicit. |

### G3 / FDN-C03 — Fixtures, workloads and benchmark protocol

Checkpoint outputs: FIXTURES-WORKLOADS.md, workloads.json, HARNESS-DESIGN.md.

| ID | Criterion | PASS evidence |
| --- | --- | --- |
| FDN-AC-19 | Deterministic fixture | Versioned seed, datasets 1k/10k/100k optional 1M stress, 256B/1KiB/4KiB and selected 16KiB, canonical JSON/type/null/missing/uniqueness distribution and safe synthetic payloads. |
| FDN-AC-20 | Layouts and baseline fairness | Hybrid physical table per collection vs controlled shared-table reference, 1/10/100/500 collections; raw-vs-semantic separate, same results and encode/decode; bbolt not treated as full implementation. |
| FDN-AC-21 | Operation matrix | GET/CRUD/index equality/range/sort/keyset/page, Tx across collections, CAS/ABA, TTL/consume/read clock, long reader/WAL, maintenance/security and backup primitive workloads. |
| FDN-AC-22 | Representative workloads | ioKeryx Edge, ioKleis synthetic IdP, local store 100k plus multi-DB memory; no production access; required vs stress/conditional cases. |
| FDN-AC-23 | Durability comparison | WAL/FULL verified per connection and reconnect, one managed writer and bounded readers, cache/mmap/page/temp/checkpoint settings; native KV sync parity; no unsafe fast-mode ranking. |
| FDN-AC-24 | Measurement design | Warmup 30s, 120s x5, alternating order, 30min sustained and finalist soak 2–4h candidates; fixed offered/closed-loop, latency histograms/tails, queues/errors; cold labels, raw per-run data and no cherry-picking. |

### G4 / FDN-C04 — Oracle, fault injection and native backup

Checkpoint outputs: HARNESS-DESIGN.md, FAULT-MATRIX.md, fault-matrix.json, BACKUP-QUALIFICATION.md.

| ID | Criterion | PASS evidence |
| --- | --- | --- |
| FDN-AC-25 | Independent correctness oracle | Define sequential reference and concurrent invariant/legal-history model; transaction markers and observer records independent of engine, safe synthetic input. |
| FDN-AC-26 | Durable acknowledgement oracle | Independent durable journal outside faulted storage, intent/ACK/rollback/unknown distinction, full or absent for unknown and no auto replay, later overwrite/deletion accounted. |
| FDN-AC-27 | Deterministic fault layer | Plan actual triggered phase/branch/return evidence for ENOSPC, EIO/short write/fsync, busy/cancel, rename/close, checkpoint and restore/migration; no mocking after committed result. |
| FDN-AC-28 | Process/guest/media separation | Separate SIGKILL, abrupt guest stop, fault block/VFS and physical/flush model, target provenance, safe isolated volumes and required repetitions/branch evidence; unavailable proof honest BLOCKED. |
| FDN-AC-29 | Recovery/security/TTL | Corruption/readiness/quarantine, no silent reset; exact storage generation, stale CAS/cursors, TTL no resurrection, key policy and protected-field canary checks; known vs unknown error classification. |
| FDN-AC-30 | Native Backup API | ADR-110–119 root-level P0; online/quiesced, verify, staged Restore/Import, manifest/authenticity and failure/unknown, key/TTL/CAS & before migrations; primitive PoC vs CORE-006/007 & QA. Optional schedule/retention discussion only. |

### G5 / FDN-C05 — Future PoC AC matrix and task packages

Checkpoint outputs: POC-AC-MATRIX.md, poc-ac-matrix.json, EDB-POC-* drafts, EDB-GATE-001-DRAFT.md.

| ID | Criterion | PASS evidence |
| --- | --- | --- |
| FDN-AC-31 | Original AC mapping | Every original §14 AC-01–18 appears once in baseline mapping with candidate/target applicability and unique future subcase IDs; no lost mandatory coverage. |
| FDN-AC-32 | EDB-POC-001 contract | C1 caps/build/native smoke, C2 conformance both drivers, C3 comparable metrics and controlled layout/cache sensitivity, exact evidence/stops. |
| FDN-AC-33 | EDB-POC-002/003 contracts | C4 bbolt raw + equivalent control, conditional Badger; C5 RAM research only if measured need/explicit permission, N/A owner disposition, no default run. |
| FDN-AC-34 | EDB-POC-004 contract | C6 fault/target/resource/soak with independent external ACK, C7 native backup/migration/security proof of feasibility, no feature completeness claim; exact hit/run evidence. |
| FDN-AC-35 | Engine Gate contract | C8 candidate comparison, all mandatory hard gates non-compensating, threshold/materiality criteria (candidate 20%), tie/risk handling, owner-select one driver; neither pass => stop. |
| FDN-AC-36 | Execution gate and safe cleanup | Each task draft independently authorized, pre/post immutable evidence, failure stop, test-only data and cleanup scoped to explicitly owned test resources; no implicit Core launch. |

### G6 / FDN-C06 — Static consistency, compatibility and change control

Checkpoint outputs: ADR-TRACEABILITY.md, FDN-AC-MATRIX.md, CHECKPOINTS.md.

| ID | Criterion | PASS evidence |
| --- | --- | --- |
| FDN-AC-37 | Trace every accepted ADR | Map detailed ADR-011–139 to future task/state/AC families; early status resolution, no mandatory case mislabeled P1, no P1 required implementation now. |
| FDN-AC-38 | IOFabric boundaries | Explicit mandatory root go-ioerrors, optional separate versioned adapters, app-owned IAM/Centrix/Artifact, no root schedule/network or callback-side effects. |
| FDN-AC-39 | Backup/migration order | CORE-005 security primitives, CORE-006 native backup restore, CORE-007 migrations/re-encryption controlled prerequisite; no migration without valid backup. |
| FDN-AC-40 | Machine-readable plan checks | JSON parse/static structure, unique IDs, references/units, exact 18 parent AC and crossrefs; no measurements fabricated or runtime evidence statuses PASS. |
| FDN-AC-41 | Documents and links | Crosscheck files/relative links consistent, no conflicting old Core numbering/Watch P0/scope; document review findings and fix only documentation. |
| FDN-AC-42 | Evidence confidentiality | No secret data, production config or private host credentials; traceable source refs and limits, allowlist safe raw evidence and large external artifact checksums. |

### G7 / FDN-C07 — Final technical closure and owner handoff

Checkpoint outputs: REPORT.md, final FDN-AC-MATRIX.md, CHECKPOINTS.md.

| ID | Criterion | PASS evidence |
| --- | --- | --- |
| FDN-AC-43 | Evidence and status completeness | 48 FDN AC with evidence per item and actual PASS/PARTIAL/FAIL/BLOCKED, blocked dependent tasks not skipped PASS; future PoC AC explicitly NOT_RUN. |
| FDN-AC-44 | Checkpoint publication | Every completed checkpoint has atomic commit/push remote proof and scope summary; no history rewrite or unrelated files. |
| FDN-AC-45 | Final cumulative review | Compare final plan to all ADR, proposed vs owner-approved thresholds, no hidden waiver; document outstanding questions and exact blockers. |
| FDN-AC-46 | Permitted change scope | Final diff docs only, no Go module/code/harness/test artifacts or environment changes, no release tags, no executed PoC. |
| FDN-AC-47 | Owner decision packet | Summarize candidate pins, unresolved target/budget choices, ready/blocked prerequisites, explicit owner acceptance PENDING and separate approval for named next task. |
| FDN-AC-48 | Stop and readback | Verify final branch HEAD=remote, contents present, clean worktree or explain unrelated user changes, technical status truthful; stop before EDB-POC-001. |

## 6. Mandatory trace map: §14 original PoC AC (all NOT_RUN)

This is the minimum parent map for the required future matrix. FDN expands each with stable child IDs and applicable candidate/target, exact oracle, repetitions, preconditions/budgets, required/conditional and evidence file. Preserve originals; not redefine them by convenience. Full production requirements beyond primitives are mapped to Core/QA too, particularly crypto key lifecycle and full restore/migration. Candidate failures can stop its later stages, not make skipped tests pass.

| Existing AC | Subject | Future stage / checkpoint | Planned status |
| --- | --- | --- | --- |
| AC-01 | Versions, environment, fixture | POC-001 C1 | NOT_RUN |
| AC-02 | CGO-free build and actual architecture runtime | POC-001 C1 / POC-004 C6 | NOT_RUN |
| AC-03 | CRUD, scopes, schema, codecs | POC-001 C2 | NOT_RUN |
| AC-04 | Indexes and query oracle | POC-001 C2/C3, POC-002 C4 equivalent subset | NOT_RUN |
| AC-05 | Multi-record/multi-collection atomic Tx | POC-001 C2 / POC-004 C6 | NOT_RUN |
| AC-06 | CAS/concurrency, cancellation | POC-001 C2 / POC-004 C6 | NOT_RUN |
| AC-07 | Absolute TTL/read visibility/clock | POC-001 C2 / POC-004 C6/C7 | NOT_RUN |
| AC-08 | At-most-once consume/ack after reboot | POC-001 C2 / POC-004 C6 | NOT_RUN |
| AC-09 | Process crash, committed/unknown/rollback | POC-004 C6 | NOT_RUN |
| AC-10 | Power/OS crash separate evidence | POC-004 C6, deployment gate | NOT_RUN |
| AC-11 | Disk full / I/O failures | POC-004 C6/C7 | NOT_RUN |
| AC-12 | Damage / missing file, fail closed | POC-004 C6/C7 | NOT_RUN |
| AC-13 | Physical backup online/quiesced/restore | POC-001 primitives / POC-004 C7 | NOT_RUN |
| AC-14 | Logical export/import primitives and confidential policy | POC-004 C7 | NOT_RUN |
| AC-15 | Migration primitives and compatibility | POC-004 C7 | NOT_RUN |
| AC-16 | Protected fields/canaries and rotation/restore feasibility | POC-004 C7 | NOT_RUN |
| AC-17 | Actual resource/performance targets | POC-001 C3 / POC-002 C4 / POC-004 C6 | NOT_RUN |
| AC-18 | Explicit engine decision evidence & owner approval | EDB-GATE-001 C8 | NOT_RUN |

## 7. Required mechanical report shape and final statuses

Report header: task IDs/checkpoint dates, initial and final commit or documented readback provenance, source refs, architecture v1.0, exact candidate/version/limits approvals vs proposals, status table G0–G7 and FDN-AC-01–48 with links, all future PoC cases NOT_RUN, explicit incomplete/input requests. Gates technical result PASS only when all mandatory FDN AC PASS; PARTIAL/FAIL/BLOCKED otherwise, owner acceptance PENDING. Do not claim C0 approved until owner decides. Final output: summary of files/commits, blockers and next action; no tests/benchmarks/environment creation. Owner acceptance separate; PoC remains NOT STARTED. Stop after publishing/reporting.

## 8. Expected follow-up owner decision (not a command)

Review exact pin matrix, realistic hardware/VM plan, budget/SLO targets and mandatory scenarios; approve or change explicitly, version contract and reroute affected design checkpoints. If accepted, issue separate command for EDB-POC-001 alone; do not start other PoC, Gate, Core or P1 from FDN result. Discuss optional embedded backup policy separately per backup note; no blocker to P0 native backup. 
