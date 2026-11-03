# BAP 0x7b Resource List

This note covers only encrypted server-to-client BAP packet id `0x7b`. The
outer packet is a structured resource-list envelope. Child bodies are
schema-directed MSB-first bitstreams, not protobuf messages and not raw decoded
row memory.

Primary evidence used here:

- `internal/bap/resource.go`: current parser/marshaler for the outer envelope.
- `internal/bap/demo_vault.go`: current vault/container replay builder and
  known bit-level mutations.
- `internal/bap/replay.go`: capture loader attaches `ResourceList` to real
  `0x7b` frames and rewrites structured keys/bit ranges through the parsed
  model.
- `internal/bap/resource_test.go` and `internal/bap/schema_bits_test.go`:
  round-trip capture coverage and MSB-first bit order.
- `notes/bap-packet-map.md`, `notes/bap-schema-bitstream.md`, and
  `notes/bap-structification-inventory.md`.
- `captures/ps3/traffic/20260529-003132/decrypted/decrypted_bap_with_20260527_login.jsonl`,
  `captures/ps3/traffic/20260601-195044/decrypted/decrypted_bap.jsonl`,
  `captures/ps3/traffic/20260601-195044/decrypted/decrypted_bap_solo_tower_branch.jsonl`,
  `captures/ps3/traffic/20260609-154432/decrypted/decrypted_bap.jsonl`, and
  `captures/ps3/analysis/bap7b-payloads/*.bin`.
- Ghidra MCP on `EBOOT.1.24.elf`: `FUN_005b4228`, `FUN_0047dcc8`, and
  `FUN_0047dbfc`.

## Outer Payload Layout

All integer fields in the envelope are big-endian. `internal/bap/resource.go`
uses the same layout for parse and marshal. Current Ghidra evidence agrees:
`FUN_005b4228` reads a 32-bit count at `0x005b4264..0x005b426c`, a `0xa8`-bit
parent header at `0x005b4364..0x005b4370`, a `0x80`-bit child header at
`0x005b4418..0x005b4420`, and skips `body_len << 3` bits at
`0x005b4424..0x005b443c` before applying the parent/children.

```text
u32be parent_count
for parent_count:
    u32be parent_type
    u64be parent_key
    u32be parent_sequence
    u8    parent_flags
    u32be child_count
    for child_count:
        u32be child_token
        u64be child_key
        u32be child_body_len
        byte[child_body_len] child_body
```

| Offset | Type | Field | Basis |
| --- | --- | --- | --- |
| `0x00` | `u32be` | `parent_count` | `ParseResourceListPayload` reads `binary.BigEndian.Uint32(payload[:4])`; Ghidra `FUN_005b4228` reads `0x20` bits before the parent loop. |
| `0x04` | repeated parent | `parents` | `resourceListParentHeaderLen = 21`; Ghidra reads `0xa8` bits per parent. |

Parent header, length `0x15` bytes:

| Parent offset | Type | Field | Basis |
| --- | --- | --- | --- |
| `+0x00` | `u32be` | `Type` | `resource.go` reads offset `0`; Ghidra passes this parent selector into `FUN_0047da18`, `FUN_005b40e8`, and `FUN_0047db90` from `FUN_005b4228`. `FUN_0047dcc8` compares the received parent type against parent slots at slot offset `+0x60`. |
| `+0x04` | `u64be` | `Key` | `resource.go` reads offset `4`; `FUN_0047dcc8` compares the received parent key against parent slots at slot offset `+0x80`. |
| `+0x0c` | `u32be` | `Sequence` | `resource.go` reads offset `12`; `demo_vault.go` tracks the latest sequence per `(Type, Key)` before sending synthetic vault rows. |
| `+0x10` | `u8` | `Flags` | `resource.go` reads one byte at offset `16`; captures show both snapshot-like `1` and delta `0` values. |
| `+0x11` | `u32be` | `ChildCount` | `resource.go` reads offset `17`; Ghidra stores the count from the parent header and loops child headers only when this value is positive. |

Child header, length `0x10` bytes:

| Child offset | Type | Field | Basis |
| --- | --- | --- | --- |
| `+0x00` | `u32be` | `Token` | `resource.go` reads offset `0`. `FUN_0047dcc8` passes `*puVar4` to `FUN_0047dbfc`; `FUN_0047dbfc` resolves candidate schemas through `*DAT_01896d50` and compares the metadata token word at resolved schema `+4` with this value. |
| `+0x04` | `u64be` | `Key` | `resource.go` reads offset `4`. `FUN_0047dcc8` stores `*(longlong *)(puVar4 + 1)`, searches existing rows by this value, allocates an empty-key row when absent, and compares the decoded row first qword against it near `0x0047df74`. |
| `+0x0c` | `u32be` | `BodyLen` | `resource.go` reads offset `12`; `FUN_005b4228` uses this word to skip the child body, and `FUN_0047dcc8` passes `puVar4[3]` to `FUN_00bee3a8` as the bitstream length. |
| `+0x10` | `byte[BodyLen]` | `Body` | `resource.go` preserves the raw bytes. `FUN_0047dcc8` initializes a bit reader with the body pointer and calls the schema decoder at `0x0047df64`. |

The exact current Go envelope already matches this:

