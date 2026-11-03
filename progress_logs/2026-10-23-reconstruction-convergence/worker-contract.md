# Third reconstruction pass: convergence contract

Baseline commit: `321cf163`. The user requested another pass after committing
all accumulated reconstruction work, explicitly to measure convergence versus
flip-flopping. Review all 39 missions, six film handoffs and 14 strikes offline.
Use Sol 6.1 xhigh, existing footage, guides, installed source and native captures.
No RPCS3, commit, push, credentials or new live trials. Root coordinates/reviews;
workers own the activity files listed for them in coordination.json. Review one
activity at a time, then continue your queue autonomously. Reviewer ownership
has rotated relative to the mission second pass.

Read AGENTS.md, the implement-destiny-missions skill and worker prompt, current
activity notes, notes/mission-presentation.md, notes/video-encounter-reconstruction.md,
notes/static-encounter-reconstruction.md and notes/encounter-native-semantics.md.
Also read the October 10 strike retrospective and the review-lessons/synthesis
files under 2026-10-22-strike-second-pass and 2026-10-23-mission-second-pass.
The previous worker contract remains applicable except where this one narrows it.

## A bounded independent re-evaluation

For EACH activity, identify 2–4 concrete content questions spanning enemy
population/wave timing, VO and music. Include a recently changed boundary and a
known gap when present. First record your reading of the raw source/recording/
capture evidence, then compare the earlier rationale. Cite exact artifacts,
source identities, capture events, timestamps, video version/difficulty and
limits. Browse guides/transcripts where a disputed intended behavior needs
checking; do not substitute a guide for a native identifier or numeric quota.
Reuse prior full media, audio matches and source inventories. Inspect targeted
frames/audio rather than redownloading/refingerprinting entire missions.

Maintain a compact `decisions.json` per activity. Each decision has an ID,
prior behavior/claim with report pointer, current observation/evidence, proposed
behavior, classification, confidence, missing discriminator and validation.
Classifications: `corroborated`, `new-gap`, `refinement`, `evidence-correction`,
`proposed-reversal`, `unresolved`. Evidence corrections are not production
reversals. Track old→new→proposed behavior for any reversal: quantify oscillation
rather than counting all changed lines as improvement. Multiple agents repeating
the same source do not provide independent corroboration.

A changed hypothesis needs evidence stronger than the earlier case or a genuine
new counterexample. Do not alter production solely from preference or the same
ambiguous footage. Send proposed reversals to root BEFORE editing. Root obtains
an independent cross-review. Do not automatically freeze existing bugs either:
a qualified contradiction should be fixed. No-change is a valid result; stable
uncertainty is not correctness and does not prove complete retail coverage.

Prefer content changes over generic retry-test expansion. New production fixes
need a meaningful old-policy/omission/misorder control and before/after output
through actual registered scripts and ingress/writers. Do not rewrite independent
oracles to bless the candidate. Check native admission, generations, quotas vs
live allocation, retained checkpoint/retry, failed writes and minimal plausible
input spacing only where relevant. Use existing shared helpers, typed structures,
and source-owned audio delays/playlists. No guessed timers, invented queues,
all-at-once populations, alternate-mode contamination or trial flags.

Bound each activity: answer your selected questions and identify the next missing
discriminator. Do not chase an unrecovered callback indefinitely. Do not repeat
unchanged full test suites/builds per no-change activity. A no-change audit can
inherit the pinned combined baseline check; state that honestly. New code/test
changes get focused tests, pinned staticcheck on affected package and one plain
server build per changed worker lane. Root runs combined integration as needed.

## Ownership and resources

All workers share the local checkout: edit only your activity implementation,
tests and its specific notes. Root owns common helpers, shared notes and ledger;
request a precise lease before shared edits. Do not edit the previous reports.
Write new reports under this directory/<kind>/, keeping them small and readable.
Do not create a source archive for every activity or copy raw media locally.

Authorized hosts remain a3950x, a7950x and epyc2; use a3950x offline only here.
It has roughly 18 GB free; local Mac has under 1 GB. Avoid needless source copies.
Immutable final seed (includes three test lint fixes):
`/tmp/d1-mission-second-pass-20261023/integration-final/source`.
Manifest: previous integration-final/tested-source-manifest.json.gz.
Do not mutate or hard-link the seed. Only create a private changed-source copy
when necessary at `/tmp/d1-reconstruction-convergence-20261023/<worker>/source`.
All six workers share this host; never stop/prune another worker's processes.

Bulk evidence: `/mnt/nas/srv/tmp/d1-reconstruction-convergence-20261023/<worker>/`.
Existing packages: `/home/nickgregory/d1-nexus-population-20261016/packages`.
Manifest: `/home/nickgregory/d1-destination-core-20260926/manifest-package-report.json`.
Verified source: `/home/nickgregory/d1-population-rollout-shared-20261017/verified-source`.
Presentation tags: `/home/nickgregory/d1-presentation-pass-20261017/presentation_assets/complete-v2/tags`.
Find prior media/assets in linked report receipts; reuse them in place.

Request a root build lease before Go compilation/tests: max two concurrent lanes,
GOMAXPROCS=2, shared /home/nickgregory/.cache/go-build, private GOTMPDIR. Release
when done; no cache pruning. Ghidra is a serialized read-only lease, requested
with a specific bounded question. Research can proceed while a lease is pending.

Send a milestone after each completed activity (classification counts, any
candidate fix/reversal, evidence/report). Proceed to the next assigned activity
without awaiting approval unless there is a conflicting shared edit or reversal.
Root polls roughly every 3–5 minutes and reviews pushed results sooner. Keep
transient capacity failures separate from explicit rate limits.
