# BAP Control and Identity Packets: `0x06/0x07`, `0x0e/0x0f`, `0x12/0x13`, `0x15/0x16`, `0x17/0x18`, `0x19/0x1a`, `0x1e/0x1f`, `0x20/0x21`, `0x79/0x7a`, `0xfa/0xfb`, `0x12e/0x12f`

This file covers the small control, login, identity, and status-like BAP
packets that are not the main selected-account, generated-completion,
resource-list, or activity/director families. It is intended as input to Go
encoders/decoders. Observed values are defaults from the current capture
corpus, not protocol constants, unless a cited code path enforces them.

## RE Scope

Ghidra MCP is connected to project `destiny` with `EBOOT.1.24.elf` open. The
packet-id anchors below were recovered from the current 1.24 program with
`search_byte_patterns` for the PowerPC getter pattern
`li r3,<id>; blr`, `batch_decompile`, `get_bulk_xrefs`, and `read_memory`.
Inline Ghidra script execution is disabled in this bridge, so the broader
descriptor walk was done with targeted MCP calls rather than a custom script.

The Ghidra descriptor entries are arrays of OPD pointer slots. A descriptor
anchor below means: the getter function decompiles to `return <id>`, its OPD
slot has a data xref from the listed descriptor table address, and nearby OPD
slots were inspected for parser/codec functions when the packet had an opaque
body. The full descriptor struct type is still unnamed, so only self-evident
slot behavior is used as field evidence.

| Packet | Getter function | OPD slot and descriptor evidence | What the RE proves |
| --- | ---: | --- | --- |
| `0x06` | `0x00495178` returns `6` | OPD slots `0x0185e220` and `0x0185e240`; data xrefs from descriptor entries `0x013ed114` and `0x013ed164`. Adjacent OPDs decompile to field/default helpers at `0x005b22e4`, `0x005b25d4`, `0x005b25f0`, and `0x005b2604`. | The id is registered in the current client. Adjacent helpers prove fixed field accessors exist in the surrounding descriptor cluster, but they do not expose a direct 4111-byte request parser. |
| `0x07` | `0x0008085c` returns `7` | OPD slot `0x0185e450`, descriptor xref `0x013ed3e0`; also `0x0185e468 -> 0x013ed408` and several other data/call refs. | The response id is registered. The response payload split is from capture/server builder evidence, not a decompiled v1.24 response parser. |
| `0x0e` | `0x00081220` returns `0x0e` | OPD slot `0x01859120`, descriptor xref `0x013ea180`; also OPD `0x0185e5d8`. | The request id is registered. No stronger body parser was recovered. |
| `0x0f` | `0x00081090` returns `0x0f` | OPD slot `0x01859140`, descriptor xref `0x013ea1a8`; also OPD `0x0185e5f8`. | The response id is registered. |
| `0x12` | `0x00080c30` returns `0x12` | OPD slot `0x01858c28`, descriptor xref `0x013e9c08`. | The request id is registered. |
| `0x13` | `0x000846c8` returns `0x13` | OPD slot `0x01858c48`, descriptor xref `0x013e9c30`. | The response id is registered. |
| `0x15` | `0x00279430` returns `0x15` | OPD slot `0x01858c70`, descriptor xref `0x013e9c58`; direct call xref at `0x008dbe04`. Adjacent helper `0x004778c0` checks a one-byte value `0x05` and returns size `0x89`, but this does not match the observed 842-byte top-level payload. | The id is registered, but the observed top-level protobuf-like split remains capture-derived. |
| `0x16` | `0x00477ad0` returns `0x16` | OPD slot `0x01858c90`, descriptor xref `0x013e9c80`. | The response id is registered. |
| `0x17` | `0x00080e70` returns `0x17` | OPD slot `0x01858b28`, descriptor xref `0x013e9aa0`; nearby descriptor cluster includes `0x00476a4c`, which initializes many schema/descriptor pointers under `DAT_01ad5df0..DAT_01ad5f1c`. | The request id is registered and participates in a descriptor-backed family. The counted record wire layout is proven by captures, not by a recovered simple byte parser. |
| `0x18` | `0x00081850` returns `0x18` | OPD slot `0x01858b48`, descriptor xref `0x013e9ac8`; nearby functions include trap/wrapper callbacks `0x00476ed0` and `0x00477124`. | The response id is registered. |
| `0x19` | `0x004787b0` returns `0x19` | OPD slot `0x01859040`, descriptor xref `0x013e9fa0`; nearby clear-login cluster at `0x01858fc0..0x01859068` mostly decompiles to wrappers/trap callbacks. | The request id is registered. The inner auth blob is not split by the recovered code. |
| `0x1a` | `0x004787b8` returns `0x1a` | OPD slot `0x01859050`, descriptor xref `0x013ea0b8`. | The response id is registered. The local server's session-record builder gives the strongest field split. |
| `0x1e` | `0x00478700` returns `0x1e` | OPD slot `0x01859000`, descriptor xref `0x013ea068`. | The request id is registered. |
| `0x1f` | `0x00478750` returns `0x1f` | OPD slot `0x01859020`, descriptor xref `0x013ea090`. | The response id is registered. |
| `0x20` | `0x00db23e0` returns `0x20` | OPD slot `0x018592d8`, descriptor xref `0x013ea340`; computed call refs at `0x00fe9fe8` and `0x00fea8e8`. | The request id is registered. |
| `0x21` | `0x00279438` returns `0x21` | OPD slot `0x018592f8`, descriptor xref `0x013ea368`. | The response id is registered. |
| `0x79` | `0x004789f4` returns `0x79` | OPD slot `0x018590a0`, descriptor xref `0x013ea0e0`. | The request id is registered. |
| `0x7a` | `0x004789fc` returns `0x7a` | OPD slot `0x018590c0`, descriptor xref `0x013ea108`. | The response id is registered. |
| `0xfa` | `0x004785d0` returns `0xfa` | OPD slot `0x01858fb0`, descriptor xref `0x013ea018`; adjacent functions `0x004785d8` and `0x00478600` copy/validate exactly four bytes for a neighboring descriptor, but current captures have empty `0xfa`. | The keepalive id is registered; no `0xfa` payload fields are observed. |
| `0xfb` | `0x00478644` returns `0xfb` | OPD slot `0x01858fd0`, descriptor xref `0x013ea040`. | The keepalive-status id is registered. |
| `0x12e` | `0x00478d74` returns `0x12e` | OPD slot `0x0185e630`, descriptor xref `0x013ed718`; nearby `0x00477c88` returns `0x28` and `0x005b2eb0` forwards to `_opd_FUN_0099e380`. | The NAT-report id is registered. The nearby `0x28` size helper matches the 40-byte request length, but the field semantics still come from capture/code evidence. |
| `0x12f` | `0x00478dc4` returns `0x12f` | OPD slot `0x0185e650`, descriptor xref `0x013ed728`. | The status response id is registered. |

