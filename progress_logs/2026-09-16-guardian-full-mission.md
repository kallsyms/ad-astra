# 2026-09-16 — A Guardian Rises full mission (in progress)

User report: no corridor Fallen after the first weapon and an unresolved loading
wall before the ship. Scope is the entire mission, with Luna fast visual driving,
measured replay checkpoints and optional player vitality assistance.

## Reference and implementation findings

The previous Guardian adapter explicitly stopped at the first Khvostov. The
original hardware run `captures/ps3/traffic/20260528-235922/` actually contains
the complete intro through departure, results and Tower. Reassembly with the
current decryptor recovers3319 BAP frames without a reassembly error. A bounded
derivative through frame3500 is now in
`captures/ps3/analysis/guardian-intro/reassembled-full-mission.jsonl`.

Later scenes: Breach24/hash68935472 -> Divide96/hash10ff7418 ->
Dock13=104/hash573574c2 -> departure cinematic105/empty definition hash.
The old adapter reused wall-specific responses for later transitions.

Experimental changes (NOT yet verified end-to-end): late bubble handshake
synthesis; live volume incidents activating encounter command rows; C06 decoding
for NPC families1/2/3 and player12, including mixed batches with family4;
shared durable Guardian activity runtime; final group-state tracking and ship
load-goal synthesis. Captured player12, statistics15 and timer17 records are
excluded from new encounter projections. Final rewards/results remain unfinished.

The final Dock13 NPC groups11/12 report raw native state4 when active, then2
when cleared. May28 frame3266 combines player12, NPC1:11 and encounter3:4.
Their full schemas decode without byte-pattern searching. Hardware frame3129
activates group12 about4.3s after group11. Frame3230 changes group11 AI fields12/13;
its precise gameplay condition still needs validation. Do not describe this as
verified boss-completion logic until the live fight succeeds.

Aftergun waypoint32:14, hardware1234/context204, contains position
[347.430084,-646.292297,9.204428] in field8[0].4 (vector3). This is direction
information, not a safe teleport point.

## Local validation environment and trials

Private local server bound192.168.1.196; explicit guardian-intro test seed.
Public sandbox untouched. RPCS3 container d1-tower-pair-2-20260913 on a7950x.
Custom public-RPCN-compatible emulator /run/live-inventory-20260916/rpcs3.
Game ELF provenance:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
No new EBOOT changes.

Ignored run evidence under .d1/runlogs/guardian-full-20260916. Container config
and RPCN backups /run/guardian-full-20260916/{config,rpcn}.before.yml must be
restored when done. Public test-account RPCN configuration was transferred via
stdin; no credentials recorded here. Temporary SPU Interpreter(fast) was needed
for the stable E trial after repeated freezes in the intro cinematic under LLVM.
This does not establish the cause of those freezes. Committed RPCS3 config was
not changed. PPU remains LLVM.

E trial reached playable outside, traversed the existing24-hop route, lit the
weapon room and granted/equipped a firing rifle. The old route stopped at its
ammo OCR assertion: current magazine capacity is12, not25. Reload and respawn
both restore12. This needs investigation or a robust grant assertion before
claiming the deterministic route passes.

Luna gpt-5.6-luna/fast/low is one resumed conversation. It initially mistook a
dark wall and the bottom-left activity spinner for Loading. Wire state confirmed
no new bubble. Subsequent attempts circled weapon-room machinery. Supervisor
repositioned once to the known lit-catwalk checkpoint; no new encounter bypass.
A jump at a catwalk lip caused Misadventure; manual Square respawn worked.
No corridor enemies have yet been visually confirmed at this checkpoint.

Vitality helper correctly resolves owner-checked player component but its damage
refresh is NOT verified as god mode. It does not prevent Misadventure/death-volume
kills; E had zero damage-fraction write events before that death. Do not assert
invincibility from an empty health log.

Focused Guardian/Story tests pass including mixed C06 truncation rejection.
Full tests and live mission completion still pending. Experimental code and
route instructions need cleanup before committing; unrelated60fps notes predate
this task and must be preserved.

## F/G addendum — weapon metadata and corridor traversal