```go
type ResourceList struct {
	Parents []ResourceParent
}

type ResourceParent struct {
	Type     uint32 // parent +0x00; Ghidra parent selector.
	Key      uint64 // parent +0x04; Ghidra parent key selector.
	Sequence uint32 // parent +0x0c; tracked by demo_vault.go.
	Flags    byte   // parent +0x10.
	Children []ResourceChild
}

type ResourceChild struct {
	Token uint32 // child +0x00; runtime token, not schema handle.
	Key   uint64 // child +0x04; keyed row identity.
	Body  []byte // child +0x10; schema bitstream or zero-length update.
}
```

## Client Decode Path

`FUN_005b4228` is the current recovered outer parser/dispatcher. After reading
all child headers and skipping their bodies, it calls:

- `FUN_0047da18` at `0x005b4498` for parent gate/sequence/snapshot handling.
- `FUN_005b40e8` at `0x005b44b8` when `child_count != 0`; this is the child
  handoff wrapper recorded by the runtime trace anchors.
- `FUN_0047db90` at `0x005b44d8` for parent finalization.

`FUN_0047dcc8` is the best recovered nonzero child applicator:

- It initializes the bit reader with `FUN_00bee3a8(..., body_ptr, body_len)`,
  where `body_len` is child header `+0x0c`.
- It scans parent slots by parent type and parent key before resolving a child
  schema class.
- It calls `FUN_0047dbfc(parent_registry, parent_type, child_token)` at
  `0x0047dda4`; failure reports error code `3`.
- It computes the child row stride from schema metadata, searches rows by the
  child key, and initializes an empty row when needed.
- It calls the generic schema decoder `FUN_001db1a8` at `0x0047df64`.
- It verifies `*(uint64*)decoded_row == child_key` at `0x0047df74`; mismatch
  reports error code `5`.
- It calls the new-row notification path at `0x0047dfa8` or the changed-row
  update path at `0x0047dfe0`.

`FUN_0047dbfc` proves that the child header token is a runtime token/checksum,
not the schema handle. It loops up to six candidate child classes, resolves
schema metadata through the schema registry, and compares the token word at
resolved schema `+4` to the incoming child token.

## Child Body Encoding

Child bodies are schema-directed MSB-first bitstreams:

- `notes/bap-schema-bitstream.md` records the current model: descriptor order,
  one-bit presence flags for presence-gated fields, nested schemas inlined
  recursively, scalar widths from schema entries, and biased signed-looking
  scalar encodings.
- `internal/bap/schema_bits_test.go` writes one presence bit plus `u64(1)` and
  expects `80 00 00 00 00 00 00 00 80`, proving bit 7 then bit 6 order inside
  each byte.
- `FUN_0047dcc8` routes the child body to the schema engine and then validates
  the decoded row key, so a syntactically decoded bitstream must still keep the
  header key and decoded key coherent.
- `tools/resolve_bap7b_descriptors.py` decodes the 1.24 inline schema layout:
  prefix `80800050 8080010a`, root handle/stride/bit span/tag span, and
  `0x28`-byte field entries at `root+0x20`.

Static schema anchor requested for this pass: handle `0x80801954` resolves to
root `0x011c99b0` in `.d1/ps3-capture/EBOOT.1.24.elf`. Resolver output reports
`fields=6`, `stride=0x940`, `bit_span=0x93a`, and `tag_span=0x2ac`.

| Field | Row offset | Type | Nested handle | Current role |
| --- | --- | --- | --- | --- |
| `0` | `0x00` | `u64` | - | Character key. |
| `1` | `0x08` | nested | `0x808017fc` | Identity byte fields. |
| `2` | `0x0c` | nested | `0x8080181a` | Appearance/customization block. |
| `3` | `0x30` | nested | `0x80801755` | Optional resource scalars; native meanings unqualified. |
| `4` | `0x68` | nested | `0x80801855` | Build with level/effective-rank/Light prefix. |
| `5` | `0x930` | nested | `0x80801923` | Separate trailing metadata. |

The [exact descriptor correction](../../progress_logs/2026-10-26-visual-semantics/environment/activity-times-source020/source-path020.json)
supersedes the earlier row-offset/role association. `80801755` is also selected
`80801714.field9/+3b98`; current server elapsed/Unix producers do not establish
its native units, playtime/history, level or visible role.

## High-Value Child Tokens

These are the high-value tokens observed in the current replay/capture set.
The body length sets combine the named packet extracts under
`captures/ps3/analysis/bap7b-payloads/`, `titan-light8`, and
`20260609-154432`.

