# EDB-CORE-006 — Native Backup, Restore, Logical Transfer & Recovery (Sprint 02 / step 02.2)

Date: 2026-12-31. Status: **TECHNICAL PASS / G0–G5 /29 AC; OWNER ACCEPTANCE PENDING AT SPRINT LEVEL**. Parent batch: [EDB-SPRINT-002](EDB-SPRINT-002.md). This is an execution specification; accepted ADR remain authoritative. Exact API signatures may be selected within their contracts; document design choices and avoid public stability or production readiness claims.

## Goal and prerequisite
Prerequisite CORE-005 technical PASS with report. Implement complete native root local backup/recovery APIs independent of scheduler or external storage: consistent capture, immutable publication, trust/verification, isolated restore, controlled offline replacement, logical portable export/import and identified recovery.

## Normative references
[Foundation §28](../architecture/EDB-FOUNDATION-DESIGN.md), ADR-110–119, 108, 142–150, 152, 198, 209–212, 216; [Backup discussion](../architecture/BACKUP-API-DISCUSSION.md).

## Implementation boundary
Reuse FDN native snapshot and common maintenance/guard/verification, no raw-copy live SQLite file. Exact artifact formats and cutover mechanism selected/documented inside ADR. Root local synchronous/controlled API only, no automatic restore/overwrite, scheduling/retention/BackupManager, remote store, incremental/PITR, arbitrary merge, plaintext export of protected fields, salvage, P1 or CLI. Threat: hashes alone not authentication. Recovery preserves stable identity only explicitly with original writer fenced, fresh generation, caller reconciliation; independent clone via staged logical identity mapping and authorized reseal. No live cutover or lock replacement.

## Checkpoints and acceptance criteria

### G0 — Native capture and artifact contract

| ID | Required acceptance evidence |
| --- | --- |
| C006-AC-01 | Typed explicit Backup/Verify/Restore/Export/Import/Recovery APIs distinct, scope/budgets/time/cancellation/ownership and result states incl unknown publication; no dependency on optional runtime/artifact library. |
| C006-AC-02 | SQLite Online Backup with one bounded consistent read snapshot while normal writer operates; quiesced option shares managed admission, exact captured source identity/generation/catalog and rows; no raw live copy. |
| C006-AC-03 | Versioned immutable manifest with UUIDv7 BackupID, source format/schema/catalog/index/codec/key references, consistency/completeness/method/time, sizes and digest, optional bounded Description (not structural); no raw key/payload in metadata. |
| C006-AC-04 | Private same-FS staging, bounded paths/size/ownership/no symlink/hardlink traversal, close/checksum/readback/sync files+dirs then atomic no-replace complete publication and parent sync; incomplete never listed complete or overwritten. |
| C006-AC-05 | Cancellation/verification failure before publication, existing target, ambiguous rename/parent-sync failure: distinct typed status and reconcile by exact BackupID; cleanup only owned incomplete staging, preserve evidence. |

### G1 — Verification and trust

| ID | Required acceptance evidence |
| --- | --- |
| C006-AC-06 | Explicit trust policy requires trusted expected digest/authenticated manifest when source untrusted; self-contained hash proves accidental integrity only; caller policy for ordinary sensitive data/wrapping fail closed, no false authenticity or encryption claim. |
| C006-AC-07 | Verify manifest kind/version/identity/completeness, file size/hash, path bounds, SQLite read-only integrity and applicable FK, exact catalog/codec/index/schema/record/TTL/native constraints plus protected authentication incl retained expired ciphertext. |
| C006-AC-08 | Distinguish Captured/Verified/RestoreTested/failure/publication unknown with per-check statuses and safe reports; structural-only or missing key never full verified/recovery-ready. |
| C006-AC-09 | Isolated restore rehearsal checks genuinely copied artifact rows, actual expected external manifest/contract and matching key policy; source/backup unchanged; migration-ready exact verified source contract available to 007. |
| C006-AC-10 | Actual corruption/digest/manifest/path/version/required key mismatch fixture fails closed, no published ready destination and no plaintext leak. |

### G2 — Restore to new path and identity fencing

| ID | Required acceptance evidence |
| --- | --- |
| C006-AC-11 | RestoreToNewPath explicit staging/verification, refuses existing/alias destination, preflight space/ownership/capabilities and matching external app contract; no ordinary writable open of immutable backup bundle. |
| C006-AC-12 | Same-identity recovery preserves Database/Namespace/Collection/Record/Field IDs and CreatedAt/ExpiresAt/logical UpdatedAt; new UUIDv7 StorageGenerationID persisted before writable Ready, no CAS/handle/cursor reuse after restore. |
| C006-AC-13 | Original owner fencing and explicit application recovery reconciliation/acknowledgement required before active Ready; no two simultaneously active writable recovery copies; strict TTL current trusted time, no renewal/resurrection/revocation claim. |
| C006-AC-14 | Key-use accounting/reservation remains external, fresh qualified writer policy before writable activation; old ciphertext authenticates bound context; protected restore fails without historical key, never converts value to plaintext. |
| C006-AC-15 | Actual new-path restore/reopen with recovered rows, absolute expired visibility, stale CAS/cursor/handles denied including unchanged record; source and artifact byte/hash preserved. |

### G3 — Controlled offline replacement and recovery

