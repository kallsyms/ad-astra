# World, environment and camera semantic inventory — 2026-10-26

This is the environment worker's inventory and first native preflight record.
It records candidates and boundaries, not successful visual verification.
The source baseline is `321cf163` plus the preexisting working changes; exact
reviewed file hashes are in `inventory.json`. No production files have been
changed by this worker. The separate script-verification worktree is untouched.

`inventory.json` contains **249 fields in 42 production structs**, **18 named
constant/enum cases**, **7 numeric domains**, **21 diagnostic tool keys**, and
**10 native RE fields that are not served by the production implementation**.
It also lists all 18 diagnostic camera dispatch indices and nine route-pose
aliases. The production rows are classified as 122 visual candidates, two
specific consumer-backed claims with unknown storage names, 50 fields with no
semantic name, 56 supporting fields and 19 aliases of existing typed state.
Unknown storage names without a specific consumer claim are excluded from the
semantic dynamic backlog. These counts describe this explicit environment
roster, not an exhaustive repository-wide claim.

`ast-coverage.jsonl` classifies every scoped shared AST ID: **1,176 declarations**
(871 Go declarations, including 661 struct fields, and 305 diagnostic script
declarations). The coordinator's original 675-row environment candidate roster
is fully included. Shared/transferred rows explicitly identify the owner and
reason; camera/tool aliases remain separate from serving fields.

The later assigned tail is fully classified in `tail-review.jsonl` (942 IDs),
and `transferred-review.jsonl` accepts another 204 IDs from actors, identity
and equipment. `coverage-index.json` deduplicates these reports to **2,213 IDs
in 113 source files** (1,908 Go and 305 diagnostic script declarations).
Assignment was review ownership, not automatic visual-test eligibility.

Every row has a stable identifier, declaration location, representation or
serialization boundary, consumer evidence, proposed experiment, and current
runtime status. `Unknown*` fields stay unknown. Supporting identity, pointer,
publication and version state is retained in the inventory so a suggestive name
does not become an unsupported visual claim.

## Scope and shared ownership

| Owner | Included fields and boundaries |
| --- | --- |
| Environment | Global/world state, activity descriptors and variables, clock domains, Current/Requested and reset/slice/load references, activity lifetime, cinematic protocol, performance graph commands, local player/camera diagnostic pose. |
| Presentation | ObjectiveWaypoint position/bubble/kind, objective/countdown timer display, music/dialogue/subtitle and visible scoreboard display. Environment supplies the clock-domain inventory. |
| Actors | Population, actor/device/hazard/collision/motion, modelled actor transforms, and native Tier/AIAggression behavior for each of `-1,0,1,2`. Environment records that enum's shared codec representation. |
| Infrastructure | Shared transport/admission identity and resource mechanics, global AST coverage, exact trial source/build and host/account leases. Whole join/host structs are listed here for clock-anchor context; their other fields do not acquire an environment claim. |

Content identifiers such as activity, spawn, phase, graph task/state and argument
hashes remain content identifiers. A literal's descriptive spelling does not
prove its physical effect. The separate content-ID inventory must establish the
installed identity before a content-specific experiment uses it.

## Experiment groups