F visually confirmed attacking corridor Vandals and Dregs. Melee visibly reduced
one Vandal's health, but no kill incident was confirmed. The later door-jamb jump
ended with Dreg/Architects death; inflated vitality limits are assistance, not
proven invincibility. Small screenshots and the qualified observation summary
are under `captures/rpcs3/analysis/20260916-guardian-full/`.

The12-round rifle came from the API-style grant/equip publication omitting stored
world metadata (stats/talent/progression leaves). Complete grant publications now
insert those leaves, while sparse update behavior remains unchanged. Tests compare
the generated Khvostov stats to the native initial grant. G dynamically shows the
correct25-round magazine. The old HUD OCR crop clipped the right digit at1280x720;
the new complete route widens it and recognizes25 in G's screenshot.

G reached [506.1,-817.7,17.4] past the grated room, using the same continuous Luna
conversation for combat/navigation. Doorway at x497,y-812 is a jamb, not a forcefield:
move south to y-817 before walking east. Incoming blue streaks were enemy fire.
Red radar wedges were repeatedly mistaken for health damage by Luna; supervisor
steering now explicitly corrects that. Kill claims require wire incidents, not
merely an enemy disappearing offscreen. G had zero confirmed kills at this point.

Added a bounded supervisor steering-file option to the existing visual driver;
this updates navigation context in the same chat and does not grant system tools.
The experimental32-hop complete route contains measured E/F coordinates beyond
the gun. Combat knockback invalidated an exact camera-angle assertion in G;
later hops now preserve view during memory relocation and turn via controller
feedback. The route is not yet an end-to-end verified replay.

Hardware Divide handoff C20(frame2204) plus C19(2206,2208) must be unioned before
S17(frame2212/context380). The new adapter had responded immediately to C20 and
ignored C19. It now batches them with the existing100ms Tower convention. A test
feeds all three native chunks through the handler and compares the resulting
mask byte-for-byte to the hardware response. G was built before this last change;
it still requires a fresh live trial.

Guardian completion/Continue tests now cover deferred shotgun delivery, XP,
completed history and idempotence. This is code-level evidence only; no live
ship departure/results have been observed yet.

## G addendum — confirmed combat and exit approach

G's same Luna fast/low chat navigated the full Breach interior. Its early kill
claims were incorrect; the wire count stayed zero. Full-strength short look
pulses were needed: half-strength x=-0.5 for0.2s turned only about1.4degrees,
leaving rifle shots beside the target. At activity frame9181/context7009,
a normal rifle kill emitted tags606,1484,1893,2396,1990,2547,3044,667.
The server published dynamic family15 stats and persisted20 XP in slots3/5.
Before/after images and structured evidence are in
`captures/rpcs3/analysis/20260916-guardian-full/garage-*`.

The exit is the round fan pipe: inside position[410.453186,-680.447388,8.153657],
then WEST along y~-681. Backtracking south to y-687 exits the pipe and produces
an outside-wall dead end. Supervisor returned to the already measured inside
position once with guarded player-only memory writes, inspected east/west with
controller inputs, and resumed the SAME Luna conversation. Measured fan approach
[385.7,-681,8.3] is still bubble24 at this point. No late handoff or mission
completion yet. These are navigation findings, not proof of a loading fix.

All Go tests pass and staticcheck is clean after fixing new error-string case.
The route has been extended with measured corners and requires live sensor
incidents at key encounters; the complete route still needs a fresh replay.
Vitality limits remained6500/8500 in G. A bounded600s player-only damage refresh
performed a verified damage-fraction reset; it does not prevent collision/death
volumes and never writes NPCs. A separate read-only NPC component survey is
unvalidated and remains ignored local research.

## G addendum — Divide handoff

G crossed the real Breach→Divide boundary: C15 frame11975/context9410 reports
current96/hash10ff7418, and Luna screenshot004 shows THE DIVIDE. Position
[360.687256,-681.680542,8.467180]. No loading stall or disconnect. This run still
predates the C19 aggregation change, so it does not validate that change.
The route now records the measured approach and boundary poses; replay remains
pending. Subsequent fan-grille obstruction is navigational, not a loading wall.

## H preparation — release grouping and fan obstruction

