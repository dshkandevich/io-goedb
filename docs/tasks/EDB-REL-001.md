# EDB-REL-001 — Immutable Root & Adapter Release, Cold Consumers (Sprint 03 / step 03.3)

Date: 2027-01-02. Status: **SPECIFIED / NOT STARTED / LAUNCH NOT AUTHORIZED**. Parent batch: [EDB-SPRINT-003](EDB-SPRINT-003.md). This specification grants no execution, infrastructure or publication authority. Accepted ADR remain normative; Sprint02 is not yet accepted. Exact runtime APIs, module paths, profiles and support claims must be derived from the accepted actual candidate, not guessed from historical examples.

## Goal and prerequisite

Publish approved root v0.1.0, then supported independently versioned nested modules, with immutable tags, exact source/checksum provenance, clean remote consumers and explicit partial-publication recovery policy. Prerequisite QA-003/004 technical PASS with reports, accepted Sprint02, launched Sprint03, and **separate Owner RELEASE APPROVAL for exact candidate and release plan** from QA-004. No tag creation (even local release tag) or artifact/registry publication before this decision. If approval absent or differs from actual candidate, STOP. No automatic release on sprint launch or QA-004 PASS. Release technical result and Sprint03 Owner Acceptance remain separate.

Normative: [ADR-140](../architecture/ADR-140.md), [ADR-213–215](../architecture/ADR-209-215.md), ADR-120–129, [Foundation §§26,29](../architecture/EDB-FOUNDATION-DESIGN.md), [QA-004](EDB-QA-004.md), [Sprint03 TZ](EDB-SPRINT-003.md) and AGENTS. No new functionality, pin upgrades, format migrations, production services, additional P1 or CLI. Do not publish private dependency artifacts or upstream modules; use only authorized release destinations/canonical module access, do not expose credentials or assume all dependencies publicly accessible. Do not create GitHub Releases/assets, external registries or upload SBOM to additional destinations unless included in approval.

## Publication safeguards

- Only exact owner-approved root commit/tree, version/tag, adapter modules/version/tag plan, allowed mechanical root-pin resolution and destinations. Fetch actual main/tags; verify through local/remote ref reads and approved plan. If existing tag/version is present, inspect its object/peeled target and provenance; identical previously approved publication may be reconciled, divergent tag or unapproved prior publication -> STOP. Never delete/move/recreate published tag, force-push, overwrite artifact or claim rollback via tag mutation. Prefer annotated tags; record tag object and peeled commit. If signing is required per approved plan, use authorized signing only; do not claim signature otherwise.
- Root publication and dependent module publication are ordered; approve root and adapter path prefixes/version plan, exact candidate(s) and mechanical transition before any publish. Do not require nonexistent v0.1.0 to resolve as if already released. After root tag verified, resolve real root v0.1.0 in each adapter using authorized remote module access, GOWORK=off, isolated caches and no replace. Compare resulting diff/checksums/graph to approved plan and source-equivalent pre-release candidate. If any unexpected changes, including actual graph/MVS, checksum, public source or compatibility, STOP before adapter release and request decision; no extra unreviewed features. Commit approved mechanical pin/checksum updates, run actual module and affected combined checks, record final adapter commit/tree and approval-plan equivalence before tag. If plan cannot uniquely authorize exact release-relevant changes, require explicit additional approval of adapter commit before tag. No re-review for unchanged source with precisely approved mechanical resolution, but no tag with invalidated mandatory qualification/security evidence.
- Use isolated external consumer directories outside repository, fresh module caches and GOWORK=off; no replace, local checkout, ambient workspace, previous cache or Git credentials in evidence. Actual fetch of published modules and root/adapter graph; use appropriate private module direct/proxy access from owner-approved configuration. Test compatibility from actual remote tags, not a local candidate, pseudo-version, candidate proxy or fabricated module. Verify checksums and actual module graph/imports. Distinguish access-limited modules from public availability; inaccessible required distribution -> BLOCKED/partial rather than claim.
- Publication may be partially successful. Record precise released/not released modules, remote tag objects/peeled commit, checksums, artifacts and actual consumer status. STOP dependent publication after mandatory failure, retain valid published root/tags, communicate remediation/new version decision. No blind retries of unknown publish; reconcile actual remote state first.

