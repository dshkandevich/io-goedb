# ioEDB health

Opt-in nested module; SDK go-iohealth v0.1.0, root source candidate `4c0ca6fdc0a72bb926f2f0701517b05664af48ba`. API implemented and exercised with native DB fixtures. No global initialization.

Use `Check(name, acquire, required, timeout)` and register the returned CheckSpec in the application-owned iohealth Engine. Acquire is a nonblocking handle snapshot. DB fault affects readiness, never process liveness. Timeout ≤5s. No detail errors leave the boundary.
