# BAP activity/director/control packet structures

Scope: BAP `0x10/0x11`, `0x1c/0x1d`, `0x2a/0x2b`,
`0x12c/0x12d`, and client `0xab` as they appear in the current replay
server and tracked PS3 captures.

This is a structification note, not a semantic spec. Observed constants are
defaults for generators, not proof that the field is constant. When a field is
still opaque, keep it as named raw bytes rather than flattening the whole
packet back into one blob.

## Evidence used

Current capture slices inspected:

| Name used here | Path | Relevant target packets |
| --- | --- | --- |
| `tower-solo-gold` | `captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl` | `0x10/0x11` once, `0x2a/0x2b` eight pairs, no `0x12c/0x12d`, client `0xab` status reports. |
| `vault-demo` | `captures/ps3/traffic/20260609-154432/decrypted/decrypted_bap.jsonl` | `0x10/0x11` twice, `0x2a/0x2b` eight pairs, three `0x12c` and three `0x12d`, client `0xab` status reports. |
| `20260604-peerful` | `captures/ps3/traffic/20260604-192525/decrypted/decrypted_bap.jsonl` | `0x10/0x11` once, `0x2a/0x2b` four pairs, no `0x12c/0x12d`, client `0xab` status reports. This is a peerful comparator, not a solo baseline. |
| `derived-solo-20260601` | `captures/ps3/traffic/20260601-195044/decrypted/decrypted_bap_solo_tower_branch.jsonl` | `0x10/0x11` once, `0x2a/0x2b` eight pairs, no `0x12c/0x12d`, client `0xab` status reports. |

Additional `0x1c/0x1d` challenge examples were taken from
`captures/ps3/traffic/20260528-235922/decrypted/decrypted_bap.jsonl`,
`captures/ps3/traffic/20260529-001245/decrypted/decrypted_bap.jsonl`, and
`captures/ps3/traffic/20260604-192149/decrypted/decrypted_bap.jsonl`, because
the four current activity slices above do not contain `0x1c/0x1d`.

Relevant current notes:

- `notes/bap-packet-map.md` says `0xab`, `0x2a/0x2b`, `0x12/0x13`, and
  `0x15/0x16` are protobuf-like tagged-field messages, while `0x10/0x11` is
  a fixed eight-byte request family and `0x11` can also be an application
  wrapper (`notes/bap-packet-map.md:29-57`).
- `notes/bap-packet-map.md` describes director destination selection as a
  compact `0x2a/0x2b` cluster and notes that some launch transitions include
  server `0x12d` activity-state pushes (`notes/bap-packet-map.md:469-473`).
- `notes/bap-packet-map.md` says the June 1 solo branch has short
  endpoint-free subtype-1 `0x2b` replies, an eight-zero-byte `0x10`, and no
  `0x12d` endpoint (`notes/bap-packet-map.md:474-486`).
- `notes/network-observations.md` keeps `0x2b` player peer records separate
  from `0x12d` world/activity endpoints and records why both rewrite paths
  exist (`notes/network-observations.md:171-217`).
- `notes/bap-structification-inventory.md` triages `0x1c/0x1d`,
  `0x2a/0x2b`, `0xab`, and `0x12c/0x12d` as medium/high priority
  structification targets (`notes/bap-structification-inventory.md:87-92`).

Ghidra MCP was used against program `EBOOT.1.24.elf` on 2026-06-10. Current
v1.24 packet-table anchors found:

| Packet | Current Ghidra evidence |
| --- | --- |
| `0x10` | Getter at `0x00478dcc` returns `0x10`. It has data xrefs including `0x018591e0`, `0x0185e4e8`, `0x0185fb90`, `0x0185fb98`, `0x01862de8`, and several app/route tables under `0x01879500..0x018894c0`. Adjacent `0x00478dd4` is a generic empty/no-return codec stub through `FUN_00d98a24`, so current Ghidra gives the packet id but not a fixed byte parser. The fixed eight-byte request boundary comes from captures and replay matching. |
| `0x11` | Getter at `0x00478ed0` returns `0x11` and has data xrefs `0x01859200`, `0x0185e4f0`, and `0x01863478`; copy helper `0x00478ed8` copies exactly 16 bytes and reports length `0x10`. That helper is registered from the same family as the getter and matches the 16-byte object at captured endpoint response `payload[2:18]` after the generic `00c8` status. |
| app `0x11` wrapper | The wrapper is not a separate BAP packet id in the client table. It is a server-side convention using outer BAP `0x11`, but current Ghidra app descriptor lookup `FUN_005b3b18` proves the wrapper's `AppID` field is meaningful: assembly at `0x005b3b3c..0x005b3b74` loops over 13 app descriptors, calls each descriptor's id getter via `bctrl`, compares that id to the requested id at `0x005b3b58`, and selects the descriptor at `0x005b3b60`. |
| `0x1c` | Getter at `0x00431808` returns `0x1c`; apply/body stub `0x00431810` calls `FUN_00c6449c(in_r7,0,0)`; initializer `0x00431840` sets queue/buffer globals `0x1000`, `0x40`, `0x800`, `1`, `1`. Xrefs include data table entries `0x01857eb0`, `0x01859080`, `0x0187a1c0`, `0x0187a1d8`, plus a code call at `0x00c63bc8` that stores the returned id to state `r29+0x7c`. Current Ghidra therefore identifies the descriptor and apply path, but not the challenge transform. |
| `0x1d` | Getter at `0x004789ec` returns `0x1d`; trace-probe anchors identify `0x00478a04` as the raw `0x1d` serializer and `0x00478a60` as the raw `0x1d` parser. Both helpers copy/validate exactly 9 bytes (`param_3 == 9` and `param_4 > 8` in `0x00478a60`), which proves a compact 9-byte raw `0x1d` descriptor exists in 1.24. The 68/84-byte challenge responses observed on the wire are app-message bodies, not that compact raw helper. |
| `0x2a` | Getter at `0x00477d3c` returns `0x2a`; data xrefs `0x01858d70` and `0x0185e738` register it. Adjacent body `0x00477d44` routes to generic tagged-message codec stub `FUN_00d98a1c`, not a fixed-copy parser, matching the capture/replay model that `0x2a` is protobuf-like. |
| `0x2b` | Getter at `0x00477d94` returns `0x2b`; data xrefs `0x01858d90` and `0x0185e740` register it. Adjacent body `0x00477d9c` also routes to generic tagged-message codec stub `FUN_00d98a1c`. No fixed packet-layer parser exists here; subtype fields are inside the tagged body. |
| `0x12c` | Getter at `0x00478acc` returns `300` (`0x12c`). Helper `0x00478ad4` copies 40 bytes two bytes at a time and advances the stream cursor by `0x28`; parser `0x00478b20` accepts only `param_3 == 0x28` with at least 40 bytes available, copies the same 40 bytes, and reports `0x28`. This is the strongest current fixed-width Ghidra citation in this file. |
| `0x12d` | Getter at `0x00478b78` returns `0x12d` and is registered from data xrefs `0x01859180` and `0x0185e9d8`. Adjacent `0x00478b80` is a generic/no-return stub through `FUN_00d98a0c`, not the old direct payload parser. The trace script's older breakpoints at `0x0051ca78/0x0051cb40/0x0051cb84` are explicitly stale for current direct handler relocation; current 1.24 exploration uses app-message/route-world anchors `0x0033535c`, `0x00338010`, `0x0033925c`, `0x00339440`, `0x0071aba4`, `0x0071abec`, and `0x0091cccc` (`tools/rpcs3_rsp_probe.py:7359-7375`). Those anchors prove the consumer path is activity/world state, while capture/server rewrites prove the byte slots below. |
| `0xab` | Getter at `0x0047c148` returns `0xab`; data xrefs `0x01859400` and `0x0185e820` register it. Adjacent `0x0047c150` routes to generic tagged-message codec stub `FUN_00d98a1c`, which is current evidence that observed client `0xab` status reports are protobuf-like at the packet layer. Nearby current functions `0x0047c1b0`, `0x0047c238`, `0x0047c2b8`, and `0x0047c340` call `FUN_0027d744` with ids `0x2d`, `0x2e`, `0x2f`, and `0x30`; `0x0047ce40` maps source token `0x12d` to internal state byte `3`. The older `0x0051bdf4` inner-id push-container handler remains a stale-program structural analogy only (`progress_logs/packet-re-20260528.md:19`, `progress_logs/packet-re-20260528.md:90`). |

