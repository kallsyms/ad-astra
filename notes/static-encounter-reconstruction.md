# Reconstructing encounters from installed content

Use this workflow before driving another strike or raid. The target is the
registered PS3 1.24 content, not an arbitrary package revision or a later game's
walkthrough. Packages describe scene resources and substantial client behavior;
they do not necessarily contain the original server script. Keep extracted
facts, recovered native semantics, reconstructed server policy and native
acceptance as distinct evidence.

This is a growing catalogue, not a complete list of resource families,
components or pattern instructions. The October 7 follow-up surveyed 2,596
available Crota extracts: 109 distinct most-derived component classes and 15
visible action/predicate schemas in just 11 extracted pattern tags. Other
patterns are still unextracted, and unknown containers can conceal additional
instructions. See the reproducible package evidence in
`captures/ps3/analysis/20261007-encounter-families/package-survey.json`.

## Sources and extraction

1. Read a version-appropriate walkthrough and write down observable requirements:
   start conditions, reversals, mandatory kills, gates, failure/retry, optional
   rewards and completion. Compare sources when a timer or difficulty rule
   disagrees. Guides do not establish wire fields or damage-category numbers.
2. Resolve the Director activity and registered scenario using the installed
   manifest. Use `tools/prepare_manifest_package_view.py` and the existing
   `tag_meta` extraction workflow. Validate compressed blocks as described in
   `tools/README.md`; do not mix later unregistered package revisions.
3. Extract the scenario's scene entries, object tables, indirect placements and
   configuration tags with `tools/package_sensor_catalog.py`. Supply
   `--encounter-output` to additionally generate the joined research graph.
   The ordinary runtime catalog remains a compact roster, separate from this
   larger analysis artifact.
4. Follow graph `unresolved` references through verified extraction. Re-run with
   additional `--root` tags to inspect entity components or pattern definitions.
   Explicit decoded edges are traversed to the requested depth. A raw aligned
   word matching a known tag is only a `tag_reference_candidates` entry and is
   never silently followed or treated as an activation rule.
5. Join controller source references to geometric volume keys and AI policy
   references to firing-area sets. Inspect referenced native entity definitions,
   including their placement overrides. A base entity alone does not establish
   the behavior of a placed instance. The exporter now preserves per-component
   argument chains and checks initializer inheritance with `--native-types`.
   See [native semantics](encounter-native-semantics.md) for the recovered
   precedence rules and the remaining unnamed argument fields.

Example, using ignored local or remote extracts:

```sh
python3 tools/package_sensor_catalog.py --tags "$TAG_DIR" \
  --scenario 8108e004 --output "$RUN_DIR/catalog.json" \
  --encounter-output "$RUN_DIR/encounter.json"
python3 tools/package_encounter_graph.py --tags "$TAG_DIR" \
  --catalog "$RUN_DIR/catalog.json" --root 8108e530 --root 810963c1 \
  --depth 3 --output "$RUN_DIR/encounter.json"
```

Retain source hashes and exact definition offsets. Scope identities by scenario,
state, object and placement. The same registry key can occur in several object
tables; a global `registry -> one object` map loses valid distinctions. Scenario
state hashes, Director selectors and runtime connection hashes are also distinct.
Missing semantics stay unresolved; do not derive policy from a suggestive name.

For combatant identity, inspect squad candidate overrides as well as the base
entity/AI definition. Ir Yût's base AI shares `major_wizard_a` with ordinary
Wizards, but her `808012d9` squad definition assigns
`r1_s2_raid_moon0_major0` in the candidate and embedded `80801333` records.
Her actual terminal kill reports the latter hash in combat identity+04.
The fixed actor additionally binds the squad's named member `cell_1`; that name
is common to many squads. The joined package/kill evidence is in
`captures/ps3/analysis/20261007-encounter-workflow/ir-yut-combatant-identity.json`.
Use such names within the authored encounter and admitted reporter context.
They are not runtime identities and do not carry authority generations.

## Resource families and their relationships