## Checkpoints and acceptance criteria

### G0 — Owner release gate and publication preflight (4 AC)

| ID | Acceptance criterion |
| --- | --- |
| REL-AC-01 | Verified accepted Sprint02, launched Sprint03, QA003/004 PASS/report and single independent reviewer PASS; explicit separate Owner release approval of exact root candidate commit/tree, version v0.1.0, adapter release plan/allowed mechanical transitions, destinations and limitations. Absent/mismatch -> BLOCKED, no tags. |
| REL-AC-02 | Git synchronized, actual repository/branch/main/tags/ref state identified, proposed tag names/versions checked against actual module paths and remote history; reviewed source/approved release docs and SBOM/notice digests still match, no unrelated WIP or candidate drift. |
| REL-AC-03 | Confirm exact per-module versions, approved root/adapter dependency graph, credentials/access capability without disclosure, immutable publication operations, approved tag signature policy and root-first order; validate expected root-pin transition and release commit identity protocol. |
| REL-AC-04 | Define isolated fresh consumer/cache directories and exact commands for remote ref/readback, Go download/checksum/normal/race/vet/mod/build/graph, accepted native/cross evidence, bounded stop/partial-release reconciliation plan. No registry/tag write until gate PASS. |

### G1 — Root v0.1.0 publication and remote proof (5 AC)

| ID | Acceptance criterion |
| --- | --- |
| REL-AC-05 | Final root release tree matches approved candidate/reviewed source and release docs; root go.mod/go.sum/pins and package graph exact, changelog/license/notices/SBOM digests verified; no temporary candidate overrides, unapproved source or generated output in tree. |
| REL-AC-06 | Create/publish annotated root v0.1.0 tag at exact approved commit with approved signature policy if applicable; non-force publication and bounded reconciliation; verify actual remote tag object + peeled SHA and root release tree, main retains approved history. |
| REL-AC-07 | Fresh independent root-only external consumer on native Linux amd64 installs/imports exact published v0.1.0 via actual approved remote access, GOWORK=off, no replace/local source, fresh cache; verify go mod download JSON/checksum/module graph and no optional adapter/SDK imports. |
| REL-AC-08 | Root consumer normal tests, race (supported native toolchain), vet, mod verify, CGO-free build and actual API smoke using synthetic owned persistent DB (typed CRUD/Tx/TTL, security/provider, backup/restore or representative applicable API), exact expected behavior and artifact cleanup; no dependency substitution. |
| REL-AC-09 | Root release content/provenance record: actual tag/peeled commit/tree, module version and h1/go.mod sums, Go/SQLite pins, notice/SBOM digests, consumer evidence and supported native/cross qualification mapping; no root success inferred from tag alone. |

### G2 — Independent adapters: real root pin and ordered publication (5 AC)

| ID | Acceptance criterion |
| --- | --- |
| REL-AC-10 | Verify actual supported adapter inventory from QA004; resolve root v0.1.0 in isolated real remote module graph, exact checksum matches G1; perform only precisely approved mechanical pin/checksum changes where necessary, scoped commit and readback. Unexpected drift -> STOP before corresponding tag. |
| REL-AC-11 | For each supported nested module validate exact final candidate/tree/import path, upstream and root pins/MVS compatibility, actual module normal/race/vet/mod verify/CGO-free build and testkit/examples as applicable; retain applicable QA003/004 evidence or re-establish invalidated mandatory checks; no permanent replace/workspace. |
| REL-AC-12 | Publish each independent approved adapter version using correct actual submodule tag prefix and approved exact commit/tree; root published/verified first, no unauthorized modules/versions, tag collisions or rewriting old tags, reconcile remote tag object and peeled commit. |
| REL-AC-13 | Fresh external consumer for each published adapter independently obtains actual remote version/root graph and checksums, exercises representative adapter API/behavior with owned controlled fixtures, normal/race/vet/mod/build as applicable; no local candidate wiring or root replacement. |
| REL-AC-14 | Module-level publication matrix lists every intended adapter, canonical path/version/tag object/peeled commit/tree, h1/go.mod checksums, root dependency, graph/consumer status and release evidence; config example not falsely labeled published module. No mandatory adapter silently skipped. |

