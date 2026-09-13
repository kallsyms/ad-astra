# 2026-09-13: character preview darkness investigation

Continuing after the atlas readback correction. Both September 13 Linux and
Mac previews are dark, so neither is a reliable absolute-lighting reference.
The older July NVIDIA image labelled CORRECT is brighter but visibly has atlas
corruption too. Treat that label as historical, not hardware ground truth.

Working directory: `.d1/runlogs/preview-darkness-20260913/`. Mac remains headless.
Same local-server game ELF, provenance:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
The prior atlas and normalized-depth fixes remain installed.

Re-enabled only the previous opt-in dump selection/rearm instrumentation in
VKDraw.cpp; saved pre-task bytes for cleanup. Building a diagnostic binary to
compare corrected material, light accumulation, and final composition stages.
No new fix established yet.

## Stencil causality and physical PS3 comparison

Pixel history at character pixel (500,180): light event 850 computes RGB
(0.25550, 0.38228, 0.54828), but stencil rejects it. Stencil stays 0x24;
bit 0x10 should have been inverted by volume event 830. Events 819/830/869
share a fragment SPIR-V main consisting solely of OpKill. Replacing this one
instruction with OpReturn in RenderDoc restores illumination at final event
2055 without disabling stencil testing. Small evidence is tracked in
`captures/rpcs3/analysis/20260913-preview-darkness/`.

The invalid shader comes from local fragment-program offset zero (register
0x1), whose bytes are ordinary float-like data and fail the experimental CFG
annotation pass (invalid R61). The fallback in FragmentProgramDecompiler.cpp
unconditionally emits discard, including with shader-control USES_KIL clear.

Created asset-free `tools/rsx_stencil_repro/` and ran the version-4 SELF via
webMAN on the physical PS3. All seven cases completed and returned to XMB.
KIL disabled: both color and stencil writes occur even with a discard shader.
KIL enabled: both are suppressed. A color-disabled draw with shader offset
zero also produces all 8192 expected stencil pixels. On Linux RPCS3 with
synchronous compilation, controls match; cases 2 and 5 wrongly discard with
KIL disabled. Patch `patches/rpcs3/rsx-honor-fragment-kill-control.diff` gates
actual KIL instructions on the control bit; emulator validation is in progress.

Version 1 lacked direct first-pass color readback. Version 2 forced FP16 outputs
for compiled FP32 shaders, so its first-pass colors were not meaningful.
Version 3 corrected this, but initial synchronization/depth setup caused an
extra emulator mismatch. Version 4 uses depth ALWAYS and completion after the
initial clear; its normal control cases agree on hardware and emulator.

A preexisting opt-in FP0-to-NOP probe was tested on Mac. It reaches all three
stencil draws (alpha off, no color writes, control 0x03000000). A draw-120 dump
confirms a valid empty fs_main, yet the preview stays dark. This probe alone
is not a verified fix. Next comparison is the exact invalid-fallback return
replacement used in RenderDoc, with a separate shader cache version.

## Hardware follow-up and second Mac depth path

The restarted PS3 completed versions 6 and 7 with only valid shaders. Version 5
had enabled depth writes in the null-program variant and hung the console;
that case was removed. Version 7 warms the valid pipeline before measuring.
The checked-in `tools/rsx_stencil_repro/` is version 7. Hardware and Linux with
`rsx-honor-fragment-kill-control.diff` match byte-for-byte for all six cases,
including first-pass colors. This proves KIL is ignored with USES_KIL clear,
not merely that stencil occurs early. Original Linux fails three measurements.
The PS3 PKGLAUNCH launch.txt was restored after testing.

An invalid-program fallback `return` diagnostic restores the live Linux
preview lighting. Mac stencil dumps then show the same correct bit-0x10
transitions, but light accumulation remains ambient grey. Mac lighting
shaders directly sample D24F as packed color; the earlier Tower fix only
covered image-to-buffer readback. Native depth at the sample pixel is about
0.01623969 on Mac versus 1.686e32 on Linux. The recorded guest scale is about
1.03846e34. A candidate restores that range before shader-side D24F packing,
passing source metadata through unused 2D sampler Z scale/bias fields.
Deferred image copies require obtaining the source render target through
external_subresource_desc.external_handle, not just image_handle. This
candidate still leaves a dark preview, so it is not yet a complete fix.

A generic no-output fragment-program path is also under test: with color
writes, depth export, KIL, alpha test/coverage and texture alpha kill all off,
bind an empty program and retain fixed-function depth/stencil effects. The
Linux synthetic version-7 test still passes with this path; live validation
is pending. Temporary return/trace/dump probes must be removed before final
handoff. Working evidence remains in the run directory named above.

