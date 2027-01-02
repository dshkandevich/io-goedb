# EDB-CORE-008 — IOFabric Adapters & Developer Testkit

Status: IN PROGRESS; Owner Acceptance PENDING AT SPRINT LEVEL. Prerequisite CORE-007 PASS, source `4c0ca6fdc0a72bb926f2f0701517b05664af48ba`; step starting HEAD `b538460c15b05a9af728cf0614671588679eb9cc`. Git pre-sync clean and origin/main equal. Authorization Sprint02 `1c5d6e4a37fb2d200ad584c29e23b3214a3871dd`.

## G0 — module isolation

Five nested modules resolve real canonical root source candidate and qualified released SDKs. Exact release/commit/checksum/license/toolchain matrix: [integration documentation](../development/integrations.md). No root dependency changes, upstream edits, tags, permanent replace or workspace.

Commands (go1.27.5, GOWORK=off, CGO_ENABLED=0): each integration `go mod tidy`; `go test ./... -run TestModuleBoundary -count=1 -timeout45s` PASS all five (0.002s each). Root `go build ./...` PASS. External combined consumer `go mod tidy; go build ./...` PASS; `go list -m all` confirms actual IOSignal v0.2.9 selected over runtime's v0.1.0, unchanged IOErrors v0.1.1 and x/sys v0.51.0. Root candidate `go mod download -json` yielded actual zip/go.mod sums, no synthetic tag. Scaffolding compile does not prove subsequent functional AC.

| AC | Result | Evidence |
| --- | --- | --- |
| C008-AC-01 | PASS | Canonical released README/API/go.mod/LICENSE inspected, exact matrix linked above. |
| C008-AC-02 | PASS (module boundary) | Five own modules/docs/sums/compile tests; functionality follows G1–G4. |
| C008-AC-03 | PASS | Root CGO-free build unchanged; independent and combined SDK package compile/MVS. |
| C008-AC-04 | PASS | Actual published source candidate download; release order/deferral explicit. |

Remaining AC-05–26: NOT_RUN, G1–G4 pending. No step PASS yet. Final root+adapter behavior and retained tests must pass before QA-001. No independent review/full suite at this checkpoint.
