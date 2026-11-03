# Package-derived bubble and sensor initialization

For the general population mechanism, coherent S05 application stages, actor
revision domains and the dynamically verified ordinary/carrier paths, see
[enemy spawning](enemy-spawning.md).

September 26: Moon/Mars/Venus use authored primary/ambient catalogs and typed
startup authority through the first objective. Constructor state is overlaid
with current lifetime/cinematic/objective state; snapshots preserve progress.
Owned player readiness, matching load events and structurally decoded cinematic
incidents drive transitions. Cinematic timing remains provisional pending the
native family-6 consumer and remote trials. See
[the startup findings](../progress_logs/2026-09-26-destination-startup-generation.md)
and [the shared handoff](capture-replacement-plan.md).

September 26 source-scope correction: the exporter now preserves `resource_groups`
from scene resource arrays at native+04/+0c/+14. Current capture-backed serving
uses group0+2 for primary and group0+1 for auxiliary; native role names remain
unresolved. Missing source metadata is an error in generated destination snapshots,
not permission to emit every sensor. Retained authority overlays only scoped keys.
This affects Guardian side scenes and Moon/Mars/Venus primary rosters; Tower uses
a separate snapshot path. Lair's106 activity-global definitions are shared
across its authored encounter states at first admission.
See [the story source audit](../progress_logs/2026-09-26-story-generation.md).
For Restoration/Dark Within/Warmind, authored scenario state+0x0c is the native
`in-public-bubble` flag. Their primary additionally owns group1 global placements
from private states, selected across that admitted scenario. Missing public/private
metadata fails validation; original resource groups stay intact. This adds four
controllers already present before first Current in independent mission streams,
while excluding 572 public group1 globals. Typed initial authority supplies two
inactive timers, a reconstructed one-shot 300-tick Blast-transition timer, and
the object filter's extracted family4 content token. Publication and replacement
recovery preserve later commands. See [the initialization evidence](../progress_logs/2026-10-02-authored-initialization.md).
Cosmodrome and Venus ambient population/entry policy is now generated from
authored state; remote encounter acceptance remains pending. Constructor-valid
state alone does not establish preservation of prior active encounters.

Research checked September 17, 2026. **Static packages can supply a large part
of the missing scene catalog, including readable authored names.** D1 also has
a native reset-without-body path for initializing schema state. Together these
provide a credible replacement for captured scene snapshots, but do not recover
a complete mission script or make arbitrary all-zero state correct.

The prototype is `tools/package_sensor_catalog.py`. Durable normalized evidence:
[`guardian-catalog.json`](../captures/ps3/analysis/sensor-catalog-20260917/guardian-catalog.json).
The follow-up implementation embeds compact scenario catalogs in
`v2/internal/bap/content/` and provides typed initial-state encoders. Native
reset-only initialization has now been tested live; it clears the initialization
barrier but does not activate Tower NPCs. See the experiment results below.

## What currently needs generalizing

There are three separate problems:

1. **Travel protocol:** maintain current/requested references, membership,
   entity authority, sensor ownership, epochs, purge ordering and the global
   activity's active slice. `bubble.go` already synthesizes much of this from
   requests, but Tower and Guardian adapters still have activity-specific
   admission/scene selection. Ownership uses the source map slice set (`current wire index >> 3`),
   not a destination lookup; slot64 is global. This was misinterpreted before
   the three-area Tower experiment.
2. **Scene initialization:** enumerate every applicable sensor and provide its
   initial authoritative state. `bubble_sensors.go` now generates Tower destination scenes.
   Guardian and the three early Cosmodrome stories now use typed mission state
   over their scoped authored rosters. Missing initial records can block the
   entire pending update queue, including records unrelated to the missing one.
3. **Gameplay state:** choose active phases, enable squads/objects, advance
   objectives, acknowledge sequences and remember cleared encounters. Valid
   initialization alone does not select the right encounter or spawn enemies.

The recent Guardian departure failure illustrates problem 2: seventeen common
scoreboard/timer/unassigned-player records were missing, and the client waited
for their initialization. Completing that set unblocked the cinematic. The
late travel fix also required problem 1: updating global schema `80800b8f`
fields 6/7 independently of membership. See [guardian-intro.md](guardian-intro.md)
and [bubble-transitions.md](bubble-transitions.md).

Returning to a bubble must restore instance state, not reset the scene to its
first visit. A package-derived reset is for a newly initialized sensor; cleared
enemies, collected objects and mission progress must survive unloading/reloading.

## Static D1 proof

The complete selection path is now decoded for these PS3 TTK scenes:

`scenario_client` (file type `0x80`) → bubble/state arrays (`8080060c`,
`808006a8`) → scene entry (`808008f0`) → three resource-list arrays →
object tables (`8080076e`) → applicable placements and component descriptors.
The scenario tag is `80c7a005` for Tower and `80cb800d` for the intro.
Map-local placements and global placements are selected separately. A scenario
state, not just an activity or registry key, determines the roster.

| Scene | State hash | Package sensor count | Registry comparison |
| --- | --- | ---: | --- |
| Tower Plaza | `174dce22` | 109 | Fresh live registry: exact |
| Tower Hangar | `a07af05d` | 115 | Live registry: exact |
| Tower North | `dd34dc86` | 100 | Fresh live registry: exact |
| Intro Breach | `a38f9d03` | 249 | Saved successful live registry: exact |
| Intro Divide | `1eee6a63` | 136 | Saved successful live registry: exact |
| Intro Dock 13 | `194d9275` | 121 | Saved successful live registry: exact |
| Intro departure movie | `439d9d22` | 22 | Saved successful live registry: exact |
| Intro highway | `da43c5ad` | 139 | Fresh live registry: exact |
| Intro opening movie | `00bc0bb1` | 24 | Fresh live registry: exact |

Exact means equal key/family/index sets and matching authoritative/sensed schema
handles, with no missing or extra sensors. Retail Plaza snapshots contain 120
records because they also include eleven preloaded global Hangar sensors. This
is residency, not evidence for eleven more Plaza-local placements.

