# 0x0A/0x0B Generated Completion

## Observed Shape

`0x0a` is an encrypted client-to-server generated request whose first two bytes
are a big-endian token. `0x0b` is the matching server response. The common
response body is nine bytes:

```text
00 c8 <token:u16> 18 <server_sequence:u32>
```

Capture scan token set:

```text
0x0068, 0x0069, 0x00cd, 0x00ce, 0x0193, 0x0195,
0x01f5, 0x01f7, 0x01f8, 0x01f9, 0x02bd, 0x02be, 0x0321
```

Current notes also catalog static or adjacent generated families `0x0192`,
`0x0385`, and `0x0388`.

## Ghidra Anchors

Current `/EBOOT.1.24.elf` generated-token construction sites:

- `0x00471ca4`: instruction `li r5,0x193`; nearby code stores the selected
  item key words around `0x00471d3c`.
- `0x00472420`: instruction `li r5,0x1f8`; captured request body carries the
  selected character row key.
- `0x00472e58`: instruction `li r5,0x1f9`; captured request body is the compact
  teardown form.

These addresses were verified against `EBOOT.1.24.elf` with Ghidra MCP assembly
context.

## Go Skeleton

```go
type GeneratedRequest struct {
    Token uint16 // offset 0x00.
    Body  []byte // token-specific bytes after offset 0x02.
}

type GeneratedStatus struct {
    Status         uint16 // offset 0x00, observed 0x00c8.
    Token          uint16 // offset 0x02.
    SequenceTag    byte   // offset 0x04, observed 0x18 in common status.
    ServerSequence uint32 // offset 0x05.
}

type EquipItemRequest struct {
    Token   uint16 // 0x0193.
    ItemKey uint64 // offset 0x02.
    Tail    byte   // offset 0x0a.
}

type VaultTransferRequest struct {
    Token     uint16 // 0x0195.
    Operation uint16 // offset 0x02.
    ItemKey   uint64 // offset 0x04.
    Tail      [7]byte
}

type CreateCharacterRequest struct {
    Token uint16 // 0x01f5.
    Body  []byte // opaque creation/customization bitstream.
    // Known body-relative MSB bit fields:
    // Three (present:1 + biased-u8:8) fields: race, gender, class.
    // Values after subtracting 128: race 0=Human/1=Awoken/2=Exo,
    // gender 0=masculine/1=feminine, class 0=Titan/1=Hunter/2=Warlock.
    // Bit27: fixed 234-bit appearance schema8080181a.
}

type SelectCharacterRequest struct {
    Token        uint16 // 0x01f8.
    CharacterKey uint64 // offset 0x02.
    Tail         byte
}

type ChangeCharacterRequest struct {
    Token uint16 // 0x01f9.
    Tail  byte   // observed 0x00.
}
```

Field evidence:

| Field | Basis |
| --- | --- |
| Request `Token` | `GeneratedRequestToken` in `internal/bap/generated.go` reads `payload[:2]`; capture scan groups all `0x0a` bodies by that value. |
| `EquipItemRequest` | `ParseEquipItemRequest` requires token `0x0193`, payload length `11`, `u64` at `2:10`, and tail at `10`; Ghidra `0x00471ca4` loads token `0x0193`. |
| `VaultTransferRequest` | `ParseVaultTransferRequest` requires token `0x0195`, length `19`, operation at `2:4`, key at `4:12`, and seven-byte tail; `notes/bap-packet-map.md` records vault/postmaster captures using this form. |
| `CreateCharacterRequest` | `captures/ps3/traffic/20260528-235221/decrypted/decrypted_bap.jsonl` frame order `363` sends token `0x01f5` when the user finishes character creation. The current v2 parser strips the two-byte token, keeps most of the body opaque, and decodes class/race/gender as body-relative MSB bit fields. The captured Warlock request decodes to `class=warlock`, `race=human`, `gender=masculine`; the later `c0607010...` Titan request actually decodes to `class=titan`, `race=human`, `gender=feminine` (September 14 correction). |
| `SelectCharacterRequest` | `ParseSelectCharacterRequest` requires token `0x01f8`, length `11`; Ghidra `0x00472420` loads token `0x01f8`. |
| `ChangeCharacterRequest` | `ParseChangeCharacterRequest` requires token `0x01f9`, length `3`; Ghidra `0x00472e58` loads token `0x01f9`; captured body is `01f900`. |
| Common `GeneratedStatus` | `generatedZeroAStatusPayload` in `internal/bap/replay.go` rewrites the common `00c8 token 18 seq` template; capture scan shows 242 common nine-byte responses. |

Large `0x0b` responses for tokens such as `0x00ce` and `0x01f8` contain
resource-list material and should be represented as `GeneratedStatus` plus
`OpaqueBody` or packetized into the `0x7b` resource-list structures once split.

`0x01f5` has a non-common 17-byte success response in the create capture:
`00 c8 01 f5 18 <sequence:u32> <compact-created-key:u64>`. For created
character key `0x200000000ef38648`, the captured compact key suffix is
`0x00000000ef386480`, matching `(character_key & 0xffffffff) << 4`.

Known `0x01f5` create-body fields are body-relative after removing the token,
using MSB-first bit numbering:

| Body bit offset | Length | Meaning | Observed values |
| --- | --- | --- | --- |
| `0` | `9` | present + race/species biased u8 | `0=Human`, `1=Awoken`, `2=Exo` |
| `9` | `9` | present + gender biased u8 | `0=masculine`, `1=feminine` |
| `18` | `9` | present + class biased u8 | `0=Titan`, `1=Hunter`, `2=Warlock` |
| `27` | `234` | fixed appearance `8080181a` | copied unchanged into character resource root2 |

Subtract 128 from each encoded u8. All three presence bits must be set in
creation. The former overlapping bit16/20/22 interpretation was wrong.
