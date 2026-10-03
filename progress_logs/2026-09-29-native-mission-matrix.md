# September 29: generated native mission matrix

This continues historical behavior validation after the accepted decoder and
full-lifetime-reset checkpoint. Required baseline: Guardian through City and
automatic Tower; Restoration, Dark Within and Warmind through results/Continue;
full Devils' Lair including both Sepiks reinforcement rounds; a short shared
Tower lifecycle check for the common idle publisher. Gameplay acceptance does
not replace the remaining converted-response/window/framing comparisons.

## Guardian trial setup

Owned a3950x base: /home/nickgregory/d1-generated-acceptance-20260926.
Trial: native-guardian-20260929, server DB server/native-guardian-20260929.sqlite,
trace server/native-guardian-20260929-traces. Existing stopped owned server and
client2 containers are reused with a fresh DB copied from the untouched actual
created-character backup. Source DB SHA256:
0e9dc0af1c3217b29733c22a2d2847d93dcefda956c38d13ec8596fd915dd99d.
Character2000000010f35fc8 is the level1 female Awoken Titan/Striker, RPCN
RPCS3_zW1vui6EYA, no weapons or earned progress. Read-only profile preflight
passed. Original binary, start script, client config/launch and tools are saved
under the trial's baseline directory before mutation.

Source manifest5316554d646c2db5c4b14f8802a62cb91852eec7bc271e6b88cfb98496f58e78;
candidate binary02a3085622bc94048b7abbfdb6bba61a9cbaa4a192cf314cd6eda2554442d3b2.
Runtime custom RPCS3 hashbe149eae651d4452aded249d8ae6616685a533536fd37be1ffb90e134b6e733a;
both PPU and SPU LLVM are confirmed in the effective runtime log. Client ELF
81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c;
manifest progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json.
No force or diagnostic marker patch is added.

The saved P43-hop route
captures/rpcs3/analysis/20260917-guardian-city-arrival/p-handoff-route.json
covers genuine exterior/Breach/Ghost/weapon pickup, Divide, and Dock travel.
Actual combat, sensed objective progression and final persistent state must be
checked separately. The current rpcs3_guardian_complete helper drives menus and
guarded measured travel, then one continuous Luna low visual combat session.
Planned assistance is bounded100x player vitality after rifle pickup, as in the
historical acceptance; no NPC vitality, mission counters or sensors are written.
City movies are to retire naturally without skip inputs.

Setup only: restarted server initially lacked its owned STUN aliases, then the
historical runner's ip command was unavailable. Existing local Alpine images
were ARM64 and not usable as a networking helper; no binfmt change was attempted.
Host nsenter into the owned server network namespace restored172.29.26.11/.12.
The owned client had stale Xvfb99 lock/socket files; after confirming no Xvfb
process, only those two paths were removed and its virtual display restarted.
One actual emulator boot followed, naturally compiling LLVM before title input.
These provisioning attempts are not repeated gameplay launches.

The first normal setup helper reached live PINE running and the welcome dialog.
Further measured outcomes and teardown will be appended below.

## First launch: empty delivery receipt blocks encounter-loaded

The setup helper first stopped at character selection because plain Python
lacked Pillow. It resumed with uv in the same running emulator, selected the
fresh Guardian and rendered the opening movie and resurrection camera5. No
route movement, vitality assistance or combat had started. The helper sends
ordinary4-second Circle holds for intro skip; its repeated-hold timestamps were
not recorded, so no exact input-timing reconstruction is claimed.

Activity frame392 at1790710879.256 reported C12 event2665 for
ecf574b5:29:31 (encounter-loaded), then all activity replies and idle statuses
stopped while main replies continued. Main frame403 at1790710899.455 requested
01f9 and returned to character selection. The helper was stopped without
another selection. No error overlay was preserved; the server stack establishes
the actual serving defect independently of that missing client error label.

SIGQUIT of the owned Go server found goroutine690 waiting in
sendFrozenStoryBatch:209, writer710 idle in its receive loop, and idle timer1081
waiting for the held activity mutex. guardianEffectCommands("encounter-loaded")
intentionally returns nil,nil. The new Guardian delivery plan created an empty
batch; enqueueBatchLocked returns nil without queueing empty work, so no writer
could ever signal the pending receipt. The shared lifetime reset bit was not
implicated. Durable function/source excerpt:
captures/ps3/analysis/peer-parity-20260929/guardian-empty-stack.txt.

