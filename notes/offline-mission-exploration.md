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
observe existing test opens and original dispatches without editing the working
tree. It records exact definition/script identity, instance owner/seed identity,
test origin/outcome, initial-state scope, original event data, errors, state
fingerprints and emitted commands. A failed/truncated collection cannot be
labelled passing. The trace is bounded to 64 MiB and the test process to five
minutes; raw traces belong in ignored run state.

```sh
python3 tools/collect_mission_domain_seeds.py \
  --output-dir .d1/runlogs/<unique-label>/seeds
go run ./v2/cmd/mission-state-explore \
  -seed-dir .d1/runlogs/<unique-label>/seeds \
  -output .d1/runlogs/<unique-label>/exploration.json \
  -repo-root . -max-seeds 2 -max-dispatches 4000
```

Canonical, cold, passing test traces are seeds. Restored prefixes, custom/mutated
scripts and different capabilities are refused for ordinary-policy coverage.
The original test state fingerprints must match baseline replay. A mismatch
requires triage: an omitted test operation such as Drain or Reload can make the
collector/replayer incomplete without a production defect. Selected
bounded perturbations include exact retransmissions, durable VM replacement,
new-ID semantic duplicates, nearby reorderings, observation replacement/readmit,
personal respawn and checkpoint retry. Originally stale/foreign negative fields
remain stale: only originally current scope fields may be rebound during a
recovery diagnostic.

The per-policy report includes actual explored events, states, dispatches,
completion evidence, missing seed reasons, bounds and unresolved physical
prerequisites. Baseline/retransmission/restoration differences fail the replay
contract and require separation of harness omissions from production regressions;
unfinished reordered or recovery branches are diagnostics requiring further
legal continuations. Command once-only checks are not DB reward/quest checks.
See the compact catalog report under
`captures/ps3/analysis/20261016-offline-mission-regression/` for this run's exact
per-policy statuses and coverage. Ordinary mission counts must use the inventory's
primary roster; multiple Director variants are not additional campaign missions.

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
