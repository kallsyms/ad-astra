# Offline mission transition exploration

`v2/internal/missionexplore` executes the real `game.Instance` JavaScript host.
It supports bounded action searches and replay of inputs collected from the
existing mission tests. Neither mode supplies a client, map physics, actor
allocation or native sensor producer. The serving policy inventory is described
in `notes/offline-mission-inventory.md`; independently scoped prerequisites live
in `v2/internal/missionconstraints`.

## Execution and state equality

A search edge replays its complete branch into one fresh VM, then executes the
next action. Ordinary events retain closure-local JavaScript state. Only an
explicit `reopen` reconstructs the VM from its durable snapshot and receipts.
The command issue clock is deterministic through `game.OpenDefinitionWithClock`;
ordinary `Open`/`OpenDefinition` retain `time.Now`, and JavaScript's fixed epoch is
unchanged. Timer expiration is an explicit event; advancing time alone does not
invent a scheduler callback.

Execution-state keys retain every mission-state field, revision (used by the
sequence binding), complete durable event receipts, ordered pending commands
and their original issue/deadline times, delivered intent/counts, logical time,
remaining action budgets and replay history. Retaining history is conservative:
different closure histories are not merged merely because their exported state
matches. An exact same-ID retransmission can self-loop only after its durable
receipt is checked; a new ID carrying the same data remains a distinct event.
The `Seen` cache is omitted because durable receipts remain authoritative after
cache eviction.

Runtime facts expose `state.*` and `command.delivered-history.*`. Historical
command presence is not current device authority. An endpoint acknowledgement,
allocated/damageable actor, owned pickup or physical route requires its own
scoped evidence. Unknown actions are not injected into the constrained search.

## Reachability and limits

Reverse reachability distinguishes a cycle with an exit to the goal, a closed
nonterminal trap, and a state that may escape through an unresolved frontier.
Unknown actions and state, transition, depth, repetition or replay-dispatch
bounds propagate uncertainty backwards. `ClosedActionSet` defaults false:
enumerating some actions never declares the rest impossible. A true value means
closure only within the named finite goal/fixture, not the whole physical game.
Terminal nodes stop expansion; corpus replay separately delivers duplicate,
replacement and late inputs after the original terminal when present.

The default extra replay budget is 100,000 event dispatches. Results report graph
edges separately from actual replay dispatches and VM opens. Context deadlines
also bound work. A reached goal is an existential witness under its declared
assumptions; an incomplete search is never an exhaustive mission pass.

## Historical fault controls

Run the controls, together with the actual Shadow command projector fixtures:

```sh
go test ./v2/internal/missionexplore -count=1 -v
go test ./v2/internal/game -run TestMissionCommandClock -count=1
go test ./v2/internal/bap -run 'TestShadow(ChaseRetreat|PhysicalGate)' -count=1
```

The finite Shadow cone starts from explicitly synthetic earned combat/travel
inputs. The corrected script emits the upstream `chase-retreat` release; a
separate recorded-endpoint action can then acknowledge passage before the real
`final-room` trigger is admitted. The fault mutates the actual script to retain
the retreat flag while withholding that upstream effect. `final` still opens the
gate in the actual adapter, but is emitted only after the physically inaccessible
room trigger. An unconstrained negative control demonstrates that injecting
that room event would make the broken script accept final combat anyway. The
command-to-controller relation is checked separately by the existing BAP tests;
the explorer does not substitute delivered intent for native publication.

The Last Array controls mutate the actual personal-respawn guard and terminal
progression guard. The first loses recovery while retaining two earned pickups;
the second starts defense before three pickups and station clearance. The
progression-only model deliberately omits future legal actions and therefore
reports unresolved states rather than mission traps.

| Local fixture | States | Edges | Replay dispatches | Result |
| --- | ---: | ---: | ---: | --- |
| Shadow corrected release + explicit recorded endpoint | 4 | 3 | 81 | final encounter reachable |
| Shadow withheld upstream release | 2 | 1 | 40 | two states trapped in the finite door cone |
| Shadow delivered command without endpoint witness | 2 | 1 | 40 | two unresolved states; no trap claim |
| Last Array ordinary personal respawn | 4 | 3 | 30 | remaining supply restored, earned pickups retained |
| Last Array blocked-respawn source mutation | 5 | 7 | 65 | five states trapped in the finite public-respawn cone |
| Last Array original terminal guard | 5 | 4 | 21 | no prerequisite invariant failure; graph unclosed |
| Last Array early-terminal source mutation | 5 | 4 | 21 | one prerequisite invariant failure; graph unclosed |

These counts are emitted by the tests and are not whole-mission state counts.

## Test-seed collection and catalog replay

`tools/collect_mission_domain_seeds.py` uses a generated Go source overlay to
observe existing test opens, dispatches, Drain calls and Reload calls without
editing the working tree. Format 2 records exact definition/script identity,
instance owner/seed identity, test origin/outcome, initial-state scope, event data,
errors, state and complete snapshot fingerprints, emitted commands, ordered
delivery attempts and their callback outcomes, and reload sources. Partial and
failed drains retain their committed prefix and original pending command IDs.
A failed/truncated collection cannot be labelled passing; the collector exits
unsuccessfully on truncation even when the Go tests pass. The configurable
`--trace-limit-mib` defaults to 256 MiB (allowed range 1–1024); the test process is
bounded to five minutes. Raw traces belong in ignored run state. The old 64 MiB
cap was insufficient for the October 23 suite and its truncated initial run is
preserved separately from accepted evidence.

