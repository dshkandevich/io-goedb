# EDB-CORE-004 — implementation evidence

Date2026-12-31. Technical IN PROGRESS; Owner Acceptance PENDING AT SPRINT LEVEL.
Prerequisite CORE-003 published PASS/readback `b16c53f6de7c3a91d0cd1a937331118c8b926079`,
starting step HEAD. Same engine/root/pins, no dependencies/P1/adapters/reviewer.

## G0 — persisted policies / explicit clock / absolute deadline

Core format4 / required ttl.v1, no upgrade of prior experimental Core3.
Versioned Optional(default)/Required/Disabled, explicit default/min/max/lifetime,
absolute UTC microseconds and native expiry index. Immutable builder/catalog checks.
Clock observations wall/monotonic elapsed/trusted; nondecreasing effective time,
bounded skew1s default, discontinuity sticky uncertain until explicit reauthorization.
Strict requires explicit injected trusted source; system baseline assumes OS time.
No persisted floor/attestation or universal protection from DB+clock rollback; application
reestablishes trust after restart/restore. No host clock changes in fixtures.

G0 includes minimum visibility/expiry enforcement needed to avoid publishing Ready
with weakened TTL declarations; fuller G1 matrix follows. Relative deadline calculated
inside writer, mutually exclusive explicit options, no hidden reset/renewal.
`GOTOOLCHAIN=go1.27.5 GOWORK=off CGO_ENABLED=0 go test . -run 'TestPublicLifecycle|TestCoreCatalogBindings|TestResourceOptions' -count=1 -timeout 60s`: PASS0.023s.
`go test . -run TestTTL -count=1 -timeout 60s`: PASS0.011s; default absolute expiry,
before/at deadline, read/replace/reopen no reset, invalid precision/options, jump
uncertainty/reauthorization, CAS Touch/Set/Clear and read-path visibility supporting
C004-AC-01–05. G1 complete boundary/strict/queued/snapshot checks next.

## G1 — central visibility / scoped time / expiry CAS

G0 published/readback SHA appended below. One operation time on ordinary Get/Find/
Count/GetMany, mandatory SQL expiry outside Boolean AST; bound ReadTx freezes first
reference time, strict collection rejects historical snapshot, ordinary strict
GetMany fresh bounded snapshot. Write temporal guards inside admitted Tx, fresh time
per mutation. Touch/Set/Clear CAS preserve CreatedAt/payload, change revision/time only
when expiry changes. No expired Touch/Replace/Delete/Consume revival.
`GOTOOLCHAIN=go1.27.5 GOWORK=off CGO_ENABLED=0 go test . -run 'TestTTL|TestBulk|TestCriticalPressure|TestBoundedNative' -count=1 -timeout 60s`: exit0 PASS0.036s.
Boundary/default/explicit override/null expiry/reopen; all read APIs and NOT query;
strict untrusted read/mutation denial, point-time snapshot, required/disabled reject,
queued writer relative deadline based on admission time. Clock health observes trust,
monotonic elapsed regression/discontinuity, provider panic sanitized. C004-AC-06–10
supporting PASS. Reuse/Consume concurrency and cleanup G2/G3 next.

G0 published/readback `db5cd371315e3e209f441e7bfe4f54301a993905`.

## G2 — exact expired conflicts / atomic Consume

G1 publication SHA appended below. Shared executor evaluates exact primary and every
native unique tuple conflict in same Tx, identical collation/presence/partial rules.
Only truly expired conflicts removed with current revision/expiry/clock recheck;
16-conflict + configured count/bytes budget, live/ambiguous/uncertain/budget failure
aborts. Candidate and deletes same transaction; native UNIQUE final authority.
New incarnation fresh creation/revision, old CAS invalid. Consume same delete guard,
returns payload only after known commit, failed/unknown zero result/no replay.
`GOTOOLCHAIN=go1.27.5 GOWORK=off CGO_ENABLED=0 go test . -run 'TestTTLReuse|TestTTLNativeUnique|TestConcurrentUnique|TestPublicCRUD' -count=1 -timeout 60s`: PASS0.018s.
Expired primary reuse/stale token, 8 concurrent Consume one winner, multiple native
unique/NOCASE/partial/null policy, live competing unique conflict preserves expired
and live rows (physical same-Tx rollback checked). No external exactly-once/restore
revocation claim. C004-AC-11–15 supporting PASS; cleanup G3 next.

G1 published/readback `242063a9452b59a484e10fb4b59529186221a429`.

## G3 — indexed bounded cleanup / opt-in single worker

G2 publication SHA appended below. Native system expiry index `(expires_at,id)`
with static nullable predicate, bounded ordered SELECT LIMIT (no optional DELETE
ORDER BY LIMIT). One same-writer transaction selects and rechecks expiry/revision
through common executor; failure/unknown no successful count. Round-robin collections,
count/bytes/time bound, release writer between chunks. Worker only explicit Interval>0,
zero default disables automatic scheduler; immediate bounded startup pass then timer,
cooperative cancellation/drain before native/owner release. No per-record goroutines.
Known committed deleted/selected oldest lag/last success/duration; ClockReady in health.
Observer safe metadata Reason Expired only on confirmed physical deletion, no deadline
crossing event. Not durable audit/revocation/secure erase.
`GOTOOLCHAIN=go1.27.5 GOWORK=off CGO_ENABLED=0 go test . -run 'TestTTLIndexedCleanup|TestTTL|TestPublicLifecycle' -count=1 -timeout 60s`: PASS0.038s.
Native expiry EXPLAIN uses system index, bounded one-row cleanup leaves touched live
row, committed Expired metadata/count, explicit worker startup on reopen and observed
Close/done no worker leak. C004-AC-16–20 supporting PASS. G4 integrity/integration next.

G2 published/readback `37044f430e0ee3e7d9c4b1475375830795c17b08`.
