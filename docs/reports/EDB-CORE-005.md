# EDB-CORE-005 — Security, Protected Fields & Key Policy

2027-01-02. **TECHNICAL PASS — G0–G4 / 24 AC**.
Owner Acceptance PENDING AT SPRINT LEVEL. Никакого security certification/release.

## Baseline / contracts

Clean starting local main `702ef692c919faf66d229fa0f237040a906997c2`, behind1;
fetch/compare1:0 и FF до authorization `1c5d6e4a37fb2d200ad584c29e23b3214a3871dd`.
Origin `git@github.com:dshkandevich/io-goedb.git`, owner checkout/main подтверждены.
Sprint01/R1 OWNER ACCEPTED, source80030c14d135359d5eac0d339f6ab3e445acf563;
Go/pins/source unchanged в authorization. Прочитаны все шесть step TZ и parent Sprint02,
accepted Sprint01/R1 reports/results, AGENTS/README/roadmap, relevant Foundation §27
и существующие schema/catalog/query/registry/mutation/engine ownership/configuration.
Никакой повторной Foundation qualification, engine PoC или architecture review.

Threat model: cooperating local owner, trusted application/process/provider; private
files isolate other ordinary OS users, не same-UID/root, RAM snapshots, malicious app,
whole DB rollback/replay/deletion или universal confidentiality ordinary fields.
Ключи/nonce usage outside DB, application authorization перед explicit reveal.

## G0 — baseline, protected schema / opaque contract

`Protected[T]` private wire, explicit initialized state, safe String/GoString/JSON,
no implicit JSON input/reveal. ProtectedPurpose schema policy, logical type and
version1/AES-256-GCM descriptor, existing stable UUIDv7 FieldID/catalog binding.
New descriptor field omitempty сохраняет old unprotected fingerprints/format4.
Unknown protected Kind отвергается старым bindFields; malformed protection policy
rejects current bind. Nullable/presence independent; defaults/unsupported protected
constraints/dynamic array/map positions reject explicitly. Whole subtree derives
logical type; no arbitrary inner-path/array traversal or protected query/index/sort,
including presence predicates. KeyProvider injected only; Open/Create with protected
manifest require validated leased immutable copied key snapshot, no fallback.

Actual retained DB hardening: defensive=true/trusted_schema=false, no extension
loading, private owned paths/sidecars, bounded parser/admission, parameterization,
WAL/FULL and no public raw SQL. Existing engine paths reused unchanged.

Pinned `GOTOOLCHAIN=go1.27.5 GOWORK=off CGO_ENABLED=0`:
- `go test . -run 'TestSchema|TestRegistry|TestManifest' -count=1 -timeout 30s`: exit0 PASS0.014s.
- `go test . ./internal/sqlite -run 'TestProtectedSchemaAndOpaque|TestPublicLifecycle|TestCoreCatalog|TestRuntimeAndRoleConfiguration' -count=1 -timeout 30s`: exit0 PASS root0.047s/engine0.004s.
- gofmt/diff PASS. Actual FieldID unchanged reopen, keyless Open reject, ordinary
opaque formatting/JSON no synthetic marker, private file modes0600 on existing paths,
zero protected write rejects and native bound query/index/sort/presence rejects.

G0 is a coherent safe schema slice, not permission to claim encrypted writes or
production provider qualification. Explicit reveal/AEAD behavior verified in G1;
key budget/refresh/accounting in G2. Until those checks, corresponding AC PARTIAL
or NOT_RUN and whole step NOT PASS. No full suite/reviewer at this checkpoint.

## Complete step matrix — 24 AC

