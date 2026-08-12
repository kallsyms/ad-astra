# Selected-Account Global Activity State

This note is the current static model of selected-account response kind `0x01`,
`global_activity_state`, in the PS3 1.24 client. The short version is that the
familiar 302-byte Tower body is not a packed C structure. It is one particular
encoding of a variable-length generated-schema bitstream. The client expands
it into a fixed `0x658`-byte native object and installs that object in the
activity client.

The most important load-critical fields found so far are:

- a bubble count plus one signed state selector for each of at most 64 bubbles;
- a typed, hash-keyed activity-variable map;
- a server-supplied worldserver-time Unix timestamp;
- an activity descriptor and a second active-activity index;
- a 40-byte scenario identifier such as `city_tower_default1` or
  `act_venus_m02_southern_tides`.

## Schema And Object Boundaries

`DecodeGlobalActivityState` at `0x00e2e54c` uses the generated codec rooted at
handle `0x80800e76`. Its wrapper reaches body handle `0x80800b8f`, static root
`0x0118f5ac`. The body schema's native stride is exactly `0x658`.

The active Ghidra types are:

```text
GlobalActivityStateDecoded1624                 0x658
  HostActivityBubbleState84                    0x054
  uint32 field54                               0x004
  uint32 spawnPointIdentifierHash              0x004
  uint32 field5c                               0x004
  GlobalActivityStateTail1528                  0x5f8

GlobalActivityStateTail1528
  valid/padding                                0x004
  GlobalActivityStateVariableMap1204           0x4b4
  uint32 variableMapStateHash                  0x004
  bool/padding                                 0x004
  uint64 worldserverTimeSecondsSince1970       0x008
  GlobalActivityStateOptionalIndexList204      0x0cc
  ActivityDescriptor52                         0x034
  int16 activeActivityIndex                    0x002
  int16 field5ca                               0x002
  int32 field5cc                               0x004
  char scenarioIdentifier[40]                  0x028
```

Generated field metadata usually reports the cumulative native end offset,
not the member's start offset. For example, root field 4 reports `0x14` but
the four-byte value begins at native `+0x10`. Nested schema stride is the
reliable way to recover the member boundary.

## Complete Tower Wire Decode

The `tower-solo-gold` body is from
`captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl`, connection
1, frame 7, order 284. It consumes exactly `0x970` bits: all 302 bytes, with no
unparsed remainder.

The fixed prefix is common to the longer activity bodies:

| Wire bits | Native offset | Schema value in Tower | Current interpretation |
| ---: | ---: | --- | --- |
| `0x000` | `+0x000` | bool `1` | unknown state flag |
| `0x001` | `+0x001` | bool `1` | unknown state flag |
| `0x002` | `+0x007` | bool `0` | unknown state flag |
| `0x003..0x042` | `+0x008` | u64 `0` | unknown |
| `0x043..0x062` | `+0x010` | biased u32 `5` | bubble count |
| `0x063..0x262` | `+0x014` | `0,0,0,0,0,-1...` | 64 signed bubble-state selectors |
| `0x263..0x26c` | `+0x054` | biased 10-bit value `24` | activity-specific index, exact role unknown |
| `0x26d..0x28c` | `+0x058` | `0x811c9dc5` | spawn-point identifier FNV1; empty in Tower |
| `0x28d..0x2ac` | `+0x05c` | `0xdf967705` | activity-specific hash/value, exact role unknown |
| from `0x2ad` | `+0x060` | nested handle `0x80800cc5` | `GlobalActivityStateTail1528` |

For the 13-entry Tower tail, the remaining fields land at these exact bit
positions:

| Wire bits | Native offset | Tower value |
| ---: | ---: | --- |
| `0x2ad` | `+0x060` | tail valid `1` |
| `0x2ae..0x2b3` | `+0x064` | variable count `13` |
| `0x2b4..0x60d` | `+0x068` | 13 typed variable entries |
| `0x60e..0x62d` | `+0x518` | `0x811c9dc5` |
| `0x62e` | `+0x51c` | bool `0` |
| `0x62f..0x66e` | `+0x520` | u64 `0x000000006a27b04e` |
| `0x66f..0x674` | `+0x528` | optional-index count `0` |
| `0x675..0x7ef` | `+0x5f4` | `ActivityDescriptor52` wire fields |
| `0x7f0..0x7ff` | `+0x628` | active activity index `1` |
| `0x800..0x80f` | `+0x62a` | signed field `-1` |
| `0x810..0x82f` | `+0x62c` | signed field `-1` |
| `0x830..0x96f` | `+0x630` | `city_tower_default1`, padded to 40 bytes |

