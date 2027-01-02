# EDB-CORE-006 — Native Backup, Restore, Logical Transfer & Recovery

2027-01-02. **IN PROGRESS — G0 native capture/publication**.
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
| C006-AC-05 | PARTIAL | cancellation/existing/unknown rename boundary tested; public exact reconciliation G1 |
| C006-AC-06 | NOT_RUN | G1 pending |
| C006-AC-07 | NOT_RUN | G1 pending |
| C006-AC-08 | NOT_RUN | G1 pending |
| C006-AC-09 | NOT_RUN | G1 pending |
| C006-AC-10 | NOT_RUN | G1 pending |
| C006-AC-11 | NOT_RUN | G2 pending |
| C006-AC-12 | NOT_RUN | G2 pending |
| C006-AC-13 | NOT_RUN | G2 pending |
| C006-AC-14 | NOT_RUN | G2 pending |
| C006-AC-15 | NOT_RUN | G2 pending |
| C006-AC-16 | NOT_RUN | G3 pending |
| C006-AC-17 | NOT_RUN | G3 pending |
| C006-AC-18 | NOT_RUN | G3 pending |
| C006-AC-19 | NOT_RUN | G3 pending |
| C006-AC-20 | NOT_RUN | G3 pending |
| C006-AC-21 | NOT_RUN | G4 pending |
| C006-AC-22 | NOT_RUN | G4 pending |
| C006-AC-23 | NOT_RUN | G4 pending |
| C006-AC-24 | NOT_RUN | G4 pending |
| C006-AC-25 | NOT_RUN | G4 pending |
| C006-AC-26 | NOT_RUN | G5 pending |
| C006-AC-27 | NOT_RUN | G5 pending |
| C006-AC-28 | NOT_RUN | G5 pending |
| C006-AC-29 | NOT_RUN | G5 pending |
