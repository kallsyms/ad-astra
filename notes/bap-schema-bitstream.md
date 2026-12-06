# BAP Schema Bitstream Notes

> Historical PS3 research. For the PS4 build and current service configuration, see the [PS4 port notes](ps4-port.md).

## Stateless counted-array writer validation (September 27)

All 39 counted-array wrappers exported into `internal/bapwire/schema.json`
currently put a required scalar count immediately before their array. The
writer now invalidates its previous-scalar scratch value when an optional field
is absent, rejecting a following counted array whose immediate count is unknown.
The earlier stale-count finding was latent in this catalog, not an observed
retail packet mismatch. This does not infer a zero count or alter retained native
array slots: omission still emits only the optional field's presence bit, while
a present zero-length array remains distinct. Native active/inactive capacity
retention described in `notes/package-sensor-state.md` is unchanged.

## Selected-character completion-state array (September 11)

`80801743.root.0.11` resolves to `80804c21`: 2048 presence-gated
2-bit scalar entries, bias 1. The previous decoder read one scalar and lost
alignment for all later fields. `array_wrapper_for_schema` now recognizes
this exact descriptor. Three hardware bounty/final-quest responses set raw 3
(decoded 2) at indices 1480, 18 and 1491; the array's index mapping and enum
meaning remain open. Full selected bodies now decode to zero padding only.
See `notes/quest-completion.md` and `tools/tests/test_quest_completion_schema.py`.

## Essential Elements numeric objective delta (September 11)

Live controls isolate quest item `0eb6ac38` / schema `80801732.root.6` as
eight positional, biased signed32 objective values. For kind9738, slots0/1
display Materials Gathered (/10) and Arc Ability Kills (/500, as percent).
A33-byte delta with root.0..5 absent and root.6 present is sufficient; the
root.5 array may remain entirely-1. Swapping selector/value pairs did not
preserve the UI, ruling out the initial selector-keyed interpretation.
See `notes/collection-survey.md` for the controls and durable evidence.
`quest_objectives.go` implements only this bounded sparse numeric form.

This file is the current canonical summary of the BAP `0x7b` child-body
encoding. It combines the older synthetic type4/class2 discoveries with the
newer v1.24 static schema resolver work. Treat this as a working model, not a
complete spec.

## Where It Applies

BAP `0x7b` pushes are parent/child resource-row updates. The child body is not
a raw memory row and is not the protobuf-like tagged-field encoding used by
some BAP control packets. The flow is:

```text
0x7b parent record
  parent type/key/sequence/flags/child count
  child records:
    child token
    child key
    child body length
    child body = schema bitstream
```

The client accepts the parent first, then applies non-empty children:

```text
ApplyBap7bChildPayload
  map child token to a parent child class
  resolve that class to a schema handle/root
  locate or allocate keyed row
  decode child body through schema bitstream decoder
  verify decoded row key still matches child key
  insert/update row and send notifications
```

Important correction: the wire child token is a runtime token/checksum from the
resolved schema object, not necessarily the schema handle itself. Old example:
type4/class2 used schema handle `0x80801732`, but the accepted child header
token was `0x264e4bef`.

## Bit Order

Observed synthetic encoders use MSB-first bit packing:

```go
writeBit(true) sets bit 7 of the current byte, then bit 6, ...
writeUint(value, width) writes from most-significant bit down to least.
```

The minimal accepted keyed row body for the old type4/class2 trial was:

```text
bits: present(field0)=1, then u64 key value 1
hex:  80 00 00 00 00 00 00 00 80
```

That works because the first bit is the presence bit and the final bit is the
low bit of the 64-bit integer.

## Field Order

Fields are encoded sequentially in schema-field order.

For each field:

- If the field is presence-gated, emit a one-bit presence flag.
- If the presence flag is `0`, no scalar/nested payload follows for that field.
- If present, emit the scalar bits or recursively emit the nested schema.
- If the field is not presence-gated, emit the scalar/nested payload directly.

The field descriptor's object offset is the destination row offset, not a wire
bit offset. Older notes showed field descriptor bit offsets too; those appear
to be internal presence-mask or decode metadata, not absolute positions in the
wire payload.

Nested fields are inlined recursively. There is no protobuf-style field tag in
the bitstream for normal fixed fields; the schema supplies the order and type.

## Inline Array Wrappers

Some inline v1.24 nested schemas are fixed-capacity array wrappers rather than
single nested objects. In the static schema root these currently look like:

```text
root+0x10: array capacity
root+0x14: child row stride
root+0x18: duplicate child row stride
root+0x1c: child field count
root+0x20: one no-presence nested field pointing at the child schema
```

When `root+0x14/+0x18` match the child schema stride and `root+0x1c` matches
the child schema field count, decode the child schema `capacity` times. Empty
entries are still encoded by their child presence bits; they are not skipped.

The selected-character row uses this pattern for `root.0.3.1`:

```text
0x80801743 -> 0x80801714 root.0.3
  root.0.3.0: biased signed32 next item-order counter
  root.0.3.1: 0x8080547d array wrapper, capacity 0x140
    child 0x808016e0, stride 0x20, fields=5
      entry.0: optional s16-ish compact kind
      entry.1: optional u64 runtime key
      entry.2: optional u32-ish metadata/counter
      entry.3: optional biased signed32 item order
      entry.4: optional u32-ish metadata/counter
```

The header is native selected +0x30; array storage begins +0x38. Native
0109ccac copies the shared counter to entry +0x14 and increments it on item
insertion or stack touches; full-bucket eviction uses the smallest order.
The shared counter is now persisted independently of the fixed 320-slot
capacity; new membership and stack growth allocate within the item transaction. See
[investment-policy.md](investment-policy.md).

This replaces the older raw bit-scan-only model for item/quest references.
For example, in `captures/ps3/traffic/20260616-161919`, the Xander accept
selected delta decodes `root.0.3.1[282]` as kind `0x972c`, runtime key
`0x60000019d5b18973`, `entry.2 = 1`, and `entry.3 = 92`; the quest-progression
delta decodes `root.0.3.1[278]` as kind `0x98b5`, runtime key
`0x60000019d5a40af6`, and `entry.3 = 61`.

Full selected-character load snapshots can carry the same compact references
outside the sparse-delta path decoded above. Decoding the initial
`0xeb4b8439` child in `20260616-161919` context `2` or `20260616-172247`
context `2` through `0x80801743` consumes the early schema fields, reports
`root.0.3.1` absent, and leaves a large residual body. Use
`tools/summarize_selected_refs.py --raw-scan-runtime-keys` for those full
snapshots; it finds the Moon-unlocked/Xander accepted row at bit `0xc8df` as
kind `0x972c`, key `0x60000019d5b18973`.

**September 15 correction:** the following describes historical three-bit
probes, not a three-bit scalar schema. The complete structural decoder resolves
selected 80801714 root.11 as 2048 entries, each with a presence bit and two
value bits. The old value-aligned probe includes the next entry's presence bit;
`3/5/7` therefore correspond to native values `1/2/3`. Director flags and
completion history use this same array. Production projection now uses schema
spans and stored native history; fixed byte-length anchors are obsolete.

The residual full-snapshot tail also carries live-proven Director gates in a
packed 3-bit sequence. The sequence was initially mis-bounded at `668` slots
and its later diagnostic anchor was still 15 bits late. The true long-layout
source-slot-zero bit is `0x1c0d1`; the existing code anchor at `0x1c0e0`
starts at source slot `5`. The short-layout source-slot-zero bit is `0x1be61`,
while the existing `0x1be70` anchor likewise starts at source slot `5`.