The key result from current RE is that fixed binary packet bodies and
protobuf-like packets split at the packet descriptor layer:

- `0x11` endpoint status and `0x12c` have current fixed-copy helpers with
  exact byte counts.
- `0x2a`, `0x2b`, `0x12d`, and observed client `0xab` are registered through
  generic codec/app-message paths, so their field boundaries must be kept as
  tagged-field or capture-backed substructures where current RE exposes no
  deeper fixed layout.
- The `0x12d` world endpoint slots are not inferred from the getter alone;
  they are the intersection of current route-world trace anchors, three
  endpoint-bearing captures, the physical PS3 UDP-follow evidence, and the
  server's guarded rewrite predicates.

## `0x10/0x11`: endpoint status

There are two different outer `0x11` shapes:

1. The captured `0x10 -> 0x11` endpoint status response.
2. A server-generated application wrapper also carried by outer BAP `0x11`.

Do not share one Go struct for both.

### Captured examples

| Capture | Frame | Direction | Context | Payload |
| --- | ---: | --- | ---: | --- |
| `tower-solo-gold` | order `252`, `0x10` | client to server | `32` | `0000000000000000` |
| `tower-solo-gold` | order `253`, `0x11` | server to client | `32` | `00c8 0000000000000000 ac61389c00007531` |
| `20260604-peerful` | order `362`, `0x10` | client to server | `32` | `0000f1346a3287c2` |
| `20260604-peerful` | order `366`, `0x11` | server to client | `32` | `00c8 0000f1346a3287c2 ac61387500007531` |
| `vault-demo` | order `3160`, `0x10` | client to server | `79` | `0000f1346a33b1ac` |
| `vault-demo` | order `3161`, `0x11` | server to client | `79` | `00c8 0000f1346a33b1ac ac61387500007531` |
| `derived-solo-20260601` | order `2265`, `0x10` | client to server | `72` | `0000000000000000` |
| `derived-solo-20260601` | order `2266`, `0x11` | server to client | `72` | `00c8 0000000000000000 ac61387500007531` |

`ac61387500007531` decodes under the server rewrite model as IP
`172.97.56.117` plus big-endian port `30001` (`0x7531`). In
`tower-solo-gold`, the endpoint bytes are `ac61389c00007531`, or
`172.97.56.156:30001`.

### Offset table: `0x10` request

| Offset | Type | Proposed field | Evidence |
| ---: | --- | --- | --- |
| `0x00..0x08` | `[8]byte` | `ActivityToken` | All current examples above are exactly 8 bytes. Replay allows context shifting for `0x10` only when captured and live payloads are length 8 (`internal/bap/replay.go:7576-7586`). Current Ghidra getter `0x00478dcc` identifies the packet id. The value may be all zero or nonzero; do not require zero. |

### Offset table: captured `0x11` endpoint status

| Offset | Type | Proposed field | Evidence |
| ---: | --- | --- | --- |
| `0x00..0x02` | `u16be` | `Status` | Every captured endpoint response above starts with `00c8`. Replay only rewrites endpoint replies when `len(payload) == 18` and `binary.BigEndian.Uint16(payload[:2]) == 200` (`internal/bap/replay.go:7736-7743`, `internal/bap/replay.go:8904-8910`). |
| `0x02..0x0a` | `[8]byte` | `ActivityToken` | Matches the paired `0x10` request in nonzero examples and remains all zero in zero-token examples. Replay records the live `0x10` token and copies it into `frame.payload[2:10]` for `0x11` (`internal/bap/replay.go:7698-7703`, `internal/bap/replay.go:7736-7743`). |
| `0x0a..0x0e` | `net.IP[4]` | `ActivityBAPIPv4` | Replay endpoint rewrite copies the configured IPv4 bytes to `out[10:14]` (`internal/bap/replay.go:8904-8925`). The captured bytes decode to `172.97.56.117` or `172.97.56.156`. |
| `0x0e..0x12` | `u32be` | `ActivityBAPPort` | Replay endpoint rewrite writes the configured port with `binary.BigEndian.PutUint32(out[14:18])` (`internal/bap/replay.go:8904-8926`). Captured `0x00007531` is decimal `30001`. |

Ghidra note: current v1.24 helper `0x00478ed8` copies 16 bytes and reports
`0x10`; that aligns with the 16-byte object at `payload[2:18]` after the
generic `00c8` status. The stale log's old `0x00416d80` and `0x00416df0`
eight-byte helper names are historical for the older loaded program
(`progress_logs/packet-re-20260528.md:24-25`), not current v1.24 addresses.

### Proposed Go

```go
type ActivityEndpointRequest struct {
    ActivityToken [8]byte // may be zero in no-peer/solo branches
}

type ActivityEndpointStatus struct {
    Status          uint16 // observed 200, but keep settable
    ActivityToken   [8]byte
    ActivityBAPIPv4 [4]byte
    ActivityBAPPort uint32 // big-endian on wire
}

func BuildActivityEndpointStatus(req ActivityEndpointRequest, ip [4]byte, port uint32) []byte {
    out := make([]byte, 18)
    binary.BigEndian.PutUint16(out[0:2], 200)
    copy(out[2:10], req.ActivityToken[:])
    copy(out[10:14], ip[:])
    binary.BigEndian.PutUint32(out[14:18], port)
    return out
}
```

## Outer `0x11`: application wrapper

This is not the `0x10 -> 0x11` status reply. It is a server-generated wrapper
implemented by `encryptedAppPush`.

### Offset table

