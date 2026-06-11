# 0x10/0x11 Activity Handoff and Application Wrapper

## Wire Shapes

This outer ID pair has two distinct payload formats in the current server:

- Direct captured `0x10 -> 0x11` activity handoff: client `0x10` carries an
  eight-byte token; server `0x11` carries an 18-byte status payload.
- Server-local application wrapper: `encryptedAppPush` sends outer BAP id
  `0x11` with a wrapper header and an inner application id. This is not the
  captured 18-byte direct handoff status.

The direct pair is structifiable now. The wrapper should remain a separate type
because its offset `0x00` is a variant byte, while direct `0x11` offset `0x00`
is the high byte of status `0x00c8`.

## Observed Direct Pair

```go
type ActivityHandoffRequest struct {
    Token uint64 // payload offset 0x00.
}

type ActivityHandoffStatus struct {
    Status       uint16 // payload offset 0x00, observed 0x00c8.
    RequestToken uint64 // payload offset 0x02, mirrors the 0x10 request token.
    EndpointIP   [4]byte // payload offset 0x0a.
    EndpointPort uint32  // payload offset 0x0e, big-endian.
}

func NewActivityHandoffStatus(req ActivityHandoffRequest, ip [4]byte, port uint32) ActivityHandoffStatus {
    return ActivityHandoffStatus{
        Status:       200,
        RequestToken: req.Token,
        EndpointIP:   ip,
        EndpointPort: port,
    }
}
```

Capture examples:

| Capture | Direction | Context | Payload |
| --- | --- | ---: | --- |
| `captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl`, frame order `252` | client `0x10` | `32` | `0000000000000000` |
| `captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl`, frame order `253` | server `0x11` | `32` | `00c80000000000000000ac61389c00007531` |
| `captures/ps3/traffic/20260609-154432/decrypted/decrypted_bap.jsonl`, frame order `405` | client `0x10` | `37` | `0000f1346a33ae86` |
| `captures/ps3/traffic/20260609-154432/decrypted/decrypted_bap.jsonl`, frame order `407` | server `0x11` | `37` | `00c80000f1346a33ae86ac61387500007531` |
| `captures/ps3/traffic/20260529-001245/decrypted/decrypted_bap.jsonl`, frame orders `805/806`, `11460/11461`, and `15488/15490` | client/server | `88`, `137`, `147` | `0x11` echoes request token `0000f1346a30ca84` and carries `ac61387500007531` |

Field evidence:

| Field | Evidence |
| --- | --- |
| `Token` | All observed direct `0x10` payloads in the three required captures are exactly eight bytes. `syntheticActivityEndpointFrame` accepts only `len(livePayload) == 8` before building a direct `0x11` response (`internal/bap/replay.go:3074`). |
| `Status` | Captured direct `0x11` payloads start with `00c8`; `rewriteCaptureReplayActivityEndpoint` only rewrites direct statuses when `len(payload) == 18` and `binary.BigEndian.Uint16(payload[:2]) == 200` (`internal/bap/replay.go:10101`). |
| `RequestToken` | `rewriteCapturedActivityEndpointToken` accepts only direct `0x11` payloads with length `18` and status `200`, then copies the live eight-byte token into payload bytes `0x02:0x0a` (`internal/bap/replay.go:8632`). Captures show the same echo. |
| `EndpointIP` | `rewriteCaptureReplayActivityEndpoint` copies the configured IPv4 address into payload bytes `0x0a:0x0e` (`internal/bap/replay.go:10120`). Captures contain `ac613875` or `ac61389c` at that offset. |
| `EndpointPort` | `rewriteCaptureReplayActivityEndpoint` writes a big-endian `uint32` port into payload bytes `0x0e:0x12` (`internal/bap/replay.go:10122`). Captures use `00007531`, decimal `30001`. |
| Direct response pairing | `capturedBAPResponseID` maps client id `0x10` to server id `0x11` (`internal/bap/replay.go:8834`), and `capturedServerResponseUsesClientContext` includes `0x11` as a response whose context follows the client request (`internal/bap/replay.go:8737`). |
| Binary dispatch | Ghidra MCP decompilation of current `FUN_007c3784` shows the generic BAP receive path reads the BAP id from the decrypted header into `iVar5 + 0x12f0`, calls `GetBapCodecById` at `0x007c3914` and `0x007c3994`, and then invokes the selected codec/parser. This establishes that direct `0x10` and direct `0x11` are table-driven BAP messages before their payload-specific handlers run. Older packet RE notes identify the eight-byte family helpers as `CopyBap10EightBytePayload` at `0x00416d80` and `ParseBap11EightBytePayload` at `0x00416df0` (`progress_logs/packet-re-20260528.md`). |

