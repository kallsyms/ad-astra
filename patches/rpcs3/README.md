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
