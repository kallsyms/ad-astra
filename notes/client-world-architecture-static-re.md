# Client World Architecture: Static RE

This note records the current static understanding of the Destiny 1 v1.24 PS3
client's activity join, world-controller, slice-set, bubble, and replication
paths. The primary binary is `.d1/ps3-capture/EBOOT.1.24.elf`, loaded in the
local Ghidra project as `EBOOT.1.24.elf`.

The address evidence below is for that exact v1.24 ELF. This is static evidence;
packet-field interpretations that still need a capture or runtime check are
called out as inference.

## Executive Model

The client does not appear to receive a remotely streamed map from a "world
server." World content, activity definitions, slice-set definitions, client
blueprints, facets, sensors, physics, and spawn data are local package content.
The service side supplies the control plane that makes those local definitions
coherent:

1. Director/launch traffic selects an activity and establishes the launch.
2. A direct handoff supplies the activity BAP endpoint and service token.
3. Selected-account activity messages install global activity state, world
   globals, the join result/session snapshot, membership, sensors, incidents,
   script state, and replication/authority state.
4. The world controller resolves the chosen local activity and initial
   slice-set, instantiates the required client bundles and sensor classes, then
   proceeds through physics join into the world.
5. Within a world, slice-set/bubble changes reuse the activity session while
   changing locally instantiated content and reconciling per-bubble entity-slot
   authority.

This makes "load Venus" more than substituting an activity hash or replaying a
Tower join. The activity definition, initial slice-set, world globals, join
session, membership/transport state, and entity authority state must agree.

## Layered Join Path

The current packet and static evidence supports this sequence:

```text
Director/activity selection
  outer BAP 0x2a/0x2b launch bootstrap
        |
        v
activity handoff
  direct 0x10/0x11 -> activity BAP endpoint/token (normally :30001 locally)
        |
        v
activity selected-account control plane
  0x08 requests / 0x09 responses
  global_activity_state + world_globals_state + join_result
  membership + sensors + entity-slot authority + scripts/incidents
        |
        v
activity-client manager callbacks
        |
        v
world_controller setup state machine
  session creation -> matchmaking -> host setup -> world transition
        |
        v
initial slice-set materialization
  local definitions -> three bundle lists -> facets/sensors -> physics join
        |
        v
activity:in_world
  optional peer/world-UDP branch plus ongoing BAP control traffic
```

Relevant existing packet notes are:

- `notes/packet-structs/0x2a-0x2b-director-activity.md`
- `notes/packet-structs/0x10-0x11-activity-handoff.md`
- `notes/packet-structs/0x08-0x09-selected-account.md`
- `notes/packet-structs/0x12c-0x12d-activity-state.md`
- `notes/selected-account-activity-messages.md`

The `0x12d` activity-state response can describe world-UDP peers and tokens, but
the successful solo/no-peer Tower branch shows that peerful world UDP is not a
universal prerequisite. Activity BAP remains important in both branches.

The real v1.24 direct activity-state codec is now identified. `0x12c` is an
exact 40-byte client report. `DecodeBapActivityState12d` at `0x00478b80`
accepts two server variants after common 16/8/report40/16/8/16-byte blocks:

- mode `4`: a 16-bit prefix, mode `4`, one 32-bit world-IP word, and a final
  32-bit UDP token/cookie; 116 wire bytes total;
- mode `16`: the prefix, mode `16`, eight 16-bit values, and the final 32-bit
  word; 128 wire bytes total.

Captured raw bytes `0x0c020004` are therefore prefix `0x0c02` plus mode `4`,
not one opaque marker. `HandleBapActivityState12d` at `0x005b45a0` forwards all
common blocks and the mode-specific union into the activity/world subsystem.
This makes the world-UDP service a peer/session-state consumer: replacing only
its endpoint IP does not replace the associated session blocks or token.

The apply helper maintains a 38-slot table of `0x6c`-byte activity-state
records with an active mask at table offset `+0x1008`. It looks records up by a
full 36-byte key copied from the report span and stores the final/token word,
five mode/control words, the first eight bytes of two common blocks, and the remaining
8/8/16-byte common blocks. In other words, the world-facing service is a keyed
peer/activity-state registry, not a stateless UDP reflector. A locally valid
mode-4 row must make its key, common state blocks, endpoint, mode, and token
coherent together.

Capture comparison proves that the 40-byte report embedded in each checked
`0x12d` is byte-for-byte a client `0x12c` report. The registry's 36-byte lookup
key is report bytes `[2:38]`; the final report `u16` is outside that key and is
always `2` in the 23 tracked reports. The world service therefore distributes
client-published peer/activity records with server-added state and UDP routing
material. That is much narrower and more concrete than treating `0x12d` as a
general "load world" packet.

The inverse handle path resolves the table slot's key against up to 38 live
activity-client objects, using a matching 36-byte field at client offset
`+0x1bcc`, then reaches the per-client connection object at `+0x1b98`. This is
the missing architectural link between `0x12d` and `NO CONNECTION`: successful
wire decoding/table insertion is insufficient unless the wrapped report key
maps to a locally instantiated activity-client connection.

