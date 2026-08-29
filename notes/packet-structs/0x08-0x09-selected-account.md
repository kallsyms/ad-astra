# BAP `0x08/0x09` Selected-Account

This note covers only the outer selected-account pair:

- `0x08` client to server: selected-account request.
- `0x09` server to client: selected-account row/update response.

The payload envelope is now structural evidence, not just replay convention. Body
semantics are still represented as named fields only where current Ghidra, Go
code, or captures split the bytes.

## Evidence

- Current Go parser/logging: `internal/bap/replay.go:8043-8065` parses `0x08`,
  `internal/bap/replay.go:8068-8089` parses `0x09`,
  `internal/bap/replay.go:7829-7887` validates body ranges, and
  `internal/bap/server.go:594-622` extracts encrypted BAP id/context/payload and
  logs selected-account fields.
- Current server usage: `internal/bap/server.go:59-106` exposes
  selected-account replay knobs, `internal/bap/server.go:628-635` routes
  encrypted replay responses, `internal/bap/replay.go:8834-8879` maps request
  `0x08` to response `0x09` without live context rewrite, and
  `internal/bap/replay.go:9007-9150` sends replayed encrypted frames after
  selected-account rewrites.
- Current synthetic/probe usage: `internal/bap/server.go:2768-2821` can push
  direct `0x09` payloads, and `internal/bap/server.go:4619-4630` builds the
  minimal `0x11`-byte response envelope.
- Current tests: `internal/bap/server_test.go:6146-6160` asserts the minimal
  response envelope; `internal/bap/replay_test.go:3721-4036` asserts token,
  request-span, status-word, and selector-preservation behavior; and
  `internal/bap/replay_test.go:4085-4116` asserts that selected-account response
  bursts may be released by the last request in a batch.
- Captures read for this note:
  `captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl` and
  `captures/ps3/traffic/20260609-154432/decrypted/decrypted_bap.jsonl`.
  Example offsets: June 8 line 137 is a `0x08` kind `0x03` request with
  `body_len=0xee`; line 155 is a `0x08` kind `0x30` request with
  `body_len=4`; line 156 is a `0x09` row kind `0x12` with `body_len=0x3e`.
  June 9 line 328 is a `0x08` kind `0x16` request with `body_len=0x28`.
- Aggregate capture scan: 21 decrypted BAP JSONLs under
  `captures/ps3/traffic/*/decrypted*/decrypted_bap*.jsonl`.
- Current Ghidra MCP program `/EBOOT.1.24.elf`:
  `0x005b3ca0` is the selected-account response variant gate, `0x00272ca4`
  walks the 17-entry response-kind dispatch table at `0x018980e0`, and the
  selected-account kind-name pointer table starts at `0x01898168`.

Ghidra does not currently define a function at `0x0048e93c`. The current packet
map records static-disassembly corroboration for the response offsets at
`notes/bap-packet-map.md:179-185`; this note uses that as corroboration only,
not as a decompiler-backed function citation.

## Current Server State

The server treats `0x08` as the selected-account request and `0x09` as its
response name (`internal/bap/server.go:4408-4418`). There is no generic encrypted
status fallback for `0x08` in the normal status switch
(`internal/bap/server.go:670-686`); replay or direct push generation supplies
`0x09`.

Replay matching is specialized for `0x08`. `capturedClientPayloadsMatch` routes
to `capturedSelectedAccountPayloadsMatch` (`internal/bap/replay.go:7480-7486`).
That matcher compares kind first, treats `0x06`, `0x0e`, `0x11`, `0x13`,
`0x24`, `0x25`, and `0x30` as content-keyed shapes
(`internal/bap/replay.go:7491-7531`), keeps setup `0x03` trailer-stable
(`internal/bap/replay.go:7570-7588`), normalizes selected spans in `0x25`
(`internal/bap/replay.go:7590-7638`), and keeps terminal `0x0e` tail fields
strict (`internal/bap/replay.go:7799-7817`).

Replayed `0x09` payloads are rewritten in place, not regenerated from full
semantics. Token rewrite updates response envelope bytes `[1:9]` and matching
token material inside the body (`internal/bap/replay.go:9404-9452`). Request-span
rewrite mirrors selected setup fields into response bodies
(`internal/bap/replay.go:9454-9496`, `internal/bap/replay.go:9898-9960`).
Kind `0x30` status rewrite can replace the first four bytes of a kind `0x05`
response body from the captured/live request body word
(`internal/bap/replay.go:9498-9539`).

## Envelope Layouts

All multibyte scalar fields below are big-endian. The request kind is parsed as a
`u32`; the current helper `capturedSelectedAccountRequestKind` returns
`payload[12]` because all observed tracked captures use zero high bytes
(`internal/bap/replay.go:8133-8138`).

### Request `0x08`

| Offset | Size | Field | Type | Basis |
| ---: | ---: | --- | --- | --- |
| `0x00` | `8` | `ServiceToken` | `[8]byte` | Go logs `payload[:8]` as `selected_account_token` (`internal/bap/replay.go:8057-8059`), stores first captured `0x08` token from `payload[:8]` (`internal/bap/replay.go:8568-8578`), and rewrites replay responses from captured/live service-token pairs (`internal/bap/replay.go:9393-9452`). |
| `0x08` | `1` | `Variant` | `uint8` | Go logs `payload[8]` (`internal/bap/replay.go:8057-8060`); all observed captures in the scanned corpus use `1`, but it is modeled as a field. |
| `0x09` | `4` | `Kind` | `SelectedAccountKind` / `uint32` | Go logs `binary.BigEndian.Uint32(payload[9:13])` (`internal/bap/replay.go:8057-8061`); the string table at Ghidra `0x01898168` names the same numeric kind space. |
| `0x0d` | `4` | `BodyLen` | `uint32` | Go reads `binary.BigEndian.Uint32(payload[13:17])` for request body validation and logging (`internal/bap/replay.go:7829-7851`, `internal/bap/replay.go:8047-8064`). |
| `0x11` | `BodyLen` | `Body` | `[]byte` | Go logs body head/tail from `payload[17:17+BodyLen]` (`internal/bap/replay.go:8051-8064`); capture examples match `payload_len == 17 + BodyLen + 4`. |
| `0x11+BodyLen` | `4` observed | `Trailer` | `[4]byte` | Go logging separates bytes after the declared body as `selected_account_trailer` (`internal/bap/replay.go:8051-8064`); all valid scanned `0x08` captures have a 4-byte trailer. The helper named `capturedSelectedAccountRequestBody` includes this trailer in its returned slice (`internal/bap/replay.go:7829-7840`), so builders should keep it explicit. |

### Response `0x09`