Static string search in `EBOOT.1.24.elf` found `UP0002-BLUS31181_00` at
`0x013c3ea8`, `0x01897120`, and `0x018979c3`. Exact byte search for the
preface magic found `44 45 53 54 49 4e 59 01` at `0x0134f270`, inside a data
block with no direct xrefs to that address. Searches for the captured service
locator substring `tiger.service`, the captured username substring `spooky`,
and `PS3_C` returned no matches. Treat those captured strings as
runtime/session material, not static client constants.

## Common Framing

Clear BAP frames use the outer format built by `clearBAPMessage`.

| Offset | Type | Field | Evidence |
| --- | --- | --- | --- |
| `0x00` | `u8` | frame marker, observed `0x01` | `clearBAPMessage` writes `out[0] = 0x01` in `internal/bap/replay.go:8661-8669`; `handleFrames` rejects other markers at `internal/bap/server.go:472-483`. |
| `0x01` | `u8` | frame kind, clear is `0x02` | `clearBAPMessage` writes `out[1] = 0x02` in `internal/bap/replay.go:8661-8669`; `handleFrames` dispatches `pending[1] == 0x02` to clear handling at `internal/bap/server.go:488-497`. |
| `0x02` | `u32be` | body length | `clearBAPMessage` writes `bodyLen = 6 + len(payload)` at `internal/bap/replay.go:8661-8669`; `handleFrames` reads it at `internal/bap/server.go:472-485`. |
| `0x06` | `u16be` | BAP message id | `clearBAPMessage` writes `msgID` at `internal/bap/replay.go:8661-8669`; `handleClearFrame` reads `body[0:2]` at `internal/bap/server.go:512-515`. |
| `0x08` | `u32be` | context | `clearBAPMessage` writes `context` at `internal/bap/replay.go:8661-8669`; `handleClearFrame` reads `body[2:6]` at `internal/bap/server.go:512-515`. |
| `0x0c` | bytes | payload | `clearBAPMessage` copies payload at `internal/bap/replay.go:8661-8669`; `handleClearFrame` slices `body[6:]` at `internal/bap/server.go:512-515`. |

Encrypted BAP plaintext uses the same inner `u16 id, u32 context, payload`
shape. `encryptedBAPMessage` writes it at `internal/bap/server.go:1693-1698`;
`handleEncryptedFrame` decrypts and reads it at
`internal/bap/server.go:560-593`. Status-only encrypted responses use
`encryptedStatusResponse`, which emits `u16 id, u32 context, u16 status`
(`internal/bap/server.go:1685-1690`).

```go
type BAPPlaintext struct {
    ID      uint16
    Context uint32
    Payload []byte
}

type StatusResponse struct {
    Status uint16 // default 200
}
```

## `0x1e/0x1f` Retail Preface