The world-controller join goals also carry a now-typed 60-byte Demonware
connection object. `WorldJoinDataBase60` is `BdSecurityId8`, followed by a
36-byte peer address containing private and public six-byte IPv4/UDP endpoints
with 12 metadata bytes after each endpoint, followed by `BdSecurityKey16`.
This exact native layout matches the fixed 60-byte peer/security records in
captured `0x2b` rows. Its schema codec at `0x0011daa4/0x0011dbd0` serializes
the security ID, key, and peer address and carries an always-absent optional
18-byte legacy address. Atomic-cascade join data and both requested/accepted
remote-join goals embed the same object, so peer session identity, NAT
addresses, and security material are one connection unit rather than
independent replay fragments.

## World Controller Structure

The client names the following manager graph in its debug strings:

| String address | Manager name |
| --- | --- |
| `0x012f4f38` | `world controller activity manager` |
| `0x012f4f60` | `world controller activity world globals manager` |
| `0x012f4f90` | `world controller state manager` |
| `0x012f4fb0` | `world controller session manager` |
| `0x012f4fd8` | `world controller slice set globals` |
| `0x012f5000` | `world controller slice set manager` |
| `0x012f5028` | `matchmaking manager` |
| `0x012f5050` | `cinematics manager` |
| `0x012f5078` | `client config manager` |
| `0x012f50a0` | `ui-stage manager` |
| `0x012f50c8` | `statistics manager` |

Additional container/type anchors include
`world_controller_transition_manager` at `0x012f6500` and
`world_controller_session_container` at `0x012f6cb0`.

The world-controller bootflow table starts at `0x012f7f00` (`pregame` at
index 0) and includes these consecutive
late setup/activity states:

| Stage | Name |
| ---: | --- |
| 28 | `setup:activity_session_creation` |
| 29 | `setup:matchmaking` |
| 30 | `setup:activity_host_setup` |
| 31 | `setup:prologue_intro_loading` |
| 32 | `setup:orbit_outro` |
| 33 | `setup:activity_world_transition` |
| 34 | `activity:initial_slice_set_loading` |
| 35 | `activity:physics_join` |
| 36 | `activity:in_world` |
| 37 | `activity:watch_video` |

The earlier table was off by one. Direct pointer-table inspection places
`activity:in_world` at `0x012f7f90` and `activity:watch_video` at
`0x012f7f94`. Stage 36 during the Guardian intro is therefore normal in-world
state, not evidence that a movie is still active.

This ordering is direct evidence that the session/host control plane is settled
before the initial slice-set is loaded and before physics join. A packet replay
that makes the loading UI advance can therefore still fail before or during
local world materialization.

## Activity Time, Instance Seed, and Tower Lighting

Static RE identifies a host-synchronized activity clock and an explicit random
seed in world-controller goal member `8` (`activity`). Capture differential
analysis adds an upstream server input: generated-schema field `root.9.4` in
`global_activity_state` is a u64 backend worldserver-time snapshot in Unix
seconds. In the 13-entry Tower encoding it begins at wire bit `0x62f` and
expands to native state `+0x520`. New activity
sessions initialize activity-relative time to zero; joining clients replace
their local activity-time offset through a four-timestamp host exchange. The
serialized `WorldControllerActivityRecord80` carries the activity descriptor,
activity nonce, instance ID, and 32-bit random seed, and the host-capable mode
family is the producer of goal-member updates.

These are possible inputs to a shared Tower-lighting model; their renderer
relationships have not been recovered. A native reader does estimate absolute
server seconds from the global timestamp plus simulation progress, and its
immediate caller can form a repeating phase with an unresolved period and
content binding. That finding does not identify a daylight consumer. The
world-change executor copies a command-supplied seed
when an explicit flag is set, or generates four seed bytes locally from system
time and the PPU thread ID when the flag is clear. The exact edges from the
backend time and loader option into the published activity member remain
unrecovered. The historical gold replay holds the time snapshot at `0x6a27b04e`;
the current generated server constructs its own retained snapshot. Eleven later
hot timestamp controls qualified native retained delivery, with daylight and
fresh-initialization semantics unresolved.
Aligned body bytes `+0xca..+0xcd` read `0xd44f609c` only because they view the
misaligned u64 shifted left one bit and include the first bit of the following
field. Across
all tracked captures, all 1,365 selected-account `world_globals_state` bodies
are the identical five bytes `a164000000`, so that separate row does not carry
a varying literal time-of-day value. See
`notes/tower-time-of-day-static-re.md` and
`notes/global-activity-state.md` for the exact wire bits, clock/seed
layouts, Ghidra anchors, capture counts, and confidence boundaries.

## Two Different Transition Operations

Client debug-command descriptions expose two distinct internal operations:

