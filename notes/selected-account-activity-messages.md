# Selected-Account Activity Message Kinds

The selected-account inner kind byte used in BAP `0x08/0x09` activity traffic
matches an activity/session message-name table in the 1.24 client. Treat the
byte at selected-account request payload offset `+9` as an enum index into this
table unless later RE disproves it.

This is distinct from outer BAP packet IDs. For example, selected-account kind
`0x06` is not the outer activity BAP `0x06/0x07` service-select pair, and it is
not Demonware/bdDTLS UDP type `0x06`.

## Current 1.24 Table Location

Use `.d1/ps3-capture/EBOOT.1.24.elf` for current 1.24/Taken King RE.

- Message-name pointer table: VA `0x01898168`, file offset `0x01888168`.
- Adjacent OPD/helper pointer table: VA `0x01898238`, file offset `0x01888238`.
- The OPD/helper table entries point to descriptor/comparison helpers, not
  necessarily the semantic network handlers. The name table is the stronger
  evidence for the enum mapping.

Current Ghidra caveat: the MCP-loaded program named `EBOOT.elf` is the stale
pre-1.24 layout. If the current 1.24 ELF is loaded in Ghidra, jump to
`0x01898168` and define the area as an array of 32-bit pointers to strings.

For comparison, the stale loaded `EBOOT.elf` has the same table shape at:

- Message-name pointer table: VA `0x0175cfe4`, file offset `0x0174cfe4`.
- Adjacent OPD/helper pointer table: VA `0x0175d0a8`, file offset `0x0174d0a8`.

## Kind Names

The current 1.24 mapping is:

| Kind | Name |
| --- | --- |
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

## Tower-Replay Interpretation

The previous "terminal `0x0e`" label should be read as "the client sent
`peer_leave_request`." It is terminal in observed local replay because the
activity selected-account stream closes soon after, but the string table shows
the kind itself is a normal activity/session message, not a generic BAP close
packet.

The successful solo Tower path continuing into `0x24`/`0x06`/`0x12` therefore
means the client remains in normal activity traffic:

- `0x24`: `membership_acknowledgement`
- `0x06`: `sensor_sense_update`
- `0x12`: `incident`

This supports the current model that local replay is driving the client into a
leave/connectivity-failure branch too early. The useful fix direction is to
generate or replay coherent activity membership/world state so the client stays
in the membership/update/incident flow, rather than treating `0x0e` as an
opaque terminal packet that only needs another synthetic status response.

## Selected-Account `0x25` Heartbeat Body

String-table naming identifies selected-account kind `0x25` as
`send_client_heartbeat`. The 2026-06-01 solo Tower source capture shows that
the first body word is not a simple "must be one" readiness/success flag:

- In `captures/ps3/traffic/20260601-195044/decrypted/decrypted_bap.jsonl`,
  raw activity connection `conn=2` is the solo Tower branch. All observed
  `0x25` client heartbeats on that branch have body word 0 equal to `0`.
- The derived branch
  `captures/ps3/traffic/20260601-195044/decrypted/decrypted_bap_solo_tower_branch.jsonl`
  preserves the same five heartbeats, also all with word 0 equal to `0`.
- The earlier raw activity connection `conn=1` has early heartbeats with word
  0 equal to `1`, then later returns to `0`. That branch is therefore different
  activity/membership state, not proof that local replay must force word 0 to
  `1`.

The visible first words in the successful solo branch are:

| context | body word 0 | body word 1 | body word 2 | body word 3 |
| --- | --- | --- | --- | --- |
| `5` | `00000000` | `c04017a8` | `00000000` | `1ffffdac` |
| `7` | `00000000` | `c04017a8` | `20000002` | `e0007dac` |
| `12` | `00000000` | `c04017a8` | `20000012` | `60007dac` |
| `98` | `00000000` | `c04017a8` | `2000005d` | `60007dac` |
| `112` | `00000000` | `c04017a8` | `20000074` | `20007dac` |

