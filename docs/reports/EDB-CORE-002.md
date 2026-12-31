# EDB-CORE-002 — implementation evidence

Date 2026-12-31. Technical IN PROGRESS; Owner Acceptance PENDING AT SPRINT LEVEL.
Prerequisite CORE-001 PASS/report published and read back at
`0ec4a66bb092fd048548d573e62996d38c74ab37` (starting step HEAD).
Same root module/pins/engine, no dependency change or independent reviewer.

## G0 — native index catalog

Explicit versioned IndexSpec in schema, stable IndexID BLOB16 and i_<UUID hex>
physical mapping, _ioedb_indexes authoritative registry, exact DDL verification.
Shared scalarExpression generator for native index/query. Native single/nested/
composite/sort/unique, explicit BINARY/ASCII NOCASE, deterministic bounded partial
conjunctions, AllValues/PresentOnly/NonNullOnly; SQL NULL remains distinct in UNIQUE.
Unsupported containers/projection/collation/operator rejected. No reindex at Open.
Core format now 3 / core.v1+indexes.v1; earlier experimental Core format2 fails
explicitly, never migrated. FDN format1 retained internal tests only.

`GOTOOLCHAIN=go1.27.5 GOWORK=off CGO_ENABLED=0 go test . ./internal/sqlite -run 'TestNativeIndexes|TestIndexDrift|TestPublicLifecycle|TestCoreRejectFoundation|TestCreateOpenLifecycle|TestRejectInvalidCatalog' -count=1 -timeout 60s`: exit0 PASS, root0.023s/engine0.024s.
NativeIndexesConstraintsAndPlan: actual composite NOCASE/partial/nullable/empty
conflicts and preserved prior row; nested/sort DDL, stable reopen IDs, representative
EXPLAIN chooses by_group without hint. IndexDriftAndInvalidDeclarations rejects
missing actual index, invalid path/collation/object key/partial operator. Immutable
same-Tx guard retained from CORE-001 (extended matrix in G3).
C002-AC-01–06 supporting G0 PASS; final full matrix at step exit.
G1 query AST/oracle next. No query/bulk/TTL/P1 claim yet.

## G1 — immutable query AST / independent oracle

G0 published/readback `408bd0d78462f25507868fb881ccc5ba53d843d8`.
Bounded immutable Filter, explicit All, typed snapshotted values, schema-controlled
paths and bound SQL values. Scalar Eq/Ne/In/NotIn/comparison/Between, Boolean and
presence operators, literal prefix/contains/suffix, correlated Any and scalar array
membership. Two-valued missing/null semantics guard each scalar predicate; Ne is
not Not(Eq). Array traversal bounded, nested Any rejected, no multikey claims.
Execution/scan/result policy and visibility seam finalized in G2.

`go test . -run TestQueryIndependentOracle -count=1 -timeout 60s` on pinned CGO0
first FAIL: missing nullable property became null after catalog serialization.
Cause: absent RawMessage Default encoded as null and decoded as an explicit null
default. Fixed descriptor Default omitempty; no default remains absent, explicit
static defaults unchanged. This corrects predecessor behavior; original CORE-001
report preserved, later cumulative finding recorded here. No user DB migration.
New assertion checks public Insert result presence against source fixture.
Corrected `GOTOOLCHAIN=go1.27.5 GOWORK=off CGO_ENABLED=0 go test . -run 'TestQueryIndependentOracle|TestPublic|TestSchema' -count=1 -timeout 60s`: exit0 PASS (0.023s).
Independent Go predicates across 5 records / 17 cases cover nullable/missing/zero,
false, Boolean complements, empty lists/And/Or, inclusive bounds, literal wildcard,
injection values and correlated same-element arrays. Invalid paths/types/null
operands/nested traversal rejected. C002-AC-08–11 PASS; AC-07 execution guards G2.

## G2 — bounded results / keyset cursor

G1 published/readback `b0ec7fd5f930e550036e4f772e8ce5966b98a8d3`.
Find page/lookahead, exact FindOne (independent of user Limit), deterministic First,
ExistsWhere, Count and detached page Iterate; ID default order and tie-breaker.
Qualified required non-null scalar sorts, lexicographic direction/collation-aware
cursor; optional/mixed-type sort rejected. Cursor binds format/DB/collection/
generation/schema/query/filter/sort; bounded base64 JSON carries typed last tuple,
not authorization/confidentiality. Each page a new snapshot, no Tx held between.
Explicit AllowScan for nonqualified filter/sort/substring/array work; deadlines
bound work, limit rows1–1000 and result bytes1MiB; no hard scanned-row claim.
`GOTOOLCHAIN=go1.27.5 GOWORK=off CGO_ENABLED=0 go test . -run 'TestQueryPagesAndResults|TestQueryIndependentOracle' -count=1 -timeout 60s`: exit0 PASS (0.010s).
Static multi-page Go ordering oracle, default ID order, malformed/query-mismatch
cursor, optional sort/implicit scan rejects, FindOne zero/one/many, Count/Iterate,
actual cancellation; prior injection/truth-table/array oracle retained.
C002-AC-07,12–15 supporting PASS. TTL visibility seam remains outside user AST;
no TTL declarations enabled until004. G3 Tx/CAS/observer next.

## G3 — pinned Tx / CAS / outcomes / observer

G2 published/readback `cb6849f2aee3383abb689cfd59be67d8aac8860c`.
ReadTx/WriteTx callback pinned connection, scoped context and sealed Bind, same-DB
multi-collection/namespace. Reject detectable nested/ordinary reentry, cross-DB,
wrong context/concurrent/closed scope; callback pure/bounded, no goroutine-local
magic or external IO. Mutation failure poisons Tx even when ignored; negative read
may be handled. Generation/non-reused UUID revision, guard before no-op, immutable
checks/current values inside writer; canonical no-op preserves metadata.
Outcome NotApplied/Committed/Unknown, no replay. Test-only native CommitHook veto
at actual COMMIT demonstrates conservative Unknown + withdrawn admission/no event;
not a physical IO/power fault. One nonblocking metadata-only channel handoff outside
writer after known commit, nil no-op default; full/closed consumer drops observable,
never changes durable result or launches callback/worker. No Watch/durable audit.

`GOTOOLCHAIN=go1.27.5 GOWORK=off CGO_ENABLED=0 go test . -run 'TestTransactions|TestCASNoop|TestTransactionCommitUnknown' -count=1 -timeout 60s`: exit0 PASS (0.010s).
Same selector CGO_ENABLED=1 `go test -race . ... -timeout 90s`: PASS.
Actual snapshot while separate writer commits, read-your-writes, multi-collection
rollback after ignored duplicate, escaped handle, nested/reentry/read escalation,
8 controlled competing CAS (one winner), no-op/no event and closed-observer safe
handoff. C002-AC-16–21 supporting PASS. G4 bulk/GetOrCreate next.
