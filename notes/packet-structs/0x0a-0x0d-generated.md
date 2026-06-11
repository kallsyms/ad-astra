# BAP Generated Packets: `0x0a/0x0b` and `0x0c/0x0d`

This note covers the generated request/completion family and the small generated
ack/status pair. It is written for Go structification: fields are split where
captures, server code, or Ghidra prove a boundary, and opaque tails remain
opaque when RE only proves their source, size, or submit path.

Observed values are defaults from a limited capture corpus unless the cited
client code or server parser enforces them.

## Scope

`0x0a` is a client generated request. Its payload starts with a generated
`u16be` token, followed by token-specific bytes.

`0x0b` is the matching server generated completion/status response. Its payload
starts with `u16be status`, then a `u16be` generated token, then a completion
body. Most completions are the compact 9-byte status form, but `0x00cd`,
`0x00ce`, and `0x01f7` have longer direction-1/schema bodies.

`0x0c` is a small client generated ack/probe around resource keys. `0x0d` is a
two-byte status response.

The active reference captures used for this pass were:

- `titan-light8`: `captures/ps3/traffic/20260529-003132/decrypted/decrypted_bap_with_20260527_login.jsonl`.
- `tower-solo-gold`: `captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl`.
- `vault-demo`: `captures/ps3/traffic/20260609-154432/decrypted/decrypted_bap.jsonl`.

Additional spot checks used the May 27/28/29 character-select and equipment
captures plus `captures/ps3/traffic/20260604-192149/decrypted/decrypted_bap.jsonl`
for the postmaster claim example.

## Completed Ghidra Coverage

Ghidra MCP was used against the loaded `EBOOT.1.24.elf`. The useful evidence was
mostly assembly/listing and xrefs rather than clean pseudocode, because some
PPC64 call targets decompile as OPD/stub-adjacent functions.

Static generated request builders all follow the same shape:

1. Load the generated token with `li r5,<token>`.
2. Call a token writer through the stream/object vtable:
   `lwz r6,0(r4)`, `lwz r6,0x174(r6)`, `lwz r6,0(r6)`, `mtspr CTR,r6`,
   `bctrl`.
3. Build a stack payload record, often through `0x002a76c8`.
4. Submit through the common helper at `0x0047676c`, usually with `r7=0x10`.

Ghidra decompilation of `0x0047676c` itself is a no-return stub into
`FUN_00d98a04`, but Ghidra xrefs to `0x0047676c` prove the submit cluster. The
callers include `0x004716fc`, `0x0047185c`, `0x004719a0`, `0x00471ae4`,
`0x00471d90`, `0x00471ec8`, `0x00471ff8`, `0x00472134`, `0x0047226c`,
`0x004723c8`, `0x0047250c`, `0x00472650`, `0x00472918`, `0x00472a84`,
`0x00472f44`, `0x0047307c`, `0x004731c4`, `0x004732f8`, `0x00473434`,
`0x00473568`, and `0x0047369c`.

The previously listed generated parser labels in `tools/rpcs3_rsp_probe.py`
were checked against the current loaded ELF. `0x0041a00c`, `0x004181cc`, and
`0x00418380` do not list as generated packet body decoders in this Ghidra
database; the listing at `0x0041a00c` is vector/UI-like code (`stvx` and related
vector context), so those trace labels are stale or runtime-mismapped for this
loaded 1.24 ELF. The real direction-1 generic dispatch foothold found in Ghidra
is `FUN_00b4e790` around `0x00b4e840`: it reads the first byte of the body,
dispatches small values below 8 through a switch/jump table, otherwise locks a
callback table at `param_1+0x28`, iterates records from `param_1+0x18` with
count `param_1+0x20`, initializes a bitstream/object with `FUN_00b29f1c`,
calls each callback with `(record, uVar5, stack object, payload, param_6,
firstByte)`, calls `FUN_00b286c4`, and unlocks. That proves the long `0x0b`
bodies are schema/callback encoded rather than simple fixed structs, but it
does not name token-specific fields inside `0x00cd`, `0x00ce`, or `0x01f7`.

## Observed And Static Token Inventory

The first table lists tokens seen in tracked decrypted `0x0a` requests. Counts
are corpus counts from the current scan, not protocol limits.

