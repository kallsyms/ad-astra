# Restoration and Warmind initialization review

Current status, October3: all initial/global/encounter records in these serving
paths are generated typed state. Restoration W and Warmind X passed supported
solo combat, rewards and normal Orbit departure after capture removal. See
[Restoration](restoration-mission.md) and [Warmind](warmind-mission.md) for exact
scope and assistance. The four extra globals are first-registration authored
private dependencies, not evidence of a prior visit; see
[authored initialization](../progress_logs/2026-10-02-authored-initialization.md).
Revisits and general fireteam completion remain unproven.

## Dread Patrol private resource scope, October14

Dread Patrol234 preserves every declared network controller of its loaded
private scene, including resourcegroup1. Actual Hull8 has340 controllers
(46group0+294group2); actual Hold96 has149 (43group0+106group1). Omitting either
scene's resident group leaves native initial_pending controllers and prevents
the initialization boundary from committing. The complete19-scene source
roster contains1974 controllers. See the [full source audit](../captures/ps3/analysis/20261014-dread-patrol-source/complete-private-initialization-audit.json)
and [actual Hold boundary](../captures/rpcs3/analysis/20261014-dread-patrol-native5-hold-initialization-boundary/receipt.json).

The extractor's global_placement means placement.map_bubble=-1 inside the
owning object table. It does not establish that every scene loads that table.
The generic private-global union would add19 other-scene controllers to Hull
and10 to Hold, absent from their complete native registries. Dread therefore
uses PrimaryHostsPrivateAreas with its full scene roster and does not enable
PrimaryHostsPrivateGlobals. Its regression requires exact complete-source
scene coverage and the two independent native registries. This qualification
does not change the earlier captured Restoration/Warmind resident globals.

Constructor initialization and actual mission activation remain separate.
Normal native first-beacon interaction and sustained Scout monitoring have
passed; the remaining Dread mechanics and completion are still pending.

## Historical September17–18 initializer comparison

The comparison below records the former opt-in migration experiment. Its
capture-baseline instructions and flags describe that experiment, not current
serving configuration. Static review began September17,2026.
Both candidates have a complete package
roster for their selected private scene, but reset/default initialization is
not a reconstructed encounter state. Evidence uses hardware June16 frames3640
and58400 and the current embedded scenario catalogs.

September18 live comparison: Restoration Q completed with captured
initialization; fresh R completed with all33 local sensors generated in
`members` mode. R cleared all96 scene initialization queues, spawned the nine
ambient actors, and passed actual combat, Riksis/support activation, mission
completion, rewards and Continue to Orbit. Both runs earned565combat+1800mission
+500owned-quest XP. R's13kills/4precision/0deaths and reward identities are in
`progress_logs/restoration-20260917-evidence/live-r-members-completion.json`.
This validates those local defaults and annotations for the first-entry solo
encounter scope. The67 retained records and later encounter effects remain
capture-backed; revisits and fireteams are not established by this trial.

| Scene | Package | Native initial | Candidate scope |
| --- | ---: | ---: | --- |
| Restoration Dock, state d3ee6535 |96 =33 local+63 global|100|96 defaults plus explicitly retained resident globals|
| Warmind Terrestrial, state bec55037 |120 =53 local+67 global|124|replace53 locals, preserve71 others|

Both native snapshots contain every selected package sensor and the same four
extra resident globals:51f665ba:33:30,6071a5f0:17:17,bdf3e29c:17:26 and
bdf3e29c:17:30. Each has a global definition elsewhere in the same scenario.
The catalogs have no conflicting schema/name definitions for global keys
across their22 scenes. This supports scoped residency, not initializing every
neighboring scene's local placements.

## State that constructor resets remove

Restoration north2 squad7556a7bb:1:5 initially has906 bits in frame3640.
Authoritative schema8080071e field0 references AI objective7556a7bb:3:0.
The entry activation at3670 is only35 bits: fields0..11 are absent; fields12/13
become decoded8/8. It cannot restore the missing AI-objective reference after
a constructor reset. South1 receives the same short activation. A next typed
annotation needs the named squad/objective binding and validated squad
arguments/activation state; the enabled entry trigger alone is insufficient.

