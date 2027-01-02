# EDB-CORE-007 — Provision, Migration & Compatibility

2027-01-02. **IN PROGRESS /G0–G1 provisioning, immutable plans and approval**.
Owner Acceptance PENDING AT SPRINT LEVEL. Prerequisite CORE006 TECHNICAL PASS,6 gates/
29 AC, source3a7802628b54ec79a5114d68b3659c46db328775, complete report/readback commit
`ecf5149728179d88ff71f89bc3677506db997ded` (step starting SHA).
Read current AGENTS/TZ, Foundation §26 in full, ADR090–099/165/216 and related native
catalog/registry/ownership/admission/recovery source/tests. No full architecture/FDN rerun.

## G0 — read-only compatibility and pure typed registry

CompatibilityAxes separates unpublished library candidate, pinned driver/actual qualified
SQLite, system format, catalog revision and native/logical artifact versions. Known
historical experimental formats1–3 explicitly unsupported for migration; future/invalid
formats reject, current4 only. No fabricated release/API compatibility or inferred upgrade.
DiffManifest uses actual pinned read snapshot + metadata/catalog validation; resolved
current collection/field IDs and explicit path, schema/version/drift/index/codec/capability/
description/addition/removal diagnostics. Strict vs required extras, informational
only descriptions, no inferred rename/drop. Additive provision and migration/destructive/
unsupported action classification is diagnostic only, never executable authorization.

RegisterTransform[S,T] freezes explicit source/target schema identities, stable name/
version/canonical parameters and pure typed bounded callback. NewMigrationRegistry
rejects duplicate executable identities. Metadata fingerprints exclude Go pointers;
arbitrary Go function purity/equivalence cannot be proven from name/hash and remains
trusted application contract. Decoded detached input/envelope, copied expiry and fixed
parameters/time; panic/errors sanitized. No scripts, raw SQL or provider/network IO.
Actual execution/preflight/determinism checks follow G1/G2, not implemented stubs.

Pinned GOTOOLCHAIN=go1.27.5 GOWORK=off CGO0:
`go test . -run '^TestMigration(ReadOnly|Transform)' -count=1 -timeout 30s`: exit0
PASS0.007s. Tests prove actual diff leaves data/revision unchanged, descriptions,
strict/required extras and additive classifications; actual typed transform result,
duplicate registry and panic sanitation. No full suite/reviewer. gofmt/diff PASS.

## Complete step matrix — 25 AC

| ID | Status | Evidence |
| --- | --- | --- |
| C007-AC-01 | PASS | G0 actual diff/axes/typed registry tests; execution remains next checkpoints |
| C007-AC-02 | PASS | G0 actual diff/axes/typed registry tests; execution remains next checkpoints |
| C007-AC-03 | PASS | G0 actual diff/axes/typed registry tests; execution remains next checkpoints |
| C007-AC-04 | PASS | G0 actual diff/axes/typed registry tests; execution remains next checkpoints |
| C007-AC-05 | PASS | G1 actual additive apply/reopen, read-only bounded preflight and generation guard fixtures; migration apply integration G2 |
| C007-AC-06 | PASS | G1 actual additive apply/reopen, read-only bounded preflight and generation guard fixtures; migration apply integration G2 |
| C007-AC-07 | PASS | G1 actual additive apply/reopen, read-only bounded preflight and generation guard fixtures; migration apply integration G2 |
| C007-AC-08 | PASS | G1 actual additive apply/reopen, read-only bounded preflight and generation guard fixtures; migration apply integration G2 |
| C007-AC-09 | PASS | G1 actual additive apply/reopen, read-only bounded preflight and generation guard fixtures; migration apply integration G2 |
| C007-AC-10 | NOT_RUN | G1–G5 pending |
| C007-AC-11 | NOT_RUN | G1–G5 pending |
| C007-AC-12 | NOT_RUN | G1–G5 pending |
| C007-AC-13 | NOT_RUN | G1–G5 pending |
| C007-AC-14 | NOT_RUN | G1–G5 pending |
| C007-AC-15 | NOT_RUN | G1–G5 pending |
| C007-AC-16 | NOT_RUN | G1–G5 pending |
| C007-AC-17 | NOT_RUN | G1–G5 pending |
| C007-AC-18 | NOT_RUN | G1–G5 pending |
| C007-AC-19 | NOT_RUN | G1–G5 pending |
| C007-AC-20 | NOT_RUN | G1–G5 pending |
| C007-AC-21 | NOT_RUN | G1–G5 pending |
| C007-AC-22 | NOT_RUN | G1–G5 pending |
| C007-AC-23 | NOT_RUN | G1–G5 pending |
| C007-AC-24 | NOT_RUN | G1–G5 pending |
| C007-AC-25 | NOT_RUN | G1–G5 pending |

## G1 — additive apply, immutable plans and generation-bound approval

