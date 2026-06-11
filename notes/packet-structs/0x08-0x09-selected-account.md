# BAP `0x08/0x09` Selected-Account Packets

## Scope

This note covers the encrypted BAP selected-account/activity packet pair:

- client request outer id `0x08`
- server response row outer id `0x09`

The inner kind word at selected-account request offset `0x09` and response
offset `0x09` indexes the v1.24 activity/session message-name table at
`0x01898168`. This is not the same namespace as outer BAP packet IDs: inner
kind `0x08` is `request_activity_host`, not outer BAP `0x08`.

The most useful result of the current RE pass is that there are three
separate layers:

1. The outer BAP id chooses the selected-account transport.
2. The selected-account envelope carries a service token, a variant byte, an
   inner kind word, a declared body length, and a kind-specific body.
3. Response bodies are then decoded through per-row handlers selected by a
   17-entry dispatch table. Many row bodies are typed serializer payloads even
   when this document still keeps the bytes opaque.

Observed single values below are capture defaults, not protocol constants.
Only the byte boundaries and Ghidra control-flow evidence should be treated as
structural.

## Evidence Corpus

Capture files checked for this revision:

| Label | Path | Coverage |
| --- | --- | --- |
| `tower-solo-gold` | `captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl` | 102 requests, 61 responses on `conn1`. |
| `vault-demo` | `captures/ps3/traffic/20260609-154432/decrypted/decrypted_bap.jsonl` | 119 requests, 247 responses across `conn1` and `conn2`. |
| `tower-solo-20260608-231100` | `captures/ps3/traffic/20260608-231100/decrypted/decrypted_bap.jsonl` | Additional no-peer comparator. |
| `tower-solo-20260608-231354` | `captures/ps3/traffic/20260608-231354/decrypted/decrypted_bap.jsonl` | Additional no-peer comparator. |
| `tower-20260604-192149` | `captures/ps3/traffic/20260604-192149/decrypted/decrypted_bap.jsonl` | Same-day Tower comparator. |
| `tower-20260604-192525` | `captures/ps3/traffic/20260604-192525/decrypted/decrypted_bap.jsonl` | Peerful Tower comparator; useful for branch differences, not a solo baseline. |
| `titan-light8` | `captures/ps3/traffic/20260529-003132/decrypted/decrypted_bap_with_20260527_login.jsonl` | No selected-account `0x08/0x09` frames in this JSONL. |

Parsing was cross-checked against `tools/analyze_selected_account.py`, whose
request parser reads kind at `payload[9:13]`, declared body length at
`payload[13:17]`, body at `payload[17:17+len]`, and trailer after that
(`tools/analyze_selected_account.py:98-104`). Its response parser uses the same
kind/body-length/body offsets after requiring response `payload[0] == 1`
(`tools/analyze_selected_account.py:107-113`).

## Ghidra Anchors

All Ghidra citations in this file refer to the loaded `EBOOT.1.24.elf` program
from `.d1/ps3-capture/EBOOT.1.24.elf`.

### Name table

`read_memory(0x01898168, 256)` in Ghidra returns 49 consecutive 32-bit string
pointers followed by adjacent data. The first table entries point at
`0x012e4424`, `0x012e443c`, `0x012e4454`, and `0x012e446c`; `search_strings`
confirms these are `entity_slots_allocated`, `global_activity_state`,
`world_globals_state`, and `join_request`. The last enum entry
`refresh_inspirations` is at `0x012e4974`. `get_bulk_xrefs` reports a data
xref to the table from `0x002767f0`. The full mapping matches
`notes/selected-account-activity-messages.md:31-85`.

### Response envelope gate

`disassemble_function(0x005b3c94)` shows:

```text
005b3ca0: ori r3,r7,0x0
005b3ca8: lbz r5,0x0(r3)
005b3cac: cmpwi r5,0x1
005b3cb0: bne 0x005b3cbc
005b3cb4: bl 0x00336d54
```

This proves that the selected-account response parser gates on byte `0` being
variant `1` before handing the payload onward. It does not prove that no other
variant exists in every game build; it proves this v1.24 path accepts only
variant `1`.

### Response row dispatch

`disassemble_function(0x00272c34)` shows a loop over `DAT_018980e0`: it loads a
row kind, compares it to the caller-provided `param_3`, indexes the adjacent
handler pointer table, and calls the handler via CTR. `read_memory(0x018980e0,
160)` shows 17 `(row_kind, handler_opd_pointer)` pairs. Reading the OPD table
at `0x01850860` resolves the concrete handler entry addresses.

