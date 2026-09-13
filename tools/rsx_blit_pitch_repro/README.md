# RSX atlas readback regression test

A standalone PSL1GHT program with synthetic colored tiles, no game assets, and
no shaders. It checks three simple copies and an atlas assembled from seven
rectangles. The atlas layout comes from tracing Destiny's character-preview
texture construction through NV3089.

The Vulkan bug treats the first byte of a confirmed write interval as the left
edge of every row. After the atlas writes, that edge is x=384 on row zero, but
later rows contain modified pixels at x=192. The old readback loses all of tile
2 (8,192 pixels) and half of tile 3 (4,096 pixels). The three simpler controls
pass, which is why a single rectangular copy is insufficient to reproduce it.

Build with the PSL1GHT toolchain used by `../rsx_alias_repro`:

```sh
make PS3DEV=/path/to/ps3dev
```

The Makefile runs `sprxlinker` on the ELF to fix its import stubs. Boot the ELF
with the custom emulator via `tools/rpcs3ctl.py`; no Destiny server is needed:

```sh
python3 tools/rpcs3ctl.py start --headless \
  --boot-path "$PWD/tools/rsx_blit_pitch_repro/build/rsx_blit_pitch_repro.elf"
```

Keep `Force CPU Blit: false` so the test exercises the GPU blit/readback path.
On this workspace's headless Mac, the existing headless Vulkan setup described
in the RPCS3 control notes is also required. On Linux use the normal Xvfb setup
and `--no-gui`/the default start mode.

The program exits after writing these files into the emulated `/dev_hdd0/tmp`:

- `rsx_blit_pitch_repro.txt`: guest-side counts and an `END` completion marker.
- `rsx_blit_pitch_case0.argb` through `case2.argb`: big-endian ARGB controls.
- `rsx_blit_pitch_atlas.argb`: the 512×256 atlas.

Copy all five files into a result directory and verify them independently:

```sh
python3 tools/rsx_blit_pitch_repro/verify.py /path/to/results
```

The verifier exits nonzero for mismatches or malformed output. It checks every
pixel, including the pixels outside the copied rectangles.

The corresponding emulator patch is
`patches/rpcs3/vulkan-preserve-pitched-readback-rows.diff`. The extra full-row
readback bytes stay in the DMA buffer; guest writeback retains the original
confirmed byte range.