The correction omits empty Guardian batches while preserving finish/latch
bookkeeping. An already-satisfied deferred initial snapshot demand also clears
without inventing a write receipt. The shared frozen sender rejects accidental
empty batches promptly. Other constructors were reviewed: authored story
stages contain records, recovery emits a mandatory baseline row, and valid
Guardian ship continuation emits owned state. Nonempty baseline/write receipt
requirements are unchanged.

The new normal behavioral test invokes actual encounter-loaded, then a real
outside effect through the writer, and independent idle expiry. It includes an
already-satisfied initial demand. Before the fix it fails with the expected
context deadline (0.402s); the candidate passes affected race5.319s, full
BAP17.349s, pinned staticcheck, and preserved actual results3windows plus
passenger2command records1.351s. Passenger complete windows remain0/2.
Candidate source1225 files:
a8d7cdfad96dc0e555eecb9c196bc0bf0f96f12f5d9f33d4124a32b0f73acd68.
All check/evidence hashes and precise scope:
captures/ps3/analysis/peer-parity-20260929/guardian-empty-delivery-proof.json.

Ignored remote native evidence includes first-attempt.jsonl, current-server-stack.log,
first-outcome.png, first-attempt.sqlite, RPCS3.log and cleanup-receipt.json.
Both owned containers stopped; baseline binary/start/client files and tools
were restored. This was one gameplay launch; a corrected-source trial follows
validation, rather than an unchanged relaunch.

## Trial B: playable startup restored; combat and automatic handoff remain open

Trial B used source manifest
`a8d7cdfad96dc0e555eecb9c196bc0bf0f96f12f5d9f33d4124a32b0f73acd68`
and binary `94b27525ae75b915e0c1a334d5f8f01b7d37b6cd5f51bdc0efe7549e1d6fff1f`,
with the same untouched pre-intro DB as A. Both decoders were LLVM on the custom
build and the same structural patch manifest. No new client patch was applied.

The empty-delivery fix crossed the former failure: initial cinematic `6:1`
retired at frame287, `6:2` at347; outside encounter-loaded2665 occurred383,
outside objective396, and C15 state0 at404. Playable outside Current112 and
controller movement followed. The saved P route completed all24 first-weapon
hops; screenshots show Khvostov25 rounds then24 after ordinary firing.

The original bounded walking durations needed two measured corrections, both
in the same game after the helper stopped and cleared input. At Divide boundary,
2seconds of ordinary forward input moved camera x363.9→358.4 and produced
Current96 (frame1944), with THE DIVIDE visible. At the central trigger,2seconds
of right strafe produced the actual `9243dffb:29:30` incident. A proposed1.5
movement scale failed preflight because a later hop exceeded four actions; no
scaled route ran and no guard was weakened. Guarded resumes began only at the
next verified milestone. Dock loading and the remaining ship-room route passed.

A single continuous Luna fast/low combat conversation performed ordinary
firing, melee and grenade inputs. At least one level1 Vandal was visibly alive
and attacking. Bounded100x player vitality assistance was used after the rifle,
with owner validation/write journals; no enemy health, counters or mission
sensors were edited. The helper stopped combat when the playable camera ceased
to exist: the screenshot showed the ship departure movie, not a death screen.
Movie started3898 and naturally retired4014. This is useful lifecycle evidence,
**not a full Guardian pass**: persisted state marked groups8–12 cleared but
counted only1kill/0precision/0deaths. The results UI agrees. Whether this is
missing combat statistics or premature group clearance needs the preceding
squad/actor/input history, not an invented minimum kill count. Divide travel
and trigger events alone do not prove all carrier/ground attackers appeared.

Continue was one ordinary4second Triangle hold at1790713122.266347. Main
request0068 at4061 and its resource/response4063–4064 followed. DB shows the
Arcadia ship `60c821d424f48586` equipped, no pending reward rows, completed
Guardian progression and award receipt. Nevertheless the client remained in
Orbit without visible ship or any City selection/movie/Tower request. A PINE
camera9 read was stale after the movie; the fresh Orbit screenshot corrected
that initial interpretation. No manual City selection or completed-DB reconnect
was used to claim automatic handoff.

