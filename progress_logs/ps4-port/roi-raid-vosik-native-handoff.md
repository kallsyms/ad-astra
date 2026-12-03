# 2026-12-02 Vosik Nest native handoff

Scope is Wrath of the Machine Normal, Orbis 56578, from the earned Foundry exit
through the Splicer's Den boss and the native Siege intro. This pass used the
installed 1.33 package resources and an isolated epyc2 source copy. The
current PS4 client, trial server and checkpoint were not operated.

## Entry and combat

1. After earned Foundry completion, cross scenario F29:222, then follow the
   actual route into map24, Current192. Scenario F28:223 observes F58:351 in
   the upper approach and advances from `nest` to `nest-boss`. Nest boss door
   `9d51e118:22:46` resolves to world template `817eb36c` at
   `(782.278, -107.688, 102.141)`. Its device graph has a positive-position
   branch. The original default pose and passable endpoint still need
   observation. [Device bindings](roi-raid-vosik-device-targets.json.gz)
2. Descend toward the central arena platform. Nest F28:148 `pm_start_fight`
   directly references the encounter-volume data in `817a463d` at
   F58:184, with bounds `(758.823, -95.697, 78.568)` to
   `(771.729, -83.728, 88.568)`. The server now arms the authored monitor and
   waits for a committed current-challenge match from the owning map simulator.
   High approach admission can no longer start the charge clock.
   [Typed travel and encounter volumes](roi-raid-vosik-travel-volumes.json.gz)
3. Look for the three actual SIVA Charge drops. Layout 0 drives right F22:37,
   center F22:40 and left F22:43 to position 1. Authored placement locations
   are `(776.880, -68.533, 89.687)`, `(760.789, -86.890, 95.226)` and
   `(765.428, -122.124, 91.266)`. These are overhead device positions.
   Confirm all three applied revisions and actual positions 1 in C06.
   After the local three-second spawn opportunity, the collection deadline is
   twenty wall-clock seconds. Use ordinary Square pickup and R2 throws at
   the living Vosik. Preserve the actual selective F24:51/53/55 authority
   and F2:10 shield field 9 on each throw. The damage gate requires an
   interior-positive code followed by explicit zero in the same current
   generation, load, admission and join. A full-to-zero jump is diagnostic.
   [Charge projection](roi-raid-vosik-dispenser-projection.md)
