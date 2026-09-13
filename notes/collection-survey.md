# Collection survey

Generic persistent objective updates and restart/launch reprojection are now
available through `/debug/quests/progress`; see
`notes/quest-progress-persistence.md`. This does not supply the missing rare-drop
eligibility/award handler described below.

## Current result: harvest and quest counters are separate

The completion follow-up is in `notes/quest-completion.md`: a real harvest
left the prepared quest at 9/10; a controlled [10,500] counter update displayed
Completed but did not advance/remove the step or award rewards. A hardware
bounty and final quest turn-in identify the additional server transactions.

September 11's controlled Patrol trial collected a Mothyards Spinmetal node
and emitted C12 `[1504,2677]` at frame 2038. The quest stayed at **0/10** and
**0%**. No main `0x7b` update followed for 270 seconds, before an explicit
inventory probe ended that observation window. The default server still
does not evaluate or persist a harvest award.

Three independent paths are now demonstrated:

| Operation | Wire state | Observed result |
| --- | --- | --- |
| Resource activation/harvest | S05 `bdf9e3c6:4:3`, then C12 `[1504,2677]` | Client performs harvest; no automatic inventory or quest credit |
| Controlled ordinary Spinmetal projection | Selected character `root.0.3.1[9]`: kind `863a`, key 0, quantity 1 | Spinmetal appears in Materials; quest remains 0/10 |
| Controlled quest progress | Quest runtime item's positional `root.6` value array | [1,0] displays 1/10 and 0%; [2,50] displays 2/10 and 10% |

The quest's raw kind is `9738`, public hash `638f8101`, active definition
`80a62e20`. Its `808019c3` array contains indices **447 and 448**. These are distinct
from earlier objective-definition references `0179/017a` and the public
manifest objective hashes; they are not required to address the UI counters. The manifest maps Materials Gathered
to `2634200877` (target 10) and Arc Ability Kills to `2392690548` (target 500).
Zeptocyte Cores resolve to kind `9142`, public hash `3134344707`, definition
`80a62792`; this trial did **not** observe a retail rare drop or establish its
probability, eligibility policy, or whether retail also emits a core item row.

The `0eb6ac38` quest item uses schema `80801732`. Its `root.6` is an
array of eight biased signed-32 objective values, ordered by the quest's
objectives: **slot 0 materials, slot 1 Arc kills**. A control swapping the
`root.5` selector/value pairs to [448,447]/[50,2] displayed **10/10 and 0%**,
not 2/10 and 10%. Setting every `root.5` entry to -1 still allowed [1,0]
to display 1/10. Finally, updating **root.6 alone** to [2,50] displayed
2/10 and 10%. Thus root.5 is not necessary for these counters, and the
observed UI reads their values positionally. Its broader purpose remains open.

The minimal supported update is **263 bits / 33 bytes**: root.0..5 absent,
root.6 present with eight 32-bit biased values, then one zero padding bit.
It leaves the kind, identity, progression/perk state and root.5 untouched.
These are **quest item state**, not the resource controller's sensed placement
integer or a shared universal objective row. Older notes calling runtime key
`60000019d42416a9` an objective-counter candidate do not identify this quest's
counters. Likewise, the old byte-oriented "tail selector" spans part of the
actual bit-aligned selector array; it is not a standalone uint16 schema field.

`BuildQuestObjectiveDelta` / `DecodeQuestObjectiveDelta` implement this bounded
form. `tools/quest_objective_probe.py` sends the explicit
`quest_objective_probe` debug event; the server validates the selected quest,
values and main session, then allocates live resource/app sequences. It does
not grant loot, persist progress, or run automatically on a harvest. The
endpoint's ownership/sequence/no-award behavior is unit tested, and its exact
wire body matches the independently constructed, live-accepted probes.

Durable evidence: `captures/rpcs3/analysis/20260911-collection/spinmetal-quest-counter-trial.json`
and accompanying `quest-*.png` / `spinmetal-projected-inventory.png`.
`tools/input_examples/routes/cosmodrome_spinmetal_quest_observed_a.json` records
the successful approach to node [-352.086304,-575.064575,11.206281]. Confirm
the live placement before reusing it: activation placement varies.

A separate limitation surfaced: captured main launch updates replaced the
DB-seeded quest's selected reference. Reseeding after launch restored the
quest UI. Item presence in SQLite alone therefore does not establish that a
quest is active in the client throughout startup.

