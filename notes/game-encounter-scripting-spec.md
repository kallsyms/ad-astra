# Game Encounter Scripting Spec

Last updated: 2026-09-10

This spec proposes the gameplay/encounter logic layer for the v2 Go server.
The goal is to make Destiny 1 missions, strikes, patrol events, arenas, and
raid-style mechanics easy to recreate without hardcoding every mission in Go
or exposing packet bytes to mission authors.

No blocking questions came up during research. The recommendations below assume
that the first practical targets are solo/co-op PvE activities, with Tower and
inventory state remaining useful protocol milestones but not the final
encounter-authoring model.

## Implemented first slice (September 10)

`v2/internal/game` now embeds a goja JavaScript mission script. The rest of this
June design remains a proposal, not an inventory of available APIs.

- A Restoration launch creates one Go activity instance shared by its primary
  and secondary BAP connections. A new launch retires the old instance; old
  sockets retain their original binding. Role/resume admission for a third host
  or reconnect is still explicitly unsupported.
- Scripts return a binder `(function(ctx) { ... })`, register synchronous
  `ctx.on(name, handler)` handlers, keep JSON data in `ctx.state`, and call
  `ctx.emit(type, {id: objective})`. The first supported commands are
  `objective.complete/crash_site` and `objective.activate/access_cosmodrome_network`.
- Go serializes events, validates decoded client evidence, and projects the
  named commands to capture-backed authoritative sensor state. JavaScript has
  no network, filesystem, raw packet writer, inventory grant or enemy-spawn API.
- SQLite `game_instances` holds versioned state, seen event identities and the
  pending command outbox. `game_events` appends each committed event. State and
  event/outbox commit in one revision-checked transaction. Failed delivery keeps
  the command pending; delivery is at least once, not exactly once.
- The VM is retained during an instance. Only `ctx.state` is durable: closure
  variables are not restored. `Open` can recover a known instance ID; `Reload`
  replaces handlers while retaining state. Automatic network reconnect/process
  restart admission is not implemented.
- Live script hot reload is development-only and off by default. With
  `d1-v2-server serve -allow-hot-reload`, changes under `-scripts-dir`, SIGHUP
  and `POST /Sandbox/reload_scripts` reload every active instance, across all
  accounts. Without the flag, `-scripts-dir` is only read at startup, SIGHUP
  terminates the server and the Sandbox route returns 404.
- Scripts have a 100 ms execution deadline, bounded call stack, deterministic
  time/random sources and validated commands. This is for trusted repo scripts,
  not a memory-isolated sandbox for arbitrary uploaded JavaScript.

The first script correlates the decoded ship sensor with incident IDs 2934 and
2805 in either order. Their event-specific payload fields still lack names.
It advances only from `crash_site`, and duplicates cannot reissue progression.
The next objective is currently projected immediately after that correlation;
retail dialogue timing and scan-completion scheduling remain to be modeled.
There are no TS compilation, promises/coroutines, tick scheduler, spawn groups,
combat, rewards, checkpoint migration or multiplayer authority APIs yet.

## Summary Decision

Build a Go-owned activity runtime with hot-swappable TypeScript/JavaScript
encounter scripts.

- Go owns authoritative state, persistence, networking, packet projection,
  timers, and deterministic execution order.
- Scripts describe mission flow with event handlers, waitable events, timers,
  objectives, spawn groups, and encounter phases.
- Scripts never emit raw BAP frames directly. They call semantic APIs such as
  `spawn.wave`, `objective.set`, `boss.lockHealthGate`, `world.pushState`,
  `inventory.grant`, or `activity.complete`.
- Protocol adapters translate client/network messages into semantic events and
  translate script commands into v2 BAP/resource/selected-account/world-state
  pushes.
- Hot swap is done by discarding/replacing script runtimes and rebinding
  handlers to existing persisted activity instances. Durable mission state
  lives in Go/SQLite, not in JavaScript heap objects.

The authoring model should be hybrid:

- Event-driven by default: handlers bind to things like interaction started,
  enemies killed, boss damaged, player entering a volume, team wiped, timer
  expired, client state refresh, or debug event.
- Coroutine/flow-friendly for mission beats: `await ctx.wait.allDead(...)`,
  `await ctx.wait.interactionComplete(...)`, and `await ctx.wait.seconds(...)`
  are much easier for humans and AI than pure callback nesting.
- Tick-capable but not tick-centered: Go runs a fixed-step activity clock, but
  ordinary scripts should use timers, conditions, and events instead of doing
  work every tick.