G0 source/readback `8ad71cef349f800ede46330d220b18930eacee4b`.
PlanProvision freezes actual identity/generation/catalog revision+catalog fingerprint,
complete supported target and additive-only objects. ApplyProvision requires exact
application maintenance acknowledgement, kernel-owned whole-DB exclusive admission,
source revalidation before native consistent backup + full verification/copied rehearsal,
fresh target protected-purpose policy, then one managed native transaction for empty
DDL/descriptor/index/FK publication and catalog revision advance. Reuses initial catalog
entry builder and existing namespace IDs; no existing schema/index/data overwrite,
implicit seed/drop or description mutation. After confirmed catalog transition old
handle is withdrawn/closed; explicit Open(target Options) required, old handles cannot
continue. Backup/preflight failure leaves unchanged source Ready. Native uncertain
cleanup keeps ownership; failed close not rollback. Protected provider reference retained
when initially no protected fields so later explicit provision can validate configured
new purposes; no new IO or mandatory SDK on ordinary unprotected Open.

CatalogRevision now accepts positive revisions and remains actual-handle-bound during
Verify; previously fixed1 was initial-catalog limit. Explicit provision increments it;
ordinary Open never changes it. Older binaries expecting1 reject before writable Open.
Logical metadata verification accepts positive catalog revision accordingly. Format4/
base capabilities/pins unchanged, R1 actual metadata checks preserved.

PlanMigration has UUIDv7 MigrationPlanID, frozen ordered scope/field mappings and
resolved planned FieldIDs, exact source format/catalog/schema/index/codec/crypto
fingerprints + DatabaseID/generation, target structural fingerprint, transform refs
including name/version/canonical parameters/source/target, fixed trusted migration UTC
time, destructive classification and hard row/byte/duration limits. Optional Description
excluded from plan semantics. Unknown/downgrade/same-version schema drift/unmapped
scope/unsupported protected AAD type changes fail. Pure index-only or envelope stamping
supported; explicit typed transforms conservatively potentially irreversible and require
AcceptDestructive. No Go pointer hash or arbitrary script/SQL. Explicit field mapping
preserves ID only when qualified type/AAD context permits it; incompatible protection
changes reject rather than fabricate reseal. Key-only migration qualification G4.

Dry-run uses one actual read snapshot, retained expired rows, bounded canonical/codec/
validator/envelope/crypto verification, declared pure typed transform twice (mismatch
fails determinism), target constraints, rows/bytes/workspace estimates and native SQLite
partial/presence expression evaluation for unique keys. Bounded digest key set only,
no whole payload materialization or SQL mutation/temp tables. Native numeric equality,
BINARY/ASCII-NOCASE incl embedded NUL semantics qualified against actual SQLite
comparisons. Estimates are engineering bounds, not QA003 footprint/performance proof.
CheckMigrationApproval repeats source guard + actual current-data preflight after
exclusive admission before any backup/apply; same-generation compatible data drift
allowed within approved bounds, no full-data hash. Real ApplyMigration G2 reuses these
same guards; no placeholder apply declared here. Plan registry purity remains caller
contract, not sandbox proof for arbitrary Go side effects.

TestProvisionAtomicAdditiveAndExplicitReopen: actual empty new collection/index/catalog,
existing data/revisions/IDs retained, namespace reused, revision2, old handle denied,
new explicit Open works. TestProvisionStaleCatalogPlanRejectedBeforeBackup: another
applied provision invalidates old approval before backup path exists.
TestProvisionBackupBudgetFailureKeepsSourceReady: unverified/budget-exceeded exact-source
backup prevents new catalog, no partial Ready. TestMigrationGenerationApprovalInvalidAfterRestore:
actual CORE006 fenced recovery same DatabaseID/descriptors/catalog hash but fresh
StorageGenerationID rejects old plan/approval; guard creates no backup, fresh plan/
approval passes. G2 will also invoke full apply with stale approval negative.
TestMigrationDryRunConstraintsBoundsAndNoSourceMutation: row limit, native unique
collision, target validation and nondeterminism fail without backup or row/catalog
changes. TestMigrationSameGenerationDriftRepeatsActualPreflight passes compatible
mutable-data change. TestMigrationUniqueKeyMatchesNativeEquality checks actual numeric
precision/NOCASE/UTF8/NUL parity. No partial source transformation/stamping.

Pinned CGO0 combined targeted checks:
`go test . ./internal/sqlite -run 'TestProvision|TestMigration|TestR1Verify|TestPublic|TestSchema|TestManifest' -count=1 -timeout 45s`: exit0 PASS root0.223s/engine0.002s (final estimate-only fields rerun below).
CGO1 `go test -race . -run 'TestProvision|TestMigrationGeneration|TestMigrationSameGeneration' -count=1 -timeout 60s`: exit0 PASS1.645s.
Initial test used Filter where Count requires Query and one helper had unused import;
fixed before behavioural checks. No full suite/reviewer. No applied migration ledger/
new format/automatic upgrade yet; G2/G3 implement/qualify actual atomic version switch.

Final G1 estimate/fingerprint fields rerun, same targeted CGO0 selector: PASS root0.234s/engine0.002s.
