# 2026-07-28 Green Armor Runtime-Row Bit Mapping

## Goal

Continue the armor-stat investigation with captured armor that visibly has
nonzero Intellect/Discipline/Strength state. Load it through the v2 server,
record what RPCS3 renders, mutate the captured runtime rows, and identify which
instance bytes control the displayed roll.

## Capture And Fixture

The newest coherent capture with a complete selected-character inventory and
green armor stats was:

`captures/ps3/traffic/20260626-112811/decrypted/decrypted_bap.jsonl`

The relevant `0x7b` resource snapshot is frame 152, context 2, sequence `0xa5`.
It is already exposed as:

`moon-worldsgrave-selected-character-inventory`

The three rendered armor rows were:

| Slot | Runtime key | Kind | Public hash | Client name |
| --- | --- | --- | --- | --- |
| Helmet | `0x60000019d616da15` | `0x8158` | `0x936ae015` | Gwalior Type 3 |
| Chest | `0x60000019d616e836` | `0x8150` | `0x7f665911` | Gwalior Type 0 |
| Legs | `0x60000019d5b179f9` | `0x8149` | `0xf03063ba` | Agema Type 0 |

The v1.24 schema handle for these runtime item bodies is `0x80801732`. The
current static decoder consumes through bit `0x1be` and leaves `0x31a` trailing
bits unresolved. All roll effects found in this pass are in that unresolved
tail.

## Baseline RPCS3 Render

The unmodified captured rows rendered:

- Gwalior Type 3 helmet: level 6, `31 Defense`, `Strength +5`, and
  `Increased melee attack speed`.
- Gwalior Type 0 chest: level 6, `30 Defense`, `Discipline +6`, and
  `Carry more ammo for Pulse Rifles`.
- Agema Type 0 legs: level 6, `31 Defense`, `Discipline +6`.

The fixture character is level 2, so the character summary totals stay at zero
because this gear cannot be equipped. The hover cards still render the
captured roll and are the evidence used here.

The per-instance bytes at `0x3c..0x40` are:

| Item | `0x3c..0x40` |
| --- | --- |
| Helmet | `13 40 01 00 80` |
| Chest | `12 40 80 00 40` |
| Legs | `13 c1 00 40 00` |

Other differences exist later in the unresolved tail, including
`0x61..0x65`, byte `0x6a`, and subsequent node-state words.

## Debug Overlay Added

A fixture-scoped byte overlay was added in
`v2/internal/bap/debug_runtime_item_patch.go` and called from
`loadResourceFixtureFromCapture` only for the World's Grave inventory fixture.

Environment variable:

```text
D1_DEBUG_MOON_WORLDS_GRAVE_ITEM_PATCHES
```

Format:

```text
<runtime-key>@<byte-offset>=<hex-bytes>[;...]
```

Example:

```sh
D1_DEBUG_MOON_WORLDS_GRAVE_ITEM_PATCHES='60000019d616e836@0x40=80' \
  .d1/bin/d1-v2-server serve <normal serve flags>
```

It errors on missing runtime keys, empty replacements, invalid hex, and
out-of-range writes. Focused unit tests cover successful overlays and a missing
key.

Each result below came from a clean server fixture load and fresh RPCS3 login.
A live single-row `raw_bap` push was also attempted, but an already open item
card retained cached state, so it was not used for any verdict.

## Controlled Mutations

### Full unresolved-tail copy

The chest retained its chest runtime key and kind, while body bytes from
`0x38` through the end were copied from the helmet.

Rendered result:

- still named `Gwalior Type 0`;
- `31 Defense`;
- `Strength +6`;
- `Increased melee attack speed`.

This is the strongest definition-versus-instance separation. The instance tail
selects the Strength/perk state, but the unchanged chest definition resolves
the stat as `+6`, not the helmet's `+5`.

### Five-byte cluster copy

The helmet's `0x3c..0x40` bytes were copied to the chest:

```text
12 40 80 00 40 -> 13 40 01 00 80
```

Rendered result:

- `31 Defense`;
- `Strength +6`;
- `Increased grenade throw distance`.

The cluster participates in defense, stat-node, and perk-node state. The
different perk between this and the full-tail copy shows that later tail state
also selects or validates the exact perk node.

### Isolated byte `0x40`

Changing the chest from `0x40` to `0x80` rendered:

- unchanged `30 Defense`;
- `Strength +6` instead of `Discipline +6`;
- unchanged Pulse Rifle ammo perk.

Thus, for this Gwalior Type 0 definition:

- `0x40 = 0x40` selects its Discipline node;
- `0x40 = 0x80` selects its Strength node.

The byte is a one-hot active node selector. It is not a literal stat value: the
client continues to obtain `+6` from static definition/talent data.

A second isolated clean-login probe changed only `0x40` to `0x20`. It rendered
`30 Defense`, retained the Pulse Rifle perk, and omitted the stat line. This
rules out treating `0x20` as a universal Intellect enum on this definition.
Node selectors must be interpreted against the item's static talent grid.

### Isolated byte `0x3e`

Changing the chest from `0x80` to `0x01` left `30 Defense` and
`Discipline +6`, but the visible secondary-perk line disappeared. This byte
therefore participates in perk node activation/selection. It is not sufficient
by itself to produce the helmet perk or Defense value.

## False Start

Two temporary DB rows were briefly added using the helmet and leg runtime keys
but coerced to chest kind `0x8150`, with the intent of rendering three copies
of one definition in a single login. The cross-slot/key/kind mismatch stalled
before character select, so this was abandoned. The two exact temporary rows
were deleted and verified absent afterward:

- `0x60000019d616da15`;
- `0x60000019d5b179f9`.

No verdict relies on this attempt.

## Result

Armor rolls are neither fixed solely by item name nor encoded like a literal
flat `Intellect = N` field in the decoded prefix. The runtime item's unresolved
tail contains active talent/stat/perk node state; the static definition
constrains valid nodes and supplies the displayed magnitude.

Confirmed on Gwalior Type 0:

- body byte `0x40` selects between its Discipline (`0x40`) and Strength
  (`0x80`) nodes;
- `0x20` is not a valid visible stat node for this definition;
- byte `0x3e` participates in secondary-perk state;
- the coherent `0x3c..0x40` cluster can also change Defense and perk outcome,
  but the Defense subfield has not been isolated.

The normal v2 database/projector still has no first-class armor-roll model.
The debug overlay is an RE tool, not that model.

Durable screenshots:

`captures/rpcs3/armor-stat-rolls/20260728-green-capture/`

