# Actual-script replay and solvability diagnostics

October 23, 2026. Offline execution on the approved `a3950x` host; no RPCS3 or
native gameplay. The source baseline is `321cf163`, with the scoped observer,
replay and cold-fixture changes recorded in each tested-source manifest.

The final v6 replay passes the deterministic contracts against the guarded
Dreadnaught recovery fix. The [final summary](final-v6/final-v6-summary.json),
[complete report](final-v6/final-v6-exploration.json.gz),
[inventory](final-v6/final-v6-inventory.json.gz) and
[tested source manifest](final-v6/final-v6-tested-source-manifest.json.gz)
pin the exact accepted run. The [11-file recovery source overlay](final-v6/final-v6-core-source-overlay.tar.gz)
retains the scoped production and regression-test changes.

| Check | Final v6 result |
| --- | --- |
| Fresh format 2 collection | 1,354 opens; 42,090 dispatch records; 111 Drain calls; 26 Reload calls; passing and untruncated |
| Serving inventory | 72 script/capability policies; 117 selections; 50 primary activities |
| Canonical replay | 142 verified baselines; 1,119 total trials; 52,780 event dispatches |
| Exact contracts | Zero state, command, complete-snapshot, operation, expected-error or mandatory replay-property mismatches |
| Gameplay terminals | All 53: 52 emit `activity.complete`, Guardian reaches script postgame |
| Films | Five scripted films reach postgame with no lost-goal perturbation; City Arrival is adapter-owned with no canonical VM baseline |
| Mandatory equality | All 142 same-ID retransmit and 142 durable-reopen trials preserve final state, pending output and durable receipts |
| Bounds | Two seeds and 4,000 dispatches per policy; no dispatch budget exhausted |
| Remaining inventory boundary | Hard Crota is prefix-only and outside the mission/strike scope |

Producer review found a real Dreadnaught Cores reconnect hole after the green
predecessor: supplying a fresh synthetic generation had not established that the
serving projector could rearm the unearned dead core. The
[guarded recovery controls](../coverage/dreadnaught-recovery-v6.json) now exercise
actual admitted input through the selected writer and require a newer published F4
lifetime. The old code fails that generation assertion. The fix retains
noncrediting prior-live permission, requires the current owned same-life dead
getter, and restarts only the authenticated source's core. Focused tests also
cover held and failed publication, cancellation on departure, return with the
same dead life, colliding per-player counters, and shared-outbox source handoff.
These are offline protocol fixtures; native multiplayer and physical allocation
remain unvalidated. Ordinary unrestricted personal respawn retains its current
live witness and causes no unnecessary restart.

The v5 successor and pre-fix predecessor remain separate historical records.
V5 artifacts are under [successor-v5/](successor-v5/); the final source changes
from v5 received 133 focused checks, fresh full game-test collection, build and
staticcheck. The earlier full-suite result is explicitly the v5 predecessor.

## Reusable regression

Run these commands on a fresh source copy and a new ignored output directory:

```sh
RUN_DIR=.d1/runlogs/<unique-label>
GOMAXPROCS=2 GOFLAGS=-p=2 python3 tools/collect_mission_domain_seeds.py \
  --output-dir "$RUN_DIR/seeds" --timeout 300 --trace-limit-mib 256
GOMAXPROCS=2 go run -p=2 ./v2/cmd/mission-dependency-inventory \
  -output "$RUN_DIR/mission-inventory.json" -summary "$RUN_DIR/mission-inventory.md"
GOMAXPROCS=2 go run -p=2 ./v2/cmd/mission-state-explore \
  -seed-dir "$RUN_DIR/seeds" -repo-root . -max-seeds 2 -max-dispatches 4000 \
  -output "$RUN_DIR/exploration.json"
GOMAXPROCS=2 go run -p=2 ./v2/cmd/mission-door-audit \
  -seed-dir "$RUN_DIR/seeds" -inventory "$RUN_DIR/mission-inventory.json" \
  -repo-root . -output "$RUN_DIR/doors.json" -summary "$RUN_DIR/doors.md"
GOMAXPROCS=2 go test -p=2 ./v2/internal/missionexplore \
  ./v2/internal/missionconstraints ./v2/internal/missiondoors ./v2/cmd/mission-door-audit
python3 -m unittest tools.tests.test_collect_mission_domain_seeds
```

The normal entry points reproduce cold replay, retransmission, durable reopen,
bounded perturbations, the distinct current-scope duplicate continuation and the
reviewed door audit. The additional diagnostic proof recipes are archived
separately with their exact cold histories and producer assumptions.

## Preserved predecessor

The [summary](predecessor/verified-summary.json) includes every policy, exact
source/trace fingerprints, bounds and per-variant counts. The [complete report](predecessor/verified-exploration.json.gz),
[inventory](predecessor/mission-inventory.json.gz) and [tested source manifest](predecessor/verified-tested-source-manifest.json.gz)
are compressed, machine-readable artifacts. Bulk traces remain under
`/mnt/nas/srv/tmp/d1-solvability-20261023/replay/`.