| Token | Count | Request lengths | Response lengths | Current role |
| --- | ---: | --- | --- | --- |
| `0x0068` | `34` | `3` | `9` | Small poll/completion boundary; often follows `0x20/0x21` and nearby `0x7b` rows. |
| `0x0069` | `3` | `5` | `9` | Small generated request; May 27 body example `006980e600`. |
| `0x00cd` | `35` | `3` | `36` | Special short request with longer completion body. |
| `0x00ce` | `19` | `11` | `2149`, `4177` | Initial roster/profile materializer. |
| `0x0193` | `12` | `11` | `9` | Equip/apply item by runtime inventory item key. |
| `0x0195` | `5` | `19` | `9` | Item/container transfer or claim. |
| `0x01f7` | `16` | `47` | `56` | Early profile/setup generated exchange. |
| `0x01f8` | `17` | `11` | `9` | Select/load character by runtime character key. |
| `0x01f9` | `3` | `3` | `9` | Change-character/selected-character teardown. |
| `0x02bd` | `9` | `1092` | `9` | Large settings/UI-state write; helmet-toggle evidence. |
| `0x02be` | `148` | `2403` | `9` | Large refresh/poll-like generated request. |
| `0x0321` | `1` | `12` | `9` | Sparse item-key-like generated request. |

Static-only tokens were found adjacent to observed generated builders in Ghidra.
They should be reserved in the Go enum even though the active captures did not
exercise them.

| Token | Ghidra evidence | Capture status |
| --- | --- | --- |
| `0x0192` | Token load `0x00471ddc`, submit `0x00471ec8`. | Not seen in active scan. |
| `0x0194` | Token load `0x00471f0c`, submit `0x00471ff8`. | Not seen in active scan. |
| `0x0196` | Token load `0x00472180`, submit `0x0047226c`. | Not seen in active scan. |
| `0x0259` | Token load `0x00472564`, submit `0x00472650`. | Not seen in active scan. |
| `0x0322` | Static token load begins at `0x004736e4`, immediately after `0x0324`. | Not seen in active scan. |
| `0x0324` | Token load `0x004735b0`, submit `0x0047369c`. | Not seen in active scan. |
| `0x0385` | Token load `0x00472f90`, submit `0x0047307c`. | Not seen in active scan. |
| `0x0387` | Token load `0x00473348`, submit `0x00473434`. | Not seen in active scan. |
| `0x0388` | Token load `0x004730d8`, submit `0x004731c4`. | Not seen in active scan. |
| `0x0389` | Token load `0x0047320c`, submit `0x004732f8`. | Not seen in active scan. |

## Outer `0x0a` Request Shape

The BAP frame keeps the normal outer shape documented in the control-packet
notes: `u16be id`, `u32be context`, then payload. The `0x0a` payload itself is:

| Offset | Type | Field | Evidence |
| --- | --- | --- | --- |
| `0x00` | `u16be` | generated token | `GeneratedRequestToken` requires at least two bytes and returns `binary.BigEndian.Uint16(payload[:2])` (`internal/bap/generated.go:38`). Replay uses the same split in `capturedZeroAToken` (`internal/bap/replay.go:7949`). Ghidra token builders load the same constants with `li r5,<token>` before the token-writer vtable call. |
| `0x02` | bytes | token-specific body | `generatedRequestLogAttrs` dispatches token-specific parsers only after reading the first two bytes (`internal/bap/generated.go:98`). Captures show per-token lengths, and Ghidra submit callsites are token-specific before the common helper. |

Replay matching currently keys most generated requests by token only. For
`0x02bd` and `0x02be`, it also includes payload length (`capturedReplayRequestKeyFor`
at `internal/bap/replay.go:7702`). `capturedZeroAPayloadsMatch` also treats
large `0x02bd/0x02be` requests as token-plus-length matches
(`internal/bap/replay.go:7956`). That is replay-server behavior, not proof that
the client ignores the body.

## Outer `0x0b` Response Shape

Every observed generated completion starts with status `0x00c8` and a generated
token.

| Offset | Type | Field | Evidence |
| --- | --- | --- | --- |
| `0x00` | `u16be` | status, observed `0x00c8` / `200` | `capturedGeneratedStatusToken` rejects frames unless `payload[:2] == 0x00c8` before reading the token (`internal/bap/replay.go:5045`). `statusPayload` writes this prefix before generated bodies (`internal/bap/server.go:1236`). |
| `0x02` | `u16be` | generated token | `capturedGeneratedStatusToken` returns `payload[2:4]` as token (`internal/bap/replay.go:5045`). `generatedZeroAStatusPayload` rewrites the same two bytes when reusing compact templates (`internal/bap/replay.go:5162`). |
| `0x04` | bytes | token-specific completion body | Compact responses have a 5-byte body. `0x00cd`, `0x00ce`, and `0x01f7` have longer direction-1/schema bodies. Ghidra `FUN_00b4e790` at `0x00b4e840` proves the body is callback/schema dispatched by its first byte. |

