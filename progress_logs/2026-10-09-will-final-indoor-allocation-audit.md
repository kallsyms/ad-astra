# Will final-indoor allocation audit — October 9, 2026

The saved final-indoor window reconciles all 12 quota consumptions with seven
unowned NPC combat reports and five owned player kill reports. It provides no
affirmative evidence of failed placements, unloads, or noncombat retirement.
This is a cohort-level reconstruction: the C12 actor identity carries a
combatant class and player key, not a squad-member instance token.

The immutable source slice covers 398 frames from 05:10:10.436 to
05:13:04.992 UTC. Earth supplied instance
`will-of-crota-22d328636ac5cc0dcde0c9caa540ee92`, frozen server revision
`3d9330a8`, Current 72 / map 9 / Terrestrial scene epoch 2. Small durable
evidence, source hashes, selected original C12 bytes, authority records,
merged sense history, and attribution limits are retained in
`captures/rpcs3/analysis/20261008-strike-trials/will-final-indoor-allocation-audit.json`.

## Demand, consumption, and ownership

S05 frame 7924 at `1791522621.1197095` sends generation 1 and quotas `[1]`,
`[3]`, and `[8]` to registry `5485bb38`, family 1, indices 54, 63, and 49.
These are the configured captain, stealth Fallen, and Hive final groups. The
preceding owned kill at frame 7920 belongs to the earlier encounter and is
excluded from the final five. All subsequent generation observations remain 1.

| Squad | Quota | Unowned combat reports | Owned kills |
| --- | ---: | ---: | ---: |
| `sq_hive_trash06` / 49 | 8 | 3 | 5 |
| `sq_fallen_stealth` / 63 | 3 | 3 | 0 |
| `sq_fallen_captain02` / 54 | 1 | 1 | 0 |

The seven early C12 reports carry combat event 606 and terminal event 1484.
Both actors have character key zero, distinct from the reporting player's
`2000000011f35ec8`. Three reports have NPC attacker `3152fa45` and victim
`7f0881b5`; three reverse that pair; the last has attacker `7f0881b5` and
victim `fe72dfc2`. Each precedes the matching squad consumption increment:

| C12 frame | C06 frame | Squad index | Consumed afterward | Wire delay |
| ---: | ---: | ---: | ---: | ---: |
| 7982 | 7983 | 49 | 1 | 4.973 ms |
| 7988 | 7989 | 63 | 1 | 363.614 ms |
| 8012 | 8013 | 49 | 2 | 2.891 ms |
| 8014 | 8015 | 63 | 2 | 2.748 ms |
| 8019 | 8020 | 49 | 3 | 2.918 ms |
| 8034 | 8035 | 63 | 3 | 1.563 ms |
| 8088 | 8089 | 54 | 1 | 2.540 ms |

`7f0881b5` equals FNV1(`hive_thrall`) and the independently retained
`80cd0308` entity root's word at `+0x0c`. `fe72dfc2` equals
FNV1(`fallen_captain`), but this audit did not extract the low-tier captain's
entity identity. The symbolic name for `3152fa45` remains unresolved. Its
correspondence to the stealth group follows ordered class/quota evidence;
the base candidate `80ccb8eb` has a different name hash and is not silently
substituted for the incident identity.

At `1791522718.9057212`, the separate read-only squad observation resolves five
Hive actors; the captain and stealth groups resolve zero. That helper explicitly
does not prove vitality. C12 frames 8183, 8185, 8190, 8192, and 8196 then supply
five distinct owned terminal kill reports against `7f0881b5`, with tags
1484/1893 and the player's attacker key. Their serials exactly match the five
persisted `combat.report` events. C06 frame 8187 advances Hive consumption
from 3 to 5 with reference count 3; frame 8198 advances it to 8 with count 0.

Each zero-demand command follows its native clear: stealth 8035 → 8036,
captain 8089 → 8090, and Hive 8198 → 8199. There is no intervening authority
change for these groups. The server teardown therefore does not explain the
seven earlier consumptions.

## Interpretation and verification

`ConsumedByTemplate` is depleted spawn quota, not an owned kill counter. Native
retirement and unsuccessful allocation can both consume it. Likewise, the
reference-matched count is a native actor/reference predicate count, not total
living population; omitted deltas cannot be read as explicit zero. This audit
uses the independent combat reports to explain this particular cohort.

The bounded offline combat decoder first matched all seven existing native
fixtures in `v2/internal/bap/testdata/combat-actor-reports.json`, including
actor name hashes, player keys, subject key, compatible tail schemas, exact
consumed bits, and mission classification. All 19 C12 envelopes validate.
The existing `d1-sensor-inspect-parent` reader decoded all 171 C06 batches with
no failures; merged squad histories contain 69, 56, and 39 records. All six
relevant S05 authority records consume their exact declared bit lengths.

No spawning or mission fix is justified by the 12-versus-5 discrepancy. The
observed seven unowned combat deaths correctly do not earn player kill credit.
This window does not prove that spawning never fails elsewhere. No emulator
controls, live memory/DB writes, server/mission edits, Ghidra use, or trial-host
configuration changes were used; only local offline evidence files were added.
