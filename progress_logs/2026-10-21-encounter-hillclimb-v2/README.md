# Broader-input encounter refinement — 2026-10-21

This continues the [first actual Sol loop](../2026-10-21-encounter-hillclimb/README.md).
Expanding the evidence and evaluator exposed a real dependency error in the
previous six-of-six candidate. Two additional **GPT-6.1-Sol/high** calls then
improved the isolated implementation. Serving mission files remain unchanged.

## Results

| Candidate | Squad count vectors | Recorded gate action | F5 marker/argument changes | Miniboss request error |
|---|---:|---|---:|---:|
| Previous round 2 | 6/6 | Rejected: candidate controller disabled | 0/6 | 24.479 s early |
| Round 4 | 6/6 | Admitted; advances toward warbase | 0/6 | 6.227 s early |
| Round 5 | 6/6 | Admitted; advances toward warbase | 2/6 | 6.227 s early |

All retain the captured strict squad-request order. Wave 3 remains 3.947 s
early; its announcement inherits that error. Wave 2 is restored at the imposed
cutoff, so matching its cue is not independent onset validation. The two new
announcement controllers also match their captured context references.

Round 5 passes **eleven declared controls**: duplicate packets, shifted epoch,
VM reopen, recorded-action admission with a state effect, no action, early
action, late action, and four separate removals of required quota-completion
messages. Round 2 fails all four action-related checks despite its six matching
population vectors. These are candidate implementation checks, not additional
retail recordings or proof of native causal equivalence.