### Compact `0x0b` Completion Body

Most production generated completions are exactly 9 bytes:

```text
0x00: u16be status = 0x00c8
0x02: u16be token
0x04: u8    completion marker, observed 0x18
0x05: u32be resource sequence reference, observed parent sequence << 4
```

Evidence:

- `generatedZeroAStatusPayload` treats a 9-byte payload with `payload[4] == 0x18`
  as the reusable compact form (`internal/bap/replay.go:5162`).
- `demoVaultCapturedWeaponStatusFrame` emits this shape and writes
  `sequence << 4` at bytes `5:9` (`internal/bap/demo_vault.go:259`).
- `captures/ps3/traffic/20260529-001245/decrypted/decrypted_bap_titan_light8_tower_merge.jsonl:79`
  pairs token `0x0193` with compact payload `00c801931800001070`.
- `captures/ps3/traffic/20260609-154432/decrypted/decrypted_bap.jsonl:250`
  pairs token `0x0195` with compact payload `00c8019518000007b0`.

Byte `0x18` is only proven for this compact body shape.

## Token-Specific Request Bodies

### `0x0193` Equip/Apply Item

Observed examples:

```text
019360000019d457937200
019360000019d448459700
019360000019d42416a600
019360000019d457a78900
```

| Offset | Type | Field | Evidence |
| --- | --- | --- | --- |
| `0x00` | `u16be` | token `0x0193` | Parser requires `GeneratedTokenEquipItem` and length `11` (`internal/bap/generated.go:45`). Ghidra token load `0x00471ca4` uses `li r5,0x193`, and submit is at `0x00471d90`. |
| `0x02` | `u64be` | runtime item instance key | Parser returns `binary.BigEndian.Uint64(payload[2:10])` as `ItemKey` (`internal/bap/generated.go:45`). Ghidra listing for the builder around `0x00471c6c` saves incoming `r4` into `r28`, splits it with `rldicl r27,r28,0x20,0x20`, stores high/low words at stack offsets `0x48`/`0x4c`, then builds the stack payload. |
| `0x0a` | `u8` | tail/default flags, observed `0x00` | Parser returns `payload[10]` as `Tail` (`internal/bap/generated.go:45`). Captures above end in `00`; no current code proves only zero is valid. |

Response handling: equipment swaps reply with p0/p4 resource deltas and then a
compact `0x0b` status. The current Go log/parser names this token as equip item
(`internal/bap/generated.go:8`, `internal/bap/generated.go:112`).

### `0x0195` Item/Container Transfer Or Claim

Observed examples:

```text
01959495000000000000000096158000000100  postmaster claim
01959a8960000019d42416a680c88000000100  armor deposit
01959a8260000019d45793728e0e8000000100  gun deposit
01959a9860000019d45793728e0e8000000100  gun withdrawal
01959a9660000019d42416a680c88000000100  armor withdrawal
```

| Offset | Type | Field | Evidence |
| --- | --- | --- | --- |
| `0x00` | `u16be` | token `0x0195` | Parser requires `GeneratedTokenVaultTransfer` and length `19` (`internal/bap/generated.go:56`). Ghidra token load `0x00472048` uses `li r5,0x195`, and submit is at `0x00472134`. |
| `0x02` | `u16be` | operation/subtype | Parser returns `binary.BigEndian.Uint16(payload[2:4])` as `Operation` (`internal/bap/generated.go:56`). Captures vary as `0x9495`, `0x9a89`, `0x9a82`, `0x9a98`, and `0x9a96` (`captures/ps3/traffic/20260604-192149/decrypted/decrypted_bap.jsonl:106`; `captures/ps3/traffic/20260609-154432/decrypted/decrypted_bap.jsonl:241`, `:248`, `:253`, `:256`). |
| `0x04` | `u64be` | runtime item key or zero claim slot | Parser returns `binary.BigEndian.Uint64(payload[4:12])` as `ItemKey` (`internal/bap/generated.go:56`). Vault examples carry item keys; the postmaster claim has zero here (`captures/ps3/traffic/20260604-192149/decrypted/decrypted_bap.jsonl:106`). |
| `0x0c` | `[7]byte` | opaque transfer tail | Parser copies `payload[12:]` as `Tail` (`internal/bap/generated.go:56`). Ghidra builder context at `0x00472004..0x00472134` sign/zero-extends incoming byte and halfword args (`extsb r3`, `extsb r4`, `extsh r6`) before the common stack payload, proving these trailing pieces are serialized from typed arguments rather than a single arbitrary blob. Current captures are still insufficient to name every tail bit. |