The schema has capacity for exactly `2048` source slots, and the active 1.24
mapping row `0x80a5f249` contains `1628` source-slot-to-runtime-unlock records.
Reading 2048 values from the corrected anchor yields only status values
`3`, `5`, and `7`; the next five three-bit values are `4,0,0,0,0`, confirming
the boundary. The existing all-2048 diagnostic starts five slots late, leaves
source slots `0..4` unchanged, and overwrites five following fields. This is a
specific explanation for why that projection is unsafe and must not be treated
as an all-unlocked source array.

Captured state after source slot `672` is not padding. Converted to corrected
source-slot numbers, Tower-to-Moon later differences are
`682,687,690,691,701,708,798`; Tower-to-Reef later differences are
`682,687,690,691,701,708,709,798,901,1478,1480,1491,1492,1495,1503,1506`.
For 20,416-byte selected bodies the old differential-tool entry `57` begins at
bit `0x1c18b` (byte `0x3831`, MSB-first mask `0x10`), but it is actual source
slot `62`. Tower/Moon snapshots encode it as `011` (`3`), while Venus and
Reef-positive snapshots encode `111` (`7`). Changing only that bit exposes
Venus and Reef; reverting it removes both. Old entry `65`, at bit `0x1c1a3`
(byte `0x3834`, mask `0x10`), is actual source slot `70` and is the independent
Mars gate. Active mapping row `70` is public flag `0xc08af40b`, runtime unlock
ID `0x00b9`; that runtime flag occurs in the active Director compound
expression set. `3 -> 7` alone exposes selectable Meridian Bay, and `7 -> 3`
alone removes Mars from the complete 2026-07-31 snapshot.

The old all-`668=7` result applies to actual source slots `5..672`, not
`0..667`. Static joining maps `The Dreadnaught` node requirement runtime ID
`0x0ecf` to actual source slot `879`, but the isolated debug mode named entry
`879` originally changed source slot `884`. The corrected retry used old
diagnostic entry `874` / body bit `0x1cb1e` for actual source slot `879`; the
client accepted the projection but the Director remained Earth+Tower. Slot
`879` is insufficient alone. A corrected live retry also set all known Taken
King campaign direct-requirement source slots `469,470,871..880` to `7`; the
23,905-byte projection loaded normally but still produced only Earth+Tower.
The known direct simple gates are therefore insufficient together. Blanket
old-anchor `2048=7`
also overwrote data after the real array, replayed the intro cinematic, and
ended in Urchin; it is invalid rather than evidence for a remaining
conjunctive gate.

The 20,338-byte Venus/2026-07-30 layout shifts the aligned sequence 78 bytes
earlier, so source slot `62` begins at bit `0x1bf1b` (byte `0x37e3`). This is a
precise wire-level location, but the existing static walker still leaves it in
the unconsumed tail; do not invent a `root.*` schema path until that full-load
variant is decoded.

## Scalar Values

Known scalar behavior:

- Integer payload bits are big-endian/MSB-first at the bit level.
- Generated type `2` is a boolean: `DecodeSchemaBoolBody` at `0x00e448e8`
  reads one bit and stores one byte even though its descriptor width is zero.
- Generated types `5` and `9` use `DecodeSchemaU32Body` at `0x00e44988`:
  read the descriptor-provided width, then subtract the descriptor bias.
- Generated type `24` reads a six-bit subtype and dispatches through a handler
  table (`DecodeSchemaType24DispatchBody`, `0x00e451e8`).
- Generated type `41` first decodes a runtime-selected schema handle into the
  destination's first word, then decodes the selected schema payload when the
  handle is not `-1` (`DecodeSchemaDynamicFieldBody`, `0x00e458d0`).
- Generated type `11` is `real32`: `DecodeSchemaReal32Body` at `0x00e44a04`
  consumes `aux1` bits when that descriptor word is in 1..31, through
  quantized reader `0x00bef314`; otherwise it consumes 32 IEEE-754 bits.
  The descriptor width word is an upper-bound float in the quantized case,
  not a bit count. Actor sensed state uses 4- and 7-bit quantized values.
  The native quantizer preserves endpoints: for N=2^bits, code0 is the lower
  bound, codeN-1 is the upper bound, and interior codes decode as
  `lower + (upper-lower)*(code-0.5)/(N-2)`. This follows e44a28..e44a48's
  flags0/1 and bf22c0's endpoint-preserving branch. The tools still retain
  raw codes; normalization alone does not identify an actor field's meaning.
  Global activity variable-map captures use IEEE values such as `0.0` and `1.75`.
- The optional/dynamic handle selector at `DecodeSchemaHandleSelectorBody`
  (`0x00e451a0`) consumes a one-bit presence marker followed by a 32-bit
  schema handle when present.
- The common up-to-64-bit reader at `0x00bef0dc` confirms the decoder consumes
  these values MSB-first.
- Width comes from the schema entry: observed widths include `2`, `3`, `4`,
  `8`, `16`, `32`, and `64`.
- Signed or biased fields often encode `semantic value + bias`. Examples from
  older accepted trials:
  - 2-bit value `1` with bias `1` was emitted as `2`.
  - signed 16-bit value `1` with bias `0x8000` was emitted as `0x8001`.
  - signed 32-bit value `1` with bias `0x80000000` was emitted as
    `0x80000001`.

The exact meaning of every type id is not complete. The resolver names common
types roughly as nested, u8-ish, s16-ish, u32-ish, u64, and opaque, but several
inline v1.24 type ids are still only structurally recognized.

`tools/decode_bap_schema_bits.py` now consumes type-2 booleans, type-11
real32, type-23 optional schema handles, type-41 runtime-selected values,
fixed scalar arrays, and count-limited arrays. It decodes selected-account
`global_activity_state` schema `0x80800b8f` through the end of Tower, Venus,
Highway, and cinematic examples. Tower consumes exactly 302 bytes; longer
bodies leave only zero to six byte-alignment padding bits. See
`notes/global-activity-state.md` for the complete native/wire mapping.

## 1.24 Static Schema Layout

`tools/resolve_bap7b_descriptors.py` can now decode the v1.24 inline schema
layout from the static ELF. The observed root layout is:

```text
root-0x0c: 80800050
root-0x08: 8080010a
root-0x04: field_count
root+0x00: schema handle
root+0x04: row stride
root+0x08: bit span
root+0x0c: tag span / schema span
root+0x20: first 0x28-byte field entry
```

Observed inline field entry shape:

```text
+0x00 control word, commonly 0x3f000000
+0x04 type word: high byte is type id; bit 0x00010000 marks presence-gated
+0x08 payload: nested schema handle for nested fields, ffffffff for scalars
+0x0c aux/bias/control value
+0x10 scalar bit width for many scalar fields
+0x14 aux/control value
+0x18 aux/control value
+0x1c destination row offset
+0x20 duplicate row offset or hash/ref for generated/repeated fields
+0x24 field tag/index or hash/ref tag
```

For simple fixed fields, `+0x1c` and `+0x20` are the same destination offset.
When they differ, current evidence treats the field as hash/ref or
generated/repeated-like metadata rather than a direct fixed row offset.

## Current Character-Select Schema Example

In the v1.24 ELF, `0x80801954` resolves to root `0x011c99b0`:

```text
fields=6, stride=0x940, bit_span=0x93a, tag_span=0x2ac
```

Top-level fields:

| Field | Row offset | Type | Nested handle | Current meaning |
| --- | --- | --- | --- | --- |
| 0 | `0x00` | u64 | - | Character key. |
| 1 | `0x08` | nested | `0x808017fc` | Identity byte fields. |
| 2 | `0x0c` | nested | `0x8080181a` | Appearance/customization block. |
| 3 | `0x30` | nested | `0x80801755` | Optional resource scalars; native meanings remain unqualified. |
| 4 | `0x68` | nested | `0x80801855` | Build: integer/fractional level, effective rank and Light prefix. |
| 5 | `0x930` | nested | `0x80801923` | Separate trailing metadata. |

[The exact descriptor correction](../progress_logs/2026-10-26-visual-semantics/environment/activity-times-source020/source-path020.json)
separates the build from `80801755`. Selected `80801714` embeds the latter at
field9/+3b98. The wire Go fields at +08/+0c/+10 are `Unknown08`, `Unknown0C`,
and `Unknown10`; their legacy JSON names `GlobalTicks`, `SelectedTicks`, and
`UnixTime` are retained. The server supplies elapsed time since registry start
at 8 Hz, elapsed time since character selection at 4 Hz, and Unix seconds,
respectively. Those producer units do not establish native simulation,
playtime/history, level or UI semantics. S02/S04 and scoreboard clocks have
separate owners. The [name correction and compatibility evidence](../progress_logs/2026-10-26-visual-semantics/environment/activity-times-name101/source-change101.json)
preserves the serialized bytes.

The earlier `row+0x734`/`row+0x73c` mutation observations are not declared
`80801755` fields and do not establish its meaning.

The first four `80801855` fields distinguish integer character level,
fractional character level, a separate effective rank, and floating-point Light.
The same build appears at `808017fd.root3` in world child `30d274d2`.
Fifty distinct hardware tuples fit effective rank = max(fractional character
level, integerLight/5 through200; 20+integerLight/10 above200). For example,
level40/Light260.56 carries rank46; level18.645/Light98.587 carries rank19.6.
Truncating the captured nonnegative Light fits these samples. Exact native
rounding and the200/201 crossover consumer remain unqualified; the crossover
tests are reconstruction, not captured boundary records. Compact independent
raw bits and capture provenance are in
`v2/testdata/research/ps3/analysis/20261015-sleeper/character-effective-rank.json`.

Initial world metadata, roster and sparse XP publications must preserve this
distinction. Sending ordinary level40 twice for a Light300 character blocks
First Firewall natively. Sending40/40/50/300 with the same character, gear and
mission metadata permits its green Launch and actual Current88 admission; see
`captures/rpcs3/analysis/20261015-sleeper-effective-rank/receipt.json`.
Equipment refreshes use the same metadata projector, and later XP updates must
not regress the Light-derived rank.

The Roster loadout's field4.6 carries twenty equipment records (`8080183c`);
each record's field5 carries six optional palette lookup/index pairs. The
lookup index is biased signed8, while the palette index is biased signed16.
`db.ItemDye.PaletteLookupIndex` retains the legacy JSON key `channel`. Native
`0071efe8` uses that index to choose configured palette-cache slots; the
resolved palette carries a separate material category used by the later setter.
It is not a body-region number. On Scoutmail's fresh character-selection
preview, swapping only lookup indices0/1 with same-category palettes3805/567
held reversibly changes the upper plate dark/white/dark. The complete Roster
cards differ only in those two lookup leaves. This does not establish live
World/Character-menu consumption; that separate update route was insensitive.
See `progress_logs/2026-10-26-visual-semantics/equipment/re-item-dye-channel-001/material-consumer004/result027.json`
and its `actual-wire-native027.json` and `source-review004.json` companions.

## Known Decoder/Validation Behavior

- A raw row-shaped body is not accepted as a child body; the decoder expects
  the schema bitstream format.
- A zero-length child body is meaningful, not malformed by itself. In the
  captured `0x01f9` change-character path, p0/p2/p4 zero-length children
  invalidate or tombstone selected-character rows, account rows, and item rows
  before the reload flow.
- Accepted decode is not enough: the decoded row key must match the child key,
  or the child path returns the key-mismatch error.
- Missing required/no-presence nested data can leave rows syntactically valid
  but semantically useless.
- Some decode paths also perform bitstream state/error checks after schema
  decode, so both underfilled and badly overfilled bodies can fail.

The May 29 equipment captures show `0xeb4b8439` p4 child bodies carrying the
current equipment summary. In the clean 388-byte body, raw scans find runtime
inventory item instance keys at stable offsets such as `0xe9` for chest armor,
`0x101` for primary weapon, and `0x141` for an Eververse/cosmetic slot. Treat
these offsets as evidence for differential analysis, not as a replacement for
the schema decoder.

As of 2026-06-18, `tools/decode_bap_schema_bits.py` decodes inline array
wrappers and confirms these raw offsets are `root.0.3.1` entries. In
`20260616-161919`, Sterling-created item rows appear as `root.0.3.1[45]`
(`0x954f`), `root.0.3.1[58]` (`0x954b`), and `root.0.3.1[59]` (`0x954b`).
Use `tools/summarize_selected_refs.py` for concise diffs of this specific
block; it parses the `root.0.3.0` next item order and all 320 `root.0.3.1` slots without
dumping the full schema tree.
`internal/bap/selected_refs.go` has the matching minimal Go encoder for
selected-character `root.0.3` deltas. It emits `root.0.3.0`, the fixed
320-slot `root.0.3.1` array, and absent tail fields `root.0.4..17`; this is
enough to produce schema-shaped reference deltas but still needs live
Quest-page validation before treating it as a complete quest mutation path.

For the June 16 inventory/new-item window, created-then-equipped item
`0x60000019d5aac2d8` enters `root.0.3.1[44]` as kind `0x8145`, key
`0x60000019d5aac2d8`, metadata `1/98/-`; later `0x0193` updates slot `44`
with metadata `-/1/-` and adjacent slot `43` with `-/98/-`. Similarly,
`0x60000019d5b19e20` enters slot `85` as kind `0x8164`, key
`0x60000019d5b19e20`, metadata `1/96/-`; later `0x0193` updates slot `85`
with `-/5/-` and adjacent slot `84` with `-/96/-`. Treat this as equipment
slot/container movement evidence. Later full-snapshot and corpus scans now
falsify `entry.2 = 1` as a standalone persistent new/shimmer bit: the
created-then-equipped controls still carry `entry.2 = 1`, and every later
client key hit across durable captures is the known `0x0193 <runtime-key> 00`
equip/apply shape. Treat `entry.2` as selected-reference/acquisition-present
state until UI proof or a true hover-only capture isolates the real clear.

The May 29 settings and gameplay captures reinforce that these row bodies are
small schema-directed deltas, not protobuf messages. A helmet toggle produced
small p0 `0x30d274d2` and p4 `0xb5df2907`/`0xeb4b8439` row deltas, while
Cosmodrome progression repeatedly touched p0/p4 rows such as
`0x60000019d42416a9` and created runtime item row `0x60000019d4579372` for
Khvostov pickup. These are good differential seeds, but field-level generation
still depends on decoding the underlying schema paths rather than copying raw
byte offsets.

## Khvostov Runtime Item Row

The vault demo that rendered on hardware used the captured weapon runtime key
`0x60000019d4579372`. The associated initial inventory row is the 155-byte p4
child `0x0eb6ac38` from `captures/ps3/traffic/20260609-154432`, not a row sent
during the vault-open interaction. The vault interaction itself sends compact
container deltas in `b5df2907`/`eb4b8439`.