The next gameplay implementation must bind a harvest to authoritative instance
state, deduplicate it, evaluate ordinary and eligible rare loot separately,
persist the resulting inventory/objective changes atomically, and project
them on both live updates and reload. Neither a successful interaction nor a
diagnostic 1/10 display demonstrates that missing award policy.

## Confirmed quest candidate

The live Titan can display **A Sword Reforged / Essential Elements (Arc)**:
raw item kind `0x9738`, public hash `0x638f8101`. The initial UI shows
Materials Gathered **0/10** and Arc Ability Kills **0%**. This was seeded
explicitly, bypassing prerequisites, using
`tools/input_examples/quests/essential_elements_arc.json`. The debug endpoint
creates the quest item/reference, but does not synthesize objective-counter
rows. Its zero display does not validate counter progression.

The step asks for Zeptocyte Cores from Spinmetal in the Cosmodrome. These are
rare node drops, so an ordinary Spinmetal award need not increment this quest.
This agrees with the live Arc flavor text and the
[quest walkthrough](https://www.destinypedia.com/A_Sword_Reforged).
The earlier Withstand the Elements step (`9731` / `2229c2f9`) has only an
Incomplete checkbox; it is a poor numeric-counter test.

Evidence: `captures/rpcs3/analysis/20260910-collection/`. The world is reached
through Restoration (`08c395f3cf0b10f4b3a6a406`), not a working Patrol launch.
**In that initial survey, no Spinmetal harvest or sword-material increment was verified; the final UI
still showed 0/10 and 0%.** Luna searched the field, industrial surroundings,
an open metal shed and a rock cave. The cave was entered and empty. A supposed
second interior was actually an outdoor metal alcove; supervisor review
rejected that claim. The bounded search does not prove resources are absent
everywhere or establish why none were found. Resource activation and a real
harvest interaction remain unresolved prerequisites for the count experiment.
See `final-result.json` and `resource-search-landmarks.json` in the evidence
directory.

## A collectible reports an incident

Luna first located a **Revive Dead Ghost** prompt inside the Steppes metal
shed, using only controller movement. It is a collectible, distinct from the
mission's **Deploy Ghost**. The measured console pose is
`[-28.085468, -633.118164, 10.733101]`, yaw `4.114332`, pitch nearly zero.
The guarded route `tools/input_examples/routes/steppes_shed_dead_ghost.json`
revisited it in 8.96 seconds and verified the prompt by OCR. It stops before
collecting. Luna then performed the first two-second Square hold in the same
resumed fast/low-reasoning conversation.

Observed result: the prompt disappeared, blue particles appeared, and no item
notification appeared during the subsequent dwell. A later quest-menu check
still showed 0/10, as expected for a Dead Ghost rather than a sword material.
The prompt returned after restarting both emulator and server with the same
post-pickup database. A second guarded revisit passed in 8.79 seconds, and a
second Square hold removed the prompt again. Thus the current end-to-end flow
does not preserve this collection across reload. Evidence:
`dead-ghost-reload.json` in the same directory.

The new pickup generated secondary selected-account C12 at live frame **4565**:

- Two event IDs: **1504, 1777**.
- No optional arguments.
- **74 bytes** of event-specific payload, whose field semantics remain opaque.
- No new C06 report, nonempty authoritative S05 sensor update, generated main
  request, or main resource-list update in the window from two seconds before
  input through ten seconds after release.

The generic incident decoder written for the story work parses this new input
without changes. The repeat pickup emitted the same IDs and payload length
(frame 747 in the second run), with changed opaque bytes at offsets 0–3 and
45–53. Those differences are not yet assigned field meanings. A family-1 C06
report `d7f68da0:1:34` followed the repeat pickup; this identifier also appeared
63 times during the first run, including before collection. It is not sufficient
evidence for a dedicated collectible sensor. Neither trial produced a nonempty
S05 or an inventory/quest projection in the interaction window.

The Go regression test `TestDeadGhostCollectionIncident`
checks both IDs, payload length and every truncation. This is a novel live
input, not replayed collection traffic. Compact paired visual/input/packet
evidence: `dead-ghost-control.json` in the evidence directory.

The current activity adapter accepts only single-event mission incidents
2934/2805 and their matching ship sensor. It discards this two-event collectible
incident; the activity's persisted state remains at `phase: crash_site`, with
only `created` and `opening-ready` events (including the new instance after
reload; see `activity-state-after-pickups.json`). No generic collectible ownership,
loot evaluation, quest-objective increment, or reward projection follows.
The pickup's local disappearance does not establish any of those server effects.

This is why collection progress should not be modeled as blindly echoing a
sensor report or incrementing a counter for every Square press. The next
necessary evidence is a real resource-node interaction, its incident/sensor
identity and loot outcome, followed by a decoded objective-counter projection.
Collection and quest state need persistence at the correct account/character
scope, plus duplicate-event handling independently of activity lifetime. The
wire envelope alone does not identify that scope or the award policy.

The next implementation should separate these concerns:

1. Decode and identify incident-specific payloads, including the actor and
   collectible identity, before assigning gameplay meaning to event IDs.
2. Evaluate collection eligibility and any loot roll against durable state.
3. Update the appropriate collection ownership or objective progress exactly
   once; activity-local deduplication alone cannot survive a reload.
4. Project the resulting state to the client and rebuild it on login.

The current debug quest update (`v2/internal/bap/quest_update.go`) emits a
quest item and selected reference; it provides no generic numeric objective
update. A seeded 0/10 quest and an interaction animation therefore exercise
only the endpoints of the missing path, not successful progression.

## Reproduction tooling

Use deterministic menu setup before the in-world driver. The survey and pickup
descriptions are `cosmodrome_spinmetal_survey.md` and
`steppes_dead_ghost_pickup.md` under `tools/input_examples/routes/`. Preserve
Luna's thread ID across pauses with `--resume`; do not run two controllers at
once. The existing mission-route runner performs guarded memory revisits.

`tools/analyze_collection_trial.py` correlates the driver's recorded input
times, poses and screenshots with main/activity traffic. It retains C12
payloads, first C06 identifiers and S05 record payloads without inventing pickup
semantics. Generated main requests/completions (`0a/0b`) are retained too.
Full command shapes and run history are in
`progress_logs/2026-09-10-collection-survey.md`.


## Manual exploration follow-up

The user supplied a Spinmetal image and confirmed it is sparse. Its appearance
is an upright branching metallic plant with curled silver leaves, not ordinary
thin grass. The survey route now reflects that reference. Earlier negative
searches do not establish that resource nodes fail to spawn.

The user then drove through VNC, independently confirmed enemies, reported a
death, and accidentally crossed a load boundary. At reset request the client
showed **LOADING** while PINE and activity traffic remained live. Compact
traffic and the final pose are in
`captures/rpcs3/analysis/20260910-collection/manual-exploration-incidents.json`.
New multi-ID incident groups decoded successfully, including
`[606,1484,1662,2184]`; exact death timing, cause and event meanings are unknown.
The full session was preserved before the requested restart. Connection and
reproduction details: `progress_logs/2026-09-10-collection-vnc-handoff.md`.

## Public Mothyards host

The September 11 expanded survey reached the Mothyards aircraft-wreck field
with Luna and completed a 30-second dwell. This required a new third activity
socket: public reference **48 / a9276ae3** is separate from Restoration's
insertion reference **56 / 2ea8fb98**. The old late-readiness handler silently
reused its already-sent insertion phase, and the shared instance rejected a
third stream. The scoped preparation/admission path now reaches peer role 2,
current48/requested56, and clears the loading overlay with all three sockets
alive. This evidence alone does not establish destination entity ownership.

`captures/rpcs3/analysis/20260911-collection/mothyards-host-trial.json` preserves
that host trial's references and packet counts. The paired
`mothyards-first-entry.json` contains Luna's measured poses/observations.
`tools/input_examples/routes/cosmodrome_mothyards_entry.json` revisits the
boundary and wreck field; it does not collect or award anything. No Spinmetal
was observed in that initial Mothyards trial.

The separate first-entry ownership implementation responds to the client's
C20/C19 masks and C1a purge, generates live membership/reference updates, and
projects the three destination sensor scenes with live ownership and sequence.
The primary scene is filtered to the 21 shared `4786c0e0` records; the other
35 reference records belong to The Dark Within rather than Restoration.
`mothyards-filtered-handoff-verification.json` in the September 11 evidence
directory passes live claim/purge masks, all three current references, scenes
and sequences. A Vandal subsequently attacked and killed the Titan in Mothyards;
`mothyards-vandal-death.png` preserves that visual entity evidence.

These checks cover first entry only. Arbitrary public-host admission, return
scene serialization and pickup accounting remain unverified/unimplemented.
Extended exploration also encounters a separate unresolved emulator stall:
a burst of invalid fragment programs, a frozen image, and stopped activity
traffic despite PINE reporting running. Filtering the primary scene did not
eliminate it. Native evidence and run history are recorded in
`progress_logs/2026-09-11-cosmodrome-map-collection.md`. No whole-map or
collection-success claim follows from the first-entry verifier.

## First Forgotten Shore entry

The public Mothyards reference48/a9276ae3 leads through the waterfall canyon
to Forgotten Shore88/86308fe4. `shore.go` now prepares and admits a fourth
activity stream, preserving the Restoration primary descriptor and projecting
the Warmind reference's public scenes with live ownership. Preparation accepts
reference-only/empty-peer deltas and the complete initial identity+peer packet.
The source claims abdicated masks after a100ms coalescing window even when the
optional abandonment packet is absent. Shore ownership uses slot6, distinct
from the first Mothyards entry's slot7.

Run P passed all first-entry wire checks and a five-hop measured route in
101.4seconds, including a30-second current88 dwell and the coastal-road revisit.
Evidence: `shore-handoff-verification.json`, `shore-route-verification.json`,
and `shore-coastal-road.json` under the September11 collection analysis directory.
The preceding O run visibly displayed FORGOTTEN SHORE and Luna followed the
canyon to a rusted ship hull. Its subsequent dwell encountered the recurring
invalid-fragment-program stall; `shore-coast-stall.json` records that limit.

`cosmodrome_forgotten_shore_entry.json` and `cosmodrome_shore_coast.json` under
`tools/input_examples/routes/` preserve the measured route. A short forward
input can stop before the boundary while preparation finishes; the replay
waits and sends the observed second one-second advance. First entry is verified;
return scenes, fifth-host admission, full-map coverage and Spinmetal awards
remain unverified/unimplemented. Luna's extended P search reached the contested pillar approach and ended after three Dreg deaths and a later emulator/game stall. No Spinmetal prompt or award was observed. See `shore-dreg-death.json`, `shore-pillar-approach.json`, and `shore-late-stall.json` in the same evidence directory.

### Manual Shore survey

Run Q repeated the five-hop entry in 101.1 seconds and passed all nine Shore
wire checks. Manual memory probes then inspected the eastern cliff base,
several rusted/broken hulls, an open bank overlooking the boats, and the western
seawall base and road. No Spinmetal prompt or harvest was observed. This is a
partial visual survey, not proof that resource nodes cannot spawn. Rocketyard
was not reached, and collection accounting remains untested.

`captures/rpcs3/analysis/20260911-collection/shore-manual-survey-q.json`
records 27 probe/inspection attempts, including failed writes and excluded
targets. Several guessed heights landed beneath terrain; northward probes
reached the sea's Turn Back boundary. The final bad south-road target also
became a falling respawn location. The actor guards refused recovery while the
player was falling/dead; the run was stopped. Do not reuse excluded targets or
treat their views as searches of playable terrain.

`tools/input_examples/routes/cosmodrome_shore_survey.json` adds four measured
endpoints to the verified entry route. Its complete nine-hop sequence has only
been format-validated, not replayed. The open bank and seawall road endpoints
were individually revisited successfully. No server or emulator behavior was
changed for this run.

## Native Patrol and retail Spinmetal comparison

The user subsequently corrected the original location report: they did not
find Spinmetal at the assumed earlier spots on Xbox One, but did find it in
Mothyards. The two stored Steppes endpoints remain useful navigation references;
they are not confirmed retail resource spawns, so their empty emulator views
are not evidence of a spawning defect. New PS3 capture
`captures/ps3/traffic/20260911-190224/` contains another Cosmodrome Patrol load
and has not yet been analyzed here.

Native Patrol the Cosmodrome (`08f4baea4f10d7e5ee830d`) now reaches playable
Steppes 56 through the July 30 capture-derived initial two-stream bootstrap in
`v2/internal/bap/patrol.go`. Previously this selection fell through to Tower
selected-account traffic and visibly loaded Tower Plaza. This is a native
Director selection with no activity override. The isolated test save uses a
level 17 Titan and the existing Mars companion-inventory Director catchup;
that fixture setup is not earned progression or a general unlock solution.

The bootstrap binds separate primary/world streams to a launch instance,
rewrites live tokens/peer identities, sequences setup and membership phases,
and tolerates a differently coalesced initial sensor batch by flushing the
pending initialization when the final observed readiness record arrives.
This is not a generic C06 sensor decoder. Native Patrol now also uses the shared
first Steppes-to-Mothyards admission and ownership transfer, after the user's
VNC walk exposed that only Restoration had been wired to it. The native
two-hop replay passed in 46.7 seconds with a 30-second destination dwell and
all nine wire checks passing. Return travel and later Patrol hosts remain
unverified/unsupported. Unknown gameplay does not award captured rewards.
See `progress_logs/2026-09-11-patrol-mothyards-handoff.md` and
`captures/rpcs3/analysis/20260911-collection/patrol-mothyards-handoff-verification.json`.

Both user-matched retail Spinmetal locations were visited in actual Patrol.
No node or harvest prompt appeared at either; inventory rows and progression
JSON remained unchanged. A Dreg killed the player during the first extended
inspection, and normal respawn succeeded. This establishes neither a harvest
nor a counter update, and does not prove resource nodes can never spawn.

The second camera-only reference now has a measured settled root
(2.382932,-648.711914,7.630956). A steep downward view still defeats the
actor-camera matching guard; the replay uses level pitch there. The complete
two-hop route `tools/input_examples/routes/cosmodrome_patrol_spinmetal_references.json`
passed in 16.7 seconds with a 3 second dwell at each endpoint. Evidence and
comparison screenshots are recorded in
`captures/rpcs3/analysis/20260911-collection/patrol-spinmetal-comparison.json`
and `patrol-spinmetal-route-verification.json` in that same directory.

The subsequent [initialization trace](collectible-initialization.md) found no
missing records in the three reference bootstrap snapshots; all 285 world
record payloads match. Headless Ghidra tracing establishes typed sensor-state
dispatch and a separate loot eligibility path, but has not mapped a Spinmetal
placement to a record or identified its visibility control. Later reference
updates remain outside the current fixed Patrol bootstrap implementation.

## New PS3 resource references and pickup traffic

The user subsequently collected Spinmetal on PS3 in capture
`captures/ps3/traffic/20260911-192704/` and positioned the emulator at two
Mothyards references: rusty metal panels and a cargo truck. Both roots/views
are preserved in `mothyards-spinmetal-ps3-reference*.json/png` under
`captures/rpcs3/analysis/20260911-collection/`. No emulator node/prompt was
recognized, and no emulator harvest was attempted.

The reported first pickup correlates with C12 events 1504/2677 at 19:54:11.449,
followed 138 ms later by a selected-character resource delta. Slot 9's field 2
is 14 in that delta versus 13 in the earlier full row (compact kind 0x063a,
runtime key zero). The active kind table independently maps index 1594 to
Spinmetal (public hash `abc94391`, definition tag `80a6136c`); see
`captures/ps3/analysis/20260911-spinmetal/item-kind-resolution.json`.
This establishes a Spinmetal stack increment, not a sword-quest increment.
No 0x0259 request occurs in the pickup window. Two world S05 records,
`a2f66e1a/3/24` and `/3/21`, change about ten seconds beforehand. Their timing
fits the user's glow observation but does not establish spawning behavior.
See `progress_logs/2026-09-11-ps3-spinmetal-reference.md` and
`captures/ps3/analysis/20260911-spinmetal/pickup-and-preceding-sensors.json`.


## Verified Spinmetal visibility and live collection

Subsequent controlled tests identified Mothyards `bdf9e3c6`, family 4,
authoritative schema `808007d9`, as the seven Spinmetal activation controllers.
Advancing the observed change counter with enabled=true creates a resource;
advancing it with enabled=false removes it. A boolean-only change is not
sufficient. Nodes can appear at different placements from the PS3 reference.
See `notes/collectible-initialization.md` for exact fields, the hardware respawn
sequence, and isolated runtime evidence.

A visible node was collected in RPCS3 and emitted C12 `[1504,2677]`, matching
the PS3 pickup. Its event position exactly matches the node entity's position.
The local server sent no corresponding inventory update, so **inventory and
quest credit remain unimplemented for this harvest**. Evidence is
`captures/rpcs3/analysis/20260911-collection/spinmetal-live-pickup.json`.
This does not establish a Zeptocyte Core drop or sword-quest progression.