G2 remained blocked at the fan grille after crouch and both lateral approaches.
The client had crossed into96, but G did not include all C19 release masks, so
this obstruction cannot yet be classified as navigation versus stale geometry.
G was stopped cleanly and H started from a fresh intro DB with grouped release
handling. Hardware departure sends C20(source13), C19(source12), C19(source13),
then two S17 masks at epoch9. The adapter now preserves source groups; tests
match both S17 bodies exactly, and the Divide union still matches.
Luna telemetry now includes camera height above feet to distinguish standing
(about1.65m) from crouching(about1m); jumping had repeatedly undone crouching.

H setup exposed a deterministic-menu loop: Circle on brightness goes BACK to
screen bounds; selecting a brightness value advances to subtitles. Selecting a
subtitle value advances to the welcome notice, whose actual dismiss is Circle.
Updated setup automation accordingly; earlier blanket Circle/Cross rules were
incorrect. Manual controller checks establish this behavior, not a server fix.

H passed the original24-hop first-gun replay in343.18s. Cropped HUD OCR
confirmed25 rounds after acquisition and24 after firing. Applied the guarded
player vitality limits at0x60374730 (owner1190887890),65/85→6500/8500, and began
a bounded600s damage refresh before replaying the measured post-gun route.
No gameplay-code patches or event injection are involved.

The hardware combat fixture is now also an automated regression:52 kills
produce1155XP from the decoded incident tags. Full Go tests and staticcheck
passed before this additional test; the new focused test also passes.
Package-derived Breach/Divide volume metadata is saved separately in
`captures/ps3/analysis/guardian-intro/trigger-volumes.json`, with extraction
offsets in its README. Bounds are not safe teleport poses.

While H traversed the Breach, reviewed final spawn groups: hardware3060
activates ship-room groups8/9/10 before3085 starts11 and3129 starts12. The
initial script gated only11/12, which could finish with surviving guards.
Updated it to track groups8..12, including states before the boss cue, and
require all five to clear. This change is NOT in the running H binary; a final
build/replay remains necessary. The4.3s reinforcement delay is still a bounded
capture-timing reconstruction, not a decoded native script timer.

H then passed all27 recorded post-gun hops in373.69s, through the real
Divide handoff. Final measured pose[360.393066,-681.006714,8.295098].
The original24 plus27 new checkpoints therefore replay successfully in this
run. The fan grille still appears intact. Luna resumed the same chat at this
point, with reset fresh-run counters and the right/north-door landmark from
https://www.destinypedia.com/A_Guardian_Rises . Navigation, Dock13, final combat
and departure remain unverified.

H Luna found the real fan exit immediately after facing north at x360:
[360.279449,-676.275818,7.990175], crouched camera height1m. It is a narrow
SIDE doorway before the grille. G attempts north atx357 andx364 missed it.
H then walked north to[360.3,-669,9]. This establishes a navigational cause
for the fan obstruction; do not attribute it to the C19 fix. Both doorway
approaches were added as hops52/53, pending a repeat replay.

## I preparation — Divide troop deployment

H crossed Divide triggers23/24/29/25/30/26 and showed the Ketch/dropships but
no ground troops. The server started ships but omitted their passenger commands.
Family2 raw field2 reports successive path operations; field7 reports passenger
operation progress. Hardware ship5 acknowledges path2 at2333, then S05
2337/2339 starts the drop and attaches NPC group14. Passenger2 at2358 precedes
2366 releasing group14; path3 at2374 precedes departure2378/2380. Ship11 repeats
at2412→2418 (groups15/16),2440→2451/2458,2460→2463/2465. Added these six
idempotent, prerequisite-gated responses to live C06 reports. A regression
reads the complete hardware trace and matches those six acknowledgment frames.
This is still a bounded capture-backed scene adapter, not a general dropship AI.

H ended before Dock13 because RPCS3's RSX thread received SIGSEGV. The remote
kernel journal identifies the renderer thread at05:10:53UTC; both server streams
closed immediately afterward without an earlier game-error response. This is
not evidence of a Baboon regression. No new executable patches were applied.
The61-hop exploratory route now includes H's measured central Divide positions.
Only its first51 have been repeat-verified so far. I starts with a fresh DB,
latest server binary (including the all-five-final-groups completion gate), and
unchanged custom emulator settings.

