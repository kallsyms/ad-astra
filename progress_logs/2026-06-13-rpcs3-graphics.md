# 2026-06-13 RPCS3 Graphics Settings Probe

Goal: fix the obvious Destiny 1 RPCS3 renderer corruption visible on the
orbit/home-screen ship. The prior known setting was `Video: Write Color Buffers
= true`, which changed the 3D output from mostly black/missing to visible but
still rainbow-torn.

## Setup

- Server: v2 server with `tower-solo-gold`, HTTPS `127.0.0.1:8443`, main BAP
  `127.0.0.1:10000`, activity BAP `127.0.0.1:30001`, STUN split on
  `127.0.0.2`, and world UDP `127.0.0.1:3074`.
- Client: RPCS3 custom build from `.d1/rpcs3-src`, booting
  `EBOOT.1.24.signon8443.signedmanifest.elf`.
- Test flow:
  `.d1/runlogs/rpcs3-graphics-20260613-ship/select_titan_to_orbit.yml`.
- Baseline config snapshot:
  `.d1/runlogs/rpcs3-graphics-20260613-ship/config-before.yml`.

Tracked visual evidence:

- `captures/rpcs3/graphics/20260613-ship-rendering/orbit-wcb-only-corrupt.png`
- `captures/rpcs3/graphics/20260613-ship-rendering/orbit-wcb-rcb-fixed.png`
- `captures/rpcs3/graphics/20260613-ship-rendering/post-launch-wcb-rcb-still-corrupt.png`

## Results

Baseline, WCB only:

- Config: `Write Color Buffers: true`, `Read Color Buffers: false`.
- Artifact: `.d1/runlogs/rpcs3-graphics-20260613-ship/baseline/`.
- Result: orbit/home ship rendered, but the model was translucent/rainbow-torn.

Minimal fix, WCB + RCB:

- Config: `Write Color Buffers: true`, `Read Color Buffers: true`.
- Artifact: `.d1/runlogs/rpcs3-graphics-20260613-ship/rcb/`.
- Result: orbit/home ship became solid and normally shaded. This is the local
  config now applied in `~/Library/Application Support/rpcs3/config.yml`.
- Follow-up launch from the same orbit state showed the launch panel/orbit ship
  remained good, but the later fly-in and Tower scene still rendered corrupt.

RCB plus depth read/write:

- Config: WCB + RCB + `Read Depth Buffer: true` + `Write Depth Buffer: true`.
- Artifact: `.d1/runlogs/rpcs3-graphics-20260613-ship/rcb-depth/`.
- Result: orbit remained good, but the run was slower and the post-launch
  fly-in/Tower corruption looked unchanged.

RCB plus framebuffer aliasing preference:

- Config: WCB + RCB + `Framebuffer Aliasing Heuristic Bias: Prefer Color`.
- Artifact: `.d1/runlogs/rpcs3-graphics-20260613-ship/rcb-fb-color/`.
- Result: orbit remained good, but post-launch fly-in/Tower corruption looked
  unchanged.

Broad accuracy combo:

- Config: WCB + RCB + depth read/write + strict rendering + CPU blit + RSX
  memory tiling + framebuffer aliasing `Prefer Color` + FIFO reordering
  disabled.
- Artifact: `.d1/runlogs/rpcs3-graphics-20260613-ship/accuracy-combo/`.
- Result: worse. Orbit gained a large grey/magenta framebuffer band. Aborted.

RCB plus CPU blit:

- Config: WCB + RCB + `Force CPU Blit: true`.
- Artifact: `.d1/runlogs/rpcs3-graphics-20260613-ship/rcb-cpu-blit/`.
- Result: not useful. It changed character-select/cursor behavior enough that
  the normal click flow failed, and direct Cross did not advance from character
  select in this run. Aborted.

## Current Config

Final local RPCS3 graphics state after this pass:

```yaml
Video:
  Write Color Buffers: true
  Read Color Buffers: true
  Read Depth Buffer: false
  Write Depth Buffer: false
  Force CPU Blit: false
  Handle RSX Memory Tiling: false
  Framebuffer Aliasing Heuristic Bias: Auto
  Disable FIFO Reordering: false
  Strict Rendering Mode: false
```

Current interpretation:

- The orbit/home-screen ship corruption was a missing read-back/framebuffer
  feedback path. `Read Color Buffers` is the minimal fix, and it should stay on
  with `Write Color Buffers`.
- The later fly-in/Tower corruption is separate. It was not fixed by depth
  buffer read/write or framebuffer aliasing preference, and broad accuracy
  settings regressed orbit output. Next useful work is likely a narrower RSX
  capture/emulator investigation of the post-launch scene rather than more
  blind config toggling.

## Addendum: 2026-06-20 Tower Texture-Cache Experiments

Goal: fix or narrow the Tower fly-in/world corruption after the WCB+RCB config
made orbit render correctly. All runtime tests used the deterministic Tower
launch flow:

- `uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_tower_launch_panel.yml`
- `uv run tools/rpcs3ctl.py flow tools/input_examples/wait_tower_post_launch.yml`

The local server runs used the v2 server, `tower-solo-gold` replay defaults,
local HTTPS certs under `.d1/certs/capture-local/`, STUN split on
`127.0.0.2`, and world UDP on `127.0.0.1:3074`. Native RPCS3 logs were copied
from `~/Library/Caches/rpcs3/RPCS3.log` into each run directory.

Important run artifacts:

- `.d1/runlogs/graphics-tower-20260620-220620/`: baseline diagnostics. The
  fly-in still had the black plane and rainbow/scrambled ship. The sampled
  ranges were `0x341bf000..0x3442efff` as `X32_FLOAT` (`0x9c`) and
  `0x3442f000..0x3469efff` as `Y16_X16_FLOAT` (`0x9f`), while cached transfer
  targets were ARGB8 (`0x85`) DMA/blit sections.
- `.d1/runlogs/graphics-tower-20260620-221519/`: disabling the DMA null-region
  path for the two ranges did not fire and did not change the visual result.
- `.d1/runlogs/graphics-tower-20260620-222423/`: disabling null blit targets
  for the two ranges did fire, changing the cached context from DMA (`0x10`) to
  blit destination (`0x4`), but the visual remained corrupt.
- `.d1/runlogs/graphics-tower-20260620-223243/`: added range/lookup diagnostics.
  The cache contained clean float candidates, but the shader read path still
  missed/recreated them.
- `.d1/runlogs/graphics-tower-20260620-224225/`: added fast-lookup diagnostics.
  `0x341bf000` could exact-hit after a shader-read upload, but `0x3442f000`
  only exact-hit before later invalidations. Repeated requests still saw cache
  mismatches against ARGB8 blit destinations.
- `.d1/runlogs/graphics-tower-20260620-225725-formatdst/`: forced blit
  destination format by range (`0x341bf000 -> 0x9c`,
  `0x3442f000 -> 0x9f`) and rejected stale ARGB8 blit destinations. This
  removed the initial fast-copy fallback and produced exact hits for both
  ranges, but the 25s/45s post-launch screenshots still showed the black plane
  and corrupted ship.
- `.d1/runlogs/graphics-tower-20260620-230528-reuseshaderdst/`: additionally
  allowed matching float `shader_read` sections to be reused as blit
  destinations for those two ranges. This fired for both ranges. The run was
  visibly better: 45s reached the `TOWER PLAZA` loading/title screen, and an
  extra delayed screenshot showed live HUD/radar, but the world remained mostly
  overbright/flat blue-white with sparse geometry.
- `.d1/runlogs/graphics-tower-20260620-231420-reuseshaderdst-depth/`: retested
  the shader-read reuse build with `Read Depth Buffer` and `Write Depth Buffer`
  enabled. This regressed performance and visuals: the 45s screenshot was
  nearly black at sub-1 FPS. The prior WCB+RCB-only config was restored after
  this run.

Current local RPCS3 config after cleanup:

```yaml
Video:
  Write Color Buffers: true
  Read Color Buffers: true
  Read Depth Buffer: false
  Write Depth Buffer: false
  Force CPU Blit: false
```

Current source changes in `.d1/rpcs3-src` are experimental diagnostics and
range-scoped texture-cache behavior in
`rpcs3/Emu/RSX/Common/texture_cache.h`:

- `d1_tower_graphics_range()` and matching format helper for `0x341bf000` and
  `0x3442f000`.
- diagnostics for DMA flushes, upload lookups/misses, range lookups,
  fast-lookup candidates/returns, and blit target decisions.
- range-scoped disabling of null blit targets.
- range-scoped blit destination format override to `X32_FLOAT`/`Y16_X16_FLOAT`.
- range-scoped reuse of matching float `shader_read` sections as blit
  destinations.

Current interpretation:

- The two large float ranges are real participants in the post-launch
  corruption, and ARGB8 transfer-target reuse was wrong for this scene.
- The shader-read reuse experiment is the first one that changed scene
  progression materially: Tower HUD appears, but the 3D scene remains
  overbright/flat, so the fix is incomplete.
- Depth read/write is still not the answer on this custom macOS build.
- Later logs still show alternating cache mismatches on `0x341bf000` between
  expected `0x9c` and cached `0x85` shader-read sections after the Tower world
  starts compiling/drawing more programs. The next useful emulator-side probe is
  to identify which upload/write path creates those later ARGB8 shader-read
  sections for the same range, rather than adding broader config toggles.

### Follow-up: late ARGB8 shader-read creator, 2026-06-20

Added targeted diagnostics around the direct CPU texture upload path in
`upload_texture()` and the Vulkan `create_new_texture()` boundary. The broad
float diagnostics were then capped lower and given a separate ARGB8 budget so
late `0x85` requests would not be hidden by the early `0x9c`/`0x9f` traffic.
All tests again used:

- `uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_tower_launch_panel.yml`
- `uv run tools/rpcs3ctl.py flow tools/input_examples/wait_tower_post_launch.yml`

Run artifacts:

- `.d1/runlogs/graphics-tower-20260620-232746-uploadpath/`: first upload-path
  diagnostic run. The launch flow succeeded, but the post-launch screenshots hit
  a `baboon` disconnect screen instead of Tower, so this run is not a visual
  comparator.
- `.d1/runlogs/graphics-tower-20260620-233632-argb8create/`: useful diagnostic
  run. The 45s screenshot still showed the black fly-in plane, and the delayed
  screenshot still showed the overbright/flat Tower world. The log identified
  the late ARGB8 creator: at `RPCS3.log:90972..90974`,
  `create_new_texture()`/direct upload created a shader-read section for
  `0x341bf000..0x3442efff` with `req_fmt=0x85`, `size=1024x624`,
  `pitch=4096`, and `ctx=0x1`. Later entries repeatedly reused that ARGB8
  section. No equivalent late `0x85` direct upload was found for
  `0x3442f000`; that range stayed on the `0x9f` path.
- `.d1/runlogs/graphics-tower-20260620-234510-argb8asfloat/`: guarded
  experiment forcing only direct uploads of `0x341bf000` from ARGB8 (`0x85`) to
  `X32_FLOAT` (`0x9c`) for `1024x624`/`pitch=4096`. This is not viable: the game
  crashed before character select with an RSX verification failure and SPU
  segfaults immediately after the override fired (`RPCS3.log:95093`,
  `RPCS3.log:96265`, `RPCS3.log:105218` etc.). That override was removed and the
  local RPCS3 binary was rebuilt without it.

Current source state after this follow-up:

- The useful diagnostics remain, including ARGB8-specific direct upload and
  Vulkan create diagnostics for the two Tower ranges.
- The earlier experimental texture-cache behavior remains: null blit targets
  are disabled for the two ranges, blit destinations are forced to
  `0x9c`/`0x9f`, and matching float `shader_read` sections can be reused as blit
  destinations.
- The crashing direct-upload `0x85 -> 0x9c` override is not present in the
  current rebuilt local binary.

Current interpretation:

- The remaining `0x341bf000` corruption is not just stale ARGB8 blit-target
  reuse. The game/RPCS3 later requests the same range as a real direct
  shader-read CPU upload with ARGB8 format, and that creates the alternating
  `0x85`/`0x9c` cache conflict seen after Tower starts loading.
- Simply forcing that ARGB8 direct upload to `X32_FLOAT` is invalid and crashes,
  so the next useful probe is to understand the aliasing/lifetime relationship
  between the ARGB8 and float uses of `0x341bf000`, not to keep forcing the
  request format. A more promising next experiment would preserve separate
  aliases or trace the RSX texture/surface state that decides when the same
  1024x624 range is sampled as ARGB8 versus `X32_FLOAT`.

### Follow-up: ARGB8 direct-upload invalidation skip, 2026-06-21

Tested a narrower alias-preservation experiment in `upload_texture()`: for only
the late direct upload of `0x341bf000` as ARGB8 (`0x85`), `1024x624`,
`pitch=4096`, skipped the usual `invalidation_cause::read` call before
`upload_image_from_cpu()`. The ARGB8 upload still used its requested format; this
did not repeat the crashing `0x85 -> 0x9c` format override.

Run artifacts:

- `.d1/runlogs/graphics-tower-20260620-235703-preservealias/`

Both deterministic flows completed:

- `tools/input_examples/select_titan_tower_launch_panel.yml`
- `tools/input_examples/wait_tower_post_launch.yml`

Visual result:

- `flow-post-launch-waitonly/006-screenshot.png` still showed the black fly-in
  plane with the ship trail.
- `current-after-extra-wait.png` still showed the overbright/flat Tower world
  with sparse geometry and live HUD/radar, matching the prior
  `.d1/runlogs/graphics-tower-20260620-233632-argb8create/` failure mode.

Log result:

- The skip fired 64 times:
  `D1 skipping ARGB8 direct-upload read invalidation`.
- ARGB8 direct uploads for `0x341bf000` still hit the 128-entry diagnostic cap,
  same as the prior `argb8create` run.
- `D1 cache mismatch diag: req=0x341bf000` appeared 30 times in this run versus
  27 times in `argb8create`. The split was 23 ARGB8 requests against cached
  `0x9c` and 7 `0x9c` requests against cached ARGB8, versus 17 and 10 in the
  prior run.

Conclusion:

- Skipping the direct-upload read invalidation for this exact ARGB8 shape does
  not fix Tower graphics and does not eliminate the `0x85`/`0x9c` alias conflict.
  It only changes the balance of mismatch directions.
- This suggests the remaining bug is not just the read invalidation dirtying the
  float alias. The same memory range is still legitimately entering the texture
  cache under both ARGB8 and `X32_FLOAT` identities, and the alias lifetime/order
  remains wrong.
- The invalidation-skip experiment was removed after the run, and the local
  RPCS3 binary was rebuilt without it. The useful diagnostics and earlier
  range-scoped blit/float-reuse experiments remain in `.d1/rpcs3-src`.

### Follow-up: fault addresses, false fragment flow, and flowguard test, 2026-06-21

Continued narrowing the Tower fly-in/world corruption. All visual tests used the
deterministic Tower flows:

- `uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_tower_launch_panel.yml`
- `uv run tools/rpcs3ctl.py flow tools/input_examples/wait_tower_post_launch.yml`

Run artifacts and results:

- `.d1/runlogs/graphics-tower-20260621-001354-coldshadercache/`: moved the
  shader cache aside to
  `.d1/runlogs/rpcs3-cache-backups/20260621-001354-coldshadercache/shaders_cache`
  and retested cold shader compilation. Both deterministic flows completed, but
  the fly-in/Tower graphics were still corrupt. Cold shader-cache state is not
  the cause.
- `.d1/runlogs/graphics-tower-20260621-002521-invaldiag/`: added invalidation
  lifecycle diagnostics. The corruption remained. The key lifecycle was:
  deferred read faults on `0x341bc000..0x341bffff`, invalidation chaining to
  `0x3442ffff`, a float flush for `0x341bf000`, an excluded second section, a
  final read unlock/flush, and later ARGB8 direct upload recreating the `0x85`
  alias.
- `.d1/runlogs/graphics-tower-20260621-003708-faultaddr/`: added exact
  fault-address diagnostics. The first range faults were real CPU accesses, not
  false leading-page faults:
  `0x341bf000`, `0x341bf020`, `0x341bf080`, `0x341bf100`, `0x341bf120`,
  `0x341bf180`, `0x341bf200`, `0x341bf280`, `0x341bf300`, and `0x341bf380`.
  The apparent second-range leading faults at `0x3442c000..0x3442c280` came from
  the first range's tail page overlapping the second range's protected leading
  page.
- `.d1/runlogs/graphics-tower-20260621-004420-trim-second-leading/`: first
  leading-page trim experiment for the second range. This run ended at `baboon`,
  so it is not a visual comparator.
- `.d1/runlogs/graphics-tower-20260621-004958-trim-second-leading-rerun/`:
  valid rerun of the second-range leading-page trim. The trim mechanically
  reduced trampled sections from two to one and moved second-range exact faults
  to true interior accesses such as `0x34430060`, `0x344300e0`, `0x34430160`,
  `0x34687000`, `0x34687080`, and `0x34687100`. The Tower graphics were still
  corrupt. The trim experiment was removed and the local RPCS3 binary was
  rebuilt without it.
- `.d1/runlogs/graphics-tower-20260621-010102-caldiag/`: diagnosed fragment
  program `CAL`/scope errors. The observed apparent `CAL` sites were false
  compact-flow decodes of destinationless condition-code-setting ALU
  instructions with nonsensical branch targets, not real subroutine calls. The
  two observed raw sites had `no_dest=1`, `set_cond=1`, low opcode `0x1`, and
  impossible target PCs derived from `src1_offset`.
- `.d1/runlogs/graphics-tower-20260621-010735-flowguard/`: tightened compact
  fragment flow-control detection in both the CFG decompiler and GLSL
  interpreter to require a destinationless instruction that does not set
  condition codes. Both deterministic flows completed. The false `CAL`,
  fragment-scope, and invalid-decompile recovery logs disappeared, but the
  visual result still showed the black fly-in/loading failure.
- `.d1/runlogs/graphics-tower-20260621-011258-flowguard-longwait/`: repeated
  the flowguard build and waited an additional 90 seconds after the deterministic
  post-launch flow. The flow itself completed, but the extra wait ended back in
  orbit with `baboon`, so this is not a valid long-delayed visual comparator.

Current local RPCS3 source state after this pass:

- `rpcs3/Emu/RSX/Program/Assembler/FPToCFG.cpp` and
  `rpcs3/Emu/RSX/Program/GLSLInterpreter/FragmentInterpreter.glsl` keep the
  compact-flow guard. This is a real shader compiler/log cleanup, but not the
  Tower visual fix.
- The exact fault-address diagnostic remains in `texture_cache.h`.
- The useful range-scoped texture-cache behavior and diagnostics remain:
  disabling null blit targets for `0x341bf000`/`0x3442f000`, forcing matching
  float blit destination formats, and allowing matching float `shader_read`
  sections to be reused as blit destinations.
- Failed direct-upload format override, ARGB8 invalidation-skip, and
  second-range leading-page trim experiments are not present in the current
  rebuilt binary.

Current interpretation:

- The shader false-flow issue was real but secondary. Fixing it removed the
  bad fragment `CAL`/scope diagnostics and did not fix the Tower corruption.
- The page-boundary theory is also unlikely to be the root cause. The first
  range faults are real, and trimming the second range's leading page did not
  change the visual failure.
- The remaining likely issue is the `0x341bf000` alias/lifetime conflict: the
  same range alternates between ARGB8 (`0x85`) and `X32_FLOAT` (`0x9c`) texture
  identities. Forcing ARGB8 direct uploads to float crashes, and skipping the
  ARGB8 read invalidation does not help, so the next useful probe is to
  preserve or understand separate aliases for this exact range, or trace the
  RSX texture/surface state that decides when it is sampled as ARGB8 versus
  float.

### Follow-up: transient ARGB8 alias test, 2026-06-21

Tested a tighter version of the ARGB8-alias theory for the exact direct-upload
shape that recreates the conflict:

- address `0x341bf000`
- format `CELL_GCM_TEXTURE_A8R8G8B8` (`0x85`)
- `1024x624`, depth `1`, mipmaps `1`, pitch `4096`

The experiment kept the CPU upload as ARGB8, skipped the direct-upload read
invalidation for only this shape, created the sampled view, then attempted to
discard the cached upload immediately. This was meant to keep the ARGB8 view
available for the draw while avoiding a long-lived ARGB8 section that could
replace the float alias.

Run artifact:

- `.d1/runlogs/graphics-tower-20260621-012600-transient-argb8/`

Verification:

- Rebuilt custom RPCS3 successfully with:
  `cmake --build .d1/rpcs3-src/build-d1-gdb-llvm19-pbfix-sdlhid-off --target rpcs3 --parallel 6`
- Used the deterministic Tower flows:
  `tools/input_examples/select_titan_tower_launch_panel.yml` and
  `tools/input_examples/wait_tower_post_launch.yml`
- Both flows completed with status `ok`.

Visual result:

- `flow-post-launch-waitonly/004-screenshot.png` still showed the black loading
  band and rainbow-corrupted ship geometry.
- `flow-post-launch-waitonly/006-screenshot.png` returned to the Earth/loading
  view rather than a clean Tower world.
- `current-after-extra.png` reached the Tower Plaza title card, but the frame was
  nearly black with blocky silhouettes, so the Tower render was still corrupt.

Log result from `RPCS3.log`:

- `D1 transient ARGB8 alias: skipping...` fired 64 times.
- `D1 transient ARGB8 alias: discarding...` fired 64 times.
- Exact ARGB8 create diagnostics for `0x341bf000..0x3442efff` still showed only
  3 new sections and 125 `reused_image=1` hits, so the attempted discard did not
  stop later lookup reuse of that cache section.
- `D1 cache mismatch diag` still reported 13 ARGB8 requests colliding with a
  cached `0x9c` section for the exact range, including 2 dirty `0x9c` cases.
- The compact fragment-flow guard remained clean: no `D1 FP CAL diag` or
  `D1 FP scope diag` entries appeared in this run.

Conclusion:

- The transient ARGB8 direct-upload cache-section idea did not fix the Tower
  graphics and did not prevent exact ARGB8 reuse.
- `discard(true)` after view creation is not enough to remove this uploaded
  section from the texture-cache lookup path.
- The experiment was removed after the run, and the local RPCS3 binary was
  rebuilt without it. The current local source still keeps the useful
  diagnostics, exact fault logging, compact fragment-flow guard, null/DMA blit
  target disables for the two Tower ranges, forced float blit destination
  formats, and shader-read-as-blit-destination reuse.
- Next useful probe: inspect the actual section lifetime/indexing around
  `upload_image_from_cpu()` and `discard(true)` for this exact range, or add a
  narrowly scoped path that creates an uncached/upload-only sampled view instead
  of relying on a cache section that later participates in exact ARGB8 lookup.

### Follow-up: uncached ARGB8 destroy-after-view test, 2026-06-21

Tested the stronger upload-only version of the previous ARGB8 alias experiment.
For the exact late ARGB8 direct-upload shape at `0x341bf000`
(`CELL_GCM_TEXTURE_A8R8G8B8`, `1024x624`, depth `1`, mipmaps `1`, pitch
`4096`), the experiment:

- skipped the direct-upload read invalidation,
- uploaded as ARGB8,
- captured the sampled image view,
- called `discard(true)` to unlock the cache section,
- destroyed the cache section, and
- returned the sampled view for the draw.

This was intended to prove whether the persistent ARGB8 cache section itself was
causing the Tower corruption.

Run artifact:

- `.d1/runlogs/graphics-tower-20260621-014033-uncached-argb8-destroy/`

Verification:

- Rebuilt custom RPCS3 successfully before the run.
- Used the deterministic Tower flows:
  `tools/input_examples/select_titan_tower_launch_panel.yml` and
  `tools/input_examples/wait_tower_post_launch.yml`.
- Both flows completed with status `ok`.

Visual result:

- `flow-post-launch-waitonly/004-screenshot.png` still showed the black loading
  band and rainbow-corrupted ship geometry.
- `flow-post-launch-waitonly/006-screenshot.png` still showed the black band,
  now with the ship/trail very small in the lower right.
- `current-after-flow.png` reached the Tower Plaza title card, but the frame was
  still nearly black with blocky silhouettes.

Log result from `RPCS3.log`:

- The uncached path fired: 64 skip-invalidation logs and 64 destroy-after-view
  logs.
- Exact ARGB8 create diagnostics for `0x341bf000..0x3442efff` showed 128
  `new_section=1` entries and zero `reused_image=1` entries. This means
  destroying the cache section after view creation did mechanically eliminate
  persistent exact ARGB8 section reuse.
- `D1 cache mismatch diag` still reported 47 ARGB8 requests colliding with a
  cached `0x9c` float section for the exact range. Four of those collided with a
  dirty `0x9c` section.
- There were no `0x9c` requests colliding with a cached ARGB8 section in this
  run, and no `D1 FP CAL diag` or `D1 FP scope diag` entries.

Conclusion:

- The persistent ARGB8 cache section is not the root cause of the Tower
  corruption. Removing every exact ARGB8 cache section from lookup did not fix
  the fly-in or Tower Plaza rendering.
- The remaining conflict is now one-way: ARGB8 direct uploads see an existing
  `0x9c` float section for the same range, but the opposite `0x9c`-vs-ARGB8
  collision was eliminated.
- The failed uncached ARGB8 experiment was removed after the run, and the local
  RPCS3 binary was rebuilt without it. The current local source keeps only the
  useful diagnostics and earlier range-scoped blit/float-reuse behavior.
- Next useful probe: stop focusing on persistent ARGB8 section lifetime and
  instead trace why the `0x9c` float section for `0x341bf000` is still present
  and sometimes dirty when the client requests ARGB8 CPU upload. The likely next
  instrumentation point is the earlier float section creation/dirtying and CPU
  fault/flush path before the first ARGB8 request, not ARGB8 section eviction.

### Follow-up: float reuse and config isolation, 2026-06-21

Started by reading the previous graphics log entry. The prior
destroy-after-view test had already shown that persistent exact ARGB8 cache
section reuse is not the root cause, so this pass focused on dirty/flushed float
section reuse and renderer/decoder texture-flush settings.

Tested a dirty/flushed float upload no-reuse path:

- Patch point: `VKTextureCache.cpp::create_new_texture()`.
- Scope: D1 Tower ranges, `shader_read` context, and a requested format matching
  the forced float blit destination format for that range.
- Behavior: if an exact prior section was both dirty and flushed, set
  `do_not_reuse`, force a new section, and log `D1 fresh float upload diag`.

Run artifact:

- `.d1/runlogs/graphics-tower-20260621-015559-fresh-float-upload/`

Verification:

- Rebuilt custom RPCS3 successfully with:
  `cmake --build .d1/rpcs3-src/build-d1-gdb-llvm19-pbfix-sdlhid-off --target rpcs3 --parallel 6`
- Used the full deterministic Tower script:
  `tools/input_examples/select_titan_launch_tower.yml`
- The flow completed with status `ok`.

Visual result:

- The 45-second post-launch screenshot still showed the black loading plane and
  rainbow-corrupted ship geometry.
- The current frame after the full flow reached Tower but was still badly
  corrupted, with a flat white/blue scene.

Log result from `RPCS3.log`:

- `D1 fresh float upload diag` fired 32 times before its local log cap.
- The result diagnostics showed `destroyed=1`, `reused_image=0`, and
  `new_section=1` for dirty/flushed float uploads, so the experiment did
  mechanically prevent stale dirty/flushed float image reuse.
- ARGB8 requests still collided with cached `0x9c` sections afterward.

Conclusion:

- Dirty/flushed float image reuse is not the root cause of the Tower graphics
  corruption.
- The experiment was removed after the run, and the local RPCS3 binary was
  rebuilt without it.

Config isolation checks:

- SPU ASMJIT:
  `.d1/runlogs/graphics-tower-20260621-022355-spu-asmjit/`
  changed `SPU Decoder` to `ASMJIT Recompiler`. The deterministic flow failed
  at the title-screen wait with a black screen and very low FPS, so this local
  setup cannot use ASMJIT for this test. Reverted to `Interpreter (dynamic)`.
- OpenGL:
  `.d1/runlogs/graphics-tower-20260621-023111-opengl/`
  changed `Renderer` to `OpenGL`. RPCS3 remained idle/shutdown from the control
  surface and the screenshot helper could not locate a window, so OpenGL is not
  usable in this macOS setup. Reverted to Vulkan.
- Strict Texture Flushing:
  `.d1/runlogs/graphics-tower-20260621-023550-strict-texture-flushing/`
  changed `Strict Texture Flushing` to `true`. The deterministic flow reported
  `ok`, but the client stayed on the Tower launch panel with slow ~11 FPS and
  large gray/magenta corruption bands instead of cleanly loading Tower.
  Reverted to `false`.

Current state:

- RPCS3 config is back to Vulkan, `Interpreter (dynamic)` SPU, read/write color
  buffers enabled, and strict texture flushing disabled.
- Current local RPCS3 source is back to the diagnostic baseline with range
  logging, exact fault logging, compact fragment-flow guard, null/DMA blit
  target disables for the two Tower ranges, forced float blit destination
  formats, and shader-read-as-blit-destination reuse.
- Dirty/flushed float image reuse, SPU decoder choice, OpenGL renderer, and
  strict texture flushing are not fixes.
- Next useful probe: focus on the later exact ARGB8/float alias selection after
  world start, or run a controlled A/B around the shader-read-as-blit-dst reuse
  boundary using the full `select_titan_launch_tower.yml` script.

### Follow-up: shader-read destination component-order test, 2026-06-21

Tested whether the shader-read-as-blit-dst reuse path was corrupting sampled
views by calling `set_component_order()` on the reused `shader_read` float
section. The patch skipped `set_component_order()` only for D1 preferred-format
cached destinations whose context was `shader_read`, and logged
`D1 preserving shader_read blit dst component order`.

