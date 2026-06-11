# 0xab Push Container and Client Status Report

## Summary

Outer BAP `0xab` has two related faces in the current evidence:

- A BAP push/container handler in the client. Current v1.24 code reads the
  first two payload bytes as an inner BAP id, resolves the inner handler/codec,
  optionally decodes the payload tail, and queues a simulation event. This
  is BAP id `0xab` decimal `171`, not Demonware service `210`.
- Retail client-to-server status reports. The observed June 8 and June 9
  hardware captures send protobuf-like `0xab` payloads containing account,
  endpoint, metrics, and `NO CONNECTION` status strings. These reports normally
  do not expect a direct `0xac` response in the replay server.

Structification status: represent the observed client reports as a
protobuf-preserving structure with typed wrappers for the stable envelope and
the recurring string/status submessages. Represent the push/container form as a
separate optional parser for payloads whose first two bytes are an inner BAP id.

## Current Binary Evidence

Current 1.24 ELF evidence from Ghidra MCP and local disassembly of
`.d1/ps3-capture/EBOOT.1.24.elf`:

| Address | Evidence |
| --- | --- |
| `0x0047c148` | Ghidra decompiles `_opd_FUN_0047c148` as `return 0xab;`, confirming a current v1.24 BAP id getter for `0xab`. |
| `0x005b376c` | Current v1.24 push/container handler body. Ghidra labels the entry as `.opd.FUN_005b376c`; the decompiler stops at the prologue helper, but the instruction stream matches the older decompiled `HandleBapPushInsertSimEvent` shape. |
| `0x005b3790` | `lhz r26,0(r27)`: reads the first two bytes at the payload pointer as the inner id. |
| `0x005b3798` | Calls `0x005b3b18` with that inner id; this matches the older handler-id lookup role. |
| `0x005b37a4` | Calls `0x004769e4` with that inner id; this matches the older `GetBapCodecById` role. |
| `0x005b3814` to `0x005b3838` | If the inner codec state asks for status parsing, the handler calls a vtable method with the original payload pointer and accepts status `0x00c8`. |
| `0x005b3880` | Allocates the scratch buffer named by string `0x01319b5c`, `c_investment_bap_message_push_handler scratch buffer`. |
| `0x005b390c` | Allocates the handle-message scratch buffer named by string `0x01319b94`, `c_investment_bap_message_push_handler::handle_message`. |
| `0x005b397c` to `0x005b398c` | Copies `0x84` bytes from the original payload pointer into the queued event body. |
| `0x005b3990` to `0x005b39a0` | Stores the dynamic payload length from `param_3[0]` at event offset `0x8c` and copies `param_3[1]` bytes into event offset `0x90`. |
| `0x005b39a8` | Calls `0x0092878c`, the current analog of the older simulation-queue insert call. |
| `0x01304a2c` | Current v1.24 string table contains `NO CONNECTION`; the June 8/9 `0xab` captures below serialize this exact string. |

Older structural analog: the old `EBOOT.elf` Ghidra function
`HandleBapPushInsertSimEvent` at `0x0051bdf4` is decompiled and named in the
project. It reads `*(undefined2 *)param_2`, resolves the inner handler with
`FUN_0051c174`, resolves the inner codec with `GetBapCodecById`, optionally
decodes through the codec vtable, copies `0x84` bytes from the original payload,
stores the dynamic payload length/pointer pair, and inserts the event through
`FUN_00824d18`. The current v1.24 instruction stream at `0x005b376c` matches
that layout with shifted helper addresses.

## Capture Coverage

The required June 8/9 captures contain seven `0xab` frames. All seven are
encrypted `client_to_server` frames; neither file contains a server-to-client
outer `0xab`.

