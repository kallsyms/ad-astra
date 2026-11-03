# The Devils' Lair runtime

This is the original PS3 Taken King strike, activity4227723344, selected wire
activity299. The event script lives in `v2/internal/game/scripts/devils_lair.js`;
its input contract and conservative gates are in
`v2/internal/game/devils_lair_contract.md`. Native authority is minimized into
`captures/ps3/analysis/20260918-devils-lair/`, from July27/29 hardware captures.
Those recordings do not establish a complete Sepiks fight or strike ending.

October 3 RE recovered the client Extra/Goal phase machines and their separate
start ticks. Retail second-reset Goal references also use byte2, exposing the
remaining fixed1 decoder/acknowledgement and coalesced-start counter-equality
limitations. See [combat/checkpoint protocol](combat-checkpoint-protocol.md).
This new evidence does not recover server-side party wipe initiation or replace
the existing solo policy, and no serving behavior changed in that research pass.

September 26: all serving admission, travel, encounter effects, private scenes,
checkpoint globals and postgame controller responses are generated. The current
code uses named typed commands and the manifest-selected authored roster;
`captures/` is offline evidence only. The shared core retains current authority
through refresh and same-selection connection replacement. Full reset includes
independent sensed-player reset and complete optional objective fields. The
historical live results below predate this rewrite. October3 trial AC now validates
the generated full strike: real Ghost/three mesh layers, Walker, guards, Sepiks,
two fresh health-driven reinforcement rounds, boss death, results/rewards and
ordinary Continue to populated Orbit. Final state is postgame with121kills,
14primary,4precision,2deaths and no pending commands or rewards. See the
[AC proof](../captures/rpcs3/analysis/20261003-native-lair-ac/proof.json) and
[dated log](../progress_logs/2026-10-03-devils-lair-native-parity.md).
AC used SharedTower and its two actual deaths correctly used free respawn.
Separate October3 AD validates the unchanged isolated-solo Refinery path:
one real kill, unassisted incoming-damage death, native countdown/restart,
source19 release/purge/reacquisition, new player owner, epoch2 and retained
1kill/1primary/1death, followed by a new Ghost interaction and ten fresh enemy
owners. A second unassisted death during teardown is retained without claiming
another recovery. See [AD proof](../captures/rpcs3/analysis/20261003-native-lair-ad/proof.json).
The six generated entry/checkpoint streams also have independent framing audits;
Blast/Lair variants were not newly exercised natively in this checkpoint slice.
See also [the generation log](../progress_logs/2026-09-26-lair-generation.md).

Live September18 trials establish solo matchmaking/insertion, public enemies,
Refinery152 admission on both streams, real Ghost deployment, the0of3 mesh HUD,
private Fallen/Hive enemies, all three completed mesh layers, and owned kill persistence. The recorded route
`tools/input_examples/routes/devils_lair_approach.json` uses measured player
poses; crossing still uses a real stick input. Repeated Striker casts work with
the bounded `rpcs3_super_assist.py` native-charging refill. Health assistance
raises player limits100x; it is not invulnerability and does not prevent falls.

The authored stage script requires fresh increasing-sequence presence→clear2
reports from named squads. State4 supplies an independent actor-activity
witness; a newer2 can complete it without the optional field3 count. X proved
Hive02 can publish the complete1→3→4→2 lifecycle without field3 ever appearing.
Static producer245640 ties4 to an actor activity threshold; field3 instead
counts AI-reference matches, not all squad members. Field4 is quantized distance.
See `progress_logs/2026-09-20-refinery-independent-four.md` for exact evidence.

Refinery additionally accepts state3 with a positive field3 retained within
its current requested population/lifetime, requiring a later observed zero
before clear2 for that weaker witness. Count and state can arrive in separate
deltas: the live Crota Wizard fixture confirms this. G disproved unqualified
3→2 at startup with **no explicit zero**, which remains rejected. Reuse/death
resets witnesses. Walker retains its stricter same-report population policy. Lair guards now accept the same strict population witness: Z checkpoint guards reported3 with positive count and later2 with explicit zero, without4. Exact Z regression and AA live recovery verify the change: three real supers killed all10 guards and advanced Sepiks at141kills/7primary/3deaths. Sepiks itself still requires4.
Typed Walker route/drop-ship effects remain separate
report-driven transitions. Package English text distinguishes guard objective30
from boss objective34. Sepiks populations/activation and end-of-strike controller
state are explicit reconstructions, not captured retail proof.