These bit positions after the variable map are Tower-specific. Adding map
entries or selecting a wider value schema shifts every following wire field;
the native offsets remain fixed.

A corpus pass over all 25 tracked `decrypted_bap.jsonl` files found kind-`0x01`
global-activity-state bodies in 19 files. Every decoded optional-index count
was zero, including the large multi-activity 20260730 capture. The native
four-byte record shape is established from the schema, but no captured value
yet gives its fields a defensible semantic name.

## Bubble State Is A Per-Bubble Selection Map

`HostActivityBubbleState84` is:

```text
+0x00  byte state flags/unknowns[16]
+0x10  int32 bubbleCount
+0x14  int8 stateIndexByBubble[64]
```

The state bytes are not merely `bubbleCount` zeroes followed by `-1`. The
Venus body at
`captures/ps3/traffic/20260728-122404/decrypted/decrypted_bap.jsonl`,
connection 2, order 13827, has bubble count 29 and this run layout:

```text
0 x 14, -1 x 1, 0 x 4, -1 x 1, 0 x 9, -1 x 35
```

Thus holes inside the activity's first 29 bubble slots are intentional. The
selectors choose a state for each resource-defined bubble.

`ReconcileActivityClientBubbleMapBody` at `0x001d8470` is the concrete sink:

1. It gets this object from activity-client core `+0x50b0`.
2. `bubbleCount` must equal the locally resolved activity resource's bubble
   count.
3. Selector `-1` means no chosen state for that bubble.
4. Selector `0` resolves and installs the bubble's first state definition.
5. Positive selectors are rejected by this path, either as out of range or
   with `activity client bubble state > 1 chosen`.
6. A valid selection becomes an `ActivityClientBubbleRecord8` containing the
   activity definition handle and a resource-relative bubble-state offset.

Other failure messages are `invalid host activity state`, `activity client
bubble count mismatch`, `activity client bubble state mismatch`, and
`activity client bubble state index was valid, but state itself was invalid`.
Failure resets the installed activity and prevents the later world
notification in `CommitWorldControllerActivityClientState` at `0x00335dac`.

This makes the count and all 64 selectors replay-sensitive even when two
captures happen to contain the same bytes.

## Typed Activity Variable Map

The tail's `GlobalActivityStateVariableMap1204` is a capacity-50 map:

```text
+0x000  uint32 count
+0x004  GlobalActivityStateEntry24 entries[50]

GlobalActivityStateEntry24
+0x00  uint32 variableKeyHash
+0x04  uint32 selectedValueSchemaHandle
+0x08  byte valuePayload[16]
```

Each wire entry contains a 32-bit key, an optional 32-bit schema selector, and
the value encoded by that selected schema. It is therefore not an activity
handle list. It is best modeled as a typed activity/script variable map.

Value schemas observed in captures:

| Handle | Native value form | Example |
| ---: | --- | --- |
| `0x80800004` | bool | `allow_idle_controllers = true` |
| `0x8080000f` | IEEE-754 real32 | `activity_complete_timer = 0.0` |
| `0x80804376` | nested fixed signed-byte array `[16]` | action/mock-objective arrays |

FNV1 preimages recovered for useful keys are:

| Hash | Name |
| ---: | --- |
| `0x66a8938f` | `action_mock_objective_type` |
| `0xf00beea0` | `action_mock_objective_parameter` |
| `0x2d5bb36e` | `activity_complete_timer` |
| `0x295eea83` | `activity_postgame_timer` |
| `0xb3e043b7` | `allow_idle_controllers` |

These names came from exact 32-bit FNV1 preimages in QuickTag's embedded
multi-game/multi-source wordlist. QuickTag computes the same hash with offset
basis `0x811c9dc5`, prime `0x01000193`, and the recurrence
`hash = hash * prime XOR byte`. This is useful provenance, but the wordlist is
not itself proof that a literal came from this Destiny build, and a 32-bit
preimage can collide. In particular, an exact ASCII scan found no literal
`allow_idle_controllers` in the PS3 1.24 EBOOT or decompressed merged D1
package tags.

There is independent D1-specific evidence for the hash. In
`ps3_investment_globals_012c_5.pkg`, tag `0x80a585a8`, class/ref
`0x8080182e`, contains exactly one typed assignment:

```text
type/class 0x808007cb   key 0xb3e043b7   bool true
```

That assignment exactly matches the sole activity-specific entry at the
front of every examined Tower state. Thus `allow_idle_controllers` is a
high-confidence recovered name: the readable preimage comes from the string
corpus, while the hash, type, value, and Tower placement are independently
present in D1 data.

The same key has broader D1-native context. Startup-global tag `0x80b1a06d`
(class/ref `0x80802951`) contains 52 occurrences of a typed
`0x808007cb / 0xb3e043b7` bool assignment, all with value false, among
other gameplay tuning variables such as the independently resolved
`ability_recharge_rate_scalar`. This supports a layered model: startup/global
records establish defaults and an activity initializer can override a key,
as Tower does by setting idle controllers allowed.

Tower has 13 bool entries; only `allow_idle_controllers` is true in the
examined state. The Venus example has 14 entries, including the two 16-byte
objective arrays. The `act_cosmo_m0_highway` example has 18 unique map entries
and additionally carries real32 values `0.0` and `1.75` plus
activity-specific booleans. Blindly replaying the Tower map into other
activities therefore discards real activity variables, not just inert
padding.

### Package-Defined Activity Initializers

Class/ref `0x8080182e` rows in
`ps3_investment_globals_012c_5.pkg` are activity-variable initializer lists.
The exact Bungie class name is not recovered, but their layout is a pointer
table followed by typed key/value records. Types observed there are:

| Package class | Value form |
| ---: | --- |
| `0x808007cb` | bool |
| `0x808007ee` | fixed 16-byte objective array |
| `0x808008cc` | real32 |

Four rows reproduce the activity-specific prefixes of the captured maps:

| Package tag | Captured use | Declared assignments |
| ---: | --- | --- |
| `0x80a585a8` | Tower | `allow_idle_controllers = true` |
| `0x80a585c5` | Venus/generic mission | populated objective-type and objective-parameter arrays |
| `0x80a585cb` | Highway | objective arrays, `allow_idle_controllers` twice, complete timer `0.0`, unknown real32 `1.75`, unknown bool `true` |
| `0x80a585cc` | cinematic | zero objective arrays, complete timer `0.0`, postgame timer `0.0` |

The duplicated idle-controller assignment in `0x80a585cb` explains a prior
count discrepancy: the package row has seven declarations, but two use the
same key, so the captured map has six unique activity-specific entries plus
the shared twelve, or 18 entries.

Other rows validate the same interpretation. Tag `0x80a585aa` includes
`first_play = true` (`0x06e8f892`) and
`minimum_seconds_to_respawn_darkness = 30.0` (`0x11fec628`) alongside the
objective arrays. Both names independently resolve in the same FNV1 corpus.

Most importantly, none of the four matching activity initializer rows
contains any of the shared twelve anonymous bool keys. Those keys are added by
the authoritative selected-account/world service from another source; they
are not local activity defaults embedded in these package rows.

### The Shared 12-Boolean Block

Tower, Venus, Highway, and `cine_reveal` all carry the same 12 anonymous bool
keys in the same order. Their observed values are:

| Key hash | Tower | Venus | Highway | `cine_reveal` |
| ---: | ---: | ---: | ---: | ---: |
| `0x13bde3ae` | 0 | 0 | 0 | 0 |
| `0x13bde3af` | 0 | 0 | 0 | 0 |
| `0x13bde3ac` | 0 | 0 | 0 | 0 |
| `0x78c87fdd` | 0 | 0 | 0 | 0 |
| `0xcad58de0` | 0 | 0 | 0 | 0 |
| `0xcad58de3` | 0 | 0 | 0 | 0 |
| `0x4bf49688` | 0 | 0 | 0 | 0 |
| `0xd97716a8` | 0 | 0 | 0 | 0 |
| `0x42cf25b4` | 0 | 1 | 0 | 0 |
| `0x039c3505` | 0 | 0 | 0 | 0 |
| `0x8d2661a5` | 0 | 1 | 0 | 0 |
| `0x3f6557c9` | 0 | 1 | 0 | 0 |

The four-column table is an example-state comparison, not a destination
truth table. A corpus-wide decode shows that the last four values follow the
selected character across Tower, patrol, story, cinematic, Reef, Venus, and
Mars loads. They therefore are not Venus flags or destination-local map
configuration.

