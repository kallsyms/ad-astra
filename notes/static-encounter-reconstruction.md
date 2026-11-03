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
| 34 | Hard wipe | Map-qualified restricted-respawn enable and independent timer; authored intervals and group-death policy remain separate. See `combat-checkpoint-protocol.md`. |
| 37 | Passenger | Transport passenger lifecycle; separate from spawning the transport actor. |
| 40 | Performance | Authored task/state/generation plus sparse argument pairs; not a sensed completion callback. Its component can bind a squad resource. |
| 41/42 | Firing area/set | AI routing geometry; not necessarily safe player floor. |
| 43–45 | Squad group/activity point/point set | Authored placement/navigation resources. |
| 55/56/58/60/61 | Bubble reference/path/volume/phase/slot reference | Named resources may have no wire schemas; do not emit every named slot as a sensor. |
| 59 | Meaning unresolved | Named slots include `crystal`, `barriers`, objective containers and bridge assemblies. Their presence does not prove a wire controller or a scripting interface. |

In the installed Lair F37 controller, `Actor` selects the passenger Walker
(`634863c2:F2:4`); its definition separately supplies carrier Skiff `F2:6`.
The ordinary whole command's null→Walker→null authority and native feedback
accompany continuous views of the carried Walker and its landing. This is an
observed fixed passenger role, not isolated field causality or a verified engine
parent binding. See
`progress_logs/2026-10-26-visual-semantics/equipment/lair-passenger-retained110/result212.json`.
The rejected entity reads used the family4 weak field at `+2e0` on a family2
controller. The corrected F2 path uses controller `+174`, the full large-actor
token at `+2c`, and its separate engine owner at `+30`, with engine lifetime
checks retained. The original samples lack those actor cells and cannot acquire
a parent claim retrospectively; see the source and offline controls in
`progress_logs/2026-10-26-visual-semantics/equipment/lair-passenger-retained110/reader-correction218.json`.

The Refinery squad's `ObjectiveAttachment` has a controlled routing witness:
with its AI-objective reference, selector6, generation and five native members
held, attachment4/3/4 selects area sets134/133/134. The cohort is stationary
during the 12-second baseline, relocates during 15 seconds on row3, then moves
back toward its original region after captured4 restoration. Matched originals
show foreground departure; they do not identify all five models or establish
a complete visual return. Row3 with captured selector6 is a disclosed synthetic
context, not proof that the selector is unused. The AI-objective reference
remained fixed in this witness. Root425 accepted only this attachment field; the earlier
4/-1/4 trial remains inconclusive. See
`progress_logs/2026-10-26-visual-semantics/actors/squad-objective-assignment002/proposal095.json`.

The same squad now has an independent `AIObjective` reference witness:
22/20/22 with attachment4 and selector6 held selects parent-row area
sets134/113/134. Five full actor/owner bindings stay fixed; their native positions
are stationary in A, relocate125–144m in B, then return toward the original
region after captured22 restoration. Matched originals show foreground
departure and return. Adjacent samples include jumps over100m, so this proves
bounded relocation/routing, not continuous walking or a precise teleport
mechanism. Parent20 row4 authors selector7; captured6 is a disclosed synthetic
context. Initial reference presence and the later sparse setup are preserved
separately. Root430 accepted only `SquadSensorState.AIObjective`, with no
all-five visual identity, exact position rewind, HUD-objective or other-field
claim. See
`progress_logs/2026-10-26-visual-semantics/actors/ai-objective-reference003/proposal095.json`.