| Family | Role | Important relationship or boundary |
| --- | --- | --- |
| 1 | Squad | Desired population, native member observations, AI objective attachment; candidate arrays are alternatives, not population counts. |
| 2 | Actor | Individual combatant state; a squad controller and its actor are distinct resources. |
| 3 | AI objective | Policy selector table and indexed rows reference firing-area sets. Authority values are reset revisions, not enabled bits. |
| 4 | Object | Enables a placed entity and supplies typed dynamic arguments; can instantiate a native hazard, not just visible scenery. |
| 5 | Sequence | Marker/start tick/source and arguments; marker255 stops playback. Incoming/completion sequences do not themselves establish mission completion. |
| 6 | Cinematic | Separate authored cinematic playback/admission; not interchangeable with a sequence or actor command. |
| 12 | Player | Admission/readiness/owned player state. Do not use an AI-actor predicate for a player reference. |
| 15/16 | Scoreboard/lifetime | World statistics/clock and active phase/map state. Advancing an objective alone does not load another map. |
| 17 | Timer | Common admission timer and encounter timers have different owners. Never exclude or reset all family17 records together. |
| 24 | Holder | Attaches its authored entity to selected targets; filter reference takes precedence over direct collection. |
| 28 | Occupancy monitor | Filtered AnyMatched, AllMatched and count; AllMatched can be true for an empty participant set. |
| 29 | Player trigger | Discrete incident2665, including player and sensor identity; typically references family 58 geometry. |
| 30 | Trigger group | In recovered volume consumer, operation1 creates and0 removes the volume entity; -1 leaves it unchanged. |
| 32 | Player objective | HUD/waypoint/objective publication, separate from physical gates. |
| 33 | Object filter | Ordered include/remove predicates. Removal is subtraction from the current set, not set complement. |
| 34 | Hard wipe | Published countdown/state; eligibility and group-death policy are separate. |
| 37 | Passenger | Transport passenger lifecycle; separate from spawning the transport actor. |
| 40 | Performance | Authored task/state/generation plus sparse argument pairs; not a sensed completion callback. Its component can bind a squad resource. |
| 41/42 | Firing area/set | AI routing geometry; not necessarily safe player floor. |
| 43–45 | Squad group/activity point/point set | Authored placement/navigation resources. |
| 55/56/58/60/61 | Bubble reference/path/volume/phase/slot reference | Named resources may have no wire schemas; do not emit every named slot as a sensor. |
| 59 | Meaning unresolved | Named slots include `crystal`, `barriers`, objective containers and bridge assemblies. Their presence does not prove a wire controller or a scripting interface. |

Families5/6/37/40 were already documented or implemented elsewhere; their
previous absence here was a catalogue omission, not a new protocol discovery.
See `notes/package-sensor-state.md` and `v2/internal/bap/sensor_commands.go`.
The current Crota catalog has family 59 names but no accepted sensor bindings
for them. Preserve their scoped names as research leads.

Controller metadata joins `scenario_client` -> scene entry `808008f0` -> resource
lists -> object table `8080076e` -> placements -> component definitions `80800861`.
Static entity/transform tables `808009a2` are a separate branch, not parent sensor
objects. Current decoded component relationships include:

- 8080092e object spawner: placed entity candidates at descriptor +0x44.
- 808007bc squad: definition `808012d9` at descriptor +0x44; member categories and
  alternatives are decoded by the existing public-world exporter.
- 80800560 AI objective: selector hashes +0x44, policy rows `8080050b` at +0x4c;
  row +0x0c selects the hash, row +0x10 contains `8080057d` area references. Selector
  index and policy row index are not interchangeable.
- 808006d5 monitor: source resource at descriptor +0x44.
- 808007e8 trigger: counted `808004b1` sources at descriptor +0x44.
- 80800510 holder: attached entity at descriptor +0x44.
- 808003c0 performance: bound resource reference at descriptor +0x44. For example,
  config `8108e095`'s `p_thrall_triggered_spawn[0]` binds `f72adf7f:1:34`.
  This is separate from its on-wire task/state hashes and argument pairs;
  recovering the reference does not recover the performance graph's nodes.
- 80802b8f pattern binding: unknown identifiers at most-derived root +0x30/+34,
  and a signed relative pointer at +0x38 to a typed binding. For `808026da`, the
  pattern reference is binding +0x04; binding +0x00 remains unknown. Relic `8109635c`
  reaches `810963c1`, which switches the two native countdown rates. The identifier
  roles and the event that causes this invocation remain unresolved.
- 80800937 volume config: geometry/transform extraction is shared with
  `package_trigger_volumes.py`.

Offsets above describe package records, not on-wire bit offsets. Component
descriptor roots can differ from a config's most-derived native root.

## Native pattern primitives already recovered

Pattern `80800576` contains named action records `808007d2` with signed relative
pointers to typed payloads. Supported extraction retains unknown action classes
and their offsets rather than discarding the surrounding tree.