| Token | Common parent | Common child key | Body lengths observed | Current role and schema evidence |
| --- | --- | --- | --- | --- |
| `0xb5df2907` | `p4 / 0x4000000007bad13f` | `0x4000000007bad13f` | `8`, `12`, `20`, `30`, `36`, `226`, `246`, `249`, `17222`, `17244` | Account/root/container summary. Vault/container transfers update this with `0xeb4b8439`. Decodes as wrapper handle `0x80801803` root `0x0117f324`, nested `0x808018c7` root `0x011e3bd8`; derived launch-tail contexts 34/35 decode fields 23, 24, and 25. |
| `0xeb4b8439` | `p4 / 0x4000000007bad13f` | `0x200000000ef35ec8` | `6`, `7`, `8`, `11`, `13`, `20`, `28`, `40`, `47`, `48`, `59`, `62`, `68`, `70`, `87`, `89`, `90`, `143`, `146`, `147`, `238`, `261`, `388`, `20416` | Broad selected-character/activity row. Decodes as wrapper handle `0x80801743` root `0x01189e10`, nested `0x80801714` root `0x011d7d7c`. Derived context 33 updates nested field 6 and field 10. |
| `0xe274e8af` | `p2 / 0x4000000007bad13f` | `0x200000000ef35ec8` | `3`, `4`, `5`, `8`, `39` | Compact selected-character/activity state row. Handle `0x80801810` root `0x01187eec`; body `600040` decodes field `root.1` at row offset `0x0a` to biased signed value `1`. |
| `0x30d274d2` | `p0 / 0x4000000007bad13f` | `0x200000000ef35ec8` | `50`, `119`, `1954` | Character/settings/gameplay snapshot and deltas. The 1954-byte bodies align with the visible character schema anchor `0x80801954` root `0x011c99b0`; decoder output on the June 9 extract reads `root.0 = 0x200000000ef35ec8`. |
| `0x0eb6ac38` | `p4 / 0x4000000007bad13f` | runtime item keys `0x60000019...` | `155`; zero-length teardown examples | Runtime inventory item row. Handle `0x80801732` root `0x0115b300`; decoder output reads `root.0` as the runtime item key and `root.3` as a 16-bit biased item-kind/static-definition candidate. |
| `0x1d7bb8f6` | `p0 / 0x4000000007bad13f` | `0x4000000007bad13f` | `9`, `81` | Type-0 account/selected-character link row. Handle `0x80801921` root `0x0119af84`; decoder output reads account key, selected character key, small state, and a ref-like nested scalar. |
| `0x3e3ace74` | `p2 / 0x4000000007bad13f` | `0x4000000007bad13f` | `9`, `81` | Type-2 sibling of `0x1d7bb8f6`. Handle `0x808018b7` root `0x011ab808`; the 81-byte body is byte-identical to the `1d7bb8f6` extract, but field 3 uses a different ref/tag location. |

No string-table enum was identified for these child tokens. Treat the constants
above as observed runtime tokens and schema mappings, not as a closed protocol
enum.

## Token Body Findings

### `0xb5df2907` Account/Container

Evidence:

- `internal/bap/demo_vault.go` names this token as `demoVaultAccountToken`.
- `20260609-154432` contexts 55-58 are p4 updates with `b5df2907` plus
  `eb4b8439` after generated `0x0195` requests.
- `tools/decode_bap_schema_bits.py --handle 0x80801803` on derived
  launch-tail contexts 34 and 35 resolves wrapper `0x80801803` to nested
  `0x808018c7`.

Decoded field boundaries from the context 34/35 examples:

| Path | Type | Basis |
| --- | --- | --- |
| `root.0` | no-presence nested `0x808018c7` | Resolver output for handle `0x80801803`: one wrapper field, stride `0x7050`. |
| `root.0.23` | nested `0x80805fb4 -> 0x80801eb7` | Context 34 body length `30` has field 23 present after fields 0-22 absent; nested scalar decodes `u8 0` then `u64 0x1db1ff934745d6a1`. |
| `root.0.24` | nested `0x808002d5` | Context 34 has field 24 present and decodes nested u64 `0x818000789a3518e5`. |
| `root.0.25` | 32-bit scalar/ref | Context 34 decodes `0xca000000`; context 35 has only this field present and decodes `0x0f9cb8d7`. |
| vault item key bit `1059` | 64-bit item-key occurrence | `demo_vault.go` cites the captured 20260609 weapon deposit account delta and patches the moved item key at this bit. |

### `0xeb4b8439` Selected Character/Activity

Evidence:

- `internal/bap/demo_vault.go` names this token as `demoVaultSelectedToken`.
- `notes/bap-schema-bitstream.md` maps `0xeb4b8439` to
  `0x80801743 -> 0x80801714`.
- `tools/decode_bap_schema_bits.py --handle 0x80801743` on derived context 33
  decodes a 48-byte launch-tail body.

Decoded field boundaries from context 33:

| Path | Type | Basis |
| --- | --- | --- |
| `root.0` | no-presence nested `0x80801714` | Wrapper handle `0x80801743`, root `0x01189e10`, one nested field. |
| `root.0.6` | nested `0x808017b9` | Context 33 has fields 0-5 absent and field 6 present. It decodes raw `0x8001` as `1`, raw `0x7fff` as `-1`, raw `0x7fffffff` as `-1`, raw `0x80000000` as `0`, and a 64-bit type-10 value `0xf1346a31cbca`. |
| `root.0.10.2.0` | 32-bit scalar | Context 33 enters `0x80801701 -> 0x80801936` and decodes value `0x1399`. |
| vault selected delta raw body | opaque bitstream | 20260609 contexts 55/56 use 238-byte bodies; contexts 57/58 use 261-byte bodies. The current server replays these captured bytes because their stable item/container fields are not fully named. |

### `0xe274e8af` Compact Activity State

Evidence:

- `notes/bap-schema-bitstream.md` maps this token to handle `0x80801810`.
- `tools/resolve_bap7b_descriptors.py --dump-handle 0x80801810` reports root
  `0x01187eec`, five fields, stride `0x30`, bit span `0x29`.
- `tools/decode_bap_schema_bits.py --handle 0x80801810 --payload-hex 600040`
  decodes the derived context 32 body.

Field boundaries:

| Path | Type | Basis |
| --- | --- | --- |
| `root.0` | optional `u64` at row offset `0x08` | Resolver output. Absent in body `600040`. |
| `root.1` | optional biased `s16` at row offset `0x0a` | Body `600040` sets presence and reads raw `0x8001`, decoded as `1`. |
| `root.2` | optional small `u8-ish` at row offset `0x0c` | Resolver output; absent in body `600040`. |
| `root.3` | optional nested `0x808016f8` | Resolver output; absent in body `600040`. |
| `root.4` | optional nested/ref `0x808018db` | Resolver output; absent in body `600040`. |