| Offset | Type | Proposed field | Evidence |
| ---: | --- | --- | --- |
| `0x00` | `u8` | `Variant` | `encryptedAppPush` writes `payload[0] = 1` (`internal/bap/server.go:1699-1702`). |
| `0x01..0x05` | `u32be` | `AppID` | `encryptedAppPush` writes `appID` at `payload[1:5]` (`internal/bap/server.go:1699-1703`). Existing push modes use app ids such as `0x1d`, `0x1e`, and app-wrapped `0x12d` experiments. |
| `0x05..0x09` | `u32be` | `AppPayloadLen` | `encryptedAppPush` writes `len(appPayload)` at `payload[5:9]` (`internal/bap/server.go:1699-1704`). |
| `0x09..0x0d` | `u32be` | `Sequence` | `encryptedAppPush` writes `seq` at `payload[9:13]` and also uses the same `seq` for the outer encrypted BAP message (`internal/bap/server.go:1699-1706`). |
| `0x0d..` | `[]byte` | `AppPayload` | `encryptedAppPush` copies the app payload at `payload[13:]` (`internal/bap/server.go:1699-1706`). |

### Proposed Go

```go
type AppWrapper11 struct {
    Variant       byte
    AppID         uint32
    AppPayloadLen uint32
    Sequence      uint32
    AppPayload    []byte
}

func BuildAppWrapper11(appID, seq uint32, payload []byte) []byte {
    out := make([]byte, 13+len(payload))
    out[0] = 1
    binary.BigEndian.PutUint32(out[1:5], appID)
    binary.BigEndian.PutUint32(out[5:9], uint32(len(payload)))
    binary.BigEndian.PutUint32(out[9:13], seq)
    copy(out[13:], payload)
    return out
}
```

## `0x1c/0x1d`: application challenge branch

The four primary activity slices did not contain `0x1c/0x1d`. Other captures
show the pair as a server-initiated challenge followed by a client response.
Replay code treats it as an immediate server frame after selected `0x10`
endpoint exchanges, then queues the next client `0x1d` exchange
(`internal/bap/replay.go:5366-5382`).

Current 1.24 RE splits this into two related surfaces:

- App-message `0x1c`: descriptor id getter `0x00431808`, body/apply stub
  `0x00431810`, and initializer `0x00431840`. The initializer writes queue or
  buffer limits `0x1000`, `0x40`, `0x800`, `1`, and `1`, so this is a
  stateful app-message descriptor rather than a simple fixed byte-copy pair.
  A real caller at `0x00c63bc8` calls the getter and stores the returned id
  into state at `r29+0x7c`, showing the descriptor id is selected by stateful
  app logic.
- Raw/client `0x1d`: descriptor id getter `0x004789ec`; serializer
  `0x00478a04` copies 9 bytes and advances the source cursor by 9; parser
  `0x00478a60` accepts only `param_3 == 9` and at least 9 bytes, copies the
  9-byte object, and reports length 9. The capture examples below are larger
  app challenge responses; do not force those 68/84-byte bodies into the raw
  9-byte helper.

### Captured examples

| Capture | Packet | Direction | Context | Length | Head |
| --- | --- | --- | ---: | ---: | --- |
| `20260528-235922` | `0x1c` order `3822` | server to client | `177` | `84` | `00000050 c51ef01c 40a62b4e ...` |
| `20260528-235922` | `0x1d` order `3824` | client to server | `168` | `84` | `00000050 00000000 6a193c24 6e6e6e6e...` |
| `20260604-192149` | `0x1c` order `557` | server to client | `12` | `68` | `00000040 217f8309 5714fdba ...` |
| `20260604-192149` | `0x1d` order `559` | client to server | `32` | `68` | `00000040 00000000 6a223350 6e6e6e6e...` |
| `20260529-001245` | `0x1c` order `11462` | server to client | `62` | `84` | `00000050 2f03f54e a8ce2bb8 ...` |
| `20260529-001245` | `0x1d` order `11464` | client to server | `138` | `84` | `00000050 00000000 6a193e00 6e6e6e6e...` |

### Offset table: `0x1c` challenge

| Offset | Type | Proposed field | Evidence |
| ---: | --- | --- | --- |
| `0x00..0x04` | `u32be` | `ChallengeLen` | In all three examples, this word is `payload_len - 4`: `0x50` for 84-byte payloads and `0x40` for 68-byte payloads. Replay's built-in May 28 challenge begins with `00000050` and is sent as `0x1c` (`internal/bap/replay.go:5401-5412`). Current Ghidra `0x00431810` routes through an app apply helper rather than copying a fixed-size object, so capture length is the field-boundary evidence. |
| `0x04..0x04+ChallengeLen` | `[]byte` | `ChallengeBytes` | The remaining bytes are high-entropy and variable across captures. The app descriptor initializer `0x00431840` sets nontrivial queue/buffer state, and trace-probe labels around `0x005b34ac..0x005b35dc` are for inbound app-message descriptor lookup/parser/apply. This body is an opaque app challenge blob at this layer. |

### Offset table: `0x1d` response

| Offset | Type | Proposed field | Evidence |
| ---: | --- | --- | --- |
| `0x00..0x04` | `u32be` | `ResponseLen` | In all three examples, this word is `payload_len - 4`: `0x50` for 84-byte payloads and `0x40` for 68-byte payloads. |
| `0x04..0x08` | `u32be` | `ReservedOrStatus` | All three client responses have `00000000` here, while the following bytes are not zero. Treat as a separate observed word because it is aligned and repeated, but do not require zero without parser evidence. |
| `0x08..0x04+ResponseLen` | `[]byte` | `ResponseBytes` | Remaining bytes vary and include a recurring `6e6e6e6e6e6e6e6e` run near the head. Current Ghidra `0x00478a04/0x00478a60` proves a separate 9-byte raw `0x1d` helper exists, but these captured 68/84-byte responses are app-message bodies, so keep the long body opaque and length-delimited. |

### Offset table: compact raw `0x1d` helper

This helper is not the long challenge response above. It is included because it
is the current v1.24 parser/serializer pair found for descriptor `0x1d`.

| Offset | Type | Proposed field | Evidence |
| ---: | --- | --- | --- |
| `0x00` | `u8` | `AccountIndex` | Server trampoline `raw1DTrampolinePayload` writes account index at byte 0 (`internal/bap/server.go:5849-5854`). Trace-probe labels identify `0x00350588` as a raw `0x1d` owner activation/store point and `0x00355760` as an account-state parent entry (`tools/rpcs3_rsp_probe.py:1032-1035`). |
| `0x01` | `u8` | `PrivateSlot` | Server trampoline writes private slot at byte 1. Ghidra `0x00478a04` and `0x00478a60` copy byte 1 as part of the 9-byte fixed object. |
| `0x02` | `u8` | `CurrentSlot` | Server trampoline writes current slot at byte 2. Ghidra copies byte 2 as part of the same fixed object. |
| `0x03..0x09` | `[6]byte` | `RawTail` | Server trampoline leaves the tail zeroed. Ghidra copies all bytes through offset 8 and reports length 9, so the tail is part of the raw object even if current probes only name the first three selector bytes. |

