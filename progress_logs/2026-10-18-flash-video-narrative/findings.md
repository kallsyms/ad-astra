# Findings: Flash observations and spatial narrative

The smaller video sections produced a useful observational timeline. The spatial
pass produced plausible movement descriptions and landmark candidates, but also
confidently wrong native map identities. Use the observed events as another
research input; review geometric associations before using them in server logic.

This experiment uses Gemini 3.8 Flash High through the official `agy` CLI. Both
walkthroughs were divided into 100-second cores with 10 seconds of context on
either side, giving 27 overlapping clips. Video is the previously sampled 1fps
footage with continuous audio, not a higher-frame-rate source. No RPCS3, live
server, gameplay manipulation or production code changes were involved.

## Read the results

- A Guardian Rises: [event timeline](guardian-timeline.md), [movement narrative](guardian-movement.md).
- The Garden’s Spire: [event timeline](spire-timeline.md), [movement narrative](spire-movement.md).
- [Execution and structural audit](audit.json), [input integrity](input-integrity.json),
  [spatial review](route-review.json), [visual spot checks](visual-spotchecks.json).

## What was produced

- **A Guardian Rises:** 15 observation sections and 375 raw event records,
  including overlapping context, cutscenes, menus and the subsequent Tower visit.
- **The Garden's Spire:** 12 observation sections and 357 raw event records,
  including overlapping context.
- Each record distinguishes event kind, visible/audible/subtitle/HUD evidence,
  source-video interval, apparent surrounding activity and uncertainty. Speech
  is paraphrased; this is not a verbatim dialogue transcript.
- Separate spatial records describe travel and landmarks, propose source-feature
  matches, and retain unresolved locations. The supplied geometry covers the
  playable missions, not Guardian's later Tower visit; those sections still have
  observational movement summaries, with no map-based localization claimed.

The 732 raw records are not 732 distinct game events: overlapping clips and
separate modalities can describe the same occurrence. The readable timelines
trim intervals to each core and label continuations. Original observations are
preserved unchanged alongside the derived views.

## Useful detail in the observation pass

Guardian's output places the rifle prompt at about **07:20**, the pickup at
**07:24**, and the following rifle-use comment at **07:28**. The independent
444-second frame shows the rifle equipped beside the box; the 448-second frame
also supports the item/objective context. This avoids the earlier Argon coding
turn's drift of the pickup to roughly 465 seconds.

Spire's terminal section distinguishes:

| Source-video time | Model observation |
| --- | --- |
| 07:21–07:24 | Player approaches the tower control-room console. |
| 07:23–07:25 | Ghost suggests accessing the console. |
| 07:23–07:26 | Deploy Ghost prompt is visible. |
| 07:26–07:28 | Terminal interaction occurs and Ghost deploys. |
| 07:28–07:35 | Ghost scans the console. |
| 07:33–07:37 | Dialogue announces that the target was located. |
| 07:40–07:44 | Dialogue notes the enemies have been alerted. |
| 07:41–07:50 | Alarm sounds. |
| About 07:43 | Objective changes to Cross the Field. |

The 443-second frame independently supports the console/prompt context. The full
sequence and audio onsets remain model observations, not individually verified
facts. This granularity is useful for separating a proximity cue, interaction,
scan completion and alarm instead of assigning all speech to one broad objective.

Adjacent Guardian clips independently place the weapon-search cue at 396 seconds,
quiet warning at 403, further-enemies cue at 493, cache cue at 502, Cosmodrome cue
at 597 and dropship warning at 605. Selected shared cues differ by at most two
seconds; the jumpship detection differs by one second and a ship-cutscene line
by two. This is a selected overlap repeatability check, not a global accuracy
score. Two chunks also disagree by about two seconds on whether the loot chest
has already opened, despite agreeing on the loot confirmation. Such differences
should remain explicit when reasoning about triggers.

Small visual details can still be wrong: the Guardian pickup annotation reports
25/104 ammunition, while the retained 444-second frame reads 25/184. A correct
major event does not validate every number or descriptive detail attached to it.

A more important contradiction appears in the overlapping Spire combat clips.
The HUD really does announce Taken activity at 499 seconds, but section 05 then
labels the subsequent enemies as Taken, including a “Taken Legionary.” The
542-second frame instead shows a Legionary nameplate and ordinary Cabal actor.
At 597–603 seconds, section 05 says Taken Centurion/Legionary while section 06
says Centurion/Legionary; the 600-second nameplate supports the latter. The shared
timestamps agree while the classifications disagree. A world notification is
not proof of the faction or mechanics of the encounter currently in view.
See [observation review](observation-review.json) and the retained frames.

## Spatial matching and its limits

The Guardian route describes the highway, wall entrance, interior stairs,
weapon room, combat corridors, loot platform, Divide and jumpship hangar. Some
source anchors are useful candidates, such as the placed rifle and loot chest.
The output does not establish an independently registered camera/player path.
Bounds, object names and matching narrative context cannot by themselves prove
which volume the player crossed.

