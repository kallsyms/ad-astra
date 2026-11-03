# Offline strike and main-story regression pass

## Current pass: October 23, 2026

The current [regression report](../progress_logs/2026-10-23-solvability-regression/README.md)
covers **53 gameplay activities plus six film handoffs** using the current
serving definitions. The 52 ordinary/special gameplay scripts issue completion;
A Guardian Rises reaches script postgame, with its completion checked separately
in the BAP adapter. Five scripted films reach postgame; City Arrival's inert VM
definition is explicitly adapter-owned and has separate lifecycle controls.

The fresh, untruncated collection contains 1,354 opens and 42,090 events. Across
72 registered policies, 142 baselines and 1,119 bounded replay trials execute
52,780 dispatches with no baseline/property mismatches or unexpected errors.
These totals include variant and raid rows outside the 53 gameplay activities;
the unsupported hard-Crota strike-retry diagnostic is not a mission pass.

Format 2 observes original `Drain` and `Reload` operations as well as dispatches,
including partial delivery failures, exact snapshots, command timestamps and
reload source identity. The old collector limitation below applies only to the
historical October 16 result. Mandatory retransmit/reopen equality is distinct
from diagnostic recovery: fixed input suffixes can become stale or incomplete
after a reset. The current report preserves those cases, producer reviews and
separately executed legal domain continuations; it does not relabel every
unfinished suffix as a deadlock or as a successful recovery.

The [assumed-door audit](assumed-door-audit.md) selectively ports the reviewed
`script-verification` branch tooling to current sources. Its current sampled
routes have 106 assumed-open checks and no ordering candidates. Coverage remains
partial: 65 catalogued gates are unexercised and 25 reset scopes are incomplete.
Warmind and Shrine completion fixtures now include independently grounded
upstream events previously omitted; their omission controls remain negative.
Controller intent still does not prove actual native publication or passage.

Producer review found and fixed an unearned-core reconnect recovery defect in
The Dreadnaught. The actual admitted getter and writer now publish one guarded
replacement, without granting destruction credit. Offline controls cover failed
writes, backtracking, newer constructors and two receivers with colliding join
counters. See [the current core recovery model](the-dreadnaught.md) and the
regression report for exact validation and native-allocation limits.

## Historical baseline: October 16, 2026

The earlier requested **50 activities** had canonical cold script
coverage: all 14 ordinary strikes and 35 main-story replays issue a verified
synthetic `activity.complete`; A Guardian Rises reaches its canonical script
postgame through `guardian.effect`. Guardian completion continues in the BAP
adapter and is explicitly outside this runner. No RPCS3, remote host or dynamic
gameplay was used, and this pass found no confirmed production mission defect.

The [compact result](../captures/ps3/analysis/20261016-offline-mission-regression/exploration.json)
is offline-derived evidence, not hardware capture. The [inventory](offline-mission-inventory.md),
[client constraints](offline-mission-constraints.md), [bounded explorer](offline-mission-exploration.md)
and [historical fault matrix](mission-regression-retrospective.md) describe
complementary coverage; none establishes complete physical playability.

## Results

| Scope | Result |
| --- | --- |
| Requested ordinary strikes | 14 distinct activities with verified synthetic completion. Several have additional policy rows; those are not additional primary activities. |
| Requested main story | 35 replay missions with verified synthetic completion; Guardian script postgame separately reached. |
| Full serving-policy inventory | 69 policy groups; 63 have verified canonical cold baselines, including additional variant/raid/special policies outside the requested 50. |
| Collected original game tests | 1,039 opens / 36,452 event records; test process passed; trace not truncated. |
| Bounded replay | 125 verified baselines, 957 total trials and 41,153 event dispatches; at most two seeds and 4,000 dispatches per policy. |
| Baseline comparison | Zero state-hash, emitted-command or expected-error mismatches. |
| Mandatory replay properties | Zero same-ID retransmit, durable-reopen, once-only completion/Results or terminal-completion regression findings. |
| Requested 50 equality checks | All 100 primary baseline, 100 same-ID retransmit and 100 durable-reopen trials meet their respective state/command/outbox/receipt checks. The 90 retained primary aliases still represent 50 activities. |
| Diagnostic errors after producer review | Zero unexpected errors. Invalid pre-creation lifecycle and destination-admission permutations are explicitly skipped with reasons. |
| Injected lifecycle observations | 176 observed `interrupted: true → false` effects across sampled policies; 97 injected events had no observable state/command effect. These are separate observations, not native checkpoint acceptance. |
| Requested 50 recovery limits | 140 interruption-clear effects across 36 activities; 72 no-effect injected events across 24 activities; 184 diagnostic cases skipped for unmet prerequisites. These do not establish full recovery coverage. |
| Remaining nonprimary seed gaps | Awoken, City Arrival, Hangar Stakes, Hero's Return, A Key Awaits and Speaker have no eligible cold game-test seed. Hard Crota and one Taken Undying policy have prefix-only seeds. These are not missing primary activities. |

