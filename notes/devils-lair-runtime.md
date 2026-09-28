# The Devils' Lair runtime

This is the original PS3 Taken King strike, activity4227723344, selected wire
activity299. The event script lives in `v2/internal/game/scripts/devils_lair.js`;
its input contract and conservative gates are in
`v2/internal/game/devils_lair_contract.md`. Native authority is minimized into
`captures/ps3/analysis/20260918-devils-lair/`, from July27/29 hardware captures.
Those recordings do not establish a complete Sepiks fight or strike ending.

September 26: all serving admission, travel, encounter effects, private scenes,
checkpoint globals and postgame controller responses are generated. The current
code uses named typed commands and the manifest-selected authored roster;
`captures/` is offline evidence only. The shared core retains current authority
through refresh and same-selection connection replacement. Full reset includes
independent sensed-player reset and complete optional objective fields. The
historical live results below predate this rewrite; new remote acceptance is
still pending. See [the stage log](../progress_logs/2026-09-26-lair-generation.md).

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

Refinery and Walker additionally accept state3 with a positive field3 in the
same report, requiring a later observed zero before clear2 for that weaker
witness. Cached state1 counts cannot certify sparse3. G disproved unqualified
3→2 at startup; reuse/death resets witnesses. Lair guards now accept the same strict population witness: Z checkpoint guards reported3 with positive count and later2 with explicit zero, without4. Exact Z regression and AA live recovery verify the change: three real supers killed all10 guards and advanced Sepiks at141kills/7primary/3deaths. Sepiks itself still requires4.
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
