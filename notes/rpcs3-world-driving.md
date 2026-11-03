# In-world Tower automation

Use `tools/rpcs3ctl.py` with the custom emulator. Complete title, character
selection, orbit, and Tower launch using the deterministic input flows before
starting an in-world driver. `tools/rpcs3_tower_setup.py` provides the calibrated
menu inputs with OCR checkpoints and a fresh in-world camera gate.
Remote Linux testing uses a dedicated Xvfb display
inside an owned GPU container; local Mac RPCS3 must remain headless.

For a dedicated Linux/Xvfb trial, pass `--full-screen` explicitly to screenshot,
cursor, and feedback-flow commands, including
`tools/rpcs3ctl.py flow <flow.yml> --output-dir <trial-directory> --full-screen`.
Without it, the screenshot stage can refuse unavailable window bounds after
earlier controller steps have already run. This is an invocation failure, not
evidence of a stalled emulator. Inspect the saved partial flow and current
screen, then continue from that state rather than replaying completed inputs.
Only use full-display capture on the trial's dedicated display.

On a3950x, the current shared base is
`/home/nickgregory/d1-shared-runtime/current-ps3-1.24`: bind `config-lower` to
`/config-lower` and `bin/rpcs3` to `/run/rpcs3`, both read-only. The
[recovery receipt](../captures/rpcs3/analysis/20261012-shared-runtime-deletion-recovery/receipt.json)
records the exact custom binary, full supported firmware/game copy and ownership
manifest. Owner profile/RPCN/upper, cache and mission database remain separate.
The shared base is license-free. Preserve the user's existing title-license
`exdata` in the private owner profile and verify its title identity before a
fresh boot; the [private recovery addendum](../captures/rpcs3/analysis/20261012-shared-runtime-deletion-recovery/private-license-recovery-addendum.json)
records only hashes and matching identity, with no license material.
RE exports resolve each declared package through the installed base `packages`
and update `a0000001/packages` subtrees, then use the original manifest/block/hash
verifier. Check both live and stopped container mounts and
tool dependencies before retiring shared assets; the old tower-pair experiment
root still supplied a running Moon client when it was deleted. New client
readiness and mission progress require separate native qualification.

Cloning a container's Config, HostConfig and mounts does not copy packages
installed in its writable layer. Before booting each new client, verify that
the Python interpreter used by its actual cursor, screenshot, route and flow
commands can import `PIL` and `yaml`; use the standard tooling environment.
For an NVIDIA donor, preserve its Docker `HostConfig.DeviceRequests` as well
as device nodes and environment variables. Device nodes alone do not reproduce
`--gpus all`; an incomplete clone can lose Vulkan support and fail while
falling back to OpenGL. Verify the intended renderer is available inside the
actual client container after its owned Xvfb/display is running and before
starting the game. A probe in a plain container without that display is not
equivalent to the working RPCS3 launch environment; NVML visibility alone also
does not establish graphics readiness.

In the root-user NVIDIA `95d8` container recipes, the driver also writes
`/root/.cache/nvidia/GLCache`. The RPCS3 profile and compiled-cache RAM mounts
did not cover this path: closed actor014 and Source1327 accumulated about
54 MB and 69 MB there in their Docker writable layers. Before creating a new
trial, inspect its actual per-process cache path and bind it to that trial's
owned RAM storage; retain a verified NAS copy when closing the trial. Preserve
the runtime settings and leave active containers unchanged. This observed path
does not establish another UID's cache path or AMD behavior. The
[growth inspection](../progress_logs/2026-10-26-visual-semantics/actors/squad-placement-visible005/upper-growth078.json)
and [closed-cache retention receipt](../progress_logs/2026-10-26-visual-semantics/actors/squad-placement-visible005/container-reclaim081.json)
record the exact scope.

The closed `actors/f4-immediate001` SSD `dev_hdd1` bootstrap duplicate was
archived and reclaimed after both successor owners verified independent RAM
copies of all17 files. Its old profile path is no longer a complete bootstrap
donor. Restore the exact members into a new owned profile from the
[retention map](../progress_logs/2026-10-26-visual-semantics/actors/squad-placement-visible005/reclaim106.json)
before reuse; the canonical game source and actual trial DB were retained.