### G3 — Combined consumers, compatibility and integrity (4 AC)

| ID | Acceptance criterion |
| --- | --- |
| REL-AC-15 | Fresh combined external consumer installs exact published root and supported adapters together, GOWORK=off/no replace/fresh cache; actual Go MVS selected versions and import graph match approved combination; no hidden upgraded root/SDK/change of dependency boundary. |
| REL-AC-16 | Combined native smoke and normal/race/vet/mod verify/build as applicable, demonstrates standalone and host-owned adapter cooperation, explicit lifecycle/telemetry/resource guards/key configuration as applicable with synthetic data; no required production service, no unsupported qualification claim. |
| REL-AC-17 | Exact released source/graph corresponds to QA003 native amd64/arm64 runtime and CGO-free cross evidence and QA004 reviewed support/security/license/SBOM matrix. If mechanical release pin changes alter relevant graph, run affected actual cross/native checks before claiming support; no prior native arm64 NOT_RUN substitution. |
| REL-AC-18 | Independently read actual remote tags/peeled commits and distribution checksums for all intended released modules; verify release documents/version matrix, license/notice/SBOM digest, absence of unapproved artifacts/tags and clean external-consumer reproducibility; no unverifiable artifact claimed published. |

### G4 — Release report and handoff (4 AC)

| ID | Acceptance criterion |
| --- | --- |
| REL-AC-19 | Reconcile all 22 REL AC and approved publication matrix, exact expected vs actual tags/commits/checksums/consumer results, root-first ordering, any retries/failures and partial publication disposition; report PASS only if all required modules and checks succeeded. |
| REL-AC-20 | Document precise installation/import/access instructions, release and compatibility/version matrix, known support limitations and operator guidance without secrets; update changelog/current README/roadmap/TZ/developer guide as appropriate, no unsupported production-ready claim. |
| REL-AC-21 | Publish separate release report with owner approval reference, exact QA/reviewed candidate, actual root/adapter release commits/tag objects/peeled targets and checksums, cold-consumer evidence, all 5 checkpoints/22 AC and Git provenance; commit/push main and byte readback; clean worktree or disclose unrelated preserved edits. |
| REL-AC-22 | Verify no tag changed since first confirmed readback; report explicit technical PASS/PARTIAL/FAIL/BLOCKED and Owner Acceptance PENDING, actual published vs not published artifacts; if incomplete STOP dependent work and require separate recovery decision, no automatic new release or P1 launch. |

## Execution and report

Report: `docs/reports/EDB-REL-001.md`. This step has 5 checkpoints / 22 AC. Execute only after approved separate release gate; capture actual authorization reference and exact release plan before publication. At each checkpoint use targeted validation, scoped atomic commit/push/readback for changed documents/approved pin changes, never force ref or claim a tag from local output. Use bounded synthetic fixtures and authorized ordinary module access; no root or privileged host changes, no actual product deployment. Maintain history of failed attempts, no secret logs, no source changes after review except precisely approved mechanical transition. No duplicate independent review or correction loop; reconcile approved plan and actual remote facts for S-G1. Publication PASS is not owner closure. If publishing succeeded but later verification fails, preserve immutable tags and disclose partial state; no rollback by tag mutation.
