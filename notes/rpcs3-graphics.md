# RPCS3 Graphics Corruption

This note tracks the current model for Destiny 1 Tower graphics corruption in
the local custom RPCS3 build. Chronological run details live in
`progress_logs/2026-06-13-rpcs3-graphics.md`.

For the current headless Linux Steppes color strip and Lunar Complex lighting
fixes, see [RPCS3 scene artifacts](rpcs3-scene-artifacts.md). The MoltenVK
investigation below concerns the separate local Mac renderer.

## 2026-09-13: Character-preview lighting

See [character-preview lighting](rpcs3-preview-lighting.md) for the shared
stencil/KIL fixes, physical PS3 shader tests, and the deferred depth-copy
format correction that restores Mac inventory lighting.

## 2026-09-13: Tower fog fixed at depth readback

The subsequent residual preview investigation found a shared Vulkan atlas
readback bug. See [character preview atlas readback](rpcs3-preview-atlas-readback.md)
for the isolated fix and standalone regression test. The July feedback-loop
explanation below is historical and does not explain this texture data loss;
the July shader workaround is disabled in the current comparison.

Headless live Linux/Mac stage comparison found that the Mac's derived distance
texture was nearly constant at the far plane. Recovering source render-target
depth scale/bias in `vk::copy_image_to_buffer` fixes the Tower fog and white
rectangles. Same-session off/on testing reproduced and removed the artifact.
See [Mac normalized depth readback](rpcs3-macos-depth-readback.md) for the code,
numerical comparison, screenshots, and remaining preview speckling.

The July preview workaround below was disabled for this test. Its findings
concern a separate residual material problem, not the Tower fog's root cause.

## 2026-07-26: MoltenVK extension path and preview workaround

A local MoltenVK fork based on commit `458870543b9bcf6b0edd6f90aaa776707b310d96`
now advertises and enables `VK_EXT_attachment_feedback_loop_layout` v2 on macOS
26. The implementation:

- reports `VkPhysicalDeviceAttachmentFeedbackLoopLayoutFeaturesEXT`;
- accepts `VK_IMAGE_USAGE_ATTACHMENT_FEEDBACK_LOOP_BIT_EXT` and maps it to
  `MTLTextureUsageShaderRead`;
- preserves old/new feedback layouts in normalized image barriers;
- translates active-pass dependencies to Metal render-target barriers; and
- stores/restarts tile render passes with a queue-stage dependency when a
  cross-encoder barrier is required.

The standalone feature probe reports `extension=yes` and `feature=yes` on the
Apple M2. RPCS3's log confirms `Using VK_EXT_attachment_feedback_loop_layout`.
Patch: `patches/moltenvk/d1-attachment-feedback-loop-layout.patch`.

The extension path alone did **not** make Destiny match the then-used
NVIDIA/Vulkan reference. Cross-encoder barriers, an RPCS3 self-dependent
renderpass/persistent feedback layout, and a Metal pass-restart implementation
all left the character preview red/rainbow. Those experiments did not isolate
the later-proven atlas data loss and do not establish a Metal limitation as
the cause of this symptom.

The July Mac fallback was a local Patch Manager YAML:
`patches/rpcs3/destiny-preview-rainbow.yml`. The generic RPCS3 support is
reproducible from
`patches/rpcs3/rsx-fragment-patch-manager.patch`; it adds an
`RSX-FP-<16-digit ucode hash>` target that patches an owned fragment-program
copy before translation. RPCS3 source contains no Destiny shader hashes or
game constants.

For each of the 18 known orbit/preview material shaders, the YAML clears the
original RSX END bit and appends two terminal microcode writes:
`MOV H4.w, 1.0` for half exports and `MOV R2.w, 1.0` for 32-bit exports. The
second instruction owns the new END bit. Generated-cache disassembly confirms
the appended instructions in all 18 programs.

The old `VKFragmentProgram.cpp` hash list and post-translation
`col1.w = 1.0` rewrite were removed before verification; the Vulkan cache
namespace is back to upstream `v1.95`. With the YAML disabled and a clean
cache, the deterministic preview reproduced body-wide red/green corruption.
With the YAML enabled and another clean cache, RPCS3 logged all 18
`RSX-FP-*` keys exactly once, reached orbit, opened preview, and remained in
the same stable grey/black workaround state after model rotation and a
40-second hold. Evidence:
`captures/rpcs3/graphics/20260726-rsx-yaml-patch/`.

Residual limitation: the Mac result is the previously documented stable
grey/black metallic workaround state, not the naturally lit cream/red NVIDIA
reference. Localized chest material color remains and orbit is still more
overexposed than the native reference. Patch Manager changes require a game
reboot; clear the shader cache when changing the microcode patch during
development. Enable this workaround on the affected MoltenVK setup only;
native Vulkan with working attachment feedback loops should leave it disabled.

### Patch Manager implementation

Stock RPCS3 has no RSX Patch Manager target. The local hook is in
`RSXThread::prefetch_fragment_program`, after program analysis and before host
shader translation. It hashes the original ucode with RPCS3's existing
fragment hash function, calls the normal patch engine under `RSX-FP-%016x`,
and caches the owned patched bytes by guest source address. Source-byte
changes invalidate that cache, preserving dynamically updated inline
constants. Patch Engine's normal success message is suppressed on this hot
path; RPCS3 emits one concise notice per applied RSX key instead.

The 64-byte bound is intentionally small and sufficient for the two
instruction-plus-literal pairs used here. Patch writes outside the original
program plus that reserve are rejected by the existing patch-engine memory
translator.


## 2026-07-01 (CURRENT MODEL): the albedo is CORRECT; the rainbow is in the DEFERRED LIGHTING

Direct render-target readback (VKDraw.cpp `/tmp/d1-preview-rt0-dump`, converted to PNG) changed the
whole picture. All prior "ocol0 is the rainbow" claims were measured from the FINAL presented image
under shader forcings, never the RT itself - a methodology error.

