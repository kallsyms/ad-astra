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

## 2026-06-22 - Older server holds the Tower (disconnect regression isolated)

To get a stable Tower window for graphics verification (the `baboon`/`porpoise`
disconnects gave only ~6s), tested older server commits. The recent BAP work was
all committed today as `8b81beb "wip"` (+3221 lines on top of `684ff92`, Jun 17:
new container_claim / item_received / quest_progression / rahool_decryption /
selected_reference / tower_vendor handlers + server.go +590 / store.go +227).
Fixtures unchanged between the commits.

Built older servers in isolated `git worktree`s (preserving the main tree) and ran
them against the same fixtures (`/tmp/d1-v2-server-<hash>`, run from repo root for
relative fixture paths, fresh DB each time):
- `684ff92` (Jun 17, "Revert WIP v2 destination research"): still `baboon`'d.
- `292780e` (Jun 14, "character creation"): **holds the Tower** - alive 2+ min, no
  `baboon`/`porpoise`, 670+ world/activity server lines, the whole 60s rapid-capture
  window stayed in the Tower (`o2_*.png`, `o2_live*.png`).

So the disconnect regression is in the recent BAP handling (`8b81beb`, possibly the
`684ff92..8b81beb` range narrowing to between Jun 14 and now). `292780e` gives a
**stable Tower verification platform**, which unblocks iterating on the graphics
fix (no more 6s window).

Important nuance: with `292780e` the Tower **holds but appears stuck on the
white-corrupt loading screen** (streaming bar at "2"), not completing into the
plaza; the current `8b81beb` server briefly reached the plaza-with-buildings before
`baboon`. The white corruption itself is identical (client-side RTT miss, unchanged
by server version, as expected). Net: use an older server for a stable repro;
the graphics bug remains the RTT/WCB issue to fix on the RPCS3 side.

Worktrees `/tmp/d1-old` (684ff92), `/tmp/d1-old2` (292780e) left in place for
continued use; remove with `git worktree remove` when done. The 292780e server is
the current running server for graphics iteration.

## 2026-06-22 - RTT probe: the missed render targets are MISSING from m_rtts

With the stable Tower (292780e server) for reliable verification, instrumented the
upload-miss path to answer WHY the Tower's render targets fall through to CPU
upload. At each large local-memory (`>=0xc0000000`) upload-miss, probed the surface
store: `m_rtts.get_surface_at(addr)` (exists?) and `m_rtts.address_is_bound(addr)`.

Decisive result: **261/261 local-memory upload-misses logged `rtt_exists=0
rtt_bound=0`** - the surface store has NO render-target surface at these addresses
when the shader samples them. They are not rejected by the lookup criteria
(format/pitch/dirty); they are genuinely **absent** from RPCS3's RT tracking.

Full root-cause chain (now complete):
1. Tower has large fully-white regions + flat-shaded geometry.
2. Caused by stale/uniform texture data sampled by valid shaders.
3. Stale because the textures are direct-CPU-uploaded from RSX local memory.
4. CPU-uploaded because `fast_texture_search` misses them.
5. Misses because **the render-target surface is not in `m_rtts`** at sample time
   (`rtt_exists=0`), so there is nothing to sample-from-surface AND WCB never
   writes the GPU content back to that CPU memory (untracked surfaces are not
   written), leaving it stale/uniform -> white blowout.

A green-paint localize test (paint the stale uniform local-mem RT uploads green)
confirmed these uploads feed the rendering: it tinted the loading screen green and
blew the orbit ship white (green x saturating lighting = white), i.e. these RTs
feed an additive/HDR lighting path that saturates any value to white - consistent
with the white blowout. (Reverted; too broad/invasive and destabilized the run.)

Implication for the fix: the targeted texture-cache reuse path CANNOT fix this -
there is no surface to reuse. The fix is in RPCS3's **render-target tracking /
lifetime** (why are these local-memory RTs never registered/retained in `m_rtts`
when the game renders to them?) and/or **WCB writeback completeness** for these
buffers. The decisive next question is whether these addresses are EVER bound as
render targets by RPCS3 (rendered-elsewhere / address-aliasing vs rendered-then-
recycled vs never-rendered-as-RT) - that requires instrumenting the RSX
framebuffer/RT setup (VKGSRender / surface_store bind), a different subsystem than
the texture cache.

State: kept the white-hunt v2 + RTT-probe diagnostics. The scoped two-range
blit-destination reuse fix remains. RPCS3 + 292780e server running on the stable
(white-corrupt) Tower for continued iteration.

## 2026-06-22 - RTT-miss confirmed (has_surface=0); uniform inputs are not the differentiator

Using the stable 292780e Tower repro, ran two diagnostics:

1. **rtt-miss diag** (query `m_rtts` directly at the CPU-upload fallback for large
   local-memory textures): **261 hits, ALL `has_surface=0 bound=0`.** So the Tower's
   render-target surfaces are **not in `m_rtts` at sample time** - not "present but
   rejected". Either they were evicted, or these local-memory addresses are plain
   textures (not tracked RTs). The CPU-upload path is therefore the only source;
   where WCB wrote real content it is correct, where it did not the memory is stale.
   This rules out the "relax the surface-cache rejection" class of fix - there is no
   surface to accept.

2. **green-paint test** (overwrite every uniform local-memory upload with green):
   it blew out the **orbit ship** - a normally-*clean* scene - to white, exactly
   like the earlier `0xcf060000` zero test. So the uniform local-memory textures are
   **load-bearing lighting inputs used in orbit AND Tower with the same correct
   values**; they are **not** the Tower-white differentiator. The white-hunt's
   uniform candidates (incl. `0xcf060000`, the `0x00ffffff` whites) are red herrings.

Net: the Tower white is a **Tower-specific, non-uniform** rendering difference that
uniform-upload hunting cannot isolate. The most likely remaining lead is the
classic signature of the corruption itself - **white sky + flat dark geometry** -
which is what a **wrong/inverted depth buffer** produces in a deferred renderer
(geometry reads as far -> unlit -> dark; sky reads as near -> fully lit -> white).
The ship depth (`0x341bf000`) was the X32 range I fixed; the Tower's depth/lighting
path is the next thing to instrument.

Session summary (where this leaves the goal):
- Root-cause CLASS firmly established and evidenced: systematic RTT miss - Tower
  render targets are CPU-uploaded (surfaces absent from `m_rtts`), and the white is
  where that CPU memory is stale/wrong. Ruled out: FP decompiler, MoltenVK
  (reproduces on NVIDIA), the uniform-upload constants.
- Verified PARTIAL fix kept in tree: scoped blit-destination reuse for the two ship
  ranges ("noticeably better" Tower per user). Broadening to all local-mem RTs does
  not help (259/408 have no surface to reuse).
- Enabler found: the **292780e server holds the Tower stably** (no baboon), so
  graphics iteration is no longer limited to a ~6s window. Disconnect regression is
  in the recent BAP commit `8b81beb`.
- Remaining: the white blowout is unsolved. Next concrete lead is the Tower
  depth/lighting inversion (white-sky/dark-geometry signature). A complete fix is a
  deep RPCS3 surface-lifetime + depth/lighting emulation problem, not a targeted
  texture-cache patch.

Cleanup: reverted the green-paint test; kept the rtt-miss + white-hunt diagnostics.
Rebuilt clean.

## 2026-06-22 - RT-bind comparison: the white is TWO problems

Instrumented `surface_store::prepare_render_target` to log every local-memory color
RT address/size RPCS3 binds, and compared with the white-hunt upload-miss sample
sizes (stable 292780e-server Tower; `RPCS3-rtbind.log`):

RT BIND sizes (RPCS3 DID set these up as render targets): 1024x624, 1280x720,
512x312, 256x156, 128x78, 32x32, 324x72, ...
MISSED sample sizes (sampled but fell through to stale CPU upload): 1280x720,
642x642, 1024x1024, 465x267, 512x312(=0xcf060000 constant).

Cross-reference:
- **1280x720**: present in BOTH -> these full-screen color RTs ARE rendered, then
  are **gone from `m_rtts` when sampled** = rendered-then-evicted/recycled (the
  surface-cache `is_overallocated`/`spill_unused_memory`/`trim` memory-pressure
  path in `VKGSRender.cpp:1078-1088`). Their CPU data was non-uniform (`0xff060606`),
  i.e. WCB-written, so these are less likely the white source.
- **642x642 (the uniform `0x00ffffff` whites), 1024x1024, 465x267**: **NOT in the
  RT binds at all** -> RPCS3 never treats these as render targets. The game writes
  them via a non-RT path (DMA / SPU / texture-stream / unrecognized FBO), which
  RPCS3 does not capture, so their CPU memory stays stale/cleared (uniform white)
  and gets uploaded -> the white blowout.

So the Tower white is not one bug but at least two, in different RPCS3 subsystems:
1. surface-cache eviction of full-screen color RTs under memory pressure
   (retention/budget), and
2. buffers the game produces that RPCS3 never recognizes as render targets at all
   (the uniform-white 642x642 etc.) - the dominant white source.

Both are deep RPCS3 surface/memory-management issues, in the RSX framebuffer/RT
detection and surface-cache layers - not fixable from the texture-cache reuse path
(there is no surface to reuse: `rtt_exists=0` for all). The scoped two-range
blit-destination reuse fix remains the one verified improvement; the scene-wide
white needs the RT-recognition + eviction work above.

Asset for future work: an older server (`292780e`, `/tmp/d1-v2-server-292780e`)
gives a stable Tower (no early `baboon`) for reliable graphics iteration. All
diagnostics (white-hunt v2, RTT probe, RT-bind) are kept in the tree.

## 2026-06-22 - Depth read/write config test (not the fix)

Tested the white-sky/dark-geometry = wrong-depth hypothesis directly by enabling
`Read Depth Buffer` + `Write Depth Buffer` (config only, no rebuild) on the stable
292780e Tower. The prior agent saw depth r/w regress on the fly-in (dark/sub-1 FPS),
but on the stable Tower world it runs fine (~22-37 FPS, scene interactive with an
"Approach" prompt). Result: it **changes** the rendering (more scattered geometry
visible) but does **not** fix the white - a large white block + white top persist
(`depth_live1.png`, `depth_live2.png`); an earlier +45s capture (`depth_tower.png`)
looked less-white only due to camera angle. Reverted the config (depth r/w back to
false). Depth sync is not the answer.

Net after exhausting targeted leads: the Tower white is a multi-source RPCS3
surface-tracking problem (evicted full-screen RTs + buffers never recognized as
RTs, esp. the uniform-white 642x642) - a deep RSX/surface-cache fix, not a
texture-cache or config change. Verified improvement remains the scoped two-range
blit-destination reuse fix. Stable repro (292780e server) available for the deeper
RSX-draw/transfer instrumentation that would be the actual next step.

## 2026-06-22 - BREAKTHROUGH: depth read/write fixes most of the Tower white

The white-sky / dark-flat-geometry signature pointed at depth. The current config
had `Read Depth Buffer: false` / `Write Depth Buffer: false` (the prior 06-13/06-20
work had *disabled* depth r/w because it regressed the orbit/fly-in). Re-enabled
both on the stable 292780e Tower repro and re-ran the deterministic launch flow.

Result (`captures/rpcs3/graphics/20260622-depth-rw-tower-improvement/`):
- **The Tower white-blowout is mostly gone.** Without depth r/w the Tower was a
  near-total white blowout / washed-out plaza
  (`tower-NO-depthrw-*.png`). With depth r/w it renders as a recognizable,
  **interactive** Tower plaza: UI markers, an "Approach" prompt, structures and
  colored objects visible, depth-correct shading
  (`tower-depthrw-plaza-best.png`, `tower-depthrw-approach-prompt.png`).
- **No performance regression here**: ~37-39 FPS (the prior agent's "sub-1 FPS,
  nearly black" depth-r/w result did not reproduce - likely it was the fly-in on an
  unstable repro, or interacts with the other fixes now in the tree). RPCS3.log
  confirms it actually ran with `Read/Write Depth Buffer: true`.
- This is almost certainly the "better place" the user recalled - depth r/w had
  been on at some earlier point and was disabled for the fly-in.

Caveats / remaining:
- **Residual white** persists in part of the plaza: the top sky band plus a
  defined rectangular region (a specific surface/RT), not the whole scene. So depth
  r/w fixes the dominant blowout but not 100%.