| ID | Status | Evidence |
| --- | --- | --- |
| C005-AC-01 | PASS | pre-sync/accepted prerequisite/threat model above |
| C005-AC-02 | PASS | retained engine/config/ownership + targeted native lifecycle tests |
| C005-AC-03 | PASS | protected schema/FieldID/descriptors/capability binding + reopen |
| C005-AC-04 | PASS | G0 opaque + G1 explicit typed Reveal under supplied key policy |
| C005-AC-05 | PASS | actual protected predicates/index/sort/inner paths/dynamic positions reject |
| C005-AC-06 | PASS | G1 TestProtectedAEADAndMutation + common executor / bounded envelope / typed AAD |
| C005-AC-07 | PASS | G1 TestProtectedAEADAndMutation + common executor / bounded envelope / typed AAD |
| C005-AC-08 | PASS | G1 TestProtectedAEADAndMutation + common executor / bounded envelope / typed AAD |
| C005-AC-09 | PASS | G1 TestProtectedAEADAndMutation + common executor / bounded envelope / typed AAD |
| C005-AC-10 | PASS | G1 TestProtectedAEADAndMutation + common executor / bounded envelope / typed AAD |
| C005-AC-11 | PASS | G2 immutable leases / external durable usage / fail-closed policy+Open tests |
| C005-AC-12 | PASS | G2 immutable leases / external durable usage / fail-closed policy+Open tests |
| C005-AC-13 | PASS | G2 immutable leases / external durable usage / fail-closed policy+Open tests |
| C005-AC-14 | PASS | G2 immutable leases / external durable usage / fail-closed policy+Open tests |
| C005-AC-15 | PASS | G2 immutable leases / external durable usage / fail-closed policy+Open tests |
| C005-AC-16 | PASS | G3 rotation fence / retained usage / key-aware Verify / safe diagnostics and marker tests |
| C005-AC-17 | PASS | G3 rotation fence / retained usage / key-aware Verify / safe diagnostics and marker tests |
| C005-AC-18 | PASS | G3 rotation fence / retained usage / key-aware Verify / safe diagnostics and marker tests |
| C005-AC-19 | PASS | G3 rotation fence / retained usage / key-aware Verify / safe diagnostics and marker tests |
| C005-AC-20 | PASS | G3 rotation fence / retained usage / key-aware Verify / safe diagnostics and marker tests |
| C005-AC-21 | PASS | G4 integration/lifecycle/constraints/build/graph/docs and published step exit |
| C005-AC-22 | PASS | G4 integration/lifecycle/constraints/build/graph/docs and published step exit |
| C005-AC-23 | PASS | G4 integration/lifecycle/constraints/build/graph/docs and published step exit |
| C005-AC-24 | PASS | G4 integration/lifecycle/constraints/build/graph/docs and published step exit |

## G1 — standard AEAD / canonical binding / mutation

G0 published/readback `e4b394534254555b12ea4c2f1dd53de11fe7fdd9`.
Standard crypto/aes AES256 + cipher.NewGCMWithRandomNonce, random96-bit nonce/tag128
embedded by standard AEAD, bounded canonical base64 envelope [v1,KeyID16,nonce+ciphertext+tag].
AAD length-delimited domain/version/algorithm + stable DB/Namespace/Collection/
Record/Field IDs + logical codec/type contract and key identity; no revision/TTL/name.
Explicit Seal(ctx,collection,preassignedID,path,value) validates typed plaintext before
SQLite admission; Reveal explicit. Protected wrapper contains ciphertext only.
Common single/Tx/Batch executor authenticates all candidate protected values in Go,
validates plaintext, writes ciphertext only. In-flight writer key lease is held across
managed admission/commit; no provider callback under writer. Failed mutation poison
and unknown/no-replay semantics inherited. Fresh authenticated equal logical value
retains original wire/revision (reservation remains spent), metadata/TTL unchanged.
Key-wide independent usage contract is declared, qualification/lifecycle G2 pending;
G1 in-memory test provider is NOT durable/provider-production evidence.

TestProtectedAEADAndMutation: actual Seal/Reveal/persisted CRUD, tested main/WAL/SHM/
lock marker absent, ordinary JSON/formatting opaque; wrong key/tag/nonce/version/
truncation/context/record/field/DB reject; actual wrong-context Insert rejects;
Touch and equal-value no-op preserve ciphertext; ignored failure rolls back prior
Tx insertion. No plaintext bind/temp/index creation path. Uncooperative user code,
RAM zeroization/hostile memory inspection not promised; owned buffers best effort.

Pinned CGO0 `go test . -run 'TestProtected|TestCASNoop|TestBulk|TestTransactions' -count=1 -timeout 30s`: exit0 PASS0.031s.
First test compile failed because one-line test provider struct lacked test counters;
fixed only fixture, subsequent targeted runs PASS. No full suite/reviewer.

