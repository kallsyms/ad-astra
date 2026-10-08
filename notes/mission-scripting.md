# Mission scripts and named command capabilities

`v2/internal/game` owns serial mission state and a transactional command outbox.
Mission adapters own authenticated input, scene residency, protocol projection
and durable reward policies. A script correlates validated events and emits
named operations; it cannot emit arbitrary sensor bytes or network packets.

September 26: Guardian/City and Restoration/Dark Within/Warmind now project named
typed commands into current `MissionAuthority`. Story projection validates all
commands before committing any target state, merges partial player updates, and
retains owned clocks/seeds/state across same-selection reconnect before the first
snapshot. New selection resets. Lair now uses the same retained typed command
projection, and public-world population comes from authored scene metadata with
a current owned actor budget. Strike guests share the host ambient controller. See
[the shared handoff](capture-replacement-plan.md) and
[story generation evidence](../progress_logs/2026-09-26-story-generation.md).

Startup offline acceptance uses independent prior state and real captured input;
comparison targets are read only after successful writes. Dark's audit requires
the admitted handshake, all six captured controller activations, the resolved
opening objective/tutorial, primary ownership and retained state. Each new
sequence must use its own publication's causal start sample. Absolute capture
clocks, response contexts and four-versus-three packet grouping are diagnostics,
consistent with the completed native Dark J mission. The coincident retail
ambient-timer rearm is not due at this audit's declared clock: its prior running
authority must remain intact. See [the acceptance cleanup](../progress_logs/2026-10-03-startup-audit-acceptance.md).

## Scene admission before phase selection

Scripted initial Current can precede manager Ready and any selected mission
phase. The common admission lifetime then has phase index −1 and the native null
hash. A scene's whole-write receipt still initializes its client manager and
consumes that Current occurrence; it does not fabricate Ready or a phase notice.
The shared phase-scene publisher emits a notice only for retained typed lifetime
with a selected phase. Later distinct Current transitions remain new occurrences.

Dark native H exposed the missing-lifetime assumption at its first Current56;
Restoration and Warmind reproduce the same branch offline. The corrected tests
cover scene write failure/retry, duplicate Current and later selected-phase
publication. Native objective/completion acceptance is separate. See
[captured admission diagnosis](../captures/rpcs3/analysis/20261002-native-dark-admission/proof.json)
and [the dated trial log](../progress_logs/2026-10-02-dark-within-native-parity.md).

Dark's Lunar first-entry policy includes the named o1a/o1c player triggers
`ff4a0c1a:29:13/14`. These are local authored placements in map8/resource group0,
even though the encounter placements use a different registry. Both require
explicit enabled authority in the historical scene; constructor resets alone left
I's real arrival unable to advance. Existing retained command state governs later
refresh/re-entry and supplies the live time-like field. See
[the I diagnosis](../captures/rpcs3/analysis/20261002-native-dark-admission/i-proof.json).

The October 2 entry audit applies the same local-placement rule to Lair's
Rocketyard route triggers `3c3ec728:29:40/41`, Refinery placements42–47, and
Warmind's primary-owned Shore arrival `79d97fdd:29:20`. These now receive named
first-entry enabled authority; subsequent commands, refresh and re-entry retain
their owned enabled state and activation sample. Blast48 already had explicit
authority. Warmind's companion transports the arrival incident without owning
or initializing its trigger; the existing completed-Sparrow prerequisite still
gates progression to amplifier scans. Independent capture evidence and the
bounded behavior checks are in
[the entry preflight](../progress_logs/2026-10-02-mission-entry-gate-preflight.md).
Restoration's other local phase trigger/monitors, Warmind's private monitors,
and Sepiks scenario triggers49/50 preserve defaults used in earlier successful
generated-local runs. Those historical successes do not establish current full
mission acceptance or settle extra resident-global lifetimes.

## Registering a mission

New adapters supply a trusted Go `game.Definition` to `game.OpenDefinition`:

```go
definition := game.Definition{
    Activity: "example-mission",
    Source: exampleScript,
    Commands: []game.CommandCapability{
        {Type: "objective.activate", Names: []string{"reach_array", "defend_array"}},
        {Type: "encounter.activate", Names: []string{"array_defenders"}},
        {Type: "activity.stats", Names: []string{"current"}},
        {Type: "activity.xp", Names: []string{"combat"}, MinAmount: 1, MaxAmount: 55},
        {Type: "activity.complete", Names: []string{"example_mission"}},
        {Type: "activity.results", Names: []string{"example_mission"}},
    },
}
instance, err := game.OpenDefinition(ctx, launchID, accountCharacterID, definition, store)
```

These illustrative names need corresponding adapter implementations. A
declaration grants permission; it does not implement or prove an effect.
Definitions belong beside mission-specific code, rather than in the JavaScript
host's `emit` function. Existing callers can use `Open` with the compatibility
definitions in `builtin_definitions.go`. `BuiltinDefinition` returns a fresh
definition each time. Unknown activities passed to `Open` are rejected.