```sh
python3 tools/collect_mission_domain_seeds.py \
  --output-dir .d1/runlogs/<unique-label>/seeds --trace-limit-mib 256
go run ./v2/cmd/mission-state-explore \
  -seed-dir .d1/runlogs/<unique-label>/seeds \
  -output .d1/runlogs/<unique-label>/exploration.json \
  -repo-root . -max-seeds 2 -max-dispatches 4000
```

Canonical, cold, passing test traces are seeds. Restored prefixes, different
script sources (including compatibility factories rather than the selected
Director presentation policy), changed reload sources and different capabilities
are refused for ordinary-policy coverage. Source rejection alone does not imply
a defect or an intentionally mutated test. Original state, exact snapshot and
emitted-command fingerprints and observed delivery vectors must match baseline
replay. All command fields remain exact: the replay clock uses the original
issue time for each emitting dispatch, whose commands share one runtime clock
sample; it retains deadlines and never drops timing fields to obtain a match.
A mismatch requires triage rather than an automatic production-defect claim.
Legacy format 0/1 or hand-built traces are explicitly labelled
`legacy-event-state-and-emission-only`; they cannot establish the new operation
contract. Format 2 refuses missing operation declarations or snapshot hashes.
Selected
bounded perturbations include exact retransmissions, durable VM replacement,
new-ID semantic duplicates, nearby reorderings, observation replacement/readmit,
personal respawn and checkpoint retry. Originally stale/foreign negative fields
remain stale: only originally current scope fields may be rebound during a
recovery diagnostic.

Each diagnostic records its actual `perturbation_at`; reordered trials retain
both original swapped events. A skipped candidate does not shift those recorded
identities. When fresh-ID duplicates lose a baseline goal, a separate bounded
`fresh-id-current-scope-continuation` refreshes only fields that were current in
the original prefix and records every replacement. The original failed fixed
suffix stays in the report. In the refreshed run, all fourteen such failures
duplicated an observation restart, advancing its observation epoch twice while
the original suffix still carried the previous epoch. A real same-transport
Resume has a stable adapter event ID; a genuinely new manager needs fresh scoped
reports. The continuation tests retain deliberately stale negative inputs.

Original reopened instances remain separate restored-prefix records, rather than
an inferred cold lineage. The mandatory durable-reopen perturbation is a new
explicit diagnostic operation at each event. Arbitrary external store faults and
effects inside a test's delivery callback beyond its recorded command/error
outcome are not simulated. Exact snapshot/error comparisons expose divergence
instead of silently treating those inputs as reproduced. Completion/Results
counts include emitted commands subsequently drained, while the final pending
outbox and durable receipts remain exact retransmit/reopen comparisons.

The per-policy report includes actual explored events, states, dispatches,
completion evidence, missing seed reasons, bounds and unresolved physical
prerequisites. Baseline/retransmission/restoration differences fail the replay
contract and require separation of harness omissions from production regressions;
unfinished reordered or recovery branches are diagnostics requiring further
legal continuations. Command once-only checks are not DB reward/quest checks.
The refreshed October 23 run is recorded under
[`progress_logs/2026-10-23-solvability-regression/replay/`](../progress_logs/2026-10-23-solvability-regression/replay/README.md).
The October 16 report under
`captures/ps3/analysis/20261016-offline-mission-regression/` remains historical
evidence. Ordinary mission counts must use the inventory's primary roster;
multiple Director variants are not additional campaign missions. The all-roster
forward replay and perturbations are distinct from the small finite Shadow and
Last Array reachability/recovery models above; neither closes full native
feasibility for every mission. Producer review of the green predecessor exposed
a real Dreadnaught unearned-core reconnect hole. The final guarded fix is checked
through admitted input and actual selected-writer generation changes; a supplied
fresh generation in a synthetic continuation alone had missed that boundary.
The final replay, historical proofs and their producer qualifications remain
separately pinned in the run report.

## Excluded perturbations and error triage

The first corpus run exposed five exceptions from fabricated domain histories,
not established serving-policy bugs. The S.A.B.E.R. and Taken Undying Mind seeds
contained only `activity.created`; selecting their midpoint inserted an
observation restart before creation. Serving selection commits creation before
installing the activity or invoking Resume. Those mutation cases need an
initialized prefix and a current scene before readmission.

The Shield Brothers permutation moved a Hold/epoch1 tank terminal before its
scene-ready receipt. The eventual forced Narthex entry retained unfinished Tank
state, and injected named-brother quest kills accessed an arena table that had
never been initialized. The actual adapter independently reconciles a settled
receiver's current scene before scoped combat dispatch. The cold Narthex
constructor also disables both brothers, and the quest producer requires an
enabled current-generation actor. These are producer/order exclusions; no claim
about physical passage is needed to establish them.

`v2/internal/bap/offline_exploration_producer_triage_test.go` uses the independently
captured original tank terminal to check the admitted versus unsettled ordering,
and the actual Narthex constructor/population helpers to check disabled-producer
rejection with a current melee positive control. Exact reduced input prefixes,
source fingerprints and line references are retained in
`captures/ps3/analysis/20261016-offline-mission-regression/exploration-error-triage.json`.
Invalid mutation prerequisites must be reported as skipped, rather than counted
as exercised recovery or accommodated by changing mission JavaScript.