The validated Linux launch recipe sets `ulimit -s 65536` in the **same shell**
that then runs `rpcs3ctl.py start`, stopping if setting the limit fails. A limit
set in an earlier `docker exec` preparation shell does not carry into a later
exec. Preserve the donor's actual launch recipe and verify the effective limit;
otherwise the custom emulator can terminate before any game UUID or traffic.

After streaming a server binary, verify its executable permission as well as its
hash, then check the owned server process and required listeners before starting
the native client. A matching hash does not establish launchability: a private
P3 trial preserved an exit 126 from a mode 0600 binary, then reached the roster
after chmod 0700, listener checks and one clean native restart; see its
[launch correction and bounded result](../progress_logs/2026-10-26-visual-semantics/identity/p3-fractional205/result284.json).

For the NVIDIA `game-view015` layout, boot the explicit
`USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf` path. Its `EBOOT.BIN` alias
resolves outside the logical HG game directory; RPCS3's HG argument-path code
uses a canonical-directory-length substring and can fail before the PPU UUID.
The same ELF bytes reached the expected PPU identity and Title through the
explicit path after three preserved pregame failures through the alias. The
[source and mounted-path finding](../progress_logs/2026-10-26-visual-semantics/infrastructure/environment-consumer-batch006/HG-boot-path-finding014.json)
records the exact build, paths and inference limits. Preserve this known-good
path; arbitrary filename padding is not a supported workaround. The earlier
stack and seccomp corrections did not independently resolve this failure.

A route can finish its guarded memory write before an optional image preview
fails on a missing dependency. Check its write journal and actual player state
instead of repeating the write. After a stopped-container restart, verify the
owned display process before removing a stale Xvfb lock; never remove another
trial's display files.

Clone SQLite trial state with `Connection.backup` and explicitly close both
connections before booting the clone. A Python connection context commits or
rolls back but does not close; copying only the main file can omit committed
WAL changes. Validate each derived DB against its private profile, account and
character keys, plus the held trial state. Equal file hashes alone do not prove
that the intended fixture edits reached the copies.

## Evidence and bounded trial recovery

Qualify the role of every memory pointer before using its offsets. An entity
row, content-resource root, registered component and engine cUnit are distinct
objects even when a helper uses a short name such as `unit`. A directly owned,
typed component can supply a better observation than an unresolved intermediate
object. Source extracts must translate ELF virtual addresses through mapped
sections or `PT_LOAD`; record the resulting file offset.

Derive structured empty references and other guard defaults from the actual
producer and native descriptor. Do not assume every empty member is all ones.
A synthetic reader control can validate its own mistaken default; compare its
fixture with a real received record before treating it as an admission guard.

Prepare the view, weapon and other prerequisites before starting short sampler,
recording and assistance windows. A bounded read-only sampler may resume after
a specifically classified incoherent read once fresh ownership and source
checks pass. Preserve already committed publication receipts and any uncertain
write outcome; restarting observation does not authorize replaying a memory
mutation or field publication. This does not impose an exactly-once rule on
ordinary controller input. Once death and the owned lifecycle are qualified,
bounded respawn-button retries may continue until a real respawn receipt or
fresh body appears. OCR is supporting observation; missing title text alone
should not block an otherwise qualified ordinary input.

Before closing a healthy client, check the finite follow-up consumers already
prepared for that session. Ordinary travel along a measured route may supply a
missing damage or interaction notification; a quiet safe starting point alone
is not a failed consumer test. Hand over the sole controller explicitly, keep
original restores and ownership guards, and avoid a new boot just to repeat an
insensitive setup.

For a respawn claim, join the actual death input and persisted accounting to
the selection-time state and the new body. A new body or `scene.ready` can also
follow a handler error, disconnect or expired private fixture. Check server
errors and lifetime chronology before interpreting that outcome. Exercise a
private fixture through the real incoming packet path offline: direct helper
tests can miss event-data preparation performed by that path.

