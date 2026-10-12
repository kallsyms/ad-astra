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
5315. The native capture test finishes only at5315. As of September26, commands
and complete private scene snapshots use typed generated state, live clocks/seeds
and current player identity. No runtime Restoration capture reads remain.
Default Dock entry uses the named `members` policy validated in the earlier R
trial; `constructor`, `triggers` and `bindings` remain diagnostic alternatives.
Refresh/reentry retains existing state, including cleared squads. This new complete
generator has not yet had remote gameplay acceptance; earlier live results below
apply to their recorded revisions. Cosmodrome ambient population is still required
public-world work. See [the generation log](../progress_logs/2026-09-26-story-generation.md)
and `notes/mission-initialization-review.md` for annotation provenance.

Readiness tracking is now scoped to the requested reference and load-generation
flags. Explicit0→2→3 and coalesced0→3 are supported; late2 cannot rewind the same
ready goal, while a changed goal/generation resets tracking. This is reconstructed
story policy, not a proven universal native rule; Tower retains its independently
validated shared behavior.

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
`progress_logs/2026-09-18-restoration-actor-interface-boundary.md`.
The adapter currently activates the first supporting wave only. Q proves
completion of that scope; native22kills comprise9ambient,9support,1boss and
3incidental public kills, so22 is not a required total.

Fresh V verifies the corrected display path: actual Mission Summary primary13
matches total13, Activity Rewards shows13kills/4precision/1death, and both Orbit
and Character show earned level15 after Continue. The same Scoutmail and
Calcutta-LR1 identities moved pending163/164→ordinary55/103 with no pending
awards; XP101941→104806 remains565combat+1800mission+500ownedquest. See
`progress_logs/restoration-20260917-evidence/live-v-members-recovery-completion.json`
and its screenshots.


The death/respawn gate now preserves groups whose owned active4→clear2 was
proven before death. Unfinished groups lose their active witness and cannot
advance while interrupted; normal owned primary respawn resumes observation,
and survivors need a fresh active4→clear2. A reopened live group invalidates
its old completed status. Native respawn uses76-byte incident469/2952/174,
distinct from initial spawn469/2841/1623. Tests cover ownership, stream,
duplicates, late cleanup, reopening, repeated death and SQLite reopen.

Fresh V verifies the actual recovery path: after nine ambient kills and one
support kill, assistance was stopped and its matching receipt restored native
limits. A Vandal Shock Rifle caused one real death. The completed support8
witness remained credited; normal Square respawn preserved surviving enemies,
and boss/support4/6 supplied fresh active reports before actual kills. The run
finished with13kills/13primary/4precision/1death and normal reward delivery.
This proves recovery for this partial-clear solo encounter, not general
checkpoint reconstruction or repopulation after a full wipe.

U's same valid player component returned from100x assist limits to native
limits immediately after earned XP, even with conditional integer-level
publication. Bounded fixed-limit maintenance re-applies only recognized native
baselines, never compounds values, and stops on owner/camera/process or write
verification failures. An exact pre-write compaction scan race permits bounded
read-only reinspection. V used this diagnostic player assistance plus measured
travel/camera helpers and ordinary controller fire; it does not prove normal
unassisted survival. U's erased-clear softlock is retained as historical
evidence in `progress_logs/restoration-20260917-evidence/live-u-recovery-negative.json`.

Generated-path native acceptance W (October 3, 2026) independently reproduces
that historical scope without capture replay or a serving overlay. Both real
Ghost scans, Dock entry/ambient clear, Riksis and three supports, earned support6
clear across an ordinary death/respawn, results/rewards and ordinary held Continue
to populated Orbit passed. Unfinished groups supplied fresh active witnesses;
cleanup did not grant victory. Final13kills/12primary/6precision/3deaths,
XP101941→104806, two items delivered, owned98b5→Talk to Zavala, pending rewards0.
The normally migrated pre-Q fixture required no reconstructed gear/progression;
independent earlier resource comparison verified its initial owned state.
Player travel/vitality/damage/camera assistance is disclosed, all attacks were
ordinary controller inputs, and owned runtime was stopped/restored. See
`captures/rpcs3/analysis/20261003-native-restoration-w/proof.json`.

The October10 current unlocked40 run on shared production d51272e3 is also
independently accepted. Both real scans, Dock104/Ready13, all six currentg1
active4→clear2 cohorts and fourteen owned kills led to Results, once-only
Scoutmail/Calcutta-LR1 delivery and settled Orbit. Its capped native XP remained
346000; absent39093 produced the normal quest-not-owned receipt rather than new
owned quest credit. Player travel, vitality, super and camera assistance are
disclosed; no enemy vitality write was used. Fresh guarded mission aim with real
three-second L1/R1 bursts quickly cleared the final two supports after visual
nudging had missed. See `tools/input_examples/routes/restoration_guarded_combat.md`
and `captures/rpcs3/analysis/20261010-story-restoration-native-review/final-independent-review.json`.
The original strike DB was preserved, helpers were closed, and the healthy owned
session was retained at Orbit for the next normal story launch.
