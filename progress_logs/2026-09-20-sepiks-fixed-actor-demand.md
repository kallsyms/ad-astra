# Sepiks fixed actor versus additional squad demand — September 20, 2026

AA reached the boss after repeated successful Lair checkpoints. The live owner
visually confirmed two independently targeted Sepiks, owners1207664731 and
1979416641, both receiving59 damage from ordinary rifle fire. This is stronger
than the squad target list alone, which can retain corpses. The first was
stationary near(-50.49,-415.58,23.66); the second moved around the arena. These
observations were supplied by the controlling root agent; this audit issued no
live commands or memory writes.

The generated guard effect already enables the named fixed actor
`fe8501fa:2:4 sq_bossbattle_boss01__servitor`, generation1. The old boss effect
then requested one additional member from `fe8501fa:1:3 sq_bossbattle_boss01`.
Both definitions resolve to the same Sepiks entity80cb9a2d in the existing
[authored package receipt](mission-player-state-20260917-evidence/devils-lair-sepiks-authored-experiment.json).

A native comparator supports retaining the fixed actor with zero additional
squad demand. July27 primary frame8813 in
`captures/ps3/analysis/20260918-devils-lair/encounter-effects.jsonl` contains:

| Sensor | Bits | Exact authority record, MSB aligned |
| --- | --- | --- |
| 634863c2:1:3 sq_tank | 199 | `6c690c7841200008c00020000000600065f142000000050848` |
| 634863c2:2:4 sq_tank__tank | 45 | `600000005300` |

Clean-ELF schema8080071e/root011d5b1c decodes squad root3 as one s16 slot
with value0x8000, decoded **0**, then field5=1. Actor schema80800868/root011ac38c
has generation1, enabled=true. The independent native decoder consumes198 and44
bits respectively before each final absent-sense bit. The generated Sepiks
fixed-actor authority is byte-identical to this native45-bit actor record.
This distinguishes the fixed actor from the squad's additional member demand.

The scoped correction changes only Sepiks boss demand[1] to[0]. It retains the
fixed actor, squad activation field5, AI reference, holder detachment, generation,
command order and all completion/presence/checkpoint guards. The held routing
candidate `da5500f` is separate and is **not** included. No existing actor is
removed, regenerated or replaced by this change. It prevents an additional
spawn on future boss activation; it is not a cleanup mechanism for the already
running duplicate encounter. There is no supported hot-effect endpoint here.

This is a reconstructed Sepiks policy supported by native Walker authority and
AA's counterexample, not a recovered complete retail Sepiks capture. Live
single-boss confirmation remains pending. The test reads the durable native
fixture, checks exact records and demands, verifies the generated fixed actor
matches, and rejects a boss-stage demand1 or actor generation reissue.

Static source: clean NPUB31202 update ELF SHA256
`e7f100b38bbaf6c23f71b390fdb103d31b427187c38dcfbd47e09c94c4a44206`.
Native capture patch provenance is
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`;
AA uses
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.

Validation in isolated a7950x RAM: the new exact-fixture test failed against
unchanged AA source (`additional demand=1, want0`,0.090s). With the scoped fix,
Sepiks initialization/effect, Lair checkpoint and native Walker script tests
passed (0.152s). Tests ran against current root production source plus only
these changes, without the held routing candidate. No emulator, server or
active helper was modified.
