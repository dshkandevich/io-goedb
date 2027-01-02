# EDB-CORE-006 — Native Backup, Restore, Logical Transfer & Recovery

2027-01-02. **IN PROGRESS — G0–G4 native recovery and portable logical transfer**.
Owner Acceptance PENDING AT SPRINT LEVEL. No full recovery/P0/release claim.
Prerequisite CORE005 TECHNICAL PASS,24 AC, published/readback
`87a9cb725392809c3ba551405b6cc2d066f1cd30` (step starting SHA).
Root/pins unchanged, accepted Sprint01/R1/FDN reports preserved. Read CORE006 TZ,
Foundation §28/ADR110–119, existing native Snapshot/ownership/Verify/key policy.

## G0 — native capture, private artifact and publication

Actual public Backup API with typed states/UUIDv7 BackupID, online and quiesced.
Per-DB exclusive maintenance withdraws new normal admission, drains acquired/queued
ops, retains own active lease so concurrent Close cannot free ownership. Internal
maintenance context is sealed by package scope; no public raw SQL/callback interface.
Online native SQLite Snapshot fixes one committed read image, root full read-only
verification/authentication before publication; root artifact can never admit writes,
ordinary Open rejects explicit artifact marker. Not a raw main-file copy.

Version1 immutable manifest: BackupID, physical kind/completeness/method/time window,
source identities/generation/format, explicit contract IDs/schema fingerprints/index/
codec/protection refs, required actual ciphertext keys, sizes/SHA256, description and
explicit private-local-cleartext ordinary-data policy. Hash is accidental integrity,
not authentication; external trust verification is G1. Protected fields remain opaque.

Reuse hardened openat/O_NOFOLLOW/regular0600/nlink1/UID checks; fresh private0700
same-parent incomplete directory, native bounded snapshot. Source pinned page_count/
page_size checks maxBytes before copy; destination free/reserve preflight. Manifest
close+sync/readback digest, directory sync, Linux no-replace rename and parent sync.
Complete target never replaced. Default budget1GiB/100000 records/10s, maxima1TiB/
100000/60s engineering limits. Failed incomplete stage retained by exact BackupID;
not listed as a complete artifact, no destructive blanket cleanup. Publication fault
between rename/parent-sync reports PublicationUnknown, never blind replay/overwrite.

Pinned GOTOOLCHAIN=go1.27.5 GOWORK=off CGO_ENABLED=0:
- `go test . ./internal/sqlite -run 'TestBackup|TestSnapshot|TestCloseDrain' -count=1 -timeout 30s`: exit0 PASS root0.028s/engine0.017s.
- CGO1 focused `go test -race . -run 'TestBackupConcurrent' -count=1 -timeout 60s`: PASS1.104s.
- After explicit contract refs: `go test . -run TestBackup -count=1 -timeout 30s`: PASS0.026s.
- gofmt/diff PASS, no full suite/reviewer. First compile used an unavailable internal
normalizeOptions helper; replaced by actual resource validator before behavioural runs.

TestBackupNativeArtifactAndNoReplace: real captured rows/read-only handle, immutable
manifest SHA/source identity, existing target and missing confidentiality ack reject.
TestBackupQuiescedLimitsAndCancellation: real quiesce/normal-admission refusal/internal
snapshot lease, bounded native byte cap and cancellation, no failed target publication.
TestBackupConcurrentAtomicImageAndUnknownPublication: active managed multi-collection
writer, captured image agrees across both records and acknowledged prefix; simulated
post-rename/pre-parent-sync fault preserves exact BackupID manifest and denies replay.
This is injected boundary evidence, not actual power/fsync failure/process crash.
Complete restore/logical/recovery APIs belong subsequent G1–G5, not fake implemented
stubs. G0 captures safe coherent slice; AC01/05 final reconciliation follow G1+.

## Complete step matrix — 29 AC