The report records verified baseline event names separately from attempted
synthetic event names. These are JavaScript domain dispatch types, not BAP
family/decoder coverage. Each injected restart/death/recovery reports changed
top-level state fields, emitted-command count, interruption clearing and errors.
A receipt/revision increment or an unhandled callback does not count as observed
recovery. Skipped diagnostics retain their unmet producer prerequisites.

The independent inventory audit also distinguishes baseline input categories
from attempted diagnostics:

| JavaScript input category | Primary activities with baseline dispatch / declaring category |
| --- | --- |
| Lifecycle | 50 / 50 |
| Sensor | 50 / 50 |
| Actor/combat | 47 / 50 |
| Timer | 44 / 49 |
| Interaction | 26 / 31 |
| Wipe/checkpoint | 9 / 42 |

These categories include negative fixture calls; they are not native sensor or
BAP decoder coverage. The selected baselines do not exercise actor/combat in
Last Rites, Promethean Code or Silent Fang; timer callbacks in Echo, Last Array,
Shield Brothers, Sunless or Winter's Run; or interaction callbacks in Chalice,
Echo, Last Rites, Lost to Light or Sword of Crota. Alternative object/interaction
paths and optional timers can differ, so a missing category does not by itself
identify a missing mandatory mechanic. The small baseline wipe/checkpoint set
and the explicitly ineffective/skipped diagnostics remain concrete coverage gaps.

## What was checked

The CLI obtains actual definitions from the initialized serving registry. Seeds
must match the canonical activity, source, capability list and ActivityHash;
their initial instance must be cold, and their original test must pass. Mutant
scripts, restored/preinitialized prefixes and different variant identities are
rejected. Original instance ID and owner remain intact, preserving `ctx.seed`
and personal state. Legacy definitions with ActivityHash zero remain explicitly
zero; replay does not claim independent admission of every Director alias.

Every baseline dispatch compares its state hash, complete newly emitted command
vector and exact expected error with the observed test. Command identity,
arguments, deadlines and original issue times remain exact. Same-ID retransmit
and explicit durable reopen must preserve final state, pending output and durable
receipts. Fresh-ID duplicates, local reorder, restart/readmission and death/retry
are diagnostic branches under declared input assumptions. Later events continue
after terminal state so repeated completion and cleared terminal flags remain
visible.

The October 16 collector did not observe original command `Drain` or script `Reload`
operations. Emitted vectors are compared per dispatch, and variant pending
outboxes against the same deliberately undrained baseline. This does not prove
serving-projector whole writes, BAP ownership/admission, DB rewards, quest credit,
native allocation, actor visibility/damage, pickup access, physical endpoints,
floor support or exact timing. The separate source/adapter tests in the fault
matrix retain those boundaries.

The first corpus run exposed three harness errors, not production fixes. A
single-event S.A.B.E.R./Taken Undying seed received a fabricated observation
restart before creation. A Shield permutation moved a current-destination actor
report ahead of the Ready input that could produce it, then continued with
disabled boss quest reports. The [minimized triage](../captures/ps3/analysis/20261016-offline-mission-regression/exploration-error-triage.json)
and [actual producer controls](../v2/internal/bap/offline_exploration_producer_triage_test.go)
preserve the original exceptions and independently reject that order. The runner
now records those skipped prerequisites instead of classifying them as physical
failures or recovery coverage.

Two genuine seed gaps were closed with [new cold scenarios](../v2/internal/game/offline_primary_completion_test.go):
Restoration retains the final Archon-group prerequisite; Ishtar requires its real
core, all defense waves and the owned return. They use ordinary canonical
factories and input contracts, with withheld-prerequisite and exact retransmit
controls. No snapshot/state stitching or production policy change was used.

## Reproduction and controls

Use a fresh ignored output directory; the collector refuses to append to an
existing trace. Runtime, collector and trace fingerprints are checked before
replay, and reviewed constraint source files are rehashed separately.

```sh
GOMAXPROCS=4 GOFLAGS=-p=2 python3 tools/collect_mission_domain_seeds.py \
  --output-dir .d1/runlogs/<new-label>/seeds --timeout 300

GOMAXPROCS=4 go run -p=2 ./v2/cmd/mission-state-explore \
  -seed-dir .d1/runlogs/<new-label>/seeds \
  -output .d1/runlogs/<new-label>/exploration.json \
  -repo-root . -max-seeds 2 -max-dispatches 4000

GOMAXPROCS=4 go test -p=2 ./v2/internal/missionexplore \
  -run '^TestCorpus|^TestCollectionFingerprints' -count=1
```

All eight [corpus controls](../v2/internal/missionexplore/corpus_test.go) pass.
They distinguish changed commands despite equal state; exact pending output and
receipts across retransmit/reopen; mismatched source/variant/restored seeds;
late terminal regression; stale runtime/collector fingerprints; pre-created
lifecycle injection; destination-admission order; and no-op versus observed
recovery effects. A failed baseline cannot inflate headline completion counts.
Broader repository checks are recorded by the coordinating validation log.

All full-route client feasibility remains open. The bounded action searches
report unknown contracts and search frontiers without claiming a proved soft
lock. The finite gate/lifecycle mutation fixtures demonstrate specific checks;
the broad corpus is a sampled regression pass through actual mission logic.
