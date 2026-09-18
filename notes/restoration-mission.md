# Restoration mission adapter

Restoration uses the package scenario `80cb802b`
(`act_cosmo_m0_5_hangar:scenario_client`). The embedded normalized catalog
contains all 22 scenario states. The opening Steppes state is `ae426d94`;
Dock 13 is `d3ee6535`, map bubble 13 / wire reference 104, hash `d2fc7db9`.

The adapter resolves interaction and encounter endpoints by authored name,
registry, family and selected scenario state. It correlates both owned Ghost
incidents (2934/2805) with the complete sensed interaction, first at
`obj_placement_m0_5_o1._object`, then at `obj_placement_m0_5_o2._object`.
The second interaction activates the Warp Drive objective. The private Dock
transition preserves the coalesced preload→ready path in the June 16 recording.
RPCS3 can explicitly report state2; the adapter acknowledges it with sparse
current-stream membership, without a nonexistent loaded fixture. Live O
verified both original streams continuing after this acknowledgment.

Dock entry is the owned `pt_final_fallback` trigger. Groups
`sq_amb_fallen_north_2` and `sq_amb_fallen_south_1` must have been active and
subsequently clear before Riksis and the first three supporting Vandal groups
activate. All four Archon groups must clear before the mission award. Input
sequence and phase checks reject stale or out-of-phase group reports.