The earlier pilot's five missing descriptors and out-of-scope common sensors
were resolved by following the selected state's resource lists. Implicit squad
references in combatant descriptors also contribute family-1 bindings. Their
schema pair is an explicit, verified family annotation; it is not stored as an
ordinary explicit descriptor beside every squad slot. The field previously
called a parent object is actually an `808009a2` entity-placement table. It
contains transforms/entities and must not be recursively treated as a sensor
object. All-zero indirect placements are patched-out resources.

An important trap: `80cb8165`, `80cb8ce4`, `80cb8d51` and `80cb90b3` all carry
registry key `992bb471` with different placements. A global map from registry
key to one object would silently select the wrong scene. Preserve activity,
scenario/state, object tag, phase and placement identity. The scenario-aware exporter selects the applicable alias and rejects missing
resources or conflicting schema bindings. The unrestricted object inventory
is still only an inventory, not a valid active roster.

No universal ready-to-send initial sensor-state blob was identified in these
packages. What is established is the roster/placement/schema metadata. Schema
initialization is available in the client binary; the authoritative values
needed for a particular encounter belong to runtime state and mission logic.

## Authored names and sensor meanings

Examples recovered without brute force:

| D1 identity | Authored name | Interpretation |
| --- | --- | --- |
| `fc0e45a3:29:109` | `pt_fallen_b_spawn` | Player trigger associated with spawning Fallen |
| `992bb471:29:35` | `cosmo_m0_phase01_breach.obj_get_weapon._player_trigger` | Weapon-objective player trigger |
| `992bb471:32:11` | `cosmo_m0_phase01_breach.obj_get_weapon._player_objective` | Player objective/waypoint |
| `992bb471:6:29` | `cosmo_m0_phase04_outro.pf_105_cto._cinematic` | Departure cinematic |

These labels describe authored purpose, not a decoded condition/action graph.
For example, the trigger's name does not establish its radius or which event
enables it. Geometry and references require following additional component data.

Observed D1 family/schema pairs below come from package descriptors and the
saved live registry comparison. Meanings combine authored names and existing
D1 behavior; tentative interpretations are marked.

| Family | Meaning | Sensed schema | Authoritative schema |
| ---: | --- | --- | --- |
| 1 | Squad/group (`sq_*`) | `80800357` | `8080071e` |
| 2 | Combatant/actor, including transport actors | `808005d9` | `80800868` |
| 3 | AI objective (`obj_breach_fallen01`), distinct from UI waypoint | `80800830` | `808004fa` |
| 4 | Object/device, including weapons and collectible objects | `80800387` | `808007d9` |
| 5 | Sequence (`_incoming_sequence`, `_completion_sequence`) | — | `808029a1` |
| 6 | Cinematic | — | `8080254d` |
| 24 | Hop-on, tentative (`ho_ghostlight`) | `8080048a` | `8080065c` |
| 28 | Player monitor (`pm_in_wall`) | `808005c3` | `808006eb` |
| 29 | Player trigger | — | `80800463` |
| 30 | Toggle, tentative (`tg_m0_gating`) | — | `8080040e` |
| 32 | Player objective/waypoint | — | `80802a1b` |
| 33 | Object filter | — | `80800750` |
| 37 | Passenger (`skiff_passenger`) | `8080228d` | `80802213` |
| 40 | Authored scene/animation task, exact class name tentative | — | `80800556` |

Family37 fresh authority and sensed buffers both begin with scalar0 and a null
sensor reference. The sensed envelope independently has reset=true, flag=false
and sequence0 in14 full records across three runs. The typed mission initializer
reproduces those complete records; four observed attach/release publications
reset full authority while omitting sense. Validated C06 retires fresh sensed
initialization across primary replacement and authority-baseline recovery. An
explicit Lair checkpoint creates a new controller lifetime. `Unknown00` remains
unnamed after the documented native consumer search; these are bounded wire and
lifecycle findings, not a recovered universal attachment engine. Evidence:
`progress_logs/2026-09-29-passenger-state-lifetime.md`.

One concrete remaining decoder gap is July30 frame54007: production
`DecodeStorySense` rejects dynamic type34 schema `8080244d`. This is separate
from the decoded passenger records and must remain visible in broad corpus
completeness claims.

C06 decoding shares the family/schema bindings from the normalized package
catalogs. Startup rejects conflicting bindings and unknown sensed schema roots;
complete decoding still precedes stream/scene ownership validation. The current
catalogs contain ten sensed families:1,2,3,4,12,22,24,28,37,39. Family4 retains
its typed dynamic object-value decoder; the others retain present scalar/nested
fields using exported native schema metadata.

The holder observation schema8080048a/root01202e00 is distinct from its
8080065c authority: native+00 is a mandatory biased signed32 integer, and+04
a mandatory Boolean. Their gameplay meaning remains unknown; do not interpret
them as the authority's target/filter. Guardian's native ghostlight observation
`fc0e45a3:24:101` reports0/true,sequence1. Family22 schema80803167/root011dcf48
has six optional fields at+00/+04/+08/+0C/+10/+14 (alternating real32 and signed32;
semantics unresolved). NUX39's80802b18/root0117b070 contains its independent
counted16-entry sensed vector; absent entries and present zero remain distinct.
These observations are retained, not automatically reflected into authority or
interpreted as mission completion. See the native holder fixture provenance in
`v2/internal/bap/testdata/guardian-holder-sense.json`.

Sensed schemas carry client/world-host observations; authoritative schemas carry
server-owned state/commands. A missing sensed schema does not mean the resource
cannot report events: several families report discrete incidents instead. The
existing intro handling observes trigger and cinematic events this way.