The checkpoint adapter implements isolated solo Blast, Refinery and reconstructed
Lair guard-entry recovery in the same session. Native countdown, membership load stages,
C20/C19→S18 masks, ownership renewal and controller reset/resume have wire tests.
Refinery resets to its console entry; Lair resets guards and retires the boss
objective. Retail Lair checkpoint placement remains reconstructed. Z verified solo Lair recovery from the Sepiks phase: all four guards cleared through real combat, one deliberate fall recorded a death, and first-person play resumed at the entrance in epoch4/sepiks_guards with93kills/9primary preserved and a new player owner. See `progress_logs/devils-lair-20260918-evidence/lair-z-recovery.json`.
U verified solo Refinery death recovery: the client returned to first-person
play at the entry hallway, phase barrier/epoch2, with one persisted death.
The complete global reset roster and removal of the scoreboard’s unsupported
sensed-state trailer were both necessary to initialize the full stream.
W verified solo Blast death recovery after all seven Walker initialization
steps: first-person play resumed at the entrance in epoch3 with a new player
owner, preserving83kills/2primary and recording exactly one death. See
`progress_logs/devils-lair-20260918-evidence/blast-w-recovery.json`.
W then killed the respawned Walker with actual combat and advanced to
`reach_lair`, preserving91kills/2primary/1death. It initially reported
state3 with a positive population, then state4 during combat; there was no
permanent progression stall.
AA additionally verified two consecutive Lair resets with Extra opaque bytes2 and3, epochs4→5→6 and cumulative deaths1→2→3. See `progress_logs/devils-lair-20260918-evidence/checkpoint-aa-repeat-proof.json`.
Shared-party wipes and process-restart recovery remain unsupported. It does not
reset an instance merely because one party member dies. Player reset must clear
both authoritative and sensed state: native's520-bit reset carries independent
reset flags. An authority-only reset leaves the previous sensed death core intact.

G reached the visible first mesh counter after23actual kills/0deaths, but
its early first-subwave gate was premature. H validated the corrected gate: it stayed in1a during startup, advanced at
10/15kills, and visibly completed the first layer at23kills. The second layer
also completed; fresh squad-position hints assisted ordinary controller combat.
Neither the hints nor assistance write mission state or kill statistics.

I completed all three corrected Refinery layers at76kills/0deaths, including
fresh reused-squad populations and the final major gate. The remaining
non-gating Fallen group stayed active as the script advanced to reach_blast.
I subsequently crossed the removed mesh into the interior corridor under the
red Russian sign at measured player pose32.40,-144.88,6.65. The laserweb prop
origin35.64,-145.41,6.49 is a navigation landmark, not a landing pose.
The measured exit route continues up the stairs, along the catwalk and down
to16.20,-197.28,5.83. A normal forward jump south clears low debris into the
connecting Fallen room at15.12,-207.14,3.76; walking alone is blocked there.
The corridor squads visibly spawn and fight without further authority changes.

Q cleared all three layers at82kills/0deaths and admitted Blast16, but its
empty courtyard exposed two omitted map-local dependencies: scenario-registry
door22 and trigger48. The generated authored scene includes those alongside the 23
Blast-registry locals. U validated this initializer: all seven native Walker command gates completed,
and the named Devil Walker spawned and attacked alongside Fallen. The squad
reported state4 with one member. The measured Blast approach route records
normal controller travel; W verified all seven command gates after recovery.
R checkpoint recovery stalled with90 shared records missing from the reset;
read-only memory showed pending initialization. Native9799/9839 explicitly
include the shared scenario/sequence roster. See the R checkpoint audit in
`progress_logs/2026-09-18-devils-lair-r-checkpoint-global-roster.md`.