Observed last-four combinations, in wire order
`42cf25b4,039c3505,8d2661a5,3f6557c9`, are:

```text
0000
1000
1011
1111
```

The strongest sequence is in
`captures/ps3/traffic/20260730-222358/` (see its `LOG`):

1. A newly created Titan has `0000` through the Highway tutorial, reveal
   cinematic, and first Tower load.
2. After swapping to an older character, the next Tower state becomes `1011`.
3. `1011` persists through Cosmodrome patrol, Eye of a Gate Lord, Venus, a
   cinematic, Reef, the Mars reveal, and the first Mars activity.
4. After further Mars story progression, Tower becomes `1111`, which then
   persists into another Mars mission.

The `captures/ps3/traffic/20260616-161919/` and
`captures/ps3/traffic/20260616-172247/` runs independently show `0000` on a
new character's early Cosmodrome path and later show `1000` around the Speaker
cinematic/Moon launch path. The exact quest boundaries are not captured
cleanly enough to give the flags official names, but progression semantics
are substantially better supported than activity/rendering semantics.

Provisional semantic labels, explicitly not recovered preimages, are:

| Hash(es) | Provisional label | Evidence/confidence |
| ---: | --- | --- |
| `0x13bde3ae/af/ac` | `reserved_or_unobserved_global_bool_0/1/2` | Always false in tracked states; hash algebra is consistent with one unknown name ending in `0/1/2` |
| `0x78c87fdd` | `reserved_or_unobserved_global_bool_3` | Always false |
| `0xcad58de0/e3` | `reserved_or_unobserved_global_bool_4/5` | Always false; hashes are compatible with a numbered/name-family pair but do not prove one |
| `0x4bf49688` | `reserved_or_unobserved_global_bool_6` | Always false |
| `0xd97716a8` | `reserved_or_unobserved_global_bool_7` | Always false |
| `0x42cf25b4` | `character_story_gate_early` | First of the four observed to become true; Moon-unlock-shaped, but not proven to mean Moon |
| `0x8d2661a5` | `character_story_gate_intermediate_a` | Always changes with the next hash in available captures |
| `0x3f6557c9` | `character_story_gate_intermediate_b` | Always changes with the preceding hash in available captures |
| `0x039c3505` | `character_story_gate_late` | Last observed false bit; becomes true after further Mars progression, but not proven to mean Mars |

All first eight common booleans were false in every fully decoded tracked
state. That only supports `reserved_or_unobserved` under the current capture
coverage; they could belong to expansion, playlist, tutorial, account, or
special-event cases not represented here.

The three `0x13bde3a*` values are mathematically consistent with one name
family ending in `0`, `1`, and `2`: reversing the final FNV1 step gives the
same prefix state for hash/name-final-byte pairs `ae/'0'`, `af/'1'`, and
`ac/'2'`. That does not prove those final characters without a preimage. The
two `0xcad58de*` values similarly look compatible with a numbered pair.

An exact pass over QuickTag's 4.45-million-line wordlist recovered none of the
twelve preimages. Curated Destiny/activity/story combinations, numeric-suffix
families, and expanded wordlist suffix brute force also produced no plausible
matches. The D1 public manifest's ID and JSON tables contain none of the hash
values. Raw occurrences found in compressed audio or unrelated gear data are
byte collisions, not typed declarations. Guessing more specific source names
from those results would be misleading.

The surrounding activity-specific entries make the block's role clearer:

- Tower prepends only `allow_idle_controllers = true`.
- Venus prepends populated `action_mock_objective_type[16]` and
  `action_mock_objective_parameter[16]` arrays, then sets three common flags.
- Highway prepends the two objective arrays, `allow_idle_controllers = true`,
  `activity_complete_timer = 0.0`, an unknown real32 `1.75`, and an unknown
  true bool; all 12 common flags remain false.
- `cine_reveal` prepends zeroed objective arrays,
  `activity_complete_timer = 0.0`, and
  `activity_postgame_timer = 0.0`; all 12 common flags remain false.

This is much stronger evidence for an activity-script/global-blackboard
snapshot than for direct map or renderer configuration. Objective arrays,
completion/postgame timers, and controller-idle policy are activity-flow data.
The same standard bool key set appearing in a social space, a Venus activity,
a Cosmodrome mission, and a cinematic is also unlike a destination-specific
holiday-decoration table.

