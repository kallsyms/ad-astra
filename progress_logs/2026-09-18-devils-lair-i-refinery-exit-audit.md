# 2026-09-18: trial I Refinery exit wire and authored barrier landmark

Read-only audit requested after I cleared all three layers but had difficulty
finding the exit. No controls, live writes, or production edits. Compact
[receipt](devils-lair-20260918-evidence/i-refinery-exit-audit.json).

The outgoing primary frames7092..7098 reproduce selected native effects
8391,8393,8397,8400,8412(two bodies),8420 in order. Comparing extracted record
bit lengths and full payloads found exact matches for all objects, objectives,
squads and controller. The fresh sequence20 clock is intentionally rebased.
This includes laserweb meshes0/1/2 and related objects4..19, cages11/12,
console66 closure, objective9 retirement, exit objective19 activation/waypoints,
controller phase3 and trigger47. No missing barrier-removal row was found.

Old global family32 objectives0/3/6 were explicitly retired at1308,16 at1447,
and9 at7096. The inspected trace has no subsequent reactivation. Objective19
has the native state2→3 activation/waypoint sequence at7097/7098. Its2481-bit
record is identical to native8420, including field8[0] marker XYZ:
`[60.171974182128906, -187.7069091796875, 8.058015823364258]`.
The receipt preserves all ten waypoint entries and reference fields. This
rules out a mismatched marker in that publication; it does not prove the
client's visual pathfinding or exclude an unknown prerequisite elsewhere.

## Authored prop landmark

The exact scene-bound configs for laserweb objects0/1/2 are80cb92cf/d0/d1.
Their8080092e descriptors are at0x334, map19. Each has one80800406 attachment
row reached through the validated relative array at0x378, row0x3c0. The row
has placement class80800906, unit quaternion at0x3d0, translation at0x3e0 and
scale1 at0x3ec. The same structure in console66 config80cb9304 places it at
`[28.123306,-133.187225,8.507051]`, corroborated by the parent's measured
actual console interaction position. This is a structural placement comparison,
not a search for arbitrary plausible float triples.

| Authored prop | Translation |
| --- | --- |
|laserweb meshes0/1/2|35.643250, -145.414612, 6.487511|
|laserweb pusher3|29.295752, -144.576553, 8.424376|
|console66|28.123306, -133.187225, 8.507051|

These place the removed barrier close to the console, providing a visual
landmark instead of searching far west by the Hive spawn ledges. The identical
three mesh origins are intentional authored placements, not three entrances.
Neither prop origins nor the farther exit marker are validated player landing
positions or a recovered traversable route.

Source fixtures are minimized from July27 primary connection1 under
`captures/ps3/analysis/20260918-devils-lair/encounter-effects.jsonl`; original
capture `captures/ps3/traffic/20260727-105633/traffic.pcap`. Existing ignored
tag cache provenance follows the prior authored objective/door audit. The
receipt preserves exact config hashes; raw game tags are not committed.
Full descriptor decoding uses analysis ELF SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`, manifest
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
I live client provenance remains
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.

Validation: strict S05 record parser, full80802a1b schema walk, exact record
comparisons, placement array/reference/unit-quaternion assertions and JSON
parse. No runtime fix is justified by this audit.
