# Devils' Lair live implementation trial

Scope: full original PS3/Taken King Normal strike, including combat, Refinery
barrier waves, Walker, Sepiks, and checkpoint recovery. Completion is not yet
verified. Static map/capture findings are in
`progress_logs/2026-09-19-strike-authored-map.md` and its JSON companion.

Root owns a3950x container `d1-tower-pair-2-20260913`; isolated run directory
`/run/devils-lair-20260918`, local evidence `.d1/runlogs/devils-lair-20260918`.
The existing Xvfb is shared infrastructure. Emulator config files were backed
up before changing the task's local-server routing/RPCN selection. The Titan
baseline is a consistent copy of the completed Warmind N3 database. No production
database is used. PPU and SPU LLVM were confirmed in the runtime log.

Custom emulator binary SHA256:
`be149eae651d4452aded249d8ae6616685a533536fd37be1ffb90e134b6e733a`.
Game executable UUID `PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a`;
patch provenance:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
No new game executable patches. Remote startup requires the existing Qt plugin
path and a 64 MiB stack limit. Deterministic title/character/Orbit and strike
selection scripts reached matchmaking; the solo timeout launched the strike.

First trial stalled at fly-in. The primary sent the current-world handoff in
121 bytes, then a separate 10-byte owner identity. Existing strike code only
recognized the coalesced 130-byte capture shape. The secondary also coalesced
its peer advertisement with identity data (271 bytes), which a length check
rejected. Generalized the existing Warmind structural handoff validator to an
explicit insertion index/hash; strike uses160/70808b57. Both reports must agree
on a nonzero owner, after admission, on the primary stream. Peer advertisements
are structurally validated independently of packet length. Captured combined,
both split orders, wrong owner/world/role, pre-admission, and duplicate handoff
are covered by focused tests. Live retest in progress.

The complete authored scenario catalog is now embedded for Devils' Lair; all
22 selected states resolve without missing tags. Focused package/named-sensor
tests passed. This is authored structure, not evidence that constructor defaults
alone spawn the intended encounters.

Super-charge investigation currently has only a guarded read-only candidate
scanner in the ignored run directory. No super memory address has been identified
or written yet. Player health assistance and all combat remain to be tested.

## Live insertion and navigation results

Relaunch C confirmed the structural handoff fix: actual gameplay spawned at
`[409.34885,-401.05789,6.60233]`, angles`[3.029776,0]`, private insertion160.
Luna fast/low used one continuous conversation across supervised respawns.
Public Fallen and Hive visibly spawned and killed the low-Light Titan twice.
Its reported shaded "Refinery entrance" was still the exterior Rocketyard;
no private arrival is claimed. The damage-fraction reset helper logged writes
but did not prevent the second death, so it is insufficient for god mode.
A bounded100x vitality-limit maintenance trial replaced that experiment.

Guarded memory replay of the measured exterior approach
`[340.25897,-377.17224,4.15226]` passed with the same executable and bubble160.
The position/heading are stored in `tools/input_examples/routes/devils_lair_approach.json`.
The continuous in-world driver task is
`tools/input_examples/routes/devils_lair_survey.md`; it now explicitly requires
a zone title or actual load boundary rather than shade as arrival evidence.

The test profile had an equipped Striker but no acquired Fist of Havoc. Before
next login, the isolated DB was backed up and its native grid132 nodes0/20 and
ability selections were enabled (Lift/Fist of Havoc). This is explicit testing
assistance, not earned mission progress or a change to public character defaults.
Super memory scanning must be repeated after loading that state; earlier scans
were not observing an available super.

### Trial D preparation

Integrated the independently audited Refinery effect projections (42 bodies /
138 authority records), runtime input adapter and new captured Refinery travel
phases. Full `go test ./v2/internal/bap ./v2/internal/game` passed before launch.
The prior maintained 100x health-limit run remained alive while navigating the
corridor; that is not yet proof of invincibility under sustained combat. Damage
fraction refresh alone had failed. Trial D uses the isolated DB Striker ability
setup recorded above; super energy is still read-only research.

Read-only live PINE codec handle resolution on trial D PID610361, EBOOT UUID
`PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a`, identified the Walker type38
selector schemas. This let the static researcher decode dropship actor6's entire
469-bit initial authority record, including its four route commands, without
using a guessed record extent.

### Super energy identified and repeat-cast verified

Trial D acquired Striker/Fist of Havoc, showed a full yellow HUD, and cast via
ordinary L2+R2. Absolute float diffs were noisy because components compact while
playing. Read-only snapshots matched owned component identity/schema/handle and
relative offsets across relocation. Definition80a73e7b/schema80802afe, owner+1c,
energy+19c and published copy+8b0 were1 before casting, then rose from0.2256167 to
0.3015001 over41.16 wall seconds. Current address changed; absolute addresses are
not reusable. The original owner remained536576010 in RPCS3 PID610361.

Three single-field experiments distinguished source and published values:

1. Energy+19c=1 stopped charging without updating published+8b0; super stayed
   unavailable. Published value remained0.46415496.
2. Restored energy to that value and set published+8b0=1; the next update replaced
   the published value with normal charging state (both0.46604371).
