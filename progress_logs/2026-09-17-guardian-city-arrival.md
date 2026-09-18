# Guardian mission → City arrival → Tower

The previous full mission run R completed combat, the departure movie, results
and Arcadia delivery. Its next selection was the separate City arrival activity
1856964953 (runtime162), which had no adapter. This work targets that missing
handoff, using `captures/ps3/analysis/guardian-intro/reassembled-city-arrival.jsonl`.

The reference's two movie sensors are **2fe7dbe6 family6 indices0 and1**. The
previous note calling the second movie2 was incorrect (its biased wire index is
32769). Cinematic bubbles are25 and26, both using EmptyDefinitionHash.

An isolated diagnostic launch uses a copy of R's post-delivery DB. A fresh login
lands that character in orbit, so a temporary server-only selector override
routes the first chosen activity to City arrival. This is diagnostic evidence;
it does not prove the automatic Continue path. No client gameplay patch is used.
The baseline executable provenance is
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
RPCS3 is the custom remote build in container `d1-tower-pair-2-20260913` on
`a7950x`, through `tools/rpcs3ctl.py`. The temporary config uses SPU Interpreter
(fast), PPU LLVM, and private-server DNS routing. Original configs are backed up.

## Preparation clock corruption

The native City prep row3541 has variable-length selected-character field8.
Schema decoding places clock values in field9 children2/3 (biased32-bit ticks)
and4 (64-bit Unix seconds), and field14 child0 (64-bit Unix seconds). The old
Venus helper wrote20/32-bit tick values at fixed offsets376/396. In this row
those writes overwrite presence bits and make the subsequent character-state
projection fail. Both Unix values actually represent the same seconds value;
the older description of a doubled Unix clock comes from reading a shifted
32-bit slice. The new prep rewrite traverses the exported schemas and preserves
all other fields. The separate compact late-Venus clock codec is unchanged.

## Initial checks

A Go lifecycle test feeds the entire native City selected-account exchange into
the handler, including live character admission, both movies, history41 at the
second load-goal-ready cue, and unload. It passes. History40 remains the combat
completion; history41 is persisted separately with an idempotent activity receipt.

Remote trial C reached cinematic0 and rendered the Traveler/City movie. Its C12
started2120 report matched2fe7dbe6:6:0. RPCS3 then exited with an RSX-thread SIGSEGV;
there was no prior server protocol failure. The kernel reported the graphics
thread crash, not an OOM. Trial D retries with normal Triangle/Circle skip inputs.
This section is not yet an end-to-end success claim.

### Scene admission and fly-in follow-up

- Trial D showed that the City common sensor contains admission controls:
  replacing its entire payload with the generic mission scoreboard stalls
  admission. Preserve those controls; this City template has empty statistics
  and reward vectors, not captured earned counters.
- Trial E exposed split C15 updates on a warm RPCS3 load. `Current=-1` and
  `OtherFlags=1` arrived separately, whereas the hardware reference combined
  them. The first scene's unassignment acknowledgement now accepts the latter
  independently, after its snapshot. Both orderings have lifecycle tests.
- Trial F completed movie0 through normal controller skip, loaded scene26,
  and persisted history41 at load-goal readiness. It then stayed at a black
  loading screen: the movie1 start is a separate S05 after C24 frame3688, not
  part of the frame3680 ready response burst. Added an explicit second-start
  phase gated on that acknowledgement, with a test checking the actual movie1
  start record. This is distinct from the earlier RSX crash.
- The isolated trials use a temporary first-launch override to avoid replaying
  combat for each protocol iteration. They do not establish an automatic
  post-mission handoff. The override must be removed for the complete trial
  and from the final implementation.

- G completed both City movies and selected Tower automatically, but its
  Tower C25 report did not match the old captured-player byte fingerprint.
  The solo bootstrap silently discarded it and never sent preparation rows.
  The first two Tower reports now follow the authenticated account's explicit
  Director selection and known1311-byte report extent, independently of opaque
  player/content values. Other activities, accounts and truncated reports are
  excluded in tests. Shared-Tower hosts also pass through this bootstrap.
- H removed the diagnostic override and used `-shared-tower`. A short Circle
  press failed to skip the reveal movie; RPCS3 again suffered an RSX-thread
  SIGSEGV about24seconds after movie0 started. This is an emulator failure,
  distinct from the successful skipped G movie lifecycle. The checker now
  holds Triangle and checks retirement before trying the cinematic Circle
  dismiss control. No client executable changes were made.
