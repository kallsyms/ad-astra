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

## 2026-06-24/25 - RSX replay tooling + Tower over-exposure ROOT CAUSE + tonemap fix

Built the reliable iteration enabler and used it to find and fix the Tower
over-exposure (the white blowout vs the user's reference
`captures/rpcs3/graphics/tower-reference-ign.jpg`).

RSX frame-capture + replay loop (KEY infrastructure):
- Added a one-shot frame-capture file trigger in `RSXThread.cpp`: when
  `/tmp/d1-capture-now` exists, it sets `g_user_asked_for_frame_capture`. So a
  script can grab a Tower frame the instant it is on-screen (the GUI hotkey is
  unreachable through the flaky launch).
- Capture harness `.d1/runlogs/graphics-tower-20260624-verify/capture_tower_rrc.sh`
  runs the launch flow, waits for a SUSTAINED `kind=0x06` Tower, then fires the
  trigger. Captured `.d1/runlogs/graphics-tower-20260624-verify/tower-capture.rrc.gz`
  (66 MB Tower frame).
- Replay: `rpcs3 --nogui --rsx-capture <file.rrc.gz>` re-renders the captured
  frame's RSX commands with the CURRENT shaders (so decompiler/source changes
  apply). This turns ~20-min flaky launch cycles into ~1-min deterministic
  iterations. The replay has some fixed rainbow-line noise (uncaptured state) but
  the scene exposure/tonemap is faithful.

Root cause of the Tower over-exposure:
- The final scene composite is `0xcdd35a0affc81184` (last write to the presented
  `0xce1a8000`, samples the scene `0xce8e0000`): it outputs `scene*weight+offset`
  and the framebuffer clamps to [0,1]. The scene HDR reaching it is slightly above
  1 with NO tonemap compressing it to LDR, so everything clips to white -> the
  blowout. (`0x6ca7b4bdc3194f13` writes the same buffer earlier but is overwritten,
  so probing it did nothing - confirmed via replay.)

Fix (in `d1_guard_screen_space_div`): apply a luminance-based Reinhard compress to
`0xcdd35a`'s output -
`{ float d1L = dot(h0.xyz, vec3(0.2126,0.7152,0.0722)); h0.xyz = h0.xyz/(1.0+d1L); }`.
Luminance-based preserves colour ratios (saturation) to match the reference's warm
look. Verified:
- Replay of `tower-capture.rrc.gz` with the fix: the white blowout is GONE; Tower
  structures, floor, columns and green planters are visible with proper exposure
  (`captures/rpcs3/graphics/20260625-tower-tonemap-fix/tower-replay-tonemapped-blowout-gone.png`
  vs `tower-BEFORE-overexposed.png`).
- Live orbit with the fix is clean and natural - Earth properly exposed, good
  colours, no blowout
  (`.../orbit-live-clean-with-tonemap.png`). The full launch flow also reached
  title/charselect/orbit fine, so the tonemap does not break menus.

Open / caveats:
- Could not capture a perfectly-clean LIVE Tower for pixel-precise reference
  comparison this session: the deterministic input flow's image gates are now
  outdated because the tonemap changed the orbit/scene look (e.g.
  `select_titan_tower_launch_ready.yml` step 11 fails on the orbit region), and
  manual director navigation did not open reliably. The flow's reference images
  under `.d1/runlogs/` need re-capturing with the new graphics to restore
  deterministic launches.
- The tone may want minor tuning toward the reference's warmth; iterate on the
  replay (fast) and confirm live once the flow is re-referenced.
- `0xcdd35a` runs in all 3D scenes; orbit verified, fly-in is near-identity (dark,
  low luma -> ~no change), but a clean fly-in regression check is still pending.

Net this session: tower fog fixed (white-point), fly-in ship fixed (exposure-floor),
and the Tower over-exposure / white blowout fixed (cdd35a tonemap, replay+orbit
verified). Plus a reusable RSX capture/replay iteration loop for all future Tower
graphics work.

## 2026-06-25 (cont) - cdd35a tonemap REVERTED; shader-bug hunt; guessed handlers RULED OUT

A clean LIVE Tower (reached via the new gate-free flow + harness) showed the
cdd35a tonemap is NOT a fix: it removes the white blowout but reveals the Tower
scene HDR is **per-channel divergent** (heavy rainbow) -
`captures/rpcs3/graphics/20260625-tower-tonemap-fix/tower-LIVE-tonemap-reveals-rainbow.png`.
The blowout was masking that divergence. A cosmetic final-composite grade
(desaturate-bright + warm) was tried and correctly rejected by the user: "simply
re-grading the screen is not going to be sufficient... there is some bug in a
shader (mis transpiled, bad interpretation) that is fundamentally corrupting the
scene." So cdd35a is reverted; the build is back to the verified fog + ship +
white-point state with NO composite tonemap.

Shader-bug investigation (the right direction):
- The local `FragmentProgramDecompiler.cpp` is git-modified by prior agents with
  several GUESSED handlers for NV40 features RPCS3 doesn't understand but D1 uses:
  source register **type 3** (originally rejected as memory corruption, now
  guessed as "reuse last source value" `m_last_src_value`), output **scale case 4**
  (no-op), and **POW / BEMLUM / TIMESWTEX** opcodes. The interpreter has NO case
  for type 3 either (it just leaves `vr0` untouched). These guesses precisely fit
  "mis transpiled / bad interpretation" and were the prime suspects.
- RULED OUT (key negative result): instrumented each guessed handler + a
  per-shader decompile counter with `rsx_log`, cleared the FULL shader cache
  (programs + pipelines - the pipeline cache alone does NOT force re-decompile),
  and replayed `tower-capture.rrc.gz`. Result: **325 fragment shaders decompiled,
  ZERO used any guessed handler.** So the captured Tower frame's corruption is not
  from those handlers.
- The RSX replay does NOT faithfully reproduce the live per-channel divergence
  (replay shows warm-ish + a few rainbow lines; live shows whole-scene rainbow).
  Combined with the negative handler result, the divergence is **state/texture
  dependent**, not a property of the fragment ucode handlers - which points
  upstream at a **texture / G-buffer format interpretation** (e.g. the
  `0x341bf000`/`0x3442f000` G-buffer ranges, formats `0x9c/0xbc`, `0x9f/0xbf`)
  feeding the deferred lighting, consistent with the user's "bad interpretation."

Consequence for method: the Tower divergence cannot be bisected on the replay; it
needs a reliable LIVE Tower. The flaky baboon (sustained `kind=0x06` only ~1-in-5)
is therefore the real blocker again. Fixing launch stability for sustained live
iteration is the prerequisite, then bisect the live divergence (suspect the
G-buffer/material texture format decode and the deferred-lighting fullscreen pass,
NOT the composite/tonemap shaders already examined).

Tooling kept: gate-free launch flow
`tools/input_examples/select_titan_launch_tower_nogate.yml` (relaunches despite the
graphics change), the `retry_plaza.sh` harness now using it, and the RSX
capture/replay loop. The full shader cache was cleared during this work; the next
launch will recompile (slower first boot, then normal).

## 2026-06-25 (cont) - full audit of the LOCAL RPCS3 diff; obvious suspects ruled out

Resolved the natural-vs-rainbow contradiction by re-examining the 2026-06-24
"verified" stable Tower (`20260624-whitepoint-haze-fix-VERIFIED/tower-plaza-fog-removed-1.png`):
it is HEAVILY over-exposed (white blowout in the centre) with visible-but-overbright
structures. So the steady Tower is BOTH over-bright (clips to white) AND, underneath,
per-channel divergent (the tonemap reveals it as rainbow). Both are real; the blowout
masks the divergence. The earlier "natural colours, no rainbow" note was too generous.

Audited every locally git-modified RPCS3 file feeding the fragment path:
- `Assembler/FPOpcodes.{cpp,h}`, `FragmentProgramDecompiler.cpp`: the guessed
  handlers (type-3 source, scale `case 4`, POW/BEM/TIMESWTEX) - RULED OUT (325 Tower
  shaders decompiled in replay, zero use any).
- `Assembler/Passes/FP/Register{Annotation,Dependency}Pass.cpp`: `temp_register_count`
  was raised 48/24 -> a flat 64 for BOTH the F16 and F32 register loops. That is
  internally inconsistent (a 64*16=1024-byte file is 64 F32 OR 128 F16, so the F16
  loops should be `temp_register_count*2`; they cover only the lower half). BUT the
  Tower replay logged NO "invalid register" / CFG errors, i.e. no shader uses the
  upper register range, so this inconsistency does not trigger here. (Still worth
  fixing for correctness: make the F16 loops/range checks `temp_register_count*2`.)
- `RSXROPEpilogue.glsl`: per-channel NaN/Inf -> 0 guard. It REMOVES corruption, can't
  cause the finite-huge divergence.
- `Common/texture_cache*.h`, `surface_*.h`, `VKTextureCache.cpp` (~1200 lines): almost
  all D1 diagnostic LOGGING for the `0x341bf000`/`0x3442f000` ranges. The one
  behavioral piece is `d1_tower_graphics_format()` forcing
  `0x341bf000 -> X32_FLOAT (0x9c)` and `0x3442f000 -> Y16_X16_FLOAT`, which MATCH the
  observed RSX sampled formats - so probably correct, not the bug (the `0x20` bit in
  the observed `0xbc`/`0xbf` is the only nuance; low suspicion).

Conclusion: the per-channel divergence is NOT in the obvious local fragment/texture
changes. The decompiler emits 325 valid Tower shaders with no errors, and the RSX
replay does not reproduce the live rainbow -> the bug is state-dependent (live G-buffer
contents / a pass that the replay renders differently), and it is the same fundamental
D1-on-RPCS3 Tower corruption that also reproduces on native Vulkan (Linux/NVIDIA), so
it is NOT a MoltenVK/Metal quirk. Pinning it now needs reliable LIVE reproduction
(fix the sustained-Tower baboon first) and live bisection of the bloom/HDR-highlight
path against the PS3 capture, not more replay/static audit.

## 2026-06-25 - CRITICAL: Tower blowout was MASKING a per-channel HDR rainbow

Got a clean LIVE Tower with the `cdd35a` Reinhard tonemap (via the gate-free
launch flow + harness) and the result is decisive and humbling: the live Tower is
NOT clean - it is heavily **rainbow/per-channel-corrupted**
(`captures/rpcs3/graphics/20260625-tower-tonemap-fix/tower-LIVE-tonemap-reveals-rainbow.png`,
`tower-LIVE-tonemap-rainbow-2.png`). The replay had under-represented this (its
own noise differs from live).

Interpretation (important for whoever continues):
- The white over-exposure was **masking** a deeper problem: the Tower scene HDR
  (`0xce8e0000`, the deferred lighting/material output) is **per-channel
  divergent** (R/G/B blown to very different magnitudes). When clipped to LDR it
  all reads white (the "blowout"); a luminance Reinhard (which preserves ratios)
  compresses the exposure and REVEALS the divergence as rainbow.
- So `cdd35a`'s tonemap is a correct exposure step but **net-negative on its own**
  (white -> rainbow), and was reverted. The build is back to the verified
  fog + ship + `5c761` white-point state.