The server demo path proves the compact response pattern for at least the
captured vault weapon deposit: send p4 resource deltas, then compact `0x0b`
status for token `0x0195` (`internal/bap/demo_vault.go:131`,
`internal/bap/demo_vault.go:259`).

### `0x01f8` Select Character

Captured example:

```text
01f8200000000ef35ec800
```

| Offset | Type | Field | Evidence |
| --- | --- | --- | --- |
| `0x00` | `u16be` | token `0x01f8` | Parser requires `GeneratedTokenSelectCharacter` and length `11` (`internal/bap/generated.go:76`). Ghidra token load `0x00472420` uses `li r5,0x1f8`, and submit is at `0x0047250c`. |
| `0x02` | `u64be` | runtime character row key | Parser returns `binary.BigEndian.Uint64(payload[2:10])` as `CharacterKey` (`internal/bap/generated.go:76`). Ghidra builder has the same key-splitting shape as `0x0193`, with the runtime key passed into the stack payload before submit. |
| `0x0a` | `u8` | tail/default flags, observed `0x00` | Parser returns `payload[10]` as `Tail` (`internal/bap/generated.go:76`). |

Trace tooling also has a call anchor at `0x00781050` for this builder
(`tools/rpcs3_rsp_probe.py:11214`). The response is not just compact status:
titan-light8 emits a selected-character/inventory `0x7b` snapshot before the
compact `00c801f818...` completion.

### `0x01f9` Change Character / Teardown

Captured example:

```text
01f900
```

| Offset | Type | Field | Evidence |
| --- | --- | --- | --- |
| `0x00` | `u16be` | token `0x01f9` | Parser requires `GeneratedTokenChangeCharacter` and length `3` (`internal/bap/generated.go:68`). Ghidra token load `0x00472e58` uses `li r5,0x1f9`, and submit is at `0x00472f44`. |
| `0x02` | `u8` | tail/default flags, observed `0x00` | Parser returns `payload[2]` as `Tail` (`internal/bap/generated.go:68`). |

Notes describe `0x01f9` responses as selected-character teardown with
zero-length `0x7b` child bodies across p0/p2/p4 rows. Treat those zero-length
child bodies as delete/tombstone/invalidate operations for this path.

### `0x00ce` Keyed Roster/Profile Materializer

Observed active request:

```text
00ce440000000007bad13f0
```

| Offset | Type | Field | Evidence |
| --- | --- | --- | --- |
| `0x00` | `u16be` | token `0x00ce` | Ghidra token load `0x004718b4` uses `li r5,0xce`, and submit is at `0x004719a0`. |
| `0x02` | `u8` | selector, observed `0x44` | The active request length is 11; splitting a one-byte selector before the remaining eight bytes gives a clean token/selector/key shape. |
| `0x03` | `u64be` | account/resource-derived key, observed `0x000000007bad13f0` | Active titan/tower/vault samples use bytes `000000007bad13f0`. This is the account id shifted into a generated key-like lane, not the same 8-byte key used by `0x0c`. |

The `0x00ce` response has payload length 2149 in the earlier level-1
character-select capture and 4177 in the current titan/tower/vault baselines.
That size change lines up with the expanded level-2/light-8 inventory snapshot
noted in `notes/bap-packet-map.md`.

### `0x01f7` Profile/Setup Generated Request

Observed active request head:

```text
01f773706f6f6b792d6f63746f70757334300000000062337573707333...
```

| Offset | Type | Field | Evidence |
| --- | --- | --- | --- |
| `0x00` | `u16be` | token `0x01f7` | Ghidra token load `0x004722c4` uses `li r5,0x1f7`, and submit is at `0x004723c8`. Scheduler/call anchors `0x002afff4` and `0x002afff8` prepare and call the builder. |
| `0x02` | bytes | setup identity/body, length `45` in active samples | Active samples include ASCII `spooky-octopus40` and `b3usps3`, followed by opaque bytes. Ghidra proves a token-specific builder but the body is assembled from arguments before the common submit helper, not a raw constant. |

The matching response is a 56-byte direction-1/schema body. Server diagnostic
code records the strongest schema foothold: `token1f7Dir1MsgHandle1Payload`
writes schema `0x80801825`, a leading 4-bit status enum, a 64-bit field, two
32-bit fields, and then an absent/zero trailer (`internal/bap/server.go:1211`,
`internal/bap/server.go:1397`). `token1f7Dir1Msg0Handle1Header3FFFFFFKeyPayload`
records another trace-positive type-5/key form for the same general direction-1
family (`internal/bap/server.go:1334`). `token1f7Dir1Entry18SelectorPayload`
records selector/schema `0x8080345b` (`internal/bap/server.go:1360`).

