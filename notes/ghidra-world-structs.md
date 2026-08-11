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
| 8 | activity | `WorldControllerActivityRecord80` | nested `ActivityDescriptor56`; 64-bit values at `+0x38/+0x40`; u32 at `+0x48` |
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

## Activity Resource and World-Transition Types

| Type | Important proven fields |
| --- | --- |
| `ActivityIdentity40` | active byte at `+0` and the complete 0x28-byte identity compared at transition completion |
| `ActivityResourceRecordPartial` | `ActivityIdentity40 identity` at `+0`; request handle/state at `+0x290`, where `-1` is idle |
| `ActivityResourceManagerPartial` | current record pointer at `+4` |
| `WorldControllerTransitionManagerPartial` | phase flags at `+0x522`; shell-precache selector at `+0x530`; release handle/tick counter at `+0x568/+0x570`; transition parameter at `+0x5f8`; requested identity at `+0x600`; copied activity values at `+0x628/+0x630`; phase/result words at `+0x660/+0x668/+0x670` |
| `WorldControllerStateManagerPartial` | 38 state-handler pointers at `+0x80`; current stage at `+0x118`; transition timestamp at `+0x128`; error code at `+0x12c` |
| `GlobalActivityStateEntry24` | sentinel/hash at `+0`, activity handle initialized to `-1` at `+4`, four u32 state words at `+8` |
| `GlobalActivityStateEntries1200` | 50 `GlobalActivityStateEntry24` records |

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
| `ActivityClientBubbleRecord8` | activity/resource handle and definition-relative offset |
| `ActivityClientBubbleSummary12` | three still-unnamed u32 values; initialized to `-1` and copied current-to-previous |
| `ActivityClientWorldStatePartial` | client-core pointer at `+8`; installed flag at `+0x10`; activity handle at `+0x14`; bubble count at `+0x640`; 64 records at `+0x644`; current/previous summaries at `+0x844/+0x850`; caller context at `+0xb70` |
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
`+0x644..+0x843` (64 records of eight bytes) and the separate domain sentinel
`0x40`. The exact semantic names of the two u32 values in each bubble record
remain conservative.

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

`ReplicationEntityStorageRecord88` captures the proven pool stride
`0x58`. Ghidra applies an array of 1024 records at `0x01b966a8`, ending
exactly where the 1024-bit allocation mask begins at `0x01bac6a8`. The
allocation mask is typed as `uint[32]`, and the high-water metric at
`0x01bac728` as `uint`. The record contents remain opaque pending field
accessor recovery.

## Synchronized State Blobs

`GlobalActivityStateDecoded1624` replaces the earlier approximate
`0x5f0` description with the exact decoder stack object:

| Offset | Field |
| ---: | --- |
| `+0x000` | `0x68`-byte header/globals region |
| `+0x068` | 50 `GlobalActivityStateEntry24` records |
| `+0x518` | `0x140`-byte tail |

The total is `0x658`. Typing the activity-client bridge at `0x0012f3a8`
propagates this type back into `DecodeGlobalActivityState` at
`0x00e2e54c`, so its initialization loop now resolves
`aEntries[i].dwHashSentinel`.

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

1. recover the fields inside `WorldJoinDataBase60`, shared by atomic-cascade
   and remote-join values;
2. recover `ActivityDescriptor52` and `ActivityDescriptor56` from their
   descriptor tables and copy/compare call sites;
3. name the three `ActivityClientBubbleSummary12` fields by tracing their
   producers;
4. recover the first `0x18` bytes of
   `WorldControllerNetworkQualityEntry32`;
5. recover the `0x58` replication entity-storage record.
