# Newer Bungie Type Dumps As Cross-Title RE Evidence

The generated type dumps under `resources/types/` are a useful naming and
layout oracle for Destiny 1 reverse engineering, but they are not Destiny 1
type files. Exact FNV1 preimages and primitive schema handles can be promoted
when they independently occur in D1. Newer service contracts and persistence
layouts are architectural evidence. Complex class handles, field order, and
capacity must not be copied into the D1 protocol without a D1 capture or
static-code match.

The highest-value result is that the dumps expose a complete activity-host
startup model with separate activity, insertion-point, slice-set, spawn,
phase, bubble, time, and authority concepts. This closely matches the pieces
already recovered independently in the D1 client.

## Dump Inventory And Hashing

`types_6-28.json` contains the service-facing material:

- 201 enum/type definitions and 9,481 enum values;
- 194 methods and 15,126 flattened request/response leaves.

`types2_6-28.json` contains both additional enums and large persisted-instance
layouts:

- 225 enum/type definitions and 10,039 enum values;
- 16 method-shaped persisted types and 45,787 flattened leaves.

Together they provide 8,477 unique explicit hash/name pairs. `MethodHash`,
enum `NameHash`, and enum-value `Hash` all use the Bungie 32-bit FNV1 variant:

```text
value = 0x811c9dc5
for each UTF-8 byte:
    value = (value * 0x01000193) xor byte
```

The files flatten generated schemas into leaf paths. They preserve semantic
nesting, primitive class handles, byte widths, array capacities, and bitset
positions, but they do not preserve enough padding/alignment information to
treat a sum of `ByteLength` values as a native ABI size.

## Exact D1 Identifications

### `0xa6ada445 = black_market`

Both dumps explicitly map `0xa6ada445` to `black_market` in
`db_investment_goliath_vendor`. The same hash already occurs in the D1 active
Director compound expression used by runtime unlock ID `0x0b08`, expression
35 step 0; see `notes/director-unlock-slot-catalog.md`.

The exact FNV1 preimage is established. Its newer owning enum is not evidence
that the D1 expression means the newer game's vendor, but the shared Bungie
name makes `black_market` the current best semantic label for that D1
expression/slot relationship.

### Character identity hashes in D1 `incident` messages

The dumps give these exact enum-value preimages:

| Hash | Name | Newer enum |
| ---: | --- | --- |
| `0xd9e0e1e1` | `titan` | `db_investment_character_class` |
| `0xb976e27e` | `male` | `db_investment_character_gender` |
| `0x83651cd5` | `female` | `db_investment_character_gender` |
| `0xe7b516cc` | `human` | `db_investment_character_race` |

Bit-level scanning proves that D1 client-to-server selected-account kind
`0x12`, `incident`, repeatedly carries consecutive class/gender/race FNV1
triplets. For example, capture
`captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl`, frame
order 15553, has two copies of `titan`, `male`, `exo` at body bit positions:

```text
titan  1412, 1544
male   1444, 1576
exo    1476, 1608
```

The fields are bit-packed, not necessarily byte-aligned. A different part of
the same capture carries `titan`, `male`, `human` triplets. FNV1 calculation
also supplies the other D1 identity values that should be searched as a
family:

```text
hunter  0x2809035f    warlock 0x8767200c
female  0x83651cd5
awoken  0xa716b3fa    exo     0x35931ead
```

This identifies real fields in a previously opaque, replayed D1 message. The
two repeated identity records are established, but their exact enclosing
incident subtype and roles still need schema RE.

The related build also has an explicit `activity_host_incident` service method
at WS index 304, method FNV1 `0x3eb709c0`. Its request layout is:

```text
account_soid
character_soid
incident_data {
    base_incident_index
    specialization_incident_definition_index_stack[25]
}
incident_worldserver_data {
    whitelisted_bucket_indices[128 bits]
    player_audiences[64 bits]
    optional isat_version
}
```

The response is only an error code. This does not prove the same D1 schema,
and the newer method hash is absent from the D1 EBOOT. It does give strong
candidate roles for D1 kind `0x12`'s variable-length prefix and bitsets:
account/character identity, a base incident definition, a variable
specialization stack, bucket whitelisting, and player audiences.

The related debug endpoint `cheat_reward_trigger_activity_incident` takes
`selected_activity_index`, `actual_activity_index`, and a 256-byte
`incident_name`. This reinforces that incident evaluation is activity-context
aware and that selected-versus-actual activity remains meaningful after
startup.

### Weapon stat hashes in the D1 EBOOT