### Proposed Go

```go
type AppChallenge1C struct {
    ChallengeLen   uint32
    ChallengeBytes []byte
}

type AppChallengeResponse1D struct {
    ResponseLen      uint32
    ReservedOrStatus uint32
    ResponseBytes    []byte
}

type Raw1DSelector struct {
    AccountIndex byte
    PrivateSlot  byte
    CurrentSlot  byte
    RawTail      [6]byte
}
```

## `0x2a/0x2b`: director/activity tagged-field family

`0x2a` requests and `0x2b` responses are protobuf-like tagged-field messages:
varint tags, varint values, and length-delimited nested records. This is
called out in current packet notes (`notes/bap-packet-map.md:29-35`,
`notes/bap-packet-map.md:56`) and implemented in replay helper logic
(`internal/bap/replay.go:7768-7819`).

The four primary captures all show subtypes `1`, `2`, `3`, and `4`. The
server currently uses subtype equality as the replay matching rule
(`internal/bap/replay.go:7576-7586`) and extracts subtype from the compact
request prefix `08 02 10 <subtype>` (`internal/bap/replay.go:7592-7597`).

Current Ghidra supports this tagged-message interpretation rather than a fixed
byte struct. `0x00477d3c` and `0x00477d94` return the packet ids for `0x2a`
and `0x2b`; both adjacent descriptor bodies (`0x00477d44` and `0x00477d9c`)
route to generic codec stub `FUN_00d98a1c`. There is no current fixed-copy
helper comparable to `0x12c` for these ids. The correct Go representation is
therefore "protobuf-like field set with named common fields and raw
subtype-specific payloads", not a byte-offset struct for the whole packet.

The exact current table evidence:

| Packet | Getter | Registered from | Codec body |
| --- | --- | --- | --- |
| `0x2a` | `0x00477d3c` returns `0x2a` | data xrefs `0x01858d70`, `0x0185e738` | `0x00477d44 -> FUN_00d98a1c` |
| `0x2b` | `0x00477d94` returns `0x2b` | data xrefs `0x01858d90`, `0x0185e740` | `0x00477d9c -> FUN_00d98a1c` |

### Common request fields

These are offsets from representative compact requests. In a real parser, use
protobuf tag scanning because varint field widths can change.

| Field | Wire | Proposed field | Evidence |
| ---: | --- | --- | --- |
| `1` | varint, tag `0x08` | `ProtocolOrMode` | Every inspected `0x2a` starts with field `1 = 2`, for example `tower-solo-gold` order `226` begins `08 02 ...`, `20260604-peerful` order `231` begins `08 02 ...`, and `vault-demo` order `2899` begins `08 02 ...`. Current notes identify this common request field as `1=2` (`notes/bap-packet-map.md:56`). |
| `2` | varint, tag `0x10` | `Subtype` | Observed values are `1`, `2`, `3`, and `4`. Replay extracts subtype by requiring `payload[0] == 0x08` and `payload[2] == 0x10`, then returning `payload[3]` (`internal/bap/replay.go:7592-7597`). |
| `3` | varint, tag `0x18` | `RequestTokenRaw` | Present in all inspected requests and mirrored as response field `2`. Replay saves the raw varint value from request tag `0x18` and later rewrites response tag `0x10` with the same raw bytes (`internal/bap/replay.go:7704-7710`, `internal/bap/replay.go:7755-7765`). |
| `4` | varint, tag `0x20` | `UnkField4` | Present as `0` in subtype `1`, `2`, and `3` examples such as `tower-solo-gold` orders `228`, `231`, and `516`; absent from the shortest subtype `4` examples. Treat as optional. |
| `5` | varint, tag `0x28` | `AccountOrSessionKeyRaw` | Present in subtype `1`, `2`, and `3` examples with raw varint `fbf5a0f90d`, decoded by the local parser as `3743955707`; absent from shortest subtype `4`. Keep raw because its semantic role is not proven. |
| `7` | length-delimited, tag `0x3a` | `Subtype1Payload` | Present in subtype `1` examples. `tower-solo-gold` order `231` has field `7` length `77`; `20260604-peerful` order `231` has field `7` length `77`; `vault-demo` order `2899` has field `7` length `77`. |
| `8` | length-delimited, tag `0x42` | `Subtype2Payload` | Present in subtype `2` examples. `tower-solo-gold` order `228` has field `8` length `88`; `vault-demo` order `234` has field `8` length `88`; these contain nested endpoint-looking records. |
| `9` | length-delimited, tag `0x4a` | `Subtype3Payload` | Present in subtype `3` requests such as `tower-solo-gold` order `516`, which ends with `4a 05 08 98 b6 c4 0f`; response is a compact subtype-3 status. |
| `11` | length-delimited, tag `0x5a` | `CommonNestedAccountPayload` | Present in subtype `1`, `2`, and `4` examples. Subtype `4` shortest request is mostly fields `1`, `2`, `3`, and `11`, for example `tower-solo-gold` order `226`: `... 5a 0c 08 fbf5a0f90d 10 c8cb80f605`. |

The nested payload field number is subtype-correlated in observed traffic. A
parser should keep all unknown fields and use the `Subtype` value only to
select a typed view when a matching field is present.

### Common response fields

| Offset/field | Type | Proposed field | Evidence |
| --- | --- | --- | --- |
| `0x00..0x02` | `u16be` | `Status` | Every inspected `0x2b` response begins `00c8`. `capturedTwoBStatusSubtype` only accepts responses with first two bytes `0x00c8` and field tag `0x08` at payload byte 2 (`internal/bap/replay.go:7599-7607`). |
| field `1`, tag `0x08` | varint | `Subtype` | Mirrors request field `2`. Replay uses this to remember/replay statuses by subtype (`internal/bap/replay.go:4668-4680`) and to synthesize subtype-3 status (`internal/bap/replay.go:4718-4729`). |
| field `2`, tag `0x10` | varint raw | `RequestTokenRaw` | Mirrors request field `3`. Replay rewrites this raw varint from the live request token (`internal/bap/replay.go:7755-7765`). |
| subtype-specific fields | tagged | `SubtypePayload` | The remaining field number depends on subtype: subtype `1` uses field `3` (`0x1a`) for peer/no-peer status, subtype `2` uses field `5` (`0x2a`) in current compact responses, subtype `3` uses zero-length field `5` (`2a 00`), and subtype `4` uses field `4` (`0x22`) for a larger nested body. These shapes are visible in the examples below and in synthetic builders (`internal/bap/replay.go:4718-4729`, `internal/bap/replay.go:9026-9041`). |

### Subtype response typed views