For a phase-owned return trigger, separate volume proximity from when its
controller is armed. Ishtar's accepted completion kept F29:31 disabled through
defense, enabled it after the final required quota, then received an owned2665
from current occupancy about0.43 seconds later. This is evidence that this
controller can report after enabling while the player is already in its volume;
it does not require an invented second interaction. Last Array's old baseline
enabled F29:23 at scene entry, consuming its approach before defense. Its normal
correction now keeps it unarmed until finish and requires a fresh report.
Cold initializer commands are first-wins, so replace the exact baseline State
before construction rather than append another command with the same key.
See the [native order](../captures/rpcs3/analysis/20261011-ishtar-collective-completion-native/independent-review.json)
and [finish controls](../captures/rpcs3/analysis/20261011-last-array-finish-approach-composition/receipt.json).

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
The exporter also preserves each impulse's authored amount pair, category and
property bits separately from restoration overrides. Shadow Thief's three boss
damage holders reference impulses with paired amounts 5600, 12600 and 11200 despite
having empty behavior arrays. Empty overrides therefore do not mean no damage.
Their compact chain is in
`captures/ps3/analysis/20261008-shadow-thief/authored-damage-impulses.json`.
Native event callback 00451260 selects the event entity or, when action+78 is set,
its parent; it then builds an impulse through 0043e220 and invokes 004320d0.
The target flag is exported as `target_parent_entity`. Downstream damage routing,
level scaling and holder activation remain separate contracts; these raw amounts
must not be converted directly into server-side boss health fractions.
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
lifetime authority+4c8/+4cc hold `SpawnOverrideSlice` and `SpawnGroupName`.
00c0849c/003a9718 apply the override group only when its full slice equals the
current slice (Lens32, not map ordinal4); this is an eligibility guard, not a
spawn-table selector. Native fitness/collision ranking then selects a point.
An absent override, slice -1, empty group or slice mismatch uses the per-player
group at native +580. Script adapter002fbe70 calls setter003a8740; local reset
003abd3c clears that group to811c9dc5. Its value is not a universal activity
default. A nonempty selected group with no acceptable candidate suppresses
generic fallback (003a9d60..78), so an invented group can prevent spawning.
Preserve unset overrides when no grounded group exists. Check both unload/rejoin
initialization and Playing resume: several encounter phases may share one map and its default
spawn, which is why map identity alone cannot restore a late encounter.

The independent Lens fixture and decoded groups are in
`tools/tests/fixtures/crota-spawn-points.json` and
`captures/ps3/analysis/20261007-encounter-workflow/crota-spawn-points.json`.

A controlled native cold-admission comparison now qualifies the F16 group hash
within normal Crota Council checkpoint 4: Council → Hall → Council hashes place
the untouched owned player at the corresponding authored points. Initial,
Ready and Playing authority records differ only at native `+4cc`; A1/A2 restore
complete record bytes. Slice 32 stays fixed and is not independently verified.
A2's disclosed weekly fixture rebase changes only reset/setup metadata. See
[the scoped result and original-artifact manifest](../progress_logs/2026-10-26-visual-semantics/environment/spawn-group-result-review.md).

Player spawn placement tables also belong to the **destination map graph**,
which is separate from the scenario's sensor resource lists. For PS3 1.24,
destination `81004002` (Venus) has a map-reference array `8080410a` at+0c and
name-table `80800636` at+4. Each map has an array `80800767` at+4, referring to
resource containers `80800343`. Each container has an array `80804109` at+14,
referring to placement tables `808009a2`. Follow their exact `808003de`
arguments to player spawn tables as above. Name-table rows `808006db` are24
bytes, with bubble hash+8 and map index+10; several named subareas can share a
map, and negative map indices do not designate a playable slice.

`tools/package_destination_map.py` exports this join and missing dependency
requests. It preserves container words+4/+8/+c/+10 as unknown layer metadata, rather
than assuming every resource layer is active. It also preserves placement
transforms without treating them as a proven transform of spawn-table rows.
The scoped Commons/map15 table `8100a6d3` predicts the native Nexus build4
initial position within2cm. Map7/N/GEN resolves separately to `8100504f`;
shared table `8100edeb` has no spawn rows. This supplies map membership for the
previously unscoped Venus spawn-table survey. The full join and source hashes
are in `captures/ps3/analysis/20261008-strike-inventory/venus/nexus-map-spawns.json`.
Neither that agreement nor a named spawn group proves arbitrary teleport
collision is loaded: retain the ownership/floor guards and ordinary movement
across boundaries.

Pass `--scenario` to resolve bubble hashes through the scenario's exact localized
string bank: scenario+24 references `8080035a`, whose+0c selects the English
resource. Reuse `client_error_catalog.decode_bank` for the string codec. Hashes
are not globally unique: `1ad5e415` means Ishtar Commons in Venus bank `81656cea`
but Tower Plaza in bank `80c8800a`. A merged string dictionary can silently assign
the wrong destination name. Unresolved strings remain null. The complete
`map-<destination>-spawns.json` artifacts in
`captures/ps3/analysis/20261008-strike-inventory/` include this scope and source
hashes. They establish map1 as Ash Coves and map23 as Winter's Lair on Venus.

