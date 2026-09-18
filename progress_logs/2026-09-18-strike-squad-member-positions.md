# 2026-09-18: read-only squad member positions

Implemented `tools/rpcs3_squad_targets.py`, a bounded, opt-in PINE reader.
This establishes a loaded authored squad → actor handle → entity owner join.
It does not establish living enemies, safe player placement, or whether a
particular entity transform needs a parent transform for navigation.

## Static anchors

Examined local `.d1/ps3-capture/EBOOT.1.24.elf`, SHA-256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`.
Patch provenance:
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
Disassembly command:

```sh
uv run --with capstone tools/disasm_ppc_elf.py .d1/ps3-capture/EBOOT.1.24.elf 0x24540c 0x245638
```

- Squad authority consumer `20cee4` initializes the iterator with squad
  runtime and mask `0xf`. `24555c` bounds index against runtime `+1d8`.
- `24553c` yields the second word of each eight-byte entry at `+1dc`:
  `runtime+1e0+index*8`. This is an **actor handle, not a pointer**.
- `21aee4` indexes actor storage using handle low13 bits, table at
  `01a1e168`, stride at `01a1e16c`. The helper only reads; it never calls
  that setter. `24540c` uses the same actor table.
- Live actor `+2c` equals the entire handle; `+24` equals the owning
  squad resource handle; `+30` equals the entity owner whose entire handle
  appears at entity `+0c`. Entity table `01a1d9e8`, stride `0xc0`, position
  `+90` are the existing guarded entity layout.
- The first squad-entry word remains a numeric `member_token`. No semantic
  or networking identity translation is asserted.

## Live read-only receipt

Trial E, a3950x container `d1-tower-pair-2-20260913`, RPCS3 PID663998,
UUID `PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a`. Patch provenance:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
`rpcs3ctl.py status` verified the running process before bounded PINE reads.
No pause, input, writes, or guest calls were used.

Both loaded sensors had registry `4c63792c`, family1, sense `80800357`,
authority `8080071e`, activity19; component size `3e4`, class `808005a7`.
Index24 config `80cb92e3` had three entries, index25 config `80cb92e4` four.
All seven actor and entity generation checks matched in the sample:

| Squad | Actor handle | Entity owner (decimal) | Entity position (+90) |
|---|---|---|---|
| 24 | 4cf5800c | 1375436840 | 47.9002, -119.0912, 5.2316 |
| 24 | 74f5800d | 1996193836 | 41.9972, -128.9863, 4.7512 |
| 24 | 6ef58011 | 234586187 | 48.6595, -121.2802, 8.7177 |
| 25 | 73f58014 | 2096857152 | 33.0667, -133.4790, 6.7818 |
| 25 | 20f58012 | 1895530554 | 31.4163, -132.8491, 7.1357 |
| 25 | 67f58010 | 1895530549 | 31.9903, -130.0824, 6.4248 |
| 25 | 21f5800f | 1677426738 | 33.0303, -136.7895, 6.7795 |

All entity flags were `9c020`; this is not an alive predicate. Parent's separate
player placement near `[46,-120,5.3]` fell through the floor and died. This is
positive evidence against treating these numbers as safe player landings,
not proof that the entity coordinates are wrong. No vertical offset is
recommended by this tool.

Final CLI live test coincided with the owner stopping E; it failed closed at
PINE connection (no sample). No read was retried against the retired PID.
The preceding direct read-only join is the live evidence; the final helper's
additional race checks have offline tests and await a fresh owned live run.

## Validation

`python3 -m unittest discover -s tools/tests -p test_squad_targets.py`: 4 tests
pass, including actual sampled join values, absent handles, stale actor/entity/
squad identities, unsupported layout/count, nonfinite coordinates, and changes
during reading. There is no alive/dead filtering or entity-flag whitelist.
