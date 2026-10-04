# Devil's Lair / checkpoint review — 2026-10-04

Read-only review of all 72 assigned files and all 14,855 lines. All current SHA-256 hashes match the assigned manifest. `missions_checkpoint-coverage.json` records per-file coverage, hashes, method and limitations. Read every handwritten source/test line and every entry in the 3,270-line effect and 1,394-line entry tables, in contiguous chunks. Followed relevant ownership, delivery, snapshot and script-command calls outside this lane. Current notes were consulted before the older October 3 review. Existing dirty source/research work was preserved.

No new Ghidra analysis or emulator run was needed for the findings below. Native facts are from the current reviewed research notes; the one new delivery-state inconsistency was reproduced with a temporary focused Go probe. Full tests/race/staticcheck were already run by the root reviewer. No production file was changed.

## CP-01 — P2, high confidence, known unresolved: checkpoint rejects valid independent phase clocks and slice-reference values

Locations: `v2/internal/bap/devils_lair_checkpoint.go:189` (coalesced phase-two admission), `:482` (reference-byte check), `:500` (generated fixed reference), `v2/internal/bap/devils_lair_checkpoint_initial_phase_test.go:103` (counter-mismatch rejection expectation).

The coalesced phase-two admission path requires the reset and slice-transition start ticks to equal. These are separate native state machines. The general reset path need not impose this equality, so this does not invalidate previously passed split-phase trials. A client that first reports otherwise valid phase-two evidence with independently sampled ticks fails the phase-one-start validation instead of entering recovery. Independently, the Goal decoder rejects every slice-reference byte except 1, and the response builder always emits 1. Native Goal references include 2 and 3, so supported reference values cannot be represented faithfully in this checkpoint flow.

Evidence is already explicit in `notes/combat-checkpoint-protocol.md:135`, `:148`, `:161`: July 28 connection 2 reset clocks 14502/14504 and 21092/21095, with reference byte 2 on the second reset. Source TODOs acknowledge these limits. This is a remaining runtime defect, not a new RE discovery. The existing counter-mismatch test perpetuates the coalesced restriction rather than checking independent native clocks.

Correction direction: retain and validate each machine's operation identity independently, carry the slice-reference byte through the checkpoint model, and use the existing typed reset/slice-transition codecs. Exercise coalesced and split observations with unequal clocks and changing valid reference values. Do not simply relax all operation-identity checks.

## CP-02 — P2, high confidence in wire/state mismatch, new: checkpoint scene publication loses its explicit door authority in retained state

Locations: `v2/internal/bap/devils_lair_checkpoint_lair.go:15`, `v2/internal/bap/devils_lair_checkpoint_session.go:624`, `:639`, `v2/internal/bap/devils_lair_scene_generation.go:245`, `v2/internal/bap/destination_sensors.go:166`.

The Lair checkpoint deliberately replaces hangar local 26 with explicit open-door authority so a guard-entry retry does not restore a constructor-only closed door. After delivering that generated scene, `flush` resets the retained scene and only remembers special variants 12/15/16/17/34 from the delivered records. It does not remember the object-family-4 door override. The general initializer does not recreate that override. A subsequent resetting snapshot therefore disagrees with the successfully published checkpoint state.

A temporary test exercised actual `devilsCheckpointSession.flush`, starting at its successful wire boundary, then `destinationSensorSnapshot(168, true)`. The checkpoint door was 414 bits, with commanded parameter `0x3f800000`; the refreshed door was only a 3-bit constructor reset. Saved source: `checkpoint-probe.go.txt`; output: `checkpoint-probe-results.txt`. The probe also compared Refinery and Blast scene refreshes. The package test was removed after execution.

Scope: this concerns a **resetting refresh/reinitialization during checkpoint recovery before guard activation republishes door authority**. Ordinary nonreset refresh with absent authority does not establish a door closure. Later guard activation publishes the open state again, so this is not proof of a permanent post-recovery blocker. No live door-close behavior was tested, and the existing hangar command's native semantics remain only partly verified. The concrete defect is that delivered checkpoint authority and retained refresh authority disagree exactly where the code says the constructor reset must be avoided.

Correction direction: generate checkpoint records and commit their typed authoritative state from the same scene policy, before deferred snapshots can flush. A behavior test should reset-refresh the scene between checkpoint stages and confirm that explicit checkpoint overrides survive. Do not add another raw door-byte special case. A Lair family-33 empty-filter encoding difference observed by the probe is **not** counted as a defect; semantic mismatch was not established.

## CP-03 — P3, high confidence, remaining runtime codec duplication

Locations: `v2/internal/bap/devils_lair_sepiks_globals.go:38`, `v2/internal/bap/devils_lair_scene_generation.go:100`; `v2/internal/bap/devils_lair_checkpoint.go:436`, `:490`, `:500`; `v2/internal/bap/devils_lair_checkpoint_scene.go:14`, `v2/internal/bap/devils_lair_objectives.go:22`, `v2/internal/bap/devils_lair_checkpoint_roster.go:83`.