| Schema | Recovered meaning |
| --- | --- |
| 80802a17 | Conditional: all/any predicates, per-predicate inversion, distinct true/false child lists. |
| 8080209e | Player predicate; empty definition hash selects the ordinary player case. |
| 8080233a | Attached-effect identifier predicate, separate from player tag-list membership. |
| 80802afd | Build a selected-entity target context, then execute child actions; separate player and iterator-category 1 inclusion flags. |
| 808023fc | Entity lookup followed by up to three property comparisons;811c9dc5 skips a property. Property names remain unresolved. |
| 80802388 | Entity attachment action; retain unresolved control field before entity reference. |
| 80802906 | Identifier-addressed action; poison exit uses it for cleanup, but do not globally name every use as removal. |
| 8080287b | Identifier-addressed timer command with separate duration/rate presence flags. |
| 80802495 | Entity removal action. |
| 80802c02 | Countdown component: identifier +0x30, duration +0x34, byte rate +0x38, expiry pattern +0x40. Rate 0 pauses; rate 5 is multiplier 1. |

### Containers and expressions

The October8 native registration/consumer pass establishes these operations.
Partially understood payloads retain `unresolved: true`. Offsets are relative
to the typed action payload:

| Schema | Decoded child-list fields | Still unresolved |
| --- | --- | --- |
| 80802157 | Spatial target query; child list+0c; sphere808028b1 radius and center | Query-category/filter meaning. |
| 8080286a | Rebind targets/context before child list+08; source0=context actor08,1=input targets,2=context actor0c | Some context propagation details. |
| 808024cf | Quota partition: +14 selected,+20 remaining,+2c insufficient; fraction/min/max | Optional ranking and alternate registered handler. |

This exposes 19 action nodes inside Darkness pattern `8108e111` instead of losing
everything below its outer `80802157`. Its two effect entities `8108e114`/8108e115
and four identifier-addressed actions now appear in the graph. Keep
the three `808024cf` child lists separate: concatenating them would invent an
execution order. Layouts were checked against installed Darkness, bridge and
lantern patterns; unresolved query/ranking details remain visible to consumers.

`8080292c` compares two contextual VM expressions;8080247d assigns a named
variable. `package_expression_vm.py` now translates every nonempty program in
the current Crota/Lair extracts, including Darkness's clamped updates. Native
00c0be88 binds named inputs by target/context before00266470 evaluates float4
bytecode. Diagnostic strings provide independent checks and are never executed.
80802761 is another small identifier-bearing action: relic `8109640f` carries
8b87fa8a, also present in binding `8109635c`. That correspondence is a lead;
this pass did not prove the identifier's event meaning.

Consumer evidence is in `notes/crotas-end.md` and the compact records under
`captures/rpcs3/analysis/20261006-crotas-end/`. Conditional consumer `005dd100`,
predicate evaluators `00c0d92c`/00c0d82c and attached-effect interface `00291dc0`
are useful entry points. The PS3 executable uses OPD function descriptors;
resolve the code target before decompiling. Imported no-return metadata on GCC
register-save helpers can truncate decompilation: inspect instructions and use
read-only analysis normalization rather than accepting the truncated result.

The action dispatcher `00285e78` looks up the typed payload in the registry at
01aa4838 (44-byte records) and calls the action object's vtable +0x04. Registry
flags also select an alternate target-handling path, so payload shape alone
does not establish execution semantics. Prefer resolving that registry's
class-to-handler link before assigning meanings to a new action. The embedded
native GUID index now resolves package schemas to runtime class registrations;
searching code for a schema literal is insufficient. Read-only Ghidra inspection
used the analyzed `c0961b92…` ELF; record its
full hash rather than substituting the hardware `e7f100…` hash. Details and
limits are in the accompanying research log.

The recovered inheritance, placement, event scheduling, performance dispatch and
damage/death chains are described in [native semantics](encounter-native-semantics.md).
That note includes an encounter-by-encounter reconstruction plan for Crota and
Devil's Lair, separating native mechanisms from guide-derived server policy.
A catalogue of family numbers cannot establish graph completeness.

Examples to reuse:

- Bridge poison is a native contact tree: player without poison, then a sword
  predicate with an empty true branch and poison attachment on false. Exit
  removes poison. Enable the volume; do not create a duplicate server timer.
- Darkness stack/light rules live in native patterns. Removing the holder can
  remove the very logic needed to clear stacks; enable authored protection
  lights and preserve the responsible effect instead.
- Relic timers30/45 start paused/running respectively; the recovered pattern
  switches rates without resetting durations. Their event binding remains
  unresolved, so these numbers are not established server respawn delays.
- Device `8080279a` has three revision/immediate-revision/target channels. Sensed
  values echo targets, not necessarily current interpolated geometry.
- Crota immunity `8108e5b5` selects a cohort before its property test and entity
  attachment. Flattening the action tree into an attachment to the original
  caller loses this behavior. Native `005dd204`/005de10c and compact evidence in
  `captures/ps3/analysis/20261007-encounter-workflow/crota-immunity-consumers.json`
  establish that structure, not the trigger event or vulnerability duration.

