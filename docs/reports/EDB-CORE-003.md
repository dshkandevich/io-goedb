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
