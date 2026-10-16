# 2026-10-16: Offline mission input/dependency inventory

Implemented a reusable read-only exporter at
`v2/cmd/mission-dependency-inventory`, backed by the actual initialized serving
registry and its computed authored specs. The adapter retains immutable spec
metadata for offline inspection; gameplay continues using its existing
closures/resolver. No mission policy changed.

The snapshot enumerates 69 script/capability policies, 117 exact Director
selections, 3,027 scoped input-binding occurrences and 1,028 handler occurrences.
Its explicit primary roster is 50 missions: 14 ordinary strikes, 35 normal
campaign replays and the Guardian tutorial. Four Taken strike variants, separate
quest policies, special Sleeper missions, quest patrol, raid and quest cinematics
remain supplemental scopes. Six registered social/patrol destinations without a
game definition are explicitly excluded.

The five older primary adapters now expose known inputs through their existing
typed maps/selectors plus a labelled reviewed subset of function-local keys.
Devils' Lair has 74 binding occurrences, Restoration 9, Dark Within 12,
Warmind 22 and Guardian 80. Ghost incidents, separate actor/squad/destruction
streams, route/weapon/ship inputs, auxiliary world roles and ordinary versus
optional Warmind cohorts retain their distinctions. Custom raid and empty City
binding extraction remains outside the primary scope.

Goja AST analysis indexes literal event handlers, source locations, syntactic
guards, event-field comparisons, state writes, helper calls, direct commands and
computed accesses. Negative controls caught two extractor mistakes during
iteration: string concatenation was initially treated as a comparison candidate,
and logical unary reads were initially treated as writes. Both are corrected
and covered by focused regressions. Shared helper summaries are stored once;
source/declaration/extraction/feasibility tiers remain distinct.

The partial feasibility catalog joins five primary missions with six concrete
local actions. Common lifecycle templates are separate. Every primary mission
has `closed_world: false`; 45 have no reviewed mission-specific feasibility
contract. This inventory does not solve all Go/JS predicates, source extraction
closure, navigation, visibility, damage or native callback production.

The final focused command passed nine selected tests across the parser and BAP
packages. Two complete independent exports produced byte-identical JSON and
Markdown, and all generator/catalog/Go/JS source hashes match. Initial final
builds hit local ENOSPC; the coordinator cleared only regenerable Go cache.
The successful serial rebuild retained the default build/CGO mode and used
`GOMAXPROCS=4` with `-p=2`.

Durable outputs and exact validation/provenance are in
`captures/ps3/analysis/20261016-offline-mission-regression/mission-inventory.json`,
`mission-inventory.md` and `mission-inventory-receipt.json` in that directory.
Current schema/scope is documented in `notes/offline-mission-inventory.md`;
reusable usage is appended to `tools/README.md`. This work ran no RPCS3, live
server, account DB or remote trial and made no commit or push.