Warmind guards01 squad85639451:1:20 initially references AI objective
85639451:3:2 in the same field0. Initial squad records are890–922 bits.
The terminal85639451:4:47 starts with generation1, enabled=true and two dynamic
argument records (703 bits including sensed data). The Fallen tap4:48 has651
bits, and basement door4:0 has580. Both constructor and triggers modes reset
all these local records. Neither mode supplies an object annotation. Authored
names do not recover those arguments, transforms or lifecycle generations.

## Bounds of a live A/B

Keep captured initialization as the playable baseline. Use a fresh mission
launch for each Warmind mode; its transition guard prevents repetition within
that session, but it is not a persisted first-visit/lifetime guarantee across
reconnects. The helper rejects missing package locals and preserves every
nonlocal payload, order and42-bit header. It does not generate the entire scene.

Record separate outcomes: initialization queue clears; the named trigger
incident arrives; the mission emits its encounter activation; squads report
active state; actors actually spawn; and the terminal interaction succeeds.
Constructor mode may establish only roster/schema initialization. Triggers
mode adds exactly pt_fallen_guards_spawn01/02. If it produces incidents but no
enemies, inspect the missing squad references/arguments before blaming roster
coverage. This is not an all-zero-wire experiment: reset invokes the client's
schema constructor, whose defaults include biased enums and null references.

The earlier standalone Restoration helper is not wired into admission: it
emits an ownership-free stream and retains only the four extra globals. It is
not suitable for this comparison, because resetting the other63 scene globals
would also reset ongoing objectives/sequences/timers. The newer scoped Dock
experiment below preserves those records and frame3640's inline ownership map.
A retained record must come from the same owned mission instance and lifetime.

The package catalogs establish keys, names, global placement and schema pairs.
Scene/object-list metadata is retained in JSON, but the runtime sensor struct
has no placement identity or lifetime token. The current candidates therefore
remain first-entry probes; they do not prove correct revisit restoration.

## Authored trigger geometry

Names can also be joined to geometric volumes without inventing coordinates.
Restoration's `pt_final_fallback` references family58 index36, whose
`tv_final_fallback` geometry is in config80cd0066. Warmind guard triggers52/53
reference volumes134/135 in config80cb89b6. These80800937 components contain
named8080082a records with bounds, polygon vertices and authored transforms.
`tools/package_trigger_volumes.py` exports this verified layout from selected
configurations. It does not choose a safe player landing or evaluate trigger
conditions. Preserve scenario placement scope when resolving the keys.

Seven native volumes are retained in
`progress_logs/mission-markers-20260917-evidence/restoration-dock-trigger.json`
and `progress_logs/mission-markers-20260917-evidence/warmind-trigger-volumes.json`.
This helps distinguish a missed trigger from missing authority: live
Restoration P's stairwell pose was inside the volume, and its actual entry
incident had already advanced the mission before the driver saw enemies.

## Capture-derived annotation candidates

The complete decoded squad fields from Dock3640 and Terrestrial58400 are in
`progress_logs/mission-initialization-20260917-evidence/annotation-candidates.json`.
Repeated common fields are factored out. These are candidate annotations, not
proved minimal constructor overrides. Squad field6 at authority+0x48 feeds
a candidate-scoring PRNG seed (see the static finding below); copying its
captured integer is not a mission policy.

Dock bindings:

| Squad registry/indices | Named AI objective | Initial exceptions |
| --- | --- | --- |
| b41e2f1d /2,4,6,8,10,12,14,16,18,19 |obj_hangar_m0_5_fallen (:3:1)|field3=[0],field5/6=0,field12/13=-1/-1|
|7556a7bb /1,2,3|obj_hangar_amb_fallen (:3:0)|same inactive values|
|7556a7bb /4,7|obj_hangar_amb_fallen|field3=[0,0], otherwise inactive|
|7556a7bb /5 north2|obj_hangar_amb_fallen|field3=[3,2],field5=1,field6=0x4f9b1,field12/13=5/3|
|7556a7bb /6 south1|obj_hangar_amb_fallen|field3=[2,2],field5=1,field6=0x5f86e,field12/13=7/5|

All squads have field10=1. Native schema808004fa for the ambient AI objective
has field0's24 signed-byte values set to1 in slots0..9 and0 in10..23, plus
field1=1. The Archon AI objective has all24 zero and field1=0. These values
must be distinguished from merely preserving the objective reference.

Warmind pipe-room squads11..18 target obj_fallen_dome_c_m2_piperoom (:3:1);
guards/waves20..44 target obj_fallen_dome_c_m2_guards (:3:2). Pipe-room11/12
are already active in the initial snapshot: field3=[2]/[1],field5=1,field6=
0xaf355/0xbf212,field12/13=4/0 and5/1. Thus the53-local reset also removes an
initial encounter before either guard trigger. Both Warmind AI objectives have
all24 signed-byte values0 and field1=0. Wave routing fields12/13 vary by group
and are recorded individually in the artifact.

Warmind terminal47's first dynamic argument80802140 is decoded enum1,
reference85639451:33:54, integer0 and false. The target is the package-global
`obj_placement_m2_o3a._object_filter`, which the local-only experiment preserves.
Its second argument8080279a is0,0,1.0,0,0,0.0,0,0,0.0. A typed object annotation
must preserve this named binding/argument structure rather than only its enable
bit. `ObjectInitialState` now supports a source reference and up to three typed
dynamic arguments: filter-reference schema80802140, nine-field schema8080279a,
and the array's numeric schema808014e4. Tests match native authority for the
Warmind terminal, its pipe-room door update, and Restoration network closure.
The terminal test explicitly discards the captured sensed suffix. Field names
remain numeric where their meaning is unresolved. These encoders are now
enabled by Warmind's opt-in `objects` mode, layered on `members`. That candidate
restores the terminal/filter, door and array authority without sensed suffixes.
Fresh a7950x testing verified private admission, actual combat through every
lower encounter and upper guard, real terminal deployment, all three defense
waves and actual array destruction. Results, owned quest advancement and reward
delivery after Continue also passed; see
`progress_logs/2026-09-18-warmind-objects-comparison.md`. Later wave activations
already supply positive member vectors. Remaining initial-only AI list routing
differences are bounded in
`progress_logs/2026-09-18-warmind-initial-squad-dependencies.md`; no additional
mandatory spawn annotation has been established by that audit.

`SensorInitialState` now supports typed squad AI-objective references and
schema808004fa's fixed24 signed-byte vector plus its31-bit second field. The
squad encoder preserves the mandatory biased enums at fields15/16 while
leaving optional activation/member state at constructor values. Tests compare
native Warmind squad references and both AI-objective authoritative prefixes;
no recorded sensed state is copied. These are building blocks for named
annotations, not a complete enemy initialization policy.

Restoration uses the validated typed `members` initialization policy on Dock
admission. Earlier constructor/trigger/binding subsets were diagnostic trials;
their command-line selector has been removed.
Unlike the earlier standalone96-record helper, this replaces only33 local
records and preserves the exact live-rebased ownership header, record order
and67 other records. The bindings mode initializes all17 squad references,
both AI-objective vectors, and the entry trigger. Native tests compare every
reference and both complete authoritative AI prefixes, including the ambient
nonzero vector. It still omits the squad-member and activation arguments noted
above. Only the full `members` policy has
the successful live comparison above; the smaller modes were not isolated.