| Group | Fields / all declared cases | Required discrimination |
| --- | --- | --- |
| ENV-G01 | `GlobalActivityState.WorldServerTime` and the separately inventoried native instance seed/activity clock | Unix-seconds snapshot versus actual time-of-day control. Outdoor Tower same-scene/camera/seed and equal activity age; `t`, `t+21600`, `t+43200`, `t-21600`, reverted `t`. Compare sky, sun and shadows, and both existing and fresh lifetimes. Unknown seed/phase ownership makes initialization results inconclusive. |
| ENV-G02 | `TickIntervalMilliseconds`, S04 `ClockAnchorTicks`, S05 clock, `ActivityClockReference`, `ActivityTimes`, retained server clocks | Milliseconds per simulation tick versus tick counts versus Unix seconds. Independent native clock samples, elapsed display/sequence, short clips and opposite/reverted controls. A timestamp roundtrip does not prove time-of-day. |
| ENV-G03 | Global bubble selection/insertion/spawn, descriptor/checkpoint, typed variable map, initial load `Idle=0`, `Cinematic=1` | Required bubble count and selector `-1/0` versus rejected positive selection; installed activity and spawn identity; fresh versus checkpoint start. Do not force malformed resource metadata as a supported visual state. |
| ENV-G04 | Current/Requested references, member readiness constants `3/4`, reset and slice-transition state, membership-load state, participation report | Normal boundary travel/reset baseline, actual client Current/Ready/Started, visible scene/avatar and bounded input response. Enumerate raw known native phases separately from unnamed representable values. Readiness flags are not automatically loading-phase enums. |
| ENV-G05 | Lifetime `Initial=0`, `Ready=1`, `Playing=3`, `Cinematic=4`, `Countdown=6`, `Results=7`, `singleFilmPostgame=8`; phase and spawn override fields | Each named state in an ordered real lifecycle; same-scene phase/override controls and ordinary respawn, actual named-group placement and return. Single-film phase8 is explicitly declared, with native validation still required by its source comment. Other unnamed values in `-1..14` stay unsupported/unverified. |
| ENV-G06 | Cinematic `Idle=1`, `Playing=2`, `Stopping=3`, `Retired=4`; result policy `NoResult=0`, `BeforePlayback=1`, `AfterRetirement=2`; scene/return and owned feedback | Real movie camera handoff, natural end and skip, original Started/Ended/Retired feedback, results ordering and actual return. Delivery/serial bookkeeping alone does not prove movie playback. |
| ENV-G07 | Nullable performance Command(Task, State, Generation), nullable Arguments and pair fields, startup JSON equivalent | Installed visible target; command omitted/present and argument omitted/empty/present differences; generation advance/retain; A/B/revert with short clip. `lights-*` effects include actor graph targets, so direct brightness is not assumed. |
| ENV-G08 | Camera/player diagnostic position, velocity, forward/up, quaternion, yaw/pitch and physics histories | Independently measured +/-XYZ and +/-yaw/pitch with opposite/reverted controls on qualified floor, correct render owner and physics/render/cache agreement, then ordinary movement. Read-only output fields do not become write APIs. |

The coordinator accepted this inventory for the first environment baseline.
The assigned lease is epyc2 slot A / account row 3; presentation uses slot B /
row 4. Infrastructure owns container/profile/port setup. This worker controlled
only its assigned server/client; the first preflight is recorded below.

## Current source evidence and limits

`WorldServerTime` is required u64 Unix seconds. The builder samples
`InstanceTime.Unix()` at admission, and the original Tower capture carries a
stable per-instance value. Its wire bit position moves with the variable map;
the old byte-aligned timestamp patch is invalid. The exact native decoding and
forwarding chain is documented in `notes/global-activity-state.md` and
`notes/tower-time-of-day-static-re.md`. Neither note establishes the final
renderer/lighting consumer. Production has no named `TimeOfDay` field.

`WorldGlobalsState.TickIntervalMilliseconds` is a real32 duration, default
100ms. Native event18 installs it at world+14. S04's `ClockAnchorTicks` and
S05 sequences are scene simulation-clock counts, and scoreboard time resolves
the referenced world's interval. They are distinct from wall time and from the
host-synchronized monotonic activity clock. Changing one without coherent
anchors/sequences can break gameplay and does not isolate daylight.

`internal/bapwire/schema.json` was parsed in full: 324 schema handles, with only
`capacity/fields` schema properties and `counted/dynamic/nested/presence/width`
field properties. It has no semantic field names or enum labels. Its field
order, nested schemas, presence and widths are encoding evidence, not an
independent semantic consumer. Production Go codecs and adapters were manually
reviewed alongside it.

The named `time of day` native renderer string is not a recovered server schema.
The current static note explicitly withdrew the earlier misleading handler
names. Related-build JSON files under `resources/types/` expose
`worldserver_time/seconds_since_1970` and newer-platform `fov_degrees` fields;
those are cross-title reference material with no serving PS3 consumer. They
must not be advertised as configurable PS3 production fields.