That conclusion does not mean these values can never change the visible
world. An activity action or encounter can use a global variable as a
condition and then activate a resource, bubble state, encounter, or decoration.
The effect would be indirect and data-driven. No static path found so far feeds
one of these entries directly to rendering, map streaming, or decoration
selection.

## Activity Descriptor, Active Index, And Scenario

The tail contains both an `ActivityDescriptor52` and a standalone active
activity index:

```text
ActivityDescriptor52
+0x00  byte resolverState              // native-only/defaulted
+0x01  byte field01                    // 3-bit biased wire field
+0x02  int16 resolvedActivityIndex
+0x04  byte field04
+0x05  byte activityIdentifier[40]
+0x2d  byte padding[3]
+0x30  uint32 activityIdentifierHash
```

In the examined bodies the descriptor's identifier is empty and its hash is
the FNV offset basis. Its resolved index matches the standalone tail index:

| Scenario | Descriptor index | Tail active index |
| --- | ---: | ---: |
| `city_tower_default1` | `1` | `1` |
| `act_venus_m02_southern_tides` | `184` | `184` |
| `act_cosmo_m0_highway` | `161` | `161` |
| `cine_reveal` | `162` | `162` |

This is load-critical, not descriptive padding. `GetSelectedAccountGlobalActivityStateTail`
at `0x00273e04` requires selected-account readiness bit `0x40`, resolves the
activity client, and returns activity-client state `+0x60`. In the per-slot
state-4 setup handler `ProcessActivitySlotSetupState` at `0x0033944c`, activity
role 1 replaces the outgoing `ActivityDescriptor52.resolvedActivityIndex`
with `tail.activeActivityIndex`. The descriptor then goes to
`BeginSelectedAccountActivityConnection` at `0x0027382c`, which builds a
`0x980`-byte request and submits selected-account transport message kind `8`.

If the tail is unavailable, the index is `-1`. For role 1, index `-1` or a
failed connection-setup submission moves the activity slot to failure state
`0x15`. This is a concrete explanation for why a Tower-derived body can fail
when replayed against a different activity even when earlier packet gates were
patched through.

The final 40-byte `scenarioIdentifier` is activity-specific and decodes
cleanly, but no independent reader of that member has yet been proven. The
whole object reaches the provider and persistent activity-client storage, so
it must still be kept coherent with the active index and bubble map.

## Worldserver Time Correction

The earlier apparent Tower u32 at aligned body bytes `+0xca..+0xcd`,
`0xd44f609c`, is not a separate half-second counter. The generated schema
places a u64 at bit `0x62f`, which is bit 7 of byte `0xc5`. Its true value is:

```text
0x000000006a27b04e = 1780985934 Unix seconds
```

Because the field is shifted by one bit relative to byte boundaries, aligned
bytes `+0xca..+0xcd` look like the low value shifted left once and include the
first bit of the following optional-list count. That created the exact-looking
`Unix * 2` relationship.

For Tower's empty optional list, patching the aligned word happened to mimic a
timestamp change. A correct mutation must rewrite the 64 schema bits starting
at `0x62f` and preserve the adjacent bits. For bodies with a different
variable-map width, the timestamp begins at a different wire bit entirely.

The native field is `GlobalActivityStateDecoded1624 +0x520`, named
`qwWorldserverTimeSecondsSince1970` in Ghidra. Fresh D1 captures prove that it
is sampled close to activity creation, but do not prove that creation time is
its semantic type. Related-build Bungie schemas consistently name the
analogous activity-host value `worldserver_time/seconds_since_1970`, and
persist a universe-owned `global_time`; see
`notes/newer-bungie-types-cross-title-re.md`. It remains the strongest known
server-supplied per-instance input related to the fixed replayed Tower time of
day, but the renderer/lighting consumer has not yet been proven.

## End-To-End Sink Chain

```text
selected-account kind 0x01
  DecodeGlobalActivityState                         0x00e2e54c
  ActivityClientApplyGlobalActivityState            0x0012f3a8
  manager vtable +0x1ac
  ForwardGlobalActivityStateFromActivityClientManager 0x002fcddc
  ApplyDecodedGlobalActivityStateBody               0x0092bfbc
    copy 0x658 bytes
    dispatch simulation event 0x17
  GlobalActivityStateQueuePayloadCopyBody           0x0092c77c
    map simulation account to activity client
  ApplyGlobalActivityStateToActivityClientBody      0x001d97d0
    provider virtual slot +0x40
  StoreGlobalActivityStateInActivityClientBody      0x001da7b0
    memcpy(core +0x50b0, state, 0x658)
    core[0x50a8] = 1
  persistent activity-client state at core +0x50b0
```

