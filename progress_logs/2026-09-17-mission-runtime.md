# 2026-09-17: Declarative mission command authority

Implemented in the isolated `work/mission-runtime-20260917` worktree from
baseline `f9297ac`, alongside separate Restoration/Warmind mission work.
No emulator, server process, package extraction or client patch was used.

The shared JavaScript host previously embedded mission names and objective
allowlists directly in `runtime.go`. Added `Definition`, `CommandCapability`
and `OpenDefinition` so trusted adapters can declare supported named operations
without modifying the host for every new mission. Existing scripts keep
`ctx.on`, durable `ctx.state` and `ctx.emit(type, {id, amount})`.

Moved existing grants to `builtin_definitions.go`; removed the accidental
cross-activity Restoration grants from Dark Within, Guardian and City Arrival.
Introduced exact command/field validation and numeric XP validation rather than
JavaScript's coercing integer conversion. The runtime still exposes only its
closed typed command vocabulary, with no arbitrary wire payloads.

Persisted a canonical capability hash alongside the source hash. Reopen checks
both identities and validates every outstanding command. Source reload cannot
expand authority. Existing built-in snapshots can acquire the capability hash
on their next atomic save; explicit new definitions require an existing matching
hash. A regression test caught that unmarshalling an old snapshot into an
already initialized snapshot retained an omitted hash. Loading into a fresh
zero-valued snapshot fixes that issue and also prevents omitted identity fields
from inheriting constructor values.

Added regressions for named mission commands, failed-delivery recovery,
deterministic IDs, duplicate-event suppression after reopen, capability order
independence, changed-authority rejection, caller mutation, source reload,
invalid persisted commands, malformed payloads, bounded integer XP, outbox
limits, cross-activity isolation and complete rollback after an earlier valid
emission in the same failing handler. Existing mission tests remain unchanged.

Catalog binding is separate integration work. Mission capability names do not
collapse package identities into a registry-key map; the adapter must retain
activity/scenario/placement and scene lifetime. No unsupported squad or sequence
semantics were inferred from authored names.

Current API and migration rules: `notes/mission-scripting.md`.

Validation passed: `go test ./v2/internal/game ./v2/internal/bap` (including
the unchanged Guardian, Restoration and Dark Within regressions), `gofmt` on
all changed Go files and `git diff --check`. No live mission completion claim
is made by these runtime tests.