For travel investigation, compare named spawn groups in neighboring map
exports before following an objective marker up arbitrary geometry. The same
nondefault group can place player entries on either side of a connection:
Mars `b72b95e3` has map13 entries around[-609,-1086,-245] and map25 entries
around[-553,-1076,-245]; Venus `f46be2ba` has map28 entries around[246,-487,9]
and map21 entries around[276,-472,11]. These are **candidate approaches**, not
an inferred portal edge or proof that a gate is open. Generic group hashes
such as `default` can recur across unrelated maps. Use the already loaded
source map, preserve ownership/physics guards, inspect the settled landing,
and walk the boundary normally. Record actual transition and mission evidence
separately from assisted travel. Mars provenance is in
`captures/ps3/analysis/20261008-strike-inventory/undying-authored-spawns.json`.

### Geometry-backed landing candidates

`tools/package_havok_convex.py` reads only the PS3 32-bit big-endian
`hk_2012.2.0-r1` profile. It validates fixups and bounds and reconstructs actual
upward convex faces; a bounding-box top is not a floor. Compressed meshes,
body transforms, filters and activation remain unresolved. Sunless's decoded
outer ring height agreed with native player support, but the neutral player
was carried around the ring and failed the unchanged stationarity guard.
An authored transform therefore does not establish stationary support. The
source join and uncertainty are in
`captures/rpcs3/analysis/20261008-strike-trials/sunless-static-collision-landings.json`.

One compressed-container profile is now recovered separately:
`tools/package_havok_local_convex.py` accepts only a single HK2012 section with
the `0x11` local convex record stream, as in Will shape `80ce0a94`. It decodes
BE32 positions with 11/11/10 bits over serialized local bounds, requires all six
bound endpoints and complete stream consumption, applies an explicit native
`hkQsTransform`, and reconstructs supporting hull faces. General triangle or
mixed compressed meshes remain unsupported. The source bytes, strict package
block provenance and independent validator are in
`captures/ps3/analysis/20261009-strike-landings/will-sniper-upper-support.json`;
the exact join is in `notes/will-sniper-roof-geometry.md`.

The same single-section `0x11` profile supports odd vertex counts with four
zero padding bytes at the end of that primitive's eight-byte storage units.
The reader checks this padding separately, retains it as source evidence and
requires contiguous record starts and complete consumption. Six retained Dust
resources reproduce all authored endpoints across 68 hulls, 17 with odd counts;
their bytes and verified package blocks are in
`captures/ps3/analysis/20261009-local-convex-odd-count/retained-byte-fixture.json`.
Static render strides 4/20 and mixed compressed shapes remain unsupported.

This profile supplies collision vertex faces without a runtime convex-margin
or player-root-origin correction. Will's selected face was at Z95.884378, while
the first owned root after relocation was Z95.647842. The unchanged strict
settle check failed, with no retry, accepted floor or combat pass. Preserve
those heights separately; neither endpoint agreement nor authored map
membership resolves collision margins, active layers or clearance above a
surface. No numerical correction is authorized by that failed receipt.

Undying Current88/map11 also has a regular convex face at
`(-531.743832, -547.725095, -154.754270)`, with 1.027m of XY edge clearance
and serialized convex radius zero. The exact resource0 collision-table join,
compound instance427/import `i5`, raw shape bytes, transform and verified
compressed-block provenance are in
`captures/ps3/analysis/20261009-strike-landings/undying-entry-platform-support.json`.
Standing clearance remains unqualified because a separate compressed-mesh
instance overlaps this face. The trial reached native Still There before the
proposed relocation; no floor, stationarity or combat pass is claimed.

Winter's Run Current176/map22 has a recovered local-convex support face at
`(-586.519573, 1029.999999, 11.638384)`, with 2.446m of XY edge clearance.
Primary resource `8100cc9f` joins collision table `8100cc9a`, descriptor
`8100ccaf` and compound `8100cd5c` instance 615/import `i14` to shape
`8100d81f`. The existing single-section `0x11` decoder consumes both primitives
and reproduces all six shape bounds. A scoped standing-band bounds query found
no external overlap at this face; it covers 319 of 807 compound instances and
does not qualify other layers, loaded collision, actor clearance or line of
sight. A closer face at(-591.5,1035.004) was excluded because a central-rock
shape's bounds overlap its standing band. Exact raw spans, package block hashes
and the unattempted one-trial candidate are retained in
`captures/ps3/analysis/20261009-strike-landings/winters-run-arena-ledge-support.json`.