On the June 9 capture, character selection is a generated `0x0a` request with
token `0x01f8` and selected-character key `0x200000000ef35ec8`
(`frame_order=152`, context `10`). The inventory/arsenal definitions arrive
immediately after as server `0x7b` `record-list` context `2`
(`frame_order=153`), parent type `4`, parent key `0x4000000007bad13f`,
sequence `0x62`. That push has twenty 155-byte `0x0eb6ac38` runtime item rows,
plus `b5df2907` and a 20,416-byte `eb4b8439` selected-character summary. The
server then sends the normal generated completion `0x0b`
`00 c8 01 f8 18 00 00 06 20` (`frame_order=170`).

The same login also has an earlier generated `0x0b` response to token `0x00ce`
(`frame_order=116`, context `5`, length `4177`) before character selection.
That roster/loadout summary references the equipped primary item key
`0x60000019d4484597`, but it does not carry the Khvostov backpack item key
`0x60000019d4579372`. For adding arbitrary inventory on character load, treat
the `0x01f8`-triggered `0x7b` context `2` push as the primary source of truth;
update the `0x00ce` summary only if the new item must affect the pre-select
roster/loadout preview.

Decoding the 155-byte item row with handle `0x80801732` on the 1.24 ELF decodes
the leading fixed fields as runtime state, not visible weapon stats:

- `root.0 = 0x60000019d4579372`, the runtime item instance key, bit-packed with
  a presence bit at the start of the body.
- `root.2` decodes small state-like values `1`, `1`, and `0`.
- `root.3` decodes signed value `3598` from raw `0x8e0e`; this same `0x8e0e`
  appears in the gun vault-transfer request tail. Package inspection also finds
  a matching candidate globals row `0x80aa8e0e`
  (`ps3_globals_0154_0.pkg`, package `0x0154`, entry/index `0x0e0e`/`3598`).
  Treat this as a BAP item-kind/static-definition control value, not an
  attack/stat value and not a public plug hash. Later static RE shows the hot
  item-card tables consume smaller normalized selectors, so raw `0x8e0e` and
  decoded `0x0e0e` are not themselves the late table indices.
- The same compact `0x8e0e` also appears in bit-packed item-reference fields
  inside p4 `b5df2907` and `eb4b8439` container/summary rows, immediately before
  runtime item key `0x60000019d4579372`. These references are separate from the
  primary `0x0eb6ac38` runtime row field and must be kept coherent when probing
  adjacent item-kind values.
- In the initial `0x01f8` selected-character `eb4b8439` body, the Khvostov
  reference is non-byte-aligned at bit `0x433e`; the compact kind `0x8e0e`
  starts 17 bits before the 64-bit runtime key. The equipped/other primary
  weapon candidate is `0x60000019d4484597`, compact kind `0x8e17`, with the
  same shape at bit `0x43f3`.
- RPCS3 inventory probes on 2026-06-11 confirm these fields control actual
  item identity, not just plug/socket metadata. Rewriting only the backpack
  Khvostov runtime key `0x60000019d4579372` from `0x8e0e` to `0x8e17` did not
  change the visible equipped primary icon. Rewriting the equipped primary key
  `0x60000019d4484597` from `0x8e17` to `0x8e0e`, including the matching
  `eb4b8439` reference at bit `0x43e2`, changed the visible character-screen
  primary weapon from `MARSHAL-A` to `KHVOSTOV 7G-02`. Both cards rendered
  normal weapon names, descriptions, stats, and magazine values, so this is an
  item-identity rewrite rather than a plug/socket corruption. The server flag
  shape for that proof was:
  `-bap-demo-character-item-target-key 0x60000019d4484597
  -bap-demo-character-item-source-kind 0x8e17
  -bap-demo-character-item-kind 0x8e0e
  -bap-demo-character-item-rewrite-mode coherent`.
- Later decoded values are mostly zero/default/sentinel-like values such as
  `-1`, `0xfd`, `0xfb`, and `0xf7`. The current decoder still leaves trailing
  generated/repeated bits undecoded.

The visible Khvostov stats reported from the UI, attack `5`, magazine `25`,
rate of fire about `60`, impact `20`, range `10`, stability `30`, and reload
`50`, do not line up as byte-aligned or common biased integer fields in the
captured item row or the replayed `b5df2907`/`eb4b8439` vault deltas. The only
byte-aligned match in the item row is `0x1e` at offset `0x10`, but every
`0x0eb6ac38` row in the same inventory snapshot has that same byte, so it is
not Khvostov-specific stability.

Package-side inspection gives the current static-definition path:

- Public/API Khvostov hash `481987224`/`0x1cba8a98` appears in investment row
  `0x80a5e02f`: `ps3_investment_globals_012f_0.pkg`, package `0x012f`, entry
  `0x002f`, ref/class `0x80801806`, size `0x1da`.
- A wire-artifact scan of `captures/ps3/traffic/20260609-154432` found no
  `0x1cba8a98`, `0x80a5e02f`, or full `0x80aa8e0e` match in decoded BAP,
  Demonware, or HTTPS data. The public hash appears to be package/investment
  metadata, not a value directly carried in the captured vault traffic.
- The same public hash is indexed by `0x80a58051` at offset `0x9434`, adjacent
  to tag `0x80a5e02f`, so `0x80a5e02f` is the likely Khvostov investment item
  definition row.
- The tail of `0x80a5e02f` contains key/value stat-like pairs:
  `0x0b=20`, `0x0c=80`, `0x0d=20`, `0x11=34`, `0x13=40`, `0x16=30`,
  `0x14=30`, `0x15=30`, `0x19=50`, and `0x1a=70`. These are closer to static
  investment/display stats than anything in the runtime item row, but the UI's
  displayed/normalized bars are not yet mapped to these fields.
- Tiger tag `0x80aa8de6` in `ps3_globals_0154_0.pkg` references
  `0x80aa8e0e` inline at offset `0x1c8`, but no direct package-row link from
  `0x80a5e02f` to `0x80aa8e0e` has been found yet.

The current ID translation model is therefore:

1. Public/API weapon hash or known name maps into investment data. For Khvostov
   7G-02, public hash `0x1cba8a98` maps through index row `0x80a58051` to
   investment tag `0x80a5e02f`; the same hash appears at offset `0x20` inside
   `0x80a5e02f`. In the base RPCS3 package set
   `USRDIR/packages/ps3_investment_globals_012c_0.pkg`, `0x80a58051` has
   `(public_hash, zero, investment_tag)` tuples beginning at offset `0x20`; the
   Khvostov tuple is at offset `0x9434`:
   `1cba8a98 00000000 80a5e02f`. Row `0x80a58060` is a public-hash list; the
   same public hash is at offset `0x2a60`, index `0x0a90`.
2. BAP runtime item rows and selected-character references carry a separate
   compact kind integer. For Khvostov, raw `0x8e0e` decodes to `0x0e0e`, and
   observed non-sentinel values have matching candidate globals rows such as
   `0x80aa8e0e` in package `0x0154`/entry `0x0e0e`. That row is useful static
   correlation, but not yet proven to be the resolver from public investment
   definitions, and later item-card tables do not index by this raw/decoded
   value directly.
3. The investment row `0x80a5e02f`
   (`USRDIR/packages/ps3_investment_globals_012f_0.pkg`) carries public list
   index `0x0a90` packed as `0a901600` at offset `0x9c`, but does not embed raw
   compact kind `0x8e0e`, compact tag `0x80aa8e0e`, or neighbor tag
   `0x80aa8de6`.