- I exposed the complementary batching case: Current26/state0 and goal3 arrived
  together (frame235), whereas hardware sends them in separate C15 messages.
  The handler now processes both semantic transitions, current before goal.
  The lifecycle test coalesces those native updates and removes the separate
  goal request; it also splits the earlier unassignment update. J starts from
  a fresh guardian-intro database, without the diagnostic override, using the
  complete mission runner and the deployment's shared-Tower setting.

### Fresh full run J

J passed the24-hop first-weapon route uninterrupted (370.5seconds), including
actual pickup and a controller fire/ammunition check. The old grant-verification
helper falsely rejected its generated weapon instance because it searched for
the captured key60000019d4579372. Updated the helper to resolve the isolated DB's
owned/equipped rifle and character keys and keep item IDs distinct from wire
keys. J's actual pickup frame1306 is followed by weapon publication1308; the
persistent primary and live route ammunition check agree. The helper's existing
capture tests and a new non-key item-ID regression pass. This is a tool correction,
not a server inventory change.

Deployment note: the runtime fixture builder discovers the new City source
literal automatically, but existing VM fixture mounts must be refreshed with
`tools/build_runtime_fixtures.py` when deploying this change. Publishing only a
new image does not add `reassembled-city-arrival.jsonl` to an old mounted bundle.
This task does not deploy to the public VM.

J stopped at the Divide flyover when RPCS3's RSX thread overflowed its stack,
not on a server disconnect. Investigation found an operator/build-selection
mistake: `/run/live-inventory-20260916/rpcs3` predates the full surface-cycle fix.
The earlier successful L/R work actually used
`/run/guardian-full-20260916/cycle-l/rpcs3`. Both report the same version string,
so that string alone does not establish emulator patch provenance.

- Older binary SHA256:37e4ecd361112e761253b596c7f8dd6430cd2669f66911a1ad9ac982c528e9ce
- Corrected L binary SHA256:be149eae651d4452aded249d8ae6616685a533536fd37be1ffb90e134b6e733a
- Required tracked fix:`patches/rpcs3/d1-surface-split-dependency-cycle.patch`

K restarts with the corrected existing binary and another fresh DB, keeping the
same game executable and server code. City movies will initially play without
skip inputs, to check whether the earlier reveal crashes share that cause.
No new emulator or game patch was introduced by this task. J verified the
24-hop pickup/fire route and subsequent travel only up to the exterior flyover;
it is not a complete-mission result.

K passed the24-hop rifle route (370.9seconds). Its travel runner stopped at
`garage_north_exit` after the posture pre-write guard remained unsettled for
its bounded retry window. On inspection after cleanup the player was dead to
a Vandal; bounded vitality assistance is not invulnerability. The emulator and
activity remained connected. Respawned with the normal Square control and
resumed the same mission at `garage_north_exit`, re-resolving the new player
component before assistance. No mission completion flags or activity selections
were forced. This means K is a guarded-resume trial, not an uninterrupted route.

K required another normal respawn after the garage/tunnel resume. A start
attempt during the respawn camera correctly failed the vitality guard. The
next attempt crossed24→96, then stopped because the relocation receipt could
not be retrieved. A read-only inspection found the actor alive in the fan tube;
no unverified relocation was retried automatically. The vitality helper then
found two matching components after the bubble load and refused writes/restore.
Continued from the measured `fan_right_door` checkpoint without enabling further
health assistance. These harness interruptions are recorded separately from
the server arrival verification.

The same K mission reached Dock13 after the guarded resumes. Luna fast/low
ran one continuous17-observation combat session, then handed control back
because aiming stalled against cover. Paused only the local orchestration
process while supervising bounded camera aiming and ordinary L1/R1 firing,
with Square reloads. No target vitality, encounter flags or ammo were written.
All five final encounter groups cleared and ship movie29 started at frame8489.
Resumed the orchestrator to observe its normal movie retirement, results,
Continue and automatic City/Tower sequence. This is supervised combat evidence,
not an unattended Luna success.

K's departure retired at8612; the results screenshot correctly showed8kills,
2precision kills and2deaths plus Arcadia. The arrival checker sent Triangle
but did not observe City selection. Further normal menu/control diagnostics
included R1, Cross, Circle, a bounded Triangle hold, and a cursor-click attempt.
The cursor helper exceeded its local timeout, so this is not a clean isolated
Continue trial. At9240 the client requested summary00cd and unloaded the
mission;0068 delivered the pending ship and discovery610. It then went to
orbit with history41 still1 rather than selecting City. Reconnecting the same
completed DB also entered orbit. Do not report K as automatic-arrival success.
L is a new clean full trial with only the results checker's intended Continue
input. The checker now retries that input while the same results UI is visible,
instead of treating its first attempt as proof that the UI accepted it.

