# Actual Sol encounter refinement — 2026-10-21

This follows the [baseline workbench](../2026-10-21-encounter-workbench/README.md)
with real **GPT-6.1-Sol/high** candidate edits, compilation, offline execution,
feedback and revision. Candidate mission changes remain isolated; no serving
mission file was edited, no RPCS3 was started, and nothing was deployed.

## Measured progression

| Candidate | Count matches | Other demand findings | Observed strict request ordering | End of bounded replay |
|---|---:|---|---|---|
| Original implementation | 4/6 | Two wrong vectors; one extra request | 8 preserved, 4 collapsed | `ambush-3` |
| Sol round 1, video/package evidence | 2/6 | Two wrong vectors; two later requests missing | 4 preserved, 8 unresolved because requests are missing | `ambush-3` |
| Sol round 2, capture feedback | 6/6 | No wrong, missing or extra positive requests | All 12 preserved | `gate` |
| Sol round 3, second-video review | Unchanged | Deliberately made no source edits | Unchanged | Same candidate |

The 12 ordering relationships derive from six controller requests in three
release batches. They are not 12 independent validations of retail prerequisites.
`gate` means the next Ghost-interaction objective is available in this bounded
domain replay, not that the physical gate opened or the mission completed.

The second candidate still requests wave 3 **3.947 seconds early** and the
miniboss **24.479 seconds early** relative to this retail recording. The initial
candidate requested the miniboss 98.353 seconds early. These remaining gaps are
reported rather than converted into fixed timers or counted as timing passes.

## What the models actually received and changed

The first fresh CLI job received 23 recording-A frames/geometry renders,
package-derived squad placement/member data, the prior spatial observation
ledger, and the existing mission JS/population/command-capability files. The
capture reference, current repository, other trial workspaces, SSH files and
session history were excluded from its readable paths. Existing implementation
constants were visible, so this is capture-blind refinement of a supplied
implementation, not reconstruction from an empty script.

**Round 1 — 197.39 seconds:** Sol proposed a provisional full-quota gate between
wave 3 and the spatially separate miniboss cohort. It split population projection
and updated command capabilities, preserving the checkpoint phase and deriving
restoration from durable cleared-group receipts. It left population counts alone
because the video/package evidence did not establish them. It explicitly labelled
the release predicate as uncertain. See [hypotheses](round1/hypotheses.json),
[analysis](round1/analysis.md), and [patch](round1/candidate.patch).

The candidate compiled, but never requested the miniboss: its inherited
`sq_wave_3_b` demand `[1,2,2]` exceeds retail's observed consumption `[1,1,2]`.
This was a useful result rather than a reason to restore simultaneous release.
A flat match score would have rated the candidate worse while obscuring the
earlier incompatible prerequisite.

**Round 2 — 211.58 seconds:** A new Sol call received the previous candidate,
its reasoning and compact evaluator feedback. It corrected `sq_wave_2_b` to
`[1,3]`, `sq_wave_3_b` to `[1,1,2]`, and set the unobserved backup2 demand to
zero for this ordinary-path candidate. It removed backup2 from the mandatory
clear set because the shared helper requires positive quota to earn a clear.
It preserved the new event-gated miniboss release. See
[hypotheses](round2/hypotheses.json), [analysis](round2/analysis.md), and
[patch](round2/candidate.patch).

These exact count corrections were **supplied by capture feedback**. They are
not counts independently discovered from video or placement-array sizes. Zero
backup2 demand is consistent with this bounded ordinary recording, not proof
that the authored squad is unused in every variant or run. The candidate remains
an experimental hypothesis, not an automatically approved production patch.

**Round 3 — 713.93 seconds:** A third fresh Sol call received the revised
candidate, feedback, and 26 images from independent recording B, including four
detail frames correcting an earlier cover-versus-door identification. It reached
a plateau verdict and left all supplied source files byte-identical. The CLI
finished successfully within its 720-second bound. See
[hypotheses](round3/hypotheses.json) and [analysis](round3/analysis.md).

B supports combat followed by gate availability and Ghost interaction. It cannot
identify every squad, prove complete actor clearance, or distinguish a timer from
another release prerequisite. Menu interruptions obscure possible arrivals.
The reviewer correctly rejected interpreting similar visible intervals in A and
B as a fixed spawn delay. It also caught an ambiguity: “episode B” in the earlier
recording-A spatial ledger is not recording B.

The candidate's quota-based release rule remains provisional: quota consumption
can include failed placements and non-death retirement. Matching quotas does not
establish that all enemies died. The changed population table also has no new
difficulty discriminator; variants sharing this implementation would inherit the
candidate policy. Those are reasons to keep this experimental patch isolated.

The next useful refinement needs a joined capture timeline of quota saturation,
actor allocation/terminal reasons, relevant trigger or sequence events, and the
first successor request. Where those joins cannot be recovered, inspect the
native activation consumer. Another model pass with the same evidence should
not be rewarded for inserting the measured timing residual as a delay.

## Harness changes prompted by the trial

1. **Strict request ordering, separate from count agreement.** Matching all
   vectors while requesting wave 3 and the boss together no longer looks equally
   good. Equal-time retail requests establish no order among themselves;
   first-observed active snapshots are censored.