These distinctions are illustrated by the [November 1 audit continuation](../progress_logs/2026-11-01-visual-semantics-continuation.md).

## Story mission travel

The current user direction, clarified on 2026-10-12, is to use guarded teleports
first for routine story travel. Reuse independently supported floors and
qualified source/player-spawn routes with the existing identity, residency,
physics, stationary, distance and write-journal guards. Qualify a reusable
route/source/tool pattern once; routine uses do not need a new review queue for
each hop. Marker or enemy coordinates still do not establish a landing floor,
and an uncertain write must never be retried blindly.

Keep dependent inputs in one control flow that stops after a failed trace or
ownership check, a nonzero helper result, an unverified relocation, or an
unreached heading. Shell commands on separate lines and separately awaited tool
calls do not enforce that dependency. Check each result before sending the next
input; a cleanup block may clear held controls or preserve evidence, but must not
advance gameplay. After a respawn, qualify the new owner before a new sequence.
A later read-only floor check does not upgrade the original failed post-write
guard to a pass. The tracked route and visual action runners already stop on
these failures; the two recorded fallthroughs came from private outer wrappers.
See the [bounded sequencing assessment](../captures/rpcs3/analysis/20261013-guarded-input-sequencing/independent-review.json).

Release owned keyboard keys in a cleanup block when acknowledging a native
dialog, even if its window closes or the key command fails. The remote pad
overlay can report neutral while an underlying keyboard key remains held;
during an overlay press that underlying input may be temporarily hidden. A
[same-process charselect recovery](../captures/rpcs3/analysis/20261013-lost-light-charselect-keyup-native/independent-review.json)
verified standard Cross delivery, cleared the leftover native input with joint
Left/Return key release, then advanced normally without a restart or FIFO change.
The joint release does not identify which individual key caused the held flag.

For paired Tower formation on the tested 1280×720 e88/customfe2 setup, use single
menu taps around 0.06s and review each meaningful screen. Longer Start presses
sometimes ended back in the world; the exact repeat/timing cause is unqualified.
The [paired Roster flow](../tools/input_examples/paired_tower_roster_short_taps.yml)
and [observed formation sequence](../progress_logs/2026-10-26-visual-semantics/equipment/paired-monitor-inspect047/FORMATION190.md)
retain the successful Public→Join route and ordinary eight-second Triangle return to Orbit.
Treat an initial loading camera as readiness, not an identity failure: allow a
bounded normal loading window with traffic/native/screenshot checks before
requiring both complete playable guardians. A ten-second camera deadline closed
the otherwise healthy second 190 client prematurely; its Monitor trial stayed
ungraded.

Use ordinary movement for trigger crossings, bubble boundaries, interactions,
combat and short approach checks. After one or two failed visual attempts, or
about five minutes at an unknown obstruction, switch to a known floor or a
focused coordinate/source check. Do not spend a session rediscovering the full
route visually. The mission owner retains sole controller authority and
verifies actual native state after travel. Keep full originals remotely and use
small previews for routine inspection.

The corrected pure `0x11` local-convex reader associates each paired vertex
record with its primitive's owning BVH leaf AABB. Earlier whole-asset or direct
section AABB scaling could reproduce all outer endpoints while placing individual
hulls incorrectly. Those old source-only coordinates are withdrawn; independently
measured native floors remain separate evidence. See the
[consumer and independent reader review](../captures/ps3/analysis/20261012-local-convex-bvh-leaf-domain/independent-source-review.json).
The corrected static profile still does not establish active collision layers,
headroom, convex margins or player support. Reuse its qualified source pattern
with the ordinary native guards; do not add a review queue for each safe hop.

Serialized hull association does not establish a physical collision role. The
Ketch path `80800833`/`80800997` names four identity inline convex children, but
its wrapper world pose and physical role remain unqualified. The
[bounded structural review](../captures/rpcs3/analysis/20261012-scourge-winter-ketch-inline-child-association/independent-structural-review.json)
certifies those associations only. A separate authored current-physics
`808005f8` import path supplied an owner-validated Ketch floor; the unclassified
volume path needed no further reverse engineering. Prefer an existing typed
collision binding before extending a decoder or repeating blocked movement.