K orbit/reconnect screenshots retained first-visit Armsday/Eververse notices
that were not acknowledged before stopping that client. Whether they delayed
an automatic launch was not tested in K; the earlier orbit observation alone
must not be interpreted as a proven reconnect-state cause. The checker now
records each Continue attempt and acknowledges only recognized first-visit
notices with their visible OK prompt. L keeps those inputs separate from the
results page and does not send cancel/back there.

The runtime fixture builder was exercised:15files/32,670,975bytes, including
the210,603-byte filtered City source (SHA256
1fee21a6a305c3d61582c9550afb977bb656fe3abac42509faeb148d822897e4).
The Python arrival/weapon tests and compile checks still pass after the harness
logging/retry changes.

L repeated the full fresh-character route with the corrected cycle-l emulator.
The24-hop rifle route passed in370.19seconds. Two guarded travel stops
(`divide_western_yard`, then `dock_eastern_platform`) required ordinary Square
respawns after cleanup restored baseline vitality while enemies were active.
The final resume omitted wrapper health cleanup and used a separate bounded
helper. That helper refused further writes when the Dock load exposed two
matching components; no uniqueness guard was weakened. The remaining25hops
passed in403.73seconds.

Luna fast/low made8observations in one continuous session, then stopped on
supervisor request. Bounded player-camera aiming and ordinary rifle fire/reloads
cleared the remaining enemies. The final group11 clear produced ship movie29
started at frame6974, with9kills,2precision kills and2deaths persisted. Only
the local parent orchestrator was paused during assistance; emulator/server
continued running. No enemy health, ammo, mission flags or selectors were
written. The parent resumed on actual movie start.

