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

## Useful References

- `tools/resolve_bap7b_descriptors.py`: static/live schema resolver and field
  dumper.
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