Long helper deadlines do not establish uninterrupted inactivity protection.
The inactivity assist ends when its selected user, gameplay stage or duration
substate changes, and its `finally` block attempts guarded same-instance
restoration. A load or automatic rejoin can therefore restore the original
threshold before the planned deadline without a user stop. After each load or
stage change, check actual configuration, helper liveness and current ownership
before continuing. ClockReady zero leaves clock ages unavailable.

A session's hard deadline also does not prove player vitality or Super refreshes
remain active. A renewal chain can stop on a carry camera, respawn, bubble load or
owner guard while time remains. Check the actual helper process, latest journal
and independent current readback after those changes. Requalify the playable
camera and current owner before renewing within the original deadline, with no
overlapping writer.

For controlled teardown, stop the owned game before ending the inactivity
helper; a guarded restoration refusal after stop is an acceptable recorded
limit. Do not contract the threshold while waiting for Results departure or
write to a retired lifetime. The Exclusion Zone
[native vent record](../progress_logs/2026-10-12-exclusion-zone.md)
separates its autonomous restoration during readmission from later owned stop.

For a death/checkpoint trial, supervise the first completed reset or second
death as an explicit stopping point. A long read-only probe duration is not a
reason to leave an exposed character unattended. Check restriction clear,
actual Current/Requested convergence, a fresh alive player epoch, intended
restriction rearm and ordinary movement promptly. Repeated new-life enemy
deaths can be legitimate, but they add little evidence and do not replace the
movement check. Distinguish scene indices, native map identities and named spawn
fields when recording the reset. The
[Cayde lifecycle review](../progress_logs/2026-10-17-darkness-implementation/ttk-special-story/native-cayde-candidate9/independent-lifecycle-review.json)
illustrates this distinction and the limits of unattended sampling.

## Visual driver

`tools/rpcs3_visual_drive.py` takes a checked-in route description, live server
trace, container, and new output directory. It uses `gpt-5.6-luna` with fast
service tier. Each decision resumes the exact same Codex conversation; the
recorded thread ID can also be resumed after a harness restart in the same
live game. Start a fresh conversation for a fresh emulator/game session.
The route is sent once and then only when its file changes, preserving context
without appending the same long instructions to every turn.
Use `--session-note` to describe the current screen or a recovery instruction. Preserve `--started-at` only
when continuing the same game trial and dwell clock.

The child receives screenshots and controller history, returns bounded JSON
actions, and has system-interaction tools disabled. The parent sends controller
inputs, captures evidence, and separately verifies actual bubble reports.
On the PS3 mapping, Super is **L2+R2**. L1 aims and R1 fires, so **L1+R1**
is aim/fire. The driver's `super` and `aim_fire` aliases send those respective
chords. Square reloads or holds the displayed interaction. Record the actual
button receipt and observed attack; a full Super bar alone does not establish
activation.
At mission Results, hold Triangle for four seconds for Continue, then release
it and verify actual departure and settled Orbit. A short tap does not exercise
the established exit workflow. Preserve the hold/release receipt and native
departure traffic; a controller command returning successfully is not exit proof.
Read-only actor observations are saved as `*-pose.json` for waypoint recording
and are not given to Luna. The route is
`tools/input_examples/routes/tower_hangar_roundtrip.md`.

## Observed pose fields

In the Dark Beyond trial, the custom Linux build's PINE `uuid` reported a
precompiled diagnostic ELF rather than the running boot ELF. The virtual
`PPU Exec Worker` calls `ppu_load_exec`, which updates the emulator's executable
hash cache; restoring `main_ppu_module` afterward does not restore that cache.
The loader log, exact boot path/file hash, and four loaded canonical code spans
independently identified the unchanged game image. This was not an ordinary
PRX load or evidence that the diagnostic ELF had replaced the running game.