L isolated the Continue problem: repeated0.5s Triangle presses did nothing.
A bounded cursor attempt exhausted12steps; normal stick positioning plus Cross
also did not leave results. Holding Triangle for4seconds (the established
mission-results helper's duration) immediately delivered the ship and selected
City, with no Back/Cancel or explicit activity selection. K's3second hold was
insufficient. The arrival helper now uses4seconds. The native City setup and
first-requested phases followed immediately at15:02PDT. This was a harness
input-duration bug, not evidence that City selection requires a server override.

M restarted L's unchanged completed DB with the natural-retirement fix.
After selecting the Titan and acknowledging the visible Armsday and Eververse
notices with Cross, the character remained in orbit. No automatic City resume
was observed. The arrival checker now uses Cross for those exact notices,
matching their visible OK control; the earlier Circle assumption was wrong.
N therefore repeats the actual completion chain from the existing Q pre-gameplay
DB backup: no primary weapon, no activity awards, guardian_intro=true, history
uncompleted. This avoids manufacturing a cinematic selector for the final proof.

N setup exposed the same hold-duration issue in the older intro helper: its
repeated0.12s Circle inputs left the skip prompt visible. Paused only that
input helper, held Circle4s, then resumed it. The client advanced into gameplay
normally. The checked-in helper now holds Circle4s for its two cinematic skip
sites; setup dialog acknowledgements retain their short press. No gameplay
inputs are sent once its playable-actor check succeeds.

N reached rifle_fire in370.39seconds but its ammo OCR failed: one digit was
rendered as a solid missing-glyph rectangle. The preserved screenshot shows
the held Khvostov and ammo HUD; independent wire/DB validation found the pickup
incident1230, grant/equip publications1232 and unique equipped primary. This
is not an OCR-route pass. Resumed the same mission at south_corridor with
guarded vitality assistance. Actual subsequent combat remains the usability
check rather than relaxing the OCR assertion.

N's remaining route stopped at dock_dark_turn after757.36seconds with an
unverified relocation receipt: the owned root changed but camera/head stayed
at the prior position. Ordinary backward/look inputs changed neither image
nor camera. PINE remained running, but frame/FPS overlay were frozen. Read-only
host GDB snapshots showed RSX yielding and SPU LLVM execution; no game-memory
or instruction edits were made to recover it. The process was stopped.

The effective startup log exposed an earlier operator/configuration error:
`Interpreter (fast)` is not a valid SPU decoder enum in this custom build; it
fell back to `Recompiler (LLVM)`. Thus earlier claims that these trials were
running the SPU interpreter were wrong. `Interpreter (dynamic)` is the actual
supported value, verified against system_config_types.cpp. The temporary remote
config also had YAML-converted scalar formatting; original Aspect ratio and
Console PSID lines were restored from the pre-run backup without copying them
into tracked evidence. No committed RPCS3 config changed.

O restarts from the same pre-gameplay Q backup with the unchanged server-natural
binary and cycle-l emulator. Its effective startup log confirms SPU Decoder:
Interpreter(dynamic), without the invalid-enum warning. This configuration
change is a diagnostic workaround, not proof that LLVM caused N's freeze.

O's first route stopped at breach_boundary after170.36seconds: its4second
forward input moved only8.7m at about15FPS and had not crossed the physical
boundary. The preload advanced through requested/prepared/loading. Another
ordinary4second forward input produced wall snapshot/ownership and verified
Current24 at position[363.4282,-795.6700,13.0511]. Resumed at breach_contact
within the same instance. This was a timed movement limitation; no server
transition or relocation guard was changed.

O resumed at breach_contact and passed the first-weapon route in213.53seconds,
including the ammo OCR after firing. The later fallen_corridor timed walk
missed trigger110; an additional normal left strafe for3seconds produced the
actual C12trigger. The replay wrapper now accepts an explicit movement-time
scale;1.5 lengthens left-stick inputs and splits them into bounded pulses,
without changing expected signals, coordinates, headings or button actions.
Whole-catalog validation rejects scales needing more than4actions per hop.

O-resume2 stopped at vandal_north_corridor on the strict heading check:
final error0.1776radians exceeded0.1 after its4second deadline. The health
helper restored limits, and the character subsequently died. Normal Square
respawn and O-resume3 restarted that checkpoint. No heading or relocation
guard was relaxed. This remains one continuous mission/server instance with
assisted travel resumes, not an uninterrupted route-runner success.

O-resume3/4 subsequently stopped on posture and physics-owner guards; both
were inspected read-only before continuing the same mission. O-resume5 reached
the garage exit but its scaled3second walk ended atx417.61, before trigger107.
The character died after assistance restored baseline limits. O-resume6 was
started before the normal respawn had settled and its vitality guard refused
to start. O-resume7 waited for the new actor, then used a4second base westward
walk (6seconds at scale1.5); trigger107 passed and the route advanced to the
Breach exit. The longer bounded input is recorded in guardian_complete.json.

O-resume7 crossed into Current96, then the bounded vitality refresher rejected
two matching components1614270368 and1616053408. Restoration also uses the
same uniqueness guard; no ambiguous component was written. O-resume8 continued
without a refresher and stopped short of the Divide objective tunnel trigger.
An additional normal4second forward input produced992bb471:29:38. O-resume9
resumed at divide_tunnel_exit and confirmed the Ketch arrival trigger.

O-resume9 stopped on a posture-settle guard at dock_inner_partition. A fresh
actor read matched its body and head; O-resume10 then passed the remaining
20-checkpoint route in362.02seconds, including Current104. Luna used one
continuous low/fast conversation for10observations, killed one Fallen, and
stopped on an explicit supervised handoff. The parent orchestration process
was paused while the emulator/server continued; measured camera aim and normal
fire/reload inputs handled the remaining combat. No NPC health/ammo/state writes.

Important route correction: dock_lower_ship_landing's slow5.25second walk
ended at[90.200012,-544.846008,5.068436], short of sensor062dd95d:29:16. Visible
Rahn/enemies did not imply the boss-entry trigger had fired; mission phase was
still loading and groups11/12 were inactive. Replaying a normal southwest walk
from that measured position produced the actual trigger and dock_combat phase.
The checked-in checkpoint now uses that position and asserts trigger16.
Additional measured returns to dock_control_room and ship_south_cover cleared
ambient Dregs and obtained a clear firing line. A group-clear report was at
first misattributed to Rahn; later individual visual/kill evidence corrected
that assumption. The final results, not per-target guesses, are authoritative.

O eventually recorded12kills,1precision and2deaths, all groups8..12 cleared,
phase ship. Its real departure movie started at frame8860. The higher kill
count than L includes three ambient Dregs from the upper room. Runtime stayed
continuous with no activity override or completion-bit manipulation.

O continued with one4second Triangle hold and selected City automatically.
Both movies naturally started/retired (0:9147/9194;1:9247/9311), and unload
responses followed. The client then showed Weasel, before Tower selection.
Main request frame9315 was the third00cd summary in that connection. Native
City frame3729 returns a36byte typed summary; O instead got a9byte bare
completion at9316 because only ordinals1/2 had fixture mappings. This is a
separate defect from cinematic retirement. Repeated summaries now retain the
typed response, with the existing send-time clock projection; a regression test
covers ordinals1/2/3/20. No runtime diagnostic hook is needed for this fix.

P starts again from the untouched pre-gameplay Q DB with server-summary and
the same cycle-l emulator, SPU Interpreter(dynamic). The first emulator launch
omitted the container's QT_QPA_PLATFORM_PLUGIN_PATH and exited before boot;
restarting with /usr/plugins/platforms and a65536KB stack succeeded. The setup
helper's first90second title wait expired during that restart, so it was rerun
only after PINE confirmed Destiny. P uses an explicitly supplied abbreviated
route through measured checkpoints; this is handoff regression coverage, not
a claim of replaying every87checkpoint in the original route.

P's initial first-person read failure was subsequently diagnosed as missing
rpcs3ctl PID ownership registration, not a spawn-settle defect. The manually
started container process416214 was verified to resolve to the cycle-l binary
and then registered via rpcs3ctl.write_pid. P-resume2 entered the route normally.
No memory ownership check was weakened. The amended entrance walking pulses
crossed the first bubble boundary without a manual retry.

P continued through the abbreviated measured route. Slow-emulation walking
needed extra normal4second pulses at divide_boundary, divide_central_trigger
and dock_loading_boundary; guarded resumes retained the same mission instance.
A uniquely identified player component received bounded100x vitality assistance
before the Divide. No ambiguous owner was written. P-resume5 completed the
seven remaining Dock13 checkpoints in108.78seconds, including the revised
boss-entry sensor16 assertion, then reached ship_south_cover.

Luna low used one continuous conversation for three visual observations and
short normal fire inputs, then stopped for supervised aiming as instructed.
The orchestration parent was paused while the emulator/server kept running.
Measured player-camera aim, normal fire/reload and one ordinary rightward
strafe cleared the final room. Target removal stopped the aim helper on the
Shank deaths; kill counters and group state verified the result independently.
P recorded9kills,3precision,0deaths and all groups8..12 cleared. Departure movie
started at frame4143/time1789691542.57961. No NPC vitality, ammunition, mission
flags or activity selectors were written. This is an assisted continuous
mission with route resumes, not an unattended87-checkpoint replay.

## P: automatic Tower arrival verified

Departure retired at4268. The results screen showed9kills,3precision,0deaths
and Arcadia. One normal4second Triangle Continue hold selected City at4319.
No activity override or manual Director action was used. Movie0 started/retired
at4417/4464 and movie1 at4517/4581, with no skip inputs or1393 event. The third
summary request4585 received the corrected36byte typed response4586. The client
selected Tower automatically at4602, reported Current24 at4679, and remained
connected for over90seconds without an activity Leave. The checker confirmed
an owned Tower player actor and visible playable scene.

A subsequent normal4second forward-stick input moved the player7.106metres,
from[-0.439083,-42.503777,-1.365134] to[-0.271800,-35.399342,-1.298545]. The first
post-movement physics-component read rejected transient state; a later plain
actor read succeeded, and screenshots independently show the movement. No
Tower memory was written. DB checks confirm exactly one equipped Arcadia,
history40/41/610 all3, guardian_intro=false, separate mission-complete and
city-arrival receipts, and zero pending rewards.

Durable evidence is under
`captures/rpcs3/analysis/20260917-guardian-city-arrival/`: p-completion-proof.json,
p-results.png, p-tower-moving.png, and the exact abbreviated p-handoff-route.json.
The summary-third-request.json now includes both O's malformed response and P's
corrected live response. Large traces and temporary DBs remain ignored.

Validation: full `go test -p1 ./...`, staticcheck, focused City/natural-retirement,
clock-schema and repeated-summary regression tests passed. Python arrival and
weapon tests passed; changed Python tools compile and git diff --check is clean.

Cleanup: stopped only the owned RPCS3 process416214 and private test server86277.
Restored and byte-compared both remote config.yml and rpcn.yml against the
pre-trial backups. The test player component retired with the mission; no stale
vitality address was written during cleanup. No production deployment changed.
