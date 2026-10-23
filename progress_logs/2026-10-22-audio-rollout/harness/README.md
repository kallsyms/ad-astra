# Audio evidence feedback harness — October 22

`tools/encounter_audio_evidence.py` now supplies runnable evidence queries and
feedback to the real encounter replay and offline mission driver. It never
simulates the mission. The coordinating canary lane runs the actual Go VM and
production effect projection, including a Sol feedback round that invokes this
evaluator before and after edits. See [the canary evidence](../canary/).

The final [Spire ledger](spire-audio-ledger-v2.json.gz) joins the frozen
[41-reference source bundle](../assets/gardens-spire-mission.json.gz), both full
landmark searches, explicit prior identity reviews and the recovered native
music constraints. All five durable input hashes were checked. It contains
258 observations: seven reviewed supported reference identities, two unresolved
reviews, 237 unreviewed candidates and twelve zero-peak searches. New detections
from the expanded search remain candidates. Scores never auto-accept a match.
The [reviews](spire-reviews.json) explain the decisions and retain the manually
sampled subtitle at video B 570 seconds as a point observation, not an onset.

Earlier `spire-audio-ledger.json[.gz]` and `round5-audio-feedback.json` are initial
integration artifacts. Use the `v2` ledger and files named `final` for the
reviewed semantics below. Large raw audio, video, decoded WAVs and build state
remain ignored or on the authorized research host.

## Feedback meaning

Audible identity, runtime presence, action compatibility, argument constraints
and causality are separate dimensions. A matched reference WAV needs a matching
non-null package-derived decoded WAV hash before its controller binding can earn
any credit. Missing hashes retain unverified candidates. A known native key
cannot match a name-only output or coverage declaration. Candidate-provided
coverage is ignored; the evaluator takes a separate trusted watch-scope file.

A descriptor's stream array does not prove a stream is reached by its primary
event. The alarm is a concrete counterexample: its secondary event includes
Stop/Break and a Play of a separate release sound. Native use of that secondary
event remains unresolved. Descriptor-only relationships therefore receive
`possible_binding_emitted_unresolved_action_role`, including for marker255.
Strong `compatible_controller_emitted` requires independently qualified
`media_event_path_verified`, `native_audio_transition` and path provenance.
Sequence `action_role` is unrelated and cannot grant that credit. All current
Spire source rows retain unresolved event roles; none earns strong compatibility.

The music mapping constrains new native selections. A mask missing a media
choice's allowed bit excludes a **new** selection by that update. Retained
playback, a queued transition or playlist continuation may still produce it.
Multiple allowed bits require the highest independently eligible bit; numeric
ordinal interpretation is invalid. Full compatibility additionally needs an
independently anchored selection occurrence and the required Wwise State. These
are absent in current walkthrough-to-runtime comparisons, so audible occurrence
compatibility remains unknown. Mask0 is never treated as silence.

Every raw peak, distributed support interval, extrapolated sample-zero offset
and shuffled-time null is retained. Support intervals are not audible onsets.
Video, capture and synthetic driver clocks stay separate. Controller identities
join the capture ledger without a timestamp transform. No timer is fitted and
no causal or video-timing score is inferred from declared invariant checks.

## Executed integration checks

The [final archived round-5 replay feedback](round5-final-audio-feedback.json)
consumes genuine saved Go replay output: one supported announcement identity has
a possible emitted binding, six supported identities lie outside known replay
coverage, and 251 unresolved/unmatched identities are unscored. No media path
or audible timing is credited. This is re-evaluation of existing capture output,
not a new Go build or an independent recording.

The [seed driver feedback](canary-seed-final-audio-feedback.json.gz) and
[blind candidate feedback](canary-blind-final-audio-feedback.json.gz) consume
the canary lane's actual full-mission runtime artifacts. The seed's mask1 emits
the warbase controller but excludes newly selecting the supported choice2/4
media. The blind candidate removes warbase music and therefore has no matching
argument update to grade. Neither result receives audible/action compatibility.
These observations are distinct from the canary's scripted contract verdicts.

Focused Python validation passes 28 tests across audio evidence, packet-order
evidence, workbench and replay controls. Meaningful negative cases cover missing
waveform hashes, key/name substitution, secondary-release false credit, partial
watch coverage, high-score non-acceptance, absent versus multi-bit selection,
unregistered clocks, extrapolated offsets, source-only strike ledgers, immutable
input handling and CLI overwrite refusal. See [validation](validation.json).
No RPCS3 process, server, credentials, commit or push was used in this lane.

## Reuse

Build with `--bundle`, repeat `--matches RECORDING=PATH`, and optionally provide
`--reviews` and `--semantics`. JSON and gzip JSON are accepted. `query` supports
controller/reference filtering or recording-clock windows and returns preserved
video/spatial event metadata and frame paths. `evaluate` consumes actual Go replay
observations or a declared `offline_contract_driver`'s presentation emissions.
An optional trusted selection-context file can supply independently established
state/eligibility/occurrence evidence; candidate assertions cannot supply it.

The existing `encounter_trial_suite.py --audio-ledger ... --audio-coverage ...`
adds audio feedback to its actual original-input evaluation. `encounter_evidence.py
build --audio-ledger ...` retains the separate audio namespace. A source-only
strike build can omit `--matches`; package and visual evidence remain queryable,
and audible validation is explicitly `not_evaluated_no_supported_audio`.

The [worker prompt](../../../tools/encounter_audio_worker_prompt.md) and
[hypothesis schema](../../../tools/encounter_hypotheses.schema.json) require
immutable evidence, stable evidence IDs, audio/spatial/video hypotheses, actual
runtime commands after edits and retained alternatives. They protect native and
movie-owned audio, capture-backed producers and reconnect/checkpoint behavior.
Production cues require positive contradiction or a reviewed known defect before
deletion; incomplete evidence alone is insufficient. Intentionally defective
canary seeds are separate from production strike changes.

Remaining limits include unreviewed expanded detections, unresolved per-media
event reachability/native secondary dispatch, missing source-clock registration,
the music State producer and native eligibility, and driver traversal coverage.
No complete audible mission acceptance or retail causal equivalence is claimed.