I's fresh24-hop pickup/fire replay passed344.97s. The deterministic setup needed
two corrections: menu cursor magnetism can show a valid Select prompt without
reaching the requested center pixel, and a brief Circle press retires the
skippable intro movie whereas repeated3s holds did not in this trial. The setup
now validates the prompt on cursor failure and uses short skip taps, checking
for playable control before further input.

The post-gun replay stopped at its expected111 trigger: a small heading
variation left the old[492.43,-784.41,17.85] landing against a wall lip. H had
continued to[494.27,-787.52,17.55] and fired111. Replaced the former approach
with H's measured post-hop position, then resumed from that checkpoint in I.
This is a replay-navigation correction, not a server progression bypass.

Full Go tests exposed one integration fixture still clearing only groups11/12.
Updated it to exercise all five groups; the focused completion test passes.
Staticcheck of the changed Go packages and10 vitality/target Python tests pass.

The replacement melee landing alone still did not emit111 in I. The subsequent
recorded pipe jump did (activity2186/context1138), so the durable route checks111
after that physical jump rather than asserting it at the approach. I continues
with the normal encounter response. No trigger/event was injected to advance.

I reached current96 and crouched through the narrow fan side door. The next
hop correctly refused a memory write: physics discovery only accepted the
standing capsule's1.11m center. Read-only inspection resolves the crouched
player's new body (same owner/component, different body pointer), with current
feet8.02009, center8.77009, eye9.02009. Added the independently checked crouched
case (1m eye,0.75m center), preserving all owner, stationarity, pointer and
pose guards. Tests reject cross-posture or intermediate-height bodies. Seven
actor-control tests pass. Resumed at the side tunnel; its first two crouched
memory hops now pass. Still no client-code patch or NPC memory writes.


I also terminated in the renderer at05:41:48UTC, at the first Divide exterior.
Both I and H had their RSX stack pointer at the bottom of the64MiB thread
stack (TLS minus about64MiB), suggesting stack overflow. This remains an
emulator issue under investigation; no prior server error response was found.
J uses the same binary/config with a GDB watcher intended to capture the
recursive stack. A short attach during the opening movie confirms ordinary
RSX stack usage around18KiB and resolves symbols. It did not halt the game.

J setup exposed the same character-card magnetism as the setup option rows:
a failed center-pixel seek can still have a valid Select Character hover.
The deterministic helper now verifies that prompt after either seek outcome.
It never presses a selection after an unverified hover. Subtitle selection now
aims at the middle option instead of the upper row edge.

A separate main-stream check of the native full-mission extract found the
starter quest0x9755 (`Escape the Cosmodrome`) only in the initial inventory
snapshot, runtimekey60000019d424152a. The quest-state analyzer finds no matching
generated quest mutation before the extract ends at3500. Do not invent a quest
item replacement at mission completion solely from its display name. The
mission's observed XP/history/item changes remain the completion reference;
subsequent Tower quest advancement is outside that captured interval.

J's fresh24-hop pickup/fire route passed342.96s. Post-gun relocation guards
rejected two transient snapshots under fire; later read-only discovery found
the same live player/body again. The route now retries read-only physics
acquisition for at most8s before one guarded write, without relaxing tolerances
or retrying a potentially partial write. The stopped hops were resumed.

Debugger overhead is material with the SPU interpreter: GDB attached to all
threads, even with SIGSEGV nostop and hardware watchpoints, reduced25–30FPS to
2–9FPS because normal SPU faults still cross ptrace. That caused a short input
to stop before the Divide crossing and a heading timeout. Detaching and walking
another2s produced current96 at J frame4620/context3150; this was not a server
load wall. A temporary Linux ptrace tracer now seizes only the RSX thread and
passes ordinary faults through; it invokes GDB only if the renderer faults with
more than1MiB of stack below TLS. Measured gameplay returned to25FPS.

Matching the prior kernel fault bytes against ELF load mappings resolves H's
fault to `vk::render_target::memory_barrier`; I's fault was inside
libnvidia-glcore580.173.02. These are locations reached at stack exhaustion,
not yet a complete explanation of the recursive caller chain.

The J tracer caught the failure before process death. The stack alternates
`vk::render_target::memory_barrier` on objects70c55cdf2b80 and70c12cccd440.
Their pending regions reference each other (RSX bases cf8cb300/cf8bbf00,
last-use tags84648761/84648744). The fault happens after64MiB of recursive
stack consumption. Small durable evidence is in
`captures/rpcs3/analysis/20260916-guardian-full/renderer-dependency-cycle.txt`.