| Row kind | Name | Handler entry | Current Ghidra evidence |
| ---: | --- | ---: | --- |
| `0x00` | `entity_slots_allocated` | `0x00e2e31c` | Decodes through `FUN_002766b8`, ORs `0x180` words into state at `+0x5e40`, sets bytes `+0x6440..+0x6442`. |
| `0x01` | `global_activity_state` | `0x00e2e54c` | Decodes through `FUN_002766b8`, applies `FUN_0012f3a8`, sets flag `state+0x128 |= 0x40`. |
| `0x02` | `world_globals_state` | `0x00e2e6f4` | Decodes through `FUN_002766b8`, applies `FUN_0012f3e8`, sets flag `state+0x128 |= 0x80`. |
| `0x04` | `join_result` | `0x00e2e864` | Decodes through `FUN_002766b8`, applies `FUN_00270e4c`. |
| `0x05` | `sensor_auth_update` | `0x00276300` | Dispatch-table member. Current Ghidra function boundary collapses at the profiler/thunk call, so no field split is claimed from decompile. Existing notes record a status/latch side effect. |
| `0x07` | `sensor_message` | `0x00271360` | Dispatch-table member. Current decompile is truncated; keep raw. |
| `0x0a` | `start_activity_host_response` | `0x00e2e9ac` | Dispatch-table member. Current decompile is truncated; keep raw. |
| `0x0b` | `replicate_membership` | `0x00271618 -> 0x00271494` | Dispatch-table member; wrapper calls `0x00271494`. Existing notes record large snapshot/materializer side effects. |
| `0x12` | `incident` | `0x00e2e9ec` | Decodes through `FUN_002766b8`, checks account state, applies `FUN_0012f2e8`. |
| `0x17` | `claim_authority_over_abandoned_entity_slots` | `0x00e2eb90` | Decodes through `FUN_002766b8`, conditionally applies `FUN_0012f2a8`, sets flag `0x0200`. |
| `0x18` | `purge_abandoned_entity_slots` | `0x00e2eda0` | Decodes through `FUN_002766b8`, conditionally applies `FUN_0012f328`, sets flag `0x0200`. |
| `0x1b` | `reset_entity_slot_authority_mask` | `0x00e2efa8` | Decodes a scalar-like object, stores decoded `local_50` to `state+0x6444` (`piVar2[0x1911]`). |
| `0x1d` | `query_entity_slot_authority_mask` | `0x00e2f0ec` | Decodes a scalar-like object, stores decoded `local_50` to `state+0x6448` (`piVar2[0x1912]`). |
| `0x26` | `script_state` | `0x00276390` | Dispatch-table member. Existing notes describe a bounded `count*8` update; current decompile is truncated. |
| `0x27` | `script_event` | `0x00e2f230` | Decodes through `FUN_002766b8`; no observed traffic in checked captures. |
| `0x2a` | `advance_replication_epoch` | `0x00e2f390` | Decodes through `FUN_002766b8`; if decoded byte `local_4b` is nonzero it sets flag `0x0200`, otherwise may call `FUN_0012f368`. |
| `0x2b` | `reservations_failed` | `0x00e2f52c` | Decodes through `FUN_002766b8`; current loop is decompiler-odd but writes flags under `state+0x6458`. |

This is the main reason `0x09` rows should be represented as typed row bodies
instead of one opaque replay blob: the client already has row-specific
deserializers and state application functions.

### Request sender cluster

The request-side serializer helper is `0x0027673c`. Ghidra decompilation of
that helper is truncated by function-boundary/profiler-thunk recovery, but
`get_bulk_xrefs` finds concrete callsites at `0x00272dbc`, `0x0027433c`,
`0x00272290`, `0x002733ac`, `0x00273578`, `0x002731b4`, `0x00276064`, and
`0x00275004`. The useful recovered callsites are:

| Address | Selected-account kind evidence | Body/trailer evidence |
| ---: | --- | --- |
| `0x0027433c` | After `bl 0x0027673c`, `0x00274360` loads transport `state+0x0df0`, `0x00274368` loads trailer word `state+0x6ba4`, and `0x00274370` sets `li r5,0x3` before the transport vcall. This is `join_request`. | The body is built by `0x0027673c`; Ghidra does not expose per-field serialization here. Capture/server rewrite evidence supplies the field splits below. |
| `0x0027457c` | After `bl 0x0027673c`, `0x002745a0` loads `state+0x0df0`, `0x002745a8` loads `state+0x6ba4`, and `0x002745b0` sets `li r5,0xe`. This is `peer_leave_request`. | The same call shape proves the four-byte request trailer comes from `state+0x6ba4`, not from a random body suffix. |
| `0x00272290` | The sender requires pending byte `state+0x6b50 != 0`, transport ready, and `state+0x128 & 0x0100`; it serializes `state+0x6b28`, then `0x002722c4` sets `li r5,0x16`. This is `client_identity_update`. | `state+0x6b28` is a 40-byte identity block in current captures; keep it as one typed block plus known visible fields. |
| `0x00272dbc` | The sender stores a caller-provided word at `0x00272d54`, serializes it, then `0x00272df4` sets `li r5,0x13`. This is `allocate_entity_indices`. | It again passes `state+0x6ba4` as the trailer/flag word at `0x00272dec`. |
| `0x0027284c` | This is not a sender; it is a selected-account terminal/readiness predicate. Assembly checks transport state, `state+0x6442 != 0`, and `state+0x128 & 0x0100` at `0x002728f4..0x00272910`. | This explains why rows that set `+0x6442` and `+0x128` flags are branch-controlling even when their bytes remain mostly opaque. |

The generic app sender wrapper at `0x0048e7f0` also distinguishes selected
account traffic: `0x0048e808` compares `param_3` to `8`; when equal,
`0x0048e828` calls `0x0048e5bc`, while the non-selected path builds a different
13-byte app wrapper and sends BAP app id `0x11`. The `0x0048e5bc` path builds a
large selected-account payload and calls `0x0047676c` at `0x0048e7e4`.

## Wire Envelopes

### Request `0x08`

```go
type SelectedAccountRequest struct {
    ServiceToken [8]byte
    Variant      uint8
    KindWord     uint32
    BodyLen      uint32
    Body         []byte
    Trailer      []byte
}

func (r SelectedAccountRequest) Kind() SelectedAccountKind {
    return SelectedAccountKind(r.KindWord)
}
```