## Static coordinates for targeted validation

Destination placement tables can supply repeated object anchors even when
those objects have no mission sensor. Use `tag_meta --same-reference` on a
known `808009a2` table, restrict results to the registered destination package,
then extract those tables. This is discovery of possible tables, not proof
that every table belongs to the active map state.

```sh
python3 tools/package_map_approaches.py --tags "$DESTINATION_TAG_DIR" \
  --template 810b001e --distance 2 --lift 0.5 \
  --output "$RUN_DIR/lantern-approaches.json"
```

This recovers all16 Abyss lantern anchors in table `810b000a` without walking the
maze. The durable result is
`captures/ps3/analysis/20261007-encounter-workflow/lantern-approaches-20261007.json`.
Four nearby candidates per object face back toward it. They are explicitly
unverified: object origin is not player feet, volume bounds are not collision
floor, and a placement does not establish an active loaded scene. The current
tool does not decode a walkable collision/navmesh surface.

For a named controller, use the scoped graph instead of guessing which nearby
volume belongs to it:

```sh
python3 tools/package_map_approaches.py --graph "$RUN_DIR/encounter-graph.json" \
  --sensor d60047f1:29:28 --output "$RUN_DIR/hall-entry-approaches.json"
```

Object controllers produce offset XYZ candidates. Monitors/triggers resolve
their decoded source resource to geometry and produce XY approaches outside
the bounding envelope, retaining the authored vertical interval. Supply Z from
independent floor evidence or a nearby verified landing; a trigger's bottom can
extend far below the floor. Nonidentity transforms and missing geometry are
reported without fabricated landing coordinates. Headings are radians, with
zero toward+X and pi/2 toward+Y. Keep map slot/state and phase scope from the
graph; do not confuse package map slot4 with native connection index32.

Use the existing ownership/physics-guarded relocation helper to investigate
a candidate in the correct scene, inspect the resulting settled position, then
use short ordinary movement across the contact boundary. A stationary teleport
does not necessarily refresh native cached volume contacts. Preserve accepted
poses as reusable routes and rejected candidates as survey evidence; never
retry a write blindly after a post-write failure. This replaces long visual
navigation with local checks; it does not justify skipping game-state gates,
writing enemy health, or claiming an encounter completed by teleportation.

The first map-derived approach now has a guarded native trial in
`captures/rpcs3/analysis/20261007-encounter-workflow/lantern-coordinate-trial.json`.
An initial half-metre lift settled about25cm lower and failed the existing
post-write tolerance. Inspection supplied a measured floor pose; that pose
passed twice, and ordinary movement produced native lamp illumination state1.
The reusable route is `tools/input_examples/routes/crotas_end_static_first_lantern.json`.
This trial does not establish Darkness decrement or explosion survival. Preserve
both rejected candidate and measured pose; do not widen guards merely to make a
candidate pass. The remaining15 lamps are located, not floor-validated.

## Validation before launching the emulator

Build the complete encounter state machine against typed named bindings. Reuse
native patterns whenever possible. Keep server deadlines separate from native
simulation timers and device travel. Every mandatory progression gate needs a
source observation, a durable transition, output delivery/retry and a recovery
path. Optional chest expiry must never block mandatory progression.

Check the following against independent package/capture evidence:

- Every applicable sensor receives initialization after the owned supplement;
  compute the expected set independently of the generator's exclusion rules.
- Actual decoded input -> ownership checks -> script -> scheduler -> projector
  -> wire publication works with the activity's real service topology.
- Duplicate/stale/sparse input, reordered observations, early/late timers,
  partial writes, scene unload, wipe and transport replacement preserve meaning.
- Defeated persistent squads have cleared spawn demand; a reconnect cannot
  recreate them. Replenishing squads require a fresh population witness.
- Party predicates count the intended living/admitted players; an empty mask
  or one player's death cannot silently complete/reset an encounter.
- Required outputs remain deliverable after reload; scene transitions request
  actual loading where needed, not merely lifetime/HUD changes.

Then spot-test unfamiliar native primitives with positive and negative controls,
followed by encounter progression/recovery acceptance. Equivalent instances can
share a mechanism proof when their definitions and overrides match. Collision,
spawn safety, timing-sensitive contacts and unresolved damage gates still need
targeted native checks. Test expectations copied from the implementation do
not independently establish retail behavior.

## Applying the workflow to the unfinished Crota phases

The extracted controller/AI-policy subset is preserved in
`captures/ps3/analysis/20261007-encounter-workflow/crota-remaining-bindings.json`.
It is a research artifact, not a runtime payload. Normal and hard raid share
these authored scene resources; difficulty policy still needs explicit handling.
The installed scenario's phase order is bridge, hall, council, finale, all in
map slot4 (native connection32).

