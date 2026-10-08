# Ghidra World, Join, Slice, and Replication Types

This note is the source of truth for named native data types added to the local
Ghidra analysis of `EBOOT.1.24.elf`. These types describe decoded client
objects. They are not direct BAP wire layouts unless a separate packet note
explicitly says so.

The naming policy is conservative:

- a numeric suffix is the proven native size in bytes;
- `Partial` means only the accessed fields and intervening offsets are known;
- opaque nested ranges stay byte arrays until their own serializer or accessors
  prove a layout;
- numeric field names include their native offset and encoded bit width when
  the semantic name is still unknown.

## World-Controller Goal Value Types

`RegisterWorldControllerGoalDataMembersBody` at `0x00910ef8` constructs a
`WorldControllerGoalSchemaRegistry`; its large offsets are member-descriptor
slots. `RegisterWorldControllerGoalDataFieldsBody` at `0x00917cac` separately
registers the decoded value sizes and serializer callbacks below.

| Member ID | Registered name | Ghidra value type | Proven native layout |
| ---: | --- | --- | --- |
| 0 | world-controller-goal-data | `WorldControllerGoalRoot12` | u32 at `+0/+4` encoded as biased 6/9-bit values; byte at `+8` encoded in 8 bits |
| 1 | active-join-controls | `WorldControllerActiveJoinControls7` | seven bytes encoded as 5, 5, 5, 1, 1, 5, and 2 bits |
| 2 | atomic-cascade-join-data | `WorldControllerAtomicCascadeJoinData72` | nested `WorldJoinDataBase60`; u32 fields at `+0x3c/+0x40` encoded in 2 bits; optional i16 at `+0x44` encoded in 11 bits |
| 3 | activity-host | `WorldControllerActivityHost32` | 64-bit fields at `+0/+8`; u32 at `+0x10/+0x14`; u16 at `+0x18` |
| 4 | orbit | `WorldControllerOrbit4` | descriptor-driven opaque 4-byte value |
| 5 | desired-activity | `WorldControllerDesiredActivity68` | nested `ActivityDescriptor52`; 3-bit count at `+0x34`; up to six optional 11-bit i16 identifiers at `+0x38` |
| 6 | desired-roster-join-activity | `WorldControllerDesiredRosterJoinActivity2` | optional 11-bit i16 identifier |
| 7 | activity-start-status | `WorldControllerActivityStartStatus12` | optional 11-bit i16 at `+0`; u32 fields at `+4/+8` encoded in 8/20 bits |
| 8 | activity | `WorldControllerActivityRecord80` | shared nested `ActivityDescriptor52`; four-byte native gap at `+0x34`; 64-bit values at `+0x38/+0x40`; u32 at `+0x48` |
| 9 | user-join-controls | `WorldControllerUserJoinControls2` | 2-bit byte and boolean |
| 10 | desired-join-controls | `WorldControllerDesiredJoinControls4` | four bytes encoded as 5, 2, 5, and 1 bits |
| 11 | language | `WorldControllerLanguage4` | u32 encoded in 4 bits |
| 12 | countdown-timer | `WorldControllerCountdownTimer28` | u32 fields at `+0/+4/+8/+0xc` encoded in 6/6/biased-2/biased-6 bits; 64-bit value at `+0x10`; boolean at `+0x18` |
| 13, 14 | requested/accepted remote-join-data | `WorldControllerRemoteJoinData96` | four u32 selectors at `+0/+4/+8/+0xc`; byte flags at `+0x10..+0x13`; 64-bit ID at `+0x18`; nested `WorldJoinDataBase60` at `+0x20`; packed selectors at `+0x5c..+0x5f` |
| 15 | remote-join-result | `WorldControllerRemoteJoinResult16` | 64-bit ID at `+0`; 5-bit result byte at `+8` |
| 16, 18 | matchmaking-host-selected / abort-requested | `WorldControllerBoolean1` | boolean |
| 17 | matchmaking-messaging | `WorldControllerMatchmakingMessaging12` | three u32 fields encoded in 4, 4, and 20 bits |
| 19 | session-disband-reason | `WorldControllerSessionDisbandReason4` | u32 encoded in 6 bits |
| 20 | matchmaking-progress | `WorldControllerMatchmakingProgress16` | four u32 fields encoded in 3, 5, 5, and 8 bits |
| 21 | initial-slice-set-status | `WorldControllerInitialSliceSetStatus12` | three u32 fields encoded in 7, 3, and 20 bits |
| 22 | network_quality | `WorldControllerNetworkQuality644` | 20 `WorldControllerNetworkQualityEntry32` records, each nesting `NetworkQualitySample24` and `NetworkQualityDescriptorValue4`, followed by a 20-bit active mask at `+0x280` |

