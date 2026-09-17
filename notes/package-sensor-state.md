# Package-derived bubble and sensor initialization

Research checked September 17, 2026. **Static packages can supply a large part
of the missing scene catalog, including readable authored names.** D1 also has
a native reset-without-body path for initializing schema state. Together these
provide a credible replacement for captured scene snapshots, but do not recover
a complete mission script or make arbitrary all-zero state correct.

The prototype is `tools/package_sensor_catalog.py`. Durable normalized evidence:
[`guardian-catalog.json`](../captures/ps3/analysis/sensor-catalog-20260917/guardian-catalog.json).
The follow-up implementation embeds compact scenario catalogs in
`v2/internal/bap/content/` and provides typed initial-state encoders. Native
reset-only initialization has now been tested live; it clears the initialization
barrier but does not activate Tower NPCs. See the experiment results below.

## What currently needs generalizing

There are three separate problems:

1. **Travel protocol:** maintain current/requested references, membership,
   entity authority, sensor ownership, epochs, purge ordering and the global
   activity's active slice. `bubble.go` already synthesizes much of this from
   requests, but Tower and Guardian adapters still have activity-specific
   admission/scene selection. Ownership uses the source map slice set (`current wire index >> 3`),
   not a destination lookup; slot64 is global. This was misinterpreted before
   the three-area Tower experiment.
2. **Scene initialization:** enumerate every applicable sensor and provide its
   initial authoritative state. `bubble_sensors.go` now generates Tower destination scenes.
   `guardian_bubble.go` still uses captured mission values; its complete package
   roster is available for initialization experiments. Missing initial records can block the
   entire pending update queue, including records unrelated to the missing one.
3. **Gameplay state:** choose active phases, enable squads/objects, advance
   objectives, acknowledge sequences and remember cleared encounters. Valid
   initialization alone does not select the right encounter or spawn enemies.

The recent Guardian departure failure illustrates problem 2: seventeen common
scoreboard/timer/unassigned-player records were missing, and the client waited
for their initialization. Completing that set unblocked the cinematic. The
late travel fix also required problem 1: updating global schema `80800b8f`
fields 6/7 independently of membership. See [guardian-intro.md](guardian-intro.md)
and [bubble-transitions.md](bubble-transitions.md).

Returning to a bubble must restore instance state, not reset the scene to its
first visit. A package-derived reset is for a newly initialized sensor; cleared
enemies, collected objects and mission progress must survive unloading/reloading.

## Static D1 proof

The complete selection path is now decoded for these PS3 TTK scenes:

`scenario_client` (file type `0x80`) → bubble/state arrays (`8080060c`,
`808006a8`) → scene entry (`808008f0`) → three resource-list arrays →
object tables (`8080076e`) → applicable placements and component descriptors.
The scenario tag is `80c7a005` for Tower and `80cb800d` for the intro.
Map-local placements and global placements are selected separately. A scenario
state, not just an activity or registry key, determines the roster.

| Scene | State hash | Package sensor count | Registry comparison |
| --- | --- | ---: | --- |
| Tower Plaza | `174dce22` | 109 | Fresh live registry: exact |
| Tower Hangar | `a07af05d` | 115 | Live registry: exact |
| Tower North | `dd34dc86` | 100 | Fresh live registry: exact |
| Intro Breach | `a38f9d03` | 249 | Saved successful live registry: exact |
| Intro Divide | `1eee6a63` | 136 | Saved successful live registry: exact |
| Intro Dock 13 | `194d9275` | 121 | Saved successful live registry: exact |
| Intro departure movie | `439d9d22` | 22 | Saved successful live registry: exact |
| Intro highway | `da43c5ad` | 139 | Fresh live registry: exact |
| Intro opening movie | `00bc0bb1` | 24 | Fresh live registry: exact |

Exact means equal key/family/index sets and matching authoritative/sensed schema
handles, with no missing or extra sensors. Retail Plaza snapshots contain 120
records because they also include eleven preloaded global Hangar sensors. This
is residency, not evidence for eleven more Plaza-local placements.

The earlier pilot's five missing descriptors and out-of-scope common sensors
were resolved by following the selected state's resource lists. Implicit squad
references in combatant descriptors also contribute family-1 bindings. Their
schema pair is an explicit, verified family annotation; it is not stored as an
ordinary explicit descriptor beside every squad slot. The field previously
called a parent object is actually an `808009a2` entity-placement table. It
contains transforms/entities and must not be recursively treated as a sensor
object. All-zero indirect placements are patched-out resources.

