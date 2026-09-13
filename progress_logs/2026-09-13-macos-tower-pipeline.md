# 2026-09-13: headless Mac Tower pipeline investigation (in progress)

Task: reproduce the Mac Tower fog, compare the native Linux Vulkan rendering
stages, and correct the underlying emulation/MoltenVK behavior.

## Setup and evidence caveats

- Working state: `.d1/runlogs/macos-tower-20260913/` (ignored, provisional).
- Mac Apple M2, custom RPCS3, native offscreen/headless Vulkan screenshot path;
  no desktop login. Existing source has extensive prior diagnostics. Preserved
  its full diff and the old September 1 executable before testing.
- Added missing lo0 aliases 127.0.0.2 and 127.0.0.3 needed for local STUN;
  127.0.0.4 separates the Linux reference server's UDP listener.
- Both the current v2 build and the prior September 10 server reach activity
  setup on Mac, but the old Mac executable ultimately returns Baboon before
  Tower spawn. This is not yet a reproduction of the reported in-world fog.
- The current v2 server on the LAN address successfully loads the live Tower
  on a7950x in d1-bubble-20260910b, using its existing custom Vulkan build.
- An old Tower RSX capture and a fresh capture from the good Linux live game
  both produce invalid fragment programs/black or rainbow frames in RSX replay
  on Linux itself. Do not use those replays as the native GPU reference.
- RenderDoc capture frame 4510 was still in transit. Frame 7618 was captured
  after visually confirming the live Tower and contains 3,629 actions. Its
  intermediate render-target screenshots are under linux-tower-draws locally.
- Applied the already hardware-verified render-target read timestamp hunk to
  the Mac source and rebuilt. This build also compiles prior agents' pending
  changes; comparing it with the September 1 binary does NOT isolate that hunk.
  No new Mac-specific fix has been established yet.