| Offset | Size | Field | Type | Evidence |
| ---: | ---: | --- | --- | --- |
| `0x00` | 8 | `ServiceToken` | `[8]byte` / BE `uint64` when useful | `capturedSelectedAccountServiceTokenFromPayload` returns `payload[:8]` (`internal/bap/replay.go:7845-7849`). Token rewriting replaces matching captured tokens in response rows (`internal/bap/replay.go:9124-9128`). |
| `0x08` | 1 | `Variant` | `uint8` | Replay matching compares request bytes `payload[8:17]` as the stable envelope region for most selected-account matching (`internal/bap/replay.go:7300-7331`). Captures checked here show `1`, but no Ghidra request-side variant gate was recovered, so this is an observed/default value. |
| `0x09` | 4 | `KindWord` | BE `uint32` | Analyzer and replay helpers read a BE word at `payload[9:13]` (`tools/analyze_selected_account.py:98-104`, `internal/bap/replay.go:7942-7947`). The low byte maps to the string table in current captures because high bytes are zero. Preserve the whole word. |
| `0x0d` | 4 | `BodyLen` | BE `uint32` | `capturedSelectedAccountRequestDeclaredBodyLen` reads `payload[13:17]` and bounds it against payload length (`internal/bap/replay.go:7651-7659`). |
| `0x11` | `BodyLen` | `Body` | kind-specific bytes | `capturedSelectedAccountRequestBody` starts bodies at offset `17` (`internal/bap/replay.go:7638-7648`). |
| `0x11+BodyLen` | usually 4 | `Trailer` | raw bytes, often one BE word | Ghidra sender callsites load `state+0x6ba4` into `r8` immediately before selected-account send calls for kinds `0x03`, `0x0e`, `0x13`, and `0x16`. Replay code treats four-byte trailers as selector-compatible but not constant (`internal/bap/replay.go:7547-7605`). |

### Response `0x09`

```go
type SelectedAccountResponseRow struct {
    Variant      uint8
    ServiceToken [8]byte
    KindWord     uint32
    BodyLen      uint32
    Body         []byte
    Extra        []byte
}

func (r SelectedAccountResponseRow) Kind() SelectedAccountKind {
    return SelectedAccountKind(r.KindWord)
}
```

| Offset | Size | Field | Type | Evidence |
| ---: | ---: | --- | --- | --- |
| `0x00` | 1 | `Variant` | `uint8` | Ghidra gate at `0x005b3ca8..0x005b3cb4` accepts only byte `1` before calling `0x00336d54`. Replay parser also requires `payload[0] == 1` (`internal/bap/replay.go:7662-7667`). |
| `0x01` | 8 | `ServiceToken` | `[8]byte` | Response token rewriting copies the live selected-account token into response rows, and the row parser reads kind at `payload[9:13]`, so bytes `1:9` are the token field (`internal/bap/replay.go:9116-9128`, `internal/bap/replay.go:7662-7667`). |
| `0x09` | 4 | `KindWord` | BE `uint32` | `capturedSelectedAccountResponseKind` reads `payload[9:13]` (`internal/bap/replay.go:7662-7667`). Ghidra dispatch `0x00272c34` compares this word against the 17-row table at `0x018980e0`. |
| `0x0d` | 4 | `BodyLen` | BE `uint32` | `capturedSelectedAccountResponseBodyRange` reads `payload[13:17]` and returns body start/end (`internal/bap/replay.go:7684-7695`). |
| `0x11` | `BodyLen` | `Body` | row-kind-specific bytes | Response row handlers selected by `0x00272c34` decode `param_2/param_3` through per-row descriptors and `FUN_002766b8`, so this region is a typed body even when kept raw here. |
| after body | observed 0 | `Extra` | raw/log only | Checked captures have no response trailer. The analyzer preserves response trailer length (`tools/analyze_selected_account.py:107-113`), so a decoder should log non-empty `Extra` instead of silently dropping it. |

## Full Inner Kind Enum

The following enum comes from the full v1.24 string table at `0x01898168`, not
just observed traffic. `Request observed` and `Response observed` are from the
captures listed above plus the tracked-capture inventory in
`notes/bap-structification-inventory.md:96-117`.

