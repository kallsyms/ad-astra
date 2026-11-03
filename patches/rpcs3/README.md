# RPCS3 Patches

This directory stores repo-tracked patch files for the ignored custom RPCS3
source tree under `.d1/rpcs3-src`.

`rpcn34-network-api-backport.patch` backports the official RPCN trophy,
request/reply safety and TSS networking/API changes to the preserved custom
8c36 source lineage. It includes the actual native APIs and wire commands;
the historical protocol-constant-only override is replaced by the upstream
implementation chain. Unrelated Qt trophy-management/overlay UI is excluded.
It changes eleven networking/module files and preserves custom PINE, GDB,
remote pad and graphics source. Apply it to the exact qualified source in
[the October26 receipt](../../progress_logs/2026-10-26-visual-semantics/infrastructure/rpcn34/source-change-receipt.json),
not an arbitrary RPCS3 revision. The isolated Linux build passes; native RPCN
authentication and canary qualification are tracked in the same task directory.

Apply patches from the RPCS3 source root:

```sh
cd .d1/rpcs3-src
git apply ../../patches/rpcs3/d1-remote-pad-control.patch
```

`d1-remote-pad-control.patch` adds the D1 PINE remote-pad opcodes and pad-thread
overlay used by `tools/rpcs3ctl.py pad ...` and `tools/rpcs3ctl.py cursor ...`.

`macos-normalized-depth-readback.diff` preserves the Mac Tower fog correction
and its prior local depth-normalization prerequisites. It restores source
render-target depth scale/bias before D24F packing in the shared image readback
path, including typeless transfers. It applies to clean RPCS3 commit
`8c36f4a682cb985e93f5d4c8dbc7862625c7a4dd` (apply-check passed); equivalent code
was built and verified headlessly in the existing custom Mac tree. That tree
already contains these changes, so do not reapply the consolidated patch there.
This is independent of the read-timestamp fix below. See
[`notes/rpcs3-macos-depth-readback.md`](../../notes/rpcs3-macos-depth-readback.md)
for same-process off/on evidence and validation scope.

`macos-depth-readback-source-hook.diff` is only the new common-path hook,
relative to the pre-task custom source. It requires the existing depth metadata
and compute-transform plumbing. Use it to inspect the isolated change, or the
consolidated patch above to obtain that plumbing too; they are alternatives,
not consecutive patches.

`vulkan-preserve-render-target-read-timestamps.diff` is the minimal upstream
candidate after hunk isolation: Vulkan timestamp preservation alone fixes the
Steppes band with both async and legacy compilation and passes the standalone
alias test. The shared gather hunk is unnecessary for that reference scene.
See `tools/rsx_alias_repro/README.md` and
`progress_logs/2026-09-13-rpcs3-hunk-isolation-and-repro.md`.
The earlier two-file patch below is retained as tested deployment/history.

`rsx-preserve-render-target-read-timestamps.patch` keeps CPU-backed render-target
reads from receiving fresh GPU-write timestamps, and excludes CPU-only aliases
from shader-source gathers. This prevents stale LUT data overwriting Destiny's
Steppes screen-effect mask. It targets the preserved Linux `8c36f4a68` tree;
local Mac diagnostic edits can require manual context adjustment. The timestamp
fix also removes the indoor lighting flashes with `Shader Mode: Async Recompiler
(multi-threaded)`: the rollback control had 87/2,246 bright frames versus
0/2,243 with the fix. Retain RCB/WCB and leave strict modes off. See
`notes/rpcs3-scene-artifacts.md` and
`progress_logs/2026-09-12-rpcs3-async-flashing.md` for validation.

`d1-rsx-invalid-fragment-shader-tolerance.patch` relaxes a few RSX fragment
program hard aborts that Destiny can hit while loading Tower content in the D1
private-server replay environment. It lets invalid/unimplemented fragment
program paths fail soft instead of pausing RPCS3.

`d1-fragment-cfg-validation.patch` is an additional validation change for the
preserved Linux Tower shader-recovery build. It rejects malformed fragment
control-flow targets before dependency analysis and routes invalid graphs or
unbalanced generated scopes through the existing discard-shader fallback. It
also changes the Vulkan shader-cache version. Apply after the earlier tolerance
changes; the decompiler hunk targets the later recovery variant described in
`progress_logs/2026-09-10-bubble-driving.md`. Use `git apply
--ignore-space-change` for the mixed line endings. It passed the local apply
check and a Linux build, and rejected the observed bad shaders while rendering
Plaza traversal. The trial later lost SSH access to its host before crossing a
bubble; full gameplay stability is not established.

