# ioEDB runtime

Opt-in nested module; SDK go-ioruntime v0.1.1, root source candidate `4c0ca6fdc0a72bb926f2f0701517b05664af48ba`. API implemented and exercised with native DB fixtures. No global initialization.

`New(factory)` returns an ioruntime Component and Drainer. Factory only opens an existing DB, is cancellation-cooperative and cleans partial failed initialization. Do not retain/use a DB after drain; root admission rejects it. A failed Close retains ownership for explicit retry. Order application users before DB before providers/telemetry at shutdown. `RestartChange` rejects all in-place root option changes; no implicit maintenance or DB replacement.
