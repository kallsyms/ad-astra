# Argon video-to-script comparison — completed 2026-10-18

Gemini 4 Argon High produced useful timestamped observations and plausible
asset associations, but neither generated implementation passed its held-out
capture check. These candidates are research artifacts, not production changes.
No RPCS3, live server, or gameplay validation was used.

## What was tested

The official `agy` CLI reported `gemini-4-argon-high` for both conversations.
It received the complete [Guardian walkthrough](https://www.youtube.com/watch?v=ZPjk3nulFu8)
and [Garden's Spire walkthrough](https://www.youtube.com/watch?v=6z7JGuC9hj8),
delivered as consecutive sections of sampled video plus matching audio. All
eight Guardian and seven Spire MP4/WAV pairs had successful media tool results.
That establishes delivery, not independently verified perceptual completeness.
Video was sampled at one frame per second; audio was continuous within each part.

Each model could directly edit an isolated copy of current gameplay code with
both target missions' presentation policies removed. Objectives, prerequisites,
existing collision dispatch and mechanical choreography remained. Five static
exports per mission supplied controller bindings, sequence metadata/subtitles,
parameters, sensors and encounter relationships. These exports remained unchanged.
Other missions and generic framework implementations were available as examples.

Captures, original target presentation code, tests and research notes were held
out. Candidates were frozen before testing, and no oracle findings were fed back.
This is not the historical original naive implementation, nor an unaided one-shot:
CLI interruptions required resumes, and prolonged analysis required separate
observation and implementation turns. Guardian needed a final explicit instruction
to stop discovery and write its patch. [All continuation prompts](continuations.json)
are preserved. See [receipt](receipt.json) for controls and isolation limitations.

## Results

| Check | A Guardian Rises | The Garden's Spire |
| --- | --- | --- |
| Frozen candidate compilation | Pass | Pass |
| Distinct captured presentation controller names referenced by start commands | 23/26 | 18/21 |
| Existing bounded capture regression | Fail: weapon-grant controller pair | Fail during command validation |
| Additional behavior checks | 3/11 selected collision boundaries match; production control 7/11 | All six mission tests fail at initial readiness |
| Separately labeled diagnostic repairs | None | Six gameplay checks pass after framework repairs and one test normalization; capture semantics still fail |

Controller-name coverage is a static inventory measure, not execution coverage,
spoken-line recall or accuracy. Some captured controllers are optional or unvoiced.
The Guardian denominator excludes nine retained choreography controllers.
The collision probes are bounded initialized cutoffs, not whole-mission replay;
missing predecessor events, timing or companion requests can explain misses.
Neither candidate nor production emitted duplicate presentation on repeated
probe inputs. A successful probe test process means observations were collected,
not that all comparisons matched.

## Guardian: adjacent hooks are not interchangeable

The real weapon-grant path should publish F5 controllers 19 and 23 together:
the rifle cue and an armed loot-cache sequence. The candidate publishes 19 and
music controller 0, delaying controller 23 until a later combat hook. This fails
`TestGuardianWeaponGrantKeepsIdentityAndRetriesPublication`; expected injected
write-failure and fixture persistence warnings are not additional discovered bugs.

Several existing collision associations moved to adjacent gameplay hooks:

| Controller | Current capture-backed producer | Candidate producer |
| --- | --- | --- |
| 14 | Weapon approach | Weapon objective |
| 15 | Weapon objective | Ghost activation |
| 28 | Divide entry | Divide introduction |
| 31 | Ship objective | Dock boss |

These changes account for four lost matches in the selected probes. They are
producer differences, not independent proof of audible errors: a native sequence
can be armed before its dialogue plays. The candidate did sometimes recognize
that distinction, including prearming volume-dependent cues. Its inferred arming
windows nonetheless differ from the recorded server.

The model added two named collision hooks but did not add the three narrative
collision inputs selected at frames 987, 1722 and 2873. At frame 2246 the probe
uses the first of two incidents, another reason not to treat these cutoffs as
complete causal replay. [Candidate observations](evaluation/guardian-candidate-collision-results.json),
[production control](evaluation/production-collision-results.json) and
[capture failure](evaluation/guardian-capture-check.log) preserve the evidence.

The final coding turn also degraded the written evidence. Its earlier
[38-entry observation ledger](observations/guardian/cue-ledger.json) places the
rifle prompt around 440–442 seconds and the equipped-rifle comment around
448–450 seconds. An independent [448-second frame](spotchecks/guardian-448s.jpg)
supports that observation. The final 15-entry ledger moves pickup to roughly
465 seconds and puts playable revival at 182–225 seconds, well before the
observed playable section around 370 seconds. It misidentifies controller indices
and invents supporting paths/helpers. For example, `seq_d_o2_90` is index 19,
not 32. The runtime code resolves names through helpers, so an incorrect report
index does not automatically imply that same incorrect index is transmitted.
The original ledger is not exhaustively verified either; preserve it instead of
silently accepting the rewritten account.

## Spire: framework errors conceal a separate semantic failure

The frozen candidate emits a scene-owned landing cue before `ctx.state.scene`
exists. All six `TestGardensSpire*` tests fail at `activity.ready`. It also adds
presentation names to the BAP adapter without registering them in the game
definition's command capabilities. The bounded capture test stops on an
unsupported `encounter.activate/presentation/seq_d_o3_s07` command.

A separate coordinator diagnostic copy skipped only the new early landing cue
and registered the candidate's own new command names. One existing test then
misclassified an additional presentation command as a combat restart because it
asserted the total pending-command count. Normalizing that assertion to retain
the same gameplay state and exactly one non-presentation `refresh` made all six
gameplay tests pass. This is a useful test-quality finding, not permission to
remove the progression invariant. Neither production nor stripped baseline had
failed those six original tests.

The repaired diagnostic copy still fails the capture contract. Retail updates
music controller 1's choice mask from 1 to 3 while preserving activation age,
then starts fresh VO controller 30. The candidate emits 30, 2, then 1, all with
empty argument vectors. Its shared helper preserves controller 1's age but
clears its arguments. Controller 2, `seq_music_ascent`, is assigned to the visible
Spire transformation; the recording activates it near completion instead.
See [diagnostic observations](evaluation/spire-diagnostic-observations.log),
[framework adjustments](evaluation/spire-diagnostic.patch) and
[test normalization](evaluation/spire-diagnostic-test-normalization.patch).
This repaired variant is not the original model candidate.

The model identified the small native volume for the terminal cue, but omitted
controller 10 because it found no F29 player trigger. The capture arms 10 with
controller 9 earlier. A missing F29 does not mean the server cannot arm a sequence
whose native condition controls audible onset. An independent
[443-second video frame](spotchecks/spire-443s.jpg) confirms the terminal/prompt
observation, but does not identify the required server publication boundary.

## What this establishes and what to change

This trial supports using Argon to propose video annotations and candidate asset
matches. It does not establish reliable automatic trigger placement or production
code generation. Two missions, sparse video and bounded checks cannot establish
whole-mission accuracy or a general model ranking. Video/capture build equivalence
was not independently pinned, and exact activation differences need native gating
analysis before being labeled audible regressions.

The next experiment should:

1. Freeze the timestamped video ledger before coding; corrections become explicit
   amendments. Keep observed media facts separate from inferred IDs and producers.
2. Supply a compact package-derived catalog and generic sequence/framework contract:
   native delays/volumes, argument choices, activation age, scene ownership and
   command registration. Keep unresolved semantics explicit.
3. Let the coding stage run ordinary lifecycle, capability and gameplay tests.
   This trial withheld all tests and deferred compilation until freeze, denying
   feedback that would have caught Spire's simple integration errors.
4. Validate reported IDs and paths automatically; do not trust model reports as
   provenance. Distinguish server arming, client conditions and audible onset.
5. Freeze again, then evaluate against hidden captures. Preserve any diagnostic
   repairs separately and report bounded coverage instead of a global score.

[Workflow findings](workflow-findings.md) expand these recommendations.
[Frozen Guardian patch](candidates/guardian/implementation.patch) and
[frozen Spire patch](candidates/spire/implementation.patch) apply to the stripped
baseline, reconstructed from revision `d93b5ec744ffb6f552d15bb2ca24fda57c712979`
using [source-baseline.patch](source-baseline.patch). Freeze manifests retain
hashes of the exact evaluated files. Original observation ledgers and final
candidate reports are deliberately both retained; all model-authored claims
remain subject to the qualifications above. Bulk video and CLI traces stay local.

The archived [collision probe](evaluation/guardian-collision-probe.go.txt) and
[input extract](evaluation/guardian-inputs.json) are one-off research evidence,
not additions to the production test suite. To reproduce, place the probe in an
isolated `v2/internal/bap` test workspace and adjust its absolute research paths.
