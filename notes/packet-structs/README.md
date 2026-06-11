# BAP Packet Struct Notes

These notes describe the packet payloads currently observed in the replay
server corpus. The common BAP frame wrapper is not repeated in every struct:

```go
type BAPFrame struct {
    Prefix   byte   // 0x01, validated by internal/bap/server.go handleFrames.
    Kind     byte   // 0x02 clear, 0x01 encrypted.
    BodyLen  uint32 // big-endian; length of Body.
    Body     []byte // clear body or AES-GCM tag+ciphertext.
}

type BAPPlaintext struct {
    ID      uint16 // big-endian BAP message id.
    Context uint32 // big-endian request/response context.
    Payload []byte
}
```

Evidence: `internal/bap/server.go` reads `BodyLen` from frame bytes `2:6`,
dispatches clear frame kind `0x02` and encrypted frame kind `0x01`, then parses
plaintext as `u16 id`, `u32 context`, and payload. Capture JSONL stores the
post-plaintext fields as `id`, `context`, and `payload_hex`.

Observed tracked-corpus outer IDs:

```text
0x006/0x007, 0x008/0x009, 0x00a/0x00b, 0x00c/0x00d,
0x00e/0x00f, 0x010/0x011, 0x012/0x013, 0x015/0x016,
0x017/0x018, 0x019/0x01a, 0x01c/0x01d, 0x01e/0x01f,
0x020/0x021, 0x02a/0x02b, 0x079/0x07a, 0x07b, 0x0ab,
0x0fa/0x0fb, 0x12c/0x12d, 0x12e/0x12f
```

Capture scan evidence: tracked decrypted BAP JSONL files under
`captures/ps3/traffic/**/decrypted*` plus `captures/ps3/analysis/bap7b-list-copy.jsonl`.
The active no-peer Tower gold corpus is
`captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl`.

Current server-local scaffold ids:

```text
direct: 0x09, 0x14, 0x1b, 0x1c, 0x64, 0x7b, 0x7c, 0xa1, 0x12d
outer 0x11 app ids: 0x09, 0x1b, 0x1d, 0x1e, 0x2c, 0x7b, 0x12d
```

Those local push/probe payloads are documented in
`notes/packet-structs/server-local-push-surfaces.md`. Capture-backed versions
of the same ids, such as selected-account `0x09`, resource-list `0x7b`, and
activity-state `0x12d`, remain documented in their packet-specific files.

Implementation-facing priorities:

| IDs | Structification value |
| --- | --- |
| `0x08/0x09` | Highest. Explicit envelope and enum are known; body semantics drive activity state. |
| `0x7b` | Highest. Outer struct exists; child schema-bitstream builders are the production data path. |
| `0x0a/0x0b` | High. Token-specific request structs already exist for item, vault, and character mutations. |
| `0x2a/0x2b`, `0x10/0x11`, `0x12c/0x12d` | High around activity launch, endpoint, and peer/no-peer branch control. |
| `0x06/0x07`, `0x17/0x18` | Medium. Narrow builders exist and can be named cleanly. |
| `0x0c/0x0d`, `0x0e/0x0f`, `0x12/0x13`, `0x20/0x21`, `0x79/0x7a`, `0xfa/0xfb`, `0x12e/0x12f` | Low. Small fixed/status shapes. |
| `0x1e/0x1f`, `0x19/0x1a`, `0x15/0x16`, `0xab`, `0x1c/0x1d` | Capture-backed for now, with named wrappers preserving opaque spans. |
