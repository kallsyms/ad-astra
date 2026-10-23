# Sunless Cell analysis — 2026-10-22

Two missing narration controllers are now requested once at source-qualified
Crypts traversal boundaries. The patch adds `crypts-entry` and `crypts-banter`
presentation capabilities, one F29 adapter binding and seven lines of mission
policy. It leaves encounter population and gameplay effects unchanged. The
coordinator integrated the two [shared entries](shared-map-entries.json) and
full shared fixture rows after checking exact controller/configuration/sequence
identity.

## Source and audio review

The installed narrative registry `822c64ec` has 16 controller identities, 34
audio descriptors/banks and 53 unique decoded WAV identities (56 package stream
tags). The [mission bundle](../../assets/strikes/sunless-cell/mission-bundle.json.gz)
and [catalogue bundle](../../assets/strikes/sunless-cell/catalog-bundle.json.gz)
retain source scopes and media aliases. The existing script requests arrival,
Asylum runes, first accepted battery, cell descent and the post-boss outro. It
does not request the Crypts guidance or corridor banter.

Primary recording `ETfPdyxnD34` and secondary `aulT5TxiYuQ` show the Taken King
route from Mausoleum through the Founts, Asylum batteries/defense, Hanging Crypts,
pit descent, boss fight and completion. Platform and exact installed patch remain
qualified. The full route was sampled coarsely, then route/subtitle frames near
audio passages were inspected. The [Prima walkthrough](https://primagames.com/news/destiny-taken-king-sunless-cell-strike-beat-darkblade)
from September 2015 corroborates this encounter order. The
[Ishtar transcript](https://www.ishtar-collective.net/transcripts/the-sunless-cell),
recorded in 2017, corroborates dialogue context and optional passages but is not
an installed PS3 timing or callback oracle.

`637197380.wav` supports the stronger energy-marker guidance at matched-landmark
intervals 561.18–564.73 s in primary and 808.22–811.77 s in secondary. The optional
Eris banter `1050437733.wav` supports 653.20–668.80 s and 1006.14–1022.00 s.
Secondary also supports the preceding Ghost line `683688917.wav` at
1003.38–1004.40 s. Independent frames show the Crypts passage and subsequent
Hive corridor/combat context. These support intervals are not audible onsets,
reference-zero offsets are extrapolations, and video time has no registration
to the synthetic driver clock.

The [reviews](reviews.json) explicitly promote 18 asset observations after
checking coherent landmark support, same-reference shuffled-time controls and
visual/subtitle context. All 486 raw observations remain in the
[ledger](audio-ledger.json.gz), including weak, unreviewed and unmatched rows.
No scalar threshold automatically selects a positive identity. The rune scan
media remains ambiguous between controllers `:5:1` and `:5:3`; the existing
multi-line runes controller remains a compatible source.

The [bank review](bank-review.json) verifies 32 direct paths from primary
`CAkEvent` through `CAkActionPlay` to matching `CAkSound.sourceID`. Only these
paths gain verified start direction in the [derived bundle](qualified-bundle.json.gz).
Descriptor stream membership alone does not earn that flag. This proves a
possible start path, not native speech priority, selected alternative or
audible playback by the new runtime.

## Authored boundaries and retained uncertainty

Bounded extraction independently verified four configuration tags against the
manifest-selected package blocks. The new Crypts entry binding is
`458998cb:29:35`, configuration `812764c2`, with one source
`458998cb:55:64` (bubble reference). The existing bridge binding is
`458998cb:29:37`, configuration `812764c5`, with one source
`458998cb:58:67` (volume). Both are ordinary scenario `81270086`, map 3/Current
24. The existing descent `:29:38` source was also verified. Pit approach `:29:36`
was inspected but gained no new producer. Source hashes and raw spans are in
[trigger-source.json](trigger-source.json) and the independent test fixture.

Crypts entry guidance requires earned Asylum completion, current Crypts ownership,
`cell_intro` phase and the owned entry callback. Banter uses the existing first
bridge callback while still in `cell_intro`. The association of these source
boundaries with dialogue is explicit reconstruction. Nearby package predicates
could have owned the original cues; sparse frames and names cannot settle that
question. Existing bridge population demand remains unchanged.

The banter controller contains a client-owned dispatch-kind-2 tree with three
dialogue groups. The patch starts that one controller and does not request its
children independently or invent a server choice mask.

The distinct boss-death media `1060251811.wav` has supported identity in both
recordings, including a secondary Mission Complete frame with the matching
utterance. Its separate controller `822c64ec:5:12` remains an explicit gap.
Starting it with the existing `:5:13` outro would require unresolved native
speech priority/budget and could change or drop lines. No server speech queue,
timer, presumed FIFO policy or simultaneous new producer was added. The optional
pit approach line, reminder/alternate policy, native-owned wave announcement and
loading narration remain ungraded.

## Music review

The scope includes both source-linked global music controllers `:5:14/15`,
descriptors `816572e3/816572da`, banks `816572e7/816572e8`, with 24 unique
references. Parsed banks contain music tracks, segments, switch/sequence
containers, state/switch actions and play/stop actions. Controller parameter
tables do not identify their native eligibility or state producers.

All six additional catalogue references were also searched in both recordings,
including source-linked wave announcement and shared alarm/chant contexts.
Music peak maxima were four distinct landmarks in each recording; extra
catalogue maxima were three. Support remained weak or scattered and no music
identity was reviewed as positive. [Music review](music-review.json) retains
candidates and controls. Failure to match does not prove silence or justify
removing existing behavior; no music argument mask or producer was guessed.

## Actual runtime checks and controls

The isolated final source tree is
`a3950x:/tmp/d1-strike-audio-repair-20261022-sunless-cell/source`. It executes the
registered mission, production `spec.Effects` and actual sequence authority
projection. The declared driver admits Wizard clear contracts, both separate
rune ACKs, all four defense waves, Crypts entry/bridge/descent, native classified
fixed-boss terminal and Results. It is not retail packet replay. One prefixed
`D1_AUDIO_RUNTIME_JSON=` test-log line is parsed offline; no report-path
environment flag was added.

The final check ran:

```sh
go test ./v2/internal/game ./v2/internal/bap \
  -run 'Test(SunlessCell|OrdinaryStrikePresentationSourceAndColdRegistration)' \
  -count=1 -v
```

All 14 top-level tests and their subtests pass, including four new audio tests.
They cover no cue in a prior scene or on Crypts scene admission, wrong volume,
stale scene/observation epochs, actual cold constructor/serializer refresh,
duplicate and reconnect retained sequence age, persistent store reopen, owned
Crypts death/retry, and no ordinary narration in the separate sword quest. The
existing captured native Darkblade terminal regression, earned checkpoints and
all 14 cold source registrations also pass.

Each audio feedback run uses the immutable ledger and declared coverage:

```sh
python3 tools/encounter_audio_evidence.py evaluate \
  --ledger progress_logs/2026-10-22-audio-rollout/strikes/sunless-cell/audio-ledger.json.gz \
  --candidate progress_logs/2026-10-22-audio-rollout/strikes/sunless-cell/runtime-final.json.gz \
  --coverage progress_logs/2026-10-22-audio-rollout/strikes/sunless-cell/trusted-controller-coverage.json \
  --out progress_logs/2026-10-22-audio-rollout/strikes/sunless-cell/feedback-final.json.gz
```

| Actual candidate | Compatible output | Missing within coverage | Unknown coverage |
| --- | ---: | ---: | ---: |
| Original production | 11 | 5 | 2 |
| Final repair | 16 | 0 | 2 |
| Banter removed | 13 | 3 | 2 |

Every evaluation also retains 468 unscored observations. Original and repaired
drivers reach Results; cue removal does not silently change encounter completion.
A separate wrong-volume mutation causes the real projection negative assertion
to fail. All mutants ran only in owned remote scratch. The final source was
restored byte-for-byte and the focused regression reran successfully. See
[controls](controls/controls.json) for hashes and compressed logs.

This establishes offline output compatibility and the declared boundary
invariants. It does not establish original callback causality, alternative
selection, live selected-account F5 writer order, audible emulator playback or
fresh native gameplay acceptance. Existing assisted native acceptance in
`notes/sunless-cell.md` remains historical evidence for its exact frozen build.
No RPCS3, live server, commit or push ran in this pass.
