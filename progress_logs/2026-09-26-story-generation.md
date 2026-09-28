# September 26, 2026 — generated Restoration, Dark Within and Warmind

This stage removes R10 runtime effect replay and the three story families' R1
admission/private-travel replay. It does not claim remote gameplay acceptance.
Patrol/public-world and Lair R1 readers remain separate required stages, as do
Lair R11–R13 and final Docker capture removal. No commit, deployment or emulator
run was performed here. Earlier dirty changes were preserved.

## Current implementation

`story_effect_commands.go` declares 60 named policies / 305 typed commands.
These describe authored mission operations, not packet frames, body sizes,
request ordinals or historical wire bodies. `story_command_state.go` resolves
named registry/family bindings against the current authored scene catalog;
`story_projection.go:projectStoryCommands` prepares updates on cloned authority
and player observation maps, serializes every update before committing, then
validates all target leases under ordered session locks. A bad later command
cannot partially consume authority, command identity or clock. Missing target
streams remain pending in the existing durable command outbox. Repeated effects
do not acquire new generation/seed state.

`selectedAccountCore.MissionAuthority`, current sensor clock, per-mission spawn
seed and the existing counter/reward writers supply runtime values. Player-token
commands merge current player observations and retained fields; they do not
reset level, readiness, adjustments or the admitted 64-bit character identity.
Amplifier progress is generated from owned completed endpoints and actual
interaction order. Countdown state is retained for snapshot/reentry. Existing
transactional inventory grants, reward identity and completion remain the source
of truth. Family35 is not treated as a grant or an item identifier.

`story_generation.go` uses shared structural C03/C15/C06/C12 handling and native
selected-account membership. Primary admission attaches the associated main
mission; public roles bind only after an authenticated world reference identifies
Steppes, Mothyards or Shore. Role selection is not socket order or latest global
selection. Same-selection replacement transfers retained state before its first
scene, revokes the closed predecessor's lease, and resets connection observations;
a live overlapping owner is rejected. New selection starts fresh. Old/unknown
story requests cannot enter the explicitly remaining Lair/Patrol replay dispatcher;
`selectedCoreOwned` remains a latch after core retirement.

First private entry now initializes typed authored policy: Restoration Dock uses
named squad/AI bindings and member demands; Dark Lunar uses named squad bindings,
triggers, ghost object/door/filter; Warmind Terrestrial uses the named object,
filter, door and Fallen-tap state in addition to squad/AI bindings. Existing
local-initialization diagnostic modes still select typed subsets. Already retained
state wins over entry defaults, including cleared demand and disabled objects.
`warmindScene` now generates current main-stream scene snapshots for its remaining
public travel callers; the following public-world task must replace those callers'
R1 phase handling.

### Removed readers and remaining adapters

- Production `loadStoryProjection`, `storyObjectiveRows`, their effect registrations
  and runtime frame/size selectors are gone for every consumer, including shared
  world effects. The old reader/registrations exist only in
  `story_capture_evidence_test.go` for independent offline evidence tests.
- Restoration, Dark Within and Warmind R1 registrations and generated-story callers
  were removed from `restoration.go`, `dark_within.go`, `dark_within_lunar.go`,
  `warmind.go`, `warmind_travel.go`; empty `restoration_dock.go` was deleted.
- `legacy_lair_projection.go` deliberately retains the prior prepared-row adapter,
  captured activation-clock rewriting and projection row key for the unconverted
  Lair path. It is **remaining replay**, not a generated API.
- `restoration.go` and `dark_within_lunar.go:lunarFixture` still contain R1 calls
  guarded to explicitly admitted remaining legacy families. Public-world/Patrol
  and Lair handlers/registrations in other files remain open. R1 is not complete.

## Source provenance and roster ownership correction

New scenario roots are Restoration `80cb802b`, Dark Within `80cb804b` and Warmind
`80cb806a`, each with 22 authored states. Extraction used the exact manifest-selected
package view prepared with `tools/prepare_manifest_package_view.py`, not a union of
highest installed filenames. Independent compressed-block checks cover 4,638 tags
and 58 blocks with no issues. Existing Guardian/City/destination/Patrol catalog
source details remain in their preceding September 26 logs. Enrichment asserted
that every prior sensor binding other than source-group metadata was unchanged.

Durable details, catalog hashes, every affected state/name/source array, and
world-entry observations are in
[`2026-09-26-story-generation-content.json`](2026-09-26-story-generation-content.json).
Bulk package extracts remain ignored; installed game content was not modified.

The catalog exporter previously flattened three authored resource-list arrays at
native scene-entry offsets `+04`, `+0c`, `+14`. `resource_groups` now preserves each
binding's source indices, including union membership when one table appears in
more than one array. Current serving scopes use group0 plus group2 for primary,
and group0 plus group1 for auxiliary. This is a **capture-backed role mapping**,
not a proven native role-name interpretation of the arrays.