Declared non-sensor resources include firing areas (41), firing-area sets (42),
squad groups (43), navigation/activity points (44), point sets (45), bubble
references (55), command paths/scripts (56), geometric trigger volumes (58),
utility definitions (59, tentative), phases (60) and slot references (61).
The resolved 55/56/61 descriptors have neither schema. Do not send every named
slot as an authoritative sensor. In particular, a geometric trigger volume is
not the same object as a family-29 player-trigger sensor that uses it.

Phase names reproduce stored placement hashes with **FNV-1**, multiply then XOR:

| Authored phase | Hash |
| --- | --- |
| `cosmo_m0_phase00_highway` | `65215be6` |
| `cosmo_m0_phase01_breach` | `36d0e115` |
| `cosmo_m0_phase01b_breach` | `4d2fe635` |
| `cosmo_m0_phase02_graveyard` | `14173cc6` |
| `cosmo_m0_phase03_hangar` | `420d62e9` |

The tool computes slot-name hashes and joins placement phase hashes to family-60
names, preserving multiple matches. It does not claim registry key `992bb471`
is the hash of any of these names. `811c9dc5` is the empty-string FNV-1 value.

## Native schema initialization

Complete mission lifetime and passenger command authorities use the shared
full-reset policy in `missionCommandRecord`; sparse optional controllers retain
their own policy. The lifetime survey covers222 full records across three runs
and phases0/1/3/4/6/7/8, all reset1. This fixes the reset envelope without
inventing earlier lifetime scalar semantics. Dynamic value schema8080244d is
also decoded with its optional native+0c four-bit code retained as
`Unknown0CQuantized`, preserving absence versus zero. Evidence and scope:
`progress_logs/2026-09-29-dynamic-value-lifetime-reset.md` and
`captures/ps3/analysis/peer-parity-20260929/decoder-lifetime-proof.json`.

Static PS3 1.24 trace in the same binary used by the existing schema research:

- Sensor stream consumer `001df644` reads the auth schema at sensor `+0x0c`,
  sensed schema at `+0x08`, and auth reset bit at `001df7dc`.
- With reset set, `001df818` calls `001dbcbc(schema, buffer)`, which forwards to
  `002785e4`. This resolves schema metadata, clears its memory footprint and
  conditionally invokes schema field initialization at `00278774`. It is not
  equivalent to sending a zero-filled serialized bitstream.
- Optional decoder `001db34c` reads body-present at `001db4d4`. False skips the
  delta decoder (`00277dec`) and returns the destination-capacity result in
  `r31` (`001db56c`). An absent body is not intrinsically a decode failure.
- The consumer's success path clears sensor `initial_pending` at `+0x15`
  (`001df978`) and decrements the manager's pending count at `+0x618`.
- Conversely, reset=false for a still-uninitialized sensor redirects decoding
  to a throwaway stack buffer (`001df82c`) and prevents it becoming initialized.

Thus a correctly framed record can request **reset=true, auth-body-present=false**
and, when applicable, **sensed-state-present=false**, avoiding per-instance
captured initial values. Required record/header identity and schema applicability
still matter. Native constructor defaults are not necessarily useful gameplay
defaults: player admission, timers, active encounters and objectives require
explicit state. Live Tower trials verify this reset path for the placed social-scene sensors.
They do not establish that arbitrary gameplay state can be reset safely. In
particular, activity-wide player and cinematic state have a different lifetime
from destination-local resources.

Generated initialization distinguishes authored visitation, current server
authority, and a client's initialized scene. A pre-load snapshot can be discarded
before native resources exist. A new committed client scene therefore needs both
stream-start and authority reset for its full current snapshot. Reset applies
constructor defaults before decoding the supplied current values; it must not
replace retained statistics, rewards, player metadata or completed encounters
with first-visit policy. Native sensed state is independent: absent sensed tails
leave existing observations intact. Player and NUX authority initialization must
not imply a sensed-buffer reset.

The Moon load handshake can explicitly report Current9 → Current=-1 → Current9.
An explicit negative Current retires the client scene latch even when the next
authored scene is identical; an omitted Current in a sparse report does not.
This latch is independent of admitted entity ownership, which remains active
through the clear/recommit handshake. An aggregate-empty C20/C19 entity release
does not withdraw sensor ownership or start a claim/purge exchange, including
before the first Current reference. A batch created without a valid source
cannot bind later nonempty contributions to a newly committed destination. Nonempty
releases retain their frozen source until S17 claim, client C1a purge request,
and server S18 purge publication; scene/load C15 processing remains independent.
Ordinary local crossings still retain activity-wide state and honor source
release/purge ordering. The common generator's separate client-initialization
path has regression coverage for these cases; destination live acceptance is
recorded in the September26 bootstrap validation log.

C06 sensed reports use a Boolean-linked record chain, not a 64-record array.
Native builder `001decb0` walks dirty sensor registries, writes each sensor key,
schema state and sequence, then terminates the chain. Its `0x40` comparisons are
the bit writer's 64-bit reservoir. Generated Guardian Breach initialization
produced a valid 76-record native report (30 family1, 45 family2, one family3),
all sequence1 in registry `fc0e45a3`. Parser cardinality is therefore bounded by
the input framing: ten prefix bits, a final false bit, and at least89 bits per
record. Schema capacity/depth, exact padding and complete-batch scene ownership
remain separate checks. Independent native evidence is
`v2/internal/bap/testdata/guardian-breach-initial-sense.bin`; provenance is in its
adjacent JSON and the generated Guardian acceptance log.

The middle eight bits of the ten-bit C06 prefix carry the membership-load
epoch. Native `001deca8` stores the byte at sensed-manager`+0x608`;
`001d8514..001d8524` obtains it from membership-wrapper`+0x5010`, which is
decoded membership-object`+0x5008`, the first u8 in schema`80800c93`.
Builder`001decb0` serializes that byte at prefix bit1. Original July28 Ishtar
independently changes S05/C06 epochs0→1→2 across two true resets. The high
Boolean remains unnamed and the final prefix bit is literal zero. This epoch
can reject a delayed pre-reset Started report; it does not distinguish ordinary
same-epoch reconnects or replace per-record sequence/ownership checks. Exact
instructions, schema fields and original complete C06 bodies are in
[the reset-epoch contract](../progress_logs/2026-10-17-darkness-implementation/shared-re/c06-load-epoch-contract.json).

