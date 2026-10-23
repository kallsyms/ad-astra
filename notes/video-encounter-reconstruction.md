# Video-assisted encounter reconstruction

Use recorded retail playthroughs to recover enemy entry locations, visible wave
composition/order, elapsed intervals, door/device changes, and subtitle cues.
Join those observations to package squads, actors, performance tasks, device
groups and sequence bindings. Player interaction volumes remain useful context,
but should not displace the combat/presentation evidence this process is meant
to recover.

For future model evaluations, use **GPT-6.1-Sol**, per the user's 2026-10-21
preference. The earlier three-model comparison is historical evidence, not an
instruction to repeat every model for each mission.

The [Iron Line offline workbench](../progress_logs/2026-10-21-encounter-workbench/README.md)
now compares original retail squad demand and F5 observations against the real
mission runtime's projected output. Its [interactive report](../progress_logs/2026-10-21-encounter-workbench/index.html)
links candidate requests to their driving inputs. The current bounded replay
exposes two demand mismatches and premature miniboss grouping; it does not yet
recover the retail trigger predicate. It starts from a documented wave-2 cutoff
and handles F1 feedback only. Keep those coverage limits visible in evaluation
results; neither a packet request nor a plausible video match proves a spawn.

The [first actual Sol refinement loop](../progress_logs/2026-10-21-encounter-hillclimb/README.md)
uses a video/package-informed candidate, capture feedback, then second-video
review. Its key evaluation lesson is to separate demand, ordering, unfinished
prerequisites, and unresolved timing. A candidate that delays a later cohort
correctly can initially score fewer matches because an inherited earlier quota
is wrong. Show that dependency rather than rewarding concurrent activation.
Once capture feedback supplies exact counts, label those improvements as
capture-informed; they are not independent video reconstruction. Duplicate,
clock-shift and durable-VM-reopen controls check implementation invariants.
Withheld-prerequisite controls test a declared causal hypothesis, whose retail
validity still requires independent evidence.

The [broader original-input loop](../progress_logs/2026-10-21-encounter-hillclimb-v2/README.md)
disproved the first candidate's apparent plateau. Retail C12 interaction2805
target5b54c09c occurs after wave-3 quota exhaustion and before `sq_miniboss`
demand. The count-matching candidate still disabled that interaction, because
it incorrectly required the later cohort to clear first. Including original
actions and candidate controller enable state exposes this dependency conflict.
The revised experimental candidate admits the action and releases that cohort
after it; action deletion/early/late probes and individual quota deletion probes
exercise the rule. The exact post-action delay is still unresolved.

This establishes an evaluation practice: expand input coverage before fitting
a residual, and require the candidate to admit known retail actions. Preserve
unsupported inputs in an evidence ledger. Test declared prerequisites one at a
time using original message boundaries; a TCP frame may contain several BAP
messages whose record indices restart. Grade presentation marker/arguments and
context references separately from population, timing and audible playback.
Two wave-announcement changes now match in the isolated candidate; an alarm
stop and three narrative cues remain explicitly missing. No experimental
mission patch has been promoted to the serving implementation.

## Observation and timing contract

- Record first visibility, portal entry, drop/jetpack arrival, creation animation,
  and confirmed spawn as different observations. A camera turn can reveal an
  existing group. Track reappearances rather than counting them as new waves.
- Visible composition is generally a lower bound. Keep actor identity and native
  squad membership tentative until source relationships discriminate them.
- Record the last observed death separately from confirmed group clearance. An
  empty view or reward increment does not prove every relevant enemy died.
- For a delay, name both endpoint events and their uncertainty intervals. If
  event A lies in `[a0,a1]` and B in `[b0,b1]`, their elapsed difference lies in
  `[b0-a1,b1-a0]`; do not turn this into a fixed engine timer. If an endpoint is
  unobserved, a finite delay may be unavailable. Never clamp contradictory timing
  silently to zero.
- A single run often cannot distinguish fixed-time, kill-count, partial-clear,
  full-clear, proximity and animation-completion gates. Compare recordings with
  different combat speeds and inspect native predicates before selecting policy.
- Tie subtitle onsets to visible events, then enumerate matching native producers.
  A subtitle can occur in multiple sequences; a named completion sequence can have
  a null resource binding. Playback onset does not establish server arming time.
- Image-only runs cannot recover music or audio-only VO. Supply aligned audio or
  transcript evidence separately when needed, preserving its own timing limits.

The recommended annotation has separate event, movement, wave, causal-hypothesis,
and camera-trial ledgers. Keep original observations immutable during source
review. Each wave record should include entry observations, composition bounds,
possible prior actors, candidate squads and portals, observed deaths, clearance
status, delay endpoints, subtitle references, and unresolved evidence.