3. Energy+19c=0.9999 let the normal next tick clamp energy to1 and publish
   1.0000111. HUD turned yellow, and ordinary L2+R2 produced a second visible
   Fist of Havoc animation. Both values afterward were0.05521648.

The reusable guarded helper is `tools/rpcs3_super_assist.py`; it never writes
published state and permits the native final charging update. Bounded live
maintenance started after these experiments. The health-limit maintainer stopped
on the super's camera transition (rather than writing through an ambiguous actor
resolution); its already applied limits remained. No invincibility flag was
identified, and 100x limits should not be described as strict god mode.

### Late-strike reconstruction and route correction

The Rocketyard doorway at the first saved pose was a public storage approach,
not the Refinery entrance. The live driver traversed west via the container yard
and Hive stairs. Added measured poses to the route, explicitly unreplayed until
a fresh trial. Strict native waypoint extraction gives initial target
`[169.591232,-281.903625,14.789700]`, far northwest of that first pose. Normalized
metadata is in `progress_logs/mission-player-state-20260917-evidence/devils-lair-native-waypoints.json`.
These are marker vectors, not safe teleport landing coordinates.

Sepiks scene constructors and guard/boss effects were independently extracted
and implemented; see `2026-09-18-devils-lair-sepiks-experiment.md`. The live
adapter now has a generated late-scene path and four-guard active4-to-clear2
stage gate, with death/interruption protection. Late objective activation uses
the authored global family32 bindings and native schema80802a1b state0/2 deltas.
The encounter populations, activation policy and late objectives remain
experimental, not live verified. Walker/drop-ship stages retain native separate
commands rather than replaying all effects at once.

Completion identity/history and XP-only policy are documented separately in
`2026-09-18-devils-lair-completion-policy.md`. The reconstructed controller uses
persisted postgame serial5 after the last captured Walker serial4. No complete
strike ending exists in the inspected captures; this is a testable explicit
policy, not a claim about retail serial semantics or exact rewards.

The full repository test run initially exhausted local disk while linking tests
in parallel. A serial `go test -p 1 ./...` passed. Later builds required removing
77 recreatable superseded Go cache outputs (>20MiB, not touched for15minutes),
freeing about2.1GiB. No captures, game files, emulator caches or source were removed.

### Refinery admission and component compaction (trial D)

Ordinary controller movement from the measured hall crossed into Refinery: HUD
showed Refinery and Respawning Restricted; both streams completed loaded/ready
and scene delivery, and the instance activated the barrier objective. The route
now includes the settled hall pose and pre-crossing pose, still marked as not
fresh-run replayed. No console deployment or private wave kill was verified in D.

The old opening objective remained active after arrival, leaving the HUD diamond
behind the player. Barrier activation now explicitly retires authored family32
objectives0/3/6 before installing the captured console objective. Focused tests
pass; the visual marker correction awaits E.

Resource compaction left two identical owner/schema headers for the super
component. The helper now resolves the native resource handle through its table
and checks that the candidate is the current allocation (with unsigned32 offset
arithmetic). Stale copies are rejected; guarded native refill resumed after the
crossing. Twenty assistance tests pass, including stale-copy rejection.

D eventually returned to Orbit with the visible 'Still there?' inactivity notice,
not a network error. The long exploration used only sticks; the documented
retail watchdog requires digital activity too. Added ordinary periodic jumps to
the driving instructions, rather than disabling the watchdog. Subsequent combat
and checkpoint validation remain outstanding.

### Trial E: repeatable entry and first private fight

The five-hop route replay passed in67seconds, including actual controller
crossing into Refinery152 and the on-screen Refinery title. The live authored
console66 resolves to[28.1233,-133.1872,8.5071]; an exploratory nearby move
settled at[32.00394,-136.00287,6.83452] and showed Deploy Ghost. Added that
settled pose as the sixth hop, explicitly not yet fresh-run replayed.

Short Square holds failed to produce interaction events. Returning to the
first prompt pose and holding Square8wallseconds succeeded at approximately
19fps: Ghost appeared, said “Pretty complex. I'll need time.”, the HUD showed
Secure the Refinery / Mesh Layers Deactivated0of3, and owned interaction
advanced the server to refinery_wave_1/stage1a. Position versus hold-duration
causality is not fully isolated. Both first-wave squads report active4 and
two owned kills are persisted; no wave completion is claimed yet.

The newly resolved package English text distinguishes guard objective30 from
boss objective34. The script now emits separate guard/boss objective changes;
see the late-objective/door evidence log. This correction is not in trial E's
running binary. Checkpoint hooks are also pending the next binary/live trial.

### Combat navigation probe and checkpoint build

E's visual combat loop recorded3kills/0deaths while circling cover, both1a
squads active4. A read-only squad→actor→entity join identified enemy transforms.
Root's nearby test[46,-120,5.3] was **not a safe player landing**: the relocation
failed its post-write check, the player fell below the floor and died. Do not
add that target to a safe-hop route. The death screenshot showed Misadventure
and RespawnIn5; ordinary respawn was not attempted before stopping E. No claim
that this tested or failed the new checkpoint adapter (not loaded in E).

F installs the checkpoint hooks and distinct guard/boss objectives. Serial full
repository tests and focused staticcheck passed before launch. Enemy positions
remain targeting hints only; a valid player landing requires separate evidence.