### `0x30d274d2` Character Snapshot/Settings

**2026-09-12 correction:** the actual token descriptor resolves to
`808017fd` at root `01161f3c`, with five fields and gameplay progression
at root3. `80801954` is the distinct selector-card token `7d473c17`,
with six fields. Earlier prefix-only alignment below was insufficient
to identify the schema. Use `decode_bap_schema_bits.py --token 0x30d274d2`
to resolve the embedded codec directly; see `notes/mission-reconciliation.md`.


Evidence:

- `notes/bap-structification-inventory.md` classifies this as
  selected-character/settings/gameplay deltas.
- The June 9 extract has eight `1954`-byte bodies under p0 with selected
  character keys; `titan-light8` also has `50` and `119` byte deltas.
- Decoder output against handle `0x80801954` on the June 9 1954-byte extract
  reads `root.0 = 0x200000000ef35ec8`, matching the child key.

Structurally useful decoded prefix against `0x80801954`:

| Path | Type | Basis |
| --- | --- | --- |
| `root.0` | optional `u64` | Decoder output reads selected-character key `0x200000000ef35ec8`; Ghidra key validation requires decoded key/header key coherence for keyed rows. |
| `root.1` | nested `0x808017fc` | Decoder reads three small byte-like values `2`, `0`, `0` in the inspected body. |
| `root.2` | nested `0x8080181a` | Decoder reads appearance/customization-like scalar prefix values before the large opaque portion. |
| `root.3` | nested `0x80801755` | Optional resource scalars; the earlier visible-level association was a build-field mixup, not a qualified meaning for this block. |
| `root.4`, `root.5` | nested/ref fields | Absent in the inspected 1954-byte prefix decode; the body still contains a large opaque tail. |

### `0x0eb6ac38` Runtime Item Row

Evidence:

- `internal/bap/demo_vault.go` names this token as `demoVaultItemToken`.
- The June 9 capture has twenty 155-byte item rows under p4 before vault
  interaction; `20260601-195044` context 49 has zero-length tombstones for
  item keys.
- `tools/resolve_bap7b_descriptors.py --dump-handle 0x80801732` reports root
  `0x0115b300`, seven fields, stride `0xa8`, bit span `0xa0`.
- `tools/decode_bap_schema_bits.py --handle 0x80801732` on a captured item row
  decodes `root.0` as the child header runtime item key.

Field boundaries:

| Path | Type | Basis |
| --- | --- | --- |
| `root.0` | optional `u64`, row offset `0x08` | Captured item body starts with presence bit plus runtime item key, for example `0x60000019d42416a4`. |
| `root.1` | nested `0x80801920` | Decoder reads `u64 0` plus a 2-bit small value in the inspected row. |
| `root.2` | nested `0x80801711` | Decoder reads two biased 32-bit values and one biased 16-bit value; the inspected row decodes `1`, `1`, `0`. |
| `root.3` | optional biased `s16`, row offset/ref `0x28/0x20` | Decoder reads raw item-kind values such as `0x80cc` in one item row; notes and `demo_vault.go` identify raw `0x8e0e` for the captured weapon row and patch this 16-bit value at bit `217`. |
| `root.4` | nested `0x80801846` | Resolver exposes nested item-state fields; current builders preserve this region as raw bitstream. |
| `root.5` | nested `0x80805a08` | Resolver exposes one biased 16-bit nested scalar; preserved raw unless deliberately decoded. |
| `root.6` | nested `0x80804ea5` | Resolver exposes one biased 32-bit nested scalar; preserved raw unless deliberately decoded. |

The selected-character inventory proof on 2026-06-11 confirmed `root.3` is an
item identity/kind field when kept coherent with selected-character references:

- Baseline selected-character inventory rendered equipped primary runtime key
  `0x60000019d4484597`, compact kind `0x8e17`, as `MARSHAL-A`.
- Rewriting that same runtime row from `0x8e17` to `0x8e0e`, plus the matching
  `eb4b8439` reference where the compact kind begins at bit `0x43e2`, rendered
  the equipped primary as `KHVOSTOV 7G-02` with normal weapon card/stats.
- Rewriting only the separate backpack Khvostov runtime key
  `0x60000019d4579372` did not change the visible equipped slot.

The raw compact kind is the packet representation. For example, raw `0x8e0e`
schema-decodes to `0x0e0e`; the active investment manager then resolves that
decoded index through table `0x80a5f241`. Static RE on 2026-06-12 pinned the
resolver shape; the 2026-06-25 quest-table pass corrected the active root/table
identity:

- manager vfunc `+0xb4` (`0x001d0b68`) resolves active root `0x80a58000`,
  reads `root+0x144`, and returns/caches table tag `0x80a5f241`;
- manager vfunc `+0x1fc` (`0x001cca50`) indexes
  `table + rel + 0x14 + decoded_kind*12` and resolves entry `+8` as the item
  row tag;
- each 12-byte entry is `(public_hash, zero, investment_item_row_tag)`;
- the packet raw kind is `decoded_kind | 0x8000` for these item rows.

Important active-table mappings:

- Khvostov 7G-02: raw `0x8e0e`, decoded `0x0e0e`, public hash `0x1cba8a98`,
  row tag `0x80a61be2`.
- Gjallarhorn: public hash `0x4bf4be3f`, decoded `0x0825`, raw `0x8825`, row
  tag `0x80a615f8`.
