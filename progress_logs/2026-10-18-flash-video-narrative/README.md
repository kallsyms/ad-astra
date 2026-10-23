# Flash video observations and spatial narrative — 2026-10-18

## Experiment design

Requested model: Gemini 3.8 Flash; the installed official `agy` CLI exposes
`gemini-3.8-flash-high`, which is used for every model call in this experiment.
No production implementation edits, RPCS3, live servers or gameplay driving.

The inputs are the same public walkthroughs as the preceding Argon comparison:

- [A Guardian Rises](https://www.youtube.com/watch?v=ZPjk3nulFu8): 1,414 seconds.
- [The Garden's Spire](https://www.youtube.com/watch?v=6z7JGuC9hj8): 1,157 seconds.

The existing media was already sampled at one video frame per second, with
continuous mono audio. This experiment changes the task and context granularity;
it does not improve the original sampling rate. Sparse video can miss brief
actions. Public uploads are not independently pinned to the PS3 package version.

Each video is split into 100-second core intervals with up to 10 seconds of
additional context on each side. Adjacent clips therefore share 20 seconds.
There are 15 Guardian and 12 Spire sections. Outputs use absolute source-video
seconds. The core interval is half-open, so duplicate overlap observations can
remain available without silently becoming additional events in the core timeline.

## Two separate tasks

The observation pass receives only its clip, matching audio, timing manifest
and task instructions. It records interactions, movement, visible enemies,
combat, objectives, doors, dialogue, music, cutscenes and menus. Speech is
paraphrased with optional short identifying fragments. It must distinguish a
visible spawn from an enemy first entering view, a prompt from an activation,
and temporal proximity from a proven trigger. Each clip uses a fresh conversation.

The spatial pass receives the frozen observations, footage, package-derived
geometry and the previous section's last estimated location. It must identify
visible landmarks, possible regions and feature associations, while preserving
uncertainty and explicitly correcting any inconsistent prior location. It cannot
rewrite the observation ledger. Conversations remain separate; continuity is
carried by a saved location record, not accumulated hidden chat context.

The supplied atlas contains authored trigger-volume polygons, activity/marker
points and selected placed object origins. It is **not a complete render mesh,
collision mesh or walkable map**. Generic dynamic instances and collectible
clusters are omitted from the compact landmark atlas. Object origins are not
player feet, and volume overlap does not prove connected floor or active sensors.
Overlapping phases remain separate. Scope `map_bubble = -1` stays unresolved.
Top-down sheets use X right, Y up and preserve source Z as height in JSON.

Known initial regions are the Cosmodrome highway outside the wall (authored
map 14) and Mars's Barrens (map 18). Exact initial player coordinates are not
supplied. The Guardian intro skeleton is a nearby authored landmark, not a
verified player spawn. The Guardian opening cinematic/menu sections and later
Tower footage remain in the observational breakdown; the spatial pass is limited
to the supplied playable mission geometry. Explicitly skipped sections are
recorded as coordinator decisions, not successful model localization.

No current mission code, presentation policy, subtitle catalog, capture oracle,
previous Argon output or gameplay route is given to either pass. Geometry names
can still bias a spatial match; a suggestive name is not independent evidence.

## Evaluation and preservation

Preserve the original chunk annotations and route outputs, rather than having
another model rewrite them into a polished final account. The coordinator checks
timestamps, core ownership, event/feature references, actual media tool delivery,
input hashes and selected original-video frames. Overlap consistency provides
another bounded check, not ground truth by itself. Exact coordinates and full
dialogue recognition cannot be validated solely from these checks.

Bulk media, original CLI streams and working scripts are initially under ignored
`.d1/research/20261018-flash-narrative/` and
`/tmp/d1-flash-narrative-20261018/`. Final compact evidence and conclusions are
added here after the candidates finish. Successful media delivery establishes
availability to the model, not exhaustive perception of every sound or frame.

## Completion addendum — 2026-10-18

The trial is complete: all 27 observation sections and 18 applicable spatial
sections have results. Nine explicit spatial skips cover Guardian preplay or
postmission material outside the supplied atlas.

Read [the findings](findings.md), then the [Guardian event timeline](guardian-timeline.md)
and [movement narrative](guardian-movement.md), or the [Spire event timeline](spire-timeline.md)
and [movement narrative](spire-movement.md). Raw chunk JSON, actual task prompts,
partial atlases, execution receipts, reviewed screenshots and experiment scripts
are preserved alongside them. Model output remains unchanged; review warnings
are separate. The observations include known factual errors and the spatial
outputs include incorrect map IDs, documented in the findings.

During spatial analysis, Spire sections 04–11 switched from a preceding model's
inferred location to its preceding video observation endpoint, leaving the map ID
unknown. The original chained outputs remain available. This was a workflow
adjustment, not a controlled comparison. Initial nested-sandbox failures and two
disk-interrupted observation writes were recovered as documented in the findings.

No production code was changed. No RPCS3 validation was run. These are supporting
research annotations, not an authoritative trigger specification.