- `Change world (activity_name='%s', symbol='%s',
  rebuild_omaha_options='%s', random_seed='%c 0x%08X').` at `0x012f4318`.
- `Change slice-set (slice-set='%d', spawn='%s').` at `0x012f42a4`.
- `De-instantiate CURRENT slice-set.` at `0x012f4280`.
- `Change world (unload).` at `0x012f4390`.

The formatter at `0x003346b0` shows that the world-change command carries an
activity name, symbol, a rebuild-options choice, and an optional 32-bit random
seed. The adjacent slice-set formatter uses a numeric slice-set index and spawn
string/symbol. These are internal debug-command objects, not decoded network
schemas, but they reveal the high-level boundary:

- changing the world/activity rebuilds the broader world-controller context;
- changing a slice-set selects local content and a spawn within the existing
  activity context.

This distinction is useful for arbitrary destinations. A Venus activity launch
is a world/activity operation. Moving between bubbles in that activity is much
closer to a slice-set-plus-spawn operation, followed by authority reconciliation.

## Slice-Set Materialization

### `InstantiateActivitySliceSet` at `0x0014d2f8`

This function is the strongest static evidence for what a slice-set identifier
means on the client. It:

1. resolves the requested slice-set definition from local package/definition
   state;
2. records the activity slice-set index at activity-object offset `+0x110c`;
3. separately derives and logs an `activity-slice-set-index` and a
   `map-slice-set-index`;
4. invokes `RegisterAndInstantiateSliceSetClientBundles` three times for the
   definition lists at offsets `+0x04`, `+0x0c`, and `+0x14`;
5. only after all three lists succeed, notifies the activity-client layer via
   `0x0012f60c`;
6. otherwise follows a rollback/error path.

The caller containing the direct call at `0x0014d828` continues into later
world setup only after this succeeds. The higher caller is reached from the
world transition path around `0x00333764`.

### `RegisterAndInstantiateSliceSetClientBundles` at `0x0014d034`

For each client-blueprint set in one list, this helper:

- rejects invalid `0xffffffff` references;
- registers the referenced client bundle with the facet manager;
- instantiates the client bundle;
- iterates and validates its sensor classes;
- adds valid sensor classes to the global client bundle.

The associated errors include:

- `failed to register client bundle with facet manager`;
- `failed to instantiate client bundle`;
- `sensor classes invalid - import failure`.

Therefore a slice-set is not merely a server-side zone number. It selects local
client blueprint/facet/sensor material that must exist and instantiate cleanly
in the installed content. A syntactically valid but activity-incompatible
slice-set identifier can fail before physics join.

The state machine also names these failures:

- `error:slice_set_not_found` at `0x012f7340`;
- `error:slice_set_failed_to_load` at `0x012f7360`;
- `error:slice_set_failed_to_instantiate` at `0x012f7380`;
- `error:public_activity_host_mismatch` at `0x012f73a8`;
- loss of the public current or target activity instance at `0x012f73d0` and
  `0x012f7400`.

The adjacent pointer table at `0x012f7454` supplies exact numeric statuses:
initial-slice transition `2`, normal z-leg `3`, repair `4`, debug-initiated
`5`, teleportation `6`, precache failure `8`, slice not found/load/instantiate
failures `13/14/15`, public activity-host mismatch `16`, public-current/target
loss `17/18`, and AH session-parameter mismatch `19`. These are local
activity-world transition statuses, not the top-level world-controller stage
numbers.

The shell precache step at `0x0036b9d0` is narrower than its old generic name
suggested: controller field `+0x530 == 0x1a` selects registered activity name
`orbit`; every other value selects `ambient_bootstrap`. Missing registration
and failed post-request validation lead to deliberate invalid-write diagnostic
traps at `0x0036ba5c` and `0x0036bb84`. Bypassing those stores cannot substitute
an arbitrary destination activity; it only continues after a failed local
resource predicate.

`DeinstantiateCurrentActivitySliceSet` at `0x0014d85c` is reached from the
larger reset path around `0x0073b88c`. That path tears down several subsystems,
so current-slice deinstantiation participates in coordinated world state
cleanup rather than an isolated asset unload.

## Join Result Is a Session Snapshot

Selected-account response kind `0x04`, `join_result`, follows this static path:

1. `DecodeJoinResult` at `0x00e2e864` decodes the body using the schema
   descriptor through `PTR_DAT_018dedd8` into a 424-byte temporary object.
2. `ApplySelectedAccountJoinResult` at `0x00270e4c` checks that a join is
   outstanding and compares the decoded leading value with the selected
   account's expected join-correlation value at `+0xb38`.
3. It checks the decoded status/failure byte at `+0x100`.
4. On acceptance it copies `0x1a6` bytes into persistent selected-account
   state at `+0xc40`, stores the decoded qword at `+0x08` into `+0xc38`, and
   persists decoded 16-bit fields at `+0x196` and `+0x198` into fields at
   `+0x6ba8` and `+0x6bac`.
5. It updates connection/session telemetry for the fireteam, current group,
   and target group.
