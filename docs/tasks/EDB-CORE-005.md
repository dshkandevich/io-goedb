# EDB-CORE-005 — Security, Protected Fields & Key Policy (Sprint 02 / step 02.1)

Date: 2026-12-31. Status: **TECHNICAL PASS / G0–G4 / 24 AC / PENDING AT SPRINT LEVEL**. Parent batch: [EDB-SPRINT-002](EDB-SPRINT-002.md). This is an execution specification; accepted ADR remain authoritative. Exact API signatures may be selected within their contracts; document design choices and avoid public stability or production readiness claims.

## Goal and prerequisite
Prerequisite EDB-SPRINT-001 technical PASS / OWNER ACCEPTED. Use its actual public API, schema, codec, mutation and maintenance boundary. Implement standard authenticated protected-field storage and explicit access, key lifecycle primitives and security hardening without creating IAM, Vault or second storage engine.

## Normative references
[Foundation §§27, 38–40](../architecture/EDB-FOUNDATION-DESIGN.md), ADR-100–109, 101, 145–150, 152–159, 169–178, 187, 198, 207–208; [ADR register](../architecture/ADR-REGISTER.md).

## Implementation boundary
Scope: schema-declared scalar or explicitly whole subtree protected value, typed explicit reveal, standard AES-256-GCM selected for P0 implementation subject to actual Go API and verified nonce/key usage policy; key provider contract independently qualified, no remote access under writer. No plaintext fallback, deterministic encryption, Blind Index (P1-005), advanced KMS/TPM/envelope/large rotation (P1-006), full-file encryption, auth/password system, automatic secret reference resolution or durable audit. Bounded offline re-encryption requires verified backup and migration contract in 006/007; implement only policy/primitive in this step. No guessing missing providers or enabling unqualified production writes.

## Checkpoints and acceptance criteria

### G0 — Security baseline and protected schema

| ID | Required acceptance evidence |
| --- | --- |
| C005-AC-01 | Pre-sync accepted Sprint 01; record actual public contracts and threat model: cooperative local owner, file/process/app trust, no host/same-UID/DB rollback protection, no universal confidentiality of ordinary data. |
| C005-AC-02 | Check private root/main/lock/sidecars/temp paths, bounded resource input and driver hardening, no raw public SQL/query bypass/load-extension; preserve typed errors/no secret-bearing cause exposure. |
| C005-AC-03 | Declare protected-field logical type, stable FieldID, key purpose, versioned ciphertext format, presence/null and size policy in schema/manifest/catalog; incompatible key/codec required capability rejects Open. |
| C005-AC-04 | Normal typed reads return explicit opaque protected representation (not plaintext or misleading zero value); deliberate reveal accessor requires authorized provider; no implicit formatting/JSON/string reveal. |
| C005-AC-05 | Unsupported arbitrary dynamic array positions, protected-field query/index/sort/unique declarations or raw inner paths fail before Ready; no Blind Index or automatic secret URI/network resolution. |

### G1 — AEAD and canonical binding

| ID | Required acceptance evidence |
| --- | --- |
| C005-AC-06 | Use standard Go AEAD, documented 256-bit key, random CSPRNG nonce/tag format and bounded versioned envelope, only allowed algorithm; reject malformed/incorrect length/unsupported version and oversized ciphertext without uncontrolled allocation. |
| C005-AC-07 | Canonical length-delimited domain/version-separated AAD binds Database/Namespace/Collection/Record/Field IDs, logical codec/type version, encryption format/algorithm/key identity; no mutable revision/TTL/name binding, no attacker-supplied arbitrary AAD. |
| C005-AC-08 | Validate logical plaintext before seal and after authenticated decrypt; seal before SQLite bind/mutation/index, no plaintext temp/SQL/WAL/index; nonce never generated from record ID/time/revision. |
| C005-AC-09 | Write path common Tx/CAS/validation; unchanged ciphertext preserved where same context permits, explicit replacement/removal valid; failure poisons/rolls back, known vs unknown outcomes unchanged, no observer on rollback/unknown. |
| C005-AC-10 | Real roundtrip tamper/wrong key/tag/nonce/AAD/envelope and cross-record/field/DB substitution tests reject with sanitized typed errors; TTL Touch/metadata update does not invalidate compatible ciphertext. |

### G2 — Key provider and independent usage accounting

| ID | Required acceptance evidence |
| --- | --- |
| C005-AC-11 | Explicit immutable injected KeyProvider/keyring snapshot, active/historical/decrypt-only/disabled policy, stable key version never reused for different bytes; independent key purpose/domain and lifetime; no raw key persisted or fallback. |
| C005-AC-12 | Resolve/freeze required policy/material before writer admission, no external IO/reentrant callback while holding writer; no newly admitted use of expired/revoked/retired write snapshot, documented in-flight/drain/refresh fencing. |
| C005-AC-13 | Bound key-wide nonce usage and bytes/attempts per selected AEAD, with conservative operational ceiling; external durable reservation or independently durable key version contract covering writers/clones/rollback/unknown; not DB row count or in-memory counter. |
| C005-AC-14 | Reserve/consume budget for attempted seals including rollback/unknown, never restore it from database; reject exhausted/unknown/invalid reservations. Controlled synthetic external provider proves behaviour across restart and same key across isolated writers, no production provider claim. |
| C005-AC-15 | Protected normal Open fails closed without required active/historical keys (including retained expired ciphertext when needed); bounded safe metadata Inspect permitted, independent unprotected DB works normally. |