- Public hash `0x6873ae9c` maps to decoded `0x07e1`/raw `0x87e1`, which
  resolves active row tag `0x80a615b4` and
  conflicts with the older empirical `0x8e17` Marshal-A label and should be
  reconciled before relying on that label.

Observed non-sentinel values may still have matching candidate globals rows,
for example `0x80aa8e0e` in `ps3_globals_0154_0.pkg`, but those rows are now
secondary correlations. Use `0x80a5f241` as the static public-hash/name to
packet-kind resolver.
The active `0x80a5f241` row maps public hashes to package investment rows, but
those rows still do not contain the compact `root.3` values or `0x80aa....`
compact tags.
Do not derive it from the investment descriptor pair or stat tail either:
Gjallarhorn has `05000fd3`/`06000fd4` at investment-row offsets `0x100/0x104`
and stat-like values at `0x150`, but control co-occurrence scans found the
equivalent Khvostov/Marshal-A descriptor pairs only in investment rows, not in
compact bridge rows.
Runtime candidate probes confirm those descriptor lows are not equip IDs:
coherent rewrites of the equipped primary kind to `0x9fd3` and `0x9fd4` both
rendered blank/loading primary slots. Additional probes rejected `0x9fb7`
(blank/loading), `0x92dc` (green placeholder-like icon), and `0x8e5a`
(armor/helmet-looking icon) as Gjallarhorn candidates. Follow-up probes also
rejected corrected raw descriptor-low forms `0x8fd3`/`0x8fd4` and the weak
public-list-index candidate `0x84eb`: `0x8fd3` rendered Taroudant Type 0 leg
armor with 12 defense in the primary weapon slot, `0x8fd4` rendered another
armor-looking item, and `0x84eb` changed the visible slot/model without
rendering Gjallarhorn.
The best current static package check is a Docker-backed bounded co-occurrence
scan over `0x012c`, `0x012e`, `0x012f`, and `0x0154`; it found only
`0x80a58051` co-locating public hashes with investment tags, and no
public/investment row carrying the compact tags.
Use `tools/item_kind_catalog.py` to regenerate the observed compact-kind list
from durable captures. The 2026-06-11 catalog has 23 distinct values; all
non-sentinel observed values have candidate `0x80aa0000 | compact_kind` rows in
the base globals package. The currently UI-proven labels are
`0x8e0e`/Khvostov 7G-02 and
`0x8e17`/Marshal-A. The coherent rewrite proof changes real item identity, not
only plug/socket state, because the item name, magazine, and normal card all
change when the runtime row and selected-character `eb4b8439` reference are
updated together.

The item-card code around `0x0046bae8` materializes package descriptors from
fields already present on an item object. The former normalized-item
interpretation of `0x002a2fc8` is withdrawn. Its active 1.24 service at
`[0x01897cf0]`, vtable `0x013e6478`, pairs a signed Activity-node selector in
`0x80a60d9f` with the 338-entry Activity UI table `0x80a5f21a`, reached through
`0x80a58000 +0x20`. `0x002a3354` selects the Activity-type row in `0x80a5f21c`.
Selector 260 resolves First Firewall (`0x3bf1dac0`), and independent public
Activity definitions confirm the table namespace. Historical base-package
child tags and item metadata co-occurrence do not qualify this function as a
compact-item reader. The distinct item/card tuple path below retains its own
scope. See
`progress_logs/2026-10-26-visual-semantics/equipment/re-account-offers-001/active-recipient008.json`.

The immediate static trail for that normalization is now the item/card tuple
builder, not the package-manager table cache. `0x0046ed4c`/`0x0046f4bc` read
three tuple bytes from an item object, use byte `+2` as the selector for
`0x002a3980`, then pass `lhz returned_row+4` to `0x002a66dc`. `0x0046e780`
uses halfword `+0` of the same object with `0x002a6474`. These helpers operate
after `0x0eb6ac38.root.3` has already been converted into item-object fields.

### `0x1d7bb8f6` and `0x3e3ace74` Link Rows

The 81-byte p0 `1d7bb8f6` body and p2 `3e3ace74` body in
`captures/ps3/analysis/bap7b-payloads/` are byte-identical, but their schema
handles and ref locations differ.

`0x1d7bb8f6` evidence:

- Handle `0x80801921`, root `0x0119af84`, four fields, stride `0x50`.
- Decoder reads `root.0 = 0x4000000007bad13f`, `root.1 =
  0x200000000ef35ec8`, `root.2.0 = 0`, and `root.3.0 = 1` raw.

`0x3e3ace74` evidence:

- Handle `0x808018b7`, root `0x011ab808`, four fields, stride `0x50`.
- Decoder reads the same account key, selected-character key, small state, and
  ref-like nested scalar as the p0 sibling.
- Field 3 differs by ref/tag: `1d7bb8f6` has `off=0x00a4 ref=0x1d85867c`;
  `3e3ace74` has `off=0x0084 ref=0x3e6e159a`.

## Zero-Length Children

Zero-length child bodies are meaningful updates, not malformed frames.

Direct capture example from
`captures/ps3/traffic/20260601-195044/decrypted/decrypted_bap.jsonl`:

| Frame order | Packet | Context | Evidence |
| ---: | --- | ---: | --- |
| `2612` | client `0x0a` | `97` | Generated request payload `01f900`, the captured change-character teardown request. |
| `2613` | server `0x7b` | `47` | p0 seq `0x7`, child `30d274d2/0x200000000ef35ec8` length `0`, plus `1d7bb8f6` length `9`. |
| `2614` | server `0x7b` | `48` | p2 seq `0x3a`, child `e274e8af/0x200000000ef35ec8` length `0`, plus `3e3ace74` length `9`. |
| `2616` | server `0x7b` | `49` | p4 seq `0x6f`, child `eb4b8439/0x200000000ef35ec8` length `0`, twenty-one `0eb6ac38` item-key children length `0`, and `b5df2907` length `12`. |