`SchemaBitWriterPartial44` names the common writer fields used by all these
encoders: total bit count at `+0x1c`, 64-bit accumulator at `+0x20`, and
buffered-bit count at `+0x28`. The 21 statically recovered encoder bodies now
take `SchemaBitWriterPartial44 *` and the corresponding value-type pointer, so
their decompilation resolves direct field accesses instead of pointer
arithmetic.

`WorldControllerGoalSchemaRegistry` is exactly `0x1d4c` bytes. It names all
23 descriptor slots, schema context at `+0x1ce8`, and the 23-entry
member-descriptor pointer table at `+0x1cf0`. The enum
`WorldControllerGoalMemberId` records IDs 0 through 22.

### Shared join, activity, and network-quality records

`WorldJoinDataBase60` is no longer opaque. The entry/body pairs at
`0x0011da9c/0x0011daa4` and `0x0011dbc8/0x0011dbd0` encode and decode this
exact native object:

```text
WorldJoinDataBase60
  +0x00  BdSecurityId8
  +0x08  DemonwarePeerAddress36
  +0x2c  BdSecurityKey16

DemonwarePeerAddress36
  +0x00  DemonwareSockAddrWire6 private endpoint
  +0x06  byte private metadata[12]
  +0x12  DemonwareSockAddrWire6 public endpoint
  +0x18  byte public metadata[12]
```

Each six-byte socket address is four IPv4 octets followed by a little-endian
UDP port. This is the same native 60-byte layout found in captured `0x2b`
Demonware peer/security records: security ID, private endpoint/metadata,
public endpoint/metadata, and 16-byte security key. The schema-bitstream wire
order is security ID (64 bits), security key (128 bits), then peer address
(288 bits), preceded by an all-zero compression bit. A fourth optional
144-bit legacy/compatibility address field exists in the codec, but this
encoder always marks it absent and the decoder discards it into a temporary.

`ActivityDescriptor52` is shared by both desired-activity and activity:

```text
+0x00  byte   resolver state
+0x01  byte   activity type or flags
+0x02  int16  resolved activity index; -1 is an observed sentinel
+0x04  int8   checkpoint ordinal in the activity node; -1 selects fresh start
+0x05  byte   activity identifier[40]
+0x2d  byte   padding[3]
+0x30  uint32 activity-identifier hash
```

`CopyCurrentActivityIdentifierToDesiredGoalBody` at `0x0035a224` constructs a
schema-default desired value, then copies only the 40 identifier bytes and
the hash. It deliberately does not copy bytes `+0x00..+0x04`. The durable
activity identity is therefore separate from client-local resolver state.
The default hash is `0x811c9dc5`, the FNV offset basis, which supports the
conservative hash name. The activity record has the same 52-byte descriptor
followed by four bytes of native padding; there is no separate 56-byte
descriptor type.

`NetworkQualitySample24` has six exact fields, recovered from its debug names,
clamp routine at `0x008b1a78`, and encoder at `0x008b1ba0`:

| Offset | Field | Encoded width |
| ---: | --- | ---: |
| `+0x00` | current upstream congestion, integer Kbps in Q10 storage | 14 bits |
| `+0x04` | current active stream count | 6 bits |
| `+0x08` | current average latency in ms | 14 bits |
| `+0x0c` | current average latency variance in ms | 11 bits |
| `+0x10` | current average packet loss percent | 9 bits |
| `+0x14` | current lowest reported packet loss percent | 9 bits |

The clamp bounds upstream congestion to `0..0x2800` Kbps before Q10 scaling
and active streams to `0..38`. The remaining four native values are floats;
latency values are integer-quantized for the bitstream and the loss values use
bounded nine-bit quantization. `WorldControllerNetworkQuality644` contains 20
32-byte entries and a low-20-bit active-entry mask at `+0x280`.

