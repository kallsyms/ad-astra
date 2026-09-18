# 2026-09-18: bounded vitality suppression lookup

Result: no validated invulnerability flag, damage-suppression function, or new
memory-write candidate. No live controls, memory reads/writes, emulator patches,
or production/helper behavior changes were made in this subtask.

Static ELF: `.d1/ps3-capture/EBOOT.1.24.elf`, SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`.
Provenance manifest:
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
Headless queries opened the root `destiny` project with `-readOnly -noanalysis`;
no project changes were saved. The active player's different supported UUID
remains documented in the preceding assisted-combat-cadence report.

## Findings and rejected shortcuts

1. `player_no_damage` exists at ELF012e35d4, but immediately neighboring strings
   are `player life`, `weapon clip`, `team life`, `activity`, `public bubble`,
   `investment character`, `investment account`. This context fits statistic
   lifetime/reset categories; it does **not** establish a debug toggle. The
   prior `GhidraFindStringsXrefs` query found no reference; a fresh
   `GhidraFindAddressLoads 0x012e35d4` also found no materialization. No aligned
   literal pointer to012e35d4 was found in the ELF. A printable-string search
   for invulnerability/invincibility/vitality/damage-immunity and maximum-health
   vocabulary yielded only this already-known string.
2. The verified freecam route in `notes/client-freecam.md` is an existing camera
   constructor dispatch, not a recovered general cheat flag. Its separate
   `cheat_character_set_debug_state` lead remains unproved in this retail ELF.
   It supplies no justified vitality write.
3. Schema/resource identifiers80aabd40,80a6a11f and80802c31 have no literal
   big-endian word occurrence in this ELF. Existing saved component inspection
   identifies the current resource using header+0 definition80a6a11f,
   +8 schema80aabd40, +14 full resource handle, +1c entity owner. Resolving a
   loaded class/descriptor is required before attributing an offset match to
   this component's native update code.
4. An executable-wide direct `lfs/stfs` displacement search for4e0/4ec/508/514
   found only671b68,671e70,672014,88ec3c,88ecd4,88ed24,b88cb4,b891e4.
   None was tied to the verified vitality resource. In particular the old
   `88eaf0..88ee20` disassembly is a large field-copy fragment; it does not by
   itself establish a damage/health consumer. Likewise the only recognized
   Ghidra function accessing three requested pool offsets was7a710, using
   integer loads/stores. Offset coincidence is insufficient; none is promoted
   to a health-control candidate.

## What can still be claimed

The earlier Dark Within live probe changed20/24 from82.5 to8250 and98/9c from85
to8500; a later damage event made the HUD display those limits. Thus these are
not merely unobserved hypothetical fields. This does not prove every damage or
lethal-state path consumes the edited values. The current H receipt also shows
that one later credited kill retained boosted limits, while death3 lacks the
postboost limit observation needed to distinguish reset from other damage
paths. Existing helper names and the bounded diagnostic claim remain appropriate.

**Exact next edge:** obtain a read-only loaded class/descriptor and callback
mapping for resource schema80aabd40 (and its nested80802c31 pool entries), then
follow the registered native updater/accessors to effective maximum selection,
damage accumulation and lethal-state decision. The existing header identifies
the owner/resource but is not a C++ vtable. A random nearby flag, a static offset
match, the HUD global, or the `player_no_damage` string cannot replace that
mapping. This subtask stops at that boundary; no broader hunt or guessed bit
write is justified.

Reproduce the bounded queries with the documented tools:

```sh
analyzeHeadless . destiny -readOnly -noanalysis -process EBOOT.1.24.elf \
  -scriptPath tools -postScript GhidraFindAddressLoads.java 0x012e35d4 \
  -postScript GhidraFindOffsetClusters.java 3 0x4d0 0x4e0 0x4ec 0x508 0x514 \
  -log /dev/null -scriptlog /dev/null
```

No code tests were needed for this evidence-only result.
