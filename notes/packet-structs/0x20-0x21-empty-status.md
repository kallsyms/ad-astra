# 0x20/0x21 Empty Request Status

## Observed Shape

`0x20` is an encrypted client request with zero payload bytes. `0x21` is a
four-byte status body:

```text
00 c8 20 00
```

Capture example:
`captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl`, context
`7`, has empty `0x20` followed by `0x21` payload `00c82000`.

Current server behavior: the replay path can return captured `0x21`; the
generic status fallback in `handleEncryptedFrame` does not synthesize `0x21`,
so replay currently supplies this shape.

## Binary Evidence

Ghidra current-v1.24 getters register this pair: `0x00db23e0` returns request
id `0x20` and has OPD slot `0x018592d8` referenced from descriptor
`0x013ea340`; `0x00279438` returns response id `0x21` and has OPD slot
`0x018592f8` referenced from descriptor `0x013ea368`. The observed empty
request and four-byte response shape comes from captures because no richer body
parser was recovered.

## Go Skeleton

```go
type EmptyRequest20 struct{}

type Status21 struct {
    Status uint16 // 0x00c8.
    Tag    uint16 // 0x2000 in tracked captures.
}
```

Field evidence:

| Field | Basis |
| --- | --- |
| Empty request | Capture scan shows all 49 tracked `0x20` payloads have length zero. |
| `Status` and `Tag` | Capture scan shows all 49 tracked `0x21` payloads have length four and value `00c82000`. |

Structification status: ready as a named empty request and fixed response.