Open the [interactive comparison](index.html), [round-5 feedback](round5/feedback.json),
[control results](round5/checks.json), and [joined event ledger](round5/ledger.json).
The [previous candidate's broader evaluation](round2-broader/feedback.json)
is the negative control showing why counts and request ordering were insufficient.

## The new counterexample

The original replay consumed 510 C06 packets and omitted C12 incidents. The new
fixture retains those same C06 bodies plus **35 original C12 bodies**; no gameplay
events are synthesized in the baseline. Independent native decoding establishes:

1. Both wave-3 quotas are exhausted by relative time 131.622 s.
2. At 149.874 s, retail sends interaction event2805 for token5b54c09c. Both its
   subject and player identity match the explicit fixture character. The authored
   binding resolves to the gate controller, `33ccb0f0:F4:22`.
3. Object interaction/motion observations and presentation changes follow.
4. At 156.101 s, retail first requests `sq_miniboss [1]` and backup `[1,1]`.
5. Their recorded consumption follows much later.

The previous candidate required those later cohorts to clear before enabling
the gate, so it could not accept the real earlier action. The offline runtime
now retains actual candidate F4 enable state and refuses the action through a
disabled controller; it does not inject an unconditional `strike.interaction`.
The new candidate enables the gate after the earned three ambushes and releases
the optional later cohort from the owned action. Its packet-level identity and
admission have a [small independent fixture](../../v2/internal/bap/testdata/encounter-workbench/gate-interaction.json).

This ordering is consistent with the
[mission transcript](https://www.destinypedia.com/The_Garden%27s_Spire),
[CheatCC walkthrough](https://www.cheatcc.com/guides/destiny-guide-walkthrough/area-04-mars-26/story-18-the-garden-s-spire/),
and [Port Forward walkthrough](https://portforward.com/games/walkthroughs/Destiny/The-Gardens-Spire.htm):
clear the ambush, use Ghost at the large gate, then encounter enemies beyond it.
The guides supply qualitative order, not controller identities or exact counts.
Authored positions put the later cohort near the recorded interaction and away
from the earlier wave-3 spawn area. This alone does not identify a door plane,
actor species, or the precise native release predicate.

## Actual model rounds

**Round 4 — 190.43 seconds.** A fresh Sol job received the previous candidate,
joined ledger, source bindings, guide summaries, earlier spatial/package data
and the second-video observations. It removed the later cohort from the mandatory
pre-gate set, released it on the admitted gate action, and retained quota-based
retirement without blocking subsequent travel. It removed the old automatic
`sq_exit_*` release at this action because the bounded capture does not witness
it. Those bindings remain; their later activation is unresolved. This is a
scope-limited research patch, not evidence they should be removed everywhere.
See [analysis](round4/analysis.md), [hypotheses](round4/hypotheses.json), and
[cumulative patch](round4/candidate.patch).

**Round 5 — 192.99 seconds.** Another fresh Sol job received the expanded
presentation comparison and shared sequence helpers. It added wave announcements
2/3 at their corresponding squad-release transitions, using durable presentation
intent and typed sequence commands. It preserved context references94/95 without
claiming their spatial/audio meaning, and opted those two controllers into stopped
cold initialization. It declined to assign the alarm stop and three narrative
cues to guessed events merely to improve the score. See
[analysis](round5/analysis.md), [hypotheses](round5/hypotheses.json), and
[cumulative patch](round5/candidate.patch).

Both official CLI calls exited successfully and changed no immutable inputs.
Their prompts, candidate sources, receipts, logs and input hashes are preserved.
All model edits remain isolated from the serving mission implementation.

## Harness improvements

- **Broader original-input replay.** The extractor retains all C12 envelopes.
  The offline runtime reuses production interaction/combat decoders, records
  unsupported observations, and checks explicit ownership and candidate F4
  authority before dispatching an interaction. Transport admission and physics
  remain stated premises. Decoded combat victims are not fabricated squad deaths.
- **Joined evidence, not just residuals.** `encounter_evidence.py` combines native
  generation-scoped consumed quota with retail demand, object observations,
  incidents and presentation changes. A candidate's dispatched quota is not the
  retail oracle. Its query command supports bounded investigation of a gap.
- **Packet-order regression.** One TCP frame contains a terminal quota in an
  earlier BAP message at record index2, then another message at record index1.
  Sorting globally by record index loses the terminal. The ledger preserves
  message order, and a [native excerpt](quota-order-fixture.json) tests this.
- **Automated controls and feedback.** `encounter_trial_suite.py` runs one candidate
  binary through the baseline and controls, then emits compact feedback, an
  interactive comparison, an evidence ledger and hashes. Prerequisite probes
  remove the exact BAP message, preserving other messages in the same TCP frame.
  Collateral records in the removed message are disclosed.
- **Separate presentation grading.** Missing F5 changes are now explicit findings.
  Marker/arguments, context-reference equality, timing and audible playback are
  separate dimensions. Matching two markers cannot hide four missing cues or
  turn an unresolved playback-source meaning into a proven one.
- **No single success score.** A candidate can match population vectors yet reject
  real actions. Coverage expansion is an experiment step before fitting residuals.
  The earlier six-of-six result remains intact as history, with its narrower limits.

## Remaining boundaries

The two residual timing gaps remain unresolved. The post-action interval contains
device and sequence changes, so a copied 6.227-second timer would hide possible
prerequisites. Four presentation changes remain missing: `seq_alarm` stop and
`seq_d_o2_s065`, `seq_d_o2_s07`, `seq_d_o3_s01` starts. Marker equality does not
establish audible timing, audio content or runtime source semantics.

The optional cohort is issued once. Warm retained authority and durable VM reopen
are exercised; **cold authority restoration can omit surviving optional enemies**.
Individual survivor identity/health/position is not reconstructed. The candidate's
new stopped cue initialization also does not recover interrupted playback age.
These are explicit experimental limitations, not production recovery claims.

One admitted scene and one target-bearing action are supported by this trial
suite. Early/late actions are labelled counterfactual streams, not validated
alternative player paths. Quota-removal probes exercise declared prerequisites;
they do not independently prove all of retail's conditions. The original capture
has already supplied feedback, so it is not a held-out accuracy evaluation.
Independent video B is qualitative corroboration with unpinned version/difficulty.

An additional untrained continuation scan through capture frame59000 found no
later positive request for these gatehouse `sq_exit_*` controllers; it does show
later narrative/world transitions. That is a narrow observation, not full-mission
coverage or proof those squads are unused. It was not fed into the candidate's
initial decision and was not replayed across an unmodeled bubble transition.

## Reproduce and validate

The retained [replay fixture](replay.json) pins the original545 C06/C12 bodies and
explicit character ownership. Its independent reference remains
`progress_logs/2026-10-21-encounter-workbench/retail.json`. The reusable extractor
reproduced every input byte, identity and timestamp with `--include-incidents`.
Original capture/decryption provenance remains in that earlier report.

Apply the round-5 cumulative patch to an isolated copy of serving revision
`d93b5ec744ffb6f552d15bb2ca24fda57c712979` with the updated offline harness,
then build `v2/cmd/encounter-replay`. Run the suite command documented in
`tools/README.md`. No API login, RPCS3 or live server is needed for evaluation.
Model generation separately uses `encounter_model_trial.py` and the existing
official CLI login. Go archival copies have `.go.txt` suffixes so evidence does
not become another compiled package.

Compilation and Go checks ran in isolated source copies on a3950x because the
local disk remains nearly full. No shared game process or emulator was controlled.
Focused Python tests cover native message order/generation, missing presentation,
context mismatches, action admission reporting and mutation provenance. Go tests
exercise original interaction bytes against disabled/enabled authority and wrong
ownership, plus existing mission-explorer, squad-generation and Gardens Spire
cases on unchanged serving mission sources. Detailed results are in
[validation.json](validation.json). No commit, push or deployment was performed.