Captured examples:

- `captures/ps3/analysis/bap7b-list-copy.jsonl:2-3`, context `0`, payload
  lengths `128` and `130`.
- `captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl`,
  context `0`, same lengths.

Ghidra anchors:

- `0x00478700` returns request id `0x1e`; OPD slot `0x01859000` is referenced
  from descriptor `0x013ea068`.
- `0x00478750` returns response id `0x1f`; OPD slot `0x01859020` is referenced
  from descriptor `0x013ea090`.
- Exact byte search finds `DESTINY 01` at `0x0134f270` in static data, but
  `get_xrefs_to(0x0134f270)` returns no references. The capture boundaries
  below therefore use the static literal only as supporting evidence, not as a
  recovered parser.

### Request `0x1e`

| Offset | Type | Field | Evidence |
| --- | --- | --- | --- |
| `0x00` | `[7]byte` | magic, observed ASCII `DESTINY` | Capture payloads begin `44455354494e59`; examples above and other retail-preface captures match. |
| `0x07` | `u8` | protocol/version byte, observed `1` | Capture payloads begin `44455354494e5901`; no parser was recovered that constrains this field. |
| `0x08` | `[120]byte` | opaque preface/auth/session material | Captured request payload length is 128 in all scanned entries, leaving exactly 120 bytes after magic+version. |

### Response `0x1f`

| Offset | Type | Field | Evidence |
| --- | --- | --- | --- |
| `0x00` | `u16be` | status, observed `200` / `0x00c8` | Captures start `00c8`; replay maps `0x1e -> 0x1f` in `capturedBAPResponseID` at `internal/bap/replay.go:8500-8537`. |
| `0x02` | `[7]byte` | magic, observed ASCII `DESTINY` | Captures start `00c844455354494e59`. |
| `0x09` | `u8` | protocol/version byte, observed `1` | Captures start `00c844455354494e5901`. |
| `0x0a` | `[120]byte` | opaque preface response material | Captured response payload length is 130, leaving 120 bytes after status+magic+version. |

```go
type RetailPrefaceRequest struct {
    Magic   [7]byte // default "DESTINY"
    Version byte    // observed 1
    Opaque  [120]byte
}

type RetailPrefaceResponse struct {
    Status  uint16
    Magic   [7]byte
    Version byte
    Opaque  [120]byte
}
```

## `0x19/0x1a` Clear Session Login

Captured examples:

- `captures/ps3/analysis/bap7b-list-copy.jsonl:4-5`, context `1`, request
  length `253`, response length `86`.
- The tracked corpus has request lengths `253` and `261`; all responses are
  length `86`.

Ghidra anchors:

- `0x004787b0` returns request id `0x19`; OPD slot `0x01859040` is referenced
  from descriptor `0x013e9fa0`.
- `0x004787b8` returns response id `0x1a`; OPD slot `0x01859050` is referenced
  from descriptor `0x013ea0b8`.
- Nearby clear-login descriptor cluster `0x01858fc0..0x01859068` was
  decompiled. Functions such as `0x004787c0` and `0x00478814` are wrappers or
  trap-style codec callbacks and did not expose a split of the 248-byte field
  `1` body.

### Request `0x19`

The request is protobuf-like at the top level. The large field `1` body is an
opaque encrypted/auth blob.

| Field / bytes | Type | Field | Evidence |
| --- | --- | --- | --- |
| field `1`, tag `0x0a` | length-delimited, observed 248 bytes | encrypted/auth login blob | All scanned requests start `0a f8 01`: field `1`, wire type `2`, varint length `248`. This consumes bytes `0x03..0xfa` in the 253-byte form. |
| field `2`, tag `0x10` | varint, observed `1` or `2` | connection/login mode | 253-byte main-connection examples end `10 01`; activity/second-login examples end `10 02`. |
| field `3`, tag `0x18` | varint, only in 261-byte variants | extended login/session token | 261-byte examples parse as field `1` length 248, field `2 = 2`, then field `3` varint. Observed values vary, for example `0xf581c7d1c6a63c` in `captures/ps3/traffic/20260601-192730/decrypted/decrypted_bap.jsonl:348`. |

Do not split field `1` further from captures alone. The current ELF confirms
packet registration but the recovered descriptor cluster does not expose the
inside of this blob.

### Response `0x1a`

The server has a local generator and validator for this response.

