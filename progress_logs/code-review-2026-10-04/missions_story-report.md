# Story missions, combat and game-runtime review — 2026-10-04

Read-only review of all 171 files / 30,762 manifest-counted lines in `missions_story-coverage.json`, including all 85 test files. `missions_story-coverage.json` records per-file hashes, methods and limits. Handwritten production and test source was read in full. The three large declarative tables received a **full-entry structural audit**, rather than a claim of independently re-REing every literal: all 120 effect cases, five Guardian scene cases and the cinematic phase entry were invoked, every one of their 612 command entries was resolved against authored sensor names and every typed state was serialized successfully. All JSON fixture entries were parsed and inspected; both binary fixtures were completely decoded. No production or persistent test changes remain.

Current combat/checkpoint, workaround and mission notes informed the review before the previous October 3 review. Findings below distinguish new defects, already documented research gaps and genuinely unsupported features. Existing research-backed names/comments were preserved. No new Ghidra analysis or emulator run was performed.

## ST-01 — P2, high confidence, new: three mission adapters silently drop valid nonzero C06 headers

Locations: `v2/internal/bap/restoration_mission.go:89`, `v2/internal/bap/dark_within_objectives.go:42`, `v2/internal/bap/warmind_objectives.go:70`; compare the complete native header handling in `v2/internal/bap/story_decode.go` and `v2/internal/bap/strike_sense_test.go`.

Each adapter successfully decodes a sensed stream and then discards the entire stream unless `Prefix == 0`. The shared decoder accepts the native Boolean + arbitrary manager-byte + required-zero header, including 2, 512, etc. Native nonzero values are independently exercised by Guardian/strike fixtures; they are not malformed padding. There is no corresponding mission-policy meaning established for requiring zero.

Trigger: an otherwise valid, owned mission observation arrives with a legal nonzero header. Impact: Ghost interaction evidence, Warmind squad progression/array destruction, or other recognized observations never reach the mission runtime, potentially leaving the objective stuck. The issue is downstream of structural decoding; ownership checks should remain intact.

One-off probe rebased **only** the ten header bits of the existing native Warmind array-destruction input. Prefixes 0, 2 and 512 all decoded into the same one-record body; `warmindObjectiveInput` dispatched the event only for 0. Probe source/output are `story-review-probe.go.txt` / `story-review-probe-output.txt` in this review directory. Its custom runtime handler isolates event admission from unrelated reward delivery; it is not an in-game reproduction.

Fix direction: consume the already validated structured stream without a zero-only filter. If the manager byte becomes an operation-identity check, model that meaning explicitly rather than treating all nonzero values as invalid.

## ST-02 — P2, high confidence, new: Guardian's second object parser depends on packet grouping and optional-field shape

Locations: `v2/internal/bap/guardian_object.go:11`–36; live use `v2/internal/bap/guardian.go:230`.

The generic C06 parser supports linked mixed-record batches and sparse fields, but the special object parser requires exactly one `fc0e45a3:2:91` record, a particular optional-field presence pattern, and only header 0 or 512. It explicitly requires the next-record bit to be absent. Thus a legitimate object update ceases to trigger `encounter-object-response` merely because another dirty controller is coalesced into the same native batch (or the legal manager byte changes).

One-off probe joined the captured object record with a second complete family-2 record at index87. `DecodeStorySense` accepted both records; the special parser rejected the stream. A single unchanged object record with prefix2 was also generically valid and specially rejected. The exact index91 identity/field1 code were preserved. Generic catalog ownership still needs to be enforced by the caller; this probe demonstrates the framing defect, not a bypass of ownership.

Fix direction: select the typed family-2 observation from the shared decoded records and evaluate only semantically required fields. Remove the duplicate wire parser. The generated response should not depend on native dirty-batch boundaries.

## ST-03 — P2, high confidence, configuration-dependent: shared-Tower setting disables genuinely solo strike recovery

Locations: `v2/internal/bap/devils_lair_checkpoint_hooks.go:9`, `v2/internal/bap/matchmaking.go:80`–93 and `:185`; deployment `deploy/vm/compose.yml:83`, `:124`.

`devilsCheckpointSolo` returns false on `server.SharedTower` before examining the actual strike participants. The current matchmaker creates a fresh group with exactly the searching session for every strike selection; it does not put unrelated accounts into a common strike group. The same function already verifies the one-member participant list and current primary owner. Both normal VM game services nevertheless enable `-shared-tower`, so their isolated one-player Devil's Lair instances never arm this implemented checkpoint lifecycle.

This tightens the checkpoint lane's previously noted scope gap: SharedTower is not a truthful proxy for multiplayer strike ownership in the current implementation. The effect is a normal configuration disabling solo wipe/reload recovery, not evidence that the implementation supports party wipes.

