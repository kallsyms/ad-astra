# 0x0E/0x0F Small Status Pair

## Observed Shape

`0x0e` is an encrypted 9-byte client request. `0x0f` is a two-byte status
response `00c8`. It uses the same byte layout as `0x0c/0x0d` but appears in
different branch positions.

Capture examples from `captures/ps3/traffic/20260609-154432/decrypted/decrypted_bap.jsonl`:

```text
024000000007bad13f
024000000007afbf93
0040000000039e1d18
```

Current server behavior: `handleEncryptedFrame` maps `0x0e` to `0x0f` and emits
`encryptedStatusResponse(..., 200)` when replay does not answer first.

## Binary Evidence

Ghidra current-v1.24 getters register this pair: `0x00081220` returns request
id `0x0e` and has OPD slot `0x01859120` referenced from descriptor
`0x013ea180`; `0x00081090` returns response id `0x0f` and has OPD slot
`0x01859140` referenced from descriptor `0x013ea1a8`. No stronger fixed-body
parser was recovered for the 9-byte request, so the selector/key split is
capture-derived.

## Go Skeleton

```go
type SmallStatusRequest0E struct {
    Selector byte
    Key      uint64
}

type Status0F struct {
    Status uint16 // observed 0x00c8.
}
```

Field evidence:

| Field | Basis |
| --- | --- |
| `Selector` | The first byte varies between `0x00` and `0x02` in captures while total request length stays nine bytes. |
| `Key` | The final eight bytes match resource/account key forms also used in `0x0c`. |
| `Status` | All scanned `0x0f` payloads are `00c8`; server code has a direct generic `0x0e -> 0x0f` status mapping. |

Structification status: ready as a named fixed request and generic status
response. The semantic difference from `0x0c/0x0d` is branch context, not wire
layout.