A concrete failure occurs in early Spire: the model labels the visible area
**Scablands**, but assigns it **map 26** with high confidence. The independently
retained ordinary route establishes **Scablands = map 1**. It then carries that
map-26 hypothesis into the next clip without correcting it. The initial route
also inserts map 20 between Barrens and Scablands; the prior qualified route
explicitly establishes that there is no direct Barrens18→Rubicon20 connection.
See [the held-out region check](heldout-region-check.json).

There are also proposed segments labeled Firebase Rubicon while carrying map 14,
which is associated with Rubicon Wastes in the qualified route. These are
region/ID consistency warnings; they do not independently establish an exact
physical transition instant. A displayed location banner, streaming bubble and
geometric boundary need not change at precisely the same frame.

The atlas deliberately supplied authored volume polygons, marker/activity points
and selected object origins, without current mission scripts or capture-derived
trigger policy. It did **not** supply complete rendered buildings, floor meshes,
camera pose registration or the verified human-location/native-ID alias table.
Consequently this is a test of matching against that partial representation,
not a demonstration that the model cannot navigate a fully reconstructed map.
Similar Cabal assets and generic names make false matches especially plausible.

The raw model reports sometimes call an association “verified” or say that a
volume “governs” an objective based only on the available names/context. Those
claims exceed the experiment's evidence. Source-feature IDs being valid does
not make their association with a video frame correct.

## Continuity change during the experiment

Guardian and Spire sections 00–03 used the preceding spatial result as context.
After the confidently wrong Scablands ID propagated, Spire sections 04–11 instead
received the preceding **video observation's visible endpoint and movement
summary**, with numeric map identity left unknown. Those later jobs ran
independently. Their instructions also emphasized bounded geometry inspection
and avoiding containment calculations for invented player positions.

The original chained results remain unchanged. No correct map IDs or expected
cue answers were fed back. This is a workflow adjustment, not a controlled
comparison isolating only one variable or an oracle-tuned repair. Per-job task
files and launch receipts identify the continuity mode.

## How to use this for future reconstruction

1. Keep video observations immutable. Store location/asset/trigger hypotheses
   separately and preserve evidence IDs when revising them.
2. Include a verified displayed-location/native-map alias table and validate
   every returned region/ID pair. Supply compact, named landmark records and
   their geometry, rather than requiring repeated queries of large exports.
3. Carry an observed endpoint or an independently supported spatial anchor
   forward. Do not promote a previous model's high-confidence guess to truth.
4. Preserve distinctions between enemy first sighting and actual spawn, a last
   visible kill and all-group death, a prompt and interaction, and cue continuation
   versus onset. Use multiple walkthroughs when these events coincide in one run.
5. Treat audible onset separately from server arming. A sequence can be activated
   earlier and wait on a native condition/volume. The timeline narrows what to
   investigate; package/native logic and captures determine the producer contract.
6. Keep overlap and independent spot checks. Exact timestamps, coordinates,
   exhaustive speech recognition and causality remain unresolved without stronger
   evidence than the model's confidence label.

## Execution qualifications

The initial nested CLI sandbox prevented shell helpers from running, while file
and media tools worked. Later calls retained the explicit outer filesystem
restrictions and omitted that nested sandbox. Local disk exhaustion interrupted
two observation writes; official same-conversation resumes saved them after space
was recovered. No expected answers were supplied during recovery.

Inactive source copies and old run artifacts were archived to the agreed NAS,
with file hashes and symlink targets checked before local removal. Current media,
active conversation history and production source were preserved; see
[archive receipts](archive-summary.json). Bulk media and CLI streams remain ignored.

## Final verification

All 27 observation jobs and 18 spatial jobs completed with structurally valid
outputs. Nine Guardian intervals explicitly skip spatial calls because they are
preplay cinematics/menus or outside the supplied mission atlas. The readable
timelines contain 308 Guardian and 306 Spire core-trimmed event intervals,
not a count of independently verified or necessarily distinct events.

CLI initialization reports the requested `gemini-3.8-flash-high` model throughout.
Tool-result receipts confirm both video and audio delivery in every observation
job. File hashes match for all 54 observation media files, 36 spatial media
files, 498 spatial atlas files and 18 frozen observation copies. Structural
checks found no invalid event/feature references or core-ownership mismatches.
These checks validate artifact consistency, not semantic accuracy.

The held-out alias review flags 21 inconsistent Spire segment region/ID pairs.
All are in the initial chained sections 00–03. Later independent sections
08–11 consistently identify Legion’s Keep as map 28. This does not establish
precise feature registration or prove that the continuity change caused better
performance. No route output claims an exact player XYZ estimate.

The final spatial job took about eight minutes. Repeated geometry queries made
this stage relatively expensive despite short clips. Future tooling should expose
compact named landmarks and region aliases directly. All jobs have ended; no
production implementation changes or dynamic gameplay validation were performed.