A second bounded Winter candidate uses compound instance 230/import `i21`,
shape `8100d2b7` primitive 20: its horizontal cap is at
`(-601.753020, 1044.243668, 7.048637)` with 2.845m of XY edge clearance.
This exact two-section `0x11` record stream consumes 202 hull records and
1100 eight-byte vertex words; odd vertex counts consume the next whole word.
All six decoded bounds agree with the source, and the cap reaches its
transformed maximum Z. The checked-in single-section decoder remains unchanged.
The lower slab near(-599.014,1044.132,1.725) was conservatively excluded because
other reconstructed hulls overlap its standing band. That geometric exclusion
does not establish active collision filters, NPC obstruction or failed native
access. Exact source spans and the scoped clearance limits are retained in
`captures/ps3/analysis/20261009-strike-landings/winters-run-arena-lower-support.json`.

For `80801b2e` mode3 terrain render geometry, run
`tools/package_terrain_render.py <root> <raw-positions> <raw-indices> --near X Y`.
Eight-byte vertices contain signed16 XY, signed16 Z and a constrained0/1 height
carry. XY is `(short+rootOffset)/64`; Z is
`(shortZ+carry*65536+rootOffsetZ)/8192+rootOffsetW*8`. Root offsets are at+30.
The reader requires all six decoded bounds to agree with authored bounds and
decodes `ffff`-restarted big-endian uint16 triangle strips. It anchors candidates
to selected upward triangles, reconciles only nearby upward overlaps within
the explicit0.10m default tolerance, and flags standing-band obstructions.
Undying map25 block20 reproduces its bounds exactly; raw bytes, hashes,
triangles and Current200-only validation plan are retained in
`captures/rpcs3/analysis/20261008-strike-trials/undying-terrain-render-candidates.json`.
The primary candidate later passed the unchanged guarded relocation in loaded
Current200. Ordinary forward/back0.2s inputs then settled at
`(-436.814423,-729.044128,-177.049622)`, with standing eyeheight, zero velocity,
preserved ownership and a visible flat platform. This qualifies support near
that measured point in Current200; mission credit and other surfaces remain
separate evidence.

For base static models, `tools/package_static_render.py` follows `80801ac6`
descriptor+4/+8 to `808008b4` root and selected `808004ba` row (96bytes).
Offsets in this path are hexadecimal.
Row+4 has `80800175` 64-byte instance matrices; row+14 has `808043a5` mesh
references. Mesh `80801ab5` has `80801bbf` 144-byte parts, scaleXYZ at+0,
shiftXYZ at+10, position header at+30 and index header at+40. Decode BE signed16
XYZ/32767, scale/shift, then the column-axis instance matrix. Supported position
strides are8/12 and BE uint16 triangle lists. The reader requires finite,
ordered authored bounds, XYZ containment and agreement at both Z endpoints.
Pass `--descriptor TAG --near X Y --z-range MIN MAX` with verified tag extracts;
the owning placement transform is a separate join. Sunless descriptor
`8129b05d` reproduces the central triangle and candidate exactly, including
2.14455m edge clearance. Height scoping excludes deep shaft geometry at the
same XY; it does not establish which surface has active collision.

Render triangles plus their authored transforms can support one bounded native
trial when visible architecture agrees. They do not prove collision, other
scene-object clearance, layer activation or residency in the loaded Current.
Enemy positions do not supply player-floor proof. Preserve ownership and
physics guards, never retry an uncertain write, and retain a settled player
pose before promoting a candidate to a travel reference. The Sunless central
pedestal is still a render-supported candidate in
`captures/rpcs3/analysis/20261008-strike-trials/sunless-pedestal-render-candidate.json`.

### Scoped activity points and visible objective navigation

For a bounded floor query, select declared compound instances by their full
transformed world AABB before decoding support faces. Asset origins can lie far
from a large platform. Lost to Light's upper Husk query first screened cached
assets, then read the remaining105 declared asset headers from the same compound;
only six additional overlapping assets (82.9KB) needed geometry decoding. This
found asset80d75d5d, instance375, primitive24, with source floorZ−62.821648.
Its sole coarse blocker80d75d69 matched the existing strict06000000 triangle
reader and passed the unchanged standing-box check. The one native hop shifted
sideways and failed its settle guard; that refusal remains separate from the
later full stationary held-player observation and real pickup. Source spans,
transforms and limits are in
`captures/ps3/analysis/20261013-lost-light-second-upper-husk-source-support/receipt.json`.