4. A targeted base-package scan over `0x012c`, `0x012f`, and `0x0154` for
   `1cba8a98`, `0a901600`, `80a5e02f`, and `80aa8e0e` found only the expected
   public-hash/index/investment hits and the expected `0x80aa8e0e` hit in
   neighboring globals row `0x80aa8de6` at offset `0x1c8`. It did not find a
   direct full-tag bridge from the public investment row to the compact kind
   row.
5. A later Docker-backed bounded co-occurrence scan over the known relevant
   package families `0x012c`, `0x012e`, `0x012f`, and `0x0154` found exactly
   one row carrying at least two of the known public/investment/compact tags:
   `0x80a58051`, with Khvostov/Marshal-A public hashes and investment tags.
   The row did not carry either compact tag, and no compact/public bridge row
   appeared in that bounded package set.

Charm/QuickTag package-name resolver evidence changes the interpretation of
the `0x80a58051` tuple index, but not the compact-kind conclusion. Charm's
`delta/EOF` branch builds `public_hash -> item_index -> InventoryItem` from the
inventory item map, then resolves `GetItemName()` through an item-index-aligned
string-row map and `StringIndexReference` localized strings. In the local TTK
package set, the matching class refs are:

- `0x80a58051`, ref/class `0x80801933`: 3181-entry public/API hash to
  investment item tag map.
- `0x80a5801a`, ref/class `0x808034c7`: 3181-entry item string-row map aligned
  by the same index.
- `0x80803484` rows: per-item string rows carrying name/type/flavor localized
  string references.

Known controls line up through these tables:

- Marshal-A: public hash `0x6873ae9c`, index `2008`, item definition
  `0x80a5dbb0`, string row `0x80a5d2d6`.
- Gjallarhorn: public hash `0x4bf4be3f`, index `2075`, item definition
  `0x80a5dbf3`, string row `0x80a5ceac`.
- Khvostov 7G-02: public hash `0x1cba8a98`, index `3159`, item definition
  `0x80a5e02f`, string row `0x80a5d2cd`.

QuickTag's localized-string scan confirms those string rows contain the
expected names. Exact name disambiguation requires the localized
bank/container discriminator in the row because D1 reuses the same string hash
across many item-string containers. Confirmed containers are Khvostov
`0x80a584fe`, Marshal-A `0x80a584fc`, and Gjallarhorn `0x80a58492`.

Therefore package-side name/type/flavor string-row references are statically
tractable once we have a public hash or item index. Rendering those references
to English still requires localized string bank/container resolution, which
Charm/QuickTag already demonstrates. The BAP compact kind is also now statically
resolvable for the active 1.24 package set through the investment manager's kind
table `0x80a5f241`.

The installed RPCS3 content has base packages under `USRDIR/packages` and
update packages under `USRDIR/a0000001/packages`. For this ID mapping, the base
set is the useful source: the update package `0x80a58051` is a different
type-`0x01` row and is not the public hash index.

Additional 2026-06-11 catalog checks across tracked decrypted BAP captures found
23 distinct `0x0eb6ac38` runtime item-row compact values so far. The older
observation that nontrivial values often have candidate `0x80aa0000 |
compact_kind` rows in `ps3_globals_0154_0.pkg` remains useful as a correlation,
but the static resolver is the active manager table:

- `0x001d0b68` resolves investment manager root `0x80a58000`, reads
  `root+0x144`, and returns/caches tag `0x80a5f241`.
- `0x001cca50` indexes `0x80a5f241` as 12-byte entries
  `(public_hash, zero, investment_item_row_tag)`.
- entry index `idx` maps to raw BAP kind `idx | 0x8000`.

Examples from extracted/live `0x80a5f241`:

- Khvostov: decoded index `0x0e0e`, raw `0x8e0e`, public hash `0x1cba8a98`,
  row tag `0x80a61be2`.
- Gjallarhorn: decoded index `0x0825`, raw `0x8825`, public hash
  `0x4bf4be3f`, row tag `0x80a615f8`.
- Public hash `0x6873ae9c` resolves to decoded index `0x07e1`, raw `0x87e1`,
  row tag `0x80a615b4`; this conflicts with the older empirical `0x8e17`
  Marshal-A label and should be reconciled.

In practice this means item control on the wire should use
`0x80a5f241` for public-hash/name to raw-kind resolution, then write that raw
16-bit value to `root.3` and matching selected-character/container references.
Do not substitute Bungie plug/socket hashes or public
`DestinyInventoryItemDefinition.hash` values into `root.3`. The public manifest
definition hash is the static API label/investment ID space; it must first be
looked up in the active kind table.

Additional 2026-06-11 resolver checks denied three specific shortcuts:

- `0x80a58051` tuple index is the ordinal in the `0x80801806` investment-item
  class. It matches known public/investment row order, not the packet compact
  kind.
- Investment row offset `0x9c` points into public-list/presentation data. It
  resolves cleanly back to the public hash for Khvostov and Gjallarhorn, but
  not for Marshal-A, and it does not correlate with `0x8e0e`/`0x8e17`.
- Known Khvostov and Marshal-A investment rows do not contain their raw compact
  kinds or full `0x80aa....` compact tags in either endian. That negative
  result is expected now: the active `0x80a5f241` table is the compact-kind
  resolver, not the investment row payload.
- Investment row offsets `0x100/0x104` are descriptor/subtype-like pairs, not
  compact IDs. Controls:
  - Khvostov: `05001c2d`/`06001c2e`
  - Marshal-A: `05001c13`/`06001c14`
  - Gjallarhorn: `05000fd3`/`06000fd4`
  The `0x150` stat tail also parses as public/investment-side item data
  (Gjallarhorn includes `0x0f=0x64`, `0x13=0x64`, `0x1a=0x50`). A package
  co-occurrence scan over `0x012e`, `0x012f`, and `0x0154..0x0156` found those
  subtype pairs only in investment rows, not in rows that bridge to compact
  tags.

`tools/dump_item_definition_tables.py` is the current read-only runtime helper
for this resolver work; run it against RPCS3/PINE while the character inventory
or item-card UI is open to dump the loaded entries for compact kinds such as
`0x8e0e` and `0x8e17`. The helper also has `--scan-tables` for bounded scans of
nearby manager/cache pointer blocks when the statically identified `+8` cache
slot is zero. These table caches are UI-state sensitive: after the local replay
session disconnects and the client displays `weasel`, `DAT_01ab5150` and the
metadata slot can be zeroed, so zero roots after disconnect are not evidence
against the table-index model.

Raw RE of the v1.24 client item-card path gives the current best model for the
compact value while also limiting what we can claim. The code around
`0x0046bae8` materializes package descriptors from fields already present on the
item object and then calls generic descriptor/UI helpers. This does not show
how a public hash/name becomes that kind. The former association of
`0x002a2fc8` with normalized item selectors is withdrawn: the active 1.24
service/table join identifies that function as an Activity-node lookup below.
This still makes `0x8e0e` a client wire value whose decoded/package-entry value
is `0x0e0e`. Candidate rows such as `0x80aa8e0e` remain useful static
correlations, but public hash/name to raw-wire-kind resolution should now use
the active `0x80a5f241` table.
The sibling metadata paths remain useful runtime evidence, but their earlier
raw-kind interpretation is superseded by the static checks below. `0x002a66dc`
indexes a manager-derived metadata table with 0x18-byte entries after the item
has already been normalized into a small selector. Runtime table dumps should
therefore inspect the manager row and cached table tags while the item UI is
open, but direct static payload searches in the child metadata rows are not the
public/investment-to-raw-kind bridge.

