# BAP Packet Map

This is the concise current packet reference for the updated 1.24/Taken King
client. Detailed run history lives in `progress_logs/packet-re-20260528.md`.

## Capture Baseline

Current replay baseline:

```text
captures/ps3/traffic/20260529-003132/decrypted/decrypted_bap_with_20260527_login.jsonl
```

Important source facts:

- Hardware PS3 selected the Titan at level 2/light 8 after the first-run
  cinematics had already been played.
- The decrypted stream has 128 BAP frames, 17 server `0x7b` resource pushes,
  and 12 generated `0x0a`/`0x0b` pairs.
- The built-in server replay alias is `-bap-replay-capture titan-light8`.
- The alias uses May 27 clear BAP preface/login records with May 29 encrypted
  character/inventory traffic; the raw May 29 capture is still available as
  `-bap-replay-capture titan-light8-raw-20260529`.
- The older `20260527-002932` capture remains useful as the first
  character-select and Cosmodrome replay comparison point. It has 267 BAP
  frames across two connections, 21 server `0x7b` pushes, and 13 generated
  pairs.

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
| `0x2a/0x2b` | Protobuf-like director/activity request/response family. Requests commonly include `1=2`, a subtype in field `2`, a qword/session token in field `3`, and subtype-specific nested fields. Responses are `00c8` plus protobuf-like fields mirroring the subtype/session token. |
| `0x10/0x11` | Eight-byte request family. Retail `0x10` sends zeros; `0x11` is `00c8` plus eight zero bytes plus qword `ac61387500007531`. |

## Generated Request Tokens

May 29 capture differentials and v1.24 static RE identify these generated
`0x0a` request bodies:

| Token | Request body | Current meaning |
| --- | --- | --- |
| `0x0193` | `u16 token`, `u64 item_key`, `u8 tail` | Equip/apply item by runtime inventory item instance key. The observed tail byte is `0x00`; the slot is not explicit in the request and appears to be inferred from item metadata. |
| `0x01f8` | `u16 token`, `u64 character_key`, `u8 tail` | Select/load character by runtime character row key. The observed tail byte is `0x00`. |
| `0x01f9` | `01 f9 00` | Change character / selected-character teardown. Server replies invalidate the selected character/account rows and item rows before the normal reload flow. |

Additional generated mutation families are identified by token and response
shape but not yet decoded enough for structured generation:

| Token | Observed role |
| --- | --- |
| `0x0192` | Use/consume treasure or reward package; creates inventory item rows and updates p4 summary rows. |
| `0x0195` | Postmaster/treasure acquisition path; updates account/economy p4 rows. |
| `0x02bd` | Large settings/UI-state write. Helmet toggle pair differed by one byte in the client body and produced small p0/p4 deltas. |
| `0x02be` | Large refresh/poll-like generated request; appears during startup and often near `0x02bd`, but also independently. |
| `0x0385` | Eververse/vendor purchase path; creates item rows. |
| `0x0388` | Vendor/quest/reward acceptance path; creates and tombstones item rows. |

Static anchors in the v1.24 ELF:

- `0x0193` wrapper around runtime `0x00471c6c`: saves the selected u64 item
  key, loads token `0x0193` at `0x00471ca4`, stores the high/low key words
  around `0x00471d3c`, then submits the generated request.
- `0x01f8` wrapper loads token `0x01f8` at runtime `0x00472420`; captured
  bodies carry the selected character row key.
- `0x01f9` wrapper around runtime `0x00472e0c`: loads token `0x01f9` at
  `0x00472e58`; captured body remains the compact three-byte form above.

High-confidence capture examples:

```text
019360000019d457937200  item_key=60000019d4579372
019360000019d448459700  item_key=60000019d4484597
019360000019d42416a600  item_key=60000019d42416a6
019360000019d457a78900  item_key=60000019d457a789
01f8200000000ef35ec800  character_key=200000000ef35ec8
01f900                  change-character teardown
```

## Live `0x7b` Shape

Current `titan-light8` run `20260529-003132`:

- 17 `0x7b` pushes
- 17 parent records
- 40 child records
- Selected-character `0x01f8` response has 22 children and includes the
  expanded inventory item set for the level 2/light 8 Titan.
- The initial roster response for token `0x00ce` is 4177 bytes, compared with
  2149 bytes in the May 27 level 1 baseline.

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

May 29 equipment captures add useful delta semantics:

- Clean `0x0193` equipment swaps reply with a p0 `0x30d274d2` row delta and a
  p4 `0xeb4b8439` row delta, then the compact `0x0b` generated status.
- The clean p4 `0xeb4b8439` 388-byte row includes currently equipped
  inventory item instance keys at stable byte offsets. Observed so far:
  - offset `0xe9`: chest armor
  - offset `0x101`: primary weapon
  - offset `0x141`: Eververse/cosmetic slot in `20260529-002037`
- Reward/vendor side effects can add or tombstone `0x0eb6ac38` item rows and
  grow the `0xeb4b8439` row to about 4.8 KB, so generated response bodies
  should remain capture-backed until the schema payloads are decoded further.
- `0x01f9` change-character replies use zero-length child bodies across
  p0/p2/p4 rows. In this path, treat zero-length children as row
  delete/tombstone/invalidate operations for selected-character teardown.

May 29 settings/economy/activity captures add these boundaries:

- Helmet toggle requests in `20260529-002037` are `0x02bd` generated requests
  with 1092-byte bodies. The first on/off pair differs at client-body offset
  `0x0436` (`e6 -> e5`). The corresponding server deltas are small p0
  `0x30d274d2` and p4 `0xb5df2907`/`0xeb4b8439` rows; p4 `0xb5df2907` changed
  from `05403000000000` to `05402800000000`.
- Reward/vendor flows (`0x0192`, `0x0195`, `0x0385`, `0x0388`) create and
  tombstone runtime `0x0eb6ac38` inventory rows. Later `0x0193` equip requests
  reference those newly created item keys directly.
- Director destination selection uses a compact protobuf-like `0x2a/0x2b`
  cluster. The launch/session transition also introduces alternate p0/p2
  parent keys such as `40000000019de606`, `4000000007b1957b`, and
  `40000000079a4ff1`, starts the second connection's `0x8/0x9` session stream,
  and includes a server `0x12d` activity-state push.
- Cosmodrome gameplay shows server-driven acquisition/progression deltas:
  Khvostov pickup creates item row `60000019d4579372` and p4 summary updates
  without a client `0x0193` equip request. Treat that run as a later gameplay
  and session-stream corpus, not the first generated-state implementation
  target.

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

For May 28/29 capture differential work, use `tools/diff_bap_capture.py` over
decrypted BAP JSONL outputs. Prefer row key/token fingerprints over exact
packet positions, because baseline runs have stable generated-token and
resource-row identities even when heartbeats, async packets, context ids, and
same-shape payload hashes drift.