### `0x02bd` Large Settings/UI-State Write

All tracked `0x02bd` requests are length 1092 bytes:

```text
02bd <1090-byte body>
```

| Offset | Type | Field | Evidence |
| --- | --- | --- | --- |
| `0x00` | `u16be` | token `0x02bd` | Ghidra token load `0x00472814` uses `li r5,0x2bd`, and submit is at `0x00472918`. |
| `0x02` | `[1090]byte` | serialized settings/source body | The tracked capture scan found 9 requests and all are length 1092. Replay only requires token and length equality for large matching (`internal/bap/replay.go:7702`, `internal/bap/replay.go:7956`). |

Ghidra proves the source-object scheduler boundary at `0x002aac40..0x002aac78`:

- `0x002aac34` checks the owner-enabled result with `cmpwi r3,0` and branches
  away at `0x002aacd0` when disabled.
- `0x002aac40` loads `ld r3,0x8(r29)` and branches if the `0x02bd` source
  pointer is null.
- `0x002aac50` calls `0x002aeec8`, then `0x002aac58` uses returned pointer
  plus `0x80`.
- `0x002aac60` loads copy length `0x440`, and `0x002aac68` calls `0x009a7540`
  to copy into `r29+0x10`.
- `0x002aac78` calls the `0x02bd` builder at `0x004727c8`.

The scheduler copy size `0x440` is internal source state, not exactly the
on-wire body size. The wire body after the token is `0x442` bytes, so the
builder adds or derives two serialized bytes around the copied core.

Tracked JSONL diffing across the 9 examples found changes at payload offsets
`0x413`, `0x415`, and `0x418` when comparing against the first sample. The
observed values were `0x00/0x02/0x2a/0x2e` at `0x413`, `0x00/0x02` at `0x415`,
and `0x00/0x10/0x31` at `0x418`. The current struct should expose the whole
body as opaque plus optional named diff helpers for these offsets.

### `0x02be` Large Refresh/Poll Source Snapshot

All tracked `0x02be` requests are length 2403 bytes:

```text
02be <2401-byte body>
```

| Offset | Type | Field | Evidence |
| --- | --- | --- | --- |
| `0x00` | `u16be` | token `0x02be` | Ghidra token load `0x00472984` uses `li r5,0x2be`, and submit is at `0x00472a84`. |
| `0x02` | `[2401]byte` | serialized source snapshot | The tracked scan found 148 requests and all are length 2403. Replay stores and reuses the latest compact status for this token (`internal/bap/replay.go:5033`, `internal/bap/replay.go:5126`). |

Ghidra proves the source-object scheduler boundary at `0x002aac80..0x002aacb8`:

- `0x002aac80` loads `ld r3,0x450(r29)` and branches if the `0x02be` source
  pointer is null.
- `0x002aac90` calls `0x002aee1c`, then `0x002aac98` uses returned pointer
  plus `0x29c0`.
- `0x002aaca0` loads copy length `0x9e0`, and `0x002aaca8` calls `0x009a7540`
  to copy into `r29+0x458`.
- `0x002aacb8` calls the `0x02be` builder at `0x00472924`.

The on-wire body after the token is `0x961` bytes, while the internal copy is
`0x9e0` bytes. The builder serializes a subset or schema-derived projection of
that source object rather than raw-copying the scheduler buffer. Ghidra listing
inside the builder also loads constant `0x811c9dc5` with `lis r5,-0x7ee4`;
`ori r5,r5,0x9dc5` before storing it to stack locals and calling prebuilder
`0x00c4f04c`, matching repeated `811c9dc5`-like material in resource bodies.

### `0x0321` Sparse Item-Key-Like Request

Single observed sample:

```text
032160000019d42416a98f00
```

| Offset | Type | Field | Evidence |
| --- | --- | --- | --- |
| `0x00` | `u16be` | token `0x0321` | Ghidra token load `0x0047347c` uses `li r5,0x321`, and submit is at `0x00473568`. |
| `0x02` | `u64be` | candidate runtime item key | The only observed body starts with `0x60000019d42416a9`, which fits the runtime item-key pattern used by `0x0193`/`0x0195`. |
| `0x0a` | `u16be` | opaque tail, observed `0x8f00` | The remaining two bytes are stable only in one sample. No semantic name is proven. |

The single sample is
`captures/ps3/traffic/20260529-001245/decrypted/decrypted_bap.jsonl:81`.

### Short Or Static Opaque-Tail Request Families

These tokens should have named request wrappers even when the body remains an
opaque tail.