6. It invokes `ActivityClientApplyJoinResult` at `0x0012f428`, which dispatches
   through activity-client virtual slot `+0x1b4`.

The telemetry names are:

- `activity_host_fireteam_is_connected`;
- `activity_host_last_fireteam_session_id`;
- `activity_host_group_current_is_connected`;
- `activity_host_last_group_current_session_id`;
- `activity_host_group_target_is_connected`;
- `activity_host_group_target_session_id`.

The conclusion is direct: `join_result` is not just an accept/reject ACK. Its
success case imports the activity-host/session connection snapshot that the
activity-client manager needs. Replaying a result from a different activity or
session can pass outer framing while leaving the world controller incoherent.

The native `80800a58` success result embeds the full `80800e98` join
object, followed immediately by a three-bit signed result with bias one.
The old 234-byte echo/u32 result/160-byte tail split crossed native fields;
it only appeared plausible in fully populated captured profiles. Optional
profile fields change the wire position of every subsequent result field.
`SelectedAccountJoinResult` now serializes the native layout structurally:
result at native `+100`, a 128-unit biased host tag at `+101`, unresolved
scalars at `+184..+190`, replication epoch at `+194`, two u16s at
`+196/+198`, and unresolved tail scalars through `+1a4`.

`SendSelectedAccountJoinRequest` at `0x002742dc` stores the native request
snapshot at selected-account `+b38`; `0x00270e54` checks the request correlation
ID before installing a successful response. The epoch initializes entity
replication and must follow current instance ownership. In a full-profile
398-byte result its historical wire position is bit `0xbf2`, but code must
not assume that offset. The two u16 values are copied to selected-account
`+6ba8/+6bac`; `0x0033aed0` uses the first as a recent-activity time gate.
Their narrower policy names and the other tail scalars remain unresolved.

Known join-result text includes `none`, `in_progress`, `generic_error`,
`session_not_joinable`, `failed_to_find_session`, `not_enough_space`,
`game_not_open`, `target_is_matchmaking`, timeouts, version mismatch, NAT
connectivity failures, and online-enabled failure. The exact numeric mapping of
the decoded status byte still needs schema or runtime proof.

## Global Activity State and World Globals

The adjacent response handlers establish a coordinated activity-client
interface:

| Kind | Static handler | Schema descriptor | Activity-client bridge |
| ---: | --- | --- | --- |
| `0x01` `global_activity_state` | `DecodeGlobalActivityState` `0x00e2e54c` | `PTR_DAT_018dee18` | `0x0012f3a8`, vtable `+0x1ac` |
| `0x02` `world_globals_state` | `DecodeWorldGlobalsState` `0x00e2e6f4` | `PTR_DAT_018dee1c` | `0x0012f3e8`, vtable `+0x1b0` |
| `0x04` `join_result` | `DecodeJoinResult` `0x00e2e864` | `PTR_DAT_018dedd8` | `0x0012f428`, vtable `+0x1b4` |

`global_activity_state` materializes a large structured object and sets the
selected-account `0x40` readiness bit after forwarding it. `world_globals_state`
materializes an eight-byte object and sets the adjacent `0x80` readiness bit.
The previous 76-byte estimate included unrelated stack space. Registration
entry `012ea9b8` pairs codec `01aabed0` with the **following** hash
`102ec619`; the static descriptor at `0115b858` gives wrapper `80800dc1`
(`0115b898`), native stride eight, and body `80800d68` (`011e2150`).
Its fields are a Boolean at `+00` and float32 at `+04`. Captured defaults
are true and 100, producing the five-byte body structurally. The bridge
`0012f3e8` forwards the object without exposing either field's intent, so
they remain `Unknown00` and `Unknown04`. The
three consecutive virtual slots and readiness effects are strong evidence that
these are separate but coordinated inputs to the same activity-client/world
manager.

The global-state schema root is now concrete. Live
`g_GlobalActivityStateSchemaCodec` at `0x01aabec0` has root handle
`0x80800e76`; its wrapper at `0x01160b78` selects body schema handle
`0x80800b8f` rooted at `0x0118f5ac`. The resolved native stride is exactly
`0x658`, matching `GlobalActivityStateDecoded1624` rather than merely an
inferred stack boundary.

The complete schema tree is decoded. The native object contains an 84-byte
bubble count/state-selector prefix, three activity-specific u32 values, a
capacity-50 typed variable map, a u64 worldserver-time snapshot, a capacity-50
optional-index list, `ActivityDescriptor52`, an active activity index, and a
40-byte scenario identifier. The 302-byte Tower form consumes exactly
`0x970` bits; Venus and other activities are longer because their typed
variable maps select wider value schemas.

