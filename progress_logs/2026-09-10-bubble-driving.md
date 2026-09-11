# 2026-09-10: automatic Tower bubble driving

Work in progress. The user requested both a visual controller agent and a
memory-based deterministic crossing. Subsequent steering: use Luna in fast
mode, use deterministic scripts through Tower arrival, and keep the in-world
Luna drive in one contiguous conversation.

## Initial setup and observations

- Remote GPU host: `a7950x`, NVIDIA RTX 3060 Ti, driver 580.173.02.
- Isolated container `d1-bubble-20260910`, runtime image
  `d1-rpcs3-runtime-validation:20260811`, dedicated Xvfb `:99`.
- Existing custom binary `/dev/shm/d1-towerfix/artifacts/rpcs3-towerfix`, SHA-256
  `2d0ab2c505418c155aec0038ddbe40163ad7481a3885234f9ceca8e3b11beaed`.
  PINE identifies `RPCS3 0.0.42-1-8c36f4a6 Alpha`, branch
  `fix/nv0039-destiny-gather`.
- Existing signedmanifest ELF SHA-256
  `81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c`;
  provenance remains
  `progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
- Config is an overlay on the preserved remote config; the source config and
  game data are read-only. Controller and screenshot operations use
  `tools/rpcs3ctl.py`. No game memory writes in these visual trials.
- Local Mac v2 server binds LAN address `192.168.1.196`, HTTP 8080, TLS 8443,
  BAP 10000/30001, STUN 3478/3074; world UDP is on loopback 3074. Uses
  `tower-solo-gold` and the existing local SignOn certificate.
- Ignored raw evidence: `.d1/runlogs/bubble-drive-20260910/` locally and
  `/dev/shm/d1-bubble-20260910/` remotely.

Spark successfully answered a text-only availability probe. Official model
metadata identifies it as text-only. The user selected Luna directly for
visual driving, then explicitly requested fast mode. Luna invocations use
`gpt-5.6-luna` with `service_tier="fast"`.

Early independent-turn menu trials exposed repeated incorrect assumptions:
Luna treated the grey Titan card as cursor selection, and confused movement
direction with the stick name. These were not successful navigation evidence.
The user then specified deterministic setup and one contiguous in-world chat;
the harness was changed accordingly. It resumes the exact recorded Codex thread
ID and rejects a different returned ID. Model output is validated controller
JSON; shell, connectors, browser, computer-use, and code-mode execution are
disabled, with read-only sandbox and no project/user configuration loaded.

The first deterministic launch reached current Plaza reference 24, then RPCS3
paused at the render boundary with fatal `Unimplemented BEM class instruction`
in `RSX/Program/Assembler/FPOpcodes.cpp:150`. Its config used the asynchronous
shader compiler. The isolated config was changed to
`Shader Mode: Legacy Recompiler (single-threaded)` and the emulator restarted.
The preserved source config was not changed.

## Tools prepared

- `tools/rpcs3_visual_drive.py`: bounded screenshot-feedback controller using
  Luna fast mode, one resumed conversation, checked-in route, evidence logs,
  input cleanup, in-world trace precondition, independent protocol result.
- `tools/input_examples/routes/tower_hangar_roundtrip.md`: in-world-only route.
- `tools/verify_bubble_roundtrip.py`: read actual client current references and
  require same-connection round trip, destination snapshots, fresh claim/purge
  epochs, dwell traffic and no leave within the validation interval. A `since`
  boundary prevents an earlier successful drive from satisfying a new test.
- `tools/rpcs3ctl.py screenshot --full-screen`: Linux dedicated-Xvfb capture.
- `tools/rpcs3ctl.py memory snapshot/compare`: Linux guest-memory snapshot
  helper and offline float-change filter prepared for the second approach.

Focused tests cover action rejection, exact-thread continuation with fast mode,
and positive/negative checks against the June 16 hardware capture. These pass.

## Runtime addendum: first in-world trial

The original `rpcs3-towerfix` binary was not the last preserved Tower build.
The old container `d1-tower-live-coldverify-shader` identifies
`/dev/shm/d1-towerfix/artifacts/rpcs3-towerfix-capture-predraw-swizzle-sectionrange-shaderrecovery`,
SHA-256 `66f24334de93decf8edff3c46f0b35c294c4d81b8677e3b904d48431f06ac5f5`.
Switching to that build in isolated container `d1-bubble-20260910b` reached a
visually clear Tower Plaza with asynchronous compilation. The earlier build
also failed in the legacy decompiler at `FragmentProgramDecompiler.cpp:1529`;
the later build contains recovery for that failure too.

The first in-world Luna trial used thread
`01a08aa9-d20b-7ed0-b4af-ca96c4a8f955`. All subsequent resume events retained
that ID. It moved and turned without modifying game memory, but did not reach
the Hangar. Initial errors included reversed forward input, confusing the stick
name with turn direction, and oversized turns repeatedly pointing back at the
outside railing. The route was refined, and the parent now limits camera turns
to 0.4 seconds. Reasoning was increased to medium while keeping fast service.

After turn 15, each new CLI resume retried WebSocket transport five times then
fell back to HTTPS, raising latency from roughly 6–11s to 23–27s. The built-in
`openai` provider cannot be overridden in CLI 0.154.0. A named provider using
normal OpenAI authentication, Responses API, and `supports_websockets=false`
removed that retry delay while preserving the same thread. The checked-in
harness uses that configuration. It never prints or copies auth credentials.

After about 13 minutes of emulator runtime, the async later build segfaulted in
`rsx::thread` (kernel signal 11, not OOM). The trace remained in current Plaza
24 throughout: this was not a bubble-transition failure. Raw log is preserved
in the ignored run directory. Restarted the same later build using the legacy
synchronous shader compiler for the next trial.

Read-only PINE inspection during the trial found a useful pose candidate:
`read32(0x01b28210) + playerIndex * 0xa4c + 0x460`, where playerIndex is
`read32(read32(0x01b27fe8) + 0x348)`. In this process it resolved to
`0x306e9410`: first three floats varied with position; +0x10 held velocity;
+0x28 held a unit forward vector and +0x34 a unit up vector. This agrees with
the existing camera constructor RE (`notes/client-freecam.md`): `0x70b34c`
resolves that block, `0xbf137c` reads its position and `0xbf1844` converts its
forward vector to camera orientation. It is a candidate observation cache,
not yet a validated writable character transform. No pose writes have been
performed.

## Continued runtime and memory sampling

The later build also crashed in synchronous compilation, then crashed again in
another asynchronous trial. All three fatal signals were in `rsx::thread`, at
the same libc instruction with RSP at a page boundary. No bubble transition or
successful memory write preceded these crashes. A 64 MiB stack limit is being
tested for the next process (Linux thread creation uses the inherited default;
the 8 MiB explicit setting in `Utilities/Thread.cpp` applies only to macOS).
This is a hypothesis about stack exhaustion, not a confirmed emulator fix.

The fourth visual trial resumed the same Luna thread after a deterministic
Tower arrival. It climbed the central stairs, passed the Vault pillars, and
approached the right-side red-bannered stairs. It still made unnecessary turns
when slow movement was misread as a collision. Paused after approximately five
minutes without reaching Hangar. The server trace never advanced beyond current
Plaza 24. Input cleanup and conversation preservation worked.

Passive snapshots during that trial covered 89,161,728 bytes each in about
0.07 seconds. Matching the observed position triple across three stationary
samples at different locations narrowed 72 matches to 25 addresses. Added
`memory locate-pose` to perform this intersection; it rejects samples with a
pose changing during the read. These include camera copies and temporary state,
so matching alone is not evidence that an address controls the character.

The first planned half-metre X write at `0x305e3970` was rejected by the
expected-value guard because residual movement changed X by about 0.02. Before
a retry, RPCS3 crashed. No game-memory writes occurred in any visual trial.

### Probe validity correction and interpreter trial

The 64 MiB-stack run later froze with a fatal shader compilation error:
`ERROR: 0:314: syntax error, unexpected ELSE` at
`VKProgramPipeline.cpp:111`. This is separate from the earlier SIGSEGV. The
protected-page probe series ran after that freeze, so its negative results are
**invalid**. Those candidates remain untested in a running game. The writes
were restored when they persisted without an observed response. Each probe now
requires PINE `running` before and after the write; any freeze invalidates the
sample and aborts the series.

The writable-page series earlier in the run showed overwritten target values
and no pose displacement. The bulk snapshot helper gained `--include-readonly`
to include data temporarily protected by emulator subsystems. The position
matcher can allow a Z offset to look for physics origins above the feet cache.
The next isolated process uses `Shader Interpreter only` in the same custom
binary, plus the 64 MiB process stack limit. No game-code patch was added.

### Resumed session and camera-position correction

After the user resumed work, the old interpreter session had returned to title
for inactivity. It is not bubble-disconnect evidence. That process was stopped.
The preserved config also used `PPU Decoder: Interpreter (static)` and
`SPU Decoder: Interpreter (dynamic)`. The next normal-rendering baseline uses
LLVM for both. `LLVM Precompilation` was disabled because it was compiling all
116 ELF variants in the preserved game directory, rather than only the boot
image. Existing source config remains untouched; changes are in the run overlay.

A short native hardware watchpoint on host mapping `0x300000000 + 0x306e9410`
caught the observed-pose writer at guest PC `0x007097a0` (`stfs f1,0x460(r3)`).
The function derives the output from camera state and a stack vector, subtracting
a scalar times the forward vector. The earlier pose must be described as
**camera position**, not character feet. The guest GDB stub's `Z2` request was
unsupported in this Linux binary; the successful watch used host GDB and was
removed before detaching.

A translation-delta scan across the existing stationary A/B samples found a
second family of vectors offset from that camera position. At spawn, one family
is `(-0.43908346,-42.50377655,-1.36513400)` while the camera cache is
`(0.09643188,-44.82763672,0.41579264)`. Both changed by exactly
`(0.49701229,-0.01170349,0.00929320)` after a short strafe without a camera turn.
That family is consistent with the character root, but writable ownership still
needs a live test. New `memory locate-motion` scans vector deltas while allowing
a constant camera offset and requires fixed orientation between samples.

### Character transform write verified; visual trial 5

In the running normal-rendering LLVM session, candidate `0x602ae390` responded
to a single BE-float X write from `-0.43908345699` to `0.06091654301`.
The camera moved exactly +0.5 X and the value persisted across 0.1, 0.4 and 1.0
second samples. Restoring the original X restored the camera exactly. A normal
0.3-second right strafe then changed the transform to
`(-0.12097349,-42.51126480,-1.35787094)`. Earlier candidates
`0x6009bb60`, `0x60163900`, `0x60163960`, `0x6026f840`, `0x6026f870`
were overwritten without movement. The record is in the ignored `h-feet-*`
artifacts; no game code was patched.

The visual driver resumed its original Luna fast-mode conversation, climbed
the central stairs with two four-second forward holds, then lost PINE because
RPCS3 crashed before its first camera turn. The 64 MiB stack did not prevent
the RSX failure. The last shader log included an unexpected CAL instruction.
The existing fragment CFG parser allowed malformed backward branch targets;
its dependency pass recursively follows predecessors. A narrow validation
patch is being built to reject invalid bytecode extents and structural edges
through the existing invalid-shader fallback. This is not yet a verified fix,
and no bubble transition has occurred.

The small, durable write evidence is
`captures/rpcs3/analysis/20260910-tower-actor-transform.json`. Added
`rpcs3ctl memory actor` with local-player ownership checks, required expected
coordinates, planned-write evidence, and post-write validation. Its default
address is the observed allocation, not a claimed universal pointer chain.
The live convenience command still needs its own end-to-end trial.

Rebuilding uncovered deleted original remote source
(`/home/nickgregory/d1c-crossdiff-20260811/rpcs3-src`). The remaining `d1c`
source is older (`c61cc7e5`) and cannot be substituted directly under the
preserved later overlay. Reconstructed tracked source from local commit
`8c36f4a682cb985e93f5d4c8dbc7862625c7a4dd`, retaining the preserved Tower
capture/graphics/PINE overlay, local LLVM19 compatibility edits, GDB edits,
and remote-pad thread edits. Build state is an isolated overlay in the run
folder. Earlier compile failures were missing `read_from_ptr_unsafe`, LLVM
`KnownFPClass.h`, and omitted remote-pad declarations; none were runtime
results. Vulkan cache version is separate for the validation patch.

### Position and camera pose controls verified

Memory-only interpreter-shader session `i` booted the same baseline ELF and
reached the Tower through deterministic menu inputs. `memory actor` accepted
the same transform after restart. A single write to
`read32(0x01b294c4)+0x38` (runtime `0x3068f588`) changed yaw from
`1.54725444` to `1.79725431` radians without changing actor position; all
camera-input copies followed. Adjacent `+0x3c` is pitch: writing `0.1`
produced forward Z `-0.09983329` (positive pitch looks down). Both restored.

The reusable `memory actor` command then changed XYZ and both angles in one
PINE batch, checked its effect, and restored all five values. Durable records:
`captures/rpcs3/analysis/20260910-tower-pose-write.json` and
`captures/rpcs3/analysis/20260910-tower-pose-restore.json`. These validate pose
control only. Interpreter-shader rendering is not acceptable visual/NPC proof.
The camera formula is `(cos(yaw)*cos(pitch), sin(yaw)*cos(pitch), -sin(pitch))`.
Only player slot zero and the observed Tower actor allocation are validated.

### Reconstructed emulator build completed

The isolated matching-source build succeeded. Runtime binary
`/dev/shm/d1-bubble-20260910/bin/rpcs3` has SHA-256
`95231bc5040c5c7dabdf36d09d768f775eafc1259d2a2b8105a2965eb7c182f3`.
PINE version is `0.0.42-1-8c36f4a6`, branch
`fix/nv0039-destiny-gather-cfg-validation`. The Fusion submodule also had to
be restored from the matching local tree; its obsolete `FusionOffset.c/.h`
were removed only in the build overlay and CMake regenerated. No preserved
source/config tree was modified. The fresh `j` trial restores normal async
shader compilation and starts with deterministic menu inputs.

### Visual trial 6 and host access failure

The fresh reconstructed build rendered orbit and Tower normally. No game-memory
writes occurred in this trial. The original Luna conversation continued in fast
service tier, medium reasoning, with read-only actor checkpoints retained by
the supervisor. It made 22 decisions (median 22.094 seconds) and reached the
red-bannered stairs past Master Rahool. Rahool was visually identified and
rendered. It first made monument/vendor-ramp detours and required edits to the
route description; reliable unattended navigation is **not** established.
The route was consolidated into the observed sequence after those corrections.

The fragment validation fallback logged invalid LOOP/CAL rejection while the
emulator kept rendering and handling movement, beyond earlier crash points.
The next controller request timed out. Subsequent direct SSH attempts timed out
*during banner exchange*, while the host still answered ICMP in under 1 ms.
This prevents inspecting the host or attributing the failure to RPCS3, resource
pressure, or another cause. Last server traffic was at 06:40:20 PDT and still
reported Plaza 24. This is not bubble-transition failure evidence. Input cleanup
also timed out; remote emulator/container shutdown cannot be confirmed.
The user was asked to restore host access and, if possible, stop only the owned
`d1-bubble-20260910b` container without rebooting (tmpfs holds run/build state).

Durable compact trial evidence:
`captures/rpcs3/analysis/20260910-visual-driver-trial.json` and
`captures/rpcs3/analysis/20260910-visual-driver-decisions.jsonl`.
Last confirmed actor pose was `(32.470646,-18.885681,-0.000337)` with yaw
`5.4293413`, near the entrance stairs. No Hangar arrival/dwell/return was observed.
A separate offline low-reasoning, fast-tier decision on the saved frame took
11.31 seconds and sent no controller inputs. It used a fresh benchmark thread,
so that timing is not a controlled comparison with the long live conversation.

Added `rpcs3_memory_drive.py` to execute measured two-leg boundary poses with
one forward hold per crossing, independent reference checks, 60-second dwell
monitoring, screenshots and protocol evidence. It is implemented but lacks
verified boundary waypoints and has not passed a live round trip. Added
short SSH connect/keepalive deadlines to the shared remote control wrapper.
Seven focused Python tests pass. The fragment validation patch also passes
`git apply --check --ignore-space-change` against the current custom source.

Cleanup: terminated only the locally owned v2 test server (PID 28292). The
visual CLI child exited and its summary was saved. Locally hung diagnostic SSH
clients were terminated. Remote emulator/container cleanup remains unconfirmed
because SSH is unavailable. No commit or staging was performed.

### Host recovery and resumed live work

SSH recovered without a reboot. The host had only 356 MiB available memory;
RPCS3 showed about 23 GiB RSS, while Docker's working-set display was 15.73 GiB.
Stopping only the owned container restored roughly 24 GiB of available host
memory. This supports resource pressure as the immediate blocker, although no
kernel OOM diagnosis was collected. Added a 12 GiB memory/swap-total limit to
that container before restarting. Other containers/processes were untouched.
Copied the new Linux binary and small source-overlay archives to ignored local
run state so a remote tmpfs loss does not lose this build.

The first server restart reused the old trace directory, whose writer opens
with O_TRUNC. That truncated the old ignored raw trace; the compact trial and
protocol-derived results already copied into tracked evidence remain. Stopped
that restart and switched to a fresh `live-k` server directory before login.
Future server starts must always use a new trace directory.

Next trial prioritizes the memory method: relocate to the measured stair
approach and map the rest of the corridor using controller inputs. This will
supply boundary waypoints and a better route for a later fresh Luna-only run.

### Large relocation falsifies transform ownership

In live-k, wrote the recorded stair approach `(32.470646,-18.885681,-0.000337)`
to `0x602ae390` and yaw 5.4293413/pitch 0 to the camera input. The transform
and head cache passed the existing idle check, but the camera remained too far
from the apparent actor position. A two-second forward input restored movement
near the original spawn, ending at `(5.169898,-45.675911,-1.339855)`. Thus prior
small idle-write evidence did NOT establish physical relocation. Superseding
evidence: `captures/rpcs3/analysis/20260910-tower-transform-negative.json`.

Position writes now require explicit experimental opt-in and never report a
verified relocation. The memory runner cannot silently use the disproven target.
Camera input angle control remains independently observed. Need identify the
physics/controller position and verify it survives ordinary movement.

Live-k stopped producing BAP traffic at 07:01:11 PDT while PINE reported running
and idle rendering continued. Container memory reached its 12 GiB cap, with no
OOM event and no sustained memory pressure reported. Native stacks showed PPU
threads waiting and RSX yielding; cause is not established. Preserved ignored
log/stack evidence, stopped the owned container/server, started fresh live-l.
No Luna driving occurred in live-k: the fresh-traffic guard correctly refused.

Live-l restart initially hit a stale Xvfb display-99 lock after container stop;
confirmed no display/emulator processes and removed only owned stale sockets.
Restarted Xvfb/custom RPCS3 via rpcs3ctl. No window manager is installed in this
container; explicit full-display capture still works on dedicated Xvfb.
Raised container memory/swap-total cap to 16 GiB with ~15 GiB host memory
available. Deterministic menu scripts reached orbit and launched Tower.
The visual harness now rechecks fresh traffic, activity-leave events, emulator
status and following-camera mode before each observation and before inputs.

### Visual trial 8: corridor progress, diagnostic interruption

Luna fast tier/low reasoning resumed the existing controller conversation.
From a fresh spawn with no guest memory writes, it reached the signed Hangar
entrance in eight decisions and the inner straight passage in fourteen.
Recorded read-only transforms now map the route beyond prior trials. Rahool
rendered in the approach. Current bubble remained Plaza 24; Hangar requested
16 reached state 3 but no current-reference change was observed.

Memory grew toward 18 GiB and host available memory fell toward 4 GiB. Raised
the cap from 16 to 19 GiB while watching headroom, then stopped increasing it.
Attempted host libc malloc_trim through GDB to release unused allocator pages.
A signal interrupted the inferior call; after detach, the main thread faulted
executing a stack address. This is a supervisor-induced diagnostic failure,
not evidence of server failure or spontaneous emulator failure. No further
inferior function calls should be attempted on a live validation session.
The harness detected PINE paused, stopped inputs and recorded failure.

Durable compact trial/pose evidence:
`captures/rpcs3/analysis/20260910-visual-driver-trial08.json` and
`captures/rpcs3/analysis/20260910-visual-driver-decisions08.jsonl`.
Stopped the owned emulator/error process and server. Fresh live-m uses
MALLOC_ARENA_MAX=4 and Null audio output as a memory-retention experiment;
Cubeb had been repeatedly failing to open audio and retrying. Same game and
custom Vulkan build. These two settings are not yet shown to fix memory growth.

### Trial 9 and stricter fragment validation

Fresh Luna conversation `01a08bb3-33e4-7301-8b22-7de68803e37c` reduced low-effort
latency to roughly 5–9 seconds. It confused the left kiosk and blue/white
monument stairs with Rahool/Hangar; corrected the checked-in route descriptions.
After its blocked response, resumed the SAME conversation with medium effort
and fast tier, roughly 8–13 seconds. It recovered toward Rahool. No guest
memory writes or supervisor movement inputs occurred in this game.

Null audio/MALLOC_ARENA_MAX=4 held steady during content verification but did
not stop in-world growth. The log contained over 100,000 unknown/illegal opcode
errors, similar CFG annotation errors and BRK-outside-loop messages. Host
available memory fell below 2 GiB, so stopped the owned emulator through
rpcs3ctl. This ended the visual trial before a boundary crossing; no success
is claimed. Stopping restored ~23 GiB host headroom. No GDB calls in this trial.

Added `patches/rpcs3/d1-fragment-invalid-opcode-rejection.patch`, layered after
the existing CFG guard. It rejects invalid raw opcodes, invalid consumed source
register types and truncated NOP literals before annotation. New shader-cache
suffix is `v1.95-d1-cfg-validation-2`. Incremental Linux build completed, and
both patches apply sequentially to an isolated copy of the current source.
New Linux binary SHA256:
`d2f5dcff6c93f9e5fffded3fafe544172eaecbba783235fec09005f237612f58`.
Local ignored backup: `.d1/runlogs/bubble-drive-20260910/rpcs3-linux-strict-opcodes`.
Live reduction in memory growth remains to be measured.

Fixed rpcs3ctl Linux process liveness checks: unreaped Z/X processes are dead,
so container PID 1 zombies no longer make stop/status falsely report running.
Added a focused regression test; eight Python tests pass. Fresh live-n server
and custom emulator started for the next trial; same baseline client manifest.

### Trial 10: false visual arrival and cache growth

With strict opcode rejection, startup used ~3 GiB instead of ~10–11 GiB.
A fresh medium-effort/fast-tier Luna conversation with a single recorded
Rahool/stairway landmark image followed the correct approach, entered the
scanner passage and reached the far red-lit corridor guard. It mistakenly
called that guard a Hangar NPC and began a dwell; current reference stayed
Plaza 24, so the independent verifier did not accept arrival. Interrupted the
harness and added current-bubble feedback to each prompt (no coordinates or
memory controls), plus the route continuation past that guard. Conversation
`01a08bc0-f777-75b2-a566-83beb941fd2f` is the trial's continuity record.

In-world memory still grew until the 12 GiB cgroup limit killed the emulator:
`memory.events` showed `oom=1, oom_kill=1`. The attempted resume was refused
by the fresh-traffic guard. A subsequent cap update to 14 GiB occurred after
that kill and did not recover the session. Host remained accessible. The
invalid-opcode guard eliminated mass later-stage errors, but thousands of
invalid programs still became separately cached discard shaders/pipelines.

Prepared `d1-fragment-invalid-cache-rejection.patch`: validate cache misses
before insertion, return no pipeline for invalid programs, and skip their draw.
This follows the two earlier guards and uses cache suffix validation-3.
Building the isolated custom target again. Visual input logs now distinguish
completed actions from interrupted/failed actions in a separate inputs.jsonl.

Cache-rejection build completed and all three patches apply in sequence to an
isolated source copy. New Linux binary SHA256:
`946472bdd2a0ca099498e3f1741535b6271e0c63b6e31dc49711715aaf264fc7`.
Ignored local backup: `.d1/runlogs/bubble-drive-20260910/rpcs3-linux-invalid-cache-rejection`.
Fresh live-o server/emulator started with 12 GiB cap, Null audio and
MALLOC_ARENA_MAX=4. No live validation of this third guard yet at this point.

### No-GUI log queue investigation

Trial 11 uses the invalid-cache-rejection build and a fresh Luna fast-tier
conversation with current-bubble feedback. Memory still rose from roughly
3.3 GB in orbit to 6.8 GB during Plaza traversal. The RPCS3 log was about
245 MB and anonymous memory was also increasing. Source inspection found the
static GUI listener queues messages with logging enabled by default, while
`--no-gui` does not create the main window/log frame that drains that queue.

Prepared and built `patches/rpcs3/d1-no-gui-log-queue.patch`, which returns
from the GUI listener when `Emu.HasGui()` is false; the file listener remains
active. It includes all three preceding fragment guards. Binary SHA256:
`fc53c753c26f0b6da53ff483865185c104355d2ea41eb1706333b443405b8e1f`.
Ignored backup: `.d1/runlogs/bubble-drive-20260910/rpcs3-linux-no-gui-log-queue`.
Live comparison is pending; the current visual run retains its original build.

Trial 11 ended after 18 Luna decisions (~288 seconds): PINE changed to
paused. The native fault was at `0x71af5d159852`, in the mapping for
`libnvidia-glcore.so.580.173.02`, reading address `0xf0`; RSX command was
`NV4097_GET_REPORT`. No actual client crossing occurred. This is a graphics
driver failure, not successful bubble validation. Installed the no-GUI queue
build for live-p after stopping the owned emulator and server.

### Physics authority and first real Hangar crossing

Live-p disproved the adjacent `0x602ae3b0` target: +0.5 X was overwritten
within 50 ms. A host hardware watchpoint on `0x300000000+0x602ae390` caught
guest `0x00147830`, in setter `0x00147818`, with caller LR `0x001bba58`.
The setter copies a stack transform computed by `0x001bb6b8`. A second watch
recorded r29=`0x60522470`, r24=`0x3265a000`. The caller resolves r24 through
`read32(read32(r29+0xf8) + read32(r29+0x14c)*0x40 + 0x20)`.

The body contains root XYZ at +0x120 and motion-history XYZ at +0x130/+0x140
(the latter have Z=root+1.11). Shifting all three X fields by +0.5 survived
ordinary forward input. A larger relocation to `(20.22336,-23.21930,-0.006277)`
plus rendering-cache update and camera yaw 0.26553 also survived a one-second
walk, reaching `(24.299255,-22.110865,-0.006272)`. This corrects the earlier
render-cache-only hypothesis. New `memory actor --physics-component` resolves
and validates the body and owner before moving all related positions.

Relocated to the previously observed corridor position
`(56.113548,14.905386,2.508094)` and used normal camera/forward controls.
A two-second forward input at yaw `1.487740278` reached
`(56.741295,22.447157,2.512567)`, with actual client current bubble changing
24 -> 16 at Unix `1789054273.711633`, frame 1823. The screen showed TOWER
HANGAR. The connection remained alive for over 60 seconds and ordinary walking
reached the large ship area with NPC models visible. Amanda's name and return
crossing remain pending at this point in the log.

Raised only the owned container limit from 12 to 14 GiB with roughly 12 GiB
host memory available. The no-GUI queue guard did not eliminate total memory
growth. No new guest-code patch was used. An assisted Luna conversation now
continues NPC inspection/return while the root finishes the physics runner;
this mixed RE session is not controller-only proof. Nine focused Python tests
pass, including local-owner and stationary-motion-history guards.

### Component compaction, return hysteresis, and fresh scripted trial

Roni 55-30 was visually name-confirmed in Hangar; evidence is
`captures/rpcs3/analysis/20260910-hangar-npc.json` and its linked PNG.
The assisted Luna conversation was stopped after identifying him and struggling
with return stairs; it is not a controller-only pass.

The old component allocation became invalid after the bubble changed. A bounded
read-only search found its replacement at `0x6038ba20`, with the same owner
`0x24fb8000` and body `0x3265a000`. Added `--physics-component auto`: it resolves
the current owner through the component-accessor table at globals
`0x01a21cb8/0x01a21cbc`, scans readable guest entity-arena pages for that owner,
and accepts exactly one component whose body/root/history checks match. It
verifies /proc memory against PINE and the tracked RPCS3 process before scanning.
This survives component-pool compaction without an arbitrary stale address.

The return does not switch at the outbound threshold. Normal movement from
(56.741,22.447) toward Y=0 stayed in Hangar, then hit corridor-side crates.
Relocating to the earlier scanner pose (56.931,-20.426,2.521) itself changed
current16 ->24 at Unix `1789056276.279967`. That is a useful server round-trip
observation but not a valid single-forward-input return waypoint. The independent
verifier passed all checks with 2002.57 seconds in Hangar and over 60 seconds
after returning to Plaza, with snapshots, authority epochs and no leave.

A later RSX fault again read address0xf0 in NVIDIA glcore, at emulator time
59:18. The attempted formal runner refused stale traffic before sending input.
A supervisor attempt to read the entire 1.7GB RPCS3 log into Python also caused
resource pressure/OOM after the native fault; use streaming reads only.
Fresh live-q uses the same no-GUI-queue build with RPCS3's existing
Disable ZCull Occlusion Queries option enabled in the owned config overlay.
No guest-code patch changed. The measured route now includes optional within-
destination NPC inspection poses; these use memory, adding no controller inputs.
The provisional return waypoint follows the observed diagonal corridor path;
its single-input validation is pending.

### Formal single-input round trip exposes missing return NPC

`memory-roundtrip-q1` completed Plaza24 -> Hangar16 -> Plaza24 with exactly
one forward hold per crossing (2s outbound, 4s return) and both 60-second dwells.
The independent protocol verifier passed. Roni 55-30's name/model was present,
but Rahool's stall was visibly empty after return and the new OCR assertion
failed. This is a failed NPC-loading test, not a successful bubble fix.

Static read-only examination of consumer `0x1d9440` and schema `0x80800cf7`
identified the omitted sensor ownership map: epoch8, presence1, enabled65,
schema-presence1, optional count32, and 65 records (optional owner64,
optional generation16, readiness1), followed by sequence32 and entity stream.
The map uses slot2 for Plaza and slot3 for Hangar. Hardware frames1099/1402
withdraw the destination owner; frames1106/1408 restore it with generation2.
The server had retained generation1 from bootstrap for both bubbles.

Added generated ownership deltas using the observed bootstrap owner identity,
current enabled slots, a per-slot increasing generation and fresh sequence.
Capture tests compare every map bit before sequence/entity data, and repeated
handler tests require withdrawal before claim and reacquisition before scene.
Fresh live-r will verify whether this corrects the missing Rahool instance.

### Map encoder tail correction and reusable deterministic setup

Live-r generated the captured owner withdrawal/reacquisition maps and loaded
Roni, but the return produced `bird`. Inspection of `0x1df644` found a defect
in the new encoder's empty entity tail: after stream-start=false, an already
active stream still reads record-present. The map's sequence ended at a byte
boundary, so emitting only one false bit left no record terminator. Added the
second bit and a regression assertion for both release and acquire messages.
The existing six-byte empty keepalive already has enough zero padding.
No snapshot payload was changed for the next live-s comparison.

Added `tools/rpcs3_tower_setup.py` to make menu preparation reproducible:
calibrated inputs, Tesseract title/character/orbit checkpoints, then a fresh
Plaza reference and camera-mode0 gate. No visual model runs during setup.

The OpenAI Docs check confirms `codex exec resume <SESSION_ID>` continues a
specific noninteractive session and `service_tier="fast"` is the configured
fast tier. The existing driver already uses both. Sources accessed Sept10:
https://learn.chatgpt.com/docs/non-interactive-mode and
https://learn.chatgpt.com/docs/config-file/config-reference .

### Current-reference versus purge ordering

Live-s still produced bird on return, so the tail correction did not establish
the cause of that failure. Deterministic setup itself passed in157seconds.
A further capture comparison showed both reference crossings send the client
purge before the sensor map reacquisition. The handler had sent map+scene
immediately on current-reference, before the live client's purge arrived.
It now waits for both current-reference and purge, accepting either arrival
order. The repeated-trip test exercises both orders and forbids early scenes.
Live-t runs the setup and measured round-trip scripts consecutively.

### Return NPC restored after the purge barrier

Live-t completed both single-forward crossings and both60-second dwells with
no leave. Roni was named/rendered in Hangar; Rahool was named/rendered on return
and still present after60seconds. The first runner status remained failed because
full-screen OCR missed the clearly visible Rahool label against textured scenery.
The updated optional normalized single-line OCR region enlarges then grayscales
the crop. It exactly recognizes Rahool in t1's dwell image and rejects the earlier
empty-stall q1 control. No fuzzy name matching is used. The original failed
summary is preserved; t2 now repeats the complete route with this check enabled.

The repeat t2 also crossed both ways and displayed both NPCs, using sensor
owner generation3. It was interrupted during the final Plaza dwell by the
same NVIDIA glcore read0xf0 RSX fault (native PC ending0x159852), despite
Disable ZCull Occlusion Queries. OOM counters did not advance. This repeat
is incomplete, not a pass. Durable reviewed t1 proof and Rahool's post-dwell
image are `captures/rpcs3/analysis/20260910-memory-roundtrip-reviewed.json`
and `20260910-plaza-rahool-return.png`. A fresh emulator run now repeats the
fully automated OCR check against the unchanged server binary.

### Fresh-connection return failure and explicit destination readiness

Fresh emulator run u1 against the unchanged live-t server still produced an
activity leave on return. Therefore the purge barrier alone is not sufficient
for reliable fresh-session behavior, despite t1's complete visible-NPC pass.
The next version additionally waits for the client's state2 destination-ready
update before releasing the pending sensor map/scene. It retains both event
orders and continues membership/purge replies while waiting. Live-v is testing
this explicit barrier; neither timing workaround nor full fix is claimed yet.
The verifier allows sensor reacquisition within30seconds of the crossing, to
cover actual destination loading rather than assuming a fixed network delay.

### Coalesced crossing readiness and component aliases

Live-v established that holding the map/scene until state2 deadlocks loading:
the client never completes destination readiness without the scene. Removed
that barrier. Comparison of failed return traces found state3 can arrive only
in the new current/requested pair. The old handler cleared it and forced a
short membership, leaving the new member unready. The handler now sends a full
ready member table before the scene when that state3 was not acknowledged
earlier. The repeated handler test includes this coalesced return case.

The memory runner separately waits for state2 before its NPC inspection poke.
Live-v exposed three validated component copies (6038ba20,60424380,60522810)
pointing to one body3265a000. Discovery now deduplicates references by body,
still rejecting multiple distinct bodies. This change was checked read-only
on the live actor. Fresh live-w tests both changes with deterministic setup.
`go test ./...` and Python tests pass (NumPy scanner test skipped in system
Python; dependency-enabled check follows).

### State2 requires leaving the overlap corridor

Live-w crossed to Hangar16 and stayed connected with world error field zero,
but the new runner aborted waiting for state2 before its inspection relocation.
The character remained at [56.916,24.552,2.514] near the corridor guard. More
than60seconds after crossing, a separately recorded relocation to the checked-in
Roni inspection pose immediately produced state2 (frame335), then state1.
Thus a post-crossing state2 is not solely a load completion signal; movement
out of the overlap region affects it. Moved the runner's state2 check after
inspection. No server change was needed for this harness correction.

### Live-x coalesced-readiness round trip

Fresh x1 completed24->16->24 with exactly one forward hold per crossing,
both60second dwells, named/rendered Roni and Rahool, no activity leave,
reacquired sensor generations2, and authority epochs1..4. Return frame372
contains state3 with the reference pair; there was no preceding standalone3.
The original runner still failed because idle camera movement shifted Rahool's
name below the old tight crop. Expanded the name region and extracted neutral
white UI pixels before OCR (minimum channel175, max-min<45), preserving a
processed evidence image. Exact OCR now reads Master Rahool in x1 and t1 and
rejects the q1 empty-stall control. This is post-run review, not a fresh runner
pass. Durable evidence: captures/rpcs3/analysis/20260910-memory-roundtrip-coalesced-readiness.json
and 20260910-plaza-return-coalesced-readiness.png.

After the completed dwell RPCS3 paused with the same NVIDIA read0xf0 fault,
native PC7ab1b9159852, emulator time6:39.153. An attempted x2 runner refused
stale traffic before any input. Read-only native GDB inspection found the
failed RSX thread already terminated; no inferior function calls were made.
Stopped emulator25724. Fresh y uses the unchanged server for deterministic
setup followed by controller-only Luna trial12. The visual harness now appends
the route only when it changes rather than repeating it every resume request.

### Luna trial12: controller-only round trip, then terminal OOM

Deterministic setup-y completed before starting the model. Trial12 and its
budget continuation used one conversation,01a08c75-603e-7af1-8411-09b7e5bd83f2,
gpt-5.6-luna fast tier,92decisions, median latency15.05s (first5.33s, last15.02s).
All game movement/orientation was controller input; actor reads were recorded
separately and never supplied to Luna. No pose/camera writes occurred.

The client crossed24->16->24, both dwells completed, and Luna/root confirmed
Roni and returned Rahool. Runtime navigation needed route-file clarifications
for the low railing, actual padded-wall doorway versus outer catwalk, and
Rahool versus orange weapon-rack canopy/white kiosk. A regular Cross jump
cleared the obstructing waist-high rail. The original30minute harness budget
was extended by resuming the exact conversation and original clock. This is
not an unattended reliability pass. Durable evidence:
`captures/rpcs3/analysis/20260910-visual-roundtrip.json`,
`20260910-visual-roni.png`, `20260910-visual-rahool-return.png`.

There was a terminal harness defect: RPCS3 was OOM-killed while Luna produced
its final response. Last live NPC observation1789064904.339661 was105.013s
after the Rahool inspection began; client traffic continued to1789064909.352413.
Harness completion1789064920.2729855 incorrectly retained done despite pad
cleanup failing. Cgroup oom_kill advanced4->5. The route/NPC/dwell evidence
remains valid through the live observation, but this is not a clean runtime
pass. Added final require_live_world before accepting done and demote done on
cleanup failure. No live evaluator result was overwritten.

The driver now also preserves each route version and its per-decision SHA256
for future runs, and records resume context/reasoning effort in the summary.
A subsequent memory runner refused stale traffic before writing. Fresh setup-z
and memory-z1 test the corrected OCR on the unchanged live-x server.

For the goal's Amanda-specific navigation extension, checked the original
GameSpot July23,2014 Tower walkthrough (accessedSept10,2026):
https://www.gamespot.com/articles/destinys-tower-hub-world-walkthrough/1100-6421208/
Its original in-game map places Shipwright above/north of Quartermaster, with
a short flight of stairs to her. This supports checking the upper platform
beside Roni in the next route trial; actual live labels remain required.

### Fresh automated memory pass

Live-z1 completed in150.6835seconds, exit0/status protocol_passed. Both legs
used exactly one forward input; both60second dwells, exact Roni/Rahool OCR,
ownership-map reacquisition, snapshots, authority epochs and no leave passed.
Both post-dwell NPC models were visually reviewed. Durable evidence:
`captures/rpcs3/analysis/20260910-memory-roundtrip-automated.json` and the
two `20260910-memory-z-*.png` images. Stopped owned emulator34544 cleanly.
Fresh aa starts from normal spawn for trial13 with the route fixed in advance,
now requiring Amanda on the upper platform as well as the return Rahool.

### Fixed-route trial 13 and native graphics diagnostic

Trial 13 used the Amanda route unchanged from launch (SHA256
83c3863df3fb9da9a57658361d3cd3974475a0ebbeb6fa18299c3e9f34279a8d).
It stopped after 16 decisions on the recurring NVIDIA native read at 0xf0,
before the Hangar crossing. Cgroup OOM counters did not increase. Evidence:
`captures/rpcs3/analysis/20260910-visual-unattended-attempt.json`.
Disabling ZCull occlusion queries was confirmed in the runtime configuration
but did not prevent this fault; the current RSX command alone does not identify
the faulty Vulkan operation.

Started diagnostic emulator AB (container PID 38219, host PID 2358407) using
the same custom binary and baseline client. A host GDB script automatically
passes ordinary RPCS3 SIGSEGV handling and collects a backtrace/registers only
for address 0xf0, then detaches. It makes no inferior function calls. Debugger
and bulky evidence remain in ignored run state. Deterministic setup selected
Tower but missed Launch under debugger timing. The standard cursor helper
moved to Launch; its image detector also mistook ship geometry for the cursor,
so it was stopped before a direct Cross activated the highlighted button.
The visual driver remains gated on a fresh Plaza report and following camera.

AB entered a fresh live Plaza and started trial 14 in conversation
01a08cb0-8bdb-7472-9a23-47b548ff8be1. No route edits or supervisor navigation
updates were made. Raised only the owned container's memory and total swap
limit from 14 to 16 GiB after measuring 12,571 MiB available on the host.
This provides bounded headroom for the long visual run; it is not a memory
leak fix. OOM-kill count remained 5 at this point.

Trial 14 reached Hangar 16 at elapsed 740.4 seconds, then stopped with status
blocked after three unsuccessful jumps at the entrance-stair mesh barrier
(49 decisions, 921.3 seconds). This was a navigation failure, not a server
leave or NVIDIA fault. Durable evidence:
`captures/rpcs3/analysis/20260910-visual-fixed-route-barrier.json` and
`20260910-hangar-entrance-barrier.png`.
The route's low workbench railing instruction had been applied at the wrong
location. Clarified that the entrance-stair mesh barrier must be walked around
by turning left, and restricted jumps to the actual Roni workbench railing.
Resumed the same conversation and original clock in visual-world14-continued;
no supervisor controller inputs or pose writes were used. The continuation
has a 2700-second total clock limit. Host GDB has not caught the native fault.

After the continued run cleared the entrance barrier, ended the native GDB
capture by interrupting its owned PID 2358759. The script detached normally;
host TracerPid is zero and the emulator remains running. No 0xf0 fault was
caught. This diagnostic is inconclusive and changed gameplay timing; continued
navigation proceeds without the debugger, in the same game and conversation.

Further continuation route revisions separate outbound bay views from the
return-only city-facing warning, allow walking before all landmarks are
visible, and avoid alternating turns during a view search. Luna then reached
the cable-side stairs. Simplified the destination route to climb directly to
Amanda instead of making the optional Roni workbench a required first stop.
This is still a guided iteration, not an unattended reliability pass; every
route version/hash is saved by the driver.

### PINE descriptor leak identified after AB stopped

The continued AB run stopped at elapsed 2103.9 seconds after confirming Roni,
without Amanda or return confirmation. RPCS3 was frozen, not OOM-killed.
The native log reports VK_ERROR_OUT_OF_HOST_MEMORY in vk::fence::fence with
errno 24 (Too many open files). Its soft/hard descriptor limits were 4096;
4094 descriptors remained, including 2802 sockets and 1056 /dev/nvidia0 FDs.
PINE's StartSocket overwrote m_msgsock on every reconnect without closing the
old descriptor. Added `patches/rpcs3/d1-pine-close-disconnected-client.patch`
to close the previous client before accept and initialize POSIX descriptors
at -1. Incremental Linux build runs in owned d1-bubble-pine-build1, using the
same reconstructed source overlay and -j2. No inferior function calls used.

Stopped AB cleanly. AC (container PID 45656) uses the existing binary with
ulimit -n 65536 as an interim bounded workaround. Deterministic setup then
resumes the same Luna conversation with a fresh clock, consolidated route,
fast tier and low reasoning effort. The patched binary will be validated
separately after the active run; it has not been deployed yet.

The incremental PINE build passed. New Linux binary SHA256:
f1fe4cce5e8d3ad5d5b2f08a790ac470c140a85f37ab07846436c62ffa2fab04.
AC setup completed just before replacement; one resumed Luna decision was
produced, but the existing live-state guard rejected it after the emulator
stopped. No controller actions from that decision were sent. Preserved its
harness_error result; this was an intentional restart, not a game defect.
Installed the patched binary after stopping AC, then started AD PID 46967
with stack64MiB, nofile65536 and the same baseline game/config. GDB is detached.
Five ordinary PINE metadata queries each returned to one open PINE socket
(the listener); descriptor ownership check passed. The initial diagnostic
reader needed errors=replace for binary abstract names in /proc/net/unix.
Durable evidence: `captures/rpcs3/analysis/20260910-pine-client-close-check.json`.
The AB continuation/fd-limit evidence is
`captures/rpcs3/analysis/20260910-visual-pine-fd-limit.json`.
AD setup resumes the same conversation with a fresh clock and low reasoning,
fast tier, as visual-world16. The consolidated route is a guided iteration;
Amanda and the full unattended route remain unverified.

### AD null framebuffer lookup and driver context control

AD stopped after four visual decisions. PINE remained responsive/paused and
FD count was 1304, so this was distinct from descriptor exhaustion. The native
crash read address 0x1c2 at PC 0x558c63746d84. ELF base 0x558c5ef01000 gives
VMA 0x4845d84, resolving to texture_cache_helpers::check_framebuffer_resource
in the VKDraw instantiation. Disassembly loads offset0x1c2 from rdi (null).
The cyclic-reference fast path checked address_is_bound but passed a nullable
get_surface_at result into that helper. Added
`patches/rpcs3/d1-null-bound-surface-fallback.patch` to require a non-null
surface and otherwise continue the existing regular texture search.
Incremental Linux build passed in owned d1-bubble-surface-build1.

New binary SHA256:
eab30a500074ee10d95d58fb398f714e24d2ed988ebee1064561094441ad2cb3.
It includes the PINE close fix and previous graphics/headless guards. Stopped
AD before installing, then started AE PID48343 with the same baseline game,
stack64MiB/nofile65536, no debugger, and the existing16GiB container cap.

Long screenshot history increased Luna decision latency despite cache reuse.
Added --compact-tokens (default32768), passed as Codex's documented
model_auto_compact_token_limit, and a stable temporary controller working
directory per harness run. The conversation ID is retained. The offline
maintenance check took62.98seconds and returned blocked/no actions; no game
inputs were sent. Python checks and all10 tooling tests pass. AE deterministic
setup will resume the same thread as visual-world17 with a fresh clock.

The same thread rollout now contains one compaction record. Its last request
was54,976 input tokens, so set model_auto_compact_token_limit_scope to
body_after_prefix: the32,768 threshold measures subsequent growth instead of
repeatedly compacting the carried prefix. Official configuration reference:
https://learn.chatgpt.com/docs/config-file/config-reference . The API transport
remains HTTPS because the earlier WebSocket fallback incurred repeated retry
delays; no auth credentials were read, printed or copied for this change.

### AE recurring NVIDIA fault and fatal-trap diagnostic

AE trial17 reached seven decisions in113.47seconds, then the final live-state
guard rejected further movement after the native NVIDIA read0xf0 at runtime
304.17seconds. PINE retained one listener, totalFDs1305, and oom_kill stayed5.
The null-bound-surface fix does not resolve this separate fault. Same-thread
compaction reduced the short-run decision latency to roughly10–12seconds.
Evidence: `captures/rpcs3/analysis/20260910-visual-nvidia-after-surface-fix.json`.

Stopped AE, started AF container49978/host2463264 on the same binary and
baseline guest. Linux IsDebuggerPresent reads TracerPid from /proc/self/status.
Attached host GDB with SIGSEGV nostop/noprint/pass and SIGTRAP stop/nopass.
RPCS3 raises SIGTRAP after rejecting a fault as unhandled, preserving the
signal frame for a native backtrace. This avoids explicit per-SIGSEGV GDB
stops/commands; ptrace can still affect timing. No inferior function calls.
Deterministic setup-af precedes same-conversation visual trial18.

AF trial18 stopped at the same NVIDIA offset0xd59852/read0xf0 at runtime
502.29seconds. Fifteen decisions were produced; the last input was rejected
by the live-state guard. No Hangar crossing occurred. GDB did not see SIGTRAP:
the container's PID namespace hides the host tracer, so IsDebuggerPresent
cannot identify this host attachment. Interrupted and detached owned GDB,
then stopped AF. AG container51984/host2480564 uses an explicit breakpoint
on thread_ctrl::emergency_exit, keeping normal SIGSEGV nostop/noprint/pass.
The breakpoint is before fatal stack unwinding and does not depend on the
container seeing the debugger. setup-ag precedes visual-world19 with the
same Luna conversation and fixed route. No guest memory writes.

Verification at this point: go test ./... passed; all10 Python tooling tests
passed with NumPy/Pillow through uv, and git diff --check passed.

### Native descriptor-update fault localized

AG reached the explicit fatal-exit breakpoint. The signal-frame backtrace
locates NVIDIA read0xf0 inside vkUpdateDescriptorSets, called by inlined
vk::descriptor_set::flush through vk::descriptors::dispatch_manager::flush_all,
then queue_submit, close_and_submit_command_buffer and flip. Durable stack:
`captures/rpcs3/analysis/20260910-nvidia-descriptor-backtrace.txt`.
GDB detached automatically, visual-world19 rejected the next action, and AG
was stopped. Inspecting deferred descriptor storage and resource lifetime;
the stack alone does not identify which descriptor is invalid.

AH enables RPCS3's Debug output / installed VK_LAYER_KHRONOS_validation to
obtain descriptor validation detail, with unchanged binary and guest. The
pre-diagnostic config is saved locally in the owned run directory and the
flag must return to false after this diagnostic.

AH validation startup OOM-killed before PINE reached running; cgroup oom_kill
advanced5->6. The log was preloading over50,000 fragment shader variants with
validation metadata. No visual-agent input occurred. AI keeps validation on
but sets Disable On-Disk Shader Cache=true, compiling only encountered shaders
and preserving the existing cache files. Record both flags when evaluating
this diagnostic; neither is a server change.

AI validation reached Tower, using about3.7GiB at orbit and7.3GiB later in
Plaza. No invalid-handle diagnostic appeared in the incremental monitor.
The installed old layer reports unknown modern feedback-loop layouts and
barycentric extensions, so these diagnostics are not evidence of the native
null resource by themselves. Ended the diagnostic intentionally after12
visual decisions, stopped its child and emulator, and restored Debug output
false. Disable On-Disk Shader Cache remains true for the next comparison.
One Luna decision took134.6seconds; fast tier does not guarantee low latency.

Prepared `patches/rpcs3/d1-eager-descriptor-updates-probe.patch`. It is an
opt-in diagnostic: D1_RPCS3_EAGER_DESCRIPTOR_UPDATES=1 sets only the per-set
deferred mask to zero, exercising existing flush-at-bind behavior. Default
behavior remains unchanged. This is not a claimed lifetime fix. Build runs
in owned d1-bubble-eager-build1; next gameplay trial will combine eager
updates with cache preload disabled and validation off.

Eager-descriptor Linux build passed, SHA256
4e8bd1020965cb16fbced0326bc745af007c7ed02e6309d8744b7ed965cca6cd.
Stopped its owned build container, installed after stopping AI, and started
AJ PID56319 with D1_RPCS3_EAGER_DESCRIPTOR_UPDATES=1 (live process flag checked),
validation off and on-disk shader cache disabled. Baseline guest is unchanged.

For AJ, start a new controller conversation for this fresh game session,
then resume that exact thread for every driving step. The old thread includes
many failed emulator restarts and growing irrelevant history; continuity is
required within the game session, not across all independent fresh games.
Stopped the queued old-thread launcher before any AJ Luna turn. This also
ended the setup process at character select, so deterministic setup resumes
from that observed screen as setup-aj-continued. No visual inputs in menus.

AJ reached orbit but full-screen OCR read the translucent Set Destination
button as separate fragments (SETD / TINATION). Updated the deterministic
checkpoint to crop its calibrated1280x720 button area and upscale before
PSM7 OCR, normalizing whitespace/punctuation. Saved orbit image reads
SET DES TINATION and passes normalization; character-select negative does
not match. Continued deterministic setup from the observed orbit screen as
setup-aj-orbit. No Luna turn has started in AJ yet.

AJ remained at an unchanging orbit frame despite subsequent deterministic
inputs and PINE running. A short host GDB sample (automatically detached)
showed RSX in sched_yield / rsx::thread::on_task, not blocked inside Vulkan;
other guest threads continued spinning. No native fatal appeared. No Luna
turn occurred. Stopped AJ and restarted AK with the same eager/cache-off
configuration for one uninterrupted setup, to distinguish this stall from
the interrupted launcher/setup sequence. Diagnostic mode remains unproven.

AK setup completed uninterrupted and entered Tower. Fresh-game controller
thread01a08d18-1ea7-7600-95d8-fc8203f2449d used fast/low, initially5–9second
decisions instead of the previous long thread's15–26seconds. It confirmed
Rahool, recovered at the Hangar stair rail, and climbed into the upper passage.
It stopped safely after three corner recoveries at211.67seconds (15decisions),
with no native crash/leave and roughly5.9GB cgroup memory. The fixed route did
not pass unattended. Added an explicit blank-wall recovery to the route: back
away, look left without walking until the scanner opening is visible. Resumed
the same game, original clock and exact thread in visual-world23-continued.
No supervisor controller inputs or pose writes. The eager/cache-off rendering
configuration has not yet demonstrated a complete route.

AK visual23 continuation reached Amanda at elapsed916.39seconds, with exact
Amanda Holliday / Shipwright label, blonde head/red wrap and visible NPC.
Both30second stationary waits completed; no disconnect. Durable arrival proof:
`captures/rpcs3/analysis/20260910-visual-amanda-arrival.json` and image.
The avatar partly occludes the NPC body in this view. Added a measured Amanda
memory inspection route using the later backing-away position and the confirmed
viewing yaw; it remains unvalidated until used after visual driving completes:
`tools/input_examples/routes/tower_hangar_amanda_boundary.json`.

The return repeatedly confused the UP flight to FWC with the DOWN cable stairs.
Route revisions clarified vendor markers, full camera reversal and the nearby
floor opening. The driver stopped blocked again at1566seconds; no return
crossing. Its position remains on Amanda's platform, despite several model
claims of having descended. Added two tracked reference views under
`captures/rpcs3/reference/tower-amanda-*`; removed the optional Roni reference
to retain the helper's three-reference limit. Initial resume was rejected
before model/input by that limit, then corrected. Resumed same thread and
original game clock in visual-world23-return, fast service tier / medium
reasoning for spatial recovery, total clock3000seconds. This remains guided
navigation, not an unattended pass. Runtime cgroup memory was about9.2GB and
no recurring NVIDIA fault occurred with eager updates and cache preload off.

AK return continuation remained blocked at the same railing through
2223.88seconds; screenshot/model descriptions repeatedly mistook geometry
behind the rail for a reachable route. A separate jump then walk did not
cross. Added concurrent button-plus-left-stick support to the visual parent
using the existing raw pad interface, bounded TTL and finally-release. The
focused interruption regression and all five driving tests pass. Resumed
exact AK thread/clock in visual-world23-return-combo with this capability;
no root controller inputs or memory writes. This remains a supervised trial.

AK visual trial ended by supervisor interrupt at2831.94seconds after98
completed Luna decisions across five harnesses, exact same thread. Median
completed decision latency17.80seconds. Amanda and Hangar dwell were confirmed,
but return navigation remained unreliable. Concurrent jumping did not resolve
its repeated spatial mistakes. Actual resumed user messages were checked to
contain each new screenshot; missing image attachments were ruled out.
Saved decisions, inputs, summaries and every route revision in
`captures/rpcs3/analysis/20260910-visual-amanda-trial.json`; last expanded route
and blocked screenshot are adjacent artifacts. No memory writes or supervisor
controller inputs occurred until after visual driving stopped. Consolidated
the checked-in route afterward to remove accumulated session-specific guidance;
that consolidated version has no fresh unattended pass.

The subsequent memory return preflight at14:40Pacific failed with bird after
2312.87seconds in Hangar. The client reported24, received claim/purge epochs3/4,
sensor release/reacquisition and return snapshot, then left about0.44seconds
later. PINE stayed running; this was a guest connection failure, not a native
renderer crash. Evidence: `20260910-ak-long-hangar-return.jsonl` and
`20260910-ak-long-hangar-bird.png` under captures/rpcs3/analysis. Duration or
retained-state dependence is not yet established. Do not extrapolate the short
memory pass into a long-session stability claim.

Dismissed bird and used deterministic orbit setup to launch another Tower
activity in the same emulator. The Amanda inspection pose renders a clear name
and full NPC model. Two automated attempts stopped on OCR, first a truncated
surname under full-screen OCR, then an overly narrow crop clipping the first
letter as her idle animation moved the label. Widened neutral-white label crop
matches exact Amanda Holliday across all four retained positive views. Normal
four-second return preflights succeeded after these short Amanda visits. The
full corrected automation is running as memory-amanda-ak4; no server behavior
was changed during these experiments.

The ak4 run completed both crossings and both NPC dwells in151.66seconds;
protocol verification passed and both models rendered. Final OCR rejected
Master Raliool despite visible Master Rahool. Added one bounded alternate
neutral-white mask (brightness185 after175), retaining exact name matching.
The saved positive reads Master Rahool with185, the prior z positive still
passes175, and the q1 empty stall fails both. Durable controls:
`captures/rpcs3/analysis/20260910-npc-ocr-controls.json` plus the referenced
positive/negative screenshots. The original ak4 failed summary is unchanged.
The complete fresh runner attempt with this correction is memory-amanda-ak5.

The ak5 repeat failed at its outbound crossing before NPC inspection. The
client reported16, received claim/purge13/14 and Hangar sensor generation5,
then left activity. No error-screen image was taken at that moment; later
world-controller manager0x3073e580 retained numeric error0xae at+0x12c, and
the game returned to title. Do not assume the photographed earlier bird and
this numeric error have the same cause. Durable selected-account trace and
metadata: `captures/rpcs3/analysis/20260910-ak-repeat-error.json`.
The extra test now compares return-preparation membership to hardware1375
byte-for-byte except revision; it passes, as does a live failed-preparation
comparison. Thus malformed preload membership has not been demonstrated.

In-process title restart stalled at Verifying Content and the deterministic
character checkpoint timed out. Stopped the owned native error watch (no hit),
then stopped AK and launched AL with the same custom binary/eager/cache-off
configuration. AL containerPID69254, hostPID2640379. Deterministic setup-al is
running. The prepared error-field hardware watch will be re-armed after
resolving the new manager address; no game functions are called through GDB.

AL setup reached a Plaza current report but remained at black loading with
camera mode5 and opened additional activity connections; following-camera gate
timed out. The hardware error watch was armed during startup (no0xae hit), so
this is not a clean crossing reproduction. Stopped its GDB before stopping AL.
The queued preload/route script exited without performing writes because setup
failed. Reset the owned live-x server after preserving its traces and started
fresh live-am DB/trace directory with identical server flags and binary. Started
AM containerPID70460, same emulator/guest/settings. Setup-am runs WITHOUT GDB;
any future watch attaches only after the in-world gate. No crossing fix has
been inferred from these startup failures.


### September 10, 15:26 Pacific continuation

AM1 reached Amanda, rendered her model and completed the 60-second dwell;
OCR misread Holliday as Folliday. Lanczos enlargement plus a bounded original-
grayscale fallback improves this without fuzzy spelling matching. Saved
Amanda/Rahool positives pass, and the empty Rahool stall remains negative.
The original failed summaries remain unchanged. All 11 Python tests (including
NumPy motion scanning), Go tests and diff whitespace checks pass.

The native 0xae-only world-error watch was active during the AM diagnostic
return. Controller movement was roughly ten times slower than baseline and
required multiple forward inputs, so this is not single-input verification.
The client reported Plaza at1789078980.608295, requested another authority
release at1789078984.924278, then left activity at1789078986.039933. Bird was
photographed. The watch did not fire; world-manager +0x12c and +0x11c read zero
afterward. Thus the prior retained numeric0xae does not establish bird's cause.
Saved screenshot and qualification: captures/rpcs3/analysis/20260910-am-return-bird.json.
Detached the owned GDB, dismissed bird, and deterministic setup-am-second
reached a fresh Tower following camera. Full debugger-free Amanda route
memory-amanda-am3 is running with the corrected OCR.

AM3 completed Amanda's exact-name check via grayscale fallback, then failed
on its single-input return. Photographed weasel, with world-manager+0x12c and
+0x11c both174/0xae. This cleanly distinguishes the later weasel from AM's
photographed bird/zero fields. Evidence: 20260910-am3-amanda-return-weasel.json
and 20260910-am3-return-weasel.png under captures/rpcs3/analysis. The original
error occurs after return snapshot and before a second release/peer-leave.
Legacy peer-leave handling then emits old context58/59/60 and epoch1 after
live116/epoch5; this is downstream of the first failure, not established as its
cause. Stopped the mistaken orbit-relaunch checkpoint (game was at title) and
restarting the owned emulator for a narrower error observation.

AN startup stalled before character selection. Stopped its setup and emulator,
then reset the owned server to fresh live-ao DB and traces, preserving live-am.
AO emulator containerPID73583/hostPID2678654 uses the same custom binary and
settings. No GDB is attached. Deterministic setup-ao passed title, character,
orbit and following-camera gates. Fresh memory-amanda-ao1 is running.
The optional broader/non-stop GDB script was only prepared, not armed.

Fresh debugger-free AO1 also loaded Amanda, passed her exact name and 60-second
dwell, then left on return. Return current1789079751.791463, scene
1789079751.877213, next release1789079752.123805 and peer leave
1789079752.253684. Failure screenshot captured black teardown; retained error
was zero. Fresh-session failure means previous in-process recovery is not a
necessary precondition. Summary: captures/rpcs3/analysis/20260910-ao-fresh-amanda-return-failure.json.

Testing a bounded readiness-order candidate: if referenced solo members are
not ready when the client abdicates, publish their full ready table before
withdrawing the destination sensor owner and granting authority. Existing
separate-preload capture behavior is unchanged. Handler tests now require
readiness before claim in the missing-preload case and pass. Baseline source
and test copies are under ignored run state; do not retain this candidate on
negative runtime evidence. Candidate binary .d1/bin/d1-v2-bubble-ready, fresh
live-ap DB/trace, emulator containerPID74882. Setup-ap followed by
memory-amanda-ap1 tests this candidate without a debugger.

AP1 rejected the early-readiness candidate: outbound and Amanda dwell/name
passed, but return still immediately left after scene. Returned both Go source
and test to the pre-experiment copies; no candidate behavior is retained.
Negative summary: captures/rpcs3/analysis/20260910-ap-early-readiness-negative.json.
Next isolated check is a memory-driver preload wait before its single stick
input, against the original server binary. A temporary probe waits for the
latest client state3 at each waypoint for up to30seconds without extra input.

AQ1 passed BOTH preload waits (state3 before each forward input), but its
return still left after the scene. No preload-wait change is adopted in the
checked-in runner. Evidence: captures/rpcs3/analysis/20260910-aq-preload-wait-negative.json.

AR tests a separate scene-data hypothesis: use the initial Plaza full snapshot
917 on return instead of1410, retaining the live sensor owner generation and
all other baseline handshake behavior. The captured return follows an Amanda
ship claim; its opaque scene differs from the initial one. That difference is
not yet a proven failure cause. Baseline bubble_sensors.go and bubble_test.go
copies are in ignored run state with before-freshscene names. Candidate
.d1/bin/d1-v2-bubble-freshscene built, focused tests pass. Fresh live-ar server,
emulator containerPID77633, setup-ar then ordinary memory-amanda-ar1. Revert
candidate if runtime fails. No debugger or client-code patch is added.

AR1 passed the entire ordinary Amanda/Rahool memory route with snapshot917
on Plaza reacquisition. Both one-input crossings, exact NPC labels, models,
60-second dwells and independent protocol verification passed. Evidence:
captures/rpcs3/analysis/20260910-ar-initial-plaza-roundtrip.json and AR NPC
screenshots. AR2 repeats in the same live activity to test retained state.
The loader now retains only initial scenes917/1110; removed its unused
initial/return selector. No early-readiness or preload-wait experiment remains.

New static/runtime read-only scene framing: consumer0x1df644 reads reset1,
then repeated entry-presence1, schema0x808004b1 key fields32+7+16, payload
bit-length32, and that many payload bits, ending with entry-presence0. Runtime
0x018decbc points to0x01aa9b60 containing handle0x808004b1. This parses all
three captured snapshots to their final0..3padding bits:120/115/120records.
Plaza initial/return have the same120keys, but83payloads differ and20change
length. Thus the exact offending record is still unresolved; do not label the
ship claim as the proven cause. Frame917 resource-key counts: f2d88bd0=2,
40aebf90=34,19d43443=11,8cc31436=73. Hangar1110 has2/34/79for the first
three keys. This offers a record-level minimization path if further failures
remain, without treating the entire scene as an indivisible replay blob.

AR2 also passed in151.3seconds in the same activity, reaching sensor generation3
for both destinations. AR3/AR4 are chained to reach generation5, the generation
of a prior failed outbound repeat. This bounds the additional repeat check;
it is not a long-session stability claim. All Go tests and all11Python tests
pass after the scene-loader cleanup, and diff whitespace checks pass.

Corrected the world-controller diagnostic note: disassembly0x355d54 saves
argumentr3(target stage) inr26, then0x356120 storesr26 atmanager+0x128.
This is the queued target stage, not a timestamp as the prior note claimed.
The errorr4/r25 is stored at+0x12c by0x356128. No diagnostic runtime patch
was made from this observation.

Final AR repeat outcome: AR3 completed both one-forward crossings and both
60-second dwells, reaching sensor generation4/epoch12. Amanda and Rahool
models and names are visible in the retained screenshots. Exact-name OCR
misread Rahool as Rakool/Rakoo!, so the original run correctly remains failed;
protocol.json passed. Offline psm6 on all three OCR variants did not repair
recognition, and no fuzzy matching was introduced. Clarified the runner error
message to request screenshot review instead of asserting NPC absence.

RPCS3 subsequently reported paused and ar-start.out contained the previously
observed NVIDIA rsx::thread null-read fault at0xf0 (PC0x7e4741159852), despite
eager descriptors. The chained AR4 never started; generation5 is NOT verified.
Aggregate evidence is captures/rpcs3/analysis/20260910-ar-repeat-results.json;
the third original summary/protocol and reviewed NPC images are retained in
20260910-ar-third-roundtrip-ocr-failure.json and 20260910-ar3-{amanda,rahool}.png.
Two complete automated passes, followed by a protocol/dwell pass with an OCR
false negative, are the final result. Do not claim four passes or long-session
stability. Luna's Amanda return navigation also remains unreliable.

Stopped owned emulator containerPID77633 through rpcs3ctl.py and verified
no emulator processes/tracked PID. Sent TERM only to owned live-ar serverPID
74018. No model driver or debugger remains active. Preserved all original run
summaries and previous experiments; no staging or commits performed.
