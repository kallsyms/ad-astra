# Iron Line round 2

`hypotheses.json` was written before source edits. This revision uses supplied capture feedback to repair ordinary-retail demand, retaining the prior provisional event-gated release. It does not recover native activation logic or establish a kill predicate.

## Changes and their sources

Only two of the three permitted source files needed changes:

- `v2/internal/bap/gardens_spire_population.go`: change `sq_wave_2_b` from `[1,2]` to `[1,3]` and `sq_wave_3_b` from `[1,2,2]` to `[1,1,2]`. These exact corrections come from `feedback.json.requests`: they are **capture-informed, not video-derived**. The other four supplied request vectors already match and remain unchanged. No count comes from authored candidate-array sizes.
- In the same file, change `sq_miniboss_backup2` from `[1,1,1]` to `[0,0,0]`. `feedback.json.additional_observation` reports no positive request for it in this bounded ordinary capture. Zero demand is a capture-informed policy choice for this path, not proof that it is always inactive. Keep its existing declaration, selector, attachment and position in cohort enumeration so the read-only adapter still enumerates its F1 binding. No unsupported variant predicate is introduced.
- `v2/internal/game/scripts/gardens_spire.js`: remove only that zero-demand backup2 squad from the ordinary ambush-3 mandatory clear set. This accompanies its inactive demand: the unchanged shared quota helper requires a positive quota and therefore cannot produce an earned clear for a zero-demand squad. Waiting for it would invent a prerequisite absent from the observed ordinary request set. Both wave-3 squads, the miniboss and the first backup remain mandatory. No clear is fabricated.

`v2/internal/game/gardens_spire_definition.go` remains unchanged: it already authorizes `ambush-miniboss`. No new command or capability is needed. Shared helpers, the read-only adapter and all other source files remain unchanged.

## Why these repair the blockers

The prior final state has current-generation `sq_wave_3_b` consumption `[1,1,2]` against demand `[1,2,2]`, leaving `[0,1,0]` pending. With the capture-informed `[1,1,2]` quota, that consumption can satisfy the existing generation/sequence/epoch validation. There is no need to remove either wave-3 clear check to reach the miniboss release. Conversely, increasing wave-2_b demand to `[1,3]` makes its second-template consumption of only two insufficient; wave-3 must wait for the actual requested quota.

The earlier candidate would subsequently wait for backup2, which has no positive request in this bounded capture. Its coordinated demand/clear-set correction keeps the required set consistent with the observed active cohort. The gate still requires all three completed ambush stages; miniboss release alone cannot expose it. Withholding either requested miniboss clear must keep the gate unavailable.

## Retained hypotheses and semantics

Retain the prior P/wave-2 and Q/wave-3 spatial associations from `prior-analysis.md`, `evidence/scope.md` and `evidence/native-brief.json`. These concern locations and visible combat, not population counts or activation predicates. No new video interpretation or independent recording was added. The authored package establishes candidate placements and alternatives, not runtime quotas.

Retain release after both earned wave-3 quota clears as a low-confidence, falsifiable hypothesis. `feedback.json.evaluation_notes` identifies the quota mismatch as the blocking problem and says it does not disprove that gate. Retail precedence supports wave-2 before wave-3 before miniboss requests, but does not prove these exact prerequisites. The reported wave-3 request delta of roughly -3.947 seconds is descriptive timing evidence only. Raising the wave-2 quota may change that delta; it does not justify any fixed delay. Partial-clear release, passage triggers and native scheduling remain unresolved alternatives. Quota consumption includes failed placements/retirements according to the unchanged helper; it is not evidence that every member was killed.

The existing handler still rejects miniboss feedback before both wave-3 receipts. Partial, stale, duplicate, mismatched-generation and wrong-epoch feedback retain the shared validation path. Required clear receipts still retire demand through the shared helper. No handler, restore function, checkpoint phase, time comparison or additional persisted field changed. Restoration still derives the active cohort from durable wave-3 receipts, while projection zeros already-cleared groups. That is preserved source behavior, not a newly verified checkpoint/wipe result.

F1 selectors and attachments are squad fields and remain unchanged. F5 concerns sequence presentation such as music/VO; this revision does not edit it. This corrects the prior report's conflation. Physical/door behavior and the prior door-independence hypothesis remain unchanged. Actor prerequisites and non-Iron-Line encounters are preserved.

## Expected coordinator observations and local checks

Expected positive requests, in the retained causal ordering:

| Cohort | Capture-informed ordinary demand |
| --- | --- |
| Wave 2 | `sq_wave_2_a [2,2]`, `sq_wave_2_b [1,3]` |
| Wave 3, after both wave-2 clears | `sq_wave_3_a [2,2]`, `sq_wave_3_b [1,1,2]` |
| Miniboss, after both wave-3 clears | `sq_miniboss [1]`, `sq_miniboss_backup [1,1]` |

Backup2 projects zero demand. After complete accepted consumption, the reported wave-3_b excess shortfall should disappear. At intermediate points, unfinished requested quotas must remain pending. Neither duplicate feedback nor shifted clocks should create another release. Withholding either prerequisite clear must prevent its successor cohort; withholding either miniboss cohort clear must prevent the gate. Actual projected ordering and final pending demand require the coordinator's replay; matching source vectors alone is not execution evidence.

Local checks passed: Node syntax check, JSON parsing and gofmt diff (empty). Static comparison against the pre-edit source snapshot confirmed all six supplied request vectors, exactly three changed demand rows, unchanged selectors/attachments/binding names, unchanged helpers and other source files, and a JS change confined to the inactive backup2 membership and explanation. No Go compilation, game execution, remote commands or evaluator changes were performed.

The capture is now training evidence. No second independent recording is supplied. Full native release timing, other variant populations/backup2 activation, physical feasibility, checkpoint/wipe transport and native timers remain outside the demonstrated result. The actual evaluator covers one admitted scene lifetime with F1 feedback and F1/F5 projection; no transport, timer, music-onset or full-mission validation is claimed.
