# October 2: Guardian D, fixed generated scene lifecycle

The user clarified that byte equality is a differential aid, not acceptance.
This trial validates behavior, state and ordering with intentional live event
serials and simulation clocks. It does not attempt retail cipher equality.

The bounded scene change freezes primary scene notifications and authority in
the existing story publication owner. Constructor maps are private until the
whole-write receipt; duplicate Current preserves its occurrence, while real
departure/re-entry creates another. Same-world replacement preserves frozen
events and waits for its own Current, including a changed Current arriving
before the replacement baseline writes. Source purge remains a prerequisite.
Guardian's exceptional intro phase notices and authored phase announcements
remain separate pending policy; no fixed three-event burst was introduced.

Actual C15/writer tests cover partial failure and frozen retry, replacement,
changed Current before baseline receipt, ordinal-only updates, departure and
re-entry, C20 release, unrelated purge, and matching purge. First projection
integration recursively took Session.mu through missionInstance; projection
now runs once outside that lock under the activity owner. The first full BAP
run found an existing mixed-demand test relying on the retired manager's
Current. It now supplies actual fresh Current and asserts initialization after
its successful scene receipt; all other continuation assertions remain.

Validation on the fixed source: full BAP13.459s, focused race8.719s. Logs are
`.d1/runlogs/generated-acceptance-20260926/phase-scene-full-v2.log` and
`phase-scene-race.log`. These ignored logs are run evidence, not final CI.
The1,276-file remote source manifest is
`a3950x:/home/nickgregory/d1-generated-acceptance-20260926/check-peer-parity/source-phase-scene-native-20261002-manifest.json`,
SHA3552b0876b18cb195ff0a6a431074ee2292db6854c4cfa031634a55b73d70cd4.
The Go1.26.8 binary SHA is
ba2e0e1f0a8ac6ea6b04776a351a6715cd07f29fd5bd25d6f5ab063d14f34b5a.
No runtime hot edits are permitted for this trial.

Owned trial root on a3950x:
`/home/nickgregory/d1-generated-acceptance-20260926/native-guardian-d-20261002`.
Local evidence root: `.d1/runlogs/native-matrix-20261002`.
Only the previously owned stopped server and client2 containers are reused.
Their original binary, start script, client configuration/launch and tools
were backed up before preparation. The unchanged historical Q source DB SHA
is58f203d6fe67f9365a38539adfc0436074154775d4af1ad1f8c3906260adbc9b;
its disposable copy binds only the existing trial RPCN identity. The starting
copy is3cda7cd0f1cfab0d920a5bdc380caa37a741487fed84fbc1cf9b45954467a4d8.

Custom RPCS3 isbe149eae651d4452aded249d8ae6616685a533536fd37be1ffb90e134b6e733a,
with PPU and SPU LLVM. The client ELF remains
81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c,
provenance
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
No new client patch is added. The initial server setup attempt lacked its
owned STUN aliases; restarting with immediate namespace alias restoration
fixed binding before the first emulator boot. This is provisioning, not a
failed gameplay trial.

Planned travel uses the measured P route with C's bounded ordinary movement
corrections. Combat uses one continuous Luna fast/low controller conversation,
with bounded100x player vitality after rifle pickup and ownership revalidation
after loading/respawn. No NPC health, mission sensors or counters are written.
Actual kills and living Rahn state, death/respawn cleanup, ship movie, results,
ordinary Continue, both natural City movies, and playable Tower are acceptance
checks. Group-clear reports alone are not combat completion evidence.

## October 2 native progress, 16:26 PDT

The historical character entered the rendered Breach world after normal intro
skip. Measured travel reached the interior and crossed Current112 to24; the
route then began breach_contact, which requires the preceding boundary check
to pass. Live main/activity traffic continues. No combat or reward claim yet.
The setup helper saved a black transitional in-world screenshot; a fresh
supervisor screenshot verified rendered cars/wall instead of relying on it.

