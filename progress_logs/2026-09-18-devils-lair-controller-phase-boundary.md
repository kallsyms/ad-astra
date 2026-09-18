# 2026-09-18: controller phase-index evidence and Sepiks boundary

This read-only follow-up narrows the uncertainty in
[the reconstructed strike results policy](2026-09-18-devils-lair-completion-policy.md).
No gameplay or projection changes, emulator controls, or memory writes were made.
The compact [controller/phase receipt](devils-lair-20260918-evidence/controller-phase-index.json)
retains exact authority bytes, changed field tuples, source frames, and package
phase names/hashes. It contains no complete strike ending.

## Native correlations

Family16 `4786c0e0:16:3`, schema808008a3, field3 is a signed biased32-bit scalar
at wire bit10 including record mode. The **correct object offset is+4**;
older decoder output showing+8 predates the descriptor metadata offset fix.
Field4 at object+8 is an unmodified hash. The native pairs are:

| July27 frame | Field3 | Field4 | Authored phase |
| --- | --- | --- | --- |
| 1361 | 0 | 45bc13ae | phase00 |
| 2812 | 1 | 45bc13af | phase01 |
| 4099 | 2 | 45bc13ac | phase02 |
| 8412 | 3 | 45bc13ad | phase03 |
| 8735 | 4 | 45bc13aa | phase04 |

The strike object80cb8f44 also declares phase05/06/07, hashes45bc13ab,
45bc13a8,45bc13a9. They are family60 authored entries; their sensor-slot
indices are not field3. The names/hashes and object SHA256 are in the receipt.

The same relationship holds for all captured Restoration and Warmind phases:
Restoration field3=0/1/2 accompanies its authored phase00/01/02 hashes;
Warmind0/1/2/3/4 accompanies its phase00/01/02/03/04 hashes. Their endings
first enter root0=6 while retaining the last phase, then send another controller
in the same frame with field3 equal to the phase count, empty field4, field5=-1:
Restoration5352 changes2→3; Warmind60774 changes4→5. Results5478/60901 retain
those respective final values. DarkWithin51422 similarly changes2→3 before
results53386. Native Walker checkpoint reset9799→resume9866, and the second
reset11352→resume11420, keep field3=4: it is not incremented per reload.

This supports a **phase ordinal with an end value** more specifically than a
generic update serial. It does not prove an enum name, all checkpoint policies,
or a client requirement that the ordinal equal the full authored phase count.

## Consequence for the current reconstruction

The current results helper's minimum5 only means “after the last captured
Walker4.” It is not evidence that5 is Devils' Lair's retail final value.
Following the complete-story pattern over the strike's eight authored phases
would give final8, with phase05/06/07 before it. This is an explicitly inferred
alternative, not an automatic encoding correction or recovered strike ending.
The helper already accepts8 and writes the same validated layout.

Generated Sepiks local initialization omits controller/wipe globals, so it
retains the previous global controller rather than installing a native Lair
checkpoint. Late objective family32 state changes do not themselves publish
controller phase transitions. The results helper replaces state/field3/hash
prefix while preserving the startup tail. Thus a successful local boss fight
still would not prove native phase progression or the opaque controller tail.
No evidence here establishes a specific client failure caused by final5.

## Static boundary and provenance

The schema root is011ce8e8; field3 has no semantic descriptor name. Package
config80cd0d0e descriptor offset0x650 binds class8080039d to this controller.
The shared class is resolved dynamically; no concrete field3 consumer was
identified in this bounded static lookup. The next exact edge is the class's
registered authority callback through resource+0x64 and the class/method
registry, then reads of authoritative buffer+4. Do not assume the resource's
first word is a C++ vtable or infer behavior from an unrelated+8 load.

Static ELF `.d1/ps3-capture/EBOOT.1.24.elf`, SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`;
manifest `progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
The current schema decoder validates the341-bit Walker layout. The existing
strict S05 parser extracts changed tuples from June16 connections2/9/13 and
July27 connection1; unsupported framing is not used as evidence. Package names
come from the existing normalized extractor, with exact source object hashes
preserved in the receipt. No new extraction or client patch was required.