## Activity Resource and World-Transition Types

| Type | Important proven fields |
| --- | --- |
| `ActivityIdentity40` | active byte at `+0` and the complete 0x28-byte identity compared at transition completion |
| `ActivityResourceRecordPartial` | `ActivityIdentity40 identity` at `+0`; request handle/state at `+0x290`, where `-1` is idle |
| `ActivityResourceManagerPartial` | current record pointer at `+4` |
| `WorldControllerTransitionManagerPartial` | phase flags at `+0x522`; shell-precache selector at `+0x530`; release handle/tick counter at `+0x568/+0x570`; transition parameter at `+0x5f8`; requested identity at `+0x600`; copied activity values at `+0x628/+0x630`; phase/result words at `+0x660/+0x668/+0x670` |
| `WorldControllerStateManagerPartial` | 38 state-handler pointers at `+0x80`; current stage at `+0x118`; requested stage at `+0x128`; error code at `+0x12c`. Old Ghidra name `dwTransitionTimestamp` is stale; see `client-error-codes.md`. |
| `HostActivityBubbleState84` | state flags/unknowns through `+0x0f`, bubble count at `+0x10`, 64 signed per-bubble state selectors at `+0x14` |
| `GlobalActivityStateEntry24` | variable-key FNV1 at `+0`, selected value-schema handle at `+4`, 16-byte native value union at `+8` |
| `GlobalActivityStateVariableMap1204` | count at `+0`, 50 `GlobalActivityStateEntry24` records at `+4` |
| `GlobalActivityStateOptionalIndexList204` | count at `+0`, 50 four-byte optional index/selector records at `+4` |
| `GlobalActivityStateTail1528` | typed variable map, creation time, optional-index list, descriptor, active activity index, and scenario identifier |

Ghidra applies `ActivityResourceManagerPartial` to
`g_activity_resource_manager` at `0x01a27690`. It also types
`GetActivityResourceManager`, `HasActiveActivityResource`, and
`IsActivityResourceRequestInFlight`.

`GetWorldControllerStateManager` at `0x00340194` returns
`WorldControllerStateManagerPartial *`; its backing pointer at `0x01abc89c`
is typed accordingly. This makes `TransitionWorldControllerState` at
`0x00355d54` show named current-stage, handler-table, timestamp, and error
fields.

`WorldControllerTransitionPhaseFlag` records the proven flag meanings:
`0x40/0x80` activity preload, `0x400/0x800` resource release, and
`0x1000/0x2000` patchable-package unregistration.

## Bubble and Slice-Set Types

| Type | Important proven fields |
| --- | --- |
| `HostActivityBubbleState64Partial` | bubble count at `+0x10`; signed state-index byte for each of at most 64 bubbles at `+0x14` |
| `ActivityClientCorePartial` | host activity state at client-core `+0x50b0` |
| `ActivityClientBubbleRecord8` | activity-definition handle and activity-resource-relative offset of the selected bubble-state definition/validity subobject |
| `ActivityBubbleMask65` | bits for bubbles `0..31` at `+0`, bubbles `32..63` at `+4`, and the domain-wide index `0x40` at `+8` |
| `ActivityClientWorldStatePartial` | client-core pointer at `+8`; installed flag at `+0x10`; activity handle at `+0x14`; bubble count at `+0x640`; 64 records at `+0x644`; current/previous `ActivityBubbleMask65` values at `+0x844/+0x850`; caller context at `+0xb70` |
| `ActivitySliceStatePartial` | current slice-set index at `+0x110c`; registered/allowed set state at `+0x1114`; failure-set state at `+0x1194` |
| `ActivitySliceTransitionContextPartial` | pointer to `ActivitySliceStatePartial` at `+4` |
| `InitialSliceSetLoadStatePartial` | selected initial slice-set index at `+4` |

The prototypes on `ValidateAndInstallActivityClientBubbleState` /
`ReconcileActivityClientBubbleMapBody` and `TransitionActivitySliceSet` /
`LoadOrUnloadSliceDefinitionBody` use these types. As a result, the
decompiler now shows which validation branch clears
`dwActivityHandle/dwInstalledBubbleCount`, which host state-index byte is
selected, and which slice fields are queried or marked failed.

