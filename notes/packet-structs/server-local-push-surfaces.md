# Server-Local Push Surfaces

This note covers BAP ids and app-wrapper ids that the current replay server can
emit for local probes even though they are not observed as direct retail packet
families in the tracked decrypted captures. Treat these as scaffold/probe
payload shapes, not as proof that the retail server sends the same direct ids
in normal login or Tower flows.

## Current Server IDs

`bapMessageName` names the direct ids used by the local push machinery:
`0x09`, `0x11`, `0x14`, `0x1b`, `0x1c`, `0x64`, `0x7b`, `0x7c`, `0xa1`, and
`0x12d` (`internal/bap/server.go:4408`). `buildPushes` emits these ids from
`-bap-push-mode` branches (`internal/bap/server.go:2588`). Capture-backed ids
such as `0x09`, `0x7b`, and `0x12d` are documented in their own packet notes;
this file records only the local direct scaffold forms.

The app-wrapper form is outer BAP `0x11` with a separate `AppID`. Its envelope
is documented in `notes/packet-structs/0x10-0x11-activity-handoff.md`.
`bapAppIDName` names the known app ids `0x09`, `0x1b`, `0x1d`, `0x1e`, `0x2c`,
`0x7b`, and `0x12d` (`internal/bap/server.go:4491`). Ghidra current-v1.24
function `0x005b3b18` is the app descriptor lookup cited in the `0x10/0x11`
note; it compares the requested app id against registered descriptor id
getters before routing.

## Direct `0x1b` Profile Buffer

```go
type LocalProfileBuffer1B struct {
    Bytes [0x100]byte
}

func NewLocalProfileBuffer1B() LocalProfileBuffer1B {
    var p LocalProfileBuffer1B
    copy(p.Bytes[:], []byte("d1-local-profile"))
    return p
}

type CountedLocalProfileBuffer1B struct {
    Count byte
    Data  [0xff]byte
}
```

Field evidence:

| Field | Evidence |
| --- | --- |
| `Bytes` length `0x100` | `profileBufferPayload` allocates `make([]byte, 0x100)` and copies ASCII `d1-local-profile` at the start (`internal/bap/server.go:4598`). |
| `Count` | `countedProfileBufferPayload` writes the string length to byte `0` and copies the name at byte `1` (`internal/bap/server.go:4604`). |
| Setup-complete marker | `profileSetupCompletePayload` starts from the counted form, increments the count, and writes byte `1` at the appended position (`internal/bap/server.go:4612`). |

## Direct `0x09` and `0x64` Selected-Account Probes

These are local probe payloads and are not the capture-backed selected-account
`0x09` response envelope documented in
`notes/packet-structs/0x08-0x09-selected-account.md`.

```go
type LocalSelectedAccountProbe struct {
    Variant     byte
    AccountID   uint64
    SlotOrState uint32
    Tail        [4]byte
}
```

Field evidence:

| Field | Evidence |
| --- | --- |
| total length `0x11` | `selectedAccountPayload` allocates `make([]byte, 0x11)` (`internal/bap/server.go:4619`). |
| `Variant` | `selectedAccountPayload` writes byte `0` to `1` (`internal/bap/server.go:4619`). |
| `AccountID` | `selectedAccountPayloadWithIDs` writes big-endian `uint64(1)` at bytes `1:9` (`internal/bap/server.go:4625`). |
| `SlotOrState` | `selectedAccountPayloadWithIDs` writes big-endian `uint32(1)` at bytes `9:13` (`internal/bap/server.go:4625`). |
| direct ids | `buildPushes` can emit this payload as direct `0x09` and direct `0x64`; `bapMessageName` names `0x64` as `selected-account-extended` (`internal/bap/server.go:2795`, `internal/bap/server.go:2807`, `internal/bap/server.go:4464`). |

## Direct `0x14` Compact Gate

```go
type LocalCompactGate14 struct {
    Kind  byte
    Value uint32
    Tail  [4]byte
}
```

Field evidence:

| Field | Evidence |
| --- | --- |
| total length `9` | `compactNinePayload` allocates `make([]byte, 9)` (`internal/bap/server.go:4632`). |
| `Kind` | `compactNinePayload` writes its `kind` argument at byte `0` (`internal/bap/server.go:4632`). |
| `Value` | `compactNinePayload` writes big-endian `value` at bytes `1:5` (`internal/bap/server.go:4632`). |
| direct id | `buildPushes` emits direct `0x14` for `direct-14-zero`, `direct-14-minus1`, and many bootstrap modes; `bapMessageName` names it `account-activity-bind` (`internal/bap/server.go:2799`, `internal/bap/server.go:4436`). |

Some probe modes send the 9-byte raw selector payload from
`raw1DTrampolinePayload` as direct `0x14`. That raw selector shape is documented
with `0x1c/0x1d` in `notes/packet-structs/0x1c-0x1d-application-challenge.md`.

## Direct `0x1c` Type-5 Content Package

```go
type LocalContentPackage1C struct {
    Type uint32
    ID   uint32
    Body [0x10c]byte
}
```

