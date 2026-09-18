# Mission scripts and named command capabilities

`v2/internal/game` owns serial mission state and a transactional command outbox.
Mission adapters own authenticated input, scene residency, protocol projection
and durable reward policies. A script correlates validated events and emits
named operations; it cannot emit arbitrary sensor bytes or network packets.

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
integer within the declared inclusive bounds and the existing 1..200 combat
policy ceiling. Other fields and unknown operation types are rejected.

## Persistence and boundaries

Each event atomically commits the new state, its deduplication ID and generated
commands. Commands retain deterministic IDs `<event ID>/<command ordinal>`.
A failed handler, invalid command, deadline or store revision conflict commits
none of the event's state or commands. Existing limits remain: 100 ms execution,
128 stack frames, 16 emitted commands per event, 8192 remembered events, and
1 MiB serialized state/outbox. Timers are validated adapter events; the runtime
does not add wall-clock mission progress or hidden JavaScript timers.

The snapshot persists both the source hash and a canonical capability hash.
Reordering or regrouping identical grants preserves the capability hash.
Changing names, types or bounds requires a fresh instance or explicit external
migration. Mutating the caller's definition cannot change a running instance.
`Reload` replaces the script only; it does not grant additional capabilities.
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
