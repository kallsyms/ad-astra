# 2026-06-25 Quest Step Update Packet

## Inputs

- Main capture:
  `captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl`
- Short follow-up capture:
  `captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl`
- Run log:
  `captures/ps3/traffic/20260616-161919/LOG`
- Current compact-kind resolver:
  `.d1/quest-analysis/active-kind-table-80a5f241/80a5f241_ref-80801933_type-10_subtype-00.bin`

## Finding

The packet that carries the durable "quest step updated" state is a
server-to-client BAP `0x7b` p4 resource-list bundle under parent key
`0x4000000007bad13f`. In the June 16 long capture it is often produced in
response to a client generated request `0x0a` with token `0x0388`, followed by
the generated completion `0x0b` whose sequence reference is
`p4_sequence << 4`. It is not exclusively a `0x0388` response: some activity or
server-driven progression points send the same p4 `0x7b` step replacement
outside a main-BAP generated exchange.

The state mutation is not a scalar step-number write. A quest step is represented
as an inventory-like runtime row:

- tombstone old `0x0eb6ac38/<runtime_key>` when advancing an existing step;
- create a new 155-byte `0x0eb6ac38/<runtime_key>` whose `root.3` compact kind
  is the new quest step;
- update `0xeb4b8439/0x200000000ef35ec8` selected-character
  `root.0.3.1[slot]` to point at the new `(compact kind, runtime key,
  metadata)` tuple;
- often update objective/counter row
  `0x0eb6ac38/0x60000019d42416a9`.

`0x0321` is related but narrower. It updates the objective/counter row
`0x60000019d42416a9` and selected p0/p4 state, but in the June 16 long capture
it does not create/tombstone quest-step runtime rows or change selected quest
slots. Treat it as objective progress, not the step replacement packet.

`0x0196` can also update the objective/counter row during progression/reward
flow. It is not the general quest-step replacement either.

## June 16 Event Table

The compact event extraction scanned generated exchanges and kept response
`0x7b` parents that changed quest-like `0x0eb6ac38` runtime rows or selected
`0xeb4b8439` quest slots. Current manifest-backed labels are from
`notes/quests-cutscenes-inventory-npc-deliverables.md`.