`StoreGlobalActivityStateInActivityClientBody` is the exact matching concrete
storage method for provider slot `+0x40`: it copies the complete object without
transforming the variable map and then marks the state available. Direct
vtable-table linkage remains to be recovered, so the match is based on the
unique signature, size, destination, and surrounding activity-client methods.

`InitializeActivityClientCoreBody` at `0x001d9f34` independently proves the
persistent layout. It clears core `+0x50a8`, clears the state beginning at
`+0x50b0`, sets the map count at `+0x5114` to zero, and initializes 50 entries
at `+0x5118` with stride `0x18`. Each default entry receives key
`0x811c9dc5`, schema handle `-1`, and a zeroed 16-byte payload.

The known accessor audit found no direct native consumer of map count
`core+0x5114` or entries `core+0x5118`. `GetActivityClientHostActivityState`
callers read the bubble header or fixed prefix fields; the tail accessor's
known caller reads the active activity index. Searches for the known key
constants and their strings in the EBOOT also found none. The defensible static
model is therefore that keys are generic/data-driven: either an opaque
reflection/script layer queries them, or the client retains this authoritative
snapshot without interpreting these entries in ordinary C++ code. There is no
evidence for 12 hard-coded client feature switches.

## Comparative Capture Summary

| Capture/activity | Body bytes | Bubble count | Prefix field `+0x54` | Spawn hash | Field `+0x5c` | Variables | Active index | Scenario |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | --- |
| `20260608-231701`, Tower | 302 | 5 | 24 | empty FNV | `0xdf967705` | 13 | 1 | `city_tower_default1` |
| `20260728-122404`, Venus | 342 | 29 | 80 | `0xbac57d4b` | `0x31a42294` | 14 | 184 | `act_venus_m02_southern_tides` |
| `20260730-222358`, Highway | 383 | 22 | 113 | `spawn_highway_ch1` | `0x8fe07299` | 18 | 161 | `act_cosmo_m0_highway` |
| `20260730-222358`, cinematic | 367 | 4 | 25 | empty FNV | `0x14cda256` | 16 | 162 | `cine_reveal` |

Three independently created June 8 Tower instances have identical prefix
fields `+0x54/+0x58/+0x5c`; only their sampled worldserver time changes. Those
three members therefore look activity/configuration-derived rather than
random per-instance seeds.

Related-build activity-startup types now give focused candidates for the
three prefix members without proving their exact D1 names:

| D1 native member | Related-build candidates |
| --- | --- |
| `+0x54 field54` | insertion-point index or activity-local initial-slice index |
| `+0x58 spawnPointIdentifierHash` | initial spawn-point name |
| `+0x5c field5c` | initial slice-set name or initial phase name |

The related startup contract contains all four concepts separately. Preserve
the current generic names for `+0x54` and `+0x5c` until a D1 runtime trace
correlates them at `TransitionActivitySliceSet`.

Longer captures may end with zero to six byte-alignment padding bits. Those
bits are not unparsed fields. The 302-byte Tower form happens to end exactly on
a byte boundary.

## Tooling

`tools/decode_bap_schema_bits.py` now handles the constructs required by this
object: booleans, biased scalars, real32, optional schema handles, dynamic
schema-selected values, fixed scalar arrays, and count-limited arrays. A
focused Tower decode is:

```sh
python3 tools/decode_bap_schema_bits.py \
  --handle 0x80800b8f \
  --jsonl captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl \
  --selected-account-kind 0x01 \
  --unique-payloads --body-length 302 --max-payloads 1 --max-depth 8
```

## Remaining Questions

- Recover the direct vtable-table link from provider slot `+0x40` to the exact
  matching storage method at `0x001da7b0`.
- Find a generic reflected/script query path for `GlobalActivityStateEntry24`,
  or establish that the PS3 client only retains these server-authoritative
  variables. No fixed-offset or compiled-key reader is currently known.
- Name native prefix fields `+0x54` and `+0x5c` from their resource consumers.
- Capture or locate a non-empty optional-index list and identify its four-byte
  records semantically; none occurs in the 19 tracked decrypted files that
  contain global-activity-state bodies.
- Recover names for the remaining variable-map FNV hashes.
- Prove whether `worldserverTimeSecondsSince1970` feeds lighting directly or seeds a
  later world-controller/random-state object.