- RT0 = the material albedo G-buffer `ce8e0000` (BGRA8, 1024x624). Dumped directly it shows a
  RECOGNISABLE, mostly-correct character: metallic Exo head, neutral/grey torso, tan arms, grey
  weapon (a plausible desaturated albedo); only the legs read red. Full-buffer avg is neutral.
  => The material producers (8a242d et al., the focus of ~6 weeks) are essentially CORRECT. Editing
  them was the wrong stage.
- RT1 = the normal G-buffer (`cde10000`/`ce1a8000`/`ce540000`, triple-buffered). Dumped, its normal
  RGB is a sensible smooth normal map. Its ALPHA (RT1.w = material producers' `col1.w`) is per-part
  on the character (torso ~131, legs ~170 of 255; background 255).
- The character is DEFERRED-LIT. The pass that consumes the albedo is fp `0xc7b1e06f0de84224`: it
  samples [341bf000 param, c3878880 extinction, cf2e0000 inscatter, RT1 normal, ce8e0000 ALBEDO,
  ceb60000 prev-accum, c01f7900 env] and writes `ceb60000`. It is the ONLY pass sampling the albedo.
  (Earlier desaturation of 351353/19202 did nothing because those are scene lighting - they never
  sample the albedo.)
- c7b1e06f is atmospheric aerial-perspective at the tail (`final = surface*transmittance + inscatter`,
  per-channel `exp2(-extinction)`), BUT that is not the cause: forcing output = pre-atmosphere colour
  h4 (`/tmp/d1-c7b1-h4only`) is MORE red (spread 231 vs 147), so the surface-lighting / the ceb60000
  accumulation feeding h4 is already red.
- Mechanism link to the `col1.w=1` fix below: c7b1e06f branches on RT1.w (`cc0.x = RT1.w > fc3.x`,
  line 683) to gate a lighting term (line 711). Per-pixel RT1.w => per-part lighting branch => the
  rainbow. Forcing `col1.w=1` makes that branch uniform, which is WHY it removes the rainbow - but it
  over-corrects to grey (loses the reference's colour) rather than producing correct lighting.

RESOLVED 2026-07-01 (see the section below): the rainbow is a temporal accumulation in the
c7b1e06f read-modify-write of ceb60000, fixed by `Read Color Buffers: true` on native Vulkan
(Windows/NVIDIA and Linux/NVIDIA both verified) but NOT on macOS/MoltenVK. The remaining work is a
MoltenVK-vs-Vulkan diff of the RCB readback path, not shader/constant archaeology.

## 2026-07-01 (RESOLVED MECHANISM): rainbow = frame-to-frame accumulation; RCB=on fixes on Vulkan, not MoltenVK

User observation (Windows/NVIDIA PC, stock RPCS3 60c9705a7): the preview character starts
near-correct and SATURATES to the rainbow over seconds while being moved, with ghosting - a
missing-clear / feedback accumulation, not a static shader bug. `Read Color Buffers: true` fixes it
completely there. Mechanism fits c7b1e06f exactly: it samples tex5=ceb60000 while writing ceb60000
(read-modify-write); without RCB the feedback reads stale/accumulated data and compounds each frame.
Verification matrix (identical EBOOT.1.24.signon8443.signedmanifest.elf + v2 server):
- Windows/NVIDIA stock 60c97: RCB off -> saturating rainbow; RCB on -> CORRECT (user-verified).
- Linux/NVIDIA a7950x fork build (native Vulkan): RCB off -> orbit ship tie-dye + preview corrupts
  on rotation; RCB on -> CORRECT (cream armour/red belt/metal head, matches reference; stable
  through rotation and time). Evidence: captures/rpcs3/graphics/20260701-a7950x-rcb-verification/.
- macOS/MoltenVK, BOTH our fork and stock 60c97: RCB on -> STILL rainbows
  (captures/rpcs3/graphics/20260701-stock-metal-test/). => MoltenVK's RCB readback path is broken
  where native Vulkan's works; that is the bug to fix (diff target: same fork tree runs correctly
  on the a7950x rig). The deployed col1.w=1 shader workaround remains the practical Mac dodge (it
  makes the RT1.w-driven feedback uniform).
Separate issue: the z-fighting/flicker on the head/chest is Mac-only and NOT part of this
accumulation (absent on both NVIDIA setups).

## 2026-07-01 (ROOT CAUSE; IMPLEMENTATION STATUS SUPERSEDED): feedback-loop layout is required

The "MoltenVK RCB readback is broken vs native Vulkan" framing above was too narrow. A four-cell
differential (Exo Titan preview, identical EBOOT + v2 server) proves the divergence is the
feedback-loop extension itself, not RCB readback, not Metal compression, not the sampling mechanism:

| GPU / config | result |
|---|---|
| NVIDIA, loops-on, strict-off (default) | CORRECT |
| NVIDIA, `D1_DISABLE_FBO_LOOPS=1`, strict-off | RED (reproduces the Mac) |
| NVIDIA, `D1_DISABLE_FBO_LOOPS=1`, Strict Rendering Mode ON | RED |
| MoltenVK (no extension possible), Strict Rendering Mode ON | RED |

Evidence: `captures/rpcs3/graphics/20260701-rcb-copypath-ruleout/`. So RCB=on is necessary but not
sufficient; the sufficient condition is the extension being present AND enabled. Disabling it on
NVIDIA reproduces the Mac exactly, and NO fallback recovers correctness:
- Strict Rendering Mode (force `copy_image_dynamic`, emit no feedback usage flags) - RED even on NVIDIA.
- Cyclic `copy_image_dynamic` fallback when `!can_be_sampled_while_bound` - RED.
- MVK STORAGE-usage decompress (samples==1) - RED (and crashes on MSAA surfaces).
- MVK MUTABLE_FORMAT decompress (= AMD Adrenalin's no-loops workaround, PR #17765) - RED.

Mechanism: with the extension the deferred-lighting cyclic draws (c7b1e06f reading/writing ceb60000)
stay in ONE renderpass at ATTACHMENT_FEEDBACK_LOOP_OPTIMAL layout. Without it, `insert_texture_barrier`
ends the renderpass, transitions to GENERAL, and reopens - splitting the pass and corrupting the MRT
G-buffer alpha (RT1.w / ocol1.w) round-trip, which is exactly the channel the `col1.w=1` workaround
forces constant. Copy-based sampling still splits the pass, so it does not help.

Official MoltenVK lacked `VK_EXT_attachment_feedback_loop_layout` when this matrix was recorded.
The 2026-07-26 local fork now exposes and exercises it, but Metal's pass semantics still do not
produce the native Vulkan result for Destiny. The scoped `col1.w=1.0` MoltenVK fallback remains
necessary and is now applied through the local RSX Patch Manager YAML.

## 2026-06-30: texture pipeline DEFINITIVELY RULED OUT (it is the producer shader)

Paint-by-size diagnostics in the DXT1 upload (TextureUtils.cpp), live on the character preview:
- Painting ALL DXT1 textures solid green -> character fully green (its colour DOES come from
  DXT1 textures, as expected).
- Painting ONLY the large 1024^2 (w>=200 block) textures a grey gradient -> character STAYED
  rainbow. So the 1024^2 albedo (the focus of the prior 6 weeks AND the 2026-06-29..30 session)
  is NOT the colour source.
- Painting by size {64=red,32=green,16=blue} -> body RED (256^2), chest/weapon GREEN (128^2),
  head BLUE (64^2): the colour is driven by small textures / low mips.
- Dumping those: a correct GREY armour albedo exists AND magenta GEARSTACK/material maps exist;
  both decode CORRECTLY as standard DXT1 (no swizzle/format/byte issue recovers/breaks them).

Then read the generated GLSL for fp 0x8a242dbe3783c038: the stale shader cache had a leftover
diagnostic probe (`col0 = TEX2D(2); return;`, the d1-preview output-target hook) baked in;
regenerating a CLEAN shader still renders rainbow (colour shifts but stays divergent). So the
texture pipeline (format/swizzle/mip/upload/decode) is PROVEN CORRECT and the divergence is
entirely the producer 8a242d FORWARD-LIT col0 combine - consistent with the existing
"lit material / vertex-stage-lighting / combine" localization above. tc0-tc2 in the fragment
program are per-vertex LIGHTING vectors, not texcoords. Stop re-investigating textures.

## 2026-06-30 (FIX FOUND; DEPLOYMENT SUPERSEDED): force material ocol1.w=1

SOLVED and deployed ON BY DEFAULT. The orbit/preview material producers (all
`d1_is_orbit_preview_material_candidate` shaders, incl. 8a242d) write ocol1 as a G-buffer whose .w
channel is consumed by a downstream combine/tonemap. The character MRT draws use NO blending
(blend en=[0 0 0 0]), and the material fragment programs are faithful vs the raw PS3 ucode, so the
divergence is in how RPCS3 consumes ocol1.w on this build - its per-pixel variation becomes a strong
per-body-part red/blue/green "rainbow". Isolation proof: forcing ocol1.w=1 (keeping the real normal
RGB) neutralises the whole character; forcing ocol1=black does NOT (so it is not additive blending).

Historical implementation: `VKFragmentProgram.cpp` appended `col1.w = 1.0;`
after `fs_main()` for every material candidate. That source rewrite has been
removed and replaced by the 2026-07-26 RSX Patch Manager YAML documented at
the top of this file. Its original run produced coherent grey/metallic armour; chroma-spread
drops from ~130-200 to 5-8 (chest/legs), ~45 head residual. Evidence:
captures/rpcs3/graphics/20260630-preview-material-ocol0-localization/12,13,14-FIX-*.png.
Caveat: if these shaders also draw the character in-world with correct lighting, forcing ocol1.w=1
could change that; likely shares the same downstream bug (unverified). A cleaner root fix would
correct the downstream ocol1.w consumer / RT1 alpha handling instead of forcing it in the shader.

The sections below are the investigation history that led here (albedo path was a red herring: all
ocol0/material tests kept ocol1 intact, so the real ocol1.w path stayed active the whole time).

## 2026-06-30 (superseded by the FIX above): rainbow driven by the NORMAL G-buffer (ocol1)

Decisive test: force 8a242d's ocol1 (the normal G-buffer output) to a uniform value
(vec4(0.5,0.5,1.0,1.0)) and leave everything else stock. The ENTIRE body collapses to NEUTRAL:
chest/arm/legs chroma-spread all drop to 20-26 (from baseline 130-200). See runlog
294-FORCE-OCOL1.png. => the per-body-part red/blue/green is produced by the per-part NORMAL being
consumed by the deferred LIGHTING/resolve pass (a colour that varies with surface orientation =
a colour environment / SH-ambient lookup, or a normal-encoding mismatch). It is NOT 8a242d's
albedo/material (ocol0). Every ocol0/material experiment this session (tex0/tex2/tex3/tex4, fc4,
divsq, the combine) was on the WRONG output: because those tests kept ocol1 (the real normal)
intact, the deferred lighting - the true colour source - was always in the loop. The fragment
translation is faithful (verified vs raw ucode), so the bug is in the NORMAL path: either 8a242d's
ocol1 normal encoding, the vertex TBN (tc0/tc1/tc2) feeding it, or the deferred lighting shader's
environment/normal-decode. This matches the older "tc0-tc2 TBN / vertex-stage-lighting" candidate
and the /tmp neutral-tbn experiments. NEXT: (a) force ocol1 to a DIFFERENT fixed normal (e.g.
+X) - if the uniform body colour CHANGES with direction, the environment is colour (env/SH bug);
if it stays neutral, the normal encoding is the bug. (b) identify the deferred lighting fragment
program (samples the G-buffer RTs) and probe its env/light constants + normal decode.

## 2026-06-30 (superseded): earlier model - rainbow generated in 8a242d ocol0 by CONSTANTS/MATH

Redone with a corrected probe methodology. IMPORTANT METHODOLOGY BUG in prior probes: they
inserted `col0 = <expr>; return;` MID-shader, but 8a242d only commits at the end of main()
(`ocol0 = col0;`). Early `return` skips the commit => those probes were NO-OPS. Any earlier
finding from a mid-shader `col0=..;return;` probe (raw-albedo-via-probe, processed-h1 magenta,
runtime fc4) is INVALID. Use COMMIT-based probes (rewrite `ocol0 = col0;`) instead.

Validated facts (commit-based, ocol1 kept intact so lighting is correct):
- `#define col0 h0` - the displayed body colour IS 8a242d's ocol0 (forcing ocol0 magenta -> magenta
  body; the head and weapon are SEPARATE fragment programs, so the rainbow is PER-MATERIAL).
- Desaturating ocol0 -> body goes clean grey. The per-channel chroma lives entirely in ocol0 RGB.
- ocol0 final RGB = sqrt(h0_724.xyz * [fc20.y, fc21.z, fc23.w]) assembled via 3 separate
  `_builtin_divsq` (PS3 DIVSQ) ops.
- RULED OUT as the chroma source (each an in-place/commit test that left the body red):
  tex0 albedo (forced flat grey), tex2 gearstack (desaturated), tex3 + tex4 (forced flat),
  fc4 (forced neutral), the 3 final scale constants fc20.y/fc21.z/fc23.w (measured BALANCED,
  ~0.94:0.96:1.00), and divsq abs-floor (1e-6).
- => the divergence is generated UPSTREAM in the h0_724 material math from CONSTANTS + MATH,
  independent of every texture. Remaining suspects: constants fc0-fc3/fc5-fc19, the h3/h6/h4
  sub-chain, or DIVSQ semantics vs real PS3 hardware. Pinning it needs constant-by-constant
  bisection or PS3 GPU ground truth (RPCS3's fragment translation was verified structurally
  faithful, but per-builtin semantics/precision and exact uploaded constant values are not).

ROOT MECHANISM (2026-06-30 round 4): the combine SUBTRACTS two near-neutral quantities and amplifies
the residual. `h1_mat` (material albedo, L13) reads NEAR-NEUTRAL at runtime (torso 137:124:131,
matches inline-constant calc), yet the body is STRONGLY red, and desaturating the near-neutral
h1_mat collapses the body to grey. `h0 = tex2 - h1_mat` (L31) reads STRONGLY blue (torso
0.64:0.62:1.00) though both inputs are near-neutral = catastrophic cancellation. That residual feeds
h3 -> H -> sqrt -> the final per-channel body colour. So the divergence from PS3 is in the exact
low-order values feeding the cancellation, not in any single texture/constant (all individually
near-neutral). Global fp32 did not fix it. A real fix needs PS3 GPU ground truth OR the a7950x
Linux/NVIDIA native-Vulkan rig: read `h0 = tex2 - h1_mat` there; if it is neutral on native Vulkan
it is a Metal/MoltenVK fp16-cancellation bug, if it is the same blue it is a backend-independent
RPCS3 logic/data bug. Reads: runlog 272-READ-H1MAT.png, 273-READ-H0L31.png.

WORKAROUND (marker `/tmp/d1-desat-all-materials`, VKFragmentProgram.cpp): desaturate ocol0 for all
`d1_is_orbit_preview_material_candidate` shaders. Neutralises ALL ARMOR (body+head): chroma-spread
drops from ~130-200 to 2-10 (see runlog 266-DESATALL). The WEAPON stays green - its fp hash is not
in the candidate list yet. This is a visible workaround that greys the material chroma; it is NOT a
root fix and would grey legitimately-coloured materials if made permanent.

## Current Kept State

- Use the custom RPCS3 build under `.d1/rpcs3-src`, not stock RPCS3.
- Keep WCB and RCB enabled.
- Current orbit/preview test config keeps `Read Depth Buffer`,
  `Write Depth Buffer`, and `Force High Precision Z buffer` disabled. Re-testing
  them enabled on 2026-06-27 did not fix the current orbit over-lighting.
- ZCULL settings are not the fix for the current orbit/preview issue. The
  2026-06-29 sweep covered all 8 combinations of `Disable ZCull Occlusion
  Queries`, `Relaxed ZCULL Sync`, and `Accurate ZCULL stats` under async
  multi-threaded shader mode. None fixed the character preview; several relaxed
  sync/combined variants regressed orbit/menu rendering or failed to reach valid
  orbit.
- Alternate shader modes are not the preview fix. `Legacy Recompiler
  (single-threaded)` and `Async Recompiler with Shader Interpreter` matched the
  baseline: orbit rendered normally and the character preview stayed
  rainbow/black. `Shader Interpreter only` reached character select but did not
  reach orbit/preview within the extended trial timing, so it is not usable
  target evidence.
- Kept local RPCS3 rendering fixes/diagnostics include:
  - marker-gated Tower texture-cache range experiments for `0x341bf000` and
    `0x3442f000` behind `/tmp/d1-enable-tower-texture-cache-fix`,
  - marker-gated SPU DMA shared-tail bypass behind
    `/tmp/d1-enable-tower-spu-dma-bypass`,
  - fragment NaN/Inf output sanitization,
  - marker-gated four-hash `_builtin_div` guard for
    `0x21f3d8a3f3e4553a`, `0xa8c1594860c3ad64`,
    `0xbd1f89fe333d205`, and `0x9c293da6b59f2dd3` behind
    `/tmp/d1-enable-orbit-div-guards`,
  - marker-gated fly-in exposure-denominator floor behind
    `/tmp/d1-enable-flyin-tonemap-floor`,
  - explicit marker-gated `D1 orbit preview draw diag` with ten texture slots,
    preview vertex-layout fields, and a 20k-draw safety budget,
  - one-shot internal screenshots via `/tmp/d1-screenshot-now`, which avoids the
    macOS `screencapture` privacy prompt that can make the automation path look
    frozen even while PINE and RSX are still alive.
- The local Vulkan shader cache namespace is now `v1.98-d1` instead of upstream
  `v1.95`. This intentionally ignores older local cached pipelines after
  marker-gated D1 source rewrites polluted the normal cache. If any D1 marker
  that rewrites generated GLSL is active at boot, the cache version gets a
  `-diag-...` suffix so diagnostic shader variants do not become the default
  after the marker is removed.
- When clearing graphics diagnostics, check both `/tmp` and `/private/tmp`.
  On macOS these names can expose the same marker files, and a stale exact
  marker such as `/private/tmp/d1-preview-uv-center` can make the emulator look
  frozen by forcing a slow diagnostic path. Generated `.glsl` and `.log`
  sidecars are evidence only; the exact marker file controls behavior.
- QUARANTINED haze candidate (2026-06-27 update): the
  `0x5c7612497184214a` tonemap white-point floor
  (`max(_fetch_constant(22).xxxx, vec4(1.0))`) plus `5c761` in the
  `_builtin_div` guard did remove heavy blue Plaza fog in the 2026-06-24 live
  Tower run, but later orbit/character-preview testing proved the same shader
  state is reused outside the Tower and over-lights the normally dark orbit ship
  with flicker. The `5c761` rewrite is now opt-in only behind
  `/tmp/d1-enable-5c761-fix`; default builds leave it disabled until it is gated
  by draw context instead of hash alone.
- Tower OVER-EXPOSURE is a SYMPTOM, not the bug (2026-06-25): the white blowout at
  the final composite `0xcdd35a0affc81184` is the Tower scene HDR being **per-channel
  divergent** (R/G/B blown to very different magnitudes) and clipping to white. A
  Reinhard/grade on `cdd35a` removes the white but REVEALS the divergence as
  whole-scene rainbow on a live Tower (`tower-LIVE-tonemap-reveals-rainbow.png`), so
  any composite-level tonemap/grade is NOT a fix and was reverted. Do not re-add a
  composite tonemap; fix the upstream divergence instead.
- The per-channel divergence is the SAME family as the fly-in ship rainbow but in
  the Tower scene/lighting, and it is **state/texture dependent**: the RSX replay of
  `tower-capture.rrc.gz` does NOT reproduce the live rainbow (shows much less). So it
  must be diagnosed on a LIVE Tower, not the replay.
- RULED OUT as the cause (2026-06-25): the prior agents' guessed
  `FragmentProgramDecompiler.cpp` handlers (source register type 3 ->
  `m_last_src_value`, output scale `case 4`, `POW`/`BEMLUM`/`TIMESWTEX`). Replaying
  the Tower with the full shader cache cleared decompiled 325 fragment shaders and
  ZERO used any of those handlers. The bug is upstream of the fragment ucode
  handlers - prime suspect is the G-buffer / material **texture format
  interpretation** (`0x341bf000`/`0x3442f000`, fmts `0x9c/0xbc`, `0x9f/0xbf`)
  feeding the deferred lighting.
- RSX capture/replay is the iteration tool: file-trigger `/tmp/d1-capture-now`
  captures the on-screen frame; `rpcs3 --nogui --rsx-capture <file.rrc.gz>` replays
  it with current shaders (~1-min deterministic cycles). Tower capture:
  `.d1/runlogs/graphics-tower-20260624-verify/tower-capture.rrc.gz`.
- Plaza verification is also possible via the brute-force harness
  `.d1/runlogs/graphics-tower-20260624-verify/retry_plaza.sh`, which retries
  launches until the client sustains the stable `kind=0x06` branch and then
  captures. Use it to verify any future Tower-Plaza shader change.
- FLY-IN SHIP candidate (2026-06-24, now opt-in): the launch/fly-in tonemap shaders divide
  scene colour by an auto-exposure scalar (`colour / x.wwww.x`); in dark space
  that scalar is ~0 (const-upload-as-0 bug) and the ship explodes into a
  per-channel rainbow. The fix floors that denominator
  (`_builtin_div(h0, h2.wwww.x)` -> `(h0 / max(h2.wwww.x, 1.0))`) for
  `8714d7725ea698d3`, `3b032b00c4ad4c3b`, `2f538bac6cf31304`,
  `17ea0189433a5c6a`, `9dde82a2048b9f6`. This previously fixed the fly-in ship,
  but as of the 2026-06-27 orbit regression audit it is opt-in only behind
  `/tmp/d1-enable-flyin-tonemap-floor` until the live orbit path is stable enough
  to re-verify it. Evidence:
  `captures/rpcs3/graphics/20260624-flyin-ship-tonemap-floor-FIXED/`.

- EXPOSURE-DIVIDE FLOOR: RULED OUT (2026-06-25). Dumping all 118 Tower fragment
  shaders showed ~35 use the verified ship-fix shape `_builtin_div(colour, X.wwww.x)`
  (divide colour by an exposure/luma scalar in .w). A general floor of that pattern
  (`-> A / max(B.wwww.x, 1.0)`) was applied and tested with a same-frame A/B replay
  (env-gated floor off vs on): the two were **pixel-identical**. The floor is a no-op
  when the .w scalar is healthy, and the Tower is bright (scalars high), so the
  dark-region over-amplification it fixes does not occur in the Tower. Reverted. The
  Tower per-channel divergence is in the BRIGHT regions -> a different mechanism
  (per-channel amplification / specular / bloom, NOT divide-by-small-scalar). The
  118 dumped shaders remain in `<cache>/shaderlog/d1-fragment-div/` for analysis.
- VERIFICATION BLOCKER (self-inflicted, 2026-06-25): an earlier disk-space cleanup
  (`find .d1/runlogs -name "*.png" -delete`) deleted the deterministic launch
  flow's reference images (`fixed-sidecar-title.png`, `fixed-sidecar-charselect.png`,
  `repeat-02be-after-first-fallback.png`, `rpcs3-tower-20260611-wcb/live.png`), so
  `select_titan_launch_tower_nogate.yml` and the `retry_plaza.sh` harness fail at the
  title gate. These references must be RE-CAPTURED (navigate title->charselect->orbit
  and snapshot the gate regions). Also note the cursor click needs RPCS3 frontmost
  (`tools/rpcs3ctl.py` refuses full-screen cursor capture), and in this session the
  charselect cursor would not track the remote-pad stick ("cursor did not reach
  target") - re-check pad/PINE state when restoring the flow.

- PIPELINE CORRECTION (2026-06-25, current model): the main Tower scene buffer
  `0xce8e0000` is **LDR** (rt0_fmt=0x8), written by **forward-rendered geometry**
  (dominant fp_hash `0x8d73de9243ee942a`, 651 small draws; plus the `0x1905f0dd`
  family). Each object's fragment shader writes its FINAL lit colour clamped to [0,1]
  (e.g. 8d73de92: `col0 = clamp16(fma(clamp16(tc0), _fetch_constant(2).x, TEX2D(0)))`,
  using the varyings tc0/tc1 - vertex-stage lighting Destiny packs into texcoords -
  as colour terms). So the Tower is NOT deferred-HDR + tonemap; the white blowout is
  the per-pixel/per-vertex LIGHTING reaching ~1 for the whole scene. The fragment
  HDR-tonemap/composite shaders (5c761, cdd35a, 8714...) are downstream and already
  examined - stop chasing them. Next: the VERTEX-stage lighting / shared lighting
  input, or the per-shader `_fetch_constant(2/3)` colour scales (check if they upload
  too large, mirror of the const-uploads-as-0 family). Verify candidates with the
  env-gated A/B replay.

These make the Tower Plaza recognizable, but they do not fix all corruption.

## Current Broken Symptoms

- The **orbit** ship at Set Destination is currently clean again in the latest
  live character-select-to-orbit runs, after Tower texture-cache experiments,
  SPU-DMA bypass, orbit div guards, fly-in tonemap floors, and the `5c761`
  Tower haze rewrite were all kept marker-gated/off by default and stale
  preview markers were cleared. Evidence:
  `.d1/runlogs/rpcs3-relaunch-20260627/orbit-v101-towerreuse-gated.png` and
  `.d1/runlogs/rpcs3-relaunch-20260627/dxt-noexpand-from-charselect-titan-orbit-flow/009-screenshot.png`.
  Treat the older `orbit-v198-type3-upstream-still-overlit.png` as stale
  pre-cleanup evidence unless the same over-lighting reproduces with no active
  `/tmp` or `/private/tmp` markers.
- **2026-06-29 ROOT-CAUSE REDIRECTION (most important): the corruption is BAKED
  INTO THE TEXTURE DATA, produced before the rendered frame — so no frame-level /
  RSX / shader / replay fix can work.** Proof chain:
  - `combine-discard` (discard 351353+19202b) changes nothing => the deferred
    combine is irrelevant; the character is 100% forward-rendered by producers.
  - `isolate-80c` (discard all other producers) => `80c` alone draws the whole
    divergent character; it is the primary material shader.
  - In isolation, `80c` is unchanged by forcing `col0=albedo`, albedo at LOD0, or
    disabling the env cube => the divergence is already in the **albedo texture
    sample**, not lighting/cube/mips.
  - The producers only READ these textures; nothing in the captured frame writes
    them; they are linear DXT, `swizzled=0`, natural pitch, identity remap, and
    guest bytes == uploaded VkImage. So the divergent texel data was written into
    local memory BEFORE this frame (asset decompression on load, or a prior-frame
    render-to-texture), and the capture has it baked in.
  - The divergent texel data therefore predates the frame. TWO open hypotheses
    remain, and the next step is to DISTINGUISH them with an authoritative GPU
    decode (fullscreen-sample a producer texture into an RGBA8 target and read it
    back) compared against a correct offline BC1 decode of the same guest bytes:
    - (A) The guest bytes are genuinely CORRUPT (mis-emulated asset decompression /
      a pre-frame RTT). Then a fix needs a LIVE run to trace what writes these
      addresses; the replay has it baked in and cannot fix the production step.
    - (B) The guest bytes are FAITHFUL but RPCS3 decodes/views them wrong (BC1
      hardware view, sRGB view selection, or a per-channel issue in the texture
      path). This is FRAME-LEVEL, the replay reproduces it, and it is testable +
      fixable on the replay. Evidence leaning here: identity remap + sRGB cannot
      turn gray->green, yet `0xc4613e80` GPU-samples green while a natural-pitch
      offline BC1 decode looks gray — but the offline decode is not yet trustworthy
      (noise bands => wrong layout), so this MUST be confirmed with an authoritative
      GPU decode before concluding.
  - Either way, every shader/combine/col1/normal/format/pitch experiment (prior 6
    weeks + this session) failed because the corruption is in the texture DATA/decode,
    upstream of all of them. Likely the same unified root as the Tower "per-channel
    divergence" family.

- **2026-06-29 CORRECTED MODEL for the character preview (supersedes the
  `col1`/RT1/normal-focused theory below).** A from-scratch deterministic-replay
  investigation (`preview-corrupt-frame.rrc.gz`, new material-texture + guest-byte
  dump behind `/tmp/d1-preview-dump-material-textures`) established:
  - The corruption is **per-channel divergence** (body RED, head BLUE, weapon
    GREEN) with **armor structure fully intact** and **bounded** to [0,1]
    (producers clamp+round_to_8bit). Not an HDR/NaN blowup.
  - The **inventory item icons render correctly** (proper white/gray armor), so
    the corruption is specific to the **lit 3D character pass**, not the assets.
  - **col1 / the normal G-buffer (`0xce1a8000`) is CORRECT** (grayish normal-like,
    bound by the combine as framebuffer_storage B8G8R8A8). The large body of prior
    `col1-*` zeroing/replacement work was operating on a buffer that was never the
    bug. Stop chasing col1.
  - **Fragment AND vertex constants upload faithfully** (raw==upload, no NaN);
    **vertex inputs are sane** (good pos/normal/tangent/UV); **DXT formats are
    standard** (BC1/BC3 + sRGB view, identity remap); **guest texture bytes are
    byte-identical to the uploaded VkImage** (no upload byte-corruption).
  - Negative on the replay (no visible change): `disable-env-cube`,
    `divsq-abs-floor`, `combine-divsq-abs-floor`, `basecolor` (note: `basecolor`
    samples slot N at tc3.xy, NOT the real albedo coord, so its "red body" is not
    reliable albedo evidence).
  - The visible character is the producer **forward-lit `col0` (material)** read by
    the combine; `col0` derives from Destiny's **per-vertex lighting packed into
    `tc0/tc1/tc2`** (octc0 shows the body's `tc0` is red/divergent) plus per-pixel
    combine lighting that adds the high-frequency **speckle**. So the divergence is
    in the **lit material / vertex-stage-lighting / combine** path, with all
    obvious inputs (constants, attrs, normal, cubemap) ruled out — prime remaining
    suspect is a **fragment/vertex program decompile of a specific op** or a shared
    lighting input feeding both the vertex and combine lighting. This is the SAME
    "per-channel divergence" family as the Tower/fly-in, now localized to the
    preview's lit pass. Evidence + tooling:
    `.d1/runlogs/rpcs3-graphics-20260629-albedo-probe/` and the 2026-06-29 entry in
    `progress_logs/2026-06-13-rpcs3-graphics.md`.

- (Superseded, kept for history) The **character preview** corruption was freshly verified under `v1.96-d1`:
  fresh-cache default rendering still shows the corrupt
  rainbow upper body/weapon and near-black lower body. The latest diagnostics
  rule out stale `v1.95` cache pollution, the preview stencil compare, and a
  simple bad tangent basis. Forcing preview material output to `tc0`, forcing a
  stable neutral TBN basis in the vertex shader, and forcing material output to
  sampled texture slot 4 all preserve the same corruption pattern. Later DXT
  sampler remap logging also ruled out DXT sign-expand/BX2: preview material
  DXT reads had `expand=0x0` and `sext=0x0`; only gamma remap bits appeared.
  The 2026-06-29 RSX capture/replay pass preserved the corrupt preview frame
  at `.d1/runlogs/rpcs3-graphics-20260629-preview-rsx-capture/preview-corrupt-frame.rrc.gz`
  and replayed it with draw/program diagnostics. That capture narrows the
  current boundary: material producers write the preview second MRT/RT1 at
  `0xce1a8000` as `CELL_GCM_SURFACE_A8R8G8B8`, then combine hashes
  `0x351353a9643eea21` and `0x19202bcfc337897d` sample the same address as
  `CELL_GCM_TEXTURE_A8R8G8B8 | LN` through `tex0`. The promoted feedback-alpha
  fix is present in the replayed combine GLSL, and fragment constants match
  raw uploads with no NaN/Inf. The 2026-06-29 RT1 cache replay forced the later
  `0xce1a8000` samples away from the atlas-gather path and back to direct
  surface views, but the corrupt replay frame did not change. Current best
  suspect is therefore the RT1 producer payload/input semantics, not orbit
  `5c761`, zcull, shader mode, DXT expand, simple RT1 swizzle,
  consumer-side RT1 sRGB decode, or the texture-cache atlas descriptor path.
  Live producer probes show `0x8a242dbe3783c038` controls much of the preview
  lower-body material, while `0x80c643d9bb2868c3` is load-bearing for the orbit
  ship and preview weapon. Zeroing them or replacing their final RT1 output with
  normal-only data changes the symptom but is not correct. Later 2026-06-29
  live probes narrowed the user-highlighted broad `col1-zero` clue: zeroing the
  secondary preview material hashes (`c0dab`, `ab8aa`, `745bed`, `e30b`,
  `c684`, `59ed`, `443`) without `8a` only made small localized
  helmet/chest/weapon changes while leaving the red/black body. Zeroing `8a`
  plus those secondary hashes, while leaving `80c` untouched, reproduced the
  mostly-white/reduced-rainbow broad-zero look and kept orbit coherent. That
  makes `8a` the main live body lever, `80c` mostly an orbit/weapon path, and
  the remaining fix likely upstream of `8a`'s RT1 output value generation rather
  than another whole-`col1` replacement.
- The **fly-in/travel** ship rainbow (after pressing Launch) is now FIXED (see
  Current Kept State - tonemap exposure-denominator floor). The black band below
  the ship was mostly legit dark space. Before/after:
  `captures/rpcs3/graphics/20260624-flyin-ship-tonemap-floor-FIXED/`.
- Tower Plaza heavy blue-gray fog is NOT fixed by default right now. The
  `5c761` white-point candidate remains useful evidence and can be re-enabled
  with `/tmp/d1-enable-5c761-fix`, but it must be draw-context-gated before it
  can be kept.
- Remaining (minor, separate): a localized specular sparkle on the Plaza floor
  and some centre bloom.
- Blind per-shader output zeroing has repeatedly failed to isolate the problem
  and often destroys load-bearing composite passes.

## Blocker: Plaza launch stability

Tower-Plaza shader changes cannot currently be visually verified because the
Tower world `baboon`/`porpoise`'s within ~1s of the Plaza rendering on almost
every run. The 2026-06-24 baseline run was the only one to hold the Tower for
minutes (RSX tower diag through `0:08:55`); it completed the launch flow with a
clean `status: ok`. Every later run had the marginal `select_titan_launch_tower`
step-32 "failure" (cursor at the LAUNCH similarity threshold, launch fired but
degraded) and baboon'd in seconds. Warm vs cold shader cache made no difference.
Fixing this clean-launch / activity-branch race is the prerequisite for Plaza
graphics iteration. `5c761` is confirmed to draw before the baboon, so the path
does reach Plaza; it just does not hold.

## Active Lead (haze root cause localized)

The Plaza haze is produced by `0x5c7612497184214a`, the fullscreen fog +
material/tonemap combine that writes FP16 `1024x624` to `0xceb60000`. On
2026-06-24 a blanket `_builtin_div` guard on this one shader was evaluated at a
live Plaza for the first time (verified frame
`captures/rpcs3/graphics/20260624-5c761-divguard-haze-removed-lighting-broke/5c761-blanket-divguard-plaza.png`):

- It **removes the haze** (Tower structures/buildings/trees become clearly
  visible instead of uniform blue-gray fog),
- but **breaks the colours into magenta/green/rainbow** (worst on the floor),
  because the same shader also does the material/tonemap combine.

So fog and lighting are intertwined inside `5c761` and a blanket div->0 guard is
not the fix. The lighting break is the luminance-normalize divide on the
`h2 / h1.wwww.x` line, where
`h1.w = max(dot(h2.xyz, _fetch_constant(20).xyz), _fetch_constant(22).xxxx)` -
a Reinhard-style `color / max(luma, whitepoint)`. The leading hypothesis is that
`_fetch_constant(22)` (the white-point floor) uploads as 0 in RPCS3 but is
nonzero on RSX, so the denominator is pervasively 0 and the unguarded
Inf/NaN is what RSX-correct lighting relies on. The other `5c761` divides are
bounded or only Inf at the horizon, so `743` is the pervasive blowup.

Quarantined candidate: add `5c761` to `d1_should_guard_screen_space_div`
(bounds its fog divides) AND floor the tonemap white-point by rewriting the
generated GLSL `max(h1.xxxx, _fetch_constant(22).xxxx)` to
`max(h1.xxxx, max(_fetch_constant(22).xxxx, vec4(1.0)))`. This bounds the
`h2 / max(luma, const22)` tonemap divide without zeroing it. It should be
tested only with `/tmp/d1-enable-5c761-fix` present until the draw context is
identified, because hash-only application regresses orbit/preview. If a
verified Plaza later shows rainbow, decode/adjust `const22`. An alternative
`except-743` variant (guard fog divides, keep the `743` divide raw) is
documented in the 2026-06-24 progress-log entries.

## Next Useful Work

1. For preview, continue from the RT1 producer boundary. Inspect the material
   input path feeding `8a`'s `h1`/`h4` RT1 payload, especially its texture
   samples and `tc0`/`tc1`/`tc2`/`tc3`/`tc4` varyings. The `8a`/`80c` final
   scalar-zero probes were valid negatives, so do not spend more time on those
   final scalar broadcasts unless new evidence appears.
2. Keep `80c` separate from body-material experiments. It is load-bearing for
   the orbit ship and preview weapon; zeroing `8a` plus secondary producers can
   reproduce the broad-zero clue without touching `80c`.
3. If isolating torso/head RT1 producers, treat
   `0xc6844a94740c7ba2`, `0x59ed974c41930df4`, `0x443c8376f8042f11`,
   `0xc0dab97dcc7aba96`, `0xab8aa172cfe8f9f`, `0xe30b695825af0574`, and
   `0x745bedbc41bfc678` as smaller secondary contributors, not the root body
   producer. The broad `/tmp/d1-preview-all-solid-red` marker is too invasive:
   it turns the whole game frame red and hides the menu/orbit state.
4. Inspect preview vertex constants/varyings per mesh draw, especially the
   paths feeding `tc0`/`tc3`, because direct `tc0`/`tc3` output preserved the
   same upper/lower body split.
5. If orbit over-lighting returns, first audit exact active marker files under
   `/tmp` and `/private/tmp`, then re-test the latest clean orbit path before
   changing renderer code.
6. Fix Plaza launch stability (see Blocker) so a clean control holds the Tower
   for >30s. Until then, Tower-Plaza shader changes cannot be visually judged.
7. Decode `5c761` `_fetch_constant(22)` / `_fetch_constant(20)` from the live
   fragment constant buffer or `.fp`, and identify the Tower-only draw context
   that distinguishes it from orbit/preview use before re-enabling the fix by
   default.
7. Once Plaza is stable, evaluate the ready `except-743` candidate.
8. Independently (no Plaza needed), identify and guard the fly-in fullscreen
   atmosphere/ship shaders behind the travel black-band/rainbow; the orbit
   `21f3`/`a8c159` guard does not cover them.

The detailed evidence is in the 2026-06-24 addenda of
`progress_logs/2026-06-13-rpcs3-graphics.md`.

## 2026-08-21 macOS attachment-feedback root cause and RPCS3 fallback

Native MoltenVK tracing at the Tower reproduced 46,570 Vulkan attachment
feedback barriers and 45,233 following Metal render encoders. Every barrier
arrived after the prior Metal encoder had ended. The transitioned image's
`MTLTexture` pointer then reappeared as a color or depth/stencil attachment in
the next encoder while also remaining a sampled texture (`usage=0x15`, private
storage, load action `Load`). The existing experimental MoltenVK patch therefore
could not solve this with an in-encoder memory barrier or encoder restart: the
illegal same-texture sample/render relationship was already established by
RPCS3 before the next encoder began.

The retained RPCS3 fix routes macOS Vulkan cyclic framebuffer samples through
the existing duplicate-image path instead:

- `rpcs3/Emu/RSX/Common/texture_cache_helpers.h`: make
  `force_strict_fbo_sampling()` true for Apple Vulkan, without enabling global
  Strict Rendering Mode.
- `rpcs3/Emu/RSX/Common/texture_cache.h`: do not convert a bound, edge-clamped
  merged framebuffer copy back into a direct clipped view on Apple Vulkan.
  This was the second path that bypassed the first helper and still called
  `insert_texture_barrier()`.

The focused diff is 21 insertions and one replacement across those two files;
`git diff --check` passes and the incremental RPCS3 build succeeds. The rebuilt
binary SHA-256 is
`d4fafdd42edc39cbdf0f1b9ab5fdcb81b3f6ade1f87e5331ce79918cdd1e9514`.
`Strict Rendering Mode` remains `false`.

A global Strict Rendering Mode control was rejected: it removed the first
rainbow fly-in symptom but entered a high-CPU texture-cache mismatch loop. The
focused fallback instead produced repeated native fly-in frames with a fully
formed ship, Earth, lighting, and post-processing at and beyond the old
rainbow/static failure point. Evidence is under
`.d1/runlogs/macos-tower-rootfix-20260821-copy-fallback-v2/`.

Full Plaza acceptance is still blocked by the existing activity-session issue.
Both the long-running server and a freshly restarted preserved server completed
the clean fly-in, then returned `baboon` (one intervening retry returned
`weasel`) before Plaza spawn. RPCS3 remained running. Treat the fly-in feedback
corruption as fixed by the copy fallback, but do not claim Plaza lighting fixed
until the server path can hold the world long enough for a native Plaza frame.

Temporary MoltenVK tracing was removed and the custom dylib rebuilt. Its
post-restore SHA-256 is
`5a31d0ac375eecad613488160fb755ca3832b52dcbb016559b5c450410f153ac`.
RPCS3 and the preserved server were stopped, and the headless marker was moved
to `/tmp/d1-rpcs3-headless-vulkan-v2.disabled-20260821-copy-fallback`.