The active 1.24 qualification resolves `0x80a58000 +0x20` to `0x80a5f21a`,
a 338-entry Activity UI table. `0x002a2fc8` uses the same signed-short selector
for that row and the native Activity-node table `0x80a60d9f`. Its vfunc `+0x188`
belongs to the service at `[0x01897cf0]`, whose constructor installs vtable
`0x013e6478`; it is not an item-kind normalization call. `0x002a3354` uses the
native node byte `+0x5a` to select an Activity-type row in `0x80a5f21c`.
Independent public Activity definitions match 334 of the 338 type hashes.
Selector 260 is First Firewall (`0x3bf1dac0`); selector 272 is Dreadnaught
(`0xbe2a2b4d`). Historical `0x80a58003` and nearby metadata annotations do not
establish the namespace of this active function. See
`progress_logs/2026-10-26-visual-semantics/equipment/re-account-offers-001/active-recipient008.json`.

The separate `0x002a65f8`/`0x002a66dc` family and item/card tuple builders need
their own typed joins. Neither raw `0x8e0e` nor decoded `0x0e0e` should be
passed to an unrelated small table merely because it shares the manager root.

The helper family resolves several static children from the same root: `+0x48`
for the byte selector path used by `0x002a3980`, `+0x170` for the halfword path
used by `0x002a6474`, `+0x178` for a nearby sibling table, `+0x188` for another
byte-selector sibling, and `+0x190` for the 0x18-byte metadata path used by
`0x002a66dc`. These are package-row sources cached under `DAT_01ab5150`, not
arrays synthesized from the BAP payload.

The BAP schema for token `0x0eb6ac38` also supports that split. Handle
`0x80801732` field `root.3` is only a presence-gated signed 16-bit field at row
offset `0x28`, with field tag `0x0b`. The schema describes how to decode the
wire compact kind; it does not attach the public-name or item-card table
resolver.

A stricter package scan also failed to find a simple static bridge row. The
temporary `scan_item_bridge_pairs` helper checked 34,963 rows across
`ps3_investment_globals_012c/012e/012f` and `ps3_globals_0151/0154` for fixed
local byte relationships shared by known weapons between compact kinds
(`0x8e0c..0x8e10`, `0x8e17`) and their public indices, public hashes, or
investment tags. It returned `rows=0`, ruling out the obvious
co-located-table shape in those package families.
`tools/dump_item_definition_tables.py` still has `--scan-kind-range` plus
`--search-word`/`--search-bytes` as diagnostics for loaded UI rows. Use
`tools/item_kind_catalog.py --kind-table-row <extracted-0x80a5f241-row>` for
the raw BAP kind resolver; runtime table dumps are for later presentation
selectors, not for deriving `root.3`.

The card path also uses `0x002a66dc`, a sibling lookup that indexes another
manager-derived table by the same normalized selector with 0x18-byte entries.
Callers around `0x0046ee3c` and `0x0046f560` take word 0 from that entry and
resolve it through the global resolver before filling item-card/UI metadata.
That second-stage metadata lookup reinforces that the raw BAP compact kind has
already been converted into client item metadata state by this point; it is not
evidence that raw `0x8e0e` directly indexes the table.

Follow-up package graph check:

- `0x80a58002` is a public-facing Khvostov definition-like row: it starts with
  public hash `0x1cba8a98` and appears in older Stage19 memory logs as the
  active investment row for that hash. It references child rows
  `0x80a583c5..0x80a583d2` but does not contain `0x80a5e02f`, `0x8e0e`, or
  `0x80aa8e0e`.
- The `0x80a58002` child rows are `0x808022ff` rows that point onward to
  `0x8080035a` and type-`0x80` investment/stat/perk-like rows. A bounded
  two-level extraction of that subgraph found no `0x8e0e`, `0x80aa8e0e`,
  `0x80a5e02f`, `0x8e17`, `0x80aa8e17`, or `0x80a5dbb0` occurrence.
- This reinforces that many public definition/investment graph rows are
  separate from late presentation metadata. The current practical resolver is
  static: extract active table `0x80a5f241` and run
  `tools/item_kind_catalog.py --kind-table-row <row> --lookup-public-hash ...`.
- Ghidra/raw-ELF checks did not find `0x80aa8e0e`, `0x80aa8e17`,
  `0x80a5e02f`, `0x80a5dbb0`, or the corresponding public hashes as
  straightforward constants, and there is no obvious aligned `lis *,0x80aa`
  construction for `0x80aa0000 | compact_kind`. Treat that as negative evidence
  against a trivial static bridge, not as proof that no dynamic resolver exists.
- A targeted decompressed-package scan over raw-hit packages
  `0x025c`, `0x0270`, `0x029b`, `0x02bb`, and `0x03f0` found only separated
  evidence:
  - `0x80cb82e9` contains Marshal compact tag `0x80aa8e17` at offset `0x2dc`
    and no Marshal public hash or investment tag.
  - `0x80ce1ca6` contains Khvostov compact tag `0x80aa8e0e` at offset
    `0x1c8` and no Khvostov public hash or investment tag.
  - Large destination/activity rows `0x80d36a30`, `0x80d76ebd`, and
    `0x80fe1f10` contain isolated public/investment-side IDs, but no
  `0x80aa8e0e` or `0x80aa8e17` candidate globals tags.
  This strengthens the current split model: public/investment IDs and BAP
  compact item-kind tags are used in different static row families, and the
  missing bridge is not an obvious co-located full-tag reference in these
  packages.
- A direct Khvostov-vs-Marshal investment-row diff also failed to expose a
  compact-kind-sized bridge. The two rows are both `0x80801806`, size `0x1da`;
  they differ at public hash, public-list index (`0a901600` for Khvostov,
  `0a770500` for Marshal-A), a few stat/perk-like bytes, and tail values
  `0x018c`/`0x018f`. Neither row contains raw compact kinds `0x8e0e`/`0x8e17`
  or candidate globals tags `0x80aa8e0e`/`0x80aa8e17`. Targeted searches for the
  list-index fields found expected investment/index rows plus incidental
  `gear_weapons`/large asset payload hits, not a row that joins list index to
  the BAP compact kind or normalized selector.
- The runtime metadata-table probe produced another package-side lead, but the
  older raw-index interpretation is superseded. Static row `0x80a58003`
  (`ps3_investment_globals_012c_0.pkg`, ref/class `0x808034a4`) contains
  alternating zero/tag words. The useful item-card selector slots are Khvostov
  metadata tag `0x80a58086` at slot `0x39` and Marshal-A metadata tag
  `0x80a58088` at slot `0x3d`. The tags are
  `ps3_investment_globals_012c_0.pkg` rows with reference/class `0x808034cf`.
- Extracted `0x80a58086` and `0x80a58088` payloads still do not contain either
  public hash, either investment tag, or either compact globals tag. They point
  onward to `0x80a58527`/`0x80a58529`, whose extracted payloads differ mainly
  by repeated float-like values (`0x41b00000` versus `0x41e00000`) and likewise
  do not contain public or compact identifiers. Treat these as UI/stat/tuning
  metadata rows, not the missing public-hash-to-compact-kind resolver.
- A strict decompressed co-occurrence scan over the known package families
  `0x012c`, `0x012e`, `0x012f`, and `0x0154` found exactly two joining rows:
  `0x80a58003`, which joins only the Khvostov/Marshal runtime metadata tags,
  and `0x80a58051`, which joins only the public hashes and investment tags.
  No row in those families joins public/investment IDs with runtime
  metadata/compact IDs.
- A follow-up byte-order check over the same package families also found
  `rows=0` for public hash or investment tag paired with the full compact tags
  `0x80aa8e0e`/`0x80aa8e17`, including little-endian variants. This rules out a
  simple missed-endian co-occurrence for the known Khvostov and Marshal-A
  bridge.
