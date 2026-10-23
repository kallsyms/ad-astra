# Spawn timing and perspective camera experiment — 2026-10-21

This follows the user's request to prioritize enemy groups, entry locations, wave
delays, doors and subtitle timing, and to test a proposed-camera rendering loop.
The user selected **Sol 6.1 only** for future iterations. No new Astra or Opus runs
were launched. No game/server or RPCS3 state was changed.

The two conditions use the same 120 one-second frames from Garden's Spire,
source-video seconds 530–649 inclusive. Both receive a spawn-focused prompt and
the same native atlas/controller definitions. One additionally receives a partial
physical scene and the perspective render/pick/fit tool. This adds evidence as
well as a tool; it is not a pure presentation ablation.

[Study plan](study-plan.json) records the comparison and limits.
[Scene provenance](scene-provenance.json) records source IDs and hashes.
[Current workflow](../../notes/video-encounter-reconstruction.md) describes how
to use the result without conflating first visibility, spawning and wave clearance.

## Prototype

- [camera_probe.py](scripts/camera_probe.py): perspective render, depth/source pick,
  and numerical camera refinement from explicit landmark correspondences.
- [test_camera_probe.py](scripts/test_camera_probe.py): six independent behavior
  checks, including unused-landmark prediction, clipping and occlusion.
- [export_room.py](scripts/export_room.py): bounded source-scene preparation.
- [run_sol.py](scripts/run_sol.py): two isolated official Codex CLI runs, reusing
  the prior experiment's launcher; no credentials copied.

Run the renderer/tests with `uv run --with numpy --with pillow --with scipy python`.
The prototype preparation/launcher scripts retain the original local experiment
layout under `.d1/research/20261021-spawn-camera` and `/private/tmp`; configure those
paths when reproducing on another machine. Package-source inputs and the generated
7.5 MiB scene NPZ remain ignored. This is an experiment, not a packaged full-map
viewer. The standalone renderer accepts a supplied scene and metadata sidecar.

The available map-9 scene decodes 79/147 shape assets: 64 are absent and four
unsupported. It has no dynamic door meshes, actors or textures. The starting
camera is an unregistered coordinator hypothesis, not a measured player pose.
It cannot by itself establish traversability or a safe teleport.

Two initial CLI invocations failed before inference with sandbox metadata access
errors. The sandbox was corrected to permit metadata access to the trial's parent
directories, matching the previous launcher; both original attempts are retained
locally. No prompt answer was edited or rerun for semantic quality.

The calls are currently running; their results and review will be appended below.

## Bounded synthesis addendum

Both original high-effort calls reached their 1,200-second deadline after using
tools, without producing final JSON. The camera worker generated three probes
and performed a depth/source pick. No explicit rate-limit or model-capacity error
was reported; timeout cause remains unestablished. These are incomplete runs, not
semantic failures or evidence that one condition is more accurate.

A separately recorded continuation uses Sol 6.1 at medium effort, a concise
1,500-word output target and at most three source queries. It receives the same
120 video samples and native inputs; the camera continuation also receives its
three existing probes as attachments. It does not redo scene exploration. This
changes effort, output contract and camera delivery, so its timing is not a pure
comparison with the earlier high-effort runs. [synthesize.py](scripts/synthesize.py)
records this continuation explicitly.

The coordinator also checked a concrete [input dependency gap](input-gaps.json):
all eleven Iron Line squad-definition resources referenced by the supplied graph
are absent from its definitions dictionary. That does not mean they are absent
from the game packages. This finding was not added to the running original prompts.

## Completion addendum

Both bounded synthesis calls finished successfully. The focused and camera
conditions took 86.33 and 91.81 seconds respectively. The earlier running status
above records the experiment's initial state; no calls remain pending.

See [findings and comparison](findings.md), the original
[focused answer](candidates/focused/answer.json), and the
[camera-assisted answer](candidates/camera/answer.json). The stronger spawn focus
recovered repeated hatch changes and arrival clusters. Camera registration and
native squad assignment remain unresolved; all three proposed poses were rejected.

Final prompts, receipts and input hashes are under `candidates/`; the incomplete
high-effort attempts are under `exploration/`. `probes/` retains generated images,
depth/source maps and camera receipts. `frames/` contains only selected review
frames. [Validation](validation.json) records input integrity and prototype checks.
