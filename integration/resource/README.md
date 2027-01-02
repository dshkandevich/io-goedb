# ioEDB resource — BLOCKED

G0 module isolation/actual canonical SDK compile only; **no functional persistence adapter is delivered**. Qualified SDK `gitlab.p0w.ru/adm/go-libs/go-ioresource v0.1.0`, commit `3de12c8833637eb48a7204855cc404e20f3690ee`. Root source candidate documented in go.mod.

`TestReleasedStatusGenerationRoundtripBlocker` reproduces an ordinary public ReplaceDefinition result that public RestoreResource rejects: Generation=2, preserved Status.ObservedGeneration=1. Positive generation-1 restore succeeds; same-value SetStatus does not repair it. The diagnostic passing means the incompatibility is present, not that integration works.

CORE-008 G3 AC-15/18/19 cannot PASS without separate upstream contract resolution/qualified release and Owner-approved pin/resume. Do not clear Status, rewrite observed generation, use unsafe reflection, or claim generic JSON captures private immutable fields. No upstream edits, tags or automatic workaround. See [step report](../../docs/reports/EDB-CORE-008.md).