- A package-wide search found Gjallarhorn public hash `0x4bf4be3f` in
  `ps3_globals_0151_0.pkg` row `0x80aa3d57`, ref/class `0x80800659`, and in
  the paired investment-side row `0x80a5804a`. The two rows have matching
  hash-table entries whose offset-like fields differ by a fixed relocation
  (`0x8960`), but known control hashes for Khvostov and Marshal-A do not appear
  in the globals row and neither row contains the known compact tags. Treat
  `0x80aa3d57`/`0x80a5804a` as public-definition/cache rows, not as the
  compact-kind resolver.
- Package-`0x0154` scans for Gjallarhorn descriptor/stat constants and for raw
  `8e0e`/`8e17` bytes are too noisy to identify item kinds. Descriptor pairs
  and stat values hit many unrelated rows; raw two-byte compact values occur in
  large content rows. Without the runtime table shape, those byte hits are not
  actionable compact-kind candidates.
- Do not use the current speculative Gjallarhorn candidates as equip IDs:
  `0x92dc` was derived only from a metadata-row spacing coincidence and has no
  `0x80aa92dc` compact globals row, while `0x9fb7` only shares a package
  ref/class neighborhood with Marshal-A and has no public-hash/investment
  co-location evidence. Runtime RPCS3 probes on 2026-06-11 also rejected
  `0x9fb7`, `0x9fd3`, `0x9fd4`, `0x92dc`, `0x8e5a`, and `0xbd57` as
  Gjallarhorn equip IDs. The descriptor lows `0x9fd3`/`0x9fd4` and weak
  neighbor `0x9fb7` render blank/loading primary slots, `0x92dc` renders a
  green placeholder-like icon, `0x8e5a` renders an armor/helmet-looking icon in
  the primary slot, and `0xbd57` renders a corrupted placeholder/loading item.
  Follow-up probes also rejected the corrected raw descriptor-low forms
  `0x8fd3`/`0x8fd4` and weak public-list-index candidate `0x84eb`: `0x8fd3`
  rendered Taroudant Type 0 leg armor with 12 defense in the primary weapon
  slot, `0x8fd4` rendered another armor-looking item, and `0x84eb` changed the
  slot/model but still did not render Gjallarhorn.
  The only proven equip-kind values remain empirical compact kinds observed in
  BAP item rows, such as `0x8e0e` for Khvostov and `0x8e17` for Marshal-A.

## June 1 Tower Launch-Tail Decode

The derived solo Tower branch
`captures/ps3/traffic/20260601-195044/decrypted/decrypted_bap_solo_tower_branch.jsonl`
exposes four deferred post-`0x11` main-connection `0x7b` frames, contexts
`32` through `35`. Hardware bisection showed that replaying any non-empty
tested subset at the activity selected-account marker quickly produces a main
`0xab` status report containing `NO CONNECTION`. Decoding those frames through
the static v1.24 schema gives a clearer reason: they are semantic state
transitions, not passive launch metadata.

Current token-to-schema mappings for this branch:

| Child token | Key | Schema handle | Current role |
| --- | --- | --- | --- |
| `0xe274e8af` | `0x200000000ef35ec8` | `0x80801810` | Compact selected-character/activity state row. |
| `0xeb4b8439` | `0x200000000ef35ec8` | `0x80801743 -> 0x80801714` | Broad selected-character/activity row. |
| `0xb5df2907` | `0x4000000007bad13f` | `0x80801803 -> 0x808018c7` | Broad account/root state row. |

Important decoded deltas:

| Context | Decoded effect |
| --- | --- |
| `ctx32` | Type-2 `0xe274e8af` body `600040`: field `1`, row offset `0x0a`, signed/bias-`0x8000` value `1`. Earlier/later siblings set the same field to `-1` with body `5fffc0`. |
| `ctx33` | Type-4 `0xeb4b8439` body updates field `6` under `0x80801714`: nested values `1`, `-1`, `-1`, `0`, and `0xf1346a31cbca`; it also updates field `10` under `0x80801936` with value `0x1399`. |
| `ctx34` | Type-4 `0xb5df2907` body updates account-root fields `23`, `24`, and `25`, including nested u64 values `0x1db1ff934745d6a1` and `0x818000789a3518e5`, plus field `25` value `0xca000000`. |
| `ctx35` | Type-4 `0xb5df2907` body updates only account-root field `25` with value `0x0f9cb8d7`. |

Decoder caveat: type ids `2`, `10`, and `11` are not completely modeled yet.
The early scalar values above are still useful because they occur before those
undecoded tails or in independently consumed fields.

The v1.24 `0x7b` child apply path at `FUN_0047dc04` accepts a decoded row,
verifies the row key through the path around `0x0047df74`, then emits internal
notifications: event `0x0a` on row update and sometimes event `0x0b` after
`FUN_00478e14` reports a secondary condition. Therefore a valid row delta can
still be dangerous if replayed at the wrong activity state. The current Tower
interpretation is that these launch-tail frames tell the client that an
activity/session state transition has completed; if the matching activity or
world-side state is absent, the client immediately reports `NO CONNECTION`.

## Venus Post-Director Activity-Preparation Mirrors

The retail Venus capture has two non-empty `0x7b` deltas immediately after the
third generated `0x02be` request/response boundary:

| Frame order / context | Parent | Child | Body |
| --- | --- | --- | --- |
| `13798 / 70` | type `2`, key `0x4000000007bad13f`, sequence `0x0b` | token `0xe274e8af`, selected key `0x200000000ef35ec8` | `0e020104` |
| `13799 / 71` | type `4`, same parent key, sequence `0x31` | token `0xeb4b8439`, same selected key | `01780804100000` |

The two child bodies look unrelated at the byte level, but static schema
decoding shows that both update the same nested schemas and the same four-value
tuple.

Compact path:

```text
0x80801810 root.4
  -> 0x808018db root.4.0
    -> 0x808018e5 values (0, 0, 2, 1)
```

Broad selected-row path:

```text
0x80801743 root.0.7.1.0
  -> 0x808018db root.0.7.1.0.0
    -> 0x808018e5 values (0, 0, 2, 1)
```

The shared leaf schema `0x808018e5` has four fields in a four-byte decoded row:
two eight-bit biased values that decode to zero, one three-bit value `2`, and
one generated/ref five-bit value `1`. Its parent `0x808018db` is a 12-byte row
with the leaf at `+0x04`, an optional 32-bit-like field at `+0x08`, and an
optional generated/ref byte-like field.

The exact enum names are not proven, so call this the **activity-preparation
phase tuple** rather than inventing meanings for `(0,0,2,1)`. What is proven is
that the server sends the same logical state through both a compact selected
row and a nested broad selected-character/activity row. They form a coherent
snapshot/delta pair, not two arbitrary launch-tail blobs.

The current Venus world-mission path omits both frames because replaying them
without the matching local connection state produces client `0xab NO
CONNECTION`. The failure is therefore evidence that the tuple participates in
an activity/world connection transition. A correct local implementation must
project the same logical phase consistently into both schema paths and release
it only after the corresponding activity session, membership, and authority
state is committed.

## Useful References

- `tools/resolve_bap7b_descriptors.py`: static/live schema resolver and field
  dumper.
- `tools/decode_bap_schema_bits.py`: static-ELF decoder for individual `0x7b`
  child bitstreams. Useful for turning a captured child token/body into schema
  field paths and scalar values.
