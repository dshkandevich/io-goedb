# EDB-CORE-001 — implementation evidence

Date: 2026-12-31. Technical result: **PASS** — G0–G4, 24/24 mandatory AC.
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

## G0 initial AC evidence (historical checkpoint state)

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

## G1 — authoritative catalog / Core format 2

G0 published/read back `5bcd2191ebe070d36692c39d1aa29007a894edb4`.
Root Create now requires a nonempty selected Manifest. Format 2 and core.v1
explicitly differ from FDN format 1/foundation.v1; public Open rejects FDN without
changing the main file. No public compatibility/migration promise. One bootstrap
transaction contains marker/metadata + namespace/collection/schema/field registries
and collection DDL. Foreign-key deferral only inside this bootstrap, checked before
COMMIT. Any DDL/catalog error returns no Ready. No second storage or history table.
UUID BLOB16 IDs bind generated safe c_<32 hex> names; schema fingerprint includes
resolved SchemaID/FieldID bindings and canonical semantic descriptor. Aggregate
manifest fingerprint excludes generated IDs, descriptions and Go model identity.
Open checks registry/collection exact DDL, bindings, hashes, row counts, foreign
keys and rejects foreign tables/views/triggers/indexes. G2 validates schema contract;
G3 validates executable runtime registry before step completion.

Focused command: `GOTOOLCHAIN=go1.27.5 GOWORK=off CGO_ENABLED=0 go test . -run 'TestPublicLifecycle|TestCoreCatalog|TestCoreRejectFoundationAndAtomicBootstrap|TestManifestComposition' -count=1 -timeout 60s`, exit 0 (0.033 s).
Tests cover actual native catalog/reopen identities, namespace isolation,
descriptions, strict/required untouched extras, drift repeated Open byte-preservation,
FDN no-upgrade and injected bootstrap DDL failure/no subsequent Ready.
C001-AC-05–09 PASS at G1 (immutable public builder finalized G2).
C001-AC-17–19 partial supporting evidence; executable compatibility pending G3.
No reviewer, broad regression or pin/dependency change. G2 next.

## G2 — schema builder / strict standard wire types

G1 published/read back `fc218857e2b416c1ba237cca24c0f2787c0ca60b`.
Immutable Schema[T] + separate builder derives only tagged object shape; all ordinary
fields require explicit required policy. Optional/nullable uses Presence[T]; pointers
that would conflate missing/null are rejected. Enum/ranges/UTF-8 byte lengths,
decoded byte length, collection elements, 64 KiB document, depth16/elements1024
limits are explicit. Unsupported any/ambiguous tags/pattern/strong reference rejected.
Static typed defaults only at create missing fields; no read/replace backfill.
Exact int/uint≤MaxInt64, finite float, boolean, string aliases/enum, Base64 bytes,
fixed UTC six fractional digits time (submicroseconds rejected), signed duration
nanos, valid UUIDv7 soft references, typed nested objects/arrays/string-key maps.
No silent float conversion for integers. Strict JSON parser rejects duplicates,
unknowns, type mismatch and depth/size overflow before typed decode.

Focused `GOTOOLCHAIN=go1.27.5 GOWORK=off CGO_ENABLED=0 go test . -run 'TestSchema' -count=1 -timeout 60s`: exit0, PASS (0.002 s).
Tests: TestSchemaExactTypesAndPresence, TestSchemaRawValidation,
TestSchemaBuilderConstraints, TestSchemaManifestImmutability. Includes MaxInt64
roundtrip, overflow, NaN/Inf, time precision, UUID, null/false/zero/empty, unknown,
duplicate keys, array/map element type, immutable builder copies, unsupported
constraints, same wire contract across renamed Go models. C001-AC-10–13 PASS;
AC-14 static defaults PASS, executable validator runtime registration in G3.
Initial compile failed on adjacent `<-` token in numeric comparison; fixed syntax
with spaced negative comparison, focused compile/test then PASS. No pins changed.

G2 publication preflight found remote ahead by owner-authored documentation commit
`51964cabb9c1b30d558bf6c67a4469a548065caf` (Sprint02 specifications). Publication
stopped before commit/push; inspected diff, safely fast-forwarded without changing
staged G2 or unstaged G3 work. AGENTS reread; Sprint02 remains NOT AUTHORIZED.
No reset/stash/rebase/force used. G2 candidate staged before subsequent G3 work.

## G3 — explicit runtime registry and manifest compatibility

