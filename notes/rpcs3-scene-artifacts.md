# Linux RPCS3 scene artifacts

The minimal upstream candidate is now
`patches/rpcs3/vulkan-preserve-render-target-read-timestamps.diff`. Hunk
isolation shows the Vulkan change alone removes the Steppes band with both
async and legacy compilation. The shared gather exclusion is unnecessary for
this reference scene. A standalone PSL1GHT program reproduces the wrong alias
pixels on original Vulkan and passes with the Vulkan-only fix; see
`tools/rsx_alias_repro/README.md`. The identical version-4 SELF also passes on the physical
PS3: all 32,768 pixels match the fixed Vulkan readbacks byte-for-byte. Hardware
evidence is in `captures/rpcs3/analysis/20260913-rsx-alias-repro/hardware-v4/`.
This supports a Vulkan alias timestamp bookkeeping bug. The deployment
description below records the earlier two-file build; it remains installed.

The tested headless `a7950x` Vulkan setup uses
`patches/rpcs3/rsx-preserve-render-target-read-timestamps.patch` on base
`8c36f4a682cb985e93f5d4c8dbc7862625c7a4dd` and these settings:

```yaml
Shader Mode: Async Recompiler (multi-threaded)
Read Color Buffers: true
Write Color Buffers: true
Strict Rendering Mode: false
Strict Texture Flushing: false
```

The keys live in their existing RPCS3 configuration sections; this is a
settings excerpt, not a replacement configuration file. The legacy compiler
workaround is no longer needed for the tested artifacts.

## Steppes color strip

A live RenderDoc frame showed a correct 128×78 screen-effect mask receiving a
120×8 LUT-colored copy at x=0, y=42. The final scene-combine pass enlarged the
corruption into the horizontal green/red strip. Texture gathering was promoting
old overlapping render targets: materializing their CPU backing on a read called
`on_write(get_shared_tag())`, assigning a timestamp newer than actual GPU draws.

The patch preserves the previous write timestamp when Vulkan initializes a
render target for a read; write accesses still receive a fresh timestamp. It
also extends the existing CPU-only-source exclusion to shader reads. The latter
alone helped async runs but did not fix synchronous runs. The final two-file
patch fixes the tested synchronous Steppes load without addresses, dimensions,
or game-specific shader substitutions.

## Intermittent indoor bright rectangle

The Lunar Complex rectangle can last only one or two video frames. The final
render-target timestamp patch also removes this artifact with ordinary async
compilation enabled. A controlled follow-up using the same five-hop route,
settings, and normal screen recording found:

- Without timestamp preservation (CPU-only exclusion retained): 87 bright
  frames among 2,246, maximum ROI YAVG 169.461.
- With timestamp preservation: 0 among 2,243, maximum ROI YAVG 30.2162.

Both intervals cover about 75 seconds after the interior checkpoint. Visual
review confirms the rollback reproduces the exact unshaded rectangle. No
RenderDoc or diagnostic logging was active in either measured control.

The earlier shader-mode comparison used the partial cache fix in its async
control and tested the final timestamp fix only with synchronous compilation.
Its missing-lighting-draw explanation was therefore premature. Async does skip
pending pipelines, but that behavior does not establish the cause here. The
code A/B instead implicates stale render-target data winning merge ordering;
the precise indoor source copy has not been captured in RenderDoc.

A separate instrumented async run also had 0/2,231 bright frames. Its null
pipeline logs distinguish pending compilation from malformed shader rejection;
the latter remains separate existing behavior. The diagnostic was removed.

RCB-off leaves a black/green strip and corrupts exposure. Enabling both strict
rendering and strict texture flushing corrupts orbit; that trial did not isolate
the individual options. Async memory-manager and interpreter modes were not
independently tested. Retain the tested settings above.

## Reproduction and deployment

`tools/rpcs3_dark_within.py --stop-after-load` saves the Steppes spawn without
movement. For the five-hop route to the indoor Ghost door, pass
`--route tools/input_examples/routes/dark_within_graphics_check.json` instead.
Use `tools/rpcs3_recording.py` to record before load and through at least 40 seconds
of idle time after the route. These are graphics checks, not mission completion.

Small before/after images, GPU-mask evidence and measured validation metadata:
`captures/rpcs3/analysis/20260912-graphics/`. The indoor luma threshold is specific
to the measured pose and supplements visual review; it is not a general detector.

Tested binary SHA256:
`1414baa4cc8188fc6c9f226f0cc9d32f72045b41c8a2ab9c379e22ed98b7ba34`.
Installed at `/run/bin/rpcs3` in `d1-bubble-20260910b`; persistent host copy and
patch are under `/home/nickgregory/d1c/artifacts/graphics-20260912/`. The previous
runtime binary is `/run/bin/rpcs3.pre-graphics-20260912`. The five graphics keys
were also persisted in the host config, with `config.yml.pre-graphics-20260912`
retained alongside it. The follow-up restored async mode in both the runtime
and persistent host configuration.

[RPCS3 PR #19190](https://github.com/RPCS3/rpcs3/pull/19190) was already included in
the original deployed build. Its nv0039 column-count/stride loop and stride-aware
read/write ranges match the preserved base source; no replacement of that fix
was needed.

Run history and game-patch provenance:
`progress_logs/2026-09-12-rpcs3-scene-artifacts.md`.

Async follow-up, including the rollback control:
`progress_logs/2026-09-12-rpcs3-async-flashing.md` and
`captures/rpcs3/analysis/20260912-graphics/async-validation.json`.