| ID | Status | Evidence |
| --- | --- | --- |
| C006-AC-01 | PARTIAL | distinct Backup API/state/admission; remaining restore/logical/recovery APIs G1–G5 |
| C006-AC-02 | PASS | native pinned capture + active multi-collection writer + quiesced mode |
| C006-AC-03 | PASS | immutable typed manifest/UUIDv7/actual contract and key refs/hash |
| C006-AC-04 | PASS | owned private staging/sync/no-replace publication; target/artifact safeguards |
| C006-AC-05 | PASS | G0 fault boundary + G1 VerifyBackup trusted exact ID/digest reconciliation, no overwrite |
| C006-AC-06 | PASS | G1 trusted digest/identity, actual full records/keys and copied read-only rehearsal negative tests |
| C006-AC-07 | PASS | G1 trusted digest/identity, actual full records/keys and copied read-only rehearsal negative tests |
| C006-AC-08 | PASS | G1 trusted digest/identity, actual full records/keys and copied read-only rehearsal negative tests |
| C006-AC-09 | PASS | G1 trusted digest/identity, actual full records/keys and copied read-only rehearsal negative tests |
| C006-AC-10 | PASS | G1 trusted digest/identity, actual full records/keys and copied read-only rehearsal negative tests |
| C006-AC-11 | PASS | G2 actual restore/reopen, stable source lock, generation/TTL/external budget negatives |
| C006-AC-12 | PASS | G2 actual restore/reopen, stable source lock, generation/TTL/external budget negatives |
| C006-AC-13 | PASS | G2 actual restore/reopen, stable source lock, generation/TTL/external budget negatives |
| C006-AC-14 | PASS | G2 actual restore/reopen, stable source lock, generation/TTL/external budget negatives |
| C006-AC-15 | PASS | G2 actual restore/reopen, stable source lock, generation/TTL/external budget negatives |
| C006-AC-16 | PASS | G3 journal boundaries/reload/reconcile, intact retained evidence and stable lock |
| C006-AC-17 | PASS | G3 journal boundaries/reload/reconcile, intact retained evidence and stable lock |
| C006-AC-18 | PASS | G3 journal boundaries/reload/reconcile, intact retained evidence and stable lock |
| C006-AC-19 | PASS | G3 journal boundaries/reload/reconcile, intact retained evidence and stable lock |
| C006-AC-20 | PASS | G3 journal boundaries/reload/reconcile, intact retained evidence and stable lock |
| C006-AC-21 | PASS | G4 streaming export, actual ordinary/protected clone/recovery, malformed/constraint/pending negatives |
| C006-AC-22 | PASS | G4 streaming export, actual ordinary/protected clone/recovery, malformed/constraint/pending negatives |
| C006-AC-23 | PASS | G4 streaming export, actual ordinary/protected clone/recovery, malformed/constraint/pending negatives |
| C006-AC-24 | PASS | G4 streaming export, actual ordinary/protected clone/recovery, malformed/constraint/pending negatives |
| C006-AC-25 | PASS | G4 streaming export, actual ordinary/protected clone/recovery, malformed/constraint/pending negatives |
| C006-AC-26 | NOT_RUN | G5 pending |
| C006-AC-27 | NOT_RUN | G5 pending |
| C006-AC-28 | NOT_RUN | G5 pending |
| C006-AC-29 | NOT_RUN | G5 pending |

## G1 — artifact trust/full verification/isolated rehearsal

G0 published/readback `d5d848b2d8fe457dabe6a5434b0d595a0167660a`.
VerifyBackup requires caller-trusted BackupID and expected manifest SHA256 + explicit
ordinary-data policy and actual external Options/manifest/registry/key policy. No
self-contained hash authenticity claim. Bounded≤1MiB canonical-shape parser rejects
duplicate/unknown fields, unsupported kind/version/incomplete/identity/time/size;
≤1024 contract refs, fixed paths only. Actual data hash/size before native open,
read-only full metadata/catalog/FK/index/codec/envelope/payload/TTL/key authentication,
including expired ciphertext; external app contract match. Captured != Verified !=
RestoreTested; unavailable key/partial check never full verified. Proof opaque and
later use must revalidate current bytes/trust, not a stale path or boolean.

RehearseBackup copies genuinely immutable data into a fresh private workspace, copies
manifest exactly, syncs and full-verifies its actual rows. Remains artifact-marked
read-only, not writable recovery activation; returned proof is restore-tested only
after success and carries operation identity. Workspace retained as owned evidence,
no arbitrary cleanup. Source artifact data bytes/hash unchanged; no live main copy.
Read/digest/copy loops honor context, operation bound10s; FS sync isn't physical SLA.
Public VerifyBackup with expected ID/digest reconciles injected published-unknown.
Manifest bytes now explicitly read back before publication, not just hashed in memory.

