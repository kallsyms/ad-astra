# World / selected-account exhaustive review — 2026-10-04

Coverage: every handwritten line in all 153 assigned production/test files (30,421 lines), including offlineaudit tests. SHA evidence is in `world-coverage.json`; every file matches the assignment manifest. No source fixes. Four bounded probes passed as demonstrations of the defects below; their source is `world-probes.go.txt`, output is `world-probe-results.txt`, and the temporary live Go test was removed. Existing full-suite/staticcheck/race validation was supplied by the orchestrator and was not repeated. No emulator or additional binary RE was performed.

## W-01 — P2 / high confidence / new: solo Tower stores arbitrary unowned sensor identities

Locations: `v2/internal/bap/tower_core_sensors.go:90`, `:114`, `:127`, `:134`.

The normal Tower feedback handler builds an authored sensor lookup but does not require a record to exist in it. Only player records in the exact Tower player registry receive the slot check; a supported family with any other registry bypasses that check and is retained unconditionally in `core.Senses`. The map has no bound other than connection lifetime. The real selected-account handler probe issued a valid lease/admission, established the published state, and sent 128 structurally valid C06 player reports with distinct unknown registry hashes. All returned handled/success and retained 128 entries. No corresponding scene sensors exist.

Impact: an authenticated Tower client can grow retained memory with arbitrary sensor identities for its whole admission. This also makes Tower ownership validation inconsistent with destination feedback. A mixed batch can mutate its valid prefix before a later player ownership error, because validation and mutation are interleaved.

Fix direction: validate the complete batch against the admitted scene/global sensor roster and permitted player slots before mutation, using the same ownership boundary as destinations. Preserve legitimately supported families; a hard map cap is not a substitute for ownership validation. This is the ordinary solo/default Tower route; managed shared Tower consumes C06 elsewhere.

## W-02 — P2 / high confidence / new: public peer descriptor cache retains unlimited reference history

Locations: `v2/internal/bap/public_world_peers.go:16`, `:55`, `:69`, `:84`; admission validation in `v2/internal/bap/public_world_membership.go`.

`publicPeerSelection.References` is keyed by the entire `bubbleReference` and retains every received descriptor until the selection generation changes. Replacing Current/Requested does not retire superseded keys. Normal live-service validation does not bound those changing reference tuples.

Proof: through `handleSelectedAccountCore`, 128 valid C15 updates for the same authored public scene index 56, the same live auxiliary service owner, and a valid JoinDescriptor, differing only in the reference hash, all passed admission and retained 128 map entries. This is a reachable authenticated handler path, not an isolated helper invoked with invalid ownership. No load/stress benchmark was attempted.

Impact: memory grows with reference history even though the live world needs only bounded Current/Requested/in-flight ownership state. Normal reconnect/traversal histories also accumulate until relaunch. This is distinct from the orchestrator's resource-child history finding.

Fix direction: retain descriptors by explicit live reference/lease lifetime, including staged targets and overlapping sources, and evict retired tuples. Do not assume every dynamic reference hash must equal an authored scene hash; the defect is unbounded lifetime, not a proven hash-domain restriction.

## W-03 — P2 / high confidence / new site of duplicate decoding drift: shared Tower drops valid player arrays/batches

Locations: `v2/internal/bap/tower_players.go:169`, `:185`, especially length gates at `:170`/`:186` and fixed-bit empty-array gates at `:194`; caller `v2/internal/bap/tower_shared_state.go:203` and silent handling at `:860`.

The shared room uses a bespoke decoder restricted to exactly 43 bytes, one player record, zero adjustments, and zero object tokens. The common typed PlayerSensorState/DecodeStorySense codecs already support those arrays and multi-record C06 batches. A failed room decoder returns no observation, and the shared dispatcher subsequently consumes C06 without an error or common-decoder fallback.

Proof: the same typed C06 producer generated a baseline 43-byte single player, a valid 51-byte player with one adjustment, and an 84-byte two-player batch. DecodeStorySense accepted all three; shared room observePlayerSense accepted only the baseline. The host was authorized for both connected slots. This establishes structural rejection; no new capture was used to assert frequency of those variants in multiplayer.

