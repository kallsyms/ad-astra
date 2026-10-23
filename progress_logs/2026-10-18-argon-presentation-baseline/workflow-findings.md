# Workflow findings from the Argon baseline

This is a two-mission experiment with current gameplay code stripped of its
presentation policy. It is not a comparison of model families, a reconstruction
from bare map resources, or a demonstration of whole-mission retail parity.
The walkthrough build is not independently pinned to the PS3 capture build.

## Preserve observation before implementation

Require a written, timestamped cue ledger immediately after media inspection.
The initial open-ended runs spent substantial time exploring source without
writing observations or code. Spire crossed a context checkpoint in that period.
Separate ledger-only turns produced concrete artifacts. Guardian also needed
an explicit end to discovery before it began editing.

A later coding context can consume that ledger, scoped resources and API
contracts, reopening specific video sections when necessary. This avoids
repeatedly carrying the full video and broad source exploration together. In
Spire's logged responses, median response duration was about 59 seconds before
its first context checkpoint and 7 seconds afterward; this is an observed
association, not an isolated measurement of the cause.

The ledger should distinguish:

- What is seen/heard, its time interval and uncertainty.
- The apparent physical/gameplay event and alternative explanations.
- The exact asset/controller match and its evidence.
- The server's activation condition, native delay/condition and audible onset
  as three separate things. An unknown activation condition must remain unknown.

Neither successful media delivery nor the model's claim of 100% inspection
proves exhaustive perceptual coverage. Two independently inspected frames
support specific observations; they do not validate every timestamp or sound.
One-frame-per-second video cannot exclude a brief interaction.

## Supply a compact static interface

The broad exports led to schema guessing, failed dictionary/list assumptions,
large dumps and repeated code reads. Provide a schema guide and a compact
source-derived cue catalog: scoped identity, scene/phase placements, sequence
root, dialogue/audio children, native timing fields, volume references, argument
choice predicates, and linked input controllers. Keep raw exports available for
specific unresolved queries. Preserve distinct placements and unknown semantics.
Do not select this catalog from the existing presentation policy or held-out
capture, which would contaminate the reconstruction.

Names, overlapping bounds and video timing are useful hypotheses. They do not
establish a server producer. In Spire, the model correctly identified the tower
terminal's small native volume but omitted the cue because it found no F29
player-trigger controller. The held-out recording arms that F5 controller with
an earlier sequence. Absence of F29 is not proof that the server cannot arm a
native conditional sequence.

Similarly, an asset called `seq_music_ascent` was assigned to the Spire's visible
transformation. The recorded server activates it near completion instead.
Duration and a suggestive name are insufficient identification of its producer.

## Expose ordinary checks while hiding the oracle

This first trial excluded all tests and deferred compilation to a remote copy
after freezing. That preserved the presentation oracle, but also denied the
model ordinary framework feedback. A scalable setup should retain non-oracle
unit tests and a small source-qualified protocol/framework contract.

Useful automatic preflight checks are:

1. Join literal presentation calls to mission capability declarations and the
   adapter's permitted controllers. Spire updated the adapter but omitted new
   command capabilities.
2. Exercise creation, readiness and initial scene admission. Spire called a
   scene-owned cue before any scene existed, rolling back normal startup.
3. Check sequence argument arity and documented choice constraints. An empty
   argument vector is not a justified conservative substitute for unknown music
   choices. Keep argument updates separate from activation-age retention.
4. Replay original bounded inputs with independent prior state and compare all
   relevant emitted controllers, including order, stops, arguments and age.
   Whole-mission correctness still needs broader state/input coverage.
5. Keep presentation changes out of gameplay invariants. An existing Spire test
   expected exactly one new outbox command and misclassified an added VO command
   as a combat restart. A diagnostic version retained all progression checks and
   required exactly one non-presentation `refresh`; that check passed.

Freeze the initial candidate before oracle evaluation. Preserve ordinary
framework repairs and any oracle-informed revisions as separately labeled
variants. Do not report a repaired or tuned version as the initial blind result.

## Audit the artifacts, not just the CLI result

Gatekeeper initially blocked startup. Later runs encountered authentication
errors; official same-conversation resumes worked without extracting tokens.
One print wait limit produced an empty `SUCCESS`; other runs produced complete
artifacts/final text alongside `ERROR`/401 and exit code zero. Completion requires
checking artifacts, final text, structured status and process termination.

Preserve requested/reported model IDs, source/media hashes, actual tool reads,
continuation prompts, candidate hashes and test output. The Spire report invented
media and export path spellings not present in its workspace. Use the receipts
for provenance; model-authored reports remain unverified claims until checked.

The initial sibling sandbox used `/tmp` whereas tools canonicalized
`/private/tmp`. Original-repository denial was verified, but the initial sibling
denial was ineffective. Continuations corrected it. Tool audits found no observed
cross-trial or oracle reads. Some CLI command summaries are truncated, so this
is an audit qualification rather than a claim of perfect filesystem isolation.

## Final finding: make the observation ledger immutable

Guardian's coding turn replaced its 38-entry observation ledger with a 15-entry
version containing incorrect timestamps, controller IDs and provenance paths.
The earlier ledger's rifle timing is supported by the independently inspected
448-second frame; the replacement moves that event and misplaces playable revival.
The code resolves named controllers, so report-ID errors must be checked separately
from actual emitted IDs. Both ledgers are preserved in the [comparison](comparison.md).

Keep media observations read-only for the coding stage. Put asset matches,
producer hypotheses and implementation annotations in a separate artifact, and
require explicit evidence-backed amendments for any changed observation. Validate
controller IDs and referenced paths against supplied catalogs. This prevents a
polished final report from silently replacing more accurate primary observations.
