# 0x2a/0x2b Director Activity

## Current generated implementation (2026-09-26)

Runtime capture lookup is removed. `internal/bapwire/director.go` serializes
`DirectorSelectionState` (typed policy + candidate rules) and
`DirectorReservation` (typed peers). `v2/internal/bap/director_policy.go`
selects the static 1.24 policy using current decoded activity selection;
Tower and Strike have distinct headers, while all nine supported story,
Patrol, Guardian and City variants share one header. Candidate rules are
common to all. Strike timeout uses the server matchmaker's 60-second setting.

Current naming correction: subtype3 is `PeerSetupRelease`. An explicit native
clear operation sets desired setup state to zero; the sender releases the
existing setup handle, and its matching response clears that handle.
`DirectorPeerSetupStatus` models the shared field5 response: subtype2 returns
the handle, subtype3 acknowledges release with an empty body. The older
`LaunchGate` spelling below is historical. See the
[native dispatch, actual pairs and compatibility checks](../../progress_logs/2026-10-26-visual-semantics/infrastructure/director-peer-setup-stage-source003.json).

Ghidra message getter/decoder `00477d94/00477d9c` identifies protobuf descriptor
`01306900`; selection child `013067dd` references policy `01306628` and rules
`013067a4`. Packed descriptor interpretation was checked at `00bfbeac` and
`00bfb514`; dispatch `005b5358` reaches `00490a30`, which copies the decoded
policy to the request owner's continuation state. Individual unknown policy
hashes/enums/floats remain `UnknownFieldN` after these attempts. No generic
protobuf tree or captured packet body is embedded in production.

Tower/Strike reservations advertise actual live hosts. The experimental local
Venus world host now uses `worldhost.Identity`, generated once per app lifetime
and shared by BAP and STUN. Its security ID and key are the same in the
Director advertisement and DTLS lookup. `worldwire.PeerRecord` provides the
shared security-ID/address/key structure. Reservation float fields 3/5 remain
unknown (scoring is only an inference), with local default 1.

Historical capture readers and rewrite helpers are test-only. The remaining
sections below preserve wire/capture evidence and older proposed models;
they are not descriptions of current runtime replay. R1's remaining Venus
membership/join/probe identity reconciliation is required before dynamic
validation; see `notes/capture-replacement-plan.md` and
`progress_logs/2026-09-26-director-capture-replacement.md`.


## Scope

`0x2a` is an encrypted client-to-server director/activity request. `0x2b` is
the corresponding encrypted server-to-client status. The pair uses
protobuf-like tags after the normal BAP plaintext wrapper.

The existing packet map classifies this as the director/activity family:
requests commonly carry `field 1 = 2`, `field 2 = subtype`, `field 3 =
session token`, and subtype-specific nested fields; responses begin with
status `00c8` and mirror subtype/session fields
(`notes/bap-packet-map.md:31`, `notes/bap-packet-map.md:56`). The
structification inventory marks this pair high priority because it controls
launch, peer/no-peer, endpoint, and activity status branches
(`notes/bap-structification-inventory.md:89`).

Correction from the 2026-06-26 hardware Director-open/no-launch capture
`captures/ps3/traffic/20260626-112811`: opening the Director and seeing an
available Moon landing/quest node produced no `0x2a` request and no `0x2b`
response in 61 decrypted BAP frames. Keep this family tied to activity launch
and transition state, not to a lazy Director destination-options query.

Ghidra evidence is useful for the activity-domain label, but not for naming the
outer `0x2a` subtype enum. In `EBOOT.1.24.elf`, string search finds activity
names including `request_activity_host` at `0x012e44cc`,
`start_activity_host` at `0x012e44e4`, `start_activity_host_response` at
`0x012e44fc`, `request_peer_reservation` at `0x012e4534`,
`release_peer_reservation` at `0x012e4554`, `advance_replication_epoch` at
`0x012e48dc`, and `reservations_failed` at `0x012e48fc`. The selected-account
activity handler decompile at `0x005b3ca0` validates selected-account variant
byte `1` before calling `FUN_00336d54`, and the selected-account dispatch
helper at `0x00272ca4` walks table `DAT_018980e0`. Those addresses belong to
the `0x08/0x09` selected-account activity stream, so this note keeps the outer
`0x2a` subtype names capture-driven.