U subsequently killed the Walker using actual supers and primary fire. Fresh
squad clear advanced `reach_lair`; recorded totals were84kills/4precision/
6primary/1deliberate death. The boss clear itself did not produce an observed
ordinary kill incident. See `progress_logs/devils-lair-20260918-evidence/walker-u-clear.json`.

Late objective markers now use the complete native field8 shape, with authored
scenario navpoints/areas, and retire the previous Walker marker. Blast exit22
and Lair hangar26 have scoped opening candidates based on native Warmind door
authority: post-Walker clear and ready Lair guard entry respectively. W verified door22 visibly opens after the real Walker clear; door26 remains
unverified. Door22 is the lower shutter behind
the Walker, not the elevated final hangar26. Lair checkpoint initialization
preserves the candidate open26 state; public preloads remain constructor-only.

W committed client bubble168 but the Lair stayed pending: first-entry supplied
35 local resources and filter38, omitting eight loaded global soul sequences
(fe8501fa:5:22–29). The generated roster now includes their exact native
99-bit neutral authorities, giving44 records. This does not start the sequences
or bypass the fresh local-sense readiness gate. See
`progress_logs/2026-09-20-lair-global-initialization.md`. Y delivered all44 but they still remained pending: its generated packet omitted the stream-start bit. Native consumer001df644 exits before all records when this bit is false and the new stream is inactive. The initializer now starts the stream, matching native Blast; the44 constructors and readiness gates are unchanged. Full BAP/game tests pass. Z live validation consumed all44 records, admitted Lair epoch3, advanced sepiks_guards and spawned the guard actors. The full revised Lair approach passed in167.68s; normal controller movement traversed the upper doorway. See `progress_logs/devils-lair-20260918-evidence/lair-z-initial-consumed.json`. See `progress_logs/2026-09-20-lair-initial-stream-start.md`.

## End-to-end solo validation

AC completed a fresh headless LLVM run through all Refinery mesh layers, real
Walker combat, Lair admission, ten guards, two four-add reinforcement rounds,
and the single fixed Sepiks. The boss moved and attacked; fixed actor vitality
field 8 drove the reconstructed reinforcement thresholds (raw 10 and 6). Round 2
waited for both round 1 squads to clear and produced new actor identities.
Guard and reinforcement squads accept the same strict population witness.
Sepiks clear 4→2/sequence 172 followed actual fusion-rifle damage; its kill report
brought the tally to 101 kills/10 primary/1 precision/0 deaths. The client displayed
MISSION END, then Activity Rewards and Mission Summary with matching counters.
Holding Triangle for 4 seconds returned cleanly to the populated Orbit screen.
The idempotent completion receipt records history slot 71 and 2,200 XP in each
configured progression slot3/5. AC predates the new random gear policy and therefore showed empty item slots.
The later policy and its focused (non-live) validation are documented in
`devils-lair-rewards.md`.

Evidence: `progress_logs/2026-09-20-devils-lair-ac-live.md`,
`progress_logs/devils-lair-20260918-evidence/sepiks-ac-completion.json`, and
`progress_logs/devils-lair-20260918-evidence/sepiks-ac-reinforcement-reuse.json`.
The measured upper combat landing is
`tools/input_examples/routes/devils_lair_sepiks_combat.json`.

This establishes the reconstructed solo completion path, not exact retail
Sepiks scripting or multiplayer checkpoint behavior. The reinforcement timing,
counts and late controller phases remain explicit reconstruction. Authored boss
area routing is active. **Sepiks does not teleport right now.** Teleport cadence, dropship/sweeper/Shank and anti-cheese
sequences remain unimplemented. See
`progress_logs/2026-09-20-sepiks-health-reinforcements.md` and
`progress_logs/2026-09-20-sepiks-remaining-combat-policy.md`.

Squad→actor→entity positions can be read with `rpcs3_squad_targets.py`, but
membership does not prove life and entity positions are not safe player landing
poses. One nearby probe fell below the floor. Use observed player poses for
replays and retain post-write checks.

## Countdown and local combat policy boundaries

