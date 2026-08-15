# Package item/quest showcase findings

## Current conclusion

The active final Destiny 1 client contains several defensible internal or
placeholder inventory definitions, but none should yet be advertised as a
fully recovered cut quest or weapon:

- `Bank TEST` is an active Basic currency definition whose description is
  `THIS IS JUST A TEST`. Package-localized string row `0x80a5f67f` contains
  both strings, so this is a complete display definition rather than a public
  manifest label with no package backing.
- `Ship Shader Template` and `Vehicle Shader Template` are active Common
  Material definitions with complete names and descriptions.
- 37 active definitions in the Mission bucket have complete component names
  but the exact description `PLACEHOLDER`. Examples include `Wire Wraps`,
  `Swivel Turrets`, `Grafted Bones`, `Stasis Disruptors`, `Torchlight Binding`,
  and `Force Harnesses`.
- 68 entries in the active `0x80a5f241` kind table point to real
  `0x80801806` definition rows but have no entry in Bungie's final public
  `DestinyInventoryItemDefinition` table. Their display-name bridge remains
  unresolved, so they are evidence of package-only/removed definitions, not
  named cut content.

The placeholder component block is contiguous at raw BAP kinds
`0x8657..0x867b`. Its final-manifest bucket is `BUCKET_MISSION` (public bucket
hash `0x166521a5` / `375726501`), described as items required by the current
mission. That makes abandoned or internal mission-item use plausible, but it
does not prove a particular scrapped activity.

Do not infer release status from a funny name, `Classified`, `Test Weapon`, or
an API omission alone. Several candidates that initially looked internal were
real released drops or Gunsmith field-test weapons. The active kind table plus
a definition row proves client constructibility; it does not prove whether or
how retail accounts obtained the item.

An exact localized-string scan across 903,390 cached package tags found no
`Test Quest`, `Test Item`, `Test Weapon`, `Test Armor`, `Do Not Use`, `Debug`,
`Temp`, or `Unknown` strings. It found `Bank TEST` once and `PLACEHOLDER` four
times (including shared/generic placeholder strings). This is useful negative
evidence against an obviously named hidden test quest, not proof that every
unnamed package definition shipped.

## Reproducing the scan

Use `tools/find_package_showcase_candidates.py` to join the official final D1
manifest to the active investment-manager table:

```sh
python3 tools/find_package_showcase_candidates.py \
  --manifest .d1/runlogs/bungie-manifest-20260626/world_sql_content_39adcbfdc2021172e8ccf4720ca76023.content \
  --kind-table-row .d1/quest-analysis/active-kind-table-80a5f241/80a5f241_ref-80801933_type-10_subtype-00.bin
```

For the current 1.24 data, the reproducible totals are:

| Measure | Count |
| --- | ---: |
| Active `0x80a5f241` definitions | 6,557 |
| Joined to final public inventory manifest | 6,489 |
| Active but absent from final public inventory manifest | 68 |
| Active final-manifest rows named `Classified` | 54 |
| Narrow review candidates | 40 |

The 40 narrow candidates are the two template materials, 37 exact-placeholder
rows, and `Bank TEST`. The scanner emits public hash, raw BAP kind, and active
definition tag for every row, plus all 68 final-manifest omissions. Its labels
are deliberately package facts rather than cut-content claims.

The active table file must come from `ps3_investment_globals_012f_4`, not a
latest-only package lookup. The active table's third-word handles resolve from
the matching `ps3_investment_globals_0131_4` patch generation. Mixing in
`_0131_5` produces false missing/wrong-row results.

## Demo seed

The v2 seed `d1-showcase` leaves `tower-solo-gold` unchanged and overlays a
curated, deterministic inventory and seven-entry quest page. Start a fresh DB
with the normal server command, replacing only the seed:

```sh
.d1/bin/d1-v2-server serve \
  -db .d1/runlogs/d1-showcase/server.sqlite \
  -seed d1-showcase \
  <the normal tower-solo-gold listener/certificate flags>
```

The first two primary definitions reuse and rewrite the capture-backed
Khvostov and Marshal-A runtime instances in slots 93 and 94. The remaining
eight primaries use free slots 95..102, specials use 103..104, and heavies use
113..114. This is intentional: appending new rows into already-occupied slots
93/94 leaves the character UI waiting indefinitely. DB-only weapon rows must
also clone the captured Khvostov weapon body, not the first generic runtime
item body in the fixture. With both constraints enforced, a fresh live RPCS3
run renders all ten primary icons together and opens their item cards.