## Research Takeaways

### Destiny encounter shape

Destiny 1 content is not one pattern. The scripting layer needs to cover:

- Story missions and strikes: linear objectives, Ghost scans/hacks, defended
  areas, wave escalation, minibosses, barrier drops, vehicle bosses, and final
  boss completion. The Devils' Lair strike transcript has a clean example:
  enter, clear refinery, deploy Ghost to hack, defeat three waves including a
  named enemy, drop the barrier, destroy a Walker, then defeat Sepiks Prime.
- Patrol/public events: shared-world events with timers, ratings, progress
  rings, enemy waves, ad-hoc participation, and rewards. Public Events rate
  performance by timer/objective completion, while Defend the Warsat requires
  players to stay near the satellite for progress and survive escalating waves.
- Arena rounds: Prison of Elders uses rounds/waves, modifiers, timed side
  objectives, and failure on team wipe or missed objective. Objectives include
  defusing mines, destroying mines, and killing an escaping target.
- Raids: synchronized actions, role assignment, relics, plate capture/defense,
  sequence puzzles, damage windows, health gates, wipe timers, secret
  activations, and checkpointed multi-encounter activities.
- Large scripted state: selected-account kind names found in this repo include
  `script_state` and `script_event`, plus membership, sensor, incident, and
  authority messages. That strongly suggests the real client has a mission or
  activity script state channel that v2 should eventually project, not bypass.

Concrete mechanics from research that must be first-class:

- Protected capture/hold zones: Vault of Glass opens with three Sync Plates
  that must be activated and protected simultaneously; Praetorians can retake
  plates and reverse spire progress.
- Timed sequence and simultaneous deposits: King's Fall starts with paired
  relic pickups and deposits into statues in sequence. Deposits must happen
  close together, and slow failure can regress progress.
- Ordered target/symbol mechanics: Vault of Glass Oracles and many raid
  variants need ordered or repeated target patterns with fail conditions.
- Boss shield gates and damage windows: Crota's shield is dropped by weapon
  damage, then health is vulnerable only to a sword for a short window; failure
  to handle Oversoul wipes the team. Wrath of the Machine uses synchronized
  SIVA charge throws to drop Vosik's shield and clean rooms to survive wipe
  attacks.
- Role assignment and handoff: Wrath's Aksis assigns random empowered players
  who must cover lanes/teleport points; the Siege Engine asks players to carry
  parts, drop them after a timer, and swap carriers while under attack.
- Activity modifiers: Nightfall/PoE-style modifiers and difficulty variants
  change damage pressure, revives, timers, shield behavior, objectives, and
  rewards without rewriting the whole encounter.

### Other server scripting patterns

Useful patterns to borrow:

- World of Warcraft private-server scripting commonly exposes event hooks over
  creatures, players, game objects, maps, and spells. Eluna's Lua model is the
  closest philosophical match: scripts register functions for hooks and the
  server calls them when events occur.
- TrinityCore/AzerothCore SmartAI shows that many MMO behaviors are
  event-action lists with phases, targets, chance, flags, and actionlists.
  This is valuable as an internal representation and editor/debug format, but
  the user-facing authoring layer should not be a database DSL.
- Bukkit/Paper plugins use listener registration for game events and a
  scheduler for delayed/repeating work. This maps well to `ctx.on(...)`,
  `ctx.once(...)`, `ctx.wait(...)`, and `ctx.timer.every(...)`.
- Bukkit's separation of listener callbacks from scheduler jobs is a good
  caution: callbacks should react quickly and schedule durable work rather than
  block the server loop.
- Go plugins are not a good hot-swap mechanism here. The standard library
  plugin package says a plugin initializes once and cannot be closed, and has
  portability and race-detector caveats. That is a poor fit for fast iteration
  on live activity instances.

### Bungie-specific inspiration

Bungie talks do not expose a public Destiny 1 mission scripting API, but they
do point to useful design constraints:

- "Shared World Shooter: Destiny's Networked Mission Architecture" explicitly
  calls out simultaneous networked experiences, overlapping responsibilities,
  host handoff, disconnects, and the consequences for mission scripting and
  gameplay simulation. The local server should keep activity instances above
  individual TCP sessions.
- "Walking, Talking, and Projectiles" describes a Destiny 2 Scene Editor used
  to coordinate AI movement/behavior for in-action story moments. That argues
  for a beat/scene API in addition to low-level events.
