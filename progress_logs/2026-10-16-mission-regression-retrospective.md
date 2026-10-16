# Offline mission regression retrospective — October 16, 2026

## Scope and ownership

This lane synthesizes the implementation histories for the user's offline
strike/main-story regression pass. It owns
`notes/mission-regression-retrospective.md` and this new progress log only.
No runtime code, old append-only log, emulator, remote host, process, account,
secret, commit or push is changed. Existing unrelated unlock-expression research
and preexisting captures are preserved.

The implementation skill's source-contract and retrospective workflow applies;
the explicit offline-only instruction overrides its gameplay phase. The root
coordinates the independent inventory, sequence-explorer and feasibility lanes.

## Inputs and current interpretation

Read `AGENTS.md`, `.agents/skills/implement-destiny-missions/SKILL.md`,
`notes/static-encounter-reconstruction.md`,
`notes/encounter-native-semantics.md`, `notes/strike-rollout-status.md`,
`notes/story-rollout-status.md`, and the October 10 cross-strike retrospective
including its story addenda. Followed the required evidence into current tests,
the story acceptance JSON, `notes/hud-presentation-audit.md`,
`notes/friends-and-fireteams.md`, and the synthetic native fireteam-order fixture.
Source baseline inspected: `efcdf3e0` (campaign fireteam), with `ae5c2f02`
(HUD/capture/death accounting) and the earlier story rollout inherited.

Provenance review found that most linked October 10–14 capture JSONs, including
the authoritative story acceptance file, are locally available preexisting
untracked material. Current source/testdata and tracked historical logs are the
durable primary anchors. The note explicitly marks the older capture links as
local corroboration and does not stage or promote them. October 15–16 linked
capture evidence is tracked.

The frozen story acceptance ledger accounts for 35 accepted current level-40
replays plus one carried initial-only Guardian proof. Some prose table rows
retain initial missing/pending labels; these are not current open mission counts.
The strike ledger retains 14 accepted ordinary core activities with its explicit
assistance and optional/native parity limits. This review creates no new native
acceptance and invents no cross-mission recurrence counts.

## Concrete output

The [current fault model](../notes/mission-regression-retrospective.md) includes:

- A prioritized matrix for declared registration, cold outer-handler admission,
  F1/F2/F35 evidence, sparse lifetimes, actual serving projection and frozen
  retries, physical/traversal prerequisites, checkpoint restoration, terminal
  Results, canonical reward/quest/successor identity, campaign group ownership,
  private participant effects, HUD/capture semantics and ambient death counts.
- A compact accounting of all 14 strikes and all 36 main-story missions without
  counting aliases or cinematic successors as new gameplay missions.
- Exact current test/source and independent evidence links, with explicit limits
  for seeded reward fixtures, generated scene audits, domain-event lifecycle
  walkers, synthetic wire identities and native evidence adapted by sensor address.
- Separation of demonstrated implementation defects from navigation/test-order,
  tooling, and unresolved native-cause hypotheses.

Sent the explorer and constraints workers the high-value cases while drafting:
Scourge's source-required registration union, real C03/Current/Ready/Started,
first one-shot actor ordering, sparse generation/collision, serving token/device
merges, captured scene supersession, canonical completion/successor receipts,
and exact family/channel/placement/producer prerequisites. Also called out that
the existing offline Dark Within lifecycle walker uses declared domain events
and cannot establish actual client producer ingress.

## Validation

Documentation validation passed:

- Resolved all 136 local Markdown references across 114 unique targets in the two
  new files; no missing link. The first draft's incorrect
  `cerberus_vae_test.go` name was replaced with the exact existing dependency and
  recorded Goliath tests before final validation.
- Confirmed all ten explicitly named Go test functions exist in current source.
  These are coverage references, not claims that this lane executed those tests.
- Parsed the authoritative acceptance JSON: 36 rows/36 distinct normal nodes,
  exactly 35 current replays and one carried proof; counts agree with metadata.
- Classified every linked primary source/log/test fixture as tracked. Fourteen
  distinct older capture references remain preexisting untracked local
  corroboration; no non-capture dependency is untracked.
- `git diff --check` passed, and explicit checks of both new untracked Markdown
  files found no trailing whitespace and confirmed final newlines. Scoped
  `git status --short` shows only these two new files for this lane; nothing is
  staged, committed or pushed.

No unchanged-code Go suite or emulator run is needed for this documentation-only
lane; the root owns integrated offline regression execution and final
coherent-tree validation. The note also retains already-present shared
checkpoint timeout/death coalescing and F32 ShowTimer checks as mechanism evidence
without adding Sleeper missions to the main-story acceptance count.

## Read-only review of emerging offline tooling

The root subsequently requested review of the explorer and constraints workers'
code for false confidence, without editing their files. The explorer's full
branch replay now retains one JavaScript VM until an explicit reopen; its state
key conservatively includes replay history, revision, durable receipts, complete
pending output, logical clock and action budgets. Reverse reachability carries
unknown/bounded frontiers to their predecessors. These choices preserve closure
state and do not misclassify a search limit as a closed-model trap.

