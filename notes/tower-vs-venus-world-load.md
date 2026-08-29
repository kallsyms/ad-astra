# Tower Versus Venus World Load

This note compares the known-good solo Tower launch in hardware capture
`captures/ps3/traffic/20260608-231701/` with two retail Venus launches:

- Ishtar Collective in `captures/ps3/traffic/20260728-122404/`, where another
  peer was selected and the local PS3 attempted the outbound world/peer path;
- Eye of a Gate Lord in `captures/ps3/traffic/20260730-222358/`, where the
  local PS3 accepted the inbound world/peer path and acted as host.

It separates activity selection, session topology, selected-account state,
host role, and local client world loading.

## Conclusion

Tower and Venus do not use different world-loading protocols. They use the
same main-BAP launch messages, the same activity-service handshake, the same
selected-account join request, and the same selected-account response kinds.
The important differences are:

1. the selected activity definition and activity type;
2. the server-assigned session topology and peer roles;
3. the values and revisions inside common activity state structures; and
4. the extra peer, bdDTLS, world-UDP, authority, and replication work required
   by the captured Venus mission.

The Tower gold run is a solo/no-peer social-space session with one activity
BAP connection. The Ishtar capture is a remote-peer-selected story session:
the client is given another player's endpoint, sends outbound Demonware
address-introduction packets, and never establishes bdDTLS because the endpoint
returns ICMP port-unreachable. Eye of a Gate Lord is the complementary
local-host case: another player initiates the Demonware introduction, probe,
and bdDTLS handshake toward the PS3, which responds and then exchanges an
encrypted gameplay stream. This topology and authority difference, rather
than a planet-specific packet protocol, explains most of the additional Venus
traffic.

This distinction matters when comparing captures. A peerful Tower session can
have peer and UDP behavior absent from the Tower gold run, while a truly solo
mission should omit some of the behavior in the captured Venus session.

## Director Activity Selection

The `0x2a` subtype-4 request contains two varint fields that can now be named
from the Bungie manifest:

| Launch | field 1 | meaning | field 2 | meaning |
| --- | ---: | --- | ---: | --- |
| Tower | `0xdf283afb` | `DestinyActivityDefinition`: Tower | `0x5ec025c8` | `DestinyActivityTypeDefinition`: Social |
| Venus | `0xcaa57e4b` | `DestinyActivityDefinition`: Ishtar Collective | `0x648999f4` | `DestinyActivityTypeDefinition`: Story |
| Venus | `0xcaa57e4e` | `DestinyActivityDefinition`: Eye of a Gate Lord | `0x648999f4` | `DestinyActivityTypeDefinition`: Story |

The Venus activity definition also names destination `0x1ee87f3b`, Ishtar
Sink, Venus, and place `0xe6bbd7c8`, Venus. The Tower activity names
destination `0x9bb2169b`, The Last City, Earth.

The second `0x2a` field is therefore not a slice-set identifier. It is the
public activity type hash, and it is shared by ordinary story missions across
different destinations.

The paired subtype-4 response is also not a per-map world-init blob. The
normalized Tower selection state hashes to `d3e69c9f`, while both Ishtar and
Eye of a Gate Lord hash to `465a24eb`. The same `465a24eb` state is returned
for observed Old Russia, Earth story, and Moon story activity hashes. That
response distinguishes a broad launch/session class, while the request retains
the actual activity selection. It does not select which client becomes host.

The remaining observed `0x2a` subtypes retain their existing roles:

- subtype 4: Director/activity selection bootstrap;
- subtype 2: peer/session setup material;
- subtype 1: peer reservation and readiness material;
- subtype 3: launch gate in captures where it is present.

The Tower gold sequence performs subtype 4, then subtype 2, repeated subtype 1
requests, and finally the `0x10/0x11` activity handoff. The Ishtar sequence
performs subtype 4 and a primary activity handoff first, then additional
subtype 1/2 exchanges and two more handoffs while the world and mission-host
roles are established. This is the same protocol used to build a larger
session graph.

## Phase Comparison