The24-hop first-weapon route passed in457.5s. Independently reviewed rifle
HUD25 at pickup and24/184 after ordinary R1 fire. Bounded100x vitality then
started. Travel stopped at the Divide guard: successful hop plus4.5s ordinary
walking left Current24 at362.55,-681.57,8.37. The helper exited, cleared pad
and restored its assist. A fresh guarded2s forward walk crossed toCurrent96
at357.205,-681.681,8.662; screenshot shows THE DIVIDE. This is a measured
travel correction, not a server defect. Same game resumed at fan_right_door
in guardian-d-resume with a fresh vitality ownership check; no memory hop was
repeated and no native binary/source changed.

Resumed travel passed in317.8s, including real central trigger
9243dffb:29:30 and Current96→104 Dock loading. No Dock correction was needed.
One Luna fast/low conversation began at ship_south_cover, thread
01a0fefc-15a3-76d3-9898-9b6552e711e0. Its first overlong camera action was
rejected by the existing controller guard before any input; it continues in
the same thread. Rendered incoming fire is visible; no kill claim yet.

The first fight produced one recorded primary precision kill, then a real
Dreg shock-pistol death. GUARDIAN DOWN screenshot and persisted state agree:
phase=dock_combat, kills1/deaths1, encounterInterrupted=true; cleanup did not
start ship movie/results. Groups8–12 were not cleared, with group9 carrying
completedBeforeInterruption=true. Ordinary Square respawn produced a new player
owner1929085676 and rifle25/214 at Dock entrance. Interruption cleared while
stats stayed1/1; group9 regained its earned cleared state, the other groups
await reentry. Same Luna thread resumes after measured Dock travel.
The old vitality journal confirms limits65/85→6500/8500 and repeated damage
refreshes, but this did not prevent ordinary lethal damage. It remains an
experimental assist, not invincibility. The dead-owner guard stopped refresh
and restoration refused stale ownership; new player gets a new receipt.

The resumed driver immediately returned blocked because it interpreted the
prior death-stop instruction as still active. Explicit supervisor authorization
now distinguishes handled deaths from a new death. During that orchestration
pause the character died a second time: screenshot identifies living Rahn,
Devil Captain, using Shrapnel Launcher. Ordinary Square respawn was used again.
The same Luna thread now runs directly from Dock entrance, without a wrapper
waiting for ship evidence after a blocked result. Existing combined600s assist
records limits and damage continuously for this new player; its expiration is
supervised. No stats, NPCs or mission sensors were changed.

Controller recovery was bounded after aim/navigation drift. The supervisor
returned through the existing measured ship_south_cover guarded route and
used ordinary feedback-controlled northward facing, derived from earlier
actual D combat poses. No landing was inferred from NPC coordinates. The
route passed19.9s. After actual ship-room reentry the previously unfinished
groups8/10/11/12 reported fresh state4 and regained active=true; group9 retained
its earned clear. Persisted kills increased to3 with deaths2. Thus the earlier
state3 approach observations were not proof of a rearm defect. Rahn remains
visibly alive and under real controller attack. Super inspection found no
supported owned component and performed no write. Combined assistance is
renewed in bounded600s intervals, each with a fresh owner guard.

### October 2 evening: bounded combat continuation

After the measured return, ordinary rifle combat increased persisted kills to8
with deaths2. The eighth is combat.report revision1279, event03df661d,
primary=true/precision=false/XP20; it did not clear groups11/12. Controller
navigation/aiming overhead required short five-turn reviews. Read-only squad
positions were used to explain where to look, never as landing coordinates or
proof of life. No NPC state was written.

Combat6 approached the visible Dreg and issued three ordinary R2 melee taps.
The post-action image showed damage but no kill. Combat7 advanced another0.6s,
issued R2 and waited2s for the animation at roughly14FPS: visible corpse/+20
and combat.report revision1356 (03df661e, primary=false, XP20) agree. Group12
then reported state2 at1360; kills9/deaths2, only group11 still active and
uncleared. The supervisor continues to identify the remaining enemy visually;
Rahn death is not inferred from count or disappearance. Combined player-only
assistance continues in separately journaled600s windows; no super write was
made after the unsupported-owned-component refusal.

