# September 20, 2026 — native timing patch and wall-clock trials

Implemented an experimental three-write RPCS3 YAML patch and automated
wall-clock comparison tools. This is **not a validated 60 FPS gameplay mod**.
The available fallback machine could run the inventory above 30 FPS, but
could not sustain 30 FPS in the Tower. Full movement/interpolation validation
therefore remains open.

## Deliverables

- `patches/destiny/60fps_experimental_patch.yml`: keyed bootstrap and original
  01.24 entries. Original entry verified offline, bootstrap tested live.
- `tools/rpcs3_timing_trial.py`: bounded pad inputs at t=2 seconds, 0.2-second
  screenshots, 0.01-second timing/pose telemetry; records actual timestamps,
  missed deadlines, inputs, patch bytes and non-secret Core/Video settings.
- `tools/rpcs3_timing_compare.py`: matching-parameter comparisons, configuration
  diff, tick/presentation/movement metrics, wall-clock image pairs and differences.
- `tools/test_rpcs3_timing_compare.py`: independent synthetic checks for sequence
  wrap, yaw wrap and distinguishing skipped buffers from observed flips.
- `tools/rpcs3_headless_xorg.py`: isolated GPU-backed headless NVIDIA Xorg;
  rejects existing displays, records owned PIDs, cleans up failed startups.
- Current findings in `notes/rpcs3-60fps-re.md`, usage in `tools/README.md` and
  `patches/destiny/README.md`.
- Compact durable evidence under `captures/rpcs3/analysis/60fps-20260920/`.
  These are emulator-derived results, not PS3 hardware traffic captures.

## Images and native-patch verification

Live image: `EBOOT.1.24.signon8443.signedmanifest.elf`, SHA256
`81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c`,
PPU `16bfd19e9cba9a54ef537362c565c6b22e70b07a`.
Existing bootstrap provenance:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
No new ELF rewrite was made; the timing changes use RPCS3's native patch engine.

Original image: SHA256
`e7f100b38bbaf6c23f71b390fdb103d31b427187c38dcfbd47e09c94c4a44206`,
PPU `ac58999f254e8d9dc817426c8c84b068ee8caaea`.
Recomputed PPU hash using program-header fields and PT_LOAD contents, and
verified each original byte range before adding its separate YAML entry.

Writes:

- `0x002bb3e4`: `3c6041ad` → `3c6040a0`.
- `0x002bb3f0`: `60697777` → `60690000`.
- `0x01899a1c`: `01` → `00`.

The first pair builds float 5 ms instead of 21.6833 ms in the scheduler
constructor. The byte enables the existing elapsed-time accumulator instead
of overriding it with one tick per rendered frame. Nominal interval, 30 Hz
substep, scheduling mode and GCM ownership/age handling remain unchanged.
Runtime readback confirmed the three native writes and the resulting heap
configuration; patch application was also visible in RPCS3 logs.

One initial native-patch attempt was ignored because the arbitrary filename
was not auto-loaded. The working install is `patches/NPUB31202_patch.yml`, with
its named patch enabled in `patch_config.yml`. Corrected the repository README
rather than propagating the arbitrary `_patch.yml` naming advice.

## Host and environment work

A7950X lost SSH access during an emulator boot after available memory fell to
about 1.6 GiB. It still failed SSH banner exchange on retries at approximately
20:43, 21:02 and 21:12 UTC. The user's requested delayed retry was performed.
Its trial container may still exist; its state and cleanup cannot be verified
until access returns. Do not assume the host was cleaned up.

A3950X had only our one live RPCS3. Other apparent high-CPU RPCS3 entries were
zombies with no resident memory; their displayed CPU percentages were historical.
The host had roughly 48 GiB available RAM, and the trial had no CPU quota or
throttling. No unrelated VM, Ghidra service or old container was killed.

Used owned container `d1-60fps-20260920`, custom RPCS3 0.0.42-19737 from the
existing paired-test build, PPU/SPU LLVM, RTX 2060 SUPER, private overlay
profile, local RPCN, disposable DB and one seeded level-2 Titan. The container
has an 8 GiB memory limit. Both comparison arms use the same Sept 18 server
binary, revision `9e9831aeac0d603e2dbed9cf9e7bd4dbf6fde7d5`.
A current local Go build failed for lack of Mac disk space; no claim is made
that the old binary represents the current dirty source tree.