| Subtype | Response typed view | Current boundary evidence |
| ---: | --- | --- |
| `1` | `Status`, `Subtype`, `RequestTokenRaw`, field `3` body. Field `3` is either compact no-peer body `10 90 03` or one or more peer-record containers. | `rewriteCapturedTwoBPeerRecordToNoPeers` preserves `00c8 08 01 10 <token>` and emits `1a 03 10 90 03` (`internal/bap/replay.go:9732-9745`). Peerful captures carry length-delimited `0a 3c <60-byte-record>` entries inside this same field family. |
| `2` | `Status`, `Subtype`, `RequestTokenRaw`, field `5` body. Observed compact body is a nested varint status such as `08 98 b6 c4 0f` or `08 c7 d4 cd 0f`. | Captures show 21- or 22-byte responses; replay rewrites only the raw request token field and otherwise leaves the subtype body intact. |
| `3` | `Status`, `Subtype`, `RequestTokenRaw`, zero-length field `5`. | Synthetic launch/status builder emits `00c8 08 03 10 <token> 2a 00`; capture responses match this compact shape. |
| `4` | `Status`, `Subtype`, `RequestTokenRaw`, field `4` body. | Captures show 188/189-byte responses beginning `00c8 08 04 10 <token> 22 ab 01 ...`; packet-level Ghidra routes through generic codec, so this is stored as raw nested body for now. |

### Subtype examples and branch notes

| Subtype | Request example | Response example | Current interpretation |
| ---: | --- | --- | --- |
| `1` | `tower-solo-gold` order `231`, ctx `27`, len `111`; `20260604-peerful` order `231`, ctx `26`, len `112`; `vault-demo` order `2899`, ctx `67`, len `111` | No-peer: `tower-solo-gold` order `232`, len `19`, payload `00c8 08 01 10 <token> 1a 03 10 90 03`. Peer-bearing: `20260604-peerful` order `232`, len `108`, with one 60-byte peer record; `vault-demo` order `238`, len `209`, with two 60-byte peer records. | Player peer/no-peer status. Network notes say endpoint-bearing `0x2b` records trigger UDP to peers and replay `none` rewrites subtype-1 to a short no-peer response (`notes/network-observations.md:150-187`). |
| `2` | `tower-solo-gold` order `228`, ctx `26`, len `118`; `vault-demo` order `234`, ctx `26`, len `119` | Compact field-5 status, for example `tower-solo-gold` order `229`, payload `00c8 08 02 10 <token> 2a 05 08 98b6c40f`. | Opaque director/activity status. Field `8` request payload includes nested endpoint-looking material, but the compact response does not install peers by itself. |
| `3` | `tower-solo-gold` order `516`, ctx `45`, len `30`; `vault-demo` order `382`, ctx `30`, len `30` | `00c8 08 03 10 <token> 2a 00`, for example `tower-solo-gold` order `517`. | Launch/status poll-like subtype. Replay can synthesize this exact compact status for subtype `3` and append deferred launch-tail frames (`internal/bap/replay.go:4718-4736`). |
| `4` | `tower-solo-gold` order `226`, ctx `25`, len `29`; `vault-demo` order `232`, ctx `25`, len `28` | Large field-4 response, for example `tower-solo-gold` order `227`, len `189`. | Opaque activity/director preflight summary. Current notes call this a protobuf-like pair and show the same field family (`progress_logs/packet-re-20260528.md:93`). |

### Subtype-1 peer record inside `0x2b`

Replay detects peer records by scanning a `0x2b` payload for `0a 3c` followed
by 60 bytes, then checking that two sockaddr slots are nonzero and have
nonzero little-endian ports (`internal/bap/replay.go:9056-9068`,
`internal/bap/replay.go:9103-9115`).

| Record offset | Type | Proposed field | Evidence |
| ---: | --- | --- | --- |
| `0x00..0x08` | `[8]byte` | `PeerRecordHead` | This region is left untouched by replay endpoint rewriting and varies across captures. Keep opaque. |
| `0x08..0x0e` | `DemonwareSockAddr` | `PrivateEndpoint` | Replay rewrites `record[8:14]` for every detected peer record (`internal/bap/replay.go:8958-8963`). `demonwareSockAddrForEndpoint` encodes IPv4 bytes followed by little-endian u16 port (`internal/bap/replay.go:9084-9100`). In `20260604-peerful` order `232`, this decodes as `192.168.1.9:3074`. |
| `0x0e..0x1a` | `[12]byte` | `UnkPeerFlagsA` | Replay does not alter this span. It sits between the two endpoint slots. Current packet-layer Ghidra only reaches the generic tagged-message codec, so this span stays opaque. |
| `0x1a..0x20` | `DemonwareSockAddr` | `PublicEndpoint` | Replay rewrites `record[26:32]` (`internal/bap/replay.go:8958-8963`). In `20260604-peerful` order `232`, this decodes as `181.133.193.153:3074`. |
| `0x20..0x24` | `[4]byte` | `UnkPeerKeyPrefix` | Replay does not alter this span. It sits immediately before the likely key and varies with the record. Keep it separate because the final 16 bytes have stronger evidence. |
| `0x24..0x34` | `[16]byte` | `LikelyBDSecurityKey` | Network notes infer the final 16 bytes of the 60-byte record are likely `bdSecurityKey` from repeated capture comparison (`notes/network-observations.md:282-285`). This is still an inferred name, but the 16-byte boundary is useful for structification. |
| `0x34..0x3c` | `[8]byte` | `UnkPeerTail` | Replay does not alter this span; keep opaque. |

Observed peer-record endpoints from this pass:

| Capture/frame | Private endpoint | Public endpoint |
| --- | --- | --- |
| `20260604-peerful` order `232`, ctx `26` | `192.168.1.9:3074` | `181.133.193.153:3074` |
| `vault-demo` order `238`, ctx `27`, record 1 | `192.168.1.101:3074` | `199.202.22.1:3074` |
| `vault-demo` order `238`, ctx `27`, record 2 | `10.0.0.85:3074` | `76.18.204.188:3074` |
| `vault-demo` order `2900`, ctx `67` | `10.0.0.85:3074` | `76.18.204.188:3074` |

### Proposed Go

```go
type ProtoVarintRaw []byte

type ProtoMessageRaw struct {
    Fields []ProtoFieldRaw
}

type ProtoFieldRaw struct {
    Number int
    Wire   int
    RawTag byte
    Raw    []byte // encoded value bytes, not including the tag
}

type DirectorActivityRequest2A struct {
    ProtocolOrMode          uint64
    Subtype                 uint64
    RequestTokenRaw         ProtoVarintRaw
    UnkField4               *uint64
    AccountOrSessionKeyRaw  ProtoVarintRaw
    SubtypePayloadFieldNum  int
    SubtypePayload          []byte
    CommonNestedAccountBody []byte
    UnknownFields           []ProtoFieldRaw
}

type DirectorActivityStatus2B struct {
    Status          uint16
    Subtype         uint64
    RequestTokenRaw ProtoVarintRaw
    SubtypePayload  []ProtoFieldRaw
}

type DemonwareSockAddr struct {
    IPv4 [4]byte
    Port uint16 // little-endian on wire
}

type TwoBPeerRecord60 struct {
    PeerRecordHead   [8]byte
    PrivateEndpoint  DemonwareSockAddr
    UnkPeerFlagsA    [12]byte
    PublicEndpoint   DemonwareSockAddr
    UnkPeerKeyPrefix [4]byte
    LikelyBDSecurityKey [16]byte
    UnkPeerTail      [8]byte
}

func BuildNoPeerSubtype1Status(token ProtoVarintRaw) []byte {
    out := []byte{0x00, 0xc8, 0x08, 0x01, 0x10}
    out = append(out, token...)
    return append(out, 0x1a, 0x03, 0x10, 0x90, 0x03)
}

func BuildSubtype3Status(token ProtoVarintRaw) []byte {
    out := []byte{0x00, 0xc8, 0x08, 0x03, 0x10}
    out = append(out, token...)
    return append(out, 0x2a, 0x00)
}
```