- `tools/diff_bap_capture.py`: decrypted-capture normalizer, timeline, and
  generated-request exchange viewer for May 28/29 PS3 differential analysis.
- `internal/bap/resource.go`: Go model and serializer for the outer `0x7b`
  parent/child resource-list envelope.
- `internal/bap/schema_bits.go`: Go MSB-first bit reader/writer for schema
  child bodies.
- `internal/bap/server.go`: historical synthetic bit writers and accepted body
  constructors, especially the MSB-first `msbBitWriter`.
- `notes/bap-packet-map.md`: current v1.24 packet map, runtime flow, and
  character-select field findings.
- `progress_logs/packet-re-20260528.md`: detailed 2026-05-28 RE/run history
  behind the concise packet map.

## September 10: story sensed values and incidents

`v2/internal/bap/story_decode.go` now provides bounded full-message decoders for
family-4 C06 reports and the C12 incident envelope. See
`notes/story-mission-survey.md` for the field layout and capture-backed tests.
The native schema dispatcher at `0x00e30738` uses table `0x01898778`;
type-34's descriptor points to `0x00e45604`. Runtime `**0x018f0b88` resolves
`80800046` (optional schema handle), followed by the selected dynamic schema.
For the 78-byte Ghost report, two dynamic values occupy bits 198–584; the
32-bit sensed sequence follows at bit 585, then the end flag and zero padding.

C12's schema `8080097d` resolves through `0x018dedc4 -> 0x01aabbf0` in the
observed runtime. Its event IDs are 12 bits, not byte-aligned uint16s. A
zero-count non-array wrapper in the descriptor contributes no wire presence
bit; adding one was the source of the earlier generic-decoder misalignment.
Event-specific payload bytes still require separate schemas/semantics.

C06 schema-state spans flatten top-level repeated field groups. A fixed array
reuses its descriptor fields for every repetition; flattened span indices are
not descriptor indices. The native ordinary Echo Campus packet contains three
family27/schema8080077e reports, each repeating one scalar twice. The decoder
retains both values and rejects truncated framing; the independent client
fixture and provenance are in
`v2/internal/bap/testdata/echo_campus_c06_initial.json`.

## Initial public-host identity and authority

C15's outer presence bit precedes `80800c56`. Its optional identity child
`80800b1f` has nine presence-tagged fields: a 4-bit scalar, a fixed 128-byte
array, four 64-bit scalars, two 32-bit scalars, and a fixed 8-byte array.
The arrays have no count prefix. Preserve their raw encoded bytes when
round-tripping; the locator array's signed-byte encoding is distinct from
plain ASCII. The smaller handoff deltas commonly contain only fields 4/5,
but limiting the decoder to those loses initial peer reports.

In `captures/rpcs3/analysis/20260911-collection/shore-host-initial-state.json`,
the full identity and current48/requested88 share one packet. Requested peer
role1 has its 78-byte record and owner0; the next small delta supplies role2
and the assigned owner. Static decoding at bit1 consumes3014 of3016bits,
leaving two zero padding bits. Go and Python readers now accept this complete
identity shape while still rejecting unsupported goal tails. This is wire
framing evidence; it does not by itself prove a completed destination load.

### Token-derived character gameplay schema (September12 correction)

Static token descriptors distinguish `30d274d2`→`808017fd`
(root`01161f3c`) from card token`7d473c17`→`80801954`
(root`011c99b0`). Their shared prefix does not make them interchangeable.
The intro gun-grant frame1201 decodes to980bits plus4 padding with the
former. Its field3.6 is the20-entry gameplay equipment array; slot6
contains key60000019d4579372/kind8e0e. The decoder's new `--token`
option resolves and validates the embedded static codec instead of
requiring a guessed handle.


## September15: stored equipment gameplay stat vectors

World808017fd build fields13/14/15 contain16 signed8-index/signed32-value
pairs for the primary/special/heavy weapon. Empty entries use index-1,value0.
The active package item's80801806 component0x20 references8080178b and its
counted8080190c array of8-byte entries. These are raw gameplay inputs; public
API display stats are interpolated and cannot be copied into this vector.
Khvostov80a61be2/public1cba8a98 has12 non-Light entries, exactly matching the
hardware `guardian-grant-p0` fixture after stored Attack is applied at index11.
Raw stat23=32 yields a25-round magazine; omission yielded12 in RPCS3.
Native talent properties also contain80804628 signed16 passive perk indices;
Khvostov's active intrinsic contributes417 to build field9. The current server
uses package definitions plus owned equipment/talents for these fields.
Generators: `tools/generate_gameplay_weapon_stats.py` and
`tools/generate_import_talent_catalog.py`. Additional talent-stat arithmetic and
full aggregate character attributes remain unimplemented.

## Actor sensed optional array cardinality

Native `808047ac` (root`0115ebf8`), nested at actor sensed
`808005d9.4`→`808015df.0`, is four optional31-bit scalars. Its descriptor declares
capacity4, element strides4/4, field count1 and total stride16. Treating it as a
single scalar shifts later actor fields and the sensed sequence. Full974-bit
May28 Guardian and independent June16 Tower initializations demonstrate the
boundary: old metadata stopped at808bits; the complete schema consumes974.

`internal/bapwire/schema.json` and the structural optional-u31-array recognition
in `tools/decode_bap_schema_bits.py` now agree. A bounded audit of the existing
exported one-field schemas found no other omission under that rule. Production
`DecodeStorySense` uses this metadata. Independent native-fixture tests preserve
four entries, the following enum/quantized fields, and the sequence boundary.
This correction is not established as the Guardian troop-drop cause.
See [offline audit evidence](../captures/rpcs3/analysis/20260927-offline-guardian-audit/README.md).

## Selected-account clock ownership

S04 native+190 is `ClockAnchorTicks`, installed by event1a through001d9774 /
001da358. S02 native+04 is `TickIntervalMilliseconds`, installed by event18
through001d9750 /001da7e0. The existing100ms sensor clock and its retained
high-water sequence supply both the join anchor and subsequent S05 sequence.
All61 admissions from eight independent retail runs have firstS05=anchor+1;
shared/rejoining worlds have retained anchors, so fresh9/10 is not a constant.
The exact successful S04 path forwards +190 through the registered provider and
event1a into clock+38. Valid matching-epoch S05 publications reanchor that same
clock before sensor decoding. Native getters add elapsed time using the interval
and retain nondecreasing caches; the anchor installer does not clear those
caches, so restoring a prior anchor alone is not proven clock restoration.
This is a source-qualified synchronization role, with no new cadence, timer UI
or daylight acceptance. See the
[bounded clock-anchor proof](../progress_logs/2026-10-26-visual-semantics/environment/clock-anchor058/proposal058.json).

Scoreboard808008d0+4460 is `ActivityClockReference{Ticks,WorldID}`. Native
00c17200 resolves the world ID and converts ticks using that world's interval.
This does not itself define gameplay start/pause policy. Existing mission
elapsed-clock updates use the same typed serializer; room references must
retain the original world ID across guest admission and promotion. Fresh story,
strike and cinematic admission starts the existing gameplay clock paused at zero
and names its admitted world. The complete initial scoreboard record now matches
11 admissions across six independent retail runs. Later sparse elapsed updates
retain that reference for resets; completion freezes at the persisted receipt
time. Reserved strike guests replace provisional identity with the host reference,
including host omission. Running social/patrol samples and publication scheduling
remain under causal audit; the zero policy does not apply to those worlds.
Evidence: `captures/ps3/analysis/peer-parity-20260929/native-role.txt` and
`admission-clock-corpus.json` in the same directory.