The tracked-capture scan found 65 zero-length `0x7b` children across the local
decrypted corpus. `notes/bap-schema-bitstream.md` describes the same
zero-length children as selected-character/item row invalidation or tombstone
updates in the `0x01f9` path. The current 1.24 runtime trace notes also label
`0x005b4190` as the zero-length child delete callsite. In Go, model this as an
explicit `len(Body) == 0` update for the same token/key rather than fabricating
a default decoded row.

## Vault and 0x0195 Container Evidence

`captures/ps3/traffic/20260609-154432/decrypted/decrypted_bap.jsonl` contains
four generated `0x0195` transfer requests. Each is followed by a p4 `0x7b`
resource update containing only `b5df2907` and `eb4b8439`, then a compact
`0x0b` completion.

| Request frame order/context | Request body | Server 0x7b context | Children |
| --- | --- | ---: | --- |
| `13257 / 95` | `01959a8960000019d42416a680c88000000100` | `55` | seq `0x7a`, `b5df2907` len `249`, `eb4b8439` len `238` |
| `15355 / 98` | `01959a8260000019d45793728e0e8000000100` | `56` | seq `0x7b`, `b5df2907` len `249`, `eb4b8439` len `238` |
| `16634 / 100` | `01959a9860000019d45793728e0e8000000100` | `57` | seq `0x7c`, `b5df2907` len `246`, `eb4b8439` len `261` |
| `17134 / 101` | `01959a9660000019d42416a680c88000000100` | `58` | seq `0x7d`, `b5df2907` len `226`, `eb4b8439` len `261` |

`notes/bap-packet-map.md` interprets these as generic transfer/claim/container
mutations: deposits carry the moved item key in the `b5df2907` delta, while
withdrawals carry it in the `eb4b8439` delta. The same note records that the
captured weapon was already present as a `0eb6ac38` runtime item row before
vault interaction; the transfer responses did not create a new item row.

`internal/bap/demo_vault.go` implements that model:

- p4 parent type/key: `4 / 0x4000000007bad13f`.
- account token: `0xb5df2907`.
- selected token: `0xeb4b8439`.
- item token for existing runtime item rows: `0x0eb6ac38`.
- demo weapon runtime key: `0x60000019d4579372`.
- captured compact weapon item-kind value: `0x8e0e`.
- primary runtime item-kind bit field: start bit `217`, width `16`.
- account-delta deposit item-key bit: start bit `1059`.
- compact item-kind reference before an item key: `17` bits before the
  matching 64-bit runtime item key.

The demo builder sends the captured p4 `b5df2907`/`eb4b8439` update and, for a
real generated transfer request, follows it with `0x0b` status
`00 c8 01 95 18 <sequence<<4>`. It intentionally does not synthesize a new
`0eb6ac38` row for that vault-visible item because the captured runtime item
row is already present.

## Proposed Go Model

The outer structs should stay compatible with `internal/bap/resource.go`. The
additional model is a typed layer over `ResourceChild.Body`.

Current v2 status: `v2/internal/bap/resource.go` now implements the token
constants, `ResourceChildBody`, `OpaqueBitstream`, `ZeroLengthUpdate`, and the
token-specific child builders below. `v2/internal/bap/resource_test.go` covers
builder copy semantics and the 20260601 change-character zero-length child
frames at orders `2613`, `2614`, and `2616`, including parent type/key/sequence
and the p4 runtime-item tombstones. The typed bodies are still raw
schema-bitstream carriers unless a field is explicitly decoded elsewhere.

```go
const (
	BAP7BTokenAccountContainer uint32 = 0xb5df2907
	BAP7BTokenSelectedActivity uint32 = 0xeb4b8439
	BAP7BTokenCompactActivity  uint32 = 0xe274e8af
	BAP7BTokenCharacterState   uint32 = 0x30d274d2
	BAP7BTokenRuntimeItem      uint32 = 0x0eb6ac38
	BAP7BTokenType0Link        uint32 = 0x1d7bb8f6
	BAP7BTokenType2Link        uint32 = 0x3e3ace74
)

type BAP7BBody interface {
	SchemaBits() []byte
}

type OpaqueBitstream struct {
	Bytes []byte // Captured schema bitstream; cited by token/key/body length.
}

type ZeroLengthUpdate struct{}

func (ZeroLengthUpdate) SchemaBits() []byte { return nil }
func (b OpaqueBitstream) SchemaBits() []byte { return append([]byte(nil), b.Bytes...) }
```

Token-specific sketches:

```go
// Schema 0x80801803 -> 0x808018c7.
type AccountContainerB5DF struct {
	AccountKey uint64 // Header key and decoded row key when root.0.0 is present.

	Field23Raw []byte  // ctx34 nested 0x80805fb4 -> 0x80801eb7.
	Field24U64 *uint64 // ctx34 value 0x818000789a3518e5.
	Field25U32 *uint32 // ctx34 0xca000000; ctx35 0x0f9cb8d7.

	KnownItemKeyBit *int   // vault deposit account delta: 1059.
	Raw             []byte // Preserve initial snapshots and container deltas.
}

func BuildAccountContainerChild(v AccountContainerB5DF) ResourceChild {
	return ResourceChild{Token: BAP7BTokenAccountContainer, Key: v.AccountKey, Body: append([]byte(nil), v.Raw...)}
}
```