| Offset | Type | Field | Evidence |
| --- | --- | --- | --- |
| `0x00` | `u16be` | status, observed/generated `200` | `loginResponseForContext` writes status `200` at `internal/bap/server.go:1632-1637`; `sessionPlaintextFromLoginPayload` requires status `200` at `internal/bap/crypto.go:78-87`; captures start `00c8`. |
| `0x02` | `u32be` | session record length, observed/generated `0x50` | `sessionRecordWithPlaintextAndKeys` writes `recordLen = 0x50` at `internal/bap/server.go:1648-1658`; validator reads the same length at `internal/bap/crypto.go:88-95`; captures show `00c800000050...`. |
| `0x06` | `[16]byte` | AES-CBC IV / record nonce | Generator writes the IV into record bytes `4:20` at `internal/bap/server.go:1659-1666`; validator uses `material[4:20]` as CBC IV at `internal/bap/crypto.go:108-113`. Retail captures contain per-session bytes here. |
| `0x16` | `[32]byte` when `RecordLen == 0x50` | encrypted session plaintext block | Generator encrypts into `record[20:20+ciphertextLen]` at `internal/bap/server.go:1662-1667`; validator computes `ciphertextLen = recordLen - 0x30` at `internal/bap/crypto.go:88-99`. |
| `0x36` | `[32]byte` | HMAC/SHA-256 over length/IV/ciphertext | Generator writes HMAC after ciphertext at `internal/bap/server.go:1668-1671`; validator slices and verifies the MAC at `internal/bap/crypto.go:98-105`. |

```go
type SessionLoginRequest struct {
    AuthBlob []byte // protobuf field 1, observed 248 bytes
    Mode     uint64 // protobuf field 2, observed 1 or 2
    Extra    *uint64 // protobuf field 3, only observed in 261-byte variants
    Raw      []byte
}

type SessionLoginResponse struct {
    Status     uint16
    RecordLen  uint32 // default 0x50
    IV         [16]byte
    Ciphertext []byte // observed 32 bytes when RecordLen == 0x50
    MAC        [32]byte
}
```

## `0x79/0x7a`, `0xfa/0xfb`, `0x12e/0x12f`, `0x0e/0x0f`

These are currently handled as simple status pairs when replay does not
provide a captured response. `handleEncryptedFrame` maps `0x0e -> 0x0f`,
`0x79 -> 0x7a`, `0xfa -> 0xfb`, and `0x12e -> 0x12f`, then calls
`encryptedStatusResponse(..., 200)` (`internal/bap/server.go:667-690`).
Replay maps the same ids in `capturedBAPResponseID`
(`internal/bap/replay.go:8500-8537`).

### Empty Request Families

| IDs | Request payload | Response payload | Evidence |
| --- | --- | --- | --- |
| `0x79/0x7a` | empty | `u16be status`, observed `00c8` | Ghidra getters `0x004789f4` and `0x004789fc`; descriptor anchors `0x013ea0e0` and `0x013ea108`. Corpus scan found 17 empty `0x79` requests and 17 two-byte `0x7a` responses. |
| `0xfa/0xfb` | empty | `u16be status`, observed `00c8` | Ghidra getters `0x004785d0` and `0x00478644`; descriptor anchors `0x013ea018` and `0x013ea040`. Corpus scan found 486 empty `0xfa` keepalives and 486 two-byte `0xfb` statuses. |

### NAT Report `0x12e`

Captured examples:

- `captures/ps3/analysis/bap7b-list-copy.jsonl:8-9`, context `3`.
- `captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl:8-9`,
  context `3`.

All 17 scanned `0x12e` requests are exactly 40 bytes. Ghidra gives the packet
getter at `0x00478d74` and a nearby descriptor helper `0x00477c88` that returns
`0x28`, matching the observed request length. The client-side field names are
still unknown.

| Offset | Type | Field | Evidence |
| --- | --- | --- | --- |
| `0x00` | `u16be` | size/marker, observed `0x0024` | All scanned `0x12e` payloads start `0024`; a 40-byte payload leaves 36 bytes after this field, matching the numeric value. |
| `0x02` | `[4]byte` | private/local IPv4 bytes | All scanned payloads have `c0 a8 01 c3`, i.e. `192.168.1.195`. `liveAccountIdentityFromClientPayload` separately reads account identity at `payload[26:32]`, so this leading address is not the identity suffix (`internal/bap/replay.go:8197-8204`). |
| `0x06` | `u16le` | private/local port, observed `3074` | Bytes `02 0c` decode as little-endian `3074`, matching the Demonware sockaddr convention used by replay endpoint helpers (`demonwareSockAddrWireLen = 6` in `internal/bap/replay.go:29`). |
| `0x08` | `[12]byte` | NAT mask/capability bytes | All scanned payloads have `00ff00ff000000ff00ff0000`; no parser was recovered, so keep it opaque. |
| `0x14` | `u32be` | stable token/nonce, observed `0x6b82630a` | All scanned payloads have `6b82630a`; static search for this literal in `EBOOT.1.24.elf` returned no matches, so treat it as runtime/capture data. |
| `0x18` | `u16be` | variable short | Corpus values include `6109`, `10a4`, `fb7e`, `4363`, `5dae`, `7439`, `f8df`, and `3fee`, while neighboring fields stay stable. This supports a separate 16-bit field boundary. |
| `0x1a` | `[6]byte` | account identity suffix | All scanned payloads have `00248d7586d4`; replay code treats exactly `payload[26:32]` as account identity for `0x12e` at `internal/bap/replay.go:8197-8204`. |
| `0x20` | `u8` | unknown flag, observed `0x03` | Stable across all scanned captures. |
| `0x21` | `[7]byte` | opaque tail, observed `00000000000002` | Stable across all scanned captures; no parser was recovered. |