Initial Xvfb trials rendered the Tower around 13 FPS. Linux perf isolated a
large presentation-copy cost in `VKGSRender::flip` → WSI present → NVIDIA →
`xcb_put_image` → socket writes/copies. Vulkan was using the NVIDIA GPU, but
the Xvfb presentation path still imposed this cost.

Installed Xorg only inside the disposable container and supplied matching host
NVIDIA 535.288.01 Xorg modules. Started an isolated display :100 at 1280x720,
with `AllowEmptyInitialConfiguration`, `UseDisplayDevice None`, and GPU
`PCI:16:0:0`. GPU clocks/power settings were not changed. The same patched title
screen improved from about 34 to 66 FPS. The reusable helper was then tested
by replacing only the manually started display/WM before the stock A/B boot.

Final paired settings include Frame limit Infinite, Second Frame Limit 60,
Vblank Rate 60, normal clock scale, LLVM/LLVM, Vulkan, WCB/RCB on and accurate
RSX reservations off. Core/Video snapshots compare equal for every pair.
The original profiles and other containers were not changed.

## RE and negative probes

Read-only headless Ghidra and PPC assembly extended the prior camera trace.
`0x0032fb14..0x0032fb24` calls `0x00737928` with published tick count, real
frame elapsed and substep elapsed; caller checks the first-frame flag.
This does not yet establish interpolation on zero-tick rendered frames.

With emulator Frame limit Off, completed-buffer sequence numbers advanced
near 60/sec but observed flip requests stayed near 30/sec. A read-only host
RSX flip-index check independently confirmed about 30 actual flips/sec.
Do not use the completed-label sequence alone as an FPS metric.

Lowering GCM age 4→2→0, raising VBlank rate 60→120, trying a different GCM
mode, and changing nominal/phase intervals did not establish a better result.
These were isolated diagnostic memory probes and were reset on subsequent
native-patch boots; none are part of the shipped prototype. Doubling nominal
rate would also alter the accumulator's tick budget and is not the design.

An early HLE-GCM explanation was rejected after runtime inspection showed
RSX `isHLE=0`: this game uses the firmware GCM path. Import stubs require signed
low-half address handling; corrected OPDs led to firmware SetFlipImmediate
`0x01ed1fb8` and SetFlipMode `0x01ed1db0`. No firmware patch was made.
`sys_rsx` Display Queue posts an extra VBlank event with the emulator's
Infinite limiter setting, explaining why it differs from Off here.

## Measurements and invalid trials

See the durable JSON summaries for exact values. Cursor: stock 30.26 versus
patched 45.49 observed flips/sec, with clocks near 30 ticks/sec in both.
Equal 0.6-second inputs reach approximately the same cursor location. The
existing cursor locator confused armor/stat graphics with the cursor, so the
report deliberately uses visual comparison rather than false pixel precision.

In the Tower, stock renders about 21 FPS and advances about 21 ticks/sec;
patched renders about 19 FPS but advances about 30 ticks/sec. Clean-repeat
turn angles are 0.30678 versus 0.30903 rad; jump peaks 1.39220 versus 1.38637
world units. Walk distances 7.45 versus 10.05 units are **not** a 30-vs-60
speed comparison: the baseline game clock is already slowing down, and the
patched character reaches stairs. Full in-world validation needs a faster host.

All retained action trials hit the requested screenshot cadence: 40 frames/8s
or 25 frames/5s, with capture work under 94 ms and bounded controller leases.
Early ImageMagick trials missed that cadence and were excluded. A title trial
that overlapped menu automation was explicitly marked invalid. A stock jump
that overlapped perf sampling was also excluded; all three stock world actions
were repeated after guarded position/physics/yaw restoration to natural spawn.
Only measured local-player transform and view state were restored; no mission,
enemy, health or objective state was changed for these comparisons.

## Validation and cleanup

Three focused comparison unit tests passed; all four new Python files compiled;
`git diff --check` passed. The Xorg helper, both measurement scripts and native
patch were exercised live. No push or unrelated Go changes were made.

Stopped the owned RPCS3 on A3950X and confirmed no live emulator remained in
its profile. The owned container was then stopped, including its server,
RPCN and display. Raw private run state was archived on that host under
`/home/nickgregory/d1-60fps-20260920-evidence/run-state` (parent mode 0700).
Only the small non-secret derived summaries/image are in the repository.
A7950X cleanup remains unverified because SSH is unavailable.