| Phase | Tower gold | Ishtar Collective | Interpretation |
| --- | --- | --- | --- |
| Main service launch | `0x12/0x13`, `0x2a/0x2b`, `0x10/0x11` | Same families | Common launch control plane |
| Activity identity | Tower / Social | Ishtar Collective / Story | Different activity definition, not a different protocol |
| Initial activity connections | One connection to activity service | Primary, world, and mission-host connections | Different session/host topology |
| Activity service setup | `0x1e/0x1f`, `0x19/0x1a`, `0x06/0x07` | Same on each role | Common authentication and service setup |
| Selected-account join | kind `0x03`, 238-byte body | kind `0x03`, 238-byte body | Same client join structure |
| Initial response rows | `04/398`, `05/261`, `00/1536`, `0b/7297` | Same kinds and sizes on primary | Same activity-client initialization vocabulary |
| First global/world update | `01/302`, `02/5`, `05/115` | `01/342`, `02/5`, `05/339` on primary | Same schemas, different state and authority contents |
| Extra role setup | None in this solo capture | World and mission-host join/state bursts | Role-specific session state |
| Peer transport | No external peer path | Peer endpoint, outbound `0x0d` introduction attempts, then ICMP port-unreachable | Remote-host assignment is visible even though transport setup fails |
| Map/content bytes | Resolved from installed client content | Resolved from installed client content | BAP coordinates state; it does not stream level geometry |

The exact agreement in the four-row initial selected-account burst is strong
evidence against a separate Venus world-init protocol. Both paths begin with:

1. `0x04` join result;
2. `0x05` sensor/authority state;
3. `0x00` three entity-slot masks; and
4. `0x0b` replicated membership.

Both then apply `0x01` global activity state and `0x02` world globals through
adjacent activity-client interfaces. Venus sends more membership, sensor,
authority, incident, and role-specific deltas because the captured mission has
more session actors and reaches live peer replication.

## Venus Host-Role Differential

Scanning every tracked `decrypted/decrypted_bap.jsonl` and resolving subtype-4
activity hashes through the local manifest found two actual Venus launches:
Ishtar Collective on July 28 and Eye of a Gate Lord on July 30. The July 26
capture log records only the Venus destination-reveal event, not a Venus
activity launch.

### Remote-host Ishtar sequence

Let the Ishtar subtype-4 request at `12:30:26.829` be `T+0`:

1. Primary activity handoff starts at `T+0.500`; the 238-byte selected-account
   join request follows at `T+2.536`.
2. Two subtype-1 reservation polls return no peer. A secondary activity
   handoff starts at `T+18.969`, followed by its join at `T+21.038`.
3. At `T+33.040`, subtype-1 returns peer `Pintor032920`, private endpoint
   `192.168.1.100:3074`, public endpoint `190.71.97.172:3074`.
4. At `T+33.149`, the PS3 initiates a Demonware `0x0d` address introduction
   toward that public endpoint. The remote endpoint returns ICMP type 3/code 3
   (port unreachable). The client repeats the introduction eight times over
   about 9.3 seconds.
5. No `0x0c` echo, `0x28/0x29` probes, bdDTLS setup, or encrypted `0x06`
   gameplay stream follows.

This is direct transport evidence that the local PS3 was trying to join a
remote host, not acting as the listening world/activity peer.

### Local-host Eye of a Gate Lord sequence

Let the Eye of a Gate Lord subtype-4 request at `23:22:51.607` be `T+0`:

1. Primary activity handoff starts at `T+0.500`; the primary join follows at
   `T+2.503` with the same four-row initialization shape as Ishtar.
2. Five subtype-1 polls return no peer before a secondary activity handoff at
   `T+63.901` and its join at `T+66.002`.
3. At `T+70.611`, that secondary connection sends
   `client_identity_update` (`0x16`).
4. At `T+75.899`, remote `190.62.47.4:2375` initiates a `0x0d` address
   introduction to local `192.168.1.195:3075`. The PS3 returns `0x0c` 16.7 ms
   later. The remote then sends `0x28` probes and the PS3 returns `0x29`.
5. At `T+77.268`, the remote sends bdDTLS `0x01` Init and the PS3 returns
   `0x02` InitAck 15.5 ms later. `0x03/0x04` cookie exchange and encrypted
   `0x06` data follow.
6. The resulting UDP conversation lasts about 214 seconds and contains 2,319
   frames: 1,147 toward the PS3 and 1,172 from it.
7. At `T+80.186`, the secondary selected-account stream sends kind `0x0c`,
   `request_peer_reservation`. At `T+90.556`, subtype-1 also publishes peer
   `augustmc1963`; its advertised public IP is the same `190.62.47.4`, though
   its advertised and observed NAT ports differ.