Combat8 faced west with ordinary controller feedback and visually reacquired a
point-blank living Dreg. Two R2 taps separated by2s produced the tenth real
kill, revision1381/event03df661f (non-primary, XP20), followed by group11
state2 at1385 and mission phase ship at1386. The immediate screenshot shows
the ship cinematic, not GUARDIAN DOWN. Visual driver's playable-camera guard
stopped at this expected movie boundary; the player assist also exited.
No further combat input is sent. Stats remain10kills/2deaths and group9's
pre-death earned clear is preserved. Natural movie/results/Continue validation
is now in progress; this milestone alone is not the full chain pass.

### October 2 evening: City completes, automatic Tower handoff remains open

The ship movie naturally retired into Activity Rewards displaying10kills,
4precision,2deaths and Arcadia. Short Triangle0.12s/0.6s taps did not accept
Continue; the established4s hold did. No cancel/back or Director selection was
used. City selected automatically at7810, movie0 Started/Retired7909/7953,
movie1 Started/Retired8006/8065, without1393 skips. Fresh screenshots confirm
both rendered movies; the first movie1 callback screenshot caught its black
loading frame, so a later rendered image is retained.

After City, ARMSDAY and EVERVERSE GRAND OPENING first-visit notices appeared.
The arrival monitor was stopped before supervisor Cross0.3s acknowledgements
of each visible OK. The client then remained in ship-equipped Orbit, with no
Tower selection. The monitor's existing notice handling was gated to before
City selection, so it would not dismiss these later notices automatically.
This harness limitation does not explain the persistent Orbit after dismissal.

Read-only DB inspection confirms guardian_intro=false, history40/41/610 all3,
separate mission-complete/city-arrival receipts, Arcadia2390487994 equipped,
and zero pending rewards. Live D remains unchanged; immutable observation
snapshot at2026-10-03T00:48:00Z has traceSHA
dacced43a130a30193a28374d49fce8eb3643c29bc4b58ed8bc953d5851bbb02
and DBSHA42871f529b9fc05b0914071265fbf6e6201ceedea7f85d0bc8f0392f4906baa3.

The bounded discriminator is the selected activity successor edge, not a clock.
D has City activity162 false at7812/7839 and never publishes true. Independent
hardware changes false3541→true3686 with history41 before second movie;
successful native P changes false4354→true4509 before secondPlaying4517.
D's final Retired/Countdown/Phase8 and withdrawal rows are present, and the
third00cd request correctly receives36bytes. Thus City history-only refresh
omitted the activity completion tuple required by the earlier implementation.
A separate source edit attaches the shared exact-admission completion receipt
to history refresh plus typed successor publication; it is NOT in trial D.
Failed whole write and canceled waiter/late success now exercise the actual
writer in the existing City award test, preserving movie gating and exactly-once
history41. Focused tests1.669s and focused race5.886s pass. Native validation
of the fix remains open; no live resource/mission state is forced to claim it.

## October 2, 2026 addendum: City successor fix and isolated native F

The missing City activity-successor edge was corrected at the phase-1 award
publication, using the existing exact-owner whole-write completion receipt.
Hardware and successful P both publish this edge with history 41 before the
second movie; it is not a final-retirement-only transition. Failed writes retain
the delivery obligation, including when the award already exists in the DB.
Actual partial-write and canceled-waiter/late-success tests preserve one award
and keep second-movie startup behind the required publication.

The frozen native source manifest is
`2532b690fd4a70e67c7fea57e8c9c3a61a1598c1646450554bf44f2104ccbd32`
(1,277 files). Production binary SHA-256 is
`24c31f8170a77da5755af4e3b1a64a782a1adaf7d1535f378f29a81e1b02c505`.
The legitimate September 17 post-Guardian DB started with history 40/41/610
values 3/1/3, an equipped ship, the Guardian award and no City award. The fresh
copy changed only its RPCN test-account binding.