## Current Replay Behavior

The replay server still names these outer IDs `unknown-2a-request` and
`unknown-2b-status` (`internal/bap/server.go:4460`), but it already depends on
their structure:

| Behavior | Evidence |
| --- | --- |
| Pairing | `capturedBAPResponseID` maps client `0x2a` to server `0x2b` (`internal/bap/replay.go:8860`). |
| Context | `capturedServerResponseUsesClientContext` includes `0x2b`, so replay treats the response context as client-request context (`internal/bap/replay.go:8737`). |
| Request subtype | `capturedTwoARequestSubtype` requires request bytes `08 ?? 10 <subtype>` and returns payload byte `3` (`internal/bap/replay.go:8213`). |
| Response subtype | `capturedTwoBStatusSubtype` requires status `00c8`, protobuf tag `08`, then reads the following varint as subtype (`internal/bap/replay.go:8220`). |
| Varint parser | `protoReadVarint` is standard protobuf-style unsigned LEB128; the field walker handles wire types 0, 1, 2, and 5 (`internal/bap/replay.go:8664`, `internal/bap/replay.go:8725`). |
| Dynamic token echo | Replay extracts raw request field tag `0x18` and rewrites response field tag `0x10` with those exact varint bytes (`internal/bap/replay.go:5274`, `internal/bap/replay.go:8651`). |
| Subtype replay | Captured `0x2b` statuses are cached by subtype and replayed with live context/token (`internal/bap/replay.go:5246`, `internal/bap/replay.go:5262`). |
| Subtype-3 synthetic status | When subtype `3` has no captured status, `syntheticTwoBStatus` builds `00 c8 08 03 10 <token> 2a 00` (`internal/bap/replay.go:5287`). |
| Peer UDP rewrite | Captured `0x2b` payloads are scanned for 60-byte Demonware peer records; private/public sockaddrs inside those records are rewritten, zeroed, dropped, or converted to a no-peer response depending on `ReplayPeerUDPEndpoint` (`internal/bap/replay.go:10126`, `internal/bap/replay.go:10223`, `internal/bap/replay.go:10253`). |

Tests lock in the important builder shapes. A cached subtype-1 response
`00c8080110aa011a01ff` is replayed as `00c8080110bb011a01ff` when the live
request token changes (`internal/bap/replay_test.go:220`). A synthetic
subtype-3 response is exactly `00c8080310bb012a00`
(`internal/bap/replay_test.go:247`). Peer no-peer rewriting produces
`00c8080110<token>1a03109003` (`internal/bap/replay_test.go:78`), and gold
no-peer replay tests require subtype-1 `0x2b` statuses to end with
`1a03109003` (`internal/bap/replay_test.go:10952`).

## Observed Capture Rows

The two requested captures show subtypes `1`, `2`, `3`, and `4`:

| Capture row | Direction | Subtype | Payload shape |
| --- | --- | ---: | --- |
| `captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl:59` | `0x2a` | `4` | `08 02 10 04 18 <token> 5a 0c ...` |
| `captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl:60` | `0x2b` | `4` | `00 c8 08 04 10 <token> 22 ab 01 ...` |
| `captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl:61` | `0x2a` | `2` | common fields plus `42 58 ...`, local peer record, PSN name `spooky-octopus40` |
| `captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl:62` | `0x2b` | `2` | `00 c8 08 02 10 <token> 2a 05 08 <handle>` |
| `captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl:63` | `0x2a` | `1` | common fields plus `3a 4d ...` reservation/member blob |
| `captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl:64` | `0x2b` | `1` | endpoint-free no-peer status `1a 03 10 90 03` |
| `captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl:108` | `0x2a` | `3` | common fields plus `4a 05 08 <handle>` |
| `captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl:109` | `0x2b` | `3` | compact status `2a 00` |
| `captures/ps3/traffic/20260609-154432/decrypted/decrypted_bap.jsonl:65` | `0x2b` | `1` | peerful status containing two 60-byte peer records and two PSN names |
| `captures/ps3/traffic/20260609-154432/decrypted/decrypted_bap.jsonl:167` | `0x2b` | `1` | peerful status containing one 60-byte peer record and one PSN name |

