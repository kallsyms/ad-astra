# Cyclone renderer comparison, 2026-12-02 UTC

The solo client had entered Cyclone on build `ed026314` when the GPU communication thread exited at `ClampRangeSize` with an invalid address of `0x492`. The preserved game state already had all three bunker nodes and the Captain. The accepted earlier build, game, profile and database were retained separately.

Two isolated relinks preserve the Wretched volume-copy correction. Their base recipe is the same one that produced the original NVIDIA trial binary. A control relink with the original object files reproduced its SHA-256 exactly. The variants reuse previously compiled objects from the [range-observer and descriptor investigation](../../notes/ps4-renderer-ranges.md).

| Binary | SHA-256 | Changes relative to the Wretched baseline |
| --- | --- | --- |
| Volume baseline control | `ed0263147630d14e0f24e1cf73458a9078cc1fafaf080d5df1df5a47d0c9a1a6` | Same build |
| Range observer v2 | `392fda08ff58707bda611f7d84ba63e379df33131136a871112dbd3278b1afd6` | Adds range and descriptor provenance logging in memory and Vulkan rasterizer objects |
| Descriptor correction and observer | `ff58ba1a92670fde253c7b2a5f3b23639acbf4522f5500537d7a95de7ff29d30` | Also corrects mixed immediate/load descriptor construction and increments the shader metadata version |

The binaries were linked on epyc2 without a GPU or network in the build container. Both variant hashes were verified again on a7950x before handing them to the controller. This receipt establishes the build comparison. Identifying the cause of the original crash requires a native observation with the diagnostic fields or an isolated reproduction.

## 2026-12-02 14:08 UTC native result and SRT observer

At the Cyclone lower lip, the descriptor-corrected renderer `ff58ba1a` exited
133 with OOM false. Pipeline caching was disabled. Fragment shader
`740037e2a8d345e3`, pipeline `8fde940d826a1f98`, and buffer binding 2
supplied `00000492,00f00000,0af03f80,00000000` to Vulkan binding.
`ClampRangeSize` asserted address `0x492` for size `0x413b8800`.
The fetch used four loaded words, flat offsets 24–27 of 40, with no post-op.
The correction for mixed immediate/loaded words is independent of this case.
The crash was before first Cyclone objective fire and preserves no native
acceptance milestone there.

The existing pipeline compiles a new permutation into a temporary shader
`Info` but returns the program's retained `Info` for binding. The existing
x86 SRT walker reconstructs pointers using the low word's neighboring storage,
and emits either immediate or indexed dword reads into the flat array. Neither
source property alone attributes the malformed V#. The next comparison
records both permutation snapshots and the addresses of the reads at the
failing draw. Each logged address comes from the already executed walker.

The comparison binary is `shadps4.volume-bounds.srt-observer` at SHA-256
`29a9a9b87dbffbfbe878df5551778da2914156c47f10627c6bdc23fa4ee90fac` and
ELF build ID `5d7b63f65b507fb8c20708ecabcb76fab0041f07`.
The isolated recipe, controls and binary are under
`epyc2:~/d1-ps4-lab/roi-titan-preflight/cyclone-renderer/srt-observer`.
It retains the volume fix, descriptor correction, and original bounds
assertion. ELF dynamic dependencies match the corrected binary. An offline
x86 control ran the actual added observer instructions with immediate,
dynamic, and nested reads across changed offsets and pointers. It recorded
each expected source address and preserved the uninstrumented output.

For the existing checkpoint comparison, supply
`SHADPS4_SRT_PROBE_SHADER=740037e2a8d345e3` to the emulator process and leave
pipeline caching disabled. The bounded `SrtProbe` records identify the first,
cached, newly compiled, and failed-bind snapshots. Shader dumping is unnecessary.

The observer reached the watched shader on its first compilation. Buffer
binding 2 was `c3a8f640,00100002,0000000e,20077fac` at the valid starting draw.
All four inputs were ordinary `ReadConst` words from the explicit UD2/UD3
pointer plus byte offsets 32–44. The first draw confirms the diagnostic
captures the actual load addresses and expected descriptor layout.

## 2026-12-02 18:06 UTC — two native failures and installed shader identities

The Wretched Eye failed again after actual Golden Gun hits on Kovik. The
retained observer shows a new UD2/UD3 table at the failing draw. Cached,
fresh permutation and failed-bind snapshots agree on all four resource-2
words at table offset 32. The words were `00000492 00f00000 0af03f80
00000000`. Decoded as a sampler they select clamp-to-last-texel on each
axis, anisotropic filtering and linear mip filtering. Interpreting the same
bits as a buffer produces a low address and a request larger than 1 GiB.
The fresh permutation independently excludes a stale copy of those words
as the explanation. The Iron Tomb failed in the Forge on a different
fragment shader with the same four words, binding and stride.

An offline scan of installed 01.33 package entries located both exact
`OrbShdr` headers and their guest instruction streams. The following tag
indices are decimal and the hashes cover the complete extracted entries.
Only the provenance is recorded here.

| Activity | Shader hash | Installed package and index | Code bytes | Entry SHA-256 |
| --- | --- | --- | ---: | --- |
| The Wretched Eye | `740037e2a8d345e3` | `ps4_arch_hive_0075`, 7448 | 592 | `70cf7480b33c09effe25a7a5f307c4055cb35a0ad3e16570ef5e4575ac45b1b9` |
| The Iron Tomb | `f759e4e3316ebd6e` | `ps4_arch_fallen_0064`, 4345 | 544 | `9682e3a2dfd55459fdea9a81943d7fc958dba0895be1ec9a455e411519da39e2` |

Both entries have type/subtype 01/08. Both native input-usage tables contain
the same four bytes `02 00 18 00` (kind 2, slot 0, start register 24).
The Wretched Eye's first draw for this shader had an ordinary buffer at the
same location. An explanation of the crash must account for the two legal
draw configurations and the shader's actual dataflow. A live playthrough on
a corrected renderer is still required.