| Time | Request | p4 seq/context | Durable quest mutation |
| --- | --- | --- | --- |
| `16:26:11.595` | `0x0388` body `038896800180008000004400` | `0x0f` / `ctx21` | `0x975b` key `0x60000019d45798ec` tombstoned; new `0x98b4` key `0x60000019d5b1808f`, tail `0x1b33`; selected slot `278` -> `0x98b4`, meta `-,59,-`; objective tuple `4210/1000/1000`. This is the live-proven `initial_975b_to_98b4` marker. |
| `16:27:17.045` | `0x0388` body `038889802380007fffffff00` | `0x11` / `ctx24` | `0x98b4` key `0x60000019d5b1808f` tombstoned; new `0x98b5` key `0x60000019d5a40af6`, tail `0x1b3b`; selected slot `278` -> `0x98b5`, meta `-,61,-`; objective tuple `5210/2000/2000`. Logged as "quest progression (nothing left but the fall)". |
| `16:28:16.921` | `0x0321` body `032160000019d42416a98000` | `0x17` / `ctx34` | Objective row len `53` only. No quest-step row or selected slot replacement. |
| `16:36:47.211` | `0x0196` body `0196b000000cead8cfe2cc5b4000000100` | `0x41` / `ctx106` | Objective tuple `8360/5150/5150` only for quest-progress purposes. This response also belongs to reward/progression flow, not step replacement. |
| `16:43:32.009` | `0x0388` body `038889802480007fffffff00` | `0x73` / `ctx264` | New `0x98b7` key `0x60000019d5b1865e`, tail `0x1b4c`; selected slot `278` -> `0x98b7`, meta `-,69,0`; objective tuple `9360/6150/6150`. |
| `16:47:54.664` | no main-BAP generated request | `0x8a` / `ctx301` | New `0x98c0` key `0x60000019d5b199a8`, tail `0x1b9b`; selected slot `280` -> `0x98c0`, meta `1,71,-`; objective tuple `9500/6290/6290`. This bundle followed activity selected-account traffic, not a generated `0x0a` request. |
| `16:52:09.102` | `0x0068` body `006800` | `0xbb` / `ctx392` | New `0x97c1` key `0x60000019d5b19a2a`, tail `0x1293`; selected slot `281` -> `0x97c1`, meta `1,76,-`. This is a non-`0x0388` exception and needs separate classification. |
| `16:52:22.231` | `0x0321` body `032160000019d42416a99400` | `0xbe` / `ctx398` | Objective row len `53` only. |
| `17:05:27.500` | `0x0321` body `032160000019d42416a98a00` | `0x12d` / `ctx587` | Objective row len `38` only. |
| `17:08:34.931` | no main-BAP generated request | `0x139` / `ctx607` | `0x98c0` key `0x60000019d5b199a8` tombstoned; new `0x98c1` key `0x60000019d5b18597`, tail `0x1ba3`; selected slot `280` -> `0x98c1`, meta `-,90,-`; objective tuple `20880/17670/17670`. This aligns with the Moon unlock/cutscene window and is another server/activity-driven p4 step replacement. |
| `17:14:04.663` | `0x0388` body `038887800180007fffffff00` | `0x161` / `ctx697` | New `0x972c` key `0x60000019d5b18973`, tail `0x0d93`; selected slot `282` -> `0x972c`, meta `1,92,-`. Xander quest accept / Complete a Bounty. |
| `17:15:34.806` | `0x0388` body `038895801880007fffffff00` | `0x176` / `ctx726` | New `0x98f3` key `0x60000019d5aac2d9`, tail `0x1d8b`; selected slot `283` -> `0x98f3`, meta `1,93,-`. Current manifest label: Staking a Claim. |
| `17:15:51.555` | `0x0388` body `038889801380007fffffff00` | `0x178` / `ctx729` | `0x97c1` key `0x60000019d5b19a2a` tombstoned; new `0x97c2` key `0x60000019d5b19b57`, tail `0x129b`; selected slot `281` -> `0x97c2`, meta `-,94,-`; objective tuple `21380/18170/18170`. |
| `17:15:53.740` | `0x0388` body `038889801c80008000007100` | `0x179` / `ctx731` | New `0x9775` key `0x60000019d5b19e1f`, tail `0x1013`; selected slot `279` -> `0x9775`, meta `-,95,-`; objective tuple `22380/19170/19170`. |
| `17:15:57.878` | `0x0388` body `038889802580008000007c00` | `0x17a` / `ctx733` | New `0x98b9` key `0x60000019d5aaacaf`, tail `0x1b63`; selected slot `278` -> `0x98b9`, meta `-,97,0`; objective tuple `24580/21370/21370`. |
| `17:16:00.247` | `0x0388` body `038889802e80007fffffff00` | `0x17c` / `ctx735` | New `0x9887` key `0x60000019d5b17f56`, tail `0x1974`; selected slot `284` -> `0x9887`, meta `1,99,-`. |
| `17:16:20.701` | `0x0321` body `032160000019d42416a99900` | `0x182` / `ctx746` | Objective row len `38` only. |
| `17:17:15.890` | `0x0388` body `03888b801e80007fffffff00` | `0x184` / `ctx748` | `0x98b9` key `0x60000019d5aaacaf` tombstoned; new `0x98ba` key `0x60000019d5b19243`, tail `0x1b6b`; selected slot `278` -> `0x98ba`, meta `-,100,0`. |

The short `20260616-172247` capture only shows character-select load token
`0x01f8`: p4 sequence `0x1af`, context `2`, creates the already-advanced quest
cluster (`0x98ba`, `0x9775`, `0x98c1`, `0x97c2`, `0x972c`, `0x98f3`,
`0x9887`). It is a load snapshot, not a separate step-update flow.

## Reproduction

Useful high-level commands:

```sh
python3 tools/diff_bap_capture.py exchange \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --token 0x0388 --scan-keys

python3 tools/summarize_runtime_rows.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --kind 0x975b --kind 0x98b4 --kind 0x98b5 --kind 0x98b7 \
  --kind 0x97c1 --kind 0x97c2 --kind 0x9775 --kind 0x98b9 \
  --kind 0x98ba --kind 0x98f3 --kind 0x972c --kind 0x9887 \
  --group-by-kind-tail

python3 tools/resolve_quest_step_kinds.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --kind-table-row \
  .d1/quest-analysis/active-kind-table-80a5f241/80a5f241_ref-80801933_type-10_subtype-00.bin
```

The compact table above was produced by directly importing the repo parsers from
`tools/diff_bap_capture.py`, `tools/analyze_quest_state_refs.py`, and
`tools/summarize_selected_refs.py`, then filtering generated exchanges for
quest-like runtime rows and selected entries.

## 2026-06-25 Live `/debug/quests` RPCS3 Test

Run directory:
`.d1/runlogs/v2-debug-quests-live-20260625-130250/`.

The test server was rebuilt from the current tree and run with `-seed
tower-solo-gold`, local SignOn on `8443`, main BAP on `10000`, activity BAP on
`30001`, split-loopback STUN, and world UDP on `127.0.0.1:3074`. RPCS3 booted
`EBOOT.1.24.signon8443.signedmanifest.elf` and reached the Quest page showing
`A Titan Rises / Retrieve Your Ship`.

The fresh v2 DB had no persisted quest rows for the replayed character-load
fixture, so direct `next_step` by selected slot failed with:

```json
{"error":"quest selected_slot 278 not found"}
```

For a live dispatch test, I seeded a persisted `0x98b9` row without dispatch,
then sent `next_step`:

- seed: runtime key `0x60000019d5aaacaf`, raw kind `0x98b9`, selected slot
  `278`, selected count `99`, `dispatch:false`
- update: old key `0x60000019d5aaacaf`, new key `0x60000019d5b19243`, raw kind
  `0x98ba`, tail selector `0x1b6b`, selected slot `278`, selected count `101`

The endpoint persisted and dispatched the constructed p4 resource-list bundle:

- server log line: `v2 bap sending quest update bundle`
- BAP id/context: `0x007b` / context `58`
- p4 sequence: `0x3c`
- payload len: `453`
- payload SHA-256:
  `70b37fa9752a0b0a9e7aaa65da8cb27626a087e76ec2e8da126a1c30bf0c9ac8`
- children:
  - `0x0eb6ac38/0x60000019d5aaacaf` len `0`
  - `0x0eb6ac38/0x60000019d5b19243` len `155`
  - `0xeb4b8439/0x200000000ef35ec8` len `225`

The decrypted trace confirms:

- frame order `125`: server-to-client `0x007b`, context `58`, payload len
  `453`
- frame order `126`: client-to-server `0x00ab`, context `58`, payload len
  `558`

Five seconds later main BAP closed, and the screenshot
`after-quest-next-98ba-130951.png` showed Destiny error code `pony`. This is a
negative live result for the generic constructed `/debug/quests` p4-only update.
It confirms the endpoint can put the expected quest-step packet on a real BAP
session, but that packet/cadence is not live-accepted yet for the
`0x98b9 -> 0x98ba` case. The most likely remaining gaps are the out-of-band
cadence/context and missing companion/objective rows, not the public-hash to raw
wire-kind transform itself.

## 2026-06-25 Pre-login DB Projection RPCS3 Test

Run directory:
`.d1/runlogs/v2-prelogin-quest-bump-20260625-143844/`.

This tested the non-dispatch path requested after the generic `/debug/quests`
negative control: mutate the SQLite character DB before RPCS3 login, then let
the selected-character inventory projection synthesize the quest state into the
initial `0x7b` load snapshot.

The DB was seeded with the visible default quest runtime key, then bumped before
boot from `0x98b9` to `0x98ba`. Final rows:

```text
items:
60000019d45798ec|0x98ba|0x311c2f0e|Nothing Left but the Fall / The Last Array|quest|inventory

selected_item_references:
60000019d45798ec|0x98ba|278|101|NULL|100|0|prelogin-sql-bump
```

The projected selected-character inventory sent a larger init resource-list
snapshot after character select:

```text
time=2026-06-25T14:42:04.251-07:00 ... id=0x007b context=2 payload_len=24146 frame_kind=1
```