`0x2a` and `0x2b` contexts pair directly in those rows. For example, June 8
context `25` is subtype `4` request/response, context `26` is subtype `2`,
context `27` is subtype `1`, and context `45` is subtype `3`.

## Common Request Envelope

All observed `0x2a` payloads begin with this protobuf-like envelope:

```text
08 02                 field 1 varint = 2
10 <subtype-varint>   field 2 varint = subtype
18 <token-varint>     field 3 varint = dynamic session/request token
...                   subtype-specific fields
```

Proposed Go skeleton:

```go
type ProtoVarint struct {
    Value uint64
    Raw   []byte // original varint bytes, preserved for exact re-encode
}

type ProtoField struct {
    Number  int
    Wire    int
    RawTag  []byte
    RawData []byte // varint bytes, fixed bytes, or length-delimited body
}

type DirectorActivitySubtype uint64

const (
    DirectorActivitySubtypeUnknown DirectorActivitySubtype = 0

    // Subtype 1: peer-list or no-peer reservation status branch.
    DirectorActivitySubtypePeerReservation DirectorActivitySubtype = 1

    // Subtype 2: peer/local setup branch that returns a short handle.
    DirectorActivitySubtypePeerSetup DirectorActivitySubtype = 2

    // Subtype 3: compact launch/status gate using the subtype-2 handle.
    DirectorActivitySubtypeLaunchGate DirectorActivitySubtype = 3

    // Subtype 4: director/activity selection bootstrap with large candidate response.
    DirectorActivitySubtypeDirectorSelection DirectorActivitySubtype = 4
)

type DirectorActivityRequest2A struct {
    SchemaVersion ProtoVarint              // field 1, observed value 2.
    Subtype       DirectorActivitySubtype  // field 2.
    Token         ProtoVarint              // field 3, raw varint echoed by 0x2b field 2.

    CommonZero       *ProtoVarint              // field 4, observed on subtypes 1/2/3.
    ActivityKey      *ProtoVarint              // field 5, observed raw fbf5a0f90d.
    PeerReservation  *PeerReservationRequest   // field 7, subtype 1.
    PeerSetup        *PeerSetupRequest         // field 8, subtype 2.
    LaunchGate       *LaunchGateRequest        // field 9, subtype 3.
    Selection        *DirectorSelectionRequest // field 11, subtype 4 and common tail.
    Unknown          []ProtoField
}
```

Field evidence:

| Field | Boundary and type | Evidence |
| --- | --- | --- |
| `SchemaVersion` | `field 1`, wire 0, varint. Observed `08 02`. | Packet map says requests commonly include `1=2` (`notes/bap-packet-map.md:56`); `capturedTwoARequestSubtype` validates tag `08` before the subtype tag (`internal/bap/replay.go:8213`); every requested capture row above begins `0802`. |
| `Subtype` | `field 2`, wire 0, varint. Observed `1..4`. | `capturedTwoARequestSubtype` validates tag `10` at byte offset `2` and returns byte `3` (`internal/bap/replay.go:8213`); tests match requests by subtype despite dynamic payloads (`internal/bap/replay_test.go:1517`). |
| `Token` | `field 3`, wire 0, raw varint. | Replay extracts tag `0x18` from request offset `0` and copies the raw bytes into `0x2b` tag `0x10` (`internal/bap/replay.go:5274`, `internal/bap/replay.go:8600`, `internal/bap/replay.go:8651`); captures show the same raw token in each paired response, for example June 8 lines `59` and `60`. |
| `CommonZero` | `field 4`, wire 0, varint. Observed value `0` on subtypes `1`, `2`, and `3`. | June 8 subtype-2 row `61` has `20 00`, subtype-1 row `63` has `20 00`, and subtype-3 row `108` has `20 00`; subtype-4 row `59` omits the field. |
| `ActivityKey` | `field 5`, wire 0, varint. Observed raw `fb f5 a0 f9 0d`, decoded `3743955707`. | June 8 subtype-2 row `61`, subtype-1 row `63`, and subtype-3 row `108` all contain `28 fbf5a0f90d`; subtype-4 carries the same value inside field 11. |
| `PeerReservation` | `field 7`, wire 2, length-delimited. | Subtype-1 requests use tag `3a` and lengths `0x4d` or `0x4e` in June 8 rows `63`, `69`, and `73`; the nested payload parses as protobuf-like fields. |
| `PeerSetup` | `field 8`, wire 2, length-delimited. | Subtype-2 requests use tag `42`; first setup rows have length `0x58` (June 8 row `61`, June 9 row `62`), later setup rows have length `0xa9 01` and include the handle returned by subtype-2 responses (June 8 rows `90` and `103`). |
| `LaunchGate` | `field 9`, wire 2, length-delimited. | Subtype-3 requests use tag `4a 05 08 <handle>`; June 8 row `108` carries `4a050898b6c40f`, matching the handle returned at row `62`. |
| `Selection` | `field 11`, wire 2, length-delimited. | Subtype-4 request row `59` carries `5a0c08fbf5a0f90d10c8cb80f605`; subtypes `1` and `2` also carry shorter field-11 tails such as `5a0808fbf5a0f90d1000` and `5a0408001000`. |