An important trap: `80cb8165`, `80cb8ce4`, `80cb8d51` and `80cb90b3` all carry
registry key `992bb471` with different placements. A global map from registry
key to one object would silently select the wrong scene. Preserve activity,
scenario/state, object tag, phase and placement identity. The scenario-aware exporter selects the applicable alias and rejects missing
resources or conflicting schema bindings. The unrestricted object inventory
is still only an inventory, not a valid active roster.

No universal ready-to-send initial sensor-state blob was identified in these
packages. What is established is the roster/placement/schema metadata. Schema
initialization is available in the client binary; the authoritative values
needed for a particular encounter belong to runtime state and mission logic.

## Authored names and sensor meanings

Examples recovered without brute force:

| D1 identity | Authored name | Interpretation |
| --- | --- | --- |
| `fc0e45a3:29:109` | `pt_fallen_b_spawn` | Player trigger associated with spawning Fallen |
| `992bb471:29:35` | `cosmo_m0_phase01_breach.obj_get_weapon._player_trigger` | Weapon-objective player trigger |
| `992bb471:32:11` | `cosmo_m0_phase01_breach.obj_get_weapon._player_objective` | Player objective/waypoint |
| `992bb471:6:29` | `cosmo_m0_phase04_outro.pf_105_cto._cinematic` | Departure cinematic |

These labels describe authored purpose, not a decoded condition/action graph.
For example, the trigger's name does not establish its radius or which event
enables it. Geometry and references require following additional component data.

Observed D1 family/schema pairs below come from package descriptors and the
saved live registry comparison. Meanings combine authored names and existing
D1 behavior; tentative interpretations are marked.

| Family | Meaning | Sensed schema | Authoritative schema |
| ---: | --- | --- | --- |
| 1 | Squad/group (`sq_*`) | `80800357` | `8080071e` |
| 2 | Combatant/actor, including transport actors | `808005d9` | `80800868` |
| 3 | AI objective (`obj_breach_fallen01`), distinct from UI waypoint | `80800830` | `808004fa` |
| 4 | Object/device, including weapons and collectible objects | `80800387` | `808007d9` |
| 5 | Sequence (`_incoming_sequence`, `_completion_sequence`) | — | `808029a1` |
| 6 | Cinematic | — | `8080254d` |
| 24 | Hop-on, tentative (`ho_ghostlight`) | `8080048a` | `8080065c` |
| 28 | Player monitor (`pm_in_wall`) | `808005c3` | `808006eb` |
| 29 | Player trigger | — | `80800463` |
| 30 | Toggle, tentative (`tg_m0_gating`) | — | `8080040e` |
| 32 | Player objective/waypoint | — | `80802a1b` |
| 33 | Object filter | — | `80800750` |
| 37 | Passenger (`skiff_passenger`) | `8080228d` | `80802213` |
| 40 | Authored scene/animation task, exact class name tentative | — | `80800556` |

Sensed schemas carry client/world-host observations; authoritative schemas carry
server-owned state/commands. A missing sensed schema does not mean the resource
cannot report events: several families report discrete incidents instead. The
existing intro handling observes trigger and cinematic events this way.

Declared non-sensor resources include firing areas (41), firing-area sets (42),
squad groups (43), navigation/activity points (44), point sets (45), bubble
references (55), command paths/scripts (56), geometric trigger volumes (58),
utility definitions (59, tentative), phases (60) and slot references (61).
The resolved 55/56/61 descriptors have neither schema. Do not send every named
slot as an authoritative sensor. In particular, a geometric trigger volume is
not the same object as a family-29 player-trigger sensor that uses it.

Phase names reproduce stored placement hashes with **FNV-1**, multiply then XOR:

| Authored phase | Hash |
| --- | --- |
| `cosmo_m0_phase00_highway` | `65215be6` |
| `cosmo_m0_phase01_breach` | `36d0e115` |
| `cosmo_m0_phase01b_breach` | `4d2fe635` |
| `cosmo_m0_phase02_graveyard` | `14173cc6` |
| `cosmo_m0_phase03_hangar` | `420d62e9` |

The tool computes slot-name hashes and joins placement phase hashes to family-60
names, preserving multiple matches. It does not claim registry key `992bb471`
is the hash of any of these names. `811c9dc5` is the empty-string FNV-1 value.

## Native schema initialization

Static PS3 1.24 trace in the same binary used by the existing schema research:

- Sensor stream consumer `001df644` reads the auth schema at sensor `+0x0c`,
  sensed schema at `+0x08`, and auth reset bit at `001df7dc`.
- With reset set, `001df818` calls `001dbcbc(schema, buffer)`, which forwards to
  `002785e4`. This resolves schema metadata, clears its memory footprint and
  conditionally invokes schema field initialization at `00278774`. It is not
  equivalent to sending a zero-filled serialized bitstream.
- Optional decoder `001db34c` reads body-present at `001db4d4`. False skips the
  delta decoder (`00277dec`) and returns the destination-capacity result in
  `r31` (`001db56c`). An absent body is not intrinsically a decode failure.
- The consumer's success path clears sensor `initial_pending` at `+0x15`
  (`001df978`) and decrements the manager's pending count at `+0x618`.
- Conversely, reset=false for a still-uninitialized sensor redirects decoding
  to a throwaway stack buffer (`001df82c`) and prevents it becoming initialized.

Thus a correctly framed record can request **reset=true, auth-body-present=false**
and, when applicable, **sensed-state-present=false**, avoiding per-instance
captured initial values. Required record/header identity and schema applicability
still matter. Native constructor defaults are not necessarily useful gameplay
defaults: player admission, timers, active encounters and objectives require
explicit state. Live Tower trials verify this reset path for the placed social-scene sensors.
They do not establish that arbitrary gameplay state can be reset safely. In
particular, activity-wide player and cinematic state have a different lifetime
from destination-local resources.

## Live Tower initialization

The package roster plus typed, annotated defaults initializes Plaza, Hangar and
North. A reset-only trial cleared all pending sensors but left Amanda absent.
Actor activation requires a generation and enabled bit; enabling every named
actor also spawns authored inactive alternatives, so the policy is explicit.
Family40 performance task/state/serial restores Amanda's normal idle animation.
Plaza/Hangar defaults are decoded from hardware; North active/inactive choices
are inferred annotations, with Eva Levante verified visually. North performance
state has not been reconstructed from hardware.

Two distinct mistakes looked like initialization problems:

- Resetting common player/cinematic admission on each crossing caused `bird`.
  Bootstrap initializes these once; destination snapshots preserve their
  activity lifetime.
- Releasing an owner slot chosen from the destination worked accidentally on
  the two-area Plaza/Hangar path, but left Plaza empty after North. Native RE
  identifies the source map slot, `current wire index >> 3`. Releasing North's
  slot0 restores a populated Plaza; slot64 is the separate global domain.

No per-North destination sensor packet was available or needed. The roster was
exported from its scenario state, then given named actor defaults. This does
not establish that every authored optional vendor or seasonal device should
be enabled. See the dated experiment log for the exact trial outcomes.

## Guardian empirical result

Resetting local area auth, while preserving mission/music/player admission,
completed both cinematics and initialized all 139 outdoor sensors. The game
nevertheless stayed on a black loading screen with zero pending flags.
Enabling the four package-listed local player triggers (schema `80800463`,
enabled=true and the observed signed time-like value 0) caused the encounter-
loaded event and released the existing gameplay-spawn continuation within one
second. This was a server-state intervention before any movement/memory write.

With that trigger policy on subsequent local initialization, the Breach reached
249 sensors, 0 pending. The measured 24-hop route acquired the rifle normally and
fired it (ammo25→24), then four corridor hops emitted the expected trigger
signals. A level 1 Dreg was visibly present, approached and attacked the player.
A bounded vitality assist was used only for the post-rifle encounter trial.

This does **not** recover a mission from names alone. Existing mission commands
still handled objectives, actor activation, lights and weapon publication.
The experiment replaced local values within the existing admission rosters;
complete package-only roster equality is a separate static/live comparison.
Later encounters, ambient-animation equivalence and revisit/death state were
not validated with reset defaults. Guardian production snapshots therefore
remain intact; the opt-in research patch and reproduction procedure are in
[the experiment log](../progress_logs/2026-09-17-generated-bubble-initialization.md).
[Compact verdicts and screenshots](../captures/rpcs3/analysis/20260917-generated-bubbles/README.md)
separate this experiment from retail capture evidence.

## Per-player initialization versus P2P

Each client builds its own sensor registry and has its own `initial_pending`
barrier. Server initialization must reach every participant loading that scene,
including guests; a host's initialized registry does not initialize a guest's
registry. Existing shared-Tower admission publishes S05 state to both roles
(`tower_shared_state.go`), with live player identity projected separately.