Permanent TestVerifyBackupTrustAndCopiedRehearsal: real copied rows, original bytes
unchanged, no writable activation, absent/wrong trust/ID/confidentiality/contract fail.
TestVerifyBackupCorruptionAndManifestBounds: data digest, version, incomplete, unknown/
duplicate metadata, mismatched source metadata, missing file and symlink fail closed.
TestVerifyProtectedBackupRequiresHistoricalKey: real protected backup verifies only
with matching authorized history, wrong provider not full PASS. No plaintext/key output.

Pinned CGO0 `go test . -run 'TestBackup|TestVerifyBackup|TestVerifyProtectedBackup' -count=1 -timeout 30s`: exit0 PASS0.097s.
gofmt/diff PASS; no full suite/reviewer. No actual FS/power failure claim; injected
publication acknowledgement seam and private filesystem state explicitly distinguished.
Restore activation/replacement/logical APIs remain G2–G5, step not yet PASS.

## G2 — isolated restore, explicit approval and source fencing

G1 published/readback `1cf18fb5604095cdc750eb10db178d399662fae1`.
PlanRestore binds exact stopped source metadata/main+WAL digest, trusted rehearsed
BackupID/manifest, external manifest, destination, unique plan and fresh generation.
ApproveRestore requires application reconciliation ID, acknowledgement of snapshot
loss and exclusion of other/legacy/remote writers. This is explicit application
responsibility, not distributed fencing or IAM. Locally cooperating current clients
use stable original owner.lock (never replaced/unlinked), durable source.fenced and
retained kernel ownership across target activation/Close. Target normal reopen must
reacquire original fence and validate matching durable identities/generation. Original
normal Open remains denied even after target Close; no simultaneous local writers.

Fresh private same-parent stage: restore.pending, immutable copied main, SQLite
transaction to persist fresh generation, checkpoint/sync, actual full read-only
contract/records/keys verification; durable recovery.ready and original fence before
pending removal, no-replace publication then managed writable Open. Failed stages
retained, never writable Ready; no automatic original revival or generation replay.
Ready generation checked read-only before writable connection. Owner transfer explicit:
failed startup with uncertain native cleanup keeps both ownership roots retained.
Original/backup data bytes unchanged, source marker changes are fencing metadata.
Source unavailable/corrupt or existing/alias destination fails closed (G3 adds explicit
inspection/replacement). Identity/timestamps/absolute expiry preserved, stale CAS/cursor/
handle rejected even on unchanged record; no protected plaintext conversion or external
reservation reset. Historical expired ciphertext authenticated before activation.

First targeted run failed EDB_UNSAFE_PATH after staging verification: upstream read-only
open created WAL/SHM with process umask permissions. Tightened only owned runtime
sidecars at snapshot open/close, retaining existing strict path guard. Re-run PASS.
Marker parser rejects duplicate/unknown fields and invalid UUID/path/generation.

Persistent TestRestoreNewPathFencingGenerationAndReadback proves actual data, IDs,
timestamps, old CAS/cursor/handle denial, original refusal while active/after Close,
normal target reopen, byte-preserved source and same owner.lock inode.
TestRestorePlanStaleDataAndExpiredProtected proves absolute TTL invisibility and
external durable seal budget continuity across recovery; TestRestoreRejectsStalePlanBeforeStaging
rejects changed source before destination publication. No process/power crash claim.

Pinned CGO0 `go test . ./internal/sqlite -run 'TestRestore|TestBackup|TestVerifyBackup|TestVerifyProtectedBackup|TestSnapshot|TestCloseDrain' -count=1 -timeout 45s`: exit0 PASS root0.178s/engine0.018s.
CGO1 `go test -race . ./internal/sqlite -run 'TestRestore|TestBackupConcurrent|TestCloseDrain' -count=1 -timeout 60s`: exit0 PASS root1.726s/engine1.023s. No full suite/reviewer.

## G3 — journaled offline replacement and explicit recovery inspection