The reviewed [session profile](../captures/rpcs3/analysis/20261010-dark-beyond-helper-identity/session-profile-independent-review.json)
is limited to its exact PID/start time, PINE peer, custom binary, boot ELF and
cache value. Five invocation-specific helper copies change only the expected
UUID literal; the original memory, physics, ownership, layout, write and
maintenance guards remain unchanged. Every gameplay command also requires a
fresh normal activity/Current and playable player. A changed process or image
requires new qualification; there is no general UUID allowlist. The original
refusal and the first empty target list are preserved. That list ran in Orbit
and does not establish absence of enemies in the mission.

These observations apply to the US PS3 01.24 client, local player slot zero,
Titan in the Tower and Restoration opening. Client patch provenance:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.

| Field | Resolution | Evidence |
| --- | --- | --- |
| Camera output pose | `read32(0x01b28210) + player_index*0xa4c + 0x460` | XYZ, velocity at +0x10, forward at +0x28, up at +0x34; derived output, not teleport input |
| Character transform cache | auto-discovered entity table slot; Tower observed `0x602ae390`, Restoration `0x602ae750` | Rendering output; write together with physics state for immediate camera update |
| Player physics positions | component `0x60522470`, body resolved through its body table; root at body+0x120, motion histories at +0x130/+0x140 | Half-unit and ~20-unit relocations survived ordinary walking |
| Camera input yaw/pitch | `read32(0x01b294c4) + 0x38` / `+0x3c` | Separate writes and combined pose write/restoration verified |

Angles are radians. The camera forward vector is
`(cos(yaw)*cos(pitch), sin(yaw)*cos(pitch), -sin(pitch))`.
Positive pitch looks down. Yaw zero faces +X; pi/2 faces +Y.

`memory actor` now discovers the unique local transform from the entity table
using head-position and quaternion checks in camera modes 0 or 4. The owner
handle comes from that entity slot at `+0x0c`, not the accessory table at the
same index. This distinction was necessary for Restoration (entity index 5).
Two measured story hops survived relocation plus normal walking in run H.

`memory actor --physics-component auto` discovers the live component from
the local owner handle and resolves the physics body as
`read32(read32(component+0xf8) + read32(component+0x14c)*0x40 + 0x20)`.
In the live-p trial this was `0x3265a000`. The component's owner handle at
`+0x1c` indexes the transform table (`read32(0x01a1d9e8)`, stride at
`0x01a1d9ec`); the resolved transform must match the observed local player.
The helper additionally checks the root against the camera subsystem's head
position, requires stationary motion histories, and validates pointer ranges,
finite values, expected position/angles and quaternion length.

Supporting collision must be loaded in the currently admitted source scene
before relocation. A floor measured safely in Current200 can be absent in
Current88 after map resources retire; identity and pose guards alone cannot
prove loaded support. Cross scene boundaries with ordinary input from a landing
whose collision is loaded. If a position write applies and its stationarity
check then fails, preserve evidence and use native recovery without repeating
the write or disabling guards.

Relocation shifts XYZ at body+0x120, +0x130 and +0x140 by the same delta,
preserving their fourth words and the observed 1.11-unit center-of-mass Z
offset. It also updates the rendering transform for immediate camera follow.
Camera input yaw/pitch remain separate. No game-code patch is required.
The component pool moves during bubble loading: live-p changed from
`0x60522470` to `0x6038ba20` while the body remained at `0x3265a000`.
Automatic discovery scans readable Linux guest entity-arena pages, verifies
the /proc mapping against PINE, and accepts exactly one distinct physics body matching
the current owner and player physics state. Multiple validated component copies
may reference that same body; different body candidates remain an error. Other builds/layouts can fail
the checks. Writes require a new evidence file.

A native hardware watchpoint found guest setter `0x00147818` copying the
render transform. Caller `0x001bb6b8` resolves the body and derives the render
pose; the call at `0x001bba54` supplied the decisive upstream evidence.
The adjacent transform at `0x602ae3b0` is overwritten immediately and is not
an authoritative position target. Do not use isolated render-cache writes as
teleport proof.

Durable evidence:

