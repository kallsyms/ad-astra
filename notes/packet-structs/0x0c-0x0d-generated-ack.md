# 0x0C/0x0D Generated Ack

## Observed Shape

`0x0c` is an encrypted 9-byte client request. `0x0d` is a two-byte status
response `00c8`.

Common request examples:

```text
044000000007bad13f
004000000007bad13f
024000000007bad13f
```

Newer vault captures also use the same form with keys such as
`0x4000000007afbf93`, `0x4000000007b4f0d7`, and `0x4000000007bc235b`.

Current server behavior: `handleEncryptedFrame` maps `0x0c` to `0x0d` and emits
`encryptedStatusResponse(..., 200)` when replay does not answer first.

## Binary Evidence

Ghidra current-v1.24 evidence identifies a direct `0x0c` producer around
`0x004710f4`. Its listing submits with `li r4,0xc` at `0x004710c8`, prepares
stack fields at offsets `0x70..0x7c`, stores a halfword at `0x78`, calls
`0x00db9330`, stores that result at `0x70`, calls `0x0008085c`, stores that
result at `0x74`, stores `r30` at `0x7c`, then calls the common submit path
with `r7=0x10`. The observed wire payload reduces that producer state to the
9-byte selector/key body below.

## Go Skeleton

```go
type GeneratedAckRequest struct {
    Selector byte   // offset 0x00, observed 0x00/0x02/0x04.
    Key      uint64 // offset 0x01, big-endian.
}

type StatusC8 struct {
    Status uint16 // offset 0x00, observed 0x00c8.
}
```

Field evidence:

| Field | Basis |
| --- | --- |
| `Selector` | Capture payloads are always 9 bytes; first byte varies while the following eight bytes parse as stable big-endian resource/account keys. |
| `Key` | Capture examples show `40 00000007bad13f` as the last eight bytes; later vault capture repeats the same 8-byte key form with other parent keys. |
| `Status` | `internal/bap/server.go` generic encrypted status path maps `0x0c` to `0x0d`; all scanned `0x0d` payloads are `00c8`. |

Structification status: ready as a named fixed request and generic status
response.