The concrete virtual target is also resolved. Activity-client vtable slot
`+0x1ac` reaches `ForwardGlobalActivityStateFromActivityClientManager`
(`0x002fcddc`), then `ApplyDecodedGlobalActivityStateBody` (`0x0092bfbc`). The
latter copies the complete decoded state and dispatches activity-client event
`0x17`. The event consumer at `0x0092c77c` maps its simulation account to an
activity client and forwards the state at event `+0x10`; the sink at
`0x001d97d0` invokes state-provider virtual slot `+0x40` with the whole
object. Persistent layout is independently proven by accessors returning
activity-client core `+0x50b0` as `HostActivityBubbleState84` and the same
pointer `+0x60` as `GlobalActivityStateTail1528`.

The concrete storage side is now identified at
`StoreGlobalActivityStateInActivityClientBody` (`0x001da7b0`). It copies the
entire `0x658`-byte decoded object to activity-client core `+0x50b0` and sets
the availability byte at `+0x50a8`. The constructor body at `0x001d9f34`
initializes the embedded map count at core `+0x5114` and 50 entries at
`+0x5118`, stride `0x18`. The unique signature and neighboring methods make
this the exact matching provider-slot implementation, although the vtable
table itself has not yet been recovered.

No recognized native reader walks the installed variable entries by their
fixed offsets, and none of the observed key hashes is compiled as a constant
in the EBOOT. Capture semantics instead identify the map as data-driven
activity state: objective type/parameter arrays, completion/postgame timers,
idle-controller policy, and a common 12-bool activity block. These values can
indirectly gate world actions, but there is no direct renderer, decoration, or
map-streaming sink for them in the current static graph.

Two load-critical consumers are concrete. Bubble reconciliation at
`0x001d8470` requires the transmitted bubble count to equal the activity
resource and accepts per-bubble selector `-1` or `0`; invalid values suppress
the later world notification. The activity-slot state-4 handler at
`0x0033944c` reads tail `+0x5c8` as the active activity index, writes it into
the outgoing activity descriptor for role 1, and submits it through
`BeginSelectedAccountActivityConnection` at `0x0027382c`. A missing tail/index
or failed submission moves the slot to failure state `0x15`.

The generic per-key consumers of the global
activity variable map remain top RE targets. In particular, the static names
`activity-slice-set-identifier-valid`, `activity-slice-set-identifier`,
`initial-slice-set-status`, and `peer-slice-set-status` strongly suggest that
some of the still-opaque global/world/session fields carry the authoritative
initial and peer slice-set selections.

### Related-build activity-host contract

The newer Bungie types under `resources/types/` expose a service contract that
strongly corroborates this split without being a D1 wire definition.
`activity_host_get_activity_host_startup_options` receives separate selected
and actual activity indices, insertion-point index, initial slice-set name,
initial spawn-point name, activity reference, destination, overlay, mode, and
matchmaking pool. Its response returns `worldserver_time`,
`initial_phase_name`, `destination_overlay_name`, and
`use_phase_bubble_for_spawn`.

A separate `activity_client_notify_bubble_change` request carries exactly
`current_bubble_string_hash`. This supports a control flow in which local
world/slice materialization determines the current bubble, then the activity
client reports that bubble identity to the service. It does not imply that
the service streams map geometry.

For D1's three prefix fields, the resulting candidate mapping is:

| D1 member | Focused candidate |
| --- | --- |
| `+0x54` | insertion-point index or initial activity-local slice index |
| `+0x58` | initial spawn-point name hash |
| `+0x5c` | initial slice-set name or initial phase name hash |

These are candidates only; the newer contract has all of them as separate
members. See `notes/newer-bungie-types-cross-title-re.md` for exact method
hashes, paths, capacities, and the cross-title confidence boundary.

## Entity Slots, Replication, and Bubble Authority

### Three 4096-slot masks

Selected-account response kind `0x00`, `entity_slots_allocated`, is handled by
`DecodeEntitySlotAllocationMasks` at `0x00e2e31c` using descriptor
`PTR_DAT_018dede4`.

After decoding, the handler ORs exactly `0x180` 32-bit words into persistent
selected-account state and notifies the activity client. The decoded body is
exactly `0x600` bytes:

```text
0x600 bytes = 3 * 0x200 bytes
0x200 bytes = 4096 bits
```

This is strong structural evidence that the row contains three 4096-entity-slot
bitmaps. The semantic role of each of the three masks is not yet proven. Do not
name them allocated/authoritative/abandoned without a differential capture or
descriptor recovery.

The same scale explains the near-`0x600` body family around:

- `claim_authority_over_abandoned_entity_slots`;
- `purge_abandoned_entity_slots`;
- `abandon_entity_slots`;
- `request_purge_entity_slots`;
- `reset_entity_slot_authority_mask` and its acknowledgement;
- `query_entity_slot_authority_mask`;
- `query_entity_slot_authority_mask_per_bubble_response`;
- `query_entity_slot_authority_mask_response`;
- `abdicate_authority`;
- `advance_replication_epoch`.

Small extra fields on those rows are likely selectors, epochs, or bubble/query
metadata wrapped around the common masks. Exact layouts remain inference.

### Per-bubble and domain authority

