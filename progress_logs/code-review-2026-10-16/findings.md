<!-- Static review of commit 8da295bf (all tracked Go: v2/, internal/). Line numbers refer to that commit, before the fixes recorded in progress_logs/2026-10-16-code-review-fixes.md. 28 per-chunk reviews followed by one cross-cutting review. -->

# D1 server code review — all per-chunk findings (2026-10-16)


---
<!-- files: v2/internal/bap/a_kell_rising.go .. v2/internal/bap/actor_sensed_array_test.go -->
# Chunk 00 findings

## Summary
Chunk covers three mission adapters (A Kell Rising, A Key Awaits, A Stranger's Call), account history/offer deltas, and the generic activity layer (definitions, admission, resource/lease state, gameplay clock, phase-scene/startup publication, incidents/events). The generic wire codecs (lifetime, timer, cinematic, scoreboard, incident payloads) are typed, bounds-checked, and round-trip; I found no width or offset errors in them. The main problems are structural:
- Mission files repeat the same objective/trigger/cohort/fixed-actor/performance/terminal-proof code instead of sharing it.
- The common registry `0x4786c0e0` and its fixed sensor keys are hard-coded in about 132 files.
- Generic code still carries mission-specific branches and fields (warmind, dark-within, restoration, Devil's Lair, A Kell Rising), plus an admitted "until their migration" bypass in lease validation.

There is one real error-path bug, in `selectMissionInstance`. The tests are mostly behavioural and good (whole-write retry, receipt ownership, the clock state machine). Their weak points are about 20 duplicated test-only sense encoders, SHA-pinning change detectors and leftover run-label artifacts.

## Findings

### [BUG-MED] [BUG] `selectMissionInstance` retires the old launch, then aborts on a DB error and leaks the new runtime
- Location: v2/internal/bap/activity.go:72-136
- Detail: The new instance is fully created first: `game.OpenDefinition` (persisted through `store`), the `activity.created` dispatch, `initializeMissionGroup`, the metrics "created" event and the slog line. After that, the old instance is mutated under `old.mu`: `old.checkpoint.cancel()`, `old.cancelMissionDeadline()`, `old.retired = true`, `old.leaveMissionGroup()`. Only then is `Store.DepartGameParticipant` called. If that call fails (line 124), the function returns the error, and:
  - `s.activity` still points at the old, now-retired instance with its checkpoint and deadline cancelled, so `input()` returns nil for everything (activity.go:251) until a retry.
  - `next` is dropped even though its game row and "created" metric were already emitted. The orphaned runtime is persisted with the owner as participant.
- Evidence: The early returns at lines 125-127 come after `old.retired = true` at line 119. `s.activity = next` happens only at line 133.
- Suggested fix: Call `DepartGameParticipant` before mutating `old`, or treat the depart as best-effort and always publish `next`. On failure after creating `next`, retire or depart `next` as well.
- Confidence: likely (this is a DB-error path; the trace is straightforward)

### [HIGH] [DUPLICATION] Per-mission files copy the same projection machinery with different constants
- Location / twins:
  - Objective activation (iterate the table, set `Phase = 3` plus a waypoint on the selected entry, prefix a lifetime command): a_kell_rising.go:177-200 ≈ queens_ransom.go:~185-209. The same `state.Phase = 3` pattern appears in 35 non-test mission files (`grep -l "state.Phase = 3"`), including a_strangers_call.go:175-211.
  - Trigger enable list: `aKellRisingTriggerCommands` a_kell_rising.go:202-212 ≡ `queensRansomTriggerCommands` queens_ransom.go:211-222.
  - Per-group cohort with `clearedGroups` retirement: `aKellRisingCohort` a_kell_rising_population.go:89-111 ≡ `shrineOryxCohort` shrine_oryx_population.go:60-76.
  - Fixed actor squad: `aKellRisingFixed` a_kell_rising_population.go:21-45 ≡ `shrineOryxFixed` shrine_oryx_population.go:19-37. The same function shape exists in the_wakening_population.go:140 and siege_of_the_warmind_population.go:79.
  - Escape/capture performance (same epoch validation, task `0xd5b8056c`, state `0x9a5f60c9`): `aKellRisingEscape` a_kell_rising.go:214-227 ≡ `queensRansomCapture` queens_ransom.go:224-234.
  - Terminal-proof input wrappers (~180 lines each: same snapshot/ownership/eligibility/proof/dispatch scaffolding): a_kell_rising_walker_terminal.go ≈ shrine_oryx_core_terminal.go ≈ the_dreadnaught_core_terminal.go.
- Detail: Each mission re-implements table lookup, error strings and command assembly. Bug fixes in one copy will not reach the others.
- Suggested fix: Add generic helpers in the authored-strike layer:
  - `objectiveCommands(table, id, lifetimeFn, registry)`
  - `triggerCommands(table, active...)`
  - `cohortCommands(catalog, encounters, id, snapshot)`
  - `fixedActorCommands(catalog, fixedActor, retire)`
  - `ultraEscapePerformance(registry, name, snapshot)`

  Also add a parameterised terminal-proof wrapper that takes a predicate and a binding key. Mission files would then keep only their data tables.
- Confidence: confirmed

### [MED] [DUPLICATION] Common registry `0x4786c0e0` and its fixed sensor slots are scattered magic numbers
- Location:
  - Per-mission aliases: a_kell_rising.go:11, a_key_awaits.go:10, a_strangers_call.go:11 (also awoken.go:10, black_garden.go:11, buried_city.go:11 and others).
  - Literal keys: activity_admission.go:98,122; activity_gameplay_clock.go:235; activity_startup_publication.go:221.
  - Also city_arrival.go, destination_startup.go, devils_lair_*.go.
- Detail: 132 files contain the literal. `StorySensorKey{0x4786c0e0,16,3}` (lifetime), `{…,12,5}` (first player) and `{…,15,0}` (scoreboard) are repeated rather than derived from `ActivityAdmissionLayout`. The social registry `0x40aebf90` has the same problem (activity_admission.go:96,120, tower_shared_state.go:106,688, tower_core_sensors.go:62).
- Suggested fix: Add one named `gameplayCommonRegistry` and `socialCommonRegistry` constant plus layout-derived key helpers, and make mission aliases reference them.
- Confidence: confirmed

### [MED] [WORKAROUND] A Kell Rising Walker kill uses a mission-only clone of the shared destruction predicate
- Location: v2/internal/bap/a_kell_rising_walker_terminal.go:41-52, 23-39; twin v2/internal/bap/authored_strike_input.go:489-509
- Detail: The shared predicate accepts event sets {606,1385} or {606,2279[,950]}. The Walker report carries {606,2279,2684}, so a separate mission-specific predicate hard-codes those three IDs, the combatant `0xd7b4adea`, the member `0x500bb361` and tail schema `0x80803021`. The comment says "This opt-in does not widen the shared vehicle/kill predicate." The wrapper also forces ordering: it consumes the incident "before an ordinary pending write can fail", and the retirement is dispatched before the ordinary handler sees the newer actor observation.
- Root-cause question: What do event classes 950 and 2684 (and 1385) mean natively? Is 2684 a generic "vehicle/tank destroyed" class that the shared predicate should accept for any bound fixed actor with `RequireDeathWitness`?
- Evidence that would settle it: Decode the native incident class table for 950/1385/2684, or compare captures of other vehicle kills (Devil's Lair walker, Dreadnaught) to see whether 2684 recurs.
- Suggested fix: If 2684 proves generic, fold it into `authoredStrikeFixedActorDestructionReport` keyed by binding (combatant/member come from the binding, which already holds them), and delete the mission-specific predicate, proof struct and the `selectedAccountCore.aKellRisingWalkerTerminal` field (selected_account_core.go:64).
- Confidence: confirmed (structure); root cause unknown

### [MED] [INCOMPLETE] Lease validation is skipped for unleased sessions "until their migration"
- Location: v2/internal/bap/activity_service_lease.go:103-109; consumed in activity_resource_state.go:285,317-334
- Detail: `validateActivityServiceLease` returns nil whenever `!s.resourceServiceOwned` ("Mission families retain their owner until their migration."). In `observeResourceJoin`, a session that never received a service-select lease can therefore send a C03 with any token:
  - `reclaimActivityServiceLease` finds no candidate and returns nil.
  - The role falls back to `restorationSocket`-based detection (primary).
  - `main.resourceActivity.admit(...)` accepts the unverified token as the new primary admission.

  Identity is still checked against the selected account and character, so this is a consistency gap rather than cross-account exposure.
- Suggested fix: Finish the migration so that every activity stream is leased, then make an unleased C03 an error. Until then, at least log or count unleased admissions.
- Confidence: likely (traced; not reproduced)

### [MED] [INCOMPLETE] Generic activity layer hard-codes legacy missions and carries mission-specific fields
- Location:
  - activity.go:237-244 (`a.kind == "warmind"` sparrow/amplifier in `deliverMissionCommand`) and activity.go:268-282 (warmind/dark-within/restoration input branches outside `missionAdapter`).
  - Mission-specific fields in generic structs: activity.go:19,23-25,48 (`wolvesPreload`, `lastPatrolSerial`, `patrolMission`, `publicEvents`, `devilsInteraction`) and selected_account_core.go:64 (`aKellRisingWalkerTerminal`).
  - activity_phase_scene.go:36 (hard-coded `ownsPhaseScenePublication` list) and activity_phase_scene.go:79 (Devil's Lair hook `prepareDevilsLairEntryLifetime` inside generic scene preparation).
  - activity_event_inputs.go:64 (hard-coded entry-selection list).
- Detail: These missions were never moved onto `missionAdapter`, so every generic path keeps per-kind switches.
- Suggested fix: Migrate warmind, dark-within and restoration to adapters (`Input`/`Project` hooks). Express phase-scene ownership and the entry-lifetime hook as adapter capabilities, and move per-mission state into an adapter-owned `any` slot or a per-mission struct.
- Confidence: confirmed

### [MED] [INCOMPLETE] Eight activity globals are read from free-form progression JSON that nothing writes
- Location: v2/internal/bap/activity_global_variables.go:17-22, 61-79
- Detail: `CharacterActivityGlobalInputs` reads `activity_global_13bde3ae` and seven similar keys from `ProgressionJSON`. The comment says "the other eight still require explicit input until their source is understood." No production writer of these keys exists (repo grep for `activity_global_` finds only this file, tests and progress-log JSON). They can only be set by hand-editing the DB, which makes this a debug hook in a production path. The fields are named `Unknown<hash>`.
- Suggested fix: Remove the progression-key input until the source is identified, or move it behind an explicit admin/test API. Document the evidence for each key.
- Confidence: confirmed

### [LOW] [INCOMPLETE] Dead and production-unused code
- activity.go:257-260: inner `if a.game == nil { return nil }` is unreachable, because line 254 already returned for `a.game == nil`.
- activity_participation.go:29-83: `ActivityParticipationReport`, `participationField` and `DecodeActivityParticipation` have no production caller (only activity_participation_test.go). Only `writeInitialParticipation` is used (resource_state.go:92).
- The following decoders are used only by tests: `readCinematicSensorRecord` and `readActivityTimerRecord` (activity_admission_state.go:76,146), and `DecodeActivityPhaseIncident`, `DecodeActivityPlayerIncident`, `DecodeActivityResultIncident` (activity_incident.go:41,79,133). These are acceptable as test codecs, but should be noted.
- activity.go:286-300: `restorationGhostSense` lives in activity.go but is used only by restoration_mission.go:98. Move it there.
- Confidence: confirmed (grep)

### [LOW] [BYTESTREAM] Opaque hand-written bit sequences and magic field counts
- activity_participation.go:12-27: `writeInitialParticipation` emits presence bits and literal `0x3f800000` by hand. Encode it as a typed transform struct through the selected-schema descriptors that already exist.
- activity_admission_state.go:316-323: the `resetSense` branch writes `false,true,true,u5(0),u32(0)` with no named fields.
- account_history.go:27-39 and account_offers.go:26-38 are the same "26-field account delta with one populated field" builder. `26` is also repeated in import_account.go:71 and resource_state.go:187. Derive it from `selectedSchemas[SchemaAccountInvestment].Fields` and share one `buildAccountFieldDelta(field, writer)`.
- Raw selected-account row kind `2` (world state) has no `SA*` constant: activity_phase_scene.go:121 (also server.go:1668, selected_account_publication.go:741).
- The incident tag list `incidentActivityResult, 2305, 1620, 509` is duplicated at activity_event_inputs.go:314 and mission_cinematic_result.go:97 with unnamed IDs. Add a named `activityResultTags` slice.
- Unnamed variable keys `0x91d94faa`, `0x65a69a6a` (activity_definitions.go:180).
- Raw `0x2d5bb36e` at a_strangers_call.go:44 and raw `0x11fec628` at activity_definitions.go:466, where named constants `activityVariableCompleteTimer` and `activityVariableDarknessRespawnTime` already exist (global_activity_state.go:32,34).
- Confidence: confirmed

### [LOW] [INCOMPLETE] Reconstructed or placeholder protocol values
- a_key_awaits.go:15-17: `keyAwaitsPostgame = ActivityLifetimePhase(8)` sits outside the declared enum (activity_admission_state.go:169-176) and "still requires native validation".
- a_kell_rising.go:54-56: the insertion near Pikes is marked reconstructed.
- a_strangers_call.go:39-42: the intro insertion and spawn are reconstructions.
- activity_definitions.go:14 and activity_event_inputs.go:5-14: `EntryUnknown48` has unresolved intent.
- These are disclosed in comments, so this is a note rather than a defect.
- Confidence: confirmed

### [LOW] [DUPLICATION] Mission tables restate data that is derivable or already declared
- a_kell_rising.go:79: the hard-coded map-bubble list re-encodes `BubbleCount: 29` minus `DisabledBubbles: {14,19}` (line 52). Derive it instead.
- Combatant `0xd7b4adea` and member `0x500bb361` are repeated in a_kell_rising.go:106, a_kell_rising_population.go:16 and a_kell_rising_walker_terminal.go:49-50,79.
- a_strangers_call_population.go:33,38,54,57 and a_strangers_call.go:142 index `aStrangersCallInteractions[2]` and `[:2]` by position. Look entries up by ID.
- The Stranger's Call selection `{0xcaa57e48, story}` has no named var (a_strangers_call.go:47, main_story_registration.go:13, several tests), unlike `aKellRisingSelection`.
- activity_definitions.go:35-103: every strike row passes the node twice (`{72, fallenSaberDefinitionFor(72, 42)}`), but `registerInstalledStrike` overwrites `ActivityIndex` anyway (installed_strikes.go:137).
- Confidence: confirmed

### [LOW] [DUPLICATION] Destination startup hard-codes common keys instead of using the core's layout
- Location: activity_startup_publication.go:221 (`StorySensorKey{0x4786c0e0,16,3}`) and :264 (`activityScoreboardKey`)
- Detail: `prepareStartupLifetimeWithRoster` derives the lifetime key from `destinationAdmissionLayout`, but `publishDestinationStartup` uses fixed keys. It is only consistent because destination_startup.go:151 rejects other layouts. `core.lifetimeSensorKey()` and `core.scoreboardSensorKey()` already exist. `activityScoreboardKey` is otherwise used only in tests.
- Confidence: confirmed

### [LOW] [ARTIFACT] Mangled message and comment text
- Spaces before numbers have been stripped throughout comments ("is808004b1", "its256 elements", "capacity12"). This also affects runtime error strings: activity_scoreboard.go:54,71 `"scoreboard vector exceeds%d"` and :239 `"invalid scoreboard framing%d/%d"`.
- It looks like a bulk rewrite artifact. Fix at least the error strings.
- Confidence: confirmed

## Tests

### Low-value / implementation-coupled tests
- **DUPLICATION (MED):** test-only C06 sense-batch encoders are copy-pasted in about 20 files. Examples: a_kell_rising_actor_input_test.go:12-53, a_kell_rising_walker_terminal_test.go:167-199 (a second encoder in the same mission), actor_sensed_array_test.go:76-85, authored_strike_actor_cohort_test.go:201, blighted_chalice_input_test.go:25, queens_ransom_test.go:482, destination_startup_test.go:108 and others (`grep "Index+32768), 16)"`). Extract one `encodeStorySenseBatch(records...)` test helper. Keep the tests themselves.
- **SHA-pin change detectors:**
  - a_kell_rising_test.go:94-100 pins the serving content files.
  - a_kell_rising_test.go:220 pins the fixture.
  - a_key_awaits_test.go:78,117.
  - a_strangers_call_test.go:100-109.

  These fail on any regeneration without showing a behaviour change. Hashing a hex literal declared in the same file is tautological: a_kell_rising_sparse_retirement_test.go:24-33 and a_kell_rising_walker_terminal_test.go:37-38. Rewrite: keep the field-level assertions and drop the hashes, or move the hashes into a single fixture-integrity test.
- **Constant equals itself:** a_kell_rising_test.go:42-47 asserts that `aKellRisingDefinition()` literals equal the same literals (211, "mission_pursuit", 0x894f8cef, etc.). The phase-hash and fixed-pair cross-checks against `source-contract.json` in the same test are valuable. Drop the literal echo.
- **Probabilistic loop:** activity_kind_defaults_test.go:6 (`for range 20`) probes map-order randomness. The production code is deterministic by construction, so one call is enough.
- **Error swallowed by string match:** a_kell_rising_walker_terminal_test.go:157-163 ignores `"destination observation outside current authored resource scope"` in every scenario, including the positive path. A regression where the ordinary handler starts rejecting in-scope input would be masked. Rewrite so the error is allowed only in the scenarios that expect it.
- **Leftovers:**
  - activity_completed_readmission_test.go:278 has a `t.Logf` debug line.
  - activity_completed_readmission_test.go:180-221 and a_key_awaits_test.go:218-233 hand-roll writer goroutines that duplicate `startTriggerAdmissionWriter`.
  - a_kell_rising_test.go:19-30 (`aKellRisingRegisterForTest`) is redundant, because production already registers the selection (main_story_registration.go:35). It also mutates the package-global `activityDefinitions`, as do activity_completed_readmission_test.go:58 and activity_kind_defaults_test.go:31. This blocks `t.Parallel`.
- **ARTIFACT:**
  - The captured character key `0x2000000011f35ec8` is used unnamed in about 10 test files (a_strangers_call_tokens_test.go:81, a_kell_rising_walker_terminal_test.go:46, sunless_cell_darkblade_native_terminal_test.go:32 and others). Name it once as a fixture constant.
  - Test comments cite run labels with no durable reference: activity_service_reconnect_test.go:39 "AF", :132 "AE", :157 "AG", :287 "Hellmouth16"; activity_phase_scene_test.go:280 "H's Dark admission".
  - Inline emulator-run hex bodies: a_kell_rising_sparse_retirement_test.go:24-26 ("owned211 Dock lifetime"). Move them to testdata with provenance.

### Valuable tests (keep)
- activity_gameplay_clock_test.go: pause/resume/terminal/late-receipt state machine, plus whole-write and blocked-write world isolation.
- activity_completion_publication_test.go: completion edge only after a whole write under exact admission; late write after waiter cancellation.
- a_kell_rising_walker_terminal_test.go:201: a 27-scenario negative matrix through the real handler. a_kell_rising_sparse_retirement_test.go covers captured sparse retirement plus negatives.
- activity_phase_scene_test.go: frozen retry, occurrence retention, purge gating, initial scene without a selected phase.
- activity_service_reconnect_test.go: lease reuse only for closed admission; a defeated squad stays defeated after reconnect.
- activity_variable_values_test.go: checks against an independent wire fixture and the native schema scanner.
- a_strangers_call_test.go and a_key_awaits_test.go: source-contract cross-checks of tokens, member order and identities against installed spans.
- activity_availability_test.go and activity_admission_test.go: raid schedule and common-registry layout.
- actor_command_retention_test.go and actor_named_arguments_test.go: omission vs. clear semantics, no aliasing.

### Missing behavior coverage
- `selectMissionInstance` failure path when `DepartGameParticipant` errors (see the BUG above).
- `validateActivityServiceLease` / `observeResourceJoin` with an unleased C03 (see the lease finding).
- `buildAccountHistoryDelta` and `buildAccountOffersDelta` have no direct round-trip test. They are covered only indirectly through `BuildQuestInventoryUpdate` (quest_inventory_test.go). account_history_test.go tests the demo seed, not the delta builder.
- `DecodeActivityParticipation` is tested only against a synthetic all-zero body (activity_participation_test.go:30-85), with no capture fixture.

## Files reviewed
- v2/internal/bap/a_kell_rising.go: 3 findings (duplication, reconstructed insertion, derivable bubble list)
- v2/internal/bap/a_kell_rising_actor_input_test.go: duplicated encoder
- v2/internal/bap/a_kell_rising_population.go: duplication (cohort/fixed twins)
- v2/internal/bap/a_kell_rising_sparse_retirement_test.go: valuable; inline run hex plus self-hash
- v2/internal/bap/a_kell_rising_test.go: mixed; constant-echo plus SHA pins; redundant global registration
- v2/internal/bap/a_kell_rising_walker_terminal.go: workaround predicate plus duplicated terminal scaffolding
- v2/internal/bap/a_kell_rising_walker_terminal_test.go: valuable; error swallowed by string; second encoder
- v2/internal/bap/a_key_awaits.go: phase 8 outside enum (reconstructed)
- v2/internal/bap/a_key_awaits_registration_test.go: clean
- v2/internal/bap/a_key_awaits_test.go: valuable; SHA pins; hand-rolled writer
- v2/internal/bap/a_strangers_call.go: raw variable key; positional indexing; unnamed selection
- v2/internal/bap/a_strangers_call_population.go: positional indexing
- v2/internal/bap/a_strangers_call_test.go: valuable; SHA pin
- v2/internal/bap/a_strangers_call_tokens_test.go: valuable; unnamed captured character key
- v2/internal/bap/account_history.go: duplicated delta builder, magic 26
- v2/internal/bap/account_history_test.go: tests the seed, not the delta builder
- v2/internal/bap/account_offers.go: duplicated delta builder, magic 26
- v2/internal/bap/account_projection.go: clean
- v2/internal/bap/activity.go: 1 bug (error path), dead check, legacy mission branches, misplaced helper
- v2/internal/bap/activity_admission.go: hard-coded registries
- v2/internal/bap/activity_admission_state.go: codecs correct; opaque resetSense bits; test-only readers
- v2/internal/bap/activity_admission_test.go: clean/valuable
- v2/internal/bap/activity_authority_policy.go: clean
- v2/internal/bap/activity_availability.go: clean
- v2/internal/bap/activity_availability_test.go: valuable
- v2/internal/bap/activity_checkpoint_persistence.go: clean (ignored `ok` on `CheckpointPolicy` is harmless; empty slots are a no-op)
- v2/internal/bap/activity_checkpoint_persistence_test.go: valuable
- v2/internal/bap/activity_completed_readmission_test.go: valuable; t.Logf; hand-rolled writer; global mutation
- v2/internal/bap/activity_completion_publication.go: clean
- v2/internal/bap/activity_completion_publication_test.go: valuable
- v2/internal/bap/activity_definitions.go: unnamed variable keys; redundant node args
- v2/internal/bap/activity_entry_publication_test.go: valuable
- v2/internal/bap/activity_event_inputs.go: duplicated magic result tags; hard-coded selection list
- v2/internal/bap/activity_event_publication.go: clean
- v2/internal/bap/activity_gameplay_clock.go: clean
- v2/internal/bap/activity_gameplay_clock_test.go: valuable
- v2/internal/bap/activity_global_definition.go: clean
- v2/internal/bap/activity_global_variables.go: progression-JSON debug input for 8 unknown globals
- v2/internal/bap/activity_global_variables_test.go: valuable
- v2/internal/bap/activity_incident.go: test-only decoders
- v2/internal/bap/activity_incident_test.go: clean
- v2/internal/bap/activity_kind_defaults.go: clean
- v2/internal/bap/activity_kind_defaults_test.go: probabilistic loop; global mutation
- v2/internal/bap/activity_participation.go: production-dead decoder; hand-written bitstream
- v2/internal/bap/activity_participation_test.go: synthetic-only
- v2/internal/bap/activity_phase_scene.go: Devil's Lair hook and hard-coded ownership list; raw row kind 2
- v2/internal/bap/activity_phase_scene_test.go: valuable; run-label comment
- v2/internal/bap/activity_resource_state.go: clean (consumes the lease bypass)
- v2/internal/bap/activity_scope_test.go: clean
- v2/internal/bap/activity_scoreboard.go: mangled error strings
- v2/internal/bap/activity_service_lease.go: unleased-session validation bypass
- v2/internal/bap/activity_service_reconnect_test.go: valuable; run-label comments
- v2/internal/bap/activity_startup_publication.go: hard-coded keys instead of layout-derived ones
- v2/internal/bap/activity_variable_values_test.go: valuable
- v2/internal/bap/actor_command_retention_test.go: valuable
- v2/internal/bap/actor_named_arguments.go: clean
- v2/internal/bap/actor_named_arguments_test.go: valuable
- v2/internal/bap/actor_sensed_array_test.go: valuable (tracked capture); duplicated encoder

---
<!-- files: v2/internal/bap/actor_sensor_state.go .. v2/internal/bap/authored_strike_world_selection_test.go -->
# Chunk 01 findings

## Summary
The authored-strike adapter (`authored_strike*.go`) is the shared input/admission layer for 55+ mission specs. It is carefully fenced, but the fencing has three structural problems. (1) It **permanently consumes genuine terminal occurrences**, and **wipes cohort partial proofs**, whenever a transient server-side state (pending publication, load, preload) makes the stream "not ready". This can soft-lock finite-group encounters such as the Eye of a Gate Lord transfer gates. (2) The same ~6-clause readiness/settlement predicates are hand-copied about 15 times across this chunk and mission files. (3) Mission-specific allow-lists (catalog names, actor lists, hashes, scene indices) are hard-coded in the generic cohort resolver. The actor/squad generation files and world/primary pickup handlers are near-twins. Tests are mostly strong capture-driven behavioral tests. They hand-roll C06/trigger encoders 10–25 times, and the "all specs" invariant tests cover only 17 of ~55 specs.

## Findings

### [BUG-MED] [BUG] Transient readiness gaps permanently reject genuine terminals and erase finite-cohort progress (soft-lock risk)
- Location: v2/internal/bap/authored_strike_actor_cohort.go:269-271 (`if collected.scope != scope || !scope.eligible { *collected = ... }`), :281-289 (`reconcileActorCohortScopes` on every input), :326-337; v2/internal/bap/authored_strike_input.go:62-67 (`invalidateActorCohortProofs` on any invalid role-1 input), :72-74 (`terminalReady` includes `!core.MissionPublishing`, `PendingMissionSceneLoad == nil`, `!Publication.loadPending()`, `wire.active`), :113-118, :326-359.
- Detail: every role-1 input recomputes the cohort scope. If the core is transiently not `terminalReady` (for example `MissionPublishing` is true while a story delivery waits for its receipt), `actorCohortState` resets the collected proof to empty: serials, baselines and retired zeros. The terminal receipts already recorded for those serials are durable (`EventSeen`, line 331), so they can never be collected again. Two separate cases follow:
  - A terminal that itself arrives during such a window is recorded as `eligible:false` and is never upgraded. This is asserted by `TestAuthoredActorCohortReadinessRejectionIsStable/"publishing"`.
  - An ordinary C06 that arrives in the window wipes kills already collected in eligible windows.

  For a 6-member cohort, losing even one serial makes `len(collected.serials) == len(cohort.Actors)` unreachable. `eye_gate_lord.js` sets `gatesCleared` only from `strike.actor.cohort.dead` (game/scripts/eye_gate_lord.js:100-120), so Campus cannot complete without a checkpoint retry. The same "first decision is final" policy applies to unique fixed-actor kills: `sequence=0` / `destroyed=false` when `!terminalReady` (input.go:326-359), and event dedup prevents later upgrade.
- Evidence: `story_delivery.go:257-260` returns while `MissionPublishing` is still true ("waiting"). The capture test case "stable frozen objective" (authored_strike_capture_test.go:85-86) explicitly models valid feedback arriving while `MissionPublishing` is true, so inputs do run in that state.
- Root-cause question: is rejecting a real kill that arrives during a server-side publication window intended anti-replay protection, or an over-broad fence? To settle it, capture a run with a gate or boss kill timed during an objective publication, and check whether the receipt is `eligible:false` and the encounter stalls.
- Suggested fix: separate *identity/ownership* admission (consume the serial) from *transient server readiness*. Either defer (queue) occurrences that arrive while the server's own publication or load is pending, or make the cohort reset only on true epoch changes (core/join/observation/generation) rather than on `!eligible`. Add a regression: kill gate 1 → publication pending → C06 → kill gates 2..6 → must complete.
- Confidence: likely

### [BUG-LOW] [BUG] `characterIdentity` silently publishes defaults or an invalid class for unparsable DB values
- Location: v2/internal/bap/appearance.go:8-13; callers resource_state.go:143, resource_lifecycle.go:68.
- Detail: all three parse errors are discarded. An unknown race or gender becomes human/masculine. An unknown class becomes `ClassAny` (3, an "item-eligibility value, never a playable class", investment/character.go:4-11), which is written to the wire as 131 (`v+128`) and as `int8(3)` in `CompactCharacterActivity.Class`.
- Suggested fix: return an error and have callers fail the projection, or validate on character creation and assert here.
- Confidence: possible (requires a malformed DB row)

### [HIGH] [DUPLICATION] Readiness/settlement admission predicates hand-copied ~15 times with drifting clauses
- Location (this chunk): authored_strike_input.go:50-51, 72-80, 87-95, 384-390, 404-411, 420-423, 697-705, 730-740; authored_strike_pickup.go:46-48, 69-75; authored_strike_primary_pickup.go:49-55; authored_strike_carry_recovery.go:26-27. Twins elsewhere: wolves_gambit_preload.go, the_dreadnaught_traversal.go, the_dreadnaught_core_terminal.go, shrine_oryx_core_terminal.go, mission_cinematic.go, last_rites_extraction.go, dread_patrol_scout.go, cayde_stash_elevator.go, a_kell_rising_walker_terminal.go (`rg "PlayerState.Core.Ready\(\) && .*Started\(\)"`).
- Detail: these clauses are repeated verbatim with small variations:
  - "primary player Sequence>0 && PlayerState!=nil && ContentOrdinal==scene.Index>>3 && Ready && Started"
  - "wire.current!=nil && Ordinal>=0 && pendingScene==nil && (!handoff || purgeReceived)"
  - "Published && !PeerWithdrawn && !MissionPublishing && PendingMissionSceneLoad==nil && GoalPhase==0 && !loadPending && wire.active"

  Some copies omit `selectedCoreOwned`, `Published` or `wire.active` (for example `authoredStrikeWorldObservationScene` :697-705 and `reconcileAuthoredStrikeScene` :730-732). It is impossible to tell whether these omissions are intentional.
- Suggested fix: add named helpers, such as `wire.settled()`, `core.publicationSettled(wire)` and `core.primaryPlayerReadyIn(mapOrdinal)`, each with one comment explaining the evidence. Then express every gate as a composition of these helpers.
- Confidence: confirmed

### [MED] [INCOMPLETE] Mission-specific allow-list hard-coded in the generic cohort resolver
- Location: v2/internal/bap/authored_strike_actor_cohort.go:133-162. Twins: eye_gate_lord_population.go:16-21 (same hashes 0x42df2f68/0x3dd6a2d6 and actor IDs) and rising_tide_population.go:32-38 (0xc38f3243).
- Detail: `authoredStrikeGateObjectDeclarationSupported` and `...SourceMatches` hard-code catalog names, exact actor-ID lists, scene indices 168/176, a registry literal and combatant/member hashes inside shared code. Adding a third mission requires editing the generic resolver, and the constants are duplicated.
- Suggested fix: move the evidence-backed source tuple (registry, scene, combatant, member) onto the mission's `authoredStrikeActorCohort` declaration, for example as a `GateObject *cohortSourceTuple` field. Keep only class validation in the shared resolver.
- Confidence: confirmed

### [MED] [DUPLICATION] Actor and squad "generation proof" machinery are near-identical twins
- Location: v2/internal/bap/authored_strike_actor_generation.go:8-125 vs v2/internal/bap/authored_strike_squad_generation.go:7-156.
- Detail: these pairs are structurally the same:
  - `nativeActorGeneration` / `nativeSquadGeneration`
  - `committedActorSenseKey` / `committedSquadSenseKey` (and `committedObjectSenseKey`, authored_strike_capture.go:5-9)
  - `committedActorGeneration` / `committedSquadGeneration`
  - `invalidate*SenseGeneration`, `noteCommitted*Sense`, `committedStrike*Senses`

  There is one real policy difference: actor drops records without proof (:109-112), while squad passes them through unprojected (:141-153). That difference is buried in the copy.
- Suggested fix: one generic `senseGenerationProofs[K]` with a per-family "require proof" policy, and one shared `committedSenseKey`.
- Confidence: confirmed

### [MED] [DUPLICATION] World and primary loot-pickup handlers duplicate the trusted predicate and event construction
- Location: v2/internal/bap/authored_strike_pickup.go:64-96 vs v2/internal/bap/authored_strike_primary_pickup.go:42-73.
- Detail: the `trusted` expression (14 clauses) and the `strike/pickup/...` event ID/data map are byte-for-byte identical. Only the reporter-socket identification differs.
- Suggested fix: extract `primaryPickupTrust(core, wire, binding, scene, state)` and `dispatchStrikePickup(...)`.
- Confidence: confirmed

### [MED] [WORKAROUND] Legacy trigger-receipt compatibility shim: raw SQL from `bap`, per-trigger O(n) scan, no removal criteria
- Location: v2/internal/bap/authored_strike_trigger_occurrence.go:40-102.
- Detail: the shim exists to honour receipt IDs from an older event-ID format. On every trigger occurrence it does two things:
  - It iterates the whole `snapshot.Seen` map.
  - It runs a `LIKE ... ESCAPE` query on `game_event_receipts` directly through `Store.DB()`. This is the only raw SQL from `bap` in the codebase (`rg game_event_receipts`), bypassing the `db` package API used elsewhere (`GameEventSeen`).

  It also parses IDs by `strings.Split("/")`, so a binding ID containing `/` would mis-parse.
- Root-cause question: do any persisted instances still carry the old IDs? If DBs are disposable per run, the shim can be deleted. Otherwise, migrate the receipts once in `db/migrations.go`.
- Suggested fix: a one-time DB migration (or a `db.Store.LegacyTriggerReceiptSeen` method), plus a dated removal note.
- Confidence: confirmed

### [MED] [TEST] Spec-invariant tests cover only a hand-maintained 17 of ~55 authored specs
- Location: v2/internal/bap/authored_strike_checkpoint_binding_test.go:97-117 (`authoredStrikeSpecsForBindingTests`), used by authored_strike_capability_projection_test.go:40 and authored_strike_terminal_binding_test.go:11.
- Detail: these specs are not in the list: wolvesGambit, lastArray, darkBeyond, eyeGateLord, risingTide, theDreadnaught, firstFirewall, theWakening and others (`rg "func \w+Spec\(\) authoredStrikeSpec"` lists ~55). As a result, "every fixed binding requires a death witness" and "common capabilities route through adapter projection" are unverified for most missions.
- Suggested fix: derive the list from `activityDefinitions[*].Mission.inventorySpec` (already retained for offline inventory, mission_adapter.go:14-16), plus the explicitly unregistered factories.
- Confidence: confirmed

### [MED] [TEST] [DUPLICATION] Hand-rolled C06 and trigger-incident encoders copied across ~25 test files
- Location (this chunk): authored_strike_capture_test.go:19-43, authored_strike_carry_recovery_test.go:139-169, authored_strike_actor_cohort_test.go:195-206, authored_strike_gate_object_test.go:306-317 (C06 framing: 10-bit header, key 32/7/16, sequence). The trigger re-encoders are authored_strike_primary_trigger_occurrence_test.go:24-31, authored_strike_trigger_admission_test.go:196-206 and authored_strike_trigger_report_test.go:221-231. Twins elsewhere include destination_startup_test.go:108, queens_ransom_test.go:482, chamber_night_cinematic_test.go:61, wolves_gambit_test.go:721 and others. `rg "Index\+32768\), 16\)"` finds about 25 sites.
- Detail: production has `sensor_initialization_records.go:79` for the response direction but no `StorySenseUpdate`/`TriggerIncident`/`LootPickupIncident` encoder. Every test re-derives the layout, and authored_strike_pickup_test.go:85-116 re-encodes the whole cb6 loot payload.
- Suggested fix: add `StorySenseUpdate.Marshal`, `TriggerIncident.Marshal` and `LootPickupIncident.Marshal` next to their decoders, and round-trip-test them against the captured bodies. This also removes the "codec only exists in tests" smell.
- Confidence: confirmed

### [LOW] [INCOMPLETE] Empty-name FNV literal used instead of the existing constant
- Location: authored_strike.go:198, authored_strike_input.go:442 (`const emptyNameHash = 0x811c9dc5`), :469. Existing constant: selected_schema.go:11 `EmptyDefinitionHash`. Also the_dreadnaught_core_terminal.go:21.
- Suggested fix: use `EmptyDefinitionHash` (or a dedicated `emptyFNV1Hash` alias).
- Confidence: confirmed

### [LOW] [INCOMPLETE] Unused command variant `ActorRealCommand`
- Location: actor_sensor_state.go:71, 111, 168-171. It is never constructed in production or tests (`rg ActorRealCommand`).
- Suggested fix: delete it, or add a test against a captured type38 real-valued command if one exists.
- Confidence: confirmed

### [LOW] [INCOMPLETE] Redundant inner loop in `WorldSceneRole`
- Location: authored_strike.go:309-323.
- Detail: once a raw binding has `ReportRole == 2`, the code resolves and then scans `resolved[index].bindings` for any `ReportRole == 2`. That is always true for the same binding. The only effect is to return 0 when `resolve()` fails.
- Suggested fix: `if binding.ReportRole == 2 { if _, err := bindings(); err != nil { return 0 }; return 2 }`.
- Confidence: confirmed

### [LOW] [INCOMPLETE] `BuildAPIInventoryUpdate` re-fetches the character and has a dead empty check
- Location: api_inventory.go:23 and :77 (same `store.Character(ctx, cid)` twice); :94 `len(parent.Children) == 0` cannot be true because the account child is appended on :93.
- Confidence: confirmed

### [LOW] [BUG] Ignored error in the announcement account fallback
- Location: announcements.go:52 `account, _, _ := s.server.Store.SelectedAccount(ctx)`.
- Detail: the failure surfaces only indirectly as "changelog account unavailable" from `WithAccount(ctx, "")`. This is harmless, but it is an error swallowed and then misreported.
- Confidence: confirmed

### [LOW] [INCOMPLETE] Event IDs format JS state numbers with `%v`
- Location: authored_strike_input.go:129, :751.
- Detail: `state["sceneEpoch"]` and `state["observationEpoch"]` are float64 or nil. A missing epoch yields `<nil>`, which collapses IDs across epochs. Very large values switch to exponent form. The cohort path already validates through `authoredStrikeCohortUint` (actor_cohort.go:192).
- Suggested fix: validate or convert to uint32 once and format with `%d`.
- Confidence: possible

### [LOW] [INCOMPLETE] `ResultsPhaseIndex` zero value is indistinguishable from "unset"
- Location: authored_strike.go:23, :419.
- Detail: the `< 0` sentinel never fires for an omitted field. Five specs (awoken, hero_return, speaker, a_key_awaits, hangar_stakes) omit it; they also disable `PrepareResults`, so this is latent.
- Suggested fix: use `*int32`, or validate in `resolve()` when `PrepareResults` is set.
- Confidence: confirmed

### [LOW] [DUPLICATION] Retail preface handling duplicated
- Location: auth.go:43-51 vs server.go:1019-1029.
- Confidence: confirmed

### [LOW] [INCOMPLETE] Systematic missing spaces before numbers in comments and error strings
- Location: e.g. actor_sensor_state.go:8, 41, 76-77, 84, 133 (`"actor quantized value exceeds11bits"`), 175 (`"exceeds5bits"`); authored_strike_input.go:429, 484-485, 511-513, 585, 604-606, 712; authored_strike_actor_cohort.go:366-371; ai_objective_state_test.go:10. About 18 or more occurrences in this chunk.
- Detail: this looks like a mechanical text transform. Native addresses and numbers run into words ("from00447678", "kill16ms"), which hurts grep and readability, and the defect has leaked into user-visible error messages.
- Confidence: confirmed

## Tests
- Low-value / implementation-coupled:
  - authored_strike_cyclops_terminal_test.go:129-332:
    - Most sense frames bypass `authoredStrikeInput` and call `authoredStrikeSenseData` plus a hand-built `Dispatch` (lines 305-316).
    - Two cases are selected by `trial.name == ... && step == 6` string matching. One of them hand-builds a `strike.actor.killed` event and computes `allowsRetiredDeathWitness` with the function under test (lines 253-279).
    - "special proof cannot cross generation…" and "new generation needs its own terminal" have identical frame lists and opposite expectations.

    Rewrite: drive all frames through the adapter, and use explicit per-case setup instead of name matching.
  - authored_strike_squad_generation_test.go:15-69: the fixture stores a JSON-serialized `StorySenseRecord`, a Go struct, and compares `DeepEqual` against the decoder output. That is a golden-from-implementation pattern that breaks on any field rename. It also uses a raw `"../../../testdata/..."` path instead of `resolveRepoRelativePath`. Keep, but compare against named fields.
  - authored_strike_squad_generation_test.go:209-220 and authored_strike_actor_cohort*_test.go (`actorCohorts[...].serials/.emitted` assertions, e.g. cohort_test.go:407, 439, 488; peer_test.go:52-60; gate_object_test.go:170-171): these assert private map sizes and collector internals. They are acceptable as secondary checks, since the outcome assertions (`cohorts`/`receipts` counts) already exist. Avoid adding more.
  - authored_strike_darkblade_terminal_test.go:40-44 and :48-118, authored_strike_cyclops_terminal_test.go:48-127: these mostly assert that the fixture equals the constants written into it (SHA and provenance pins) plus decoder characterization. Fine as fixture guards, low behavioral signal.
  - commitActorRecordsForTest (actor_generation_test.go:125-137) and commitSquadSenseForGenerationTest (squad_generation_test.go:73-85) re-implement the production commit loop (destination_sensors.go:395-415). Drift will not be detected. Prefer `destinationCoreSensorFeedback`, as `coldActorTrial.send` already does.
  - Near-duplicates: authored_strike_trigger_admission_test.go:283-308 (`TestAuthoredStrikeReporterWorldRoleKeepsExactScope`) and authored_strike_world_selection_test.go:5-60 both table-test `WorldSceneRole` for Last Array. Merge them.
  - authored_strike_primary_trigger_occurrence_test.go:141-148 depends on the game runtime's Seen-cache size (300 events) to force eviction. This couples to a runtime implementation detail.
  - authored_strike_actor_lifecycle_test.go:213: `captured.Name[:11]` panics on names shorter than 11 characters. Use `strings.HasPrefix`.
  - authored_strike_trigger_admission_test.go:237: `t.Logf` on every frame is noise.
  - Fixture path inconsistency: the same Crota capture is loaded from `captures/rpcs3/...` (authored_strike_test.go:123, terminal_binding_test.go:51, cyclops_test.go:255), while other tests use `testdata/research/...`. The files are tracked, but there are now two homes for capture fixtures.
  - api_inventory_test.go:11-18 (`TestAccountDispatcherDoesNotBroadcast`) tests the registry and is misplaced. TestAPIMembershipKeepsSlotRemoval (:20-30) is an encode/decode self-round-trip (tautological). Keep it cheap, or replace with a captured body.
  - announcements_test.go requires a `git` binary on PATH (it builds a repo in TempDir). That is acceptable but an environmental dependency.
- Valuable tests (keep):
  - Cold-generation lifecycle on a real Spear capture (actor_generation_test.go:264-334).
  - Actor lifecycle over seven captured terminal triplets, with a wide negative matrix (actor_lifecycle_test.go:182-329).
  - Gate-object end-to-end through the normal handler (gate_object_test.go:163-359).
  - Recorded coolant object terminal with frozen retry (object_terminal_test.go:287-335).
  - Carry encoded-destruction publication (carry_recovery_publication_test.go).
  - Loot pickup through authenticated admission (pickup_test.go:162-271, primary_pickup_test.go).
  - Trigger world-report contexts (trigger_report_test.go:247-337).
  - Auth forged/valid token binding (auth_test.go:15-95).
  - Announcement ack/reconnect (announcements_test.go).
- Missing behavior coverage:
  - A cohort or fixed-actor kill that arrives while `MissionPublishing`/load is transiently pending, then completes normally afterwards (the soft-lock scenario above).
  - `ActorSensorState.record` against a captured route/commands/passengers publication. Only the bare generation+enabled birth is checked (actor_lifecycle_test.go:142-146).
  - `authoredStrikeSpec.checkpointPolicy.Generate`/`Reset` for any spec, beyond the scene-ID consistency check.
  - `loginCredential` with a missing field 1 (currently returns nil and no error; AuthenticateLogin then rejects it by length).
  - `pushAPIInventory` / `pushInventoryAndHistory` message ordering and sequences.

## Files reviewed
- v2/internal/bap/actor_sensor_state.go — 2 findings (unused ActorRealCommand, mangled strings)
- v2/internal/bap/ai_objective_state.go — clean (stringly-typed schema IDs, minor)
- v2/internal/bap/ai_objective_state_test.go — clean
- v2/internal/bap/announcements.go — 1 finding (ignored error)
- v2/internal/bap/announcements_test.go — valuable; needs git
- v2/internal/bap/api_inventory.go — 1 finding (redundant refetch/dead check)
- v2/internal/bap/api_inventory_test.go — misplaced/tautological minor test
- v2/internal/bap/appearance.go — 1 finding (swallowed parse errors)
- v2/internal/bap/appearance_test.go — clean
- v2/internal/bap/auth.go — 1 finding (duplicate preface handling)
- v2/internal/bap/auth_test.go — valuable
- v2/internal/bap/authored_strike.go — 3 findings (WorldSceneRole loop, magic empty hash, ResultsPhaseIndex sentinel)
- v2/internal/bap/authored_strike_actor_cohort.go — 2 findings (transient wipe/soft-lock, hard-coded mission allow-list)
- v2/internal/bap/authored_strike_actor_cohort_peer_test.go — OK; private-state assertions
- v2/internal/bap/authored_strike_actor_cohort_test.go — valuable; duplicated C06 encoder; private-state assertions
- v2/internal/bap/authored_strike_actor_generation.go — 1 finding (twin of squad generation)
- v2/internal/bap/authored_strike_actor_generation_test.go — valuable; test commit helper duplicates production
- v2/internal/bap/authored_strike_actor_lifecycle_test.go — valuable; slice-index panic risk
- v2/internal/bap/authored_strike_capability_projection_test.go — limited spec list
- v2/internal/bap/authored_strike_capture.go — clean
- v2/internal/bap/authored_strike_capture_test.go — OK; hand-encoded C06
- v2/internal/bap/authored_strike_carry.go — clean
- v2/internal/bap/authored_strike_carry_recovery.go — clean (duplicated wire-settled predicate)
- v2/internal/bap/authored_strike_carry_recovery_only_test.go — valuable
- v2/internal/bap/authored_strike_carry_recovery_publication_test.go — valuable
- v2/internal/bap/authored_strike_carry_recovery_test.go — valuable; hand-encoded C06
- v2/internal/bap/authored_strike_carry_test.go — valuable
- v2/internal/bap/authored_strike_checkpoint.go — clean (no direct test coverage of Generate/Reset)
- v2/internal/bap/authored_strike_checkpoint_binding_test.go — 1 finding (hand-maintained 17-spec list)
- v2/internal/bap/authored_strike_collectible.go — clean
- v2/internal/bap/authored_strike_collectible_test.go — good unit test
- v2/internal/bap/authored_strike_cyclops_terminal_test.go — rewrite candidate (bypasses adapter, name-matched branches)
- v2/internal/bap/authored_strike_darkblade_terminal_test.go — OK; fixture characterization + valuable ordering test
- v2/internal/bap/authored_strike_gate_object_test.go — valuable end-to-end
- v2/internal/bap/authored_strike_initial.go — clean
- v2/internal/bap/authored_strike_input.go — 3 findings (transient rejection, duplicated predicates, %v event IDs) + magic literals
- v2/internal/bap/authored_strike_object_terminal_test.go — valuable
- v2/internal/bap/authored_strike_pickup.go — 1 finding (twin of primary pickup)
- v2/internal/bap/authored_strike_pickup_test.go — valuable; test-only cb6 encoder
- v2/internal/bap/authored_strike_population.go — clean
- v2/internal/bap/authored_strike_primary_pickup.go — 1 finding (twin)
- v2/internal/bap/authored_strike_primary_pickup_test.go — valuable
- v2/internal/bap/authored_strike_primary_trigger_occurrence_test.go — OK; cache-size coupling
- v2/internal/bap/authored_strike_scene_test.go — valuable
- v2/internal/bap/authored_strike_squad_generation.go — 1 finding (twin)
- v2/internal/bap/authored_strike_squad_generation_test.go — golden-from-struct fixture, relative path
- v2/internal/bap/authored_strike_terminal_binding_test.go — OK; limited spec list
- v2/internal/bap/authored_strike_test.go — valuable
- v2/internal/bap/authored_strike_trigger_admission_test.go — valuable; duplicate WorldSceneRole table, log noise
- v2/internal/bap/authored_strike_trigger_occurrence.go — 1 finding (legacy shim, raw SQL)
- v2/internal/bap/authored_strike_trigger_report_test.go — valuable; duplicated trigger encoder
- v2/internal/bap/authored_strike_vehicle_destruction_test.go — valuable
- v2/internal/bap/authored_strike_world_selection_test.go — near-duplicate of trigger_admission WorldSceneRole test

---
<!-- files: v2/internal/bap/authored_strike_world_test.go .. v2/internal/bap/cerberus_vae_iii_taken_population.go -->
# Chunk 02 findings

## Summary
- Mission files in this chunk (black garden, buried city, chalice, cayde, cerberus, cerberus taken, awoken) are table-driven and mostly coherent. The main structural problem is copy-paste: each mission re-implements the same objective, spec, cohort, scene-map and trigger machinery with different constants. The test suites have the same problem.
- `bubble.go` is a legacy solo-Tower codec. It hand-encodes membership (`membership()`, `writeBubbleDelta`) in parallel with `towerMembership.marshal()` / `writeWorldDelta`, hard-codes group 0, and is full of raw kind literals, lengths and bit offsets.
- Real defects found:
  - A broken diff loop in `TestTowerBubbleMemberReconciliationCapture`. A truncated output passes; a longer one panics.
  - A write-only `sensorCount` field with a double bias-XOR.
  - `selectedProgressionPresent` is dead in production, yet two tests cover it.
- Workaround and artifact signals:
  - The Chalice arena selector/attachment were tuned from RPCS3 "native comparison" runs. Comments cite untracked `captures/rpcs3/...` directories.
  - The bubble activation heuristic (`revision >= 5 && 40 members`).
  - Cayde lift sensor indices 55–60 are hard-coded instead of being resolved through the spec bindings.

## Findings

### [BUG-MED] [TEST] Member-reconciliation capture test silently passes truncated output and panics on longer output
- Location: v2/internal/bap/bubble_test.go:156-162
- Detail: The comparison loop is `for i := range got { if i >= len(want.Body) || got[i] != want.Body[i] { t.Errorf(..., got[i], want.Body[i], ...) } }`.
  - If `got` is a strict prefix of `want.Body`, no index differs and the test passes even though the bodies are unequal.
  - If `got` is longer, `want.Body[i]` is evaluated with `i >= len(want.Body)` and the test panics (index out of range) instead of reporting.
- Evidence: `bytes.Equal` is computed at line 156, but its result only gates the loop and is never reported by itself.
- Suggested fix: `if !bytes.Equal(got, want.Body) { t.Errorf(... first diff index / lengths ...) }`. Report the length mismatch separately.
- Confidence: confirmed

### [MED] [BUG/INCOMPLETE] `sensorCount` / `sensorCountPresent` are write-only, and their decode applies the bias twice
- Location: v2/internal/bap/bubble_sensor_map.go:35-37; fields at v2/internal/bap/bubble.go:197-198
- Detail: `readSensorHeader` already un-biases the value (`state.Unknown00 = int32(uint32(r.u(32)) ^ 0x80000000)`, sensor_stream_header.go:70). `observeSensorMap` then XORs again: `b.sensorCount = uint32(*state.Unknown00) ^ 0x80000000`, which yields the raw wire value. Grep shows neither field is read anywhere.
- Suggested fix: Delete both fields. If the count is ever needed, store `*state.Unknown00` without re-biasing.
- Confidence: confirmed (dead); the double bias is a latent bug

### [HIGH] [DUPLICATION] Per-mission objective/spec/population machinery is copy-pasted across missions
- Location:
  - Objective structs and commands: black_garden.go:251-297 and buried_city.go:239-282. The same code is in gardens_spire.go:269-290, and the same `*ObjectiveCommands` shape is in rising_tide.go:294, exclusion_zone.go:240, the_archive.go:202 and worlds_grave.go:186. `blackGardenObjective` and `buriedCityObjective` are identical types.
  - Effects switch: black_garden.go:299-308, buried_city.go:284-293, gardens_spire.go (Effects).
  - Spec builder `for mapBubble < 29 { id := fmt.Sprintf("route-%d") ... }`: black_garden.go:122-171, buried_city.go:108-161, blighted_chalice.go:85-133, cerberus_vae_iii.go:71-118, cerberus_vae_iii_taken.go:56-105. Grep finds 30+ files using `route-%d`.
  - Scene maps: `blackGardenSceneMap` (black_garden_population.go:131) and `buriedCitySceneMap` (buried_city_population.go:139), plus gardensSpire, risingTide, rulingHouse, silentFang and others.
  - Trigger enable functions and trigger loops: black_garden_population.go:231-252 / 333-338 and buried_city_population.go:154-188.
  - Cohort commands: `blackGardenCohortCommands` (black_garden_population.go:148-190) and `buriedCityCohortCommands` (buried_city_population.go:83-119). Both are near-copies of the shared `missionEncounterCommands` (mission_encounter.go:18-43), differing only by "cleared groups → zero counts" and fixed-actor attachment.
- Suggested fix:
  - Add one generic `missionObjective{ID, Name, Phase, Point, Map, Position}` table type and a `objectiveCommands(common, mission, lifetime func, table, id)` helper.
  - Add a `buildRouteScenes(spec, namedMaps, bindingsFor(map))` helper.
  - Extend `missionEncounterCommands` with an option for cleared groups and fixed actors.
  - Missions then supply only data tables.
- Confidence: confirmed

### [MED] [DUPLICATION] Cerberus and Taken Cerberus duplicate spec, fixed-actor, retire and objective logic
- Location:
  - cerberus_vae_iii.go:64-120 vs cerberus_vae_iii_taken.go:48-107 (spec loop)
  - cerberus_vae_iii_population.go:100-115 (`cerberusFixedCommands`) vs cerberus_vae_iii_taken_population.go:100-115 (`cerberusTakenFixedCommands`). These differ only in catalog and fixed `enabled/restart=true`.
  - cerberus_vae_iii_population.go:117-137 vs cerberus_vae_iii_taken_population.go:117-139 (Retire)
  - cerberus_vae_iii.go:250-271 vs cerberus_vae_iii_taken.go:233-265 (Objective)
- Suggested fix: Parameterize one implementation by `{catalog, registries, encounters, fixedActors, objectives}`.
  - `cerberusTakenPopulations()` (taken_population.go:85-98) also rebuilds and copies a map on every call (Retire, Population and the spec all call it). Compute it once at package init.
- Confidence: confirmed

### [MED] [DUPLICATION] Squad-name lists are duplicated between Go cohort tables and the JS mission scripts
- Location:
  - v2/internal/game/scripts/buried_city.js:3-11 (`groups`) vs buried_city_population.go:7-60
  - v2/internal/game/scripts/black_garden.js (78 `sq_` literals, e.g. line 21) vs black_garden_population.go:6-103
  - cerberus_vae_iii_taken.js:9 vs cerberus_vae_iii_taken_population.go
- Detail: Clear gating in JS (`cleared(id)`) and allocation in Go must agree on group membership, but they are two hand-maintained lists. The JS list for `atrium` intentionally omits the zero-quota fixed-actor squads. That kind of subtlety is easy to break silently.
- Suggested fix: Generate the JS group table from the Go table, or pass group names in the encounter command or definition. Alternatively, add a test that compares the two lists.
- Confidence: confirmed

### [MED] [DUPLICATION/BYTESTREAM] `bubble.go` hand-encodes membership in parallel with the `towerMembership` codec and hard-codes solo group 0
- Location: v2/internal/bap/bubble.go:64-75 (`writeBubbleReference`), 113-129 (`writeBubbleDelta`), 297-320 (`membership`); twin: v2/internal/bap/tower_membership.go:111+ (`towerMembership.marshal`) and `writeWorldDelta`
- Detail: `membership()` writes `w.WriteUint(1, 32) // Solo group 0`, then group 0's delta, then `w.WriteUint(0, 57) // Other 19 groups`. Meanwhile `towerBubbleState` carries `localGroup` and `admittedGroup`, and `reconcileMembers` (bubble.go:331-386) uses `b.localGroup` for masks and readiness. If this path ever runs with `localGroup != 0`, the membership row puts this group's authority in slot 0 while members point at another slot. `handleSharedTower` runs before `handleTowerBubble` (server.go:1621 vs 1636), so today this is probably limited to the legacy solo Tower path.
- Suggested fix: Build a `towerMembership` (slot `localGroup`) and call `marshal()`. Delete `writeBubbleDelta` and `writeBubbleReference`. The capture round-trip tests in bubble_test.go then cover the shared codec.
- Confidence: duplication confirmed; misplacement bug possible

### [MED] [BYTESTREAM] `bubble.go` dispatches on raw row kinds, magic lengths and bit offsets although named constants and decoders exist
- Location: v2/internal/bap/bubble.go:222-249, 434-441, 540-559
- Detail:
  - Raw kind literals: `case 0x02`, `0x2a`, `0x17`, `0x18`, `0x20, 0x19`, `0x1a`, and `{0x01, b.global}, {0x02, b.world}`.
  - Named constants already exist for some of them: `selectedAccountEntityPurge` (0x1a) and `selectedAccountEntityAbdication` (0x20) in selected_account_departure_ack.go:21-22, and `SAGlobalActivityState` (0x01).
  - Length `1538` means `2+entityMaskBytes`.
  - `readMSBUintBits(resp.Body, 9, 32)` (line 226) hand-reads the S05 sequence when bit 8 (ownership) is clear. `observeSensorMap` already parses the same header with `readSensorHeader`, but returns early when ownership is absent, so two parsers handle complementary cases.
  - `0xdf967705` (Tower checksum, line 234) is a bare literal.
- Suggested fix: Name all kinds. Use `readSensorHeader` for both cases in `observe`, and drop the manual offset read. Use `2+entityMaskBytes`. Reference the Tower definition's checksum constant.
- Confidence: confirmed

### [MED] [WORKAROUND] Tower bubble "active" is inferred from a revision threshold
- Location: v2/internal/bap/bubble.go:481-483
- Detail: The code is `if !b.active && b.current != nil && b.current.Index >= 0 && b.revision >= 5 && len(b.members) == 40 { b.active = true }`. The value 5 is a capture-derived count of membership revisions. Lines 489-492 also silently swallow a state-4 update without references ("Retail coalesces it").
- Root-cause question: What native event marks the bootstrap→interactive transition, for example a specific membership acknowledgement or load-state stage?
- Evidence that would settle it: Correlate revision numbers in other captures (peerful Tower, re-entry). If activation does not consistently happen at revision 5, the threshold is a replay artifact.
- Suggested fix: Gate on the actual triggering message or state, and document it.
- Confidence: likely

### [MED] [WORKAROUND/ARTIFACT] Chalice arena selector/attachment were tuned from emulator runs, and the comments cite untracked capture directories
- Location: v2/internal/bap/blighted_chalice_population.go:38-53
- Detail: `blightedChaliceArenaSelector = 8`, `blightedChaliceArenaAttachment = 6` are justified by "exact-earned native comparisons produced visible elite movement". The comment points at `captures/rpcs3/analysis/20261010-chalice-upper-route-diagnostic/native-husk2` and `.../20261010-chalice-upper1-route-diagnostic/native-husk3`. Both directories are untracked (`git status` shows `??`), so the provenance will not exist for other checkouts. The comment itself says this is "not a recovered retail stage schedule".
- Root-cause question: Which authored stage row does retail use for waves 2 and 3?
- Evidence that would settle it: A hardware capture of the Wormway waves showing the squad's AIObjective/attachment, or the scenario's stage table.
- Suggested fix: Move the minimal evidence into tracked `testdata/research/...` (or remove the paths), and label the constants as reconstruction policy.
- Confidence: confirmed (untracked paths); workaround nature likely

### [MED] [INCOMPLETE] `selectedProgressionPresent` is dead in production but still tested
- Location: v2/internal/bap/bounties.go:131-155; tests: bounties_test.go:218-314
- Detail: Grep finds exactly 5 callers, all in bounties_test.go. The comment describes an invariant ("do not introduce field 8 during the earlier inventory snapshot") that nothing in production now enforces through this function.
- Suggested fix: Delete it together with `TestBountyLiveKillAndSparseProgressionPrefixes`' second half and `TestProgressionAfterActivityCompletionStatus`. If the invariant still matters, wire it into the snapshot builder and test that.
- Confidence: confirmed

### [MED] [BYTESTREAM/DUPLICATION] The incident reporter key is read by a raw bit offset in 5 places, alongside a decimal magic objective hash
- Location: v2/internal/bap/bounties.go:188 and 204; twins: mission_stats.go:106, devils_lair_objectives.go:164, restoration_mission.go:77, warmind_objectives.go:60
- Detail:
  - `readMSBUintBits(in.Payload, 35, 64)` hand-extracts the reporting character key. The read error is swallowed by `bitstream.ReadUintAt`, so a short payload yields a partial value. This is harmless here only because it then fails the owner comparison.
  - `Hash: 1730759188` is the Invincible objective hash written in decimal. `bounty_world_level_test.go:41` uses `definition.Objectives[0].Hash` instead.
- Suggested fix: Add a typed `StoryIncident.ReporterKey() (uint64, bool)` (or an incident-header decoder field) and use it at all 5 sites. Use `definition.Objectives[0].Hash` from `investment.QuestByRawKind(BountyKindInvincible)`.
- Confidence: confirmed

### [MED] [DUPLICATION] Cayde lift monitor ingress hard-codes sensor indices 55–60 instead of using the resolved bindings
- Location: v2/internal/bap/cayde_stash_elevator.go:126-140
- Detail: `record.Sensor.Index < 55 || > 60` and `name := caydeStashLifts[(index-55)/2] + (index%2 ? "top" : "bottom")` re-derive what the spec already resolves (`lift:a:bottom` … bindings, cayde_stash.go:72-79). The arithmetic matches the current package order (verified against testdata/cayde-stash-first-lift.json: a.pm_bottom=55 … c.pm_top=60). It breaks silently if catalog indices change, and no test ties the two together.
- Suggested fix: Resolve the spec once (as `blightedChaliceAdapter` does with `sync.OnceValues(spec.resolve)`) and map `record.Sensor` to `binding.ID` through `scene.bindings`.
- Confidence: confirmed (duplication); possible future bug

### [MED] [BYTESTREAM] Black Garden required-actor selector/attachment are inline magic numbers, and fixed actors lack the typed fields other missions use
- Location: v2/internal/bap/black_garden_population.go:107-113, 210-224
- Detail: `objective, selector, attachment := "obj_uppergarden_m07", int32(7), int32(4)` is followed by per-id overrides (hydra 8/5, progeny 26/19, 27/20, 28/21). `buriedCityFixedActor` and `cerberusFixedActor` carry `Selector, Attachment, Objective` fields; `blackGardenFixedActor` does not. Unlike the cohort rows, these values are not checked against the source fixture (see Tests → Missing).
- Suggested fix: Add `Objective/Selector/Attachment` to `blackGardenFixedActor`. Also iterate `Required` actors instead of the duplicated list at line 348.
- Confidence: confirmed

### [LOW] [BYTESTREAM] Cayde phase hashes are opaque literals; phase 5 reuses phase 4's hash
- Location: v2/internal/bap/cayde_stash.go:101 (also 26, and cayde_stash_spawn_test.go:173)
- Detail: `0x149b8fd1, 0x80aefcb4, 0x12e7bbcc, 0x8b3c8d8a, 0x23b7d239` are exactly FNV-32 hashes (`authoredNameHash`) of `goto_ship_phase, gantry_ball_phase, climb_ball_phase, boss_ball_phase, get_item_ball_phase` (computed). Other missions use `authoredNameHash(name)`. Index 5 (`ResultsPhaseIndex: 5`) duplicates `get_item_ball_phase`. This is either a placeholder for an unknown results phase or a copy slip.
- Suggested fix: Use a named phase table. Confirm the 6th scenario phase from source.
- Confidence: confirmed (hash identity); possible (index 5)

### [LOW] [WORKAROUND] The Chalice blight refresh disables and then re-enables every blight in one batch
- Location: v2/internal/bap/blighted_chalice_effects.go:86-89
- Detail: The refresh emits `blightedChaliceBlightCommands(blight, false)` and then `(blight, true)` for each blight. The enable path already sets `Restart`, which requests a fresh generation (blighted_chalice.go:231-233), and tests expect a single generation increment (7→8). The intermediate disable is either redundant or a workaround for publication coalescing.
- Suggested fix: Verify that the disable is needed, then remove it or document why.
- Confidence: possible

### [LOW] [DUPLICATION] Two identical revision validators
- Location: v2/internal/bap/cayde_stash_population.go:21-27 (`caydeStashScanRevision`) and cayde_stash_elevator.go:30-36 (`caydeStashLiftRevision`)
- Suggested fix: One `positiveInt32State(state, key)` helper.
- Confidence: confirmed

### [LOW] [INCOMPLETE] Postgame lifetime phase 8 is unnamed
- Location: v2/internal/bap/awoken.go:66,100; also city_publication.go:186 and per-file aliases `keyAwaitsPostgame`, `heroReturnPostgame`, `hangarStakesPostgame`
- Suggested fix: Add `ActivityLifetimePostgame ActivityLifetimePhase = 8` next to the others (activity_admission_state.go:170-175).
- Confidence: confirmed

### [LOW] [INCOMPLETE] Mission policy JS is embedded in the protocol package
- Location: v2/internal/bap/awoken.go:110-144 (and a_key_awaits.go)
- Detail: Most mission scripts live in `v2/internal/game/scripts/*.js` with `game.*Definition`. Awoken builds its script inline in `bap`, which mixes mission policy into protocol code.
- Suggested fix: Move it to `game/scripts/awoken.js`.
- Confidence: confirmed

### [LOW] [DUPLICATION] Positional table indexing couples logic to table order
- Location:
  - buried_city_population.go:122 (`buriedCityFixedActors[len-1]` is "major")
  - cerberus_vae_iii.go:179,197,205-211 (`cerberusFixedActors[:2]`, index 2/3)
  - blighted_chalice_effects.go:55-56,86 (`blightedChaliceBlights[0]`, `[4:]`, `[1:]`)
- Suggested fix: Look entries up by ID.
- Confidence: confirmed

### [LOW] [INCOMPLETE] A missing installed node silently yields a zero `DirectorSelection`
- Location: blighted_chalice.go:20, cerberus_vae_iii.go:34, cerberus_vae_iii_taken.go:28
- Detail: `installedStrikeActivities[node].Selection` on a missing key gives a checkpoint policy keyed to a zero selection, with no error.
- Suggested fix: Use `installed, ok := ...; if !ok { panic/return error }`.
- Confidence: confirmed

### [LOW] [BUG] `buildBountyProgressionDelta` silently truncates or drops out-of-range data
- Location: v2/internal/bap/bounties.go:101-127
- Detail:
  - `progress[0].EntryCount` is written in 7 bits; `WriteUint` truncates silently above 127.
  - Slots `>= EntryCount` are silently dropped.
  - Differing `EntryCount` values across rows are ignored.
  - `HistoryIndex` outside [0, 2048) is silently omitted.
- Suggested fix: Validate the inputs and return an error.
- Confidence: confirmed (no current failure; count is 37)

### [LOW] [BUG] Bounty claim maps every store error to a client rejection
- Location: v2/internal/bap/bounties.go:37-41
- Detail: DB or transport failures are logged at Info as "bounty claim rejected" and the client receives a normal rejection. Infrastructure errors are not surfaced.
- Suggested fix: Distinguish policy rejections (sentinel errors) from internal errors.
- Confidence: confirmed

### [LOW] [INCOMPLETE] `blackGardenPopulation` accepts unknown encounter IDs silently
- Location: v2/internal/bap/black_garden_population.go:315-358
- Detail: Unlike `buriedCityPopulation` (buried_city_population.go:278-283), it never errors on an unknown ID. A script typo would project only the refresh state.
- Confidence: confirmed

### [LOW] [INCOMPLETE] Trivial wrappers and test-only production helpers
- Location: bubble.go:18-21 (`selectedAccountSchemaBody` always returns `ok=true`, so callers' `!ok` checks are dead); bitstream_compat.go:8-10 (`writeMSBUintBits` has only test callers)
- Confidence: confirmed

### [LOW] [ARTIFACT] Orphaned comments and migration debt in the capture fixture reader
- Location: v2/internal/bap/capture_fixture_reader_test.go:55-56 (comment detached from any code), 243-245 ("R1/R8–R13 must retire this helper"), 277-279 (file ends with a comment for a deleted function)
- Confidence: confirmed

### [LOW] [INCOMPLETE] Redundant decode of request bodies in mission Input wrappers
- Location: blighted_chalice_input.go:24 (decodes even for non-C06 kinds before the kind check); cayde_stash_elevator.go:93
- Detail: Both wrappers re-run `DecodeStorySense` on a body that the ordinary input path already decoded.
- Confidence: confirmed (efficiency only)

### [LOW] [BUG] `reconcileMembers` can emit more than 40 members
- Location: v2/internal/bap/bubble.go:364-385
- Detail: It pads to 40 but never caps. With 40 retained real members plus a new reference, `membership()` would write 41 records, and the decoder (tower_membership.go:94) expects exactly 40.
- Confidence: possible (unlikely in solo)

### [LOW] [INCOMPLETE] Taken Cerberus completion rewards use the original strike's key
- Location: v2/internal/bap/cerberus_vae_iii_taken.go:51-53
- Detail: `investment.OrdinaryStrikeRewards("cerberus-vae-iii", ...)` may be intentional (shared loot table), but this is not documented.
- Confidence: possible

## Tests
### Low-value or implementation-coupled tests
- **Near-duplicate source-contract suites:**
  - black_garden_test.go:15-373 is near line-for-line identical to buried_city_test.go:15-351, gardens_spire_test.go and rising_tide_test.go: same fixture struct, `*Hex`/`*SourceWord` helpers, and the same four tests.
  - `blackGardenSourceWord` even fails with "missing exact A Rising Tide source word" (black_garden_test.go:124), a copy-paste leftover.
  - Rewrite as one table-driven contract test that takes `(catalog, fixture path, definition, spec, cohorts, interactions, fixed actors, objectives)`. Keep the assertions; they are valuable.
- **Near-duplicate outer-admission tests:** `TestBlackGardenActualOuterAdmissionWaitsForCurrentLoadAndStarted` (black_garden_startup_test.go:15-82) duplicates `TestBuriedCityActualOuterAdmission...` (buried_city_startup_test.go:16-83), Gardens Spire and Rising Tide. Parameterize them.
- **Duplicated encoded-interaction helpers:**
  - `blackGardenEncodedInteractionInput` (black_garden_input_test.go:17-68) and `buriedCityEncodedFeedInput` (buried_city_startup_test.go:88-139) are identical except for the token. The same pattern appears in gardens_spire, rising_tide and exclusion_zone tests.
  - Their manual 32-bit poke loops (black_garden_input_test.go:50-57, buried_city_startup_test.go:121-128, buried_city_actor_input_test.go:188-197) re-implement `writeMSBUintBits`.
  - Extract `encodedInteractionInput(t, token)`.
- **Duplicated admission setup:** black_garden_startup_test.go:84-131 duplicates `admitBlackGardenPortalForTest` (black_garden_portal_activation_test.go:29-83). The `activityDefinitions` swap/cleanup boilerplate is repeated three times. Reuse the helper.
- **Repeated `send` helpers:** The cayde `send` closure with a sequence counter appears three times (cayde_stash_checkpoint_objective_test.go:86-99, cayde_stash_elevator_test.go:188-201, cayde_stash_spawn_test.go:104-117). `newEarnedCheckpointTrial` already provides one.
- **Per-mission resolve smoke tests:** `TestBlightedChaliceProjectionResolvesAgainstInstalledControllers` (blighted_chalice_test.go:9-56) has the same shape as cerberus_vae_iii_test.go:19, cerberus_vae_iii_taken_test.go:22, dust_palace, shadow_thief and others. Fold them into one test over `authoredStrikeSpecsForBindingTests()`.
- **`TestBlightedChalicePopulationUsesInstalledCategoriesAndPolicies`** (blighted_chalice_population_test.go:5-30) mostly asserts "no error". Its name claims installed-policy verification, but no selector/attachment is compared to a fixture. Rewrite it like the Black Garden AI-policy check, or rename it. The Malok single-actor part (33-54) is fine.
- **`TestBlightedChaliceWaveTwoPublishesArenaRouteWithoutChangingQuota`** (blighted_chalice_upper_route_test.go:34-36, 66, 85-87) asserts `Unknown68 == 8`, `ObjectiveAttachment == 6` and counts `[2]`. These are the implementation constants restated, so the test is a change detector. Keep the idempotent-republication and no-credit parts.
- **Tests of dead code:** bounties_test.go:218-314 (`TestBountyLiveKillAndSparseProgressionPrefixes` second half, `TestProgressionAfterActivityCompletionStatus`) test the production-dead `selectedProgressionPresent`. Delete them, or wire the function in. The kill classification at the start of the first test is worth keeping.
- **Magic-count change detectors:**
  - cerberus_scene_dependencies_test.go:77 (`len(stream.Records) != 75`).
  - cerberus_goliath_native_terminal_test.go:120 asserts a timing property of the fixture (`delta <= .344`), not of the code.
  - cerberus_goliath_native_terminal_test.go:98-114 mostly re-validate the fixture's own decoded values.
- **`TestCaydeStashNormalSelectionCommitsCompletionAndOwnedQuestWithoutInventedLoot`** (cayde_stash_completion_test.go:94-106) builds `db.ActivityAward` by hand instead of driving the production completion projector. It tests the store, not the mission's completion wiring.
- **Hand-rolled C06 sense encoders in tests:**
  - `chaliceRefreshSenseBatch` (blighted_chalice_input_test.go:13-56, including a poked variant-4 object layout with `0x80800478`).
  - The cayde `request()` closure (cayde_stash_elevator_test.go:102-130).
  - Their twin `aKellRisingActorSense` (a_kell_rising_actor_input_test.go:12).
  - Provide one shared test encoder built on `bapwire.SchemaRecord`.
- **Fragile capture lookup:** `crossingPacket` (bubble_test.go:72-76) returns the first match from map iteration and overwrites rows with identical keys. The frames used today are unambiguous (verified: only frames 961/9/5 and 1102/1405/8/21 have duplicates, and the latter are disambiguated by length), but any new caller without `bodyLen` on frames like 930/8/6 would be nondeterministic. Make the helper fail on ambiguity.
- **Vacuous pass:** `TestBlightedChaliceIndependentPassageClearsAndSharedReactorFloor` (blighted_chalice_miasma_test.go:125-159) passes if the named holders or floors are absent from the output. Count the expected commands.

### Valuable tests (keep)
- authored_strike_world_test.go: a table of world-ownership guards, exercised against a hardware object sense.
- awoken_test.go: checks the definition against an installed-source fixture, plus the two-film end-to-end retirement credit.
- black_garden_portal_activation_test.go: native C06 cold, last-clear, duplicate and reload; source-contract token scope; frozen retry bytes.
- black_garden_input_test.go and buried_city_startup_test.go (feed): owned token consumption and late/repeat idempotence through the real Input.
- black_garden_test.go and buried_city_test.go: source-contract checks against independent package words (keep, but deduplicate).
- blighted_chalice_actor_admission_test.go, blighted_chalice_input_test.go: actor lifetime across reset/retry; refresh ordering and failure-retry.
- blighted_chalice_miasma_test.go: filter and volume joins against independent fixtures.
- blighted_chalice_registration_test.go: aliases against the manifest matrix.
- bounties_test.go `TestBountyNativeClaimResponseAndRetry` and bounty_world_level_test.go: claim retry, XP and rank behavior.
- bubble_sensor_map_test.go: synctest clock; capture comparison of the generated map.
- bubble_test.go `TestTowerBubbleRoundTripAndRepeat`: handler-level capture replay.
- buried_city_actor_input_test.go: one-shot major acceptance and rejection.
- cayde_stash_*: lift-ingress guard table, spawn-group fixture, first-lift wrapper fixture.
- cerberus_goliath_native_terminal_test.go `TestCerberusGoliathRecordedTerminalProgression` and the reject tables.

### Missing behavior coverage
- `handlePatrolBountyIncident` (bounties.go:166-221) has no test. Uncovered: foreign-reporter rejection, death reset to 0, push to multiple main sessions, and dedup of the same serial.
- Black Garden required-actor selector/attachment (black_garden_population.go:210-224) and Buried City fixed-actor `Selector/Attachment` (buried_city_population.go:76-80) are not checked against the source AI-policy fixture. Only cohort groups are.
- Nothing verifies that the Cayde lift sensor index arithmetic (cayde_stash_elevator.go:126-140) matches the resolved `lift:*` bindings.
- `blightedChaliceRefreshBatchScope` with a world (Role 2) binding or a catalog mismatch is not covered.
- `bubble.go` `membership()` with `localGroup != 0` is not tested.

## Files reviewed
- v2/internal/bap/authored_strike_world_test.go: clean, valuable
- v2/internal/bap/awoken.go: 2 low (unnamed phase 8, inline JS)
- v2/internal/bap/awoken_test.go: clean, valuable
- v2/internal/bap/bitstream_compat.go: 1 low (test-only wrapper)
- v2/internal/bap/black_garden.go: part of the HIGH duplication
- v2/internal/bap/black_garden_input_test.go: duplicate helper, manual bit poke
- v2/internal/bap/black_garden_population.go: duplication, magic selectors, silent unknown IDs
- v2/internal/bap/black_garden_portal_activation_test.go: valuable; setup duplicated elsewhere
- v2/internal/bap/black_garden_startup_test.go: duplicates the portal helper and the buried-city admission test
- v2/internal/bap/black_garden_test.go: valuable but a near-copy of buried_city_test (copy-paste message)
- v2/internal/bap/blighted_chalice.go: positional coupling, silent zero selection
- v2/internal/bap/blighted_chalice_actor_admission_test.go: clean, valuable
- v2/internal/bap/blighted_chalice_effects.go: possible refresh workaround, positional slices
- v2/internal/bap/blighted_chalice_input.go: redundant decode
- v2/internal/bap/blighted_chalice_input_test.go: valuable; hand-rolled sense encoder
- v2/internal/bap/blighted_chalice_miasma.go: clean
- v2/internal/bap/blighted_chalice_miasma_test.go: valuable; one vacuous-pass risk
- v2/internal/bap/blighted_chalice_objectives.go: part of the objective duplication
- v2/internal/bap/blighted_chalice_population.go: emulator-tuned constants, untracked capture refs
- v2/internal/bap/blighted_chalice_population_test.go: low-value smoke test
- v2/internal/bap/blighted_chalice_registration_test.go: clean, valuable
- v2/internal/bap/blighted_chalice_test.go: per-mission smoke test duplicate
- v2/internal/bap/blighted_chalice_upper_route_test.go: partial change detector
- v2/internal/bap/bounties.go: dead function, raw bit offset ×5, magic hash, silent truncation, error mapping
- v2/internal/bap/bounties_test.go: tests dead code; claim/retry test valuable
- v2/internal/bap/bounty_world_level_test.go: clean, valuable
- v2/internal/bap/bubble.go: duplicate codec, raw kinds/offsets, activation heuristic, possible >40 members
- v2/internal/bap/bubble_sensor_map.go: write-only field with double bias
- v2/internal/bap/bubble_sensor_map_test.go: clean, valuable
- v2/internal/bap/bubble_sensors.go: clean (double parse, minor)
- v2/internal/bap/bubble_test.go: 1 test bug, fragile capture lookup
- v2/internal/bap/buried_city.go: part of the HIGH duplication
- v2/internal/bap/buried_city_actor_input_test.go: valuable; manual bit poke
- v2/internal/bap/buried_city_population.go: duplication, positional major, JS twin list
- v2/internal/bap/buried_city_startup_test.go: duplicate admission test and interaction helper
- v2/internal/bap/buried_city_test.go: near-copy of black_garden_test
- v2/internal/bap/capture_fixture_reader_test.go: orphan comments, migration debt
- v2/internal/bap/cayde_stash.go: opaque phase hashes, possible placeholder
- v2/internal/bap/cayde_stash_checkpoint_objective_test.go: valuable; duplicated send helper
- v2/internal/bap/cayde_stash_completion_test.go: hand-built award bypasses the production path
- v2/internal/bap/cayde_stash_elevator.go: hard-coded sensor indices, duplicate validator, redundant decode
- v2/internal/bap/cayde_stash_elevator_test.go: valuable; hand-rolled encoder, duplicated send helper
- v2/internal/bap/cayde_stash_population.go: duplicate validator
- v2/internal/bap/cayde_stash_spawn_test.go: valuable; duplicated send helper
- v2/internal/bap/cayde_stash_test.go: valuable (source fixture)
- v2/internal/bap/cerberus_goliath_native_terminal_test.go: valuable; some fixture self-checks
- v2/internal/bap/cerberus_scene_dependencies_test.go: valuable; magic count
- v2/internal/bap/cerberus_vae_iii.go: duplicated with Taken; positional indexing
- v2/internal/bap/cerberus_vae_iii_population.go: duplicated with Taken
- v2/internal/bap/cerberus_vae_iii_taken.go: duplicated; possible rewards-key question
- v2/internal/bap/cerberus_vae_iii_taken_population.go: duplicated; map rebuilt per call

---
<!-- files: v2/internal/bap/cerberus_vae_iii_taken_test.go .. v2/internal/bap/coming_war_airfield_door_test.go -->
# Chunk 03 findings

## Summary
The chunk covers the shared checkpoint (wipe/reload) machinery, City arrival publication, collectibles, combat incident decoding, Chamber of Night, Coming War and the character-change handler, plus about 30 test files. The checkpoint planner is defensive and has strong tests driven by captures.

Worst problems:
- **Respawn softlock:** `checkpointSession.respawn` swallows every respawn while the script's `checkpointRequired` is true, even when no checkpoint was armed. A non-solo wipe (e.g. Crota's End bridge totem in a fireteam) can then never clear.
- **Lock held across writes:** checkpoint paths wait on client writes while holding `activityInstance.mu`, and sometimes the account publication lock too.
- **Unbounded retry:** checkpoint begin retries forever, with no split between transient and permanent errors.
- **Duplication:** heavy across missions (more than 40 `xxxCommon = 0x4786c0e0` constants, about 50 per-mission lifetime tables, about 35 objective builders). Codecs are also re-implemented by hand where typed ones exist (entity release/purge, `PlayerCore`, sparse account-investment delta).
- **Test helpers:** the test harnesses are copy-pasted across files (Chalice/Saber handoff, four or more request runners, 22 per-mission projection smoke loops).

## Findings

### [BUG-MED] [BUG] Respawn is consumed forever when `checkpointRequired` is set but no checkpoint can arm (party wipe softlock)
- Location: v2/internal/bap/checkpoint_session.go:824-826; caller v2/internal/bap/mission_stats.go:154; scripts v2/internal/game/scripts/crotas_end.js:51 and v2/internal/game/scripts/shadow_call.js:21
- Detail: `respawn()` returns `(true, nil)` (consume the respawn) whenever `State["checkpointRequired"] == true`. It does this *before* checking `c.state == nil`. Only `strike.checkpoint.retry` / `raid.checkpoint.retry` clear `checkpointRequired`, and only an armed checkpoint emits those events. Arming requires `checkpointSolo` (mission_checkpoint_hooks.go:9-30, 34). Crota's End uses `checkpointMatchmakingRoster` (activity_definitions.go:441), which means `participants == 1`.
- Concrete failure: in a 2+ player Crota's End fireteam, a bridge totem wipe sets `checkpointRequired=true` (crotas_end.js:51). `armMissionCheckpoint` returns nil without arming because the fireteam is not solo. From then on, every `player.respawned` is swallowed in mission_stats.go:154 and never reaches the script, and `checkpointRequired` is never cleared. Shadow Call has the same pattern for a timeout with more than one participant: it also re-schedules a recovery wakeup every second indefinitely (shadow_call.go:145-155).
- Evidence: comment at mission_checkpoint_hooks.go:5 says "Until shared party wipe semantics are implemented, only an actually solo admitted group may start this lifecycle."
- Suggested fix: consume only when `c.state != nil` (or a pending wipe exists). For non-solo, either clear `checkpointRequired` through an explicit party-wipe policy or fail the encounter visibly. Add a test for a party respawn with `checkpointRequired=true` and no armed checkpoint.
- Confidence: likely (traced statically; not run)

### [BUG-MED] [BUG] Collectible claim replay map is keyed only by the client incident serial in world-shared state, and is never pruned
- Location: v2/internal/bap/collectible_awards.go:171-196; v2/internal/bap/public_world_state.go:30
- Detail: `publicWorldState.CollectibleClaims map[uint32]collectibleClaim` is keyed by `report.Header.Serial`. `publicWorldState` is shared across admissions and replacement managers (it has `Group *missionGroup` and `Owners` per scene). Serials are per-client counters.
- Failure scenario: after a replacement admission, or for a different scene owner, a new report can reuse a serial that a prior claim already recorded with a different Target/Position. `matchCollectibleClaim` then returns nil (line 172-175), so a legitimate harvest is silently refused (`slog.Debug` only). The map also grows for the life of the world.
- Suggested fix: key the map by (owner core/session generation, serial), or by (sensor, generation, character). Prune entries when the generation advances in `advancePublicCollectiblesLocked`.
- Confidence: possible

### [MED] [BUG] Network-write waits happen while holding the activity mutex (and sometimes the account publication mutex)
- Location: v2/internal/bap/checkpoint_auxiliary_reload.go:96-100 + 177 (`withdrawCheckpointAuxiliaryPeer` holds `main.resourcePublishMu` and `a.mu` via defer while `awaitSelectedAccountPublication` waits on `prepared.finished`); checkpoint_auxiliary_reload.go:244-263 (`handleCheckpointAuxiliaryReload` waits under `a.mu`); checkpoint_session.go:677-686 (`flush` → `sendFrozenStoryBatch` under `a.mu`, including from the `time.AfterFunc` callback at 231-245)
- Detail: one slow or stalled auxiliary client blocks every other session of the same activity, including the primary's checkpoint handler and mission input, until that write finishes or its ctx is cancelled. The commit path (`commitSelectedAccountPublication`) takes only `s.mu`, so this is not a deadlock, but it is head-of-line blocking at activity scope.
- Suggested fix: prepare the batch under the locks, release `a.mu` and `resourcePublishMu`, await the write, then re-acquire and re-validate (`proof.live`). The code already re-validates in several places.
- Confidence: possible (design risk; no observed failure)

### [MED] [WORKAROUND] Checkpoint begin retries forever with exponential backoff and no classification of permanent errors
- Location: v2/internal/bap/checkpoint_session.go:229-247
- Detail: any `beginNow` error (validation failures such as "stale or incomplete mission checkpoint context" from checkpoint.go:114, generator errors, write errors) re-schedules at 1s → 30s for as long as `alive()` holds. Only a warning is logged. A permanent validation failure leaves the player in an unending wipe countdown with periodic retries. Open question: which errors are actually transient (errStoryStreamPending, transport)? Evidence that would settle it: counts of retry causes from live runs.
- Suggested fix: retry only `errStoryStreamPending` and transport errors. Cancel the checkpoint and surface failure on validation or generator errors.
- Confidence: likely

### [MED] [DUPLICATION] More than 40 per-mission copies of the common registry constant, plus literal sensor keys that duplicate existing helpers
- Location: v2/internal/bap/chamber_night.go:11, coming_war.go:12 (and about 40 others, e.g. a_key_awaits.go:10, will_of_crota.go:13); city_arrival.go:55,87,94,101,108,119,129,155; city_publication.go:168
- Detail: `0x4786c0e0` appears 190 times in non-test files. City arrival hard-codes `StorySensorKey{0x4786c0e0,16,3}`, `{…,15,0}` and `{…,12,5}`, while `core.lifetimeSensorKey()`, `core.scoreboardSensorKey()` / `activityScoreboardKey` and `core.primaryPlayerSensorKey()` already return exactly these (activity_admission.go:98,122; activity_gameplay_clock.go:235).
- Suggested fix: add one named `commonActivityRegistry` constant, and use the core key helpers in city_arrival.go and city_publication.go.
- Confidence: confirmed

### [MED] [DUPLICATION] Per-mission lifetime/phase tables and objective-command builders are copied with different constants
- Location: chamber_night.go:23-38 and 225-293; coming_war.go:132-146 and 210-238; twins: a_kell_rising.go:23/177, black_garden.go:34/276, buried_city.go:28/260, cerberus_vae_iii.go:250 (50 `*Lifetime(int32) ActivityLifetimeState` functions; about 35 `state.Phase = 3` objective loops)
- Detail: each mission re-implements the same steps: "phase index → (hash, map bubble)" lookup; "for each objective, initialPlayerObjectiveState, mark the selected one Phase=3, prepend a lifetime command". Only the tables differ.
- Suggested fix: declarative `missionPhaseTable []struct{Hash uint32; MapBubble int32}` and `[]missionObjective{ID, Name, Phase}`, with shared builders. Missions keep only the special cases (e.g. Chamber of Night crack waypoints).
- Confidence: confirmed

### [MED] [DUPLICATION]/[BYTESTREAM] `checkpointRelease` hand-parses and hand-encodes the entity release/purge, although typed codecs exist
- Location: v2/internal/bap/checkpoint_release.go:25-57; twin codecs entity_authority.go:17-30 (`parseEntityAuthorityMask`) and entity_authority.go:69-77 (`EntityAuthorityPurge.acknowledgement`)
- Detail:
  - `add` checks `body[0]` and `body[len-1] != 0x80` by byte offset. The trailing 0x80 is the 3-bit `UnknownKind` field (raw 4) plus padding, and `parseEntityAuthorityMask(body, true)` already decodes it.
  - `response` writes kind(3) + epoch(8) + mask bytes, which is byte-identical to `EntityAuthorityPurge{UnknownKind: checkpointPurgeKind, Entities: Mask}.acknowledgement(epoch)`.
  - `checkpointSession.handle` (checkpoint_session.go:415 and 431) parses the same body twice, once each way.
- Suggested fix: make `add` take the parsed `EntityAuthorityMask` and validate `UnknownKind`. Implement `response` through `EntityAuthorityPurge.acknowledgement`.
- Confidence: confirmed

### [LOW] [BYTESTREAM] `checkpointPlayerAdmission.ready` hand-decodes `PlayerCore` bits
- Location: v2/internal/bap/checkpoint_player.go:147-151; twin player_sensor_state.go:71 (`readPlayerCore`), 178-179 (`Ready`/`Started`)
- Detail: it reads the biased32 ordinal at bit 0, the hash at bit 32, then requires bits 64-65 == 3 (Ready and Started), all at hard-coded offsets.
- Suggested fix: decode with `readPlayerCore`, then compare `ContentOrdinal`, `DefinitionHash == EmptyDefinitionHash`, `Ready() && Started()`.
- Confidence: confirmed

### [LOW] [DUPLICATION]/[BYTESTREAM] Sparse account-investment delta hand-encoded in two places
- Location: v2/internal/bap/character_change.go:56-65 (field 3 = 64-bit zero); twin settings.go:13-27 (field 5)
- Detail: both loop over `selectedSchemas[SchemaAccountInvestment].Fields`, writing presence bits and hard-coding one field index and width. For P0/P2, `bapwire.AccountCharacterLinks` is already a typed encoder.
- Suggested fix: add a typed `AccountInvestmentDelta{SelectedCharacter *uint64; Preferences []byte}` encoder in bapwire.
- Confidence: confirmed

### [LOW] [INCOMPLETE] Raw kind/event literals where named constants exist or should exist
- Location: checkpoint_session.go:379,414 (0x19, 0x20), 580,610 (0x18), 650 (0x01, 0x02); checkpoint_auxiliary_reload.go:236,269 (0x19, 0x1a, 0x20); city_arrival.go:196; combat_incident.go:162 (event 606, also used unnamed in seven other files, e.g. authored_strike_input.go:444)
- Detail: `selectedAccountEntityPurge` (0x1a), `selectedAccountEntityAbdication` (0x20) (selected_account_departure_ack.go:21-22) and `SAGlobalActivityState` (0x01, packets.go:89) already exist. 0x19, 0x18, 0x02 and combat event 606 have no names. `incidentHasEvent` (combat_incident.go:185) is `slices.Contains`.
- Suggested fix: name 0x18/0x19/0x02 and event 606 alongside the existing constants, and use them.
- Confidence: confirmed

### [LOW] [INCOMPLETE] Test-only helpers live in production files
- Location: checkpoint.go:546-559 (`checkpointExtra`, `checkpointGoal`: their only prod reference is their own definition, but they have 17 and 14 test uses); checkpoint_definition.go:85-91 (`missionCheckpointPhase`: tests only), 101-107 (`missionCheckpointDefinition`: tests only)
- Suggested fix: move them to a `_test.go` helper file.
- Confidence: confirmed (grep)

### [LOW] [ARTIFACT] Evidence comments point at untracked or ambiguous paths
- Location:
  - checkpoint_release.go:11 → `captures/ps3/analysis/20261009-checkpoint-release/`, which is untracked (`?? captures/...` in git status). Only some files were copied to tracked `testdata/research/...`.
  - checkpoint_auxiliary_expiry.go:13 → `peer-leave-transport-expiry.json` / `peer-leave-slot-recreation.json`, which exist only in the untracked captures dir.
  - coming_war.go:180 → `captures/ps3/analysis/20261011-coming-war-airfield-door/`, which is untracked.
  - character_effective_rank.go:5 → `testdata/research/...20261015-sleeper/`, which actually lives under `v2/testdata/` (there is no repo-root copy).
- Suggested fix: commit or move the cited evidence to tracked `testdata/research/...` and use repo-relative paths that resolve.
- Confidence: confirmed

### [LOW] [INCOMPLETE] Coming War results phase reuses the outro hash, which equals a scene state hash
- Location: v2/internal/bap/coming_war.go:139-140, 41
- Detail: `phases[6]` and `phases[7]` are both `0x5e747dd9`. testdata/coming-war-source-contract.json lists that value as the `state_hash` of map0/state1 (the outro scene), not a lifetime phase hash. Other missions' results phases have distinct hashes (e.g. chamberNightPhases[7]=0x89cb52b4). This looks like a placeholder for the results phase (`ResultsPhaseIndex: 7`). Separately, line 27-28 states startup is "pending the first native startup check".
- Suggested fix: recover phase 7 (and verify phase 6) from the 8080073f phase table, as Chamber of Night's test does. Add a fixture-backed phase test for Coming War.
- Confidence: possible

### [LOW] [ARTIFACT] Unexplained world coordinates and identity hashes in Chamber of Night
- Location: chamber_night.go:281-285 (waypoint positions `{192.809402,-75.407883,-66.902534}`, `{269.948303,-228.139908,-2.549446}`); 110,118 (`0x5c8cc608`, `0x1ba8ebe4` inline); 16-19 of chamber_night_population.go (encounter counts explicitly "reconstruction")
- Detail: no provenance for the waypoint coordinates. They look copied from an observation or placement dump.
- Suggested fix: name the hashes and cite the source of the waypoint positions (placement dump/fixture), or derive them from the package catalog.
- Confidence: likely

### [LOW] [BUG] Minor correctness nits
- checkpoint.go:172-176: `transition.Phase` and `StartTick` are used before `err` is checked. Harmless (zero values, then return), but it reads as a bug.
- character_progressions.go:31-37: `count` grows while iterating, so a valid row with `Slot >= count` that precedes a row with a larger `EntryCount` is rejected (order-dependent validation). Compute `count` first, then validate.
- city_arrival.go:196-202: `lockDestinationAdmission` is immediately unlocked, and `handlePrivateBubble` then runs outside it (check-then-act). This is low risk because `handlePrivateBubble` revalidates.
- character_change.go:20: when `err == nil` and `c.ID == ""`, the error message prints `%!v(<nil>)`-style "<nil>".
- Confidence: confirmed (nits)

## Tests

### Low-value or implementation-coupled tests
- **chamber_night_test.go:17-28 `chamberNightRegisterForTest`** (used in five tests): it overwrites `activityDefinitions` with the identical definition that production already registers (main_story_registration.go:22). It also mutates a package-global map, which is unsafe if any test goes parallel. Delete the helper.
- **chamber_night_test.go:40-44:** asserts literal constants (177, 0xdd37b120, 0x281235cc, 9, 8) that are copied from chamber_night.go. This is a change detector. Keep the fixture-backed phase, witch and shard comparisons (lines 45-84), which are valuable.
- **Duplicate scene loops:** chamber_night_test.go:87-130 and chamber_night_initial_scene_lifetime_test.go:8-60 duplicate the same 14-scene constructor loop and core setup. Merge them into one test with both assertions.
- **Per-mission projection smoke loops:**
  - What they do: cerberus_vae_iii_test.go:9-48 and cerberus_vae_iii_taken_test.go:12-44 only check that every command resolves a sensor key and encodes.
  - Where it repeats: the same loop appears in 22 test files (`command.State.record(false)`) and 12 use `projectAuthoredStrikeCommonCapability`.
  - Fix: one table-driven test over all registered authored strike specs.
  - Value: the Taken contract test (cerberus_vae_iii_taken_test.go:98-180) is fixture-backed and valuable.
- **Handoff harness copy:** chalice_source_scene_handoff_test.go:17-169 is a near copy of saber_mine_scene_handoff_test.go:16-~190 (captured-request loader with sha256 pin, `run*Request` writer loop, trial harness). Extract a shared "captured handoff" harness.
- **Request-runner helpers:** `runCheckpointExpiryRequest` (checkpoint_auxiliary_expiry_test.go:54), `runCheckpointAuxiliaryRequest` (checkpoint_auxiliary_reload_test.go:191), `runChaliceSourceRequest` (chalice_source_scene_handoff_test.go:66), `runPostResetCheckpointAction` (checkpoint_auxiliary_participant_test.go:12) and `runSaberMineRequest` are the same "run handler, service outbound until done, 10s timeout" helper. Consolidate them.
- **Fixture loaders:** checkpoint_independent_release_test.go:11-43 and 45-60 read and parse the same fixture twice. checkpoint_auxiliary_reload_test.go:20/65/456 has three near-identical packet-fixture loaders.
- **Misplaced test:** collectibles_test.go:13-32 `TestPatrolLaunchCanPersistCollectibleRewards` tests only `db.Store.ApplyActivityAward` idempotency, not collectible logic. Move it to db tests.
- **Ignored setup errors:** `_, _ = main.resourceActivity.selectActivity(...)` at city_entry_event_test.go:16, city_result_event_test.go:16, city_publication_test.go:20,401,496. Fail on error.
- **Expected bytes derived in the test:** character_change_test.go:55-69 asserts selection-clear bytes (`0x40…`, `0x10…`) built in the test ("differs from hardware") with no capture fixture. Back it with the cited 20260529-001245 capture.
- **Internal-state seeding:** many checkpoint tests seed private state directly, which ties them to internal step numbering:
  - `checkpointPrimaryAcquired` sets `step=3`, `Seen20`, `sourceOwner=23` (checkpoint_auxiliary_reload_test.go:253-260).
  - `a.checkpoint.state.step = 6/7` (checkpoint_auxiliary_completion_test.go:89,117; checkpoint_arm_coalescing_test.go:245; checkpoint_post_reset_preload_test.go:172).
  - Positional action indexing: `resume.Actions[1].Retry` (checkpoint_independent_axes_test.go:219), `withdraw.Actions[1].Membership` (:271), `p.Actions[0].Kind == "acquire"` (checkpoint_sparse_initial_state_test.go:252), `p.Actions[1]` (checkpoint_recovery_state_test.go:22).

  Keep them, but prefer searching actions by Kind over positional indexes.
- **Heavy, low incremental signal per subtest:**
  - checkpoint_independent_axes_test.go:326-404 has 420 subtests, and :154-225 has 144. Each re-reads and re-parses the fixture JSON; cache the parsed samples once.
  - `len(orders) != 420` just asserts the combinatorics.
- **Scattered fixtures:** they are read from four roots: repo `testdata/`, `v2/testdata/` (checkpoint_arm_coalescing_test.go:277; character_effective_rank_test.go:15), `v2/internal/bap/testdata/`, and `captures/` directly (collectibles_test.go:36). Standardize on one root plus `resolveRepoRelativePath`.

### Valuable tests (keep)
- checkpoint_independent_axes_test.go: native Will samples with all interleavings and permutations of the reset/goal/release axes. Strong behavior coverage of the pure planner.
- checkpoint_sparse_initial_state_test.go: native sparse start, a frozen byte-identical retry after write failure, and boundary rejections.
- checkpoint_auxiliary_expiry_test.go / checkpoint_auxiliary_reload_test.go / checkpoint_auxiliary_participant_test.go: captured C0e/C20/C15/C24 drive the real handlers, with ownership mutations (serial, lease, token, role) rejected.
- checkpoint_arm_coalescing_test.go: timeout and death coalescing in both orders, and invalidation reasons.
- chalice_source_scene_handoff_test.go: emulator-captured requests through the real handler; a failed write retains frozen demand.
- city_entry_event_test.go, city_result_event_test.go, city_publication_test.go: frozen event bytes retained across write failure and replacement.
- combat_incident_test.go: independent native decodes plus truncation, extension and ownership mutations.
- coming_war_airfield_door_test.go: placement and config binding checked against an installed-package fixture, and gating by earned state.
- character_effective_rank_test.go:14-52: 12 hardware samples, compared bit-exact.
- collectibles_test.go:61-113: hardware Spinmetal report against the authored controller, plus generation/respawn replay.
- character_change_test.go: inventory survives and the completion fence is checked (byte expectations aside).

### Missing behavior coverage
- `handleCollectibleIncident` end-to-end (collectible_awards.go:45-163): gold-chest discovery award and history group, the material vs ordinary-chest quantity/glimmer policy, the claim marked only after a successful award, and the Crota's End branch. It has no test at all.
- `initializePublicCollectibles` / `observePublicCollectible` (collectible_state.go:24-103): candidate observation gating and the out-of-scope controller error.
- `checkpointSession.respawn` with `checkpointRequired=true` and no armed checkpoint (party path; see the BUG above).
- `checkpointSession.schedule` retry/backoff and cancel-on-permanent-error behavior.
- `loadCharacterHistory` invalid-slot error, and `loadCharacterProgressions` count/slot validation.
- `checkpointResumePlayer` mismatch (character changed between arm and resume).
- Coming War lifetime phase hashes against a source fixture (Chamber of Night has one; Coming War does not).

## Files reviewed
- v2/internal/bap/cerberus_vae_iii_taken_test.go — duplicated smoke loop; the Taken contract test is valuable
- v2/internal/bap/cerberus_vae_iii_test.go — duplicated smoke loop; the guard-restoration test is fine
- v2/internal/bap/chalice_source_scene_handoff_test.go — valuable; harness duplicated with saber_mine
- v2/internal/bap/chamber_night.go — 3 findings (duplication, magic coordinates/hashes)
- v2/internal/bap/chamber_night_cinematic_test.go — valuable integration test
- v2/internal/bap/chamber_night_initial_scene_lifetime_test.go — duplicate of the scene loop in chamber_night_test
- v2/internal/bap/chamber_night_population.go — clean (reconstruction is documented)
- v2/internal/bap/chamber_night_test.go — redundant global registration; partial change detector
- v2/internal/bap/character_change.go — 2 findings (hand-encoded delta, error message nit)
- v2/internal/bap/character_change_test.go — expected bytes not fixture-backed
- v2/internal/bap/character_effective_rank.go — evidence path ambiguous
- v2/internal/bap/character_effective_rank_test.go — valuable
- v2/internal/bap/character_history.go — clean; untested
- v2/internal/bap/character_progressions.go — 1 nit (order-dependent validation)
- v2/internal/bap/checkpoint.go — test-only helpers in prod; use-before-err nit
- v2/internal/bap/checkpoint_arm_coalescing_test.go — valuable; seeds internal step
- v2/internal/bap/checkpoint_auxiliary_completion_test.go — valuable; internal step seeding
- v2/internal/bap/checkpoint_auxiliary_expiry.go — untracked evidence reference
- v2/internal/bap/checkpoint_auxiliary_expiry_test.go — valuable; duplicated runner helper
- v2/internal/bap/checkpoint_auxiliary_participant_test.go — valuable
- v2/internal/bap/checkpoint_auxiliary_reload.go — 2 findings (waits under locks, raw kinds)
- v2/internal/bap/checkpoint_auxiliary_reload_test.go — valuable; duplicated loaders/runners
- v2/internal/bap/checkpoint_control.go — clean
- v2/internal/bap/checkpoint_definition.go — test-only exported helpers
- v2/internal/bap/checkpoint_independent_axes_test.go — valuable; heavy; positional action asserts
- v2/internal/bap/checkpoint_independent_release_test.go — helper-only file; duplicate fixture load
- v2/internal/bap/checkpoint_player.go — hand-decoded PlayerCore
- v2/internal/bap/checkpoint_post_reset_preload_test.go — valuable
- v2/internal/bap/checkpoint_recovery_state_test.go — fine; positional action assert
- v2/internal/bap/checkpoint_release.go — duplicate codec; untracked evidence path
- v2/internal/bap/checkpoint_session.go — 3 findings (respawn softlock, lock-held writes, unbounded retry), raw kinds
- v2/internal/bap/checkpoint_sparse_initial_state_test.go — valuable
- v2/internal/bap/checkpoint_spawn_test.go — clean, valuable
- v2/internal/bap/cinematic_lifecycle.go — clean
- v2/internal/bap/city_arrival.go — literal keys duplicate helpers; lock/unlock nit
- v2/internal/bap/city_arrival_test.go — fine
- v2/internal/bap/city_entry_event_test.go — valuable; ignored setup error
- v2/internal/bap/city_publication.go — literal keys; otherwise clean
- v2/internal/bap/city_publication_test.go — valuable; ignored setup errors
- v2/internal/bap/city_result_event_test.go — valuable; ignored setup error
- v2/internal/bap/collectible_awards.go — serial-keyed claim map (possible bug); untested
- v2/internal/bap/collectible_catalog.go — clean
- v2/internal/bap/collectible_incident.go — clean
- v2/internal/bap/collectible_state.go — clean; untested
- v2/internal/bap/collectibles_test.go — one misplaced db test; hardware test valuable
- v2/internal/bap/combat_incident.go — unnamed event 606; otherwise clean
- v2/internal/bap/combat_incident_test.go — valuable
- v2/internal/bap/coming_war.go — duplicated phase/objective tables; suspicious phase-7 hash; untracked evidence path
- v2/internal/bap/coming_war_airfield_door_test.go — valuable

---
<!-- files: v2/internal/bap/coming_war_population.go .. v2/internal/bap/device_controller_state_test.go -->
# Chunk 04 findings

## Summary
- Implementation is mostly careful about ownership/epoch fencing, but the Crota's End raid is a long hand-routed `if`-ladder over string objective names with many raw registry/index/selector integers. It uses a second population abstraction (`missionPopulation`, which addresses objectives by raw index) alongside `missionEncounter` (which resolves them by name).
- Worst structural problem: the legacy per-catalog Moon/Mars/Venus destination startup (`destination_startup.go`) and the matching survey `activityDefinitions` entries are unreachable in production, because `registerMainStoryActivities` overwrites those three selections. Several large tests keep the path alive only by swapping the global registry back.
- Dark Within objective input accepts "lunar-ghost" interaction evidence without the owner check that its Warmind twin performs. It uses a payload-length heuristic and sequence-only dedupe IDs that are not reconnect-safe.
- `DecodeControllerSense` (+ `ControllerSenseRecord`) is dead in production (test-only).
- The `SplitN(a.owner, "/")` + `Store.Character` + `RuntimeKeyHex` owner check is copy-pasted 26 times. The `0x4786c0e0` common registry has 49 per-mission aliases.
- The tests are mostly behavioural and many are grounded in hardware/RPCS3 fixtures. Recurring weaknesses:
  - tests inject JS into the mission script to set private state;
  - tests stub `adapter.Project` with a reimplementation;
  - tests duplicate the production routing tables;
  - tests mutate the global `activityDefinitions`;
  - about 59 capture fixture definitions are never loaded.

## Findings

### [BUG-MED] [BUG] Dark Within interaction evidence has no owner check and is not reconnect-safe
- Location: v2/internal/bap/dark_within_objectives.go:37-38 and :45-53. Twin: v2/internal/bap/warmind_objectives.go:59-63.
- Detail:
  - For `SAIncident` events 2934/2805, the code dispatches `interaction.evidence` purely on event number and payload length (`len(x.Payload) == 13` / `== 58`). It never checks whose character the payload names.
  - Warmind's identical heuristic additionally requires `validOwner(readMSBUintBits(in.Payload, 35, 64))` and a phase/socket match.
  - The Dark Within IDs are fixed, so dedupe can only ever fire once per event type:
    - incident: `lunar-ghost/incident/%d` keyed only by the event number;
    - sense: `lunar-ghost/sense/%d` keyed by the native sequence.
  - The Crota code documents that native sequences restart at 1 after a BAP-only reconnect (crotas_end.go:439-456) and adds an observation epoch for exactly this reason. Dark Within does not. A reconnect can therefore make a new sense report collide with an already-processed ID and be dropped.
  - The `SAKind06` branch likewise matches a hard-coded sensor `{0x41d61614,4,46}` with no owner or player binding.
- Evidence: compare the incident branch with `warmindObjectiveInput` (warmind_objectives.go:59 `&& validOwner(readMSBUintBits(in.Payload, 35, 64))`).
- Suggested fix:
  - Share a single `interactionEvidence(in) (owner uint64, ok bool)` helper with Warmind, and apply the owner check.
  - Include the payload serial or an observation epoch in the event IDs.
  - Replace the length heuristic with a typed decoder for events 2934/2805.
- Confidence: likely for the reconnect-dedupe issue. Possible for the owner exploit, which needs a non-owner incident to arrive on socket 1.

### [BUG-LOW] [BUG] `DecodeDemoInventorySeed` ignores field presence and merges multiple characters
- Location: v2/internal/bap/demo_inventory_export.go:29-70.
- Detail:
  - The reader positions are set to `spans[17].Start+1`, `spans[8].Start+1` and `spans[11].Start+1` without checking `spans[N].Present`. The other consumers of the same spans do check it (projector.go:162; selected_history_delta.go:34). If a field is absent, the reader walks into the following field and silently produces garbage grimoire, progression or history values.
  - The `display` reader's `err` is never checked. `rState.err` is checked only after history.
  - The function loops over every `selectedCharacterSummaryChildToken` child. For each one it appends `Progressions` and `History` (2048 entries per child) and overwrites `refs`, `GrimoireScore` and `Appearance`. A payload with more than one summary child would yield a 4096-entry history and refs from only the last character.
  - The nested CharacterDisplay layout is hand-skipped (`for range 2 { if bit u(32) }` …). The schema walker already returns `Children`, and `bapwire.CharacterDisplay` exists.
- Evidence: projector.go:165 validates `End-Start == 1+2048*3`; the demo export does not.
- Suggested fix: check `Present` and reader errors, reject more than one summary child, and use `spans[n].Children` / a typed decoder.
- Confidence: likely. This is an offline tool (v2/cmd/d1-fixture-catalog) and the current two captures probably have one summary child, so impact is low.

### [HIGH] [INCOMPLETE] Legacy Moon/Mars/Venus destination startup is unreachable in production
- Location:
  - v2/internal/bap/destination_startup.go:55-128 (`newDestinationStartup` catalog switch "moon"/"mars"/"venus");
  - :199-204 (legacy `lifetimeSensorKey`);
  - :241-256 (legacy `activateDestinationObjective`, with an inline Venus waypoint);
  - v2/internal/bap/activity_definitions.go:274-340 (survey entries for `moonDarkBeyondActivity`, `venusIshtarActivity`, `marsExclusionZoneActivity`).
- Detail:
  - `registerMainStoryActivities` (main_story_registration.go:12,19,30) overwrites all three selections. `venusIshtarActivity` = 0xcaa57e4b = `ishtarCollectiveSelection`.
  - No remaining definition has `Catalog` "moon"/"mars"/"venus" without `adapter.Startup`. dark-beyond (Catalog "moon") uses the configured path.
  - The branch is therefore reached only from tests that swap the global registry back:
    - destination_startup_test.go:22-26/66-76 `useBuiltinDestinationSurveyForTest`;
    - destination_startup_definition_test.go:18-27;
    - `selectStoryInstance` in mission_adapter_test.go.
  - activity_event_inputs.go:64 still lists `venusIshtarActivity` as a legacy entry selection, although it now resolves to ishtar-collective.
- Evidence: `rg 'Catalog:\s+"(moon|mars|venus)"'` → only activity_definitions.go:276/299/321 (overwritten) and dark_beyond.go:61 (has Startup).
- Suggested fix:
  - Delete the legacy switch and the three shadowed survey entries.
  - Move any still-wanted Venus/Mars startup to `destinationStartupDefinition` on the real adapters.
  - Retarget the startup tests at the production definitions. The configured-vs-legacy equivalence test (destination_startup_definition_test.go:18) becomes moot.
- Confidence: confirmed (for production reachability).

### [MED] [INCOMPLETE] `DecodeControllerSense` / `ControllerSenseRecord` are dead in production
- Location: v2/internal/bap/controller_sense.go:9-62.
- Detail: The only callers are in controller_sense_test.go. The decoder carries "structural" names (`Fields`, `Values`, `Mode`, `State`) and rejects nested 80804252. It is presumably superseded by `DecodeStorySense`.
- Suggested fix: Delete it, or wire it into `DecodeStorySense` if family 1 / schema 80800357 still needs a separate decoder. The tests could move to the live decoder.
- Confidence: confirmed (grep).

### [MED] [DUPLICATION] Owner/character validation is copy-pasted about 26 times
- Location (in chunk):
  - v2/internal/bap/dark_within_objectives.go:24-34;
  - crotas_end_chests.go:116-126;
  - crotas_end_rewards.go:30-33.
- Twins:
  - warmind_objectives.go:34-41;
  - collectible_awards.go:91;
  - mission_stats.go:106;
  - quest_combat.go:174;
  - devils_lair_objectives.go:164-169;
  - activity_checkpoint_persistence.go:41-50;
  - and others (26 `SplitN(a.owner, "/", 2)` sites outside tests).
- Detail: Each site re-parses `a.owner` and calls `Store.Character`. Each then compares `RuntimeKeyHex` against `fmt.Sprintf("%016x", key)`, with slightly different nil/err handling: some return nil, some return errors. Owner semantics live in about 26 places.
- Suggested fix: Add `func (a *activityInstance) ownerCharacter(ctx, s) (db.Character, uint64, error)` and `ownsCharacterKey(key)`, caching the parsed owner on the instance.
- Confidence: confirmed.

### [MED] [DUPLICATION] Two parallel population abstractions, one addressing objectives by raw index
- Location:
  - crotas_end_bridge.go:74-80;
  - crotas_end_council.go:31-69, 117-119;
  - crotas_end_finale.go:21-40;
  - crotas_end_hall.go:34-37;
  - crotas_end_population.go:13-30, 34, 42.
- Twin abstraction: mission_encounter.go:5-16 (`missionEncounter` / `missionEncounterGroup`), used by coming_war_population.go:8-28 and dark_beyond_population.go:37-41.
- Detail:
  - Crota uses `missionPopulation{"sq_x", Count, Objective, Selector, Attachment}`, five positional values where `Objective` is a raw int16 AI-objective index.
  - The other missions use `missionEncounter`, which names the objective (`"obj_accelerator_ch1"`) and resolves it from the package scene.
  - The Crota raw indices (e.g. 4, 6, 7) are unresolved magic.
  - The positional literals, e.g. `{"sq_far_left_aco[0]", 3, 6, 8, 7}`, are the "opaque inline tables" that CLAUDE.md discourages.
- Suggested fix: Express Crota populations through `missionEncounter` (objective by name) or keyed struct literals, and resolve objective indices from the scene.
- Confidence: confirmed.

### [MED] [DUPLICATION] Bridge-defense indices are a parallel table, duplicated in tests
- Location: v2/internal/bap/crotas_end_population.go:60-64. Twin: v2/internal/bap/crotas_end_sparse_population_test.go:36-39.
- Detail:
  - `indices := [][]int{{31, 33, 35, 38, 40, 42}, {37, 44}, {51, 53}}` is rebuilt inside the loop and must stay positionally aligned with `crotasEndBridgeDefense`.
  - Council and Finale already use `indexedRaidPopulation{Index, missionPopulation}` (crotas_end_council.go:31; crotas_end_finale.go:21).
  - The test copies the same index lists, so the two can drift silently.
- Suggested fix: Convert `crotasEndBridgeDefense` to `[][]indexedRaidPopulation` and have the test read from it.
- Confidence: confirmed.

### [MED] [DUPLICATION] `projectCrotasEnd` routes encounters through a 15-branch string ladder, re-implemented in a test
- Location: v2/internal/bap/crotas_end.go:175-263. Twin: v2/internal/bap/crotas_end_test.go:31-101.
- Detail:
  - `encounter.activate` tries, in order:
    - chests;
    - finale;
    - council devices;
    - council population;
    - bridge-travel;
    - hall devices;
    - hall population;
    - bridge device;
    - totem wipe;
    - bridge population;
    - three literal names;
    - abyss;
    - hellmouth-bridge.
  - Each sub-handler parses name prefixes on its own, and correctness depends on ladder order (e.g. the `bridge-` prefixes overlap).
  - `TestCrotasCommandsAddressAuthoredControllers` re-implements a different routing order. It therefore validates its own routing, not production's.
  - The `projectStoryCommands(ctx, command.Type+"/"+command.Objective+"/"+command.ID, …)` key is repeated 12 times.
- Suggested fix: Extract `func (a *activityInstance) crotasEndEncounterCommands(name string) ([]storySensorCommand, error)`, a pure function or table keyed by name or prefix, used by both production and the test.
- Confidence: confirmed.

### [MED] [DUPLICATION] Checkpoint scene generator copied across missions
- Location: v2/internal/bap/crotas_end_checkpoint.go:8-55.
- Twins:
  - authored_strike_checkpoint.go:40-80;
  - devils_lair_scene_generation.go:30-89;
  - devils_lair_sepiks_globals.go:35.
- Detail: Each copy does the same steps:
  1. initialize core;
  2. set lifetime{16,3};
  3. set idle hard wipe{34,1};
  4. loop over owned sensors, skipping `checkpointReservedSensor`;
  5. use `missionCommandRecord` or `encodeSensorInitial`;
  6. call `buildPackageSceneInitial(selected, nil, retained)`.

  The Crota and authored-strike versions are nearly line-identical, and the Crota copy hard-codes `{crotasEndCommonRegistry, 16, 3}` / `{…,34,1}`.
- Suggested fix: Use one `checkpointSceneFromCore(scene, core, layout)` helper; authored_strike's version is already layout-driven.
- Confidence: confirmed.

### [MED] [DUPLICATION] Ghost-sense matcher and common/ambient registries are scattered literals
- Location:
  - v2/internal/bap/dark_within_objectives.go:46 (`{0x41d61614,4,46}`, `0x80802021`, `0x80802a74`). Twin: activity.go:283-299 `restorationGhostSense` (`{0xd7f68da0,4,52}`, same schema checks).
  - `0x4786c0e0` literal: destination_feedback_publication.go:14; destination_sensors.go:205; destination_startup.go:123,151,203.
  - 49 `xxxCommon uint32 = 0x4786c0e0` per-mission constants, e.g. dark_beyond.go:10.
  - `0xeaaf16e2` (ambient world player registry): 15 production sites, including destination_players.go:51,81 and destination_sensors.go:171,175,205,232,338.
- Suggested fix:
  - Add `const gameplayCommonRegistry = 0x4786c0e0` and `ambientPlayerRegistry = 0xeaaf16e2`.
  - Add one `ghostScanSense(record, key)` helper.
  - Use `core.Startup.lifetimeSensorKey()` instead of `{0x4786c0e0,16,3}` in destination_feedback_publication.go:14.
- Confidence: confirmed.

### [MED] [WORKAROUND] The Crota abyss filter, chest and deadline code use magic sensor indices and JSON-float state
- Location:
  - v2/internal/bap/crotas_end.go:148-157 (`SensorReference{0xf72adf7f, 33, 93}`, `{…,33,94}`, `{0x446cbbee,58,7}`; raw `0xf72adf7f` instead of `crotasEndAbyssRegistry`);
  - crotas_end_bridge.go:21 (`Registry: 0x446cbbee`, with no `Role`);
  - crotas_end.go:205 (`WorldLoadReference{Unknown00: 2, Index: 32}`);
  - crotas_end.go:397 (`finale["stage"] != float64(7)`);
  - crotas_end_deadline.go:15-95.
- Detail:
  - Filter and holder references hard-code the authored filter's sensor index instead of resolving it by name. A package re-extraction that renumbers the filter would silently bind the wrong one.
  - Registry 0x446cbbee is unnamed.
  - The deadline scheduler is five near-identical blocks (finale, council, hall, bridge, abyss). Each one reads `state[phase]["deadline"].(float64)` and builds an ID with `crotasEndAttemptID`.
- Suggested fix:
  - Resolve filter and volume references with `scene.sensorNamed`.
  - Name 0x446cbbee.
  - Drive the deadline scheduler from a table `{phase, stateKey, idFmt, eventType}`.
- Confidence: confirmed.

### [LOW] [ARTIFACT] Hard-coded positions, hashes and run citations
- Location:
  - crotas_end_chests.go:18-26, 96 (seven chest origins, plus an inline hall chest position `{-724.87665, 817.83203, -1123.916}`);
  - dark_beyond.go:58 (`PhaseHash: 0xe9c9f974`);
  - dark_beyond.go:57 (`Hash: 0x80bdf2c3`);
  - dark_beyond.go:149-157 (objective positions);
  - destination_startup.go:253 (Venus waypoint);
  - destination_players.go:145 ("July30 frames13742/13744");
  - cosmodrome_combat_xp.go:3 ("June16").
- Detail:
  - The chest positions cite a tracked JSON (captures/ps3/analysis/20261007-encounter-workflow/raid-chests.json), which is fine, but the hall chest literal is inline.
  - `0xe9c9f974` equals `authoredNameHash("phase_4_launchtubes")` = `authoredNameHash(darkBeyondPhases[5])` (verified with FNV-1). It should be computed, not literal.
  - The run/frame citations in comments are acceptable provenance but are not durable paths.
- Suggested fix: Name the hall chest position next to the abyss table, and use `authoredNameHash(darkBeyondPhases[5])`.
- Confidence: confirmed.

### [LOW] [BYTESTREAM] Cosmodrome combat XP is a hard-coded tag table
- Location: v2/internal/bap/cosmodrome_combat_xp.go:24-49.
- Detail: Incident tags 2547, 658, 2633, 1411, 198, 2954, 1899, 2226, 3055 and 605 are unnamed, and their XP values are inline per mission.
- Suggested fix: Use named tag constants and a per-activity policy table.
- Confidence: confirmed. The test grounds the values against a hardware capture.

### [LOW] [BUG] Ignored errors in destination snapshot/feedback paths
- Location:
  - destination_sensors.go:179 (`key, _ := def.sensorKey()` → a zero key may be used as a record key);
  - destination_sensors.go:305, 350, 444 and destination_feedback_publication.go:21 (`sceneReference` error discarded);
  - crotas_end_rewards.go:59 (`definition, _ := investment.APIItemByHash` → an unknown item silently gets power 0).
- Suggested fix: Propagate the errors, or at minimum reject an unknown item hash in rewards.
- Confidence: likely (low impact).

### [LOW] [INCOMPLETE] Minor redundancy and awkward flow
- Location:
  - destination_sensors.go:485 and :530: `destinationSceneSupersession` is computed twice, once in `destinationSceneRowsLocked` and again inside `destinationSceneRows`.
  - destination_sensors.go:326-455: manual `unlock()` before each of seven early returns, then `defer unlock()` at :455. This is fragile and should be restructured with a single defer.
  - crotas_end.go:179-191: the deadline-sampling loop runs before `err` is checked.
  - crotas_end.go:55: `DirectorScenes` and the `Scenes` map keys repeat `crotasEndPhases[i].ID` by hand.
- Confidence: confirmed.

## Tests
- Low-value or implementation-coupled tests:
  - **dark_within_test.go:9 `TestInventoryDebugEventsStayOffActivityStreams`**: misplaced (it is not about Dark Within), and it only asserts no error. It never checks that nothing reached a stream. Rewrite with an outbound assertion, or delete.
  - **dark_within_test.go:18 `TestDarkWithinStartupFixtures`**: a fixture-load smoke test with `t.Log` and one magic count (7). Low value.
  - **core_capture_evidence_test.go:9-195**: about 59 of the ~90 `SAFixture*` definitions are never loaded by any behaviour test. They are only source-path-checked by fixtures_test.go:25. Examples: all `TowerSoloKind06_*`, `VenusWorldKind06_*`, and the `TowerMissionHostLocal*` set. `SAFixtureVenusWorldPostPeerAuth` duplicates `SAFixtureVenusWorldMembership3` (same context 55 / frame 14111). The `name` field duplicates the map key. Prune.
  - **crotas_end_test.go:16 `TestCrotasCommandsAddressAuthoredControllers`**: re-implements `projectCrotasEnd` routing (see the DUPLICATION finding). Rewrite against an extracted production routing function.
  - **Script-state injection by wrapping `definition.Source` with JS that writes `ctx.state.*`**:
    - crotas_end_boss_test.go:103;
    - crotas_end_chests_test.go:41, 115;
    - crotas_end_council_combat_test.go:70;
    - crotas_end_hall_recovery_test.go:14;
    - crotas_end_sparse_population_test.go:50.

    These are coupled to the script's private state shape (e.g. `lensBridge.defenseSquads`, `council.unlocked`). They are acceptable as setup, but a shared typed fixture builder or real event sequences (as crotas_end_reconnect_test.go does) would be less brittle.
  - **dark_beyond_test.go:57 and dark_beyond_gate_reentry_test.go:131**: replace `adapter.Project` with a reimplementation that skips the production authored-strike Project branches (authored_strike.go:342-380: retire-cleared, player-ready, carry recovery, results). The tests therefore do not cover the production projection.
  - **Global registry mutation**:
    - destination_startup_test.go:22-26, 66-76;
    - destination_startup_definition_test.go:23-27 (restored manually, not via `t.Cleanup`);
    - destination_startup_delivery_test.go:66, 132, 466.

    These swap `activityDefinitions` to shadowed survey profiles, so they test dead production code (see the HIGH finding). They are not safe for `t.Parallel`.
  - **destination_feedback_publication_test.go:187-201 and :281-292**: choose the squad under test by map iteration order, so a different squad is exercised on each run. Pick deterministically (sort keys).
  - **destination_core_test.go:169**: subtest name `string(rune(ActivityHash%26+'a'))` is opaque and can collide. Use `destinationCatalog(selection)`.
  - **destination_startup_delivery_test.go:291-294**: hand-decodes cinematic bits (`u(2)`, `u(32)`, `u(32)`) instead of using `readCinematicSensorRecord` (as compound_load_startup_test.go:123 does).
  - **coming_war_test.go:267-279**: builds `db.ActivityAward` in the test with `policy.history`. This verifies store idempotency, not that the server's completion path emits that award.
  - **dark_beyond_service_ownership_test.go:231-242**: re-encodes `InteractionIncident` field by field in the test. There is no production encoder, which is acceptable, but the encoding is fragile.
- Valuable tests (keep):
  - controller_sense_test.go: truncation and partial-batch rejection on hardware frames. The decoder itself is dead, so port these to the live decoder.
  - device_controller_state_test.go: revision, retry, wrap and channel isolation, checked against the native schema walker.
  - cosmodrome_combat_xp_test.go: every retail kill in a tracked hardware capture, plus negative cases.
  - coming_war_test.go:56: an independent installed-identity contract.
  - dark_beyond_test.go:242, :327, :501: raw-source identity, phase and privacy contracts.
  - crotas_end_deadline_test.go: a synctest-deterministic failure-injection matrix.
  - crotas_end_reconnect_test.go, crotas_end_retirement_test.go, crotas_end_rewards_test.go: retry, idempotency and earned-week checks.
  - compound_load_startup_test.go: whole-burst atomicity and receipt ordering. It is internally coupled, but valuable.
  - crotas_end_council_combat_test.go and crotas_end_boss_test.go:72: captured native kills with negative cases.
  - destination_startup_test.go:356: malformed-cinematic truncation and padding.
  - connection_lifetime_test.go: cancellation and oversized-header handling.
- Missing behaviour coverage:
  - `darkWithinObjectiveInput` / `darkWithinSignal`: no test at all, including ownership.
  - `DecodeDemoInventorySeed`: no test (absent spans, multiple summaries).
  - `crotasEndBridgeSense` decoding: the reconnect test dispatches events directly and bypasses it.
  - `prepareCrotasEndChests` seed determinism through the real path.
  - `commitDestinationSceneSupersession`.

## Files reviewed
- v2/internal/bap/coming_war_population.go — minor (positional literals; part of the population-abstraction finding)
- v2/internal/bap/coming_war_test.go — 1 test note; first test valuable
- v2/internal/bap/compound_load_startup_test.go — valuable, internally coupled
- v2/internal/bap/connection_lifetime_test.go — clean, valuable
- v2/internal/bap/controller_sense.go — dead in production (MED)
- v2/internal/bap/controller_sense_test.go — tests a dead decoder
- v2/internal/bap/core_capture_evidence_test.go — about 59 unused fixture definitions, 1 duplicate
- v2/internal/bap/cosmodrome_combat_xp.go — magic tag table (LOW)
- v2/internal/bap/cosmodrome_combat_xp_test.go — valuable
- v2/internal/bap/crotas_end.go — routing ladder, magic references, 2 findings
- v2/internal/bap/crotas_end_abyss.go — raw objective indices (population finding)
- v2/internal/bap/crotas_end_boss.go — clean
- v2/internal/bap/crotas_end_boss_test.go — valuable; JS state injection
- v2/internal/bap/crotas_end_bridge.go — magic registry 0x446cbbee, positional populations
- v2/internal/bap/crotas_end_checkpoint.go — duplicated generator (MED)
- v2/internal/bap/crotas_end_checkpoint_test.go — clean, valuable
- v2/internal/bap/crotas_end_chests.go — owner-check duplication, inline position
- v2/internal/bap/crotas_end_chests_test.go — valuable; JS injection
- v2/internal/bap/crotas_end_council.go — positional population tables
- v2/internal/bap/crotas_end_council_combat_test.go — valuable; JS injection
- v2/internal/bap/crotas_end_council_test.go — clean
- v2/internal/bap/crotas_end_deadline.go — five-way copy-paste scheduler
- v2/internal/bap/crotas_end_deadline_test.go — valuable (synctest)
- v2/internal/bap/crotas_end_finale.go — clean apart from positional tables
- v2/internal/bap/crotas_end_finale_test.go — clean (command-shape checks)
- v2/internal/bap/crotas_end_hall.go — clean
- v2/internal/bap/crotas_end_hall_recovery_test.go — valuable; JS injection
- v2/internal/bap/crotas_end_oversoul.go — clean
- v2/internal/bap/crotas_end_oversoul_test.go — clean
- v2/internal/bap/crotas_end_population.go — parallel index table (MED)
- v2/internal/bap/crotas_end_reconnect_test.go — valuable
- v2/internal/bap/crotas_end_retirement_test.go — valuable
- v2/internal/bap/crotas_end_rewards.go — ignored lookup error (LOW), owner duplication
- v2/internal/bap/crotas_end_rewards_test.go — valuable
- v2/internal/bap/crotas_end_sparse_population_test.go — duplicates the index table; JS injection
- v2/internal/bap/crotas_end_test.go — routing reimplementation (test note)
- v2/internal/bap/crotas_end_totems.go — clean
- v2/internal/bap/crypto.go — clean (thin wrapper)
- v2/internal/bap/crypto_fixture_test.go — clean
- v2/internal/bap/dark_beyond.go — hash literal duplicates a computed value (LOW)
- v2/internal/bap/dark_beyond_actor_destruction_test.go — valuable (captured frames)
- v2/internal/bap/dark_beyond_gate_reentry_test.go — stubbed Project
- v2/internal/bap/dark_beyond_population.go — clean
- v2/internal/bap/dark_beyond_service_ownership_test.go — valuable; hand re-encoding
- v2/internal/bap/dark_beyond_test.go — raw-source contracts valuable; stubbed Project
- v2/internal/bap/dark_within_objectives.go — BUG-MED (owner check / dedupe), duplication
- v2/internal/bap/dark_within_test.go — 2 low-value tests
- v2/internal/bap/demo_inventory_export.go — BUG-LOW (presence and multiple characters)
- v2/internal/bap/destination_core_test.go — opaque subtest naming
- v2/internal/bap/destination_feedback_publication.go — hard-coded lifetime key, ignored error
- v2/internal/bap/destination_feedback_publication_test.go — nondeterministic key choice
- v2/internal/bap/destination_players.go — registry literal; run citation
- v2/internal/bap/destination_players_test.go — clean
- v2/internal/bap/destination_sensors.go — registry literals, ignored errors, unlock pattern, duplicate supersession computation
- v2/internal/bap/destination_startup.go — HIGH: dead legacy branch
- v2/internal/bap/destination_startup_definition_test.go — tests a dead legacy path; global mutation
- v2/internal/bap/destination_startup_delivery_test.go — global registry swap; manual bit decode
- v2/internal/bap/destination_startup_test.go — global registry swap; tests a dead survey path
- v2/internal/bap/device_controller_sense.go — clean
- v2/internal/bap/device_controller_state.go — clean
- v2/internal/bap/device_controller_state_test.go — clean, valuable

---
<!-- files: v2/internal/bap/devils_lair_actor_fixture_decode_test.go .. v2/internal/bap/devils_lair_projection_actor_test.go -->
# Chunk 05 findings

## Summary
This chunk is the Devils' Lair strike: effect and entry command tables, the checkpoint scene/roster builders, phase/late-phase controllers, objective input, and about 30 test files. The logic is mostly careful and strongly validated. The command tables are the weakest part: about 4,600 lines of vertically expanded literals. They repeat 86 null waypoints, carry FNV phase hashes that `authoredPhaseHash` can compute, and use magic `Unknown*` squad values that have no per-value provenance.

Some production code is dead or is used only by tests:
- `rewriteDevilsLairPhaseController` and `devilsLairWalkerController` are called only from tests.
- The Lair checkpoint's boss-objective retirement is built and then discarded by the only production caller.

`devilsObjectiveInput` turns C06/C12 input into strike events and has no direct test. Its ghost-interaction and owner-verification logic is duplicated across four or five missions. I found no high-severity correctness bugs.

## Findings

### [MED] [INCOMPLETE] Lair checkpoint builds a boss-objective retirement that the only production path discards
- Location: v2/internal/bap/devils_lair_checkpoint_lair.go:43-48 (`retire, ok, err := devilsLairLateObjective("objective.complete/devils_lair_sepiks")`), discarded at v2/internal/bap/devils_lair_checkpoint_roster.go:127-133
- Detail: `devilsLairCheckpointScene` appends a sparse (2481-bit, reset=false) retirement record for global objective `3c3ec728:32:34`. In production, the function is reached only through `devilsCheckpointCompleteScene` (roster.go:79), registered at activity_definitions.go:443. `devilsCheckpointCompleteRoster` copies a source record only if it is local, in registry `0x4786c0e0`, or in variant 33. Otherwise the neutral global constructor wins. The retirement record is therefore always replaced, so the comment "Retire the boss objective from a prior phase6" describes code that has no effect in production.
- Evidence: `TestDevilsCheckpointCompleteRosterPreservesLairFilterAndRetiresFullObjective` (devils_lair_checkpoint_roster_test.go:142-145) asserts that the complete scene carries the 3160-bit complete objective, not the 2481-bit sparse one. `TestDevilsCheckpointLairGuardEntryBaseline` (devils_lair_checkpoint_lair_test.go:63-88) tests the intermediate sparse record that production never emits.
- Suggested fix: Remove the retirement from `devilsLairCheckpointScene` and its intermediate-only assertions, or make the roster keep it deliberately. Either way, document which layer owns global objective reset.
- Confidence: confirmed

### [MED] [INCOMPLETE] Test-only "production" controller helpers, tested tautologically
- Location: v2/internal/bap/devils_lair_late_phase.go:58-84 (`devilsLairWalkerController`, `rewriteDevilsLairPhaseController`)
- Detail: Grepping for both functions finds callers only in devils_lair_late_phase_test.go and devils_lair_checkpoint_lair_test.go. No production code calls either one. `validDevilsLairController` (line 86) is the only live helper in that block. `TestDevilsLairLatePhasePreservesNativeControllerTail` calls the baseline the "native Walker controller", but `devilsLairWalkerController` builds it from `initialActivityLifetimeState` plus hard-coded `4, 0x45bc13aa, 2`. Comparing a rewrite of that baseline against the same constructor's output with the reset bit cleared is tautological. The "opaque tail" checks in lair_test.go:58-62 and late_phase_test.go:47-51 compare one constructor against itself in the same way.
- Evidence: `grep -n "rewriteDevilsLairPhaseController\|devilsLairWalkerController" v2/internal/bap/*.go` returns only the definitions and test callers.
- Suggested fix: Delete both functions, or move them into test helpers. To validate the controller tail, compare against a captured native controller record from a fixture.
- Confidence: confirmed

### [MED] [BYTESTREAM] Command tables are vertically expanded literals with derivable constants
- Location: v2/internal/bap/devils_lair_effect_commands.go (3270 lines), v2/internal/bap/devils_lair_entry_commands.go (1394 lines)
- Detail: These are typed structs, not raw bytes, but they have the same reviewability problem.
  - (a) 86 explicit null waypoints, each 10 lines (about 860 lines). Examples: effect_commands.go:125-215, 438-537, 605-694, 835-934, 1880-1979, 2561-2660. `objectiveWaypoints(active...)` in player_objective_state.go:56 already produces this.
  - (b) Phase hashes are literals: `devilsLairLifetime(ActivityLifetimePhase(3), 0, 0x45bc13ae, 20)` (lines 16, 91), `2, 0x45bc13ac, 19` (395), `3, 0x45bc13ad, 19` (2187), `4, 0x45bc13aa, 2` (2551). These equal `authoredPhaseHash("phase00".."phase04")`; FNV-1 XOR of the last digit gives ae/af/ac/ad/aa/ab/a8. The late phases compute the same value with `authoredPhaseHash` in devils_lair_late_phase.go:54.
  - (c) `ActivityLifetimePhase(3)` should be the named `ActivityLifetimePlaying` (activity_admission_state.go:172).
  - (d) Map bubbles 20/19/2 duplicate `devilsSceneIdentities[...].index>>3`.
  - (e) `Unknown08: 0x811c9dc5` (lines 2840, 3155) is `EmptyDefinitionHash`.
  - (f) entry_commands.go:17-708 has 33 refinery squads with the same shape: `AIObjective{0x4c63792c,3,N}`, zero counts, `Unknown60=1`, `Unknown68=-1`, `ObjectiveAttachment=-1`. Only the objective index and the count length vary.
  - (g) Magic `Unknown68`/`ObjectiveAttachment`/`Unknown75` values in the encounter cases (e.g. lines 251-253, 1057-1059) have no per-value evidence comment, contrary to CLAUDE.md "explain remaining unknown values with evidence".
- Evidence: notes/mission-scripting.md:266-274 calls these "editable typed mission policy", but the layout looks machine-emitted.
- Suggested fix: Use `objectiveWaypoints(...)`, `devilsLairLifetime(ActivityLifetimePlaying, idx, authoredPhaseHash(name), scene.MapBubble)`, and a `neutralSquad(aiIndex, slots)` helper. Name the 0x1c450a3d ghost token (also used at entry_commands.go:994, effect_commands.go:705, devils_lair_scene_generation.go:118). Cite the capture frame for each unknown value.
- Confidence: confirmed

### [MED] [DUPLICATION] Ghost-interaction and owner-verification logic copied across missions
- Location: v2/internal/bap/devils_lair_objectives.go:153-166 (2934/13-byte, 2805/58-byte incident filter plus `readMSBUintBits(in.Payload, 35, 64)` owner check via `Store.Character` and `strings.SplitN(a.owner,"/")`), :226-228 (`devilsBarrierInteractionSense`)
- Twins:
  - warmind_objectives.go:60 (same 2934/2805 payload-length filter and owner bits) and :91 (same 80802021/80802a74 sense shape)
  - restoration_mission.go:77
  - dark_within_objectives.go:46
  - activity.go:286-301 (`restorationGhostSense`, a stricter version of the same predicate)
  - mission_stats.go:106 and bounties.go:188 (same owner check at bit offset 35)
- Detail: Each mission re-implements the incident payload-length magic numbers, the bit-35 owner extraction, and the ghost-scan sense predicate, with differing strictness. `restorationGhostSense` checks the integer and real values; the Devils predicate does not.
- Suggested fix: Add a shared typed decoder (e.g. `DecodeGhostInteractionIncident` returning tag and owner) and one `ghostInteractionSense(r, strict)` predicate, plus a shared `verifyIncidentOwner(ctx, a, s, owner)`.
- Confidence: confirmed

### [MED] [WORKAROUND] Door-opening authorities are borrowed from other activities and empirically tuned
- Location: v2/internal/bap/devils_lair_hangar_door.go:7-10, :36-38; v2/internal/bap/devils_lair_projection.go:88-98 (Walker door `[2,0,1]`), :133 (hangar)
- Detail: The Lair hangar door's open state is "exactly native Warmind58520's opening state", and "No complete retail Lair capture proves this timing or its local open effect." The Blast door uses `Channel2Revision: 2` because "Trial W verified Blast22 visibly opening". The comment admits that "neither integer2 nor float1 is established as a general door-open enum." The open root-cause question is what the `8080279a` triplet means and whether revision must increase monotonically. Two kinds of evidence would settle it: a retail Lair/Blast capture showing the door open, or RE of the `8080279a` consumer (descriptor 0x011787cc noted in notes/mission-scripting.md).
- Suggested fix: Keep the policy, but centralize "open door" as one named helper. projection.go:133 currently re-spells `devilsLairHangarDoorState().Arguments` instead of calling it (it differs only in `Generation`, which apply() overrides from the old state, per guardian_command_state.go:40-51). Track the evidence gap in notes.
- Confidence: confirmed (as a workaround); the duplication is confirmed

### [MED] [TEST] `devilsObjectiveInput` has no direct behavior test
- Location: v2/internal/bap/devils_lair_objectives.go:59-222
- Detail: Nothing drives this adapter end to end. The untested behaviors are:
  - arrival gating on `purgeReceived`/`pendingScene`/binding match (lines 79-106)
  - Walker report extraction from hard-coded sensor keys (117-131)
  - squad-state forwarding (133-138)
  - mapping of refinery trash/playfight triggers (184-202)
  - the three-part barrier evidence join (205-220)
  - owner-mismatch rejection (164-171)

  Only the helpers are tested: `devilsBlastApproachEvent` (approach_test.go) and `devilsBarrierInteractionSense` (objectives_test.go). Grepping the tests for "strike/arrival", "strike/barrier", "walker_dropship", or "refinery_trash" event IDs finds no use as dispatched events.
- Suggested fix: Add a test that opens `game.DevilsLairDefinition()`, feeds captured C06/C12 fixtures (the July27 rows are already in testdata/progress_logs), and asserts the resulting phase transitions, including the out-of-order 2934/2805/sense barrier case and a foreign-owner incident.
- Confidence: confirmed

### [LOW] [BUG] Error wrapping of nil yields a malformed message
- Location: v2/internal/bap/devils_lair_checkpoint_lair.go:35-36 and :46-47
- Detail: `if err != nil || !ok { return nil, fmt.Errorf("lair checkpoint controller unavailable: %w", err) }`. When `ok == false` and `err == nil`, the message becomes "...unavailable: %!w(<nil>)" and `errors.Unwrap` returns nil.
- Suggested fix: Split the two cases, or use `%v` with an explicit "not handled" message.
- Confidence: confirmed (cosmetic; only fires if the command table changes)

### [LOW] [BUG] Latent nil dereference in late objective activation
- Location: v2/internal/bap/devils_lair_projection.go:66-68
- Detail: `p := devilsLateWaypoint(name)` returns nil for any name outside its three-case switch (devils_lair_waypoints.go:15-30), and the next line dereferences `p.kind`. Today every `objective(name, true)` call uses one of those three names. Adding a new active late objective without a waypoint would panic during projection while the activity mutex is held.
- Suggested fix: Return an error (via `phaseErr` or similar) when `p == nil`.
- Confidence: likely (latent)

### [LOW] [DUPLICATION] Hard-coded Walker controller tuple duplicates the effect table; mixed derivation styles
- Location: v2/internal/bap/devils_lair_late_phase.go:62 (`4, 0x45bc13aa, 2`) vs v2/internal/bap/devils_lair_effect_commands.go:2551; early phases are literal (effect_commands.go:16/91/395/2187) while late phases are derived (late_phase.go:36-56)
- Suggested fix: Derive every phase tuple through `devilsLairAuthoredLatePhase`/`devilsLairSceneEntryLifetime`.
- Confidence: confirmed

### [LOW] [DUPLICATION] Repeated magic sensor keys instead of existing accessors
- Location:
  - devils_lair_phase.go:18 (`StorySensorKey{0x4786c0e0, 16, 3}`): `core.lifetimeSensorKey()` exists at activity_admission.go:115.
  - devils_lair_checkpoint_scene.go:21 and devils_lair_checkpoint_roster.go:135, 161: the controller and wipe keys `{0x4786c0e0,16,3}`/`{0x4786c0e0,34,1}`.
  - devils_lair_checkpoint_lair.go:39, 68: `0x4786c0e0` as a bare registry.
- Detail: Grep shows these literals in about 40 files package-wide.
- Suggested fix: Add named `devilsLairCommonRegistry`, lifetime-key, and wipe-key constants, or use the admission-layout accessors.
- Confidence: confirmed

### [LOW] [DUPLICATION] Walker report sensors are hard-coded keys while sibling bindings resolve by authored name
- Location: v2/internal/bap/devils_lair_objectives.go:119-126 (`{0x634863c2,37,21}`, `{2,6}`, `{2,4}`)
- Detail: The squads, console, and triggers in the same file are resolved from package names with `sensorNamed`. These three keys are numeric, so a package change would silently stop the Walker reports.
- Suggested fix: Resolve `skiff_passenger`, `sq_dropship_tank__dropship`, and `sq_tank__tank` through `devilsBindings` as well.
- Confidence: confirmed

### [LOW] [WORKAROUND] `reach_refinery` re-sends every player-ready command
- Location: v2/internal/bap/devils_lair_effect_commands.go:9-60 vs :61-100
- Detail: story_generation.go:278-292 projects `activity.player-ready`, then `a.ready` fires; game/scripts/devils_lair.js:106-110 then emits `objective.activate/devils_lair_reach_refinery`. That second effect restates the same phase00 objective, `music_intro01`, lifetime, and `players[0]` commands before adding new ones. It may mirror a native capture, but the file gives no reason. The open question is whether the double publication of `music_intro01` (a SequenceSensorState) is needed or harmless. Comparing native frame order would settle it.
- Suggested fix: Cite the capture frames, or drop the duplicated prefix.
- Confidence: possible

### [LOW] [INCOMPLETE] Barrier evidence is never cleared after dispatch
- Location: v2/internal/bap/devils_lair_objectives.go:215-220
- Detail: Once started, completed, and sensed are all set for an epoch, every later C06/C12 in that epoch re-dispatches `strike/barrier/<epoch>`. This relies on game-level event-ID dedup.
- Suggested fix: Reset `a.devilsInteraction` (or mark it dispatched) after a successful dispatch.
- Confidence: confirmed (harmless with dedup)

### [LOW] [DUPLICATION] Safe-integer epoch validation re-implemented
- Location: v2/internal/bap/devils_lair_approach.go:15
- Twins: devils_lair_sepiks_reinforcements.go:14, dread_patrol.go:276, echo_chamber_window.go:43, echo_chamber_walls.go:31, echo_chamber_population.go:225, authored_strike_carry_recovery.go:96, checkpoint_session.go:116
- Detail: The bound is spelled three ways (`> 9007199254740991`, `>= 1<<53`, `> 1<<53-1`), and some sites omit the NaN/Inf checks.
- Suggested fix: Add a shared `validScriptEpoch(float64) bool` helper.
- Confidence: confirmed

### [LOW] [INCOMPLETE] `devilsLairCheckpointScene` ignores a `sensorKey` error
- Location: v2/internal/bap/devils_lair_checkpoint_lair.go:25 (`doorKey, _ := doorDef.sensorKey()`)
- Detail: This is safe today because `buildDevilsLairHangarDoor` already validated the key, but the swallowed error is unnecessary.
- Confidence: confirmed

## Tests
- Low-value or implementation-coupled tests:
  - devils_lair_late_phase_test.go:10-25 and :60-80: tautological (constructor vs. itself); they exercise only test-only functions. Delete them along with the dead helpers, or rewrite against a captured controller.
  - devils_lair_late_phase_test.go:82-122 (`TestDevilsLairLatePhaseMatchesAuthoredPlacement`): checks a progress_logs JSON against hard-coded hash constants and calls no production phase function except `devilsLairSepiksSceneDefinition`. Rewrite it to compare with `authoredPhaseHash`/`devilsLairAuthoredLatePhase`, or delete it.
  - devils_lair_checkpoint_lair_test.go:31 (`len(want)+3`), :51-88 (hard bit offsets): asserts the intermediate sparse retirement that production discards (see finding 1). Rewrite against `devilsCheckpointCompleteScene`.
  - devils_lair_checkpoint_roster_test.go:13, 19 (`88` globals, `73/179`, `25/131`, `35/141`): count-based change detectors. Keep them, but derive the counts from package data.
  - devils_lair_checkpoint_observer_test.go:167-180 (`TestDevilsCheckpointContextDiagnostics`): asserts exact error substrings such as `hash:00000000`. Keep only the "no event-ID leak" assertion.
  - devils_lair_checkpoint_sparse_test.go:194-245 vs :247-266: near-duplicates (synthetic vs. N fixture) that reach the same end-state assertions. Merge them.
  - The same "advance and apply plan" closure is re-written in coalesced_test.go:51, initial_phase_test.go:34, repeat_test.go:75, sparse_test.go:35/251, and checkpoint_test.go:181. Extract one helper.
  - The native player-core hex `80a8f0d81c03…0010` is duplicated in checkpoint_player_test.go:162 and checkpoint_session_test.go:244, 303, 338. Make it one named fixture.
  - checkpoint_test.go:59-79 and checkpoint_roster_test.go:162-175 hand-roll the sensor-stream framing instead of using `marshalOrderedSensorRecords`/`marshalSensorStream`.
  - Fixtures are read through raw `../../../progress_logs/...` paths: checkpoint_test.go:32, phase_test.go:29, late_phase_test.go:93. Other tests use `resolveRepoRelativePath` (strike_sense_test.go:13), and CLAUDE.md treats progress_logs as append-only history, not a test fixture home. Move the fixtures to testdata/.
  - Generic tests are filed under devils_lair names:
    - checkpoint_clock_test.go: generic checkpoint delivery
    - checkpoint_session_test.go:16-58: also covers crotas-end and a synthetic mission
    - checkpoint_release_test.go
    - generation_test.go:63-136: objective sparse update, membership acks, scoreboard refresh

    Move them to checkpoint_* or core test files.
  - checkpoint_session_test.go:29 mutates the package-global `activityDefinitions` map. It has a cleanup and the package has only one `t.Parallel` test (projector_test.go:882), so it is safe today but fragile.
  - `testCheckpointSessionFlow` (session_test.go:60-580) is about 520 lines and asserts many private fields (`c.state.step`, `c.pending`, `c.release`, `wire.epoch`). It has high signal but is hard to maintain; consider splitting it by phase.
- Valuable tests (keep):
  - hangar_door_test.go:8 (byte-compare with native Warmind 58520)
  - blast_door_test.go:8 (native Blast22 bits preserved)
  - approach_test.go (native 2665 ownership and scope)
  - checkpoint_refinery_test.go:46 (native entry wipe hex)
  - checkpoint_test.go:92/152 (native countdown, release, and roundtrip from the capture)
  - completion_test.go:68 (XP-only retry does not duplicate or alter inventory)
  - drain_results_test.go (actual drain under the game mutex; idempotence)
  - entry_phase_test.go and global_lifetime_test.go (partial-write and replacement retry semantics)
  - checkpoint_roster_test.go:112 (Lair door vs. native)
  - projection_actor_test.go (truncation and selector rejection)
  - phase_test.go:99 (malformed catalog rejection)
- Missing behavior coverage:
  - `devilsObjectiveInput` end to end (finding 6)
  - `projectDevilsLairState` results prepare/present with a missing or invalid postgame marker (only drain_results covers it indirectly)
  - `prepareDevilsLairEntryLifetime`'s no-rewind rule is tested in entry_phase_test, but the non-primary and non-playing guards (phase.go:15-21) are not

## Files reviewed
- v2/internal/bap/devils_lair_actor_fixture_decode_test.go: test-only decoder, fine
- v2/internal/bap/devils_lair_approach.go: 1 low (epoch-check duplication)
- v2/internal/bap/devils_lair_approach_test.go: valuable
- v2/internal/bap/devils_lair_blast_door_test.go: valuable
- v2/internal/bap/devils_lair_bubble.go: clean
- v2/internal/bap/devils_lair_checkpoint_clock_test.go: generic tests in a devils-named file
- v2/internal/bap/devils_lair_checkpoint_coalesced_test.go: OK; duplicated advance helper
- v2/internal/bap/devils_lair_checkpoint_initial_phase_test.go: OK
- v2/internal/bap/devils_lair_checkpoint_lair.go: 3 findings (discarded retire, %w nil, ignored err)
- v2/internal/bap/devils_lair_checkpoint_lair_test.go: tests intermediate-only output; tautological tail check
- v2/internal/bap/devils_lair_checkpoint_observer_test.go: OK; error-string assertion
- v2/internal/bap/devils_lair_checkpoint_player_phase_test.go: OK
- v2/internal/bap/devils_lair_checkpoint_player_split_test.go: OK
- v2/internal/bap/devils_lair_checkpoint_player_test.go: OK; duplicated native hex
- v2/internal/bap/devils_lair_checkpoint_refinery_test.go: valuable
- v2/internal/bap/devils_lair_checkpoint_release_test.go: generic codec tests; OK
- v2/internal/bap/devils_lair_checkpoint_repeat_test.go: OK
- v2/internal/bap/devils_lair_checkpoint_roster.go: discards the lair retirement (finding 1); otherwise clean
- v2/internal/bap/devils_lair_checkpoint_roster_test.go: count change detectors; hand-rolled framing
- v2/internal/bap/devils_lair_checkpoint_scene.go: magic keys (low)
- v2/internal/bap/devils_lair_checkpoint_session_test.go: very large; global map mutation
- v2/internal/bap/devils_lair_checkpoint_sparse_test.go: near-duplicate pair
- v2/internal/bap/devils_lair_checkpoint_test.go: valuable; reads progress_logs via relative path
- v2/internal/bap/devils_lair_completion_test.go: valuable
- v2/internal/bap/devils_lair_drain_results_test.go: valuable
- v2/internal/bap/devils_lair_effect_commands.go: bytestream/boilerplate (MED), duplicated player-ready prefix (LOW)
- v2/internal/bap/devils_lair_entry_commands.go: boilerplate squads; magic token
- v2/internal/bap/devils_lair_entry_phase_test.go: valuable
- v2/internal/bap/devils_lair_generation_test.go: misplaced generic tests
- v2/internal/bap/devils_lair_global_lifetime_test.go: valuable
- v2/internal/bap/devils_lair_hangar_door.go: workaround (borrowed Warmind state); helper not reused by projection
- v2/internal/bap/devils_lair_hangar_door_test.go: valuable
- v2/internal/bap/devils_lair_late_objectives.go: clean
- v2/internal/bap/devils_lair_late_objectives_test.go: OK (count 44 is a change detector)
- v2/internal/bap/devils_lair_late_phase.go: dead test-only helpers; hard-coded Walker tuple
- v2/internal/bap/devils_lair_late_phase_test.go: tautological; fixture-only test
- v2/internal/bap/devils_lair_objectives.go: untested; duplicated ghost/owner logic; hard-coded Walker keys; evidence not reset
- v2/internal/bap/devils_lair_objectives_test.go: OK (predicate only)
- v2/internal/bap/devils_lair_phase.go: magic lifetime key (low); clean otherwise
- v2/internal/bap/devils_lair_phase_test.go: OK; relative progress_logs path
- v2/internal/bap/devils_lair_projection.go: latent nil deref; duplicated hangar literal; empirical door policy
- v2/internal/bap/devils_lair_projection_actor_test.go: valuable

---
<!-- files: v2/internal/bap/devils_lair_projection_fixture_test.go .. v2/internal/bap/exclusion_zone.go -->
# Chunk 06 findings

## Summary
74 files (Devils' Lair / Sepiks, Director selection/policy, Dread Patrol, Dreadnaught tests, Dust Palace (+Taken), Echo Chamber, Enemy of My Enemy, entity authority, equipment, Exclusion Zone). All gofmt-clean, no TODO/FIXME markers. I found no confirmed correctness bugs. The main problem is structural duplication: every authored-mission file reimplements the same objective/lifetime/command/deadline machinery with different constants, and the tests repeat the same registration and selector checks many times. Other problems:
- Echo Chamber permanently removes all 29 arena hazard controllers as a reachability workaround.
- Devils' Lair keeps two divergent copies of the Sepiks initializer and has inconsistent lifetime constants.
- Two hand-rolled walkers parse the same selected-character schema.
- An exported equipment builder has no callers.
- Many sensors are addressed by hard-coded indices instead of name resolution.
- One Devils' Lair test is tautological, and a tracked native capture that could replace it is unused.

## Findings

### [HIGH] [DUPLICATION] Per-mission objective/lifetime/command machinery copied across ~49 files
- Location: v2/internal/bap/echo_chamber.go:131-147,284-332; dust_palace.go:90-102,300-322; dread_patrol.go:27-34,221-251; enemy_of_my_enemy.go:98-112,163-221; exclusion_zone.go:26-39,240-261. Twins outside the chunk: `rg -ln '\.Phase = 3'` lists 49 production files (e.g. summoning_pits.go, silent_fang.go, shadow_call.go, wolves_gambit.go, sunless_cell.go, shield_brothers.go, regicide.go).
- Detail: every mission has the same three pieces.
  - A `<mission>Lifetime(phase)` function that maps a phase index to an authored phase-name hash and a map bubble through an inline table.
  - An objective function that emits a lifetime F16 command plus one F32 command for every authored objective name. The active one gets `Phase = 3` and a single `ObjectiveWaypoint{Kind, Source:null, Target:{mission,44,point}, MapBubble, Position}`.
  - A `<mission>Command(registry,name,family,state)` wrapper. Eight copies are identical: echo_chamber.go:149, winters_run.go:130, fallen_saber.go:212, sunless_cell.go:176, winters_run_taken.go:127, last_rites.go:132, shield_brothers.go:135, shadow_thief.go:121.
  - Only the tables differ. Waypoint `Kind` varies (1/3/8) as data.
- Evidence: echo_chamber.go:305-327 and exclusion_zone.go:250-259 are structurally identical apart from field names. dust_palace.go:305-321 differs only in dedup-by-name.
- Suggested fix: add one shared `authoredPhaseTable{Name, MapBubble}` with a `lifetime(index)` method and one `authoredObjectiveTable` (`ID → {Name, Phase, Point, Map, Position, Kind}`) with an `activate(id)` method. Replace the `xxxCommand` wrappers with a single `missionCommand` helper. Each mission file would then contain only data.
- Confidence: confirmed

### [HIGH] [TEST] Twelve near-identical "installed ordinary selector excludes difficulty alias" tests
- Location: v2/internal/bap/director_selection_test.go:48-267 and 326-545 (BuriedCity, EyeGateLord, GardensSpire, RisingTide/AKell, Regicide, LastRites, ShrineOryx, PrometheanCode, LostToLight, SilentFang, Garden/RulingHouse, QueensRansom, WolvesGambit). EnemyOfMyEnemy at 305-324 is the same minus the alias.
- Detail: each test does the same thing: hex-decode the ordinary selector, compare it to the Go variable, assert a handful of `activityDefinitions` fields, decode the alias hex, assert it is not registered, and check reversed-order routing. Two of them are already table-driven (133-174, 425-471), which shows the rest can be. The definition asserts (Kind/Index/Identifier/Level/Checksum) mostly re-state values from activity_definitions.go. The part that is independent of the implementation is the installed-inventory selector bytes.
- Evidence: compare 176-204 (Regicide) with 206-236 (LastRites) line for line.
- Suggested fix: make one table-driven test fed by `testdata/research/ps3/analysis/20261008-strike-inventory/activity-matrix.json` (or the story-rollout `inventory.json`, as dread_patrol_test.go:160 already does). For each ordinary node, assert its selector, registration and identifier. For each difficulty alias node, assert it is not registered. That removes about 400 lines and makes coverage follow the inventory instead of hand-picked missions.
- Confidence: confirmed

### [HIGH] [TEST] Alias launch/checkpoint registration loop duplicated in 8 test files
- Location: v2/internal/bap/earth_strike_variants_test.go:21-50 and dreadnaught_strike_variant_test.go:24-63. Same body in echo_chamber_registration_test.go:111-133, fallen_saber_variants_test.go, venus_strike_variant_test.go, winters_run_taken_test.go, moon_mars_strike_variants_test.go and fallen_saber_registration_test.go (`rg -l 'borrowed another activity hash'`).
- Detail: each copy runs selectMissionInstance, then checks ActivityHash, completionPolicy (activity/statusValue), Checkpoints.Reset identity and Checkpoints.Generate. The node/level tables are hand-written. Only the Echo version derives them from activity-matrix.json.
- Suggested fix: write one `assertInstalledAliasLaunch(t, node, level, checkpoint)` helper, or a single test that iterates `installedStrikeActivities` against activity-matrix.json.
- Confidence: confirmed

### [MED] [WORKAROUND] Echo Chamber removes all 29 arena trigger-group hazards on every entry, summon and boss stage
- Location: v2/internal/bap/echo_chamber_environment.go:42-54. Called from echo_chamber.go:261 and echo_chamber_population.go:164,195,198.
- Detail: the comment reads: "The opening fight and capacitor must be reachable before the later moving walls. Remove the controllable arena primitives … A retail wall/sector rotation schedule remains a separate, unrecovered policy." Every F30 kill-volume pair is set to `TriggerGroupState{Source: F58 volume, Unknown08: 0}`, so the Tracker arena never has its hazards. This works around the missing retail sector schedule. The mechanic is replaced with "always safe", and `Unknown08: 0` is an operation whose meaning is not established (the test decodes it only as "signed two-bit operation").
- Root-cause question: which native writer drives the t_kv_* controllers during the boss fight, in what order and with what timing, and what does operation 0 mean versus the other values?
- Evidence that would settle it: a hardware or RPCS3 capture of a retail Tracker boss fight showing the S05 F30 records for 9a907e17 over time.
- Suggested fix: keep it, but record it in notes/ as a known gameplay deviation, and name the `Unknown08` value as a constant whose meaning is "remove/disable".
- Confidence: confirmed

### [MED] [DUPLICATION] Sepiks local initializer exists twice with different state representations
- Location: v2/internal/bap/devils_lair_sepiks_initialization.go:48-70 and devils_lair_scene_generation.go:188-219.
- Detail: both encode the same Sepiks policy:
  - variant 3 → zero AI objective;
  - variant 1 → AI ref to `obj_bossbattle_fallen`, or `obj_ship_trash` for `sq_dropship_fallen01`;
  - variant 29 `pt_arenaentry01` → trigger enabled.

  The wire builder uses `SquadInitialState{AIObjective: ref}` (a SensorInitialState annotation). The live-authority path uses `SquadSensorState{AIObjective: resourcePointer(SensorReference{...})}`. If someone changes one, the first-entry bytes and the retained authority used on later refresh will diverge. The MapBubble 21 loop also checks only `core.MissionAuthority` before overwriting `core.SensorAuthority[key]` for variant 3 (line 202). That ignores the `SensorAuthority` existence guard that the first loop applies at lines 160-162.
- Suggested fix: write one `devilsLairSepiksLocalPolicy(def) (missionSensorState, bool)` and derive both the annotation and the authority from it. Apply the same existence guard in both places.
- Confidence: confirmed (duplication); possible (the overwrite matters only if SensorAuthority for those keys can hold a non-zero objective)

### [MED] [DUPLICATION] Two hand-rolled bit walkers over the same selected-character schema 80801714
- Location: v2/internal/bap/equipment_projection.go:16-57 (`selectedEquipmentPrefix`) and selected_reference_decode.go:7-43 (`decodeSelectedReferencePrefix`). Both call `skipSelectedAppearancePrefix` (equipment_projection.go:155).
- Detail: `selectedEquipmentPrefix` walks the 80804a18 reference array with an anonymous width list `{16,64,32,32,32}`. That is the same Kind/Key/Meta[3] layout that `decodeSelectedReferencePrefix` decodes field by field. The acquisition ring (808019ff, widths `{16,32,4,2}`) is skipped with no type at all. `buildSelectedEquipmentBody` (59-72) writes "5 false bits, present, 20×u64, 12 false bits" positionally, while `buildSelectedReferenceDeltaBody` documents every bit. These are offset-poked layouts, not typed structs.
- Suggested fix: add one typed decoder/encoder for 80801714 (appearance, references, acquisition ring, equipment table, tail) that returns a struct. Build both helpers on top of it.
- Confidence: confirmed

### [MED] [INCOMPLETE] `BuildEquippedWeaponUpdate` is exported but has no callers
- Location: v2/internal/bap/equipment_projection.go:74-153
- Detail: `rg BuildEquippedWeaponUpdate` across the repo (excluding captures/) finds only the definition, with no tests and no command wiring. The function is about 80 lines of DB plus projection logic that is not exercised.
- Suggested fix: delete it, or wire and test it if equip-change publication is planned.
- Confidence: confirmed

### [MED] [ARTIFACT] Sensors addressed by hard-coded indices or member hashes instead of name resolution
- Location:
  - v2/internal/bap/dread_patrol_scout.go:71 `StorySensorKey{dreadPatrolMission, 28, 47}`, although the name constant `dreadPatrolScoutName` exists on line 11.
  - echo_chamber.go:264 `SensorReference{echoTracker, 2, 7}` for `sq_boss__ultra_harpy`.
  - echo_chamber_population.go:99 `SensorReference{echoTracker, 33, 115}` (boss invulnerability filter).
  - echo_chamber_population.go:135 `SquadIndex: 6, MemberNameHash: 0x57299360`.
  - echo_chamber_population.go:118 `ActorHashCommand{Unknown00: 0x9d6e81b6}`.
  - enemy_of_my_enemy_population.go:69 `SquadIndex: 36, MemberNameHash: 0x5cfe4c22`.
  - devils_lair_sepiks_reinforcements.go:15 `StorySensorKey{0xfe8501fa, 2, 4}`.
- Detail: elsewhere the same files resolve sensors by name through `scene.sensorNamed`/`command.sensorKey`. These literal indices duplicate package-catalog facts. If the catalog export changes they fail silently: the scout events stop matching and the boss filter points at the wrong controller. Tests pin the same literals (echo_chamber_test.go:86, dread_patrol_scout_test.go:24), so they would not catch drift.
- Suggested fix: resolve each at spec/initialize time from its authored name (e.g. `scene.sensorNamed(echoTracker, "of_boss", 33)`) and name the remaining hashes as constants with provenance.
- Confidence: confirmed

### [MED] [INCOMPLETE] Inconsistent Devils' Lair lifetime constants; correctness depends on a later wire override
- Location: v2/internal/bap/devils_lair_scene_generation.go:105-108, 168-172 and 271-285.
- Detail:
  - `devilsLairNeutralGlobalState` encodes variant 16 as phase 4 / `0x45bc13aa` / bubble 2 (Blast).
  - `initializeDevilsLairScene` overrides the global lifetime with phase 0 / `0x45bc13ae` / bubble 20.
  - `resetDevilsLairScene` then re-applies the Blast neutral value to every global in `core.MissionAuthority`, for refinery and lair resets too. It overwrites whatever the entry commands set.

  The state is only correct because checkpoint_session.go:722-729 later overwrites `MissionAuthority[variant16]` from the emitted S05 rows. The same phase hashes are magic literals in devils_lair_effect_commands.go:16/91/395/2187/2551.
- Suggested fix: add a named Devils' Lair phase table (index → hash, bubble) and use it for neutral, entry and reset. Skip the lifetime key in the reset loop, the way checkpoint-reserved keys are skipped.
- Confidence: likely (no observable failure, because of the override, but the intermediate authority is wrong)

### [MED] [DUPLICATION] Safe-integer deadline validation and the deadline-scheduler pattern are repeated per mission
- Location: v2/internal/bap/dread_patrol.go:264-286 and echo_chamber_window.go:37-61 (twin: wolves_gambit.go:~232-245). The same `at <= 0 || at > 9007199254740991 || NaN || Inf || Trunc` check also appears at echo_chamber_walls.go:31, echo_chamber_population.go:225, echo_chamber_window.go:13, devils_lair_sepiks_reinforcements.go:14 (`>= 1<<53`), shadow_call.go:118,174, devils_lair_approach.go:15 and authored_strike_carry_recovery.go:96.
- Detail: each scheduler reads a float deadline from the JS state map, validates it as a positive safe integer, and builds a `missionDeadline{RequiredStreams:[0]}` event whose ID is `<prefix>/sceneEpoch/observationEpoch/revision/at`. The bounds differ slightly between copies (`>=1<<53` vs `>9007199254740991`).
- Suggested fix: add `jsSafeInteger(state, key) (int64, bool)` and a `scheduleStateDeadline(ctx, deadlineKey, revisionKey, eventType, guard)` helper.
- Confidence: confirmed

### [LOW] [DUPLICATION] Neutral sequence constructor duplicated, which makes the Sepiks globals test tautological
- Location: v2/internal/bap/devils_lair_sepiks_globals.go:38-43 and devils_lair_scene_generation.go:99-104.
- Detail: both build `SequenceSensorState{StartTick: -1, Marker: 255, Source: nullSensorReference()}`. Only the schema guard differs.
- Suggested fix: have `devilsLairSepiksNeutralSequence` validate the schema and then call `devilsLairNeutralGlobalState`.
- Confidence: confirmed

### [LOW] [DUPLICATION] Device-door helpers duplicated
- Location: v2/internal/bap/echo_chamber.go:153-160, plus the inline `device` closure at echo_chamber.go:236-252. Twins: blighted_chalice.go:168-175, lost_to_light.go:~197-206, regicide_population.go:~66-77. The inline equivalent appears in enemy_of_my_enemy_population.go:144-145, the_dreadnaught.go:276, coming_war.go:183 and promethean_code_population.go:113,117.
- Suggested fix: one `deviceMotionCommand(registry, name, open bool)`.
- Confidence: confirmed

### [LOW] [ARTIFACT] Run label and trial-derived policy in the Dread Patrol interaction comment
- Location: v2/internal/bap/dread_patrol_interaction.go:10-14,73-91
- Detail: "Trial7 observed generation2 echoing the previous generation's accepted revision1 …" justifies forcing the filter challenge to `max(1, generation)`. The behavior is anchored by testdata/dread-patrol-native-rearm.json, but the comment cites a run label rather than the fixture or progress log, and the native rule (revision bound to object generation) is inferred from one trial.
- Suggested fix: cite the fixture and progress log. State the root-cause question: does the native 80802140 interaction revision persist across object generations by design?
- Confidence: confirmed

### [LOW] [INCOMPLETE] Unknown or placeholder values presented as wire data
- Location:
  - v2/internal/bap/equipment_record.go:48-54: 80801069 metadata always `EmptyDefinitionHash`, `0x80000000`; "native purpose remains unknown".
  - director_policy.go:13-54: eleven `UnknownFieldN` values, overrides as raw decimals.
  - entity_authority.go:172: `UnknownKind: 4`.
  - enemy_of_my_enemy.go:106: results phase 6 reuses the `kill_gatekeeper_phase` hash.
  - echo_chamber.go:171-179: southern gate always location 0.
  - devils_lair_sepiks_initialization.go:11-19: guard counts are explicitly policy.
- Detail: most are honestly commented. Listed so they can be tracked as known reconstruction gaps.
- Confidence: confirmed

### [LOW] [DUPLICATION] Identity literals duplicated instead of using existing constants
- Location:
  - v2/internal/bap/director_selection.go:84 `ActivityType: 4110605575` (= `directorActivityTypeStrike`) and :94 `ActivityType: 1299744814` (= `directorActivityTypeCinematic`).
  - devils_lair_scenes.go:3 `devilsLairHash = 4227723344` duplicates `devilsLairActivity.ActivityHash` and is used only by tests (devils_lair_completion_test.go, matchmaking_test.go).
  - devils_lair_scene_generation.go:8 and 180-187 hard-code scene state strings `"aa58dac2"`, `"e54193d4"` and `"16ef45fe"` next to the `devilsSceneIdentities` table that exists for exactly this.
  - Mission files redeclare the common registry: `dreadPatrolCommon`, `dustPalaceCommon`, `echoCommon`, `enemyOfMyEnemyCommon` and `exclusionZoneCommon` all equal `0x4786c0e0`, as do 12+ other files. 190 raw `0x4786c0e0` literals remain in non-test code.
- Suggested fix: one `activityCommonRegistry` constant. Use the named activity-type constants, and look up scene states through `devilsSceneIdentities`.
- Confidence: confirmed

### [LOW] [INCOMPLETE] Production helpers that exist only for tests
- Location:
  - v2/internal/bap/dust_palace.go:324-328 `dustPalaceSpec`, `dustPalaceEffects` ("convenience entry points for existing callers"; callers are only dust_palace_test.go and authored_strike_checkpoint_binding_test.go).
  - dust_palace_population.go:74-76 `dustPalaceBosses` (test only).
  - equipment_projection.go:188,202-205: `buildGameplayEquipmentBody(items, classes ...string)` silently defaults to Titan arrangements. Every production caller (api_inventory.go:156, resource_state.go:425) passes a class; only stored_metadata_test.go:137 relies on the default.
- Suggested fix: move the wrappers into _test.go files and make `class` a required argument.
- Confidence: confirmed

### [LOW] [BUG] Exclusion Zone silently accepts unknown command types
- Location: v2/internal/bap/exclusion_zone.go:263-272
- Detail: `default: return nil, nil`. The equivalent functions in Dread Patrol (dread_patrol.go:259), Echo (echo_chamber.go:279), Enemy (enemy_of_my_enemy.go:158) and Dust (dust_palace.go:212) return an error. A new script command type would be dropped with no error.
- Confidence: possible

### [LOW] [BUG] Dust Palace effect names parsed by their last byte; a malformed name panics
- Location: v2/internal/bap/dust_palace.go:226-247
- Detail: `int(name[len(name)-1]-'0')` feeds `policy.Consoles[number-1]` without a bounds check. "console-0", "console-5", a two-digit suffix or a typo in a game definition would panic the projector instead of returning an error. The names come from trusted game definitions, so this is latent.
- Suggested fix: parse with strconv and bounds-check, or key consoles by effect name.
- Confidence: possible

### [LOW] [BUG] Decode failures and lookup errors swallowed
- Location:
  - v2/internal/bap/dread_patrol_scout.go:28-31: a `DecodeStorySense` error returns nil after the ordinary input succeeded.
  - enemy_of_my_enemy_population.go:139-141: a `sensorNamed` error means "skip door". That is intended for names from other scenes, but it also hides real catalog errors.
  - entity_authority.go:172: the marshal error is discarded. This is safe for the constant `UnknownKind` but brittle.
- Confidence: possible

### [LOW] [INCOMPLETE] Spec rebuilt on every Dread Patrol state lookup
- Location: v2/internal/bap/dread_patrol.go:174-181
- Detail: `dreadPatrolCurrent` calls `dreadPatrolSpec()` on every objective and population projection. That builds 19 scenes, about 90 `fmt.Sprintf` bindings and closures, only to map a scene ID to an index.
- Suggested fix: use a static `map[string]int32` or compute the spec once.
- Confidence: confirmed

### [LOW] [INCOMPLETE] Map iteration in spec building is deterministic only by accident
- Location: v2/internal/bap/enemy_of_my_enemy.go:64
- Detail: `for _, encounter := range enemyOfMyEnemyEncounters` appends bindings in map order. It is stable only because each encounter sits on a distinct bubble. Dust and Echo sort their keys (dust_palace.go:130, echo_chamber.go:57-61).
- Suggested fix: sort the keys here as well.
- Confidence: confirmed

### [LOW] [INCOMPLETE] Vestigial single-element loop
- Location: v2/internal/bap/echo_chamber_population.go:257 `for _, id := range []string{"arena_initial"}`.
- Confidence: confirmed

### [LOW] [BYTESTREAM] Director test helpers scan for a NAT-mask byte pattern and use pass-through wrappers
- Location: v2/internal/bap/director_capture_test.go:227-281
- Detail: `rewriteDirectorActivityStatusPeerTransport` locates 60-byte peer records by searching for `selectedAccountPeerNATMask` and then pokes offsets 8/14/26/32/44. `replaceProtoRawVarintField` and `encodeProtoVarint` are one-line wrappers of `wire.ReplaceRawVarintField` and `binary.AppendUvarint`. `LoadDirectorActivityStatusFixture` and `LoadActivityStateFixture` (104-206) are near-identical scanner loops. Their "missing file → ok=false" branch is effectively dead, because every caller treats `!ok` as fatal.
- Suggested fix: parse the Director status into its protobuf fields and DemonwareSockAddr peers (bapwire has DirectorReservation/DirectorPeer), share one fixture-frame scanner, and inline the wrappers.
- Confidence: confirmed

## Tests

### Low-value or implementation-coupled tests
- devils_lair_sepiks_globals_test.go:10 `TestDevilsLairSepiksNeutralGlobalsMatchNativeCheckpoint`: tautological. "native" is `devilsCheckpointGlobals()`, which the server generates from the same `SequenceSensorState` literal as the value under test. Lines 140-148 of the next test have the same issue. The tracked native capture `captures/ps3/analysis/20260918-devils-lair/checkpoint-globals.json` (frames 9799/9839, with exact fe8501fa:5:22..29 hex) exists and no Go code uses it. **Rewrite** against that fixture.
- devils_lair_waypoints_test.go:55-104: the float bit patterns re-assert the Go literals in devils_lair_waypoints.go, and the fixed bit offsets (3, 14, 22, 77, 205, 237, 244) are a change detector for the encoder. The late phase05/06 waypoints have no native comparison. The retirement half (108-120) is useful. **Rewrite**: keep retirement, compare against a capture if one exists, and otherwise drop the literal re-checks.
- devils_lair_waypoints_test.go:23-35: when frame 8735 has two rows (`{8735,343}`, `{8735,89}`), the loop keeps whichever matching row map iteration visits last. **Fix** by selecting by (frame, size). Confidence: possible.
- devils_lair_sepiks_stream_test.go:46-59: asserts that `devilsSepiksScene` is exactly `global ++ local`, record by record, which ties the test to composition order. **Keep** the readySceneResponses delivery check (61-79). **Relax** the ordering assertion.
- devils_lair_x_hive02_test.go and devils_lair_z_guard_presence_test.go: near-identical (same struct, decode loop and assertion; only the fixture path and sensor differ). They overlap with devils_lair_squad_data_test.go. **Merge** into one table-driven test.
- devils_lair_sepiks_filter_test.go:9: the name says Sepiks, but it pins a Guardian-intro actor filter (fc0e45a3, reassembled-through-first-weapon). **Keep** (good native golden) and **rename**.
- director_selection_test.go: see the HIGH finding. **Rewrite** as one table.
- earth_strike_variants_test.go and dreadnaught_strike_variant_test.go (plus 6 twins): see the HIGH finding. dreadnaught_strike_variant_test.go:31-39 also mutates the package-global `activityDefinitions` map, which would race under t.Parallel. **Merge**.
- echo_chamber_walls_test.go:290-333 and 335-369: the two Reentry tests share about 15 lines of identical setup. **Extract** a helper.
- equipment_projection_test.go:36-102: round-trips `buildGameplayEquipmentBody` through a test decoder written to the same assumptions, with no native 808017fd capture comparison. **Rewrite** against a captured gameplay equipment page if one exists.
- dust_palace_test.go:9 and echo_chamber_test.go:5: "resolves and encodes without error" smoke tests. They are cheap and catch catalog drift. **Keep**, but they are low signal.
- Sense-body builders in tests (`WriteUint(0,10)`, key 32/7/16, schema record, sequence, terminator) are hand-written in 28 places, including dread_patrol_scout_test.go:49-76 and enemy_of_my_enemy_startup_test.go:145-172. **Extract** one `testSenseBody(key, schema, fields, seq)` helper.

### Valuable tests (keep)
- dread_patrol_test.go: checks against installed source pins with sha256-verified raw tags (checksums, phases, descriptor identities, member categories, boss initializer+10, beacon and scout geometry).
- dread_patrol_initialization_test.go: compares against the complete installed roster plus the two native RPCS3 wait-set rosters.
- dread_patrol_interaction_test.go: replays the native rearm fixture end to end.
- dread_patrol_scout_test.go: covers every eligibility gate.
- dread_patrol_completed_race_test.go: covers restoration after the race.
- dreadnaught_combatant_identity_test.go: checks independent initializer bytes against terminal admission.
- dreadnaught_terminal_test.go: covers the death-witness behavior of the full script.
- dust_palace_taken_test.go:65: checks Taken routes, consoles and Flayers against the independent installed contract.
- The echo_chamber_* checkpoint, remover, walls, optional-adds and environment tests: behavioral, with native fixtures and failed-write retry checks. echo_campus_sense_test.go also does truncation fuzzing. echo_carry_sense_test.go checks native carry and deposit.
- enemy_of_my_enemy_test.go and enemy_of_my_enemy_startup_test.go: source contract plus a real startup lifecycle.
- entity_authority_lifecycle_test.go: ordering, failed delivery, epoch wrap and namespace separation.
- devils_lair_projection_test.go: audited native fixture integrity and rejection of damaged fixtures.
- devils_lair_sepiks_reinforcements_test.go:13: AA vitality admission and rejection cases.
- director_selection_test.go:19-46 and 288-303: wire-order independence, malformed rejection, no session mutation.
- director_generation_test.go: the social category policy.

### Missing behavior coverage
- The ordinary (non-Taken) Dust Palace encounter selectors and attachments, consoles and Flayers have no independent installed-contract test. Only Taken has one (dust_palace_taken_test.go:65).
- The Echo Chamber arena-hazard removal is pinned as policy, but nothing records or tests the expected retail hazard behavior. That gap is the root-cause question in the workaround finding above.
- `BuildEquippedWeaponUpdate` has no tests (and no callers).
- `exclusionZoneEffects` with an unknown command type, and Dust Palace effects with malformed console names, are untested.
- `echoChamberSouthernGate` defaults a missing `southernGate` to 0, and no test covers that.

## Files reviewed
- v2/internal/bap/devils_lair_projection_fixture_test.go: clean (strong audited loader)
- v2/internal/bap/devils_lair_projection_test.go: clean, valuable
- v2/internal/bap/devils_lair_scene_generation.go: 3 findings (Sepiks duplication, lifetime constants, literal scene states)
- v2/internal/bap/devils_lair_scenes.go: 1 finding (devilsLairHash duplicate)
- v2/internal/bap/devils_lair_sepiks_filter_test.go: misnamed, good golden
- v2/internal/bap/devils_lair_sepiks_fixed_boss_test.go: clean (bit-level, capture-anchored)
- v2/internal/bap/devils_lair_sepiks_globals.go: 1 finding (duplicate neutral sequence)
- v2/internal/bap/devils_lair_sepiks_globals_test.go: tautological test
- v2/internal/bap/devils_lair_sepiks_initialization.go: 1 finding (duplicated initializer); placeholder guard counts
- v2/internal/bap/devils_lair_sepiks_initialization_test.go: clean
- v2/internal/bap/devils_lair_sepiks_reinforcements.go: hard-coded sensor key; file name does not match content
- v2/internal/bap/devils_lair_sepiks_reinforcements_test.go: clean, valuable
- v2/internal/bap/devils_lair_sepiks_stream_test.go: order-coupled assertion
- v2/internal/bap/devils_lair_squad_data.go: clean
- v2/internal/bap/devils_lair_squad_data_test.go: overlaps with the x/z tests
- v2/internal/bap/devils_lair_travel_test.go: clean
- v2/internal/bap/devils_lair_variant_checkpoint_test.go: clean
- v2/internal/bap/devils_lair_variants.go: clean
- v2/internal/bap/devils_lair_waypoints.go: clean (literal HUD targets with provenance)
- v2/internal/bap/devils_lair_waypoints_test.go: change detector plus possible map-order issue
- v2/internal/bap/devils_lair_x_hive02_test.go: near-duplicate
- v2/internal/bap/devils_lair_z_guard_presence_test.go: near-duplicate
- v2/internal/bap/director_capture_test.go: 1 finding (bytestream scan, duplicate loaders, wrappers)
- v2/internal/bap/director_generation_test.go: clean, valuable
- v2/internal/bap/director_policy.go: unknown-field placeholders (LOW)
- v2/internal/bap/director_selection.go: literal activity types (LOW)
- v2/internal/bap/director_selection_fixtures_test.go: clean
- v2/internal/bap/director_selection_test.go: HIGH duplication
- v2/internal/bap/dread_patrol.go: 3 findings (shared-pattern duplication, deadline duplication, spec rebuild)
- v2/internal/bap/dread_patrol_completed_race_test.go: clean, valuable
- v2/internal/bap/dread_patrol_initialization_test.go: clean, valuable
- v2/internal/bap/dread_patrol_interaction.go: run-label comment (LOW)
- v2/internal/bap/dread_patrol_interaction_test.go: clean, valuable
- v2/internal/bap/dread_patrol_population.go: clean (magic bubble*8 indices)
- v2/internal/bap/dread_patrol_scout.go: hard-coded sensor index; swallowed decode error
- v2/internal/bap/dread_patrol_scout_test.go: clean, valuable (duplicated body builder)
- v2/internal/bap/dread_patrol_test.go: clean, valuable
- v2/internal/bap/dreadnaught_combatant_identity_test.go: clean, valuable
- v2/internal/bap/dreadnaught_strike_variant_test.go: duplicate test; mutates a global
- v2/internal/bap/dreadnaught_terminal_test.go: clean, valuable
- v2/internal/bap/dust_palace.go: 3 findings (duplication, digit parse, test-only wrappers)
- v2/internal/bap/dust_palace_population.go: test-only wrapper
- v2/internal/bap/dust_palace_taken.go: clean
- v2/internal/bap/dust_palace_taken_test.go: clean, valuable
- v2/internal/bap/dust_palace_test.go: smoke test
- v2/internal/bap/earth_strike_variants_test.go: duplicate test
- v2/internal/bap/echo_campus_sense_test.go: clean, valuable
- v2/internal/bap/echo_carry_sense_test.go: clean, valuable
- v2/internal/bap/echo_chamber.go: 3 findings (duplication, hard-coded refs, inline device closure)
- v2/internal/bap/echo_chamber_boss_lifetime_test.go: clean, valuable
- v2/internal/bap/echo_chamber_checkpoint_test.go: clean, valuable
- v2/internal/bap/echo_chamber_environment.go: MED workaround
- v2/internal/bap/echo_chamber_environment_test.go: clean (pins the workaround against an independent fixture)
- v2/internal/bap/echo_chamber_optional_adds_projection_test.go: clean, valuable
- v2/internal/bap/echo_chamber_population.go: 2 findings (hard-coded refs, vestigial loop)
- v2/internal/bap/echo_chamber_registration_test.go: clean (the best of the alias tests)
- v2/internal/bap/echo_chamber_remover_test.go: clean, valuable
- v2/internal/bap/echo_chamber_test.go: smoke test
- v2/internal/bap/echo_chamber_walls.go: clean
- v2/internal/bap/echo_chamber_walls_test.go: duplicated setup
- v2/internal/bap/echo_chamber_window.go: deadline duplication
- v2/internal/bap/enemy_of_my_enemy.go: 2 findings (duplication, unsorted map iteration)
- v2/internal/bap/enemy_of_my_enemy_population.go: swallowed lookup error; hard-coded member hash
- v2/internal/bap/enemy_of_my_enemy_startup_test.go: clean, valuable (duplicated body builder)
- v2/internal/bap/enemy_of_my_enemy_test.go: clean, valuable
- v2/internal/bap/entity_authority.go: clean (ignored marshal error, LOW)
- v2/internal/bap/entity_authority_lifecycle_test.go: clean, valuable
- v2/internal/bap/equipment_dyes.go: clean
- v2/internal/bap/equipment_dyes_test.go: clean
- v2/internal/bap/equipment_projection.go: 3 findings (dead export, duplicate walker, variadic default)
- v2/internal/bap/equipment_projection_test.go: one round-trip test with low value
- v2/internal/bap/equipment_record.go: unknown metadata constants; redundant validation also in buildGameplayEquipmentBody
- v2/internal/bap/exclusion_zone.go: 2 findings (duplication, silent default)

---
<!-- files: v2/internal/bap/exclusion_zone_actor_input_test.go .. v2/internal/bap/ghost_link_sensor_state_test.go -->
# Chunk 07 findings

## Summary
The mission files in this chunk (Exclusion Zone, Eye of a Gate Lord, Fallen SABER, First Firewall, Fist of Crota, Garden's Spire) are coherent and well guarded, but each one hand-copies the same cohort, fixed-actor, objective and lifetime code with different constants. Across the package there are 9 copies of `*CohortCommands`, 17 per-mission `*FixedActor` structs and about 50 aliases of the `0x4786c0e0` common registry. The generated-completion header (80801796) has four separate encoders, and one of them uses a fragile shifted-sequence byte layout. `fireteam.go` hand-writes bit layouts even though typed `bapwire` codecs already exist. I found no high-confidence correctness bug. The two plausible ones are map aliasing between the old and new core during mission transport replacement, and map iteration order leaking into Gate Lord's wire output. The tests are mostly real behaviour tests that run actual inputs through production handlers. The exceptions are `fixtures_test.go` (change-detectors on test-only loaders) and several near-duplicate per-mission test scaffolds.

## Findings

### [BUG-MED] [BUG] Replacement mission core shares mutable maps with the retired core
- Location: v2/internal/bap/generated_mission_binding.go:80-100, 131-133, 211-213
- Detail: `resumeGeneratedMission` copies state from `previous.selectedCore` into the new core by plain assignment: `core.MissionAuthority, core.SensorAuthority = old.MissionAuthority, old.SensorAuthority`, `core.VisitedScenes = old.VisitedScenes`, `core.PhaseScenes = old.PhaseScenes`, `s.restorationSent = previous.restorationSent`, `s.guardianDropships = previous.guardianDropships`. The code clones only some fields (`Guardian.observed`, `City.observed`, and `MissionAuthority` only in the readmission branch). Both sessions therefore hold the same maps, and each session protects them with its own `mu`.
- Evidence: The function's own comment at :160-163 says the old core can still be modified after it closes ("A late successful receipt already removed its prepared publication from the old core"). The only gate is `previous.closed.Load()` (:74), which does not prove that the old session's goroutines are done with its core. Scenario: a late write receipt on the old transport (holding `previous.mu`) updates `old.MissionAuthority` while the new session (holding `s.mu`) publishes from the same map. That is a concurrent map read/write.
- Suggested fix: Add a `selectedAccountCore.cloneForResume()` method next to the core definition that deep-copies every map/slice field. Use it here instead of copying fields one by one. This also removes a 175-line block that every new core field has to remember to update.
- Confidence: possible

### [HIGH] [DUPLICATION] Per-mission population, fixed-actor and objective code copied across about 50 mission files
- Location: v2/internal/bap/exclusion_zone_population.go:40-68, gardens_spire_population.go:88-124, eye_gate_lord_population.go:48-87; twins at buried_city_population.go:83, the_archive_population.go:74, rising_tide_population.go:83, black_garden_population.go:148, scourge_of_winter_population.go:58, and the shared mission_encounter.go:18 `missionEncounterCommands`.
- Detail: Every `<mission>CohortCommands` repeats the same steps: look up cohort → `destinationPackageScene(catalog, Map*8)` → for each group: `missionSquadMembers` → zero the counts if `clearedGroups[name]` → attach the matching fixed actors → `missionSquadCommands(..., true)`. Only the catalog string, the cohort map and the fixed-actor table change. `missionEncounterCommands` exists but cannot express "cleared" or fixed actors, so most missions bypass it. Related copies:
  - Fixed-actor tables: 17 near-identical structs (`gateLordFixedActor`, `fistOfCrotaFixedActor`, `gardensSpireFixedActor`, ... `grep "type [a-zA-Z]*FixedActor struct"`).
  - Objective activation: "lifetime + loop objectives, set Phase=3 + one waypoint" appears in `gateLordObjectiveCommands` (eye_gate_lord.go:199), `gardensSpireObjectiveCommands` (gardens_spire.go:269), `fistOfCrotaObjective` (fist_of_crota.go:144), `firstFirewallEffects` (first_firewall.go:157-175), and 49 files contain `.Phase = 3`.
  - `*SceneMap`/`*PlayerTokens` helpers: 20 copies.
  - Common registry: `gateLordCommon`, `firstFirewallCommon`, `fistCrotaCommon`, `gardensSpireCommon` (and about 50 more) all equal `0x4786c0e0`, and many files also use the raw literal.
- Evidence: Diff `exclusionZoneCohortCommands` against `gardensSpireCohortCommands`: identical apart from the fixed-actor loop and the catalog string. `buriedCityCohortCommands` matches Garden's Spire except that it *replaces* rather than appends `FixedActors` (buried_city_population.go:108 vs gardens_spire_population.go:113). That divergence shows how copies drift.
- Suggested fix: Extend `missionEncounter` with optional `FixedActors []missionFixedActorBinding`, and add `missionCohortCommands(catalog, encounter, cleared map[string]any, clearedActors map[string]any, retire bool)`. Give fixed actors one shared struct. Add a shared `missionObjectiveTable` type with an `activate(id)` method that returns the lifetime and objective commands. Define one `commonRegistry` constant.
- Confidence: confirmed

### [MED] [DUPLICATION] [BYTESTREAM] Four encoders for the 80801796 generated-completion header
- Location: v2/internal/bap/generated_completion.go:7-15 (`writeGeneratedCompletionHeader`); twins at v2/internal/bap/packets.go:543-560 (`GeneratedStatus`, `SequenceTag: 0x18`, byte-poked `ServerSequence`), packets.go:~566-585 (`CreateCharacterResponse.Marshal`), internal/bapwire/generated_profile.go:124-131 (`GeneratedProfileResponse.Marshal`, which re-encodes Result+1 and the biased Sequence).
- Detail: `GeneratedStatus` stores the 4-bit result and the top nibble of the biased sequence as the opaque byte `0x18`. It then expects callers to pass `version<<4` as `ServerSequence`. Callers mix conventions: `NewGeneratedStatus(tok, s.nextGeneratedSequence())` (which is pre-shifted, start 0x370, step 0x10), `last<<4` (character_change.go:78), `seq<<4` (settings.go:150), and `0` (bounties.go:83). generated_responses.go:45 meanwhile passes `int32(s.nextGeneratedSequence() >> 4)` to the typed profile encoder. `generated_completion_test.go:34-42` itself shows that an unshifted value leaks into the padding bits ("legacy pseudo-failure").
- Evidence: Same handlers emit both forms, e.g. bounties.go:83 (`NewGeneratedStatus(..., 0)`) vs :86 (`buildGeneratedFailure`).
- Suggested fix: One typed `GeneratedCompletion{Token, Result uint8, Version int32}` encoder, preferably in `internal/bapwire` next to `generatedResponseBody`. Store the session's generated sequence unshifted, delete `GeneratedStatus.SequenceTag`/`ServerSequence`, and have the profile, create-character and loot code paths share the header writer.
- Confidence: confirmed

### [MED] [BYTESTREAM] Fireteam join target and public join state are hand bit-written although typed bapwire codecs exist
- Location: v2/internal/bap/fireteam.go:29-73 (`decodeFireteamTarget` reads a length byte and 78 raw bytes by hand), :75-97 (link and row bodies built as `WriteBit/WriteUint(account,64)/WriteUint(target,64)`), :168-204 (`decodePublicJoinState` keeps 808018db as raw bytes and merges via `copySchemaBits`/`mergeSparseSchema`; `publicJoinStateChild` writes `WriteUint(0,4)` for "compact fields 0..3 absent").
- Detail: `internal/bapwire/resource_lifecycle.go` already defines `PublicJoinState` (+`ParsePublicJoinState`, `WriteTo`) and `ParticipationTarget.WriteTo`. resource_lifecycle.go:100-108 in this package already parses `s.publicJoinState` with that typed codec. As a result the same value is both raw-merged bytes and a typed struct in different paths. The join-target link row (`8080192c`) and the compact-activity prefix have no named type at all.
- Suggested fix: Store `bapwire.PublicJoinState` in the session and merge field-wise (each field is optional). Add a `ParseParticipationTarget` next to its writer, and named structs for the 8080192c link row and the compact-activity child, so the 4-bit "fields absent" prefix is no longer a literal.
- Confidence: confirmed

### [MED] [DUPLICATION] `gateLordFixedCommands` re-implements `missionSquadCommands` fixed-actor validation
- Location: v2/internal/bap/eye_gate_lord_population.go:89-132; twin v2/internal/bap/mission_population.go:63-118
- Detail: It repeats the same steps (squad lookup and index check, actor existence, member-hash parse and match, zero demand). The only reason is that it needs a cross-registry or hard-coded AI objective: `SensorReference{gateLordCampus, 3, 0}` (a magic index, not resolved by name) or `{gateLordMission, 3, 16}`. It also hand-builds `missionRoutedSquadState(objective,1,0,[]int16{0})`, which is exactly the existing `fixedActorSquadState` helper (fixed_actor_population.go:7).
- Suggested fix: Add an optional `ObjectiveOverride *SensorReference` (resolved by name where possible) to `missionSquadDefinition` and call `missionSquadCommands`.
- Confidence: confirmed

### [MED] [DUPLICATION] `fallenSaberPopulation` is a parallel form of `missionEncounter`
- Location: v2/internal/bap/fallen_saber_population.go:14-91; twin v2/internal/bap/mission_encounter.go:5-43
- Detail: It is the same data with map, registry and objective repeated on every row, and the same loop (`destinationPackageScene` → `missionSquadMembers` → `missionSquadCommands`). Every SABER population uses a single map bubble, registry and objective per name, so it can be a `missionEncounter`. fallen_saber.go:276-281 (`warsat_retry`) also rebuilds a zero-demand restart that `missionEncounterCommands(..., retire=true)` already produces, except for routing fields.
- Suggested fix: Convert to `map[string]missionEncounter` and call `missionEncounterCommands`.
- Confidence: confirmed

### [MED] [WORKAROUND] [INCOMPLETE] Device/door motion polarity is still unvalidated in several missions
- Location: v2/internal/bap/fallen_saber.go:80 ("Ordinary native validation remains pending"), :177-179 ("Preserve native authored motion until scan/open polarity is proved; a zero revision never invokes the motion setter"), :238-240 ("visible polarity still requires a native strike trial"); first_firewall_population.go:151-152 ("Target polarity remains subject to native validation"); exclusion_zone_population.go:88-89 ("actual motion and passage require native proof"); gardens_spire_population.go:210-211 ("presentation demand is reconstruction").
- Detail: Door and object targets 0/1 for family 22 and family 4 channel 2 are assumed. SABER's `saberDeviceInitial` sets `Revision = 1` on every bunker door at construction, which invokes the motion setter with a guessed polarity. Meanwhile map 15 deliberately leaves revision 0 to avoid that.
- Root-cause question: Does target 1 mean open for each controller class (family 22 channel 0 vs object channel 2), and is the meaning per-door?
- Evidence that would settle it: One RPCS3 trial per mission that captures the native door position/collision after a revision-1 target-0 vs target-1 publication. Alternatively, a Ghidra read of `005bca7c→005ba408` endpoint semantics.
- Confidence: confirmed (documented as unproven)

### [MED] [INCOMPLETE] Missions disagree on the snapshot schema for "cleared" state
- Location: v2/internal/bap/fist_of_crota_population.go:77-83 (`snapshot["squads"][name]["cleared"]`) vs exclusion_zone_population.go:49, gardens_spire_population.go:97, eye_gate_lord_population.go:57 (`snapshot["clearedGroups"][name]`)
- Detail: Fist of Crota is the only one of these missions that reads a different state shape, so a shared cohort helper cannot simply be dropped in. Also, `fistOfCrotaCohortCommands` (:76) does `encounter := fistOfCrotaEncounters[id]` with no `ok` check: an unknown id silently returns no commands, whereas the other missions return an error.
- Suggested fix: Normalise on `clearedGroups` in the JS policy, and return an error for unknown cohort ids.
- Confidence: confirmed

### [LOW] [BUG] Map iteration order leaks into Gate Lord wire output and binding order
- Location: v2/internal/bap/eye_gate_lord_population.go:173 (`for cohortID, cohort := range gateLordCohorts` on "finished"); v2/internal/bap/eye_gate_lord.go:86 (scene bindings built by ranging over the `gateLordCohorts` map)
- Detail: On map 13, "finished" retires both the `steps` and `boss` cohorts in random order, so the order of sensor records in the published batch varies from run to run. Frozen retry is unaffected because it replays the stored bytes, but traces and goldens are not reproducible. Garden's Spire uses an explicit `gardensSpireCohortOrder` and SABER sorts its names, so the author clearly intended determinism elsewhere. Exclusion Zone, Scourge of Winter and The Archive have the same binding-order pattern (exclusion_zone.go:98, scourge_of_winter.go:79, the_archive.go:86).
- Suggested fix: Give each mission an ordered cohort slice, or sort the keys.
- Confidence: confirmed (nondeterminism); impact low

### [LOW] [BUG] `resourceJoinGeneration` of the new session is read without `s.mu`
- Location: v2/internal/bap/generated_mission_binding.go:74 (`previous.resourceJoinGeneration != s.resourceJoinGeneration` while holding only `a.mu` and `previous.mu`)
- Detail: Writes happen under `s.mu` (activity_service_lease.go:80, :176; activity_resource_state.go:345). This is probably safe because the admitting goroutine owns `s`, but it does not follow the locking convention the field is documented with.
- Confidence: possible

### [LOW] [INCOMPLETE] `gardensSpireEffects` silently ignores unsupported command types
- Location: v2/internal/bap/gardens_spire.go:299-300 (`default: return nil, nil`)
- Detail: Every other mission in this chunk returns an error for an unknown projection type (eye_gate_lord.go:247, first_firewall.go:155, fist_of_crota.go:177, fallen_saber.go:355). If someone later adds `objective.complete` to the Garden's Spire capability list, it would be dropped without any signal.
- Confidence: confirmed

### [LOW] [ARTIFACT] Opaque captured constants without provenance
- Location: v2/internal/bap/generated_responses.go:16, :20, :46 (`Unknown00: 0x7fffffffffffffff`, `Unknown2DC: 14`, profile `Unknown10: 0x98895613, Unknown14: 0x9f5b1e4d`); first_firewall.go:17 (`ActivityType: 0x6b5d0665`, while every other mission uses a named `directorActivityType*` constant); first_firewall.go:49 (`Flag: 3407, From: time.Unix(1465290000, 0)`, where the Crota's End twin cites notes/crotas-end.md); first_firewall.go:113 and fist_of_crota.go:121 (unnamed registries `0x1a6154a3`, `0xda7309d3`).
- Detail: The summary comment covers Unknown00/2DC. The profile `Unknown10/14` values are replayed capture words with no explanation and no test of their meaning.
- Suggested fix: Name these values and cite their source. Add `directorActivityTypeQuest` (or whatever 0x6b5d0665 is).
- Confidence: confirmed

### [LOW] [ARTIFACT] `UseRewardPackageRequest.Tail` is a byte-aligned slice of a bit-packed record
- Location: v2/internal/bap/generated.go:66 (`Tail: append([]byte(nil), payload[10:]...)`)
- Detail: Bit 80 falls inside `PackageKey` (bits 17-80), so `Tail` mixes the last key bit, RawKind, Count and padding. It is only used for debug logging (server.go:1243), yet frame_test.go:127 asserts its exact value.
- Suggested fix: Drop `Tail`, or log the decoded fields instead.
- Confidence: confirmed

### [LOW] [WORKAROUND] Client-symptom comments in fireteam/resume paths
- Location: v2/internal/bap/fireteam.go:164-167 ("Replaying the launch tuple leaves an already loaded friend's menu stuck at 'Fireteam is Matchmaking'"); generated_mission_binding.go:181-186 ("Merely restoring sensors leaves a player without an avatar..."), :216-218 ("epoch zero leaves the client waiting for every initial record").
- Detail: The resume comments cite native functions (`003adf8c`/`0072932c`), so they are reasonably grounded. The fireteam one is a pure observed symptom.
- Evidence that would settle it: A hardware two-console capture of the C02be/808018db sequence during friend join, to confirm that server echo is never expected.
- Confidence: likely

## Tests

### Low-value / implementation-coupled tests
- v2/internal/bap/fixtures_test.go:11-210 `TestPrimaryTowerFixtureSourcesUseNoPeerGoldCapture`: restates the fixture → source mapping using four nearly identical 40-line if-chains over four maps. It catches only edits to the test-only fixture tables. **Rewrite** as one table, or delete.
- v2/internal/bap/fixtures_test.go:212-780 `TestLoad*Fixture` (about 12 tests): assert frame orders, contexts, response lengths and header hex of *test-only* loaders (`generated_capture_test.go`, `capture_fixture_reader_test.go`). These are change-detectors on test infrastructure. **Collapse** into one smoke test per loader. Keep the endpoint-rewrite assertions (:740-760, :791-799), which test production rewrite helpers.
- v2/internal/bap/fist_of_crota_test.go:438-446 `TestFistOfCrotaBladeDeathResponseNamesActualSwordEntity`: only compares fixture bytes to literals and exercises no implementation. **Delete**, or tie it to code that uses the sword entity.
- v2/internal/bap/fallen_saber_hud_test.go:40-64: the first half validates only the fixture's localized strings. The second half is fine. **Trim**.
- v2/internal/bap/fallen_saber_shore_scan_native_test.go:245-253 compares a delivered record to `missionCommandRecord(expected)` (the same encoder, so tautological) and then to a hex golden. fallen_saber_coolant_blocker_test.go:56 has a similar golden ("independent normal typed golden"). Both goldens appear to come from the implementation's own output, not a capture. **Keep the structural asserts; drop or re-source the goldens.**
- v2/internal/bap/frame_test.go:121-166 `TestGeneratedRequestParsers` asserts `Tail` hex (see the finding above). Also, frame_test.go mostly tests packets.go builders, not frame.go, so its file name is misleading.
- Near-duplicates:
  - fallen_saber_variants_test.go:11-60 vs fallen_saber_registration_test.go:15-122: both launch every SABER alias and check its completion identity. The variants test hard-codes levels that the registration test checks against the manifest. **Merge** the checkpoint Reset/Generate loop into the registration test.
  - exclusion_zone_actor_input_test.go:62-127 vs gardens_spire_actor_input_test.go:170-235 (and buried_city_actor_input_test.go): an identical `*EncodedTerminal` bit-poking helper that differs only in the combatant constant. **Extract** `encodeActorTerminal(t, captured, combatant, member)`.
  - exclusion_zone_test.go vs gardens_spire_test.go: parallel fixture structs and `*SourceWord`/`*Hex` helpers. There are 14 copies of the word/hex helpers across the package (`grep "SourceWord(t\|) word(t"`). **Extract** one generic source-contract fixture.
  - `saberShoreSenseBody` (fallen_saber_shore_scan_publication_test.go:57) is one of 21 test files that hand-encode a story-sense header (`Variant+1), 7)`). **Add** a shared test encoder.
- Tests that mutate the global `activityDefinitions` (eye_gate_lord_test.go:201-214, gardens_spire_startup_test.go:17-25, fallen_saber_variants_test.go:26-34) cannot run in parallel. Prefer an injected definition table.
- The SHA-pinned runtime content checks (exclusion_zone_test.go:125-130, eye_gate_lord_test.go:224-233, gardens_spire_test.go:130-135, fist_of_crota_test.go:96-105) and the `DeepEqual(scene.Sensors, source.RawSensors)` roster copies are provenance pins. They break on any catalog regeneration. Keep them, but expect churn.
- Minor test logic: eye_gate_lord_test.go:401/411 and fist_of_crota_test.go:217 assign `found`/`valid = ...` inside the loop instead of OR-ing, so a later non-matching row can mask an earlier match.
- Path inconsistency: first_firewall_test.go:27 uses `../../testdata/...` (v2/testdata) while :118 uses `resolveRepoRelativePath`, and other tests use `../../../testdata/...` (repo-root testdata). There are two research roots. All the referenced files are tracked.

### Valuable tests (keep)
- frame_test.go:47-81: EOF vs truncation framing at the frame boundary.
- fireteam_test.go:75-167: peer subscription, contiguous sequences, revoke on close, unsubscribe.
- Exclusion/Fist/Gardens/Gate Lord admission flows (exclusion_zone_startup_test.go, fist_of_crota_test.go:325, gardens_spire_startup_test.go:16, eye_gate_lord_test.go:124): real C03 → Current → Ready → Started through production handlers.
- Frozen whole-write retry tests (exclusion_zone_test.go:329, eye_gate_lord_test.go:34, eye_gate_lord_registration_test.go:174, fallen_saber_shore_scan_*).
- fallen_saber_shore_scan_native_test.go:195: a recorded 31-frame native scan sequence that drives motion exactly once.
- fallen_saber_capture_integration_test.go: native owner transition persisted to SQLite with no rewards granted.
- ghost_link_sensor_state_test.go: authority encoding checked against an independent native schema descriptor; sense rejection matrix.
- fallen_saber_registration_test.go: aliases checked against an independent manifest.
- generated_completion_test.go:45: denial paths carry an application failure.
- generated_mission_binding_test.go:58/151: lease ownership and City completion persistence across handoff. These sit in a misnamed file.

### Missing behavior coverage
- `exclusionZonePopulation` / `gardensSpirePopulation`: zeroing of cleared groups and actors, and the `finished` / `key-earned` paths. No direct tests; only integration paths reach them. Fist has an equivalent test (fist_of_crota_test.go:411).
- `gateLordPopulation("finished")` retire path, and its order determinism.
- `subscribeFireteamTarget` 256-subscription cap; subscribing to an offline key (empty target).
- `ReadFrame` bad marker and over-limit body.
- `ParseCreateCharacterRequest` out-of-range race, gender and class codes.
- `resumeGeneratedMission` load-backlog reopen branch (:164-180) and the readmission avatar-reload branch (:181-194). These may be covered elsewhere; I did not see them exercised in this chunk.

## Files reviewed
- v2/internal/bap/exclusion_zone_actor_input_test.go: duplicate terminal-encoder helper
- v2/internal/bap/exclusion_zone_population.go: cohort duplication, polarity comment
- v2/internal/bap/exclusion_zone_startup_test.go: clean, valuable
- v2/internal/bap/exclusion_zone_test.go: duplicated fixture scaffolding, SHA pins
- v2/internal/bap/exclusion_zone_vent_input_test.go: clean, valuable
- v2/internal/bap/eye_gate_lord.go: map-ordered bindings, duplicated objective pattern
- v2/internal/bap/eye_gate_lord_population.go: map-iteration order, `gateLordFixedCommands` duplication, magic objective ref
- v2/internal/bap/eye_gate_lord_registration_test.go: clean, valuable
- v2/internal/bap/eye_gate_lord_test.go: global-mutation helper, loop-overwrite nit
- v2/internal/bap/fallen_saber.go: polarity/validation pending, otherwise solid
- v2/internal/bap/fallen_saber_capture_integration_test.go: valuable (adapted fixture, clearly labelled)
- v2/internal/bap/fallen_saber_checkpoint_test.go: clean, valuable
- v2/internal/bap/fallen_saber_coolant_blocker_test.go: self-derived hex golden
- v2/internal/bap/fallen_saber_ghost_native_test.go: clean
- v2/internal/bap/fallen_saber_hud_test.go: first test half fixture-only
- v2/internal/bap/fallen_saber_population.go: parallel `missionEncounter` duplicate
- v2/internal/bap/fallen_saber_population_test.go: clean
- v2/internal/bap/fallen_saber_projection_test.go: clean (encodability sweep)
- v2/internal/bap/fallen_saber_registration_test.go: valuable
- v2/internal/bap/fallen_saber_shore_scan_native_test.go: valuable; tautological encoder compare plus golden
- v2/internal/bap/fallen_saber_shore_scan_publication_test.go: hand sense encoder duplicate
- v2/internal/bap/fallen_saber_variants_test.go: near-duplicate of registration test
- v2/internal/bap/fireteam.go: hand bitstreams despite bapwire codecs; symptom comment
- v2/internal/bap/fireteam_test.go: valuable
- v2/internal/bap/first_firewall.go: opaque activity type, registry, availability constants
- v2/internal/bap/first_firewall_population.go: polarity comment; otherwise clean
- v2/internal/bap/first_firewall_test.go: inconsistent fixture path resolution
- v2/internal/bap/fist_of_crota.go: duplicated objective pattern, unnamed registry
- v2/internal/bap/fist_of_crota_population.go: divergent cleared-state schema, unchecked map lookup
- v2/internal/bap/fist_of_crota_test.go: fixture-only test, loop-overwrite nit
- v2/internal/bap/fixed_actor_population.go: clean (helper not reused by Gate Lord)
- v2/internal/bap/fixture_connection_test.go: clean
- v2/internal/bap/fixtures_test.go: large change-detector suite on test-only loaders
- v2/internal/bap/frame.go: clean
- v2/internal/bap/frame_test.go: valuable framing tests; misnamed grab-bag; Tail assert
- v2/internal/bap/gardens_spire.go: silent `default nil` in Effects; duplicated objective pattern
- v2/internal/bap/gardens_spire_actor_input_test.go: duplicate terminal-encoder helper
- v2/internal/bap/gardens_spire_population.go: cohort and fixed-actor duplication
- v2/internal/bap/gardens_spire_startup_test.go: valuable; global mutation
- v2/internal/bap/gardens_spire_test.go: duplicated fixture scaffolding, SHA pins
- v2/internal/bap/generated.go: Tail artifact; otherwise clean
- v2/internal/bap/generated_capture_test.go: test-only loaders (fine)
- v2/internal/bap/generated_completion.go: one of four completion-header encoders
- v2/internal/bap/generated_completion_test.go: valuable
- v2/internal/bap/generated_mission_binding.go: map aliasing (possible race), 175-line manual field copy, unlocked read
- v2/internal/bap/generated_mission_binding_test.go: valuable; City test misplaced
- v2/internal/bap/generated_responses.go: opaque profile constants, shifted-sequence convention
- v2/internal/bap/generated_responses_test.go: valuable; misplaced Guardian selection test
- v2/internal/bap/ghost_link_sensor_state.go: clean
- v2/internal/bap/ghost_link_sensor_state_test.go: clean, valuable

---
<!-- files: v2/internal/bap/global_activity_state.go .. v2/internal/bap/inventory_mutation_test.go -->
# Chunk 08 findings

## Summary
This chunk covers the Guardian intro mission (handlers, cue timers, the 2,200-line command table and the scene table), the two single-film cinematic adapters (Hangar Stakes, Hero's Return), the installed-strike catalog, and account and vault inventory serialization. The structured codecs are sound: global activity state, interaction incidents and mission-sensor retention. Delivery and replacement are well tested.

The main problems:
- **Duplication.** Five near-identical single-film cinematic adapters (and their test files), plus large copy-paste literal blocks in `guardian_effect_commands.go` and `guardian_scene_commands.go`.
- **Replayed state.** Revision and argument counters copied from the capture are hard-coded instead of derived from retained authority.
- **Empirical timing.** The Ghost/lights scene runs on wall-clock delays, and a keepalive workaround covers an unrecovered client receive timeout.
- **Disconnect risk.** The Guardian dispatch path does not filter `errStoryStreamPending`, so transient "pending" conditions become protocol-error disconnects.
- **Dead parameter.** Every `handlePrivateBubble` caller passes a `sceneFor` callback that returns nil, so the pending-scene branch never runs.

## Findings

### [BUG-MED] [BUG] Guardian selected-account path propagates `errStoryStreamPending`, which closes the connection
- Location: v2/internal/bap/server.go:1627-1628 (`return s.handleGuardianSelectedAccount(...)`). Compare v2/internal/bap/story_generation.go:38-43, where `handleGeneratedStory` converts `errStoryStreamPending` to nil.
- Detail: every error returned from `handleSelectedAccount` ends the session (server.go:689-693: `reason = "protocol_error"`, then `return`). Several Guardian paths return `errStoryStreamPending` as a retry signal, not as a protocol violation:
  - guardian_final.go:66 and :72: the load or ownership changed between the two lock windows in `advanceGuardianFinalLoad`.
  - guardian_projection.go:53: "earlier mission effect remains due" whenever `len(a.storyPending)!=0 || core.MissionPublishing`. This can be reached from `advanceGuardianScene`, `guardianDropshipInput` and `handleGuardianIncident` while another plan is retained.
  - guardian_startup_publication.go:42,63,67.
  The generic story path deliberately swallows this sentinel. The Guardian path does not, so a transient ordering condition drops the client.
- Evidence: `handleGuardianSelectedAccount` returns these errors unchanged (guardian.go:229-287), and no wrapper filters them.
- Suggested fix: wrap `handleGuardianSelectedAccount` with the same `errors.Is(err, errStoryStreamPending) -> nil` defer used by `handleGeneratedStory`. Alternatively, have the cue and dropship loops stop silently on pending. Add a test that sends a C06 while an earlier effect plan is retained.
- Confidence: likely (the inconsistency is confirmed; how often it occurs live is unverified)

### [BUG-MED] [BUG] Replacement session aliases the old session's `restorationSent` and `guardianDropships` maps under different mutexes
- Location: v2/internal/bap/generated_mission_binding.go:212-215 (Guardian state; outside this chunk). Writers include guardian_projection.go:130-133, guardian_dropships.go:61-71 and guardian_generation.go:241-254.
- Detail: `s.restorationSent = previous.restorationSent` and `s.guardianDropships = previous.guardianDropships` share the same maps between the old and new `Session`. `previous` fields are read without `previous.mu`. The continuation `finish` (guardian_projection.go:125-133) can still write `owner.target.restorationSent[...]` on the old session under `old.mu` while the replacement reads or writes the same map under `new.mu`. That is a concurrent map write, which Go treats as fatal.
- Evidence: the old session is only marked `closed`, and in-flight handlers are not joined. `storyDeliveryOwner.target` can be the old session.
- Suggested fix: clone the maps (`maps.Clone`) when transferring, read `previous` fields under `previous.mu`, and move Guardian progress flags onto the activity or core instead of the `Session`.
- Confidence: possible

### [HIGH] [DUPLICATION] Five near-identical single-film cinematic adapters
- Location: v2/internal/bap/hangar_stakes.go:1-140 and v2/internal/bap/hero_return.go:1-141. Twins: a_key_awaits.go, awoken.go, speaker.go.
- Detail: a diff of hangar_stakes.go against hero_return.go, after renaming identifiers, differs only in the constants (movie and phase hashes, selection, sensor name, activity index and identifier, destination) and one `Result:` field. Each file repeats:
  - the `authoredStrikeSpec` wiring;
  - the lifetime builder, including the `ActivityLifetimePhase(8)` postgame rewrite;
  - the `*Initial` constructor with the `MapBubble==2 && StateIndex==1` movie;
  - the `*Effects` guard;
  - the full embedded JavaScript game script, which is byte-identical apart from the scene id and event name.

  The shared `PrimaryChecksum: 0xa3198561, WorldChecksum: 0xd56dca6e` literal appears in four files.
- Evidence: `diff` produces about 20 constant-only lines; `grep ActivityLifetimePhase(8)` matches all five files.
- Suggested fix: one `singleFilmCinematicDefinition(spec singleFilmSpec)` taking {catalog, selection, movie registry, sensor name, phase hash, slice, activity index and identifier, destination, result mode}, plus one shared script template. Add a named `ActivityLifetimePostgame = 8` constant next to `ActivityLifetimeResults` in activity_admission_state.go:170-175.
- Confidence: confirmed

### [MED] [BYTESTREAM] Guardian effect table hard-codes capture-specific revision and argument counters that should come from retained state
- Location: v2/internal/bap/guardian_effect_commands.go:1107-1119 vs 1162-1174 (`o_fallen_tripwire_6` with `Channel2Revision: 1`, then `2`, in the same effect); :453, :593, :1005 (`Channel2Revision: 1`); nux_ghost `PerformanceSensorState.Arguments` at :379, :529-532, :657-662, :671-678.
- Detail:
  - **Object channel revisions.** The table carries literal revision numbers transcribed from one capture. `applyMissionSensorCommand` (guardian_command_state.go:72-86) derives `Generation` for `ObjectInitialState` but passes argument-channel revisions through unchanged. Reordering, retrying or skipping an effect therefore publishes a stale or duplicate revision.
  - **nux_ghost argument list.** Each effect hard-codes the cumulative list (1, 2, 3, then 4 entries) instead of appending to the retained arguments.

  These are replay constants of stateful counters, not authored policy.
- Evidence: the PerformanceSensorState merge (guardian_command_state.go:87-103) replaces `Arguments` wholesale. No code increments `Channel*Revision`.
- Suggested fix: express effects as intents ("set channel 2 target 1", "append argument 0x7a3e66d9") and derive revisions and argument lists from `core.MissionAuthority` in `applyMissionSensorCommand`.
- Confidence: likely

### [MED] [DUPLICATION] Copy-paste literal blocks in Guardian command tables
- Location: v2/internal/bap/guardian_effect_commands.go (2,211 lines) and v2/internal/bap/guardian_scene_commands.go (796 lines). The same dump style appears in story_effect_commands.go and devils_lair_effect_commands.go (outside this chunk).
- Detail: the files look machine-dumped, but neither has a generator header or a generator script:
  - the default "lights" `ObjectArgumentFields{...Channel0Target: 1.0...}` block appears 24 times in the effect file, plus about 40 more in the scene file;
  - `HardWipeState{... MinElapsedTicks: -2147483648, MaxElapsedTicks: 2147483647 ...}` appears 6 times;
  - the full `ActivityLifetimeState` with `SpawnPointName: 0x811c9dc5 ... Unknown4E8: []uint32{}` appears about 10 times;
  - the `ActorCommand{Key: ActorHashCommand{0xf61e7211}, Value: ActorEmptyValue{0x808007b3}}` vector appears about 12 times.

  Other problems in the same files:
  - Literal `0x811c9dc5` is used 56 times although `EmptyDefinitionHash` exists (selected_schema.go:11).
  - `ActivityLifetimePhase(3/4/6/7)` and `CinematicPhase(2/3/4)` are used instead of the named constants `ActivityLifetimePlaying`, `ActivityLifetimeCinematic`, `CinematicPlaying`, etc. (activity_admission_state.go:30-33, 170-175).
  - Scene cases 112 and 113 repeat the same six `o_ghost_*` entries (guardian_scene_commands.go:18-94 vs 95-166).
- Evidence: `grep -c 'ObjectArgumentFields{Channel0Revision: 0'` returns 24; `grep -c MinElapsedTicks` returns 6.
- Suggested fix: add small typed constructors such as `objectChannels(...)`, `hardWipeGlobals(unknown01 bool)`, `guardianPlayingLifetime(index, hash, bubble, params...)` and `actorEmptyCommand(hash)`. Use named phase constants and `EmptyDefinitionHash`. If the tables really are generated, commit the generator and the "DO NOT EDIT" header.
- Confidence: confirmed

### [MED] [WORKAROUND] Ghost/lights scene is driven by empirical wall-clock delays
- Location: v2/internal/bap/guardian_scene.go:8-44, 62-75 (`guardianGhostCues`, `guardianLightCues`, inline 4300 ms "dock-reinforcements" at :66).
- Detail: the comments say these are "empirical wall-clock delays" reconstructed from hardware frames 1083..1194. The authored descriptor "supplies no recovered durations". Cues fire only when a client message arrives, so timing depends on traffic. The open question is what native event (performance task completion, family-5 sequence tick, or an animation callback) actually advances the scene.
- Evidence that would settle it: trace the `nux_ghost` performance task (0x9b1d6a71) completion and the per-crawler performance completion in Ghidra, or find client sensed records near hardware frames 1083-1194 that line up with each cue.
- Suggested fix: keep the table, but bind each cue to the observed client acknowledgment where one exists. Document the remaining ones as server-timed.
- Confidence: confirmed (the workaround exists; the root cause is open)

### [MED] [WORKAROUND] Periodic empty S05 status suppresses an unrecovered client receive timeout
- Location: v2/internal/bap/guardian_scene.go:94-111.
- Detail: the comment explains that a 20-second server-silent interval in runs Z/AA led to "baboon (world-controller error 0x68)", and that "the receive-timeout condition remains unrecovered". The server sends an empty S05 on sensed traffic to keep the client alive.
- Evidence that would settle it: recover the client receive-timeout check that pairs with native00272570 (last-receive timestamp and interval field), then decide whether the shared transport keepalive should handle this instead of the Guardian-specific path.
- Suggested fix: move this to the shared activity transport. It already says it is "shared by activities", and `claimSenseStatus` is generic.
- Confidence: confirmed

### [MED] [INCOMPLETE] `handlePrivateBubble` `sceneFor` callback is dead: every caller passes a function that returns nil
- Location: v2/internal/bap/guardian_bubble.go:23-64, 97-99. Callers: guardian.go:233, city_arrival.go:202, mission_checkpoint_transport.go:30, selected_account_core.go:491, story_generation.go:97.
- Detail: all five callers pass `func(bubbleReference) ([]byte, error) { return nil, nil }`. As a result, `scene` is always nil, `b.setPendingScene(scene)` never runs, and `parseBubbleDelta(schema)` is parsed twice (:56 and :70) for nothing.
- Suggested fix: remove the parameter and the dead branch, or wire up a real scene provider if one was planned.
- Confidence: confirmed

### [MED] [DUPLICATION] Hash-derived item runtime key implemented three times; bypasses the DB key allocator
- Location: v2/internal/bap/guardian.go:140-141; twins at v2/internal/bap/mission_completion.go:373-375 and v2/internal/db/warmind_sparrow.go:97.
- Detail: three copies of `sha256(...)[:8] & 0x0fffffffffffffff | 0x6000000000000000`. The DB has a proper allocator (db/runtime_keys.go:46 `allocateRuntimeKeyTx`, 67 `nextItemRuntimeKeyTx`), so hash keys share the 0x6xxx space with allocated keys and depend only on collisions being unlikely.
- Suggested fix: one `deterministicItemRuntimeKey(namespace ...string)` helper in the db package, and confirm that `observeRuntimeKeyTx` reserves hash-derived keys.
- Confidence: confirmed (duplication); possible (collision)

### [MED] [ARTIFACT] Generated strike catalog's generator defaults to an untracked input path
- Location: v2/internal/bap/installed_strikes_generated.go:1 (header names tools/generate_strike_activity_catalog.py); tools/generate_strike_activity_catalog.py `--initializers` default `captures/ps3/analysis/20261008-strike-inventory/activity-variable-initializers.json`.
- Detail: that `captures/...` directory is untracked (`git ls-files` returns nothing). The tracked copy is `testdata/research/ps3/analysis/20261008-strike-inventory/` (identical, checked with `cmp`). The matrix argument has no default. A fresh checkout cannot regenerate the file using the defaults.
- Suggested fix: point the default at the tracked `testdata/research/...` path, and add a test or CI step that regenerates the file and diffs it.
- Confidence: confirmed

### [MED] [BUG] Vault slot assignment depends on runtime-key sort order, not stored position
- Location: v2/internal/bap/import_account.go:18-29.
- Detail: vault items are sorted by `RuntimeKeyHex` and packed from `layout.Start`. Depositing an item whose key sorts lower than existing vault items shifts every later item to a new slot in the next account snapshot. Separately, `sort.Slice` mutates the caller's slice in place: `AccountInvestmentState.Marshal` has a value receiver, but the backing array is shared, so `state.Items` order changes for the caller (resource_state.go:157 vs :406-412).
- Evidence: there is no persisted vault slot. Retail evidence is cited only for the first slot (200).
- Suggested fix: persist the vault slot, as character references do, or at least sort a copy. Confirm on hardware whether vault order is client-visible.
- Confidence: likely (shifting); confirmed (in-place mutation)

### [LOW] [BYTESTREAM] Vault transfer tail fields are parsed by byte offsets
- Location: v2/internal/bap/inventory_actions.go:51, 66, 71 (`req.Tail[6]`, `binary.BigEndian.Uint16(req.Tail[:2])`, `Uint32(req.Tail[2:6]) ^ 0x80000000`).
- Detail: `bapwire.VaultTransferRequest.Tail` (internal/bapwire/generated.go:16-20, 45-55) is an opaque 7-byte slice. Kind, the biased amount and the trailing flag should be typed fields there.
- Suggested fix: add `Kind uint16`, `Amount int32` and `Unknown byte` to the bapwire struct and parser.
- Confidence: confirmed

### [LOW] [INCOMPLETE] Dead writes and test-only helpers in production files
- `restorationSent["guardian-setup"]` (guardian_generation.go:244) and `restorationSent["guardian-gameplay-spawn"]` (:254) are written but never read anywhere (repo-wide grep).
- `prepareGuardianEffect` (guardian_projection.go:138-141) is used only by mission_command_publication_test.go:22.
- `guardianObjectReport.Code` and `.Sequence` (guardian_object.go:6-9) are only read by tests. Production uses only the `ok` result (guardian.go:276). The comment says the code's meaning is unknown.
- Confidence: confirmed

### [LOW] [DUPLICATION] Magic constants where named ones exist, or should
- guardian.go:232 and guardian_bubble.go:36,39,111,125 use `0x20`, `0x19`, `0x1a`, although `selectedAccountEntityAbdication` (0x20) and `selectedAccountEntityPurge` (0x1a) exist (selected_account_departure_ack.go:21-22).
- guardian.go:49 `case 0x0069, 0x0068` duplicates server.go:1348 (create flow), and the tokens are unnamed.
- Scene indices 112, 24, 14 and hash 0xeaec2335 (guardian_generation.go:117,129,176,246,249) are bare literals, while 105 has `guardianShipCinematicBubble`.
- `StorySensorKey{0x4786c0e0, 12, 5}` and `{0x4786c0e0, 16, 3}` are repeated about 8 times (guardian_final.go:110,125,139; guardian_generation.go:101,105,108,128; guardian_startup_publication.go:107,149).
- Khvostov `0x8e0e` / `0x1cba8a98` (guardian.go:148,155).
- Account-reference count 326 and the empty-kind sentinel 0x7fff (import_account.go:57-62, duplicated in resource_state.go:213).
- Confidence: confirmed

### [LOW] [DUPLICATION] Two parallel sensor-to-effect tables, one rebuilt on every call
- Location: guardian.go:76-83 (a map literal allocated on every incident) vs guardian_combat.go:38-59 (`guardianCombatEffects`).
- Detail: both map `StorySensorKey` to an effect name and are consulted back to back. A single package-level table, with a post-send hook for `weapon-objective`, would remove the split.
- Confidence: confirmed

### [LOW] [ARTIFACT] Run labels and debug logging in production code
- Run and capture labels in comments: "May28" (guardian_combat.go:3,35; guardian_dropships.go:6), "runs Z/AA" and "Run Z" (guardian_scene.go:11,98).
- guardian.go:68 logs `slog.Info("guardian sensor incident", ...)` for every sensor incident on the hot path; this should be Debug level.
- guardian_combat.go:5-33: an XP table with four tags, reconciled to one capture. Any other kill tag yields 0 XP silently.
- Confidence: confirmed

### [LOW] [WORKAROUND] Unvalidated terminal phase and inherited unknowns
- hangar_stakes.go:15-17 and hero_return.go:15-17: "phase8 ... still requires native validation".
- guardian_command_state.go:43-47: `Unknown4C4` inheritance rule taken from capture statistics; its "application meaning remains unknown".
- hero_return_test.go:366-367: "Native203 admission remains to qualify".
- These are explicitly marked guesses. Track them in notes until validated on hardware.
- Confidence: confirmed

### [LOW] [BUG] Unchecked type assertions on retained authority
- Location: guardian_generation.go:105 (`.(ActivityLifetimeState)`), :138 and :160 (`.(CinematicSensorState)`).
- Detail: these panic if a checkpoint or recovery path removes or replaces the key. checkpoint_definition.go:163 and destination_players.go:52 delete `MissionAuthority` keys. No path that removes Guardian keys was found, but a panic here would take down the handler goroutine.
- Suggested fix: use the comma-ok form and return an error.
- Confidence: possible

### [LOW] [INCOMPLETE] `guardianIntro` falls through to a DB progression check for activity sessions bound to another activity
- Location: guardian.go:18-33.
- Detail: when `role=="activity"`, there is no core yet, and `missionInstance()` exists with a different kind, the function still checks the character's `guardian_intro` progression flag. A new character can therefore be routed into the Guardian handler for another activity's first C03. It returns early, but only after calling `handleSelectedAccountCore`. The function also queries the DB on every selected-account message for main sessions.
- Suggested fix: when a mission instance exists with another kind, return `false` (the activity-role branch already returns `true` for Guardian).
- Confidence: possible

### [LOW] [INCOMPLETE] Generic machinery stored in Guardian-named files
- `applyMissionSensorCommand`, `missionSpawnSeed` and `retainOptionalEntries` (guardian_command_state.go) are used by every mission.
- `handlePrivateBubble` (guardian_bubble.go) has five non-Guardian callers.
- `sendOwnedCinematicState`, `retainCinematicDemand` and `prepareCinematicStatePublication` (guardian_startup_publication.go) serve city and destination too, dispatched on stringly-typed ids "guardian-state", "city-state" and "destination-state".
- Rename or move these files and replace the string ids with an enum.
- Confidence: confirmed

## Tests
- Low-value or implementation-coupled tests:
  - **Misnamed or misplaced files.** The file name does not match what is tested:
    - guardian_bubble_test.go:7 tests the entity-authority mask;
    - import_talents_test.go:8 tests equipment dyes;
    - guardian_identity_test.go:11 tests the resource sequence;
    - guardian_cinematic_state_test.go:8 tests the scoreboard encoder;
    - guardian_test.go:225 tests the resource sequence;
    - guardian_delivery_test.go:200 tests the restoration activity;
    - guardian_completion_delivery_test.go:275 tests story recovery;
    - guardian_generation_test.go:131 tests the NUX record.

    Keep them, but move each to the file of the code it tests.
  - **Scoreboard bit walks.** guardian_cinematic_state_test.go:8 and guardian_common_framing_test.go:8 both walk the bit layout of `initialMissionScoreboardRecord` output, which the encoder itself generated (there is no capture comparison). The second hard-codes `862`. They are near-duplicates and change detectors. Merge them into one round-trip through the schema walker (`scanSelectedSchemaState`) plus one capture-derived golden.
  - **Ghost acknowledgment tests.** The four tests at guardian_test.go:13, 35, 242 and 262 repeat the same truncation and bit-flip harness. Make them table-driven. Some inputs are emulator-run frames (Z, AB, candidate30, a3950x candidate35), not hardware captures; label them as such.
  - **Ignored decode errors.** guardian_sense_test.go:9,24, guardian_test.go:16,38,49,173,244,264 and guardian_dropships_test.go:82 ignore `decodeEmbeddedHex` errors.
  - **Capture scan loop.** guardian_combat_test.go:9-57 and guardian_dropships_test.go:10-71 duplicate the same loop, and both slice `row.Payload[21:]` with a magic offset instead of using `req.Body`. Extract a fixture iterator.
  - **Character-key rewrite.** guardian_lifecycle_test.go:113-119 rewrites the captured character key by scanning every bit offset for a 64-bit match. A coincidental match at another offset could corrupt the fixture. Rewrite only the decoded subject and attacker fields.
  - **Hand-decoded records.** guardian_startup_publication_test.go:55-59, 139-143, 370-373 and 410-413 decode cinematic and object records by hand (`r.u(2); r.u(32); CinematicPhase(r.u(32))`), although `readCinematicSensorRecord` is used elsewhere in the same file. Use the typed reader.
  - **Single-film cinematic test files (hangar_stakes_test.go and hero_return_test.go).**
    - `hangarStakesTrial` (hangar_stakes_test.go:158-234) is a verbatim copy of `standaloneCinematicTrial` (hero_return_test.go:249-325).
    - `admitHangarStakes` and `admitHeroReturn` are near-identical.
    - The `NormalAdmissionAndOwnedRetirement` and `FailedRetirementWriteRetainsWholeReceipt` pairs are repeated across five cinematic test files.

    Write one parameterized test over all single-film definitions.
  - **Tautological field checks.** hangar_stakes_test.go:66-74 and hero_return_test.go:146-154 partly assert definition fields against the same literals the definition uses (`ActivityIdentifier`, `BubbleCount`). The checksum checks derived from source bytes are the valuable part.
  - **Coverage test input.** installed_strike_coverage_test.go:14 compares the generated catalog against the matrix that generated it. It catches regeneration drift but is not independent. Keep it.
  - **Global map mutation.** installed_strike_entry_test.go:71-72 mutates the global `activityDefinitions` map. This is safe today only because the test is not parallel; use an injected registry.
  - **Duplicated account-reference walker.** heroic_strike_completion_test.go:169-192 duplicates import_account_test.go:19-53. Add a test decoder `parseAccountReferences`.
  - **Run-label comment.** inventory_mutation_test.go:36 contains "Sterling trial's key".
- Valuable tests:
  - `TestGuardianOutroCompletionResumesWithoutRepeatedIncident`: eight failure and replacement scenarios, exactly-once completion.
  - `TestGuardianContinuationAndMixedSnapshotDemandSurviveReplacement`, `TestGuardianObservedMoviesSurviveReplacement`, `TestGuardianSuccessorWaitsForRetirementReceipt`, `TestGuardianIntroRetirementWaitsForMovieWrite`: write-receipt ordering.
  - `TestGuardianWeaponGrantKeepsIdentityAndRetriesPublication`: an idempotent durable grant.
  - `TestGuardianHardwareDropshipAcknowledgments` and `TestGuardianHardwareCombatXP`: checked against a tracked hardware capture.
  - Sense and incident decoder tests with truncation and bit-flip rejection.
  - `TestImportedSharedReferencesMatchRetailLayout`: independent retail slot expectations.
  - `TestCommittedInventoryMutationUsesOwnedStateAfterEnqueue`.
  - `TestInstalledStrikesStartFromGeneratedAdmission` and `TestInstalledStrikePublishesItsAdmittedPlayerEntry`: these exercise every registered strike.
  - `TestHangarStakesFailedRetirementWriteRetainsWholeReceipt`.
- Missing behavior coverage:
  - `handleInventoryAction`: no test for vault deposit, withdraw or equip routing, kind-mismatch rejection, amount decoding, or the failure response.
  - No test that every effect name referenced by the cue tables, `guardianCombatEffects`, the inline incident map and the dropship prefixes resolves in `guardianEffectCommands`. A typo surfaces only at runtime, as an error that disconnects the client.
  - No test of the Guardian dispatch path's error handling for `errStoryStreamPending` (BUG-MED above).
  - No test that vault slots stay stable across deposits.
  - No round-trip or capture test for `ParseGlobalActivityState` / `Marshal` was found in this chunk. Other files may cover it.

## Files reviewed
- v2/internal/bap/global_activity_state.go: clean (well-typed codec)
- v2/internal/bap/guardian.go: 5 findings (pending-error disconnect, parallel tables, magic constants, Info logging, intro routing)
- v2/internal/bap/guardian_activity.go: minor (magic sensor indices 8..12)
- v2/internal/bap/guardian_bubble.go: 2 findings (dead `sceneFor`, raw kind literals)
- v2/internal/bap/guardian_bubble_test.go: misnamed
- v2/internal/bap/guardian_capture_test.go: clean (constant only)
- v2/internal/bap/guardian_cinematic_state_test.go: misnamed, duplicate bit-walk
- v2/internal/bap/guardian_combat.go: 1 finding (capture-reconciled XP table, run label)
- v2/internal/bap/guardian_combat_test.go: valuable; duplicated scan loop, magic offset
- v2/internal/bap/guardian_command_state.go: generic machinery in a Guardian file; inherited-unknown note
- v2/internal/bap/guardian_common_framing_test.go: implementation-coupled, duplicate
- v2/internal/bap/guardian_completion_delivery_test.go: valuable
- v2/internal/bap/guardian_delivery_test.go: valuable; one misplaced test
- v2/internal/bap/guardian_dropships.go: clean apart from the run label
- v2/internal/bap/guardian_dropships_test.go: valuable
- v2/internal/bap/guardian_effect_commands.go: 2 findings (replayed counters, massive literal duplication)
- v2/internal/bap/guardian_final.go: magic sensor keys; returns pending errors
- v2/internal/bap/guardian_final_test.go: OK
- v2/internal/bap/guardian_generation.go: dead writes, unchecked assertions, magic scene ids
- v2/internal/bap/guardian_generation_test.go: OK; one misplaced test
- v2/internal/bap/guardian_identity.go: clean
- v2/internal/bap/guardian_identity_test.go: misnamed
- v2/internal/bap/guardian_lifecycle_test.go: brittle identity rewrite
- v2/internal/bap/guardian_object.go: unused decoded fields
- v2/internal/bap/guardian_projection.go: test-only helper; pending error
- v2/internal/bap/guardian_scene.go: 2 workarounds (wall-clock cues, keepalive)
- v2/internal/bap/guardian_scene_commands.go: literal duplication (scenes 112/113)
- v2/internal/bap/guardian_sense_test.go: OK (ignored hex errors)
- v2/internal/bap/guardian_startup_publication.go: stringly-typed owner ids; generic code in a Guardian file
- v2/internal/bap/guardian_startup_publication_test.go: valuable; hand-decoded records
- v2/internal/bap/guardian_test.go: 4 near-duplicate acknowledgment tests; misplaced test
- v2/internal/bap/guardian_weapon_delivery_test.go: valuable
- v2/internal/bap/hangar_stakes.go: duplication (HIGH)
- v2/internal/bap/hangar_stakes_registration_test.go: OK
- v2/internal/bap/hangar_stakes_test.go: duplicate trial helper and tests
- v2/internal/bap/hero_return.go: duplication (HIGH)
- v2/internal/bap/hero_return_test.go: duplicate tests across cinematic files
- v2/internal/bap/heroic_strike_completion_test.go: valuable; duplicated reference walker
- v2/internal/bap/import_account.go: vault slot ordering, in-place sort, magic 326/0x7fff
- v2/internal/bap/import_account_test.go: valuable (independent retail expectations)
- v2/internal/bap/import_talents_test.go: misnamed (tests dyes)
- v2/internal/bap/installed_ghost_equipment_test.go: OK
- v2/internal/bap/installed_strike_coverage_test.go: OK (not independent of the generator input)
- v2/internal/bap/installed_strike_entry_test.go: OK; mutates a global map
- v2/internal/bap/installed_strike_startup_test.go: valuable (heavy)
- v2/internal/bap/installed_strikes.go: clean
- v2/internal/bap/installed_strikes_generated.go: generator default input path untracked
- v2/internal/bap/interaction_incident.go: clean
- v2/internal/bap/inventory_actions.go: offset-poked tail; no tests
- v2/internal/bap/inventory_mutation.go: clean (`Parents[0]` is indexed without a guard but always built)
- v2/internal/bap/inventory_mutation_test.go: valuable

---
<!-- files: v2/internal/bap/ishtar_collective.go .. v2/internal/bap/mission_countdown_admission_test.go -->
# Chunk 09 findings

## Summary
- Implementation is mostly careful and fail-closed. The main structural problem is per-mission duplication. Ishtar Collective, Last Array, Last Rites and Lost to Light each re-implement the same lifetime, objective-presentation, player-token and interaction-pair helpers. The repo has 48 lifetime helpers, 48 copies of the `0x4786c0e0` "common" registry constant and 7 copies of the objective `presentation` struct.
- One likely correctness bug: Last Rites' cold constructor emits generic family-4 defaults before its own Husk constructor states. Constructor commands are first-wins, so the Husk carry/deposit initial states (ReportBoundEntity argument, holder filter) are shadowed and never applied at cold or checkpoint entry.
- Several smaller risks:
  - A nil-dereference window in cinematic projection.
  - A receipt-ID namespace that can collide in the legacy combat path.
  - Checkpoint "solo" proof depends on a matchmaking record that never expires.
  - Guardian-intro reward policy is hard-coded inside the generic completion path.
- Tests: the source-contract and hardware-capture tests are strong and worth keeping. Weak spots:
  - `mission_completion_test.go` is a 560-line branching monolith with 25 near-identical wrappers that restate policy tables.
  - About 50 copies of the frozen whole-write retry test exist across the package.
  - `lair_capture_registry_test.go` registers ~70 capture fixtures that no test loads.

## Findings

### [BUG-MED] [BUG] Last Rites cold constructor shadows its own Husk constructor states (first-wins)
- Location: v2/internal/bap/last_rites.go:146-177 (loop), v2/internal/bap/last_rites.go:175-177 (`lastRitesHusk(false,false)` append), v2/internal/bap/story_scene_commands.go:93-107 (first-wins apply)
- Detail: `lastRitesInitial` iterates over every `scene.Sensors` entry and emits a default state for every family 2/4/22/24/28/33/63 controller. That includes `lens_bridge_phase.carry_hive.carry_object` (F4), `...interact_object` (F4) and `...carry_holder_filter` (F33), each as a plain `ObjectInitialState{}` / `ObjectFilterState{}`. Only 4/34 (the coffin) is special-cased. Then, for `MapBubble == 4`, it appends `lastRitesHusk(false,false)`, which carries the real constructor states: carry_object with `Arguments: [{ReportBoundEntity: true}]` and interact_object with `initialFilteredInteraction(33/40)` and `Filter.Field2 = 1`. `initializeMissionScene` applies filters only `if _, exists := core.MissionAuthority[key]; !exists`, so the earlier generic defaults win and the Husk states are silently dropped. The comment at last_array.go:160 ("Constructor commands are first-wins") shows the authors know about this hazard. Last Array works around it by patching the baseline in place, but Last Rites does not.
- Evidence: The Husk keys are bound in the Lens scene (last_rites.go:103-104, Family 4, registry `lastRitesMission`). The generic loop does not filter by name (last_rites.go:146-173). `lastRitesHusk` is appended afterwards (last_rites.go:175-176). Runtime is rescued only once `lastRitesRestore` re-projects `lastRitesHusk(active,…)` after Lens Started. last_rites_startup_test.go:110 and :171 assert Arguments only after that projection. A cold or checkpoint-reconstructed Lens snapshot (`authoredStrikeSpec.initializeScene` is shared by both) therefore publishes carry_object without ReportBoundEntity and a deposit without its holder filter until the next restore effect.
- Suggested fix: Exclude the Husk/receptacle keys from the generic loop, or build the generic list as a map keyed by StorySensorKey and let explicit constructors overwrite it. Add a test that cold-initializes scene 32 and asserts `MissionAuthority[{6828d1a7,4,30}].Arguments[0].ReportBoundEntity` and the deposit filter argument.
- Confidence: likely (the shadowing is certain from code; impact is limited to the window before the first restore projection)

### [BUG-LOW] [BUG] `projectMissionCinematic` re-reads `s.selectedCore` without a nil or identity check
- Location: v2/internal/bap/mission_cinematic.go:190-194
- Detail: After `projectStoryCommands` (a network write, no session lock held), the code re-locks and runs `state.movie, _ = s.selectedCore.MissionAuthority[state.key].(CinematicSensorState)`. A selected-account departure sets `s.selectedCore = nil` (selected_account_telemetry.go:85), which would panic here. A replacement core would also be read silently, and on a type-assertion miss the movie is reset to its zero value (the `_` discards `ok`).
- Suggested fix: Use `state.core`, or check `s.selectedCore == state.core` and `ok` before overwriting `state.movie`.
- Confidence: possible (needs departure concurrent with the cinematic write)

### [BUG-LOW] [BUG] Legacy combat receipt ID has no admission namespace
- Location: v2/internal/bap/mission_combat_identity.go:28-34
- Detail: When `core == nil` ("older mission adapters"), the event ID is `combat/<socket>/<kind>/<serial>`. The same file states (lines 9-11) that a newly admitted C03 can restart the native combat serial. On those adapters, a reconnect that restarts serials therefore produces IDs that collide with earlier receipts, and `game.Dispatch` dedup drops legitimate kills and deaths. The core path solves this with `resourceJoinGeneration` plus `combatAdmissionIdentity`.
- Suggested fix: Include `s.resourceJoinGeneration` (or a per-admission nonce) in the legacy ID. Better, enumerate which adapters still reach this path and retire it.
- Confidence: possible

### [HIGH] [DUPLICATION] Per-mission adapters copy the same machinery with different constants
- Location (in chunk): ishtar_collective.go:90-102, 122-128, 168-205; last_array.go:103-116, 118-125; last_array_objectives.go:5-50; last_rites.go:27-38; lost_to_light.go:28-44, 189-227
- Twins (outside chunk): `type presentation struct` and the identical objective loop appear in a_strangers_call.go, echo_chamber.go, sunless_cell.go, winters_run.go and winters_run_taken.go. 48 files define `*Lifetime(index|phase int32) ActivityLifetimeState` (e.g. buried_city.go:28, black_garden.go:34). 10 `*PlayerTokens` helpers exist (a_strangers_call.go:160, buried_city.go:229, …). 27 files build the `interactionTokenFilter` plus `initialFilteredInteraction` F33/F4 pair. 48 files declare `xxxCommon uint32 = 0x4786c0e0`, and the raw literal also appears in activity_admission.go, city_arrival.go, devils_lair_*.go, mission_control.go:8 and mission_cinematic.go:80,185.
- Detail: Each mission repeats the same pieces:
  - A phase table, plus a lifetime function that sets PhaseIndex and PhaseHash and maps phase to MapBubble.
  - An objective table (ID, name, phase, HUD point, bubble, position), plus a loop that activates one row, deactivates the others and appends a lifetime.
  - A player-token command on `{common, players[0], 12}`.
  - An interaction filter/object pair.
  - `authoredStrikeBaseline` registries.

  Only the data differs.
- Suggested fix: Add data-driven helpers in authored_strike, for example:
  - `missionPhaseTable{Hashes, MapBubble func(int32) int32}`
  - `missionObjectivePresentation{Registry, Common, Rows []objectiveRow}` with an `Activate(id)` method
  - `playerTokenCommand(common, tokens...)` and `interactionPair(registry, filter, object, filterIndex, token, enabled)`
  - one exported `storyCommonRegistry = 0x4786c0e0`
- Confidence: confirmed

### [HIGH] [TEST] `testMissionCompletion` is a branching monolith with 25 near-duplicate wrappers that restate policy tables
- Location: v2/internal/bap/mission_completion_test.go:19-188, 190-753, 977-1033
- Detail:
  - The helper decides behaviour through kind lists (`historyOnly`, `pendingXPFixture`, `usesRewardFixture`) and a 12-branch `else if kind == …` XP table (lines 202-235). It also has a 15-case `switch kind` that only sets `ActivityHash` (lines 274-305), plus special-case JS sources for the-archive and guardian-intro.
  - The expected XP values are restated from investment policy (e.g. `xp = 4000 // historical guide fallback`), so the test mirrors the implementation's table rather than an independent source.
  - Each per-mission wrapper (`TestBuriedCity…`, `TestRegicide…`, …) asserts `policy.history/activity/statusValue` literals and then calls the same helper. These are change-detector checks on constants.
- Suggested fix: Make it table-driven (kind, selection, expected history, expected XP basis, item count). Derive the ActivityHash from `activityCatalogEntryByKind`, not a switch. Keep one deep lifecycle test (retry, reward order and statistics) on 2-3 representative kinds. The per-mission constant checks belong in one catalog test against the installed source.
- Confidence: confirmed

### [MED] [WORKAROUND] Checkpoint "solo" proof depends on a matchmaking record that never expires
- Location: v2/internal/bap/mission_checkpoint_hooks.go:5-7, 24-26; v2/internal/bap/matchmaking.go:11-12, 66-94, 163-183
- Detail: `checkpointSolo` (the matchmaking-roster policy) is true only if `matchmaker.participants(main)` returns exactly `[main]`. Matchmaking groups are created per session (never merged; `strikeFireteamSize` is used only in a log line). They are removed only on disconnect or when the main stream sends a non-strike Director selection (`m.remove`). The `deadline` is consulted only by the metrics `count`. Checkpoint eligibility therefore depends on a stale search record outliving the launch: any later non-strike DirectorSelection from the same main mid-strike disables checkpoints. The comment says this is a stand-in "until shared party wipe semantics are implemented".
- Root-cause question: What authoritative state proves a solo fireteam once the strike is admitted? Admitted membership (as `admittedCheckpointSolo` already uses) or the strike's own roster should be the proof, not queue residue.
- Evidence that would settle it: A capture of Director traffic between strike launch and a mid-strike wipe, showing whether the client re-sends selections. Alternatively, switch Devil's Lair to `checkpointAdmittedRoster` and re-run the checkpoint tests.
- Suggested fix: Use the admitted-roster proof for strikes as well, and give the matchmaker real expiry or launch handoff.
- Confidence: likely

### [MED] [ARTIFACT] Guardian-intro reward policy hard-coded in generic mission completion
- Location: v2/internal/bap/mission_completion.go:142-153, 354-356
- Detail: `completeMissionForSnapshot` special-cases `a.kind == "guardian-intro"`. It hard-codes history slot 40, `CompleteGuardianIntro`, `EquipEmptyBucketsOnDelivery`, and progressions `{3:500},{5:500}`, citing capture frames ("May28 main3369", "main3264 ->3363"). It also skips results scheduling. This is mission policy and capture provenance embedded in the shared path; every other mission expresses it through `activityDefinition` and `missionAdapter`.
- Suggested fix: Move these into fields on the guardian `activityDefinition` and adapter, e.g. `CompletionHistoryOverride`, `CompletionProgressions`, `ResultsFollowCinematic`.
- Confidence: confirmed

### [MED] [INCOMPLETE] item_received.go is debug-API scaffolding with unused fields and run-artifact aliases
- Location: v2/internal/bap/item_received.go:7-51; consumer v2/internal/debugapi/server.go:905-909, 1091-1133; v2/internal/bap/inventory_mutation.go:122
- Detail:
  - `ItemReceivedBundleInput` is used only by debugapi. Its `Marker`, `RawBAPKind`, `NextItemOrder` and `SelectedReferenceSlot` fields are written (server.go:1092-1103) but never read: `itemReceivedPacketPlan` uses only ParentKeyHex, Sequence, RuntimeKeyHex and SelectedReferenceMode.
  - `normalizeItemReceivedMarker` maps `"yellow_chroma"`, `"954b"` and `"sterling"` to `"sterling_0x0192_954b"`. These are labels from a specific experiment. Any other string passes through unvalidated and becomes the DB `Source`.
  - Both normalizers are exported/unexported wrapper pairs with no added behaviour.
  - Every selected-reference mode except "current" is "retired" (inventory_mutation.go:122; server.go:1129), so the normalizer exists only to reject.
- Suggested fix: Move the type into debugapi and drop the unused fields. Replace the mode normalizer with an equality check against "current", and validate markers against an explicit set (or drop marker aliases).
- Confidence: confirmed

### [MED] [BYTESTREAM] Selected-character status delta built by hand-iterating 18 fields with opaque sentinels
- Location: v2/internal/bap/mission_completion.go:436-451; twins bounties.go:101, quest_inventory.go:119, selected_history_delta.go:68
- Detail: `buildMissionCompletedStatusFor` loops `for field := 0; field < 18` and writes field 6 as `activity+0x8000`, `0x7fff`, `0x7fffffff`, `state+0x80000000`, a token and a bit. None of these values are named. The field count `18` is duplicated in four places, while loot_pickup.go:98 iterates `selectedSchemas[SchemaSelectedCharacter].Fields`. `activity+0x8000` also overflows uint16 silently if `activity >= 0x8000`.
- Suggested fix: Define a typed `selectedActivityStatus` struct with named fields and an encoder driven by the selected schema. Replace the four `< 18` loops with a shared sparse-field writer.
- Confidence: confirmed

### [MED] [INCOMPLETE] Lost to Light weaken/crystal objectives reuse the travel waypoint
- Location: v2/internal/bap/lost_to_light.go:189-207
- Detail: `lostToLightObjective` starts from the travel defaults (`point 74`, `bubble 10`, position `{-76.337395, -603.0901, -37.765774}`). "weaken" changes only the name and phase. "crystal" sets `point = -1` (null target) but keeps the travel position. The other missions in this chunk check HUD points against installed source (ishtar_collective_test.go:262-275), but the Lost to Light fixture has no HUD points and no test covers `lostToLightObjective`. The boss and crystal markers are probably placeholders.
- Suggested fix: Recover the authored F44 points for kill_boss and gather_shard from the installed source, add them to the fixture, and test them as Ishtar does.
- Confidence: possible

### [LOW] [DUPLICATION] Unnamed incident tags 2305/1620/509 repeated
- Location: v2/internal/bap/mission_cinematic_result.go:97; activity_event_inputs.go:314; mission_cinematic_result_test.go:134
- Detail: The same three magic tags are passed to `freeze` in two production paths and one test.
- Suggested fix: Name them as `activityResultTags` with a comment on their evidence.
- Confidence: confirmed

### [LOW] [INCOMPLETE] `missionCountdownKey` hard-codes the story registry; a layout-aware key also exists
- Location: v2/internal/bap/mission_control.go:8; used in mission_publication_stages.go:215,227, guardian_final.go:230-246, guardian_startup_publication.go:192-242
- Detail: story_projection.go:226 and mission_completion.go:480 use `core.activityTimerSensorKey()`, which is derived from the admission layout. mission_countdown_admission_test.go:35-37 documents that `4786c0e0` "does not exist" in raid scenes. Countdown stages fail closed on non-story layouts, so this is two sources of truth rather than a live bug.
- Suggested fix: Use `activityTimerSensorKey()` everywhere and delete the constant.
- Confidence: confirmed

### [LOW] [INCOMPLETE] Object filter predicate operation is named inconsistently
- Location: v2/internal/bap/mission_control_sensors.go:159-184 vs 82-96
- Detail: `ActorFilterPredicate` and `HashFilterPredicate` write the same 2-bit `+1` enum as `writeObjectFilterHeader`, but they call it `Unknown00` and allow -1..2. The other predicates call it `Operation` (include/exclude). They also re-implement the header instead of calling `writeObjectFilterHeader`.
- Suggested fix: Rename the field to `Operation ObjectFilterOperation` (if the -1/2 values are never used) and reuse the header writer.
- Confidence: likely

### [LOW] [INCOMPLETE] Raw request-kind literals where named constants exist
- Location: v2/internal/bap/mission_checkpoint_transport.go:13
- Detail: `req.Kind == 0x20 || 0x19 || 0x1a`. Named constants `selectedAccountEntityPurge` (0x1a) and `selectedAccountEntityAbdication` (0x20) exist in selected_account_departure_ack.go:21-22; 0x19 is unnamed (checkpoint_release.go:42 uses it raw too).
- Suggested fix: Name 0x19 and use the constants.
- Confidence: confirmed

### [LOW] [INCOMPLETE] Test-only production helpers
- Location: mission_checkpoint_hooks.go:49-51 (`cancelMissionCheckpoint`, called only from checkpoint_auxiliary_*_test.go); last_array_population.go:27-29 (`lastArrayPopulation`, test-only wrapper); local_scene_initial_test.go:5-42 (`generateLocalSceneInitial`, non-trivial logic that exists only in tests, so tests exercise a path production never runs).
- Suggested fix: Delete the wrappers or move them into _test files. For `generateLocalSceneInitial`, confirm that the production equivalent is what tests should exercise.
- Confidence: confirmed

### [LOW] [INCOMPLETE] Lost to Light initializer emits duplicate no-op constructor commands
- Location: v2/internal/bap/lost_to_light.go:217-238
- Detail: The approach triggers (`TriggerInitialState{}`) duplicate the baseline's family-29 states for the same registries. Relic `lock_device` initial states are emitted once per relic and again by the variant-22 scan over grave/temple. Under first-wins these are dead commands that hide which one is authoritative (the same hazard as the Last Rites bug).
- Suggested fix: Build constructor commands into a key-indexed map, or assert uniqueness in `initializeMissionScene` in test builds.
- Confidence: confirmed

### [LOW] [INCOMPLETE] Matchmaking leftovers
- Location: v2/internal/bap/matchmaking.go:12, 22-26, 163-183; metrics.go:65
- Detail: `strikeFireteamSize` is logged as "capacity" but never enforced. Groups are always single-member, yet the metric help text says "FIFO strike search groups". Expired groups are hidden from metrics but `candidate()` still serves them.
- Suggested fix: Collapse to a per-session search record, or implement expiry; fix the help text.
- Confidence: confirmed

### [LOW] [BUG] Weapon dismantle swallows internal DB errors as client rejections
- Location: v2/internal/bap/item_dismantles.go:12-15, 29-31
- Detail: Any `DismantleWeapon` error, including store or IO failure, is logged at Info and answered with `sendBountyRejection`. Operational failures are indistinguishable from policy rejections, and the helper's name suggests bounty-specific semantics.
- Suggested fix: Separate policy rejections (typed errors) from internal errors (Warn/Error, and possibly return the error).
- Confidence: likely

### [LOW] [INCOMPLETE] Metrics map several destinations to "unknown"
- Location: v2/internal/bap/metrics.go:11, 163-165; metrics_test.go:148
- Detail: The activity Destinations "impactsite" (coming-war) and "cinematic_queen"/"cinematic_trv" (four cinematic missions) are not in `metricDestinations`, so they are counted as "unknown". The test enshrines `{"coming-war", "unknown"}`.
- Suggested fix: Add these destinations, or deliberately fold them into a parent destination.
- Confidence: confirmed

### [LOW] [DUPLICATION] Inline bias encoding repeated everywhere
- Location: item_state.go:44-127, loot_pickup.go:37-39, 53-55, 108-132, 156-178 (200 `^ 0x80000000`-style XORs across package bap)
- Detail: Generic biased-scalar helpers already exist: `writeJoinScalar` (selected_account_join.go:71), `readParticipationScalar` (participation_state.go:33) and `optionalResourceScalar` (internal/bapwire/resource_lifecycle.go:412).
- Suggested fix: Add `writeBiasedInt32/16/8` and `readBiased…` helpers to the bit writer/reader and use them.
- Confidence: confirmed

### [LOW] [INCOMPLETE] Last Array recovery cohort re-validated by string literals on every projection
- Location: v2/internal/bap/last_array_recovery_population.go:36-90
- Detail: Each call reloads the patrol_world scene and public catalogs and matches `squad.Key != "34e80eed"`, which duplicates `lastArrayRecoveryWorld`. It also checks `"74bdfeeb"` and `"80cd02c5"`. This is source validation that belongs in a test or init-time check, not the per-projection path.
- Suggested fix: Resolve once (sync.Once or init with panic, matching registration), use the constant, and keep the source assertions in last_array tests.
- Confidence: confirmed

### [LOW] [BUG] Results scoreboard mutated through a shared pointer
- Location: v2/internal/bap/mission_completion.go:302-308
- Detail: `board` is a value copy, but `board.Players` is a `*[]…`. The assignment `(*board.Players)[0].Rewards = &rewards` mutates the slice that is shared with the retained authority. It may also be shared with public-world scene caches (populated by `retainMissionSensorStatesWithDeferredWorld` under `world.mu`), while this code holds only `primary.mu`.
- Suggested fix: Clone the Players slice before mutating.
- Confidence: possible

## Tests
- Low-value / implementation-coupled tests:
  - mission_completion_test.go:19-188, 977-1033: 25 near-duplicate per-mission wrappers that assert policy constants and call one monolithic helper. Rewrite as table-driven (see HIGH finding).
  - lair_capture_registry_test.go:6-114: registers ~70 selectedAccount burst fixtures (strike-*, mothyards-* except primary-scene, all shore-*). No test loads any of them by name. Their only consumer is fixtures_test.go:25-55, which checks that each def's source equals its prefix constant (tautological). Devil's Refinery entries are used (devils_lair_travel_test.go:8). The file name ("lair") also does not match most of its contents. Delete the unused registrations and rename the file.
  - last_rites_coffin_intrinsic_test.go:122-149 (`TestIntrinsicInteractionFactoryPreservesLostLightWireAndOtherDefaults`): a refactor change-detector that compares the factory to an inline pre-refactor literal and asserts `ObjectFilterKeepExternalRequirement == 0` etc. Its wire walk duplicates lost_to_light_test.go:81-153 (`TestLostToLightCrystalWire…`), which parses the same layout independently. Keep one wire walk and delete the rest.
  - Frozen whole-write retry pattern: about 50 tests clone `storyPartialWriteConn{fail:true}` → `nextStoryBatch` → `finishStoryBatch` → compare bytes. In this chunk: ishtar_collective_test.go:335-391 (near copy of a_strangers_call_tokens_test.go:77-140), last_rites_coffin_intrinsic_test.go:151-212, lost_to_light_test.go:409-474 and mission_cinematic_test.go:137-216. The generic projector property needs one thorough test; the per-mission copies add little. Keep the mission-specific assertions (tokens, door channels) as plain projection-result tests.
  - last_rites_coffin_intrinsic_test.go:175-201: inspects `activity.storyPending[id].batches[0].receipt.written`, private delivery internals. Rewrite against observable outcomes (writes and authority).
  - last_rites_coffin_ack_test.go:126: compares an exact error string ("destination observation outside current authored resource scope"). Use a sentinel error.
  - main_story_registration_test.go:5-73: restates kind, node and level for 32 registrations; it is a constant mirror. It also silently omits firstFirewall and shadowCall, which are registered at main_story_registration.go:17-18. Keep it only if it is tied to source (the per-mission tests already check identities against fixtures).
  - mission_command_publication_test.go:85-178, 235-271: hand bit-walks with magic widths (`55, 32, 193, 1`), which break on any field addition. Acceptable as independent decoders but brittle; prefer comparing against captured records where one exists.
  - matchmaking_test.go:52 and mission_checkpoint_hooks_test.go:35-38: reach into `matchmaker.groups[0].deadline` and mutate `group.members` directly. Implementation-coupled; keep for now.
  - item_state_test.go:30-33: the `t.Log(name, spans)` and the field-count assertion are noise in an otherwise good round-trip test.
  - ishtar_collective_pickup_test.go:30, last_array_finish_test.go:29, last_rites_coffin_ack_test.go:28: assert fixture metadata (frame numbers) equal to themselves. Harmless provenance checks; the SHA check is sufficient.
  - mission_adapter_test.go, mission_cinematic_test.go (via cinematicStoryTrial): mutate the global `activityDefinitions` map. This prevents `t.Parallel` and would race with any concurrent reader.
- Valuable tests (keep):
  - ishtar_collective_test.go: installed-source identity, routing and HUD checks.
  - last_array_test.go:70-384, and :390 (Dark Within captured door triple).
  - last_rites_test.go:58-168: scenario and contract checks.
  - lost_to_light_test.go:155-246: source templates and Baxx.
  - Captured pickup decodes: ishtar_collective_pickup_test.go:11, last_array_finish_test.go:11.
  - Captured coffin ACK tests (last_rites_coffin_ack_test.go).
  - TestLastRitesActualInputPublishesCarryScanAndOnlyFreshExtraction: end-to-end through real ingress.
  - TestMissionTimerMatchesHardware and TestMissionClockMatchesHardware.
  - loot_pickup_test.go hardware allocation tests (:104, :167).
  - TestMissionCombatNativeSerialRestartCountsEveryOwnedTerminal: a strong capture-backed idempotency test.
  - The three results-countdown retry tests (deterministic injected timer).
  - TestMissionCommandPreparationDoesNotLeakOnLaterFailure.
  - TestNativeWeaponDismantlePublishesRetirementCurrentMaterialsAndCore.
  - TestLastRitesSourceAdmissionAndEligibilityUseActualJoinedIdentity.
- Missing behavior coverage:
  - Cold or checkpoint Lens constructor state for the Last Rites Husk carry/deposit. This would have caught the first-wins shadowing bug.
  - `lastRitesSchedule` deadline arming and re-arming. The tests dispatch `last-rites.survival.elapsed` directly.
  - `lostToLightObjective` HUD points and positions against source.
  - Matchmaking expiry, and checkpoint-solo behaviour after a mid-strike Director re-selection.
  - The `item_received.go` normalizers and `noteMetricsAdmission` destination derivation.
  - `missionCombatEventIdentity` legacy (`core == nil`) path across a reconnect.

## Files reviewed
- v2/internal/bap/ishtar_collective.go: duplication (per-mission helpers)
- v2/internal/bap/ishtar_collective_pickup_test.go: valuable (capture-backed)
- v2/internal/bap/ishtar_collective_population.go: duplication only
- v2/internal/bap/ishtar_collective_test.go: valuable; one duplicated retry test
- v2/internal/bap/item_dismantles.go: 1 low (error swallowing)
- v2/internal/bap/item_dismantles_test.go: valuable
- v2/internal/bap/item_received.go: 1 medium (debug scaffolding, unused fields)
- v2/internal/bap/item_state.go: low (inline bias helpers)
- v2/internal/bap/item_state_test.go: good round trip; minor log noise
- v2/internal/bap/lair_capture_registry_test.go: ~70 unused fixture registrations; misnamed file
- v2/internal/bap/last_array.go: duplication
- v2/internal/bap/last_array_finish_test.go: valuable
- v2/internal/bap/last_array_objectives.go: duplication (presentation loop)
- v2/internal/bap/last_array_pickup_test.go: valuable
- v2/internal/bap/last_array_population.go: test-only wrapper `lastArrayPopulation`
- v2/internal/bap/last_array_recovery_population.go: 1 low (per-call source revalidation, literal registry)
- v2/internal/bap/last_array_recovery_test.go: valuable
- v2/internal/bap/last_array_test.go: valuable
- v2/internal/bap/last_rites.go: 1 medium bug (first-wins shadowing)
- v2/internal/bap/last_rites_coffin_ack_test.go: valuable; one exact error-string check
- v2/internal/bap/last_rites_coffin_intrinsic_test.go: one change-detector test, one internals-coupled retry test
- v2/internal/bap/last_rites_extraction.go: clean (careful ownership gating)
- v2/internal/bap/last_rites_objective_test.go: valuable
- v2/internal/bap/last_rites_population.go: clean
- v2/internal/bap/last_rites_startup_test.go: valuable
- v2/internal/bap/last_rites_test.go: valuable
- v2/internal/bap/last_rites_travel_test.go: valuable
- v2/internal/bap/local_scene_initial_test.go: test-only logic helper (no tests in file)
- v2/internal/bap/local_signon_test.go: fine (misplaced package, HTTP flow)
- v2/internal/bap/loot_pickup.go: clean; inline bias encoding
- v2/internal/bap/loot_pickup_incident.go: clean
- v2/internal/bap/loot_pickup_test.go: valuable (hardware fixtures)
- v2/internal/bap/lost_to_light.go: 1 medium (objective placeholder), 1 low (duplicate constructors)
- v2/internal/bap/lost_to_light_population.go: clean
- v2/internal/bap/lost_to_light_test.go: valuable; one duplicated retry test
- v2/internal/bap/main_story_registration.go: clean
- v2/internal/bap/main_story_registration_test.go: constant mirror; omits two registrations
- v2/internal/bap/matchmaking.go: 1 medium (checkpoint coupling), 1 low (no expiry, unused capacity)
- v2/internal/bap/matchmaking_test.go: OK; some private-state coupling
- v2/internal/bap/metrics.go: 1 low (unknown destinations)
- v2/internal/bap/metrics_test.go: OK; enshrines "unknown"
- v2/internal/bap/mission_adapter.go: clean
- v2/internal/bap/mission_adapter_test.go: OK; mutates global definitions
- v2/internal/bap/mission_checkpoint_hooks.go: medium (solo proof via matchmaking), low (test-only cancel)
- v2/internal/bap/mission_checkpoint_hooks_test.go: OK
- v2/internal/bap/mission_checkpoint_transport.go: low (raw kind literals)
- v2/internal/bap/mission_cinematic.go: 1 low/possible bug (nil selectedCore)
- v2/internal/bap/mission_cinematic_result.go: low (magic tags)
- v2/internal/bap/mission_cinematic_result_test.go: valuable
- v2/internal/bap/mission_cinematic_test.go: valuable
- v2/internal/bap/mission_combat_identity.go: 1 low/possible bug (legacy ID namespace)
- v2/internal/bap/mission_combat_identity_test.go: valuable
- v2/internal/bap/mission_command_application.go: clean
- v2/internal/bap/mission_command_publication_test.go: useful but brittle bit-walks
- v2/internal/bap/mission_completion.go: medium (guardian special case, status bytestream), low (shared-pointer mutation)
- v2/internal/bap/mission_completion_test.go: high (monolith + 25 duplicate wrappers); countdown tests valuable
- v2/internal/bap/mission_control.go: low (hard-coded countdown key)
- v2/internal/bap/mission_control_sensors.go: low (predicate naming/duplicated header)
- v2/internal/bap/mission_control_test.go: valuable (hardware timer/clock)
- v2/internal/bap/mission_countdown_admission_test.go: valuable

---
<!-- files: v2/internal/bap/mission_deadline.go .. v2/internal/bap/nexus_deadline.go -->
# Chunk 10 findings

## Summary
The chunk covers the mission fireteam group (admission, reservations, departure, world-ownership ledger, epoch and membership
wire rebasing), mission publication stages and timers, mission stats, XP, rewards, quests, and Nexus. The code is dense but
mostly deliberate, with consistent lock ordering (Session.mu -> group.mu; main.mu -> stream.mu) and receipt-gated commits.
I found two likely concurrency bugs. Mission deadline timers inherit the cancellation context of whichever connection
triggered the last drain. Room counter pointers are mutated in place while an aliased delta is read outside the group lock.
The main maintainability issues are: Nexus re-implements the shared `missionEncounter` machinery; XP limits are hard-coded
in three places; the quest and XP publication pipelines are near-duplicates that have already drifted; and many protocol
values are used raw even where named constants already exist. Tests are mostly strong, behavior-level, and fixture-backed.
A few tests are change detectors or partly tautological.

## Findings

### [BUG-MED] [BUG] Mission deadline timers die with the connection whose request armed them
- Location: v2/internal/bap/mission_deadline.go:25-35, 40-52, 75-77; armed from v2/internal/bap/activity.go:182-191 (`coordinator.scheduleRestorationScan(ctx)`, `adapter.Schedule(ctx, coordinator)`); ctx origin v2/internal/bap/server.go:483 (`ctx, cancel := context.WithCancel(ctx)` per connection in `handleAdmittedConn`).
- Detail: `armMissionDeadline` captures the `ctx` passed to `drain`, which is the per-connection handler context of the request that caused the drain. When the timer fires and that ctx is cancelled, the callback clears `missionTimer`/`missionTimerID` and returns at line 50-51. It does not dispatch, retry, or re-arm. The retry branch at line 75 is also skipped (`ctx.Err() == nil` fails). In a fireteam, `coordinator = a.group.host`, so a guest's or auxiliary world stream's request can arm the host's deadline. A single player is also exposed: a current-world auxiliary connection can drive a drain and then close during a slice handoff. In either case the timer for primary stream 0 (`RequiredStreams: []int{0}`) is silently lost. Recovery depends on some later successful `drain` happening to call `Schedule` again. If no further game event arrives (for example, the Nexus enforcer timer at nexus_deadline.go:21, Crota's End, or Shadow Call windows), the deadline never fires.
- Evidence: line 50 `if a.retired || ctx.Err() != nil { return }`; line 26 also cancels on `ctx.Err() != nil`. Nothing re-arms on another stream's connection.
- Suggested fix: bind deadline timers to the activity lifetime, either an activity-owned context cancelled on retirement or `context.WithoutCancel(ctx)` plus the existing `a.retired`/generation checks. Use only the per-request ctx for the synchronous part.
- Confidence: likely (the code path is confirmed; real-world frequency depends on how often a non-primary connection's request is the last drain before a deadline).

### [BUG-MED] [BUG] Room counter pointers are mutated in place while aliased by a published delta (data race)
- Location: v2/internal/bap/mission_group_admission.go:147-149 (`for _, mask := range room.state.Counters[:2] { *mask |= 1 << slot }`); aliasing created at v2/internal/bap/tower_shared_state.go:38-41 (`dst.Counters[i] = p`), v2/internal/bap/tower_shared_state.go:346 (`m.Counters[1] = &mask`), v2/internal/bap/mission_group.go:355-358 and 455-458.
- Detail: `handleMissionPeerReservation` merges `delta` into `room.state`, so `room.state.Counters[1]` becomes the same pointer as `delta.Counters[1]`. It then unlocks `g.mu` and calls `publishMissionMembership(ctx, room, delta, nil)`, which reads `*delta.Counters[1]` through `cloneMembershipDelta(delta)` under `peer.mu` only. Each peer write can take up to 5s. A concurrent `prepareMissionGroupAdmission` on another connection holds `g.mu` and writes `*mask |= 1<<slot` through `room.state.Counters[1]`, which is the same address. `releaseMissionPeerReservation` (`delta.Counters[1] = &mask`) creates the same pattern. The retire path (mission_group_departure.go:29-33) already uses copy-on-write (`resourcePointer(*mask &^ bit)`), so the code is inconsistent.
- Evidence: see the locations above. Under the race detector this is a write/read race. In practice the published reservation snapshot may or may not include the newly connected bit.
- Suggested fix: use copy-on-write in admission (`room.state.Counters[i] = resourcePointer(*room.state.Counters[i] | bit)`), or make `mergeTowerMembership` copy counter values, or clone `delta` before releasing `g.mu`.
- Confidence: likely

### [MED] [DUPLICATION] Nexus re-implements the shared mission encounter machinery
- Location: v2/internal/bap/nexus_approach.go:7-12, 33-50; twin v2/internal/bap/mission_encounter.go:5-43
- Detail: `nexusApproachGroup` is `missionEncounterGroup` plus per-group `Registry` and `Objective`. `nexusApproachCommands` is the same loop as `missionEncounterCommands` (resolve members via `missionSquadMembers`, then `missionSquadCommands(..., true)`), but without retire support and with a hard-coded "nexus" catalog. About 25 other missions use `missionEncounterCommands` (a_strangers_call_population.go, echo_chamber_population.go, regicide_population.go, and others). Nexus is the only outlier. The Dig Site registry `0x5de7d8e2` is repeated eight times unnamed (nexus_approach.go:23-29, nexus.go:112).
- Suggested fix: express Nexus groups as `missionEncounter{MapBubble, Registry, Objective, Groups}` per effect. Split Dig Site into its own encounter with a named registry constant. Delete `nexusApproachGroup`/`nexusApproachCommands`.
- Confidence: confirmed

### [MED] [DUPLICATION] Per-activity XP limits are hard-coded in three places
- Location: v2/internal/bap/mission_xp.go:14-24 (switch: dark-within/guardian-intro 200, restoration 250, warmind 55); twins v2/internal/game/builtin_definitions.go:26,33 (`MaxAmount: 200`), v2/internal/game/restoration_definition.go:10 (`MaxAmount: 250`), v2/internal/game/warmind_definition.go:15 (`MaxAmount: 55`); third copy in v2/internal/bap/mission_xp_bounds_test.go:16-19.
- Detail: the game runtime already validates `activity.xp` against `CommandCapability.MaxAmount`. The BAP adapter re-encodes the same table keyed by kind string. Any mission that enables `policy.awardXP` in mission_common.js without editing this switch has maximum 0 and fails with a misleading "invalid mission XP command". The test hardcodes the numbers again instead of checking adapter/definition agreement.
- Suggested fix: derive the bound from the activity's `game.Definition` capabilities, or drop the adapter check and rely on runtime validation. Have the test assert agreement with the definitions.
- Confidence: confirmed

### [MED] [DUPLICATION] Quest and XP progression publishers are near-duplicates that have already diverged
- Location: v2/internal/bap/mission_quests.go:13-76 (`advanceMissionQuests`); twin v2/internal/bap/mission_xp.go:64-123 (`pushRewardProgressions`)
- Detail: both take `questSyncMu`, call `reconcileCurrentQuestState`, merge `award.QuestChanges` via `mergeQuestMutationResults`, call `BuildQuestInventoryUpdate`, re-parse the payload, append `appendMissionProgressionWorld`, re-marshal, and enqueue. Only `pushRewardProgressions` also calls `currentQuestPublication` (retained claims) and `appendCurrentSubclassTalent`. So a quest completion that also grants XP publishes a different, possibly stale, subclass item than the XP path does. `pushRewardProgressions` also builds `list` with `buildBountyProgressionDelta` and fetches `ownedInvestmentKeys`, then discards both when `questsChanged || retainedClaims` (lines 101-111). `advanceMissionQuests` appends to `mutations.RetiredKeys` (line 55), which may alias the merged result's backing array.
- Suggested fix: extract one `publishCurrentInvestmentDelta(ctx, characterID, questChanges, extraRetired)` used by both. Decide explicitly whether subclass talent and retained claims belong in both paths.
- Confidence: confirmed (duplication); possible (divergence matters in practice)

### [MED] [BYTESTREAM] Raw protocol numbers used where named constants exist or should exist
- Location:
  - SelectedAccountKind literals: v2/internal/bap/mission_group_world.go:524 (`0x19`, `0x20`, `0x1a`), 557, 564 (`0x18`), 600-603 (`0x18`, `0x2a`); v2/internal/bap/mission_group_epoch_wire.go:30, 93 (`RowKind == 4`), 98 (`0x2a, 0x17, 0x18`); v2/internal/bap/mission_snapshot_publication.go:162 (`generatedResponse(..., 2, core.World.Marshal())`). `selectedAccountEntityPurge = 0x1a` and `selectedAccountEntityAbdication = 0x20` already exist at v2/internal/bap/selected_account_departure_ack.go:21-22.
  - Combat incident tags: v2/internal/bap/mission_stats.go:32-35 (1662, 1484, 1893, 1948, 3053), 51 (2396), 68 (469, 2952, 174), 191-192 (2620, 402), 430-443 (XP class tags). None are named, although the comments explain them.
  - Stat vector slots: v2/internal/bap/mission_stats.go:201 (`0, 4, 10, 11, 18, 20, 22`); reused by tests as `values[20]`, `values[22]`, and so on.
  - Schema/selector ids: v2/internal/bap/mission_rewards.go:30, 52 (`0x808019a8` twice); v2/internal/bap/mission_delivery.go:104 (`[]int{3, 5, 11}` SchemaSelectedCharacter fields); v2/internal/bap/mission_publication_stages.go:276 (`bitAt(s.body, 41)`), 230 (`Variant != 34`); mission_objective_timer_publication.go:39 (`Variant != 32`).
- Detail: CLAUDE.md asks for named protocol values. Several of these are already named elsewhere, and the raw forms obscure the meaning of the epoch/crossing state machine.
- Suggested fix: add constants (for example `SAEntityAuthorityClaim`, `SAEntityAuthorityRelease`, `SAEntityPurgeAck`, `SAEntityEpoch`, `SAJoinResult`, `SAWorldState`, and `combatTagDeath`), plus a named stat-slot enum, and use them here.
- Confidence: confirmed

### [LOW] [BUG] Admission host takeover condition is tautological and skips the generation bump
- Location: v2/internal/bap/mission_group_admission.go:144 (`if room.host == nil || room.host.closed.Load() && g.slots[a] == slot { room.host = s }`)
- Detail: `slot` was read from `g.slots[a]` at line 40, and slots are only assigned at reservation, so `g.slots[a] == slot` is always true. As a result, any newly admitted stream becomes room host whenever the previous host's socket is closed but not yet retired. The departure path (mission_group_departure.go:43-55) instead elects the lowest connected slot, increments `room.state.Groups`, and rewrites `Owner`. This path changes `room.host` without a new generation or owner, so `reservedMissionManagerMatches` (which keys on `Groups`) and the native manager generation can disagree.
- Suggested fix: decide the intended guard (probably the launch host slot, or `g.host == a`). Route host changes through one helper that bumps `Groups` and `Owner`.
- Confidence: possible

### [LOW] [BUG] Snapshot flush keeps only the last cinematic publication when several are demanded
- Location: v2/internal/bap/mission_snapshot_publication.go:170-190, 261-294
- Detail: `cinematic` is overwritten by the guardian, city, and destination branches in turn. Rows from all of them are appended, but only the last one's `states`, `baseline`, `clock`, `observations`, and `events` reach the receipt. If two demands were ever set together, the earlier publication's authority would be sent but never committed.
- Suggested fix: return an error if more than one of `guardian`/`city`/`destination` is set, or accumulate the publications into a list.
- Confidence: possible (they are probably mutually exclusive by catalog today)

### [LOW] [BUG] Reward delivery reports success on slot exhaustion and abandons later awards
- Location: v2/internal/bap/mission_delivery.go:56-60
- Detail: when `missionRewardReferenceSlotsInRange` fails, the function logs a warning and `return nil` for the whole call. Later pending awards are not attempted, and the caller cannot tell that delivery stalled. The award stays pending, which is documented, but nothing surfaces to the player or retries apart from the next 00cd.
- Suggested fix: `continue` to the next award, and return a typed "pending" result or metric.
- Confidence: confirmed

### [LOW] [BUG] Ignored marshal error in admission constructor
- Location: v2/internal/bap/mission_player_initial.go:12 (`record, _ := (PlayerSensorRecord{...}).marshal()`)
- Detail: on error this silently returns empty data with 0 bits, which checkpoint_player.go:39 then publishes.
- Suggested fix: propagate the error, as `buildAdmittedPlayerRecord` already does.
- Confidence: confirmed (low impact)

### [LOW] [INCOMPLETE] Unresolved identities and heuristics marked in comments
- v2/internal/bap/mission_stats.go:58-76: respawn classification uses only payload size, tags, and an enum. The comment says "producer binding remains unrecovered" and that the initial/join distinction between enum 0 and 1 "is unresolved". To settle it, recover the producer of schema 80802ddb and test a negative capture with a matching shape.
- v2/internal/bap/nexus.go:33-35: "a named spawn group remains unresolved"; initial spawn uses `EmptyDefinitionHash`.
- v2/internal/bap/mission_shotgun.go:31-35: compact flags are decoded with index 0 = LSB of the 13-bit MSB-first read, so the last written flag is index 0. Only one test fixture (index 9, "Guardian melee") covers the flag half, and its expected index is not shown to be independent of this decoder. Evidence that would settle it: the native 0027f630 loop order. Confidence: possible.

### [LOW] [ARTIFACT] Comments cite untracked evidence paths
- v2/internal/bap/mission_shotgun.go:51 cites `captures/ps3/analysis/20261008-strike-inventory/combat-attack-tags.json`, which is untracked (`git ls-files` returns nothing; the whole directory is `??`). moon_mars_strike_variants_test.go:5 cites "activity-matrix.json" in the same untracked directory. A tracked copy exists under `testdata/research/ps3/analysis/20261008-strike-inventory/`, which moon_mars_actor_identity_test.go:35 uses. Point the comments there.

### [LOW] [DUPLICATION] Smaller repeated idioms
- Death receipt identity format string duplicated: v2/internal/bap/mission_death_input.go:108 and :130 (`"combat/player/%016x/%x/death/%s"`). Extract `missionDeathReceiptID(generation, identity, serial)`.
- Per-peer send, 5s timeout, Warn, and `conn.Close()`: v2/internal/bap/mission_group.go:401-412 vs v2/internal/bap/tower_shared_state.go (`publishToPeer`, about lines 352-370).
- Sign-biased int32 decode/encode `^ 0x80000000` appears 59 times in non-test bap code (in this chunk: mission_progression_baseline.go:60, mission_progression_world.go:296, mission_rewards.go:32, 61). Only `writeOptionalSelectedBiasedInt32` exists. Add read/write helpers.
- `changed`-map merge block repeated four times in mission_publication_stages.go:176-213. Use `maps.Copy` into a lazily created map.

### [LOW] [BYTESTREAM] Hand-coded presence bitmap for world character progression
- Location: v2/internal/bap/mission_progression_world.go:20-42 (`for range 3 { WriteBit(false) }`, `for range 13 { WriteBit(false) }`, fixed root3/root4 layout).
- Detail: the code is validated against a native body (good test), but the field positions are implicit. Schema-span helpers already exist for SchemaWorldCharacter/SchemaCharacterBuild (selected_schema.go, stored_metadata.go:75-80 `replace(...)`).
- Suggested fix: build the record through the schema writer with named root and build field indices.

### [LOW] [INCOMPLETE] Efficiency of incident handling
- v2/internal/bap/mission_stats.go:78-182: one incident is decoded by `DecodeCombatIncident` repeatedly (classifyMissionCombat, then missionPrimaryWeaponKill, darkWithinWizardKill, missionCombatXP/darkWithinCombatXP, missionDeathEventIdentity, and missionShotgunWeaponKill in authored_strike_input.go:288), and each re-classifies. Line 102 also does a `Store.Character` DB read for every incident before cheap filters. Line 106 re-reads the subject key at a hard-coded payload bit 35 instead of using `report.Context.Header.Subject.Key`.
- v2/internal/bap/mission_group.go:212-241: for every reservation identity, it iterates over all main sessions in the registry and runs `accountProjectionState` (DB queries) while holding the global `r.missionMu`.

### [LOW] [BYTESTREAM] Nexus scene indices partly unnamed
- v2/internal/bap/nexus.go:65 (`Index: 40` Dig Site), 85 (`Index: 120` Commons), 35 (`15 * 8`), while Engineering and Ruins use named constants (nexus.go:17-18). Make them consistent.

## Tests
- Low-value / implementation-coupled tests
  - v2/internal/bap/mission_xp_bounds_test.go:10-40: compares exact error strings and repeats the XP table a third time. It does not check agreement with `game` definitions. Rewrite to assert adapter limit == definition `MaxAmount`.
  - v2/internal/bap/mission_stats_test.go:239-280 (`TestMissionStatsReassertsOwnedCountersAfterSceneReset`): its expected bytes come from `buildMissionStatsSensorState`, which uses the same `missionScoreboard` path as the projection, so the comparison is partly tautological. Keep the "all 23 slots present" intent, but assert decoded values.
  - v2/internal/bap/mission_stats_test.go:113-160 and 210-237: hand-walk the bitstream with fixed offsets (`r.u(42)`, `r.u(7) != 23`). They are layout change-detectors and overlap each other. Merge them into one decode via `parseActivityScoreboard`.
  - v2/internal/bap/mission_player_sequence_test.go (throughout, for example 172, 187, 257-266, 542, 632, 652, 679): assertions read private domain fields (`missionPlayerSequence.pending.candidate`, `.active`, `.current`) next to the behavioral `core.Senses` checks. Keep the behavioral checks and drop the private-field checks where the Senses outcome already covers them.
  - v2/internal/bap/moon_mars_strike_variants_test.go:7-65: the node to catalog/level table duplicates `installedStrikeActivities`. Useful as a guard, but it is a change detector. Keep.
  - v2/internal/bap/mission_group_test.go:318-342 (`TestActivityMutexRebindingWaitsForOldHolder`): uses a 10ms negative wait. It can false-pass but not false-fail. Acceptable.
  - v2/internal/bap/mission_misadventure_test.go:11: reads its fixture from `progress_logs/devils-lair-20260918-evidence/...`. progress_logs is append-only history, not a fixture store. Move the fixture to `testdata/` or `captures/`.
- Valuable tests (keep)
  - mission_death_input_test.go: native death fixtures with sha256-pinned bodies, about 25 admission negatives, retry and reconnect dedup. Excellent.
  - mission_rewards_test.go, mission_progression_world_test.go:51-70/86-148, mission_stats_test.go:58-111/162-208, moon_mars_checksum_test.go, moon_mars_actor_identity_test.go: independent hardware or package fixtures.
  - mission_group_test.go, mission_group_reservation_release_test.go, mission_peer_service_lease_test.go, mission_peer_world_lease_test.go: end-to-end fireteam admission, all-or-nothing reservation, and negative controls against native request fixtures.
  - mission_group_world_test.go and mission_group_membership_wire_test.go: receipt fencing, epoch wrap, partial-write non-commit through the real encrypted writer.
  - mission_load_test.go, mission_publication_stages_test.go, mission_results_publication_test.go: partial-write retry byte-identity, role barriers, no commit on overflow.
  - nexus_cohort_progression_test.go: 142 native C06 bodies through the real handler and script.
- Missing behavior coverage
  - Deadline firing when the arming connection's ctx is cancelled (the BUG-MED above); `armMissionDeadline` retry and backoff; the Nexus enforcer deadline (`scheduleNexusDeadline`) in the bap layer.
  - `claimReservedMissionServiceLease` "matches multiple authenticated managers" and role-mismatch branches; `departMissionTransport` persistence; host promotion via `prepareMissionGroupAdmission` line 144.
  - `deliverMissionRewardsOnReturn` slot exhaustion and multi-award ordering.
  - Concurrency between reservation publication and admission (counter aliasing); no `-race` run in CI (.github/workflows/ci.yml:65 runs plain `go test ./...`).

## Files reviewed
- v2/internal/bap/mission_deadline.go: 1 finding (BUG-MED ctx binding)
- v2/internal/bap/mission_death_input.go: 1 duplication note
- v2/internal/bap/mission_death_input_test.go: clean, valuable
- v2/internal/bap/mission_delivery.go: 2 notes (swallowed pending, raw field ids)
- v2/internal/bap/mission_encounter.go: clean (twin of nexus_approach)
- v2/internal/bap/mission_entry_gates_test.go: clean
- v2/internal/bap/mission_full_authority_test.go: clean
- v2/internal/bap/mission_group.go: 2 findings (aliasing race source, O(N) DB under lock), 1 duplication
- v2/internal/bap/mission_group_admission.go: 2 findings (in-place counter mutation, tautological host guard)
- v2/internal/bap/mission_group_departure.go: clean (reference copy-on-write pattern)
- v2/internal/bap/mission_group_epoch_wire.go: raw row kinds
- v2/internal/bap/mission_group_epoch_wire_test.go: clean, valuable
- v2/internal/bap/mission_group_membership_wire.go: clean
- v2/internal/bap/mission_group_membership_wire_test.go: clean, valuable
- v2/internal/bap/mission_group_player_publication_test.go: clean
- v2/internal/bap/mission_group_reservation_release_test.go: clean, valuable
- v2/internal/bap/mission_group_test.go: 1 minor timing note
- v2/internal/bap/mission_group_world.go: raw request/row kinds
- v2/internal/bap/mission_group_world_test.go: clean, valuable
- v2/internal/bap/mission_liveness.go: clean
- v2/internal/bap/mission_liveness_test.go: clean
- v2/internal/bap/mission_load.go: clean
- v2/internal/bap/mission_load_test.go: clean, valuable
- v2/internal/bap/mission_misadventure_test.go: fixture under progress_logs
- v2/internal/bap/mission_object_timer_publication.go: clean
- v2/internal/bap/mission_objective_timer_publication.go: clean (raw variant 32)
- v2/internal/bap/mission_participant_rewards_test.go: clean, valuable
- v2/internal/bap/mission_peer_service_lease.go: clean
- v2/internal/bap/mission_peer_service_lease_test.go: clean, valuable
- v2/internal/bap/mission_peer_world_lease_test.go: clean, valuable
- v2/internal/bap/mission_player_initial.go: 1 finding (ignored error)
- v2/internal/bap/mission_player_sequence.go: clean
- v2/internal/bap/mission_player_sequence_test.go: implementation-coupled assertions
- v2/internal/bap/mission_policy_fixture_test.go: clean (native-frame comparisons)
- v2/internal/bap/mission_population.go: clean
- v2/internal/bap/mission_population_catalog.go: clean
- v2/internal/bap/mission_population_test.go: clean
- v2/internal/bap/mission_progression_baseline.go: biased-int idiom
- v2/internal/bap/mission_progression_world.go: hand-coded presence bitmap
- v2/internal/bap/mission_progression_world_test.go: clean, valuable
- v2/internal/bap/mission_publication_stages.go: raw bit/variant numbers, repeated merge block
- v2/internal/bap/mission_publication_stages_test.go: clean, valuable
- v2/internal/bap/mission_quests.go: duplication with mission_xp.go
- v2/internal/bap/mission_quests_test.go: clean
- v2/internal/bap/mission_respawn_test.go: clean
- v2/internal/bap/mission_results_publication_test.go: clean, valuable
- v2/internal/bap/mission_rewards.go: unnamed schema id
- v2/internal/bap/mission_rewards_test.go: clean, valuable
- v2/internal/bap/mission_sensor_state.go: clean
- v2/internal/bap/mission_shotgun.go: untracked evidence path; flag-order possible issue
- v2/internal/bap/mission_shotgun_test.go: clean
- v2/internal/bap/mission_snapshot_publication.go: 1 possible bug (cinematic overwrite), raw kind 2
- v2/internal/bap/mission_stats.go: unnamed tags/slots, repeated decode, incomplete respawn binding
- v2/internal/bap/mission_stats_test.go: 2 low-value tests, 2 valuable
- v2/internal/bap/mission_subclass_xp_test.go: clean
- v2/internal/bap/mission_world_publication.go: clean
- v2/internal/bap/mission_xp.go: XP-bound duplication, quest-publisher duplication
- v2/internal/bap/mission_xp_bounds_test.go: change detector
- v2/internal/bap/moon_mars_actor_identity_test.go: clean, valuable
- v2/internal/bap/moon_mars_checksum_test.go: clean, valuable
- v2/internal/bap/moon_mars_strike_variants_test.go: change-detector table; untracked path in comment
- v2/internal/bap/nexus.go: unnamed registry/scene indices; unresolved spawn group
- v2/internal/bap/nexus_approach.go: duplication of mission_encounter.go
- v2/internal/bap/nexus_cohort_progression_test.go: clean, valuable
- v2/internal/bap/nexus_deadline.go: inherits the deadline ctx bug

---
<!-- files: v2/internal/bap/nexus_population.go .. v2/internal/bap/offline_story_lifecycle_audit_test.go -->
# Chunk 11 findings

## Summary
- The 7 implementation files are small and mostly sound. The offline mission inventory produced identical output across 6 runs (`v2/cmd/mission-dependency-inventory`, md5 identical), and `go vet -tags offlineaudit ./v2/internal/bap` is clean.
- 31 of the 42 test files are `//go:build offlineaudit` diagnostics, roughly 8.7k lines. CI never runs them, most only `t.Logf`, and the suite cannot pass when run as a whole. Two of the tagged files are actually pure, self-contained regression tests that should be ordinary tests.
- Worst problems:
  - Two "published-member boundary" audits throw away the independently decoded membership and feed the fully merged prefix instead (dead store).
  - The "supplied-dispatch" oracles assert exact equality only under hand-picked clock constants.
  - One audit depends on an ignored `.d1/runlogs` path.
  - Capture-scanning, prior-state restoration and record hand-decoders are copy-pasted 10 to 15 times.
- Production duplication: the Guardian trigger map is copied into the legacy inventory. The 2934/13 and 2805/58 incident predicate is repeated in 4 mission files, and the Dark Within copy omits the owner check that the Warmind and Restoration copies apply.

## Findings

### [BUG-MED] [TEST] Independent membership boundary is decoded and then discarded (dead store)
- Location: v2/internal/bap/offline_city_entry_event_test.go:58-81; v2/internal/bap/offline_activity_entry_test.go:70-106
- Detail: In the City entry audit, the loop at 60-80 decodes frame 3538's S0b membership into `prepared.data.membership`. Line 81 then unconditionally overwrites it with `resourcePointer(cloneMembershipDelta(core.Membership))`, so the "earlier3538 membership receipt is the declared entry boundary" is never used. The activity-entry audit has the same pattern: it finds `binding` (lines 97-100), builds `prepared` from it at line 105, and line 106 replaces it with the whole merged prefix. In both cases the binding search only acts as an existence guard. The oracle actually runs `prepareActivityPlayerEntry` on the full accumulated membership, not on the claimed published delta.
- Evidence: `prepared := &selectedAccountPreparedPublication{data: selectedAccountPublicationData{membership: binding}}` is immediately followed by `prepared.data.membership = resourcePointer(cloneMembershipDelta(core.Membership))`.
- Suggested fix: Decide which input is intended. If the boundary delta is the input, drop line 81/106. If the full prefix is the input, delete the dead decode loop and correct the comments at offline_city_entry_event_test.go:12-15 and 58-59, and offline_activity_entry_test.go:12-14.
- Confidence: confirmed

### [BUG-MED] [BUG] (cross-reference, outside chunk) Dark Within accepts ghost interaction incidents without the owner check
- Location: v2/internal/bap/dark_within_objectives.go:37. Twins: v2/internal/bap/warmind_objectives.go:60, v2/internal/bap/restoration_mission.go:77
- Detail: I found this while verifying the legacy-inventory incident rows (offline_mission_inventory_legacy.go:140-144). Warmind and Restoration accept `2934/len13` and `2805/len58` only when `validOwner(readMSBUintBits(payload,35,64))` or `owns(...)` holds. Dark Within uses the same tag/length predicate with no owner test, so in a fireteam an incident attributed to another character could advance `lunar-ghost`.
- Suggested fix: Add a single named predicate, for example `isOwnedInteractionEvidence(incident, owner)`, plus named constants for 2934/2805 and their payload lengths. Use it in all four call sites (dark_within, warmind, restoration, devils_lair_objectives.go:153) and in the inventory rows.
- Confidence: possible. The chunk owner of dark_within should confirm whether foreign incidents can arrive on `restorationSocket==1`.

### [HIGH] [TEST] Pure regression tests are hidden behind the opt-in `offlineaudit` tag and never run in CI
- Location: v2/internal/bap/offline_player_monitor_test.go:1-32; v2/internal/bap/offline_activity_incident_test.go:1-96
- Detail: Neither file needs env vars, ignored files or captures outside tracked `testdata/`:
  - `TestOfflinePlayerMonitorIndependentInitialRecords` checks two hardware-derived 191-bit PlayerMonitor records.
  - `TestActivityIncidentsHardwareLayouts` round-trips three hardware incident layouts from tracked `testdata/activity-incidents.json` and also rejects truncation, extension and nonzero padding.

  These are exactly the independent-fixture tests the project wants, but the build tag keeps them out of `go test ./...`. CI does not pass `-tags offlineaudit` (only tools/README.md mentions it). I found no untagged twin (grepped for the hex literal and the fixture name).
- Suggested fix: Remove the build tag from both files, or move the test bodies into untagged files.
- Confidence: confirmed

### [HIGH] [TEST] The offline audit "tests" are mostly log-only diagnostics, and the suite cannot pass when run as a whole
- Location: all 31 `//go:build offlineaudit` files in this chunk.
  - Examples of log-only tests: offline_global_current_audit_test.go:13, offline_activity_event_survey_test.go:15, offline_city_completion_edge_test.go:13, offline_guardian_ordered_startup_test.go:255, offline_gameplay_clock_lifecycle_test.go:14/76, offline_auxiliary_handoff_test.go:567/652/878/946/1049, offline_membership_causal_test.go:339, offline_city_unload_test.go:205, offline_city_startup_audit_test.go:17, offline_startup_objective_test.go:14.
  - Missing env var → `t.Fatal`: offline_admission_audit_test.go:76, offline_destination_admission_audit_test.go:66-70, offline_dispatch_audit_test.go:143-145/421, offline_bootstrap_audit_test.go:26-30/235-240/356.
  - Missing env var → `t.Skip`: offline_lifetime_reset_test.go:18, offline_passenger_causal_test.go:22, offline_mission_scene_audit_test.go:18, offline_story_lifecycle_audit_test.go:28.
- Detail: Most tagged tests only `t.Logf` survey output, and their single assertion is "count > 0". They are report generators written as tests. Because some missing env vars cause `t.Fatal` and others `t.Skip`, `go test -tags offlineaudit ./v2/internal/bap` fails unconditionally, so a regression in the useful exact-match audits (for example `TestOfflineMembershipCausalTransitions` and `TestOfflineGuardianIntroSuccessorChronology`, which do assert) is indistinguishable from a missing env var. `TestOfflineGuardianDispatchAudit` and `TestOfflineSelectedAccountDispatchAudit` (offline_dispatch_audit_test.go:121-127) are identical wrappers.
- Suggested fix:
  - Use `t.Skip` consistently when a required env var is unset.
  - Move pure surveys/reports into a `v2/cmd/` audit tool or a single `TestOfflineSurveys` driver that writes JSONL.
  - Keep as tagged tests only the windows that assert exact behaviour against tracked captures, and consider running those in CI (all their capture inputs are tracked; see the resident-scene exception below).
  - Delete one of the duplicate dispatch wrappers.
- Confidence: confirmed

### [MED] [TEST] "Supplied-dispatch" oracles only assert under hand-chosen clock constants
- Location:
  - offline_city_phase_event_test.go:38,49 (126/112); assertion only `if explicit && !equal` at 85
  - offline_city_unload_test.go:33,57,136 (242/237/250); assertions at 97, 194
  - offline_city_startup_audit_test.go:154-161 (64/69/71/148); assertion at 344 skips "ready" entirely
  - offline_guardian_ordered_startup_test.go:26-27 (90/91); assertion only `externalClock` at 244
  - offline_guardian_encounter_test.go:28 (388); assertion at 329
  - offline_guardian_intro_chronology_test.go:29-30 (132/143, 1101/1116)
  - offline_gameplay_clock_lifecycle_test.go:150-153 (4907, 4919, ...)
- Detail: Every "immediate" variant only logs. Exact-match assertions fire only when a per-sample sequence constant is injected through `restoreSensorClock`. The comments call these values "exogenous/declared", but they are not derived from anything in the prior state, and they appear to have been chosen so that generated samples equal the target's. That makes the passing assertion partly tautological: it shows the encoder reproduces the bytes given the target's clock, not that the server's scheduler would choose it.
- Suggested fix: Record where each constant comes from, for example "= target S05 sequence − N" with a reason. Or assert the field-masked comparison in the immediate mode and treat clock equality as a separate, logged gap. At minimum, make the immediate mode assert everything except the sequence/clock bits.
- Confidence: likely (inferred from structure; I did not decode each target's sequence)

### [MED] [ARTIFACT] Audit depends on ignored `.d1/runlogs` captures
- Location: v2/internal/bap/offline_resident_scene_audit_test.go:19-23, 77-95
- Detail: `source = filepath.Join("../../../.d1/runlogs/strike-matchmaking-20260914", run, "decrypted_bap.jsonl")` applies to runs 20260727-105633 and 20260729-221514. `captures/ps3/traffic/20260727-105633/` is tracked, but its `decrypted/decrypted_bap.jsonl` is not, so the test `t.Fatal`s for anyone without that local `.d1` state. The Lair-globals assertion at 77-95 is therefore unreproducible. It also uses `../../../` relative paths, while sibling tests use `resolveRepoRelativePath`.
- Suggested fix: Track the needed decrypted derivative (or a reduced `captures/ps3/analysis/...` extract), or gate those runs behind an env var with `t.Skip`. Use `resolveRepoRelativePath`.
- Confidence: confirmed

### [MED] [TEST] Objective timer "independently captured" golden is the server's own RPCS3 output
- Location: v2/internal/bap/objective_timer_presentation_test.go:24, 43-45
- Detail: The fixture `v2/testdata/research/rpcs3/analysis/20261015-hud-countdown/shadow-hidden-running-objective.json` declares `source: captures/rpcs3/analysis/20261015-sleeper-shadow-completion/timer-publications.json`. That is an RPCS3 run against this server, so `payload_hex` was produced by this repo's own `PlayerObjectiveState.record` encoder. The failure message "differs from independently captured authority" overstates it: this is a regression golden of earlier self-output. The single-bit-flip checks (PlayerMask/ObjectiveCount/ShowTimer/Running) are good invariants and worth keeping.
- Suggested fix: Relabel the golden as a regression baseline, or replace it with a hardware PS3 objective record that has a timer, if one exists in `captures/ps3/traffic`.
- Confidence: likely (based on the fixture's declared source)

### [MED] [DUPLICATION] Capture JSONL scanning, target-row collection and prior-state restoration are copy-pasted across the audits
- Location:
  - Scanner + `bap_connection` counter reimplemented in: offline_activity_event_survey_test.go:27-56, offline_resident_scene_audit_test.go:24-46, offline_admission_audit_test.go:93-117, offline_destination_admission_audit_test.go:77-103, offline_auxiliary_publication_test.go:39-71, offline_auxiliary_handoff_test.go:41-75/575-588/662-678/774-797/880-895/966-980/1051-1075, offline_membership_causal_test.go:49-80/344-361, offline_lifetime_reset_test.go:22-36/85-99, offline_passenger_causal_test.go:206-216/275-322, offline_bootstrap_audit_test.go:37-64/246-255/361-393, offline_dispatch_audit_test.go:162-225, offline_guardian_intro_chronology_test.go:234-282. The shared helper already exists at offline_startup_feedback_test.go:721-762 (`startupAuditConnectionPrefix`).
  - "Collect expected rows at frame N, set Context": offline_city_result_event_test.go:56-70, offline_guardian_startup_audit_test.go:78-92/149-163, offline_guardian_ordered_startup_test.go:183-197, offline_startup_feedback_test.go:103-117/181-195/466-480, offline_city_phase_event_test.go:59-73, offline_city_unload_test.go:71-85, offline_guardian_encounter_test.go:292-306, offline_guardian_intro_chronology_test.go:193-207, offline_city_startup_audit_test.go:310-328.
  - Prior membership/globals/world/towerBubble restoration: offline_guardian_ordered_startup_test.go:59-151 ≈ offline_guardian_encounter_test.go:56-186 ≈ offline_city_phase_event_test.go:95-242 ≈ offline_membership_causal_test.go:239-274 ≈ offline_city_startup_audit_test.go:201-296.
  - The full-reset survey twins differ only in variant (16 vs 6), reader and label: offline_lifetime_reset_test.go:16-76 ≈ 79-139.
- Suggested fix: Add a single `captureFrames(path, filter)` iterator, a `responsesAt(path, conn, order, ctx*)` helper and a `restorePriorSelectedState(t, s, frames)` helper. Parameterize the reset survey by `(variant, reader)`. This would remove well over 1k lines.
- Confidence: confirmed

### [MED] [DUPLICATION] [BYTESTREAM] Hand-written bit decoders for typed records in tests; production lacks readers
- Location:
  - SequenceSensorState decoded three times: offline_auxiliary_handoff_test.go:712-723, 1001-1011, 1027-1044 (`sequenceAuthorityForAudit`)
  - ObjectInitialState header poked by hand: offline_startup_feedback_test.go:639-650
  - Cinematic prefix: offline_gameplay_clock_lifecycle_test.go:53-56
  - Passenger record: offline_passenger_causal_test.go:176-194
  - PlayerObjectiveState full decoder exists only in the tagged test: offline_startup_objective_test.go:78-156 (`startupAuditObjective`)
  - Identity field by byte offset `group.Identity[24:32]` instead of `ParseSelectedAccountJoinIdentity`: offline_auxiliary_handoff_test.go:619
  - Production encoders: v2/internal/bap/sensor_commands.go:19 (`SequenceSensorState.record`), v2/internal/bap/player_objective_state.go:62 (`PlayerObjectiveState.record`)
- Detail: Production has encoders for these states but no decoders, so every audit re-derives the bit layout. Untagged tests therefore cannot do decode/encode round-trips of hardware objective/sequence/passenger records, and layout drift between these copies and the encoders goes unnoticed (the tagged files are not run).
- Suggested fix: Add `readSequenceSensorRecord`, `readPlayerObjectiveRecord(record, prior)` and `readPassengerRecord` next to their encoders, like the existing `readActivityLifetimeRecord`/`readCinematicSensorRecord` in activity_admission_state.go. Use them in the audits and add untagged hardware round-trip tests.
- Confidence: confirmed

### [MED] [DUPLICATION] Legacy inventory copies Guardian's function-local trigger map
- Location: v2/internal/bap/offline_mission_inventory_legacy.go:123-131; twin v2/internal/bap/guardian.go:76-83 (plus the weapon-pickup key at guardian.go:96)
- Detail: The inventory hard-codes the same `{0xecf574b5,29,31}:"encounter-loaded" … {0x992bb471,29,34}:"weapon-objective"` map as a "reviewed subset". The two match today, but any edit to guardian.go silently desyncs the inventory, which claims to be "not a second mission policy registry" (legacy.go:12). Line 130 adds `dock-boss-started` for `{0x062dd95d,29,16}`, a key already present in `guardianCombatEffects` as `dock-boss`, so the ID `dock-boss-started` never appears. Verified in the generated inventory: the row is `dock-boss` with input_events `["guardian.effect:dock-boss","guardian.boss.started"]`.
- Suggested fix: Hoist the guardian.go map to a package-level `guardianTriggerEffects` used by both. Remove or rename the absorbed `dock-boss-started` row.
- Confidence: confirmed

### [MED] [INCOMPLETE] Warmind defense inventory is discovered by feeding a synthetic sense record to the live classifier
- Location: v2/internal/bap/offline_mission_inventory_legacy.go:165-171
- Detail: `StorySenseRecord{Sensor: key, Sequence: 1, NativeFields: map[int]uint64{7: 0}, State: 1, Words: [2]uint32{1, 0}}` is passed to `warmindDefenseEvent` to probe which keys produce an event. If the classifier gains another guard (for example a different NativeFields requirement), defense bindings silently disappear from the inventory. The "known custom binding missing" check (208-212) only covers keys added beforehand. inventory_test.go:140-145 partially guards this by asserting keys 30/42/48.
- Suggested fix: Expose the index set (warmind_defense.go:19 `case 30, 31, 32, 33, 35, 37, 38, 39, 40, 42`) as a named exported-to-package slice, and enumerate it directly.
- Confidence: confirmed

### [LOW] [BUG] Legacy binding merge uses `slices.Compact`, and duplicate IDs depend on map order
- Location: v2/internal/bap/offline_mission_inventory_legacy.go:15-24, 32, 49, 76-77, 110, 120, 123
- Detail: `slices.Compact` only removes adjacent duplicates, so `[a,b]+a` becomes `[a,b,a]`. `add` is fed from map iteration (`restorationBindings()`, `warmindBindings()`, `devilsBindings()` scenes and squads, `actorSources`, `guardianCombatEffects`). If two names map to the same key, the surviving `ID`/`Role` and the `InputEvents` order depend on iteration order. This is latent: 6 runs of the inventory command produced identical output and only one multi-event row exists.
- Suggested fix: Iterate sorted keys, and dedupe with `slices.Contains` before appending.
- Confidence: possible (latent)

### [LOW] [BUG] Inventory entry-level fields come from whichever alias is visited first
- Location: v2/internal/bap/offline_mission_inventory.go:175-238
- Detail: Groups are keyed by a hash of (Kind, Catalog, Source, Commands), but `Scope` (activity-type dependent), `WorldCatalog`, `Destination`, `Adapter` and `Code` are taken from the first `activityDefinitions` map entry. Today all multi-type groups are strike types 224e8c03/ac34f818/f502dd07, which all map to "strike", so output is stable. A policy shared by a story selection and a strike/quest selection would make `scope` nondeterministic.
- Suggested fix: Iterate selections in sorted order, or include these fields in the group key, or error when aliases disagree.
- Confidence: possible (latent)

### [LOW] [INCOMPLETE] Nexus population uses unnamed magic values
- Location: v2/internal/bap/nexus_population.go:17-18, 25-29, 48-60, 71
- Detail:
  - The dig-site scene uses literal `index = 40` (5*8), while the other two scenes use `nexusEngineeringScene`/`nexusRuinsScene` (nexus.go:17-18).
  - Sekrion's fixed actor `SquadIndex: 40, MemberNameHash: 0xa1c3e84c` is hard-coded with no provenance. Other missions resolve these from catalog rows (fist_of_crota_population.go:68 `actor.Member`, will_of_crota_population.go:134), while sunless_cell_population.go:120 and summoning_pits_population.go:72 hard-code them too.
  - In `nexus_servitors_2`, `count` is computed and then the `i==0` route is skipped by a later `continue`. The order is confusing but correct.
  - `nexusCommand(..., 2, ActorSensorState{})` repeats nexus.go:124.
- Suggested fix: Add `nexusDigSiteScene = 5*8`. Derive the fixed-actor index/hash via `missionSquadMembers` or the catalog as fist_of_crota does, or cite the source. Move the `continue` before the count computation.
- Confidence: confirmed

### [LOW] [ARTIFACT] Run-specific probe code left in the audits
- Location:
  - offline_dispatch_audit_test.go:75-78, 359 (hard-coded Guardian "first-drop" keys `{0x9243dffb,2,5}`, `{0x9243dffb,1,14}`, `{0x9243dffb,37,33}` and their schemas)
  - offline_auxiliary_handoff_test.go:607 (frames 19190-19400 of run 20260730-222358), 1115 (`event.frame == 14269`)
  - offline_city_result_event_test.go:32, offline_city_phase_event_test.go:99/104 (`input > 3546`, phase heuristics tied to one capture)
- Detail: These are one-off debugging hooks from specific sessions.
- Suggested fix: Remove them, or move them behind explicit env-configured key lists.
- Confidence: confirmed

### [LOW] [BYTESTREAM] Unnamed selected-account kinds in tests (and production)
- Location:
  - offline_dispatch_audit_test.go:45-51 (`case 4/1/2/5`)
  - offline_destination_admission_audit_test.go:141 (`0x04`)
  - offline_guardian_ordered_startup_test.go:113, offline_guardian_encounter_test.go:148/242, offline_city_phase_event_test.go:219, offline_city_startup_audit_test.go:283, offline_membership_causal_test.go:140/301, offline_auxiliary_handoff_test.go:273/295 (`2` = world globals, `4` = join result)
  - offline_city_phase_event_test.go:127, offline_city_unload_test.go:135/185/253, offline_auxiliary_handoff_test.go:98/370 (`0x19/0x20/0x1a/0x17`)
  - offline_bootstrap_audit_test.go:103/424/428 (`0x0068`, `0x0c`), 101 (`Unknown10: 0x98895613, Unknown14: 0x9f5b1e4d`)
  - offline_auxiliary_handoff_test.go:913 (`request.Kind != 6` despite `SAKind06` existing)
- Detail: packets.go:89-108 has no `SelectedAccountKind` names for 0x02, 0x04, 0x17, 0x19, 0x1a or 0x20. Production also uses the raw values (checkpoint_release.go:27-43, bubble.go:541-545, city_arrival.go:196, server.go:1271-1348 for 0x0068).
- Suggested fix: Add named constants and use them everywhere.
- Confidence: confirmed

### [LOW] [TEST] Fragile assumptions in the audits
- Location:
  - offline_membership_causal_test.go:260 uses `preceding.Slots[0].Authority`, assuming the local group is 0. Other audits use `localMembershipGroup()`.
  - offline_admission_audit_test.go:135/140 and offline_destination_admission_audit_test.go:204-205 index admission rows as `rows[1]`, `published[2]`, `generated[3]`, which panic if row composition changes.
  - `_, _ = main.resourceActivity.selectActivity(...)` ignores errors at offline_story_lifecycle_audit_test.go:50, offline_activity_completion_audit_test.go:57, offline_mission_scene_audit_test.go:51/102, offline_auxiliary_publication_test.go:115, offline_passenger_causal_test.go:58, offline_auxiliary_handoff_test.go:169.
  - offline_startup_feedback_test.go:717-719: `startupAuditFrames` hard-codes connection 2.
  - offline_guardian_encounter_test.go:342-345: `guardianEncounterRequests` is a trivial wrapper.
  - offline_story_lifecycle_audit_test.go:142: `time.Sleep(31 * time.Second)` hard-codes the production results timer instead of referencing its constant.
- Confidence: confirmed

## Tests
- Low-value or implementation-coupled tests:
  - Surveys that only log are not tests (see HIGH above). Convert them to a tool or delete them: offline_global_current_audit, offline_activity_event_survey, offline_city_completion_edge, TestOfflineStartupReadinessLoadSurvey, TestOfflineGuardianCinematicSampleSurvey/OutroClockSurvey, TestOfflineAuxiliaryPlayerHistory/RegistrationHistory/AmbientObservationIdentity/AmbientSequenceHistory/ClientIdentityPublicationHistory, TestOfflineGlobalPublicationHistory, TestOfflineWithdrawalInputInventory, TestOfflineCityPublicationInventory, TestOfflineStartupControllerChronology.
  - Dump-only "tests" that write JSONL for external Python reports: TestOfflineMissionSceneAudit and EffectsAudit, TestOfflineAdmissionCaptureAudit, TestOfflineDestinationAdmissionCorpus, the dispatch/bootstrap/director audits, TestOfflineActorCommandRefreshAudit, TestOfflineDarkWithinLifecycleAudit. Move them to `v2/cmd/` (the lifecycle audit does have meaningful idempotence asserts at 161-170 worth keeping).
  - nexus_test.go:45-70 is mostly a "resolves without error" smoke test. The exact `len(commands) != 2` check at 65 is a change detector because it includes the approach commands. Keep it, but assert behaviour (one enabled fixed actor, zero dynamic demand for `sq_boss`) by key rather than by position.
  - objective_timer_presentation_test.go:14-113 compares against a self-generated golden (see MED). Rewrite the golden part; keep the bit-isolation part.
- Valuable tests to keep:
  - object_capture_sense_test.go (each qualification guard)
  - object_device_commands_test.go (revision monotonicity, copy-on-write, wrap refusal, no allocation/resurrection)
  - object_generation_restart_test.go (generation lifecycle and wrap)
  - object_interaction_sense_test.go (hardware fixture `testdata/interaction-object-sense.bin`, omission vs explicit-false, generation guard)
  - object_parent_projection_test.go (full 64-bit key JSON projection, duplicate/foreign slot rejection)
  - objective_player_mask_test.go (GROUP vs F12 namespace, every fail-closed case, Warsat presentation clearing)
  - TestObjectiveTimerPresentationRetainsLegacyJSON (persisted-state compatibility)
  - TestObjectiveTimerPresentationSparseUpdatePreservesPausedSample
  - nightfall_strike_completion_test.go (eligibility range; committed-entitlement retry plus post-delivery reputation monotonicity against a real DB)
  - offline_mission_inventory_test.go (registry coverage, variant/service distinctions, determinism and copy isolation)
  - offline_exploration_producer_triage_test.go, which is untagged despite its name (scene-before-terminal ordering, cold boss producers). Consider renaming it; "offline_…triage" reads like a probe.
  - Tagged, but worth promoting: offline_player_monitor_test.go, offline_activity_incident_test.go, TestOfflineLifetimeFullResetSurvey and CinematicFullResetSurvey (hardware decode → encode bit-exact, if pointed at tracked captures), TestOfflineMembershipCausalTransitions, TestOfflineAmbientDepartureAfterMembership.
- Missing behaviour coverage:
  - The `Immediate` path of `withDeviceChannelTargets` (object_device_commands.go:48-59) is untested. Missing cases: setting `ImmediateRevision`, and a repeated identical target with changed immediacy, which must bump the revision.
  - nexusPopulation `nexus_servitors_2` must not re-demand the first Servitor (nexus_population.go:53-55).
  - nexusRetireRuinsSupport is applied on both `nexus_guards` and `nexus_finished`.
  - offlineLegacyInventory error path when a known binding is absent from the catalog (legacy.go:208-212).
  - `localObjectivePlayerMask` with a malformed identity in another reserved slot. The loop at objective_player_mask.go:35-37 ignores parse errors, so such a slot neither matches nor fails closed.
  - There are no untagged hardware round-trip tests for PlayerObjectiveState, SequenceSensorState or Passenger records, because no production decoders exist.

## Files reviewed
- v2/internal/bap/nexus_population.go: 1 LOW finding (magic dig-site index, fixed actor, control flow)
- v2/internal/bap/nexus_test.go: smoke-ish, one positional change detector
- v2/internal/bap/nightfall_strike_completion_test.go: valuable
- v2/internal/bap/object_capture_sense.go: clean
- v2/internal/bap/object_capture_sense_test.go: valuable
- v2/internal/bap/object_device_commands.go: clean (Immediate path untested)
- v2/internal/bap/object_device_commands_test.go: valuable
- v2/internal/bap/object_generation_restart_test.go: valuable
- v2/internal/bap/object_interaction_sense_test.go: valuable (hardware fixture)
- v2/internal/bap/object_parent_projection_test.go: valuable
- v2/internal/bap/object_sense_state.go: clean
- v2/internal/bap/objective_player_mask.go: clean (minor: parse errors in other slots ignored)
- v2/internal/bap/objective_player_mask_test.go: valuable
- v2/internal/bap/objective_timer_presentation_test.go: 1 MED (self-generated golden labelled independent)
- v2/internal/bap/offline_activity_completion_audit_test.go: tagged; asserts the 161-bit tuple; duplicated scaffolding
- v2/internal/bap/offline_activity_entry_test.go: BUG-MED dead store
- v2/internal/bap/offline_activity_event_survey_test.go: log-only survey
- v2/internal/bap/offline_activity_incident_test.go: valuable but hidden behind the tag (HIGH)
- v2/internal/bap/offline_admission_audit_test.go: dump-only; Fatal on missing env; index-fragile
- v2/internal/bap/offline_auxiliary_handoff_test.go: mostly log-only; 3× sequence decoder; run-specific probes; duplicated scanners
- v2/internal/bap/offline_auxiliary_publication_test.go: tagged exact window; duplicated scanner
- v2/internal/bap/offline_bootstrap_audit_test.go: dump-only; Fatal on missing env; magic tokens and constants
- v2/internal/bap/offline_city_completion_edge_test.go: log-only
- v2/internal/bap/offline_city_entry_event_test.go: BUG-MED dead store
- v2/internal/bap/offline_city_phase_event_test.go: fitted dispatch clocks; large restore helper duplicated
- v2/internal/bap/offline_city_result_event_test.go: asserts the complete window; duplicated row collection
- v2/internal/bap/offline_city_startup_audit_test.go: fitted dispatch clocks; one log-only survey
- v2/internal/bap/offline_city_unload_test.go: fitted dispatch clocks; log-only withdrawal inventory
- v2/internal/bap/offline_destination_admission_audit_test.go: dump-only; Fatal on missing env; magic 0x04
- v2/internal/bap/offline_dispatch_audit_test.go: dump-only; duplicate test wrappers; first-drop probe keys
- v2/internal/bap/offline_exploration_producer_triage_test.go: valuable (untagged)
- v2/internal/bap/offline_gameplay_clock_lifecycle_test.go: two log surveys plus one clock oracle with declared floors
- v2/internal/bap/offline_global_current_audit_test.go: log-only
- v2/internal/bap/offline_guardian_encounter_test.go: fitted dispatch; restore logic duplicates ordered_startup
- v2/internal/bap/offline_guardian_intro_chronology_test.go: fitted dispatch; asserts exact
- v2/internal/bap/offline_guardian_ordered_startup_test.go: fitted dispatch; duplicated restore; log-only survey
- v2/internal/bap/offline_guardian_startup_audit_test.go: asserts the movie stage exactly; duplicated row collection
- v2/internal/bap/offline_lifetime_reset_test.go: two near-identical surveys (valuable round-trip, duplicated)
- v2/internal/bap/offline_membership_causal_test.go: valuable exact oracle; `Slots[0]` assumption; log-only history
- v2/internal/bap/offline_mission_inventory.go: 1 LOW latent (first-alias fields); otherwise clean and deterministic
- v2/internal/bap/offline_mission_inventory_legacy.go: 2 MED (Guardian map copy, Warmind synthetic probe), 1 LOW (Compact/map order); incident-tag duplication
- v2/internal/bap/offline_mission_inventory_test.go: valuable
- v2/internal/bap/offline_mission_scene_audit_test.go: dump-only
- v2/internal/bap/offline_passenger_causal_test.go: env-gated; hand passenger decoder; duplicated scanner
- v2/internal/bap/offline_player_monitor_test.go: valuable but hidden behind the tag (HIGH)
- v2/internal/bap/offline_resident_scene_audit_test.go: `.d1` path dependency (MED); log-only
- v2/internal/bap/offline_startup_feedback_test.go: shared helpers; hand object decode; duplicated row collection
- v2/internal/bap/offline_startup_objective_test.go: the only PlayerObjectiveState decoder (should be production); log-only chronology
- v2/internal/bap/offline_story_lifecycle_audit_test.go: dump plus idempotence asserts; hard-coded 31 s timer

---
<!-- files: v2/internal/bap/offline_story_results_causal_test.go .. v2/internal/bap/public_world_routing.go -->
# Chunk 12 findings

## Summary
Most of the code is careful about ownership and lifetimes, and most tests check behavior. The worst problems are a likely self-deadlock in `sendPublicPeerResources` (it defers lock releases inside a loop), and an identity-lookup fallback that answers a batched request with a single key. Global sensor definitions are also merged in map-iteration order, so wire record order varies between runs on the checkpoint/`buildPackageSceneInitial` paths. There is a lot of leftover or dead machinery: Warsat ring-occupancy tracking no longer affects any outcome, destination "projection modes" with capture dates in their names now only feed a metrics label, and `packets.go` and `player_object_tokens.go` contain codecs used only by tests. Two opaque encodings remain: the generated-status magic byte 0x18 with callers pre-shifting the sequence by 4, and a large amount of copy-pasted per-mission scaffolding (48 aliases of 0x4786c0e0, about 35 `route-%d` loops).

## Findings

### [BUG-MED] [BUG] `sendPublicPeerResources` defers lock releases inside a loop, then `continue`s with the locks still held, so it can self-deadlock
- Location: v2/internal/bap/public_peers.go:140-194
- Detail: The code loops over `sessionsForRole("main")`. For a peer `!= s` with `typ == ResourceParentCompactActivity` it calls `peer.fireteamEvents.Lock(); defer ...Unlock(); s.publicPeerSendMu.Lock(); defer ...Unlock()`. If that peer has no cached page (`len(payload) == 0`), it does `continue` (line 192-194) while both locks stay held until the function returns. If a second main session has the same account key (`peerKey == key`), the next iteration calls `s.publicPeerSendMu.Lock()` again. `sync.Mutex` is not reentrant, so the goroutine deadlocks and also keeps the first peer's `fireteamEvents` locked forever.
- Evidence: `Registry.mainSessions[key]` is explicitly a map holding several main sessions per binding key (server.go:312-320), so two main sessions for one account (for example a reconnect overlapping the old session) is a supported state. Map iteration order decides which session comes first.
- Suggested fix: Move the per-peer body into a helper so the defers run per iteration. At minimum, unlock explicitly before `continue`. Also avoid holding `peer.fireteamEvents` across `enqueueBatchAndWait`, which is a network wait.
- Confidence: likely (needs overlapping same-account main sessions)

### [BUG-MED] [BUG] Identity-lookup fallback answers an n-entry batch with exactly one key (the caller's own), and rejects n=5 and n=6
- Location: v2/internal/bap/packets.go:615-622 (`IsKnownIdentityLookupRequestLen`); consumer v2/internal/bap/server.go:1105-1117; twin parser v2/internal/bap/public_peers.go:21-23
- Detail: The request layout is `4 + 36*n` with n between 1 and 7 (public_peers.go:22). The fallback path (no shared tower) whitelists lengths 40/76/112/148/256, which are n = 1, 2, 3, 4, 7. So 184 and 220 (n = 5 and 6) make the handler return an error and fail the session. For n > 1 it replies `NewIdentityLookupStatus(payload, parentKey)` with one key, and that key is the caller's own account for every queried name. The shared-tower path correctly returns n keys. The comment at public_peers.go:10-12 says that answering a friend lookup with self breaks remote character loading.
- Suggested fix: Parse the count once (one shared parser), validate `len == 4+36*n`, and reply with n keys. Use the local key only for entries that resolve to self and 0 otherwise. Delete the length whitelist.
- Confidence: likely (the length/count mismatch is confirmed; client impact is inferred)

### [BUG-MED] [BUG] Global sensor definitions are appended in map-iteration order, so record order in initialization streams is nondeterministic
- Location: v2/internal/bap/package_scene_catalog.go:83-87 (`sceneWithGlobalDefinitions`), 388-413 (`buildPackageSceneInitial`)
- Detail: `for key, definition := range globals { scene.Sensors = append(...) }` appends in random order. `buildPackageSceneInitial` emits records in `scene.Sensors` order through `marshalOrderedSensorRecords`, which does not sort. Affected callers: crotas_end_checkpoint.go:84→54, devils_lair_checkpoint_roster.go:60, blighted_chalice.go:64, fallen_saber.go:164, will_of_crota.go:68, undying_mind.go:106, and checkpoint scenes that copy `scene.Sensors`. The comment at sensor_initialization_records.go:138-139 says "Snapshots use ... sorted keys", but this path does not sort. (`destinationSensorSnapshot` is safe because it builds a map and sorts.)
- Evidence: Two runs of the same checkpoint can produce byte-different S05 bodies. That breaks literal-retry or golden comparisons and trace diffing, and could matter if native order is ever significant.
- Suggested fix: In `sceneWithGlobalDefinitions`, sort the global keys before appending (as `marshalSensorRecords` does), or iterate `globals` in a stable order.
- Confidence: confirmed (nondeterminism); client impact unknown

### [BUG-MED] [BUG] `patrolOfferCommands` dereferences the primary core without a nil check
- Location: v2/internal/bap/patrol_missions.go:116-134 (called from 172, 281)
- Detail: `core := primary.selectedCore` is followed by `core.VisitedSensors[...]` and panics if the primary socket's core was retired. `clearSelectedAccountCoreIfOwned` sets `selectedCore = nil` (selected_account_telemetry.go:85) without clearing `a.sockets[0]`. `patrolMissionInput` only checks `a.sockets[0] != nil`, so a world-stream incident (accept, abandon, or reset after completion) arriving in that window panics. The sibling helpers in the same file check `core != nil` (`offeredPatrolInteraction` at 354 and `patrolScanInteraction` in patrol_scan.go:95).
- Suggested fix: Return no terminal commands, or an error, when `core == nil`, matching the siblings.
- Confidence: possible

### [HIGH] [INCOMPLETE] Warsat ring-occupancy (monitor) tracking no longer affects any outcome
- Location: v2/internal/bap/public_events.go:144-160, 475-532, 699-741 (`monitorObservation`, `applyMonitorPresence`, `queueMonitorObservations`, `applyQueuedMonitor`, `ringPresent/occupied/ringPlayers/lastMonitorSequence/monitorOwner/queuedMonitor`)
- Detail: Progress and completion now come only from native capture feedback (`applyCaptureObservation`). `occupied` is read in exactly one place: `Participated = Participated || occupied` (line 506). But `Participated` is already set to true unconditionally when defense starts (line 732), and defense is the only phase in which `occupied` can be true. `ringPlayers` is never read. The queued/frozen-retry monitor plumbing, and roughly 10 tests built around it (public_events_progress_test.go:155-367, public_events_test.go:109-284), therefore protect state that cannot change rewards, phase, or wire output. Several assertions in those tests read `ProgressMillis != 0` with messages left over from an earlier design where occupancy earned progress, for example progress_test.go:363-366 "fresh occupancy failed to resume ordinary elapsed progress", which actually asserts that no progress was made.
- Suggested fix: Decide whether ring occupancy should gate anything, for example participation or reward eligibility instead of Ghost interaction. If not, delete the monitor-consumption pipeline and its tests, and keep publishing `PlayerMonitorState` authority if the client needs it.
- Confidence: confirmed (`rg` shows no other readers)

### [HIGH] [ARTIFACT] Destination "projection modes" are a leftover of capture bisection, with capture dates in their names; their only production consumer is a metrics label
- Location: v2/internal/bap/projector.go:25-130
- Detail: The modes are `moon_p0`, `moon_p0_p2`, `moon_p0_p2_p4`, `moon_pre2a`, `moon_full_companions`, `venus_20260728_mission`, `reef_20260731_inventory`, and so on. The comment at :98-99 says inventory no longer depends on them, and the error at :129 says "capture inventory bisections were retired". `CharacterDestinationProjectionMode` is only called by `Session.destinationProjectionMode` (server.go:1564), whose only caller is `noteMetricsAdmission` (metrics.go:16-29). That function reduces the mode back to a destination with `strings.HasPrefix(mode, "moon_")` and similar checks. debugapi (server.go:1983-2097) still writes and validates the `destination_projection_mode` progression key. 7 of 10 mode constants have no non-test reference.
- Suggested fix: Compute the metrics destination from `normalizeProjectedDestination(last_destination/orbit_background)`. Delete the mode constants, `NormalizeDestinationProjectionMode`, `SupportedDestinationProjectionModes`, and the debugapi plumbing, or migrate the stored key.
- Confidence: confirmed

### [HIGH] [DUPLICATION] Per-mission scaffolding is copy-pasted across about 35 mission files
- Location: v2/internal/bap/promethean_code.go:11 (`prometheanCodeCommon uint32 = 0x4786c0e0`), :51-76 (`route-%d` scene loop), :101-123 (controller cold-reset switch), :182-191 (F32 objective reset loop); twins: enemy_of_my_enemy.go:126-148 and :208-218 (same switch and objective loop, nearly character-for-character), last_rites.go:168; `route-%d` loops in 35 files (summoning_pits.go:71, a_kell_rising.go:80, silent_fang.go:69, ...); 48 `xxxCommon uint32 = 0x4786c0e0` aliases (`rg 'Common\s+uint32 = 0x4786c0e0'`). The same literal also appears directly in patrol_scan.go:38,52 and in about 190 places total.
- Detail: Every story mission redefines the shared activity registry, builds the same per-map route scenes, resets controllers by family with the same switch, and resets all F32 objectives with the same loop. Comparisons like `controller.Key != fmt.Sprintf("%08x", X)` (promethean_code.go:102,183) format a string per sensor per call.
- Suggested fix: Add one `activityCommonRegistry` constant (and one for the `eaaf16e2` public player registry), plus shared helpers on `authoredStrikeSpec`: `routeScenes(n, named map[int32]string)`, `coldControllerCommands(scene, registries...)`, and `objectiveResetCommands(scene, registry, activeName)`. Compare `uint32` keys, not formatted strings.
- Confidence: confirmed

### [MED] [BYTESTREAM] `GeneratedStatus` hides a bit-packed layout behind magic byte 0x18 and pre-shifted sequences
- Location: v2/internal/bap/packets.go:542-587; callers settings.go:150 (`seq<<4`), character_change.go:78 (`last<<4`), server.go:2021-2029 (`defaultGeneratedSequenceStart = 0x370`, step `0x10`), server.go:1336 → `NewCreateCharacterStatus` (`sequence >> 4`)
- Detail: `CreateCharacterResponse` documents the real layout: status16, token16, result+1 (4 bits), sequence biased by 0x80000000 (32 bits). `GeneratedStatus` writes the same bits as opaque bytes. `SequenceTag 0x18` is result nibble 1 plus the top nibble 8 of the bias, and `ServerSequence` must be passed as `seq<<4`. As a result there are three conventions: pre-shifted counters (0x370 = sequence 55, which looks copied from a capture), explicit `<<4` at call sites, and `>>4` to undo it. Any sequence of 2^28 or more would be silently corrupted.
- Suggested fix: Make `GeneratedStatus` a typed bit-writer struct `{Status, Token, Result int8, Sequence int32}` that shares the `CreateCharacterResponse` header encoder. Keep counters in natural units and document where the start value 55 comes from, or derive it.
- Confidence: confirmed

### [MED] [INCOMPLETE] Dead or test-only exported codecs in `packets.go`
- Location: v2/internal/bap/packets.go
- Detail: No references at all: `SelectedAccountUint32Body`, `SelectedAccountByteBody`, `SelectedAccountUint64Body`, `SelectedAccountUint32PairBody` with their parsers and marshals (270-419), `SelectedAccountClientAuthoritativeDataUpdateBody` (294, 442-463), `SelectedAccountClientIdentityUpdateBody` (300, 465-486), `SelectedAccountSensorSenseUpdateBody`, `ParseSelectedAccountSensorSenseUpdateRequest`, `BodyLen` (308, 488-523), `ApplicationWrapper` (712-731), `SelectedAccountSetup03BodyLen` (54), `ActivityStateModeRelay` (709). Test-only: `ApplicationChallenge*` (126-227; 0x1c/0x1d are never handled), `SelectedAccountStatus05Body` (313, 525-540), `NewRetailPrefaceRequest` (134), `DirectorActivityStatusSubtype` (943), `ActivityStateModeDirect`. `ClientIdentityUpdateBody` names fields (`SelectedKey`, `AccountMaterial`) that nothing has validated.
- Suggested fix: Delete them, or wire the real handlers (for example, kind 0x16 identity updates) and test against captures.
- Confidence: confirmed (`rg -w` across the repo, excluding captures/)

### [MED] [WORKAROUND] Patrol completion display, scan completion, and public-event deadlines advance only when client traffic arrives
- Location: v2/internal/bap/patrol_missions.go:217-273 (`flushPatrolMission`: `patrolCompletionDisplay` 4s and reward/reset), patrol_scan.go:60-77 (`advanceScan`, 10s), public_events.go:744-764 (`advance`)
- Detail: These timed transitions run only from `patrolMissionInput` or `publicEventInput`, which are called per incoming request (story_generation.go:158,177,205). There is no timer. Their latency is whatever the next heartbeat or C06 happens to be, and if traffic pauses the objective stays "completed" or "scanning" indefinitely. The constants themselves are acknowledged reconstructions (`patrolCombatKills = 10`, `patrolScanDuration`, `publicEventFirstDelay` / `publicEventCadence`, and `missionAt` "stable distribution" instead of the retail offer lottery).
- Root-cause question: Does retail push these transitions server-side on a timer, or are they client-driven? A hardware capture of a patrol scan or completion with idle input would settle it (look for an S05 without a preceding C-frame).
- Suggested fix: Schedule a deadline callback, as `scheduleMissionResults` already does for story missions, rather than polling on input.
- Confidence: confirmed (mechanism); impact likely small while heartbeats flow

### [MED] [INCOMPLETE] [DUPLICATION] `replacePlayerObjectTokens` is used only by tests and re-implements the existing typed player codec
- Location: v2/internal/bap/player_object_tokens.go:10-63; twin v2/internal/bap/player_sensor_state.go:102-175 (`readPlayerSensorState`, `parsePlayerSensorRecord`, `marshal`)
- Detail: It has no non-test caller; production sets tokens through `storySensorCommand.PlayerTokens`. It finds the token span with generic `scanSelectedSchema` and splices bits, and it rejects records with sensed observations. The typed `PlayerSensorRecord` parse/marshal already handles authority plus sense. Its three tests (player_object_tokens_test.go) exercise only this dead path.
- Suggested fix: Delete it, or implement it as `parsePlayerSensorRecord → set ObjectTokens → marshal`, and move the capture round-trip tests to the typed codec.
- Confidence: confirmed

### [MED] [DUPLICATION] [ARTIFACT] Duplicate fixture copies in three locations
- Location: v2/internal/bap/public_events_test.go:72 and public_events_progress_test.go:22,103 read `../../testdata/research/...` (that is, `v2/testdata/research/`); player_sensor_filter_test.go:14 reads `../../../testdata/research/...` (repo root); public_events.go:20 cites `captures/ps3/analysis/20261015-warsat-progress/`.
- Detail: `captures/ps3/analysis/20261015-warsat-progress/native-contract.json` and `v2/testdata/research/ps3/analysis/20261015-warsat-progress/native-contract.json` are byte-identical (same sha1, 12b02ba2...). There are two parallel `testdata/research` roots (repo root and `v2/`), plus `v2/internal/bap/testdata`. Fixtures under `testdata/research/rpcs3/...` are emulator-run captures, not hardware.
- Suggested fix: Pick one fixture root, reference it through `resolveRepoRelativePath`, and delete the copies.
- Confidence: confirmed

### [LOW] [BYTESTREAM] [DUPLICATION] Content tokens are hard-coded in Go and repeated in several files
- Location: v2/internal/bap/public_world_entry.go:9-65 (switch on `registry:name` returning 0xeaa339a4, 0x31cad01c, 0xc9a2ca78, 0x9742d95d, 0x83afccf8, 0x75dc8d45); the same literals appear in story_effect_commands.go:224,1967,2153-2160,2212,2253 and warmind_amplifier_projection.go:13-14
- Detail: These are authored placement and filter bindings. Patrol bindings of the same kind already live in `content/patrol_missions.json`.
- Suggested fix: Move them into the public-world content catalog, and share named constants until then.
- Confidence: confirmed

### [LOW] [DUPLICATION] Peer record and join descriptor lengths are re-declared instead of exported from worldwire
- Location: v2/internal/bap/protocol_values.go:3 (`selectedAccountPeerRecordLen = 60`), peer_publication.go:340 (`len(candidate) == 78`); twin internal/worldwire/peer_record.go:31-34 (hard-coded 78 and 60)
- Suggested fix: Export `worldwire.PeerRecordLen` and `JoinDescriptorLen`. Delete the 3-line protocol_values.go.
- Confidence: confirmed

### [LOW] [DUPLICATION] Hex sensor-key parsing is repeated in four places
- Location: patrol_catalog.go:17-28 (`patrolSensor.sensor`, which panics), patrol_missions.go:30-36 (`patrolTerminal.sensor`, which panics), public_events.go:40-43 (`publicEventController.key`, which ignores the parse error), package_scene_catalog.go:289-303 (`SensorInitialDefinition.sensorKey`, which validates)
- Detail: The patrol catalog init comments that it is "validated at startup", but it validates only `Objective` and the scan sensors. `destination.Meta` and `Terminals[].Key/Token` are never validated (patrol_catalog.go:75-90), and `offeredPatrolTerminal` silently ignores a bad token (`token, _ := ...`, patrol_missions.go:303).
- Suggested fix: Have every catalog type decode to `StorySensorKey` once at load through a shared validated parser.
- Confidence: confirmed

### [LOW] [DUPLICATION] The participation roster decoder in `bap` mirrors the encoder in `bapwire`
- Location: v2/internal/bap/participation_state.go:41-77; twin internal/bapwire/resource_lifecycle.go:238-262
- Detail: The field order and biases (0x8000, 0x80000000, 0x80, name ^0x8000) are duplicated by hand in two packages.
- Suggested fix: Add a `ParticipationRoster.ReadFrom` next to `WriteTo` in bapwire.
- Confidence: confirmed

### [LOW] [DUPLICATION] `towerPackageScene` re-implements the global-definition merge
- Location: v2/internal/bap/package_scene_catalog.go:349-382; twins :71-111 (`sceneWithGlobalDefinitions` / `globalSensorDefinitions`)
- Detail: It does the same merge in deterministic slice order, but ignores `sensorKey` errors (`k, _ :=`) and does not detect conflicting globals.
- Suggested fix: Reuse `globalSensorDefinitions` together with the stable-order fix above.
- Confidence: confirmed

### [LOW] [INCOMPLETE] Test-only helpers in production files
- Location: package_scene_catalog.go:323 (`readInitialSensorRecords`, 0 production callers), peer_publication.go:238 (`worldMissionClientPeerRecordSnapshot(account ...string)`, test-only, with an odd variadic that requires exactly 1 argument), packets.go:943 (`DirectorActivityStatusSubtype`), projector.go:19 (`itemRowBodyLen`, unused), projector.go:20-22 (item-kind bit offsets used only by tests)
- Suggested fix: Move these into `_test.go` files.
- Confidence: confirmed

### [LOW] [BYTESTREAM] Public resource merge uses raw schema handles
- Location: v2/internal/bap/public_peers.go:105-117 (0x80801810, 0x80801921, 0x808018b7), :78 (`p.Flags&1` as the full-snapshot flag)
- Suggested fix: Name the schema and flag constants, or use a token→schema table shared with the resource codec.
- Confidence: confirmed

### [LOW] [ARTIFACT] Player sensor defaults are unexplained magic values
- Location: v2/internal/bap/player_sensor_state.go:51-57 (`Unknown6E: 0xbc00`, `Unknown70` is -1 or 0 depending on the character), :178-179 (`Ready()` / `Started()` alias `Unknown08` / `Unknown09` instead of renaming the fields)
- Suggested fix: Cite the capture that supplies 0xbc00, and rename the fields now that their meaning is used in about 15 call sites.
- Confidence: confirmed

### [LOW] [BUG] Warsat AI policy revision wraps through 0
- Location: v2/internal/bap/public_events.go:932-934 (`uint8(event.Occurrence % 127)`)
- Detail: When `Occurrence` is a multiple of 127 the revision is 0, which equals the zero-initial revision. Repeated revisions also become possible after a wrap. Whether native code treats revision 0 as "no change" is unverified.
- Confidence: possible

### [LOW] [BUG] Possible AB-BA lock order between two auxiliary sessions
- Location: v2/internal/bap/public_world_membership.go:52-71 (the caller holds `s.mu`, then this locks `main.mu` and `owner.mu`)
- Detail: Two auxiliary sessions validating references whose owner token points at each other would lock in opposite order. This needs cross-referenced owner tokens for the same character, so it is rare.
- Confidence: possible

### [LOW] [BUG] `handleLocalIdentityLookup` dereferences `peer.server.Store` without a nil check
- Location: v2/internal/bap/public_peers.go:38 (contrast :145, which does check)
- Confidence: possible

### [LOW] [DUPLICATION] Owner ID parsing repeated
- Location: patrol_missions.go:237, public_events.go:212,233,404, public_events_dispatch_test.go:92, public_events_capture_test.go:318 (`strings.SplitN(a.owner, "/", 2)`); `persistPublicEvents` indexes `owner[1]` without checking the length (safe only because `loadPublicEvents` runs first)
- Suggested fix: Add an `a.ownerIDs() (account, character string, ok bool)` helper.
- Confidence: confirmed

## Tests
- Low-value / implementation-coupled tests
  - projector_test.go:156-232, 625-657, 659-850: `TestLoadVenusMissionInventoryFixture`, `TestLoadReef*`, `TestLoadBootstrapResourceFixture`, `TestLoadGeneratedResourceSideEffectFixtures`, `TestLoadMoonUnlockedCompanionResourceFixtures`, `TestLoadMarsExclusionZoneInventoryFixture`, `TestLoadVenusMissionCompanionResourceFixtures`, `TestLoadCosmodromePatrolCompanionResourceFixtures`. These re-assert the test-only fixture table (frame order, context, length, child count) against literal copies of the same values. They are change detectors for a test helper. Rewrite as one table-driven fixture-integrity check (hash per fixture) or delete. Also note that "CosmodromePatrol" fixtures come from `marsExclusionFixtureSource`, which is confusing.
  - projector_test.go:396-426 `TestProjectCharacterInventoryUsesMoonFixtureForLastDestination`: the name claims destination-dependent projection, but it only asserts fixture metadata and generic stored-inventory consistency, and per projector.go:98 destination no longer affects inventory. Rename or delete.
  - projector_test.go:207-219, 908-920 (`countItemReference`, `hasItemReferenceKind`): these slide a 64-bit key over every bit offset and assume a fixed kind offset 17 bits before it, which is a heuristic and can give false positives. Prefer the typed selected-reference decoder.
  - packets_test.go:71-86 `TestRewriteDirectorActivityStatusToken` tests a helper defined in director_capture_test.go:220, not production code. Delete or move it next to the helper.
  - packets_test.go:88-119 tests `ApplicationChallenge*`, which production never uses (see the dead-codec finding).
  - player_object_tokens_test.go (all 3 tests) exercise the test-only `replacePlayerObjectTokens`.
  - public_events_progress_test.go:155-367 and public_events_test.go:109-284 test the occupancy pipeline that no longer affects outcomes. Stale messages, for example progress_test.go:363-366.
  - offline_story_results_causal_test.go (build tag `offlineaudit`, not run in CI): about 15 `t.Logf` diagnostics. Lines 282-284 repeat the equality check already enforced at 240-244, and lines 245-286 are mostly logging. It also hand-installs `MissionAuthority` and `gameplayCompletedAt`. Trim it to its assertions.
  - promethean_code_test.go:44-48 asserts that definition constants (274, "mission_turing", 32, the selection hash) equal themselves. The checksum and initial-variable comparisons against the fixture spans are the valuable part. Keep those and drop the self-equal ones.
  - public_population_lifetime_test.go:13-68: about 55 lines of inline capture hex. Move them to a testdata JSON fixture with provenance (the SHA256 values are already in the comments).
  - public_peers_test.go:109,114,154 ignore the `observePublicResources` error.
  - player_sensor_filter_test.go:11-36 compares against a "constructed vector" fixture. The fixture's own schema descriptors are never used to derive the expected bits, so independence from the encoder is unproven.
  - promethean_code_startup_test.go reuses helpers named after other missions (`enemyOfMyEnemyHasDemand`, `enemyOfMyEnemyQuotaBody`, `saberShoreSenseBody`). They should be renamed or moved to a shared test helper.
- Valuable tests (keep)
  - packets_test.go: `TestDirectorStatusCanonicalizesTokenVarint` (independent bytes), the preface and status-0x05 capture round-trips.
  - package_scene_bindings_test.go: catalog discovery and named-binding scoping and ambiguity.
  - peer_publication_test.go: world separation, admission cancellation, and descriptor acceptance.
  - patrol_missions_test.go and patrol_scan_test.go: hardware or RPCS3 incident fixtures driving ownership, serial, and target gating.
  - public_events_capture_test.go: native capture fraction codec, terminal ordering, and once-only reward.
  - public_events_test.go:286-304 checkpoint transient-state exclusion; 306-401 frozen-write retry.
  - public_mission_authority_test.go: whole-write and replacement survival.
  - public_world_peers_test.go and public_world_peer_lifetime_test.go: staging order.
  - public_world_ai_routing_test.go: policy-row versus selector routing.
  - promethean_code_test.go:119-185: source-contract binding.
- Missing behavior coverage
  - `sendPublicPeerResources` with two main sessions for the same account (the deadlock above).
  - Identity lookup fallback (non-shared-tower) with n > 1.
  - Determinism of `buildPackageSceneInitial` output for scenes with globals (run twice, compare bytes).
  - `GeneratedStatus` bytes against a captured MsgGeneratedResponse with a non-zero sequence.
  - Patrol completion and reset timing without further input; patrol reward retry when `pushRewardProgressions` fails.
  - `patrolOfferCommands` with a retired primary core.

## Files reviewed
- v2/internal/bap/offline_story_results_causal_test.go — offlineaudit only, noisy and redundant assertions
- v2/internal/bap/package_scene_bindings_test.go — clean, valuable
- v2/internal/bap/package_scene_catalog.go — 3 findings (map-order bug, towerPackageScene duplication, test-only helper)
- v2/internal/bap/packets.go — 3 findings (dead codecs, GeneratedStatus bytestream, identity-lookup lengths)
- v2/internal/bap/packets_test.go — 2 low-value tests
- v2/internal/bap/participation_state.go — 1 finding (decoder split from encoder)
- v2/internal/bap/passenger_sensor_state.go — clean
- v2/internal/bap/passenger_sensor_state_test.go — clean (behavioral, complex setup)
- v2/internal/bap/patrol_catalog.go — 1 finding (partial validation, duplicate parsing)
- v2/internal/bap/patrol_initialization.go — clean
- v2/internal/bap/patrol_missions.go — 3 findings (nil core, input-driven timers, owner split)
- v2/internal/bap/patrol_missions_test.go — clean, valuable
- v2/internal/bap/patrol_scan.go — 1 finding (input-driven completion; raw 0x4786c0e0)
- v2/internal/bap/patrol_scan_test.go — clean
- v2/internal/bap/peer_publication.go — 2 low findings (78 literal, test-only snapshot function)
- v2/internal/bap/peer_publication_test.go — clean, valuable
- v2/internal/bap/player_monitor_state.go — clean (its consumer is vestigial, see public_events)
- v2/internal/bap/player_monitor_state_test.go — clean
- v2/internal/bap/player_object_tokens.go — 1 finding (test-only duplicate codec)
- v2/internal/bap/player_object_tokens_test.go — tests dead code
- v2/internal/bap/player_objective_state.go — clean
- v2/internal/bap/player_sensor_filter_test.go — 1 low note (constructed vector)
- v2/internal/bap/player_sensor_state.go — 1 low finding (magic defaults, aliasing)
- v2/internal/bap/preface.go — clean
- v2/internal/bap/projector.go — 1 high finding (projection modes), unused constants
- v2/internal/bap/projector_test.go — many change-detector fixture tests
- v2/internal/bap/promethean_code.go — 1 high finding (scaffolding duplication)
- v2/internal/bap/promethean_code_population.go — clean (shares the duplication pattern)
- v2/internal/bap/promethean_code_startup_test.go — clean, borrows other missions' helpers
- v2/internal/bap/promethean_code_test.go — mostly valuable; some self-equal asserts
- v2/internal/bap/protocol_values.go — duplicate constant
- v2/internal/bap/public_events.go — 1 high finding (vestigial occupancy), plus revision wrap, input-driven timing, magic registry
- v2/internal/bap/public_events_capture_test.go — clean, valuable
- v2/internal/bap/public_events_dispatch_test.go — clean
- v2/internal/bap/public_events_progress_test.go — tests vestigial pipeline; stale messages
- v2/internal/bap/public_events_test.go — mixed (see Tests)
- v2/internal/bap/public_events_timer_test.go — clean
- v2/internal/bap/public_mission_authority.go — clean (ownership scan loop duplicated with public_world_routing.go:41-46)
- v2/internal/bap/public_mission_authority_test.go — clean, valuable
- v2/internal/bap/public_peers.go — 2 bugs (deadlock, nil Store), magic schemas
- v2/internal/bap/public_peers_test.go — valuable but huge; ignored errors
- v2/internal/bap/public_population_lifetime_test.go — inline hex fixtures
- v2/internal/bap/public_world_ai_routing_test.go — clean, valuable
- v2/internal/bap/public_world_entry.go — 1 low finding (hard-coded token tables)
- v2/internal/bap/public_world_membership.go — 1 low finding (lock order); misnamed Name/Tail member fields
- v2/internal/bap/public_world_membership_test.go — clean
- v2/internal/bap/public_world_peer_lifetime_test.go — clean
- v2/internal/bap/public_world_peers.go — clean
- v2/internal/bap/public_world_peers_test.go — clean, valuable
- v2/internal/bap/public_world_routing.go — clean (TOCTOU between source unlock and owner lock is benign)

---
<!-- files: v2/internal/bap/public_world_state.go .. v2/internal/bap/rising_tide_population.go -->
# Chunk 13 findings

## Summary
Public-world state, Queen's Ransom, Regicide, Rising Tide, the quest/loot/vendor flow, resource snapshots and Restoration. Mostly careful, well-commented code. No high-severity correctness bug was confirmed. The worst problems:
- Structural duplication. Every mission file (Queen's Ransom, Regicide, Rising Tide here) copies the same lifetime/objective/trigger/population machinery with different constants. Its tests repeat the same admission scaffolding and cold-constructor checks.
- Unsynchronized reads of session fields in the quest-combat and Restoration input paths.
- Restoration incident classification bit-pokes the payload even though a typed decoder exists. It also renames the sensor key on Ghost senses so they pass a replay-shaped matcher.
- Some dead or debug-only code lives in the protocol package: the quest objective delta codec, two quest progression constants, the Rahool marker, and a quest-kind table that duplicates the investment catalog and contains placeholders.
- Test side: several golden or tautological change-detector tests, 24 unused fixture names, and an orphaned comment that marks a deleted regression test.

## Findings

### [BUG-MED] [BUG] Session fields read without `s.mu` in quest-combat and Restoration input paths
- Location: v2/internal/bap/quest_combat.go:31-34; v2/internal/bap/restoration_mission.go:75, 81, 93, 102
- Detail: `questCombatServiceEvidence` reads `s.restorationSocket`, `s.activity` and `s.resourceServiceOwned` before it takes `s.mu` (line 58). Writers update these fields under `s.mu`: story_generation.go:461 and :499, story_world_departure.go:121, activity_service_lease.go:78/174, mission_peer_service_lease.go:83. In the ambient branch, the `s.activity != nil` precondition is never re-checked under the lock: line 64 only checks `s.activity != a` when `!ambient`. `restorationMissionInput` also branches on `s.restorationSocket` with no lock.
- Evidence: `ambientQuestKillInput` (quest_ambient_combat.go:23-33) takes `source.mu` to read the same fields consistently, releases it, then calls `questCombatServiceEvidence`, which reads them again without the lock.
- Suggested fix: snapshot `restorationSocket`, `activity` and `resourceServiceOwned` inside the existing `s.mu` critical section (lines 58-74). Then validate the ambient and non-ambient preconditions there.
- Confidence: likely. The race detector should flag this. The practical impact is a stale-role decision.

### [BUG-MED] [BUG] An unscripted personal kill that only retires a key is never published
- Location: v2/internal/bap/quest_combat.go:182 (twin: quest_combat.go:132)
- Detail: `publishCombatQuestDecision` publishes when `GrantedKeys`, `RetiredKeys`, `NativeValuesUpdated` or `LootUpdated` is set. `commitUnscriptedQuestKill` leaves out `RetiredKeys`: `if err != nil || len(changes.GrantedKeys) == 0 && !changes.NativeValuesUpdated && !changes.LootUpdated { return err }`. Both paths get their result from the same `applyQuestCombatFactTx` (db/quest_combat_facts.go:289).
- Failure scenario: a kill completes a terminal quest step that has no successor. The DB retires the step, but the client is not sent the tombstone until some later unrelated sync.
- Suggested fix: use one predicate, e.g. `changes.hasPublishableEffect()`, in both functions. Better, merge the two functions (see the duplication finding below).
- Confidence: possible. It depends on whether retire-only results occur for any combat-bound step.

### [HIGH] [DUPLICATION] Each mission copies the same lifetime/objective/trigger/population machinery
- Location: queens_ransom.go:20-31, 187-222; queens_ransom_population.go:33-55; regicide.go:30-49, 230-286; rising_tide.go:28-41, 203-225, 294-315; rising_tide_population.go:83-116
- Twins: 48 `func xxxLifetime(phase int32) ActivityLifetimeState` functions (`rg "^func \w+Lifetime\((phase|index) int32\)"`) and about 10 `xxxObjectiveCommands(id)` functions (buried_city.go:260, a_kell_rising.go:177, worlds_grave.go:186, exclusion_zone.go:240, shrine_oryx.go:187, gardens_spire.go:269, the_archive.go:202, …).
  - `queensRansomPopulation` is character-for-character the same as `silentFangPopulation` (silent_fang_population.go:44-66) and the head of `rulingHousePopulation` (ruling_house_population.go:46).
  - `risingTideInteractionCommands` is the twin of `buriedCityInteractionCommands` (buried_city.go:201).
  - 61 call sites hand-build the `{Registry: X, Name: "lifetime", Family: 16}` command.
- Detail: each mission re-encodes the same patterns:
  - a phase table mapped to MapBubble;
  - an objective table where exactly one objective is set to Phase=3 with a waypoint;
  - a trigger table where the triggers named in a set are enabled;
  - an encounter table where each group is emitted with a "cleared" retire flag.
  
  Only the data differs.
- Suggested fix: a declarative `storyMissionTables` struct (phases with map ranges, objectives, triggers, encounters, interactions, devices). Then provide generic `lifetime(phase)`, `objectiveCommands(id)`, `triggerCommands(active...)`, `populationCommands(id, snapshot)` and `interactionCommands(...)`. Keep per-mission files for the genuinely bespoke effects only (shield, capture, portal loads).
- Confidence: confirmed

### [MED] [BYTESTREAM] Restoration incident classification bit-pokes the payload although a typed decoder exists
- Location: v2/internal/bap/restoration_mission.go:75-80 (twins: warmind_objectives.go:60, dark_within_objectives.go:37, devils_lair_objectives.go:153, mission_stats.go:106, bounties.go:188)
- Detail: the code checks `id == 2934 && len(x.Payload) == 13 || id == 2805 && len(x.Payload) == 58` and then reads `owns(readMSBUintBits(x.Payload, 35, 64))`. Byte length is used as a schema check, and a fixed bit offset is used as the owner field.
  - A typed `DecodeInteractionIncident` exists (interaction_incident.go:18) with `Header`, `Player`, `Target` and `ownedBy()`.
  - The function comment (line 47) admits that "2805's authored target token" is not validated.
  - The same expression is copy-pasted in at least four other mission files.
- Suggested fix: add typed decoders for 2934 (header-only) and 2805, and use `ownedBy` plus a target-token check. Put this in one shared `classifyInteractionEvidence(incident, owner)` helper.
- Confidence: confirmed

### [MED] [WORKAROUND] Network-sense key is renamed so it passes the hard-coded Ghost-sense matcher
- Location: v2/internal/bap/restoration_mission.go:94-98 (matcher: activity.go:286-299)
- Detail: in phase `access_cosmodrome_network`, the record's sensor is rewritten to `bindings["ship"]` ("same complete interaction schema, distinct authored endpoint") before `restorationGhostSense` is called. That function hard-codes the key `{0xd7f68da0,4,52}` and exact captured values: `Words == {1,0}`, `Reals == {1,0,0}`, schema hashes, and six zero integers. This is a replay-shape match keyed to one sensor, and the rename lets a second endpoint reuse it.
  - TestRestorationHardwareProgression (restoration_mission_test.go:76-82) repeats the hack: `x.Sensor.Index = 52`.
- Root-cause question: which typed field of the object sense means "interaction accepted"? Is it the interaction revision/active flag, as `StorySenseRecord.ObjectState().Interaction()` already exposes for Queen's Ransom?
- Evidence that would settle it: decode both native frames (2637 and 3262) with `ObjectState().Interaction()` and compare.
- Suggested fix: match on the decoded interaction state for an explicit set of bound sensor keys, with no key rename.
- Confidence: confirmed

### [MED] [DUPLICATION/INCOMPLETE] `knownQuestKinds` duplicates the investment quest catalog and contains placeholders
- Location: v2/internal/bap/quest_update.go:18-47 (twin: v2/internal/investment/quest_objectives.json, 755 entries, served by `investment.QuestByRawKind`)
- Detail: all 28 RawKind/PublicHash pairs are re-typed by hand, with ad-hoc names. Only TailSelector and SelectedSlot are new data.
  - Four entries use `TailSelector: 0x0000` (0x980e, 0x9864, 0x98af, 0x98d8). notes/package-item-quest-showcase.md:132 calls these "unknown/zero", but the code presents them as real selectors.
  - 0x98e0 and 0x98f3 reuse 0x1d8b, which the notes prove only for 0x98dc, 0x98e5 and 0x98e6.
  - SelectedSlot disagrees with the notes table: 0x98dc is 280 in code and 279 in notes, 0x98e6 is 280 vs 283, and 0x98c1 is 280 vs 278.
  - The whole file is used only by debugapi (server.go:1329-1852) and by one test offset (`questRuntimeTailSelectorOffset`, used only in projector_test.go:380).
- Suggested fix:
  - Move it to debugapi.
  - Derive name and hash from `investment.QuestByRawKind`.
  - Make TailSelector `*uint16`, with nil meaning unknown.
  - Reconcile SelectedSlot with its evidence.
- Confidence: confirmed for the duplication and placeholders; likely for the slot discrepancy.

### [MED] [TEST/INCOMPLETE] Orphaned comment marks a deleted regression test
- Location: v2/internal/bap/restoration_mission_test.go:165-167
- Detail: the file ends with a doc comment that has no function after it: "Native ship deployment enables this authored object at generation1. The subsequent network objective must also deliver its generation2 disable; the live negative run received only the objective update and could not deploy." `git show c5ca412c` removed about 180 lines of tests below it. It is unclear whether the generation-2 disable behaviour still has a test.
- Suggested fix: either restore a behaviour test for the ship-object generation-2 disable, or delete the comment and note where that behaviour is covered.
- Confidence: confirmed (orphan); possible (lost coverage)

### [MED] [BYTESTREAM] Sparse schema writers built from `for field := 0..N { WriteBit(field == K) }`
- Location: quest_inventory.go:118-126 (18 fields, field 12 = native values); resource_state.go:357-363 (26 fields, field 3) and :187-202 (fields 7-25, special 10/14). Twins: mission_completion.go:439, selected_history_delta.go:69, loot_pickup.go:99, stored_metadata.go:131.
- Detail: field counts and indices for schemas 80801714 and 808018c7 are magic numbers repeated across files.
  - Native-values serialization (`uint32(v)^0x80000000` x 1024) is duplicated between resource_state.go:124-131 and quest_inventory.go:122-124.
  - resource_state.go:125 hard-codes `1024` instead of `investment.NativeValueEntryCount`.
  - A schema-aware span API already exists (`schemaFieldSpans`, `SchemaAccountInvestment`), but there is no matching sparse writer.
- Suggested fix: add `writeSparseSchemaField(w, schemaID, field, func(w))`, driven by the schema's field count, and a single `writeNativeValues(w, values)`.
- Confidence: confirmed

### [MED] [TEST/DUPLICATION] 18 test files hand-roll the C06 sense-record encoder
- Location: queens_ransom_test.go:459-490 (`queensRansomHydraQuotaRequest`). Twins (all write `WriteUint(uint64(key.Index+32768), 16)`): a_kell_rising_actor_input_test.go:19, the_dreadnaught_traversal_test.go:25, destination_startup_test.go:108, authored_strike_actor_cohort_test.go:201, mission_group_player_publication_test.go:43, dread_patrol_scout_test.go:60, and 11 more.
- Detail: there is no production `StorySense` encoder, so each test re-derives the 10-bit prefix, key encoding, schema record, sequence and terminator by hand.
- Suggested fix: add one test helper, or a production `StorySense.Marshal` mirroring `DecodeStorySense`, and round-trip test it against captured frames.
- Confidence: confirmed

### [LOW] [WORKAROUND/INCOMPLETE] Public-world population policy is chosen by authored-name heuristics; default budget duplicated
- Location: public_world_state.go:253-263 (`ambientSquadName` prefix list plus a `!strings.Contains(name, "_m2_")` exclusion), :392 (`candy_dynamic_objects[` / `candy_explosive_objects[` / `patrol_beacons[` prefixes enabled), :175 (`budget := 16`; twin: mission_group_world.go:53)
- Detail: the comments admit this is local policy, not recovered scheduling. Name substrings decide which authored controllers spawn, and `_m2_` looks tied to particular mission naming. The magic budget 16 is copied in two places.
- Suggested fix: move the classification into the generated `*_encounters.json` catalog as an explicit field, and use one `defaultWorldPopulationBudget` constant.
- Confidence: confirmed

### [LOW] [BUG] Ignored errors and an unchecked assertion in `newPublicScene`
- Location: public_world_state.go:331 (`k, _ := strconv.ParseUint(s.Key, 16, 32)` inside the sort comparator), :347 (`objectiveKey, _ := objective.sensorKey()`), :372 (`application.Retained.(SquadSensorState)` followed by `*ambient.Generation`)
- Detail: a malformed catalog key silently sorts as 0. A sensorKey error yields a `{0,3,0}` AI-objective reference. An unexpected retained type or nil Generation panics while `world.mu` is held.
- Suggested fix: parse keys once before sorting and return the errors. Use a checked type assertion.
- Confidence: possible (embedded catalogs are probably well formed)

### [LOW] [BUG] Public-world key generation differs from prune generation; unlocked read
- Location: public_world_state.go:167-172
- Detail: worlds are pruned by `main.resourceActivity.Generation` but keyed by `s.resourceJoinGeneration`, which is read while holding `main.mu` but not `s.mu`. If the two differ (a join observed under an older selection), the new world is created and then pruned by the next bind, while `core.PublicWorld` still points at it, so retention guarantees silently diverge.
- Related, outside this chunk: mission_group_world.go:35-40 iterates `hostMain.publicWorlds` and takes the first entry matching Generation+Catalog, ignoring `Character`, so the pick follows map iteration order.
- Confidence: possible

### [LOW] [INCOMPLETE] Queen's Ransom: Skolas has no retire path, and the capture task is reconstructed
- Location: queens_ransom_population.go:57 (`queensRansomSkolas(retire bool)`, only ever called with `false` at queens_ransom.go:275 and in a test); queens_ransom.go:224-234
- Detail: the `retire` parameter is dead. There is no "finished"/restore effect case (compare Regicide's `finished` at regicide.go:243). The capture performance uses Task `0xd5b8056c` ("ultra escape"), with the comment "selecting it as capture is reconstruction".
- Confidence: confirmed

### [LOW] [INCOMPLETE] Rising Tide "finished" is a no-op for gates and cohorts
- Location: rising_tide_population.go:206-223
- Detail: `"finished"` falls into the empty case and only re-emits the interaction, trigger and physical state. Fixed gate actors and cohorts are not retired, unlike `regicidePopulation(state, true)`. If the JS runtime relies on this command to tear the scene down, enemies stay allocated.
- Confidence: possible

### [LOW] [DUPLICATION] Hard-coded registry hashes alongside named constants
- Location: rising_tide_population.go:7, 10, 20, 32, 38, 42, 75-80 (`0x61f2c2cd`, `0xf2d4113c`, `0xc38f3243`), which duplicate `risingTideBattleground`, `risingTideLobby` and `risingTideSubway` (rising_tide.go:14-16). Also restoration_initialization.go:5, 11-12 and restoration_mission.go:19-27, which repeat `"7556a7bb"`, `"b41e2f1d"` and `"d7f68da0"` as string literals (plus `0x7556a7bb` and others in the tests).
- Suggested fix: use the named constants, or `fmt.Sprintf("%08x", const)`.
- Confidence: confirmed

### [LOW] [DUPLICATION] Two near-identical quest-fact commit paths
- Location: quest_combat.go:123-140 vs 165-190
- Detail: both build an identical `db.QuestCombatFactRequest` from evidence, differ only in the store method and owner handling, and share the publish tail. This is how the RetiredKeys predicate drifted (see the BUG-MED finding above).
- Confidence: confirmed

### [LOW] [DUPLICATION] Regicide decides the asylum prefix with two different predicates
- Location: regicide.go:171-174 (`encounter.Objective == "door_objective"`) vs regicide_population.go:128-131 (`encounter.Phase == "asylum"`)
- Detail: both select `"asylum:"` vs `"optional:"` for binding IDs and clear keys. They agree today, but an edit to one silently mismatches the other. `regicideCurrent` (regicide_population.go:79) also rebuilds the full spec on every call.
- Confidence: confirmed

### [LOW] [INCOMPLETE] Dead or debug-only code in the protocol package
- Location:
  - quest_progression.go:9-10: `QuestProgressionInitial975BTo98B4` and `QuestProgressionZavalaRestoration` have zero references.
  - quest_objectives.go:13-49: `BuildQuestObjectiveDelta` / `DecodeQuestObjectiveDelta` are used only by quest_objectives_test.go.
  - rahool_decryption.go: used only by debugapi; the exported wrapper just calls an unexported function of the same name.
  - resource.go:42 `BuildZeroLengthResourceUpdate` is just a struct literal.
  - projector.go:16-18 aliases `runtimeItemChildToken` / `accountSummaryChildToken` / `selectedCharacterSummaryChildToken` to the `BAP7BToken*` constants, and both names are used interchangeably (e.g. quest_sync_test.go:67 vs quest_rewards_test.go:182).
- Suggested fix: delete the unused constants and the objective delta codec, or wire the codec into production. Move the debug-only helpers to debugapi. Pick one name per token.
- Confidence: confirmed

### [LOW] [ARTIFACT] Restoration Dock desired counts and seeds copied from one native capture
- Location: restoration_initialization.go:44-53 (`sq_amb_fallen_north_2: {3,2}`, `sq_amb_fallen_south_1: {2,2}`, policy revisions 0..9 = 1)
- Detail: the values are documented as "Native Dock entry3640" annotations. They are capture-specific quotas encoded as server policy, unlike the public-world budget policy.
- Confidence: confirmed (documented)

## Tests
- **Low-value / implementation-coupled**
  - quest_update_test.go (whole file): asserts the hand table equals itself, including the placeholder TailSelector 0x0000 and the unproven 0x1d8b. Delete it, or rewrite it against `investment.QuestByRawKind` plus evidence.
  - queens_ransom_test.go:124 `TestQueensRansomSourceArtifactPins`: SHA-pins the served content files to the fixture. Any regeneration breaks it without a behaviour change. Rewrite it to compare semantic content (the rows check already does this) or delete it.
  - queens_ransom_test.go:103 `rows != 3189`: an exact count change detector. Keep the DeepEqual check and drop the count.
  - queens_ransom_test.go:260 `len(commands) != 8`: couples to the 1+7 command layout. Rewrite.
  - queens_ransom_shield_motion_test.go:54-140: the B1 "fixture" is a JSON dump of Go `storySensorCommand` structs (keys such as `"Channel"`, `"Target"`, `"Immediate"`) that is SHA-pinned. That is a golden generated from implementation output, not an independent capture. Line 117 also mutates `wanted[4]` by position. Rewrite it to assert the shield channel-2 target and trigger enables semantically.
  - queens_ransom_timed_blocks_test.go:81: `wanted := append(queensRansomTriggerCommands("chasm"), queensRansomTimedBlockCommands(state)...)` is tautological. The semantic checks at :85-90 are what matter.
  - regicide_test.go:632-636: compares `regicideCurrent` against the same `regicideSpec().Scenes` table it iterates, so it is tautological. Keep only the invalid-input half.
  - restoration_mission_test.go:14-141 `TestRestorationHardwareProgression`: re-implements `restorationMissionInput`'s phase/incident/sense classification in the test (including the Index 52 substitution) instead of driving the production handler. It therefore never tests the production mapping. Rewrite it to feed the frames through `activity.input`.
  - restoration_mission_test.go:143 `TestRestorationNamedBindingsAndDockFixtures`: a binding count plus "fixtures load". Low signal.
  - resource_test.go:7 `TestBuildZeroLengthResourceUpdate`: tests a struct literal. Delete.
  - resource_state_test.go:149 `TestRetiredInventoryCaptureDiagnosticsRejected`: asserts that retired debug strings are rejected. Low value.
  - restoration_scan_test.go:52-64: busy-wait with `time.Sleep(1ms)` and a wall-clock 1 s deadline, plus a `time.Now()` -28 s offset. Timing-sensitive under load; use synctest.
  - resource_fixtures_test.go:15-118: 24 named fixtures are never loaded by any test (`ResourceFixtureMarsExclusion*` x15, `ResourceFixtureCreate*` x7, `ResourceFixtureMoonWorldsGraveInventory`, `ResourceFixtureVenusMissionBootstrap`). Only fixtures_test.go:135 checks their source paths. Prune them.
  - Duplicated scaffolding:
    - `insertUnrelatedNativeQuestClaim` (quest_retirement_scope_test.go:17) is re-inlined at quest_ambient_combat_test.go:119-134.
    - The loot-pickup request builder is duplicated at quest_ambient_combat_test.go:368-373 and quest_auxiliary_loot_test.go:205-210.
    - The Current/Ready/Started `admit` closures are copied across 4 Queen's Ransom tests plus Rising Tide and Regicide.
    - About 20 per-mission "cold constructor" tests (regicide_test.go:281, queens_ransom_test.go:174, and `rg "func Test.*ColdConstructor"`) could be one table-driven test over every registered story spec.
  - Raw SQL against schema tables in tests (quest_purchase_test.go:25-40, quest_parent_conflicts_test.go:42, quest_ambient_combat_test.go:83-86/132/235/300, quest_auxiliary_loot_test.go:243) couples tests to table and column names and to event-ID prefixes (`LIKE 'native-combat/%'`). Prefer store APIs.
  - quest_ambient_combat_test.go:67-436: 370 lines, 9 subtests, each replaying 1215 frames. Valuable end-to-end, but it should be split (setup helper plus per-case assertions).
  - resource_lifecycle_test.go:125-181: participation-name and join-parsing tests are misfiled (they are unrelated to resource_lifecycle.go).
- **Valuable (keep)**
  - Public world: TestPublicWorldPopulationRetainsClearedDemandAndOwner, TestPublicSceneRetirementReleasesOnlyExactAdmission, TestPublicEntryEffectsSurviveRefreshAndReplacement, TestPublicTargetAdmissionDoesNotLetSourceStealTargetScene.
  - Quest negative matrices (each mutates one precondition): TestQuestAuxiliaryKillRequiresSameOwnedPrimaryWorld, TestQuestHiveKillRequiresOwnedCurrentStartedScene.
  - Quest idempotency and retry: TestQuestCapturedAuxiliaryKillAllocatesAndRealPickupCreditsOnce, TestNativeQuestPurchaseDebitsOnceAndRetriesCurrentState, TestQuestVendorNativeClaimRetriesCurrentStateAndRetiredCosts, TestQuestReceiptSyncRetriesOnlyItsRetirementWithCurrentProgress, TestNativeBountyClaimCreditsOnlyAnAlreadyOwnedQuest, TestNativeTutorialCacheClaimAndExactRewardEquipmentAdvance, TestNormalXPUpdateAdvancesOwnedLevelQuestAndRetriesPublication.
  - Regicide (independent raw source): TestRegicideServingTemplatesRoutingAndThreeUniqueActorsMatchRaw, TestRegicideNamedLoadsMatchIndependentDestinationNames. Regicide write/retry semantics: TestRegicideDoorServingWaitsWholeWriteAndRetriesIdenticalAuthority, TestRegicideEarnedWallLoadZeroWaitsWholeWriteAndNativeArrival.
  - Native captures: TestQueensRansomActualLiftAcknowledgementOpensOwnShieldAndBeam, TestQueensRansomLiftPowerNativeFixtureAndOtherSceneRemainScoped, TestRestorationLocalInitializationPreservesOwnershipAndGlobals, TestRestorationNativeNetworkWorldPlayerClear.
  - Other: TestRisingTideGateDeclarationRejectsForeignOrIncompleteSourceSets, TestActivityPreparationRetriesAndBindsLatestOwnedConnection, TestRegisteredStoryRewardPoliciesUseCanonicalMissionKinds (a good cross-registry invariant).
- **Missing behaviour coverage**
  - `handleQuestVendorReward` when the action is rejected but an automatic transition was repaired (quest_rewards.go:48-56): it publishes the reconciled state and then the failure status.
  - `commitUnscriptedQuestKill` with a retire-only result (the BUG-MED finding above).
  - `restorationMissionInput` driven through the production handler, including the network→ship sense path and the 2805 owner check.
  - Rising Tide and Queen's Ransom "finished"/teardown effects.
  - `publicSquadPolicyRow` rejection of duplicate or out-of-range policy rows (check whether public_world_ai_routing_test.go covers the invalid cases).

## Files reviewed
- v2/internal/bap/public_world_state.go: 4 findings (heuristics, ignored errors, generation/lock, budget duplication)
- v2/internal/bap/public_world_state_test.go: mostly valuable; large; hand-decodes the sequence record in a helper
- v2/internal/bap/queens_ransom.go: duplication (mission machinery); capture task is reconstruction
- v2/internal/bap/queens_ransom_lift_power_test.go: valuable (native fixture)
- v2/internal/bap/queens_ransom_population.go: duplication (twin of silent_fang); dead `retire` parameter
- v2/internal/bap/queens_ransom_shield_motion_test.go: implementation-generated golden fixture
- v2/internal/bap/queens_ransom_test.go: mixed; SHA pins and count change detectors; hand-rolled C06 encoder
- v2/internal/bap/queens_ransom_timed_blocks.go: clean
- v2/internal/bap/queens_ransom_timed_blocks_test.go: partly tautological expected value
- v2/internal/bap/quest_ambient_combat.go: clean (lock usage is correct here)
- v2/internal/bap/quest_ambient_combat_test.go: valuable but oversized; duplicated helpers; raw SQL
- v2/internal/bap/quest_automatic_mission_test.go: helper only; fine
- v2/internal/bap/quest_auxiliary_loot_test.go: valuable; duplicated pickup builder
- v2/internal/bap/quest_bounty_progression_test.go: valuable; opaque hex request plus bit-poke
- v2/internal/bap/quest_combat.go: unlocked reads (BUG-MED); RetiredKeys predicate drift; duplication
- v2/internal/bap/quest_combat_test.go: valuable negative matrix
- v2/internal/bap/quest_conditions.go: clean
- v2/internal/bap/quest_conditions_test.go: valuable
- v2/internal/bap/quest_inventory.go: hand-coded sparse schema writer; duplicated native-values encoding
- v2/internal/bap/quest_inventory_test.go: valuable
- v2/internal/bap/quest_loot.go: clean
- v2/internal/bap/quest_objectives.go: dead production code (used only by tests)
- v2/internal/bap/quest_objectives_test.go: tests dead code (the vector itself is independent)
- v2/internal/bap/quest_parent_conflicts_test.go: OK; raw SQL; mutates global slog
- v2/internal/bap/quest_persistence.go: clean
- v2/internal/bap/quest_progression.go: two unused constants
- v2/internal/bap/quest_purchase_test.go: valuable; raw SQL setup
- v2/internal/bap/quest_retirement_scope_test.go: valuable
- v2/internal/bap/quest_rewards.go: clean (rejected-but-repaired branch untested)
- v2/internal/bap/quest_rewards_test.go: valuable
- v2/internal/bap/quest_sync_test.go: OK
- v2/internal/bap/quest_tutorial_equipment_test.go: valuable
- v2/internal/bap/quest_update.go: duplicated catalog, placeholders, debug-only
- v2/internal/bap/quest_update_test.go: change detector
- v2/internal/bap/rahool_decryption.go: debug-only; redundant wrapper
- v2/internal/bap/regicide.go: duplication; asylum prefix predicate drift
- v2/internal/bap/regicide_population.go: duplication; per-call spec rebuild
- v2/internal/bap/regicide_test.go: mostly valuable; one tautological test
- v2/internal/bap/registered_story_reward_policy_test.go: valuable invariant
- v2/internal/bap/resource.go: trivial helper; alias duplication with projector.go
- v2/internal/bap/resource_fixtures_test.go: 24 unused fixture names
- v2/internal/bap/resource_lifecycle.go: clean
- v2/internal/bap/resource_lifecycle_test.go: OK; partly misfiled
- v2/internal/bap/resource_state.go: magic sparse-field writers; literal 1024
- v2/internal/bap/resource_state_test.go: OK; one low-value test
- v2/internal/bap/resource_test.go: one trivial test; one codec-on-capture test
- v2/internal/bap/restoration_initialization.go: capture-derived quotas; string registry literals
- v2/internal/bap/restoration_initialization_test.go: valuable
- v2/internal/bap/restoration_mission.go: bit-poked incident; key-rename workaround; unlocked reads
- v2/internal/bap/restoration_mission_test.go: re-implements production classification; orphaned comment
- v2/internal/bap/restoration_network_closure_test.go: OK (capture assertions)
- v2/internal/bap/restoration_private_transition_test.go: OK
- v2/internal/bap/restoration_scan.go: clean
- v2/internal/bap/restoration_scan_test.go: sleep-polling timing
- v2/internal/bap/restoration_test.go: OK; one raw protobuf literal
- v2/internal/bap/rising_tide.go: duplication (twin of buried_city interaction/objective helpers)
- v2/internal/bap/rising_tide_actor_input_test.go: OK; cross-mission frame re-encoding (labelled)
- v2/internal/bap/rising_tide_population.go: hard-coded registry literals; "finished" no-op

---
<!-- files: v2/internal/bap/rising_tide_startup_test.go .. v2/internal/bap/sensor_initialization.go -->
# Chunk 14 findings

## Summary
The selected-account core, publication and departure code is dense but mostly coherent. Its tests are strong where they replay captured bytes: departure tails, Saber Mine handoff, sense envelopes and the roster envelope. The worst code problem is a nil-pointer race in the C15 authority path in `handleSelectedAccountCore`: `s.selectedCore` is dereferenced after a lock gap, while another goroutine can retire the core (`mission_group_world.go:458`, `server.go:637`).
The largest structural problem is the per-mission copy-paste machinery that Ruling House and Scourge share with roughly 20 sibling missions. It shows up as parallel `*Lifetime`, `*ObjectiveCommands`, `*SceneMap`, `*FixedActor` and `*CohortCommands` code, plus about 40 redefinitions of the common registry `0x4786c0e0`.
Other issues:
- Several `SelectedAccountKind` values are still magic numbers in the core dispatcher.
- Two telemetry fields are write-only.
- A captured character key sits in a production file even though only tests use it.
- The mission tests pin `content/*.json` SHA256 values and compare whole generated catalogs, which makes them change detectors.

## Findings

### [BUG-MED] [BUG] Nil `selectedCore` dereference in C15 authority preflight after lock gap
- Location: v2/internal/bap/selected_account_core.go:535-563
- Detail: `core` is read under `s.mu` (line 536), then the lock is released. After `lockDestinationAdmission` (line 551) the code calls `s.selectedCore.localMembershipGroup()` (line 555) and `s.validatePublicWorldReferences(s.selectedCore, authority)` (line 560) without re-checking for nil. `lockDestinationAdmission` (destination_startup.go:332-362) does not fail when `selectedCore == nil`. `localMembershipGroup` dereferences `core.Membership` (selected_account_host_state.go:174), so a nil core panics.
- Evidence: Cores are retired from other goroutines. `mission_group_world.go:458` calls `peer.retireSelectedAccountCoreIfOwned(core, generation)` from a group publisher. `server.go:637` retires on connection close. The later section of the same handler correctly re-checks: `core = s.selectedCore; if core == nil {...}` at lines 588-592.
- Suggested fix: After `lockDestinationAdmission` at line 551, bind `core := s.selectedCore`. If it is nil, call `preflightUnlock()` and return an error, as lines 588-592 do.
- Confidence: likely (small race window, but concrete cross-goroutine retirement paths exist)

### [BUG-LOW] [BUG] `mergeSparseSchema` can emit a counted array whose length disagrees with its retained count
- Location: v2/internal/bap/schema_merge.go:32-60; v2/internal/bap/selected_schema.go:76-91
- Detail: A counted nested array is scanned with `n = last`. `last` is only set when the preceding scalar count is present; otherwise it is -1, which means full `Capacity`. Suppose an update omits the count (absent) but includes the nested array. The merge copies the previous count (`!span.Present` branch), then emits the update's full-capacity children (`i >= len(before)` branch). The merged count is then N, but more than N elements are written, so every later field is misaligned.
- Evidence: `case !span.Present: copySchemaBits(&w, previous, prior.Start, prior.End)` for the count, then `merge(field.Nested, prior.Children, span.Children)` writes all `after` spans. The only test is `settings_test.go` (account preferences), which has no counted arrays.
- Suggested fix: When merging a counted nested field, re-emit the count from the chosen array length, or reject an update whose array is present without its count. Add a merge test with a counted array (for example a membership or scoreboard schema).
- Confidence: possible (depends on whether native ever sends an array without its count; nothing guards against it)

### [BUG-LOW] [BUG] Duplicate C03 runs full side-effecting admission on a throwaway core
- Location: v2/internal/bap/selected_account_core.go:150-306
- Detail: The duplicate join is only detected at line 280 (`if s.selectedCore != nil`). Before that point the function has already run:
  - `prepareCheckpointAdmission`;
  - `bindPublicWorldLifetime(main, core)`, which can create or prune `main.publicWorlds` entries;
  - `resumeGeneratedMission`;
  - `prepareMissionGroupAdmission`, which calls `Store.AdmitGameParticipant` and mutates group rooms. It partially handles this case by using `registration = s.selectedCore`.

  All of this runs against a new `core` that is then discarded (line 285, `core = s.selectedCore`).
- Evidence: Lines 180, 267, 269 and 272 run before line 280.
- Suggested fix: Check for an existing admitted identity under `s.mu` before building or binding a new core. Return the retransmit snapshot early.
- Confidence: possible (side effects appear mostly idempotent, but this is fragile)

### [BUG-LOW] [BUG] `rewriteSchemaPath` splices the replacement span without checking that it is present
- Location: v2/internal/bap/selected_schema.go:158-174
- Detail: `wanted, _, err := locate(replacement)` discards the presence result. If the replacement lacks an intermediate node, `wanted` is the absent intermediate's one-bit span, and it is spliced into the body at the leaf position. With `setSchemaPath`, an absent replacement leaf also silently clears a present body leaf. Separately, `locate` re-scans nested levels with `count=-1` (line 135), which misparses paths through counted arrays.
- Evidence: The current callers (stored_metadata.go:52-75, mission_delivery.go:105) use depth 1-2 paths with present replacements, so this is latent. There are no direct tests (`replaceSchemaPath` and `setSchemaPath` have 0 test references).
- Suggested fix: Return an error when the replacement path is not present at the full depth. Add focused tests.
- Confidence: possible

### [HIGH] [DUPLICATION] Per-mission strike machinery is copy-pasted across ~20 missions
- Location:
  - v2/internal/bap/ruling_house.go:23-36, 153-206; v2/internal/bap/scourge_of_winter.go:25-38, 190-229; v2/internal/bap/scourge_of_winter_population.go:5-95.
  - Twins: a_kell_rising.go:23-36, 177-199; chamber_night.go:241+; rising_tide_population.go:65-145; eye_gate_lord_population.go:48-89; black_garden_population.go:148; buried_city_population.go:83; plus others.
- Detail: Each mission re-implements the same pieces:
  1. `xLifetime(phase)`: `initialActivityLifetimeState(Playing)`, phase hash lookup, phase→map-bubble switch. There are 50 such functions.
  2. `xObjectiveCommands(id)`: linear search for the objective, emit lifetime and empty player tokens, then emit every objective with Phase=3 plus a waypoint for the selected one. There are 18 functions.
  3. `xSceneMap(snapshot)`: scene-id→map switch. There are 9, and their policies differ: Ruling House returns -1 and errors on unknown scenes, while Scourge silently defaults unknown or empty scenes to map 3 (scourge_of_winter.go:200-201).
  4. `xFixedActor` structs: 17 parallel struct types (e.g. `scourgeFixedActor`, `risingTideFixedActor`, `cerberusFixedActor`, `gateLordFixedActor`).
  5. `xCohortCommands`: resolve scene, `missionSquadMembers`, zero counts if cleared, then `missionSquadCommands`.
  6. The common registry `0x4786c0e0` is redeclared under about 40 names (`rulingHouseCommon`, `scourgeCommon`, `aKellRisingCommon`, …), plus literal uses in selected_account_core.go:847, destination_startup.go:123/151/203, guardian_generation.go:101-128 and others.
- Evidence: Compare `aKellRisingObjectiveCommands` (a_kell_rising.go:177-199) with `rulingHouseObjectiveCommands` (ruling_house.go:173-206): the bodies are identical apart from constants. The same holds for `scourgeCohortCommands` (scourge_of_winter_population.go:58-95) and `risingTideCohortCommands` (rising_tide_population.go:83-116).
- Suggested fix: Add one shared `authoredStrikeSpec` extension with:
  - a phase table (`[]struct{Hash; Map}`) that generates the lifetime;
  - an objective table type with a generic `objectiveCommands(table, id, sceneMap)`;
  - one `fixedActorDefinition` type;
  - a generic cohort-to-commands helper;
  - a single scene→map policy.

  Also define one `commonActivityRegistry` constant, and give the `{common,16,3}` and `{common,15,0}` keys named accessors.
- Confidence: confirmed

### [MED] [DUPLICATION] Roster equipment writer duplicates the gameplay equipment builder
- Location: v2/internal/bap/roster_equipment.go:20-60; twin v2/internal/bap/equipment_projection.go:188-211
- Detail: Both walk equipped items through `rosterEquipmentSlots`. Both duplicate the same key/kind validation (`key == 0 || RawBAPKind < 0x8000 || > 0xffff`), the duplicate-slot check, and the `equipmentRecordForItem` call. The twin also silently defaults the class to Titan when `classes` is empty (equipment_projection.go:202-205), while the roster uses `c.Class`.
- Suggested fix: Extract `equippedRecordsBySlot(items, ownerFilter, class) (map[int]equipmentRecord, error)` and use it from both. Drop the Titan default.
- Confidence: confirmed

### [MED] [INCOMPLETE] Magic `SelectedAccountKind` numbers in the core dispatcher; named constants exist but are bypassed
- Location: v2/internal/bap/selected_account_core.go:305, 349, 395, 490, 768, 835, 995, 1027; selected_account_publication.go:741
- Detail: The dispatcher uses raw kinds `4` (join result), `0` (entity grant), `2` (world globals), `0x13` (entity allocation request) and `0x19`/`0x1a`/`0x20` (authority-mask requests). `selectedAccountEntityPurge = 0x1a` and `selectedAccountEntityAbdication = 0x20` are already declared (selected_account_departure_ack.go:21-22) but are not used at core.go:490. All other kinds are named in packets.go:89-108.
- Suggested fix: Add named constants (e.g. `SAJoinResult`, `SAEntityGrant`, `SAWorldGlobals`, `SAEntityAllocationRequest`, `SAEntityClaim(0x17/0x18)`, `SAEntityRelease(0x19)`) in packets.go and use them everywhere, tests included.
- Confidence: confirmed

### [MED] [WORKAROUND] Unexplained `devils-lair` exclusion in the generic C15 path
- Location: v2/internal/bap/selected_account_core.go:756
- Detail: `if !needsScene && core.Catalog != "" && core.Catalog != "devils-lair" {` skips `advanceDestinationStartup` and staged ordinary replication for exactly one mission, with no comment. Generic admission code should not branch on a catalog name.
- Root-cause question: What does Devil's Lair's startup or checkpoint flow (devils_lair_checkpoint_*.go) need that conflicts with staged replication and startup advancement on C15? Is it the cinematic or checkpoint scene ownership?
- Evidence that would settle it: Remove the exclusion and run the Devil's Lair offline/regression tests (devils_lair_*_test.go). Compare against the Devil's Lair hardware capture C15 sequence.
- Suggested fix: Replace the name check with a definition flag carrying a documented reason, or remove it.
- Confidence: confirmed (exclusion exists; reason unknown)

### [MED] [INCOMPLETE] Write-only telemetry state on the core
- Location: v2/internal/bap/selected_account_core.go:72, 75, 903-915, 970-980; v2/internal/bap/selected_account_telemetry.go:8-25
- Detail: `InspirationRefresh` and `HighWater` are stored but never read in production. The only readers are selected_account_core_test.go:212 and :231. The code comments "The server currently owns no inspiration entries". `SelectedAccountHighWater` is nine `UnknownXX` fields.
- Suggested fix: Either drop the fields and just validate and ignore the messages, or record them in traces where they would be useful. Do not keep dead state on the core struct.
- Confidence: confirmed

### [MED] [ARTIFACT] Captured character key and test-only bit offset declared in a production file
- Location: v2/internal/bap/selected_reference.go:10, 14
- Detail: `selectedCharacterResourceKey = 0x200000000ef35ec8` is a specific captured character runtime key, also hard-coded in roster_test.go:60/191. `selectedReferenceArrayStartBit = 0x26` is a bit offset. Both have exactly one non-test occurrence, their own declaration. They are used only by projector_test.go, inventory_mutation_test.go and selected_reference_test.go.
- Suggested fix: Move both to a `_test.go` file, or derive the start bit from the schema metadata.
- Confidence: confirmed

### [LOW] [INCOMPLETE] Opaque join_result host constants
- Location: v2/internal/bap/selected_account_host_state.go:36-42
- Detail: `Unknown196: 2000, Unknown198: 2000, Unknown19C: 0x972fc43d` is hard-coded. The struct comment says these values are "never imported from a capture", yet `0x972fc43d` is an opaque hash with no documented source. The default name `"ad-astra"` is used when `WorldHost` is nil.
- Suggested fix: Name `0x972fc43d`, or cite where it comes from (a capture or a native constant).
- Confidence: confirmed

### [LOW] [DUPLICATION] Duplicated baseline-prepare block and redundant helpers in the core
- Location: v2/internal/bap/selected_account_core.go:297-304 vs 337-344 (identical `loadBaseline` freeze blocks); 95-99 (`generatedResponse` is a no-op wrapper around `response`); 151 (`ParseSelectedAccountJoinRequest(req.Marshal())` re-marshals an already-parsed request); 847 (`StorySensorKey{0x4786c0e0, 16, 3}` although `core.lifetimeSensorKey()` exists, destination_startup.go:203)
- Suggested fix: Extract `freezeAdmissionBaseline(core)`, inline `generatedResponse`, parse the join body directly, and use `lifetimeSensorKey()`.
- Confidence: confirmed

### [LOW] [BUG] C13 entity allocation allocates twice and discards the first result
- Location: v2/internal/bap/selected_account_core.go:1008-1022
- Detail: The handler first allocates from `s.selectedCore.Allocated`. If a mission room exists, it allocates again from `room.allocated` and overwrites both `grant` and `err`, then copies `room.allocated` over `core.Allocated`. The first allocation is wasted, and its error is silently replaced. The behaviour is correct only because the result is overwritten.
- Suggested fix: Choose the allocation pool first (the room if present, otherwise the core), then allocate once.
- Confidence: confirmed (wasteful; not observably wrong)

### [LOW] [DUPLICATION] Hand-coded encoder/decoder for 80801714 field 3 and the history field
- Location: v2/internal/bap/selected_reference.go:34-108; selected_reference_decode.go:7-43; selected_history_delta.go:46-79
- Detail: These files hand-write the selected-reference array (slot×5 optional fields) and the 2048×2-bit history array, with literal `18` top-level fields, `spans[11]` and `2048`. Generic schema metadata already exists (`selectedSchemas`/`bapwire.SchemaRecord`). `writeOptionalSelected{Uint16,Uint64,BiasedInt32}` duplicates the generic `writeJoinScalar` (selected_account_join.go:71).
- Suggested fix: Drive these from `bapwire` schema definitions, or at least share one optional-scalar writer and take field counts from `selectedSchemas[SchemaSelectedCharacter]`.
- Confidence: confirmed

### [LOW] [INCOMPLETE] Scourge door passage awaits native validation; inconsistent scene fallback
- Location: v2/internal/bap/scourge_of_winter.go:141-142, 190-202
- Detail: The comment "Passage target1 remains a native-validation demand" marks door motion target 1 as unvalidated. `scourgeSceneMap` maps every unknown or empty scene (including `""` during interruption, set by the scripts) to map 3 (Headlands). Ruling House instead rejects unknown scenes and handles `""` explicitly (ruling_house.go:185-190).
- Suggested fix: Return -1 for unknown or empty scenes and handle them explicitly, as Ruling House does. Track the door validation.
- Confidence: confirmed

### [LOW] [ARTIFACT] Default ship/Sparrow visuals taken from one capture are applied to every roster card
- Location: v2/internal/bap/roster_equipment.go:25-33
- Detail: The kinds `0x8dbd`/`0x8dc9` come from "fresh Warlock in hardware frame389 (20260528-235221)" and are applied to all classes and characters. The comment documents them, but there is no evidence for other classes. Iterating over a map literal also makes the error order nondeterministic, though that is harmless.
- Suggested fix: Move this to a named default-loadout table in `db/starter_loadout.go` with class coverage evidence.
- Confidence: confirmed

### [LOW] [INCOMPLETE] Ruling House trigger names duplicated as string literals
- Location: v2/internal/bap/ruling_house.go:85-89 vs 125-131
- Detail: `"phase_hive_shore.obj_m7_o1a._player_trigger"` and `"phase_command.obj_m7_o3b._player_trigger"` each appear twice, with map 15/4 coupling in a switch. Scourge uses a table (`scourgeTriggers`) for both purposes.
- Suggested fix: Use a trigger table, as Scourge does.
- Confidence: confirmed

## Tests

### Low-value / implementation-coupled tests
- rising_tide_test.go:128-170, ruling_house_test.go:91-124, scourge_of_winter_test.go:29-38 and scourge_of_winter_registration_test.go:52-61: change detectors.
  - They pin the SHA256 of `content/*_sensor_catalog.json` and `*_mission_candidates.json`.
  - They `reflect.DeepEqual` the whole generated serving catalog against a copy in testdata (a 2.4 MB JSON for Rising Tide), and assert `registrations != 3391`.
  - Any regeneration of content breaks them without showing a behavioural regression.
  - The raw-resource word checks (`risingTideSourceWord`, `fixture.word`) are independent and worth keeping. **Rewrite**: drop the SHA and full-DeepEqual assertions and keep the source-word and behaviour checks.
- rising_tide_startup_test.go:17-25 and ruling_house_test.go:50-61 (`rulingHouseRegisterForTest`) re-register the definitions in the global `activityDefinitions` map, which production already does (main_story_registration.go:25, 33, 37). This is redundant global mutation that would race under `t.Parallel`. **Delete the scaffolding**.
- selected_account_core_test.go:207-235 asserts the write-only `InspirationRefresh`/`HighWater` fields. This tests storage, not behaviour. **Rewrite** to assert only "no publication or transition" after those fields are removed.
- selected_account_sensor_admission_test.go:10-44 (`admissionStreamForTest`) hand-parses the S05 header (65-slot ownership), and several tests use `bitAt(body, 41)` as the stream-start bit (selected_account_core_test.go:170, 275, 433, 484). Production already exposes `parseSensorInitializationRecords(...).Header`. **Rewrite** to use the production header.
- selected_reference_test.go:8-75 uses hand-computed bit offsets (`0x63d`, `0x6f6`) and lengths 225/221 derived from the production constant `selectedReferenceArrayStartBit`, which makes it partially tautological, and there is no captured body. **Keep** only if it is replaced by a comparison against captured C-row bytes.
- selected_account_native_test.go:10-31 is a join_result round-trip only, with no captured fixture, so it cannot catch a layout error that is symmetric in encode and decode. **Keep**, and add a captured join_result.
- scourge_of_winter_test.go:116-161 has two weak assertions:
  - `valid` is overwritten per matching row, so the last row wins (line 126-128).
  - A group missing from `fixture.Squads` passes silently because there is no `matched` check, unlike rising_tide_test.go:250-278.

  **Fix**.
- scourge_of_winter_test.go:211-214 re-derives the door target with the implementation's own formula. This is mildly tautological; prefer explicit expected values per case.
- Rejection-matrix tests accept any error (`err == nil` only). Examples: selected_account_departure_*_test.go "Rejects..." tables and ruling_house_startup_test.go. A case like "truncated" or "wrong-kind" can pass for an unrelated reason. Consider asserting the rejection reason or a sentinel error.
- Near-duplicates: the failed-leave halves of selected_account_departure_ack_test.go:163-187 and selected_account_departure_entity_purge_test.go:184-201 have identical setup. They could be one table-driven test.
- Duplicated test helpers:
  - About 10 per-mission `xHex`/`xSourceWord` fixture readers: rising_tide_test.go:98-126, the_archive_test.go:85-94, worlds_grave_test.go:47, black_garden_test.go:98-107, buried_city_test.go:98-107, gardens_spire_test.go:98-107, exclusion_zone_test.go:93-114 and others.
  - Five captured-JSON+SHA loaders: capturedResultsDeparture, capturedGateLordDeparture, capturedFireteamIdleDeparture, capturedPublicDepartureRequest, saberMineCapturedRequests.

  Extract one `sourceContract` reader and one `loadCapturedSelectedAccountRecords(path, sha)`.
- saber_mine_scene_handoff_test.go:238-300 (`TestDestinationSceneSupersessionPublicationBoundaries`) is unrelated to Saber Mine and mutates internal fields (`PhaseScenes.occurrence`, `pendingDestinationScene`). The invariant is real but tightly coupled to the internals. Move it to its own file.
- selected_account_core_test.go:302-504 (`TestInitialSceneCommitStartsStreamOnce`) is very large: 11 selections × 2 modes × 3 characters × ~7 commits, with low signal per assertion. Consider splitting it by concern.
- Fixture locations are inconsistent: `testdata/…`, `../../../testdata/research/rpcs3/…` and `../../../captures/rpcs3/analysis/…`. All are tracked, but the convention varies.

### Valuable tests (keep)
- roster_test.go:55 checks the roster envelope against the hardware 0x00ce fixture, including malformed length and padding.
- roster_test.go:175 and roster_equipment_test.go:109 cover DB-driven roster membership and equipped-item preview through the real handler.
- saber_mine_scene_handoff_test.go:169/182 drive captured native crossing records through real handlers, with frozen-retry semantics.
- selected_account_departure_{ack,entity_purge,fireteam,tail}_test.go check captured C0e/C24/C1a/C20/C15 tails against completed-leave applicability.
- selected_sense_envelope_test.go covers native/hardware sense envelopes, structural validation and guest-slot authentication.
- selected_account_refresh_test.go uses captured July 28 frames.
- selected_account_publication_test.go, selected_account_leave_test.go, selected_account_withdrawal_test.go and sensor_idle_publication_test.go cover freeze, coalesce and retry, receipt ownership and idle deadlines under synctest. They are implementation-coupled but guard real invariants.
- ruling_house_startup_test.go:94/172 covers trigger and squad ingress through outer handlers, including foreign-owner, future-scene and old-generation rejection.
- rising_tide_startup_test.go:141 checks that conflux scan input is consumed only by the owning world stream.

### Missing behavior coverage
- The `handleSelectedAccountCore` C15 path when the core is retired concurrently (the nil-deref finding).
- `mergeSparseSchema` with counted or dynamic nested arrays. Only account preferences are tested (settings_test.go).
- `replaceSchemaPath`/`setSchemaPath`: no direct tests, including absent-replacement and insert semantics.
- C13 allocation with a mission room present (pool selection).
- `clearSelectedAccountCoreIfOwned` departure-receipt capture of `sourceMapSlot` is covered only indirectly, through the fireteam test.

## Files reviewed
- v2/internal/bap/rising_tide_startup_test.go: redundant re-registration; otherwise valuable
- v2/internal/bap/rising_tide_test.go: SHA/DeepEqual change detectors; duplicated fixture helpers
- v2/internal/bap/roster.go: clean (minor magic counts 27/5)
- v2/internal/bap/roster_equipment.go: duplicate of equipment_projection builder; capture-derived defaults
- v2/internal/bap/roster_equipment_test.go: valuable
- v2/internal/bap/roster_test.go: valuable (hardware fixture)
- v2/internal/bap/ruling_house.go: per-mission duplication; duplicated trigger literals
- v2/internal/bap/ruling_house_population.go: per-mission duplication
- v2/internal/bap/ruling_house_startup_test.go: valuable
- v2/internal/bap/ruling_house_test.go: change-detector SHA/DeepEqual; redundant register helper
- v2/internal/bap/saber_mine_scene_handoff_test.go: valuable; misplaced supersession test
- v2/internal/bap/scene_current_initialization_test.go: clean
- v2/internal/bap/schema_bits.go: clean
- v2/internal/bap/schema_merge.go: possible counted-array merge bug
- v2/internal/bap/scourge_of_winter.go: per-mission duplication; scene fallback; unvalidated door target
- v2/internal/bap/scourge_of_winter_population.go: parallel FixedActor/cohort duplication
- v2/internal/bap/scourge_of_winter_publication_test.go: clean
- v2/internal/bap/scourge_of_winter_registration_test.go: generated-catalog DeepEqual change detector
- v2/internal/bap/scourge_of_winter_test.go: weak policy-row/squad assertions
- v2/internal/bap/selected_account_auxiliary_publication_test.go: clean (synctest)
- v2/internal/bap/selected_account_core.go: nil-deref race; magic kinds; devils-lair special case; duplicate join side effects; write-only fields
- v2/internal/bap/selected_account_core_test.go: some field-storage assertions; very large test
- v2/internal/bap/selected_account_departure_ack.go: clean
- v2/internal/bap/selected_account_departure_ack_test.go: valuable; near-duplicate failed-leave half
- v2/internal/bap/selected_account_departure_entity_purge_test.go: valuable
- v2/internal/bap/selected_account_departure_fireteam_test.go: valuable
- v2/internal/bap/selected_account_departure_tail_test.go: valuable
- v2/internal/bap/selected_account_envelope.go: clean
- v2/internal/bap/selected_account_group_test.go: clean
- v2/internal/bap/selected_account_heartbeat.go: clean
- v2/internal/bap/selected_account_heartbeat_test.go: clean
- v2/internal/bap/selected_account_host_state.go: opaque constant 0x972fc43d
- v2/internal/bap/selected_account_join.go: minor scalar-writer duplication
- v2/internal/bap/selected_account_join_result.go: clean
- v2/internal/bap/selected_account_leave.go: clean
- v2/internal/bap/selected_account_leave_test.go: clean (one bounded real-time poll, documented)
- v2/internal/bap/selected_account_native_test.go: round-trip only
- v2/internal/bap/selected_account_publication.go: clean (complex; no concrete defect found)
- v2/internal/bap/selected_account_publication_test.go: implementation-coupled but valuable
- v2/internal/bap/selected_account_refresh.go: clean
- v2/internal/bap/selected_account_refresh_test.go: valuable
- v2/internal/bap/selected_account_sensor_admission.go: clean
- v2/internal/bap/selected_account_sensor_admission_test.go: hand-written header parser duplicates production
- v2/internal/bap/selected_account_telemetry.go: write-only HighWater; misplaced retire/status helpers (file name does not match content)
- v2/internal/bap/selected_account_withdrawal.go: clean
- v2/internal/bap/selected_account_withdrawal_test.go: clean; magic kinds 0x17/0x20
- v2/internal/bap/selected_history_delta.go: hand-coded field 11/2048 layout
- v2/internal/bap/selected_reference.go: test-only captured key and bit offset in production file; hand-coded encoder
- v2/internal/bap/selected_reference_decode.go: hand-coded decoder twin
- v2/internal/bap/selected_reference_test.go: hand-computed golden offsets
- v2/internal/bap/selected_schema.go: rewriteSchemaPath presence/counted-array issues
- v2/internal/bap/selected_sense_envelope_test.go: valuable
- v2/internal/bap/selected_sense_replay.go: clean
- v2/internal/bap/sense_status.go: clean
- v2/internal/bap/sensor_commands.go: clean (stringly-typed schema IDs)
- v2/internal/bap/sensor_idle_publication.go: clean
- v2/internal/bap/sensor_idle_publication_test.go: valuable
- v2/internal/bap/sensor_incident.go: clean (sensor-reference read duplicated inline in several files)
- v2/internal/bap/sensor_initialization.go: clean

---
<!-- files: v2/internal/bap/sensor_initialization_records.go .. v2/internal/bap/siege_of_the_warmind_population.go -->
# Chunk 15 findings

## Summary
- The sensor codecs (`sensor_*`, `service_select_request.go`, `settings.go`) are mostly typed and bounds-checked. Two record-framing parsers duplicate each other, though, and a few helpers exist only for tests.
- `server.go` (2364 lines) is the riskiest file. Its post-write error path runs failure rollbacks over receipts it has already committed, and its two "send and wait" helpers handle a dead writer differently. It also has several protocol gates that the code itself describes as workarounds (ack-gate count, Director 0x20 deferral), unnamed message IDs, Info-level logging of every frame, write-only/dead session fields, and a dead all-account debug broadcast API.
- The mission files (shadow_call, shadow_thief, shield_brothers, shrine_oryx, siege_of_the_warmind) reuse copy-pasted machinery found in 8 to 55 other mission files: per-mission `*Common` registry constants, `xxxCommand` helpers, door helpers, fixed-actor wrappers, per-group retire loops and deadline validation.
- Many of the tests are valuable because they use captures. However, three ~120-line native-replay harnesses are copied nearly verbatim, and some tests are vacuous, timing-based, or match error strings.

## Findings

### [BUG-MED] [BUG] writeMessages rolls back receipts it already committed when a post-write observer fails
- Location: v2/internal/bap/server.go:766-776 (deferred rollback), 857-884 (commit, then observers that can fail)
- Detail: After `io.Copy` succeeds, the code commits the receipts (`commitMissionMembershipWireRows`, `commitMissionJoinWireRows`, `finishSensorWrite(..., true)`, `commitSelectedAccountPublication`). It then calls `observeMissionGroupResponses(context.Background(), groupRows)`, which can return an error (e.g. `"invalid generated mission membership"`, mission_group_admission.go:222). When it does, the named `writeErr` is set and the deferred block runs `failMissionJoinWireRows`, `failSelectedAccountPublication` and `finishSensorWrite(receipt, false)` on receipts that were already committed:
  - `finishSensorWrite` decrements `p.queued` a second time (sensor_idle_publication.go:107) and stops the idle timer.
  - `failSelectedAccountPublication` resets `prepared.enqueued=false`.
  - `failMissionJoinWireRows` deletes the `epochReady` baseline that commit just established.
  - The writer then returns an error and the connection is torn down, even though the client received every byte.
- Evidence: `if err := s.observeMissionGroupResponses(context.Background(), groupRows); err != nil { return err }` at line 881, inside a function whose defer treats any non-nil `writeErr` as "nothing was written".
- Suggested fix: Once the transport write succeeds, observer errors must not flow into `writeErr`. Validate the membership rows before writing, or log/close explicitly without running the failure rollbacks. Use the session lifetime context instead of `context.Background()`.
- Confidence: confirmed (code path). The practical impact is limited because the writer exits afterwards.

### [BUG-MED] [BUG] enqueueSelectedAccountResponsesAndWait does not observe connection teardown; callers add 5s timeouts to compensate
- Location: v2/internal/bap/server.go:1693-1718; twin v2/internal/bap/server.go:896-913
- Detail: `enqueueBatchAndWait` waits on `ctx.Done()`, `s.connectionDone()` and `done`. `enqueueSelectedAccountResponsesAndWait` waits only on `ctx.Done()` and `done`. If the peer's writer exits after the batch was queued, the batch is never consumed and the call blocks until the caller's ctx ends. Cross-session publishers work around this:
  - tower_shared_state.go:349-361: "Bound acknowledgement waits even if that peer's writer has exited", using `context.WithTimeout(ctx, 5*time.Second)`.
  - The same 5s timeout appears in tower_entity_epoch.go:66, mission_group.go:401 and mission_group_world.go:446.
  - Any future caller that passes a long-lived or detached ctx will hang.
- Suggested fix: Add `case <-s.connectionDone(): return net.ErrClosed` to the select, as `enqueueBatchAndWait` does. The 5s timeouts can then become plain backstops.
- Confidence: likely

### [BUG-LOW] [BUG] DispatchAccountEvent scopes by authenticatedAccountID only, so locally bound sessions never receive API syncs
- Location: v2/internal/bap/server.go:2339-2355
- Detail: The filter is `s.authenticatedAccountID == account`. Sessions admitted through `LocalAccountBindings`, or without `RequireAuthentication`, have an empty `authenticatedAccountID` and set only `metricsAccountID` (server.go:594). Elsewhere the code uses `registryAccountID()` (account_projection.go:5), which falls back to `metricsAccountID`. As a result, destinyapi `sync()` (destinyapi/server.go:394) silently reports 0 sessions for local-harness clients. This may be intentional, but it is inconsistent with the rest of the registry.
- Suggested fix: Use `registryAccountID()` and make that choice explicit, or document that API sync requires authenticated BAP.
- Confidence: possible

### [HIGH] [DUPLICATION] Per-mission boilerplate copied across 8–55 mission files
- Locations (this chunk → twins):
  - Registry constants: shadow_call.go:14 `shadowCallCommon = 0x4786c0e0`, siege_of_the_warmind.go:11, shrine_oryx.go:10. The same value is defined as a separate constant in ~55 files (last_array.go:11, winters_run.go:13, ...). `0xf29221f5` is defined 6 times (shadow_thief.go:15, shield_brothers.go:13, sunless_cell.go:13, fallen_saber_population.go:6, nexus.go:14, undying_mind.go:14).
  - `func xxxCommand(registry uint32, name string, family int, state missionSensorState) storySensorCommand` is identical in shadow_thief.go:121, shield_brothers.go:135, winters_run.go:130, echo_chamber.go:149, winters_run_taken.go:127, fallen_saber.go:212, sunless_cell.go:176 and last_rites.go:132.
  - Door helpers:
    - The `target := float32(0); if open {target = 1}; DeviceTargets: {objectDeviceMotionChannel, target}` door-motion helper appears 12 times: shadow_thief.go:138, siege_of_the_warmind.go:116, last_array.go:147, winters_run.go:155, queens_ransom.go:288, ...
    - The initial-door literal `ObjectArgumentFields{Channel0Revision:1, Channel0Target:1, Channel2Revision:1}` appears 16 times: shadow_thief.go:132, siege_of_the_warmind.go:109, summoning_pits.go:120, nexus.go:138, ...
  - Fixed-actor wrapper. The pattern `destinationPackageScene → missionSquadMembers → missionSquadCommands{FixedActors: [...]}` appears in 32 copies, including shadow_thief_population.go:79, shield_brothers_population.go:33, shrine_oryx_population.go:19, siege_of_the_warmind_population.go:79, echo_chamber_population.go:134, regicide_population.go:103 and cerberus_vae_iii_population.go:112. Each has its own near-identical `xxxFixedActor` struct (shadowFixedActor, shrineOryxFixedActor, ...).
  - Per-group retire loop `one.Groups = []missionEncounterGroup{group}; missionEncounterCommands(..., cleared[group.Name])`: 18 copies, including shrine_oryx_population.go:60, siege_of_the_warmind_population.go:59, shadow_call_population.go:17, ruling_house_population.go:69 and queens_ransom_population.go:47.
  - JS-safe-integer deadline validation `at <= 0 || at > 9007199254740991 || math.Trunc(at) != at`: shadow_call.go:118 and :174, plus wolves_gambit.go, fallen_saber.go, dread_patrol.go, devils_lair_approach.go, echo_chamber_window.go, mission_objective_timer_publication.go and authored_strike_carry_recovery.go.
- Suggested fix:
  - Shared named registry constants (`commonRegistry4786 = 0x4786c0e0` with an explanation of what it is).
  - One `missionCommand(...)` helper.
  - `objectDoorInitial()` and `objectDoorMotion(registry, name, open)`.
  - A shared `missionFixedActor` struct plus `fixedActorCommands(catalog, actor, enabled, restart)`.
  - `encounterCohortCommands(catalog, encounter, cleared func(name) bool)`.
  - `snapshotUnixMilli(v any) (int64, bool)`.
- Confidence: confirmed (grep counts)

### [HIGH] [WORKAROUND] Two-request "ack gate" before session resource publication
- Location: v2/internal/bap/server.go:1369-1408 (`markAckGateResourcesPending`, `noteGeneratedAckGate`), called from handleBootstrapResourceGate:1173
- Detail: The comment says: "retains the historical two-request publication gate... this count does not yet track their identity or duplicates. Native readiness semantics remain unrecovered". Any two C0c subscription requests (including malformed ones, or ones for unrelated parents, since the gate is counted before `ParseResourceSubscriptionRequest`) release `sessionResourceMessages`. TestStreamingSessionFakeClientFlow (server_integration_test.go:197-212) locks this in as expected behaviour. Lines 1390-1393 also contain a redundant `if ready`.
- Root-cause question: What client state is actually being waited for? Captures packets.go:66-69 list kinds 4/0/2 per account. A capture-based gate on the specific (kind, key) set would settle it.
- Confidence: confirmed

### [HIGH] [WORKAROUND] Director 0x20/0x0068 deferral until client config 0x12
- Location: v2/internal/bap/server.go:1410-1497, 1429-1451, 1533-1544
- Detail: Announcement 0x20 and generated 0x0068 are held in `pendingDirectorStatus20`/`pendingDirector0068` and flushed in one batch when 0x12 arrives. The comment admits: "the native reason for this deferral remains unresolved and a replacement must also tolerate segmented delivery". `markDirectorSelection` (1536-1539) adds: "arming post-selection resources for those sends the launch resources too early and the client rejects the transition". There is also no timeout. If 0x12 never arrives, the 0x20 response is never sent.
- Root-cause question: Which client state machine consumes 0x20 versus the resource clock? A capture of the ordering on retail (June16/July28) together with RE of the 0x20 handler would settle it.
- Confidence: confirmed

### [MED] [WORKAROUND] Shadow Call scheduler uses 1-second polling retries
- Location: v2/internal/bap/shadow_call.go:142-171
- Detail:
  - The "failed" phase re-arms the checkpoint and, if that does not take, schedules `shadow-timeout/.../recovery` every 1s indefinitely: "must not leave an expired race permanently stranded. Retry its same durable failure."
  - The "waiting" phase polls every 1s until `a.checkpoint.state.step >= 7`: "client's reset may still be finishing".
  - Neither loop is bounded or logged after the first failure (`slog.Warn` fires on every iteration).
  - `step < 7` is a magic checkpoint step number.
- Suggested fix: Drive the start off a checkpoint-completed callback/event instead of polling, and bound the arm retry.
- Confidence: confirmed

### [MED] [INCOMPLETE] quest_progression_bundle ignores marker and sequence, but the debug API reports them as dispatched
- Location: v2/internal/bap/server.go:2284-2325; producer v2/internal/debugapi/server.go:2173-2184
- Detail: `pushQuestProgressionBundle` takes an anonymous struct with `Marker` and `Sequence` and uses only `SkipCompanionState`. The resource sequence always comes from `ownedResourceMessages`. debugapi sends `"sequence": dispatchSequence` and returns `dispatch["sequence"] = dispatchSequenceValue` to the caller, implying it was honoured. TestAdminQuestProgressionPublishesOwnedWorldAndInventory (server_integration_test.go:404-444) passes `"sequence":263` and sets `nextResourceSequence: 0x107` (=263), so the assertion `Sequence == 0x107` passes by coincidence.
- Suggested fix: Drop the fields from both sides, or implement them. Fix the test so the payload sequence differs from the session sequence.
- Confidence: confirmed

### [MED] [INCOMPLETE] Dead registry debug API and debug event branches
- Location:
  - v2/internal/bap/server.go:358-366 (`Registry.Sessions`)
  - server.go:411-427 (`Registry.DispatchDebugEvent`)
  - server.go:2265 (`"equipment_sync"`), 2269-2276 (`"inventory_resource_constructed"`), 2294-2300 (`"grant_item","equip_item","move_item"`)
- Detail:
  - The only production `debugapi.Dispatcher` is `destinyapi.accountDispatcher` (destinyapi/sandbox.go:12-27). It returns nil sessions, routes through `DispatchAccountEvent`, and rewrites grant/equip/move to `api_inventory_sync` before they reach bap.
  - `Registry.DispatchDebugEvent` (a broadcast to every session of every account when `SessionID==""`) and `Registry.Sessions` (which exposes `ServiceTokenHex`) have no production caller.
  - `"equipment_sync"` and `"inventory_resource_constructed"` have no producer anywhere.
  - The dead broadcast is a footgun if anyone wires it up again.
- Suggested fix: Delete them, or move them behind test-only helpers.
- Confidence: confirmed (grep)

### [MED] [INCOMPLETE] Write-only, never-written and dead Session fields and branches
- Location: v2/internal/bap/server.go
- Detail:
  - Write-only fields: `restorationSelected` (set at 1828, never read), `towerSelected` (1829), `createdCharacterID` (1514, reset in character_change.go:87, never read). `pendingCreateRoster` is set and consumed, but the result of `consumePendingCreateRoster()` is ignored at 1264, so the flag has no effect.
  - Never-written field: `selectedAccountLatePollStatus` (read only into `SessionInfo.LatePollStatus`, line 732; always false).
  - Dead branches:
    - 593 `if err == nil {` is always true, because err was checked at 579 and 585.
    - 615 `else if account, _, err := s.selectedAccount(ctx); err == nil` is unreachable, because `selectedAccount` returns `sql.ErrConnDone` when `Store == nil`.
    - 1811 `if len(payload) == 0` is always true there.
    - 2111 `if seed == 0` follows `seed = max(seed, 1)`.
    - 1849 has an empty `default:`.
  - Duplicate parse: `ParseSelectCharacterRequest` is parsed twice (1231 and 1246).
  - Unused parameters: `handleCreateFlowGenerated(..., _ int, ...)`; `shadowCallLifetime(_ int32)` (shadow_call.go:24).
  - `SessionInfo.ActivityRole` is populated from `restorationSocket`, a legacy name from the first mission.
- Suggested fix: Delete the dead fields and branches. Rename `restorationSocket` to something like `activitySocket`.
- Confidence: confirmed (grep)

### [MED] [ARTIFACT] Info-level logging of every BAP frame, plus inventory payload hashes
- Location:
  - v2/internal/bap/server.go:871-877 ("v2 bap message sent", once per outbound message)
  - 1012-1017 (every clear message), 1077-1082 (every encrypted message)
  - 1239-1243 (package-use request with key and tail)
  - 2249-2258 (every inventory push, with sha256 and a per-child summary list)
- Detail: These read like capture-debugging traces left at `slog.Info`. Sensor/heartbeat traffic is high frequency. The `FrameTracer` already records frames when it is enabled.
- Suggested fix: Lower them to Debug, or gate them on the Tracer.
- Confidence: confirmed

### [MED] [INCOMPLETE] Unnamed protocol IDs in the server dispatch
- Location: v2/internal/bap/server.go:1135-1148 (`0x0c`, `0x0d`, `0x0e`, `0x0f`, `0x12`, `0x13`, `0x79`, `0x7a`), 1271/1284/1348/1441 (generated token `0x0068`/`0x0069`), 1668 (`RowKind == 2`), 1724 (`RowKind: 0x05`)
- Detail: packets.go:15-45 names most message IDs but not these, even though packets.go:63 documents C0c/C0e as the resource subscribe/unsubscribe pair. Tests use the same raw numbers.
- Suggested fix: Add `MsgResourceSubscribe/Status`, `MsgResourceUnsubscribe/Status`, `MsgClientConfig/Response`, `GeneratedTokenDirector0068`, etc. Use the existing `SASensorAuthUpdate` constant for 0x05.
- Confidence: confirmed

### [MED] [DUPLICATION] Two sensor-record framing parsers; one lives in production code but is used only by tests
- Location: v2/internal/bap/package_scene_catalog.go:323-347 (`readInitialSensorRecords`) vs v2/internal/bap/sensor_initialization_records.go:29-73 (`parseSensorInitializationRecords`/`readSensorRecords`)
- Detail: Both parse the same S05 stream (8-bit epoch, ownership flag, 32-bit sequence, start bit, records). The legacy version skips the header fields, returns a map (losing order), and rejects inline ownership. It has no production caller and is used in ~30 test files. sensor_initialization_records_test.go:61-64 even asserts that the duplicate keeps rejecting inline ownership ("legacy ownership-free reader changed contract"). `filterSensorRecordKeys` (sensor_records.go:8) is also test-only. A third hand-rolled copy appears in TestMissionResultsRetainControllerTransitionWithoutCapturedClock (sensor_records_test.go:62-80), which uses a hard-coded `r.u(42)` header skip. mission_publication_stages.go:276 likewise reads the stream-start bit at fixed `bitAt(s.body, 41)`.
- Suggested fix: Replace the test uses with `parseSensorInitializationRecords` plus a small `records.byKey()` helper, and delete `readInitialSensorRecords`. Use `HeaderBits` instead of the 41/42 constants.
- Confidence: confirmed

### [MED] [ARTIFACT] Hard-coded loopback activity endpoint fallback
- Location: v2/internal/bap/server.go:1896 `endpoint := "127.0.0.1:30001"`
- Detail: This is the local-harness default from CLAUDE.md. In a deployment that forgets `-activity`, clients are silently handed a loopback address.
- Suggested fix: Require `ActivityEndpoint`, or fail the handoff with an error.
- Confidence: confirmed

### [MED] [INCOMPLETE] Registry hashes given as hex string literals, and unnamed registries
- Location:
  - shadow_thief.go:166 `controller.Key == "c33d6bb8"` (duplicates `shadowMission`)
  - shrine_oryx.go:130 `sensor.Key == "502ef694" || "fea07b4b" || "879f48fa"` (duplicates `shrineOryxGatehouse`, `shrineOryxWisdom` and `shrineOryxReactor`)
  - shadow_call.go:83 `0xbe7daf71` and siege_of_the_warmind.go:129 `0xef78ad7a` (unnamed registries in the baseline list)
  - shadow_call.go:22 `ActivityType: 2881466965` (raw, while director_selection.go:53-61 names the other types)
- Suggested fix: Compare with `fmt.Sprintf("%08x", const)` or add a typed key helper, name the two registries, and add a `directorActivityTypeQuest`-style constant.
- Confidence: confirmed

### [LOW] [BUG] shrine core reconciliation reads cache.pending after releasing Session.mu
- Location: v2/internal/bap/shrine_oryx_core_observation.go:236-242
- Detail: `s.mu.Unlock()` is followed by `fmt.Sprintf(..., cache.pending.Sequence)`. `cache.pending` is otherwise mutated only under `s.mu` (lines 146-196, 248). Today both writers run on the same input path (activity.go:266 and story_generation.go:200), so this is not reachable concurrently. It is still a latent nil-deref/race if reconciliation is ever scheduled elsewhere.
- Suggested fix: Copy `cache.pending.Sequence` (and the record) into locals before unlocking.
- Confidence: possible

### [LOW] [BUG] Variant bounds disagree between the sensor codecs
- Location: sensor_initialization_records.go:45 and :154 (`Variant > 125` rejected) vs sensor_object_initialization.go:136 (`ref.Variant > 126` rejected, so 126 is accepted)
- Detail: Wire value 127 (variant 126) is rejected as a record key but accepted as an object reference. sensor_records_test.go:98 calls 127 an "unknown family". Either 126 is a valid variant everywhere or nowhere.
- Confidence: possible

### [LOW] [INCOMPLETE] Positional coupling and unkeyed literals in mission tables
- Location:
  - shadow_thief.go:231 `shadowThiefDoors[:5]`, :244 `shadowFixedActors[0]`, :277 `shadowFixedActors[len-1]`
  - shrine_oryx_population.go:15-16: a 9-field positional `shrineOryxFixedActor` literal
  - Unkeyed `missionEncounter{12, shieldHold, "...", ...}` in shadow_thief_population.go, shield_brothers_population.go, shrine_oryx_population.go and siege_of_the_warmind_population.go
- Detail: Reordering a slice silently changes which doors open or which actor is retired. shadow_call_population.go uses keyed fields; the others do not.
- Confidence: confirmed

### [LOW] [BYTESTREAM] settings appearance patch hard-codes schema field counts
- Location: v2/internal/bap/settings.go:119-137 (`appearanceBody(18)`, `appearanceBody(5)`, bit index 2 = appearance), :16 (`field == 5`), :67 (`len > 1092`), :150 (`seq<<4` for the generated sequence, unlike `nextGeneratedSequence`)
- Suggested fix: Derive the field counts from `selectedSchemas[...]`, name field 5 and the 1092 limit, and explain the `seq<<4` convention or switch to `nextGeneratedSequence()`.
- Confidence: likely

### [LOW] [DUPLICATION] Shrine of Oryx borrows the Dreadnaught terminal predicate
- Location: shrine_oryx_core_terminal.go:123 `theDreadnaughtBareObjectTerminal(incident, report)`
- Detail: A cross-mission dependency on a mission-named function. The predicate should be a shared, neutrally named classifier.
- Confidence: confirmed

### [LOW] [ARTIFACT] Comments cite capture paths that are not tracked
- Location: shadow_thief_doors.go:9 (`captures/rpcs3/analysis/20261010-shadow-depot-overlap/...`, which is untracked; the tracked copy is under `testdata/research/...`), shrine_oryx_core_witness_test.go:14 (`captures/ps3/analysis/20261013-shrine-oryx-native-core-blocker/`, untracked)
- Suggested fix: Point the comments at the tracked `testdata/research/...` copy, or commit the captures.
- Confidence: confirmed (`git status`: `??`)

## Tests
- Low-value or implementation-coupled tests:
  - server_integration_test.go:778-867. The four `Test{World,Moon,Mars,CosmodromePatrol}MissionSelection...ServiceLocator` tests are near-duplicates and vacuous. `serviceSelectLocator` never reads the selection flags, so each only checks `"ad-astra@activity-2@tiger.service"`, which TestServiceLocatorUsesLiveConnectionIdentityAndExplicitOverride (1078) already covers. Delete.
  - server_integration_test.go:404-444. The sequence passes by coincidence (see the MED finding). Rewrite.
  - server_integration_test.go:67-316 (TestStreamingSessionFakeClientFlow). Valuable as an end-to-end smoke test. It does, however, assert self-generated golden bytes (`00c80880f8f8dbef9095261000`, Director head `00c8080410b42422`, length 181), and it encodes the ack-gate/0x20 deferral workaround as required ordering. Keep, but split it and limit the golden values to capture-derived ones.
  - server_integration_test.go:704-719. A golden status built from the same encoder. Low value.
  - shadow_call_test.go:61-107 (TestShadowCallRetryClockWaitsForCheckpointLoadCompletion). Flaky by construction: a `time.Sleep(50ms)` negative check followed by a 1s busy-poll. Rewrite with an injectable clock/scheduler.
  - shrine_oryx_core_terminal_test.go:104-123 (`shrineOryxCoreHandlerInput`). Swallows production errors by `err.Error()` string match. That includes "mission progression world level baseline unavailable" in the success scenario, so the "actual ordered" happy path actually errors in the handler. Fix the fixture so it does not error, and drop the string matching.
  - shrine_oryx_test.go:398. Tautological: it checks that `group.Counts` equals the constant it was read from.
  - shrine_oryx_test.go:36-40 and shadow_call_test.go:30. Partly assert constants against themselves (ActivityIndex 179, checksum 0x170aa185, level 9).
  - sensor_initialization_test.go:138-155. Re-tests the `wire/8` formula.
  - sensor_initialization_test.go:8-39. Exact roster counts are a change detector on package data.
  - sensor_records_test.go:44-85. Misplaced (it is a results-controller test), and it hand-parses the stream.
  - Duplicated harness, ~120 near-identical lines each: shadow_thief_walker_projection_test.go:20-131, shadow_thief_depot_test.go:23-154 and shield_brothers_tank_native_test.go:20-141. All three repeat DB open, the `UPDATE characters SET runtime_key_hex` SQL poke, main/primary session construction, the ack-drain goroutines and the Project wrapper. Extract `newNativeStrikeReplayTrial(t, policy, mapIndex, catalog)`.
  - The ack-drain goroutine `case batch := <-session.outbound: batch.done <- nil` is copied 55 times across bap tests and should be a test helper.
  - shrine_oryx_test.go:228-298 duplicates `newShrineCoreWitnessTrial` (shrine_oryx_core_witness_test.go:40-122) line for line. Reuse it.
  - The per-mission "every effect resolves" smoke tests (TestShadowThiefAuthoredProjectionAndCheckpoints, TestShieldBrothersPoliciesResolveAgainstAuthoredResources, TestShadowCallSourceBindingsAndBossPopulation, plus ~14 similar ones) could be one table-driven test over all specs.
  - `shrineOryxRegisterForTest` mutates the package-global `activityDefinitions` map, and `newShrineColdCoreTrial` (shrine_oryx_core_observation_test.go:29-34) edits the registered definition. This rules out `t.Parallel()` and couples the tests through global state.
  - shrine_oryx_core_witness_test.go:16-31 embeds a 726-byte capture as a Go hex constant instead of a testdata file.
- Valuable tests:
  - Capture- or descriptor-backed codec tests: TestObjectCaptureArgumentMatchesIndependentNativeDescriptor, TestTypedObjectArgumentsMatchNativeAuthority, TestLocalSceneReplacementPreservesNativeOwnershipAndRecordOrder, TestInitialRecordParserRejectsMalformedFraming, TestServiceSelectDecodesDirectorIntent and TestServiceSelectHardwareCheckpoint.
  - Behaviour tests: TestSettingsAppearanceRequiresInstalledCharacter, TestShadowPhysicalGateAliasesMatchIndependentPlacements and TestShadowWalkerNativeTerminalClassAndOrdering.
  - Capture-driven negative/lifetime tables: TestShadowWalkerNativeDestructionLifetimeGuards, TestShrineOryxColdCoreInvalidation and TestShrineOryxCoreTerminalThroughNormalHandler.
  - Retry/duplicate replay: the publication_retry variants of the native replay tests.
  - Checkpoint coverage: TestShadowCallCheckpointCapturedFirstReload (capture-driven, but asserts internal `checkpoint.state.step == 6` and `player.sequence`) and TestShieldBrothersHoldCheckpointRestoresEarnedTravel.
- Missing behaviour coverage:
  - `writeMessages` failing after the transport write (the double-rollback bug).
  - `enqueueSelectedAccountResponsesAndWait` with a dead writer.
  - `handleAdmittedConn` authentication rejection and the `RequireAuthentication` + `LocalAccountBindings` conflict (which closes every connection silently).
  - `DispatchAccountEvent` scoping for local-bound sessions.
  - `settingsHelmetMode` with an unsupported mode.
  - The Director 0x20 deferral when 0x12 never arrives.

## Files reviewed
- v2/internal/bap/sensor_initialization_records.go: 2 findings (parser duplication, variant bound)
- v2/internal/bap/sensor_initialization_records_test.go: valuable; it also preserves the duplicate parser's contract
- v2/internal/bap/sensor_initialization_test.go: mostly fine; 2 low-value tests
- v2/internal/bap/sensor_object_initialization.go: clean (variant bound only)
- v2/internal/bap/sensor_object_initialization_test.go: valuable
- v2/internal/bap/sensor_records.go: `filterSensorRecordKeys` is test-only
- v2/internal/bap/sensor_records_test.go: 1 misplaced/hand-parsing test
- v2/internal/bap/sensor_stream_header.go: clean
- v2/internal/bap/server.go: 12 findings (2 BUG-MED, 1 BUG-LOW, workarounds, dead code, logging, magic IDs)
- v2/internal/bap/server_integration_test.go: 4 vacuous tests, 1 coincidental pass, golden bytes
- v2/internal/bap/service_select_request.go: clean
- v2/internal/bap/service_select_request_test.go: valuable
- v2/internal/bap/settings.go: 1 low finding (magic field counts)
- v2/internal/bap/settings_test.go: valuable
- v2/internal/bap/shadow_call.go: polling workaround, raw activity type, unnamed registry, duplicated deadline parse
- v2/internal/bap/shadow_call_checkpoint_native_test.go: valuable but internal-state coupled
- v2/internal/bap/shadow_call_population.go: duplication (per-group loop)
- v2/internal/bap/shadow_call_test.go: 1 sleep-based test
- v2/internal/bap/shadow_thief.go: duplication, string-literal key, positional indexing
- v2/internal/bap/shadow_thief_depot_test.go: duplicated harness
- v2/internal/bap/shadow_thief_doors.go: comment cites an untracked path
- v2/internal/bap/shadow_thief_doors_test.go: valuable
- v2/internal/bap/shadow_thief_population.go: duplication (fixed actor), unkeyed literals
- v2/internal/bap/shadow_thief_test.go: generic smoke; fine
- v2/internal/bap/shadow_thief_walker_native_test.go: valuable
- v2/internal/bap/shadow_thief_walker_projection_test.go: duplicated harness
- v2/internal/bap/shield_brothers.go: duplication (Common constant, Command helper)
- v2/internal/bap/shield_brothers_checkpoint_test.go: valuable
- v2/internal/bap/shield_brothers_population.go: duplication (fixed actor), magic indices
- v2/internal/bap/shield_brothers_tank_native_test.go: duplicated harness
- v2/internal/bap/shield_brothers_test.go: smoke plus useful retreat/joint tests
- v2/internal/bap/shrine_oryx.go: string-literal keys, duplication
- v2/internal/bap/shrine_oryx_cold_reentry_test.go: valuable
- v2/internal/bap/shrine_oryx_core_observation.go: 1 low (read after unlock)
- v2/internal/bap/shrine_oryx_core_observation_test.go: valuable; mutates a global definition
- v2/internal/bap/shrine_oryx_core_terminal.go: cross-mission predicate reuse
- v2/internal/bap/shrine_oryx_core_terminal_test.go: error-string swallowing helper
- v2/internal/bap/shrine_oryx_core_witness_test.go: embedded hex capture; untracked provenance path
- v2/internal/bap/shrine_oryx_population.go: duplication, positional literal
- v2/internal/bap/shrine_oryx_test.go: duplicated trial setup, tautological assertion
- v2/internal/bap/siege_of_the_warmind.go: duplication (door helpers), unnamed registry
- v2/internal/bap/siege_of_the_warmind_population.go: duplication (fixed actor, per-group loop)

---
<!-- files: v2/internal/bap/siege_of_the_warmind_test.go .. v2/internal/bap/story_generation_test.go -->
# Chunk 16 findings

## Summary
Mostly mission-policy, story-delivery and sensor-codec code. The worst problem is `story_effect_commands.go`: about 3,300 lines of
replay constants transcribed from captures for Restoration, Dark Within and Warmind (positions, object tokens, channel revisions,
repeated same-sensor writes), and only a handful of its effects are checked against the capture. Per-mission machinery is copied
heavily (Silent Fang, Queen's Ransom, Ruling House population and scene-map helpers, the `route-%d` scene loop in about 40 files,
48 private copies of the 0x4786c0e0 common registry, and Speaker/Awoken). Squad and world-metadata authority is written by hand
bit by bit, even though `internal/bapwire.SchemaRecord`, a schema-driven encoder, already exists and is used as the test oracle.
The delivery and receipt machinery (`story_delivery.go`) looks careful. Its tests are among the strongest in the package. One
likely data-model bug: item level has two sources of truth. There are also some fragile spots in `bindStoryWorld`.

## Findings

### [BUG-MED] [BUG] Item level has two sources of truth; runtime item state can disagree with the world build
- Location: v2/internal/bap/stored_inventory.go:30-31, :46-55; v2/internal/bap/stored_metadata.go:122; v2/internal/db/store.go:1111, :1176-1186
- Detail: `loadRuntimeItemStates` first sets `state.Talents.ItemLevel = i.PowerLevel` (items table). It then overwrites the whole
  `Talents` with the persisted `item_talent_state` JSON (`s.Talents = t.State`), which has its own `ItemLevel`.
  `projectStoredWorldMetadata` builds weapon stats from `item.PowerLevel` (stored_metadata.go:122). In the DB, a re-grant of an
  existing key with the same kind updates `items.power_level` (store.go:1111, `power_level = excluded.power_level`). The talent
  row uses `ON CONFLICT(item_id) DO NOTHING` when the kind is unchanged (store.go:1182), so its `ItemLevel` keeps the old value.
- Failure scenario: an item is re-granted or upgraded at a new power level through `GrantItem`'s upsert. The 0x80801732
  runtime item state then reports the old level (taken from the talent JSON), while the world character build reports
  Attack and other stats for the new `PowerLevel`.
- Suggested fix: keep one owner of item level. Either derive `Talents.ItemLevel` from `items.power_level` after merging the
  talents (move line 31 after the talent loop), or update the talent JSON whenever `power_level` changes.
- Confidence: possible. Code paths confirmed; I did not confirm a live caller that re-grants with a different level.

### [BUG-MED] [BUG] `bindStoryWorld` calls `bindExpiredCheckpointAuxiliary` twice for the same socket
- Location: v2/internal/bap/story_generation.go:415-428 and :450-465; v2/internal/bap/checkpoint_auxiliary_expiry.go:112-183
- Detail: when `role == 0`, the loop calls `bindExpiredCheckpointAuxiliary(a, previous, core, socket, ...)`. On
  `replaced == true` it sets `role = socket`, breaks, and falls through to line 450. There `previous := a.sockets[role-1]`
  is still the same closed session, because the helper never updates `a.sockets` or removes the expiry. So line 455 calls
  the helper again with identical arguments. The second call re-runs every lease, primary and wire check, sets
  `core.PeerWithdrawn` again and overwrites `c.auxiliaryReloads[s]`. The result of the first call is effectively discarded.
- Risk: today this is idempotent only because nothing changes between the calls. A change to the helper that makes it
  non-idempotent would break this path, for example consuming the expiry or allocating a reload serial. The first call's
  `replaced` result has no independent meaning.
- Suggested fix: after a successful first bind, assign the socket and return directly, as the line 459-464 branch does.
  Alternatively, have the loop only choose `role` and leave the bind to the single site at line 455.
- Confidence: confirmed (the double call); the impact is latent.

### [HIGH] [ARTIFACT/BYTESTREAM] `story_effect_commands.go` is a 3,300-line transcribed capture replay
- Location: v2/internal/bap/story_effect_commands.go:7-3300 (single `switch effect` returning literal `[]storySensorCommand`)
- Detail: effects for `restoration`, `dark-within` and `warmind` are hand-expanded literals that read like a pretty-printed
  `%#v` dump (one field per line, `fmt.Errorf("unknown story effect %q",\n effect)`). The literals contain:
  - Exact capture positions to 16 digits, for example `Position: [3]float32{-259.1518249511719, -828.9091796875, 8.088644981384277}` (line 114). There are 16 waypoint positions in total.
  - Object tokens from the run, such as `PlayerTokens: resourcePointer([]uint32{0x6607d3fa})` and `0xde0933db`, `0x243999a0`, `0xc9a2ca78`, `0x9df3a02e`.
  - Device channel revisions copied from consecutive frames, such as `Channel2Revision: 1/2/3`.
  - Several writes to the same sensor in one effect, which suggests separate capture frames were collapsed:
    - `lifetime` twice, with different `Parameters`, in `activity.player-ready/warmind` (lines 81-98 and 141-160).
    - `hard_wipe_globals` twice in `objective.activate/restoration_warp_drive`.
    - `obj_placement_m0_5_o2._object` twice (Channel2Revision 1, then 2) in `objective.complete/restoration_network`.
    - `lifetime` Countdown twice (PhaseIndex 2, then 3) in `results.prepare/restoration`.
  - A partial actor roster in `dark_enter_hive`: thrall1-5 and thrall7, with no thrall6.
  - `0x811c9dc5` written out 46 times instead of `EmptyDefinitionHash`, and the full `ActivityLifetimeState` literal repeated about 20 times.
- The header comment says live state supplies identities, clocks, generations, spawn seeds, statistics and rewards. That is
  true, but the remaining replay data still breaks the repo rule to prefer state-derived behavior over replay constants.
  Newer missions (Silent Fang, Siege, Nexus) use `authoredStrikeSpec`, game scripts and source-backed population tables.
- Validation is thin. Only about 8 effects are compared bit for bit with the capture (mission_policy_fixture_test.go:43-110).
  `storyObjectiveRows` (story_capture_evidence_test.go:10-190) lists capture rows for about 60 effects, but only
  `dark_enter_hive` and `scene/warmind_shore` rows are ever asserted.
- Suggested fix: move these three legacy missions onto `authoredStrikeSpec`-style policy with named builders: a lifetime
  builder (`initialActivityLifetimeState`), sequence start, objective waypoint, and a device-open merge that carries revisions
  from authority. At minimum, add a table-driven test that compares every effect in `storyObjectiveRows` to its capture rows,
  and replace the literal hashes with named constants.
- Confidence: confirmed.

### [HIGH] [DUPLICATION] Per-mission population, scene-map and spec machinery is copied per file
- Location (Silent Fang owns the cited copies):
  - `silentFangPopulation` at v2/internal/bap/silent_fang_population.go:44-66 is nearly identical to `queensRansomPopulation` (queens_ransom_population.go:33-55) and `rulingHousePopulation` (ruling_house_population.go:46-77). All three do: find by ID → `snapshot["clearedGroups"]` → one `missionEncounterCommands` call per group → append.
  - `silentFangSceneMap` at silent_fang.go:187-204 has twins: `rulingHouseSceneMap` (ruling_house.go:153), `blackGardenSceneMap`, `buriedCitySceneMap`, `gardensSpireSceneMap`, `risingTideSceneMap`, `lostToLightSceneMap`, `scourgeSceneMap` and `gateLordSceneMap`.
  - The `silentFangSpec` loop `for m := 0; m < 22; m++ { id := fmt.Sprintf("route-%d", m) ... players[0] binding ... }` (silent_fang.go:68-97) is repeated in about 40 files: ruling_house.go:71, queens_ransom.go:71, siege_of_the_warmind.go:66, sword_crota.go:63, and others.
  - `silentFangCommon`/`speakerCommon` = 0x4786c0e0 is one of 48 per-mission constants with that value (e.g. last_array.go:11, summoning_pits.go:12, winters_run.go:13, the_dreadnaught.go:11, siege_of_the_warmind.go:11). Repo-wide, 0x4786c0e0 appears 190 times in non-test code.
- Detail: the copies have already drifted. `silentFangSceneMap` uses `Sscanf("route-%d")`, which accepts trailing garbage
  (`"route-3x"` gives 3), while `rulingHouseSceneMap` checks the round trip (`name == fmt.Sprintf("route-%d", index)`).
  `rulingHousePopulation` adds a scene fence and special-case retire flags that the others lack.
- Suggested fix: add a shared `missionEncounterTable` with `Population(id, snapshot)` and an optional retire override, a
  shared `routeSceneMap(snapshot, named map[string]int32, bubbleCount)`, a spec helper that generates route scenes with
  per-index extra bindings, and one named `commonRegistry` constant.
- Confidence: confirmed by grep.

### [MED] [DUPLICATION] Speaker duplicates Awoken's cinematic-only activity scaffold
- Location: v2/internal/bap/speaker.go:23-132 vs v2/internal/bap/awoken.go:~20-130
- Detail: the definition (`adapter.CombatInput, adapter.PrepareResults = false, false`, cinematic list, the same four
  `InitialVariables`) and the lifetime builder (`speakerLifetime` vs `awokenLifetime`) are the same shape, including the
  phase-8 branch that sets `Unknown01 = 0`, `PhaseHash = EmptyDefinitionHash`, `MapBubble = -1`. So are the Initial
  function (idle `CinematicSensorState` per movie scene), the postgame-only Effects, and the JS script shape. Lifetime phase
  8 has no shared name: `ActivityLifetimePhase(8)` is a raw literal in speaker.go:63,91, awoken.go:66,100 and
  city_publication.go:186, while hero_return.go:17 defines a private `heroReturnPostgame`.
- Suggested fix: a `cinematicActivitySpec{Movies, PostgamePhaseIndex, ...}` helper, and an `ActivityLifetimePostgame`
  constant in activity_admission_state.go next to the other phase constants.
- Confidence: confirmed.

### [MED] [BYTESTREAM/DUPLICATION] Hand-rolled schema writers duplicate the `bapwire.SchemaRecord` encoder
- Location: v2/internal/bap/squad_sensor_state.go:38-156 (`SquadSensorState.write`, `SquadMemberSelection.write`); v2/internal/bap/stored_metadata.go:56-71, :125-185
- Detail: both files hand-sequence presence bits, widths and biases for native schemas 0x8080071e and 0x808017fd/build.
  stored_metadata.go has `for range 3 { WriteBit(false) }` and `for range 12 { WriteBit(false) }` positional runs, plus a
  16-iteration loop with `field == 4 || field == 9 || field >= 12` presence logic. `internal/bapwire/schema.go`
  (`SchemaRecord`/`SchemaFields`/`SchemaArray`, driven by the same `schema.json` as `selectedSchemas`) already encodes
  presence, width, nesting and arrays. squad_member_selection_test.go:19-22 and squad_sense_collision_test.go:37-49 already
  use it as the oracle for these exact schemas. Field meanings stay as `Unknown4C/Unknown58/...` either way, but the writer
  would no longer hard-code widths that already live in the schema metadata.
- Suggested fix: build `bapwire.SchemaFields` from the typed struct and call `SchemaRecord.WriteTo`. Keep the typed struct
  and its validation.
- Confidence: confirmed.

### [MED] [INCOMPLETE] `stored_metadata.go` has dead switch arms and a production-unused mode flag
- Location: v2/internal/bap/stored_metadata.go:15-31, :51-55
- Detail: `writeStoredSelectedMetadata(w, field, ...) bool` has one caller, `resource_state.go:135`, which always passes
  `field=17` and ignores the bool. The `case 4, 9, 10, 13, 14, 15, 16` arm and the `false` return are dead.
  `projectStoredWorldMetadata(..., complete ...bool)` uses a variadic bool as a mode switch. Both production callers
  (resource_state.go:433, api_inventory.go:171) pass `true` (insert mode via `setSchemaPath`). Only tests use the default
  replace mode (stored_metadata_test.go:33,62,122,156,163; character_effective_rank_test.go:89).
- Suggested fix: inline the field-17 writer. Replace the variadic with an explicit parameter or two functions, and point the
  tests at the production mode.
- Confidence: confirmed by grep.

### [MED] [WORKAROUND] `bindStoryWorld` hard-codes Cosmodrome map-to-role routing for "older scripts"
- Location: v2/internal/bap/story_generation.go:399-410
- Detail: `if role == 0 && Destination == "cosmodrome" { switch reference.Index >> 3 { case 7, 12: role = 2; case 6: role = 3; case 11: role = 4 } }`.
  The comment says "Older Cosmodrome scripts have separate auxiliary projections". This is a legacy fallback for the
  restoration, dark-within and warmind adapters, which lack `WorldSceneRole`. It applies to any Cosmodrome activity that
  returns 0, including new authored strikes on the same destination, such as Silent Fang (`Destination: "cosmodrome"`).
- Open question: for a new Cosmodrome mission whose adapter deliberately returns 0, which role should a public-area
  reference get? Evidence would be a capture or test showing Silent Fang or Siege auxiliary admission at index 56/96 (map 7/12).
- Suggested fix: move the table into the legacy adapters' `WorldSceneRole` and remove the destination-wide fallback.
- Confidence: likely.

### [MED] [TEST] Siege gate projection test duplicates the Wakening gate test closure
- Location: v2/internal/bap/siege_of_the_warmind_test.go:269-327 and v2/internal/bap/the_wakening_test.go:~490-545
- Detail: the 55-line `project := func(key, command, step)` closure is copied verbatim, including its failure messages:
  partial-write failure, frozen retry byte equality, no resend after acknowledgement, and generation preserved. About 104 test
  files construct `storyPartialWriteConn` with similar inline harnesses.
- Suggested fix: extract `assertFrozenStoryRetry(t, ctx, activity, session, id, commands, key)` into a shared test helper.
- Confidence: confirmed.

### [MED] [TEST] `story_capture_evidence_test.go` registers a large evidence map that is mostly never asserted
- Location: v2/internal/bap/story_capture_evidence_test.go:10-190 (`storyObjectiveRows`), :193-339 (seven `init()` blocks registering about 90 `selectedAccountFixtureDefs`)
- Detail: `loadStoryProjection` loads every listed row and fails if any is missing. Only two consumers read specific rows:
  warmind_initialization_test.go:43 and last_array_test.go:400. The fixture definitions such as `dark-within-keepalive-5`,
  `warmind-member-9`, `lunar-source-loaded` and `restoration-dock-source-ready` are referenced nowhere by name. They are
  only iterated by smoke loops such as `TestWarmindStartupFixtures`, which `t.Log`s sizes, and fixtures_test.go, which
  checks the source path string. Test files mutating package maps from `init()` also hide what each test depends on.
- Suggested fix: either make the map drive a real comparison of `storyEffectCommands(effect)` against its capture rows (see
  the HIGH finding above), or remove the unused entries. Register fixture defs next to the test that uses them.
- Confidence: confirmed by grep.

### [LOW] [INCOMPLETE] `handlePrivateBubble`'s `sceneFor` callback is vestigial
- Location: v2/internal/bap/story_generation.go:97; guardian_bubble.go:23,32,59; also city_arrival.go:202, guardian.go:233, selected_account_core.go:491
- Detail: all four callers pass `func(bubbleReference) ([]byte, error) { return nil, nil }`, so `scene` at guardian_bubble.go:59
  is always nil. The story_generation call site also runs only for kinds 0x20/0x19/0x1a, never for the C15 kind that would
  invoke the callback.
- Suggested fix: remove the parameter and the `scene` plumbing.
- Confidence: confirmed.

### [LOW] [BUG] Unchecked socket index and unlocked field read in `bindStoryWorld`
- Location: v2/internal/bap/story_generation.go:419, :450, :463, :501 (`a.sockets[role-1]`), :468
- Detail: `role` comes from `adapter.WorldSceneRole` or from `expiredAuxiliaries` map keys, and none of these sites bound it
  to `1..len(a.sockets)`. `retireCompletedAuxiliaryExpiries` does check `role > len(a.sockets)`. An adapter returning 5 or
  more panics. Line 468 also reads `s.resourceJoinGeneration` while holding only `previous.mu`.
  Separately, line 474 assigns `core.MissionAuthority, core.SensorAuthority = old.MissionAuthority, old.SensorAuthority`,
  which aliases the closed core's maps. They are cloned only if `resumeStoryDelivery` finds a pending plan
  (story_delivery.go:358).
- Suggested fix: bounds-check the role, read the generation under `s.mu`, and `maps.Clone` the inherited maps.
- Confidence: possible. I found no current adapter that returns more than 4.

### [LOW] [INCOMPLETE] `crotasEndSquadStateData` is Crota-specific code in a generic file and always reads socket 0
- Location: v2/internal/bap/squad_population.go:40-55
- Detail: the method lives in the generic squad file but is used only by crotas_end_{bridge,abyss,finale}.go. It reads demand
  from `a.sockets[0]` regardless of which session reported the sense (the bridge caller validates `s` as primary separately,
  crotas_end_bridge.go:116-123). It mirrors the `crotasEndBoss...` accessor in crotas_end_boss.go:95-105.
- Suggested fix: pass the validated session or core in, and move the method to a crotas_end_*.go file.
- Confidence: confirmed (placement); possible (wrong-socket risk).

### [LOW] [DUPLICATION] Parallel squad structs with diverging JSON names
- Location: v2/internal/bap/sensor_initialization.go:46-58 (`SquadInitialState`: `field5`, `field12`, `field13` tags) vs v2/internal/bap/squad_sensor_state.go:9-27 (`SquadSensorState`: `Generation`, `Unknown68`, `ObjectiveAttachment`, and `json:"Unknown50"` for `PlacementSource`)
- Detail: these are two projections of schema 0x8080071e with different field names and JSON keys. The initializer converts
  one into the other (sensor_initialization.go:171-173). Compatibility keys are now pinned by tests
  (squad_placement_source_test.go:23-35), so the divergence is permanent unless it is migrated deliberately.
- Confidence: confirmed.

### [LOW] [ARTIFACT] Smaller magic values and literals in this chunk
- silent_fang.go:112: `sensor.Key != "bd3354e6"` repeats `silentFangHighway` as a string. silent_fang.go:59-60 and :168
  repeat checkpoint `Index: 112` / `silentFangHighwaySpawn` instead of reusing the policy. The loop bound `22` repeats
  `BubbleCount: 22` (lines 51, 68, 199).
- story_generation.go:96: `req.Kind == 0x20 || 0x19 || 0x1a` duplicates mission_checkpoint_transport.go:13, although
  `selectedAccountEntityPurge = 0x1a` already exists (selected_account_departure_ack.go:21).
- story_delivery.go:648: `StorySensorKey{0xeaaf16e2, 12, slot}` and `16` slots are literals, also repeated in
  destination_sensors.go:171,205,232,338.
- story_generation.go:224-229: `advanceStoryStartup` takes an unused `_ SelectedAccountRequest` and only forwards to
  `advanceRetainedStoryStartup`.
- stored_inventory.go:11-13 is a doc comment for a `ProjectStoredInventory` that does not exist (orphaned).
  stored_progression.go:3 contains only `copySchemaBits`, a one-line alias for `w.WriteRange`, in a misnamed file.
- story_decode.go: error returns are inconsistent. Line 119 returns `StorySenseUpdate{}`, while lines 106, 110, 115 and 129
  return partially filled `out`.
- Confidence: confirmed.

## Tests
- Low-value or implementation-coupled tests:
  - squad_routing_initialization_test.go:123-171 `TestSepiksBossRoutingPackageJoin` reads `progress_logs/2026-09-20-sepiks-ai-routing.json` and asserts that file's own contents. It runs no production code. Delete it, or join the row to the production Sepiks routing constants.
  - silent_fang_test.go:65-74 and siege_of_the_warmind_test.go:105-109, 133-143 compare production constants with copies of themselves (`0x7e013513`, `ActivityIndex 217`, `reward.XP != 4000`, `Basis == "historical-guide-fallback"`), which only detects changes. The phase-hash checks against raw source words on the following lines are independent and worth keeping. Rewrite: keep the source-word joins and drop the constant-equality block.
  - silent_fang_test.go:52-63 `silentFangRegisterForTest` re-registers a definition that main_story_registration.go:36 already registers. It is redundant and mutates a global (unsafe if `t.Parallel` is ever added).
  - stored_metadata_test.go:33,62,122,156,163 mostly exercise `projectStoredWorldMetadata` in replace mode, which production never uses (see the MED finding). Only line 141 uses the production `true` mode. Rewrite to the production mode.
  - squad_sense_test.go:10-57: the fixture (captures/rpcs3/analysis/20261007-crota-review/wizard-quota-feedback.json) holds already-decoded `StorySenseRecord` JSON from our own decoder, so only `SquadState()` interpretation is tested, not decoding. Keep, but note the limitation. The raw-body nexus tests cover decoding.
  - startup_load_publication_test.go:115-150: two loops over the same rows compute the same `GoalPhase == 0` condition (`batchApplication` vs `application`). Simplify.
  - story_generation_test.go:86-91 picks a selection by iterating the `activityDefinitions` map with `break`. It is deterministic today only because every listed catalog has exactly one key.
  - Leftover `t.Logf` debug lines: story_dynamic_value_test.go:51 and story_auxiliary_public_target_test.go:192. story_array_sense_test.go:96,100 ignore `hex.DecodeString` errors.
  - story_delivery_test.go:16-32: `storyPartialWriteConn.fail` and `.writes` are plain fields, read on writer goroutines and toggled by tests. This is safe only through channel happens-before ordering and is fragile under `-race`.
  - Many fixtures are SHA-pinned (speaker_test.go:18, squad_sense_cohort_test.go:36,73, story_auxiliary_public_target_test.go:31, story_cinematic_startup_test.go:29). This is intentional provenance, but any regeneration fails them. It is acceptable.
- Valuable tests (keep):
  - squad_sense_cohort_test.go and squad_sense_collision_test.go: native C06 timelines, generation-seed admission, whole-batch validation, and adversarial same-packet ordering built with an independent bapwire encoder.
  - story_delivery_test.go: frozen retry without reapplying, late receipts, replacement reset ordering, and auxiliary recovery gating.
  - startup_load_publication_test.go: the load-application write gates startup, and application order is kept across replacement.
  - story_cinematic_startup_test.go: captured Moon movie to playable flow, and whole-write retry on retirement.
  - story_auxiliary_public_target_test.go: native Skywatch windows and rejection of unvalidated intent.
  - squad_initialization_test.go, squad_member_initialization_test.go, squad_routing_initialization_test.go:17-64, squad_placement_source_test.go: the encoder checked against hardware frames or a hand-assembled golden.
  - story_array_sense_test.go and story_dynamic_value_test.go: native bodies, truncation rejection, and absent vs present-zero handling.
  - stored_inventory_test.go: no resurrection of deleted or vaulted items across restarts, and quest selectors projected from definitions.
  - speaker_test.go:119, silent_fang_test.go:179/271/290, siege_of_the_warmind_test.go:362/412: admission, Started gating, checkpoint fences, and finite-supply restore.
- Missing behavior coverage:
  - `storyEffectCommands` effects with no capture comparison: about 50 of the about 60 cases.
  - `silentFangEffects`/`silentFangTriggers`: whether breach and highway triggers are armed or disarmed per effect. Not referenced by any test.
  - `initializeSocialScene` (Reef retained authority across re-entry) and `checkpointPublicScene`: no direct test found.
  - `loadRuntimeItemStates` when talent `ItemLevel` and `items.power_level` disagree (see BUG-MED).
  - `bindStoryWorld` role resolution for checkpoint-expired auxiliaries (the double-bind path).

## Files reviewed
- v2/internal/bap/siege_of_the_warmind_test.go: 2 findings (duplicated closure, constant self-checks)
- v2/internal/bap/silent_fang.go: duplication, magic literals
- v2/internal/bap/silent_fang_population.go: duplication (population helper)
- v2/internal/bap/silent_fang_test.go: redundant registration, constant self-checks
- v2/internal/bap/social_initialization.go: clean (untested)
- v2/internal/bap/speaker.go: duplication with awoken.go, unnamed phase 8
- v2/internal/bap/speaker_test.go: clean, valuable
- v2/internal/bap/squad_initialization_test.go: clean, valuable
- v2/internal/bap/squad_member_initialization_test.go: clean, valuable
- v2/internal/bap/squad_member_selection_test.go: clean, valuable
- v2/internal/bap/squad_placement_source_test.go: clean (pins legacy JSON key)
- v2/internal/bap/squad_population.go: misplaced Crota accessor
- v2/internal/bap/squad_routing_initialization_test.go: 1 finding (Sepiks test runs no production code)
- v2/internal/bap/squad_sense.go: clean
- v2/internal/bap/squad_sense_cohort_test.go: clean, valuable
- v2/internal/bap/squad_sense_collision_test.go: clean, valuable
- v2/internal/bap/squad_sense_test.go: pre-decoded fixture (limitation)
- v2/internal/bap/squad_sensor_state.go: hand-rolled schema writer, parallel struct
- v2/internal/bap/startup_load_publication.go: clean (complex but coherent)
- v2/internal/bap/startup_load_publication_test.go: minor redundant loop; valuable
- v2/internal/bap/stored_inventory.go: dual item-level source (BUG-MED), orphan comment
- v2/internal/bap/stored_inventory_test.go: clean, valuable
- v2/internal/bap/stored_metadata.go: dead switch arms, variadic mode flag, hand-rolled bitstream
- v2/internal/bap/stored_metadata_test.go: tests the non-production mode
- v2/internal/bap/stored_progression.go: misnamed one-line wrapper
- v2/internal/bap/story_array_sense_test.go: valuable; ignored decode errors
- v2/internal/bap/story_auxiliary_public_target_test.go: valuable; debug Logf
- v2/internal/bap/story_auxiliary_target.go: clean
- v2/internal/bap/story_capture_evidence_test.go: large mostly-unused evidence map, init() registration
- v2/internal/bap/story_cinematic_startup_test.go: clean, valuable
- v2/internal/bap/story_command_state.go: clean (LootSensorState misplaced, minor)
- v2/internal/bap/story_decode.go: inconsistent error returns (minor)
- v2/internal/bap/story_delivery.go: hard-coded 0xeaaf16e2/16 slots; otherwise coherent
- v2/internal/bap/story_delivery_test.go: valuable; unsynchronized fake-conn fields
- v2/internal/bap/story_dynamic_value_test.go: valuable; debug Logf
- v2/internal/bap/story_effect_commands.go: HIGH (capture replay table)
- v2/internal/bap/story_generation.go: double bind, Cosmodrome role fallback, unchecked socket index, dead callback, unused param
- v2/internal/bap/story_generation_test.go: map-iteration selection (minor); otherwise valuable

---
<!-- files: v2/internal/bap/story_global_initialization.go .. v2/internal/bap/tower_admission_wait_test.go -->
# Chunk 17 findings

## Summary
No confirmed correctness bugs. The generic story projection pipeline (`story_projection.go`), departure, and Tower deferred admission are carefully locked and well tested.
The main problem is copy-paste across the per-mission files (Summoning Pits, Sunless Cell, Sword of Crota, Archive, Dreadnaught, Wakening). Each one re-implements the same objective, population/cohort, fixed-actor, gate, and lifetime machinery with small differences. Each also redeclares the shared common registry `0x4786c0e0`.
The legacy story kinds (restoration/warmind/dark-within) still use a hard-coded switch with decimal hash literals alongside the newer `missionAdapter` path.
The Dreadnaught core-terminal correlation relies on unknown-field fingerprinting plus a 5-second freshness window. It is explicitly reconstruction.
In the tests, harness code is heavily duplicated: the Sunless event prelude ×4 and inline writer goroutines ×7. One Wakening test can pass vacuously. Some tests depend on timing.

## Findings

### [MED] [DUPLICATION] Per-mission cohort/population helpers re-implement `missionEncounterCommands` with ad-hoc "cleared" lookups
- Location: summoning_pits_population.go:3-7 (`summoningPitsSquad` = `missionEncounterGroup` + `Objective`) and :36-57 (`summoningPitsPopulation`); summoning_pits_population.go:80-110 (`summoningPitsRestoreGate`); sword_crota_population.go:60-79; the_archive_population.go:74-108; the_wakening_population.go:120-138; the_dreadnaught_population.go:20-36. Twin: mission_encounter.go:5-43 (`missionEncounterGroup`/`missionEncounter`/`missionEncounterCommands`).
- Detail: Summoning Pits defines its own squad struct and loop. The loop is identical to `missionEncounterCommands`: scene index 96/112 = MapBubble*8. The other four missions call `missionEncounterCommands` once per group so they can zero individual cleared groups. Each reads a differently named snapshot key: `"clearedGroups"[name]` (archive, sword, pits), `"squads"[name]["cleared"]` (wakening), `"optionalClears"["optional:"+name]` (dreadnaught). Summoning's restore additionally uses `restart=false` for non-current waves (summoning_pits_population.go:94-101). The shared helper always restarts.
- Suggested fix: extend `missionEncounterCommands` with a `cleared func(group string) bool` and a restart policy. Delete `summoningPitsSquad`/`summoningPitsPopulation`, and normalize the script-side cleared-state key across missions.
- Confidence: confirmed

### [MED] [DUPLICATION] Fixed-actor tables and command builders triplicated
- Location: sword_crota_population.go:7-20 + :36-58; the_archive_population.go:5-17 + :96-99; the_wakening_population.go:5-23 + :140-161 (also summoning_pits_population.go:59-75, sunless_cell_population.go:109-127, the_dreadnaught.go:231-248 inline).
- Detail: Each mission has its own struct with the same fields: ID, Squad, Name, SquadIndex, Member, Combatant, Objective, Selector, Attachment, and sometimes Registry/Map. Each builds `missionSquadCommands(..., FixedActors: []missionFixedActorDefinition{{...}}, make([]int16, len(members)), restart)` the same way. The only differences are the `Enabled` predicate (retire / cleared) and the scene lookup.
- Suggested fix: add one `missionFixedActor` table type plus a `missionFixedActorCommands(catalog, actor, enabled bool, restart bool)` helper.
- Confidence: confirmed

### [MED] [DUPLICATION] Objective-presentation builders copied across six missions
- Location: summoning_pits.go:219-254; sunless_cell.go:256-313; sword_crota.go:156-195; the_archive.go:202-227; the_dreadnaught.go:165-192; the_wakening.go:171-199.
- Detail: All six follow the same algorithm. Emit one `lifetime` (Family 16) command for the selected phase. Then iterate all objectives with `initialPlayerObjectiveState()`, setting `Phase=3` and one `ObjectiveWaypoint{Kind:1|8, Source: null, Target: {registry,44,point}, MapBubble, Position}` on the selected objective. The six differ only in data tables. Summoning and Wakening encode those tables as `switch` statements or parallel tuple assignments (the_wakening.go:172-180), which makes errors easy to miss.
- Suggested fix: use a table-driven `authoredObjectiveTable{ID, Name, Phase, Waypoint}` and one shared builder, with per-mission hooks for extras (rune counts, prince counts, tokens).
- Confidence: confirmed

### [MED] [DUPLICATION] Shared common registry `0x4786c0e0` and its well-known keys redeclared everywhere
- Location: summoning_pits.go:12, sword_crota.go:10, the_archive.go:11, the_dreadnaught.go:11, the_wakening.go:11. Repo-wide there are ~45 `*Common uint32 = 0x4786c0e0` constants (a_key_awaits.go:10, awoken.go:10, …) plus raw `StorySensorKey{0x4786c0e0, 16, 3}` / `{…,12,5}` / `{…,15,0}` literals (city_arrival.go:55-155, destination_startup.go:123/203, guardian_generation.go:101-128, story_startup_retry_test.go:138, …).
- Detail: This is the activity-common registry: lifetime 16/3, player 12/5, scoreboard 15/0. The accessors `lifetimeSensorKey()` and `primaryPlayerSensorKey()` and the variable `activityScoreboardKey` exist, but most code ignores them.
- Suggested fix: add a single `activityCommonRegistry` constant and use the existing key accessors. Delete the per-mission aliases.
- Confidence: confirmed

### [MED] [INCOMPLETE] Legacy story kinds bypass `missionAdapter` with a hard-coded switch and literal hashes
- Location: story_scene_commands.go:20-32 (switch on `core.Story.Kind` + `scene.MapBubble`), :108-116 (`storySceneFilters` with decimal hashes `1051069757`=0x3ea60d3d and `2649989166`=0x9df3a02e), :118-160 (`darkWithinLunarAnnotations` name lists); story_global_initialization.go:147-163 (generic init special-cases `"obj_placement_ch4_m03._object_filter"`, `"wave_encounter_fallen_blast_transition._respawn_timer"`, and magic `def.Variant == 17`). Related: activity.go:242-276 branches on `a.kind == "warmind"/"dark-within"`.
- Detail: restoration, dark-within and warmind (activity_definitions.go:210-260) have no `Mission` adapter. Their scene policy is therefore embedded in generic files, while newer missions supply `InitializeScene`/`Effects` through `authoredStrikeSpec` (line 12 shows the adapter path). This leaves two parallel mission frameworks. The ch4_m03 filter derives its token from authored data via `authoredObjectToken`, but the m1_o1b and m2_o3a filters hard-code theirs.
- Suggested fix: move these three missions onto `missionAdapter` (InitializeScene + filters). Resolve filter tokens with `authoredObjectToken`. Name variant 17 (activity timer family).
- Confidence: confirmed

### [MED] [BYTESTREAM] Steppes interaction tokens hard-coded although newer catalogs export them
- Location: story_scene_commands.go:172-179 (`3522179077`, `1711789050`, `3725145051`).
- Detail: 3522179077 = 0xd1f03005 and 1711789050 = 0x6607d3fa. These exact values appear as `object_token` for `obj_placement_cable._object` / `obj_placement_m0_5_o1._object` in content/patrol_sensor_catalog.json, siege-warmind, cayde-stash, will-of-crota and others. However, content/patrol_world_sensor_catalog.json (the catalog this code runs against; caller public_world_state.go:325) was exported without `object_token`, as were dark-within and warmind. So the code duplicates data that exists in other catalogs because the legacy exports are stale.
- Suggested fix: re-export the legacy catalogs with `object_token` and resolve via `authoredObjectToken` (story_global_initialization.go:168).
- Confidence: confirmed

### [MED] [WORKAROUND] Dreadnaught core destruction inferred from unknown-field fingerprint + 5 s window + removal heuristic
- Location: the_dreadnaught_core_terminal.go:14 (`theDreadnaughtCoreTerminalFreshness = 5 * time.Second`), :20-35 (`theDreadnaughtBareObjectTerminal`: `Unknown3C == 9`, `Unknown08 == 1`, `Unknown0A == -1`, `Unknown0B == -1`, tail schema `0x80803021`, events 606+1465), :171 (`removed := !HasLiveEntity && len(Values)==0 && Counter==0 && Words == [2]uint32{1,0}`), :103/:160 (core shells assumed at Family-4 indices 10..12).
- Detail: The comments are honest: "Conservative reconstruction, not a retail timer" and "no authored object token". The root-cause question is which wire field ties the C12 terminal incident to a specific core object or allocation. The tests treat `Unknown3C` as the map bubble (the_dreadnaught_core_terminal_test.go:64 "other map" sets 16), so it should be named. The local `const empty uint32 = 0x811c9dc5` duplicates `EmptyDefinitionHash` (selected_schema.go:11).
- Evidence that would settle it: native RE of the `0x80803021` compatible tail and the victim identity fields for object kills. A second hardware capture in which two cores die in quick succession would also show whether the 5 s correlation can misattribute.
- Suggested fix: name the identified fields, replace the local hash constant, resolve core shell keys by name (`phase_touchdown_disable_core.<name>_shell`), and track the open RE question in notes.
- Confidence: confirmed (heuristic nature); possible (misattribution risk)

### [MED] [TEST] Wakening gate test can pass vacuously
- Location: the_wakening_test.go:549-561.
- Detail: The gate table hard-codes indices 0..3 per registry. The loop does `state, ok := core.MissionAuthority[key].(ObjectInitialState); if !ok { continue }`. If an index is wrong, or the constructor stops emitting a gate, the case is silently skipped and the subtest passes with zero assertions. The `continue` is needed only because both maps' gates share one table.
- Suggested fix: split the table per map bubble, resolve keys via `scene.sensorNamed`, and fail when a gate is missing.
- Confidence: confirmed

### [MED] [TEST] Sunless/strike test harness duplicated; test projection re-implements production translation
- Location: The event prelude (send/clear/rune) appears in sunless_cell_checkpoint_test.go:25-66, sunless_cell_darkblade_native_terminal_test.go:176-217, sunless_cell_wardens_test.go:79-107, sword_crota_test.go:150-166 and the_archive_spawn_test.go:146-158. Twin: `earnedCheckpointTrial.send/clear` (strike_earned_checkpoint_test.go:41-66). `sunlessTravelNativeDeath` (sunless_cell_checkpoint_test.go:177-206) is byte-for-byte `earnedCheckpointTrial.death` (strike_earned_checkpoint_test.go:104-135). The command projection loops at sunless_cell_checkpoint_test.go:106-127 and strike_earned_checkpoint_test.go:183-221 re-implement story_projection.go:182-207 (PlayerTokens/ActorArguments/DeviceTargets → `applyMissionSensorCommand`).
- Detail: If the production translation changes (e.g., a new command modifier), these harnesses keep "passing" against a stale copy.
- Suggested fix: reuse `earnedCheckpointTrial` everywhere. Factor the projection translation in story_projection.go into a function, e.g. `missionCommandPreparation.applyStoryCommand`, that both production and the tests call.
- Confidence: confirmed

### [LOW] [INCOMPLETE] Dreadnaught phase hashes are untested, and the results phase reuses the phase-4 hash
- Location: the_dreadnaught.go:113 (`{0xf98d1016, 1}, {0xf98d1016, 1}` for phases 4 and 5), :33, :39.
- Detail: Sword of Crota, Archive and Wakening each have a test comparing every phase hash to an independent source row (sword_crota_test.go:32-36, the_archive_test.go:137-141, the_wakening_test.go:127-132). Dreadnaught has none, and testdata/the-dreadnaught-source-contract.json contains no phase rows (grep found neither f98d1016 nor 2fc9662c). Results phase 5 duplicating phase 4 may be a placeholder; compare the Archive's distinct final row at the_archive.go:30-31.
- Suggested fix: extract the 8080073f rows for scenario 8127000c into the source contract and add the same phase test.
- Confidence: possible

### [LOW] [DUPLICATION] Gate/door/device helpers repeated
- Location: the_wakening.go:126-131 (`theWakeningGateInitial`) is identical to summoning_pits.go:118-121 (o_door_dummy constructor: Channel0Revision 1, Channel0Target 1, Channel2Revision 1). The open-gate command (`DeviceTargets{objectDeviceMotionChannel,1}`) appears in the_wakening.go:133-140, sword_crota.go:133-134, summoning_pits.go:165-166 and the_archive.go:148-153. sunless_cell.go:180-187 (`sunlessCellDevice`) and :210-218 (inline `device` closure) duplicate the target computation within one file.
- Detail: Sword of Crota and Summoning Pits share the same moon gatehouse objects (o_door_dummy, o_gate_lock01..03) and implement opening separately (sword_crota.go:126-140 vs summoning_pits.go:157-167).
- Suggested fix: add shared `objectGateInitial(registry,name)` and `objectGateMotion(registry,name,open)` helpers.
- Confidence: confirmed

### [LOW] [DUPLICATION] Moon route bubble list triplicated
- Location: summoning_pits.go:70, sword_crota.go:62, the_wakening.go:74 (all `[]int32{1,2,3,5,…,14}`).
- Detail: Each copy equals `BubbleCount 15` minus `DisabledBubbles {0,4}` minus 0. Archive/Dreadnaught/Sunless list theirs separately as well.
- Suggested fix: derive from `Global.BubbleCount`/`DisabledBubbles`.
- Confidence: confirmed

### [LOW] [BYTESTREAM] Sensor indices hard-coded instead of resolved by name
- Location: summoning_pits.go:114 (`StorySensorKey{summoningPitsGate, 33, 38}`), :175 (`SensorReference{summoningPitsArena, 2, 5}`); sunless_cell.go:190 (`{sunlessMission, 33, 31+index}`); the_archive.go:116-120 (`FilterIndex` 36-40, although `Filter` names are in the same struct); the_dreadnaught.go:217 (`{theDreadnaughtMission, 33, 82}`); the_dreadnaught_core_terminal.go:103,160.
- Detail: `scene.sensorNamed` / `storySensorCommand.sensorKey` already resolve names. These literals silently break on a content re-export.
- Suggested fix: resolve by name.
- Confidence: confirmed

### [LOW] [DUPLICATION] Registry constants restated as string literals
- Location: summoning_pits.go:199 (`controller.Key != "7ae7a451"` = `summoningPitsArena`); sword_crota_population.go:96 (`squad.Key != "bb01bfea"` = `swordCrotaHenge`), :107 (member hashes as strings).
- Suggested fix: use `fmt.Sprintf("%08x", const)` or compare parsed keys.
- Confidence: confirmed

### [LOW] [DUPLICATION] `a.owner` "account/character" string re-parsed in 28 places
- Location: strike_quest_credit.go:13. The same `strings.SplitN(a.owner, "/", 2)` appears in mission_quests.go:14/82, mission_completion.go:91, bounties.go:178 and 23 other files.
- Suggested fix: store a typed `{AccountID, CharacterID}` owner on `activityInstance`.
- Confidence: confirmed

### [LOW] [DUPLICATION] Claim retired-key merge duplicated
- Location: strike_quest_credit.go:25-30 vs mission_quests.go:51-56.
- Detail: Both append `questClaimRetiredKeys(claim)` and OR `NativeValuesUpdated`. `creditStrikeQuest` also has no direct test. Every test calls `store.ApplyStrikeQuestCredit` directly (the_dreadnaught_completion_test.go:106), so the push to main sessions (:31-37) is unexercised.
- Confidence: confirmed

### [LOW] [ARTIFACT] Talent upgrade production path routes through `DebugEvent`; store errors become an Info-level "rejection"
- Location: talent_upgrade.go:82-83 (`json.Marshal(map{"character_id"})` → `pushAPIInventory(ctx, DebugEvent{Type: "api_inventory_sync"})`). The same pattern appears at api_inventory.go:204, guardian.go:176 and inventory_actions.go:77. Also talent_upgrade.go:60-61 (`reject(err.Error())`).
- Detail: A type named for debugging plus a JSON round-trip carries a single character ID on a production path. Any `UpgradeItemTalent` error, including DB or transient failures, is logged at Info and answered with a generated failure. The handler returns nil, so server faults look like client rule rejections.
- Suggested fix: add `pushInventory(ctx, characterID)`. Distinguish rule rejections from internal errors (log at Warn/Error, or return the error).
- Confidence: confirmed

### [LOW] [INCOMPLETE] Production helpers used only by tests
- Location: talent_upgrade.go:26 (`ParseTalentNodeUpgradeRequest`, exported; production calls `parseTalentNodeRequest` directly); sunless_cell.go:56 (`sunlessCellSpec`), :252 (`sunlessCellObjective`).
- Detail: grep shows only `_test.go` callers.
- Confidence: confirmed

### [LOW] [INCOMPLETE] Dead branch in departure
- Location: story_world_departure.go:118 (`if bound != nil`).
- Detail: This branch is always true, because the `bound == nil` case returned at :98-104.
- Confidence: confirmed

### [LOW] [DUPLICATION] Archive Vault spawn override restated outside checkpoint policy
- Location: the_archive.go:244 (`checkpointScenePolicy{Index: 208, SpawnPointName: theArchiveVaultSpawn}`) vs :61.
- Detail: There are two sources of truth for the same recovery row. Read it from `definition.Checkpoints` instead.
- Confidence: confirmed

### [LOW] [BYTESTREAM] Tower admission magic registries/fields
- Location: tower_admission.go:12 (`0x40aebf90`), :20 (`NewUserExperienceEntry{Unknown00: 7, Unknown10: 1}`), :35 (`StorySensorKey{0xf2d88bd0, 6, index}` for two cinematic controllers).
- Detail: There is no comment on the source of these values or of the two cinematic indices.
- Suggested fix: name the constants and cite the capture or catalog row.
- Confidence: confirmed

### [LOW] [DUPLICATION] Binding order from map iteration is inconsistent across missions
- Location: the_archive.go:86 (`range theArchiveCohorts`), the_wakening.go:99, the_dreadnaught.go:74 vs sunless_cell.go:81-84 (which sorts keys).
- Detail: Bindings are resolved into a map (authored_strike.go:99), so wire output is unaffected. Only the duplicate-detection error and order are nondeterministic. Sort, or iterate an ordered slice, for consistency.
- Confidence: confirmed (low impact)

## Tests

### Low-value / implementation-coupled tests
- story_structural_input_test.go:37-74 `TestGuardianObjectAcceptsMixedSenseBatches`: probe leftover (`t.Logf("original=...")`, `t.Fatal("unexpected probe result")`). Inline hex has no provenance, and hex errors are ignored (:23, :38). The file name doesn't match its Warmind/Guardian content. **Rewrite**: cite the fixture source and drop the logs.
- story_test.go:99: dangling comment `// Real request decoding through the adapter, with two independent writers.` with no code after it. Hex decode errors are ignored at :33, :64 and :80. **Clean up.**
- Hand-rolled bit encoders build inputs that exactly mirror decoder assumptions, so they cannot independently validate the layout: sword_crota_banuk_input_test.go:48-75, the_dreadnaught_traversal_test.go:19-34, story_sense_batch_test.go:121-152. sword_crota_banuk_input_test.go:13-46 also bit-patches a captured Crota frame into a "Banuk" identity (acknowledged synthetic). **Keep as input construction**, but share one test encoder and ground layouts in captures.
- story_startup_publication_test.go:256-263 and :330-333 parse sequence records by hand (`reader.bit(); reader.u(32) ^ 0x80000000`) and reach into `a.storyPending["startup"].batches[0].after` (:262, :321). the_wakening_test.go:510-520 asserts `plan.owners[1].baseline` / `receipt.written`. These are coupled to private plan structure. **Rewrite** to use the typed sequence parser and observable outcomes (outbound bytes, committed authority).
- Golden SHA-256 checks on generated `content/*.json` (the_archive_test.go:117-126, the_dreadnaught_test.go:28-40, the_wakening_test.go:105-114): any content regeneration breaks three or more mission tests. They serve as provenance guards. **Keep**, but centralize into one content-provenance test.
- tower_admission_wait_test.go:68-83 polls with `time.Sleep(time.Millisecond)` under a 1 s deadline, and :152-155, :191-195 and :249-253 use `time.After(time.Second)`. These are flaky by construction under a loaded `go test ./...`. **Rewrite** with `testing/synctest`, which is already used in story_global_initialization_test.go:19.
- Inline outbound-writer goroutines duplicated in story_startup_publication_test.go:67-94, story_startup_retry_test.go:67-94, the_dreadnaught_core_terminal_test.go:118-133, the_dreadnaught_input_test.go:29-44, the_dreadnaught_startup_test.go:17-32, sunless_cell_darkblade_native_terminal_test.go:99-112 and tower_admission_wait_test.go:36-50. `startTriggerAdmissionWriter` (authored_strike_trigger_admission_test.go:105) already does this. **Consolidate.**
- Per-mission source-fixture schemas and `word()` readers are duplicated: the_archive_test.go:18-113, the_wakening_test.go:22-102. Dreadnaught borrows `comingWarSourceFixture` (the_dreadnaught_test.go:13-24) and Sword of Crota borrows `worldsGraveSourceContract` (sword_crota_test.go:22). **Unify** into one source-contract type.
- story_initial_scene_lifetime_test.go:10-48 hand-maintains a list of 33 stories. A new mission is silently uncovered. **Derive** the list from `activityDefinitions` entries with `Mission != nil`.
- TestSummoningPitsAuthoredProjectionAndCheckpoint (summoning_pits_test.go:9-52) and TestSunlessCellPoliciesResolveAgainstAuthoredResources (sunless_cell_test.go:8-60) are "no error" sweeps. The pattern is repeated across 12 files that use `projectAuthoredStrikeCommonCapability`. **Merge** into one table-driven sweep over all authored specs.
- sunless_cell_wardens_test.go:69: stray `shieldBrothersVariantSpec(true).resolve()` inside a Sunless test. **Move.**
- strike_sense_test.go:13 reads its fixture from `progress_logs/2026-09-19-strike-sense-fixtures.json`. Per CLAUDE.md, progress_logs are history, not test data. **Move** the fixture to testdata.
- Hard-coded sensor indices in assertions: summoning_pits_test.go:92 (`{gate,4,4}`), sunless_cell_checkpoint_test.go:89 (`{asylum,22,83}`), :147, sword_crota_test.go:88/265 (`{room,4,59}`). Prefer name resolution.

### Valuable tests (keep)
- story_projection_preflight_test.go `TestStoryProjectionRejectsInvalidLaterCommandBeforeSending`: atomic validate-before-commit.
- story_sense_batch_test.go `TestNativeLargeSensedBatchAdmissionAndScope` / `TestNativeHolderObservationScope`: independent native fixtures, truncation, and whole-batch scope.
- strike_sense_test.go `TestStrikeSenseNativeHeadersAndFamily37`; strike_initial_variables_test.go `TestStrikeInitialVariablesMatchExtractedDeclarations`: checked against independent extracted data.
- talent_upgrade_test.go: native captured requests plus earned-XP ordering, retry and idempotence.
- sunless_cell_darkblade_native_terminal_test.go: native frames drive completion, and the award is committed exactly once.
- the_dreadnaught_core_terminal_test.go `TestTheDreadnaughtNormalInputCorrelatesActualTerminalThenRemoval`: broad negative matrix over real recorded bodies.
- Archive/Wakening/Sword source-contract tests: checksums, phases and fixed-actor joins against installed bytes.
- story_world_departure_test.go: ownership-rejection matrix and frozen-effect settlement. story_startup_retry_test.go: each failure stage retries once.
- tower_admission_wait_test.go: guest-first ordering and lock non-holding. The behavior is valuable even though the timing mechanism needs fixing.

### Missing behavior coverage
- `creditStrikeQuest` (strike_quest_credit.go:12-39): pushing the quest mutation to the owner's main sessions is untested.
- Dreadnaught phase hashes (the_dreadnaught.go:107-118): no source-backed test exists, unlike the other missions.
- `initializeStoryWorldScene` (story_scene_commands.go:165-208): no direct test of the Steppes device tokens or idempotence.
- `ownsSensorResource` for `PrimaryHostsPrivateAreas` selections (story_global_initialization.go:73-81): only indirect coverage.

## Files reviewed
- v2/internal/bap/story_global_initialization.go: 1 finding (generic special-cases)
- v2/internal/bap/story_global_initialization_test.go: clean, valuable
- v2/internal/bap/story_initial_scene_lifetime_test.go: hand-maintained list
- v2/internal/bap/story_projection.go: clean (projection translation should be factored for test reuse)
- v2/internal/bap/story_projection_preflight_test.go: clean, valuable
- v2/internal/bap/story_scene_commands.go: 2 findings (legacy switch, hard-coded tokens)
- v2/internal/bap/story_sense_batch_test.go: valuable; hand-built encoder
- v2/internal/bap/story_startup_publication_test.go: implementation-coupled, inline writer
- v2/internal/bap/story_startup_retry_test.go: valuable; inline writer
- v2/internal/bap/story_structural_input_test.go: probe leftover
- v2/internal/bap/story_test.go: dangling comment, ignored errors
- v2/internal/bap/story_world_departure.go: 1 low (dead branch)
- v2/internal/bap/story_world_departure_test.go: valuable
- v2/internal/bap/strike_earned_checkpoint_test.go: harness duplicates production translation
- v2/internal/bap/strike_initial_variables_test.go: clean, valuable
- v2/internal/bap/strike_quest_credit.go: 2 low (owner parsing, merge dup, untested)
- v2/internal/bap/strike_sense_test.go: fixture under progress_logs
- v2/internal/bap/strike_variant_policy_test.go: clean
- v2/internal/bap/summoning_pits.go: duplication, hard-coded indices, literal registry
- v2/internal/bap/summoning_pits_population.go: duplicates missionEncounterCommands
- v2/internal/bap/summoning_pits_test.go: smoke sweep, hard-coded index
- v2/internal/bap/sunless_cell.go: objective dup, device helper dup, hard-coded filter index, test-only helpers
- v2/internal/bap/sunless_cell_checkpoint_test.go: duplicated harness
- v2/internal/bap/sunless_cell_darkblade_native_terminal_test.go: valuable; duplicated prelude/writer
- v2/internal/bap/sunless_cell_population.go: clean (uses shared helper)
- v2/internal/bap/sunless_cell_test.go: smoke sweep
- v2/internal/bap/sunless_cell_wardens.go: clean
- v2/internal/bap/sunless_cell_wardens_test.go: duplicated prelude, stray assertion
- v2/internal/bap/sword_crota.go: objective/gate duplication
- v2/internal/bap/sword_crota_banuk_input_test.go: synthetic patched fixture, hand encoder
- v2/internal/bap/sword_crota_population.go: fixed-actor dup, literal registry
- v2/internal/bap/sword_crota_test.go: valuable; borrowed fixture type
- v2/internal/bap/talent_upgrade.go: DebugEvent path, error collapse, test-only export
- v2/internal/bap/talent_upgrade_test.go: valuable
- v2/internal/bap/the_archive.go: objective dup, hard-coded filter indices, spawn dup
- v2/internal/bap/the_archive_population.go: cohort/fixed-actor dup
- v2/internal/bap/the_archive_spawn_test.go: valuable
- v2/internal/bap/the_archive_test.go: valuable; golden content hash; fixture type dup
- v2/internal/bap/the_archive_tokens_test.go: valuable
- v2/internal/bap/the_dreadnaught.go: unverified phase hashes, hard-coded index
- v2/internal/bap/the_dreadnaught_completion_test.go: bypasses creditStrikeQuest
- v2/internal/bap/the_dreadnaught_core_terminal.go: workaround heuristic
- v2/internal/bap/the_dreadnaught_core_terminal_test.go: valuable; inline writer
- v2/internal/bap/the_dreadnaught_input_test.go: valuable; inline writer
- v2/internal/bap/the_dreadnaught_population.go: cohort dup
- v2/internal/bap/the_dreadnaught_startup_test.go: valuable; inline writer
- v2/internal/bap/the_dreadnaught_test.go: valuable; borrowed fixture type
- v2/internal/bap/the_dreadnaught_traversal.go: clean
- v2/internal/bap/the_dreadnaught_traversal_test.go: valuable; hand encoder
- v2/internal/bap/the_wakening.go: objective/gate dup
- v2/internal/bap/the_wakening_population.go: cohort/fixed-actor dup
- v2/internal/bap/the_wakening_test.go: vacuous gate loop, implementation-coupled internals
- v2/internal/bap/tower_admission.go: magic registries
- v2/internal/bap/tower_admission_test.go: clean
- v2/internal/bap/tower_admission_wait.go: clean
- v2/internal/bap/tower_admission_wait_test.go: timing-based waits

---
<!-- files: v2/internal/bap/tower_bootstrap_test.go .. v2/internal/bap/worlds_grave_test.go -->
# Chunk 18 findings

## Summary
The shared-Tower room code (tower_*.go) is careful about ordering and atomicity, and many of its tests run against hardware captures. Its main structural problem is that it was written a second time as the mission-group room (`mission_group*.go`) with slightly different policies, and it keeps several wire structures as opaque byte slices even though typed codecs for them already exist. The mission files (undying/will/winters/wolves/worlds_grave/warmind) are mostly per-mission copies of the same boilerplate; Winter's Run vs Taken Winter's Run is a near line-for-line duplicate. One likely correctness/scalability bug: the room entity pool is allocate-only, so a long-lived Tower runs out of entities after enough joins. The Wolves' Gambit "passive public gate preload" is speculative authority keyed to exact captured wire references, with an 800-line test suite that depends on internal state. Most tests check real behavior. The low-value ones are a family of "every effect resolves" smoke tests, duplicated door-retry and alias tests, and hand-rolled bit decoders inside tests.

## Findings

### [BUG-MED] [BUG] Room entity pool is allocate-only; churn exhausts pool 0
- Location: v2/internal/bap/tower_shared_state.go:822-848 (`allocateEntities` / `allocateWorldEntities`), :658 (per-join grant), :802-817 (0x13 grants up to 4096), tower_recovery.go:108-111; twin use in mission_group_admission.go:123, selected_account_core.go:1016
- Detail: `a.allocated` only ever gets bits ORed in. Nothing clears bits when a peer departs. Host-migration recovery (0x1f) reassigns allocated-but-unowned bits to the host rather than freeing them. Pool 0 is 4096 bits, and every guest join takes `initialPlayerEntityGrant` = 100 (selected_account_host_state.go:8) plus any 0x13 requests.
- Evidence: grep for `.allocated` finds only `|=` writes and the read in recovery. Scenario: a 16-cap Tower where players keep joining and leaving. After about 40 guest joins minus the host's bootstrap allocations, `allocateWorldEntities` returns "tower entity pool 0 exhausted" and every later join fails for that room's lifetime. The room is retired only when the host departs with no successor.
- Suggested fix: decide from captures whether retail recycles departed peers' grants (after recovery and purge acknowledgement). If it does, clear the departed grant's bits once the purge is acknowledged. At minimum, add a test of join/leave churn that pins the intended behavior.
- Confidence: likely (exhaustion is confirmed; whether retail recycles is unverified)

### [BUG-LOW] [BUG] Trace events drop connection index 0
- Location: v2/internal/bap/trace.go:48 (`ConnIndex int json:"conn_index,omitempty"`)
- Detail: `RecordConnection` hands out index 0 to the first connection. `omitempty` removes `conn_index` from that connection's events in the aggregate trace, so they cannot be told apart from session-less events. (`traceFrame` at line 40 has no omitempty, so frames are inconsistent with events.)
- Suggested fix: drop `omitempty`, or use `*int`.
- Confidence: confirmed

### [BUG-LOW] [BUG] Membership/authority marshal panics instead of returning an error on malformed lengths
- Location: v2/internal/bap/tower_membership.go:70,117-139 (`writeOpaqueBits` → `bitstream.WriteRange` panics if fewer than n bits); world_authority.go:130 (`len(p.Record)` written as 8 bits with no bound; the reader caps at 128)
- Detail: `towerMembership.marshal` panics if a slot `Identity` is non-nil but shorter than 40 bytes, or if `Members` is set while `Load` is shorter than 12 bytes. `writeWorldReference` silently truncates a `Record` longer than 255. Current producers appear to respect these lengths, so this is robustness, not a live crash.
- Suggested fix: make `marshal` return an error, and validate lengths in a typed struct (see the BYTESTREAM findings below).
- Confidence: possible

### [HIGH] [DUPLICATION] Shared-Tower room machinery duplicated as the mission-group room, with diverging policy
- Location / twins:
  - tower_reservation_release.go:38-83 `releaseTowerReservation` ↔ mission_group.go:417-458 `releaseMissionPeerReservation`. The twin omits the `reserved&bit == 0` skip and parses `req.Body` instead of `selectedAccountSchemaBody`.
  - tower_sensor_ownership.go:32-148 `reconcileSensorOwnership` ↔ mission_group_world.go:118-155 `missionRoomSensorOwners`. Tower uses 64 slots and falls back to the lowest slot. Mission uses 65 slots (64 is the host domain) and falls back to `candidates[0]`.
  - tower_entity_epoch.go:79-96 `publishEntityEpochExcept` ↔ mission_group_world.go:509-520 `publishMissionEpochParticipants`.
  - tower_recovery.go:34-52 `publishRowsExcept` ↔ tower_entity_epoch.go:79-96. These two are near-identical inside the chunk; the only differences are error handling and the publish helper.
  - tower_recovery.go:171-192 and tower_sensor_ownership.go:130-137 build the same `SensorOwnershipDelta` in two places.
- Detail: one native rule set (reservation/C0d lifetime, map-authority residency, epoch barriers) is implemented twice. Fixes such as the deferred-release guards have to be made in both places, and the copies already disagree on owner selection.
- Suggested fix: extract a `replicationRoom` type that owns membership state, the reservation ledger, the sensor-ownership ledger and epoch fan-out. Tower and mission groups would supply only stream enumeration and the publish transport.
- Confidence: confirmed

### [HIGH] [DUPLICATION] Per-mission boilerplate copied across ~50 mission files; Winter's Run and Taken Winter's Run are line-for-line copies
- Location / twins:
  - winters_run.go:44-218 ↔ winters_run_taken.go:39-216 (spec, lifetime, initialize, command/door/device/terminal helpers, objectives table). winters_run_population.go:56-111 ↔ winters_run_taken_population.go:71-155. By contrast, undying_mind.go uses one `undyingMindPolicy` struct for both variants, which is the better pattern.
  - The common registry `0x4786c0e0` is redeclared about 50 times (`willCommon`, `wintersCommon`, `wintersTakenCommon`, `wolvesCommon`, `worldsGraveCommon`, …; grep `= 0x4786c0e0`). `wintersGhostToken == wintersTakenGhostToken`.
  - The door "initial" constructor `ObjectArgumentFields{Channel0Revision: 1, Channel0Target: 1, Channel2Revision: 1}` appears 16 times. Examples: undying_mind.go:234 `undyingMindDoorInitial` ≡ will_of_crota.go:148 `willOfCrotaDoorInitial` ≡ winters_run.go:142 ≡ winters_run_taken.go:139 ≡ wolves_gambit_preload.go:20,28. The motion helpers `undyingMindDoor` ≡ `willOfCrotaDoor` ≡ `wintersRunDevice` ≡ `wintersRunTakenDevice` are also identical.
  - 17 per-mission fixed-actor struct types: worldsGraveFixedActor (worlds_grave_population.go:5), undyingMindFixedActor (undying_mind_population.go:99), wolvesGambitActorDefinition, and others. All of them feed the same `missionSquadMembers` + `missionSquadCommands{FixedActors}` sequence (worlds_grave_population.go:38-70, undying_mind_population.go:125-154, will_of_crota_population.go:114-140, winters_run_population.go:87-105, winters_run_taken_population.go:131-149, wolves_gambit_population.go:66-80).
  - will_of_crota_population.go:5-11,74-104 `willOfCrotaPopulation`/`willOfCrotaEncounter` re-implements `missionEncounter`/`missionEncounterCommands` (mission_encounter.go:5-30), with registry and objective repeated on each row.
  - Spec scene loops ("route-%d", a `players[0]` binding, a `seen` map over populations) are repeated in undying_mind.go:121-171, will_of_crota.go:78-106, winters_run.go:51-89, winters_run_taken.go:46-84, wolves_gambit.go:69-105 and worlds_grave.go:67-102.
  - `sync.OnceValues` globals loaders are repeated per catalog (undying_mind.go:82-96, will_of_crota.go:55-61).
- Detail: the copies have already drifted, and it is unclear whether the drift is intentional. Examples: winters_run_taken.go:118 initializes the soul coffin as a disabled `ObjectInitialState{}`, while the ordinary run uses an enabled device constructor (winters_run.go:123). winters_run_taken.go:186's "approach" waypoint uses MapBubble 23 with exactly the same coordinates as the ordinary run's MapBubble 3 (winters_run.go:189).
- Suggested fix: create a shared `missionCommon` constant set and shared `deviceInitial`/`deviceMotion`/`objectState` helpers. Use one fixed-actor type, `missionFixedActor{Map, Registry, Squad, Actor, Member, Combatant, Selector, Attachment, Counts}`, with a single command builder. Convert Winter's Run to the policy-struct pattern Undying Mind uses. Add a generic `authoredStrikeScenes(populations, extras)` builder.
- Confidence: confirmed (duplication); possible (the two drifts may be bugs)

### [MED] [BYTESTREAM] 40-byte peer identity handled as opaque bytes with offset slicing (21 sites)
- Location: tower_membership.go:13 (`Identity []byte`), tower_players.go:18,238 (`Identity[24:32]` = character), tower_sensor_ownership.go:48, tower_recovery.go:164, tower_instance.go:264-265, tower_shared_state.go:404 (`[:8]` = hardware), tower_identity.go:38,56, tower_shared_state.go:287,324,610 (`[:32]` comparisons), tower_reservation_release.go:63; also mission_group*.go. tower_instance.go:373,384,404 parse the C03 join body with raw offsets `data[36:44]` (character key) and `data[12:44]`, with `len(data) < 52`.
- Detail: a typed codec already exists: `SelectedAccountJoinIdentity` and `ParseSelectedAccountJoinIdentity` (selected_account_host_state.go:49), plus `ParseSelectedAccountJoinRequest`. tower_identity.go:20 already parses the identity with it and then compares raw bytes anyway. Because the "first 32 bytes" equality encodes "all fields except the connection nonce" implicitly, a layout change would break it silently.
- Suggested fix: store `towerGroup.Identity` as `*SelectedAccountJoinIdentity` and add a `samePlayer(a, b)` method that ignores `ConnectionIdentity`. Parse C03 in `bindTowerFireteamGuest` with `ParseSelectedAccountJoinRequest`.
- Confidence: confirmed

### [MED] [BYTESTREAM] Typed load/reset/slice-transition codecs are bypassed by opaque byte fields
- Location: tower_membership.go:26-27 (`Load []byte` 96 bits, `Owner []byte` 64 bits); world_authority.go:33-34 (`ResetState []byte` 43 bits, `SliceTransitionState []byte` 85 bits); typed codecs in world_load_state.go:10-119 (`MembershipLoadState`, `WorldResetState`, `WorldSliceTransitionState`), whose bit widths match exactly (8+3+32+3+50=96, 3+8+32=43, 3+50+32=85).
- Detail: callers marshal the typed value to bytes and later re-parse it (selected_account_core.go:81,230,570; checkpoint.go:522-558; tower_shared_state.go:467). `selectedAccountCore` keeps both `core.Load` and `core.Membership.Load`, which can drift. Tests hand-parse `m.Load` with `newBubbleReader` (devils_lair_checkpoint_session_test.go:469). `ParseWorldGlobalsState` (world_globals_state.go:24) is used only by tests.
- Suggested fix: make these fields typed pointers (`*MembershipLoadState`, `*WorldResetState`, `*WorldSliceTransitionState`) and call their `write`/`read` from the membership and authority codecs.
- Confidence: confirmed

### [MED] [BYTESTREAM] Positional `worldAuthority.Identity map[int]uint64` with magic indices and values
- Location: tower_shared_state.go:406 (`Identity: map[int]uint64{0: 3, 7: 0x80000001}, IdentityArrays: {8: owner}`), :465 (`{5: 0, 6: 0x80000000, 7: 0x80000000}`), :476-480 (`{0:0,2:0,3:0,5:^0,6:0x7fffffff,7:0x7fffffff}`, `IdentityArrays{1: 0x80×128, 8: zeros}`, and `Hash: 2166136261` instead of `EmptyDefinitionHash`).
- Detail: `SelectedAccountJoinProfile` is typed, but `worldAuthority` stores it positionally (see the comment at selected_account_host_state.go:58 admitting the boundary). Index 7 and the 0x80000001 role value in a promotion are unexplained magic. Tests compare against hardware (tower_retail_recovery_test.go:105-111,183), so the values are grounded, but the names are missing.
- Suggested fix: use the typed profile struct in `worldAuthority`, and give named constructors to the role/revision sentinels (biased 0x80000000 versus the invalid 0x7fffffff).
- Confidence: confirmed

### [MED] [WORKAROUND] Wolves' Gambit passive public-gate preload: speculative authority keyed to exact captured references
- Location: v2/internal/bap/wolves_gambit_preload.go:10-307
- Detail: when the primary in map28 (Current `{224,224,0x0385bdb2,0,0}`) requests `{16,16,0x575c33a4}`, the server speculatively opens public gate `0x726e51de/vex_infinity_portal_gate`. It does this outside the mission script and rolls the change back on withdrawal. The trigger matches exact literal references (lines 240-241), and the sensor key index is hard-coded to 0 (`wolvesGambitDoorKeys`, line 40) instead of resolved by name; tests confirm it today. A JSON marshal/unmarshal round-trip deep-copies `ObjectInitialState` (lines 271-281; this also shadows the `copy` builtin). The plan ID embeds a pointer address (`%p`, line 249) into `storyApplied`. Root-cause question: in retail, who opens this gate (the public world host, an authored trigger, or the mission phase), and is the client actually blocked without it? Evidence to settle it: a hardware capture of the Venus Headlands→Ruins transition showing which stream publishes that gate's channel-2 target.
- Suggested fix: once the owner is confirmed, drive the gate from the authored phase or public-world authority instead of a request-shaped heuristic. Resolve the key by name, use a typed `clone()` for `ObjectInitialState`, and stop putting pointer addresses in IDs.
- Confidence: likely (this is a heuristic workaround; how necessary it is remains unverified)

### [MED] [INCOMPLETE] Tower initial scene index `24` hard-coded in six places
- Location: tower_crossing.go:64, tower_players.go:194, tower_shared_state.go:222,444,715,758
- Detail: tower_core_sensors.go:50,130 correctly use `core.Definition.InitialInsertion` for the same fallback. The literal duplicates that definition and would drift silently.
- Suggested fix: add a single `towerInitialInsertion` constant or definition lookup.
- Confidence: confirmed

### [LOW] [INCOMPLETE] Dead or speculative code paths
- tower_recovery.go:21 `towerJoinResultEpoch`: no production caller; only tower_retail_recovery_test.go:140 uses it.
- world_globals_state.go:24 `ParseWorldGlobalsState`: called only from tests.
- tower_recovery.go:34 `publishRowsExcept`: its only caller passes `exclude=nil`.
- tower_players.go:28 `worldPlayerScene(key, first)`: generality is unused, since both callers pass `0x40aebf90, 4`. The comment about "content key supplied by the activity" describes a capability nothing uses.
- tower_entity_epoch.go:14 `EntityReplicationEpoch.Failed` is never set to true.
- tower_entity_epoch.go:98 `publishEpochBarrier` always returns nil, so the error checks at tower_recovery.go:119, tower_crossing.go:192 and tower_shared_state.go:505 are dead.
- trace.go:147 `FrameOffset: order` duplicates `FrameOrder` and presents a placeholder as an offset.
- tower_instance.go:173 vs matchmaking.go:157: `UnknownField2` is 400 for Tower and 300 for matchmaking, with no evidence comment. `UnknownField3: 1, UnknownField5: 1` (line 184) are also unexplained.
- Confidence: confirmed

### [LOW] [WORKAROUND] Warmind wave gating deviates from retail; orphan comment
- Location: warmind_defense.go:39-41 is a dangling comment with no declaration after it ("Wave2 overlapped wave1 in retail; waiting for all wave1 squads to clear is a conservative preservation policy until that overlap condition is recovered"). The wave/index tables are duplicated between warmind_objectives.go:107-120 / warmind_defense.go:19 and game/scripts/warmind.js:2.
- Detail: this is a known behavioral difference from retail. The question is which condition starts wave 2 in retail (a timer, a kill count, or an objective event). Evidence: the June 16 Warmind capture (captures/ps3/traffic/20260616-161919), comparing wave-2 squad activation frames against wave-1 squad states.
- Suggested fix: move the comment next to the JS policy, and generate the Go index sets from one table.
- Confidence: confirmed

### [LOW] [INCOMPLETE] Unverified reconstructions flagged only in comments
- worlds_grave.go:155-156 says "Passage target1 is explicit reconstruction and must be checked in native play."
- wolves_gambit.go:51-53 notes the Headlands 24 insertion is reconstructed, "not historical 220 admission".
- warmind_initialization.go:46-57 sets first-entry demand {2},{1} for piperoom01a/b without a stated source.
- worlds_grave_test.go:198 notes "actual173 callback ingress is still fail-closed".
- Suggested fix: track these as explicit open items in notes; they are fine to keep but should not read as settled.
- Confidence: confirmed

### [LOW] [BYTESTREAM] Hard-coded HUD waypoint coordinates, target indices and filter keys
- Location: undying_mind.go:351-389; will_of_crota.go:238-259; winters_run.go:188-197; winters_run_taken.go:185-195; worlds_grave.go:175-184; warmind_amplifier_projection.go:96. Hard-coded filter keys: winters_run.go:161 `{wintersDock,33,48}`, winters_run_taken.go:158 `{…,33,137}`, worlds_grave.go:113 `{…,33,30}`.
- Detail: comments say these come from config activity-point arrays (e.g. config80d0c050), but they are copied in as float and index literals. The filter keys are resolvable by name, as will_of_crota.go:124 already does. winters_run_terminal_test.go cross-checks the filter keys; nothing cross-checks the waypoints against package data.
- Suggested fix: resolve filters with `scene.sensorNamed(...)`. Load waypoints from the exported package/config data, or add a fixture test that pins them to it.
- Confidence: confirmed

### [LOW] [BUG] Partial publication after the ownership ledger is committed
- Location: tower_sensor_ownership.go:77,104-146
- Detail: `*a.sensorOwnership = owners` is committed before the per-peer revoke/grant loop. If one peer's `publishToPeer` returns an error (only `ctx` errors propagate), later peers never receive their revoke or grant, while the ledger already claims the new state. The next reconcile recomputes from the same ledger, so `changed` is false for peers whose `b.sensorOwners` already match. Peers that missed the update are covered, because their local `next` still differs.
- Confidence: possible (it self-heals on the next reconcile, unless the ctx error came from shutdown)

### [LOW] [DUPLICATION] Taken Winter's Run earned-squad prefix duplicated from JS route IDs
- Location: winters_run_taken_population.go:100-104 maps every non-dock encounter to the prefix `"arena:"`, including `winters_lair` and `ash_coves`, whose binding IDs use their own route prefixes (winters_run_taken.go:71).
- Detail: this is harmless today, because the JS records `earnedSquads` only for dock/arena gates (game/scripts/winters_run_taken.js:107). It is fragile coupling to the script's route names. The ordinary Winter's Run has no equivalent re-entry filter at all.
- Suggested fix: derive the prefix from the route table that the spec builder uses.
- Confidence: confirmed

### [LOW] [INCOMPLETE] Raw selected-account kinds and per-call recomputation
- Kinds 0x13, 0x17, 0x18, 0x19, 0x1a, 0x1b, 0x1c, 0x1d, 0x1e, 0x1f, 0x20, 0x2a and rows 0/1/2/4/5 are used unnamed (tower_recovery.go:65-139, tower_crossing.go:147-190, tower_shared_state.go:543-546,604,701,802), although `SA*` constants exist for others.
- `wolvesGambitCurrent` (wolves_gambit.go:110) rebuilds the whole spec, including all scene loops, on every projection.
- `towerObservationDefinitions` (tower_core_sensors.go:8) rebuilds a full Tower definition map for every C06 while holding `s.mu` or `a.mu` (tower_core_sensors.go:130, tower_players.go:196).
- Confidence: confirmed

### [LOW] [INCOMPLETE] Vendor purchase paths differ in delivery semantics
- Location: vendor_purchase.go:70 (`enqueueBatch`, no wait) vs :113 (`enqueueBatchAndWait`)
- Detail: an engram purchase acknowledges before the write is confirmed, while a quest purchase waits. No comment explains the difference.
- Confidence: confirmed

## Tests
- Low-value or implementation-coupled tests:
  - Smoke "every effect resolves" tests: undying_mind_test.go:9, will_of_crota_test.go:12, winters_run_test.go:5, winters_run_taken_test.go:5, plus about 8 more (12 files call `projectAuthoredStrikeCommonCapability(t, spec`). They only assert "no error". Rewrite as one table-driven test over all registered specs.
  - Door retry duplicates: will_of_crota_test.go:104 ≈ venus_devices_test.go:10 (same 4-step open/close assertion with revision 4). The door half of undying_mind_test.go:81 repeats it. Fold them into one table.
  - Alias duplicates: winters_run_taken_test.go:84 ≈ venus_strike_variant_test.go:8. Fold. Both mutate the global `activityDefinitions`, as does wolves_gambit_preload_test.go:224, which is not parallel-safe.
  - Tautological: undying_mind_test.go:94 copies the implementation's waypoint index table into the test, so it is not independent despite the "config80d0b993" comment. Rewrite against a fixture or delete. worlds_grave_test.go:71-74 asserts definition constants against the same literals (the rest of that test is good). wolves_gambit_test.go:206-208 asserts every count == 1 (a policy change detector).
  - wolves_gambit_preload_test.go (whole file, about 800 lines) reaches into `plan.owners[1]`, `plan.batches[0]`, `plan.next`, `maps.Copy(plan.owners[1].baseline…)`, `sendFrozenStoryBatch` and `rebaseStoryBatch`. Any refactor of story publication breaks it. Keep the behavior assertions (no stray writes, exact baseline restore, scope refusal) and drive them through the public request path only.
  - Hand-rolled schema bit decoders in tests, with magic offsets: warmind_initialization_test.go:10-40 (`r.u(58)` etc.), wolves_gambit_test.go:457-515, tower_players_test.go:42-56,150-160, tower_shared_lifecycle_test.go:79 (`bitAt(row.Body, 41)` as the StreamStart flag), warmind_pipe_encounters_test.go:71 (`row.Payload[21:]` instead of `selectedAccountSchemaBody`). The scene-row heuristic `len(row.Body) > 1000` appears at tower_crossing_test.go:65,98 and tower_transition_order_test.go:77,85. Use `readSensorHeader` / `readInitialSensorRecords` and the existing parsers.
  - warmind_initialization_test.go:64-133 pins magic counts (53, 124, 71, 3) and bit lengths (414/537/485). It compares against a native frame, so keep it, but it is brittle.
  - warmind_test.go:8 `TestWarmindStartupFixtures` mostly logs counts; it only asserts that fixtures load and one length. Low signal.
  - tower_retail_recovery_test.go:129 tests `towerJoinResultEpoch`, which is dead in production. Delete both, or wire the function in.
  - Timing-based: warmind_scan_test.go:64-77 (polls with 1ms sleeps for up to 1s), tower_instance_test.go:450 (10ms read deadline as a "not closed" check).
  - Misplaced: wolves_gambit_test.go:1128 (generic authored initializer) and :1313 (Ruling House) belong elsewhere.
  - tower_retail_recovery_test.go:13-126 is partly a check of the capture's own invariants (claims don't overlap) rather than of our code. Its comparison of `clearedTowerAuthority` against hardware is the valuable part.
- Valuable tests:
  - tower_membership_test.go:12,61 (hardware round trip and reservation identity), tower_retail_recovery_test.go:157 (generated release vs hardware), world_authority_test.go:10 (hardware round trip and truncation).
  - tower_crossing_test.go:213,288 (single-simulator and epoch-acceptance invariants), tower_epoch_delivery_test.go:10, tower_observation_ownership_test.go (batch atomicity).
  - undying_mind_native_terminal_test.go and undying_quest_binding_test.go (native fixtures driving the real state machine; award written once).
  - venus_actor_identity_test.go, worlds_grave_primary_pickup_test.go, wolves_gambit_actor_generation_test.go (native lifecycle fixtures).
  - winters_run_checksum_test.go (checksums vs exported catalog), winters_run_terminal_test.go (hard-coded filter key vs package), vendor_purchase_test.go (hardware request and malformed inputs).
  - world_capacity_test.go (waterfall, concurrency, pending native release), wolves_gambit_hud_test.go (localized text fixture).
- Missing behavior coverage:
  - Entity pool exhaustion or reuse under join/leave churn (see BUG-MED).
  - `updateTowerIdentity` (tower_identity.go) has no test, including the case where leave and identity update arrive in the same batch.
  - `pushWeeklyCompletionAwards` (weekly_completion_awards.go) has no test.
  - `handleVendorPurchase` and `handleQuestVendorPurchase` are untested end to end (only the parser is).
  - `awardWarmindSparrow`'s ambiguous/absent main-stream selection and the `projectWarmindAmplifier` wiring are untested. warmind_sparrow_test.go tests only the DB and delta builders.
  - `towerCommonPlayers`' >16-player error path.
  - Host migration when the host's world stream is absent (tower_instance.go:263 reads `a.streams[a.world]` and slices `[:8]`).

## Files reviewed
- tower_bootstrap_test.go: fine (one header bit-offset coupling)
- tower_core_sensors.go: 1 finding (per-request definition rebuild under lock; magic key)
- tower_crossing.go: findings (magic 24; publishEpochBarrier dead error)
- tower_crossing_test.go: valuable; size-heuristic coupling
- tower_entity_epoch.go: findings (dead error path, unused Failed, twin fan-out)
- tower_epoch_delivery_test.go: valuable
- tower_group_orbit_test.go: clean
- tower_identity.go: raw identity slicing; untested
- tower_instance.go: findings (raw C03 offsets, magic field2, migration slot read)
- tower_instance_test.go: mostly good; one timing check
- tower_leave.go: clean
- tower_membership.go: findings (opaque Load/Owner/Identity; marshal panics)
- tower_membership_test.go: valuable (hardware)
- tower_observation_ownership_test.go: valuable
- tower_players.go: findings (Identity[24:32], magic 24, unused generality)
- tower_players_test.go: hand decoders
- tower_recovery.go: findings (dead towerJoinResultEpoch, unused exclude, duplicated delta builder)
- tower_recovery_test.go: good
- tower_reservation_release.go: duplicated in mission_group.go
- tower_reservation_release_test.go: good
- tower_retail_recovery_test.go: good; tests dead function
- tower_sensor_ownership.go: twin of missionRoomSensorOwners; partial-publish
- tower_shared_lifecycle_test.go: good; bit-41 coupling
- tower_shared_state.go: findings (entity pool leak, magic authority maps, literal FNV hash, magic 24, raw kinds)
- tower_transition_order_test.go: good; size heuristic
- trace.go: 2 findings (conn_index omitempty, FrameOffset placeholder)
- trace_test.go: clean
- undying_mind.go: hard-coded waypoints; duplicated helpers
- undying_mind_native_terminal_test.go: valuable
- undying_mind_population.go: per-mission fixed-actor type
- undying_mind_test.go: smoke and tautological parts
- undying_quest_binding_test.go: valuable
- vendor_purchase.go: 1 low finding
- vendor_purchase_test.go: valuable
- venus_actor_identity_test.go: valuable
- venus_devices_test.go: fine; duplicated by will_of_crota test
- venus_strike_variant_test.go: fine; duplicated by winters taken test
- warmind_amplifier_projection.go: hard-coded waypoint
- warmind_amplifier_projection_test.go: good
- warmind_bindings.go: clean
- warmind_defense.go: orphan comment / wave workaround
- warmind_defense_test.go: good (native frames and mutations)
- warmind_initialization.go: unsourced demand annotations
- warmind_initialization_test.go: brittle magic counts
- warmind_objectives.go: magic incident numbers/lengths; wave table duplicated with JS
- warmind_pipe_encounters.go: clean
- warmind_pipe_encounters_test.go: valuable; Payload[21:] offset
- warmind_piperoom.go: clean
- warmind_piperoom_test.go: good
- warmind_scan.go: clean
- warmind_scan_test.go: polling sleep
- warmind_sparrow.go: untested session path
- warmind_sparrow_test.go: good (builders only)
- warmind_test.go: one low-signal test
- weekly_completion_awards.go: untested
- will_of_crota.go: duplicated door helpers, hard-coded waypoints
- will_of_crota_checkpoint_test.go: good
- will_of_crota_population.go: re-implements missionEncounter
- will_of_crota_test.go: smoke and duplicated door test
- winters_run.go: twin of winters_run_taken.go
- winters_run_checkpoint_test.go: good
- winters_run_checksum_test.go: valuable
- winters_run_population.go: twin of taken population
- winters_run_taken.go: twin; coffin/waypoint drift
- winters_run_taken_population.go: fragile prefix
- winters_run_taken_test.go: smoke and duplicated alias test
- winters_run_terminal_test.go: valuable
- winters_run_test.go: smoke
- wolves_gambit.go: per-call spec rebuild; reconstructed insertion
- wolves_gambit_actor_generation_test.go: valuable
- wolves_gambit_hud_test.go: valuable
- wolves_gambit_population.go: per-mission fixed-actor type
- wolves_gambit_preload.go: WORKAROUND finding
- wolves_gambit_preload_test.go: heavily implementation-coupled
- wolves_gambit_test.go: mostly fixture-backed; misplaced tests, hand decoder, count change-detector
- world_authority.go: opaque reset/slice bytes; unbounded record length on write
- world_authority_test.go: valuable
- world_capacity.go: clean
- world_capacity_test.go: valuable
- world_globals_state.go: Parse used only by tests
- world_load_state.go: typed codecs bypassed by callers
- worlds_grave.go: hard-coded waypoints/filter; unverified passage target
- worlds_grave_population.go: per-mission fixed-actor type
- worlds_grave_primary_pickup_test.go: valuable (bit-string rebasing is fragile but documented)
- worlds_grave_test.go: mostly good; tautological first block

---
<!-- files: v2/internal/db/account_boundary_test.go .. v2/internal/db/mission_quests.go -->
# Chunk 20 findings

## Summary
`v2/internal/db` (account, award, import, migration, copy files) is in good shape on the main correctness axes. Mutations run in one transaction per attempt behind `retryWrite`/`retryValue`. Receipts make retries idempotent. SQLite and PostgreSQL differences are confined to locking (`FOR UPDATE` and the `UPDATE x=x` idiom) and DDL. CI runs both backends (`.github/workflows/ci.yml:47`). `go vet ./v2/internal/db/` is clean.

Worst problems:
1. Importing a Bungie account into an account that already has a currency row silently keeps the old balance, yet still counts the currency as imported.
2. The migration wrapper re-runs today's inventory-order repair, which scans every receipt and assigns orders, before *any* pending migration, forever.
3. `durableTables` (the offline copy list) is hand-maintained, and no test checks it against the schema.
4. The Destiny snapshot/command JSON is mirrored in at least 5 ad-hoc structs, even though db already imports `game.Snapshot`/`game.Command`.
5. No production character deletion exists, but `ErrCharacterLimit` tells users to delete a character. Tests simulate deletion with raw SQL.
6. Five near-identical "empty credit receipt cannot credit a later acquisition" tests.

No BUG-HIGH found.

## Findings

### [BUG-MED] [BUG] Account import silently discards Bungie currency balances when the local account already has a row, and reports them as imported
- Location: v2/internal/db/import_account.go:55-58
- Detail: `INSERT INTO account_currencies(...) VALUES(?,?,?) ON CONFLICT(account_id,public_hash) DO NOTHING` is followed by an unconditional `result.ImportedCurrencies++`. Glimmer rows are created by ordinary play:
  - activity_awards.go:223-229 (activity Glimmer upsert)
  - account_weekly_awards.go:88 (`grantCappedAccountCurrencyTx`)
  - quest rewards and dismantles
- Concrete scenario: an RPCN player opens a chest or claims a quest, then imports their Bungie account. The 12,345 Glimmer from the export is dropped with no warning, and the result JSON still says `importedCurrencies: N`.
- The tests only cover a fresh account (import_compatibility_test.go:112-122) and the re-import "does not rewind" case (import_account_test.go:99-101).
- Suggested fix: decide the policy explicitly: max(existing, imported), additive, or reject. Use `RowsAffected()` to count real imports, and add a warning when an existing balance wins. Add a test that imports into an account with a pre-existing Glimmer row.
- Confidence: confirmed (code path). The policy intent is ambiguous.

### [BUG-LOW] [BUG] `GrantMissionWeaponOnce` scans a nullable `character_id` into `string`
- Location: v2/internal/db/mission_item.go:69-72
- Detail: `SELECT owner_account_id, character_id FROM items WHERE runtime_key_hex=?` scans into `owner, character string`. `TransferItem` to vault sets `character_id=NULLIF(?,'')` (api.go:153).
- Failure: if the item exists with `character_id` NULL and there is no `mission_item_grants` receipt (for example legacy data, or receipt JSON lost), the Scan fails with "converting NULL to string". That is a permanent, non-retryable error for the mission event.
- Suggested fix: use `coalesce(character_id,'')`, as debug_inventory_mutation.go:39 already does.
- Confidence: likely (requires receipt-less legacy row).

### [BUG-LOW] [BUG] Participant re-admission keeps the original `admitted_at_unix_milli`
- Location: v2/internal/db/game_participants.go:70-71 (`ON CONFLICT(instance_id,character_id) DO UPDATE SET active=1`); consumer at :114-119
- Detail: `validateParticipantAwardTx` accepts only commands issued at or after `admitted`. A guest who departs and re-joins keeps the first timestamp. Any `activity.xp` command naming that participant that was issued while it was departed therefore becomes claimable after re-admission.
- Impact is bounded: completion commands block admission (:62-66), and the runtime likely stops issuing XP for departed peers.
- Suggested fix: on re-activation, also set `admitted_at_unix_milli=excluded.admitted_at_unix_milli` (or store a departure epoch).
- Confidence: possible.

### [BUG-LOW] [BUG] Deferred delivery auto-equip bypasses equip eligibility
- Location: v2/internal/db/activity_awards.go:499-511
- Detail: `EquipEmptyBucketsOnDelivery` sets `container='equipped'` and inserts `character_equipment` without `itemEquipEligibility`/`exoticEquipEligibility` (equip_eligibility.go:45,102). It also never recomputes light/power, unlike api.go:193-223.
- Today the only producer is server policy (ship rewards per the test activity_awards_test.go:337), so the risk is low. A future exotic or class-restricted reward would bypass the rules.
- Suggested fix: run the shared eligibility check and the light recompute, or restrict the flag to buckets with no eligibility rules.
- Confidence: possible.

### [MED] [WORKAROUND] Migration wrapper injects today's repair (`initializeReferenceOrdersTx`) before any pending migration
- Location: v2/internal/db/migrations.go:13-31
- Detail: for the first non-adopt pending step, every startup with *any* pending migration runs `vendorPurchasesSchema` and `initializeReferenceOrdersTx`. That function (reference_order.go:62-140) scans all `selected_item_references`, `activity_awards` and `bounty_claims` receipts, raises counters, and assigns orders to `meta1 IS NULL` refs.
- Consequences:
  - Each future appended migration (e.g. `durable-game-participants`) silently re-runs a data repair outside its own named migration.
  - Old repair migrations call live helpers (`grantItemTx`, `rebuildCharacterReferencesTx`), so their behavior changes whenever those helpers change. The comment at :17-21 acknowledges this.
  - The same function is also migration 10 (:53), so fresh stores run it twice.
- Root-cause question: which legacy repairs (steps 2-9) actually need the order table? If only those, gate the preparation on `i < recover-inventory-order-counter`. Otherwise freeze the legacy repairs as no-ops for DBs created after versioning.
- Suggested fix: scope the pre-step to the specific legacy migrations, or make each legacy migration call `initializeReferenceOrdersTx` itself. Long term, retire bodies of pre-versioning repairs (keep names, since `persistence.Migrate` matches by name).
- Confidence: confirmed (behavior). Severity is design risk.

### [MED] [INCOMPLETE] `durableTables` is a manual list with no completeness check
- Location: v2/internal/db/copy.go:11
- Detail: `CopyTo` copies only listed tables. New tables are added in many files (account_weekly_awards.go:11, activity_checkpoints.go:14, game_participants.go:15, migrations.go schemas, reference_order.go:13, etc.), and nothing enforces that a new durable table is added here.
- Current state: all 58 `CREATE TABLE` names are listed, except the intentionally ephemeral `activity_sessions`, `api_authorizations`, `debug_events`, `login_sessions`, `login_session_keys` and `resource_sequences`.
- A forgotten table would make `d1-db-copy` (v2/cmd/d1-db-copy/main.go:43) silently drop player state.
- Suggested fix: add a test that enumerates tables (`sqlite_master` / `information_schema.tables`) and asserts each is either in `durableTables` or in an explicit `ephemeralTables` list. Also, the PostgreSQL identity reset (:77-81) handles only `item_plugs`; derive it from the schema as well.
- Confidence: confirmed (no such test; `rg sqlite_master|information_schema` in db finds nothing).

### [MED] [DUPLICATION] Ad-hoc mirrors of `game.Snapshot` / `game.Command` instead of the real types
- Location:
  - v2/internal/db/heroic_strike_awards.go:5-12 (`completionAwardCommand`, a field-for-field copy of game/runtime.go:39-47 `game.Command`)
  - activity_awards.go:106-112
  - game_participants.go:49-53
  - mission_quests.go:66
  - Outside the chunk: public_event_checkpoints.go:30, warmind_sparrow.go:45, quest_combat_facts.go:236
- Detail: db non-test files already import `internal/game` and decode `game.Snapshot` (quest_combat_facts.go:66,84; quest_native_results.go:44; relic_warsats.go:79; strike_quest_credit.go:53). `game` imports `db` only in tests, so there is no cycle. If a JSON tag changes in `game.Command`, the mirrors silently decode zero values. For example, `IssuedAtUnixMilli` becoming 0 disables Heroic/Nightfall weekly awards with no error.
- Suggested fix: decode `game.Snapshot` everywhere, and add one helper `loadAdmittedInstanceTx(ctx, tx, instanceID, account, character, requireActive)`. It would cover the lock + read + `gameParticipantTx` sequence repeated in activity_awards.go:98-122, mission_quests.go:59-76 and game_participants.go:38-69.
- Confidence: confirmed.

### [MED] [INCOMPLETE] No production character deletion, but users are told to delete one
- Location: v2/internal/db/store.go:20 (`ErrCharacterLimit` text "delete a character before creating or importing another"); test-only deletion in character_limit_test.go:76,83 and runtime_keys_test.go:42,250
- Detail: `rg "DELETE FROM characters"` finds only tests. Once an account hits 3 characters, there is no API to free a slot.
- Raw deletion semantics are also untested against invariants. `items.character_id ON DELETE SET NULL` (migrations.go:209) leaves orphaned `container='equipped'/'backpack'` items with NULL character. The pending-reward triggers (migrations.go:430-437, dialect.go:61-65) would abort the SET NULL cascade for an item with a pending reward.
- Suggested fix: implement `DeleteCharacter` with an explicit item policy (delete character-bound items, keep vault). Test it instead of using raw SQL.
- Confidence: confirmed.

### [LOW] [DUPLICATION] Glimmer hash literal `3159615086` and two different capped-credit implementations
- Location:
  - activity_awards.go:218-231 (inline `CASE` upsert, cap 25000)
  - quest_rewards.go:16 (`questGlimmerHash, questGlimmerCap`) used via `grantCappedAccountCurrencyTx` (account_weekly_awards.go:84; item_dismantles.go:157)
  - demo_inventory.go:169 and store.go:383 (raw literal)
- Detail: the activity path writes the requested `award.Glimmer` into the receipt, not the credited amount, while quest and dismantle receipts record the credited amount. Same currency, two semantics.
- Suggested fix: name one `investment.GlimmerHash`/cap. Route activity Glimmer through `grantCappedAccountCurrencyTx` and store the credited amount.
- Confidence: confirmed.

### [LOW] [DUPLICATION] Three row-locking idioms
- Location:
  - `UPDATE ... SET x=x`: account_enum_state.go:71, account_weekly_awards.go:91, demo_inventory.go:40, mission_item.go:29
  - PostgreSQL-gated `SELECT ... FOR UPDATE`: activity_awards.go:442-447, debug_inventory_mutation.go:27-30, game_participants.go:41-44, import_history.go:16-19
  - `lockQuestCharacterTx` (quest_transitions.go:24)
- Detail: all three are correct under SQLite immediate transactions plus PostgreSQL serializable isolation. The inconsistency makes it hard to audit which mutations serialize on the account row versus the character row. For example, `deliverActivityAwardAttempt` locks only the character, while `ApplyActivityAward` locks account and character.
- Suggested fix: one `lockCharacterTx`/`lockAccountTx` pair.
- Confidence: confirmed.

### [LOW] [DUPLICATION] Heroic and Nightfall completion helpers are twins
- Location: v2/internal/db/heroic_strike_awards.go:18-39; v2/internal/db/nightfall_strike_awards.go:8-30
- Detail: identical "find the committed `activity.complete` command matching `CompletionCommandID` with `IssuedAtUnixMilli>0`" loop. The Nightfall variant also `panic`s on a missing catalog entry (:19), from inside a DB transaction.
- Suggested fix: `committedCompletionTime(award, pending) (int64, bool)`. Return an error instead of panicking.
- Confidence: confirmed.

### [LOW] [INCOMPLETE] Hard-coded progression layout size 37 in import
- Location: v2/internal/db/import_progressions.go:66 (`VALUES(?,37)`); twin uses `len(investment.ProgressionDefinitions())` at progression_baseline.go:17,47
- Detail: correct today (import_progressions.json has 37 definitions). If the catalog grows, imported characters get a smaller layout, and `addRewardProgressionTx` (progression_baseline.go:139, `p.slot<l.entry_count`) rejects rewards to new slots.
- Suggested fix: use the computed count.
- Confidence: confirmed.

### [LOW] [INCOMPLETE] Unscoped `AccountCurrencies` creates `local-account` as a side effect of a read
- Location: v2/internal/db/import_account.go:120-131
- Detail: with no account view, it calls `EnsureDefaultAccount`. That inserts the captured demo identity (`4000000007bad13f`, `0000f1376a2dc728`) even in a multi-account RPCN database, then returns that account's balances. Compare `CurrentAccount` (account_scope.go:23-32), which returns `ErrAmbiguousAccount`.
- Production callers are scoped today (bap/resource_state.go:387, bap/inventory_mutation.go:90, destinyapi), so this is a latent hazard.
- Suggested fix: use `CurrentAccount` semantics, or require a view.
- Confidence: confirmed (latent).

### [LOW] [ARTIFACT] Captured demo membership constant repeated as a literal
- Location: account_identity.go:21,32,51 and store.go:298,513,953 (`"4000000007bad13f"`, `"0000f1376a2dc728"`); also used in the test auth_test.go:105
- Detail: the parent key reserved for the legacy demo account is captured hardware data, spread across 6 literals.
- Suggested fix: a named `demoAccountParentKey` / `demoServiceToken` constant with provenance.
- Confidence: confirmed.

### [LOW] [WORKAROUND] Triggers are installed only by `adopt-game-schema`
- Location: migrations.go:144-156, 424-438; dialect.go:55-66
- Detail: SQLite uses `CREATE TRIGGER IF NOT EXISTS`, and the triggers are only run in migration 1. Any edit to the trigger bodies never reaches existing databases on either backend. This is the same trap the comment at migrations.go:118-119 calls out for tables.
- Suggested fix: comment that trigger changes require a new named migration (drop + create), or move triggers into their own migration.
- Confidence: confirmed.

### [LOW] [BUG] Errors swallowed and replaced in `APIMutate`
- Location: v2/internal/db/api.go:38-41 (`lockQuestCharacterTx` error becomes "character not owned"); :60-62 (any Scan error becomes "item not owned"); :145-147 is dead (`e` was already checked in both branches)
- Detail: serialization retries still work, because `persistence.ObserveError` captures 40001. Other DB failures (connection loss, malformed JSON in a joined row) are misreported to API clients as ownership errors.
- Suggested fix: map `sql.ErrNoRows` and ownership mismatch to the user message, and wrap everything else.
- Confidence: confirmed.

### [LOW] [INCOMPLETE] Postmaster pull unimplemented
- Location: v2/internal/db/api.go:188-189 (default "unsupported mutation"); asserted by account_boundary_test.go:304-343
- Detail: imports place items in `postmaster` (import.go:240-242), but there is no API action to retrieve them.
- Confidence: confirmed.

### [LOW] [BUG] `AcknowledgeAnnouncement` CAS failures are invisible
- Location: v2/internal/db/announcements.go:28-33
- Detail: both the `ON CONFLICT DO NOTHING` insert and the `UPDATE ... AND revision=?` return nil when nothing changed, so callers cannot tell stale from applied. This is acceptable if intentional, but no `RowsAffected` result is surfaced.
- Confidence: confirmed.

### [LOW] [BYTESTREAM] Magic numeric constants in dismantle/appearance code
- Location:
  - item_dismantles.go:136 (`definition.ItemType != 3`; investment.ItemTypeWeapon exists, used at equip_eligibility.go:107)
  - :174 (`TierType == 5 || 6`; investment.TierExotic exists)
  - :175 (raw kind `37368` relic component)
  - appearance.go:17 (`start = 27` bit offset for 808017fc race/gender/class)
  - mission_quests.go:223,231,242 (`500` XP ×3)
  - game_participants.go:126 (`Amount > 250`)
- Suggested fix: named constants. Derive the 27-bit offset from the 808017fc codec in internal/bapwire.
- Confidence: confirmed.

### [LOW] [BUG] Ignored errors in import
- Location:
  - import.go:112 and :149-150 (`json.Marshal` errors discarded; `progression_json` could become `""` if `c.Raw` were invalid)
  - import.go:230 (`layout, _ := InventoryLayout(...)`; an unknown vault bucket yields "exceeds vault bucket N capacity" with capacity 0)
  - appearance_view.go:19,33 (`json.Unmarshal` errors ignored, so a malformed profile reads as grimoire 0 / no customization)
- Also: import.go:246-248 `DELETE ... container='equipped'` is effectively dead, since starter items were already deleted at :124 and `equipped[name]` guards duplicates.
- Confidence: confirmed (low impact).

### [LOW] [INCOMPLETE] `activity_awards` table stores two receipt types
- Location: mission_quests.go:106 (stores `MissionQuestResult` under event `mission-quest-progress` in `activity_awards`)
- Detail: `ActivityAwardReceipt(…,"mission-quest-progress",…)` would decode it into `ActivityAward`. `initializeReferenceOrdersTx` (reference_order.go:92-104) also parses all `activity_awards` rows generically. This works today because the unknown fields are ignored, but it is fragile.
- Suggested fix: a dedicated receipt table, or a type discriminator.
- Confidence: confirmed.

## Tests

### Low-value / implementation-coupled tests
- **Near-duplicates (5 copies of one test shape):**
  - chalice_quest_credit_test.go:102 `TestChaliceEmptyCreditReceiptCannotCreditLaterAcquisition`
  - main_story_quest_credit_test.go:110 `TestMainStoryEmptyCreditDoesNotApplyToLaterQuestAcquisition`
  - main_story_quest_credit_test.go:137 `TestQueensRansomUnownedCreditCannotApplyAfterLaterAcquisition`
  - (outside chunk) saber_sleeper_credit_test.go:105, strike_quest_credit_test.go:67

  Each commits a completed snapshot, applies empty credit, acquires the quest, and asserts no retroactive credit. Rewrite as one table-driven test.
- **Chalice and main-story credit tests share the same body:** chalice_quest_credit_test.go:12-100 and main_story_quest_credit_test.go:14-108 run the same unfinished/wrong-activity/missing-outbox/earned trial loop. Merge them into one table.
- **auth_test.go:73 `TestCrossConnectionSequenceAllocation`:** on SQLite it silently `return`s after a trivial upsert (:92-94), so half the CI matrix reports a pass for nothing. Use `t.Skip`, as concurrency_test.go:23-25 does.
- **mission_item_test.go:35,50 (`len(items) != 14`, `count != 13`):** magic totals coupled to the demo seed inventory size, so any demo inventory change breaks the test. Assert relative deltas instead. Keep the rest.
- **activity_awards_test.go:247 `TestAllStoryMissionPoliciesAtCompletionBoundary`:** hard-coded XP table restates catalog values (a change detector). Keep it only if those numbers are capture evidence; cite the source.
- **import_compatibility_test.go:98-107:** expected talents come from calling `importTalents` (the implementation) on the original. This is acceptable as an invariant ("normalization did not change talents") but is not an independent check.
- **account_scope_test.go:13:** positional `INSERT INTO accounts SELECT ...` depends on column order. On SQLite DBs upgraded by account_parent_migration.go, `parent_key_hex` moves to the last column. It only works on fresh stores; name the columns.
- **import_history_test.go:79-81, 95, 103-104, 139:** ignored `json.Unmarshal` and `ExecContext` errors in test setup. Not vacuous today, but they should be checked.
- **demo_baseline_test.go:42:** the comment says "Version6" while the code deletes migrations >= 8 and the subtest is named `materialized_v7`. The labels are confusing.
- **Large legacy-repair suites:** demo_baseline_test.go (whole file) and migrations_test.go:92. These are meaningful, but they test repairs for pre-versioning dev DBs tied to the captured `titan-light8` demo. Retire them together with those migration bodies if pre-versioning DBs are no longer supported.

### Valuable tests (keep)
- activity_awards_test.go: receipt/rollback/retry (`TestActivityAwardReceiptAndRollback`), deferred delivery collision rollback, variant identity.
- activity_checkpoints_test.go: epoch/expiry semantics, including copy.
- bounties_test.go: concurrent claim exactly once, key retirement, restart.
- collectible_awards_test.go: concurrent discovery once, glimmer cap including an over-cap balance.
- heroic_strike_awards_test.go: account allowance across characters, weekly boundary, cap rollback, copy.
- game_participants_test.go / game_participants_migration_test.go: guest authority boundaries; append-only migration position.
- migrations_test.go: failed migration rolls back DDL, data and history; concurrent startup runs once; unnamed history rejected.
- import_fidelity_test.go `TestImportAppearanceConvertsHashesAndReportsUnexportedChannels`: decodes bits independently of the encoder.
- import_account_test.go / import_fidelity_test.go: full rollback on failure, idempotent re-import.
- concurrency_test.go: cross-pool PostgreSQL concurrency, single RPCN identity under race.
- account_boundary_test.go / account_scope_test.go: cross-account read/write isolation.
- item_dismantles_test.go: rejection caching and overflow rollback.

### Missing behavior coverage
- `durableTables` versus actual schema completeness (see MED finding).
- Account import into an account with existing currency rows (see BUG-MED).
- Participant depart, then re-admit, then claim an award issued while departed.
- `GrantMissionWeaponOnce` when the item exists in the vault (NULL `character_id`).
- `DeliverActivityAward` with `EquipEmptyBucketsOnDelivery` for a class-restricted or exotic item.
- Character deletion semantics: orphaned items, pending-reward trigger interaction (no production path exists).

## Files reviewed
| File | Verdict |
| --- | --- |
| account_boundary_test.go | valuable; 1 incomplete-feature note (postmaster) |
| account_enum_state.go | clean |
| account_history.go | clean |
| account_history_test.go | clean |
| account_identity.go | 1 finding (artifact literal) |
| account_offers.go | clean |
| account_offers_test.go | clean |
| account_parent_migration.go | clean (SQLite column moves to end; see test note) |
| account_scope.go | clean |
| account_scope_test.go | 1 test note (positional INSERT) |
| account_weekly_awards.go | clean; part of the glimmer duplication finding |
| activity_awards.go | 4 findings (delivery eligibility, glimmer duplication, snapshot mirror, lock idiom) |
| activity_awards_test.go | valuable; 1 change-detector note |
| activity_checkpoints.go | clean |
| activity_checkpoints_test.go | valuable |
| announcements.go | 1 finding (silent CAS) |
| announcements_test.go | clean |
| api.go | 2 findings (swallowed errors/dead check, postmaster) |
| api_oauth.go | clean |
| api_test.go | clean |
| appearance.go | 1 finding (magic bit offset) |
| appearance_test.go | clean |
| appearance_view.go | 1 finding (ignored unmarshal) |
| auth.go | clean |
| auth_test.go | 1 test finding (silent SQLite return) |
| bounties.go | clean |
| bounties_test.go | valuable |
| chalice_quest_credit_test.go | duplication (tests) |
| character_history.go | clean |
| character_history_test.go | clean |
| character_limit_test.go | depends on raw-SQL delete (incomplete feature) |
| collectible_awards_test.go | valuable |
| concurrency_test.go | valuable |
| copy.go | 1 finding (no completeness check; PostgreSQL sequence reset hard-coded) |
| debug_inventory_mutation.go | clean (debug-only; heavily used by tests as a delete helper) |
| debug_inventory_mutation_test.go | clean |
| demo_baseline.go | clean (legacy repair) |
| demo_baseline_test.go | valuable but legacy-scoped; comment mismatch |
| demo_inventory.go | glimmer literal |
| dialect.go | trigger note |
| equip_eligibility.go | clean |
| game.go | clean |
| game_participants.go | 2 findings (re-admit timestamp, snapshot mirror) |
| game_participants_migration_test.go | valuable |
| game_participants_test.go | valuable |
| helmet.go | clean |
| heroic_strike_awards.go | 2 findings (mirror struct, twin helper) |
| heroic_strike_awards_test.go | valuable |
| import.go | 1 finding (ignored errors, dead delete) |
| import_account.go | 2 findings (currency drop BUG-MED, unscoped side effect) |
| import_account_test.go | valuable |
| import_appearance.go | clean |
| import_compatibility_test.go | 1 note (semi-tautological talent check) |
| import_dyes.go | clean |
| import_fidelity_test.go | valuable |
| import_history.go | clean |
| import_history_test.go | ignored errors in test |
| import_progressions.go | 1 finding (hard-coded 37) |
| import_quests.go | clean |
| import_references.go | clean |
| import_talents.go | clean |
| item_dismantles.go | 1 finding (magic numbers) |
| item_dismantles_test.go | valuable |
| main_story_quest_credit_test.go | duplication (tests) |
| migrations.go | 2 findings (repair injected before every pending migration, triggers only in adopt) |
| migrations_test.go | valuable |
| mission_item.go | 1 finding (NULL scan) |
| mission_item_test.go | magic-count note |
| mission_quests.go | 2 findings (mixed receipt table, 500 XP literals, snapshot mirror) |

---
<!-- files: v2/internal/db/mission_quests_test.go .. v2/internal/db/runtime_keys.go -->
# Chunk 21 findings

## Summary
The quest/relic/progression persistence layer is careful about transactions. Every mutation runs inside `retryWrite`/`retryReceipt` with idempotent receipts. Nested queries never run while `rows` is still open on a tx, which would otherwise fail on pgx. SQLite/PostgreSQL divergence is limited to `FOR UPDATE` and the account `UPDATE ... RETURNING` lock, and both are deliberate. `go vet ./internal/db/` is clean.

Main problems:
1. Native loot allocations are deduplicated by EventID, not by native occurrence. A Dvalin drop for the same kill is deduplicated by occurrence, so the two paths disagree.
2. The daily and weekly progression windows are added to forever and never reset. A test encodes this behaviour.
3. The Dvalin/relic chain is hard-coded as raw kinds, flags, vendor/slot numbers and SQL ranges in the db layer, shadowing (and partly overriding) the `investment` relic catalog.
4. The same machinery is copied across many files: owned-snapshot loading, idempotent receipt lookup, binding→objective changes and acquisition loops.
5. Several exported APIs and branches are only exercised by tests or are dead.

## Findings

### [BUG-MED] [BUG] Quest loot allocation keyed by EventID; an alias of the same native kill allocates a second bauble
- Location: v2/internal/db/quest_loot.go:153-242 (`allocateQuestLootTx`), v2/internal/db/quest_combat_facts.go:125-141 (identity = sha256(instance+EventID)); contrast v2/internal/db/relic_drops.go:25-35
- Detail: `RecordQuestPersonalKill` deduplicates only on `native-combat/sha256(InstanceID\x00EventID)`. `allocateQuestLootTx` never checks whether an allocation already exists for the same `(instance, lifetime, SourceCharacter, SourceSerial)`. The bap caller builds EventID from `role`, `resourceJoinGeneration` and `combatAdmissionIdentity` (v2/internal/bap/mission_combat_identity.go:46). So the same native serial reported under another join generation or socket gets a new EventID and a second loot slot plus nonce. Each later pickup increments the objective by `Quantity` again. The Dvalin path explicitly deduplicates by occurrence (`dvalin-v1/%s/%s/%016x/%08x`, "Another authenticated service already decided this occurrence"), so the code itself expects aliases to happen.
- Evidence: in relic_drops_test.go:40-44 the alias EventID "other-service-alias" is correctly suppressed for Dvalin. No equivalent check or test exists for loot.
- Suggested fix: add a unique index or receipt keyed by `(character_id, instance_id, lifetime_id, source_serial)` for loot allocations, mirroring the Dvalin occurrence identity. Add an alias-EventID test to quest_loot_test.go.
- Confidence: possible. It depends on whether a single native serial can be re-reported with a different identity, which the Dvalin comment implies.

### [BUG-MED] [INCOMPLETE] Daily/weekly progression windows are never reset
- Location: v2/internal/db/progression_baseline.go:129-150 (`addRewardProgressionTx` adds `amount` to value0, value1 and value2); v2/internal/db/nightfall_strike_awards_test.go:133
- Detail: The import maps `(value0, value1, value2)` to `(Current, Daily, Weekly)` (import_progressions.go:69). No code path anywhere in db or bap resets value1/value2 at the daily or weekly boundary (grep for resets found none). The Nightfall test awards 500 rep in two different weeks and asserts `{1000,1000,1000}`, so the weekly window carries over between weeks and the test locks this in.
- Suggested fix: store the window period with the row, and zero value1/value2 when the daily/weekly boundary (`DestinyWeeklyReset`, `investment.NextDailyReset`) has passed before adding. Fix the test expectation.
- Confidence: likely. This assumes the PS3 triple really is (total, daily, weekly) as the import mapping states.

### [MED] [BYTESTREAM] Relic chain policy hard-coded as magic numbers in the db layer, duplicating `investment` catalog
- Location:
  - v2/internal/db/relic_activity_rewards.go:37 (`raw_bap_kind BETWEEN 37353 AND 37374`), :72 (`policy.AwardKind == 37367` special case)
  - v2/internal/db/relic_components.go:15-28 (37367..37371 → flags 5094..5098 switch), :48 (`items[37366]`)
  - v2/internal/db/relic_drops.go:64 (12-kind exclusion list), :69 (flags 4803/5080/5978)
  - v2/internal/db/relic_turn_ins.go:92 (progression slot `27` "Installed progression2335631936"), :132 (`334,335,336,337` duplicates `RelicTurnInPolicies()[0..3].CompletionFlag`), :154/:161 (4803/5080), :173 (37372)
  - v2/internal/db/relic_warsats.go:41-50 (planet → activity/kind table), :91 (`raw_bap_kind=37366`)
  - v2/internal/db/quest_vendor_actions.go:516 (`vendor == 25`)
- Detail: `investment.RelicActivityRewardFor("the-archive")` declares `RequiredItem: 37366, CompletionFlag: 5094, BlockedFlags: 5094`. The db layer ignores those fields: it branches on `AwardKind == 37367` into `applyRelicComponentRewardTx`, which re-derives the same data from its own switch. A catalog edit would silently have no effect. The Gunsmith slot `27` should come from `investment.ProgressionByHash(2335631936).Slot`.
- Suggested fix: move the component map, core/Dvalin kinds, unlock flags, Warsat planet table and vendor index into `investment` (`RelicComponentPolicy`, `RelicChain`, and so on). Have the db code read only catalog values, and fail at init if the catalog is inconsistent.
- Confidence: confirmed.

### [MED] [WORKAROUND] Generic eligibility evaluator special-cases runtime flag 5080
- Location: v2/internal/db/quest_eligibility.go:177-185
- Detail: `if known && value != 3 && flag.RuntimeID == 5080 { ready := relicCoreReadyTx(...); if ready { value = 3 } }`. The generic three-valued predicate evaluator synthesizes a flag value that `reconcileRelicUnlocksTx` (relic_turn_ins.go:161) would otherwise persist. Presumably this exists so the read-only `ListQuestVendorActions` agrees before reconcile runs, but there is no comment. It also contradicts "only persisted, earned history" (relic_turn_ins.go:115).
- Root-cause question: why isn't reconcile run before read paths? Do read-only listings need derived flags at all? Evidence would come from the bap call order: whether `ReconcileQuestConditions` always runs before vendor listing or eligibility.
- Suggested fix: express derived flags as a catalog-declared "derived flag" hook, or reconcile before listing. At minimum, name the constant and add a comment.
- Confidence: confirmed (code), possible (intent).

### [MED] [DUPLICATION] Same per-source machinery copied across quest files
- Location / twins:
  - Combat binding match: `questCombatBindingMatches` (quest_loot.go:80-90) is re-implemented inline in quest_combat_facts.go:154-163 in the same package.
  - Acquisition loop (match binding → eligibility → ambiguity check → acquire → append): quest_activity_start.go:69-98, quest_combat_facts.go:152-185, quest_acquisition.go:195-223.
  - Binding → `[]QuestObjectiveChange{Hash, Target}`: quest_facts.go:203-223, quest_facts.go:455-460, quest_native_results.go:122-131, quest_purchases.go:187-196.
  - "No quest_progress row: skip unless every objective is set": quest_facts.go:229-238, quest_purchases.go:200-207, quest_native_results.go:161-164.
  - Idempotent receipt lookup (SELECT request_json, receipt_json; compare request bytes; unmarshal; return applied=false): quest_activity_start.go:53-66, quest_combat_facts.go:128-141, quest_facts.go:170-183, quest_loot.go:345-358, quest_purchases.go:121-137, quest_vendor_actions.go:300-317, relic_warsats.go:62-75, quest_native_results.go:88-97.
  - Owned admitted instance load (SELECT state_json → game.Snapshot → gameParticipantTx): quest_activity_start.go:33-46, quest_combat_facts.go:89-102, quest_native_results.go:50-62, quest_loot.go:256-267 and :329-339, quest_facts.go:89-102.
  - "Active selected quest item" JOIN SQL: quest_eligibility.go:51, quest_facts.go:307, quest_rewards.go:132, quest_loot.go:274, quest_native_results.go:221, quest_vendor_actions.go:117, relic_activity_rewards.go:33.
  - Class name table `[]string{"titan","hunter","warlock"}[ClassType]`: quest_eligibility.go:97, quest_talents.go:73, quest_purchases.go:54, quest_rewards.go:189, quest_vendor_actions.go:193, plus import.go:108, talent_upgrades.go:101, subclass_xp.go:60.
  - native_history/unlock-flag read-modify-write: progression_baseline.go:77-127 (zero-fills a missing history) vs quest_native_flags.go:81-125 (`StoredCharacterHistory`). These are two writers of the same JSON with different missing-baseline semantics.
  - Imported-history "completed" check: quest_rewards.go:153-168 duplicates quest_eligibility.go:19-33.
- Suggested fix: create helpers `ownedActivitySnapshotTx`, `loadReceipt[T](tx, table, key, request)`, `bindingObjectiveChanges(def, bindings)`, `acquireMatchingPoliciesTx(match func(policy) bool)`, `activeQuestItemQuery`, `investment.ClassName(ClassType)`, and one `writeCharacterHistoryTx`.
- Confidence: confirmed.

### [LOW] [BUG] "Ambiguous acquisition" guards are effectively unreachable; catalog order picks the winner
- Location: v2/internal/db/quest_activity_start.go:87-90, v2/internal/db/quest_combat_facts.go:174-177
- Detail: Eligibility is evaluated after an earlier policy for the same parent was already acquired in this tx. `insertQuestStepTx` → `insertItemTx` (rebuild references) makes the parent active, so the second policy fails eligibility ("quest already owned") and `parents[...]` is never hit. If two policies were meant to be ambiguous, the first one in `QuestAcquisitions()` order silently wins.
- Suggested fix: evaluate all candidates first, then reject if more than one is eligible for a parent, then acquire.
- Confidence: likely.

### [LOW] [INCOMPLETE] `QuestReacquireAbandoned` path is dead and would not persist its receipt
- Location: v2/internal/db/quest_acquisition.go:96-102, :184
- Detail: No catalog policy uses `"reacquire": "abandoned"` (0 of 73 in quest_progression_policies.json). If one were added, `INSERT ... ON CONFLICT(character_id,quest_hash) DO NOTHING` would keep the original receipt while returning `changed=true` and a receipt for the new key. `validateQuestProgressPolicyTx` (quest_transitions.go:132-156) looks receipts up by `RuntimeKeyHex`, so the reacquired step would then fail with "explicit migration required" whenever its transition is unclassified.
- Suggested fix: remove the branch until it is needed, or key reacquisitions per request ID.
- Confidence: likely (latent).

### [LOW] [INCOMPLETE] Dead / unused surface
- `patrol-completed` fact kind: quest_facts.go:113-114 always errors, and no binding in quest_objective_events.json uses it (investment accepts it at quest_objective_events.go:61).
- `QuestFactRequest.PriorStepHash`, `SubclassHash` (quest_facts.go:37-38) are never set or read, but are serialized into the idempotency request JSON.
- These exported APIs are only called from tests: `ApplyQuestFact` (quest_facts.go:124), `ClaimQuestReward` (quest_rewards.go:48), `CompleteVendorQuestReward` (quest_rewards.go:398, with a misnamed `...Attempt` that is not a retry attempt) and `ApplyQuestVendorAction` (quest_vendor_actions.go:274; destinyapi tests only). Production uses `ApplyQuestVendorActionRequest` and the internal Tx functions.
- Suggested fix: unexport these or move them to test helpers, and delete the dead fields and branch.
- Confidence: confirmed (grep).

### [LOW] [BUG] Nondeterministic core lookup in Warsat decision
- Location: v2/internal/db/relic_warsats.go:91
- Detail: `SELECT created_at FROM items WHERE ... raw_bap_kind=37366 ...` uses `QueryRow` with no `ORDER BY`. If a character holds two cores (via import or debug), the eligibility clock comes from an arbitrary row, and the arbitrary choice can differ between SQLite and PostgreSQL.
- Suggested fix: use `ORDER BY created_at LIMIT 1`, or reject when more than one core exists (as `ownedQuestRelicsTx` callers do with `len(...) != 1`).
- Confidence: possible.

### [LOW] [BUG] Index-before-validate panics on catalog inconsistencies
- Location: v2/internal/db/relic_activity_rewards.go:109-110 (`ConsumeItem` with `RequiredItem==0` indexes `items[0][0]`); v2/internal/db/quest_native_values.go:123 and :167 (`values[stage.SourceSlot]` / `values[effect.SourceSlot]` before `applyQuestNativeValuesTx` validates the slot); v2/internal/db/nightfall_strike_awards.go:19 (runtime `panic` inside an award transaction).
- Suggested fix: validate the catalog at init in `investment`, and return errors here instead.
- Confidence: possible (current catalog is consistent).

### [LOW] [BUG] Public-event checkpoint load is not scoped and differs from save
- Location: v2/internal/db/public_event_checkpoints.go:24-47
- Detail: `Save` checks `s.accountID` and `script_hash == ""`. `Load` checks neither: an account-scoped store can read another account's patrol checkpoint by passing that account and character. A missing instance returns an opaque "unexpected end of JSON input", because `LoadGameState` returns `nil, nil`.
- Suggested fix: mirror the Save checks and return a typed not-found error.
- Confidence: confirmed (the only current caller uses the root store).

### [LOW] [BUG] Read-only listings open write-locking, unretried transactions
- Location: quest_loot.go:244-269 (`ListQuestLootState`), quest_parent_conflicts.go:87-104, quest_vendor_actions.go:502-581
- Detail: On SQLite `_txlock=immediate` makes these take the RESERVED write lock, which serializes them against all writers. On PostgreSQL they run at SERIALIZABLE without `retryWrite`, so a rare 40001 surfaces as a hard error.
- Suggested fix: wrap them in `retryValue`, or use a read-only tx option.
- Confidence: possible.

### [LOW] [DUPLICATION] Magic constants duplicated across layers
- Glimmer hash and cap: `questGlimmerHash, questGlimmerCap = 3159615086, 25000` (quest_rewards.go:16) duplicates activity_awards.go:218, store.go:383 and demo_inventory.go:169. Marks already live in `investment` (quest_rewards.go:14-15).
- Preferences wire limit: `len(next) > 1090` (preferences.go:72) vs `len(plain.Payload) > 1092` (bap/settings.go:67).
- Level cap `min(40, max(1, level))`: progression_baseline.go:70 and import_progressions.go:53. `> 40` at quest_rewards.go:447.
- Reward progression layout count: `len(investment.ProgressionDefinitions())` (progression_baseline.go:17) vs literal `37` (import_progressions.go:66).
- Loot category `5`: quest_loot.go:229 and :317.
- Suggested fix: use named constants in `investment`.
- Confidence: confirmed.

### [LOW] [ARTIFACT] Runtime-key allocation bases are capture-derived values
- Location: v2/internal/db/runtime_keys.go:26-27 (`0x200000000ef38648`, `0x60000019d457b198`)
- Detail: The comment acknowledges these are retained capture suffixes ("server allocation policy, not recovered retail identity subfields"). This is fine, but they are capture artifacts that have become the allocation base.
- Confidence: confirmed (acknowledged).

### [LOW] [INCOMPLETE] Migration step depends on live schema constants
- Location: v2/internal/db/runtime_keys.go:75-78
- Detail: The registered migration "recover-runtime-key-watermarks" executes the current `vendorPurchasesSchema` so that its UNION query works. A later migration "vendor-purchase-receipts" (migrations.go:62-65) creates the same table. Changing that constant would retroactively change an old migration.
- Suggested fix: freeze the DDL that old migration steps use.
- Confidence: confirmed.

### [LOW] [INCOMPLETE] Redundant re-locking and re-evaluation
- `reconcileQuestAcquisitionsTx` (quest_acquisition.go:202-213) locks the character and evaluates eligibility, then `acquireQuestTx` locks and evaluates again.
- `RecordQuestPersonalKill` (quest_combat_facts.go:279-289) locks and calls `questCombatInstanceTx`, and `applyQuestCombatFactTx` repeats both.
- `applyQuestProgressTx` → `claimQuestRewardTx` repeats the lock and the parent-conflict scan.
- quest_native_results.go:100-103 has a redundant `ActivityHash == 0` test.
- preferences.go:55-57 hides the `RowsAffected` error behind "preferences account unavailable".
- Confidence: confirmed (cost only).

## Tests
- Low-value / implementation-coupled:
  - reference_order_test.go:225 `DELETE FROM schema_migrations WHERE version>=9` and review_scope_test.go:83 `version>=11` hard-code migration ordinals. Inserting any earlier step silently changes which migrations rerun. Rewrite using the name-based subquery pattern from quest_purchase_behavior_test.go:159.
  - nightfall_strike_awards_test.go:133-137 asserts `{1000,1000,1000}` across two weeks, which encodes the missing weekly-window reset (see the BUG-MED above). Fix it together with the reset. Slot `17` (and `27` in relic_turn_ins_test.go:31) should come from `investment.ProgressionByHash`.
  - relic_drops_test.go:15-78 runs up to about 2200 real transactions. That is slow on PostgreSQL. It relies on the sha256 roll for the deterministically allocated character key and has a 1000-iteration "no drop while held" loop. Keep the behaviour, but cap the loop or precompute winning serials with the production hash function.
  - quest_rewards_test.go:77-130 (`TestQuestRewardsAllReportedSteps`) overlaps nine kinds with quest_rewards_test.go:132-171 (`TestVendorQuestRequestsCompleteOnlyBoundStep`). Each subtest opens a fresh seeded store, so this is heavy for its signal. Merge them.
  - quest_progression_behavior_test.go:266-267: the retry closure ignores the attempt ctx (`func(_ context.Context)`, uses `t.Context()`), which bypasses `persistence.ObserveError`. Use the attempt ctx.
  - quest_progression_behavior_test.go:357 asserts the literal policy ID `"native-vendor-39-18-quest-625511881"`, which couples the test to the catalog ID format.
  - relic_components_test.go:23 calls `applyRelicComponentRewardTx` directly (bypassing the Archive/Warsat producers) and asserts slot `209`. This is acceptable but implementation-coupled. quest_progression_behavior_test.go:549 and :249 use literal `RuntimeID: 481, SourceSlot: 32`.
  - The review_regressions_test.go and review_scope_test.go file names describe where the tests came from, not what they test. `TestLoginEnvelopeKeysAreIndependentAndExpire` (review_scope_test.go:39) is unrelated to scope. Rename or move these.
  - new_account_test.go:19 and :74 defer `Close` twice on the replaced `root` (harmless).
- Valuable (keep): the mission quest retry/rollback/concurrency tests (mission_quests_test.go); quest loot real-pickup/nonce/capacity tests (quest_loot_test.go); combat original-decision/CAS rollback (quest_combat_facts_test.go:13); the three-valued predicate table (quest_acquisition_behavior_test.go:40); vendor delayed-context/concurrent-once (quest_progression_behavior_test.go:84); native result freeze (quest_progression_behavior_test.go:759); purchase atomic rollback plus the intermediate-schema migration upgrade (quest_purchase_behavior_test.go:106, :151); inventory order migration/copy/concurrency (reference_order_test.go); legacy conflict quarantine (quest_parent_conflicts_test.go); Warsat delayed-clock decision (relic_warsats_test.go:84); durable copy of loot/talent receipts (quest_copy_test.go); `openBackendStore` dual-backend harness (postgres_test.go).
- Missing behaviour coverage:
  - Loot allocation when the same native occurrence arrives with a different EventID.
  - Daily/weekly progression rollover.
  - `ApplyQuestActivityStart` / combat acquisition with two eligible policies for one parent.
  - `LoadPublicEventCheckpoint` scope and missing instance.
  - `DeliverPendingStackAwards` stopping on a malformed receipt: one bad row blocks later rows (pending_stack_awards.go:72-78), with no test.

## Files reviewed
- v2/internal/db/mission_quests_test.go — valuable, clean
- v2/internal/db/native_values_test.go — clean
- v2/internal/db/new_account_test.go — clean (double close nit)
- v2/internal/db/nightfall_strike_awards.go — runtime panic (LOW)
- v2/internal/db/nightfall_strike_awards_test.go — encodes the missing weekly reset; magic slot 17
- v2/internal/db/pending_stack_awards.go — clean savepoint use; one bad receipt blocks the queue (noted)
- v2/internal/db/postgres_test.go — clean harness
- v2/internal/db/preferences.go — magic 1090; swallowed `RowsAffected` error
- v2/internal/db/profile_integrity_test.go — clean
- v2/internal/db/progression_baseline.go — windows never reset (BUG-MED); level-cap and history-writer duplication
- v2/internal/db/public_event_checkpoints.go — load not scoped (LOW)
- v2/internal/db/public_event_checkpoints_test.go — clean
- v2/internal/db/quest_acquisition.go — dead abandoned path; double evaluation
- v2/internal/db/quest_acquisition_behavior_test.go — valuable
- v2/internal/db/quest_activity_start.go — unreachable ambiguity guard; duplication
- v2/internal/db/quest_combat_facts.go — duplicated binding matcher; double lock
- v2/internal/db/quest_combat_facts_test.go — valuable
- v2/internal/db/quest_copy_test.go — valuable
- v2/internal/db/quest_eligibility.go — 5080 special case; class-table duplication
- v2/internal/db/quest_facts.go — dead patrol branch and fields; duplication
- v2/internal/db/quest_loot.go — EventID-keyed allocation (BUG-MED); magic category 5
- v2/internal/db/quest_loot_test.go — valuable
- v2/internal/db/quest_native_flags.go — duplicate history writer
- v2/internal/db/quest_native_results.go — duplication; redundant check
- v2/internal/db/quest_native_values.go — index before validate (LOW)
- v2/internal/db/quest_parent_conflicts.go — clean; listing not retried (LOW)
- v2/internal/db/quest_parent_conflicts_test.go — valuable
- v2/internal/db/quest_progress.go — clean core
- v2/internal/db/quest_progress_test.go — valuable
- v2/internal/db/quest_progression_behavior_test.go — valuable; minor ctx and literal coupling
- v2/internal/db/quest_purchase_behavior_test.go — valuable
- v2/internal/db/quest_purchases.go — duplication
- v2/internal/db/quest_reconcile.go — clean
- v2/internal/db/quest_rewards.go — Glimmer constants; test-only exported APIs; duplicated imported check
- v2/internal/db/quest_rewards_test.go — overlapping tests
- v2/internal/db/quest_talents.go — class-table duplication
- v2/internal/db/quest_transitions.go — clean
- v2/internal/db/quest_transitions_test.go — clean
- v2/internal/db/quest_vendor_actions.go — `vendor == 25` magic; test-only wrapper; unretried listing
- v2/internal/db/reference_order.go — clean
- v2/internal/db/reference_order_test.go — migration ordinal `>=9`
- v2/internal/db/relic_activity_rewards.go — catalog shadowed by hard-coded branch; possible panic
- v2/internal/db/relic_activity_rewards_test.go — clean
- v2/internal/db/relic_components.go — hard-coded component map
- v2/internal/db/relic_components_test.go — internal call, slot 209 literal
- v2/internal/db/relic_drops.go — hard-coded kind and flag lists
- v2/internal/db/relic_drops_test.go — heavy loop
- v2/internal/db/relic_talents.go — clean
- v2/internal/db/relic_talents_test.go — clean
- v2/internal/db/relic_turn_ins.go — slot 27 and flag magic duplicating catalog
- v2/internal/db/relic_turn_ins_test.go — clean (slot 27 literal)
- v2/internal/db/relic_warsats.go — unordered core lookup; hard-coded planet table
- v2/internal/db/relic_warsats_test.go — valuable
- v2/internal/db/review_regressions_test.go — clean; naming
- v2/internal/db/review_scope_test.go — migration ordinal `>=11`; unrelated test in file
- v2/internal/db/reward_scope_test.go — clean
- v2/internal/db/runtime_keys.go — capture-derived bases (acknowledged); migration uses live DDL

---
<!-- files: v2/internal/db/runtime_keys_test.go .. v2/internal/db/weekly_progression_awards_test.go -->
# Chunk 22 findings

## Summary
The `v2/internal/db` store core (`store.go`) and the small award, talent and vendor modules are mostly careful. Writes run in serializable transactions on PostgreSQL and immediate transactions on SQLite, inside whole-transaction retry. Receipts are idempotent and enforce identity matching. Runtime-key watermarks are durable.

The worst problem is confirmed with an overlay probe. Every seeded character (the `tower-solo-gold` dev seed, plus `guardian-intro` and `d1-showcase`) has items whose `container` is `equipped` but has **no `character_equipment` rows**. As a result, subclass XP mirroring silently does nothing, and equipment-based quest conditions never see these items.

Secondary problems:
- Hard-coded capture identities are copied three times, and one copy is reachable as a production fallback.
- The Warmind Sparrow uses a hashed runtime key that bypasses the allocator and moves the watermark to a random point.
- The `containers` table is written but never read.
- Several debug-only mutation paths (`MoveItem`, `DeleteItemByRuntimeKey`) can leave equipment/reference state inconsistent.

The tests mostly check behavior and are valuable. A few are change detectors tied to the demo seed, and a few are near-duplicates.

## Findings

### [BUG-HIGH] [BUG] Seeded characters have equipped items but zero `character_equipment` rows
- Location: v2/internal/db/store.go:333-346 (`seedDefaultAttempt` grants with `Container: "equipped"` via `grantItemTx`). Compare store.go:927-937 (`createCharacterTx` inserts `character_equipment`) and store.go:998-1004 (`grantItemAttempt` calls `setCharacterEquipmentTx`).
- Detail: `grantItemWithPoliciesTx` only writes `items.container`. It never inserts a `character_equipment` row; each caller is expected to do that. The seed path never does, and no migration backfills it either (grep `INSERT INTO character_equipment`: only activity_awards.go:508, api.go:99, import.go:332, starter_bucket_repair.go:58, warmind_sparrow.go:107, store.go:929/1367). Several readers join on `character_equipment`:
  - subclass_xp.go:32 (`awardEquippedSubclassXPTx`) finds no row, returns `nil, nil`, and the activity/bounty XP award silently skips the subclass mirror.
  - quest_facts.go:353 (`questEquipmentConditionTx`) never sees seeded equipped weapons/armor.
  - activity_awards.go:501-510 (`EquipEmptyBucketsOnDelivery`) and warmind_sparrow.go:87 count equipment rows, so they can "equip" a second item into a bucket that already holds a `container='equipped'` item (possible).
- Evidence: an overlay test (`go test -overlay`, repo untouched) that opened each seed and counted rows printed:
  - `tower-solo-gold: equipped items=13 character_equipment rows=0`
  - `guardian-intro: equipped items=11 character_equipment rows=0`

  `awardEquippedSubclassXPTx(..., "titan-light8", 100)` returned `<nil> <nil>`. `tower-solo-gold` is the seed that CLAUDE.md prescribes for every RPCS3/v2 run, so in-game validation on seeded characters never exercises subclass XP. Existing tests only cover freshly created characters (talent_upgrades_test.go:298, :485), and the seed tests (store_test.go:39-43) check `items.container` only.
- Suggested fix: when granting with `Container == "equipped"`, write the equipment row inside `grantItemWithPoliciesTx` (or a shared `equipGrantedItemTx`) so callers cannot forget it. Add a migration that backfills `character_equipment` from `items WHERE container='equipped'`, one row per (character, bucket). Add a test asserting `items.container='equipped'` ⇔ an equipment row exists, for every seed.
- Confidence: confirmed

### [BUG-MED] [BUG] `MoveItem` accepts any container and breaks the equipment/ownership invariants
- Location: v2/internal/db/store.go:1384-1409. Reachable from v2/internal/debugapi/server.go:2620 when `AccountAccess == nil` (local/unauthenticated debug).
- Detail: `UPDATE items SET container=?` runs without validation:
  - Moving to `equipped` adds no `character_equipment` row and does not demote the item already equipped in that bucket, so two items end up `container='equipped'`.
  - Moving to `vault` keeps `character_id`. Other paths (APIMutate TransferItem) presumably clear it.
  - Moving a vault item with `character_id NULL` to `backpack` produces a carried item that belongs to no character.

  The scoped path in debugapi restricts the destination to vault/backpack and goes through `APIMutate`; the unscoped path does not.
- Suggested fix: delete `MoveItem` and route the debug API through `APIMutate` (TransferItem/EquipItem) for both paths, or validate the destination and reuse `setCharacterEquipmentTx`.
- Confidence: likely (debug-only reachability)

### [MED] [ARTIFACT] Warmind Sparrow uses a hashed runtime key that bypasses the allocator
- Location: v2/internal/db/warmind_sparrow.go:96-98
- Detail: `key := sha256(account/character/warmind-sparrow)[:8] & 0x0fff… | 0x6000…` is the only non-allocated runtime key derivation in the package (grep `0x0fffffffffffffff`). `grantItemWithPoliciesTx` then calls `observeRuntimeKeyTx` (store.go:1069), which raises the type-6 high-water mark (runtime_keys.go:39-42) to a random point in `[0x6000…, 0x6fff…]`. All later allocations then continue from that random value, which defeats the "established local allocation range" policy described in runtime_keys.go:19-28 and store.go:898. If the hash is below the watermark it could also collide with an already-allocated key. `grantItemTx` uses replace semantics, so a same-account collision would overwrite another item (astronomically unlikely, but nothing prevents it). Deterministic identity is unnecessary: the grant, the profile flag and the receipt commit in one transaction.
- Suggested fix: use `nextItemRuntimeKeyTx`, as `grantStacksTx` and `PurchaseEngram` do.
- Confidence: confirmed (watermark jump); collision is theoretical

### [MED] [ARTIFACT/DUPLICATION] Captured identities hard-coded in three places, one reachable in production
- Location: store.go:293-296, store.go:509-513 (`EnsureDefaultAccount`), store.go:949-954 (`ensureDefaultAccountTx`). Twins: account_identity.go:21,32,51 (`4000000007bad13f`); bap/selected_reference.go:14 (`0x200000000ef35ec8`).
- Detail: `"local-account"`, `"User_1"`, parent key `4000000007bad13f` and service token `0000f1376a2dc728` (capture values) appear in three separate INSERTs. `EnsureDefaultAccount` is not just a seed: bap/server.go:577, auth.go:53 and import_account.go:122 call it as a fallback whenever no account is selected, which manufactures the captured identity. `createCharacterTx` (store.go:818-829) does the same when an unscoped store has no account.
- Suggested fix: define one `defaultLocalAccount` struct with named constants and one insert helper. Gate the fallback behind the explicit insecure-local mode, not "no rows".
- Confidence: confirmed

### [MED] [INCOMPLETE] The `containers` table is write-only
- Location: store.go:311-327 (seed: global ids `equipped-primary`, `backpack`, `vault`, `postmaster`), store.go:879-895 (create). Schema: migrations.go:197.
- Detail: no code reads `containers` (grep finds only copy.go:11 and the schema). `items.container` is a free string checked against a CHECK list, not a foreign key. Imported characters never get container rows, so the table is also inconsistently populated. The seed's ids are not character-scoped, unlike create's `<cid>-equipped`.
- Suggested fix: drop the writes and the table (with a migration), or make it authoritative.
- Confidence: confirmed

### [LOW] [BUG] `PurchaseEngram` can pick an engram that is still a pending activity reward
- Location: vendor_purchases.go:86 (selection), vendor_purchases.go:94 (DELETE). Guard triggers: migrations.go:430-437 and dialect.go:61-65.
- Detail: the cost query takes `ORDER BY runtime_key_hex LIMIT 1` over `container IN ('inventory','backpack')`. Unlike `grantStacksTx` (stack_awards.go:33), it does not exclude `activity_pending_rewards`. Deferred award items sit in `inventory` (activity_awards.go:353), and engrams are activity rewards (investment/heroic_strike_rewards.go:46). If the lowest-key engram is pending, the DELETE aborts with "activity reward is pending results return" and the purchase fails, even when another eligible engram exists. In practice the window is limited to a stuck or unreturned results page.
- Suggested fix: add `AND runtime_key_hex NOT IN (SELECT runtime_key_hex FROM activity_pending_rewards)`. Also check the `ok` from `APIItemByRawKind(sale.CostKind)` at line 82 (currently discarded).
- Confidence: possible

### [LOW] [BUG] `DeleteItemByRuntimeKey` skips the reference rebuild and tombstone
- Location: store.go:1411-1421. Used in production by debugapi/bounties.go:68 (bounty abandon) and by many tests.
- Detail: this is a single autocommit DELETE. The FK cascade removes `selected_item_references` and `character_equipment` rows, but `rebuildCharacterReferencesTx` is not run, unlike `moveItemAttempt` and the grant paths. Bucket/order metadata therefore stays as it was before the delete. The key is also not retired, unlike dismantle (`quest_fact_receipts dismantle-item/<key>`, store.go:1082), so an explicit-key GrantItem can resurrect it.
- Suggested fix: wrap the delete in a transaction that rebuilds the owning character's references. Decide whether abandonment retires the key.
- Confidence: possible (impact depends on what rebuild maintains in `character_inventory_state`)

### [LOW] [BUG] `ListItems` ordering differs between SQLite and PostgreSQL
- Location: store.go:597 `ORDER BY owner_account_id, character_id, bucket, id`
- Detail: `character_id` is nullable (vault/account items). SQLite sorts NULLs first and PostgreSQL sorts them last. The result feeds wire builders (bap/roster.go:182 → `BuildCharacterRoster`, bap/resource_state.go:316). If those preserve input order, the BAP payload order differs by backend.
- Suggested fix: use `ORDER BY ..., coalesce(character_id,''), ...` or explicit `NULLS FIRST`, or have the consumers sort.
- Confidence: possible

### [LOW] [BUG] `UpsertActivitySession` is two non-atomic statements with no account-scope check
- Location: store.go:1423-1461
- Detail: the upsert and `DELETE FROM resource_sequences` run as separate autocommit statements. A scoped store can upsert a session with any `AccountID`, and `ON CONFLICT(id) DO UPDATE SET account_id=excluded.account_id` re-owns an existing session. `UpdateActivitySessionRuntime` (store.go:1477), `NextAppSequence` and `NextResourceSequence` also ignore `s.accountID`. Today the only caller (bap/server.go:602) uses fresh session ids and the correct account.
- Suggested fix: enforce `s.accountID` where it is set, and run both statements in one transaction.
- Confidence: likely (latent)

### [LOW] [DUPLICATION] Glimmer hash literal `3159615086` repeated
- Location: store.go:383; activity_awards.go:218; demo_inventory.go:169; quest_rewards.go:16 (`questGlimmerHash`).
- Suggested fix: use one named constant (preferably in `investment`).
- Confidence: confirmed

### [LOW] [DUPLICATION] Starter loadout has two parallel definitions
- Location: store.go:198-211 (`starterLoadoutTemplates`, Warlock kinds and placeholder names) and starter_loadout.go:12-28 (the per-class map repeats the Warlock row verbatim; names are overwritten from the manifest).
- Detail: the template's `Name` and kind fields are dead for every bucket that the map or the manifest overrides. `classScopedStarterName` (store.go:1628) then overrides the manifest name again for subclasses.
- Suggested fix: use a single table keyed by class/bucket, plus a container map.
- Confidence: confirmed

### [LOW] [INCOMPLETE] Container naming uses both `inventory` and `backpack`
- Location: store.go:200,210 (starter `inventory`), store.go:338/473 (seed `backpack`), activity_awards.go:353 (deferred must be `inventory`); queries throughout use `IN ('inventory','backpack')`.
- Detail: two names for carried inventory. Every new query has to remember both; for example, warmind_sparrow.go:84 counts all containers, not carried ones.
- Suggested fix: normalize to one value with a migration, or document the semantic difference if one exists.
- Confidence: confirmed

### [LOW] [INCOMPLETE] Showcase seed is partially specified and fails `Open` on other databases
- Location: store.go:399-429, 440-502
- Detail: the showcase grants hard-coded runtime keys. Its quest rows carry the comment "zero tails remain explicitly unknown", and unlike `createCharacterTx` (store.go:918-926) they get no quest-progress initialization. `seedDefault` is a no-op when any account exists, so opening an existing non-demo DB with `-seed d1-showcase` fails `Open` with `sql: no rows` from the `titan-light8` read at line 452. The intro seed also stamps `{"source":"titan-light8"}` appearance (store.go:305, 372).
- Suggested fix: return a clear error, or skip when `titan-light8` is absent. Either initialize quest steps or document the showcase as visual-only.
- Confidence: confirmed

### [LOW] [BUG] `GrantItem` input validation gaps
- Location: store.go:1089-1091, 971-979
- Detail:
  - Negative `StackCount` is stored; there is no CHECK on `items.stack_count` (migrations.go:217) and debugapi `applyGrantItem` does not validate it.
  - The scoped ownership check folds DB errors into "item character is not owned". This is retry-safe because `ObserveRow` records the abort reason, but it hides real errors.
  - Bucket and kind are never cross-checked; debugapi defaults the bucket to `primary` for any kind.
- Suggested fix: reject `StackCount < 0` and kind/bucket mismatches against `investment`.
- Confidence: confirmed (debug reachability)

### [LOW] [INCOMPLETE] Small dead or redundant pieces
- store.go:1504-1509: the first `UPDATE ... WHERE next_app_sequence <= 0` in `nextAppSequenceAttempt` is redundant with the `if current < seed` clamp that follows.
- weekly_awards.go:47-50: `CompletedAtUnixMilli` has no future bound. relic_warsats.go:36 rejects values more than 5s in the future. A skewed timestamp would push the weekly watermark into a future week and lock the slot out until then. Today's callers use server time.
- stack_awards.go:24: the `award.Quantity > 10000` cap is an unexplained magic bound.
- Confidence: confirmed

## Tests
- Low-value / implementation-coupled:
  - starter_bucket_repair_test.go:155 `TestStarterSelectionDoesNotDependOnTemplateOrder`: mutates a package global to prove that a map lookup does not depend on slice order. This is tautological and not parallel-safe. Delete.
  - store_test.go:36,58,86,313,350,357,364: exact magic counts and values (20/39 items, 21 refs, next key `60000019d457b32f`, slot 59→95) tied to the demo seed's composition. These are change detectors; keep the behavior assertions and derive counts from the seed. They also check only `items.container`, which is how the missing `character_equipment` rows went unnoticed (store_test.go:39-43).
  - undying_quest_credit_test.go:10 is a near-copy of strike_quest_credit_test.go:24 (ordinary / missing-outbox / foreign / accept / replay / XP unchanged). saber_sleeper_credit_test.go:105 duplicates strike_quest_credit_test.go:67 (an empty receipt does not credit a later acquisition). Fold both into a table-driven per-policy test.
  - vendor_purchases_test.go:181 `DELETE FROM schema_migrations WHERE version>=8` depends on the migration's ordinal position. Use a name-based helper (as `makeGameStoreUnversioned` does).
  - runtime_keys_test.go:398 uses `Open` directly for the source store, so the copy test never runs the source on PostgreSQL even when `D1_TEST_POSTGRES` is set.
- Valuable (keep):
  - runtime_keys_test.go: watermark survives delete/reopen/copy, stale preview rejection, cross-store concurrent allocation, legacy receipt recovery, namespace exhaustion.
  - vendor_purchases_test.go: idempotent receipt, rejected cost states, concurrent last engram, rollback on allocator exhaustion.
  - talent_upgrades_test.go: prerequisite and threshold boundaries, denied-context persistence across reconnect, concurrent single purchase, XP overflow rollback. Large, but each assertion is behavioral.
  - weekly_awards_test.go / weekly_progression_awards_test.go: boundary, lockout, stale-period, concurrent claims, savepoint and copy durability.
  - strike/saber credit tests: outbox requirement, completion gating, retry idempotence.
  - warmind_sparrow_test.go: once-only grant, preservation of an existing vehicle, no resurrection after dismantle.
- Missing behavior coverage:
  - Seeded characters: the equipment-row invariant and subclass XP on `titan-light8` / `titan-intro`.
  - `PurchaseEngram` when the cheapest engram is a pending reward.
  - `MoveItem` to `equipped`/`vault` keeping equipment and reference state coherent.
  - `UpsertActivitySession` scope enforcement.
  - `NextResourceSequence` under concurrent callers on PostgreSQL.
  - `ListItems` ordering parity between backends.
  - Warmind sparrow key allocation versus the watermark.

## Files reviewed
- v2/internal/db/runtime_keys_test.go: valuable; 1 minor note (Open vs openBackendStore)
- v2/internal/db/saber_sleeper_credit_test.go: good; 1 duplication note
- v2/internal/db/stack_awards.go: clean (magic cap noted)
- v2/internal/db/starter_bucket_repair.go: clean (checked against the legacy template in git 5308c587^)
- v2/internal/db/starter_bucket_repair_test.go: 1 low-value test
- v2/internal/db/starter_loadout.go: 1 duplication finding
- v2/internal/db/state_audit_test.go: clean
- v2/internal/db/store.go: 1 BUG-HIGH, 1 BUG-MED, several MED/LOW
- v2/internal/db/store_test.go: change-detector magic counts; misses equipment invariant
- v2/internal/db/strike_quest_credit.go: clean
- v2/internal/db/strike_quest_credit_test.go: good; twin of undying test
- v2/internal/db/subclass_xp.go: logic sound; silently inert for seeded characters (see BUG-HIGH)
- v2/internal/db/talent_upgrades.go: clean
- v2/internal/db/talent_upgrades_test.go: valuable
- v2/internal/db/transactions.go: clean
- v2/internal/db/undying_quest_credit_test.go: near-duplicate of strike test
- v2/internal/db/unlock_flags.go: clean
- v2/internal/db/vendor_purchases.go: 1 LOW (pending-reward selection, ignored ok)
- v2/internal/db/vendor_purchases_test.go: valuable; 1 ordinal-coupled test
- v2/internal/db/warmind_sparrow.go: 1 MED (hashed key)
- v2/internal/db/warmind_sparrow_test.go: valuable
- v2/internal/db/weekly_awards.go: clean (no future bound noted)
- v2/internal/db/weekly_awards_test.go: valuable
- v2/internal/db/weekly_progression_awards_test.go: valuable

---
<!-- files: v2/internal/game/a_kell_rising_definition.go .. v2/internal/game/fallen_saber_shore_scan_test.go -->
# Chunk 23 findings

## Summary
The chunk is the mission-definition layer of `v2/internal/game` (`definition.go`, `builtin_definitions.go`, and 23 per-activity `*_definition.go` files) plus about 9.5k lines of JS-script behavior tests. There are no confirmed production correctness bugs. `go vet` is clean. An overlay audit compiled every definition in the chunk and found no emitted-but-undeclared command names.
The main problems:
- **Dead authority.** Echo's `boss_charge_reset` capability is declared, and the adapter has a branch for it, but no script ever emits it.
- **Test-only legacy path.** The legacy `game.Open` path, including the empty-`DefinitionHash` upgrade, is reachable only from tests.
- **Duplicated definitions.** 51 near-identical boilerplate definition files repeat the same pattern.
- **Duplicated test harnesses.** About 15 mission-test files each re-implement the same send/phase/count helpers.
- **Defective test assertions.** One test (A Kell Rising) checks a stale completion count. Another (Dust Palace) re-implements the runtime's seed hash.
- **Change-detector tests.** Many Crota and Echo tests assert private JS state fields instead of the emitted commands.

## Findings

### [MED] [INCOMPLETE] Echo `boss_charge_reset` capability and adapter branch are unreachable
- Location: v2/internal/game/echo_chamber_definition.go:24 (declared `"boss_charge_reset"`); v2/internal/bap/echo_chamber_population.go:245 (`case "boss_charge_reset":`)
- Detail: The definition grants `encounter.activate/boss_charge_reset`, and the bap projector has a branch that rebuilds the arena charge commands for it. `scripts/echo_chamber.js` never emits it. Its only emission sites are `encounter("boss_charge_delivered")` at :279 and the dynamic `effect`, which resolves only to `boss_initial_adds` / `boss_{pickup,delivery}_adds_N` at :10-11. The only production caller of `echoChamberPopulation` is echo_chamber.go:278, and it passes `command.Objective` from the script outbox. Charge loss appears to be handled instead by the common `strike.carry.recover` path.
- Evidence: An overlay audit enumerated the declared names against script emissions. A grep of every `encounter(`/`emit(` call in echo_chamber.js found no `charge_reset`.
- Suggested fix: Drop the capability and the bap branch, plus its unit test at bap/echo_chamber_test.go:157. Alternatively, document what should emit it. Add a test that every declared capability name is emitted somewhere, or is explicitly allow-listed as dynamic.
- Confidence: confirmed

### [MED] [INCOMPLETE] Legacy `game.Open` / empty-DefinitionHash upgrade path is reachable only from tests
- Location: v2/internal/game/builtin_definitions.go:3-6 (doc: "compatibility definition for existing missions"); v2/internal/game/runtime.go:116-124 (`Open`), runtime.go:169-180 (`legacy && DefinitionHash == ""` upgrade)
- Detail: Production opens every mission through `OpenDefinition` (legacy=false). `bap/mission_adapter.go:72` uses `BuiltinDefinition` only to build a `Definition`. `game.Open` has zero non-test callers (`grep "game\.Open("` returns 36 hits, all in `_test.go`). In production, any persisted snapshot with an empty `DefinitionHash` is therefore rejected with "instance command capability version mismatch" rather than upgraded. That makes the "Old built-in snapshots are upgraded on their next atomic save" comment untrue for the real server. `TestBuiltinLegacySnapshotUpgrade` (definition_test.go:309) and the event_history tests exercise a path production never takes.
- Suggested fix: Delete `Open` and the legacy flag, and move the tests to `OpenDefinition`. Alternatively, wire the upgrade into the path production uses, if old snapshots still exist.
- Confidence: confirmed (no production callers)

### [MED] [DUPLICATION] 51 per-activity definition files repeat one capability template
- Location: e.g. v2/internal/game/a_kell_rising_definition.go:10-22, black_garden_definition.go:11-24, cayde_stash_definition.go:10-22, chamber_night_definition.go:11-24, coming_war_definition.go:10-23, dark_beyond_definition.go:11-24, enemy_of_my_enemy_definition.go:10-22, eye_gate_lord_definition.go:10-22, exclusion_zone_definition.go:11-22, buried_city_definition.go:11-22 (and the 41 others with `AuthoredStrikeDefinition(`)
- Detail: Every file is the same `//go:embed` + `AuthoredStrikeDefinition(Definition{Activity, Source: AuthoredStrikeScript(src), Commands: [objective.activate…, encounter.activate…, (cinematic.activate…), activity.stats/current, activity.complete/<activity>, (strike.quest.credit/<x>.complete), activity.results/<activity>]})`. 54 of 56 definition files repeat `activity.stats current`. The `activity.complete`/`activity.results` names always equal `Activity`, which is restated by hand three times per file. Quest-credit presence varies with no stated rule. Among the strikes, Echo, Cerberus, Dust Palace, Will of Crota, Winter's Run, Shadow Thief and Nexus have none, while Cayde, Chalice and Saber do.
- Suggested fix: Add a helper such as `authoredStrike(activity, source string, spec authoredStrikeSpec)`, where the spec holds `Objectives`, `Encounters`, `Cinematics` and `QuestCredit []string`. Have it derive the stats, complete and results entries from `activity`, and document the quest-credit rule in one place.
- Confidence: confirmed

### [MED] [DUPLICATION] Crota's End sensor-index tables are maintained in four places
- Location: v2/internal/game/crotas_end_definition.go:68 (council guards), :71 (bridge cleared), :78 (finale spawns); twins v2/internal/bap/crotas_end_population.go:61 (`{{31, 33, 35, 38, 40, 42}, {37, 44}, {51, 53}}`), v2/internal/game/scripts/crotas_end_council.js:10 (`openingGuards`), v2/internal/bap/crotas_end_council.go:169 / crotas_end_finale.go:57 (group indices)
- Detail: The capability names are generated from inline integer lists, and those lists must exactly match the JS wave tables and the bap group tables. If they drift, the failure surfaces only at runtime as "unsupported command encounter.activate/council-guard-cleared-N". The definition also extends `definition.Commands[2]` and `[3]` by position (lines 52-80). Reordering the literal would silently move the chest names into the wrong capability type.
- Suggested fix: Export one Go table (or have the definition derive names from the same source the bap groups use), and append through named variables rather than slice indices.
- Confidence: confirmed

### [LOW] [WORKAROUND] A Kell Rising registers a second `strike.actor.destroyed` handler, contradicting the "register once" invariant
- Location: v2/internal/game/scripts/a_kell_rising.js:181 (own handler), v2/internal/game/authored_strike_definition.go:19-21 (common handler); invariant test v2/internal/game/authored_strike_destruction_consumer_test.go:8-38
- Detail: An overlay check found that `AKellRisingDefinition()` has 2 handlers for `strike.actor.destroyed`, while every other definition checked has 1. The common handler runs `observeDestruction` first, then Kell's handler calls it again; the second call is a no-op because `destructionReported` is already set. The result is harmless but redundant. `TestAuthoredStrikeDefinitionsRegisterDestructionOnce` enforces "exactly one" over a hand-picked list of 21 definitions. That list omits Kell and also lost_to_light, the_wakening and wolves_gambit, which do the same thing. The test therefore protects an invariant that four definitions violate.
- Suggested fix: Either remove the script-level handlers and consume destruction through a callback from the common layer, or relax the invariant. In either case, build the test list from a registry of all authored definitions rather than a hand-maintained slice.
- Confidence: confirmed

### [LOW] [ARTIFACT] Dread Patrol calibration comment cites an untracked capture directory
- Location: v2/internal/game/dread_patrol_definition.go:11-15
- Detail: The comment cites `captures/ps3/analysis/20261015-dread-patrol-race-policy-review`, which is untracked (`?? ` in git status). The calibration test reads the tracked copy at `testdata/research/ps3/analysis/20261015-dread-patrol-retail-race/hud-observations.json` (dread_patrol_race_policy_test.go:16). The constants' provenance pointer is broken for a clean checkout. The scout duration (10 s) and gold charge (25) are self-described "preservation defaults", i.e. placeholders.
- Suggested fix: Point the comment at the tracked testdata path, and mark the two placeholder constants explicitly.
- Confidence: confirmed

### [LOW] [INCOMPLETE] Self-declared partial policies in definitions
- Location: devils_lair_definition.go:8-11 (`DevilsLairSoloWipeCountdown`: "does not recover the retail party/all-dead predicate"); fallen_saber_definition.go:11-15 (205 s budget "not qualified"), :21-22 (Sleeper "Weapon Frame rewards and the successor transition are unproved"); echo_chamber_definition.go:11-14 (20 s window is "reconstruction policy"); chamber_night_definition.go:10 ("quantities and timing are reconstructed")
- Detail: These are documented honestly, but they are placeholder values feeding live behavior. Listed here so they can be tracked.
- Confidence: confirmed

### [LOW] [INCOMPLETE] Small API and naming issues in definition.go / builtin_definitions.go
- Location: v2/internal/game/definition.go:50-51, 57; builtin_definitions.go:35-36; devils_lair_definition.go:18
- Detail:
  - `compileDefinition` returns the bare "invalid mission definition" for three different causes: bad name, empty source, or more than 256 commands.
  - Command type strings (`"objective.activate"`, `"strike.quest.credit"`, …) are raw literals here and in bap (e.g. bap/authored_strike.go:345, many `command.Type != "encounter.activate"`); there are no named constants.
  - `city-arrival` uses a bare `(function(ctx) {})` that is not wrapped by `missionCommonScript`. Unlike the other builtins, it binds no death statistics. This may be intentional, but it is undocumented.
  - `DevilsLairScript` is exported but only used inside its own file.
- Confidence: confirmed

## Tests

### Low-value / implementation-coupled tests
- **a_kell_rising_test.go:182-191 [MED, test bug].** `complete` is counted *before* the duplicate quota and the two countdown events, and the post-check `complete != 1` reuses that stale value. A second `activity.complete` emitted by the repeat quota at :188 would not be caught. Fix: recount after line 190. Rewrite.
- **dust_palace_taken_test.go:88-107 [MED].** `dustPalaceBranchTrial` re-implements the runtime's seed derivation (`sha256(id)[:4]` big-endian, `%2`), which mirrors runtime.go:224-225, to choose instance IDs. It is a change detector: altering the seed scheme breaks the test even if branching still works. Instead, open candidate IDs and select by `Snapshot().State["branch"]`. Rewrite.
- **Crota tests assert private JS state shapes [MED].** Examples: crotas_end_bridge_test.go:55-66 (`lensBridge.progressMillis`/`segments`/`revision`/`deadline`), :328 (`gatekeepers[0].defeated`, `[1].spawned`, `swordCycles`), crotas_end_council_test.go:93-150 (`council.unlocked`, `boss.defeated`, `deadline`), crotas_end_test.go:240-241 (`abyssFinale.stage/deadline`), crotas_end_totems_test.go:62-95, crotas_end_hard_totems_test.go:56 (`wipeIssued`), and echo_chamber_option/walls tests (`bossAddWaves[..].admitted`, `bossWallObservations`). Some coupling is justified because the state persists. Where an emitted command witnesses the same fact (e.g. `bridge-gatekeeper-cleared`, `council-vulnerable`), prefer asserting on the Pending command. Keep, but trim.
- **authored_strike_terminal_epoch_test.go:56-70 and authored_object_terminal_test.go:84-87.** These assert internal field names (`killTerminalSequence`, `killReported`, `terminalSerial`). The outcome assertions (`dead`, `accepted`) already carry the signal. Trim the field checks.
- **TestAuthoredStrikeDefinitionsRegisterDestructionOnce (authored_strike_destruction_consumer_test.go:8).** Reads the private `runtime.handlers`. The hand-picked list hides the violators (see the A Kell Rising finding above). Rewrite to enumerate all definitions.
- **Devils Lair fixture tests.** devils_lair_guard_presence_test.go:72-74, devils_lair_independent_four_test.go:55-58 and devils_lair_walker_presence_test.go:62-66 assert `squads[..].active` at specific sequences. devils_lair_sparse_four_test.go:51-52 deliberately avoids that ("when the helper records its witness is not [the invariant]"). The three should follow the same rule. Trim.
- **Near-duplicate tests (consolidate):**
  - Abyss maze "unconsumed quota cannot replenish" is covered three times: crotas_end_test.go:83, crotas_end_population_test.go:10 (`maze` case), crotas_end_quota_test.go:10.
  - Common carry-recovery semantics, from `AuthoredStrikeCommon.recoverRequiredCarry`, are re-tested per mission: fallen_saber_carry_recovery_test.go:55, echo_chamber_carry_recovery_test.go:38, blighted_chalice_test.go:209.
  - "Same-batch deposit wins over carry death" is tested twice: blighted_chalice_test.go:247 and fallen_saber_carry_recovery_test.go:90.
  - Test the library once, table-driven, and keep one wiring test per mission.
- **dreadnaught_quest_test.go:232-261 [LOW, possible].** The retry/ordinary-variant check asserts only `sunless.arc` credit == 0. It never sends the corroborating darkblade zero-vitality getter and never checks that the boss death was accepted, so zero credit holds trivially. Add an `activity.complete == 1` assertion. The file is also misnamed: it tests Sunless Cell and Shield Brothers, not Dreadnaught.
- **crotas_end_test.go:31-38 [LOW, possible].** In the `earlyPlate` case, the post-ready `send("plate", …)` reuses event ID "plate" and is silently deduplicated. The test passes whether the early plate was latched or the later "another-entry" event fired, so it cannot distinguish those behaviours.
- **Test-run artifacts [LOW]:**
  - `t.Logf("script=%s definition=%s", …)` debug output: dread_patrol_race_policy_test.go:47, dread_patrol_race_resume_test.go:36.
  - Run-derived identities are copied as bare literals: `parentCharacterKey "2000000011f35ec8"` and `registry 0x4786c0e0` (echo_chamber_test.go:63, echo_chamber_window_test.go:157, echo_chamber_optional_adds_test.go:10-11), and the terminal serial `148613735` (authored_object_terminal_test.go:32). The same key appears in 10+ bap tests. Name them as shared fixtures.
  - Devils Lair store tests open the DB with the full `"tower-solo-gold"` seed when `"none"` suffices: devils_lair_test.go:268, devils_lair_approach_test.go:14, guard_presence:56, independent_four:31, reinforcements:137, sparse_four:30, walker_test:90, walker_presence:51.
  - devils_lair_presence_test.go:12 reads its fixture from `progress_logs/devils-lair-20260918-evidence/…` (a history directory) via a `../../../` path. Move it to `testdata/`. Line 36 maps capture indices with a magic `r.Index-24`.
  - Native squad states 1-4 and fixture field keys `"3"`/`"7"` are unnamed throughout the Devils Lair tests.
- **Nondeterministic event order [LOW].** `buriedClear` (buried_city_test.go:21-26) and `exclusionAssaultClear` (exclusion_zone_test.go:22-27) range over maps, so the event order differs per run. Iterate in sorted order.
- **Harness duplication [LOW].** `authoredMissionTrial` (summoning_pits_test.go:112) already exists. Yet strangerTrial, caydeStashTrial, comingWarTrial, dreadPatrolTrial, dreadnaughtQuestTrial, echoWindowTrial, enemyOfMyEnemyTrial, destructionConsumerTrial and the Crota open/send closures re-implement the same "inject scene/epoch/observationEpoch/sequence and Dispatch" helper and the same Pending-count loop. The Crota ones are repeated in crotas_end_test.go:15-29, 86-100, 157-171, 204-218, 307-321 and in bridge, council, finale, quota, population, totems and hard_totems, even though `crotaOversoulTrial` already exists. Also, `testCrotaBoomerFollowup` (crotas_end_boomers_test.go:16-44) re-implements `newCrotaFinaleTrial`. Count helpers duplicated: `countStrike`, `trial.count`, `chaliceHuskRecoveryCount`, `saberRecoveryCount`. The mix of `package game` and `package game_test` files is what forces the duplicate harness types. Name collision: the method `(h *strikeHarness).walkerReport` (devils_lair_walker_test.go:33) and the function `walkerReport` (devils_lair_walker_presence_test.go:31) have different meanings.

### Valuable tests (keep)
- definition_test.go: authority immutability, atomic rejection of invalid emits (19 cases), XP bounds, persisted-outbox revalidation, variant-hash restore.
- command_deadline_test.go: deadline retained across delayed delivery, and invalid deadline values rejected.
- event_history_test.go: dedupe across 8300 events with real SQLite, plus legacy `Seen` migration.
- Devils Lair fixture replays (J/W/X/Z and refinery witness), which use recorded native sequences with dedupe and reopen.
- dread_patrol_race_policy_test.go: calibrated against independent retail HUD observations.
- fallen_saber_occupancy_test.go: recorded pre-ACK ordering.
- Retry/restart/epoch-scoping tests across Chalice, Echo, Saber and Cayde (stale-epoch rejection, earned-progress retention, completion exactly once).

### Missing behavior coverage
- No test that every production `Definition` compiles and that each declared capability name is emitted by its script. Such a test would have caught `boss_charge_reset`.
- `validName` limits (length 192, allowed charset) and the `compileDefinition` caps (256 commands, 1024 names) are untested.
- `BuiltinDefinition("city-arrival")` and the unknown-activity `false` return have no direct test.
- No test that `FallenSaberDefinition()` (non-Sleeper) never emits `strike.quest.credit/saber.sleeper`. The literal is in the shared source, and only the capability check would reject it.

## Files reviewed
- v2/internal/game/definition.go — 1 finding (error detail, stringly types)
- v2/internal/game/builtin_definitions.go — 2 findings (legacy path test-only; city-arrival no-op)
- v2/internal/game/authored_strike_definition.go — 1 finding (double handler invariant)
- v2/internal/game/a_kell_rising_definition.go — duplication template; double destroyed handler
- v2/internal/game/a_strangers_call_definition.go — duplication template
- v2/internal/game/black_garden_definition.go — duplication template
- v2/internal/game/blighted_chalice_definition.go — duplication template (no doc comment)
- v2/internal/game/buried_city_definition.go — duplication template
- v2/internal/game/cayde_stash_definition.go — duplication template
- v2/internal/game/cerberus_vae_iii_definition.go — duplication template
- v2/internal/game/cerberus_vae_iii_taken_definition.go — duplication template
- v2/internal/game/chamber_night_definition.go — duplication template
- v2/internal/game/coming_war_definition.go — duplication template
- v2/internal/game/crotas_end_definition.go — 1 finding (index tables x4, positional append)
- v2/internal/game/dark_beyond_definition.go — duplication template
- v2/internal/game/devils_lair_definition.go — partial policy noted; exported-only-internal var
- v2/internal/game/dread_patrol_definition.go — 1 finding (untracked provenance path; placeholders)
- v2/internal/game/dust_palace_definition.go — clean (shared helper is fine)
- v2/internal/game/dust_palace_taken_definition.go — clean
- v2/internal/game/echo_chamber_definition.go — 1 finding (dead `boss_charge_reset`)
- v2/internal/game/enemy_of_my_enemy_definition.go — duplication template
- v2/internal/game/exclusion_zone_definition.go — duplication template
- v2/internal/game/eye_gate_lord_definition.go — duplication template
- v2/internal/game/fallen_saber_definition.go — partial policy noted
- v2/internal/game/definition_test.go — valuable
- v2/internal/game/command_deadline_test.go — valuable
- v2/internal/game/event_history_test.go — valuable (uses test-only legacy Open)
- v2/internal/game/authored_strike_test.go — ok; mild state coupling
- v2/internal/game/authored_object_terminal_test.go — field-name coupling; run-derived serial
- v2/internal/game/authored_strike_terminal_epoch_test.go — field-name coupling
- v2/internal/game/authored_strike_destruction_consumer_test.go — private handlers access; incomplete list
- v2/internal/game/a_kell_rising_test.go — stale-count test bug
- v2/internal/game/a_strangers_call_test.go — duplicate harness
- v2/internal/game/black_garden_test.go — clean
- v2/internal/game/blighted_chalice_test.go — carry-recovery duplicates
- v2/internal/game/buried_city_test.go — map-order event sending
- v2/internal/game/cayde_stash_test.go — duplicate harness
- v2/internal/game/cayde_stash_elevator_test.go — duplicates scan() setup
- v2/internal/game/cerberus_vae_iii_test.go — clean
- v2/internal/game/cerberus_vae_iii_taken_test.go — clean
- v2/internal/game/chamber_night_test.go — clean (loop without t.Run)
- v2/internal/game/coming_war_test.go — duplicate harness
- v2/internal/game/crotas_end_test.go — duplicate harness; maze dup; dedup-ID ambiguity
- v2/internal/game/crotas_end_boomers_test.go — re-implements finale trial
- v2/internal/game/crotas_end_bridge_test.go — state-shape coupling
- v2/internal/game/crotas_end_council_test.go — state-shape coupling
- v2/internal/game/crotas_end_enrage_ogres_test.go — clean
- v2/internal/game/crotas_end_finale_test.go — duplicate harness
- v2/internal/game/crotas_end_hard_totems_test.go — state-shape coupling
- v2/internal/game/crotas_end_oversoul_test.go — clean (shared trial)
- v2/internal/game/crotas_end_population_test.go — near-duplicate maze case
- v2/internal/game/crotas_end_quota_test.go — near-duplicate maze case
- v2/internal/game/crotas_end_totems_test.go — state-shape coupling
- v2/internal/game/crotas_end_vitality_test.go — clean
- v2/internal/game/dark_beyond_test.go — clean
- v2/internal/game/devils_lair_test.go — heavy seed DB; magic states
- v2/internal/game/devils_lair_approach_test.go — heavy seed DB
- v2/internal/game/devils_lair_guard_presence_test.go — fixture-driven; `active` coupling
- v2/internal/game/devils_lair_independent_four_test.go — fixture-driven; `active` coupling
- v2/internal/game/devils_lair_presence_test.go — fixture in progress_logs; magic offset
- v2/internal/game/devils_lair_reinforcements_test.go — clean (seed DB)
- v2/internal/game/devils_lair_sparse_four_test.go — good fixture pattern
- v2/internal/game/devils_lair_walker_test.go — name collision
- v2/internal/game/devils_lair_walker_presence_test.go — `active` coupling
- v2/internal/game/dread_patrol_test.go — clean
- v2/internal/game/dread_patrol_race_policy_test.go — valuable; debug Logf
- v2/internal/game/dread_patrol_race_resume_test.go — debug Logf
- v2/internal/game/dreadnaught_quest_test.go — misnamed; weak retry assertion
- v2/internal/game/dust_palace_test.go — clean
- v2/internal/game/dust_palace_taken_test.go — seed-hash re-implementation
- v2/internal/game/echo_chamber_test.go — run-derived key literal
- v2/internal/game/echo_chamber_carry_recovery_test.go — carry-recovery duplicate
- v2/internal/game/echo_chamber_optional_adds_test.go — state-shape coupling
- v2/internal/game/echo_chamber_walls_test.go — state-shape coupling; legacy-state migration test
- v2/internal/game/echo_chamber_window_policy_test.go — clean
- v2/internal/game/echo_chamber_window_test.go — clean (harness)
- v2/internal/game/enemy_of_my_enemy_test.go — duplicate harness
- v2/internal/game/exclusion_zone_test.go — map-order event sending
- v2/internal/game/eye_gate_lord_test.go — clean
- v2/internal/game/fallen_saber_capture_test.go — clean
- v2/internal/game/fallen_saber_carry_recovery_test.go — carry-recovery duplicate
- v2/internal/game/fallen_saber_hud_test.go — clean
- v2/internal/game/fallen_saber_occupancy_test.go — valuable (recorded fixture)
- v2/internal/game/fallen_saber_shore_scan_test.go — clean

---
<!-- files: v2/internal/game/fallen_saber_test.go .. v2/internal/game/worlds_grave_test.go -->
# Chunk 24 findings

## Summary
- Chunk = `v2/internal/game/runtime.go` (goja mission VM + durable outbox), `mission_common.go`, 34 per-mission `*_definition.go` files and ~60 mission/runtime test files. Note: `runtime.go` showed **no** working-tree diff at review time (`git diff HEAD -- v2/internal/game/runtime.go` was empty); reviewed as-is.
- The runtime has a sound core: CAS revisions, durable receipts, an outbox, and bounded command authority. Its worst problem: when a rebind fails after a handler or save error, the error is ignored (`_ = i.bind()`). The instance can then run with a partial handler table, and later events get marked Seen without ever being processed. The hard 100 ms wall-clock deadline (also used for binding ~50 KB of JS) makes this load-dependent.
- The legacy-snapshot upgrade path (`Open`, `legacy` flag) is reachable only from tests. Production always uses `OpenDefinition`, which rejects the old snapshots that this code claims to upgrade.
- Definitions are ~30 near-identical 20-line files. Variant/policy injection into JS is done three different ways, and one magic combatant hash is duplicated in Go and bap.
- Tests are mostly genuine behaviour scenarios (once-only completion, stale epoch/observation rejection), which is good. But the "send" harness is copy-pasted ~15 times, one copy is verbatim (`willTrial`). The harness also auto-fills scene/epoch/observation from the script's own state, so adapter/script epoch correlation is never tested independently. Many assertions are against private JS state keys.

## Findings

### [BUG-MED] [BUG] Swallowed rebind failure can leave an instance with partial/no handlers; later events are then silently consumed
- Location: v2/internal/game/runtime.go:450-452, 461-463, 494-497, 502-505 (`_ = i.bind()`); bind resets handlers at runtime.go:213
- Detail: `bind()` replaces `i.vm` and `i.handlers = make(...)` *before* running the binder under `bounded()`. If that rebind fails (100 ms deadline at runtime.go:318, or any other error), the error is ignored at all four recovery sites. The instance keeps whatever handlers were registered before the failure, possibly none. On the next `Dispatch`, `i.handlers[event.Type]` may be empty. The state is unchanged, but `next.Seen[event.ID] = true` and `save()` still commit the event, so the event is durably acknowledged without being processed.
- Evidence: runtime.go:427-431 loops over `i.handlers[event.Type]` with no check that the binder completed. runtime.go:460-461 records the receipt unconditionally. No field marks an instance as "unbound".
- Concrete scenario: handler A throws, or the store commit fails (CAS conflict or transient DB error at runtime.go:461). The rebind then exceeds 100 ms on a loaded host. Every later `strike.*` event for this mission is recorded as seen and lost until the process restarts. Retransmits are deduped by receipt, so the progress is lost permanently.
- Suggested fix: Make `bind()` build into locals and swap them in only on success. If a rebind fails, mark the instance poisoned so `Dispatch`/`Drain` return an error instead of committing. Alternatively, never discard the previous VM on save failure, since its JS heap is still consistent with the uncommitted snapshot only if handlers are pure.
- Confidence: possible (requires a second failure during recovery; deterministic code path confirmed)

### [MED] [WORKAROUND] Fixed 100 ms wall-clock deadline governs both handler execution and full script binding
- Location: v2/internal/game/runtime.go:316-325 (`time.AfterFunc(100*time.Millisecond, ...)`); also used by bind at runtime.go:303-314
- Detail: Each bind compiles mission_common.js (8.5 KB), authored_strike.js (18 KB) and the mission script (up to 31 KB for crotas_end). It does this at every Open, at every Reload (Open calls bind and then Reload, binding twice, runtime.go:195-205), and after every handler error. Whether an event succeeds therefore depends on host load, GC pauses and `-race` slowdowns, not only on script logic. That contradicts the deterministic design (fixed epoch, fixed `Math.random`, seed). Offline replay (`missionexplore`) can diverge from the live run under load.
- Root-cause question: is the deadline meant to stop runaway scripts (an infinite-loop guard), or to bound latency? Evidence that would settle it: measure p99 bind and handler time per mission under `go test -race` and on the target host.
- Suggested fix: Bind without a deadline, or with a much larger separate compile budget, and cache the compiled `goja.Program` per source hash. Keep the handler limit, ideally an instruction or step budget rather than wall time.
- Confidence: likely (design), possible (observed flakiness not verified)

### [MED] [INCOMPLETE] Legacy snapshot upgrade path is test-only; production rejects the snapshots it claims to upgrade
- Location: v2/internal/game/runtime.go:115-124 (`Open`), :143 `legacy` param, :172 (`legacy && DefinitionHash == ""`), :180 comment "Old built-in snapshots are upgraded on their next atomic save"
- Detail: `game.Open(` has no non-test callers. The only production callers are bap/activity.go:93 and bap/mission_adapter.go:72, which pass `BuiltinDefinition` into `game.OpenDefinition`, and that always has `legacy=false`. A persisted snapshot with an empty `DefinitionHash` is therefore rejected in production with "instance command capability version mismatch". The upgrade logic is exercised only by tests: definition_test.go:309 `TestBuiltinLegacySnapshotUpgrade`, plus runtime_test.go, guardian_test.go and mission_participant_statistics_test.go.
- Related dead or test-only exports, all grep-confirmed:
  - `CreateUnscriptedActivity` (runtime.go:77) is used only by db/talent_upgrades_test.go:318 and bap/crotas_end_rewards_test.go:22.
  - `RestorationScript` / `DarkWithinScript` / `GuardianScript` are exported only for tests. `RestorationScript` lives in runtime.go:22, while every other script lives in its own definition file.
  - `Instance.Reload` is exported but has no callers outside runtime.go and tests.
- Suggested fix: Decide whether pre-DefinitionHash snapshots still exist anywhere. If not, delete `Open`, the `legacy` flag and the upgrade comment, and switch tests to `OpenDefinition(BuiltinDefinition(..))`. If they do exist, route production through the legacy-tolerant path.
- Confidence: confirmed

### [MED] [DUPLICATION] ~30 per-strike definition files are the same 20-line template
- Location: e.g. fist_of_crota_definition.go:11-21, gardens_spire_definition.go:11-21, regicide_definition.go:10-22, the_archive_definition.go:10-20, … (51 `AuthoredStrikeDefinition(` files package-wide; 55 repeat `{Type: "activity.stats", Names: []string{"current"}}`)
- Detail: Every file repeats the same structure: an embed, then `AuthoredStrikeDefinition(Definition{Activity: X, Source: AuthoredStrikeScript(src), Commands: [objective.activate…, encounter.activate…, activity.stats current, activity.complete X, (strike.quest.credit X.complete), activity.results X]})`. Only the objective and encounter name lists differ. The repeated `activity.complete`/`activity.results` names are copies of `Activity`, so a typo in one of them is caught only at runtime when the script emits.
- Suggested fix: Add one helper `authoredStrike(activity, source string, objectives, encounters []string, opts ...strikeOption)` that adds stats/complete/results, plus an optional `withQuestCredit(name)`. Alternatively, use a table keyed by activity, with the embed staying per file.
- Confidence: confirmed

### [MED] [DUPLICATION] Three different mechanisms inject variant/policy values into mission JS; one hash is duplicated in Go and bap
- Location: shield_brothers_definition.go:22, sunless_cell_definition.go:22 and fallen_saber_definition.go:30 (identical `"(function(ctx) { (" + source + ")(ctx, {X:true}); })"` wrappers); shadow_call_definition.go:18, wolves_gambit_definition.go:18, first_firewall_definition.go:91 and undying_mind_definition.go:32 (hand-built `var X = …;` prefixes via `fmt.Sprintf`/string concat)
- Detail:
  - The wrapper form depends on the script file having no trailing `;`. `AuthoredStrikeScript` trims it, but the inner wrap does not, so adding `;` to shield_brothers.js would break only the quest variant.
  - The prefix form builds JS literals with Go formatting verbs (`%q`, `%t`), which only works by coincidence for ASCII.
  - undying_mind_definition.go:32 hard-codes `morgathCombatant:0x915f60d2`, and the same literal appears at bap/undying_mind.go:148 (`binding.QuestCombatantHash = 0x915f60d2`) and in tests (undying_quest_test.go:43, undying_mind_test.go:158).
  - The same split exists for the Ishtar core pickup token: bap/ishtar_collective.go:16 `ishtarCorePickupToken` versus game/scripts/ishtar_collective.js:99 literal `0x8c52c41d`.
- Suggested fix: Add one helper `withPolicy(source string, policy any) string` that `json.Marshal`s a typed Go struct into `var Policy = …;` and always passes it to the binder. Export named constants (e.g. `game.MorgathCombatantHash`) and use them in bap and in the policy struct.
- Confidence: confirmed

### [MED] [TEST] Shared mission harness copy-pasted ~15 times; one copy is verbatim
- Location: summoning_pits_test.go:116-146 (`authoredMissionTrialWithID`), duplicated verbatim by will_of_crota_test.go:104-134 (`willTrial`). Near-copies:
  - ishtar_collective_test.go:27-43 and last_array_pickup_test.go:30-48
  - last_array_test.go:16-32 and undying_mind_test.go:32-52
  - last_rites_test.go:27-39 and promethean_code_test.go:27-38
  - offline_primary_completion_test.go:29-52 and the_dreadnaught_test.go:27-39
  - nexus_test.go:16-27, :85-96, :138-150 (three copies within one file)
  - shield_brothers_test.go:16-28, :118-127
  - sunless_cell_test.go:16-28, winters_run_test.go:16-28, winters_run_taken_test.go:16-31
  - outside this chunk: a_strangers_call, cayde_stash, coming_war, enemy_of_my_enemy, echo_chamber_window
- Detail: The copies differ subtly: some overwrite caller-supplied epoch/scene unconditionally (nexus, shield_brothers, sunless_cell, winters_run), some add `sequence`, some don't. A test author therefore cannot tell which semantics a given scenario relies on.
- Suggested fix: One `missionHarness` in a `harness_test.go` with explicit options (`autoSequence`, `overrideScope`). Delete `willTrial`. Move cross-file helpers there too (`fistCrotaActor`/`fistCrotaKill` used by lost_to_light, the_wakening and wolves_gambit; `chamberNightQuota` by queens_ransom, ruling_house, silent_fang and shrine_oryx; `worldsGraveDestroy` by shrine_oryx and sword_crota; `newDreadnaughtQuestTrial` by shield_brothers and sunless_cell).
- Confidence: confirmed

### [MED] [TEST] Harness derives event scope from the script's own state and mutates caller maps
- Location: summoning_pits_test.go:132-141 (and all copies listed above)
- Detail: Each event's `scene`/`epoch`/`observationEpoch` is copied from `runtime.Snapshot().State` before dispatch. Every positive-path test therefore trivially satisfies the script's scope checks: if the script's own epoch bookkeeping were wrong (e.g. bumping `sceneEpoch` at the wrong time), the harness would echo the wrong value back and the tests would still pass. Only the explicit `-1` negative cases exercise the scope guards. The production adapter (bap) supplies these values independently. The helper also writes into the caller's map. For example, fallen_saber_test.go:62-68 reuses `deposit` after the first send: the second send keeps the first send's scope rather than the current one, which hides scope drift between the two sends.
- Suggested fix: Keep auto-fill for convenience. Add at least one scenario per mission family where the test tracks the expected epoch itself, from the event sequence, and asserts it. Copy `data` before filling.
- Confidence: confirmed

### [LOW] [INCOMPLETE] Capabilities granted but never emitted by their script
- Location: gardens_spire_definition.go:16 (`"exit"`), last_array_definition.go:13 (`"defense_end"`)
- Detail: Neither gardens_spire.js nor last_array.js ever emits these names (literal and phase-derived emits checked). `exit` is driven by bap (bap/gardens_spire_population.go:259), and `defense_end` exists only in bap/last_array_objectives.go:29. Over-granted authority widens the attack surface and misleads readers about what the script controls.
- Suggested fix: Remove them from the definitions, or have the script emit them if they are meant to be script-driven.
- Confidence: likely (other unmatched names, e.g. `wave_N` or `*_resume`, are built dynamically and were checked)

### [LOW] [BUG] Outbox has no backpressure; a poison event or an undrained outbox wedges the mission
- Location: runtime.go:243 (`len(i.emitted) >= 16` aborts the whole handler); runtime.go:368 (1 MiB state limit, which includes `Pending`)
- Detail:
  - A handler that legitimately emits more than 16 commands fails deterministically on every retry, so the event can never be committed (poison).
  - If `Drain` keeps failing (transport down), `Pending` grows with each event until the snapshot exceeds 1 MiB. From then on every `Dispatch` fails with "mission state exceeds limit".
  - Neither condition is surfaced distinctly.
- Suggested fix: Return typed errors (`ErrCommandLimit`, `ErrStateLimit`) and decide a policy. Add tests.
- Confidence: possible

### [LOW] [BUG] Drain holds the instance mutex across arbitrary apply callbacks
- Location: runtime.go:470-485
- Detail: `apply` performs network projection in bap (bap/activity.go:171). Any callback that re-enters the instance (`Snapshot`, `Dispatch`, `EventSeen`) self-deadlocks, because `sync.Mutex` is not reentrant. bap/activity.go:162-163 already works around this by reading the snapshot first. A slow network write also blocks every concurrent Dispatch for that mission.
- Suggested fix: Copy the head command under the lock, release the lock, apply, then re-lock and CAS-remove the command by ID.
- Confidence: possible (no current re-entrant caller found)

### [LOW] [INCOMPLETE] Every reopen re-submits the whole cached Seen set as receipts
- Location: runtime.go:186-191, 376-377
- Detail: `legacySeen` is filled from all `Seen` entries on every durable open, not only legacy ones. So the first commit after each reopen re-inserts up to 256 receipts that are already durable. This is harmless only if the store's insert is idempotent. The comment says the step exists to migrate old snapshots.
- Suggested fix: Migrate once, e.g. only when `DefinitionHash == ""` or a snapshot schema version is absent.
- Confidence: confirmed (behaviour), low impact

### [LOW] [INCOMPLETE] Disclosed placeholder durations/bounds
- Location: wolves_gambit_definition.go:11-13 (`WolvesOracleWindowDurationMillis = 60_000`, explicitly "does not establish the retail duration"); restoration_definition.go:10 (`activity.xp` MaxAmount 250, which equals the global ceiling with no cited source, unlike warmind's "native maximum" 55)
- Suggested fix: Track these as reconstruction constants in notes, or cite the evidence.
- Confidence: confirmed (wolves), possible (restoration bound)

### [LOW] [INCOMPLETE] Misleading error text
- Location: runtime.go:169-170
- Detail: The message says "instance identity or script version mismatch", but the check does not compare script versions. Script changes are handled by Reload at :201.
- Confidence: confirmed

## Tests
- Low-value / implementation-coupled tests:
  - runtime_seed_test.go:35-39: recomputes `sha256(id)[:4]` (the exact formula from runtime.go:224-225), which makes it tautological. Rewrite to assert the seed is stable across reopen, differs between IDs, and stays read-only.
  - the_dreadnaught_test.go:208-210: deletes keys from the private `trial.runtime.snapshot.State` directly, without the mutex, to fake an old snapshot. Rewrite to build the legacy fixture via a store (as definition_test does) or an explicit JSON snapshot.
  - Pervasive assertions on private JS state keys rather than outbox or phase. Examples: first_firewall_test.go:50 `clearedCohorts`, fallen_saber_test.go:77 `bossPhase`, object_parent_test.go:121-130 `carryRevisions`, gardens_spire_test.go:130 `clearedGroups`, sword_crota_test.go:180 `carryRecoveryRequests`. These break on any state-schema refactor. Keep the scenarios, but prefer asserting `Pending` commands, `phase` and `completed`.
  - Exact pending-count assertions: runtime_test.go:37,41 (`len(s.Pending) != 3/4`), restoration_scan_test.go:38,65-71, warmind_test.go:111. These are moderately brittle. Keep, but count by type and name.
  - Nondeterministic map-ordered dispatch: gardens_spire_test.go:22, rising_tide_test.go:24, scourge_of_winter_test.go:24, the_archive_test.go:22, wolves_gambit_test.go:34/60/78. Event order changes between runs, so an order-dependent script bug would make these tests flaky rather than fail consistently. Sort the keys, or test explicit permutations.
  - sword_crota_test.go:53, :115: loops without `t.Run` reuse the same instance ID (`t.Name()`). That only works because the store is nil, and a failure does not say which iteration failed. Use subtests.
  - the_dreadnaught_core_terminal_test.go:33-40: `values` is applied twice (before and after the scope fill), so the first loop is dead. Trivial.
  - Package mixing: last_rites_test.go, promethean_code_test.go, object_parent_test.go, the_dreadnaught*_test.go and mission_cinematic_definition_test.go use `package game` without needing internals (except the_dreadnaught_test and mission_cinematic). Move them to `game_test`.
  - Dark Within mission-policy tests live in runtime_test.go:15-44 and 219-353, mixed with runtime-contract tests. Move them to a dark_within_test.go.
- Valuable tests (keep):
  - runtime_test.go `TestDurableMissionCorrelationAndOutbox`, `TestScriptDeadlineAndRollback`, `TestConcurrentStoreRevisionConflict`, `TestDeployPreservesMissionStateAndOutbox`: real sqlite store, CAS, durable outbox.
  - runtime_receipt_test.go: receipt authority after cache rollover, durable and in-memory.
  - runtime_clock_test.go: explicit issue clock versus fixed JS epoch.
  - mission_cinematic_definition_test.go: authority does not expand.
  - mission_death_statistics_test.go and mission_participant_statistics_test.go: ambient-versus-authoritative death and per-participant XP.
  - warmind_respawn_test.go, restoration_respawn_test.go and warmind_pipe_encounters_test.go: reopen plus death/respawn watermark semantics.
  - Most per-mission scenario tests assert once-only completion/results/quest credit and reject stale epoch, observation and generation. That is the right behaviour coverage.
- Missing behavior coverage:
  - Automatic recovery after a handler error. `TestScriptDeadlineAndRollback` calls `Reload` explicitly, so nothing checks that the implicit rebind restores handlers, or what happens when that rebind fails (BUG-MED above).
  - The more-than-16-emits limit and the 1 MiB state limit (Pending growth while Drain fails).
  - `Drain` partial progress: apply succeeds but save fails, so the command is re-delivered. Delivery is documented as at-least-once but untested at the runtime level.
  - Variant wrappers (shotgun, sword, sleeper) when the script source ends with `;`.

## Files reviewed
- v2/internal/game/runtime.go — 7 findings (BUG-MED rebind, deadline, legacy dead path, outbox limits, Drain lock, receipt resubmit, message)
- v2/internal/game/mission_common.go — clean (part of variant-injection note)
- v2/internal/game/first_firewall_definition.go — variant/policy injection duplication
- v2/internal/game/fist_of_crota_definition.go — boilerplate duplication
- v2/internal/game/gardens_spire_definition.go — boilerplate; unused `exit` capability
- v2/internal/game/ishtar_collective_definition.go — boilerplate
- v2/internal/game/last_array_definition.go — boilerplate; unused `defense_end` capability
- v2/internal/game/last_rites_definition.go — boilerplate
- v2/internal/game/lost_to_light_definition.go — boilerplate
- v2/internal/game/nexus_definition.go — boilerplate
- v2/internal/game/promethean_code_definition.go — boilerplate
- v2/internal/game/queens_ransom_definition.go — boilerplate
- v2/internal/game/regicide_definition.go — boilerplate
- v2/internal/game/restoration_definition.go — uncited XP bound 250
- v2/internal/game/rising_tide_definition.go — boilerplate
- v2/internal/game/ruling_house_definition.go — boilerplate
- v2/internal/game/scourge_of_winter_definition.go — boilerplate
- v2/internal/game/shadow_call_definition.go — policy-prefix injection
- v2/internal/game/shadow_thief_definition.go — boilerplate
- v2/internal/game/shield_brothers_definition.go — duplicated variant wrapper
- v2/internal/game/shrine_oryx_definition.go — boilerplate
- v2/internal/game/siege_of_the_warmind_definition.go — boilerplate
- v2/internal/game/silent_fang_definition.go — boilerplate
- v2/internal/game/summoning_pits_definition.go — boilerplate
- v2/internal/game/sunless_cell_definition.go — duplicated variant wrapper
- v2/internal/game/sword_crota_definition.go — boilerplate
- v2/internal/game/the_archive_definition.go — boilerplate
- v2/internal/game/the_dreadnaught_definition.go — boilerplate
- v2/internal/game/the_wakening_definition.go — boilerplate
- v2/internal/game/undying_mind_definition.go — magic hash 0x915f60d2 duplicated with bap
- v2/internal/game/warmind_definition.go — clean (exported WarmindScript only used locally)
- v2/internal/game/will_of_crota_definition.go — boilerplate
- v2/internal/game/winters_run_definition.go — boilerplate
- v2/internal/game/winters_run_taken_definition.go — boilerplate
- v2/internal/game/wolves_gambit_definition.go — disclosed placeholder duration
- v2/internal/game/worlds_grave_definition.go — boilerplate
- v2/internal/game/runtime_test.go — valuable; Dark Within policy tests misplaced; exact pending counts
- v2/internal/game/runtime_clock_test.go — valuable
- v2/internal/game/runtime_receipt_test.go — valuable
- v2/internal/game/runtime_seed_test.go — tautological formula
- v2/internal/game/fallen_saber_test.go — harness map reuse; private-state asserts
- v2/internal/game/first_firewall_test.go — good; private-state asserts
- v2/internal/game/fist_of_crota_test.go — good; helpers used cross-file
- v2/internal/game/gardens_spire_test.go — map-order dispatch
- v2/internal/game/guardian_test.go — good (uses test-only legacy Open)
- v2/internal/game/ishtar_collective_pickup_test.go — good
- v2/internal/game/ishtar_collective_test.go — duplicated harness
- v2/internal/game/last_array_pickup_test.go — duplicated harness; good negatives
- v2/internal/game/last_array_recovery_test.go — good
- v2/internal/game/last_array_test.go — duplicated inline harness
- v2/internal/game/last_rites_test.go — duplicated harness; internal package unnecessarily
- v2/internal/game/lost_to_light_test.go — cross-file helper coupling
- v2/internal/game/mission_cinematic_definition_test.go — valuable
- v2/internal/game/mission_death_statistics_test.go — valuable
- v2/internal/game/mission_participant_statistics_test.go — valuable
- v2/internal/game/nexus_test.go — 3 copies of harness in one file
- v2/internal/game/object_parent_test.go — private-state coupled
- v2/internal/game/offline_primary_completion_test.go — good (retransmission invariant); duplicated harness
- v2/internal/game/promethean_code_test.go — duplicated harness
- v2/internal/game/queens_ransom_test.go — good
- v2/internal/game/regicide_test.go — good
- v2/internal/game/restoration_respawn_test.go — valuable (durable reopen)
- v2/internal/game/restoration_scan_test.go — exact pending ordering
- v2/internal/game/rising_tide_test.go — map-order dispatch
- v2/internal/game/ruling_house_test.go — good
- v2/internal/game/scourge_of_winter_test.go — map-order dispatch
- v2/internal/game/shadow_call_test.go — good (deadline boundary)
- v2/internal/game/shadow_thief_test.go — good
- v2/internal/game/shield_brothers_test.go — duplicated harness x2
- v2/internal/game/shrine_oryx_core_terminal_test.go — good
- v2/internal/game/shrine_oryx_test.go — good
- v2/internal/game/siege_of_the_warmind_test.go — good
- v2/internal/game/silent_fang_test.go — good
- v2/internal/game/summoning_pits_test.go — hosts shared harness (should move)
- v2/internal/game/sunless_cell_test.go — duplicated harness
- v2/internal/game/sword_crota_test.go — loops without subtests
- v2/internal/game/the_archive_test.go — map-order dispatch
- v2/internal/game/the_dreadnaught_core_terminal_test.go — redundant loop
- v2/internal/game/the_dreadnaught_test.go — mutates private snapshot
- v2/internal/game/the_wakening_test.go — good
- v2/internal/game/undying_mind_test.go — duplicated harness; magic hash
- v2/internal/game/undying_quest_test.go — good
- v2/internal/game/warmind_infiltration_respawn_test.go — valuable
- v2/internal/game/warmind_pipe_encounters_test.go — valuable
- v2/internal/game/warmind_piperoom_test.go — valuable
- v2/internal/game/warmind_respawn_test.go — valuable
- v2/internal/game/warmind_scan_test.go — good
- v2/internal/game/warmind_test.go — good; exact pending count
- v2/internal/game/will_of_crota_test.go — verbatim harness copy (`willTrial`)
- v2/internal/game/winters_run_taken_test.go — duplicated harness
- v2/internal/game/winters_run_test.go — duplicated harness
- v2/internal/game/wolves_gambit_hud_test.go — good
- v2/internal/game/wolves_gambit_test.go — map-order dispatch
- v2/internal/game/worlds_grave_test.go — good

---
<!-- files: v2/internal/investment/account_currencies.go .. v2/internal/investment/weapon_stats.go -->
# Chunk 25 findings

## Summary
`v2/internal/investment` is mostly small, defensive catalog loaders over embedded JSON. Load-time validation is strict, and returned values are cloned before callers see them. `go vet` is clean and the package tests pass. I found no high-severity correctness bug. The main problems are structural:
- Three overlapping quest catalogs. `reward_policies.json` steps and chains are 100% duplicated inside `quest_progression_policies.json`, which makes the legacy fallback unreachable.
- Activity-completion quest credit is declared in three places, and the declarations disagree on difficulty-alias policy.
- One computed-flag catalog is loaded but never used in production.
- Some compatibility policies come from emulator trials or single captures and include flags whose meaning is unknown (Warmind link, initial-restoration flag).
- Several large per-activity tables are hand-written Go switches/maps, while the rest of the package is data-driven.

## Findings

### [MED] [DUPLICATION] Legacy `reward_policies.json` steps and chains are fully subsumed by `quest_progression_policies.json`; fallback path is dead
- Location: v2/internal/investment/quest_progression_policy.go:383-406 (`QuestStepTransitionByKind` fallback), :408-424 (`QuestStepTransitions` merges both), v2/internal/investment/reward_policies.go:100-136 (`QuestRewardByKind`, `QuestRewardByVendorEvent` read only the legacy steps), v2/internal/investment/quest_chains.go:14-44 (three chain sources merged)
- Detail: I checked the embedded data. All 16 `reward_policies.json` `steps` raw kinds also exist as `transitions` in `quest_progression_policies.json`, and each of those transitions has a `reward` identical in every field. All 77 legacy chain steps and all 31 `story_rewards.json` chain steps are also present in the quest-progression chains. Because the new catalog is checked first, the fallback at quest_progression_policy.go:389-405 (comment: "Preserve the previously supported reward policies while the finite source inventory is expanded") cannot be reached with current data. The legacy copy also differs in one way: for 9 vendor steps (38705, 38927-38929, 39090, 39124, 39125, 39129, 39130) the legacy `vendorBindings` omit the `eligibility` block that the transitions carry (e.g. 38705: `allOf[not history 5932=3, notBeforeUnixSeconds 1442307600]`). `QuestRewardByVendorEvent` returns that unconstrained binding. In production it is used only as a pre-gate (`db/quest_rewards.go:403`), and the authoritative check is `ApplyQuestVendorAction`. Any future caller that trusts the returned binding would skip eligibility.
- Evidence: Python diff of the embedded JSON: legacy 16, transitions 430, overlap 16; reward fields diff=0; vendorBindings differ for 9 kinds. Chains: rp∩qp=77/77, story∩qp=31/31.
- Suggested fix: Delete `steps` and `chains` from `reward_policies.json`, keeping `activities` only. Remove the fallback branch. Reimplement `QuestRewardByKind` and `QuestRewardByVendorEvent` on top of `questProgressionPolicies.Transitions`. Keep a single chain source, and keep story declarations as an annotation joined by kind.
- Confidence: confirmed (duplication and dead fallback). The eligibility omission is latent, not an active bug.

### [MED] [DUPLICATION] Activity-completion quest credit is declared in three places, with different alias policy
- Location: v2/internal/investment/strike_quest_policy.go:24-223 (`StrikeQuestCreditByName`, exact `ActivityHashes`); v2/internal/investment/quest_objective_events.json via quest_objective_events.go:29-67 (`eventKind: "activity-completed"`, 33 bindings, all but two with `activityHash: 0`); v2/internal/investment/reward_policies.go:11-19 (`MissionRewardPolicy.QuestObjective`, used by mission_quest_policy.go:11 and quest_progression_policy.go:458)
- Detail: These raw kinds and objectives appear both in `StrikeQuestCreditByName` and as `activity-completed` event bindings: sword-crota 39081/4246490442, dark-beyond 39105, worlds-grave 39107, chamber-night 39109, scourge-of-winter 39114, a-kell-rising 39116, the-silent-fang 39121, ruling-house 39123, wolves-gambit 39126, queens-ransom 39128, a-strangers-call 39132, eye-of-a-gate-lord 39136, black-garden 39142. restoration, dark-within and warmind also appear in both the event bindings and `reward_policies.activities[].questObjective`. The event matcher (`db/quest_facts.go:204`) treats `activityHash==0` as "any hash of this kind". The strike credit and its tests (`main_story_quest_policy_test.go:67` "credit admitted foreign activity or difficulty") deliberately reject every hash except one. The two declarations therefore disagree on whether a difficulty alias of the same kind may credit. No alias hash (e.g. 0xaa18b4c0 for black-garden) is registered as a server activity today, so this is latent.
- Suggested fix: Pick one source of truth for "completion of activity X credits objective Y", with an explicit hash allow-list, and derive the other paths from it. Moving `StrikeQuestCreditByName` into JSON next to `quest_objective_events.json` would also remove the 200-line switch.
- Confidence: confirmed (duplication); possible (behavioral divergence if aliases are ever registered).

### [MED] [INCOMPLETE] `quest_progression_flags.json` / `QuestComputedFlagProgressions` is loaded and validated but never used in production
- Location: v2/internal/investment/quest_progression_flags.go:11-47
- Detail: The 37 KB catalog of "native source8" computed flags (148 runtime flags derived from progression rank) is parsed at init and SHA-checked. Its only consumer is `quest_progression_policy_test.go:20`. Rows whose progression is not implemented are silently skipped (line 31: "An unimplemented native progression remains unresolved"). None of these runtime flags are referenced by any eligibility or history requirement in `quest_progression_policies.json` (checked by walking the JSON).
- Suggested fix: Either wire computed flags into eligibility and history projection (that is presumably the intent: client-side level-gated flags), or drop the catalog and test until that happens.
- Confidence: confirmed

### [MED] [WORKAROUND] Warmind Sparrow link writes four flags copied from one capture, two of unknown meaning
- Location: v2/internal/investment/warmind_link_policy.go:7-36 (callers: v2/internal/db/warmind_sparrow.go:90, v2/internal/bap/warmind_sparrow.go:35)
- Detail: The flags `0xb68ac953, discovery, 0x3241576f, 0xa83cc725` are copied from "June 16 frame 55863/55865". The comment says "their retail server write predicates have not been recovered" and "the meaning of a83cc725/runtime0b3e remain unknown". This replays observed state rather than implementing a rule.
- Root-cause question: Which server-side condition (Director requirement, activity-global 42cf25b4, vehicle grant) writes 3241576f and a83cc725?
- Evidence that would settle it: The Director/compound-expression consumers of runtime 09cb/0b3e (the generated usage catalog already joins some), plus a second hardware capture of the Warmind Sparrow grant on a different character or account state.
- Suggested fix: Keep it, but mark it explicitly as replay-derived (e.g. a `Basis` field the way the reward policies do). Add a test pinning the four slots against the capture fixture.
- Confidence: confirmed (as described in code)

### [MED] [WORKAROUND] `HistoryInitialRestoration` (slot 673) default comes from isolated RPCS3 trials
- Location: v2/internal/investment/character_history.go:20-24, 34-41; cleared in v2/internal/db/activity_awards.go:319-326 and v2/internal/db/character_history.go:28
- Detail: "Isolated RPCS3 trials show that enabling this flag on a new character enables the initial restoration cinematic." Every new character gets history[673]=True and every other slot (including 1628..2047, which have no source mapping) gets HistoryFalse. The policy is emulator-derived.
- Root-cause question: What history did the retail server send for a freshly created character? Is 2c39ab77 written by character creation or by the intro activity?
- Evidence that would settle it: The first selected-character 80801714/history payload for a brand-new character in a hardware capture.
- Confidence: confirmed (as described)

### [LOW] [DUPLICATION] Large policy tables are hand-coded in Go while the rest of the package is JSON-driven
- Location: v2/internal/investment/strike_quest_policy.go:24-223 (31-case switch); strike_rewards.go:29-37 (weapon/armor pools); crotas_end_rewards.go:17-39; relic_activity_rewards.go:19-39; relic_turn_ins.go:16-24; heroic_strike_rewards.go:6-18; nightfall_strike_rewards.go:8-27
- Detail: The Cryptarch pool, bounty rewards, quest progression and story rewards are embedded JSON with load-time validation. The structurally identical policies listed above are literal Go tables, some with validation only at call time (`OrdinaryStrikeRewards` returns an error per roll when a pool kind is wrong). The heroic and nightfall playlist-child maps hard-code data that `v2/internal/bap/installed_strikes_generated.go` already derives from installed packages; tests re-verify them against a `progress_logs/` fixture.
- Suggested fix: Move these into JSON catalogs validated at init, as with `cryptarch_policy.json`. Derive the playlist children from the generated installed-strikes data.
- Confidence: confirmed

### [LOW] [BUG] Ability and passive-perk projection disagree on which acquired steps are active
- Location: v2/internal/investment/talents.go:120 vs :154-160
- Detail: `ActiveAbilityPatterns` treats a selection as active when `state.Nodes[node] > stepIndex`, so any step at or below the acquired step counts. `ActivePassivePerks` uses only `step.Step == acquired`. If a node advances to step 1 and `state.Abilities` still references step 0, the old ability pattern is still emitted while the perks switch to step 1. Whether multi-step ability nodes exist in the installed grids, and what native semantics apply, was not verified.
- Suggested fix: Use one predicate for both. Add a multi-step fixture test.
- Confidence: possible

### [LOW] [BUG] `StoredCharacterHistory` silently truncates or zero-pads `native_history`
- Location: v2/internal/investment/character_history.go:53-54
- Detail: `copy(history, profile.History)` drops entries past 2048 and leaves missing entries as 0 (Unknown). It also never rejects values above 3. A corrupt or oversized stored profile is therefore accepted without error. `CharacterNativeValues` (native_values.go:24) does reject wrong lengths, so the two are inconsistent.
- Suggested fix: Reject `len != 0 && len != HistoryEntryCount` and values above 3.
- Confidence: confirmed (behavior); impact limited to corrupt data

### [LOW] [INCOMPLETE] Exported, validated catalog APIs with no production callers
- Location: story_rewards.go:204-247 (`StoryActivityRewardsByHash`, `StoryVendorOffers`, `DocumentedStoryRewardsByQuestHash`); unlock_flags.go:141-153 (`EncodeCharacterUnlockFlags`); bounty_rewards.go:68 (`BountyRewardsByRawKind`, used only inside the package); character.go:138-141 and character_history.go:12 (`ItemLocationUnknown`, `ItemLocationVendor`, `HistoryUnknown`)
- Detail: The `activities`, `vendorGroups` and `documentedChainRewards` sections of `story_rewards.json` are loaded and validated, but only tests read them. `EncodeCharacterUnlockFlags` validates slot and value, yet every production writer bypasses it and calls `json.Marshal(map[int]uint8)` directly: db/unlock_flags.go:55, db/quest_native_flags.go:102-116 (which re-implements `value<<1 | 1` inline instead of using `LegacyHistory*`), db/activity_checkpoints.go:181, db/progression_baseline.go:117.
- Suggested fix: Route the db writers through `EncodeCharacterUnlockFlags` and add a legacy-encode helper. Delete or unexport the story lookups until a feature uses them.
- Confidence: confirmed (grep)

### [LOW] [ARTIFACT] Debug-only RE metadata is compiled into the core catalog package
- Location: v2/internal/investment/unlock_flag_usages_generated.go (4,976 lines), unlock_flags.go:50-54 (`unlockFlagAnnotations`: "live-proven", "static join; insufficient alone"), unlock_flags.go:177-184
- Detail: `Name`, `Usages` and `Annotation` are read only by `v2/internal/debugapi/server.go`. Every definition clones its usages at init. Annotations such as "(live-proven)" record investigation status, not data.
- Suggested fix: Move the usage catalog and annotations into a debugapi-owned package or file, and keep `investment` limited to hash, runtime ID and slot.
- Confidence: confirmed

### [LOW] [INCOMPLETE] Some catalogs skip load-time uniqueness or schema checks
- Location: api_items.go:68-80, 121-127 (`apiItemsByKind` is built by iterating a map, so a duplicate raw kind would resolve nondeterministically); talents.go:49-59 and 107-113 (`ActiveAbilityPatterns` finds the grid by `Index` via map iteration); import_buckets.go:18-28; reward_policies.go:59-85 (does not validate `Activities`, `QuestObjective`, or `VendorBindings`; only `reward_policies_test.go:5` checks them); collectible_rewards.go:20 (validated lazily via `sync.OnceValues`, unlike the other catalogs that panic at init)
- Detail: I checked the current data: no duplicate raw kinds or hashes among 6,489 items, no duplicate grid indices among 1,117 grids, at most 30 nodes per grid (under the 36-entry `TalentState.Nodes`), and ability slots of at most 4. So nothing breaks today. These invariants live only in data, though. A malformed `gold_chest_rewards.json` would fail at the first chest open, not at startup.
- Suggested fix: Assert uniqueness and bounds at init. Index grids by `Index` once, which also removes the O(1117) scan per projection call.
- Confidence: confirmed

### [LOW] [ARTIFACT] Evidence citations point to untracked locations
- Location: installed_ghost_patterns.go:9 cites `captures/ps3/analysis/20261010-installed-ghost-pattern/contract.json`, which is untracked; the tracked copy is `testdata/research/ps3/analysis/20261010-installed-ghost-pattern/contract.json`. strike_quest_policy.go:7 cites `20261008-strike-inventory/dreadnaught/quest-variant-bindings.json`, which exists only in untracked `captures/`, not in `testdata/research`.
- Suggested fix: Update the comments to the tracked `testdata/research/...` paths, and promote the dreadnaught binding file.
- Confidence: confirmed (`git ls-files`)

### [LOW] [DUPLICATION] D1 reset hour hard-coded twice
- Location: v2/internal/investment/relic_turn_ins.go:40-47 (daily) and v2/internal/db/weekly_awards.go:28-33 (weekly), both `time.Date(..., 9, 0, 0, 0, time.UTC)`
- Suggested fix: Share a single `D1ResetHourUTC` constant or reset helper. Note that `NextDailyReset` has no test.
- Confidence: confirmed

### [LOW] [ARTIFACT] Capture-derived demo profiles live in the catalog package
- Location: demo_inventory.go, account_history.go:15-38, account_offers.go:14-36, native_values.go:30-55
- Detail: `guardian-intro` and `tower-solo-gold` seed payloads (sources `guardian-inventory` and `tower-solo-gold-character-select-inventory`) are embedded in production code, selected by a bare `intro bool`. They are used only for explicit DB seeding (db/store.go:329), which is acceptable. A seed package keyed by profile name would keep capture-derived state out of the catalog package.
- Confidence: confirmed

### [LOW] [INCOMPLETE] Generated files are reproducible only with local extracted rows
- Location: unlock_flags_generated.go (tools/generate_investment_unlock_flags.py), unlock_flag_usages_generated.go (tools/generate_director_unlock_slot_catalog.py)
- Detail: Both generators exist and are documented in tools/README.md:345-376. Their inputs are SHA-pinned rows under ignored `.d1/runlogs/director-unlock-package-scan-20260731/...` plus a local Bungie manifest SQLite. There is no `go:generate` directive. Inputs are game-derived, so this is expected, but nothing in-tree can check the outputs. `unlock_flags_test.go` pins five rows, which partly compensates.
- Confidence: confirmed

## Tests
- Low-value or implementation-coupled tests:
  - reward_policies_test.go:58-145: six near-identical per-mission tests (`TestShrineOryx...`, `TestRisingMissions...`, `TestRegicide...`, `TestSilentFang...`, `TestGardenAndRulingHouse...`, `TestQueensRansom...`, `TestWolvesGambit...`). Each restates the catalog (XP 4000, a `Basis` string literal, `len(Sources)==1`). These are change detectors over the same JSON. Rewrite as one table-driven test, ideally against an independent guide fixture; keep only the "alias not admitted" checks.
  - reward_policies_test.go:43 (`marks != 7 || vendors != 9`), bounty_rewards_test.go:10 (`len == 261`), unlock_flags_test.go:42 (`NamedDefinitionCount() != 339`): count change detectors over generated or authored data. Delete them or replace with invariants.
  - nightfall_strike_rewards_test.go:57 (`NightfallVanguardReputationAmount != 500`) tests that a constant equals itself. Delete it.
  - heroic_strike_rewards_test.go:10-50 and nightfall_strike_rewards_test.go:10-50 are near-duplicates (identical fixture parsing; only node 317 vs 71 and counts 11 vs 18 differ). Both read `progress_logs/2026-10-09-strike-mode-audit-evidence/...`, an append-only history directory, not a test fixture directory. Merge them and move the fixture to `testdata/`.
  - Defensive-copy tests are repeated about nine times: demo_copy_test.go, catalog_isolation_test.go:8, unlock_flags_test.go:77, reward_policies_test.go:94, quest_progression_policy_test.go:50, talent_activation_sources_test.go:117, item_dismantle_test.go:128, bounty_rewards_test.go:24-35, plus parts of story_rewards_test.go. Each is useful but tied to the implementation; consolidate them into one table-driven aliasing test.
  - story_rewards_test.go:40-89 tests `StoryVendorOffers`, `StoryActivityRewardsByHash` and `DocumentedStoryRewardsByQuestHash`, which have no production callers (it tests dead code). quest_progression_policy_test.go:8 tests the production-unused `QuestComputedFlagProgressions`, though with independent values.
  - character_test.go:9-30: a triple-nested loop repeats identical class/race/gender checks 18 times. Flatten it; keep the hash pins.
  - talents_test.go:39-59 and catalog_isolation_test.go:54-74 mutate package globals (`talentGrids`, `progressionDefinitions`). This is safe only while no test uses `t.Parallel`; prefer injecting a catalog.
- Valuable tests (keep):
  - installed_ghost_patterns_test.go (independent package bytes plus hardware controls)
  - talent_activation_sources_test.go:13 and item_dismantle_test.go:141 (decode native bytes independently)
  - main_story / chalice / saber_sleeper / undying policy tests against tracked `testdata/research` bindings
  - quest_selectors_test.go and item_visual_test.go:15 (hardware rows)
  - light_test.go (formula with external reference)
  - crotas_end_rewards_test.go and strike_rewards_test.go (class, difficulty and determinism invariants)
  - item_dismantle rejection and XP-threshold tests
  - malformed-catalog tests for bounty and story catalogs
  - unlock-flag decode and reject tests
  - native_values_test.go
- Missing behavior coverage:
  - `NextDailyReset` has no tests anywhere; the exact-09:00 boundary and non-UTC inputs matter.
  - `RelicActivityRewardFor`, `DvalinDropDestination`, `CheckpointPolicy`, `WarmindSparrowLinkHistory`, `BaseWeaponStats` (Light dropped, Attack overridden), `VaultBucketHash`, `QuestStepTransitions` (merge and sort), `CustomizationIndex` (the 0x811c9dc5 → -1 sentinel), and `GoldChestRewards` have no unit tests in this package; I found none elsewhere by grep except via db for some.
  - `ProgressionDefinition.Rank` with `Repeat=true` has no tests.
  - No test covers the `StoredCharacterHistory` length and value handling.

## Files reviewed
- account_currencies.go: clean
- account_history.go: demo seed note
- account_offers.go: demo seed note
- activity_checkpoints.go: clean
- activity_completion_flags.go: clean (narrow, documented compatibility rule)
- api_item_resolution_test.go: fine
- api_items.go: load-uniqueness note
- bounties.go: clean
- bounty_rewards.go: export used only internally
- bounty_rewards_test.go: count change-detector; otherwise good
- catalog_isolation_test.go: global mutation; copy-test duplication
- chalice_quest_policy_test.go: valuable
- character.go: unused enum values
- character_history.go: RPCS3-trial default; truncation
- character_test.go: redundant loops
- collectible_rewards.go: lazy validation
- crotas_end_rewards.go: inline tables
- crotas_end_rewards_test.go: valuable
- cryptarch.go: clean
- cryptarch_test.go: fine
- customization.go: clean
- demo_copy_test.go: copy test
- demo_inventory.go: demo seed note
- heroic_strike_rewards.go: hand-maintained map
- heroic_strike_rewards_test.go: duplicate of the nightfall test; progress_logs fixture
- import_buckets.go: no validation
- import_history_test.go: fine
- installed_ghost_patterns.go: stale evidence path
- installed_ghost_patterns_test.go: valuable
- inventory_unlocks.go: clean
- item_dismantle.go: clean
- item_dismantle_test.go: valuable
- item_visual_test.go: valuable
- light.go: clean
- light_test.go: valuable
- main_story_quest_policy_test.go: valuable
- mission_quest_policy.go: part of the triple-declared credit
- native_values.go: clean
- native_values_test.go: valuable
- nightfall_strike_rewards.go: hand-maintained map
- nightfall_strike_rewards_test.go: duplicate; constant self-test
- progressions.go: clean
- progressions_test.go: fine; no Repeat case
- quest_chains.go: three-source merge (duplication)
- quest_loot.go: clean
- quest_native_sources.go: clean
- quest_objective_events.go: overlaps strike credit
- quest_objectives.go: clean
- quest_policy_validation.go: clean
- quest_progression_flags.go: unused in production
- quest_progression_policy.go: dead legacy fallback
- quest_progression_policy_test.go: tests the unused API in part
- quest_purchases.go: clean
- quest_selectors_test.go: valuable
- reference_layout.go: clean
- relic_activity_rewards.go: inline table
- relic_talents.go: clean
- relic_turn_ins.go: inline table; reset duplication; untested reset
- reward_policies.go: legacy duplicate catalog; weak load validation
- reward_policies_test.go: change-detector duplicates
- saber_sleeper_policy_test.go: valuable
- story_rewards.go: three production-unused lookups
- story_rewards_test.go: tests dead APIs; malformed-catalog test is good
- strike_quest_policy.go: hard-coded switch; duplicate credit; stale citation
- strike_rewards.go: inline pools
- strike_rewards_test.go: valuable
- talent_activation_sources_test.go: valuable
- talent_upgrades.go: clean
- talents.go: possible step-semantics mismatch; linear grid scan
- talents_test.go: global mutation
- undying_quest_policy_test.go: fine
- unlock_flag_usages_generated.go: generator exists, needs local inputs; debug-only data
- unlock_flags.go: Encode helper bypassed; debug annotations
- unlock_flags_generated.go: generator exists, SHA-pinned local input
- unlock_flags_test.go: count change-detector; rest good
- warmind_link_policy.go: capture-replay workaround
- weapon_stats.go: clean

---
<!-- files: internal/bapwire/activity_state.go .. v2/cmd/mission-state-explore/main.go -->
# Chunk 27 findings

## Summary
The shared codecs (`internal/*`) are mostly solid: bounds checks are consistent, MSB-first bit order is used the same way in reader and writer, protobuf varints are bounded, and the bdDTLS, manifest and channel parsers fail closed. `go vet ./internal/...` and `go test ./internal/...` pass. I found no confirmed high-severity codec bug.

The main problems:
- **SignOn advertises retail constants.** It sends Bungie retail peer IPs and a fixed manifest GUID. The GUID is independent of the manifest the server actually serves.
- **Two parallel schema encoders.** Hand-written encoders duplicate layouts that the generic `schema.json` writer already encodes.
- **Dead or test-only exports.** For example `ApplicationMemoryChallenge`, `SealPKCS7CBCRecord`, `PeerIntroduction` and `WorldActivityLogAttributes`.
- **Stale package-split rationale.** All `internal/*` consumers are now in `v2/` only.

v2 re-implementation of bit/varint/hash helpers is limited:
- **Production code** uses the shared codecs through thin alias shims.
- **Test files** re-implement MSB bit poking in about 20 places.
- **Constant tables** for Demonware packet types are duplicated.

## Findings

### [MED] [ARTIFACT] SignOn content config advertises captured Bungie retail peer IPs and capture constants
- Location: internal/signon/content_config.go:129-147, internal/signon/signon.go:147-148, internal/signon/metadata.go:45-60
- Detail: `retailClientConfiguration()` is always sent in production (v2/internal/app/server.go:365-366 sets `RetailContent: true, RetailRoot: true`). It hard-codes:
  - `PeerEndpoints: {"205.234.118.91:3074", "205.234.119.91:3074", "205.209.17.91:3074", "205.209.18.91:3074"}`. These are raw IPs of Bungie's retail datacenter, so DNS redirection cannot reroute them.
  - `UploadHost: "dm-tiger.upload.deadorbit.net"` and `RequestToken: 0x004c5486fb7e3c00`.
  - `Unknown01A0: 0x7c388000000000` and `Unknown0428/0427: 0x3bc49ba6`.
  - `retailContentPath`, including the capture's `?d=636053246375711299` query string.
  - `retailRootMetadata.SiloID 0x90e7330801f40000` and `retailRootParameters {0xe0000002, 0xe0000001}`.
  
  notes/signon.md documents that these are stable across six captures, but the meaning of the eight endpoints (tag 0xe8331) is unresolved. If the client contacts them (telemetry, matchmaking fallback), traffic leaves the private network.
- Evidence: notes/embedded-payload-layouts.md:110 only says "eight endpoints". No code or notes establish who consumes them.
- Suggested fix: Make the peer endpoints configurable and default them to empty strings, or to the local world/STUN address. Find the consumer of tag 0xe8331 in Ghidra before choosing. Treat the other unknowns as "retail defaults" in one named struct with a provenance comment, which mostly exists already.
- Confidence: confirmed (values sent); possible (that the client uses them).

### [MED] [BUG] SignOn manifest GUID is fixed and independent of the manifest actually served
- Location: internal/signon/content_config.go:142 (`ManifestGUID: "02d60127-64c7-4bdb-92fd-f1178b961bfa"`); internal/manifest/manifest.go:72-76 (package synthesis uses GUID `"d1-local-config"`); v2/cmd/d1-v2-server/main.go:55,58 (`-content-manifest-file`, `-package-dir`)
- Detail: SignOn tag 0x65 always advertises the retail GUID. When the operator uses `-package-dir`, the served manifest's root field 5 is `d1-local-config`. A custom `-content-manifest-file` can carry any GUID. The two values then disagree. The embedded default catalog matches only by coincidence (manifest_test.go:24 asserts the same literal).
- Evidence: `retailContentConfig(opts)` takes only `RetailContentBaseURL`/`RetailContentPath` overrides. Nothing in `signon.Options` is derived from `manifest.Options`.
- Suggested fix: Derive `ManifestGUID` from the configured `manifest.Document.Content.GUID` when the app is wired (v2/internal/app/server.go), or validate at startup that they match.
- Confidence: possible. Whether the client cross-checks the GUID (cache key or validation) is unverified.

### [MED] [DUPLICATION] Hand-written schema encoders duplicate the generic schema.json writer
- Location: internal/bapwire/resource_lifecycle.go:21-38 (`AccountCharacterLinks`, 0x80801921), 125-141 (`CompactCharacterActivity`, 0x80801810), 168-217 (`SelectedActivityDelta`, 0x80801714, `for field := range 18`), 392-410 (`AccountServices`, 0x808018c7, `w.WriteUint(0, 23)`); twin: internal/bapwire/schema.go:84-179 (`writeSchemaValue`, driven by schema.json)
- Detail: I checked each hand encoder against schema.json:
  - 0x808018c7 has 26 fields. Fields 23/24/25 are bindings, 0x6F48 and 0x7048, which matches the 23 leading absent bits.
  - 0x80801714 has 18 fields.
  - The nested network struct 0x808018dd has 5 fields, which matches `WriteUint(0, 2)` after `Target`.
  
  They all match today. But field counts, widths and presence bits are hard-coded a second time as magic numbers (`23`, `18`, `2`). Nothing cross-checks them against schema.json, so a schema update would drift silently.
- Evidence: `rg 'selectedSchemas|SchemaDefinitions' v2/internal/bap/*_test.go` shows no test that walks these encoders' output with the generic descriptor.
- Suggested fix: Lower the typed structs into `SchemaFields` (biases applied in the typed layer) and emit them through `SchemaRecord.WriteTo`. At minimum, add one test per typed encoder that decodes its output with a generic schema walker over `schemaDefinitions` and checks that the bit extent is consumed exactly.
- Confidence: confirmed (duplication); possible (future drift).

### [MED] [INCOMPLETE] Dead or test-only exported codec API
- Location and status:
  - internal/bapwire/challenge.go:7-36 (`ApplicationMemoryChallenge`): no references anywhere, including tests. notes/embedded-payload-layouts.md says "Both application challenges use ApplicationMemoryChallenge", but v2 never sends 0x1c (`NewApplicationChallenge` has no callers either).
  - internal/bapwire/crypto.go:134-143 (`SealPKCS7CBCRecord`): unused.
  - internal/bapwire/appearance.go:104-114 (`WriteAppearance`): test-only.
  - internal/bapwire/activity_state.go:117-141 (`ActivityStateMode16`, `ParseActivityStateMode16`): test-only. Only the constant is used, renamed `ActivityStateModeRelay` at v2/internal/bap/packets.go:709, which asserts a "relay" meaning that the bapwire comment explicitly disclaims.
  - internal/bapwire/resource.go:146-167 (`Clone`, `IsZeroLengthUpdate`): test-only.
  - internal/stunwire/handshake.go:108-118 (`PeerIntroduction`): unused.
  - internal/stunwire/peer_packets.go:36-54 (`WorldActivityLogAttributes`, which dumps full packet hex): unused.
  - internal/wire/raw.go (`RawVarintField`): test-only. `ReplaceRawVarintField` is used only by v2/internal/bap/director_capture_test.go:280, a capture-rewrite test helper.
  - internal/wire/wire.go:44 (`Fixed64`): test-only.
  - internal/demonware/tickets.go:66 (`TokenUsername`) and :28 (`NewClientTicket`): only used inside the package.
- Suggested fix: Delete the unused items. Move the capture-rewrite helpers (`raw.go`) into a test-only package, or next to `director_capture_test.go`. Fix the stale note about the application challenge and the "Relay" alias name.
- Confidence: confirmed (grep across repo excluding captures/).

### [MED] [WORKAROUND] HTTP fallback returns 200 for any unmatched endpoint
- Location: internal/httpcommon/handlers.go:40-82
- Detail: `Fallback` handles every request no other route claims:
  - **HEAD** gets 200 for any path.
  - **"upload" or "ticket_drop"** gets 204.
  - **"motd"** gets a placeholder JSON MOTD ("Destiny private server development environment").
  - **"version", "manifest" or "content"** gets `{"version":..., "status":"ok"}`.
  - **Anything else** gets `{"status":"ok","host":...,"path":...}`.
  
  This hides unmapped client endpoints behind success responses whose shape is invented and not grounded in a capture. The substring match is very broad: any path containing "content" counts as "version". Also, routing checks `IsContentManifestRequest` first (`strings.Contains(path,"manifest")`, line 91), so any path containing "manifest" on any host returns the binary manifest.
- Root-cause question: which of these endpoints does the client actually call, and what does it require?
- Evidence that would settle it: per-route hit counts from `observability` (FallbackRoute labels) across a full play session, plus hardware captures of those hosts.
- Suggested fix: Return 404 for "unmatched" by default (keep the label metric). Keep explicit, evidence-backed handlers for upload/motd if the client needs them.
- Confidence: confirmed (behavior); likely (that it masks unknowns).

### [LOW] [ARTIFACT] Server forces debug-level logging; HTTP request bodies are logged
- Location: v2/cmd/d1-v2-server/main.go:74 (`slog.HandlerOptions{Level: slog.LevelDebug}`); related: v2/internal/app/server.go:356 `LogBodies: true` (outside this chunk)
- Detail: The log level cannot be configured. Combined with `LogBodies` (hex body dump in insecure-local mode), every server instance runs with research-level logging.
- Suggested fix: Add a `-log-level` flag that defaults to info. Make body logging opt-in.
- Confidence: confirmed.

### [LOW] [INCOMPLETE] Non-retail SignOn root branch and its defaults are only reachable from tests
- Location: internal/signon/signon.go:66-87, 114-119, 150-158
- Detail: Production always sets `RetailRoot: true` (v2/internal/app/server.go:366), so lines 114-119 and the related defaults only run in tests:
  - root field 5 `opts.SiloID` (default 1);
  - the `normalizedFeatureFlags` default 0x10;
  - `ContentVersion` default "d1-local".
  
  The app also passes `SiloID: 1`, which is ignored under RetailRoot (line 97 uses `retailRootMetadata.SiloID`). Two different "default feature flags" exist: root 8 defaults to `8` in the retail branch (line 100) and to `0x10` in the other (line 155).
- Suggested fix: Remove the non-retail branch and the dead `SiloID` option, or document a caller that needs it. Choose one feature-flag default.
- Confidence: confirmed.

### [LOW] [WORKAROUND] SignOn "opt-out" request suppresses root flags without recorded evidence
- Location: internal/signon/signon.go:46-64
- Detail: An empty bytes field 11 in the request sets `SuppressRootFlags`. Neither the code nor notes/signon.md says why: which native consumer, or which capture.
- Settling evidence: a captured request/response pair with an empty field 11, or the native consumer of root field 8.
- Confidence: possible.

### [LOW] [ARTIFACT] Insecure/default identity placeholders in Demonware tickets
- Location: internal/demonware/auth.go:35-39 (defaults `AuthTask: 18, IVSeed: 1, TitleID: "5378"`); tickets.go:30-33 (`ExpiresAt: now+30000`, `Unknown79/80/84/88` magic ones); tickets.go:72 (`"d1-local"` username fallback)
- Detail: In insecure mode, `UserID` stays 0 (v2/internal/http/server.go:200-213 only sets it under RPCN). The 30000-second expiry and the unknown "1" fields have no provenance comment. "Existing local-server defaults" is not evidence.
- Suggested fix: Cite the capture or native evidence for each default, or name them as local policy constants.
- Confidence: confirmed.

### [LOW] [DUPLICATION] Demonware packet-type constants defined twice
- Location: internal/stunwire/wire.go:18-24 and internal/stunwire/peer_packets.go:9-19; twin: v2/internal/stun/server.go:26-45
- Detail: `demonwareNATDiscoveryResponse/Version`, `IPDiscoveryPacket/Version`, `SockAddrWireLen=6`, bdDTLS Init/InitAck/CookieEcho/CookieAck/Data, `peerIntroRequest=0x0d` and `natTraversalKeepAlive=0x0e` are each declared in both packages.
- Suggested fix: Export one typed `PacketKind` enum from stunwire and use it in v2/internal/stun.
- Confidence: confirmed.

### [LOW] [DUPLICATION] Bit-range copy loops re-implemented next to bitstream helpers
- Location: internal/bapwire/appearance.go:93-102 (`ExtractAppearance` loop); internal/worldwire/channel.go:205-211 (`channelBits`) and 321-332 (`writeChannelBits`); twins: internal/bitstream/schema.go:84-101 (`WriteRange`, `ReadBits`)
- Detail: These are the same MSB-first copy loops. `channelBits` could be `ReadBits` plus the sticky error. Tests re-implement MSB bit setting in about 20 places, for example v2/cmd/d1-sensor-inspect/inspect_test.go:35-44 (`scalarBits` = `bitstream.WriteUintAt`), plus many v2/internal/bap/*_test.go files (`mask := byte(1 << (7 - bit%8))`). v2/internal/bap/bitstream_compat.go adds a lowercase shim layer (`bitAt`, `setBit`, `writeMSBUintBits`, `readMSBUintBits`) over the same functions.
- Suggested fix: Use `bitstream.ReadBits`/`WriteRange`/`WriteUintAt` directly and drop the compat shims.
- Confidence: confirmed.

### [LOW] [DUPLICATION] Two parsers for the private `D1PKLOG1` key-log format with different validation
- Location: v2/cmd/d1-p2p-decode/main.go:34-44 (checks `r[8:12]==112` and MAC length `r[72:76]` in 1..32); twin: v2/internal/stun/peer_encrypted_audit_test.go:41-47 (checks only `r[72:76]==24`)
- Suggested fix: Add one `ParseKeyLog` in v2/internal/stun (next to `DecodeCapturedP2P`) and use it from both.
- Confidence: confirmed.

### [LOW] [DUPLICATION] Strike quest setup re-declares objective/public hashes the catalogs already own
- Location: v2/cmd/d1-strike-quest-setup/main.go:34-62; twins: v2/internal/investment/strike_quest_policy.go (e.g. :109 `38919 → 4273822326` = `0xfebd5a76`; :138 `38916 → 2123788216` = `0x7e966fb8`; :216 `39320 → 3017066024` = `0xb3d4c628`) and `investment.QuestByRawKind`
- Detail: `prepareQuest` already rejects any table entry that disagrees with `investment.QuestByRawKind` (lines 132-138), so the `Objective`/`PublicHash` columns only cross-check the catalog against itself. The tests then compare the table to the independent fixtures. The real per-kind policy is: allowed raw kinds, plus the Chalice questline slot 119 / stage 400.
- Suggested fix: Reduce the table to an allowlist of raw kinds plus the questline exception, and derive hashes from the catalog. Keep the fixture tests targeting the catalog.
- Confidence: confirmed.

### [LOW] [ARTIFACT] Hard-coded roster and prose in mission-dependency-inventory
- Location: v2/cmd/mission-dependency-inventory/main.go:249-264 (`ordinaryStrikeNodes`), 309 ("14 ordinary strikes, 35 campaign replays and the Guardian tutorial")
- Detail: The node → kind map duplicates v2/internal/bap/activity_definitions.go (e.g. `{335, blightedChaliceDefinition(335, 36)}`). The summary sentence hard-codes counts that are computed elsewhere in the same function and will go stale.
- Also: constraint-model matching differs between tools. mission-state-explore/main.go:88 matches `model.Activity == entry.Kind || model.Activity == entry.Definition.Activity`. mission-dependency-inventory/main.go:154 matches only `mission.Kind` (plus `"*"` templates).
- Suggested fix: Derive the counts from `report.PrimaryRoster` by scope. Source the roster from bap registry metadata. Share one model-matching function.
- Confidence: confirmed.

### [LOW] [ARTIFACT] d1-fixture-catalog hard-codes capture paths, frame numbers and output path
- Location: v2/cmd/d1-fixture-catalog/main.go:18-25
- Detail: `captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl` frame 152 and `captures/ps3/analysis/guardian-intro/reassembled-full-mission.jsonl` frame 403 are hard-coded. Both files exist and are tracked. This is a one-shot regeneration tool (documented in notes/capture-replacement-plan.md:600). It is acceptable, but should be marked "regenerate only".
- Confidence: confirmed.

### [LOW] [INCOMPLETE] Stale package-split rationale: only v2 consumes `internal/*`
- Location: internal/stunwire/wire.go:1-3 ("common to the legacy and v2 Destiny STUN listeners")
- Detail: `rg 'ad-astra/internal/'` finds no consumer outside `internal/` and `v2/`. No legacy listener remains. The shared-vs-v2 split no longer separates anything. CLAUDE.md also lists only four offline cmd helpers, but there are also `d1-strike-quest-setup`, `mission-dependency-inventory` and `mission-state-explore`.
- Suggested fix: Update the comment and CLAUDE.md. Consider whether the split is still worth keeping.
- Confidence: confirmed.

### [LOW] [BUG] Encoders panic on out-of-range values instead of returning errors (inconsistent policy)
- Location: internal/worldwire/probe.go:126-128, 140-145 (`bounded` panics); internal/worldwire/connection.go:133-135; internal/bitstream/schema.go:23-25, 85-87, 110-112
- Detail:
  - `PlayerSet.WriteTo` takes `uint64(p.Unknown00+1000)` for an int32. A value below -1000 wraps and panics.
  - `PlayerSetEntry.Unknown14` values other than -1 or 0..31 panic.
  - `ActivityProbeData.Unknown10+1` must fit in 16 bits.
  
  By contrast, `ChannelPacket.Marshal` and the bapwire encoders return errors. Today's production inputs are safe: values come from parsing, whose widths match, or from server constants (Build04 0xc953). But one malformed internal state would take down the goroutine.
- Suggested fix: Return errors from `WriteTo`/`Marshal`, matching `ChannelPacket.Marshal`.
- Confidence: likely (currently unreachable in production).

### [LOW] [BUG] IPv6/nil addresses silently encoded as 127.0.0.1
- Location: internal/stunwire/wire.go:264-274 (`AppendDemonwareSockAddr`); internal/signon/signon.go:160-169 (`signOnIPv4`)
- Detail: A NAT discovery response to an IPv6 peer reports the mapped address as loopback, with no error or log. The behavior is pinned by internal/stunwire/sockaddr_test.go:9-16.
- Suggested fix: Reject non-IPv4 at the listener, or return an error.
- Confidence: confirmed (behavior).

### [LOW] [BUG] Signature-verified manifest is rebuilt and RSA-verified on every HTTP request
- Location: internal/httpcommon/handlers.go:16-38 → internal/manifest/manifest.go:37-86, document.go:121-157
- Detail: Each `/m` request:
  - reparses the embedded JSON of 855 packages;
  - re-serializes it;
  - performs RSA-PSS verification.
  
  This costs CPU only; the output is correct.
- Suggested fix: Build once at startup (or on file mtime change) and cache the bytes.
- Confidence: confirmed (efficiency only).

### [LOW] [ARTIFACT] Related magic constants with undocumented relationship
- Location: internal/peerprofile/probe.go:24 (`UnknownActivity00: 0x90e7330801f4d000`) vs internal/signon/metadata.go:58 (`SiloID: 0x90e7330801f40000`); v2/internal/worldhost/identity.go:27 and directory.go:51 call `peerprofile.EmptyAdvertisement(0x811c9dc5, 0, 0)`
- Detail:
  - The advertisement word is the SiloID with bits 0xd000 ORed in. notes/signon.md says the native code ORs a platform/activity value into root 5. The code does not tie the two constants together.
  - `0x811c9dc5` is the FNV-1 32-bit offset basis, i.e. the hash of the empty string, used as an "activity hash" placeholder.
- Suggested fix: Derive `UnknownActivity00` from the SiloID constant plus a named mask. Name the empty-activity hash.
- Confidence: likely.

### [LOW] [INCOMPLETE] `ad-astra-auth` small robustness gaps
- Location: v2/cmd/ad-astra-auth/main.go:35,58 (required `-consumers` defaults to ""; `os.ReadFile("")` produces "open : no such file or directory"); :103-105 (`log.Print("account cleanup failed")` drops the error); :33 (deployment-specific default origin `https://ad-astra.ghost.enterprises`)
- Confidence: confirmed.

### [LOW] [INCOMPLETE] d1-sensor-inspect re-derives the envelope offset
- Location: v2/cmd/d1-sensor-inspect/inspect.go:165 (`bap.DecodeStorySense(payload[21:])`)
- Detail: It ignores `req.Body`, which `ParseSelectedAccountEnvelope` already slices at the same offset (v2/internal/bap/selected_account_envelope.go:33).
- Suggested fix: Use `req.Body`.
- Confidence: confirmed.

## Tests
- Low-value / implementation-coupled:
  - **internal/signon/signon_test.go:16-305** — keep the URL round trip, rewrite the rest. It asserts fields by positional index (`root[2]`, `success[5]`), so any reordering breaks it even though protobuf order is not semantic unless native code requires it (not documented). `10441370370567307264` re-asserts the SiloID constant against itself. The default-retail-key checks repeat across `TestSuccessResponseCanIncludeRetailContentConfig`, `...CanUseRetailKeysWithLocalSessionBlob` and `...CanUseRetailKeysWithoutRetailContentConfig`: merge them into one table test. Look fields up by number. `TestSuccessResponseCanOverrideRetailContentBaseURL` (:91) is valuable; it guards the old BE32-length bug.
  - **internal/bapwire/token_keys_test.go** — keep (cheap). It only checks slice aliasing.
  - **internal/bapwire/appearance_test.go** — keep. Round trip only through its own encoder; the helmet-isolation/padding checks are good. Add one independent (captured) 30-byte appearance vector to pin field order.
  - **internal/bapwire/schema_count_test.go:20-29** — keep. It mutates the package-global `schemaDefinitions` map. This is safe only while the package has no `t.Parallel` tests (true today) and no global-reading `init`. It is fragile; inject definitions instead.
  - **v2/cmd/d1-strike-quest-setup/chalice_test.go:22** — hashes the fixture file with SHA-256. This is a change detector on fixture bytes that fails even on whitespace edits. Drop it; the field checks that follow are sufficient.
  - **v2/cmd/ad-astra-auth/main_test.go:61-66** — keep. A 20 ms sleep asserts that shutdown has *not* returned, which is timing-based but low risk.
  - **v2/internal/stun/server_test.go:117-127** (twin of internal/stunwire/peer_packets_test.go:35-47; outside chunk) — its "known Demonware packets" are 48 and 29 bytes, so they are rejected by the 78-byte length check, not by the kind exclusion. The stunwire test is the effective one.
- Valuable:
  - **wire** — golden protobuf encoding and malformed-varint rejection.
  - **manifest** — signature tamper, ordering and truncation; locale/patch-chain synthesis.
  - **stunwire** — bdDTLS framing with an independent CBC/MAC construction; P-224 trailing-zero DER.
  - **peerprofile** — channel window holes/out-of-order, ACK retirement bounds, and native signed-product overflow.
  - **worldwire** — `control_test.go` has native refusal fixtures with truncation/padding sweeps.
  - **d1-strike-quest-setup** — idempotence and refusal-without-writes tests against tracked testdata bindings.
  - **d1-sensor-inspect** — ordering, partial-line and failure staging.
- Missing behavior coverage:
  - **internal/demonware** has no tests: `ClientTicket` 0x91-byte layout with LE magic, `ParseAuthRequest` string/number/extra_data variants.
  - **internal/httpcommon** has no tests (route predicates, `ReadBody` truncation).
  - **internal/worldwire** has no in-package tests for `ParseChannelPacket`/`Marshal` (ACK encodings 0/1/2/6/7, reliable delta codes, padding), `ParseProbeReplySuffix` or the `JoinRequest` parse. Coverage exists only indirectly via v2/internal/stun.
  - **The Murmur3 HMAC (`PacketMAC`)** has no independent public test vector. Its only capture-based check (v2/internal/stun/peer_encrypted_audit_test.go:23-26) skips unless `D1_TRANSPORT_CORPUS` is set, so CI validates it only for self-consistency. Add a fixed vector computed with an independent implementation (e.g. Python `mmh3` plus the documented byte orders).
  - **The hand-written schema encoders** (see MED duplication finding) have no check against schema.json.

## Files reviewed
- internal/bapwire/activity_state.go — 1 finding (test-only Mode16 / "Relay" alias)
- internal/bapwire/activity_state_test.go — clean (good negative tests)
- internal/bapwire/appearance.go — 2 findings (test-only `WriteAppearance`, duplicate bit-copy loop)
- internal/bapwire/appearance_test.go — note (self round trip only)
- internal/bapwire/challenge.go — 1 finding (entirely unused; stale note)
- internal/bapwire/crypto.go — 1 finding (unused `SealPKCS7CBCRecord`); bounds OK
- internal/bapwire/director.go — clean
- internal/bapwire/generated.go — clean
- internal/bapwire/generated_profile.go — clean (capacity checks match bit widths)
- internal/bapwire/generated_profile_test.go — clean
- internal/bapwire/local_session.go — clean
- internal/bapwire/resource.go — 1 finding (test-only `Clone`/`IsZeroLengthUpdate`); bounds OK
- internal/bapwire/resource_lifecycle.go — 1 finding (parallel hand-written schema encoders)
- internal/bapwire/schema.go — twin of above; clean otherwise
- internal/bapwire/schema_count_test.go — note (mutates global map)
- internal/bapwire/sense.go — clean
- internal/bapwire/token_keys.go — clean
- internal/bapwire/token_keys_test.go — low value, keep
- internal/bitstream/bits.go — clean (no bounds checks by design; callers check)
- internal/bitstream/schema.go — clean (WriteUint silently masks to width; callers validate)
- internal/bitstream/schema_test.go — clean
- internal/demonware/auth.go — 1 finding (placeholder defaults); no tests
- internal/demonware/tickets.go — 1 finding (magic defaults, UserID 0); layout size verified 0x91/0x80
- internal/httpcommon/handlers.go — 2 findings (catch-all 200 fallback; per-request manifest rebuild); no tests
- internal/manifest/document.go — 1 finding (rebuilt per request); codec correct
- internal/manifest/manifest.go — clean
- internal/manifest/manifest_test.go — valuable
- internal/peerprofile/channel_policy.go — clean
- internal/peerprofile/channel_policy_test.go — valuable
- internal/peerprofile/channel_window.go — clean (bounded span invariants hold)
- internal/peerprofile/channel_window_test.go — valuable
- internal/peerprofile/connection.go — clean
- internal/peerprofile/probe.go — 1 finding (undocumented relation to SiloID)
- internal/peerprofile/probe_test.go — valuable
- internal/signon/content_config.go — 2 findings (retail peer IPs; fixed manifest GUID)
- internal/signon/metadata.go — part of retail-constant finding
- internal/signon/options.go — clean
- internal/signon/options_test.go — clean
- internal/signon/signon.go — 3 findings (dead non-retail branch, opt-out workaround, IPv4 fallback)
- internal/signon/signon_test.go — positional/duplicate assertions
- internal/stunwire/bddtls.go — clean (padding/length checks consistent with encoder)
- internal/stunwire/bddtls_test.go — valuable
- internal/stunwire/binding.go — clean
- internal/stunwire/data.go — clean
- internal/stunwire/handshake.go — 1 finding (unused `PeerIntroduction`); struct sizes verified 18/52/116/199
- internal/stunwire/key_validation_test.go — valuable
- internal/stunwire/peer_packets.go — 2 findings (unused log helper; duplicated constants)
- internal/stunwire/peer_packets_test.go — clean
- internal/stunwire/sockaddr_test.go — pins loopback fallback
- internal/stunwire/wire.go — 2 findings (stale "legacy" comment; loopback fallback); Murmur3 tail handling correct
- internal/wire/raw.go — 1 finding (test-support helper in production package)
- internal/wire/raw_test.go — clean
- internal/wire/wire.go — clean (accepts field number 0, minor)
- internal/wire/wire_test.go — valuable
- internal/worldwire/channel.go — 1 finding (duplicate bit-copy); encode/parse symmetric
- internal/worldwire/connection.go — 1 finding (panics)
- internal/worldwire/control.go — clean
- internal/worldwire/control_test.go — valuable
- internal/worldwire/peer_record.go — clean
- internal/worldwire/probe.go — 1 finding (panics)
- v2/cmd/ad-astra-auth/main.go — 1 finding (minor robustness)
- v2/cmd/ad-astra-auth/main_test.go — OK (minor timing)
- v2/cmd/d1-db-copy/main.go — clean
- v2/cmd/d1-fixture-catalog/main.go — 1 finding (hard-coded capture frames; one-shot generator)
- v2/cmd/d1-p2p-decode/main.go — 1 finding (duplicate key-log parser); offline research tool, keep
- v2/cmd/d1-sensor-inspect/inspect.go — 1 finding (magic offset)
- v2/cmd/d1-sensor-inspect/inspect_test.go — valuable (duplicate bit helper)
- v2/cmd/d1-sensor-inspect/main.go — clean
- v2/cmd/d1-strike-quest-setup/chalice_test.go — fixture SHA-256 change detector
- v2/cmd/d1-strike-quest-setup/main.go — 1 finding (duplicated hash table); test-preconditioning tool, documented in tools/README.md
- v2/cmd/d1-strike-quest-setup/main_test.go — valuable
- v2/cmd/d1-v2-server/main.go — 1 finding (forced debug logging)
- v2/cmd/mission-dependency-inventory/main.go — 1 finding (hard-coded roster/prose; inconsistent model matching)
- v2/cmd/mission-state-explore/main.go — part of matching inconsistency; clean otherwise

No `v2/cmd` helper is a pure one-off probe that should be deleted outright:
- `d1-fixture-catalog` and `d1-p2p-decode` are regeneration/research tools.
- `d1-strike-quest-setup` is a documented test-preconditioning tool.
- `mission-*` are documented in notes/offline-mission-*.md.

---
<!-- files: v2/internal/accountservice/bungie.go .. v2/internal/destinyapi/server_test.go -->
# Chunk 28 findings

## Summary
The account service (OAuth2 + PKCE, CSRF, hashed and encrypted tokens, RPCN challenge binding, exact redirect matching) is careful, and its tests are mostly strong behavioural tests. The weak spots are in the game-side API surfaces:
- The unauthenticated public `Account/{id}/Items/` endpoint leaks every vault item. The authenticated `MyAccount/Vault/` endpoint and the per-item route both treat the vault as private.
- `debugapi.Server.ServeHTTP` (the unauthenticated `/debug/*` surface) is no longer mounted (app returns 404). About 60% of debugapi code and nearly all debugapi tests exercise this dead path rather than the production `/Sandbox/` path. If it were ever mounted again, it would expose `service_token_hex` and arbitrary item grants without authentication.
- Users cannot switch their Bungie link and cannot unlink anything.
- Sandbox debug endpoints still persist capture-derived markers ("A Titan Rises", `initial_975b_to_98b4`, sequence 0x107, "June 16 captures") into character progression and API responses.

## Findings

### [BUG-MED] [BUG] Public `Account/{id}/Items/` returns vault contents without authentication
- Location: v2/internal/destinyapi/server.go:198-224 (Items). Compare with server.go:253 (per-item route rejects `Container == "vault"`) and server.go:278-290 (MyAccount/Vault requires `authenticate` + `chooseAccount`).
- Detail: The `Items` route calls `scoped.ListItems`, which returns every item owned by the account (db/store.go:590-597 filters only by owner), including `container == "vault"`. `itemView` labels them `location: ItemLocationVault`. Anyone who knows or enumerates a membership ID (`SearchDestinyPlayer` lists them by display name) can read the full vault. The code treats the vault as private everywhere else. The OpenAPI document in accountservice/apidocs/openapi.json lists `Items/` as unauthenticated and `MyAccount/Vault/` as authenticated, so the leak contradicts the documented contract.
- Evidence: `if len(parts) == 4 && parts[3] == "Items" { items, e := scoped.ListItems(...) ... out = append(out, itemView(...)) }`, with no authentication and no container filter.
- Suggested fix: Filter `Container != "vault"` for anonymous callers, or require `authenticate` + `owned` to include vault items. Add a test asserting that a vault item is not visible anonymously.
- Confidence: confirmed

### [BUG-MED] [BUG] A user can never link a different Bungie account (no unlink, and the upsert misses the per-user unique index)
- Location: v2/internal/accountservice/store.go:75 (`aa_one_bungie_per_user` unique index on `user_id WHERE provider='bungie'`), store.go:204-216 (`link` upsert `ON CONFLICT(provider,issuer,external_id)`), bungie.go:71.
- Detail: Linking a second Bungie membership ID for the same user inserts a new PK row. That insert violates the partial unique index rather than the `ON CONFLICT` target, so it fails with "Bungie account is already linked or could not be saved". No route exists to unlink a Bungie or RPCN link, or to delete an account. A user who linked the wrong Bungie account is stuck permanently.
- Evidence: The mux at server.go:192-218 has no unlink or delete route. The schema enforces one Bungie link per user.
- Suggested fix: Add `POST /links/bungie/remove` and `/links/rpcn/remove` with CSRF protection. Alternatively, make Bungie linking `DELETE ... WHERE user_id=? AND provider='bungie'` and then insert, inside `atomic`.
- Confidence: confirmed

### [HIGH] [INCOMPLETE] The debugapi `/debug/*` HTTP surface is dead in production, yet most code and tests target it
- Location: v2/internal/debugapi/server.go:213-220 (`ServeHTTP`), server.go:235-240, 265-266 (health, sessions, accounts, rahool_decrypt are not in `IsSandboxOperation`), server.go:2285-2485 (Rahool decrypt), server.go:2583-2621 (the `AccountAccess == nil` branches calling `Store.EquipItem`/`Store.MoveItem`). app/server.go:175 mounts `/debug/` as `http.NotFound`.
- Detail: `rg debugapi` shows the only production consumer is destinyapi/sandbox.go:52, which always sets `AccountAccess` and calls `ServeOperation`. So `ServeHTTP`, `handleSessions`, `handleAccounts`, `handleRahoolDecrypt`/`prepareRahoolDecrypt`/`rahoolDecodedRawKind`, the health operation, and the non-sandbox equip/move/decode paths are reachable only from tests. The dead surface is also a liability. It has no authentication, and `/debug/accounts` would serialise `db.Account` including `service_token_hex` (db/store.go:32). It also allows arbitrary `grant_item` events across accounts and raw event injection (`applyEvent` forwards any `type` to the dispatcher). Any future mount of `debugapi.Server` as an `http.Handler` would expose all of this.
- Suggested fix: Delete `ServeHTTP` and the operations that are not sandbox operations (or move them behind an explicit, authenticated local-only listener with a flag). Make `AccountAccess` mandatory and drop the `AccountAccess == nil` branches. Convert the tests to drive `destinyapi /Sandbox/*` (see Tests).
- Confidence: confirmed

### [MED] [ARTIFACT] Sandbox `quest_progression` persists capture-specific debug markers into character progression
- Location: v2/internal/debugapi/server.go:2204-2250 (defaults `marker = "initial_975b_to_98b4"`, `quest = "A Titan Rises"`, `sequence = 0x107`; the only accepted marker is `initial_975b_to_98b4`), server.go:2233-2236 (writes `quest_progression_debug` into `ProgressionJSON`), server.go:2121-2135.
- Detail: The operation's stated purpose is "refresh persisted quest state; this operation does not grant or complete quests" (server.go:2269). Despite that, it writes a `quest_progression_debug` object named after a specific capture transition (0x975b to 0x98b4) into the production character record. It also builds the full payload at a fake capture sequence 0x107 only to report a SHA, and rejects every other marker. It is in `IsSandboxOperation` (requests.go:37), so authenticated users can reach it in production sandbox mode. `last_destination` similarly writes `last_destination_debug_set: true` (server.go:2052), and Rahool writes `rahool_decryption_debug` with `generated_token: "0x0385"` (server.go:2452-2461).
- Root-cause question: Is a "resend current persisted quest resources" operation needed at all, given that `quest_progress_sync` and `api_inventory_sync` exist? If it is, it should not need a marker, a quest name, or a persisted debug blob.
- Suggested fix: Replace it with a parameterless "resync" sandbox operation that dispatches `quest_progression_bundle` and does not persist anything. Drop the marker, quest and 0x107 defaults.
- Confidence: confirmed

### [MED] [ARTIFACT] Capture- and notes-specific text and magic values in debug API responses
- Location: debugapi/server.go:1221 and 2225 (`sequence := uint32(0x107)`, reported as the dry-run sequence), server.go:1886-1891 (`"...observed in the active 0x80a5f241 table from the June 16 captures..."`), server.go:2088-2090 (`lastDestinationEvidence` returns repo `notes/*.md` paths in an API response), server.go:957 and 1007 (`"child_tokens", "0xeb4b8439,0x0eb6ac38"` hard-coded in logs; nothing computes them), server.go:907 (`bap.ItemReceivedSterling954B` = "sterling_0x0192_954b" default marker named after one capture item), server.go:2484 (default decoded kind 0x8149).
- Detail: These are values copied from specific capture runs and presented as API facts. The 0x107 sequence appears in every dry-run response as if it were the real next sequence.
- Suggested fix: Remove the evidence/notes strings and the hard-coded child tokens. Report `sequence` as `null`/"live" in dry runs unless the caller supplied one.
- Confidence: confirmed

### [MED] [TEST] debugapi tests exercise the unmounted `/debug/` path instead of the production `/Sandbox/` path
- Location: v2/internal/debugapi/server_test.go (all 20 tests), account_identity_test.go:16, delivery_integrity_test.go:15 and 48, quest_progress_test.go:22, quest_successor_test.go:15. All build `&Server{Store: store}` with `AccountAccess == nil` and call `server.ServeHTTP(... "/debug/...")`.
- Detail: Production behaviour differs on this path: errors map to `AccountAccess.WriteError`, equip/move use `APIMutate` instead of `EquipItem`/`MoveItem`, `session_id` is forbidden, events are restricted to three types, and payloads are re-marshalled. The tests therefore validate code that cannot run in production, and the two Rahool tests (server_test.go:942 and 992) cover a feature with no production route. Only destinyapi/sandbox_requests_test.go, bounties_test.go and quest_vendors_test.go cover the real path.
- Suggested fix: Port the meaningful assertions (dry-run does not persist, committed-then-dispatch-failed status, successor chain boundary) to destinyapi `/Sandbox/*` tests and delete the rest along with the dead code.
- Confidence: confirmed

### [MED] [BUG] Per-username login throttle allows an unauthenticated lockout of any account
- Location: v2/internal/accountservice/server.go:287-293, store.go:219-225.
- Detail: `allow("user:"+name)` runs before validation and before the password check, with a limit of 20 attempts per 5 minutes and no success reset. Anyone can keep a victim's username permanently over the limit (21 requests every 5 minutes from any IPs), and the victim then receives 429 even with the correct password. The limit also counts every distinct attacker-chosen username as a new `aa_attempts` row until `Cleanup` runs.
- Suggested fix: Key the per-user throttle on (user, IP prefix), or apply it only to failed attempts and allow a successful login past a soft limit. Throttle per IP for registration only.
- Confidence: confirmed (design tradeoff; severity depends on deployment)

### [MED] [DUPLICATION] Quest debug `add` and `next_step` build the same item, selected-reference and bundle structures twice
- Location: v2/internal/debugapi/server.go:1234-1296 vs 1297-1386.
- Detail: Both branches build a `GrantItemInput` via `questDebugGrantItemInput`, a `SelectedItemReferenceInput` with identical fields, and a `QuestUpdateBundleInput` with identical fields, plus the same delete-then-grant `StateMutations`. Only slot selection, the `Source` string and runtime-key selection differ.
- Suggested fix: Extract a `buildQuestReplacement(existing, rawKind, publicHash, def, slot, runtimeKey, source)` helper.
- Confidence: confirmed

### [LOW] [DUPLICATION] Identical helper functions and parallel structs in debugapi
- Location: debugapi/server.go:1199-1204 `debugItemReceivedResponseSequenceValue` is byte-for-byte identical to server.go:2252-2257 `debugQuestResponseSequenceValue`. server.go:79-89 `unlockFlagDefinitionView` duplicates the first nine fields of server.go:91-104 `characterUnlockFlagView` (the latter should embed the former). server.go:2031-2041 and 2204-2214 re-implement the "empty character_id selects SelectedAccount, else Character()" logic from `debugCharacterAccount` (1418-1428) but skip its parent-key and owner validation.
- Suggested fix: Keep one sequence-value helper, embed the view struct, and call `debugCharacterAccount` from `prepareLastDestination`/`prepareQuestProgression`.
- Confidence: confirmed

### [LOW] [INCOMPLETE] Stub predicates and unreachable status in last_destination
- Location: debugapi/server.go:2094-2095 (`lastDestinationLiveVerified`/`lastDestinationUnlockVerified` always `return false`, parameters ignored), server.go:2105 (`lastDestinationReason(destination)` ignores its argument), server.go:2017-2019 (the `"persisted_projected_live_verified"` status is unreachable because `projection["live_verified"]` is always false).
- Detail: The responses claim checks that are never performed. `normalizeDestinationName` (2070-2086) passes any unknown string through unchanged, so arbitrary text gets persisted as `last_destination`.
- Suggested fix: Drop the stub fields and status, and validate the destination against the known set.
- Confidence: confirmed

### [LOW] [INCOMPLETE] Dead code: `markResourcePacketPlanLiveAllocated` deletes keys that are never set; unreachable tail_selector branch
- Location: debugapi/server.go:1193-1197 (unused `_ uint32` parameter; deletes `payload_sha256`/`payload_len`, which `inventoryMutationPacketPlan` (1138-1146) never sets), server.go:1668-1670 (`if req.TailSelector.Set` is unreachable because 1207 already rejects `TailSelector.Set`).
- Suggested fix: Remove both.
- Confidence: confirmed

### [LOW] [BUG] `parseFlexibleUint` silently picks decimal or hex based on whether the input contains a-f
- Location: debugapi/server.go:1950-1963 (used for `public_hash`, `runtime_id`, `source_slot`, `sequence` and all `debug*Param` strings).
- Detail: `"10000000"` parses as decimal 10,000,000, but `"1000000a"` parses as hex. A caller who copies a hex hash without a `0x` prefix gets the wrong value whenever all its digits are 0-9, with no error.
- Suggested fix: Require a `0x` prefix for hex, or reject unprefixed strings that are ambiguous.
- Confidence: confirmed

### [LOW] [BUG] Sandbox `move_item` uses the selected character, not the item's character
- Location: debugapi/server.go:2606-2618.
- Detail: In sandbox mode it calls `APIMutate{TransferItem, CharacterID: SelectedAccount().character}` regardless of which character holds the item. Moving an item on a non-selected character to the vault, or pulling from the vault to a specific character, either fails or targets the wrong character. The request type `moveItemRequest` has no `character_id`.
- Suggested fix: Add `character_id` to `moveItemRequest`, or derive it from `item.CharacterID` for to-vault moves.
- Confidence: likely

### [LOW] [BUG] `Run` leaks the already-started HTTP listener when HTTPS setup fails
- Location: v2/internal/app/server.go:207-224.
- Detail: The HTTP server goroutine starts at line 211. If `loadOrGenerateCertificate` then fails, `Run` returns at 223 without shutting it down. `cancelRun` does not stop an `http.Server`. This is harmless for the CLI (the process exits) but leaks a bound port in tests or other embedders. Separately, `errs` has a buffer of 16 (line 185). With more than 16 listener failures, the extra senders block forever and `wg.Wait()` at 324 deadlocks.
- Suggested fix: Load the certificate before starting any listener. Use a non-blocking send or a channel sized to the number of listeners.
- Confidence: confirmed (leak); possible (deadlock needs more than 16 failing listeners)

### [LOW] [ARTIFACT] Legacy TLS 1.0 / 3DES / RSA-kex suite also fronts the public Destiny and OAuth-callback API
- Location: v2/internal/app/server.go:433-444 and 170-177 (the same `handler` serves `/D1/Platform/*`, `/AdAstra/*` and `/Sandbox/*` on the legacy-TLS listener).
- Detail: The PS3 client needs these suites. Bearer tokens and the `/AdAstra/Callback/` token page then share a listener that permits TLS 1.0 with 3DES. Go still negotiates TLS 1.3 with modern clients, so the realistic risk is limited to legacy clients and downgrade.
- Suggested fix: Serve the public API on a separate listener with default TLS settings, and keep legacy TLS for the game hostnames only.
- Confidence: confirmed

### [LOW] [BYTESTREAM] Magic numbers where named constants exist
- Location: destinyapi/projection.go:276 `hash = 215593132` (investment/character.go:149 defines `BucketLostItems`). accountservice/ui.go:51 `m.Type != 1 && m.Type != 2` (bungie.go:155 uses `investment.MembershipXbox/PlayStation` for the same check). debugapi/server.go:1479 and 1659-1664 (quest selected-slot range 278..284, repeated) and server.go:915 (`320` slot bound).
- Suggested fix: Use the existing constants, and define `questSelectedSlotFirst/Last`.
- Confidence: confirmed

### [LOW] [DUPLICATION] Bungie character listing and default client ID duplicated
- Location: accountservice/ui.go:50-72 vs bungie.go:149-186 (both enumerate memberships and fetch `/D1/Platform/Destiny/%d/Account/%s/`). ui.go:59 omits the `url.PathEscape` that bungie.go:162 applies. The default client ID `"54896"` appears at accountservice/server.go:125 and v2/cmd/ad-astra-auth/main.go:38.
- Detail: `home` also makes 1+N Bungie API calls on every `/account` page render, which is slow and burns the API key's rate limit.
- Suggested fix: Share a `listCharacters(ctx, token)` helper, escape consistently, and cache per session. Keep a single default constant.
- Confidence: confirmed

### [LOW] [BUG] Unauthenticated `/AdAstra/Authorize/` creates a DB row per request
- Location: destinyapi/oauth.go:27-35, db/api_oauth.go:11-17.
- Detail: Each anonymous GET inserts an `api_authorizations` row that lives for 10 minutes. Expired rows are purged only on the next insert. There is no rate limit, so unbounded table growth is possible within the window. This flow also duplicates the account service's `/tokens` "show me a 15-minute token" feature (accountservice/server.go:610-626), and it has no tests.
- Suggested fix: Rate-limit by IP, or drop this flow in favour of the account-service UI token.
- Confidence: confirmed

### [LOW] [INCOMPLETE] Exposed sandbox operations are undocumented in OpenAPI; `browserSessionRoute` duplicates the mux list
- Location: debugapi/requests.go:37 vs accountservice/apidocs/openapi.json. `item_received`, `quest_progression`, `last_destination`, `character_unlock_flags`, `unlock_flags` and `quests/vendor_actions` are reachable but not documented. accountservice/server.go:256-262 must be kept in sync by hand with the mux at 192-218; a new browser route that is missing from the list silently loses CSRF and session handling.
- Suggested fix: Document the operations or remove them. Register browser routes on a sub-mux wrapped by `browser` so membership is structural.
- Confidence: confirmed

### [LOW] [BUG] Minor ignored errors and fragile typing
- Location: accountservice/ui.go:24 (username `Scan` error ignored, so the page renders an empty username). destinyapi/projection.go:319 (`json.Unmarshal` error ignored). destinyapi/projection.go:352-357 (`characterLevelProgression` depends on `ProgressionView` producing `float64` hashes and `int32` progress; when the slot is missing it stays `float64`, and `percentToNextLevel` silently becomes 0). destinyapi/server.go:36-41 (`id()` returns `"0"` on parse failure, presented as a real ID). destinyapi/server.go:109-120 and 341 (`character()` scans every character in the database per mutation, O(N)).
- Confidence: confirmed (low impact)

## Tests
- Low-value or implementation-coupled tests
  - debugapi/server_test.go (whole file), account_identity_test.go, delivery_integrity_test.go, quest_progress_test.go, quest_successor_test.go: drive the unmounted `/debug/` path (see the MED finding). Rewrite against `/Sandbox/`, or delete together with the dead code.
  - debugapi/server_test.go:298-300 and 401-402: `plan["payload_sha256"] != nil` is vacuous because `inventoryMutationPacketPlan` never sets that key. Delete.
  - debugapi/server_test.go:295, 648-653, 788-796, 969-975: assert free-text and diagnostic keys (`uses_runtime_capture_file`, `embedded_fixture`, `live_orbit_background_proven`, `projection.source` string equality, `sequence == 0x107`). These are change detectors for report prose. Keep only the persistence and no-persistence assertions.
  - debugapi/server_test.go:942-1062: two Rahool decrypt tests for a feature with no production route. Delete.
  - debugapi/server_test.go:56-74: asserts the exact slots 469/470/935 for `q=regicide`, which couples to annotation text in the catalogue. Acceptable but brittle.
  - accountservice/rpcn_test.go:107-115: the "tampered ticket" check runs on bob's session, whose challenge already mismatches. It would return 401 even without signature verification, so it does not test tamper detection. Rewrite it to tamper a ticket bound to the requesting session's CSRF.
  - accountservice/rpcn_test.go:23-73: re-implements the NP ticket builder from rpcnauth/ticket_test.go:55 (`testTicket`). Export a shared test helper (for example `rpcnauth/rpcnauthtest`).
  - accountservice/server_test.go:176: `tokenRequest` (which calls `t.Fatal`) runs inside `wg.Go` goroutines. FailNow from a non-test goroutine is invalid. Use `t.Error`/return values.
  - destinyapi/equip_eligibility_test.go:48-100 (`TestExoticProjectionAndAtomicLoadoutSwap`): mostly tests `db.APIMutate` batch semantics. It belongs in package db; keep only the `itemView` agreement assertion here.
- Valuable tests (keep)
  - accountservice: OAuth PKCE/refresh/cross-client isolation/revocation (server_test.go:106), concurrent code redemption (167), CSRF and exact redirect (259), Bungie state binding and replay (294), stateless routes create no session (45), RPCN challenge binding (rpcn_test.go:74, aside from the tamper step), legacy migration adoption (migrations_test.go), end-to-end import across the account/game boundary (import_test.go:23), inventory proxy with CSRF, refresh rotation and no arbitrary proxy target (inventory_test.go:20), metrics not leaking credentials (metrics_test.go).
  - destinyapi: sandbox typed-identity boundary before side effects (sandbox_requests_test.go:12), canonical typed payload persistence (53), sandbox flag/auth/case-fold ownership (server_test.go:108), memberships/import status never provisioning (memberships_test.go), vendor inspection agreeing with mutation (quest_vendors_test.go), current-state-over-snapshot projection (item_state_test.go).
  - changelog: commit range and export, BMP/byte bounds, worktree config handling. These are good behavioural tests; they need `git` and `python3` on PATH.
  - app: fail-closed authentication configuration.
- Missing behaviour coverage
  - Anonymous `Account/{id}/Items/` must not include vault items (it currently does).
  - destinyapi `/AdAstra/Authorize/` and `/AdAstra/Callback/` (state/cookie binding, replay, error path): no tests.
  - accountservice `/tokens`, `/tokens/revoke`, login throttling (429), and Bungie re-link and unlink.
  - Sandbox `item_received`, `quests` and `move_item` through `/Sandbox/` with `AccountAccess` set (only the rejection paths are covered).

## Files reviewed
- v2/internal/accountservice/bungie.go — 1 finding (duplicated listing); otherwise sound
- v2/internal/accountservice/docs.go — clean
- v2/internal/accountservice/import_test.go — valuable
- v2/internal/accountservice/inventory.go — clean
- v2/internal/accountservice/inventory_browser_test.go — opt-in CI browser fixture; fine
- v2/internal/accountservice/inventory_test.go — valuable
- v2/internal/accountservice/metrics_test.go — valuable
- v2/internal/accountservice/migrations_test.go — valuable
- v2/internal/accountservice/rpcn_test.go — 2 test findings (vacuous tamper check, duplicated builder)
- v2/internal/accountservice/server.go — 2 findings (login lockout, route-list duplication)
- v2/internal/accountservice/server_test.go — valuable; 1 goroutine t.Fatal issue
- v2/internal/accountservice/store.go — 1 finding (Bungie relink blocked by unique index)
- v2/internal/accountservice/ui.go — 2 low findings (magic membership types, N+1 provider calls, ignored error)
- v2/internal/accountservice/ui_test.go — good
- v2/internal/app/config.go — clean
- v2/internal/app/config_test.go — fine
- v2/internal/app/server.go — 2 low findings (listener leak / errs buffer, legacy TLS shared with API)
- v2/internal/app/server_test.go — fine
- v2/internal/changelog/history.go — clean
- v2/internal/changelog/history_test.go — valuable
- v2/internal/changelog/repository.go — clean
- v2/internal/changelog/repository_test.go — valuable
- v2/internal/debugapi/account_identity_test.go — tests the dead /debug/ path
- v2/internal/debugapi/bounties.go — clean (sandbox-reachable)
- v2/internal/debugapi/delivery_integrity_test.go — tests the dead /debug/ path
- v2/internal/debugapi/quest_progress.go — clean
- v2/internal/debugapi/quest_progress_test.go — tests the dead /debug/ path
- v2/internal/debugapi/quest_successor_test.go — tests the dead /debug/ path (behaviour worth porting)
- v2/internal/debugapi/quest_vendors.go — clean
- v2/internal/debugapi/requests.go — sound sandbox validation; 1 low (undocumented ops)
- v2/internal/debugapi/server.go — many findings (dead surface, artifacts, duplication, stubs, parse ambiguity, move_item character)
- v2/internal/debugapi/server_test.go — low-value / dead-path tests
- v2/internal/destinyapi/bounties_test.go — valuable
- v2/internal/destinyapi/definitions.go — clean
- v2/internal/destinyapi/equip_eligibility_test.go — partly misplaced db test
- v2/internal/destinyapi/import_status.go — clean
- v2/internal/destinyapi/item_state.go — clean
- v2/internal/destinyapi/item_state_test.go — good
- v2/internal/destinyapi/memberships.go — clean
- v2/internal/destinyapi/memberships_test.go — valuable
- v2/internal/destinyapi/oauth.go — 1 low (unbounded anonymous state rows, duplicate token flow, untested)
- v2/internal/destinyapi/projection.go — 2 low (magic lost-items hash, fragile progression typing)
- v2/internal/destinyapi/quest_vendors_test.go — valuable
- v2/internal/destinyapi/sandbox.go — clean
- v2/internal/destinyapi/sandbox_requests_test.go — valuable
- v2/internal/destinyapi/server.go — 1 BUG-MED (vault leak via Items), low items (`id()` "0", O(N) character scan)
- v2/internal/destinyapi/server_test.go — valuable

---
<!-- files: v2/internal/http/auth_test.go .. v2/internal/worldhost/identity_test.go -->
# Chunk 29 findings

## Summary
The networking packages (stun, worldhost) have careful locking and admission bounds, and their retail-capture causal tests are strong. The main problems are in the STUN/bdDTLS server:
- A complete initiator handshake state machine ships in production, but its only driver lives in a `_test.go` file. Four tests exercise that test-only code.
- A second world identity (`localWorldHost`) generates credentials that the world listener never accepts.
- The stateful pre-cookie session table can be exhausted by one host that rotates its source ports.
- There is no anti-replay on bdDTLS data.

Auth code (rpcnauth, http) is sound but has cross-context ticket reuse and always-on body logging in insecure mode. Mission helper packages are offline-only tools with minor issues. `missionexplore` puts the full action history in its state key, which turns the "state graph" into a path tree. `go vet` is clean, and the stun/worldhost/rpcnauth/missioninventory tests pass locally.

## Findings

### [BUG-MED] [BUG] bdDTLS admission table can be exhausted by one unspoofed host rotating source ports (DoS)
- Location: v2/internal/stun/session_limits.go:10-33, v2/internal/stun/server.go:502-606, v2/internal/stun/handshake_state.go:16-19
- Detail: Init is unauthenticated. A session (including P-224 keygen) is allocated per `remote.String()+"/"+securityID` before any cookie round trip. Limits: 1024 sessions globally, 32 per exact `ip:port`, and 64 handshakes/s **globally**. Pending sessions live 30s (`pendingBDDTLSLifetime`). The per-remote cap is keyed on the full `ip:port` string, so one host using new source ports gets a new session for each port. At 64/s it fills the 1024-entry table in about 16s, and churn (64/s × 30s = 1920 > 1024) keeps it full. While full, `admitBDDTLSHandshakeLocked` returns false for every legitimate client. Rejected Inits are also silent: `demonwareBDDTLSInitAckResponse` returns `(nil,false)`, the packet falls through to `handleDemonwareNATPacket`, and that returns nil with no metric or log. The comment at handshake_state.go:16-19 explicitly chose a stateful random cookie instead of the native stateless signed cookie, and that choice is what enables this.
- Evidence: The attacker needs only a live security ID, which is advertised via BAP to connected clients and peers. Spoofing is not needed.
- Suggested fix: Issue a stateless HMAC cookie (server secret over remote addr, tags, security ID and timestamp) and allocate the session plus EC key only on a valid CookieEcho. Alternatively, cap per source IP rather than per `ip:port`, and keep the handshake rate per IP. Add a metric for rejected admissions.
- Confidence: likely

### [BUG-MED] [BUG] No replay protection on authenticated bdDTLS data
- Location: v2/internal/stun/server.go:676-727, 744-749 (DecodeBDDTLSData at internal/stunwire/bddtls.go:17-40)
- Detail: Incoming packets are MAC-checked, but the receive sequence (`packet[4:8]`) is never tracked. Any previously captured data packet decrypts again and is fed to `receivePeerData`. An on-path observer can replay an earlier `ConnectClosed` addressed to the current generation (peer_attempt.go:101-108) to tear down the attempt, or replay a `ConnectRequest` after close to force a reopen (peer_pump.go:108-131).
- Evidence: There is no `recvSeq`/window field in `demonwareBDDTLSSession`. `decryptData` is stateless.
- Suggested fix: Keep a highest-seen sequence plus a small bitmap window per session (reset on rekey). Check whether native has one at the 00b5xxxx receive path before choosing strictness.
- Confidence: likely (an on-path attacker is required)

### [BUG-MED] [BUG] RPCN tickets are interchangeable across account linking and game sign-on, and the cookie is ignored
- Location: v2/internal/rpcnauth/ticket.go:109-168; callers v2/internal/http/server.go:142,202 and v2/internal/accountservice/server.go:372; default service ID v2/cmd/ad-astra-auth/main.go:37
- Detail: Both the web link flow and game SignOn/bdAuth verify with the same service ID (`UP0002-BLUS31181_00` by default). Neither keeps a single-use cache. The optional ticket cookie (`Identity.Cookie`) is parsed but never checked or used, and `Identity.Expires` is never used either. A ticket pasted into the account website, and therefore present in browser history, logs or a proxy, remains valid for up to 15 minutes as a game login for that RPCN user, and the reverse also holds.
- Suggested fix: Require a purpose-bound cookie/nonce for link tickets (issued by the link page and checked against `Identity.Cookie`). Add a short-lived replay cache keyed by the signature. Bound the issued session lifetime by `Identity.Expires` where appropriate.
- Confidence: possible

### [BUG-MED] [BUG] `persistence.Retry` caps every wrapped transaction, including the first attempt and imports, at 5s
- Location: v2/internal/persistence/retry.go:17-19; affected caller v2/internal/db/import.go:29-30 (`ImportBungieCharacter` via `retryValue`)
- Detail: `context.WithTimeout(ctx, 5*time.Second)` wraps all attempts. The comment calls this a "shared five-second budget", but the budget also applies to a single uncontended transaction. A large character/vault import, or any write on a slow remote Postgres, that takes more than 5s is cancelled and reported as a failure even with zero serialization conflicts.
- Suggested fix: Bound only the retry/backoff window (stop retrying after 5s) and let the first attempt use the caller's deadline. Alternatively, let heavy callers pass a longer budget.
- Confidence: possible (depends on import size and DB latency)

### [HIGH] [INCOMPLETE] The production STUN server carries an initiator handshake state machine that only test code can drive
- Location: v2/internal/stun/server.go:64-90 (fields `initiator`, `handshakeRunning`, `handshakePacket`, `handshakeProgress`, `transportEpoch`), 238-243, 374-472 (`handleDemonwareBDDTLSInitAck`, `handleDemonwareBDDTLSCookieAck`), 516-529 (crossed-Init fallback); driver v2/internal/stun/handshake_initiator_fixture_test.go:18-130 (`runBDDTLSHandshake`, `newPeerConnectionAttempt`, `demonwareBDDTLSInitRequest`)
- Detail: Nothing outside `_test.go` sets `initiator=true` or `handshakeState=bddtlsInitSent/EchoSent`. The fixture file says "There is no production server-originated dialing mode". In production, every InitAck or CookieAck therefore goes down an error path ("init ack for wrong initiator tag", "cookie ack before cookie echo"), and `handshakeProgress` is always nil. The fallback at server.go:519-528 (accept an Init for an unknown security ID if an "outgoing association" exists) can only match sessions that `ensureBDDTLSSessionWithKey` created with a known key, which outgoing dialing would be the only other source of. About 100 production lines plus five session fields are unreachable, and several tests (see Tests) validate the test helper rather than server behaviour.
- Evidence: `rg "initiator\s*[:=]"` only matches `handshake_exchange_test.go:58,225` and `session_regressions_test.go:99`.
- Suggested fix: Either move the initiator into production behind a real caller, or delete the InitAck/CookieAck handlers, the initiator fields and the crossed-Init fallback. Keep the responder tests, using a minimal test-side client.
- Confidence: confirmed

### [MED] [INCOMPLETE] Dual world identity: `localWorldHost` credentials are never accepted, and the `WorldHost` code paths are dead in production
- Location: v2/internal/app/server.go:193-205, 263-269, 294; v2/internal/stun/server.go:335-353, 506-515; v2/internal/bap/selected_account_host_state.go:36-41
- Detail: The world UDP listener always gets both `WorldHost: localWorldHost` and `WorldHosts: worldHosts`. `ensureBDDTLSSession` and `demonwarePeerProbeResponse` prefer `WorldHosts` whenever it is non-nil (and security IDs are always 8 bytes), so the `else if s.WorldHost != nil` branches never run. `localWorldHost`'s random SecurityID/SecurityKey are never advertised or accepted. BAP only uses its `.Name` for the host tag. Its `PublishAdvertisement` state is likewise never served. The tests `TestWorldHostAdvertisementKeyReachesDTLS`, `TestPeerProbeReflectsCurrentOwnedAdvertisement`, `TestInitAckAdvertisesObservedPeerAndDistinctSessionTags`, `TestConcurrentSTUNHandshakeAndLiveKeyUpdates` and `TestBDDTLSUDPExchangeAndDuplicateCookieAck` all exercise the dead single-host path. In addition, every extra `-world-udp` address reuses `worldEndpoints[0]` for its identity and directory.
- Suggested fix: Remove `Server.WorldHost`, give BAP a plain host-name string (or derive it from the Owner), and move the tests to `WorldHosts`/`Directory`.
- Confidence: confirmed

### [MED] [WORKAROUND] SO_REUSEPORT/SO_REUSEADDR on the STUN/world UDP listeners is undocumented and hides stale servers
- Location: v2/internal/stun/server.go:100, 859-874
- Detail: The code gives no reason for SO_REUSEPORT (progress_logs/2026-09-15-ci-linux-stun.md only records fixing the Linux constant). On Linux, a second server process (for example a stale run from the CLAUDE.md loop) binds 3074/3478 successfully, and the kernel hashes clients across both sockets. bdDTLS sessions then fail silently for whichever clients land on the stale process, instead of startup failing with EADDRINUSE. The per-probe alternate socket at server.go:187 and 802 does not set these options, so on Linux it cannot co-bind with a wildcard listener that has them.
- Root-cause question: which bind conflict was this added to avoid? Resolve it by removing the option and running the documented two-IP layout (127.0.0.1:3074 world + 127.0.0.2:3074 STUN) on macOS and Linux.
- Suggested fix: Drop SO_REUSEPORT unless a documented need exists, and keep SO_REUSEADDR only where required.
- Confidence: possible

### [MED] [INCOMPLETE] `missionexplore` state key includes the full action history, so states never merge
- Location: v2/internal/missionexplore/explore.go:424-453 (payload `History []Action`), 211-217
- Detail: Every distinct path produces a distinct key because `History` (and per-path `Uses`/`Last` event IDs) is hashed. The only possible merge is a same-ID duplicate, which is not appended to the history. The BFS is therefore path enumeration: `SelfLoops` only counts duplicates, and real cycles can never be detected as cycles. Any model with a repeatable non-finite action can only end at the depth/state frontier, never as `CompleteModelGraph`. Each edge also replays the full branch in a fresh VM, so cost grows with depth squared. This is presumably deliberate (closure-local JS state), but `Result.States` and `Trapped` read as if a state graph was built.
- Suggested fix: Document that the result is a path tree, or hash a VM-observable state (snapshot, receipts, pending commands, clock) and accept the closure-state caveat behind an explicit option.
- Confidence: confirmed (behaviour); the design intent is possible

### [MED] [ARTIFACT] Request bodies, including auth tokens, are logged in hex on every request in insecure mode
- Location: v2/internal/http/server.go:77-80, 104-105; wiring v2/internal/app/server.go:356 (`LogBodies: true` unconditionally)
- Detail: When RPCN is not configured (`-insecure-local-auth`, the documented default loop), every SignOn and bdAuth body is logged at Info as hex, together with decoded SignOn fields. This is debug tracing left permanently on, and it puts session/ticket material in logs.
- Suggested fix: Make `LogBodies` a flag that defaults to off, or log it at Debug.
- Confidence: confirmed

### [LOW] [BUG] An unauthenticated peer probe returns the full world advertisement (amplification and info leak)
- Location: v2/internal/stun/server.go:335-372
- Detail: An 18-byte probe whose 4-byte security-ID prefix matches an owner, with `packet[17]==1`, returns 14 bytes plus the full `Advertisement().Probe()` suffix to any source address. This is spoofable reflection, and it discloses activity/player state to anyone who has the 4-byte prefix. InitAck (52 bytes for an 18-byte Init) is a smaller reflector, rate-limited.
- Suggested fix: Accept this if native parity requires it, but rate-limit per source IP.
- Confidence: possible

### [LOW] [BUG] Rekey LocalTag uniqueness is checked only at issue time
- Location: v2/internal/stun/handshake_state.go:54-71 vs 108-111; v2/internal/stun/server.go:581-591
- Detail: `issueBDDTLSChallenge` avoids tags used by live sessions or pending challenges. `ensureBDDTLSSessionWithKey` (tag allocation for new sessions on the same remote) does not check pending challenge tags. If a new session takes the same tag before the rekey is accepted, `tags[...] = session` at handshake_state.go:111 overwrites the other session's routing. The probability is low (about 1/65536 per concurrent session).
- Suggested fix: Check `tags[...] == nil || == session` at accept and re-roll if not, or reserve the pending tag in the index.
- Confidence: possible

### [LOW] [BUG] Established sessions are pruned after 5 minutes idle with no notification
- Location: v2/internal/stun/session_limits.go:15, 52-68; v2/internal/stun/server.go:682-685
- Detail: After pruning, the client's next data packet only produces a Warn ("bdDTLS data before session"). Recovery depends on the client re-Initing on its own. Whether native sends periodic traffic on a settled channel is unverified, and peer_pump_test shows the server sends nothing once settled.
- Suggested fix: Confirm with a long-idle trace. Consider refreshing `lastActivity` on outgoing pump traffic, or sending a close on expiry.
- Confidence: possible

### [LOW] [WORKAROUND] Junk UDP traffic produces a Warn log per packet, with misleading errors
- Location: v2/internal/stun/server.go:136-145, 270-283, 682-684
- Detail: Any datagram of 20 bytes or more that matches nothing, including a rejected CookieEcho (199 bytes) that fails `acceptBDDTLSChallenge`, reaches `stunwire.BindingResponse` and is logged at Warn as a STUN-binding error. Unauthenticated traffic can flood logs, and the logged reason is wrong for bdDTLS rejections.
- Suggested fix: Return an explicit "rejected bdDTLS echo" result, and count unknown packets in a metric instead of logging each one.
- Confidence: confirmed

### [LOW] [INCOMPLETE] Unused constants and unnamed protocol values
- Location: v2/internal/stun/server.go:28,31,38-41 (`demonwareNATDiscoveryResponse`, `demonwareIPDiscoveryVersion`, `demonwareBDDTLS{Init,InitAck,CookieEcho,CookieAck}Packet` are declared but never referenced); v2/internal/stun/peer_attempt.go:83,99,243,264 (refusal reason 7, close reasons 3/5, close-set {0,4,5} are bare numbers); v2/internal/http/server.go:222-223 (`auth_task: 19`, `code: 700`); v2/internal/rpcnauth/ticket.go:130-131 (opaque `kinds`/`sizes` tables, with no field names for serial, issuer, issued, expiry, uid, online-id, region, domain, service, status).
- Suggested fix: Delete the unused constants, and name the reasons and ticket field indices.
- Confidence: confirmed

### [LOW] [BUG] Inconsistent role check
- Location: v2/internal/stun/server.go:130 (`s.Role == "world"`) vs 164 (`isWorldRole`: EqualFold plus TrimSpace) and 879
- Detail: A Role of "World" would be handled as world but get "stun" metrics on the inbound path.
- Suggested fix: Use `isWorldRole()` everywhere, or compute the label once.
- Confidence: confirmed (harmless with the current wiring)

### [LOW] [INCOMPLETE] World activity packets are silently dropped, and the STUN role runs the full bdDTLS stack
- Location: v2/internal/stun/server.go:285-291, 118
- Detail: 78-byte world-activity datagrams are logged at Debug and discarded. The plain STUN listeners (no world identity) still run the complete bdDTLS dispatch and a 100 Hz peer pump goroutine that can never find a session.
- Suggested fix: Gate the bdDTLS handling and the pump on the world role, and track the world-activity gap explicitly.
- Confidence: confirmed

### [LOW] [INCOMPLETE] Test-only exports and helpers in production files
- Location: v2/internal/missionexplore/store.go:61-63 (`memoryStore.copy`, used only by explore_test.go:81); v2/internal/missionexplore/constraints.go:10 (`RuntimeFacts`, used only by explore_test.go:272); v2/internal/stun/peer_attempt.go:40-47 (`handleControl`, test-only; production uses `handleControlMessages`); v2/internal/stun/server.go:331-333 (free function `demonwarePeerProbeResponse`, test-only).
- Suggested fix: Move these into `_test.go` files or delete them.
- Confidence: confirmed

### [LOW] [DUPLICATION] Auth route allowlist duplicates the accountservice mux registrations
- Location: v2/internal/observability/routes.go:33 vs v2/internal/accountservice/server.go:195-218 (and a third list at accountservice/server.go:258)
- Detail: New routes silently become `unmatched` metrics. No test asserts the lists stay in sync.
- Suggested fix: Derive both from one route table, or add a test that walks the mux patterns.
- Confidence: confirmed

### [LOW] [INCOMPLETE] Small issues in missionconstraints and missioninventory
- missionconstraints/catalog.go:15: the production catalog is embedded from `testdata/catalog.json`. `Load` (catalog.go:54-62) does not require `Value` for `equals`, or one of `Value`/`Other` for `at-least`, so a malformed requirement only surfaces as `Unresolved` at evaluation time.
- missioninventory/script.go:176-195: `command()` scans the payload twice, and the second loop only recomputes `Computed`. script.go:150 misses `ctx.state[...]` / `state[...]` forms for `++`/`--`/`delete`, while the assignment check at line 144 includes them.
- missioninventory/script.go:246-249: `location()` uses `strings.Index(source, content)`, so the first occurrence wins if a segment's content appears twice.
- Confidence: confirmed

### [LOW] [ARTIFACT] Misc
- v2/internal/stun/handshake_state.go:118 uses `time.Now()` instead of the injected `now`, which defeats clock injection in tests.
- v2/internal/stun/server.go:120: a 1500-byte read buffer silently truncates larger datagrams.
- v2/internal/stun/server.go:187, 802: each unauthenticated 4-byte probe opens and closes a new UDP socket synchronously in the read loop.
- v2/internal/identity/client.go:108-232: Bungie snapshot DTOs live in the `identity` "authenticated boundary" package.
- v2/internal/rpcnauth/ticket.go:61-63: `Issuer` is the SHA-256 of the pinned key, so rotating the RPCN key orphans every stored RPCN link.
- v2/internal/missionexplore/corpus.go:308-310: generic corpus exploration hard-codes strike event types for reorder points.
- Confidence: confirmed

## Tests
- Low-value / implementation-coupled:
  - v2/internal/stun/handshake_exchange_test.go:114-147 (`TestBDDTLSInitiatorCancellationAndSingleLoop`), 149-176 (`TestBDDTLSNativeRetryLimit`), 220-271 (`TestBDDTLSOldDeadlineDoesNotImmediatelyRetryEcho`): these test `runBDDTLSHandshake`, which exists only in handshake_initiator_fixture_test.go, so they cover no production code. Delete them, or move the initiator into production. `TestCrossedHandshakeRetiresOldInitiatorWork` (178-218) checks responder dispatch, but its assertions are about the test loop. Rewrite it to assert the responder outcome only.
  - v2/internal/stun/server_test.go:185-193 (`TestDemonwareVenusBDDTLSInitiatorPacketsUseLiveSecurityID`) tests a test helper. Delete.
  - v2/internal/stun/server_test.go:15-39, 65-77, 195-226 test `stunwire` builders (`BuildDemonwareNATDiscoveryResponse`, `BuildDemonwareIPDiscoveryResponse`, `MarshalCookieEcho`) from the wrong package. Move them to internal/stunwire.
  - v2/internal/stun/server_test.go:104-127 duplicate internal/stunwire/peer_packets_test.go:34-46 (`LooksLikeWorldActivityPacket`). Keep the stunwire copy.
  - v2/internal/stun/server_test.go:79-102 (`TestDemonwareSignonNATProbeResponse`) and 318-342 (`TestSignonNATProbeUsesEachLivePeer`) both assert the same July 28 hardware encoding. Merge them.
  - v2/internal/stun/server_test.go:41-49 (`TestAlternateSourceAddrUsesEphemeralPort`) is trivial. Delete.
  - v2/internal/stun/session_regressions_test.go:85-109: `TestConcurrentSTUNHandshakeAndLiveKeyUpdates` performs no key updates and sets the irrelevant `initiator` flag. It only has value under `-race`. Rename it or make it real. Line 56 (and world_host_test) use the dead `WorldHost` path with an all-zero security key.
  - v2/internal/stun/peer_attempt_test.go:178 sets the irrelevant `handshakePacket`. Harmless.
  - v2/internal/stun/peer_encrypted_audit_test.go: build tag `offlineaudit` plus the private `D1_TRANSPORT_CORPUS` env, so it never runs in CI. Acceptable, but document it.
  - v2/internal/http/server_test.go:107 asserts exactly 855 packages in the embedded manifest. This is a change-detector against embedded data; assert `>0` plus signature validity instead.
  - v2/internal/missionconstraints/evidence_test.go:29-110 and 207-229 never call missionconstraints. They validate fixture files and `bap` decoders, so move them to `bap`. 112-205 is OK.
  - v2/internal/rpcnauth/ticket_test.go:108-111: `FuzzTicket` generates a fresh secp224k1 key on every input. Hoist it out of the fuzz body.
- Valuable (keep):
  - stun/peer_causal_test.go and peer_channel_causal_test.go: retail capture oracle, inputs strictly precede targets.
  - stun/handshake_state_test.go `TestCookieChallengeBindingFreshnessAndDuplicate`: tamper, freshness, retransmit and rekey routing.
  - stun/session_limits_test.go and peer_pump_test.go: admission bounds, ACK-gated establishment, timeout and reopen.
  - stun/server_test.go `TestPrivateNATOverUDP`: real sockets and alternate source.
  - rpcnauth `TestSignedTicketValidation`: every signed byte authenticated. `TestOpenSSLSignatureCompatibility`: independent signer.
  - http/auth_test.go: unauthenticated rejection matrix.
  - persistence tests: URI parsing, pragmas on replacement connections, retry semantics.
  - missionexplore mutation tests (Shadow gate, Last Array recovery and order) and corpus tests.
  - missioninventory parser tests.
- Missing behaviour coverage:
  - The world listener with `WorldHosts`/`Directory` end-to-end (Init → Echo → data → peer control) over UDP. The current UDP exchange uses the dead `WorldHost` path.
  - The `servePeerPump` goroutine running concurrently with the read loop and prune (lock ordering under `-race`).
  - Admission exhaustion by port rotation, and replay of captured data packets.
  - RPCN success paths for SignOn and bdAuth (only rejections are tested). Demonware auth with RPCN should check that `UserID`/`Username` come from the ticket.
  - The 5s `Retry` budget on a long single attempt.

## Files reviewed
- v2/internal/http/auth_test.go: valuable
- v2/internal/http/server.go: 2 findings (body logging, magic auth reply)
- v2/internal/http/server_test.go: 1 change-detector
- v2/internal/identity/client.go: 1 low (package cohesion)
- v2/internal/identity/validation_test.go: clean
- v2/internal/missionconstraints/catalog.go: 1 low
- v2/internal/missionconstraints/evidence_test.go: misplaced tests
- v2/internal/missionconstraints/model.go: clean
- v2/internal/missionconstraints/model_test.go: clean/valuable
- v2/internal/missionexplore/constraints.go: test-only export
- v2/internal/missionexplore/corpus.go: 1 low
- v2/internal/missionexplore/corpus_test.go: valuable
- v2/internal/missionexplore/explore.go: 1 med (history in state key)
- v2/internal/missionexplore/explore_test.go: valuable
- v2/internal/missionexplore/store.go: test-only `copy`
- v2/internal/missioninventory/script.go: 2 low
- v2/internal/missioninventory/script_test.go: clean
- v2/internal/observability/metrics.go: clean
- v2/internal/observability/metrics_test.go: clean
- v2/internal/observability/routes.go: 1 low duplication
- v2/internal/observability/routes_serving_test.go: clean
- v2/internal/persistence/database.go: clean
- v2/internal/persistence/database_test.go: clean
- v2/internal/persistence/migrations.go: clean
- v2/internal/persistence/retry.go: 1 bug-med (5s cap)
- v2/internal/persistence/retry_test.go: clean
- v2/internal/rpcnauth/ticket.go: 1 bug-med (cross-context reuse), 2 low
- v2/internal/rpcnauth/ticket_test.go: valuable; slow fuzz
- v2/internal/securetoken/token.go: clean
- v2/internal/stun/handshake_exchange_test.go: 3-4 tests of test-only code
- v2/internal/stun/handshake_initiator_fixture_test.go: test-only initiator (see HIGH)
- v2/internal/stun/handshake_state.go: 2 low (tag race, time.Now)
- v2/internal/stun/handshake_state_test.go: valuable
- v2/internal/stun/p2p_capture.go: clean (used by d1-p2p-decode)
- v2/internal/stun/peer_attempt.go: magic reasons; test-only `handleControl`
- v2/internal/stun/peer_attempt_test.go: mostly valuable
- v2/internal/stun/peer_causal_test.go: valuable
- v2/internal/stun/peer_channel_causal_test.go: valuable
- v2/internal/stun/peer_encrypted_audit_test.go: offline-only
- v2/internal/stun/peer_pump.go: clean (lock order OK)
- v2/internal/stun/peer_pump_test.go: valuable
- v2/internal/stun/server.go: DoS, replay, dead initiator, dual identity, reuseport, logging, unused constants
- v2/internal/stun/server_test.go: duplicates and misplaced tests
- v2/internal/stun/session_limits.go: see DoS finding
- v2/internal/stun/session_limits_test.go: valuable
- v2/internal/stun/session_regressions_test.go: dead-path coverage, misnamed test
- v2/internal/stun/world_host_test.go: dead `WorldHost` path coverage
- v2/internal/worldhost/advertisement.go: clean
- v2/internal/worldhost/advertisement_test.go: clean (-race value)
- v2/internal/worldhost/directory.go: clean
- v2/internal/worldhost/identity.go: clean (see dual identity)
- v2/internal/worldhost/identity_test.go: clean

---
# Cross-cutting review: v2/internal/{bap,game,db,investment}

Read-only. Scope: tracked non-test Go and `game/scripts/*.js`. Paths are relative to `v2/internal/` unless stated.
Method: the per-file reading was backed by scripted cross-checks between Go and JS: snapshot keys read in Go against keys
written in JS, event types dispatched by Go against `ctx.on` handlers, per-handler `event.X` fields against the Go
producers' data keys, Definition capability names against Go dispatch, type assertions against JS literal types, and
investment hash tables against the installed-strike registry. Findings already reported by the per-chunk reviewers are
not repeated here.

---

## 4. `map[string]any` snapshot usage (highest priority)

### Scale
- 784 direct `snapshot|state|State["key"]` reads in 121 non-test bap files, covering 204 distinct keys, plus nested reads
  (`cleared[...]`, `squads[...]`, `witness[...]`). 218 bap functions take `snapshot/state map[string]any`. There are 154
  type assertions on state keys (86 `map[string]any`, 38 `float64`, 26 `string`, 3 `bool`, 1 `[]any`).
- 29 call sites do `a.game.Snapshot().State[...]` to read one key. Each `Snapshot()` is a full JSON
  marshal/unmarshal clone (`game/runtime.go:326-327`). Some functions take several snapshots in one call, e.g.
  `bap/crotas_end.go:363,375,384`.

### Cross-check results
| Check | Result |
|---|---|
| Go mission-file key read that the mission's own JS (plus `authored_strike.js`/`mission_common.js`) never writes or names | **0** mismatches. Every key resolves to the mission's own script or the common script. |
| JS `ctx.state.X` read that no script and no Go code ever writes | **0** |
| Go type assertion that contradicts the JS literal type of the same key | **0**. Numbers are float64 everywhere because the JSON round-trip in `game/runtime.go:432-447` guarantees it. |
| `any == <int literal>` comparisons (always false against float64) | **0**. Comparisons use `float64(...)` or Go-native maps such as `a_kell_rising_walker_terminal.go:175` (`uint64`), which is correct. |
| Per-handler `event.X` reads for all `strike.*` handlers against the Go producer keys (`authoredStrikeSenseData`, `authored_strike_input.go:207-352`, `actorVitalityData`) | **0** missing fields |
| JS handler event types that Go never dispatches | **1 real bug**. See BUG-HIGH below. |

### BUG-HIGH: Last Rites and Lost to Light listen for a carry-recovery event that Go never emits
- Go emits only `"strike." + "carry.batch-complete"` with `boundDeaths` and `resourceJoin`
  (`bap/authored_strike_input.go:207`).
- Four carry missions handle that event: `game/scripts/blighted_chalice.js:219`, `echo_chamber.js:316`,
  `fallen_saber.js:281` and `sword_crota.js:137`.
- Two carry missions instead listen for **`"strike.carry.required.dead"`**: `game/scripts/last_rites.js:121` (husk) and
  `game/scripts/lost_to_light.js:157` (relics). No Go code, and no test, produces that event. A repo-wide grep finds the
  string only in those two scripts.
- Both missions declare recoverable carries in Go (`bap/last_rites.go:123`, `bap/lost_to_light.go:143`), and both
  definitions are granted `strike.carry.recover` (`game/authored_strike_definition.go:31`). So when the carrier dies
  holding the husk or relic, `recoverRequiredCarry` is never called and the carry is never re-armed. That is a likely
  soft-lock.
- None of the carry-recovery tests cover these two missions (the tests are `game/{fallen_saber_carry_recovery,
  echo_chamber_carry_recovery,sword_crota,blighted_chalice}_test.go`). This looks like an event rename that missed two
  scripts.
- **Fix:** rename both handlers to `strike.carry.batch-complete`, and add the `delivered`/phase guard. Add recovery tests
  modelled on `fallen_saber_carry_recovery_test.go`. Then add a table test that asserts every `ctx.on("strike.*")` type
  in `game/scripts` has a Go producer (the event-type comparison above can be committed as that test).

### MED: The same "earned clear" concept is stored under about 20 key spellings with two different retry semantics
- JS writes these container keys: `clearedGroups`(30), `clearedActors`(12), `currentClears`(9), `cleared`(5),
  `clearedWaves`, `clearedOptional`, `clearedCohorts`, `clearedBlights`, `arenaClears`(3 each), `oracleDead`,
  `henchmenDead`, `clearedApproach`, `asylumClears`(2 each), `stageCleared`, `optionalClears`, `guardsDead`,
  `guardsCleared`, `coreDead`, `clearedBridgePairs`, `clearedAmbushes`, `bunkerCleared`.
- Some Go population code reads the mission-owned `clearedGroups` (`bap/black_garden_population.go:157`,
  `gardens_spire_population.go:97`, `buried_city_population.go:92`, `eye_gate_lord_population.go:57`). Other code reads
  the common `squads[name].cleared` (`bap/fist_of_crota_population.go:77-83`, `the_wakening_population.go:125-129`,
  `authored_strike_population.go:29`).
- The two behave differently. `AuthoredStrikeCommon.retry` resets `state.squads = {}` (`game/scripts/authored_strike.js:23-31`),
  so a `squads[...].cleared` clear is dropped on checkpoint retry, while `clearedGroups` survives it. Two missions with
  the same intent therefore respawn or retain cleared cohorts differently after a wipe, and nothing in the code says which
  behaviour is intended.
- **Fix:** move the persistent clear into `AuthoredStrikeCommon` (for example `state.clears = {groups:{}, actors:{}}`,
  explicitly retained across `retry`) and expose one Go accessor (`missionClears(snapshot).Group(name)`). Decide the
  retry semantics once.

### MED: Go re-derives the JS phase machine from raw keys
- `bap/black_garden_population.go:231-252` (`blackGardenTriggerEnabled`) re-encodes the same gating chain as
  `game/scripts/black_garden.js:183-203`: valleyReached, then gateGuardsCleared, gateEntered, catacombsReached, and so on.
  Similar copies are `gateLordScanEnabled` (`bap/eye_gate_lord.go:161`) against `eye_gate_lord.js:74`, and the 9
  `*SceneMap(snapshot)` and 4 `*TriggerEnabled` helpers.
- Any change to the JS ordering silently desynchronises the Go trigger and door enablement. The key-name check passes,
  but the semantics can still drift.
- **Fix:** have JS publish derived projection state, for example `state.enabledTriggers = {...}`,
  `state.doors = {name: open}` and `state.mapBubble`. Go then reads only those projections. This also removes most of
  the 218 `snapshot map[string]any` function parameters.

### LOW: write-only state (dead flags)
These keys are written by JS and never read by JS, Go or tests: `a_strangers_call.js`
(`entryComplete, defenseComplete, sensor1Complete, sensor2Complete, confluxComplete`), `fallen_saber.js`
(`warsatCaptureTerminal`), `ishtar_collective.js` (`analyzed, corePickupSerial, returnedGhost, siteCleared`),
`last_array.js` (`stationCleared, terminalComplete`), `regicide.js` (`orbReached`), `restoration.js`
(`crashSiteInteracted`), `summoning_pits.js` (`bossReleased`). They are harmless, but they look like intended gates
that were never wired up. Either delete them or wire them.

### LOW: receipt-only event types with no handler
`strike.actor.cohort.terminal-receipt` (`bap/authored_strike_actor_cohort.go:350`) and `strike.shadow.wait`
(`bap/shadow_call.go:164`) are dispatched only as durable dedupe receipts or wakeups. That is intentional per the
comments, but nothing enforces it. Name them in a `receiptOnlyEvents` set so the event-type test above can tell them
apart from typos.

### Recommended structural fix (covers item 4 as a whole)
Give the runtime a typed common envelope, for example
`type MissionCore struct{Scene string; SceneEpoch, ObservationEpoch uint32; Phase string; Interrupted, Completed, CheckpointRequired bool; Clears ...}`,
decoded once per drain. Generic code currently reads these keys by literal: `checkpoint_session.go:111-114,307-331,824`,
`mission_stats.go`, `authored_strike_input.go:123-128` and 48 other files. Per-mission projection state can then be
declared as a Go struct per adapter and decoded from `Snapshot.State` with `json.Unmarshal`. The JS stays untyped, but
the Go side gets compile-time key names and unknown-key validation.

---

## 2. Parallel implementations of the same concept

### HIGH: three mission execution models coexist
1. **Authored-strike adapter**, table-driven: `authoredStrikeSpec` (`bap/authored_strike.go:17`) and
   `spec.adapter()` (`:284`), used by 55 files.
2. **Bespoke adapters** with their own Input, Project, Schedule and Resume stacks: Crota's End (14 files, 2,177 lines;
   `bap/mission_adapter.go:104-129`) and Devil's Lair (21 files, 6,227 lines; `mission_adapter.go:90-102`).
3. **Legacy replay-constant string switches**:
   - `storyEffectCommands` (`bap/story_effect_commands.go:7`): 3,301 lines and 60 cases of literal wire structs, keyed
     by `"type/objective"`.
   - `guardian_effect_commands.go`: 2,211 lines, 60 cases, 56 inline `0x811c9dc5`.
   - `devils_lair_effect_commands.go`: 3,270 lines, 29 cases.
   - `devils_lair_entry_commands.go`: 1,394 lines.

   In total these are about 10,000 lines of `Unknown*`-field literals (`guardian_effect_commands.go` alone has 512
   `UnknownXX:` fields and `story_effect_commands.go` has 481).

The legacy dispatch via `a.kind == ...` is already known. What is new here: the legacy table is also used as a
capability probe. `mission_completion.go:345-346` builds the full `results.prepare/<kind>` command list only to test
`err == nil`, and derives the key with `strings.ReplaceAll(a.kind, "-", "_")`. So the same mission has two identities,
`dark-within` and `dark_within` (`game/builtin_definitions.go:22-23` against `story_effect_commands.go` `results.*/dark_within`).
- **Fix:** port restoration, warmind and dark-within onto `authoredStrikeSpec` or an equivalent `missionAdapter` with an
  explicit `PrepareResults`. Then delete the probe and the `-`/`_` rewrite.

### MED: the decorator for "extra terminal/incident input" is copied four times
`the_dreadnaught_core_terminal.go:36-56`, `shrine_oryx_core_terminal.go:24-45`, `a_kell_rising_walker_terminal.go`
and `blighted_chalice_input.go:15` all wrap `ordinary` with the same pattern: handle the incident before `ordinary`, and
handle the `SAKind06` sense after it. Shrine of Oryx reuses Dreadnaught's predicate across missions
(`theDreadnaughtBareObjectTerminal`, `the_dreadnaught_core_terminal.go:20`). The emitted events are per-mission
spellings of one mechanism: `the-dreadnaught.core-terminal` and `shrine-oryx.core-terminal`.
- **Fix:** add `authoredStrikeSpec.TerminalObservers []terminalObserver{BeforeIncident, AfterSense}` together with a
  shared `bareObjectTerminal` predicate in a neutral file. Use one event type with the mission's ID in the data.

### MED: Go deadline schedulers duplicate the JS command-deadline mechanism
- JS can already attach `deadlineUnixMilli` to `encounter.activate` (`game/runtime.go:247,268`;
  `bap/crotas_end.go:182-185`).
- Separately, 8 Go schedulers each poll a bespoke state key and synthesize an `*.elapsed` event:
  `nexus_deadline.go:10` (`enforcerDeadline/enforcerRevision`), `last_rites_extraction.go:126`
  (`survivalDeadline/survivalRevision`), `shadow_call.go:~140-180` (`deadline`), `crotas_end_deadline.go` (5 kinds),
  `wolves_gambit` window, `dread_patrol` timer, `echo_chamber.go:50`, `fallen_saber.go:89`, plus the
  `scheduleRestorationScan` and `scheduleWarmindScan` scans that run for every activity (`activity.go:187-188`).
- Event data differs by hand from one scheduler to the next. For example, Nexus omits `observationEpoch` while Last Rites
  includes it.
- **Fix:** a common JS convention `state.timers[name] = {at, revision}` read by one Go scheduler that emits
  `mission.timer.elapsed {name, revision, epoch, observationEpoch}`. That would delete about 8 bespoke schedulers.

### MED: generic helpers live in mission files, and shared logic depends on them
- `actorVitalityData` (`crotas_end_boss.go:69`) is the generic actor-sense decoder for every authored strike
  (`authored_strike_input.go:807`).
- `idleHardWipeState` (`devils_lair_scene_generation.go:92`) is used by `authored_strike_checkpoint.go`,
  `authored_strike_initial.go`, `checkpoint_control.go`, `checkpoint_session.go` and `crotas_end_checkpoint.go`.
- `applyMissionSensorCommand` and `missionSpawnSeed` live in `guardian_command_state.go` and are used by
  `story_scene_commands.go`, `public_world_state.go` and `patrol_missions.go`.
- `readOpaqueBits` and `writeOpaqueBits` (`tower_membership.go:62-70`) are bitstream adapters used by
  `package_scene_catalog.go`, `story_decode.go` and `world_authority.go`.
- **Fix:** move these into neutral files (`actor_sense.go`, `hard_wipe.go`, `mission_command_application.go`, and
  `bubble_bits.go` or `internal/bitstream`).

### LOW: the empty-FNV and name-hash helpers bypass existing definitions
- `EmptyDefinitionHash = 0x811c9dc5` exists (`selected_schema.go:11`), yet the literal appears 114 times in 9 files,
  with local re-declarations at `authored_strike_input.go:442` and `the_dreadnaught_core_terminal.go:21`.
- `authoredNameHash` exists (`destination_startup.go:50`), yet `authored_strike.go:263` inlines `fnv.New32()`.
- Hex-string member hashes are re-parsed in two places (`mission_population.go:98`, `authored_strike.go:269`). Parse
  `publicSquadMember.NameHash` once when the catalog loads.
- Bit and varint codecs are clean. All bit I/O goes through `internal/bitstream`, and no hand-rolled varint loops were
  found.

### LOW: XP caps and reward identity are duplicated across packages
- Combat-XP maxima appear in both `game/*Definition` (`MaxAmount` 200/200/250/55) and `bap/mission_xp.go:15-23`. They
  agree today, but nothing enforces it. Derive the bap check from `adapter.Definition()`.
- The kind↔hash tables in `investment/nightfall_strike_rewards.go:8` and `investment/heroic_strike_rewards.go:6`
  restate `bap/installed_strikes_generated.go`. A cross-check found all of them consistent, but they belong in a
  generated table.

### LOW: inventory insertion is centralized, but input construction is copied
All writes funnel through `grantItemWithPoliciesTx` (`db/store.go:1054`), which takes two bool policy flags. Five call
sites hand-build an identical `GrantItemInput{... RawBAPKind:int(d.RawKind), PublicHash:int64(d.Hash), Name:d.Name,
Bucket:investment.BucketName(d.BucketHash), Container:"backpack" ...}` from an investment definition:
`db/quest_purchases.go:167`, `quest_rewards.go:236`, `quest_transitions.go:68`, `vendor_purchases.go:105` and
`warmind_sparrow.go:98`. Add `grantInputFromDefinition(def, owner, char, key, qty, level)`. Replace the
`(rebuild, replace bool)` parameters with a named policy struct.

---

## 3. Dispatch and registration

### Wiring today
- Activities are registered in three places: a literal map (`bap/activity_definitions.go:114` `builtinActivityDefinitions`), the installed-strike loop
  (`activity_definitions.go:29-101` → `registerInstalledStrike`, `installed_strikes.go:120`) and the main-story list
  (`main_story_registration.go:7`).
- Commands are stringly typed across three layers: `game.Definition` capability names, JS `ctx.emit` IDs, and Go
  `Effects` switches. That comes to 103 `*Effects`/`*Population` functions and about 406 string `case` labels in
  mission files. Names are also built dynamically (`fmt.Sprintf("warden_%d")` in `sunless_cell_wardens.go:27`,
  `HasPrefix("door-open-")` in `dust_palace.go:229`, `TrimSuffix("-retreat")` in `shadow_thief.go:253`), which defeats
  static cross-checking.

### MED (likely bug or dead code): main-story registration silently overwrites three builtin entries
- `builtinActivityDefinitions` defines `moonDarkBeyondActivity` (Kind/Catalog `moon`, `activity_definitions.go:274`),
  `venusIshtarActivity` (`venus`, `:297`) and `marsExclusionZoneActivity` (`mars`, `:319`).
- `registerMainStoryActivities` then assigns the same selection keys without checking for an existing entry:
  `main_story_registration.go:12,19,30,52`. `ishtarCollectiveSelection` is `0xcaa57e4b`, the same value as
  `venusIshtarActivity`. By contrast, `registerInstalledStrike` rejects duplicates (`installed_strikes.go:125`).
- Consequences:
  - The three builtin entries are dead.
  - `server.go:1838-1840` (`markDirectorSelection(kind=="venus")`, `markMoonMissionSelection(kind=="moon")`,
    `markMarsMissionSelection(kind=="mars")`) can never be true, because no registered definition has those kinds.
    `bubble.go:456` still consults those flags.
  - The hard-coded moon/mars/venus startup in `destination_startup.go:69-90,241-260` is unreachable, because each of
    those adapters sets `Startup` (`dark_beyond.go:46`, `exclusion_zone.go:44`, `ishtar_collective.go:27`).
- `restoration_test.go:50` now asserts `!worldMissionSelected` for Venus, which shows the change was deliberate but the
  cleanup was not done.
- **Fix:** delete the three builtin entries, the three flags and the two `switch core.Catalog` branches. Make
  `registerMainStoryActivities` fail on an existing key, as `registerInstalledStrike` does.

### MED: catalog naming is inconsistent
Dark Beyond is the only story mission whose `Catalog` (`"moon"`, `dark_beyond.go:61,73`) differs from its `Kind`. Its
siblings use `Catalog == Kind` (`exclusion-zone`, `ishtar-collective`). `selectedAccountCore.missionAdapter()`
(`mission_adapter.go:47-64`) falls back to "the unique definition with this catalog". That works for `moon` only by
accident; any future moon mission registered with Catalog `"moon"` makes it return nil.

### MED: per-mission test registries are hand-maintained and partial
- `authoredStrikeSpecsForBindingTests()` (`authored_strike_checkpoint_binding_test.go:97`) lists 17 specs. About 52
  specs exist, so story-mission specs are not covered by `TestAuthoredStrikeCommonCapabilitiesUseAdapterProjection`.
- Only 15 test files iterate `Definition().Commands` through `Effects`. The other roughly 37 missions have no check that
  every declared capability name is handled. Most `*Population` defaults return `fmt.Errorf("unknown ... %q")` (about
  60 sites), and a missed name surfaces only at runtime.
- **Fix:** derive the list from `activityDefinitions`, using `def.Mission.inventorySpec != nil`. Then add one table test
  that calls `spec.Effects` for every `(Type, Name)` in `spec.Definition().Commands` with a zero snapshot and asserts it
  returns no "unknown/unsupported" error.

### Checked and consistent (no action)
- All 56 `game.*Definition` functions are referenced from bap, and all 62 scripts are embedded.
- Every `strike.quest.credit` name in the definitions has an `investment.StrikeQuestCreditByName` case, and the reverse
  also holds.
- The nightfall and heroic hash→kind tables match the installed-strike registrations.
- `ActorCohorts` declarations (6 missions) match the 6 JS `strike.actor.cohort.dead` handlers.
- Population cohort keys that are absent from the Definitions are all internal aliases (for example
  `exclusion_zone_population.go:134,145`), not unreachable configuration.

### LOW: remaining kind/catalog special-casing in generic files (beyond the known legacy bypass)
- `collectible_awards.go:57` and `mission_stats.go:140` (`isCrotasEnd()`).
- `mission_stats.go:164` (dark-within wizard).
- `mission_completion.go:142,354` (`guardian-intro`).
- `selected_account_core.go:756` (`devils-lair`).
- `offline_mission_inventory_legacy.go:140-172`.
- `missionCombatXP` (`mission_stats.go:457`).

Each should be an adapter field (`CombatXP`, `DeathPolicy`, `CollectiblePolicy`).

---

## 1. Per-mission families: one consolidated design

### Measured duplication
- **Population and cohort builders.** A shared builder already exists: `missionEncounterCommands`
  (`mission_encounter.go:18`), used by 38 files. Even so, 43 files call `missionSquadMembers` and `missionSquadCommands`
  directly (57 `missionSquadMembers` calls), re-implementing its loop. The re-implementations add per-group cleared
  zeroing (31 sites), fixed-actor attachment and role overrides. Examples:
  - `black_garden_population.go:148-190`, `gardens_spire_population.go:88-121`, `buried_city_population.go:83-114` and
    `eye_gate_lord_population.go:48-87` are the same 35-line function.
  - `fist_of_crota_population.go:75-90` and `the_wakening_population.go:120-136` are identical "one group at a time +
    `squads[].cleared`" wrappers.
  - Divergence has already crept in. `buried_city_population.go:108` assigns `definition.FixedActors = []...{}`, where
    the siblings use `append`, so a squad with two fixed actors would silently lose one. This is latent today because
    the squads are unique.
  - `black_garden_population.go:210-222` hard-codes selector and attachment pairs in an `id` switch instead of the
    table.
- **Fixed-actor tables.** There are 18 per-mission `*FixedActor` struct types with the same fields under different
  orderings and spellings (`ID/Name/Squad/Registry/Member/Combatant/Map/SquadIndex`, some with
  `Objective/Selector/Attachment`). Examples: `blackGardenFixedActor` (`black_garden_population.go:107`),
  `buriedCityFixedActor`, `gardensSpireFixedActor`, `gateLordFixedActor`, `theArchiveFixedActor` and
  `scourgeFixedActor`. The `Enabled` policy differs per mission (`true` in Black Garden; `!cleared` in Gardens/Buried
  City).
- **Door and device helpers.** 25 near-identical `bool→target 0/1` helpers fall into two shapes:
  - Family 22 with `deviceControllerMotionChannel` (9 files), e.g. `blighted_chalice.go:168`,
    `last_rites_population.go:57`, `lost_to_light.go:197`, `shield_brothers.go:139` and `sunless_cell.go:180`.
  - Family 4 with `objectDeviceMotionChannel` (16 files), e.g. `siege_of_the_warmind.go:116`, `undying_mind.go:243`,
    `nexus.go:143` and `echo_chamber.go:153`.

  There are 27 copies of `target := float32(0); if open { target = 1 }`.
- **Definitions** (`game/*_definition.go`, 56 files, 1,469 lines). Each one is an embed, a function and
  `AuthoredStrikeDefinition{...}`. 54 of the 56 hand-write the same three capabilities: `activity.stats/current`,
  `activity.complete/<Activity>` and `activity.results/<Activity>`.
- **Already known** (not re-derived): the `*Lifetime`, scene-map, `route-%d` and retire-loop duplication.
- The `*_sensor_state.go`, `*_deadline.go`, `*_doors.go` and `*_preload.go` files are mostly per-wire-family types or
  one-offs, not per-mission families. The `*_hud.go` and `*_restore.go` file families do not exist.

### Proposed shape
```go
// One declarative table per mission, consumed by shared builders.
type missionCohortTable struct {
    Catalog  string
    Cohorts  map[string]missionEncounter          // existing type; add Role int, ClearKey string
    Fixed    []missionFixedActor                  // ONE type replacing 18
    Doors    []missionDoor                         // {Registry, Name, Family(4|22), OpenWhen string}
    Triggers []missionTrigger                      // {ID, Registry, Name, Map, Reporter, EnabledWhen string}
    Clears   clearSemantics                        // PersistAcrossRetry bool
}
type missionFixedActor struct {
    ID, Squad, Name, Objective string
    Registry, Member, Combatant uint32
    Map int32; SquadIndex int; Selector, Attachment int32
    Required bool
}
func (t missionCohortTable) cohortCommands(id string, s missionProjection) ([]storySensorCommand, error)
func (t missionCohortTable) fixedCommands(id string, s missionProjection) ([]storySensorCommand, error)
func deviceDoor(registry uint32, name string, family int, open bool) storySensorCommand // replaces 25 helpers
```
- `missionProjection` is the typed state envelope from item 4. Its `EnabledWhen` and `OpenWhen` fields are keys that JS
  publishes (`state.enabledTriggers` / `state.doors`), not Go re-implementations of the phase logic.
- `authoredStrikeSpec` gains `Cohorts *missionCohortTable`. `spec.Scenes` bindings for squads, fixed actors, triggers and
  interactions are generated from that table instead of the per-mission loops (for example `black_garden.go:119-170`).
- `game`: replace the 56 definition files with `//go:embed scripts/*.js` plus one `[]missionDefinitionRow{Activity,
  Script, Commands}`. Have `AuthoredStrikeDefinition` append stats, complete and results automatically.
- Rough savings:
  - Population code: from about 7.6k lines to about 4.5k. The tables remain; the 43 builder copies and 18 struct types
    go.
  - Door and device helpers: about 250 lines.
  - Definitions: from about 1.5k lines to about 0.5k.
  - Scene-binding loops in the mission `.go` files: about 1.5k lines.

  The total is roughly 5–6k lines out of 91k, before the larger legacy literal tables from item 2 (about 10k lines).

---

## 5. Mission policy mixed with protocol encoding

- **HIGH (structural):** `story_effect_commands.go`, `guardian_effect_commands.go`, `devils_lair_effect_commands.go` and
  `devils_lair_entry_commands.go` (about 10k lines) encode mission policy as replayed wire structs with raw `UnknownXX`
  fields: 512, 481, 82 and 103 occurrences respectively. Policy (which objective activates) and encoding (lifetime
  parameter words, `0x811c9dc5` placeholders) cannot be separated, and the same lifetime struct is restated per case.
  - **Fix:** derive these through the same typed constructors that authored strikes use (`initialActivityLifetimeState`,
    `nullSensorReference`, etc.) and keep only the mission deltas.
- **MED:** `activity.go:286-300` (`restorationGhostSense`) puts wire-schema validation (`x.Schema != 0x80802021`,
  `0x80802a74`) for one mission inside the generic activity file. Move it into a restoration decoder that emits a named
  event.
- **MED:** Black Garden's door and gate logic interleaves state gating with device-channel revision encoding
  (`black_garden_population.go:254-310`: `withDeviceChannelTargets` applied twice to force revision 2, and a `Role: 2`
  world-stream override). The same pattern appears in `eye_gate_lord_population.go:79-83` (`batch[i].Role = 2` for
  map 4). Express stream role and device revision policy in the shared door and cohort table, not inline.
- **MED:** `actorVitalityData` (`crotas_end_boss.go:69-87`) maps native field indices 0, 8, 9 and 10 to JS event names,
  with validation bounds of `>15` and `>0x7fffffff`, inside a Crota file. It is the protocol→event codec for every
  strike. Move it next to `authoredStrikeSenseData` (`authored_strike_input.go:800-870`) and name the fields.
- **LOW:** `storyPublicationGuard` (`story_command_state.go:8`) is a generic publication-pipeline hook with exactly one
  implementer (`wolves_gambit_preload.go:58`). That is acceptable as an extension point, but the 307-line preload file
  is the only consumer. Document it, or fold it into the scene-load gating.
- **LOW:** `storySensorCommand` (`story_command_state.go:14-29`) mixes authored identity (`Registry`, `Name`, `Family`)
  with wire-delivery options (`DeviceTargets`, two timer fields, `SampleObjectTimer`, `PublicationGuard`,
  `RetainWorld`). Separate the "what" (policy) from "how to publish" (delivery options) so mission files cannot set
  publication internals.
