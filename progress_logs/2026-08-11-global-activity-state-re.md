# 2026-08-11 Global Activity State Static RE

## Scope

This pass focused on the selected-account kind-`0x01`
`global_activity_state` body currently replayed as a 302-byte Tower blob. No
server implementation source was changed. Work used the PS3 1.24 ELF in the
existing Ghidra project and tracked decrypted captures.

The current synthesized result is in `notes/global-activity-state.md`.

## Complete Schema Decode

Resolved codec chain:

```text
g_GlobalActivityStateSchemaCodec
  wrapper handle 0x80800e76 / root 0x01160b78
  body handle    0x80800b8f / root 0x0118f5ac
  native stride  0x658
```

`tools/decode_bap_schema_bits.py` was extended to consume:

- zero-width schema type 2 as a one-bit bool;
- type 11 as a 32-bit IEEE-754 `real32`;
- type 23 optional schema handles;
- type 41 dynamically selected value schemas;
- fixed scalar arrays and count-limited record arrays;
- nested fixed 16-byte scalar-array values selected dynamically;
- arbitrary nonzero integer biases in diagnostic output;
- selected-account kind/body-length/unique-payload filters.

The Tower command used was:

```sh
python3 tools/decode_bap_schema_bits.py \
  --handle 0x80800b8f \
  --jsonl captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl \
  --selected-account-kind 0x01 \
  --unique-payloads --body-length 302 --max-payloads 1 --max-depth 8
```

It ended at bit `0x970` with zero remaining bits. Comparative 342-, 367-, and
383-byte bodies also decode to the scenario string and leave only zero to six
alignment bits.

A corpus pass covered all 25 tracked `decrypted_bap.jsonl` files; 19 contained
kind-`0x01` bodies. Every decoded `GlobalActivityStateOptionalIndexList204`
count was zero, including every unique body in the large 20260730 capture. The
record's four-byte native layout is schema-derived, but its semantics remain
unobserved.

## Native Layout

The full 302-byte bitstream expands to `GlobalActivityStateDecoded1624`:

```text
+0x000 HostActivityBubbleState84
+0x054 uint32 field54
+0x058 uint32 spawnPointIdentifierHash
+0x05c uint32 field5c
+0x060 GlobalActivityStateTail1528
```

The tail is:

```text
+0x000 valid/padding
+0x004 GlobalActivityStateVariableMap1204
+0x4b8 uint32 map hash/state
+0x4bc bool/padding
+0x4c0 uint64 worldCreationUnixSeconds
+0x4c8 GlobalActivityStateOptionalIndexList204
+0x594 ActivityDescriptor52
+0x5c8 int16 activeActivityIndex
+0x5ca int16 field5ca
+0x5cc int32 field5cc
+0x5d0 char scenarioIdentifier[40]
```

Created/refined Ghidra structures:

- `HostActivityBubbleState84`
- `GlobalActivityStateEntry24`
- `GlobalActivityStateVariableMap1204`
- `GlobalActivityStateOptionalIndexRecord4`
- `GlobalActivityStateOptionalIndexList204`
- `GlobalActivityStateTail1528`
- `GlobalActivityStateDecoded1624`
- `GlobalActivityStateQueueEventPayload1640`
- `ActivityDescriptor52`

The old `SelectedAccountGlobalActivityStateWire302` fake byte-aligned epoch
member was removed; it now correctly represents one packed 302-byte bitstream.

## Bubble-State Consumer

`GetActivityClientHostActivityState` (`0x001da240`) returns activity-client
core `+0x50b0`. `ReconcileActivityClientBubbleMapBody` (`0x001d8470`) compares
the transmitted bubble count at `+0x10` with the resolved activity resource
and iterates the signed selectors at `+0x14`.

Observed behavior:

- `-1`: no selected bubble state;
- `0`: resolve/install the first state definition;
- positive values: rejected by this path;
- count mismatch, out-of-range state, or invalid resource state: fail the
  activity-client install and suppress the later world notification.

The Venus capture proves the selector array can contain holes within the first
`bubbleCount` entries. Connection 2/order 13827 has count 29 and:

```text
0 x 14, -1 x 1, 0 x 4, -1 x 1, 0 x 9, -1 x 35
```