| Value | Go name | Table name | Request observed | Response observed / dispatch |
| ---: | --- | --- | --- | --- |
| `0x00` | `SAEntitySlotsAllocated` | `entity_slots_allocated` | no | observed, handler `0x00e2e31c` |
| `0x01` | `SAGlobalActivityState` | `global_activity_state` | no | observed, handler `0x00e2e54c` |
| `0x02` | `SAWorldGlobalsState` | `world_globals_state` | no | observed, handler `0x00e2e6f4` |
| `0x03` | `SAJoinRequest` | `join_request` | observed | no direct response row; paired with `0x04` |
| `0x04` | `SAJoinResult` | `join_result` | no | observed, handler `0x00e2e864` |
| `0x05` | `SASensorAuthUpdate` | `sensor_auth_update` | no | observed, handler `0x00276300` |
| `0x06` | `SASensorSenseUpdate` | `sensor_sense_update` | observed | no dispatch entry |
| `0x07` | `SASensorMessage` | `sensor_message` | no | dispatch only, handler `0x00271360` |
| `0x08` | `SARequestActivityHost` | `request_activity_host` | table only | no dispatch entry |
| `0x09` | `SAStartActivityHost` | `start_activity_host` | table only | no dispatch entry |
| `0x0a` | `SAStartActivityHostResponse` | `start_activity_host_response` | table only | dispatch only, handler `0x00e2e9ac` |
| `0x0b` | `SAReplicateMembership` | `replicate_membership` | table only as request | observed, handler `0x00271618 -> 0x00271494` |
| `0x0c` | `SARequestPeerReservation` | `request_peer_reservation` | table only | no dispatch entry |
| `0x0d` | `SAReleasePeerReservation` | `release_peer_reservation` | observed in tracked inventory, not in checked captures | no dispatch entry |
| `0x0e` | `SAPeerLeaveRequest` | `peer_leave_request` | observed | no dispatch entry |
| `0x0f` | `SAActivityClientKeepaliveRequest` | `activity_client_keepalive_request` | observed | no dispatch entry |
| `0x10` | `SAActivityClientKeepaliveResponse` | `activity_client_keepalive_response` | table only | no dispatch entry |
| `0x11` | `SAActivityClientRequestStateRefresh` | `activity_client_request_state_refresh` | observed | no dispatch entry |
| `0x12` | `SAIncident` | `incident` | observed | observed, handler `0x00e2e9ec` |
| `0x13` | `SAAllocateEntityIndices` | `allocate_entity_indices` | observed | no dispatch entry |
| `0x14` | `SAFreeEntityIndices` | `free_entity_indices` | table only | no dispatch entry |
| `0x15` | `SAClientAuthoritativeDataUpdate` | `client_authoritative_data_update` | observed | no dispatch entry |
| `0x16` | `SAClientIdentityUpdate` | `client_identity_update` | observed | no dispatch entry |
| `0x17` | `SAClaimAuthorityOverAbandonedEntitySlots` | `claim_authority_over_abandoned_entity_slots` | table only as request | observed, handler `0x00e2eb90` |
| `0x18` | `SAPurgeAbandonedEntitySlots` | `purge_abandoned_entity_slots` | table only as request | observed, handler `0x00e2eda0` |
| `0x19` | `SAAbandonEntitySlots` | `abandon_entity_slots` | observed | no dispatch entry |
| `0x1a` | `SARequestPurgeEntitySlots` | `request_purge_entity_slots` | observed | no dispatch entry |
| `0x1b` | `SAResetEntitySlotAuthorityMask` | `reset_entity_slot_authority_mask` | table only as request | observed, handler `0x00e2efa8` |
| `0x1c` | `SAResetEntitySlotAuthorityMaskAcknowledgement` | `reset_entity_slot_authority_mask_acknowledgement` | observed | no dispatch entry |
| `0x1d` | `SAQueryEntitySlotAuthorityMask` | `query_entity_slot_authority_mask` | table only as request | observed, handler `0x00e2f0ec` |
| `0x1e` | `SAQueryEntitySlotAuthorityMaskPerBubbleResponse` | `query_entity_slot_authority_mask_per_bubble_response` | observed | no dispatch entry |
| `0x1f` | `SAQueryEntitySlotAuthorityMaskResponse` | `query_entity_slot_authority_mask_response` | observed | no dispatch entry |
| `0x20` | `SAAbdicateAuthority` | `abdicate_authority` | observed | no dispatch entry |
| `0x21` | `SAProcessDebugCommand` | `process_debug_command` | table only | no dispatch entry |
| `0x22` | `SADebugRequestMigration` | `debug_request_migration` | table only | no dispatch entry |
| `0x23` | `SAConnectivityFailure` | `connectivity_failure` | observed | no dispatch entry |
| `0x24` | `SAMembershipAcknowledgement` | `membership_acknowledgement` | observed | no dispatch entry |
| `0x25` | `SASendClientHeartbeat` | `send_client_heartbeat` | observed | no dispatch entry |
| `0x26` | `SAScriptState` | `script_state` | table only as request | dispatch only, handler `0x00276390` |
| `0x27` | `SAScriptEvent` | `script_event` | table only as request | dispatch only, handler `0x00e2f230` |
| `0x28` | `SARequestScriptUpdates` | `request_script_updates` | table only | no dispatch entry |
| `0x29` | `SABugClaw` | `bug_claw` | table only | no dispatch entry |
| `0x2a` | `SAAdvanceReplicationEpoch` | `advance_replication_epoch` | table only as request | observed, handler `0x00e2f390` |
| `0x2b` | `SAReservationsFailed` | `reservations_failed` | table only as request | dispatch only, handler `0x00e2f52c` |
| `0x2c` | `SAReportLagSwitch` | `report_lag_switch` | observed | no dispatch entry |
| `0x2d` | `SAConnectionQualityReport` | `connection_quality_report` | observed | no dispatch entry |
| `0x2e` | `SASpeculativeMigration` | `speculative_migration` | table only | no dispatch entry |
| `0x2f` | `SAHighWater` | `high_water` | observed | no dispatch entry |
| `0x30` | `SARefreshInspirations` | `refresh_inspirations` | observed | no dispatch entry |

```go
type SelectedAccountKind uint32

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
    SAQueryEntitySlotAuthorityMaskPerBubbleResp    SelectedAccountKind = 0x1e
    SAQueryEntitySlotAuthorityMaskResponse         SelectedAccountKind = 0x1f
    SAAbdicateAuthority                            SelectedAccountKind = 0x20
    SAProcessDebugCommand                          SelectedAccountKind = 0x21
    SADebugRequestMigration                        SelectedAccountKind = 0x22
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
```

## Request Body Structs

### Shared request wrapper

Several request bodies begin with a BE word that varies by branch or phase.
The same word appears as `0`, `0x20`, `0x29`, and occasionally `0x06` in the
captures. Treat it as a selector/state word, not as a universal success flag.

```go
type SAPhasedRawRequestBody struct {
    PhaseSelector uint32
    RawAfterPhase []byte
}
```

This wrapper is appropriate for table-only or insufficiently decoded request
kinds once `BodyLen >= 4`.

### `0x03` `join_request`

Observed body length is `238`, trailer length is `4`, and the checked trailers
are `00000000`. Ghidra sender evidence at `0x0027433c..0x00274388` proves that
the serialized body is sent as kind `0x03` and that the trailer comes from
`state+0x6ba4`.

```go
type SAJoinRequestBody struct {
    PhaseSelector       uint32
    SessionID           uint32
    EmbeddedToken       [8]byte
    ActivityOrHostKey   uint64
    SetupField18        [8]byte
    AccountKey          uint64
    CharacterKey        uint64
    SetupField30        [8]byte
    Opaque38ToD1        []byte
    SetupFieldD1        [9]byte
    OpaqueDAToEnd       []byte
}
```

