# 2026-09-18 bounded NPC alive/dead selector audit

Result: no validated alive/dead predicate and no target-helper change.
Read-only owner-authorized inspection of Warmind N2 verified PID450764,
NPUB31202/01.24 and UUID `PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a`.
The existing `rpcs3ctl.py` PINE client and O_RDONLY process-memory reads were
used with PINE/host mapping validation; no inputs, pauses, state writes, NPC
modifications, or static ELF analysis occurred.

All19 then-listed target-helper rows had uniquely matching owner components
with schema80aabd40. Observed NPC component definitions differed from the
player: Dreg80cd014b, Vandal80cd02c7, Captain80cd05c3. These NPCs had the typed
pool header at+4c0 (count3), +4c4 (80802c31), unlike the player helper's+4d0
(count4), +4d4. The other listed nonmatching definition was not assigned an NPC
species. Reusing player fixed offsets without validating layout would be wrong.

Confirmed-dead reinforcement Dreg2046526039 still retained its entity row,
matching owner/resource and component. Candidate pool values at+4d0/+4dc were
both0.27815169, with+4f8/+504 both0. Component presence and a universal numeric
threshold of1 therefore cannot establish death. Confirmed-dead Captain1157333602
also retained its component with different fractions.

The owner supplied visibly living Dreg486244952 and then confirmed its actual
kill. However, protocol timing establishes that the bounded paired reads at
1789727090.221358 and1789727120.506046 were **both after** squad20's clear at
1789727087.415682 (primary frame10181, sequence61, raw field7=2). They are not a
synchronized live/dead boundary. The same component owner/address/definition
remained valid; only+4d8 changed8→0 and+4e4 changed6→0 within the sampled range
0..6cc. These are post-clear observations, not evidence of a death flag.
The two already-confirmed-dead controls had no changes in that range.

Compact decoded receipt, including precise ownership, layout, timestamps,
values and hashes of sampled ranges:
[warmind-npc-vitality-negative.json](mission-player-state-20260917-evidence/warmind-npc-vitality-negative.json).
No full memory dump is retained. This result supports keeping current targeting
claims bounded: listed rows can include dead units; neither the existing entity
flags nor these candidate component fields have proved an alive/dead selector.
