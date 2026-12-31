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
