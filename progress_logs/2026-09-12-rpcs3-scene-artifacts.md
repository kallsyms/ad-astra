# 2026-09-12 RPCS3 scene artifact investigation

## Baseline and provenance

Investigating the green/red horizontal strip on Steppes spawn and the bright
rectangle in the Dark Within Lunar Complex corridor. Remote runtime is
`d1-bubble-20260910b` on `a7950x`, custom RPCS3 base `8c36f4a68`.
Original `/run/bin/rpcs3` SHA256:
`4e8bd1020965cb16fbced0326bc745af007c7ed02e6309d8744b7ed965cca6cd`.
Game patch provenance:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
No new game patch is involved. The copied Dark Within DB and diagnostic builds
are isolated under ignored run state; the original remote binary is preserved.

Upstream PR19190 (nv0039 image interleaving) is already included. The actual
remote nv0039.cpp matches base 8c36f4a68 after normalizing CRLF, including the
column-count stride loop and stride-aware read/write ranges. Matching baseline
build output was checked against the deployed executable hash.

## GPU evidence (investigation ongoing)

RenderDoc1.46 successfully captured the live Steppes artifact. Ubuntu's1.18
failed at launch and was removed. Native RPCS3 RRC replay produced shader
failures/black frames and is not used as visual validation.

In the live Vulkan frame:

- Draw24489: normal HDR scene,1024x624 RGBA16F, resource11548.
- Draw25133: renders a128x78 BGRA8 screen-effect mask, resource147348.
- Copy25377: copies that full mask to resource122174.
- Copy25379: overwrites destination x0,y42,width120,height8 with LUT-colored
  data from resource76201.
- Draw25392: combines the scene with the corrupted128x78 mask, enlarging the
  bad row into the visible screen strip.
- Resource76201 was uploaded from a buffer in the same frame at25327. Thus
  this is not proven to be stale GPU data: CPU upload, cache lifetime, write
  ordering, and overlapping emulated ranges require investigation.

The full RDC remains ignored remote diagnostic state because it contains game
resources and is large. These event numbers describe that specific capture,
not persistent resource identities or a game-specific fix criterion.

A scratch-buffer reuse candidate was visually negative and reverted in the
remote build source. A dimension-gated merge logging probe is being tested;
it is diagnostic only, not a proposed fix.

### Merge probe and settings trial

A live merge probe identifies two framebuffer sources for the bad mask:
`0xcf8bc400..0xcf8c5fff` (128x78, pitch512) and the newer-tagged
`0xcf8c1800..0xcf8c27df` (120x8). The latter lands42rows into the mask.
The Vulkan memory barrier can initialize an invalid alias from CPU memory and
call on_write with a fresh timestamp during lookup, before merge ordering.
A candidate rejects ready but invalid prior surfaces before that barrier;
validation remains pending.

Original binary with only Read Color Buffers disabled is NOT a workaround:
the strip becomes black/green and the scene becomes overexposed/corrupted.
It still completes the five-hop corridor route. RCB was restored afterward.
Baseline corridor screenshots did not reproduce the user's intermittent bright
rectangle, so a clean still alone is not proof that the second issue is fixed.

The ready-but-invalid candidate did not remove the Steppes strip. Its corridor
recording is visually clean at1Hz sampling, but that alone is inconclusive
because baseline stills were also clean. The next candidate extends the existing
write_through exclusion from transfer reads to shader reads; it targets surfaces
already flagged erase_bkgnd with no inheritance sources. The original binary is
also being checked with Strict Rendering Mode and Strict Texture Flushing on.

Original binary with RCB restored and both Strict Rendering Mode and Strict
Texture Flushing enabled produces severe green/white orbit corruption. The
menu flow fails its Solar System checkpoint, remaining in orbit; this is not
an in-world strict-settings comparison and does not isolate the two options.
Both options were restored to false before the next candidate run. Async
compilation and queue scheduling have not been independently A/B tested.

### Two distinct cache cases

The CPU-only exclusion removes the strip at Steppes spawn with baseline
RCB/WCB and async options retained. However its corridor video contains the
second artifact: a bright rectangle x0..800,y360..645 in1280x720 output.
At video frame1574 (52.467s), the normally dark wall becomes bright diffuse
color inside that exact rectangle. Frame-by-frame luma analysis of ROI
x20,y365,w650,h200 finds26frames aboveYAVG100 after27s in this recording.
The ready-invalid-only candidate's corresponding recording has zero such
frames after27s, while its Steppes strip remains visible. Thus both checks
are being combined; the earlier1Hz montage was insufficient to catch these
brief flashes. The combined build hash (after waiting for linking to finish):
`207da5fab6317a9b30aee00abc1ff00c591cd2745c8e54ff5914d75486054c7b`.