| Check | Predecessor result |
| --- | --- |
| Fresh format 2 collection | 1,352 opens; 42,055 dispatch records; 111 Drain calls; 26 Reload calls; passing and untruncated |
| Serving inventory | 72 script/capability policies; 117 exact selections |
| Canonical replay | 142 verified baselines; 1,123 total trials; 52,834 event dispatches |
| Exact contracts | Zero state, command, complete-snapshot, operation, expected-error or mandatory replay-property mismatches |
| Primary roster | All 50 have a canonical terminal witness: 49 emit `activity.complete`; Guardian reaches its script postgame |
| Extended gameplay roster | 52 synthetic completion policies plus Guardian script postgame across 53 activities |
| Films | All five scripted films reach their declared postgame; City Arrival is adapter-owned and has no canonical VM terminal |
| Mandatory equality | All 142 same-ID retransmit and 142 durable-reopen trials preserve final state, pending output and durable receipts |
| Sample bounds | Two seeds and 4,000 dispatches per policy; no dispatch budget exhausted in this run |
| Additional inventory gap | Hard Crota is prefix-only, outside the requested mission/strike scope |

The initial unchanged 64 MiB collection truncated despite passing Go tests.
[Initial evidence](initial-summary.json) retains that failed collection separately.
The observer now has a configurable bounded cap and exits unsuccessfully on
truncation. Compatibility factories that differ from a serving Director
presentation policy are rejected as different sources; that rejection does not
identify a production defect or an intentionally mutated test.

## Diagnostic limits and concrete follow-ups

The final run has 679 original diagnostic trials. Of 330 unfinished fixed
suffixes, 202 already came from prefix-only baselines; 128 lost a goal reached by
their original baseline. Original trials remain in the report even when a
separate continuation later reaches the goal. Compared with the pre-fix run,
a longer focused Dreadnaught prefix replaces the second selected old prefix,
removing four unfinished prefix diagnostics. All 128 lost-goal cases retain the
same test, scenario, actual perturbation index and swapped events in the
[machine comparison](final-v6/diagnostic-provenance-comparison.json); historical
continuation proofs are not silently relabelled as new-source executions.

| Diagnostic | Trials | Unfinished | Lost goal from a terminal baseline |
| --- | ---: | ---: | ---: |
| Fresh-ID semantic duplicates | 142 | 59 | 14 |
| Observation restart/readmit | 125 | 52 | 14 |
| Personal respawn | 125 | 49 | 11 |
| Checkpoint retry | 125 | 86 | 48 |
| Adjacent reorder | 162 | 84 | 41 |

All fourteen fresh-ID cases duplicated an original observation restart. The
second restart advances the observation epoch again while the original suffix
still carries the first epoch. The actual adapter derives Resume event identity
from the transport ID; replaying the same transport uses its durable receipt.
A genuinely different manager requires newly scoped reports. All fourteen
distinct current-scope continuations reach the original script goal, retaining
originally stale negatives and logging every changed scope field. The
[verified cause probe](predecessor/fresh-duplicate-verified-probe.json.gz) retains
each concrete extra restart and its first stale continuation.

The [checkpoint summary](predecessor/checkpoint-continuation-summary.json) and
[full proof histories](predecessor/checkpoint-continuation-proofs.json.gz) retain
47 bounded forced-domain continuations, each adding exactly one completion and
one Results command after reproducing the original altered history and complete
snapshot. The [actual serving-policy check](predecessor/checkpoint-producer-qualification.json)
qualifies only 44 of the 48 original checkpoint attempts under the declared
fixture Current. Dread Patrol's two attempts and Dreadnaught Cores have no ordinary
wipe producer in those phases; Crota receives an unsupported strike callback.
Their scripted checkpoint capability cannot supply a real wipe. Native
restriction publication, owned Current and new actor allocation are additional
premises even for the 44 policy-eligible cases.

The separate historical [restart/personal proof set](../coverage/restart-respawn-continuations.json)
and [producer review](../coverage/restart-respawn-producer-review.json) retain
all 25 domain continuations and their source prerequisites. They do not prove
ordinary personal-respawn production: the Cores and two Hunt cases explicitly
use unsupported legacy wipe classifications, while other continuations retain
qualified actor, room and retry assumptions. The old Dreadnaught reconnect proof
is superseded by the actual ingress-to-writer controls above. The
[41 reorder reviews](../doors/reorder-diagnostic-review.json)
identify 18 destination admissions that invalidate a current-source report,
16 reports before their producer stage and seven dependent interactions or
triggers before their enabling action. Every recorded index and swapped event
matches the verified report. These fixed suffixes do not close the legal action
set and therefore establish no mission trap.

The final corpus also records 251 skipped producer-ineligible perturbations,
197 interruption-clear effects and 118 injected events with no observable effect.
These counts are separate from native checkpoint recovery, whole-write delivery,
DB rewards, quest credit and physical playability.

## Finite reachability controls

The [current explorer checks](predecessor/missionexplore-final-tests.log) run the
actual Shadow and Last Array mission logic with the reviewed finite constraints.
Shadow reaches its final encounter with the earned upstream release and an
explicit recorded endpoint; withholding the release yields a closed local trap.
Omitting endpoint evidence reports unresolved states. Last Array ordinary and
modern personal-respawn cones recover the missing pickup supply while retaining
two earned pickups; the source mutation that removes recovery is trapped.
The open progression cone detects an early-terminal mutation without claiming a
complete mission graph. [Constraint tests](predecessor/missionconstraints-tests.log)
rehash the reviewed source fixtures and preserve their evidence limits.

The operation controls separately detect omitted partial Drain calls despite
equal state/emitted vectors, omitted Reload closure resets and changed delivery
timestamps. The skipped-reorder provenance control preserves the actual action
index, and the scope-continuation control refuses to refresh a deliberately stale
negative. No finite model closes all routes, native producers or legal future
actions for the full roster.