## Common Response Envelope

All observed `0x2b` payloads begin with status `00c8` followed by a
protobuf-like envelope:

```text
00 c8                status uint16, big-endian, observed OK
08 <subtype-varint>  field 1 varint = subtype
10 <token-varint>    field 2 varint = request token
...                  subtype-specific fields
```

Proposed Go skeleton:

```go
type DirectorActivityStatus2B struct {
    Status  uint16                  // offset 0x00, observed 0x00c8.
    Subtype DirectorActivitySubtype // field 1 after status.
    Token   ProtoVarint             // field 2 after status; mirrors request field 3.

    PeerReservation *PeerReservationStatus  // field 3, subtype 1.
    Selection       *DirectorSelectionState // field 4, subtype 4.
    HandleStatus    *ActivityHandleStatus   // field 5, subtypes 2 and 3.
    Unknown         []ProtoField
}
```

Field evidence:

| Field | Boundary and type | Evidence |
| --- | --- | --- |
| `Status` | Payload bytes `0x00:0x02`, big-endian uint16. Observed `0x00c8`. | `capturedTwoBStatusSubtype` refuses payloads whose first two bytes are not `00c8` (`internal/bap/replay.go:8220`); every listed `0x2b` capture row begins `00c8`. |
| `Subtype` | After status, `field 1`, wire 0, varint. | `capturedTwoBStatusSubtype` requires tag `08` at payload offset `2` and reads the varint at offset `3` (`internal/bap/replay.go:8220`). |
| `Token` | After status, `field 2`, wire 0, raw varint. | `rewriteCapturedTwoBToken` replaces tag `0x10` starting at offset `2`, leaving status and subtype intact (`internal/bap/replay.go:8651`); tests verify the live request token is copied into a replayed response (`internal/bap/replay_test.go:2489`). |
| `PeerReservation` | `field 3`, wire 2, length-delimited. | Subtype-1 no-peer response is `1a03109003` in June 8 row `64`; subtype-1 peerful responses use `1a bf 01 ...` or `1a 61 ...` in June 9 rows `65` and `167`. |
| `Selection` | `field 4`, wire 2, length-delimited. | Subtype-4 response row `60` uses tag `22` and length `0xab 01`; June 9 row `61` has the same field and length with a different token. |
| `HandleStatus` | `field 5`, wire 2, length-delimited. | Subtype-2 response row `62` uses `2a050898b6c40f`; subtype-3 response row `109` uses `2a00`; `syntheticTwoBStatus` emits the same empty field-5 body for subtype `3` (`internal/bap/replay.go:5296`). |

## Subtype 4: Launch-time Activity Selection Bootstrap

Subtype `4` is the first `0x2a/0x2b` exchange in observed launch clusters, not
when simply opening the Director. The request is short and carries only the
common fields plus field `11`:

```text
08 02
10 04
18 <token>
5a 0c
  08 <activity-key-varint>     observed raw fbf5a0f90d
  10 <selection-varint>        observed raw c8cb80f605
```

The response is much larger:

```text
00 c8
08 04
10 <token>
22 ab 01 <171-byte selection state>
```

The 171-byte field-4 body parses as nested protobuf-like fields:

```text
field 1 len 23:
  field 1 varint raw 94fae7d50f
  field 2 varint 1
  field 3 varint 15
  field 4 varint 5
  field 5 varint 1
  field 8 varint 32
  field 9 varint 1
  field 11 fixed32 raw 3333333f

field 2 len 143:
  repeated field 1 / field 2 entries
  entries carry varint IDs, small enum-like varints, fixed32 raw cdcccc3d,
  and repeated raw 94fae7d50f varints
```

Proposed Go wrappers:

```go
type DirectorSelectionRequest struct {
    ActivityKey ProtoVarint // nested field 1.
    Selector    ProtoVarint // nested field 2.
    Unknown     []ProtoField
}

type DirectorSelectionState struct {
    Header     []ProtoField // field 1 body, parsed but names unknown.
    Candidates []ProtoField // field 2 body, repeated nested entries preserved.
    Unknown    []ProtoField
}
```

Evidence: June 8 rows `59` and `60` show the subtype-4 request/response pair
at Tower launch; June 9 rows `60` and `61` repeat the same shape with a
different token. The clean `20260626-112811` Director-open/no-launch hardware
capture has no `0x2a/0x2b`, so subtype `4` should not be used as evidence for
an open-time destination fetch. The replay tests also require subtype `4`
matching by subtype even when the token and payload differ
(`internal/bap/replay_test.go:1517`, `internal/bap/replay_test.go:1533`).

June 16 launch/cutscene correlation makes the nested subtype-4 request
selection body useful as a destination discriminator:

| Capture/log event | `0x2a` time | Selection body | Paired `0x2b` state |
| --- | --- | --- | --- |
| Tower launch, `20260616-161919` `16:24:13` | `16:24:14.575` | `f1=0xfbf5a0f90d`, `f2=0xc8cb80f605` | `state_sha=d3e69c9f` |
| Old Russia/Earth, `20260616-161919` `16:29:17` | `16:29:17.233` | `f1=0xc395f3cf0b`, `f2=0xf4b3a6a406` | `state_sha=465a24eb` |
| The Dark Within, `20260616-161919` `16:44:04` | `16:44:02.387` | `f1=0xc295f3cf0b`, `f2=0xf4b3a6a406` | `state_sha=465a24eb` |
| Moon/The Dark Beyond, `20260616-161919` `17:18:54` | `17:18:54.022` | `f1=0xa4e2dee90d`, `f2=0xf4b3a6a406` | `state_sha=465a24eb` |
| Moon/The Dark Beyond, `20260616-172247` `17:24:37` | `17:24:38.390` | `f1=0xa4e2dee90d`, `f2=0xf4b3a6a406` | `state_sha=465a24eb` |

The Moon-specific launch value in these rows is the request selection tuple,
not the whole subtype-4 response state. Several non-Moon activity launches
share the same paired `0x2b` state hash.

## Subtype 2: Peer Setup Handle

Subtype `2` requests carry the common fields, a local/global key, peer setup
material, and a field-11 tail. The first setup request in a cluster has this
top-level shape:

```text
08 02
10 02
18 <token>
20 00
28 <activity-key raw fbf5a0f90d>
42 58 <88-byte peer setup>
5a 04 <field11 tail: 08001000>
```

The 88-byte field-8 body parses as:

```text
field 2 len 84:
  field 1 len 0
  field 2 len 62:
    field 1 len 60: local Demonware-style peer record
  field 3 len 16: PSN name, observed "spooky-octopus40"
field 3 varint 0
```

Later subtype-2 requests have a larger field-8 body (`len = 169`) that starts
with the handle previously returned by subtype-2 status:

```text
42 a9 01
  field 1 varint <handle>
  field 2 len 155:
    field 1 len 71: member/reservation body
    field 2 len 62: local peer record
    field 3 len 16: PSN name
  field 3 varint raw 94fae7d50f
```