| Body offset | Field | Evidence |
| ---: | --- | --- |
| `0x00:0x04` | `PhaseSelector` | First word is the same branch/phase class seen in other request bodies. Checked `0x03` examples use `0`. |
| `0x04:0x08` | `SessionID` | Replay rewrite names request payload bytes `21:25` as the session-id span, which is body `0x04:0x08` (`internal/bap/replay.go:9135-9145`). `join_result` row `0x04` begins with this word in checked captures. |
| `0x08:0x10` | `EmbeddedToken` | The eight bytes equal the request envelope token in checked `tower-solo-gold` and `vault-demo` examples. |
| `0x10:0x18` | `ActivityOrHostKey` | Same qword value recurs in `0x0e` leave bodies and `0x16` identity bodies in current captures. |
| `0x18:0x20` | `SetupField18` | `parseSelectedAccountSetupDerivedFields` extracts body `0x18:0x20` (`internal/bap/replay.go:9362-9365`), and `selectedAccountSetupDerivedRewritePairs` searches shifted forms in row `0x0b` (`internal/bap/replay.go:9319-9332`). |
| `0x20:0x28` | `AccountKey` | The checked value is the visible account key `0x4000000007bad13f`, also documented in branch notes (`notes/selected-account-activity-messages.md:223-229`). |
| `0x28:0x30` | `CharacterKey` | The checked value is selected character key `0x200000000ef35ec8`, also documented in branch notes (`notes/selected-account-activity-messages.md:223-229`). |
| `0x30:0x38` | `SetupField30` | Extracted by `parseSelectedAccountSetupDerivedFields` and shifted into row `0x0b` searches (`internal/bap/replay.go:9362-9365`, `internal/bap/replay.go:9319-9332`). |
| `0xd1:0xda` | `SetupFieldD1` | Extracted by `parseSelectedAccountSetupDerivedFields` and right-shift searched in row `0x0b` (`internal/bap/replay.go:9362-9365`, `internal/bap/replay.go:9319-9332`). |
| other spans | opaque raw bytes | The `0x0027673c` serializer callsite does not expose field-level serialization. Preserve raw bytes around the cited spans. |

### `0x06` `sensor_sense_update`

Observed body lengths range from small updates (`15..43` bytes) to large sensor
state blobs (`950/951` bytes). Use a phase word plus raw tail:

```go
type SASensorSenseUpdateBody struct {
    PhaseSelector uint32
    RawSense      []byte
}
```

Evidence: request kind `0x06` is treated as content-keyed in replay matching
(`internal/bap/replay.go:7334-7340`), but also has a special matcher
(`internal/bap/replay.go:7310-7313`), which means the payload contains dynamic
content rather than a simple status byte. No current Ghidra sender/descriptor
was recovered for this kind during this pass, so only the leading phase word is
split.

### `0x0d` `release_peer_reservation`

This kind is in the string table and tracked-capture inventory but was not in
the checked Tower/vault corpus. Use `SAPhasedRawRequestBody` if observed with
`BodyLen >= 4`; otherwise preserve raw bytes.

### `0x0e` `peer_leave_request`

Observed body length is `20`, trailer length is `4`. Ghidra sender evidence at
`0x0027457c..0x002745c8` proves selected-account kind `0x0e` and trailer source
`state+0x6ba4`.

```go
type SAPeerLeaveRequestBody struct {
    PhaseSelector     uint32
    Unk04             uint32
    LeaveStateOrSeq   uint32
    ActivityOrHostKey uint64
}
```

| Body offset | Field | Evidence |
| ---: | --- | --- |
| `0x00:0x04` | `PhaseSelector` | Varies across branches, e.g. `0` in `tower-solo-gold` and `0x29` in `vault-demo conn2`. |
| `0x04:0x08` | `Unk04` | Observed zero in checked captures; no Ghidra semantic use recovered. |
| `0x08:0x0c` | `LeaveStateOrSeq` | Varies (`0x0b`, `0x01fb`, etc.) and is compared as part of terminal matching (`internal/bap/replay.go:7608-7625`). |
| `0x0c:0x14` | `ActivityOrHostKey` | Repeats the qword class seen in join/identity traffic. |

### `0x0f` `activity_client_keepalive_request`

Observed body length is `1`. Current examples carry body byte `0x00`; trailers
vary by branch (`00000000`, `00002000`, `00002900`). Use:

```go
type SAActivityClientKeepaliveRequestBody struct {
    StateByte uint8
}
```

Evidence: analyzer output repeatedly shows `decl=1 body_len=1`; no Ghidra
sender was recovered. Preserve the trailer separately as the request envelope
trailer, not as part of this body.

### `0x11` `activity_client_request_state_refresh`

Observed body length is `8`. Use two BE words:

```go
type SAActivityClientRequestStateRefreshBody struct {
    PhaseSelector uint32
    RefreshWord   uint32
}
```

Evidence: examples include `00000000 00000000`, `00000000 00000005`,
`00000020 0000062b`, and `00000029 000001f1`. Replay classifies `0x11` as
content-keyed, so the envelope token is not the meaningful body identity
(`internal/bap/replay.go:7334-7377`).

### `0x12` `incident`

Observed body lengths are `57`, `83`, and `220`. Use:

```go
type SAIncidentBody struct {
    PhaseSelector uint32
    IncidentBytes []byte
}
```

Evidence: Tower interaction notes tie `0x12` to postmaster/vault incidents
and show the same envelope structure (`notes/bap-packet-map.md:204-220`).
The first word follows the branch/phase selector pattern; the rest is not
decoded by current Ghidra evidence.

### `0x13` `allocate_entity_indices`