Impact: legitimate player readiness/content/level observations can silently disappear when variable state or batching changes. Shared Tower behavior differs from ordinary Tower/destinations. This parallels the story lane's Guardian mixed-C06 issue but is a separate active implementation.

Fix direction: decode the complete C06 using the shared codec, then atomically authorize records by sender/host and occupied slot, retain per-record sequence semantics, and publish only changed player authority. Remove fixed offsets and whole-body size assumptions.

## W-04 — P2 / high confidence for state/packet omission / new: managed shared Tower does not reconcile a new crossing scene

Locations: `v2/internal/bap/tower_shared_state.go:776-801`, `:810-818`, `:839-849`; dispatch precedence `v2/internal/bap/server.go:1536`; working solo handoff logic `v2/internal/bap/bubble.go:493-532`.

Once a room is managed (including one surviving host after guests leave), its C15 path copies existing Members and changes only their participant masks. It never inserts a newly referenced scene. For the world host, `needsScene` is always false and `towerBubble.current` is never updated. For an already-active guest, a new Current also fails the `!b.active` scene gate. The handled result bypasses the generated solo core/handoff route entirely.

Proof: a loaded, managed room with a Plaza24 member received Requested16 and then Current16 through handleSharedTower. Both updates succeeded and emitted one membership row each, but neither membership included Hangar16 and neither emitted a sensor snapshot. This uses an authored Tower scene and the supported managed-survivor state. Source inspection separately shows that a host refresh still selects its old `towerBubble.current` (Plaza24).

Required behavior is grounded in the existing generated solo handoff: the new scene enters membership reconciliation and its destination-local sensors are generated after ownership/purge ordering. Existing `bubble_test.go`/`tower_transition_order_test.go` independently cover that single-player contract; shared lifecycle tests cover initial guest admission, not a later scene change. The probe does not emulate the whole C20/purge sequence or prove a particular visible hang/disconnect, and this finding must not be presented as such. The confirmed defects are omitted destination membership, absent shared-path scene publication, and stale host refresh selection.

Fix direction: make room-level scene membership reconciliation and per-client sensor-manager transitions share the generated handoff implementation, with explicit multiple-player reference counts and ownership/purge ordering. A new Current must be compared with the prior Current rather than only the initial `active` boolean.

## Remaining consolidation / cleanup opportunities (P3)

- `sensor_records.go` implements an additional S05 header/framed-record traversal instead of parsing through `parseSensorInitializationRecords` and serializing through the shared stream codec. Its ownership-free contract is explicit and tested, so changing accepted inputs is not automatically desired; consolidate framing while preserving that contract.
- `bubble_sensor_map.go:67` and `tower_recovery.go:156` independently hand-write sensor ownership headers despite typed ownership/header structures. `tower_recovery.go:127` also duplicates entity-purge framing already handled by the typed purge codec. These are small field-by-field encoders, not enormous captured payload literals.
- `peer_publication.go:326` contains an empty `if err == nil {}` leftover. Some comments still say opaque ownership or solo replay after the implementation moved to typed generation. These are cleanup, not behavioral defects.
- `bubble.go:481-485` still drops a standalone state4 C15 on the assumption that reference traffic immediately follows and retail coalesces it. This is a trial-specific policy assumption worth replacing with explicit retained/coalesced state; no additional failure was established in this review, so it is not counted among the four confirmed defects.

No large opaque production byte-array payload was found in this lane. Test fixture bytes and explicit typed unknown fields were not treated as production defects. Existing tests mostly check meaningful capture contracts, ownership, lifetime, partial-write/retry, and replacement behavior; offlineaudit inventory tests are clearly marked diagnostics. No blanket test deletion is recommended from this pass.

## Cross-lane boundaries

The checkpoint lane owns the Hangar26 retained-door reset and independent tick/reference-byte findings. The story lane owns mission-adapter C06 header rejection, Guardian mixed-batch rejection, solo-strike checkpoint disabling under SharedTower, and completion-timer replacement limitations. The final BAP-core reviewer owns socket/queue stalled-subscriber lifecycle (the shared Tower C06 fanout at tower_shared_state.go:164 and :221-225 holds room events across subscriber publication). Those are not recounted as separate findings here.