`package_encounter_graph.py` now decodes component `808008b0`: its paired
`808003e0` bindings and `808005da` transforms join family44 key, authored name,
map ordinal and position. It validates the name hash and unique binding; this
is not a scan for plausible coordinates. The output `activity_points` is a
HUD/navigation source, not collision evidence or a safe player landing.
Pits config `80d568d0` supplies15 such points; normalized proof is in
`captures/ps3/analysis/20261008-summoning-pits/activity-points.json`.

Initial native Pits and Nexus trials exposed a presentation distinction:
setting objective phase1 alone leaves Ghost's tracked-objective list empty.
Established Lair/Crota presentation uses phase3; [the held Restoration NavMode contrast](../progress_logs/2026-10-26-visual-semantics/infrastructure/waypoint-kind053/result053.json)
shows waypoint Kind1 as a star in a circle and Kind8 as a shield; route/area
meanings remain unestablished. New mission projections must supply
the actual scoped point and its authored map/position, and clear retired
waypoint lists. Player spawn and a drained objective outbox do not prove HUD
presentation. Test the visible objective separately.

### Writable expression inputs versus native getters

An expression channel name alone is not a writable actor parameter.
`package_expression_vm.py` exports the distinct scoped-name indexes at
expression definition+88 (writable) and+90 (native getter input), alongside
channel+2c's signed `writable_slot` and still-unknown+2e word. Names in an
index may be scoped aliases rather than the channel's diagnostic name.

Actor key8 (`ActorArgumentCommand`) reaches00289640→001fe454.
001fdcdc/001fdbe8 search the writable-name index on interface808003e8;
001fe344 updates the retained float4 slot and dirty bit. Setter lookup can
fail for a valid getter name. For Taniks, body_vitality is getter channel8
with slot-1, while shield_vitality is writable channel26 with slot7.
SABER boss_phase is also absent from its writable expression index, so key8
alone cannot drive it. This does **not** establish that a named input is
globally read-only: the independent retained `ActorRouteState.Arguments` path
applies both001fe454 and scalar setter001fe500 from0025697c. The latter searches
interface808003ce and reaches the scalar-variable setter00c6d628. SABER's
boss_phase is supplied by exactly that scalar component, so retained named
authority can drive it without a writable expression slot. Trace both the
consumer and the producer before declaring an input unavailable. The shared
`storySensorCommand.ActorArguments` operation preserves allocation and other
actor state while publishing this retained input. The independent
Taniks fixture and the index-boundary regression are in
`tools/tests/fixtures/taniks-expression-channels.json` and
`tools/tests/test_package_expression_vm.py`.

### Existing device controllers and object device arguments

Family22 (`80803087` runtime) binds an existing device. Its `80803217`
authority has three target(float32), revision(int16), immediate(bool) triples.
Native00c8ad34 accepts positive revisions newer than live device counters;
00c8aa24 exposes current values and applied int32 revisions in80803167.
Targets clamp to[0,1]; immediate copies target into current without interpolation.

Its channel order differs from family4's8080279a dynamic argument:

| Family22 channel | Family4 channel | Native current/target | Applied revision |
| --- | --- | --- | --- |
| 0 | 2 | +190/+198 | +3f0 |
| 1 | 0 | +78/+80 | +3e0 |
| 2 | 1 | +2d8/+2e0 | +3e8 |

`DeviceControllerState` and `storySensorCommand.DeviceTargets` preserve this
native order. Target updates retain other channels, increment revisions for
actual changes, and preserve a retry's revision. Family4 target changes require
an already enabled object, so they cannot allocate or resurrect one. Decode
the authored physical selector/collision relationship before choosing polarity.

### Future story fixture work (2026-10-11)