The dumps identify `0xb08353a0` as `weapon_charge_time`. It occurs in a D1
generated-schema/tuning table next to the independently known QuickTag FNV1
`0x7aa347dd = weapon_charge_fraction`. The current Ghidra program now labels:

```text
0x0120c1f8  fnv_weapon_charge_fraction_default
0x0120c208  fnv_weapon_charge_time_default
0x0120c214  fnv_weapon_charge_fraction_schema_key
0x0120c220  fnv_weapon_charge_time_schema_key
```

The four data items also carry comments recording the exact FNV1 provenance
and related-build confidence boundary.

### No preimages for the global-activity variable keys

An exact-number scan plus FNV1 scans of every explicit name, path, and path
component found no matches for the current D1 global-activity-state keys:

```text
13bde3ae 13bde3af 13bde3ac 78c87fdd cad58de0 cad58de3
4bf49688 d97716a8 42cf25b4 039c3505 8d2661a5 3f6557c9
91d94faa 65a69a6a
```

The activity-specific prefix hashes `8fe07299`, `31a42294`, `bac57d4b`, and
`df967705` also have no match. This is useful negative evidence: the 12 common
boolean keys are not simply newer account-unlock names present in these
dumps.

The dumps likewise contain no `allow_idle_controllers` spelling or idle-
controller field path. That D1 name remains grounded in the QuickTag FNV1
preimage `0xb3e043b7` plus the independently matching D1 package assignment;
the newer files neither strengthen nor contradict it.

## Activity Host Startup Contract

The most relevant service method is
`activity_host_get_activity_host_startup_options`:

```text
method FNV1  0x5ed31b0e
WS index     1303
request      0x80808e20
response     0x80808e1f
```

Its request contains this semantic shape. Capacities shown here come directly
from the flattened paths; this is not claimed as a D1 native or wire ABI:

```text
ActivityHostStartupOptionsRequest {
    activity_host_type
    activity_startup_settings {
        selection_reason
        selected_activity_index
        actual_activity_index
        playlist_element_index
        activity_nonce
        skull_indices[16] {
            activity_selection_source
            skull_index
        }
        insertion_point_index
        spawn_info {
            initial_slice_set_name       // 32-bit string FNV1
            initial_spawn_point_name     // 32-bit string FNV1
        }
        is_cinematic_suppressed
        active_location                  // optional location indices/source
        private_lobby_options[32]
        selecting_peer_account_soid
        activity_launch_token
        activity_reference {
            activity_symbol_name[80]
            destination                  // 32-bit string FNV1
            activity                     // 32-bit string FNV1
            overlay_name                 // 32-bit string FNV1
        }
        activity_mode                    // 32-bit string FNV1
        activity_matchmaking_pool        // 32-bit string FNV1
        preserve_activity_reference_overlay_name
    }
    use_fallback_activity
}
```

The response is especially compact and useful:

```text
ActivityHostStartupOptionsResponse {
    error_code
    uint64 worldserver_time_seconds_since_1970
    uint32 initial_phase_name
    uint32 destination_overlay_name
    bool use_phase_bubble_for_spawn
    bool use_fallback_activity
    bool investment_darkness_phase_assistant_enabled
    bool has_destination_overlay_name
}
```

Related methods show how this contract participates in the control plane:

| Method | WS index | Relevant fields |
| --- | ---: | --- |
| `activity_host_validate_activity_selection` | 1308 | startup settings in; `activity_selection_is_valid` out |
| `activity_host_start_activity` | 1301 | startup settings plus optional activity-host identifier |
| `activity_host_get_character_data` | 1304 | account/character plus startup settings; permissions and possibility checks out |
| `activity_host_get_worldserver_data` | 1305 | no request; universe `worldserver_time` out |
| `activity_host_push_unlock_data` | 1309 | up to 128 indexed tri-state unlock flags |

The selection-reason enum names concrete routes into this pipeline:

```text
none, director, interact, return_to_orbit, abandon_activity, chaining,
chaining_cinematic, recycling, automation, custom_game, roster_join,
rejoin_activity, public_activity, leave_fireteam_stay_in_world, ui_preview,
totem_launch_overlay
```

This validates separate selected and actual activity indices and makes join,
rejoin, public-activity entry, chaining, and recycling explicit control-plane
cases rather than incidental flags.

## Slice Sets, Phases, Spawns, And Bubbles

The newer contract distinguishes all of the concepts that D1 static RE had
already begun to separate:

```text
activity reference
  -> insertion_point_index
  -> initial_slice_set_name
  -> initial_spawn_point_name
  -> initial_phase_name
  -> use_phase_bubble_for_spawn
```

It also defines `activity_client_notify_bubble_change` at WS index 2100. Its
entire request is one field:

```text
current_bubble_string_hash/m_hash    class 0x8080000b, 4 bytes
```

This is strong evidence for the high-level behavior: the activity client
locally determines that its current bubble changed and reports the bubble's
string hash to the activity service. It does not show that the server streams
map geometry or that the D1 packet has the same method/hash. D1's
`HostActivityBubbleState84` remains a separate server-supplied per-bubble
state-selection map.

For the D1 `global_activity_state` prefix, the newer names give focused
candidates, not proved renames:

| D1 native member | Observed role | Newer concepts worth correlating |
| --- | --- | --- |
| `+0x54 field54` | biased 10-bit activity-specific value | insertion-point index or activity-local initial-slice index |
| `+0x58 spawnPointIdentifierHash` | Tower empty; Highway resolves to `spawn_highway_ch1` | initial spawn-point name |
| `+0x5c activityResourceChecksum` | D1 compares the resolved asset's role-specific checksum | earlier phase/slice-name guess superseded by native validation |

A runtime trace at the D1 slice-transition sink can still record the prefix
members and active bubble hash. The newer schema alone does not name `+0x54`.
The separate D1 [checksum validation](global-activity-state.md) now substantiates
`+0x5c` independently of these cross-title candidates.

## World Time Ownership

The analogous newer field is consistently named `worldserver_time`, not
`world_creation_time`:

- activity-host startup options return
  `worldserver_time/seconds_since_1970`;
- `activity_host_get_worldserver_data` returns
  `universe_state/worldserver_time/seconds_since_1970`;
- `s_investment_universe_instance` persists
  `global_time/seconds_since_1970`;
- character persistence can override universe global time with
  `character_time/debug_time/override_universe_global_time`;
- `cheat_advance_time` and `cheat_character_set_debug_time` explicitly mutate
  those clocks.

Therefore the best current name for D1
`GlobalActivityStateDecoded1624 +0x520` is
`worldserverTimeSecondsSince1970`. D1 capture timing still proves the value is
sampled within roughly two seconds of fresh Tower instance creation, but that
does not make creation time its semantic type. A frozen replay holds a
server-owned absolute-time input constant. The later D1 consumer review
recovers an estimate of absolute server seconds and an immediate caller that
forms a repeating phase; the actual supplied period and content binding remain
unknown. Neither cross-title clock naming nor that D1 caller proves a
time-of-day choice.

This cross-title evidence supports the absolute-clock naming. The D1 rendering
sink and any relation to sky phase or a shared world-controller seed remain
unresolved. See the current conclusion in `notes/tower-time-of-day-static-re.md`.

## Unlocks, Activity Actions, And Persistence

`activity_host_push_unlock_data` carries up to 128 records of:

```text
unlock_flag_type_index   // 32-bit index
value                    // one-byte tri-state
```

The value enum is `clear`, `false`, or `true`; it is not merely a boolean in
the persistence/service layer. This is a useful warning for D1 modeling: an
absent/cleared override and an explicit false value may be different states.

`activity_execute_activity_actions` takes an activity index and a 1,024-bit
action-selection mask. Its response returns a matching mask of successfully
executed actions. This is direct evidence for server-side, data-driven
activity actions. It fits better with D1's hash-keyed global activity variable
map than a model of a few hard-coded client booleans, although no individual
D1 map key was named by these dumps.

Completion also crosses the service boundary explicitly:
`activity_host_complete_activity` sends only the 64-bit activity nonce, then
receives backend-computed leaderboard/objective results. The flattened
response permits up to 384 score records, each with a tracking-objective hash,
value, lower-is-better flag, trait hashes, and weekly-reset time. This supports
a division where the world/activity host reports authoritative completion,
while the main investment service applies progression and produces durable
results.

The large persisted layouts also separate ownership cleanly:

- `s_investment_account_instance` has account unlock flags/values and per-
  character authority records;
- `s_investment_character_instance` has character unlock flags/values, debug
  time, and activity history including current/previous/last-in-world
  activity, playlist element, last start time, and a playlist selection random
  seed;
- `s_investment_universe_instance` has global time, disabled activities,
  unlock-flag overrides, unlock-value overrides, and deny lists.

The exact flattened capacities and newer complex handles are:

| Persisted type | Newer handle | Relevant fixed/counted storage |
| --- | ---: | --- |
| `s_investment_account_instance` | `0x80808e4a` | 520 named unlock-flag states; 695 named u32 unlock values; per-character authority state |
| `s_investment_character_instance` | `0x808090e3` | 28 named unlock-flag states; 6 named u32 unlock values; debug time; activity history |
| `s_investment_universe_instance` | `0x808096e0` | global time; 50 disabled activities; 100 tri-state unlock overrides; 100 u32 unlock-value overrides |

These capacities describe this newer content build, not D1 limits. Their value
is the ownership split and concrete element shape. In particular, the
character activity-history substructure is:

```text
playlist_activity_selection_random_seed    uint32/hash
previous_activity_index                    uint16-like index
current_activity_index                     uint16-like index
last_in_world_activity_index               uint16-like index
last_played_playlist.playlist_activity_index
last_played_playlist.playlist_element_index
last_start_activity_time.seconds_since_1970
```

The newer authority-state enum makes the handoff lifecycle explicit:

```text
world_server_has_authority
client_desires_handoff_to_dedicated_server
dedicated_server_prepare_for_checkout
dedicated_server_has_checkout
dedicated_server_has_committed
```

This dedicated-server evolution should not be projected literally onto D1's
peer-hosted topology. It does confirm that activity/world state has an
explicit authority lifecycle and that universe staleness and missing world-
server authority are named service errors.

## Stable Primitive Handles

The primitive handles agree with the independently decoded D1 generated
schemas:

| Handle | Related-build meaning | D1 evidence |
| ---: | --- | --- |
| `0x80800004` | bool | D1 global-activity bool value schema |
| `0x80800005` | byte | generated scalar leaves |
| `0x80800006` | 16-bit scalar | generated scalar leaves |
| `0x80800007` | 32-bit scalar | generated scalar leaves |
| `0x80800008` | 64-bit scalar/time | D1 worldserver-time storage width |
| `0x8080000b` | 32-bit string hash/iteration value | FNV1-bearing fields |
| `0x8080000c` | 64-bit nonce/identifier | nonce-bearing fields |
| `0x8080000f` | real32 | D1 global-activity real32 value schema |

Ghidra now has `GlobalActivityStateValueSchemaHandle` for the D1 value-map
field, including bool, real32, signed-byte-array16, and none. Complex handles
such as D1 `0x80800b8f`, `0x80800e76`, and `0x80804376` do not occur in the
newer dumps and should be treated as build-local.

## Debug, Failure, And Transition Anchors

The service dump exposes several unusually direct diagnostic/control methods:

| Method/hash | WS index | Request meaning |
| --- | ---: | --- |
| `server_debug_failure` / `0x74bce44f` | 1101 | real32 failure rate |
| `server_debug_latency` / `0xd4c4c1d7` | 1102 | u32 latency in milliseconds |
| `server_debug_crash` / `0xf15cb19c` | 1103 | access violation, assert, vhalt, or C# exception |
| `cheat_advance_time` / `0x8c657e37` | 1201 | u64 seconds delta |
| `cheat_character_set_debug_time` / `0x7eb2b211` | 1209 | absolute u64 Unix seconds |
| `cheat_activity_complete` / `0x0624757c` | 1214 | activity index plus activity nonce |
| `director_enter_orbit` / `0x5a146eab` | 104 | recycling and start-orbit-activity booleans |
| `director_delete_activity_insertion_points` / `0x2555bb31` | 106 | activity index |

`director_enter_orbit` also returns `is_server_draining`. The two relevant
named service errors are `worldserver_does_not_have_authority` and
`universe_stale`, which are useful failure-state concepts when auditing a
stalled join.

None of the eight newer method-hash constants occurs bytewise in the D1 1.24
EBOOT, so they are not direct D1 dispatch anchors. Their names and request
shapes are still useful search vocabulary for D1 debug strings, state-machine
branches, and equivalent generated descriptors.

## Query Tool

Use `tools/query_bungie_types.py` instead of repeatedly loading the large JSON
documents by hand:

```sh
python3 tools/query_bungie_types.py summary
python3 tools/query_bungie_types.py lookup 0xa6ada445
python3 tools/query_bungie_types.py lookup 'slice_set|worldserver'
python3 tools/query_bungie_types.py method activity_host_get_worldserver_data
python3 tools/query_bungie_types.py \
  method activity_host_get_activity_host_startup_options --secondary
```

`--secondary` is particularly useful because secondary paths replace numeric
array positions with the enum/table names that generated those positions.