Scripts retain the existing binder API:

```javascript
(function (ctx) {
    ctx.on("array.arrived", function () {
        if (ctx.state.phase !== "loading") return;
        ctx.state.phase = "defending";
        ctx.emit("objective.activate", {id: "defend_array"});
        ctx.emit("encounter.activate", {id: "array_defenders"});
    });
})
```

Commands use an exact operation type and exact name. Supported types are
`objective.activate`, `objective.complete`, `encounter.activate`,
`activity.stats`, `activity.xp`, `activity.complete`, `activity.results`, and
the existing `guardian.effect` adapter. There are no wildcard names. Names
contain at most 192 ASCII letters, digits or `_./:-`. Definitions allow at most
256 capability entries and 1024 distinct operation/name pairs; duplicate pairs
are rejected. Only `activity.xp` accepts an `amount`, which must be an actual
integer within the declared inclusive bounds and the global 1..250 combat
policy ceiling. Other fields and unknown operation types are rejected.

## Persistence and boundaries

Each event atomically commits the new state, its deduplication ID and generated
commands. Commands retain deterministic IDs `<event ID>/<command ordinal>`.
A failed handler, invalid command, deadline or store revision conflict commits
none of the event's state or commands. Existing limits remain: 100 ms execution,
128 stack frames, 16 emitted commands per event, and 1 MiB serialized state/outbox. Timers are validated adapter events; the runtime
does not add wall-clock mission progress or hidden JavaScript timers.

Deduplication IDs live in `game_event_receipts`, outside the bounded mission
snapshot. The snapshot retains a small recent-ID cache, but older events remain
idempotent across restart. Legacy snapshot histories migrate atomically on the
next successful save. Offline DB copies preserve these receipts.

The snapshot persists both the source hash and a canonical capability hash.
Reordering or regrouping identical grants preserves the capability hash.
Changing names, types or bounds requires a fresh instance or explicit external
migration. Mutating the caller's definition cannot change a running instance.
`Reload` replaces the script only; it does not grant additional capabilities.
Opening a saved instance after a source-only deployment now invokes the same
validated reload path and persists the new script hash. Owner, activity and
capability identity must still match; state, event deduplication and pending
outbox commands survive. Invalid scripts leave the stored instance untouched.
Changes to state interpretation still require an explicit migration; this is
not an automatic state-schema converter.
Restored pending commands are checked against the current definition before
they can be delivered. Legacy built-in snapshots without a capability hash are
accepted only through `Open`, with matching source/identity and valid pending
commands, and acquire the hash on the next commit. `OpenDefinition` does not
silently adopt such snapshots.

Outbox delivery is at least once. Adapters must project idempotent state, and
reward changes require their existing transactional award receipts. Capability
checks do not make a non-idempotent adapter safe. Mission scripts should also
guard semantic transitions in durable `ctx.state`; transport event deduplication
alone cannot prevent equivalent reports with different IDs.

## Package sensor names

A mission command name is an adapter operation identifier, not a globally
unique package sensor key. Package bindings must retain activity, scenario
state, placement and the active scene/lifetime. Registry keys can select
different objects in different scenes. Resolve a named operation only after
checking current scene ownership and lifetime, and preserve encounter state
across unload/reload. Re-entering a bubble must project retained state rather
than reapply first-visit defaults.

This runtime does not infer squad AI objectives, activation generations,
sequence acknowledgments or cinematic parameters from authored names. Typed
sensor operations need explicit adapter semantics before being added to the
closed command vocabulary. See [package-sensor-state.md](package-sensor-state.md)
for the established catalog meanings and remaining protocol work.

Validation: `go test ./v2/internal/game ./v2/internal/bap` exercises existing
missions and declarative commands, persistence/retry, capability versioning,
cross-mission isolation, strict amounts, malformed commands and atomic rollback.

Embedded catalogs are discovered by `content/*_sensor_catalog.json`.
`packageScene.sensorNamed` resolves an exact registry/name/family within the
selected scenario state; missing or ambiguous matches fail. Initial-state
annotations use `buildNamedPackageSceneInitial`, which validates schema types
and gives retained instance records precedence over first-visit defaults.
This helper initializes a scene; it must not be used as a live delta writer
that resets an already-running encounter.

## Dark Within generated-path validation

October2 native J passes first HEAD TO SKYWATCH/waypoint, real arrival13
replacement to UNLOCK THE GATE, actual Ghost, stair14, owned Gotra kill,
results/two rewards and ordinary Continue to Orbit. Initial Phase3 works;
exact numeric phase/tick equivalence is not required. One real death/normal
respawn preserved enter_hive/Ghost without false completion. Guarded player
travel and bounded vitality assistance were used; naturally charged controller
super killed Gotra. See [native proof and limits](../captures/rpcs3/analysis/20261002-native-dark-j/README.md).