The 64-entry limit is supported by the installed table range
`+0x644..+0x843` (64 records of eight bytes). `IsActivityBubbleNewlyActive` at
`0x001d8e5c` tests whether a requested index is set in the current mask and
clear in the previous mask. `UpdateNewlyActiveBubbleMaskBody` at `0x001dae00`
iterates indices `0..0x40` inclusive and rebuilds the global mask now named
`g_pNewlyActiveActivityBubbleMask` at `0x01a20f3c`. This proves that `0x40` is
a real domain-wide authority scope in the same transition mechanism, not just
an inferred sentinel.

The installed bubble record is also exact enough to name. During reconciliation
the client writes the live activity-definition handle and computes the second
word relative to that activity resource's normalized base. The target is the
selected bubble-state definition/validity subobject. A host state-index byte of
`-1` means no selected state, `0` selects the only accepted state here, and
positive values are rejected with `activity client bubble state > 1 chosen`.

## Replication Types

`ReplicationViewStatePartial96` gives names to the validator fields used by
`ValidateReplicationViewState` / `ReconcileReplicationViewStateBody`:

| Offset | Field |
| ---: | --- |
| `+0x0c` | session/transport pointer |
| `+0x24` | replication sink pointer |
| `+0x28` | `ReplicationViewFailureState` |
| `+0x2c/+0x30` | current phase and view ID |
| `+0x3c/+0x40` | requested phase and view ID |
| `+0x44` | expected-signature-present byte |
| `+0x45` | 16-byte expected view signature |
| `+0x5c/+0x5d` | high/full and ordinary replication-ready bytes |

The known failure values are 4 (reset transition), 5 (phase/view transition),
9 (signature mismatch), and 10 (transport/client readiness failure).

`ReplicationEntityStorageRecord88` captures the proven pool stride `0x58` and
now exposes the fields used by allocation, initialization, lifecycle changes,
and selection:

```text
+0x00  byte   entity type
+0x01  int8   lifecycle state
+0x04  int32  object handle
+0x08  uint32 entity-slot handle
+0x0c  uint32 parent entity-slot handle
+0x10  int32  pending state or handle
+0x14  ReplicationChangeMask8 current change mask
+0x1c  uint32 change epoch or flags
+0x20  int16  primary payload size
+0x22  int16  secondary payload size
+0x24  void  *primary payload
+0x28  void  *secondary payload
+0x2c  byte   unknown[16]
+0x3c  uint16 field
+0x3e  byte   unknown[10]
+0x48  ReplicationChangeMask8 accumulated change mask
+0x50  void  *lifecycle auxiliary allocation
+0x54  uint16 flags
```

The pool is named `g_aReplicationEntityStorage` at `0x01b966a8`; its 1024-bit
allocation map is `g_adwReplicationEntityStorageAllocated` at `0x01bac6a8`,
and its high-water value is `g_dwReplicationEntityStorageHighWater` at
`0x01bac728`. Lifecycle states include negative internal states `-4..-1`;
states `-3` and `-1` own the auxiliary pointer, while allocation failure forces
state `-2`. Entering a nonnegative state regenerates the secondary payload,
fills and accumulates the change masks, sets flag bit `2`, walks parent slot
handles to the `0xffffffff` root, and marks that root storage record dirty.

`InitializeReplicationEntityStorageBody` at `0x008e1cbc` allocates codec-sized
primary and secondary payloads and initializes both dynamic change masks.
`ProcessReplicationEntityStorageSelectionBody` at `0x008dea70` maps an entity
slot to its storage record, validates the object, computes priority against
active references, and sets or clears its owner-selection bit. These are
runtime replication records rather than direct selected-account wire rows,
but they explain how decoded authority/entity-slot state becomes per-entity
payload work.

## Synchronized State Blobs

`SelectedAccountGlobalActivityStateWire302` names the exact Tower wire-body
boundary. It is deliberately one `byte[302]`: the body is a generated-schema
bitstream, not a byte-aligned C structure. The earlier apparent member at
aligned `+0xca` was a misleading view across a bit boundary.