### G3 — Rotation primitive, diagnostics and data safety

| ID | Required acceptance evidence |
| --- | --- |
| C005-AC-16 | Explicit active-write key transition under coordinated admission fences old writer policy; new writes use new version, old values remain readable only with authorized history; no lazy rewrite/no automatic key deletion. |
| C005-AC-17 | Track key-use dependency facts for live/expired records and current format; document backup/staging/retention dependencies and retirement not inferred from zero current rows (full verified re-encryption and retirement workflow CORE-007). |
| C005-AC-18 | Key-aware Quick/Full verification authenticates applicable ciphertext under authorized keys; missing/unauthorized historical key -> NOT_CHECKED or FAIL per applicable requirement, not full verified. |
| C005-AC-19 | Safe errors/telemetry/events/descriptors/std formatting/logging and exported diagnostics use bounded allowlisted metadata; no plaintext or key material, protected hash leakage considered; memory clearing best effort only. |
| C005-AC-20 | Synthetic high-entropy marker test proves no marker in ordinary returned records/JSON, known database/main/WAL/temp and captured diagnostic output along tested path; no claim of arbitrary memory/OS snapshot or secure erase protection. |

### G4 — Core integration and step exit

| ID | Required acceptance evidence |
| --- | --- |
| C005-AC-21 | Regression of protected/unprotected CRUD/CAS/Batch/TTL/query/rollback and concurrent rotation fencing; unchanged fields/no-op preserve sealed value under valid policy. |
| C005-AC-22 | Provider failure, budget exhaustion, cancelled admission, unsupported representation, wrong key and corruption produce safe typed errors and no partial mutation; restore/accounting full workflow carried to 006/007/QA-002. |
| C005-AC-23 | Document actual supported schema/API, algorithm/envelope/AAD/version, key usage/reservation, explicit reveal, format compatibility, threat/limits and deferred full rotation; no stable API/release/security certification claim. |
| C005-AC-24 | Focused build/tests, no hidden dependency or P1 code; step report all AC and published source candidate; next only CORE-006. |

**Total: 5 checkpoints, 24 AC.**

## Execution and evidence
- Execute only after explicit launch of [EDB-SPRINT-002](EDB-SPRINT-002.md) and accepted Sprint 01. The launch covers six ordered steps, not Sprint 03. Read synchronized AGENTS.md, applicable ADR, current Sprint 01 acceptance and previous step report/actual source. Retain accepted root module, pins and engine; changes require owner decision. No production service/data, VM provisioning, privilege or unapproved network/host changes. Qualified existing published IOFabric packages may be resolved through normal authorized module access for CORE-008 only; no upstream edits.
- At each checkpoint: focused deterministic positive/negative checks, changed-scope compile/format/diff, relevant AC evidence, atomic commit/push/readback for logical changes. No repeated broad regression or reviewer per step; QA-001/002 perform distinct required final sprint verification; targeted race where changed concurrency warrants. Use retained tests/synthetic owned temp dirs, safe bounded fault seams and explicit timeouts; no fake PASS, no destructive tests on shared/retained storage. Record actual commands/exit, test identifiers, observed vs expected, limitations and SHA; never secrets or large artifacts in Git.
- At step exit: publish separate report with EVERY assigned AC, checkpoints, technical status, prerequisite/prior commit, exact candidate/pins, changed paths, ADR coverage, tests and deferred boundaries; update roadmap/TZ/docs, commit/push/readback. Owner Acceptance PENDING AT SPRINT LEVEL; published technical PASS authorizes next step under batch launch. Mandatory failure after focused correction stops dependent work; publish honest findings; no skipped mandatory AC counted as PASS. No separate independent review or repeated full suite; no next sprint, tag or release.

## Deliverables and step exit
Protected schema/codec and explicit reveal API, injected key policy/usage primitive, atomic encrypted writes, restrictive query checks and key-aware integrity; persistent synthetic negative tests and developer docs.

Report: `docs/reports/EDB-CORE-005.md` (created by executor, not a pre-existing report). Step technical PASS requires applicable mandatory AC and confirmed publication; not release or independent Owner Acceptance. Preserve historical reports; later regressions recorded in QA/sprint report.

[Complete implementation report](../reports/EDB-CORE-005.md). Publication verified before CORE-006. Owner Acceptance PENDING AT SPRINT LEVEL.