The real PPC function beginning at `0x001d99cc` checks `ActivityBubbleMask65`
values at object offsets `+0x844` and `+0x850`, iterates registered activity
clients, compares a bubble/state index with the current map slice-set index,
and emits
`authority-over-current-slice-set` telemetry. It reports:

- false with `map slice set index %d` when the current map slice differs;
- unknown when the current slice-set index is invalid;
- `authority-over-domain` for the special index `0x40` path.

Together with the strings `activity client bubble state index was valid, but
state itself was invalid`, `activity client bubble state > 1 chosen`, and
`activity client bubble count mismatch`, this supports per-bubble authority
state plus a broader domain-wide case. The two masks are exactly three words:
bubbles `0..31`, bubbles `32..63`, and domain index `0x40`.
`IsActivityBubbleNewlyActive` at `0x001d8e5c` computes current-set AND
previous-clear, while `UpdateNewlyActiveBubbleMaskBody` at `0x001dae00`
iterates `0..0x40` inclusive to rebuild `g_pNewlyActiveActivityBubbleMask`.
Thus `0x40` is proven as a real domain-wide transition/authority bit, not only
a possible table-limit sentinel.

Each of the 64 installed bubble records is a resource reference, not a pair of
arbitrary counters: `ActivityClientBubbleRecord8` stores the activity-definition
handle and an activity-resource-relative offset to the selected bubble-state
definition/validity subobject. The host supplies one signed state-index byte per
bubble. `-1` means no selected state, `0` is accepted by this path, and positive
indices are rejected with `activity client bubble state > 1 chosen`. This gives
a direct future route from the installed runtime table back into local activity
definition data and its slice-set/bubble identifiers.

### Runtime entity replication records

The 1024-record replication pool is now typed rather than treated as an opaque
`0x58` stride. Every `ReplicationEntityStorageRecord88` contains entity type
and lifecycle state, object/entity/parent handles, two dynamic change masks,
primary and secondary codec payload pointers and sizes, a lifecycle auxiliary
pointer, and flags. Entering a nonnegative lifecycle state regenerates the
secondary payload, accumulates its change mask, follows parent entity-slot
handles to a `0xffffffff` root, and marks the root storage record dirty.

This makes the server-side implication more specific: the selected-account
authority rows do not themselves need to be literal entity payload dumps, but
they must establish coherent slot ownership, parent/root relationships, and
epochs so the client can schedule its locally typed replication payloads.
`ProcessReplicationEntityStorageSelectionBody` at `0x008dea70` then maps slot
handles into this pool and includes active-reference priority when deciding
owner selection.

### Other authority paths

- `claim_authority_over_abandoned_entity_slots` reaches the activity-client
  interface near virtual slot `+0x19c` when accepted; otherwise it sets a
  migration/authority-failure state bit.
- `purge_abandoned_entity_slots` reaches the adjacent slot `+0x1a4`.
- `advance_replication_epoch` reaches slot `+0x1a8`; one decoded condition can
  instead set the migration/authority-failure state.
- `sensor_auth_update` is forwarded as a raw body pointer and length through
  the activity-client bridge at `0x0012f264`/slot `+0x198`; the selected-account
  layer does not schema-decode it itself.

This architecture is consistent with bubble transitions requiring a change of
local slice-set content plus server-coordinated authority, sensor, membership,
and replication state. It is not evidence that every bubble crossing causes a
new activity join.

## Membership and Ongoing World Synchronization

`replicate_membership` (`0x0b`) is a large selected-account snapshot
materializer at `0x00271618 -> 0x00271494`. The exact decoded/persistent object
size is `0x5038`. Before decoding, the client copies its existing membership
object to a temporary, applies the schema body to that copy through the
descriptor behind `0x018ded98`, commits it, calls activity-client bridge
`0x0012f474`, and sets readiness bit `0x0100`. Wire bodies are therefore real
deltas/patches when short, not truncated snapshots.

The static object boundary is an 8-byte header, 20 group-like records of stride
`0x250`, 40 member-like records of stride `0xd8`, and a `0x30`-byte tail.
The member array immediately follows the group array; an earlier claimed
`0x20` inter-array block was an arithmetic/layout mistake. The 20/40 role
names remain conservative, but the counts, strides, and offsets are direct.
This object should not be treated as a tiny membership ACK or assumed to be
one flat peer roster.

The selected-account message vocabulary divides ongoing world synchronization
into recognizable responsibilities:

- membership and reservation: `replicate_membership`, peer reservation/release,
  leave, acknowledgement, connectivity and connection-quality messages;
- authority and replication: entity allocation/free, authority masks,
  abandoned-slot claim/purge, epoch advance and migration;
- client-owned state: authoritative-data updates, identity updates and
  heartbeats;
- sensing: `sensor_auth_update`, `sensor_sense_update`, `sensor_message`;
- game/encounter state: `script_state`, `script_event`,
  `request_script_updates`, and `incident`;
