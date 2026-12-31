# go-ioedb — Native Backup API / Embedded Backup Policy discussion

Date 2026-12-31. Status: **HISTORICAL DISCUSSION / ARCHITECTURAL BOUNDARY ACCEPTED by ADR-209–211**. User explicitly requested future design discussion for built-in backup capability at library level. ADR-110–119 are already ACCEPTED, and native P0 Backup/Restore/Export/Recovery is in EDB-CORE-006. The original discussion below is retained for feature TZ inputs; [ADR-209–211](ADR-209-215.md) supersede its pending architecture status, authorize no coding, PoC, schedules or restore. See [Foundation §28](EDB-FOUNDATION-DESIGN.md#28-backup--restore--logical-export--recovery--архитектурное-решение) and [Roadmap](../ROADMAP.md).

## What is already mandatory in the library itself (P0)

Root go-ioedb provides programmatic, context-aware operations available even for a standalone CLI with no iohealth/runtime/telemetry/config/secret-resolver/artifact SDK:
- Backup consistent entire persistent Database via qualified native online API or quiesced exact snapshot. No live copy of .db only. Local immutable artifact with ID, manifest, scope, hashes, version/fingerprints, key refs, secure staging/publish and explicit trust/confidentiality.
- Verify artifact, physical integrity, logical/schema and key availability and restore-test evidence; don't mark mere hash as restorable.
- Plan/Inspect and RestoreToNewPath; explicit authorized offline replacement with fenced ownership, crash-safe generation cutover, retained previous evidence, fresh StorageGeneration, preserved TTL and app security reconciliation. No auto-restore/reset.
- Logical Export/Import separately with redacted portable vs authorized ciphertext recovery, staged validation, AAD/new identity rules.
- Readiness, progress, typed operation result and errors, unknown outcome reconciliation by operation/BackupID, maintenance admission/concurrency/cancellation, quota and space preflight. Backup supports migration preflight and rehearsal.
- Verify backup and restore on native amd64/arm64 plus crash/fault/key/TTL/CAS cases; no false PASS. EDB-FDN-001 includes focused ncruces native backup/restore smoke; CORE-006 delivers root public capability, QA verifies actual implementation per ADR-140. No separate PoC.

Illustrative shape only (not frozen signatures):
```go
db.Backup(ctx, options)           // local destination; online / quiesced
db.VerifyBackup(ctx, artifact)
ioedb.PlanRestore(ctx, artifact, target)
ioedb.Restore(ctx, approvedPlan)
db.Export(ctx, options)
ioedb.Import(ctx, artifact, target)
```
No mandatory external orchestrator. Any app can invoke the same operations on-demand or with its own scheduler. Keys are not included. The database-level scope is intentional; cross-Database consistent group requires application coordination.

## Original discussion: optional embedded Backup Manager (boundary now accepted; detailed TZ pending)

Question: should root provide reusable local policy convenience, so a service can add backups by configuring policy rather than writing scheduling code, while preserving core operation authority and keeping current ADR-110 application-owned policy? Consider separately packaged or optional managed subsystem on top of existing native API, without mandatory runtime, workflow or cloud infrastructure.

Candidate concepts to discuss (no defaults approved):
- `BackupPolicy`: explicit Enable, interval or calendar schedule/time source, bounded local destination, retention definition, minimum verified recoverable copies, workspace quota/reserve, verification level and optional periodic restore drill, scheduling jitter, timeout/retry and missed-run behavior.
- `BackupManager`: explicit Start/Stop, RunNow/Plan/List/Status/Verify, one owner per DB, no duplicate scheduling from ioruntime or Centrix, no implicit network, context cancel/drain, maintenance lock/shared admission and no overlapping jobs. Reconciliation of ambiguous publication via IDs; no duplicate overwrite, no new schedule from an untrusted manifest.
- Policy metadata, restart and clock behavior: decide where metadata lives so restoring a Database does not roll back external backup schedule/retention history; no default queue/worker in root. Distinguish process-lifetime local scheduling vs durable external scheduling; do not claim guarantees when process is down.
- Retention: explicit operator opt-in, consider verified copies/recovery dependencies and holds, safe enumeration of owned artifacts only, no deletion of last verified backup/current staging/active restore source, no symlink/path escape, never auto-delete to make disk space without policy. Separate policy plan/apply and auditable safe results, no external bucket deletion in library.
- Encryption of whole artifact and independent key policy, not conflated with field encryption; remote storage/credentials, upload/replica/ransomware-resistant external copies and rotation remain application/integration decisions. Local backup is not off-host disaster recovery.
- Evaluate if optional library package vs separate nested module or app orchestration best preserves ADR-120 root graph. Explicit changes to ADR-110 scheduling/retention boundary only after discussion/owner approval. No actual code, additional mandatory P0 features or priority change by this note.

Implementation details to resolve in feature TZ, not blocking FDN: interval vs calendar, manual-only default, local policy state placement, owner and concurrency, whether retention is API only or automatic, storage target/verification, RPO/RTO and restore approval, how application lifecycle signals missed runs/backup freshness. Optional post-P0 tooling/backlog; separate implementation authorization, no block on P0 native operations. Incremental/PITR remain research.
