# EDB-CORE-008 — IOFabric Adapters & Developer Testkit

Status: **TECHNICAL BLOCKED**; Owner Acceptance PENDING AT SPRINT LEVEL. Prerequisite CORE-007 PASS, source `4c0ca6fdc0a72bb926f2f0701517b05664af48ba`; step starting HEAD `b538460c15b05a9af728cf0614671588679eb9cc`. Git pre-sync clean and origin/main equal. Authorization Sprint02 `1c5d6e4a37fb2d200ad584c29e23b3214a3871dd`.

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

## G2 — telemetry/config composition

G1 published/readback `d7f1ae96e1797d9a9869dfde489177ec10d14bd2`. Adapter takes caller-owned IOSignal Runtime, starts one explicit bounded dispatcher (1–128 entries per queue); root postcommit observer channel is never closed. Writer only uses existing nonblocking root channel, no exporter/callback under writer. Only fixed operation/outcome attributes; all IDs, reason/correlation, caller context, paths/errors and values discarded. Explicit Outcome distinguishes Committed/NotApplied/Unknown; health/maintenance/backup use fixed categories. Never replay, durable audit or Watch. Close bounds waiter and may discard pending samples; an uncooperative exporter can retain this one dispatcher until it returns, never DB ownership/admission.

Actual typed ioconfig Snapshot example maps validated absolute path/readers into explicit root Options preserving caller manifest/registry/provider. Defaults two readers; conflict rejected. Same effective settings no-op; any change restart-required. Root never discovers YAML/env or resolves secrets. IAM/workflow/remote artifact transport/durable receipts remain app-owned.

CGO0: runtime `go test ./... -run TestConfigSnapshot -count=1 -timeout=20s` PASS 0.002s; telemetry `go test ./... -run 'TestBounded|TestNative|TestDisabled' -count=1 -timeout=20s` PASS 0.007s; same telemetry CGO1 race PASS. Retained tests exercise actual nil/disabled IOSignal, synthetic panic/error/blocked dispatcher, overflow/deadline, committed native record readability. No arbitrary error data is projected.

| AC | Result | Evidence |
| --- | --- | --- |
| C008-AC-10 | PASS | Real Runtime.Log with bounded operation/outcome attrs, root Observer seam. |
| C008-AC-11 | PASS | Typed enums/fixed allowlist only; commit channel after commit; separate outcome method. |
| C008-AC-12 | PASS | TestBoundedDispatcher/TestNativeCommitUnaffected/TestDisabledSDK and targeted race. |
| C008-AC-13 | PASS | TestConfigSnapshot actual NewRuntime/Current, defaults/conflicts/restart classification. |
| C008-AC-14 | PASS | integrations.md ownership boundary; no mandatory platform dependency. |

AC-15–26 remain NOT_RUN pending G3–G4.

## G3 — confirmed upstream integration blocker; STOP

G2 published/readback `7778f7eeba9dec81cb56bd6e9026b741723fb1bd`. This is the implementation source inspected immediately before the retained diagnostic. G3 cannot satisfy its mandatory lossless contract. No incomplete Resource store is exposed as functional. G4 NOT_STARTED / BLOCKED; sequential step exit and QA-001 prerequisites are unmet. No upstream change, pin change, unsafe reflection, synthetic observedGeneration, discarded Status or implicit extra domain mutation is authorized.

### B-008-01 — released Resource mutation/restore incompatibility

- Severity **HIGH**; type **upstream released-API integration blocker**, confidence **CONFIRMED / high**. This report does not independently decide which upstream domain semantics should change.
- Reviewed ioEDB parent/source: `7778f7eeba9dec81cb56bd6e9026b741723fb1bd`; upstream canonical module `gitlab.p0w.ru/adm/go-libs/go-ioresource v0.1.0`, release commit `3de12c8833637eb48a7204855cc404e20f3690ee`, zip `h1:Vyr7dKvgIS+MTp2ev49pinWpC2RjfXQbZnsrPh0yFZg=`. Exact source from canonical module download, no local modified mirror.
- Evidence: upstream `mutation.go:183–198` increments Generation on Spec change and copies `status: current.status`; `model.go:170–179` rejects present `Status.ObservedGeneration != Resource.Generation` in `RestoreResource`; `status.go:54–56` same-value SetStatus is no-op. `raw.go:368` routes raw decoding through the same RestoreResource boundary. Public Resource/Status fields are private (`model.go`), no supported generic JSON roundtrip.
- Repository contract: Foundation §29.6 / ADR-120–129, CORE-008 G3 AC-15/18/19 demand lossless status/independent parts, canonical rehydrate and semantic no-op. The accepted limitation that SDKs are optional does not waive mandatory P0 delivery of the resource adapter.
- Concrete scenario: construct validated generation-1 Resource, SetStatus at generation 1, ReplaceDefinition with changed Spec. Actual public API succeeds with generation 2 and preserved present status observedGeneration 1. Passing an exact snapshot of its public getters to RestoreResource returns an error. Positive control restoring the generation-1 state succeeds. Repeating SetStatus with the same value/current ExpectedGeneration remains no-op and retains observedGeneration 1.
- Consequence: persisting that legitimate domain transition cannot be followed by lossless supported Resource rehydration. An adapter that clears status, rewrites observedGeneration, changes versions/timestamps, disables status, or fabricates history to bypass this would violate the requested contract. No Resource state was committed by this step; no actual user-data loss is claimed.
- Minimal remediation: **separate upstream contract/change request and a qualified published release** that makes supported mutation and restore semantics coherent, with regression covering this sequence. Preserve status/version/observed-generation semantics or explicitly decide a different upstream transition contract; ioEDB executor cannot choose it. Then Owner authorizes exact replacement SDK pin and resumption of G3. No upstream edits or new version guessed here.
- Affected stage: CORE-008 G3; G4/step exit, QA-001, QA-002 and S-G1 blocked by ordered prerequisite. **Owner decision required: YES**, to coordinate upstream contract resolution/release and approve any exact new pin/resume scope. FDN and historical accepted Sprint01 are not requalified.