Added candidate`patches/rpcs3/d1-surface-split-dependency-cycle.patch`: resolve
pending parent contents before reusing a cached child in surface splitting.
Otherwise the parent can retain the child's previous contents while the reused
child acquires a dependency on that same parent. This preserves data by
materializing the previous version first. Applied to the ignored custom source
and built on Linux. The dormant incremental-build overlay initially lacked the
already-tracked`d1-public-rpcn32.patch`; restored it after the first candidate
failed RPCN's protocol gate. No game-code patches were added.

K passed the fresh 24-hop pickup/fire route on the candidate emulator. A new
screenshot, `captures/rpcs3/analysis/20260916-guardian-full/k-breach-fallen-attacking.png`,
shows a Fallen firing at the player in the post-rifle corridor. Two garage
hops were rejected before writing because damage flinch changed posture or
position between the read-only check and relocation. The runner now retries
only exact pre-write guard errors with proof that the helper's exclusive
write journal does not exist, bounded by eight seconds. Existing journals,
probe failures, unknown failures, and post-write failures still stop the run.
Three focused tests cover that distinction. K resumed at the rejected hops;
this is not yet an uninterrupted full-route result.

The native May 28 main stream selects `08d992bcf50610ae90a2b601` after Continue
(frame 3486), public activity 1856964953, followed by a new activity stream.
The playable opening was 1846390409. Do not use the ordinary results helper's
"returned to orbit" assertion as proof of the native intro follow-on behavior.

K reached the Divide fan exit, then the renderer again overflowed its stack
at the first exterior view. The first, split-only candidate was insufficient.
The captured graph again links surfaces at cf8cb300 and cf8bbf00 in both
directions (K tags 80804980 and 80804962). The revised candidate materializes
pending sources before intersection inheritance and whole-surface inheritance
as well. The L build adds a temporary log when an intersection source already
references its destination. That diagnostic is not in the tracked patch.
The initial L header copy was corrected to the remote build's own baseline
before rebuilding, keeping unrelated local graphics diagnostics out of it.
L is a fresh guardian-intro seed; server behavior is unchanged from K.

L passed the first 24 hops in 363.48 seconds and all 37 post-gun hops in
577.08 seconds, without a relocation stop. The renderer logged prevention of
exactly the observed reverse dependency: target cf8bbf00, source cf8cb300.
The run continued through the exterior yard and both dropship handshakes:
first drop/unloaded/departure at 07:22:52/56/57 UTC; second drop/unloaded at
07:23:15/19. The continuous Luna conversation resumed for new exploration.
`captures/rpcs3/analysis/20260916-guardian-full/l-divide-ground-fallen.png`
shows a deployed ground Fallen; its measured pose and route timings are in
`l-divide-proof.json` beside it. Mission completion remains unverified.

Additional native-history analysis found an implementation correction still
needed: main frame 3369 sets entry 40 to 3 (playable activity 1846390409),
while frame 3686 on the follow-on cinematic sets entry 41 to 3 (1856964953).
Frame 3369 also changes entries 526 to 1 and 673 to 2; Continue frame 3482
sets 610 to 3. The current candidate sets 41 at playable completion, which
conflates the two stages. The public manifest identifies the second activity
as STORY_CINEMATIC. Its activity stream loads cinematic bubbles 25 and 26.

L crossed into Dock13 at 07:48:55 UTC on September17. C20 released the
Divide entities; C15 reported current104/requested96, followed by C1a.
The area banner and measured pose are preserved as `l-dock13-loaded.png`
and `l-dock13-loaded-pose.json` in the same tracked renderer/mission evidence
directory. The entrance was a navigation loop, not a persistent load wall.
The interior path turns west around the pale partition near[138,-600], then
north through[118,-577]. Thirteen measured approach/interior landmarks extend
the route to74 hops; their memory replay remains pending.

The source now awards history40 at playable completion, with a regression
assertion that41 is not awarded there. DB/BAP tests pass. L still runs the
older binary, so its eventual completion receipt must not be cited as proof
of the corrected history mapping. Native Divide cinematic22 starts at2266,
retires via2892, and acknowledges retirement at2900. Its retirement was not
required for L's Dock13 crossing, so this is not evidence for a new loading
fix. The schema inspection helper now decodes type35 width-zero 64-bit values
inside scalar arrays as it already did for ordinary fields; this was needed
to inspect that cinematic's character list.

