# RPCS3 Patches

This directory stores repo-tracked patch files for the ignored custom RPCS3
source tree under `.d1/rpcs3-src`.

Apply patches from the RPCS3 source root:

```sh
cd .d1/rpcs3-src
git apply ../../patches/rpcs3/d1-remote-pad-control.patch
```

`d1-remote-pad-control.patch` adds the D1 PINE remote-pad opcodes and pad-thread
overlay used by `tools/rpcs3ctl.py pad ...` and `tools/rpcs3ctl.py cursor ...`.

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
Enable it only on the affected MoltenVK setup; native Vulkan with working
attachment feedback loops should leave this workaround disabled.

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
