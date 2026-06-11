# 0x19/0x1A Clear Session Login

## Observed Shape

`0x19` is the clear client session-login request. `0x1a` is the clear server
session-login response that installs BAP session crypto for later encrypted
frames. Both use the clear BAP envelope split read by `handleClearFrame` in
`internal/bap/server.go:515-518` and written by `clearBAPMessage` in
`internal/bap/replay.go:8995-9004`.

Current tracked capture scan:

| ID | Direction | Frame kind | Payload length | Count |
| --- | --- | ---: | ---: | ---: |
| `0x19` | client to server | `2` clear | `253` | `27` |
| `0x19` | client to server | `2` clear | `261` | `12` |
| `0x1a` | server to client | `2` clear | `86` | `39` |

Primary capture examples:

- `captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl:4-5`:
  `0x19` length `253`, `0x1a` length `86`.
- `captures/ps3/traffic/20260527-002932/decrypted-retail-preface/decrypted_bap.jsonl:3`
  and `:42`: `0x19` length `253`, `0x1a` length `86`.
- `captures/ps3/traffic/20260609-154432/decrypted/decrypted_bap.jsonl:317-318`
  and `:465-466`: `0x19` length `261`, `0x1a` length `86`.

## Ghidra Anchors

Verified against the loaded `EBOOT.1.24.elf` with Ghidra MCP
`batch_decompile`:

| Address | Evidence |
| --- | --- |
| `0x004787b0` | Packet getter decompiles as `return 0x19;`. |
| `0x004787b8` | Packet getter decompiles as `return 0x1a;`. |
| `0x004787c0` | Adjacent clear-login callback is a non-returning wrapper through `FUN_00d98a20`; it does not expose fields inside the auth blob. |
| `0x00478814` | Adjacent clear-login callback is a non-returning wrapper through `FUN_00d989fc`; it does not expose fields inside the auth blob. |

## Request `0x19`

The request payload is protobuf-like at the top level. The large field `1`
is opaque auth/session material.

| Payload bytes | Type | Field | Citation basis |
| --- | --- | --- | --- |
| `0x00` | protobuf tag `0x0a` | field `1`, length-delimited | Every observed `0x19` request starts with `0a f8 01`; see `20260608-231701` line `4` and `20260609-154432` lines `317` and `465`. |
| `0x01..0x02` | varint | `AuthBlobLen`, observed `248` | `f8 01` is protobuf varint `248`; the total `253` form is `1 + 2 + 248 + 2`. |
| `0x03..0xfa` | `[248]byte` | `AuthBlob` | The Ghidra callbacks above do not split this blob. The bytes vary per SignOn token/capture while the length remains `248`. |
| `0xfb` | protobuf tag `0x10` | field `2`, varint | In both observed lengths the tag immediately follows the 248-byte blob. |
| `0xfc` | varint | `Mode` | Observed `1` in first clear login connections and `2` in later/activity clear login connections. The value is capture data, not a constant. |
| `0xfd` | protobuf tag `0x18` | field `3`, varint, only in 261-byte form | The 261-byte form appends `18` plus a seven-byte varint; see `20260609-154432` lines `317` and `465`. |
| `0xfe..0x104` | varint | `ServiceToken`, only in 261-byte form | Decoding `1886ddced1c6a63c` gives `0xf1346a33ae86`, which is the selected-account token at the head of the following encrypted `0x08` request on `20260609-154432` line `319`. Decoding `18ace3ced1c6a63c` gives `0xf1346a33b1ac`, matching the following `0x08` on line `467`. |

## Response `0x1a`

The response is a status plus an encrypted session record. The server generator
and validator provide the strongest field split.

