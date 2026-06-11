# 0x12E/0x12F NAT Report

## Observed Shape

`0x12e` is an encrypted client NAT report with a 40-byte payload. `0x12f` is
the matching encrypted server status with payload `00c8`.

Current tracked capture scan:

| ID | Direction | Frame kind | Payload length | Count |
| --- | --- | ---: | ---: | ---: |
| `0x12e` | client to server | `1` encrypted | `40` | `16` |
| `0x12f` | server to client | `1` encrypted | `2` | `16` |

Primary capture examples:

- `captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl:8-9`:
  `0x12e` context `3`, payload
  `0024c0a801c3020c00ff00ff000000ff00ff00006b82630af8df00248d7586d40300000000000002`,
  and `0x12f` payload `00c8`.
- `captures/ps3/traffic/20260527-002932/decrypted-retail-preface/decrypted_bap.jsonl:5`
  and `:44`: same 40-byte request shape with variable short `6109`, followed
  by `0x12f` payload `00c8`.

## Ghidra Anchors

Verified against the loaded `EBOOT.1.24.elf` with Ghidra MCP
`batch_decompile` and byte-pattern search:

| Address | Evidence |
| --- | --- |
| `0x00478d74` | Packet getter decompiles as `return 0x12e;`. |
| `0x00478dc4` | Packet getter decompiles as `return 0x12f;`. |
| `0x00477c88` | Nearby descriptor helper decompiles as `return 0x28;`, matching the observed 40-byte `0x12e` request length. |
| `0x005b2eb0` | Nearby descriptor helper forwards to `_opd_FUN_0099e380`, which decompiles as a memory-copy routine, so it supports fixed-size transport copying rather than a semantic field parser. |
| byte search for `6b 82 63 0a` | No matches in `EBOOT.1.24.elf`; treat that observed word as runtime payload data. |

## Request `0x12e`

The visible payload contains one Demonware sockaddr-shaped endpoint, a stable
mask block, a variable 16-bit field, and a six-byte account-identity suffix.

| Offset | Type | Field | Citation basis |
| ---: | --- | --- | --- |
| `0x00` | `uint16` big-endian | `RecordLenOrMarker` | Always `0x0024` in the tracked scan. The Ghidra size helper at `0x00477c88` returns total request size `0x28`, while this field labels the following fixed record shape seen in capture. |
| `0x02` | `[4]byte` | `LocalIPv4` | `c0 a8 01 c3` decodes as `192.168.1.195` in the cited hardware captures. |
| `0x06` | `uint16` little-endian | `LocalPort` | Bytes `02 0c` decode as port `3074`. The repo's Demonware sockaddr helper writes IP bytes followed by little-endian port (`internal/bap/replay.go:10281-10297`) and defines this wire length as six bytes (`internal/bap/replay.go:29`). |
| `0x08` | `[12]byte` | `NatMask` | Always `00ff00ff000000ff00ff0000` in the tracked scan. The same 12-byte mask appears in endpoint-looking records elsewhere in replay code, for example the `0x12d` detector checks this mask at `internal/bap/replay.go:10207-10218`. |
| `0x14` | `uint32` big-endian | `RuntimeToken` | Always `0x6b82630a` in the tracked scan, but Ghidra byte search found no static match, so keep it configurable. |
| `0x18` | `uint16` big-endian | `Variable16` | Values vary while neighboring fields stay stable. Current corpus values include `6109`, `10a4`, `4363`, `5dae`, `7439`, `f8df`, `fb7e`, and `3fee`. |
| `0x1a` | `[6]byte` | `AccountIdentitySuffix` | Always `00248d7586d4` in the current hardware captures; replay code extracts exactly `payload[26:32]` for `0x12e` client identity (`internal/bap/replay.go:8462-8469`). |
| `0x20` | `uint8` | `Flags20` | Always `0x03` in the tracked scan. |
| `0x21` | `[5]byte` | `ZeroPad21` | Always zero in the tracked scan. |
| `0x26` | `uint16` big-endian | `TailValue` | Always `0x0002` in the tracked scan. The split keeps the stable final word separate from the five zero bytes before it. |

## Response `0x12f`

| Offset | Type | Field | Citation basis |
| ---: | --- | --- | --- |
| `0x00` | `uint16` big-endian | `Status` | All captured `0x12f` payloads are `00c8`; `handleEncryptedFrame` maps `0x12e -> 0x12f` and calls `encryptedStatusResponse(..., 200)` at `internal/bap/server.go:670-692`; `encryptedStatusResponse` writes the status at plaintext bytes `6:8` (`internal/bap/server.go:1688-1693`). |

## Current Server Use

When capture replay does not answer first, the server treats `0x12e` as a
generic encrypted status pair: it decrypts the inner `u16 id, u32 context,
payload` at `internal/bap/server.go:563-596`, maps `0x12e` to `0x12f` at
`internal/bap/server.go:670-683`, and sends status `200` at
`internal/bap/server.go:692-701`. Replay's response-pair map has the same
`0x12e -> 0x12f` association at `internal/bap/replay.go:8862-8867`.

## Go Sketch

```go
type DemonwareSockAddr struct {
    IPv4   [4]byte
    PortLE uint16
}

type NatReport12ERequest struct {
    RecordLenOrMarker     uint16 // observed 0x0024
    LocalEndpoint         DemonwareSockAddr
    NatMask               [12]byte
    RuntimeToken          uint32
    Variable16            uint16
    AccountIdentitySuffix [6]byte
    Flags20               uint8
    ZeroPad21             [5]byte
    TailValue             uint16 // observed 0x0002
}

type NatReport12FStatus struct {
    Status uint16
}

func NewNatReport12E(localIP [4]byte, localPort uint16, account [6]byte, variable16 uint16) NatReport12ERequest {
    return NatReport12ERequest{
        RecordLenOrMarker:     0x0024,
        LocalEndpoint:         DemonwareSockAddr{IPv4: localIP, PortLE: localPort},
        NatMask:               [12]byte{0x00, 0xff, 0x00, 0xff, 0x00, 0x00, 0x00, 0xff, 0x00, 0xff, 0x00, 0x00},
        RuntimeToken:          0x6b82630a,
        Variable16:            variable16,
        AccountIdentitySuffix: account,
        Flags20:               0x03,
        TailValue:             0x0002,
    }
}
```

`RuntimeToken`, `Variable16`, `Flags20`, and `TailValue` are initialized from
observed capture defaults. Only the endpoint shape, six-byte identity span, and
status response have code-level support beyond repeated capture values.
