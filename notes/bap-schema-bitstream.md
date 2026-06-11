# BAP Schema Bitstream Notes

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

## Scalar Values

Known scalar behavior:

- Integer payload bits are big-endian/MSB-first at the bit level.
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
| 0 | `0x08` | u64 | - | Visible race/species enum (`0=Human`, `1=Awoken`, `2=Exo`). |
| 1 | `0x0c` | nested | `0x808017fc` | Three byte-sized fields; visible role still unknown. |
| 2 | `0x30` | nested | `0x8080181a` | Compact appearance/customization-like block. |
| 3 | `0x68` | nested | `0x80801755` | First nested u32 is visible level. |
| 4 | `0x930` | nested | `0x80801855` | Equipment/resource-like nested block. |
| 5 | `0x84` | nested/ref | `0x80801923` | Hash/ref metadata; likely generated/repeated-like. |

The visible light/power values at `row+0x734` and `row+0x73c` do not appear as
direct fixed fields in this root. They likely come through generated/repeated
substructure handling or a cached decoded child path.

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

Decoding the 155-byte item row with handle `0x80801732` on the 1.24 ELF decodes
the leading fixed fields as runtime state, not visible weapon stats:

- `root.0 = 0x60000019d4579372`, the runtime item instance key, bit-packed with
  a presence bit at the start of the body.
- `root.2` decodes small state-like values `1`, `1`, and `0`.
- `root.3` decodes signed value `3598` from raw `0x8e0e`; this same `0x8e0e`
  appears in the gun vault-transfer request tail. Package inspection maps the
  same integer directly to Tiger tag `0x80aa8e0e`:
  `ps3_globals_0154_0.pkg`, package `0x0154`, entry/index `0x0e0e`/`3598`.
  Treat this as an item-kind/static-definition reference, not an attack/stat
  value.
- The same compact `0x8e0e` also appears in bit-packed item-reference fields
  inside p4 `b5df2907` and `eb4b8439` container/summary rows, immediately before
  runtime item key `0x60000019d4579372`. These references are separate from the
  primary `0x0eb6ac38` runtime row field and must be kept coherent when probing
  adjacent item-kind values.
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