## Perspective feedback loop

Giving a model an overhead map is not camera registration. A more testable loop is:

1. Identify the bubble, scene phase and rough route from independent anchors.
   Enumerate candidate doors, platforms, ramps and permanent landmarks. Retain
   alternate IDs and distinguish roots/origins from visible surface points.
2. Render a proposed camera from decoded geometry. Use a normal shaded view,
   depth, source-instance IDs and an optional labeled overlay. Label missing
   geometry and dynamic state. A source-origin label projected through a wall
   is not a visible feature or proof that the wall belongs to that controller.
3. Match several spatially distributed **surface landmarks** between the video
   and render. Pixel picking can recover a source vertex/surface point under a
   proposed camera, but does not validate that point's video correspondence.
4. Refine camera position, orientation and, when justified, field of view from
   explicit 3D-to-image correspondences. Let numerical fitting handle projection;
   let the model propose and challenge landmark identities. Reserve landmarks
   for validation rather than fitting every visible feature.
5. Reject a pose that fits one door but contradicts other structures, heights or
   occlusion. Keep alternate poses when repeated geometry or planar landmarks
   leave ambiguity. Low fitting error alone does not validate correspondence.
6. Carry an accepted camera estimate into nearby frames, then revalidate it.
   Do not integrate guessed movement indefinitely. Segment cuts, cinematics,
   bubble changes and field-of-view changes such as aiming. Camera XYZ is not
   automatically a safe player-foot position.
7. With camera hypotheses constrained, project candidate entry portals and actor
   placement regions into the observed view. Compare trajectories, entrance
   timing, composition and phase. A squad origin, its entry portal, its combat
   destination and its first visible position are different things.

