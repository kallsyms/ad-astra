# Audio-informed strike repair: integration synthesis

Status: all 14 ordinary strike reviews and combined validation completed.
This is an offline implementation/evidence pass, not a new RPCS3 playback pass.

## Controlled mission trial

The Garden’s Spire experiment used actual GPT-6.1-Sol CLI repair jobs against a
full mission script with five deliberately damaged presentation behaviors.
Both the initial video/package-only and audio-informed candidates reached 6/7
presentation checks and preserved 14/14 gameplay checks. The first paired result
therefore showed **no executable advantage attributable to audio alone**.

Subsequent executable feedback improved the candidate from 20/21 to 21/21,
then exposed one-shot music restoration and selected-writer ordering defects.
The final candidate passes 24/24 full-script/projector checks, the original
writer ordering regression, and all 11 controls over 545 captured Iron Line
inputs. It preserves all six captured population vectors. Only two of six
observed presentation changes in that bounded capture match; neither this
capture slice nor the reconstructed full-flow driver proves complete retail
presentation parity. The cumulative canary patch stays isolated because it also
contains earlier population/gate work outside this rollout.

See [canary report](canary/README.md), including the sound-only delta and actual
model execution receipts. The experiment demonstrates that the model can edit,
run feedback and repair mistakes; it does not establish an unattended solution
that needs no review or an audio-specific causal accuracy benchmark.

## Strike changes

Each report records source qualification, package joins, runtime results and
remaining uncertainty. All ordinary Director strikes are in scope; source
recordings of other variants are qualified as corroboration, not silently
adopted as ordinary-mode policy.

| Strike | Implementation outcome |
| --- | --- |
| [Nexus](strikes/nexus/README.md) | Add Dig Site and Overlook dialogue; use the owned overlook volume and an explicitly reconstructed earned Dig Site entry. |
| [Summoning Pits](strikes/summoning-pits/README.md) | Add landing and approach dialogue; move two existing announcements off coarse scene admission onto their own authored volumes. |
| [Fallen SABER](strikes/fallen-saber/README.md) | Add the boss introduction after the earned guard release; the client sequence owns its internal speech delay. |
| [Shield Brothers](strikes/shield-brothers/README.md) | Add four travel/approach cues; move tank dialogue to the owned reveal boundary. |
| [Winter’s Run](strikes/winters-run/README.md) | Add breach, communications and summon cues with earned-stage and reentry guards. |
| [Echo Chamber](strikes/echo-chamber/README.md) | Repair the existing capacitor cue’s missing normal-path producer. |
| [Shadow Thief](strikes/shadow-thief/README.md) | Add lift-field and upper-lift challenge cues at separate owned route volumes. Only one recording was available. |
| [Sunless Cell](strikes/sunless-cell/README.md) | Add Crypts entry and bridge banter; retain native sequence alternatives. |
| [Will of Crota](strikes/will-of-crota/README.md) | Move the existing boss instruction from the final chamber to the first Omnigul appearance volume after the earned Ghost door. |
| [Blighted Chalice](strikes/blighted-chalice/README.md) | Add travel and blight-warning cues at disclosed reconstructed earned boundaries, scoped to ordinary activity 335. |
| [Devil’s Lair](strikes/devils-lair/README.md) | Restore captured wave music masks and ordered cage-alarm/music cleanup using accepted current-generation retirement feedback; preserve activation age. |
| [Cerberus Vae III](strikes/cerberus-vae-iii/README.md) | No production change: missing post-boss speech is identified, but safe sequencing with the existing outro is unresolved. |
| [Dust Palace](strikes/dust-palace/README.md) | No production change: intermediate named sequences have empty action graphs; ending speech order and music selection remain unresolved. |
| [Undying Mind](strikes/undying-mind/README.md) | No production change: populated narrative paths already have producers; observed music does not establish the missing state/stop policy. |

## What the feedback can and cannot establish

Positive fingerprints and subtitle/package joins help locate a missing or
misplaced controller. They do not directly identify its server predicate.
Every repair still needs a source-qualified route, combat or lifecycle anchor
and tests of the actual mission/runtime output. Exact callback recovery and a
bounded best-effort reconstruction are reported separately.

The evaluator distinguishes an emitted controller, possible media binding,
qualified action compatibility and audible timing. Descriptor stream membership
alone earns no start/stop compatibility. Missing WAV hashes, unqualified
controller names and conflicting aliases fail closed. Video, capture and
synthetic-driver clocks remain distinct; unregistered timing is ungraded.
Loading narration outside a Ready-to-Results driver cannot be counted as a
missing gameplay output. Negative matches never justify deleting an existing
cue.

Music coverage remains weaker than VO coverage. The big-endian Wwise89 parser
correction made all 404 extracted banks parse without skipped tree regions,
and recovered bounded choice/media relationships. Music arguments are allowed
choice masks, not ordinal track numbers. Native eligibility, global State,
queued segments and stop/release events can still determine what is heard.
An observed ending segment is not permission to invent another argument bit.
Missing policy stays explicit rather than becoming a fitted server timer.

Native dialogue scheduling is also not a proven FIFO. Research found priority
deferral and eventual dropping when a scheduling budget is exceeded. We have
not yet joined the relevant default priorities/budgets to every controller.
Consequently, several positively identified post-boss lines remain unimplemented
instead of issuing two independent ending starts simultaneously.

## Workflow improvements retained

- Require a positive contradictory observation before moving existing behavior;
  preserve unmatched cues under incomplete source coverage.
- Use full immutable source identities and a reviewed scope before reporting a
  before/after score. Count unscored and unknown observations explicitly.
- Run the actual registered script, input adapter, projector and selected writer.
  A state flag or mocked effect list is not enough.
- Force a real publication when asserting that a cue is absent. An empty outbox
  or unrefreshed authority can make a negative test vacuous.
- Mutate or restore the intake script to show that the new assertion detects the
  defect. Preserve gameplay completion independently of presentation scoring.
- Test duplicate and stale events, wrong scenes/epochs, reentry, checkpoint retry
  and supported transport replacement. Retain music age and steady authority;
  do not replay one-shot VO as a restoration mechanism.
- Keep native action delays and random alternatives in their existing client
  sequence; do not emit every alternative or fit timers to one recording.
- Have a coordinator integrate shared controller maps and source fixtures,
  while workers own independent strike files and isolated test trees.

The reusable worker contract is [strike-worker-contract.md](strike-worker-contract.md).
The audio feedback interface and prompt are documented in the
[harness report](harness/README.md). Bulk media stays on the research host;
tracked evidence contains hashes, identifiers, compact results and qualifications.

## Final integration result

Eleven strikes have production repairs; three have reviewed no-change outcomes.
The shared narrative inventory grows from 53 to 71 controller bindings (18 new
bindings, not 18 spoken lines). Five existing producers were corrected or
completed, plus the Devil’s Lair music and cleanup changes. This is not complete
retail audio parity: music selection and several ending/late dialogue producers
remain explicit research gaps.

The final implementation passes `go test ./...`, pinned staticcheck and all 34
focused audio/evidence tests. The broader Python suite passes 650 tests with 14
optional skips. See [integration validation](integration/README.md) for exact
source hashes, commands, logs and environment limitations. No new RPCS3 audible
playback pass, commit or push was performed.