```text
+0x000  byte packedSchemaBits[302]
```

For the active `tower-solo-gold` body, schema field `root.9.4` starts at bit
`0x62f` and decodes to u64 `0x6a27b04e`, a worldserver-time Unix snapshot in
seconds. Aligned bytes `+0xca..+0xcd` are the low value shifted left one bit
plus the first bit of the next field; they happen to read `0xd44f609c` when
the following list count is zero. See `notes/global-activity-state.md` for the
complete `0x970`-bit Tower decode and comparative activity bodies.

`GeneratedSchemaCodec16` names the four-word live generated-codec object:

```text
+0x00  uint32 root schema handle
+0x04  pointer to static descriptor
+0x08  pointer to runtime codec state
+0x0c  pointer to registry or context
```

The type is applied at `g_GlobalActivityStateSchemaCodec` (`0x01aabec0`). A
read-only live PINE snapshot contained root handle `0x80800e76`, static
descriptor `0x01160b38`, runtime state `0x01bd3028`, and context
`0x018e08f8`. Resolving the root reaches `GlobalActivityStateSchemaWrapper`
at `0x01160b78`, whose nested handle `0x80800b8f` resolves to
`GlobalActivityStateSchemaBody` at `0x0118f5ac`. The resolved body stride is
exactly `0x658`, independently matching the native destination size.

`GlobalActivityStateDecoded1624` is now laid out exactly from the complete
schema tree:

| Offset | Field |
| ---: | --- |
| `+0x000` | `HostActivityBubbleState84` |
| `+0x054` | unknown biased 10-bit activity-specific field, native u32 |
| `+0x058` | spawn-point identifier FNV1 hash |
| `+0x05c` | unknown activity-specific u32/hash |
| `+0x060` | `GlobalActivityStateTail1528` |

The tail contains `GlobalActivityStateVariableMap1204`, a
`GlobalActivityStateOptionalIndexList204`, `ActivityDescriptor52`, the active
activity index, the server worldserver-time snapshot, and a 40-byte scenario
identifier. The variable map is capacity 50; every
`GlobalActivityStateEntry24` is `{key hash, selected schema handle, 16-byte
native value union}`. Captures prove bool (`0x80800004`), real32
(`0x8080000f`), and signed-byte-array (`0x80804376`) values. The total native
object remains `0x658`.

`GlobalActivityStateTail1528 +0x4c0` is named
`qwWorldserverTimeSecondsSince1970` in Ghidra. Related-build generated types
consistently use `worldserver_time/seconds_since_1970` for the analogous
activity-host value. D1 capture timing proves it is sampled close to fresh
instance creation, not that its semantic type is creation time.

The concrete forwarding chain is also named. The global activity-client
interface pointer at `0x01897c44` resolves to object `0x01ab9d7c` and vtable
`0x013e7cf0`; slot `+0x1ac` points through OPD `0x01854100` to
`ForwardGlobalActivityStateFromActivityClientManager` (`0x002fcddc`). That
calls `ApplyDecodedGlobalActivityStateBody` (`0x0092bfbc`), which copies the
full `0x658` object and dispatches activity-client event `0x17` through
`DispatchActivityClientEventBody` (`0x0027d74c`). Event `0x17` is decoded by
`GlobalActivityStateQueuePayloadCtorBody` (`0x0104ad38`); its consumer
`GlobalActivityStateQueuePayloadCopyBody` (`0x0092c77c`) maps the simulation
account to an activity client and passes the state at event `+0x10` to
`ApplyGlobalActivityStateToActivityClientBody` (`0x001d97d0`). That function
enters the state-provider access scope and invokes provider virtual slot
`+0x40` with the complete object.

The exact matching storage body is
`StoreGlobalActivityStateInActivityClientBody` (`0x001da7b0`). It performs
`memcpy(core+0x50b0, state, 0x658)` and sets core `+0x50a8` to one.
`InitializeActivityClientCoreBody` (`0x001d9f34`) initializes the same region,
including map count at core `+0x5114` and 50 `GlobalActivityStateEntry24`
records at `+0x5118`, stride `0x18`. Its thunk is at `0x001d9f2c`.

