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

Current server behavior generates0007 and owns its service lease. On supported
activity streams,0006 now decodes and retains the requested activity descriptor
before issuing that lease. It does not replay captures.

## Request layout

Native0048e7f0 explicitly routes internal request_activity_host kind8 through
0048e5bc, rather than the generic selected-account C08 wrapper. The4111-byte
request starts with variant3 or1. Variant3 places the common block at+1.
Variant1 inserts a u16 name length and512-byte name capacity; its common block
starts at+203. Common-block fields are:

| Offset | Field |
| --- | --- |
| 000 | Big-endian u16 selector length, at most512 |
| 002 | Selector byte capacity512; producer0048e304 includes service0517 |
| 202 | Big-endian u16 serialized host-request length, at most3072 |
| 204 | Host-request byte capacity3072, schema808009c5 |
| e04 | Unknown64-bit value copied from native host-request+970 |

Unused capacity is not a semantic field and is not required to be zero. The
host-request prefix encodes native+00 in4 bits with bias1, +04 in32 bits,
+08 in2 bits with bias1, then8080198e `ActivityDescriptor`. Its checkpoint is
at schema bit57, signed8 with bias128. The remaining host fields are bounded
but uninterpreted; the parser does not use them for admission authorization.

`tools/decode_service_select.py` inspects retained BAP JSONL. All56 hardware
requests in the [survey](../../captures/ps3/analysis/20261007-encounter-workflow/director-service-select-survey.json)
decode; one genuinely requests checkpoint0. The codec and primary service
lease retain client intent, but durable checkpoint Resume/Restart remains a
separate admission policy. The full [Director contract](../../captures/ps3/analysis/20261007-encounter-workflow/director-checkpoint-contract.json)
records the producer and consumer evidence.

## Response layout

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

Structification status: the response is generated; the request wrapper and
activity descriptor have typed decoders. Unknown remaining host-request fields
are not interpreted as launch policy.