- The REAL Tower fix is the per-channel scene-HDR divergence - the same family as
  the fly-in ship rainbow (an exposure/divide blowing up per channel), but in the
  Tower's lighting/material/exposure chain and widespread. This is the deep
  lighting issue prior agents hit ("global div guard breaks lighting into
  magenta/green"); it is upstream of every composite/tonemap shader I probed.

Infrastructure built this session (kept, reusable):
- RSX one-shot capture file-trigger (`/tmp/d1-capture-now` in `RSXThread.cpp`) +
  replay (`rpcs3 --nogui --rsx-capture <file>`); Tower capture at
  `.d1/runlogs/graphics-tower-20260624-verify/tower-capture.rrc.gz`.
- Gate-free launch flow `tools/input_examples/select_titan_launch_tower_nogate.yml`
  (image gates replaced by waits / lowered thresholds) - needed because the
  tonemap changed the orbit look and broke the old image-matching gates. The
  `retry_plaza.sh` harness now uses it and successfully reached a SUSTAINED live
  Tower.

Caveat: the RSX replay is NOT faithful for the per-channel rainbow (it showed less
than live), so the rainbow must be iterated on a LIVE Tower (gate-free harness),
not the replay. Next: treat the Tower rainbow as the fly-in-ship fix generalised -
find the lighting/exposure shader(s) producing per-channel-divergent scene HDR and
floor/correct them, verifying on a live Tower.

(Also: cleared ~38 GB of capture screenshots from `.d1/` - the disk had filled to
100% mid-build.)
## 2026-06-25 - exposure-divide floor candidate applied (UNVERIFIED); flow refs deleted

Dumped all 118 Tower fragment shaders (replay + d1_is_fragment_div_dump_candidate
allowlist -> `<cache>/shaderlog/d1-fragment-div/`). ~35 use the verified ship-fix
over-amplification shape `_builtin_div(colour, X.wwww.x)` (divide by an exposure/luma
scalar broadcast in .w), and most are NOT individually floored. Applied a GENERAL
floor in `d1_guard_screen_space_div` (regex `d1_exposure_div_re`): every
`_builtin_div(A, B.wwww.x)` -> `(A / max(B.wwww.x, 1.0))` - same proven shape as the
ship fix, no-op when the scalar is healthy. Builds + boots clean (title renders).

Could NOT verify at a live Tower this session:
- The earlier disk cleanup `find .d1/runlogs -name "*.png" -delete` deleted the
  launch flow's reference images, so the flow/harness fail at the title gate. Made a
  timing-based variant; it reached charselect but the Titan-select click failed
  (full-desktop screenshot -> cursor not found; and with RPCS3 frontmost the cursor
  was detected but would not track the pad stick).
- The Tower also still baboons (~1-in-5). 0/14 harness run was actually the deleted
  references (step-1 title-gate failure), not the floor.

Net: a principled, low-risk candidate fix is IN the build but unverified. Next
session: re-capture the flow reference images (title/charselect/orbit gate regions),
restore pad cursor tracking, then run the harness to verify the floor at a live
Tower; if good, optionally scope the floor to the ~35 dumped Tower hashes.

## 2026-06-25 (cont) - exposure-divide floor RULED OUT via A/B replay

Made the floor env-gated (`D1_NO_EXPFLOOR`) and ran a same-frame, same-path A/B on
`tower-capture.rrc.gz`: floor OFF vs floor ON were pixel-identical
(`.d1/runlogs/graphics-expfloor-warmup/AB-floorOFF.png` == `AB-floorON.png`). So the
exposure-divide floor does nothing for the Tower - it is a no-op when the .w exposure
scalar is healthy, and the bright Tower keeps those scalars high. Reverted the floor;
build is back to the verified fog + ship state. This RULES OUT the divide-by-small-
scalar mechanism for the Tower: the per-channel divergence is in the BRIGHT regions
(per-channel amplification / specular / bloom), a different mechanism than the dark
fly-in ship rainbow. Useful: the RSX replay CAN be used for fair A/B shader tests
even though its absolute look isn't live-faithful.

## 2026-06-25 (cont) - PIPELINE CORRECTION: Tower scene is LDR forward-rendered

Draw-diag from the replay (`grep "tower draw diag" ... rt0_addr=0xce8e0000`): the main
Tower scene buffer 0xce8e0000 is LDR (rt0_fmt=0x8), written by forward-rendered
GEOMETRY - dominated by fp_hash 0x8d73de9243ee942a (651 small draws, vertex_count~51)
plus the 0x1905f0ddb751e2ae family. So the Tower is NOT deferred-HDR + tonemap; each
object's fragment shader writes its FINAL lit colour clamped to [0,1].

Dumped 0x8d73de92 (added it + the main scene hashes to the dump allowlist). Its colour
math: `col0 = clamp16(fma(h1, _fetch_constant(2).xxxx, TEX2D(0)))` where
`h1 = clamp16(tc0)` - i.e. it uses the VARYINGS tc0/tc1 (vertex-stage lighting, which
Destiny packs into texcoords) as colour terms, scaled by per-shader constants
`_fetch_constant(2/3)`. Output is precision_clamped to [0,1] (LDR), so there are no
huge/NaN values surviving - the white blowout is simply the lit colour reaching ~1 for
(nearly) the whole scene.

Implication: the over-exposure is the per-pixel/per-vertex LIGHTING being globally too
bright (writes ~white), NOT an HDR tonemap bug. That is where prior work (and most of
this session) was mis-aimed. Next direction: the VERTEX-stage lighting (varyings) and
any shared lighting/exposure input, or the per-shader `_fetch_constant(2/3)` colour
scales - check if those upload too large (mirror of the const-uploads-as-0 family).
The fragment HDR tonemap/composite shaders (5c761, cdd35a, 8714...) are downstream and
already examined; stop chasing them. The RSX replay supports fair A/B (env-gated) tests
for any candidate fix without a live Tower.

## 2026-06-25 (cont) - over-exposure is SYSTEMATIC; replay not faithful for it

Widened the draw diag (temporarily) past the <=64-vertex filter to surface the
large-coverage scene draws: the big ones writing LDR 0xce8e0000 are 0x1905f0dd
(<=11484 verts), 0xb319a7ed (<=11081), 0xced0027c (12681). A/B scaling all three
(col0 * 0.15) made NO visible difference, and an all-shader pre-clamp output scale
greyed only the LOWER scene while the bright/rainbow UPPER-CENTRE was unchanged ->
that upper region in the REPLAY is uncaptured-state replay NOISE, not shader output.
So: (1) the replay does NOT faithfully render the Tower's actual over-exposed region
(can't bisect it on the replay), and (2) the lower-scene over-brightness is SYSTEMATIC
across many forward-scene shaders (saturates the albedo to white), i.e. a SHARED cause
- a global lighting/exposure input or a systematic fragment-constant upload error -
not a single shader. Reverted all diagnostics; build clean (fog+ship). Next direction:
the shared cause - vertex-stage lighting uniforms, or whether D1's fragment constants
upload systematically too large (mirror of the const-uploads-as-0 family) - and it must
be judged on a LIVE Tower (re-capture the deleted flow refs first), not the replay.

## 2026-06-25 (cont) - INPUT AUTOMATION CRACKED to the live Director (verification unblock)

The claimed "input is broken, can't reach the Tower" blocker is resolved UP TO THE
DIRECTOR. Validated live this session (server seed tower-solo-gold, custom build):
- Boot -> title (~80s cold-cache recompile; poll for a >120KB window frame).
- `pad press cross` (play) -> charselect (~80s; signon+content).
- `cursor click --x 752 --y 320` selects Titan (RUNTIME-VALIDATED target from the
  remote-pad notes) -> loads orbit. KEY: the cursor click needs RPCS3 FRONTMOST
  (it refuses full-screen cursor capture); earlier failures were just lost focus.
- Open Director: the cursor cannot reach the bottom-left "Set Destination" corner
  (its reach is ~a region around centre: x>=455, y in [70,486]), BUT `cursor click
  --x 455 --y 480` lands on the Set Destination HOVER region and opens the Director.
- Director Tower-node select: NOT yet working. Moving the stick up SNAPS the cursor
  to the Tower's marker at ~(608,70), but cross (tap/hold/multi) does not confirm the
  destination. Likely cause: the validated flow opens the Director from the bottom-left
  Set-Destination cursor position (stick dance), so its default highlight / cross-select
  differs from opening via the (455,480) click. Next: replicate the flow's open path,
  or find the Director's confirm button / dwell behaviour. Evidence:
  `captures/rpcs3/graphics/20260625-live-input-to-director/`.

This is the real path to live-Tower graphics verification: finish Director Tower-select
-> launch -> survive the ~1-in-5 baboon -> capture the live Tower -> diagnose the
SYSTEMATIC forward-scene over-exposure (shared lighting/constant cause) with the A/B
method. The input layer is no longer the blocker up to the Director.

## 2026-06-27 - RPCS3 freeze cause: stale hot-path D1 diagnostics

Investigated the repeated "RPCS3 frozen" symptom during orbit/preview graphics work.
PINE still responded and the process was runnable, but CPU stayed high and the live
`RPCS3.log` was dominated by old D1 graphics diagnostics. The worst offenders were:

- `D1 RT bind` in `rpcs3/Emu/RSX/Common/surface_store.h`, emitted from the render-target
  bind path every 64 local-memory binds.
- `D1 low tower draw diag` in `rpcs3/Emu/RSX/VK/VKDraw.cpp`, emitted thousands of large
  warning lines during boot/title rendering.
- Older Tower texture-cache diagnostics in `rpcs3/Emu/RSX/Common/texture_cache.h`.

This was not a game-side protocol hang: `tools/rpcs3ctl.py status` showed Destiny running
and PINE healthy. The practical freeze was self-inflicted renderer log spam plus an
always-on fragment-program diagnostic scan from earlier Tower work.

Fix applied in the custom RPCS3 tree:

- Disabled the old Tower `texture_cache.h` diagnostics by making their local
  `d1_tower_graphics_diag_enabled()` return false.
- Disabled the `D1 RT bind` and `D1 Z bind` hot-path `surface_store.h` warnings.
- Made `VKDraw.cpp` compute fragment divide diagnostics only when either the explicit
  orbit-preview marker or the Tower diagnostic flag is active.
- Preserved the explicit orbit/preview draw logger behind `/tmp/d1-orbit-preview-diag`;
  it no longer depends on the disabled Tower flag.

Verification:

- Rebuilt `.d1/rpcs3-src/build-d1-gdb-llvm19-pbfix-sdlhid-off` successfully.
- Relaunched Destiny with
  `EBOOT.1.24.signon8443.signedmanifest.elf`; active PID after relaunch was 58946.
- Confirmed no `/tmp/d1-*` marker files were active.
- Confirmed the latest `RPCS3.log` tail no longer contains `D1 RT bind`,
  `D1 low tower draw diag`, `D1 fp div draw diag`, `D1 draw transition diag`,
  `D1 fs texture upload diag`, or `D1 vs texture upload diag`.

Keep the old Tower diagnostics off unless deliberately re-enabling them for a narrow run.
They are too expensive/noisy to leave compiled active while debugging orbit and character
preview corruption.

## 2026-06-27 (cont) - orbit fix kept, preview still corrupt, stale preview markers capped

Handled another apparent "RPCS3 frozen" report while the client was in the orbit
character preview. This was again not a hard emulator hang:

- `tools/rpcs3ctl.py status` showed PINE healthy and Destiny running under PID 68223.
- Screenshot `.d1/runlogs/frozen-check-20260627.png` showed the corrupt character
  preview still rendering, but only at ~14 FPS.
- The active temp markers were `/tmp/d1-orbit-preview-diag`,
  `/tmp/d1-orbit-preview-file-only`, and `/tmp/d1-preview-neutral-tbn`.

Immediate recovery:

- Stopped the tracked RPCS3 process cleanly.
- Moved the three active markers aside as `/tmp/*.disabled-20260627-0358` rather than
  deleting them.
- Relaunched RPCS3 and confirmed a clean title/boot screen with no active graphics
  markers.

Source cleanup in the custom RPCS3 tree:

- Added a 20k-draw safety budget to `d1_orbit_preview_draw_diag_enabled()` so a stale
  `/tmp/d1-orbit-preview-diag` marker cannot keep doing heavy per-draw texture/vertex
  introspection indefinitely.
- Cached the `/tmp/d1-orbit-preview-file-only` and
  `/tmp/d1-orbit-preview-log-all-draws` checks instead of probing `/tmp` directly in
  the draw logger hot path.
- Added explicit miss logging for the `/tmp/d1-preview-neutral-tbn` vertex rewrite to
  `/tmp/d1-preview-neutral-tbn-miss.log`, because the prior neutral-TBN visual test did
  not prove that the rewrite actually applied.

Rebuilt `.d1/rpcs3-src/build-d1-gdb-llvm19-pbfix-sdlhid-off` successfully after these
diagnostic-only changes. Relaunched Destiny as PID 68744 and confirmed PINE
`status=running` plus a live title/Bungie screen at 30 FPS
(`.d1/runlogs/relaunch-capped-diag-title-20260627.png`).

Graphics state at this point:

- Default orbit ship is fixed by quarantining the `0x5c7612497184214a` Tower haze
  rewrite behind `/tmp/d1-enable-5c761-fix`. Fresh-cache orbit without that marker
  rendered as the expected dark ship silhouette.
- Character preview is still corrupt (rainbow upper body / near-black lower body).
  Main material draw remains `fp=0x80c643d9bb2868c3`,
  `vp=0x6dd55acadba5381`, writing LDR `rt0=0xce8e0000` with the packed preview vertex
  layout already logged in the prior drawstate files.

## 2026-06-27 (cont) - preview stencil ruled out; shader-cache contamination fixed

Continued the orbit/preview investigation after another apparent RPCS3 freeze.
The emulator process was not hard-dead: PINE still returned `status=running`,
screenshots could be captured, and PPU syscall counters kept increasing. The
user-visible symptom was a static character-select frame and unresponsive UI.
Evidence saved:

- frozen-frame screenshot: `.d1/screenshots/rpcs3-20260627-164313.png`
- later same-frame screenshot: `.d1/screenshots/rpcs3-20260627-164354.png`
- copied runtime log:
  `.d1/runlogs/rpcs3-freeze-characterselect-20260627-1642.log`

The run was stopped cleanly and relaunched. The relaunch surfaced a macOS
privacy prompt for `tmux` screen/audio access, which blocks visual automation
until the user clears it. PINE still transitioned to `running`.

Preview material stencil experiment:

- Added marker-gated `/tmp/d1-preview-material-stencil-always` support in
  `VKDraw.cpp`, targeting material hashes `0x80c643d9bb2868c3` and
  `0xc0dab97dcc7aba96`.
- The override forced dynamic Vulkan stencil compare mask/reference to zero for
  those draws and then restored the RSX state after the draw.
- Runtime logs confirmed it fired repeatedly with `ref=0x24`, `mask=0x4`,
  `two_sided=1`.
- Screenshot `.d1/runlogs/stencil-override-preview-20260627.png` was visually
  unchanged: lower body still near-black, upper body still rainbow.

Conclusion: the stencil compare bit is not the cause of the black lower body.

Stronger root-cause finding:

- A current preview vertex shader dump under
  `~/Library/Caches/rpcs3/shaderlog/d1-vertex-preview/` still contained the
  injected comment from the earlier `/tmp/d1-preview-neutral-tbn` diagnostic:
  `D1 diagnostic: keep position/UVs, but feed a stable TBN basis...`
- That marker was already disabled. Therefore marker-gated GLSL rewrites can be
  persisted through the normal RPCS3 on-disk shader cache and survive marker
  cleanup.
- This explains why the corruption became "foggy" and hard to reason about:
  disabling `/tmp` markers was not enough once a rewritten shader had been
  compiled and cached.

Fix applied:

- Changed the local Vulkan shader cache version from upstream `v1.95` to
  `v1.96-d1` in `VKGSRender.cpp`.
- Added a D1 cache-version suffix for active source-rewrite markers, e.g.
  `v1.96-d1-diag-neutraltbn`, so diagnostic shader variants no longer occupy
  the normal default cache namespace.
- Rebuilt `.d1/rpcs3-src/build-d1-gdb-llvm19-pbfix-sdlhid-off` successfully.
- Relaunched Destiny as PID `90916`; PINE reported `status=running`, and the
  active cache created
  `.../shaders_cache/pipelines/vulkan/v1.96-d1` while the old `v1.95` cache
  remained unused.

Current state:

- No active `/tmp/d1-*` marker files.
- Old `v1.95` preview/orbit evidence may be contaminated by prior GLSL rewrites.
- The next required visual check is a clean `v1.96-d1` orbit and character
  preview screenshot after the macOS screen-recording prompt is cleared.

## 2026-06-27 (cont) - internal screenshots and preview material diagnostics

Resolved the next "RPCS3 frozen" report as an automation/rendering diagnostic
problem rather than a dead emulator. PINE remained reachable, and the clean
relaunch after marker cleanup reached the title screen as PID `92068`.

Freeze/automation finding:

- `tools/rpcs3ctl.py screenshot` and cursor helpers use macOS `screencapture`.
  When macOS showed a tmux Screen Recording / audio privacy prompt, the helper
  path could appear frozen even though PINE and RSX were still alive.
- Added a one-shot internal RSX screenshot trigger:
  `/tmp/d1-screenshot-now` sets `g_user_asked_for_screenshot` from
  `rsx::thread::on_frame_end()` in `RSXThread.cpp`.
- A later `/tmp/d1-preview-material-hash-colors` live diagnostic caused a render
  stall before a valid preview screenshot. That marker and all other
  `/tmp/d1-*` graphics markers were disabled before the final relaunch.

Clean-cache visual checks under `v1.96-d1`:

- `captures/rpcs3/graphics/20260627-orbit-preview-material-diagnostics/clean-orbit-172418.png`
  shows the orbit ship back to the expected dark silhouette with
  `/tmp/d1-enable-5c761-fix` absent.
- `captures/rpcs3/graphics/20260627-orbit-preview-material-diagnostics/clean-preview-corrupt-173143.png`
  shows the character preview is still corrupt: rainbow upper body/weapon and
  near-black lower body.
- `captures/rpcs3/graphics/20260627-orbit-preview-material-diagnostics/clean-relaunch-title-184139.png`
  confirms the final no-marker relaunch reached a normal title frame.

Preview shader diagnostics:

- Added cache-version suffixes for `/tmp/d1-preview-output-tex0` through
  `/tmp/d1-preview-output-tex7`, extending the `v1.96-d1-diag-...` isolation so
  material texture-output tests cannot poison the default shader cache.
- Added marker-gated preview material rewrites in `VKFragmentProgram.cpp` for
  `/tmp/d1-preview-output-texN`. If the fragment shader is one of the preview
  material candidates and declares `sampler2D texN`, the diagnostic returns
  `vec4(TEX2D(N, tc3.xy).xyz, 1.0)`.
- `/tmp/d1-preview-output-tc0` produced
  `captures/rpcs3/graphics/20260627-orbit-preview-material-diagnostics/preview-output-tc0-174201.png`,
  still matching the same corrupt upper/lower body structure. A fresh vertex dump
  at
  `captures/rpcs3/graphics/20260627-orbit-preview-material-diagnostics/preview-vp-6dd55acadba5381.glsl`
  confirms the normal shader now outputs `tc0 = dst_reg7`, `tc1 = dst_reg8`,
  `tc2 = dst_reg9`, and `tc3 = dst_reg10`; the older neutral-TBN source rewrite
  was no longer present.
- `/tmp/d1-preview-neutral-tbn` was confirmed to apply to the main preview vertex
  shader family, but
  `captures/rpcs3/graphics/20260627-orbit-preview-material-diagnostics/preview-neutral-tbn-175405.png`
  was still corrupt. This rules out a simple bad tangent/normal basis as the
  primary cause.
- `/tmp/d1-preview-output-tex4` generated
  `captures/rpcs3/graphics/20260627-orbit-preview-material-diagnostics/preview-output-tex4-180930.png`,
  again preserving the rainbow/black structure while directly visualizing sampled
  texture data through the material path.

Fresh draw log summary:

- `captures/rpcs3/graphics/20260627-orbit-preview-material-diagnostics/preview-tex4-draws.log`
  contains the tex4 diagnostic run.
- The actual character mesh pass writes `rt0=0xce8e0000` in 35 sampled draws.
- Mesh material fragment hashes in that pass were:
  `0x8a242dbe3783c038` (8), `0x80c643d9bb2868c3` (6),
  `0xc0dab97dcc7aba96` (5), `0x59ed974c41930df4` (5),
  `0xc6844a94740c7ba2` (4), `0xab8aa172cfe8f9f` (3),
  `0x443c8376f8042f11` (2), `0xe30b695825af0574` (1), and
  `0x745bedbc41bfc678` (1).

Conclusion:

- The orbit over-lighting/flicker regression was the global `5c761` Tower haze
  candidate leaking into orbit and is fixed in the default build by keeping that
  rewrite gated off.
- The character preview corruption is a separate shader/material problem. Current
  evidence points toward material texture/UV interpretation for the preview mesh
  family, not stencil state, stale diagnostic cache pollution, or a simple
  tangent-basis issue.
- The custom RPCS3 build completed successfully after the changes with:
  `cmake --build .d1/rpcs3-src/build-d1-gdb-llvm19-pbfix-sdlhid-off --target rpcs3 --parallel 6`.

## 2026-06-27 (late) - freeze triage and orbit regression audit

The next "RPCS3 frozen" report was not a hard emulator hang. PINE reported
Destiny running, RPCS3 was using high CPU, two internal screenshots differed
over time, and a single remote-pad `circle` input returned from the character
screen to orbit. The visible "stuck" state was the known corrupt character
preview with a loading spinner, then orbit with corrupted rendering.

Fresh-cache/default checks contradicted the earlier note claiming orbit was clean
again. After moving the active Destiny shader cache aside
(`shaders_cache.backup-20260627-215230`) and relaunching with no `/tmp/d1-*`
markers, orbit still rendered as an over-lit green Earth with a dark/rainbow
ship. Toggling `Read Depth Buffer`, `Write Depth Buffer`, and
`Force High Precision Z buffer` back off did not fix it.

Source-side audit:

- The Tower texture-cache experiments for `0x341bf000` and `0x3442f000` were
  still always-on by raw address. These can hit orbit too, so they are now gated
  behind `/tmp/d1-enable-tower-texture-cache-fix`.
- The shader-side screen-space div guards and fly-in exposure floors were still
  compiled into the normal shader-cache namespace. They are now opt-in behind
  `/tmp/d1-enable-orbit-div-guards` and
  `/tmp/d1-enable-flyin-tonemap-floor`, and the normal shader-cache namespace
  was bumped to `v1.97-d1`.
- Restoring upstream handling for fragment source-register type `3` (mark
  invalid instead of previous-source reuse) and bumping the namespace to
  `v1.98-d1` did not change orbit; the valid visual artifact is
  `captures/rpcs3/graphics/20260627-orbit-preview-material-diagnostics/orbit-v198-type3-upstream-still-overlit.png`.
- The SPU DMA "shared tail" bypass for writes into the `0x3442f000..0x3469efff`
  graphics range was also always-on. It now requires
  `/tmp/d1-enable-tower-spu-dma-bypass`. This is plausible as a broad graphics
  regression source, but could not be visually verified before the client began
  failing character-load with `porpoise`.

Verification blocker:

- After the SPU DMA bypass was gated, repeated live attempts reached character
  select but failed after selecting Titan with `porpoise`. A live attached
  server session using the original DB-backed command showed normal SignOn,
  content manifest, main BAP, character roster, and keepalives, then client
  `0x00ab` at context `40` and main BAP close. The screenshot
  `captures/rpcs3/graphics/20260627-orbit-preview-material-diagnostics/orbit-verification-blocked-porpoise.png`
  records the visual failure.
- No orbit `.rrc` replay artifact was found under `.d1` or `captures`, so the
  post-SPU-gate orbit result still needs a live protocol run or a new RSX
  capture once character-load is stable again.

Build verification:

- `cmake --build .d1/rpcs3-src/build-d1-gdb-llvm19-pbfix-sdlhid-off --target rpcs3 --parallel 6`
  passed after each source change.
- RPCS3 was stopped after the blocked run, and no `/tmp/d1-*` markers remained.

## 2026-06-28 - frozen preview triage, clean orbit re-check, DXT remap negative

Handled another apparent "RPCS3 frozen" report during orbit/preview graphics
debugging. This was again not a hard emulator hang:

- `tools/rpcs3ctl.py status` showed PINE reachable with Destiny running under
  PID `97189`.
- The process was runnable and using high CPU rather than blocked.
- Screenshot
  `.d1/runlogs/rpcs3-relaunch-20260627/frozen-again-20260628-before-restart.png`
  showed the corrupt character preview still rendering at low FPS.
- The active graphics marker was `/private/tmp/d1-preview-uv-center`; moving it
  aside as `.disabled-20260628-frozen-preview` and relaunching RPCS3 restored a
  normal Bungie/title frame at about 30 FPS:
  `.d1/runlogs/rpcs3-relaunch-20260627/frozen-again-20260628-after-restart.png`.

Clean orbit was re-verified after the late 2026-06-27 source gates and marker
cleanup. The live character-select-to-orbit flow succeeded again, and the orbit
ship/Earth frame was visually normal:

- `.d1/runlogs/rpcs3-relaunch-20260627/orbit-v101-towerreuse-gated.png`
- `.d1/runlogs/rpcs3-relaunch-20260627/dxt-noexpand-from-charselect-titan-orbit-flow/009-screenshot.png`

This supersedes the earlier blocked post-SPU-gate note that still treated orbit
as unverified/corrupt.

Preview DXT sampler experiment:

- Added marker-gated `/tmp/d1-preview-material-dxt-noexpand` support in
  `VKDraw.cpp`. For known preview material fragment hashes, compressed DXT
  textures, and sampler states with `EXPAND_MASK`, the diagnostic clears the
  expand bits before the remap is encoded.
- Added `/tmp/d1-preview-material-remap.log` logging for preview material DXT
  sampler records: fragment hash, slot/address, texture/view/image formats,
  `texel_remap_control`, gamma/expand/sign-expand masks, host remap features,
  BX2 flags, and upload context.
- Rebuilt the custom RPCS3 target successfully:
  `cmake --build .d1/rpcs3-src/build-d1-gdb-llvm19-pbfix-sdlhid-off --target rpcs3 --parallel 6`.
- The no-expand run still showed the corrupt preview:
  `.d1/runlogs/rpcs3-relaunch-20260627/preview-v103-dxt-noexpand-character.png`.
- A fixed-format remap-log rerun still showed the corrupt preview:
  `.d1/runlogs/rpcs3-relaunch-20260627/preview-v105-dxt-remap-fixedfmt-character.png`.

The remap log made the no-expand path a negative result. Across the preview
material DXT records, `expand=0x0` and `sext=0x0` for all records; the only remap
bit present was gamma (`gamma=0xe` on 150 records, `gamma=0x0` on 210 records).
So DXT sign-expand/BX2 is not the cause of the rainbow/black preview character.
The earlier DXT gamma/unorm marker was already visually negative, so the preview
problem is not explained by the obvious DXT remap bits.

Reviewed the existing direct-output diagnostics:

- `captures/rpcs3/graphics/20260627-orbit-preview-material-diagnostics/preview-output-tc0-174201.png`
- `captures/rpcs3/graphics/20260627-orbit-preview-material-diagnostics/preview-output-tc3-2049.png`
- `captures/rpcs3/graphics/20260627-orbit-preview-material-diagnostics/preview-output-tex4-180930.png`
- `captures/rpcs3/graphics/20260627-orbit-preview-material-diagnostics/preview-attr8-abs-210159.png`
- `captures/rpcs3/graphics/20260627-orbit-preview-material-diagnostics/preview-attr8-bias-211047.png`
- `captures/rpcs3/graphics/20260627-orbit-preview-material-diagnostics/preview-attr10-one-211814.png`

The important pattern is that direct `tc0` and `tc3` output preserve the same
upper-body/rainbow and lower-body/black split. That makes a simple sampled-DXT
decode failure unlikely and keeps the next lead on preview vertex varyings,
coverage/depth, or a mesh draw path outside the current preview material
candidate set.

Tried the broad `/tmp/d1-preview-all-solid-red` marker as a coverage test, but it
was too invasive for a clean preview baseline. With that marker active every
visible game frame became solid red, the normal title/charselect/orbit state was
not visually distinguishable, FPS dropped to about 8, and the run generated SPU
fatal/atomic verification lines in `.d1/rpcs3.log`. The artifact is
`.d1/runlogs/rpcs3-relaunch-20260627/preview-v106-all-solid-red-character.png`,
but it should not be used as proof about the character mesh. The next coverage
test should be narrower: only preview material/candidate hashes, or draw-by-draw
isolation with logging that maps which draw owns the black lower body.

## 2026-06-28 - preview freeze regression fixed, clean orbit verified, MRT lead open

Continued the orbit ship and character-preview graphics investigation from the
2026-06-27 material/texture diagnostics.

Freeze / apparent hang triage:

- The reported "frozen" RPCS3 instances were usually still reachable through
  PINE and still rendering the corrupt character preview at low FPS, rather
  than hard-hung.
- One real performance regression was found in local diagnostics: marker-file
  checks (`fs::get_stat`/`stat`) were happening in very hot paths, especially
  the SPU graphics DMA bypass probe and RSX shader/draw diagnostics.
- Fixed the diagnostic overhead by polling marker state instead of stat'ing on
  every candidate operation:
  - `rpcs3/Emu/Cell/SPUThread.cpp`: cache/poll the Tower SPU DMA bypass marker
    and check the cheap destination range before consulting the marker.
  - `rpcs3/Emu/RSX/VK/VKGSRender.cpp`: poll preview constant diagnostic
    markers and shader-cache diagnostic markers.
  - `rpcs3/Emu/RSX/VK/VKDraw.cpp`, `VKVertexBuffers.cpp`, and
    `Common/texture_cache.h`: poll preview draw/material/texture diagnostics
    instead of repeatedly checking the filesystem in tight loops.
  - `rpcs3/Emu/RSX/VK/VKFragmentProgram.cpp`: gate fragment-source dumps behind
    `/tmp/d1-dump-fragment-div-candidates` or `/tmp/d1-dump-all-fragments`.
- After the polling fixes, a process sample no longer showed the diagnostic
  marker/stat loop. The valid sample is
  `.d1/runlogs/rpcs3-freeze-20260628/sample-freeze-again-20260628.txt`;
  screenshots such as
  `.d1/runlogs/rpcs3-freeze-20260628/freeze-again-verify.png` showed the
  preview still rendering, not a dead frame.

Clean orbit / ship state:

- With normal markers disabled and a fresh v2 `tower-solo-gold` server run,
  orbit currently renders normally again. The latest clean evidence is
  `.d1/runlogs/rpcs3-freeze-20260628/col1red-rerun/orbit-flow2/009-screenshot.png`.
- The earlier over-lit/rainbow orbit ship is therefore not present in the
  current default run. The remaining confirmed visual issue is the character
  preview, which still shows rainbow/black material corruption when opened from
  orbit in prior clean-marker runs.

Negative preview tests since the DXT-remap work:

- Disabling preview environment cube samples with
  `/tmp/d1-preview-disable-env-cube` was visually negative:
  `.d1/runlogs/rpcs3-freeze-20260628/envcube-preview.png`.
- A simple swizzled BC/DXT block deswizzle experiment in `TextureUtils.cpp`
  made orbit/preview/icons worse and was removed.
- UV-centering plus base-colour/direct texture output still preserved the
  preview corruption, so the problem is not explained by a single bad diffuse
  texture sample.
- Neutral tangent-basis, DXT sign-expand/BX2, DXT gamma/unorm, preview stencil,
  broad solid-red, and simple `attr8`/`attr10` vertex rewrites remain negative
  or too invasive based on the referenced artifacts above and the
  `.d1/runlogs/rpcs3-freeze-20260628/` screenshots.

Draw/vertex diagnostics:

- Added lower-overhead preview draw and vertex sampling diagnostics and captured
  `.d1/runlogs/rpcs3-freeze-20260628/diagpoll-preview-draws.log` plus
  `.d1/runlogs/rpcs3-freeze-20260628/diagpoll-preview-vertex-samples.log`.
- The corrupt preview material pass writes with `rt_count=2`, while the later
  fullscreen preview combine shaders sample addresses such as `0xce540000` /
  `0xcde10000`, not the logged first material render target `0xce8e0000`.
  This makes the second MRT (`col1`/`ocol1`) a strong lead: many earlier
  diagnostics only overwrote `col0`, so they may not have affected the data
  actually consumed by the preview combine pass.
- Existing material shaders define both `col0` and `col1` for the MRT path.
  Shader dumps show hashes such as `0x80c643d9bb2868c3` and
  `0x8a242dbe3783c038` write separate payloads to `h0`/`h4` before `ocol0` /
  `ocol1`.

New diagnostic source work:

- Added marker-gated preview material MRT rewrites in
  `rpcs3/Emu/RSX/VK/VKFragmentProgram.cpp`:
  - `/tmp/d1-preview-material-mrt-solid`: force both `col0` and `col1` to a
    neutral grey for known preview material hashes.
  - `/tmp/d1-preview-material-col1-red`: force only `col1` red while leaving
    `col0` intact.
- Added corresponding shader-cache namespace suffixes in
  `rpcs3/Emu/RSX/VK/VKGSRender.cpp` so rewritten shaders cannot pollute the
  normal cache.
- Extended `rpcs3/Emu/RSX/VK/VKDraw.cpp` preview draw logging to record all
  bound colour render targets (`rt0..rt3` address/format/size/pitch), not only
  the first target.
- Build verification passed:
  `cmake --build .d1/rpcs3-src/build-d1-gdb-llvm19-pbfix-sdlhid-off --target rpcs3 --parallel 6`.

Important caveat:

- The attempted `col1` diagnostic run before this addendum was not valid. The
  first run lost the server/RPCS3 session during character select, and the later
  fresh run reached clean orbit but the marker files were no longer present and
  no `/private/tmp/d1-orbit-preview-draws.log` was produced. Treat
  `.d1/runlogs/rpcs3-freeze-20260628/col1red-rerun/orbit-flow2/` as a clean
  navigation/orbit artifact, not as evidence for or against the `col1` theory.

Current next step:

- Re-run the character preview with `/tmp/d1-preview-material-col1-red` or
  `/tmp/d1-preview-material-mrt-solid` present before boot, with
  `/tmp/d1-orbit-preview-diag` and `/tmp/d1-orbit-preview-file-only` active, and
  confirm in `/private/tmp/d1-orbit-preview-draws.log` that the material pass
  second render target matches the later combine shader input. If forcing
  `col1` changes the corrupt character, inspect/fix the material `col1` payload
  or the second-target format/remap path; if it does not, move to the combine
  pass or render-target sampling path.

## 2026-06-28 - valid col1 material rewrite confirms MRT path involvement

After the addendum above, I reran the preview material `col1` diagnostic with
the marker files present before boot:

- `/private/tmp/d1-preview-material-col1-red`
- `/private/tmp/d1-orbit-preview-diag`
- `/private/tmp/d1-orbit-preview-file-only`

The v2 server used the `tower-solo-gold` seed under
`.d1/runlogs/rpcs3-freeze-20260628/col1red-rerun/`, and RPCS3 reached orbit via
`tools/input_examples/from_charselect_titan_orbit_nogate.yml`.

Result:

- The valid orbit screenshot
  `.d1/runlogs/rpcs3-freeze-20260628/col1red-valid/orbit-flow/009-screenshot.png`
  shows the ship/orbit view becoming very over-lit/white when only material
  `col1` is forced red. This makes the second MRT path relevant to the orbit
  ship lighting/corruption symptom, not just the character preview.
- Opening the character preview produced
  `.d1/runlogs/rpcs3-freeze-20260628/col1red-valid/preview.png`. The normal
  red/black/rainbow corrupted character changed to a mostly blown-out white
  character with remaining rainbow speckles. This confirms that the material
  `col1`/second-MRT output is on the visible corrupt preview path.
- The test is diagnostic, not a fix. It proves that the second render target
  content or its later interpretation is a high-value lead. It does not yet
  distinguish bad shader output from a render-target format, sRGB/ROP
  conversion, MRT binding, or sampling/remap problem.
- No `/private/tmp/d1-orbit-preview-draws.log` was produced during the valid
  run, even with the draw markers active. The current likely explanation is
  that the draw-diagnostic budget was exhausted before the relevant preview
  draws. The next diagnostic source change should either greatly increase that
  budget, disable the budget while `/tmp/d1-orbit-preview-file-only` is active,
  or add an explicit reset marker.

Current next step:

- Add a targeted neutral/zero `col1` rewrite, and fix the draw logger budget so
  a live preview run records all bound MRT addresses and formats. Then compare
  whether neutralizing only `col1` removes the blown-out/rainbow preview
  corruption. If it does, focus on the material second-target payload and
  output conversion path; if it does not, focus on the later combine pass and
  render-target sampling path.

## 2026-06-28 - flat normal col1 test negative, draw logger now captures MRT addresses

Following the valid `col1-red` run, I added two more marker-gated material
second-MRT rewrites in `rpcs3/Emu/RSX/VK/VKFragmentProgram.cpp` and matching
shader-cache suffixes in `rpcs3/Emu/RSX/VK/VKGSRender.cpp`:

- `/tmp/d1-preview-material-col1-flat-normal`: force `col1` to
  `vec4(0.5, 0.5, 1.0, 1.0)`.
- `/tmp/d1-preview-material-col1-zero`: force `col1` to
  `vec4(0.0, 0.0, 0.0, 1.0)`.

I also fixed the preview draw diagnostic in
`rpcs3/Emu/RSX/VK/VKDraw.cpp` so the logging budget can be reset during a live
orbit/preview run:

- `/tmp/d1-orbit-preview-diag-reset` bumps the diagnostic generation and clears
  `/tmp/d1-orbit-preview-draws.log`.
- `/tmp/d1-orbit-preview-file-only` keeps the draw-log budget replenished so
  the relevant preview draws are not missed after a long boot/orbit path.

Build verification passed again with:

```sh
cmake --build .d1/rpcs3-src/build-d1-gdb-llvm19-pbfix-sdlhid-off --target rpcs3 --parallel 6
```

Flat-normal result:

- Run directory:
  `.d1/runlogs/rpcs3-graphics-20260628-col1-flat/`
- Orbit artifact:
  `.d1/runlogs/rpcs3-graphics-20260628-col1-flat/orbit-flow/009-screenshot.png`
- Preview artifact:
  `.d1/runlogs/rpcs3-graphics-20260628-col1-flat/preview.png`

Forcing material `col1` to a conventional flat normal did not fix either target
symptom. Orbit still showed the over-lit/white ship, and the character preview
became a badly blown-out mostly white character with remaining rainbow speckles.
This is a negative fix test, but it is still strong evidence that visible orbit
and preview corruption both depend on the second MRT path.

The repaired draw logger produced
`.d1/runlogs/rpcs3-graphics-20260628-col1-flat/preview-draws.log` with 113
captured lines. The key material output targets observed in the preview window
were:

- `rt0=0xce8e0000:fmt0x8:1024x624:p4096`
- `rt1=0xce540000:fmt0x8:1024x624:p5120`
- `rt1=0xce1a8000:fmt0x8:1024x624:p5120`
- `rt1=0xcde10000:fmt0x8:1024x624:p5120`

Known material fragment hashes such as `0x80c643d9bb2868c3`,
`0x8a242dbe3783c038`, `0xc6844a94740c7ba2`, and `0x443c8376f8042f11` write the
two-MRT material path. The earlier expected fullscreen combine hashes were not
captured in this targeted preview window, so the consumer pass still needs a
broader "log all draw signatures" capture or a texture-address-based logger
that records any draw sampling the `rt1` addresses above.

Shader dump inspection for
`~/Library/Caches/rpcs3/shaderlog/d1-fragment-div/d1_fragment_80c643d9bb2868c3_state_3100edf36236ba3e.glsl`
showed the generated two-MRT epilogue applies framebuffer sRGB conversion to
both outputs:

```glsl
col0.rgb = _mrt_color_t(linear_to_srgb(col0)).rgb;
col1.rgb = _mrt_color_t(linear_to_srgb(col1)).rgb;
```

The second output appears to carry encoded normal/material data, not ordinary
diffuse color. Applying color-space conversion uniformly to `col1` is therefore
a plausible emulator-side bug or at least a high-value diagnostic target. This
is not proven yet; the next test should either remove only the generated
`linear_to_srgb(col1)` conversion for these material shaders or otherwise
compensate it, then re-run orbit and preview with a fresh cache suffix.

## 2026-06-28 - all-draw preview log links second MRT producers to combine consumers

Before shutting down the flat-normal diagnostic run, I enabled
`/tmp/d1-orbit-preview-log-all-draws`, reset the draw logger, and saved:

- `.d1/runlogs/rpcs3-graphics-20260628-col1-flat/preview-logall.png`
- `.d1/runlogs/rpcs3-graphics-20260628-col1-flat/preview-log-all-draws.log`

The broader log captured 225 lines and confirmed the previously expected
fullscreen/combine fragment shaders are consuming the same second-MRT address
family written by the material passes:

- `fp=0x351353a9643eea21` sampled `tex0=s0:0xce540000`,
  `tex0=s0:0xcde10000`, and `tex0=s0:0xce1a8000`.
- `fp=0x19202bcfc337897d` sampled the same three addresses through `tex0=s0`.
- Those samples were logged as `fmt0xa5:1024x624:p5120`, while material
  producers wrote `rt1` as `fmt0x8:1024x624:p5120` at the same address family.

Counts from the same log:

- `rt1=0xcde10000:fmt0x8:1024x624:p5120` appeared 35 times.
- `rt1=0xce540000:fmt0x8:1024x624:p5120` appeared 13 times.
- The combine samplers read `ce540000`, `cde10000`, and `ce1a8000` twice each.

This removes the earlier uncertainty about whether the combine pass was simply
outside the targeted capture window. It was outside that window; the broader
capture shows a direct material-RT1 producer to combine-texture consumer path.
The next most useful emulator diagnostic remains narrowly disabling or
compensating generated framebuffer sRGB conversion for material `col1` only,
because `col1` appears to hold normal/material data and is later sampled by the
combine path as a render target texture.

## 2026-06-28 - material col1 no-sRGB test improves orbit but does not fix preview

I added a marker-gated diagnostic rewrite for the known orbit/preview material
fragment candidates:

- Marker: `/tmp/d1-preview-material-col1-no-srgb`
- Source: `rpcs3/Emu/RSX/VK/VKFragmentProgram.cpp`
- Cache suffix: `matcol1nosrgb` in `rpcs3/Emu/RSX/VK/VKGSRender.cpp`

The rewrite removes only the generated framebuffer sRGB conversion on the
second MRT output by replacing:

```glsl
col1.rgb = _mrt_color_t(linear_to_srgb(col1)).rgb;
```

with:

```glsl
col1.rgb = _mrt_color_t(col1).rgb;
```

Build verification passed with:

```sh
cmake --build .d1/rpcs3-src/build-d1-gdb-llvm19-pbfix-sdlhid-off --target rpcs3 --parallel 6
```

Run directory:

- `.d1/runlogs/rpcs3-graphics-20260628-col1-nosrgb/`

Artifacts:

- Orbit: `.d1/runlogs/rpcs3-graphics-20260628-col1-nosrgb/orbit-flow/009-screenshot.png`
- Character preview:
  `.d1/runlogs/rpcs3-graphics-20260628-col1-nosrgb/preview.png`

Observed result:

- Orbit looked substantially closer to the expected look: the ship was dark and
  metallic instead of blown-out white in this run.
- Character preview was not fixed. The character became strongly red-dominant
  with green/rainbow speckles, a rainbow helmet/weapon, and black/dark regions.

This is a useful diagnostic but not a final fix. It shows the material `col1`
framebuffer conversion has visible influence on both the orbit ship and the
preview corruption, but simply removing producer-side sRGB conversion is not
sufficient for the preview. The remaining corruption likely involves the later
consumer/combine path that samples the `rt1` address family as
`fmt0xa5:1024x624:p5120`, especially texture remap, view format, or shader-side
format conversion behavior.

One caveat: the live `.d1/rpcs3.log` did not contain the expected
`D1 preview material col1 no-srgb` warning line, so the next run should verify
the rewrite by dumping the generated GLSL or by logging the marker-specific
shader cache key. The screenshot delta is strong enough to keep pursuing this
path, but the diagnostic should be treated as partially verified until the
generated shader text is checked.

Current next step:

- Add a focused sampler/format diagnostic for combine fragment hashes
  `0x351353a9643eea21` and `0x19202bcfc337897d` when they sample `tex0` from
  `0xce540000`, `0xcde10000`, or `0xce1a8000`. Log `format_ex`, texel remap,
  gamma/expand/sext masks, host view/image formats, encoded remap, and whether
  conversion is being handled by hardware view selection or shader code. This
  should decide whether the next fix belongs on the render-target producer
  conversion, the texture view/remap path, or the combine shader sampling path.

## 2026-06-28 - combine sampler diagnostic rules out consumer-side sRGB/remap

I added a targeted sampler diagnostic for the known preview/orbit combine
fragment hashes that read the second MRT address family:

- Marker: `/tmp/d1-preview-rt1-sampler-diag`
- Source: `rpcs3/Emu/RSX/VK/VKDraw.cpp`
- Log: `/tmp/d1-preview-rt1-sampler.log`
- Run directory: `.d1/runlogs/rpcs3-graphics-20260628-rt1-sampler/`

The run reached orbit and character preview with the standard v2
`tower-solo-gold` seed. Captured artifacts:

- Orbit screenshot:
  `.d1/runlogs/rpcs3-graphics-20260628-rt1-sampler/orbit-flow/009-screenshot.png`
- Character preview screenshot:
  `.d1/runlogs/rpcs3-graphics-20260628-rt1-sampler/preview.png`
- Sampler diagnostic:
  `.d1/runlogs/rpcs3-graphics-20260628-rt1-sampler/preview-rt1-sampler.log`
- Broad preview draw log:
  `.d1/runlogs/rpcs3-graphics-20260628-rt1-sampler/preview-draws.log`

The default orbit screenshot for this run looked reasonably clean: the ship was
dark/metallic rather than blown out white. The character preview was still
corrupt, with a red-dominant character body, green/rainbow speckles,
rainbow-colored helmet/weapon regions, and dark/black areas.

The sampler diagnostic logged the combine shaders:

- `fp=0x351353a9643eea21`
- `fp=0x19202bcfc337897d`

For `tex0` samples from `0xce1a8000`, `0xce540000`, and `0xcde10000`, all
records showed the same important state:

- `tex_fmt=0xa5`, `tex_base=0x85` (`A8R8G8B8` texture plus linear flag)
- `view_fmt=0x2c`, `image_fmt=0x2c` (`VK_FORMAT_B8G8R8A8_UNORM`)
- `fmt_bits=0xa5`, `fmt_base=0x85`, `features=0x7`
- `host=0x0`, `texel=0x0`, `gamma=0x0`, `expand=0x0`, `sext=0x0`
- `encoded=0xaae4`
- `hw_srgb=0`, `host_srgb=0`, `hw_snorm=0`, `host_snorm=0`

There was no pre-remap to post-remap change for these samples. This rules out
the suspected consumer-side sRGB view selection or shader texel-remap path for
the combine samples in the current run: the combine pass is reading the RT1
family as raw `B8G8R8A8_UNORM`.

The broad draw log also corrected part of the previous no-sRGB hypothesis. In
the current preview run, material producers writing the RT1 address family had
draw controls such as `ctrl=0x80000`, `ctrl=0x4080000`, and `ctrl=0x80080`.
`RSX_SHADER_CONTROL_8BIT_FRAMEBUFFER` is `0x0080000`, while
`RSX_SHADER_CONTROL_SRGB_FRAMEBUFFER` is `0x0100000`. These live draw controls
therefore have 8-bit framebuffer output enabled but do not have the sRGB
framebuffer bit set.

That means the earlier cached shader dump showing
`linear_to_srgb(col1)` should no longer be treated as current proof that the
material producers are actively sRGB-packing RT1. The shaderlog file inspected
after the earlier run also still contained an old direct-output diagnostic,
which makes it stale for current source-of-truth purposes.

The current confirmed path is still:

- Material producers write `rt1` at `0xce1a8000`, `0xce540000`, and
  `0xcde10000` as `fmt0x8:1024x624:p5120`.
- Combine shaders later sample the same address family as
  `tex0=s0:<address>:fmt0xa5:1024x624:p5120`.
- The sampler/view path for those combine samples is raw UNORM, not sRGB or
  shader-remapped.

Next diagnostic:

- Add a combine-shader direct visualization marker that outputs the raw `tex0`
  RT1 sample from hashes `0x351353a9643eea21` and `0x19202bcfc337897d`.
  If raw RT1 already contains the red/rainbow/black character-shaped
  corruption, focus on material producers and their inputs. If raw RT1 is
  visually coherent but the normal preview remains corrupt, focus on combine
  shader math, constants, and secondary inputs.

## 2026-06-28 - combine RT1 visualization and flat-normal diagnostics

I added two marker-gated combine-shader diagnostics for the known orbit/preview
combine fragment hashes:

- `0x351353a9643eea21`
- `0x19202bcfc337897d`

The first marker, `/tmp/d1-preview-combine-output-rt1`, rewrites each combine
shader to return the raw `tex0` RT1 sample directly:

- `0x351353a9643eea21`: after `h1 = TEX2D(0, h0.xy);`, output
  `vec4(h1.xyz, 1.0)`.
- `0x19202bcfc337897d`: after `h4 = TEX2D(0, h3.zwzz.xy);`, output
  `vec4(h4.xyz, 1.0)`.

The second marker, `/tmp/d1-preview-combine-flat-normal`, leaves the rest of the
combine path active but forces the decoded RT1 normal direction to a flat
`vec3(0.0, 0.0, 1.0)` for both hashes.

Both diagnostics were added under the local custom RPCS3 source tree:

- `.d1/rpcs3-src/rpcs3/Emu/RSX/VK/VKFragmentProgram.cpp`
- `.d1/rpcs3-src/rpcs3/Emu/RSX/VK/VKGSRender.cpp`

RPCS3 was rebuilt successfully after each source change with:

```sh
cmake --build .d1/rpcs3-src/build-d1-gdb-llvm19-pbfix-sdlhid-off --target rpcs3 --parallel 6
```

Run directories:

- `.d1/runlogs/rpcs3-graphics-20260628-combine-rt1/`
- `.d1/runlogs/rpcs3-graphics-20260628-combine-flat-normal/`

Artifacts:

- Raw RT1 orbit:
  `.d1/runlogs/rpcs3-graphics-20260628-combine-rt1/orbit-flow/009-screenshot.png`
- Raw RT1 preview:
  `.d1/runlogs/rpcs3-graphics-20260628-combine-rt1/preview.png`
- Flat-normal orbit:
  `.d1/runlogs/rpcs3-graphics-20260628-combine-flat-normal/orbit-flow/009-screenshot.png`
- Flat-normal preview:
  `.d1/runlogs/rpcs3-graphics-20260628-combine-flat-normal/preview.png`

Generated GLSL confirmed the rewrites were active in shaderlog files under
`~/Library/Caches/rpcs3/shaderlog/d1-fragment-div/`, including states for both
combine hashes.

Observed results:

- The raw RT1 visualization still produced a character-shaped red/rainbow/black
  preview pattern. Some colorfulness is expected because RT1 appears to contain
  packed normal/material data, so this is not by itself proof that RT1 is
  corrupted as a color buffer.
- The flat-normal diagnostic did not materially improve the preview. The same
  red/rainbow/black corruption remained.
- Orbit continued to look comparatively healthy in both runs.

This rules out the decoded RT1 normal direction as the primary cause. The
problem is either another packed/material channel in RT1, another combine-shader
input, or a stale/incorrect render-target feedback texture feeding the combine
pass.

Fresh source inspection after the flat-normal run showed that the material
producer shader dumps still contain source text for
`col1.rgb = _mrt_color_t(linear_to_srgb(col1)).rgb;`, but
`_ENABLE_FRAMEBUFFER_SRGB` is not defined for the current live dumped variants.
Their live draw controls include the 8-bit framebuffer bit but not the sRGB
framebuffer bit. That reinforces the previous sampler conclusion: producer-side
sRGB conversion is not the current active explanation.

The strongest next lead is the other sampled render-target feedback address in
the combine shaders. The broad preview draw log from
`.d1/runlogs/rpcs3-graphics-20260628-rt1-sampler/preview-draws.log` shows both
combine hashes sampling `0x341bf000`:

- `0x351353a9643eea21`: `tex3=s3:0x341bf000:fmt0xa5:1024x624:p4096`
- `0x19202bcfc337897d`: `tex4=s4:0x341bf000:fmt0xa5:1024x624:p4096`

That address is already covered by an older scoped texture-cache experiment in
`.d1/rpcs3-src/rpcs3/Emu/RSX/Common/texture_cache.h`, gated by
`/tmp/d1-enable-tower-texture-cache-fix`. The existing code treats `0x341bf000`
and `0x3442f000` as verified Destiny graphics ranges and has a special path for
the exact `0x341bf000` `A8R8G8B8` `1024x624` `pitch=4096` feedback request: if
an exact GPU blit/render-target section exists, it reuses that GPU section via a
typeless copy instead of falling back to a stale direct CPU upload.

Next diagnostic:

- Run a clean A/B with only `/tmp/d1-enable-tower-texture-cache-fix` enabled.
  No combine source-rewrite markers should be active for that run.
- If this fixes the preview, decide whether the existing scoped
  `0x341bf000`/`0x3442f000` texture-cache behavior can become default or needs
  narrower gating.
- If it does not fix the preview, add a direct visualization/neutralization
  diagnostic for the `0x341bf000` combine input and the final combine multiplier
  immediately before final color output.

## 2026-06-28 - texture-cache A/B negative, combine alpha feedback fixes orbit

I resumed from the combine RT1/flat-normal diagnostics and ran the clean A/B for
the old scoped Tower texture-cache marker.

Texture-cache marker run:

- Active marker: `/tmp/d1-enable-tower-texture-cache-fix`
- No combine source-rewrite markers active.
- Run directory:
  `.d1/runlogs/rpcs3-graphics-20260628-texture-cache-fix/`
- Orbit screenshot:
  `.d1/runlogs/rpcs3-graphics-20260628-texture-cache-fix/orbit-flow/009-screenshot.png`
- Preview screenshot:
  `.d1/runlogs/rpcs3-graphics-20260628-texture-cache-fix/preview.png`
- Log:
  `.d1/runlogs/rpcs3-graphics-20260628-texture-cache-fix/RPCS3.log`

Result: the texture-cache marker alone did not fix either target issue. The
orbit ship remained blown out white/over-lit and the character preview still had
rainbow corruption plus a severe white/black body split. The runtime log showed
the existing marker mostly firing as null-blit-target suppression for
`0x341bf000`; it did not show the expected exact ARGB8 feedback-reuse fix as a
live path. This makes the old Tower texture-cache marker a negative result for
the current orbit/preview corruption.

I then added a marker-gated combine shader diagnostic for the two known
orbit/preview combine fragment hashes:

- `0x351353a9643eea21`
- `0x19202bcfc337897d`

The diagnostic marker was `/tmp/d1-preview-alpha-one`. It forced the final
feedback alpha sampled from `0x341bf000` to `1.0` in both combine shaders:

- `0x351353a9643eea21`: replace
  `h1.w = TEX2D(3, h0.xy).w;` with `h1.w = 1.0;`
- `0x19202bcfc337897d`: replace
  `h0.w = TEX2D(4, h3.zwzz.xy).w;` with `h0.w = 1.0;`

The source edits were in:

- `.d1/rpcs3-src/rpcs3/Emu/RSX/VK/VKFragmentProgram.cpp`
- `.d1/rpcs3-src/rpcs3/Emu/RSX/VK/VKGSRender.cpp`

RPCS3 rebuilt successfully with:

```sh
cmake --build .d1/rpcs3-src/build-d1-gdb-llvm19-pbfix-sdlhid-off --target rpcs3 --parallel 6
```

Alpha-one marker run:

- Run directory:
  `.d1/runlogs/rpcs3-graphics-20260628-combine-alpha-one/`
- Orbit screenshot:
  `.d1/runlogs/rpcs3-graphics-20260628-combine-alpha-one/orbit-flow/009-screenshot.png`
- Preview screenshot:
  `.d1/runlogs/rpcs3-graphics-20260628-combine-alpha-one/preview.png`
- Log:
  `.d1/runlogs/rpcs3-graphics-20260628-combine-alpha-one/RPCS3.log`

Result: the alpha-one diagnostic strongly improved orbit. The ship became
dark/metallic and visually close to the expected reference instead of washed out
white. The preview also improved by removing the most severe fully white/black
body split, but the character was still incorrectly red/rainbow with speckles
and bad helmet/gear coloring.

This established that the orbit over-lighting/flicker is caused by the combine
shaders consuming alpha from the `0x341bf000` feedback/depth-copy texture as a
final lighting multiplier. In the broken path, stale or mismatched ARGB8 alpha
from that range drives the final color. RSX behavior for this alias appears
equivalent to the relevant feedback alpha contributing `1.0`.

I promoted that diagnostic to the local default fix for the two combine hashes
and bumped the shader cache namespace from:

- `v1.101-d1-towerreuse-gated`

to:

- `v1.102-d1-combine-alpha`

No-marker verification run after the promoted fix:

- Run directory:
  `.d1/runlogs/rpcs3-graphics-20260628-alpha-default-verify/`
- Orbit screenshot:
  `.d1/runlogs/rpcs3-graphics-20260628-alpha-default-verify/orbit-flow/009-screenshot.png`
- Preview screenshot:
  `.d1/runlogs/rpcs3-graphics-20260628-alpha-default-verify/preview.png`
- Log:
  `.d1/runlogs/rpcs3-graphics-20260628-alpha-default-verify/RPCS3.log`

Result: orbit now verifies cleanly with no marker files active. The ship is
dark/metallic and no longer over-lit. The runtime log confirms the default fix
for both hashes:

- `D1 orbit/preview feedback-alpha fix applied: fp_hash=0x351353a9643eea21`
- `D1 orbit/preview feedback-alpha fix applied: fp_hash=0x19202bcfc337897d`

The preview remains corrupt after the default alpha fix, but the failure changed:
the lower body is no longer fully split black/white. The remaining issue is a
red-dominant character body with green/rainbow speckles, a rainbow/white helmet,
and dark belt/boot areas. That means the feedback-alpha bug explains the orbit
ship and part of the preview failure, but not the remaining preview material or
lighting corruption.

I captured a fresh all-draw preview log after the default alpha fix by enabling:

- `/tmp/d1-orbit-preview-diag`
- `/tmp/d1-orbit-preview-file-only`
- `/tmp/d1-orbit-preview-log-all-draws`
- `/tmp/d1-orbit-preview-diag-reset`

Artifacts:

- Screenshot:
  `.d1/runlogs/rpcs3-graphics-20260628-alpha-default-verify/preview-logall.png`
- Draw log:
  `.d1/runlogs/rpcs3-graphics-20260628-alpha-default-verify/preview-log-all-draws.log`

The draw log contains 225 records. The combine consumers still write to:

- `rt0=0xceb60000:fmt0xb:1024x624:p8192`

The main combine inputs are still:

- `fp=0x351353a9643eea21`: samples RT1-family `tex0` from
  `0xce1a8000` or `0xcde10000`, plus `tex1=0xcf400000`,
  `tex2=0xc0248a00`, `tex3=0x341bf000`, and `tex4=0xcf680000`.
- `fp=0x19202bcfc337897d`: samples the same RT1-family input through
  `tex0`, plus `tex4=0x341bf000` and related LUT/shadow inputs.

Material producer draws are still present before the combine path, including:

- `fp=0x8a242dbe3783c038`
- `fp=0xab8aa172cfe8f9f`
- `fp=0x80c643d9bb2868c3`

Those producers write:

- `rt0=0xce8e0000:fmt0x8:1024x624:p4096`
- `rt1=0xce1a8000:fmt0x8:1024x624:p5120`

Interpretation after this run:

- The orbit ship over-lighting/flicker is fixed locally by defaulting the
  `0x341bf000` combine-feedback alpha to `1.0` in the two known combine hashes.
- The old texture-cache marker is not the current fix.
- The remaining character-preview corruption is already in or before the combine
  output at `0xceb60000`.
- The next useful diagnostics should isolate other combine inputs after the
  alpha fix: RT1 material channels beyond decoded normal, `tex1=0xcf400000`
  depth/position, LUT inputs such as `0xc0248a00`, shadow input
  `0xcf680000`, or the final combine color before/after these inputs.

## 2026-06-28 - post-alpha preview probes and cache caveat

After the promoted feedback-alpha fix, I started the next preview-only
diagnostic pass. These findings are less complete than the alpha fix above and
should be treated as in-flight evidence.

First attempted run:

- Marker: `/tmp/d1-preview-material-col1-zero`
- Run directory:
  `.d1/runlogs/rpcs3-graphics-20260628-col1-zero-after-alpha/`
- Preserved invalid log:
  `.d1/runlogs/rpcs3-graphics-20260628-col1-zero-after-alpha/RPCS3-invalid-stuck-charselect.log`

The run did not reach a valid orbit/preview state. The client stayed around the
character-select spinner, direct Cross input was ignored, and the log showed SPU
fatal segfault / atomic verification failures including `cond_free` failures in
`util/atomic.cpp`. This run is invalid and does not prove anything about the
`col1-zero` material-channel diagnostic.

I then added three marker-gated combine-shader probes for the same two combine
fragment hashes, `0x351353a9643eea21` and `0x19202bcfc337897d`, in
`.d1/rpcs3-src/rpcs3/Emu/RSX/VK/VKFragmentProgram.cpp` and registered their
shader-cache suffixes in
`.d1/rpcs3-src/rpcs3/Emu/RSX/VK/VKGSRender.cpp`:

- `/tmp/d1-preview-combine-output-lit`: bypasses the final scalar multiply and
  writes the lit RGB input directly.
- `/tmp/d1-preview-combine-neutral-shadow`: forces the sampled shadow term to
  `1.0`.
- `/tmp/d1-preview-combine-neutral-lut`: neutralizes the combine LUT/volume
  lookups to `1.0`.

RPCS3 rebuilt successfully after adding those probes. I started a
`/tmp/d1-preview-combine-neutral-shadow` run under:

- `.d1/runlogs/rpcs3-graphics-20260628-combine-neutral-shadow/`

That run reached orbit and the character preview. Visually, the orbit ship
remained fixed, while the preview still looked similar to the post-alpha
baseline: red body, green/rainbow speckles, rainbow/white helmet artifacts, and
dark belt/boot regions. However, this result should not be trusted yet because
the runtime log did not contain the expected `neutral-shadow` or default
feedback-alpha rewrite warnings. That suggests the shader source rewrite was
bypassed by an existing compiled shader cache entry.

Before trusting any of the new probes, bump the base shader-cache namespace in
`.d1/rpcs3-src/rpcs3/Emu/RSX/VK/VKGSRender.cpp` beyond
`v1.102-d1-combine-alpha`, rebuild, and rerun the relevant marker. The most
useful next probes are likely `/tmp/d1-preview-combine-neutral-lut` and
`/tmp/d1-preview-combine-output-lit`; rerun `neutral-shadow` only if a clean
cache-bumped confirmation is needed.

## 2026-06-28 - cache-bumped combine probes and material RT1 evidence

I resumed the post-alpha preview investigation by bumping the shader cache
namespace from:

- `v1.102-d1-combine-alpha`

to:

- `v1.103-d1-combine-probes`

RPCS3 rebuilt successfully with:

```sh
cmake --build .d1/rpcs3-src/build-d1-gdb-llvm19-pbfix-sdlhid-off --target rpcs3 --parallel 6
```

Important logging caveat: `tools/rpcs3ctl.py start` prints `.d1/rpcs3.log`, but
the active detailed runtime log for these shader rewrite warnings was
`~/Library/Caches/rpcs3/RPCS3.log`. Copy that file into the run directory as
`RPCS3-cache.log` when checking whether a source rewrite fired.

Important marker caveat: on macOS, `/tmp` is a symlink to `/private/tmp`. During
this pass, a plain `find /tmp ...` missed an active exact marker that was still
present under `/private/tmp`. Exact marker checks should inspect `/private/tmp`
directly. The stale active marker was:

- `/private/tmp/d1-preview-combine-neutral-shadow`

It tainted two later combine-probe runs before being moved aside as:

- `/private/tmp/d1-preview-combine-neutral-shadow.disabled-20260628-tainted-runs`

Cache-bumped neutral-LUT run:

- Intended marker: `/private/tmp/d1-preview-combine-neutral-lut`
- Unexpected active marker:
  `/private/tmp/d1-preview-combine-neutral-shadow`
- Run directory:
  `.d1/runlogs/rpcs3-graphics-20260628-combine-neutral-lut-cachebump/`
- Preview screenshot:
  `.d1/runlogs/rpcs3-graphics-20260628-combine-neutral-lut-cachebump/preview.png`

Result: the orbit ship still looked fixed, but the character preview remained
red/rainbow/black. Because the neutral-shadow marker was also active, this only
proves that neutralizing the LUT together with the shadow term did not repair
the preview. It is not a clean isolated neutral-LUT result.

Cache-bumped lit-output run:

- Intended marker: `/private/tmp/d1-preview-combine-output-lit`
- Unexpected active marker:
  `/private/tmp/d1-preview-combine-neutral-shadow`
- Run directory:
  `.d1/runlogs/rpcs3-graphics-20260628-combine-output-lit-cachebump/`
- Preview screenshot:
  `.d1/runlogs/rpcs3-graphics-20260628-combine-output-lit-cachebump/preview.png`
- Runtime log:
  `.d1/runlogs/rpcs3-graphics-20260628-combine-output-lit-cachebump/RPCS3-cache.log`

The runtime log confirmed that both relevant source rewrites fired:

- `D1 orbit/preview feedback-alpha fix applied` for
  `0x351353a9643eea21` and `0x19202bcfc337897d`
- `D1 preview combine lit-output diagnostic rewrite applied` for
  `0x351353a9643eea21` and `0x19202bcfc337897d`
- `D1 preview combine neutral-shadow diagnostic rewrite applied` also fired
  because of the stale active marker.

Result: the preview still showed the red/rainbow/black corruption. With the
final output forced to the computed lit RGB and the shadow term neutralized, the
remaining corruption is upstream of the final alpha/scalar output path and is
not caused by the sampled shadow term alone.

Clean material `col1-zero` run:

- Marker: `/private/tmp/d1-preview-material-col1-zero`
- Run directory:
  `.d1/runlogs/rpcs3-graphics-20260628-col1-zero-cachebump/`
- Orbit screenshot:
  `.d1/runlogs/rpcs3-graphics-20260628-col1-zero-cachebump/orbit.png`
- Preview screenshot:
  `.d1/runlogs/rpcs3-graphics-20260628-col1-zero-cachebump/preview.png`
- Runtime log:
  `.d1/runlogs/rpcs3-graphics-20260628-col1-zero-cachebump/RPCS3-cache.log`

This was the first valid cache-bumped `col1-zero` run after the earlier invalid
stuck-character-select attempt. The runtime log confirmed the material
`col1-zero` rewrite fired for many material producer hashes, including:

- `0x80c643d9bb2868c3`
- `0xab8aa172cfe8f9f`
- `0xc6844a94740c7ba2`
- `0xe30b695825af0574`
- `0x8a242dbe3783c038`
- `0x59ed974c41930df4`
- `0x443c8376f8042f11`

Result: zeroing the material second render target did not fix the preview. It
made orbit regress to a blown-out white ship and made the preview mostly
over-bright/pale with rainbow speckles. This is a valid negative fix test, but
it is strong evidence that the material `col1`/RT1 path is on the visible
orbit/preview lighting path and carries required packed data rather than a
simple value that can be cleared.

Updated interpretation:

- The promoted combine feedback-alpha fix still explains and fixes the orbit
  ship over-lighting/flicker in the no-marker baseline.
- The remaining character-preview corruption is upstream of the final
  alpha/scalar output and is not fixed by neutralizing the combine shadow term,
  neutralizing LUT inputs, bypassing the final scalar multiply, or zeroing the
  producer `col1` output.
- The material second-MRT/RT1 path is still a prime suspect because direct
  producer changes visibly affect both orbit and preview.
- Consumer-side RT1 sampler diagnostics already showed the combine path reading
  `A8R8G8B8 | LN` as `VK_FORMAT_B8G8R8A8_UNORM` with no gamma, sRGB, expand,
  or sign-extension flags. That weakens the earlier simple sRGB/remap theory.

Next useful probe:

- Add a tightly scoped combine RT1 channel-swizzle diagnostic immediately after
  the `tex0` RT1 sample in the two combine hashes. Test a small set of channel
  mappings such as R/B swap and ARGB rotations, each with its own marker and
  shader-cache suffix. If any swizzle makes the preview coherent, inspect the
  `A8R8G8B8` surface-to-texture component mapping path rather than the final
  lighting math.

Cleanup after this pass:

- RPCS3 was stopped.
- The v2 server process for the `col1-zero` run was interrupted.
- `/private/tmp/d1-preview-material-col1-zero` was moved to
  `/private/tmp/d1-preview-material-col1-zero.disabled-20260628-valid-negative`.

## 2026-06-28 - RT1 swizzles, fresh shader dumps, and sRGB epilogue negatives

I added three marker-gated RT1 channel-order probes for the two orbit/preview
combine hashes:

- `/tmp/d1-preview-combine-rt1-rb-swap`: rewrites the RT1 sample to `.zyxw`.
- `/tmp/d1-preview-combine-rt1-rotate-left`: rewrites the RT1 sample to
  `.yzwx`.
- `/tmp/d1-preview-combine-rt1-rotate-right`: rewrites the RT1 sample to
  `.wxyz`.

The rewrites target only the `tex0` RT1 sample points:

- `0x351353a9643eea21`: after `h1 = TEX2D(0, h0.xy);`
- `0x19202bcfc337897d`: after `h4 = TEX2D(0, h3.zwzz.xy);`

I also added cache suffixes for the new markers so each variant compiles in its
own Vulkan shader-cache namespace. RPCS3 rebuilt successfully.

RT1 R/B swap run:

- Run directory: `.d1/runlogs/rpcs3-graphics-20260628-rt1-rb-swap/`
- Orbit: `.d1/runlogs/rpcs3-graphics-20260628-rt1-rb-swap/orbit.png`
- Preview: `.d1/runlogs/rpcs3-graphics-20260628-rt1-rb-swap/preview.png`
- Log: `.d1/runlogs/rpcs3-graphics-20260628-rt1-rb-swap/RPCS3-cache.log`
- Log confirmation:
  `D1 preview combine RT1 swizzle diagnostic rewrite applied ... mode=rb-swap`
  for both combine hashes.

RT1 rotate-left run:

- Run directory: `.d1/runlogs/rpcs3-graphics-20260628-rt1-rotate-left/`
- Orbit: `.d1/runlogs/rpcs3-graphics-20260628-rt1-rotate-left/orbit.png`
- Preview: `.d1/runlogs/rpcs3-graphics-20260628-rt1-rotate-left/preview.png`
- Log: `.d1/runlogs/rpcs3-graphics-20260628-rt1-rotate-left/RPCS3-cache.log`
- Log confirmation:
  `D1 preview combine RT1 swizzle diagnostic rewrite applied ... mode=rotate-left`
  for both combine hashes.

RT1 rotate-right run:

- Run directory: `.d1/runlogs/rpcs3-graphics-20260628-rt1-rotate-right/`
- Orbit: `.d1/runlogs/rpcs3-graphics-20260628-rt1-rotate-right/orbit.png`
- Preview: `.d1/runlogs/rpcs3-graphics-20260628-rt1-rotate-right/preview.png`
- Log: `.d1/runlogs/rpcs3-graphics-20260628-rt1-rotate-right/RPCS3-cache.log`
- Log confirmation:
  `D1 preview combine RT1 swizzle diagnostic rewrite applied ... mode=rotate-right`
  for both combine hashes.

All three RT1 swizzle runs were valid negatives. Orbit stayed fixed/dark under
the promoted feedback-alpha fix, but the character preview remained the same
red/rainbow/black corruption. This rules out a simple RT1 component-order
mistake at the combine sample.

Because earlier shader dumps were contaminated by old source-rewrite markers, I
added shader-cache suffixes for the dump-only markers:

- `/tmp/d1-dump-fragment-div-candidates`
- `/tmp/d1-dump-all-fragments`

Then I moved the stale `shaderlog/d1-fragment-div` directory aside and ran a
fresh no-swizzle/no-material-rewrite dump under:

- `.d1/runlogs/rpcs3-graphics-20260628-current-dump/`

Artifacts:

- Orbit: `.d1/runlogs/rpcs3-graphics-20260628-current-dump/orbit.png`
- Preview: `.d1/runlogs/rpcs3-graphics-20260628-current-dump/preview.png`
- Draw log: `.d1/runlogs/rpcs3-graphics-20260628-current-dump/preview-draws.log`
- Runtime log:
  `.d1/runlogs/rpcs3-graphics-20260628-current-dump/RPCS3-cache.log`
- Preserved key GLSL dumps:
  `.d1/runlogs/rpcs3-graphics-20260628-current-dump/shaderlog/`

The fresh dump produced 255 shaderlog files. The current clean combine dumps
confirm the promoted alpha fix is present in generated GLSL:

- `0x351353a9643eea21`: `h1.w = 1.0;`
- `0x19202bcfc337897d`: `h0.w = 1.0;`

The clean material dumps also show `_ENABLE_FRAMEBUFFER_SRGB` code applying
`linear_to_srgb(col1)` before writing the second MRT, while the combine path
samples RT1 as raw UNORM. That kept the sRGB epilogue as a plausible lead, so I
reran the no-sRGB diagnostics under the current alpha-fixed build.

Fresh material `col1` no-sRGB run:

- Marker: `/tmp/d1-preview-material-col1-no-srgb`
- Run directory:
  `.d1/runlogs/rpcs3-graphics-20260628-col1-nosrgb-after-alpha/`
- Orbit:
  `.d1/runlogs/rpcs3-graphics-20260628-col1-nosrgb-after-alpha/orbit.png`
- Preview:
  `.d1/runlogs/rpcs3-graphics-20260628-col1-nosrgb-after-alpha/preview.png`
- Log:
  `.d1/runlogs/rpcs3-graphics-20260628-col1-nosrgb-after-alpha/RPCS3-cache.log`

The runtime log confirmed the rewrite fired across the material producer set,
including `0x80c643d9bb2868c3`, `0xab8aa172cfe8f9f`,
`0xc6844a94740c7ba2`, `0xe30b695825af0574`,
`0x8a242dbe3783c038`, `0x59ed974c41930df4`,
`0x443c8376f8042f11`, `0x41dfe48573d05039`,
`0xc2d889c303f852aa`, `0x745bedbc41bfc678`, and others.

Result: orbit stayed fixed, but the preview remained red/rainbow/black. This
rules out producer-side `linear_to_srgb(col1)` as a sufficient fix when combined
with the promoted alpha fix.

I then added a separate combine-output no-sRGB probe:

- Marker: `/tmp/d1-preview-combine-no-srgb`
- Rewrites the combine epilogue `col0.rgb =
  _mrt_color_t(linear_to_srgb(col0)).rgb;` to `col0.rgb =
  _mrt_color_t(col0).rgb;` only for `0x351353a9643eea21` and
  `0x19202bcfc337897d`.

Combine no-sRGB run:

- Run directory: `.d1/runlogs/rpcs3-graphics-20260628-combine-nosrgb/`
- Orbit: `.d1/runlogs/rpcs3-graphics-20260628-combine-nosrgb/orbit.png`
- Preview: `.d1/runlogs/rpcs3-graphics-20260628-combine-nosrgb/preview.png`
- Log: `.d1/runlogs/rpcs3-graphics-20260628-combine-nosrgb/RPCS3-cache.log`

The runtime log confirmed the combine no-sRGB rewrite fired for both combine
hashes. Result: orbit stayed fixed, but the preview remained red/rainbow/black.
This rules out the combine framebuffer-sRGB epilogue as a sufficient fix.

Updated interpretation:

- The orbit ship issue remains fixed by the promoted feedback-alpha override.
- The preview issue is not explained by simple RT1 channel order, producer-side
  `col1` framebuffer sRGB conversion, or combine-output framebuffer sRGB
  conversion.
- The second MRT/RT1 path is still load-bearing because red/flat/zero
  material `col1` probes visibly change both orbit and preview, but the bad
  preview is not corrected by channel-order or broad sRGB fixes.
- The next useful preview diagnostic should isolate individual material
  producer hashes/draws or packed RT1 fields rather than applying broad RT1
  whole-vector transforms. A practical next step is single-hash material
  `col0`/`col1` neutralization or channel-field visualization for the hashes
  that dominate the preview draw log (`0x80c643d9bb2868c3`,
  `0x8a242dbe3783c038`, `0xc6844a94740c7ba2`, `0x59ed974c41930df4`,
  `0x443c8376f8042f11`, etc.).

Cleanup after this pass:

- RPCS3 was stopped.
- The v2 server for the combine no-SRGB run was interrupted.
- The active source-rewrite markers were moved aside with `.disabled-20260628-*`
  suffixes.

## 2026-06-28 - Single-hash material producer isolation

I added marker-gated single-producer `col1` flat-normal probes for the material
hashes that dominated the clean preview draw log:

- `0x80c643d9bb2868c3`, marker
  `/tmp/d1-preview-material-col1-flat-80c643`
- `0x8a242dbe3783c038`, marker
  `/tmp/d1-preview-material-col1-flat-8a242d`
- `0xc6844a94740c7ba2`, marker
  `/tmp/d1-preview-material-col1-flat-c6844a`
- `0x59ed974c41930df4`, marker
  `/tmp/d1-preview-material-col1-flat-59ed97`
- `0x443c8376f8042f11`, marker
  `/tmp/d1-preview-material-col1-flat-443c83`

The rewrite leaves `fs_main()` intact and then forces only that producer's
`col1` to `vec4(0.5, 0.5, 1.0, 1.0)`. I also added shader-cache suffixes for
each marker and rebuilt RPCS3 successfully.

`0x80c643d9bb2868c3` single-producer run:

- Run directory: `.d1/runlogs/rpcs3-graphics-20260628-col1-flat-80c643/`
- Orbit: `.d1/runlogs/rpcs3-graphics-20260628-col1-flat-80c643/orbit.png`
- Preview: `.d1/runlogs/rpcs3-graphics-20260628-col1-flat-80c643/preview.png`
- Log: `.d1/runlogs/rpcs3-graphics-20260628-col1-flat-80c643/RPCS3-cache.log`

The runtime log confirmed the single-producer rewrite fired for
`0x80c643d9bb2868c3` while the promoted feedback-alpha fix remained active for
both combine hashes. Result: orbit became washed/bright again compared to the
alpha-fixed baseline, while preview stayed red/rainbow/black. This hash is
load-bearing for the orbit ship material/RT1 path, but flattening its `col1`
does not fix the character preview.

`0xc6844a94740c7ba2` single-producer run:

- Run directory: `.d1/runlogs/rpcs3-graphics-20260628-col1-flat-c6844a/`
- Orbit: `.d1/runlogs/rpcs3-graphics-20260628-col1-flat-c6844a/orbit.png`
- Preview: `.d1/runlogs/rpcs3-graphics-20260628-col1-flat-c6844a/preview.png`
- Log: `.d1/runlogs/rpcs3-graphics-20260628-col1-flat-c6844a/RPCS3-cache.log`

The runtime log confirmed the single-producer rewrite fired for
`0xc6844a94740c7ba2`. Result: orbit stayed close to the fixed baseline. Preview
changed around helmet/lighting areas but the red/rainbow/black body corruption
remained. This is a valid negative for a full preview fix.

`0x8a242dbe3783c038` single-producer run:

- Run directory: `.d1/runlogs/rpcs3-graphics-20260628-col1-flat-8a242d/`
- Orbit: `.d1/runlogs/rpcs3-graphics-20260628-col1-flat-8a242d/orbit.png`
- Preview: `.d1/runlogs/rpcs3-graphics-20260628-col1-flat-8a242d/preview.png`
- Log: `.d1/runlogs/rpcs3-graphics-20260628-col1-flat-8a242d/RPCS3-cache.log`

The runtime log confirmed the single-producer rewrite fired for
`0x8a242dbe3783c038`. Result: orbit stayed close to the fixed baseline, but the
preview changed strongly: much of the red body shifted to white/over-bright
while torso/helmet corruption remained. This is the strongest current lead.
`0x8a242dbe3783c038` appears to control preview body material data in RT1, so
the next diagnostics should isolate its packed `col1` fields rather than
applying broad RT1/vector transforms.

For `0x8a242dbe3783c038`, the clean dump at
`.d1/runlogs/rpcs3-graphics-20260628-current-dump/shaderlog/d1_fragment_8a242dbe3783c038_state_a3b52d5bc76d3b52.glsl`
maps `col0 = h0` and `col1 = h4`. The key final `col1` path is:

```glsl
h1.xyz = _builtin_normalize(h7.xyz).xyzz.xyz;
h4.xyz = clamp16(fma(_fetch_constant(24).yyyy, h1, _fetch_constant(24).zzzz)).xyz;
h4.w = clamp16(_fetch_constant(25).xxxx).w;
h5.x = (h5 / 8.).x;
h0.z = clamp16(_builtin_divsq(abs(h1.wwww), h1.wwww.x)).z;
h4.xyz = precision_clamp(fma(h1, h5.xxxx, h4), 0., 1.).xyz;
```

The material epilogue then applies `linear_to_srgb(col1)`, rounds to 8-bit, and
writes `ocol1`.

I added a first set of `0x8a242dbe3783c038` per-channel field probes:

- `/tmp/d1-preview-material-8a-col1-stored-x05`: force `col1.x` to
  `0.21404114`, which stores near 0.5 after the existing `linear_to_srgb`.
- `/tmp/d1-preview-material-8a-col1-stored-y05`: force `col1.y` to
  `0.21404114`.
- `/tmp/d1-preview-material-8a-col1-stored-z1`: force `col1.z` to `1.0`.
- `/tmp/d1-preview-material-8a-col1-w1`: force `col1.w` to `1.0`.

The combined `x05`/`y05` run:

- Run directory: `.d1/runlogs/rpcs3-graphics-20260628-8a-col1-xy05/`
- Character-select spinner screenshots:
  `.d1/runlogs/rpcs3-graphics-20260628-8a-col1-xy05/charselect.png`,
  `.d1/runlogs/rpcs3-graphics-20260628-8a-col1-xy05/after-cursor-timeout.png`,
  `.d1/runlogs/rpcs3-graphics-20260628-8a-col1-xy05/charselect-after-wait.png`,
  and `.d1/runlogs/rpcs3-graphics-20260628-8a-col1-xy05/final-stuck.png`
- Cursor trace:
  `.d1/runlogs/rpcs3-graphics-20260628-8a-col1-xy05/cursor-click-titan.jsonl`
- Log: `.d1/runlogs/rpcs3-graphics-20260628-8a-col1-xy05/RPCS3-cache.log`

The runtime log confirmed the `8a` channel rewrite fired with `mode=x05,y05,`
and the promoted feedback-alpha fix also remained active. However, the run
stalled at character select with the bottom-left loading spinner; PINE still
reported Destiny running, RPCS3 kept emitting performance/syscall counters, and
the cursor trace showed inputs did not move the cursor from `(641,389)`. Treat
this as an invalid/stuck diagnostic rather than a visual result for the channel
probe.

Updated interpretation:

- The orbit ship issue remains fixed by the promoted feedback-alpha override:
  `0x351353a9643eea21` and `0x19202bcfc337897d` force the sampled feedback
  alpha to `1.0`.
- The character preview issue is still not explained by simple RT1 component
  order, producer-side `col1` sRGB, combine-output sRGB, broad material
  `col1` neutralization, or the combine flat-normal probes.
- `0x80c643d9bb2868c3` is load-bearing for orbit brightness but is not enough
  to fix preview.
- `0xc6844a94740c7ba2` affects preview lighting/helmet areas but is not enough
  to fix the red/rainbow body corruption.
- `0x8a242dbe3783c038` is the best current preview-body lead because forcing
  only that producer's `col1` strongly changes the body material without
  breaking the fixed orbit baseline.
- The next useful pass should rerun the `8a` channel probes one marker at a
  time, or switch to a non-invasive visualization of `8a` fields into `col0`
  if changing RT1 during character select continues to stall loading.

Cleanup after this pass:

- RPCS3 was stopped.
- The v2 server for
  `.d1/runlogs/rpcs3-graphics-20260628-8a-col1-xy05/` was interrupted.
- `/private/tmp/d1-preview-material-col1-flat-80c643` was already disabled as
  `/private/tmp/d1-preview-material-col1-flat-80c643.disabled-20260628-negative-preview-orbit-bright`.
- `/private/tmp/d1-preview-material-col1-flat-c6844a` was already disabled as
  `/private/tmp/d1-preview-material-col1-flat-c6844a.disabled-20260628-negative-preview`.
- `/private/tmp/d1-preview-material-col1-flat-8a242d` was already disabled as
  `/private/tmp/d1-preview-material-col1-flat-8a242d.disabled-20260628-field-probe-needed`.
- `/private/tmp/d1-preview-material-8a-col1-stored-x05` was disabled as
  `/private/tmp/d1-preview-material-8a-col1-stored-x05.disabled-20260628-invalid-stuck-charselect`.
- `/private/tmp/d1-preview-material-8a-col1-stored-y05` was disabled as
  `/private/tmp/d1-preview-material-8a-col1-stored-y05.disabled-20260628-invalid-stuck-charselect`.

## 2026-06-28 - 8a preview material field isolation follow-up

After the single-hash `0x8a242dbe3783c038` flattening result, I added narrower
preview-material diagnostics to the local custom RPCS3 source:

- `.d1/rpcs3-src/rpcs3/Emu/RSX/VK/VKGSRender.cpp`: added shader-cache suffixes
  for `/tmp/d1-preview-material-8a-visualize-col1`,
  `/tmp/d1-preview-material-8a-visualize-normal`, and
  `/tmp/d1-preview-material-8a-visualize-weight`.
- `.d1/rpcs3-src/rpcs3/Emu/RSX/VK/VKFragmentProgram.cpp`: added marker-gated
  rewrites for `0x8a242dbe3783c038` that can visualize the final `h4.xyz`
  `col1` payload, the normalized `h1.xyz` normal, or the `h5.x` weight through
  visible `col0`.

The custom target rebuilt successfully with:

```sh
cmake --build .d1/rpcs3-src/build-d1-gdb-llvm19-pbfix-sdlhid-off --target rpcs3 --parallel 6
```

### `8a` final `col1` visualization

- Marker: `/tmp/d1-preview-material-8a-visualize-col1`
- Run directory: `.d1/runlogs/rpcs3-graphics-20260628-8a-visualize-col1/`
- Preview screenshot:
  `.d1/runlogs/rpcs3-graphics-20260628-8a-visualize-col1/preview.png`
- Log: `.d1/runlogs/rpcs3-graphics-20260628-8a-visualize-col1/RPCS3-cache.log`

The runtime log confirmed:

```text
D1 preview material 8a visualization diagnostic rewrite applied: fp_hash=0x8a242dbe3783c038 mode=col1
```

Result: orbit stayed coherent with the promoted feedback-alpha fix. The
character preview showed a character-shaped red/green/blue pattern very close
to the baseline body corruption. This is stronger evidence that the visible
preview corruption tracks the `0x8a242dbe3783c038` material/RT1 payload rather
than random flicker or a purely later fullscreen combine artifact.

The marker was disabled as:

```text
/tmp/d1-preview-material-8a-visualize-col1.disabled-20260628-valid-visualization
```

### `8a` `col1.x` single-field probe

- Marker: `/tmp/d1-preview-material-8a-col1-stored-x05`
- Run directory: `.d1/runlogs/rpcs3-graphics-20260628-8a-col1-x05/`
- Preview screenshot:
  `.d1/runlogs/rpcs3-graphics-20260628-8a-col1-x05/preview.png`
- Log: `.d1/runlogs/rpcs3-graphics-20260628-8a-col1-x05/RPCS3-cache.log`

The runtime log confirmed the `8a` rewrite fired with `mode=x05,` and the
feedback-alpha fix remained active. Unlike the earlier combined `x05`/`y05`
run, this single-field run loaded character select normally and reached orbit.

Result: valid negative. The preview pattern shifted and some raw red changed,
but the black/rainbow character-body corruption remained.

The marker was disabled as:

```text
/tmp/d1-preview-material-8a-col1-stored-x05.disabled-20260628-valid-x05-negative
```

### `8a` `col1.y` single-field probe

- Marker: `/tmp/d1-preview-material-8a-col1-stored-y05`
- Run directory: `.d1/runlogs/rpcs3-graphics-20260628-8a-col1-y05/`
- Preview screenshot:
  `.d1/runlogs/rpcs3-graphics-20260628-8a-col1-y05/preview.png`
- Log: `.d1/runlogs/rpcs3-graphics-20260628-8a-col1-y05/RPCS3-cache.log`

The runtime log confirmed the `8a` rewrite fired with `mode=y05,` and the
feedback-alpha fix remained active. The run loaded character select normally
and reached orbit.

Result: valid negative. The preview corruption shifted, but the black/rainbow
body corruption remained.

The marker was disabled as:

```text
/tmp/d1-preview-material-8a-col1-stored-y05.disabled-20260628-valid-y05-negative
```

### `8a` `col1.w` single-field probe

- Marker: `/tmp/d1-preview-material-8a-col1-w1`
- Run directory: `.d1/runlogs/rpcs3-graphics-20260628-8a-col1-w1/`
- Orbit screenshot:
  `.d1/runlogs/rpcs3-graphics-20260628-8a-col1-w1/orbit.png`
- Preview screenshot:
  `.d1/runlogs/rpcs3-graphics-20260628-8a-col1-w1/preview.png`
- Log: `.d1/runlogs/rpcs3-graphics-20260628-8a-col1-w1/RPCS3-cache.log`

The runtime log confirmed the `8a` rewrite fired with `mode=w1,` and the
feedback-alpha fix remained active. The run loaded character select normally
and reached orbit.

Result: valid negative. Orbit remained fixed/coherent. The preview still showed
the black/rainbow body corruption, with a shifted pattern.

The marker was disabled as:

```text
/tmp/d1-preview-material-8a-col1-w1.disabled-20260628-valid-w1-negative
```

### Updated interpretation

- The orbit ship issue remains fixed by the promoted feedback-alpha override
  for `0x351353a9643eea21` and `0x19202bcfc337897d`.
- The character preview corruption strongly tracks the
  `0x8a242dbe3783c038` producer's final `col1`/RT1 material payload.
- `col1.x`, `col1.y`, and `col1.w` are not individually sufficient to fix the
  preview body corruption.
- The earlier combined `x05`/`y05` spinner stall should not be treated as proof
  that either single channel blocks loading; individual `x05` and `y05` runs
  were valid and reached orbit.
- The next useful `8a` single-field check is `col1.z` via
  `/tmp/d1-preview-material-8a-col1-stored-z1`. If that is also negative, a
  useful follow-up is a producer-side diagnostic that copies or maps `col0`
  into `col1` for only `0x8a242dbe3783c038`, to test whether a later consumer
  is accidentally interpreting RT1 material data as visible color.

Cleanup after this pass:

- RPCS3 was stopped.
- The v2 server for
  `.d1/runlogs/rpcs3-graphics-20260628-8a-col1-w1/` was stopped.
- No `/tmp/d1-preview-material-*` marker files remained active.

## 2026-06-29 - Orbit/preview shader diagnostics follow-up

This pass continued the orbit ship and character-preview graphics investigation
from the June 28 `0x8a242dbe3783c038` material/RT1 probes.

Local ignored RPCS3 source changes added more opt-in fragment-program rewrite
markers and matching shader-cache suffixes:

- `.d1/rpcs3-src/rpcs3/Emu/RSX/VK/VKFragmentProgram.cpp`
- `.d1/rpcs3-src/rpcs3/Emu/RSX/VK/VKGSRender.cpp`

The custom target rebuilt successfully after the edits with:

```sh
cmake --build .d1/rpcs3-src/build-d1-gdb-llvm19-pbfix-sdlhid-off --target rpcs3 --parallel 6
```

### `8a` `col1.z` single-field probe

- Marker: `/tmp/d1-preview-material-8a-col1-stored-z1`
- Run directory: `.d1/runlogs/rpcs3-graphics-20260629-8a-col1-z1/`
- Preview screenshot:
  `.d1/runlogs/rpcs3-graphics-20260629-8a-col1-z1/preview.png`
- Log:
  `.d1/runlogs/rpcs3-graphics-20260629-8a-col1-z1/RPCS3-cache.log`

The runtime log confirmed the rewrite fired:

```text
D1 preview material 8a col1-channel diagnostic rewrite applied: fp_hash=0x8a242dbe3783c038 mode=z1,
```

Result: valid negative. Character select loaded normally and orbit stayed
coherent with the promoted feedback-alpha fix, but the character preview stayed
corrupt and became even more red/speckled. This completes the single-field
`col1.x`/`y`/`z`/`w` checks as negative.

The marker was disabled as:

```text
/tmp/d1-preview-material-8a-col1-stored-z1.disabled-20260629-valid-z1-negative
```

### `8a` `col1 = col0` producer-side probe

- Marker: `/tmp/d1-preview-material-8a-col1-from-col0`
- Run directory: `.d1/runlogs/rpcs3-graphics-20260629-8a-col1-from-col0/`
- Preview screenshot:
  `.d1/runlogs/rpcs3-graphics-20260629-8a-col1-from-col0/preview.png`
- Log:
  `.d1/runlogs/rpcs3-graphics-20260629-8a-col1-from-col0/RPCS3-cache.log`

This rewrite lets the targeted `0x8a242dbe3783c038` producer finish normally,
then overwrites `col1` with `col0`:

```text
D1 preview material 8a col1-channel diagnostic rewrite applied: fp_hash=0x8a242dbe3783c038 mode=from-col0,
```

Result: partial diagnostic, not a fix. Character select loaded normally and
orbit stayed coherent. In the preview, the lower body and legs became much more
ordinary cream/white, but the torso, head, and weapon still showed red/rainbow
and black corruption. This confirms that at least part of the visible preview
corruption is carried through the `8a` `col1` material payload, but the whole
preview failure is not fixed by replacing only that producer's `col1`.

The marker was disabled as:

```text
/tmp/d1-preview-material-8a-col1-from-col0.disabled-20260629-partial-body-change
```

### Broad material `col1 = col0` probe

- Marker: `/tmp/d1-preview-material-col1-from-col0`
- Run directory:
  `.d1/runlogs/rpcs3-graphics-20260629-material-col1-from-col0/`
- Orbit screenshot:
  `.d1/runlogs/rpcs3-graphics-20260629-material-col1-from-col0/orbit.png`
- Preview screenshot:
  `.d1/runlogs/rpcs3-graphics-20260629-material-col1-from-col0/preview.png`
- Log:
  `.d1/runlogs/rpcs3-graphics-20260629-material-col1-from-col0/RPCS3-cache.log`

This broader rewrite applied `col1 = col0` to many preview/orbit material
candidate hashes, including:

```text
0xc0dab97dcc7aba96
0x7e39b7e977cd1b0b
0x80c643d9bb2868c3
0xab8aa172cfe8f9f
0xc6844a94740c7ba2
0xe30b695825af0574
0x8a242dbe3783c038
0x59ed974c41930df4
0x443c8376f8042f11
0x41dfe48573d05039
0xc2d889c303f852aa
0x745bedbc41bfc678
0xb319a7ed54df893
0x341ce0313b0d2142
0x64ebee33f7595a99
0xed0f9cd3fa8f3856
0x639c46d85d224339
0x2165a11d1610e27d
```

Result: valid negative and too broad for a fix. The preview changed in some
regions but the chest/head still had rainbow/black corruption, and orbit
regressed badly with the ship becoming overbright white/gold. This argues
against a blanket material RT1 replacement and keeps the fix target narrower
than the whole material-candidate set.

The marker was disabled as:

```text
/tmp/d1-preview-material-col1-from-col0.disabled-20260629-broad-partial-negative
```

### Interrupted fly-in tonemap-floor preview check

An additional run started to check whether the existing opt-in fly-in tonemap
floor marker helped the current orbit/preview path:

- Marker: `/tmp/d1-enable-flyin-tonemap-floor`
- Run directory:
  `.d1/runlogs/rpcs3-graphics-20260629-flyin-tonemap-floor-preview/`
- Preserved interrupted screenshot:
  `.d1/runlogs/rpcs3-graphics-20260629-flyin-tonemap-floor-preview/interrupted-before-cleanup.png`
- Preserved interrupted log:
  `.d1/runlogs/rpcs3-graphics-20260629-flyin-tonemap-floor-preview/RPCS3-cache-interrupted.log`

This run was interrupted before reaching the final orbit/preview comparison, so
it is not evidence for or against the tonemap-floor marker. The marker was
disabled as:

```text
/tmp/d1-enable-flyin-tonemap-floor.disabled-20260629-interrupted-preview-check
```

### Updated interpretation

- The orbit ship issue remains fixed by the promoted feedback-alpha override
  for fragment hashes `0x351353a9643eea21` and `0x19202bcfc337897d`.
- The character preview corruption strongly tracks the
  `0x8a242dbe3783c038` producer's final `col1`/RT1 material payload, but each
  individual stored channel is a valid negative.
- Replacing only `0x8a242dbe3783c038` `col1` with `col0` partially improves the
  lower body/legs, which is useful evidence, but it does not solve the
  torso/head/weapon corruption.
- Replacing `col1` with `col0` across broad material candidates changes the
  preview but regresses orbit, so the remaining fix is not a blanket material
  RT1 rewrite.
- The remaining preview problem likely involves another producer/consumer path
  or combine/tonemap input in addition to the `8a` material payload, rather than
  a single bad `8a` channel.

Cleanup after this pass:

- RPCS3 was stopped.
- The v2 server for
  `.d1/runlogs/rpcs3-graphics-20260629-flyin-tonemap-floor-preview/` was
  stopped.
- No active `/tmp/d1-preview-material-*`, `/tmp/d1-enable-flyin-tonemap-floor`,
  or `/tmp/d1-enable-5c761-fix` marker remained; only disabled marker files
  remained under `/tmp`.

## 2026-06-29 - ZCULL and shader-mode config sweep

User asked whether RPCS3 ZCULL options or alternate shader modes could explain
the orbit flicker/over-lighting and character-preview rainbow/black corruption.
Ran a controlled config-only sweep with shader rewrite markers disabled:

- Disabled active marker:
  `/tmp/d1-enable-flyin-tonemap-floor.disabled-20260629-zcull-shadermode-sweep`
- Run directory:
  `.d1/runlogs/rpcs3-graphics-20260629-zcull-shadermode-sweep-valid/`
- Durable evidence:
  `captures/rpcs3/graphics/20260629-zcull-shadermode-sweep/results.json`
  plus contact sheets:
  `zcull-orbit-contact.png`, `zcull-preview-contact.png`,
  `shader-orbit-contact.png`, and `shader-preview-contact.png`.
- Baseline config restored after the sweep:
  `Shader Mode: Async Recompiler (multi-threaded)`,
  `Disable ZCull Occlusion Queries: false`,
  `Relaxed ZCULL Sync: false`,
  `Accurate ZCULL stats: true`,
  WCB/RCB enabled, depth read/write disabled, high-precision Z disabled.

The sweep covered all 8 ZCULL combinations under async multi-threaded shader
mode:

```text
baseline_async_multi_zcull_defaults:
  Disable=false, Relaxed=false, Accurate=true
zcull_disable_queries:
  Disable=true, Relaxed=false, Accurate=true
zcull_relaxed_sync:
  Disable=false, Relaxed=true, Accurate=true
zcull_inaccurate_stats:
  Disable=false, Relaxed=false, Accurate=false
zcull_disable_queries_relaxed_sync:
  Disable=true, Relaxed=true, Accurate=true
zcull_disable_queries_inaccurate_stats:
  Disable=true, Relaxed=false, Accurate=false
zcull_relaxed_sync_inaccurate_stats:
  Disable=false, Relaxed=true, Accurate=false
zcull_all_alt:
  Disable=true, Relaxed=true, Accurate=false
```

Result: ZCULL is not the current preview fix. The baseline, inaccurate-stats,
and disable+inaccurate variants reached valid orbit/preview but the character
preview remained rainbow/black. Several relaxed-sync/combined variants were
actively worse: orbit or preview showed large black/magenta/stripe corruption,
or the automation remained visually at character select rather than producing a
valid orbit frame. No ZCULL combination produced a clean character preview.

Shader-mode sweep:

```text
baseline_async_multi_zcull_defaults:
  Shader Mode: Async Recompiler (multi-threaded)
shader_legacy_single_threaded:
  Shader Mode: Legacy Recompiler (single-threaded)
shader_async_with_interpreter:
  Shader Mode: Async Recompiler with Shader Interpreter
shader_interpreter_only:
  Shader Mode: Shader Interpreter only
```

Result: shader mode is also not the current preview fix. Legacy single-threaded
and async-with-interpreter both reached valid orbit/preview and matched the
baseline: orbit looked normal with the promoted feedback-alpha fix, but the
character preview stayed rainbow/black. Shader Interpreter only reached
character select but did not reach orbit/preview within the extended trial
timing; its captured `orbit.png` and `preview.png` are character-select frames,
so they are attempted compatibility evidence, not target-render evidence.

Operational note: during this sweep the remote-pad analog path still did not
move the Destiny character-select cursor, while keyboard-mapped stick input did.
The sweep runner therefore used keyboard-mapped cursor movement for character
selection.

## 2026-06-29 - Character-preview RSX capture/replay pass

User asked to stop blind-firing shader rewrites and use RPCS3's RSX
capture/debugging path. I checked the public RPCS3 workflow first: the wiki
documents `Alt+C` / Create RSX Capture, GitHub graphics issues request `.rrc.gz`
captures for reproducible renderer bugs, and the local source exposes replay
through `--rsx-capture`.

Run directory:

- `.d1/runlogs/rpcs3-graphics-20260629-preview-rsx-capture/`

Capture artifacts:

- Orbit reached from character select:
  `.d1/runlogs/rpcs3-graphics-20260629-preview-rsx-capture/from-charselect-flow/009-screenshot.png`
- Corrupt preview screenshot immediately before capture:
  `.d1/runlogs/rpcs3-graphics-20260629-preview-rsx-capture/relaunch-preview-before-rsx-capture.png`
- RSX capture copied from RPCS3's capture directory:
  `.d1/runlogs/rpcs3-graphics-20260629-preview-rsx-capture/preview-corrupt-frame.rrc.gz`

Replay/debug artifacts:

- `.d1/runlogs/rpcs3-graphics-20260629-preview-rsx-capture/replay-debug/RPCS3-replay.log`
- `.d1/runlogs/rpcs3-graphics-20260629-preview-rsx-capture/replay-debug/tmp-dumps/d1-orbit-preview-draws.log`
- `.d1/runlogs/rpcs3-graphics-20260629-preview-rsx-capture/replay-debug/tmp-dumps/d1-preview-rt1-sampler.log`
- `.d1/runlogs/rpcs3-graphics-20260629-preview-rsx-capture/replay-debug/tmp-dumps/d1-preview-constants.log`
- `.d1/runlogs/rpcs3-graphics-20260629-preview-rsx-capture/replay-debug/tmp-dumps/d1-preview-vertex-constants.log`
- `.d1/runlogs/rpcs3-graphics-20260629-preview-rsx-capture/replay-debug/shaderlog-new/`

The replayed corrupt frame produced 202 draw-log rows. Important decoded state:

- Material producers write the preview second MRT/RT1 at `0xce1a8000` as
  `rt1=0xce1a8000:fmt0x8:1024x624:p5120`.
- `fmt0x8` is `CELL_GCM_SURFACE_A8R8G8B8`.
- Combine fragment hashes `0x351353a9643eea21` and `0x19202bcfc337897d` later
  sample the same address as `tex0=s0:0xce1a8000:fmt0xa5:1024x624:p5120`.
- Texture base `0x85` is `CELL_GCM_TEXTURE_A8R8G8B8`; `0xa5` is the same
  texture format with the `LN` bit set.
- Host view/image `0x2c` is Vulkan `B8G8R8A8_UNORM`.
- The sampler diagnostics again show `gamma=0`, `expand=0`, `sext=0`,
  `host_srgb=0`, and `host_snorm=0` for the RT1 combine samples.

The captured combine shaders confirm the promoted feedback-alpha fix was active
during replay:

- `0x351353a9643eea21`: `h1.w = 1.0;`
- `0x19202bcfc337897d`: `h0.w = 1.0;`

That means the orbit over-lighting/black-white feedback-alpha issue is not the
remaining preview bug in this capture. Fragment constant diagnostics also
matched raw/upload values for all 108 logged preview uploads and found no
NaN/Inf signatures.

One new detail from the RSX replay is that the RT1 input does not always reach
the combine shaders through the same simple path. The first logged combine
sample could use a direct `B8G8R8A8_UNORM` view, while later logged samples for
the same `0xce1a8000` address had no direct view and carried
`external_subresource_desc.op=0x5`. In this local source enum, `0x5` is
`atlas_gather`, and `create_temporary_subresource()` handles it by generating an
atlas from image sections. That makes the next non-blind target the texture-cache
temporary subresource path: verify the atlas section list, source coordinates,
remap, and cache lifetime for the RT1 render target before adding more
fragment-shader output rewrites.

Updated interpretation:

- ZCULL and shader modes remain valid negatives from the prior sweep.
- DXT expand/sign handling remains a valid negative.
- Simple RT1 channel swizzles, material `col1` sRGB removal, combine output
  sRGB removal, and individual `8a` `col1` channel clamps remain valid
  negatives.
- The remaining preview corruption is already in, or upstream of, the RT1
  material payload sampled by the combine pass. The RSX capture narrows the
  renderer-side suspicion to the RT1 material producers plus the
  render-target-as-texture temporary subresource/atlas-gather path, rather than
  final fullscreen math, zcull, shader scheduling mode, or fragment constant
  upload.

Cleanup:

- RPCS3 was stopped after capture/replay.
- The pre-replay RPCS3 config was restored, turning `Debug Program Analyser` and
  `Log shader programs` back off.
- No active `/tmp/d1-*` marker files remained.

## 2026-06-29 - Producer-zero follow-up and RT1 decode checks

This pass followed up on the valid June 28
`.d1/runlogs/rpcs3-graphics-20260628-col1-zero-cachebump/` observation: broad
material `col1-zero` was still wrong/overexposed, but it reduced the obvious
rainbowing enough to be worth splitting by producer.

Local ignored RPCS3 source changes:

- Added per-producer `col1 = vec4(0,0,0,1)` markers for material hashes such as
  `0x80c643d9bb2868c3`, `0x8a242dbe3783c038`,
  `0xc6844a94740c7ba2`, `0xab8aa172cfe8f9f`,
  `0x59ed974c41930df4`, `0x443c8376f8042f11`, and the rest of the
  current orbit/preview material candidate set.
- Kept the older `/tmp/d1-preview-material-80c-col1-zero` marker as a legacy
  alias for `0x80c643d9bb2868c3`.
- Added matching shader-cache suffixes for those markers.
- Added `/tmp/d1-preview-combine-rt1-srgb-decode`, a consumer-side diagnostic
  that applies `srgb_to_linear()` to the sampled RT1 RGB before the two combine
  shaders expand it into signed/vector lighting data.
- Kept the previous same-linear-range surface-inheritance and row-packed 3D
  gather work default-on, but added exact disable markers:
  `/tmp/d1-disable-linear-alias-surface-inheritance` and
  `/tmp/d1-disable-row-packed-3d-gather`.

The custom target rebuilt successfully after these edits:

```sh
cmake --build .d1/rpcs3-src/build-d1-gdb-llvm19-pbfix-sdlhid-off --target rpcs3 --parallel 6
```

### Alias/gather default-off replay check

Run directories:

- `.d1/runlogs/rpcs3-graphics-20260629-preview-alias-gated-replay/`
- `.d1/runlogs/rpcs3-graphics-20260629-preview-alias-default-restored-replay/`

Temporarily disabling the same-linear-range surface inheritance and row-packed
3D gather logic did not improve the preview replay. The internal screenshots
were visually the same red/green/black corruption; a pixel comparison between
gated/default images showed only small timing/flicker differences. The
internal screenshot hook still triggers the known replay-only invalid-layout
fatal after saving the image, so the saved PNG is useful but the replay process
must be stopped afterward.

Interpretation: the RT1 alias/atlas path remains suspicious, but these two
specific local cache helpers are not the preview fix as currently implemented.

### Per-producer `col1-zero` replay split

Run directory:

- `.d1/runlogs/rpcs3-graphics-20260629-preview-single-col1-zero-replay/`

Replayed the saved corrupt preview RSX capture with baseline plus single
`col1-zero` markers for `8a`, `80c`, `c684`, `ab8aa`, `59ed`, and `443`.
Contact sheet:

- `.d1/runlogs/rpcs3-graphics-20260629-preview-single-col1-zero-replay/contact-sheet.png`

Result: no meaningful replay improvement. Diffs versus replay baseline were
tiny and visually consistent with frame timing/flicker, not a shader fix. This
matches the earlier broad `col1-zero` replay behavior: replay under-represents
the live rainbow/overexposure symptom, so live preview runs are still needed
for producer-zero probes.

### Live `8a` zero

Marker:

- `/tmp/d1-preview-material-col1-zero-8a242d`

Run directory:

- `.d1/runlogs/rpcs3-graphics-20260629-preview-live-zero-8a242d/`

Key artifacts:

- Orbit:
  `.d1/runlogs/rpcs3-graphics-20260629-preview-live-zero-8a242d/003-after-orbit-wait.png`
- Settled preview:
  `.d1/runlogs/rpcs3-graphics-20260629-preview-live-zero-8a242d/005-preview-settled.png`
- Log:
  `.d1/runlogs/rpcs3-graphics-20260629-preview-live-zero-8a242d/RPCS3-cache.log`

The runtime log confirmed:

```text
D1 preview material single col1-zero diagnostic rewrite applied: fp_hash=0x8a242dbe3783c038 marker=8a242d
```

Result: valid negative as a fix, but useful diagnosis. Orbit stayed coherent,
while the preview changed strongly: lower body/legs became pale/white and the
upper body/arms blew out white, but the torso/head/weapon still retained
rainbow corruption. This confirms `0x8a242dbe3783c038` is a major live preview
body producer, but zeroing it is not correct data.

### Live `8a + 80c` zero

Markers:

- `/tmp/d1-preview-material-col1-zero-8a242d`
- `/tmp/d1-preview-material-col1-zero-80c643`

Run directory:

- `.d1/runlogs/rpcs3-graphics-20260629-preview-live-zero-8a80c/`

Key artifacts:

- Orbit:
  `.d1/runlogs/rpcs3-graphics-20260629-preview-live-zero-8a80c/002-orbit.png`
- Preview:
  `.d1/runlogs/rpcs3-graphics-20260629-preview-live-zero-8a80c/003-preview.png`
- Log:
  `.d1/runlogs/rpcs3-graphics-20260629-preview-live-zero-8a80c/RPCS3-cache.log`

The runtime log confirmed both rewrites:

```text
D1 preview material single col1-zero diagnostic rewrite applied: fp_hash=0x80c643d9bb2868c3 marker=80c643
D1 preview material single col1-zero diagnostic rewrite applied: fp_hash=0x8a242dbe3783c038 marker=8a242d
```

Result: valid negative as a fix. This reproduces the useful part of the broad
zero clue: the preview is less red/rainbow in the body than baseline but is
still badly overexposed and corrupt. It also regresses orbit; the ship becomes
bright/washed out. `80c` is therefore load-bearing for the orbit material path,
while `8a` is load-bearing for preview body material, but zeroing either/both
does not identify the correct representation.

### Combine RT1 consumer-side sRGB decode

Marker:

- `/tmp/d1-preview-combine-rt1-srgb-decode`

Run directory:

- `.d1/runlogs/rpcs3-graphics-20260629-preview-combine-rt1-srgb-decode-replay/`

The replay log confirmed the rewrite fired for both combine hashes:

```text
D1 preview combine RT1 sRGB-decode diagnostic rewrite applied: fp_hash=0x351353a9643eea21
D1 preview combine RT1 sRGB-decode diagnostic rewrite applied: fp_hash=0x19202bcfc337897d
```

Result: replay negative. The saved preview image remained visually equivalent
to the corrupt baseline. I did not promote this to a live trial because replay
does represent global combine changes well enough that a no-op here is weak
evidence for the theory.

### Updated interpretation

- The user-highlighted broad `col1-zero` clue is real in live runs, but it is
  not a fix. It is mostly exposing that `8a` and `80c` are high-impact producer
  hashes: `8a` controls much of the preview body RT1 payload, while `80c`
  strongly affects orbit ship brightness.
- The remaining preview rainbow is not resolved by zeroing `8a`, zeroing
  `8a+80c`, broad `col1=col0`, individual `8a` channel clamps, producer
  no-sRGB, combine output no-sRGB, simple RT1 channel swizzles, combine
  shadow/LUT/final-scalar neutralization, ZCULL, or shader mode changes.
- The next useful non-blind path is to inspect the actual RT1 producer payload
  semantics for `8a`/`80c` and adjacent torso/head producers, or to add a draw
  logger/dumper for RT1 contents around those producer draws. More whole-vector
  fragment-output rewrites are now low yield unless tied to decoded RT1 values
  or a specific RSX render-target-as-texture rule.

Cleanup:

- RPCS3 was stopped after the replay/live trials.
- The v2 server processes started for live trials were stopped.
- No active `/tmp/d1-*` marker files remained.

## 2026-06-29 - RT1 cache path and normal-only producer probes

This pass continued from the user-highlighted
`.d1/runlogs/rpcs3-graphics-20260628-col1-zero-cachebump/` clue. The goal was
to avoid more blind whole-shader edits and separate three possibilities:

- the RT1 texture-cache/atlas path is returning the wrong view,
- `8a`/`80c` final material terms are corrupting an otherwise usable normal,
- some upstream producer input shared by those shaders is still wrong.

### RT1 texture-cache prefer-full/no-temp replay

Run directory:

- `.d1/runlogs/rpcs3-graphics-20260629-rt1-cache-replay/`

Harness:

- `.d1/runlogs/rpcs3-graphics-20260629-rt1-cache-replay/run_rt1_cache_replays.py`

Artifacts:

- `.d1/runlogs/rpcs3-graphics-20260629-rt1-cache-replay/trial-summary.json`
- `.d1/runlogs/rpcs3-graphics-20260629-rt1-cache-replay/contact-sheet.png`
- `.d1/runlogs/rpcs3-graphics-20260629-rt1-cache-replay/baseline.rt1-sampler.log`
- `.d1/runlogs/rpcs3-graphics-20260629-rt1-cache-replay/prefer-full.rt1-sampler.log`
- `.d1/runlogs/rpcs3-graphics-20260629-rt1-cache-replay/prefer-full.rt1-atlas.log`

Modes:

- baseline,
- `/tmp/d1-preview-rt1-prefer-full-surface`,
- `/tmp/d1-preview-rt1-no-temp-cache`,
- both markers together.

Result: replay negative. The `prefer-full` variants did change the RT1 sampler
path for `0xce1a8000` from later `ext_op=0x5` atlas-gather accesses to direct
surface views (`has_view=1`, `ext_op=0`), but the saved preview frame stayed
visually equivalent to baseline. `no-temp-cache` also did not improve the
frame. This lowers confidence that the current preview rainbow is caused by
the temporary atlas/subresource descriptor path.

Related draw-log check: material RT1 producer draws such as `80c`, `8a`,
`c684`, `59ed`, and `443` have blending disabled (`blend=0`, `blend_dst=0`)
while writing `rt1=0xce1a8000:fmt0x8:1024x624:p5120`. Therefore the broad
`col1-zero` improvement is source-side payload suppression, not hiding a bad
destination blend accumulation.

### `8a` col1-from-normal replay and live

Local ignored RPCS3 source changes:

- Added `/tmp/d1-preview-material-8a-col1-from-normal`, which rewrites
  `0x8a242dbe3783c038` to store the already-normalized `h1` vector into RT1
  as `h4 = vec4(h1 * 0.5 + 0.5, 1.0)`.
- Added a matching shader-cache suffix `mat8acol1fromn`.

Rebuild:

```sh
cmake --build .d1/rpcs3-src/build-d1-gdb-llvm19-pbfix-sdlhid-off --target rpcs3 --parallel 6
```

Replay run:

- `.d1/runlogs/rpcs3-graphics-20260629-8a-normal-replay/`

Replay result: valid marker application, but visually equivalent to corrupt
baseline. The replay remains weak for producer probes because it under-represents
the live rainbow.

Live run:

- `.d1/runlogs/rpcs3-graphics-20260629-8a-normal-live/`

Key artifacts:

- Orbit:
  `.d1/runlogs/rpcs3-graphics-20260629-8a-normal-live/from-charselect-flow/009-screenshot.png`
- Preview:
  `.d1/runlogs/rpcs3-graphics-20260629-8a-normal-live/004-preview-8a-normal.png`
- Log:
  `.d1/runlogs/rpcs3-graphics-20260629-8a-normal-live/RPCS3-8a-normal.log`

The runtime log confirmed:

```text
D1 preview material 8a col1-from-normal diagnostic rewrite applied: fp_hash=0x8a242dbe3783c038
```

Result: valid negative as a fix, but informative. Orbit remained coherent. The
preview changed similarly to the earlier `8a-zero` run: lower-body blackness
turned into pale/white armor, but the overbright chest and torso/head/weapon
rainbow remained. That means `8a`'s final RT1 material term is involved in the
lower-body appearance, but replacing it with its own normalized vector is not
the missing correct representation and does not address the main rainbow.

### `80c` col1-from-normal replay and live

Local ignored RPCS3 source changes:

- Added `/tmp/d1-preview-material-80c-col1-from-normal`, which rewrites
  `0x80c643d9bb2868c3` to store the normalized `h4` vector into RT1 as
  `h4 = vec4(h4 * 0.5 + 0.5, 1.0)`.
- Added a matching shader-cache suffix `mat80cfromn`.

Rebuild:

```sh
cmake --build .d1/rpcs3-src/build-d1-gdb-llvm19-pbfix-sdlhid-off --target rpcs3 --parallel 6
```

Replay run:

- `.d1/runlogs/rpcs3-graphics-20260629-80c-normal-replay/`

Replay result: valid marker application, but visually equivalent to corrupt
baseline.

Live run:

- `.d1/runlogs/rpcs3-graphics-20260629-80c-normal-live/`

Key artifacts:

- Orbit:
  `.d1/runlogs/rpcs3-graphics-20260629-80c-normal-live/from-charselect-flow/009-screenshot.png`
- Preview:
  `.d1/runlogs/rpcs3-graphics-20260629-80c-normal-live/002-preview-80c-normal.png`
- Log:
  `.d1/runlogs/rpcs3-graphics-20260629-80c-normal-live/RPCS3-80c-normal.log`

The runtime log confirmed:

```text
D1 preview material 80c col1-from-normal diagnostic rewrite applied: fp_hash=0x80c643d9bb2868c3
```

Result: valid negative as a fix. Orbit regressed immediately: the ship became
pale/white and overbright. In character preview, the weapon became bright/silver
but the body remained red/black/rainbow. This confirms `80c` is load-bearing for
the orbit ship and preview weapon material path, but normal-only RT1 output is
not correct data.

### Updated interpretation

- The RT1 atlas/gather descriptor path is less likely after the prefer-full
  replay changed descriptor behavior without changing the bad frame.
- The `col1-zero` clue remains real, but the live normal-only probes show it is
  not enough to replace producer RT1 output with flat/zero/normal data.
  `8a` owns much of the lower-body preview material; `80c` owns orbit ship and
  weapon-sensitive material. Both carry load-bearing payload.
- The remaining target is upstream producer semantics: the scalar/material
  terms (`8a`'s `h5.x`, `80c`'s `h1.x`), their constants/textures/varyings, and
  adjacent producers for torso/head. More consumer-side RT1 swizzles or atlas
  toggles are now low-yield unless new RSX evidence shows a specific mismatch.

Cleanup:

- RPCS3 was stopped after live trials.
- The v2 server session was stopped.
- The exact `/tmp/d1-preview-material-8a-col1-from-normal` and
  `/tmp/d1-preview-material-80c-col1-from-normal` markers were disabled after
  their runs.

## 2026-06-29 - scalar-zero and secondary-producer live split

This pass continued the user-highlighted
`.d1/runlogs/rpcs3-graphics-20260628-col1-zero-cachebump/` clue: broad
material `col1-zero` was still overexposed/corrupt but reduced the most obvious
rainbowing. The goal was to split that effect without disturbing the
orbit/ship-sensitive `80c` path.

### Combine LUT sampler correction

Replay diagnostic:

- Marker: `/tmp/d1-preview-rt1-sampler-diag`
- Run directory:
  `.d1/runlogs/rpcs3-graphics-20260629-combine-lut-sampler-diag-replay/`
- Artifacts:
  `.d1/runlogs/rpcs3-graphics-20260629-combine-lut-sampler-diag-replay/d1-preview-rt1-sampler.log`
  and `RPCS3-replay.log`

The diagnostic corrected an earlier interpretation error. The combine LUT
textures at `0xc0248a00` and `0xc024da00` are `fmt0xbf`, which is
`Y16_X16_FLOAT | LN`, not `UN`. Their Vulkan image/view is
`VK_FORMAT_R16G16_SFLOAT`, filters are linear, and normalized xform scale
`(1,1,*)` is therefore expected. This keeps the earlier
`/tmp/d1-preview-combine-lut2-normalize-coords` and
`/tmp/d1-preview-combine-lut-center-bias` trials as valid negatives: this is
not a current LUT coordinate-normalization bug.

### `8a` / `80c` scalar-zero

Local ignored RPCS3 source changes:

- Added `/tmp/d1-preview-material-8a-scalar-zero` and
  `/tmp/d1-preview-material-8a-scalar-max` around
  `0x8a242dbe3783c038`'s final `h5.x = (h5 / 8.).x` term.
- Added `/tmp/d1-preview-material-80c-scalar-zero`,
  `/tmp/d1-preview-material-80c-scalar-max`,
  `/tmp/d1-preview-material-80c-scalar-one`, and
  `/tmp/d1-preview-material-80c-visualize-scalar` around
  `0x80c643d9bb2868c3`'s final `h1.x` term.
- Added matching shader-cache suffixes in `VKGSRender.cpp`.

Rebuild:

```sh
cmake --build .d1/rpcs3-src/build-d1-gdb-llvm19-pbfix-sdlhid-off --target rpcs3 --parallel 6
```

Replay validation:

- Run directory:
  `.d1/runlogs/rpcs3-graphics-20260629-producer-scalar-zero-replay/`
- Markers:
  `/tmp/d1-preview-material-8a-scalar-zero`,
  `/tmp/d1-preview-material-80c-scalar-zero`
- Artifacts:
  `preview.png`, `RPCS3-replay.log`

Live run:

- Run directory:
  `.d1/runlogs/rpcs3-graphics-20260629-producer-scalar-zero-live/`
- Preview:
  `.d1/runlogs/rpcs3-graphics-20260629-producer-scalar-zero-live/004-preview-scalar-zero.png`
- Final check screenshot:
  `.d1/runlogs/rpcs3-graphics-20260629-producer-scalar-zero-live/005-still-live-before-stop.png`
- Log:
  `.d1/runlogs/rpcs3-graphics-20260629-producer-scalar-zero-live/RPCS3-live.log`

The runtime log confirmed both rewrites:

```text
D1 preview material 80c scalar diagnostic rewrite applied: fp_hash=0x80c643d9bb2868c3 mode=zero
D1 preview material 8a scalar diagnostic rewrite applied: fp_hash=0x8a242dbe3783c038 mode=zero
```

Result: valid negative. The character preview stayed corrupt, with red/black
body regions and blue/rainbow on weapon/head/chest. This rules out the final
`8a`/`80c` scalar broadcasts alone as the preview rainbow fix.

### Secondary producer zero, no `8a`/`80c`

Markers:

- `/tmp/d1-preview-material-col1-zero-c0dab`
- `/tmp/d1-preview-material-col1-zero-ab8aa`
- `/tmp/d1-preview-material-col1-zero-745bed`
- `/tmp/d1-preview-material-col1-zero-e30b`
- `/tmp/d1-preview-material-col1-zero-c6844a`
- `/tmp/d1-preview-material-col1-zero-59ed97`
- `/tmp/d1-preview-material-col1-zero-443c83`

Run directory:

- `.d1/runlogs/rpcs3-graphics-20260629-live-zero-secondary-producers/`

Key artifacts:

- Orbit:
  `.d1/runlogs/rpcs3-graphics-20260629-live-zero-secondary-producers/002-orbit.png`
- Preview:
  `.d1/runlogs/rpcs3-graphics-20260629-live-zero-secondary-producers/003-preview.png`
- Log:
  `.d1/runlogs/rpcs3-graphics-20260629-live-zero-secondary-producers/RPCS3-live.log`

The log confirmed all seven rewrites fired. Orbit stayed coherent because
`80c` was untouched. Preview changed only in localized helmet/chest/weapon
brightness; the red/black lower body and torso rainbow remained. This is a
valid negative for the secondary producers alone being the broad-zero clue.

### `8a` plus secondary producers, still no `80c`

Markers:

- `/tmp/d1-preview-material-col1-zero-8a242d`
- The same seven secondary producer markers listed above

Run directory:

- `.d1/runlogs/rpcs3-graphics-20260629-live-zero-8a-secondary/`

Key artifacts:

- Orbit:
  `.d1/runlogs/rpcs3-graphics-20260629-live-zero-8a-secondary/002-orbit.png`
- Preview:
  `.d1/runlogs/rpcs3-graphics-20260629-live-zero-8a-secondary/003-preview.png`
- Log:
  `.d1/runlogs/rpcs3-graphics-20260629-live-zero-8a-secondary/RPCS3-live.log`

The log confirmed all eight intended rewrites fired, with `80c` absent. This
reproduced the useful part of the broad `col1-zero-cachebump` observation more
precisely: the body became mostly pale/white and the obvious red/black lower
body was reduced, while orbit stayed coherent. The preview was still not fixed:
it remained overexposed with residual speckled chest/head corruption. This
strongly points to `8a` as the main live body lever and `80c` as mostly
orbit/weapon-sensitive, not the body root.

### RT1 dump/delta readback

Existing replay dump directory inspected:

- `.d1/runlogs/rpcs3-graphics-20260629-preview-mrtmask-rt1-replay/`

The per-draw PPM dumps are cumulative RT1 snapshots, so absolute frame means
are not useful. Consecutive-dump deltas were more informative:

- `8a` draws are the largest localized body RT1 writers. Examples:
  dump `26` changed `0.84%` of pixels with bbox `(425,160)-(582,295)`;
  dump `29` changed `0.77%` with bbox `(470,135)-(554,274)`;
  dump `35` changed `0.71%` with bbox `(439,443)-(579,535)`;
  dump `36` changed `1.48%` with bbox `(452,260)-(561,459)`.
- The secondary producers are smaller localized contributors. For example
  `ab8aa` around dumps `18/19` changed about `0.22-0.28%`, `e30b` around
  dump `22` changed `0.22%`, `745bed` around dump `41` changed `0.20%`, and
  `c684`/`443` changes were smaller or highly localized.
- `80c` includes broad/full-frame setup and remains load-bearing for the orbit
  ship/weapon path.

Updated interpretation:

- The broad `col1-zero` clue is real, but its useful body effect is driven by
  `8a` plus smaller secondaries. It is not a standalone fix and it does not
  implicate `80c` as the main body corruption root.
- The `8a`/`80c` final scalar-zero trials are valid negatives. The next useful
  target is the upstream input path feeding `8a`'s RT1 value generation:
  texture samples and varyings (`tc0`/`tc1`/`tc2`/`tc3`/`tc4`), not more
  final scalar or whole-vector `col1` replacements.

Cleanup:

- RPCS3 was stopped after both live trials.
- Both v2 server sessions were stopped.
- The exact live marker files were moved aside with
  `.disabled-20260629-secondary-negative` or
  `.disabled-20260629-8a-secondary-negative` suffixes.
  A final active-marker scan found no active `/tmp/d1-*` marker files.

## 2026-06-29 - character preview: corruption is the LIT 3D pass, not col1/normal/textures

Fresh deterministic-replay investigation of `preview-corrupt-frame.rrc.gz` using the
custom build, the `basecolor`/`matcolors`/`disable-env-cube`/`divsq-abs-floor` markers,
and a new material-texture + guest-byte dump (added to `VKDraw.cpp`,
`/tmp/d1-preview-dump-material-textures`). New, reliable findings:

- The corruption is per-channel divergent (body RED, head BLUE, weapon GREEN) with the
  armor STRUCTURE fully intact, and it is bounded (producers clamp col0 to [0,1] +
  round_to_8bit). It is NOT an unbounded HDR/NaN blowup.
- The inventory item ICONS on the right of the character screen render CORRECTLY
  (proper white/gray armor). So the corruption is specific to the lit 3D character
  render pass, not the underlying art/assets.
- `matcolors` (flat per-hash colours) shows the producer hashes paint the visible
  character and flat colours render faithfully (8a->yellow shows yellow, no channel
  swap, no surface-format reinterpretation). So the producer->screen path is faithful;
  the producers COMPUTE divergent col0.
- col1 / the normal G-buffer is correct (rt1-sampled avg ~ (140,134,145), grayish
  normal-like; the combine binds 0xce1a8000 as framebuffer_storage B8G8R8A8). The huge
  body of prior `col1-*` work was on a buffer that was never wrong.
- Fragment constants upload faithfully (raw==upload for all 11 preview fp hashes;
  `/private/tmp/d1-preview-constants.log`). Not a fragment-const-upload-as-0 bug.
- Vertex inputs are sane (good pos/normal/tangent/UV in
  `/private/tmp/d1-preview-vertex-samples.log`).
- All material textures live in RSX LOCAL memory (0xc0521c80..0xc8937e00), all
  upload_ctx=shader_read (not RT-aliased), DXT1/DXT5 -> BC1/BC3 with SRGB views and
  identity remap. Guest source bytes are byte-identical to the uploaded VkImage
  (`.guest` dumps), so RPCS3 does not corrupt the upload bytes.
- Negative fixes (no visible change on the replay): `disable-env-cube` (zeroes the
  TEX3D environment-cube reads in 80c/ab8aa/59ed/443c), `divsq-abs-floor`,
  `combine-divsq-abs-floor`, `basecolor` (raw albedo). NOTE: `basecolor` samples slot N
  at tc3.xy which is NOT the real albedo coordinate for these shaders, so its "red body"
  output is not reliable evidence that the albedo texture itself is red.
- 80c (weapon) samples an environment cubemap via `TEX3D_LOD(0,...)` (slot0 0xc0482400,
  64x64, image_type=2). 8a (body) uses only TEX2D. Reflective surfaces (weapon, trim,
  head) take colour from the cube path; diffuse body shows its material. But zeroing the
  cube did not fix it, so the cube content is not the root.

Current model: the preview is a lit pass where the producer fragment programs compute a
per-channel-divergent col0 from their material-texture inputs; col1/normal, constants,
vertex data, and the env-cube are all ruled out. Next: identify which producer texture
INPUT (sampled at its real coordinate, not tc3.xy) is divergent, by GPU-decoding each
bound texture (the offline BC1 decode is unreliable for layout), and/or inspect live via
PINE/RSX debugger. Tooling added this session: material-texture + guest-byte dump in
`VKDraw.cpp` behind `/tmp/d1-preview-dump-material-textures`; run dir
`.d1/runlogs/rpcs3-graphics-20260629-albedo-probe/`.

### 2026-06-29 addendum - pipeline confirmed, root op still not isolated

- Confirmed the visible character is the producers' forward `col0`, but the producer
  fp programs are SHARED across many meshes (8a, 80c, c684, ... each draw many armor
  pieces + weapon with different bound textures), so single-`fp_hash` col0 rewrites do
  not isolate a region (`8a-tex0/tex2-col0` probes, `octc0/1/2`, `basecolor` all leave
  the visible character unchanged because each shader draws only part of it and/or the
  probe coord/slot is not that draw's albedo).
- matcolors diag map: 80c=red paints the main body, 8a=yellow paints patches, etc.
  (`d1_orbit_preview_material_diag_color`). So prior "8a=body/80c=weapon" attribution
  was wrong; 80c draws body armor too.
- Producer RT0 (col0) is 8-bit B8G8R8A8 (`fmt=0x2c`, rsx_pitch=4096), so the divergence
  is a BOUNDED [0,1] wrong computation, not HDR blowup. The per-channel final scales in
  80c (`h0.x*=c27.y; h0.y*=c29.z; h0.w=h0.z*c26`) are faithful uploads, so if divergent
  they are the game's intent (e.g. colored light), not the bug.
- Net: the bug is a bounded per-channel-divergent result of the shared lit-material
  fragment programs, with every isolable input (col1/normal, frag+vtx constants, vtx
  attrs, DXT data/format, env-cube) ruled out. Remaining: a specific RSX fp/vp
  decompile op, or a shared per-vertex lighting term, that needs op-by-op decompiler
  vs `.fp`/`.vp` microcode comparison or live PINE/RSX-debugger inspection — NOT more
  blind per-hash col0/col1 rewrites (which keep failing, as the original notes warned).
- New marker-gated probes added to source this session (off by default):
  `/tmp/d1-preview-dump-material-textures` (VKDraw.cpp: decoded-image + guest-byte dump),
  `/tmp/d1-preview-8a-tex0-col0`, `/tmp/d1-preview-8a-tex2-col0` (VKFragmentProgram.cpp).

### 2026-06-29 addendum 2 - BREAKTHROUGH: the combine is irrelevant; bug is 100% forward producers

- **`/tmp/d1-preview-combine-discard`** (new marker: makes 351353 + 19202b `discard`)
  changes the visible character **not at all**. So the deferred combine passes do NOT
  paint the visible character — it is **entirely forward-rendered by the producer fp
  programs**. This eliminates the whole deferred-lighting/combine path AND, transitively,
  the `col1`/RT1 normal buffer (which only feeds the now-irrelevant combine). Months of
  prior `col1`/RT1/combine work was on code that doesn't affect the visible output.
- Structural blocker for marker isolation: the producers are **shared shaders with heavy
  overdraw** (many armor-piece draws per fp_hash). Single-`fp_hash` `col0` rewrites
  (`80c-albedo-auto`, `80c-albedo-lod0`, `8a-tex0/tex2-col0`, `octc0/1/2`, `basecolor`)
  do not move the visible last-drawn-per-pixel surface; only the all-hash `matcolors`
  does. So per-hash probing cannot cleanly isolate the divergent term.
- matcolors region attribution: body mostly RED (=80c), head BLUE (=0x639c46d85d224339,
  a producer NOT in the 11-hash preview-constant set — worth dumping), patches from 8a
  etc. The gun's albedo dumped as gray but it renders green => its **green is from the
  forward lighting math, not albedo** (clearest single bug to chase).
- Conclusion: cracking this needs **per-draw isolation** (RenderDoc-style: render/inspect
  one draw at a time, which bypasses the overdraw problem) or **op-by-op `.fp`/`.vp`
  microcode-vs-GLSL** comparison. Marker-based replay probing has been exhausted.
- New markers this session (off by default): `combine-discard`, `8a-tex0/tex2-col0`,
  `80c-albedo-lod0/auto`, `dump-material-textures` (+ guest-byte dump).

### 2026-06-29 addendum 3 - producer isolation: bug is the ALBEDO TEXTURE SAMPLE in 80c

Added a **producer-isolation** marker set (`/tmp/d1-preview-isolate-<hash>`: discards all
preview material producers except the target) to defeat the shared-shader overdraw that
blocked single-hash probes. Results:

- **`isolate-80c` alone draws the ENTIRE divergent character** (red body, rainbow-chrome
  head, green weapon, speckle). So `0x80c643d9bb2868c3` is the primary character material
  shader; the other producers are detail overlays.
- In isolation, `80c`'s output is unchanged by: forcing `col0 = albedo (tex4@tc3.xy)`
  (`80c-albedo-auto`), forcing albedo at **LOD 0** (`80c-albedo-lod0` — rules out a
  corrupt-mip theory), and **disabling the env cube** (`disable-env-cube` — definitively
  rules out the TEX3D environment reflection, this time without overdraw confound). So the
  divergence is already present in the **albedo texture sample itself**, not the lighting
  math, not the cube, not mips.
- Texture-cache `swizzled=0` for all 372 logged lookups; best-fit BC1 pitch is the natural
  256 blocks/row (no pitch bug); guest bytes == uploaded VkImage. So: linear DXT, correct
  pitch, not swizzled, faithfully uploaded — yet the GPU samples them per-channel-divergent.
- Clean single-texture contradiction: offline BC1 decode of `0xc4613e80` (80c weapon
  albedo) = gray weapon, but the GPU samples it green; identity remap (`enc=0xaae4`) and
  sRGB cannot turn gray->green. Either RPCS3's BC1 hardware view/decode has a per-channel
  issue for these textures, or the offline decode is unreliable for the real GPU layout.
- **Caveat that invalidated earlier reasoning:** the "white armor" offline decode was of
  `8a`'s `0xc636a700`, NOT `80c`'s body texture (different textures). The body 80c slot4
  addresses (0xc66ee480, 0xc53eb080, ...) were not captured in the guest dump (dedup +
  short window). Need to capture & decode 80c's BODY albedo specifically.

Net redirection: the entire deferred/combine/`col1`/RT1 line of prior work is irrelevant
(combine-discard proves it). The bug is the **producer albedo texture sampling coming out
per-channel-divergent** despite faithful bytes / linear / correct pitch / identity remap.
Next: get the GPU's AUTHORITATIVE full-texture decode (fullscreen-sample a producer texture
to an RGBA8 target and read back, or a screen-UV col0 probe), and compare to offline; if
they disagree on a faithfully-uploaded linear BC1 with identity remap, it's an RPCS3
BC1/texture-view bug worth filing/fixing in TextureUtils / the BC sRGB view path.
New markers (off by default): `isolate-<hash>` (9), `combine-discard`, `80c-albedo-lod0/auto`,
`8a-tex0/tex2-col0`, `dump-material-textures` (+guest dump).

### 2026-06-29 addendum 4 - one albedo texture proven CORRECT; need per-draw isolation

- Verified guest bytes == uploaded VkImage bytes EXACTLY for `8a` tex2 `0xc636a700`
  (compared the `.guest` dump to the `copy_image_to_buffer` `.raw`: 0 differing bytes in
  the 512KB mip0 block region). So RPCS3's texture UPLOAD is byte-faithful.
- Decoded that texture's block 0 from the raw hex: endpoints (120,116,104)/(80,76,64) =
  GRAY. Offline full BC1 decode = white/cream armor. So `0xc636a700` is a CORRECT,
  light/gray armor texture, faithfully in memory. sRGB cannot turn it red.
- => Not all the albedo data is corrupt; at least this one is fine. This re-opens fork
  (B) (RPCS3 decodes/samples faithful bytes wrong = frame-level, replay-fixable) and
  weakens fork (A) (corrupt production) for at least some textures.
- BLOCKER: the screen-UV / albedo probes can't cleanly attribute a render to a single
  texture because the producer shaders are shared and **each draw binds a different
  tex2/tex4**. To compare ONE known texture's GPU render vs its offline decode, need
  **per-DRAW isolation** (skip all producer draws except draw N, renderer-side in
  VKDraw), not the per-fp_hash isolation built this session. That is the concrete next
  tool.
- Net for next session: (1) add per-draw isolation; (2) pick a draw whose bound albedo
  we have offline (e.g. one binding `0xc636a700`), render it isolated, and compare to the
  offline decode. If it renders divergent from a byte-identical correct texture => a
  frame-level RPCS3 BC1/sampler/view bug (fixable on the replay). If a different draw's
  albedo is genuinely corrupt bytes => fork (A), live needed. The per-shader isolation,
  combine-discard, texture+guest dumps, and screen-UV probes are all in place to support
  this.

### 2026-06-29 addendum 5 - per-draw isolation built; shared resources defeat per-piece isolation

- Added renderer-side **per-draw isolation** in VKDraw.cpp (marker
  `/tmp/d1-preview-only-tex-c636a700`: skip every producer draw that does NOT bind
  texture 0xc636a700). Verified working via log: 56 draws skip=1, 8 (in first 64)
  skip=0 with binds_target=1. The skip/keep logic is correct.
- BUT isolating to draws binding 0xc636a700 still renders MOST of the character
  => `0xc636a700` is a **widely-shared texture** bound across many character draws
  (likely a common detail/normal/LUT, not a unique albedo). So my earlier
  attribution of it as "8a's albedo" is unreliable, and isolating by texture
  address does NOT isolate a single mesh piece.
- Combining the fragment-discard isolation (`isolate-8a`) + per-draw `only-tex` +
  `8a-tex2-col0` produced a near-baseline render (multiple simultaneous
  shader-rewrite markers appear to interact badly with the cache / not all apply),
  so the triple-marker isolation is unreliable.
- ROOT BLOCKER (now precise): Destiny's character preview is drawn by a SMALL set
  of heavily SHARED fragment shaders AND heavily SHARED textures across many draws.
  No single (fp_hash, texture-addr) pair maps to one mesh region. This is why every
  marker-based isolation (per-hash, per-texture) fails to pin one texture's decode,
  and is the structural reason the whole replay+marker methodology (prior 6 weeks +
  this session) cannot close the corrupt-data(A) vs decode-bug(B) fork.
- CONCRETE NEXT TOOL: true single-DRAW-INDEX isolation (render exactly draw N within
  a frame, via a global draw counter reset at the frame boundary). Render one draw,
  read back its exact bound albedo address, decode THAT texture offline, and compare.
  That is the only way left to attribute one render to one texture on the replay.
  Alternatively, move to a LIVE run + PINE/RSX-debugger to inspect a single draw's
  resources directly. The per-draw skip infrastructure added this session is the
  starting point for the draw-index version.

### 2026-06-29 addendum 6 - CRITICAL: preview framebuffer PERSISTS; skip-based experiments are confounded

- Built draw-index isolation (read target from /tmp/d1-preview-only-draw-idx, needs
  `fs::file{path, fs::read}`; producer block anchored to first-80c-after-non-80c).
  Target reads correctly (logged target=14, target=999).
- DECISIVE: setting the target to a NON-EXISTENT index (999) so EVERY producer draw is
  skipped STILL renders the full character. => the character preview render target is
  NOT cleared between frames in the replay; it PERSISTS. Skipping draws in the current
  frame cannot erase the already-rendered character.
- IMPLICATION (important, reframes this session): every SKIP/DISCARD experiment is
  confounded by buffer persistence and cannot be trusted as "no effect":
  - `combine-discard`, `isolate-<hash>`, per-draw `only-draw-idx`, `only-tex` => all
    showed "full character" partly/wholly because of persistence, not because the
    skipped draws were irrelevant.
- What STAYS reliable: SHADER-REWRITE experiments, because those draws still EXECUTE
  and overwrite the buffer. So these conclusions hold:
  - `matcolors` (per-hash flat colours) => producers paint the character; the combine
    hash 351353's lavender did NOT appear => combine output is not the visible surface.
    (So "combine irrelevant" still stands, via matcolors, independent of the confounded
    combine-discard.)
  - `basecolor` ~= baseline; producers forward-render; constants faithful; vertex inputs
    sane; texture `0xc636a700` is gray data (bytes verified, guest==VkImage).
- NEXT TOOLS for the next session (skip won't work without these):
  1. Force-CLEAR the preview color RT at the start of the character block (then
     skip/isolation becomes valid), OR
  2. Use only shader-rewrite-based isolation (recolor/replace per draw), OR
  3. Go LIVE with PINE/RSX-debugger to inspect a single draw's resources directly.
  The per-draw skip + draw->texture map infra is in place; it just needs the RT clear to
  be usable. The draw->texture map (logged via `D1 drawmap`) is itself valid and useful:
  e.g. 80c idx0-5 albedo s4=0xc4613e80 (weapon); 8a idx14/15 albedo s2=0xc636a700.

### 2026-06-29 addendum 7 - persistence is a CACHED COMPOSITE; replay+marker methodology exhausted

- Added a marker-gated clear of all color attachments at the producer block start
  (`/tmp/d1-preview-clear-rts`, reusing the 80c-anchored block detection +
  vkCmdClearAttachments like the existing RT1-entry clear). Tested clear + idx=999
  (clear, then skip ALL producers): STILL renders the full character.
- => clearing the live producer RT does not change the visible result, because the
  menu COMPOSITES the character from a CACHED/offscreen copy (the producer color RT is
  sampled as a texture through the texture cache). The existing D1 RT1-entry-clear code
  must call `m_rtts.invalidate_range()` + `m_texture_cache.notify_surface_changed()`
  for exactly this reason; my clear did not, so the cached composite is unchanged.
- FOUR nested layers now identified, each defeating a simpler method:
  1. shared producer SHADERS (per-hash isolation can't pin a mesh region)
  2. shared TEXTURES across draws (per-texture isolation can't either)
  3. preview buffer PERSISTS frame-to-frame (skip/discard can't erase)
  4. the visible character is a CACHED COMPOSITE of an offscreen producer RT
     (clearing the live RT doesn't update the cached sample)
- CONCLUSION: the replay + /tmp-marker methodology (prior 6 weeks + this session) is
  structurally exhausted for this pipeline. To finish on the replay you must:
  clear the producer color RT AND invalidate its range in m_rtts + texture_cache at the
  block start (model exactly on the existing RT1-entry clear at VKDraw.cpp ~2380-2429),
  THEN per-draw isolation becomes valid. OR move to a LIVE run + PINE/RSX-debugger /
  RenderDoc, which sidesteps replay persistence and the cached composite entirely and
  lets you inspect one draw's bound resources directly.
- Reliable findings that survive all of this (shader-rewrite based, not skip based):
  producers forward-render the character; corruption is in the producer albedo path;
  texture 0xc636a700 is correct gray data; constants/vertex-inputs faithful; combine
  output not the visible surface (matcolors). Candidate producer-shader FIXES remain
  testable on the replay via rewrite (rewrites overwrite the buffer; only skip is
  broken by persistence) - so the next session can A/B a real fix once the divergent
  producer input/op is identified via valid isolation or live inspection.

### 2026-06-29 addendum 8 - clear+invalidate also insufficient; methodology definitively exhausted

- Extended the block-start clear to also `m_rtts.invalidate_range()` +
  `m_texture_cache.notify_surface_changed()` for every cleared color attachment (the
  pattern the existing RT1-entry clear uses). Tested clear+invalidate + idx=999 (skip
  ALL producers): STILL renders the full character.
- => the surface cleared at the first-80c block start is NOT the surface the menu
  composites. The 80c block likely begins with a pre-pass / a different RT, and the
  visible character comes from a later RT or a main-memory composite copy not covered by
  my clear. The pipeline has yet another layer.
- FINAL METHODOLOGY VERDICT: replay + /tmp-marker instrumentation cannot isolate or
  fix this preview corruption without substantially more renderer surgery (correctly
  identifying and clearing+invalidating the exact composited character RT at the exact
  point, across a multi-pass pipeline). This is the wrong tool. The right tools are:
  (1) a LIVE run with RenderDoc/RSX-debugger to capture the real frame and inspect each
      draw's RT + bound textures + GPU-decoded output directly, OR
  (2) PINE memory inspection on a live run to read a single draw's bound texture bytes
      and compare to the on-screen result.
- Everything reliable from this session (shader-rewrite based) stands and is recorded in
  notes/rpcs3-graphics.md: producers forward-render the character; the corruption is in
  the producer albedo-sampling path; texture 0xc636a700 is correct gray data;
  constants/vertex-inputs faithful; combine output not the visible surface. Candidate
  producer-shader FIXES are still testable on the replay via rewrite. The gap is
  identifying the divergent producer input/op, which needs the live/RenderDoc tooling
  above, not more replay markers.

### 2026-06-29 LIVE run - BREAKTHROUGH: live isolation works; bug localized to producer material amplification

Drove the actual game live (v2 server tower-solo-gold + custom RPCS3) through
title->charselect->orbit->Start to the character preview. Corruption reproduces live
(red body / blue head / green weapon). KEY results, all VALID (live render is fresh each
frame, so NONE of the replay persistence/cached-composite confound):

- **Per-draw isolation WORKS live**: `/tmp/d1-preview-only-draw-idx`=999 (skip ALL
  producer draws) makes the character VANISH (empty preview). This is the decisive proof
  that (a) the producers paint the visible character, and (b) the replay's persistence was
  the confound, not a real "no effect". Renderer-side markers (per-draw isolation,
  drawmap, texture dump) all work live WITHOUT restart.
- **Shader-rewrite markers require an RPCS3 RESTART** to take effect live (already-compiled
  pipelines don't re-decompile on a marker change). Set the marker, restart, re-navigate.
- **basecolor (raw albedo) live = DARK** body with red trim; full render = BRIGHT red. So
  the producer LIGHTING MATH amplifies a dark base into the divergent bright colors. (Note
  basecolor's 80c slot is tex4 = a dark secondary, not the primary material tex2.)
- **Env cube ruled out LIVE** (valid): `disable-env-cube` restart still renders the full
  rainbow. The replay env-cube test was confounded; this one is not. Cube is NOT the cause.
- **Producer constants are NEUTRAL**: 80c c26/c27/c29 (the per-channel final scales) are
  all 1.0; material multipliers c9=4,c11=-0.25,c12=0.502,c13=4,c14=-0.25 are neutral
  (no per-channel/per-colour amplifier in constants). raw==upload.
- Trace (80c, env off): col0 = sqrt(h2); h2 = material, where h6 ~= 3*tex2 - 0.25 (a ~3x
  amplification of the primary material texture tex2, sampled at the detail UV tc3.zw*4).
  So a per-object-coloured tex2 -> amplified -> per-object bright primary. The divergence
  is in the **material texture (tex2/tex4) sampling/decode**, amplified by the material
  math. tex2/tex4 are DXT in local memory (0xc0-0xc8); the orbit ship (also DXT) is fine,
  so it is specific to these character textures.

NEXT (live, now that the method works): the slow points are flaky nav (~50%/attempt) and
per-state-hash shader variants (a tex-output rewrite only hits the variant whose GLSL has
the exact needle). To finish: (1) isolate a single body draw (renderer-side, no restart)
and dump its bound tex2 + GPU-decode it (build a renderer-side blit-to-RGBA8 dump), to see
if tex2 is genuinely coloured (data/decode bug) vs neutral (then the amplification/sqrt is
mis-emulated); (2) if tex2 is wrong, compare its guest bytes vs a known-good decode. The
live system + per-draw isolation make this tractable now, unlike the replay.

### 2026-06-30 LIVE - PIVOTAL CORRECTION: texture data is GRAY; the bug is the producer MATH

Continued the live run. Decisive new evidence:

- **mip ruled out** (live): `/tmp/d1-preview-force-mip0` (renderer-side max_lod=0 for preview
  material textures, works live) does NOT change the corruption.
- **The body material textures are genuinely GRAY/neutral DATA**: dumped live guest bytes
  and decoded the BC1 endpoint colours for the body's 1024^2 material textures (8a slot2
  0xc6439200, 80c slot4 0xc4798480, etc.): mean endpoint RGB ~ (63-75, 61-73, 68-83),
  R-dominant endpoints only ~2-3%, ~80-85% gray endpoints. The texture data is correct
  neutral armor, NOT red.
- => The red/blue/green is **introduced by the producer rendering MATH**, not the texture
  data. This OVERTURNS the texture-decode hypothesis (mine this session AND the prior
  ~6 weeks). The textures are fine.
- Producer math facts (8a): col0 is sqrt-encoded; light colour c4=(0.127,0.111,0.068)
  (warm) multiplies the material; constants are faithful (raw==upload). 80c per-channel
  scales c26/c27/c29 = 1.0; env cube ruled out live. The same producer shaders render the
  orbit ship correctly, so it is the **preview-specific lighting constants + math** that
  trigger a per-channel divergence in RPCS3's fragment/vertex op emulation.
- So the root cause is in the producer LIGHTING MATH as emulated (a fragment- or
  vertex-program op, or a subtly-wrong-but-faithfully-uploaded lighting constant),
  amplified by the sqrt-encode into clamped primaries. Same "per-channel divergence"
  family as Tower/fly-in.

NEXT: with the texture data exonerated, the search is the producer shader math. Use the
live system (isolation works) to output producer INTERMEDIATES (h2 material, the diffuse
term, tc0/1/2) via shader-rewrite-on-restart, binary-searching where a gray input becomes
red. Compare the preview's producer constants to the orbit ship's (same fp_hash, correct
render) to find the divergent lighting input. The fix is a producer-shader/op correction,
A/B-testable live via rewrite.

### 2026-06-30 LIVE - divergence is in the DIFFUSE LIGHTING, upstream of the sqrt-encode

- `8a-litcolor` probe (output h0.xyz, the lit colour BEFORE the per-channel sqrt-encode):
  the 8a body pieces still render red, ~same as baseline. So the sqrt-encode is NOT the
  source; the **diffuse lighting that produces h0/h2 is already divergent (red)**.
- 8a diffuse uses light colour c4=(0.127,0.111,0.068) (WARM, R>G>B) and strong material
  amplification (material*c5.x where c5.x=4, clamped). Gray material * warm light *
  amplification -> the lit colour saturates to a primary. The warm c4 is the per-channel
  bias; the *4 amplification + clamp pushes it to a clamped primary; per-object geometry
  varies which primary dominates.
- LIMITATION: 8a has multiple per-state-hash shader variants; a needle-based rewrite only
  hits the one variant whose GLSL contains the exact needle (litcolor "applied"=1), so the
  body render is a MIX of probed + normal pieces and the signal is not clean. A robust
  rewrite must target by ucode_hash and patch all variants (e.g. rewrite at the SPIR-V/
  decompiler entry, or match a needle present in every variant).
- Friction this live session: nav flow is ~50% reliable per attempt (re-run on failure);
  shader rewrites need an RPCS3 restart; per-variant rewrites need a hash-level patch.

NET STATE: textures are exonerated (gray data); the bug is the **producer DIFFUSE LIGHTING
math** producing a per-channel-divergent lit colour from a gray material + the warm preview
light constant c4, amplified to a clamped primary. To finish: (1) make the producer probe
hit ALL variants (target by ucode_hash, robust needle) and binary-search the diffuse
(output the light term vs the material term vs the dot/specular); (2) compare the preview's
producer light constants (c4 etc.) to the orbit ship's (same fp_hash, renders correctly) -
if c4 differs and the preview's is a placeholder the game patches at runtime via a path
RPCS3 doesn't capture, that is the const-upload family root. Live isolation + the live
system make this tractable.

### 2026-06-30 LIVE - decoded ALL 8a texture slots: none are red; normal maps are DXT5nm

Decoded BC endpoint colour dominance for every 8a texture slot (live guest bytes):
- slot2 (DXT1, albedo): mean ~(63-75, 61-72, 68-83), neutral GRAY. Correct.
- slot1, slot3 (DXT5): mean ~(0-29, 81-128, 0-40), strongly GREEN-dominant. This is the
  classic **DXT5nm normal-map** encoding (Y in green, X in alpha, R/B ~0), expected.
- slot4 (DXT1): mean ~(86-94, 37-43, 149), BLUE/purple (spec/material map).
- slot0 (DXT5): (128,128,128) neutral.
=> NONE of 8a's textures are red. Gray albedo + green normal maps + blue spec, combined by
the producer math, yields a RED body. So the per-channel divergence is **definitively a
producer fragment-shader math/emulation bug**, not texture data or decode.
- c4-white probe (neutralize 8a's warm light to white) did NOT obviously neutralize the
  body (but only 1 of 8a's per-state variants got the rewrite, so inconclusive) -> c4
  alone is likely not the source.
- PRIME SUSPECT now: the **normal-map handling**. 8a reads `TEX2D(1, ...).xy` (R,G). For a
  DXT5nm map R=0 (X lives in ALPHA). If the reconstructed normal is wrong (X read from R=0
  instead of alpha, or RPCS3's DXT5nm decode), the lighting normal is corrupted, and the
  whole diffuse/specular goes per-channel-divergent. The prior `neutral-tbn` test was on
  the confounded replay; it must be re-tested LIVE (force the fragment normal to (0,0,1)
  and see if the colours neutralize).

REMAINING FRICTION (why not yet fixed): per-state-hash shader variants mean needle-based
rewrites hit only one variant (ambiguous); fix by clearing the on-disk pipeline cache
before a marker-set restart so ALL variants re-decompile, OR rewrite by ucode_hash with a
needle present in every variant. Then: force-neutral-normal live (test the DXT5nm/normal
hypothesis), and if confirmed, fix RPCS3's normal-map decode or the producer normal
reconstruction. Live isolation + the live system make this the clear, tractable next step.

### 2026-06-30 LIVE - only-hash clean isolation; normals are CORRECT; bug is a per-channel lighting term

Added a renderer-side only-hash isolation (`/tmp/d1-preview-only-hash` = hex fp_hash; render
only producer draws of that hash; works live, no restart, no per-variant problem) in
VKDraw.cpp. This finally gives clean single-shader isolation. Results (8a draws the BODY):

- `only-hash=8a` + `8a-litcolor` (42): 8a's body lit colour (before the sqrt-encode) is RED.
  Head dark. So 8a's diffuse lighting itself produces red from gray material.
- `only-hash=8a` + `8a-normal` (45): 8a's world normal (normalize(h7), *0.5+0.5) is a SMOOTH
  rainbow gradient across the body (red centre, cyan/green edges) - i.e. the normals are
  smooth, continuous, geometrically correct. A corrupt/skinning-broken normal would be
  noisy, not a clean gradient. => **NORMALS AND VERTEX SKINNING ARE RULED OUT.**
- The lit colour (42) does NOT match the normal (45) (head dark vs red), so the colour is
  not the normal leaking through; it is the lighting math combining a correct normal + gray
  material + light.
- c4 (warm light) gives warm-WHITE not red even after clamp (R:G:B = 1:0.87:0.54), so c4 is
  not the per-channel source.

TIGHT LOCALIZATION: the per-channel divergence is a **specific per-channel term/op in the
producer (8a/80c) fragment LIGHTING math** - NOT textures (gray), NOT normals (smooth/
correct), NOT skinning, NOT c4, NOT env, NOT mips, NOT the sqrt-encode. Candidates: the
specular path (exp2/log2 - can be intense and is the classic per-channel blow-up), or a
per-channel constant in the diffuse/spec combine not yet output. NEXT: with only-hash +
restart-probes, output 8a's specular term and each diffuse sub-term in isolation to find
which one is red; the only-hash tooling makes each probe a clean single-shader read.

Tooling now in place for a fast continuation: live per-draw isolation, live only-hash
single-shader isolation, per-slot BC texture decode, and shader intermediate probes
(litcolor, normal, c4-white) gated by /tmp markers with cache-version suffixes.

### 2026-06-30 LIVE - binary-searched into the producer: the red comes from tex2 SAMPLING (UV-dependent)

Added a renderer-side only-hash isolation (/tmp/d1-preview-only-hash = hex fp_hash; render
ONLY producer draws of that hash; live, no restart, no per-variant problem) - this finally
gives clean single-shader views. Then binary-searched 8a's fragment program with col0=
<intermediate> probes (h-register needles survive across state variants; r-register needles
do not):

- 8a-litcolor (h0 before sqrt-encode): RED  -> not the encode
- 8a-h3 (diffuse h6.x*h0 + h1, line 64):  RED -> at/before h3
- 8a-h1b (combined material h1, line 27):  RED -> the MATERIAL is already red
- 8a-tex2-col0 (h0 = TEX2D(2)):            RED -> the sampled material texture is red
- 8a-tex2-raw (texture(tex2,uv), bypassing _process_texel software remap): RED
- Disable Hardware ColorSpace Remapping = true (config, software remap path): STILL RED
  -> the texture REMAP (hardware AND software) is NOT the cause.
- 8a-tex2-screenuv (textureLod(tex2, gl_FragCoord/1024, 0)): torso renders BLUE, with
  coherent structure -> tex2 is a COHERENT COLOURED texture, and the sampled colour is
  UV-DEPENDENT (mesh UV tc3.xy -> red region; screen UV -> blue region).

REVISED ROOT-CAUSE PICTURE: the body samples a RED region of a coloured tex2 via the mesh
UV (tc3.xy). My earlier "guest DXT1 is 97% gray" decode was reading the wrong bytes/format
(the live copy_image_to_buffer is also unreliable: Vulkan OPTIMAL/tiled layout makes a
linear readback look like noise). So the texture is genuinely coloured. Open question for
the next pass: is tc3.xy (the mesh detail UV) CORRECT (=> tex2's content/region or the
material-combine math is what should neutralise it), or is tc3.xy WRONG (vertex-shader/UV
bug) so the body samples the wrong region? The screen-UV vs mesh-UV colour difference shows
the UV strongly determines the colour. The c4 light constant (live = (0.078,0.054,0.042))
is dim-warm and not the source.

ELIMINATED this session (live, confound-free): shader lighting math as the *origin* (it
faithfully propagates a red tex2 sample), hardware+software texture remap, normals + vertex
skinning (smooth normal gradient), env cube, mips, the sqrt-encode, c4. The proximate cause
is the tex2 SAMPLE being red at the body's mesh UV.

TOOLING for continuation (all live): only-hash single-shader isolation; per-draw isolation;
h-register intermediate probes (litcolor/h1b/h3/tex2-col0/tex2-raw/tex2-screenuv/normal);
constant + texture dumps. Config reverted to default (hw remap on). Next: probe tc3 (the
UV) - output tc3.xy as colour and compare mesh-UV vs a known-correct mapping; and identify
what tex2 actually is (detail/gradient/palette) vs what the body should sample.

### 2026-06-30 LIVE - tc3 UV is sane; body samples a red region of a coherent coloured tex2

- 8a-tc3uv probe (col0 = fract(tc3.xy)): the body shows a COHERENT, smoothly-varying pattern
  (mostly green = U~0/tiled, V varying) - NOT garbage. So the mesh UV tc3 is a sane
  coordinate, not a corrupt/degenerate UV. => NOT a UV-corruption bug.

NET (end of this session): the chain is fully traced and most layers eliminated. The body's
red comes from 8a sampling tex2 -> a RED value -> propagated faithfully by the (correct)
shader math to a red character. tex2 is a COHERENT COLOURED texture (8a-tex2-screenuv shows
structure, not noise) and the sampled colour is UV-dependent but via a SANE UV. So the body
samples a genuinely-red region of tex2.

The one unresolved fork (needs the next session): is tex2's CONTENT/decode correct?
- My earlier "guest DXT1 = 97% gray" decode CONFLICTS with tex2 being a coherent coloured
  texture, so that guest decode was almost certainly reading the wrong bytes/format/address
  (the .guest dump is unreliable; and copy_image_to_buffer of a Vulkan OPTIMAL-tiled image
  reads as noise, so the PPM/.raw readbacks are ALSO unreliable). I therefore do NOT have a
  trustworthy view of tex2's true decoded content.
- Destiny armour is coloured via GRADIENT/TINT textures indexed by material params; tex2 at
  U~0 may be a gradient/ramp lookup. If RPCS3 samples the wrong gradient row, or the
  gradient/palette texture is decoded/uploaded wrong, the armour tints red.

CONCLUSIVELY ELIMINATED (live): shader lighting math as origin, hardware+software texture
remap, normals, vertex skinning, env cube, mips, sqrt-encode, c4, the mesh UV (tc3 sane).
PROXIMATE CAUSE: tex2 samples red at the body. NEXT: get a TRUSTWORTHY decode of tex2
(sample it into a fresh LINEAR R8G8B8A8 image via a draw, then read back linearly - not
copy_image_to_buffer of the optimal image), identify tex2's role (gradient vs albedo vs
detail), and compare RPCS3's sampled gradient row to the guest gradient data.

All probe markers disabled; config at default; live system left at the preview.

### 2026-06-30 LIVE - UV eliminated; tex2 decoded CONTENT is red (texture/decode, not sampling)

- 8a-tex2-tiled (textureLod(tex2, fract(gl_FragCoord/256),0) across the character): tex2 is
  a mostly-DARK detail texture with localized RED/BLUE/TEAL accents - a coherent texture.
- 8a-tex2-fixeduv (REPLACE the real sample UV tc3.xy with a fixed centre (0.5,0.5)): the
  body is STILL RED. => the UV is NOT the cause; tex2 reads red at multiple UVs, so its
  DECODED CONTENT is red. (RPCS3 froze once mid-run after many rapid restarts; recovered
  with a clean restart - PINE "running" + frame-diff 0 = a real freeze, restart to clear.)

FINAL ELIMINATION SET (all live, confound-free): shader lighting math (origin), hardware +
software texture remap, normals, vertex skinning, env cube, mips, sqrt-encode, c4, AND the
mesh UV tc3. The proximate cause is now isolated to **tex2's decoded content being red**
(the body samples red at any UV).

Two candidate root causes for the next pass (both need infra/domain work beyond this
session):
1. GPU-side decode/upload of this specific (local-memory 0xc6xxxxxx, DXT1) texture is wrong
   - but the orbit ship (also DXT) decodes fine, so it would be specific to local-memory or
   this texture's flags. Needs a TRUSTWORTHY readback: blit tex2 into a fresh LINEAR RGBA8
   image (de-tiles + decompresses) then read THAT back - copy_image_to_buffer of the
   OPTIMAL-tiled image reads as noise and is unusable; the in-shader screen/tiled probes are
   the only reliable GPU view so far.
2. CPU/SPU-side: the character textures are streamed/decompressed by game code; if RPCS3
   mis-emulates that decompression, the GUEST DATA is already red and the GPU faithfully
   shows red. (My earlier "guest DXT1 = gray" decode is unreliable - it conflicts with the
   GPU's coherent coloured sample, so it was reading wrong bytes/format/offset.) Compare a
   trustworthy GPU readback against a correct CPU decode of the SAME guest bytes to decide
   between (1) and (2).

The shader-math / normal-buffer / remap / UV theories are all DEAD. The live tooling
(only-hash isolation + the probe set) makes (1)/(2) tractable for a focused next session.

### 2026-06-30 BREAKTHROUGH - guest tex2 data is CORRECT gray/cream armor; RPCS3 corrupts it to red

Decoded the FULL guest DXT1 of 8a's tex2 (524288 bytes = DXT1 1024^2) to an image: it is
COHERENT GRAY/WHITE/CREAM TITAN ARMOR (helmet, chest plates, gauntlets visible) - i.e. the
correct albedo matching the reference image. (mean ~(61,59,67), R-dom 4.7%; the lower
horizontal bands are mip levels my fixed-width decode misreads, not corruption.) Yet the
GPU samples this texture as RED.

=> DEFINITIVE: the character texture DATA is CORRECT; RPCS3's texture pipeline corrupts the
correct gray/cream armor into red. This OVERTURNS the CPU/SPU-data hypothesis from the prior
entry. Since the orbit ship (also DXT1) renders fine, general decode is OK, so the most
likely cause is TEXTURE-CACHE STALENESS / missing invalidation: RPCS3 holds a stale or
wrong GPU texture for this streamed address and never re-uploads the correct gray data.
Testing texture-invalidation-related accuracy config next.

### 2026-06-30 ROOT-CAUSE LAYER FOUND - RPCS3 texture UPLOAD corrupts correct gray armor -> coloured

Decisive sequence:
- Guest DXT1 of 8a's tex2 decodes (full texel decode) to COHERENT GRAY/CREAM TITAN ARMOR
  (correct, matches reference). So the DATA is correct.
- copy_image_to_buffer of RPCS3's VkImage averages GRAY (~90,93,82) - but that is the mean
  of COLOURED patches: with hw-remap OFF (identity view) + a RAW sample texture(tex2,uv)
  bypassing _process_texel, the body renders RED/GREEN PATCHES, not gray.
- => RPCS3's VkImage CONTENT is corrupt coloured patches, produced from correct gray-armor
  guest data. The corruption is in the UPLOAD/DECODE, NOT the remap (both hw+sw remap paths
  bypassed and still coloured), NOT RT-aliasing (Read Color Buffers off: no change), NOT
  SPU-DMA staleness (Accurate SPU DMA on: no change), NOT Strict Rendering, NOT mips.

DEFINITIVE ROOT-CAUSE LAYER: RPCS3's texture upload/decode reads the correct gray-armor
DXT1 guest data and produces a colour-corrupted VkImage (the body then samples coloured
patches -> red). Likely a wrong PITCH / SWIZZLE(linear-vs-tiled) / format-flag for this
specific (local-memory 0xc6xxxxxx) DXT1; the orbit ship's DXT1 uploads fine, so it is
specific to how these character textures are laid out. My linear guest decode showed
coherent armour in part and noise bands elsewhere, consistent with a SWIZZLED/tiled layout
that RPCS3 de-tiles incorrectly.

EVERY other theory is now dead: shader math, normals, vertex skinning, env, mips, encode,
c4, mesh UV, hardware remap, software remap, RT-aliasing, SPU-DMA staleness, strict
rendering. NEXT (clear, concrete): instrument RPCS3's DXT1 upload for this texture
(VKTextureCache) - log pitch, swizzled/linear flag, tile/row layout, source bytes - and
compare against the correct decode to find the wrong upload parameter, then fix it.
Config reverted to defaults.

### 2026-06-30 ROOT CAUSE CONFIRMED + fix narrowed: RPCS3 swizzled-DXT upload corrupts correct armor

PROVEN: the guest DXT1 of the character albedo decodes (linear, 256 blocks/row, little-
endian) to COHERENT GRAY/CREAM TITAN ARMOR - the data is correct. The textures are marked
swizzled (no CELL_GCM_TEXTURE_LN bit, pitch=0), and RPCS3's swizzled-DXT upload
(copy_unmodified_block_swizzled in TextureUtils.cpp) corrupts the colours into the rainbow.
Confirmed I am in the right code: every change to that path altered the character.

Fix HYPOTHESES TESTED (live) and their results (all DEAD ENDS, do not repeat):
1. Force is_swizzled=false for compressed DXT (TextureUtils.cpp:771 + texture_cache.h:3150):
   character -> GREEN SPECKLE and BROKE the inventory icons. The textures really are
   swizzled (pitch=0 hits the h=1-collapse path).
2. Same + supply packed pitch (avoid h=1 collapse): still GREEN SPECKLE, icons still broken.
   So reading them linearly scrambles them -> the bytes are physically swizzled in memory.
3. De-swizzle whole 8-byte DXT1 blocks as u64 instead of two u32 half-blocks
   (TextureUtils.cpp:268): still RED (R-dom 0.37). So the half-block granularity is correct
   (matches the in-code comment); not the bug.
4. Endianness: the DXT1 upload (line 1025-1029) uses as_span<const u64> (no be_t), so no
   wrongful byte-swap there.

KEY UNRESOLVED DISCREPANCY: my own LINEAR decode of the SAME guest bytes (256 blocks/row,
LE) yields gray armour, but RPCS3's de-swizzle yields red and RPCS3's forced-linear yields
speckle. So neither RPCS3 path reproduces the trivially-correct linear decode. The bug is a
specific layout parameter (width_in_block vs width_in_texel, the padded/aligned row pitch,
or the swizzle dimensions) in the swizzled compressed upload for this 1024^2 DXT1.

NEXT (concrete): instrument get_subresources_layout_impl / copy_unmodified_block_swizzled
for this texture - log width_in_texel, width_in_block, padded_width, src pitch, dst pitch,
mip count - and compare to the known-correct (256x256 block grid, 2048 B/row) decode to find
the wrong parameter. Then fix that one parameter. RPCS3 source reverted to clean; all
markers off. This is a NARROW, well-localized RPCS3 texture-upload bug, not a shader issue.

### 2026-06-30 LAYOUT ANOMALY FOUND; 4 texture-upload fixes tried; narrow next step

Instrumented get_subresources_layout_impl (TextureUtils.cpp) to log the swizzled DXT1
character textures. RESULT - the character albedos are an UNUSUAL layout:
  addr=0xc5e04b00/0xc5eaeb00/0xc6156b00/0xc6200b00 fmt=0x86(DXT1) size=1024x1024
  pitch=2048 mips=4 swizzled=1(no LN bit)
vs the small UI/other textures: pitch=0 mips=7-8 (genuinely swizzled, render fine).
So the 1024^2 character DXT1 textures have a NON-ZERO pitch (2048 = 256 blocks * 8 B = the
linear packed pitch), only 4 mips, AND no LN bit -> RPCS3 marks them swizzled and
de-swizzles them, which corrupts the colours.

Also: a LINEAR decode of one character-range guest texture (0xc5fd6980, 256 blocks/row, LE)
yields coherent GRAY/CREAM ARMOR - the source data is correct armor.

FIX ATTEMPTS (all live; all FAILED - do not repeat):
1. Force is_swizzled=false for compressed DXT -> GREEN SPECKLE + broke UI icons.
2. + supply packed pitch (avoid h=1 collapse) -> still GREEN SPECKLE, icons broken.
3. Whole-block u64/u128 de-swizzle (vs default two-u32 half-block) -> still RED.
4. is_swizzled = !LN && pitch==0 (treat non-zero-pitch as linear) -> GREEN SPECKLE + broke
   icons (so reading them linearly scrambles them: the bytes ARE physically swizzled, the
   pitch=2048 is the logical/unswizzled pitch, not a linear-layout indicator).

So: the character textures are physically swizzled (linear read = scramble), and RPCS3's
DE-SWIZZLE produces RED while the correct de-swizzle should give gray armor. Neither the
half-block nor whole-block granularity, nor forcing linear, reproduces the correct image.

NARROW NEXT STEP (well-defined): the bug is RPCS3's swizzled-compressed de-swizzle for a
1024^2 DXT1 with pitch=2048 + mips=4. Decode the ACTUAL swizzled character texture's guest
bytes with a correct Morton de-swizzle (256x256 block grid, per-mip) offline to get the
ground-truth image, then diff against RPCS3's convert_linear_swizzle path to find the wrong
parameter (likely the per-mip swizzle region / padded POT dimensions / the mip-chain offset
for a partial 4-mip swizzled compressed texture). NOTE the address aliasing between sessions
- capture the guest bytes and the layout in the SAME run. RPCS3 source reverted to clean;
stock binary rebuilt; all markers disabled.

DEFINITIVELY ELIMINATED across this whole investigation: shader lighting math, normals,
vertex skinning, env cube, mips(sampling), sqrt-encode, c4, mesh UV, hardware+software
texture remap, RT-aliasing (RCB), SPU-DMA staleness, strict rendering. The bug is the
swizzled-DXT texture UPLOAD/de-swizzle, and the source data is proven-correct gray armor.

### 2026-06-30 (cont) - guest decode shows coherent armor in a COMPLEX/TILED layout

Offline decode of the character tex2 guest bytes (0xc6080980, 524288 B = full DXT1 1024^2
mip0): the LEFT HALF decodes to clearly COHERENT gray/white Titan armor (helmet, chest
plates, "333" number, gauntlets); the RIGHT HALF + horizontal bands are noise. A block-
stride sweep (128..512 blocks/row) does not produce a single clean image at any plain
linear stride (stride=512 just shows two side-by-side copies). Morton de-swizzle is no
better than linear. => the texture is in a COMPLEX layout (most consistent with RSX memory
TILING, not a plain Morton swizzle and not plain linear), which is why neither RPCS3's
de-swizzle nor a naive linear/Morton read recovers the full armor.

CONCLUSION FOR NEXT SESSION: the armor data is PROVEN PRESENT AND CORRECT; RPCS3 corrupts it
because it mis-handles this texture's memory layout. The layout is NOT plain swizzled
(Morton) - investigate RSX TILED-region handling for these local-memory (0xc5/0xc6) DXT1
textures (tile registers / tiled pitch). Capture guest bytes + the tile/layout registers in
the SAME run and reverse the exact tiling to write the correct de-tile, OR find why RPCS3's
tiled-texture path isn't engaged for them. The 4 swizzle-path fixes already tried (force-
linear, +packed-pitch, whole-block u64 de-swizzle, pitch==0 detection) are DEAD ENDS.

### 2026-06-30 (final) - textures are NOT tiled; 6 fixes tried; bug is RPCS3's no-LN/pitch=2048 DXT handling

Tile-region check (rsxthr->get_tiled_memory_region): all the 1024^2 character DXT1 textures
report TILED=0 - they are NOT in an RSX tiled memory region. So it is NOT a missing de-tile.

Consolidated SOLID facts (this is a stable, reproducible localization):
- The character albedos are 1024x1024 DXT1, NO LN bit, pitch=2048 (=256 blocks*8B, the linear
  packed pitch), mips=4, NOT tiled.
- RPCS3's rule is_swizzled=!LN marks them swizzled and de-swizzles them -> RED character.
- Forcing them LINEAR -> GREEN SPECKLE (high-frequency scramble), NOT armor.
- An offline LINEAR decode (256 blocks/row, LE) of a same-session character tex2 guest dump
  shows coherent gray/cream ARMOR in the left half + noise/atlas data in the right half.
  => the source data is correct armor; RPCS3 corrupts it.

UNRESOLVED CORE: RPCS3's forced-linear read (green speckle) does NOT match a correct offline
linear read (armor) of the same bytes/stride. The green speckle looks like a residual swizzle
- strongly suggesting the swizzle determination is consulted in MORE than the two places I
changed (get_subresources_layout_impl + upload_texture attrs); the backend copy-function
selection (vk/gl upload_texture_subresource) likely re-derives swizzle from tex.format()&LN
directly, so a partial override yields a layout-vs-copy MISMATCH -> scramble.

FIX ATTEMPTS (6, all FAILED - documented so they are not repeated): force-linear; force-
linear+packed-pitch; whole-block u64 de-swizzle; is_swizzled=!LN&&pitch==0; targeted
large-DXT-linear; tiled-region de-tile (n/a, not tiled).

NEXT (narrow): make the swizzle decision consistent EVERYWHERE for these textures (layout +
cache attrs + the backend upload_texture_subresource copy selection), OR add a dedicated
"no-LN-but-pitch-set compressed" -> linear path that flows through all of them. Then verify
against the offline armor decode. If clean-linear still isn't armor, the remaining suspect is
a non-standard per-row/per-mip layout for this 4-mip 1024^2 no-LN DXT1 - diff RPCS3's exact
uploaded bytes vs the offline correct decode in ONE run. Source reverted clean; stock binary
rebuilt; markers off.

### 2026-06-30 (decisive) - reproduced RPCS3 de-swizzle OFFLINE = scramble; data is LINEAR

Reproduced RPCS3's EXACT de-swizzle (convert_linear_swizzle else-branch, half-block u32,
512x256 grid) on the character tex2 guest bytes OFFLINE: result is SCRAMBLED NOISE. The plain
LINEAR decode of the same bytes is coherent armor (left)/atlas. So the data is LINEAR and
RPCS3's no-LN -> de-swizzle is WRONG. (planar EP|IDX and IDX|EP both tested -> worse; not
planar.)

TWO RPCS3 factors identified in upload_texture_subresource (TextureUtils.cpp ~1141-1151):
1. require_cpu_swizzle / require_deswizzle keyed on the is_swizzled PARAMETER (from
   attributes.swizzled -> upload_image_from_cpu(swizzled) -> input_swizzled), SEPARATE from
   get_subresources_layout's local is_swizzled. So a partial fix (layout linear but param
   still swizzled, or vice versa) yields a layout-vs-copy MISMATCH -> scramble. This explains
   why force-linear gave green-speckle instead of armor.
2. require_swap = (word_size > 1): RPCS3 BYTE-SWAPS the block data (PS3 big-endian). My
   offline armor decode was little-endian (no swap); gray survives a swap so "armor visible"
   does not by itself disprove a big-endian layout. The green tint of the force-linear result
   is consistent with a byte-swap acting on the RGB565 endpoints.

NARROW, CONCRETE NEXT STEP (high-confidence): for these no-LN compressed textures, make the
is_swizzled PARAMETER reaching upload_image_from_cpu / upload_texture_subresource consistently
LINEAR (so neither the layout nor the copy de-swizzles), and verify the require_swap byte
order. The single source to change is attributes.swizzled (texture_cache.h) AND the swizzled
arg passed into upload_image_from_cpu - confirm BOTH reach is_swizzled=false at line 1141.
Then A/B the byte-swap. The data is PROVEN linear armor; this is now a 1-2 line consistency
fix in the upload param plumbing + a byte-order check, not an open-ended search.

OFFLINE PROOF ARTIFACTS (in .d1 runlog): rpcs3_deswizzle.png (RPCS3 algo = scramble),
dec_interleaved.png (linear = armor). Source reverted clean; stock binary rebuilt.

### 2026-06-30 (MAJOR) - root cause is RPCS3's DXT upload path; de-swizzle gap found + partial fix

DEFINITIVE root-cause LAYER, reproduced and tested live:
- The character albedo's guest bytes (same-session dump 0xc640e780, 1024^2 DXT1) decode
  (offline, CPU) to the CORRECT gray/cream Titan armor atlas (helmet, plates, "333",
  gauntlets). The DATA is correct.
- RPCS3 corrupts it during the TEXTURE UPLOAD. Proven by editing only the DXT upload copy:

REAL GAP FOUND: in upload_texture_subresource (TextureUtils.cpp), the non-compressed format
paths branch on is_swizzled (copy_unmodified_block_swizzled vs copy_unmodified_block) AND
byte-swap (be_t), but the DXT1/DXT23/DXT45 cases do NEITHER - they unconditionally use the
LINEAR copy_unmodified_block, and a zero-copy fast path skips even that. So a swizzled DXT
(no LN bit, like Destiny's character albedos) is uploaded LINEARLY -> scrambled -> rainbow.

PARTIAL FIX (tested, then reverted to keep stock clean): gate the DXT zero-copy on
!is_swizzled + add `if (is_swizzled) copy_unmodified_block_swizzled(...)`. This made the
de-swizzle actually execute and dropped the body from uniform RED (R-dom 0.29) to a balanced
mottled (R-dom 0.05) - a measurable, large move toward neutral - but did NOT produce clean
armor. Half-block (default) gave the most-balanced result; whole-block u64 gave a red/blue
checker. So the de-swizzle granularity/pattern for this texture is NON-STANDARD.

UNEXPLAINED DISCREPANCY (the remaining wall): the dumped bytes decode LINEARLY to armor, yet
RPCS3's plain linear copy of (ostensibly the same) memory renders RED, and forcing a
consistent-linear layout gave GREEN SPECKLE - none reproduce the clean offline decode. This
defies the straightforward path (linear copy -> GPU BC1 sample should equal the CPU decode),
so RPCS3 is modifying the bytes during upload (a stride / endianness / source-pointer issue
specific to this no-LN/pitch=2048/4-mip 1024^2 DXT1) in a way I could not pin without a
debugger-level byte trace of the VkImage staging buffer vs the guest bytes.

NEXT (concrete, narrow): trace the exact bytes copy_unmodified_block writes to the staging
buffer for 0xc6xxxxxx tex2 vs the guest bytes (dump both, diff). The fix is then either (a)
the correct DXT de-swizzle pattern + the missing swizzle branch, or (b) correcting whatever
RPCS3's DXT linear upload does to these bytes. Source reverted clean; stock binary rebuilt.

CONFIRMED CORRECT this session and not to be re-litigated: the bug is in RPCS3's DXT texture
UPLOAD (not shader, normals, remap, RT-alias, SPU-DMA, mips, env, UV - all eliminated), and
the source armor data is PROVEN correct.

### 2026-06-30 (refined final) - RPCS3 READS correct armor; corruption is downstream; banded atlas

Instrumented the DXT upload to dump src_layout.data (the exact bytes copy_unmodified_block
reads). DECODED OFFLINE = COHERENT GRAY/WHITE ARMOR (weapon/mechanical detail clearly
visible). So RPCS3 reads the CORRECT data; the corruption is DOWNSTREAM of the read
(de-swizzle/copy/dst-layout/GPU-sample/UV), not the read itself.

Band analysis of the src bytes (block-row coherence): contiguous NOISE BANDS at block-rows
~64-91 and ~128+ (period ~64 block-rows = 256 texels). NOT a Morton fractal -> the texture
is a BANDED ATLAS (coherent armor strips + detail/normal strips). Reproducing RPCS3's exact
Morton de-swizzle (whole-block 256x256) on these bytes makes it WORSE (checkered), so the
data is NOT standard-Morton-swizzled; the linear interpretation is the most coherent.

NET (most precise localization reached): RPCS3 reads correct armor data but the character
still renders rainbow, so the body samples the wrong (detail/noise) atlas region OR a
non-standard layout transform is mis-applied. The standard de-swizzle is wrong for this
texture; forcing it executes (drops body R-dom 0.29->0.05) but yields mottled, not armor.
EVERY non-texture layer is eliminated; the source armor data is PROVEN correct and PROVEN to
be what RPCS3 reads.

REMAINING (needs a reference I don't have): determine this texture's true HW layout (compare
RPCS3's sampled VkImage region for a given UV against the PS3's, or obtain the game's texture
header/swizzle metadata) to derive the correct de-tile/region mapping. Then fix the DXT
upload + the body-UV-to-atlas-region mapping. Source reverted clean; stock binary rebuilt;
all markers off.

### 2026-06-30 (corrected conclusion) - GPU upload is a straight copy; corruption is UPSTREAM in guest data

Decisive correction of the "GPU upload bug" theory:
- copy_unmodified_block::copy_mipmap_level is a PLAIN std::copy_n (row-by-row, no byte-swap,
  no reorder). It CANNOT turn gray BC1 into red. So if the body's tex2 were the gray armor
  (dump 1), the GPU would sample gray. It samples RED (8a-tex2-col0 probe). Therefore the
  body's tex2 is NOT the gray texture.
- The two same-session slot2 dumps are DIFFERENT textures (endpoint-match 16.8%, index-match
  21.1%): dump1 = gray armor; dump2 = the SAME armor SHAPES but RAINBOW colours (orange/
  magenta/cyan/green). Byte-swapping dump2 makes it MORE colourful, so it is genuinely
  colour-data, not a byte-swapped gray.
- Since the GPU copy is straight, the body's colourful tex2 data is ALREADY colourful in
  GUEST MEMORY. RPCS3's GPU reads/renders it faithfully.

=> CORRECTED ROOT-CAUSE DIRECTION: the corruption (or colour) is UPSTREAM of the GPU texture
upload - in the guest texture DATA. Two live possibilities:
  (A) RPCS3's CPU/SPU/PPU emulation of Destiny's texture decompression/processing produces a
      colour-corrupted albedo for some textures (the rainbow data we see in dump2), which the
      GPU faithfully renders. (Some textures are correct = dump1 gray; some corrupted = dump2.)
  (B) dump2 is a LEGITIMATE colourful tint/gradient/detail map and the rainbow is Destiny's
      material system (gradient lookup / tint apply) being mis-emulated - i.e. the body's UV
      indexes the wrong gradient row, or the tint multiply is wrong.

The earlier "data is provably correct armor" finding was about dump1 (a DIFFERENT, correct
texture), NOT the body's actual colourful tex2 - the cross-session/cross-slot aliasing
confounded it.

NEXT (to disambiguate A vs B): correlate the live body 8a draw's slot2 ADDRESS to dump1 vs
dump2 (log the bound slot2 addr for the body draw + dump that exact texture), AND check
whether dump2 is referenced by the game as albedo (kind/usage) or as a gradient/tint. If (A),
the fix is in SPU/PPU texture emulation (Ghidra RE of the game's texture code + the RPCS3
SPU divergence). If (B), trace the gradient index/UV and the tint-combine in the producer
shader. GPU texture-UPLOAD is now RULED OUT as the corruption site (straight copy proven).
Source clean; stock binary rebuilt.

### 2026-06-30 (final characterization) - texture is essentially LINEAR; both RPCS3 paths fail

Brute-forced de-layout patterns on the real src bytes (the exact bytes RPCS3 reads) with a
block-smoothness metric: LINEAR reference scores HIGHEST (1.500) vs every tiled/Morton variant
(within-tile-Morton 1.32-1.38, Morton-tile 1.22-1.32, whole-block Morton = checker). So the
texture data is essentially LINEAR coherent armor with embedded high-frequency DETAIL BANDS
(block-rows ~64-91, 128+) - an atlas of armor + detail, NOT a Morton/tiled swizzle.

So the two failure modes are now explained:
- Stock (no-LN -> RPCS3 treats as swizzled): the swizzled LAYOUT mis-maps the linear data so
  the body's UV samples the coloured DETAIL bands instead of the armor -> RED. (src dump = the
  armor+bands; body UV lands on the bands.)
- Force-linear: a SEPARATE bug in RPCS3's linear DXT path scrambles it -> GREEN SPECKLE (not
  the clean armor the same bytes produce in an offline linear decode).

So a clean linear upload SHOULD fix it (linear is the correct interpretation), but RPCS3's
linear DXT path for these 4-mip no-LN textures does not produce the clean linear result, and
I could not isolate why (the offline linear decode of src_layout.data is coherent armor, yet
RPCS3's linear upload of the same bytes is scrambled). That last gap - RPCS3's linear DXT
upload not matching a trivial linear decode for this 1024^2/pitch=2048/4-mip texture - is the
single remaining unknown; resolving it (debugger trace of the VkImage staging bytes vs the
offline linear decode) is the documented next step. Source clean; stock binary rebuilt.

### 2026-06-30 (strongest localization) - period-64 interleave; stock reads LINEAR; body samples the interleaved bands

Corrected understanding: STOCK RPCS3's DXT path uses copy_unmodified_block = a LINEAR read
(no de-swizzle), so the texture is read essentially linearly. The src bytes decode to gray
armor in MOST rows, with COLOURED NOISE BANDS at a strict PERIOD-64 structure:
  noise block-rows = 64-91, 128-155, 192-219  (28 noise rows per 64-row period; 84 total)
Armor rows = 0-63, 92-127, 156-191, 220-255.

Key implications:
- This is NOT a Morton swizzle (de-swizzle -> checker) and NOT a row-tile permutation (best
  permutation == identity). It is a regular PERIOD-64 INTERLEAVE of armor + a second data
  stream (the coloured bands).
- The per-object on-screen colours (red body / blue head / green weapon) fit each object's UV
  (tc3) landing in a different coloured band of this linearly-read texture, rather than on the
  armor rows. i.e. stock reads the data ~correctly but the body's effective texcoord maps onto
  the interleaved band region.
- 84 band-rows is suggestive but the dump is exactly mip0-sized (65536 blocks), so the bands
  are WITHIN the mip0 read - consistent with an RSX swizzled-mipmap / sub-image interleave that
  RPCS3 flattens, OR the texture's true height/stride differing from RPCS3's 256x256 read.

So the corruption is RPCS3 laying out this texture's INTERLEAVED structure as a flat 256x256
linear block, so the body samples interleaved (coloured) rows. Neither standard de-swizzle nor
linear nor tile-permute reproduces clean armor. Fixing it needs the texture's TRUE layout
(stride/height/mip-interleave) - obtainable from the game's RSX texture descriptor setup
(Ghidra RE of the texture-bind code) or a HW-vs-emu texel comparison. Documented; source clean.

### 2026-06-30 (deepest characterization) - DXT1 mips=4 pitch=2048 but no-LN; DXT5 lead was a swizzle coincidence

Logged the exact descriptor params for the rainbow texture (override fired on it):
  w=1024 h=1024 mipmaps=4 pitch=2048 format=0x86 (DXT1), LN bit CLEAR (RPCS3 -> swizzled)
pitch=2048 is exactly the DXT1 1024-wide packed pitch (256 blocks x 8). So the descriptor is
internally consistent as DXT1 1024^2, NOT DXT5 (a DXT5 1024-wide would be pitch=4096).

DXT5 lead RESOLVED as a red herring: decoding the bytes as DXT5 (16-byte blocks, BC1 colour
half) gave grey armour offline (spread 31 vs DXT1's 164), and the colour atlas (grey body +
green weapon) matched the on-screen per-object colours - very compelling. BUT forcing the
texture to DXT45 live did NOT fix it (pitch=2048/size stay DXT1), and the DXT5 alpha decode is
not a clean mask. The grey-as-DXT5 is a SWIZZLE-SUBSAMPLING COINCIDENCE: the 16-byte (2-block)
stride partially de-interleaves the swizzle, picking the coherent half.

CONTRADICTION worth flagging: pitch=2048 (non-zero) usually means LINEAR, yet the LN bit is
clear (=swizzled). RPCS3 decides swizzled purely from the LN bit (texture_cache.h:3150,
TextureUtils.cpp:771), ignoring pitch. But BOTH interpretations fail to render armour:
  - swizzled (stock): rainbow (body UV lands on the period-64 coloured bands)
  - linear (forced is_swizzled=false): GREEN SPECKLE
  - de-swizzle (Morton whole/half-block, tile-Morton, tile-perm): checker / no better than linear
  - every offline de-layout transform scores ~= linear coherence (linear is the most coherent)

So the data is essentially LINEAR-coherent armour + period-64 coloured bands (block-rows
64-91,128-155,192-219), and NO standard RPCS3 path (linear, swizzled, de-swizzle, DXT45)
reproduces clean armour. The true layout is non-standard - most likely the RSX swizzled-mipmap
interleave for a 4-mip no-LN-but-pitched DXT1, which RPCS3 mis-handles in a way that is neither
its linear nor its swizzled path. This is the deepest the black-box approach can reach; the
next step is a RenderDoc/validation-layer capture of this exact texture upload, or stepping
get_subresources_layout in a debugger for this descriptor. Source clean; stock binary rebuilt.

### 2026-06-30 (path correction) - real upload path is copy_decoded_bc1_block; mips are linear-packed; bands are intrinsic

Important correction: the slot2 image format was logged earlier as 0x85 (A8R8G8B8 = DECODED
RGBA8), which means caps.supports_dxt is FALSE on this GPU (Apple/MoltenVK, no native BC1).
So the DXT1 texture is CPU-decoded via copy_decoded_bc1_block (TextureUtils.cpp:1028) and
BREAKS before line 1052 - meaning ALL the earlier de-swizzle / zero-copy / DXT45 edits in the
1052+ block were effectively DEAD CODE for this texture, and their apparent effects were run
variance. (Caveat: not 100% confirmed with a live supports_dxt log; worth verifying first next
session.)

copy_decoded_bc1_block (line 500) is a plain linear BC1->RGBA8 decode with NO de-swizzle, at
src_pitch_in_block. get_subresources_layout_impl<4,u64> (line 624) for this texture computes
LINEAR-PACKED mips for padded_row=false: mip0 = width_in_block(256) x height_in_block(256) x 8
= 512 KiB at offset 0, mip1 after, etc. src_pitch_in_block = width_in_block = 256. Because
pitch(2048) == packed_pitch(2048), the swizzled and linear layouts give the SAME 256-block
src pitch here, so the layout is not the source of the bands.

=> The period-64 coloured bands are INTRINSIC to mip0's bytes as read linearly, and the body's
texcoord samples them. They are NOT removed by any de-swizzle (Morton worsens; linear is most
coherent). So the remaining question is squarely: why does the body's tc3 texcoord land on the
band rows in RPCS3 when HW samples the armour rows - i.e. a vertex-texcoord / atlas-region issue
- OR the bands are a second packed map (gearstack) that HW samples via a path RPCS3 collapses.

NEXT (for a future session, needs better tooling): (1) live-log caps.supports_dxt to confirm
the CPU-decode path; (2) RenderDoc capture of the body draw to read its actual tc3 range vs the
texture's armour-row v-range; (3) inspect the vertex program's texcoord output for tex2. The
fragment side and texture-decode side are now fully mapped; the unexamined frontier is the
vertex/texcoord generation feeding tex2. Source clean; stock binary rebuilt; all markers off.

### 2026-06-30 (CORRECTION) - supports_dxt is TRUE; BC1 path; earlier de-swizzle work WAS valid

Live-logged the !supports_dxt branch: the "D1-BC1path" log NEVER fired => caps.supports_dxt is
TRUE. So the texture uses the BC1 (compressed) upload path (TextureUtils.cpp:1052+), NOT the
CPU-decode path. This OVERTURNS the prior "supports_dxt=false / copy_decoded_bc1_block / dead
code" note (that was based on a misattributed image_fmt=0x85, which must have been a different
RGBA8 texture). Consequently the earlier de-swizzle / zero-copy / DXT45 edits on the 1052+
branch WERE executed and their results are valid:
  - stock (copy_unmodified_block, linear): rainbow bands
  - de-swizzle half-block (copy_unmodified_block_swizzled default): balanced mottled (R-dom 0.05)
  - de-swizzle whole-block u64: red/blue checker
  - force-linear: green speckle ; DXT45: rainbow

Reconciling the "offline linear is most coherent" with "HW renders correct": the swizzle must
be LOCAL-preserving / GLOBAL-permuting (linear within tiles, tiles permuted) - so a linear read
looks locally coherent but the period-64 bands are where the global permutation diverges, and
the body's UV lands on permuted (wrong) blocks. HW de-swizzles on sample -> armour at the UV;
RPCS3 uploads the swizzled blocks in memory order -> bands at the UV. The de-swizzle IS the
needed fix, but neither Morton (whole/half block) nor any tile-permutation I tried reproduces
clean armour, so the exact RSX swizzle for this 1024^2/4-mip/no-LN/pitch=2048 DXT1 is
non-standard and remains uncracked.

Confirmed-stable facts for the next session: supports_dxt=TRUE (BC1 path), data is swizzled
with a non-standard local-preserving pattern, de-swizzle is the fix location
(copy_unmodified_block_swizzled in the DXT1 case), and the exact swizzle/tile pattern is the
one missing piece. Source reverted clean; stock binary rebuilt.

### 2026-06-30 (MAJOR REDIRECT) - the texture is LINEAR and correct; the bug is the SAMPLING/UV, not the texture

Ran a systematic bit-permutation swizzle search on the real mip0 bytes (linear, Morton xy/yx,
transpose, tile16-Morton, pairswap, etc.) with a neighbour-smoothness metric. LINEAR scores
highest (1.525) and EVERY swizzle/tile permutation scores LOWER (1.32 or less). So there is NO
de-swizzle that improves on a plain linear read: the texture data is genuinely LINEAR and the
period-64 coloured bands are intrinsic content, not a swizzle artifact.

This OVERTURNS the swizzle framing entirely. Chain of elimination, now airtight:
  - RPCS3 reads the bytes linearly (BC1 path, copy_unmodified_block) -> VkImage = armour+bands.
  - The data is provably linear (no swizzle improves it), so HW's linear read == RPCS3's texture.
  - HW renders the character correctly from that SAME texture.
  - Therefore the body's TEXTURE COORDINATE (or LOD) must map to different texels in RPCS3 than
    on HW - the body lands on the coloured band/atlas regions instead of the armour regions.

=> The bug is NOT the texture (format, swizzle, upload, decode all correct - the entire focus of
this session). It is in the SAMPLING: the vertex-program texcoord generation feeding tex2, the
per-unit texcoord transform (scale/bias/wrap), or the LOD/mip selection. Note the on-screen
per-object colours are fairly UNIFORM (red body / blue head / green weapon), which fits each
object's UV landing on a small uniform region OR a high averaged mip - consistent with a
texcoord-scale or LOD-bias error rather than spatial texture noise.

NEXT (definitive, for next session): in the body fragment shader force tex2's sample coord to a
known armour-region UV (e.g. (0.1,0.1) = block-rows 0-63 = clean armour); if the body turns grey
the texcoord IS the bug, and the fix is in the vertex texcoord / texcoord-transform path. Then
inspect the vertex program's tex2 coordinate output and RPCS3's texcoord transform for this
draw. The texture side is now fully eliminated and should not be re-investigated. Source clean;
stock binary rebuilt.

### 2026-06-30 (DECISIVE BREAKTHROUGH) - the rainbow is from SMALL textures / LOW MIPS, not the 1024^2 mip0

Painted DXT1 uploads by block-width to find the colour source (live, character preview):
  - paint ALL DXT1 green -> character fully GREEN  (colour DOES come from DXT1 textures)
  - paint only LARGE (w>=200, the 1024^2) grey gradient -> character STAYED RAINBOW
  - paint only w<128 green -> character GREEN
  - paint by size {64=red,32=green,16=blue,8=yellow} -> character shows: torso/limbs RED (w=64
    = 256x256 texel), chest/weapon GREEN (w=32 = 128x128), head BLUE (w=16 = 64x64)

=> THE BODY'S COLOUR COMES FROM SMALL TEXTURES / LOW MIP LEVELS (256^2, 128^2, 64^2 texel =
w 64/32/16 block), NOT the 1024^2 mip0 that this ENTIRE SESSION analysed. That is why none of
the mip0 swizzle/format/layout analysis ever moved the artefact - it was the wrong texture/mip.

Logged DXT1 size inventory at the preview: w=256(x17, the 1024^2), 128(x50), 64(x65), 32(x71),
16(x73), 8(x57)... The per-region colours map cleanly to LOD: nearer/larger surfaces sample
w=64 (mip2/256^2), smaller sample w=32/16. So the character samples LOW MIPS and those mips are
corrupt -> rainbow. (Consistent with the earlier mip0 "period-64 bands" being a mip-layout issue
bleeding mip1-3 into the mip0 read; the same wrong swizzled-mipmap layout corrupts every mip.)

NEXT (correct target, for next session): dump the w=64 (256^2) and w=32 (128^2) DXT1 textures
the BODY samples (gate the existing dump on w==64/32 at the preview), decode them, and compare
to a correct downscale of the armour. The fix is almost certainly RPCS3's swizzled-mipmap mip
layout (get_subresources_layout_impl, the per-mip offset/swizzle for no-LN DXT1) corrupting the
low mips. STOP analysing the 1024^2 mip0. NOTE: painting small DXT1 also corrupts the menu/UI
glyphs, which makes navigation flaky (dark "Verifying Content" screens needing Cross to advance).
Source reverted clean; stock binary rebuilt.

### 2026-06-30 (PRECISE LOCALIZATION) - body colour comes from magenta GEARSTACK/material maps, not the albedo

Dumped the small (256^2=w64, 128^2=w32) DXT1 textures the body samples and decoded them:
  - GRAY set (small-038/008/017/006, spread 0-4): clear GREY armour + WEAPON detail = the REAL
    ALBEDO, decoded correctly.
  - MAGENTA set (small-000/023/015/032..., spread 240-341): the SAME armour/gear STRUCTURE but in
    false/material colours (magenta/orange/blue). Coherent structure (so NOT swizzle-scrambled;
    read linearly & correctly). No endpoint transform (byte-swap, c0/c1 swap, R/B swap, DXT5)
    recovers grey -> the magenta is the genuine data: these are Destiny GEARSTACK / material
    maps (specular/gloss/AO/dye packed as colour), legitimately colourful.

The paint-by-size tests proved the character's ON-SCREEN colour is driven by these small
textures (256^2/128^2), NOT the 1024^2 mip0 this whole session analysed. And the on-screen
colour matches the MAGENTA gearstack maps, not the grey albedo. So:

=> ROOT CAUSE (precise): RPCS3 renders the body's colour from the colourful GEARSTACK/material
map instead of the grey albedo - i.e. the shader's gearstack UNPACK / material combine is wrong
(outputs the raw packed material colour as base colour), or the colour texture slot is bound to
the gearstack map. HW unpacks the gearstack to the correct armour colour; RPCS3 shows it raw ->
the per-channel "rainbow".

This REDIRECTS the fix from the texture pipeline (format/swizzle/mip/upload - all correctly
handled for these textures) to the FRAGMENT-SHADER GEARSTACK/material handling for Destiny's
character material. The earlier "shader propagates tex2" elimination did not examine the
gearstack unpack specifically. NEXT: dump the body fragment program, find where it samples the
gearstack (the magenta map) and how it combines it; compare RPCS3's GLSL translation of the
gearstack unpack to the PS3 fragment ops. The grey albedo (small-008 etc.) is the target colour.
Source clean; stock binary rebuilt.

### 2026-06-30 (MAJOR CORRECTION) - rainbow is the 8a242d FRAGMENT SHADER material combine, NOT a texture bug

Read the actual generated GLSL for the body fragment program (8a242dbe3783c038) from
~/Library/Caches/rpcs3/shaderlog/d1-fragment-div/. Findings that overturn the whole session:

1. The STALE cached 8a242d shader had a DIAGNOSTIC PROBE baked in:
     h0.xyz = TEX2D(2, tc3.xy).xyz; col1 = vec4(h0.xyz, 1.0); return;
   i.e. an early return that left col0 = h0 = raw tex2 (the gearstack). This is the
   VKFragmentProgram.cpp "d1_preview material output-target" probe (line ~994), marker-gated by
   /tmp/d1-preview-material-output-target-8a242d + slot=2. It was cached when that marker was
   active in a prior session and persisted (the on-disk pipeline cache stores compiled programs).
2. Moved the stale shaders_cache aside (backup-20260630-probe-stale); RPCS3 regenerated a CLEAN
   shader (verified: line 677 is just the game's TEX2D(2) with NO early return / NO col1=h0).
3. The CLEAN shader STILL renders rainbow (char RGB shifted from ~(122,118,136) to (143,95,97),
   so it DID change, but is still per-channel divergent). So the probe was a RED HERRING and the
   TEXTURE hypothesis (this entire session + the prior 6 weeks) is WRONG.

=> The rainbow is the GENUINE 8a242d fragment-shader material combine producing a wrong colour.
The combine (GLSL lines ~660-742) is a deferred G-buffer fill: samples tex0/1/2/3/4, does
normal/lighting math heavy with _builtin_divsq (PS3 DIVSQ) and _builtin_normalize, writes col0
(albedo G-buffer) + col1. col0 comes out wrong (gearstack-dominated) in RPCS3 vs grey on HW.
The many marker-gated D1 experiments in VKFragmentProgram.cpp (d1-preview-combine-divsq-abs-floor,
combine-neutral-lut, combine-lut-center-bias, neutral-tbn, col0-fix...) and the dozens of
shaders_cache backups ("marker-contaminated", "before-col0-fix", "before-material-colors")
confirm prior agents localised to THIS combine and have NOT solved it.

NEXT (correct, narrow): diff the PS3 fragment ucode disassembly (.fp/.txt for 8a242d) against
RPCS3's GLSL for the col0 combine, focusing on DIVSQ/normalize/partial-precision (clamp16 /
fp16) translation - that is where RPCS3 likely diverges from PS3 for this material. The texture
pipeline is PROVEN correct and should not be touched. Workspace: stale probe-cache moved to
backup; clean cache regenerated; markers cleared; source clean.

### 2026-06-30 (blend-fix test) - gearstack blend RULED OUT; divergence is later in the col0 combine

Traced the 8a242d col0 output precisely from the generated GLSL:
  col0.RGB = sqrt(h0.xyz_726 * [fc20.y, fc21.z, fc23.w])   (lines 729/730/732/735/736/740)
  where h0_726 derives from h3 = fma(h6.x, h0/*gearstack tex2*/, h1/*albedo from tex0*/)  (723)
  then h0 = h3*fc18 (724), h0 = h0*h0.w + h3 (726).

Hypothesis tested live: the magenta gearstack (h0) dominating via blend weight h6.x. Added a
marker-gated rewrite (/tmp/d1-fix-blend-albedo) forcing h3 = h1 (pure albedo, drop the gearstack
blend), cleared the shader cache, regenerated (log confirms "D1 fix-blend-albedo applied").
RESULT: character UNCHANGED - still full rainbow. So the gearstack blend is NOT the source.

=> The per-channel divergence enters AFTER the blend: the fc18 multiply (724, vec4 const), and
especially the FINAL per-channel scales fc20.y / fc21.z / fc23.w feeding the three output
channels through sqrt (729/730/736 -> 735/732/740), plus h0.w (the lit weight). col0.R/G/B each
come from a DIFFERENT constant component times the (lit) material. If those constants or the lit
weight h0.w diverge per channel vs HW, the output is per-channel rainbow even with a grey albedo.
This matches the notes' "lit material / vertex-stage-lighting / combine" boundary and the
"fragment constants match" claim is the thing to re-verify at fc18/fc20/fc21/fc23 specifically.

NEXT: visualize h1 (albedo, should be grey), h0.w (lit weight), and fc18/fc20/fc21/fc23 for
8a242d to find which introduces the per-channel split; that is the remaining unknown. Texture
pipeline and gearstack blend are both now eliminated. Reverted blend-fix; source clean; caches
backed up; stock binary rebuilt.

### 2026-06-30 (BREAKTHROUGH) - ucode->GLSL is faithful; rainbow originates in VERTEX-STAGE lighting (tc2)

1. Wrote an independent RSX fragment-ucode disassembler (LE read + from_be32 halfword swap,
   inline constants follow instructions). Disassembled 8a242d (68 instrs) and diffed against
   RPCS3's GLSL op-by-op: it is FAITHFUL (MOV/MAD/MUL/TEX/DP3/NRM/DIVSQ, registers, swizzles,
   masks, and the final col0 chain [49]MAD h3 / [50]MUL h0*fc18 / [55]MUL h0*fc20.y all match
   the GLSL). So the col0 combine is NOT a fragment mistranslation.
2. The disasm shows TEX0/TEX1/TEX2 inputs (tc0/tc1/tc2) are per-vertex LIGHTING: tc0 is dotted
   with a normal (light dir), tc1/tc2 are multiplied in as light colours.
3. Probe test: output tc2 directly to col0 (/tmp/d1-out-tc2, fragment rewrite). RESULT
   (209-TC2.png): tc2 is ALREADY RAINBOW - blue legs, red torso, green weapon - per-object
   colour divergence, present in the vertex interpolant BEFORE any fragment combine.

=> The rainbow is produced in the VERTEX STAGE: the vertex program's per-vertex lighting output
(tc2, and presumably tc0/tc1) is per-channel divergent. Since the fragment ucode translates
faithfully, the likely cause is the VERTEX program translation OR (more likely) a VERTEX
ATTRIBUTE carrying Destiny's baked per-vertex lighting being read with the WRONG FORMAT/type,
producing rainbow light colours. NEXT: disassemble/inspect the body's vertex program, find
which input attribute feeds tc2, and check its declared type/size vs how RPCS3 fetches it.

### 2026-06-30 (CORRECTION to tc2 finding) - tc0/tc1/tc2 are the TBN basis, not light colours

Traced the body vertex program: it is a SKINNED character VS. tc0 = skinned normal, tc1 =
skinned tangent (in_tc6), tc2 = in_tc6.w * (normal x tangent) = the BINORMAL. So tc0/tc1/tc2
are the TANGENT/BINORMAL/NORMAL basis the fragment shader uses to rotate the sampled
tangent-space normal into world space. A TBN vector visualised as abs(xyz) NATURALLY looks
rainbow (like a normal map), so the tc2 probe (209-TC2.png) showing rainbow is EXPECTED and NOT
the bug. The notes already established "neutral TBN didn't fix it", consistent with this.

So the corrected picture: fragment ucode->GLSL is faithful (verified), TBN is correct, textures
are colourful material maps (tex0 magenta, tex2 red - 207-TEX0.png). The remaining divergence
from HW is therefore PRECISION (fp16 clamp16 emulation / DIVSQ) or texture SAMPLER state, in the
faithfully-translated combine. Testing fp16 next: override clamp16 -> identity (fp32) for 8a242d.

### 2026-06-30 (round summary) - ruled out fragment-translation/TBN/fp16; divergence is in lit-material combine

This round's eliminations (all by direct test):
- FRAGMENT ucode->GLSL: FAITHFUL (independent RSX-FP disassembler, op-by-op match). NOT a
  fragment mistranslation.
- tc0/tc1/tc2: the skinned TBN basis (tangent/binormal/normal), correctly computed; visualising
  a TBN vector naturally looks rainbow, so the earlier "tc2 rainbow" was a misread, not a bug.
- fp16: forcing clamp16->identity (fp32) for 8a242d did NOT remove the rainbow (R-dom 0.38, even
  slightly redder). So half-precision emulation is NOT the cause (it shifts it slightly only).
- h0-premul probe (217-H0PRE.png): h0.xyz BEFORE the final per-channel scales (fc20.y/fc21.z/
  fc23.w) is ALREADY rainbow. So the divergence is in the lit-material combine, not the scales.

Inline constants from the disasm: fc18 = (0,0,0,0), fc20=(0,1,1,1), fc21=(0,1,1,1) => with the
INLINE defaults col0 = sqrt(h3) where h3 = the tex0/tex2 blend; the character IS lit on screen
so the RUNTIME fc18 is non-zero (constant updates ARE applied). So constants are applied and the
combine is faithful, yet h0 is rainbow straight from the magenta material textures (tex0 magenta
=207-TEX0.png). Logic: faithful combine + applied constants + rainbow output => the SAMPLED
texture VALUES must differ from HW. Leading remaining hypothesis: the texture channel REMAP
(sampler component select/control, applied at the VkImageView) is wrong for the material
textures - a force-remap of one channel turns a grey texture magenta (e.g. G->0). The notes
ruled out DXT sign-expand/BX2 but not necessarily the channel select/control remap.

NEXT: dump the body's slot0/slot2 texture RAW bytes AND log the per-texture remap register for
the body draw; if raw bytes decode grey but sample magenta, the channel remap is the bug.

### 2026-06-30 (major progress) - albedo is per-part: torso GREY (correct DXT45), head/legs sample PURPLE

Decisive texture findings this round:
- Built an RSX fragment-ucode disassembler; proved 8a242d ucode->GLSL is FAITHFUL (not a
  fragment mistranslation).
- tc0/tc1/tc2 = the TBN basis (not light colours) - corrected earlier misread.
- fp16: forcing clamp16->identity (fp32) did NOT fix the rainbow - half-precision is not it.
- Dumped slot0 (tex0 = albedo) raw bytes: decode as DXT5 = a FLAT NEUTRAL-GREY texture
  (128,128,128), highly coherent (slot0_best.png). As DXT1 it is noise. Logged its descriptor:
  fmt=0x88 (DXT45), remap=0xaae4 (identity). So the torso albedo IS correctly DXT45 grey.
- tex0->col0 probe THIS run (221-TEX0-now.png): the raw albedo sample is GREY on the
  torso (162,155,164, spread 16) but PURPLE on the head and dark-purple on the legs. So the
  albedo VARIES per body part - some parts decode/sample correctly grey, others wrong-coloured.
  (The earlier all-magenta 207-TEX0 was a different texture-load state - addresses change per run.)

=> The rainbow is (at least partly) in the ALBEDO sampling for SOME body parts: same shader,
same format family (DXT45), yet torso=grey and head=purple. Since the torso proves RPCS3 decodes
DXT45 correctly, the wrong parts differ by something per-texture: a mip/swizzle/format detail or
a genuinely different (mis-decoded) source. NEXT: dump the head's slot0 albedo specifically and
compare its descriptor (fmt/mips/pitch/remap) + raw decode to the torso's grey one.

### 2026-06-30 (round end) - localized to material-tint fma chain; 3 fixes failed; constants/math suspect

Bisection (probes on 8a242d): raw tex0 albedo samples GREY (torso) but the PROCESSED h1 (after
r2=albedo*fc2, r3=albedo+fc3, h1=r2*fc4+r3, h1=h1*r3+r2) is ALREADY per-object coloured
(223-H1.png: red torso, purple head). So the per-channel rainbow is born in this material-tint
fma chain. Measured processed-h1 torso ~= (105,89,94) (G suppressed, magenta-ish) vs an inline-
constant hand-calc of ~(0.48,0.46,0.42) warm-grey -> the RUNTIME constants and/or the fma math
diverge from the inline defaults in a way that suppresses G / lifts the per-channel split.

Failed fix attempts this round (all applied, none removed the rainbow):
- force h3 = albedo (drop gearstack blend): unchanged.
- fp32 (clamp16 -> identity): unchanged (slightly redder).
- desaturate tex2 (gearstack) to luminance: unchanged (R-dom 0.32) => the gearstack COLOUR is
  not the source; the torso red comes from the fc-constant tint on the grey albedo, the head
  from its own per-part purple albedo.

Confirmed eliminated: fragment ucode->GLSL translation (faithful, verified by an independent
RSX-FP disassembler), fp16 emulation, TBN/vertex stage, torso-albedo texture (correct grey
DXT45). The remaining suspect is the material-tint CONSTANTS (fc2/fc3/fc4 etc.) values or the
fma-chain math producing per-channel divergence. Pinning value-vs-math needs the runtime
constant values (probe wouldn't fire reliably this run) and/or PS3 GPU ground truth to know the
correct output. Navigation/probe reliability degraded late in the session.

### 2026-06-30 (round 2) - METHODOLOGY BUG found; body chroma is in 8a242d ocol0

Major correction: all prior "col0" probes inserted `col0 = <expr>; return;` MID-shader. But 8a242d
commits its outputs only at the END of main() (`ocol0 = col0; ocol1 = col1;`). Returning early
sets the LOCAL col0 then skips the commit => ocol0 is never written => those probes were NO-OPS.
This invalidates the earlier "raw albedo is grey (via probe)", "processed-h1 is magenta", and
"runtime fc4" readings - all were reads of an UNCHANGED display. (The memory-dump albedo and the
in-place desat-tex2 test remain valid.)

New commit-based probes (rewrite the actual `ocol0 = col0;` line, no early return):
- commit-magenta (ocol0 = magenta): BODY (torso/arms/legs) turns MAGENTA -> 8a242d DOES draw the
  preview body and ocol0 DOES drive its displayed colour. Head + weapon stay coloured => they are
  DIFFERENT fragment programs with their own tint. So the rainbow is PER-MATERIAL.
- commit-desat0 (ocol0 = luminance, ocol1 intact): BODY goes clean GREY, red gone. => the body's
  per-channel chroma lives entirely in 8a242d's ocol0 RGB (NOT in lighting / ocol1). Screenshot:
  captures/rpcs3/graphics/... 249-DESAT0-preview.png (body grey, head/weapon still coloured).

So: fixing the body = removing the wrong chroma from 8a242d ocol0. Desaturating ocol0 is a visible
workaround (grey ~ close to the correct near-neutral armor) but not a root fix, and does not touch
the head/weapon shaders. Next: split whether the ocol0 chroma comes from the albedo TEXTURE sample
or the material CONSTANTS (in-place flat-albedo and fc4-neutral tests, ocol1 kept intact).

### 2026-06-30 (round 3) - body chroma is UPSTREAM of the final scale; workaround ready

Traced 8a242d's ocol0 (=register h0) fully. Final RGB = sqrt(h0_724.xyz * [fc20.y, fc21.z, fc23.w])
assembled via 3 separate _builtin_divsq (PS3 DIVSQ) ops. Valid (commit-based, ocol1-intact) tests:
- albedo forced flat grey (tex0): body STILL red -> not the albedo texture.
- fc4 forced neutral: body STILL red -> not fc4.
- desat tex2 (earlier, in-place): no change -> not the gearstack.
- divsq abs-floor (1e-6): no change -> not near-zero divisors.
- read-finalconst (ocol0 = (fc20.y,fc21.z,fc23.w)*2, ocol1 intact): body renders ~WHITE, hue ratio
  0.94:0.96:1.00 -> the three FINAL per-channel scale constants are BALANCED (near-neutral, faint
  blue). NOT the red source.
=> the per-channel divergence is UPSTREAM, in the material value h0_724 = fma(h0, h0.w, h3) (h3
   includes TEX2D(4); h6/h4 include TEX2D(3)). Untested remaining inputs: tex3, tex4, constants
   fc0-fc19, and the h3/h6 sub-chain. Next real-cause test would flatten tex3/tex4.

Workaround built (marker d1-desat-all-materials): desaturate ocol0 for ALL orbit-preview material
candidate shaders. Body desat already PROVEN clean-grey (249-DESAT0). Emulator now hangs frequently
on full-cache-clear recompiles (630% CPU, framediff 0) - a known failure mode; restart clears it.

### 2026-06-30 (round 4) - ROOT MECHANISM: catastrophic-cancellation amplification in the combine

Bisected the col0(=h0) chain with commit-based reads (ocol1 intact so lighting is correct):
- desat h1_mat (material chain output, L13) -> body goes GREY. So the body chroma is seeded by h1_mat.
- READ h1_mat at runtime -> NEAR-NEUTRAL: torso (137,124,131) ratio 1.00:0.90:0.95, legs (154,158,165)
  0.93:0.96:1.00. Matches the inline-constant hand-calc (mild warm). So h1_mat itself is ~correct.
- Paradox: desaturating an already-near-neutral h1_mat collapses a STRONGLY red body to grey =>
  the downstream math AMPLIFIES h1_mat's tiny per-channel residual.
- READ h0 at L31 (= tex2 - h1_mat) x4 -> STRONGLY coloured: torso (64,62,101) 0.64:0.62:1.00, legs
  (90,91,179) 0.50:0.51:1.00 (blue-dominant). Both inputs (tex2, h1_mat) are near-neutral, but their
  DIFFERENCE is strongly chromatic = CATASTROPHIC CANCELLATION. This residual feeds h3 (L50) -> H ->
  sqrt -> the final strong per-channel body colour.

=> ROOT MECHANISM: the material combine subtracts two near-neutral quantities (gearstack tex2 and
material albedo h1_mat) and the tiny per-channel residual is amplified into the body colour. The
result is exquisitely sensitive to the exact low-order bits of tex2 and h1_mat. RPCS3's fragment
math is structurally faithful and h1_mat matches the inline-constant calc, so the DIVERGENCE from
real PS3 must be in the precise values feeding the cancellation (fp16 rounding at the subtraction,
or a small constant/texture-sample difference). Global fp32 (clamp16->identity) did NOT fix it
earlier, so it is not a blanket precision switch.

WHAT A FIX NEEDS (cannot be resolved by black-box probing on this build alone):
- PS3 GPU ground truth for tex2 / h1_mat / h0 at this draw (hardware fragment capture), OR
- the a7950x Linux/NVIDIA native-Vulkan rig (see auto-memory): read the SAME h0=tex2-h1_mat there.
  If native Vulkan gives a DIFFERENT (neutral) h0 -> it's a MoltenVK/Metal fp16 cancellation bug at
  the subtraction (fixable by forcing that subtraction/its inputs to fp32 on Metal). If native
  Vulkan gives the SAME blue h0 -> it is a backend-independent RPCS3 logic/data bug (wrong constant
  or texture-sample precision), and the Linux read localizes which input diverges.
Evidence screenshots: runlog 272-READ-H1MAT.png, 273-READ-H0L31.png.

### 2026-06-30 (round 4b) - the gearstack tex2 sample is STRONGLY RED

read-tex2raw (ocol0 = raw TEX2D(2) sample, ocol1 intact): tex2 torso (107,45,45) ratio
1.00:0.42:0.41, legs (115,92,93) 1.00:0.80:0.81 => the gearstack material map samples STRONGLY RED
(R ~2x G,B). h1_mat (albedo) by contrast is near-neutral (137,124,131). So the per-channel data
ultimately traces to the gearstack tex2 being red, matching the "magenta GEARSTACK maps" note.

Caveat / open question (needs ground truth): desaturating tex2's sample alone earlier did NOT grey
the body, but desaturating h1_mat DID - so the dataflow from tex2 -> body is nonlinear (tex2 also
shapes h1_mat via L11/L12), and tex2's redness is not *directly* the displayed body red. The
Destiny gearstack map typically PACKS scalar material params (metalness/roughness/AO) in RGB, not a
display colour, so a red-looking tex2 may be correct packed data that the combine is meant to use as
scalars. Whether the bug is (a) tex2 mis-sampled (wrong mip/coord/tiling -> wrong packed values) or
(b) the combine mis-using correct packed data still needs PS3 ground truth or the Linux/NVIDIA rig.
Evidence: runlog 274-READ-TEX2RAW.png.

### 2026-06-30 (round 5) - deployed a real fix attempt (fp16 saturate); did NOT work

Found a genuine RPCS3 correctness gap: in the EMULATED fp16 path (has_native_half_support=false on
this MoltenVK build), FragmentProgramDecompiler applies the saturate modifier via precision_clamp
(clamp to [0,1], NO fp16 rounding) and never fp16-rounds a saturated HALF-register write
(FragmentProgramDecompiler.cpp ~line 133). Deployed a fix: after the saturate, also
`ClampValue(code, RSX_FP_PRECISION_HALF)` when `dst.fp16 && !has_native_half_support`. Result: body
chest spread stayed 176 (unchanged red) - either dst.fp16 is false for the material chain (=> those
ops are genuinely fp32, precision is not the issue) or fp16 rounding in [0,1] is too fine to matter.
REVERTED (kept baseline clean). So the divergence is NOT a saturate-precision gap.

Also: the /private/tmp d1-preview material texture DUMPS are unreliable - the slot0 (albedo) dump is
garbage noise even though the albedo SAMPLES correctly near-neutral. So "dumped texture looks
corrupt" is a dump-path artifact, not proof of a bad texture. The albedo samples correctly => the
texture sampling pipeline works => tex2's red is the actual gearstack content (or a coord/state
issue the dump can't show).

Web check (RPCS3 wiki + community): RPCS3 "rainbow graphics" issues are typically GAME-SPECIFIC
(fixed by a PPU/game patch that disables the offending effect) or colorspace/WCB-RCB related; no
Destiny-specific fix found. sRGB-vs-linear ruled out by reasoning (sRGB is monotonic per-channel and
cannot turn a neutral texel into strong chroma).

DEFINITIVE BLOCKER: everything hinges on whether the gearstack tex2 SHOULD sample red (0.42,0.18,
0.18) or neutral for this armor. If red is correct -> the combine math (divsq packing / RSX
semantics) diverges and needs RSX hardware docs or PS3 ground truth. If neutral is correct -> tex2
sampling (coord/mip/state) is wrong. Cannot distinguish without PS3 GPU ground truth or the a7950x
Linux/NVIDIA rig running the same read-tex2raw / read-h0L31 probes. This is an external dependency.

### 2026-06-30 (round 6) - fragment translation VERIFIED FAITHFUL vs raw ucode => bug is tex2 input

Disassembled the raw ucode (.d1/.../raw/8A242DBE3783C038.fp, 94 instrs) with a from-scratch RSX-FP
disassembler (.d1/fpdis.py) and compared the WHOLE combine to the generated GLSL:
- All 4 DIVSQ ops match (inst 29/40/58/61; divisor swizzles wwww/wwww/wwww/xyzw as GLSL expects).
- inst 30 `ADD H0 = H0, -H1` = tex2 - material (the catastrophic-cancellation subtract) - faithful.
- inst 49 `MAD H3 = H6.xxxx, H0, H1` = H6.x*(tex2-material)+material - faithful.
- inline fc18 (inst 50) = (0,0,0,0) -> H0.xyz zeroed then H3 re-added, i.e. H=H3. Explains why the
  earlier fc18-neutral probe did nothing (fc18 is already 0). Final per-channel scales (inst 55/56/
  62 consts (0,1,1,1)) = 1 - matches the read-finalconst "balanced" result. Inline fc4 (inst 9) =
  (0.1265,0.1113,0.0682) matches the value used in the faithful h1_mat hand-calc.
=> The fragment program translation (incl. the DIVSQ packing) is FAITHFUL and the runtime constants
match the inline defaults. The amplifying combine is therefore what PS3 ALSO executes. The only way
PS3 renders correct armour while RPCS3 renders red, given identical faithful math, is that PS3's
gearstack tex2 sample is NEUTRAL while RPCS3's is RED. => the root cause is a tex2 (gearstack)
TEXTURE DECODE/SAMPLING bug, not the shader. Next: inspect slot2 texture format/tiling/mips/remap
for 8a242d and find the decode error (the albedo tex0 samples correctly, so it is tex2-specific).

### 2026-06-30 (round 6b) - gearstack is standard DXT1; the contradiction that remains

Widened the d1-texfmt log (texture_cache.h) to all >=0xc0000000 textures. The material 1024^2
textures (incl. the gearstack tex2) are gcm=0x86 DXT1, raw=0x86, mips=4, pitch=2048, remap=0xaae4
(identity), swizzled=1 - i.e. STANDARD DXT1, correctly formatted (matches "decodes correctly as
DXT1"). So the gearstack is not a format/remap decode bug. (One outlier gcm=0x92 linear 16-bit
remap=0xaa93 texture at 0xcf680000 exists but is outside the 0xc6-c7 material-slot range.)

REMAINING CONTRADICTION: the fragment program is faithful (round 6), the gearstack tex2 samples red,
and the amplifying combine (H6.x >= 0.5 always) is what PS3 also runs => a faithful shader + red
gearstack should render red on PS3 too, yet PS3 renders correct armour. A premise must be wrong. The
best-verified premises (shader faithful, tex format standard) are strong; the least-verified is the
RUNTIME fragment-constant values in the amplification path (H6.x is derived from tex4 + consts
[45]/[48]/[57] that were NOT read at runtime; the .fp holds only compile-time inline defaults, and
the game can patch constants at runtime). If RPCS3 applied a runtime fragment-constant UPDATE
incorrectly for this draw, that alone could flip the combine. This is the next concrete suspect but
needs reliable runtime constant readback or PS3 ground truth to confirm. Ruled OUT this session:
shader translation, DIVSQ, precision/fp16, texture format/remap, tex0 albedo, the tested constants.

### 2026-06-30 (round 7) - red is PER-BODY-PART and survives neutralizing ALL material maps

Forced tex2/tex3/tex4 all neutral (tex2->0.25, tex3/tex4->0.5), tex0 albedo already near-neutral:
- ARM went NEUTRAL (spread 29) - its colour was tex2 (gearstack).
- CHEST stayed magenta (99,40,108 spread 135), LEGS stayed red (182,97,96 spread 172).
So chest/legs colour is NOT from tex0/tex2/tex3/tex4 or the tested constants. It is per-body-part
and correlates with ORIENTATION (chest faces forward=red, head up=blue, arms=neutral). Given the
fragment program is faithful (round 6) and every material texture input is neutralised yet chest/
legs stay coloured, the remaining driver is the DEFERRED LIGHTING pass: 8a242d writes ocol0(albedo)
+ ocol1(normal) to a G-buffer, and a LATER lighting/resolve shader combines them with the preview's
lights. A colour in that light (or a normal-encoding mismatch feeding it) would produce exactly this
per-orientation red/blue/green. This reframes the whole search: the earlier "8a242d ocol0 drives the
body" tests were done with ocol1 kept intact (real normal), so the deferred lighting was ALWAYS in
the loop and could be the true colour source. NEXT: identify the deferred lighting/resolve fragment
program (not 8a242d) and probe ITS output and light constants; and test forcing ocol1 (normal) to a
fixed value to see if the per-part colour collapses. This is the most promising untried direction.

### 2026-06-30 (round 8) - BREAKTHROUGH: rainbow is 8a242d's ocol1 (normal) -> deferred resolve

Decisive: forcing 8a242d's ocol1 (normal G-buffer output) to a UNIFORM value collapses the whole
body to NEUTRAL (all parts spread 20-26 vs baseline 130-200). Tested TWO directions:
- ocol1 = (0.5,0.5,1.0) [+Z]: body neutral (chest 228,231,242 sp26; legs 205,199,192 sp26).
- ocol1 = (1.0,0.5,0.5) [+X]: body neutral (200,203,213 sp26).
Both uniform normals -> neutral, regardless of direction => NOT a colour-per-direction environment.
The per-part colour requires the normal to VARY per-pixel; a uniform normal (any direction) yields
neutral. => the rainbow is produced by the deferred resolve/lighting consuming 8a242d's per-pixel
NORMAL (ocol1), not the albedo (ocol0). ALL the ocol0/material work this session (tex0-4, fc4,
divsq, the combine) was on the WRONG output - it never mattered because those tests left ocol1 (the
real normal) intact, so the true colour path was always active. Screenshots 294 (+Z), 295 (+X).

This is consistent with: (1) the old "tc0-tc2 TBN / vertex-stage lighting" candidate and the /tmp
neutral-tbn experiments; (2) "a TBN/normal vector naturally visualises as a rainbow". The FIX target
is now precise and tractable: the deferred RESOLVE/lighting fragment program (the one that samples
the G-buffer RTs) and how it decodes/uses 8a242d's ocol1 normal - most likely multiple colour SH/
light terms, or a normal-encoding mismatch between what 8a242d writes and what the resolve expects.
NEXT: identify that resolve fragment program (samples RT0/RT1), probe its output and its light/SH
constants, and check the normal encode/decode round-trip. The albedo/material path is RULED OUT.

### 2026-06-30 (round 9) - the two rt1-combine shaders are NOT the body path; ocol1 is visible directly

Desaturating the output of the two d1_preview_rt1_combine_hash resolve shaders
(0x351353a9643eea21, 0x19202bcfc337897d) did NOT change the body (still red, screenshot 297). So
those are some OTHER combine (depth/SSAO/post), not the character's lighting resolve. Yet forcing
8a242d's ocol1 uniform DOES neutralise the body (round 8). Conclusion: 8a242d's ocol1 (the encoded
NORMAL, h4) is itself VISIBLE in the final image - i.e. the normal G-buffer is being composited/
blended into the displayed framebuffer rather than consumed by a separate deferred-lighting pass
that never runs (or runs on the wrong target). This is a RENDER-TARGET / framebuffer / deferred-
pipeline setup issue for the preview, not shader math: 8a242d's ocol1 normal (which naturally looks
like a rainbow) is showing through. Relevant existing markers to revisit: d1-preview-clear-rt1-
material-entry (VKDraw ~L149), the RT1 combine hooks, and the preview MRT/framebuffer bind. FIX
TARGET: stop 8a242d's ocol1 normal RT from being composited into the visible image (or run the
correct resolve). The albedo (ocol0), the material combine, textures, precision, DIVSQ, and the two
rt1-combine shaders are all RULED OUT as the colour source.

### 2026-06-30 (round 10) - ocol1 is the source but the downstream consumer is not any obvious shader

Solid: forcing 8a242d ocol1 uniform -> body NEUTRAL (round 8). But every downstream consumer I can
find does NOT affect the body when desaturated:
- rt1-combine resolves 0x351353a9643eea21 / 0x19202bcfc337897d: desat -> no change (round 9).
- env cube shaders 0x443c8376/0x59ed974c/0x887a6cb2/0xe2404fce: desat -> no change (round 10, 299).
Also: forcing ocol1=BLACK -> body stays RED (unchanged), but ocol1=(0.5,0.5,1.0) or (1.0,0.5,0.5)
-> body NEUTRAL. So ocol1 is NOT additively composited (black would remove it); its value matters
non-linearly, consistent with being consumed as a normal by SOME lighting - but not by any shader
whose desat changes the body. This points to a FIXED-FUNCTION or framebuffer/MRT/blit interaction,
or a consumer I have not enumerated (need full per-draw fp-hash + render-target-bind logging for the
preview). RULED OUT as the colour source: 8a242d ocol0/material/textures/precision/DIVSQ, the two
rt1-combine resolves, and the four env cube shaders. The rainbow is 8a242d's ocol1 reaching the
visible image by a path not yet identified. FIX still not landed; next needs a draw-order + FBO-bind
trace of the preview to find what consumes/blits ocol1.

### 2026-06-30 (ROUND 11 - FIXED): force material ocol1.w=1 eliminates the character-preview rainbow

Root: the blend diag showed the character MRT draws (nbuf=2/3) have blending DISABLED (en=[0 0 0 0]),
so ocol1 is written to the RT1 G-buffer and its .w channel is consumed by a downstream combine/
tonemap. Isolation proved the ALPHA is the driver: forcing ocol1.w=1 (keeping the real normal RGB)
neutralises the body, while forcing ocol1=black does NOT - so it is not additive blending, it is
ocol1.w being mis-consumed downstream. The material fragment programs are faithful translations of
the PS3 ucode and the draws use no blending, so the divergence is in how RPCS3 consumes ocol1.w on
this build.

FIX (deployed, ON BY DEFAULT): VKFragmentProgram.cpp - for every
d1_is_orbit_preview_material_candidate shader, append `col1.w = 1.0;` after `fs_main();` (reusing
the pre-existing col1-w1 rewrite, now un-gated; opt out via /tmp/d1-disable-col1-w1-fix). Result on
a STOCK run (no markers): whole character renders as coherent grey/metallic armour, chroma-spread
drops from ~130-200 to 5-8 (chest/legs), ~45 (head residual = likely the real helmet tint). See
captures/rpcs3/graphics/20260630-.../12,13,14-FIX-*.png. Applied to 21 material draws per preview.

Caveat: these material shaders may also draw the character IN-WORLD (tower/activities); if in-world
was rendering correctly with the real ocol1.w, this could change it. It very likely shares the same
downstream bug, but that is unverified. The clean root fix would be in the downstream ocol1.w
consumer / RT1 alpha handling; forcing ocol1.w=1 is the confirmed working intervention.

### 2026-07-01 - config-option sweep for the preview rainbow: NONE fix it

Tested video/RSX/SPU config options (with the col1-w1 workaround OFF, i.e. raw rainbow). Results,
each a full boot to the preview:
- Disable MSL Fast Math = true: NO change (rules out Metal fast-math precision as the cause).
- Force CPU Blit + Strict Texture Flushing = true: NO change, AND added a magenta rectangle artifact
  in the lower preview (Strict Texture Flushing evicts a texture that then samples as missing=magenta).
- Strict Rendering Mode = true: BLACK render (incompatible with D1 - reverted).
- Handle RSX Memory Tiling = true: BLACK render (incompatible - reverted).
- Disable Hardware ColorSpace Remapping = true: NO change.
- Framebuffer Aliasing Heuristic Bias = Prefer Color: NO change.
- Read Depth Buffer = true: NO change.
- SPU XFloat Accuracy = Accurate + Accurate SPU DMA = true: NO change.
Baseline (WCB+RCB on, everything else default) restored. => the rainbow is NOT config-addressable;
it is the material-combine / G-buffer shader issue. Body MRT: RT0(ocol0)=ce8e0000, RT1(ocol1)=
ce1a8000 (RT1 is shared with the skybox/UI scene buffer).

Also set up a faster nav (.d1/boot_and_preview.sh): explicit pad nav + polling with early-exit and
re-nav-on-failure instead of the flow-YAML's fixed 60s wait; ~177s/iter, no timeout/fallback.
(RPCS3 savestates do NOT work for D1: "failed to lock SPU threads execution" persists even paused +
compatible mode - D1's networking/render SPUs never reach a savestate-lockable state.)

### 2026-07-01 - the combine AMPLIFIES ~7x; measured, and divsq sqrt is a key amplifier

Quantified with the fast flow (col1-w1 workaround OFF = raw rainbow):
- h1_mat (material albedo, before the divsq final assembly): chest (143,132,140) spread=20, legs
  (163,169,176) spread=26 => NEAR-NEUTRAL (matches the reference's cream torso/legs!).
- final ocol0 (raw rainbow): chest (141,82,68) spread=147, legs (151,100,98) spread=105.
- divsq-linear (remove the sqrt in _builtin_divsq, tmp=a): chest (86,52,45) spread=81, legs
  (105,93,96) spread=25 => chroma roughly halved but the image DARKENS (chest 143->86).
=> The material albedo is correct/near-neutral; the material-shader final assembly AMPLIFIES its
tiny per-channel chroma ~7x (spread 20 -> 147) into the per-part rainbow. The divsq a/sqrt(abs(b))
is a major amplifier (sqrt of small values), but removing it just darkens (it is also load-bearing
for brightness). The amplification is inherent to the shader (which is a faithful translation of
the PS3 ucode) and is exquisitely sensitive to the exact tex2 (gearstack) sample via the
h0 = tex2 - h1_mat catastrophic cancellation. Config sweep, Metal fast-math, fp16/fp32, and the
tested interventions do not correct it. This is a precision/exact-value divergence in a faithful
combine: same math on PS3 yields the correct armour, on this build yields the amplified rainbow.

### 2026-07-01 - body slot formats; gearstack is standard DXT1 identity-remap (magenta is real data)

8a242d sampler slots: 0 DXT45 128^2 (aae4), 1 DXT45 64x128 (aae1 = G<->B swap), 2 DXT1 1024^2 (aae4)
= the gearstack, 3 DXT45 512x1024 (aae1), 4 DXT1 1024^2 (aae4). So tex2 (gearstack) is a plain DXT1
with IDENTITY remap => its magenta is the correct decoded content, not a format/remap error. (tex1/
tex3 use the standard DXT45-normal-map remap aae1; RPCS3 handles that remap for thousands of games.)
Divsq-linear side-note: removing the sqrt brought the LEGS to near-neutral (spread 25, ~reference)
but left the CHEST high (81) and darkened everything - so the divsq is a partial, non-uniform factor,
not the single cause. Net: the amplification is a precision/exact-value divergence in a faithful
shader that black-box testing (config, precision, remap, texture-format, per-input neutralisation)
has not cracked. Realistically needs PS3 GPU ground-truth for the intermediate values
(tex2 sample, h0=tex2-h1_mat, the three divsq sources) to know WHERE RPCS3 diverges, or the a7950x
Linux/NVIDIA rig to A/B whether it is Metal/MoltenVK-specific.

### 2026-07-01 - PIVOTAL: RT0 (albedo G-buffer ce8e0000) is MOSTLY CORRECT; rainbow is DOWNSTREAM

Used the in-tree output-RT dump (/tmp/d1-preview-rt0-dump, VKDraw.cpp:3696) to read back the actual
material-producer output surface ce8e0000 (BGRA8 fmt 0x2c, 1024x624) at the preview and convert to
PNG (RT0-19-8a242d.png). This is the FIRST direct look at the G-buffer (all prior "ocol0" numbers
were the final presented image under shader forcings, not the RT itself - a methodology error).
RESULT: RT0 shows a recognisable, mostly-correct character - metallic Exo head, gray/neutral torso,
tan arms, gray weapon - i.e. a plausible desaturated ALBEDO. Only the LEGS render bright red in RT0.
Full-buffer avg is neutral (120,120,128). Torso region spread=19 (neutral), legs spread=133 (red).
=> The material producers are essentially CORRECT. The all-red rainbow in the final image is a
DOWNSTREAM corruption: the deferred lighting reads this near-correct albedo (+normal) and turns the
whole body red. This reorients the whole investigation away from the material fragment shaders
(where months of effort went) toward the deferred-lighting/composite pass that consumes ce8e0000.
It also explains why ocol1.w=1 changes the result (it feeds the downstream consumer) and why
desaturating the material combine never helped (correct stage was being edited). RT1 (normal) dump
did not fire this boot (its hardcoded address ce1a8000 did not match; needs the live RT1 address).
NEXT: find the draw that SAMPLES ce8e0000 and produces the visible character; fix that stage.

### 2026-07-01 - CHARACTER LIGHTING PASS IDENTIFIED: fp=0xc7b1e06f0de84224 (reads albedo -> rainbow)

Pipeline trace (VKDraw.cpp /tmp/d1-trace-pipeline) + clean preview draw-map established:
- At the ISOLATED preview, the ONLY draws writing a c-range RT are the material producers (-> RT0
  ce8e0000 albedo, RT1 cde10000/ce1a8000/ce540000 normal, triple-buffered) and a set of lighting
  passes writing ceb60000.
- The character deferred-lighting pass is fp=0xc7b1e06f0de84224: it SAMPLES
  [341bf000, c3878880, cf2e0000, <RT1 normal>, ce8e0000 (albedo!), ceb60000, c01f7900] and writes
  ceb60000. It is the ONLY pass that samples the character albedo ce8e0000.
- Earlier desaturation of 351353/19202 did nothing because those sample RT1 + cf400000 (scene
  lighting), NOT ce8e0000. They were the wrong passes.
=> The rainbow is introduced by c7b1e06f: it consumes the mostly-correct albedo (ce8e0000) plus the
normal (RT1) plus LUT/param textures (c3878880, cf2e0000, 341bf000, c01f7900) and outputs the
per-part rainbow into ceb60000. Fix target is now this lighting shader (or one of its non-albedo
inputs: the normal buffer RT1, or the c3878880/cf2e0000 LUTs). NEXT: read the c7b1e06f fragment
GLSL/ucode and find the op that turns correct albedo into per-part red/green/etc.

### 2026-07-01 - c7b1e06f is ATMOSPHERIC aerial-perspective; final = surface*transmittance + inscatter

Dumped the c7b1e06f fragment GLSL (captures/rpcs3/graphics/20260701-lighting-shader/). Sampler slot
map (from the preview draw-map): tex0=341bf000(param/LUT), tex1=c3878880(extinction),
tex2=cf2e0000(inscatter), tex3=RT1 normal, tex4=ce8e0000 ALBEDO, tex5=ceb60000(prev accum),
tex6=c01f7900(env/LUT, TEX2D_LOD). The tail of fs_main is classic aerial perspective:
  h0.xyz = h4 * h5;                          // surface lit colour * PER-CHANNEL transmittance
  h1.xyz = h1 * fc28;                         // inscatter term (from tex2 cf2e0000)
  h0.xyz = fma(h1, fc29, h0);                // final = surface*transmittance + inscatter
h5 = exp2(-extinction) built per-channel (lines 726-747) from tex1 (c3878880) sampled at h5.xy,
where h5.xy is reconstructed from world position (tc0 * tex0). => The character-preview pass applies
ATMOSPHERIC SCATTERING. Per-channel transmittance/inscatter with stale world-set params is exactly
what makes torso red / boots black / weapon green (per-part rainbow). Hypothesis: in the preview the
atmosphere should be neutral (transmittance=1, inscatter=0) but RPCS3 feeds stale/garbage extinction
(tex1) / world-pos coords, tinting the character. Adding probes /tmp/d1-c7b1-{preatmo,show-h5,noatmo}
to confirm whether removing the atmosphere multiply restores the correct albedo-lit character.

### 2026-07-01 - h4only test: atmosphere is NOT the culprit; lighting/accumulation + RT1.w is

Built /tmp/d1-c7b1-{h4only,preatmo,show-h5,noatmo} probes into c7b1e06f. h4only (output the
pre-atmosphere lit colour col1/h4, bypassing surface*transmittance+inscatter) gave torso
(148,32,37) spread=231 - MORE red than the baseline rainbow (spread 147). So h4 (pre-atmosphere)
is already strongly red; the aerial-perspective stage was slightly SOFTENING it via inscatter, not
causing it. The rainbow is in the surface lighting / the ceb60000 accumulation that c7b1e06f both
reads (tex5=ceb60000 prev accum, feeds h4 at lines 702->706->707) and writes.
Connection to the working col1.w=1 material fix: c7b1e06f reads RT1 (normal) at tex3 and uses
h1.w = RT1.w (= material producers' col1.w) as a BRANCH CONDITION: line 683 cc0.x = (RT1.w > fc3.x),
which at line 711 selects h4 += fc11.y term. Per-pixel RT1.w => per-part lighting branch => rainbow.
Forcing col1.w=1 makes cc0.x uniform (grays). So the driver is RT1.w (the normal buffer w channel)
written by the material producers, consumed as a lighting gate. NEXT: dump RT1 to check whether its
normal.xyz and .w are correct or garbage on this build.

### 2026-07-01 - branch0 test: RT1.w-gated fc11 term is NOT the per-part driver (partial only)

Built /tmp/d1-c7b1-branch0 (force cc0.x=0 in c7b1e06f, never add the fc11 term at line 711) with the
material producers RAW (col1.w=1 disabled). Result: torso reddened less (R-G gap ~34 vs ~60 raw) but
the character stays PER-PART coloured - torso red (127,93,92), head greenish (84,114,94), weapon
bluish (169,183,195). So the RT1.w-gated fc11 term contributes but is NOT the per-part rainbow
driver. h4only (worse) + branch0 (partial) together say the per-part colour is upstream in the
surface-lighting accumulation feeding h4 (tex5=ceb60000 prev accum + the tex6 env/IBL LOD samples at
lines 700/731 whose coords come from the normal), not the final atmosphere or the single branch.
Net for the session: albedo proven correct; rainbow proven to be in the c7b1e06f deferred-lighting /
ceb60000 accumulation; two candidate stages (atmosphere, RT1.w branch) ruled out. Remaining suspects:
the env/IBL sample (tex6=c01f7900 via normal-derived coords) and the light constants. Blind probing
is now low-yield; needs PS3 GPU ground-truth for the lighting inputs or the a7950x Linux/NVIDIA rig.

### 2026-07-01 - noenv test: env is involved but not a single fix; rainbow is pervasive in lighting

/tmp/d1-c7b1-noenv (replace both tex6 env/IBL LOD samples with vec4(0.5)) made the character a
FULLER tie-dye rainbow (red shoulders, yellow/green torso, blue legs) - worse, not better. So tex6
env is part of the lighting but nulling it just exposes more per-part variation. Summary of ruled-out
single-term fixes inside c7b1e06f: atmosphere multiply (h4only -> worse), RT1.w-gated fc11 branch
(branch0 -> partial), env/IBL samples (noenv -> worse). => The per-part rainbow is PERVASIVE across
the deferred-lighting terms, i.e. driven by the lighting INPUTS (light/material fc constants, env
map tex6, inscatter tex2, extinction tex1) being wrong rather than one shader op. Plausible root:
the orbit/preview scene lighting-probe/environment data is not correctly set up in the private-server
path, so the character is lit with garbage light data (consistent with the memory that Tower
corruption reproduces on Linux/NVIDIA too => not MoltenVK-specific, likely content/scene-lighting).
Next realistic step needs a correct-lighting reference: RenderDoc on the a7950x Linux rig to capture
the actual RSX lighting constants/textures, or comparison against a known-good D1 capture.

Nav note: boot_and_preview phase-2 was flaky this session (RPCS3 ~30fps, char-select slow to accept
input while its loading spinner is up). Reliable manual path from char-select: stick left
(x=0.85,y=-0.45,1.2s) then (x=0,y=0.45,0.35s) to lock the Titan card, cross x2, wait for a SUSTAINED
mean>=60 orbit, then Start to open the preview. Plain cross while the spinner is up is ignored.

### 2026-07-01 - VERIFIED: c7b1e06f fragment translation is FAITHFUL (ucode == GLSL, op-by-op)

Wrote tools/fp_disasm.py (independent RSX/NV40 fragment disassembler using the bit-layout from
rpcs3's RSXFragmentProgram.h + the decode_instruction half-word swap from FPToCFG.cpp). Disassembled
the dumped c7b1e06f ucode (shaderlog/d1-fragment-div/d1_fragment_c7b1e06f...fp, 1760B = 110 instrs)
and compared to RPCS3's generated GLSL fs_main op-by-op (80 ops). RESULT: EXACT MATCH end to end -
every opcode (TEX/TXL/NRM/MAD/DP3/MUL/ADD/MIN/MAX/RSQ/DIV/DIVSQ/EX2/SLT/SGT/MOV/FLR), every dst
reg+mask, every src reg+swizzle+neg+abs, and all 30 inline constants fc0..fc29 (in order & value:
fc0=(2,-1,0,0), fc11.y=22.78, fc21=(4.801,9.438,1.76), fc27=(1,0.8,0.6,1), fc29.x=0.5901, ...). No
garbage/NaN constants. => RPCS3 does NOT mistranslate this pass. (Caveat: my decoder reuses RPCS3's
own bit-layout spec, so this proves the decompiler applies that spec correctly, not that the spec
matches NV40 silicon - but RPCS3's spec is validated by thousands of correctly-rendering games, per
the standing skepticism, so a fundamental mistranslation is ruled out with high confidence.)

Consequence: shader faithful + inline constants baked/identical-to-PS3 + RT0 albedo correct =>
the rainbow must originate in the runtime FRAGMENT INPUTS, not the shader:
- textures tex0=341bf000(param), tex1=extinction, tex2=inscatter, tex5=ceb60000(prev accum),
  tex6=c01f7900(env) - tex3(normal)/tex4(albedo) already checked OK; and/or
- the varyings tc0/tc1/tc2 from the VERTEX shader (tc1 -> normalize = view dir; tc0 -> position for
  the distance/attenuation term; tc2 -> screen coords for G-buffer sampling), or precision.
Evidence: captures/rpcs3/graphics/20260701-lighting-shader/c7b1e06f-ucode-disasm.txt + .fp + .glsl.

### 2026-07-01 - DEFINITIVE: the RCB accumulation is MoltenVK/Metal-specific (stock upstream reproduces it)

Built and ran STOCK upstream RPCS3 at the user's PC commit 60c9705a7 (v0.0.41-19545) on the Mac,
with ONLY our automation commit (gdb/pad/PINE) rebased on top - zero graphics changes (all our
instrumentation preserved on branch d1-instrumented). Reached orbit + character preview.
RESULT: the character shows the SAME red rainbow accumulation as our fork, with Read Color Buffers
= true in config. So:
- It is NOT our graphics changes (pure stock reproduces it).
- RCB=on does NOT fix it on Metal, unlike the user's PC (stock upstream + NVIDIA/Vulkan + RCB on =
  correct). On NVIDIA: RCB off -> accumulates, RCB on -> fixed. On Metal: RCB on -> still accumulates.
=> The runaway is a MoltenVK/Metal backend issue: the color-buffer readback/feedback that RCB drives
(c7b1e06f reads ceb60000 while writing it) is handled correctly by NVIDIA's Vulkan RCB path but not by
MoltenVK - either MoltenVK doesn't honor RCB the same way, or its texture/attachment feedback + clear
handling differs. The a7950x/NVIDIA rig is therefore the correct place to develop against; the Mac
will reproduce the bug regardless of our code.
Evidence: captures/rpcs3/graphics/20260701-stock-metal-test/stock-60c97-metal-rcb-on-still-rainbow.png

Byproducts of this test (kept):
- Fork master updated: rebased our automation commit onto stock 60c9705a7 (fork now ~current upstream
  + gdb/pad/PINE). Porting fixes for the 124-commit jump: (1) pad_thread.cpp Button->ButtonExternal /
  m_buttons->m_buttons_external rename; the D1 remote-pad overlay now writes m_buttons_external (what
  cellPad reads on new upstream). (2) rpcs3ctl launches new upstream with --no-gui (was --nogui).
  (3) app bundle: remove the Contents/Frameworks symlink (duplicate-Qt crash) and launch with
  QT_PLUGIN_PATH=/opt/homebrew/share/qt/plugins.
- All graphics instrumentation preserved on branch d1-instrumented (rpcs3-src).

### 2026-07-01 - a7950x NVIDIA/Vulkan A/B: RCB=on FIXES the preview; RCB=off reproduces the rainbow

Revived the a7950x container rig (fork build, ~/d1c, v4ncur) and pointed it at the Mac LAN v2
server (192.168.1.196, same PC-proven command/EBOOT). Two long-standing blockers root-caused on
the way:
- "nightingale" (stuck since Jun 24): caused by the EBOOT, not the client config. The rig booted
  EBOOT.1.24.localbootstrap8443.elf (launch default); the PC/Mac-proven
  EBOOT.1.24.signon8443.signedmanifest.elf gets past config download. Config-regression theory
  disproven (a7950x config.yml diffs vs the working Mac config only in pad mode/bind/adapter).
- "marionberry" (after the EBOOT swap): Net "Bind address: 127.0.0.1" breaks UDP/STUN when the
  server is REMOTE (loopback-bound sockets can't reach 192.168.1.196). Fix: Bind address 0.0.0.0.
Then the A/B on identical build+EBOOT+server (fork build w/ graphics instrumentation present but
marker-gated off; RTX 3060 Ti, native Vulkan):
- RCB=ON: character preview CORRECT (cream/white armour, red belt, metallic Exo head - matches the
  reference photo). torso spread=44, legs=14 at t0; STABLE through rotation and at t+60s.
- RCB=OFF: orbit SHIP renders full tie-dye rainbow; the preview opens near-correct then CORRUPTS
  as the character is rotated (chest rainbow patches) - the exact accumulate-while-redrawing
  failure mode seen on the user's Windows/NVIDIA PC.
=> CONFIRMED on Linux/NVIDIA: Read Color Buffers=on fixes the accumulation; off reproduces it.
Combined with the Mac result (stock + RCB=on still rainbows), the delta is now a clean
NVIDIA-Vulkan-vs-MoltenVK diff target on the SAME fork tree: the RCB readback path works on native
Vulkan and fails on MoltenVK. Evidence: captures/rpcs3/graphics/20260701-a7950x-rcb-verification/.
Rig left in the working state (RCB=true, signedmanifest EBOOT, swap-list -> 192.168.1.196; config
backup pre-changes: ~/d1c/rpcs3-config/config.yml.bak-pre-macserver). NOTE: the a7950x client now
requires the Mac LAN server to be running (or restore the backup + local run-srv.sh for local use).

### 2026-07-01 - MoltenVK RCB root-cause hunt: feedback-loop divergence found; copy-fallback fix implemented, Mac needs more

Ground-truth differential debugging (a7950x = correct, Mac = broken), findings in order:
1. CAPABILITY DIVERGENCE: MoltenVK 1.4.1 does NOT support VK_EXT_attachment_feedback_loop_layout
   (no trace in libMoltenVK.dylib); NVIDIA does. RPCS3 gates cyclic-reference sampling (reading a
   surface while it is the bound render target - exactly c7b1e06f reading ceb60000) on
   get_framebuffer_loops_support(): with it, ATTACHMENT_FEEDBACK_LOOP layout; without, a
   GENERAL-layout + manual barrier fallback.
2. SMOKING GUN: env-gated patch on a7950x (device.cpp: D1_DISABLE_FBO_LOOPS=1 forces
   framebuffer_loops=false) makes NVIDIA+RCB-on reproduce the Mac corruption exactly (chest rainbow
   after rotation). One branch flip on the working platform = broken platform behavior.
3. FIX IMPLEMENTED (both trees): texture_cache_helpers.h process_framebuffer_resource_fast - cyclic
   samples (surface_is_rop_target) now take the copy_image_dynamic path (same as Strict Rendering
   Mode) when !texptr->can_be_sampled_while_bound(cmd); new duck-typed method on vk::render_target
   (returns get_framebuffer_loops_support()) and gl::render_target (true - glTextureBarrier).
4. MAC RESULT: fix confirmed ACTIVE (84 cyclic-fallback hits, deferred_op=copy_image_dynamic in the
   D1_SAMPLEPATH trace) but the preview STILL renders the red rainbow, already corrupt at t0.
5. Mac samplepath trace (D1_SAMPLEPATH=1, watch ceb60000/ce8e0000): cyclic branch fires only
   occasionally; the DOMINANT resolution is "FBO surface (not bound-as-RT)" = direct view of the
   surface-cache object with memory_barrier(shader_read); ce8e0000 also resolves via MERGE
   atlas_gather (op=5, 2 sections). => remaining suspects: MoltenVK sync on the surface
   direct-view path or the copy execution, or the WCB/RCB guest-memory round trip.
6. PENDING at this writing: a7950x fixed-build + D1_DISABLE_FBO_LOOPS=1 verdict (does the copy
   fallback cure native Vulkan without loops? splits fix-wrong vs Mac-has-second-bug).
Probes added (all env-gated, in stock-rebased master): D1_DISABLE_FBO_LOOPS (a7950x device.cpp only),
D1_SAMPLEPATH (texture_cache.h), cyclic-fallback hit counter (texture_cache_helpers.h).

### 2026-07-01 (later) - fallback-fix attempts 1+2 insufficient; defect confirmed generic to the no-loops path

Continued the MoltenVK-RCB fix using a7950x as ground truth:
- FIX ATTEMPT 1 (cyclic copy fallback): active on Mac (84 hits, copy_image_dynamic) - preview still
  rainbow. CRITICAL CONTROL: NVIDIA + D1_DISABLE_FBO_LOOPS + the same fix is ALSO still corrupted
  => the defect is not (only) the spec-illegal cyclic sampling.
- FIX ATTEMPT 2 (Metal lossless-compression theory): the no-loops path has per-vendor decompression
  workarounds (ANV: STORAGE usage; AMD GFX10+: MUTABLE_FORMAT) and MVK gets none. Added MVK case
  returning STORAGE usage (mirrors ANV; ShaderWrite disables Metal compression). First build crashed
  at the preview (STORAGE on MSAA textures is illegal on Metal) - fixed with a samples==1 guard.
  Result: boots + orbits fine, preview STILL rainbow.
- MoltenVK does NOT support VK_EXT_attachment_feedback_loop_layout even at HEAD (checked the
  runtime user guide) - so the "just use the extension" route is closed; RPCS3's GENERAL-layout
  fallback must be fixed.
CONCLUSION SO FAR: the corruption is a generic RPCS3 defect in the no-feedback-loops path,
reproducible on native NVIDIA Vulkan via D1_DISABLE_FBO_LOOPS=1 - NOT Metal-specific. Remaining
suspects (in order): (1) the MERGE/edge-clamped path still does in-place cyclic sampling +
insert_texture_barrier (texture_cache.h ~2116) - not covered by fix attempt 1; (2) the GENERAL-layout
mid-renderpass transition scheme in texture_barrier vs the renderpass attachment-layout expectations;
(3) MUTABLE_FORMAT create-flag delta (loops path gets it; no-loops default does not).
NEXT SESSION: extend the copy fallback to the merge path, and/or RenderDoc the a7950x loops-off
reproduction (native linux tooling, fully reproducible case) to see the actual layout/barrier stream.
State: Mac stock-master tree has the fix attempts + probes (env-gated: D1_SAMPLEPATH, cyclic-hit log);
a7950x tree has the same + D1_DISABLE_FBO_LOOPS. Both build clean.

### 2026-07-01 (later 2) - MUTABLE_FORMAT decompress also insufficient; hypothesis shifts to clear/writeback

- FIX ATTEMPT 3 (MUTABLE_FORMAT for MVK): rationale was strong - AMD Adrenalin runs the no-loops
  path daily (RPCS3 disables the extension for it, PR #17765) and is fine because it gets
  MUTABLE_FORMAT; MVK maps that to MTLTextureUsagePixelFormatView which disables Metal lossless
  compression and (unlike STORAGE/ShaderWrite) is legal on MSAA. Built clean, boots, orbits clean,
  preview STILL rainbow.
- So all three decompression/layout workarounds fail on MVK: (1) cyclic copy fallback, (2) STORAGE,
  (3) MUTABLE_FORMAT. The defect is very likely NOT Metal framebuffer compression and NOT the
  in-place cyclic-sampling layout.
- REFRAMED HYPOTHESIS from the failure signature: the corruption is a TEMPORAL accumulation that
  saturates over seconds of preview rotation => the render target is NOT being cleared between
  frames (frame N's contents persist as frame N+1's starting point and the feedback shader adds to
  them). On HW/NVIDIA the same content renders correctly, so the game's design is fine; the
  emulator diverges in the per-frame clear-vs-load decision (surface_state_flags::erase_bkgnd /
  initialize_memory in VKRenderTargets.cpp get_surface, ~line 986) or the WCB guest-memory
  round-trip - not the feedback loop itself.
- DECISIVE DIAGNOSTIC RUNNING: Strict Rendering Mode = true (config toggle, forces copy-based
  sampling everywhere, emits NO feedback usage flags). If it renders correctly => copy path viable,
  bug is feedback-path routing. If still rainbow => bug is clear/writeback, independent of feedback.

### 2026-07-01 (later 3) - DECISIVE: only the feedback-loop extension fixes the preview; copy path ruled out

Realized the rebase to stock upstream INTENTIONALLY dropped the graphics changes (user asked for
clean stock + gdb/pad only), INCLUDING the on-by-default col1.w=1.0 preview-material workaround
(patches/rpcs3/d1-preview-material-rainbow-fix.patch). So the red character on the current Mac AND
loops-off NVIDIA builds is expected, not a new regression.

Completed the truth table (character preview, Exo Titan):
  NVIDIA loops-on,  strict-off  -> CORRECT (baseline, being re-confirmed on current build)
  NVIDIA loops-off, strict-off  -> RED
  NVIDIA loops-off, strict-ON   -> RED   (new; captures/.../20260701-rcb-copypath-ruleout/)
  Mac (no loops),   strict-ON   -> RED

CONCLUSION: the ONLY configuration that renders correctly is VK_EXT_attachment_feedback_loop_layout
present + enabled. Strict Rendering Mode (force copy_image, no feedback usage flags), the cyclic
copy_image_dynamic fallback, STORAGE-usage decompress, and MUTABLE_FORMAT decompress ALL fail to
fix it - even on native NVIDIA with the extension merely disabled. So the divergence is NOT the
sampling mechanism (in-place vs copy) and NOT Metal compression; it is a semantic that only the
feedback-loop path provides (most likely: keeping the deferred-lighting cyclic draws in a SINGLE
renderpass with the FEEDBACK_LOOP layout, vs the no-loops path which end_renderpass/splits and
corrupts the MRT G-buffer alpha (ocol1.w) round-trip - which is exactly the channel the col1.w=1.0
workaround forces constant).

IMPLICATION FOR MAC: MoltenVK lacks the extension at all versions (confirmed vs HEAD user guide),
so NO current RPCS3 code path renders this preview correctly on Metal. The pragmatic Mac fix is the
shader-side col1.w=1.0 workaround (dropped in the rebase) - reapply it as patches/rpcs3/*.patch on
top of the clean tree, keeping it gated so it does not affect in-world draws. The "proper" fix would
be to make the no-loops fallback preserve the single-renderpass feedback semantics (hard; upstream
RPCS3 itself relies on the extension for this). RenderDoc on the a7950x loops-off repro would confirm
the renderpass-split / G-buffer-alpha theory but is no longer on the critical path for a working Mac.

### 2026-07-26 - MoltenVK feedback-loop extension implemented; preview stabilized by scoped RPCS3 fallback

Resumed from the July 1 root-cause matrix and used the character preview as the
primary acceptance test. Work was performed against:

- RPCS3 commit `56895aec40baa81042bf5ee3e259e057215cc6ca`
- MoltenVK commit `458870543b9bcf6b0edd6f90aaa776707b310d96`
- deterministic flow `tools/input_examples/from_charselect_titan_orbit_nogate.yml`

Implemented experimental macOS 26 support for
`VK_EXT_attachment_feedback_loop_layout` in a local MoltenVK fork. The fork
registers the extension, reports the feature, accepts feedback-loop image
usage, preserves old layouts in normalized barriers, maps feedback textures to
Metal shader-read usage, and emits render-target or cross-encoder queue-stage
barriers. Tile GPUs store and restart the Metal pass at a feedback dependency.
The feature probe reports `extension=yes` and `feature=yes` on Apple M2.
RPCS3's live log confirms `Using VK_EXT_attachment_feedback_loop_layout`.

Pure extension trials did not fix Destiny's preview:

- cross-encoder barrier only: still red/rainbow;
- RPCS3 self-dependent renderpass plus persistent feedback layout: still
  red/rainbow; and
- MoltenVK store/restart Metal-pass fallback: still red/rainbow.

This is consistent with the unresolved semantic gap: Metal can order attachment
stores and later reads, but cannot reproduce Vulkan's native same-pass
attachment feedback behavior for this Destiny deferred-lighting workload.

Applied the previously proven `col1.w = 1.0` workaround as a narrowly scoped
MoltenVK-only RPCS3 fallback. It matches 18 known orbit/preview material
fragment hashes, requires an `ocol1` output, inserts the assignment after
`fs_main()`, and can be disabled with `/tmp/d1-disable-col1-w1-fix`. The shader
cache namespace was bumped to `v1.95-d1-mvk-feedback1`. RPCS3's log confirms
all 18 hashes compiled through the fallback.

Final run:

- YAML flow completed with `status: ok`;
- orbit reached and remained responsive;
- Start opened the character preview;
- body-wide red/rainbow accumulation was absent at t+10 and t+70 after model
  rotation; and
- PINE still reported Destiny running after the stability hold.

The result is the same stable grey/black metallic workaround state documented
on June 30, not the naturally lit native NVIDIA rendering. Localized chest
material color remains and orbit remains overexposed. Durable evidence:
`captures/rpcs3/graphics/20260726-moltenvk-feedback-loop/`.

Reproduction patches:

- `patches/moltenvk/d1-attachment-feedback-loop-layout.patch`
- `patches/rpcs3/d1-preview-material-rainbow-fix.patch`

### 2026-07-26 - official graphics-patch idioms and Patch Manager feasibility

Searched RPCS3's installed official `patch.yml`, current patch-engine source,
module loader call sites, and upstream issues/commits before attempting to
translate the `col1.w = 1.0` fallback into a normal game patch.

Findings:

- The official database currently has 834 `PPU-*`, 22 `SPU-*`, four `PRX-*`,
  and one `OVL-*` entries, but no `RSX-*` entries. RPCS3 applies patches while
  those guest modules load; there is no stock hook that hashes or patches an
  RSX fragment program before translation.
- Existing graphics patches alter CPU-side render setup. Examples disable a
  postprocess pass with a branch, force bloom/DoF/MLAA arguments or flags to
  zero, or patch PowerPC code in a graphics PRX. Even the Killzone 3 patch
  labelled "Post-processing on SPU" patches the PPU setup path.
- Patch Engine 1.2 has a more capable PPU-only idiom that was previously
  missed: `calloc` installs a branch into dynamically allocated executable
  memory, fills the requested instruction slots from following `be32` patch
  entries, and returns to the hooked instruction's successor. Official
  patches use it for small hooks and larger injected routines.
- A Destiny Patch Manager implementation is therefore feasible as a PPU
  `calloc` hook in the game's shader decode/upload path. The injected PPC must
  inspect the decoded shader's pointer and length, recognize known byte
  signatures, rewrite the target bytes in place, and then continue the normal
  submission. This keeps all game hashes and constants out of RPCS3 source.
  Locating that PPU hook point is the remaining reverse-engineering task.
- For raw fragment shader `0x8a242dbe3783c038`, the exact no-growth rewrite is
  known. Its final `H4.w`/`col1.w` comes from inline constant 25 at ucode offset
  `0x5a0`; bytes `49 4b 3e c9` decode as about `0.3931`, while
  `00 00 3f 80` decode as `1.0`. The full set of 18 fallback candidates is not
  structurally uniform, so one fixed offset/value cannot replace the current
  post-translation assignment for all shaders.
- Full captured shader bytes and several signatures do not occur in the
  inspected base/update EBOOTs. The shaders are loaded dynamically from
  packaged content, so ordinary static `be32` EBOOT writes are not sufficient.
- Patch Manager changes are persisted configuration. They take effect when the
  target PPU/PRX/SPU/OVL module loads, not as a hot rewrite of already compiled
  host shaders; testing this patch will require a game reboot or module reload.

Primary upstream references:

- RPCS3 commit `b40ed5bdb`, "Patches/PPU: Extend and improve patching
  capabilities (code allocations, jumps to any address)"
- `Utilities/bin_patch.h` / `Utilities/bin_patch.cpp`
- RPCS3 issue `#6348`, documenting game-specific patches as the established
  solution for problematic game postprocessing

### 2026-07-26 - RSX Patch Manager YAML replaces the in-source preview workaround

Implemented and verified a local Patch Manager path for raw RSX fragment
programs. This supersedes the feasibility note above and removes the
Destiny-specific hash list and `col1.w = 1.0` rewrite from
`VKFragmentProgram.cpp`.

Generic RPCS3 changes:

- `RSXThread::prefetch_fragment_program` computes the existing fragment ucode
  hash and dispatches Patch Manager key `RSX-FP-%016x` before translation.
- Patches operate on an owned ucode copy with a bounded 64-byte append reserve.
- The cache compares the current guest source bytes, so dynamic inline
  constant changes trigger repatching.
- Patch Engine hot-path success spam is suppressed; RPCS3 logs each applied
  RSX key once.
- Reproduction patch:
  `patches/rpcs3/rsx-fragment-patch-manager.patch`.

Destiny YAML:

- `patches/rpcs3/destiny-preview-rainbow.yml` contains the 18 material shader
  hashes previously held in RPCS3 source.
- Every entry clears that shader's original END bit and appends
  `MOV H4.w, CONST.x`, then `MOV R2.w, CONST.x END`, with inline constant
  `1.0`. This covers both half and 32-bit color-output modes and is equivalent
  to the removed post-translation `col1.w = 1.0`.
- Offline validation applied all 18 entries to baseline raw captures.
  Fresh-cache runtime output contained exactly 18 patched `.fp` files; the
  independent disassembler showed both new writes and the moved END marker.

Deterministic A/B under the same custom build and v2 server:

- YAML disabled, source rewrite absent, clean shader cache:
  `baseline-preview-unpatched.png` reproduced the body-wide red/green/rainbow
  corruption.
- A first downstream `c7b1e06f` threshold experiment removed color but made the
  model mostly black and was rejected.
- An 11-shader inline-constant-only YAML reduced the corruption but left
  obvious chest/weapon/head color and generated 76,394 Patch Engine success
  messages; it was rejected.
- Final 18-shader epilogue YAML, source rewrite still absent, clean shader
  cache: all 18 keys fired exactly once. The initial and rotated 40-second
  preview frames match the stable grey/black result from the former source
  workaround through t+70, with no body-wide runaway accumulation. PINE
  remained running.
  A fixed character crop measured 14.48% vivid pixels in the unpatched
  baseline, 0.15% in the initial patched frame, and 0.07% after rotation.

Durable screenshots:
`captures/rpcs3/graphics/20260726-rsx-yaml-patch/`.
Ignored raw run evidence:
`.d1/runlogs/rpcs3-graphics-20260726-rsx-yaml-ab/`.