`d1-headless-vulkan-offscreen.patch` adds the marker-gated macOS offscreen
Vulkan surface used when no desktop/window server is available. With exact
marker `/tmp/d1-rpcs3-headless-vulkan-v2`, headless mode keeps Vulkan, creates a
`VK_EXT_headless_surface`, supplies the minimal frame/video callbacks, and lets
`tools/rpcs3ctl.py screenshot --native` save the current render to
`D1_RPCS3_HEADLESS_SCREENSHOT`. Leave the marker absent for the normal RPCS3
headless and GUI paths. Upstream `swapchain_macos.hpp` uses CRLF endings, so
apply this patch with `git apply --ignore-space-change` if a default apply
reports an end-of-line-only context mismatch.

`d1-simulated-psn-ticket.patch` makes RPCS3's Simulated PSN mode usable by the
Destiny SignOn path without an RPCN session. Friend/block queries return empty
state, and ticket requests receive a parser-valid synthetic 180-byte NP ticket.
It changes only `psn_fake`; RPCN and disconnected behavior retain their normal
paths.

`rsx-fragment-patch-manager.patch` adds a generic `RSX-FP-<ucode hash>` Patch
Manager target. It applies enabled entries to an owned fragment-program copy
before translation and reserves 64 bytes so a patch can append RSX
instructions. It contains no Destiny hashes or game-specific constants.

`destiny-preview-rainbow.yml` uses that target for the 18 known Destiny
orbit/character-preview material programs. Each entry clears the original END
bit and appends terminal `MOV H4.w, 1.0` and `MOV R2.w, 1.0` instructions,
covering both half and 32-bit color exports. This replaces the old in-source
Vulkan shader rewrite. Install the YAML as a local Patch Manager file and
enable `Fix character preview rainbowing` for `NPUB31202` 01.24.
This is a historical workaround. The September 13 Tower depth and preview
atlas corrections are validated with it disabled; see
`notes/rpcs3-preview-atlas-readback.md` before enabling it on the current build.

`d1-fragment-invalid-opcode-rejection.patch` applies **after**
`d1-fragment-cfg-validation.patch`. It rejects illegal raw fragment opcodes
(including internal-only IR operations), invalid consumed source-register types,
and truncated NOP literals before CFG annotation/decompilation. It uses shader
cache suffix `v1.95-d1-cfg-validation-2`. The Linux build and sequential patch
application check pass; reduction of live memory growth is still under test.

`d1-fragment-invalid-cache-rejection.patch` follows both fragment-validation
patches above. On a fragment cache miss, it validates the bytecode before
cloning or compiling it; invalid programs return an empty pipeline and skip
the draw. This avoids retaining a separate discard-shader/pipeline variant for
every malformed byte sequence. Shader-cache suffix is
`v1.95-d1-cfg-validation-3`. Live memory behavior remains under test.

`d1-no-gui-log-queue.patch` prevents the GUI log listener from retaining
messages when `Emu.HasGui()` is false. In `--no-gui`/headless runs no log frame
exists to drain that queue; file logging uses a separate listener and remains
active. This patch is independent of the fragment guards. The Linux build
passes; the memory-growth comparison is pending.

`d1-pine-close-disconnected-client.patch` closes the previous accepted PINE
client socket before accepting its replacement, and initializes POSIX socket
members to the invalid sentinel. Repeated ordinary control queries previously
retained disconnected sockets; a long headless driving run reached the
4,096-descriptor limit and then failed while creating a Vulkan fence.
The patch is independent of the graphics guards. The Linux build passed. Five ordinary metadata queries each returned to
one open PINE socket (the listener), with no retained clients. Evidence:
`captures/rpcs3/analysis/20260910-pine-client-close-check.json`. See the
September 10 driving log for the build provenance.

`d1-null-bound-surface-fallback.patch` checks that a bound framebuffer address
still resolves to a render target before checking its dimensions. A missing
surface now falls through to the existing regular texture lookup. A live
native crash resolved to `check_framebuffer_resource` reading offset 0x1c2
from a null target. The Linux build passed; live validation is in progress.

`d1-eager-descriptor-updates-probe.patch` is an opt-in host-renderer diagnostic.
Launch with `D1_RPCS3_EAGER_DESCRIPTOR_UPDATES=1` to use the existing descriptor
flush-at-bind path instead of deferring supported writes until queue submission.
The default is unchanged. A native NVIDIA crash was localized to deferred
`vkUpdateDescriptorSets`; the specific invalid resource is not yet identified.
The Linux build passed. This probe is not a claimed general lifetime fix.

`vulkan-preserve-pitched-readback-rows.diff` fixes Vulkan cached texture readback
cropping every row at the first confirmed byte's X coordinate. It reads whole
intersected rows into DMA while retaining the original confirmed guest writeback
range. This preserves earlier atlas writes to the left on subsequent rows.
Apply from RPCS3 root; the clean patch targets upstream
`8c36f4a682cb985e93f5d4c8dbc7862625c7a4dd` and is independent of the Mac
depth-readback patches. The original Mac and Linux lose 12,288 synthetic atlas
pixels; the corrected Mac passes all 131,072. Repro and independent verifier:
`tools/rsx_blit_pitch_repro/`. Details: `notes/rpcs3-preview-atlas-readback.md`.

