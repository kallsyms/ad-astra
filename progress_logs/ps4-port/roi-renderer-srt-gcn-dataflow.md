# 2026-12-02 — Wretched Eye and Iron Tomb shader resource dataflow

Both fragment shaders read a 128-bit buffer descriptor from byte offset
`+0x20` of the original PS user-data pointer `s[2:3]`. Each program executes
the scalar loads in a single straight-line block and uses the returned data
in its final color export. The working first draw and later failing draw
for the Wretched shader therefore exercise the same live guest instructions
with different input bytes.

## Exact programs and decoder

| Shader | Guest hash | `OrbShdr` header offset | Code bytes / decoded instructions | Code SHA-256 |
| --- | --- | ---: | ---: | --- |
| Wretched Eye | `740037e2a8d345e3` | `0x270` | 592 / 136 | `62ac2210ff3927b322622bbb3c57eddd92894db940a584e53a44f7b80ef4441f` |
| Iron Tomb | `f759e4e3316ebd6e` | `0x248` | 544 / 129 | `f8d77efda6beb2cbac55b05513f84bcaeb34e47d1f1bd5ec04e2b94fb2ac971b` |

Both version-7 headers report the listed code length, and each decode
ends on `S_ENDPGM` at that exact boundary. Entry hashes and installed
package matches are in the renderer comparison. The CPU-only decoder
linked shadPS4 `11557f2eb60b3b00712c8887c30852de7615d6df`'s existing
`decode.cpp.o`, `format.cpp.o` and `instruction.cpp.o`. Their SHA-256 values
are `19e6f282b74677b2f5c09da3e7d2ca9f3dfad916aa0804e725be9c1e2fe9ec85`,
`cf3631fb0dcbc78ee7a1f4c5948692ae425ff220de1ddf1d838a906ab315f1ab` and
`366afc937a89f1dd478dfe22c187add3d1d336e1f9af1bece9b790c2d2409769`,
respectively. The private shader binaries, decoder helper and complete
disassemblies stayed on the source host. [Installed entries and live comparison](roi-wretched-cyclone-renderer-build.md#2026-12-02-1806-utc--two-native-failures-and-installed-shader-identities)

Wretched PC `0x070` and Tomb PC `0x064` both contain `0xc0860308`
(little endian `08 03 86 c0`). Independent bit extraction gives SMRD
prefix `0x18`, operation 2, destination 12, encoded base 1, IMM 1 and
offset 8. LLVM 18's Bonaire assembler with `-show-encoding` independently
produces those bytes for `s_load_dwordx4 s[12:15], s[2:3], 0x8`. The
Sea Islands SMRD immediate is an unsigned **dword** displacement, so this
copies byte locations `+0x20`, `+0x24`, `+0x28` and `+0x2c`.
The encoded base names the original consecutive SGPR pair by twice its
field value. [AMD Sea Islands ISA, §7.1–7.2](https://www.amd.com/content/dam/amd/en/documents/radeon-tech-docs/instruction-set-architectures/sea-islands-instruction-set-architecture_0.pdf#page=58)

Wretched first writes either base register at PC `0x08c`, where a separate
load reads the still-original pointer and writes the overlapping
`s[0:3]`. Tomb first writes `s[2:3]` at PC `0x0cc`, which consumes the
new buffer descriptor and returns two constant words. The earlier
`IMAGE_SAMPLE` instructions at Wretched `0x05c` and Tomb `0x050` use
the **incoming** `s[12:15]` sampler words before the descriptor load
overwrites them. The loaded buffer descriptor is consumed only by the
scalar buffer loads below. Both shaders enter whole-quad mode and later
restore the incoming execution mask before exporting. There is no branch,
descriptor selector, lane-dependent resource or later sampler use of the
loaded buffer registers.

## Complete buffer consumers

Offsets below are bytes from the buffer base. Each row has at least
one live result. The last listed load takes the original descriptor as
input and overwrites its SGPRs with the return values.

| Wretched PC | Offset | Destination | First explicit scalar-result uses |
| --- | ---: | --- | --- |
| `0x0b0` | `0x30` | `s[4:5]` | `0x148, 0x160` |
| `0x0b4` | `0x80` | `s[8:9]` | `0x14c, 0x184` |
| `0x0b8` | `0x90` | `s[10:11]` | `0x154, 0x18c` |
| `0x0c0` | `0xd0` | `s19` | `0x15c` |
| `0x0cc` | `0x40` | `s[20:23]` | `0x178, 0x17c, 0x180` |
| `0x0d0` | `0x60` | `s[24:27]` | `0x16c, 0x170, 0x174` |
| `0x0d4` | `0xc0` | `s[28:31]` | `0x194, 0x198, 0x19c` |
| `0x0e4` | `0x50` | `s[32:35]` | `0x1b8, 0x1bc, 0x1c0` |
| `0x0e8` | `0xa0` | `s[36:39]` | `0x1cc, 0x1d0, 0x1d4, 0x1d8` |
| `0x10c` | `0xb0` | `s[12:15]` | `0x1f4, 0x1f8, 0x1fc, 0x200` |

Wretched requests 31 dwords across ten loads. The scalar colors and
material factors multiply through `0x228–0x230`, pack at
`0x23c/0x240` and reach `EXP` target0 at `0x244`. The exported alpha
is the independent constant zero from `0x234`.

| Tomb PC | Offset | Destination | First explicit scalar-result uses |
| --- | ---: | --- | --- |
| `0x0cc` | `0x90` | `s[2:3]` | `0x154, 0x158` |
| `0x0d8` | `0x30` | `s[20:23]` | `0x164, 0x168, 0x16c` |
| `0x0f0` | `0xd0` | `s0` | `0x190` |
| `0x0f4` | `0x60` | `s18` | `0x178, 0x17c, 0x180` |
| `0x0f8` | `0x50` | `s19` | `0x184, 0x188, 0x18c` |
| `0x114` | `0xa0` | `s[24:27]` | `0x19c, 0x1a0, 0x1a4, 0x1a8` |
| `0x118` | `0xc0` | `s[28:31]` | `0x1b8, 0x1bc, 0x1c0` |
| `0x134` | `0xb0` | `s[36:39]` | `0x1c4, 0x1c8, 0x1cc, 0x1d0` |
| `0x13c` | `0x40` | `s[12:15]` | `0x1e0, 0x1e4, 0x1e8` |

Tomb requests 25 dwords across nine loads. Its result feeds the RGB
and alpha inputs packed at `0x20c/0x210` for `EXP` target0 at `0x214`.
Null substitution would change the guest computation in both programs.
These instructions do not establish how a physical console handles the
observed sampler-shaped input words.

## Preserved draw evidence

At the Wretched Kovik failure, cached and new permutations and the
failed binding all agreed on the full four-word descriptor. The current
PS UD2/3 pointer was `0x37f6d5200` and the four words were fetched at
`0x37f6d5220–0x37f6d522c` for binding2 of shader `740037e2a8d345e3`,
program address `0x2e85f6300`. SRT slots `+0x30`, `+0x40` and
`+0x50` still described ordinary constant buffers. The stopped Tomb
Forge console records the same sampler-shaped words at binding2 just
after compiling the `f759e4e3316ebd6e` permutation. The Wretched log
contains the direct source addresses. The Tomb log supplies the
flattened descriptor words and offsets.

Both preserved consoles show RenderDoc disabled. The named trial trees
and host working directories contained no `dcb`, `ccb` or `acb` queue
export or graphics capture for either failure. The built-in frame
capture collects draw packets and registers in memory after an explicit
request and writes a queue only when exported. The preserved Vulkan
diagnostics identify the failing shader binding. Attribution to the
upstream guest submit remains open because the diagnostics lack the
PM4 draw packet address and the last PS user-data register writer.

## Guest GNM and PM4 ownership

The mounted 01.33 EBOOT copies on both trial hosts have SHA-256
`8f0009a268f5ebd13ae38bac0dd752a95df737574af720e01ac97570d535b660`.
Parsing `PT_SCE_DYNLIBDATA` and the dynamic symbol and jump
relocation tables identifies `M#M` as imported library/module
`libSceGnmDriver`. The ELF has 40 undefined functions matching
that library's registered HLE exports. Five relevant imports have
actual jump relocations.

| Dynamic import | NID |
| --- | --- |
| `sceGnmSetPsShader` | `bQVd5YzCal0` |
| `sceGnmSubmitCommandBuffers` | `zwY0YV91TTI` |
| `sceGnmSubmitAndFlipCommandBuffers` | `xbxNatawohc` |
| `sceGnmSubmitDone` | `yvZ73uQUqrk` |
| `sceGnmDrawInitDefaultHardwareState` | `Idffwf3yh8s` |

The import table contains no GNMX library, per-draw `sceGnmDraw*`
helper, 350/update PS helper, or resource user-data setter/getter.
This establishes the dynamic interface. It leaves the identity
of the linked guest code that builds a particular material table
and the exact CPU call history for the failed draws open.

The imported PS setter takes the game's `ps_regs[0:12]` and
writes program addresses and RSRC1/2 at SH offsets `0x08–0x0b`,
plus context state. The upper program word follows the helper's
explicit zero-address-high validation. The per-draw setter begins
no user-data write at SH offset `0x0c`. GNM also emits default
initialization packets and can patch the submit-and-flip tail.
Those have separate provenance from the later shader/user-data
packets in a submitted draw buffer. `PerformSubmit` receives
DCB and CCB addresses/sizes and forwards those spans, and
`SubmitGfx` can copy the command buffers before execution.
[shadPS4 GNM implementation](https://github.com/shadps4-emu/shadPS4/blob/11557f2eb60b3b00712c8887c30852de7615d6df/src/core/libraries/gnmdriver/gnmdriver.cpp#L1875)

Liverpool executes graphics `SET_SH_REG` by copying packet words to
`Regs::ShRegWordOffset + reg_offset`. The SH base is `0x2c00`,
PS UD0 is `0x2c0c`, and the two words of the live table pointer
are `0x2c0e` and `0x2c0f`. The register offset is the
packet's own operand. The separate compute-register branch does
not remap these PS addresses. The recompiler derives the user-data
count from the raw program settings and takes the live PS register
array from `GetParams`. It validates `OrbShdr` and uses its length
and shader hash. The input-usage and SRT flag fields are declared
in the header but have no consumer on this path. The recompiler
can derive a flattened host representation from the shader's
instructions and read the supplied guest memory. It has no
application usage-table builder setting or shifting PS UD2/3.
[PM4 shader register handling](https://github.com/shadps4-emu/shadPS4/blob/11557f2eb60b3b00712c8887c30852de7615d6df/src/video_core/amdgpu/liverpool.cpp#L432) ·
[Program metadata and user-data copy](https://github.com/shadps4-emu/shadPS4/blob/11557f2eb60b3b00712c8887c30852de7615d6df/src/video_core/amdgpu/regs_shader.h#L231)

The earliest buffer provenance boundary is `PerformSubmit` before
`SubmitGfx`. Join its DCB/CCB submit identity and original guest
addresses to the executed `SET_SH_REG` packets covering relative
offsets `0x0e/0x0f`. Preserve their indirect-buffer ancestry and
match the resulting program and pointer to the actual draw before
the Vulkan read. The table itself can be authored independently of
those registers. An executed CCB `DumpConstRam` can copy guest
constant data into the pointer target, and graphics `WriteData`
and DMA have separate memory paths. If the same raw pointer is
present in the writer packet and failing draw, compare its four
words and any overlapping table writes at the draw boundary.
The preserved runs do not identify the writer of those exact
bytes. [Submit and copy path](https://github.com/shadps4-emu/shadPS4/blob/11557f2eb60b3b00712c8887c30852de7615d6df/src/core/libraries/gnmdriver/gnmdriver.cpp#L2291) ·
[Constant engine writes](https://github.com/shadps4-emu/shadPS4/blob/11557f2eb60b3b00712c8887c30852de7615d6df/src/video_core/amdgpu/liverpool.cpp#L188)
### 2026-12-02 19:15 UTC — two constant-buffer submissions reused the same table

The renderer observer reproduced the failure in The Iron Tomb with a fifth fragment shader, `bd418622909d77ce`. The selected Titan was still in Archon's Forge (Current 144) with The Warrens requested (64). A real death and automatic respawn had occurred. A same-body bounded shield refill was active during the second trip past the Forge gate. The last measured position was `(474.085, 598.130, -13.316)`.

| Submission | Native observer event | What happened |
| --- | --- | --- |
| 319366, constant engine | 320107782 | A 96-byte dump wrote a valid buffer descriptor at offset `0x40` in the resource table. Its four words were `c388b1e0 00100002 0000000e 20077fac`. |
| 319367 | Submission receipt | Six draw-command words and an empty constant command buffer. |
| 319368, constant engine | 320107844, 320107857 | The later constant buffer began, then dumped 144 bytes to the **same table address**. Its words at the same offset were `00000030 00f00000 0a503f80 00000000`. |
| 319366, draw engine | 320107859, 320107869, 320107873 | The earlier 1,511-word draw buffer began after the overwrite. It selected the reused table and issued the draw. Fragment binding 1 then requested address `0x30` and size `0xab3b8800`. |

The command-buffer base and size at each engine's begin event identify its submission. All four relevant original and copied buffers have matching fingerprints. The earlier dump and the replacement belong to different submissions. This accounts for the invalid descriptor in this run. The same mechanism remains a hypothesis for earlier Wretched and Tomb failures that lacked this observer.

The private compressed emulator console on a3950x has SHA-256 `1ab6f8faca17df17a749f58895344b0a19dfa02795199c9c71c4ad1541fee2c9`. The revision 79 game snapshot has SHA-256 `5bc4c309f9636d96fd135e6717b21fc2ae7854ccc69bd7631c5719a042c7e8c6`. It preserves three earned objectives, five deaths, and zero awards. The retail client had yet to settle in The Warrens.
