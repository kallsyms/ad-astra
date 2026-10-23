# Full-script audio-feedback canary — October 22

Five successful **GPT-6.1-Sol/high** CLI jobs repaired an isolated, deliberately
incomplete and wrong presentation candidate. The final candidate passes 24/24
declared full-script/projector checks, the original retail wake serving
regression, and 11/11 bounded Iron Line controls with 6/6 captured squad vectors.
These results establish an offline implementation loop, not whole-mission
native parity or audible playback.
The serving mission sources are unchanged. No emulator, deployment, commit or
push was performed.

## Scope and controls

Both initial workers received identical Garden's Spire gameplay sources, all
361 prior image-only observations spanning the twelve chunks of video A, full
mission sequence/controller metadata and the expanded static audio package.
The audio condition additionally received actual extracted-media matches
against videos A and B, raw support intervals, bank summaries and ambiguity
guidance. Both workers reviewed insertion/travel, tower, Iron Line, warbase,
Eye/boss, claim, completion and Results. This is review of a complete recording
through existing annotations; it is not a new end-to-end video annotation or
an audio waveform listening benchmark.

The original replay remains **545 actual C06/C12 inputs from Iron Line only**.
It must not be described as a full-mission replay. A separate full-script
driver executes the real registered JavaScript and production effect projector
using explicitly synthetic admitted gameplay events. It reaches completion
and Results, with early/duplicate interactions and native-shaped lifetime
witnesses. It does not run client physics, scene admission, the serving writer,
inventory/quest acceptance, or audible playback.

The [seed manifest](seed-manifest.json) records five mutations: two omitted
wave announcements, wrong tower VO, omitted owned-wake VO, and incorrect music
arguments/prerequisite. The expectations were hidden from both initial CLI
workers. They derive from original captured controller co-publication, installed
content joins and the qualified tower/wake contracts, rather than byte-for-byte
restoration of the starting source. Worker workspaces could read their prepared
evidence only; the repository, previous candidate workspaces and the other
condition were denied by sandbox policy. Remote access was prohibited except
for the fixed build broker in subsequent feedback rounds.

## Initial paired result

| Candidate | Declared presentation checks | Gameplay checks | Music restoration |
|---|---:|---:|---|
| Deliberately wrong seed | 1/7 | 14/14 | Wrong mask 1 |
| Video/package worker | 6/7 | 14/14 | Omitted |
| Video/package/audio worker | 6/7 | 14/14 | Omitted |

One initial negative presentation check was vacuous: the full driver did not
actually emit refresh before owned wake. Excluding that check gives 0/6 for
the seed and 5/6 for both repaired candidates. It is preserved unchanged in
the initial receipts, and a separate explicit production-effect probe adds the
missing counterfactual coverage below.

Both initial workers repaired tower/wake identities and wave 2/3 controller
intents, and removed the wrong music update. Neither reconstructed the correct
wake music mask. Thus the paired comparison shows **no additional executable
repair from audio** in this one trial. The audio worker independently documented
positive content occurrences and shared-controller ambiguities, including the
Ghost line playing while the second recording shows inventory. That is useful
evidence, not a measured improvement in native causal accuracy.

The [blind receipt](blind/receipt.json) records 332.52 seconds; the
[audio receipt](audio/receipt.json) records 313.66 seconds. Both changed only
allowlisted mission sources, with no immutable-input changes. An initial CLI
Node wrapper failed before model execution; the native official Codex binary
was used for all completed calls. Its [failed launch](launcher-failure/receipt.json)
does not count as a model round.

## Actual runtime feedback

The [feedback worker](audio-feedback/receipt.json) actually invoked the immutable
broker before and after its source edits. Its
[before receipt](audio-feedback/runs/before/receipt.json) reports 20/21 checks;
the [after receipt](audio-feedback/runs/after/receipt.json) reports 21/21.
This round received the normalized 41-reference ledger, recovered native bank
semantics and a new original retail wake capture segment. Its improvement is
therefore **audio/native-bank/capture-feedback-informed**, not an audio-only
gain. The original ordinary activity 197 capture shows retained music marker/start
tick while arguments change 1→3; mask 3 allows bits 1+2 and does not mean Wwise
state 3.

The model added the music update as a durable one-shot at owned wake. The
original capture's serving regression then passed, but independent review
identified missing earned steady-state restoration. The
[explicit refresh probe](feedback-prewake.json) passed both premature-music
negatives and failed earned-wake restoration (2/3). This is a real implementation
regression caught by expanding coverage; a passing main-path score did not close
the task.

The [restoration correction](restoration/receipt.json) actually ran its broker
from 23/24 to 24/24 checks. It moved music back into state-derived restoration
while retaining narrative one-shot suppression. The added probe tests a restored
earned snapshot directly through the production projector; it is not a transport
reconnect or cold-client playback-age test.