The subtype-2 response is compact:

```text
00 c8
08 02
10 <token>
2a 05
  08 <handle>
```

Proposed Go wrappers:

```go
type PeerSetupRequest struct {
    Handle      *ProtoVarint        // nested field 1 in the larger form.
    LocalPeer   *NamedPeerBlob      // nested body containing peer record + PSN name.
    TailValue   *ProtoVarint        // observed nested field 3.
    Unknown     []ProtoField
}

type NamedPeerBlob struct {
    Record  DemonwarePeerRecord
    Name    string
    Unknown []ProtoField
}

type ActivityHandleStatus struct {
    Handle *ProtoVarint // nested field 1 for subtype 2; absent for subtype 3.
}
```

Evidence: June 8 rows `61` and `62` show the first subtype-2 handle response
`2a050898b6c40f`; June 8 row `90` shows later subtype-2 request field-8
starting with `0898b6c40f`. June 9 rows `62` and `63` show the same shape with
handle `c7d4cd0f`. Tests keep skipped subtype-2 responses queued by subtype
(`internal/bap/replay_test.go:1569`) and explicitly prevent unrelated `0xab`
payloads from being treated as repeated `0x2a` status traffic
(`internal/bap/replay_test.go:2428`).

## Subtype 1: Peer Reservation or No-Peer Status

Subtype `1` requests carry field `7` rather than field `8`:

```text
08 02
10 01
18 <token>
20 00
28 <activity-key raw fbf5a0f90d>
3a <len> <reservation/member body>
5a 08 <field11 tail: 08 <activity-key> 10 00>
```

The nested reservation/member body includes a 69- or 70-byte field-1 body, a
varint raw `94fae7d50f`, and several small varints/fixed32 values. It should be
parsed as protobuf-like fields and re-emitted with raw preservation until
higher-level names are proven.

The subtype-1 response has two observed shapes.

No-peer status:

```text
00 c8
08 01
10 <token>
1a 03
  10 90 03   nested field 2 varint = 400
```

Peerful status:

```text
00 c8
08 01
10 <token>
1a <len>
  repeated field 1: named peer entries
  field 2 varint = 400
```

Each named peer entry parses as:

```text
field 1 len 62:
  field 1 len 60: Demonware peer/security record
field 2 len 16: PSN name
field 3 fixed32
field 5 fixed32
```

Proposed Go wrappers:

```go
type PeerReservationRequest struct {
    MemberBody []ProtoField
    Unknown    []ProtoField
}

type PeerReservationStatus struct {
    Peers  []NamedPeerRecord
    Status ProtoVarint // nested field 2, observed 400.
    Unknown []ProtoField
}

type NamedPeerRecord struct {
    Record DemonwarePeerRecord
    Name   string
    Fixed3 uint32 // protobuf fixed32 raw bytes.
    Fixed5 uint32 // protobuf fixed32 raw bytes, observed 0x3f800000 in peerful rows.
}

type DemonwarePeerRecord struct {
    Raw [60]byte

    SecurityID      [8]byte  // record[0:8], native BdSecurityId8.
    PrivateSockAddr [6]byte  // record[8:14], IPv4 + little-endian UDP port.
    PrivateMetadata [12]byte // record[14:26].
    PublicSockAddr  [6]byte  // record[26:32], IPv4 + little-endian UDP port.
    PublicMetadata  [12]byte // record[32:44].
    SecurityKey     [16]byte // record[44:60], native BdSecurityKey16.
}
```

Evidence: June 8 row `64` is the no-peer response and exactly matches the
server no-peer builder tail `1a03109003` (`internal/bap/replay.go:10234`).
June 9 row `65` has a peerful subtype-1 response with two named peer entries
and row `167` has one; the raw payloads include names `AngryKestrel1095` and
`Hikaru-Ichijyo54`. `capturedDemonwarePeerRecordSpans` detects peer records
only as `0a 3c <60 bytes>` and `looksLikeCapturedDemonwarePeerRecord` validates
non-zero private/public sockaddrs with non-zero little-endian ports
(`internal/bap/replay.go:10253`, `internal/bap/replay.go:10300`). The rewrite
code only mutates record bytes `8:14` and `26:32`
(`internal/bap/replay.go:10155`), and tests verify those are the private and
public endpoints in the observed record shape (`internal/bap/replay_test.go:58`).

