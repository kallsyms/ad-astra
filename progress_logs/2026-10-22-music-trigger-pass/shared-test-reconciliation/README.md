2026-10-22 — shared checkpoint/presentation test reconciliation

The coordinator's full Go run exposed assertions written before retained music
refreshes and finite-intro retirement. The exact frozen production source
reproduced three failing test groups and eleven failing subcases in
[before.log.gz](before.log.gz). Inspection found no gameplay change behind
these failures. Only these two assigned test files were changed:

- `v2/internal/game/strike_checkpoint_wipe_test.go`
- `v2/internal/game/strike_presentation_test.go`

The checkpoint tests now require an unchanged prior outbox and the exact ordered
new effects for each affected strike/event. These are named music refreshes and,
where already supported, the existing `strike.carry.changed` authorization
refresh. Every other command field is zero except runtime identity/time. The
former population-count heuristic no longer treats arbitrary non-population
commands as acceptable. There is no music-prefix filter.

All other state still compares in full. Three finite-presentation transitions
are explicitly checked on accepted interruption: SABER `musicIntroActive`
true→false, Echo absent `musicIntroRetired`→true, and Sunless `musicMode`
arrival→stop. Cancellation cannot revive those finite intros. Foreign
cancellation additionally requires identical state and outbox. Existing
duplicate-wipe, stale-epoch, active download/carry, live-wall/window and variant
checks remain. Will's arrival tail is exactly arrival→music-state, preserving
mandatory setup before narration.

The isolated scratch is
`a3950x:/tmp/d1-music-trigger-review-shared-tests-20261022/source`, copied from
the coordinator's frozen integration tree. No frozen integration files were
mutated. The first strict update correctly exposed older carry-authorization
refreshes that the original count excluded; [after.log.gz](after.log.gz)
preserves that intermediate result. Those effects are now explicit expectations,
not a general exception.

[Final focused output](final-owned-files.log.gz) passes all seven top-level
tests and 49 subtests from both owned files (56 total), using:

```
go test ./v2/internal/game -run 'TestStrikeDeathUsesQualifiedCheckpointWipe|TestStrikeCancellationPreservesActiveMechanics|TestDevilsLairCancellationPreservesRealPopulationWitnesses|TestOrdinaryStrikeArrival|TestOrdinaryStrikeLegacyEarnedSnapshotDoesNotInventArrival|TestOrdinaryStrikeEarnedRestorationDoesNotReplayHistoricalAnnouncements' -count=1 -v
```

`gofmt` and scoped `git diff --check` pass. Local and tested remote hashes match:
checkpoint `df980607626e4ebdbe6c6d1da346cd5d3a7832ba072275d7f26caf67fcff4b24`;
presentation `6c610c7e1148eb54363a100ede62ca485c5a9d8d19a164f6a95c01e7588799b2`.
The two `.before.gz` files preserve the exact assignment-time source, including
preexisting shared test changes; they are the comparison baseline, not git HEAD.
The earlier [F11 review](../independent-f11-review.md) remains separate. The
coordinator owns final exact-tree broad validation. No production edit, RPCS3,
commit or push was performed in this reconciliation.