The production Go search found no named camera FOV, quaternion, heading,
velocity, weather, sky, atmosphere, fog or exposure control in the world/BAP
implementation. The participation initializer emits a zero vector, four zero
words and unit scale for schema8080179e, but supplies no named configurable
transform model. `SelectedActivityDelta` deliberately leaves that transform
absent. The actor codec's native optional transform is also omitted (actors
owns that boundary). Absence of a served field is not proof that the client
cannot render the phenomenon.

Diagnostic `tools/rpcs3_memory.py` exposes separate supported player-position
and camera-angle controls. Camera output pose is derived; physics position,
render cache and input angles have different ownership. The established angle
formula is `(cos(yaw)*cos(pitch), sin(yaw)*cos(pitch), -sin(pitch))`, so positive
pitch points down. Current-trial dynamic verification is still required.
There is no supported FOV/scale/quaternion/velocity write option in this helper.

## Coverage review and exclusions

The JSON's source hash list identifies the 21 production files supplying this
roster. Additional reviewed surfaces include all `internal/worldwire/*.go`,
`internal/bapwire/activity_state.go`, the numeric schema catalog, mission script
camera/environment keyword references, `activity_participation.go`'s transform
initializer, Guardian `lights-*` commands, and the current world-driving helper.

`internal/worldwire` names packet/channel ACK, peer join/address, roster and
probe transport state. It does not define environment/geometry/camera fields.
Its enums are infrastructure-owned, not silently considered visually verified.
Script objective/scene strings drive the corresponding typed projectors;
scripts found by the sky/rotation search do not define an independent camera,
weather or time-of-day scalar. Mission-specific scene/content IDs remain the
separate content inventory.

The single-film adapter's catalog/scene/film/phase/entry/film-slice/map/result
fields are explicit aliases of existing typed global, load, lifetime and
cinematic state; their 19 rows do not create 19 unrelated wire controls.
`guardianSceneCue.after/effect` is an empirical server-side wall-clock schedule,
not a recovered native duration field. Its source claims Run Z established
room lighting, which supplies a historical hypothesis for current replay.

Internal publication caches (`activityPhaseSceneState`, scene publication,
pending/supersession, group/world ownership, selected-account load transition)
do not gain independent visible semantics from their bookeeping names. Their
effects must be witnessed through the inventoried typed load/lifetime and
camera boundaries. They remain a coverage dependency for infrastructure's AST
reconciliation, not a claim that every internal cache has been experimentally
varied. API labels, error text, TCP/UDP ports, process IDs, bit-reader Position,
capture offsets and unrelated real-world timestamps are excluded as nonvisual
in this domain.

All in-scope runtime cases remain `not-run`; explicitly unnamed storage members
carry `excluded-no-semantic-name`. The shared AST reconciliation found the
previously omitted named phase8 and the single-film aliases. The next step is
a compatible custom runtime and narrow private trial overrides.

## First native preflight

`trial-001-preflight.json`, its evidence hashes and the narrow RPCN log excerpt
retain the exact baseline, fixture, accepted setup boundaries and teardown.
The custom LLVM/Vulkan client rendered title and responded to standard Cross,
but RPCN rejected protocol32 because its server now supplies protocol34. The
visible Buffalo dialog therefore preceded account login and all BAP traffic.
This qualifies neither gameplay liveness nor any environment semantic case.
Both owned containers and RPCS3 were stopped; profiles/caches and remote
original images remain preserved. There was no unchanged login retry.

The source review also found that the legacy destination-preference modes now
feed only a metrics label, despite stale comments describing activity adapters
and an orbit background. `projection-consumers.json` retains the complete
exact-baseline symbol/JSON/DB/reflection search; `projection-claim-review.md`
explains the boundary. The coordinator approved and applied the initial
three-file comment/docs proposal plus precise explanatory debug API strings;
`applied-projection-wording.patch` records that four-file delta. It preserves
storage names, accepted values, statuses and all serving behavior. `gofmt`,
scoped diff checks and existing focused tests on a separate overlay passed.
This is a source-consumer-supported wording correction, not visual proof.

## RPCN34 native addendum — 2026-10-26