## `0x12c/0x12d`: activity-state/world endpoint

`0x12c` is a fixed 40-byte client request in the inspected captures and has
strong current Ghidra support for that width. `0x12d` is a 116-byte server
push in current endpoint-bearing captures. It carries endpoint-like fields that
must stay separate from `0x2b` player peer records.

Current 1.24 RE coverage:

- `0x12c` is structurally recovered at the packet descriptor layer. Getter
  `0x00478acc` returns `0x12c`; serializer/copy helper `0x00478ad4` copies
  exactly `0x28` bytes and advances by `0x28`; parser `0x00478b20` rejects
  anything except `param_3 == 0x28` with at least 40 bytes available, then
  reports length `0x28`.
- `0x12d` is identified at the descriptor layer but not as a fixed-copy
  parser. Getter `0x00478b78` returns `0x12d` and is registered from data
  xrefs `0x01859180` and `0x0185e9d8`; adjacent `0x00478b80` is a generic
  stub through `FUN_00d98a0c`. The old `0x0051ca78` direct-handler tracepoints
  remain in `tools/rpcs3_rsp_probe.py` only as stale correlation anchors. The
  current route/world consumer coverage is the `activity-state-v124` probe set:
  `0x0033535c`, `0x00338010`, `0x0033925c`, `0x00339440`, `0x0071aba4`,
  `0x0071abec`, and `0x0091cccc` (`tools/rpcs3_rsp_probe.py:7359-7375`).
- Physical PS3 runs prove the `0x12d` endpoint fields are consumed by the UDP
  layer: after rewriting the `0x12d` world IP to the Mac, the first 78-byte
  world UDP packet begins with the four-byte token that follows the IP in the
  rewritten `0x12d` payload (`notes/network-observations.md:220-251`).

### `0x12c` examples

`vault-demo` has three `0x12c` requests:

| Frame | Context | Payload summary |
| ---: | ---: | --- |
| order `716` | `38` | marker `0024`, endpoint A `192.168.0.102:3074`, fixed mask `00ff00ff000000ff00ff0000`, endpoint B `170.80.95.7:3074`, tail `280dfcf836cd0200000000000002`. |
| order `716` | `39` | marker `0024`, endpoint A `192.168.1.7:3074`, fixed mask `00ff00ff000000ff00ff0000`, endpoint B `161.10.214.128:3074`, tail `fc0fe6dac97e0200000000000002`. |
| order `3541` | `80` | marker `0024`, endpoint A `192.168.1.155:3074`, fixed mask `00ff00ff000000ff00ff0000`, endpoint B `71.120.19.76:3074`, tail `f8d0ac8343a30200000000000002`. |

### Offset table: `0x12c` request

| Offset | Type | Proposed field | Evidence |
| ---: | --- | --- | --- |
| `0x00..0x02` | `u16be` | `MarkerOrLen` | Observed as `0024` in all three `vault-demo` requests. Current Ghidra helper `0x00478ad4` copies a 40-byte object and `0x00478b20` validates length `0x28`, so this is inside a fixed binary object, not a protobuf tag. Do not assume the value must be `0x24` without handler semantics. |
| `0x02..0x08` | `DemonwareSockAddr` | `EndpointA` | Bytes decode as IPv4 plus little-endian port, the same 6-byte encoding used by replay's `demonwareSockAddrForEndpoint` (`internal/bap/replay.go:9084-9100`). Examples above decode to local/private endpoints. |
| `0x08..0x14` | `[12]byte` | `EndpointMaskOrFlags` | Observed as `00ff00ff000000ff00ff0000` in all three `vault-demo` requests. This exact 12-byte mask is also the marker replay checks inside `0x12d` (`internal/bap/replay.go:9010-9023`), so keep it as a separate field. |
| `0x14..0x1a` | `DemonwareSockAddr` | `EndpointB` | Same 6-byte sockaddr encoding as `EndpointA`; examples decode to public/remote-looking endpoints. |
| `0x1a..0x28` | `[14]byte` | `StateTail` | Remaining 14 bytes vary per request and include repeated trailing `00000000000002`. Ghidra fixes total object size at `0x28`, so this tail should not be merged into the preceding sockaddr. In the paired `0x12d` responses, this exact tail reappears at `payload[0x34:0x42]` after a two-byte `020c` prefix. |

### `0x12d` examples

`vault-demo` has three 116-byte `0x12d` server pushes:

| Frame | Context | Endpoint slots | World IP/token |
| ---: | ---: | --- | --- |
| order `723` | `22` | A `192.168.1.7:3074`, B `161.10.214.128:3074` | marker `0c020004`, IP `3.237.246.205`, token `aae1b8b0` |
| order `724` | `23` | A `192.168.0.102:3074`, B `170.80.95.7:3074` | marker `0c020004`, IP `3.237.246.205`, token `004f9952` |
| order `3554` | `49` | A `192.168.1.155:3074`, B `71.120.19.76:3074` | marker `0c020004`, IP `3.237.246.205`, token `faa55391` |

### Offset table: `0x12d` activity-state push

