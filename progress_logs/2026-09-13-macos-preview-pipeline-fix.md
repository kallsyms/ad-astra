# 2026-09-13: ongoing Mac preview pipeline investigation

User requested diagnosis and a code fix for the residual rainbow preview using
the Linux/Mac stage comparison technique from the Tower correction.

Working data: `.d1/runlogs/macos-preview-fix-20260913/`. Mac remains headless.
Same custom RPCS3 source/build and local-server ELF as the Tower comparison;
manifest:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
No new production fix established yet. Temporary `VKDraw.cpp` changes rearm GPU
dumps when the destination path changes and allow target/texture-mask/draw
selection; its pre-task snapshot is preserved in the run directory.

Initial live Linux preview RenderDoc capture:
`/tmp/RenderDoc/rpcs3_2026.09.13_13.59_frame3480.rdc` inside the existing
a7950x container `d1-bubble-20260910b`. Main lighting is event 1006. Raw input
05 (albedo, resource 11902) already has a multicolored chest; normal input 00
(resource 36705) has a comparatively uniform chest. Linux's final black chest
is therefore not sufficient ground truth for correct material rendering.

Mac matching main pass: draw 131, FP guest offset 0x0dd8d1c0, seven texture slots
0..6. Slot 3 is normal buffer 0xce540000; slot 4 is albedo 0xce8e0000. Both
have noisy chest content, and the final image retains the rainbow. This locates
a Mac-specific difference before the main lighting pass. Do not assume the
old feedback-loop theory alone explains this residual symptom.

Most preview material rendering is cached while idle. The first Linux capture
only has two later MRT draws; pixel history for the chest normal is empty.
Mac trace during rotation instead shows the main material draws numbered 0..34
with target=19 (two MRTs), followed by effects draws 35..38. Dynamic shader
offsets change across ring buffers, so match draw numbers/texture state rather
than assuming a permanent guest FP address. A second Linux single-frame capture
landed in a postprocessing segment. Four consecutive captures during rotation
were then obtained as `rpcs3_2026.09.13_14.16_frame3198.rdc` through frame3201.
Their action lists are being inspected to find the material writers.

The preexisting Mac shader cache was preserved by renaming `shaders_cache` to
`shaders_cache.before-preview-fix-20260913` under the signedmanifest ELF cache
directory. A fresh-cache run is in progress to rule out stale experimental
material shaders before interpreting a code change as a fix.

### Material texture narrowing

A new rotating Linux capture, frame 3257 at 14:25, contains the front-facing
material draws at the end of the frame. Pixel history at (500,180) in the normal
target identifies event 3686 (338 indices) as the final chest-panel writer.
A SPIR-V output substitution exposing tc3 yields UV approximately (0.475,0.310).
The color texture has black/noisy rectangular regions at those coordinates.
Mac material draw 20 uses the same atlas; a PINE read of all 524,288 BC1 bytes
matches the GPU readback exactly. Most atlas detail matches Linux exactly;
several rectangles are zero-filled on Linux and contain apparent float data on
Mac. Thus a bad shader calculation or a corrupt Vulkan upload is not sufficient
to explain this symptom. Investigating prior texture construction/copies next.
Fresh-cache Mac still reproduces, and the original cache was retained separately.

All current probes/evidence remain in the ignored run directory
`.d1/runlogs/macos-preview-fix-20260913/`; this is ongoing work, not a fix claim.

The first copy trace (NV0039) shows no writes to local texture allocations below
0xcb000000 during character/orbit/inventory loading. The relevant texture
allocation in this run is 0xc5bf5600; all 524,288 bytes stay identical across a
rotation. Instrumenting NV3089 next. The BC1 noise is stable data, not a
per-frame accumulation in this atlas.

### Standalone reproduction and precise candidate

