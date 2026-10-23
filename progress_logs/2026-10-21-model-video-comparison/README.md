# Image-based mission reconstruction comparison — 2026-10-21

This experiment compares GPT-6.1-Sol, GPT-6-Astra and Claude Opus 5.5 through
Codex/Claude CLI using the same retail Guardian Rises and Garden’s Spire videos
as the preceding Flash study. [Study design](study-plan.md) records the inputs,
conditions, held-out checks and limitations. The trial is in progress.

There are two outputs per candidate: an event/causal narrative and a movement/
location narrative with candidate source references. No production source edits
or emulator testing are involved. Bulk frames and CLI streams remain ignored.

The source videos are:

- [A Guardian Rises](https://www.youtube.com/watch?v=ZPjk3nulFu8)
- [The Garden’s Spire](https://www.youtube.com/watch?v=6z7JGuC9hj8)

The initial matched comparison uses 390–509 seconds from each. Contact sheets
retain every one-second sample; their 3×2 layout does not reduce the original
640-pixel frame width. Audio is not supplied; subtitles and visible HUD state
are distinct from unheard sounds. Additional footage, if processed, is reported
separately from the matched comparison.

## Complete-video expansion — in progress

The user also requested both entire videos with all three models. The
[working full-video index](complete-videos/README.md) links each model's event,
causal and movement narratives. Counts are publication snapshots; unfinished
lanes are labeled explicitly. The controlled excerpt results remain separate.

## Completion addendum — 2026-10-21

The comparison is complete: all three models processed both entire videos
(81 full-video chunks), alongside 33 excerpt/format executions and three focused
reviews. All 117 requested experiment executions have outputs; all six full-video
lanes have complete source-sample coverage.

Start with [findings and recommendations](findings.md), then the
[six complete narratives, movement estimates and causal accounts](complete-videos/README.md).
[Execution summary](execution-summary.json) and [input integrity](input-integrity.json)
record coverage and provenance. [Source/semantic review](semantic-review.json)
retains concrete corrections separately from the original answers.

No audio was supplied: these runs measure visual/subtitle reconstruction, not
music or audio-only VO. Native source associations are hypotheses unless separately
verified; no model established an exact player trajectory. No production code or
RPCS3 state was changed.