4. If shields remain at the deadline, the selected monitor appears on the
   wall behind Vosik. The first three selected damageable placements are
   `(739.847, -80.442, 91.528)`, `(736.711, -84.123, 91.399)` and
   `(737.164, -87.233, 94.179)`. Selection now requests the matching
   visual F22:70+4i at position 1 and damageable F22:71+4i at 0.4, as well
   as the two authored F4 allocations. For monitor zero, preserve C06
   F22:70/71 applied revision and motion, then living and explicit bound
   dead observations on F4:72. Finish the shot before the current eight-second
   server deadline. Death retires both original monitor objects and allows the
   next real charge batch. The selected timed profile is a reconstruction.
   Visible activation and live damage acceptance still need observation.
   [First-hand retail sequence](https://www.bungie.net/en/Forums/Post/220320014?page=0&path=1)
5. When F24:51 and :53 physically withdraw after shield depletion, attack with
   ordinary weapons or abilities during the twenty-second damage window.
   Preserve F2:10 body/life feedback, the ordinary owned C12 terminal for
   combatant `31ef8182` and member `5cfe4c22`, and the later same-lifetime
   retired F2 body zero. A real terminal arms F29:228 and emits one Vosik
   quest credit. [Shield and terminal boundaries](roi-raid-vosik-shield-reachability.md)

## Clean-room and retry status

The ordinary missed-monitor and damage-expiry paths now offer up to two
unused native rooms for 14 seconds. The offer requires an admitted fight
and original charge cadence. A delayed deadline retains the original
cutoff. The first offer selects rooms 0 and 1. Each offered F4 lock starts a
new allocation with bound-entity feedback, its F22 device receives 0.3
within the installed intermediate band, and its light receives 1. These
numeric selections are reconstructed offer policy. Actual visible glow,
lock damage and collision still need native observation.

At the cutoff, the publisher withdraws the lock objects and resets both
device targets. The encounter waits at `await-density-outcome`. A multi-cycle
kill still requires physical closure and a native protection result. An
actual party death uses the shared checkpoint countdown, map24 reload and
fresh admission. The retry clears the fight-start witness and requires a
new current F28:148 match. The checkpoint retains the default map spawn group.

The earlier notes missed four actual family58 room volumes. Each native F28
controller binds to its own room F58 at config +0x68. F4 holds the actual
lock/force-field placement and F22 controls that exact instance and the
neighboring room light.

| Room | F4 lock | F22 lock / light | F28 | F58 | Source lock position |
| --- | --- | --- | --- | --- | --- |
| 0 | 57 | 58 / 59 | 149 | 218 | (793.672, -69.551, 83.052) |
| 1 | 60 | 61 / 62 | 150 | 224 | (754.389, -130.365, 83.058) |
| 2 | 63 | 64 / 65 | 151 | 231 | (804.154, -80.274, 83.141) |
| 3 | 66 | 67 / 68 | 152 | 244 | (743.675, -119.088, 82.880) |

The decisive room trial needs a real offered lock, exact F4 generation and
F22 applied revision before and after one ordinary shot. Read native current
position through the same simulator. Preserve an unshot room as a control.
The room source graph `817a474e` reads the physical position and vitality.
It has bands at 0, around 0.2–0.4, around 0.5 and 0.99–1.0. Trigger 27
creates `817a477c` and `817a477d` at multiple markers in the high band.
Determining physical collision and whether the shot changes a position,
damage state or allocation requires observation. [Room graph](roi-raid-vosik-source.json.gz)

Once actual closure is qualified, the installed F33:144 `of_area_wipe`
can include players and exclude Inside each confirmed closed F58 room.
The F24:47 holder `ho_wipe` attaches source entity `817a46b5`, whose
`817a46fb` graph uses kind24 with a 0.25-second action delay and damage
specification `817a4743`. Observe an actual outside death and inside
survival before treating that projection as the native density result.
The existing singleton-F12 F28 sampler can qualify a current Guardian's
occupancy. [Room query source](roi-raid-vosik-room-query.json)

The separate authored F4:5 `o_wipe_object` contains countdown component
`817a4742` with identifier `68337cd1`, a 14.0-second duration and rate 5.
Its expiry pattern `817a476d`, `instant_wipe_keep_super`, selects player
entities and checks the inverted attached-effect predicate `8080233a`
at offset 0x154 for identifier `aab4e62c` (`invincibility`).
The true-branch `80802388` action attaches that same `817a46b5` wipe entity.
The pattern then removes the countdown source. This source can punish a
player without the protection effect. The current serving path leaves the
countdown unarmed until the intended safe-room protection can be qualified.

### Bounded read-only shot observation

Run the observer on the approved Linux host from a source copy containing
the retained damage contract. Use the trial's owned emulator PID, its
process start ticks, and the active per-connection trace.

```sh
python3 tools/ps4/roi_vosik_room_observe.py OWNED_PID ACTIVE_CONNECTION_TRACE \
  --start-ticks OWNED_START_TICKS --seconds 18 --interval-ms 125 \
  --output ROOM_PROBE.jsonl
```

One bounded process records all four locks and lights under the same
Current192, admission, open socket, Guardian life and source-checked image.
It joins each live object to both words of the exact authored placement
identity. The paired device and damage components must also have the same
full current owner. It records current position, requested target, applied
and immediate revisions, independent current and secondary damage meters,
the native dead bit, and the Guardian's exact `80aaa3a5` attachment
(`invincibility`, `aab4e62c`) separately from damage flags and health.
Every JSONL row includes wall-clock bounds and original connection frame
orders. Only the current trial owner supplies any controller action.

1. Capture original room allocation authority and the corresponding bound
   F4 record. Confirm the native renderer shows an offered room and the
   sampled full lock owner is stable. Keep at least two coherent samples
   with a clear view of the lock and an unshot room on the same run.
2. Record the single ordinary shot's UTC start and release timestamps in
   the existing controller journal. Save before and after screenshots.
   Preserve the original C06 F4 generation/presence, F22 position/revision,
   F28 occupancy and any associated C12 frames within the observer's frame
   bracket. A sampled frame overlapping the shot is a transition sample.
   The last coherent row ending before input and first coherent row after
   its release provide the initial comparison.
3. Compare lock damage and native motion while the full owner and allocation
   generation remain constant. A meter change with unchanged motion leaves
   the server-side close request unresolved. Motion with unchanged applied
   revision and target is a candidate local response. A new target/revision
   needs its original server authority identified. Record the visible barrier
   and actual physical obstruction separately. A missing object or a
   different lifetime cannot establish closure by itself.
4. Before any native density cutoff, retain current F28 occupancy and the
   owned protection attachment sample from inside the confirmed closed room.
   Compare the cutoff with a separate unprotected control and keep genuine
   death/survival and damage reports. Attribute any enabled vitality assists
   in the journal. This distinguishes attachment from raw invulnerability
   flags and from survival under increased health.

An older build can reach `await-density` without these room allocations.
The shot comparison requires an actual offered lock. The observer reads game
memory and the original connection trace. The trial owner controls input.

## Post-Vosik travel

- Boss clear trigger F29:228 references scenario F58:296 from config
  `817a4625` definition +0x98. Its map24 bounds are `(838.572, -69.866, 62.298)` to
  `(846.368, -63.712, 70.298)`. Cross it on the supported route below
  the arena. The transition stays on map24 and enters `nest-exit`.
- The Nest exit door scenario F22:45 binds instance `05bccd37e3a62ea2`,
  world table `817eb357` offset 4224, template `817eb36f` at
  `(779.549, -55.705, 83.551)`. Scenario F22:46 binds the destructible fan
  instance `fbf7ab175552361b`, table offset 7104, template `817eb373` at
  `(739.426, -124.307, 88.963)`. The physical route and endpoint polarity
  still need observation.
- Follow the hallway progression to F29:229, bound in
  `817a462d` definition +0x98 to scenario F58:330. Its map24 bounds are
  `(793.948, 329.274, 95.307)` to `(807.712, 337.914, 104.307)`.
  The owned crossing requests the installed Siege cinematic. Verify Current
  184 and actual F6:96 Started then Retired before accepting playable Siege.
  [Siege ingress](roi-raid-siege-ingress.md)

All listed positions and bounds come from installed tags. Confirm actual
walkable floor and use ordinary movement across the triggers.

## Source and offline verification

The geometry artifact uses `tools/ps4/trigger_volumes.py` with the tracked
raid source, installed tag extracts, the normalized 56578 ELF and the
existing legacy type reference. The nine selected keys are scenario
`2abaeb83:58:335/351/296/330` and encounter
`9d51e118:58:184/218/224/231/244`. Its retained source hashes and complete
typed layouts anchor the records.

The selected visual profile comes from `817a4757+0xec0` (trigger 1,
position 0.99 through FLT_MAX). The damageable profile comes from
`817a475c+0x1f20` (trigger 9, position 0.39–0.41). That branch has a ten-second
sustained action and follow-ups at 11.5 and 12 seconds. The source has
other bands with distinct actions. The serving policy selects 0.4 for
the current eight-second Normal monitor window. It retains separate
native applied-motion and death evidence.

The ordinary encoded-C06 regression verifies that the committed arena match
arms the first batch, all three written dispenser endpoints start the clock,
the selected visual and damageable device requests are written, and ordered
living/dead bound F4 reports retire the selected objects and publish the
second batch. It caught the clear effect accidentally reallocating monitor 0
through a failed index parse. The parser now explicitly rejects a nonnumeric
suffix. All `TestROIRaid` cases passed on the isolated copy in both BAP
(15.271s) and game (9.965s). The focused race run passed in BAP (12.419s)
and game (3.262s). Pinned staticcheck v0.8.1 passed after an error-message
capitalization correction. No native Nest success follows from these tests.

The later bounded-offer regression reaches damage through the original
encoded shield witness, expires the damage window, and checks the actual
offered F4 allocations, F22 targets and withdrawal. The expiry preserves
the Guardian's native life, the round and the wipe holder. The widened
raid cohort passed again in both BAP (16.167s) and game (11.431s), and pinned
staticcheck passed. The observer's four offline controls passed on macOS
and epyc2. The actual shot, closed collision and density cutoff remain
native acceptance boundaries.