| Phase | Grounded bindings | Required control/recovery work |
| --- | --- | --- |
| Bridge `94b164df` | Near/far AI objectives7/6; Swordbearer8; Gatekeeper9–11; far-side Ogres51/53; crossing monitor85 and near-side monitor88. | Repeat sword cycles without losing the population witness; living-party crossing predicate; far defense and both Ogre defeats; phase-specific reload after completion. AllMatched alone is unsafe for an empty filter. |
| Halld60047f1 | Walls0/1, optional chest door2 and chest3; left/right AI4/5; turrets6/7; start/end/door triggers28/29/30. | Shrieker deaths control the two barriers. Optional chest expiry cannot block the hole-room checkpoint. Establish device channels from the placed templates before publication. |
| Council `51d22aa9` | Left/right Wizards19/27; Ir Yût36(actor37); Shriekers53/55; invulnerability holder57; start/side triggers58/59/60. | Side Wizard→Shrieker gates, both barriers, native song/performance invocation, boss death cancels failure, post-boss cleanup and retry. Spawning the boss alone does not establish a running Deathsong. |
| Finalecbf226c5 | Glyph0, Chalice1, actual Crota9(actor10), Swordbearer11, Ogres27/29, Presence holder39; timers47–54 and start monitor55. | Crystal/summon sequencing, native shield/sword vulnerability, recovery immunity, movement, Ogre/sword cycles, Oversoul, difficulty, rewards and retry. The scenario's separate dark_lens.sq_crota is not the actual combat boss controller. |