These are proposed improvements to the existing fixtures, not new runtime
capabilities or additional gates on ordinary travel. The dated examples and
remaining native limits are recorded in the
[story follow-up addendum](../progress_logs/2026-10-10-strike-rollout-retrospective.md#2026-10-11-story-fixture-follow-ups).

- Reuse one complete outer-handler admission fixture per adapter: main selection,
  leased C03, heartbeat, actual Current/load, Ready-only, Started, and any
  cinematic-to-playable transition. Cover replacement and failed whole writes.
  Direct policy events or seeded readiness cannot establish this ordering. The
  [272 startup case](../captures/ps3/analysis/20261011-the-dreadnaught-source/independent-source-review.json)
  now checks it through real handlers; [native 272 intro and landing](../captures/ps3/analysis/20261011-the-dreadnaught-source/native-intro-and-landing/independent-review.json)
  are independently accepted, with core gameplay still pending.
- Record each producer's reporting service and required evidence. F1 consumes
  finite category quotas; F2 uses the bound current actor lifetime and required
  terminal witness; F35 requires its enabled producer and an actual owned target
  and serial callback. Repeated source identities do not imply ordered unique
  kills, and neither a death nor a quota supplies a pickup callback.
- Test tokens and motion through the serving projector and successful whole-write
  receipt. A State-only command walker misses merged updates; retained intent is
  distinct from published authority. Keep Family22 channel0 and Family4 channel2
  distinct, omit nil-State token updates from cold constructors, and qualify
  endpoint polarity natively.
- Cover every authored scene's cold defaults and earned restoration: named F16
  checkpoint spawn, current-scene gates, F32 objective presentation, and phase
  trigger withdrawal. Preserve durable old-serial rejection with a legitimate
  new-serial positive after reconnect.
- Keep native proof complete and small: safe inner body, bit length/padding,
  source/owner/serial binding, once-only DB/quest/reward audit, and actual Results
  to Orbit or automatic successor. Preserve an unverified write separately from
  later natural support, and assist application separately from restoration.
- Inventory traversal producers before combat: Ghost highlights, activation and
  deactivation monitors, platform controllers and their scene ownership. The
  [272 source comparison](../captures/ps3/analysis/20261011-the-dreadnaught-source/traversal-scan-scope/source-scope-comparison.json)
  finds two distinct F63 highlight producers omitted by the initial adapter.
  That source gap does not identify the blocked rubble, a scan's retail role or
  a bridge motion endpoint. A traversal checklist remains proposed tooling.
  Keep Ghost highlight/proximity scanners distinct from held Deploy/Hack
  devices: the continuous272 retail chasm comparison uses NAV MODE and Ghost
  to reveal platforms. F63 or a prompt label alone does not establish Square
  input semantics; the exact controller and native chronology must qualify it.
- Parameterize trial preparation with one run-directory identity and verify the
  container mount, server binary, DB and emulator profile together. An unlaunched
  Archive6 script inherited Archive5's mount and was caught during setup review.
  The [reviewed presentation setup](../captures/rpcs3/analysis/20261011-archive-earned-results-presentation/independent-review.json)
  retains the concrete boundary; a reusable launcher/manifest remains proposed,
  with no current refactor or new travel gate.

Current validated completion checks also compare each completing Story reward
Kind with its registered and runtime Kind. The [Archive correction](../captures/rpcs3/analysis/20261011-archive-reward-kind-completion-composition/independent-source-review.json)
preserves the original pending command and time, publishes saved counters before
the award, and tests a failed statistics write followed by retry. Two exact
Heroic/Nightfall regressions were [run separately](../captures/rpcs3/analysis/20261011-sword-crota-normal-composition/completion-variant-regression-addendum.json)
after the initial test selector omitted their full names. Check actual executed
test names when reusing results.

The [completed-player readmission regression](../captures/rpcs3/analysis/20261011-completed-player-readmission-composition/independent-source-review.json)
uses the real outer handlers to show that cached startup Playing could overwrite
earned Results before a replacement player's Started report. The narrow guard
preserves Results and the ordinary handshake; unfinished failed-write retry
still passes. This validates source behavior, not corrected native presentation.

Typed absent-only quest setup needs its complete seven-table grant delta,
including default item talent state, plus immediate raw helper receipts. Existing
selected-reference values can remain exact while their timestamps refresh. The
[175 stopped setup review](../captures/ps3/analysis/20261011-sword-crota-trial-preflight/independent-release.json)
records that distinction and preserves the refused first clone. This verifies
eligibility preparation, not native mission credit.

Use one native script with simultaneous button and stick state for combined
actions, such as Cross plus Forward or L2 plus R2. Separate orchestration calls
produce serialized inputs, even when a driver's caption calls them a jump or
Super. The Siege trial's simultaneous jump/forward crossed a visible railing
and landed supported; its earlier serialized attempt did not. The suggested
jump-flight/orchestration-latency explanation was not sampled and remains an
inference. Check the actual input journal and measured outcome, using the
[native pad-script workflow](rpcs3-remote-pad-control.md), before naming the
action or its cause. This is a current input technique; reusable atomic-action
fixtures remain future tooling.

The [bounded local-convex fixture](../captures/ps3/analysis/20261012-local-convex-planar-records/receipt.json) now preserves two non-collinear three-vertex records in the known single-section profile while keeping them out of support-face consumers. The other91 convex records retain their prior interpretation. The unchanged narrow chasm query still finds no qualifying floor; six other compressed profiles remain unsupported. Record preservation and a matched stream/bounds invariant do not establish collision sidedness or a safe landing.

Keep full remote trace and screenshot originals separate from small local review windows. The current [trace mirror](../tools/rpcs3_trace_mirror.py) preserves complete lines, verifies the resumed prefix and remote file lifetime, and protects its sole local writer; it does not cap retained history. Remote milestone extraction into complete safe inner bodies is validated by the [188 cold-publication audit](../captures/rpcs3/analysis/20261011-scourge-winter-first-admission-wait/independent-findings.json). A capped live mirror is future tooling: it must retain authentic lease/selection, C03, Current, Ready/Started and occurrence context without synthesizing admission. Keep the driver's fresh traffic guards. Use small JPEG previews for routine visual review while retaining exact full screenshots remotely.

An F1 terminal quota is also distinct from a personal kill receipt. The [Siege intro retry](../captures/rpcs3/analysis/20261011-siege-intro-retry-native/independent-review.json) has six cleared category quotas and five owned personal kills; the sixth terminal follows an unowned NPC attack and receives no personal kill credit. Keep those evidence streams separate in future fixtures and summaries.


The Scourge 188 catalog normalizer selected five quest registries and removed 52
source-required registrations from its initial private map3. An independent
scenario/resource-group/descriptor reparse recovered all 92 source rows, and the
unchanged native catalog reader found exactly the removed 52 in initial_pending;
the retained 40 had initialized. Two applicable private globals make the cold
publication union 94. The [independent coverage finding](../captures/ps3/analysis/20261011-scourge-winter-initial-slice-coverage/independent-findings.json)
binds the raw source, captured resource/startup semantic comparison and native
pending set. Retaining all 27 authored scenes now passes full-source coverage,
five constructor cases and failed whole-write/frozen-retry/replacement tests
([source review](../captures/ps3/analysis/20261011-scourge-winter-initial-slice-coverage/independent-source-review.json)).
The corrected normal build now naturally reaches Current24/load0, Ready3-only,
then Started and a standing first-person player
([independent admission review](../captures/rpcs3/analysis/20261012-scourge-winter-corrected-native-admission/independent-review.json)).
No readiness override was used. This proves natural playability after the source
correction; a direct post-correction reread of the native pending array was not
performed. Route, combat and completion remain separate milestones.

Keep mission binding selection separate from declared registration coverage.
Source group/public metadata and the existing hosting policy decide resource
ownership; a registry key alone does not classify a scene as public. This is a
validated source and fixture distinction. Applying a common source-to-runtime
coverage audit across story generators is future tooling; no other mission is
declared broken by this one observed stall.

The [finite actor-cohort fixture](../captures/rpcs3/analysis/20261012-authored-strike-actor-cohort/independent-source-review.json)
now covers ordinary sequential and one-shot kills with both captured sparse BODY
getters and explicitly encoded full BODY15. Requiring every actor to have taken
intermediate damage would prevent normal play. The validated baseline uses the
existing same-generation, non-retired terminal-sequence rule; four distinct owned
terminals and all four later explicit retired-zero getters still form one aggregate
proof. A future fixture checklist should include the first kill before any other
actor takes damage, as well as all terminals arriving before the retirements.


The [ordered Dreadnaught Nav test](../captures/ps3/analysis/20261012-the-dreadnaught-first-chasm-terrain/native-nav-after-positive-occupancy/independent-review.json)
now records actual F28 occupancy before Select and shows Ghost with platform
outlines. An earlier Nav press preceded occupancy, so that attempt did not test
the same order. A source-supported nearer edge shortened the first root bearing
from21.4m to8.2m; original guarded placement and separate settlement preceded
[two actual stationary platform supports](../captures/ps3/analysis/20261012-the-dreadnaught-first-chasm-terrain/native-two-platform-supports/independent-review.json).
Their native input journals contain simultaneous forward and Titan Lift button
states. The later failed crossing and third death remain retained. These results
do not identify an individual F22 collision body or endpoint polarity. In
particular, pre-Nav zero body metadata cannot establish post-reveal collision.
Full chasm traversal and core progress remain pending, with the remaining travel
explicitly assisted by the previously qualified resident spawn.

## Sleeper special missions: native completion and checkpoint ownership

[First Firewall native proof](../captures/rpcs3/analysis/20261015-sleeper-firewall-completion/receipt.json)
validates the source 9/8/10/8 Knight formations, 35 distinct cohort kill serials,
current-life Kandorak terminal, original transceiver reward and ordinary orbit
exit. Native squad authority +0x50 supplies an external placement source;
`PlacementSource` retains the historical JSON key `Unknown50` and wire position.
Numeric-suffix donor assignments and boss provider00 remain explicit preservation
choices rather than recovered retail assignments. An allocation with retired
zero actors is not a live population proof. Opted-in shared actor cohorts require
exactly one eligible authoritative group; every peer must be explicitly disabled
in a positive current generation. Missing or unknown peer state is insufficient.

Finite-cohort proof now separates transient transport readiness from actor
lifetime identity. A same-generation publication pause retains already accepted
kill serials and explicit retired-zero getters. New terminals received unready
still get an ineligible receipt; they are not upgraded on replay. Ownership,
scene/observation epochs, generations and authoritative group changes continue
to invalidate partial proofs. This closes a reproduced collector-level loss;
ordinary publication/input is serialized, so it is not evidence of a native
packet racing a normal write. See the [follow-up analysis](../progress_logs/2026-10-16-review-followups.md).

[Shadow Call native proof](../captures/rpcs3/analysis/20261015-sleeper-shadow-completion/receipt.json)
validates an actual four-minute timeout, automatic same-instance checkpoint
recovery to a fresh four-minute clock, the source chest interaction, three
current-generation Wizard kill serials plus exhausted native demand, and exactly
one Broadcasting Transceiver-to-Fusion Core transaction. The recovered attempt
completed with 86.378 seconds left. Both mission proofs disclose prepared
progression/gear and bounded player assistance; they do not prove natural DVALIN
acquisition, retail combat balance or an uninterrupted entire quest chain.

A timeout wipe can itself produce another owned death event. The shared
checkpoint adapter must retain one genuinely armed, still-live reset across
these different trigger identities, including source withdrawal and fresh player
readiness. Replacement would discard readiness and publish a second scene epoch.
Retention is pinned to the original primary selected core, admission generation,
solo proof and scene context. Default step0, completed step7 and invalidated or
replaced ownership must still permit a new reset. The captured replay in
`v2/testdata/research/rpcs3/analysis/20261015-sleeper-shadow-checkpoint/`
reproduces the competing-death failure and passes with that ownership guard.

The authoritative Shadow deadline and visible race countdown are now proven.
The named objective is `683d842a:F32:3`, schema `80802a1b`, with shared timer
core `80800ab3` at authority +0x10. Its separate `ShowTimer` Boolean at +0x2c requests
HUD presentation; it does not start or stop the core. Native consumers suppress
the output with -1 when this request is false or the owning scene is absent,
and clamp an expired visible timer to 0. Phase and authored objective gates also
apply. Constructors and checkpoint resets keep the request false; Shadow and
active Patrol Warsat countdown producers explicitly set it true.
[Native consumer evidence](../captures/ps3/analysis/20261015-hud-countdown/native-evidence.json)
and the
[targeted Shadow HUD proof](../captures/rpcs3/analysis/20261015-hud-countdown-shadow/receipt.json)
establish teal 3:46→3:28 below the radar over 17.871 seconds against one unchanged
deadline, matching independent retail frames. The earlier completion run's
hidden countdown had this request false. The new check used no assists or combat,
awarded nothing and exited to settled Orbit. Exact digit-formatter boundary
rounding remains unqualified; the displayed samples are consistent with ceiling
remaining seconds. Object clocks and family17 mission-end timers have separate
presentation paths and are not automatically opted into this family 32 request.