Observed body length is `4`, with trailers such as `800000fb`. Ghidra sender
evidence at `0x00272d54` stores the caller-provided word, `0x00272dbc` calls
the serializer, and `0x00272df4` sends kind `0x13`.

```go
type SAAllocateEntityIndicesBody struct {
    RequestedOrPhase uint32
}
```

The body word has observed values `0`, `0x20`, and `0x29`. That is a default
initializer value for current captures, not a fixed enum.

### `0x15` `client_authoritative_data_update`

Observed body lengths include `2`, `3`, `6`, `10`, `13`, `22`, `23`, `163`,
and `171`.

```go
type SAClientAuthoritativeDataUpdateBody struct {
    HasPhaseSelector bool
    PhaseSelector    uint32
    RawUpdate        []byte
}
```

Evidence: replay compatibility compares `body[4:]` for `0x15` bodies when
`BodyLen >= 4`, while allowing `body[0:4]` to differ
(`internal/bap/replay.go:7547-7605`). For short bodies under four bytes, keep
the entire body as raw.

### `0x16` `client_identity_update`

Observed body length is `40`, trailer length is `4`. Ghidra sender evidence at
`0x002721f4..0x002722c4` proves:

- pending byte `state+0x6b50` gates the send;
- `state+0x128 & 0x0100` gates the send;
- `state+0x6b28` is serialized through `0x0027673c`;
- `state+0x6ba4` is passed as the trailer word;
- kind `0x16` is sent at `0x002722c4`.

```go
type SAClientIdentityUpdateBody struct {
    PhaseSelector uint32
    IdentityBlock [36]byte
}
```

The visible block includes account/character identity material, but the
current Ghidra evidence treats `state+0x6b28` as one 40-byte source block. Do
not split more aggressively until a descriptor or full state layout explains
the exact offsets.

### `0x19`, `0x1a`, `0x1e`, `0x1f`, `0x20`

These authority-mask and entity-slot messages are observed with large bodies:

| Kind | Name | Observed body lengths | Proposed wrapper |
| ---: | --- | --- | --- |
| `0x19` | `abandon_entity_slots` | `1538` | `SAPhasedRawRequestBody` |
| `0x1a` | `request_purge_entity_slots` | `1537` | `SAPhasedRawRequestBody` |
| `0x1e` | `query_entity_slot_authority_mask_per_bubble_response` | `1541` | `SAPhasedRawRequestBody` |
| `0x1f` | `query_entity_slot_authority_mask_response` | `1540` | `SAPhasedRawRequestBody` |
| `0x20` | `abdicate_authority` | `1537` | `SAPhasedRawRequestBody` |

Evidence: the names come from the Ghidra string table. No current sender or
descriptor was recovered for these request kinds, and the sizes indicate dense
authority/entity-state payloads. Preserve raw bytes after the leading selector.

### `0x1c` `reset_entity_slot_authority_mask_acknowledgement`

Observed body length is `4` in `vault-demo`.

```go
type SAResetEntitySlotAuthorityMaskAckBody struct {
    PhaseSelector uint32
}
```

### `0x23` `connectivity_failure`

Observed body length is `8`.

```go
type SAConnectivityFailureBody struct {
    PhaseSelector uint32
    FailureWord   uint32
}
```

Evidence: `vault-demo` has examples such as `00000020 fc0fe6da` and
`00000020 280dfcf8`; `conn2` has `00000029 f8d0ac83`. The first word follows
the branch selector class.

### `0x24` `membership_acknowledgement`

Observed body length is `4`.

```go
type SAMembershipAcknowledgementBody struct {
    PhaseSelector uint32
}
```

Evidence: replay classifies `0x24` as content-keyed and normalizes the envelope
token out (`internal/bap/replay.go:7334-7377`). The body word is `0` in no-peer
captures and `0x29` in `vault-demo conn2`; the changing trailer carries a small
counter-like value.

### `0x25` `send_client_heartbeat`

Observed body length is `1311`, trailer length `4`.

```go
type SAClientHeartbeatBody struct {
    PhaseSelector uint32
    StableWord04  uint32
    Dynamic08     uint32
    Dynamic0C     uint32
    Raw10To20E    []byte
    Dynamic20E    [9]byte
    Raw217To232   []byte
    Dynamic232    [14]byte
    Raw240To3D5   []byte
    Dynamic3D5    [9]byte
    Raw3DETo4FF   []byte
    Dynamic4FF    [13]byte
    RawRest       []byte
}
```

Field evidence:

| Body offset | Field | Evidence |
| ---: | --- | --- |
| `0x00:0x04` | `PhaseSelector` | Compared as part of the normalized body and varies by branch (`0`, `0x20`, `0x29`). |
| `0x04:0x08` | `StableWord04` | Often `0xc04017a8` in checked captures; it remains in the comparable region (`internal/bap/replay.go:7399-7425`). |
| `0x08:0x10` | `Dynamic08/Dynamic0C` | `capturedSelectedAccount25NormalizedBody` clears `body[8:16]` before comparing heartbeats (`internal/bap/replay.go:7428-7445`). |
| `0x20e:0x217` | `Dynamic20E` | Same normalizer clears `body[526:535]` (`internal/bap/replay.go:7428-7445`). |
| `0x232:0x240` | `Dynamic232` | Same normalizer clears `body[562:576]` (`internal/bap/replay.go:7428-7445`). |
| `0x3d5:0x3de` | `Dynamic3D5` | Same normalizer clears `body[981:990]` (`internal/bap/replay.go:7428-7445`). |
| `0x4ff:0x50c` | `Dynamic4FF` | Same normalizer clears `body[1279:1292]` (`internal/bap/replay.go:7428-7445`). |

All other heartbeat spans stay raw. The normalizer proves dynamic subfields,
not semantic names.

### `0x2c` `report_lag_switch`