These requirements are reconciled against the original2015
[DestinyTracker guide](https://destinytracker.com/guides/13/crotas-end-guide) and
[Bungie community guide](https://www.bungie.net/en/Forums/Post/91730331), not the
later Destiny2 encounter. They are implementation requirements, not completed
features. Do not turn every guide duration into a server timer: native actions
already own some effects and animation intervals. In particular, the relic's
30/45-second native countdowns do not establish a Swordbearer respawn interval.
Do not copy speculative health percentages from a scripting example into Crota.

Entrance/Abyss and opening Bridge mechanics have native evidence. Candidate
replacement sword cycles, far-side defense/Ogre completion and Hall progression
now have server policy and focused behavioral tests; their native acceptance is
pending. Council population, side gates and bounded cleanup also have candidate
policy; a named AI input for Deathsong is recovered, while its lethal effect and
physical barrier acceptance still require verification.
Finale activation and checkpoint insertion still need recovery.
Preserve that distinction rather than advertising a full clear from successful
placement or a boss spawn.

For actor-control RE, `actor-command-dispatch.json` in the same evidence
folder records the native key branch/vtable map. The hash variant supplies a
hash through a query interface; that is not proof it directly invokes a pattern.
Follow the query's caller and authored boss bindings before naming it as an
animation, attack or Deathsong command.

### Native damage policy

The graph exporter recognizes `c_damage_component_definition` (`80aabd40`).
Its packaged type metadata names `base_vitality` at+10c, `damage_sections` at+110
and `behaviors` at+118. Sections are140-byte `808029bc` records; their+80 default
scale and+84 rule array are consumed by native00450d54. Native005ab704 evaluates
each84-byte `80802b6a` rule using category masks, two256-bit property sets, and
four independent ignore flags. The first match selects the rule's+50 scale.
Do not conflate an ignored condition with an empty set.

`captures/ps3/analysis/20261007-encounter-workflow/raid-damage-profiles.json`
compares Crota, Ir Yût and the Gatekeeper. Crota's `body` section (`6dfe676d`)
accepts only incoming property 67 at scale 10; its `shield` section (`4542380a`)
rejects that property while accepting ordinary damage. Both names are exact
FNV1 matches. The actual dropped relic supplies the matching property:
entity `81096255` → weapon `810962a9` → attack entities `81096377`/`81096378`
→ events `810963c9`/`810963ca` → damage impulses `810963e8`/`810963e9`.
Both impulses have authored category 4 and property bits 9 and 67. Category 4
alone is not Crota eligibility; the Gatekeeper's separate category rule must
not be substituted for Crota's property rule. Metadata `80aac3a2` identifies
the impulse definition and its description at root+4c. The description's
500/500 amounts are not final level/difficulty-scaled damage. The compact
reference chain, offsets and hashes are preserved in
`captures/ps3/analysis/20261007-encounter-workflow/crota-relic-damage-contract.json`.
Native sword hits and the shield lifecycle remain acceptance requirements.
The exporter leaves behavior variants explicitly unresolved and does
not infer final scaled hit points from `base_vitality`. Keep these rules native;
do not add a second server damage model merely because a raid guide describes
the visible effect.

### AI firing-area geometry and policy destinations

`package_encounter_graph.py` also decodes resource component `80800633`:
its root+20 array (`808003e0`, stride16) binds scoped resources; root+28
(`8080148c`, stride96) holds firing areas; root+30 (`80801330`, stride16)
holds area sets. Area records contain their resource index at+4 (u16),
bounds at+10/+20, homogeneous polygon vertices at+30 (`80800094`, stride16),
and triangle byte indices at+38 (`80800903`, stride3). Set members at+8
(`8080138c`, stride8) contain a resource-component ordinal and an area ordinal.
The exporter resolves component0 locally and leaves external ordinals unresolved.
These are AI navigation regions, **not verified player collision or landing points**.

Joining objective policies to these sets resolves otherwise unnamed destinations.
For Crota's `obj_ultra_knight` (`8108e2d2`), rows0/1/4 point to the same
central platform polygon (`cbf226c5:41:138`), while row2 points to the high-Y
balcony (`:41:140`) and row3 to the low-Y balcony (`:41:139`). This establishes
geometric destinations. Exact FNV1 dictionary matches additionally identify
row0 as `enraged`, row4 as `position_0`, row3 as `position_1`, and row2 as
`position_2`. Row1 remains unresolved. Use selector5/row4 for ordinary initial
Crota placement; choosing central row0 would select the enrage policy.
See `captures/ps3/analysis/20261007-encounter-workflow/crota-firing-areas.json`.
All seven available raid firing-area components pass reference/array/triangle
bounds validation (19/25/37/32/12/2/37 areas respectively).


### Named AI inputs and spell bindings

`ActorToggleCommand` is a named AI input, not an arbitrary event or pattern.
Its hash/Boolean payload reaches002892bc, which inserts/removes the hash from
the actor's six-entry named-input set via0022fd44/0022fe58.0023208c merges active
inputs;00237718 matches them against the actor's AI interface and updates its
64-bit evaluator mask. The separate hash-only actor command feeds AI input0x3f.

- AI component80801308 root+190 selects interface808013f3; root+194 selects
  compiled AI80801497.
- Interface+14 contains80801341 rows, stride12: name hash+0,80800006 u16 node
  indices at+4. Interface+24 contains8080144a rows, stride20: category hash+8,
 80800070 action hashes at+12. Leading fields remain unresolved.
- Component808025f1 root+50 contains8080226b spell binding records. Ir Yût's
  records embed808021d4 at+8, spell hash+0c, and bound entity at+20.
- Ir Yût's `temper_dark_procession` selects node26; category`spell_casting`
  includes`dark_procession`, bound to81096269. Its event component81096358
  requests animation`enrage_cast` and audio816e2a70. This proves a suitable
  named-input candidate; it does not establish exact duration or lethal expiry.

A compiled AI's authored condition can be present but inactive. Crota's
`temper_shield_stun` (1702f77d) maps interface row41 to primary graph96;
00233b98 selects primary graphs from the named-input mask and falls back to
interface default graph0. Graph96 contains the shield-zero/recovery states.
Trace both the input binding and graph admission before concluding that a
native condition is broken or recreating it in server timers. This missing
input was isolated from ordinary shield-break footage, an all-zero live input
mask and package graph references. See
`captures/ps3/analysis/20261007-encounter-workflow/crota-shield-stun-ai-contract.json`.

Do not mistake808008f6 expression components for compiled encounter scripts.
Root+70 has80800883 records of64 bytes: hash+0; expression at+4 contains bytecode
80800009, float4 constants80800090, and optional native evaluator index at+20;
input indices80800007 at+24; unknown control words at+30; interpolation reference
at+38. Native00266470 evaluates a float4 stack VM through012e2fb0 (63 opcodes).
Opcodes34/3c/3d/3e load constants, load two input banks, and store output. Ir Yût's
39 records include named input channels and short expressions, all with native
function index zero. An empty program is not evidence of a native method.
See `captures/ps3/analysis/20261007-encounter-workflow/council-song-bindings.json`.

### Section damage responses

Section+44 points to `808029b6` response records with **136-byte** stride.
Do not reuse the enclosing section's 140-byte stride. A response contains its
name hash at+0, an unresolved float at+4, threshold at+8, crossing mode
byte at+0c, action list at+7c, and response ordinal at+84. The action list is `8080270f`, containing relative
pointers. Variant `80802291` creates an attached entity through
`00446980 → 0043dbfc`: reference+4 selects the entity and Boolean+8 selects
creation attribution (true uses the damage instigator; false the damaged
entity). The creation context's+30 target remains the damaged entity;
attribution is a separate+34 field. The first action word remains unknown.
For `80802461`, native
`00446980 → 0043ae6c` establishes an entity reference at+4, retained child
slot at+8, and creation-attribution selector at+0c (true uses the damage
instigator; false uses the damaged entity). It replaces that slot's child,
removes it for an invalid entity reference, and leaves an identical child
unchanged. Variant `80802375` is a one-byte flag set: bit0 requests native
damage death through `00442468 → 00447678 → 0043b620`. Other bits remain
unnamed. Oversoul's `delete` response uses bit0 and creates child `8108e506`
in slot0. An arbitrary entity reference alone still does not prove its role.

Crota's shield section has response `shield_depleted` (`e682e7c4`) pointing
to entity `8108e5a8`, but its name is misleading: mode 2 fires on an **upward**
vitality crossing of 0.01. Native `0043926c` interprets response+8 as the
threshold and byte+0c as direction: 0/1 decrease, 2/3 increase; 1/3 additionally
check the response-index once-only bit. `00443768` passes old vitality and
old-minus-damage, establishing the direction independently of the name.
The default health section `depleted` (`1678ec10`) instead
references `8108e5a7` and `81096253`. Root+1c4 `shield_sections` is an
`80802130` array of **two u16 fields per record**. Crota stores `(0,1)`;
the temporary effect stores `(99,0)`. Native `00444730` gathers these as
signed processing priority and local section index. `00444a00` sorts descending
through `00106910`/`004498ac`, so priority 99 precedes priority 0. Flattening
this pair into a uint32 section index loses its structure. A living zero-scale
shield consumes the hit's remaining fraction: `00443768 → 0044cd08` uses
the near-zero damage-product fallback of 1, subtracts it from packet+11c,
and clamps at zero. It does not pass the hit through to the body unchanged.

The independent regression fixture includes Crota and Ir Yût's native damage
components: Ir Yût's eight-response array detects the stride error that a
single-response boss cannot. All nine extracted damage components parse with
array bounds checks. Expression fields `shield_vitality` and `current_damage`
are exact contextual FNV1 matches. The recovery effect's immune damage
component is `8108e671`, with a kind-1 shield section, zero damage scale and
no route restrictions. Modifier `8108e670`, effect identifier `ab10c26d`,
contains a **4.5-second lifetime** in its embedded `808027b5` interface.
`004a2510` evaluates the expression and converts seconds to ticks;
`004a2628` counts down; `004a2414 → 00141538(owner, group)` removes the
attached group at expiry. Its event `8108e672` references `8108e7ca`, an
asset collection (`80801b37`), not a pattern.

Crota event `8108e4cb` separately watches input 0, `shield_vitality`.
Its kind-6 trigger tests `-FLT_MAX <= value <= 0`; native `001efa50` fires
on entering that range. The child sequence waits **4.5 seconds**, invokes
impulse `8108e520`, then invokes `crota_immunity` pattern `8108e5b5`, which
attaches the same recovery effect to the matching Crota combatant. This
establishes two distinct native intervals: the shield-zero interval before
the sequence's actions, and the attached immunity's lifetime. Impulse behavior
`80802976` is **vitality restoration**, resolved through the live type global
`018f2378 → 01bd8d28` and `0043f988`. Its fields are mode at+0, result flags
at+1/+2, body restoration at+4, and shield restoration at+8. Crota specifies
body 0 and shield 750. `00444a00` applies these to body kind0 and shield
kinds1/2; `00444850` adds `amount / effective section vitality scale` to the
prior fraction, clamps to the section maximum, and invokes normal old/new
response handling. The scale includes runtime section/owner factors; 750 is
neither damage nor a fixed percentage or guaranteed full refill. Mode1's
shield-full requirement only gates body restoration, already zero here.
Thus shield recovery can also fire the upward 1% attachment response before
the following explicit immunity pattern. This trace does not establish whether
the two attachment requests coalesce. Exact visible kneel/stand frames remain
a separate animation or dynamic question. No native Hard low-health enrage
condition was recovered.

Combat attacker hash `64c53db9` is shared by Crota's squad member variants and
several damage impulses, including Oversoul's `8108e4a1`. Other impulses
`8108e493` and `8108e7f0` use the same hash with different `80802daa` labels.
A player death carrying this attacker hash therefore does **not** uniquely
prove an Oversoul kill; retain impulse-specific or direct gameplay evidence
before attributing the death.

`package_encounter_graph.py` exports the proven response direction, threshold,
once-only mode, signed shield processing priority, section kind, and attachment
attribution. Configured damage impulses expose typed `80802976` restoration
amounts and eligibility/carry modes. The independent package fixture for
`8108e520` preserves the original 376-byte tag. General discovery of the
embedded timed interface within composed modifiers remains unresolved; no
Crota-specific embedded offset is treated as a generic package layout.

For read-only validation, compare original damage component `8108e4b8` with
attached `8108e671` and the resolved `808027b5` interface's remaining ticks
at+28 and active byte+30. These offsets apply to the adjusted interface
instance, not the top-level ECS address. Actor shield telemetry aggregates
all linked kind-1 sections through `00437078`, including recovery immunity;
it is a recovery proxy rather than a direct animation-state report. Full
offsets and consumer evidence are in `crota-relic-damage-contract.json` above.

### Device position is an authored selector, not a universal open flag

Trace logical controller aliases into destination placements before choosing
device polarity. Hall entity8108e385 is an invisible logical controller; the
physical barriers are810b0712 and share device810b107d with Council barriers.
Native005bade8 compares the interpolated position against the definition's
threshold, then adds/removes authored selector names through00c71850/00c718f4.
For810b107d the threshold is0.45, group is `vis`, above selects `position_on`,
and at/below selects `position_off`. Collision80800785/8080055f conditions
select `region = vis` and `device = position_on`. Thus position1 means shield
present, opposite the opening direction used by the ordinary Bridge door.

Do not infer physical state from80802a74 target acknowledgments alone: compare
native interpolated current/target values when diagnosing a stuck device.
The Hall trial had both settled at1, eliminating interpolation and destination
binding failures before changing policy. See
`captures/ps3/analysis/20261007-encounter-workflow/shield-device-polarity.json`
for source hashes, condition offsets, native functions and acceptance limits.

### Object-bound replicated timers

8080292d definitions embed runtime interface8080215b and can consume dynamic
object argument808027e9: Enabled,80800ab3 core timer, presentation gate. This
is separate from identifier-controlled80802c02 countdown components. Recover
the runtime interface from definition root+8 before looking in the native
method registry; the outer definition class need not have its own methods.
For Oversoul816ba419 the native interface table0136e150 reaches00c82bf0
(output evaluation) and00c82fb8 (argument consumer). Follow entity connections
into808008f6 expression inputs, then into80800610 event inputs; names alone
do not establish either timer activation or an expiry damage action. See
`oversoul-object-bindings.json` for the tick-based core layout and formulas.

### Event trigger and action timing

80800610 definitions separate triggers, sustained actions and one-shot actions.
Native00e28d28 dispatches a packed child reference by its high byte:0 activates
a trigger,1 a sustained action,2 a one-shot; the low16 bits select its index.
Do not interpret all three as the same action vector. Their common+0c/+10
floats are initial delay bounds, while+14/+18 are active-duration bounds.
001f0bd8/001f0a50 schedule trigger delay;001ef5e8 starts it and chooses lifetime.
001eebb8/001eea30 schedule one-shot delay;001ee7b0 starts it and immediately
invokes the type-specific callback at01a21330+kind*0x2c. Seconds convert to
simulation ticks through0012fccc→002ba598.

Meteor8108e430 is a useful independent example: trigger0 starts immediately
and has4-second lifetime; its type24 one-shot damage action starts after1second
and has.25-second lifetime. Callback00451260 invokes the actual damage
pipeline0043e220/004320d0. Reading4 as a pre-hit delay would add an incorrect
wait. Removing a holder after damage submission cannot undo the hit; native
cancellation while an action is still queued needs its own acceptance check.

### Authored player spawn groups

Map placement argument808003de references a player spawn table80800701
(native00c15e40 registers its payload+8 resource). The table's root+4 array is
80800500,48-byte rows: orientation+00, position+10, group hash+20, unknown words
+24/+28/+2c. `package_encounter_graph.py --root <point-table>` exports these
as `spawn_points`; extract the explicit argument target from the registered
map table first. These are native spawn candidates, not a claim that arbitrary
teleport placement is safe.

Native00c16740 iterates rows and00c16b04 mode2 filters by group hash. Family16
lifetime authority+4c8/+4cc select current slice and named group;00c0849c and
003a9718 consume them before native fitness/collision ranking. The slice is the
full world slice index (Lens32), not map ordinal4. Preserve default -1/empty
when no grounded group exists. Check both unload/rejoin initialization and
Playing resume: several encounter phases may share one map and its default
spawn, which is why map identity alone cannot restore a late encounter.

The independent Lens fixture and decoded groups are in
`tools/tests/fixtures/crota-spawn-points.json` and
`captures/ps3/analysis/20261007-encounter-workflow/crota-spawn-points.json`.