Fix direction: gate on the actual activity/strike ownership and participant facts (including independent checks for public-world isolation if needed), rather than the server-wide Tower feature flag. Keep unsupported party recovery rejected explicitly.

## ST-04 — P2, high confidence in code behavior, new consistency gap: Warmind infiltration clears lack the death guards used elsewhere

Locations: `v2/internal/game/scripts/warmind.js:11`–36 versus `:96`–108 and `:125`–142; adapters `v2/internal/bap/warmind_piperoom.go` and `warmind_pipe_encounters.go`.

The combat handler suspends only `defend_wave_*` squads. During `infiltrate_skywatch`, neither `pipeRoom.active` nor the `pipeEncounters.squads[*].present` witnesses is interrupted or invalidated by an owned death. Consequently an admitted sequence of active4 → death → clear2 opens the pipe-room door, and present3/4 for both room02 squads → death → clear2 emits the reinforcement. Their adapters verify role/phase/sequence but do not add a liveness guard.

The general native danger is independently established by the Guardian/Restoration/defense cleanup fixtures: teardown can produce active and clear observations after death. Those handlers already prevent cleanup from being awarded as progress. This review establishes the missing guards by complete source tracing; it **does not claim a newly captured Warmind infiltration death reproduction**. Retail pipe predicates remain inferred and may ultimately use stronger observations.

Fix direction: share the existing interruption/watermark behavior for these encounter witnesses, preserving genuinely earned pre-death clears, and verify with a relevant native death sequence before claiming retail parity. Monitor-triggered initial activation also needs explicit death/lifetime policy rather than inheriting live status accidentally.

## ST-05 — P2, high confidence, known and still live: first-weapon legacy lookup can select Fatebringer

Location: `v2/internal/bap/guardian.go:117`–131.

The legacy `60000019d4579372` lookup still accepts account/character ownership alone before replacing the generated Khvostov grant key. The current TODO and `notes/server-workaround-research.md` explicitly document that the showcase seed uses this same key for Fatebringer. The branch does not verify item definition or grant provenance. This is the already reproduced identity collision, not a new issue or an objection to every deterministic runtime key.

Fix direction: migrate only a matching legacy Khvostov grant with trusted provenance, otherwise use the independently generated grant identity. Keep grant idempotence and atomic inventory/equip handling.

Related delivery concern, **not independently fault-injected here**: lines137–158 log missing/failed investment delivery and still set `guardian-weapon-granted` and send `weapon-acquired`. A later repeated cue is then ignored. This deserves a receipt-bound retry path; the inventory/transport lane should check whether every possible delivery error necessarily terminates the whole launch before assigning separate severity.

## ST-06 — P2 completion limitation, high confidence, explicitly documented: results countdown does not survive a replacement primary

Locations: `v2/internal/bap/mission_completion.go:316`, `:327`–355; ordinary generated-stream replacement is supported by `story_generation.go` and `story_delivery.go`.

The only production scheduling call is successful mission completion. The callback captures the current primary/context; when that primary closes or is replaced before the deadline it clears `resultsScheduled` and returns. The completion command has already been durably drained. No attach/recovery path calls this scheduler again, and ordinary heartbeat/outbox drains do not recreate the completed command. The recovered mission can therefore retain its completed phase/countdown without the later `mission.countdown.elapsed` transition or results publication.

This is an **explicit same-session restriction** in the current comment/tests, not a newly discovered unsupported party exploit. It conflicts with treating the rest of generated stream replacement as full completion recovery. Server restart recovery is a larger separate limitation: new selections mint random instance IDs; game-runtime reopen tests do not establish that reconnects rediscover the old activity.

Fix direction: own the deadline in the activity's durable completion state and re-arm it against a newly admitted owner after replacement, preserving the stable results event ID. Do not permit a retired activity's old timer to mutate a later launch. No extra live or fault-injection proof was performed for this documented path.

## ST-07 — P3, high confidence: duplicate helpers and test-only shadow initialization remain

