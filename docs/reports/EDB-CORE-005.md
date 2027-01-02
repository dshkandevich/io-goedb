# EDB-CORE-005 — Security, Protected Fields & Key Policy

2027-01-02. **IN PROGRESS — G0 schema/security baseline implemented**.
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
| C005-AC-04 | PARTIAL | opaque representation tested G0; deliberate reveal G1 pending |
| C005-AC-05 | PASS | actual protected predicates/index/sort/inner paths/dynamic positions reject |
| C005-AC-06 | NOT_RUN | G1 pending |
| C005-AC-07 | NOT_RUN | G1 pending |
| C005-AC-08 | NOT_RUN | G1 pending |
| C005-AC-09 | NOT_RUN | G1 pending |
| C005-AC-10 | NOT_RUN | G1 pending |
| C005-AC-11 | NOT_RUN | G2 pending |
| C005-AC-12 | NOT_RUN | G2 pending |
| C005-AC-13 | NOT_RUN | G2 pending |
| C005-AC-14 | NOT_RUN | G2 pending |
| C005-AC-15 | NOT_RUN | G2 pending |
| C005-AC-16 | NOT_RUN | G3 pending |
| C005-AC-17 | NOT_RUN | G3 pending |
| C005-AC-18 | NOT_RUN | G3 pending |
| C005-AC-19 | NOT_RUN | G3 pending |
| C005-AC-20 | NOT_RUN | G3 pending |
| C005-AC-21 | NOT_RUN | G4 pending |
| C005-AC-22 | NOT_RUN | G4 pending |
| C005-AC-23 | NOT_RUN | G4 pending |
| C005-AC-24 | NOT_RUN | G4 pending |
