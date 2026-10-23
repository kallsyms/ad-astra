# Iron Line candidate

This is a provisional event-gated model, not recovered retail activation logic. `hypotheses.json` was written before source edits. The narrow experiment separates the spatially distinct miniboss cohort from the rock-passage reinforcement cohort, using existing earned F1 quota-clear receipts as the release event.

## Evidence and uncertainty

The supplied video A frames show platform/pipe contacts around 590–600 seconds, followed by rock-passage contacts around 627–642 seconds. The ramp and elevated landing in P1/P2 and the rock enclosure and flared pillar in Q1/Q2 support the supplied P/Q associations. These are landmark comparisons, not registered source cameras. Frame 568 already contains combat; the apparent opening defeats around 577–579 are reported by scope.md but are not themselves supplied frames. Neither a sampled disappearance nor visibility proves full clearance or spawn time.

`native-brief.json` places wave-2 regions near (37, -165, 63), wave-3 regions near (111, -85, 59), and miniboss/backup points near (39, -87, 62). This establishes separate authored candidate areas. It does not establish release order, quotas, or mandatory simultaneous backup participation. The miniboss segment is absent from the supplied video frames. Delaying its release until both wave-3 squads clear is therefore a low-confidence, falsifiable hypothesis. Concurrent activation, partial-clear release, passage activation and native scheduling remain alternatives. The footage does not justify choosing between them conclusively.

Door component bindings and nearby placements were inspected alongside `door-proximity.json`. Native proximity behavior is independent evidence about local device requests; the authored hold value is not a measured mission delay. Unresolved initialization choices and unknown native words were not assigned new meanings. Door appearance was not used as an activation predicate.

## Source changes

- `v2/internal/game/scripts/gardens_spire.js`: retain the existing wave-1 and wave-2 gates. Entering ambush-3 initially requests its two wave-3 squads. Early miniboss/backup feedback is ignored until both wave-3 clear receipts exist. The second earned wave-3 clear forces projection of `ambush-miniboss` within the existing ambush-3 phase. All five existing ambush-3 clear requirements still gate the Ghost interaction. Restoration selects the correct cohort from durable clearedGroups receipts, without a new timer or persisted subphase flag.
- `v2/internal/bap/gardens_spire_population.go`: move the three miniboss groups into `ambush-miniboss` and include it in cohort enumeration so production F1 bindings still cover every squad. Existing selectors, attachments, member demand vectors and fixed actors are retained. The counts remain inherited reconstruction policy; they are not inferred from placement or template counts. Physical commands and other encounters are unchanged.
- `v2/internal/game/gardens_spire_definition.go`: authorize the new encounter command.

Keeping phase `ambush-3` preserves compatibility with the checkpoint phase whitelist in the read-only adapter. Checkpoint retry and observation restart continue through the existing shared helpers. No shared helper, prior interaction gate, actor lifecycle, or non-Iron-Line encounter was edited.

## Expected observations

At the earned wave-2 cutoff, clearing both wave-2 squads still requests wave-3 demand. That request now contains only sq_wave_3_a [2,2] and sq_wave_3_b [1,2,2]. It no longer requests miniboss demand concurrently. After both wave-3 squads earn full quota consumption, the new command requests sq_miniboss [1], sq_miniboss_backup [1,1] and sq_miniboss_backup2 [1,1,1]. Those vectors are unchanged from the baseline policy.

One wave-3 clear alone does not release the miniboss. The gate remains unavailable until the existing miniboss and backup clear requirements are also met. Restoration before the pair clears reprojects wave-3, with already cleared groups zeroed by the existing projector; restoration afterward reprojects only the remaining miniboss cohort. Native consumption retirement remains the shared helper's responsibility. F5 behavior should retain the same selectors and attachments per squad, with the miniboss cohort requested later. No navigation, transport or local door behavior is claimed.

## Validation and coordinator tests

Local checks passed: Node syntax check of the mission JS; gofmt inspection of both edited Go files; JSON parsing; static cross-file checks of cohort membership, binding enumeration, command capability, restoration selection and feedback gating. Go compilation and mission execution were not attempted in this partial tree. Static checks cannot establish actual F1/F5 serialization or production replay correctness.

The coordinator should replay original feedback through the actual VM and production projection, checking:

1. Earned wave-2 completion requests only the two wave-3 squads; unfinished wave-2 demand does not advance. No new command precedes the existing prior gates.
2. Partial consumption, stale sequence/generation/epoch, duplicates and early miniboss feedback do not release or clear the delayed cohort. Keep shared quota validation intact.
3. Either ordering of the two valid wave-3 clears releases the miniboss cohort once, within phase ambush-3. Inspect both F1 demand and F5 selector/attachment projection.
4. Each of the three miniboss clear requirements remains necessary for the gate interaction. Original feedback establishing miniboss activity before wave-3 clearance would disconfirm this candidate's release rule, rather than justify relaxing validation.
5. Checkpoint retry and observation restart before, between and after the wave-3 clear receipts restore remaining demand without reintroducing earned clears or losing the release. Production retirement should zero the cleared wave-3 demand before/alongside the new projection.
6. Other encounters and physical projection remain unchanged for equivalent snapshots. Actor-based opening gates and later Primus behavior are preserved but outside the covered replay.

The covered F1/F5 replay cannot validate trigger volumes, native timers, actors, transport leases, proximity devices or navigation. Those missing capabilities must be reported if an alternative release rule requires them. No absolute video times, capture/frame identifiers, special evaluator branches or guessed delay constants enter the executable policy.