L reached the ship objective at08:04:22 UTC and boss volume at08:04:45.
All five final groups8..12 subsequently became active. Luna's close-range
aiming was unreliable, so a bounded camera-tracking helper was added. It
validates executable, player ownership, bubble and an explicitly observed
target, journals only player camera writes, then holds normal L1/R1 for at
most two seconds. It never changes enemy health, ammunition or mission state.
Real C12 kill reports reached seven kills/one precision/zero deaths by08:26;
groups10/11/12 cleared while8/9 remained active. Continuing with the same
Luna conversation for close melee. The route now has81 measured landmarks.

Unit lookup now rejects stale adjacent table copies whose owner slot index
does not match. Flags9c030 can revert to9c020 during combat, and5c020 was
observed on another owned object; none proves an NPC is alive or dead.
`rpcs3_mission_aim.py` has bounded geometric/ownership checks and two focused
tests; target lookup has four tests, including stale-slot rejection.

L cleared all five groups at08:39:30 UTC, with nine real kills, one precision
and zero deaths. The final50-XP boss report proves Rahn died. Camera tracking
initially stopped on his observed teleport flag9cc20, and some candidate
positions belonged to corpses or were behind cover. After allowing that owned
teleport state and moving around the central cover, normal four-second rifle
fire killed him. No NPC state was written. The helper correctly stopped when
the movie load removed the playable camera.

Final loading reached105 and acknowledged goal0, but no movie29-start event
followed. The late snapshot filter had removed family12 player admission
without synthesizing a replacement. Native3344 resets/re-admits that player
to content ordinal13, and native3358 reports it before movie start. The movie
activation also retained captured tick5507 while L's outgoing clock was6725.
Candidate M synthesizes player admission from the live72-bit metadata core,
C11 content ordinal, DB identity and fractional level, waits for its live
ready/started acknowledgment, and rebases the movie start to its outgoing
clock. Hardware-golden admission and clock tests pass.

A review of the actual reward receipt corrected another mistaken assumption:
raw8dbd is Arcadia Class Jumpship (public2390487994), not Stubborn Oak. Its
123 destination is the ship bucket; special weapons start103. The reward now
uses the item definition's bucket, and delivery uses package bucket layouts.
L's receipt has the old wrong bucket and history41, so it is combat evidence,
not proof of correct completion/rewards. Candidate M uses history40.

September17, fresh N verification: M was stopped during menu setup before
travel, to include the ship-delivery correction. Native Continue3482 puts
Arcadia in selected slot123 and equipment index9, and sets history610 true.
Delivery now derives bucket ranges from package layouts, equips the award
only when that bucket is empty, and publishes persisted equipment/history
alongside the transfer.

The new pending-reference assertion exposed an older general bug:
`grantItemTx` rebuilt ordinary inventory membership before the pending-award
row existed, moving the ship from results163 to inventory123 immediately.
Deferred awards now keep their explicit results reference; subsequent normal
membership rebuilds preserve rows guarded by `activity_pending_rewards`.
The test checks references as well as item containers before Continue and
exercises an unrelated grant while rewards are pending. Equipment tests cover
both an empty bucket and an already-equipped ship. All Go tests and112 Python
tests passed before these additional focused checks; the latter remain part
of final verification.

The self-contained `tools/rpcs3_guardian_complete.py` runs deterministic setup,
the measured travel route, optional bounded vitality assistance, and a single
continuous Luna conversation for the final fight. It independently verifies
movie29's started/retired C12 events instead of accepting a model's completion
claim or a camera disappearing. Its small native lifecycle fixture is
`captures/ps3/analysis/guardian-intro/ship-movie-events.jsonl`, an exact excerpt
of frames3375/3390/3393 from the reassembled full mission.
N uses a fresh isolated DB and the same custom L renderer; no new guest-code
patch or mission-state memory write is involved. Dynamic completion is pending.