Independent primary comparisons: Restoration opening 63/66 group0 bindings;
Dark opening50 group0; Warmind opening65 group0; Warmind Shore67 group0;
Dark Lunar53 group0+60 group2; Warmind Terrestrial65 group0+55 group2;
Restoration Dock66 group0+30 group2. Three independent Steppes auxiliary
initializations each match285 group1 bindings with no foreign entries against
the authored `patrol_world` scene. Native descriptor layout and source-array
membership are established. Literal/xref and address-materialization searches for
`808008f0`, `808006a8`, `808040d3` and `:scenario_client` did not resolve the native
consumer that names these roles. State-entry `+10/+14` metadata from prior manifest
recovery was considered; it did not establish a different ownership rule.

Completed generated primary catalogs affected by the former flattening:

| Catalog | Affected scenes | Group1-only binding occurrences |
| --- | ---: | ---: |
| Guardian | 3 (map1,5,16) | 20 |
| City | 0 | 0 |
| Moon | 6 | 686 |
| Mars | 14 | 1,241 |
| Venus | 18 | 1,418 |

These are occurrences summed across scenes, not unique sensor counts. Guardian's
six established intro gameplay/cinematic scenes are unaffected. Exact names and
three source arrays for every affected scene, including all ambient catalogs,
are in the JSON evidence. Serving now filters by source before overlaying current
authority, so retained foreign state cannot reintroduce a sensor. Missing source
provenance is an explicit error in generated destination snapshots, never an
all/common fallback. Guardian, City, Moon/Mars/Venus, Patrol and these story catalogs
are enriched. Tower's separate `towerBubbleSensorSnapshot` path does not call this
generator and is unchanged; legacy Lair remains on its explicitly separate path
and requires catalog enrichment before adopting scoped generation.

## New field RE and parity