`devilsLairSepiksNeutralSequence` manually emits 99 bits, including the sentinel patterns `0x7fffffff`, `0x811c9dc5`, and `0x7fff`. The scene initializer already represents the same neutral state as `SequenceSensorState{StartTick: -1, Marker: 255, Source: nullSensorReference()}`. Both participate in runtime generation. The former should validate its sensor definition then serialize the existing typed state.

Checkpoint Load, Extra/reset, and Goal/slice-transition records likewise retain bespoke field-by-field writers/parsers even though `MembershipLoadState`, `WorldResetState`, and `WorldSliceTransitionState` now represent them. The fixed-reference defect in CP-01 is a concrete example of drift between these representations. Scene index/hash/name bindings also occur in the checkpoint policy, objective bindings, and checkpoint roster switch. Separate encounter policy is appropriate; repeating scene identity is unnecessary.

Correction direction: share typed codecs and the scene identity lookup while keeping checkpoint orchestration and encounter decisions explicit. No large runtime byte-array literal or runtime capture-file dependency was found in this lane; these are smaller unstructured bitstream and metadata duplications.

## CP-04 — P3, high confidence, test-only shadow implementations remain in production source

Locations and alternate live paths:

- `v2/internal/bap/devils_lair_sepiks_initialization.go:108` (`devilsLairSepiksEncounterEffect` and associated holder/filter encoders), versus `v2/internal/bap/devils_lair_projection.go:107` live guard/boss commands.
- `v2/internal/bap/devils_lair_sepiks_reinforcements.go:25`, versus `v2/internal/bap/devils_lair_projection.go:133` live reinforcement commands.
- `v2/internal/bap/devils_lair_blast_door.go:35` (`buildDevilsBlastDoor` and its wrapper), versus the live projection's typed door command and entry table.
- `v2/internal/bap/devils_lair_results.go:10`, versus `v2/internal/bap/devils_lair_projection.go:20` live results projection.
- `v2/internal/bap/devils_lair_waypoints.go:38` bespoke 2481-bit waypoint writer, versus the typed `PlayerObjectiveState` used by live projection.

Call-site review finds these older alternative builders are exercised by tests, not by serving delivery. They therefore neither demonstrate live behavior nor keep the live implementation aligned automatically. They are not runtime vulnerabilities and should not be described as runtime replay. Their maintenance cost and apparent test coverage are misleading: changes can pass the old builder's tests while affecting the separate live implementation.

Correction direction: test the live typed projection against independent fixtures; remove redundant builders or move genuinely useful independent fixture tooling into `_test.go`/offline tooling. `devils_lair_projection_actor.go` is also a test-only bespoke fixture decoder; independent decoding can be useful, so its mere test-only reachability does not justify deletion. Similarly, current late-phase/objective wrappers already share `devilsLairLateCommands` and are used by checkpoints: they are not duplicate encounter-policy implementations.

## Known production/research boundaries, not newly established defects

- `v2/internal/bap/devils_lair_checkpoint_hooks.go:9` rejects checkpoint recovery whenever `SharedTower` is enabled, and the checkpoint session is scoped to the current live activity. This is an explicit isolated-solo recovery feature, not party wipe/restart persistence support. Current notes distinguish free-respawn and countdown lifecycle behavior; do not reinterpret this as a new unexplained workaround.
- `v2/internal/bap/devils_lair_checkpoint_lair.go:5` reconstructs a guard-entry checkpoint rather than a demonstrated retail checkpoint location. Native checkpoint placement and party behavior are not established by passing this reconstruction.
- `v2/internal/bap/devils_lair_sepiks_initialization.go:8` documents incomplete Sepiks encounter behavior (teleport/dropship/sweeper/Shank/anti-cheese paths). Current policy and initialization are a bounded supported subset. The JavaScript mission-policy lane should assess its live phase/timing/health triggers separately.
- `v2/internal/bap/devils_lair_objectives.go:160` recognizes the Lair console incident using class/length and a subject key at a fixed bit offset, with owned-subject, scene epoch and console-sense guards. The full event semantics/target are not structurally recovered here. This is an existing incident-decoding gap, not evidence that arbitrary clients can complete the encounter through any matching byte string.
- Blast and hangar door triplets are typed; unknown fields are explicitly named. Blast has limited live validation and hangar remains a candidate without an isolated native confirmation. Those caveats must survive cleanup. Their existence alone is not a reason to invent field names or call the typed states opaque payloads.
- The two large command tables are structured `MissionCommand`/sensor-state data, not giant replay byte arrays. Repeated neutral waypoint/objective values could be compacted through existing helpers, but package-authored constants and structured unknowns are legitimate. Tests' independent captured byte fixtures are not production replay dependencies.

## Validation and limits

Focused probe: `go test ./v2/internal/bap -run '^TestReview1004CheckpointRetainedScene$' -count=1 -v` passed while recording the expected state inconsistency. It begins at the post-write delivery boundary; it does not simulate TCP, prove a client door animation, or independently reproduce every retry scheduling interleaving. This is sufficient for the specific retained-core mismatch, not a broad dynamic failure claim.

All assigned lines were reviewed. No additional exploratory RE or emulator driving was performed. Existing sources and current notes supplied the reference/clock proof; every static table entry was read, but each package-derived numeric constant was not independently reverse engineered again. No source/test edits remain from this lane; only ignored review artifacts were written.