A second concrete serving observation is440 C06-correlated full Breach refreshes
among442 full roster rows in the inspected prefix. They each carried249 records.
`destinationCoreSensorFeedback` accepts/retains feedback then calls the full
snapshot builder. Explicit short family40 lighting commands also exist, so the
dark room cannot be explained merely by absent lighting rows. Ordinary refresh
passes reset=false; repeated refresh does **not** establish blanket authority
reset or prove a lighting cause. Compare actual typed reset/command/argument
state and prior capture responses before changing it. Historical pre-removal
Guardian C06 used explicit effects and paced empty status, not this blanket
full-scene publication.

All owned controller/assist processes and emulator/server were stopped; original
binary/start/config/tools were restored with hash checks. Complete media, trace,
DB and runtime logs remain on the owned remote evidence root. Compact proof and
results/Orbit screenshots are in
`captures/rpcs3/analysis/20260929-native-guardian-b/`; proof SHA256
`2112aaf72a2a7489542728b2737abb23bfd2cfdaa868e91abfccf04d321ef6bf`.
Trace SHA256 `1b96b087da98f2086f5b10c280eebfbeac6f2b9daf1afe07b44a4ea09d330890`;
DB `9adbc7a907460c7d8a2bec7b7d392e8ad75a7a131705d896356a9b331b8ae3fd`.

Next: causal C06/full-refresh, earliest anomalous squad clearance and family40
comparison; then main0068/resource delivery and automatic City handoff. Repair
and statically verify these before another launch. The original pre-removal
encounter-loaded event selected four rows732/77–79 and733/80; later whole-window
work must account for them in shared startup. Only the *current typed command
list* is empty—the historical event was not a no-output event.
# Trial C staging: historical Q baseline

Following the bounded B diagnosis, trial C deliberately changes starting input
to the verified historical Q pre-gameplay DB. It does not claim that fresh B's
automatic City failure is fixed. Source remains the accepted sparse-feedback
manifest `4e458565b2da12d6d8d1c24480e52fc3568ba055072d8c04d5175294d84bccb7`;
binary `9c4d7eed3989546bae4e692a7c19b7488dbc4ead223e0e113e6584b0cc412eae`.
Q source DB SHA is
`58f203d6fe67f9365a38539adfc0436074154775d4af1ad1f8c3906260adbc9b`.
The disposable copy binds the existing trial RPCN identity to `local-account`;
all 37 other tables compare unchanged. Its pre-start SHA is
`3cda7cd0f1cfab0d920a5bdc380caa37a741487fed84fbc1cf9b45954467a4d8`.

Setup rejected an ambiguous identity lookup before boot; the corrected lookup
uses the prior admitted trial account. The stopped client container also had a
stale X99 display lock with no X server or emulator process. Removing only those
owned stale display files restored Xvfb. Neither setup failure exercised gameplay.
The custom RPCS3 and signed-manifest ELF hashes remain those recorded for B;
both decoders are LLVM and network redirection was verified. Trial C reached the
title screen and began deterministic setup. No runtime outcome is claimed yet.

The 43-hop P route retains its original guards and action bounds, adding B's
measured two-second ordinary forward correction at the Divide boundary and
two-second right strafe at the central trigger. One continuous Luna/low-effort
combat conversation follows; vitality assistance remains bounded and journaled.
Its steering explicitly avoids blind backward ledge movement. No NPC health,
completion counter, sensor or activity-selector writes are authorized by this
trial. Remote evidence root: a3950x
`/home/nickgregory/d1-generated-acceptance-20260926/native-guardian-c-20260929`;
local `.d1/runlogs/native-matrix-20260929/guardian-c`.


## Trial C: traversal through the ship-room entry

The first-weapon route passed. Matched C/P `lit_catwalk` and `rifle_pickup`
images show the same dark surfaces/highlights at those viewpoints; they do not
establish a lighting regression. The compact paired rifle images and hashes are
preserved in `captures/rpcs3/analysis/20260929-native-guardian-c/`.