`game.DevilsLairSoloWipeCountdown` owns the supported four-second solo recovery
countdown. BAP converts it using the native 100 ms sensor clock; remaining ticks
and both observed timer offsets are derived from that one duration. The opaque
bounds retain `remaining - 630720000` and `remaining + 630720000`; their purpose
is not established. July 27 frame 9774 advertises 40 ticks, and reload begins at
frame 9794 about 3.81 seconds later. This supports a visible countdown, not a
four-second protocol-ready assumption or recovered multiplayer all-dead rule.
Actual reload readiness still comes from native player/load/authority reports.
Delivery retries retain their separately named one-second initial and 30-second
maximum operational backoff. Existing scope, cancellation and same-batch retry
checks cover all three supported checkpoint scenes.

Refinery subwave gates and Sepiks reinforcement policy belong to the game
script. Authored squad names, member types, route areas and native vitality
quantization are known; exact retail activation predicates are not in the
recovered client catalog. `sepiksReinforcementHealthThresholds` explicitly owns
raw vitality thresholds 10 and 6 and determines the two supported reinforcement
rounds. Both prior squads must clear before reuse. This preserves the successful
solo behavior without claiming retail threshold, teleport or overlap parity.
The durable authored-data and actual-combat evidence remains in
`progress_logs/2026-09-20-sepiks-health-reinforcements.md` and
`progress_logs/2026-09-20-sepiks-remaining-combat-policy.md`.

## Checkpoint countdown and respawn delivery (October 2)

The solo wipe countdown and its ordinary-respawn clear now use the checkpoint's
existing frozen delivery batch and exact-admission receipt. The typed hard-wipe
timer binds its sample to the final reserved sensor header; serialization no
longer patches header bytes or timer bits afterward. The configured four-second
solo policy is unchanged. Failure preserves the pending countdown instead of
canceling the checkpoint, and only successful delivery starts its reload timer.

An owned ordinary respawn retains both the idle-timer publication and its exact
`player.respawned` event until write, dispatch and drain succeed. New respawn
intent stops the countdown and prevents a late countdown receipt from scheduling
another wipe. The strike-control prepass still cancels stale checkpoint scope,
but leaves incidents to the existing validated combat/respawn observer before
retrying older output. Ordinary traffic then resumes pending work. An already
prepared reload continues to require its fresh-player-admission lifecycle.

Tests exercise actual writer failure, canceled waits with late success, changed
admission, and a full owned story-handler respawn whose countdown fails twice.
These checks do not establish a new native checkpoint pass. Shared-party wipes
and process-restart reconstruction remain outside this solo adapter's scope.

The primary activity-global roster is shared by first admission and checkpoint
reconstruction: both independent July captures initialize the same106 authored
globals before Current. Ordinary generated primary scenes include these global
definitions, preserving live authority across Rocketyard, Refinery and Blast;
only checkpoint policy resets their values. The six additional July29 initial
records belong to local registry4e11ec55, not another global lifetime. See
[global registration evidence](../captures/ps3/analysis/public-handoff-globals-20261002/residency.json).

### Generated AI initialization consumption

Native Z exposed a framing defect after its correctly selected Refinery entry
phase. Schema808004fa's nested808040b9 vector contains24 optional seven-bit
values. Each present-zero entry occupies eight bits (presence1 plus value0);
a zero byte is an absent entry followed by more bits, not a signed -128 value.
The shared typed initializer represents absence explicitly. Lair startup and
checkpoint policy use a complete present-zero vector. A malformed first AI
record can leave later local resources initial-pending and suppress all local
reports even when the scene includes every declared key. See the independent
[consumer audit and native pending evidence](../captures/rpcs3/analysis/20261003-native-lair-z/proof.json).

## Loaded filter initialization (October 3)

The generated replacement run AA consumed its entire179-record Refinery stream
but left one of68 local resources initial-pending: actor filter4c63792c:33:67.
The initial global reset arrived before the resource loaded. Native001df644
consumes later nonreset authority into a discard buffer while a resource is
initial-pending, preventing queued local initialization from completing.