Decoding the decrypted trace confirms the runtime row and selected-reference
overlay were present in that init snapshot:

```text
.d1/runlogs/v2-prelogin-quest-bump-20260625-143844/traces/decrypted_bap.jsonl:
ctx=2 seq=0x37 frame_order=36 child=20 key=0x60000019d45798ec len=155 kind=0x98ba tail16=0x1b6b embedded_key_match=true sha=fe8329ee

ctx=2 seq=0x37 len=225 count=101 entries=1 end_bit=0x6f6 remaining_bits=0x12
  slot=278 bit=0x594..0x629 kind=0x98ba/6330 key=0x60000019d45798ec meta=-,100,0
```

The RPCS3 scripted flow opened the Quest tab successfully. Screenshot
`.d1/runlogs/v2-prelogin-quest-bump-20260625-143844/flow-quests-page/020-screenshot.png`
shows `Nothing Left but the Fall` with step `7 The Last Array` in the first
quest slot, plus the existing `Legend of the Titan / Early Days` row. This is a
positive live result for pre-login DB-driven quest projection. It does not make
the out-of-band constructed `/debug/quests` p4 push live-accepted; that remains
the negative result above.

## 2026-06-25 Capture-backed Runtime `/debug/quests` Fix

Run directory:
`.d1/runlogs/v2-runtime-quest-update-capturebacked-20260625-150103/`.

The byte comparison that explained the earlier `pony` failure:

- June 16 `0x98b9 -> 0x98ba` frame `85521` / context `748` is a p4
  `0x7b` payload of len `4596` with children:
  - `0x0eb6ac38/0x60000019d5aaacaf` len `0`
  - `0x0eb6ac38/0x60000019d5b19243` len `155`
  - `0xeb4b8439/0x200000000ef35ec8` len `4368`
- The earlier generic server packet had the same child ordering but len `453`.
  Its runtime row was mostly zero-filled and its selected-character child was
  only the 225-byte sparse typed body.
- Diffing the captured packet against the capture-backed live packet shows only
  the parent sequence changed: bytes `0x12..0x13`, `0184 -> 003c`.

Implementation changed the exact known `0x98b9 -> 0x98ba` debug shape to use an
embedded June 16 p4 template while leaving other generic quest debug updates on
the synthetic builder. The test
`TestBuildQuestUpdateBundleEncodesReplacement` now asserts byte-for-byte
equality with the embedded capture for the captured keys and sequence.

Live setup:

- Started from SQLite state `0x98b9` in selected slot `278`, count `99`,
  metadata `-,97,0`.
- RPCS3 opened the Quest tab showing `Nothing Left but the Fall / 6 Talk to
  Ikora`.
- Posted `/debug/quests` `next_step` with
  `new_runtime_key_hex=60000019d5b19243`, `selected_reference_count=101`,
  metadata `-,100,0`.

Server sent:

```text
id=0x007b context=46 sequence=0x3c payload_len=4596
p0.c0 token=0x0eb6ac38 key=0x60000019d5aaacaf len=0
p0.c1 token=0x0eb6ac38 key=0x60000019d5b19243 len=155
p0.c2 token=0xeb4b8439 key=0x200000000ef35ec8 len=4368
```

Trace decoders confirm:

```text
ctx=46 seq=0x3c frame_order=101 child=1 key=0x60000019d5b19243 len=155 kind=0x98ba tail16=0x1b6b embedded_key_match=true sha=466072d5
ctx=46 seq=0x3c len=4368 count=101 entries=1
  slot=278 bit=0x594..0x629 kind=0x98ba/6330 key=0x60000019d5b19243 meta=-,100,0
```

RPCS3 stayed connected, sent normal `0xfa` keepalives after the update, and
the Quest tab screenshot
`.d1/runlogs/v2-runtime-quest-update-capturebacked-20260625-150103/after-next-98ba.png`
shows `Nothing Left but the Fall / 7 The Last Array`. This is a positive live
result for runtime quest updating only for the captured `0x98b9 -> 0x98ba`
shape. Other quest-step transitions still need equivalent captured templates or
a fuller `eb4b8439` schema encoder.
