# EDB-QA-004 — Security, Compatibility, Supply Chain & Release Candidate (Sprint 03 / step 03.2)

Date: 2027-01-02. Status: **SPECIFIED / NOT STARTED / LAUNCH NOT AUTHORIZED**. Parent batch: [EDB-SPRINT-003](EDB-SPRINT-003.md). This specification grants no execution, infrastructure or publication authority. Accepted ADR remain normative; Sprint02 is not yet accepted. Exact runtime APIs, module paths, profiles and support claims must be derived from the accepted actual candidate, not guessed from historical examples.

## Goal and prerequisite

QA-003 technical PASS with report within owner-launched Sprint03, actual accepted Sprint02 source and evidence. Close final security/compatibility, public API/documentation, licenses/SBOM, module version and release candidate readiness. Produce exact root and optional adapter candidate/release plan and one independent cumulative pre-publication risk review. No release tag, registry publish, actual product deployment or upstream go-libs change. Owner release approval is separate after this step; technical PASS alone does not grant publication.

Normative: [Foundation §§24–29](../architecture/EDB-FOUNDATION-DESIGN.md), ADR-090–109, 110–129, 141–150, 153–159, 169–178, 198, [ADR-213–215](../architecture/ADR-209-215.md), [ADR-216–217](../architecture/ADR-216-217.md), [ADR-140](../architecture/ADR-140.md) and accepted P0 contracts in [ADR Register](../architecture/ADR-REGISTER.md). Reuse accepted QA-001/002 and QA-003 evidence on applicable exact source. No duplicate broad suite solely for this gate.

## Release-candidate rules

- Root module v0.1.0 is the planned first release. Inventory actual supported nested modules (health/runtime/telemetry/resource/secrets and config only if implemented and accepted), canonical module paths, actual released upstream versions/checksums/licenses, package imports, root/adapter/combined graph and independent release versions. Do not invent a module, version, tag, repository or unsupported adapter. Determine proper Go submodule tag prefix and version from actual module directory and tag inventory. No silent upstream upgrade.
- Root and adapter first-release ordering must be explicit: root v0.1.0 tag must be published before dependent adapters can resolve the real version. Before release, validate the exact adapter candidate graph using source-equivalent root candidate (isolated temporary Go module proxy / explicit candidate-local wiring as appropriate, no permanent replace/go.work). Label this as pre-publication, not cold released consumer evidence. Prepare final adapter go.mod/go.sum incorporating exact approved root version, deterministic expected diff and final verification plan. If the root version cannot resolve until publication, distinguish pending publication resolution from functional/security readiness; no claimed published dependency proof. Only this precisely owner-approved mechanical transition is allowed in REL-001, with complete actual released graph/checksum/consumer validation before adapter tag; unexpected code, version, checksum or graph drift requires STOP and fresh owner/review decision. Root release must not depend on nested adapters.
- Review actual code/source tree and release-relevant docs, exact pins, known test evidence, scan reports and compatibility support claims before approval. Freeze immutable source and release candidate commit/tree identities; if final docs-only status commit follows reviewer, explicitly show reviewed source/release-relevant docs unchanged and identify exact proposed publication commit(s). Any release-relevant source/API/security behavior change invalidates applicable evidence/review; no hidden correction/re-review loop.
- Security and supply-chain tools must run on approved local data with bounded outputs, no upload of private source/key material/binaries, no uncontrolled tools installation or unapproved network/credentials. Record exact scanner/tool version and vulnerability dataset/advisory source timestamp/scope, status and disposition; if required data/tool access unavailable, BLOCKED, not scan-clean. Use approved current vulnerability source at execution, actual graph including toolchain/runtime Wasm component; scan is not a blanket absence-of-vulnerabilities claim.

## Checkpoints and acceptance criteria

### G0 — Candidate/evidence preflight (4 AC)

| ID | Acceptance criterion |
| --- | --- |
| Q004-AC-01 | QA-003 PASS, Sprint02 acceptance, authorized scope and exact root/nested candidate SHA/tree/module inventory verified; all relevant prior QA/qualification evidence mapped and still applicable, or affected checks repeated with justification. |
| Q004-AC-02 | Reconcile accepted P0 contract matrix (including R1 corrections, QA002 recovery and QA003 native targets), actual deferred P1/tooling and public API/format boundaries; no unresolved mandatory AC or expired/waived native arm64 requirement. |
| Q004-AC-03 | Capture actual Go/module/SQLite source ID, enabled SQLite and embedded runtime features, exact toolchain/released dependencies, actual license/source provenance and supported module/version/target combinations; no alternate engine or new optional dependencies in root. |
| Q004-AC-04 | Freeze scope, commands, candidate and evidence reuse plan; exact release-candidate identity strategy, approved scan/tool provenance, isolated fixtures, no tags/publication and no extra broad test campaign. |