- The **fly-in** is unchanged (still rainbow ship + black band, `038-screenshot.png`)
  - depth r/w neither fixes nor obviously regresses it here. The earlier reason for
  disabling depth r/w was the fly-in/orbit; worth re-checking that orbit still looks
  OK with it on (the orbit ship rendered fine in this run's lead-in).
- Confound to keep in mind: this run also reached the *plaza* whereas some earlier
  runs were stuck on the white *loading* screen; but earlier plaza frames WITHOUT
  depth r/w (`tower-NO-depthrw-plaza-washedout.png`) were clearly more washed-white
  than this, so depth r/w is the real differentiator.

Config note: booting Destiny by direct ELF path uses `config_mode=custom config`
with empty path -> falls back to the **global** `config.yml`. RPCS3 rewrites
`config.yml` (normalizes/saves) during/after a run, so the depth-r/w setting must
be re-asserted and verified via RPCS3.log (`Read/Write Depth Buffer: true`) rather
than trusting the on-disk file. Current state: depth r/w re-enabled in the global
config.

Net for the goal: the dominant Tower corruption (white blowout) is largely fixed by
enabling depth read/write. Remaining work is the residual white region(s) and the
separate fly-in ship corruption. Keeping: depth r/w ON + the scoped blit-destination
reuse fix + the 292780e (stable) server.

## 2026-06-22 - Depth config combination + white-sky candidates ruled out

Following the depth-r/w breakthrough, tested more depth/precision config (no
rebuild) on the stable 292780e Tower, and tried to localize the remaining white.

Config findings (current kept state: WCB+RCB + Read/Write Depth Buffer +
**Force High Precision Z buffer**, Strict Rendering Mode OFF):
- `Force High Precision Z buffer: true` - kept (targets z-fighting = depth
  precision; runs fine ~35 FPS). Hard to confirm z-fighting fix in static frames.
- `Strict Rendering Mode: true` - inconclusive (the run `baboon`'d before a clear
  plaza frame); reverted as unverified.
- The Tower with depth r/w + hi-Z renders as a recognizable, interactive plaza
  (markers, "Approach") with much-reduced white vs the original full blowout, but a
  **residual white sky/blowout + fog** persists, most prominent during load-in.

White-sky localization (targeted paint of ONLY uniform-white local-memory buffers
`(word & 0xffffff)==0xffffff`, i.e. the 642x642 `0x00ffffff` candidates): paint
fired 5x but the **white sky stayed white, not green**. So those uniform-white
buffers are NOT the white-sky source either. Combined with the RT-bind data
(those 642x642 buffers are never RTs and not blit dests), the white sky is NOT a
uniform local-memory buffer.

The white sky has **blocky edges that follow the geometry silhouette**, which is
characteristic of a low-resolution atmosphere/sky pass compositing over the scene
and blowing out - most likely because the **depth texture** that pass samples (the
depth-surface -> sampleable-texture conversion) is wrong, the same deep path as the
ship range but for the Tower's depth. That single cause would explain BOTH the
white sky and the excessive fog (depth-based atmospheric scattering reading
all-far depth -> max scatter/blowout).

Candidates now RULED OUT for the residual white: FP decompiler, MoltenVK
(reproduces on NVIDIA), uniform-upload buffers (painted - not it), texture-cache
RTT reuse (surfaces absent from m_rtts, nothing to reuse), depth precision alone.

Net: depth read/write + high-precision Z is a real, kept improvement (the dominant
white blowout is much reduced and the Tower is recognizable/interactive). The
residual white sky + fog is the leading remaining target and points at the
atmosphere/sky pass and its depth-texture input - a deep RSX investigation
(instrument the fullscreen sky/fog draws and the Tower depth->sampleable
conversion), not a config or texture-cache change. Worth pairing with an
upstream-RPCS3 regression check given the user reports it rendered correctly years
ago.

## 2026-06-22 - Tower depth surfaces are tracked; fog points at depth-texture encoding

Instrumented the depth-stencil bind (`surface_store::prepare_render_target`) to
capture the Tower's depth surfaces, and cross-referenced with the upload-misses.

Depth binds (stable 292780e Tower, depth r/w + hi-Z on):
- **`0xcf400000` depth_fmt=0x4 (Z24S8) 1024x624** - the main scene depth (460
  binds). This is the SAME surface the ship range was blit-copied from.
- `0xcf680000` depth_fmt=0x1 (Z16) at 704x704 / 960x960 / 1024x1024 - shadow maps.
- `0xcf330000` depth_fmt=0x4 (Z24S8) 256x156 - a small depth.

Key: **none of these depth addresses appear in the white-hunt upload-misses** -
i.e. the depth surfaces ARE tracked in `m_rtts` and are NOT being CPU-uploaded as
stale memory. So the fog is NOT caused by a missing depth surface (unlike the color
RTs). That leaves two suspects for the fog/white:
1. The depth VALUES are wrong (depth test writing wrong depth) - less likely since
   geometry shades plausibly with depth r/w.
2. The **depth-surface -> sampleable-texture encoding** when the fog/atmosphere
   samples `0xcf400000`. On MoltenVK a Z24S8 surface is backed by D32_SFLOAT_S8
   (32-bit float); when Destiny samples the depth expecting 24-bit-packed depth
   (e.g. read as ARGB8 to reconstruct linear depth), the float bytes != the 24-bit
   packed bytes -> wrong reconstructed distance -> excessive fog + white sky. This
   is the same float-vs-24-bit depth-encoding issue the ship range
   (0x341bf000 X32/ARGB8 of the same depth) ran into.

Precise remaining target: instrument what FORMAT the fog/atmosphere requests
`0xcf400000` as (X32 float vs ARGB8/packed vs a depth texture) via the
render-target-to-texture path, then correct RPCS3's depth->sampleable encoding for
that case so the reconstructed depth matches PS3's 24-bit. This is a deep
RSX/MoltenVK depth-conversion fix, the genuine root of the residual fog/white.

Housekeeping: the host disk hit ENOSPC mid-run (build artifacts + ~30MB RPCS3 logs
x many runs + 332MB of diagnostic screenshots + git worktrees). Cleaned my own
throwaway screenshots, preserved big RPCS3.log copies, and regenerable shader-cache
backups to recover headroom (left the 17GB `destination-unlock/` prior-session dir
and the server worktrees intact). RPCS3 survived the ENOSPC.

Current kept state: config = WCB+RCB + Read/Write Depth Buffer + Force High
Precision Z (the verified Tower improvement); the scoped blit-dst reuse fix; all
diagnostics. Server: 292780e (stable Tower).

## 2026-06-22 - Depth-as-color reconstruction PROVEN CORRECT (depth hypothesis disproved)

Committed to the depth path and instrumented the full depth-sampling chain. The
result rules the depth hypothesis OUT with direct evidence:

1. The fog/atmosphere samples the main depth `0xcf400000` as **A8R8G8B8 (0x85)** -
   a color format - i.e. it reads the depth's packed bytes (the `compat-depth-fmt`
   redirect path, `force_convert=0`). [D1 depth/color mismatch diag, 43 fires]
2. RPCS3's redirect sets the reconstruction correctly: the surface is
   **`z24s8_float`** (surface depth_fmt enum 0x4), its `format_class` is
   **0x10 = RSX_FORMAT_CLASS_DEPTH24_FLOAT_X8_PACK32**, so `float_en=1` and the
   `DEPTH_FLOAT` texture-control bit IS set. [D1 redirect-depth diag: `fmt_class=0x10
   float_en=1`, 156 fires]
3. `z24s8_float` maps (VKFormats.cpp) to **VK_FORMAT_D32_SFLOAT_S8_UINT** on
   MoltenVK - a true 32-bit float - so the GLSL reconstruction
   (`RSXFragmentTextureDepthConversion.glsl` `decode_depth24`, float branch:
   `_get_bits(floatBitsToUint(depth_value), 7, 24)` = e8m16 ~ FP24) is the CORRECT
   path for that surface.

So the depth-surface->color reconstruction the fog relies on is properly
configured and mathematically appropriate. The residual fog/white is NOT a
depth-encoding/reconstruction bug. (The ship copy `0x341bf000` is a separate X32
float path, tex_base_fmt=0x9c.)

Visual reassessment (fresh capture `depthok_now.png`): the artifact is not soft
distance fog - it's a **hard, blocky stepped boundary** between a blown-out WHITE
upper region and correctly-rendered blue lower geometry. Resolution Scale is 100
and there's no MSAA mismatch, so the blockiness is a **low-resolution buffer in
Destiny's own pipeline** (atmosphere/SSAO - note the downsampled depth `0xcf330000`
Z24S8 256x156 that is bound as a low-res depth target) being upscaled, with the
upper/sky tiles blowing out white. This is a deferred-lighting/atmosphere-resolve
problem, a separate area from the (now-cleared) depth-sampling path.

Net: depth path is exonerated by evidence. The kept win (depth r/w + hi-Z) stands.
Next area is the low-res atmosphere/lighting resolve buffer (why its upper tiles
blow out), not depth.

## 2026-06-22 - ROOT MECHANISM FOUND: shader NaN/Inf blows out FP16 HDR buffers

Confirmed the Tower render-target layout by logging color formats in
`prepare_render_target`:
- 1280x720 / 1024x624 **color_fmt=0x8 (A8R8G8B8, LDR)** - scene + final output.
- 256x156, 512x312, 1024x624 **color_fmt=0xb (F_W16Z16Y16X16 = FP16 HDR)** - the
  HDR scene + low-res atmosphere/bloom buffers (addresses 0xcf1f0000, 0xcf2e0000,
  0xcf1a0000, etc., all tracked RTs, not stale uploads).

Visual is a hard blocky white boundary where the low-res FP16 atmosphere buffer is
point-upscaled and the sky/far tiles blow out. The decisive test: added a NaN/Inf
sanitize to the fragment-output ROP epilogue (`RSXROPEpilogue.glsl`, before commit:
`col = mix(col, 0, isnan(col)); col = mix(col, 0, isinf(col))` for col0..3),
rebuilt, cleared the shader cache so shaders regenerate.

Result (`captures/rpcs3/graphics/20260622-nan-guard-hdr-blowout/`): with the guard
on, the previously **pure-white upper region now shows the actual Tower structures**
(buildings/banners) instead of a total blowout
(`tower-NANGUARD-structures-visible.png` vs `tower-NOguard-white-blowout.png`). So
the white blowout is substantially caused by **NaN/Inf values produced by the
atmosphere/tonemap fragment shaders**, written huge to the FP16 HDR buffers. This
also finally explains why depth was exonerated: the depth is fine; a shader op is
generating NaN/Inf.

Caveats:
- The A/B is not perfectly camera-matched (runs baboon back to orbit frequently;
  the 292780e server holds the Tower only briefly some runs). The structures-vs-
  pure-white difference is consistent across the guarded frames though.
- The NaN guard is a *partial/pragmatic* fix: it replaces NaN/Inf with 0, which
  reveals the geometry but makes those atmosphere pixels black rather than the
  correct sky colour. Residual haze remains.
- The proper fix is to find the specific FP op generating NaN/Inf in the
  atmosphere/tonemap ucode (candidates: RSQ/DIV/LG2 of 0, normalize(0),
  uninitialized register) and correct the FP decompiler so the value is right,
  not just sanitized. That is the next concrete target.

Kept state: depth r/w + Force High Precision Z (config) + scoped blit-dst reuse +
the NaN/Inf output guard + diagnostics. Server 292780e.

## 2026-06-23 - EXACT ROOT CAUSE: unguarded GLSL rcp/rsq/div/log2 -> Inf/NaN

Traced the FP16-HDR blowout to its source in the fragment-program decompiler.
RPCS3's builtin math macros (`FragmentProgramDecompiler.cpp` ~line 967) are RAW:
`#define _builtin_rcp(x) (1. / x)`, `_builtin_rsq(x) (1./_builtin_sqrt(x))`,
`_builtin_div(x, y) (x / y)`, `_builtin_log2 log2`. On degenerate inputs (1/0,
1/sqrt(0), x/0, log2(0)) these emit IEEE **Inf/NaN**. RPCS3 already guards
`_builtin_normalize` and `_builtin_sqrt` against NaN (with the comment "Workaround
for some games that generate NaNs") but NOT rcp/rsq/div/log2. Destiny's Tower
atmosphere/tonemap shaders hit these, writing Inf/NaN into the FP16 HDR buffers ->
blown-out white sky. This is why depth was a red herring.

Proof (decisive A/B):
- Source-level guard (wrap the four ops with a NaN/Inf->0 sanitizer): the white
  blowout **completely disappeared** and the full circular Tower plaza rendered
  (`sgw_13/sgw_19`). CONFIRMS the ops are the white source. BUT zeroing the ops at
  the source also zeroes intermediate values the lighting/material shaders rely on
  (they expect Inf then self-clamp via min()), so colours became magenta/green
  garbage. Reverted.
- Output-level guard (sanitize NaN/Inf only at the final ROP fragment output,
  `RSXROPEpilogue.glsl`): correct colours AND reduced white blowout (structures
  visible where it was pure white). This is the SAFE, kept fix - it lets shaders
  self-clamp normally and only kills the Inf/NaN that actually reaches the
  framebuffer.

Why no single source-constant is a clean complete fix: zero kills the white but
breaks self-clamping shaders; clamping to a large finite (e.g. FP16 max 65504)
preserves colours but 65504 still reads white for shaders that output the op
result directly. The correct value is the RSX FP saturation behaviour per op,
which is the remaining (deep) work. The output guard is the best general fix
without per-op RSX-accurate saturation.

Kept fix stack (the Tower is now recognisable/interactive, white much reduced,
colours correct): depth r/w + Force High Precision Z (config) + NaN/Inf output
guard (RSXROPEpilogue.glsl) + scoped blit-dst reuse. Diagnostics retained. Root
cause for any future complete fix: implement RSX-accurate saturation for
`_builtin_rcp/_builtin_rsq/_builtin_div/_builtin_log2` in
FragmentProgramDecompiler.cpp (guard like normalize/sqrt already are, but with the
correct finite saturation value, not 0).

## 2026-06-23 - Haze fully diagnosed; global FP-builtin fix proven impossible

The user reported the residual haze is "basically unusable". Ran an exhaustive set
of experiments on the FP math builtins (FragmentProgramDecompiler.cpp). Findings,
all with cleared shader cache + the stable 292780e Tower:

- The haze comes from the SAME unguarded `_builtin_div(x,y) = x/y`: a divide-by-zero
  in the atmosphere/lighting fragment shaders -> Inf -> blown into a finite-wrong
  haze (escaping the output NaN/Inf guard). Global `div-by-zero -> 0` (tested three
  type-safe ways incl. `clamp(x,0,0)` which is Inf-safe) makes the **haze vanish and
  the full circular Tower plaza render sharp** - but turns the whole plaza
  **magenta/green** because the Tower LIGHTING shaders rely on `div-by-zero -> Inf`
  (they feed it through min()/self-clamps). Persistent across 100s+, not async
  placeholders.
- So the identical `div` op needs OPPOSITE degenerate behaviour: Inf for lighting,
  bounded for the atmosphere. No global builtin change can satisfy both.
- Magnitude clamp (`clamp(x/y,-C,C)`): C=32 removed haze but **clipped legit
  highlights** (white streaks on the orbit ship) - legit large values and the
  degenerate Inf overlap in magnitude, so clamping can't separate them either.
- Per-shader split tried: guard `div` ONLY in shaders that sample depth-as-colour
  (`redirected_sampler_mask`). Result: colours correct (lighting NOT in those
  shaders) but **haze unchanged** (haze div is NOT in those shaders either). So the
  haze div and the breakable lighting div are BOTH in non-redirected shaders,
  intertwined -> the redirect mask is the wrong separating axis.
- `rcp`/`rsq`/`log2` guards were ruled out as the haze source (div-only reproduces
  it) and reverted.

Conclusion: the true root is that the atmosphere division's DENOMINATOR is exactly
0 in RPCS3 where it is non-zero on real RSX (so RSX never hits the Inf). Because the
effect is pervasive across the whole plaza, the 0 denominator is most likely a
shared term - a shader CONSTANT/uniform that is 0 in RPCS3 (wrong upload or reg
init) or a value that underflows to 0 - rather than per-pixel. The complete fix is
to instrument that specific division's inputs (identify the atmosphere FP, log its
div denominators), find why the denominator is 0, and fix THAT upstream - not the
div op. That is the precise, still-open next step.

