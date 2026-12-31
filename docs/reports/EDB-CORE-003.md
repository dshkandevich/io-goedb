# EDB-CORE-003 — implementation evidence

Date2026-12-31. Technical PASS; Owner Acceptance PENDING AT SPRINT LEVEL.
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

## G4 — lifecycle / final 20 AC

G3 published/readback `22b1db2` (full SHA in Git). No new scheduler: native auto-checkpoint
executes within managed writer; explicit maintenance shares admission. Thus no detached
maintenance worker to leak; Close drains active work before native handles/owner lock.
TTL worker lifecycle added only004. ResourceEstimate separately reserves current
internal FDN backup one extra target connection/default2000KiB cache suggestion and
16×4096 page workspace estimate; no full public Backup workflow or RSS guarantee.

Scoped closure pinned CGO0:
`go test . ./internal/sqlite -run 'TestResource|TestCheckpoint|TestBoundedNativePageLimit|TestCriticalPressure|TestVerifyActualRecords|TestMaintenanceDrain|TestPublic|TestTransactions|TestBulk|TestWriterCancellationAndPanicRollback|TestCloseDrainTimeoutRetainsOwnership' -count=1 -timeout 60s`: exit0 PASS root0.072s/engine0.017s.
Targeted race `CGO_ENABLED=1 go test -race . -run 'TestResource|TestCheckpoint|TestMaintenanceDrain' -count=1 -timeout 90s`: PASS.
Native recursive SQL interrupt fixture (5ms bounded deadline) + reader/writer reuse:
`go test . -run TestNativeInterruptAndConnectionReuse -count=1 -timeout 30s`: PASS0.011s.
`go build .` PASS; gofmt/diff PASS, pins/graph unchanged. No full regression/reviewer.
All use GOTOOLCHAIN=go1.27.5 GOWORK=off; normal limits/private synthetic paths only.

| ID | Status | Evidence |
| --- | --- | --- |
| C003-AC-01 | PASS | ResourceOptionsAndLimits; validated profiles/budgets/defaults |
| C003-AC-02 | PASS | ResourceAdmissionAndConnectionReuse checks native fresh/reused FULL/FK/cache/temp/auto-checkpoint; no globals |
| C003-AC-03 | PASS | ResourceEstimate per-connection/cache/workspace/native backup estimates; no RSS/whole-copy claims |
| C003-AC-04 | PASS | invalid profile/options tests; actual admission capacity, writer wait/reader age Stats |
| C003-AC-05 | PASS | shared WithWriterConnection/admission + native auto-checkpoint stays enabled |
| C003-AC-06 | PASS | typed native modes/busy/deferred, no active Tx bypass; CheckpointReaderBacklogAndStats |
| C003-AC-07 | PASS | controlled long reader/writer checkpoint backlog and progress after release |
| C003-AC-08 | PASS | physical WAL bytes vs timestamped logical frames, no Stats checkpoint |
| C003-AC-09 | PASS | configureResources validates native max_page_count and existing pages; distinct free/reserve/WAL/temp targets |
| C003-AC-10 | PASS | CriticalPressurePreservesReadsAndMaintenance; explicit pressure/recheck, no auto deletion/downgrade |
| C003-AC-11 | PASS | BoundedNativePageLimitStorageFull actual SQLite FULL, acknowledged rows intact/failed ID absent |
| C003-AC-12 | PASS | native FULL/interrupt/reopen + typed engine IO/corruption/unknown mapping; local fixtures, hardware deferred |
| C003-AC-13 | PASS | Stats/Health/offline Inspect/Quick/Full bounded APIs and VerifyActualRecordsAndNoRepair |
| C003-AC-14 | PASS | native integrity/catalog/index/envelope/canonical payload/codec/validator checks, per-check results |
| C003-AC-15 | PASS | invalid logical fixture Full FAIL, main unchanged; protected/TTL deferred NOT_CHECKED |
| C003-AC-16 | PASS | explicit bounded Optimize; unsupported Vacuum/Incremental/Rebuild fail prerequisites; native freelist reuse |
| C003-AC-17 | PASS | MaintenanceDrainAndIndependentDatabases + retained drain/BUSY; no detached maintenance workers |
| C003-AC-18 | PASS | controlled snapshot/write/checkpoint, pressure resolution, independent DB/restart/interrupt/reuse |
| C003-AC-19 | PASS | developer options/stats/limits/maintenance/FS/QA limitations and GoDoc |
| C003-AC-20 | PASS | scoped tests/build/race; report all20 AC, atomic checkpoint publications |

Technical **PASS**, G0–G4/20 AC. Owner Acceptance **PENDING AT SPRINT LEVEL**.
Git start `ed3a6bcfef6846aa2833cdaccf5d64edea21e7fb`,
G0 `092e3200bea04974dbfe1bcb1cf7a5190a3938fb`,
G1 `27041507827dd22b6f261e59c5f17bfc4da443b7`,
G2 `f94e786e4db4f42d57e75a02ae493bf414f60354`, G3 full SHA appended below.
G4 containing SHA in next step report/handoff after push; all previous readbacks PASS.
ADR070–078/147–150/198/213 applied, accepted ADR unchanged. No measured memory/
throughput/SLA/production claim, native arm64 and real hardware faults deferred QA003.
Root pins unchanged, no independent reviewer/full regression before final sprint gate.
Next CORE-004 after confirmed publication; no Sprint02/Core005/adapters/P1 work.

G3 confirmed published/readback `22b1db2dc2faaf6a6f198eb2b634f2e9bc107cad`.
