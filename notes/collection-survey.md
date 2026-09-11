# Collection survey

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
**No Spinmetal harvest or sword-material increment was verified; the final UI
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
