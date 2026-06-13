# 0x1c/0x1d Application Challenge

## Wire Shape

`0x1c/0x1d` is a server challenge and client response branch associated with a
later activity endpoint handoff path. Captures show length-prefixed opaque
bodies:

```go
type ApplicationChallenge struct {
    BodyLen uint32 // payload offset 0x00, observed 0x40 or 0x50.
    Body    []byte // payload offset 0x04, exactly BodyLen bytes.
}

type ApplicationChallengeResponse struct {
    BodyLen uint32 // payload offset 0x00, observed 0x40 or 0x50.
    Body    []byte // payload offset 0x04, exactly BodyLen bytes.
}

func BuildApplicationChallenge(body []byte) []byte {
    payload := make([]byte, 4+len(body))
    binary.BigEndian.PutUint32(payload[0:4], uint32(len(body)))
    copy(payload[4:], body)
    return payload
}
```

No field inside `Body` is named here. The replay server preserves the challenge
and response bytes as opaque capture material, and the current evidence only
supports the four-byte big-endian length prefix plus a fixed-size opaque body.

## Observed Captures

| Capture | Direction | Context | Payload length | Prefix | Evidence |
| --- | --- | ---: | ---: | --- | --- |
| `captures/ps3/traffic/20260604-192149/decrypted/decrypted_bap.jsonl`, frame order `557` | server `0x1c` | `12` | `68` | `00000040` | 64-byte challenge body follows the prefix. |
| `captures/ps3/traffic/20260604-192149/decrypted/decrypted_bap.jsonl`, frame order `559` | client `0x1d` | `32` | `68` | `00000040` | 64-byte response body follows the prefix. |
| `captures/ps3/traffic/20260528-235922/decrypted/decrypted_bap.jsonl`, frame order `3822` | server `0x1c` | `177` | `84` | `00000050` | 80-byte challenge body follows the prefix; this is the body hardcoded by `noPeerApplicationChallengeFrame20260528`. |
| `captures/ps3/traffic/20260528-235922/decrypted/decrypted_bap.jsonl`, frame order `3824` | client `0x1d` | `168` | `84` | `00000050` | 80-byte response body follows the prefix. |
| `captures/ps3/traffic/20260529-001245/decrypted/decrypted_bap.jsonl`, frame order `11462` | server `0x1c` | `62` | `84` | `00000050` | `000000502f03f54e...f9979669c8af783b`. |
| `captures/ps3/traffic/20260529-001245/decrypted/decrypted_bap.jsonl`, frame order `11464` | client `0x1d` | `138` | `84` | `00000050` | `00000050000000006a193e00...f107df0d0163400f`. |

Tracked-corpus scan counts for decrypted captures under `captures/ps3/traffic`
show one 68-byte server/client pair and four 84-byte server/client pairs. The
three required captures include the May 29 84-byte pair; the June 8 and June 9
required captures do not contain `0x1c/0x1d`.

## Replay Behavior

The server currently treats this as replay-only branch material:

- `capturedEndpointExchangeIncludesApplicationChallenge` scans a captured
  `0x10` endpoint exchange and returns true only when a server `0x1c` appears
  before the next client frame (`internal/bap/replay.go:5884`).
- `noPeerApplicationChallengeEndpointFramesFrom` selects such a captured
  endpoint exchange, sends its immediate server frames, and queues the following
  captured client `0x1d` exchange if present (`internal/bap/replay.go:5908`).
- `capturedServerFrameCanPromoteAcrossSkippedClient` explicitly returns false
  for server `0x1c`, so generic replay promotion does not send stale standalone
  challenges (`internal/bap/replay.go:6227`).
- `noPeerApplicationChallengeFrame20260528` contains the captured May 28
  84-byte server `0x1c` payload and preserves it as bytes rather than building
  it semantically (`internal/bap/replay.go:5975`).

Progress-log evidence records the operational branch constraint: forcing the
later `0x10 -> 0x11 + 0x1c` branch in a local run caused the client to close
without sending `0x1d`, while retail captures show `0x1c/0x1d` occurs only
after the surrounding no-peer activity state is aligned
(`progress_logs/2026-05-30-tower-load.md:220`).

## Field Evidence

| Field | Evidence |
| --- | --- |
| `BodyLen` | Every observed payload begins with a big-endian length equal to `len(payload)-4`: `0x40` for 68-byte payloads and `0x50` for 84-byte payloads. |
| `Body` | The remaining bytes are high-entropy opaque material. Current server code does not split this span; `noPeerApplicationChallengeFrame20260528` embeds one full captured `0x1c` body as a hex string (`internal/bap/replay.go:5975`). |
| Direction | Captures show `0x1c` only server-to-client and `0x1d` only client-to-server for this branch. The replay branch finder looks for server `0x1c` during a `0x10` endpoint exchange and queues a subsequent client `0x1d` exchange (`internal/bap/replay.go:5947`). |
| Context handling | The May 29 pair uses server `0x1c` context `62` and client `0x1d` context `138`, so `0x1d` is not a same-context direct response to `0x1c`. It is a separate client request following the challenge. |
| Binary dispatch | Ghidra MCP decompilation of `FUN_007c3784` shows the common encrypted BAP receive path reads the BAP id, calls `GetBapCodecById`, and dispatches through the selected codec/parser. That binary path is the common entry for direct BAP ids including client `0x1d`; the `0x1c` body is server-originated in the observed branch. |

## Server Structification Status

Represent both packets as length-prefixed opaque bodies. This is enough to
replace unnamed byte concatenations with a checked encoder/decoder while
preserving all captured challenge bytes exactly.

Current v2 status: `v2/internal/bap/packets.go` implements
`ApplicationChallenge` and `ApplicationChallengeResponse` as strict
length-prefixed opaque bodies. `v2/internal/bap/packets_test.go` round-trips
the May 29 capture pair at frame orders `11462` (`0x1c`) and `11464` (`0x1d`)
and rejects malformed declared lengths. v2 still does not synthesize standalone
large challenge material; captured bytes remain the evidence boundary.
