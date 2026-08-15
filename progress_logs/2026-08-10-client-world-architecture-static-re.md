# 2026-08-10 Client World Architecture Static RE

## Scope

Performed a static-only reverse-engineering pass on the PS3 v1.24 client to
clarify activity join, world-controller setup, slice-set loading, bubble
authority, and the large selected-account packet families. No server source was
edited and no RPCS3 runtime was started.

The current-truth synthesis is in
`notes/client-world-architecture-static-re.md`.

## Inputs Reviewed

Read the current protocol and RE notes before inspecting the ELF, including:

- `notes/private-server.md`;
- `notes/bap-packet-map.md`;
- `notes/bap-schema-bitstream.md`;
- `notes/client-patches.md`;
- `notes/network-observations.md`;
- `notes/ps3-ghidra-workflow.md`;
- `notes/bootflow-stage-hints.md`;
- `notes/selected-account-activity-messages.md`;
- the `0x08/0x09`, `0x10/0x11`, `0x2a/0x2b`, and `0x12c/0x12d` packet notes;
- relevant history in `progress_logs/packet-re-20260528.md` and
  `progress_logs/2026-05-30-tower-load.md`.

The live Ghidra program was `EBOOT.1.24.elf`, backed by
`.d1/ps3-capture/EBOOT.1.24.elf`. The root Ghidra project was already open, so
analysis and annotations were made in that existing local project.

## Static Work Performed

### World-controller string and state sweep

Searched for `world_controller`, `slice_set`, activity/session, bubble,
authority, and failure strings, then followed their references. This recovered:

- the world-controller manager/container names around `0x012f4f38`;
- the setup-to-in-world stage sequence at `0x012f7f40`;
- separate internal `Change world` and `Change slice-set` command descriptions;
- slice-set loading/instantiation/public-host failure states;
- per-bubble and domain authority telemetry strings.

### Slice-set call chain

Decompiled and followed `0x0014d2f8` and `0x0014d034`. The first resolves and
activates an activity slice-set; the second registers and instantiates the
client bundles, facets, and sensor classes from each of three definition lists.
Followed the direct caller through `0x0014d828` and the higher world-transition
path near `0x00333764`. Inspected the current-slice deinstantiation entry at
`0x0014d85c` and its broader reset caller.

### Selected-account join and world state

Decompiled the response handlers at `0x00e2e54c`, `0x00e2e6f4`, and
`0x00e2e864`, then manually followed the real PPC body beginning at
`0x00270e4c` past Ghidra's shared-save-stub truncation.

The result established three adjacent activity-client callbacks:

- `global_activity_state` -> virtual slot `+0x1ac`;
- `world_globals_state` -> virtual slot `+0x1b0`;
- `join_result` -> virtual slot `+0x1b4`.

The accepted join result persists a structured host/session snapshot and
updates fireteam/current-group/target-group session telemetry before forwarding
the result to the activity-client manager.

### Entity-slot and authority families

Decompiled `0x00e2e31c`. It decodes `0x600` bytes and ORs `0x180` words into
persistent state, proving a three-by-4096-bit mask structure even though the
three member roles are still unknown.

Inspected the claim/purge/reset/query/epoch handlers and the real assembly body
beginning at `0x001d99cc`. The latter tracks authority relative to the current
map slice-set and has a special domain path at index `0x40`.

### Membership and sensor boundary

Rechecked the existing `replicate_membership` path at
`0x00271618 -> 0x00271494`. It is a large selected-account/session snapshot
materializer, not a small peer-list ACK. Rechecked `sensor_auth_update` at
`0x00276300`; the selected-account layer forwards the raw body to the
activity-client interface rather than schema-decoding it there.

## New Ghidra Names

Applied these conservative function names to the local `EBOOT.1.24.elf`
program:

| Address | Name |
| --- | --- |
| `0x0014d034` | `RegisterAndInstantiateSliceSetClientBundles` |
| `0x0014d2f8` | `InstantiateActivitySliceSet` |
| `0x0014d85c` | `DeinstantiateCurrentActivitySliceSet` |
| `0x00270e4c` | `ApplySelectedAccountJoinResult` |
| `0x0012f3a8` | `ActivityClientApplyGlobalActivityState` |
| `0x0012f3e8` | `ActivityClientApplyWorldGlobalsState` |
| `0x0012f428` | `ActivityClientApplyJoinResult` |
| `0x00e2e31c` | `DecodeEntitySlotAllocationMasks` |
| `0x00e2e54c` | `DecodeGlobalActivityState` |
| `0x00e2e6f4` | `DecodeWorldGlobalsState` |
| `0x00e2e864` | `DecodeJoinResult` |

Added evidence/uncertainty plate comments to each of those functions and to the
per-bubble authority routine at `0x001d99cc`.

## Main Conclusions

- World data is locally materialized; the service supplies session, global,
  script, sensor, membership, and entity-authority coherence.
- A successful join result is a structured activity-host/session install, not
  a boolean success response.
- A slice-set identifier selects three groups of local client bundles plus
  facets and sensor classes. Activity and map slice-set indices are distinct.
- The `entity_slots_allocated` body is three 4096-slot bitmaps.
- Bubble authority is maintained relative to the current map slice-set, with a
  broader domain authority case. A bubble transition likely combines local
  slice-set/spawn switching with authority/sensor/membership reconciliation,
  not a full activity relaunch.
- Loading an arbitrary activity requires a coherent activity definition,
  session snapshot, globals, valid initial slice-set and spawn, membership, and
  entity authority. Swapping one Tower fixture identifier is insufficient.

## Caveats and Follow-Up

Several PPC functions are misbounded by Ghidra because calls to common register
save/restore stubs are treated as terminal. No broad function recreation was
attempted; the comments explicitly preserve that caveat.

The next highest-value static target is descriptor recovery for:

- `PTR_DAT_018dee18` (`global_activity_state`);
- `PTR_DAT_018dee1c` (`world_globals_state`);
- `PTR_DAT_018dedd8` (`join_result`);
- `PTR_DAT_018dede4` (`entity_slots_allocated`).

A differential capture of an actual bubble crossing remains the best way to
bind the per-bubble authority/query rows to concrete local slice-set state
changes.