Complete `ObjectFilterState` publications therefore use the shared mandatory
reset policy, including the direct Sepiks actor-filter update. They preserve
the retained predicate vector and contain no sensed-state tail. The hardware
survey has620 complete filter publications, all reset; a nonreset repeat in old
generated AC is not independent retail policy. Actual loaded-scene, preload and
initialized empty-vector refresh tests cover the correction. Independent ELF
consumption verifies all six generated entry/checkpoint streams (848 records),
with absent ownership-header branch explicitly outside audit scope. AB confirmed all68 Refinery locals and all170 resolved resources initialized,
real local reports, Ghost interaction and two completed mesh layers. That
validates entry applicability; AB later ended at the client idle watchdog during
wave3, so full mission/checkpoint acceptance remains open. See
`captures/rpcs3/analysis/20261003-native-lair-aa/proof.json` and
`captures/rpcs3/analysis/20261003-native-lair-ab/proof.json`.

## Shared Tower configuration and solo checkpoint acceptance (October 4)

The unrelated shared-Tower configuration no longer disables the solo strike
checkpoint adapter. A native trial on the final October 4 candidate, explicitly
started with `-shared-tower`, completed an actual precision/primary kill, enemy
death, countdown and automatic Refinery reload without respawn input. The
scene epoch advanced1→2 and retained all earned statistics. A second Ghost
interaction produced ten fresh enemy owners and visibly attacking enemies.
The later teardown death and second wire/DB reset are retained honestly.
See [the pinned proof](../captures/rpcs3/analysis/20261004-review-repairs/lair-checkpoint/README.md)
for native phase ordering, player ownership, assistance and exact scope. This
is a solo Refinery acceptance, not cooperative strike or full-strike coverage.

## Retail presentation boundaries

The original July 27/29 hardware streams are the presentation oracle. The
independent fixtures under `v2/internal/bap/testdata/retail-presentation/`
retain complete original S05 output, original client input bytes and immutable
compound-frame record IDs. A frame number alone can identify different
messages in the same packet. The real-runtime Lair cases cover the original
Ready-only/Started opening boundary, the owned trash-volume voice trigger,
duplicate observations and retained activation age during snapshot refresh.
They do not replay the complete Refinery admission handshake or later combat.

The complete original July 27 primary epoch-0 timeline has 11 fresh F5 starts,
two retained-argument updates and three stops. Current production selects
`cue1` masks 2 and 4 after the complete accepted current-generation mesh
retirement cohorts, retaining the first activation tick. Mask 4 is the captured
third choice, not mask 3. Matching final cage retirements earn the spatial
`m02_alarm` stop before the music stop; committed Blast admission supplies
cleanup if optional feedback is missing. The alarm stop preserves source
`3c3ec728:44:55`. Fresh `s01_xx45`, `s01_xx70` and `m02_alarm` starts,
the separately timed `s01_xx50` start, and the explicit `s01_xx40` stop remain
unresolved omissions or publication boundaries.

Current console and final-cleanup command groups still collapse distinct retail
publications. Native clocks separate the barrier music/dialogue starts by 30
ticks and the final dialogue/alarm stop/music stop by 20 then 30 ticks. These
additional delays and the separate laser feedback remain unexplained.
Family-4 State is an object generation and HasLiveEntity false alone is not a
retirement or motion-completion proof: the original cage reports no entity
before the server asks for its next disabled generation. The accepted
[second-pass collector correction](../progress_logs/2026-10-22-strike-second-pass/devils-lair/README.md)
retains exact whole-written object proof during unrelated pending output.
Its minimally spaced input control also rejects using the immediate mesh ACK
to start `s01_xx70`: that would overlap the preceding finite speech. No fitted
delay, partial-cohort acknowledgement, speech FIFO or alarm-start producer is
inferred from these gaps.

The October 17 `s01_x120` Lair-arrival and `s01_x130` terminal additions remain
installed-source-supported reconstruction. The original captures do not
establish their late triggers/timing; incomplete capture silence is not an
absence oracle. See the [bounded comparison and exact anchors](../progress_logs/2026-10-18-presentation-capture-regressions/devils-lair-review.md)
for executable scope, omissions and unresolved ordering.