## G2 — independent key policy / usage accounting

G1 published/readback `cb73ae516a2141e13b46683da83a63107e1906fe`.
Immutable copied leased snapshot (max64 keys, lease≤1hour), active purpose and historical
DecryptOnly; unknown/disabled material not authorization. Stable KeyID/version may
never refer to different bytes; refresh detects local identity reuse, provider owns
cross-process/restart immutability. Required unprotected DB remains provider-independent.
Refresh resolves outside writer, blocks new protected admissions, context-bounded old
lease drain, validates all retained ciphertext (including expired), then publishes.
Failure retains fail-closed state; successful explicit refresh required, not stale
policy fallback. Initial protected Open performs bounded≤100000 physical-row key/
authentication preflight before Ready; otherwise typed limit/unavailable, no repair.

Seal requests independently durable one-use reservation before encrypt; UUID request,
epoch/key, monotonic attempted seals/bytes and durable flag validated. Engineering
ceiling2^24 attempted seals /2^34 canonical plaintext bytes per key, lower test-provider
budgets, no DB counter/row count/in-memory production budget. Attempt stays spent if
never inserted, rolled back, unknown or DB restarted. Key-wide across isolated writers.
No external IO/callback under managed writer; one codec/provider call remains cooperative.

Synthetic fileUsageProvider is test-only external accounting, separate from DB, flock
serialization and fsync-before-ack, no create-zero on missing/corrupt state. Controlled
same-key two DB writers, rollback, native CommitHook unknown and close/reopen demonstrate
attempts persist. Test re-instantiates provider against existing external file: neither
DB restart nor rollback owns/resets it. Not a production provider or physical power test.
Invalid reservation IDs/epoch/key/durable/counts/error reject before any seal/mutation.
Missing historical key rejects Open even for retained expired ciphertext.

Pinned CGO0 `go test . -run 'TestProtectedExternal|TestProtectedUsage|TestProtectedPolicy|TestProtectedInvalidReservations' -count=1 -timeout 30s`: exit0 PASS0.042s.
Focused CGO1 `go test -race . -run 'TestProtectedExternal|TestProtectedPolicy' -count=1 -timeout 60s`: exit0 PASS1.132s.
Local diagnosis corrected failed-refresh fallback to old usable policy; final regression
proves blocked until successful explicit refresh. gofmt/diff PASS; no full suite/reviewer.

G2 publication preflight found owner docs-only commit5e55e4c (Sprint03 specifications),
no staged overlap/source drift. Inspected diff/AGENTS updates, safe FF preserved G2.
No reset/stash/rebase/force; this does not authorize Sprint03/QA003/releases.

## G3 — rotation primitive, key-use facts, verification and redaction

G2 published/readback `d2854282bb1df1158739c6e8bbf5b0b39b227566`, owner docs-only
parent `5e55e4cb03262501025cd23007bb5098c02c11d5` preserved. Rotation via explicit
RefreshKeys: new active write version, old authorized decrypt-only values retained,
no lazy rewrite/key deletion. Controlled old writer lease held while refresh starts;
new Seal blocked, old in-flight completes, refresh then publishes; new Seal uses new
KeyID, old ciphertext still readable. Focused race confirms this boundary.

KeyUsage bounded snapshot includes live and physically retained expired counts,
format/generation and explicit ExternalDependenciesKnown=false. Zero current rows is
not retirement approval; backups/staging/retention must be reconciled in006/007 and by
Owner. No destructive retirement API. Quick now authenticates bounded protected rows
in the SAME Verify connection/snapshot, Full authenticates actual record checks;
missing key, corruption or exhausted scan never full PASS. No separate callback IO.

Public Database/Collection/Options formatting and Options JSON redacted, key material/
snapshots and Protected formatting remain safe. Metadata-only observer no values/keys.
Synthetic marker absent tested ordinary output/main/WAL/SHM/lock; not arbitrary RAM,
OS snapshots/secure erase. Exact key IDs in authorized KeyUsage local inspection are
not metric labels; derived ciphertext/hash not diagnostics. Buffers best-effort only.