One vitality refresh stopped on its ownership/layout guard during the Divide
transition. Its restore receipt succeeded; fresh read-only identity/physics
checks and Current96 then permitted same-session continuation at the next
`fan_right_door` hop. No failed guard was bypassed or boundary relocation
repeated. Later the route stopped at `dock_loading_boundary` because Current104
had not yet been reached (215.28 seconds was the total resumed route duration,
not a loading stall). At the measured wall-facing position, a right strafe on the left stick
for 0.6 seconds followed by forward for two seconds crossed the
boundary and displayed DOCK13. Same-session continuation began at `dock_loaded`;
its six remaining hops passed in 119.84 seconds. Vitality restore/reapply receipts
remain in the per-resume evidence. All controller inputs remained singular.

Divide carrier5 reported path2 at frame1924, passengers1→2 at1928→1961,
and path3 at1967; carrier11 independently reported path2 at1985,
passengers1→2 at1988→2022, and path3 at2028. Groups15/16 reported sensed
field7=3 at1996/1997. These are observed carrier/passenger lifecycle reports,
not a ground-combat or complete-mission claim. The arrival screenshot shows the
scene effect; direct ground-NPC visual evidence remains limited.

The helper reached ship-room cover with live HUD and an incoming-damage
indicator, then began the continuous Luna combat conversation. Outcome remains
pending at this checkpoint; neither travel completion nor an empty room counts
as mission completion.

## Trial C outcome: combat failure and separate handoff failure

C did not restore the full Guardian baseline. After prolonged ineffective aim,
a closer ordinary rifle burst produced one accepted owned precision kill at
frame3875. Group9 reported cleared at3878,6.7ms later. The next saved image
still shows a living Rahn with substantial health and attacking Shanks. The
client then reported explicit player death2184 at3901; groups8/10/11/12
reported cleared at3904/3905/3907/3908 (4.5ms through2.06s later). The
completion predicate accepted those cleanup reports and began ship departure.
There was no extra kill report for Rahn or the remaining enemies. Results
correctly display the observed1kill/1precision/1death, but this is not combat
success. The unchanged `guardian.js` active4→clear2 predicate also exists in
pre-removal69fe05b; the predicate flaw itself is preexisting unless upstream
lifecycle routing is shown to differ. Investigate valid death/respawn lifecycle
handling, not a historical kill-count threshold or an invented2185 meaning.

The departure movie naturally started at3971 and retired at4086 after85.01s.
One ordinary four-second Triangle Continue began at1790719166.745172. An
Eververse notice was dismissed with Cross. The client reached shipless Orbit
with Set Destination; no City selector, City movie or Tower admission appeared
before the bounded observation ended. Persisted ship delivery/equipment exists
and pending rewards are empty. Historical Q input therefore does not by itself
restore the handoff, but C's death/completion state differs from successful P;
this is not yet an isolated resource-regression proof. No manual City launch
was attempted.

The visual driver stopped on its playable-camera guard; vitality refresh also
stopped when the camera ceased being playable. Final guarded restoration was
refused because that actor was gone, so no stale pointer was written. Owned
RPCS3 PID182, controller, health helper, trace mirror and both trial containers
were stopped. Baseline binary/start/config/launch hashes were restored and
source tools restored. Bulk evidence remains under the C remote evidence root.
Trace SHA256 `3a8e04b9219ac6e04f64728f40a414e18a73097c0c896f8826222c98d8d58312`;
DB `f3c3ffe0df3942a2a5741c244d6a4455f3b0f80da9af5283a7a6ad1240932a44`.

Compact proof, three outcome images, lighting comparison, and91 ordered
request/response bodies with the service token omitted are in
`captures/rpcs3/analysis/20260929-native-guardian-c/`. Proof SHA256
`f360327716dd6007818b89e4d58e2e9bbcac65f5e5ffc90487f6a0e775922896`.
No further native trial is justified until static death-lifecycle and
P-versus-C main-resource/Continue comparisons identify the next boundary.
Full startup companions/staging, retained scene/dependency windows and full
framing audits remain open alongside the historical native mission matrix.