The isolated custom RPCN34 runtime authenticated row3 and reached Tower Plaza
on a fresh `tower-solo-gold` DB. This is an unearned fixture. First-login setup
was committed at Brightness4 with Language-Based subtitles and held fixed.
The Tower macro's Launch click initially missed; its timeout and screenshot
were preserved. Screenshot-reviewed bounded stick recovery placed the real
cursor inside Launch and entered a fresh native Current24. The generic cursor
detector's ship-texture false positives were stopped, not accepted as cursor
ownership.

The Guardian rendered under following-camera mode0. Native actor/root/physics
ownership checks passed, ordinary controller walking displaced the same root
about3.37 world units, and current activity traffic continued. Four subsequent
untouched samples over30 seconds held the exact camera output pose.

`camera-native-review.md`, `camera-controls-measurements.json` and
`camera-evidence-hashes.json` record controlled opposite yaw/pitch and reverted
views. The coordinator independently viewed all six panels, verified the
image hash and recomputed the measurements. Its accepted result is limited to
`ENV.TOOL.actor_snapshot.angles` and `ENV.TOOL.pose_snapshot.forward`;
`inventory/root-result-reviews.jsonl` records that adjudication. The durable
compact image is `camera-controls-review.jpg`. The earlier all-not-run statement
describes the inventory/preflight stage before these two diagnostic results.

`baseline-s01-wire-decoded.json` independently parses both actual236-byte S01
copies: five Boolean variables put WorldServerTime at bit1055, with value
1793061589. `native-clock-qualified-baseline.json` follows the native slot,
handle, selected-account wrapper and core route to the retained receiver at
core+55D0, which holds the same value. It separately reads controller clock
offsets and current shared instance seed3029337235. The current native-clock
cache is not ready; the TLS fallback value remains unavailable through PINE.
No host timestamp substitutes for it.

The baseline game/server were stopped after preserving their DB, trace and
logs. The next private trial selects a separate binary and DB to exercise
same-lifetime S01 resends with the presentation probe's actual-writer
Current/epoch/admission/occurrence guard. Its typed64-bit override and ten
wire/guard tests pass. No timestamp treatment or sky semantic result has yet
been recorded in this addendum. All other fields/enums remain unverified.

## Incoming player-envelope review — 2026-10-26

`incoming-player-review.jsonl` classifies the ten later incoming AST IDs in
`player_sensor_state.go`: three structural types, three typed-payload aliases,
one supporting sequence, one unnamed bit and two separately named buffer-reset
controls. The independent authority/sensed reset bits remain `not-run`; no
shared encoding or constructor comment supplies native visual acceptance.
The current explicit roster is256 fields in44 structs:124 visual candidates,
two specific consumer claims,51 unnamed fields,57 supporting fields and22
aliases. The earlier249-field count remains the initial inventory snapshot.

## Incoming service-schedule review — 2026-10-26

`incoming-availability-review.jsonl` acknowledges six exact summary/schedule
IDs and retains the distinct selected-resource WallTime cross-reference.
The explicit roster is now261 fields in47 structs and8 numeric domains.
RuntimeUnlockFlag.Status retains every raw value[-1,0,1,2]; all remain untested.
ID/content identities233,235,3407 are separate from status behavior.
The summary response samples u64 Unix seconds directly; selected field14
zero-extends the producer's uint32 Unix clock. Neither is established as a
world renderer clock. Infrastructure retains primary unknown-application
ownership of field14; the environment row preserves its clock-domain boundary.

## Live timestamp harness boundary — 2026-10-26

The v2 fixture completed an unchanged-time resend and retained the original
native timestamp under fixed camera/root/seed/offset controls. Its +60 request
was stopped before transport by the private model hook: the ordinary writer
reparses and re-Marshals selected rows, so the second serialization encountered
an already-controlled timestamp. `live-v2-pretransport-refusal.json` proves the
actual trace contains only original-time S01 rows. The script stopped without
a retry, and the owned game/server were stopped. This is a harness defect,
not a native timestamp or sky outcome.

The separate v3 private source removes the model hook. One error-returning
interception runs after normal writer ownership validation and reserialization,
before framing/encryption/transport. The typed transform checks the entire
baseline-body SHA after normalizing only the timestamp and is idempotent for
its exact original/controlled inputs. Fourteen focused top-level tests pass,
including the real selected-account batch-to-writeMessages path, successful
transport, unchanged server cache, and changed-Current refusal with zero bytes.
The source, tests and stopped-snapshot binding are retained in the v3 artifacts.
Native timestamp treatment and sky interpretation remain pending.