| Token | Proposed request split | Ghidra and capture evidence |
| --- | --- | --- |
| `0x0068` | `u16 token`, `u8 tail` | All scanned examples are `006800`. Ghidra token load `0x004715f8` and submit `0x004716fc`; listing before submit includes `li r4,0x1`, `li r7,0x10`, a call to `0x002a76c8`, then `bl 0x0047676c`. |
| `0x0069` | `u16 token`, `[3]byte tail` | May 27 examples are `006980e600`. Ghidra token load `0x00471758` and submit `0x0047185c`; trace scheduler anchors `0x00361c24/0x00361c30` and `0x00369010/0x00369018` call this builder from primary/secondary state paths (`tools/rpcs3_rsp_probe.py:11190`). |
| `0x00cd` | `u16 token`, `u8 tail` | All scanned requests are `00cd00`. Ghidra token load `0x004719f8` and submit `0x00471ae4`; wrapper calls are cataloged at `0x0035ceec` and `0x0036c84c` (`tools/rpcs3_rsp_probe.py:11189`, `tools/rpcs3_rsp_probe.py:11195`). |
| `0x0192` | `u16 token`, opaque body | Static adjacent builder: token load `0x00471ddc`, submit `0x00471ec8`. |
| `0x0194` | `u16 token`, opaque body | Static adjacent builder: token load `0x00471f0c`, submit `0x00471ff8`. |
| `0x0196` | `u16 token`, opaque body | Static adjacent builder: token load `0x00472180`, submit `0x0047226c`. |
| `0x0259` | `u16 token`, opaque body | Static builder: token load `0x00472564`, submit `0x00472650`. |
| `0x0324` | `u16 token`, opaque body | Static builder: token load `0x004735b0`, submit `0x0047369c`. |
| `0x0385` | `u16 token`, opaque body | Static builder: token load `0x00472f90`, submit `0x0047307c`. |
| `0x0387` | `u16 token`, opaque body | Static builder: token load `0x00473348`, submit `0x00473434`. |
| `0x0388` | `u16 token`, opaque body | Static builder: token load `0x004730d8`, submit `0x004731c4`. |
| `0x0389` | `u16 token`, opaque body | Static builder: token load `0x0047320c`, submit `0x004732f8`. |

## Special `0x0b` Response Families

### `0x01f7` 56-Byte Completion

Observed shape:

```text
00c8 01f7 1800000004 000000007bad13f
988956139f5b1e4d bfffffffffffffffc
00000001 <capture-varying u32> 08107004b800000028800000074000
```

Field split supported today:

| Offset | Type | Field | Evidence |
| --- | --- | --- | --- |
| `0x00` | `u16be` | status `0x00c8` | Same generated completion prefix as all `0x0b` responses (`internal/bap/replay.go:5045`). |
| `0x02` | `u16be` | token `0x01f7` | Same generated completion token echo (`internal/bap/replay.go:5045`). |
| `0x04` | bytes | direction-1/schema body, 52 bytes | Body is not compact status because total length is 56. Server diagnostic code writes schema `0x80801825` and bit-packed fields for this family (`internal/bap/server.go:1211`). Ghidra `FUN_00b4e790` shows direction-1 bodies are callback/schema dispatched. |

Remaining unknown boundary: the 52-byte body is known to be a direction-1
schema payload with at least the diagnostic `0x80801825` shape available, but
the retail body after the token should remain opaque unless using one of the
diagnostic builder variants in `internal/bap/server.go`.

### `0x00ce` 2149/4177-Byte Completion

The response begins with `00c800ce18...` and is much larger than compact
status. May 27 level-1 character-select has length `2149`; current
titan/tower/vault baselines have length `4177`.

Field split supported today:

| Offset | Type | Field | Evidence |
| --- | --- | --- | --- |
| `0x00` | `u16be` | status `0x00c8` | Generic generated completion prefix (`internal/bap/replay.go:5045`). |
| `0x02` | `u16be` | token `0x00ce` | Generic generated completion token echo (`internal/bap/replay.go:5045`). |
| `0x04` | bytes | direction-1/schema body | The first body byte is commonly `0x18`, but the total body is 2145 or 4173 bytes, not the compact 5-byte body. Ghidra `FUN_00b4e790` proves schema/callback dispatch for this direction-1 body class. |

Remaining unknown boundary: no token-specific `0x00ce` schema field table has
been proven. Treat the post-token body as opaque with parsed status/token
prefix.

### `0x00cd` 36-Byte Completion

Observed shape:

```text
00c8 00cd 1b fffffffffffffffc 00000001 <capture-varying u32>
08107004b800000028800000074000
```