- "Multithreading the Entire Destiny Engine" describes a job graph and runtime
  validation of data lifecycles. For this server, the equivalent principle is:
  scripts run at controlled safe points, mutate through commands, and Go
  validates state transitions.
- "Lessons from the Core Engine Architecture of Destiny" emphasizes data
  lifetime, object system design, and source layering. v2 should preserve a
  strict layer boundary: scripts talk to semantic activity APIs, not to BAP
  packet structs.
- "1000 Hours of Difficulty" discusses systemic difficulty categories and
  modifiers. Encounter definitions should include modifiers as data overlays,
  not copy-pasted scripts per difficulty.

## Language Recommendation

Use TypeScript authored by humans/AI, compiled to JavaScript and run in an
embedded Go JS VM.

Recommended implementation path:

- Use `goja` as the first embedded JS engine. It is pure Go, fits the existing
  Go server, avoids cgo, and supports discarding/replacing runtimes for reload.
- Keep the runtime API Node-free. Scripts get a `d1` host module, not `fs`,
  `net`, or process APIs.
- Author in TypeScript for type checking and AI assistance. Compile to a JS
  target supported by the runtime. Generate `d1.d.ts` from Go API metadata.
- If async/await support becomes awkward in embedded JS, compile async flows to
  generator-based coroutines controlled by the Go scheduler. Do not expose real
  wall-clock timers from JS.

Why not Python first:

- Python is excellent for AI authoring, but embedding CPython in Go adds cgo,
  GIL behavior, packaging issues, and a much larger host surface to sandbox.
- A sidecar Python worker over RPC can work later, but it complicates hot swap,
  latency, and deterministic replay before the protocol layer is mature.

Why not Lua first:

- Lua is proven in games and can be a fallback, especially if JS becomes
  painful. But TypeScript gives better editor/AI affordances and typed API
  generation for this repo.

Why not Starlark first:

- Starlark is excellent for deterministic configuration and could be useful for
  manifests or modifiers. But it is intentionally more limited and would feel
  closer to a custom configuration language than a mission scripting language.

Why not Go hot modules:

- Go plugins cannot be unloaded, are initialized only once, and create
  deployment/toolchain coupling. That prevents the "edit logic and rebind to
  a live world" workflow the user wants.

## Architectural Overview

Add a new package tree:

```text
v2/internal/game/
  runtime.go        Activity runtime, tick loop, event bus
  activity.go       ActivityInstance, Encounter, Phase, Objective models
  commands.go       Semantic commands emitted by scripts
  events.go         Typed events published by protocol/world/debug adapters
  script.go         ScriptEngine interface and JS implementation
  scheduler.go      Deterministic timers, waiters, and coroutine resumption
  store.go          Encounter/activity persistence helpers
  api/              Host API exposed to scripts and generated d.ts
```

The existing v2 packages remain protocol and state adapters:

- `v2/internal/bap`: decode/encode BAP, selected-account, generated tokens,
  resource lists, app wrappers, session registry, outbound queues.
- `v2/internal/stun`: STUN/NAT/world UDP. Eventually emits world/combat events
  when packet formats are understood.
- `v2/internal/db`: account, character, item, activity session, and new
  encounter tables.
- `v2/internal/debugapi`: debugging, event injection, reload endpoint, script
  state inspection.

The runtime loop:

1. A protocol adapter receives a client event, debug event, decoded world event,
   or timer tick.
2. Adapter maps it to a `game.Event` and publishes it to the relevant
   `ActivityInstance`.
3. The instance runs matching script handlers at a controlled safe point.
4. Handlers update durable activity state and emit semantic `game.Command`s.
5. A Go command sink validates commands and projects them to DB writes,
   BAP/resource pushes, selected-account rows, activity-state messages, app
   wrappers, or trace events.
6. Outbound protocol writes continue through existing v2 session queues.

## Core Concepts

### ActivityInstance

A live mission/strike/raid/patrol event attempt.

Fields:

- `id`
- `activity_id`, for example `strike.devils_lair`
- `script_id` and `script_version`
- `account_id`, `fireteam_id`, optional `character_id`
- `seed`, deterministic RNG seed
- `checkpoint`
- `phase`
- `status`: `starting`, `running`, `completed`, `failed`, `abandoned`
- attached BAP/world sessions

Scripts bind to an activity instance, not a TCP connection. If main BAP,
activity BAP, or world UDP reconnects, the instance remains.

### Encounter

A named section inside an activity, such as `refinery_hack`, `walker`,
`sepiks`, `lamps`, `bridge`, `templar`, or `oryx`.

Encounters own:

- objectives
- spawn groups
- encounter-local state
- phase transitions
- checkpoints
- failure/retry policy

### Entity

A semantic runtime object. It can be an enemy, boss, player, relic, pickup,
door, plate, terminal, hazard, projectile source, world object, or invisible
trigger.

The server may not be able to spawn every real client-side object initially.
The API should still model entities semantically so fixtures, debug injectors,
and future world packet projection can converge on the same model.

### Objective

A visible or logical task: kill, defend, scan, deposit, hold, survive, escort,
damage, activate, sequence, puzzle, or complete activity.

Objectives can have progress, timers, ratings, and failure behavior.

### Command

A validated semantic output from script to server:

- spawn/despawn enemies or objects
- set objective text/progress/state
- set encounter phase/checkpoint
- start/stop timers
- lock/unlock boss damage
- apply invulnerability/shield/buff/debuff
- grant/equip/move item
- push activity/world/selected-account state
- play dialogue/VO/subtitle/sound cue if supported later
- open/close doors/barriers/portals
- complete/fail activity

Commands are serializable and traceable. No command should require a JS heap
object to remain alive.

## Event Model

Events are typed and routed by instance, then optionally filtered by tags,
entity IDs, objective IDs, player IDs, phase, or volume.

Initial event set:

```text
activity.loaded
activity.started
activity.completed
activity.failed
activity.checkpoint_loaded

session.main_attached
session.activity_attached
session.world_attached
session.detached

player.joined
player.left
player.died
player.revived
team.wipe

entity.spawned
entity.damaged
entity.health_below
entity.killed
entity.despawned

boss.health_gate_reached
boss.damage_window_opened
boss.damage_window_closed

interaction.available
interaction.started
interaction.progress
interaction.cancelled
interaction.completed

volume.entered
volume.exited
plate.captured
plate.contested
plate.lost

pickup.acquired
pickup.dropped
pickup.deposited

objective.started
objective.progress
objective.completed
objective.failed

timer.fired
timer.cancelled

selected_account.request
selected_account.script_state
selected_account.script_event
world.packet
debug.event
```

Binding shape:

```ts
ctx.on("entity.killed", { tag: "refinery.wave1" }, event => {
  ctx.counter("wave1Kills").add(1);
});

ctx.once("interaction.completed", { id: "mesh_generator_scan" }, event => {
  ctx.phase.set("refinery_wave_2");
});

await ctx.wait.allDead({ tag: "refinery.wave3" });
```

Handlers return quickly. Long flows use `await` waiters or schedule timers.

## Tick Model

Go runs a fixed-step activity clock. A good initial value is 10 Hz for mission
logic. If world UDP/combat simulation later requires faster cadence, keep that
as a lower-level subsystem and publish semantic events upward.

Rules:

- Scripts do not receive `onTick` by default.
- Timers use simulation time, not wall clock.
- Time can pause during hot reload or debugger breakpoints if the instance is
  marked paused.
- Repeating timers are durable and identified by stable names.
- `onTick` exists only for rare low-cost cases and must declare a period:

```ts
ctx.every("hazard_tick", { ms: 500 }, () => {
  ctx.damage.playersInVolume("fire_floor", 10);
});
```

## Script Authoring API

Example file layout:

```text
v2/scripts/activities/
  strike.devils_lair/
    activity.json
    index.ts
    encounters/refinery.ts
    encounters/walker.ts
    encounters/sepiks.ts
```

`activity.json` is data, not a custom language:

```json
{
  "id": "strike.devils_lair",
  "name": "The Devils' Lair",
  "version": 1,
  "players": { "min": 1, "max": 3 },
  "checkpoints": ["start", "refinery", "walker", "sepiks"],
  "modifiers": ["heroic", "nightfall"],
  "script": "index.js"
}
```

`index.ts`:

```ts
import { activity } from "d1";

export default activity({
  id: "strike.devils_lair",
  version: 1,

  async start(ctx) {
    await ctx.encounter.run("refinery_hack");
    await ctx.encounter.run("walker");
    await ctx.encounter.run("sepiks");
    await ctx.activity.complete({ rating: "gold" });
  }
});
```

A defended Ghost hack:

```ts
export async function refineryHack(ctx: EncounterContext) {
  ctx.checkpoint.set("refinery");
  ctx.objective.set("hack", {
    kind: "defend_scan",
    text: "Hack the Mesh Generator",
    progress: 0
  });

  const scan = ctx.interaction.startHoldProgress("mesh_generator_scan", {
    volume: "mesh_generator",
    durationSeconds: 45,
    progressScalesWithPlayers: true,
    pauseWhenNoPlayersInVolume: true
  });

  ctx.spawn.wave("refinery.wave1", [
    { archetype: "fallen.dreg", count: 8, at: "refinery.left" },
    { archetype: "fallen.vandal", count: 3, at: "refinery.right" }
  ]);
  await ctx.wait.allDead({ tag: "refinery.wave1" });

  ctx.spawn.wave("refinery.wave2", [
    { archetype: "hive.thrall", count: 14, at: "tunnel" },
    { archetype: "hive.knight", count: 2, at: "tunnel" }
  ]);

  await ctx.wait.progressAtLeast(scan, 50);
  ctx.spawn.named("naksis", {
    archetype: "fallen.captain.major",
    name: "Naksis, Devil Baron",
    at: "refinery.center",
    tags: ["refinery.wave3", "barrier_key"]
  });

  await ctx.wait.all([
    ctx.wait.interactionComplete(scan),
    ctx.wait.killed({ id: "naksis" })
  ]);

  ctx.objective.complete("hack");
  ctx.world.openBarrier("refinery_exit");
}
```

A health-gated boss:

```ts
export async function crotaStyleBoss(ctx: EncounterContext) {
  const boss = ctx.boss.spawn("crota", {
    archetype: "hive.crota",
    at: "oversoul_throne",
    health: 100
  });

  for (const gate of [75, 50, 25]) {
    await ctx.wait.healthBelow(boss, gate);
    ctx.boss.lockDamage(boss);
    ctx.spawn.named(`swordbearer_${gate}`, {
      archetype: "hive.swordbearer",
      at: "lower_arena",
      drops: [{ id: `cleaver_${gate}`, kind: "relic.hive_cleaver" }]
    });
    const relic = await ctx.wait.pickup({ kind: "relic.hive_cleaver" });
    await ctx.boss.openDamageWindow(boss, {
      durationSeconds: 5,
      requiredDamageSource: relic.id
    });
    ctx.boss.unlockDamage(boss);
  }

  await ctx.wait.killed(boss);
  ctx.activity.complete();
}
```

A sequence puzzle:

```ts
export async function kingsFallStatues(ctx: EncounterContext) {
  const sequence = ctx.sequence.create("statues", {
    steps: ["s1", "s2", "s3", "s4", "s5", "s6"],
    regressOnTimeout: true,
    stepTimeoutSeconds: 60
  });

  for await (const step of sequence) {
    const relics = ctx.pickups.spawnPair(`relics_${step.id}`, {
      left: `relic_left_${step.index}`,
      right: `relic_right_${step.index}`
    });
    await ctx.wait.depositedTogether(relics, {
      target: step.id,
      withinSeconds: 3
    });
    sequence.advance();
  }

  ctx.world.openPortal("court_portal");
}
```

A Warsat-style public event:

```ts
export async function warsat(ctx: EncounterContext) {
  ctx.objective.set("warsat", {
    kind: "hold_progress",
    text: "Defend the Warsat",
    progress: 0,
    timeLimitSeconds: 300
  });

  const hold = ctx.objective.holdVolume("warsat", {
    volume: "warsat_ring",
    progressPerSecond: players => [0, 1.0, 1.6, 2.0][Math.min(players, 3)]
  });

  ctx.every("warsat_waves", { seconds: 30 }, () => {
    const progress = ctx.objective.progress("warsat");
    ctx.spawn.wave(`warsat_${progress}`, ctx.tables.waveForProgress(progress));
  });

  const result = await ctx.wait.race({
    complete: ctx.wait.objectiveComplete("warsat"),
    timeout: ctx.wait.objectiveFailed("warsat")
  });

  ctx.activity.complete({ rating: result.complete ? "gold" : "bronze" });
}
```

## Runtime State And Hot Swap

JavaScript state is disposable. Durable state belongs to Go/SQLite.

Add tables:

```sql
CREATE TABLE activity_instances (
  id TEXT PRIMARY KEY,
  activity_id TEXT NOT NULL,
  script_id TEXT NOT NULL,
  script_version INTEGER NOT NULL,
  account_id TEXT NOT NULL,
  fireteam_id TEXT NOT NULL DEFAULT '',
  character_id TEXT NOT NULL DEFAULT '',
  seed INTEGER NOT NULL,
  checkpoint TEXT NOT NULL DEFAULT '',
  phase TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);

CREATE TABLE encounter_state (
  instance_id TEXT NOT NULL REFERENCES activity_instances(id) ON DELETE CASCADE,
  key TEXT NOT NULL,
  value_json TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  PRIMARY KEY(instance_id, key)
);

CREATE TABLE encounter_timers (
  instance_id TEXT NOT NULL REFERENCES activity_instances(id) ON DELETE CASCADE,
  timer_id TEXT NOT NULL,
  due_tick INTEGER NOT NULL,
  repeat_ticks INTEGER NOT NULL DEFAULT 0,
  event_json TEXT NOT NULL DEFAULT '{}',
  PRIMARY KEY(instance_id, timer_id)
);

CREATE TABLE encounter_entities (
  instance_id TEXT NOT NULL REFERENCES activity_instances(id) ON DELETE CASCADE,
  entity_id TEXT NOT NULL,
  archetype TEXT NOT NULL,
  tags_json TEXT NOT NULL DEFAULT '[]',
  state TEXT NOT NULL DEFAULT 'alive',
  health INTEGER NOT NULL DEFAULT 0,
  shield INTEGER NOT NULL DEFAULT 0,
  position_json TEXT NOT NULL DEFAULT '{}',
  owner_player_id TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  PRIMARY KEY(instance_id, entity_id)
);

CREATE TABLE encounter_event_log (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  instance_id TEXT NOT NULL,
  tick INTEGER NOT NULL,
  type TEXT NOT NULL,
  payload_json TEXT NOT NULL,
  created_at TEXT NOT NULL
);

CREATE TABLE script_versions (
  script_id TEXT NOT NULL,
  version INTEGER NOT NULL,
  source_hash TEXT NOT NULL,
  compiled_hash TEXT NOT NULL,
  api_version INTEGER NOT NULL,
  loaded_at TEXT NOT NULL,
  PRIMARY KEY(script_id, version)
);
```

Also add `activity_instance_id` to v2 `activity_sessions` once the runtime
exists. Until then, a runtime can map sessions to instances in memory and
persist through `encounter_state`.

Hot reload protocol:

1. File watcher or `POST /debug/scripts/reload` detects changed script bundle.
2. Compile/check TypeScript and load a new `ScriptBundle`.
3. Validate exported activity ID and API version.
4. For each running `ActivityInstance` using that activity:
   - pause dispatch at a safe point;
   - call optional `migrate(ctx, fromVersion, toVersion)` against durable
     state;
   - discard old JS VM;
   - create a new JS VM and call `bind(ctx)`/`resume(ctx)`;
   - rebuild waiters/timers from durable `encounter_timers` and state keys;
   - resume dispatch.
5. Trace `script_reload` with old/new hashes and migration result.

Design requirements for scripts:

- Every durable waiter/timer needs a stable ID.
- Long-lived flows should checkpoint state before waiting.
- Handler subscriptions are rebuilt from code on reload. Do not persist raw
  function names as the source of truth.
- If a script version lacks a migration function, reload is allowed only when
  its declared `stateSchemaVersion` is unchanged.

## Go Interfaces

Core runtime:

```go
type Runtime struct {
    Store       *db.Store
    Scripts     ScriptEngine
    CommandSink CommandSink
    Clock       Clock
}

type Event struct {
    InstanceID string
    Type       string
    Tick       uint64
    EntityID   string
    PlayerID   string
    Tags       []string
    Payload    json.RawMessage
}

type Command struct {
    InstanceID string
    Type       string
    Payload    json.RawMessage
}

type CommandSink interface {
    ApplyGameCommand(context.Context, Command) error
}

type ScriptEngine interface {
    LoadBundle(context.Context, ScriptBundle) (*LoadedScript, error)
    Bind(context.Context, *ActivityInstance, *LoadedScript) error
    Dispatch(context.Context, Event) ([]Command, error)
    Reload(context.Context, ScriptBundle) error
}
```

BAP integration points:

- `handleSelectedAccount`: after parsing a selected-account request, publish
  `selected_account.request`. As `script_state` (`0x26`) and `script_event`
  (`0x27`) are decoded, publish those as first-class events.
- `handleGenerated`: publish generated-token events for character selection,
  item equip, item transfer, and create-character. Existing DB mutations remain
  Go-owned.
- `handleActivityStateReport`: attach or update an `ActivityInstance`, then
  publish activity/world state.
- `dispatchDebugEvent`: forward `debug.event` into runtime before or after
  existing packet injection, depending on event type.
- `sendEncrypted` and `enqueueBatch`: remain the only BAP write path. The game
  command sink converts commands into these calls.