Run artifact:

- `.d1/runlogs/graphics-tower-20260621-025317-preserve-component-order/`

Verification:

- Rebuilt the custom RPCS3 binary successfully.
- Used the full deterministic Tower script:
  `tools/input_examples/select_titan_launch_tower.yml`
- The flow completed with status `ok`.

Visual result:

- The 5-second post-launch screenshot looked clean in the orbit/Earth view.
- The 25-second screenshot regressed to the black band with rainbow-corrupted
  ship geometry.
- The 45-second screenshot stayed in the black-band fly-in state with very low
  FPS.
- The current frame after the full flow still showed the flat white/blue Tower
  corruption.

Log result:

- `D1 preserving shader_read blit dst component order` fired 32 times before its
  local log cap.
- Cache mismatches on `0x341bf000` persisted, including late alternating `0x85`
  vs `0x9c` directions.

Conclusion:

- The component-order mutation is not the root cause; skipping it regresses the
  fly-in and does not fix Tower.
- The experiment was removed after the run, and the local RPCS3 binary was
  rebuilt without it.
- The remaining issue is still the dual identity/lifetime of `0x341bf000`, or
  the broader surface/3D alias path, not shader-read view invalidation alone.

### Follow-up: blitter format and X32 alias tests, 2026-06-21

Started from the component-order result above. The next target was the
`0x341bf000`/`0x3442f000` float blit and the later exact ARGB8 CPU upload that
collides with a cached X32_FLOAT section.

Blitter scale diagnostic run:

- Run artifact:
  `.d1/runlogs/graphics-tower-20260621-031500-blitter-scale-diag/`
- Used the full deterministic Tower script:
  `tools/input_examples/select_titan_launch_tower.yml`
- The flow completed with status `ok`.
- `D1 blitter scale diag` showed the X32 path already taking a typeless fast
  copy, while the Y16 path was a plain same-size direct copy:
  - X32 destination `0x9c`: `src_typeless=1`, `same_fast_typeless=1`.
  - Y16 destination `0x9f`: `dst_typeless=0`, `same_fast_typeless=0`.
- The later `0x341bf000` cache mismatch still appeared as ARGB8 requests
  colliding with the cached X32_FLOAT shader-read section.

Y16 typeless experiment:

- Run artifact:
  `.d1/runlogs/graphics-tower-20260621-032000-y16-typeless/`
- Patch behavior: for the D1 `0x3442f000` Y16 destination, forced
  `typeless_info.dst_is_typeless = true` and `dst_scaling_hint = 1.f`.
- Used the full deterministic Tower script:
  `tools/input_examples/select_titan_launch_tower.yml`
- The flow completed with status `ok`.
- Visual result:
  - 5-second and 25-second launch screenshots were clean.
  - 45-second launch screenshot still showed the black-band/rainbow ship
    corruption.
  - Current frame after the flow still showed the flat white/blue Tower
    corruption.
- Conclusion: Y16 typeless copy is not the root fix. It may delay or improve
  the early fly-in, but it does not fix the 45-second corruption or Tower.

X32 alias discard tests:

- Broad first run:
  `.d1/runlogs/graphics-tower-20260621-033000-x32-alias-discard/`
- Patch behavior: before the exact ARGB8 upload for
  `0x341bf000..0x3442efff`, destroy any exact overlapping X32_FLOAT cached
  section.
- Result: the marker fired, but the patch was too broad. It later destroyed a
  clean/locked X32 section and triggered an RSX verification failure. The
  deterministic flow failed at character-select cursor movement after the RSX
  fatal. This is an invalid graphics result, but it showed that locked/clean
  sections must not be destroyed.

- Narrow dirty/unlocked run:
  `.d1/runlogs/graphics-tower-20260621-034000-x32-alias-discard-dirty-unlocked/`
- Patch behavior: destroy only exact X32_FLOAT aliases that are dirty and not
  locked before the exact ARGB8 upload.
- Main deterministic flow:
  `tools/input_examples/select_titan_launch_tower.yml`
  returned status `ok`, but review screenshots showed it stayed on the Tower
  launch card instead of actually launching. Treat this as an invalid Tower
  result even though the flow itself returned `ok`.
- Focused launch continuation:
  `tools/input_examples/press_tower_launch.yml`
  was run after moving/focusing the launch button. The 5-second and 25-second
  launch screenshots were clean, with no black band or rainbow ship corruption.
- Post-launch continuation:
  `tools/input_examples/wait_tower_post_launch.yml`
  then hit a `baboon` removal before Tower, so it did not verify Tower rendering.
- Log result:
  - First exact ARGB8 upload discarded a dirty/unlocked X32 alias:
    `D1 discarding X32 alias before ARGB8 upload`.
  - Later ARGB8 uploads mostly saw clean/locked X32 sections and logged
    `D1 skipping X32 alias before ARGB8 upload`.
  - No RSX verification fatal occurred in the narrowed run.
- Interpretation: discarding the dirty/unlocked X32 alias is promising for the
  fly-in corruption, but it is not verified as a Tower fix. The test harness
  needs a reliable no-idle launch into Tower before treating this as a fix.

Additional pre-launch retry:

- Run artifact:
  `.d1/runlogs/graphics-tower-20260621-041000-x32-dirty-unlocked-prelaunch/`
- Tried `tools/input_examples/select_titan_tower_pre_launch_press.yml` from a
  fresh boot to avoid the idle-in-orbit delay. The flow failed at its orbit
  wait-image step and the screen remained on a black loading frame, so this was
  also not a valid Tower graphics result.

Current state:

- Removed the Y16 typeless behavior experiment, the X32 alias-discard behavior
  experiment, and the blitter-scale diagnostic.
- Rebuilt the custom RPCS3 binary successfully after cleanup with:
  `cmake --build .d1/rpcs3-src/build-d1-gdb-llvm19-pbfix-sdlhid-off --target rpcs3 --parallel 6`
- The local source is back to the diagnostic baseline rather than a new fix.
- Next useful work:
  - First harden the deterministic Tower launch flow so it asserts that launch
    actually starts and reaches the activity path. The current
    `select_titan_launch_tower.yml` can return `ok` while still sitting on the
    launch card.
  - Then rerun the dirty/unlocked X32 alias discard as a controlled A/B through
    a verified Tower load. If it still gives a clean fly-in and reaches Tower,
    decide whether to turn it into a scoped invalidation rule instead of a
    diagnostic destroy.

### Follow-up: hardened launch check and verified X32 rerun, 2026-06-21

Started by hardening the deterministic full Tower flow because the prior
`select_titan_launch_tower.yml` result could return `ok` while still sitting on
the Tower launch card.

Tooling changes:

- Added a `wait_not_image` action to `tools/rpcs3ctl.py` flow scripts. It uses
  the existing Pillow image similarity path but succeeds once the best reference
  similarity falls below the configured threshold.
- Updated `tools/input_examples/select_titan_launch_tower.yml` so the final
  launch step first matches the calibrated Launch-button region from
  `.d1/runlogs/rpcs3-tower-20260610-cleanlaunch-calibrated/before-launch-press.png`,
  presses `cross`, then requires that region to stop matching before continuing
  to post-launch screenshots.
- Documented the new flow action in `tools/README.md`.

Controlled X32 dirty/unlocked rerun:

- Run artifact:
  `.d1/runlogs/graphics-tower-20260621-041246-x32-dirty-unlocked-hardened/`
- Patch behavior: before the exact ARGB8 direct upload for
  `0x341bf000..0x3442efff` (`CELL_GCM_TEXTURE_A8R8G8B8`,
  `1024x624`, depth `1`, mipmaps `1`, pitch `4096`), destroy only an exact
  cached `CELL_GCM_TEXTURE_X32_FLOAT` alias with the same dimensions/range when
  it is dirty and not locked. Clean or locked X32 aliases were only logged and
  left intact.
- Rebuilt the custom RPCS3 binary successfully before testing.
- Used the hardened full deterministic Tower script:
  `tools/input_examples/select_titan_launch_tower.yml`.
- The flow completed with status `ok`. The new launch verification fired as
  intended:
  - Launch-ready `wait_image`: similarity `0.894774` at threshold `0.84`.
  - Post-press `wait_not_image`: similarity dropped to `0.807184` below
    threshold `0.84`.
- Then ran `tools/input_examples/wait_tower_post_launch.yml` from the same
  session; it also completed without a `baboon` disconnect.

Visual result:

- `flow-full-select-launch/034-screenshot.png` (5 seconds after launch) was
  clean: no black plane and no rainbow ship corruption.
- `flow-full-select-launch/036-screenshot.png` (25 seconds after launch) was
  also clean and still in the fly-in.
- `flow-full-select-launch/038-screenshot.png` (45 seconds after launch)
  regressed to the known black-band/rainbow ship corruption.
- The post-launch wait reached Tower, but
  `flow-post-launch-waitonly/002-screenshot.png`,
  `004-screenshot.png`, and `006-screenshot.png` still showed the flat
  white/blue corrupted Tower world with live HUD/radar.

Log result:

- `RPCS3-runtime.log` contains 64
  `D1 discarding X32 alias before ARGB8 upload` entries and 128
  `D1 skipping X32 alias before ARGB8 upload` entries.
- The first discards were dirty/unlocked exact X32 aliases at
  `0x341bf000..0x3442efff`, `fmt=0x9c`, `pitch=4096`, `ctx=0x1`.
- No RSX verification fatal occurred; the only broad fatal-pattern grep hit was
  an unrelated `cellSysutilGetSystemParamInt(ID_ENTER_BUTTON_ASSIGN)` line.
- `D1 cache mismatch diag` still hit its 48-entry cap. Late entries were mostly
  `0x9c` requests colliding with dirty ARGB8 (`0x85`) shader-read sections, with
  a smaller number of ARGB8 requests colliding with clean X32 sections.

Conclusion:

- The dirty/unlocked X32 discard is not the Tower graphics fix. It can improve
  the early fly-in, but the corruption returns by the 45-second fly-in frame and
  the Tower world remains flat white/blue.
- This controlled run proves the earlier promising result was only a partial
  fly-in improvement, not a full activity-render fix.
- Removed the X32 alias-discard experiment after the run and rebuilt the custom
  RPCS3 binary successfully back to the diagnostic baseline.
- RPCS3 was stopped, the v2 server was stopped, and config remained at Vulkan,
  `Interpreter (dynamic)` SPU, read/write color buffers enabled, depth buffers
  disabled, and strict texture flushing disabled.
- Next useful work should move past one-shot X32 alias destruction. The remaining
  failure still has alternating `0x341bf000` identities, but after this run the
  later bad state is dominated by X32 requests colliding with dirty ARGB8
  shader-read sections. Instrument the ARGB8 section creation/dirtying after the
  initially clean fly-in, or compare the shader/resource state between the clean
  25-second frame and the corrupt 45-second frame.

### Follow-up: ARGB8/X32 dirty lifecycle and alias-copy probes, 2026-06-21

Dirty lifecycle diagnostic:

- Run artifact:
  `.d1/runlogs/graphics-tower-20260621-043218-argb8-dirty-lifecycle/`
- Added focused dirty-lifecycle logging for the `0x341bf000..0x3442efff`
  ARGB8/X32 range while keeping the prior diagnostic baseline behavior.
- Used the hardened full deterministic Tower script:
  `tools/input_examples/select_titan_launch_tower.yml`.
- Then ran `tools/input_examples/wait_tower_post_launch.yml` from the same
  session.
- Visual result:
  - 5-second and 25-second launch screenshots were clean.
  - 45-second launch screenshot regressed to the black-band/rainbow ship
    corruption.
  - Tower still rendered as the flat white/blue corrupted world with live HUD.
- Log result:
  - Dirty-lifecycle logging hit its 1024-entry cap.
  - ARGB8 (`fmt=0x85`) entries: 612.
  - X32_FLOAT (`fmt=0x9c`) entries: 412.
  - Prior quick count by cause showed 379 read-side and 643 write-side lifecycle
    entries.
  - The first dirty-lifecycle entries start around `0:01:46`, matching the
    first cache-mismatch timing. The late cache mismatches alternate between
    ARGB8 requests colliding with X32 cache entries and X32 requests colliding
    with ARGB8 cache entries.
- Interpretation: the bad identity switch is not only a false page-boundary
  fault. The ARGB8 and X32 shader-read sections are repeatedly marked dirty by
  real deferred read/write faults in the Tower graphics range.

Dynamic X32 alias-copy probe:

- Run artifact:
  `.d1/runlogs/graphics-tower-20260621-044937-x32-alias-dynamic-copy/`
- Patch behavior: for the exact ARGB8 `0x341bf000` request, keep a clean exact
  X32_FLOAT `shader_read` alias and return a deferred dynamic copy descriptor
  from that X32 source instead of falling back to CPU upload.
- The copy path fired repeatedly:
  `D1 keeping clean X32 alias for ARGB8 copy` and
  `D1 using dynamic X32 alias copy for ARGB8`.
- Visual/runtime result:
  - The deterministic flow got through the launch verification and captured a
    clean 5-second screenshot.
  - RPCS3 then hit a verification failure in
    `on_section_resources_destroyed()` / `texture_cache_utils.h:1209`
    (`object: 0x0`) with SPU faults.
- Conclusion: invalid graphics result. The deferred descriptor held a
  cache-owned source handle past a lifetime boundary and is not a viable fix as
  written.

Immediate X32 alias-copy probe:

- Run artifact:
  `.d1/runlogs/graphics-tower-20260621-045819-x32-alias-immediate-copy/`
- Patch behavior: for the same exact ARGB8 request, keep a clean exact
  X32_FLOAT `shader_read` alias, immediately create a temporary ARGB8
  subresource view from the X32 source, push that view to
  `m_uncached_subresources`, and return the temporary view directly.
- The path fired:
  `D1 keeping clean X32 alias for immediate ARGB8 copy` and
  `D1 using immediate X32 alias copy for ARGB8`.
- The full deterministic flow stalled before launch; a continuation from
  character select reached the activity path but ended on a `baboon` removal
  screen before a valid Tower comparison.
- Later logs in that invalid session still showed direct ARGB8 CPU uploads and
  cache mismatches after the immediate-copy window, so even if the session had
  reached Tower this would not have proven that all bad ARGB8/X32 upload paths
  were removed.
- Conclusion: invalid visual result. Removed the immediate-copy experiment after
  the run.

Current state:

- Removed both alias-copy behavior experiments and rebuilt the custom RPCS3
  binary successfully with:
  `cmake --build .d1/rpcs3-src/build-d1-gdb-llvm19-pbfix-sdlhid-off --target rpcs3 --parallel 6`
- The local RPCS3 source remains at the diagnostic baseline, not a graphics
  fix.
- Next useful direction: keep the deterministic Tower flow, but instrument the
  clean-to-dirty transition of the X32 and ARGB8 shader-read sections rather
  than trying more one-shot alias destruction/copying. A useful next probe is
  to log sampler/resource state and fragment program identity for the
  `0x341bf000` requests around the clean 25-second frame and the corrupt
  45-second frame, plus the exact fault that dirties the clean X32 section
  immediately after the successful early fly-in.

### Follow-up: fragment sampler and late sampled diagnostics, 2026-06-21

Started by reading the previous graphics log entry. The prior alias-copy work
had already ruled out simple persistent ARGB8 section eviction/copy fixes, so
this pass focused on keeping diagnostics alive through the clean-to-corrupt
Tower transition rather than trying another behavior change.

First diagnostic run:

- Run artifact:
  `.d1/runlogs/graphics-tower-20260621-061000-fs-texture-upload-diag/`
- Added a draw-side fragment texture probe in `VKDraw.cpp` for Tower graphics
  addresses `0x341bf000` and `0x3442f000`.
- Rebuilt the custom RPCS3 binary successfully.
- Used:
  `tools/input_examples/select_titan_launch_tower.yml` and
  `tools/input_examples/wait_tower_post_launch.yml`.
- Both flows completed with status `ok`.
- Visual result reproduced the corruption: clean 5s/25s launch frames, black
  plane and rainbow ship by the 45s frame, then flat white/blue Tower with live
  HUD.
- Log result: the new fragment texture probe hit its fixed 512-entry cap around
  `0:01:40`, before the useful Tower corruption window. While active, it showed
  fragment samplers requesting the expected float identities:
  `0x341bf000` as `tex_fmt=0xbc`/view `0x64` and `0x3442f000` as
  `tex_fmt=0xbf`/view `0x53`. The ARGB8 identity still appeared from
  texture-cache create/direct-upload paths, not from the fragment sampler
  registers captured by this early-capped probe.

Late-sampled diagnostic run:

- Run artifact:
  `.d1/runlogs/graphics-tower-20260621-053309-late-sampled-diag/`
- Source change: replaced the early hard caps on the D1 invalidation, dirty
  lifecycle, cache mismatch, upload, Vulkan create, and blit diagnostics with
  sampled logging. The fragment sampler probe now logs its first 64 hits and
  every 2048th later hit, including the sample id.
- Rebuilt the custom RPCS3 binary successfully with:
  `cmake --build .d1/rpcs3-src/build-d1-gdb-llvm19-pbfix-sdlhid-off --target rpcs3 --parallel 6`
- Used:
  `tools/input_examples/select_titan_launch_tower.yml` and
  `tools/input_examples/wait_tower_post_launch.yml`.
- Both flows completed with status `ok`. The hardened launch verification fired:
  launch-card similarity `0.914301` at threshold `0.84`, then post-press
  similarity dropped to `0.811309` below threshold `0.84`.

Visual result:

- `flow-full-select-launch/034-screenshot.png`: clean ship fly-in.
- `flow-full-select-launch/036-screenshot.png`: clean distant ship/Earth.
- `flow-full-select-launch/038-screenshot.png`: black plane plus
  rainbow-corrupted ship.
- `flow-post-launch-waitonly/006-screenshot.png`: Tower-like HUD/radar, but the
  world is still the flat white/blue corrupted render.

Log result from `RPCS3-runtime.log`:

- Fragment sampler diagnostics now span `0:01:38.687566` through
  `0:05:49.660606` instead of stopping before Tower.
- Fragment sampler summary:
  - 56 samples for `0x341bf000` as `tex_fmt=0xbc`, context `0x1`, view/image
    `0x64`.
  - 5 early samples for the same address/format in context `0x4`.
  - 10 samples for `0x3442f000` as `tex_fmt=0xbf`, context `0x1`, view/image
    `0x53`.
  - 1 early sample for `0x3442f000` context `0x4`.
  - 1 later `0x341bf000` sample at `0:04:02.173658` as `tex_fmt=0xa5`, view
    `0x2c`.
- Direct upload summary:
  - `0x341bf000` ARGB8 (`0x85`) direct uploads: 79 samples, first
    `0:01:50.218739`, last `0:05:36.001318`, context `0x1`, clean/locked,
    unsynchronized/unflushed.
  - `0x341bf000` X32_FLOAT (`0x9c`) direct uploads: 54 samples, first
    `0:01:38.742785`, last `0:04:37.451666`, context `0x1`,
    clean/locked/synchronized/flushed.
  - `0x3442f000` `0x9f` direct uploads: 37 samples, first `0:01:38.749220`,
    last `0:05:51.827178`, context `0x1`, clean/locked/synchronized/flushed.
- Vulkan create result summary for `0x341bf000`:
  - ARGB8 `0x85`: 4 new-section samples and 75 reuse samples, through
    `0:05:36.001188`.
  - X32_FLOAT `0x9c`: 70 context-`0x1` reuse samples through
    `0:05:48.359253`, plus the initial context-`0x4` section.
- Cache mismatch samples for `0x341bf000..0x3442efff` continued late:
  - 16 ARGB8 requests colliding with clean/locked unsynchronized X32.
  - 11 ARGB8 requests colliding with clean/locked synchronized/flushed X32.
  - 8 ARGB8 requests colliding with dirty/unlocked synchronized/flushed X32.
  - 9 X32 requests colliding with dirty/unlocked ARGB8.
- Dirty lifecycle samples show repeated real dirtying of both identities. The
  main repeated case was 144 X32 `deferred_write` samples on fault page
  `0x3442c000..0x3442ffff`, first `0:01:50.195794`, last `0:05:27.592093`.
  ARGB8 also became dirty from deferred read/write/flags paths.
- Blit diagnostics stayed active late:
  - shader-read-as-blit-dst reuse: 26 samples for `0x341bf000` as `0x9c`, and
    25 samples for `0x3442f000` as `0x9f`.
  - forced destination format override for `0x341bf000`: 37 cached and 9
    uncached samples, last `0:05:49.787167`.

Current interpretation:

- The late sampler probe confirms the fragment sampler register path is still
  mostly requesting the expected float views during and after the corrupt
  window. The problematic ARGB8 identity is introduced by the texture-cache
  create/direct-upload path.
- At the first bad boundary, `0:01:50.218`, an ARGB8 request hits while the exact
  X32 section is dirty/unlocked/synchronized/flushed. The same alternating
  `0x85`/`0x9c` identity conflict continues well after Tower arrival.
- Persistent ARGB8 cache lifetime, dirty/flushed float image reuse, component
  order mutation, false compact fragment flow, and page-boundary leading faults
  are no longer good root-cause candidates.
- Next useful probe: instrument the CPU writer/fault provenance for the
  `0x3442c000..0x3442ffff` deferred-write path that dirties the X32 section, or
  compare the RSX surface/texture method state immediately before the first
  ARGB8 direct upload at `0:01:50.218` against the preceding X32 sampler state.

## 2026-06-21 - SPU writer provenance for Tower X32/ARGB8 conflict

Added provenance diagnostics in the local custom RPCS3 tree:

- `rpcs3/Emu/RSX/Common/texture_cache.h`
  - Dirty lifecycle and fault-address diagnostics now include current CPU id,
    CPU type, PC, and block hash.
  - Tried a local candidate workaround that changed direct CPU upload format
    from ARGB8 to X32_FLOAT when the requested address was the known Tower
    `0x341bf000` X32 range. It built, but was reverted from the active local
    source after validation stalled before character select.
- `rpcs3/Emu/Cell/SPUThread.cpp`
  - Added SPU DMA PUT diagnostics for writes overlapping
    `0x341bf000..0x3469efff`, including list-inline path, SPU PC/block/id,
    tag, LSA, EAL, normalized local offset, tail-page overlap, and first data
    words.
  - The first version logged too much under SPU concurrency; the counter was
    changed to `atomic_t<u32>` and then throttled harder for later runs.

Built successfully after each source change with:

```sh
cmake --build .d1/rpcs3-src/build-d1-gdb-llvm19-pbfix-sdlhid-off --target rpcs3 --parallel 6
```

Runs and artifacts:

- `.d1/runlogs/graphics-tower-20260621-055135-spu-dma-provenance/`
  - Full deterministic `select_titan_launch_tower.yml`: status `ok`.
  - `wait_tower_post_launch.yml`: status `ok`.
  - Visual result: corrupted ship at launch 45s; post-launch later hit a
    `baboon` error. The SPU probe emitted about 494k lines, so the log is useful
    but intrusive.
- `.d1/runlogs/graphics-tower-20260621-060149-spu-dma-provenance-atomic/`
  - Full deterministic flow and wait-only flow both status `ok`.
  - Visual result: ship stayed clean through captured windows and did not reach
    Tower during the wait-only 45s screenshot. Internal X32/ARGB8 conflict still
    occurred.
- `.d1/runlogs/graphics-tower-20260621-061525-x32-upload-override/`
  and `.d1/runlogs/graphics-tower-20260621-062252-x32-upload-override-retry/`
  - Both validation attempts with the X32 direct-upload override failed before
    character select at step 3 of `select_titan_launch_tower.yml`.
  - Failure screenshot is a black loading screen with spinner, not a Tower
    graphics result. Treat the override as unvalidated.

Confirmed writer provenance from the successful provenance runs:

- The bad dirtying is SPU list-inline PUT traffic, not an unknown PPU writer.
- In the cleaner run, first relevant SPU writer:
  - `0:01:51.489588`, SPU PC `0x719c`, path `list-inline`, EAL/offset
    `0x3442f000`, size `128`, tail page `1`, data all zeroes.
- The first dirty lifecycle event follows immediately:
  - `0:01:51.490154`, `deferred_write`, fault
    `0x3442c000..0x3442ffff`, range `0x341bf000..0x3442efff`, base
    `0x341bf000`, format `0x9c`, synchronized/flushed/locked, CPU PC `0x719c`.
- The first ARGB8 direct upload follows about 23 ms later:
  - `0:01:51.513449`, address `0x341bf000`, request/upload format `0x85`.
- Cache mismatch at the same boundary:
  - `0:01:51.513290`, ARGB8 request colliding with X32 cache entry, dirty
    `1`, unlocked, synchronized/flushed.
- The noisy run shows the same ordering with different absolute timing:
  - first `0x719c` writer at `0:01:59.066480`;
  - dirty lifecycle at `0:01:59.066791`;
  - ARGB8 direct upload at `0:01:59.088006`.

Interpretation:

- The strongest current model is a 64 KiB page-boundary false-dirty. The second
  Tower texture starts at `0x3442f000`, inside the same protected page
  `0x3442c000..0x3442ffff` as the tail of the first X32 texture
  `0x341bf000..0x3442efff`. SPU writes to the second texture fault that shared
  page and dirty the first X32 section, even though the actual write starts one
  byte after the first section ends.
- Preventing the false dirty alone may not be sufficient, because clean X32
  sections still later collide with ARGB8 requests and can fall through to
  direct upload. A viable fix probably needs either page-split/protection-aware
  texture sections at the shared page or a safer format-alias rule for this
  framebuffer/texture reuse case.
- The local X32 direct-upload override is only a candidate. It built, but two
  deterministic validation attempts stalled before character select, so do not
  count it as a fix. The active local RPCS3 source/binary has been rebuilt
  without that override and keeps only the diagnostics/provenance changes.

## 2026-06-21 - Shared-tail SPU bypass validation

Implemented a narrow local RPCS3 experiment in
`rpcs3/Emu/Cell/SPUThread.cpp`:

- For SPU DMA PUTs starting inside the second Tower texture's shared first page
  `0x3442f000..0x3442ffff`, pre-invalidate the exact byte range with
  `cause_is_write | cause_uses_strict_data_bounds`.
- Write those bytes through `vm::get_super_ptr()` so the protected base mapping
  does not fault the adjacent first texture's tail page
  `0x3442c000..0x3442efff`.
- Leave normal writes to the first texture and non-shared second-texture pages
  on the existing path.

Build:

```sh
cmake --build .d1/rpcs3-src/build-d1-gdb-llvm19-pbfix-sdlhid-off --target rpcs3 --parallel 8
```

Validation run:

- Artifact: `.d1/runlogs/graphics-tower-20260621-0645-shared-tail-bypass/`
- Server: v2 with fresh DB, `-seed tower-solo-gold`, main BAP
  `127.0.0.1:10000`, activity BAP `127.0.0.1:30001`, split STUN on
  `127.0.0.2`.
- RPCS3 boot path:
  `~/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf`
- Required deterministic flows:
  - `tools/input_examples/select_titan_launch_tower.yml`: status `ok`.
  - `tools/input_examples/wait_tower_post_launch.yml`: status `ok`.

Visual result:

- `select-titan-launch-tower-after-launch-5s.png` and `25s.png`: clean ship
  fly-in.
- `select-titan-launch-tower-after-launch-45s.png`: still corrupt, with the
  black band and rainbow ship geometry.
- `wait-tower-post-launch-after-45s.png`: `baboon` removal screen, not a valid
  Tower visual.

Log result from `RPCS3.log`:

- The new bypass fired for the expected SPU PC `0x719c` writes:
  92 sampled `D1 SPU DMA shared-tail bypass` lines, starting at
  `0:01:57.209179`.
- The prior false-dirty signature is gone in this run:
  no sampled `deferred_write` dirty lifecycle line for
  `fault=0x3442c000..0x3442ffff` and `base=0x341bf000`.
- The remaining first conflict is now cleaner and more specific:
  `0:01:57.231237`, ARGB8 request for `0x341bf000..0x3442efff` collides with a
  clean, locked, synchronized/flushed X32 cache entry (`dirty=0`, `locked=1`,
  `fmt=0x9c`).
- Immediately after that mismatch, RPCS3 creates a new ARGB8 section for the
  same range at `0:01:57.231258`.
- Counts in this run:
  - 18 ARGB8-vs-X32 cache mismatch samples for the first Tower texture.
  - 9 new ARGB8 sections and 82 ARGB8 reused-image samples for
    `0x341bf000..0x3442efff`.

Interpretation:

- The SPU shared-page false dirty was real and is now mechanically suppressed.
- Suppressing that false dirty is not sufficient to fix the Tower graphics
  corruption. The ARGB8 identity path still exists even when the X32 section is
  clean and locked.
- The next better-scoped candidate is not the earlier address-only X32 upload
  override. Instead, test an alias rule that only fires when an exact clean X32
  cached section already exists and an ARGB8 request attempts to create the same
  `0x341bf000..0x3442efff` range.

## 2026-06-21 - Clean X32 alias experiment

Tested the scoped alias rule proposed above in local RPCS3
`rpcs3/Emu/RSX/Common/texture_cache.h`:

- When a texture lookup requested ARGB8 for `0x341bf000..0x3442efff`, return
  the existing X32 cached view only if the cached section was the exact same
  range, `1024x624`, pitch `4096`, shader-read, clean, and locked.
- Kept the shared-tail SPU DMA bypass from the previous run active.

Build:

```sh
cmake --build .d1/rpcs3-src/build-d1-gdb-llvm19-pbfix-sdlhid-off --target rpcs3 --parallel 8
```

Validation run:

- Artifact: `.d1/runlogs/graphics-tower-20260621-0710-clean-x32-alias/`
- Server: v2 with fresh DB, `-seed tower-solo-gold`, main BAP
  `127.0.0.1:10000`, activity BAP `127.0.0.1:30001`, split STUN on
  `127.0.0.2`.