The additional `members` mode supplies north2's desired counts `[3,2]` and
south1's `[2,2]`, each with field5=1, on top of `bindings`. Static consumers
compare those counts against existing population before allocating actors;
field5 changes reset local squad state. The native wire comparison validates
both annotations, while the scoped replacement test verifies that only these
two records differ from `bindings`. This is still an experiment: field6's
candidate-scoring seed and the remaining lifecycle state retain constructor
defaults. The four relevant defaults are now verified below; their later
routing and lifetime policy is not generally recovered. Fresh R nevertheless
proves these zero seed/routing defaults support the implemented encounter
through rewards when combined with the selected later authority updates.

The static audit also corrected the schema tools' inline descriptor location
labels, which had pointed at the next field. Field10 is at authoritative
offset0x60 and participates in objective-reference refresh/acknowledgement;
it is not established as a spawn-enable flag. Wire field traversal was already
correct. See `../progress_logs/2026-09-17-squad-initialization-static.md` for
the instruction anchors and the separate field11 consumer.


## Squad field6 is a candidate-scoring seed

The authority getter20e684 loads field6 at20e710. Caller246540 passes a
stack-local copy into candidate scoring. Authored configuration selector1
chooses2489e8, which advances the LCG `1664525*seed+1013904223` and derives
a float score from the upper16bits; the caller chooses the lowest score.
Selector0's spatial scorer ignores this seed. The seed is not used as an
activation ID or boolean spawn gate in this path, and zero is accepted by
the LCG without special handling. Both Dock north2 and south1 authored
definitions select this PRNG scorer. The constructor gives fields5,6,12,13
logical value0: it zeroes the124-byte authority buffer, then its explicit
default program writes null references and hash sentinels in other ranges.
This does not add a nonzero seed requirement to the initializer experiment.
The zero seed changes candidate scores from the captured seeds; it is not
proof of retail-identical placements or sufficient spawn policy. Fields12/13
constructor0 also differs from captured inactive -1/-1 and active routing.

North2 config80cd0077 and south1 config80cd0078 reference definitions80cd006f
and80cd0070 at squad component+44; both definitions have byte+11=1. Their
authored array count2 is not evidence for desired population counts3/2 or2/2.
Exact constructor operations, source hashes, and field offsets are in
[`squad-constructor-defaults.json`](../progress_logs/mission-initialization-20260917-evidence/squad-constructor-defaults.json).
Consumer anchors and ELF provenance are in
[`squad-field6-consumer.json`](../progress_logs/mission-initialization-20260917-evidence/squad-field6-consumer.json)
and the squad initialization static progress log.

## Warmind initial state versus later encounter effects

The later native authority deltas do not repair a reset squad's complete state.
A bounded scan of primary connection13 after58400 and before60300 finds37
squad updates and no update to either local AI objective. None of those37
contains squad field0. All27 squad references therefore come from initial58400
unless supplied by a named binding annotation.

| Squads | Later selected effects | Initial-only state relevant to comparison |
| --- | --- | --- |
| Pipe11/12 | None; native58490 only changes routing to2/2 and is currently unselected | Counts[2]/[1], Field5=1, reference:3:1; routing4/0 and5/1 |
| Guard20 |58883 restores counts[1,2], Field5=1, seed, routing2/0 | Reference:3:2 |
| Guards22/24/26/28 |58887/58890/58901 restore Field5=1, seed, routing3/2 | Reference:3:2 and field3 one-slot[0]; effects omit field3 |
| Wave1 30/31/32 |59206/59212/59228 restore counts[4,0]/[2,0]/[3,0,1] and seed | Reference:3:2 and routing8/6,9/4,10/5 |
| Wave2 33/35 |59594 restores33 counts, seed, routing13/9;59621 restores35 counts and seed | References;35 retains initial routing11/11 |
| Wave2 37/38/39 |58883 sets routing4/-1;59648/59677/59700 restore counts[2], seed, routing5/3 | References |
| Wave3 40/42 |60277/60294 restore counts[0,3], seed, routing18/15 and19/16 | References |