| Offset | Type | Field | Citation basis |
| ---: | --- | --- | --- |
| `0x00` | `uint16` big-endian | `Status` | `loginResponseForContext` writes `200` at `internal/bap/server.go:1635-1640`; `sessionPlaintextFromLoginPayload` requires status `200` at `internal/bap/crypto.go:82-87`; captures start `00c8`. |
| `0x02` | `uint32` big-endian | `RecordLen` | `sessionRecordWithPlaintextAndKeys` writes `recordLen = 0x50` at `internal/bap/server.go:1651-1660`; the validator reads it at `internal/bap/crypto.go:88-95`; captures show `00c800000050...`. |
| `0x06` | `[16]byte` | `CBCIV` | The generator fills record bytes `4:20`, which are payload offsets `0x06:0x16`, before AES-CBC encryption (`internal/bap/server.go:1659-1669`). The validator decrypts with `material[4:20]` (`internal/bap/crypto.go:108-113`). |
| `0x16` | `[RecordLen-0x30]byte` | `Ciphertext` | The generator encrypts into record bytes `20:20+ciphertextLen`; for `RecordLen == 0x50`, ciphertext is `0x20` bytes (`internal/bap/server.go:1651-1669`). The validator computes the same length (`internal/bap/crypto.go:88-99`). |
| `0x36` | `[32]byte` | `MAC` | The generator writes HMAC-SHA256 after ciphertext (`internal/bap/server.go:1671-1674`); the validator slices and checks it at `internal/bap/crypto.go:98-105` and `:120-128`. |

## Session Crypto Relationship

The `0x1a` session-record plaintext becomes the AES-GCM state for encrypted BAP
frames:

- `sessionPlaintextFromLoginPayload` validates status, record length, HMAC, and
  AES-CBC decrypts the ciphertext using the BAP token key and MAC key
  (`internal/bap/crypto.go:78-117`).
- `newSessionCryptoFromPlaintext` derives the AES-GCM key from
  `plaintext[0x0c:0x1c]`, the base nonce from `plaintext[:0x0c]`, the server
  transmit nonce from that base nonce, and the receive nonce from the same base
  nonce with the last byte toggled (`internal/bap/crypto.go:42-57`).
- `TestSessionCryptoFromCapturedLoginResponse` confirms the May 27 captured
  `0x1a` payload decrypts into `txNonce=19811b1f2cae96736a3e82e0`,
  `rxNonce=19811b1f2cae96736a3e82e1`, and session-key SHA-256 prefix
  `f53973378f71197a` (`internal/bap/replay_test.go:12318-12339`).
- Replay may use the selected captured `0x1a`, rewrap it with SignOn token
  pairs loaded from the capture, or substitute another decryptable captured
  login response. That logic is in `internal/bap/replay.go:1114-1155` and
  `:8913-8992`.

## Go Sketch

```go
type SessionLoginRequest19 struct {
    AuthBlob     [248]byte
    Mode         uint64
    ServiceToken *uint64 // field 3; present only in the 261-byte form.
}

type SessionLoginResponse1A struct {
    Status     uint16
    RecordLen  uint32
    CBCIV      [16]byte
    Ciphertext []byte // len = RecordLen - 0x30
    MAC        [32]byte
}

type SessionRecordPlaintext struct {
    Raw [32]byte
}

func (p SessionRecordPlaintext) AESGCMKey() [16]byte {
    var key [16]byte
    copy(key[:], p.Raw[0x0c:0x1c])
    return key
}

func (p SessionRecordPlaintext) BaseNonce() [12]byte {
    var nonce [12]byte
    copy(nonce[:], p.Raw[:0x0c])
    return nonce
}

func NewSessionLoginResponse1A(record []byte) SessionLoginResponse1A {
    // record is the bytes after Status: u32be len, IV, ciphertext, MAC.
    r := SessionLoginResponse1A{
        Status:    200,
        RecordLen: binary.BigEndian.Uint32(record[:4]),
    }
    copy(r.CBCIV[:], record[4:20])
    cipherLen := int(r.RecordLen) - 0x30
    r.Ciphertext = append([]byte(nil), record[20:20+cipherLen]...)
    copy(r.MAC[:], record[20+cipherLen:20+cipherLen+32])
    return r
}
```

For generation, reuse the repo's record helpers rather than embedding secrets
in this struct: `sessionRecordWithPlaintextAndKeys` builds the `RecordLen`,
IV, ciphertext, and MAC fields (`internal/bap/server.go:1651-1674`), while
`loginResponseForContext` wraps them in the clear `0x1a` envelope
(`internal/bap/server.go:1635-1640`).