```go
// Schema 0x80801743 -> 0x80801714.
type SelectedActivityEB4B struct {
	CharacterKey uint64 // Common child key 0x200000000ef35ec8.

	Field6State  []byte // ctx33 nested 0x808017b9 values: 1, -1, -1, 0, type10 u64.
	Field10Value *uint32 // ctx33 root.0.10.2.0 = 0x1399.

	Raw []byte // Preserve large selected/activity snapshots and vault deltas.
}

func BuildSelectedActivityChild(v SelectedActivityEB4B) ResourceChild {
	return ResourceChild{Token: BAP7BTokenSelectedActivity, Key: v.CharacterKey, Body: append([]byte(nil), v.Raw...)}
}
```

```go
// Schema 0x80801810.
type CompactActivityE274 struct {
	CharacterKey uint64
	RowKeyPresent bool
	StateS16      *int16 // root.1 at row offset 0x0a, raw value = state + 0x8000.
	SmallU8       *uint8 // root.2, biased small scalar.
	Nested3Raw    []byte // root.3 / 0x808016f8.
	Nested4Raw    []byte // root.4 / 0x808018db.
	Raw           []byte
}

func BuildCompactActivityState(characterKey uint64, raw []byte) ResourceChild {
	return ResourceChild{Token: BAP7BTokenCompactActivity, Key: characterKey, Body: append([]byte(nil), raw...)}
}
```

```go
// Large examples align with schema 0x80801954.
type CharacterState30D struct {
	CharacterKey uint64 // root.0 in 1954-byte examples.
	HeaderSmall  [3]uint8 // root.1 / 0x808017fc when decoded.
	AppearanceRaw []byte  // root.2 / 0x8080181a.
	ProgressionRaw []byte // root.3 / 0x80801755.
	RawTail       []byte
	Raw           []byte
}

func BuildCharacterStateChild(v CharacterState30D) ResourceChild {
	return ResourceChild{Token: BAP7BTokenCharacterState, Key: v.CharacterKey, Body: append([]byte(nil), v.Raw...)}
}
```

```go
// Schema 0x80801732.
type RuntimeItem0EB6 struct {
	RuntimeKey uint64 // root.0; must match ResourceChild.Key.

	Root1Raw []byte // 0x80801920.
	Root2Raw []byte // 0x80801711, quantity/state-like values.

	ItemKindRaw uint16 // root.3, captured weapon raw 0x8e0e at bit 217.

	Root4Raw []byte // 0x80801846.
	Root5Raw []byte // 0x80805a08.
	Root6Raw []byte // 0x80804ea5.
	Raw      []byte
}

func BuildRuntimeItemChild(v RuntimeItem0EB6) ResourceChild {
	return ResourceChild{Token: BAP7BTokenRuntimeItem, Key: v.RuntimeKey, Body: append([]byte(nil), v.Raw...)}
}
```

```go
// Schemas 0x80801921 and 0x808018b7 share this high-level shape.
type AccountCharacterLink struct {
	Token        uint32 // BAP7BTokenType0Link or BAP7BTokenType2Link.
	SchemaHandle uint32 // 0x80801921 or 0x808018b7.

	AccountKey   uint64 // root.0.
	CharacterKey uint64 // root.1.
	SmallState   int16  // root.2.0, raw value biased by 0x8000.
	RefRaw       []byte // root.3 / 0x80804712, ref differs by token.
	RawTail      []byte
	Raw          []byte
}

func BuildAccountCharacterLink(v AccountCharacterLink) ResourceChild {
	return ResourceChild{Token: v.Token, Key: v.AccountKey, Body: append([]byte(nil), v.Raw...)}
}
```

Zero-length helpers should use the same token/key selectors and an empty body:

```go
func BuildZeroLengthResourceUpdate(token uint32, key uint64) ResourceChild {
	return ResourceChild{Token: token, Key: key, Body: nil}
}
```

Field citation basis for the sketches:

| Sketch field | Citation |
| --- | --- |
| `ResourceParent` and `ResourceChild` fields | `internal/bap/resource.go` offsets; Ghidra `FUN_005b4228` parent/child bit counts; Ghidra `FUN_0047dcc8` child token/key/length use. |
| `AccountContainerB5DF.Field23Raw`, `Field24U64`, `Field25U32` | `tools/decode_bap_schema_bits.py --handle 0x80801803` on derived contexts 34 and 35. |
| `SelectedActivityEB4B.Field6State`, `Field10Value` | `tools/decode_bap_schema_bits.py --handle 0x80801743` on derived context 33. |
| `CompactActivityE274.StateS16` | `tools/decode_bap_schema_bits.py --handle 0x80801810 --payload-hex 600040`; resolver root `0x01187eec`. |
| `CharacterState30D.CharacterKey` and nested raw fields | `tools/decode_bap_schema_bits.py --handle 0x80801954` on the 1954-byte `30d274d2` extract; resolver root `0x011c99b0`. |
| `RuntimeItem0EB6.RuntimeKey`, `ItemKindRaw` | `tools/decode_bap_schema_bits.py --handle 0x80801732` on 155-byte item rows; `demo_vault.go` bit `217` width `16` for item-kind mutation. |
| `AccountCharacterLink` fields | `tools/decode_bap_schema_bits.py --handle 0x80801921` for `1d7bb8f6`; `--handle 0x808018b7` for `3e3ace74`. |
| `OpaqueBitstream.Raw` / `RawTail` | Descriptor type ids such as `2`, `10`, and `11` plus generated/ref fields leave large consumed or unconsumed bit ranges in the local decoder; Ghidra proves the client schema engine consumes them, so the bytes are preserved rather than flattened into invented byte fields. |
| `ZeroLengthUpdate` | `20260601-195044` frame orders `2613`, `2614`, and `2616`; `notes/bap-schema-bitstream.md` zero-length semantics; runtime trace anchor `0x005b4190`. |

