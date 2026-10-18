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
subsequently clear before Riksis and the initial three supporting Vandal groups
activate. Those initial four Archon groups must clear before the mission award.
Two optional support refills now follow qualified Riksis health crossings; their
clears do not add a completion gate. Input admission, sequence and phase scope
the original support reports; explicitly restarted cohorts additionally require
their actually received current generation.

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

The October17 follow-up closes the old health-observation blocker. The shared
native getter proof in `notes/earth-strikes.md` establishes field8 as body
vitality and distinguishes allocated intermediate values from unbound full/zero
defaults. Riksis is exactly `b41e2f1d:F2:3`; mixed hardware C06 frame4107 supplies
his actual generation1 seed, before rawBODY10/sequence88 at4514 and
rawBODY6/sequence222 at4884. Boss routing updates4518/4898 follow those
crossings by0.595/0.727seconds, with all three supports already clear. The
complete selected bodies and their parent capture hash are pinned in
`v2/internal/bap/testdata/restoration-reinforcement-hardware.json`. This
supersedes the September18 notes' unresolved field8 interpretation; their
negative searches remain historical records.

The [contemporary guide](https://primagames.com/eguides/destiny-signature-series-strategy-guide/earth/restoration)
places reinforcement at70% and40% health. The adapter now reuses the shared
committed actor-generation and bound-vitality observers, rather than decoding
another mission-specific health channel. Four-bit interior code k represents
`(k-.5)/14`; raw10/6 are the first representable samples below those thresholds,
about67.86%/39.29%. A current positive report can earn both crossings at once.
Zero, retirement, a wrong generation, stale sequence or old observation cannot
earn a refill.

Each earned refill reuses the existing three fixed Vandals5/7/9 and parent
squads4/6/8; no dynamic quota or unused difficulty controller is added. It waits
until all current supports have an owned active4→clear2 witness, then restarts
only those free parent/actor lifetimes. Waiting for all three free slots is a
conservative reconstruction supported by the source ordering, not a recovered
retail scheduling predicate. Two rounds permit at most six additional optional
actors. Current-round clears retire their exact F2 authority so replacement
snapshots preserve dead supports. Initial required clear facts stay separate.
Riksis clear cancels unreleased rounds, retires optional survivors and preserves
the original completion gate. Native22kills comprise9ambient,9support,1boss and
3incidental public kills;22 remains neither a required total nor a new gate.

The three original fixed-support parents retain their actual omitted-generation
constructor and wire behavior. Native C06 from3664 through4391 omits field0;
requiring a received zero would reject that original sequence. Only these exact
never-restarted parents may use fresh committed initial-constructor observations
from the owned current Dock13 admission. Their event metadata marks
`initialConstructor`, without synthesizing a generation or received-seed proof.
They still need active4→clear2 in that observation scope. The first explicit
refill retains parent generation1, immediately switching to the shared strict
received-seed path. The real cold constructor, initial effects and complete
original C06 sequence have an independent regression. No shared constructor or
initial wire-generation change is included.

Earned stages and optional clears persist through VM reopen and transport
replacement. Health observations reset on reentry and personal death/respawn;
the scope includes the actual session ID because activity generation is retained
across a replacement transport. A scope change resets sequence and unfinished
active witnesses for the original boss/support groups as well as optional
groups, preserving earned clears. Surviving supports and Riksis are not restarted.
Old Archon snapshots lack
the new optional history, so they suppress both future refills while preserving
all initial required progression. The omitted history cannot be reconstructed.
This adds no full-wipe checkpoint policy. Focused source/adapter/game tests pass;
new native allocation and refill timing remain explicitly unverified. Prior
completion acceptance below covers the original encounter scope.

Initial-constructor qualification is deliberately weaker than a received native
generation witness. The underlying nil-generation core path retains its existing
raw sequence highwater; a future-generation report can affect that watermark
even though this adapter rejects it as a mission fact. That separate highwater
hardening is not implemented or claimed here. Native refill timing/allocation
and native same-session reentry behavior remain unverified.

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