2. **Outstanding-demand diagnostics.** Reports show current-generation consumed
   counts and any remaining quota. Old-generation counters are never borrowed.
   This explained why the first candidate's later requests were missing. The
   report calls this a bounded frontier, not a proved live deadlock.
3. **Behavioral controls.** Duplicate inputs, a shifted Unix epoch, a fresh
   mission-VM reopen after every input, no further feedback, and withheld wave-3
   feedback are evaluated independently of capture agreement.
4. **Inspectable phase and coverage.** The HTML exposes the final domain state,
   input coverage, request ordering and unfinished demand alongside timing gaps.
   Positive demand and zero-demand retirement markers remain visually distinct.
5. **Recorded model loop.** `tools/encounter_model_trial.py` pins Sol/high,
   records CLI events, enforces a wall-time bound, hashes immutable evidence and
   stores candidate outputs. Each round has a fresh context with explicit prior
   artifacts, so feedback exposure is reviewable.
6. **Explicit unverified dimensions.** Both JSON and HTML list actor births and
   deaths, native activation predicates, timers, audible presentation, physical
   reachability, checkpoint/transport recovery and whole-mission completion as
   unverified. A six-of-six count result cannot silently become a gameplay pass.

The first model's prose also confused F1 squad selectors/attachments with F5
presentation sequences. Round-2 feedback corrected that terminology. These
interpretation errors need review even when executable code compiles.

## Controls and their limits

The improved candidate passes all five declared controls:

- Duplicating all 510 packets preserves command output and final state.
- Shifting the epoch by 123,456 seconds preserves relative output and state.
- Reopening the real mission VM after every packet preserves output and state.
- With no additional input, only the independently observed cutoff demand is
  requested, and the domain does not advance beyond the cutoff phase.
- With packets containing wave-3-a feedback withheld, the candidate does not
  request the miniboss or backups.

Withholding removes **119 whole packets**, including collateral records. It
tests the candidate's declared full-wave prerequisite; it does not independently
prove that retail uses that predicate. The no-feedback probe has zero elapsed
time and does not establish timer liveness. VM reopen retains the admitted core,
authority and sequence proofs; it is not a transport reconnect, checkpoint reset,
wipe or multi-player test. Original code also passes the generic invariants;
its concurrent miniboss release violates the newly declared dependency hypothesis.

Neither a match nor one of these controls establishes actor death semantics,
physical reachability, playable completion, music/VO onset, or support for unseen
inputs. The original reference and old progress reports are unchanged. Exact
v1 harness source is preserved under `harness-v1/`, verified against the earlier
artifact manifest before further harness changes.

## Reproduction and artifacts

Open the [standalone interactive comparison](index.html) to inspect the improved
candidate's timeline, residual timing, demand, phase and coverage. Compact
evaluations are preserved for the [baseline](baseline-evaluation.json),
[first candidate](round1/evaluation.json), and
[second candidate](round2/evaluation.json). The third round changes no source,
so it inherits the second candidate's execution results rather than claiming a
new independent replay. [Control results](round2/checks.json) and
[control provenance](control-provenance.json) remain separate from count scores.

Start with the original ordinary mission source at revision
`d93b5ec744ffb6f552d15bb2ca24fda57c712979` plus the offline harness. Apply
`round2/candidate.patch` **in an isolated source copy**, then build
`v2/cmd/encounter-replay`. Replay the existing bounded
`progress_logs/2026-10-21-encounter-workbench/replay.json`; compare against its
unchanged `retail.json`. The ordinary mission source files remain unchanged in
the main workspace. Candidate Go source copies use `.go.txt` to avoid becoming
accidental Go packages under progress logs.

See `tools/README.md` for the control-generator and evaluator commands. Control
provenance records the withheld packet IDs and source digests. Bulk replay output
and screenshots remain ignored; compact per-round evaluations, candidate patches,
prompts, hypotheses, immutable-input hashes, CLI logs and receipts are durable.
Original input image hashes are retained; full videos and bulk prepared frames
remain research state. Their source identities and extraction context are in the
prior [spatial trial](../2026-10-21-squad-spatial-matching/README.md) and
[second-video study](../2026-10-21-spire-second-video/README.md).

Model execution uses the installed official CLI and existing login. The
[official iterative-repair example](https://developers.openai.com/cookbook/examples/codex/build_iterative_repair_loops_with_codex)
also separates structured review, edits and external validation. Here validation
is deterministic mission execution rather than a model grading its own answer.

The host's low local disk space required compilation/tests in isolated remote
source copies. No shared trial or live game process was controlled. No commit or
push was requested.

## Validation

- All three official CLI runs completed successfully with no immutable-input
  changes; each receipt records elapsed time and exit status.
- Both edited candidates compiled and ran through the real mission VM and
  production F1/F5 projection helpers in isolated source copies on a3950x.
- Nineteen focused Python tests passed, covering independent sparse capture
  decoding, reporting, HTML escaping, controls and presentation timelines.
- Go tests passed for `v2/internal/missionexplore`, `v2/cmd/encounter-replay`,
  and focused BAP Gardens Spire, native sparse-generation and squad-delta cases.
- Serving Gardens Spire JS, population definitions and command capabilities
  were checked byte-for-byte against HEAD and remain unchanged. This is a
  research/harness change, not a deployed mission fix or a full CI claim.
