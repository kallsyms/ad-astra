# 0x15/0x16 Identity Capability

## Observed Shape

`0x15` is an encrypted client request with an 842-byte protobuf-like body.
`0x16` is a two-byte status response `00c8`.

Capture example from `captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl`:

```text
0x15 len=842 head=0a9c034100000000000000019230000000014400080014c580...
0x16 len=2   body=00c8
```

Current server behavior: `handleEncryptedFrame` maps `0x15` to `0x16` and emits
`encryptedStatusResponse(..., 200)` when replay does not answer first.

## Binary Evidence

Ghidra current-v1.24 getters register this pair: `0x00279430` returns request
id `0x15` and has OPD slot `0x01858c70` referenced from descriptor
`0x013e9c58`; `0x00477ad0` returns response id `0x16` and has OPD slot
`0x01858c90` referenced from descriptor `0x013e9c80`. Static string search in
the ELF found title-id material such as `UP0002-BLUS31181_00`, while captured
username/platform strings are runtime material inside the protobuf-like body.
The recovered binary anchors register the pair but do not split the inner
842-byte identity/capability request beyond the top-level tagged fields.

## Go Skeleton

```go
type IdentityCapabilityRequest15 struct {
    ProtoFields []ProtoField // preserve exact unknown fields and ordering.
}

type IdentityCapabilityStatus16 struct {
    Status uint16 // observed 0x00c8.
}
```

Packet facts worth preserving in a builder:

| Span | Basis |
| --- | --- |
| `0x0a 0x9c 0x03 ...` prefix | All scanned `0x15` requests start with protobuf field 1, length `0x019c`, followed by a large binary identity/capability blob. |
| Duplicated identity material | `notes/bap-packet-map.md` records duplicated binary identity/capability blobs with PS3/user/build strings; captures include platform/build strings inside the 842-byte body. |
| `Status` | All scanned `0x16` responses are `00c8`; server generic status path writes it. |

Structification status: use a protobuf-preserving decoder rather than a flat
byte blob. The current replay server only requires the named request wrapper
and status response.