Field split supported today:

| Offset | Type | Field | Evidence |
| --- | --- | --- | --- |
| `0x00` | `u16be` | status `0x00c8` | Generic generated completion prefix (`internal/bap/replay.go:5045`). |
| `0x02` | `u16be` | token `0x00cd` | Generic generated completion token echo (`internal/bap/replay.go:5045`). |
| `0x04` | bytes | 32-byte special body | Capture examples show stable prefix/suffix with a varying u32-like word, for example `captures/ps3/traffic/20260609-154432/decrypted/decrypted_bap.jsonl:31` and `:121`. Ghidra has `0x00cd` request wrapper calls at `0x0035ceec` and `0x0036c84c`, but the response body is still only proven as a direction-1/special generated body. |

Remaining unknown boundary: the 32-byte body should stay opaque after the
parsed status/token. The stable bytes look schema-like, not a compact
completion marker.

## `0x0c/0x0d` Structure

`0x0c` requests are 9 bytes and split as one selector byte plus an 8-byte key.
`0x0d` responses are two-byte statuses.

Observed examples:

```text
044000000007bad13f
004000000007bad13f
024000000007bad13f
004000000007afbf93
024000000007afbf93
```

| Packet | Offset | Type | Field | Evidence |
| --- | --- | --- | --- | --- |
| `0x0c` | `0x00` | `u8` | selector/op, observed `0x00`, `0x02`, `0x04` | Active captures show the same 8-byte key with selector bytes `0x04`, `0x00`, and `0x02`; treating it as part of the key would make the high key byte vary implausibly. |
| `0x0c` | `0x01` | `u64be` | resource/account key | Active captures show keys like `0x4000000007bad13f`, `0x4000000007afbf93`, and `0x4000000001285679` after the selector byte. |
| `0x0d` | `0x00` | `u16be` | status, observed `0x00c8` | `handleEncryptedFrame` maps `0x0c -> 0x0d` (`internal/bap/server.go:671`), and captures show `0x0d` payload `00c8`. |

Ghidra confirms a direct BAP `0x0c` producer: the function around `0x004710f4`
submits with `li r4,0xc` at `0x004710c8`, writes stack fields at `0x70..0x7c`,
stores a halfword at `0x78`, calls `0x00db9330` and stores its result at
`0x70`, calls `0x0008085c` and stores its result at `0x74`, stores `r30` at
`0x7c`, then calls the common submit path with `r7=0x10`. The wire capture
collapses that producer state to the observed 9-byte selector/key body.

`0x0c` can arrive in clusters before corresponding `0x0d` statuses. The vault
capture has six consecutive `0x0c` requests at contexts `31..36`, followed by
six `0x0d` statuses at the same contexts. A server can batch these as long as it
preserves each context on the matching status.

Remaining unknown boundary: selector semantics are not named. The byte split is
strong; only the meaning of selector values `0x00`, `0x02`, and `0x04` remains
opaque.

## Proposed Go Types And Builders

These types are intentionally field-oriented but retain opaque bodies where RE
has only proven size/source/callsite.