| ID | Required acceptance evidence |
| --- | --- |
| C006-AC-16 | Explicit destructive plan bound to exact target ID/generation/last-known state and snapshot, acknowledge post-snapshot loss; stop/drain original, prove exclusive stable owner.lock, retain prior healthy verified state or intact corrupt evidence. |
| C006-AC-17 | Same-FS staging and durable phase/identity markers, documented deterministic recovery state machine and sync/order; old main/WAL/SHM never mixed with new generation; keep lock path/inode outside replaceable data; refuse unsafe ownership/space/trust. |
| C006-AC-18 | Atomic or journaled qualified offline cutover with verified staging and fresh generation; activation after caller reconciliation only, previous evidence retained, no automatic fallback to older snapshot. |
| C006-AC-19 | Controlled checkpoint fault tests around cutover phases (actual file state and reopening/reconciliation), restart detects incomplete/ambiguous state, rejects guessing/auto-repair; full child process matrix QA-002. |
| C006-AC-20 | Normal SQLite WAL recovery unchanged; explicit recovery inspect/quarantine for missing/corrupt state, no reset/rebuild/adoption or silent delete; typed unavailable if no safe recovery path. |

### G4 — Logical export / import

| ID | Required acceptance evidence |
| --- | --- |
| C006-AC-21 | Versioned streaming portable manifest and records (bounded canonical form e.g. NDJSON), UUIDv7 ExportID, selection database/namespace/collection, completeness/omissions/expiry reference, descriptors/codec/key refs/metadata/count/digests; consistent snapshot and bounded space/time. |
| C006-AC-22 | Default export only live records at declared reference and explicit protected redaction/omission, no plaintext and not recovery complete; recovery export explicitly carries ciphertext/source identity/historical keys/absolute deadlines incl retained expired as declared. |
| C006-AC-23 | Stage import into new isolated owned DB, validate external trust/version/schema/codecs/sizes/duplicate IDs/missing/null/defaults/constraints; rebuild native indexes and use applicable mutation invariants, bounded private chunk Tx allowed, never partially visible Ready. |
| C006-AC-24 | Redacted import requires explicit mapping/default/reprovision validated against required schema; no synthetic secret or blind overwrite; no live merge. Same-identity recovery uses generation fencing, independent clone new DatabaseID/explicit ID mapping and authorized decrypt/reseal before SQLite write. |
| C006-AC-25 | Actual logical roundtrip exact ordinary values/metadata, recovery ciphertext valid, clone authenticates new AAD and source unchanged; invalid/duplicate/tampered/unsupported/unauthorized input fails without target activation. |

### G5 — End-to-end integration and step exit

| ID | Required acceptance evidence |
| --- | --- |
| C006-AC-26 | Focused concurrent capture, verify, restore, logical import/export, key/TTL/CAS/ownership regression including inaccessible/unsupported path; root standalone programmatic API, no scheduler. |
| C006-AC-27 | Document artifact layout, state/trust/identity, explicit recovery approval, local durability assumptions, cutover markers, limits/space/cancellation and reconciliation; no remote/retention/RPO/RTO/physical power promise. |
| C006-AC-28 | Verified exact-source backup and isolated rehearsal evidence usable by CORE-007; no migration apply here. |
| C006-AC-29 | Publish all AC/checkpoints report, build/dependency proof and limitations; no P1, CLI, automatic recovery or separate full suite. |

**Total: 6 checkpoints, 29 AC.**

## Execution and evidence
- Execute only after explicit launch of [EDB-SPRINT-002](EDB-SPRINT-002.md) and accepted Sprint 01. The launch covers six ordered steps, not Sprint 03. Read synchronized AGENTS.md, applicable ADR, current Sprint 01 acceptance and previous step report/actual source. Retain accepted root module, pins and engine; changes require owner decision. No production service/data, VM provisioning, privilege or unapproved network/host changes. Qualified existing published IOFabric packages may be resolved through normal authorized module access for CORE-008 only; no upstream edits.
- At each checkpoint: focused deterministic positive/negative checks, changed-scope compile/format/diff, relevant AC evidence, atomic commit/push/readback for logical changes. No repeated broad regression or reviewer per step; QA-001/002 perform distinct required final sprint verification; targeted race where changed concurrency warrants. Use retained tests/synthetic owned temp dirs, safe bounded fault seams and explicit timeouts; no fake PASS, no destructive tests on shared/retained storage. Record actual commands/exit, test identifiers, observed vs expected, limitations and SHA; never secrets or large artifacts in Git.
- At step exit: publish separate report with EVERY assigned AC, checkpoints, technical status, prerequisite/prior commit, exact candidate/pins, changed paths, ADR coverage, tests and deferred boundaries; update roadmap/TZ/docs, commit/push/readback. Owner Acceptance PENDING AT SPRINT LEVEL; published technical PASS authorizes next step under batch launch. Mandatory failure after focused correction stops dependent work; publish honest findings; no skipped mandatory AC counted as PASS. No separate independent review or repeated full suite; no next sprint, tag or release.

## Deliverables and step exit
Native root Backup/Verify/Restore/Export/Import/Recovery, immutable local artifact format, verified restore plan/cutover/reconciliation, portable streaming transfer, persistent fault/negative tests and docs.

Report: `docs/reports/EDB-CORE-006.md` (created by executor, not a pre-existing report). Step technical PASS requires applicable mandatory AC and confirmed publication; not release or independent Owner Acceptance. Preserve historical reports; later regressions recorded in QA/sprint report.

2027-01-02 execution: [complete report](../reports/EDB-CORE-006.md), exact validated source `3a7802628b54ec79a5114d68b3659c46db328775`, published/readback. Next CORE007 under Sprint02; no intermediate owner gate.
