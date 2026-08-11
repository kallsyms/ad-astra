# 2026-08-11 Ghidra World Struct Annotation

## Scope

Continued the static annotation pass in the local Ghidra program
`EBOOT.1.24.elf`. This pass replaced several exact-size opaque objects and
offset-only notes with named nested structures and applied them to codec and
runtime functions. No `internal/`, `v2/`, command, or other server source was
modified.

The current durable type catalog is `notes/ghidra-world-structs.md`. The
architecture and fixture implications were also folded into:

- `notes/client-world-architecture-static-re.md`;
- `notes/client-world-debug-tripwires.md`;
- `notes/venus-world-loading-fixture-audit.md`;
- `notes/bap-structification-inventory.md`;
- `notes/network-observations.md`;
- `notes/packet-structs/0x08-0x09-selected-account.md`;
- `notes/packet-structs/0x2a-0x2b-director-activity.md`.

## Activity Descriptor Correction

Both the desired-activity and activity goal codecs use the same descriptor
schema pointer, `PTR_DAT_018eb654`. The earlier interpretation of the activity
record as containing a distinct 56-byte descriptor was wrong.

The corrected native layouts are:

```text
ActivityDescriptor52
  +0x00  byte   resolver state
  +0x01  byte   activity type or flags
  +0x02  int16  resolved activity index (-1 observed as sentinel)
  +0x04  byte   unresolved field
  +0x05  byte   activity identifier[40]
  +0x2d  byte   padding[3]
  +0x30  uint32 activity-identifier hash

WorldControllerActivityRecord80
  +0x00  ActivityDescriptor52
  +0x34  byte padding[4]
  +0x38  uint64 field
  +0x40  uint64 field
  +0x48  uint32 field
  +0x4c  byte padding[4]
```

`CopyCurrentActivityIdentifierToDesiredGoalBody` at `0x0035a224` constructs a
schema-default desired-activity value, then copies only descriptor bytes
`+0x05..+0x2c` and the hash at `+0x30`. It leaves resolver bytes `+0x00..+0x04`
at their defaults. The hash default is `0x811c9dc5`, the FNV offset basis.

Practical conclusion: the 40-byte identifier and hash are the portable
activity identity. The leading five bytes are local resolution state and
should not be blindly copied between Tower, Venus, or other activities.

## World Join / Demonware Connection Object

Recovered split entry/body functions and applied exact prototypes:

- `EncodeWorldJoinDataBaseEntry` at `0x0011da9c`;
- `EncodeWorldJoinDataBaseBody` at `0x0011daa4`;
- `DecodeWorldJoinDataBaseEntry` at `0x0011dbc8`;
- `DecodeWorldJoinDataBaseBody` at `0x0011dbd0`.

The native object is:

```text
WorldJoinDataBase60
  +0x00  BdSecurityId8 securityId
  +0x08  DemonwarePeerAddress36 peerAddress
  +0x2c  BdSecurityKey16 securityKey

DemonwarePeerAddress36
  +0x00  DemonwareSockAddrWire6 privateEndpoint
  +0x06  byte privateMetadata[12]
  +0x12  DemonwareSockAddrWire6 publicEndpoint
  +0x18  byte publicMetadata[12]
```

`DemonwareSockAddrWire6` is four IPv4 bytes followed by a little-endian UDP
port. This native layout exactly matches the 60-byte Demonware peer/security
record already found inside peerful `0x2b` capture rows. The formerly
"likely" final key span is statically confirmed as `BdSecurityKey16`.

The schema bitstream begins with an all-zero compression flag and otherwise
encodes security ID (64 bits), security key (128 bits), and peer address
(288 bits). It also describes a fourth optional 18-byte/144-bit legacy or
compatibility address field. The encoder always marks that field absent; the
decoder accepts it into a temporary and discards it.

Practical conclusion: security ID, both NAT endpoints plus their metadata, and
security key form one connection object. Endpoint-only rewrites deliberately
create a hybrid object and should remain diagnostic rather than being mistaken
for generated coherent session state.

## Network Quality Sample

Recovered and typed:

- `ClampNetworkQualitySample` at `0x008b1a78`;
- `EncodeNetworkQualitySampleEntry` at `0x008b1b90`;
- `EncodeNetworkQualitySampleBody` at `0x008b1ba0`;
- `DecodeNetworkQualitySampleEntry` at `0x008b1d84`;
- the decoded field tail beginning at `0x008b1dbc`.

`NetworkQualitySample24` is six fields, with names taken from adjacent debug
strings and ordering/widths proven by the codec:

| Offset | Native field | Bit width |
| ---: | --- | ---: |
| `+0x00` | signed current upstream congestion Kbps, Q10 storage | 14 |
| `+0x04` | current active stream count | 6 |
| `+0x08` | current average latency ms, float | 14 |
| `+0x0c` | current average latency variance ms, float | 11 |
| `+0x10` | current average packet loss percent, float | 9 |
| `+0x14` | current lowest reported packet loss percent, float | 9 |

