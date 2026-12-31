# EDB-FDN-001 — Foundation implementation (ncruces)

Date: 2026-12-31. Version: 3.0. Status: **TECHNICAL PASS — OWNER ACCEPTED** (owner selected ncruces and requested transition to development). Technical acceptance: PASS (native arm64 runtime NOT_RUN per AC-18; QA-003 mandatory); checkpoint evidence in [report](../reports/EDB-FDN-001.md). Owner Acceptance of implementation: ACCEPTED as PASS on 2026-12-31; see §5.

Authority: [ADR-140](../architecture/ADR-140.md) overrides comparative qualification and former v1.0 design-only scope. [Foundation Design](../architecture/EDB-FOUNDATION-DESIGN.md), [ADR Register](../architecture/ADR-REGISTER.md), [Roadmap](../ROADMAP.md). [ADR-141–151](../architecture/ADR-141-151.md) are normative for format, UUIDv7 identity, managed directory, exclusive ownership, lifecycle and future CLI. [ADR-152](../architecture/ADR-152.md) governs optional descriptive metadata. [ADR-153–159](../architecture/ADR-153-159.md) accepts unified mutation pipeline; FDN only supplies existing internal transaction/lifecycle/admission seam, actual executor CORE-001/002. [ADR-160–168](../architecture/ADR-160-168.md) accepts Application Bootstrap & Schema Manifest; FDN minimal owned creation/catalog only, full manifest bootstrap/compatibility CORE-001, Provision/Migration CORE-007. [ADR-169–178](../architecture/ADR-169-178.md) accepts Codec Extension Contract; FDN only existing UUIDv7/system timestamp metadata, core codecs and registry CORE-001/002. [ADR-179–188](../architecture/ADR-179-188.md) accepts Practical CRUD API; FDN existing seam only, typed CRUD/transactions/GetOrCreate/Batch in Core, optional DX outside FDN. [ADR-189–198](../architecture/ADR-189-198.md) accepts Data Integrity; FDN existing basic format/physical validation only, full schema/constraints/verification in Core and strong references post-P0. [ADR-199–208](../architecture/ADR-199-208.md) accepts Revision History/Watch/Audit; FDN existing internal Tx seam only, P0 MutationContext/observer in Core, independent Watch and History post-P0. [ADR-209–215](../architecture/ADR-209-215.md) final baseline; optional tools and operational details out of FDN. [ADR-216–217](../architecture/ADR-216-217.md) generation-bound migration and incarnation-bound History Restore are later-stage requirements only. [EDB-ARCH-REVIEW-001](EDB-ARCH-REVIEW-001.md) REVIEW COMPLETE / OWNER ACCEPTED, FDN hold released by owner. No separate PoC or Engine Gate.

## 1. Goal and scope

Deliver reusable, buildable Go foundation in this repository, using SQLite via `github.com/ncruces/go-sqlite3` as the sole driver, CGO-free Linux amd64/arm64. Do not write a disposable prototype: internal engine and tests are retained by Core. Root mandatory IOFabric dependency: `go-ioerrors` only. No driver registry, generic storage abstraction, custom VFS, modernc, bbolt or benchmark tournament. No existing product changes or public release.

FDN owns module/package layout, dependency pins, typed UUIDv7 identity generation/validation/serialization, format marker and minimal _ioedb_database catalog/bootstrap, capability compatibility, private managed directory, exclusive owner.lock, safe open/create/close and basic lifecycle/admission seam, connection policy, and small integration smoke for CRUD/Tx/concurrent read-write/restart/backup. Full catalog registries, schema fingerprints, advanced modes, migration/backup Manager and ioedb-cli remain later scope; minimal optional Database Description per ADR-152 only; full descriptive metadata across other catalog descriptors later. No public metadata manager. Full public Database/Namespace/Collection/Record, schema/CRUD begins CORE-001; indices/query/Tx/CAS CORE-002; resource management CORE-003; TTL CORE-004; encryption CORE-005; native Backup/Verify/Restore/Export/Import/Recovery CORE-006; migration CORE-007; optional adapters CORE-008. FDN native backup primitive is not a public Backup API or complete restore implementation. Do not expose a premature stable API or build scaffolding for speculative providers.