| Capture | Line | Context | Payload len | Frame order | Payload head | Payload tail |
| --- | ---: | ---: | ---: | ---: | --- | --- |
| `captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl` | `29` | `13` | `652` | `180` | `08021002228505080612800550ade09ed1065800ca0130` | `0c80fee14180fdfb0180e0bf02a2060a08001000180120002800` |
| same | `107` | `44` | `2402` | `505` | `0802100222db12080612d612429807080110bde09ed106` | `4801120a0d00008642150000000092060e0a0c80fee14180fdfb0180e0bf02` |
| same | `129` | `52` | `532` | `562` | `08021002228d04080612880450ffe09ed106580eba0130` | `4801120a0d00000000150000000092060e0a0c80fee14180fdfb0180e0bf02` |
| `captures/ps3/traffic/20260609-154432/decrypted/decrypted_bap.jsonl` | `30` | `13` | `655` | `187` | `080210022288050806128305509cafa2d1065800ca0130` | `0c80dedf3d80daf60180e0bf02a2060a08001000180120002800` |
| same | `122` | `48` | `2916` | `2839` | `0802100222dd16080612d81642ac09080110abafa2d106` | `4801120a0d00008442150000000092060e0a0c809381478083fc0180e0bf02` |
| same | `263` | `104` | `2795` | `18391` | `0802100222e415080612df15429308080110e4afa2d106` | `4801120a0d00008642150000000092060e0a0c80938147808bfc0180e0bf02` |
| same | `313` | `126` | `532` | `18489` | `08021002228d04080612880450feb0a2d106580eba0130` | `4801120a0d00000000150000000092060e0a0c80938147808bfc0180e0bf02` |

String evidence in those payloads:

| Capture line/context | Account/session strings | Endpoint/status strings |
| --- | --- | --- |
| June 8 line `29`, ctx `13` | Body field `43.1` contains `Mon_06082026_220755_000001@ps3@User_1@00248D7586D4`; field `43.2` contains `172.97.56.77:7501`. | Body fields `72`, `73`, and `74` are all `NO CONNECTION` at payload offsets `0x1c4`, `0x1d4`, and `0x1e4`. |
| June 8 line `107`, ctx `44` | Includes x64 service string `Mon_06082026_200752_567300@x64@tiger.service@N15C04VM0431`, repeated local PS3 user strings, and field `43.2 = 172.97.56.77:7501`. | Body field `72` is `172.97.56.156:30001`; fields `73` and `74` are `NO CONNECTION`. |
| June 8 line `129`, ctx `52` | Body field `43.1` repeats the local PS3 user string; field `43.2` is `172.97.56.77:7501`. | Body fields `72`, `73`, and `74` are all `NO CONNECTION`. |
| June 9 line `30`, ctx `13` | Body field `43.1` contains `Tue_06092026_143907_000001@ps3@User_1@00248D7586D4`; field `43.2` contains `172.97.56.116:7501`. | Body fields `72`, `73`, and `74` are all `NO CONNECTION`. |
| June 9 line `122`, ctx `48` | Includes party/player strings such as `AngryKestrel1095`, `Hikaru-Ichijyo54`, several `Tue_06092026_...` PS3 identity strings, and field `43.2 = 172.97.56.116:7501`. | Body field `72` is `172.97.56.117:30001`; fields `73` and `74` are `NO CONNECTION`. |
| June 9 line `263`, ctx `104` | Includes `Hikaru-Ichijyo54`, multiple player identity strings, and field `43.2 = 172.97.56.116:7501`. | Body field `72` is `172.97.56.117:30001`; fields `73` and `74` are `NO CONNECTION`. |
| June 9 line `313`, ctx `126` | Body field `43.1` repeats the local PS3 user string; field `43.2` is `172.97.56.116:7501`. | Body fields `72`, `73`, and `74` are all `NO CONNECTION`. |

## Observed Client Report Wire Shape

All seven observed client reports share the same outer protobuf-like wrapper:

```text
payload offset 0x00: field 1, varint = 2
payload offset 0x02: field 2, varint = 2
payload offset 0x04: field 4, length-delimited wrapper

field 4 offset +0x00: field 1, varint = 6
field 4 offset +0x02: field 2, length-delimited status body
```

Examples:

- June 8 ctx `13`: top field `4` length is `645`, wrapper field `2` length is
  `640`, status body starts at payload offset `0x0c`.
- June 8 ctx `44`: top field `4` length is `2395`, wrapper field `2` length is
  `2390`, status body starts at payload offset `0x0c`.
- June 9 ctx `48`: top field `4` length is `2909`, wrapper field `2` length is
  `2904`, status body starts at payload offset `0x0c`.

The status body is itself protobuf-like and sparse. The fields below are the
stable split points from the seven required captures:

| Body field | Wire type | Observed role |
| --- | --- | --- |
| `8` | bytes | Large-report prelude/snapshot block. Present in June 8 ctx `44`, June 9 ctx `48`, and June 9 ctx `104`; absent from compact `532`/`652`/`655` reports. |
| `10` | varint | Timestamp-like report value. It is close to the capture frame time seconds, for example June 8 ctx `13` has `1780985901` near frame timestamp `1780985902.226107`. |
| `11` | varint | Status/report subtype or sequence. Observed values include `0`, `10`, `14`, and `112`. |
| `17` | bytes | Service/player identity submessage in large reports. It contains field `2` as an x64/tiger.service or player string. |
| `19` | bytes | Repeated activity/player detail blocks in large reports; preserve as raw protobuf submessages. |
| `23` | bytes | Endpoint/candidate list block. Compact reports carry one 48-byte block; large June 9 ctx `48` carries two nested 42-byte entries inside a 92-byte field `23`. |
| `25` | bytes | Pair of 22-byte fixed32-heavy submessages. Present in every observed report; compact reports put this before field `43`. |
| `40` | bytes | Local-account summary block in large reports; field `1` is the local identity string. |
| `42` | bytes repeated | Party/roster identity blocks in large June 9 reports; field `1` is a player identity string. |
| `43` | bytes | Local connection/session block. Field `1` is the local identity string, field `2` is the local BAP endpoint string such as `172.97.56.116:7501`, and field `9` is a 15-byte fixed32-heavy vector. |
| `44`, `45`, `52`, `53`, `79`, `81`, `95`, `98`, `100` | bytes | Raw protobuf submessages/tails. Field `95` and `98` appear at the end of all seven reports; field `100` appears in the two ctx `13` reports. |
| `54`, `58`, `59`, `62`, `66`, `75`, `80`, `88`, `89`, `90`, `91` | varint | Scalar status/metric fields. Field presence differs between compact and large reports. |
| `64`, `65` | fixed32 | Compact reports carry `0000803f`, little-endian float `1.0`, at both fields. |
| `70`, `71` | bytes repeated | Metric/status buckets. Many entries are empty; non-empty entries commonly decode as tiny protobuf messages with field `1` and field `2` varints. |
| `72` | bytes | Compact reports use field `72` as `NO CONNECTION`; large reports use field `72` as the activity endpoint string such as `172.97.56.117:30001`. |
| `73`, `74` | bytes | `NO CONNECTION` status strings in every required capture. |

## Go Skeleton

The skeleton below is intentionally protobuf-preserving. It names stable split
points while retaining raw fields whose semantics are not yet proven.