## Bounded clock closure and Tower transition — 2026-10-26

The v3 trial subsequently delivered eleven hot controls and reversions in one
existing Tower lifetime. Exact S01 body bits and the actual selected-account
native retained timestamp agree for every control. Clock conversion, daylight,
renderer consumption and fresh-initialization semantics remain unresolved;
see `clock-native-review.md`. The nighttime view and intermittent raster
artifacts limit fine sky/shadow sensitivity. The final value was restored and
the override removed before the next experiment.

`tower-boundary-review.md`, `tower-client-refresh-observations.json` and
`tower-evidence-hashes.json` preserve ordinary Current24 → 16 → 24 travel,
settled Roni/Rahool scenes and the distinct loaded-map feedback 3 → 2 → 3.
Membership revision changes are supporting observations, not verification of
what the revision acknowledges. Infrastructure's corrected same-admission
window replay passes; the original failed verifier result remains preserved.
The runtime subcases record these narrow boundaries without promoting every
parent field or enum value.

## Guardian fixture qualification — 2026-10-26

Guardian-001 reached the roster but was stopped before selection when inspection
showed native history source slot673 had raw value2. No intro or cinematic
result is claimed from that attempt. Guardian-002 is a new SQLite backup of the
closed Tower snapshot, changing only `guardian_intro=true` and native history
source673/hash2c39ab77/runtime0b18 to3. It retains the original
`first_run_cinematics_played=true`; the earlier separate bool change supplies no
current BAP consumer evidence. Exact source/target DB hashes and the lack of a
legacy slot673 override are recorded in `guardian-002-trial-binding.json`.

Guardian-002 selected the preserved Titan and visibly entered the native
letterboxed opening prologue. Bounded silent clips retain that setup movie.
This client prologue is separate from server-controlled cinematic phase
acceptance. Subsequent lifetime and cinematic controls require their own
admitted receiver, scene and feedback evidence.

## Guardian-002 evidence loss — 2026-10-26

`guardian-002-evidence-loss.json` supersedes the provisional Guardian-002 phase
observations. An unchecked command after a cross-device archive rename failure
started the stale Guardian-002 server script. Server startup truncated that
trial's raw decrypted BAP trace. The owned pair was stopped before a new login.
Clips, screenshots, typed receipts and one earlier derived lifecycle extract
survive, but they do not replace the lost independent raw wire. No Guardian-002
phase result was accepted; all affected semantics remain unverified. A read-only
NAS snapshot check by infrastructure found no usable recovery.

Guardian-003 uses the consistent stopped backup recorded in its binding, with
no new DB semantic changes. Preparation, verification and launch now run as
separate checked steps. Its server start script refuses any existing trace
directory, and the actual process arguments were checked against the new DB
and new `guardian-003/server/traces-run-001` path before starting the client.
Only useful scene/performance cases and meaningful missing positives will be
revisited; no-effect phase contrasts will not be rerun solely for coverage.

## Closed Guardian and Tower evidence — 2026-10-26

`guardian-003-lifecycle-review.md` records fresh wire and bounded video for the
two authored movies, matching native Started/Retired feedback, and return to an
owned playable view. Its full raw trace was copied after stopping, with SHA256
`635ff03b9e75b0dd2f49107e8ae234a00fedd012cdf791be81f38214abcc423c`.
The later Breach readiness guard did not qualify, so no F40 or F4 mutation ran
there. This supplies no replacement proof for the lost Guardian-002 controls.

`tower-f40-review.md` records an unchanged stopped Tower fixture, exact original
F40 match, seven guarded optional-command/Generation publications, three samples
per block and an untouched timed control. Native command acceptance and its
rendered actor binding remain unresolved, so these two field subcases are
inconclusive. The independent closed raw trace has SHA256
`1a271fdb98c488f67957ee0a917fe76f841718c2c06d91a8a03b34e2013cd3a1`.
The owned client and server are stopped, overrides removed, and separate DB and
private configuration snapshots preserved before shared Tower preparation.