### Trial F: real kills and an exposed stage gate

The console landing repeated successfully. The location/title presentation can
outlast the old three-second prompt assertion, so the approach now waits30s;
Square8s did deploy Ghost and start stage1a. The success assertion now matches
Secure the Refinery, before the subsequent mesh-counter presentation. The full
updated seven-hop approach still needs a fresh replay.

Two two-pose combat sweeps passed and produced eight owned kills. An ordinary
jump/forward traversal into the central floor, followed by two Fist of Havoc
casts, reached ten kills/zero deaths. Squad24's read-only member list became
empty, matching the visible absence of enemies. The script nevertheless stayed
at1a: fallen01a retained state2/sequence155 but active=false, while fallen01b
retained active=true/cleared=true/state2/sequence118. Investigating the actual
state lifecycle before changing the gate; kill count is not a substitute for
native squad completion.


### Trial G: reject a tempting but incorrect presence shortcut

The first attempted correction accepted raw3 or4 before clear2. G disproved
raw3 alone: both initial groups emitted transient3→2 during startup, advancing
1a→1b with no combat stats, then each actually populated with five members.
The read-only native membership reader independently saw five members in24/25.
A sparse field3 population count distinguishes this lifecycle; follow-up must
require positive population on an active report and a later zero/clear pair.
Do not treat G's early stage transition as gameplay success.

Approach crossing relocation stopped on a post-write physics-owner guard during
compaction. The saved receipt and fresh first-person read agreed on the target
position; root crossed with ordinary forward input and continued to the console.
The prompt and Secure the Refinery screenshots were visually correct but failed
full-frame OCR. Existing regional OCR recognized both exactly; the approach now
uses those measured text regions (run through uv for Pillow). Ghost deployment
again succeeded. The full three-pose combat route then passed67s and produced
eight actual kills/zero deaths, despite the known incorrect G stage gate.


G subsequently cleared the actual first23enemies with0deaths. Luna navigated
via ordinary controls east to[52.71157,-128.82581,4.29158], then north toward
the Shanks at[49.25,-120.93,5.66]; exact measured poses are in the combat route.
The final nearby Fist of Havoc killed the remaining Shanks, activated wave2,
and visibly changed Mesh Layers Deactivated to1of3. Screenshot:
`progress_logs/devils-lair-20260918-evidence/refinery-first-mesh-g.png`.
This validates spawn/combat/counter effects, but not G's premature first-subwave
gate; the corrected population policy requires fresh-run validation.


H includes the population witness and typed Sepiks filter, with sparse field3
admitted by the primary BAP adapter. Focused tests and full serial
`go test -p1 ./...` passed before launch. Current Sepiks filter construction
is native-encoding-backed but its boss application remains reconstructed.


### H: corrected population gate and replay tooling

All seven approach hops passed together in125.4s, including ordinary Refinery
crossing, regional Deploy Ghost check,8sSquare and Secure the Refinery. Before
combat the runtime stayed1a while squads populated. Ten owned kills then
advanced1b with both accepted member counts0 and clear2. Fifteen owned kills
advanced1c, validating the corrected gate's positive and negative live paths.

A later combat replay could not validate physics because downward camera pitch
reduced eye height to1.58m while the standing capsule stayed1.11m. An angle-only
pitch0 update restored the existing physics checks. Added opt-in prealign_view
with its own journal; no ownership/position/posture guard was weakened. The
complete six-pose combat sweep with alignment passed148.4s. It reached22kills,
leaving one moving Shank outside the fixed sweep; Luna resumes for that target.
The H server does not yet include the subsequent Refinery checkpoint extension.

### H: first layer and live combat hints

Persistent Luna finished the remaining Shank with ordinary controls at23kills,
0deaths, and visible Mesh Layers Deactivated1of3. Screenshot:
`progress_logs/devils-lair-20260918-evidence/refinery-first-mesh-h.png`.
The next six-pose sweep reached30kills. The measured north-end floor relocation
passed26.6s, but its casts happened after the bounded refill expired and did not
clear the remaining Fallen. Renewing assistance and resuming the same Luna
thread with freshly read squad positions killed it and advanced2a to2b at31kills.

The visual harness can now batch read-only squad hints before each decision;
first live turn correctly identified a target that had moved from its prior
location. Each hint retains unknown alive/landing status; failure is unavailable,
not a completed encounter. Four squad-reader guard tests and Python compilation
passed. This does not yet establish all three mesh layers or later encounters.

H persistent Luna then completed layer2 and entered mixed Fallen/Hive wave3a
with41kills/0deaths after its first extra slam. Visible layer2 screenshot:
`progress_logs/devils-lair-20260918-evidence/refinery-second-mesh-h.png`.
Selected ordinary player poses are retained in the adjacent
`refinery-wave2-player-poses.json`; these are not yet replay-qualified landings.
The driver handed off at2of3 and resumed the same conversation with final-wave
squad indices. Current static checkpoint support also includes Refinery entry
reset, but H predates that extension and no live checkpoint result is claimed.

### H: later Hive groups, respawn and assistance limits