- `v2/internal/bap/restoration_scene.go:10` is a complete alternative Dock initialization builder used only by tests in `restoration_mission_test.go:180`–230. Live generated scene admission uses the general story initializer. Its comment still says capture-backed private admission is the baseline. Remove the dead alternative or keep any useful independent fixture decoder as test/offline tooling; test the serving scene initializer instead.
- `v2/internal/bap/guardian.go:245` (`guardianAuthorityPrefix`) is another test-only wrapper; current runtime authority handling goes elsewhere. The tests at `guardian_test.go:193` and following exercise that wrapper, not Guardian's current live ingress.
- `guardianWaypoints` (`guardian_effect_commands.go:2213`) and `storyObjectiveWaypoints` (`story_effect_commands.go:3303`) both build the same neutral ten-waypoint array then copy active entries. The latter already uses `emptyObjectiveWaypoints`; share one constructor. These are ordinary duplicates, with no present behavioral mismatch established.
- Restoration's interruption/state logic in `scripts/restoration.js:60`–116 manually duplicates the state/witness preservation implemented in `scripts/mission_common.js` and used by Guardian/Warmind/Devil's Lair. The differences in event naming and phase/group binding are real policy; the underlying death/reset/sequence bookkeeping should be shared where equivalent. ST-04 shows why complete encounter-policy coverage matters when maintaining these in multiple forms.

This is distinct from checkpoint report CP-04's separate shadow strike builders.

## ST-08 — P3, high confidence: several apparent projection tests assert captured data without exercising generation

Examples: `restoration_mission_test.go:238` / `:294`, `warmind_pipe_encounters_test.go:172`, `warmind_piperoom_test.go:74`, and `story_test.go`'s `TestStoryProjectionCaptureAvailable`.

These tests read independent capture rows, inspect their keys/bit fields, or check the test-only row catalog. Some are useful protocol evidence, but they cannot fail when the corresponding production `storyEffectCommands` entry stops closing an interaction/opening a door/spawning reinforcement: the generator is never called. Similarly the unused Dock builder's tests do not cover serving initialization. This is a coverage/maintenance problem, not a recommendation to delete independent decoder fixtures or the many valuable behavior/retry tests.

Fix direction: compare the actual serving command/projection with independently interpreted fixtures or meaningful state invariants; move pure capture archaeology into offline analysis if it no longer verifies a production contract. Keep the substantial atomicity, lifetime, idempotence, partial-write and death-cleanup tests.

## Existing research/production boundaries to retain honestly

- `mission_stats.go:28`/`:81` still classifies combat and respawn using tags, fixed extents and raw offsets; `:123` verifies the incident subject, rather than the recovered first/second actor ownership semantics. Current notes establish schemas80803021/80803023/80800c56 and attacker/victim evidence but leave producer bindings/other semantics incomplete. This remains an important structured-decoding gap, not fresh proof that an arbitrary client can claim another player's kills.
- Restoration/Warmind interaction adapters likewise recognize tags2934/2805 and fixed payload lengths; Dark Within's adapter lacks their same subject check. Phase and sensor correlation exist, but complete incident/target decoding remains unrecovered. Do not discard those checks while consolidating.
- Restoration's 28/30/36-second scan stages, Warmind's 9/10/11-second releases and the common 30-second results countdown remain explicit reconstructed wall-time policy. Walker arrival's seven ordered scalar gates, Warmind pipe-room predicates, the strict Sepiks4→2 witness and strike encounter overlap/health thresholds are still reconstruction boundaries. Comments correctly distinguish these from recovered retail predicates.
- `v2/internal/game/devils_lair_contract.md` has stale completion/recovery claims: its ending still says Lair checkpoint recovery is unsupported despite current Lair checkpoint code, and earlier text says there is no full live completion proof. Reconcile it with current notes and acceptance evidence; do not use it to override later measured behavior.
- No large opaque production byte-array payload or runtime capture-file read was found in the assigned lane. Large effect tables are typed sensor states; named unknown members are legitimate. Their package-derived constants were structurally audited, not independently re-RE'd here. Their bulk alone is not a replay defect.
- The old script-hash pinning finding is **already fixed**: current runtime deployment upgrades compatible source while preserving durable state/outbox/event receipts, with a behavior test. Do not re-report it.

## Validation and evidence limits

One temporary package probe ran `go test ./v2/internal/bap -run '^TestReview(StoryPrefix|GuardianMixedObject|AllStoryTableEntries)$' -count=1 -v`; final run passed while logging the expected behavioral discrepancies. Full-entry table audit: 126 command sets / 612 entries / zero name-resolution or serialization errors. Binary fixture decode: 76 records from 1,289 bytes; one record from17 bytes. The temporary package test was removed; its source and output remain beside this report. An initial probe harness wrote runtime state during binding and failed; it was corrected to initialize through a dispatched setup event before producing the saved final evidence.

All assigned tests were read, rather than delegated away or skipped. Root has already run full Go/default-SQLite tests, race and staticcheck. This lane did not repeat those suites. Concrete input probes establish static admission behavior; they do not claim native hardware transmission of the synthetic mixed batch, dynamic door animation, or an in-game failure for every candidate. Checkpoint CP-01/02/04 were not duplicated as new findings.
