# 0xFA/0xFB Keepalive

## Observed Shape

`0xfa` is an encrypted client keepalive with zero payload bytes. `0xfb` is the
matching encrypted server status with payload `00c8`.

Current tracked capture scan:

| ID | Direction | Frame kind | Payload length | Count |
| --- | --- | ---: | ---: | ---: |
| `0xfa` | client to server | `1` encrypted | `0` | `474` |
| `0xfb` | server to client | `1` encrypted | `2` | `474` |

Primary capture examples:

- `captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl`
  contexts `9`, `10`, `22`, `23`, and later all have empty `0xfa` requests
  and `00c8` `0xfb` responses.
- `captures/ps3/traffic/20260527-002932/decrypted-retail-preface/decrypted_bap.jsonl:11-13`
  and `:51-53` show the same empty requests and `00c8` statuses.

## Ghidra Anchors

Verified against the loaded `EBOOT.1.24.elf` with Ghidra MCP
`batch_decompile`:

| Address | Evidence |
| --- | --- |
| `0x004785d0` | Packet getter decompiles as `return 0xfa;`. |
| `0x00478644` | Packet getter decompiles as `return 0xfb;`. |

## Payload Layout

| Packet | Offset | Type | Field | Citation basis |
| --- | ---: | --- | --- | --- |
| `0xfa` | none | empty | no payload fields | Captures list payload length `0`; `handleEncryptedFrame` reads only encrypted plaintext id and context before dispatch (`internal/bap/server.go:563-596`). |
| `0xfb` | `0x00` | `uint16` big-endian | `Status` | Captures use `00c8`; `handleEncryptedFrame` maps `0xfa -> 0xfb` and sends status `200` (`internal/bap/server.go:670-692`); `encryptedStatusResponse` writes that status into plaintext bytes `6:8` (`internal/bap/server.go:1688-1693`). |

Replay's request/response map has the same `0xfa -> 0xfb` association at
`internal/bap/replay.go:8862-8865`.

## Current Server Use

`handleEncryptedFrame` increments `state.keepaliveRequests` for `0xfa` and
records the ordinal as `keepaliveIndex` (`internal/bap/server.go:603-607`).
That index can release queued generated `0x0a` responses, send trigger-based
pushes, or force a capture-replay exchange around keepalive boundaries
(`internal/bap/server.go:688-730`, `:1985-2031`). None of those paths adds a
payload field to `0xfa`; the request remains empty and the direct status
remains `00c8`.

## Go Sketch

```go
type KeepaliveRequestFA struct{}

type KeepaliveStatusFB struct {
    Status uint16
}

func NewKeepaliveStatusFB() KeepaliveStatusFB {
    return KeepaliveStatusFB{Status: 200}
}
```

This pair is fully represented by an empty request struct and a two-byte status
response. The keepalive ordinal is connection state, not a payload field.