Local RPCS3 replay can produce live `0x25` heartbeats with word 0 equal to `0`
while the current replay matcher consumes response bursts captured behind a
word-0-`1` heartbeat from the other activity branch. At those rows, body word 2
and sometimes word 3 also differ. Treat this as a branch/phase alignment
problem rather than a single-byte fix.

## Current 1.24 `peer_leave_request` RE

The direct selected-account sender for kind `0x0e` is in the current 1.24 ELF
at `0x002743fc`, with the actual send vtable call at `0x002745a0`:

- `0x0027457c` serializes/builds the leave body through helper `0x0027673c`.
- `0x002745a0` loads the selected-account transport from `state+0x0df0`.
- `0x002745b0` sets selected-account kind `0x0e`.
- `0x002745c8` calls the transport vtable slot that sends the selected-account
  message.

The sender is not the semantic decision point. Direct callers at `0x003352bc`
and `0x00335754` call it only after the activity/session state object reaches
state word `object+0x04e0 == 6`. Both caller paths have the same gate shape:

- require `object+0x04e0 == 6`;
- resolve the selected-account/activity client object via helper `0x00335124`;
- require bit `0x0008` in `selected_account+0x0128`;
- require helper `0x002727dc` to return true, which is an indirect transport
  state call through `selected_account+0x0df0`;
- call the `0x0e` sender, then store `object+0x04e0 = 7`.

If those gates fail and `object+0x04e0` is not already `7` or `8`, the same
state-machine code calls `0x0092c4d4` and stores `object+0x04e0 = 8` instead.
Nearby setup code at `0x00335300` stores `object+0x04e0 = 6` when helper
`0x0071aba4` succeeds, then calls `0x0033cd88`. That is the higher-value RE
target for understanding why local replay enters the leave-pending state.

Practical implication: server work should not focus on synthesizing a better
response to `peer_leave_request`. The replay is already past the meaningful
branch point by then. The next useful target is the activity/session state that
prevents `object+0x04e0` from becoming `6` and lets the client continue into
`membership_acknowledgement`, `sensor_sense_update`, and `incident` traffic.

## Current 1.24 `object+0x04e0` State Machine RE

The main per-activity state dispatcher is `0x0033aba4`. It loops three
activity/session slots, each with stride `0x170`, and dispatches on
`slot+0x04e0`.

Current state interpretation:

- `-1`: inactive/no slot.
- `4`: setup/allocation handler `0x0033944c`; this path can advance to state
  `5`.
- `5`: connection/membership progression handler `0x003388b8`; this is the
  main path that can advance to state `6`.
- `6`: leave/cleanup pending. The main dispatcher does not process it directly;
  event handlers at `0x003351fc` and `0x00335620` notice state `6`, send
  selected-account kind `0x0e` (`peer_leave_request`), then store state `7`.
- `7`: leave request sent / waiting. The dispatcher starts a timer in
  `slot+0x540`/`slot+0x548`; on timeout it calls `0x0092c4d4` and stores state
  `8`.
- `8`: failed/closed terminal state.

Known state-6 writers:

- `0x00335300`, reached through callback table row `0x0187a710` whose handler
  adapter is `0x0092c868`. The adapter reads three signed bytes from the event
  payload and calls `0x00335300`. That function computes the slot from the
  first byte and stores `slot+0x04e0 = 6` when predicate `0x0071aba4` returns
  true. It then marks the activity table entry byte at `+0x10` and calls
  `0x0033cd88`, which also writes state `6` into the related activity mapping
  table at `0x01acc7ac`.
- `0x00338010`, during activity-slot initialization/restore, when the global
  mapping entry at `0x01acc79c + 0x14` is not `-1`.
- `0x0033925c`, inside the state-5 handler `0x003388b8`. This path reads an
  external mode word from the object returned by `0x00349634`/`0x00349adc` at
  offset `0x8468`. Modes `6`, `7`, `8`, or `9` are treated specially; if the
  selected-account helper `0x002721bc` says the account/session flag is set,
  the slot advances to state `6`.