- Required deterministic flows:
  - `tools/input_examples/select_titan_launch_tower.yml`: status `ok`.
  - `tools/input_examples/wait_tower_post_launch.yml`: status `ok`.

Visual result:

- `select-titan-launch-tower-after-launch-45s.png`: still corrupt, with the
  black band and rainbow ship geometry.
- `wait-tower-post-launch-after-45s.png`: reached a Tower-like HUD/radar frame,
  but the world remained overbright and flat blue/white rather than a valid
  Tower render.

Log result from `RPCS3.log`:

- The alias did fire: 83 sampled `D1 ARGB8 request aliased to clean X32 cache`
  lines.
- The shared-tail bypass still fired: 76 sampled
  `D1 SPU DMA shared-tail bypass` lines.
- The run still later created or reused ARGB8 sections for the same first Tower
  texture range: 66 sampled `D1 vk create result diag` lines for
  `req=0x341bf000..0x3442efff req_fmt=0x85`, including new-section samples
  beginning at `0:02:52.026356`.

Interpretation:

- Aliasing the clean X32 cached view is not sufficient to fix the Tower graphics
  corruption. It changes part of the lookup path, but the bad ARGB8 identity
  path still reappears later in the same load.
- Removed the alias experiment from active local RPCS3 source and rebuilt the
  binary. The active local source keeps the shared-tail SPU DMA bypass and the
  diagnostics/provenance logging, but not the failed alias rule.

## 2026-06-21 - Exact ARGB8 sampler provenance

Added a local RPCS3 diagnostic in
`.d1/rpcs3-src/rpcs3/Emu/RSX/VK/VKDraw.cpp` to log every exact ARGB8 sampler
request for the first Tower texture range, not just sampled texture uploads.
The exact match is:

- RSX address `0x341bf000`
- `CELL_GCM_TEXTURE_A8R8G8B8` after stripping `LN`/`UN`
- `1024x624`, depth `1`, mipmaps `1`, pitch `4096`

Build:

```sh
cmake --build .d1/rpcs3-src/build-d1-gdb-llvm19-pbfix-sdlhid-off --target rpcs3 --parallel 8
```

Validation run:

- Artifact: `.d1/runlogs/graphics-tower-20260621-071726-argb8-sampler-diag/`
- Server: v2 with fresh DB, `-seed tower-solo-gold`, main BAP
  `127.0.0.1:10000`, activity BAP `127.0.0.1:30001`, split STUN on
  `127.0.0.2`.
- Required deterministic flows:
  - `tools/input_examples/select_titan_launch_tower.yml`: status `ok`.
  - `tools/input_examples/wait_tower_post_launch.yml`: status `ok`.

Visual result:

- `select-titan-launch-tower-after-launch-45s.png`: still corrupt, with the
  black horizontal band and rainbow/corrupt ship geometry.
- `wait-tower-post-launch-after-45s.png`: reached the `baboon` removal screen,
  so this wait-only screenshot is not a valid Tower visual for this run.

Log result from `RPCS3.log`:

- 2507 exact ARGB8 sampler requests for the first Tower texture range.
- 81 direct ARGB8 CPU uploads for `addr=0x341bf000 req_fmt=0x85`.
- 61 sampled X32 float texture-upload diagnostics for
  `addr=0x341bf000 tex_base_fmt=0x9c`.
- First exact ARGB8 sample:
  `0:01:48.626735`, slot `3`, `tex_fmt=0xa5`, stripped base format `0x85`,
  `fp_off=0xdda7f80`, `fp_ucode=2112`, `fp_ctrl=0x0`, `fp_texmask=0x1f`,
  `fp_texdims=0x195`, returned `view_fmt=0x2c image_fmt=0x2c`.
- The paired first-frame sample follows immediately at `0:01:48.627799`,
  slot `4`, `fp_off=0xdda9000`, `fp_ucode=2576`, `fp_texmask=0x3f`,
  `fp_texdims=0x555`, also returning `view_fmt=0x2c image_fmt=0x2c`.
- Later exact ARGB8 requests are dominated by slot `0` programs with
  `fp_ucode=608`, for example `fp_off=0xdd4ff80` and `fp_off=0xddcff80`.

Interpretation:

- The ARGB8 identity is not spurious. RPCS3 is seeing real ARGB8 sampler
  requests for the same memory range that previously appeared as the clean X32
  cache entry.
- The direct-upload path is reflecting real sampler state, so forcing these
  requests to use X32 is not a complete fix.
- The remaining likely problem is alias synchronization for the same RSX memory
  viewed as X32 float and ARGB8 color data. The next experiment should focus on
  GPU-resident same-memory alias/copy or compatible view handling rather than a
  CPU upload override.

## 2026-06-21 - Immediate clean X32-to-ARGB8 copy experiment

Tested a narrower version of the earlier alias-copy idea in local RPCS3
`rpcs3/Emu/RSX/Common/texture_cache.h`:

- For the exact first Tower ARGB8 request
  `0x341bf000..0x3442efff`, before the normal fast-search path discards
  `shader_read` locals, look for a clean exact X32_FLOAT `shader_read` section.
- If present, immediately create an ARGB8 temporary subresource by GPU-copying
  from the X32 source and return the copied view. This preserved the sampler's
  ARGB8 identity and avoided returning an X32 view directly.

Build:

```sh
cmake --build .d1/rpcs3-src/build-d1-gdb-llvm19-pbfix-sdlhid-off --target rpcs3 --parallel 8
```

Validation run:

- Artifact:
  `.d1/runlogs/graphics-tower-20260621-073222-immediate-x32-argb8-copy/`
- Server: v2 with fresh DB, `-seed tower-solo-gold`, main BAP
  `127.0.0.1:10000`, activity BAP `127.0.0.1:30001`, split STUN on
  `127.0.0.2`.
- Required deterministic flows:
  - `tools/input_examples/select_titan_launch_tower.yml`: status `ok`.
  - `tools/input_examples/wait_tower_post_launch.yml`: status `ok`.

Visual result:

- `select-titan-launch-tower-after-launch-45s.png`: still corrupt, with the
  black band and rainbow ship geometry.
- `wait-tower-post-launch-after-45s.png`: Tower HUD/radar rendered, but the
  world stayed flat overbright white/blue.

Log result from `RPCS3.log`:

- The immediate copy path fired: 80 sampled
  `D1 immediate clean X32->ARGB8 copy` lines, first at `0:01:50.825309` and
  last sampled at `0:05:48.822991`.
- Exact ARGB8 sampler requests still continued: 2188 exact ARGB8 sampler
  diagnostics for `0x341bf000`.
- Sampled direct ARGB8 CPU uploads still occurred: 64
  `D1 direct upload result diag: addr=0x341bf000 req_fmt=0x85` lines, first
  sampled at `0:04:31.558755`.
- There were still 22 sampled ARGB8-vs-X32 cache mismatches for
  `0x341bf000..0x3442efff`, including later cases where the X32 section was
  dirty/unlocked but synchronized/flushed.

Interpretation:

- Copying clean X32 GPU data into an ARGB8 temporary is not sufficient to fix
  the Tower corruption. It handles only the clean-source window and the bad
  ARGB8 CPU upload path reappears later when the X32 section is dirty/unlocked.
- Removed the immediate-copy experiment from active local RPCS3 source and
  rebuilt successfully. The active binary keeps the SPU shared-tail bypass and
  diagnostics, but not this failed behavior change.

## 2026-06-21 - Shared head-page prefix bypass failed validation

Tested a follow-up SPU DMA bypass for writes wholly inside the page immediately
before the first Tower texture:

- Prefix page: `0x341bc000..0x341bffff`
- First texture: `0x341bf000..0x3442efff`
- Candidate writes: SPU DMA PUTs from PC `0x20ebc` whose exact byte range ended
  before `0x341bf000`

Validation run:

- Artifact:
  `.d1/runlogs/graphics-tower-20260621-074652-shared-head-prefix-bypass/`
- Required deterministic flow attempt:
  `tools/input_examples/select_titan_launch_tower.yml`
- Recovery attempt:
  `tools/input_examples/from_charselect_titan_tower_launch_panel.yml`

Result:

- The full flow failed at the first post-character-select wait image:
  `flow-full-select-launch/006-wait_image-failure.png`.
- The recovery flow also failed:
  `flow-from-charselect-panel/008-wait_image-failure.png`.
- Both failure screenshots were still on character select. Manual remote-pad
  `cross`, remote-pad `clear` plus `cross`, and keyboard-mapped `tap cross` did
  not advance the client from that state.

Log result from `RPCS3.log`:

- The new bypass did fire for prefix-only writes, for example
  `D1 SPU DMA shared-head-prefix bypass` at `0:02:28.225881`.
- It did not address the real first-page dirty path. The same run still showed
  real first-texture DMA writes from PC `0x73a4` and reads from PC `0x748c` on
  fault page `0x341bc000..0x341bffff`, with dirty lifecycle diagnostics for
  base `0x341bf000`.
- Direct ARGB8 CPU uploads for `0x341bf000` still occurred.

Interpretation:

- The prefix-only shared-page false dirty may exist, but bypassing it does not
  remove the observed first-texture dirty/upload loop and regressed or wedged
  the deterministic navigation before Tower validation.
- Removed the executable head-prefix bypass from active local RPCS3 source and
  rebuilt. Kept only the observational `head_page` flag in the SPU DMA PUT
  diagnostic.
- Added a new diagnostic-only direct-upload byte sampler for the exact first
  Tower ARGB8 upload shape so the next run can distinguish stale/float CPU
  bytes from plausible ARGB8 color data without changing upload behavior.

## 2026-06-21 - ARGB8 direct CPU upload byte sampler

Ran the rebuilt diagnostic-only RPCS3 source after removing the failed
head-prefix bypass. The active local RPCS3 source kept the shared-tail SPU DMA
bypass and added only an observational byte sampler immediately before the
first Tower ARGB8 direct CPU upload.

Validation run:

- Artifact:
  `.d1/runlogs/graphics-tower-20260621-175927-argb8-cpu-bytes/`
- Server: v2 with fresh DB, `-seed tower-solo-gold`, main BAP
  `127.0.0.1:10000`, activity BAP `127.0.0.1:30001`, split STUN on
  `127.0.0.2`.
- Required deterministic flows:
  - `tools/input_examples/select_titan_launch_tower.yml`: status `ok`.
  - `tools/input_examples/wait_tower_post_launch.yml`: status `ok`.

Visual result:

- `select-titan-launch-tower-after-launch-45s.png`: still corrupt, with the
  black horizontal band and rainbow/corrupt ship geometry.
- `wait-tower-post-launch-after-45s.png`: already reached the `baboon` removal
  screen, so it is not a valid Tower visual sample. The wait-only 5s screenshot
  was also already on the same removal screen.

Log result from `RPCS3.log`:

- 53 sampled `D1 direct upload ARGB8 bytes diag` lines for exact
  `addr=0x341bf000`, `fmt=0x85`, `1024x624`, pitch `4096`.
- 85 sampled direct ARGB8 upload-result lines for the same range.
- 24 sampled ARGB8-vs-X32 cache mismatch lines for
  `0x341bf000..0x3442efff`.
- 3207 sampled ARGB8 `D1 fs texture upload diag` lines for `addr=0x341bf000`
  with `tex_base_fmt=0x85`, plus 63 sampled X32 lines with
  `tex_base_fmt=0x9c`.
- 151 dirty-lifecycle diagnostics for base `0x341bf000`.
- 139 SPU DMA PUT diagnostics with `head_page=1`.

The byte sampler saw no image-like row variation. Every sample had identical
words for row0, row_mid, and row_last. Unique row patterns were:

- 32 samples:
  `04c55a47,04c55a47,04c55a47,04c55a47`
- 13 samples:
  `04d31147,04d31147,04d31147,04d31147`
- 7 samples:
  `00d31147,00d31147,00d31147,00d31147`
- 1 sample:
  `00c55a47,00c55a47,00c55a47,00c55a47`

Representative first upload:

- `0:01:53.590548`: direct upload byte sample read row0/row1/mid/last as
  `04d31147` repeated.
- `0:01:53.590561`: cache mismatch showed the exact same range already had a
  clean locked X32 `shader_read` section:
  `base=0x341bf000 fmt=0x9c pitch=4096 dirty=0 locked=1 sync=1 flushed=1`.
- `0:01:53.590796`: the ARGB8 sampler request was real:
  `tex_fmt=0xa5 tex_base_fmt=0x85`, slot 3, `fp_ucode=2112`, returned
  `view_fmt=0x2c image_fmt=0x2c`.
- `0:01:53.636307`: the new ARGB8 upload was immediately dirtied again by a
  deferred read from SPU PC `0x748c` on the same invalidation span.

Interpretation:

- The direct ARGB8 CPU upload path is reading stale/alias-looking repeated
  words, not plausible ARGB8 texture data.
- The fast lookup repeatedly finds a clean exact X32 `shader_read` section for
  the same RSX memory, but the generic path discards it for ARGB8 requests
  because the format does not match, then falls through to CPU upload.
- The next behavior experiment should avoid direct CPU upload for this exact
  first Tower ARGB8 alias and instead build the ARGB8 view/copy from the
  existing GPU-resident X32 section.

## 2026-06-21 - Dynamic clean X32-to-ARGB8 alias copy experiment

Implemented a narrow local RPCS3 behavior experiment in
`rpcs3/Emu/RSX/Common/texture_cache.h`:

- For the exact first Tower ARGB8 request
  `0x341bf000..0x3442efff`, before generic fast-search filtering discards
  `shader_read` locals, look for a clean exact X32 `shader_read` section with
  matching `1024x624`, pitch `4096`.
- Return a deferred `copy_image_dynamic` ARGB8 alias from that X32 source
  instead of using a static temporary copy or direct CPU upload.

Build:

```sh
cmake --build build-d1-gdb-llvm19-pbfix-sdlhid-off --target rpcs3 --parallel 8
```

Build succeeded with only the usual FAudio alignment warning.

Validation run:

- Artifact:
  `.d1/runlogs/graphics-tower-20260621-182021-dynamic-x32-argb8-alias/`
- Server: v2 with fresh DB, `-seed tower-solo-gold`, main BAP
  `127.0.0.1:10000`, activity BAP `127.0.0.1:30001`, split STUN on
  `127.0.0.2`.
- Required deterministic flows:
  - `tools/input_examples/select_titan_launch_tower.yml`: status `ok`.
  - `tools/input_examples/wait_tower_post_launch.yml`: status `ok`.

Visual result:

- `select-titan-launch-tower-after-launch-45s.png`: still corrupt, with the
  black band and rainbow/corrupt ship geometry.
- `wait-tower-post-launch-after-45s.png`: reached in-game Tower/HUD, but the
  world was still flat overbright white/blue.

Log result from `RPCS3.log`:

- 80 sampled `D1 dynamic X32->ARGB8 alias copy` lines. The first sampled copy
  was at `0:01:49.431396`, using clean locked X32 source
  `fmt=0x9c dirty=0 locked=1 sync=1 flushed=1`.
- 0 sampled `D1 dynamic X32->ARGB8 alias miss` lines.
- Bad direct ARGB8 CPU upload was reduced but not eliminated:
  - 65 sampled direct ARGB8 upload-result lines.
  - 33 sampled byte-sampler lines, all with row0
    `04c55a47,04c55a47,04c55a47,04c55a47`.
- 26 sampled cache mismatch lines for `0x341bf000..0x3442efff`.

Interpretation:

- Dynamic copy from clean locked X32 is not sufficient. It did not fix visuals
  and direct CPU upload still reappeared.
- The remaining direct uploads correlate with exact X32 cache entries that are
  present but dirty/unlocked, for example at `0:05:20.169290`:
  `fmt=0x9c dirty=1 locked=0 prot=0 sync=1 flushed=1`.
- The next useful experiment is to broaden the alias source selection to
  present synchronized/flushed X32 sections even when they are marked
  dirty/unlocked, because the ARGB8 CPU source bytes are still demonstrably bad.

## 2026-06-21 - Dirty/unlocked X32-to-ARGB8 alias copy experiment

Broadened the previous alias experiment in local RPCS3
`rpcs3/Emu/RSX/Common/texture_cache.h`:

- For the exact first Tower ARGB8 request
  `0x341bf000..0x3442efff`, scan texture storage directly for the exact X32
  source in addition to the normal fast-search locals.
- Permit the X32 source even when marked dirty/unlocked if it still exists and
  reports `sync=1 flushed=1`.
- Continue returning a deferred `copy_image_dynamic` ARGB8 alias from that
  source.

Build:

```sh
cmake --build build-d1-gdb-llvm19-pbfix-sdlhid-off --target rpcs3 --parallel 8
```

Build succeeded with only the usual FAudio alignment warning.

Validation run:

- Artifact:
  `.d1/runlogs/graphics-tower-20260621-183224-dirty-x32-argb8-alias/`
- Server: v2 with fresh DB, `-seed tower-solo-gold`, main BAP
  `127.0.0.1:10000`, activity BAP `127.0.0.1:30001`, split STUN on
  `127.0.0.2`.
- Required deterministic flows:
  - `tools/input_examples/select_titan_launch_tower.yml`: status `ok`.
  - `tools/input_examples/wait_tower_post_launch.yml`: status `ok`.

Visual result:

- `select-titan-launch-tower-after-launch-45s.png`: still corrupt, with the
  black band and rainbow/corrupt ship geometry.
- `wait-tower-post-launch-after-45s.png`: already reached the `baboon` removal
  screen, so it is not a valid Tower visual sample.

Log result from `RPCS3.log`:

- 88 sampled `D1 dynamic X32->ARGB8 alias copy` lines.
- 17 sampled `D1 dynamic X32->ARGB8 alias miss` lines.
- Bad direct ARGB8 CPU upload remained:
  - 65 sampled direct ARGB8 upload-result lines.
  - 33 sampled byte-sampler lines.
- 5 sampled cache mismatch lines for `0x341bf000..0x3442efff`.

Representative miss:

- `0:03:08.078547`: alias miss with `locals=0 candidates=0`, immediately
  followed by a byte sample with every sampled row containing repeated
  `04d31147`.
- Later sampled misses showed the same `locals=0 candidates=0` shape, including
  `0:05:49.151278`.

Interpretation:

- Copying from available X32 GPU storage is not enough to fix the corruption.
  There are ARGB8 request windows where no exact X32 storage exists to copy
  from, and the visual corruption remains even when many alias copies fire.
- The root cause is likely earlier than the ARGB8 alias fallback. The run still
  shows repeated X32/Y16_X16 uploads and `D1 reusing shader_read as blit dst`
  events for both Tower ranges before the ARGB8 alias requests.
- Removed the failed alias-copy behavior from active local RPCS3 source after
  this run. Kept the diagnostic byte sampler and existing shared-tail SPU DMA
  bypass for the next investigation.

## 2026-06-21 - Tower blit execute/source diagnostics

Added diagnostic-only logging in local RPCS3
`rpcs3/Emu/RSX/Common/texture_cache.h`:

- `D1 blit source CPU bytes diag` samples the source bytes only when a Tower
  blit would have to upload a CPU-side source.
- `D1 blit execute diag` samples the finalized Tower blit state immediately
  before `blitter.scale_image()`: source/destination addresses, formats,
  contexts, typeless flags, rectangles, scales, cached section state, and
  preferred format.

Build:

```sh
cmake --build build-d1-gdb-llvm19-pbfix-sdlhid-off --target rpcs3 --parallel 8
```

Build succeeded with only the usual FAudio alignment warning.

Validation run:

- Artifact:
  `.d1/runlogs/graphics-tower-20260621-185010-blit-execute-diag/`
- Server: v2 with fresh DB, `-seed tower-solo-gold`, main BAP
  `127.0.0.1:10000`, activity BAP `127.0.0.1:30001`, split STUN on
  `127.0.0.2`.
- Required deterministic flows:
  - `tools/input_examples/select_titan_launch_tower.yml`: status `ok`.
  - `tools/input_examples/wait_tower_post_launch.yml`: status `ok`.

Visual result:

- `select-titan-launch-tower-after-launch-45s.png`: still corrupt, with the
  black band and rainbow/corrupt ship geometry.
- `wait-tower-post-launch-after-5s.png` and later wait-only screenshots were
  already on the `baboon` removal screen, so they are not valid Tower visual
  samples.

Log result from `RPCS3.log`:

- 160 sampled `D1 blit execute diag` lines.
- 0 sampled `D1 blit source CPU bytes diag` lines.
- 59 sampled `D1 reusing shader_read as blit dst` lines.
- 64 sampled `D1 overriding blit dst format` lines.
- 52 sampled X32 direct uploads for `addr=0x341bf000 req_fmt=0x9c`.
- 35 sampled Y16_X16_FLOAT direct uploads for `addr=0x3442f000 req_fmt=0x9f`.
- 51 sampled `D1 direct upload ARGB8 bytes diag` lines and 83 sampled direct
  ARGB8 upload-result lines for `0x341bf000`.
- 21 sampled cache mismatches for `req=0x341bf000`.

The blit diagnostics were consistent:

- All 160 sampled Tower blits were render-target source to local-memory
  destination (`src_rt=1 dst_rt=0`), not CPU-source blits.
- `0x341bf000` had 112 samples:
  `src_xfer_fmt=0x85 dst_xfer_fmt=0x9c`, `src_typeless=1`,
  `dst_typeless=0`. The destination context was `0x4` for the first 3 samples
  and `0x1` for 109 samples after shader-read reuse took over.
- `0x3442f000` had 48 samples:
  `src_xfer_fmt=0x85 dst_xfer_fmt=0x9f`, `src_typeless=0`,
  `dst_typeless=0`. The destination context was `0x4` for the first 2 samples
  and `0x1` for 46 samples after shader-read reuse took over.
- The first direct ARGB8 CPU upload at `0:02:09.647542` still read repeated
  `04d31147` words across row0/row1/mid/last. The immediately adjacent cache
  mismatch at `0:02:09.647582` showed a clean locked X32 section for the exact
  same range.

Interpretation:

- The sampled Tower blit source is not stale CPU memory; it is framebuffer
  storage.
- The remaining bad ARGB8 CPU-upload path is downstream of the render-target
  blits and still reads repeated SPU/DMA-looking words from RSX memory.
- The X32/Y16 blit destination identity is still suspicious, but the source
  fallback path is not the root cause.

## 2026-06-21 - First-range ARGB8 destination experiment

Tested whether the first Tower range is corrupted by forcing the render-target
copy into an X32_FLOAT destination. The local RPCS3 experiment changed only
`d1_tower_graphics_format(0x341bf000)` from `CELL_GCM_TEXTURE_X32_FLOAT` to
`CELL_GCM_TEXTURE_A8R8G8B8`, leaving the second range
`0x3442f000 -> CELL_GCM_TEXTURE_Y16_X16_FLOAT`.

Build:

```sh
cmake --build build-d1-gdb-llvm19-pbfix-sdlhid-off --target rpcs3 --parallel 8
```

Build succeeded with only the usual FAudio alignment warning.

Validation run:

- Artifact:
  `.d1/runlogs/graphics-tower-20260621-190201-first-range-argb8-dst/`
- Server: v2 with fresh DB, `-seed tower-solo-gold`, main BAP
  `127.0.0.1:10000`, activity BAP `127.0.0.1:30001`, split STUN on
  `127.0.0.2`.
- Required deterministic flows:
  - `tools/input_examples/select_titan_launch_tower.yml`: status `ok`.
  - `tools/input_examples/wait_tower_post_launch.yml`: status `ok`.

Visual result:

- `select-titan-launch-tower-after-launch-45s.png`: still corrupt, with the
  black band and rainbow/corrupt ship geometry.
- `wait-tower-post-launch-after-45s.png`: reached a Tower-like HUD/radar frame,
  but the world was still flat overbright white/blue with blocky geometry.

Log result from `RPCS3.log`:

- 163 sampled `D1 blit execute diag` lines.
- 47 sampled `D1 reusing shader_read as blit dst` lines.
- 65 sampled `D1 overriding blit dst format` lines. For `0x341bf000`, the
  override became a no-op: `old_fmt=0x85 new_fmt=0x85`.
- 51 sampled direct ARGB8 byte lines and 83 sampled direct ARGB8 upload-result
  lines for `0x341bf000`.
- 32 sampled cache mismatches for `req=0x341bf000`.

Important detail:

- The experiment inverted the format conflict rather than removing it. The
  first sampled mismatch at `0:01:47.373627` was an X32 request
  (`fmt=0x9c`) colliding with an ARGB8 cached section (`fmt=0x85`), instead of
  the baseline ARGB8 request colliding with X32.
- All sampled first-range blits used
  `src_xfer_fmt=0x85 dst_xfer_fmt=0x85`, so the behavior change was active.

Interpretation:

- Keeping the first range ARGB8 is not a fix. It avoids the dominant ARGB8-vs-X32
  mismatch shape but creates the opposite X32-vs-ARGB8 mismatch and still leaves
  both the fly-in and Tower visually corrupt.
- Removed the behavior experiment after the run and rebuilt the local RPCS3
  binary back to the prior `0x341bf000 -> X32_FLOAT` baseline. The diagnostic
  `D1 blit execute`/`D1 blit source CPU bytes` logging remains active.

## 2026-06-22 - Disable shader-read blit-destination reuse experiment

Tested whether the Tower corruption came from reusing `shader_read` texture
cache sections as GPU blit destinations for the two forced Tower ranges. The
local RPCS3 experiment changed only the blit destination search for
`d1_preferred_dst_format`:

- Do not add `texture_upload_context::shader_read` to the destination
  `required_type_mask`.
- Do not special-case `shader_read` as an accepted destination when
  `skip_if_collision_exists` is active.
- Keep `0x341bf000 -> CELL_GCM_TEXTURE_X32_FLOAT` and
  `0x3442f000 -> CELL_GCM_TEXTURE_Y16_X16_FLOAT`.
- Keep the existing diagnostic logging.

Build:

```sh
cmake --build build-d1-gdb-llvm19-pbfix-sdlhid-off --target rpcs3 --parallel 8
```

Build succeeded with only the usual FAudio alignment warning.

Validation run:

- Artifact:
  `.d1/runlogs/graphics-tower-20260622-avoid-shader-read-dst/`
- Server: v2 with fresh DB, `-seed tower-solo-gold`, main BAP
  `127.0.0.1:10000`, activity BAP `127.0.0.1:30001`, split STUN on
  `127.0.0.2`.
- Required deterministic flows:
  - `tools/input_examples/select_titan_launch_tower.yml`: status `ok`.
  - `tools/input_examples/wait_tower_post_launch.yml`: status `ok`.

Visual result:

- `select-titan-launch-tower-after-launch-45s.png`: still corrupt, with the
  black band and rainbow/corrupt ship geometry.
- `wait-tower-post-launch-after-45s.png`: already reached the `baboon` removal
  screen, so it is not a valid Tower visual sample.

Log result from `RPCS3.log`:

- 157 sampled `D1 blit execute diag` lines.
- 0 sampled `D1 reusing shader_read as blit dst` lines, confirming the
  experiment was active.
- 62 sampled `D1 overriding blit dst format` lines.
- 49 sampled `D1 direct upload ARGB8 bytes diag` lines for `0x341bf000`.
- 81 sampled direct ARGB8 upload-result lines for `0x341bf000`.
- 47 sampled direct X32 upload-result lines for `0x341bf000`.
- 36 sampled direct Y16_X16_FLOAT upload-result lines for `0x3442f000`.
- 16 sampled cache mismatches for `req=0x341bf000`.
- 40 sampled X32 upload misses for `0x341bf000`; 18 sampled X32 fast lookups
  had `locals=0`.

Important detail:

- Removing shader-read destination reuse kept sampled Tower blit destinations
  as `blit_engine_dst` (`dst_ctx=0x4`) instead of `shader_read`, but it did not
  preserve an exact GPU section through all sampler lookup windows.
- The run immediately showed repeated X32/Y16 direct CPU uploads for the Tower
  ranges, and later still hit the bad ARGB8 CPU upload path with repeated
  `04d31147`/`04c55a47` words.

Interpretation:

- Simply disabling `shader_read` destination reuse is not a fix. It removes the
  suspicious context merge, but makes the cache lifetime worse by creating more
  direct CPU upload windows for the same ranges.
- The corruption is still best framed as a same-address, multi-format GPU cache
  identity/lifetime issue. Future work should avoid treating
  `shader_read`-reuse disablement as a standalone solution; it likely needs a
  way to keep both the X32/Y16 blit-written GPU identity and later ARGB8/X32
  sampler identities GPU-resident without falling back to CPU memory.
- Removed the behavior experiment after the run and rebuilt the local RPCS3
  binary back to the prior baseline. The diagnostic `D1 blit execute` and
  `D1 blit source CPU bytes` logging remains active.

## 2026-06-22 - Transient X32-to-ARGB8 sampler copy experiments

Tested whether the remaining Tower corruption came specifically from ARGB8
sampler lookups at `0x341bf000` falling back to CPU memory while an exact X32
GPU section for the same range existed. The local RPCS3 experiment added a
special `fast_texture_search()` fallback for ARGB8 requests at `0x341bf000`
(`1024x624`, pitch `4096`, linear, one mip) that returned a transient
`copy_image_static` descriptor from the same-range X32 GPU image with
`do_not_cache = true`.

Clean-section run:

- Artifact:
  `.d1/runlogs/graphics-tower-20260622-transient-argb8-from-x32/`
- Server: v2 with fresh DB, `-seed tower-solo-gold`, main BAP
  `127.0.0.1:10000`, activity BAP `127.0.0.1:30001`, split STUN on
  `127.0.0.2`.
- Required deterministic flows:
  - `tools/input_examples/select_titan_launch_tower.yml`: status `ok`.
  - `tools/input_examples/wait_tower_post_launch.yml`: status `ok`.