After Luna exposed the last3aAcolyte, bounded camera aim plus a real rifle
burst killed it and advanced3b at50kills/1primary. Three subsequent combat
deaths were observed (Thrall and Wizard Darkness Blast), with Square respawns
to the Refinery entrance. Previously cleared groups were retained; returning
to the arena produced fresh populations/reports. No native checkpoint-reload
handshake is claimed from these ordinary respawns.

One-time100x vitality limits and periodic damage refresh did not guarantee
survival. The helpers reject non-first-person cameras and stop on owner change;
one death followed the last recorded refresh by0.582s. The limits remained
6500/6500/8500/8500 immediately after a later credited Wizard kill, so a reset
on every kill is disproved. Ranged combat with refresh remained stable.
Evidence: adjacent `health-h-kill55.json` and `refinery-wizard-h.png`.

H ended at55kills/2primary/1precision/3deaths, stage3b, when the client showed
Still There and returned to Orbit during stationary assisted rifle tests.
Rifle/reload input and camera memory writes did not prevent that watchdog.
Future assisted firing must include ordinary movement/jump between bursts.
This is not a full Refinery, checkpoint or strike completion result.

I starts with current controller/checkpoint changes, still PPU/SPU LLVM. The
isolated research DB additionally raises six equipped armor/ghost item powers
to335 and the character light/power stamp, with an offline backup and receipt.
This is test assistance, not a production grant or mission-state shortcut.

### Trial I: assistance stability and second-layer repeat

I repeated the corrected first and second Refinery layers at23 and39owned
kills respectively, with zero deaths. The new guarded assistance probes survive
native super-camera changes and component compaction; a complete600second
combined vitality/super run finished normally. This remains bounded test
assistance, not a verified invulnerability flag.

The eighth combat landing, north-inner-floor, was measured during H and passed
I5's guarded relocation. I4 failed its post-write view check during visible
melee flinch; fresh inspection confirmed the same player/position and changed
angles. I6 failed before writing. Neither failure was treated as a successful
hop. Clearing nearby attackers before reacquiring the camera allowed I5 to
pass. Route tests:7mission-route and9story-route tests passed.

An independent full native capture audit found no sequence resets across the
late reused squads; fresh positive population witnesses and generation changes
match the implementation. See `2026-09-18-refinery-reuse-sequences.md` for the
compact evidence table. This does not establish live completion of those waves.

### Trial I: late Hive clear and first reused populations

The full eight-hop combat route passed I7 in197.6seconds. Luna's resumed visual
session then crossed the west floor; the remaining Acolyte required a clear
rifle angle around the console pipes. Camera-only aim inspection rejected two
occluded angles without firing. A normal right strafe/jump exposed the enemy;
a real rifle burst advanced3a→3b at46kills. The measured firing pose is in
`devils-lair-20260918-evidence/refinery-west-rifle-pose.json` (not yet replayed).
Thrall died to a super, one Wizard to a precision rifle kill, and a forward
jump/super cleared the remaining Hive:3b→3c at52kills/2primary/1precision/
0deaths. Both reused Shank groups populated; five more actual kills cleared
one group while the other correctly continued blocking the stage.

Health I4 stopped safely on a later reference-cache mismatch during a camera
transition. A fresh helper was started after validation; I5 subsequently ran
its full600seconds. Bounded assistance remains explicitly distinct from true
invulnerability. The focused Go strike/checkpoint tests passed again.

### Trial I: all three Refinery layers clear

3c cleared after60kills,3d after68. Luna visually approached the northeast
Vandals and used a close super; measured poses are preserved in adjacent
`refinery-i-combat-poses.json`. The east-floor replay then killed the final
major group and advanced to `reach_blast` at76kills/0deaths/2primary/1precision.
The non-gating fallen03a group remained populated, matching the native final
wave gate. The mesh-counter HUD disappeared and objective marker changed.
This establishes encounter progression, not yet physical barrier passage or
Walker/Sepiks completion. Compact DB receipt: `refinery-i-cleared.json`.

### Trial I: physical barrier passage

The first Luna exit survey looped through lower arena cover and west Hive
ledges. Auditing live closure/exit rows against retail found no missing effect
or stale objective; see `2026-09-18-devils-lair-i-refinery-exit-audit.md`. Package
laserweb placement35.64,-145.41,6.49 identified the correct entrance. From the
measured console, face south: the doorway beneath the red Russian sign is
visibly open (`refinery-exit-open-i.png`). Luna walked through to32.40,-144.88,
6.65, then east/south into the interior corridor. Neither prop origins nor
objective-marker vectors were used as teleport destinations.

An original D1 route/combat comparator also remains useful:
https://www.cheatcc.com/guides/destiny-guide-walkthrough/area-01-earth-26/strike-01-the-devil-s-lair/
It distinguishes the connecting Fallen patrol, Walker legs/core, and Sepiks
guards/shield from later remakes. Its route prose is not sufficient to replace
measured player poses.

### Trial I: measured stair route

Luna crossed the doorway but repeatedly turned beneath the diagonal stair
structure. Root used ordinary controller movement from a measured interior
pose to its east end50.87,-157.45,6.52, then faced southwest and walked up the
stairs through45.22,-162.43,8.47 to40.71,-166.84,11.20. These observations are
preserved in `refinery-i-stairs.json`. Luna resumed from the upper catwalk.
The new `tools/input_examples/routes/devils_lair_refinery_exit.json` stores
these measured points; doorway/interior hops passed individually, full-route
qualification is still pending. Schema validation and16route tests passed.