The second strip-only run (without diagnostic logging) reproduces44bright
frames among1247frames after the interior checkpoint (about41.6s). This is a
stronger control than the original montage. The combined build's automated
menu selection missed twice; screenshots showed normal orbit/Director
rendering. Manual controller corrections selected The Dark Within, and the
same guarded five-hop replay is used after load. No graphics or game patch
was changed during that menu recovery.

The combined candidate is NEGATIVE for the second artifact:135bright frames
among1634frames after the indoor checkpoint. A tutorial popup was visible at
spawn and later dismissed, so timing/state differ, but the artifact definitely
remains. The tracked patch retains ONLY the verified CPU-only shader-read
exclusion. The ready-invalid-before-barrier guard is not established as a fix
and is removed. Next: live RenderDoc capture of the indoor glitch.

### Shader-mode A/B

Four indoor RenderDoc frames and30automatically screened capture thumbnails
were clean. A30s screen recording with RenderDoc attached but not capturing
also had0bright frames among917(max ROI YAVG44.054). GPU capture changes
timing; these clean frames do not prove a renderer fix.

With the strip-only build428fca66 and **Legacy Recompiler (single-threaded)**,
RCB/WCB on, strict modes off, no RenderDoc, the indoor interval has **0bright
frames among1640**, max ROI YAVG30.9421. The async strip-only control had44/1247.
`VKDraw.cpp` explicitly skips draws when `load_program()` returns false;
`VKGSRender.cpp` requests pipelines asynchronously in ordinary async mode.
Waiting for compilation is therefore a behaviorally supported workaround for
this missing-lighting artifact. No async-memory-manager change was tested.

The smaller cache guard alone does not remove the Steppes strip in synchronous
mode. The next trial uses both cache guards with synchronous compilation;
this combination is not yet verified at this point in the log.

Both lookup guards plus synchronous shaders still show the strip. The earlier
strip success is limited to async runs; this is not a complete strip fix.
The next candidate targets `vk::render_target::memory_barrier` itself:
`initialize_memory` on a read was followed by `on_write(get_shared_tag())`,
which promotes old CPU backing to a fresh GPU-write timestamp. Preserve the
previous write tag for reads using `on_write(0, ...)`, retaining fresh tags
for write accesses. This also reaches nested inheritance reads that a top-level
lookup guard can miss. The CPU-only exclusion remains; the ready-invalid
lookup guard is omitted.

## Final verified result

The read-timestamp fix plus CPU-only exclusion, with synchronous shader
compilation, removes the Steppes strip and yields **0bright frames among1661**
after the Lunar Complex checkpoint (max ROI YAVG30.6163). The five-hop route
passes and includes about55s of indoor observation. Visual spawn and corridor
review supplement the frame metric. The tracked patch is
`patches/rpcs3/rsx-preserve-render-target-read-timestamps.patch`; it applies
cleanly to the preserved Linux baseline and exactly reproduces both built
source files. Python compile checks and five-hop route validation pass.

The rejected ready-invalid lookup guard is NOT in the final patch. No scratch
buffer, shader rewrite, game ELF, or async-memory-manager change is included.
The final binary hash is
`1414baa4cc8188fc6c9f226f0cc9d32f72045b41c8a2ab9c379e22ed98b7ba34`.
It is installed at the runtime's `/run/bin/rpcs3`, with the original binary
backed up, and persisted with its patch under the host's
`/home/nickgregory/d1c/artifacts/graphics-20260912/`. The five tested graphics
settings are persisted to the host config with a backup. The emulator and
owned v2 server are stopped; the build container is stopped after work.

Durable evidence and metadata:
`captures/rpcs3/analysis/20260912-graphics/`.
Current source-of-truth summary: `notes/rpcs3-scene-artifacts.md`.
A new reusable route is `tools/input_examples/routes/dark_within_graphics_check.json`.
The local final video is
`.d1/runlogs/graphics-steppes-20260912/graphics-fixed-steppes-to-lunar-complex.mp4`;
the small tracked images and JSON carry the durable validation evidence.
