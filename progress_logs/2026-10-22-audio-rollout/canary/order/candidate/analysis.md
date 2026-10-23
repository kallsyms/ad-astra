Garden’s Spire ordered-outbox correction

Changed only v2/internal/game/scripts/gardens_spire.js:158-159: after earning wakeScanned at line157, choose("primus", "primus", "primus") now precedes common.presentation(ctx, eyeScanCue). This publishes the ordinary encounter projection/music before durable one-shot voice intent. The state-derived music restoration predicate and mask3 remain unchanged at v2/internal/bap/gardens_spire.go:334-343; narrative deduplication, independent late voice activation/clock handling and gameplay remain intact. No timer or delay was added. The other three allowlisted mission sources, tooling, tests and evidence were not edited.

Before: `python3 evaluate_candidate.py --out runs/before` exited1. build.log shows both driver/restoration suites passing, then TestVenusMarsRetailSpireWakeRetainsMusicAgeBeforeVoice failing at venus_mars_retail_presentation_test.go:276: voice index30, StartTick10251, arguments[] occupied the expected music boundary. The failed broker produced no receipt.

After: `python3 evaluate_candidate.py --out runs/after` exited0. receipt.json records24/24 checks (21 driver +3 restoration), no failures; build.log separately records the original-capture selected-writer regression PASS. Only the authorized broker performed the remote build.

Exact retail anchors in evidence/retail-wake-segment.json:177 and :241 are s0:c24:f59857:i1138:o343387:r2 (3d68033c:5:1, marker0, mask1→3 retaining start_tick7652) and s0:c24:f59866:i1141:o344514:r0 (3d68033c:5:30, fresh marker0, start_tick7938). Their distinct activation clocks remain independent; their packet separation supplies no server timer.

Limits: bounded replay/projector checks do not establish whole-mission retail parity, native eligibility, audible onset/playback, playlist continuity or cold-client playback age. The earlier mask1 producer remains unresolved. Existing audio feedback remains5 compatible controller findings,2 unknown-coverage and251 unscored identity findings; this repair makes no new cue or acoustic timing claim.