- Visual result:
  - `select-titan-launch-tower-after-launch-45s.png`: still corrupt, with the
    black band and rainbow/corrupt ship geometry.
  - wait-only 45s reached the `baboon` removal screen, so it was not a valid
    Tower visual sample.
- Log result from `RPCS3.log`:
  - 68 sampled `D1 transient X32->ARGB8 sampler copy diag` lines.
  - 32 sampled `D1 direct upload ARGB8 bytes diag` lines for `0x341bf000`.
  - 64 sampled direct ARGB8 upload-result lines for `0x341bf000`.
  - 23 sampled cache mismatches for `req=0x341bf000`.
  - 155 sampled `D1 blit execute diag` lines.
  - 51 sampled `D1 reusing shader_read as blit dst` lines.
  - 2351 sampled first-range FS uploads had `ext_do_not_cache=1`.

Important detail:

- The clean transient path fired and reduced the early ARGB8 CPU upload path,
  but it did not remove it. A representative remaining direct upload at
  `0:04:50.577690` still read repeated `04c55a47`/`24c55a47` words from CPU
  memory; the adjacent cache mismatch showed the exact X32 section existed but
  was dirty/unlocked (`fmt=0x9c`, `ctx=0x1`, `dirty=1`, `locked=0`,
  `flushable=0`, `sync=1`, `flushed=1`).

Dirty-section extension:

- Extended the same ARGB8 fallback to also find an exact dirty X32 section via
  `find_cached_texture(memory_range, x32_attr, false, true, true)` and return a
  transient `copy_image_static` descriptor from that GPU image.
- Build:

```sh
cmake --build build-d1-gdb-llvm19-pbfix-sdlhid-off --target rpcs3 --parallel 8
```

- Build succeeded with only the usual FAudio alignment warning.
- Artifact:
  `.d1/runlogs/graphics-tower-20260622-transient-dirty-argb8-from-x32/`
- Required deterministic flows:
  - `tools/input_examples/select_titan_launch_tower.yml`: status `ok`.
  - `tools/input_examples/wait_tower_post_launch.yml`: status `ok`.
- Visual result:
  - `select-titan-launch-tower-after-launch-45s.png`: still corrupt, with the
    black band and rainbow/corrupt ship geometry.
  - `wait-tower-post-launch-after-45s.png`: `baboon` removal screen, not a
    valid Tower visual sample.
- Log result from `RPCS3.log`:
  - 64 sampled `D1 transient dirty X32->ARGB8 sampler copy diag` lines.
  - 68 sampled clean `D1 transient X32->ARGB8 sampler copy diag` lines.
  - 0 sampled `D1 direct upload ARGB8 bytes diag` lines for `0x341bf000`.
  - 0 sampled direct ARGB8 upload-result lines for `0x341bf000`.
  - 0 sampled cache mismatches for `req=0x341bf000`.
  - 31 sampled direct X32 upload-result lines for `0x341bf000`.
  - 56 sampled direct Y16_X16_FLOAT upload-result lines for `0x3442f000`.
  - 160 sampled `D1 blit execute diag` lines.
  - 58 sampled `D1 reusing shader_read as blit dst` lines.
  - 64 sampled `D1 overriding blit dst format` lines.
  - 130 sampled dirty lifecycle lines for
    `deferred-nonflushable-set-dirty ... base=0x341bf000 fmt=0x9c`.
  - 2688 sampled first-range FS uploads had `ext_do_not_cache=1`.

Interpretation:

- The dirty-section extension proves the sampled ARGB8 CPU fallback and
  ARGB8-vs-X32 cache mismatch path can be bypassed, but bypassing it is still
  not sufficient to fix the visible corruption.
- The corruption likely already exists in the X32/Y16 GPU data, the source
  render target, or the typeless/format interpretation used to produce those
  GPU copies. The next useful target is earlier than the ARGB8 sampler fallback:
  compare the render-target source/native format and the X32/Y16 forced
  destination interpretation, or try a narrower experiment around the blit
  conversion itself rather than later sampler aliasing.
- Removed both transient sampler-copy fallbacks after the failed run and rebuilt
  the local RPCS3 binary back to the diagnostic baseline. The diagnostic
  `D1 blit execute`, direct-upload, cache-mismatch, and dirty-lifecycle logging
  remains active.

## 2026-06-22 - Dirty same-format GPU reuse plus ARGB8-copy experiment

Tested the next combined hypothesis after the dirty ARGB8 fallback: eliminate
the ARGB8 CPU upload path and also bypass same-format X32/Y16 CPU uploads when
an exact dirty GPU section still exists.

Local RPCS3 experiment in `fast_texture_search()`:

- Re-added the transient ARGB8 `0x341bf000` fallback from the prior run:
  exact ARGB8 requests copy from an exact clean or dirty X32 GPU section with
  `copy_image_static` and `do_not_cache = true`.
- Added a same-format fallback for the exact Tower float requests:
  - `0x341bf000`, `CELL_GCM_TEXTURE_X32_FLOAT`, `1024x624`, pitch `4096`.
  - `0x3442f000`, `CELL_GCM_TEXTURE_Y16_X16_FLOAT`, `1024x624`, pitch `4096`.
  - If `find_cached_texture(..., allow_dirty=true)` found an exact dirty
    `shader_read` or `blit_engine_dst` section, return that GPU view instead of
    falling through to direct CPU upload.

Build:

```sh
cmake --build build-d1-gdb-llvm19-pbfix-sdlhid-off --target rpcs3 --parallel 8
```

Build succeeded with only the usual FAudio alignment warning.

Validation run:

- Artifact:
  `.d1/runlogs/graphics-tower-20260622-dirty-sameformat-plus-argb8-copy/`
- Server: v2 with fresh DB, `-seed tower-solo-gold`, main BAP
  `127.0.0.1:10000`, activity BAP `127.0.0.1:30001`, split STUN on
  `127.0.0.2`.
- Required deterministic flows:
  - `tools/input_examples/select_titan_launch_tower.yml`: status `ok`.
  - `tools/input_examples/wait_tower_post_launch.yml`: status `ok`.

Visual result:

- `select-titan-launch-tower-after-launch-5s.png`: worse than baseline, with an
  overbright/washed ship silhouette.
- `select-titan-launch-tower-after-launch-25s.png`: worse than baseline, with a
  large black rectangular block across the scene.
- `select-titan-launch-tower-after-launch-45s.png`: still corrupt, with the
  black band and rainbow/corrupt ship geometry.
- `wait-tower-post-launch-after-45s.png`: reached a Tower-like HUD/radar frame,
  but the world was flat/overbright with blocky geometry.

Log result from `RPCS3.log`:

- 77 sampled `D1 dirty same-format GPU reuse diag` lines:
  - 64 for `0x341bf000` X32.
  - 13 for `0x3442f000` Y16_X16_FLOAT.
- 66 sampled `D1 transient dirty X32->ARGB8 sampler copy diag` lines.
- 66 sampled clean `D1 transient X32->ARGB8 sampler copy diag` lines.
- 0 sampled `D1 direct upload ARGB8 bytes diag` lines for `0x341bf000`.
- 0 sampled direct ARGB8 upload-result lines for `0x341bf000`.
- 0 sampled cache mismatches for `req=0x341bf000`.
- 35 sampled direct X32 upload-result lines for `0x341bf000`.
- 21 sampled direct Y16_X16_FLOAT upload-result lines for `0x3442f000`.
- 153 sampled `D1 blit execute diag` lines.
- 42 sampled `D1 reusing shader_read as blit dst` lines.
- 60 sampled `D1 overriding blit dst format` lines.
- 2339 sampled first-range FS uploads had `ext_do_not_cache=1`.

Interpretation:

- Reusing exact dirty same-format GPU sections is not safe for this scene. It
  visibly regresses the fly-in while still failing to fix the later corruption.
- The sampled ARGB8 CPU upload/mismatch path was fully bypassed again, so that
  path is not the root cause.
- The remaining direct X32/Y16 uploads and the worse visuals suggest dirty GPU
  sections do contain stale or intermediate data at some reuse points; blindly
  sampling them is worse than letting RPCS3 recreate from CPU memory.
- Removed the combined behavior experiment after the run and rebuilt the local
  RPCS3 binary back to the diagnostic baseline. Keep future work focused on
  earlier blit/source interpretation or more precise validity tracking, not
  dirty-section view reuse.

## 2026-06-22 - Vertex texture diagnostic for Tower ranges

Checked whether the two suspect Tower ranges are also being bound through the
vertex texture path. This was motivated by the geometry-like corruption in the
ship fly-in and by the failed sampler-copy experiments, which proved that
eliminating the later ARGB8 fragment sampler fallback is not enough.

Local RPCS3 diagnostic in `rpcs3/Emu/RSX/VK/VKDraw.cpp`:

- Added `D1 vs texture upload diag` logging after vertex texture upload and
  validation for exact addresses `0x341bf000` and `0x3442f000`.
- The log includes slot, texture format, size, pitch, location, dirty flags,
  vertex-program texture mask/dimension, descriptor context/class/type/cyclic
  state, image/view formats and dimensions, external subresource fields, format
  bits, and remap values.
- This was diagnostic-only; no rendering behavior was changed.

Build:

```sh
cmake --build build-d1-gdb-llvm19-pbfix-sdlhid-off --target rpcs3 --parallel 8
```

Build succeeded with only the usual FAudio alignment warning.

Validation run:

- Artifact:
  `.d1/runlogs/graphics-tower-20260622-vs-texture-diag/`
- Server: v2 with fresh DB, `-seed tower-solo-gold`, main BAP
  `127.0.0.1:10000`, activity BAP `127.0.0.1:30001`, split STUN on
  `127.0.0.2`.
- Required deterministic flows:
  - `tools/input_examples/select_titan_launch_tower.yml`: status `ok`.
  - `tools/input_examples/wait_tower_post_launch.yml`: status `ok`.

Visual result:

- `select-titan-launch-tower-after-launch-45s.png`: same baseline-style
  corruption, with the black diagonal band and rainbow/corrupt ship body.
- `wait-tower-post-launch-after-45s.png`: `baboon` removal screen, not a valid
  Tower visual sample.

Log result from `RPCS3.log`:

- 0 sampled `D1 vs texture upload diag` lines.
- 3308 sampled `D1 fs texture upload diag` lines for `addr=0x341bf000`.
- 11 sampled `D1 fs texture upload diag` lines for `addr=0x3442f000`.
- 53 sampled `D1 direct upload ARGB8 bytes diag` lines.
- 85 sampled direct ARGB8 upload-result lines for `addr=0x341bf000`
  (`req_fmt=0x85`).
- 75 sampled direct X32 upload-result lines for `addr=0x341bf000`
  (`req_fmt=0x9c`).
- 16 sampled direct Y16_X16_FLOAT upload-result lines for `addr=0x3442f000`
  (`req_fmt=0x9f`).
- 160 sampled direct upload-result lines total for `addr=0x341bf000`.
- 20 sampled cache-mismatch lines for `req=0x341bf000`.
- 164 sampled `D1 blit execute diag` lines.
- 66 sampled `D1 overriding blit dst format` lines.
- 61 sampled `D1 reusing shader_read as blit dst` lines.

Interpretation:

- In this run, the exact suspect ranges are not uploaded through the vertex
  texture path. They are still heavily present in the fragment texture path,
  especially `0x341bf000`.
- The geometry-looking fly-in corruption is therefore not explained by those
  exact ranges being sampled as vertex textures.
- The next useful diagnostic target remains earlier than the ARGB8 fallback:
  sample the direct CPU-upload bytes for the X32/Y16 exact requests, or expand
  the blit diagnostics to capture the actual Vulkan source/destination formats
  and conversion path used when these forced destinations are produced.

## 2026-06-22 - Direct X32/Y16 CPU-upload byte diagnostic

Added the next diagnostic suggested by the vertex-texture run: sample the CPU
memory bytes immediately before `upload_image_from_cpu()` for the exact Tower
float direct-upload fallbacks.

Local RPCS3 diagnostic in `rpcs3/Emu/RSX/Common/texture_cache.h`:

- Kept the existing `D1 direct upload ARGB8 bytes diag` block.
- Added `D1 direct upload float bytes diag` for:
  - `0x341bf000`, `CELL_GCM_TEXTURE_X32_FLOAT`, `1024x624`, pitch `4096`.
  - `0x3442f000`, `CELL_GCM_TEXTURE_Y16_X16_FLOAT`, `1024x624`, pitch `4096`.
- Each sample logs four 32-bit words from row 0, row 1, the middle row, and the
  last row. The sample point is after texture-cache invalidation and before the
  CPU upload call, so it records the source bytes RPCS3 is about to upload.
- This was diagnostic-only; no rendering behavior was changed.

Build:

```sh
cmake --build build-d1-gdb-llvm19-pbfix-sdlhid-off --target rpcs3 --parallel 8
```

Build succeeded with only the usual FAudio alignment warning.

Validation runs:

- First attempt:
  `.d1/runlogs/graphics-tower-20260622-float-direct-upload-bytes/`
  - `tools/input_examples/select_titan_launch_tower.yml` failed at step 3
    waiting for the character-select sidecar. The client had progressed to the
    black loading spinner; this run was preserved as a failed boot attempt.
  - Even this failed attempt produced 66 `D1 direct upload float bytes diag`
    samples.
- Successful retry:
  `.d1/runlogs/graphics-tower-20260622-float-direct-upload-bytes-retry/`
  - Server: v2 with fresh DB, `-seed tower-solo-gold`, main BAP
    `127.0.0.1:10000`, activity BAP `127.0.0.1:30001`, split STUN on
    `127.0.0.2`.
  - `tools/input_examples/select_titan_launch_tower.yml`: status `ok`.
  - `tools/input_examples/wait_tower_post_launch.yml`: status `ok`.

Visual result from the successful retry:

- `select-titan-launch-tower-after-launch-45s.png`: baseline-style corruption
  remained, with the black diagonal band and rainbow/corrupt ship body.
- `wait-tower-post-launch-after-45s.png`: `baboon` removal screen, not a valid
  Tower visual sample.

Log result from successful retry `RPCS3.log`:

- 120 sampled `D1 direct upload float bytes diag` lines:
  - 88 for `addr=0x341bf000`.
  - 32 for `addr=0x3442f000`.
- 51 sampled `D1 direct upload ARGB8 bytes diag` lines.
- 0 sampled `D1 vs texture upload diag` lines.
- 2742 sampled `D1 fs texture upload diag` lines for `addr=0x341bf000`.
- 11 sampled `D1 fs texture upload diag` lines for `addr=0x3442f000`.
- 83 sampled direct ARGB8 upload-result lines for `addr=0x341bf000`
  (`req_fmt=0x85`).
- 72 sampled direct X32 upload-result lines for `addr=0x341bf000`
  (`req_fmt=0x9c`).
- 16 sampled direct Y16_X16_FLOAT upload-result lines for `addr=0x3442f000`
  (`req_fmt=0x9f`).
- 17 sampled cache-mismatch lines for `req=0x341bf000`.
- 161 sampled `D1 blit execute diag` lines.
- 64 sampled `D1 overriding blit dst format` lines.
- 60 sampled `D1 reusing shader_read as blit dst` lines.
- 0 sampled `D1 blit source CPU bytes diag` lines.

Grouped byte patterns from the successful retry:

- `0x341bf000` X32 samples were full-texture uniform at the sampled rows:
  - 41 samples repeated `04c55a47`.
  - 33 samples repeated `00d31147`.
  - 8 samples repeated `00c55a47`.
  - 3 samples repeated `04d31147`.
  - 2 samples repeated `049e193e`.
  - 1 sample repeated `7f9e193e`.
- `0x3442f000` Y16_X16 samples were full-texture uniform in every sampled line:
  - 32 samples repeated `00ff0000`.
- ARGB8 direct-upload byte samples were also mostly full-texture uniform:
  - 26 samples repeated `00c55a47`.
  - 17 samples repeated `00d31147`.
  - 3 samples repeated `04c55a47`.
  - 3 samples repeated `04d31147`.
  - 2 samples had `7fc55a47` in the first sampled rows and `00c55a47` in the
    middle/last sampled rows.

Interpretation:

- The direct CPU-upload fallback for the exact float ranges is not seeing
  plausible varied image data. It repeatedly uploads full-frame uniform words
  from CPU memory.
- This explains why the later ARGB8 CPU fallback is suspicious, but it also
  shows the problem exists earlier for X32/Y16 direct uploads. The ARGB8 path is
  only one consumer of the same stale or non-image CPU memory.
- Since dirty same-format GPU reuse visibly regressed the scene, the fix is not
  to blindly reuse dirty GPU sections. The next useful behavior experiment is a
  narrow one around these exact direct float fallbacks: suppress or replace the
  uniform CPU fallback to see how much of the fly-in corruption it contributes,
  while continuing to investigate why the valid GPU producer for these ranges is
  unavailable or marked dirty at the upload point.

## 2026-06-22 - Zero uniform X32/Y16 direct-upload fallback experiment

Tested whether the uniform direct CPU uploads identified above are materially
driving the visible corruption. This is not a proposed fix; it is a controlled
behavior experiment that keeps the original byte logging and temporarily zeros
the exact VM-backed source range only for uniform sampled rows.

Local RPCS3 experiment in `rpcs3/Emu/RSX/Common/texture_cache.h`:

- For the exact float direct-upload fallbacks:
  - `0x341bf000`, `CELL_GCM_TEXTURE_X32_FLOAT`, `1024x624`, pitch `4096`.
  - `0x3442f000`, `CELL_GCM_TEXTURE_Y16_X16_FLOAT`, `1024x624`, pitch `4096`.
- Sample row 0, row 1, the middle row, and the last row immediately before
  `upload_image_from_cpu()`.
- If all sampled words match, back up the VM range, zero it, call the normal
  VM-backed uploader, then restore the original bytes immediately after the
  upload call. This avoids feeding local host pointers into the uploader's
  zero-copy/DMA path.
- Added `D1 zeroing uniform float direct upload diag` and
  `D1 zeroed direct upload result diag`.

Build:

```sh
cmake --build build-d1-gdb-llvm19-pbfix-sdlhid-off --target rpcs3 --parallel 8
```

Build succeeded with only the usual FAudio alignment warning.

Validation run:

- Artifact:
  `.d1/runlogs/graphics-tower-20260622-zero-uniform-float-direct-upload/`
- Server: v2 with fresh DB, `-seed tower-solo-gold`, main BAP
  `127.0.0.1:10000`, activity BAP `127.0.0.1:30001`, split STUN on
  `127.0.0.2`.
- Required deterministic flows:
  - `tools/input_examples/select_titan_launch_tower.yml`: status `ok`.
  - `tools/input_examples/wait_tower_post_launch.yml`: status `ok`.

Visual result:

- `select-titan-launch-tower-after-launch-5s.png`: much cleaner than baseline;
  the ship and Earth render normally.
- `select-titan-launch-tower-after-launch-25s.png`: also much cleaner than
  baseline; the ship is small but coherent, with no large black band or rainbow
  ship corruption.
- `select-titan-launch-tower-after-launch-45s.png`: corruption returns with the
  black diagonal band and rainbow/corrupt ship body.
- `wait-tower-post-launch-after-45s.png`: `baboon` removal screen, not a valid
  Tower visual sample.

Log result from `RPCS3.log`:

- 120 sampled `D1 direct upload float bytes diag` lines.
- 102 sampled `D1 zeroing uniform float direct upload diag` lines:
  - 65 for `addr=0x341bf000`.
  - 37 for `addr=0x3442f000`.
- 70 sampled `D1 zeroed direct upload result diag` lines:
  - 49 for `addr=0x341bf000`.
  - 21 for `addr=0x3442f000`.
- 52 sampled `D1 direct upload ARGB8 bytes diag` lines.
- 3096 sampled `D1 fs texture upload diag` lines for `addr=0x341bf000`.
- 11 sampled `D1 fs texture upload diag` lines for `addr=0x3442f000`.
- 84 sampled direct ARGB8 upload-result lines for `addr=0x341bf000`
  (`req_fmt=0x85`).
- 8 sampled normal direct X32 upload-result lines for `addr=0x341bf000`
  (`req_fmt=0x9c`), after the zeroed-return path handled the uniform sampled
  cases.
- 42 sampled normal direct Y16_X16_FLOAT upload-result lines for
  `addr=0x3442f000` (`req_fmt=0x9f`), after the zeroed-return path handled the
  uniform sampled cases.
- 2 sampled float byte lines had `uniform=0`; both were `0x3442f000` samples
  with zeroed first rows and `00ff0000` in the middle and/or last sampled rows.
- 18 sampled cache-mismatch lines for `req=0x341bf000`.
- 163 sampled `D1 blit execute diag` lines.
- 65 sampled `D1 overriding blit dst format` lines.
- 60 sampled `D1 reusing shader_read as blit dst` lines.

Interpretation:

- Replacing the uniform X32/Y16 CPU fallback with zero data materially improves
  the early and middle fly-in, so those stale uniform direct uploads are a real
  contributor to the corruption.
- The late `45s` corruption still returns, so the float fallback is not the only
  path. The remaining ARGB8 direct CPU fallback is still active and still logs
  mostly uniform bytes; that is the next narrow experiment.
- A real fix still needs to recover or preserve the valid GPU-produced data, or
  prevent stale CPU memory from becoming authoritative for these ranges. Blind
  dirty GPU reuse is already known to be unsafe.

## 2026-06-22 - Zero uniform ARGB8 plus X32/Y16 direct-upload fallback experiment

Extended the prior experiment to the remaining exact ARGB8 fallback at
`0x341bf000`. The float zeroing remained active, so this tested the combined
effect of suppressing sampled-uniform direct CPU uploads for all three exact
Tower formats.

Local RPCS3 experiment in `rpcs3/Emu/RSX/Common/texture_cache.h`:

- Kept the uniform X32/Y16 zero/restore path from the previous run.
- Added the same sampled-row uniform check for:
  - `0x341bf000`, `CELL_GCM_TEXTURE_A8R8G8B8`, `1024x624`, pitch `4096`.
- If ARGB8 sampled rows are uniform, back up the VM range, zero it, call the
  normal VM-backed uploader, restore the original bytes, and return the uploaded
  section.
- Added `D1 zeroing uniform ARGB8 direct upload diag` and
  `D1 zeroed ARGB8 direct upload result diag`.

Build:

```sh
cmake --build build-d1-gdb-llvm19-pbfix-sdlhid-off --target rpcs3 --parallel 8
```

Build succeeded with only the usual FAudio alignment warning.

Validation run:

- Artifact:
  `.d1/runlogs/graphics-tower-20260622-zero-uniform-all-direct-upload/`
- Server: v2 with fresh DB, `-seed tower-solo-gold`, main BAP
  `127.0.0.1:10000`, activity BAP `127.0.0.1:30001`, split STUN on
  `127.0.0.2`.
- Required deterministic flows:
  - `tools/input_examples/select_titan_launch_tower.yml`: status `ok`.
  - `tools/input_examples/wait_tower_post_launch.yml`: status `ok`.

Visual result:

- `select-titan-launch-tower-after-launch-5s.png`: clean ship/Earth frame.
- `select-titan-launch-tower-after-launch-25s.png`: clean ship/Earth frame.
- `select-titan-launch-tower-after-launch-45s.png`: late corruption still
  returned with the black diagonal band and rainbow/corrupt ship body.
- `wait-tower-post-launch-after-45s.png`: did not hit the `baboon` screen.
  Instead, it reached a Tower-like HUD/radar frame, but the world render was
  severely corrupted as a mostly white/blue blocky view.

Log result from `RPCS3.log`:

- 74 sampled `D1 zeroing uniform ARGB8 direct upload diag` lines.
- 42 sampled `D1 zeroed ARGB8 direct upload result diag` lines.
- 92 sampled `D1 zeroing uniform float direct upload diag` lines.
- 60 sampled `D1 zeroed direct upload result diag` lines for the float path.
- 50 sampled `D1 direct upload ARGB8 bytes diag` lines.
- 116 sampled `D1 direct upload float bytes diag` lines.
- 2668 sampled `D1 fs texture upload diag` lines for `addr=0x341bf000`.
- 10 sampled `D1 fs texture upload diag` lines for `addr=0x3442f000`.
- 72 sampled normal direct ARGB8 upload-result lines for `addr=0x341bf000`
  (`req_fmt=0x85`), after the zeroed-return path handled uniform sampled cases.
- 20 sampled normal direct X32 upload-result lines for `addr=0x341bf000`
  (`req_fmt=0x9c`), after the zeroed-return path handled uniform sampled cases.
- 36 sampled normal direct Y16_X16_FLOAT upload-result lines for
  `addr=0x3442f000` (`req_fmt=0x9f`), after the zeroed-return path handled
  uniform sampled cases.
- 26 sampled cache-mismatch lines for `req=0x341bf000`.
- 159 sampled `D1 blit execute diag` lines.
- 63 sampled `D1 overriding blit dst format` lines.
- 51 sampled `D1 reusing shader_read as blit dst` lines.

Sampled byte-pattern notes:

- ARGB8 still had 12 sampled `uniform=0` lines, including rows where most words
  repeated but one sampled row had a different high byte such as `24c55a47`.
- Float had 33 sampled `uniform=0` lines. Most of these were later
  `0x3442f000` samples with varied-looking Y16/X16 rows rather than the earlier
  full-frame `00ff0000` pattern.

Interpretation:

- Zeroing the ARGB8 uniform fallback did not resolve the late 45s corruption.
  It also changed post-launch behavior enough to avoid the usual `baboon` screen
  in this run, but the reached Tower-like frame was still graphically unusable.
- The combined result reinforces that stale/uniform CPU fallback uploads are
  harmful, but simply replacing them with zero data is not sufficient.
- Later non-uniform direct uploads remain active, especially for `0x3442f000`.
  The next narrowing step is either to suppress all exact direct CPU fallbacks
  for these ranges regardless of the sampled uniform heuristic, or to find why
  the GPU-produced section is unavailable at the fallback point without blindly
  trusting dirty sections.

Cleanup:

- Removed the temporary ARGB8/X32/Y16 zeroing behavior after the experiment.
- Kept the diagnostic byte sampling, direct upload result logging, fragment and
  vertex texture upload diagnostics, blit diagnostics, and dirty/invalidation
  diagnostics.
- Rebuilt the local RPCS3 binary back to this diagnostic-only baseline. Build
  succeeded with only the usual FAudio alignment warning.

## 2026-06-22 - Zero all exact ARGB8/X32/Y16 direct-upload fallback experiment

Extended the prior suppression test from sampled-uniform direct uploads to all
exact Tower direct CPU fallbacks for the three known suspect shapes. This was a
behavior experiment only, not a candidate fix.

Local RPCS3 experiment in `rpcs3/Emu/RSX/Common/texture_cache.h`:

- For every exact direct CPU fallback upload matching:
  - `0x341bf000`, `CELL_GCM_TEXTURE_A8R8G8B8`, `1024x624`, pitch `4096`.
  - `0x341bf000`, `CELL_GCM_TEXTURE_X32_FLOAT`, `1024x624`, pitch `4096`.
  - `0x3442f000`, `CELL_GCM_TEXTURE_Y16_X16_FLOAT`, `1024x624`, pitch `4096`.
- Backed up the VM source range, zeroed the VM bytes, called the normal
  `upload_image_from_cpu()` path, then restored the original bytes.
- Added temporary `D1 zeroing all exact direct upload diag` logging. The
  existing byte/result diagnostics remained active.

Build:

```sh
cmake --build build-d1-gdb-llvm19-pbfix-sdlhid-off --target rpcs3 --parallel 8
```

Build succeeded with only the usual FAudio alignment warning.

Validation run:

- Artifact:
  `.d1/runlogs/graphics-tower-20260622-zero-all-exact-direct-upload/`
- Server: v2 with fresh DB, `-seed tower-solo-gold`, main BAP
  `127.0.0.1:10000`, activity BAP `127.0.0.1:30001`, split STUN on
  `127.0.0.2`.
- Required deterministic flows:
  - `tools/input_examples/select_titan_launch_tower.yml`: status `ok`.
  - `tools/input_examples/wait_tower_post_launch.yml`: status `ok`.

Visual result:

- `select-titan-launch-tower-after-launch-5s.png`: clean ship/Earth frame.
- `select-titan-launch-tower-after-launch-25s.png`: clean ship/Earth frame.
- `select-titan-launch-tower-after-launch-45s.png`: late corruption still
  returned with the black band and rainbow/corrupt ship geometry.
- `wait-tower-post-launch-after-5s.png`,
  `wait-tower-post-launch-after-25s.png`, and
  `wait-tower-post-launch-after-45s.png`: all showed the `baboon` removal
  overlay on orbit, not a valid Tower visual sample.

Log result from `RPCS3.log`:

- 184 sampled `D1 zeroing all exact direct upload diag` lines:
  - 21 for `addr=0x341bf000`, `fmt=0x85` ARGB8.
  - 88 for `addr=0x341bf000`, `fmt=0x9c` X32_FLOAT.
  - 75 for `addr=0x3442f000`, `fmt=0x9f` Y16_X16_FLOAT.
- 56 sampled `D1 direct upload ARGB8 bytes diag` lines.
- 128 sampled `D1 direct upload float bytes diag` lines.
- 88 sampled direct ARGB8 upload-result lines for `addr=0x341bf000`
  (`req_fmt=0x85`).
- 31 sampled direct X32 upload-result lines for `addr=0x341bf000`
  (`req_fmt=0x9c`).
- 65 sampled direct Y16_X16_FLOAT upload-result lines for `addr=0x3442f000`
  (`req_fmt=0x9f`).