Tree reverted to the safe state: NaN/Inf output guard (RSXROPEpilogue.glsl) +
depth r/w + Force High Precision Z + scoped blit-dst reuse. This keeps correct
colours and reduced white blowout but the haze remains (the user's blocker).

## 2026-06-23 - Draw-level DIV shader localization

Resumed from the prior haze notes and verified the current tree before changing
behavior. Current RPCS3 source still has raw `_builtin_div(x, y) (x / y)`;
global FP-builtin source guards are reverted. The broad decompiler decoding
changes and the final ROP NaN/Inf output guard remain in the local tree, along
with the scoped blit-dst reuse fix and diagnostics. Global config confirmed:
Write/Read Color Buffers on, Write/Read Depth Buffer on, Force High Precision Z
on, Strict Rendering Mode off.

Baseline run:
- Artifact: `.d1/runlogs/graphics-tower-20260623-current-safe-stack-baseline/`
- Server: `/tmp/d1-v2-server-292780e`, fresh DB, `-seed tower-solo-gold`.
- `select_titan_launch_tower.yml` was interrupted after it had already launched
  and saved the 5s frame; `wait_tower_post_launch.yml` completed but produced a
  `baboon` overlay before a Plaza frame. Use this only as config/log validation,
  not as a Tower visual verdict.

Added an observational `VKDraw.cpp` diagnostic:
- Helper parses current fragment ucode with the same `OPDEST::from_be32` +
  `fragment_program_utils::is_any_src_constant` pattern used by the program
  cache.
- Logs unique fragment programs containing `DIV`/`DIVSQ` when they draw into
  candidate Tower local render targets: 1280x720, 1024x624, 512x312, or 256x156
  A8R8G8B8/FP16 surfaces in the `0xcf000000..0xd0000000` range.
- Log marker: `D1 fp div draw diag`.
- Rebuilt successfully with the usual FAudio alignment warning.

Diagnostic run:
- Artifact: `.d1/runlogs/graphics-tower-20260623-fp-div-draw-diag/`
- Saved runtime log: `.d1/runlogs/graphics-tower-20260623-fp-div-draw-diag/RPCS3.log`
- `select_titan_launch_tower.yml` completed cleanly.
- `034-screenshot.png`: clean orbit ship over Earth.
- `036-screenshot.png`: clean Earth transition.
- `038-screenshot.png`: fly-in corruption still present: large black plane/band,
  ship mostly swallowed by it.
- `wait_tower_post_launch.yml` completed, but frames showed black/reconnect then
  black loading; no usable Plaza frame. Server logs showed repeated selected-account
  requests with no captured response and activity sessions closing, so this run
  is not a live Tower/haze verdict.

New localization:
- `D1 fp div draw diag` fired 18 unique draw keys.
- Every logged DIV/DIVSQ draw was to a 256x156 Tower-local render target.
- Most were FP16 HDR (`rt0_fmt=0xb`, `w16z16y16x16`); one was A8R8G8B8
  (`rt0_fmt=0x8`).
- No logged DIV/DIVSQ shader hit the 1024x624 main scene target in this run.
- The important launch/fly-in cluster at runtime `0:04:37` was on
  `0xcf1a0000`/`0xcf100000`, both FP16 256x156 with depth format `0x82`:
  - `fp_hash=0x523b2a97db82d4a8`, `fp_off=0xdc614c0`, `div=6`, `divsq=1`,
    `first_div_pc=25`, `fp_texmask=0x403`, `vertex_count=36`.
  - `fp_hash=0xb18ecce46d49b59a`, `fp_off=0xdc50d00`, `div=1`, `divsq=0`,
    `first_div_pc=54`, `fp_texmask=0x7403`, `vertex_count=168`.
  - `fp_hash=0x8f179caebec1d791`, `fp_off=0xdc52200`, `div=1`, `divsq=0`,
    `first_div_pc=16`, `fp_texmask=0x407`, `vertex_count=54`.
  - `fp_hash=0xa9c12d48453c997a`, `fp_off=0xdd37fc0`, `div=6`, `divsq=4`,
    `first_div_pc=25`, `fp_texmask=0xc01`, `vertex_count=36`.
  - `fp_hash=0x7583be6b575f6f8f`, `fp_off=0xdd38ac0`, `div=1`, `divsq=0`,
    `first_div_pc=49`, `fp_texmask=0x7403`, `vertex_count=114`.
  - `fp_hash=0xbcfda889bc4a87aa`, `fp_off=0xdda3f80`, `div=6`, `divsq=1`,
    `first_div_pc=35`, `fp_texmask=0x401`, `vertex_count=36`.
  - `fp_hash=0xe255f80d70197862`, `fp_off=0xdda5c80`, `div=1`, `divsq=0`,
    `first_div_pc=24`, `fp_texmask=0x7407`, `vertex_count=84`.
- Raw shader cache filenames match the diagnostic hashes directly under
  `~/Library/Caches/rpcs3/cache/NPUB31202/ppu-4Y5Em7upo8Kqe9JUjJ05w99FsNF0-EBOOT.1.24.signon8443.signedmanifest.elf/shaders_cache/raw/`.
  Example: `523B2A97DB82D4A8.fp` has the same ucode hash.

Interpretation:
- This narrows the open haze/fog investigation from "some non-redirected
  shader DIV" to a small set of non-redirected DIV/DIVSQ fragment programs
  writing low-resolution 256x156 FP16 HDR buffers, especially the `0xcf1a0000`
  and `0xcf100000` launch/Tower-local passes.
- Because this run did not hold a live Plaza frame, do not claim the exact haze
  shader is identified yet. The next useful step is to enable targeted shader
  source dumps (`g_cfg.video.log_programs` path or a temporary decompiler dump)
  for these hashes, then test per-hash DIV denominator instrumentation/guarding
  on a run that reaches Plaza.

## 2026-06-23 - DIV source dumps and targeted guard follow-up

Continued from the draw-level DIV localization. Added a temporary Vulkan fragment
shader dump helper in `VKFragmentProgram.cpp` that writes `.fp`, `.glsl`, and a
small metadata `.txt` sidecar for selected fragment ucode hashes under
`~/Library/Caches/rpcs3/shaderlog/d1-fragment-div/`.

Low-resolution candidate follow-up:
- Dumped the 256x156 candidate shaders identified in the previous entry.
- Decoded the obvious constant denominators in `0x523b2a97db82d4a8`,
  `0xa9c12d48453c997a`, and `0xbcfda889bc4a87aa`; the relevant constants decode
  to finite values around `6.66664839`, not zero.
- Guarding those three hashes, then guarding all 15 low-resolution DIV candidates,
  did not improve the Tower haze. These are no longer the best lead for the
  plaza-wide fog.

Expanded diagnostic:
- Broadened the draw diagnostic to log DIV/DIVSQ shaders outside the original
  low-resolution target filter (`D1 fp div outside diag`).
- A Tower launch produced 293 outside samples vs 16 old-filter samples, with 256
  unique hashes. The previous 256x156-only filter was too narrow.
- A 12-hash early-scene/non-redirected guard set compiled but did not solve the
  orbit corruption, and the Tower runs around that test hit `baboon`/`weasel`.
  That guard was removed before moving on.

Expanded dump run:
- Artifact: `.d1/runlogs/graphics-tower-20260623-expanded-div-dumps-orbit/`
- Clean `select_titan_orbit.yml` run produced 41 GLSL dumps.
- Important dump observations:
  - `0xa8c1594860c3ad64` contains
    `r1.y = _builtin_div(r1.zzzz, _fetch_constant(4).xxxx.x).y;`; with the
    fragment constant byte-lane layout, `const4` decodes as all zero. This is a
    concrete divide-by-zero in a 2D/UI-ish screen-space shader.
  - `0x21f3d8a3f3e4553a` is a full-screen 1280x720/no-texture shader with many
    direct `DIV`s inside `precision_clamp(_builtin_div(...), 0., 1.)` patterns.
    A raw `Inf` here can clamp to a finite wrong value, so the final ROP NaN/Inf
    guard cannot catch it.
  - Several 1024x624 scene/material shaders (`0x9a104...`, `0xed0f...`,
    `0x351353...`, `0x19202...`) also contain direct DIVs, but these are the kind
    global guarding breaks into magenta/green lighting, so they are not safe broad
    guard targets.

Targeted two-hash guard:
- Added a temporary source-level `_builtin_div` guard only for
  `0x21f3d8a3f3e4553a` and `0xa8c1594860c3ad64`, leaving all other shaders raw.
- Artifact: `.d1/runlogs/graphics-tower-20260623-guard-screenspace-div-orbit/`
- Result: **orbit ship corruption is fixed**. The ship no longer has the
  white/magenta/green blowout or horizontal streaking seen with the raw shader
  path. Verified guarded macros in dumped GLSL for both hashes.
- Tower verdict: **negative for haze**. After manually opening Set Destination and
  launching Tower, `wait_tower_post_launch_after_real_launch/006-screenshot.png`
  reached the Tower but still showed the heavy blue/gray fog/haze. So the two
  hashes are a real orbit/fly-in lead, not the complete Tower haze fix.

Follow-up fullscreen guard attempt:
- Extended the temporary guard to include the simple fullscreen alpha-normalize
  passes `0xbd1f89fe333d205` and `0x9c293da6b59f2dd3`, and added
  `0x9dde82a2048b9f6` to the dump allowlist after it appeared in the Tower DIV
  log.
- Rebuilt successfully and reran with a cleared Vulkan pipeline cache.
- The four guarded hashes compiled (`21f3`, `a8c159`, `bd1f`, `9c293` dumped with
  guarded `_builtin_div`). No shader compile failure was found in the saved runtime
  log.
- Tower verdict: inconclusive. The cold run `baboon`'d, and two warm relaunch
  attempts from orbit/panel ended in `baboon`/`weasel` before a usable Tower frame.
  Do not claim the `bd1f`/`9c293` guard improves or worsens the plaza haze yet.
- Additional fresh-server/warm-cache retry:
  `.d1/runlogs/graphics-tower-20260623-guard-fullscreen-div-tower-warmfresh/`.
  The full `select_titan_launch_tower.yml` path reached Launch and left the panel,
  but then `baboon`'d before a Tower frame. Saved
  `RPCS3-after-baboon.log`. This reinforces that the four-hash guard remains
  unverified for Tower, not proven bad.

Current local source state:
- `VKFragmentProgram.cpp` still contains temporary diagnostics, the dump allowlist,
  and the four-hash source-level guard (`21f3`, `a8c159`, `bd1f`, `9c293`).
- `VKDraw.cpp` still contains the DIV draw/outside diagnostics.
- The safest evidenced behavioral change from this pass is only the two-hash
  orbit fix; the extra fullscreen guards need a clean Tower run or should be
  backed out before treating the tree as a stable graphics baseline.

## 2026-06-23 - Five-hash fullscreen DIV guard check

Resumed from the prior fullscreen-guard notes and re-read the newer 06-22/06-23
tail: current useful baseline is WCB+RCB, depth read/write, Force High Precision Z,
the final ROP NaN/Inf output guard, the scoped blit-dst reuse fix, and raw global
`_builtin_div`. The global source-level DIV guard is still proven unusable because
it removes haze but breaks lighting; the open target remains finding the specific
atmosphere denominator/input that becomes zero.

Tested the additional fullscreen candidate `0x9dde82a2048b9f6` because it appeared
in the Tower launch log as three 1280x720 DIV draws (`rt0` `0xce1a8000`,
`0xce540000`, `0xcde10000`) shortly before/around the corrupted fly-in. I added it
temporarily to `d1_should_guard_screen_space_div`, left it in the dump allowlist,
rebuilt, and moved the Vulkan shader cache aside to
`shaders_cache.backup-20260623-fivehash-pre` so the guarded GLSL would regenerate.

Runs:
- Continued `.d1/runlogs/graphics-tower-20260623-guard-fullscreen-div-tower-retry5/`
  from the four-hash state. It reached orbit/launch travel, but the activity BAP
  reset and the follow-up wait ended on a `baboon` overlay before Tower.
- Tried `tower-solo-20260608-231354` in
  `.d1/runlogs/graphics-tower-20260623-guard-fullscreen-div-tower-231354/`.
  That alias stalled at character select after selecting Titan and never opened the
  activity session, so it is not useful for this graphics path.
- Main five-hash run:
  `.d1/runlogs/graphics-tower-20260623-guard-fivehash-div-tower-default/`,
  server `/tmp/d1-v2-server-292780e`, `-seed tower-solo-gold`.

Five-hash result:
- `0x9dde82a2048b9f6` definitely compiled with the guarded macro:
  `d1_fragment_9dde82a2048b9f6_state_19bce696cc6625d8.glsl` and
  `..._bfc9869826578478.glsl` contain
  `#define _builtin_div(x, y) ((abs(y) > 0.) ? (x / y) : (x * 0.))`.
- Runtime log confirms the guarded hash executed at `0:04:59` on three 1280x720
  targets.
- `select_titan_launch_tower/034-screenshot.png` still showed the clean orbit/travel
  ship from the earlier guard work.
- `select_titan_launch_tower/038-screenshot.png` still showed the large black
  fly-in plane/band swallowing the ship. So `9dde` is not sufficient for the fly-in
  corruption.
- The post-launch wait stayed on black loading/activity spinner, then the final
  extra wait returned to orbit with a `baboon` overlay
  (`final-after-extra-wait.png`). Server log showed repeated selected-account
  requests with no captured response and activity sessions closing/reopening, so
  this run provides no usable Plaza/haze verdict.

After the negative check, I removed `0x9dde82a2048b9f6` from the behavioral guard
again, kept it in the dump allowlist, and rebuilt successfully. Current source is
back to the prior four guarded hashes (`21f3`, `a8c159`, `bd1f`, `9c293`) plus the
existing diagnostics. Do not keep chasing `9dde` as the missing haze/fly-in fix.

Next useful direction: either return the behavioral guard to the evidenced two-hash
orbit-only baseline before more tests, or add instrumentation for the actual DIV
inputs/denominators in the atmosphere/fog shaders that reach a stable Plaza frame.
The 1024x624/scene DIV flood around the corrupted fly-in is too broad for another
blanket guard without repeating the magenta/green lighting failure.

## 2026-06-23 - Stable Plaza DIV candidate follow-up

Re-ran the four-hash guard state (`21f3`, `a8c159`, `bd1f`, `9c293`) with the
known-good `tower-solo-gold` server arguments and the same 1.24 signon/manifest
EBOOT. This time the default Tower path reached a stable Plaza frame, so the
previously inconclusive fullscreen-guard state now has a real Tower verdict.

Baseline four-hash repro:
- Artifact: `.d1/runlogs/graphics-tower-20260623-fourhash-plaza-repro/`.
- `select_titan_launch_tower/034-screenshot.png` kept the clean orbit/travel ship.
- `select_titan_launch_tower/038-screenshot.png` still showed the corrupted fly-in
  with a large black plane/band and damaged ship.
- `wait_tower_post_launch/002-screenshot.png`, `004-screenshot.png`, and
  `006-screenshot.png` reached the Tower Plaza and still showed the heavy blue haze.
- Conclusion: the four-hash guard is not enough for Plaza haze. `bd1f`/`9c293`
  also do not visibly fix the fly-in plane/band.

Late Plaza DIV candidate:
- The preserved runtime log showed a new non-redirected DIV shader after Plaza was
  stable:
  `fp_hash=0xdb94262f12d8613a`, `fp_ucode=336`, `ctrl=0x80000`, `rt0=0xce8e0000`,
  `rt0_size=1024x624`, `depth_fmt=0x82`, `first_div_pc=3`, `vertex_count=19`.
- Added `0xdb94262f12d8613a` to the guard temporarily and rebuilt.
- First run in `.d1/runlogs/graphics-tower-20260623-guard-db942-plaza/` reached
  orbit but hit `porpoise` before Tower; this was inconclusive.
- Clean rerun:
  `.d1/runlogs/graphics-tower-20260623-guard-db942-plaza-rerun/`.
  It reached Plaza. `d1_fragment_db94262f12d8613a_state_69284c27856068d8.glsl`
  contained the guarded `_builtin_div`, and the runtime log showed the hash
  executing at the stable Plaza window.
- Result: negative. Plaza screenshots still had the same blue haze, and the fly-in
  corruption remained. I removed DB942 from the behavioral guard afterward and
  rebuilt; it remains only in the dump allowlist.

Atmosphere-like output-zero diagnostic:
- The dumps for `0x9e582bb471559b47` and `0xfab68a48ba075d07` looked more like
  atmosphere/fog/material candidates than DB942: both are 1424-byte, non-redirected,
  1024x624, two-MRT shaders with several texture samples and final color output in
  `h0`/`h4`.
- Added a temporary final-output zero just for those two hashes, invalidated only
  their shader cache entries, and rebuilt.
- Artifact: `.d1/runlogs/graphics-tower-20260623-zero-atmo-9e-fab/`.
- Verified dumped GLSL for both hashes contained the temporary
  `D1 TEST: zero suspected Tower atmosphere/fog pass output` block.
- The diagnostic changed the fly-in composition, but the first Plaza screenshot
  still had the same blue haze; the run then hit `baboon`.
- Result: negative for the main haze blanket. Those two shaders are not the
  primary source of the blue Plaza overlay, at least not via their final MRT output.
  The temporary source block was removed, the binary was rebuilt, and the zeroed
  `9e`/`fab` cache entries were moved out of the active shader cache.

Current source state after cleanup:
- `VKFragmentProgram.cpp` still has the fragment shader dump helper and dump
  allowlist, including `db942`, `9e582`, `fab68`, and `f55a`.
- Behavioral source-level DIV guard is back to four hashes:
  `0x21f3d8a3f3e4553a`, `0xa8c1594860c3ad64`,
  `0xbd1f89fe333d205`, and `0x9c293da6b59f2dd3`.
- No output-zero diagnostic remains in source, and active shader cache has no
  `9E582BB471559B47`/`FAB68A48BA075D07` entries.

Next useful direction: stop chasing single DIV macro guards unless there is a
denominator/value trace from a stable Plaza frame. The repeated `exact_argb8=1`
1024x624 depth-as-color path (`tex_fmt=0xa5`, `view_fmt=image_fmt=0x2c`,
`remap=0xaa93`, usually `fp_ucode=1424`) is still present throughout stable Plaza,
but prior depth/remap experiments did not fix haze. If revisiting it, instrument
the actual sampled values or the producer/consumer draw chain rather than applying
another blind format remap.

## 2026-06-23 - Exact ARGB8 consumer chain follow-up

Resumed from the newer exact-ARGB8 notes and kept the prior-agent work intact. The
main question was whether the repeated exact ARGB8 depth-as-color consumer chain
could explain either the fly-in black plane/rainbow ship or the Plaza haze.

Source diagnostics:
- Added `fp_hash`/RT context to the existing exact-ARGB8 sampler and draw-transition
  diagnostics in `VKDraw.cpp`.
- Added `0xa48e36cd03e0e079` to the fragment dump allowlist in
  `VKFragmentProgram.cpp`.
- Temporarily zeroed outputs for `0xa48e36cd03e0e079`, then removed the hook and
  rebuilt.
- Temporarily zeroed outputs for `0x2f39dee998a7a01f`, then removed the hook and
  rebuilt.

`a48e` downsample/resolve diagnostic:
- Artifact: `.d1/runlogs/graphics-tower-20260623-a48e-dump/`.
- Dumped
  `~/Library/Caches/rpcs3/shaderlog/d1-fragment-div/d1_fragment_a48e36cd03e0e079_state_2e092b0491009b85.glsl`.
- The shader has no real `_builtin_div` calls. It samples the exact ARGB8
  `0x341bf000` texture and writes two 512x312 FP16 MRTs, so it is a producer or
  resolve/downsample stage rather than the DIV/NaN source.

`a48e` output-zero test:
- Artifact: `.d1/runlogs/graphics-tower-20260623-zero-a48e/`.
- Verified the temporary zero block compiled in the dumped GLSL.
- Visual result: the 25s fly-in frame still showed the same large black plane/band
  and rainbow-corrupted ship. The later frame was black/loading rather than a usable
  Plaza verdict.
- Conclusion: `a48e` is not the source of the fly-in plane/rainbow artifact. It is
  load-bearing enough to perturb later loading, but zeroing it does not localize the
  haze.

`2f39` output-zero rerun:
- Artifact: `.d1/runlogs/graphics-tower-20260623-zero-2f39-rerun/`.
- Invalidated only active `2F39DEE998A7A01F` shader-cache files under backup
  `shaders_cache.backup-20260623-zero-2f39-rerun/`.
- Verified two compiled GLSL states contained
  `D1 TEST: zero late exact-ARGB8 Plaza consumer output`.
- Runtime log shows repeated `fp_hash=0x2f39dee998a7a01f` draws at 512x312, three
  FP16 MRTs, sampling exact ARGB8 slot 1 from `0x341bf000`.
- Visual result:
  - Early fly-in remained corrupt at 25s with the black plane/band and rainbow ship.
  - The later Tower/HUD state became essentially black with the activity progress
    bar, not a normal Plaza haze frame.
- Conclusion: `2f39` is a major load-bearing composite/consumer pass, not an
  isolated blue-haze overlay. Zeroing it is too destructive to identify the haze
  source and does not fix the fly-in artifact.

Current state after cleanup:
- No output-zero diagnostic remains in source.
- The custom RPCS3 binary was rebuilt after cleanup.
- RPCS3 and the `/tmp/d1-v2-server-292780e` server were stopped.
- Kept useful observational diagnostics: exact-ARGB8 `fp_hash`/RT logging, the
  fragment dump allowlist including `a48e`/`2f39`, and the existing four-hash
  screen-space DIV guard (`21f3`, `a8c159`, `bd1f`, `9c293`).

Interpretation:
- The exact-ARGB8 chain remains important, but blind output-zeroing of `a48e` and
  `2f39` did not reveal a standalone haze/fly-in culprit.
- The next useful probe should be value-level instrumentation of the exact-ARGB8
  sampled data or the actual fog/atmosphere DIV denominators in a stable Plaza
  frame, not another broad per-shader output zero.

## 2026-06-23 - f55 postprocess probe and low-draw RT diagnostic

Resumed after the newer exact-ARGB8/output-zero notes. I preserved the existing
local RPCS3 changes and kept the behavioral DIV guard scoped to the four proven
hashes (`21f3`, `a8c159`, `bd1f`, `9c293`).

`f55a36c36443dfbf` output-zero test:
- Added a temporary source rewrite that replaced the final `f55` output
  assignment with `h0 = vec4(0.)`, invalidated only the active `F55A...` Vulkan
  pipeline cache entry, and rebuilt.
- Artifact: `.d1/runlogs/graphics-tower-20260623-f55-zero-probe/`.
- Verified the dumped GLSL contained
  `D1 TEST: zero f55 redirected postprocess output`.
- Visual result: Tower still showed the same heavy blue haze in
  `wait_tower_post_launch/002-screenshot.png` and `006-screenshot.png`.
- Conclusion: `f55a36c36443dfbf` is not the main blue-haze overlay.
- Cleanup: removed the temporary f55 source hook, moved the zeroed active f55
  pipeline into
  `shaders_cache.backup-20260623-f55-zero-probe/after-zero-active/`, restored the
  pre-probe f55 pipeline from the same backup, and rebuilt successfully.

Late DIV decode follow-up:
- Expanded the fragment dump allowlist to 62 hashes by adding late Plaza
  candidates such as `aac7`, `7ffb`, `1799`, `40da`, `5b8b`, `2923`, `5514`,
  `a851`, `d5a`, `f32f`, `135d`, and `8cb3`.
- A local raw-FP decoder over cached `.fp` blobs showed those late `0xce8e0000`
  candidates mostly divide by RSQ outputs. That makes another blind zero-denominator
  `_builtin_div` guard unlikely to move the main haze.

Low-vertex Tower draw diagnostic:
- Added `D1 low tower draw diag` in `VKDraw.cpp` to log low-vertex draws into
  Tower-sized RTs even when the fragment shader has no DIV instructions. The log
  includes fp hash, RT, texture addresses/formats, blend/depth state, and DIV/DIVSQ
  counts.
- First artifact: `.d1/runlogs/graphics-tower-20260623-lowdraw-diag/`.
- The standard flow's Titan click failed, so I selected/continued manually. The
  run reached a real Tower render in `manual-launch-20s.png`, still with the heavy
  blue haze, then later hit `baboon`; `RPCS3-runtime.log` was preserved.
- The first diagnostic pass logged 2115 `D1 low tower draw diag` records, but it
  also exposed a diagnostic bug: `d1_candidate_tower_rt` only accepted
  `0xcf000000..0xd0000000`, while the main 1024x624 Tower scene targets are
  `0xce8e0000` and `0xceb60000`. As a result, the new low-draw logger initially
  missed the most important main-surface postprocess draws.
- Fixed the diagnostic RT window to `0xcd000000..0xd0000000` and rebuilt
  successfully. This should include the 1024x624, 512x312, and 256x156 Tower
  chain on the next run.
- Second artifact: `.d1/runlogs/graphics-tower-20260623-lowdraw-wide-rt/`.
  This validation attempt did not reach orbit/Tower: the loose flow stalled at
  character select, direct Cross did not select Titan in that state, and
  `tools/rpcs3ctl.py cursor click` hung while capturing window bounds. The partial
  log is saved as `RPCS3-partial.log`, but it is not a graphics verdict.

Current source state:
- No output-zero probe remains in source.
- Four-hash behavioral DIV guard remains active.
- Fragment dump allowlist now includes the late Plaza candidates.
- `D1 low tower draw diag` remains in `VKDraw.cpp` with the widened
  `0xcd000000..0xd0000000` Tower RT range.
- RPCS3 and the `/tmp/d1-v2-server-292780e` server were stopped after the run.

Next useful run:
- Re-run Tower with the widened low-draw diagnostic and parse main-surface
  `0xce8e0000` / `0xceb60000` low-vertex draws. The previous first-pass log shows
  exact-ARGB8 main-chain hashes such as `0x545b00c7119265f0`,
  `0x155a919123c4069e`, `0x351353a9643eea21`, `0x19202bcfc337897d`,
  `0x5c7612497184214a`, and `0xa48e36cd03e0e079`; with the widened RT window,
  the non-DIV/fullscreen candidates around those same main targets should be
  visible without relying on exact-ARGB8-only logging.

## 2026-06-24 - widened main RT pass and negative FP16 haze-chain probes

Resumed from the newer graphics-corruption notes, preserved the prior local
RPCS3 fixes, and inspected the current screenshot artifacts under
`captures/rpcs3/graphics/20260622-depth-rw-tower-improvement/` and
`captures/rpcs3/graphics/20260622-nan-guard-hdr-blowout/`. The useful baseline
remains: depth read/write plus high-Z and the NaN/Inf output guard reveal Tower
geometry, but the scene is still covered by heavy blue-gray haze.

Widened main-RT diagnostic:
- Artifact: `.d1/runlogs/graphics-tower-20260624-wide-rt-main/`.
- The widened `D1 low tower draw diag` captured the main Tower post chain on
  `0xce8e0000` and `0xceb60000`.
- New high-interest groups included full-resolution blended `0xce8e0000`
  consumers (`939e`, `6cc`, `ae17`, `5805`, `9326`) and an FP16
  `0xceb60000` chain sampling `cf2e0000`, `cf400000`, or late Tower
  atmospheric textures.

Single/hash-family output-zero checks:
- `0x420bb243c60e0344` was zeroed as a late FP16 postprocess probe in
  `.d1/runlogs/graphics-tower-20260624-neutralize-420/`. The Plaza haze and
  fly-in black-band/rainbow corruption were unchanged. The temporary source hook
  was removed afterward.
- The full-resolution blended `0xce8e0000` family
  (`0x939e650907905792`, `0x6cc22a2994d3f27`,
  `0xae17789aee8348b0`, `0x58055a5d48e9993c`,
  `0x9326ca3f4f2b5ca5`) was zeroed in
  `.d1/runlogs/graphics-tower-20260624-zero-fullres-haze-candidates/`.
  The marker landed in dumped GLSL and those hashes drew 64 total logged rows,
  but the visible haze and fly-in corruption were unchanged. Later black
  spinner frames were not an improvement; they were just run state after the
  same bad render.
- The FP16 `0xceb60000` family was then tested with a temporary zero-output
  hook for `0x26dca323d1c320d9`, `0x2ee55d484a6d6953`,
  `0x33b46f67a704708`, `0xd9a104d0e422d8d8`,
  `0x4a4d9b80bdfd686a`, `0xfd3f90d88be421ff`,
  `0x5d52c2b931eeb87c`, and `0x6544e0c725cc22f5`.
  The first run, `.d1/runlogs/graphics-tower-20260624-zero-fp16-haze-chain/`,
  hit `baboon` before a valid Plaza frame and did not draw the target hashes.
  After also invalidating duplicate live `boot.elf` pipelines, the retry
  `.d1/runlogs/graphics-tower-20260624-zero-fp16-haze-chain-retry/` reached
  Tower and verified 16 dumped GLSL variants with the marker.
- Retry draw counts for the FP16 zeroed family were:
  `26dca` 5, `2ee55` 8, `33b46` 8, `4a4d` 9, `5d52` 8,
  `6544` 2, `d9a` 4, `fd3f` 9. The Plaza screenshots
  (`wait_tower_post_launch/002-screenshot.png`, `004-screenshot.png`,
  `current-after-post-launch.png`) still showed the same broad blue haze, and
  `orbit_launch_tower_no_gate/032-screenshot.png` still showed the black band
  and rainbow ship corruption.

Cleanup:
- Removed the temporary FP16 zero-output source hook and removed the eight FP16
  probe hashes from the fragment dump allowlist, returning it to 62 entries.
- Moved the zeroed active pipeline variants to
  `shaders_cache.backup-20260624-zero-fp16-haze-chain/after-zero-active/` and
  restored the pre-probe active pipeline entries for both the NPUB EBOOT cache
  and the `boot.elf` cache.
- Rebuilt `.d1/rpcs3-src/build-d1-gdb-llvm19-pbfix-sdlhid-off` successfully
  after cleanup. Only the usual `librpcs3_emu.a` no-symbol and FAudio alignment
  warnings appeared.
- RPCS3 and the local `/tmp/d1-v2-server-292780e` server were stopped.

Interpretation:
- The known improvements still stand: scoped same-format blit-destination reuse,
  depth read/write plus high-Z config, NaN/Inf output sanitization, and the
  four-hash `_builtin_div` guard (`21f3`, `a8c159`, `bd1f`, `9c293`).
- The tested `0xce8e0000` full-resolution blend family and the tested
  `0xceb60000` FP16 post/fog family are not standalone sources of the main
  blue haze.
- Another blind output-zero pass is unlikely to pay off. The next useful work is
  value-level instrumentation: inspect the exact sampled values and denominator
  ranges in the remaining scene-combine/fog shaders, especially the paths that
  consume `0xce8e0000`, `0xceb60000`, `0xcf400000`, and the captured
  `341bf000`/`3442f000` surfaces.

## 2026-06-24 - expanded texture-slot diagnostics and `5c761` bypass probe

Resumed from the prior graphics-corruption run and kept the existing useful
RPCS3 state: scoped same-format blit-destination reuse, the NaN/Inf fragment
output guard, and the four-hash `_builtin_div` guard. Expanded the low-vertex
Tower draw diagnostic in `VKDraw.cpp` from four texture slots to ten slots and
included slots 0 through 5 in the de-duplication key so hidden postprocess
inputs are visible.

Extended diagnostic run:
- Artifact: `.d1/runlogs/graphics-tower-20260624-extended-texdiag/`.
- Summary: `.d1/runlogs/graphics-tower-20260624-extended-texdiag/extended-texdiag-summary.txt`.
- Captured 4301 `D1 low tower draw diag` records. The Tower screenshots still
  showed the same fly-in black-band/rainbow corruption and later Plaza
  blocky magenta/green corruption.
- `0x5c7612497184214a` is now the highest-interest Plaza combine/fog shader.
  It drew 46 rows into `0xceb60000` as FP16 `1024x624` and used nine live
  texture slots: slot 0 and 5 `0xce8e0000` scene color, slot 1 one of
  `0xcde10000`/`0xce1a8000`/`0xce540000`, slot 2 `0x341bf000`, slot 3 changing
  16x1024 LUT-like textures, slot 4 `0xcf2e0000` FP16 256x156, slot 6
  `0x3442f000`, slot 7 the `0xceb60000` FP16 destination/history surface, and
  slot 8 `0xc01f7900` 64x512.
- The same expanded logging showed hidden inputs on other main-chain shaders:
  `0x155a919123c4069e` consumes the scene target, `0x341bf000`, `0xce8e0000`,
  `0x3442f000`, and slot 4 `0xceb60000`; `0x8714d7725ea698d3` consumes
  `0xce8e0000`, one scene target, `0xceb60000`, and `0xc01f7900`;
  `0x351353a9643eea21` appeared once with `0xcde10000`, `0xcf400000`,
  `0xc0248f00`, `0x341bf000`, and `0xcf680000`.

`5c761 -> slot0` bypass probe:
- Artifact: `.d1/runlogs/graphics-tower-20260624-5c761-slot0-bypass/`.
- Added a temporary source hook that replaced `0x5c7612497184214a` output with
  its slot 0 `0xce8e0000` scene input. The hook was confirmed in four dumped
  GLSL variants before the run.
- The fly-in remained broken in `launch-after-45s.png`, so this shader is not
  the fly-in black-band/rainbow-ship fix.
- Plaza was materially improved in `launch-after-65s.png`: center/left Tower
  geometry became clear and recognizable, but colors were still oversaturated
  and the right/bottom regions still showed blocky gray/green/purple
  corruption.

Interpretation:
- The `0xce8e0000` scene input itself is not the main Plaza corruption source.
  Bypassing `5c761` to that input removes much of the opaque Plaza damage, so
  the bad Plaza output is likely introduced inside the `5c761` combine/fog math
  or through its other inputs, especially slot 7 `0xceb60000`, slot 4
  `0xcf2e0000`, slots 2/6 `0x341bf000`/`0x3442f000`, or one of the LUT-style
  inputs.
- This argues for value-level `5c761` bisection next: substitute or clamp one
  input at a time, or instrument sampled values and denominator ranges, instead
  of more broad output-zero probes.

Cleanup:
- Removed the temporary `5c761` bypass source hook.
- Moved the bypass-compiled active shader cache for `EBOOT.BIN` to
  `~/Library/Caches/rpcs3/cache/NPUB31202/shaders_cache.backup-20260624-5c761-slot0/after-bypass-active/`
  and restored the pre-probe saved caches for both the signedmanifest EBOOT and
  `EBOOT.BIN`.
- Rebuilt `.d1/rpcs3-src/build-d1-gdb-llvm19-pbfix-sdlhid-off` successfully
  after cleanup. Only the usual `librpcs3_emu.a` no-symbol and FAudio alignment
  warnings appeared.
- The expanded ten-slot `D1 low tower draw diag` remains in source for the next
  diagnostic run.

## 2026-06-24 - `5c761` slot-level bisection probes

Continued from the `5c761 -> slot0` bypass result. The goal was to separate
whether the Plaza improvement came from removing a specific bad input or from
bypassing the whole `5c761` combine/fog math.

Slot 7 history/self substitution:
- Artifact: `.d1/runlogs/graphics-tower-20260624-5c761-slot7-scene/`.
- Temporarily rewrote only the `5c761` sample
  `h2 = TEX2D(7, (tc2 * gl_FragCoord.w).xy)` to sample slot 0 instead.
  This substitutes the `0xceb60000` FP16 history/self input with the
  `0xce8e0000` scene color while leaving the rest of `5c761` intact.
- Archived the generated marked GLSL under
  `.d1/runlogs/graphics-tower-20260624-5c761-slot7-scene/generated-slot7-shaderlog/`.
  All four `5c761` states compiled the marker.
- The run reached Tower. `real-launch-after-45s.png`,
  `real-launch-after-65s.png`, and `current-live.png` still showed the broad
  blue fog layer. This did not reproduce the larger Plaza improvement from the
  full `5c761 -> slot0` output bypass.
- Interpretation: slot 7 `0xceb60000` is not a standalone Plaza fix. The earlier
  full bypass improvement must come from bypassing other `5c761` inputs or the
  combine/fog math itself.

Slot 4 low-resolution FP16 zero probe:
- Artifact: `.d1/runlogs/graphics-tower-20260624-5c761-slot4-zero/`.
- Temporarily rewrote only the `5c761` sample
  `h2 = TEX2D(4, (tc2 * gl_FragCoord.w).zwzz.xy)` to `h2 = vec4(0.)`.
  This targets the `0xcf2e0000` FP16 256x156 input used late in the
  combine/fog path.
- The marker compiled for one dumped `5c761` state, archived under
  `.d1/runlogs/graphics-tower-20260624-5c761-slot4-zero/generated-slot4-shaderlog/`.
- The run hit `baboon` before a Tower frame; `real-launch-after-25s.png` already
  shows the error overlay. Treat this as inconclusive, not a visual negative.

Cleanup:
- Removed both temporary source hooks.
- Moved the slot-7 and slot-4 active `5C7612497184214A` pipeline binaries into
  their run directories and restored the pre-probe pipeline binaries for both
  active EBOOT caches.
- Rebuilt `.d1/rpcs3-src/build-d1-gdb-llvm19-pbfix-sdlhid-off` successfully
  after cleanup. Only the usual `librpcs3_emu.a` no-symbol and FAudio alignment
  warnings appeared.
- RPCS3 and the `/tmp/d1-v2-server-292780e` server were stopped.

Next useful work:
- Retry or refine the slot 4 `0xcf2e0000` probe until it reaches Tower.
- If slot 4 is negative, continue `5c761` value bisection on slots 2/6
  `0x341bf000`/`0x3442f000`, the slot 3/8 LUT-like inputs, or the final
  denominator/value ranges inside `5c761`.

## 2026-06-24 - `5c761` pre-slot-4 return negative

Tested a narrower hypothesis than zeroing slot 4: keep all earlier `5c761`
scene/combine math, then return immediately before the final low-resolution
slot-4 fog/composite block.

Probe:
- Artifact: `.d1/runlogs/graphics-tower-20260624-5c761-pre-slot4-return/`.
- Temporarily rewrote only the `5c761` sample
  `h2 = TEX2D(4, (tc2 * gl_FragCoord.w).zwzz.xy)` to:
  `h0.w = 1.; return;`.
- This meant `5c761` output kept the value computed just before the final
  slot-4 block, rather than bypassing the entire shader to slot 0 scene color.
- The generated marker compiled in
  `.d1/runlogs/graphics-tower-20260624-5c761-pre-slot4-return/generated-pre-slot4-shaderlog/`.

Result:
- The run became invalid as a fix candidate before Tower launch. The orbit
  checkpoint `orbit-check.png` showed severe rainbow/white ship corruption while
  still at the Set Destination prompt.
- Interpretation: the final slot-4 low-resolution composite block is
  load-bearing, including outside Plaza, and cannot simply be removed. This does
  not prove slot 4 values are correct, but it rules out a simple "skip the final
  fog block" fix.

Cleanup:
- Removed the temporary source hook.
- Moved the probe-generated `5C7612497184214A` pipeline binaries and shader
  dumps into the run directory, restored the pre-probe pipeline binaries for
  both active EBOOT caches, and rebuilt the custom RPCS3 target successfully.
- RPCS3 and the `/tmp/d1-v2-server-292780e` server were stopped.

Next useful work:
- Continue `5c761` value bisection, but prefer substituting individual inputs
  or clamping specific intermediates over skipping whole blocks. The slot-4
  value path still needs a Tower-reaching retry; slots 2/6
  `0x341bf000`/`0x3442f000` and the LUT-style inputs remain open.

## 2026-06-24 - `5c761` DIV/divsq guard probe inconclusive for Plaza

Resumed from the newer graphics-corruption notes and tested one low-cost
value-level idea from the `5c761` decompile: that an unguarded divide inside the
combine/fog shader might be feeding bad finite values into the haze path. The
kept global `_builtin_div` guard only covers `21f3`, `a8c159`, `bd1f`, and
`9c293`; this probe temporarily targeted only `0x5c7612497184214a`.

Probe:
- Artifact: `.d1/runlogs/graphics-tower-20260624-5c761-div-guards/`.
- Temporarily added `d1_test_guard_5c761_divs()` in
  `.d1/rpcs3-src/rpcs3/Emu/RSX/VK/VKFragmentProgram.cpp`.
- The hook guarded `#define _builtin_div(x, y)` for `5c761` and also guarded
  `_builtin_divsq(vec4 a, float b)` so a zero `b` returned `vec4(0.)` for the
  divided path instead of `a / sqrt(b)`.
- Invalidated only the active `5C7612497184214A` pipeline binaries for the
  signedmanifest EBOOT and `EBOOT.BIN`, then rebuilt the custom RPCS3 target.

Result:
- The generated marked GLSL was archived under
  `.d1/runlogs/graphics-tower-20260624-5c761-div-guards/generated-divguard-shaderlog/`.
  All four known `5c761` states compiled the marker:
  `2c8d94ae1bcdd2a3`, `64533caf4b75344b`, `6ca7e4af72b281f3`, and
  `c70544ae6a4dbd53`.
- The run reached orbit and the Tower launch panel. Orbit and launch-panel
  screenshots still showed the known shiny/rainbow ship artifact and horizontal
  black/rainbow band, so this is a negative for the fly-in/orbit symptom.
- The first Tower launch hit `baboon` before a Plaza frame
  (`launch-after-45s.png`). After dismissing and relaunching in the same
  session, the retry hit `weasel` before Plaza
  (`retry-launch-after-35s.png`). Treat the probe as Plaza-inconclusive, not as
  a visual negative for the Tower Plaza haze.

Cleanup:
- Saved `RPCS3-runtime.log`, screenshots, generated shader logs, and the
  probe-generated active pipeline binaries in the run directory.
- Restored the pre-probe active `5c761` pipeline binaries for both active EBOOT
  caches; each active cache again has four `5C7612497184214A` pipeline files.
- Removed the temporary source hook and rebuilt
  `.d1/rpcs3-src/build-d1-gdb-llvm19-pbfix-sdlhid-off` successfully. Only the
  usual `librpcs3_emu.a` no-symbol and FAudio alignment warnings appeared.
- RPCS3 and the `/tmp/d1-v2-server-292780e` server were stopped.

Next useful work:
- Do not spend more time on broad `5c761` DIV guarding unless a later Tower
  run reproduces a valid Plaza frame with a visible change.
- Continue `5c761` value bisection on the actual fog terms: clamp or substitute
  the slot-3 LUT/exponential path (`h7.xyz` before the `exp2` attenuation), or
  retry a narrower slot-4 value probe that preserves the final composite block.

## 2026-06-24 - `5c761` LUT/fog neutralization attempt invalid before shader compile

Tried to move from broad DIV guarding to the more plausible `5c761` fog term.
The temporary hook was intended to preserve the final slot-4 composite block but
neutralize the slot-3 LUT-derived fog density:

```glsl
h7.xyz = clamp16((h7 * h6.wwww)).xyz;
// D1 TEST: neutralize 5c761 LUT fog density before exp attenuation.
h7.xyz = vec3(0.);
```

Probe:
- Artifact: `.d1/runlogs/graphics-tower-20260624-5c761-lut-fog-zero/`.
- Temporarily added a `5c761`-only GLSL rewrite in
  `.d1/rpcs3-src/rpcs3/Emu/RSX/VK/VKFragmentProgram.cpp`.
- Invalidated only the active `5C7612497184214A` pipeline binaries for the
  signedmanifest EBOOT and `EBOOT.BIN`, then rebuilt the custom RPCS3 target.

Result:
- The run reached a partially drawn character-select layout, but the character
  cards stayed blank through an extended wait. Direct Cross and the usual
  corrective Titan-selection stick sequence did not advance to orbit.
- No `D1 TEST: neutralize 5c761 LUT fog density` GLSL dump was emitted under
  `~/Library/Caches/rpcs3/shaderlog/d1-fragment-div`, so the target shader never
  compiled. Treat this as an invalid setup/run, not as evidence about the
  `h7`/LUT fog path.
- Server output showed the run reached the normal main BAP login flow and then
  closed without activity/Tower launch. The preserved artifacts are screenshots,
  `RPCS3-runtime.log`, `server.sqlite`, and BAP traces under the run directory.

Cleanup:
- Removed the temporary source hook.
- Restored the pre-probe active `5c761` pipeline binaries for both active EBOOT
  caches.
- Rebuilt `.d1/rpcs3-src/build-d1-gdb-llvm19-pbfix-sdlhid-off` successfully
  after cleanup. Only the usual `librpcs3_emu.a` no-symbol and FAudio alignment
  warnings appeared.
- RPCS3 and the `/tmp/d1-v2-server-292780e` server were stopped.

Next useful work:
- Retry the `h7`/slot-3 LUT fog-density probe only with a run that reaches
  orbit/Tower and emits marked `5c761` GLSL.
- If private-server instability keeps blocking Tower, use a known-good local
  flow/run state first, then return to `5c761` value probes. Avoid drawing
  graphics conclusions from blank character-select placeholders.

## 2026-06-24 - calibrated baseline flow reaches launch but not Plaza

Ran the current custom RPCS3 build and restored shader caches without any
temporary `5c761` source hook to verify the private-server/Tower launch path
before another graphics probe.

Baseline:
- Artifact: `.d1/runlogs/graphics-tower-20260624-baseline-flow-check/`.
- Started `/tmp/d1-v2-server-292780e serve` with `-seed tower-solo-gold` and
  launched RPCS3 through `python3 tools/rpcs3ctl.py start --wait-pine 10`.
- Drove the game with
  `uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_launch_tower.yml
  --output-dir .d1/runlogs/graphics-tower-20260624-baseline-flow-check/flow`.
- The flow completed with `status: ok`. The character-select image gate took
  93.969 seconds, then the script selected the Titan and launched Tower.
- Copied the flow launch screenshots into
  `.d1/runlogs/graphics-tower-20260624-baseline-flow-check/screenshots/` and
  archived `RPCS3-runtime.log` in the run directory.

Result:
- `screenshots/after-launch-5s.png` showed the launch/fly-in path active.
- `screenshots/after-launch-25s.png` reproduced the known black-band/rainbow
  ship corruption during fly-in.
- `screenshots/after-launch-45s.png` showed a `baboon` error overlay rather
  than a usable Tower Plaza frame.
- The BAP trace reached the selected-account activity session and fixture
  responses, then the main session continued keepalives/updates until shutdown.
  This is useful private-server timing evidence, but it is not a valid Plaza
  graphics sample.

Cleanup:
- Stopped the tracked RPCS3 process with `tools/rpcs3ctl.py stop`.
- Sent Ctrl-C to the matching `/tmp/d1-v2-server-292780e` session.
- Verified `tools/rpcs3ctl.py status` reports no running RPCS3 process and
  `pgrep -fl d1-v2-server-292780e` reports no server process.

Interpretation:
- The calibrated flow is a better entry path than manual input for future
  graphics probes because it reliably reaches Tower launch.
- A clean-control run still hit `baboon` before Plaza, so the immediate
  graphics-probe prerequisite is getting a repeatable Tower Plaza frame again.
  Do not treat failed launch attempts as evidence for or against `5c761`
  Plaza hypotheses.

## 2026-06-24 - split baseline still baboons; activity failure maps to short `00ee0000`

Split the baseline flow so the orbit/Tower launch panel could be verified
before pressing Launch, then compared the BAP trace boundary against earlier
Tower-reaching graphics runs.

Baseline:
- Artifact: `.d1/runlogs/graphics-tower-20260624-baseline-split-retry/`.
- Started `/tmp/d1-v2-server-292780e serve` with `-seed tower-solo-gold` and
  launched RPCS3 through `python3 tools/rpcs3ctl.py start --wait-pine 10`.
- Drove title, character select, orbit, destination selection, and Tower panel
  setup with
  `uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_tower_launch_ready.yml
  --output-dir .d1/runlogs/graphics-tower-20260624-baseline-split-retry/launch_ready`.
- The launch-ready flow completed with `status: ok`; the title gate took
  11.169 seconds and the character-select gate took 90.679 seconds.
  `launch_ready/035-screenshot.png` showed the Tower selected with Launch
  highlighted.
- Pressed Launch separately with
  `uv run tools/rpcs3ctl.py flow
  .d1/runlogs/graphics-tower-20260624-baseline-split-retry/press_tower_launch_wait65.yml
  --output-dir .d1/runlogs/graphics-tower-20260624-baseline-split-retry/final_launch`.

Result:
- `final_launch/after-launch-25s.png` showed a black loading frame.
- `final_launch/after-launch-45s.png` was still loading with the activity icon.
- `final_launch/after-launch-65s.png` showed `baboon`; no usable Plaza frame
  was produced.
- The selected-account activity trace ended on kind `0x15`, body length `3`,
  body `000000`, trailer `00ee0000`. In this run the ordinal-based fixture
  matcher still answered it with the existing
  `tower-solo-gold-selected-account-authoritative-update-4` fixture, but the
  client did not enter the later kind-`0x06` activity poll/status phase.
- Earlier Tower-reaching graphics runs instead show a kind-`0x15`, body length
  `22`, trailer `fffea120` update immediately before the successful kind-`0x06`
  activity poll/status phase. Treat the short `00ee0000` branch as an
  activity-abort/no-Plaza path, not as graphics evidence.

Retry notes:
- Dismissing `baboon` and waiting returned to the normal orbit Set Destination
  prompt and did not create a new activity connection.
- A cursor-click relaunch attempt got stuck inside the PNG cursor parser while
  the cursor was hovering Set Destination. Manual remote-pad Cross from that
  state opened the Director and then the Tower launch panel, but the subsequent
  Launch press did not produce a new activity connection.

Cleanup:
- Archived `RPCS3-runtime.log` in the run directory.
- Stopped the tracked RPCS3 process and sent Ctrl-C to the matching
  `/tmp/d1-v2-server-292780e` session.
- Verified `tools/rpcs3ctl.py status` reports no running RPCS3 process and
  `pgrep -fl d1-v2-server-292780e` reports no server process.

Next useful work:
- Stabilize the private-server activity branch so clean baseline runs produce
  the body-length-22 `fffea120` selected-account update and reach the kind-`0x06`
  poll/status phase again.
- Resume `5c761` value-level graphics probes only after a Tower-reaching
  control run is available; otherwise `baboon`/`weasel` results are protocol
  launch failures, not Plaza rendering data.

## 2026-06-24 - selected-account short `0x15` no longer replays AuthUpdate4

Implemented the first protocol-side guard from the split-baseline finding:
unknown selected-account kind `0x15` (`SAClientAuthoritativeDataUpdate`) request
shapes now stay no-fixture/silent instead of falling through to the generic
kind+ordinal fixture table.

Before this fix, the short activity-abort packet from the failed graphics
control run (`body=000000`, trailer `00ee0000`) could arrive as ordinal 4 and
accidentally receive the captured
`tower-solo-gold-selected-account-authoritative-update-4` burst. That burst
belongs to the Tower-reaching body-length-22 branch at ordinal 5 and should not
be used as an answer to the short branch.

Code:
- `v2/internal/bap/fixtures.go`: `SAClientAuthoritativeDataUpdate` fixture
  resolution now returns only the explicitly modeled shifted request shapes
  (silent len-10 ordinal 2, len-13 ordinal 3, len-2 ordinal 4, len-22 ordinal 5).
  Any other `0x15` shape returns no fixture and is suppressed.
- `v2/internal/bap/fixtures_test.go`: added a regression for body `000000` /
  trailer `00ee0000` at ordinal 4; it must not resolve a fixture and must stay
  silent.

Verification:
- `go test ./v2/internal/bap`
- `go test ./v2/...`

Interpretation:
- This does not prove the next Tower launch will reach Plaza; it only removes a
  bad replay response on the known no-Plaza branch. The next useful control is
  to rerun the split launch flow and confirm whether the client either stays
  silent/aborts cleanly on the short `00ee0000` branch or returns to the
  body-length-22 `fffea120` branch followed by kind-`0x06` poll/status traffic.

## 2026-06-24 - shape-gated 292780e runtime control still baboons

Built a local fixed old-server binary from the stable 292780e worktree after
applying the same `0x15` shape gate there:
`/tmp/d1-v2-server-292780e-shapegate`.

First attempt was invalid because the server was started without the capture
TLS cert/key, so the client failed SignOn HTTPS with `unknown certificate`.
Restarted with the same fixed-cert/live flags used by working v2 controls:
`-cert .d1/certs/capture-local/signon-wildcard.crt`,
`-key .d1/certs/capture-local/signon-wildcard.key`,
per-run DB/trace paths, `-stun 127.0.0.2:3478,127.0.0.2:3074`,
`-world-udp 127.0.0.1:3074`, `-content-base-url
http://127.0.0.1:8080/retail/v1`, and `-https-accept-cleartext`.

Artifact:
- `.d1/runlogs/graphics-tower-20260624-shapegate-control/retry-cert/`

Flow:
- `select_titan_tower_launch_ready.yml` completed with `status: ok`.
  Title gate took 1.495s and character-select gate took 86.902s.
  `launch_ready/035-screenshot.png` showed the Tower selected with Launch
  highlighted.
- Reused `press_tower_launch_wait65.yml` for the final Launch press and
  65-second wait.

Result:
- `final_launch/005-screenshot.png`: launch/fly-in started.
- `final_launch/007-screenshot.png`: black-band/rainbow ship corruption during
  fly-in.
- `final_launch/009-screenshot.png`: `baboon` before Plaza.
- `final_launch/011-screenshot.png`: still `baboon`; no usable Plaza frame.

Trace boundary:
- The final selected-account activity packet was still kind `0x15`, body
  `000000`, trailer `00ee0000`, context 32.
- With the shape gate applied it resolved as `decision:"silent"`, ordinal 5,
  and no longer replayed AuthUpdate4:
  `.d1/runlogs/graphics-tower-20260624-shapegate-control/retry-cert/traces/connection-001.bap.jsonl`.
- The activity session closed immediately after this short packet. The longer
  body-length-22 `fffea120` packet never appeared, and there was no later
  kind-`0x06` activity poll/status phase.

Comparison:
- Tower-reaching 2026-06-24 runs such as
  `.d1/runlogs/graphics-tower-20260624-5c761-slot0-bypass/` and
  `.d1/runlogs/graphics-tower-20260624-5c761-slot7-scene/` show the
  body-length-22 `fffea120` AuthUpdate4 request at ordinal 5 followed by
  kind-`0x06` activity poll/status traffic.

Interpretation:
- The accidental AuthUpdate4 replay on the short branch was real and is now
  fixed, but it was not the cause of the current `baboon`. The client is
  choosing the no-Plaza/abort branch before that response could matter.
- Resume graphics shader work only after a control run again reaches the
  body-length-22 `fffea120` branch and the kind-`0x06` activity phase.

## 2026-06-24 - current-build baseline repro + `5c761` div-guard (haze fix attempt)

New session resuming the graphics task (user goals: fix the orbit/fly-in ship
corruption, and fix the overly foggy/hazy Tower). Verified the kept state is
intact and the build is current: `build-d1-gdb-llvm19-pbfix-sdlhid-off` binary
(22:14) is newer than the newest VK source (22:13); global config has WCB/RCB,
Read/Write Depth, Force High Precision Z, Strict Rendering off, Vulkan; the
NaN/Inf output guard is live in `RSXROPEpilogue.glsl`; the four-hash
`_builtin_div` guard (`21f3`, `a8c159`, `bd1f`, `9c293`) and the ten-slot tower
draw diag are in source. Live source had no leftover temporary bypass hooks.

Baseline run (current build, no graphics change):
- Artifact: `.d1/runlogs/graphics-tower-20260624-baseline-current-build/`.
- Server `/tmp/d1-v2-server-292780e` (Jun 22 binary, no `0x15` shape gate),
  fresh DB, `-seed tower-solo-gold`, capture cert/key, `-world-udp
  127.0.0.1:3074`, `-stun 127.0.0.2:...`.
- `select_titan_launch_tower.yml` completed `status: ok`. This run **reached a
  live Tower Plaza** (server reached the kind-`0x06` activity poll phase with the
  body-length-22 response at context 38; RSX diag shows `5c761` drawing the full
  nine-slot fog combine into `0xceb60000` at runtime `0:06:41`, Tower diag spam
  through `0:08:55`).
- Durable baseline frames saved to
  `captures/rpcs3/graphics/20260624-current-build-baseline/`:
  - `01-orbit-ship-set-destination.png`: orbit ship at Set Destination. The ship
    looks essentially clean in stills. The multicolored "rainbow speckle" seen on
    the hull in later bursts is the **Destiny cursor reticle**, not ship
    corruption. The two-hash orbit guard appears to be holding for the static
    orbit ship.
  - `02-flyin-ship-rainbow-blackband.png`: the **fly-in/travel ship is grossly
    corrupted** - a black horizontal band across the view plus a
    rainbow/oversaturated ship hull. This reproduces on *every* launch
    (independent of the flaky Plaza path) and is the real "ship corruption"
    target.
  - `03-tower-plaza-foggy-fulldesktop.png`: the Tower Plaza is **heavily blue-gray
    fogged/hazy** - the user's "very foggy" complaint, confirmed.

Interpretation of the two symptoms with my own eyes:
- Ship corruption that matters = the **fly-in** rainbow ship + black band, not the
  static orbit ship. The black band is consistent with a fullscreen FP16
  atmosphere/post pass producing NaN/Inf (output guard -> black) with surviving
  finite-huge values (-> rainbow), i.e. the same degenerate-FP family as the haze.
- Tower haze = confirmed; `5c761` remains the prime fog/combine suspect (its
  `0xceb60000` fullscreen combine is what makes the plaza foggy; bypassing it to
  scene color is known to remove most haze).

`5c761` div-guard change (haze fix attempt #1):
- Added `0x5c7612497184214a` to `d1_should_guard_screen_space_div` in
  `VKFragmentProgram.cpp`, reusing the existing proven guard that rewrites
  `#define _builtin_div(x, y) (x / y)` to
  `((abs(y) > 0.) ? (x / y) : (x * 0.))`. This targets the leading haze
  hypothesis: an atmosphere divide whose denominator is exactly 0 in RPCS3 (Inf
  blowout) but nonzero on real RSX. Scoping it to the fog-combine shader avoids
  the global-guard failure mode (breaking lighting into magenta/green).
- Rebuilt `rpcs3` incrementally (47s, only the usual ranlib/FAudio warnings).
- Invalidated the 8 active `5C7612497184214A` pipeline binaries (4 per active
  EBOOT cache) into
  `.d1/runlogs/graphics-tower-20260624-5c761-divguard/invalidated-pipelines/`
  so the shader re-decompiles with the guard.
- **Confirmed the guard recompiled**: the freshest regenerated dump
  `~/Library/Caches/rpcs3/shaderlog/d1-fragment-div/d1_fragment_5c7612497184214a_state_2c8d94ae1bcdd2a3.glsl`
  contains `#define _builtin_div(x, y) ((abs(y) > 0.) ? (x / y) : (x * 0.))`.

Plaza verdict for the div-guard: **still pending** - three launch attempts after
the rebuild all hit `baboon` during the Tower load before a stable Plaza frame
(`graphics-tower-20260624-5c761-divguard/flow2,flow3,relaunch`). The fly-in
frames reproduced the rainbow/black-band ship each time. The baboons are the
known protocol race (activity branch), unrelated to the graphics change, which
is purely a Tower-Plaza fog shader. Same-session re-launch after a baboon does
not create a new activity connection (matches prior notes); a fresh RPCS3 client
session is required per attempt. The change is built and confirmed-compiled; it
only needs one Plaza frame to evaluate.

Launch-input note: `select_titan_launch_tower.yml` step 32 (`wait_not_image` on
the LAUNCH button region) frequently mis-reports failure even when the launch
actually fires (similarity sits right at the 0.84 threshold). Check for a new
`session_id=activity-N` in the server log and capture frames manually rather than
trusting the flow's exit status. `tools/rpcs3ctl.py cursor click` can hang in the
PNG cursor parser; prefer `pad`/`stick` for the launch press.

## 2026-06-24 - `5c761` blanket div-guard PLAZA VERDICT + `except-743` candidate

Continuation of the same session. Eventually reached a stable Plaza with the
blanket `5c761` div-guard build and got a real verdict, then built and attempted
to verify a refined candidate. The tree was reverted to the clean kept state at
the end (see Cleanup).

Blanket `5c761` div-guard - Plaza verdict (KEY RESULT):
- Artifact: `.d1/runlogs/graphics-tower-20260624-5c761-divguard-plaza/`, frame
  `tower-6.png`; saved as
  `captures/rpcs3/graphics/20260624-5c761-divguard-haze-removed-lighting-broke/5c761-blanket-divguard-plaza.png`.
- With every `_builtin_div` in `5c761` guarded, the **Plaza haze is removed** -
  Tower structures, buildings, banners and trees are clearly visible instead of
  the uniform blue-gray fog. BUT the colours break into **magenta/green/rainbow**,
  worst on the plaza floor (a yellow/cyan/magenta swirl with a black centre).
- This is the exact failure mode the 2026-06-23 global analysis predicted, now
  reproduced and localized to a single shader: `5c761` does BOTH the atmosphere
  fog AND the material/tonemap combine. Guarding all its divides to 0 kills the
  fog but also zeroes a divide the lighting relies on.

Root-cause localization inside `5c761` (from the GLSL,
`d1_fragment_5c7612497184214a_state_*.glsl`):
- The lighting/tonemap break is the luminance-normalize divide at the
  `h2 / h1.wwww.x` line, where
  `h1.w = max(dot(h2.xyz, const20.xyz), _fetch_constant(22).xxxx)`. This is a
  Reinhard-style `color / max(luma, whitepoint)`. If `const22` (the white-point
  floor) uploads as 0 in RPCS3, the denominator is pervasively 0 for low-luma
  pixels and the result is Inf/NaN that RSX-correct lighting depends on -
  matching the prior "denominator that is 0 in RPCS3 but nonzero on RSX, likely a
  wrong constant upload" hypothesis. `_fetch_constant(22)` is the concrete next
  decode target.
- The other `5c761` divides (`707` `const7/rsq`, `717`/`746` `const/r2.z` where
  `r2.z = 1/|r1|`, `729` `const17/h6.z`) are bounded or only Inf at the horizon
  row, so they are not the pervasive blowup; `743` is.

`except-743` candidate (guard fog divides, keep the `743` lighting divide raw):
- Source: kept `5c761` in `d1_should_guard_screen_space_div` AND, for `5c761`
  only, rewrote the `_builtin_div(h2, h1.wwww.x)` call back to raw
  `(h2 / h1.wwww.x)` so the macro guard covers the fog divides but not the
  tonemap divide.
- Built and **confirmed-compiled**: the regenerated GLSL shows line 743 as
  `h1.xyz = clamp16((h2 / h1.wwww.x)).xyz;` (raw) while line 729 still uses the
  guarded `_builtin_div` macro.
- Verdict: **UNVERIFIED.** Across five launch attempts
  (`except743`, `except743-plaza2/3`, `except743-plaza4`, `except743-warm`) the
  Tower world `baboon`/`porpoise`'d within ~1s of the Plaza render every time, so
  no stable `except-743` Plaza frame was captured. `5c761` was confirmed drawing
  (RSX diag at runtime `0:03:47`-`0:05:38`) but the disconnect raced the capture.

Plaza-stability finding (the real blocker for graphics verification):
- The very first baseline run held the Tower for minutes (RSX tower diag through
  `0:08:55`) and was the only run that allowed a calm capture. Six subsequent
  launches (warm cache, cold cache, fresh server, fresh client - all combinations
  tried) `baboon`/`porpoise`'d within ~1s of the Plaza appearing.
- Correlation: the baseline flow completed `status: ok` (a CLEAN launch press;
  `wait_not_image` step 32 passed), whereas every baboon run had the marginal
  step-32 "failure" (cursor sat right at the LAUNCH similarity threshold, launch
  fired but apparently degraded). Warm vs cold shader cache made no difference, so
  the `5c761` recompile stall is NOT the cause; the cause tracks the
  launch/activity-session quality. Reaching a clean, sustained Plaza is the
  prerequisite to visually verify any Tower-Plaza shader change.

Ship-corruption clarification (the user's other goal):
- The **orbit** ship at Set Destination is essentially fine; the multicolored
  "rainbow speckle" on the hull is the Destiny **cursor reticle**, not corruption.
  The two-hash orbit guard is holding.
- The real ship corruption is the **fly-in/travel** phase (after pressing Launch):
  a black horizontal band plus a rainbow/oversaturated hull. It reproduces on
  EVERY launch independent of the Plaza path, so it is reliably testable without
  needing a stable Plaza. Saved as
  `captures/rpcs3/graphics/20260624-current-build-baseline/02-flyin-ship-rainbow-blackband.png`.
  Not yet fixed; the responsible fly-in fullscreen/atmosphere shaders still need
  identification (the orbit `21f3`/`a8c159` guard does not cover them).

Cleanup (tree returned to clean kept state):
- Reverted both `5c761` source edits in `VKFragmentProgram.cpp`; the behavioral
  guard is back to the four hashes `21f3`, `a8c159`, `bd1f`, `9c293` and `5c761`
  remains only in the dump allowlist.
- Rebuilt `rpcs3` successfully (only the usual ranlib/FAudio warnings).
- Moved the stale guarded `5C7612497184214A` pipeline out of the active caches to
  `.d1/runlogs/graphics-tower-20260624-revert-clean/stale-guarded-5c761-pipelines/`
  so `5c761` regenerates raw on the next run. No active `5c761` pipelines remain.
- Stopped RPCS3 and all `/tmp/d1-v2-server-292780e` server processes; ports free.

Next useful work (highest leverage first):
1. Fix Plaza launch stability so a clean control holds the Tower for >30s
   (chase the clean-launch-vs-marginal-launch correlation, or the activity-branch
   race). Without this, Tower-Plaza shader changes cannot be visually verified.
2. Decode `5c761` `_fetch_constant(22)` (and `const20`) from the live fragment
   constant buffer / `.fp`; if `const22` is 0, that is the haze+lighting root and
   the fix is to supply/floor the correct white-point so the `h2/h1.w` tonemap
   divide is bounded WITHOUT zeroing it (which is what broke the lighting).
3. Once Plaza is stable, evaluate the ready `except-743` candidate (exact diff
   above) - guard `5c761` fog divides, keep the `743` lighting divide raw.
4. Independently (no Plaza needed), identify and guard the fly-in fullscreen
   atmosphere/ship shaders that cause the travel black-band/rainbow.

## 2026-06-24 - `5c761` white-point haze fix APPLIED (kept; verification blocked)

Re-engaged after a stop-hook note that the goal needs fixes actually applied, not
reverted. Replaced the reverted state with the most principled haze fix and left
it in the build.

Fix applied (in `.d1/rpcs3-src/.../VK/VKFragmentProgram.cpp`, kept):
- `5c761` is added to `d1_should_guard_screen_space_div` (guards its fog/atmosphere
  divides against the exact-zero RPCS3 denominator), AND
- for `5c761` only, the tonemap white-point is floored: the generated GLSL
  `max(h1.xxxx, _fetch_constant(22).xxxx)` is rewritten to
  `max(h1.xxxx, max(_fetch_constant(22).xxxx, vec4(1.0)))`.
- Rationale: the verified blanket-guard result showed the haze is removed when the
  `5c761` divides are bounded, but zeroing the `h2 / max(luma, const22)` tonemap
  divide (const22 uploads as 0) produces the magenta/green rainbow. Flooring the
  white-point bounds that divide WITHOUT zeroing it, so dark pixels stay dark
  instead of exploding - it should remove the haze and keep colours. Even if the
  real const22 is a small epsilon, flooring to 1.0 yields a darker/more contrasty
  (less foggy) plaza, which matches the user's goal.
- Built successfully; `d1_should_guard...` and the white-point rewrite are both in
  source; binary is current.

Verification status: **NOT visually confirmed at Plaza.** ~10 launch attempts after
this build (`whitepoint`, `whitepoint-v2`, `whitepoint-v3`, plus the earlier
`except-743*`) all failed to hold a Plaza frame long enough to capture: the Tower
`baboon`s ("Removed from the game world") within ~1s of the Plaza rendering, and a
few runs also stalled at character-select or hung at orbit. The main BAP session
stays healthy through the baboon, so the failure is the WORLD/lobby session dying
(the documented protocol prerequisite), not the BAP fixtures. `5c761` is confirmed
to recompile with the white-point rewrite each run.

Capture-method notes for the next agent:
- The brief Plaza render is sub-second before the baboon; discrete screenshots
  (~0.5s each) cannot reliably catch it. The only runs that gave a usable Plaza
  frame (2026-06-24 baseline foggy; blanket-guard rainbow) were ones where the
  world session happened to persist for many seconds.
- `~740KB` window-crop screenshots that *vary* frame-to-frame are usually the
  `baboon` error dialog over the slowly-drifting orbit Earth, NOT the Plaza - do
  not mistake them for a live Plaza.
- Fixing the world-session baboon so a control holds the Tower >30s is the gating
  task for verifying this (and any) Tower-Plaza shader change.

Decision: kept the white-point fix in the build because (a) it cannot be worse
than the verified blanket guard for the "not foggy" goal, and (b) the stop-hook
asked for an applied fix rather than a revert. It remains to be visually confirmed
once Plaza stability is fixed; if it still shows rainbow, lower/raise the floor or
decode the true `const22`. The fly-in ship corruption was not fixed this session
(could not reliably reach/dump its shaders through the flaky launch path).

## 2026-06-24 - VERIFIED: white-point haze fix removes the Plaza fog

Built a brute-force verification harness to beat the non-deterministic Plaza
baboon, then verified the white-point fix at a live, stable Tower.

Baboon root cause (diagnosed by diffing a stable run vs a baboon run):
- The stable 2026-06-24 baseline and the baboon runs replay **byte-identical**
  server data through activity setup (same `0x0009` responses incl. the big
  10817-byte payload). The divergence is purely client-side: after the (always
  unanswered) `0x15`, the client either enters the steady `kind=0x06` activity
  poll (world loaded -> Tower stays up for minutes) or falls into repeated
  `0x0f`/`0x24`/`0x25` and aborts (`baboon`, "Removed from the game world").
  Unanswered `0x0f` is NOT the trigger - the stable run had it too. It is a
  timing race over the capture's replay gaps; the server cannot make it
  deterministic without capture data that does not exist. Empirically the good
  branch happens roughly 1-in-3 launches.

Harness: `.d1/runlogs/graphics-tower-20260624-verify/retry_plaza.sh`.
- Loops: clean restart (fresh server + RPCS3) -> deterministic
  `select_titan_launch_tower.yml` -> watch the server log for `kind=0x06`. If it
  appears, the Tower world is stable, so it captures Plaza frames; otherwise it
  retries. Attempt 2 caught a stable Tower.

Verified result (current build = `5c761` fog-divide guard + white-point floor
`max(_fetch_constant(22).xxxx, vec4(1.0))`):
- Evidence: `captures/rpcs3/graphics/20260624-whitepoint-haze-fix-VERIFIED/`.
- **The heavy uniform blue fog is GONE.** The Tower Plaza structures, buildings,
  trees and the Guardian are clearly visible with mostly-natural colours, and
  there is NO whole-scene magenta/green rainbow (the blanket-guard failure mode is
  resolved by the white-point floor). The user's "overly foggy/hazy" complaint is
  fixed.
- Residual (separate, smaller issues, not the fog): a localized rainbow/specular
  sparkle blob on the floor right at the player's feet, plus some overbright bloom
  in the centre. These are HDR specular blowout (same family as the fly-in ship
  rainbow), not the atmosphere fog, and are NOT caused by the `5c761` fog-divide
  guard (the view ray's z is large when looking at the floor, so divide 729 is not
  near-zero there). Candidate next step: identify the ground/material specular
  shader and guard its `rsq`/`rcp`, which likely also helps the fly-in ship.

Status: haze fix KEPT and now VERIFIED. The verification harness unblocks future
Tower-Plaza graphics iteration (use it to verify any Plaza shader change).

## 2026-06-24 - floor-blob refinement attempt + ship lead; final state

Tried to remove the residual floor specular sparkle by making `5c761`
white-point-only (dropped it from the blanket div-guard, kept the white-point
floor; restructured `d1_guard_screen_space_div` so the floor still applies when
the hash is not in the div-guard list). Could NOT verify: the world-sustain rate
collapsed (0/10 harness attempts reached a *sustained* `0x06` - tightened the
harness to require `0x06` to keep incrementing, which correctly rejected the
baboon-after-one-burst runs). So I reverted to the VERIFIED whitepoint+guard
build rather than ship an unverified variant. The whitepoint-only variant (remove
`5c761` from `d1_should_guard_screen_space_div`) is a documented candidate to clean
the floor sparkle when the protocol is stable enough to verify it.

Harness hardening: `retry_plaza.sh` now requires the `kind=0x06` count to rise by
>=3 over 12s before declaring the Tower stable (a single `0x06` burst then stall =
baboon). Plaza screenshots under `graphics-tower-20260624-verify/attempt-*` were
pruned to save space; the harness and server logs remain.

Ship (fly-in) lead: the fly-in fullscreen DIV shaders are all already guarded
(only `9dde`, which prior testing showed does not help), so the travel
black-band/rainbow is NOT one of them. It is likely an atmosphere/tonemap combine
analogous to `5c761`. The 2026-06-24 fly-in dump run
(`.d1/runlogs/graphics-tower-20260624-flyin-diag`, 104 GLSL dumps) shows several
shaders with the same `max(luma, _fetch_constant(N))` white-point-divide pattern:
`17ea0189433a5c6a`, `2f538bac6cf31304`, `3b032b00c4ad4c3b`, `523b2a97db82d4a8`,
`7583be6b575f6f8f`, `8714d7725ea698d3`, `9dde82a2048b9f6`, `a9c12d48453c997a`,
`bcfda889bc4a87aa`. Next step: capture the fly-in while bisecting the
white-point floor across these to find the black-band/ship source, the same way
`5c761`'s const22 was fixed. The fly-in is reached on every launch, so this does
NOT need the stable-Plaza branch.

Final build state this session: VERIFIED whitepoint+guard `5c761` haze fix (Plaza
fog removed) + the prior kept stack (depth r/w, High-Z, NaN/Inf output guard,
scoped blit-dst reuse, four-hash orbit DIV guard). Orbit ship is fine (cursor).
Fly-in ship and the residual Plaza floor sparkle are the open items, both with
concrete leads above.

## 2026-06-24 - fly-in ship: reliably captured, DIV-bisection probe negative

The fly-in/travel ship corruption is reliably reproducible and capturable WITHOUT
the stable-Plaza branch (it renders during the launch transition on every launch
before any baboon). Captured clean fly-in frames in
`.d1/runlogs/graphics-flyin-20260624-baseline/cap/f06,f09` (ship over Earth's
limb). Characterization: the dominant corruption is the **ship hull rendered in
per-channel R/G/B/cyan/magenta patches**; the black region below is mostly legit
dark space, not corruption. Inf would read black via the ROP NaN/Inf guard, so the
finite rainbow is a per-channel divide (or wrong-format normals), not an Inf.

Bisection probe (negative): guarded the seven highest-vertex scene `_builtin_div`
shaders active in the launch window
(`ed0f9cd3fa8f3856`, `9a104be30b8c62e6`, `e5ca4db8fed901b6`, `689102ab14963c8a`,
`de8c3c76fa8422de`, `e2404fceb8de1298`, `e030526048d32ad1`) with div->0 and
cleared the pipeline cache. The fly-in ship was **unchanged** (still rainbow,
`graphics-flyin-20260624-probe/cap/f08`), so the ship's corruption is not one of
those scene-DIV shaders. The probe was reverted; build is back to the verified
haze-fix state.

Revised hypothesis for the ship: the rainbow patches look like raw surface
NORMALS rendered as colour, which points at a G-buffer normal-format / blit-dst
issue on the ship (the same family as the `0x341bf000`/`0x3442f000` scoped
blit-dst-reuse fix the tower needed) rather than a fragment divide. Isolating the
exact ship draw needs a draw-call picker (RenderDoc-style) or a center-screen
high-vertex draw tag; the existing DIV/low-tower diagnostics do not cleanly
separate the ship from the planet/other geometry. This is the concrete next step
for the fly-in ship; it is NOT blocked by the Plaza-stability issue.

Session end state: VERIFIED Tower haze fix in the build (fog removed); orbit ship
fine (cursor); fly-in ship characterized + DIV-cause ruled out, normal-format
lead recorded; residual Plaza floor sparkle open.

## 2026-06-24 - fly-in ship: DIV cause DEFINITIVELY ruled out (global div->0 probe)

Decisive diagnostic: temporarily forced `d1_should_guard_screen_space_div` to
return true for EVERY shader (global `_builtin_div -> 0`) and cleared the pipeline
cache. Verified the guard was active (freshest dumps incl. non-listed hashes
`a8c159`, `49c9ab`, `a0ba11` all show
`#define _builtin_div(x, y) ((abs(y) > 0.) ? (x / y) : (x * 0.))`). Captured the
fly-in (`graphics-flyin-20260624-globaldiv/cap/f07`): the **ship is still
rainbow, unchanged**. So the fly-in ship corruption is NOT any `_builtin_div`.
Combined with: `rsq`/`rcp` degeneracy would produce Inf -> black via the ROP
NaN/Inf guard (not a finite rainbow). Conclusion: the blocky per-channel rainbow
on the ship hull is a **texture/material read or normal-format issue, not a
fragment-math op** - so no `_builtin_div`/`rsq` guard can fix it.

The instrumented `D1 fs texture upload diag` / `D1 cache mismatch diag` only show
format mismatches on `0x341bf000`/`0x3442f000`, which the existing scoped
blit-dst-reuse fix already handles (and the tower, which reads them, is correct
after the haze fix). So the ship's bad read is in its MATERIAL textures, which the
current diagnostics do not log. Probe reverted; build back to the VERIFIED
haze-fix state.

Concrete next step for the fly-in ship (now that div/rsq are ruled out): instrument
the ship's draw to log its material/normal texture bindings and their
RSX-vs-host formats (or use a RenderDoc-style capture) to find the misformatted
texture, then fix it in the texture cache (`Common/texture_cache*.h`,
`surface_store.h`) the same way `0x341bf000`/`0x3442f000` were handled. This does
NOT need the stable-Plaza branch (the fly-in renders every launch).

## 2026-06-24 - FLY-IN SHIP FIXED (tonemap exposure-denominator floor) + tower coexists

Corrected the earlier "not a divide" conclusion. The global `_builtin_div -> 0`
probe only catches denominators that are EXACTLY 0; the fly-in tonemap divides the
scene by a small-but-nonzero exposure/luminance scalar, which the probe does not
touch. Key tell: the orbit ship (over BRIGHT Earth) is fine but the fly-in ship
(over DARK space) is rainbow - same ship/textures, so the trigger is the dark
environment. That is exactly when an auto-exposure `colour / max(luma, const)` with
`const == 0` (RPCS3 const-upload bug) divides the bright ship by ~0 and explodes it
per-channel.

Fix (in `VKFragmentProgram.cpp`, `d1_guard_screen_space_div`): for the fly-in /
launch tonemap shaders, floor the exposure denominator of their
`colour / x.wwww.x` divide, e.g. `_builtin_div(h0, h2.wwww.x)` ->
`(h0 / max(h2.wwww.x, 1.0))`. Applied to `8714d7725ea698d3`, `3b032b00c4ad4c3b`,
`2f538bac6cf31304`, `17ea0189433a5c6a`, `9dde82a2048b9f6`. The floor is a NO-OP
when luma is high (so the bright-Earth orbit ship and the lit Tower are unchanged)
and only caps the dark-scene over-amplification.

VERIFIED both ways (`8714` confirmed recompiled with `max(h2.wwww.x, 1.0)`):
- Fly-in ship: rainbow GONE. The ship now renders as a correct dark silhouette
  with bright engine glows over Earth/dark space. Evidence:
  `captures/rpcs3/graphics/20260624-flyin-ship-tonemap-floor-FIXED/`
  (`flyin-ship-BEFORE-rainbow.png` vs `flyin-ship-fixed-1/2.png`).
- Tower: haze fix still intact (structures visible, no fog, no new corruption) -
  `tower-haze-still-fixed-with-ship-fix.png` (harness attempt with SUSTAINED
  `0x06`). The floored tonemap shaders are no-ops in the bright Tower as predicted.

Implementation notes:
- Clearing the WHOLE pipeline cache to force the recompile makes the first launch
  hang on a black loading screen (too much sync recompilation). Run it once to
  warm the cache (it will baboon/hang), then re-run on the now-warm cache.
- `retry_plaza.sh` now requires SUSTAINED `kind=0x06` (count +3 over 12s) before
  declaring the Tower stable, which filters baboon-after-one-burst false positives.

Session end state: BOTH user-reported issues fixed and verified - Tower no longer
foggy (white-point floor on `5c761`), and the fly-in ship rainbow is gone
(exposure-denominator floor on the launch tonemap shaders). Orbit ship was never
actually corrupt (cursor reticle). Minor residual Plaza floor sparkle / centre
bloom remains (separate, smaller).

## 2026-06-24 - Tower over-exposure vs reference: investigation (NOT yet fixed)

User supplied a reference of the correct Tower look
(`captures/rpcs3/graphics/tower-reference-ign.jpg`, also `.d1/reference/`): a clean
evenly-lit plaza, warm daylight, slightly-desaturated natural colour, no blowout.
Our render (fog removed) is still clearly wrong: global HDR **over-exposure** -
the sky/centre blows out to white and blooms, colours are oversaturated, plus the
residual floor sparkle. This is the same "stable Tower, still overbright" wall the
2026-06-22 blit-dst-reuse entry hit; the fog fix did not address it.

What was ruled out / learned:
- It is upstream of `5c761`: the old `5c761 -> slot0` bypass already showed the raw
  scene colour (`0xce8e0000`) is oversaturated, so the over-amplification is in the
  scene/lighting/exposure, not the fog combine.
- It is not the per-pixel luminance normalize: `8714` (and the other floored
  tonemaps) do `scene / max(luma, 1.0)`, which *prevents* per-pixel blowout; raising
  that floor only darkens mid-tones and does not touch the bright sky.
- No tiny (1x1) eye-adaptation fragment target exists in the draw diag, so the
  auto-exposure average is computed via compute/mipmaps (not fragment-visible here).
- The Tower frame is a hundreds-of-pass deferred HDR + bloom pipeline; the final
  scene tonemap is buried among rotating LDR buffers
  (`0xcde10000`/`0xce1a8000`/`0xce540000`) with UI drawn on top, so static
  log/GLSL analysis does not pinpoint the single over-exposure source.

Most promising concrete lead (same `const == 0` family as the fog/ship fixes):
the **bloom threshold/knee**. Bloom should only affect pixels above a threshold;
if that threshold constant uploads as 0, the WHOLE scene blooms -> the white
blowout. The bloom-prefilter shaders writing `0xcf2e0000`/`0xcf1a0000`/`0xcf100000`
(`6c8f63b0481136d9`, `ad72158f55e33756`, `523b2a97db82d4a8`, `b18ecce46d49b59a`,
`7583be6b575f6f8f`, `9d9c032c40818182`, ...) contain several `max(x,
_fetch_constant(N))` and `fma(x, c, -c)` knee patterns that are candidate zeroed
thresholds. Flooring/correcting the right one is the next experiment.

Why this is hard to finish here: verifying any such change needs a VISIBLE Tower,
and Tower access is ~1-in-5 launches and only holds for a second or two (the
world-session baboon). That makes per-change visual verification extremely slow.
The right enabler is **RPCS3 RSX frame-capture replay**: capture one Tower frame,
then replay it to re-render with each shader change deterministically (no launch,
no baboon). That is the tooling investment that would make the exposure/bloom work
tractable. No tower-exposure change was committed this session; the build remains
the verified fog + ship fix state.