| Offset | Size | Field | Type | Basis |
| ---: | ---: | --- | --- | --- |
| `0x00` | `1` | `Variant` | `uint8` | Ghidra `0x005b3ca0` checks `*payload == 1` before calling the selected-account parser delegate; Go response parsers also require `payload[0] == 1` (`internal/bap/replay.go:7853-7887`). Keep as a field with default value `1`. |
| `0x01` | `8` | `ServiceToken` | `[8]byte` | Go logs `payload[1:9]` and rewrites it (`internal/bap/replay.go:8068-8088`, `internal/bap/replay.go:9404-9414`); token rewrite tests assert this offset (`internal/bap/replay_test.go:3721-3759`). |
| `0x09` | `4` | `RowKind` | `SelectedAccountResponseKind` / `uint32` | Go logs `binary.BigEndian.Uint32(payload[9:13])` (`internal/bap/replay.go:8068-8088`); Ghidra `0x00272ca4` compares this kind against table `0x018980e0` and dispatches to a row handler. |
| `0x0d` | `4` | `BodyLen` | `uint32` | Go reads `binary.BigEndian.Uint32(payload[13:17])` before slicing the body (`internal/bap/replay.go:7860-7887`, `internal/bap/replay.go:8068-8088`). |
| `0x11` | `BodyLen` | `Body` | `[]byte` | Go slices `payload[17:17+BodyLen]` (`internal/bap/replay.go:7860-7887`); Ghidra `0x00272ca4` passes body pointer/length parameters into the handler selected from `0x018980e0`. No response trailer is modeled by current code or captures. |

## Go Skeleton

These types are intentionally structural. They preserve body bytes until a
specific row/request body has enough field evidence.

```go
package bap

import "encoding/binary"

type SelectedAccountKind uint32

const DefaultSelectedAccountVariant uint8 = 1

const (
	SAEntitySlotsAllocated                         SelectedAccountKind = 0x00
	SAGlobalActivityState                          SelectedAccountKind = 0x01
	SAWorldGlobalsState                            SelectedAccountKind = 0x02
	SAJoinRequest                                  SelectedAccountKind = 0x03
	SAJoinResult                                   SelectedAccountKind = 0x04
	SASensorAuthUpdate                             SelectedAccountKind = 0x05
	SASensorSenseUpdate                            SelectedAccountKind = 0x06
	SASensorMessage                                SelectedAccountKind = 0x07
	SARequestActivityHost                          SelectedAccountKind = 0x08
	SAStartActivityHost                            SelectedAccountKind = 0x09
	SAStartActivityHostResponse                    SelectedAccountKind = 0x0a
	SAReplicateMembership                          SelectedAccountKind = 0x0b
	SARequestPeerReservation                       SelectedAccountKind = 0x0c
	SAReleasePeerReservation                       SelectedAccountKind = 0x0d
	SAPeerLeaveRequest                             SelectedAccountKind = 0x0e
	SAActivityClientKeepaliveRequest               SelectedAccountKind = 0x0f
	SAActivityClientKeepaliveResponse              SelectedAccountKind = 0x10
	SAActivityClientRequestStateRefresh            SelectedAccountKind = 0x11
	SAIncident                                     SelectedAccountKind = 0x12
	SAAllocateEntityIndices                        SelectedAccountKind = 0x13
	SAFreeEntityIndices                            SelectedAccountKind = 0x14
	SAClientAuthoritativeDataUpdate                SelectedAccountKind = 0x15
	SAClientIdentityUpdate                         SelectedAccountKind = 0x16
	SAClaimAuthorityOverAbandonedEntitySlots       SelectedAccountKind = 0x17
	SAPurgeAbandonedEntitySlots                    SelectedAccountKind = 0x18
	SAAbandonEntitySlots                           SelectedAccountKind = 0x19
	SARequestPurgeEntitySlots                      SelectedAccountKind = 0x1a
	SAResetEntitySlotAuthorityMask                 SelectedAccountKind = 0x1b
	SAResetEntitySlotAuthorityMaskAcknowledgement  SelectedAccountKind = 0x1c
	SAQueryEntitySlotAuthorityMask                 SelectedAccountKind = 0x1d
	SAQueryEntitySlotAuthorityMaskPerBubbleResult  SelectedAccountKind = 0x1e
	SAQueryEntitySlotAuthorityMaskResult           SelectedAccountKind = 0x1f
	SAAbdicateAuthority                            SelectedAccountKind = 0x20
	SAProcessDebugCommand                          SelectedAccountKind = 0x21
	SADebugRequestMigration                         SelectedAccountKind = 0x22
	SAConnectivityFailure                          SelectedAccountKind = 0x23
	SAMembershipAcknowledgement                    SelectedAccountKind = 0x24
	SASendClientHeartbeat                          SelectedAccountKind = 0x25
	SAScriptState                                  SelectedAccountKind = 0x26
	SAScriptEvent                                  SelectedAccountKind = 0x27
	SARequestScriptUpdates                         SelectedAccountKind = 0x28
	SABugClaw                                      SelectedAccountKind = 0x29
	SAAdvanceReplicationEpoch                      SelectedAccountKind = 0x2a
	SAReservationsFailed                           SelectedAccountKind = 0x2b
	SAReportLagSwitch                              SelectedAccountKind = 0x2c
	SAConnectionQualityReport                      SelectedAccountKind = 0x2d
	SASpeculativeMigration                         SelectedAccountKind = 0x2e
	SAHighWater                                    SelectedAccountKind = 0x2f
	SARefreshInspirations                          SelectedAccountKind = 0x30
)

type SelectedAccountResponseKind = SelectedAccountKind

type SelectedAccountResponseDispatchInfo struct {
	Name        string
	HandlerAddr uint32
	Observed    bool
}

var SelectedAccountResponseDispatch = map[SelectedAccountResponseKind]SelectedAccountResponseDispatchInfo{
	SAEntitySlotsAllocated:                   {Name: "entity_slots_allocated", HandlerAddr: 0x00e2e31c, Observed: true},
	SAGlobalActivityState:                    {Name: "global_activity_state", HandlerAddr: 0x00e2e54c, Observed: true},
	SAWorldGlobalsState:                      {Name: "world_globals_state", HandlerAddr: 0x00e2e6f4, Observed: true},
	SAJoinResult:                             {Name: "join_result", HandlerAddr: 0x00e2e864, Observed: true},
	SASensorAuthUpdate:                       {Name: "sensor_auth_update", HandlerAddr: 0x00276300, Observed: true},
	SASensorMessage:                          {Name: "sensor_message", HandlerAddr: 0x00271360, Observed: false},
	SAStartActivityHostResponse:              {Name: "start_activity_host_response", HandlerAddr: 0x00e2e9ac, Observed: false},
	SAReplicateMembership:                    {Name: "replicate_membership", HandlerAddr: 0x00271618, Observed: true},
	SAIncident:                               {Name: "incident", HandlerAddr: 0x00e2e9ec, Observed: true},
	SAClaimAuthorityOverAbandonedEntitySlots: {Name: "claim_authority_over_abandoned_entity_slots", HandlerAddr: 0x00e2eb90, Observed: true},
	SAPurgeAbandonedEntitySlots:              {Name: "purge_abandoned_entity_slots", HandlerAddr: 0x00e2eda0, Observed: true},
	SAResetEntitySlotAuthorityMask:           {Name: "reset_entity_slot_authority_mask", HandlerAddr: 0x00e2efa8, Observed: true},
	SAQueryEntitySlotAuthorityMask:           {Name: "query_entity_slot_authority_mask", HandlerAddr: 0x00e2f0ec, Observed: true},
	SAScriptState:                            {Name: "script_state", HandlerAddr: 0x00276390, Observed: false},
	SAScriptEvent:                            {Name: "script_event", HandlerAddr: 0x00e2f230, Observed: false},
	SAAdvanceReplicationEpoch:                {Name: "advance_replication_epoch", HandlerAddr: 0x00e2f390, Observed: true},
	SAReservationsFailed:                     {Name: "reservations_failed", HandlerAddr: 0x00e2f52c, Observed: false},
}

type SelectedAccountRequest struct {
	ServiceToken [8]byte
	Variant      uint8
	Kind         SelectedAccountKind
	Body         []byte
	Trailer      [4]byte
}

func NewSelectedAccountRequest(token [8]byte, kind SelectedAccountKind, body []byte, trailer [4]byte) SelectedAccountRequest {
	return SelectedAccountRequest{
		ServiceToken: token,
		Variant:      DefaultSelectedAccountVariant,
		Kind:         kind,
		Body:         append([]byte(nil), body...),
		Trailer:      trailer,
	}
}

func (r SelectedAccountRequest) Marshal() []byte {
	out := make([]byte, 17+len(r.Body)+4)
	copy(out[0:8], r.ServiceToken[:])
	out[8] = r.Variant
	binary.BigEndian.PutUint32(out[9:13], uint32(r.Kind))
	binary.BigEndian.PutUint32(out[13:17], uint32(len(r.Body)))
	copy(out[17:], r.Body)
	copy(out[17+len(r.Body):], r.Trailer[:])
	return out
}

type SelectedAccountResponse struct {
	Variant      uint8
	ServiceToken [8]byte
	RowKind      SelectedAccountResponseKind
	Body         []byte
}

func NewSelectedAccountResponse(token [8]byte, kind SelectedAccountResponseKind, body []byte) SelectedAccountResponse {
	return SelectedAccountResponse{
		Variant:      DefaultSelectedAccountVariant,
		ServiceToken: token,
		RowKind:      kind,
		Body:         append([]byte(nil), body...),
	}
}

func (r SelectedAccountResponse) Marshal() []byte {
	out := make([]byte, 17+len(r.Body))
	out[0] = r.Variant
	copy(out[1:9], r.ServiceToken[:])
	binary.BigEndian.PutUint32(out[9:13], uint32(r.RowKind))
	binary.BigEndian.PutUint32(out[13:17], uint32(len(r.Body)))
	copy(out[17:], r.Body)
	return out
}

type SelectedAccountOpaqueBody []byte

type SelectedAccountSetup03 struct {
	OpaquePrefix         []byte
	UnkBody04           [4]byte
	UnkBody0B           [5]byte
	AccountIdentityAt10 [8]byte
	UnkBody18           [8]byte
	UnkBody30           [8]byte
	UnkBodyD1           [9]byte
	UnkBodyE0           [8]byte
	OpaqueBody          []byte
}

type SelectedAccountTerminal0E struct {
	Unk00    uint32
	Unk04    uint32
	Unk08    uint32
	Selector uint32
	TailKey   [8]byte
}

type SelectedAccountStatus05Body struct {
	SelectorOrStatus uint32
	OpaqueTail       []byte
}
```

