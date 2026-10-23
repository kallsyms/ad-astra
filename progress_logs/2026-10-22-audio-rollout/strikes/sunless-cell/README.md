# Sunless Cell audio feedback repair — 2026-10-22

The ordinary strike now requests the installed Crypts guidance and corridor
banter at owned authored boundaries. Existing arrival, rune, first-battery,
cell and outro cues retain their producers. Combat, doors, rune interactions,
boss progression and completion remain unchanged. Sword-quest narration remains
separate; ordinary node 288 is the validation target.

| Cue | Installed controller | Reconstructed owned boundary |
| --- | --- | --- |
| Crypts guidance | `822c64ec:5:7`, `seq_hss_pan_030_10` | Crypts entry, `458998cb:29:35` |
| Corridor banter | `822c64ec:5:8`, `seq_hss_pan_030_20` | Existing bridge, `458998cb:29:37`, before descent |

The first trigger has an authored bubble-reference source; the second has a
volume source. [Source evidence](trigger-source.json) pins independently
extracted configuration hashes and raw source arrays. Their dialogue
association remains reconstructed. The client sequence owns its alternatives;
the server does not select or duplicate its dialogue children.

Two recordings support 18 audible asset observations. The final real runtime
emits compatible controllers for 16; two observations of the separate boss-death
utterance remain outside covered producers. Baseline compatibility was 11, with
five missing observations. No new death-utterance producer was added: its
scheduling relative to the existing outro is unresolved.

The full declared driver reaches Results through 23 steps, with seven F5
emissions. Four new audio tests and existing Sunless/native terminal/checkpoint
and cold registration checks pass (14 top-level tests). A wrong-volume mutation
fails the real projector negative check. Removing banter still completes the
declared gameplay flow but loses three compatible audio observations. Final
source was restored and the focused regression passed afterward.

Both source-linked music banks (24 unique streams) and all six additional
catalogue references were searched in both recordings. No music identity or
state producer was promoted. See [analysis](analysis.md),
[hypotheses](hypotheses.json), [music review](music-review.json),
[validation](validation.json) and [controls](controls/controls.json).

Final evidence: [audio ledger](audio-ledger.json.gz),
[runtime](runtime-final.json.gz), [feedback](feedback-final.json.gz),
[baseline feedback](feedback-before.json.gz) and
[banter-removal feedback](feedback-banter-removed.json.gz).
Raw media, subtitle text and frames remain ignored on the remote host.
This is an offline repair and source review, without a new native gameplay or
audible client validation.
