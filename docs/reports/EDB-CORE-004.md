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