`native-server-time-reader/consumer-proof.md` establishes a static absolute
server-time estimate from the retained snapshot plus simulation ticks, followed
by a normalized repeating-phase caller with an unknown supplied period. The
wire snapshot, this estimate and the synchronized world-controller millisecond
clock remain distinct. No renderer/daylight consumer or runtime returned phase
has been established. Current notes now distinguish the generated server and
bounded hot controls from the older fixed replay. Root accepted this static
consumer scope without native visual promotion; no further blind clock offsets
ran.

## Closed contrasts and offline joins — 2026-10-27

Shared Tower run004 qualified two actual native participants and reciprocal
visible jumps. The guarded self ParticipationMember.DisplayName publication
and authority-only F12 Team0/1/0 block delivered their exact native values but
did not qualify the eligible rendering consumer's response. Name and Team
remain inconclusive, with original/cleanup wire and fixed observer evidence in
`shared-tower/run004-review.json` and the presentation owner's canonical cases.
Both clients and the shared server are stopped; profiles and closed traces are
preserved. No further Tower Team trial is proposed.

Guardian005 missed the first-movie preparation window and supplies no field
outcome. Guardian006 armed its watcher and entire bounded capture before
launch, then emitted setup normalization, unchanged Playing2 and Phase3 using
the same reviewed v5 binary. Independent native decoding finds only the Phase
bit changed between the measured records. Authored camera imagery continued
and no native Ended/Retired arrived during the remaining bounded observation.
`guardian-006-review.md` records this inconclusive Phase3 contrast separately
from Guardian003's positive ordinary play/retire observation. Root reviewed the
original trace and clip as `root-environment-cinematic006-phase3`. This is not
proof that Stopping3 means an immediate movie stop. The owned client/server
are stopped and closed evidence is preserved.

The presentation owner's Results setup independently qualified native F16
Phase7/PhaseIndex3 with canonical F17 and an Activity Rewards screen. Root
accepted only that observational value7 witness as
`root-presentation-stats011-results-enum`; `runtime-semantic-cases.json` links
the exact source IDs and the original owner receipts. Earned completion,
granted rewards and isolated Phase/counter causality are not inferred.

`launch-source-joins-review.md` adds offline full-schema checks of the existing
Guardian006 and Tower v3 packets. Guardian's global/load pair113/eaec2335 joins
Current113 and loaded map14. All 20 Tower S01 records retain pair24/811c9dc5
while Current changes24/16/24; Tower F16 MapBubble remains -1 while C11 reports
3/2/3. This prevents a generated-core forwarding rule from becoming a universal
Tower invariant. Both trials retain F16 spawn defaults, with no named-group
selection proof. The additional source/observation proposals await root review.

`source-case-gap-proposals.jsonl` retains every one of the 61 assigned source
IDs in 17 declaration groups with explicit consumers and child links. The
reviewed 31 files hash-match the frozen source. Internal policy functions,
resource identities and publication enum branches are distinguished from the
three pending wire definitions: ActivityPhaseIncident.ActivityIndex,
ActivityPhaseIncident.PhaseHash and SensorStreamHeader.Sequence. These source
associations do not promote visual status or imply 61 new experiments.

Root subsequently accepted the 17 per-ID launch associations and all 61 source
gap rows, with the independent identity review's three direct forwarding
supplements. `source-association-root-acceptance.json` links each exact accepted
ledger line and preserves the reviewed proposal hashes. Acceptance is source
only: unresolved native consumers remain eligible, with explicit definitions in
`wire-source-case-definitions.json`. The next authorized native comparison is
the narrowly scoped Council/Hall group plan in
`spawn-group-candidate-review.md`; no independent slice-field effect is inferred.

The Council/Hall/Council cold-admission block is now closed and accepted as
`root-environment-spawn-group-council-hall001` (review 129).
`spawn-group-result-review.md` and `spawn-group-root-review-bundle.json` join
all original wire, three full landing images and native physics/position/
quaternion samples. Independent decoding of Initial/Ready/Playing F16 authority
finds only the group field differs A/B and exact A1/A2 record restoration.
The player lands in the corresponding authored sets before input. A2's
current-week fixture changes only measured reset/setup metadata across all
59 tables. `SpawnOverrideSlice` remains held at 32 and independently pending.
All owned processes are stopped; the next bounded review concerns that
separate slice/table-selection path, with no repeat named-group trial.