Use repository's actual module naming convention and verified released go-ioerrors module path (do not guess a private import, do not use permanent replace). If no canonical EDB module path is available, propose repository-derived path and document it before creating go.mod; if conflict with organization convention, stop for owner. Pin compatible released Go/driver versions and checksum graph. Establish actual SQLite version/source ID and required compile capability, including upstream WAL-reset fix lineage; if not verifiable, block only affected work and report. Do not claim security superiority or power-loss durability from smoke.

## 2. Checkpoint protocol (G0–G5, 30 AC)

Pre-sync: inspect AGENTS.md/local rules, repository identity, branch, remote, HEAD and clean worktree; preserve unrelated changes. Record baseline and task status. Each completed checkpoint: run only relevant deterministic validation, document actual results (including command, arch, version and evidence), commit atomically, push/read back authorized branch (main unless project rules require approved branch). Proceed across checkpoints without routine owner confirmation. Stop dependent work only on actual mandatory FAIL/BLOCKED after reasonable focused diagnosis/fix within task, authorization/provenance/security conflict or unresolved canonical module naming conflict; no endless review loops, no independent reviewer per checkpoint. Optional/conditional checks with explicit allowed limitations are not artificial blockers. Do not waive mandatory AC. A single cumulative self-review at G5. Never mark skipped tests PASS. Avoid actual user data, network services, root privileges, VM provisioning, physical-power simulation or external host changes. Use temp directories, synthetic fixtures, bounded timeouts/cleanup. Do not start CORE-001 or another stage after FDN closure without explicit owner instruction.

### G0 / FDN-C00 — Baseline and module

| ID | Acceptance criterion and evidence |
| --- | --- |
| FDN-AC-01 | Pre-sync recorded: repo/branch/starting HEAD, clean or unrelated changes preserved; ADR-140–217 and roadmap scope confirmed. |
| FDN-AC-02 | Root Go module and package/internal layout exist; chosen canonical path/toolchain documented, no release tag or premature stable API. |
| FDN-AC-03 | Exact released ncruces and go-ioerrors versions pinned, go.sum/module graph verified; no permanent replace, alternative drivers or optional IOFabric SDKs in root graph. |
| FDN-AC-04 | Record SQLite upstream/fix provenance and license/source references; basic dependency and version verification succeeds; no fabricated runtime identity. |
| FDN-AC-25 | Shared RFC 9562 UUIDv7 generator/parser with typed service IDs; canonical JSON/text and 16-byte binary representation, reject Nil/other-version/wrong-variant/invalid explicit ID, document no strict commit order or auth semantics. No arbitrary service string ID. |

### G1 / FDN-C01 — Internal SQLite foundation

| ID | Acceptance criterion and evidence |
| --- | --- |
| FDN-AC-05 | Internal driver integration builds CGO-free; runtime reports sqlite_version(), sqlite_source_id(), required JSON/transaction capabilities; pin and actual source reconciled. |
| FDN-AC-06 | Explicit Create/Open use private managed Database directories, with one active database.edb, native sidecars and stable owner.lock; validate local ownership/paths/identity, missing/existing semantics and fail closed for corrupt/invalid input; no silent create/reset on Open or overwrite on Create. |
| FDN-AC-07 | Verify WAL and synchronous=FULL on managed role connections including fresh/recycled connections; bounded busy/context policy, foreign_keys where applicable, one managed writer and bounded readers. No durability relaxation. |
| FDN-AC-08 | Close drains admissions, releases owned connections/resources before OS owner lock, handles errors and prohibits use after close; root error semantics use go-ioerrors, no raw secret/path leakage on public boundary; test valid and invalid life cycle. |
| FDN-AC-26 | Atomic minimal catalog/bootstrap with fixed documented ioEDB application_id, DatabaseID and StorageGenerationID UUIDv7, format/version metadata and actual required capabilities; verified reopen preserves identity and optional bounded Database Description; omitted/empty is valid, description has no structural compatibility semantics. Foreign SQLite, incompatible format/unknown required capability and incomplete catalog rejected without mutation/reset. |

### G2 / FDN-C02 — Minimal permanent integration tests

