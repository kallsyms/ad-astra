# 2026-10-16 offline mission explorer

Implemented the real-runtime bounded explorer and test-seed collector without
running RPCS3 or starting a server. `game.OpenDefinitionWithClock` supplies only
the command issue clock; existing entry points and JavaScript epoch behavior are
unchanged. Focused runtime tests passed, including the explicit clock contract.

The first review found that restoring a snapshot before every edge would reset
closure state and hide continuous-versus-restored differences. Edge evaluation
now replays one continuous VM per branch, with explicit reopen actions only.
State equality conservatively retains replay history, receipt authority,
revision, generations, deadlines and outbox order/times. Same-ID retransmissions
and new-ID semantic duplicates are separate controls. Added explicit action-set
closure and actual replay-dispatch budgeting so incomplete models/budgets cannot
be reported as mission deadlocks.

The source-overlay collector completed all existing game tests successfully:
1,036 opens, 36,346 observed dispatches, 38 recorded dispatch errors from passing
tests, no truncation. Replay compares the original recorded error behavior; the
collector alone does not establish that every error was an asserted negative.
Bulk originals remain ignored in this trial's run directory; the
reusable collector emits source/test/trace fingerprints and passing outcomes.
Those synthetic test inputs are assumptions, not independent client/map facts.
The corpus replay/report lane performs canonical-source/cold-prefix selection
and local perturbations across the ordinary mission roster.

Historical controls use the actual Shadow and Last Array script definitions.
The initial Shadow boolean-only negative was replaced after review: it could
not catch a real policy fault. A proposed `final` replacement was also rejected
because the real adapter opens the depot on `final` too. The final control keeps
the retreat flag but removes its upstream effect, models both actual release
names, requires a separate recorded endpoint action, and demonstrates that an
unconstrained final-room injection would falsely make the broken script advance.
The actual Shadow BAP projector fixtures independently check the command-to-door
relation. Last Array mutations reject personal recovery or violate pickups and
station-clearance prerequisites. The progression-only cone stays explicitly
unclosed.

Final focused control output: Shadow corrected 4 states/3 edges/81 replay dispatches;
withheld-release mutant 2/1/40 and two finite-cone traps; missing-endpoint 2/1/40 and
two unresolved states. Last Array ordinary respawn 4/3/30; recovery mutation 5/7/65
and five finite-cone traps. Original and early-terminal mutation each 5/4/21;
only the mutation produces a prerequisite invariant failure. Current meanings,
commands and limits are in `notes/offline-mission-exploration.md`.

## Corpus perturbation error triage

The initial corpus reported one S.A.B.E.R. restart exception, one Taken Undying
Mind restart exception and three Shield Brothers reordered quest-kill exceptions.
The first two came from a one-event creation seed whose midpoint inserted the
restart before creation; normal selection dispatches creation before installing
the activity. The Shield permutation admitted a future Hold-scoped terminal
before Hold readiness, then forced Narthex and named-brother kills despite the
unfinished Tank stage. Actual receiver reconciliation orders current scene
admission before scoped combat dispatch, while cold Narthex construction and the
quest producer independently exclude disabled boss terminals. No production
mission policy was changed for these fabricated inputs.

Added two focused actual-adapter negative/positive regressions in
`v2/internal/bap/offline_exploration_producer_triage_test.go`. The independent
original tank incident yields no accepted current terminal with an unsettled
receiver; a settled receiver yields scene-ready followed by the tank terminal.
Actual cold Narthex rejects both quest combatants; enabling ordinary melee
population admits only the current melee generation. The focused run passed
in 2.514 seconds. Exact reduced traces and source fingerprints are preserved in
`captures/ps3/analysis/20261016-offline-mission-regression/exploration-error-triage.json`.
The corpus owner is adding explicit skipped-prerequisite accounting.
