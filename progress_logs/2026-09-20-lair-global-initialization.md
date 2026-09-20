# Lair first-entry global initialization — September 20, 2026

Trial W committed Lair membership but emitted no Lair-local C06 reports, leaving
the game script at `reach_lair`, Blast epoch3. The concrete gap was eight omitted
global sequence resources, not a reason to force the arrival event.

Primary connection4 released through C20/C19 frames18592/18593, received S17
frame18596, then reported Current168/hash37565730/state3 at frame18599
(1789901599.8535247). Purge C1a followed at18605. S05 frame18608
(1789901599.9622908) contained the generated 36-record Lair roster: 35 locals
plus global filter38. Map21 was already enabled and owned with generation1;
the scene and ownership packets used sensor epoch1. All 145 C06 batches in the
bounded trace window decoded successfully, with no `fe8501fa` reports.

A single authorized read-only catalog sample found 44 loaded Lair resources:
35 map21 locals and nine encounter globals. Every one remained
`initial_pending=true`, `update_pending=false`. The missing keys were exactly
`fe8501fa:5:22..29`, authored `seq_soulfx_a..h`, schema808029a1, no sensed schema.
The other loaded 37 scenario globals, 21 common globals and 38 c65adeef globals
were initialized. The native initial-apply consumer's pending-global gate was
already established by the checkpoint audit; the missing globals explain why
even emitted locals had not been applied.

[Compact receipt](devils-lair-20260918-evidence/lair-w-initial-pending.json)
preserves the emitted keys/bit lengths, loaded keys/schemas/pending flags,
PID/start identity, UUID, activity registry and patch manifest. The probe checked
process/PINE peer, UUID and registry before/after. No controller, pause, memory
write, guest function call, server mutation or live injection occurred.

## Bounded correction

The Lair-global helper now resolves all eight named sequence definitions plus
the existing filter. Each sequence receives typed neutral initialization,
matching its **exact 99-bit** native July27 checkpoint9799/9839 record:
`dfffffffffc811c9dc500fffe0`. Schema808029a1 root011ed98c encodes reset=true,
authority present, clock−1, marker255, empty arguments, invalid sensor reference.
This initializes resources without starting soul effects or inventing timing.
The filter constructor and all 35 local records remain unchanged.

First entry now emits 44 records. The Lair checkpoint scene uses the same helper;
its complete global union already contained these eight native neutral records,
so the final checkpoint roster stays 123 records before the 18 owned player,
stats and timer supplements. Duplicate-key and unrelated-resource rejection stay
in place. No arrival predicate, guard/boss population, routing, controller phase,
sequence clock or completion policy changes.

The new W completeness regression fails before the patch with “Lair initialization
incomplete 36”. Tests compare all eight generated records against native reset
fixtures, independently decode their neutral fields, verify clock rebasing does
not activate them, cover schema rejection, compare the full live loaded roster,
preserve local bytes, and check checkpoint consistency. Static schema verification
used clean update ELF SHA256
`e7f100b38bbaf6c23f71b390fdb103d31b427187c38dcfbd47e09c94c4a44206`
through `tools/decode_bap_schema_bits.py`. Live validation awaits a fresh run.

Focused Go validation passed in the separate a7950x RAM workspace (0.176s):
`go test -p 2 -ldflags=-s ./v2/internal/bap -run 'Test(DevilsLairSepiks|DevilsCheckpointLair|DevilsCheckpointCompleteRoster)' -count=1`.

## Root integration and W route

Integrated as78d43d4. Full BAP suite identified an older36-record roster assertion; updated its exact allowlist to include only the eight newly initialized globals. W normal controller navigation ascended the upper skull-room stairs and reached(-3.343452,-374.605164,23.128714) through an already-passable upper opening while script remained reach_lair/scene blast. Thus a visually passable doorway alone does not prove initialization or guard activation. Saved upper stair landing and doorway-side positions in the measured route; do not infer guards or Sepiks from these. The upper-stair-room-entry same-bubble hop passed in13.574s; full route replay remains unverified.

Validation after root integration: full v2/internal/bap suite passed15.362s, all TestDevilsLair game tests passed0.428s on a7950x. X clean trial started a3950x with source4b36fed, server binary SHA2561b45a0625401c8e0d8301e5136cabfce5e474e8ffc277b7249cfe78cab2fac07; RPCS3 retains the unchanged signedmanifest EBOOT and LLVM PPU/SPU. Held Sepiks routing candidate da5500f is not installed. W DB/traces preserved remotely. Completed local trace mirrors were losslessly gzip-compressed with decompression/hash verification; X mirror is unchanged.

X live outcome before Lair: fresh approach replay passed124.312s; Ghost deployment and first two mesh layers completed. Third-layer stage3a stopped at52kills/4primary/0deaths with every required group cleared except hive02, whose full fresh1→3→4→2 lifecycle omitted optionalfield3 throughout. This exposes a separate overly strict gate, so X does not validate the Lair initializer. Preserve X DB at remote server-after-x.sqlite and its traces; clean Y will include the independently fixed results-drain deadlock and the forthcoming evidence-backed gate correction. No mission-state override was used. Completed approach-x/combat-x1/combat-x2 were hash-verified remotely under mac-x-early-archive before deleting local copies (111files/3directories).
