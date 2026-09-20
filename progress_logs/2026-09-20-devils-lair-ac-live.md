# Devils’ Lair AC live trial

Fresh isolated a3950x run of root66de8a1, including the fixed single Sepiks,
authored boss routing, and two reconstructed health-driven reinforcement rounds.
Server SHA256 `5575e1a6493dc442f325cfea67e959b530c92f2f2bb49c6ff486e0b2305fbea5`;
PID2353869. Custom headless RPCS3 PID2353880; both LLVM recompilers retained.
EBOOT provenance:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.

The separate read-only sensor CLI SHA256 is
`970a76fb41053e47e4f0ce6397fc02f8fbbb1f943cd07097efb8c4c817c92235`.
Build/test provenance and reconstructed policy are documented in
`2026-09-20-sepiks-health-reinforcements.md`. No live result is established yet.

## Refinery clear

Instance devils-lair-e1a8a354ed18b4c44e11e948fce4c043, original player
owner2130411528. Opening seven-hop route passed124.94s. All three mesh layers
then completed through genuine supers and rifle fire:82kills/2primary/
1precision/0deaths, phase reach_blast. First-group sheltered Fallen required
ordinary forward movement into super range; a third-wave Fallen and final
reused Shank were killed by aimed rifle fire. Shank target retirement stopped
the aim helper while the actual kill advanced3d. No sensor/kill-state writes.
Completed intermediate evidence was SHA256-verified while offloading to the
isolated host to avoid further local disk exhaustion. Late route/boss validation
continues; this receipt establishes only the complete Refinery portion.

## Blast and Walker

Refinery exit passed127.14s; Blast entry104.81s; Blast approach76.08s;
walker-open-floor12.31s. Blast entered epoch2, no checkpoint/death needed.
Fixed Walker owner972783799 spawned and attacked normally. Genuine supers,
three consumed rockets and brief rifle fire killed it; fresh state4→2 advanced
reach_lair with82kills/2primary/1precision/0deaths retained. Near the end,
knockback kept the1.5s approach outside effective slam range; lengthening the
ordinary forward sprint to3.5s produced the finishing cast. Input attempts are
not asserted to equal successful casts: one bounded assistance period expired
and was renewed before the final correction. No NPC health/state was written.

## Lair admission and single boss

Walker exit passed12.95s, Lair approach167.83s, epoch3. The guard route stopped
before its arena-floor write because beam/camera motion failed the strict
posture guard. Ordinary movement and three super attempts killed all ten guards,
advancing to Sepiks with92kills/2primary/1precision/0deaths. Read-only squad
membership showed exactly one fixed boss, owner217809017/definition80cb9a2d,
after activation. Its position moved from roughly(-52,-415) to(-41,-404), and
it visibly attacked, including its beam. This establishes movement/attack routing,
not a complete teleport schedule. The previously measured vehicle-cover landing
(-25.899641,-409.504211,23.113300) replayed successfully in12.66s.

Real rifle fire reduced the actor's four-bit vitality from14 to13 to12, and the
same values reached persisted sepiksReinforcements.healthRaw. Reinforcement
thresholds and mission ending remain under live test at this point.

## First reinforcement threshold

Moving forward normally from vehicle cover reached the upper platform at
(-28.604124,-401.458923,23.233404). Supers from there damaged Sepiks, lowering
raw vitality11→9 and activating round1. Read-only member resolution showed two
actors in each authored squad5/6 (four total), with Fallen definitions80cd0142
and80cd02c5. Squad5 initially reported sparse3, later positive count2 then4;
squad6 also progressed to4. Rifle kills incremented the real mission tally.
This confirms spawning and live population witnesses; completion is recorded
separately below once observed.

Round1 cleared after four actual rifle kills (96total/6primary), with both
squads receiving fresh clear2. Returning to the measured upper-super platform
passed12.95s and resumed damage. At raw6/sequence339, round2 spawned two fresh
actors per squad. Membership provenance is preserved in
`devils-lair-20260918-evidence/sepiks-ac-reinforcement-reuse.json`.
All four round2 actors were killed normally, reaching100kills/10primary/
1precision/0deaths and both squads cleared. The final Vandal was obscured from
the floor; the already measured arena-lane landing replayed16.05s and gave a
clear rifle shot. Neither round was cleared by old state or synthetic kills.

## Victory, results and Continue: PASS

Sepiks moved farther from the upper platform and stationary supers stopped
connecting. A normal forward jump/cast lowered vitality again; remaining damage
came from real fusion-rifle fire after switching/reloading. The client also
replenished primary/special ammunition after reserves were depleted; no ammo
memory edits were used. Exact successful cast counts are not asserted.

Actual boss death produced the final kill incident and squad clear2 at sequence172
(frame12419, connection1). The script advanced mission_complete then postgame.
Final persisted totals:101kills/10primary/1precision/0deaths. Both reinforcement
squads are cleared with fresh second-round sequences208/183. Native MISSION END
countdown appeared, followed by Activity Rewards and Mission Summary showing
101kills/1precision and10primary. Triangle held4seconds returned to the fully
populated Orbit screen, with SET DESTINATION and the ship visible.

The single completion receipt records history71 and2200XP for progression slots3/5.
There is no configured strike item roll, so the two empty reward cells and zero
pending items are expected. This run does not validate retail random loot,
teleport cadence, dropships/anticheese or multiplayer wipes. See current runtime
notes for those boundaries.

Durable proof under `devils-lair-20260918-evidence/`:
- `sepiks-ac-completion.json`: state, scoped decoded boss clear, award and client checks.
- `sepiks-ac-reinforcement-reuse.json`: distinct per-round member identities.
- `ac-activity-rewards.png`, `ac-mission-summary.png`, `ac-after-continue-orbit.png`.

The full-trace sensor CLI reported three earlier unsupported batches (one record
count and two family24 rows). The final boss-clear batch decoded fully. This is
not a claim that every unrelated sense family is understood.

Stopped the owned health/super helpers, RPCS3 and server after the Orbit check;
only defunct process entries remained. Xvfb was retained. A consistent ignored
DB snapshot is preserved on a3950x at the run directory's server-after-ac.sqlite.
Validation for this tested binary: full BAP, game and sensor-inspect suites passed
in the remote build; final route replay and JSON/diff checks passed locally.
