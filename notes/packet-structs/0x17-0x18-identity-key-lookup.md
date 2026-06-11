# 0x17/0x18 Identity Key Lookup

## Observed Shape

`0x17` is an encrypted identity/key lookup request. The common startup request
is 40 bytes. Newer captures also show 76, 112, 148, and 256-byte variants.
`0x18` is a status plus echoed request material and parent keys.

Common example from `captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl`:

```text
0x17 request len=40
000107ff73706f6f6b792d6f63746f70757334300000000062337573707333000100000000000000

0x18 response len=50
00c8 <40-byte request> 4000000007bad13f
```

Current server behavior: `sendIdentityLookupResponse` calls
`buildIdentityLookupResponse`, which supports the 40-byte request by returning
`00c8`, the request bytes, and parent key `0x4000000007bad13f`.

## Binary Evidence

Ghidra current-v1.24 getters register this pair: `0x00080e70` returns request
id `0x17` and has OPD slot `0x01858b28` referenced from descriptor
`0x013e9aa0`; `0x00081850` returns response id `0x18` and has OPD slot
`0x01858b48` referenced from descriptor `0x013e9ac8`. Nearby descriptor
initializer `0x00476a4c` writes a large descriptor-pointer cluster under
`DAT_01ad5df0..DAT_01ad5f1c`, confirming this family is descriptor-backed.
The simple counted 36-byte record boundary is capture-proven rather than
exposed by that initializer.

## Go Skeleton

```go
type IdentityLookupRequest17 struct {
    Prefix     uint16 // offset 0x00, observed 0x0001 or larger variant index.
    Flags      uint16 // offset 0x02, observed 0x07ff.
    NameBlock  []byte // opaque counted/fixed string block for this variant.
    Tail       []byte
}

type IdentityLookupStatus18 struct {
    Status     uint16
    Request    []byte   // exact echoed request bytes.
    ParentKeys []uint64 // one or more u64 keys appended by server.
}

func BuildCommonIdentityLookupStatus(req [40]byte) IdentityLookupStatus18 {
    return IdentityLookupStatus18{
        Status:  200,
        Request: req[:],
        ParentKeys: []uint64{0x4000000007bad13f},
    }
}
```

Field evidence:

| Field | Basis |
| --- | --- |
| Common request length | Capture scan: 25 of 33 tracked `0x17` requests are 40 bytes. |
| `Status` | `buildIdentityLookupResponseWithParentKey` writes big-endian `200` at response `0:2`. |
| `Request` echo | Same builder copies the whole request after the status word. |
| `ParentKeys` | Same builder appends `identityLookupParentKey`, currently `0x4000000007bad13f`; longer captured `0x18` responses append multiple parent keys. |

Structification status: common 40-byte form is ready. Longer forms should be
represented by the same status wrapper with exact echoed request bytes and a
variable `ParentKeys` tail.