## Variable Map

The capacity-50 map record is:

```text
uint32 keyHash
uint32 selectedValueSchemaHandle
byte valuePayload[16]
```

Observed dynamic value schemas:

- `0x80800004`: bool;
- `0x8080000f`: real32;
- `0x80804376`: nested signed-byte array `[16]`.

Recovered FNV1 names include:

```text
66a8938f action_mock_objective_type
f00beea0 action_mock_objective_parameter
2d5bb36e activity_complete_timer
b3e043b7 allow_idle_controllers
```

The 383-byte `act_cosmo_m0_highway` body contains real32 `0.0` and `1.75`
values. This established that the map is typed activity/script state, not
padding or an activity-handle array.

## Event And Persistent Sinks

Resolved event path:

```text
DecodeGlobalActivityState                    0x00e2e54c
ActivityClientApplyGlobalActivityState       0x0012f3a8
ForwardGlobalActivityStateFromActivityClientManager 0x002fcddc
ApplyDecodedGlobalActivityStateBody          0x0092bfbc
  memcpy 0x658; dispatch event 0x17
GlobalActivityStateQueuePayloadCopyBody      0x0092c77c
GetActivityClientForSimulationAccountBody    0x00336710
ApplyGlobalActivityStateToActivityClientBody 0x001d97d0
  provider virtual slot +0x40
```

The concrete provider implementation remains unresolved. Persistent storage
is nevertheless proven: `GetSelectedAccountGlobalActivityStateTail`
(`0x00273e04`) calls the host-state accessor and returns the same pointer
`+0x60`, exactly the tail boundary.

## Active-Activity-Index Sink

`ProcessActivitySlotSetupState` (`0x0033944c`) is the selected-account
activity-slot state-4 handler. For activity role 1 it:

1. requires readiness bit `0x40`;
2. gets `GlobalActivityStateTail1528`;
3. reads `tail +0x5c8` as the active activity index;
4. overwrites the outgoing `ActivityDescriptor52.nResolvedActivityIndex`;
5. calls `BeginSelectedAccountActivityConnection` (`0x0027382c`).

The latter copies the descriptor into a `0x980`-byte request and submits
transport message kind `8`. Missing global state/index or a failed submission
moves role 1 to state `0x15`. This is directly relevant to non-Tower loading:
a replay body with Tower index `1` is not semantically compatible with the
Venus index `184`, Highway index `161`, or cinematic index `162`.

## Timestamp Correction

Tower schema field `root.9.4` starts at bit `0x62f` and is a native u64 Unix
timestamp:

```text
wire bits 0x62f..0x66e
native GlobalActivityStateDecoded1624 +0x520
gold value 0x000000006a27b04e
```

The previous aligned body u32 at `+0xca`, `0xd44f609c`, starts one bit after
the low 32 timestamp bits begin and includes the first bit of the next list
count. It only appears to be a half-second epoch because the following Tower
count is zero. Documentation and Ghidra comments were corrected. Future time
experiments must rewrite the 64 schema bits, not the aligned u32.

## Capture Comparison

| Capture/body | Count | State selectors | `+0x54` | spawn hash | `+0x5c` | variables | index | scenario |
| --- | ---: | --- | ---: | ---: | ---: | ---: | ---: | --- |
| `20260608-231701`, 302 | 5 | `0x5,-1x59` | 24 | empty FNV | `df967705` | 13 | 1 | `city_tower_default1` |
| `20260728-122404`, 342 | 29 | holes at 14 and 19 | 80 | `bac57d4b` | `31a42294` | 14 | 184 | `act_venus_m02_southern_tides` |
| `20260730-222358`, 383 | 22 | `0x22,-1x42` | 113 | `spawn_highway_ch1` | `8fe07299` | 18 | 161 | `act_cosmo_m0_highway` |
| `20260730-222358`, 367 | 4 | `0x4,-1x60` | 25 | empty FNV | `14cda256` | 16 | 162 | `cine_reveal` |

Three fresh June 8 Tower instances had identical `+0x54/+0x58/+0x5c` fields
and different creation timestamps. Those fields are activity/configuration
values, not per-instance randomness in the examined Tower runs.

## Ghidra Annotation