```go
type NatReport12ERequest struct {
    PayloadSize uint16 // observed 0x0024
    LocalIP     [4]byte
    LocalPortLE uint16 // observed 3074
    Mask        [12]byte
    Token       uint32
    Nonce16     uint16
    AccountID   [6]byte
    Flags20     byte
    Tail        [7]byte
}
```

### Keyed Status `0x0e`

Captured examples:

- `captures/ps3/traffic/20260529-001245/decrypted/decrypted_bap.jsonl:115-121`,
  contexts `49` and `51`.
- `captures/ps3/traffic/20260609-154432/decrypted/decrypted_bap.jsonl`,
  contexts `50..57`, `88..89`, and `105..111`.

All 68 scanned `0x0e` requests are exactly 9 bytes and all `0x0f` responses
are `00c8`. Ghidra confirms ids `0x0e` and `0x0f` via getters `0x00081220`
and `0x00081090`; no body parser was recovered.

| Offset | Type | Field | Evidence |
| --- | --- | --- | --- |
| `0x00` | `u8` | phase/mode, observed `0x02` then `0x00` in paired groups | Capture groups send values like `024000000007bad13f` followed by `004000000007bad13f`; only this byte changes for the same key in paired groups. |
| `0x01` | `u64be` | key, often account/root or returned identity key | Reading bytes `1:9` yields `0x4000000007bad13f`, `0x4000000007afbf93`, `0x4000000001285679`, and related keys. These match the `0x18` returned parent-key family. |

```go
type Unknown0ERequest struct {
    Phase byte
    Key   uint64
}
```

## `0x20/0x21`

Captured examples:

- `captures/ps3/analysis/bap7b-list-copy.jsonl:17-18`, context `7`.
- Across the scanned corpus: 49 empty `0x20` requests and 49 four-byte
  `0x21` responses.

Ghidra anchors:

- `0x00db23e0` returns request id `0x20`; OPD slot `0x018592d8` is referenced
  from descriptor `0x013ea340`.
- `0x00279438` returns response id `0x21`; OPD slot `0x018592f8` is referenced
  from descriptor `0x013ea368`.

| Offset | Type | Field | Evidence |
| --- | --- | --- | --- |
| request | empty | no payload | All scanned `0x20` requests have payload length `0`; replay permits empty-payload context shift for `0x20` at `internal/bap/replay.go:7973-7980`. |
| response `0x00` | `u16be` | status, observed `200` | Captures start `00c8`; replay maps `0x20 -> 0x21` at `internal/bap/replay.go:8500-8537`. |
| response `0x02` | `u16be` | unknown code, observed `0x2000` | All scanned responses are exactly `00c82000`; no parser was recovered. |

```go
type Unknown20Request struct{}

type Unknown21Response struct {
    Status uint16
    Code   uint16 // observed 0x2000
}
```

## `0x12/0x13`

Captured examples:

- `captures/ps3/analysis/bap7b-list-copy.jsonl:48-50`, context `21`.
- 51 scanned request/response pairs all use the same 8-byte request token and
  13-byte response shape.

Ghidra anchors:

- `0x00080c30` returns request id `0x12`; OPD slot `0x01858c28` is referenced
  from descriptor `0x013e9c08`.
- `0x000846c8` returns response id `0x13`; OPD slot `0x01858c48` is referenced
  from descriptor `0x013e9c30`.

The request is raw 8-byte data, not a protobuf message. The response after
status is protobuf-like.

| Packet | Offset | Type | Field | Evidence |
| --- | --- | --- | --- | --- |
| `0x12` | `0x00` | `[8]byte` / `u64be` | token/raw value | Captures are exactly 8 bytes. The observed token bytes are `004c5486fb7e3c00`; interpreting as protobuf starts with field `0`, which is invalid, so keep it raw. |
| `0x13` | `0x00` | `u16be` | status, observed `200` | Captures begin `00c8`; replay maps `0x12 -> 0x13` at `internal/bap/replay.go:8500-8537`. |
| `0x13` | `0x02` | protobuf varint field `1` | token mirror | Gold response bytes after status start `08 80 f8 f8 db ef 90 95 26`; varint parse yields `0x004c5486fb7e3c00`. |
| `0x13` | after field `1` | protobuf varint field `2` | observed zero | Tail `10 00` is field `2`, wire type `0`, value `0`. |