### Generated session resources (September 26, 2026)

The world-account link `1d7bb8f6`/`80801921` and compact-account link
`3e3ace74`/`808018b7` share the same native 0x50-byte layout: account key at
+0, selected character key at +8, 27 UTF-16 units of clan name at +0x10,
and five UTF-16 units of clan tag at +0x46. Each field is optional; every
present string array has its full fixed width, with each unit XOR 0x8000 on
wire. Captures contain NUL termination and padding, but sparse changes can
preserve bytes beyond the first NUL. Do not mistake these arrays for resource
references. An audit of 240 full rows across accounts found 196 empty arrays
and named clans including non-ASCII text. Local accounts have no clan model,
so generated links deliberately use empty arrays instead of a captured clan.

A private fixed-account control changed the shared ClanName array from empty
to `VISUAL AUDIT` and back. The owned Orbit header displayed that exact line
and removed it on restoration, with full profile/selected/World/compact
companions held. Both link copies changed together; this does not identify an
independent P0/P2 or remote recipient. ClanTag `QZ7` with Name empty reached
both native records but supplied no qualified visible Tag oracle. See the
[Name review](../../progress_logs/2026-10-26-visual-semantics/identity/clan-name-root-independent-review001.json)
and [Tag review](../../progress_logs/2026-10-26-visual-semantics/identity/clan-tag-root-independent-review001.json).

Compact `80801810` is key +0, activity index +8, class +0xa, level/light/display
+0xc (`808016f8`), and public joinability +0x20 (`808018db`). Its display reuses
`80801923` already used by owned character snapshots. Public joinability is
also selected field7 -> network field0. Native `0074bc84` consumes its leaf's
public/friend capacities, privacy and blocking flags; a negative capacity
disallows admission. Parent signed scalars at +4 and +8 remain `Unknown04`
and `Unknown08`; +8 is compared to a platform selector but its enum is not
established. Historical participation `Phase`/`State` names confused friend
capacity and blocking flags with a loading state machine.

Roster `80801927` has 20 members (`808016d7`, stride 0x30), followed by
u64s +0x3c0/+0x3c8, signed32 +0x3d0/+0x3d4 and signed8 +0x3d8/+0x3d9.
The final byte is `ParticipationRoster.Unknown3D9`, with legacy JSON `Ready`.
Its exact native producer and meaning remain unresolved. The diagnostic
participation report retains only its supported0/1 projection under the same
neutral field name; that bool does not establish a native Boolean or readiness.
The [bounded reader trace](../../progress_logs/2026-10-26-visual-semantics/infrastructure/peer-reader001/participation-ready-precision-correction004.json)
qualifies cache copies and the outgoing report carrier. The
[naming audit](../../progress_logs/2026-10-26-visual-semantics/infrastructure/participation-final-byte006/source-name-assessment006.json)
distinguishes the original temporal correlation from an assigning predicate.
Member fields are account key +0, emblem +8,
17 UTF-16 units of display name +0xa, and unresolved four-bit flags +0x2c.
Native `007a6644` copies those 17 units into the menu. Generated names allow
16 units plus NUL and never truncate a surrogate pair.

The live `808018fe` join descriptor has exactly 78 bytes: the shared
`worldwire.PeerRecord` security ID/address/key occupies bytes 0..59, with an
unresolved 18-byte extension at +0x3c. Native `00c4f04c` copies the containing
participation target but did not reveal internal extension boundaries.
`Unknown3C` preserves only bytes supplied by the current client; no captured
credential is a valid default. An omitted descriptor preserves live state;
a present empty descriptor revokes it; other lengths are rejected.

Selected `808017b9` has activity index +0, unknown signed16 +2, unknown
signed32 +4, authored mission level +8, service token +0x10 and activation
Boolean +0x18, retained under the legacy name `Activated`. `0047f8b8` compares
the old/new broad-row bytes at +0x29b8. A false-to-true edge, matching local
activity short and authored eligibility checks permit the definition+0x54
relative successor link to supply a descriptor. `004801c0` is the callsite to
`0048269c`, which copies fields of that52-byte descriptor into the manager from
`00482708`; world path `0037062c` can consume it at `003706c0`. The
[direct consumer proof](../../progress_logs/2026-10-26-visual-semantics/presentation/P05-activated-consumer-source001.json)
does not establish a general gameplay-active/readiness Boolean. Falling edges
and repeated true values skip this successor branch. Captured Guardian,
Restoration, Dark Within, Warmind and Ishtar keep this flag false through readiness
and set it at completion. The generated readiness trigger was incorrect and has
been removed; completion retains the edge only after an exact-admission whole
write. Historical follow-on continuations remain separate from isolated flag
causality and universal successor timing. See
`progress_logs/2026-09-29-activity-completion-edge.md`.
The historical Mars stream's 190/12 and 192/13 tuples are other activities,
not mandatory activation stages, and the authored level is not completion.
Account services use 32 selector/token bindings at +0x6d48, an unresolved
32-u64 array at +0x6f48 and an optional unresolved u32 at +0x7048. The last
field is not established to be a revision or clock.
