# 2026-09-18: phase07 sequence and Lair door boundary

Bounded read-only follow-up while the parent completed the live Refinery layers.
No emulator access, client patch, runtime change, or new raw game extraction.
The compact [receipt](devils-lair-20260918-evidence/phase07-static-boundary.json)
contains config/placement hashes, exact offsets, and native consumer anchors.

## Phase07 has no referenced incoming/completion sequence asset

Scenario80cb80a8 places these global registry3c3ec728 sensors:

| Sensor | Placed tag → config | Authored role |
| --- | --- | --- |
|32:37|80cc3b27 →80cc3b76|phase07 objective, empty title/body|
|5:38|80cc3b28 →80cc3b77|phase07 incoming sequence|
|5:39|80cc3b29 →80cc3b78|phase07 completion sequence|

The two placed tags reference their configs at both+8 and+c. Each config's
actual808026b9 component is at0x194; earlier copies of the signature are tag
metadata and must not be mistaken for that component. Its sequence reference
at component+0x44 (file0x1d8) is ffffffff, duration+0x48 is0, mode+0x54 is0.
The analogous phase05m2 and phase06m1 sequence configs have the same values.

This reference has a concrete native consumer: classifier c8dff0 resolves the
component, reads configuration+0x44 at c8e074, compares it with-1 at c8e078,
and branches directly to c8e14c's return value0. The previously recovered
sequence callback/clock path is documented in
[the sequence consumer audit](2026-09-17-sequence-clock-consumer.md).
Therefore publishing these sequence sensors cannot supply a missing authored
phase07 cinematic through this path. This is not a claim that all server-side
phase07 policy is empty or that return0 names a particular gameplay enum.

Across the seven already extracted selected object tables, all five phase07
placement rows are replicas of the same global map=-1 placement: hash45bc13a9,
placement entity80aad87f, and exactly those three placed tags. There is no
phase07 local-map placement in that bounded set. Phase05/06 have independently
proved map21 placements. The scope does not include a search of every script
in the game.

The current reconstructed phase5→phase6→end8 path remains an explicit policy.
There is still no captured final strike transition, or native proof that a
phase07 controller update is required or safely omitted. No countdown, extra
objective, or sequence activation is justified by these empty definitions.

## Door evidence remains a candidate, not an automatic fix

The existing Lair object3c3ec728:4:26 config80cb93c4 additionally names its
placed entity `dg_cosmo_strike01_shipdoors01` at file0x4e7. It binds object
entity80aad73d and attachment80ccb1dc, matching the previously audited Blast
22 definitions. This concretely associates26 with the authored ship-door
prop, but does not identify the argument that opens it or its retail trigger.

The exact, dormant typed authority candidate remains in
[the Sepiks entry dependency review](2026-09-18-sepiks-entry-dependency-review.md):
generation1/enabled and the analogous native door22 argument field6=1. It
should remain an explicitly analogous experiment if physical entry is blocked;
there is no evidence here to emit it automatically or equate enabled with open.

## Provenance and validation

The cached tag source and extraction procedure are recorded in
[the authored objectives/doors audit](2026-09-18-devils-lair-late-objectives-doors.md)
and its referenced receipt. Placement layout/source hashes were already saved
in [late controller placements](devils-lair-20260918-evidence/late-controller-placements.json).
This follow-up checks exact tag refs, component offsets, sequence invalid refs,
all selected phase07 placements, and the door entity refs with assertions;
only normalized metadata is committed.

Static ELF: `.d1/ps3-capture/EBOOT.1.24.elf`, SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`;
manifest `progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
Read-only reproduction: `uv run --with capstone tools/disasm_ppc_elf.py
.d1/ps3-capture/EBOOT.1.24.elf 0xc8dff0 0xc8e154`. No binary is tracked.
