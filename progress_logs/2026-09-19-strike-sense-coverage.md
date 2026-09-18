# Strike C06 header and family37 coverage

Native PS3 1.24 writer `001decb0` provides the ten-bit header structure:
`001ded50..001dedac` writes one Boolean derived from manager+0x613;
`001dedb0..001dedf8` writes exactly eight bits from manager+0x608;
`001dedf8..001dee2c` writes a literal zero. The record loop writes continuation
at001df030..001df068, reference at001df084, optional sensed schema at001df0c8
(using sensor+8), then32-bit sequence at001df0dc..001df128. This supports every
middle-byte value with either Boolean; it does not justify ignoring a set final
marker. The decoder preserves raw Prefix without assigning new semantic names.

Family37 matches catalog sense schema8080228d. Native descriptor011a0f58 has
mandatory31-bit scalar0 and mandatory nested808004b1 at field1. Descriptor
0115a90c defines that reference as mandatory32-bit key,7-bit biased-family,
16-bit biased-index. No variable or optional payload is skipped. Structural
schema metadata is added to selected_schema.json; the semantic meaning of its
first scalar remains unspecified.

`2026-09-19-strike-sense-fixtures.json` contains eight native C06 bodies and
frame timestamps from primaryconn1 of tracked capture
`captures/ps3/traffic/20260727-105633/traffic.pcap`. Frame8817 first body has
family37 followed by three squad records, proving trailing records survive;
8890 updates its scalar1→2 and sequence1→2. Frames9860/9865 and11414/11419
cover raw prefixes514/2 and516/4. Tests assert count, last key/sequence, scalar,
every byte truncation and unsupported marker. Synthetic middle-byte boundaries
exercise the structurally supported range; they are not additional captures.

Whole-file read-only CLI validation using existing decrypted outputs:

| Capture/primary | C06 batches | Before | After | Remaining decode failures |
|---|---:|---:|---:|---:|
|20260727-105633/1|5487|4582|5487|0|
|20260729-221514/2|1604|not measured|1604|0|

Counts cover these primary streams only, not every capture/client/future schema.
Unsupported families, dynamic schemas, required markers, truncations and tails
still return errors; no unknown prefix/record is skipped.

Static ELF: `.d1/ps3-capture/EBOOT.1.24.elf`, SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`;
manifest `progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
Disassembly used the existing Capstone tool with skipdata only across alignment
padding; schema fields used the existing native descriptor walker.
