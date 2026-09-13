# Character preview atlas readback

The September 13 residual rainbow chest is caused by lost texture-atlas writes
in Vulkan `cached_texture_section::copy_texture`, independently of the Mac
normalized-depth correction. The same loss reproduces on Linux. Mac exposes
noisy stale contents where Linux often exposes zeros.

## Localization

RenderDoc on Linux and matching Mac attachment/texture dumps locate bad pixels
before the main lighting pass. Linux chest material event 3686 in the front
capture samples the affected atlas rectangle at UV approximately (0.475, 0.310).
The Mac GPU BC1 texture matches all 524,288 bytes read from guest memory, ruling
out the final texture upload as the first corruption point. A fresh shader cache
still reproduces it. NV3089 tracing then identifies the preceding atlas blits.

The confirmed memory range is a linear byte interval. The old readback converts
its first address into X/Y coordinates and crops **every row** at that X. An
interval beginning at x=384 on row zero can contain modified pixels at x=192
on subsequent rows. Those pixels are incorrectly omitted from GPU readback and
can be lost when the cached image is replaced.

The fix reads full intersected rows into the DMA buffer, keeping the existing
vertical clipping. It expands only the local readback range; `imp_flush()` still
uses the original confirmed range for guest writeback. No game-specific shader,
texture address, MoltenVK change, or shader-cache variant is needed.

Patch: `patches/rpcs3/vulkan-preserve-pitched-readback-rows.diff`, against RPCS3
`8c36f4a682cb985e93f5d4c8dbc7862625c7a4dd`. It is independent of the existing
Tower depth-readback patches.

## Reproduction

`tools/rsx_blit_pitch_repro/` is a standalone PSL1GHT test with synthetic tiles,
no shaders or game assets. It assembles seven rectangles at pitch 2048:

| Tile | X | Y | Width | Height |
| --- | --- | --- | --- | --- |
| 0 | 0 | 0 | 192 | 96 |
| 1 | 192 | 0 | 192 | 48 |
| 2 | 192 | 48 | 128 | 64 |
| 3 | 320 | 48 | 128 | 64 |
| 4 | 384 | 0 | 96 | 48 |
| 5 | 0 | 128 | 192 | 96 |
| 6 | 192 | 128 | 128 | 64 |

Original Mac and Linux lose all 8,192 pixels of tile 2 and the left 4,096 pixels
of tile 3. The corrected Mac build passes all 131,072 atlas pixels. All three
simpler controls pass before and after, including pixels outside their copies.
An independent Python verifier checks the output bytes. The final Mac binary
was rebuilt after removing this investigation's temporary probes and passes
the same verifier. Linux with the fix and physical PS3 were not run for this
test.

Live headless Mac validation also passes: the inventory chest is clean at entry,
during eight alternating five-second rotation sweeps, and after a 30-second
idle hold. Each screenshot requires a fresh write timestamp. The old preview
shader patch is disabled throughout. The first trial stalled after its initial
frame; its stale rotation images were excluded, and the clean restarted run
provides the successful live evidence.
An additional Tower regression attempt disconnected with `baboon` during
loading; it did not yield an in-world comparison. The previous depth fix remains
in the build, but its Tower appearance was not revalidated in this run.

Durable evidence: `captures/rpcs3/analysis/20260913-preview-atlas-readback/`.
Chronology: `progress_logs/2026-09-13-macos-preview-pipeline-fix.md`.

The preview's generally dark lighting remains a separate limitation. The old
July shader workaround is disabled in these runs; its feedback-loop hypothesis
does not explain this proven atlas loss. Force CPU Blit restored the missing
tile but regressed overall shading, so it remains disabled.