Field basis for these body structs:

- `SelectedAccountSetup03` uses only spans that current replay code names or
  mirrors: body `+0x04`, `+0x0b`, `+0x18`, `+0x30`, and `+0xd1` are live mirror
  spans (`internal/bap/replay.go:9926-9936`); body `+0x10` is an account identity
  extraction span (`internal/bap/replay.go:8476-8489`) and an optional zero/live
  identity rewrite span (`internal/bap/replay.go:9937-9949`); body `+0x18`,
  `+0x30`, and `+0xd1` also feed derived `0x05`/`0x0b` response rewrites
  (`internal/bap/replay.go:9696-9758`). The aggregate scan observed kind `0x03`
  only as `body_len=238`, `payload_len=259`, `trailer=00000000`.
  Venus launch comparison corrects one earlier interpretation: setup field
  `E0[2:8]` is the console MAC address, not a peer/session identity. Hardware
  contains its physical console MAC there while RPCS3 reports zeros. Preserve
  the live field when projecting a captured join; copying the hardware value
  would make the response describe a foreign console.
- `SelectedAccountTerminal0E` reflects the 20-byte body family listed in
  `notes/bap-packet-map.md:59-82` and in the aggregate scan. Current replay
  keeps terminal bytes strict beyond the service token
  (`internal/bap/replay.go:7799-7817`), so these five big-endian slots should be
  represented rather than collapsed into a magic byte string.
- `SelectedAccountStatus05Body.SelectorOrStatus` is the first body word that
  current server code may rewrite for `0x30` status handling
  (`internal/bap/replay.go:9498-9539`) and that tests assert must not be broadly
  overwritten by request-span token rewrite (`internal/bap/replay_test.go:3920-3967`).

## Kind Names

Ghidra `0x01898168` is a pointer table indexed by selected-account kind. The
string run around Ghidra `0x012e4424` contains the contiguous names; `incident`
is referenced separately at Ghidra `0x012dc1f8`. Local string offsets in
`.d1/ps3-capture/EBOOT.1.24.elf` corroborate the run, for example raw offsets
`0x12d4424` (`entity_slots_allocated`), `0x12d443c`
(`global_activity_state`), `0x12d448c` (`sensor_auth_update`),
`0x12d451c` (`replicate_membership`), and `0x12d4974`
(`refresh_inspirations`).

The client-side outbound incident path is also statically located. EBOOT
`0x0027492c` builds the selected-account incident request and reaches the
kind-`0x12` send at `0x00274a00`. This is the sender for client-to-server
incidents; it is distinct from the row-kind-`0x12` response handler listed
below.