Observed in `tower-20260604-192525` with body length `33`. Use:

```go
type SAReportLagSwitchBody struct {
    PhaseSelector uint32
    RawReport     []byte
}
```

### `0x2d` `connection_quality_report`

Observed body lengths are `45` and `93`. Use:

```go
type SAConnectionQualityReportBody struct {
    PhaseSelector uint32
    RawReport     []byte
}
```

### `0x2f` `high_water`

Observed body length is `36`, cleanly nine BE words.

```go
type SAHighWaterBody struct {
    PhaseSelector uint32
    Words         [8]uint32
}
```

Evidence: the only checked body is exactly nine words. The first word follows
the branch selector class; no stronger split is justified.

### `0x30` `refresh_inspirations`

Observed body length is `4`.

```go
type SARefreshInspirationsBody struct {
    PhaseSelector uint32
}
```

Evidence: `rewriteCaptureReplaySelectedAccount30StatusPayload` reads the first
request body word and can copy/delta it into the paired `0x05` response body
first word (`internal/bap/replay.go:9160-9188`). Ghidra enum evidence names the
kind `refresh_inspirations`.

## Response Body Structs

### Shared row wrapper

```go
type SATypedRawRow struct {
    Kind SelectedAccountKind
    Raw  []byte
}
```

Use this for every dispatch-table row until a row descriptor is decoded. The
handler table proves the body is typed on the client side, but not all fields
are currently visible.

### Setup rows `0x00`, `0x01`, `0x02`, `0x04`

```go
type SAEntitySlotsAllocatedRow struct { Raw1536 []byte }
type SAGlobalActivityStateRow struct { Raw302 []byte }
type SAWorldGlobalsStateRow struct { Raw5 [5]byte }

type SAJoinResultRow struct {
    SessionID         uint32
    EmbeddedToken     [8]byte
    ActivityOrHostKey uint64
    RawRest           []byte
}
```

Evidence:

- Row `0x00` handler `0x00e2e31c` decodes through `FUN_002766b8`, sets
  selected-account bytes `+0x6440..+0x6442`, and ORs `0x180` words into state.
  This row is branch-controlling, not an ACK.
- Row `0x01` handler `0x00e2e54c` applies `FUN_0012f3a8` and sets
  `state+0x128 |= 0x40`.
- Row `0x02` handler `0x00e2e6f4` applies `FUN_0012f3e8` and sets
  `state+0x128 |= 0x80`.
- Row `0x04` handler `0x00e2e864` applies `FUN_00270e4c`.
- Capture evidence shows `join_result` body starts with the request session id
  and token material; replay has a `join-result` rewrite mode for response
  kind `0x04` (`internal/bap/replay.go:9142-9149`).

### Row `0x05` `sensor_auth_update`

```go
type SASensorAuthUpdateRow struct {
    Raw []byte
}

func BuildMinimalSensorAuthStatus(token [8]byte) SelectedAccountResponseRow {
    return SelectedAccountResponseRow{
        Variant:      1,
        ServiceToken: token,
        KindWord:     uint32(SASensorAuthUpdate),
        BodyLen:      6,
        Body:         []byte{0x00, 0x00, 0x00, 0x00, 0x15, 0x80},
    }
}
```

Observed lengths in checked captures include small rows (`22, 40, 43, 44,
45, 47, 53, 54, 55, 59, 62, 63, 65, 74, 77, 85, 90, 112, 141, 207, 261`) and
large rows (`635, 740, 1267, 1294, 1306, 10800, 11037, 11246, 11383`). The
minimal status body is current server diagnostic behavior, not sufficient
state generation. Existing replay code builds that six-byte body in
`minimalSelectedAccountStatusFrame`; response rewrite code also searches
shifted token suffixes in `0x05` rows (`internal/bap/replay.go:9304-9318`).

Ghidra dispatch proves row kind `0x05` targets `0x00276300`, but the current
Ghidra function boundary does not expose the implementation. Keep raw.

### Row `0x0b` `replicate_membership`

```go
type SAReplicateMembershipRow struct {
    HeaderWord0 uint32
    HeaderWord1 uint32
    RawRest     []byte
}

type SASetupDerivedPatchInputs struct {
    ServiceTokenSuffix [6]byte
    SetupField18       [8]byte
    SetupField30       [8]byte
    SetupFieldD1       [9]byte
}
```

Evidence:

- Dispatch maps `0x0b` to `0x00271618`, which calls `0x00271494`.
- Existing notes record this as a large snapshot/materializer that sets
  `state+0x128 |= 0x0100` and may update `state+0x12c`
  (`notes/bap-packet-map.md:187-202`).
- `selectedAccountSetupDerivedRewritePairs` searches row `0x0b` for shifted
  `join_request` body fields `0x18`, `0x30`, and `0xd1`
  (`internal/bap/replay.go:9304-9336`).
- Every checked row starts on clean BE word boundaries, e.g. `80000001
  00000000` or `80000313 00000003`, so the first two words are useful wrapper
  fields even while the rest stays raw.

### Row `0x12` `incident`

```go
type SAIncidentRow struct {
    Raw62 [62]byte
}
```

Observed response length is `62`. Ghidra handler `0x00e2e9ec` decodes through
`FUN_002766b8`, checks account state, and applies `FUN_0012f2e8`. Keep raw
until the descriptor behind `PTR_DAT_018dedc4` is decoded.

### Rows `0x17`, `0x18`, `0x1b`, `0x1d`, `0x2a`

```go
type SAAuthoritySlotsRow struct {
    Kind SelectedAccountKind // 0x17 or 0x18
    Raw  []byte              // observed 1538 bytes
}

type SAAuthorityMaskScalarRow struct {
    Kind  SelectedAccountKind // 0x1b or 0x1d
    Value uint32
}

type SAAdvanceReplicationEpochRow struct {
    Raw2 [2]byte
}
```

