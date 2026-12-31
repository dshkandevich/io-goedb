# EDB-CORE-001 — implementation evidence

Date: 2026-12-31. Technical result: **IN PROGRESS** (G0 PASS; G1–G4 pending).
Owner Acceptance: **PENDING AT SPRINT LEVEL**. Entire Sprint 01 explicitly launched
by Owner; no per-step acceptance gate. No release claim.

Starting main after clean fast-forward: `7ccc4098636d02cc8af04fb02f25eea739e4a80c`.
Pre-sync HEAD `a354e734644b6d49ef373bad8285d31761acbe30`; origin was ahead 2,
local ahead 0. `git pull --ff-only origin main` succeeded. Accepted FDN source
unchanged except identity package direction and safe error classification.
Remote `git@github.com:dshkandevich/io-goedb.git`, branch main.

## G0 — package boundary and lifecycle

Root → internal/sqlite → internal/identity. Root aliases use the shared identity
domains; no duplicate UUID algorithm or public native connection. Explicit public
Create/Open/Inspect/Close retains FDN owned directory, lock, bounded admission and
retryable drain. Basic lifecycle is available at this checkpoint; manifest/Core
Ready contract is completed by subsequent checkpoints before step PASS.

Command (exit 0, 0.36 s):

```sh
GOTOOLCHAIN=go1.27.5 GOWORK=off CGO_ENABLED=0 go test . ./internal/identity ./internal/sqlite -run 'TestPublicLifecycle|TestCreateOpenLifecycle|TestCloseDrainTimeoutRetainsOwnership|TestRejectUnsafePathsAndPermissions|TestInspectBinaryIdentityAndUnsupportedModes|TestCloseBusyRetainsOwnership|TestID' -count=1 -timeout 60s
```

Root and engine PASS. Identity selector matched no test (NOT_RUN in this attempt);
corrected selector `TestUUIDv7` below. No full regression or reviewer run.
Public fixture checks missing Open, no owner bypass, independent DBs, stable IDs
and metadata on Inspect/reopen, idempotent Close and unsupported mode.
Retained drain/BUSY/unsafe path tests check internal lifetime mechanism behind API.

Pins unchanged: Go toolchain1.27.5; ncruces0.39.1; go-ioerrors0.1.1;
module `github.com/dshkandevich/io-goedb`. Production CGO0 Linux. No dependency added.
ADR mapping: 141–151 ownership/identity, 179 public lifecycle; GoDoc and developer
notes describe limits and safe errors. Root remains experimental.

## AC matrix (updated at each checkpoint)

| ID | Status | Evidence |
| --- | --- | --- |
| C001-AC-01 | PASS | Clean pre-sync; shared domains; go list graph |
| C001-AC-02 | PASS at G0 | TestPublicLifecycle; manifest added in G1–G3 |
| C001-AC-03 | PASS at G0 | Public lifecycle plus retained drain/BUSY/path tests; error taxonomy in developer notes |
| C001-AC-04 | PASS | Focused retained lifecycle/identity tests; pins unchanged |
| C001-AC-05–24 | NOT_RUN | Pending G1–G4; no step PASS |

Next: G1 authoritative catalog and atomic Core bootstrap, then schema/registry and
CRUD. Indexes, TTL, protected values, migration, full backup, adapters and P1 are
not activated at this checkpoint. Checkpoint containing SHA recorded after push
in next checkpoint; no self-referential commit claim.

Corrected identity command: `GOTOOLCHAIN=go1.27.5 GOWORK=off CGO_ENABLED=0 go test ./internal/identity -run TestUUIDv7 -count=1 -timeout 15s`, exit 0, PASS (0.002 s). `go list` confirms acyclic direction and unchanged mandatory SDK imports; `git diff --check` PASS.