Initial isolated setup E did not admit City: Tower was visibly locked while
history 41 was incomplete. The old level-40 calibrated Director route also did
not fit this early-progression menu. We stopped those bounded menu attempts,
retained the screenshot discriminator and restored E. On F, screenshot-guided
ordinary Earth → Gateway → A Guardian Rises → Launch was available. A declared
one-shot server test overlay was compiled to substitute an initial Guardian
selection with City; its exact patch/build hashes are retained with the proof.
**The overlay never activated:** structural decoding of every Director request
shows the first selection was already City, activity hash 1856964953/type
1299744814, at frame 177. There was no request matching Guardian hash
1846390409. The UI label did not describe the actual selected activity. No
client patch, completion injection, history edit or later selection override
was used. The diagnostic binary remains disclosed despite the unused branch.

F used the same custom RPCS3 build and baseline signed-manifest ELF as D, with
PPU/SPU LLVM, no vitality/super assist, and no movie skipping. After the initial
Launch, there was no controller input until automatic Tower placement:

- City movie 0 Started 279, naturally Retired 322.
- City activity 162 successor false at 179/202, true at 376.
- Movie 1 Started 379, naturally Retired 438.
- Client automatically selected Tower at 461; Current 24 at 530.
- A later screenshot confirms the rendered player in Tower Plaza. A new Luna
  fast/low conversation issued two ordinary two-second forward walks with a
  one-second wait. Measured displacement was 7.630 metres, camera mode remained
  0, and independently observed connected dwell was 91.932 seconds.
- Persisted history 40/41/610 is 3/3/3, one City award exists, no pending rewards
  remain, and the ship is equipped.

This is an isolated City-to-Tower native pass from legitimate historical state,
not an uninterrupted rerun of the Guardian chain. D separately established
combat, death/respawn recovery, ship/results and ordinary Continue into both
City movies. F closes the specific missing successor/handoff behavior without
repeating D combat. The final trace/DB hashes, baseline and overlay build hashes,
structural request inventory, three screenshots and teardown receipt are in
`captures/rpcs3/analysis/20261002-native-city-f/proof.json`. Both owned containers
were stopped, and original binary/start/config/launch/tools restored. No runtime
is left attached to this task.

## October 2, 2026 addendum: scripted startup retry

Separate from the frozen F build, `advanceStoryStartup` now rechecks retained,
validated Ready/Started sensing on ordinary owned traffic. It no longer requires
another C06 after a failed projection or dispatch. The `Started` latch is set
only after `a.ready` successfully dispatches and drains, followed by exact-owner
revalidation. Existing projection IDs and durable outbox dedupe supply
idempotence; no second startup state machine was added.

`TestStoryStartupRetriesObservedDemandOnOrdinaryTraffic` exercises the actual
owned handler and real partial writes for failure before Ready, failed Dispatch,
and successful Dispatch followed by failed outbox delivery. Ordinary non-C06
traffic finishes each case with one opening event commit and one decoded
successful Playing publication; repeated traffic emits no duplicate startup.
Never-ready ordinary traffic emits nothing.

Validation on the combined current source:

- Focused new test: PASS, 0.999 seconds.
- `go test -race ./v2/internal/bap -run 'TestStoryStartup' -count=1`: PASS,
  5.818 seconds.
- `go test ./v2/internal/bap -count=1`: PASS, 13.557 seconds.
- `gofmt` on changed Go and `git diff --check`: clean.

Small exact logs are included with the F proof, while explicitly stating that
this later startup change was not in the native F binary. The 1,279-file current
handoff manifest SHA-256 is
`1eaa0763e7e2af0dfc2b42ef753682b7f45b4c615a519623c3007424fa37c64f`.
It adds the focused test and reusable Tower arrival movement route to the frozen
native source, with corresponding implementation/README changes. Remaining
work is the bounded destination/Lair direct-publication adapters and the queued
behavior/native matrix; no new Dark/Venus/Ishtar investigation was started.
Final exact-tree CI remains pending after that work. No commit or push.