- 3636 sampled `D1 fs texture upload diag` lines for `addr=0x341bf000`.
- 11 sampled `D1 fs texture upload diag` lines for `addr=0x3442f000`.
- 22 sampled cache-mismatch lines for `req=0x341bf000`.
- 170 sampled `D1 blit execute diag` lines.
- 69 sampled `D1 overriding blit dst format` lines.
- 63 sampled `D1 reusing shader_read as blit dst` lines.

Sampled byte-pattern notes:

- ARGB8 sampled rows were all uniform in this run:
  - 32 samples repeated `04c55a47`.
  - 21 samples repeated `00d31147`.
  - 2 samples repeated `04d31147`.
  - 1 sample repeated `00c55a47`.
- Float sampled rows had 45 `uniform=0` samples. Uniform samples still included:
  - `0x341bf000`: 39 samples repeated `04c55a47`, 6 repeated `00c55a47`,
    and 2 repeated `049e193e`.
  - `0x3442f000`: 35 samples repeated `00ff0000`, 3 repeated `ff000000`,
    and many one-off later values.

Interpretation:

- Suppressing every exact direct CPU fallback for the known ARGB8/X32/Y16
  shapes still does not fix the late 45s corruption or produce a usable Tower
  sample.
- The early/mid fly-in benefit is consistent with the prior uniform-only
  experiments, but the late failure survives even when all three exact direct
  fallbacks are zeroed. The remaining root cause is therefore earlier or
  adjacent to these uploads, not just the specific CPU bytes becoming
  authoritative for these exact direct-upload requests.
- The next useful probe should move upstream toward the GPU producer/dirty
  lifetime and invalidation/flush path for the `0x341bf000` and `0x3442f000`
  ranges, rather than further broadening CPU fallback zeroing.

Cleanup:

- Removed the temporary all-exact ARGB8/X32/Y16 zeroing behavior after the
  experiment.
- Kept the diagnostic byte sampling, direct upload result logging, fragment and
  vertex texture upload diagnostics, blit diagnostics, and dirty/invalidation
  diagnostics.
- Rebuilt the local RPCS3 binary back to the diagnostic-only baseline. Build
  succeeded with only the usual FAudio alignment warning.

## 2026-06-22 - Blit source-surface diagnostic and first-range SPU invalidation checks

Added temporary source render-target metadata to the existing
`D1 blit execute diag` line in `rpcs3/Emu/RSX/Common/texture_cache.h`. This was
diagnostic-only and did not change behavior.

Diagnostic run:

- Artifact: `.d1/runlogs/graphics-tower-20260622-blit-source-surface-diag/`.
- Required deterministic flows:
  - `tools/input_examples/select_titan_launch_tower.yml`: status `ok`.
  - `tools/input_examples/wait_tower_post_launch.yml`: status `ok`.

Visual result:

- 5s and 25s launch frames were clean.
- 45s launch frame still had the black band and rainbow/corrupt ship.
- Post-launch frame showed the usual `baboon` overlay, not a usable Tower
  sample.

Log result:

- 172 sampled `D1 blit execute diag` lines.
- `dst_base=0x341bf000`: 124 samples. The source render target was depth-like:
  `src_surface_gcm=0x91`, `src_surface_depth_fmt=0x4`,
  `src_surface_native=0x82`, `src_surface_class=0x10`, size `1024x624`,
  pitch `4096,4096`, bpp `4`.
- `dst_base=0x3442f000`: 48 samples. The source render target was ordinary
  color: `src_surface_gcm=0x85`, `src_surface_color=0x8`,
  `src_surface_native=0x2c`, `src_surface_class=0x1`, size `1280x720`,
  pitch `5120,5120`, bpp `4`.
- Other sampled counts: 3777 `D1 fs texture upload diag`, 186 direct upload
  result lines, 129 float-byte direct upload samples, 57 ARGB8-byte direct
  upload samples, 115 fast lookup samples, 86 upload misses, and 27 cache
  mismatches.

Interpretation:

- The first suspect range is not sourced from a normal color image during the
  blit. It is depth-derived and later sampled through both X32_FLOAT and ARGB8
  identities.
- The second range is still a normal color source. This makes the first range's
  depth-to-color/typeless path the better next focus than generic color blit
  handling.

Then tested whether first-range SPU writes from PC `0x73a4` were causing the
late corruption by invalidating or preserving the wrong cached texture.

### First-range uniform SPU bypass

Behavior experiment:

- For 128-byte writes inside `0x341bf000..0x3442efff` from SPU PC `0x73a4`,
  if the first four source words were uniform, wrote through the super pointer
  and skipped RSX invalidation.

Validation run:

- Artifact:
  `.d1/runlogs/graphics-tower-20260622-first-range-uniform-spu-bypass/`.
- Required deterministic flows both completed with status `ok`.

Visual result:

- 5s and 25s launch frames were clean.
- 45s launch frame still had the black band and rainbow/corrupt ship.
- Post-launch frame still showed `baboon`.

Log result:

- 19322 sampled `D1 SPU DMA first-range uniform bypass` lines across 11463
  distinct first-range offsets.
- Top sampled bypass data: `04d31147` 6122, `04c55a47` 5852, `00d31147`
  2658, `00c55a47` 2575.
- 157 sampled blits: 109 to `0x341bf000`, 48 to `0x3442f000`.
- Source-surface metadata stayed consistent: first range depth-like
  `('341bf000', '91', '82', '10')`, second range color
  `('3442f000', '85', '2c', '1')`.

Interpretation:

- Suppressing the dominant uniform first-range SPU invalidations did not alter
  the late corruption. Uniform PC `0x73a4` writes are not sufficient as the
  root cause.

### First-range PC 0x73a4 SPU bypass

Behavior experiment:

- Broadened the prior bypass to every 128-byte first-range write from SPU PC
  `0x73a4`, regardless of whether the sampled words were uniform.

Validation run:

- Artifact:
  `.d1/runlogs/graphics-tower-20260622-first-range-pc73a4-spu-bypass/`.
- Required deterministic flows both completed with status `ok`.

Visual result:

- 5s and 25s launch frames were clean.
- 45s launch frame still had the black band and rainbow/corrupt ship.
- Post-launch frame still showed `baboon`.

Log result:

- 19281 sampled `D1 SPU DMA first-range pc73a4 bypass` lines across 5469
  distinct first-range offsets.
- 157 sampled blits: 109 to `0x341bf000`, 48 to `0x3442f000`.
- Direct upload samples remained in the same shapes: `0x341bf000` X32_FLOAT
  and ARGB8, plus `0x3442f000` Y16_X16_FLOAT.

Interpretation:

- Skipping all first-range PC `0x73a4` invalidation still did not fix the
  45-second failure. The problem is not simply these SPU writes evicting a
  valid GPU copy.

### First-range precise SPU invalidation

Behavior experiment:

- Replaced the page-fault path for 128-byte first-range writes from SPU PC
  `0x73a4` with an explicit exact RSX invalidation of that 128-byte span, then
  wrote through the super pointer.

Validation run:

- Artifact:
  `.d1/runlogs/graphics-tower-20260622-first-range-precise-spu-invalidate/`.
- Required deterministic flows both completed with status `ok`.

Visual result:

- 5s and 25s launch frames were clean.
- 45s launch frame still had the black band and rainbow/corrupt ship.
- Post-launch frame reached an in-world/HUD state instead of the `baboon`
  overlay, but the scene was blown out white with broken geometry/visibility.

Log result:

- 21723 sampled `D1 SPU DMA first-range precise invalidate` lines across 6013
  distinct first-range offsets.
- 165 sampled blits: 117 to `0x341bf000`, 48 to `0x3442f000`.
- 448 sampled invalidation lines, 310 fault-address lines, and 56 fast exact
  return lines.
- The activity BAP session stayed alive much longer than in the `baboon` runs
  and logged many repeated selected-account requests with no captured response.

Interpretation:

- Exact first-range invalidation changed timing/state enough to avoid the
  immediate `baboon` overlay, but it did not fix graphics. It made the
  post-launch view visibly wrong, so it is not a keeper.
- Taken together, the three SPU experiments rule out simple first-range SPU
  invalidation policy as the fix. The stronger lead is still the first range's
  depth-derived source being later sampled/reused under ARGB8 and X32_FLOAT
  views.

Cleanup:

- Removed all temporary first-range SPU behavior after the experiments.
- Rebuilt the local RPCS3 binary back to the diagnostic baseline plus the
  existing shared-tail second-range bypass. Build succeeded with only the usual
  FAudio alignment warning.
- Kept the new source-surface fields in `D1 blit execute diag`; they are
  diagnostic-only and useful for the next texture-cache investigation.

## 2026-06-22 - Clean cached-section direct-upload bypass experiment

Tested whether the direct CPU fallback was overwriting a valid clean GPU image
that the fast texture search missed after read-flush/unprotect handling. This
was a behavior experiment only, not a proposed fix.

Background from the prior logs:

- After the first `0x341bf000`/`0x3442f000` blits, SPU read faults on the
  first pages trigger deferred read invalidations.
- The final read-flush path marks the sections synchronized/flushed and then
  `discard(false)` unprotects them.
- The next texture lookup for the same exact range can log `locals=0` and fall
  through to direct CPU upload, while `create_new_texture()` still finds and
  reuses the clean cached image.

Local RPCS3 experiment in `rpcs3/Emu/RSX/Common/texture_cache.h`:

- For exact direct CPU fallback uploads matching:
  - `0x341bf000`, `CELL_GCM_TEXTURE_A8R8G8B8`, `1024x624`, pitch `4096`.
  - `0x341bf000`, `CELL_GCM_TEXTURE_X32_FLOAT`, `1024x624`, pitch `4096`.
  - `0x3442f000`, `CELL_GCM_TEXTURE_Y16_X16_FLOAT`, `1024x624`, pitch `4096`.
- Before sampling/uploading CPU bytes, called `find_cached_texture()` with
  `create_if_not_found=false`, `confirm_dimensions=true`, and
  `allow_dirty=false`.
- If a clean exact cached section was found, returned that section's view
  directly and skipped the CPU upload.
- Added temporary `D1 cached direct upload bypass diag` logging.

Build:

```sh
cmake --build build-d1-gdb-llvm19-pbfix-sdlhid-off --target rpcs3 --parallel 8
```

Build succeeded with only the usual FAudio alignment warning.

Validation run:

- Artifact:
  `.d1/runlogs/graphics-tower-20260622-clean-cached-direct-bypass/`
- Server: v2 with fresh DB, `-seed tower-solo-gold`, main BAP
  `127.0.0.1:10000`, activity BAP `127.0.0.1:30001`, split STUN on
  `127.0.0.2`.
- Required deterministic flows:
  - `tools/input_examples/select_titan_launch_tower.yml`: status `ok`.
  - `tools/input_examples/wait_tower_post_launch.yml`: status `ok`.

Visual result:

- `select-titan-launch-tower-after-launch-5s.png`: regressed to an overbright
  white ship silhouette/trail over Earth.
- `select-titan-launch-tower-after-launch-25s.png`: still overbright; the ship
  is a small white streak instead of the clean normal ship seen in the zeroed
  CPU-upload experiments.
- `select-titan-launch-tower-after-launch-45s.png`: late corruption still
  returned with the black band and rainbow/corrupt ship geometry.
- `wait-tower-post-launch-after-5s.png`,
  `wait-tower-post-launch-after-25s.png`, and
  `wait-tower-post-launch-after-45s.png`: all showed the `baboon` removal
  overlay on orbit, not a valid Tower visual sample.

Log result from `RPCS3.log`:

- 273 sampled `D1 cached direct upload bypass diag` lines:
  - 257 for `addr=0x341bf000`, `fmt=0x9c` X32_FLOAT.
  - 16 for `addr=0x3442f000`, `fmt=0x9f` Y16_X16_FLOAT.
  - 0 for `addr=0x341bf000`, `fmt=0x85` ARGB8.
- 0 sampled `D1 direct upload float bytes diag` lines, confirming the bypass
  eliminated the exact X32/Y16 CPU uploads in the sampled run.
- 56 sampled `D1 direct upload ARGB8 bytes diag` lines and 88 direct ARGB8
  upload-result lines still occurred.
- 3652 sampled `D1 fs texture upload diag` lines for `addr=0x341bf000`.
- 12 sampled `D1 fs texture upload diag` lines for `addr=0x3442f000`.
- 97 sampled upload-miss lines for `addr=0x341bf000`.
- 17 sampled upload-miss lines for `addr=0x3442f000`.
- 93 sampled `D1 fast lookup diag` lines for `addr=0x341bf000` with
  `locals=0`.
- 191 sampled `D1 dirty lifecycle diag` lines.
- 172 sampled `D1 blit execute diag` lines.

Interpretation:

- The bypass worked mechanically: clean cached X32/Y16 sections were found and
  returned, and sampled float CPU uploads stopped.
- The visual result was worse than the zeroed CPU-upload runs, so the clean
  unprotected cached blit sections are not a valid substitute for the later
  shader-read data in the current pipeline state.
- The remaining problem is not simply that a valid GPU image is missed and then
  overwritten by stale CPU bytes. The exact cached X32/Y16 image contents or
  view interpretation are already wrong for the early fly-in, while ARGB8 CPU
  fallback still remains active later.

Cleanup:

- Removed the temporary cached-section direct-upload bypass after the
  experiment.
- Kept the diagnostic byte sampling, direct upload result logging, fragment and
  vertex texture upload diagnostics, blit diagnostics, and dirty/invalidation
  diagnostics.
- Rebuilt the local RPCS3 binary back to the diagnostic-only baseline. Build
  succeeded with only the usual FAudio alignment warning.

## 2026-06-22 - Fast typeless depth-to-X32 copy bypass experiment

Tested whether the Tower first range was corrupted specifically by the fast
typeless image-copy path that copies a depth-like framebuffer source into the
X32_FLOAT cache image.

Background from the prior diagnostics:

- The first suspect range `0x341bf000..0x3442efff` is populated by blits from a
  depth-like source surface: source GCM `0x91`, depth format `0x4`, Vulkan
  format `0x82`, format class `0x10`, size `1024x624`, pitch `4096`.
- The fast `blitter::scale_image()` path sees this transfer as source
  `CELL_GCM_TEXTURE_A8R8G8B8` to destination `CELL_GCM_TEXTURE_X32_FLOAT`, with
  `src_is_typeless=1` and `dst_is_typeless=0`, then calls
  `vk::copy_image_typeless()`.

Local RPCS3 experiment in `rpcs3/Emu/RSX/VK/VKTexture.cpp`:

- For only the matching framebuffer-storage typeless transfer shape:
  - source context `framebuffer_storage`.
  - source GCM `CELL_GCM_TEXTURE_A8R8G8B8`.
  - destination GCM `CELL_GCM_TEXTURE_X32_FLOAT`.
  - source typeless, destination not typeless.
- Skipped the fast `vk::copy_image_typeless()` return and allowed the function
  to fall through to the slower existing typeless-helper/scaled-copy path.
- Added temporary `D1 skipping fast typeless copy diag` logging.

Build:

```sh
cmake --build build-d1-gdb-llvm19-pbfix-sdlhid-off --target rpcs3 --parallel 8
```

Build succeeded with only the usual FAudio alignment warning.

Validation run:

- Artifact:
  `.d1/runlogs/graphics-tower-20260622-skip-fast-typeless-depth-x32/`
- Server: v2 with fresh DB, `-seed tower-solo-gold`, main BAP
  `127.0.0.1:10000`, activity BAP `127.0.0.1:30001`, split STUN on
  `127.0.0.2`.
- Required deterministic flows:
  - `tools/input_examples/select_titan_launch_tower.yml`: status `ok`.
  - `tools/input_examples/wait_tower_post_launch.yml`: status `ok`.

Visual result:

- `select-titan-launch-tower-after-launch-5s.png`: clean normal ship over
  Earth.
- `select-titan-launch-tower-after-launch-25s.png`: clean distant ship over
  Earth.
- `select-titan-launch-tower-after-launch-45s.png`: late corruption still
  returned with the black band and rainbow/corrupt ship geometry.
- `wait-tower-post-launch-after-45s.png`: `baboon` removal overlay on orbit,
  not a valid Tower visual sample.

Log result from `RPCS3.log`:

- 72 sampled `D1 skipping fast typeless copy diag` lines; the sampled counter
  reached 4096. All sampled lines matched the expected shape:
  `src_fmt=0x85`, `dst_fmt=0x9c`, `src_vk=0x82`, `dst_vk=0x64`,
  `src_class=0x10`, `dst_class=0x1`, area `1024x624`.
- 167 sampled `D1 blit execute diag` lines:
  - 119 sampled depth-like first-range blits with `src_surface_gcm=0x91`.
  - 48 sampled second-range color blits with `src_surface_gcm=0x85`.
- 3442 sampled `D1 fs texture upload diag` lines:
  - 3432 for `addr=0x341bf000`.
  - 10 for `addr=0x3442f000`.
- 125 sampled `D1 direct upload float bytes diag` lines:
  - 69 for `addr=0x341bf000`.
  - 56 for `addr=0x3442f000`.
- 54 sampled `D1 direct upload ARGB8 bytes diag` lines for
  `addr=0x341bf000`.
- 84 sampled `D1 upload miss diag` lines:
  - 48 for `addr=0x341bf000`.
  - 36 for `addr=0x3442f000`.

Interpretation:

- The experiment mechanically hit the intended fast typeless path thousands of
  times without crashing, but the late launch failure and post-launch `baboon`
  outcome were unchanged.
- Therefore the fix is not simply to avoid `copy_image_typeless()` for the
  observed depth-derived first-range X32_FLOAT transfer. The later
  direct-upload/cache-miss path remains active, and the 45-second corruption
  signature survives even when the initial typeless fast copy is bypassed.

Cleanup:

- Removed the temporary fast-typeless-copy bypass and its logging after the
  experiment.
- Rebuilt the local RPCS3 binary back to the diagnostic-only baseline plus the
  pre-existing shared-tail second-range bypass. Build succeeded with only the
  usual FAudio alignment warning.
- Confirmed RPCS3 and the local v2 server were stopped after the run.

## 2026-06-22 - Late slot-0 ARGB8 sampler suppression experiment

Tested whether the late Tower launch corruption was caused specifically by the
fragment program that starts sampling the first suspect range as ARGB8 in slot 0
near the corrupt fly-in window.

Background from log mining after the fast-copy bypass experiment:

- Clean/mid fly-in frames were dominated by exact first-range ARGB8 sampler
  requests in later slots, especially `fp_ucode=2112` slot 3 and
  `fp_ucode=2576` slot 4.
- The corrupt late fly-in window introduced exact first-range ARGB8 sampler
  requests for `fp_ucode=608` slot 0 with `texmask=0x7`.
- Earlier direct-upload suppression experiments improved early frames but did
  not fix the late failure, so this was a narrower sampler-use probe rather
  than a cache population change.

Local RPCS3 experiment in `rpcs3/Emu/RSX/VK/VKDraw.cpp`:

- In `VKGSRender::bind_texture_env()`, after fragment sampler validation, added
  a temporary branch matching only:
  - fragment texture slot 0.
  - `current_fragment_program.ucode_length == 608`.
  - `addr=0x341bf000`.
  - base texture format `CELL_GCM_TEXTURE_A8R8G8B8`.
  - size `1024x624`, depth 1, mipmaps 1, pitch 4096.
- For matching requests, logged `D1 nulling late ARGB8 sampler diag`, bound the
  null image view/null sampler to the fragment texture binding, mirrored that
  to the redirected stencil binding when present, and skipped normal binding
  for that slot.

Build:

```sh
cmake --build build-d1-gdb-llvm19-pbfix-sdlhid-off --target rpcs3 --parallel 8
```

Build succeeded with only the usual FAudio alignment warning.

Validation run:

- Artifact:
  `.d1/runlogs/graphics-tower-20260622-null-late-argb8-ucode608/`
- Server: v2 with fresh DB, `-seed tower-solo-gold`, main BAP
  `127.0.0.1:10000`, activity BAP `127.0.0.1:30001`, split STUN on
  `127.0.0.2`.
- Required deterministic flows:
  - `tools/input_examples/select_titan_launch_tower.yml`: status `ok`.
  - `tools/input_examples/wait_tower_post_launch.yml`: status `ok`.

Visual result:

- `select_titan_launch_tower/034-screenshot.png` at launch +5s: clean normal
  ship over Earth.
- `select_titan_launch_tower/036-screenshot.png` at launch +25s: clean distant
  ship over Earth.
- `select_titan_launch_tower/038-screenshot.png` at launch +45s: late
  corruption still returned with the black band and rainbow/corrupt ship
  geometry.
- `wait_tower_post_launch/002-screenshot.png` and
  `wait_tower_post_launch/004-screenshot.png`: post-load Tower frames still
  rendered as flat white/blue geometry blocks.
- `wait_tower_post_launch/006-screenshot.png`: nearly black frame with only UI
  elements visible.

Log result from `RPCS3.log`:

- 66 sampled `D1 nulling late ARGB8 sampler diag` lines; the sampled counter
  reached 1024. First sampled hit was at runtime `0:03:13.964653`, last sampled
  hit at `0:04:20.947318`. The sampled shape was the intended one:
  `slot=0`, `addr=0x341bf000`, `fp_ucode=608`, `texmask=0x7`.
- Sampled D1 diagnostics still included the normal cache/blit population paths:
  - 166 `D1 blit execute diag` lines.
  - 168 `D1 direct upload result diag` lines.
  - 46 `D1 direct upload ARGB8 bytes diag` lines.
  - 122 `D1 direct upload float bytes diag` lines.
  - 82 `D1 upload miss diag` lines.
  - 25 `D1 cache mismatch diag` lines.
  - 2323 `D1 fs texture upload diag` lines, with sampled `sample=` reaching
    20480.
- Exact first-range ARGB8 `D1 fs texture upload diag` sampled line bins:
  - runtime `<220s`: `fp_ucode=2112` slot 3: 424; `fp_ucode=2576` slot 4:
    419; `fp_ucode=608` slot 0: 315.
  - runtime `220s..260s`: `fp_ucode=608` slot 0: 691.
  - runtime `260s..300s`: `fp_ucode=608` slot 0: 47.
  - runtime `>=300s`: `fp_ucode=1424` slot 1: 353.

Interpretation:

- The experiment hit and suppressed the intended late `fp_ucode=608` slot-0
  sampler path, but the late fly-in corruption and invalid post-load Tower
  visuals persisted.
- Therefore the Tower graphics failure is not solely caused by that sampler
  reading the first range as ARGB8. The post-load sampled traffic shifts to
  `fp_ucode=1424` slot 1, so the remaining problem is likely upstream cache
  state, range contents, or a later reuse path rather than this single shader
  sampler binding.

Cleanup:

- Removed the temporary `D1 nulling late ARGB8 sampler diag` branch and null
  sampler binding after the experiment.
- Rebuilt the local RPCS3 binary back to the diagnostic-only baseline plus the
  pre-existing shared-tail second-range bypass. Build succeeded with only the
  usual FAudio alignment warning.
- Confirmed RPCS3 and the local v2 server were stopped after the run.

## 2026-06-22 - Depth-only D32S8-to-X32 copy experiment

Tested whether the first Tower suspect range wants only the depth plane from
the source D32S8 framebuffer image instead of RPCS3's normal packed
depth/stencil typeless copy into the X32/R32 cache image.

Background from the prior diagnostics:

- The first range `0x341bf000..0x3442efff` is populated by same-size blits from
  the depth/stencil framebuffer source: Vulkan source format `0x82`
  (`VK_FORMAT_D32_SFLOAT_S8_UINT`) to destination `0x64`
  (`VK_FORMAT_R32_SFLOAT`), source class `0x10`, destination class `0x1`, area
  `1024x624`.
- Earlier skipping of the fast typeless path did not fix the late fly-in, but
  the source remained depth-like and the destination remained X32/R32.

Local RPCS3 experiment in `rpcs3/Emu/RSX/VK/VKTexture.cpp`:

- Allowed `copy_image_to_buffer()` to accept a depth-only aspect copy for
  D24S8/D32S8 sources.
- In the same-size typeless branch of `blitter::scale_image()`, matched only
  the narrow Tower D32S8-to-X32 shape:
  - source typeless, destination not typeless.
  - source context `framebuffer_storage`.
  - destination GCM `CELL_GCM_TEXTURE_X32_FLOAT`.
  - source Vulkan format `VK_FORMAT_D32_SFLOAT_S8_UINT`.
  - destination Vulkan format `VK_FORMAT_R32_SFLOAT`.
  - source and destination rectangles `0,0 1024x624`.
- For matching copies, called `vk::copy_image_typeless()` with source aspect
  `VK_IMAGE_ASPECT_DEPTH_BIT` and destination aspect
  `VK_IMAGE_ASPECT_COLOR_BIT`, and logged
  `D1 depth-only D32S8->X32 copy diag`.

Build:

```sh
cmake --build build-d1-gdb-llvm19-pbfix-sdlhid-off --target rpcs3 -j8
```

Build succeeded with only the usual FAudio alignment warning.

Validation run:

- Artifact:
  `.d1/runlogs/graphics-tower-20260622-depth-only-d32s8-x32/`
- Runtime log preserved at:
  `.d1/runlogs/graphics-tower-20260622-depth-only-d32s8-x32/RPCS3.log`
- Server: v2 with fresh DB, `-seed tower-solo-gold`, main BAP
  `127.0.0.1:10000`, activity BAP `127.0.0.1:30001`, split STUN on
  `127.0.0.2`.
- Required deterministic flows:
  - `tools/input_examples/select_titan_launch_tower.yml`: status `ok`.
  - `tools/input_examples/wait_tower_post_launch.yml`: status `ok`.

Visual result:

- `select_titan_launch_tower/034-screenshot.png` at launch +5s: clean normal
  ship over Earth.
- `select_titan_launch_tower/036-screenshot.png` at launch +25s: clean distant
  ship over Earth.
- `select_titan_launch_tower/038-screenshot.png` at launch +45s: the black band
  still covered the lower half of the frame. The rainbow/corrupt ship geometry
  changed materially: most of the rainbow body corruption was gone, but the
  ship still rendered as mostly black or missing geometry with engines, trails,
  and small lights visible.
- `wait_tower_post_launch/002-screenshot.png`,
  `wait_tower_post_launch/004-screenshot.png`, and
  `wait_tower_post_launch/006-screenshot.png`: back in orbit with a `baboon`
  removal overlay, not a valid Tower visual sample.

Log result from `RPCS3.log`:

- 72 sampled `D1 depth-only D32S8->X32 copy diag` lines; the sampled counter
  reached 4096. Sampled lines matched the intended shape:
  `src_fmt=0x82`, `dst_fmt=0x64`, `src_class=0x10`, `dst_class=0x1`,
  `src_gcm=0x85`, `dst_gcm=0x9c`, area `1024x624`.
- 160 sampled `D1 blit execute diag` lines.
- 2694 sampled `D1 fs texture upload diag` lines.
- 168 sampled `D1 direct upload result diag` lines.
- 118 sampled `D1 direct upload float bytes diag` lines.
- 50 sampled `D1 direct upload ARGB8 bytes diag` lines.
- 82 sampled `D1 upload miss diag` lines.
- 17 sampled `D1 cache mismatch diag` lines.

Interpretation:

- The depth-only copy changed the late corruption signature, which is useful:
  packed stencil bits or the normal D32S8 typeless copy output likely contribute
  to the rainbow ship geometry.
- It did not fix the Tower load. The black band persisted, the ship was still
  badly broken, and the post-launch flow landed on a `baboon` orbit overlay
  instead of valid Tower frames.
- Treat this as a narrowing signal, not a candidate fix. The next useful probe
  should separate first-range contents from viewport/resolve state or test how
  the later post-load sampler/cache path consumes the range after the initial
  D32S8 blit.

Cleanup:

- Removed the temporary depth-only D32S8-to-X32 branch and its logging after the
  experiment.
- Rebuilt the local RPCS3 binary back to the diagnostic-only baseline plus the
  pre-existing shared-tail second-range bypass. Build succeeded with only the
  usual FAudio alignment warning.
- Confirmed RPCS3 and the local v2 server were stopped after the run.

## 2026-06-22 - Zero-stencil D32S8-to-X32 copy experiment

Tested whether the first Tower range corruption came specifically from stencil
bits being packed into the D32S8-to-X32 typeless copy. This was a narrower
follow-up to the raw depth-only experiment: preserve RPCS3's normal D24-style
depth packing, but force the low stencil byte to zero only for the exact Tower
D32S8 framebuffer-source to X32/R32 destination copy.

Local RPCS3 experiment:

- Added a temporary zero-stencil variant of `cs_gather_d32x8`.
- Added a temporary readback option used only by `copy_image_typeless()`.
- In `blitter::scale_image()`, matched only:
  - source typeless, destination not typeless.
  - source context `framebuffer_storage`.
  - destination GCM `CELL_GCM_TEXTURE_X32_FLOAT`.
  - source Vulkan format `VK_FORMAT_D32_SFLOAT_S8_UINT`.
  - destination Vulkan format `VK_FORMAT_R32_SFLOAT`.
  - source and destination rectangles `0,0 1024x624`.
- For matching copies, logged `D1 zero-stencil D32S8->X32 copy diag` and used
  the zero-stencil gather.

Build:

```sh
cmake --build build-d1-gdb-llvm19-pbfix-sdlhid-off --target rpcs3 -j8
```

The first compile attempt caught a local C++ conditional-expression type issue
in the temporary compute-task selection. After changing that selection to
explicit branches, the build succeeded with only the usual FAudio alignment
warning.

Validation run:

- Artifact:
  `.d1/runlogs/graphics-tower-20260622-zero-stencil-d32s8-x32/`
- Runtime log preserved at:
  `.d1/runlogs/graphics-tower-20260622-zero-stencil-d32s8-x32/RPCS3.log`