## Live Tower initialization

The package roster plus typed, annotated defaults initializes Plaza, Hangar and
North. A reset-only trial cleared all pending sensors but left Amanda absent.
Actor activation requires a generation and enabled bit; enabling every named
actor also spawns authored inactive alternatives, so the policy is explicit.
Family40 performance task/state/serial restores Amanda's normal idle animation.
Plaza/Hangar defaults are decoded from hardware; North active/inactive choices
are inferred annotations, with Eva Levante verified visually. North performance
state has not been reconstructed from hardware.

Two distinct mistakes looked like initialization problems:

- Resetting common player/cinematic admission on each crossing caused `bird`.
  Bootstrap initializes these once; destination snapshots preserve their
  activity lifetime.
- Releasing an owner slot chosen from the destination worked accidentally on
  the two-area Plaza/Hangar path, but left Plaza empty after North. Native RE
  identifies the source map slot, `current wire index >> 3`. Releasing North's
  slot0 restores a populated Plaza; slot64 is the separate global domain.

No per-North destination sensor packet was available or needed. The roster was
exported from its scenario state, then given named actor defaults. This does
not establish that every authored optional vendor or seasonal device should
be enabled. See the dated experiment log for the exact trial outcomes.

## Guardian empirical result

Resetting local area auth, while preserving mission/music/player admission,
completed both cinematics and initialized all 139 outdoor sensors. The game
nevertheless stayed on a black loading screen with zero pending flags.
Enabling the four package-listed local player triggers (schema `80800463`,
enabled=true and the observed signed time-like value 0) caused the encounter-
loaded event and released the existing gameplay-spawn continuation within one
second. This was a server-state intervention before any movement/memory write.

With that trigger policy on subsequent local initialization, the Breach reached
249 sensors, 0 pending. The measured 24-hop route acquired the rifle normally and
fired it (ammo25→24), then four corridor hops emitted the expected trigger
signals. A level 1 Dreg was visibly present, approached and attacked the player.
A bounded vitality assist was used only for the post-rifle encounter trial.

This does **not** recover a mission from names alone. Existing mission commands
still handled objectives, actor activation, lights and weapon publication.
The experiment replaced local values within the existing admission rosters;
complete package-only roster equality is a separate static/live comparison.
Later encounters, ambient-animation equivalence and revisit/death state were
not validated with reset defaults. Guardian production snapshots therefore
remain intact; the opt-in research patch and reproduction procedure are in
[the experiment log](../progress_logs/2026-09-17-generated-bubble-initialization.md).
[Compact verdicts and screenshots](../captures/rpcs3/analysis/20260917-generated-bubbles/README.md)
separate this experiment from retail capture evidence.

## Per-player initialization versus P2P

Each client builds its own sensor registry and has its own `initial_pending`
barrier. Server initialization must reach every participant loading that scene,
including guests; a host's initialized registry does not initialize a guest's
registry. Existing shared-Tower admission publishes S05 state to both roles
(`tower_shared_state.go`), with live player identity projected separately.

Entity simulation and sensed observations can be replicated by the elected
world host over P2P. This does not replace authoritative sensor ownership,
initial records, membership or gameplay commands from the service. A mission
should retain one shared instance state and publish the applicable values to
each resident client, rather than advancing a separate script for each guest.
The new builder accepts retained instance records ahead of defaults; that API
is not itself a completed generic mission-state store. This spike's new live
trials are single-player; no new two-client replication claim is made.

## Charm and Sunrise