Two concrete review findings were sent to the owners and root:

1. The first Shadow circular-gate fixture changed only supplied gate/endpoint
   Booleans, leaving the production definition identical. That tested predicate
   rejection but could not catch an actual omitted/moved upstream gate output.
   The owner is replacing it with an actual script mutation and delivered-command
   prerequisite. Root independently identified an intermediate mutation's wrong
   command relation: the BAP final effect also opens the gate, so renaming an
   early output to final was not a valid withheld-opening mutant. Final review
   must preserve the real effect relation and ordinary retreat state.
2. The first constraints qualifier accepted any known qualified evidence path
   for any external fact. A timed-platform source could thereby qualify support
   despite its explicit support limit. The owner added `Evidence.Supports`
   fact-key binding and `TestKnownSourceCannotQualifyUnprovedGeometry`.

A temporary Go overlay probe used the old expected Allowed result while the
owner's correction was landing; it instead returned Unknown for the unsupported
support claim, demonstrating the counterexample no longer reproduced. Its stale
expectation failed intentionally; this was not a current package regression.
The temporary overlay was removed and no owner source was edited. A subsequent
normal targeted run passed:

```sh
go test ./v2/internal/missionconstraints \
  -run '^TestKnownSourceCannotQualifyUnprovedGeometry$' -count=1 -v
```

The [constraints report](../notes/offline-mission-constraints.md) accurately keeps
six models/fourteen actions separate from whole-mission feasibility. It states
that caller values are not automatically authenticated, previous endpoint facts
cannot seed later occurrences, and all fifty full-route boundaries remain open.
Corpus-review advice also requires canonical definition/source hashes, passing
test outcomes and explicit restored-state scope: a passing negative-control test
can contain an intentionally defective script, and historical delivered commands
are not current live authority.

## Later delegation: corpus implementation and final report

The explorer owner subsequently delegated
`v2/internal/missionexplore/corpus.go`,
`v2/cmd/mission-state-explore/main.go` and meaningful corpus controls to this lane.
The root retained coordination and full-source validation; the explorer kept the
search kernel, production triage and collector. This supersedes the initial
documentation-only ownership above without changing its offline-only scope.

The runner now rejects changed canonical source/capabilities/ActivityHash and
restored prefixes, preserves the seed's original instance/owner, checks runtime
and collector fingerprints against the current tree, and compares every original
state hash, emitted command vector and exact expected error. Original issue times
remain exact under the injected command clock. Same-ID and durable-reopen branches
also compare final pending outbox and durable receipts. A failed baseline cannot
inflate headline completion. No-op injected callbacks and observed interruption
clearing are recorded separately; original Drain/Reload history remains unobserved
and explicitly limited. Normal Go formatting and expanded control flow replaced
the initial dense draft.

All eight focused corpus controls passed. The first bounded run had zero baseline
mismatches but three policies with unexpected diagnostic errors. Independent
producer triage established invalid pre-created restart and new-scene-before-Ready
orders; these are skipped with explicit prerequisite reasons. No production policy
was changed to accommodate them. The [minimized original errors and producer
review](../captures/ps3/analysis/20261016-offline-mission-regression/exploration-error-triage.json)
remain retained. Inventory's new canonical cold Restoration/Ishtar scenarios closed
the two genuine seed gaps without snapshot stitching.

The final collection passed with 1,039 opens / 36,452 events and no truncation.
The bounded CLI run completed with 69 policy groups / 63 verified baselines,
60 baseline synthetic completions, 957 trials and 41,153 dispatches. It has zero
baseline state/command/error mismatches, zero mandatory replay-property failures
and zero unexpected diagnostic errors after triage. The compact offline-derived
[exploration report](../captures/ps3/analysis/20261016-offline-mission-regression/exploration.json)
has SHA256 `6e87a9f601af8eb68c86b74fb5883be8474b5e151a0e6a53286ae1e39de41847`.
Raw collector traces stay ignored; no emulator or remote host ran.

Independent inventory review verified all 69 policy IDs / 117 retained aliases
against the inventory and all 50 requested primary IDs/source hashes. The primary
set has 49 baseline command completions (14 strikes + 35 stories) plus Guardian
script postgame; its adapter completion remains outside this runner. No primary
is missing a canonical seed or has prefix-only coverage. All 100 primary baseline,
100 retransmission and 100 durable-reopen checks pass. The primary diagnostics
retain 140 interruption-clearing effects across 36 missions, 72 no-effect events
across 24 missions and 184 skipped prerequisite cases. Only 9 of 42 declaring
missions have baseline wipe/checkpoint dispatches; no broad recovery pass is
inferred from injected events.

The [final readable report](../notes/offline-mission-regression.md) records the
remaining actor/timer/interaction categories, nonprimary seed gaps, independent
feasibility limits and reproduction commands. The root reports passing current
format/diff review, full actual-source-root Go suites and pinned staticcheck.
Preexisting untracked standalone Go capture fragments prevented using `./...`
literally; all actual tracked source roots are checked without moving/deleting
those preserved artifacts. No files are staged, committed or pushed by this lane.
