# EDB-CORE-002 — implementation evidence

Date 2026-12-31. Technical PASS; Owner Acceptance PENDING AT SPRINT LEVEL.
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

## G4 — bulk / GetOrCreate / step exit

G3 published/readback SHA in following Git provenance. GetMany same ReadTx/input
order/duplicate reads/per-key missing; real integrity/IO errors abort. Typed prepared
Operation + atomic ordered Batch, InsertMany/ReplaceMany/DeleteMany share applyMutation,
bounded128 operations/1MiB/managed deadline, no chunks. Duplicate targets rejected;
sequential dependencies use explicit WriteTx. Safe BatchError zero-based ordinal,
including typed native constraint failure. Results discarded on rollback/unknown.
GetOrCreate by ID or declared unique tuple in same admitted writer Tx/native
constraint authority, unchanged existing result, supplied static default (no callback).
Partial unique lookup currently supports Eq conjunction membership; other partial
lookup terms explicitly reject, native declarations remain enforced. No TTL reuse
claim before004. Root graph/pins unchanged, no P1 or next sprint code.

Checks:
- Pinned CGO0 `go test . -run 'TestBulk|TestConcurrentUnique' -count=1 -timeout 60s`: exit0 PASS0.009s.
- Scoped closure `go test . ./internal/sqlite -run 'TestBulk|TestConcurrentUnique|TestTransactions|TestCASNoop|TestTransactionCommitUnknown|TestQuery|TestNativeIndexes|TestIndexDrift|TestPublic|TestSchema|TestRegistry|TestManifest|TestCore|TestCreateOpenLifecycle|TestWriterCancellationAndPanicRollback' -count=1 -timeout 60s`: exit0 PASS root0.085s/engine0.021s.
- Added native BatchError ordinal/rollback and cross-DB/handled missing/panic scoped checks: `go test . -run 'TestBulkNativeConstraintOperationIndex|TestTransactionCrossDB' -count=1 -timeout 60s`: exit0 PASS0.010s.
- `go build .` CGO0 PASS; gofmt/diff PASS. One focused G3 race PASS1.089s, no per-step full regression/reviewer.
All commands use GOTOOLCHAIN=go1.27.5 GOWORK=off; source fixture only, no infrastructure.

## Final AC matrix — 27 unique AC

| ID | Status | Evidence |
| --- | --- | --- |
| C002-AC-01 | PASS | IndexSpec/IndexID registry, NativeIndexesConstraintsAndPlan reopen |
| C002-AC-02 | PASS | shared scalarExpression, exact catalog/DDL, IndexDriftAndInvalidDeclarations |
| C002-AC-03 | PASS | NativeIndexesConstraintsAndPlan actual EXPLAIN by_group, nested/composite/sort DDL |
| C002-AC-04 | PASS | NativeIndexesConstraintsAndPlan native partial composite NOCASE, null/missing/empty |
| C002-AC-05 | PASS | WithIndexes bounded deterministic terms/capabilities; invalid path/object/collation/operator rejects |
| C002-AC-06 | PASS | Native conflicts/native Batch rollback; retained same-Tx immutable guard incl presence/hash |
| C002-AC-07 | PASS | compileFilter bounds/typed paths/binds; Find explicit scan/deadline/limits; TTL inactive seam |
| C002-AC-08 | PASS | QueryIndependentOracle scalar/list/logic/presence/inclusive/empty semantics |
| C002-AC-09 | PASS | 5-state oracle null/missing/zero/false/empty, Ne vs Not(Eq) |
| C002-AC-10 | PASS | literal wildcard/injection/string oracle; correlated Any and ContainsElement |
| C002-AC-11 | PASS | independent Go predicate oracle against real SQLite; invalid operand/path cases |
| C002-AC-12 | PASS | QueryPagesAndResults Get/Exists/Find/One/First/Count/Iterate, no implicit count |
| C002-AC-13 | PASS | static ordering oracle/default ID; stable tie-break; optional sort reject |
| C002-AC-14 | PASS | cursorData binding/version/typed tuple; malformed/mismatch rejection, size limits |
| C002-AC-15 | PASS | static multi-page oracle, new snapshots; cancellation and injection checks |
| C002-AC-16 | PASS | TransactionsSnapshotPoisonAndScope; CrossDBPanicAndExpectedMissing; scoped Bind |
| C002-AC-17 | PASS | ignored mutation poisons, actual rollback/snapshot; retained writer cancellation/panic |
| C002-AC-18 | PASS | PublicCRUDIsolationCASReopen ABA/generation; CASNoopConcurrentAndObserver one winner |
| C002-AC-19 | PASS | canonical no-op preserves revision/time/no event; guard and full immutable/native constraints |
| C002-AC-20 | PASS | TransactionCommitUnknownNoReplay native commit-hook veto, no callback replay/event; known rollback/commit |
| C002-AC-21 | PASS | frozen MutationContext; nonblocking safe CommitMetadata outside writer, closed/full drop counter |
| C002-AC-22 | PASS | BulkSnapshotOrderAtomicAndGetOrCreate GetMany snapshot/input duplicates/per-key missing/errors |
| C002-AC-23 | PASS | typed Operation/Batch and Many common executor/guards; duplicate targets reject |
| C002-AC-24 | PASS | native/guard second member rollback + safe ordinal, bounded count/bytes/deadline, no chunking |
| C002-AC-25 | PASS | ID/declared unique GetOrCreate under writer; existing unchanged, no lazy callback |
| C002-AC-26 | PASS | ConcurrentUniqueGetOrCreate 8 writers one created row; 8 CAS one winner, Tx multi-collection rollback |
| C002-AC-27 | PASS | scoped closure/build/retained engine guards, pins/graph unchanged, report and checkpoint publication |

## Git / limitations / next action

Technical **PASS**, G0–G4 /27 AC. Owner Acceptance **PENDING AT SPRINT LEVEL**.
Starting step `0ec4a66bb092fd048548d573e62996d38c74ab37`.
G0 `408bd0d78462f25507868fb881ccc5ba53d843d8`,
G1 `b0ec7fd5f930e550036e4f772e8ce5966b98a8d3`,
G2 `cb6849f2aee3383abb689cfd59be67d8aac8860c`; G3 exact SHA appended below.
G4 containing SHA confirmed in next report/handoff, no invented own hash.
No format migration/public stability/arm64 native/production claim. Current format3;
old experimental Core2 rejected. Query LIMIT is result budget, cooperative context
bounds work; no hard scanned rows or goroutine-local detection/uncooperative callback
termination. Observer channel best effort, no durable audit or external callback.
Missing-default predecessor defect found/fixed G1, original step report preserved.
No accepted ADR modified. ADR031–059/153–159/169–188/190–191/207 applied.
After confirmed G4 publication proceed CORE-003 G0; no intermediate owner gate.

G3 confirmed published/readback `590ac03e377d39a838d55fe8557e483a655840fc`.