`TestProtectedRotationFenceUsageAndVerification`: controlled leases, historical auth,
old live1/expired1, new active key, no historical removal, Quick/Full auth then real
retained ciphertext tag corruption → both non-PASS. `TestProtectedSafePublicFormatting`
plus G1 marker path prove tested public projections. No process/power crash claim.

Pinned CGO0 `go test . -run 'TestProtectedRotation|TestProtectedSafe|TestVerifyActualRecords|TestR1Verify' -count=1 -timeout 30s`: exit0 PASS0.118s.
CGO1 `go test -race . -run 'TestProtectedRotation' -count=1 -timeout 60s`: exit0 PASS1.061s.
gofmt/diff PASS; no full suite/independent reviewer.

## G4 — integration, lifecycle and step exit / TECHNICAL PASS

G3 published/readback `27af2dc828b3236bddc72163cb51f6519a8c1c2c`.
Root default/unprotected fingerprints preserved; protected logical constraints now
validated before/after crypto, standard/explicit custom codec and whole subtree
support tested. Protected defaults (including inside subtree)/nested protected values/
dynamic positions still reject. Description-only logical edits remain nonstructural.
ReadStored/Open key scan use SQL size guard before copying payload into Go. Ciphertext
size/format/base64 bounds preserved. Close fences/drains crypto leases with bounded
context before owner release, owned material best-effort cleared; post-Close crypto
fails. Health no stale Ready when policy blocked/expired. Seen key-version facts
bounded256 per handle, memory-only hashes, detect reuse even after snapshot removal;
not persisted/logged, provider responsible across restart/processes. Reopen required
if handle history ceiling reached; no silent identity reuse/unbounded growth.

TestProtectedLogicalConstraintsAndSubtree: real protected subtree/custom codec/length
validation, storage/reopen/explicit reveal, denied inner path. Description compatibility
actual Open with edited logical comment; no fingerprint drift. Cancellation before
reserve and while policy lease unavailable, unknown/expired policy, safe Health/Close,
no crypto after Close. TestProtectedNoKeyIdentityReuseAfterRemoval covers dropped-key
local history. Retained normal/protected CRUD/CAS/Batch/TTL/query/rollback pass.

Pinned CGO0 scoped closure (not full suite):
`go test . ./internal/sqlite -run 'TestProtected|TestPublic|TestSchema|TestRegistry|TestManifest|TestTransactions|TestCASNoop|TestBulk|TestR1|TestTTL|TestVerifyActualRecords|TestResource|TestCloseDrainTimeoutRetainsOwnership' -count=1 -timeout 60s`: exit0 PASS root0.333s/engine0.006s.
`go build .`: exit0 PASS. Changed description checks: `go test . -run 'TestProtectedLogical|TestManifest|TestCoreCatalog' -count=1 -timeout 30s`: PASS0.041s.
Final identity-history delta: `go test . -run 'TestProtectedLogical|TestProtectedNoKeyIdentity|TestProtectedPolicy' -count=1 -timeout 30s`: PASS0.025s.
Focused CGO1 `go test -race . -run 'TestProtectedRotation|TestProtectedCancellationClose|TestProtectedExternal' -count=1 -timeout 60s`: PASS1.151s.
Actual root `go list -deps` unchanged: ncruces sole engine, sole IOFabric SDK go-ioerrors,
stdlib crypto only. go.mod/go.sum unchanged, gofmt/diff PASS, no tracked keys/DB/output.
Full normal/race/build matrices and independent cumulative reviewer deferred to prescribed
QA001/002/S-G1, not step qualification/production certification.

Local G4 inspection found description-only logical metadata initially structural;
fixed semantic cleanup and actual Open regression before step publication. No reviewer
cycle. Original/FDN/Sprint01 reports and accepted ADR unchanged. Numeric sizes/limits
engineering policies, no memory secure-erasure/physical power/provider production claim.
No BackupManager/P1/Blind Index/advanced KMS; full re-encryption/retirement workflow
006/007 still deferred. Source verified parent27af2dc plus G4 delta; containing commit
reported after push in next step report/handoff, no invented own hash.

Step **TECHNICAL PASS**, all24 AC. Owner Acceptance **PENDING AT SPRINT LEVEL**.
After G4 commit/push/remote readback proceed only CORE-006 G0 under authorized batch.