### 2026-10-27: group naming and slice applicability

The current Go field is `SpawnGroupName`; its historical `SpawnPointName`
case/source IDs and original JSON key remain intact. The rename changes no
wire values or serving behavior. Native source review establishes that
`SpawnOverrideSlice` gates a group override against Current; it does not select
a point table, and a disabled or mismatched override reads per-player group
`+580`. The actual fresh-admission fallback value remains unresolved, so no
blind mismatch trial or independent slice result is claimed. The S01 pair
separately feeds controller `+130/+134`, with local override opportunities.
See `spawn-slice-native-review.md`, `spawn-slice-source-review.json` and the
original-byte artifact receipt. Remote focused rename checks are pending.

### 2026-10-27: bounded F40 Skolas binding follow-up

`f40-skolas-binding-review.json` joins the preserved raw F40:91 controller to
exact actor F2:21 and independently decodes original capture frame 2917.
`f40-skolas-native-receipt.json` hashes the original-byte native binding and
admission readers. Failed category/task lookup also acknowledges generation;
therefore `+978` alone cannot qualify task execution. The concrete State
implementation and a safe reversible contrast remain unresolved. No launch,
mission replay, field-status promotion or replacement of the Tower inconclusive
case is made. The historical assisted capture remains a separate mission result.

### 2026-10-27: spawn-group naming validation closed

Infrastructure validated the exact current Go overlay independently: all 34
renamed Go files match their receipt, the BAP package compiled, and the focused
checkpoint/spawn suite passed 41 test/subtest events. The AST reconciliation
retains 54 changed-ID associations, 300 unchanged IDs and zero unmatched IDs.
See `../infrastructure/spawn-group-naming-check-receipt.json` and
`spawn-group-source-revision-provenance.json`. No serving binary or native
launch was produced. Final patch SHA256 is
`a6d610d3b40e63640eefe544cb1616fc475867ae2f91130de20057d1ca7eedfc`.

### 2026-10-28: Countdown6 presentation accepted

[Root 189](countdown6-accepted-002.json) accepts the fixed Restoration
Phase3→6→3 contrast: with a disclosed positive paused F17 held, Phase6 shows
Mission Complete / Restoration and Mission End / Seconds remaining: 30, then
Phase 3 removes those displays and retains responsive same-owner play. The
complete 407-bit A/A2 F16 records match; only Phase bits 4/5 differ at B. The
ordinary sparse F15 clock progresses separately, with no F17 record during the
measured block. Actual A→B and B→A2 dwell was 203.50448 seconds and 39.29430 seconds,
respectively; this was possible because the timer was paused.

[The result](countdown6-result-002.json) retains all 112 sealed originals, raw
jump samples, six whole-write receipts and independent 185-record native decode.
Full original F16 restores the last pre-setup source frame 382. F17 authority
values restore, while its ordinary update reset bit is 0 versus initial 1. Renderer
corruption and tutorial variation remain; no pixel-perfect HUD, timer-field,
duration, earned completion or reward claim follows. The first zero-write
liveness failure and the derived A result after a result-emitter exception are
preserved separately. The exact canonical enum/Phase rows link this result;
the ten existing runtime rows and Guardian histories are unchanged. Owned row3
RPCS3, server and audio are stopped, original launchers/profile are restored,
and row3/RPCN3 is handed back idle for the next authorized use.

### 2026-10-28: MapBubble restriction applicability accepted

[Root222](lifetime-mapbubble-accepted001.json) accepts only the existing
`ActivityLifetimeState.MapBubble` source row: at living Refinery Current152/map19,
19→21→19 reverses the visible restriction skull while complete F34 remains true
and byte-identical. The [worker result](../infrastructure/lifetime-map-result001.json)
retains complete native F16/F34 decoding, all24 image brackets, exact A2/source
restoration and stopped-runtime closure. The actual wire sequences3014/3076/3141
are distinct from captured prewriter metadata3012/3074/3136. The root closure-trace
addendum binds the final trace and preserves the earlier reviewed prefix.