- debugging/operations: `process_debug_command`, migration debugging,
  `bug_claw`, lag-switch reporting, and inspiration refresh.

This strongly suggests that the service coordinates dynamic entity ownership,
peer/session topology, and encounter/script state while the client instantiates
the static world locally. The exact schemas of most large bodies remain open.

## Venus Fixture Audit: Phase State, Not Ordinal State

The local Venus work accumulated roughly 250 ignored run directories through
2026-08-10. The experiments repeatedly moved boundaries named peer prep, world
authority, primary head, resource barrier, atomic commit, ordered
initialization, and Venus prep. Those are useful empirical probes, but they
also expose the missing architecture: request-kind ordinal and send timing are
standing in for explicit activity phase state.

The high-level state that those barriers are approximating is:

```text
Director selection accepted
  -> activity endpoint/handoff established
  -> join request correlated and host/session snapshot installed
  -> membership + global activity + world globals committed
  -> initial entity/bubble authority and sensor epoch committed
  -> duplicated activity-preparation resource state published
  -> initial slice-set instantiated and world simulation released
```

This is not one linear packet stream. The main, activity, and world-facing
connections observe different portions and revisions of the same transition.
A response burst can contain `join_result`, sensor authorization, three entity
masks, and a 7-KiB membership snapshot; later bursts combine membership deltas,
global/world state, sensors, incidents, and authority claims. Moving the burst
as a unit changes several subsystems at once.

One concrete result comes from the two Venus resource deltas currently omitted
after generated `0x02be`. Static schema decoding shows both carry the same
four-value activity-preparation tuple `(0,0,2,1)` through two different schema
paths: compact selected state `0x80801810 -> 0x808018db -> 0x808018e5` and the
broad selected row `0x80801743 -> ... -> 0x808018db -> 0x808018e5`. Their
duplication is a coherence requirement. Publishing either while the local
session/authority transition is absent makes the client validate a connection
that does not exist and report `NO CONNECTION`.

See `notes/venus-world-loading-fixture-audit.md` for the concrete fixture-debt
table and `notes/bap-schema-bitstream.md` for the field paths.

## What an Arbitrary Activity Launch Must Make Coherent

The client now has a concrete diagnostic map for several of these boundaries;
see `notes/client-world-debug-tripwires.md`. The highest-value additions are:

- `TransitionWorldControllerState` at `0x00355d54` receives the target stage,
  numeric error, and optional detail string before teardown. Most relevant
  failures target stage `0x19` (`setup:orbit_loading`).
- `TickActivityWorldTransition` at `0x0036e92c` keeps a 0x28-byte requested
  activity descriptor at owner `+0x600`. Completion fails with error `0x37`
  if there is no active activity or if the active descriptor differs from the
  request.
- `ValidateAndInstallActivityClientBubbleState` at `0x001d8468` compares host
  and local bubble topology. Its failure strings distinguish invalid state,
  state-index mismatch, invalid host state, and bubble-count mismatch; failure
  clears the installed activity handle and bubble table.
- `TransitionActivitySliceSet` at `0x0014d738` checks the requested index
  against the activity's registered slice state at `+0x1114`, calls the local
  instantiator, and records failed indices under `+0x1194`.
- BSS byte `g_world_controller_spaceflight_hold_loop` at `0x01ac0060` is an
  intentional deterministic pause gate. A nonzero live value holds the
  transition and prints instructions to clear it.

These checks sharpen the earlier consistency model. A Venus load can now be
split into “no active activity,” “wrong active activity,” “local slice-set
failure,” “bubble topology mismatch,” and later replication/session failure
without inferring the cause solely from the eventual UI error.

For a non-Tower destination such as Venus, the current static model predicts
the following minimum consistency requirements:

1. **Activity selection:** the outer `0x2a/0x2b` launch bootstrap must identify
   a valid installed activity definition, not merely a destination label.
2. **Activity service handoff:** direct `0x10/0x11` must provide a usable
   activity BAP endpoint and token.
3. **Join correlation and session:** `join_result` must match the outstanding
   join and describe coherent fireteam/current-group/target-group session state.
4. **World inputs:** `global_activity_state` and `world_globals_state` must agree
   with that activity/session and provide whatever initial slice-set/world
   selections their still-unknown fields encode.
5. **Local slice validity:** the chosen activity slice-set must resolve through
   the activity definition. Its three client bundle lists, facets, and sensor
   classes must all load and instantiate.
6. **Map/spawn consistency:** activity slice-set and map slice-set are distinct
   values. A spawn must be valid for the selected local slice-set.
7. **Membership/transport readiness:** the large membership/session snapshot
   and endpoint state must reach the readiness state expected by the world
   controller.
8. **Entity authority:** the 4096-slot masks, bubble selector/state, and
   replication epoch must describe a coherent initial ownership state.
9. **Peer branch selection:** if the activity is peerful, `0x12d` world-UDP
   peer data and tokens must also be valid. Solo/no-peer activities may avoid
   this branch.