### G1 — Security boundary and sensitive data review (5 AC)

| ID | Acceptance criterion |
| --- | --- |
| Q004-AC-05 | Verify applicable security threat/assumption matrix against actual code and QA evidence: protected fields AEAD/AAD, key/nonce/version/authentication and revocation/rotation/retirement semantics, no plaintext fallback or unauthorized reveal, key resolution outside writer admission; focused negative cases for gaps. |
| Q004-AC-06 | Inspect and test applicable sensitive data boundaries across ordinary API, error projections, descriptions, SQL/bind/internal fixtures, DB/WAL/temp/backup/logical transfer, adapter logs/traces/metrics and observer panic/error/drop. Use synthetic canaries; no protected plaintext/key material in disallowed sinks; document residual OS/heap/dump/whole-file/metadata leakage limits accurately. |
| Q004-AC-07 | Verify unsafe input boundaries (query/path/payload/codec/manifest/artifact parser, path aliases/symlinks/hardlinks, file permission/ownership, schema/capabilities/restore/import trust, size/time/admission and reentry), with applicable QA negative/fuzz evidence and focused gaps; no public raw SQL, traversal, automatic restore/repair or unbounded parser claim. |
| Q004-AC-08 | Confirm integrity/compatibility and recovery evidence for stale generation/CAS/approval, malicious/corrupt/missing metadata, unknown outcomes, explicit migration/backup and authorization boundaries, TTL visibility and all required key accounting; no durable-audit/delivery/anti-resurrection guarantees outside contract. |
| Q004-AC-09 | Audit root/adapter cross-boundary security and privacy (app-controlled IAM, no implicit provider/global init/network callback under writer, safe bounded telemetry, resource all-guard CAS, no SDK-induced bypass); every known security finding mapped with impact/evidence/disposition, no unaccepted mandatory issue. |

### G2 — Supply chain, licenses, SBOM and vulnerabilities (5 AC)

| ID | Acceptance criterion |
| --- | --- |
| Q004-AC-10 | Verify actual root and each nested go.mod/go.sum, module verification, pinned released upstream commits/tags/checksums and Go toolchain; distinguish actual linked package graph vs expanded module graph. Verify no unapproved replace/workspace/vendor blob, unexpected network component/driver or dependency substitution. |
| Q004-AC-11 | Produce release module inventory and machine-readable SBOM (SPDX or CycloneDX, actual tool/schema/version documented) per root and each intended adapter with exact module versions/checksums and embedded/generated components (SQLite/Wasm/runtime as applicable); document tool limitations and dependency relationship evidence; validate output and digest. |
| Q004-AC-12 | Verify actual project/dependency licenses/notices and source attribution/embedded component provenance, distribution obligations and required included license/notice files from actual sources; uncertainty/conflict escalated, no assumed license/legal certification, no missing mandatory notice. |
| Q004-AC-13 | Run approved Go vulnerability/dependency scan across root + all nested actual graphs (including runtime/toolchain and embedded components as applicable, separate advisory verification if scanner does not cover them). Record scanner/data timestamp, commands, exact findings/reachability, evidence and remediation disposition; no unresolved mandatory/reachable relevant security finding, unavailable required scan is BLOCKED. |
| Q004-AC-14 | Secret/artifact and release tree hygiene checks: no credentials/test/private data/DB/WAL/build outputs or unauthorized upload, no untracked release input, no unexplained generated artifact; document provenance, upstream security/support limitations and accountable owner for any genuinely nonmandatory residual risk. |

### G3 — Compatibility, API and module/version matrix (5 AC)

| ID | Acceptance criterion |
| --- | --- |
| Q004-AC-15 | Publish explicit supported compatibility matrix: Go toolchain/min directive as actually verified, target OS/arch/FS, physical format, schema/codec/index versions, artifact/backup/export versions, root/adapter versions and supported/unsupported combinations; independent version axes and fail-closed behavior; no unproven older experimental format support. |
| Q004-AC-16 | Verify current public exported API and GoDoc against contract and retained examples/tests; clarify experimental/pre-v1 API policy, versioning/deprecation and migration procedure, supported feature/error outcomes and intentionally deferred features; no accidental internal engine leakage, implicit upgrade or stability claim beyond v0.1.0. |
| Q004-AC-17 | Independently build/run isolated pre-release candidate consumers with GOWORK=off: root standalone, each supported adapter and combined consumer; verify actual package/module graphs, versions, optional integration semantics/cases and no permanent replace/local path dependency. Clearly label temporary candidate wiring and no post-tag evidence claim. |
| Q004-AC-18 | Explicit root-first version/tag/commit plan and adapter compatibility table from actual modules/tag inventory; exact approved dependency versions, root reference and mechanical post-root resolution/diff plan (if needed); validate module-path/tag-prefix rules and no tag collisions or unexpected MVS selections. |
| Q004-AC-19 | Compare actual supported consumer graphs and target support with QA003 measurements and QA001 functional evidence; resolve material incompatibilities before release, no silently excluded mandatory adapter or hidden upgrade; exact runtime/toolchain/format compatibility matrix published. |

