# Story mission gameplay and presentation reconstruction — October 22

Apply the improved video, spatial, package and audio workflow to all 39 existing
story/tutorial/special-story mission kinds, with six related standalone film
handoffs reviewed separately. This includes enemy groups and wave schedules,
VO, music, and source-supported environmental/film presentation. The ordinary
story path is the primary target; preserve distinct quest/alternate policies.

The [coordination ledger](coordination.json) enumerates every activity and
records ownership. Six Sol 6.1 workers each own one active mission at a time;
the main agent coordinates shared interfaces, reviews findings and validates
the final combined tree. The initial missions span early capture-backed content,
the prior Garden's Spire experiment, later campaign and expansion content.

Read the [worker contract](worker-contract.md). This is an offline evidence and
implementation pass, continuing the strike workflow; no new RPCS3 acceptance,
commit or push is implied. Original retail captures outrank video inference.
Coverage and uncertainty must remain explicit rather than treating any available
guide, successful scripted driver or acoustic match as complete retail proof.

The [ongoing review lessons](review-lessons.md) record issues exposed by this
pass, including source scope, causal evidence and recovery/publication mistakes.

## Reviewed coverage and changes

All 39 mission reviews and all six cinematic handoff reviews are accepted
offline. The [coverage index](coverage.md) links every activity, including
no-change results and explicit remaining gaps. Review was not restricted to
missions with original captures. Qualified videos, guides, installed source
and media joins support best-effort policy where original inputs are absent.

Examples of material changes include:

- Stranger’s first Vex encounter now follows the scan instead of an unsupported
  pre-scan clear gate. Sword of Crota stages practice and individual Princes.
  Wakening’s optional Temple population is released at distinct route anchors.
  Regicide stages Baxx after qualified Ta’aun damage or earned death.
- Added and corrected route, scan, encounter and local dialogue controllers.
  Their source-owned delays and predicates remain client-owned; competing
  unidentified dialogue starts were not treated as a safe server FIFO.
- Added source-qualified music choices tied to earned events, preserved native
  age on ordinary refresh, and distinguished proposed wipes from committed
  restart/stop policies. Family 11 argument vectors and bank joins are checked
  separately from the current evaluator’s ungraded acoustic coverage.
- Fixed publication/admission and enemy-proof recovery errors exposed by the
  real serving drivers. Living actors and earned clears survive restoration;
  unresolved required retired lives can be fought again without free kill credit.
- Audited film-owned presentation without duplicating its soundtrack or actors.
  Actual repeated C03 admission exposed and fixed an active-film ordering stall
  and an acknowledgement suppressed on the second reconnect.

The original capture/source oracles and accepted historical native evidence
remain separately qualified. Synthetic native-layout stimuli, source variants
and explicit earned starting states are recorded, not passed off as a retail
playthrough. No new RPCS3 acceptance is claimed.

## Combined validation

The [final combined validation](integration-final/README.md) passes the full
Go suite (10,874 test/subtest events, 2 existing skips), server build,
staticcheck v0.8.1, formatting and diff checks. All 2,574 current code/testdata
files match the tested snapshot. The [final Python run](integration-final-python/README.md)
passes 641 tests with 14 existing skips.

Two earlier integration attempts are preserved. Repairs remove a production
reference to a test-only helper, correct stale shared Last Array/Wolves test
prerequisites, and resolve lint findings. The final full suite was rerun after
all repairs. No RPCS3, PostgreSQL or inventory-browser trial was performed, and
no commit or push is part of this pass.

The [review lessons](review-lessons.md) include the causal/source pitfalls,
actual-writer recovery checks and exact scratch ownership needed in future
parallel passes. Per-mission reports remain the detailed authority for inferred
spawn counts, missing callbacks, competing VO and unverified audible behavior.