| Kind | Name |
| ---: | --- |
| `0x00` | `entity_slots_allocated` |
| `0x01` | `global_activity_state` |
| `0x02` | `world_globals_state` |
| `0x03` | `join_request` |
| `0x04` | `join_result` |
| `0x05` | `sensor_auth_update` |
| `0x06` | `sensor_sense_update` |
| `0x07` | `sensor_message` |
| `0x08` | `request_activity_host` |
| `0x09` | `start_activity_host` |
| `0x0a` | `start_activity_host_response` |
| `0x0b` | `replicate_membership` |
| `0x0c` | `request_peer_reservation` |
| `0x0d` | `release_peer_reservation` |
| `0x0e` | `peer_leave_request` |
| `0x0f` | `activity_client_keepalive_request` |
| `0x10` | `activity_client_keepalive_response` |
| `0x11` | `activity_client_request_state_refresh` |
| `0x12` | `incident` |
| `0x13` | `allocate_entity_indices` |
| `0x14` | `free_entity_indices` |
| `0x15` | `client_authoritative_data_update` |
| `0x16` | `client_identity_update` |
| `0x17` | `claim_authority_over_abandoned_entity_slots` |
| `0x18` | `purge_abandoned_entity_slots` |
| `0x19` | `abandon_entity_slots` |
| `0x1a` | `request_purge_entity_slots` |
| `0x1b` | `reset_entity_slot_authority_mask` |
| `0x1c` | `reset_entity_slot_authority_mask_acknowledgement` |
| `0x1d` | `query_entity_slot_authority_mask` |
| `0x1e` | `query_entity_slot_authority_mask_per_bubble_response` |
| `0x1f` | `query_entity_slot_authority_mask_response` |
| `0x20` | `abdicate_authority` |
| `0x21` | `process_debug_command` |
| `0x22` | `debug_request_migration` |
| `0x23` | `connectivity_failure` |
| `0x24` | `membership_acknowledgement` |
| `0x25` | `send_client_heartbeat` |
| `0x26` | `script_state` |
| `0x27` | `script_event` |
| `0x28` | `request_script_updates` |
| `0x29` | `bug_claw` |
| `0x2a` | `advance_replication_epoch` |
| `0x2b` | `reservations_failed` |
| `0x2c` | `report_lag_switch` |
| `0x2d` | `connection_quality_report` |
| `0x2e` | `speculative_migration` |
| `0x2f` | `high_water` |
| `0x30` | `refresh_inspirations` |

## Response Dispatch Table

Ghidra `0x00272ca4` iterates 17 entries starting at `0x018980e0`. Each entry is
`u32 row_kind` plus a function pointer/OPD. On a match it calls the handler with
the selected-account object adjusted by `-4` plus the body pointer and body
length. Decompilation of the `0x00e2...` handlers shows the repeated typed-row
shape: initialize/clear a descriptor-backed temporary object, call
`FUN_002766b8(descriptor, body, body_len, temp)`, then apply the decoded row to
selected-account/account state.

| Row kind | String-table name | Handler | Capture status | Handler evidence |
| ---: | --- | --- | --- | --- |
| `0x00` | `entity_slots_allocated` | `0x00e2e31c` | Observed | Ghidra decompile decodes with descriptor `PTR_DAT_018dede4`, then ORs exactly `0x180` words into account state. The `0x600`-byte result is structurally three `0x200`-byte/4096-bit masks; individual mask roles remain unknown. |
| `0x01` | `global_activity_state` | `0x00e2e54c` | Observed | Ghidra decompile decodes with `PTR_DAT_018dee18`, calls the activity-client bridge at `0x0012f3a8`/vtable slot `+0x1ac`, and sets flag `0x40`. |
| `0x02` | `world_globals_state` | `0x00e2e6f4` | Observed | Ghidra decompile decodes with `PTR_DAT_018dee1c`, calls the adjacent activity-client bridge at `0x0012f3e8`/vtable slot `+0x1b0`, and sets flag `0x80`. |
| `0x04` | `join_result` | `0x00e2e864` | Observed | Ghidra decompile decodes with `PTR_DAT_018dedd8` into a 424-byte object, then `0x00270e4c` correlates the join, persists a host/session snapshot, updates fireteam/current/target-group session telemetry, and calls activity-client slot `+0x1b4`. Every checked 398-byte success body is an exact 234-byte echo of join-request body `[4:238]`, a zero result word, and a 160-byte server-added tail. See below and `notes/client-world-architecture-static-re.md`. |
| `0x05` | `sensor_auth_update` | `0x00276300` | Observed | The selected-account layer forwards the raw body pointer and length through activity-client bridge `0x0012f264`/slot `+0x198`. On bridge failure it sets state flag `0x0200`. Server tests show first body word is branch/status material, not a global token rewrite target. |
| `0x07` | `sensor_message` | `0x00271360` | Dispatch table only | Dispatch table target; not observed as a `0x09` row in the 21-file scan. |
| `0x0a` | `start_activity_host_response` | `0x00e2e9ac` | Dispatch table only | Dispatch table target; not observed as a `0x09` row in the 21-file scan. |
| `0x0b` | `replicate_membership` | `0x00271618` -> `0x00271494` | Observed | `HandleSelectedAccountReplicateMembership` delegates to `DecodeAndApplyReplicatedMembership`. The latter copies the existing `0x5038`-byte membership object, schema-decodes the wire row through the descriptor behind `0x018ded98` into that copy, applies it, calls activity-client bridge `0x0012f474`, and sets readiness `0x0100`. The object contains bounded 20×`0x250` and 40×`0xd8` record arrays; see below. |
| `0x12` | `incident` | `0x00e2e9ec` | Observed | Ghidra decompile initializes via `FUN_0026ff78`, decodes with `PTR_DAT_018dedc4`, and may call `FUN_0012f2e8`. |
| `0x17` | `claim_authority_over_abandoned_entity_slots` | `0x00e2eb90` | Observed | Ghidra decompile decodes with `PTR_DAT_018dedf8` and sets flag `0x0200` unless an object helper handles it. |
| `0x18` | `purge_abandoned_entity_slots` | `0x00e2eda0` | Observed | Ghidra decompile decodes with `PTR_DAT_018dee00` and follows the same abandoned-slot flag path as `0x17`. |
| `0x1b` | `reset_entity_slot_authority_mask` | `0x00e2efa8` | Observed | Ghidra decompile decodes with `PTR_DAT_018dee04` and stores an int at selected-account state index `0x1911`. |
| `0x1d` | `query_entity_slot_authority_mask` | `0x00e2f0ec` | Observed | Ghidra decompile decodes with `PTR_DAT_018dee0c` and stores an int at selected-account state index `0x1912`. |
| `0x26` | `script_state` | `0x00276390` | Dispatch table only | Dispatch table target; current packet map records it as a bounded dynamic list/vector body path (`notes/bap-packet-map.md:189-213`). |
| `0x27` | `script_event` | `0x00e2f230` | Dispatch table only | Ghidra decompile decodes with `PTR_DAT_018dee3c` into a 340-byte-ish temporary object. |
| `0x2a` | `advance_replication_epoch` | `0x00e2f390` | Observed | Ghidra decompile decodes with `PTR_DAT_018dedf0`; one local byte controls immediate state-flag setting versus `FUN_0012f368`. |
| `0x2b` | `reservations_failed` | `0x00e2f52c` | Dispatch table only | Ghidra decompile decodes with `PTR_DAT_018dedf4` and compares decoded 8-byte entries against selected-account state entries. |

### Join request/result correlation and 398-byte result layout

`SendSelectedAccountJoinRequest` at `0x002742dc` is the native request sender.
It serializes with the descriptor behind `PTR_DAT_018dedd4`, sends selected
account request kind `0x03`, and, on successful send, copies exactly `0xfe`
bytes of its native request object into selected-account state at `+0xb38`
before marking the join outstanding. `ApplySelectedAccountJoinResult` at
`0x00270e4c` later compares the decoded result to that stored request state.

Capture comparison supplies a wire split that is stronger than the current
fixture rewrite offsets. For the Tower join in `20260608-231701` and all six
join pairs in `20260728-122404`:

```text
request body length = 238
result body length  = 398

result[0:234]   == request[4:238]  // byte-exact in every checked pair
result[234:238] == 00 00 00 00     // success/result word
result[238:398]  = server-added 160-byte tail
```

A conservative wire structure is therefore:

```go
type JoinResult398 struct {
    EchoedRequestWithoutLeadingWord [234]byte
    ResultCode                      uint32
    HostSessionTail                 [160]byte
}
```

`HostSessionTail` is a role name, not a completed inner layout. The static
consumer proves that the decoded result installs fireteam, current-group, and
target-group connection/session state, but does not yet map every byte in the
160-byte wire tail. This split also explains why rewriting a handful of setup
spans can make a foreign fixture pass correlation while still importing an
incoherent session snapshot.

Captured response body-length families from the 21-file scan:

| Row kind | Count | Common `body_len/payload_len` families |
| ---: | ---: | --- |
| `0x00` | `42` | `1536/1553` |
| `0x01` | `252` | `302/319`, `383/400`, `367/384` |
| `0x02` | `252` | `5/22` |
| `0x04` | `23` | `398/415` |
| `0x05` | `1120` | `45/62`, `44/61`, `40/57`, `22/39`, `63/80`, `43/60`; many additional status/update lengths |
| `0x0b` | `312` | `1691/1708`, `18/35`, `26/43`, `38/55`, `7297/7314`, `1679/1696`; large snapshot/materializer bodies |
| `0x12` | `34` | `62/79`, `31/48`, `87/104` |
| `0x17` | `14` | `1538/1555` |
| `0x18` | `10` | `1538/1555` |
| `0x1b` | `2` | `4/21` |
| `0x1d` | `2` | `4/21` |
| `0x2a` | `17` | `2/19` |

The June 8 no-peer gold capture observes response row kinds `0x00`, `0x01`,
`0x02`, `0x04`, `0x05`, `0x0b`, `0x12`, and `0x17`. The June 9 capture observes
`0x00`, `0x01`, `0x02`, `0x04`, `0x05`, `0x0b`, `0x12`, `0x18`, `0x1b`, `0x1d`,
and `0x2a`.

Current v2 status: selected-account row kinds with large or still-opaque body
schemas stay fixture-backed. `v2/internal/bap/fixtures.go` tracks the guarded
set `0x00`, `0x01`, `0x02`, `0x04`, `0x05`, `0x12`, `0x17`, `0x18`, `0x25`,
`0x26`, and `0x27`; `v2/internal/bap/fixtures_test.go` verifies the active
`tower-solo-gold` fixture rows for the observed subset are loaded from capture.
The only synthetic selected-account fallback in v2 is a six-byte minimal
row-kind `0x05` status, not a large opaque row. Fixture resolution is also
kind-strict: tests reject broad cross-kind fixture consumption, leaving only
same-kind ordinal shifts and content-keyed kind `0x06` family matches.
`v2/internal/bap/packets.go` now also has capture-tested request and response
constructors plus body helpers for fixed 4-byte scalar request bodies such as
`0x30`, the 20-byte `0x0e` peer-leave terminal body, and row-kind `0x05`
status bodies with the first word split as selector/status material. It also
models the fixed 238-byte setup `0x03` request body with named rewrite spans at
`+0x04`, `+0x0b`, `+0x10`, `+0x18`, `+0x30`, `+0xd1`, and `+0xe0`, and the
heterogeneous `0x15` client-authoritative body as selector-plus-tail when at
least four bytes are present. The v2 setup rewrite code now validates and reads
setup fields through that typed parser before applying the existing
capture-backed span replacement. Common small selected-account control bodies
are also typed in v2: one-byte `0x0f` keepalive, eight-byte `0x11` state
refresh, u32 `0x13` and `0x24` bodies, u32-pair `0x23` connectivity reports,
the June 9 40-byte `0x16` client-identity update shape split into a leading
word, selected key, account material, character key, and tail word, and the
large `0x25` heartbeat body with known dynamic counter spans at body offsets
`8:16`, `526:535`, `562:576`, `981:990`, and `1279:1292`. Kind `0x06`
`sensor_sense_update` is now represented by a conservative opaque-preserving
body helper that names only the first word plus body length/prefix/tail access;
the existing narrow content-family fixture matchers route through that helper.
v2 heartbeat fixture dispatch now requires the content-normalized heartbeat body
match plus trailer equality, so the responding heartbeat bursts are no longer
selected by kind/ordinal alone.
v2 BAP JSONL traces now also include selected-account resolution
`state_event` rows with the request kind, ordinal, body length, trailer, fixture
candidates, response row shapes, and final decision (`fixture_burst`,
`minimal_status`, `late_poll_minimal_status`, or `silent`). These rows are
diagnostic only and do not change the wire stream.

### World-loading replay debt inside response bursts

The Venus activity fixtures demonstrate that one request can release a batch
of unrelated typed rows. The core captured sequence includes these body
families:

| Trigger | Response rows (`kind/body_len`) | State domains mixed together |
| --- | --- | --- |
| Join `0x03` | `0x04/398`, `0x05/261`, `0x00/1536`, `0x0b/7297` | Join/session result, sensor authorization, three entity masks, full membership/session snapshot. |
| Heartbeat 1 | `0x01/342`, `0x02/5`, `0x05/339` | Global activity state, world globals, sensor authorization. |
| Heartbeat 2 | `0x05/6736`, `0x01/342`, `0x02/5`, `0x0b/26`, `0x01/342`, `0x02/5`, `0x12/62` | Large sensor epoch/update, repeated global/world state, membership delta, incident. |
| Authoritative update 3 | `0x0b/1694`, `0x01/342`, `0x02/5`, `0x05/6` | Membership snapshot, global/world state, compact sensor status. |
| Later authority/membership triggers | `0x0b/{18,38,74,116,1680}`, commonly followed by `0x01/342`, `0x02/5` | Membership deltas plus repeated global/world snapshots. |

These are capture timelines, not request/response schemas. Request kind and
ordinal are currently acting as proxies for a server-side activity phase. A
semantic implementation needs explicit state for at least join committed,
membership epoch, global/world snapshot revision, sensor epoch, entity
authority, and connection role. Moving one whole burst earlier or later can
accidentally satisfy one subsystem while violating another.

Current static structure bounds for the largest replayed rows are:

| Row | Known decoded/native shape | Still blind on the wire |
| --- | --- | --- |
| `0x00 entity_slots_allocated` | Exactly `0x600` decoded bytes: three contiguous 4096-bit masks. | Which mask is allocation, local authority, abandoned/reserved, or another role. |
| `0x01 global_activity_state` | Exact decoded size `0x658`: `0x68`-byte header/globals region, 50 records at 24-byte stride, and `0x140`-byte tail. | Record fields, revision semantics, initial slice-set/activity globals. |
| `0x02 world_globals_state` | Five wire bytes can materialize a 76-byte decoded object and independently set readiness bit `0x80`. | Compressed/default fields and the exact world/slice-set selectors. |
| `0x04 join_result` | Exact 234-byte request echo, result word, and 160-byte server tail; 424-byte decoded object. | Inner host/session-tail fields and result enum values. |
| `0x05 sensor_auth_update` | Selected-account layer forwards raw body and length to the activity client. | Sensor/bubble/authority epoch schema; lengths range from tiny statuses to multi-kilobyte updates. |
| `0x0b replicate_membership` | Exact decoded size `0x5038`: 8-byte header, 20 records of stride `0x250`, 40 records of stride `0xd8`, and a `0x30`-byte tail. Decoder starts from a copy of persistent state and sets readiness `0x0100`. | Field meanings inside the group-like/member-like records, revision, endpoints, and tombstones. |