Entity simulation and sensed observations can be replicated by the elected
world host over P2P. This does not replace authoritative sensor ownership,
initial records, membership or gameplay commands from the service. A mission
should retain one shared instance state and publish the applicable values to
each resident client, rather than advancing a separate script for each guest.
The new builder accepts retained instance records ahead of defaults; that API
is not itself a completed generic mission-state store. This spike's new live
trials are single-player; no new two-client replication claim is made.

## Charm and Sunrise

Charm inspected at `50d36ee1f9ecadad7522504c20b1f3f9c97e30af`:
[ROI activity structures](https://github.com/MontagueM/Charm/blob/50d36ee1f9ecadad7522504c20b1f3f9c97e30af/Tiger/Schema/Activity/ActivityStructsROI.cs)
provide the activity/bubble/phase/resource-table graph, including `S6E078080`.
This is a useful structural guide to placements and map geometry, not an
authoritative-state dump. PS3 TTK uses 32-bit big-endian layouts; Charm's ROI
structures cannot be applied byte-for-byte.

Sunrise inspected at `5dc628ec50a36030e106bc6a74e305d58b668356`. Its current
implementation is considerably beyond its old README:

- [Scenario reader](https://github.com/stanuwu/Sunrise/blob/5dc628ec50a36030e106bc6a74e305d58b668356/Sunrise/src/middleware/content/packages/tables/scenario_reader.cpp)
  and adjacent slot-descriptor/bubble-state readers resolve authored scene
  state into object slots and schema handles.
- [Activity SDK seed selection](https://github.com/stanuwu/Sunrise/blob/5dc628ec50a36030e106bc6a74e305d58b668356/Sunrise/src/state/activity_sdk/activity_sdk_seeds.cpp)
  preserves object/state identity; roster publication waits for appropriate
  client-held region state.
- [Sensor record encoder](https://github.com/stanuwu/Sunrise/blob/5dc628ec50a36030e106bc6a74e305d58b668356/Sunrise/src/middleware/bap/activity_message/activity_sensor_auth_blocks.cpp)
  uses reset-only mission seeds, with explicit player/lifetime spawn state.
  Typed auth schemas and sensed receipts support gameplay scripts separately.

Recent community work is directly relevant:

- [#105, merged](https://github.com/stanuwu/Sunrise/pull/105): fixed a truncated
  map-generator auth body that could leave roster application/loading stuck.
  Fixed arrays of 32/64 bytes had been treated as individual bytes.
- [#103, merged](https://github.com/stanuwu/Sunrise/pull/103): native arrival and
  host/spawn ordering, rather than only delayed sends.
- [#107, merged](https://github.com/stanuwu/Sunrise/pull/107): Nyxaraa's 1AU/native
  mission SDK expansion. Review removed client-hook-heavy portions; the original
  fork/demo claims should not all be attributed to the merged implementation.
- [#119, open when checked](https://github.com/stanuwu/Sunrise/pull/119): authored
  scenes without resources and complete participant-table reading. Useful leads,
  not established upstream behavior yet.
- [#111, closed unmerged](https://github.com/stanuwu/Sunrise/pull/111): an attempted
  initial-state region propagation fix, illustrating the state-selection issue.

D2 has the same broad architecture but different family numbering (player 13
versus D1 12; player trigger 31 versus 29; scene 43 versus 40), schema IDs and
encodings. Reuse the architectural approach, not D2 packets or numeric enums.
No external implementation was copied into the D1 tool.

## Remaining implementation work

The scenario/resource walker, exact roster export, source-map ownership rule,
native reset codec and annotated Tower defaults are implemented. Travel still
has activity-specific admission adapters, and common player/cinematic admission
is projected from existing control templates. The Tower destination-local
sensor records are generated from content metadata and typed defaults.

Next, bind instance scripts to catalog names and typed operations: enable a
squad, set an objective, await a trigger/sequence, and start a cinematic. Squad
AI-objective references, arguments, activation serials and encounter lifetimes
must be modeled explicitly before replacing the remaining Guardian commands.
The existing native captures show those values, but their policy is not implied
by slot names. Initial state and retained instance state must remain separate:
newly resident clients need current encounter state, not first-visit defaults.

Extend the verified scenario layouts to other activities with complete-source
and registry comparisons. Do not initialize every named slot: many names refer
to non-network geometry, command paths or phase labels, and active scenario
aliases select different sensor sets under the same registry key.