G2 published/readback `8488e8d4482e07d47d51e7a6acefa1913bf585ce`.
PlanReplacement/ApproveReplacement bind exact stopped original byte state, trusted
rehearsed BackupID/digest, current or explicitly caller-trusted last-known identity,
fresh generation and application loss/reconciliation acknowledgement. Healthy source
full-verified under borrowed read-only lifecycle; unverified/corrupt source requires
explicit RetainUnverifiedEvidence/LastKnown and every original data byte retained.
No inferred identity from corruption. Missing state is InspectRecovery MissingUnavailable,
not recreated/adopted; unsupported source/recovery chain fails typed unavailable.

Private same-FS staging is fully verified with fresh generation before destructive
movement. Retained archive is artifact-marked, never normal writable Open. Stable
original root and owner.lock inode survive. Durable bounded replace-UUID.json and
replace.pending written/synced before any old WAL/SHM/main move. Each no-replace move
syncs both directories. Old data files move to intact retained archive before new
main is installed. No old sidecar/new generation mixing; original pending denies
normal Open throughout cutover. Full candidate verification borrows original held
ownership; it drains native resources without releasing kernel lock. Native cleanup
uncertainty retains original fence. Then durable recovery.ready, pending removal,
sync, and ordinary managed activation; no auto fallback/rebuild/reset/salvage.

ReconcileReplacement resumes only identical plan/artifact/approval/generation; no
second generation mutation or arbitrary snapshot selection. LoadReplacementPlan
reconstructs exact bounded durable plan after discarding all in-memory plan state,
requires newly supplied trusted/rehearsed artifact/external contract and explicit
approval matching persisted reconciliation ID. InspectRecovery distinguishes pending,
fenced, ready, missing and corrupt/unverifiable states, never repairs them. Ordinary
SQLite WAL recovery code remains unchanged. Prior recovery-chain replacement is
currently rejected explicitly; no distributed/legacy writer exclusion guarantee.

Permanent TestReplacementJournalBoundariesAndReconcile injects interruptions after
pending, each retained WAL/SHM/main phase, installation, verification-before-ready.
Actual files/reopen: normal Open denied pending, inspect reports exact marker,
in-memory plan discarded/reloaded, explicit reconcile returns expected snapshot,
retained original bytes exact, retained archive Open denied, normal target reopen
works with fresh generation, same original owner.lock inode. Active original and
unapproved replacement denied before mutation. TestReplacementCorruptRetentionAndMissingUnavailable
retains deliberately damaged main/WAL, refuses absent last-known approval and missing
state reset. Initial test fixture tried to change immutable Name and damaged main
while valid WAL still recovered effective state; corrected fixture changes mutable
Value and damages both owned synthetic main/WAL. No implementation guard relaxed.

Pinned CGO0 `go test . ./internal/sqlite -run 'TestReplacement|TestRestore|TestBackup|TestVerifyBackup|TestSnapshot|TestCloseDrain' -count=1 -timeout 45s`: exit0 PASS root0.370s/engine0.017s.
CGO1 `go test -race . ./internal/sqlite -run 'TestReplacement|TestRestore|TestCloseDrain' -count=1 -timeout 60s`: exit0 PASS root3.697s/engine1.020s.
No full suite/reviewer. These are injected boundary interruptions + real file/reopen
checks; child-process SIGKILL matrix belongs QA002, physical power not qualified.

## G4 — bounded streaming logical export and isolated import

G3 published/readback `b1cc7a3b00b0a33e8815f92b1f9bda183ff2a282`.
Version1 ioedb-logical bundle: manifest.json + bounded canonical records.ndjson,
UUIDv7 ExportID, exact source identities/catalog/descriptors/field/index/codec/key
references, selection namespace/collection, one trusted expiry reference, record/
expired omission/redaction counts, complete vs recovery-complete policy, digest/bytes.
Single managed read snapshot across selected collections; input/scan≤100000 records,
stream byte budget default1GiB, record≤64KiB, bounded line/metadata parsing; bounded
ID/mapping sets are O(record budget), payload stream not materialized. Same private
staging/sync/readback/no-replace publication; explicit ordinary-cleartext ack. No
plaintext protected export. Default live-only removes declared protected leaves,
lists each redaction and omitted expired count, never recovery-complete. Explicit
Recovery carries ciphertext incl retained expired and required historical key IDs.

