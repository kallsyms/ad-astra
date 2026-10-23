# Package audio → walkthrough matching, October 21

This is an offline feasibility experiment, with **actual extracted game audio
matched against two independent Garden's Spire walkthroughs**. No emulator,
server or mission-script changes were used. It extends the video/encounter
reconstruction work; it does not close presentation timing coverage.

## Result

Spectral landmarks identify a Ghost line in both recordings and a music passage
in both recordings. Video A additionally supports two other music assets and
repeated wave-announcement audio. This is sufficient evidence to add audio
matching to the reconstruction workflow. It is not a measured recall or
precision benchmark for the complete game.

| Reference | Video A offset | Video B offset | Evidence |
| --- | ---: | ---: | --- |
| Ghost `MS05_0190_gho`, WEM `434121284` | 674.563 s | 568.889 s | 21 / 14 distinct matching landmarks, distributed over 3.019 / 2.368 s |
| Warbase music WEM `195351545` | 975.168 s | 789.525 s | 35 / 52 landmarks, distributed over 35.643 / 31.463 s |
| Warbase music WEM `32257437` | 1022.746 s | unresolved | 27 landmarks over 57.400 s in A |
| Warbase music WEM `456461211` | 1092.243 s | unresolved | 24 landmarks over 3.785 s in A |
| Cabal announcement WEM `352461209` | 529.113 s; 622.063 s | unresolved | 17 / 8 landmarks over 4.969 / 1.440 s in A |

**Offsets extrapolate reference sample zero.** They are not measured audible
onsets, controller start times or server trigger times. Consult the support
intervals in [video A results](video-a-matches.json) and
[video B results](video-b-matches.json). A further announcement candidate at
1019.751 s in A has eight landmarks over 5.944 s and needs visual/event-context
review. The weaker announcement candidates should not be promoted to mission
triggers on score alone.

For example, the B music evidence actually occupies **796.677–828.140 s**;
789.525 s is a back-projection. Trimming, loops, entry points and crossfades can
make that distinction material. Neither recording shares the original packet
capture's clock. There is no universal video/capture offset.

The B frame at 570 s independently displays the matching Ghost subtitle while
the player is in the inventory menu. This explains why image-only inference
could miss an audio cue near the encounter's end. The visual check was manual;
this pass did not implement or benchmark automated subtitle OCR/fuzzy matching.

Most of the other 23 decoded references produce zero, one or two scattered
fingerprint collisions. These are not detections. One time-shuffled null per
reference produces peaks of 1–3 landmarks for the stronger cases above. That
control destroys temporal alignment while retaining fingerprint frequencies;
it is not a calibrated false-positive probability. The known-position noisy
mixture control is recorded separately in [control.json](control.json).
It recovered the known 7.3-second insertion within 9 ms, with 14 landmarks
versus one for an unrelated-noise reference. An initial arbitrary assertion
requiring more than 30 landmarks failed. That count is not an established
acceptance threshold; the tool deliberately reports support without a pass
label or probability.

## Actual PS3 resource chain

Starting from the existing source-qualified F5 bindings and sequence metadata,
six descriptors lead to six Wwise banks, six auxiliary `80800714` resources and
23 streamed WEM files. All 35 payload tags passed compressed-block verification
against manifest `71b93e17069eeaa6288da7ceb4abc12a295fe5dea887dd33d8de1a875d3203c0`.
See [integrity](integrity.json), [payload hashes](payload-inventory.json), and
[selected descriptors/controllers](selected-bindings.json).

For these six descriptors of class `8080080a`:

- `+04` resolves to an actual Wwise **event ID**, rather than a media filename.
- `+08`, when non-null, resolves to a second event with stop actions. These
  events can also change state or play a release sound; do not model this as
  merely muting a stream. Native use of this field remains to be traced.
- `+1c` references auxiliary class `80800714`; its semantics remain unresolved.
- `+20` references a `BKHD` soundbank, version **89**, big-endian on PS3.
- The array at `+24` references streamed audio tags. Their package reference
  values equal Wwise media IDs found in the bank's track/sound objects.
- All 23 streams have big-endian `RIFX/WAVE` framing and decode as Wwise custom
  Vorbis using vgmstream. No manual waveform header guessing was needed.

These relationships are verified for this cohort, not an exhaustive audit of
all descriptor variants. Existing metadata-export unknown fields were not
globally renamed based solely on this bounded pass.

Specific useful chains:

- `seq_d_o2_s065` → entity `80d00a77` → descriptor `80d00abc` → event
  `708e0904` (`MS05_0190_gho`) → bank `80d060cb` → WEM tag `80d060cd`,
  media ID `19e02a44` / `434121284`. Its subtitle is independently joined by
  bank `80d00ac9`, hash `708e0904`.