### G4 — Developer/release documentation and candidate validation (5 AC)

| ID | Acceptance criterion |
| --- | --- |
| Q004-AC-20 | Complete accurate README, GoDoc/API reference, developer/user integration examples for root, typed schema/CRUD/transactions/TTL/protected fields, native backup/restore/logical transfer/migration and testkit; runnable representative examples, no missing required configuration or unsafe production example. |
| Q004-AC-21 | Operations guide reflects measured native targets/profiles, disk/WAL/maintenance/backup workspace, key/provider lifecycle, explicit restore/reconciliation, migration approval/generation and error/unknown outcomes, private-path/ownership/dependency access prerequisites; limits and unsafe configurations explicit. |
| Q004-AC-22 | Release notes/changelog for root and each supported independent module, correct module paths/import/get instructions, license/notice/SBOM locations, known limitations and support policy; no misleading stable v1/production certification, no release tag or artifact publication. |
| Q004-AC-23 | Reconcile final candidate tree: verify changed scope, normal/race/vet/mod/build/format and native QA evidence on same relevant source from earlier QA or rerun only invalidated checks once; actual examples compile/run; docs links/AC IDs/version matrix, no tracked temporary artifacts or secrets. |
| Q004-AC-24 | Prepare release packet with exact proposed root commit/tree, adapter candidate identities/version/tag plan, approved-only post-root pin resolution scope, source/release-doc digests, SBOM/notice provenance, actual test evidence and residual limitations, recovery/partial-publish plan and owner approval fields. No tag/publish. |

### G5 — Single independent pre-release review and report (4 AC)

| ID | Acceptance criterion |
| --- | --- |
| Q004-AC-25 | Exactly one independent read-only cumulative Sprint03 risk reviewer (not implementer) assesses QA003/004 candidate/evidence, applicable accepted Sprint02 baseline, security/contract/supply-chain/compatibility/release plan, residual risks and proposed publication identities. Review focuses on actual release readiness and changed source/claims, not repeat of all historical ADR or full runtime suites. |
| Q004-AC-26 | Reviewer PASS; all mandatory findings closed, no silent severity/AC downgrade or unresolved required scan/target/module evidence. FAIL/BLOCKED/absent reviewer -> STOP and concrete findings; no in-session source correction/re-review loop, no publish. Freeze reviewed release-relevant source, plan and docs; identify any final governance-only commit separately. |
| Q004-AC-27 | Final packet/report includes 28 AC, 6 checkpoints, candidate and reviewer exact SHA/tree, all mandatory dispositions, matrices, reproducible tests/scans/SBOM digests, compatibility and known limitations; publish main with scoped readback and status, prepare explicit request for separate Owner release approval. |
| Q004-AC-28 | Technical PASS with report and publication confirmed; document RELEASE APPROVAL PENDING, root+adapter exact planned tag/version/candidate/graph and authorized publication prerequisites. STOP before any tag or artifact release until Owner approves that exact plan. No automatic REL-001 publication. |


## Execution and report

Read synchronized AGENTS, roadmap, parent TZ, previous step reports and applicable ADR. Start from accepted current main, preserve previous reports and any unrelated WIP; pre-sync/fetch/FF only. Use bounded synthetic fixtures and isolated owned paths, no production data, no privileged host changes, no actual product deployment or upstream go-libs edits. At each checkpoint perform only assigned targeted verification; record commands, exit codes, actual candidate, environment, timings, evidence, limitations and failed attempts; commit/push/readback scoped changes, no empty commit. No full independent review at each checkpoint. Mandatory failure after bounded diagnosis: stop dependent work, report honest FAIL/BLOCKED/PARTIAL; no silent waiver, no automatic loops. Technical PASS requires every mandatory AC and confirmed publication; not Owner Acceptance. Preserve historical reports. Report: `docs/reports/EDB-QA-004.md`. This step has 6 checkpoints / 28 AC. QA-004 supplies the single independent Sprint03 reviewer before irreversible publication; S-G1 reuses it and post-tag evidence, no second review for unchanged approved candidate. Technical PASS / RELEASE APPROVAL PENDING is the mandatory separate publication gate.