10. **Ongoing activity logic:** scripts, incidents, sensors, and authority
    updates must continue after `activity:in_world`; reaching the first rendered
    frame is not proof that the activity is stable.

For an in-world bubble transition, the likely smaller unit is:

```text
target slice-set index + target spawn
  -> load/instantiate local bundle lists and sensors
  -> switch current map/activity slice state
  -> reconcile per-bubble authority and entity masks
  -> update membership/sensors/scripts as required
  -> resume simulation in the target bubble
```

The ordering inside that sketch is partly inferred. Captures spanning a real
bubble boundary are still needed to associate individual wire rows with each
local state transition.

## Highest-Value Next Static and Capture Work

1. A/B shift schema u64 `global_activity_state root.9.4` by six or twelve hours
   in every repeated Tower row, rewriting bits `0x62f..0x66e` and preserving
   both adjacent fields. Do not patch aligned u32 `+0xca`: it straddles the
   timestamp and the next list-count bit.
2. At `0x0036e934`, trace the source of the requested 0x28-byte activity
   descriptor at owner `+0x600` and compare Tower/Venus values to the active
   activity returned on completion.
3. Resolve the concrete state-provider implementation behind virtual slot
   `+0x40`, then follow native `+0x520` to the world-loader seed/clock
   consumers. Prefer non-stopping instrumentation: stopping at `0x0092bfbc`
   currently crashes the custom RPCS3 GDB session in SPU/atomic code.
4. Recover the schema rooted at `PTR_DAT_018dee1c` for
   `world_globals_state`; `global_activity_state` handle `0x80800b8f` is now
   fully split and should be used as the reference implementation.
5. At `0x001d8468`, compare the host activity state at activity-client
   `+0x50b0` after coherent and foreign global-state fixtures. This directly
   exposes bubble count/state-index differences.
6. Recover the `join_result` descriptor at `PTR_DAT_018dedd8`, especially the
   session groups, connection flags, result enum, and the fields at decoded
   offsets `+0x196/+0x198`.
7. Identify the three mask members in the `entity_slots_allocated` descriptor
   at `PTR_DAT_018dede4`.
8. Resolve the concrete activity-client targets behind `0x0012f3e8` and
   `0x0012f428`, then connect all three state-application events to
   world-controller transitions.
9. Capture a hardware or retail-equivalent bubble crossing and align
   `query_entity_slot_authority_mask_per_bubble_response`, sensors, membership,
   scripts, and incidents with the transition timeline.
10. Differentially compare two activities with different initial slice-sets,
   ideally Tower versus a solo Venus activity, before trying to synthesize
   field values.

## Ghidra Annotation Caveat

Several PPC functions call shared register save/restore stubs immediately after
`mflr`. Ghidra currently ends the function at that stub for some entries,
including `0x00270e4c`, `0x0014d85c`, and `0x001d99cc`. Their meaningful bodies
continue in assembly after the apparent eight-byte function. Static conclusions
for those entries were made from the real instruction range and call sites, not
from the truncated decompiler output.

The local Ghidra project now contains conservative names and plate comments for
the join-result, global/world-state, entity-mask, slice-set, world-transition,
bubble-validation, connection-error, and replication tripwires. Shared-save
stub continuations are explicitly named as non-callable analysis bodies. These
annotations do not change the ELF or server implementation.

Named native value and runtime-object types, including the corrected
world-controller schema-registry interpretation, are cataloged in
`notes/ghidra-world-structs.md`.


## C15 destination index and connection hash are independent

The native normal-z-leg path does not derive a reference hash from its target
world index. Reference schema80800d82 is160 native bytes: ordinal+0, hash+4,
index+8, kind+0c, mode+0d, optional byte+0e and peer+10. Builder352138 takes
target index inr5 and a separate hash pointer inr6, stores the same target
index at+0/+8, and copies `*r6` to+4. C15 producer33bde0 copies current and
requested references from transition-manager+90/+130;273e50 queues the schema
difference and272170..27217c sends kind15. None of these assigns a server slot.

Normal-z-leg updater352968 selects target and hash through different members
of the same connection data. Helper13aba4→19e02c resolves the destination
record;13ac30→19e08c resolves the record supplying hash+8. The latter two
helpers read adjacent signed16 indices, then resolve24-byte map records.
The updater separately maps the selected destination into the activity index
and calls352138 at352f88 with transition status3 and the independent hash.

The existing dictionary preimages86308fe4=`delta_n_to_dry_sea` and
a9276ae3=`delta_n_to_delta_s` fit connection names, not unique destination
identities. A48/86308fe4 reverse request cannot be rejected as corrupt merely
because the captured forward crossing uses88/86308fe4. This is a supported
interpretation of J, not proof of its exact package connection row or a
generic server acknowledgement protocol. The available extracted-tag subset
did not contain either hash.

Exact instruction anchors, raw address formulas and ELF provenance:
[`world-reference-construction.json`](../progress_logs/mission-input-20260917-evidence/world-reference-construction.json).