- `captures/rpcs3/analysis/20260910-tower-transform-negative.json`: render-cache-only write snaps back on movement.
- `captures/rpcs3/analysis/20260910-tower-physics-half-x.json`: physics offset survives normal walking.
- `captures/rpcs3/analysis/20260910-tower-physics-relocation.json` and `20260910-tower-physics-relocation-walk.json`: larger relocation and subsequent walking near Rahool.

Bulk snapshots and motion scans remain under `rpcs3ctl memory`; keep raw
dumps in ignored run state. Motion matching alone does not establish ownership.

## Round-trip verification status

`tools/rpcs3_memory_drive.py` consumes measured poses outside each boundary,
relocates/orients, then sends one forward input per crossing. It requires
24 -> 16 -> 24, 60 seconds in each destination, fresh authority epochs,
destination scene streams and no activity leave. Optional within-destination
inspection poses add no controller inputs. Tesseract checks the expected NPC
name after each dwell, and screenshots document model rendering.

Fresh live-z passed the complete automated route in 150.7 seconds: two
single-forward crossings, both 60-second dwells, exact Roni/Rahool name checks,
and independent protocol verification. Both NPC models were also reviewed.
Evidence: `captures/rpcs3/analysis/20260910-memory-roundtrip-automated.json`.

The server generates sensor-owner release/reacquire maps, waits for client
purge before the new scene, and handles readiness coalesced with the crossing
report. Earlier protocol-only checks passed despite an empty Rahool stall;
the negative evidence is
`captures/rpcs3/analysis/20260910-memory-roundtrip-missing-rahool.json`.
The revised OCR isolates neutral-white label pixels and tolerates idle-camera
baseline movement. It exactly recognizes both positive controls and rejects
that empty stall; it does not use fuzzy name matching.

State 3 may persist at the overlap corridor. The runner relocates to the NPC
inspection pose before requiring state 2; requiring it before movement
incorrectly blocked a loaded, connected client.

Reliable unattended controller-only navigation remains unproven. Trial 12
completed both crossings and both NPC/dwell checks with one Luna fast
conversation (92 decisions, median 15.05 seconds per decision), but required
route-file clarifications and a budget continuation. RPCS3 was OOM-killed
during the final model answer/cleanup, after a live image showed Rahool
105 seconds into the stationary inspection. The original harness wrongly kept
`done` despite cleanup failure. It now checks live state again before accepting
`done`, and cleanup failure prevents a success exit. Evidence and exact times:
`captures/rpcs3/analysis/20260910-visual-roundtrip.json`.

Earlier trials ended on shader compilation or NVIDIA faults. The custom
emulator includes fragment validation and a headless GUI-log-queue guard.
The owned container currently uses a 16 GiB cap and Disable ZCull Occlusion Queries;
memory growth remains a runtime limitation. Do not call inferior functions
through host GDB during validation. Chronology/build provenance are in
`progress_logs/2026-09-10-bubble-driving.md`.

The Amanda extension reached the named NPC and completed the Hangar dwell
using one Luna fast conversation, but failed to retrace the return stairs.
Across five guided harness continuations it made 98 decisions (median17.80s);
there were no supervisor controller inputs or pose writes during visual driving.
The parent ended it at2831.94s. All route revisions, decisions and inputs are in
`captures/rpcs3/analysis/20260910-visual-amanda-trial.json`. The subsequently
consolidated checked-in route has no unattended pass. The earlier Roni
route is preserved at
`captures/rpcs3/analysis/20260910-visual-route-final.md`.

The driver attaches route PNG/JPEG references on the first decision of each
harness run (including resume), after the current screenshot. Each turn includes the independent current
bubble report (no coordinates or memory controls), so corridor/preload activity
cannot substitute for an actual crossing. Steering and NPC identification use
screenshots.

Long automation also exposed a PINE client-socket leak: each reconnect
replaced the accepted descriptor without closing it. A run reached its 4,096
FD limit and Vulkan fence allocation failed despite available host RAM.
`patches/rpcs3/d1-pine-close-disconnected-client.patch` fixes that lifecycle.
The Linux build and five ordinary metadata-query checks passed, retaining
only the listener after each query. Keep this patch with the other custom
PINE changes. The failure and check are preserved in
`captures/rpcs3/analysis/20260910-visual-pine-fd-limit.json` and
`captures/rpcs3/analysis/20260910-pine-client-close-check.json`.