The direction of all three clear setup stages is the decisive evidence. The
remote sends introduction, probe, and bdDTLS Init; the PS3 supplies the echo,
probe response, and InitAck before serving encrypted traffic. This is the
captured local-host/world-peer path.

### What stayed structurally the same

The host role does not switch the client to a separate Venus protocol:

- both Venus launches use subtype-4 selection followed by the normal activity
  handoff and selected-account join;
- both primary joins begin with `04/398`, `05/261`, `00/1536`, and `0b/7297`;
- the compared secondary joins both begin with `04/398`, `05/43`, `00/1536`,
  `0b/7297`, `01/195`, `02/5`, and `05/339`;
- the secondary `05/43`, entity masks `00/1536`, and `02/5` world-globals
  bodies are byte-identical;
- the `01/195` global-activity body differs at only eight byte positions, the
  full `0b/7297` membership body at 28 byte positions, and the 160-byte
  server-added portion of `join_result` at 24 byte positions.

Neither capture sends selected-account `request_activity_host` (`0x08`) or
`start_activity_host` (`0x09`), and neither receives the corresponding `0x0a`
response. Therefore the observed host assignment is not an alternate packet
sequence built around those names. Current static evidence instead places an
`activity-host` value and a `matchmaking-host-selected` boolean in world
controller goal data, while `join_result` imports a host/session snapshot and
`replicate_membership` applies the session roster/role state. The exact wire
bit that elects the host is still unresolved, but the capture differential
narrows it to values inside the common join/global/membership/authority state,
not the activity selector or a Venus-only structure.

## What Controls the Destination

There are three separate selectors and they should not be conflated.

### Activity/world identity

The Director-selected activity definition hash is visible in `0x2a` subtype 4.
The client then resolves that public selection into its local
`ActivityDescriptor52`. Static analysis now splits that descriptor into five
bytes of local resolver state, a durable 40-byte activity identifier, and its
32-bit hash. Desired-activity construction copies the identifier and hash but
does not transplant the local resolver bytes.

`BeginActivityWorldTransition` copies the requested descriptor into transition
state. Completion checks that an active activity exists and that its durable
identity matches the requested identity. A 2026-08-15 Dreadnaught carrier test
now proves that the earlier public Director selector does not have to equal the
later internal activity identity: the client selected the ordinary unlocked
Ishtar Collective card, accepted server-projected `mission_touchdown` and
Activity-node short ID `272`, and opened the activity BAP connection. The
desired and active descriptors still have to agree with each other, and an
internal root name/hash without the corresponding Activity-node short ID is
insufficient.

This also explains why a public activity hash is not the entire internal world
identity. The public Ishtar activity bundle contains both level-11
`0xcaa57e4b` and level-41 `0x83ea041b` activity variants with the same mission
name and destination. They can share an underlying client scenario while
carrying different public activity options.

The `0x10/0x11` exchange supplies an activity-service endpoint and token. It is
a handoff, not the map selector. Likewise, `0x12c/0x12d` installs peer/world
endpoint records; it is not the original destination selection.

### Initial slice-set index

After the activity resource is active, the world-controller enters
`activity:initial_slice_set_loading`. `ContinueWorldControllerInitialSliceSetLoad`
reads a separate selected slice-set index from state offset `+0x04` and passes
it to `TransitionActivitySliceSet`.

`TransitionActivitySliceSet` and `InstantiateActivitySliceSet` resolve that
numeric index against the active activity's local definition state. A valid
index selects local bundle lists, facets, sensors, and distinct activity/map
slice indices. An invalid or activity-incompatible value fails locally before
physics join.

The exact network field that populates the selected initial slice index is not
yet proven. The leading candidates are still fields within decoded
`global_activity_state`, `world_globals_state`, or the world-controller goal
data derived from them. Static schema strings also identify
`matchmaking-session-properties.activity-slice-set-identifier`, but its
concrete BAP container and propagation into the initial-load state are not yet
mapped. Static world-controller schemas expose a distinct
`initial-slice-set-status` value with three fields encoded as 7, 3, and 20
bits, but its relationship to the runtime slice index is not yet mapped.

The repeated non-social subtype-4 response state makes it unlikely that the
mission-specific initial slice is supplied solely by that response. A later
activity-state or goal-state application must either provide or resolve the
activity-local index.

### Spawn selector

