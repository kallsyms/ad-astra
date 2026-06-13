# 0x1E/0x1F Retail Preface

## Observed Shape

`0x1e` is the clear client preface sent before clear session login. `0x1f`
is the clear server preface status. Both use the normal clear BAP envelope:
outer frame marker `0x01`, frame kind `0x02`, a `u32be` body length, then
`u16be id`, `u32be context`, and payload. The server parser reads that split in
`internal/bap/server.go:475-518`, and `clearBAPMessage` writes the same split
in `internal/bap/replay.go:8995-9004`.

Current tracked capture scan:

| ID | Direction | Frame kind | Payload length | Count |
| --- | --- | ---: | ---: | ---: |
| `0x1e` | client to server | `2` clear | `128` | `39` |
| `0x1f` | server to client | `2` clear | `130` | `39` |

Primary capture examples:

- `captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl:2-3`:
  request context `0`, length `128`; response context `0`, length `130`.
- `captures/ps3/traffic/20260527-002932/decrypted-retail-preface/decrypted_bap.jsonl:2`
  and `:41`: request context `0`, length `128`; response context `0`, length
  `130`.

## Ghidra Anchors

Verified against the loaded `EBOOT.1.24.elf` with Ghidra MCP
`batch_decompile` and byte-pattern search:

| Address | Evidence |
| --- | --- |
| `0x00478700` | Packet getter decompiles as `return 0x1e;`. |
| `0x00478750` | Packet getter decompiles as `return 0x1f;`. |
| `0x0134f270` | Exact static bytes `44 45 53 54 49 4e 59` (`DESTINY`) are present. Ghidra reported no direct xrefs to the data address, so it supports the marker value but not a recovered parser. |
| `0x00478708` | Adjacent callback decompiles to a non-returning wrapper through `FUN_00d98a20`; it does not split the 120 opaque bytes. |
| `0x00478758` | Adjacent response callback stores zero through `in_r8`; it does not split the 120 opaque bytes. |

## Payload Layout

### Request `0x1e`

| Offset | Type | Field | Citation basis |
| ---: | --- | --- | --- |
| `0x00` | `[7]byte` | `Magic` | Every observed request starts with `44455354494e59`; see `20260608-231701` line `2`. Ghidra byte search also finds the literal at `0x0134f270`. |
| `0x07` | `uint8` | `Version` | Every observed request starts `44455354494e5901`; the byte is separated because the marker is seven ASCII bytes and the remaining fixed request length is `120`. |
| `0x08` | `[120]byte` | `OpaqueClientMaterial` | The request payload is always `128` bytes in the tracked scan. No decompiled v1.24 callback splits this region, and the bytes vary per connection. |

### Response `0x1f`

| Offset | Type | Field | Citation basis |
| ---: | --- | --- | --- |
| `0x00` | `uint16` big-endian | `Status` | All observed responses start `00c8`; replay maps `0x1e -> 0x1f` in `capturedBAPResponseID` at `internal/bap/replay.go:8854-8857`. |
| `0x02` | `[7]byte` | `Magic` | Observed response prefix is `00c844455354494e59`; see `20260608-231701` line `3`. |
| `0x09` | `uint8` | `Version` | Observed response prefix is `00c844455354494e5901`; this mirrors the request byte after the marker. |
| `0x0a` | `[120]byte` | `OpaqueServerMaterial` | The response payload is always `130` bytes in the tracked scan. After `Status + Magic + Version`, exactly `120` bytes remain, and those bytes vary per connection. |

## Go Sketch

```go
type RetailPrefaceRequest1E struct {
    Magic                [7]byte
    Version              uint8
    OpaqueClientMaterial [120]byte
}

type RetailPrefaceResponse1F struct {
    Status               uint16
    Magic                [7]byte
    Version              uint8
    OpaqueServerMaterial [120]byte
}

func NewRetailPrefaceRequest1E(material [120]byte) RetailPrefaceRequest1E {
    return RetailPrefaceRequest1E{
        Magic:                [7]byte{'D', 'E', 'S', 'T', 'I', 'N', 'Y'},
        Version:              1,
        OpaqueClientMaterial: material,
    }
}

func NewRetailPrefaceResponse1F(material [120]byte) RetailPrefaceResponse1F {
    return RetailPrefaceResponse1F{
        Status:               200,
        Magic:                [7]byte{'D', 'E', 'S', 'T', 'I', 'N', 'Y'},
        Version:              1,
        OpaqueServerMaterial: material,
    }
}
```

`OpaqueClientMaterial` and `OpaqueServerMaterial` should be preserved as raw
capture-backed byte arrays. The current server does exactly that for replayed
prefaces: `handleClearFrame` dispatches `0x1e` to
`sendCaptureReplayClearResponse`, which writes the captured `0x1f` payload
without rewriting it (`internal/bap/server.go:529-536`,
`internal/bap/replay.go:8882-8910`).

Current v2 status: `v2/internal/bap/packets.go` implements strict
`RetailPrefaceRequest` and `RetailPrefaceResponse` parsers/marshalers that keep
the 120-byte client/server material opaque. `v2/internal/bap/packets_test.go`
round-trips the June 8 capture rows at frame orders `98` (`0x1e`) and `99`
(`0x1f`), and `v2/internal/bap/server_integration_test.go` verifies the clear
preface path uses the captured `0x1f` fixture when available rather than the
zero-material synthetic fallback.