- Server: v2 with fresh DB, `-seed tower-solo-gold`, main BAP
  `127.0.0.1:10000`, activity BAP `127.0.0.1:30001`, split STUN on
  `127.0.0.2`.
- Required deterministic flows:
  - `tools/input_examples/select_titan_launch_tower.yml`: status `ok`.
  - `tools/input_examples/wait_tower_post_launch.yml`: status `ok`.

Visual result:

- `select_titan_launch_tower/034-screenshot.png` at launch +5s: clean normal
  ship over Earth.
- `select_titan_launch_tower/036-screenshot.png` at launch +25s: clean distant
  ship over Earth.
- `select_titan_launch_tower/038-screenshot.png` at launch +45s: the black band
  and rainbow/corrupt ship geometry still returned.
- `wait_tower_post_launch/006-screenshot.png`: back in orbit with a `baboon`
  removal overlay, not a valid Tower visual sample.

Log result from `RPCS3.log`:

- 72 sampled `D1 zero-stencil D32S8->X32 copy diag` lines; the sampled counter
  reached 4096. Sampled lines matched the intended shape:
  `src_fmt=0x82`, `dst_fmt=0x64`, `src_class=0x10`, `dst_class=0x1`,
  `src_gcm=0x85`, `dst_gcm=0x9c`, area `1024x624`.
- 166 sampled `D1 blit execute diag` lines.
- 3111 sampled `D1 fs texture upload diag` lines.
- 124 sampled `D1 direct upload float bytes diag` lines.
- 53 sampled `D1 direct upload ARGB8 bytes diag` lines.
- 84 sampled `D1 upload miss diag` lines.
- 16 sampled `D1 cache mismatch diag` lines.

Interpretation:

- Zeroing only the stencil byte did not reproduce the raw depth-only
  experiment's material change to the rainbow ship corruption. The late failure
  looked like the normal packed D32S8 path, not the raw depth-only path.
- This narrows the prior signal: the raw depth-only result was probably caused
  by changing the depth representation itself, not merely by removing stencil
  pollution from the packed D24/stencil word.
- This is not a candidate fix. The next useful D32S8 probe should focus on how
  the packed D24-style depth values are being interpreted through X32/ARGB8
  sampler views, or compare the first-range producer contents at the clean 25s
  and corrupt 45s windows.

Cleanup:

- Removed the temporary readback option, zero-stencil gather variant, and
  D32S8-to-X32 call-site branch after the experiment.
- Rebuilt the local RPCS3 binary back to the diagnostic-only baseline plus the
  pre-existing shared-tail second-range bypass. Build succeeded with only the
  usual FAudio alignment warning.
- Confirmed RPCS3 and the local v2 server were stopped after the run.

## 2026-06-22 - Forced integer-D24 D32S8-to-X32 pack experiment

Tested the opposite depth-conversion branch for the first Tower range after
confirming that source class `0x10` is already
`RSX_FORMAT_CLASS_DEPTH24_FLOAT_X8_PACK32`. The normal D32S8 gather therefore
uses `f32_to_d24f(bits)` (`bits >> 7`), not the integer normalized
`f32_to_d24()` path. The temporary experiment forced only the exact Tower
D32S8 framebuffer-source to X32/R32 destination copy through the integer-D24
conversion branch.

Local RPCS3 experiment:

- Added a temporary readback option to force `cs_gather_d32x8<false>` instead
  of `cs_gather_d32x8<false, true>`.
- In `blitter::scale_image()`, matched only:
  - source typeless, destination not typeless.
  - source context `framebuffer_storage`.
  - destination GCM `CELL_GCM_TEXTURE_X32_FLOAT`.
  - source Vulkan format `VK_FORMAT_D32_SFLOAT_S8_UINT`.
  - destination Vulkan format `VK_FORMAT_R32_SFLOAT`.
  - source and destination rectangles `0,0 1024x624`.
- Logged `D1 unorm-pack D32S8->X32 copy diag` for matching copies.

Build:

```sh
cmake --build build-d1-gdb-llvm19-pbfix-sdlhid-off --target rpcs3 -j8
```

Build succeeded with only the usual FAudio alignment warning.

Validation run:

- Artifact:
  `.d1/runlogs/graphics-tower-20260622-unorm-pack-d32s8-x32/`
- Runtime log preserved at:
  `.d1/runlogs/graphics-tower-20260622-unorm-pack-d32s8-x32/RPCS3.log`
- Server: v2 with fresh DB, `-seed tower-solo-gold`, main BAP
  `127.0.0.1:10000`, activity BAP `127.0.0.1:30001`, split STUN on
  `127.0.0.2`.
- `tools/input_examples/select_titan_launch_tower.yml` reached character
  select but failed at the cursor click step because the cursor detector latched
  onto the window chrome after moving near the Titan row. The saved failure
  screenshot showed Titan highlighted, so a run-local continuation flow pressed
  Cross from the highlighted Titan row and reused the original orbit/Tower
  launch timing. The continuation flow status was `ok`.
- `tools/input_examples/wait_tower_post_launch.yml`: status `ok`.

Visual result:

- `after-launch-5s.png`: clean normal ship over Earth.
- `after-launch-25s.png`: clean distant ship over Earth.
- `after-launch-45s.png`: black band and rainbow/corrupt ship geometry still
  returned. This looked like the normal packed D32S8 failure, not the altered
  mostly-black depth-only signature.
- `wait_tower_post_launch/006-screenshot.png`: returned to orbit with a
  `baboon` removal overlay, not valid Tower frames.

Log result from `RPCS3.log`:

- 106 sampled `D1 unorm-pack D32S8->X32 copy diag` lines; the sampled counter
  reached 5376. Sampled lines matched the intended shape:
  `src_fmt=0x82`, `dst_fmt=0x64`, `src_class=0x10`, `dst_class=0x1`,
  `src_gcm=0x85`, `dst_gcm=0x9c`, area `1024x624`.
- 181 sampled `D1 blit execute diag` lines.
- 5243 sampled `D1 fs texture upload diag` lines.
- 194 sampled `D1 direct upload result diag` lines.
- 132 sampled `D1 direct upload float bytes diag` lines.
- 62 sampled `D1 direct upload ARGB8 bytes diag` lines.
- 88 sampled `D1 upload miss diag` lines.
- 22 sampled `D1 cache mismatch diag` lines.

Interpretation:

- Forcing the integer normalized D24 conversion on the exact first-range
  D32S8-to-X32 copy did not fix or materially improve the late Tower fly-in.
- The result also did not reproduce the raw depth-only experiment's mostly
  black/missing-geometry signature. That narrows the useful D32S8 signal:
  simply choosing between RPCS3's two packed D24 conversion branches is not
  enough. The raw depth-only behavior still points at depth representation or
  later view interpretation, but the failure is probably not solved by the
  current packed-D24 path alone.
- Next useful work should compare first-range producer/consumer state across
  the clean +25s and corrupt +45s windows, or instrument how later shader
  views consume the first range after the D32S8 blit, rather than adding more
  one-bit variants of the packed copy.

Cleanup:

- Removed the temporary readback option, forced integer-D24 call-site branch,
  and `D1 unorm-pack` logging after the experiment.
- Rebuilt the local RPCS3 binary back to the diagnostic-only baseline plus the
  pre-existing shared-tail second-range bypass. Build succeeded with only the
  usual FAudio alignment warning.
- Confirmed RPCS3 and the local v2 server were stopped after the run.

## 2026-06-22 - Byte-swapped packed D32S8-to-X32 copy experiment

Tested whether the remaining first-range depth-derived corruption was caused by
byte order of the packed D24F/stencil word written into the X32/R32 cache image.
This was distinct from the prior raw-depth, zero-stencil, and integer-D24
experiments: keep RPCS3's normal D24F depth/stencil gather, but use the
existing swapped gather variant only for the exact Tower D32S8 framebuffer
source to X32 destination copy.

Local RPCS3 experiment:

- Added a temporary `copy_image_typeless()` option that set
  `image_readback_options_t::swap_bytes`.
- In `blitter::scale_image()`, matched only:
  - source typeless, destination not typeless.
  - source context `framebuffer_storage`.
  - destination GCM `CELL_GCM_TEXTURE_X32_FLOAT`.
  - source Vulkan format `VK_FORMAT_D32_SFLOAT_S8_UINT`.
  - destination Vulkan format `VK_FORMAT_R32_SFLOAT`.
  - source and destination rectangles `0,0 1024x624`.
- Matching copies used `cs_gather_d32x8<true, true>` and logged
  `D1 bswap D32S8->X32 copy diag`.

Build:

```sh
cmake --build build-d1-gdb-llvm19-pbfix-sdlhid-off --target rpcs3 -j8
```

Build succeeded with only the usual FAudio alignment warning.

Validation run:

- Artifact:
  `.d1/runlogs/graphics-tower-20260622-bswap-d32s8-x32/`
- Runtime log preserved at:
  `.d1/runlogs/graphics-tower-20260622-bswap-d32s8-x32/RPCS3.log`
- Server: v2 with fresh DB, `-seed tower-solo-gold`, main BAP
  `127.0.0.1:10000`, activity BAP `127.0.0.1:30001`, split STUN on
  `127.0.0.2`.
- `tools/input_examples/select_titan_launch_tower.yml` again reached character
  select but failed at the cursor click step. The failure screenshot showed
  Titan highlighted, so the same run-local highlighted-Titan continuation flow
  pressed Cross and reused the original orbit/Tower launch timing. The
  continuation flow status was `ok`.
- `tools/input_examples/wait_tower_post_launch.yml`: status `ok`.

Visual result:

- `after-launch-5s.png`: clean normal ship over Earth.
- `after-launch-25s.png`: clean distant ship over Earth.
- `after-launch-45s.png`: black band and rainbow/corrupt ship geometry still
  returned. The signature looked like the normal packed D32S8 failure.
- `wait_tower_post_launch/006-screenshot.png`: black/loading-style frame with
  the activity spinner, not valid Tower frames.

Log result from `RPCS3.log`:

- 111 sampled `D1 bswap D32S8->X32 copy diag` lines; the sampled counter
  reached 6016. Sampled lines matched the intended shape:
  `src_fmt=0x82`, `dst_fmt=0x64`, `src_class=0x10`, `dst_class=0x1`,
  `src_gcm=0x85`, `dst_gcm=0x9c`, area `1024x624`.
- 191 sampled `D1 blit execute diag` lines.
- 4051 sampled `D1 fs texture upload diag` lines.
- 195 sampled `D1 direct upload result diag` lines.
- 142 sampled `D1 direct upload float bytes diag` lines.
- 53 sampled `D1 direct upload ARGB8 bytes diag` lines.
- 88 sampled `D1 upload miss diag` lines.
- 38 sampled `D1 cache mismatch diag` lines.

Interpretation:

- Byte-swapping the packed D24F/stencil word for the exact first-range
  D32S8-to-X32 copy did not fix or materially change the late fly-in failure.
- Together with the zero-stencil and forced integer-D24 results, this rules out
  the simple packed-word variants: low stencil byte, D24F-vs-D24UNORM
  conversion, and 32-bit byte order.
- The raw depth-only experiment remains the only D32S8 copy variant that
  materially changed the ship corruption signature, so the remaining useful
  work should focus on the raw-depth representation versus the later
  X32/ARGB8 view interpretation, or on capturing producer/consumer data around
  the clean +25s and corrupt +45s windows.

Cleanup:

- Removed the temporary `copy_image_typeless()` option, exact-copy byteswap
  branch, and `D1 bswap` logging after the experiment.
- Rebuilt the local RPCS3 binary back to the diagnostic-only baseline plus the
  pre-existing shared-tail second-range bypass. Build succeeded with only the
  usual FAudio alignment warning.
- Confirmed RPCS3 and the local v2 server were stopped after the run.

## 2026-06-22 - Tower draw-use transition diagnostic

Added a scoped draw-side diagnostic in `VKGSRender::emit_geometry()` to log
actual fragment draw consumption of the two Tower ranges after descriptors are
bound. The previous `D1 fs texture upload diag` only fires on sampler upload or
dirty reload, so it can miss long stretches where a cached sampled image remains
valid across the clean-to-corrupt transition.

Local RPCS3 change:

- Added sampled `D1 draw transition diag` lines for fragment textures at
  `0x341bf000` and `0x3442f000`.
- Logged the RSX texture request, current fragment program offset/ucode/masks,
  actual draw shape, FBO size/depth format, descriptor context/class/view
  format/image format, external subresource fields, and remap metadata.
- The diagnostic is Tower-range-only and sampled: first X32/Y16X16 consumers,
  then sparse later samples, with extra sampling for exact first-range ARGB8
  requests.

Build:

```sh
cmake --build build-d1-gdb-llvm19-pbfix-sdlhid-off --target rpcs3 -j8
```

Build succeeded with only the usual FAudio alignment warning.

Validation run:

- Artifact:
  `.d1/runlogs/graphics-tower-20260622-draw-transition-diag/`
- Runtime log preserved at:
  `.d1/runlogs/graphics-tower-20260622-draw-transition-diag/RPCS3.log`
- Server: v2 with fresh DB, `-seed tower-solo-gold`, main BAP
  `127.0.0.1:10000`, activity BAP `127.0.0.1:30001`, split STUN on
  `127.0.0.2`.
- Client: custom RPCS3 build booting
  `EBOOT.1.24.signon8443.signedmanifest.elf`.
- `tools/input_examples/select_titan_launch_tower.yml`: status `ok`; this run
  did not hit the earlier character-select cursor failure.
- `tools/input_examples/wait_tower_post_launch.yml`: status `ok`.

Visual result:

- `select_titan_launch_tower/034-screenshot.png` (`+5s`): clean normal ship
  over Earth.
- `select_titan_launch_tower/036-screenshot.png` (`+25s`): clean distant ship
  over Earth.
- `select_titan_launch_tower/038-screenshot.png` (`+45s`): black band and
  rainbow/corrupt ship geometry returned.
- `wait_tower_post_launch/006-screenshot.png`: returned to orbit with a
  `baboon` removal overlay, not valid Tower frames.

Log result from `RPCS3.log`:

- 282 sampled `D1 draw transition diag` lines. The sampled draw counter reached
  `19456`, so the diagnostic covered the long cached draw-use window, not only
  upload points.
- Draw-use summary:
  - 228 samples consumed first range as X32: `tex_base_fmt=0x9c`,
    `view_fmt=0x64`, `image_fmt=0x64`.
  - 44 samples consumed second range as Y16_X16: `tex_base_fmt=0x9f`,
    `view_fmt=0x53`, `image_fmt=0x53`.
  - 10 samples consumed first range as exact ARGB8: `tex_base_fmt=0x85`,
    `view_fmt=0x2c`, `image_fmt=0x2c`.
- Fragment program distribution in the draw diagnostic:
  - X32 first-range consumers: mostly `fp_ucode=736`, plus `1760`, `560`, and
    sparse `2208`.
  - Y16_X16 second-range consumers: mostly `fp_ucode=560`, plus sparse `2208`.
  - Exact ARGB8 first-range consumers: `fp_ucode=2576`, `2112`, and the late
    recurring `fp_ucode=608` path on a `512x312` FBO.
- Time coverage:
  - X32 first-range samples ran from RPCS3 log time `0:01:44.167` through
    `0:05:27.389`.
  - Exact ARGB8 first-range samples ran from `0:02:14.627` through
    `0:05:25.066`.
  - Y16_X16 second-range samples ran from `0:01:44.173` through `0:04:31.580`.
- Existing diagnostic counts in the same run:
  - 2809 sampled `D1 fs texture upload diag` lines.
  - 157 sampled `D1 blit execute diag` lines.
  - 164 sampled `D1 direct upload result diag` lines.
  - 115 sampled `D1 direct upload float bytes diag` lines.
  - 49 sampled `D1 direct upload ARGB8 bytes diag` lines.
  - 81 sampled `D1 upload miss diag` lines.
  - 27 sampled `D1 cache mismatch diag` lines.

Interpretation:

- This diagnostic did not fix the Tower corruption. It reproduced the normal
  failing signature: clean early fly-in, black band plus rainbow ship by `+45s`,
  then `baboon`.
- The key new evidence is that the first range is actively consumed in both
  representations during the transition:
  - X32/R32 float view of the depth-derived range (`0x341bf000`).
  - Later ARGB8 view of the same address with `remap=0xaa93`, including the
    already-suspect `fp_ucode=608` path.
- The late D32S8-to-X32 blits continued through the failure window and still
  showed the same source shape: render-target source GCM `0x91`, Vulkan
  `0x82`, class `0x10`, copied to preferred X32 destination `0x9c` with a
  locked clean cached destination.
- Since nulling late `fp_ucode=608` previously suppressed that consumer path but
  did not fix the scene, the remaining issue likely sits earlier than one
  shader consumer: the first-range representation handed to both X32 and ARGB8
  views, or an ordering/aliasing problem that leaves the later ARGB8 view
  sampling the wrong produced contents.

Cleanup/state:

- Kept the `D1 draw transition diag` instrumentation in the local RPCS3 tree
  because it is scoped and captures evidence that upload-only diagnostics miss.
- Confirmed RPCS3 and the local v2 server were stopped after the run.

## 2026-06-22 - Second-range ARGB8 destination experiment

Tested the remaining simple A/B suggested by the preferred-format override log:
leave the first Tower range at X32_FLOAT, but temporarily change only the
second range destination preference from Y16_X16_FLOAT to ARGB8.

Temporary local RPCS3 change:

- In `d1_tower_graphics_format(0x3442f000)`, returned
  `CELL_GCM_TEXTURE_A8R8G8B8` instead of `CELL_GCM_TEXTURE_Y16_X16_FLOAT`.
- Kept `0x341bf000` on `CELL_GCM_TEXTURE_X32_FLOAT`.
- Left the draw-use transition diagnostic enabled.

Build:

```sh
cmake --build build-d1-gdb-llvm19-pbfix-sdlhid-off --target rpcs3 -j8
```

Build succeeded with only the usual FAudio alignment warning.

Validation run:

- Artifact:
  `.d1/runlogs/graphics-tower-20260622-second-range-argb8-dst/`
- Runtime log preserved at:
  `.d1/runlogs/graphics-tower-20260622-second-range-argb8-dst/RPCS3.log`
- Server: v2 with fresh DB, `-seed tower-solo-gold`, main BAP
  `127.0.0.1:10000`, activity BAP `127.0.0.1:30001`, split STUN on
  `127.0.0.2`.
- Client: custom RPCS3 build booting
  `EBOOT.1.24.signon8443.signedmanifest.elf`.
- `tools/input_examples/select_titan_launch_tower.yml`: status `ok`.
- `tools/input_examples/wait_tower_post_launch.yml`: status `ok`.

Visual result:

- `select_titan_launch_tower/034-screenshot.png` (`+5s`): clean normal ship
  over Earth.
- `select_titan_launch_tower/036-screenshot.png` (`+25s`): clean distant ship
  over Earth.
- `select_titan_launch_tower/038-screenshot.png` (`+45s`): black band and
  rainbow/corrupt ship geometry still returned.
- `wait_tower_post_launch/006-screenshot.png`: reached a Tower-like HUD/radar
  frame instead of the prior immediate `baboon`, but the world was flat
  white/blue corrupted geometry, not valid Tower rendering.

Log result from `RPCS3.log`:

- 61 sampled `D1 overriding blit dst format` lines.
- 281 sampled `D1 draw transition diag` lines.
- 155 sampled `D1 blit execute diag` lines.
- 2373 sampled `D1 fs texture upload diag` lines.
- 159 sampled `D1 direct upload result diag` lines.
- 47 sampled `D1 direct upload ARGB8 bytes diag` lines.
- The override log confirmed the experiment was active. For `dst=0x3442f000`,
  the helper emitted `old_fmt=0x85 new_fmt=0x85` instead of the baseline
  Y16_X16 override.
- The draw diagnostic still showed the second range being requested and
  consumed as Y16_X16 by RSX texture state: `addr=0x3442f000`,
  `tex_base_fmt=0x9f`, `view_fmt=0x53`, `image_fmt=0x53`.
- The first range still had exact ARGB8 consumers with `view_fmt=0x2c`,
  `image_fmt=0x2c`, and `remap=0xaa93`, including the late `fp_ucode=608`
  path and later `fp_ucode=1424` post-load samples on the 512x312 FBO.

Interpretation:

- This did not fix the Tower corruption. It only changed the second-range blit
  destination storage preference; the client still requested the second range
  as Y16_X16 and continued to consume the first range through both X32 and
  ARGB8 views.
- Because the second-range ARGB8 destination did not remove the black-band plus
  rainbow ship signature, the remaining root is more likely in first-range
  depth-derived packing/alias ordering, or in how clean first-range contents are
  shared between X32 and ARGB8 interpretations.

Cleanup/state:

- Reverted `d1_tower_graphics_format(0x3442f000)` back to
  `CELL_GCM_TEXTURE_Y16_X16_FLOAT`.
- Rebuilt RPCS3 back to the diagnostic baseline. Build succeeded with only the
  usual FAudio alignment warning.
- Confirmed RPCS3 was stopped and no local v2 server process remained after the
  run.

## 2026-06-22 - Raw-depth plus exact direct-fallback suppression experiment

Combined the only D32S8 producer variant that had visibly changed the failure
signature with suppression of the exact Tower direct CPU fallback shapes. The
goal was to test whether stale VM contents in the fallback uploads were
reintroducing the rainbow/corrupt interpretation after the raw depth-only
D32S8-to-X32 copy.

Temporary local RPCS3 changes:

- In the D32S8-to-X32 typeless blit path, copied only the depth aspect from the
  `VK_FORMAT_D32_SFLOAT_S8_UINT` framebuffer-storage source into the X32/R32
  destination for the exact `1024x624` Tower range.
- In the direct CPU upload fallback path, zeroed and restored VM bytes around
  `upload_image_from_cpu()` for the exact Tower fallback shapes:
  - `0x341bf000` as ARGB8.
  - `0x341bf000` as X32_FLOAT.
  - `0x3442f000` as Y16_X16_FLOAT.

An initial host-buffer version of the zeroing attempt was invalid. It crashed
at the first suppressed upload with a narrowing error because the fallback path
expects a guest/VM-backed range, not an arbitrary host vector. The crash log was
preserved at:

```text
.d1/runlogs/graphics-tower-20260622-raw-depth-zero-fallback/RPCS3.crash-host-vector.log
```

The valid VM-backed implementation built successfully with only the usual
FAudio alignment warning.

Validation run:

- Artifact:
  `.d1/runlogs/graphics-tower-20260622-raw-depth-zero-vm-fallback/`
- Runtime log preserved at:
  `.d1/runlogs/graphics-tower-20260622-raw-depth-zero-vm-fallback/RPCS3.log`
- Server: v2 with fresh DB, `-seed tower-solo-gold`, main BAP
  `127.0.0.1:10000`, activity BAP `127.0.0.1:30001`, split STUN on
  `127.0.0.2`.
- Client: custom RPCS3 build booting
  `EBOOT.1.24.signon8443.signedmanifest.elf`.
- `tools/input_examples/select_titan_launch_tower.yml`: failed at the cursor
  click step, but the screenshot showed Titan highlighted.
- Run-local continuation
  `.d1/runlogs/graphics-tower-20260622-raw-depth-zero-vm-fallback/continue_highlighted_titan_launch_tower.yml`:
  status `ok`.
- `tools/input_examples/wait_tower_post_launch.yml`: status `ok`.

Visual result:

- `select_titan_launch_tower/034-screenshot.png` (`+5s`): clean normal ship
  over Earth.
- `select_titan_launch_tower/036-screenshot.png` (`+25s`): clean distant ship
  over Earth.
- `select_titan_launch_tower/038-screenshot.png` (`+45s`): not fixed. The
  black band remained; the rainbow body corruption was gone, but the ship was
  mostly black/missing with engines, trails, and lights still visible.
- `wait_tower_post_launch/002-screenshot.png`: immediate orbit `baboon`
  removal overlay, not valid Tower frames.

Log result from `RPCS3.log`:

- 128 sampled `D1 raw-depth+zero-fallback D32S8->X32 copy diag` lines.
- 174 sampled `D1 raw-depth+zero-fallback direct upload diag` lines.
- 176 sampled `D1 blit execute diag` lines.
- 294 sampled `D1 draw transition diag` lines.
- 189 sampled `D1 direct upload result diag` lines.
- 59 sampled `D1 direct upload ARGB8 bytes diag` lines.
- 130 sampled `D1 direct upload float bytes diag` lines.
- 87 sampled `D1 upload miss diag` lines.
- 24 sampled `D1 cache mismatch diag` lines.
- No actual fatal errors were present in the completed VM-backed run; the only
  `fatal` text match was the `Show fatal error hints: false` config line.

Interpretation:

- This did not fix the Tower corruption. Combining raw depth-only
  D32S8-to-X32 copies with exact fallback suppression kept the raw-depth visual
  signature: the rainbow body corruption was removed, but the black band,
  missing/black ship body, and `baboon` failure remained.
- The result argues against stale exact direct CPU fallback uploads as the
  remaining root. The next useful target is the producer/consumer
  interpretation of the first range itself: earlier or later view state,
  render-target contents, resolve/copy ordering, or the source framebuffer state
  feeding `0x341bf000`.

Cleanup/state:

- Reverted the raw-depth copy and exact fallback zeroing experiment from the
  local RPCS3 tree.
- Rebuilt RPCS3 back to the diagnostic baseline. Build succeeded with only the
  usual FAudio alignment warning.
- Confirmed RPCS3 was stopped and no local v2 server process remained after the
  run.

## 2026-06-22 - High-24 D32S8-to-X32 pack experiment

Tested one remaining representation variant between the normal D24F pack and
the raw depth-only copy. The normal D32S8 readback path for the first Tower
range uses `f32_to_d24f(bits)` (`bits >> 7`) and then writes `(depth << 8) |
stencil`. The raw depth-only experiment materially changed the visual signature,
so this trial preserved the high 24 bits of the D32 float instead:
`(bits & 0xffffff00) | stencil`.

Temporary local RPCS3 change:

- Added a temporary `cs_gather_d32x8_high24` compute gather.
- In `copy_image_to_buffer()`, routed only the exact Tower shape through it:
  - Vulkan source `VK_FORMAT_D32_SFLOAT_S8_UINT`.
  - Source format class `RSX_FORMAT_CLASS_DEPTH24_FLOAT_X8_PACK32`.
  - `1024x624`, offset `0,0`, depth `1`.
- Logged matching copies as `D1 high24 D32S8->X32 copy diag`.

Build:

```sh
cmake --build build-d1-gdb-llvm19-pbfix-sdlhid-off --target rpcs3 -j8
```

Build succeeded with only the usual FAudio alignment warning.

Validation run:

- Artifact:
  `.d1/runlogs/graphics-tower-20260622-high24-d32s8-x32/`
- Runtime log preserved at:
  `.d1/runlogs/graphics-tower-20260622-high24-d32s8-x32/RPCS3.log`
- Server: v2 with fresh DB, `-seed tower-solo-gold`, main BAP
  `127.0.0.1:10000`, activity BAP `127.0.0.1:30001`, split STUN on
  `127.0.0.2`.
- Client: custom RPCS3 build booting
  `EBOOT.1.24.signon8443.signedmanifest.elf`.
- `tools/input_examples/select_titan_launch_tower.yml`: status `ok`.
- `tools/input_examples/wait_tower_post_launch.yml`: status `ok`.

Visual result:

- `select_titan_launch_tower/034-screenshot.png` (`+5s`): clean normal ship
  over Earth.
- `select_titan_launch_tower/036-screenshot.png` (`+25s`): clean distant ship
  over Earth.
- `select_titan_launch_tower/038-screenshot.png` (`+45s`): not fixed. The
  normal black band and rainbow/corrupt ship geometry returned.
- `wait_tower_post_launch/006-screenshot.png`: reached a Tower-like HUD/world
  frame, but the world was still flat white/blue corrupted geometry, not valid
  Tower rendering.

Log result from `RPCS3.log`:

- 128 sampled `D1 high24 D32S8->X32 copy diag` lines. The diagnostic cap was
  reached from `0:01:46.303` through `0:01:50.688`; the logged source was the
  intended exact shape: source Vulkan `0x82`, class `0x10`, `1024x624`,
  offset `0,0`, no byte swap.
- 154 sampled `D1 blit execute diag` lines.
- 280 sampled `D1 draw transition diag` lines.
- 157 sampled `D1 direct upload result diag` lines.
- 47 sampled `D1 direct upload ARGB8 bytes diag` lines.
- 110 sampled `D1 direct upload float bytes diag` lines.
- 79 sampled `D1 upload miss diag` lines.
- 30 sampled `D1 cache mismatch diag` lines.
- No RPCS3 crash or fatal error occurred during the completed run.

Interpretation:

- This did not fix the Tower corruption. Preserving the high 24 bits of the
  D32 float was visually equivalent to the normal packed D24F failure, not to
  the raw depth-only signature.
- Together with zero-stencil, forced integer-D24, byte-swapped packed D24F, and
  high-24 packing, the simple packed-word variants are now exhausted. The
  raw-depth-only result remains the outlier, so the remaining useful questions
  are likely outside this one gather expression: either the direct image-copy
  path changes synchronization/layout/format handling in a way the compute
  gather does not, or the later consumers need a different view/lifetime rule
  around the produced first-range image.

Cleanup/state:

- Reverted the temporary high-24 gather and call-site branch from the local
  RPCS3 tree.
- Rebuilt RPCS3 back to the diagnostic baseline. Build succeeded with only the
  usual FAudio alignment warning.
- Confirmed RPCS3 was stopped and no local v2 server process remained after the
  run.

## 2026-06-22 - Compute raw-depth D32S8-to-X32 isolation experiment

Goal:

- Isolate whether the earlier raw-depth-only result came from the data
  representation or from the direct depth-as-color image-copy path. The earlier
  direct-copy experiment changed both at once: it copied the depth aspect
  straight into the X32/R32 destination path and produced a distinct visual
  signature, but still did not fix Tower. This run kept the normal scratch
  `copy_image_to_buffer()` plus compute-gather path, while changing only the
  exact Tower D32S8-to-X32 gather expression to write raw D32 depth words.

Temporary local RPCS3 change:

- Added a temporary `cs_gather_d32x8_raw_depth` compute gather.
- In `copy_image_to_buffer()`, routed only the exact Tower shape through it:
  - Vulkan source `VK_FORMAT_D32_SFLOAT_S8_UINT`.
  - Source format class `RSX_FORMAT_CLASS_DEPTH24_FLOAT_X8_PACK32`.
  - `1024x624`, offset `0,0`, depth `1`.
- Logged matching copies as `D1 compute-raw-depth D32S8->X32 copy diag`.

Build:

```sh
cmake --build build-d1-gdb-llvm19-pbfix-sdlhid-off --target rpcs3 -j8
```

Build succeeded with only the usual FAudio alignment warning.

Validation run:

- Artifact:
  `.d1/runlogs/graphics-tower-20260622-compute-raw-depth-d32s8-x32/`
- Runtime log preserved at:
  `.d1/runlogs/graphics-tower-20260622-compute-raw-depth-d32s8-x32/RPCS3.log`
- Server: v2 with fresh DB, `-seed tower-solo-gold`, main BAP
  `127.0.0.1:10000`, activity BAP `127.0.0.1:30001`, split STUN on
  `127.0.0.2`.
- Client: custom RPCS3 build booting
  `EBOOT.1.24.signon8443.signedmanifest.elf`.
- `tools/input_examples/select_titan_launch_tower.yml`: status `ok`.
- `tools/input_examples/wait_tower_post_launch.yml`: status `ok`.

Visual result:

- `select_titan_launch_tower/034-screenshot.png` (`+5s`): clean normal ship
  over Earth.
- `select_titan_launch_tower/036-screenshot.png` (`+25s`): clean distant ship
  over Earth.
- `select_titan_launch_tower/038-screenshot.png` (`+45s`): not fixed. The
  normal black band and rainbow/corrupt ship geometry returned.
- `wait_tower_post_launch/006-screenshot.png`: immediate orbit `baboon`
  overlay (`Removed from game world`). This did not reach a valid Tower frame.

Log result from `RPCS3.log`:

- 128 sampled `D1 compute-raw-depth D32S8->X32 copy diag` lines. The
  diagnostic cap was reached from `0:01:47.143` through `0:01:51.667`; the
  logged source was the intended exact shape: source Vulkan `0x82`, class
  `0x10`, `1024x624`, offset `0,0`, no byte swap.
- 160 sampled `D1 blit execute diag` lines.
- 286 sampled `D1 draw transition diag` lines.
- 168 sampled `D1 direct upload result diag` lines.
- 50 sampled `D1 direct upload ARGB8 bytes diag` lines.
- 118 sampled `D1 direct upload float bytes diag` lines.
- 82 sampled `D1 upload miss diag` lines.
- 17 sampled `D1 cache mismatch diag` lines.
- No RPCS3 crash or fatal error occurred during the completed run; the crash
  grep only found normal `sys_crashdump` imports/TODO lines and abort-related
  symbol names.

Interpretation:

- This did not fix the Tower corruption. More importantly, compute raw-depth
  did not reproduce the earlier direct raw-depth signature; it looked like the
  normal packed-depth failure through orbit and then hit `baboon`.
- The raw-depth-only outlier is therefore unlikely to be explained by raw D32
  words alone. The next useful isolation target is the direct image-copy path
  itself: layout/aspect barriers, depth-as-color copy semantics, destination
  image view/format state, or GPU contents immediately after copy.

Cleanup/state:

- Reverted the temporary compute raw-depth gather and call-site branch from the
  local RPCS3 tree.
- Rebuilt RPCS3 back to the diagnostic baseline. Build succeeded with only the
  usual FAudio alignment warning.
- Confirmed RPCS3 was stopped and no local v2 server process remained after the
  run.

## 2026-06-22 - D32S8 post-compute barrier experiment

Hypothesis:

- The D32S8 `copy_image_to_buffer()` path writes the packed destination through
  a compute gather, but `copy_image_typeless()` callers normally transition from
  transfer write to transfer read. If the compute write was not made visible to
  the subsequent transfer-read path, the normal packed D32S8 result and the
  earlier compute raw-depth negative could both be misleading.

Temporary local RPCS3 change:

- In `copy_image_to_buffer()`, after the D24/D32S8 compute gather and only when
  `options.sync_region` was absent, inserted a buffer barrier from
  `VK_PIPELINE_STAGE_COMPUTE_SHADER_BIT`/`VK_ACCESS_SHADER_WRITE_BIT` to
  `VK_PIPELINE_STAGE_TRANSFER_BIT`/`VK_ACCESS_TRANSFER_READ_BIT`.
- Logged exact Tower D32S8 shape matches as
  `D1 D32S8 post-compute barrier diag`.

Build:

```sh
cmake --build build-d1-gdb-llvm19-pbfix-sdlhid-off --target rpcs3 -j8
```

Build succeeded with only the usual FAudio alignment warning.

Validation run:

- Artifact:
  `.d1/runlogs/graphics-tower-20260622-postcompute-barrier-d32s8/`
- Runtime log preserved at:
  `.d1/runlogs/graphics-tower-20260622-postcompute-barrier-d32s8/RPCS3.log`
- Server: v2 with fresh DB, `-seed tower-solo-gold`, main BAP
  `127.0.0.1:10000`, activity BAP `127.0.0.1:30001`, split STUN on
  `127.0.0.2`.
- Client: custom RPCS3 build booting
  `EBOOT.1.24.signon8443.signedmanifest.elf`.
- `tools/input_examples/select_titan_launch_tower.yml`: status `ok`.
- `tools/input_examples/wait_tower_post_launch.yml`: status `ok`.

Visual result:

- `select_titan_launch_tower/034-screenshot.png`: clean normal ship over Earth.
- `select_titan_launch_tower/036-screenshot.png`: clean distant ship over
  Earth.
- `select_titan_launch_tower/038-screenshot.png`: not fixed. The normal black
  band plus rainbow/corrupt ship geometry returned.
- `wait_tower_post_launch/002-screenshot.png`: black/loading screen.
- `wait_tower_post_launch/004-screenshot.png` and
  `wait_tower_post_launch/006-screenshot.png`: Tower-like HUD/world reached,
  but geometry remained flat white/blue and corrupted.

Log result from `RPCS3.log`:

- 128 sampled `D1 D32S8 post-compute barrier diag` lines. The diagnostic cap
  was reached from `0:01:47.301` through `0:01:51.654`; the logged source was
  the intended exact shape: source Vulkan `0x82`, class `0x10`, `1024x624`,
  offset `0,0`.
- 154 sampled `D1 blit execute diag` lines.
- 278 sampled `D1 draw transition diag` lines.
- 156 sampled `D1 direct upload result diag` lines.
- 47 sampled `D1 direct upload ARGB8 bytes diag` lines.
- 109 sampled `D1 direct upload float bytes diag` lines.
- 79 sampled `D1 upload miss diag` lines.
- 35 sampled `D1 cache mismatch diag` lines.
- No RPCS3 crash or fatal error occurred during the completed run; the crash
  grep only found normal `Show fatal error hints: false`, `sys_crashdump`
  imports/TODO lines, and abort-related symbol names.

Interpretation:

- The barrier-only change did not fix or materially alter the normal packed
  D32S8 Tower failure. Missing compute-to-transfer visibility by itself is not
  the root cause of the graphics corruption.

## 2026-06-22 - Raw-depth D32S8 gather with post-compute barrier experiment

Hypothesis:

- The earlier compute raw-depth gather may have been invalid because it lacked
  the post-compute barrier tested above. Re-run the raw-depth gather with the
  barrier active to determine whether the direct raw-depth signature can be
  reproduced through the compute path.

Temporary local RPCS3 change:

- Added a temporary `cs_gather_d32x8_raw_depth` compute gather.
- Routed only the exact Tower D32S8-to-X32 shape through it:
  - Vulkan source `VK_FORMAT_D32_SFLOAT_S8_UINT`.
  - Source format class `RSX_FORMAT_CLASS_DEPTH24_FLOAT_X8_PACK32`.
  - `1024x624`, offset `0,0`, depth `1`.
- Kept the post-compute transfer-read barrier from the previous experiment.
- Logged matching copies as `D1 barrier+raw-depth D32S8->X32 copy diag`.

Build:

```sh
cmake --build build-d1-gdb-llvm19-pbfix-sdlhid-off --target rpcs3 -j8
```

Build succeeded with only the usual FAudio alignment warning.

Validation run:

- Artifact:
  `.d1/runlogs/graphics-tower-20260622-barrier-raw-depth-d32s8-x32/`
- Runtime log preserved at:
  `.d1/runlogs/graphics-tower-20260622-barrier-raw-depth-d32s8-x32/RPCS3.log`
- Server: v2 with fresh DB, `-seed tower-solo-gold`, main BAP
  `127.0.0.1:10000`, activity BAP `127.0.0.1:30001`, split STUN on
  `127.0.0.2`.
- Client: custom RPCS3 build booting
  `EBOOT.1.24.signon8443.signedmanifest.elf`.
- `tools/input_examples/select_titan_launch_tower.yml`: status `ok`.
- `tools/input_examples/wait_tower_post_launch.yml`: status `ok`.

Visual result:

- `select_titan_launch_tower/034-screenshot.png`: clean normal ship over Earth.
- `select_titan_launch_tower/036-screenshot.png`: clean distant ship over
  Earth.
- `select_titan_launch_tower/038-screenshot.png`: not fixed, but the earlier
  raw-depth signature returned. The black band remained, the rainbow body was
  mostly gone, and the ship was mostly black/missing with engines, trails, and
  lights still visible.
- `wait_tower_post_launch/002-screenshot.png`,
  `wait_tower_post_launch/004-screenshot.png`, and
  `wait_tower_post_launch/006-screenshot.png`: Tower-like world/HUD reached,
  but geometry stayed flat white/blue and corrupted; `006` showed a blocky
  central shape.

Log result from `RPCS3.log`:

- 128 sampled `D1 barrier+raw-depth D32S8->X32 copy diag` lines.
- 128 sampled `D1 D32S8 post-compute barrier diag` lines.
- The diagnostic caps were reached from `0:01:47.193` through `0:01:51.434`;
  the logged source was the intended exact shape: source Vulkan `0x82`, class
  `0x10`, `1024x624`, offset `0,0`, no byte swap.
- 156 sampled `D1 blit execute diag` lines.
- 281 sampled `D1 draw transition diag` lines.
- 160 sampled `D1 direct upload result diag` lines.
- 48 sampled `D1 direct upload ARGB8 bytes diag` lines.
- 112 sampled `D1 direct upload float bytes diag` lines.
- 80 sampled `D1 upload miss diag` lines.
- 26 sampled `D1 cache mismatch diag` lines.
- No RPCS3 crash or fatal error occurred during the completed run; the crash
  grep only found normal `Show fatal error hints: false`, `sys_crashdump`
  imports/TODO lines, and abort-related symbol names.

Interpretation:

- This did not fix Tower graphics.
- It did show that raw D32 depth is a meaningful representation difference:
  with the proper post-compute barrier, the compute path reproduced the earlier
  direct raw-depth visual signature. The previous compute raw-depth negative was
  likely a synchronization artifact.
- Raw depth alone remains insufficient. The black band/missing ship and the
  corrupted Tower world point toward the first-range consumer/view/lifetime
  path, or a hybrid representation issue where X32 consumers and later ARGB8
  consumers require different interpretations of the same copied region.

Cleanup/state:

- Reverted the temporary post-compute barrier, raw-depth compute gather, exact
  D32S8 branch, and experiment diagnostics from the local RPCS3 tree.
- Rebuilt RPCS3 back to the diagnostic baseline. Build succeeded with only the
  usual FAudio alignment warning.
- Confirmed RPCS3 was stopped and no local v2 server process remained after the
  run.

## 2026-06-22 - First-range ARGB8 identity-remap experiment

Starting point:

- Continued from the raw-depth D32S8 finding above. That run showed raw D32
  depth is meaningful when synchronized correctly, but still did not fix Tower.
- The remaining suspect was the first range `0x341bf000..0x3442efff` being
  consumed as both X32 and ARGB8. Exact ARGB8 consumers use non-default remap
  metadata (`old_remap=0xaa93` in the upload/format diagnostics), while X32
  consumers use the normal float path.

Hypothesis:

- The first-range ARGB8 consumers might be sampling the right backing data
  through the wrong RSX remap/view metadata. If so, forcing only the exact
  `0x341bf000`, ARGB8, `1024x624`, `pitch=4096`, one-mipmap consumers to the
  default/identity remap should improve the black-band/rainbow load-in.

Temporary RPCS3 changes:

- In `rpcs3/Emu/RSX/Common/texture_cache.h`, for the exact first-range ARGB8
  texture lookup shape, replaced the `tex.decoded_remap()` used by
  `fast_texture_search()`, mipmap gather, and final `get_view()` with
  `rsx::default_remap_vector`.
- In `rpcs3/Emu/RSX/VK/VKDraw.cpp`, for the same exact first-range ARGB8
  request, replaced `sampler_state->format_ex.encoded_remap` with
  `RSX_TEXTURE_REMAP_IDENTITY`.
- Logged these as `D1 first-range ARGB8 identity-remap lookup diag` and
  `D1 first-range ARGB8 identity-remap format_ex diag`.

Build:

```sh
cmake --build build-d1-gdb-llvm19-pbfix-sdlhid-off --target rpcs3 -j8
```

Build succeeded with only the usual FAudio alignment warning.

Validation run:

- First artifact:
  `.d1/runlogs/graphics-tower-20260622-first-range-argb8-identity-remap/`
- The first run reached the Tower launch screen but failed to launch because the
  scripted final `cross` did not move off the calibrated Launch reference.
  Additional cursor/press retries showed a stale or unreliable input state, so
  that run was not used for graphics judgment.
- Valid retry artifact:
  `.d1/runlogs/graphics-tower-20260622-first-range-argb8-identity-remap-retry2/`
- Runtime log preserved at:
  `.d1/runlogs/graphics-tower-20260622-first-range-argb8-identity-remap-retry2/RPCS3.log`
- Server: v2 with fresh DB, `-seed tower-solo-gold`.
- Client: custom RPCS3 build booting
  `EBOOT.1.24.signon8443.signedmanifest.elf`.
- `tools/input_examples/select_titan_launch_tower.yml`: status `ok`.
- `tools/input_examples/wait_tower_post_launch.yml`: status `ok`.

Visual result:

- `select_titan_launch_tower/034-screenshot.png`: clean normal ship over Earth.
- `select_titan_launch_tower/036-screenshot.png`: clean distant ship over
  Earth.
- `select_titan_launch_tower/038-screenshot.png`: not fixed. The known black
  plane/band and rainbow-corrupted ship geometry returned during load-in.
- `wait_tower_post_launch/002-screenshot.png`,
  `wait_tower_post_launch/004-screenshot.png`, and
  `wait_tower_post_launch/006-screenshot.png`: the client displayed a
  `baboon` disconnect overlay after the corrupted load-in, so this run did not
  reach a stable live Tower Plaza.

Log result from `RPCS3.log`:

- 87 sampled `D1 first-range ARGB8 identity-remap lookup diag` lines.
- 87 sampled `D1 first-range ARGB8 identity-remap format_ex diag` lines.
- The hook hit the intended exact shape: `addr=0x341bf000`, old remap
  `0xaa93`, request format `0x85`/texture format `0xa5`, `1024x624`,
  `pitch=4096`.
- `D1 draw transition diag` still saw exact ARGB8 consumers after the override,
  now with identity-style remap encoding (`remap=0xaae4`) on the exact ARGB8
  draw samples.
- 327 sampled `D1 draw transition diag` lines.
- 238 sampled `D1 blit execute diag` lines.
- 6133 sampled `D1 fs texture upload diag` lines.
- 269 sampled `D1 direct upload result diag` lines.
- 75 sampled `D1 direct upload ARGB8 bytes diag` lines.
- 194 sampled `D1 direct upload float bytes diag` lines.
- 107 sampled `D1 upload miss diag` lines.
- 27 sampled `D1 cache mismatch diag` lines.
- No RPCS3 crash/fatal was found; the only fatal grep hit was the normal
  `Show fatal error hints: false` setting line.

Interpretation:

- This did not fix Tower graphics.
- The exact first-range ARGB8 remap metadata is not the root cause by itself:
  the override fired on the intended consumers, changed the runtime remap
  encoding, and still reproduced the black band plus rainbow ship corruption.
- The next useful path is below remap/view swizzle: either the source data copied
  into the first range is already wrong for one consumer family, or the same
  backing range needs representation-dependent treatment for X32 and ARGB8
  consumers that cannot be solved by remap alone.

Cleanup/state:

- Removed the temporary identity-remap lookup and `format_ex` override from the
  local RPCS3 tree.
- Verified no `identity-remap`, `d1_first_tower_argb8_identity`,
  `d1_first_range_argb8_identity`, or `d1_texture_remap` symbols remained in
  `texture_cache.h`/`VKDraw.cpp`.
- Rebuilt RPCS3 back to the diagnostic baseline. Build succeeded with only the
  usual FAudio alignment warning.
- Confirmed RPCS3 was stopped and no local v2 server process remained after the
  run.

## 2026-06-22 - Fragment-program decompiler reframing + invalid-shader paint test

Context shift: every experiment above targets the texture-cache X32/ARGB8/Y16
aliasing theory. This pass instead audited the *other* large uncommitted change
in the local RPCS3 tree that all of those experiments were silently built on top
of, and which the texture-cache thread never isolated: the fragment-program
decompiler/assembler.

What the uncommitted FP diff actually does (all explicitly Destiny-Tower-shader
related, several with unverified/guessed semantics):

- `FragmentProgramDecompiler.cpp` `GetSRC` `RSX_FP_REGISTER_TYPE_UNKNOWN`
  (src type 3): upstream marks this `m_is_valid_ucode = false` (treats the whole
  ucode as corrupt). The local change reinterprets it as a "reuse the previous
  source value" path (`m_last_src_value`) — comment says "Destiny uses this as a
  previous-source reuse path in Tower shaders". This is a guess at hardware
  semantics.
