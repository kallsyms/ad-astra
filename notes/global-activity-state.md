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

The native object boundaries are:

```text
GlobalActivityStateDecoded1624                 0x658
  HostActivityBubbleState84                    0x054
  uint32 initialWorldControllerSliceOrdinal    0x004
  uint32 initialWorldControllerSliceKey        0x004
  uint32 activityResourceChecksum              0x004
  GlobalActivityStateTail1528                  0x5f8

GlobalActivityStateTail1528
  valid/padding                                0x004
  GlobalActivityStateVariableMap1204           0x4b4
  uint32 unknown518                            0x004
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

The required u32 at `+0x518` is `Unknown518` in Go, retaining JSON
`VariableStateHash`. The [bounded native and naming
review](../progress_logs/2026-10-26-visual-semantics/infrastructure/variable-state-hash032/source-review032.json)
confirms that the native constructor initializes it to `811c9dc5` and the
examined paths store or forward it. The old `variableMapStateHash` annotation
did not establish an algorithm or decision consumer. Its meaning and indirect
effects remain unresolved.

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
| `0x263..0x26c` | `+0x054` | biased 10-bit value `24` | initial world-controller slice ordinal; may also encode the startup insertion choice |
| `0x26d..0x28c` | `+0x058` | `0x811c9dc5` | paired initial slice key; empty FNV in Tower and plausibly the spawn-point identifier |
| `0x28d..0x2ac` | `+0x05c` | `0xdf967705` | activity-resource compatibility checksum |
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

The [native checksum validation](../progress_logs/2026-10-26-visual-semantics/infrastructure/resource-checksum001/source-proposal001.json)
at `00272a78` compares `+0x5c` with the resolved activity asset's header word
`+8+4*role`. A mismatch reports error5 with the literal `activity checksum
mismatch` and skips that role's bubble reconciliation. An unresolved `-1` asset
defers the comparison. This supports the serving name `ResourceChecksum`; it
does not establish a CRC/hash algorithm or an independently authored visual
parameter. No invalid-checksum gameplay trial is needed for this source role.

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

The accepted [cold Tower contrast](../progress_logs/2026-10-26-visual-semantics/infrastructure/environment-consumer-batch006/result017.json)
qualifies only resource-map slot2: State[2] `0 / -1 / 0` changed the same
guarded doorway route from Hangar map2/Current16 with visible Roni 55-30, to
map0/Current0 with a ghostlike view, then restored the normal Hangar and Plaza
round trip in a fresh process. Complete initial native records differed only
in that selector and WorldServerTime. The shared earlier request0 was retained
in the chronology; only A/A2 superseded it with request16. This establishes
the exact cold map-selection consequence, not a graceful disabled barrier,
hot-update behavior, other selector meanings or a production defect. Guarded
travel, fresh lifetimes, owned compiled-cache reuse and the disclosed opaque
physics-word difference remain part of the evidence scope.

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

The same key has broader D1-native context. The qualified startup-global
`0x80b1a06d` payload (class/ref `0x80802951`, SHA256
`f34c3749d4ff9622e9c2aaedd0e49663c2f1bc3f4199369aa513d215e4e8b3ec`)
contains **53** typed `0x808007cb / 0xb3e043b7` Boolean assignments, all false.
This count applies to that exact payload, alongside other gameplay tuning
variables such as the independently resolved `ability_recharge_rate_scalar`.
Selected initializers and the later S01 map form distinct layers; Tower's
initializer supplies this key with true.

The [bounded native review](../progress_logs/2026-10-26-visual-semantics/environment/boolean-key-consumer-review001.json)
has not joined this key to a decision reader. The recovered name and the
initializer values do not prove gamepad-inactivity behavior: the known native
input-watchdog path reads controller mode, input ages and configured thresholds,
but no edge from this key was established. This is not an unused-field finding;
keep the recovered label and the consumer gap separate.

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

### Normal Personal-Respawn Real Recipient

[Root review 207](../progress_logs/2026-10-26-visual-semantics/environment/personal-respawn-cold-accepted-013.json)
qualifies one keyed Real consumer: cold initial `0x1f8692de` values 3 and 7
reach the native current/effective maps and initialize the unrestricted personal
death counter to 90 and 210 at 30 Hz. Original Guardian Down images show a
countdown and then ready. These are game-clock seconds for this recipient;
`ActivityVariableValue.Real` remains a generic IEEE-754 scalar with no universal
units. The native authored baseline is 5; the disclosed private initial hook
changes only this keyed input while preserving the original S01 siblings apart
from the ordinary fresh-session timestamp.

A2 restores native value 3 but has no repeated death/countdown, so a full visual
3/7/3 return is unverified. The prior hot S01 resend reached the wire while the
current mirror/effective map retained the old state; this cold result does not
establish hot-update application. Darkness/co-op keys, F34 wipe timing, other
keyed Real recipients and exact wall-clock duration remain separate. Final
cleanup stops the temporary process/core and restores configuration; no live
recovery of effective default 5 is claimed.

One separate [keyed Boolean source
consumer](../progress_logs/2026-10-26-visual-semantics/environment/keyed-boolean050/consumer-review050.json)
is now joined for `7005ebae`, whose existing FNV1 label is
`join_in_progress_dead`. The installed startup asset has four exact typed true
assignments. At `003ab830`, an effective-map lookup validates the native Boolean
type before reading its payload. With common F16 Phase3, an existing pending
player bit and the F34/map restriction predicate, true selects `0071c020`, which
initializes the personal/revive counters. Separate companion `62da8b8a` can select
that branch without the restriction predicate; it has no independent result in
this review. Nearby getters for `7ea192d2` and `9cb6c092` are different bindings.

This is a source contract, with no actual join, dead-player presentation or
countdown observation. It does not qualify another Boolean key, establish a
universal polarity, or resolve the `allow_idle_controllers` consumer gap.

The [accepted SpawnOverrideSlice contrast](../progress_logs/2026-10-26-visual-semantics/environment/consumer-priority016/paired-result019.md)
qualifies a separate normal personal-respawn selector. At Spire/Current8 with
explicit group `4fbe0667` and actual nonempty player fallback `e65d6fee`, slice8
keeps the gantry group; slice-1 takes the native fallback getter and produces
the lower landing. Both complete selected calls join the full player identity,
selection-time fallback and passed group to actual respawn C12/journal receipts
and fresh owned bodies. Independent F16 decoding isolates offset4c8.

This uses a disclosed synthetic initial lower spawn from the same earned Cayde
snapshot, typed owned-weapon preparation, bounded ammo refill and ordinary
controller death/respawn. The source trace uses static PPU diagnostics; LLVM is
restored afterward. Other positive slices, groups, maps and spawn modes remain
unqualified, and no earned checkpoint, completion, reward or other field grade
follows. Postlanding fallback alone is not the selection-time witness.

The `Initial0` and `Ready1` lifetime labels describe observed server startup
stages. The [retained normal startup association](../progress_logs/2026-10-26-visual-semantics/environment/lifetime-startup089/meaning-limit089.json)
joins complete phase0→1→3 records with owned, explicitly present F12 feedback.
Distinct native numeric0/1 meanings remain unqualified by the
[bounded callback/getter review](../progress_logs/2026-10-26-visual-semantics/environment/lifetime-startup089/native-boundary090.json).
Packet/feedback ordering alone is not phase-specific visible validation.

The [accepted PhaseIndex notification contrast](../progress_logs/2026-10-26-visual-semantics/environment/phase-index021/result026.md)
qualifies conditional native body recreation. After ordinary selfrocket death
at the normal Crota entrance, typed effective `6fe14f01=true`, no avatar and
`0071aba4=false` are measured before one isolated index0→1 publication. A new
owned body and visible revive/firstperson follow without Square; the held-index0
control stays down until ordinary Square. All other F16 authority fields remain
held, including the entrance phase/hash/map/spawn tuple. This is synthetic
notification validation, not Abyss progression or numeric phase-array selection.
No transient action52/kind3 was sampled and no `player.respawned` mission event
was emitted in the treatment. The native body recreation and original images
support the effect; ordinary manual-respawn telemetry and companion fields
remain separate.

The [accepted lifetime Boolean pair](../progress_logs/2026-10-26-visual-semantics/environment/lifetime-boolean027/result027.md)
isolates inline `SensorParameter.Boolean` at `6fe14f01`. Both legs separately
stage a one-entry F16 parameter while alive and read the final effective map
before ordinary death and the later index0→1 notification. False stays down
with no native avatar through the measured samples; true recreates an owned
body with a visible revive and firstperson return without Square. The complete
407-bit original stage and index records differ only at the Boolean payload
bit; all other effective-map words match. Source ordering matters: the callback
notifies an index change before rebuilding changed parameters, so those writes
cannot be combined. This qualifies that key and recipient only, with the
synthetic entrance tuple held. It does not qualify the separate S01 Boolean
declaration, other keys, transient kind3 observation or mission respawn telemetry.
The false leg's last native sample is 16.675 seconds after the original index
record, followed by ordinary Square at 19.674 seconds; it is not a 20-second
post-index hold.

The [cold S01 Boolean observation](../progress_logs/2026-10-26-visual-semantics/infrastructure/boolean-player-interaction036/result083.md)
separately qualifies `ActivityVariableValue.Boolean` through key `6fe14f01`.
Complete original S01 false/true values reach the live options copy and final
explicit `80800004` effective map, with later F16 parameter/modifier layers
empty. After real rocket death, the same complete 341-bit index0→1 notification
leaves false without an avatar through the measured samples, while true
recreates a new owned body and first-person view without Square. This is bounded
observation: fresh A used initial checkpoint ordinal-1 and restarted B used0;
world time also differs. It is not an isolated Boolean-only pixel contrast or
an A2 restoration. No server `player.respawned` event accompanied the native
recreation. Other keys, joining-counter/paired-revive decisions, typed variants
and the distinct F16 parameter declaration retain their own scopes.

The [separate lifetime hash source path](../progress_logs/2026-10-26-visual-semantics/environment/lifetime-phasehash028/proposal028.json)
qualifies reporting context only. The common F16 hash is stored at snapshot
`+b1b8`; both dispatch parents pass snapshot`+8`, so the encoder copies that
same word from relative`+b1b0` into a generated kind`0x25` outbound object.
Snapshot filling is probability/configuration gated. This source chain does
not establish an emitted report, its schema or retail field label, or an
authored phase selector/rendered effect. `PhaseHash` retains its current name
and native visual N, separately from the accepted index/Boolean effects.

### The Shared 12-Boolean Block

The October 3 package pass located the complete hash-to-runtime-flag mapping
in active 80a60da7 (80801843, entries 80801739). In particular, 42cf25b4 links
to runtime09cb / selected history617, and the final three hashes link to
history618–620. Runtime flag checks at 00c5be38/00c5be74 accept only native
byte2 (biased wire-history value3), not every nonzero value. The server now
projects these four keys from the same selected-character history used by
investment resources; obsolete independent `activity_global_*` values cannot
override them. Human names and retail conditions that write these flags remain
unknown. The first eight flags have source-kind0/indexffff in80a5f24a, are absent
from the selected-character source table, and retain explicit input policy.

The export is an **activity-lifetime snapshot**, not a continuously evaluated
view of character history. In June16 Warmind, history617 changes at frame55865,
but 27 later same-admission global rows retain0000; the next cinematic at61499
uses1000. In July30 Mars, history618 changes at40168, but 59 later global rows
retain1011; the next Tower admission at45212 uses1111. Repeated joins and
transport recovery preserve the old map; a new activity samples current state.

Ownership also matters: 86 June16 Tower rows carry1111 while the local history
is0000/1000, but their S06 world-owner hardware identity differs from the local
C00 identity. They cannot serve as an oracle for that visitor's history. Shared
Tower guests consume the host's existing globals. This is not evidence for an
OR/AND merge of all room members' history; that broader retail policy remains
unrecovered.

A one-off audit projected the four values from persisted native history through
production generation and reserialized all756 locally owned S01 bodies across
June8, June16, July28 and July30 byte-identically. It sampled history at admission
and excluded the86 foreign-owner rows; no permanent full-payload mirror tests
remain. See `investment-policy.md` and
`captures/ps3/analysis/20261003-investment-semantics/global-history-capture-parity.txt`.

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
| `0x13bde3ae/af/ac` | `unknown_global_bool_0/1/2` | Initially all false; `ae` is true in September 11 Patrol. Hash algebra is consistent with one unknown name ending in `0/1/2` |
| `0x78c87fdd` | `reserved_or_unobserved_global_bool_3` | Always false |
| `0xcad58de0/e3` | `reserved_or_unobserved_global_bool_4/5` | Always false; hashes are compatible with a numbered/name-family pair but do not prove one |
| `0x4bf49688` | `reserved_or_unobserved_global_bool_6` | Always false |
| `0xd97716a8` | `reserved_or_unobserved_global_bool_7` | Always false |
| `0x42cf25b4` | `character_story_gate_early` | First of the four observed to become true; Moon-unlock-shaped, but not proven to mean Moon |
| `0x8d2661a5` | `character_story_gate_intermediate_a` | Always changes with the next hash in available captures |
| `0x3f6557c9` | `character_story_gate_intermediate_b` | Always changes with the preceding hash in available captures |
| `0x039c3505` | `character_story_gate_late` | Last observed false bit; becomes true after further Mars progression, but not proven to mean Mars |

In that earlier corpus, all first eight common booleans were false. The
September 11 PS3 Patrol capture (`20260911-192704`, primary connection 2,
frames 4681 and 5427) subsequently has `0x13bde3ae = true`. Its meaning
remains unresolved; the earlier `reserved_or_unobserved` label is no longer
evidence that it is unused. The other previously unobserved flags could belong to expansion, playlist, tutorial, account, or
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
| `mission_touchdown` / public The Dreadnaught | `272` | `272` |

These are short IDs into the active Activity-node table, not arbitrary
ordinals found beside roots in an activity package. In particular, the
hiveship package's contiguous root ordinals `83..92` must not be copied into
this field as a family: active short ID `83` resolves public activity
`0x670ac18a` (The Summoning Pits), whereas active short ID `272` resolves
public activity `0xbe2a2b4d` (The Dreadnaught). Patrol short ID `91` happens to
join correctly, but that does not validate the surrounding package-local
sequence.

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
`notes/newer-bungie-types-cross-title-re.md`. The field is a server-supplied
per-instance timestamp. Native `001d9038` adds elapsed simulation
seconds to estimate absolute server time, and its immediate caller `002fc8f0`
can normalize that estimate into a repeating phase with a supplied period. The
period, indirect registration and visible binding remain unresolved; this does
not establish a relation to Tower daylight. See the current conclusion and
[bounded consumer proof](../progress_logs/2026-10-26-visual-semantics/environment/native-server-time-reader/consumer-proof.md)
in the Tower time investigation.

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

| Capture/activity | Body bytes | Bubble count | Initial ordinal `+0x54` | Initial key `+0x58` | Field `+0x5c` | Variables | Active index | Scenario |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | --- |
| `20260608-231701`, Tower | 302 | 5 | 24 | empty FNV | `0xdf967705` | 13 | 1 | `city_tower_default1` |
| `20260728-122404`, Venus | 342 | 29 | 80 | `0xbac57d4b` | `0x31a42294` | 14 | 184 | `act_venus_m02_southern_tides` |
| `20260730-222358`, Highway | 383 | 22 | 113 | `spawn_highway_ch1` | `0x8fe07299` | 18 | 161 | `act_cosmo_m0_highway` |
| `20260730-222358`, cinematic | 367 | 4 | 25 | empty FNV | `0x14cda256` | 16 | 162 | `cine_reveal` |

Three independently created June 8 Tower instances have identical prefix
fields `+0x54/+0x58/+0x5c`; only their sampled worldserver time changes. Those
three members therefore look activity/configuration-derived rather than
random per-instance seeds.

Related-build activity-startup types and the traced D1 state-2 bootstrap give
focused interpretations for the three prefix members:

| D1 native member | Related-build candidates |
| --- | --- |
| `+0x54 initialWorldControllerSliceOrdinal` | runtime initial-slice ordinal, plausibly selected by the insertion-point index |
| `+0x58 initialWorldControllerSliceKey` | paired slice/spawn key; related-build candidate is initial spawn-point name |
| `+0x5c activityResourceChecksum` | D1 directly validates the resolved asset header; the earlier related-build phase/slice-name guess is superseded |

The D1 1.24 state-2 caller obtains this persistent object through `0x001da240`
and reads `+0x54/+0x58` at `0x00352678/0x0035267c` before calling world-
controller setter `0x00352138`. Run 378 passively observed that setter store at
`0x00352294` with native Mars ordinal `0x91`, immediately followed by the
world-controller producer at `0x00354240`. Thus the pair demonstrably seeds
the initial world-controller slice selection. The caller can override it from
outer-controller `+0x368` or a launch-intent singleton, so a later override is
still possible. Runs 379 and 380 then changed only the emitted pair to
`0x48/0x811c9dc5`; all five target rows decoded correctly and the state-2
setter received `0x48`, directly confirming this wire-to-native path for the
projected target as well. The valid run-380 repeat did not reach producer
`0x00354240`, localizing the next blocker to world-controller ordinal
resolution/readiness/state gating after the setter. The exact resource-facing
distinction among insertion point, slice set, and spawn remains unresolved for
the `+0x54/+0x58` pair. The separate `+0x5c` checksum recipient is established
by the validation above.

The current Go field for `+0x58` is `ReferenceHash`, retaining the legacy JSON
key `SpawnHash`. The [native reference path and compatibility
checks](../progress_logs/2026-10-26-visual-semantics/infrastructure/reference-hash-name031/result-proposal031.json)
establish its independent hash operand: `00352138` stores it at pending
reference `+4`, the transition swaps the pending and active records, and normal
C15 reports the current/requested reference hashes. The server also echoes
later `Current.Hash` into this field. A native spawn-selection relationship
remains unresolved; F16 named spawn-group validity does not establish S01 input
validity. The `+0x54` operand is now `ReferenceIndex`, retaining JSON
`InsertionPoint`. Native bootstrap copies that operand to both reference
members; later production echoes `Current.Index`, while the dormant
`CurrentReference` API branch still copies `Ordinal`. The [naming
correction](../progress_logs/2026-10-26-visual-semantics/infrastructure/reference-index-name034/result-proposal034.json)
preserves that behavior and does not make general C15 `Ordinal` and `Index`
equivalent or establish a spatial insertion-point effect.

Run 382 resolved the readiness half of that ambiguity. At the fifth exact
target global row, ordinal `0x48`'s table entry changed from
`0x80b52003/0x000002ec` to `0x80d00042/0x000004bc`. Resolver status was `2`
through `+5.003s` and `3` at `+10.010s` and `+20.009s`. A final full-table
enumeration found only `0x48` in the registered bitset; current/loading were
both `-1` and the special/failure bitsets were empty. Thus the projected
global state does start and complete the target resource load. Its missing
`0x00354240` producer is a decision-time/re-notification problem or another
world-controller gate, not permanent ordinal-resolution failure.

Run 383 proves that readiness alone does not make an unchanged global-state
response re-enter this chain. A sixth exact 351-byte target row arrived
`12.445975524s` after the fifth original, with ordinal `0x48` already status
`3` for `2.410825646s`. It produced neither another target-handler hit nor a
second `0x00352294` setter. The global-state consumer therefore de-duplicates
the identical value or does not own the later producer trigger. Do not treat
repeating an unchanged kind-`0x01` response as a general world-controller
notification mechanism.

Run 387 further separates global-state/resource work from world-controller
scheduling. The target setter received projected ordinal `0x48`; that ordinal
loaded and became the only ready resource, but the native polling body at
`0x00354144` was never called. Native Mars Run 385 called the same body 23
times from `0x00355750` until its ordinal became ready. Thus the projected
kind-`0x01` state is sufficient to select and load the target resource, but it
does not reproduce the caller-side goal/member notification that keeps the
native initial-slice transition active.

Native Run 391 later reproduced that control with 22 same-caller polls and two
ordinal-`0x91` producers, so the missing target poll is not explained by a
stale or broken native replay. Runs 393--395 explored two earlier bit-`0x40`
phase functions, but Run 397 corrected their relationship to the poll. In a
fully valid native Mars lifecycle, all 21 `0x00354144` entry captures had
outer-controller flags `+0x8a=0x80`, never `0x40`; the replicated-byte test at
`0x00355624` also selects bit `0x80`. Consequently the bit-`0x40` phases are
preceding work, not the final poll-admission path.

The actual local `0x80` promotion is at `0x0035164c`/`0x00351650` in function
`0x0035149c`. It resolves the outer controller's secondary ordinal at `+0x130`
and requires status 3 before a series of local activity/roster gates; on
success it sets `+0x8a |= 0x80` and requests phase 7. Function `0x00351a20`
calls it at `0x00351de0`, and the owner scheduler calls `0x00351a20` at
`0x00353ce8`. The current target-side discriminator is therefore whether this
local bit ever appears after projected ordinal `0x48` becomes ready. A missing
bit places the blocker at or before these status-3/local gates; a present bit
with no `0x00354144` call would move it to local-to-replicated propagation or
the remaining caller latch/phase gates.

Run 398 selects the missing-bit branch. In a fully valid target lifecycle,
`+0x130` remained `0x48`, the resource changed from status 2 to 3, and
outer-controller snapshots remained `+0x88=1`, `+0x89=2`, and
`+0x80=0`. Flags changed from `0x04` while loading to `0x00` once ready, but
never acquired `0x80`. This is downstream of the projected
`GlobalActivityStateDecoded1624 +0x54/+0x58` pair and resource readiness. It
does not yet identify which local activity/roster gate blocks the promotion.

Run 399 passed the directly stored promotion gates at its coherent ready
sample: `+0x1d2=4`, `+0x13c=0`, `+0x141=0`, `+0x8a & 2=0`, and
`+0x490=-1`. The first four values do not exclude the writer; `+0x490=-1`
routes to another helper. The remaining causal boundary is therefore
`0x0034b030(2,0)`, the value obtained earlier from `0x0033502c(1,1)`, and,
if both permit continuation, `0x00336410(0,0)`. The +20-second reads crossed
a reset and must not be treated as an atomic structure snapshot.

These are not opaque checks. `0x0033502c(1,1)` reads activity-slot state
`+0x4e0` using the selected slot table, while `0x00336410(0,0)` uses the same
table and slot `+0x550` handle to resolve the selected activity object.
`0x0034b030(2,0)` tests manager index 2's active double-buffer word at
`+0x8478`. Thus the current failure is linked to activity-slot/manager state
that older Oasis runs had already implicated, but the exact helper values at
the ready epoch still require one read-only snapshot.

Outer byte `+0x13c` is derived, not transmitted directly. At the state-2
setter, `0x003522d8` stores the result of `0x003374c8(selectedOrdinal)`. That
helper resolves ordinal-backed resource metadata through `0x00337364` and
returns whether the resolved record's first byte is nonzero. The target stores
zero at selection time and retains it after ordinal `0x48` becomes ready,
which explains why `0x0035149c` takes the helper-dependent fallback branch.
It does not yet prove native Mars stores one or that forcing the byte would be
a correct fix.

Static callback `0x002fd014` uses the same predicate in a publication path
associated with literal `in-public-bubble`, plus `true`/`false` literals.
Accordingly, the best current name for outer `+0x13c` is the selected
ordinal's retained `in-public-bubble` result. Target zero may indicate that
the projected ordinal's resolved resource metadata differs from the native
carrier, but only a native comparator can establish whether zero is abnormal.

Run 400 resolves the first helper in the fallback chain: manager helper
`0x0034b030(2,0)` returned zero and therefore passed. Its slot-helper snapshot
was incomplete because a too-narrow watcher cap rejected stable index-table
pointer `0x601548e0`, even though the same run routinely and successfully
read resolver allocation `0x60155c80`. No value is claimed for
`0x0033502c(1,1)` or `0x00336410(0,0)`. The next run should alter only that
read-only address validator and retain all target lifecycle gates.

Address note: `0x003374c8` and `0x00337364` are the exact v1.24 addresses.
The similar passive-trace PC `0x00333764` is a different function.

Run 401 is not global-state evidence. Its timed prelaunch inputs ended at
character select, so the card gate correctly suppressed Launch and no target
row or helper snapshot existed. Permit one unchanged clean-process repeat of
the corrected watcher before revising the target-state hypothesis.

Run 402's repeat reached all target/resource gates but failed the exact
selected-account request order (`...15 30 25` versus `...15 25 30`). Its raw
coherent helper values (`0`, `-1`, nonzero selected object) are not causal
global-state evidence. The next clean discriminator is native Mars with no
authority override: if native retains `+0x13c=1`, it bypasses the helper chain
that the independently valid target runs enter with `+0x13c=0`.

Run 403 did not validate that discriminator. Its native lifecycle had reordered
opening requests and only one producer, although raw coherent samples kept
`+0x13c=0` while ordinal `0x91` progressed `2 -> 3`. More importantly, the
fifth-kind-`0x01` window was after the first polling/producer phase, so its
nonzero selected-object helper is post-promotion state. Replace the fixed
window with a read-only change timeline that orders resolver readiness, slot
state/handle appearance, bit `0x80`, and helper return transitions.

Run 404 ended before Launch and contributes no global-state evidence. Its sole
native frame did show the correct Mars card, but the start environment omitted
the run-local headless screenshot path, so the capture helper timed out while
RPCS3 wrote the default `/tmp` file. One corrected repeat may change only that
path wiring; retain the same 30-second change timeline and Run391 validity
requirements.

Run 405 reached the timeline but is not global-state evidence. The scalar PINE
reader opened 39 socket connections per sample and exhausted RPCS3's descriptor
budget after about 10,000 requests, causing package-open `errno=24`, SPU faults,
and loss of posttrace/render validation. Its seven state-change rows remain raw
only. The next observation method must batch each candidate's reads into one
PINE frame and pass the complete native validity gates before any ordering is
assigned.

Run 406 validates the one-frame observer and descriptor budget, but not the
global-state ordering. Its protocol ended in `lime`, and its passive dumps were
empty because the launch used unrecognized `RPCS3_D1_TRACE_PCS` rather than
`RPCS3_D1_TRACE`. One path-identical repeat may correct only that environment
name and must reject an empty prelaunch dump before Launch.

Run 407 validates the native timeline itself. The complete Run391 control
passed, including the exact first six requests, kind `0x20`, contexts
`[4,8,11,17,20]`, native Mars identity, `0x91/2` setter, 22 same-caller polls,
two ordinal producers, exact passive-ring prefix, and non-error transition
rendering. The selected role-0 object was already nonzero in the first row and
remained nonzero when ready ordinal `0x91` and outer bit `0x80` appeared at
about +24.727 seconds. The former selected-object timing hypothesis is false.

The exact static path has an alternate bypass, now confirmed by Run409. After
the manager and role-1 gates, `0x0035149c` reads outer `+0x490`.
When it is not `-1`, equality between byte `+0x1d0` and the derived byte at
`outer + *(outer+0x3b4) + 0x4c8` skips `0x00336410(0,0)` and reaches the local
bit-`0x80` writer. When `+0x490==-1` or the bytes differ, the nonzero selected
object rejects that path. Valid target Run399 had `+0x490=-1`. At native
Mars's first coherent bit-`0x80` transition in strict-valid Run409,
`+0x490=145`, `+0x1d0=1`, and the derived byte was `1`, with no same-row input
change. Native therefore uses the equality bypass; the difference is not
selected-object creation time or an unobserved alternate writer.

The writer of this secondary record is `0x00351df0`. It resolves the selected
role-0 activity object, refreshes outer `+0x3b4` from that object, and scans 40
records of stride `0xd8` at selected-object `+0x2e50`. When a record's leading
identity equals outer `+0x138` and its byte at dynamic offset `+0x38 + +0x3b4`
equals outer `+0x1d0`, the whole record is copied into outer `+0x490`.
Consequently the valid target's retained `+0x490=-1` is evidence that its
selected activity object does not publish a coherent record for the projected
secondary identity/epoch. This is a concrete downstream state still missing
from the server-driven global-state substitution.

That selected-object region is not an unknown local-only cache. The object
returned through `0x002751d4`/`0x002765f8` contains the decoded selected-account
kind-`0x0b` `replicate_membership` state: a header, 20 group-like records, and
40 member-like records of stride `0xd8`. The consumer's source at wrapper
`+0x2e50` is the first member-like record in the decoded object at wrapper
`+8`. This establishes a concrete cross-message contract: projected kind
`0x01` secondary identity `+0x138` must have a matching kind-`0x0b` member
record and current indexed byte before the controller can populate `+0x490`.

Run 408 is instrumentation-invalid and adds no native value. At activity-
connection bootstrap, outer `+0x3b4` was still the legitimate sentinel
`0xffffffff`. The observer rejected the modular guest calculation as host
uint32 overflow, consumed 50 bootstrap frames, and stopped before an ordinary
sample. The correct emulation is to truncate `outer + rawOffset` to 32 bits,
then apply `+0x4c8` and validate the resulting address. Do not treat Run408's
absence of a bit transition as outcome D.

Run 409 implements that modular arithmetic and passes the complete strict
native control. Its one-frame 45-operation observer completed 1,056 ordinary
and six bootstrap frames. The native secondary record populated before
promotion, and the first coherent bit-`0x80` row at +24.802101292 seconds had
the non-sentinel/equality tuple `145/1/1` with no same-row bypass change. This
selects preregistered outcome A. The controller's target failure is now tied to
the missing kind-`0x0b` membership record coherent with projected kind `0x01`,
not merely correlated with it. The next server experiment should operate on
the authoritative membership row and preserve its internal record coherence;
it must not force local `+0x490`.

That experiment is isolated under
`patrol-plains-oasis-primary-bootstrap-slice-local-status-membership`.
Connection 20's two early membership bodies encode biased secondary key
`0x80000091` at exactly body bits `0x71`/`0x137` (1704-byte row) and `0x8a`
(1680-byte row). The mode projects those occurrences to `0x80000048`, leaves
primary `0x80000090` and all remaining bits intact, and otherwise inherits the
strict-valid Run399 topology. Capture-backed tests prove those exact deltas and
that the old mode is unchanged. The next live result distinguishes key absence
from mismatched member payload state: `+0x490=0x48` proves keyed-record
selection; persistent `-1` means the chosen wire occurrences are insufficient.

Run411 supplies the target-side raw transition. The projected kind-`0x0b`
identity made `+0x490=72` while `+0x1d0` and the derived byte were both `1`.
At the first coherent promotion row, outer `+0x8a` changed `0x04 -> 0x80` and
resolver ordinal `0x48` changed loading/status 2 to ready/status 3; it
subsequently advanced to current/status 4. Polling, producer, and kind `0x20`
followed. Run411 remains formally ineligible because its first-six request
order missed the preregistered Run399 gate, but the ready-to-current sequence
corrects an instrumentation assumption: a final ready-set snapshot need not
retain an ordinal already consumed as current. Use the coherent transition
event for later validity gates and preserve the final state as an outcome.

Run412 repeats the same target sequence independently with 25 polls and one
producer. Its resolver event series includes loading, ready, and current for
ordinal `0x48`, and its wire/member/equality inputs match Run411. This resolves
kind-`0x0b` member coherence as the former producer blocker. The two preserved
30-second frames do not resolve the next stage because current selection
occurred only about two seconds before capture/cleanup; retain world/slice
instantiation and rendering as downstream unknowns rather than inferring a
stall from the black transition frame.

Run413 resolves that downstream observation as an error rather than a stall.
The exact target lifecycle reaches current `0x48`, then the activity client
disconnects roughly 0.43 seconds later and displays `lobster` by current +5
seconds. Its first role-2 setter and producer remain target-consistent, but a
later role-6 setter uses carrier ordinal `0x91` before the activity-resource
path again transitions `0x48`. The terminal authority/leave burst also carries
leading state `0x09`; strict native Run409 uses `0x12` and keeps its activity
connection. Thus kind-`0x01` plus projected kind-`0x0b` is sufficient through
promotion/current selection but is not yet coherent with the post-current
role/authority state. The source of that role-6 input is the next static and
server-message boundary; do not reinterpret this as another primary global-
state checksum or membership-key failure.

The role-6 input is now localized one step earlier. Caller `0x00353760` reads
pending ordinal/key/flag from world-controller `+0x3a4/+0x3a8/+0x3ac`; local
function `0x0035097c` conditionally writes that triple at
`0x003509c4..0x003509cc`. Its incoming ordinal/key/flag and caller LR are the
minimal runtime evidence needed to identify which decoded event or state row
still queues carrier `0x91`.

Run414 produced no runtime evidence for this question. The delegated input
scripts overlapped because yielded command-session handles were discarded;
the client remained at Character Select, activity TCP never connected, and
Launch was withheld. This is an automation-invalid run, not a negative trace
result. The same read-only trace experiment remains next after strict
serialized navigation and an Exclusion Zone card gate.

Run415 validly resolves the ordering. The terminal helper reaches its
all-gates-success path and `0x00339440` stores state 6 before the target
runtime/setter/producer/transition sequence. The event-record caller at LR
`0x003ae068` queues ordinal `0x91`, key `0x811c9dc5`, flag `1` only afterward;
that value feeds the role-6 setter before peer leave. The later carrier
inconsistency therefore cannot explain the earlier leave-pending transition.
The current boundary is the aux selected-account readiness overlap consumed
by helper `0x0027284c`, to be compared against a valid native Mars load at the
same phase.

Run416 performs that comparison and shows the helper/state-6 prefix is normal:
native Mars repeats it, renders, and retains the activity connection. The
actual split follows the later role-6 setter. Native current, queued role-6
ordinal, both producers, and both transitions are all `0x91`. Target current
is `0x48`, but its local launch event still queues role 6 as `0x91`; the
status-3 producer poll cannot submit that unresolved source ordinal and peer
leave follows. Global activity state can therefore promote a substituted
target through current without replacing every later consumer of the original
client selection.

Run417 does not yet prove when that original-selection event was installed.
Its retained one-shot copy input is Mars-shaped (state `2`, flag `1`, ordinal
`0x91`, key `0x811c9dc5`), and its later queue destination is the same tuple at
state `1`. However, per-frame adapter tracing overflowed both retained history
limits and removed target runtime/first-setter ordering. Treat this as record-
content evidence only. The corrected discriminator traces the one-shot copy
path `0x003adfe0` without its 560-hit adapter/inner callers and requires a
complete unwrapped cross-PC ring.

Run418 passes that discriminator. The one-shot Mars-shaped copy occurs after
the client's correlated join sender but before target runtime and the first
`0x48`/role-2 setter. Target global activity state is therefore causally late
with respect to this local launch-intent object. It remains sufficient to
promote `0x48` through ready/current, but it is not the owner of every launch
consumer and cannot overwrite the already materialized `0x91` event. Future
work should trace the incoming record's author or an earlier server-owned
group transition, not add another field to the late global-state projection.

The copy source is statically addressed as `activity_client+0x5080`, with its
destination at `activity_client+0x20`, by updater `0x001da1d4`. Provider
vtable slot `+0x84` resolves through `0x0057c4b0` to the state-machine copy at
`0x003adf8c`. The large activity-client core itself is initialized by
`0x001d9f34`; this is distinct from producer/update function `0x00392f60`.

The earlier interpretation of Run419 as a hot constructor/builder trace was
wrong. Function `0x00392f60` is a repeated update over the object stored at
`0x01adbdf4`: it clears that object's `+0x5080` record on every call, asks
`0x00733454(0)` for a local slot, and branches directly to shared return site
`0x00393178` when the slot is `-1`. That no-slot branch explains the 2,908
pre-Launch hits at `0x003930b4` and `0x00393178`. The actual guarded builder
call at `0x00393174` had zero pre-Launch hits. When the slot exists, it indexes
a `0x2930`-stride entry, resolves field `+0x262c`, and passes the resulting
resource object plus destination `object+0x5080` to `0x0038d068`. Builder tail
`0x0038d3f0` is the unique completed-record checkpoint.

Run419 therefore remains instrumentation-invalid for chronology, but it does
not show that the actual builder call is hot. Nor can heap addresses from
different runs prove that `0x00392f60` operates on a different object from the
one later observed at `0x003adfe0`. The next phase-local discriminator traces
only `0x00393174`, `0x0038d3f0`, and `0x003adfe0`: equality between builder
destination `r4` and copy source `r4`, with a Mars-shaped builder tail before
the copy, proves this is the exact local event producer. A differing pointer
or a copy with no builder call falsifies that link.

This apparent colder predecessor is real code but not active in this launch
flow. Investment-state delta handler `0x0047f8b8` can react to the broad
selected-row activity tuple at `+0x29a0/+0x29b8`, build a 0x34-byte descriptor,
and copy it into `investment_activity_selection_manager` at `0x004801c0`;
world path `0x0037062c` can consume that manager at `0x003706c0`. Run420
pre-armed both sites before boot and observed neither through login, orbit,
Exclusion Zone card selection, Launch, target current, and peer leave, while
all lifecycle sentinels remained valid. Zero/zero is an elimination result for
this candidate, not a pre-window timing result and not preregistered Outcome C.

The broad-row memory layout is now explicit: the 20 runtime/equipment keys are
at `+0x2900..+0x299f`; `+0x29a0` is `root.0.6.0`, the same Activity-node short
that `patrol-plains-oasis-mars-prep` rewrites from Mars `193` to Plains `92`.
There is no evidence for a second independent short at that offset.

Run422 proves that the final preparation rewrite reaches the wire but misses
the activation boundary. The matched experiment changed native context-536
`193/15` to Plains `92/8` with no unintended broad-row byte changes, yet both
control and experiment retained the same two `0x0048007c` activation captures:
`190/12` and `192/13`. The selection-manager writer `0x004801c0` and resource
updater sites `0x00725810`/`0x0038cd3c` were complete observed zeros in both
runs, while the later event remained Mars ordinal `0x91`.

Those activation tuples come from the initial main-session selected-character
burst, not the post-Launch preparation response: exact schema-bit scans locate
`190/12` in context 223 and `192/13` in contexts 492/498, about 111 seconds
before context 536. Therefore `patrol-plains-oasis-mars-prep` changes a
causally late state copy.

Run423's `patrol-plains-oasis-mars-activation` mode changes the right boundary.
Exact contexts 492/498 decoded as `92/8`, final context 536 remained `92/8`,
and the second `0x0048007c` activation changed from native `192/13` to target
`92/8`. The later event nevertheless remained byte-identical Mars `0x91`, and
manager writer `0x004801c0` remained zero. Global/selected-character state can
therefore drive the target through activation as well as resolver current,
but activation alone does not replace the local launch event.

The immediate boundary is now the post-activation validation chain inside
`0x0047f8b8`, between `0x0048007c` and `0x004801c0`. It validates definition
type `0x811c9dc5`, local activity-world presence, an active-table short-ID
match, a nonzero definition member, and optional subsystem membership. Trace
the straight-line success checkpoints for native `190/12` and target `92/8`
before changing any more resource fields.

Run424 traced those checkpoints but did not validly resolve the boundary. Its
two pre-Launch calls (`190/12`, then `92/8`) both passed definition type,
local-object presence, and table availability, then exited before the
short-equality success PC `0x00480100`. A later activity-replay membership
sequence differed from frozen Run423, so the preregistered whole-run validity
contract failed. That later divergence is temporally downstream of the
pre-Launch calls, but the more important comparison error is that native
`190/12` is the bootstrap edge, not the carrier edge replaced by the target.
The corresponding native control edge is `192/13`.

The exact code after `0x004800e4` calls `0x01048074`, which returns the shared
local object's inline member at `r31+0xd8`, reads its signed short at member
offset `+2`, and compares it with the incoming activity short in `r30`.
Run424's two calls shared the same `r31`. Consequently a local short of `192`
would reject both measured inputs while accepting the unmeasured native
carrier edge. The next control must retain early `192/13`, capture
`r31+0xd8`, and compare the `192` checkpoint path directly with frozen target
`92`; no Launch or activity-server phase is needed for that measurement.

Run425 is the valid native control and selects Outcome C. Exact native
contexts 492/498 were `192/13`, and both activation inputs `190/12` and
`192/13` reached getter return `0x004800ec` but exited before equality-success
PC `0x00480100`. The inline object bytes at `r31+0xd8` were
`0000ffffff0000000000000000000000` for both, making the compared signed
short `-1`; the return-pointer capture at `0x004800ec` corroborated the same
address and bytes. The run stopped on the verified Exclusion Zone card with no
Launch or activity connection.

Therefore this handler does not distinguish native carrier `192` from target
`92` during main-session activation, and it is not the author required for
the later native Mars event. Global activity state can drive its activation
input, but the local selection member is intentionally unset at that time.
The current event-author question lies in the independently materialized
`activity_client+0x5080` path, not in another rewrite aimed at
`investment_activity_selection_manager`. The immediate task is to establish
whether guarded producer `0x00392f60 -> 0x0038d068` owns the exact runtime
record copied by `0x003adfe0`; only then should its local-slot/resource input be
treated as the next server-control boundary.

The public-transition phase `0x00354acc` queries matchmaking/controller slot 2
through `0x00340c08(2)` (record stride `0x6368`). Its bit-`0x40` branch accepts
controller status 2 or 3. The received requested member's `Ready` bit separately
permits local-world fallback and schedules flag `0x20`; neither branch proves
that the final polling group requires bit `0x40`. See the
[native member and slot-creation review](../progress_logs/2026-10-17-darkness-implementation/ttk-special-story/queen20-normal-slot/receipt.json).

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
- Determine whether `+0x54` is authored directly as a runtime slice ordinal or
  derived from an insertion-point index before the server serializes it, and
  name native prefix field `+0x5c` from its resource consumer.
- Capture or locate a non-empty optional-index list and identify its four-byte
  records semantically; none occurs in the 19 tracked decrypted files that
  contain global-activity-state bodies.
- Recover names for the remaining variable-map FNV hashes.
- Recover the actual period and visible/content binding of the repeating-phase
  caller at `002fc8f0`; establish any additional lighting or seed consumer of
  `worldserverTimeSecondsSince1970` independently.

## Guarded Event Producer And Activity-Service Settling

Run426 did not reach the guarded producer/copy discriminator and has no A/B/C
outcome. Its setup was otherwise exact: target contexts 492/498 decoded
`92/8`, the Exclusion Zone card was verified, one Launch occurred, and the
complete unwrapped terminal ring contained the navigation sentinel plus join
sender but zero hits at actual builder call `0x00393174`, builder tail
`0x0038d3f0`, and one-shot copy `0x003adfe0`. The activity service accepted
only request kind `0x03`, returned kinds `0x04/0x05/0x00/0x0b`, disconnected
about 1.44 seconds later, and the client rendered `porpoise`. A copy-free
early disconnect is not preregistered Outcome C.

The strongest controlled difference from valid Runs423/424 was post-card
settling time. Those runs waited about 60/81 seconds after the Mars card was
open and about 128/153 seconds after contexts 492/498 before the activity
connection. Run426 waited only about 18 seconds after the card and 85 seconds
after the early rows. Run427 added a measured 90.006-second quiet post-card
dwell with zero input or polling. Its activity request sequence progressed
from opening `03,11,25,15,25,30` through kind `20` and terminal `0e`, and the
copy phase ran. The missing settle interval, not a different response-kind
`0x0b` rewrite, caused Run426's early disconnect.

Run427 is a valid Outcome C for the guarded-producer discriminator. Its
complete unwrapped 13/13 terminal ring retained one `0x003adfe0` copy and zero
actual builder-call/tail hits at `0x00393174/0x0038d3f0`. The copy source was
`0x60245b00`, containing exact state/flag/ordinal/key
`2/1/0x91/0x811c9dc5`; destination-before was `0x60240aa0`. Therefore
`0x00392f60 -> 0x0038d068` is not the author of the runtime record copied in
this launch path. The next task is static enumeration of other writers or
pointer-forming xrefs for `activity_client+0x5080`, followed by a minimal
prearmed writer trace rather than another server rewrite.

Static xrefs also refine the candidate upstream boundary. Accessor
`0x00733454(0)` reads the signed word at `(*(0x01b294f0))+0xcc`. The only
direct remap call identified for that slot table is `0x0073367c`, called from
`0x007230b0` inside `0x00722b44`. Handler case 1 at `0x00925128` calls it only
after two incoming eight-byte identities match the opposite existing peers;
the operation swaps paired manager/resource indices. This is roster-order
bookkeeping, not a destination setter, but it explains how local slot 0 can
select a different `0x2930`-stride resource after membership changes.

## Post-Run427 ActivityClientCore Layout And Phase Probe

The ActivityClientCore source record is now distinguished from the misleading
same-offset global object, but it is not separate from retained membership.
Derived constructor `0x001d9f34` passes `core+0x68` to wrapper constructor
`0x002764bc`, which adds eight and calls `0x001da9fc`. The exact `0x5038`-byte
decoded `replicate_membership` object consequently spans
`core+0x70..core+0x50a8`. Its local `+0x5010` member is exactly
`core+0x5080`, and `0x001daa84 -> 0x00e2a344` initializes that member. The
0x30-byte decoded membership tail begins at `core+0x5078`; the copied event is
its `+8` subrecord. The decoded global-state object begins separately at
`core+0x50b0`. The repeated producer around `0x00392f60` still operates
through separate global pointer `0x01adbdf4`; equal offsets alone do not
establish equal owners.

The core/event adapter argument flow is exact. Provider thunk `0x0057c4b0`
reorders its incoming arguments so `0x003adf8c` receives source
`core+0x5080` and destination `core+0x20`. At `0x003adfe0`, an empty
destination receives source byte `+4`, words `+8/+0xc`, a timestamp at
`+0x10`, and an incremented state. It does not author the source. A raw
executable-store audit found no other normal direct four-field setter for this
record; apparent direct `+0x5080` accesses in the `0x001e0d8c` family belong
to a different large manager. The absence of scalar stores is now expected:
kind-`0x0b` handler `0x00271494` copies and schema-decodes the full persistent
membership object, `0x00271598 -> 0x002765d4` commits all `0x5038` bytes, and
activity-client bridge `0x0012f474` forwards the wrapper. The server-facing
candidate is therefore a tail field in `replicate_membership`, not an unknown
gap-object setter.

The source address is deterministic in the available corpus: Runs417, 418,
420, 422a, 422b, 423, 424, and 427 all observed `0x60245b00` at the terminal
adapter. Run428 is preregistered to prearm the custom RPCS3 non-stopping
memtrace on `0x60245b00:0x20`, then sample it only at sparse passive lifecycle
checkpoints across title, orbit, card/dwell, and Launch. A memtrace PC is the
first checkpoint after a difference, not the write instruction. This run can
localize the producer phase while retaining the exact valid Run427 server and
timing control; it cannot by itself name the writer.

The membership schema now makes the server boundary exact. The source is
decoded `replicate_membership.root.3.2` at object `+0x5010`, schema handle
`0x80800bf9`, with 53 wire bits for biased state, flag, biased ordinal, and
key. Mars `(2,1,0x91,0x811c9dc5)` appears in the three Run427 kind-`0x0b`
bodies of lengths `7297`, `1704`, and `1680`, at bit offsets `58189`, `13554`,
and `13381`; each was already touched by the existing membership-key rewrite,
but its event ordinal remained `0x91`. This isolates the next projection to a
typed wire leaf rather than a guessed native-memory patch.

Run428 is `VALID_RUN428_EXPERIMENT`, formal Outcome C. Its six cumulative
memtrace dumps contained `0,0,0,0,1,2` hits with complete unwrapped rings.
The source stayed zero through the verified Mars card and 90.007906-second
quiet dwell. Between the post-Launch constructor checkpoint `0x001d9f34` and
join-sender checkpoint `0x00338f80`, it became scaffold
`00000000/00000000/ffffffff/811c9dc5`; between that checkpoint and adapter
copy `0x003adfe0`, it became Mars `2/1/0x91/0x811c9dc5`. One copy then read
the exact stable source pointer `0x60245b00`. This makes the exact
`root.3.2` kind-`0x0b` projection the next direct server experiment; no native
memory or ELF patch is warranted.

Run429 is preregistered as the exact `root.3.2` projection. It will retain the
entire valid Run428 lifecycle, v2 activation, deterministic scripts, card gate,
90-second dwell, and passive trace/memtrace set. The only semantic server delta
is a new activity-authority mode that keeps the current secondary membership
key projection and additionally rewrites exact 53-bit Mars event tuple
`2/1/0x91/0x811c9dc5` to `2/1/0x48/0x811c9dc5`. The rewrite is permitted only
at the known bit offset for body lengths `7297`, `1704`, `1680`, and `1713`,
with exact source-bit validation. Offline tests must prove all four capture
carriers and no noncarrier mutation before boot.

The live server/wire gate requires exactly three event-leaf rewrites in the
rows reached by the Run428 lifecycle, at length/offset pairs `7297/58189`,
`1704/13554`, and `1680/13381`, with no remaining Mars source tuple in those
rows. Formal Outcome A is target tuple `2/1/0x48/0x811c9dc5` at the one-shot
`0x003adfe0` source plus downstream target ordinal at `0x003ae064`,
`0x0035097c`, and the later `0x00352294`. Outcome B is target at the adapter
source but a non-target downstream ordinal. Outcome C is correct target wire
but Mars at the adapter source. Missing exact wire counts, a wrong card or
binary, trace reset/wrap, shortened dwell, extra input/run, missing copy, or
cleanup failure is invalid rather than an outcome. Rendering remains a
separate observed success signal, not a validity prerequisite.

## Run429 Target Propagation And Post-Event Replay Boundary

Run429 is formally `INVALID_RUN429` because its preregistered gate assumed the
control branch would send exactly three event carriers, reach terminal request
kind `0x0e`, and disconnect cleanly. The target branch instead sent all four
known carriers and reset without `0x0e`. The experiment is nevertheless direct
causal evidence: all four transmitted kind-`0x0b` bodies contained exact target
tuple `2/1/0x48/0x811c9dc5` and no source tuple; the one-shot adapter source at
`0x60245b00`, queue at `0x003ae064`, pending path at `0x0035097c`, and both
observed `0x00352294` roles carried ordinal `0x48`. The only server semantic
delta therefore propagated from the typed wire leaf through native consumers
and changed the selected-account request branch.

The immediate replay boundary is now exact. After the fourth carrier, live
kind `0x24` was the captured empty-body request with trailer sequence `8`, while
the current captured responding exchange at frame order `38034` has sequence
`7`. Normal content-keyed replay skipped that responding exchange and matched a
later captured sequence-`8` request that has no response. The skipped capture
exchange is followed by response kinds `0x01`, `0x02`, and `0x0b` with raw body
lengths `342`, `5`, and `1679` (the activity projection can change the first
body's projected length).

The next derivative mode changes no destination state. It retains the exact
Run429 target projection and admits only frame `38034` when the entire
kind-`0x24` shape matches and its trailer is captured/live `7 -> 8`. This tests
whether releasing that one skipped response burst extends the already-proven
target branch. Terminal `0x0e`, exact control request order, and clean socket
close are not validity requirements for this branch-changing experiment.

## Run430 Sequence Admission And Next Cluster Boundary

Run430 proved that the projected `root.3.2` tuple remains native after the
narrow membership-acknowledgement admission. Exact capture frame `38034` was
accepted only as captured/live trailer `7 -> 8`; the server then emitted
response kinds `0x01/0x02/0x0b`. Three event carriers appeared in this branch,
all target-only, and `0x003adfe0` plus downstream checkpoints retained ordinal
`0x48`. Requiring all four control-run carriers made the formal run invalid,
but does not weaken this propagation evidence.

The next divergence is bounded to one selected-account request cluster.
Capture batches `24(seq8), 11(state9/trailer18), 24(seq9), 15(body33)` before
a large response burst. The target branch sends
`11(state8/trailer9), 15(body22), 24(seq9), 15(body12)`. The two live
kind-`0x15` bodies appear to split the captured update. The next server
experiment must model that exact staged split and release the already-
projected capture burst only after the second half; it must not broadly ignore
request order, length, or trailers.

Run431 implements that exact staged adaptation in derivative mode
`patrol-plains-oasis-primary-bootstrap-slice-local-status-membership-event-sequence-advance-split-update`.
It is dormant before exact frame-38034 admission and releases the existing
projected `05/0b/01/02/0b` response batch only after the observed live
`11,15(body22),24(seq9),15(body12)` sequence completes. Offline replay reaches
captured sequence 10; wrong order/trailer and the unchanged Run430 mode reject
the branch.

## Run431 Valid Split Adaptation And Native-Control Equivalence

Run431 is a valid Outcome A. Exact frame-38034 admission and each of the four
split stages fired once in order, released live response kinds
`05/0b/01/02/0b` with body lengths `8704/1711/351/5/1679`, and was followed
144 ms later by membership acknowledgement sequence 10. The client continued
through sequence 11 and later selected-account traffic; it did not disconnect
before planned cleanup.

All three event carriers actually emitted were target-only at shapes
`7297/58189`, `1680/13381`, and `1713/13642`. The one-shot source was stable
pointer `0x60245b00` with prefix
`020000000100000000000048811c9dc5`. Queue `0x003ae064`, pending path
`0x0035097c`, and the role-2 and role-6 `0x00352294` setters all retained
ordinal `0x48`.

The complete post-Launch target trace suffix was:

```text
001d9f34 -> 00338f80 -> 003adfe0 -> 0036ebf8
-> 00352294(role 2, 0x48) -> 00354240(0x48) -> 00333764
-> 003ae064(0x48) -> 0035097c(0x48)
-> 00352294(role 6, 0x48) -> 00354240(0x48) -> 00333764
```

This resolves the older post-current *ordinal* inconsistency: both producer
pairs and both downstream transition callbacks carry `0x48`. It does not by
itself prove that both callbacks resolve that ordinal against the same active
activity definition. Run432 later demonstrates why that distinction matters.
Valid native Mars Run391 has the equivalent two setter/producer/transition
phases with ordinal `0x91`. Run391 also contains no selected-account request
kind `0x06`, and neither Run391 nor Run431 sends a packet to the world UDP
listener. Those absences are therefore not target-specific blockers.

Run431's immediate and terminal screenshots show a non-error ship/portal
transition but not identifiable terrain or HUD. The target has reached the
same native protocol/lifecycle ceiling as the captured Mars control; the
remaining question is target-specific world rendering, not another proven
gap in the projected global or membership state.

RPCS3 package I/O supplies independent target-content evidence. During the
late launch transition, the FIOS media thread opened
`ps3_mars_activities_activityo_0280_{0,1,2,3}.pkg`. Static extraction ties
that family to residual root `0x80d00008`, scenario `0x80d00042`, and
`patrol_plains_com01`; this was an actual open sequence, not the startup
catalog scan. Source-card Mars families `0284/0285` were also open, but no
Venus activity package opened in the late transition window. Run431 therefore
is not the earlier target-key/Ishtar-world false positive. It proves target
activity package resolution plus a non-error transition, while still falling
short of visual proof that the `oasis` slice rendered.

Keep the two target selectors distinct. Runtime ordinal `0x48` resolves table
entry `0x80d00042/0x000004bc`, which is the Plains scenario resource; it is
not the activity-local Oasis record index `46`. A post-run raw-wire decode
corrects the earlier interpretation of Run431's 351-byte kind-`0x01` body:
`root.6` at bit `0x263` decodes to `72` (`0x48`), `root.7` at bit `0x26d`
is `0x811c9dc5`, and `root.8` at bit `0x28d` is the Plains activity checksum
`0x3997675b`. The body did not carry insertion `46` or spawn hash
`0x198b9b1f`. Bit `0x28d` is an activity checksum, not the FNV hash of the
requested slice-set name; `oasis` hash `0x299009a8` must not be written there.

Run431 therefore proves the scenario ordinal, descriptor, package family, and
bootstrap transition reached native consumers, but it does not prove an Oasis
activity-local pair was sent. Its two `0x00333764` calls with `r5=0x48` are
scenario-resource transitions, not insertion-46 transitions. The ambiguity
before Run432 was only whether that scenario transition committed the nested
client bundles.

## Preregistered Run432: nested slice-set instantiation

Run432 is an observation-only repeat of Run431: unchanged v62/v42 binaries,
authority mode, route, payload, deterministic launch scripts, 90-second
post-card dwell, and one Launch. Its trace is limited to
`0036ebf8,00352294,00354240,00333764,00333768,0014d2f8,0014d6f0,`
`0014d700,0014d720,0014d82c`. Capture a stable prelaunch trace prefix after
the card dwell and subtract it; older prelaunch `0x00333764` calls for
ordinals 0, 16, or 24 are not target evidence.

Outcome A requires the appended target lifecycle and both `0x48` producer
phases, `TransitionActivitySliceSet` with `r5=0x48`, nested instantiator entry
`0x0014d2f8` with `r5=0x48`, and success notification `0x0014d700` without
failure cleanup `0x0014d720`. Outcome B reaches the target instantiator but
records rollback or no success. Outcome C preserves the target lifecycle but
never enters the nested instantiator. Package opens and screenshots are only
corroboration. Wrong binaries/card, a shortened dwell, extra input/start/
Launch, a wrapped/reset trace, or incomplete cleanup invalidates the run.

## Run432: nested instantiation succeeds on an unexpected live branch

Run432 is preserved at
`.d1/runlogs/oasis-slice-instantiation-v62-v42-20260821-432/`. The fixed
binary, card, dwell, input, trace, and cleanup gates passed and none of the
enumerated run invalidators fired. The original strict classifier remains
preserved as `INVALID_RUN432/UNCLASSIFIED`, while the separate interpretation
audit labels the measured result `VALID_UNEXPECTED_BRANCH`: the live request
sequence did not reproduce Run431's split-update branch and only one
`0x00354240` producer hit occurred.

The primary native result is more specific than the original classifier. The
role-2 phase is setter `0x48` -> `0x00354240(0x48)` -> transition `r5=0x48`
-> nested entry `r5=0x48` -> bundle completion -> success -> both returns
`r3=1`. At that nested entry, the live activity state begins
`80d24003/0x000000e8/80d00042/0x000001ec`, so this first phase really does
resolve `0x48` against the Plains scenario. The role-6 phase again carries
ordinal `0x48` and succeeds without rollback, but its nested entry begins
`80b5202c/0x00000080/80b52003/0x0000015c`: the same backing allocation has
already reverted to the source Deltas activity definition. Thus Plains client
bundles instantiate successfully once, but the later role-6 transition is not
a second Plains commit. The current native blocker is the intervening
activity-definition rebound, not slice-bundle rollback.

Run432 does not prove the exact Run431 request branch committed because the
four v62 split-stage logs never fired. Its activity TCP reset preceded the
first retrospective trace observation by 7.681 seconds, and the +45-second
frame showed `BABOON`. The frame requested immediately after the first trace
*observation* was not event-immediate evidence. All four late Mars 0280
packages again had real opens and no Venus activity family opened.

The rebound occurs inside the existing resolver allocation rather than by
replacing its global pointer. `0x01a1dc7c + 4` remains `0x60155c80` across
both phases; the first 16 bytes at `0x60155c80` change from the Plains tuple
above to the Deltas tuple. The next dynamic boundary is therefore the first
write to that allocation after the successful role-2 Plains transition. A
conditional post-transition breakpoint can arm a one-shot write watchpoint
only when `0x00333768` returns with `r5=0x80d24003`, avoiding all prelaunch
Deltas transitions.

The current blocker is now earlier and server-visible: every v62 bootstrap-
slice mode overwrote the constructed global's local pair with
`0x48/0x811c9dc5` on every publication, including the exact post-split row.
The client never received insertion `46` plus spawn hash `0x198b9b1f` after
the target scenario became ready. The new derivative mode
`patrol-plains-oasis-primary-bootstrap-slice-local-status-membership-event-sequence-advance-split-update-oasis`
keeps the proven bootstrap pair until the exact split-update matcher reaches
complete, then releases kind `0x01` with insertion `46`, spawn
`0x198b9b1f`, and checksum `0x3997675b`. Focused tests verify that only the
decoded pair at bits `0x263/0x26d` changes at that boundary, and the full Go
suite passes. This staged wire transition is the next live experiment; do not
put `0x299009a8` in the checksum field or repeat the ordinal-`0x48` nested-
instantiation probe.

## Run433: the late Oasis pair is accepted on wire but not scheduled

Run433 validly reproduced the exact Run431 split branch with corrected v63/v43
servers. Seven early 351-byte globals decoded to
`0x48/0x811c9dc5/0x3997675b`; the released context-38 row decoded to
`46/0x198b9b1f/0x3997675b`. The forbidden `0x299009a8` checksum value was
absent. All four split stages and `05/0b/01/02/0b` release occurred, every
tuple-bearing membership row remained target-only, and the client continued
loading without an error until the normal finite-run disconnect.

The native result is a valid negative: every observed setter, producer,
transition, and nested instantiator still carried scenario ordinal `0x48`.
Both scenario transitions completed successfully and no rollback occurred;
no observed consumer carried `46`. The target 0280 package family opened and
no Venus family did. Thus the remaining blocker is not global-body encoding,
scenario resolution, package availability, or nested scenario instantiation.
The global-only local pair arrived without the semantic event that schedules
it.

Re-reading Runs 383 and 428--431 identifies a narrow next edge. An unchanged
global after resource readiness is de-duplicated, while typed membership
`root.3.2` is proven to drive the load branch from wire through the adapter and
world-controller state. In Run433 the final 1713-byte event carrier still
requested `0x48/0x811c9dc5`; only the later global requested
`46/0x198b9b1f`. The next derivative keeps the first three event carriers and
all pre-membership globals on the scenario bootstrap, then changes the exact
post-membership global and final 1713-byte event together to
`2/1/46/0x198b9b1f`. This phase alignment has not been tested by the older
all-early, late-global, or unchanged-republish experiments.

## Run434: the post-membership milestone is too early

Run434 validly sent four bootstrap globals followed by a local
`46/0x198b9b1f/0x3997675b` global, but it never emitted the final 1713-byte
typed carrier. The actual event sequence ended after the first three scenario
carriers (`7297`, `1704`, and `1680` bytes). Native processing remained on the
healthy `0x48` path, Mars 0280 packages opened, no Venus package opened, and
the client remained in a non-error loading animation. This is a protocol-
branch result, not evidence that the local typed tuple failed.

The cause is now precise. `patrolPrimaryPostMembershipSent` is set before the
1680/global/marker response batch is rewritten. Using that milestone to
switch the global made frame 43 local immediately after the third scenario
event; that changed the client branch before the later 1713-byte carrier could
exist. The correct phase boundary is the actual rewrite and emission of that
final carrier, not the broader post-membership release.

New mode
`patrol-plains-oasis-primary-bootstrap-slice-local-status-membership-event-sequence-advance-split-update-oasis-final-event`
therefore keeps every global on `0x48/0x811c9dc5` until the 1713-byte event is
rewritten to `2/1/46/0x198b9b1f`. It then arms later globals for
`46/0x198b9b1f`, retaining checksum `0x3997675b`. Offline tests reproduce the
Run434 early milestone without switching, verify that only the final typed
carrier arms the gate, and prove the next global changes only the decoded
pair. The full Go suite passes.

## Run435: a second membership encoding bypasses the final-event path

Run435 kept all four emitted globals on the bootstrap pair, proving the v65
event gate did not switch early. The run nevertheless emitted only the 7297-
and 1680-byte scenario events; both the 1704-byte membership response and
1713-byte final event were absent. Native state again followed a healthy
scenario-`0x48` transition with nested success and no rollback. This is a
valid unexpected branch, not a test of the local tuple.

Comparison with Runs423/424 identifies the skipped phase. The successful
branch sends a 12-byte kind-`0x15`, kind-`0x24`, then 13-byte kind-`0x15`;
the alternate branch sends one 24-byte kind-`0x15`. Run424 and Run435 carry
the same combined bit-packed membership shape, differing only in a two-byte
activity-local fragment. The existing local-membership bridge recognized only
the 13-byte form, so the combined form received no 1704-byte response.

New mode
`patrol-plains-oasis-primary-bootstrap-slice-local-status-membership-event-sequence-advance-split-update-oasis-final-event-combined-membership`
accepts that exact combined prefix/suffix only at the already-guarded primary-
membership phase. It releases the same captured 1704/global/marker burst,
still accepts the older 13-byte form, rejects Run435's later unrelated
24-byte update, and retains the final-event gate. Both observed combined
variants and the full Go suite pass offline.

## Run436: the final local event is later than the one-shot native copy

Run436 took the split membership branch and validly emitted all four typed
carriers. The 7297-, 1704-, and 1680-byte rows were
`2/1/72/0x811c9dc5`; the 1713-byte row at Launch `+36.047s` was exactly
`2/1/46/0x198b9b1f`. Six globals before it remained
`72/0x811c9dc5/0x3997675b`, and two globals after it became
`46/0x198b9b1f/0x3997675b`. Independent and official decoders agree, and
the forbidden checksum `0x299009a8` was absent.

The native adapter nevertheless copied scenario ordinal `0x48` and completed
both downstream scenario transitions successfully without rollback. This is
valid Outcome C. Together with Runs428/429, it localizes the effective event:
Run429 projected all four carriers and the adapter copied target `0x48`, while
Run436 projected only the fourth carrier and the adapter stayed `0x48`. The
fourth carrier arrives about 19.7 seconds after the preceding 1680-byte row;
it is a later update, not the row that authors the one-shot copy.

The narrow next comparator changes the 1680- and 1713-byte event rows to local
`46/0x198b9b1f`, leaves the 7297/1704-byte rows on scenario `72`, and keeps
all globals on the scenario bootstrap until the 1713-byte event is actually
sent. This avoids Run434's early-local-global branch change while directly
testing the last typed carrier before the known native copy window. Mode
`patrol-plains-oasis-primary-bootstrap-slice-local-status-membership-event-sequence-advance-split-update-oasis-precopy-event-combined-membership`
implements that comparison; focused tests and `go test ./...` pass.

## Run437: the 1680-byte event is also after the one-shot source

Run437 validly sent typed carriers at Launch offsets approximately
`+6.254/+16.125/+16.553s`: 7297 and 1704 bytes carried scenario
`2/1/72/0x811c9dc5`, while 1680 bytes carried local
`2/1/46/0x198b9b1f`. The changed event preserved its paired global as scenario
`72/0x811c9dc5/0x3997675b`, exactly isolating the typed row. It altered the
later request branch: no 1713-byte event followed, and all five actual globals
remained scenario.

The native one-shot source at `0x003adfe0` was still exact scenario `0x48`.
The scenario transition and nested instantiation succeeded without rollback;
no local-46 consumer appeared. This is valid Outcome C. Loading continued
through about `+38s`, then `BABOON` rendered by `+42s`. Mars 0280 shards
0--3 opened and no Venus activity family did.

Because the client changed branch after the local 1680 row but the successful
scenario source was already fixed, the next minimal comparator moves the local
tuple to the immediately preceding 1704-byte primary-host membership carrier.
New mode
`patrol-plains-oasis-primary-bootstrap-slice-local-status-membership-event-sequence-advance-split-update-oasis-host-membership-event-combined-membership`
leaves only the initial 7297-byte carrier on scenario, projects 1704/1680/1713
to local, and still holds every global on scenario until actual final-event
emission. It does not widen the Run437 mode; focused and full tests pass.

## Run438: the 1704-byte event is not the copied source either

Run438 validly emitted 7297 bytes at scenario, then 1704 and 1680 bytes at
local `2/1/46/0x198b9b1f`; 1713 was absent. All five globals remained
scenario bootstrap, including the row paired with 1704. The native source and
adapter still contained scenario `0x48`; the scenario nested transition
succeeded without rollback. This is Outcome C, with Mars 0280 shards 0--3,
no Venus, black render by `+17s`, and `BABOON` by `+42s`.

Runs436--438 now exclude the fourth, third, and second typed carriers as
sufficient authors. The remaining comparator projects the initial 7297-byte
snapshot and every later known event to local while preserving the same
final-event global gate. Mode
`patrol-plains-oasis-primary-bootstrap-slice-local-status-membership-event-sequence-advance-split-update-oasis-all-local-events-combined-membership`
implements that exact final localization step. It leaves the Run438 mode's
7297-byte event scenario-only; focused tests and `go test ./...` pass.

## Run439: the initial event is branch control, but the local pair is invalid there

Run439 put `2/1/46/0x198b9b1f` in the initial 7297-byte event while retaining
scenario globals. The wire carried that one typed event and three scenario
globals, then the client disconnected before primary membership. Native ingress
`0x00338f80` fired, but the one-shot source, adapter, setter, transition,
nested-instantiation, and rollback tracepoints did not. The UI was black from
about `+5s` and rendered `PORPOISE` by `+10s`. This is the valid short-branch
result `VALID_RUN439_SHORT_BRANCH_NO_SOURCE`, not Outcome C: no scenario source
was observed from which to claim C.

The complete carrier series now has a sharper interpretation. Moving the
local tuple into 1713, 1680, or 1704 changes only later behavior after the
scenario source has already been selected. Moving it into 7297 changes the
early branch before that source exists. The 7297 field is therefore causal,
but `46/0x198b9b1f` is not proven to be a semantically valid replacement for
its normal scenario `72/0x811c9dc5` value. Run429's positive control replaced
the corresponding fields with the target *scenario* `72/default`, not with an
insertion/spawn tuple.

Do not infer that `GlobalActivityStateDecoded1624 +0x54/+0x58` or every typed
event pair should carry insertion `46` and spawn `0x198b9b1f`. Older immediate
and phased full-Oasis projections (Runs214--216) already failed early with
`LIME`. The next work is to identify the actual slice-set/insertion scheduling
field and its native consumer from package/capture provenance and the annotated
world-controller slice-set manager before another live projection.