The clamp bounds upstream congestion to `0..0x2800` integer Kbps before Q10
storage and active streams to `0..38`. The two latency values are converted to
integer bitstream values; the loss floats use bounded nine-bit quantization.

The decode body has an imperfect Ghidra function boundary around an imported
helper call at `0x008b1db8`, so the field-tail annotation is more reliable than
the current single-function decompilation. The assembly and matching encoder
still establish the layout and field order.

## Bubble Transition Masks

The old three-unnamed-word summary type was replaced by:

```text
ActivityBubbleMask65
  +0x00  uint32 bubble bits 0..31
  +0x04  uint32 bubble bits 32..63
  +0x08  uint32 domain bit 0x40
```

`ActivityClientWorldStatePartial` now applies this type to the current and
previous masks at `+0x844` and `+0x850`.

`IsActivityBubbleNewlyActive` at `0x001d8e5c` tests current-set and
previous-clear for the requested byte index. The split helper at
`0x001dadf8/0x001dae00`, named `UpdateNewlyActiveBubbleMaskEntry/Body`, iterates
indices `0..0x40` inclusive and rebuilds the global mask. The pointer at
`0x01a20f3c` is typed and named `g_pNewlyActiveActivityBubbleMask`.

Practical conclusion: index `0x40` is a real domain-wide transition/authority
bit participating beside bubble indices `0..63`. It is not merely padding or
an inferred upper-bound sentinel. A bubble/slice-set fixture can require
ordinary newly-active bubble bits and the domain bit to move coherently.

The two fields in `ActivityClientBubbleRecord8` were then refined to
`dwActivityDefinitionHandle` and `dwBubbleStateDefinitionOffset`.
`ReconcileActivityClientBubbleMapBody` writes the live activity-definition
handle and an offset normalized to that resource's base; the offset targets
the selected bubble-state definition/validity subobject. Host state index `-1`
means no selected state, `0` is accepted, and positive indices reach the
explicit `activity client bubble state > 1 chosen` error. This narrows the
record from a generic handle/offset pair to an installed resource reference.

## Replication Entity Storage

Named the pool globals:

- `g_aReplicationEntityStorage` at `0x01b966a8`;
- `g_adwReplicationEntityStorageAllocated` at `0x01bac6a8`;
- `g_dwReplicationEntityStorageHighWater` at `0x01bac728`.

The pool is exactly 1024 records, followed by a `uint[32]` allocation bitmap.
`ReplicationEntityStorageRecord88` now exposes:

```text
+0x00  byte   entity type
+0x01  int8   lifecycle state
+0x04  int32  object handle
+0x08  uint32 entity-slot handle
+0x0c  uint32 parent entity-slot handle
+0x10  int32  pending state or handle
+0x14  ReplicationChangeMask8 current mask
+0x1c  uint32 change epoch or flags
+0x20  int16  primary payload size
+0x22  int16  secondary payload size
+0x24  void  *primary payload
+0x28  void  *secondary payload
+0x2c  byte   unknown[16]
+0x3c  uint16 unknown
+0x3e  byte   unknown[10]
+0x48  ReplicationChangeMask8 accumulated mask
+0x50  void  *lifecycle auxiliary allocation
+0x54  uint16 flags
```

Annotated functions include:

- `InitializeReplicationEntityRecordStateEntry/Body` at
  `0x008e15f8/0x008e1600`;
- `ReserveReplicationEntityStorageBody` at `0x008e1b24`;
- `InitializeReplicationEntityStorageEntry/Body` at
  `0x008e1cb4/0x008e1cbc`;
- `ProcessReplicationEntityStorageSelectionEntry/Body` at
  `0x008dea28/0x008dea70`.

Lifecycle state uses negative internal values `-4..-1`; states `-3` and `-1`
own the auxiliary allocation and allocation failure forces `-2`. Entering a
nonnegative state regenerates the secondary payload, fills the current change
mask, combines it into the accumulated mask, sets flag bit `2`, follows parent
slot handles to the `0xffffffff` root, and marks the root record dirty.

Initialization asks the entity-type codec for primary/secondary payload sizes,
allocates both payloads, and initializes both dynamic masks. Selection maps an
entity-slot handle to a storage record, validates its object, considers
priority distance to active references, and changes its owner-selection bit.

Practical conclusion: selected-account authority traffic feeds a local typed
entity-component replication system. Coherent slot ownership, parent/root
relationships, epochs, and bubble scope matter even when the wire row does not
directly contain the entity's primary/secondary component payloads.

## Remaining High-Value Annotation Targets

1. Split the two 12-byte metadata regions in `DemonwarePeerAddress36` by
   tracing address comparison, registration, and bdDTLS key-map insertion.
2. Resolve `ActivityDescriptor52 +0x00..+0x04` and the activity record's two
   64-bit values through resolver and equality call sites.
3. Split the referenced bubble-state definition and connect its relative
   offset to durable bubble and slice-set identifiers.
4. Recover the network-quality entry flags/descriptor at `+0x18..+0x1f` and
   only then test whether selected-account kind `0x2d` carries the same sample.
5. Split replication record spans `+0x2c..+0x47` and map both change-mask
   storage modes to entity component serializers.
