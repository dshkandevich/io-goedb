# EDB-CORE-008 — IOFabric Adapters & Developer Testkit

Status: IN PROGRESS; Owner Acceptance PENDING AT SPRINT LEVEL. Prerequisite CORE-007 PASS, source `4c0ca6fdc0a72bb926f2f0701517b05664af48ba`; step starting HEAD `b538460c15b05a9af728cf0614671588679eb9cc`. Git pre-sync clean and origin/main equal. Authorization Sprint02 `1c5d6e4a37fb2d200ad584c29e23b3214a3871dd`.

## G0 — module isolation

Five nested modules resolve real canonical root source candidate and qualified released SDKs. Exact release/commit/checksum/license/toolchain matrix: [integration documentation](../development/integrations.md). No root dependency changes, upstream edits, tags, permanent replace or workspace.

Commands (go1.27.5, GOWORK=off, CGO_ENABLED=0): each integration `go mod tidy`; `go test ./... -run TestModuleBoundary -count=1 -timeout=45s` PASS all five (0.002s each). Root `go build ./...` PASS. External combined consumer `go mod tidy; go build ./...` PASS; `go list -m all` confirms actual IOSignal v0.2.9 selected over runtime's v0.1.0, unchanged IOErrors v0.1.1 and x/sys v0.51.0. Root candidate `go mod download -json` yielded actual zip/go.mod sums, no synthetic tag. Scaffolding compile does not prove subsequent functional AC.

| AC | Result | Evidence |
| --- | --- | --- |
| C008-AC-01 | PASS | Canonical released README/API/go.mod/LICENSE inspected, exact matrix linked above. |
| C008-AC-02 | PASS (module boundary) | Five own modules/docs/sums/compile tests; functionality follows G1–G4. |
| C008-AC-03 | PASS | Root CGO-free build unchanged; independent and combined SDK package compile/MVS. |
| C008-AC-04 | PASS | Actual published source candidate download; release order/deferral explicit. |

Remaining AC-05–26: NOT_RUN, G1–G4 pending. No step PASS yet. Final root+adapter behavior and retained tests must pass before QA-001. No independent review/full suite at this checkpoint.

## G1 — health/runtime

G0 published/readback `291571656dcc652f9cce8a02ef17a221c13efda1`. Caller-registered typed health check uses bounded native Health/Stats only, fixed safe error, readiness required/optional and no process liveness coupling. Runtime Component uses explicit existing-DB factory (Open, caller supplies keys/manifest); no Create/migration, no workers/signals. Single lifecycle serialization is cancellable; Drain withdraws handle, root Close drains and retains owner on timeout, Shutdown retries idempotently. All config reload is explicitly restart-required, no supported live tunable or partial apply. Application stops dependent users before DB, then telemetry/providers.

Targeted CGO0 commands: health `go test ./... -run TestReadiness -count=1 -timeout=20s` PASS 0.007s; runtime `go test ./... -run 'TestLifecycle|TestStartup' -count=1 -timeout=20s` PASS 0.008s. First invocation mistyped timeout flag (`-timeout20s`), rejected before tests; corrected above. Runtime same selector CGO1 race PASS. Actual native DB checks include cancelled probe/redaction, missing existing path, active reader/Close deadline, owner retained, readmission withdrawn, retry shutdown and reload restart classification.

| AC | Result | Evidence |
| --- | --- | --- |
| C008-AC-05 | PASS | Native Health bounded operational snapshot, no integrity/repair/backup. |
| C008-AC-06 | PASS | TestReadiness required/optional, cancellation, closed DB, safe error. |
| C008-AC-07 | PASS | TestLifecycle/TestStartupFailure and explicit Open factory contract. |
| C008-AC-08 | PASS | Native active reader timeout retains ownership; handle withdrawn; retry/idempotent Shutdown, targeted race. |
| C008-AC-09 | PASS | RestartChange implements actual released ReloadChange, no mutable config accepted. |

G2–G4 AC-10–26 remain NOT_RUN.