Initial `CommandSink` command mapping:

```text
spawn.wave                  trace/debug only until spawn packet path is known
entity.kill                 semantic state update, optional resource push
objective.set/progress      selected-account script_state or debug trace
activity.set_phase          DB update + trace
activity.complete           DB update + selected-account/script_state push
inventory.grant/equip/move  use existing db.Store methods + inventory push
world.activity_state        MsgActivityState 0x12d payload builder/fixture
selected_account.row        MsgSelectedAccountResp 0x09 row builder
resource.push               MsgResourceList 0x7b via projector/fixture
app.push                    ApplicationWrapper via MsgActivityHandoffStatus
```

The command set can exist before every packet projection is understood. Unknown
commands should still update semantic state and trace clearly.

## Protocol Reality And Adapter Strategy

The current v2 server is partly semantic and partly fixture-backed:

- SQLite owns accounts, characters, items, containers, equipment, activity
  sessions, app/resource sequences, and debug events.
- BAP resource projection already maps DB items into `0x7b` inventory pushes
  while preserving opaque fixture rows.
- Selected-account activity remains partly fixture-backed, with kind names and
  several typed helpers known.
- The repo notes identify selected-account kinds `0x26` and `0x27` as
  `script_state` and `script_event`. Those should be treated as likely future
  protocol endpoints for encounter state, but not hard-required before the
  scripting runtime exists.

Therefore:

- Define the gameplay API now in semantic terms.
- Implement adapters opportunistically as packet formats become known.
- Keep fixture boundaries explicit and named.
- Avoid adding mission logic directly into selected-account fixture dispatch.
  Fixture matching should remain a protocol compatibility layer, while mission
  flow lives in `v2/internal/game`.

## Difficulty, Modifiers, And Variants

Modifiers should be data overlays consumed by scripts:

```json
{
  "heroic": {
    "revives": "limited",
    "enemyHealthScale": 1.35,
    "timers": { "relicDepositWindowSeconds": 2 }
  },
  "nightfall": {
    "teamWipeReturnsToOrbit": true,
    "burn": "arc",
    "shieldMatchRequired": true
  }
}
```

Scripts read:

```ts
const depositWindow = ctx.mod.number("timers.relicDepositWindowSeconds", 3);
```

This supports normal/heroic/weekly-featured challenge variants without copying
whole encounter scripts.

## Determinism And Replay

Every activity instance should be replayable from:

- script version/hash
- DB seed state
- deterministic RNG seed
- ordered input event log
- debug events
- protocol trace correlation IDs

Rules:

- No `Math.random`; scripts call `ctx.random`.
- No wall clock; scripts call `ctx.time`.
- No direct goroutines/threads from scripts.
- Host APIs are transactional where possible.
- Commands and events are JSON-serializable.
- Every script handler has a CPU deadline. Infinite loops are interrupted and
  fail the handler without killing the server.

Testing modes:

- Headless script unit tests: feed semantic events, assert emitted commands.
- Protocol adapter tests: feed selected BAP/debug events, assert semantic
  events.
- Golden mission tests: replay a saved event log through a script and compare
  command log.
- RPCS3 smoke tests: use existing YAML flows and traces to verify client state.

## AI Authoring Requirements

Make scripts easy for AI by providing:

- Small, stable TypeScript API surface.
- Generated `d1.d.ts`.
- Example activity scripts for story, strike, public event, and raid puzzle.
- JSON schemas for `activity.json`, spawn tables, modifiers, and encounters.
- A dry-run validator: `go run ./v2/cmd/d1-v2-server scripts validate`.
- A simulation harness: `go run ./v2/cmd/d1-v2-server scripts test
  v2/scripts/activities/strike.devils_lair --event-log path.jsonl`.

Good AI-facing constraints:

- Prefer `ctx.wait.*` and `ctx.spawn.*` helpers over manual timers and counters.
- Use tags consistently.
- Keep encounter files small.
- Use named timers, objectives, and phases.
- Do not expose raw packet IDs in the normal script API.

## First Implementation Milestones

1. Add `v2/internal/game` with pure-Go activity instances, event bus, command
   sink interface, deterministic timers, and DB tables. No JS yet.
2. Add a Go-scripted test activity that models Warsat or Devils' Lair refinery
   with semantic events and commands. Verify in unit tests and debug API.
3. Add JS/TypeScript engine, generated `d1.d.ts`, and script validation.
4. Add hot reload for a running debug-only activity instance.
5. Wire existing debug events into game events and convert game commands back
   through existing debug/BAP dispatch paths.