- `seq_music_warbase` → entity `80d00a66` → descriptor `80d00aaf` → event
  `14177eb1` → bank `80d00ac7` (`mars_m5_cue1`). Four media IDs are referenced:
  `10571ed5`, `0ba4d3f9`, `01ec359d`, `1b350b9b`. There are several track and
  segment objects, including multiple tracks referring to the same media.
- Gatehouse `seq_wave_announce1/2/3` all use entity `80d00aca` → descriptor
  `80d00acc` → event `8f29e00a` (`cabal_wave_spawn`) → bank `81657355`.
  The event has a random container selecting three media IDs with an
  avoid-repeat count of one. It is **not three distinct wave voice lines**.
- `seq_alarm` and `seq_alarm_mesa` share descriptor `80d00ad5`. The secondary
  event stops an active object and plays a separate sound. Matching one alarm
  file does not identify which controller/context produced it.

The [bank summary](bank-summary.json) retains object IDs, event/action links,
source IDs, trims and segment timing fields. Full XML, generated TXTP and raw
audio remain ignored scratch. Wwiser reports **one 24-byte unparsed region** in
the warbase music switch structure and missing buses without the global init
bank. Some resulting switch-tree leaves are suspicious. Therefore its generated
default TXTP is not an authoritative reconstruction of all music states, and
this pass does not assign the matched music to a particular F5 argument mask.
Media identity matching does not depend on that unresolved branch parser.

## Reproduction and sources

- A: <https://www.youtube.com/watch?v=6z7JGuC9hj8>
- B: <https://www.youtube.com/watch?v=VCHnQnq8nRI>
- Fetch actual audio (`140`, AAC in M4A in these trials), not the earlier
  video-only `134` downloads. Keep sample zero aligned with the source video.
- vgmstream release `r2117` decodes the original streams to PCM WAV.
- wwiser revision `08e937b649bc7007c234bbd59e34a41d5eef3b38` parses the banks.
- audfprint revision `cb03ba99feafd41b8874307f0f4e808a6ce34362` supplies the
  landmark extractor. The result files also hash its Python source files.
- `tools/audio_landmark_match.py` downmixes/resamples to 11025 Hz, extracts
  landmarks at density30, and ranks coherent query-minus-reference time
  offsets with ±1 frame tolerance (hop 256/11025 s). It records distributed
  support and shuffled-time controls rather than declaring a top match correct.

```sh
python3 tools/audio_landmark_match.py \
  --audfprint /path/to/pinned/audfprint \
  --query /path/to/video-a.wav --references /path/to/decoded-wems \
  --output /path/to/new-results.json
```

The local extraction request and scripts were retained under ignored
`.d1/research/20261021-audio-matching/`; remote bulk evidence was created under
`/tmp/d1-audio-matching-20261021` on the authorized research host. These are
reproducible caches, not durable dependencies. Tracked hashes and selected
resource IDs are the provenance. A localized-package filename bug was fixed in
`verify_package_tag_blocks.py`: `_0283_en_1.pkg` must be included in package
selection and retain its language suffix when resolving an older block patch.

Primary technique/tool references:

- [audfprint](https://github.com/dpwe/audfprint): landmark matching for noisy excerpts.
- [vgmstream](https://github.com/vgmstream/vgmstream): streamed game-audio decoding.
- [wwiser](https://github.com/bnnm/wwiser/blob/master/doc/WWISER.md): event/action,
  media, stem, segment and transition relationships.
- [AudioLabs subsequence alignment](https://www.audiolabs-erlangen.de/resources/MIR/FMP/C7/C7S2_SubsequenceDTW.html):
  chroma/CENS plus subsequence DTW is a possible fallback for differing musical
  mixes or arrangements. It was **not** evaluated in this pass.

## Next harness integration

1. Build a mission-scoped subtitle/event/media index, retaining every controller
   sharing a line or stem. Match OCR/caption text with normalized exact text,
   then fuzzy candidates; retain frame-bracketed first/last visibility. Spoken
   onset, subtitle onset and controller activation are separate observations.
2. Add these audio occurrence records to the video event ledger. Models should
   inspect disagreements and missing evidence, not guess musical identities.
3. Preserve a graph from server controller through authored sequence delay,
   Wwise event, game-sync state, segment, trim and media. Fix/qualify the bank
   parser gap before using switch paths as an oracle.
4. Compare the occurrence with actual nearby visual events in **both videos**.
   Test alternatives such as room entry, quota completion, interaction, a
   retained sequence's delayed action, and beat/segment-quantized transition.
   Temporal proximity alone is not causation.
5. Score asset identity, observed time support, controller/variant ambiguity and
   causal-trigger evidence separately. Use known negatives, reused stems,
   different game/voice versions, missing audio, ducked mixes and repeat/loop
   cases when expanding the benchmark. Do not fit a server timer to a musical
   transition delay that the client already owns.