VerifyExport requires trusted exact ID/digest, full external selected manifest/
registry, strict bounded duplicate/unknown/version/identity/descriptor/native-ID refs,
canonical records/envelope/TTL, counts/key refs and protected authentication under
qualified external policy. Ordinary redacted schema validation relaxes only explicitly
redacted protected required leaves/whole-record validator; it does not fabricate a
secret or claim recovery readiness. Cross-record uniqueness is enforced by actual
native rebuilt indexes during isolated import; VerifyExport alone is wire/schema/
authentication verification, not a fully staged database check.

ImportClone requires explicit Preserve/Generate record mapping and new generated
Database/Namespace/Collection/Schema/Field/Index identities. Protected recovery clone
requires explicit AllowProtectedReseal; authenticate historical ciphertext and reseal
new AAD before writer/SQLite bind, durable reservations remain external across failures.
Redacted import requires trusted typed Reprovision callback and full target validation;
scoped ImportPreparation/SealImport capability seals prospective target context only,
expires on return, exposes no partially ready DB or SQL. Callback executes outside
writer; caller-owned code must honor context, panic/error sanitization fail closed.
No automatic defaults for secrets. Native constrained insert reuses canonical schema/
validator, crypto, growth/space, envelope/TTL checks; preserved historical created/
updated/absolute-expiry bypass ordinary new-record timestamp/default-TTL semantics.
Private per-record transactions allowed for staging; import.pending blocks ordinary
Open until entire actual database FullVerify succeeds, then sync/no-replace publish.
Failure retains owned incomplete evidence and never partially visible target Ready.
Record mapping explicitly returned; no existing-path overwrite or live merge.

PrepareLogicalRecovery preserves source catalog IDs and ciphertext on isolated pending
native reconstruction with fresh generation, validates actual rows and produces a full
verified+copied-rehearsed immutable native artifact. It never activates same-identity
writable recovery; caller must use normal PlanRestore/ApproveRestore/RestoreToNewPath
fencing/reconciliation. No raw-copy live file. Root standard-library crypto helper
factored to accept explicit immutable source context for AAD verification; same wire/
algorithm/contracts and original Seal/Reveal remain unchanged.

Persistent TestLogicalOrdinaryCloneAndRecoveryRoundtrip: exact values/presence-null/
metadata, new clone identity+record map, logical->native->fenced recovery preserving IDs.
TestLogicalProtectedRedactionResealAndExpiry: live/redacted default counts, required
reprovision refusal/scoped typed seal and capability expiry, explicit clone reseal,
new AAD oracle/source-ciphertext refusal, expired invisibility, unchanged source;
actual protected logical recovery preserves original wire/authentication/expiry and
external counter, missing historical provider rejects verification.
TestLogicalRejectsMalformedAndUntrustedArtifacts: trust/tamper/version/duplicate/unknown/
schema/expiry/required/generation negatives, no target. TestLogicalImportUniqueConstraintAndPendingIsolation:
authenticated trusted wire fixture with cross-record unique conflict fails actual
native index; incomplete stage refuses ordinary Open. TestLogicalSelectionBoundsAndCancellation:
actual collection selection, record cap, cancelled export, failed target absent.

First compiles exposed missing local split helper and a test variable declaration;
corrected before behavioural evidence. Pinned CGO0 combined relevant scope:
`go test . ./internal/sqlite -run 'TestLogical|TestProtected|TestRestore|TestReplacement|TestBackup|TestVerifyBackup|TestSnapshot|TestCloseDrain' -count=1 -timeout 60s`: exit0 PASS root0.544s/engine0.017s.
CGO1 `go test -race . -run 'TestLogical|TestReplacementJournal|TestRestoreNewPath' -count=1 -timeout 60s`: PASS3.681s;
after adding protected logical recovery `go test -race . -run 'TestLogicalProtectedRedactionResealAndExpiry|TestLogicalImportUniqueConstraint' -count=1 -timeout 60s`: PASS1.369s.
No full suite/reviewer. Format remains experimental; no remote transport, retention,
scheduler, plaintext dump, arbitrary merge, revocation or physical power claim.