```go
type PushContainerOrStatusAB struct {
    // Outer BAP plaintext id is 0x00ab, big-endian in the common BAP header.
    // Evidence: capture JSONL id=171/id_hex=0xab; id getter at 0x0047c148 returns 0xab.
    Context uint32

    // A parser populates one of these forms.
    ClientStatus *ClientStatusReportAB
    InnerPush    *BAPPushContainerAB

    // Raw payload is preserved because observed client reports do not use the
    // inner-id container prefix, while server/client push handling can.
    RawPayload []byte
}

type ClientStatusReportAB struct {
    // Protobuf field 1 at payload offset 0x00. Observed value 2 in all seven
    // required capture records.
    OuterKind uint64

    // Protobuf field 2 at payload offset 0x02. Observed value 2 in all seven
    // required capture records.
    OuterVariant uint64

    // Protobuf field 4 at payload offset 0x04. Lengths are 645, 2395, 525,
    // 648, 2909, 2788, and 525 across the required records.
    Report ClientStatusWrapperAB
}

type ClientStatusWrapperAB struct {
    // Nested field 1 at field-4 value offset 0x00. Observed value 6.
    ReportKind uint64

    // Nested field 2 at field-4 value offset 0x02. This is the sparse status
    // body and starts at payload offset 0x0c in all seven required captures.
    Body ClientStatusBodyAB
}

type ClientStatusBodyAB struct {
    // Field 8 bytes. Large-report prelude/snapshot block; absent from compact
    // records. Preserve as raw protobuf because it contains many nested records.
    Prelude []RawPBMessage

    // Field 10 varint. Timestamp-like report scalar.
    ReportTime uint64

    // Field 11 varint. Status/report subtype or sequence.
    ReportCode uint64

    // Fields 12, 14, 20, 21, 26, 27, 30, 31, 38, 39, 41, 54, 58, 59, 62,
    // 66, 75, 80, 88, 89, 90, and 91. Preserve by tag because the sparse
    // scalar set differs across compact and large report families.
    Scalars []RawPBScalar

    // Field 17 bytes. In large reports, subfield 2 carries service/player
    // identity text such as x64 tiger.service strings.
    ServiceIdentities []IdentityRecordAB

    // Field 19 bytes. Large-report activity/player detail blocks.
    ActivityDetails []RawPBMessage

    // Field 23 bytes. Endpoint/candidate submessages.
    CandidateLists []RawPBMessage

    // Field 25 bytes. Pair of 22-byte fixed32-heavy submessages.
    TransformPairs []RawPBMessage

    // Field 40 bytes. Large-report local account summary.
    LocalAccountSummaries []IdentityRecordAB

    // Field 42 bytes, repeated. Large-report party/roster records.
    Roster []IdentityRecordAB

    // Field 43 bytes. Local identity plus local BAP endpoint.
    LocalConnection *ConnectionIdentityAB

    // Fields 44, 45, 52, 53, 79, 81, 95, 98, and 100.
    RawMessages []RawPBMessage

    // Fields 64 and 65 fixed32. Compact reports carry 0x3f800000 encoded
    // little-endian on the wire as 0000803f.
    FixedMetrics []RawPBFixed32

    // Fields 70 and 71 repeated bytes. Empty or tiny field1/field2 metric
    // messages.
    MetricBuckets []MetricBucketAB

    // Field 72. Compact records use this as a NO CONNECTION status string;
    // large records use it as an activity endpoint such as 172.97.56.117:30001.
    Field72Strings []TaggedStringAB

    // Fields 73 and 74. These are NO CONNECTION in every required capture.
    StatusStrings []TaggedStringAB
}

type ConnectionIdentityAB struct {
    // Subfield 1 bytes. Local account/session string, for example
    // Tue_06092026_143907_000001@ps3@User_1@00248D7586D4.
    Identity string

    // Subfield 2 bytes. Local BAP endpoint string, for example
    // 172.97.56.116:7501.
    Endpoint string

    // Subfields 3 through 8, 10, and 11 are scalar metrics observed in
    // field 43. Preserve their protobuf tags and varint values.
    Scalars []RawPBScalar

    // Subfield 9 bytes. Observed 15-byte fixed32-heavy vector:
    // 0d <fixed32> 15 <fixed32> 1d <fixed32>.
    Vector RawPBMessage
}

type IdentityRecordAB struct {
    // Subfield 1 or 2, depending on parent body field. Captures identify this
    // as account/player/service text by printable ASCII and repeated identity
    // formats.
    Identity string

    // Remaining protobuf fields are kept by tag.
    Raw []RawPBField
}

type MetricBucketAB struct {
    Tag uint32 // body field 70 or 71.
    Raw []byte
    Parsed []RawPBField // when Raw decodes as a tiny protobuf message.
}

type TaggedStringAB struct {
    Tag   uint32 // body field number, usually 72, 73, or 74.
    Value string
}

type BAPPushContainerAB struct {
    // Payload offset 0x00. Current handler at 0x005b3790 reads lhz r26,0(r27).
    InnerBAPID uint16

    // Payload offset 0x02. Passed to the inner codec/handler path. The current
    // handler resolves handler/codec at 0x005b3798 and 0x005b37a4.
    InnerPayload []byte

    // Original payload bytes. Current handler copies 0x84 bytes from the
    // original payload at 0x005b397c-0x005b398c before queuing the event.
    OriginalHead [0x84]byte

    // Dynamic payload copied from param_3[1] with length param_3[0] at
    // 0x005b3990-0x005b39a0.
    DynamicPayload []byte
}

type RawPBField struct {
    Number uint32
    WireType uint8
    Raw []byte
}

type RawPBMessage struct {
    Number uint32
    Bytes []byte
}

type RawPBScalar struct {
    Number uint32
    Value uint64
}

type RawPBFixed32 struct {
    Number uint32
    Bits uint32
}
```