| ID | Acceptance criterion and evidence |
| --- | --- |
| FDN-AC-09 | A small test-only SQL fixture via internal engine performs insert/read/update/delete and reopen; values match, no public document API implied. |
| FDN-AC-10 | Successful multi-row transaction commits; forced rollback leaves previous data intact and no partial change; observer reads only committed state. |
| FDN-AC-11 | Controlled concurrent readers and serialized writers finish without lost writes or inconsistent snapshots; bounded lock/cancel case returns safe error, subsequent connection works. |
| FDN-AC-12 | Focused tests run on isolated temp paths with deterministic expected values, bounded waits and no sleeps as correctness oracle; tests remain in normal regression suite. |
| FDN-AC-27 | Independent managed databases operate independently; duplicate owner in same process and separate process denied, unsafe alias/hard-link/symlink paths rejected under managed-root policy; persistent owner.lock and safe private permissions. Relevant focused tests use temp dirs only. |

### G3 / FDN-C03 — Restart and native backup smoke

| ID | Acceptance criterion and evidence |
| --- | --- |
| FDN-AC-13 | Child-process crash test synchronizes on confirmed durable commit and uncommitted transaction; terminate child, reopen, committed marker retained and uncommitted marker absent; evidence states process crash only. |
| FDN-AC-14 | Missing/corrupt database and unsuccessful storage/open path fail closed without destructive reset; report real limitations, no emulated power-loss claims. |
| FDN-AC-15 | Minimal internal ncruces Online Backup primitive uses bounded/cancellable source/destination lifecycle, validates consistent snapshot while normal writer operates; no raw live file copy. |
| FDN-AC-16 | Open verified snapshot in new isolated directory using internal staging/inspection with integrity check, expected committed fixture contents and captured DatabaseID/generation; source unchanged, no overwrite/live cutover, failure/cancellation never reports complete artifact. This is snapshot smoke, not activation of writable restore; fresh generation/cutover and full artifact/restore contract remain CORE-006. |
| FDN-AC-28 | Child crash releases cooperating ownership without deleting owner.lock; reopen under new owner retains DatabaseID/generation, failed open releases resources safely. No unsafe release while driver access remains active; FDN admission seam supports later maintenance without exposing full recovery APIs. |

### G4 / FDN-C04 — Build and regression

| ID | Acceptance criterion and evidence |
| --- | --- |
| FDN-AC-17 | CGO_ENABLED=0 Go build and test-binary compilation succeed for linux/amd64 and linux/arm64; report commands and actual architecture, no runtime claim for cross-build. |
| FDN-AC-18 | Execute normal Go integration tests on available native Linux target; native second architecture smoke if available without provisioning. If unavailable, explicitly mark that runtime evidence NOT_RUN and track mandatory native amd64/arm64 QA-003; not a FDN blocker for absent second target. No emulation as native proof. |
| FDN-AC-19 | `go test ./...`, `go vet ./...`, `go mod verify`, formatting/diff checks pass; race test on supported available toolchain (CGO allowed only for race instrumentation, not production binary), otherwise exact limitation and QA follow-up. |
| FDN-AC-20 | Dependency graph proves sole SQLite driver and root mandatory IOFabric go-ioerrors; no alternative driver/custom VFS/optional adapter imports or unused speculative abstractions. |
| FDN-AC-29 | Minimal catalog IDs persist as 16-byte BLOB in standard byte order, exact canonical roundtrip and versions/capabilities validated across reopen; basic safe Inspect/preflight does not create, repair or enable writes, unsupported modes fail explicitly. |

### G5 / FDN-C05 — Documentation / Git handoff

| ID | Acceptance criterion and evidence |
| --- | --- |
| FDN-AC-21 | Minimal developer docs describe actual build/run, dependency/SQLite identity, internal API and limits; no production readiness/performance claim or stable API promise. |
| FDN-AC-22 | Map all 30 AC to actual evidence and dispositions; old PoC functional coverage mapped to Core/QA per ADR-140; no skipped mandatory checks marked PASS. |
| FDN-AC-23 | Final cumulative review confirms task scope, no secret/fixture DB/binary tracked, clean diff, valid links, all applicable deterministic checks; commits and remote provenance preserved. |
| FDN-AC-24 | Publish on authorized branch, verify remote HEAD and files, clean worktree (or disclose preserved unrelated edits); issue REPORT with status and Owner Acceptance PENDING; stop before CORE-001. |
| FDN-AC-30 | Document managed directory/lock lifetime, format/UUIDv7, descriptive vs structural metadata and actual capability/lifecycle boundaries; preserve no automatic restore and library-mediated access. Trace ADR-141–217 to FDN/Core/optional CLI, with no deferred feature claimed implemented. |