- `ClampValue` precision modifiers 6/7 forced to no-ops ("Destiny emits these
  values in Tower shaders").
- `handle_tex_srb`: `BEMLUM` copied from `BEM` ("TODO: Verify BEMLUM on real
  RSX"), `TIMESWTEX` treated as pass-through `$0` ("Unknown NV40 opcode"),
  `TEXBEM` "Untested", plus `POW`, `NULL_30/32/3F`.
- `FPToCFG.cpp`: compact flow-control guard (only treat the high opcode bit as
  flow control when `no_dest && !set_cond && opcode <= RET-0x40`); `CAL` changed
  from `throw` to "treat as no-op" + diag.
- `FragmentInterpreter.glsl`: matching compact-flow guard.

Why this looked promising: the failure is clean orbit/ship but corrupt only once
the Tower-specific bump-mapped geometry loads. Orbit shaders do not use the
BEM/TIMESWTEX/src-type-3/precision paths; Tower surface shaders plausibly do.
The latest texture-cache run's `RPCS3.log`
(`graphics-tower-20260622-first-range-argb8-identity-remap-retry2`) also showed
**70 `Fragment program decompile ended at code level N; recovering invalid
shader block` events + 6 `Unimplemented SIP instruction: CAL`**, and an
invalid-recovered shader compiles to `void main(){ discard; }`
(`FragmentProgramDecompiler.cpp:873-891`), i.e. it removes that geometry
entirely → black/missing. That matches the reported black band / missing ship
far better than texture aliasing.

Experiment (invalid-shader paint):

- Changed only the `!m_is_valid_ucode` recovery branch so broken shaders write
  solid magenta `ocol0 = vec4(1,0,1,1)` instead of `discard;`. This affects only
  shaders that already failed to decompile, so it cannot regress valid
  rendering. Goal: if the black band / corrupt ship turns magenta, the
  corruption is mis-decoded shaders, not texture-cache aliasing.

Runtime: `.d1/runlogs/graphics-tower-20260622-114624-invalid-shader-magenta-paint/`.
Server = v2 fresh DB `-seed tower-solo-gold`, BAP main `:10000` / activity
`:30001`, split STUN on `127.0.0.2`, world UDP `127.0.0.1:3074`. Client =
custom build booting `EBOOT.1.24.signon8443.signedmanifest.elf`. Flow =
`tools/input_examples/select_titan_launch_tower.yml`.

Operational note (cost two false starts; the fix is already in
`notes/private-server.md:921`): the v2 server's auto-generated TLS cert is
**rejected** by this EBOOT (`tls: unknown certificate`, game shows "Destiny
servers are not available"). The `signon8443.signedmanifest` ELF requires
`-cert .d1/certs/capture-local/signon-wildcard.crt -key
.d1/certs/capture-local/signon-wildcard.key`. With that cert, SignOn → 200 and
the launch flow runs.

Key result — the paint never fired, and that is the finding:

- The first warm-cache run reproduced the +45s corruption
  (`select_titan_launch_tower/038-screenshot.png`: black band + rainbow ship,
  then `baboon`) but logged **0** `recovering invalid shader block` lines. The
  131,132-entry on-disk shader cache for this EBOOT
  (`~/Library/Caches/rpcs3/cache/NPUB31202/ppu-4Y5...signon8443.signedmanifest.elf/shaders_cache`)
  means decompilation is skipped on cache hit, so the magenta branch was never
  reached.
- Repeated with a **cold** shader cache (warm cache moved aside, fresh reboot).
  Boot/char-select/orbit/fly-in all decompiled fresh, reproduced the corrupt
  fly-in and the `baboon` "Removed from the game world" screen, and still logged
  **0** `recovering invalid shader block`, **0** `CAL`, **0** `Unknown/illegal
  instruction`, **0** `Invalid Src` — i.e. **zero RSX fragment-shader errors**.
  The only faults were the usual SPURS-kernel SPU segfaults. The cold run
  compiled 449 fragment shaders before `baboon`; none were invalid.

Interpretation:

- The invalid-shader-discard mechanism is **not** the cause of the fly-in
  corruption: it reproduces with all-valid fragment shaders. The magenta
  hypothesis is refuted for the fly-in symptom.
- This also means the uncommitted FP opcode work already did something real:
  retry2's 70 `recovering invalid shader block` shaders are **0** with the
  current source, so those previously-invalid Tower shaders now decompile as
  valid — yet the corruption persists unchanged. Two live possibilities remain:
  1. The speculative FP opcode implementations (`src type 3` →
     previous-source-reuse, `TIMESWTEX` → pass-through, `BEMLUM` → BEM,
     precision 6/7 → no-op) are **valid-but-wrong** GLSL and miscompile the Tower
     surface shaders. This was never tested in isolation.
  2. It is genuinely the texture-cache X32/ARGB8 path the rest of this log
     chased.
- Caveat: the cold run `baboon`'d during the fly-in, so only ~449 shaders were
  exercised; the deeper Tower-world shader set (part of the warm 131k cache) was
  not re-decompiled cold and could still contain invalids. But the *fly-in*
  black band + rainbow ship — the primary symptom — is produced with 0 invalid
  shaders.

Recommended next experiment (not yet run): isolate hypothesis (1). A/B the
speculative FP opcode implementations by making each suspect path emit a
distinctive constant color at the *valid* codegen site (e.g. paint the output of
any fragment program that uses `src type 3` / `TIMESWTEX` / `BEMLUM`), then run
the deterministic flow and check whether the corrupt fly-in geometry takes the
marker color. That localizes whether the speculative opcodes feed the corruption
without relying on the (now-empty) invalid-shader path. If they do not, the
texture-cache path is the remaining suspect.

Cleanup/state:

- Reverted the magenta paint; `!m_is_valid_ucode` is back to the original
  `discard;` recovery. Verified no `invalid-shader paint` / magenta literal
  remains; `FragmentProgramDecompiler.cpp` diff is back to the original
  uncommitted FP changes only.
- Restored the warm 131,132-entry shader cache (removed the cold-run cache) so
  normal runs stay fast.
- Rebuilt RPCS3 to the diagnostic baseline.
- Stopped RPCS3 and the v2 server; confirmed no lingering processes.

## 2026-06-22 - Speculative FP opcode paint test (hypothesis 1)

Follow-up to the previous entry's recommended experiment. The invalid-shader
test showed the fly-in corruption occurs with 0 invalid/discarded shaders, so the
remaining FP-side possibility was that the speculative-but-*valid* Tower opcode
reimplementations (`src type 3` → previous-source-reuse, `TIMESWTEX` →
pass-through `$0`, `BEMLUM` → BEM) emit valid-but-wrong GLSL and miscompile the
Tower surface shaders.

Diagnostic (local RPCS3, `FragmentProgramDecompiler.{h,cpp}`):

- Added `m_d1_uses_speculative` / `m_d1_speculative_mask`, set at the three
  speculative opcode sites (`GetSRC` src-type-3 → bit0, `TIMESWTEX` → bit1,
  `BEMLUM` → bit2), reset per program in `Decompile()`.
- In `BuildCode()`, for any *valid* program that used one of these opcodes,
  replaced it with a solid-green output (`ocol0 = vec4(0,1,0,1)`) and logged a
  throttled `D1 speculative-opcode FP program: mask=0x...` line. So any geometry
  drawn by such a program shows bright green, and the log counts how many
  distinct Tower programs use these opcodes.

Run: `.d1/runlogs/graphics-tower-20260622-123941-speculative-opcode-paint/`.
Same server/cert/flow as before. **Cold** shader cache (warm 131k cache moved
aside) so every shader re-decompiled and the diagnostic could fire.

Result (decisive negative):

- The launch flow completed and captured the post-launch frames. The +45s frame
  `select_titan_launch_tower/038-screenshot.png` reproduced the exact corruption
  (black band + rainbow ship).
- Across the entire cold run — boot, char-select, orbit, and the corrupt fly-in
  — **0** `D1 speculative-opcode FP program` lines. No program was painted; no
  green appears anywhere in `038`.
- So **no fragment program in the Tower launch/fly-in uses src-type-3,
  TIMESWTEX, or BEMLUM.** Hypothesis (1) is refuted: the speculative opcode
  reimplementations are not involved in the fly-in corruption.

Combined conclusion for the fly-in corruption (black band + rainbow ship), now
supported by two cold-cache experiments:

- It is rendered by **valid, non-speculative fragment shaders** — 0 invalid
  shaders (`recovering invalid shader block`), 0 `CAL`, and 0 programs using the
  speculative opcodes.
- **The fragment-program decompiler is exonerated** as the cause of the fly-in
  corruption. The corruption is bad texture *data* fed to correct shaders, which
  puts the cause squarely back on the texture-cache X32/ARGB8/depth path that the
  earlier 40-experiment thread was chasing. That thread was looking in the right
  place; the FP changes it was unknowingly built on top of are not a confounder
  for the fly-in symptom.
- Reconciliation with retry2's 70 `recovering invalid shader block` events vs 0
  now: since the corrupt fly-in uses none of the speculative opcodes, those 70
  were almost certainly converted invalid→valid by the `FPToCFG.cpp` /
  `FragmentInterpreter.glsl` compact-flow-control guard (the "flowguard" fix),
  not by the opcode reimplementations. They are also likely deeper Tower-world
  shaders, not fly-in shaders.

Recommended next direction: return to the texture-cache data path but with a
MoltenVK/Metal-specific lens not yet tried in this log. This is an Apple M2 /
MoltenVK (`VK_KHR_portability_subset`) build; the first range is filled by a
typeless `D32_SFLOAT_S8_UINT` (Vulkan `0x82`, class `0x10`) → `R32_SFLOAT`
(`0x9c`, view `0x64`) copy and then sampled as both R32F and ARGB8. Worth
checking on Metal specifically: whether that depth→color typeless image copy and
the subsequent same-memory R32F-vs-RGBA8 reinterpretation behave correctly under
MoltenVK (format reinterpretation/aspect-copy quirks), rather than more
range-scoped cache format forcing.

Cleanup/state:

- Reverted all speculative-opcode diagnostic edits (the two member fields, the
  three opcode-site flags, the `Decompile()` reset, and the `BuildCode()` green
  paint + log). Verified no `m_d1_uses_speculative` / `speculative-opcode`
  remnants; `FragmentProgramDecompiler.{cpp,h}` diff is back to the original
  uncommitted FP changes only.
- Restored the warm 131,132-entry shader cache.
- Rebuilt RPCS3 to the diagnostic baseline.
- Stopped RPCS3 and the v2 server; confirmed no lingering processes.

## 2026-06-22 - MoltenVK/Metal angle investigation (no smoking gun)

With the FP decompiler exonerated, looked at whether the fly-in corruption is a
MoltenVK/Metal-specific format-handling bug (this is an Apple M2 build, renderer
= Vulkan over `VK_KHR_portability_subset`). No build was needed; this was code +
existing-log analysis. The candidate Metal-specific failure was that the first
range is `R32_SFLOAT` but also read as `R8G8B8A8`, and Metal only allows texture
views / blits between formats in the same "pixel format compatibility group" —
R32Float and RGBA8Unorm are in *different* groups, so an image-to-image
reinterpretation could be silently wrong on Metal where it is fine on desktop
Vulkan.

Findings (all point away from a Metal-specific cause):

1. GL-vs-VK isolation is unavailable. The earlier OpenGL attempt
   (`graphics-tower-20260621-023111-opengl`) never rendered — RPCS3 stayed
   idle/shutdown with no window on this build's GL backend — so the cleanest
   "is it Vulkan-specific?" test cannot be run here.
2. No MoltenVK complaints. The run logs (`mvk-info` lines are present, so MVK
   logging is active) contain **0** format-substitution / blit-fallback /
   "unsupported format" / incompatible-copy / view-format messages. MoltenVK
   reports version **1.4.2** (Metal3 argument buffers), VkInstance at Vulkan
   1.2. It is not overtly refusing any format op in this scene.
3. The reinterpretation copies are buffer-mediated, so they are Metal-safe.
   `vk::copy_image_typeless()` (`VKTexture.cpp:328`) does *not* do a direct
   `vkCmdCopyImage` for differing formats; it round-trips through a scratch
   buffer (`copy_image_to_buffer` → optional convert → `copy_buffer_to_image`,
   lines 391/449). A byte buffer round-trip is exact regardless of Metal pixel
   format groups, so the depth→X32 typeless copy is not subject to the Metal
   format-group restriction.
4. The two first-range consumers' data paths are not reinterpretation copies
   anyway: the X32 consumer is fed by the buffer-mediated depth→X32 typeless
   copy (point 3), and the ARGB8 consumer is created by a fresh direct CPU
   upload (`create_new_texture`, `req_fmt=0x85`) reading CPU VM — neither uses a
   Metal image-to-image format-group reinterpretation.
5. `R32_SFLOAT` filtering is supported on Apple Silicon (M2 = Apple GPU family
   8 supports 32-bit float filtering), and depth is typically point-sampled
   anyway, so the "R32F not filterable on Metal" failure mode does not apply
   here. (`vulkaninfo` is not installed, so this was not re-queried live; it is a
   documented Apple feature-set fact.)

Conclusion:

- The fly-in corruption is **not** a MoltenVK/Metal-specific format bug. It is a
  genuine RPCS3 texture-cache *logic* problem — the X32/depth vs ARGB8
  same-range aliasing + data-provenance/lifetime for Destiny's G-buffer pattern
  — that would very likely reproduce on desktop Vulkan as well. The earlier
  40-experiment thread localized the right region; it is a hard aliasing/lifetime
  issue, not a Metal quirk.
- Most-promising remaining mechanism (consistent with everything so far): the
  ARGB8 first-range consumer is built from a fresh CPU upload of VM at
  `0x341bf000`, but the live contents of that range were produced GPU-side by the
  depth→X32 blit and may not be flushed back to CPU VM when the ARGB8 upload
  reads it — so the ARGB8 view samples stale/zero bytes. The prior "alias copy"
  experiments fed the ARGB8 consumer the X32 image bytes via copy and did not
  fix it, which (if those copies were correct) further suggests the ARGB8
  consumer expects *different* produced contents than the depth, i.e. a true
  producer/consumer ordering problem rather than a representation mismatch.

Recommended next steps (in priority order):
1. Reproduce on upstream/desktop RPCS3 (Linux/Windows, real Vulkan + working GL
   backend) to (a) confirm it is not Metal-specific and (b) regain the GL-vs-VK
   isolation test that is blocked on macOS. This also tells us whether it is a
   known/ reportable upstream Destiny issue.
2. If staying on this build: instrument the exact producer→consumer ordering for
   `0x341bf000` — log the GPU depth-blit completion vs the ARGB8 direct-upload
   CPU read, and test forcing a GPU→CPU flush of the X32 section immediately
   before any ARGB8 direct upload of the same range (distinct from the prior
   image-to-image alias-copy attempts).

State: no source changes this pass (analysis only). RPCS3 and the v2 server are
stopped; the tree and warm shader cache are unchanged from the previous entry's
baseline.

## 2026-06-22 - Comparative run on Linux + NVIDIA RTX 3060 Ti (native Vulkan)

Goal: empirically settle whether the Tower fly-in corruption is MoltenVK/Metal
specific by running the *same* custom RPCS3 fork against the *same* d1 server on
a completely different stack: Ubuntu 24.04, NVIDIA RTX 3060 Ti, native Vulkan
(driver 580.159.03), no Metal/MoltenVK anywhere.

Tracked comparison artifacts:
`captures/rpcs3/graphics/20260622-linux-nvidia-comparison/`
- `mac-moltenvk-flyin-45s-corrupt.png` (Mac MoltenVK reference, +45s)
- `nvidia-flyin-05s.png`, `nvidia-flyin-26s.png` (clean early fly-in)
- `nvidia-flyin-46s-corrupt.png`, `nvidia-tower-load-corrupt.png` (corruption)
- `nvidia-charselect.png`, `nvidia-director.png` (clean menus)

### Environment setup (host: `ssh a7950x`)

- Fixed a pre-existing NVIDIA driver/library mismatch: loaded kernel module was
  580.126.09 while userspace libs were 580.159.03 (package updated without
  reboot). Reloaded the module surgically (`systemctl stop gdm`; `modprobe -r
  nvidia_drm nvidia_modeset nvidia_uvm nvidia`; `modprobe nvidia`; restart gdm)
  rather than rebooting, to preserve the user's long-running tmux sessions.
  `nvidia-smi` then reported 580.159.03.
- Docker GPU was still broken afterward: the CDI spec in `/var/run/cdi/nvidia.yaml`
  was stale (referenced `libEGL_nvidia.so.580.126.09`). Regenerated with
  `nvidia-ctk cdi generate` to both `/etc/cdi` and `/var/run/cdi`. Container GPU
  + Vulkan then worked.
- Container Vulkan requires `--device nvidia.com/gpu=all` (CDI) **plus**
  `NVIDIA_DRIVER_CAPABILITIES=all` to inject the graphics/Vulkan ICD; the default
  `compute,utility` caps do not expose Vulkan.

### Build

- Transferred the dirty kallsyms RPCS3 fork tree (with all the D1 texture-cache
  diagnostics/experiments from this log) and built it inside the project's own CI
  image `rpcs3/rpcs3-ci-jammy:1.12` (clang/lld, static LLVM at `/opt/llvm`,
  `ninja rpcs3`). Built a small runtime image on top adding Xvfb, ImageMagick,
  xdotool, vulkan-tools. RPCS3 ran headless under `Xvfb :99` with
  `QT_QPA_PLATFORM_PLUGIN_PATH=/usr/plugins/platforms`.
- Building the *same dirty tree* is the right control: the only variables vs the
  Mac are GPU + driver + OS + (MoltenVK vs native Vulkan). All D1 source
  modifications are identical.

### Server / client wiring (things future runs need)

- v2 server cross-compile note: `internal/stun/server.go` uses
  `syscall.SO_REUSEPORT`, which Go's `syscall` exposes on darwin/BSD but **not**
  linux. Patched the throwaway box copy to the literal `0xf`. (Mac source
  untouched.)
- The v2 server seeds its DB programmatically, but it **replays captured BAP
  fixtures from files**: `captures/ps3/traffic/<ts>/decrypted/decrypted_bap.jsonl`
  (8 of them, ~25 MB, listed in `internal/bap/fixtures.go`). These are required
  at the server's CWD. Plus `captures/ps3/content/cdn-manifest-51273.pb` for the
  content manifest. Missing fixtures was the single biggest gotcha — see below.
- RPCS3 client needs, beyond the 18 GB game install: `dev_flash` firmware,
  `dev_hdd0/home/00000001/exdata/UP0002-NPUB31202_00-DESTINYTHEGAME01.rap`
  (NPDRM license — without it: "HDD boot game is corrupted" via
  `sceNpDrmIsAvailable2 -> SCE_NP_DRM_ERROR_LICENSE_NOT_FOUND`), `rpcn.yml`
  (the same RPCN account `RPCS3_7KCJ0UIUcU` as the Mac — without PSN sign-in:
  "buffalo"), `config.yml` (renderer Vulkan + WCB/RCB + IP-swap list, adapter
  changed to the 3060 Ti), `GuiConfigs/` (to skip the first-run welcome dialog),
  and `ipc.yml` (PINE enabled, socket lands at `/tmp/rpcs3.sock`).
- `tools/rpcs3ctl.py` works in the container for PINE pad input (the D1 pad
  overlay), but its screenshot/cursor-tracking path is macOS-only, so screenshots
  were taken with ImageMagick `import -window root` and navigation was driven
  with raw `pad press`/`pad stick` instead of the `flow` YAML.

### Boot-blocker chain (each resolved)

Title -> "buffalo" (PSN) -> copied `rpcn.yml` -> "nightingale" (config download)
-> copied content manifest -> "weasel" (could not connect) -> **fixtures**.

The "weasel" was the instructive one. The main BAP handshake completed crypto and
ran through context 4, then the client closed the session and showed weasel,
deterministically. Diffing the box vs a successful Mac trace at the exact stall:
the context-4 `0x0a` "generated request" was **byte-identical** on both (same
account bytes), but the server's `0x0b` response differed — Mac 56 bytes (full
identity-lookup fixture `GeneratedFixtureTowerSoloProfileGate`, token `0x01f7`),
box only 9 bytes (the fallback). Root cause: the box server lacked the
`captures/ps3/traffic/.../decrypted_bap.jsonl` fixture files, so it could not
replay that response and the client bailed. After transferring all 8 fixture
files and restarting the server, the client advanced past context 4 (reached
context 16+, session stayed open) -> char select -> orbit -> director -> Tower
-> launch.

### Result (the point of the exercise)

Drove the full deterministic path manually via PINE pad input: char select
(clean), orbit ship (clean), Director star map (clean), Tower launch panel
(clean), LAUNCH. Director/menu interaction note: "SET DESTINATION" and the
director nodes are a free cursor (moves with the **left** stick, does not
auto-center) and the cursor-click needs a **long** cross hold (~0.6-0.8s); short
0.2s presses do not register as clicks on those panels.

Fly-in frames on NVIDIA/Linux:
- `+5s` (`nvidia-flyin-05s.png`): clean ship over Earth. Matches Mac +5s.
- `+26s` (`nvidia-flyin-26s.png`): clean descent through Earth atmosphere.
  Matches Mac +25s.
- `+46s` (`nvidia-flyin-46s-corrupt.png`) and the subsequent Tower-load screen
  (`nvidia-tower-load-corrupt.png`): **corrupt** — a large flat overbright-white
  band where geometry should be, flat blue lower region, pronounced **rainbow
  (red/green/blue) color-fringing along every edge**, and scattered white/colored
  artifacts. The scene never resolves to a clean Tower; it stays stuck on this
  corrupted load screen (same place the Mac stalls/`baboon`s).

**Conclusion: the Tower corruption reproduces on native NVIDIA Vulkan / Linux.
It is NOT a MoltenVK/Metal-specific bug.** This empirically confirms the previous
entry's analytical conclusion. The structural corruption is identical across
platforms — flat featureless band replacing geometry, rainbow edge-fringing,
scattered artifacts, failure to render the Tower. The one cosmetic difference is
the dead band reads **black** on Mac/MoltenVK vs **overbright white** on
NVIDIA, which is consistent with both consuming the same wrong/garbage
G-buffer data (depth-derived X32 vs ARGB8 alias) and merely clamping/tonemapping
the bad values differently per driver. The bug lives in the RPCS3 texture-cache
/ surface-aliasing logic for Destiny's Tower G-buffer pattern, not in any
platform graphics layer.

This redirects future work firmly to the texture-cache producer/consumer
ordering for `0x341bf000` (depth->X32 blit vs the later ARGB8 direct CPU upload
of the same range) — and that work can now be done/validated on the Linux box
with a mainstream GPU and a working GL backend for A/B isolation, instead of only
on the macOS/MoltenVK build.

### Box state after run

Left the built RPCS3, game data, server, and fixtures in place under `~/d1c` on
the box for future runs. Stopped the RPCS3 container and the d1 server to free
the GPU. The Mac tree, warm shader cache, and config are unchanged.

## 2026-06-22 - Smoking gun (uniform upload) + paint-bisection

### Log-mining finding (free, no build): the upload is always uniform

Re-examined the existing `D1 direct upload ... bytes diag` lines in
`graphics-tower-20260622-draw-transition-diag/RPCS3.log`. Decisive:

- `0x341bf000` is direct-CPU-uploaded **112 times, every one `uniform=1`** — the
  whole 1024x624 texture is a single repeated 32-bit word (e.g. `0x04c55a47`).
  **Zero** non-uniform uploads. The per-pixel content never lives in CPU memory.
- The real content arrives via GPU **blit**: `dst=0x341bf000, src_rt=1` from a
  depth render-target (`src_surface_gcm=0x91`) and at other times a color RT
  (`gcm=0x85`).

So the bug is concrete: the game renders depth/color into GPU surfaces, blits
them into `0x341bf000` (real content lives in the **GPU surface**), then samples
`0x341bf000`; RPCS3 ignores the blit-destination surface and does a direct CPU
upload of the stale/cleared uniform VM memory. The lighting/composite shader
samples a flat single-value texture -> flat band + rainbow-fringed garbage. This
also explains the earlier partial win ("reuse shader_read as blit destination"
made the Tower HUD appear): it nudged the consumer toward the GPU surface.

### Paint-bisection experiment

To confirm the corrupt geometry actually consumes these stale uniform uploads
(vs the GPU surface), added a scoped override in the direct-upload path: right
before `upload_image_from_cpu`, overwrite the exact Tower upload's VM memory
per-format with a distinctive constant (ARGB8 `0x341bf000` -> green `0xff00ff00`;
X32 `0x341bf000` -> `0x3f800000` = 1.0f; Y16_X16 `0x3442f000` ->
`0x3c003c00`). X32 and ARGB8 share the address but upload at separate times, so
each gets its own format's paint. No cold shader cache needed (texture uploads
run every frame regardless of the shader cache).

Run: `.d1/runlogs/graphics-tower-20260622-154741-paint-bisection/`
(`RPCS3-paint.log` preserved). Server v2 fresh DB `-seed tower-solo-gold`, fixed
`signon-wildcard` cert.

Operational notes from this run:
- The D1 `rsx_log.warning` diagnostics go to RPCS3's internal log
  (`~/Library/Caches/rpcs3/RPCS3.log`), **not** rpcs3ctl's stdout
  (`.d1/rpcs3.log`). Grep the internal log (or the copied `RPCS3.log`), or it
  looks like 0 diagnostics fired.
- RPCN/PSN gotcha: the macOS RPCS3 and the Linux box share one RPCN account
  (`RPCS3_7KCJ0UIUcU`). RPCN allows one session per account, so while the box
  container was still logged in, the Mac's PSN login was reset by the server
  ("Handshake successful -> Attempting to login! -> connection reset by server"
  -> in-game "buffalo"). Freeing the box container (`docker rm -f d1rpcs3run`)
  fixed it; the Mac then logged in ("You are now logged in RPCN(...)"). RPCN
  login only happens once at boot, so a failed login needs an RPCS3 restart.
- Runs `baboon` near the +45s corruption onset, so capture frames are limited to
  the fly-in window, not the deepest Tower-load corruption.

Result:
- Paint fired during the corruption window: 23x ARGB8 (green), 68x X32 (1.0f),
  39x Y16_X16. Tower scene confirmed reached (147 blit, 278 draw-transition).
- The +45s frame (`select_titan_launch_tower/038-screenshot.png`): the same
  black band, but the ship rendered as a **dark silhouette** instead of the
  documented no-paint **rainbow-scrambled** ship. Flattening the uploaded
  G-buffer data flattened the ship's (corrupt) surface shading.
- The black band persisted unchanged. As G-buffer inputs (depth/normal/albedo),
  the paints flatten lighting rather than show literal colors, so this maps
  "these uploads feed the corrupt ship shading" but cannot crisply isolate the
  black band, which is most likely the depth side (X32 painted to 1.0=far still
  reads as empty/black).
- Blit sources for `dst=0x341bf000` this run were all `src_surface_gcm=0x91`
  (depth, 130x): the real content is depth-derived, consumed as X32 (depth) and
  aliased as ARGB8 (the suspect extra view).

Interpretation: corroborates the smoking-gun. The corrupt geometry consumes the
stale uniform direct-uploads of these ranges (painting them changed the ship
rendering), not the GPU surface. The strongest evidence remains the log: always
`uniform=1` uploads while the real depth content is blitted to the same address.

Next: the actual fix. Make the X32 and ARGB8 consumers of `0x341bf000` bind the
GPU blit-destination surface (the depth-derived content), synced, instead of the
uniform CPU upload. The cached X32 blit-destination section already exists
(`cached_dst=1 ... fmt=0x9c locked=1`); the ARGB8 lookup misses it on format
(wants `0x85`, cached is `0x9c`) and falls through to the uniform upload, so the
fix centers on serving the ARGB8 (and X32) lookups from that existing
blit-destination section instead of recreating via CPU upload.

Cleanup: reverted the paint override (tree back to the prior baseline +
diagnostics). RPCS3 stopped; the d1 server left running for the follow-up fix
run. Warm shader cache and config unchanged.

## 2026-06-22 - Blit-destination reuse fix (partial: stable Tower, still overbright)

Implemented the fix the smoking-gun pointed to. In `upload_texture`
(`texture_cache.h`), right before the "direct upload from CPU as the last
resort" fallback, for `d1_tower_graphics_range` addresses: iterate the storage
block for a GPU-origin section at the exact base address
(`blit_engine_dst`/`framebuffer_storage` context, non-null raw texture,
sufficient dimensions) and, if found, return a `copy_image_static` deferred
descriptor reusing that section's image (with the depth-aspect-safe format
adjust mirrored from the existing overlapping-locals reuse path), instead of
uploading uniform CPU memory. This serves the lookup from the real
blit-destination content even when the section is excluded by
`find_texture_from_range` (which drops dirty sections — the SPU false-dirty) or
on ARGB8 format mismatch.

Run: same dir, `RPCS3-fix.log` preserved. Frames in
`captures/rpcs3/graphics/20260622-blit-dst-reuse-fix/`.

Mechanically the fix works exactly as intended:
- `D1 blit-dst reuse FIX` fired 200x: 107x X32 (`req_fmt=0x9c` from `src=0x9c`),
  13x ARGB8 (`req_fmt=0x85` reinterpreted from `src=0x9c` X32), 18x Y16_X16
  (`0x9f` from `0x9f`).
- Direct uniform CPU uploads of the Tower ranges dropped from 112+ to **0**.

Visual result (partial):
- **Improvement**: this run reached a **stable Tower world with no `baboon`**
  (`tower-world-overbright-*.png`) — recent runs `baboon`'d at the fly-in. Tower
  geometry is clearly present (buildings, banners, radar). The uniform-upload
  elimination let the scene cohere enough to load and hold the Tower.
- **Not fixed**: the world renders heavily **overbright / washed-out blue-white**
  (an exposure/lighting blowout over visible geometry, not missing geometry).
  And the fly-in `+45s` frame (`flyin-45s-stillcorrupt.png`) still shows the
  black band + rainbow-scrambled ship.

Interpretation:
- The uniform-upload-vs-GPU-surface choice was a real contributor (eliminating it
  removed the `baboon` and reached a stable Tower), but it is **not the whole
  root cause** of the visible corruption. The endpoint (stable-but-overbright
  Tower) matches the prior "reuse shader_read as blit destination" partial win,
  reached here via a cleaner, more complete mechanism.
- The persistent overbright + the rainbow fly-in ship point to a deeper layer:
  1. The cross-format ARGB8<-X32 reinterpret (13x) serves depth-derived R32 bytes
     to an ARGB8 consumer. `0x341bf000` is written as **depth** (`gcm=0x91`) at
     some times and **color** (`gcm=0x85`) at others; my fix picks whichever
     GPU-origin section is present, so an ARGB8 consumer can get depth bytes
     reinterpreted as color -> rainbow. This is a temporal-aliasing hazard (same
     address, different content at different times) that "pick any GPU section"
     does not resolve.
  2. The overbright suggests the depth/lighting input itself is wrong (e.g. the
     D32S8->X32 depth blit content, or HDR/exposure), independent of where the
     texture bytes are sourced.

State: the fix is kept in the tree (range-scoped, a genuine improvement and a
building block, like the prior reuse experiment). RPCS3 left running on the
stable overbright Tower for inspection; d1 server up.

Next candidates (not yet run):
- A/B the cross-format reuse: restrict the fix to same-format reuse only (drop
  the ARGB8<-X32 reinterpret) to see if the rainbow fly-in clears, isolating the
  temporal-aliasing hazard.
- Investigate the overbright as a separate layer: dump/inspect the X32 depth
  section contents (is the D32S8->X32 blit producing correct depth?), and check
  the lighting/tonemap path and WCB color-buffer feedback for the Tower scene.

### A/B: same-format reuse only (cross-format ARGB8<-X32 dropped)

Added a one-line filter to the fix's section search:
`if (d1_sec.get_gcm_format() != attributes.gcm_format) continue;` — so only
same-format GPU sections are reused (X32<-X32, Y16<-Y16), dropping the
cross-format ARGB8<-X32 depth-as-color reinterpret (the suspected rainbow cause).
ARGB8 consumers then fall back to the uniform CPU upload.

Build gotcha (cost a wasted run): `cmake --build build-d1-...` must run from
`.d1/rpcs3-src` (the shell cwd had reset to the repo root from server-start
commands, so the first A/B build errored "is not a directory" but the harness
reported exit 0, and the stale 16:37 binary kept running with the cross-format
behavior). Always `cd .d1/rpcs3-src` before building, and verify the binary
mtime updated.

Run artifacts: `RPCS3-ab-sameformat.log`,
`captures/rpcs3/graphics/20260622-blit-dst-reuse-fix/ab-sameformat-*.png`.

Result (with the correct binary): fix fired 139x, only same-format
(`req_fmt=0x9c<-0x9c`, `req_fmt=0x9f<-0x9f`); ARGB8 fell back to uniform upload
(45x). Visually **identical** to the cross-format version:
- `+45s` fly-in: same rainbow-scrambled ship + black band
  (`ab-sameformat-flyin-45s.png`).
- Tower world: same overbright/washed-out blue-white over visible geometry
  (`ab-sameformat-tower-overbright.png`).

Conclusion: the cross-format ARGB8<-X32 reinterpret is **not** the cause of the
rainbow ship (it is invariant to cross- vs same-format sourcing). Kept the
same-format-only variant in the tree — it preserves the real improvement
(X32/Y16 served from GPU surfaces -> stable, "noticeably better" Tower per user)
while dropping the unjustified depth-as-color reinterpret.

Reframed understanding of the two remaining symptoms:
- **Rainbow fly-in ship**: on close inspection the ship *geometry* is
  fragmented/exploded (spiky shards), not merely mis-colored. That points to a
  vertex/geometry problem (vertex program / vertex data fetch / transform) for
  the ship asset, a different bug class than these G-buffer textures. The fork's
  custom decompiler work is fragment-side; the vertex path has not been audited.
- **Overbright Tower world**: geometry is intact, exposure/lighting is blown out
  -> a lighting/tonemap/depth layer, also separate from texture sourcing.

The texture-cache blit-destination reuse fix has taken the texture-sourcing angle
as far as it goes: it removes the uniform-upload fallback and yields a stable,
better-looking-but-overbright Tower, but the rainbow ship and overbright are
independent and need the vertex/geometry and lighting layers respectively.

State: same-format-only fix kept in the tree. RPCS3 left running on the
overbright Tower; d1 server up.

## 2026-06-22 - White-hunt: large uniform uploads, and 0xcf060000 (red herring)

User clarified the Tower load-in corruption is more severe than "overbright": large
regions are **fully white** (blown out) - the top/sides are pure white while the
Tower geometry renders as flat dark-blue blocks (`tower_white_now.png`,
`captures/rpcs3/graphics/.../wh_tower.png`). Same as the NVIDIA frame. This is the
core unsolved bug and it is independent of the blit-destination reuse fix.

Hypothesis: the white is another texture doing the same uniform-upload trick as
`0x341bf000`, but a different range outside the two ship ranges the diagnostics
watch. Added a broad "white-hunt" diagnostic: log any large (>=256x256, 32bpp)
direct CPU upload that is a uniform fill, outside the known Tower ranges.

White-hunt result (Tower scene):
- `0xcf060000` fmt=0x9f (Y16_X16) 512x312 pitch=2048 **uniform `0x78887888`**,
  **125x** - by far the dominant hit. `0x78887888` = two half-floats ~37117
  (large). 512x312 matches the `fp_ucode=608` FBO flagged earlier.
- A few `0x00ffffff` (white, A=0) ARGB8 uploads at 642x642 / 465x267, 1-2x each.

Causation test (zero `0xcf060000`'s upload): **inconclusive / red herring.**
- Zeroing it did not turn the Tower white dark; instead it blew out the
  **orbit ship** (a normally-*clean* scene) to white. So `0xcf060000` is consumed
  in the clean orbit too, not just the Tower, and its uniform value is the same
  (`0x78887888`) everywhere.
- Conclusion: `0xcf060000` is a **general lighting/material constant** used across
  scenes (load-bearing - zeroing it breaks even clean rendering), **not** the
  Tower-white differentiator. The white-hunt found a real-but-innocent texture.
  The `0x00ffffff` hits are low-count and likely UI/loading elements.

So the Tower-white cause is something that **differs** between the clean orbit
(correct) and the white Tower (wrong) - not a uniform-upload constant. The
white-is-sky / dark-flat-geometry pattern points to a depth or sky/atmosphere or
HDR-exposure layer specific to the Tower scene.

Operational notes:
- The deterministic flow (`select_titan_launch_tower.yml`) is intermittently
  failing at different `wait_image` steps (step 3, step 6) - the calibrated
  char-select/orbit image matches are fragile, costing retries.
- Server-side disconnects (`baboon`/`porpoise`) fire during/after Tower load
  (user confirmed these are unrelated server-side issues), giving only a short
  window to capture the Tower-white frame.

Cleanup: reverted the `0xcf060000` zero causation test (it was contaminating -
made orbit white). Kept the broad white-hunt uniform-upload diagnostic. The
same-format blit-destination reuse fix remains in the tree.

Next approach (white root cause): stop chasing uniform uploads (the white is not
one). Identify the fragment program that draws the white sky region directly -
false-color fragment outputs by shader identity (or test clamping final output to
isolate HDR over-exposure vs genuinely-white data) - then trace that shader's
inputs. Reaching the Tower reliably (flow robustness / disconnect window) needs to
be handled to iterate on this.

## 2026-06-22 - ROOT CAUSE: systematic render-target-as-texture (RTT) miss

Broadened the white-hunt to log ALL large direct CPU uploads that reach the
upload fallback (every one has already MISSED `fast_texture_search`), with a
local-memory flag. Result is the key finding of this whole investigation:

**Every large Tower upload-miss is in RSX local memory (`>=0xc0000000`)** - i.e.
they are render targets being direct-CPU-uploaded instead of sampled from their
GPU surfaces. Landscape (`RPCS3-whitehunt-v2.log`):
- `0xcf060000` Y16 512x312, uniform `0x78887888` (the innocent lighting constant).
- many `1280x720` ARGB8 (`0x85`) full-screen RTs, `uniform=0` (real WCB-written
  content, e.g. `word0=0xff060606` dark) - these are correct CPU readbacks.
- `1024x1024` ARGB8 with varied content (lightmaps/cubemaps), `uniform=0`.
- `642x642` and `465x267` ARGB8 **uniform `0x00ffffff` (white)** - stale/cleared
  render targets; literal white. Plus `256x256` small RTs.

So the Tower corruption is a **systematic RTT miss**: the deferred renderer's
color/lighting render targets in local memory fall through to direct CPU upload.
Where WCB wrote the buffer back, the CPU data is correct; where it did not, the
upload is stale/cleared (uniform white/garbage) -> the white blowout and flat
shading. This is the same bug class as `0x341bf000` (the ship range) but scene-wide.

Broadened-fix experiment (apply the GPU-section reuse to all local-memory
addresses, not just the two ship ranges):
- Build/run (`bt_*`, `rc_*` captures, `tower-white-rtt-miss-*.png`).
- Fix fired 149x (reused the RTs that DO have a cached blit/framebuffer section),
  but **259 local-memory misses remained** - those have no reusable GPU surface in
  the cache at sample time, so they still CPU-upload stale memory.
- Visual: Tower still washed-out/white (`rc_10.png`, `rc_22.png`). The minority
  reused was not enough; the dominant white persists.

Conclusion: the reuse path can only help RTs that still have a cached GPU section.
The 259 that miss have **no surface to reuse** - `fast_texture_search` (which does
check `m_rtts`) is not finding their render-target surface when the shader samples
it. The complete fix is therefore in the **RTT lifetime / surface-cache retention
layer** (keep these RT surfaces resident and findable for sampling) and/or **WCB
writeback completeness** (ensure every sampled color RT is written back to CPU so
the existing upload path is correct) - both deep changes to RPCS3's surface
management, not a targeted texture-cache patch.

Honest status: root cause is now firmly identified and evidenced (systematic RTT
miss; not the FP decompiler, not MoltenVK, not the uniform-upload of the two ship
ranges alone, not the `0xcf060000` constant). The scoped two-range blit-destination
reuse fix is a real, verified improvement ("noticeably better" Tower per user) and
is kept; broadening it does not solve the scene-wide white because most RTs have no
reusable surface. A complete visual fix needs the deeper RTT/WCB work above.

Verification friction to resolve before iterating on the deep fix: (1) the
deterministic flow intermittently fails at char-select `wait_image` steps; (2)
server-side `baboon`/`porpoise` disconnects (per user, unrelated server code) give
only a ~6s Tower-render window before dropping, so capturing the Tower needs rapid
(<=1.5s) screenshot loops timed ~+50-65s after launch.

Cleanup: reverted the local-memory broadening (kept scoped two-range fix); kept the
white-hunt v2 diagnostic (it found the RTT-miss root cause). Rebuilt to the scoped
baseline. Artifacts in `captures/rpcs3/graphics/20260622-rtt-miss-whitehunt/`.
