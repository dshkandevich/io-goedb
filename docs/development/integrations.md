# IOFabric integration compatibility — CORE-008

G0: five independent nested modules. Published canonical SDK source was inspected: README, public contracts, go.mod and LICENSE. All declare Go 1.26; IOSignal requests toolchain 1.27.0; candidate uses go1.27.5. No upstream checkout is modified. Local IOSignal WIP is excluded; immutable canonical module cache is used.

| Module | Release | Commit | Zip checksum | go.mod checksum | License |
| --- | --- | --- | --- | --- | --- |
| `gitlab.p0w.ru/adm/go-libs/go-iohealth` | `v0.1.0` | `c0000327cfbff8359c657e9a3bbfaf238937870f` | `h1:KnT+kEaCRUm1xZYr8WizMLjeUtu4x8G2VDJuqNbsVIM=` | `h1:G39ZK12Fz8F0cRvACV6hBA6F8D2in/eidOZcXlc1Vbc=` | MIT |
| `gitlab.p0w.ru/adm/go-libs/go-ioruntime` | `v0.1.1` | `45d00e6a6c2ce01dcd5b0505f31f8a3b1772fb10` | `h1:orFXxDvkiNT3o6kkZCrFoY1x/m/R7QXWnpQNiti3Hw0=` | `h1:jq128zwUyy589pQn+CRyBbxCefvKtgazxCYiq/aiGIA=` | MIT |
| `gitlab.p0w.ru/adm/go-libs/go-iosignal` | `v0.2.9` | `59029ad590d7526fa40f32074789b13c9d009307` | `h1:ArB6jq4/+miPDbpIEqqVXiDmG6ltqo+Lqe1MpqIikxc=` | `h1:JNisVcWQ9Ht5T3Circ+jEFjs5iIR3wR6LBGsh/N7wcQ=` | MIT |
| `gitlab.p0w.ru/adm/go-libs/go-ioresource` | `v0.1.0` | `3de12c8833637eb48a7204855cc404e20f3690ee` | `h1:Vyr7dKvgIS+MTp2ev49pinWpC2RjfXQbZnsrPh0yFZg=` | `h1:Eb/alKloueiyC2e/ssKL91lJTIEYTf8H2mXNSP4SbVY=` | MIT |
| `gitlab.p0w.ru/adm/go-libs/go-iosecrets` | `v0.1.0` | `1c6ee93b1b3e43a7029e89350e68d038c72265ac` | `h1:V6TRS24lrWvq5YRkhmzeAAJezlrtCqy7uB0Zayj2bVs=` | `h1:zYwaxJ+wDufosDfkgWCpsnJEMNTdbC/mY1A8fKl0x9I=` | MIT |
| `gitlab.p0w.ru/adm/go-libs/go-ioconfig` | `v0.1.1` | `b323799290bcc199c3e03aa032d4f73b1e19636c` | `h1:d/VpK7kxcamMpEOYXH/lcL0B/Cj7ruXyoag/96WwGBU=` | `h1:ft0sM9GCvXTDtOeaCfpljTX/fZFTiIRd8Eb5gxwpphk=` | MIT |

Root candidate `github.com/dshkandevich/io-goedb v0.0.0-20270102154227-4c0ca6fdc0a7`, commit `4c0ca6fdc0a72bb926f2f0701517b05664af48ba`, zip `h1:H/of8ufypP2xNZ3zT4JPBkBhmnvRKlQMkmydcZEOOAU=`, go.mod `h1:2kQi3pHvVJ20H7G48jRv+DtTamYXIlAv9YUlBPBLxWQ=` actually downloaded from the canonical repository; this is source candidate resolution, not release qualification. No fictional v0.1.0 or tags. Publish root release before adapter releases; actual cold release/security/license inventory gates remain QA-004/REL-001. MIT notices remain in SDK distributions.

Import direction is adapter → root/SDK. Root go.mod/go.sum remain byte-identical. No init or registry side effects. Each module has its own tests/docs/sums. Isolated compile and combined temporary consumer compile passed with CGO_ENABLED=0. Combined MVS selects IOSignal v0.2.9 (runtime alone requests v0.1.0), IOErrors v0.1.1, x/sys v0.51.0; actual runtime package compiles at that selection. External temporary consumer replace directives select only current adapter candidates; no replace/go.work is tracked. Root itself is a downloaded source candidate. Broader lifecycle/typed adapter behavior is qualified in following checkpoints.

Application owns IAM, workflow, durable receipts/outbox, and remote artifact transport. No mandatory corresponding dependency. Probe liveness describes process; database readiness is a separate required/optional application policy. Telemetry is best effort, never durable audit. No automatic Create, migration, restore or key discovery.

## Delivery status and blocker

CORE-008 **TECHNICAL BLOCKED**, G0–G2 qualified only. Health/runtime/telemetry/config API examples are implemented with focused native tests; resource/secrets modules are isolation scaffolds, **not five functional adapters**. Native testkit and full typed combined application consumers are pending. Published-source package compile is not functional acceptance or cold release proof.

Resource v0.1.0 ordinary ReplaceDefinition preserves Status while incrementing Generation; RestoreResource rejects that exact state (present observedGeneration differs from new Generation). Retained `integration/resource/compatibility_test.go` proves the inconsistency. [B-008-01 and full evidence](../reports/EDB-CORE-008.md). Separate upstream contract/release and exact Owner pin/resume decision required. No incomplete Resource store or semantic workaround delivered; QA-001/002 and final review have not started. Root required pins unchanged.

Canonical remote tag readback at blocked handoff: `git ls-remote ssh://git@gitlab.p0w.ru/adm/go-libs/go-iosecrets.git refs/tags/v0.1.0 'refs/tags/v0.1.0^{}'` returned annotated tag `86e8e9a0a288cf4d2f05d121263a35925569ae87`, peeled release commit `1c6ee93b1b3e43a7029e89350e68d038c72265ac`; ioconfig canonical v0.1.1 returned annotated tag `ad806ec09712b1873526519c2a7e783244a30e5c`, peeled `b323799290bcc199c3e03aa032d4f73b1e19636c`. This confirms matrix release commits independently of local mirror tags/cache metadata without Origin. No upstream refs/files changed.
