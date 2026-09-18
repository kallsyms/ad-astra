# Devils' Lair authored late objectives and doors — 2026-09-18

Read-only static/capture audit. No live controls, gameplay changes or new raw
game files are tracked. Compact evidence:
`progress_logs/mission-player-state-20260917-evidence/devils-lair-late-objectives-doors.json`.

## Objective text is resolved

All bindings below are registry`3c3ec728`, family32, within scenario`80cb80a8`.
Object table`80cc3b0b` explicitly references string container`80cc3b0c` at`+0x18`.
The English bank is`80cc3da6`. Thus these are the authored bank's strings, not
merely a hash match against an unrelated global string list.

| Index / phase | Config | Authored title | Authored body |
| --- | --- | --- | --- |
|27 / phase05m1|80cc3b67|Find Sepiks Prime|Enter the lair of the House of Devils' High Servitor, Sepiks Prime.|
|30 / phase05m2|80cc3b6a|Decimate the Fallen|Defeat the Fallen Devils who guard Sepiks Prime.|
|34 / phase06m1|80cc3b73|Destroy Sepiks Prime|Kill the Fallen Devils' High Servitor.|
|37 / phase07m1|80cc3b76|empty|empty|

Each config's80802590 descriptor is at`0x464`. Its single808031d7 row has
body hash at`0x4f0`, title hash at`0x4f8`. The JSON preserves exact hashes,
bank row indices and source SHA256s. Index37 uses empty FNV hash`811c9dc5`
for both title/body; it is not a hidden named final objective.

Actionable mapping: reaching the lair presents30 for the guard stage;
activating Sepiks should retire30 and present34; boss completion retires34.
Those stage conditions remain the inferred mission policy, but the text
association is now package-proven. No need to present37 merely because its
phase number follows the boss.

## Doors: concrete state and remaining inference

- Blast door22: `phase04.o_cosmo_strike01_door01`, config80cb8f13, mapbubble2.
- Lair door26: `phase05.o_cosmo_strike01_hangar_door01`, config80cb93c4,
  mapbubble21.
- Both descriptors are8080092e at`0x334`, auth808007d9/sense80800387. Both
  bind object entity80aad73d at`0x384` and attached entity80ccb1dc at`0x3c0`.
  This is concrete shared authored content, not an inference from similar names.

July27 connection1 door22 is present at first Blast snapshot8770, checkpoint
snapshots9799/9839 and11352/11393, then restored by9868/11424. The native
activation has generation1, enabledtrue, empty source and one8080279a argument:
`[0,0,1.0, 0,0,0.0, 1,0,0.0]`. The reset form has generation0, enabledfalse,
and argument field6=0. The414-bit restoration records contain authority plus
absent sensed-state marker; the580-bit initial records additionally carry
senses, which must not be copied as an effect.

No door26 record or Walker victory is available in this partial capture.
Consequently **enabled=true/field6=1 does not prove “door open”**. It is a
native activation/restore state for22. Shared definitions justify using the
existing typed object builder for a labeled analogous26 experiment, but do
not establish its retail trigger, timing, or state transition. Current generated
Sepiks initial includes26 with constructor reset only; existing guard/boss
effects do not explicitly activate it. Keep this omission visible during a
lair-entry trial instead of claiming that constructor coverage proves the door.

No new helper is required: ObjectInitialState + ObjectArgumentFields already
encode this exact authority. The audit does not add speculative door effects.

## Reproduction and provenance

Existing `tools/package_sensor_catalog.py` supplies descriptor-to-slot bindings.
`tools/client_error_catalog.py:decode_bank` decodes the specific localized bank;
its name does not limit it to error strings. Raw banks were already cached from
`tools/pkg_export_string_banks.rs`. Two small leaf definitions were extracted
read-only with existing a7950x tag_meta; exact command and hashes are in JSON.
Raw game payloads remain ignored.

Native source: `captures/ps3/traffic/20260727-105633/traffic.pcap`, primary
connection1. Static wire decode used local `.d1/ps3-capture/EBOOT.1.24.elf`,
SHA256`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`,
manifest `progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
No client patch was changed.
