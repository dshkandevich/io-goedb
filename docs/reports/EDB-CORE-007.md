# EDB-CORE-007 — Provision, Migration & Compatibility

2027-01-02. **IN PROGRESS /G0 compatibility, diff and typed transform contracts**.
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
| C007-AC-05 | NOT_RUN | G1–G5 pending |
| C007-AC-06 | NOT_RUN | G1–G5 pending |
| C007-AC-07 | NOT_RUN | G1–G5 pending |
| C007-AC-08 | NOT_RUN | G1–G5 pending |
| C007-AC-09 | NOT_RUN | G1–G5 pending |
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