```go
type Token12Request struct {
    Token uint64 // wire bytes are big-endian
}

type Token13Response struct {
    Status uint16
    Token  uint64 // protobuf field 1
    Code2  uint64 // protobuf field 2, observed 0
}
```

## `0x15/0x16`

Captured examples:

- `captures/ps3/analysis/bap7b-list-copy.jsonl:19-20`, context `8`.
- 20 scanned `0x15` requests all have length `842`; all `0x16` responses are
  `00c8`.

Ghidra anchors:

- `0x00279430` returns request id `0x15`; OPD slot `0x01858c70` is referenced
  from descriptor `0x013e9c58`.
- `0x00477ad0` returns response id `0x16`; OPD slot `0x01858c90` is referenced
  from descriptor `0x013e9c80`.
- Static search found `UP0002-BLUS31181_00` in the ELF but did not find the
  captured username or platform strings. The blob contains mixed static title
  and runtime identity material.

The request is protobuf-like at the top level.

| Offset / field | Type | Field | Evidence |
| --- | --- | --- | --- |
| field `1`, tag `0x0a` at offset `0x00` | length-delimited, observed 412 bytes | identity/capability blob A | All scanned requests start `0a 9c 03`; field body occupies bytes `0x03..0x19e`. |
| field `2`, tag `0x12` at offset `0x19f` | length-delimited, observed 10 bytes | capability/version blob | All scanned requests have `12 0a 82 80 80 80 0e 81 80 80 80 0e`; field body is bytes `0x1a1..0x1aa`. |
| field `3`, tag `0x1a` at offset `0x1ab` | length-delimited, observed 412 bytes | duplicate identity/capability blob B | All 20 scanned requests have field `3` body exactly equal to field `1` body. |
| response `0x16` | `u16be` | status, observed `200` | Server/replay maps `0x15 -> 0x16` (`internal/bap/replay.go:8500-8537`); captures show `00c8`. |

Visible strings inside the 412-byte blob include captured account/platform
values such as `spooky-octopus40`, `b3`, `UP0002-BLUS31181_00`, and `PS3_C`.
Keep the blob opaque in builders because the recovered parser evidence does
not split fields inside it.

```go
type IdentityCapability15Request struct {
    BlobA      []byte // protobuf field 1, observed 412 bytes
    Capability [10]byte // field 2, observed 82 80 80 80 0e 81 80 80 80 0e
    BlobB      []byte // protobuf field 3, observed duplicate of BlobA
}

func BuildIdentityCapability15(req IdentityCapability15Request) []byte {
    var out []byte
    out = appendProtoBytes(out, 1, req.BlobA)
    out = appendProtoBytes(out, 2, req.Capability[:])
    out = appendProtoBytes(out, 3, req.BlobB)
    return out
}

type Status16Response = StatusResponse
```

## `0x17/0x18` Identity Lookup

Captured examples:

- `captures/ps3/analysis/bap7b-list-copy.jsonl:53-54`, count `1`.
- `captures/ps3/traffic/20260529-001245/decrypted/decrypted_bap.jsonl:190-191`,
  count `2`.
- `captures/ps3/traffic/20260529-001245/decrypted/decrypted_bap.jsonl:313-314`,
  count `3`.
- `captures/ps3/traffic/20260601-192730/decrypted/decrypted_bap.jsonl:71`,
  count `7`.
- `captures/ps3/traffic/20260609-154432/decrypted/decrypted_bap.jsonl:72`
  and `:175`, counts `3` and `4`.

Ghidra anchors:

- `0x00080e70` returns request id `0x17`; OPD slot `0x01858b28` is referenced
  from descriptor `0x013e9aa0`.
- `0x00081850` returns response id `0x18`; OPD slot `0x01858b48` is referenced
  from descriptor `0x013e9ac8`.
- The nearby descriptor initializer `0x00476a4c` writes a large set of
  descriptor pointers under `DAT_01ad5df0..DAT_01ad5f1c`, including constants
  `0x1000`, `0x40`, `0x800`, `0x20`, `0x1412`, `0x114`, and `0x2f0`. That
  shows this family is descriptor-backed, but it does not directly split the
  36-byte wire records.

The counted layout is capture-proven:

| Packet | Offset | Type | Field | Evidence |
| --- | --- | --- | --- | --- |
| `0x17` | `0x00` | `u16be` | record count | Scanned request lengths are `40`, `76`, `112`, `148`, and `256`, matching `4 + count*36` for counts `1`, `2`, `3`, `4`, and `7`. |
| `0x17` | `0x02` | `u16be` | flags/schema, observed `0x07ff` | All 33 scanned requests start `count || 07ff`; no parser was recovered that makes this value constant. |
| `0x17` | `0x04` | repeated 36-byte records | identity lookup records | Length/count formula and visible string repetition prove the 36-byte record boundary. |
| `0x18` | `0x00` | `u16be` | status, observed/generated `200` | `buildIdentityLookupResponse` writes status at `internal/bap/generated.go:87-95`; captures start `00c8`. |
| `0x18` | `0x02` | bytes | request echo | Current server copies the whole request at `internal/bap/generated.go:91-94`; captures show response bytes `0x02..(0x02+request_len)` exactly echo the request for counts `1`, `2`, `3`, `4`, and `7`. |
| `0x18` | after echoed request | repeated `u64be` | returned parent/account keys, one per record | Response length formula is `2 + request_len + count*8`; count `3` vault response appends keys `4000000007afbf93`, `4000000007b4f0d7`, and `4000000007bc235b`. |