Perspective pose fitting from 3D/2D correspondences is described in the
[OpenCV PnP documentation](https://docs.opencv.org/4.13.0/d5/d1f/calib3d_solvePnP.html).
Our prototype uses an explicit pinhole camera and numerical refinement, not an
automatic landmark matcher. A later sequential reconstruction can use feature
tracks and bundle adjustment; [COLMAP's tutorial](https://colmap.github.io/tutorial.html)
explains the need for overlapping views with translation, and its
[camera guidance](https://colmap.github.io/faq.html) describes intrinsic choices.
Such reconstruction still needs world anchors to establish package coordinates
and scale. Mask HUD, weapon hands, moving actors and transient effects; assess
tracking failures instead of trusting a continuous-looking trajectory.

Keep a higher-rate source for motion estimation and short spawn/door animations,
even when the model receives a sparse one-second review sequence. The previous
comparison's prepared clips are already sampled at 1 fps; intermediate motion
cannot be recovered by asking for more frames from those clips. Mask the external
timestamp strip and account for its crop when converting image coordinates.

## Available geometry and prototype limits

`tools/package_static_render.py` decodes a constrained static render-model path;
`tools/package_terrain_render.py` decodes a bounded terrain profile. These are
source decoders, not complete world scene assemblers. Existing authored atlases
mostly show volumes and object origins. Partial physics surfaces can make walls
and platforms recognizable, but are not a replacement for complete retail
scenery, textures, placed dynamic models or animated door states.

The 2026-10-21 camera prototype renders triangles from proposed poses, returns
depth/source-instance picks, and refines explicit landmark correspondences. It
includes near/far clipping and depth occlusion; shaded hull faces are visualization
surfaces, not a recovered retail material/shader pipeline. It deliberately labels
camera results as candidates and rejects a planar/collinear fit rather than
claiming unique registration. Its synthetic tests exercise independent camera
landmarks, held-out projection, clipping, occlusion and source picking.

The Iron Line trial uses 79 decoded shape assets out of 147 declared assets;
64 are absent from the available extraction and four are unsupported. Dynamic
doors/actors and textures are absent. The first comparison adds geometry and
tools together, so it cannot isolate a presentation-only effect. See the
[spawn/camera experiment](../progress_logs/2026-10-21-spawn-camera/README.md)
for the exact inputs, prompts, outputs, validation and observed limitations.

The completed Sol-only trial found repeated hatch changes and distinct observed
arrival clusters with an explicit spawn-focused prompt. It did not register a
camera: all three proposed poses were rejected, and native squad IDs remained
unresolved. Rendering is available as feedback, but improved localization has not
yet been demonstrated. Keep exploration bounded and request a compact evidence
ledger before expanding to an entire mission; the original two explorations
timed out without final answers, while bounded synthesis completed successfully.

The supplied Iron Line graph also references eleven squad definitions
(`80d00660`–`80d0066a`) without including their definitions. This is an input
coverage gap, not a claim that the game packages lack those resources. Before
expecting precise group-to-video matches, expand the export through squad
definitions, members, actor/performance placements, entry routes, relevant
device groups, and their phase/activation relationships. Publish an unresolved
dependency list instead of making a named squad look fully decoded.

The follow-up [squad/portal trial](../progress_logs/2026-10-21-squad-spatial-matching/README.md)
closed that input gap using the existing October 13 squad extraction and newly
verified physics assets. The scene now decodes 140/147 declared assets (seven
unsupported, none missing). More importantly, squad `808012d9` has separate
world-placement point (`8080132b`, root+24) and region (`80801465`, root+2c) arrays;
zero member-candidate transforms do not imply missing world anchors.
`package_encounter_graph.py` exports these through `package_squad_spatial.py`.
Selection and external placement overrides remain distinct from these candidates.

A blind Sol check using anonymous portal labels associated the elevated southern
hatch episode with wave-2 regions and the rock-enclosed eastern episode with
wave-3 regions. Surrounding ramps, pillar and equipment support these portal-level
associations; no exact camera or individual actor identity was solved. This shows
that a useful squad shortlist can precede full camera registration. The scores in
the model answer are subjective, not calibrated probabilities.

Separate the cause of a door animation from the cause of population demand.
Iron Line entity `80d33c2f` occurs near both entrances and binds proximity component
`80d33c32` (`80802324`/`80802635`) to local device input `808007d5`. It is enabled,
with radius7, authored hold3 and a nonzero local position source. The previously
recovered native consumer requests device targets based on nearby eligible living
units; this supports arrival causing local door motion. The hold's clock conversion,
exact world query center, loaded instance and geometric polarity retain their
documented limits. `package_component_graph.py` now exports `proximity_device`.
Full-clear versus partial-kill versus timer/proximity squad activation is still
unresolved by this one recording; do not encode a ten-second spawn rule from the
observed death-to-visibility gaps.

The prior [complete-video comparison](../progress_logs/2026-10-21-model-video-comparison/findings.md)
remains useful for source-reuse checks and failures: transient door changes can
be missed despite available frames, and fluent objective narratives can invent
unsupported timing or sequence relationships. Use video annotations as a
reviewable source of evidence, not executable encounter specifications.

## VO and music evidence

The [offline audio trial](../progress_logs/2026-10-21-audio-matching/README.md)
matched actual extracted PS3 audio against both Garden's Spire recordings.
`tools/audio_landmark_match.py` supplies a reproducible spectral-landmark search
with source hashes, supported time intervals and a shuffled-time null. This is
useful additional evidence for model refinement, not a calibrated detector.

For the inspected `8080080a` cohort, descriptor+04 identifies a Wwise event,
+20 references a big-endian version89 soundbank, and the +24 array references
streamed custom-Vorbis WEM assets. Non-null +08 values identify secondary events
containing stop actions and sometimes additional behavior. Auxiliary +1c remains
unresolved. Bank events can select random clips, state-dependent segments,
trimmed media and transitions. The [bank follow-up](../progress_logs/2026-10-22-audio-rollout/music-semantics/README.md)
recovers the big-endian tree region and a bounded warbase argument/choice/media
map. The required Wwise State producer and native eligibility remain unresolved;
generated default playback is not a complete state/argument oracle.

Preserve controller → sequence action/delay → Wwise event/state → segment/media
links. All three Iron Line wave-announcement controllers share one event with
three random sound choices, so a matched clip does not distinguish the wave.
VO subtitle hashes offer an independent text join; subtitle visibility and
audio support should be separate observations. An inventory menu can obscure
gameplay while dialogue and its subtitles continue.

The [full cross-family inventory](../progress_logs/2026-10-22-music-trigger-pass/family11-full-inventory.json)
finds mission-owned Family 11 music in Blighted Chalice, Echo Chamber, SABER,
Sunless Cell (`ms_pandora`) and Shield Brothers (`ms_overlord`)
(`808031e2` configuration, `80803116` authority). Filtering names for "music"
or "audio" missed the last two; enumerate source component families first.
The earlier Family 5 bundles
do not cover these producers. Their coexistence with older sequence cues needs
an ownership review before enabling both; missing sequence audio is not a
complete mission-music negative. Other catalogues contain unrelated public
Court of Oryx music, so catalogue membership alone does not establish ownership.

Audio alignment back-projects reference sample zero. It does not establish
audible onset or server activation, particularly for trimmed/looping music.
Client-owned segment/beat transitions must not become invented server timers.
Missing fingerprints may reflect masking, language, voice/version changes or
short clips, rather than absent playback. Use both recordings and retain causal
alternatives until visual or static evidence distinguishes them.

The [audio feedback harness](../progress_logs/2026-10-22-audio-rollout/harness/README.md)
adds a source-hashed, separate-clock ledger to actual Go replay/driver feedback.
It preserves every peak/null, explicit identity reviews, shared controller
candidates and video/spatial event/frame references. `query` selects controller
evidence or a recording-clock window. Source-only strike ledgers remain useful
when no full replay or matched audio exists; those audible dimensions are
explicitly ungraded. Reusable Sol prompts require immutable evidence and actual
runtime checks after candidate edits.

Runtime-present and audible/action-compatible are separate results. Missing
source WAV hashes and key/name-only controller joins cannot earn compatibility.
Descriptor stream-array membership does not identify primary versus secondary
event playback; unresolved roles receive only possible-binding feedback.
Argument/media constraints can exclude a **new** choice when its allowed bit is
absent, while retained/queued audio remains possible. Higher allowed bits require
native eligibility, not ordinal interpretation. No video timing or causal score
is inferred from synthetic driver checks. Preserve existing production cues
under incomplete evidence unless positive contradiction establishes a defect.

The [full mission repair trial and strike rollout](../progress_logs/2026-10-22-audio-rollout/synthesis.md)
exercise this interface through actual Sol edits and registered mission logic.
The initial paired Spire candidates both reached 6/7 presentation checks; audio
alone did not improve that score. Subsequent executable feedback caught a
vacuous negative, one-shot music restoration and selected-writer ordering.
Require real publication for absence assertions, preserve a failing intake or
mutation control, and test replacement connections separately from same-core
refresh. Keep the gameplay result independent of audio coverage. Do not pool
possible-binding counts into a claim of verified audible playback.

## Independent-recording checks

The first [Sol refinement trial](../progress_logs/2026-10-21-encounter-hillclimb/README.md)
reached matching captured squad counts and strict release order after capture
feedback, but retained roughly 4-second and 24.5-second early-release residuals.
Its second-video review made no further source changes. The broader-input loop
above subsequently exposed the missing action prerequisite, reducing the later
residual to 6.227 seconds without a fitted timer.
Quota exhaustion includes failed placement and non-death retirement; it does not
establish complete actor clearance. Resolving these residuals requires joining
quota saturation, actor lifetimes/terminal reasons and activation events on the
capture clock, or tracing the native activation consumer. Do not hill-climb by
inserting the measured residual as a fixed delay. A plateau with explicit missing
evidence is a useful result; the capture already used for feedback is no longer
an independent validation set.

The [second Iron Line source comparison](../progress_logs/2026-10-21-spire-second-video/README.md)
uses a different uploader, an independent blind event ledger, a focused anonymous
geometry pass, and a higher-resolution object-identity audit. Its raised-platform
contacts provisionally corroborate the wave-2 candidate area. It does not show a
secure threshold crossing, recover squad identity, or independently confirm the
later wave-3 entrance: the relevant arrival is obscured by a menu/camera gap.

The apparent last-defeat-to-contact observation ranges overlap across recordings,
but neither endpoint establishes a full clear or actor creation. HUD-to-contact
offsets differ substantially. This is insufficient to choose full-clear versus
partial-clear versus timer-driven activation; preserve all candidates. A window
containing the **reviewed sighting** is not automatically a bound on first
visibility or on spawning. Visibility gaps can make the true lower bound unknown.

Higher resolution caught an important possible false confirmation: the sparse
observer linked a small dark foreground feature to a later solid hatch. The
cover remains cover as the camera turns; the actual circular hatch lies elsewhere.
A solid hatch coexisting with living enemies is supported, while an observed
open-to-closed transition in that recording is not. Track object identity across
camera motion before using a state change as causal evidence. Do not let a plausible
native proximity controller turn an ambiguous visual sequence into “confirmation.”

For subsequent source comparisons:

- Annotate the new video before exposing old causal hypotheses. Preserve the
  original answer, then run a separate adversarial hypothesis review.
- Carry an explicit gap/menu ledger between focused windows. “Post-menu” is
  ambiguous when the encounter contains multiple menus; use absolute timestamps.
- Review each candidate entrance's visibility intervals deliberately. A generic
  observer may spend its refinement budget on objective/exit-gate changes while
  missing the troop entrance relevant to population reconstruction.
- Fetch a short higher-resolution/high-rate source segment when object identity
  or threshold crossing matters. Upsampling existing one-second frames cannot
  recover that evidence. Record the source clock and any reencoding.
- Report matched region, witnessed portal crossing, native squad assignment and
  activation predicate separately. Independent recordings can strengthen the
  first while leaving the others unresolved or contradicting a proposed transition.