The successful fixture reconstructs earlier client-visible equipped/talent/history
state through normal owned DB inputs; it does not restore destination-selected
capture inventory policy. Its inherited level/XP inconsistency and intentionally
reduced backpack are explicit. Before other mission runs, independently preflight
published equipment, selected ability/talents and availability, then inspect
required trigger enables/bindings and initial objectives. Prior raw scene mismatch
reports and directly injected named-effect tests do not establish actual gate
behavior. Reset-only records cannot be presumed equivalent to required enable
authority merely because native constructors provide defaults.

## Adding the next mission

Start with [static encounter reconstruction](static-encounter-reconstruction.md):
join scoped sensors to geometry, entity components and supported native patterns,
then implement and exercise the full server progression offline before targeted
native checks. It also documents map-derived approach coordinates, so repeated
object placements need not be rediscovered through visual navigation.

Use a walkthrough to establish the expected route and objective order, then
bind each step to package names and owned client observations. The guide is
not evidence for wire values, desired squad populations, timers or checkpoint
policy. Record those separately as capture-supported annotations or explicitly
unverified choices. Restoration and Warmind show that names locate the right
objects, but object arguments, player interaction tokens, scan releases and
squad member counts need additional evidence.

Implement the adapter in an isolated worktree with one owner for its emulator,
server, database and network endpoints. Use coherent character level/XP and
identity baselines; a selectable Director card is a separate setup check from
mission behavior. Keep a persistent visual driver session, deterministic menu
inputs, and measured player-only relocation routes. Check both PPU and SPU LLVM
in the running emulator configuration. Do not change another owner's process
or live binary when integrating shared code; start a fresh trial between builds.

Validate each boundary independently: current bubble/generation, completed
initialization acknowledgments, actual entry incident, emitted encounter
command, visible actors, owned kill reports, and current squad clear state.
An empty room or a clear report alone does not prove a won encounter. Death can
cause late active reports followed by cleanup clears. Persisted sequence and
phase gates must distinguish that from normal combat; checkpoint recovery is
an additional behavior to implement and test, not implied by a respawn.

Mission policy can set durable `checkpointRequired` when an encounter has
entered a terminal wipe. The shared checkpoint controller then retains the
unload/rejoin continuation across individual resurrection. The mission must
also reject ordinary resume while the flag is set and clear it only when its
checkpoint retry is accepted. Transport replacement is a separate lifetime:
native observation sequences can restart without a new encounter attempt,
so reset observation witnesses and receipt namespaces without erasing earned
progress. Crota's reconnect tests and captured AF/AH/AJ sequence resets cover
this distinction.

For completion, reconcile combat XP, mission XP and quest XP separately against
database receipts and outgoing sparse state. Check the results screen's owned
statistics, the actual Continue request, delivery of the same pending reward
identities, and return to Orbit. A generated-initialization comparison needs a
fresh clone of the same starting profile and the same encounter route. Report
which local records were generated, which globals and later effects remain
capture-backed, and which outcomes were actually observed. A successful solo
first visit does not establish revisits, wipe recovery or fireteam replication.

## Shared protocol declarations

`bap/activity_definitions.go` joins Director identities to routing, global and
resource metadata, completion policy and bounded metric labels. The investment
reward catalog owns reward amounts and supported quest-objective bindings;
`game.BuiltinDefinition` owns executable mission definitions.

Initial and runtime actor/squad records use the same authority encoders. All
sensor lists use `SensorStreamHeader` and `marshalSensorStream`, including
ownership-bearing Tower messages and checkpoint clock/start updates. Late
Devils' Lair byte adapters now select typed commands from the same policy as
runtime projection. Authored objective names supply phase identity.

The `*_effect_commands.go` and `*_scene_commands.go` files are the editable
typed mission policy, not generated wire-payload files. They contain authored
names and controller values; live application supplies identities, clocks,
generations and spawn seeds. Regenerating them wholesale from traffic would
restore captured lifecycle values and overwrite later policy fixes. Capture
row mappings remain in the evidence tests, and `tools/audit_command_publication.py`
and `tools/audit_mission_stages.py` compare wire/retained-state behavior.
No additional duplicate catalog or source generator is required to serialize
these ordinary Go declarations.

Schema `8080279a` arguments retain native-offset unknown names
(`Unknown00` through `Unknown20`) for the three integer/integer/float triples.
The descriptor at `0x011787cc` establishes offsets and types, not application
semantics; the bounded consumer findings are recorded in
`progress_logs/2026-09-17-mission-effect-followup-audit.md`. Legacy JSON field
labels remain compatible with existing startup content. Guardian tag 658's
10 XP and Restoration/Warmind's 20 XP are separately capture-confirmed policies.
Strikes do not inherit Dark Within's estimates; their existing script policy
still grants completion XP rather than per-kill XP.
