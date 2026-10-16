# Offline mission input and dependency inventory

The reusable exporter is `v2/cmd/mission-dependency-inventory`. It enumerates the
actual initialized serving registry through `bap.OfflineMissionInventory()`;
`Definition` remains available to Go replay tools but is excluded from JSON.
The exporter opens no server socket, emulator or account DB and does not
re-extract installed packages. Run it from the repository root:

```sh
go run ./v2/cmd/mission-dependency-inventory \
  -output /tmp/mission-inventory.json \
  -summary /tmp/mission-inventory.md
```

The reviewed snapshot is
[`mission-inventory.json`](../captures/ps3/analysis/20261016-offline-mission-regression/mission-inventory.json),
with a readable
[`coverage table`](../captures/ps3/analysis/20261016-offline-mission-regression/mission-inventory.md).
Its source digests bind the local extraction products and server files. A
catalog's declared scenario/tag hashes are retained as provenance, rather than
independently authenticated by this tool.

## Coverage and identity

The requested primary roster has **50 missions**: 14 ordinary strikes and the
36 gameplay story missions. The broader serving inventory has **69
script/capability policies across 117 exact selections**.

The registry has 35 ordinary campaign replay missions plus the separately scoped
Guardian tutorial, matching the 36 gameplay missions in
[`story-rollout-status.md`](story-rollout-status.md). The strike inventory covers
all 70 implemented installed selections: 14 ordinary core kinds, four Taken
variant kinds, and four separate quest script/capability policies. Special
Sleeper stories, quest patrol, raids and quest cinematics remain separate scopes.
Unsupported installed selections are not granted support by name matching; the
six registered social/patrol destinations without a game definition are listed
in `excluded_activities`.

Each mission `id` consists of its canonical kind and a digest prefix. The digest
covers kind, catalog, composed script and command capabilities; it is not a hash
of all launch, investment or native policy. `aliases` retains every exact
Director hash/type/node, installed identifier, level, insertion/spawn and
checkpoint policy. Equivalent script/capability groups do not prove equivalent
variant gameplay. Policy and script SHA256 values are separate.

Authored adapters retain their immutable construction spec as read-only metadata.
The same resolver that serves gameplay resolves loop-built scene declarations,
world versus primary ownership, separate report roles, resource groups, F1
squads, F2 actors, interaction/pickup tokens and death/destruction requirements.
This adds no mission policy and does not execute a mission. Each scoped scene
also lists catalog-family counts and unbound-family counts. Unbound entries may
be publication/output metadata, optional content or omitted consumers; the count
alone does not establish a bug or required input.

The five older ordinary adapters use `restorationBindings`, `warmindBindings`,
`devilsBindings`, `guardianCombatEffects` and existing pure selectors, plus a
labelled reviewed subset of function-local keys. Their `binding_extraction` is
`typed_custom_bindings_with_reviewed_subset`; custom occurrence rows do not
solve scene/phase/service guards. Known interactions, triggers, defense groups,
Walker/Sepiks feedback, Ghost acknowledgement, Guardian weapon/ship inputs and
the Dark Within Wizard terminal classifier remain visible. Raid and empty City
cinematic custom-binding extraction is explicitly unresolved outside the primary
scope.

## Dependencies and evidence

`script` uses the repository's Goja parser on the exact composed script. It
indexes literal event registrations, source locations, event-field comparisons,
syntactic guards, helper calls, direct emits, state writes and computed member
accesses. Shared `mission_common.js` and `authored_strike.js` functions are
stored once under `shared_functions`; per-mission `script_sources` provides the
join. Composed wrapper locations use `generated:<mission-id>` and the script
hash when no literal source-file span exists. Computed event registrations remain
unresolved. Calls through arrays, aliases, dynamically built names or helper
predicates are not interpreted into a complete dependency graph. Candidate
field literals include both equality and inequality comparisons; they are not
an allowed-value list.

`code` records actual factory/adapter callback source locations. `sources`
records normalized catalogs and referenced Go source hashes. These identify
where projector, scheduler, carry and scene-initializer predicates must be read;
this inventory does not symbolically execute those bodies. Lifecycle inputs,
combat/death/respawn, timer/elapsed events and checkpoint retry handlers retain
their own categories. Generic shared prerequisites describe ownership,
admission, successful publication, scene/observation generation and lifetime
boundaries. They do not replace activity-specific conditions.

`feasibility` joins the reviewed partial models from
`v2/internal/missionconstraints/testdata/catalog.json` by canonical mission kind.
Mission-specific model IDs/action counts are separate from generic lifecycle
template IDs/counts. Every entry has `closed_world: false`. Entries without a
reviewed mission contract explicitly say so; even covered local actions leave
full travel, actor visibility/damage and native callback production unresolved.
Source, reconstruction, captured/native observation and unknown constraint tiers
must retain their original meanings when replay tools consume this inventory.

## Explicit limits

This is a bounded input/dependency inventory, not guaranteed complete extraction
or a proof of native mission completion. Unknown resource families, package
inheritance/overrides, unnormalized patterns/expressions, source extraction
closure, account unlock/quest prerequisites, physical route support, door
polarity, enemy allocation/visibility/damage and client timing remain unresolved.
F1 quota completion is distinct from personal kills, F2 terminal evidence from
zero getters, and F35 pickup production from a boss terminal. Whole-write
publication, timer state, reconnect and checkpoint reconstruction require their
own adapter/runtime checks. No RPCS3 or live gameplay acceptance is added here.

Focused checks cover registry/alias coverage, ordinary campaign scope, exact
service/report distinctions, quest-policy separation, custom binding coverage,
parser syntax/source locations, dynamic dependencies and meaningful negative
controls for comment/string false registrations and unary reads/concatenations.
