# BAP Packet Map

This is the concise current packet reference for the updated 1.24/Taken King
client. Detailed run history lives in `progress_logs/packet-re-20260528.md`.

## Capture Baseline

Primary grounded capture:

```text
captures/ps3/traffic/20260527-002932/decrypted-retail-preface-timed/decrypted_bap.jsonl
```

Important source facts:

- Hardware PS3 reached in-game.
- Startup/service BAP stream was `192.168.1.195:58443 -> 172.97.56.77:7501`.
- The capture contains 267 BAP frames across two connections.
- Startup includes 21 server `0x7b` resource pushes and 13 generated
  `0x0a`/`0x0b` pairs.
- Current local replay can reach the character-selection screen with this
  capture corpus.

## Encoding Families

There are at least two Bungie schema wire modes:

- Protobuf-like tagged-field messages: varint tags, protobuf wire types, nested
  length-delimited fields. Seen in `0x15/0x16`, `0xab`, `0x12/0x13`, and
  `0x2a/0x2b`.
- BAP `0x7b` schema bitstream: parent/child record framing, child schema
  tokens, keyed rows, and dense schema-directed bit payloads. See
  `notes/bap-schema-bitstream.md`.

Do not infer that `0x7b` row payloads are protobuf because the content manifest
uses a `.pb` extension.

## Packet IDs

| IDs | Current understanding |
| --- | --- |
| `0x0a/0x0b` | Generated completion request/response. Common retail `0x0b` body is `00 c8 <request-token-u16> 18 <server-sequence-u32>`. Special early responses for tokens `0x01f7`, `0x00ce`, and `0x00cd` are longer. |
| `0x0c/0x0d` | Status-like request/response around key `07bad13f`; response body is normal `00c8`. |
| `0x7b` | Main resource/record-list carrier. This is the major production-data source, not just a boot gate. |
| `0x20/0x21` | Client sends empty `0x20` immediately after first large `0x7b`; server replies `00c82000`. Gameplay meaning not fully proven. |
| `0x15/0x16` | Client sends an identity/capability protobuf-like envelope after `0x21`; server replies plain `00c8`. Retail payload includes duplicated binary identity/capability blobs with PS3/user/build strings. |
| `0xab` | BAP push/container, not Demonware 210. Handler reads an inner two-byte id, decodes through BAP tables, and inserts a simulation queue event. Retail has one later client protobuf-like `0xab` payload containing session/network/status strings. |
| `0x12/0x13` | Small binary/protobuf-like status pair. Request is an 8-byte token; response is `00c8` plus fields `1 = token`, `2 = 0`. |
| `0x17/0x18` | 40-byte binary identity/key lookup containing user/build material; response is `00c8` plus request material and runtime parent key `4000000007bad13f`. |
| `0x2a/0x2b` | Protobuf-like request/response pair. Request fields include `1=2`, `2=4`, `3=<qword>`, and nested field `11`. Response is `00c8` plus field `1=4`, same qword in field `2`, and nested field `4` records. |
| `0x10/0x11` | Eight-byte request family. Retail `0x10` sends zeros; `0x11` is `00c8` plus eight zero bytes plus qword `ac61387500007531`. |

## Live `0x7b` Shape

Retail run `20260527-002932`:

- 21 `0x7b` pushes
- 21 parent records
- 37 child records

Parent shape:

- Parent type `4`, key `4000000007bad13f`: 16 pushes, sequences `0x12..0x21`.
  Sequence `0x12` is the type-4 snapshot; later records are deltas.
- Parent type `0`, same key: one snapshot at sequence `0x6`.
- Parent type `2`, same key: one snapshot at sequence `0xd`, then deltas
  through `0x10`.

Important child keys:

```text
4000000007bad13f
200000000ef35ec8
60000019d42416a4..60000019d42416af
60000019d424127f
60000019d424152a
```

Observed child tokens:

```text
b5df2907, key 4000000007bad13f
eb4b8439, key 200000000ef35ec8
e274e8af, key 200000000ef35ec8
0eb6ac38, keys 60000019d424....
1d7bb8f6, key 4000000007bad13f
30d274d2, key 200000000ef35ec8
3e3ace74, key 4000000007bad13f
```

The old synthetic parent key `0000000100000000` and synthetic class tokens are
not present in the retail capture.

## Character-Select Row

The visible roster card is backed by decoded row schema `0x80801954`, key
`200000000ef35ec8`. In observed local replay runs, its row base was stable at
`0x600dded8` after generated response `0x0b ctx5`.

Mapped visible fields:

| Offset | Meaning | Observed values |
| --- | --- | --- |
| `0x08` | race/species enum | `0=Human`, `1=Awoken`, `2=Exo` |
| `0x68` | visible level | baseline `1`; live mutation to `40` updated card |
| `0x734` and `0x73c` | duplicated visible light/power | baseline `5`; mutating both to `42` updated card and summary |

Static schema `0x80801954` resolves to root `0x011c99b0`:

```text
fields=6, stride=0x940, bit_span=0x93a, tag_span=0x2ac
```

Top-level schema fields:

| Field | Row offset | Type | Nested handle | Meaning |
| --- | --- | --- | --- | --- |
| 0 | `0x08` | u64 | - | race/species enum |
| 1 | `0x0c` | nested | `0x808017fc` | small byte fields, visible role unknown |
| 2 | `0x30` | nested | `0x8080181a` | compact appearance/customization-like block |
| 3 | `0x68` | nested | `0x80801755` | first nested u32 is visible level |
| 4 | `0x930` | nested | `0x80801855` | equipment/resource-like block |
| 5 | `0x84` | nested/ref | `0x80801923` | hash/ref or generated/repeated-like metadata |

The visible power offsets do not appear as direct fixed fields in this root;
they likely arrive through generated/repeated substructure handling or cached
decoded children.

## Current Productive Direction

Use the capture replay as ground truth, then minimize and replace captured data
with generated data one family at a time:

1. Preserve timed replay of the retail `0x7b` corpus and compact `0x0b`
   sequence references.
2. Minimize the 21 `0x7b` frames and 13 generated responses while watching
   generated-response queue state and row binding.
3. Use protobuf-like tooling for `0x15`, `0xab`, `0x2a`, and `0x2b`.
4. Use schema-bitstream tooling for `0x7b`.
5. Avoid returning to blind synthetic Stage20 key/row guessing unless a
   capture-driven minimizer proves a missing semantic transform.