Each 36-byte request record splits as:

| Record offset | Type | Field | Evidence |
| --- | --- | --- | --- |
| `+0x00` | `[20]byte` | account/user display string, NUL-padded | Count-1 record contains `spooky-octopus40`; multi-record examples contain names such as `ABM2-5`, `Ar_tonelico_boy`, and `IIyakanell`. The 20-byte boundary is stable under 36-byte repetition. |
| `+0x14` | `[8]byte` | platform/build string, NUL-padded | Examples include `b3usps3`, `b7usps3`, `b0usps3`, `b5skps3`; this field starts immediately after the 20-byte user slot. |
| `+0x1c` | `[8]byte` | trailing flags/zeros, observed `0100000000000000` | All scanned records end with this tail, but keep it as an observed default. |

```go
type IdentityLookup17Request struct {
    Count   uint16
    Flags   uint16 // observed 0x07ff
    Records []IdentityLookupRecord // len == Count
}

type IdentityLookupRecord struct {
    User     [20]byte
    Platform [8]byte
    Tail     [8]byte // observed 01 00 00 00 00 00 00 00
}

type IdentityLookup18Response struct {
    Status     uint16
    Echo       IdentityLookup17Request
    ParentKeys []uint64 // len == Echo.Count
}

func BuildIdentityLookup18(req IdentityLookup17Request, keys []uint64) []byte {
    // Current generated.go only supports count 1. This builder is the capture-
    // proven general form: status, raw request echo, then one key per record.
    var out []byte
    out = appendU16BE(out, 200)
    out = append(out, MarshalIdentityLookup17(req)...)
    for _, key := range keys {
        out = appendU64BE(out, key)
    }
    return out
}
```

The existing server generator should be treated as a narrow compatibility
builder: it requires `identityLookupRequestLen == 40` and appends only
`identityLookupParentKey == 0x4000000007bad13f`
(`internal/bap/generated.go:14-15`, `internal/bap/generated.go:87-95`).

## `0x06/0x07` Service Select

Captured examples:

- `captures/ps3/analysis/bap7b-list-copy.jsonl:105-106`, context `2`, request
  length `4111`, response length `139`.
- `captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl:135`,
  context `2`, request length `4111`.

Ghidra anchors:

- `0x00495178` returns request id `0x06`; OPD slots `0x0185e220` and
  `0x0185e240` are referenced from descriptor entries `0x013ed114` and
  `0x013ed164`.
- `0x0008085c` returns response id `0x07`; OPD slot `0x0185e450` is referenced
  from descriptor entry `0x013ed3e0`.
- Static byte search did not find the captured `0x06` header prefix
  `03 00 05 05 17 80` in the current ELF, so that prefix is runtime/capture
  evidence rather than a static literal.

### Response `0x07`

The response is fully structured by the server builder and captures.

| Offset | Type | Field | Evidence |
| --- | --- | --- | --- |
| `0x00` | `u16be` | status, observed/generated `200` | `serviceSelectStatusPayload` writes status at `internal/bap/server.go:1562-1568`; captures start `00c8`. |
| `0x02` | `u8` | mode/type, observed/generated `2` | `serviceSelectStatusPayload` writes `payload[2] = 2` at `internal/bap/server.go:1562-1568`; captures start `00c802`. |
| `0x03` | `[8]byte` | selected-account/service token | `serviceSelectStatusPayload` copies token at `internal/bap/server.go:1562-1568`; `sendGeneratedServiceSelectResponse` obtains it from replay selected-account state at `internal/bap/server.go:1523-1532`. In captures, this token equals the first 8 bytes of following `0x08` selected-account requests on the activity connection. |
| `0x0b` | `[128]byte` | service locator string, NUL-padded | `serviceSelectStatusPayload` allocates `2+1+8+128` bytes and copies `serviceSelectLocator` at `internal/bap/server.go:1560-1568`; captured payload length is 139. Static string search did not find `tiger.service` in the ELF, so the locator should be variable. |

### Request `0x06`

All 12 scanned `0x06` requests are 4111 bytes. The client-side parser was not
recovered, but capture comparison gives stable byte ranges and anchors.