Persistent storage is independently confirmed. `GetActivityClientHostActivityState`
at `0x001da240` returns activity-client core `+0x50b0`, and
`GetSelectedAccountGlobalActivityStateTail` at `0x00273e04` returns that
pointer `+0x60`. Thus the host bubble header and the global tail are one
contiguous installed object. The direct vtable-table link to the matching
storage body remains unresolved, but its copy size, destination, signature,
and neighboring activity-client accessors are exact.

An accessor/call-site audit found no ordinary native reader of map count
`core+0x5114` or entries `core+0x5118`. Known callers consume bubble state,
fixed prefix fields, or the active activity index. Known key constants also do
not occur in the EBOOT. Keep the structure typed as a generic activity-variable
map; do not name its anonymous bools as rendering or decoration flags without
an activity-script/resource binding.

Two direct field sinks are proven. `ReconcileActivityClientBubbleMapBody`
(`0x001d8470`) validates the leading bubble count/state selectors against the
resolved activity resource. `ProcessActivitySlotSetupState` (`0x0033944c`)
reads tail `+0x5c8` as the active activity index, overwrites the outgoing
`ActivityDescriptor52` index for activity role 1, and passes it to
`BeginSelectedAccountActivityConnection` (`0x0027382c`). Missing state/index
or submission failure moves the slot to state `0x15`.

The shared decoder path is named down to its generated scalar operations:
`DecodeSchemaObjectBody` (`0x00278d74`) traverses fields through
`TraverseSchemaFieldsForDecode` (`0x00277dec`), with named bool, u8, s16,
biased-u32, u64, real32, type-24 dispatch, dynamic-field, handle-selector, and
MSB-first bit-reader bodies. `DecodeSchemaReal32Body` is at `0x00e44a04` and
`DecodeSchemaHandleSelectorBody` is at `0x00e451a0`.
The dynamic selector codec at `g_DynamicSchemaSelectorCodec` (`0x01bc9128`)
uses live root handle `0x80800046`. These names make it possible to continue
from schema metadata rather than treating the 302-byte replay row as an
undifferentiated blob.

`WorldGlobalsStateDecoded76` names the exact 76-byte decoded object forwarded
through `ActivityClientApplyWorldGlobalsState` at `0x0012f3e8`. Its fields
remain opaque, but the native boundary and bridge type are no longer implicit
stack offsets.

The existing membership types were corrected and applied to a continuation
body at `0x0027149c`:

```text
BapReplicatedMembershipDecoded20536 (0x5038)
  +0x0000  BapMembershipHeader8
  +0x0008  BapMembershipGroupRecord[20]    // stride 0x250
  +0x2e48  BapMembershipMemberRecord[40]   // stride 0xd8
  +0x5008  byte tail[0x30]
```

There is no `0x20` inter-array field. The old claim was arithmetically
incompatible with `0x5038`; the decoder stack proves that the member array
starts immediately at `+0x2e48`. The typed decompilation directly names the
five initialized fields in every group record and the initialized `+0x4c`
word in every member record. Header `+4` is compared with the persistent
object's extracted value and is conservatively named
`dwRevisionOrGeneration`.

## Selected-Account Debug Command

`SelectedAccountDebugCommand528` captures the exact `0x210`-byte native
command copied and schema-serialized by
`SerializeAndSendSelectedAccountDebugCommand` at `0x00274c60`. The wrapper
at `0x00274c58` is named `SendSelectedAccountProcessDebugCommand`, and both
prototypes use the command type. Its internal fields remain opaque; the exact
size and selected-account message kind `0x21` are proven.

## Remaining Struct Work

The best next refinements are:

1. split the two 12-byte metadata spans inside `DemonwarePeerAddress36`;
2. resolve the remaining `ActivityDescriptor52` control bytes and the two
   64-bit activity-record values;
3. split the referenced bubble-state definition and connect its definition
   offset to durable bubble/slice-set identifiers;
4. recover `NetworkQualityDescriptorValue4` and the entry flags at
   `WorldControllerNetworkQualityEntry32 +0x18`;
5. split the still-unknown replication-record spans and map change-mask storage
   modes to their serialized entity component schemas.