6. Wire BAP generated-token, selected-account, and activity-state handlers into
   the runtime without changing current fixture decisions.
7. Implement the first real authored activity:
   - Recommended first: Defend the Warsat, because it exercises hold progress,
     waves, timers, ratings, and public-event style completion with minimal
     boss/raid complexity.
   - Recommended second: Devils' Lair refinery hack, because it maps cleanly to
     the existing strike transcript and teaches wave gates plus a barrier.
8. As selected-account `script_state`/`script_event` and world UDP semantics
   become clearer, replace debug-only projections with client-visible state
   updates.

## Open Decisions

These are not blockers:

- First authored activity target: Warsat is mechanically simplest; Devils'
  Lair refinery is more iconic and more directly mission-like.
- JS engine choice: start with goja. Keep `ScriptEngine` abstract enough to
  swap to another JS engine, Lua, or sidecar Python if needed.
- TypeScript build strategy: start with a simple external `tsc`/`esbuild`
  command for dev, then embed or vendor only if the workflow proves useful.
- Combat authority: until world combat packets are decoded, combat events can
  come from debug injection, trace replay, or selected-account/script-event
  discoveries. The script API should not change when real combat events arrive.

## References

Destiny encounter examples:

- [The Devils' Lair strike, Destinypedia](https://www.destinypedia.com/The_Devils%27_Lair_%28strike%29)
- [Story Mission, Destiny Wiki](https://destiny.fandom.com/wiki/Story_Mission)
- [Public Event, Destiny Wiki](https://destiny.fandom.com/wiki/Public_Event)
- [Warsat Down, Destinypedia](https://www.destinypedia.com/Warsat_Down)
- [Patrol, Destinypedia](https://www.destinypedia.com/Patrol)
- [Prison of Elders, Destiny Wiki](https://destiny.fandom.com/wiki/Prison_of_Elders)
- [Prison of Elders, Destinypedia](https://www.destinypedia.com/Prison_of_Elders)
- [Vault of Glass, Destiny Wiki](https://destiny.fandom.com/wiki/Vault_of_Glass)
- [King's Fall, Destiny Wiki](https://destiny.fandom.com/wiki/King%27s_Fall)
- [King's Fall, Destinypedia](https://www.destinypedia.com/King%27s_Fall)
- [Crota's End, Destiny Wiki](https://destiny.fandom.com/wiki/Crota%27s_End)
- [Wrath of the Machine, Destiny Wiki](https://destiny.fandom.com/wiki/Wrath_of_the_Machine_%28Raid%29)

Game server scripting patterns:

- [Eluna usage docs](https://github.com/ElunaLuaEngine/Eluna/blob/master/docs/USAGE.md)
- [Eluna API docs](https://elunaluaengine.github.io/)
- [AzerothCore SmartAI introduction](https://www.azerothcore.org/wiki/introduction-to-smartai)
- [TrinityCore smart_scripts docs](https://trinitycore.info/database/335/world/smart_scripts)
- [TrinityCore *_scripts docs](https://trinitycore.info/database/335/world/scripts)
- [Paper event listeners docs](https://docs.papermc.io/paper/dev/event-listeners/)
- [Bukkit scheduler docs](https://bukkit.fandom.com/wiki/Scheduler_Programming)

Language/runtime references:

- [goja README](https://github.com/dop251/goja)
- [Go plugin package docs](https://pkg.go.dev/plugin)
- [Starlark in Go language definition](https://chromium.googlesource.com/external/github.com/google/starlark-go/+/refs/heads/addressing/doc/spec.md)
- [Node.js event loop docs](https://nodejs.org/learn/asynchronous-work/event-loop-timers-and-nexttick)

Bungie talks:

- [Shared World Shooter: Destiny's Networked Mission Architecture](https://gdcvault.com/play/1022247/Shared-World-Shooter-Destiny)
- [Walking, Talking, and Projectiles: Storytelling Tools in Destiny 2](https://www.gdcvault.com/play/1025303/Walking-Talking-and-Projectiles-Storytelling)
- [Lessons from the Core Engine Architecture of Destiny](https://gdcvault.com/play/1022106/Lessons-from-the-Core-Engine)
- [Multithreading the Entire Destiny Engine](https://www.gdcvault.com/play/1022164/Multithreading-the-Entire-Destiny)
- [1000 Hours of Difficulty: How Destiny Builds Systemic Challenge](https://gdcvault.com/play/1028239/1000-Hours-of-Difficulty-How)
