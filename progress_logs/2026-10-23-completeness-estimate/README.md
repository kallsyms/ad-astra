# Completeness estimates: what can currently be measured

The third pass converging is not a completeness measure. Its126 corroborated
versus89 unresolved decisions were deliberately selected research questions,
not a census of enemies, dialogue or music. Do not turn that ratio into a game
fidelity percentage.

## Existing evidence: concrete illustrative estimates

[Measurements](measurements.json) and the [reproducer](measure.py.txt) derive:

| Activity/dimension | Represented | Coverage | Exact denominator |
| --- | ---: | ---: | --- |
| Guardian: observed squad identities |16/17|94.1%|Unique F1 identities with positive original retail demand; prior15 definitions plus the accepted Dock successor. |
| Archive: authored mission squads |39/45|86.7%|Ordinary mission-registry F1 groups; six follow groups have unresolved ordinary activation. |
| Archive: qualified observed VO assets |12/16|75.0%|Distinct reviewed speech assets with source-qualified audio observations. |
| Archive: same VO, recording occurrences |12/17|70.6%|The same missing speech asset occurs in two recordings; this is not the preferred content-coverage denominator. |

These are deliberately different measures, not comparable global scores.
Guardian's remaining observed group is the garage exit; its catalogue has65
F1 groups, but public/context/variant candidates without ordinary demand must
not inflate the denominator. Archive has four separately accounted fixed-actor
owners. Its six unresolved follow squads are not six proven retail omissions.
Positive server demand is not proof of allocation or rendered enemies, and
covering a group once does not cover its later waves, quantities or schedule.

Archive's VO result is a reviewed subset, not exhaustive transcript coverage.
The missing qualified assets correspond to controllers6/10/12/13. The comparison
checks compatible controller output, not native audible playback or correct
causal timing. It leaves410 unscored audio candidates/unmatched observations and
three unresolved music bindings outside that percentage; those are not410
missing dialogue lines. The later passes retain these implementation choices.

World's Grave demonstrates a stale-evaluator hazard: its old aggregate driver
skips startup, so the score fell13→7 when original captured startup ownership was
corrected. The newer original-input check proves the moved activations. That
score must not be presented as a real loss of dialogue completeness.

## Useful per-activity scorecard

Use ordinary Director activities as the principal scope; distinguish installed
version/voice actor, difficulty, alternate quests, player count and edited videos.
The six film activities own their audiovisual content and should be reported
separately from replicated in-world cues.

1. **Enemy content:** unique confirmed ordinary combat cohorts represented,
   known omitted cohorts and unresolved source candidates. Keep F1 demand,
   F2 fixed actors and transport/performance owners separate. Where originals
   permit, additionally score cohort occurrences and requested quantities, then
   event-relative wave order/release timing. Never count candidate tier rows as
   enemies or a ship pilot as another combat group.
2. **VO content:** form a complete transcript/subtitle utterance inventory for
   each qualified recording, map utterances to installed assets/controllers and
   classify represented, missing, unresolved or film/client-owned. Deduplicate
   repeated recordings, distinguish intentional repeats and alternative dialogue,
   and avoid counting several subtitle lines in one clip as unrelated producers.
   Publish mapped/total as evidence coverage, represented/total as observed-content
   coverage, and correct-event/represented as a separate trigger measure. Mapping
   uncertainty stays visible instead of being silently removed from the denominator.
3. **Music:** measure both episodes/transitions and duration. Report identified
   music episodes versus all confirmed music episodes, implemented source-compatible
   controller/choice paths versus identified episodes, and how much music-present
   time has reference-supported identity. None alone establishes native audible
   parity; client State, eligibility, playlist transitions and release behavior
   still matter.

Do not average these into one universal percent. A boss loop can dominate a
length-weighted score while every travel cue is missing. An activity with an
original capture and another with one ambiguous video have different evidence
coverage even if their represented fractions are equal.

## Music segmentation proposal

A whole-video music-presence map supplies the independent denominator that the
existing reference-first fingerprint search lacks. A spectrogram is useful,
but speech, gunfire, ambience and music all change its appearance. Proposed
workflow (not executed in this estimation pass):

- Estimate music/speech/effect presence across the complete mission audio, with
  confidence and overlap rather than mutually exclusive labels. A detector such
  as [YAMNet](https://www.tensorflow.org/hub/tutorials/yamnet) is a starting point,
  not a calibrated Destiny detector; audit representative mixed-audio intervals.
- Use spectral/chroma change and recurring-pattern analysis to propose music
  boundaries and recurring sections. [Librosa's temporal segmentation tools](https://librosa.org/doc/0.11.0/segment.html)
  provide these primitives. Corroborate boundaries with a second recording and
  explicit uncertainty around masking, commentary, crossfades or edited cuts.
- Join those episodes to the already-extracted reference assets and Wwise paths
  with `tools/audio_landmark_match.py`. An obvious music episode with no known
  match is an unknown identity, not silence. Use actual positive match support;
  reference-zero extrapolation is not the beginning of audible music.
- Align by encounter/objective events, then compare against real script output.
  Keep content, trigger, choice and onset/transition judgments separate. One
  uninterrupted cue can contain several client-owned musical sections, so a
  spectral change does not automatically require another server command.

No whole-video music-presence denominator currently exists in the inspected
receipts, so a numeric music completeness percentage is **unmeasured**, not0%.
Sparse fingerprint hit counts cannot substitute for that denominator.

## Validation and scope

The reproducer recalculated the inventory and unique-asset counts, retaining
source hashes and the explicit Guardian second-pass adjustment. Current producer
code and the accepted original-input correction were inspected. No server code,
existing evidence or independent oracle was changed. No new Go suite, RPCS3 run,
waveform extraction, music segmentation or full transcript alignment was performed.
A complete53-gameplay-activity matrix requires the normalized inventories and
music denominator above; these examples are not an extrapolated overall score.