| Offset | Type | Proposed field | Evidence |
| ---: | --- | --- | --- |
| `0x00..0x10` | `[16]byte` | `HeaderKeyOrNonce` | Varies across the three `vault-demo` pushes. Server experiment `mode16ActivityPayload` deliberately writes a 16-byte ASCII key at this offset (`internal/bap/server.go:5819-5824`), which supports a 16-byte boundary without proving the retail value's semantic role. |
| `0x10..0x18` | `u64be` | `HeaderQword` | Varies across retail pushes. Server experiment `mode16ActivityPayload` writes a big-endian `u64` at this offset (`internal/bap/server.go:5819-5825`). Keep the field settable; observed values are not constants. |
| `0x18..0x1a` | `u16be` | `MarkerOrLen` | Observed as `0024` in all three `vault-demo` pushes. Replay only treats a `0x12d` payload as endpoint-bearing if `payload[0x18:0x1a] == 00 24` (`internal/bap/replay.go:9010-9016`). |
| `0x1a..0x20` | `DemonwareSockAddr` | `EndpointA` | Replay rewrites `out[0x1a:0x20]` with the configured sockaddr (`internal/bap/replay.go:8967-8996`). Examples decode as the matching `0x12c` endpoint A values. |
| `0x20..0x2c` | `[12]byte` | `EndpointMaskOrFlags` | Replay requires this exact 12-byte marker before rewriting (`internal/bap/replay.go:9010-9023`). Observed as `00ff00ff000000ff00ff0000` in all three examples. |
| `0x2c..0x32` | `DemonwareSockAddr` | `EndpointB` | Replay rewrites `out[0x2c:0x32]` (`internal/bap/replay.go:8967-8996`). Examples decode as the matching `0x12c` endpoint B values. |
| `0x32..0x34` | `u16be` | `StateTailPrefix` | Observed as `020c` in all three `vault-demo` pushes. This is separate because the following 14 bytes exactly match the paired `0x12c.StateTail`. |
| `0x34..0x42` | `[14]byte` | `RequestStateTail` | Matches the `0x12c` request tail for the corresponding endpoint pair: order `723` matches `0x12c` context `39`, order `724` matches context `38`, and order `3554` matches context `80`. This is a capture-backed field boundary independent of semantic naming. |
| `0x42..0x68` | `[38]byte` | `OpaqueStateDigest` | Replay leaves this span untouched. It varies across all three pushes and sits between the echoed request tail and the world endpoint marker. Keep opaque. |
| `0x68..0x6a` | `u16be` | `WorldEndpointKind` | Observed as `0x0c02` in capture-backed endpoint pushes. Server synthetic `mode16ActivityPayload` writes a separate u16 at `0x68`, so the two-byte boundary is plausible even though synthetic values differ (`internal/bap/server.go:5819-5832`). |
| `0x6a..0x6c` | `u16be` | `WorldIPLenOrType` | Observed as `0x0004`, matching the following IPv4 length. Replay's predicate currently checks the combined four bytes `0c020004` (`internal/bap/replay.go:9010-9023`). |
| `0x6c..0x70` | `net.IP[4]` | `WorldIPv4` | Replay rewrites this IPv4 slot separately from the sockaddr slots (`internal/bap/replay.go:8967-8996`). Network notes identify captured bytes `03 ed f6 cd` as AWS-like world endpoint `3.237.246.205` and show physical clients following it with UDP (`notes/network-observations.md:189-229`). |
| `0x70..0x74` | `[4]byte` | `WorldUDPToken` | Network notes say PS3 world UDP packets start with the four-byte token after the rewritten IP, for example tokens `50caaa8d`, `bef7ded7`, and related examples (`notes/network-observations.md:219-251`). In these `vault-demo` frames, the observed tokens are `aae1b8b0`, `004f9952`, and `faa55391`. |

### Proposed Go

```go
type ActivityStateRequest12C struct {
    MarkerOrLen         uint16
    EndpointA           DemonwareSockAddr
    EndpointMaskOrFlags [12]byte
    EndpointB           DemonwareSockAddr
    StateTail           [14]byte
}

type ActivityStatePush12D struct {
    HeaderKeyOrNonce    [16]byte
    HeaderQword         uint64
    MarkerOrLen         uint16
    EndpointA           DemonwareSockAddr
    EndpointMaskOrFlags [12]byte
    EndpointB           DemonwareSockAddr
    StateTailPrefix     uint16
    RequestStateTail    [14]byte
    OpaqueStateDigest   [38]byte
    WorldEndpointKind   uint16
    WorldIPLenOrType    uint16
    WorldIPv4           [4]byte
    WorldUDPToken       [4]byte
}

func LooksLikeEndpointActivityState12D(p []byte) bool {
    return len(p) == 0x74 &&
        bytes.Equal(p[0x18:0x1a], []byte{0x00, 0x24}) &&
        bytes.Equal(p[0x20:0x2c], []byte{0x00, 0xff, 0x00, 0xff, 0x00, 0x00, 0x00, 0xff, 0x00, 0xff, 0x00, 0x00}) &&
        bytes.Equal(p[0x68:0x6c], []byte{0x0c, 0x02, 0x00, 0x04})
}
```

Synthetic old builders in `internal/bap/server.go` create 0x74- and
0x80-byte activity payload experiments (`internal/bap/server.go:5798-5816`).
Those are scaffolding for local probes. The capture-backed `0x12d` struct
above is the current endpoint-bearing shape: 0x74 bytes, two Demonware
sockaddrs, an echoed `0x12c` tail, a world IPv4 slot, and a four-byte UDP
token.

## Client `0xab`: status report / container

There are two things to keep separate:

1. Historical/server-side `0xab` push-container handling, where the stale
   program handler reads an inner two-byte BAP id and enqueues a simulation
   event (`progress_logs/packet-re-20260528.md:19`,
   `progress_logs/packet-re-20260528.md:90`).
2. Observed client-to-server `0xab` status reports in the current captures.
   These start as protobuf-like tagged fields, not as a two-byte inner BAP id.

Current packet notes explicitly say retail client `0xab` payloads are
protobuf-like and contain session/network/status strings, including
`NO CONNECTION` (`notes/bap-packet-map.md:53`,
`notes/bap-structification-inventory.md:91`).

Current 1.24 Ghidra supports the observed-client-report interpretation.
Getter `0x0047c148` returns `0xab` and is registered from data xrefs
`0x01859400` and `0x0185e820`; adjacent body `0x0047c150` routes to generic
tagged-message codec stub `FUN_00d98a1c`. That is the same stub family used by
`0x2a/0x2b`, and it is not the stale `0x0051bdf4` inner-id container handler.
Nearby current functions are useful context but not direct wire parsers:
`0x0047c1b0`, `0x0047c238`, `0x0047c2b8`, and `0x0047c340` enqueue/internalize
ids `0x2d..0x30` through `FUN_0027d744`, while `0x0047ce40` maps source token
`0x12d` to internal state byte `3`. Treat those as state-machine evidence that
activity-world status reports interact with the same route/generated-id area,
not as byte offsets inside the `0xab` payload.

### Captured examples

| Capture | Frame | Context | Length | Notes |
| --- | ---: | ---: | ---: | --- |
| `tower-solo-gold` | order `505` | `44` | `2402` | Top-level starts `08 02 10 02 22 db 12 ...`; contains ASCII `tiger.service`, repeated `User_1`, endpoint strings beginning `172.`, and two `NO CONNECTION` strings. |
| `tower-solo-gold` | order `562` | `52` | `532` | Top-level starts `08 02 10 02 22 8d 04 ...`; contains endpoint string beginning `172.` and three `NO CONNECTION` strings. |
| `20260604-peerful` | order `3894` | `47` | `2678` | Same top-level shape with larger body. |
| `vault-demo` | order `2839` | `48` | `2916` | Same top-level shape with peer/session material. |

### Offset/table: observed client status report