Evidence:

- Rows `0x17` and `0x18` use handlers `0x00e2eb90` and `0x00e2eda0`; both
  decode typed objects and interact with `state+0x128 & 0x0200`.
- Rows `0x1b` and `0x1d` decode a scalar-like local and store it to
  `state+0x6444` and `state+0x6448`.
- Row `0x2a` is observed with body length `2`; handler `0x00e2f390` decodes a
  tiny typed object and can set `state+0x128 |= 0x0200`.

### Dispatch-only rows not seen in checked captures

Rows `0x07`, `0x0a`, `0x26`, `0x27`, and `0x2b` are present in the v1.24
dispatch table but were not observed in the checked selected-account captures.
Represent them as `SATypedRawRow`. Current Ghidra evidence proves table
membership and handler addresses; it does not justify byte-level splits.

## Encoder/Decoder Skeleton

```go
func DecodeSelectedAccountRequest(payload []byte) (SelectedAccountRequest, error) {
    if len(payload) < 17 {
        return SelectedAccountRequest{}, io.ErrUnexpectedEOF
    }
    var out SelectedAccountRequest
    copy(out.ServiceToken[:], payload[:8])
    out.Variant = payload[8]
    out.KindWord = binary.BigEndian.Uint32(payload[9:13])
    out.BodyLen = binary.BigEndian.Uint32(payload[13:17])
    end := 17 + int(out.BodyLen)
    if end < 17 || end > len(payload) {
        return SelectedAccountRequest{}, io.ErrUnexpectedEOF
    }
    out.Body = append([]byte(nil), payload[17:end]...)
    out.Trailer = append([]byte(nil), payload[end:]...)
    return out, nil
}

func DecodeSelectedAccountResponseRow(payload []byte) (SelectedAccountResponseRow, error) {
    if len(payload) < 17 || payload[0] != 1 {
        return SelectedAccountResponseRow{}, io.ErrUnexpectedEOF
    }
    var out SelectedAccountResponseRow
    out.Variant = payload[0]
    copy(out.ServiceToken[:], payload[1:9])
    out.KindWord = binary.BigEndian.Uint32(payload[9:13])
    out.BodyLen = binary.BigEndian.Uint32(payload[13:17])
    end := 17 + int(out.BodyLen)
    if end < 17 || end > len(payload) {
        return SelectedAccountResponseRow{}, io.ErrUnexpectedEOF
    }
    out.Body = append([]byte(nil), payload[17:end]...)
    out.Extra = append([]byte(nil), payload[end:]...)
    return out, nil
}
```

Generator strategy:

1. Decode every `0x08` and `0x09` with the envelope structs above.
2. For request kinds with a documented fixed shape (`0x03`, `0x0e`, `0x0f`,
   `0x11`, `0x13`, `0x16`, `0x23`, `0x24`, `0x25`, `0x2f`, `0x30`), decode
   the named fields and keep raw tails.
3. For variable typed rows (`0x00`, `0x01`, `0x04`, `0x05`, `0x0b`, `0x12`,
   `0x17`, `0x18`), build from captured templates plus cited field patches
   rather than from constants.
4. Keep `KindWord` as a full BE `uint32`. The table values fit in the low byte
   in checked captures, but the wire field is four bytes.

## RE Coverage And Remaining Unknowns

Completed in this pass:

- Verified the full string table at `0x01898168` in Ghidra and expanded the Go
  enum to every table entry `0x00..0x30`.
- Verified the response variant gate at `0x005b3c94/0x005b3ca0`.
- Verified the 17-entry response dispatch loop at `0x00272c34/0x00272ca4`, the
  table at `0x018980e0`, and the resolved handler OPD entries at `0x01850860`.
- Decompilation recovered the typed-row shape for handlers `0x00`, `0x01`,
  `0x02`, `0x04`, `0x12`, `0x17`, `0x18`, `0x1b`, `0x1d`, `0x27`, `0x2a`, and
  `0x2b`: allocate descriptor-backed object, call `FUN_002766b8`, then apply
  to selected-account state.
- Checked the request sender cluster around `0x00272100..0x0027673c`. Concrete
  sender evidence was recovered for `join_request` (`0x03`),
  `allocate_entity_indices` (`0x13`), `client_identity_update` (`0x16`), and
  `peer_leave_request` (`0x0e`).
- Checked the selected-account terminal/readiness helper at `0x0027284c`; its
  gate uses transport state, byte `+0x6442`, and flag `+0x128 & 0x0100`.
- Rechecked the `0x0048e93c` area. Ghidra has no function exactly at
  `0x0048e93c`; the surrounding function `0x0048e7f0` is the generic send
  wrapper and explicitly diverts `param_3 == 8` to selected-account helper
  `0x0048e5bc`.

Unknowns after exploration:

- The generic serializer/deserializer helpers `0x0027673c` and `0x002766b8`
  still decompile as truncated profiler/thunk bodies in this Ghidra session.
  Their callsites prove body boundaries and kind values, but not field-level
  descriptor contents.
- Handlers `0x00276300`, `0x00271360`, `0x00e2e9ac`, `0x00271494`, and
  `0x00276390` remain supported only by dispatch-table membership plus prior
  notes; this document therefore keeps their bodies raw.
- Large request bodies for `0x06`, `0x19`, `0x1a`, `0x1e`, `0x1f`, `0x20`,
  `0x2c`, and `0x2d` have names and envelope/body boundaries, but no recovered
  serializer fields beyond the common leading phase selector.
- The exact semantics of most `0x05` and `0x0b` bytes are unknown. The document
  records the setup-derived patch spans and row handler side effects so a
  generator can preserve and patch captured templates without overclaiming.