The existing selected-account writer regression then caught another defect:
the model had moved the wake VO command before the encounter that publishes
music. Direct projector tests had not covered this ordered-outbox behavior.
The [final order correction](order/receipt.json) changed only the JavaScript,
actually reran the failing broker, and then passed both the 24 checks and
`TestVenusMarsRetailSpireWakeRetainsMusicAgeBeforeVoice`. The
[final build log](order/runs/after/build.log) preserves the three executed Go
tests. Thus the final checks cover missing content, premature projection,
earned restoration without duplicate VO, and captured publication order/age.

The [final original-input suite](final-suite/checks.json) retains all eleven
controls and all six count vectors. Its [comparison](final-suite/index.html)
still shows only 2/6 captured Iron Line presentation changes matched; four
unresolved cues and the prior timing residuals remain. The 545 inputs are the
same bounded encounter stream, not evidence for the remaining mission regions.
The final hardened audio evaluation reports five possible emitted bindings and
two occurrences outside declared coverage. All event-action roles, audible
compatibility and video/driver clock registration remain unresolved. See
[validation](validation.json) and [final audio feedback](order/final-hardened-audio-feedback.json.gz).

The broker's model-visible runtime output is feedback after the initial
comparison. Those results are no longer held-out accuracy validation. Its
synthetic step clock has no registration to packet/video clocks. The audio
evaluator deliberately leaves audible onset and causal predicate unknown.

## Candidate and reproduction

[Candidate hashes](candidate-hashes.json) identify the final four source files.
[The delta from the pre-seed round5 candidate](candidate-sound-delta-from-round5.patch)
isolates this sound-repair experiment. The
[cumulative serving-tree patch](candidate-from-serving.patch) also includes
**inherited population/gate changes from the previous hillclimb**; those are
not new audio repairs and are not required to run the strike workflow.
Nothing was applied to serving mission sources. Most successful repairs recover
deliberately removed behavior, so they are not claims of newly solved retail
semantics or generalization to another mission.

Each model round retains its prompt, input hashes, sandbox profile, official CLI
receipt, compressed event transcript, analysis, hypotheses and source candidate.
Feedback rounds additionally retain actual broker runs and frozen evaluator
versions. Bulk builds and complete replay outputs remain ignored on authorized
host a3950x under `/tmp/d1-spire-audio-canary-20261022-order`.
The completed local `/private/tmp/d1-spire-audio-canary-20261022` scratch was
archived on that host and removed after all 210 files and symlink targets were
verified; [the archive receipt](local-scratch-archive.json) records its location.
Paths in historical CLI receipts remain unchanged.

For a lightweight independent Go build tree, copy only `go.mod`, `go.sum`,
`internal/`, `v2/` and `testdata/` from that remote seed into a new owned directory.
Those sources total about 142 MB; sibling binaries and run outputs need not be
copied. Overlay the current local versions using `rsync -a --delete` for each
directory and copy current `go.mod`/`go.sum`. This removes canary-only tests and
restores current serving sources while reusing embedded catalogs and shared Go
caches. Keep the seed and canary outputs unchanged. Source overlays must include
all embedded script/content/web files, not only `.go` files. This is the affected
`internal`/`v2` build tree; it excludes unrelated capture-source archives and is
not a claim that a full repository CI run occurred.

Local Python compilation and `git diff --check` pass. All heavy Go compilation,
real-runtime evaluation and original-input runs occurred in isolated remote
copies. No emulator or game/server process was controlled; all owned CLI/build
processes completed. Serving mission files remain unchanged.

## Boundaries and rollout lesson

The complete recording ends at 1157.422 seconds; the last supplied image is 1156.
The initial prompt's 1179 upper bound was a metadata typo. Its frozen inputs
remain intact, and the feedback round corrects the declared scope. No extra
footage was fabricated.

The full-script path leaves route combat populations, some VO/alarm producers,
initial music mask 1, native Wwise eligibility/state, exact playback timing,
final-speech controller choice, interruption/cold-client playback age, quest
inventory acceptance and physical completion unproven. Random Cabal media is
shared by wave controllers; it cannot identify a wave. Media identity and
compatible descriptor/controller output do not establish primary-event action
reachability or runtime audio synthesis. The final stronger evaluator preserves
those uncertainties rather than treating file-zero offsets as server timers.

For ordinary strike work, preserve existing source-established producers unless
positive evidence contradicts them. Failure to rederive a cue, an unmatched
fingerprint or an unavailable view does not justify deleting production
behavior. Narrative one-shot suppression and music steady-state restoration
need distinct checks. Keep the complete main-path review and original-input
subregion evaluation explicitly separate.