| Offset/field | Type | Proposed field | Evidence |
| --- | --- | --- | --- |
| field `1`, offset `0x00`, tag `0x08` | varint | `ReportKindOrVersion` | `tower-solo-gold` order `505` begins `08 02`; order `562` also begins `08 02`. Current notes classify `0xab` as protobuf-like for these retail client payloads (`notes/bap-packet-map.md:53`). |
| field `2`, offset `0x02`, tag `0x10` | varint | `ReportSubtypeOrChannel` | Same examples begin `08 02 10 02`. Keep the observed value settable; captures are narrow. Current Ghidra `0x0047c150 -> FUN_00d98a1c` supports a tagged-field parse rather than a two-byte inner id. |
| field `4`, offset `0x04`, tag `0x22` | length-delimited | `ReportBody` | In `tower-solo-gold` order `505`, length varint `db 12` gives body length `2395`, body begins at offset `0x07`; total payload length is `2402`. In order `562`, length varint `8d 04` gives body length `525`, body begins at `0x07`, total length `532`. The tag/length/body split is protobuf-like and matches the generic codec registration. |
| nested body | tagged/strings/raw | `OpaqueReportBody` | Body contains further protobuf-like nested fields and ASCII strings. For order `505`, strings were observed at offsets `0x3db` (`tiger.service`), `0x6da` and `0x838` (`172.` endpoints), and `0x84e`/`0x85e` (`NO CONNECTION`). These are diagnostic strings, not fixed offsets. |

### Observed top-level `0xab` report forms

| Form | Example | Top-level split | Current use |
| --- | --- | --- | --- |
| Initial large status report | `tower-solo-gold` order `505`, len `2402`; `vault-demo` order `2839`, len `2916`; `20260604-peerful` order `3894`, len `2678` | `08 02`, `10 02`, `22 <large-len>`, body | Branch/status diagnostic. Contains service/session/user strings and repeated endpoint/status material. |
| Later compact failure report | `tower-solo-gold` order `562`, len `532`; `vault-demo` order `18489`, len `532`; `20260604-peerful` order `3946`, len `530` | same top-level fields, shorter body | Failure/status diagnostic. Repeated `NO CONNECTION` strings appear here and in larger reports. |

The replay server can parse enough nested fields to log strings and status
phrases, but this report is not evidence that a direct `0xab` response is
missing. Current replay history already treats post-`0xab` disconnect as a
symptom of missing surrounding generated/activity state
(`progress_logs/packet-re-20260528.md:669-672`).

### Proposed Go

```go
type ClientStatusReportAB struct {
    ReportKindOrVersion   uint64
    ReportSubtypeOrChannel uint64
    ReportBody            []byte
    UnknownFields         []ProtoFieldRaw
}

func ParseClientStatusReportAB(p []byte) (ClientStatusReportAB, error) {
    // Parse as protobuf-like tags. Do not interpret p[0:2] as an inner BAP id
    // for observed client reports that start 08 02 10 02 22 ...
    panic("pseudo-code")
}
```

For server-side `0xab` pushes, keep a different type:

```go
type PushContainerAB struct {
    InnerBAPID uint16
    InnerBody  []byte
}
```

Use `PushContainerAB` only for a server-to-client capture or handler path that
actually begins with an inner BAP id. The current client-to-server captures in
this file use `ClientStatusReportAB`.

## RE coverage and remaining unknown boundaries

The current pass covered the packet ids named in this file against
`EBOOT.1.24.elf`, replay code, trace-probe anchors, and the four capture slices
listed above.

| Area | Completed coverage | Remaining unknown boundary |
| --- | --- | --- |
| `0x10/0x11` endpoint status | Current Ghidra identifies id getters `0x00478dcc` and `0x00478ed0`; `0x00478ed8` copies exactly the 16-byte post-status object. Captures and replay split the 18-byte response as `u16 status`, 8-byte token, IPv4, and big-endian u32 port. | Meaning of the 8-byte activity token beyond "copied from `0x10` into `0x11`" is not named. |
| outer `0x11` app wrapper | Server builder defines `u8 variant`, `u32 app_id`, `u32 payload_len`, `u32 seq`, payload. Current app descriptor lookup `FUN_005b3b18` loops across 13 descriptors and compares descriptor getter results to the requested id at `0x005b3b58`, validating `AppID` as the routing key. | The full app-message envelope parser is not decompiled into a clean C function in current Ghidra; wrapper fields are grounded in server generation plus descriptor lookup behavior. |
| `0x1c/0x1d` challenge | Current Ghidra identifies `0x1c` descriptor/apply/initializer (`0x00431808`, `0x00431810`, `0x00431840`) and raw `0x1d` 9-byte serializer/parser (`0x00478a04`, `0x00478a60`). Captures split long challenge bodies by a leading `payload_len-4` word. | The cryptographic or state transform from challenge bytes to response bytes is opaque. The long 68/84-byte response is an app body, distinct from the raw 9-byte helper. |
| `0x2a/0x2b` tagged family | Current Ghidra packet descriptors route both ids through generic tagged-message codec stub `FUN_00d98a1c`. Captures and replay define common fields `1`, `2`, `3`, optional `4`, `5`, and subtype payload fields `7`, `8`, `9`, `11`; responses split by `00c8`, subtype, raw request token, and subtype payload. | Subtype `2` and subtype `4` nested bodies are structurally length-delimited but semantically opaque. |
| `0x2b` peer records | Replay's guarded scanner and captures prove a 60-byte record behind `0a 3c`; endpoints are 6-byte Demonware sockaddrs at offsets `0x08` and `0x1a`; network notes infer the final 16 bytes as likely `bdSecurityKey`. | The 8-byte head, 12-byte middle flags, 4-byte key prefix, and 8-byte tail are named only by position. |
| `0x12c` request | Current Ghidra fixed-copy parser/serializer proves exactly 40 bytes. Captures split it into marker, two Demonware sockaddrs, 12-byte mask, and 14-byte tail. | Field semantics for marker, mask, and tail are unknown; the tail is nevertheless echoed by paired `0x12d`. |
| `0x12d` activity/world push | Current Ghidra identifies the descriptor id and generic/app-message routing; trace-probe anchors cover current activity/world consumers; captures and replay predicates split the 0x74-byte endpoint-bearing shape. Physical PS3 notes prove the client follows `WorldIPv4` and starts UDP with `WorldUDPToken`. | The 16-byte header, header qword, 38-byte state digest, and UDP response/validation format are opaque. |
| client `0xab` report | Current Ghidra routes `0xab` through generic tagged-message codec stub `FUN_00d98a1c`; captures split top-level fields `1`, `2`, and length-delimited field `4`. Strings/status phrases are diagnostic nested body material. | Nested report schema is opaque beyond string extraction. The stale inner-id push-container path is not the active parser for observed client reports. |

The implementation-ready split from this file is:

1. Fixed binary structs: `ActivityEndpointRequest`, `ActivityEndpointStatus`,
   `Raw1DSelector`, `ActivityStateRequest12C`, and `ActivityStatePush12D`.
2. Server wrapper struct: `AppWrapper11`.
3. Tagged-field raw structs: `DirectorActivityRequest2A`,
   `DirectorActivityStatus2B`, and `ClientStatusReportAB`, all preserving raw
   varint bytes.
4. Shared helper struct: `DemonwareSockAddr`, with network-order IPv4 and
   little-endian u16 port.
5. Named builders: no-peer subtype-1 `0x2b`, subtype-3 `0x2b`, endpoint
   `0x11`, app wrapper `0x11`, and endpoint-bearing `0x12d`.