N confirmed the first24 hops and the25→24 magazine test. Its post-gun corridor
contains an attacking Vandal; screenshot `n-breach-vandal-attacking.png` is in
the tracked RPCS3 evidence directory. Both Divide ships deployed ground units.
The central-yard route assertion missed a delayed second-drop trigger; a
shorter westward input and bounded15-second read-only wait now preserve the
assertion while allowing scene activation/reporting to settle. The report
arrived about0.4 seconds after the previous immediate check failed.

During route repair, automatic cleanup disabled health assistance and a Dreg
killed the idle player. Normal Square respawn worked. Replaying the measured
low pipe approach at[191.68,-593.40,1.28] then caused an Architects death, so
that landmark was removed from the executable route in favor of the measured
upper eastern platform. A subsequent pre-write physics-owner guard failed
after compaction; it now reacquires only when the exclusive journal is absent,
with a regression test. Another idle death occurred while assistance was off.
For the remaining live debugging, an independent bounded health refresh keeps
running across route stops. These deaths remain in N's real statistics.

N then replayed the upper platform and Dock13 entrance, crossed current104,
and continued inside without a loading wall. `n-dock13-loaded.png` preserves
that result. Later interior/combat validation remains underway.

N also exposed a real dropship ordering difference: second ship11 reports
path3/passenger1 in C06 frame4369, then passenger2 in4394 and path4 in4402.
The stateless departure gate had discarded the early path acknowledgment.
The candidate now retains both independent counters and emits eligible
idempotent stages in drop/unloaded/departure order. Native-order and live-N
reordered-counter tests pass. N itself is still running the earlier binary;
its successful ground deployment is not proof of this departure correction.

N cleared all five final groups with eight real kills, three precision kills,
and three earlier automation deaths. Combat XP185 was persisted. Luna drove
31 final-room turns; bounded player-camera assistance and ordinary L1/R1
finished Rahn and the remaining enemies. NPC health/ammunition and mission
state were not edited. Its durable `n-combat-proof.json` explicitly records
failure: the final scene closed with `invalid ship player state`.
The new admission handler incorrectly tested C24 membership acknowledgment
instead of C11 activity refresh. Live frame8910 contains revision60/content13;
the wrong enum left the ordinal unset. O corrects the packet kind, invalidates
an unload ordinal, and waits for independent C11/C06 inputs rather than closing
an incomplete admission. Tests cover the actual N bytes and snapshot-before-
refresh ordering. A fresh O trial includes this correction and the dropship
counter-order fix. Completion remains under dynamic test.

Final-check baseline before the admission correction: `go test ./...`,
`staticcheck ./...`, and118 Python tests passed (one skipped). Focused admission
checks pass after the correction.

September17, O completed all85 travel hops uninterrupted, deployed/unloaded/
departed both Divide dropships, and cleared all five final groups with eight
real kills and zero deaths. Luna used the existing low-reasoning conversation;
bounded camera assistance and ordinary L1/R1 finished combat. No NPC health,
ammunition, or encounter state was written. The C11 correction kept the
connection alive through the final load, but the scene remained black and
movie29 never reported started2120. This is not mission completion evidence.
See `captures/rpcs3/analysis/20260916-guardian-full/o-combat-proof.json`.

A read-only PINE inspection confirmed movie29's S05 authority was decoded
(start5515/state2), so the command was not simply lost. Comparing native
3340/3355 against O7069 exposed a stale global activity slice: schema80800b8f
fields6/7 still described Breach24/hash68935472 although membership had
advanced to departure105/empty definition hash. The new projection updates
these fields from live C15 current references at late bubble transitions.
A hardware-golden test proves those two fields alone explain the complete
native3340->3355 global-state difference. P is a fresh full replay of this
change; final cinematic and reward delivery are still unverified.

September17, P verified all85 hops, both complete Divide dropship lifecycles,
and nine final-room kills with zero deaths. Luna resumed the same low-reasoning
conversation; bounded player-camera assistance finished the fight. Ordinary
controller strafing found an unobstructed angle around Rahn's machinery.
Measured firing positions and the remaining initial sensor identifiers are
preserved in `captures/rpcs3/analysis/20260916-guardian-full/p-combat-proof.json`.
The global scene correction was observed as105/811c9dc5, but movie29 still
never started. P is explicitly failed completion evidence.