## 3. Deliverables and acceptance

Root go.mod/go.sum; minimal root package and internal implementation (no public mutation framework, existing transaction seam suitable for CORE-001/002); persistent regression tests/fixtures (synthetic only); updated README/developer notes; `docs/reports/EDB-FDN-001.md` containing checkpoint results, 30 AC matrix, commands and reproducible evidence, exact pins/SQLite source ID, architecture matrix, limitations and Git provenance. Lightweight task status/checkpoint evidence may be kept in the same report; do not generate redundant qualification manifests. Keep large logs/artifacts outside Git.

Technical PASS requires each mandatory AC satisfied as written (including honest conditional coverage labels in AC-18/19). Otherwise PARTIAL/FAIL/BLOCKED, with concrete blockers. No separate PoC, no exhaustive upstream test reproduction, no comparative metrics, no VM deployment, no tagging, no QA/P1/Core auto-launch. Full P0 conformance belongs to Core and QA; product-specific hardware/power claims require evidence on actual target. Owner Acceptance remains separate from technical status and Git publication.

## 4. Next step

Owner accepted EDB-ARCH-REVIEW-001 and released hold. EDB-FDN-001 G0–G5 completed with technical PASS; see [evidence report](../reports/EDB-FDN-001.md). Owner Acceptance ACCEPTED as PASS on 2026-12-31. Stop; separately agree the detailed CORE-001 TZ and authorize its launch. CORE-001 NOT STARTED / NOT AUTHORIZED. Preserve native root Backup/Restore and optional embedded backup automation boundaries per ADR-110–119 and ADR-209–211; not FDN work.

**Subsequent delivery organization (2026-12-31):** the next separately launched batch is [EDB-SPRINT-001](EDB-SPRINT-001.md), CORE-001–004 sequentially, not four separate owner launches. This changes delivery organization only; FDN acceptance and evidence unchanged. Sprint 01 is specified, not started or authorized.

## 5. Owner acceptance

2026-12-31 (Europe/Moscow): owner accepts EDB-FDN-001 with status **PASS / OWNER ACCEPTED**. All six checkpoints G0–G5 and 30/30 FDN AC accepted within their written scope. Native Linux amd64 PASS, CGO-free amd64/arm64 builds and test-binary compilation PASS; native arm64 NOT_RUN is the explicitly permitted AC-18 limitation, not a waiver of QA-003. Normal tests, race, vet and module verification reported PASS. No additional FDN tests, driver qualification, separate PoC or Foundation Hardening Sprint requested.

Accepted implementation: `a354e734644b6d49ef373bad8285d31761acbe30` (main); starting HEAD `dbca249f8b7ec0b2f23e184ec0309ff6027ebad1`. Six checkpoint commits; 22 changed files. Original [implementation report](../reports/EDB-FDN-001.md), blob `ee5c2dc67a0b11b28ce05dc6c66af430bdd35d0b`, remains unchanged as the technical handoff with its historical PENDING status. This decision supersedes PENDING as the current acceptance status without altering historical evidence. Remote HEAD, report blob and cumulative diff verified during acceptance; independent runtime retesting was not performed.

Accepted baseline pins: Go toolchain 1.27.5, ncruces v0.39.1, go-ioerrors v0.1.1; runtime SQLite 3.55.0 / source ID as recorded in the report. No release or production qualification implied. Current module path remains `github.com/dshkandevich/io-goedb` per FDN G0; no module migration or dependency repin authorized by acceptance.

Next step: discuss and separately approve EDB-CORE-001 specification, including package dependency direction (avoid root/internal SQLite import cycle when adding public API), catalog evolution and error semantics within existing roadmap scope. Module publication strategy and resource profile policy remain subjects for their appropriate decisions, not FDN blockers. No new ADR, code change, launch or authorization granted here. **CORE-001 NOT STARTED / NOT AUTHORIZED. STOP.**
