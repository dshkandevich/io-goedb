# ioEDB telemetry

Opt-in nested module; SDK go-iosignal v0.2.9, root source candidate `4c0ca6fdc0a72bb926f2f0701517b05664af48ba`. Bounded best-effort API implemented. No global initialization.

Pass caller-owned IOSignal Runtime to `New`, wire `Observer()` into root Options. Call `Outcome` after an operation with fixed category/actual outcome. Nil runtime is disabled. Never close Observer; stop DB before adapter. `Close(ctx)` bounds waiter, may discard pending samples; an uncooperative external exporter may retain one dispatcher. No ID/name/path/error/value/correlation projection, no replay, durable audit or Watch. Root and adapter drop counts describe different queues.
