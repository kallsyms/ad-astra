# RSX fragment-discard control test

Asset-free PSL1GHT/Cg program. It draws a stencil mask with a normal or
discarding fragment program, independently sets bit 0x80 of
NV4097_SET_SHADER_CONTROL, then tests the mask with a green rectangle.
First-pass color readback distinguishes ignoring KIL from merely applying
stencil before KIL. The six cases cover color writes enabled/disabled and
normal/KIL-enabled/KIL-disabled programs. Depth testing is ALWAYS, depth
writes enabled. The valid pipeline is warmed before the measurements.

Build with the same PSL1GHT and Cg setup as `../rsx_alias_repro/`:

```sh
make PS3DEV=/path/to/ps3dev
make PS3DEV=/path/to/ps3dev build/rsx_stencil_repro.self
```

Use the custom emulator through `tools/rpcs3ctl.py start --rpcs3 <binary>
--boot-path <elf>`. Use Vulkan, Legacy Recompiler (single-threaded), 100%
resolution scale. Async compilation can skip the one-shot measurements.
Output is `/dev_hdd0/tmp/rsx_stencil_repro.txt`; the application exits after
writing END. Run `python3 tools/rsx_stencil_repro/verify.py <result-log>`.
The checker returns nonzero for any missing or incorrect result.

Version 7 was executed on the physical PS3 and Linux Vulkan. Hardware and
the KIL-control correction match exactly across all six cases. Original
Vulkan wrongly suppresses stencil in case 2 and both color and stencil in
case 5. Evidence is in
`captures/rpcs3/analysis/20260913-preview-darkness/`.

Earlier experimental versions included a null fragment-program case. One
variant hung the PS3 and required a restart. The checked-in program uses
only valid, original shaders and omits that experimental case.
