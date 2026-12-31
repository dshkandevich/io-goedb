# EDB-CORE-003 — implementation evidence

Date2026-12-31. Technical IN PROGRESS; Owner Acceptance PENDING AT SPRINT LEVEL.
Predecessor CORE-002 PASS published/readback `ed3a6bcfef6846aa2833cdaccf5d64edea21e7fb`,
starting step HEAD. Same root/pins/architecture; no reviewer or full regression.

## G0 — validated budgets / accounting

Explicit Balanced/Edge/Server/Custom engineering profiles, no measured SLA/RSS.
Per-role cache/busy/timeout/native auto-checkpoint verified on fresh/reused managed
connections. Core temp_store FILE; pinned VFS Linux temporary-file implementation
uses owned unnamed/temp files (os_linux.go); no global TMPDIR/umask changes. Existing
FDN tests retain original configuration helper. Shared bounded pending admission,
per-DB independent state; suggested cache/workspace estimate excludes RSS/runtime/OS.
Record/batch/result limits configurable only within established bounded maxima.

`GOTOOLCHAIN=go1.27.5 GOWORK=off CGO_ENABLED=0 go test . ./internal/sqlite -run 'TestResourceOptions|TestPublicLifecycle|TestCreateOpenLifecycle|TestTransactions|TestBulk' -count=1 -timeout 60s`: exit0 PASS root0.021s/engine0.008s.
Additional `go test . -run TestResource -count=1 -timeout 60s`: PASS; effective
WAL/FULL/FK/cache/temp/auto-checkpoint after intentional perturbation/reuse; invalid
profiles/limits reject, configured result/batch limits and admission capacity actual.
C003-AC-01–04 supporting PASS. G1 maintenance/checkpoint/stats next.

## G1 — coordinated native checkpoint / bounded stats

G0 publication SHA recorded from Git below. Explicit typed PASSIVE/FULL/RESTART/
TRUNCATE uses same managed writer admission outside SQL Tx, no separate connection
or competing scheduler. Native auto-checkpoint remains enabled. Busy/partial progress
is Deferred, not corruption. Stats reads page/free/main/WAL/SHM metadata and cached
checkpoint frames/At/duration, writer wait/reader occupancy age; never checkpoints.
Physical WAL size differs from logical cached frames/backlog; no hard WAL cap.
`GOTOOLCHAIN=go1.27.5 GOWORK=off CGO_ENABLED=0 go test . -run TestCheckpointReader -count=1 -timeout 60s`: exit0 PASS0.005s.
Controlled read snapshot → writer commit → PASSIVE deferred/backlog → release reader
→ TRUNCATE progress, snapshot/data preserved; stats nonzero physical WAL/read age,
unsupported mode rejected. C003-AC-05–08 supporting PASS.

G0 published/readback `092e3200bea04974dbfe1bcb1cf7a5190a3938fb`.

## G2 — disk admission / native bounded StorageFull

G1 publication SHA appended below. Main max_page_count checked with returned native
value, lower-than-existing rejected. Disk free/reserve/WAL target and bounded growth
estimate checked within admitted mutation; critical new growth rejected, safe reads/
checkpoint/delete retained, no automatic live-data deletion or durability change.
Typed StorageFull retained in health, no replay; explicit RecheckStorage validates
safe metrics before clearing fault. These are admission targets, not whole-disk quota.
`GOTOOLCHAIN=go1.27.5 GOWORK=off CGO_ENABLED=0 go test . -run 'TestBoundedNativePageLimit|TestCriticalPressure' -count=1 -timeout 60s`: exit0 PASS0.015s.
Actual disposable database limited64 native pages, bounded≤16 inserts of60KiB until
SQLITE_FULL; acknowledged rows and absent failed ID checked, health critical and
native reopen preserved data. No host disk fill, ENOSPC/hardware/power injection.
Controlled synthetic pressure threshold denies growth, reads/checkpoint remain,
restored options + explicit recheck permits progress. C003-AC-09–12 supporting PASS;
retained IO/corruption typed mapping and FDN crash tests final regression, no reset.

G1 published/readback `27041507827dd22b6f261e59c5f17bfc4da443b7`.

## G3 — explicit integrity / maintenance prerequisites

G2 published/readback SHA appended below. Verify Quick/Full one bounded read snapshot:
native quick_check/integrity_check, catalog/IDs/DDL/index descriptors, required runtime
contracts; Full actual envelope/canonical payload/codec/validator records with explicit
record budget. Per-check PASS/FAIL/NOT_CHECKED, no repair. TTL/protected checks not
falsely PASS while deferred. Full budget exhaustion not PASS. Optimize is explicit
bounded PRAGMA analysis_limit/optimize in same writer coordinator outside active Tx;
Vacuum/IncrementalVacuum/Rebuild reject absent backup/configuration/migration lifecycle.
`GOTOOLCHAIN=go1.27.5 GOWORK=off CGO_ENABLED=0 go test . -run TestVerifyActualRecords -count=1 -timeout 60s`: exit0 PASS0.006s.
Actual good records/native/catalog check, invalid logical payload fixture Full FAIL,
main bytes unchanged by verification; unsupported maintenance fails, no silent repair.
C003-AC-13–16 supporting PASS. Native interruption now preserves context cause at
managed read/write seam instead of generic driver interrupt code; focused checks G4.

G2 published/readback `f94e786e4db4f42d57e75a02ae493bf414f60354`.