Retained diagnostic: `integration/resource/compatibility_test.go::TestReleasedStatusGenerationRoundtripBlocker`. Actual commands (GOTOOLCHAIN=go1.27.5, GOWORK=off, CGO_ENABLED=0): `go -C integration/resource test ./... -run TestReleasedStatusGenerationRoundtripBlocker -v -count=1 -timeout=20s` exit 0 / 0.002s; same selector `-count=5` exit 0 / 0.002s. Logs confirm generation=2/observedGeneration=1 and restore rejection; **diagnostic PASS means blocker reproduced, not functional AC PASS**. Source inspection confirms raw decoder is not an alternative. No exhaustive new architecture review, upstream test suite, broad regression or reviewer was launched.

### Complete final AC matrix (supersedes interim statuses only)

| AC | Result | Evidence / reason |
| --- | --- | --- |
| C008-AC-01 | PASS | G0 canonical API/version/checksum/license/toolchain matrix; API incompatibility discovered in G3 explicitly reported. |
| C008-AC-02 | PASS (isolation only) | Five separate modules with own docs/tests/sums; no claim of five working adapters. |
| C008-AC-03 | PASS (compile/graph scope) | Unchanged root required graph/CGO0 build; independent and combined candidate package compile/MVS. |
| C008-AC-04 | PASS | Real downloaded root source candidate; release order/deferrals, no tracked replace/workspace/tags. |
| C008-AC-05 | PASS | G1 native bounded Health/Stats. |
| C008-AC-06 | PASS | G1 typed readiness optional/required, cancellation/redaction. |
| C008-AC-07 | PASS | G1 existing-only factory/start failure/native lifecycle. |
| C008-AC-08 | PASS | G1 drain deadline/ownership/retry/race. |
| C008-AC-09 | PASS | G1 explicit restart-required reload. |
| C008-AC-10 | PASS | G2 actual caller-owned IOSignal Runtime.Log and postcommit channel. |
| C008-AC-11 | PASS | G2 fixed operation/outcome projection, IDs/errors/caller context discarded. |
| C008-AC-12 | PASS | G2 native confirmed write unaffected, slow/error/panic/overflow/nil/disabled tests/race. |
| C008-AC-13 | PASS | G2 actual ioconfig typed Current snapshot/default/conflict mapping. |
| C008-AC-14 | PASS | Application ownership docs/no extra mandatory services. |
| C008-AC-15 | BLOCKED | B-008-01: actual public lossless rehydration failure. |
| C008-AC-16 | NOT_RUN (BLOCKED) | No resource persistence/ID/generation mapping claimed. |
| C008-AC-17 | NOT_RUN (BLOCKED) | No resource all-guard store/creation uniqueness implemented. |
| C008-AC-18 | BLOCKED | B-008-01 conflicts with preserving independent status through definition update. |
| C008-AC-19 | BLOCKED | Rehydration diagnostic demonstrates mandatory negative; concurrent adapter tests not run. |
| C008-AC-20 | NOT_RUN (BLOCKED) | Resource Event V1/same-DB receipt demonstration not implemented. |
| C008-AC-21 | NOT_RUN (BLOCKED) | Secrets module is G0 scaffold only; no allowlist adapter. |
| C008-AC-22 | NOT_RUN (BLOCKED) | Secrets failure/budget/reload qualification pending G4. |
| C008-AC-23 | NOT_RUN (BLOCKED) | Native developer testkit pending G4. |
| C008-AC-24 | PARTIAL / NOT_PASS | G0 independent/combined compile works; complete typed app composition not delivered. |
| C008-AC-25 | PARTIAL / NOT_PASS | Delivered module/health/runtime/telemetry docs; resource/secrets/testkit usage cannot be qualified. |
| C008-AC-26 | BLOCKED | Honest report published; mandatory step technical PASS unavailable, QA-001 not started. |

**14/26 AC PASS; 12 non-PASS. G0/G1/G2 PASS; G3 BLOCKED; G4 NOT_STARTED / BLOCKED.** ADR-120–129 and Foundation §29 guide delivered isolation/health/runtime/telemetry/config; ADR-214 testkit and complete resource/secrets contracts remain undelivered. Root go.mod/go.sum and accepted ADR unchanged. No FDN/PoC rerun, tags, release, Sprint03 or P1. Native arm64/footprint QA-003, security/license/cold release QA-004/REL-001 remain mandatory future gates. One final cumulative reviewer is NOT_RUN because QA prerequisites fail, not replaced with a per-step reviewer. Owner Acceptance **PENDING**. STOP per Sprint02 §3/§7/§8 mandatory-blocker rule.

## Published source provenance / blocked exit

G3 diagnostic and blocker report published atomically at **`8659bf15109e172a01297d322159f045211a0469`**, remote HEAD and all changed-file bytes read back, worktree clean. Exact stopped source candidate is `8659bf15109e172a01297d322159f045211a0469`; no functional QA-verified or independent-reviewed candidate exists. Root/SDK inspected parents and exact immutable SDK source above are distinguished from this retained-diagnostic commit. Cumulative docs-only closure records final publication SHA in Git/final handoff. No source modification after this stopped candidate is authorized by this blocked handoff.