Read-only PINE inspection found17 pending-initialization sensors (+0x15):
4786c0e0 families15:0,17:2 and12:6..20. Movie29 had pending application+0x42.
Headless Ghidra plus raw PPC disassembly traced the barrier at001df358 and
application at001e0a94. A single applicable uninitialized sensor prevents all
queued state from reaching component wiring. The missing records exactly
match the player families removed by our scene filter. Q supplies generated
empty player slots, native-shaped inactive timer and live identity/statistics
initialization. Golden empty-player/timer tests and live-counter layout tests
pass. Q is a fresh full replay; cinematic/results/delivery remain pending.

Q was stopped during initial setup to include the next native transition: after
movie retirement, frame3399 enables a zero-remaining results timer. The common
filter drops its capture clock, so R sends the existing generated mission
countdown with zero remaining before presenting results. R uses a backup of
Q's pre-gameplay DB (no weapon/combat/completion progress), a fresh emulator
launch and new activity instance. Setup reached first person normally. Two
measured P firing positions extend the route to87 hops; their first memory
replay is included in R. The wrapper's movie verification window is now180s.
The original client binary/provenance is unchanged.

R's first-gun replay stopped at breach_contact after successfully writing its
position: the entrance camera restored yaw0.0588 over requested0.0355, a1.3deg
difference just outside the strict post-write guard. The screenshot, actor and
physics receipt all confirmed the correct standing position and eastward view.
This checkpoint now preserves the view established by the preceding boundary;
no angle change is required for its straight corridor input. R resumed at that
checkpoint in the same mission with a new write journal. The failed original
receipt remains recorded; this is not an uninterrupted replay claim.

R follow-up inspection before final combat: native unload3465 retains the idle
load105/EmptyHash, and global3474 still names105. The client already clears
Requested in3343 (P likewise clears it when105 becomes current), so the normal
final Current=-1 delta will reconcile to an empty member list. No speculative
load/global reset was added. These fields alone do not establish an unload bug.
The full Go check initially exhausted local disk during linking;13 obsolete
trial server binaries were removed (about710MB) and tests rerun serially.


September17, R completed all87 measured hops in the same mission across the
recorded Breach camera-guard resume. Both Divide dropships completed deployment,
unloading and departure. All five Dock13 groups cleared with eight actual
controller kills, two precision kills and zero deaths. Luna used the continuous
low-reasoning conversation; supervised player-camera tracking with ordinary
L1/R1 completed the final fight. No NPC health, ammo or mission state was poked.

The17 generated initial records removed the client initialization barrier.
Read-only inspection found zero pending initials. Movie29 started (live7912)
and retired (8034), about85seconds apart, with a visible departure cinematic.
Activity Rewards showed8/2/0 and Arcadia Class Jumpship; Mission Summary showed
A Guardian Rises and25%precision. Continue cleared the pending award and moved
the ship into equipped inventory. Durable screenshots and compact route,
combat/cinematic and delivery receipts are saved under
`captures/rpcs3/analysis/20260916-guardian-full/` with the `r-` prefix.

The client then automatically selected City arrival1856964953, which is a
separate two-movie activity. That unsupported fallback timed out. Corrected
May28 connection2 plus adjacent main traffic is preserved as
`captures/ps3/analysis/guardian-intro/reassembled-city-arrival.jsonl` (no headers
or keys). It uses bubbles25/26, movie resource2fe7dbe6 indices0/2, and publishes
history41 at main3686. Tower selection follows3755. Initial speculative City
wiring was removed without a live implementation; combat history40 does not
fabricate City completion41. This follow-on remains a known limitation beyond
the verified playable mission/results/reward endpoint.

After removing13 obsolete owned trial binaries to recover disk space,
`go test -p 1 ./...` and `staticcheck ./...` passed. Final cleanup stops only the
owned emulator/server and restores this run's backed-up emulator/network
configuration. The retained evidence explicitly distinguishes assistance,
resumed travel and the unsupported following activity.

Final verification after removing the unimplemented City wiring: all Go tests
passed (`go test -p 1 ./...`), staticcheck passed, and the complete tools unittest
suite passed118 tests with one skip. The87-hop route validator and
`git diff --check` passed. RPCS3 reported no live process; both backed-up
config.yml and rpcn.yml were restored. Only the owned server/emulator were
stopped. No public deployment was changed.