The weapon inventory contains these active client identities:

| Bucket | Item | Public hash | Raw kind |
| --- | --- | --- | --- |
| Primary | Fatebringer | `0xe7fb8eef` | `0x88ad` |
| Primary | Vex Mythoclast | `0x14a65049` | `0x881d` |
| Primary | Thorn | `0xbca036d4` | `0x881f` |
| Primary | The Last Word | `0xbca036d5` | `0x881e` |
| Primary | Hawkmoon | `0xbca036d7` | `0x8820` |
| Primary | SUROS Regime | `0x071f2861` | `0x8819` |
| Primary | Red Death | `0x0819179b` | `0x8824` |
| Primary | Touch of Malice | `0xdbdb7b0d` | `0x93ce` |
| Primary | No Time to Explain | `0xf433a99f` | `0x93cc` |
| Primary | Vision of Confluence | `0x8017554b` | `0x88b3` |
| Special | Ice Breaker | `0xb9e3450c` | `0x882b` |
| Special | Black Hammer | `0x216a1adf` | `0x8b28` |
| Heavy | Gjallarhorn | `0x4bf4be3f` | `0x8825` |
| Heavy | Sleeper Simulant | `0xb38d8c45` | `0x93d2` |

The quest page contains:

| Slot | Quest/step | Public hash | Raw kind | Tail |
| ---: | --- | --- | --- | --- |
| 278 | Against the Hive / The Dark Beyond | `0x986ee4a3` | `0x98c1` | `0x1ba3` |
| 279 | Fruit of the Garden / A Stranger's Call | `0x077b61aa` | `0x98dc` | `0x1d8b` |
| 280 | Fruit of the Garden / Talk to Ikora | `0xaaf54adb` | `0x98e5` | `0x1d8b` |
| 281 | The Dark Below / The Wakening | `0x12d665fe` | `0x98af` | unknown/zero |
| 282 | House of Wolves / Queen's Ransom | `0xfc66feb3` | `0x98d8` | unknown/zero |
| 283 | Fruit of the Garden / The Black Garden | `0x46a22710` | `0x98e6` | `0x1d8b` |
| 284 | The Taken King / Regicide | `0x3b110443` | `0x980e` | unknown/zero |

`Skolas's Revenge` and the King's Fall raid are activities, not inventory
quest steps, so neither is falsely represented as one here. `Queen's Ransom`
is the actual House of Wolves finale quest row. The seven identities have
prior live quest-list presentation evidence; `Talk to Ikora` at its proven
slot also provides the alternating green/purple Tower indicator. The three zero
tail selectors are still unknown, and this seed should not be treated as proof
that these quest rows unlock Director destinations.

The package curiosities are intentionally not inserted into visible inventory
slots by this seed. Their currency/material/mission selected-reference slots
and item-instance bodies have not been live-qualified, and putting `Bank TEST`
into the Glimmer bucket could overwrite useful account presentation state.

## Live RPCS3 validation

The complete seed was live-tested on 2026-08-05 with the repo's custom RPCS3
build and the 1.24 client. Confirmed presentation includes:

- a ten-item primary grid with the expected exotic/legendary icons;
- visible item cards for Vex Mythoclast, Fatebringer, Thorn, The Last Word,
  and Vision of Confluence;
- both quest pages, including Regicide, Queen's Ransom, Talk to Ikora, The
  Wakening, A Stranger's Call, The Black Garden, and The Dark Beyond;
- the `VENUS: ISHTAR SINK — DESTINATION REVEALED` modal caused by A Stranger's
  Call; and
- the ordinary materials/consumables inventory page.

This captured Titan is level 2, so the character screen still locks its native
special and heavy equipment buckets. A focused compatibility pass rewrote the
two already-unlocked capture-backed weapon instances to Gjallarhorn and Ice
Breaker; both rendered their correct exotic name, weapon class, icon, flavor
text, attack value, and character-held model. That proves those compact
identities and the weapon-row template, but is not evidence that a rocket
launcher belongs in a primary selected slot.

The final persisted seed has 21 item rows: the two capture-backed primary rows
rewritten in place, twelve additional weapons, and seven quests. Its selected
character projection contains 42 children. `tower-solo-gold` remains unchanged.
