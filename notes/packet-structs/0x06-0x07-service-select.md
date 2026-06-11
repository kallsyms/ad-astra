# 0x06/0x07 Service Select

## Observed Shape

`0x06` is an encrypted client-to-server request. All scanned examples are
4111-byte payloads. `0x07` is the encrypted server status/locator response;
all scanned examples are 139 bytes.

Capture examples:

- `captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl`:
  `0x06` context `2`, length `4111`, head
  `03000505178001400000000000000000...`.
- Same capture: `0x07` context `2`, length `139`, head
  `00c8020000f1376a2dc7284d6f6e5f...`.

Current server behavior: `sendGeneratedServiceSelectResponse` in
`internal/bap/server.go` can synthesize the narrow `0x07` form when replay has
a selected-account service token. Replay otherwise consumes the captured
request/response pair.

## Payload Layout

Request payload:

```go
type ServiceSelectRequest struct {
    Body []byte // 4111 bytes in tracked captures.
}
```

`Body` remains opaque. The fixed length and the starting bytes are capture
facts, not type evidence.

Response payload:

```go
type ServiceSelectStatus struct {
    Status       uint16    // offset 0x00, observed 0x00c8.
    LocatorKind  byte      // offset 0x02, observed 0x02.
    ServiceToken [8]byte   // offset 0x03, copied from selected-account stream.
    Locator      [128]byte // offset 0x0b, NUL-padded ASCII service locator.
}

func NewServiceSelectStatus(token [8]byte, locator string) ServiceSelectStatus {
    var s ServiceSelectStatus
    s.Status = 200
    s.LocatorKind = 2
    s.ServiceToken = token
    copy(s.Locator[:], []byte(locator))
    return s
}
```

Field evidence:

| Field | Basis |
| --- | --- |
| `Status` | `serviceSelectStatusPayload` writes big-endian `200` at payload `0:2`; all captured `0x07` payloads start `00c8`. |
| `LocatorKind` | `serviceSelectStatusPayload` writes byte `2` at offset `2`; captured `0x07` has `00c8 02`. |
| `ServiceToken` | `serviceSelectStatusPayload` copies `token` into `3:11`; active gold capture has the same eight-byte token later used in `0x08/0x09`. |
| `Locator` | `serviceSelectStatusPayload` allocates `2+1+8+128` and copies `serviceSelectLocator` at offset `11`; capture tail is zero padded. |

Structification status: response can be generated now. Request remains an
opaque body with a named wrapper until a parser boundary beyond the 4111-byte
blob is identified in current 1.24 Ghidra.