A compact report initializer can be expressed as a builder that emits the same
protobuf tags while accepting variable identity, endpoint, metric, and status
values:

```go
func NewCompactNoConnectionAB(identity, localEndpoint string, reportTime uint64, reportCode uint64) ClientStatusReportAB {
    return ClientStatusReportAB{
        OuterKind:    2,
        OuterVariant: 2,
        Report: ClientStatusWrapperAB{
            ReportKind: 6,
            Body: ClientStatusBodyAB{
                ReportTime: reportTime,
                ReportCode: reportCode,
                LocalConnection: &ConnectionIdentityAB{
                    Identity: identity,
                    Endpoint: localEndpoint,
                },
                Field72Strings: []TaggedStringAB{{Tag: 72, Value: "NO CONNECTION"}},
                StatusStrings: []TaggedStringAB{
                    {Tag: 73, Value: "NO CONNECTION"},
                    {Tag: 74, Value: "NO CONNECTION"},
                },
            },
        },
    }
}
```

The initializer sets observed defaults from the compact June 8/9 reports. The
field values are not protocol constants: captures are limited and similar, and
the large-report family proves that field presence and field `72` semantics vary
with branch state.

## Current Replay Behavior

`internal/bap/server.go` has no direct synthetic response case for `0xab`.
After decryption and logging, replay is consulted first. If replay does not
produce frames, the generic status switch only handles `0x06`, `0x0c`, `0x0e`,
`0x79`, `0xfa`, and `0x12e`; default returns without a response
(`internal/bap/server.go:628-685`).

Replay treats `0xab` as a status-report branch marker:

- `framesForClientTimeline` falls back to `statusReportMatchIndex` when normal
  matching fails for client id `0xab` (`internal/bap/replay.go:5455-5457`).
- `statusReportMatchIndex` searches post-activity and post-launch-promoted
  positions for a matching captured `0xab` (`internal/bap/replay.go:5791-5818`).
- Pending forced exchanges may yield to a current `0xab` timeline match
  (`internal/bap/replay.go:6615-6639`).
- `statusReportPromotesSkippedServerFrames` allows a post-activity `0xab` to
  promote skipped captured server frames when status promotion is enabled
  (`internal/bap/replay.go:7379-7385`).
- The client-search stop rule documents `0xab` as an opportunistic
  protobuf-like status report and prevents it from jumping over pending launch
  bootstrap packets such as `0x17`, `0x2a`, `0x0c`, and `0x10`
  (`internal/bap/replay.go:7409-7418`).

Progress logs connect these status reports to branch failures rather than a
missing direct reply. Examples:

- `progress_logs/2026-05-30-tower-load.md:3131-3142` records final client
  `0xab` reports with repeated `NO CONNECTION` after stale activity-state
  endpoint bytes leaked into local no-peer replay.
- `progress_logs/2026-05-30-tower-load.md:3188-3192` records later `0xab`
  reports referencing local endpoints, supporting a no-usable-connection state.
- `progress_logs/2026-05-30-tower-load.md:3390-3407` records a main `0xab`
  after the activity socket closed, containing `NO CONNECTION` and the local
  endpoint address.
- `progress_logs/2026-05-30-tower-load.md:3558-3563` records client `0xab`
  context `32` about 130 ms after a coordinated main tail, with plaintext
  `NO CONNECTION`.
- `progress_logs/2026-05-30-tower-load.md:3596-3607` records `0xab`
  `NO CONNECTION` after generated completion and after a tail-frame-limited
  run, tying the report to branch/state alignment.

## Parser Selection

A parser should classify the payload conservatively:

1. Try the observed client-report protobuf wrapper first. All required retail
   reports parse as fields `1`, `2`, and `4`, with field `4.1 = 6` and
   field `4.2` consuming the rest of the payload.
2. If that wrapper is not present and the payload length is at least two bytes,
   parse `payload[0:2]` as `InnerBAPID` and preserve `payload[2:]` as
   `InnerPayload` for the push/container form.
3. Preserve raw bytes in both forms. The current binary proves the inner-id
   container path exists, while current captures prove that retail client
   `0xab` status reports are protobuf-like and do not begin with a meaningful
   inner BAP id.
