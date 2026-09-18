# Warmind public death cleanup — September 18, 2026

Both native deaths56828/57576 and respawns56885/57627 occur on connection16,
role4, in public Forgotten Shore during `scan_amplifiers`. They precede private
Terrestrial initial58400. The first death precedes the first amplifier scan;
the second falls between scans. They do not establish private defense recovery.

Death incidents carry606/1484/1662/2184. Respawn incidents carry469/2952/174 with
76-byte payloads. During both dead intervals, multiple ambient squads report
rawfield7=2 despite having been active at death:

| Death | First cleanup | Subsequent cleanup | Respawn |
| --- | --- | --- | --- |
| 56828 at1781654187.228378 | 56838, +0.456194s: squads14/15 previously4,45 previously3 →2 | 56879:25/36/38 →2 | 56885, +6.378367s |
| 57576 at1781654281.967678 | 57581, +0.463930s:29 previously3,31/32 previously4 →2 | 57601:34;57619:38;57621:45;57624:36;57627:25 →2 | 57627, +6.271426s |

All squads are registry96268dc5, family1. Authored names include mainship14/15,
delta-n25, hive-shore29, Rasputin-island31/32, rock-plateau34, big-cave36,
cave-opening38, and south-shore45. Some report3 again after respawn:14/15/45 at
56897;14 at57640 and15/45 at57643. These are not private pipe-room/guard/defense
squads in registry85639451.

## Authority surrounding respawn

Primary player `4786c0e0:12:5` and public world player `eaaf16e2:12:0` preserve
their amplifier-token lists throughout each interval: two tokens
`c9a2ca78,9742d95d` in the first, and remaining `c9a2ca78` in the second. No
objective/interaction reset or new private scene appears. Numeric fields below
are schema808022a5 paths, without assigning recovered semantic enum names:

- Death-associated root0.4 changes false→true at world56837/main56842 and
  world57583/main57586.
- Root1.2 becomes true just before respawn at main56881/world56882 and
  world57623/main57625. Main root3.0 is also true in these rows.
- After respawn, root0.4/root1.2 return false at world56889/main56891 and
  main57631/world57636. World root3.0 pulses true at56889/57636 and returns
  false at56895/57646. Thus the two streams are not bit-identical lifecycle
  substitutes. These rows are evidence for future typed player recovery, not a
  proposed wholesale replay.

The nearby non-player authority is public ambient maintenance: AI objectives
33/35 at56837 (field0 vector first two entries2, others0; field1=2), squad15
routing1/1 at56846 then2/0 at56901; squad29 field2 hashf6168772/routing1/1 at
57585, squad34 routing1/1 at57603, squad15 routing2/0 at57648. Field16 is logical2
in57648. The unrelated57590 object is named `thorium_rasputin`. No row in these
windows supplies a private encounter checkpoint or restarts its NPCs.

Raw clear2 after player death cannot generally be treated as combat victory.
An analogous owned-private death observation guard remains a Warmind gap; it
would be conservative cleanup protection, not recovered private checkpoint
semantics. This audit does not expand the running pilot binary or the current
no-death pilot scope. No gameplay changes were made.

Compact frame/sequence/time evidence:
`mission-player-state-20260917-evidence/warmind-public-death-cleanup.json`.
Source: tracked June16 hardware BAP capture named in that file. Temporary Go
mixed-record audit passed and was removed. Descriptor decoding used local
`.d1/ps3-capture/EBOOT.1.24.elf`, SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`,
provenance `progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
No live control, memory write, server mutation, or checkpoint implementation.