Client binary provenance: the local EBOOT.1.24.signon8443.signedmanifest.elf,
manifest `progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.

## Live Mac repro obtained

The freshly rebuilt emulator, still with the September 10 server and local
loopback configuration, reached Tower spawn (camera mode 0, position
[0.09643185,-44.82763672,0.41579264]). White blocks cover much of the screen and
blue-grey haze obscures the plaza. Native screenshot saved as
mac-tower-before.png in the provisional run. The prior loading failures do not
prevent this build from reaching the repro.

Native LLDB attachment works without desktop access. Diagnostic getenv flags
can be changed via host setenv() while paused, then detach, without restarting
the game. This is useful only for flags checked dynamically. The first texture
dump accidentally matched a reused guest shader address in a different pass;
its empty manifest is not evidence of missing texture bindings. Require the
render-target address as well as shader address when matching captures.

Skipping the unsupported depth-bounds draws makes the image worse. It is not a
fix. Restored the default afterward. Native float color readback already shows
an incorrect scene before final presentation. Added local diagnostic rearming
when GPU dump destination paths change, to allow several stage captures in one
session; this is instrumentation, not the graphics fix.

## Candidate: framebuffer DMA omitted depth-range reconstruction

`VKRenderTargets.h::write_surface_into` already forwards a depth transform to
`copy_image_to_buffer`. In contrast, `cached_texture_section::dma_transfer`
constructs options containing only the byte-swap flag. This is the active
framebuffer CPU-readback path (`VKTextureCache.h::copy_texture`), and its trace
shows normalized float depth packed without reconstruction. The source surface
metadata meanwhile records transform=true and clip=[0,1.03846e34].

Added propagation of that metadata in framebuffer DMA, including when the
transfer source is a scaled helper image. Diagnostic env
D1_RPCS3_DISABLE_DMA_DEPTH_REMAP allows in-session A/B. Built successfully;
live verification is pending. The helper's transform machinery is prior work,
not newly authored here.

LLDB note: one detach left the emulator stopped (process state T). SIGCONT
restored PINE and progression. Check process state after debugger detachment,
and avoid injecting during controller sequences.

The live pre-fix guest linear-depth buffer at 0x341bf000 was read via LLDB
(host guest base 0xd00000000) for 1024*624*4 bytes, big-endian float32.
Its quantiles [min,p10,median,p90,max] are
[56005.015625,56005.015625,56005.015625,56005.140625,56005.640625], with only
three distinct values. Linux's corresponding lighting input has quantiles
[1.9995923,4.5777607,11.3045692,79.7129211,56005.015625].
This confirms the depth reconstruction divergence, rather than inferring it
from the white final image. The Mac source surface contains varied normalized
depths, so the geometry depth buffer is not uniformly empty.

## DMA-only candidate insufficient

The candidate built and loaded the Tower but left the far-plane-only lighting
input and fog unchanged. Full nine-texture lighting snapshot now captured with
texture mask 0x1ff, avoiding unstable guest shader addresses. Its slot 2 GPU
R32F data remains [56005.015625..56005.140625]. `copy_image_typeless` and the
blit-to-buffer path also call `copy_image_to_buffer` with default options.
The next candidate recovers source render-target metadata in the common
readback helper, covering those callers. Do not describe the DMA-only hunk as
a verified fix.

Host LLDB breakpoint warning: ordinary RPCS3 page-protection faults interrupt
batch `continue` unless EXC_BAD_ACCESS and SIGBUS/SIGSEGV are all handled.
A breakpoint attempt ended the emulator; use brief attach/read/detach for
snapshots, and configure exception handling before live breakpoint probes.

## Verified source-image correction

Recovering the D24F depth transform from a source `render_target` inside
`vk::copy_image_to_buffer` fixes the Tower fog. This covers typeless image
copies and blits whose destination section is DMA context. The existing local
compute gather restores guest depth before D24F packing once it receives the
missing options. No game-specific shader replacement is needed.

The corrected Mac lighting distance input has quantiles
[1.93904543,4.97863960,10.9297218,79.0683899,56005.015625] and 103,759 distinct
values, comparable to Linux's separate Tower frame. The strongest causal test
used one live Mac session at the unchanged spawn position: disable only the new
source hook, observe far-only distances and white fog; re-enable it, observe
plausible distances and the visible plaza. Pixel (512,550) changes from about
56005 to 5.442. The screenshots and PINE samples are preserved in
`captures/rpcs3/analysis/20260913-macos-depth-readback/`.

Intrusive GPU-dump sessions crashed during investigation; their precise crash
cause was not established. A subsequent session without GPU dump flags stayed
running over ten minutes, including 65 seconds of Tower screenshot checkpoints,
a camera turn, the off/on check, and opening the character menu. Character
preview still has localized colored chest speckling. This is a verified Tower
depth/fog fix, not evidence that every remaining Mac material issue is solved.

Removed the unsuccessful framebuffer-DMA candidate, source-hook disable gate,
and the new dump rearming/texture-mask instrumentation. `VKDraw.cpp` and
`VKTextureCache.cpp` match their pre-probe snapshots exactly; unrelated older
custom-source work remains. The final rebuild completed, and a second build
returned exit 0 with `ninja: no work to do`.

Durable patches:

- `patches/rpcs3/macos-depth-readback-source-hook.diff`: isolated new hook
  against the pre-task custom source, requiring its existing depth plumbing.
- `patches/rpcs3/macos-normalized-depth-readback.diff`: consolidated hook plus
  prior inverse-viewport, render-target metadata, and compute packing support,
  apply-checked against clean files from
  `8c36f4a682cb985e93f5d4c8dbc7862625c7a4dd`. Runtime verification used the
  custom tree; this consolidated patch was not separately built on a clean tree.

Current explanation and stage comparison:
`notes/rpcs3-macos-depth-readback.md`. Raw large GPU captures remain ignored;
the durable evidence directory contains numerical summaries and hashes.

## Final clean-build run and shutdown

The rebuilt binary (PID 23152) booted headlessly using only the established
headless screenshot and legacy-recompiler environment settings, with no GPU
dump or source-hook disable flag. The deterministic title/character/orbit flow
loaded Tower spawn. Screenshots at 5, 30, and 65 seconds remained clear, and
PINE distance samples reproduced the corrected values. The settled screenshot
and samples are durable `mac-final.png` and `depth-final.json` in the evidence
directory. This final fresh-process test confirms the cleaned code path.

Stopped the tracked Mac emulator and the two task-owned server PIDs 21406 and
21228. Both Linux test containers have no non-zombie RPCS3 process; existing
container state was preserved. Disabled the task headless marker by renaming it
to `/tmp/d1-rpcs3-headless-vulkan-v2.disabled-20260913-depth-readback`. Existing
network config was unchanged; the added loopback aliases remain available.
No unrelated repository or custom-emulator changes were reverted.