Named or refined functions include:

- `DecodeSchemaU8Body`, `DecodeSchemaS16Body`, `DecodeSchemaU64Body`,
  `DecodeSchemaReal32Body`, and their OPD/thunk entries;
- `DecodeSchemaHandleSelectorBody`;
- `DecodeSimulationQueueEventPayloadBody`;
- `GlobalActivityStateQueuePayloadCtorBody`;
- `GlobalActivityStateQueuePayloadCopyBody`;
- `GetActivityClientForSimulationAccountBody`;
- `ApplyGlobalActivityStateToActivityClientBody`;
- `GetSelectedAccountGlobalActivityStateTail`;
- `ProcessActivitySlotSetupState`;
- `BeginSelectedAccountActivityConnection`.

Overconfident provider names introduced during exploration were replaced with
neutral state-access/registry names before saving the program.

## Addendum: Variable-Map Semantics And Persistent Storage

Continued from the 13-entry Tower versus 14-entry Venus question.

The exact persistent-state method is at `0x001da7b0`, behind the usual PS3
save-register thunk at `0x001da7a8`. It copies `0x658` bytes from the decoded
state argument to activity-client core `+0x50b0`, then writes one to core
`+0x50a8`. It was named and typed as:

```text
StoreGlobalActivityStateInActivityClientThunk  0x001da7a8
StoreGlobalActivityStateInActivityClientBody   0x001da7b0
ActivityClientHasGlobalActivityState           0x001da7a0
```

The unique size, destination, argument shape, and neighboring accessor make
this the exact matching implementation for the provider `+0x40` call at the
end of the event path. The vtable table entry itself has not yet been found,
so comments preserve that distinction.

The activity-client constructor had the same save-register analysis split.
Created and annotated `InitializeActivityClientCoreBody` at `0x001d9f34` and
named its thunk at `0x001d9f2c`. It clears state availability and storage, then
initializes:

```text
core+0x5114  variable count = 0
core+0x5118  50 entries, stride 0x18
entry+0x00   key = 0x811c9dc5
entry+0x04   selected schema handle = -1
entry+0x08   16-byte value payload = zero
```

Tower, Venus, Highway, and `cine_reveal` share the same 12 anonymous bool keys
in the same order. Tower, Highway, and the cinematic have all 12 false. Venus
has only `0x42cf25b4`, `0x8d2661a5`, and `0x3f6557c9` true. Their surrounding
activity-specific variables are much more informative:

- Tower: `allow_idle_controllers = true`;
- Venus: populated `action_mock_objective_type[16]` and
  `action_mock_objective_parameter[16]`;
- Highway: those objective arrays, idle-controller policy,
  `activity_complete_timer = 0.0`, unknown real32 `1.75`, and one unknown
  true bool;
- `cine_reveal`: zeroed objective arrays, `activity_complete_timer = 0.0`,
  and newly resolved `activity_postgame_timer = 0.0` (`0x295eea83`).

This makes the map an activity-script/global-blackboard snapshot, not direct
map geometry or holiday-decoration configuration. A script may still bind a
variable to an object or resource action, so indirect visual effects remain
possible.

Audited every known caller of `GetActivityClientHostActivityState`. They read
the bubble header, fixed prefix fields, or tail active-activity index. No
recognized caller reads map count `core+0x5114` or entries `core+0x5118`, and
the known variable-key constants/names are absent from the EBOOT. A scan for a
generic stride-`0x18` key lookup found unrelated resource-entry containers but
no proven query of this map. The remaining possibilities are a more opaque
reflection/script query layer or client-side retention of server-authoritative
state without ordinary C++ interpretation.

The available QuickTag wordlist did not resolve the 12 anonymous hashes. The
`0x13bde3ae/af/ac` trio is mathematically consistent with one unknown prefix
ending in `0/1/2`, but that is not a preimage proof; names are intentionally
not guessed.

## Addendum: String Provenance, Package Initializers, And Common Flags

Follow-up work established exactly where the readable variable names came
from and separated activity-local initializers from selected-character state.

### `allow_idle_controllers` provenance

The literal is line 154335 of the decompressed wordlist in the local QuickTag
checkout. QuickTag hashes each line using D1's 32-bit FNV1 recurrence:

```text
base  = 0x811c9dc5
prime = 0x01000193
hash  = hash * prime XOR byte
```

The same corpus also contains `action_mock_objective_parameter` (line 95435),
`action_mock_objective_type` (95436), `activity_complete_timer` (105882), and
`activity_postgame_timer` (107450). The wordlist has 4,449,879 lines and
mixes multiple Bungie titles/builds with other strings and natural-language
ngrams. Therefore an exact preimage is a useful name candidate, not by itself
proof that the literal was stored in this D1 build. An ASCII scan of the PS3
1.24 EBOOT and decompressed merged D1 package tags found no literal
`allow_idle_controllers`.

The D1 package data supplies independent confirmation. In
`ps3_investment_globals_012c_5.pkg`, tag `0x80a585a8`, ref/class
`0x8080182e`, the complete 48-byte row is:

```text
00000000: 00000030 00000001 00000008 80800184
00000010: 00000001 80800408 00000000 00000000
00000020: 00000008 808007cb b3e043b7 01000000
```

Its sole record is class `0x808007cb`, key `0xb3e043b7`, bool true. That is
exactly the Tower map's sole activity-specific prefix assignment. The
combination of exact FNV1 preimage, D1-native typed declaration, and capture
agreement makes `allow_idle_controllers` high confidence even though the
literal is absent from the EBOOT/package bytes.

A later raw package hit added another independent check. Startup-global tag
`0x80b1a06d`, ref/class `0x80802951`, contains 52 occurrences of the same
typed bool key, all as:

```text
808007cb b3e043b7 00000000
```

Those assignments sit among gameplay tuning controls; one nearby real32 key
resolves to `ability_recharge_rate_scalar`. The most likely model is layered
defaults plus activity overrides: startup/global rows generally set
`allow_idle_controllers = false`, while Tower's activity row explicitly sets
it true.

### Activity initializer rows

Ref/class `0x8080182e` is a pointer-table container of typed initial variable
assignments. Observed record classes are `0x808007cb` bool, `0x808007ee`
fixed 16-byte array, and `0x808008cc` real32. Extracted rows match captures:

- `0x80a585a8`: Tower idle-controller bool;
- `0x80a585c5`: Venus objective type/parameter arrays;
- `0x80a585cb`: Highway arrays, duplicated idle-controller assignment,
  complete timer `0.0`, unknown real32 `1.75`, and unknown true bool;
- `0x80a585cc`: zero objective arrays and complete/postgame timers `0.0`.

The duplicate key in the Highway row explains why seven declarations become
six unique activity-specific map entries. Another row, `0x80a585aa`, includes
two newly resolved controls: `first_play` (`0x06e8f892`) and
`minimum_seconds_to_respawn_darkness` (`0x11fec628`, real32 `30.0`).

None of the matching activity rows contains any of the shared twelve bool
keys. The selected-account/world service appends those from another state
source.

### Corpus behavior of the twelve common bools

All first eight keys were false in every fully decoded tracked state. The
last four were observed only as `0000`, `1000`, `1011`, or `1111` in order
`42cf25b4,039c3505,8d2661a5,3f6557c9`.

The annotated `captures/ps3/traffic/20260730-222358/` sequence is decisive
about scope: a new Titan remains `0000` through Highway, cinematic, and Tower;
swapping to an older character changes the next Tower state to `1011`; that
value persists across Cosmodrome, Venus, cinematic, Reef, and Mars loads;
further Mars progression then changes Tower to `1111`. The flags are
selected-character/campaign milestones, not destination-local map or
rendering switches.

Provisional names recorded in the current note are deliberately semantic:
`character_story_gate_early`, two intermediate gates that always toggle
together in available captures, and `character_story_gate_late`. The early
gate is Moon-unlock-shaped and the late gate is Mars-progress-shaped, but
neither destination name is a recovered hash preimage.

An exact 4.45-million-line wordlist pass, numeric-family reverse checks,
curated Destiny/story name generation, suffix brute force, all D1 public
manifest ID/JSON fields, and raw package scans did not recover a credible
preimage for any of the twelve. Raw anonymous-hash byte hits in compressed
audio and gear data were rejected as accidental collisions.