Network notes provide semantic support for the peer record fields: prior
captures identify a `0x2b` peer record with security/session id, private
endpoint, public endpoint, and peer name, followed by UDP to that public
endpoint about 110 ms later (`notes/network-observations.md:150`). The same
notes previously marked the final 16 bytes as a likely `bdSecurityKey`
(`notes/network-observations.md:282`). Static recovery now closes that gap:
the join-goal codec's `WorldJoinDataBase60` native layout is exactly
`BdSecurityId8`, `DemonwarePeerAddress36`, `BdSecurityKey16`, with private and
public six-byte endpoints at peer-address offsets `+0` and `+18`. The captured
record is therefore a fixed native Demonware connection object, even though
the meanings of the two 12-byte address-metadata spans remain open.

## Subtype 3: Launch Gate

Subtype `3` requests are compact and carry the subtype-2 handle in field `9`:

```text
08 02
10 03
18 <token>
20 00
28 <activity-key raw fbf5a0f90d>
4a 05
  08 <handle>
```

The response is the smallest `0x2b` status:

```text
00 c8
08 03
10 <token>
2a 00
```

Proposed Go wrapper and generator:

```go
type LaunchGateRequest struct {
    Handle ProtoVarint // nested field 1.
    Unknown []ProtoField
}

func BuildTwoBSubtype3Status(tokenRaw []byte) []byte {
    out := []byte{0x00, 0xc8, 0x08, byte(DirectorActivitySubtypeLaunchGate), 0x10}
    out = append(out, tokenRaw...)
    out = append(out, 0x2a, 0x00)
    return out
}
```

Evidence: June 8 rows `108` and `109` show `4a050898b6c40f` paired with
`2a00`; June 9 rows `71` and `73` show the same with handle `c7d4cd0f`.
`syntheticTwoBStatus` constructs the same response body for subtype `3`
directly from the live request token (`internal/bap/replay.go:5287`), and
tests assert exact generated payloads `00c8080310bb012a00` and
`00c8080310ac022a00` (`internal/bap/replay_test.go:247`,
`internal/bap/replay_test.go:2489`).

## Generator Strategy

The packet pair is ready for struct-backed encoding with raw unknown-field
preservation. The safest immediate encoder is a tagged-field builder:

```go
func BuildDirectorActivityStatus2B(m DirectorActivityStatus2B) []byte {
    out := []byte{byte(m.Status >> 8), byte(m.Status)}
    out = appendProtoVarint(out, 1, uint64(m.Subtype))
    out = appendRawProtoVarint(out, 2, m.Token.Raw)

    switch m.Subtype {
    case DirectorActivitySubtypePeerReservation:
        out = appendLenField(out, 3, marshalPeerReservationStatus(m.PeerReservation))
    case DirectorActivitySubtypeDirectorSelection:
        out = appendLenField(out, 4, marshalDirectorSelectionState(m.Selection))
    case DirectorActivitySubtypePeerSetup:
        out = appendLenField(out, 5, marshalActivityHandleStatus(m.HandleStatus))
    case DirectorActivitySubtypeLaunchGate:
        out = append(out, 0x2a, 0x00)
    }
    return appendUnknownFields(out, m.Unknown)
}

func BuildTwoBSubtype1NoPeers(tokenRaw []byte) []byte {
    out := []byte{0x00, 0xc8, 0x08, byte(DirectorActivitySubtypePeerReservation), 0x10}
    out = append(out, tokenRaw...)
    out = append(out, 0x1a, 0x03, 0x10, 0x90, 0x03)
    return out
}
```

Structification verdict: `0x2a/0x2b` should be replaced with these structured
wrappers before more replay-specific branch handling is added. The field
boundaries are established by protobuf wire tags, current replay code, and
multiple captures; the large selection and reservation bodies can remain raw
`ProtoField` trees while the server starts generating subtype, token,
no-peer, peer-endpoint, and launch-gate responses intentionally.