Read-only Ghidra used project `destiny`, ELF `.d1/ps3-capture/EBOOT.1.24.elf`, SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`.
Patch provenance:
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
Headless processing used `-readOnly -noanalysis`, the existing resource RE scripts,
and body+8 decompilation where the save-register thunk falsely appeared nonreturning.

- Family35 schema `80802317`, descriptor `01159398`, native size16:
  required bool+00 (`Enabled`), required sensor reference+04 (`Source`), required
  biased signed32+0c (`Unknown0C`). Current authored phase commands use0 when
  enabled and1 when disabled/completed. These observations do not prove a general
  counter, seed, loot/item identity or reward result meaning for+0c.
- Family32 `80802a1b`, descriptor `011b88bc`: optional signed32 at native+30/+34
  are objective `Completed`/`Required` (amplifier progress1/2 with target2).
  Optional sensor reference+38 remains `Unknown38`; observed references target
  family61, but its consumer purpose is unresolved. Existing phase/source and
  fixed ten waypoint children remain typed. Sparse updates omit phase when absent.
- Descriptor-handle/root xrefs, root-address materialization scans and scalar
  handle searches did not recover application consumers for these new fields.
  Loot-string candidate functions `00cbb6c4`, `00c43518`, `002b3fb8` initially
  decompiled only the shared save thunk; bodies `00cbb6cc`, `00c43520`, `002b3fc0`
  expose separate investment-loot manager/component paths, eligibility tables
  at+1e0/+208, pickup message0x259 and a manager ring. No link to family35 or+0c
  was established. Unknown names therefore remain; this is not an inventory
  transaction implementation.

Temporary checks reproduced **249 complete authoritative records byte-for-byte**
with reference field values across new/shared codecs. Temporary full-scene smoke
and parity tests were removed. Runtime policy does not preserve those reference
clock values, seeds or captured character identities. Existing R9 codec evidence
covers the reused actor/performance/sequence/holder/filter/wipe families.

## Readiness and timing boundary

Story loading accepts both explicit preload0→loaded2→ready3 and coalesced0→3.
June16 frames3507/3509 then3563/3565 show the coalesced Restoration path. The prior
RPCS3 N trial's frames1450/1451 explicitly sent state2 and exposed the nonexistent
loaded-fixture assumption; durable requests are
`progress_logs/restoration-20260917-evidence/live-n-dock-boundary-requests.json`.
The current story controller acknowledges loaded membership but does not emit a
scene before readiness/ownership. It retains the maximum reported stage only for
the exact requested bubble reference and load-generation flags. A changed request
or generation resets the stage; a new selection has fresh state. Tests cover a
late2 after3 without rewinding, duplicates, coalescing and a new generation reset.

This monotonic handling is reconstructed **story load policy**, not a universal
native state-enum rule. Applying it to shared Tower behavior broke independent
Tower capture assertions; that shared change was reverted. Native universal
preload semantics remain unproven. Existing owned interaction timers (Restoration
scan lifecycle and Warmind scan/defense stages) remain explicit reconstructed
mission policy. They are not transport-silence replay schedules, and no effect
advances clocks to captured timestamps. The shared100ms clock unit remains the
prior provisional server policy, not newly proven universal native timing.

## Required next public-world stage

The next stage must implement current-world entry/population for Cosmodrome and
Venus before remote validation; reader removal alone is insufficient.

1. **Cosmodrome:** `initializeStoryWorldScene` currently initializes only stable
   Steppes interactions/filters in registry `d7f68da0`: `obj_placement_cable`
   token3522179077, `obj_placement_m0_5_o1` token1711789050,
   `obj_placement_m0_5_o2` token3725145051. Named objects reference their authored
   filters with typed arguments/Field2=1. Missing state initializes once;
   retained state is preserved. Ambient population is still constructor-only.
   The three historical Steppes admissions vary: Restoration cliffshack and
   south patrol squads each[2,1]; Dark crashed-ship dropship[1,2,1]; Warmind
   dropship[1,2,1] plus south patrol[2,1]. These are evidence of population state,
   **not permission to choose defaults by mission label**. The JSON preserves
   exact authored squad names, configuration/placement/object tags, stable
   object/filter/sequence/AI annotations and source frames. Generate population
   from an owned world controller and authored candidates, retaining demand,
   cleared state, generation and seed through refresh/reentry/reconnect.
2. **Venus:** removed `SAFixtureVenusWorldInit`, request frame13960 in
   `captures/ps3/traffic/20260728-122404/decrypted/decrypted_bap.jsonl`, initialized
   280 sensors, including six positive squads in registry `b9d50318`, object
   `80ff4a57`: `vex_dropship_middle_support._squad[0]` index13 [3,1,2];
   `vex_dropship_cliff_support._squad[0]`17 [2,1,1];
   `vex_dropship_gate_steps._squad[0]`21 [1,2];
   `simple_vex_pillars_cave._squad[0]`26 [1,2,1];
   `simple_fallen_overhang_hill._squad[0]`29 [1,1,1];
   `dropship_fallen_cliff_ruins._squad[0]`31 [1,2,2].
   Implement stable objects/filters/sequences as well as positive population;
   all named/configured observations are in the JSON. Current constructor-only
   auxiliary generation does not preserve this removed behavior.
3. **Moon/Mars:** auxiliary generation is also constructor-only, but earlier
   audit established that those R1 fixture families never existed. Treat their
   retail acceptance/population as a potential extension, not proven lost replay.
4. **Warmind Shore routing:** `shore_arrival` is key `79d97fdd`, family29,index20,
   `cosmo_m2_phase01_dry_sea.obj_m2_o2a._player_trigger`, scene `cdc222ab`,
   primary authored group0. Existing `warmindObjectiveInput` binds its incoming
   incident to role4. June16 **connection16/frame56632** transports C12 event2665
   for that exact key and character `200000000ef35ec8`; scanning **every S05 on
   connection16 finds no registry79d97fdd records**. Transport of an incident
   therefore does not establish ownership of its authority registry. Trace native
   routing and the direct Shore public burst in both directions. Any forwarding
   must validate associated main, admitted world and selection generation; do not
   add a registry to ambient snapshots merely because C12 references it.

Shared entry APIs are `destinationPackageScene`, `sensorResourceScopeAllows`,
`destinationSensorSnapshot`, `initializeStoryWorldScene`,
`applyMissionSensorCommand`, `missionSpawnSeed`, `projectStoryCommands` and
`currentMissionPlayer`, plus existing lease admission/resume helpers. Public-world
R1 phase handlers remain mandatory work; their authored catalogs now retain scope.

## Validation

- Full BAP: `go test ./v2/internal/bap -count=1`, passed17.603s.
- Pinned staticcheck: `go run honnef.co/go/tools/cmd/staticcheck@v0.8.1 ./...`, passed.
- Focused race: `go test -race ./v2/internal/bap -run
  'TestGeneratedMissions|TestGeneratedStory|TestStoryWorld|TestStoryPlayer|TestStoryProjection|TestStoryScene|TestStoryPrivate' -count=1`, passed7.543s.
- Formatting: all664 tracked/untracked nonignored Go source files are gofmt-clean;
  `git diff --check` passed.
- Catalog Python tests:14 passed; provenance union behavior is covered.
- Behavior regressions cover nondefault64-bit identities, retained unrelated player
  state, wrong/stale/reselected service requests, overlapping owners, replacement
  before first snapshot, cleared state, current clocks/seeds, objective order,
  atomic projection preflight and existing durable idempotent rewards.
- Removed four obsolete Restoration replay bootstrap/phase assertions and rewrote
  meaningful interaction/readiness harnesses around real admitted leases. Existing
  independent offline protocol evidence remains test-only.

No claim is made for new live mission gameplay, ambient population equivalence,
full process-restart mission reconstruction, unresolved family35/+38 semantics,
or native universal clock/readiness interpretation.