Field evidence:

| Field | Evidence |
| --- | --- |
| total length `0x114` | `contentPackageType5Payload` allocates `make([]byte, 0x114)` (`internal/bap/server.go:4639`). |
| `Type` | `contentPackageType5Payload` writes big-endian `5` at bytes `0:4` (`internal/bap/server.go:4639`). |
| `ID` | `contentPackageType5Payload` writes big-endian `1` at bytes `4:8` (`internal/bap/server.go:4639`). |
| direct id | `buildPushes` emits this as direct `0x1c` for `direct-1c-type5`; the capture-backed challenge branch is documented separately in `notes/packet-structs/0x1c-0x1d-application-challenge.md` (`internal/bap/server.go:2803`). |

## AppID `0x2c` Parent Bind

This is an app-wrapper payload sent over outer BAP `0x11`, not direct BAP
`0x2c`.

```go
type LocalParentBindApp2C struct {
    ParentType byte
    Padding1   [7]byte
    ParentKey  uint64
    StateArg   byte
}
```

Field evidence:

| Field | Evidence |
| --- | --- |
| total length `0x11` | `parentBindPayload` allocates `make([]byte, 0x11)` (`internal/bap/server.go:4646`). |
| `ParentType` | `parentBindPayload` writes its first argument at byte `0` (`internal/bap/server.go:4646`). |
| `ParentKey` | `parentBindPayload` writes big-endian `parentKey` at bytes `8:16` (`internal/bap/server.go:4646`). |
| `StateArg` | `parentBindPayload` writes `stateArg` at byte `0x10` (`internal/bap/server.go:4646`). |
| wrapper id | `buildPushes` emits this through `appID: 0x2c`; `bapAppIDName` names `0x2c` as `parent-bind` (`internal/bap/server.go:2805`, `internal/bap/server.go:4499`). |

## Direct `0x7c` Compact Record

```go
type LocalCompactRecord7C struct {
    RecordID  uint32
    RecordKey uint64
    Tail      [2]byte
}
```

Field evidence:

| Field | Evidence |
| --- | --- |
| total length `0x0e` | `compactRecordPayload` allocates `make([]byte, 0x0e)` (`internal/bap/server.go:4654`). |
| `RecordID` | In account-id mode, `compactRecordPayload` writes big-endian `1` at bytes `0:4` (`internal/bap/server.go:4654`). |
| `RecordKey` | In account-id mode, `compactRecordPayload` writes big-endian `uint64(1)` at bytes `4:12` (`internal/bap/server.go:4654`). |
| direct id | `buildPushes` emits this as direct `0x7c`; `bapMessageName` names it `compact-record` (`internal/bap/server.go:2809`, `internal/bap/server.go:4472`). |

## Direct `0xa1` Variable Blob

```go
type LocalVariableBlobA1 struct {
    Kind       byte
    ID         uint32
    BodyLen    uint32
    Kind1Extra [4]byte
    Body       []byte
}
```

Field evidence:

| Field | Evidence |
| --- | --- |
| `Kind` | `variableBlobPayload` accepts only kinds `1` and `2` and writes kind at byte `0` (`internal/bap/server.go:4663`). |
| `ID` | `variableBlobPayload` writes big-endian `id` at bytes `1:5` (`internal/bap/server.go:4663`). |
| `BodyLen` | `variableBlobPayload` writes big-endian `len(body)` at bytes `5:9` (`internal/bap/server.go:4663`). |
| `Kind1Extra` | `variableBlobPayload` uses a 13-byte header for kind `1` and a 9-byte header for kind `2`; bytes `9:13` are reserved/zero in the current builder (`internal/bap/server.go:4663`). |
| direct id | `buildPushes` emits this as direct `0xa1` in `direct-7b-type4-snapshot-a1-emptyblob`; `bapMessageName` names it `variable-blob` (`internal/bap/server.go:2833`, `internal/bap/server.go:4474`). |

## Raw Auth Trampoline AppIDs

```go
type RawAuthSelectorApp1D struct {
    AccountIndex byte
    PrivateSlot  byte
    CurrentSlot  byte
    Tail         [6]byte
}

type RawAuthCarrierApp1E struct {
    ActivityStateLike []byte
}
```

Field evidence:

| Field | Evidence |
| --- | --- |
| app ids | `bapAppIDName` names `0x1d` as `auth-trampoline-selector` and `0x1e` as `auth-trampoline-carrier` (`internal/bap/server.go:4497`). |
| selector bytes | `raw1DTrampolinePayload` allocates 9 bytes and writes account/private/current slot bytes at offsets `0`, `1`, and `2` (`internal/bap/server.go:5854`). |
| carrier bytes | `raw1ETrampolinePayload` starts from `mode4ActivityPayload`, writes the same first three selector bytes, and copies ASCII `d1local0` at bytes `0x10:0x18` (`internal/bap/server.go:5862`). |

The carrier payload is activity-state-like and should use the `0x12d` field
names from `notes/packet-structs/0x12c-0x12d-activity-state.md` when it is
parsed.