In particular, `replicate_membership` should be named and modeled as a typed
membership/session delta family, not as a flat roster blob. Its observed body
lengths vary from 18 bytes to more than 7 KiB because the same row kind carries
small deltas and full snapshots. The static decoder confirms this: it copies
the existing `0x5038`-byte object first, then applies the schema body into the
copy before committing it.

The decoded object boundary is:

```go
type ReplicatedMembershipDecoded struct { // 0x5038
    Header     [8]byte
    GroupLike  [20][0x250]byte
    MemberLike [40][0xd8]byte
    Tail       [0x30]byte
}
```

The role names `GroupLike` and `MemberLike` are conservative interpretations
of the `replicate_membership` row and the 20/40 capacities; inner fields are
not yet named. Static initialization writes sentinel `0x811c9dc5` at group
record offsets `+0xe4`, `+0x184`, and `+0x23c`, zero at `+0xf4/+0x194`, and
zero at member-record offset `+0x4c`. Ghidra now defines these bounded types
as `BapMembershipHeader8`, `BapMembershipGroupRecord`,
`BapMembershipMemberRecord`, and
`BapReplicatedMembershipDecoded20536`.

A load-critical member-record consumer is now identified. After the selected
activity-slot object is resolved, `0x002751d4` returns its membership wrapper
at object `+0xe00`; the decoded `ReplicatedMembershipDecoded` begins at wrapper
`+8`, placing `MemberLike[0]` at wrapper `+0x2e50`. Function `0x00351df0`
iterates all 40 records at stride `0xd8`. It compares the leading record word
to world-controller identities `+0x98` and `+0x138`; matching records are
copied wholesale to controller `+0x3b8` and `+0x490`, respectively. The
secondary copy additionally requires member-record byte
`+0x38 + controller(+0x3b4)` to equal controller byte `+0x1d0`. These are the
first concrete inner-field consumers for the member-like array. Their exact
semantic names remain conservative, but they prove that arbitrary-load
projection must keep kind `0x0b` membership coherent with kind `0x01` global
activity identity.

Strict-valid native Mars Run409 supplies the runtime positive control. Before
the controller's first bit-`0x80` promotion, `0x00351df0` populated secondary
snapshot `+0x490` with leading value `145`; at promotion, controller byte
`+0x1d0` and the dynamically indexed member byte were both `1`. No comparison
input changed in that row. Valid projected target Run399 retained
`+0x490=-1`. This confirms that the member-like record coherence is the branch
input missing from the current kind-`0x01`-only authority projection.

The registered root is now identified statically and at runtime. Kind-`0x0b`
handler `0x00271494` loads provider slot `0x018ded98`; read-only Run410 resolves
that slot to runtime tuple `0x01aab720`. Its first entry is schema handle
`0x808009ed`, descriptor base `0x011897fc`, codec `0x01bdff68`, and context
`0x018e0540`. Handle `0x808009ed` resolves to root `0x0118983c`, whose seven
fields decode to stride `0x5038`. The member path is root field 3 to
`0x80800bd7`, array wrapper `0x808051fe` (capacity 40, child stride `0xd8`),
then child schema `0x80800c6f`. Values in the `0x8080xxxx` range are schema
handles, not guest pointers.

The load-event source is also a typed member of this same root, not an
unmodeled gap after the arrays. Root field 3 begins at decoded offset `+0x2e48`
and uses handle `0x80800bd7`, native stride `0x21e0`. Its field 2 begins at
field-local `+0x21c8`, hence decoded-object offset `+0x5010`, and uses handle
`0x80800bf9`, native stride `0x10`. That leaf occupies 53 wire bits and decodes
as a 3-bit biased state byte at native `+0`, followed through nested handle
`0x80800e0a` by an 8-bit flag at `+4`, a 10-bit biased ordinal at `+8`, and a
32-bit key at `+0xc`. The valid Mars runtime value is
`02000000 01000000 00000091 811c9dc5`; its exact wire bits are
`01100000001001001001010000001000111001001110111000101`.

That bit pattern occurs once in each of three kind-`0x0b` rows actually sent
by valid Run427: body length/bit offset `7297/58189`, `1704/13554`, and
`1680/13381`. All three rows also triggered the existing secondary-membership
key rewrite, but that rewrite did not touch this `root.3.2` ordinal, so the
client retained Mars ordinal `0x91`. The underlying connection-20 hardware
capture has one additional later occurrence in a `1713`-byte body at bit
offset `13642`; Run427 did not reach that row. A narrow server projection can
therefore preserve state `2`, flag `1`, and empty key `0x811c9dc5` while
changing only the biased ordinal from `0x91` to target `0x48` in these exact
typed occurrences.

Valid Run428 localizes materialization to the activity-launch window. The
watched decoded address stayed all-zero through title, orbit, card selection,
and a 90.008-second post-card dwell. After Launch, the constructor/join window
first produced the empty scaffold
`00000000 00000000 ffffffff 811c9dc5`; before the later one-shot adapter copy,
the record became exact Mars
`02000000 01000000 00000091 811c9dc5`. The two passive observation PCs bound
the changes to `0x001d9f34..0x00338f80` and
`0x00338f80..0x003adfe0`; they are checkpoints, not writer addresses. This
timing agrees with the kind-`0x0b` activity rows as the final tuple source.

Direct child-schema decoding confirms the narrow wire-key offsets. In Mars
connection 20's 1704-byte carrier, starting `0x80800c6f` at body bit `0x137`
decodes field 0 as biased `0x80000091` / identity `145`. Its 1680-byte row at
frame order `38005` does the same at body bit `0x8a`. A later connection-24
row at frame order `58335` has a real typed `0x80000048` / identity `72` at
that same `0x8a` position. The later target record is not phase-compatible
wholesale: its nested 20-byte state array begins with `0x1b`, while the Mars
carrier record begins with `0x01` and target Run399's controller expects
`+0x1d0=1`. This supports projecting the key while initially preserving the
Mars member payload.

Run411 proves that this minimal projection reaches the intended consumer in a
raw-only target lifecycle. The rewritten record was copied into controller
`+0x490` with leading identity `72`, its indexed byte matched controller
`+0x1d0=1`, and the client then set bit `0x80`, promoted resolver ordinal
`0x48`, polled, produced, emitted kind `0x20`, and advanced the ordinal to
current. The run's preregistered request-prefix gate failed, so this is not a
strict semantic outcome; it is strong wire-to-consumer evidence pending an
unchanged matched-lifecycle repeat. No additional member payload projection is
currently justified.