## Application Wrapper Shape

```go
type ApplicationWrapper struct {
    Variant    uint8  // payload offset 0x00, server builder writes 1.
    AppID      uint32 // payload offset 0x01.
    AppLen     uint32 // payload offset 0x05.
    Sequence   uint32 // payload offset 0x09.
    AppPayload []byte // payload offset 0x0d, length AppLen.
}

const (
    AppIDSelectedAccount         uint32 = 0x09
    AppIDProfileBuffer           uint32 = 0x1b
    AppIDAuthTrampolineSelector  uint32 = 0x1d
    AppIDAuthTrampolineCarrier   uint32 = 0x1e
    AppIDParentBind              uint32 = 0x2c
    AppIDRecordList              uint32 = 0x7b
    AppIDActivityState           uint32 = 0x12d
)

func BuildApplicationWrapper(appID uint32, seq uint32, appPayload []byte) []byte {
    payload := make([]byte, 13+len(appPayload))
    payload[0] = 1
    binary.BigEndian.PutUint32(payload[1:5], appID)
    binary.BigEndian.PutUint32(payload[5:9], uint32(len(appPayload)))
    binary.BigEndian.PutUint32(payload[9:13], seq)
    copy(payload[13:], appPayload)
    return payload
}
```

Field evidence:

| Field | Evidence |
| --- | --- |
| Outer BAP id | `encryptedAppPush` calls `encryptedBAPMessage(crypto, 0x11, seq, payload)`, so wrapper pushes use outer BAP id `0x11` (`internal/bap/server.go:1719`). |
| `Variant` | `encryptedAppPush` writes `payload[0] = 1`; `TestEncryptedAppPushShape` decrypts the frame and asserts wrapper marker `1` (`internal/bap/server.go:1721`, `internal/bap/server_test.go:223`). |
| `AppID` | `encryptedAppPush` writes `appID` at `0x01:0x05`; `TestEncryptedAppPushShape` uses `0x12d` and asserts the same field after decrypting (`internal/bap/server.go:1722`, `internal/bap/server_test.go:227`). `bapAppIDName` names app ids `0x09`, `0x1b`, `0x1d`, `0x1e`, `0x2c`, `0x7b`, and `0x12d` (`internal/bap/server.go:4491`). |
| `AppLen` | `encryptedAppPush` writes `uint32(len(appPayload))` at `0x05:0x09`; the test asserts a two-byte payload length when app payload is `aabb` (`internal/bap/server.go:1723`, `internal/bap/server_test.go:230`). |
| `Sequence` | `encryptedAppPush` writes `seq` at `0x09:0x0d` and also uses it as the outer BAP context; the test asserts both values are `7` (`internal/bap/server.go:1724`, `internal/bap/server_test.go:219` and `internal/bap/server_test.go:233`). |
| `AppPayload` | `encryptedAppPush` copies bytes at `0x0d`; the test asserts the decrypted wrapper tail is `aabb` (`internal/bap/server.go:1725`, `internal/bap/server_test.go:235`). |

## Server Structification Status

Direct `0x10/0x11` should be represented as `ActivityHandoffRequest` and
`ActivityHandoffStatus`, with endpoint rewriting performed by field assignment
instead of byte slicing. The application-wrapper form should be a separate
encoder/decoder because it multiplexes inner application ids over outer `0x11`
and is already used for server-synthetic pushes.
