# RSX overlapping render-target read test

Standalone PSL1GHT program with original, small shaders and no game data.
The result-file approach follows the source test linked from
[RPCS3 PR #19190](https://github.com/RPCS3/rpcs3/pull/19190):
[ps3-nv0039-stride-test.zip](https://github.com/user-attachments/files/30945920/ps3-nv0039-stride-test.zip).
The other attachment, `interleave2d.zip`, contains a SELF but no source.

## Build

Requires the PSL1GHT PPU toolchain and `cgcomp` with NVIDIA's Cg library:

```sh
export PS3DEV=/path/to/ps3dev
export LD_LIBRARY_PATH=/path/to/Cg/usr/lib64
make
make build/rsx_alias_repro.self
```

The ELF must pass through `sprxlinker` to fix import stubs. The Makefile does
this; loading the raw linker output can crash during startup. The SELF target
also strips the ELF before signing, following the SDK packaging rules. Both
ELF and signed SELF were executed successfully in RPCS3. The verified
SDK is the published bucanero/ps3toolchain Ubuntu 2020-08-31 archive with
Cg 3.1 April 2012. These dependencies remain outside this source directory.

## Run

For the reproducible Vulkan failure use:

```yaml
Renderer: Vulkan
Shader Mode: Legacy Recompiler (single-threaded)
Read Color Buffers: true
Write Color Buffers: false
Strict Rendering Mode: false
Strict Texture Flushing: false
Resolution Scale: 100
```

This is a **test-specific** configuration, not the Destiny configuration.
WCB-on makes this small test pass even on the original Vulkan build.
A separate RPCS3 configuration is recommended to avoid changing game settings.

Boot `build/rsx_alias_repro.elf` with the custom emulator, using the repo's
`tools/rpcs3ctl.py start --rpcs3 <binary> --boot-path <elf>`. The test runs
without input, writes results, and exits. Its comparison images are exported
from GPU readbacks; it does not present an interactive scene.

Output in the emulated `/dev_hdd0/tmp/`:

- `rsx_alias_repro.txt`: version, case IDs, addresses, pixel counts and END.
- `rsx_alias_case0.argb` through `rsx_alias_case3.argb`: 128×64 big-endian ARGB.

Copy those files to a results directory, then run:

```sh
python3 tools/rsx_alias_repro/verify.py RESULTS --output-dir REVIEW
```

The checker tests every pixel, exports PNGs, and returns nonzero on mismatch.
The expected values follow ordered memory writes and were confirmed on a
physical PS3 with the identical version-4 SELF on 2026-09-13. A successful program exit only means the cases finished, not
that their results match the checker.

## Cases and expected result

Each case uses independent allocations. Pitch is 512 bytes. B is a 120×8
render target at `base + 42*512`; A is a 128×48 target at `base`. B therefore
crosses the 4KiB boundary where A ends. The complete sampled texture is 128×64,
forcing reconstruction beyond A's extent rather than an exact texture match.

1. Initialize backing memory red; clear B red, then clear A blue. Sample the
   complete texture. Rows 0–47 must be blue, the remaining rows red.
2. Repeat, then CPU-write two green pixels at row 49, columns 118–119, outside
   A but inside B. The blue overlap must remain blue; only those two pixels
   become green.
3. Repeat, then CPU-overwrite all of A green. A must be green. This is the
   positive control for genuine newer CPU writes.
4. Repeat case 2 using an NV0039 transfer for the two green pixels.

The program waits on a backend label after GPU work before CPU accesses.
It samples into a distinct target, explicitly blits that result into another
readback allocation, then reads the pixels. Direct CPU reads of a render target
with WCB disabled are not a valid replacement for this readback path.

## Verified comparison

Base custom RPCS3 source revision: `8c36f4a682cb985e93f5d4c8dbc7862625c7a4dd`.
Both Vulkan builds retain the same existing PINE and shader-recovery changes.

- Original Vulkan: cases 1 and 3 each have 720 red pixels where blue is expected
  (zero-based IDs in output). The no-mutation control also failed in one run.
- Vulkan timestamp fix alone: all 32,768 pixels across four cases match.
- Physical PS3: all four cases pass; all ARGB readbacks match the fixed Vulkan
  readbacks byte-for-byte.
- Original OpenGL via Mesa llvmpipe: the two alias-invalidation cases and CPU
  overwrite control match, but the first control is red throughout. This is a
  separate unresolved first-draw discrepancy, not an all-tests-pass result.

The timestamp fix is
`patches/rpcs3/vulkan-preserve-render-target-read-timestamps.diff`.
OpenGL already uses `on_write()` without a fresh timestamp in the analogous
initialization branch. No shared RSX command semantics were changed.

Durable results and images:
`captures/rpcs3/analysis/20260913-rsx-alias-repro/`.
See `progress_logs/2026-09-13-rpcs3-hunk-isolation-and-repro.md` for exact run
provenance, the Steppes hunk matrix, and the hardware validation addendum.

## Hardware

A signed homebrew SELF can be built with the target above. Run it through an
appropriate homebrew launcher, retrieve the same `/dev_hdd0/tmp/` files using
webMAN/FTP, and run the same checker. Hardware must use the identical program;
it has no RCB/WCB settings. The version-4 SELF was executed on the physical
PS3 using webMAN MOD and its installed PKGLAUNCH. After selecting a local user,
`/play.ps3/dev_hdd0/tmp/rsx_alias_repro.self` launched the uploaded test.
The test wrote all four readbacks and `END`, then exited. The durable
`hardware-v4/` evidence includes the raw ARGB files, log, PNGs and checker report.
`validation.json` records the SELF and readback SHA-256 hashes.