Charm inspected at `50d36ee1f9ecadad7522504c20b1f3f9c97e30af`:
[ROI activity structures](https://github.com/MontagueM/Charm/blob/50d36ee1f9ecadad7522504c20b1f3f9c97e30af/Tiger/Schema/Activity/ActivityStructsROI.cs)
provide the activity/bubble/phase/resource-table graph, including `S6E078080`.
This is a useful structural guide to placements and map geometry, not an
authoritative-state dump. PS3 TTK uses 32-bit big-endian layouts; Charm's ROI
structures cannot be applied byte-for-byte.

Sunrise inspected at `5dc628ec50a36030e106bc6a74e305d58b668356`. Its current
implementation is considerably beyond its old README:

- [Scenario reader](https://github.com/stanuwu/Sunrise/blob/5dc628ec50a36030e106bc6a74e305d58b668356/Sunrise/src/middleware/content/packages/tables/scenario_reader.cpp)
  and adjacent slot-descriptor/bubble-state readers resolve authored scene
  state into object slots and schema handles.
- [Activity SDK seed selection](https://github.com/stanuwu/Sunrise/blob/5dc628ec50a36030e106bc6a74e305d58b668356/Sunrise/src/state/activity_sdk/activity_sdk_seeds.cpp)
  preserves object/state identity; roster publication waits for appropriate
  client-held region state.
- [Sensor record encoder](https://github.com/stanuwu/Sunrise/blob/5dc628ec50a36030e106bc6a74e305d58b668356/Sunrise/src/middleware/bap/activity_message/activity_sensor_auth_blocks.cpp)
  uses reset-only mission seeds, with explicit player/lifetime spawn state.
  Typed auth schemas and sensed receipts support gameplay scripts separately.

Recent community work is directly relevant:

- [#105, merged](https://github.com/stanuwu/Sunrise/pull/105): fixed a truncated
  map-generator auth body that could leave roster application/loading stuck.
  Fixed arrays of 32/64 bytes had been treated as individual bytes.
- [#103, merged](https://github.com/stanuwu/Sunrise/pull/103): native arrival and
  host/spawn ordering, rather than only delayed sends.
- [#107, merged](https://github.com/stanuwu/Sunrise/pull/107): Nyxaraa's 1AU/native
  mission SDK expansion. Review removed client-hook-heavy portions; the original
  fork/demo claims should not all be attributed to the merged implementation.
- [#119, open when checked](https://github.com/stanuwu/Sunrise/pull/119): authored
  scenes without resources and complete participant-table reading. Useful leads,
  not established upstream behavior yet.
- [#111, closed unmerged](https://github.com/stanuwu/Sunrise/pull/111): an attempted
  initial-state region propagation fix, illustrating the state-selection issue.

D2 has the same broad architecture but different family numbering (player 13
versus D1 12; player trigger 31 versus 29; scene 43 versus 40), schema IDs and
encodings. Reuse the architectural approach, not D2 packets or numeric enums.
No external implementation was copied into the D1 tool.

## Remaining implementation work

The scenario/resource walker, exact roster export, source-map ownership rule,
native reset codec and annotated Tower defaults are implemented. Travel still
has activity-specific admission adapters, and common player/cinematic admission
is projected from existing control templates. The Tower destination-local
sensor records are generated from content metadata and typed defaults.

Next, bind instance scripts to catalog names and typed operations: enable a
squad, set an objective, await a trigger/sequence, and start a cinematic. Squad
AI-objective references, arguments, activation serials and encounter lifetimes
must be modeled explicitly before replacing the remaining Guardian commands.
The existing native captures show those values, but their policy is not implied
by slot names. Initial state and retained instance state must remain separate:
newly resident clients need current encounter state, not first-visit defaults.

Extend the verified scenario layouts to other activities with complete-source
and registry comparisons. Do not initialize every named slot: many names refer
to non-network geometry, command paths or phase labels, and active scenario
aliases select different sensor sets under the same registry key.

### September 26 destination catalog boundary

Registered story resource checksums come from the scenario's big-endian header:
primary/full uses `+8`, world/compact uses `+0c`. The native consumer at `00272a78`
compares the published checksum with `resourceRoot+8+lane*4`. A targeted Wakening
observation found lane0 rejecting `895aa862` against installed `f7aa543f`, then
producing no-active Lime. The corrected definition uses `f7aa543f` and preserves
world checksum `4776b394`.

The [registered story inventory](../captures/rpcs3/analysis/20261012-story-resource-checksum-static-scan/receipt.json)
checks all sixteen implemented story scenarios against retained full resources
or pinned raw header spans, with four fresh block-qualified full reads. Wakening
was the sole primary mismatch; all sixteen world values matched. The corrected
normal tree matches both header lanes. Future story extraction should qualify
the resource hash and length, compare both header words with serving provenance,
then roundtrip published global state for each role. Insertion, spawn and phase
hashes have separate source joins. This static invariant does not establish native
activity admission or mission completion.

Primary and ambient Moon/Mars/Venus normalized catalogs now retain the authored
state-array index and source hashes. `destinationPackageScene` selects by map
bubble and state index; constructor resets describe authored resources, while
mission controllers still own activation. Independent compressed-block hashing
validated10,269 tags/152 blocks. Moon's scenario header+0c confirms world checksum
4776b394. Latest Patrol80cb8807 and ambientCosmo80cca6a0 cannot be trusted from
the installed chain: the latest table's referenced patch2 compressed bytes fail
SHA1, so all-zero extracted scenarios are not tombstone evidence. Follow the
[core handoff](capture-replacement-plan.md) and
[integrity report](../progress_logs/2026-09-26-destination-content-integrity.json)
for exact provenance and required source recovery.


### September 26 Guardian/City generated mission state

Guardian's full24-state catalog and City primary6/ambient4-state catalogs use
exact manifest registrations (876 source tags/32 validated blocks). Authored
scene entries select constructors; named typed `MissionAuthority` supplies
current encounter/cinematic/objective state. First-visit defaults never overwrite
visited sensors. In-memory primary replacement retains mission authority and
clock/seed while revoking the closed owner and clearing connection sensing.
Shared family15 retains live statistics/rewards; NUX updates leave sense absent.

The earlier statement that Guardian commands still replay captures is superseded:
all Guardian/City serving readers are removed. Runtime other story/public-world/
Lair sites remain separate. See [the generation log](../progress_logs/2026-09-26-guardian-city-generation.md)
for native codec fields, catalog links, parity evidence and pending remote tests.

## Generated Tower lifecycle validation (September26)

Fresh client scene construction clears the sensor-stream `+614` gate in
`001de590`; `001df644` ignores non-start deltas until initialization. Tower
admission can precede construction, so its first committed scene requires a
second generated initialization. Duplicate commits do not restart an active
scene, and ordinary refresh retains observed player state.

A destination commit can arrive before the source entity-release aggregation
timer fires. The release batch retains its original source reference and is
closed before advancing Current; destination-local initialization waits for
the client C1a purge request and server S18 purge message in either ordering. Deriving the release slot from an
already advanced Current withdrew the destination and left all local sensors
initial-pending, despite playable movement and successful load reports.

Strict authenticated, capture-free a3950x validation now renders Amanda and
Rahool through a Plaza/Hangar/Plaza roundtrip, with115/109 sensors initialized,
60-second dwells and ordinary boundary movement. Activity-wide player/cinematic
records remain initialized across crossings. The route uses guarded measured
pose writes, not unassisted full-distance traversal. Evidence:
`captures/rpcs3/analysis/20260926-generated-bootstrap/solo-tower.json` and its
paired NPC screenshots. Shared Tower mutual visibility, guest rejoin and loaded-
survivor host migration also passed. The common manager-lifetime and empty-release
corrections subsequently passed Moon natural startup on both hosts and Mars
natural/early-skip startup. Native Moon/Mars objectives accept Phase1, but initial
HUD text/markers remain unproven. Venus still fails before local scene construction;
with the explicit peer option it receives native refusals2/21. See the
[bounded acceptance handoff](../progress_logs/2026-09-26-generated-bootstrap-acceptance.md)
for exact build separation, the unresolved Mars return-to-orbit stall and remaining
gameplay scope.

## Actor commands and attached cohorts (September27)

Family2 authority80800868 keeps command execution and passenger attachment in
separate revision domains. Native256e30 compares command revision at authority
+B0 with runtime+118; a new revision loads authority+B4 as the starting command
cursor. Loader287cb4 initializes execution with that cursor and288048 advances
it. An equal-revision full refresh retains the runtime cursor; retaining a full
command vector does not by itself repeat earlier commands.

The native command vector holds 32 slots. A six-bit starting position initializes
a command only when it is below the active count; a position at or beyond that
count leaves no current command. Values 32..63 therefore do not add physical
slots. This iterator boundary does not establish actor cancellation or undo of
earlier command effects. See the [exact bounds contract](../progress_logs/2026-10-26-visual-semantics/infrastructure/actor-starting-cursor001/proposal001.json).

The bounded Crota command trial observed this distinction with one held
`temper_shield_stun=true` Toggle: cursor1 at count1 skipped it, leaving the
named input and interface row41 false; cursor0 on the next ordinary revision
applied it and made both true. The complete captured authority was restored
with a fresh revision. Runtime+114 records acknowledged progress: advance288048
writes the final position/count through that pointer at288120, so it is1 after
the sole command completes even when the received cursor was0. This is native
command-control evidence, without a new shield, posture or rendered endpoint.
See the [actual proof and scope](../progress_logs/2026-10-26-visual-semantics/actors/starting-cursor001/actual-proof091.json)
and [accepted observational grade](../progress_logs/2026-10-26-visual-semantics/actors/starting-cursor001/grade-addendum092.json).

The passenger block begins at authority+8C0: count, references at+8C4, then
generation at+904 (nested+44). Consumer256788 compares that generation with
runtime+138 and checks enabled/current actor and transport readiness. Deferred
256144 resolves the listed squads and performs attachment or adjusts reservations
when the carrier interface cannot be obtained. Equal generation alone does not
rearm attachment. Native002587b0 clears the active flag on completion; a later
equal-generation refresh does not retry a completed empty cohort. Sparse hardware
publication alone does not establish that retained generated state is wrong. Native addresses and exact
analyzed executable provenance are in the
[Guardian acceptance log](../progress_logs/2026-09-26-generated-guardian-city-acceptance.md).

The [offline command-storage audit](../progress_logs/2026-09-27-offline-encounter-publication.md)
confirmed that an omitted command array entry retains its old slot even across
a new revision. Native00e30738 also leaves inactive capacity slots untouched
when count shrinks. The shared merger now preserves both active omissions and
the inactive tail; reset snapshots explicitly serialize retained active values.
An explicit empty type38 command still replaces its slot. `StartingCursor` now
names native command+04; actor passenger generation is at nested+44, not+40.
May and July use different route/cohort packet shapes but agree on command
state. The fixed reset-snapshot loss happens at unloading and does not explain
the preceding first-drop missing troops.

The [native application audit](../progress_logs/2026-09-27-spawn-lifecycle-re.md)
establishes that001df644 decodes a complete S05 record chain, applies pending
authority in three passes, then invokes separate post-application bindings before
returning. Multiple S05 messages in one server enqueue batch still have separate
application boundaries. May, July and successful capture-backed Guardian R group
cohort and squad demand in one message. The shared generated publisher now puts
distinct sensor keys into one ordered application stage; a repeated key or role
switch starts another stage. This keeps route-before-cohort and intermediate
objective phases while publishing cohort and demand together. Oversized stages
are rejected instead of split at an arbitrary record boundary.
A completed zero-demand attachment followed by late demand is a concrete failure
mechanism to test. The generic post-application binding's registration to the
actor deferred method remains an indirect-link gap, and the failed live observer
missed the transient; this is not yet a dynamically proven cause. Repeated keys
need explicit application stages, since duplicate records within one message
accumulate state before application. Ordinary non-carrier population at0020c218
and carrier candidate calculation0020da00 share builder00248704 but use different
reservation/placement paths. Authored definitions and server demand remain
separate from client/world-host allocation and sensed completion.

The [staged-publication audit](../captures/rpcs3/analysis/20260927-mission-application-stages/README.md)
preserves per-command clock resolution and reserves a stage header at its final
logical sequence, with one response context per emitted S05. Sequence gaps are
valid because the existing sequence is also a wall-time high-water clock.
Story publication reserves counters against fresh locked streams after complete
preflight; failure commits neither authority nor counters. Guardian uses the
same stage builder inside its existing admission lock. Two independent Guardian
input traces preserve final per-input sequences and retained loaded/unloaded
state; 18 Lair effects preserve ordered record bytes and reset/re-entry bytes.
This verifies publication and retention, not restored enemy allocation. The
native registration gap and dynamic causality remain open.

## Story retained control state (September27)

The [Dark Within causal audit](../captures/rpcs3/analysis/20260927-offline-story-lifecycle/README.md)
reconstructs39 preceding retail authority transitions and exercises the durable
adapter through results, persisted reopen and duplicate retries. After opening
publication, lifetime control fields match except unresolved `Unknown4C4`
(retail45228/generated0). Hive objective `ff4a0c1a:32:9` remains generated phase2
until completion; retail promotes it to3 in a21-bit delta1.995739 seconds later.
Neither the phase consumer nor the trigger is established; this is not evidence
for an authored two-second timer. Remaining objective root-field omissions
delegate to native constructor values that have not been individually recovered.
Only one independent Dark Within completion source was identified in this audit.

The September29 [retained-deadline audit](../progress_logs/2026-09-29-results-deadline-publication.md)
uses earlier Countdown authority, a declared clock origin and the actual elapsed
timer/drain path. Restoration, Dark Within and Warmind now match the complete
coupled timer/lifetime selected-account payload, including its S05 clock. These
are three neighborhoods in one hardware run. Results preserve the earlier
`Unknown4C4`, publish full lifetime reset, and derive the terminal timer sample
from its retained deadline. Its broader lifetime meaning and earlier phase
update/reset policy remain unresolved. The subsequent
[idle-publication checkpoint](../progress_logs/2026-09-29-sensor-idle-publication.md)
restores the earlier successful S05 receipt and runs the idle/results timers.
All three complete selected-account windows now match row order, bytes and
contexts under a declared clock/write origin and shared due-idle dispatch
priority. Seven independent hardware files support the recurring30-tick idle
sequence. Original TCP grouping and captured encrypted-wire equality remain
outside this comparison.

The [shared command-publication audit](../captures/rpcs3/analysis/20260927-offline-command-deltas/README.md)
now separates `missionSensorApplication.Publication` from retained authority.
Guardian, story and Lair ordinary commands serialize resolved sparse changes;
refresh/reset/re-entry still serialize `MissionAuthority`. Optional omissions
retain native state; explicit empty vectors clear it. Mandatory sequence
arguments and scalar fields remain transmitted. Generated clocks, seeds,
generations and command cursors are resolved before publication. A first
objective update that omits phase leaves the native default unspecified.

Actor and NUX counted optional arrays share active/inactive slot retention.
Regrowth explicitly publishes newly active retained slots so a client that reset
while the count was smaller converges with a continuously connected client.
Whole effects are prepared against detached authority and sensed-map snapshots;
a later invalid command cannot change shared world state or delivery contexts.
Native equal-revision actor evidence remains scoped to its command/cohort
consumers, not general full-versus-sparse equivalence. The two-run offline
comparison preserves identical accumulated state, but live callback timing and
the initial Guardian troop failure remain unresolved.

Entity release no longer uses a 100 ms aggregation timer. Map-owner withdrawal,
entity claims and membership withdrawal have distinct source-scoped lifetimes;
empty initial abdication can withdraw an owned map before first Current. Native
current/next-epoch and partial-purge semantics, including the independent June
Moon and July Guardian evidence, are summarized in
[the bubble lifecycle notes](bubble-transitions.md#incremental-entity-release-and-empty-abdication).

Family28 ambient monitors now have typed mandatory authority (`808006eb`,
reference+signed32) and sensed (`808005c3`,bool/bool/signed32/signed32) fields.
A scoped fresh-world policy uses null authority reference/+08 zero and an
independently reset zero sensed buffer. This is supported by284 record
observations across three runs (281 inactive authorities, three active), not
284 independent lifetimes or a recovered monitor-specific constructor.
Preexisting active authority remains intact. All current eligible Venus62 and
Patrol102 monitor keys are local and unique to one scene/slice.

Known initial sensed buffers belong to the retained public scene, not the
activity socket. Validated live C06 invalidates that fresh buffer across socket
replacement. Refresh and replacement omit unresolved live S05 metadata rather
than synthesizing a zero reset; complete new-manager live-state restoration
remains open. Ishtar's later committed scene now matches26/89 complete records
(previously17/89), including all nine monitors; whole output-window equality
remains unproven. See [monitor evidence](../progress_logs/2026-09-29-monitor-initialization.md).

Native001df644 does not require an explicit sensed block to clear initial
pending (+15): the sensed-success flag starts true and remains true when that
block is absent. Valid authority reset is sufficient for that branch. A
present sensed block without reset while pending is different and fails that
initialization condition. This rules out a generic "always add sensed reset"
loading fix; it does not prove native gameplay acceptance.

### Sensed feedback publication (September29)

Ordinary validated C06 retains observations without republishing the whole
scene. Owned ambient population changes publish only changed controller keys;
startup advances retain the existing full snapshot until their stage/companion
window is reconstructed. Mission publication owns deferred feedback through the
actual whole-write receipt, then drains newer demand from current state. A
retired scene cannot publish its old changed keys into its successor.

July28 startup lifetime bytes now compare exactly from preceding state plus
actual C06, but the complete windows remain open: Ready14024 includes a player;
Playing14081 includes the player roster, then objective Phase2 and scoreboard;
waypoint Phase3 follows at14121 after load/global traffic. Current startup
publishes the final Phase3 presentation immediately. The intermediate state's
necessity remains unproven; current acceptance requires correct initial HUD and
subsequent objective progression in-game, rather than the same tick schedule. See
`progress_logs/2026-09-29-sparse-feedback-publication.md` and
`captures/ps3/analysis/peer-parity-20260929/sparse-feedback-proof.json` for the
bounded source/check evidence and explicit limitations.

The October2 prior-state audit now retains family17 timers and merges sparse
family32 objectives. Dark45031 is logical Phase1 (raw2 with bias1), whereas
Venus14081 and Restoration3317 are logical Phase2; all later present Phase3
waypoints. No universal intermediate-phase gate has been recovered. Dark's
`bdf3e29c:17:30` row coinciding with startup belongs to an ambient respawn timer:
the same300-tick rearm sequence spans Restoration and persists after the opening
objectives retire. It is not established as an activity-ready response, nor
does it justify repeating other timers. See the
[corrected chronology and limits](../progress_logs/2026-10-02-startup-state-semantics.md).

## Destination cinematic retirement delivery (October 2)

Moon/Mars cinematic incidents now retain observed movie revisions separately from
published authority. Ended and direct Retired use the same frozen cinematic
publication owner as Guardian/City. Retirement publishes only the changed movie,
playable globals and membership load; its complete write commits the playable
request. A failed write retains the same batch, and ordinary owned traffic can
resume it without another incident. Same-selection replacement restores the
published baseline, retains pending observations and resets the manager-local
incident serial. A late Ended receipt cannot erase a newer Retired observation.

The outgoing membership revision is reserved before writing, allowing an early
C24 acknowledgment. Receipt application updates only the owned load goal and
placement fields, preserving newer Current/roster observations. Actual-writer
failure, cancellation, later input and replacement tests cover these boundaries.
This is delivery validation, not renewed native Moon/Mars objective or return-to-
Orbit acceptance; those remain separate from the September 26 live evidence.

### Primary activity globals and direct heartbeat publication

Lair first-primary initialization and checkpoint reconstruction register the same
106 authored global definitions from its three strike encounter states. Ordinary
primary scene snapshots now include that shared definition roster while keeping
live values and local placement lifetime separate. The source arrays and every
duplicate definition agree; auxiliary scopes remain unchanged.

The direct first-primary C0f publication retains its frozen initialization through
the existing baseline receipt, including failed-write retry and replacement.
`Published`/`Visited*` can reflect prepared initialization; use the owned write
receipt for delivery claims. Already-owned compound builders retain their own
publication plans and do not acquire a second baseline.

The four Cosmodrome group1 globals51f665ba:33:30,6071a5f0:17:17 and
bdf3e29c:17:26/30 occur before the first primary Current, not after prior scene
visits. Their authored primary registration dependency is unresolved; selected
scene/group filtering still omits them. Scenario+30's script-resource table is
an investigation lead, not yet a registration policy. Fresh Ishtar music starts
at0/0 in retail while generated policy remains stopped; restored prior music is
retained correctly through handoff. See
[the scoped evidence and remaining questions](../progress_logs/2026-10-02-public-handoff-global-residency.md).

### Patrol admission

Patrol's common activity lifetime stays Initial. Its separate authored controller
lifetime is already Playing at admission: Cosmodrome `0ec11855:16:180`, with
`_lifetime_since_last` at182 initially idle (July30 frames13498/13700). Installing
these sensors with constructor-only authority does not start the controller.
The retained typed initializer preserves this distinction across scene refreshes.
Both primary and ambient player managers receive their owned Ready/Started
observations without replacing server identity or resetting sensed buffers.
The primary uses a running scoreboard clock from successful scene publication.
Global placement scope includes all authored Patrol scene globals.

[October4 native acceptance](../captures/rpcs3/analysis/20261004-gameplay-acceptance/earth-patrol.json)
confirms Director selection, Steppes arrival, live physics movement, stable dwell
and return to orbit. It does not establish Patrol mission/combat acceptance or
resolve the custom emulator's visible sky rendering artifacts.

The same admission model now supports Moon, Venus and Mars Patrol. Each activity
binds its authored primary and ambient catalogs explicitly, with these primary
controller lifetime bindings:

| Destination | Activity hash / index | Controller registry | Lifetime / since-last | Initial public slice |
| --- | --- | --- | --- | --- |
| Moon | 1234230734 / 93 | 349cdad1 | 181 / 183 | 8, Archer's Line |
| Venus | 2045385030 / 94 | 7cf2807b | 203 / 205 | 160, The Shattered Coast arrival title |
| Mars | 2398459666 / 92 | ed129a7d | 176 / 178 | 144, The Barrens |

All are Patrol category3497767639 and use their authored default player spawn.
Venus story slice80 is Ishtar Cliffs; Patrol uses map20/state0. The October4
transition trial visually identifies its default spawn as The Shattered Coast;
the earlier admission evidence called it Headlands without preserving that
distinction. Do not infer a one-to-one mapping between HUD location titles and
scene slices from those labels alone. Package
metadata supplies controller and registry identities; the controller startup
policy extends the independently captured Earth model and is validated natively
for each destination. This does not recover later Patrol mission/bounty policies.
Moon/Mars ambient encounter catalogs now use the existing lifetime, ownership,
budget and feedback implementation. The Cosmodrome mission-role adapter remains
limited to its authored mission projections.

[Moon](../captures/rpcs3/analysis/20261004-gameplay-acceptance/moon-patrol.json),
[Venus](../captures/rpcs3/analysis/20261004-gameplay-acceptance/venus-patrol.json) and
[Mars](../captures/rpcs3/analysis/20261004-gameplay-acceptance/mars-patrol.json)
passed native Director selection, movement, connected dwell and return to Orbit
on October4. Normalized package provenance is recorded alongside those results.

## Reef social admission

Vestian Outpost is activity1390160729/category1589650888, active index39,
scenario `social_landing`, initial slice0. Its authored primary and ambient
catalogs are `reef`/`reef_world` (scenario roots81194008/811a8003). Primary and
ambient checksums are14ad9cc0/462d39c3.

Reef shares the social common registry40aebf90 with Tower: 30 player slots from
index4, lifetime at2 initially Playing, and scoreboard at0. Reef starts with an
empty new-user-experience list; Tower's tutorial entry remains Tower-specific.
The generic open-world Ready/Started acknowledgment and scoreboard clock now
use the selected activity's common registry instead of assuming4786c0e0.

The private Reef primary owns its67 local/resident controllers in authored
resource group1. Resource-group number alone does not imply a separate world
service: the July30 hardware primary publishes all101 sensors in frame37247.
Explicit activity hosting policy selects these private definitions without
rewriting package metadata. Local actors remain limited to their scene; the
eight authored global controllers stay resident across slices.

`reef_sensor_defaults.json` uses the same validated named-default loader and
typed serializers as Tower. Ordinary residents are enabled with fresh instance
generations; their standing-performance arguments come from that hardware
snapshot. Xur remains inactive. Captured sensed buffers, timed ship flybys and
historical actor generations are not copied into current authority. This is
ordinary social startup, not a recovered calendar/event or NPC-dialog scheduler.

[October4 Reef acceptance](../captures/rpcs3/analysis/20261004-gameplay-acceptance/reef.json)
confirms native arrival, visible residents, live movement, a connected70-second
dwell and normal Orbit return. No gameplay assistance was used.

A seamless `Current` change can load previously advertised global sensors
without an intervening withdrawal. Treat each newly committed slice as an
initialization boundary and republish retained authority with reset framing;
publication during an earlier preload is not proof of native registration.
Duplicate reports for the same slice must not repeat that boundary. Undying's
104→200 crossing exposed21 uninitialized respawn timers that blocked all queued
upper-encounter commands in001df358. Evidence and native-retest status are in
`captures/rpcs3/analysis/20261008-strike-trials/undying-upper-initialization.json`.