### Character-preview lighting (September 13)

Three small patches target upstream
`8c36f4a682cb985e93f5d4c8dbc7862625c7a4dd`:

- `rsx-honor-fragment-kill-control.diff`: gate legacy shader KIL on shader-control
  USES_KIL. Version-7 `tools/rsx_stencil_repro/` results match physical PS3
  byte-for-byte with this correction; the interpreter already gates KIL.
- `rsx-depth-stencil-no-fragment-outputs.diff`: use an empty fragment program
  when it cannot affect color, depth export, or fragment rejection. This
  preserves Destiny's stencil-only light volumes instead of using the invalid
  program's discard fallback. Verified in live Linux inventory.
- `rsx-describe-copied-depth-format.diff`: describe a deferred image using its
  allocated destination format. Mac's floating-depth to integer-depth feedback
  copy was incorrectly described as floating depth. Same-session A/B/A restores
  and removes the preview darkness by changing only this metadata.

Apply from the RPCS3 root. Use `git apply --ignore-whitespace` for CRLF baseline
files. All three pass clean-HEAD apply checks. Regenerate cached shaders after
changing the decoder; this workspace uses cache suffix
`v1.95-preview-copy-format`. Live custom builds also retain the prior atlas and
normalized-depth readback corrections. Details and evidence:
`notes/rpcs3-preview-lighting.md` and
`captures/rpcs3/analysis/20260913-preview-darkness/`.

## Public RPCN on the preserved Linux build

`d1-public-rpcn32.patch` updates the preserved `8c36f4a68` client's protocol
version gate from 30 to 32. Public RPCN rejects the old version at handshake,
causing Destiny's `buffalo` before SignOn. The custom Mac tree already has this
change. Keep the original Linux binary for protocol-30 local RPCN research.

The upstream version bumps add optional trophy synchronization/deletion commands
([30→31](https://github.com/RPCS3/rpcs3/commit/cb175278b6),
[31→32](https://github.com/RPCS3/rpcs3/commit/42e9eda2c5)); they do not change the
login/ticket framing used here. This narrow compatibility patch does **not**
backport trophy features or bypass RPCN/Destiny authentication. Validation scope
and deployment trial: `progress_logs/2026-09-15-public-sandbox-login.md`.


`d1-surface-split-dependency-cycle.patch` materializes pending source contents
before surface splitting and intersection inheritance. The Guardian intro's
Divide scene exposed mutually dependent cached surfaces that recursively
overflowed the RSX thread's 64 MiB stack. Resolving only the split parent did
not prevent the cycle in trial K; the revised candidate also covers the
intersection and whole-surface inheritance paths. It preserves prior contents
rather than dropping a dependency. The custom Linux build passes; live
validation is still pending. Diagnostic stack and object
records: `captures/rpcs3/analysis/20260916-guardian-full/renderer-dependency-cycle.txt`.

## Partial typeless color inheritance

`vulkan-preserve-partial-typeless-rows.patch` targets the retained custom Linux
source closure reconstructed from upstream `8c36f4a6` and preserved D1 overlays.
A positive one-pixel BGRA8 row became zero RGBA16F texels after scaling0.5.
The patch retains the original byte interval and row count, reads complete edge
texels, merges only that interval in guest byte order, and restores native
destination representation. It applies only to unscaled single-sample color
inheritance; normal aligned transfers keep their existing path.

The exact Vulkan byte/endian/coverage regressions pass on llvmpipe, including
both half-texel offsets and preserved neighboring bytes. Extracted production
descriptor methods pass original one/two-byte geometry and lazy-transfer checks;
old controls fail semantically. See
[`the candidate evidence`](../../captures/rpcs3/analysis/20261012-wakening-typeless-row-fix-final5/receipt.json).
The exact custom child `8205060c` compiles successfully; its source/compiler/cache
pins are retained in the [build receipt](../../captures/rpcs3/analysis/20261012-wakening-typeless-custom-build/receipt.json).
Native replay bound the lower-half byte interval, then exposed the destination's
saved-layout-stack guard. The [final6 correction](../../captures/rpcs3/analysis/20261012-wakening-typeless-row-fix-final6/receipt.json)
ends the read scope before opening upload, preserving nested caller layouts.
Four exact-helper scope cases pass and the old-helper control fails. Its custom
build/native Wakening clearance remain pending.
No VMA allocation minimum, GPU reset, settings or shader-cache change is involved.