The earlier `0x20` “inter-array state” was an arithmetic/layout mistake.
`0x8 + 20*0x250 + 40*0xd8 + 0x30 == 0x5038` exactly. The decoder stack at
`0x0027149c` places the member array immediately after the group array.

The latest local v2 trace passes prove Tower entry and narrow the activity
disconnect. Smoke55 reached an in-world HUD briefly, then the client closed the
primary activity BAP socket and later reported main `0xab` `NO CONNECTION` for
`127.0.0.1:30001`. The cause was not graphics: v2 stayed silent on a late
selected-account world-state neighborhood where gold sends
`0x05/63 + 0x0b/1691`. Smoke55's live branch used `c0a00161124a` as a 57-byte
body with trailer `0000000c`; gold's sibling request at the response-bearing
point is `c0a001e1124a` with the same length/trailer. v2 now has a guarded
`c0a00161124a` sibling matcher for exact observed scalar variants `0x20`,
`0x24`, and `0x28`, and tests verify it maps only to
`tower-solo-gold-selected-account-kind-06-20`.

Smoke56 reran RPCS3 after that guard. The run took a gold-like
`c0a001e1124a` branch, emitted `0x05/63 + 0x0b/1691` at selected-account
request context `57`, then emitted `0x01/302 + 0x02/5` at context `58`. The
primary activity connection stayed open from `07:53:31.655` to
`07:55:19.366` with `201` frames and `145` selected-account events, resolving
the earlier 30-45 second activity close. The remaining instability is later:
activity retry sessions open after `07:55:19`, and main `0xab` context `99`
again contains `127.0.0.1:30001` plus repeated `NO CONNECTION`. Do not use the
new small-body structs as justification for broad keepalive statuses,
cross-kind fixture substitution, or ordinal fallback for content-keyed kind
`0x06` requests; the next fix needs a capture-backed live shape or real branch
model for the post-threshold activity retry path.

Latest v2 Tower hold evidence is `.d1/runlogs/v2-rpcs3-20260613-smoke83/`.
The Tower graphics path is still corrupt, but the network/activity session now
stays alive past the 180s validation target: main BAP conn0 lasted `485.6s`
and primary activity conn1 lasted `287.2s`, with no activity retry sockets and
no `baboon`/world-loss report after launch. The branch that fixed the
30-45s termination is not the gold terminal `0x0e` tail. Instead, after
`late_auth9_burst` and `post_auth_heartbeat_burst`, v2 answers late unmatched
kind `0x06` selected-account polls with the compact row-kind `0x05` status
body length `6`. This mirrors the older `rpcs3-tower-20260611-currentpass`
behavior that kept activity alive for `225s`. Keep the guard narrow:
only unmatched kind `0x06` after Auth9 plus the post-Auth heartbeat; keep late
`0x0f` keepalives, high-water `0x2f`, pending-Auth9, and terminal states
silent. This is a compatibility bridge for the live Tower branch, not evidence
that arbitrary selected-account polls should receive minimal statuses.

## Observed Request Kinds

Aggregate scan over 21 decrypted BAP JSONLs observes exactly these request
kinds:

```text
0x03, 0x06, 0x0d, 0x0e, 0x0f, 0x11, 0x12, 0x13, 0x15, 0x16,
0x19, 0x1a, 0x1c, 0x1e, 0x1f, 0x20, 0x23, 0x24, 0x25, 0x2c,
0x2d, 0x2f, 0x30
```

| Kind | Name | Count | Shape notes and grounded length families |
| ---: | --- | ---: | --- |
| `0x03` | `join_request` | `23` | Only `body_len=238`, `payload_len=259`, `trailer=00000000`. Body has field evidence at `+0x04`, `+0x0b`, `+0x10`, `+0x18`, `+0x30`, `+0xd1`, and `+0xe0` from current rewrite/identity code. |
| `0x06` | `sensor_sense_update` | `2004` | Highly varied content-keyed body. Common families include `16/37` trailers `00000200`, `00000300`, `00000280`, `00000700`, `00000800`, plus `43/64` trailer `00000010`. Tests show same-length bodies with different content must stay distinct, while token-only drift is ignored (`internal/bap/replay_test.go:11116-11160`). Large no-peer variants near `950/951` bytes match after stable prefix checks (`internal/bap/replay_test.go:11162-11186`). |
| `0x0d` | `release_peer_reservation` | `1` | `body_len=16`, `payload_len=37`, trailer `d13c0000`. Opaque 16-byte body. |
| `0x0e` | `peer_leave_request` | `13` | Always `body_len=20`, `payload_len=41`. Observed trailers: `141c102a`, `03cfbb27`, `37cfafb9`. Current replay treats it as terminal and compares all bytes after offset `0x08` strictly except service-token drift. |
| `0x0f` | `activity_client_keepalive_request` | `386` | Always `body_len=1`, `payload_len=22`; common trailers `00000000`, `00000300`, `00002900`, `00019900`, `00002000`, `00000100`. One-byte body is opaque. |
| `0x11` | `activity_client_request_state_refresh` | `67` | Always `body_len=8`, `payload_len=29`; common trailers `80000003`, `7fffffff`, `8000000e`, `8000000d`, `8000000c`. Body should be represented as an opaque 8-byte scalar until semantics are split. |
| `0x12` | `incident` | `239` | Many interaction/state forms. Common families: `53/74` trailer `8e4ee280`, `57/78` trailer `00000000`, `203/224`, `83/104`, `214/235`, and `57/78` trailer `d6cccd00`. Packet-map interaction evidence ties 83- and 57-byte bodies to postmaster/vault interactions (`notes/bap-packet-map.md:215-233`). |
| `0x13` | `allocate_entity_indices` | `19` | Always `body_len=4`, `payload_len=25`, trailer `800000fb`; body is a single big-endian word. |
| `0x15` | `client_authoritative_data_update` | `254` | Heterogeneous. Common families: `22/43` trailer `fffea120`, `2/23` trailer `0000a1a0`, `13/34` trailers `30c40560` and `00c40940`, `2/23` trailer `0000a160`, `171/192` trailer `a8000000`. Current matching treats the first body word as a selector when present and preserves it (`internal/bap/replay.go:7698-7797`, `internal/bap/replay_test.go:3969-4007`). |
| `0x16` | `client_identity_update` | `10` | Always `body_len=40`, `payload_len=61`; observed trailers include `bd6f1427`, `21574b9d`, `fe258bae`, `7cb54540`, `4745d6a1`, `2db4ec49`, `0e422d81`, and `44c4b76c`. June 9 line 328 shows `u32` zero at body `+0x00`, an 8-byte selected-account/resource key at body `+0x04`, account root material, and a character key. Packet-map notes classify this as normal branch state rather than a direct-response failure (`notes/bap-packet-map.md:93-108`). |
| `0x19` | `abandon_entity_slots` | `15` | Always `body_len=1538`, `payload_len=1559`, trailer `00000080`; member of the three-4096-bit-mask authority family with small selector/metadata overhead, whose exact layout remains opaque. |
| `0x1a` | `request_purge_entity_slots` | `12` | Always `body_len=1537`, `payload_len=1558`, trailer `00000000`; member of the three-4096-bit-mask authority family with small selector/metadata overhead, whose exact layout remains opaque. |
| `0x1c` | `reset_entity_slot_authority_mask_acknowledgement` | `2` | `body_len=4`, `payload_len=25`; trailers `80000001` and `80000016`. Body is a single big-endian word. |
| `0x1e` | `query_entity_slot_authority_mask_per_bubble_response` | `4` | Always `body_len=1541`, `payload_len=1562`, trailer `00000000`; three-mask authority-family body plus bubble/query metadata, with exact field boundaries still opaque. |
| `0x1f` | `query_entity_slot_authority_mask_response` | `2` | Always `body_len=1540`, `payload_len=1561`, trailer `00000000`; three-mask authority-family body plus query metadata, with exact field boundaries still opaque. |
| `0x20` | `abdicate_authority` | `22` | Always `body_len=1537`, `payload_len=1558`, trailer `00000000`; three-mask authority-family body plus small metadata, with exact field boundaries still opaque. |
| `0x23` | `connectivity_failure` | `40` | Always `body_len=8`, `payload_len=29`; trailers `94270000`, `022f0000`, `64790000`, `c97e0000`, `36cd0000`, `43a30000`. Body is an 8-byte opaque scalar pair. |
| `0x24` | `membership_acknowledgement` | `201` | Always `body_len=4`, `payload_len=25`; many small numeric trailers including `00000004` through `0000000a` families. Body is a single big-endian word and the final four-byte trailer participates in content-keyed replay matching. Run429 reached live trailer `8` at captured responding trailer `7`; normal replay skipped to a later no-response trailer-`8` exchange. Run430 admitted only exact capture frame `38034` for `7 -> 8` and emitted its `0x01/0x02/0x0b` burst. Capture then had `24(seq8),11,24(seq9),15(body33)` while live split the update as `11,15(body22),24(seq9),15(body12)`. Run431's exact staged adapter consumed only that split form, released the associated five-row burst, and received live sequence 10 144 ms later. This is not evidence for arbitrary trailer normalization. |
| `0x25` | `send_client_heartbeat` | `127` | Usually `body_len=1311`, `payload_len=1332`, trailer `011c9dc5`; additional 1311-byte trailers and larger bodies such as `3285/3306`. Current matcher preserves body word0/word1, ignores selected counter-like spans at body offsets `8:16`, `526:535`, `562:576`, `981:990`, and `1279:1292`, and keeps the trailer in the match (`internal/bap/replay.go:7590-7638`, `internal/bap/replay_test.go:4187-4216`). |
| `0x2c` | `report_lag_switch` | `3` | Always `body_len=33`, `payload_len=54`; trailers `00000c00` and `00001f68`. Body starts with a selector-like word, then opaque bytes. |
| `0x2d` | `connection_quality_report` | `10` | Body families `77/98` trailers `fffffff8`, `00000330`, `00000318`; `45/66` trailers `4ccccd00`, `80000000`, `aaaaab00`; and `93/114` trailer `00000530`. Keep as opaque body with explicit trailer. |
| `0x2f` | `high_water` | `14` | Always `body_len=36`, `payload_len=57`; trailers `004ff000` and `0032e800`. Current replay treats `0x2f` as a continuation boundary in selected-account matching (`notes/bap-packet-map.md:142-149`). |
| `0x30` | `refresh_inspirations` | `23` | Always `body_len=4`, `payload_len=25`, trailer `80000000`. Body is a single big-endian word. Current server can map this request body word onto the first word of a row kind `0x05` response body (`internal/bap/replay.go:9498-9539`). |