- `0x00339440`, also inside `0x003388b8`. This is reached when helper
  `0x0027284c` returns true. That helper requires selected-account transport
  readiness, `selected_account+0x6442 != 0`, and the same `+0x0128` flag family
  used by the leave sender.

Predicate `0x0071aba4` is small and global-state based. It returns true only
when:

- global pointer `0x01b28860` is non-null;
- byte `global[0]` or `global[1]` is non-zero;
- global pointer `0x01b28864` points at a structure whose first word is
  non-zero.

Setter `0x0071abec` writes that last global word. It is called by
`0x0091cccc`, which obtains the activity/world connection object via
`0x00896c54` and uses `connection+0x04` as a mode: mode `1` sets the global
word non-zero, and mode `2` clears it. That makes the direct `0x00335300`
transition look like "activity/world connection became available" rather than
a direct decode of any `peer_leave_request` payload.

Practical implication: state `6` is not selected-account kind `0x06`
(`sensor_sense_update`). It is an internal "leave/cleanup pending" activity
state. To debug the Tower porpoise/weasel path, set breakpoints or watchpoints
on `0x0033535c`, `0x0033925c`, `0x00339440`, and `0x00338010`, then record the
slot index, the `0x8468` mode, and selected-account flags at `+0x0128` and
`+0x6442`. The useful comparison is which state-6 writer fires in the failed
local replay versus the solo retail Tower capture.

## 2026-06-02 RPCS3 Tower Trace Result

RPCS3 run `flow-rpcs3-activity-state-debug-signedmanifest` used the custom GDB
trace ring against `EBOOT.1.24.signon8443.signedmanifest.elf`, with local
server replay `tower-solo-20260601` plus activity replay
`tower-solo-raw-20260601` connection `1` and terminal mode
`minimal-poll-post15-state`. It reproduced the visible `porpoise` failure.
This is a historical June 1 mixed/derived replay result; current Tower verdict
runs should use single-capture `tower-solo-gold-20260604`.

Trace counts at the end:

- `0x00339440`: 1 hit.
- `0x00335754`: 1 hit.
- `0x00335620`: 21 hits.
- `0x0033535c`, `0x00338010`, `0x0033925c`, `0x003351fc`,
  `0x003352bc`, `0x0071abec`, and `0x0091cccc`: 0 hits.

The decisive hit is `0x00339440`, not the direct world predicate path. At that
hit:

- `r23` is the activity slot base `0x3073db40`.
- captured `r23+0x04e0` is still `5`;
- `r3` already contains `6`, so this hit is the state-5-to-state-6 transition;
- `r30` is the selected-account object `0x33ba9300`, containing the string
  `PRIVATE CURRENT`;
- live memory after the transition still shows `selected_account+0x6442 == 1`.

The following `0x00335754` hit confirms the leave path: the same slot then has
`slot+0x04e0 == 6`, `r3/r31` point at the selected-account object, and the
client emits the selected-account kind `0x0e` terminal/leave request. The
activity BAP connection then closes after that `0x0e` request, while the main
BAP connection continues briefly with keepalives and finally disconnects.

Current interpretation: local replay is not failing because
`0x0071aba4`/`0x0091cccc` marked an activity/world connection as available.
It is failing because the state-5 membership/transport handler decides the
selected-account transport is ready to terminalize and advances the slot to
cleanup. The next useful target is the exact condition inside helper
`0x0027284c` and the selected-account flags around `+0x0128`/`+0x6442` at the
moment `0x00339440` fires, ideally compared against a successful retail solo
Tower trace.

Follow-up instrumentation note: `tools/rpcs3_rsp_probe.py` has both the broad
`activity-state-v124` preset and a narrower `activity-terminal-helper-v124`
preset. Use the narrow preset when focusing on helper `0x0027284c`; the broad
preset includes very hot world-predicate tracing and can be too invasive during
normal startup. For passive ring queries, use `--trace-dump-only
--trace-counts-only`; `--trace-counts-only` by itself still enters the active
breakpoint path.
