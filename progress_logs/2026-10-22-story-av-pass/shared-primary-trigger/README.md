# Shared primary-trigger admission review — October 22

Shadow Call's actual-input negative controls exposed a generic primary Family29
path that could accept an unstarted, unpublished or differently selected player,
and could use a prepared controller enable before its selected-account write
succeeded. The shared path now requires the current selected owner, settled
player/load admission and that controller's committed publication. An unrelated
pending VO write does not suppress an otherwise valid trigger. Scene
reconciliation keeps its intentionally looser constructor evidence.

The new tests use an independent original incident and the registered Shadow
runtime/projector/writer while calling the common adapter directly. They cover
current ownership, lifecycle/respawn freshness and actual failed writes. The
mission-specific Shadow wrapper has been removed; it uses this common path.

Broader validation also exposed stale test premises. Several legacy primary
fixtures omitted recipient ownership, selected activity or active transport. The
common presentation harness now uses the real selected activity hash; persistence
reopen tests must use that same hash. Spire's population inspection performs a
real refresh and resets the player getter to sequence zero, requiring fresh
feedback before the next incident. These corrections preserve the production
admission and durable identity checks. They do not alter original incident bytes.

The isolated review source began from the accepted Shadow workspace, with the
prior validated compact capture/progress fixtures and the accepted Spire source
overlaid explicitly. It is a shared integration check, not yet the final combined
39-mission tree. Initial failed runs retain their missing-fixture and stale-premise
results; they are not counted as passes. The final identical-source run passed **7,624 cases across 2,039 top-level tests**
with no source changes during the run. The frozen manifest covers 2,459 source
and fixture files. The wrapper-free Shadow/common focused cohort also passed.

The isolated legacy-behavior control removes only the new admission gate and
committed-controller lookup. The same permanent assertions then reject eight
stale/lifecycle cases and the unwritten enable; owned and unrelated-pending VO
positives still pass. The original source hash was restored exactly before the
final full run. See validation.json, legacy-behavior-control.json,
released-source-hashes.json and tested-source-manifest.json.gz. Bulk originals
remain in the pass's NAS assets under shared-primary-trigger; compact compressed
logs are retained here. No emulator was used.