The visual driver compacts long history in the same conversation after
32,768 tokens of new context beyond the carried prefix. It uses a stable
temporary working directory within each harness run. This bounds accumulated
screenshot history without creating independent controller conversations.
Long-run decision latency and navigation reliability remain under evaluation.
The separate null-bound-framebuffer fallback patch builds successfully;
its crash evidence is `captures/rpcs3/analysis/20260910-null-framebuffer-crash.json`.

The subsequent trial17 still stopped on an NVIDIA null read at module offset
0xd59852 (address0xf0), with only one PINE listener and no new OOM kill.
Neither the socket lifecycle fix nor the null-framebuffer fallback resolves
that independent fault. Same-thread compaction reduced decision latency to
approximately10–12seconds in this short run; long-run reliability is unproven.
Evidence: `captures/rpcs3/analysis/20260910-visual-nvidia-after-surface-fix.json`.

A native fatal-exit breakpoint localized the recurring NVIDIA fault to
`vkUpdateDescriptorSets` during deferred descriptor flushing at frame submit:
`captures/rpcs3/analysis/20260910-nvidia-descriptor-backtrace.txt`.
The opt-in `d1-eager-descriptor-updates-probe.patch` tests existing flush-at-bind
behavior with `D1_RPCS3_EAGER_DESCRIPTOR_UPDATES=1`. The AK run reached Amanda
and remained connected for over 30 minutes with this setting and cache preload
disabled; this does not establish a general renderer fix. Validation-layer startup exhausted memory while loading
more than50,000 cached shader variants. Disabling on-disk shader cache avoids
that preload without deleting cache files. Validation has been restored off.

A memory return after the long visual session produced `bird` after2312.87s
in Hangar: current24, claim/purge epochs3/4, sensor reacquisition and scene,
then activity leave0.44s after the crossing report. The emulator stayed alive.
Short subsequent Amanda visits returned successfully. The cause is unresolved;
do not treat the short regression as long-session stability proof. Evidence:
`captures/rpcs3/analysis/20260910-ak-long-hangar-return.json`.

A subsequent debugger-free Amanda run passed the exact-name check and Hangar
dwell, then failed on return with photographed `weasel` and retained error
`0xae`: `captures/rpcs3/analysis/20260910-am3-amanda-return-weasel.json`.
Thus failure is not restricted to long visual sessions. The memory runner saves
a failure screenshot immediately when it rejects a run. NPC OCR tries two
neutral-white masks and an original grayscale crop, requiring the exact name
in every case; the grayscale fallback handles anti-aliased letters damaged by
thresholding. Missing-NPC negative controls still fail.

The later scene correction reuses initial Plaza snapshot 917 on reacquisition
instead of the capture's post-visit 1410. Fresh live-ar passed the entire Amanda
route in 150.5 seconds, including both reviewed NPC models, exact name checks,
one forward input per crossing and both 60-second dwells:
`captures/rpcs3/analysis/20260910-ar-initial-plaza-roundtrip.json`.
The ordinary checked-in driver supplied this pass; experimental preload waits
and an earlier-ready membership candidate were discarded after negative tests.

The same live-ar activity passed a second complete automated trip. The third
completed both one-input crossings and both 60-second dwells, with Amanda and
Rahool models reviewed, but OCR read Rahool as Rakool and rejected the run.
Changing Tesseract segmentation alone did not correct the saved image; no
fuzzy acceptance was added. A subsequent known NVIDIA null-read fault paused
RPCS3 before trip four. Generation 4/epoch 12 were reached; generation 5 and
long-session stability remain unverified. The original failed summary and
screenshots are retained alongside the two passes in
`captures/rpcs3/analysis/20260910-ar-repeat-results.json`.
The owned emulator and live-ar server were stopped after saving evidence.