```go
type GeneratedToken uint16

const (
    Gen0068 GeneratedToken = 0x0068
    Gen0069 GeneratedToken = 0x0069
    Gen00CD GeneratedToken = 0x00cd
    Gen00CE GeneratedToken = 0x00ce

    Gen0192 GeneratedToken = 0x0192
    Gen0193 GeneratedToken = 0x0193
    Gen0194 GeneratedToken = 0x0194
    Gen0195 GeneratedToken = 0x0195
    Gen0196 GeneratedToken = 0x0196

    Gen01F7 GeneratedToken = 0x01f7
    Gen01F8 GeneratedToken = 0x01f8
    Gen01F9 GeneratedToken = 0x01f9

    Gen0259 GeneratedToken = 0x0259
    Gen02BD GeneratedToken = 0x02bd
    Gen02BE GeneratedToken = 0x02be

    Gen0321 GeneratedToken = 0x0321
    Gen0322 GeneratedToken = 0x0322
    Gen0324 GeneratedToken = 0x0324

    Gen0385 GeneratedToken = 0x0385
    Gen0387 GeneratedToken = 0x0387
    Gen0388 GeneratedToken = 0x0388
    Gen0389 GeneratedToken = 0x0389
)

type GeneratedRequest struct {
    Token GeneratedToken
    Body  []byte
}

type EquipItemGeneratedRequest struct {
    ItemKey uint64
    Tail    byte
}

func NewEquipItemGeneratedRequest(itemKey uint64) EquipItemGeneratedRequest {
    return EquipItemGeneratedRequest{ItemKey: itemKey}
}

type TransferGeneratedRequest struct {
    Operation uint16
    ItemKey   uint64
    Tail      [7]byte
}

func NewTransferGeneratedRequest(operation uint16, itemKey uint64, tail [7]byte) TransferGeneratedRequest {
    return TransferGeneratedRequest{Operation: operation, ItemKey: itemKey, Tail: tail}
}

type SelectCharacterGeneratedRequest struct {
    CharacterKey uint64
    Tail         byte
}

func NewSelectCharacterGeneratedRequest(characterKey uint64) SelectCharacterGeneratedRequest {
    return SelectCharacterGeneratedRequest{CharacterKey: characterKey}
}

type ChangeCharacterGeneratedRequest struct {
    Tail byte
}

type KeyedGeneratedRequest struct {
    Token    GeneratedToken
    Selector byte
    Key      uint64
}

type OpaqueGeneratedRequest struct {
    Token GeneratedToken
    Body  []byte
}

type GeneratedCompactStatus struct {
    Status      uint16
    Token       GeneratedToken
    Marker      byte
    SequenceRef uint32
}

func BuildGeneratedCompactStatus(token GeneratedToken, parentSequence uint32) []byte {
    out := make([]byte, 9)
    binary.BigEndian.PutUint16(out[0:2], 200)
    binary.BigEndian.PutUint16(out[2:4], uint16(token))
    out[4] = 0x18
    binary.BigEndian.PutUint32(out[5:9], parentSequence<<4)
    return out
}

type GeneratedSpecialStatus struct {
    Status uint16
    Token  GeneratedToken
    Body   []byte
}

type GeneratedAckRequest0C struct {
    Selector byte
    Key      uint64
}

type GeneratedAckStatus0D struct {
    Status uint16
}
```

Suggested parser behavior:

- Always parse the first two `0x0a` payload bytes as `GeneratedToken`.
- Dispatch fixed bodies for `0x0193`, `0x0195`, `0x01f8`, `0x01f9`, and the
  observed `0x0321` candidate shape.
- Parse `0x00ce` as `KeyedGeneratedRequest` when length is exactly 11:
  token, selector, key. Fall back to `OpaqueGeneratedRequest` for any other
  length.
- Preserve full opaque bodies for `0x02bd` and `0x02be`; use body length and
  digest for matching/logging.
- Parse compact `0x0b` only when `len(payload) == 9`, status is `0x00c8`, and
  byte `0x04` is `0x18`. Otherwise parse status/token and retain opaque body.
- Parse `0x0c` as selector plus big-endian 64-bit key and answer with `0x0d`
  status `0x00c8` on the same context.

## RE Coverage And Remaining Unknown Boundaries

Completed coverage in this pass:

- OPD/stub issues were worked around with Ghidra xrefs and assembly listing.
  The shared submit helper `0x0047676c` still decompiles as a stub, but the
  token-specific submit callsites and token loads are mapped.
- The generated builder cluster is mapped for observed tokens and adjacent
  static-only tokens, including `0x00472814` for `0x02bd`, `0x00472984` for
  `0x02be`, and the `0x0192..0x0196` neighborhood.
- The `0x02bd/0x02be` scheduler at `0x002aac40..0x002aacb8` is mapped to source
  pointer checks, internal copy lengths, copy destinations, and builder calls.
- The old `0x0041a00c` parser label was checked against the loaded ELF and is
  stale/mismapped here. The usable direction-1 generic parser evidence is
  `FUN_00b4e790` around `0x00b4e840`.
- The direct `0x0c` producer around `0x004710f4` was checked and supports the
  selector/key split seen on wire.

Remaining unknown boundaries:

- `0x00ce`, `0x00cd`, and retail `0x01f7` long response bodies are known
  direction-1/schema bodies after parsed status/token, but their internal field
  tables are not proven beyond the diagnostic `0x01f7` schema builders already
  recorded in `internal/bap/server.go`.
- `0x02bd` and `0x02be` have proven token, source-object scheduler, copy-size,
  and wire-size boundaries. Their internal source-object field semantics remain
  opaque, so Go should keep the body bytes while optionally surfacing known diff
  offsets for diagnostics.
- `0x0195` has proven operation, item-key, and tail boundaries. The seven-byte
  tail is typed enough to avoid treating the whole packet as opaque, but its
  subfields are not all named.
- `0x0321` has a proven static builder and one item-key-shaped sample. The
  `u64` plus `u16` split is a candidate struct with an opaque tail name.
- `0x0c` has a proven selector/key split. Selector values remain unnamed.