Authored member definitions can supply part of the population semantics:
`sq_fallen_wave01c` (group32) resolves through placed configuration80cb8a4d
to squad definition80cb8a02. Its three member rows reference80cd0142,
80cd02c5 and80cd059b respectively. The observed demand[3,0,1] therefore requests
three known Dregs and one actor whose type remains unlabelled. The package
member rows identify candidates, not desired counts; those counts still come
from the capture. See
`progress_logs/2026-09-18-warmind-wave01c-authored-members.md` for extraction
provenance and the distinction between candidate arrays and population demand.

Zero desired counts with a nonempty vector are distinct from the constructor's
empty vector. The four guard deltas deliberately preserve this distinction;
its exact effect on spawning is not established. Do not interpret omitted
field3 as permission to invent a nonzero count.

The Warmind typed initialization policy includes the
existing two enabled triggers, all 27 named squad references, and both
AI-objective vectors (24 zeros, Field1=0). `members` adds only pipe11[2]/12[1]
and Field5=1. Neither mode supplies later guard vector arities or wave routing.
Native zero-vector arities differ where later effects omit field3, especially
guards22/24/26/28. The generated `objects` trial nevertheless spawned and cleared
all upper guards without restoring those vectors, so the differences are not
established missing requirements. The native values remain capture-derived
annotations until an authored source is recovered; package names alone do not
supply them. The validated `objects` policy is now the ordinary generated
first-entry path; selectable diagnostic subsets and capture replay are removed.

The generated `objects` trial passed the first endpoint:11/12 became active,
three visible Dregs were killed, and door0 opened. Bindings-only lacks their
demand, and no later selected effect creates it. The working trial retains
constructor routing0/0 rather than native4/0 and5/1. Initial-only wave routing
is another measured difference, not a proven prerequisite; observe each later
encounter rather than treating every difference as mandatory.

Object0's door state, terminal47's dynamic bindings, and array48's arguments
now have separate typed annotations in `objects`. Live door traversal,
terminal interaction, array destruction and completion each passed. Native
58536 activates pipe13/15 and58597 activates16. These are now selected by the
scoped [pipe-room encounter policy](warmind-pipe-encounters.md), using named
monitor49 and observed squad clears; they remain separate from initializer
member annotations.

Decoded changes and initial mapping:
[`warmind-initial-versus-effects.json`](../progress_logs/mission-initialization-20260917-evidence/warmind-initial-versus-effects.json).

## Generated mission delivery and replacement

Story command authority commits once; an activity-owned frozen delivery plan
now tracks complete role-batch local write receipts separately. Failed or
canceled writes no longer mark the effect delivered. Same-admission retries
preserve application stages while allocating fresh transport encryption nonces.
Validated primary/auxiliary replacement resets affected state to its preceding
published baseline before replay; incomplete local preload cannot receipt that
reset. See `progress_logs/2026-09-29-frozen-story-delivery.md` and the compact
`captures/ps3/analysis/peer-parity-20260929/frozen-story-delivery-proof.json`.

Guardian effects now use the same retained delivery plan, including a separately
receipted ship-load continuation. Ordinary admitted traffic resumes pending
one-shot incidents after replacement. Initial publication, C11 refresh, C15
scene initialization and Guardian full-state requests retain typed demand while
effect stages are pending, then build snapshots from final state after delivery.
Mixed scene/Guardian obligations survive failed writes and replacement; new
admissions still require their own Current before being marked committed.
See `progress_logs/2026-09-29-guardian-delivery-refresh.md` and
`captures/ps3/analysis/peer-parity-20260929/guardian-delivery-refresh-proof.json`.

This does not establish all-peer delivery: strike guest fanout remains best
effort with its existing independent snapshot policy. Historical results
payload/header comparisons passed three cases despite different complete packet
grouping/contexts. Exact captured counters and dispatch boundaries are not
acceptance requirements; owned state, ordering, delivery and the native outcomes
above are the relevant checks. Full retail mission coverage remains unclaimed.