### Trial I: corridor navigation resolved

The original D1 video embedded in the guide above
(https://www.youtube.com/watch?v=bg556iTGqo0, approximately08:53–09:05)
shows the stairs, upper catwalk, pipe-side drop, and connecting enemy room.
Root replayed only the measured upper-catwalk pose (twice, both passed), then
used ordinary controls along the catwalk and down to16.20,-197.28,5.83.
Walking south at this point is blocked by low debris; a normal Cross jump
with forward movement clears it into15.12,-207.14,3.76. Facing east then
visibly reveals the active Fallen patrol, crates and interior stairs. Earlier
Luna loops treated this obstruction as a wall and circled back northeast.
No new server transition or client code patch was needed.

Measured poses are in
`devils-lair-20260918-evidence/refinery-i-corridor-poses.json`; the exit route
now includes the catwalk end, debris jump and enemy-room landing. Full-route
replay remains unqualified. Luna resumed the same conversation for actual
corridor combat with fresh bounded health/super helpers. The existing trial
remained at79kills/0deaths before that combat.

### Trial I: Blast geometry and pre-arrival phase ordering

Luna corridor combat reached81kills, then became repeatedly wedged under the
raised platform. Root used a guarded exploratory vertical relocation from
28.56,-195.33,3.91 to z9.5. The tool reported post-write failure because the
player was falling; it was not retried. Fresh observation confirmed the player
settled safely at28.58,-195.46,6.75. Normal northeast movement/super then reached
35.30,-188.37,6.89 and the exit. This is explicitly a geometry recovery probe,
not proof of a clean controller stair climb. Subsequent ordinary casts and
movement reached84kills/0deaths, the pipe corridor, exit stairs and visible
Blast courtyard. The corridor-enemy-room hop separately passed guarded replay.

Live owned incident2665 at frame13188/time1789768824.0943687 decodes to
owner200000000ef35ec8 and3c3ec728:29:47, matching native8731 exactly. The runtime
ignored this phase03 arrival trigger and remained reach_blast/refinery epoch1
even outside. Native8735 publishes phase4/map2 before8770 initialization;
current code waits for committed Blast plus local squad reports before emitting
phase4. That reverses the observed dependency and is the current leading
admission defect. A bounded implementation is in progress to publish the
objective/controller on the owned trigger while retaining genuine scene
admission as the gate for Walker activation. No incident, kill count, or
mission-state memory writes were used to force advancement.

Poses and compact trigger evidence:
`devils-lair-20260918-evidence/refinery-i-blast-approach.json`.
Raw screenshots, assistance receipts and trace remain ignored locally. The
regenerable downloaded reference video was deleted after route inspection.

### Trial J preparation

Integrated9bf2c7e (owned Blast approach trigger ordering). Focused Devils BAP/
game tests passed on main and Linux/amd64 server build succeeded. TrialI DB
was backed up locally before stopping only its owned RPCS3 process. Both
600-second assistance sessions had ended successfully. TrialJ starts the new
server with the same isolated database/profile and normal menu launch; fresh
instance progression is required. The measured exit route now also contains
the settled upper-room and pre-trigger doorway poses, with exploratory stair
recovery provenance explicit. Its10-hop schema validates; full replay pending.

### Trial J: sparse population and environmental death

Normal launch/approach passed. Full eight-hop combat sweep J8 passed in195.5s.
Root then walked west from the measured north floor and used ordinary supers;
all six Hive3b enemies died, reaching55kills/0deaths. Hive03 had published
count2 in state1, then sparse3/4, then count0/clear2; the conservative same-
packet witness never armed.579e750 preserves the in-stage count for state4
while keeping state3 strict. Exact DB regression and prior G negative proof
pass; see2026-09-18-devils-lair-j-sparse-four.md.

A deliberate fatal-fall checkpoint probe relocated the stationary player from
30.89122,-109.44056,4.20997 to the same XY/z-100. The first invocation omitted
the required evidence argument and was rejected before writing. The corrected
invocation recorded all writes and failed its post-check because the camera
was already in Guardian Down; it was not retried. The screenshot showed
Misadventure with a30-second ordinary respawn countdown. Server death count
remained0: its combat decoder rejected the observed168-byte incident, shorter
than the existing176-byte minimum. Compact exact wire proof is
`devils-lair-20260918-evidence/refinery-j-misadventure.json`. The new narrow
short-death class requires the observed death tags and cannot credit kills.
Focused decoder/hardware/respawn tests pass. Checkpoint recovery itself remains
unverified until this decoder fix is running.

### Trial K preparation

579e750 andf73ef69 are installed in the isolated a3950x server. Full
`go test -p1 ./...` passed. RPCS3 global PPU/SPU decoders both remain LLVM;
normal character selection/orbit passed and the client visibly searched1/3
for the strike. The new instance isdevils-lair-813cd690ac81a61703f4965ca1f30f1e.

K approach passed in127.2s; Ghost interaction entered1a. A deliberate fatal
fall at console XY/z-100 produced an owned death recognized by f73ef69:
0kills/1death and interrupted=true. Checkpoint arming then rejected the live
world reference with `unsupported Devils Lair checkpoint context`. The frame
error closed the primary stream, followed by visible Anteater/reconnect attempts.
RPCS3 was stopped after preserving the receipt in
`devils-lair-20260918-evidence/refinery-k-checkpoint.json`. No checkpoint success
is claimed. The guard is being compared with actual live admission fields.

### Trial L preparation

Installedcc1e37b, replacing the legacy outbound solo membership subset reader
with the existing complete typed decoder. K's exact ready/commit fixture now
arms/begins checkpoint recovery; full BAP tests pass. Normal title, Titan
selection and Orbit passed live; visible matchmaking1/3 started. Instance:
`devils-lair-69bcc0b08fa2292a5273aeef8599ae27`.

Housekeeping: stopped stale trace-following processes belonging only to this
run directory. Local ignoredD–I trace copies were losslessly gzip archived;
remote rotated trace directories and tracked compact receipts remain. Removed
only obsolete/regenerable local Devils server binaries to free disk.

L approach/console passed in124.6s. Repeated deliberate fatal fall at console
XY/z-100 was recognized exactly once; interrupted remainedtrue and initial
squad cleanup clear2 reports did not complete the wave. Checkpoint arming and
initial reload proceeded past K's reference failure, but primary C15 handling
failed at23:19:28.707 with`out-of-order checkpoint phase`, again closing the
activity stream. The five-second screenshot showed the black transition screen.
Stopped only this run's RPCS3 and trace follower after preserving the complete
trace and fall receipt. This advances the diagnosed boundary, not a successful
checkpoint reload.

### Trial M preparation

Installed17f5828 for independently coalesced checkpoint phases. Full BAP
tests passed in17.7s and the Linux server build passed sequentially. No
checkpoint success claim yet. Three measured J west-floor combat poses are
now preserved in`devils-lair-20260918-evidence/refinery-j-west-poses.json`;
they have not yet been replay-qualified.

Local disk constrained concurrent Go links.915older ignored drive-c through
drive-h files were copied to a3950x's owned test container under
`/run/devils-lair-20260918/mac-drive-c-h-archive`, all SHA256 values verified,
and only then removed locally. Local ignored`archived-drive-c-h.json` retains
the inventory. Current trials and all tracked compact evidence remain local.

### Trial M live boundary

Normal title/orbit/strike matchmaking launched with17f5828. The approach
memory write at the Refinery boundary returned an ownership-verification failure
after writing; fresh actor/camera reads confirmed the intended stable landing.
No write was repeated. Ordinary forward input crossed into Refinery152, then
the console-only route passed in60.4seconds and real Ghost deployment entered1a.

A deliberate console-X/Y fall toZ-100 produced one owned death, suspended
progress, and started the checkpoint. At23:39:33.573 UTC the first checkpoint
report was rejected with`checkpoint extra did not start at phase1`, causing
Anteater. This is another live sparse-phase boundary, not a successful checkpoint.
Stopped only owned RPCS3 PID887497 after preserving the receipt/trace. M uses the
same signed-manifest EBOOT provenance cited at the start of this log.

### Trial N rejoin boundary

Installedd91ba25 after full BAP tests passed17.9seconds; Linux build passed.
Both PPU and SPU LLVM confirmed. The title-to-orbit timed cursor stopped short
of the single Titan card; stopped its waiting script, sent a short right/up
controller input and Cross, then verified orbit before normal strike selection.
Full seven-hop approach passed in124.3seconds; Ghost deployment spawned both
first-wave squads with positive members and valid population witnesses.

Console fall counted one death and interrupted advancement. Initial checkpoint
handling progressed, but23:56:18.173 rejected the rejoin with`checkpoint rejoin
lacks purge or matching request`. Anteater followed. Saved complete N trace
and compact`devils-lair-20260918-evidence/refinery-n-checkpoint.json`; stopped
owned emulator896939 and its exact trace follower. Broader sparse-authority
review is underway. No checkpoint or mission-completion claim.

While the checkpoint accumulator fix was prepared, booted O's custom emulator
PID905874 to title only, without controller login. The N server remains until
the replacement binary is ready; no game session was started against it.
Offloaded613completed I/J combat/driver files in23directories to the owned
container's`/run/devils-lair-20260918/mac-combat-i-j-archive`, verified every
SHA256 before local removal, and retained the local ignored manifest
`archived-combat-i-j.json`. Current traces and tracked evidence remain local.

### Trial O: transport survives, player initialization remains incomplete

Installed `ce6a754`; normal strike launch and the measured approach reached
Refinery and real Ghost deployment. The first travel write succeeded but its
readback saw a relocated physics component. A fresh read verified the same
owner, body and intended position; the write was not repeated. The guarded
readback fix is documented separately and now installed for subsequent runs.

A deliberate fall counted one death. Checkpoint release, re-admission and
Extra phases 1–4 proceeded without server errors or disconnect, and persisted
state became Refinery epoch 2 / barrier. However, the screen remained
“Restarting From Last Checkpoint,” camera mode 5, and the client never sent
Extra 0. Ordinary State 0 at frame 1791 is a different field, not completion.
Stopped owned RPCS3 PID 905874 after preserving evidence. Booted the next
emulator PID 925262 to title only while preparing the replacement server.

Native initial resets 9799/9839 include all sixteen global player resources,
common player state and an inactive timer. Our O reset 1772 omitted those
families. Native fresh player C06 at 9860 precedes resumed player authorities
at 9866; O has no post-reset player C06 at all (147/147 batches decoded). Its
last player core at 1723 was the pre-reset death state. The missing resources
are therefore the next evidence-backed hypothesis; pending-resource flags
have not yet been directly measured. Compact comparison:
`devils-lair-20260918-evidence/refinery-o-checkpoint.json`.

The subsequent barrier projection also contains a captured fractional player
level (9.842 versus the live DB level 40). The checkpoint fix must keep actual
interaction tokens while replacing core/level from the current client/account.
No successful checkpoint or end-of-strike claim is made from O.

### Trial P preparation

Integrated owned checkpoint initialization and fresh player admission, plus the
native Load2-before-player ordering (`00ad3cf`). Full BAP tests passed in20.075s;
Linux build passed sequentially. The retry projection now retains live core/level
while preserving the captured console interaction token. Installed the new
server as owned PID931001, using the existing P emulator PID925262 at title.
Normal deterministic menus reached Titan orbit and requested the strike. No
checkpoint success is inferred from these unit tests or launch steps.

P's full seven-hop approach passed in124.8seconds and real Ghost deployment
started1a with populated Fallen squads. The first attempted fall command lacked
an expected position and was rejected before writing. A subsequent physics read
raced compaction; a fresh read passed, then one guarded Z-100 write caused an
actual death. Its post-write playable-camera check correctly failed as the
player died; that write was not repeated.

The client entered a black reload screen, but00:53:39.681 UTC the primary
rejected Extra4 while the planner was at step4 waiting for fresh player C06.
The earlier Extra3/Load2 acknowledgment had already been acknowledged. Repeated
Mothyards-peer errors on replacement streams are downstream reconnect symptoms.
The new global initial records are present, but no fresh player C06 arrived.
P is another failed checkpoint, not a recovery success. Stopped owned emulator
925262 and its exact trace follower931090. Started Q with the same00ad3cf build
(server939074, emulator939085) to investigate later strike encounters without
an intentional wipe while checkpoint research continues independently.

Q character-selection OCR timed out even though the Titan card was visibly
present. After the script exited, a bounded right/up stick move selected the
card; Cross logged in and the orbit checkpoint passed. This was menu control
only, not a character/server-state change. The seven-hop approach passed in
124.0seconds; real deployment started1a with positive squad counts. Bounded
health/super helpers945542/945543 were started for600seconds each. Q continues
using00ad3cf to exercise later combat without an intentional wipe.

Static inspection identified the separate sensed reset branch omitted from P's
player reset. Integrated218404e with full neutral520-bit player records and the
early-Extra4 buffer/wire ordering correction. Full BAP tests passed19.785seconds;
Linux build passed. That binary is staged remotely as`d1-v2-server.next` for the
next trial, not installed into the running Q server. No checkpoint success is
yet claimed for it.

Q combat reached layer3/stage3b with50kills,2precision,4primary,0deaths.
Actual camera-guided rifle fire killed the last Wizard after a normal right
sidestep from the console cleared the tank obstruction. Earlier fixed sweeps
missed mobile/occluded enemies; route completion alone is not encounter success.
Q7 also qualified guarded landings at J5/J6 west-floor poses. The measured
north spawn pose(42.6673,-89.9182,4.0742) was reached by controller walking and
three actual supers cleared the remaining second-layer squad; it has not yet
been qualified as a replay landing.

The third super-helper run stopped on a transient player-reference recheck
race. Integrated6416414: one strict read-only re-resolution must retain the
same full owner and player table, then the existing bounded loop revalidates
process/UUID/schema/camera. No write retry or owner adoption.45 focused helper
tests passed. Q currently uses the older already-running q4 helpers; the new
helper is not installed into their running processes. Q9/Q10 route pre-alignment
failed under enemy flinch; both stopped before relocation. A fresh screenshot
showed the player alive, full health and super charged. Continuing with view
preservation avoids needless camera alignment while retaining relocation guards.

Q completed all three Refinery layers via real combat:82kills,4precision,
9primary,0deaths; persisted phase became reach_blast. Q11 cleared3b;
Q12/Q13 plus three targeted Shank rifle kills cleared3c; two actual supers
cleared3d; Q17 sweep and aimed Vandal/Dreg kills cleared required squad44 in3e.
One non-gating supporting enemy remained. Q15 stopped after only pre-write
posture/movement rejections; Q16 then successfully qualified the north spawn
landing in26.75seconds. The supplemental route records the three individually
qualified west/north poses. Q9/Q10/Q14/Q15 failures are not successful replays.
Renewed helpers as976795/976796 (q5,600seconds), installing6416414 first.
Lair guard-entry checkpoint reconstruction c9422db/f96b207 is integrated and
focused checkpoint tests passed2.833seconds; it is not yet the Q runtime.

Full BAP suite with Lair checkpoint wiring passed19.938seconds; Linux build
passed. Staging f96b207 for the subsequent recovery trial, leaving active Q
unchanged. No live checkpoint success is inferred from these tests.

Q full ten-hop Refinery exit passed153.99seconds. Subsequent real controller
movement crossed the phase03 trigger and reached the outdoor courtyard; stored
walkerApproachEpoch became1. At this point the mission still reports
reach_blast/refinery; no Walker/admission claim yet. The compact persisted
clear state is `devils-lair-20260918-evidence/refinery-q-clear.json`.
Persistent Luna thread resumes in luna-q-blast to explore the safe courtyard
path while the actual pre-admission packets are audited. Helpers985938/985939
(q6) run bounded600seconds. Next binary f96b207 SHA256
220f65705bb4d81dffb0fac78ba2228e2d87bdfe41a41c75651139856daea9fa
is staged remotely and verified; the duplicate local generated binary was
removed to recover57MiB.

Q transitioned successfully at the wire level: phase4/map2 projection8116
matches native8735, C15commits16/f70c9918 at8278, purge8284 and local scene8287.
The arena was empty and no634863c2 C06 arrived, so strict readiness correctly
withheld Walker activation. Native8770 includes two new map-local dependencies
never sent in Q: phase04 door22 and trigger48. The local-only snapshot filter
removed both. This is the next evidence-backed initialization fix, not evidence
for weakening the local-squad arrival condition (native8790 reports squads
before Walker activation8813).

Luna exploration stopped at66.45,-225.30,10.37 after confirming the empty yard;
no enemies, boss or mission-complete claim. Stopped owned Q emulator939085 and
trace follower939254. Booted R emulator991098 to title while building the next
server. Q's failed Walker entry and clear Refinery evidence remain preserved.

Integrated Blast dependency helper86f0a30 and wiring151ff40. Focused Blast/
checkpoint tests passed2.692seconds; full BAP suite passed19.635seconds and
Linux build passed. R server992686 now runs this implementation; emulator991098
was already at title. Started fresh trace mirror and deterministic menu flow.
Removed370,300,480bytes of old task-owned BAP build-cache archives only (older
than15minutes, recorded in ignored obsolete-bap-cache-cleanup-q.json) to allow
serial linking; sources and evidence were preserved.

R approach passed124.83seconds and real Ghost deployment started1a. One guarded
Z-100 relocation caused an actual fall/death. Its post-write camera check failed
as expected when gameplay ended; the write was not repeated. The server counted
one death and held interrupted=true/epoch1. The30-poll recovery watch
last observed123.4seconds after its start and failed on Restarting From Last
Checkpoint, without a protocol error.

Read-only `rpcs3_sensor_catalog.py` measured170resolved/144unresolved resources:
all43loaded3c3ec728 scenario sensors and38c65adeef sensors remainedinitial_pending;
common4786c0e0 timer17:2 also pending despite being sent. Other20common resources
and68Refinery resources had initial_pending=false/update_pending=true. This
confirms a remaining initialization barrier, not proof that a fresh player
core should be accepted without readiness. Compact evidence:
`devils-lair-20260918-evidence/refinery-r-pending.json`. The broader roster and
timer reset-bit semantics are being compared with native9799/9839.

R emulator991098 stopped after preserving pending-sensor evidence. S emulator1006141
booted to title while the complete checkpoint roster fix is prepared. Reclaimed
200,952,654bytes from six obsolete task-owned BAP Go cache archives; exact list
is ignored obsolete-bap-cache-cleanup-s.json.

Complete checkpoint roster integrated467c36f/938e55e. Full BAP suite passed20.089s;
Linux build passed. S server1009502 runs SHA256
48c5e72fa8ed1cbc97681cdd8a8add8ac472be9ab5a136b9d44dad920ab54146.
The neutral checkpoint-globals fixture was deployed and its hash verified too.
R trace follower992781 stopped before rotation; S uses its own live-s mirror.
S emulator1006141 reached title and deterministic selection began.

Static Walker re-audit found no additional initial-spawn blocker afterdoor22/
trigger48. All seven passenger/dropship/tank report gates agree withnative
8817..9051 and responses through9054. Tankstate4 appears onlyat9211/seq26,
68.5seconds afteractivation8813; do not expect immediate ready witness.
Native9772 clear2 followsplayerdeath9769 and is teardown, not victory. Later
cleanup/support rows9042/9192/9278/9515 remain omitted, not initial prerequisites.

S approach passed124.270s. One guardedfall atconsole(owner486245110) caused
oneactualdeath. Full179-recordreset didnotrecover duringboundedwatch. However
readonlycatalog nowshows all43scenario/38sequence/68Refinery resources and20
common sensors initial_pending=false/update_pending=true. Onlycommon17:2timer
remainsinitial_pending, isolating the blocker. See refinery-s-pending.json.
Wire1004/1026 contain thetimer228bits, identical toentry740. Investigation
identified an extra scoreboard trailer bit immediately beforethatlastrecord;
schema/nativeconsumer validation is inprogress.

Shared scoreboard framing fixfdd2ff8 passed fullBAP20.184s and Linuxbuild.
S emulator1006141 andtracefollower1009516 stopped; T emulator1018693/server1020400
now run freshtrial with deterministic selection. The fix removes onebit which
native808008d0 doesnotconsume, allowing thefollowing timerrecord tobe read.
Reclaimed235,331,538bytes of7obsolete taskcachearchives (cleanup-t.json).