G2 publication/readback SHA recorded below from Git. One immutable per-DB registry
binds named/versioned/parameterized custom typed scalar codecs and typed document
validators. No global registration, runtime SQL or executable snapshot. Standard
capability matrix explicit; custom equality/order/index declared with wire semantics;
unknown optional decimal/protected/infrastructure types rejected, no fallback.
Required-subset extras still require all stored executable codecs/validators.
Create validates runtime and shape before filesystem bootstrap; Open checks actual
registry needs during readonly preflight before RW. Structured CompatibilityError
with detached safe Differences for missing/version/fingerprint/extras; descriptions
informational. Ordinary Open never overwrites declarations or dropped modules.

Focused command: `GOTOOLCHAIN=go1.27.5 GOWORK=off CGO_ENABLED=0 go test . -run 'TestRegistry|TestManifestComposition|TestCoreCatalogBindings|TestSchema' -count=1 -timeout 60s`, exit0 PASS (0.017 s).
Tests exercise custom typed roundtrip, canonical wire, validator invalid cross-field
candidate, raw wire validation, missing runtime at Create/Open, version/parameter/type
mismatch, duplicate registry IDs, explicit capabilities, description/order/Go-name
independent fingerprints, namespace extras and immutable snapshots.
C001-AC-14–19 PASS at G3; actual no-write invalid mutations proved in G4.
No reviewer or broad regression. G4 typed CRUD and mutation context next.

G2 confirmed published/readback: `1f13e62d9988cb60c3ee6eb2e0215f23eb478fe1`.
G3 final focused rerun after safe compatibility error and numeric canonicalization
changes: same selector, exit0 PASS (0.017 s).

## G4 — typed CRUD / shared mutation executor / step exit

G3 published/readback `e161b8bda7f4f7effe6b5906aa21d467553b0553`.
Root APIs: BindCollection[T], detached Record[T], Get/Exists, create-only Insert,
guarded Replace/Delete, opaque serializable generation/revision, bounded frozen
MutationContext with OperationID/optional ActorID. One internal applyMutation and
one managed writer transaction; complete candidate validation, current guard,
immutable checks, metadata/native constraints atomic. Typed return construction
inside Tx before COMMIT, no published provisional result on failure/unknown.
Unknown returns safe engine code, never replay. No-op/Tx/bulk expanded in CORE-002.
Native payload is strictly canonical and validated on read; non-null unsupported
expiry is rejected until CORE-004 activates it. No raw public SQL/hook/provider.

First G4 test run FAIL: finalizer callback not wired into executor, yielding zero
Insert result and missed rollback injection. Fixed callback invocation before COMMIT;
repeated identical selector PASS. No false success retained. Failed attempt never
published. Panic/cancel cleanup uses retained managed engine behavior.

Commands/evidence:

- `GOTOOLCHAIN=go1.27.5 GOWORK=off CGO_ENABLED=0 go test . ./internal/sqlite -run 'TestPublic|ExampleCollection|TestCreateOpenLifecycle|TestCloseDrainTimeoutRetainsOwnership|TestWriterCancellationAndPanicRollback' -count=1 -timeout 60s`: corrected exit0 PASS; root0.020s/engine0.023s.
- Final scoped closure: `GOTOOLCHAIN=go1.27.5 GOWORK=off CGO_ENABLED=0 go test . ./internal/identity ./internal/sqlite -run 'TestPublic|TestSchema|TestCore|TestRegistry|TestManifest|TestUUIDv7|ExampleCollection|TestCreateOpenLifecycle|TestCloseDrainTimeoutRetainsOwnership|TestWriterCancellationAndPanicRollback|TestRejectUnsafePathsAndPermissions' -count=1 -timeout 60s`: exit0 PASS, root0.059s/identity0.002s/engine0.033s.
- Same public API tests + ExampleCollection with child TMPDIR in owned Python TemporaryDirectory under /var/tmp (local ext-family disk): exit0 PASS, engine fixtures in actual local disk; test0.053s/total0.296s. No external infrastructure.
- `GOTOOLCHAIN=go1.27.5 GOWORK=off CGO_ENABLED=0 go build .` exit0 PASS; root dependency graph sole ncruces + mandatory IOFabric go-ioerrors. gofmt/diff checks PASS. go.mod/go.sum unchanged. Full suite/race/vet/cross-target matrix deferred to single S-G1 as prescribed.

### Final 24 AC matrix