The initial-slice loader obtains spawn/transition material separately. If it
is unavailable, the selector passed to `TransitionActivitySliceSet` is
`0xffffffff`. Client debug strings independently distinguish:

- a full `Change world` operation with activity identity and world options;
- a `Change slice-set` operation with a numeric slice-set and named spawn.

Thus `{activity, slice_set, spawn}` is a real three-part model, not one opaque
destination number.

### Related-build names narrow the remaining fields

The generated Bungie types under `resources/types/` expose a later
`activity_startup_settings` layout with all three controls explicitly
separated:

```text
activity_reference.activity_path.destination
activity_reference.activity_path.activity
insertion_point_index
spawn_info.initial_slice_set_name
spawn_info.initial_spawn_point_name
```

The activity-host startup response separately returns `initial_phase_name`
and `use_phase_bubble_for_spawn`. A later client method named
`activity_client_notify_bubble_change` sends exactly one
`current_bubble_string_hash` to the service.

This is not a D1 wire-layout transplant, but it validates the architecture and
provides focused correlations for the D1 global-state prefix. Static analysis
and run 378 now prove that decoded `global_activity_state +0x54/+0x58` is the
baseline ordinal/key pair passed by the state-2 bootstrap to world-controller
setter `0x00352138`; the ordinal store immediately precedes producer
`0x00354240` in a valid native Mars load. The caller can override that baseline
from controller or launch-intent state, so the exact data-authoring names are
still provisional. `+0x54` is the initial runtime slice ordinal (possibly the
resolved insertion-point choice), `+0x58` is its paired key (plausibly the
spawn-point-name hash), and `+0x5c` remains a candidate initial-slice-set or
initial-phase hash. See `notes/newer-bungie-types-cross-title-re.md`.

Installed package metadata reinforces the local-resolution model. The Tower
package exposes `city_tower_default1` and a `0x23f`-byte
`city_tower_default1:scenario_client`. The Venus activity package exposes the
likely Ishtar scenario symbol `act_venus_m01_engineering` with a much larger
`0xafe`-byte `scenario_client`. These are package-local activity resources,
not public manifest slice-set rows. The package format still needs to be
decoded far enough to enumerate each scenario's allowed numeric slice indices
and spawn symbols.

## Current Manipulability

The current server understands enough to identify what the client selected,
route a known launch into a capture-backed implementation, and rewrite live
session tokens/endpoints/peer records. It does not yet expose a generic,
truthful `{activity_hash, slice_set, spawn}` launch API.

Current capabilities:

- identify arbitrary Director activity selections by activity definition and
  type hash;
- project unlock/progression state so known destinations and activities appear
  in the Director;
- load the known Tower fixture path;
- route Venus selection into the fixed Ishtar capture corpus;
- use an unlocked Venus selection as a carrier while projecting a different
  shipped internal root/hash/validated Activity-node short ID from server
  authority state;
- reach a transient rendered Venus world using rewritten live session and peer
  values.

Current limitations:

- `last_destination=venus` selects the fixed
  `venus_20260728_mission` projection and fixture path; it is not a generic
  activity selector;
- many `global_activity_state`, `world_globals_state`, membership, sensor, and
  authority bodies remain capture-backed rather than generated from a typed
  `ActivitySession` model;
- the exact wire origin and encoding of the selected initial slice-set remains
  unknown;
- the client-side catalog of allowed slice-set indices and valid spawn symbols
  has not been extracted per activity;
- the server does not yet model the later compact acknowledgements and ongoing
  peer/world replication needed to keep the Venus session alive.

Accordingly:

| Requested control | Status |
| --- | --- |
| Determine which activity the client chose | Understood |
| Route a known activity to a captured implementation | Understood and implemented for Tower/Ishtar |
| Arbitrarily substitute one activity for another | Portable root/hash/catalog-index substitution is proven through activity-BAP startup. Run431 additionally resolves the residual Plains package family and carries target ordinal `0x48` through both world-controller producer phases; local access checks and per-activity world/session state can still reject other targets |
| Choose an arbitrary activity-local slice-set | Runtime sink understood; wire source and valid-index catalog unresolved |
| Choose an arbitrary spawn within that slice-set | Separate selector understood; valid spawn mapping unresolved |
| Sustain arbitrary peer-hosted activities | Not yet; typed authority/replication generation is still required |

## Implementation Direction

The next server abstraction should separate selection from session state:

```text
ActivitySelection {
    activity_definition_hash
    activity_type_hash
    initial_slice_set_index
    spawn_selector
    peer_mode
}

ActivitySession {
    desired_activity_descriptor
    active_activity_descriptor
    activity_roles
    membership_revision
    world_globals_revision
    sensor_epoch
    authority_revision
    replication_epoch
}
```

These are architectural fields, not claimed wire layouts. The fixed Tower and
Venus fixtures can become test vectors for a generator as each structure is
recovered.

The highest-value next proof is a differential runtime trace at the two client
sinks:

1. record the requested/active activity descriptor during Tower and Ishtar
   transitions;
2. record the selected initial slice index and spawn selector immediately
   before `TransitionActivitySliceSet`;
3. align those values with the immediately preceding `0x01`, `0x02`, and goal
   state applications;
4. repeat with another activity that has a different initial slice to isolate
   the changing wire bits.

That experiment should convert the remaining slice-set question from a broad
packet search into a direct value-to-wire correlation.

Run431 supplies a later activity-level result but does not close the slice
question. A sacrificial Mars Director selection was redirected to residual
`patrol_plains_com01`; the client opened the associated
`ps3_mars_activities_activityo_0280_{0,1,2,3}.pkg` family during launch and
carried target runtime ordinal `0x48` through both setter/producer/transition
phases. No Venus activity package opened in that transition window. This
proves server-driven target activity resolution rather than the earlier
target-key/Ishtar false positive. It does not yet map runtime ordinal `0x48`
back to activity-local Oasis record index `46` or visibly prove the selected
spawn/slice, so the `{activity, slice_set, spawn}` API remains incomplete.

## Dreadnaught Carrier Experiment (2026-08-15)

The new `-activity-authority-override` modes rewrite the captured Ishtar
`global_activity_state` at bit granularity while leaving Director visibility
and the client's subtype-4 selection untouched. The currently validated
Dreadnaught targets are:

| Mode suffix | Internal root | Hash | Activity-node short ID |
| --- | --- | ---: | ---: |
| `touchdown` | `mission_touchdown` | `0x368a1501` | 272 |
| `patrol` | `hiveship_patrols_1` | `0xbdb85af5` | 91 |

The contiguous `83..92` sequence found beside the ten hiveship roots is a
package-local root-ordinal space, not the active Activity-node index. Projected
IDs must come from the active Activity-node table. Active ID `83` is The
Summoning Pits (`0x670ac18a`); ID `272` is the level-28 public The Dreadnaught
activity (`0xbe2a2b4d`). Unvalidated modes based on the package-local sequence
are deliberately not exposed.

Both patrol and correctly indexed touchdown reached the activity connection
and, without a local Taken King license, failed the DLC predicate (`0x17`, UI
`banana`). A temporary diagnostic using the level-1 Prelude node (`229`),
which has no direct simple node requirements, also returned `banana`. The
earlier touchdown/ID-83 `urchin` result belonged to a mismatched Summoning Pits
node and is not Dreadnaught admission evidence.

An explicitly authorized owned-content compatibility test on 2026-08-16
changed the DLC rejection branch at `0x0036ea24` and, in its final form,
accepted only runtime unlock operand `0x138b` (The Taken King) while preserving
all other unlock evaluation. The correct touchdown/node-272 run advanced from
`banana` to the independent permission boundary. Static analysis of the exact
node record shows native field `+0x48 = 28`, but the evaluator and meaning of
that field are not currently recovered.

Setting direct source slot `879` to `7` was insufficient. Rewriting both the
roster and full p0 `0x30d274d2` character-level fields made level 40/light 42
render in character select and orbit, but admission still failed. A live array
at `0x600a1b98 + 0x4004` contained `0x41230453` (`10.1885557`) and a late p0
resend did not invalidate it; its owner and relationship to admission remain
unknown. The earlier chain through `0x00c38970`, `0x00c3467c`, `0x00c34478`,
and `0x00c50910` is withdrawn because those addresses are CRI movie/audio
middleware in the real EBOOT. This remains an incomplete Dreadnaught world
load, but it is a positive arbitrary-identity and TTK-license-boundary result.

A fireteam/remote-host join is not expected to bypass the check. It is
evaluated by `ContinueProcessActivityWorldTransition` before topology and peer
world transport are established, against the local resolved activity and
local account state.
