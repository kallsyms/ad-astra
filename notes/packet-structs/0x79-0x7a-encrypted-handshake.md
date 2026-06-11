# 0x79/0x7A Encrypted Handshake Status

## Observed Shape

`0x79` is an encrypted client request with zero payload bytes. `0x7a` is the
matching encrypted server status with payload `00c8`.

Current tracked capture scan:

| ID | Direction | Frame kind | Payload length | Count |
| --- | --- | ---: | ---: | ---: |
| `0x79` | client to server | `1` encrypted | `0` | `16` |
| `0x7a` | server to client | `1` encrypted | `2` | `16` |

Primary capture examples:

- `captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl:6-7`
  has plaintext `007900000002` followed by `007a0000000200c8`.
- `captures/ps3/traffic/20260527-002932/decrypted-retail-preface/decrypted_bap.jsonl:4`
  and `:43` have the same empty `0x79` request and `00c8` `0x7a` status.

## Ghidra Anchors

Verified against the loaded `EBOOT.1.24.elf` with Ghidra MCP
`batch_decompile`:

| Address | Evidence |
| --- | --- |
| `0x004789f4` | Packet getter decompiles as `return 0x79;`. |
| `0x004789fc` | Packet getter decompiles as `return 0x7a;`. |

## Payload Layout

| Packet | Offset | Type | Field | Citation basis |
| --- | ---: | --- | --- | --- |
| `0x79` | none | empty | no payload fields | Captures list payload length `0`; `handleEncryptedFrame` reads only encrypted plaintext id and context before dispatch (`internal/bap/server.go:563-596`). |
| `0x7a` | `0x00` | `uint16` big-endian | `Status` | Captures use `00c8`; `handleEncryptedFrame` maps `0x79 -> 0x7a` and sends status `200` (`internal/bap/server.go:670-692`); `encryptedStatusResponse` writes that status into plaintext bytes `6:8` (`internal/bap/server.go:1688-1693`). |

Replay's request/response map has the same `0x79 -> 0x7a` association at
`internal/bap/replay.go:8862-8863`.

## Go Sketch

```go
type EncryptedHandshakeRequest79 struct{}

type EncryptedHandshakeStatus7A struct {
    Status uint16
}

func NewEncryptedHandshakeStatus7A() EncryptedHandshakeStatus7A {
    return EncryptedHandshakeStatus7A{Status: 200}
}
```

This pair is fully represented by an empty request struct and a two-byte status
response.