| ID | Status | Direct evidence |
| --- | --- | --- |
| C001-AC-01 | PASS | G0 pre-sync; shared internal identity domains; go list acyclic graph |
| C001-AC-02 | PASS | TestPublicLifecycle; TestCoreRejectFoundationAndAtomicBootstrap; explicit Manifest/format2 |
| C001-AC-03 | PASS | PublicLifecycle, retained CloseDrain/Busy/unsafe paths; go-ioerrors taxonomy and cancellation |
| C001-AC-04 | PASS | Focused retained lifecycle/identity/writer rollback guards; unchanged pins |
| C001-AC-05 | PASS | TestCoreCatalogBindings; stable UUID BLOB IDs, scoped names and physical mapping/reopen |
| C001-AC-06 | PASS | CatalogBindings; CatalogDriftNoRepair; resolved schema/field fingerprints; exact DDL |
| C001-AC-07 | PASS | recordDDL + PublicCRUDIsolationCASReopen; separate envelope and per-collection table |
| C001-AC-08 | PASS | CatalogBindings descriptions/reopen; ManifestComposition duplicates; schema/namespace validation |
| C001-AC-09 | PASS | CoreRejectFoundationAndAtomicBootstrap injected DDL rollback; no Ready/no FDN upgrade |
| C001-AC-10 | PASS | SchemaBuilderConstraints; SchemaManifestImmutability; typed shape/builder/tag/path rejection |
| C001-AC-11 | PASS | SchemaExactTypesAndPresence; SchemaRawValidation; duplicate/unknown/type/null/zero |
| C001-AC-12 | PASS | ExactTypesAndPresence/RawValidation bounds/time/duration/bytes/UUID/containers/aliases |
| C001-AC-13 | PASS | BuilderConstraints + RawValidation: ranges/enum/length/depth/array; unsupported constraints reject |
| C001-AC-14 | PASS | ExactTypesAndPresence defaults; RegistryTypedWireAndValidator; PublicValidatorMutationNoWrite |
| C001-AC-15 | PASS | RegistryTypedWireAndValidator; immutable NewRegistry; custom wire roundtrip |
| C001-AC-16 | PASS | RegistryManifestOpenCompatibility/DuplicatesAndMismatch; unsupported type/capability fail closed |
| C001-AC-17 | PASS | ManifestComposition/SchemaManifestImmutability; order/Go names/descriptions excluded, semantics differ |
| C001-AC-18 | PASS | CoreCatalogBindings/DriftNoRepair; ManifestStructuredMismatch; typed persisted bindings |
| C001-AC-19 | PASS | CoreCatalogBindings Strict/Required retained extras and descriptions; Snapshot determinism |
| C001-AC-20 | PASS | PublicCRUDIsolationCASReopen; wrong model/closed bind rejection; detached value and generated/explicit IDs |
| C001-AC-21 | PASS | PublicCRUDIsolationCASReopen; ValidationCancelAndRollback; same-Tx guard, native rollback, no partial write |
| C001-AC-22 | PASS | applyMutation sole executor; MutationContext validation/redaction; bounded IDs/text, no dedup claim |
| C001-AC-23 | PASS | Three public mutation integration tests; native reopen/two namespaces/cancel; executable ExampleCollection |
| C001-AC-24 | PASS | Scoped closure/build/graph, unchanged dependencies; this full report + atomic checkpoint publications |

### Step Git / limits / next action

Checkpoint commits: G0 `5bcd2191ebe070d36692c39d1aa29007a894edb4`,
G1 `fc218857e2b416c1ba237cca24c0f2787c0ca60b`,
G2 `1f13e62d9988cb60c3ee6eb2e0215f23eb478fe1`,
G3 `e161b8bda7f4f7effe6b5906aa21d467553b0553`.
All verified main remote/readback. G4 containing SHA supplied after push in next
step report/final handoff. Source candidate parent G3; no self-referential SHA.
Independent owner documentation `51964ca` included safely; no Sprint02 work.
No native arm64 runtime or release claim (accepted FDN limit; QA-003 remains).
ADR141–178/179–180/189–192/207 mapping implemented only current scope. Accepted ADR
unchanged: implementation follows them. Source adds schema/catalog/registry/mutation
files + tests/GoDoc/example; developer notes and task/roadmap/README updated.
No indexes/query/Tx/bulk/TTL/protection/full backup/migrations/adapters/P1 enabled.
Step Owner Acceptance PENDING AT SPRINT LEVEL. After G4 confirmed publication,
next authorized action CORE-002 G0, without intermediate owner request.