`tools/rsx_blit_pitch_repro/main.c` version 2 copies seven synthetic colored
tiles using the observed atlas rectangle arrangement. The original Mac behavior
loses 12,288 pixels: all 8,192 in tile 2 and the left 4,096 in tile 3. Three
simpler copy controls pass. The first candidate (`dma_sync(real_pitch !=
rsx_pitch)`) does not fix the game and has been removed; its simple controls
passed with and without it. Do not present it as a fix.

The new candidate targets `cached_texture_section::copy_texture`: its old
confirmed-range conversion takes the first row's X offset (384 in this test)
and crops every row at that X, dropping valid modified pixels to its left on
later rows. The confirmed interval is linear, not rectangular. The candidate
reads whole intersected rows into the DMA buffer while `flush()` retains the
original confirmed writeback range. Building and validating this candidate now.

Force CPU Blit restored the missing chest tile in a raw BC1 atlas dump, but also
regressed the overall preview to red/overexposed. That flag was restored to false;
it is a diagnostic comparison, not the proposed solution.

### Confirmed readback correction

The full-row candidate passes the standalone atlas with zero mismatches in all
131,072 pixels. Original Linux reproduces exactly the original Mac loss:
12,288 pixels, all of tile 2 plus the left half of tile 3. An independent Python
verifier checks all atlas/control output bytes, including untouched areas.
The clean upstream patch is
`patches/rpcs3/vulkan-preserve-pitched-readback-rows.diff`; application against
`8c36f4a682cb985e93f5d4c8dbc7862625c7a4dd` was checked in a temporary fixture.

All temporary changes made here to VKDraw.cpp, nv0039.cpp, nv3089.cpp and
VKTextureCache.cpp were restored byte-for-byte to the pre-task snapshots.
Only the intended VKTextureCache.h change remains from this investigation.
The custom Mac target rebuilt successfully after this cleanup and passed the
standalone verifier again. Existing unrelated emulator changes were preserved.

The first corrected live inventory frame has no rainbow chest. That run then
stopped producing fresh native screenshots; eight copied "rotation" images
were stale and are **not** valid rotation evidence. They remain only in the
ignored run directory. A process sample shows the RSX thread yielding in
`rsx::thread::on_task`, not executing atlas readback. This does not establish
the cause of the stall. Restarted with the clean build and a validation helper
that requires screenshot modification-time advancement at every checkpoint.

Durable synthetic results, independent verifier JSON, source/build hashes and
selected game screenshots are under
`captures/rpcs3/analysis/20260913-preview-atlas-readback/`.
Current explanation: `notes/rpcs3-preview-atlas-readback.md`.

### Clean live validation

The restarted clean build reached the same Titan inventory. Eight alternating
five-second right-stick sweeps at +/-0.4 passed, with screenshots taken while
the stick was held; the final 30-second idle frame also remains clean.
The character visibly changes orientation, and every checkpoint records a
new screenshot timestamp. No rainbow or increasing red saturation is visible.
Durable `mac-live-validation.jsonl`, the exact helper, initial/rotated/eighth
sweep/idle screenshots, and the fresh-cache before image are in the evidence
directory above. Overall armor remains dark; this is not a claim that all
preview lighting now matches physical hardware.

The optional post-validation Tower launch reached fly-in and then `baboon`
before entering the world. Therefore this run does not provide a new Tower fog
regression screenshot. The prior depth source/scale fix is untouched. No server
changes were made to chase this unrelated activity-loading failure.

Cleanup: stopped the task-owned Mac emulator and both local comparison servers;
the Linux emulator had already exited. Disabled the exact headless marker by
renaming it to its dated `.disabled-20260913-preview-atlas-readback` name.
Force CPU Blit is false, shader-rewrite markers are absent, and temporary probes
from this investigation are removed. The rebuilt local binary retains the fix.
The upstream patch apply check, Python verifier/compile checks, and focused
documentation whitespace check pass. No Go/server changes or commits were made
for this graphics investigation.