## Live no-output validation and Mac shader probes

Fresh Linux inventory with the no-output program implementation, no invalid
fallback return environment variable, has properly lit armor. Saved
linux-nooutputs-preview.png alongside the hardware results. Both shared
patches passed apply-check against clean HEAD files in an external temporary
directory. The existing interpreter already gates WITH_KIL from shader ctrl.

A Mac shadow-reference transform trial made no change: the shadow texture
in this pass has no relevant D24F normalization metadata. Removed that trial.
Added a temporary light shader probe controlled by the unused Z bias of 2D
sampler slot 0, sourced from /tmp/d1-preview-light-stage. Eight stages expose
constant color, packed depth, reconstructed depth/position, normal, shadow,
attenuation, and pre-attenuation light. The constant reaches the framebuffer;
shadow returns 1, attenuation returns 0. Position is near camera origin.
Native bound depth at (500,180) is still 0.01623436, while reconstructed depth
is near 0.998. Additional raw-sample/texel/dimension stages are building.
A direct CPU dump of the sampled depth texture stalls, as in earlier probes;
use shader-based observation instead. Temporary VKFragmentProgram.cpp,
VKDraw.cpp, and VKGSRender.cpp probes need cleanup before final handoff.

Raw shader probes confirm the sampled texture differs from bound native
geometry depth. Raw texture and texelFetch probes return roughly 0.91 after
subtracting ambient light, while the bound attachment is about 0.0162.
Texture dimensions are 1024x624 and the GPU sees log2(depth scale)=113.
A native depth view readback stalls, so do not use it as a successful dump.
A RenderDoc DebugPixel attempt produced invalid/NaN register values despite
valid replayed color output; those debugger values are not ground truth.

Testing an explicit depth attachment write -> transfer read barrier for
GENERAL-layout source copies, gated by /tmp/d1-preview-depth-copy-barrier.
Also logging the sampled source render-target identity versus bound depth.
New probe-only file touched: VKTextureCache.cpp, saved exact pre-change bytes.
A conditional LLDB breakpoint collided with RPCS3's SIGBUS handling and
terminated the emulator; prefer source logging/marker probes for this step.

## Root cause confirmed: copied image described as source format

Source identity at light draw124: source and bound depth are the same pointer,
base cf400000, operation2, rectangle0,0,1024,624, deferred gcm_format0x90.
The source is D24F; 0x90 is integer D24. The typeless copy's ~0.91 sampled
value is the normalized integer representation of the packed guest D24F bits,
not stale depth. The barrier trial made no change and was removed.

`process_framebuffer_resource_fast` used source format_class whenever
force_convert was false, even when framebuffer feedback required a copy
allocated using attr2.gcm_format. Changed copied descriptors to classify the
allocated destination format. Direct-view descriptors keep source format.
Mac takes the feedback-copy path; the observed Linux frame uses a direct view.

This one-line metadata correction plus the shared stencil fix restores the
Mac preview. Same-process A/B/A changed only the copied descriptor's type:
fixed-a lit, old-b dark, fixed-c lit. Eight seconds between toggles, no movement.
Saved all three images and provenance under
captures/rpcs3/analysis/20260913-preview-darkness/. The previous shader-side
depth reconstruction candidate and all new shader/copy/dump probes were
restored to exact pre-task bytes. Final code retains only the three fixes and
a new shader-cache suffix. Final clean rebuild/fresh-run check is in progress.

## Final verification

The clean custom Mac build completed successfully. Fresh headless Titan
inventory is correctly lit, as is the rotated view and the returned view after
30 additional seconds idle. PINE reported running. Saved initial/rotated/stable
native screenshots and the final binary hash in the durable evidence directory.
All three patches apply sequentially to clean upstream files. The existing
version-7 verifier passes copied hardware and corrected Linux result files.
No Go/server code changed in this task. The final source contains the three
fixes plus the shader-cache suffix; the eight experimental shader/copy/dump
files were restored byte-for-byte from their pre-task backups. Removed the
Linux temporary invalid-return probe and restored its original configuration.

Cleanup: stopped the owned Mac emulator and both owned v2 servers (27802,
27845); Linux emulator was already stopped. Stopped the owned Linux build
container, restored Linux config, and disabled the headless marker. Removed
duplicate /tmp shader-probe buffers; retained working evidence in the run
directory and the small durable evidence set.