Per requested captures:

- June 8 `20260608-231701` request kinds:
  `0x03`, `0x06`, `0x0e`, `0x0f`, `0x11`, `0x12`, `0x13`, `0x15`,
  `0x19`, `0x20`, `0x24`, `0x25`, `0x30`.
- June 9 `20260609-154432` request kinds:
  `0x03`, `0x06`, `0x0e`, `0x0f`, `0x11`, `0x12`, `0x13`, `0x15`,
  `0x16`, `0x1c`, `0x1e`, `0x1f`, `0x23`, `0x24`, `0x25`, `0x2d`,
  `0x2f`, `0x30`.

## Structification Stance

The outer request and response envelopes should be concrete structs now. Request
body builders should be per kind and preserve `Trailer` explicitly. Response
builders should be per row kind and keep the dispatch-table row kind in the
envelope, with row bodies represented as `OpaqueBody` unless a field is grounded
above.

The highest-value concrete body splits currently supported by evidence are:

- `0x00 entity_slots_allocated` response: exactly three contiguous
  `0x200`-byte/4096-bit masks. Keep the three members ordinal/opaque until their
  semantic roles are recovered from the descriptor or a differential trace.
  Downstream client state is now more bounded: it maintains current, previous,
  and newly-active 65-bit activity-bubble masks for indices `0..63` plus the
  domain-wide index `0x40`, then maps 4096-scale entity-slot handles into a
  1024-record replication pool with parent/root relationships and accumulated
  change masks. This is consumption-side evidence, not yet a direct ordering
  for the three wire masks.
- `0x03 join_request`: fixed 238-byte body with named setup spans at body
  offsets `+0x04`, `+0x0b`, `+0x10`, `+0x18`, `+0x30`, `+0xd1`, and `+0xe0`.
- `0x04 join_result`: fixed 398-byte success body split into a 234-byte exact
  echo of join request body `[4:238]`, a `u32` result word, and a 160-byte
  server-added host/session tail.
- `0x06 sensor_sense_update`: opaque-preserving request body with only the
  first word, body length, prefix, and tail operations named; matching must
  remain content-keyed and branch-sensitive until the inner schema is decoded.
- `0x0e peer_leave_request`: fixed 20-byte terminal body modeled as five
  big-endian slots, plus explicit trailer.
- `0x15 client_authoritative_data_update`: selector-first representation when
  `body_len >= 4`, with opaque tail and explicit trailer.
- `0x25 send_client_heartbeat`: selector/counter-aware opaque body with the
  stable and normalized spans named in code.
- `0x30 refresh_inspirations`: single `u32` body plus explicit trailer.
- `0x05 sensor_auth_update` response: first body word is a status/selector word
  when present; remaining body is opaque and length-family dependent.
- `0x0b replicate_membership` response: schema delta applied over an exact
  `0x5038`-byte persistent object with 20×`0x250` and 40×`0xd8` record arrays.
  Keep unknown inner fields opaque-preserving, but stop describing every wire
  length as the same flat snapshot.

`NetworkQualitySample24` supplies exact client-side names and quantization for
six metrics—upstream congestion, active stream count, average latency,
latency variance, average packet loss, and lowest reported packet loss—but no
static call path yet proves that request kind `0x2d connection_quality_report`
uses that exact six-field goal-value codec. Use the names as a differential-RE
guide, not as a wire parser for `0x2d` yet.

This representation is sufficient to replace large byte concatenations with
named constructors while preserving every byte in replayed bodies that is not
yet semantically proven.
