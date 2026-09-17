# Package-derived bubble and sensor initialization

Research checked September 17, 2026. **Static packages can supply a large part
of the missing scene catalog, including readable authored names.** D1 also has
a native reset-without-body path for initializing schema state. Together these
provide a credible replacement for captured scene snapshots, but do not recover
a complete mission script or make arbitrary all-zero state correct.

The prototype is `tools/package_sensor_catalog.py`. Durable normalized evidence:
[`guardian-catalog.json`](../captures/ps3/analysis/sensor-catalog-20260917/guardian-catalog.json).
No production scene selection/encoding changed in this investigation. The
reset-only initialization proposal has been traced statically, not live-tested.

## What currently needs generalizing

There are three separate problems:

1. **Travel protocol:** maintain current/requested references, membership,
   entity authority, sensor ownership, epochs, purge ordering and the global
   activity's active slice. `bubble.go` already synthesizes much of this from
   requests, but Tower and Guardian adapters still have activity-specific
   admission/scene selection. Sensor owner slots are not bubble wire indices.
2. **Scene initialization:** enumerate every applicable sensor and provide its
   initial authoritative state. `bubble_sensors.go` and `guardian_bubble.go`
   still select captured scene bodies. Missing initial records can block the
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

The pilot reads the active PS3 Taken King Cosmodrome activity package
`ps3_cosmo_activities_activity_025c_5.pkg` through tiger-pkg `tag_meta`, using its
base/patch resolution. Raw extracts remain ignored. Four class `8080076e`
object tables produce:

| Object tag | Registry key | Context | Declared slots |
| --- | --- | --- | ---: |
| `80cb8165` | `992bb471` | Intro mission | 93 |
| `80cb8167` | `fc0e45a3` | Breach | 244 |
| `80cb83df` | `9243dffb` | Divide | 97 |
| `80cb8685` | `062dd95d` | Dock 13 | 47 |

That is **481 declared slots and 236 resolved component descriptors**, not 481
sensors. Navigation/firing areas, phases and other resource references share
the slot table. Some resolved descriptors have neither auth nor sensed schema.

Compared with saved read-only RPCS3 sensor registry snapshots from the successful
Guardian run:

| Snapshot | Exact key/family/index and auth/sensed-schema matches | Declared but descriptor unresolved | Outside selected objects |
| --- | ---: | ---: | ---: |
| Breach | 171 | 0 | 78 |
| Divide | 60 | 2 | 74 |
| Dock 13 | 45 | 2 | 74 |
| Final movie | 0 | 1 | 21 |

There are **zero schema mismatches** among resolved entries. All in-scope live
identities have authored slot names. The five unresolved comparisons are mission
trigger indices 38–41 and cinematic index 29. Parent composition/additional
phase resources are not expanded by this pilot; this is not evidence that their
descriptors are absent from the game. Common activity/player objects are outside
these four selected tables.

An important trap: `80cb8165`, `80cb8ce4`, `80cb8d51` and `80cb90b3` all carry
registry key `992bb471` with different placements. A global map from registry
key to one object would silently select the wrong scene. Preserve activity,
scenario/state, object tag, phase and placement identity. The pilot inventories
descriptor candidates; it does **not** claim its union is a valid active roster.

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
explicit state. No claim is made that reset-only works for every family or that
it completes arbitrary D1 travel; a live representative-family trial is next.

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

## Implementation path

1. Complete the static activity/scenario → bubble/state → parent/object graph,
   including common player/activity resources. Export a versioned catalog with
   exact expected roster, phases, source hashes and readable labels. Reject
   incomplete/ambiguous selection instead of silently choosing a captured scene.
2. Consolidate travel adapters into a common state machine. Keep bubble indices,
   owner slots and active slice distinct; preserve release/purge and native
   readiness ordering. Continue answering keepalives during long scene loads.
3. Implement schema-aware initial record generation. Trial native reset-only
   initialization by family, plus typed explicit player/timer/lifetime values.
   Validate the pending-initialization barrier reaches zero, not merely that
   loading text disappears. Restore retained instance state on revisits.
4. Bind the existing instance scripting to catalog names and typed operations:
   enable a squad, set an objective, await trigger/sequence, start a cinematic.
   Packages can eliminate hand-entered keys and provide geometry/relationships;
   encounter policy still needs decoded logic or a reconstructed mission script.

Expected payoff: ordinary travel and complete baseline rosters become content-
driven. Work per mission moves toward explicit gameplay semantics, rather than
finding another scene packet every time a previously unseen boundary is crossed.
