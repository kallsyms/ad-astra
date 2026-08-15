# 2026-08-12 Newer Bungie Type-Dump Audit

## Scope

Audited `resources/types/types_6-28.json` and
`resources/types/types2_6-28.json` as cross-title evidence for the ongoing D1
activity/world reverse engineering. No server implementation source was
modified.

## Work Performed

- Established that method, enum-name, and enum-value hashes use Bungie's
  32-bit FNV1 algorithm.
- Indexed 8,477 unique explicit hash/name pairs.
- Searched D1 notes, the 1.24 EBOOT, and tracked decrypted PS3 traffic for
  matching hashes.
- Audited the flattened method layouts around activity-host startup, activity
  validation/start, worldserver data, bubble changes, activity actions, and
  unlock pushes.
- Audited the persisted account, character, and universe layouts for time,
  authority, unlock, and activity-history ownership.
- Cataloged related debug failure/latency/crash, time-cheat, activity-complete,
  enter-orbit, and insertion-point-reset methods; their method hashes do not
  occur bytewise in the D1 EBOOT.
- Added `tools/query_bungie_types.py` and documented it in `tools/README.md`.

## D1 Matches

- `0xa6ada445 = black_market` names a hash already used by D1 Director compound
  expression 35, whose step maps to runtime unlock ID `0x0b08`.
- `0xb08353a0 = weapon_charge_time` occurs in the D1 EBOOT beside
  `0x7aa347dd = weapon_charge_fraction`. Added four Ghidra labels covering the
  default/schema-key copies at `0x0120c1f8..0x0120c220`.
- D1 selected-account client `incident` bodies contain bit-packed repeated
  class/gender/race triplets. Frame order 15553 of the 20260730 capture has two
  `titan`, `male`, `exo` triplets.
- The related `activity_host_incident` contract names account/character IDs,
  base and specialization incident definitions, whitelisted buckets, player
  audiences, and an optional ISAT version, giving candidate regions for the
  remaining D1 kind-`0x12` fields.
- None of the unresolved D1 global-activity-state variable keys or activity-
  specific prefix hashes matched the dump's explicit names or derived field
  paths.

## Structural Results

The related build's activity startup settings separately encode selected and
actual activity indices, insertion point, initial slice-set name, initial
spawn-point name, activity reference, destination, overlay, mode, and
matchmaking pool. The startup response returns worldserver time, initial phase
name, destination overlay, and whether the phase bubble supplies the spawn.

`activity_client_notify_bubble_change` reports exactly one 32-bit current-
bubble string hash. `activity_execute_activity_actions` selects up to 1,024
data-driven activity actions with a bitset and returns a success bitset.
`activity_host_push_unlock_data` carries indexed tri-state unlock values.

The repeated `worldserver_time` naming and persisted universe `global_time`
show that the D1 u64 field previously called world-creation time is better
modeled as a worldserver-time snapshot. Capture timing still establishes that
fresh D1 Tower states sample it near creation.

## Ghidra Changes

- Added labels for `weapon_charge_fraction` and `weapon_charge_time` hashes.
- Added provenance comments to those four labeled D1 table entries.
- Created `GlobalActivityStateValueSchemaHandle` and applied it to
  `GlobalActivityStateEntry24.valueSchemaHandle`.
- Renamed `GlobalActivityStateTail1528.qwWorldCreationUnixSeconds` to
  `qwWorldserverTimeSecondsSince1970`.

The durable current interpretation is documented in
`notes/newer-bungie-types-cross-title-re.md` and linked from the relevant
world-state/time/activity notes.