The [mission walkthrough](https://portforward.com/games/walkthroughs/Destiny/Restoration.htm) and [recorded transcript](https://www.ishtar-collective.net/transcripts/restoration) corroborate the authored order: wreck scan, underground map scan, Dock encounter, Riksis and surviving enemies, then the drive. They orient navigation and the high-level flow; hardware records establish exact owned inputs and wire effects.

Hardware evidence is
`captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl`:
ship interaction frame 2637, network interaction 3262, Dock trigger 3664,
initial encounter clear 4087, Riksis death 5133, final supporting group clear
5315. The native capture test finishes only at 5315. Commands use bounded
capture-backed state rows, keyed to actual owned events rather than capture
elapsed time. The complete scene remains partly capture-backed; the scoped generated-local
comparison below has completed live combat and delivery.

The opt-in `-restoration-local-initialization` comparison replaces only the
33 local Dock sensors, preserving the complete native ownership header,
record order and 67 remaining records. Modes are `constructor`, `triggers`,
`bindings` and `members`; the latter adds named north/south member-demand
annotations to the typed AI-objective bindings. Fresh R verified `members` through actual 13-kill completion, results and four-second Continue delivery into ordinary inventory. Constructor/triggers/bindings alone remain untested. The older complete-roster builder is a separate codec
experiment, not the admission implementation. See
`notes/mission-initialization-review.md` for field provenance and limits.

The network terminal's measured player position is
`[-15.710691, -703.830139, -0.522546]`, yaw4.725824. Its recorded route is
`tools/input_examples/routes/restoration_network_terminal.json`, verified by
replay in fresh runs I and J. It was established through a bounded diagnostic
marker placement followed by real controller movement; this is not continuous
entrance-navigation proof. The real Deploy Ghost prompt alone did not prove
interaction success. Cage closure and ship-endpoint lifecycle rows were both
insufficient in runs I/J, which still omitted the world player token update.
Native world player rows2654/2851 mirror the primary token list transition;
`de0933db` identifies network object53 and `6607d3fa` identifies ship object52.

Live M verified the second scan after preserving the ship lifecycle over
28/30/36-second owned deadlines. Both decoders were LLVM. Ghost stopped
scanning the wreck; actual Square at the measured terminal produced owned
incidents2934/2805 plus endpoint53 sense and advanced the durable phase to
`find_warp_drive`. Immediate delivery with the same rows in L was insufficient.
This proves the staged lifecycle fixes that comparison, not that every retained
native row or exact delay is minimal. Evidence lives in
`progress_logs/restoration-20260917-evidence/live-m-network-input.json` and
`live-m-network-state.json`. Ordinary traversal has reached the Dock loading boundary at
[111.1403,-591.6521,10.0805]; the measured corridor route is
`tools/input_examples/routes/restoration_dock_entry.json`. P then verified native ownership/scene admission into104, the actual owned
entry trigger, both ambient squad active witnesses and visible enemy actors.
The capture-backed initial encounter baseline is proven. P then cleared both
ambient groups through actual kills, activated Riksis and three supporting
squads, and observed all four groups progress from3 to4. Riksis took normal
weapon damage, but the activity streams closed before his death; ten kills and
zero deaths were persisted. The initial disconnect followed20.659seconds without a primary reply during dense C06 traffic; the shared private-scene liveness handler now includes Restoration. Fresh Q completed all13 actual encounter kills, displayed13kills/5precision/0deaths, and returned to Orbit after the established4second Triangle hold. The same Scoutmail and Calcutta-LR1 reward identities moved from pending slots163/164 to ordinary slots55/103, with no pending awards. XP increased by2865:565combat+1800mission+500owned quest. Fresh R `members` also cleared the same encounter scope with13kills/4precision/0deaths and identical565combat XP. All 96 scene sensors had initial_pending=false, the owned entry trigger fired, and all 9 ambient actors spawned. Both ambient and all 4 Archon groups supplied active4 then clear2; no admission or encounter gate was relaxed.
Guardian interior poses are unsafe before Restoration admission: two scoped
probes canceled the pending reference and ended in Misadventure.

Combat XP is mission-specific: tag2547=20, tag2633=35, tag658=20 and
Riksis tags1411/198/2954=250. All22 retail kills sum to850 combat XP,
separate from1800 mission XP and any owned quest-step award.

Unresolved: later Archon support replenishment conditions. Sparse boss auth
updates at 4518/4898 change fields 12/13 while client group state stays active;
those changes are not proof of a squad-clear signal. The named boss actor
reports a separate normalized four-bit field8, falling through10 before4518
and6 before4898. Its runtime vitality meaning and the retail threshold rule
remain unrecovered; see
`progress_logs/2026-09-18-restoration-actor-threshold-candidate.md` and
`progress_logs/2026-09-18-restoration-actor-producer.md`.
The adapter currently activates the first supporting wave only. Q proves
completion of that scope; native22kills comprise9ambient,9support,1boss and
3incidental public kills, so22 is not a required total. Q also exposes two
display gaps: the secondary summary reports1primary weapon kill instead of13,
and Orbit/character level remains14 after the actual level15toast and persisted
level15. These do not invalidate reward delivery, but full display accuracy
remains pending. Evidence:
`progress_logs/restoration-20260917-evidence/live-q-completion.json`
and associated Q screenshots.

A fresh T run verified the corrected primary-kill event and outgoing counter at
1/1, then exposed a death-path limitation: client cleanup can report both
ambient squads clear after the player dies. The existing gate advanced after
only one kill. Normal Square respawn produced owned incident469/2952/174 and
a new playable actor, but this did not repair the already advanced encounter.
The adapter now suspends encounter advancement after an owned death in Dock or
Archon combat. It retains sequence observations but discards unfinished groups'
active witnesses. A validated primary owned respawn (76-byte incident469/2952/174)
resumes observation. Unfinished groups need a new active4 then clear2; proven
pre-death clears retain their witness and still require the latest state2.
A fresh live active4 reopens a previously completed group, while late active
reports during death cannot create or erase earned completion. Initial spawn uses
different tags469/2841/1623. Tests cover native Warmind respawns56885/57627,
foreign owners, non-primary streams, duplicate delivery, late post-death active
reports, and SQLite reopen. This guard prevents false victory; it does not
implement checkpoint authority or prove enemies repopulate after a wipe.
Q/R prove the no-death path; U also proved ordinary ambient respawn recovery.
Checkpoint rollback remains unimplemented. Integer level
publication now follows actual rank changes, but T's assistance loss has not
been causally attributed to the former redundant same-level integer update.
Evidence: `progress_logs/restoration-20260917-evidence/live-t-first-kill-death.json`
and `live-t-respawn.json`.


U proves real ambient recovery with the death gate: surviving enemies remain,
fresh active4→clear2 reports after normal respawn permit legitimate advancement
after nine kills. It also exposes a second recovery gap: a later death erased
legitimately completed support-group witnesses, leaving a softlock after11 real
kills and5 deaths. The script now preserves those proven pre-death clears while
invalidating unfinished groups, including through SQLite reopen and repeated
deaths. Tests also verify that a genuine live reactivation reopens a completed
group. A fresh live run must verify that correction. U's same valid player component
returned from100x assist limits to native limits immediately after earned XP,
even with conditional integer-level publication. Repeated bounded player-only
assistance is explicitly diagnostic and does not prove unassisted survival.
See `progress_logs/restoration-20260917-evidence/live-u-recovery-negative.json`.