| Offset | Type | Field | Evidence |
| --- | --- | --- | --- |
| `0x00` | `[6]byte` | header prefix, observed `03 00 05 05 17 80` | All scanned `0x06` requests start with this prefix. Static search did not find this prefix in `EBOOT.1.24.elf`. |
| `0x06` | `u8` | variable selector byte | Corpus values include `0x01`, `0xa1`, and `0xa2` while bytes `0x00..0x05` and `0x07` remain stable. The first eight bytes are therefore better split as prefix, selector, and `0x40` than as one constant header. |
| `0x07` | `u8` | marker, observed `0x40` | Stable across all scanned `0x06` requests. |
| `0x08..0x202` | bytes | mostly zero padding/reserved region | Capture comparison shows no variation in this region in the scanned corpus. |
| `0x203..0x869` | bytes | dense opaque descriptor/state block | Nonzero block contains repeated `0x40` bytes and float-looking values. Variable subranges include `0x207..0x20c`, `0x351..0x354`, `0x359..0x35c`, and others; no parser was recovered. |
| `0x86a..0xe04` | bytes | sparse opaque block | Contains additional nonzero ranges and stable padding; no direct field parser recovered. |
| `0xe05` | `u64be` | account/root key anchor, observed `0x4000000007bad13f` | All 12 scanned requests contain `4000000007bad13f` at offset `0xe05`. This matches account/root keys returned by `0x18` and used in resource rows. |
| tail | bytes | zero padding / opaque tail | The last 128 bytes of scanned requests are zero. |

```go
type ServiceSelect6Request struct {
    HeaderPrefix [6]byte // observed 03 00 05 05 17 80
    Selector     byte    // observed 0x01, 0xa1, 0xa2
    HeaderMarker byte    // observed 0x40
    Raw          [4111]byte
}

func (r ServiceSelect6Request) AccountRootKeyAnchor() uint64 {
    return binary.BigEndian.Uint64(r.Raw[0xe05:0xe0d])
}

type ServiceSelect7Response struct {
    Status       uint16
    Mode         byte
    ServiceToken [8]byte
    Locator      [128]byte
}

func NewServiceSelect7(token [8]byte, locator string) ServiceSelect7Response {
    var out ServiceSelect7Response
    out.Status = 200
    out.Mode = 2
    out.ServiceToken = token
    copy(out.Locator[:], []byte(locator))
    return out
}
```

## RE Coverage and Remaining Unknowns

This section records the RE work performed for the still-opaque parts of this
file. These are unknowns after exploration, not unattempted tasks.

| Area | Evidence collected | Boundary now used |
| --- | --- | --- |
| `0x06` 4111-byte request | Current ELF has `0x06` getter `0x00495178`, OPD slots `0x0185e220/0x0185e240`, descriptor xrefs `0x013ed114/0x013ed164`, and adjacent field helpers in the `0x005b22e4..0x005b2838` cluster. Static search did not find the captured header prefix. Capture comparison across 12 requests found stable length, prefix, selector byte, account-key offset `0xe05`, and zero tail. | Keep the full raw request for round-trip; expose header prefix, selector, marker, and account-root key anchor for logging and matching. |
| `0x12e` NAT report | Current ELF has `0x12e` getter `0x00478d74`, descriptor xref `0x013ed718`, and nearby size helper `0x00477c88` returning `0x28`. Replay code independently uses `payload[26:32]` as account identity. Capture comparison across 17 requests shows only offset `0x18` varies among stable fields. | Use the 40-byte struct in this file. Keep mask, flag, and tail semantics unknown. |
| `0x17/0x18` identity lookup | Current ELF has `0x17`/`0x18` getters and descriptor xrefs `0x013e9aa0`/`0x013e9ac8`. Nearby `0x00476a4c` initializes descriptor tables but does not expose a simple record parser. Capture lengths prove `4 + count*36` requests and `2 + request + count*8` responses for counts `1`, `2`, `3`, `4`, and `7`. | Use the counted record model. The server's current count-1 generator is a narrow special case. |
| `0x19` field `1` auth blob | Current ELF registers `0x19`/`0x1a`, but adjacent decompiled functions are wrappers/trap-style codec callbacks. Corpus parsing proves top-level fields `1`, `2`, and optional `3`; field `1` remains a 248-byte opaque blob. | Use a top-level protobuf-like struct with opaque `AuthBlob` and optional `Extra`. |
| `0x15` identity blob | Current ELF registers `0x15`/`0x16`; static search distinguishes title-id string material from runtime username/platform material. All scanned captures have field `1` and field `3` as identical 412-byte blobs plus a stable 10-byte field `2`. | Use the top-level protobuf-like struct and keep 412-byte blobs opaque. |
| Empty/status pairs | Current ELF has getters and descriptor anchors for `0x79/0x7a`, `0xfa/0xfb`, and `0x20/0x21`. Captures show no payload for requests and fixed status responses. | Use named empty/status builders; no opaque body remains. |