The original144 unearned level40/Light1 DB was cloned without table changes;
six guarded approach hops were reused and Ghost was not deployed. No death,
assist, enemy/sensor preparation, XP/equipment/history edit or map21 traversal
was used. Other lighting/banner/prompt/tutorial changes are unattributed and
excluded. Infrastructure's separate7950/233 native/server/display are stopped,
the original equipment profile is preserved and the GPU has been handed back.
No runtime alias or nearby lifetime/spawn field was promoted.


### 2026-10-28: joint cinematic terminal contract accepted

[Root229](cinematic203-joint-accepted028.json) accepts the exact HeroReturn203
joint `Phase2/Unknown08true` to `Phase3/Unknown08false` response: identical control
continues the film, then the paired write leads to black/loading and Orbit.
The actual233-bit F6 bodies differ only at bits65/66; ordinary sparse F15 clocks
progress separately, and F16/F17 are not republished between setup and stop.
The qualified receiver resolves its live datum plus entry offset25616. Root
independently checked55 native records,1425 samples and all92 sealed files.

[Root230](cinematic203-lifecycle-enums-accepted028.json) separately accepts the
Playing2, Stopping3 and subsequent Retired4 associations observationally. These
are serving-lifecycle labels, not three independent commands. `Unknown08` keeps
its unresolved name and excluded standalone status; its evidence is only a
companion to the accepted pair. Mode0/flag0 predicts a configured transition,
without method9 execution, drain/audio or exact display-latency proof. No A2
replay, earned completion or reward claim follows. The earlier Guardian003
observations and Guardian006 phase-only inconclusive result remain unchanged.

The [sealed result](cinematic203-result028.json) retains original film/control,
black/loading and Orbit images plus the full video and closure. The initial
display/preflight orchestration failure and its guarded correction are retained.
All owned native/server/display processes are stopped, baseline config/RPCN and
source masters are restored or held, and the GPU is returned. No next distinct
runtime is already ready; [the remaining boundaries](remaining-readiness-after230.json)
stay explicit.

### 2026-10-29: existing203 terminal/loading observations accepted

[Root232](single-film-postgame-accepted028.json) observes full F16 phase8 after
the retired203 film and before original Orbit return. [Root233](world-slice-transition-accepted028.json)
observes complete scene17 transition feedback1→2→3→0 followed by actual film
playback. These reuse the sealed028 context; neither is an isolated input test.
The meanings of individual transition values, Ready and Reset remain unverified.
No runtime alias, sibling, earned completion or universal phase8 claim is added.

### 2026-10-29: genuine checkpoint-reset feedback accepted

[Root246](world-reset-accepted001.json) accepts only `WorldResetState.Phase`
as client checkpoint-reset feedback. Ordinary Lair enemy damage led to Guardian
Down, Restarting From Last Checkpoint and a rebuilt Refinery player. Complete
same-operation feedback2→3→4→0 matches the server acknowledgements; the newly
qualified owner retains the character and moves0.333444m under ordinary input.
The [original bundle](world-reset-observation001.json) preserves complete native
records, video frames, source compatibility, read races and stopped closure.

The separate `MembershipLoadState.Phase` is server control. Numeric per-value
visual meanings, phase1 emission and sibling fields are not promoted. Frozenv5
serving limits, approximate video wall timing, the death-background renderer
artifact and LevelUp banner remain explicit. GoalPhase238, all12 prior runtime
cases and ordinary personal-respawn reset-child absence remain unchanged. No
runtime alias or master builder was added;7950/RPCN1 is released to equipment.

### 2026-10-29: separate reset server-control association accepted

[Root248](membership-load-phase-accepted001.json) reuses the same genuine reset
originals for exact `MembershipLoadState.Phase`. The received tuple reaches
native control byte+1; control4 is an explicit reset-completion prerequisite.
Ordinary load1/2/3/4/0 and the responsive reconstruction qualify this input role
observationally, separately from Root246's client feedback. No isolated phase
effect, per-value display meaning, Ready fallback, sibling or alias is accepted.
GoalPhase238, all12 runtime cases and the original246 limits remain unchanged.
