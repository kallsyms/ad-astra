# 2026-06-13 RPCS3 Graphics Settings Probe

Goal: fix the obvious Destiny 1 RPCS3 renderer corruption visible on the
orbit/home-screen ship. The prior known setting was `Video: Write Color Buffers
= true`, which changed the 3D output from mostly black/missing to visible but
still rainbow-torn.

## Setup

- Server: v2 server with `tower-solo-gold`, HTTPS `127.0.0.1:8443`, main BAP
  `127.0.0.1:10000`, activity BAP `127.0.0.1:30001`, STUN split on
  `127.0.0.2`, and world UDP `127.0.0.1:3074`.
- Client: RPCS3 custom build from `.d1/rpcs3-src`, booting
  `EBOOT.1.24.signon8443.signedmanifest.elf`.
- Test flow:
  `.d1/runlogs/rpcs3-graphics-20260613-ship/select_titan_to_orbit.yml`.
- Baseline config snapshot:
  `.d1/runlogs/rpcs3-graphics-20260613-ship/config-before.yml`.

Tracked visual evidence:

- `captures/rpcs3/graphics/20260613-ship-rendering/orbit-wcb-only-corrupt.png`
- `captures/rpcs3/graphics/20260613-ship-rendering/orbit-wcb-rcb-fixed.png`
- `captures/rpcs3/graphics/20260613-ship-rendering/post-launch-wcb-rcb-still-corrupt.png`

## Results

Baseline, WCB only:

- Config: `Write Color Buffers: true`, `Read Color Buffers: false`.
- Artifact: `.d1/runlogs/rpcs3-graphics-20260613-ship/baseline/`.
- Result: orbit/home ship rendered, but the model was translucent/rainbow-torn.

Minimal fix, WCB + RCB:

- Config: `Write Color Buffers: true`, `Read Color Buffers: true`.
- Artifact: `.d1/runlogs/rpcs3-graphics-20260613-ship/rcb/`.
- Result: orbit/home ship became solid and normally shaded. This is the local
  config now applied in `~/Library/Application Support/rpcs3/config.yml`.
- Follow-up launch from the same orbit state showed the launch panel/orbit ship
  remained good, but the later fly-in and Tower scene still rendered corrupt.

RCB plus depth read/write:

- Config: WCB + RCB + `Read Depth Buffer: true` + `Write Depth Buffer: true`.
- Artifact: `.d1/runlogs/rpcs3-graphics-20260613-ship/rcb-depth/`.
- Result: orbit remained good, but the run was slower and the post-launch
  fly-in/Tower corruption looked unchanged.

RCB plus framebuffer aliasing preference:

- Config: WCB + RCB + `Framebuffer Aliasing Heuristic Bias: Prefer Color`.
- Artifact: `.d1/runlogs/rpcs3-graphics-20260613-ship/rcb-fb-color/`.
- Result: orbit remained good, but post-launch fly-in/Tower corruption looked
  unchanged.

Broad accuracy combo:

- Config: WCB + RCB + depth read/write + strict rendering + CPU blit + RSX
  memory tiling + framebuffer aliasing `Prefer Color` + FIFO reordering
  disabled.
- Artifact: `.d1/runlogs/rpcs3-graphics-20260613-ship/accuracy-combo/`.
- Result: worse. Orbit gained a large grey/magenta framebuffer band. Aborted.

RCB plus CPU blit:

- Config: WCB + RCB + `Force CPU Blit: true`.
- Artifact: `.d1/runlogs/rpcs3-graphics-20260613-ship/rcb-cpu-blit/`.
- Result: not useful. It changed character-select/cursor behavior enough that
  the normal click flow failed, and direct Cross did not advance from character
  select in this run. Aborted.

## Current Config

Final local RPCS3 graphics state after this pass:

```yaml
Video:
  Write Color Buffers: true
  Read Color Buffers: true
  Read Depth Buffer: false
  Write Depth Buffer: false
  Force CPU Blit: false
  Handle RSX Memory Tiling: false
  Framebuffer Aliasing Heuristic Bias: Auto
  Disable FIFO Reordering: false
  Strict Rendering Mode: false
```

Current interpretation:

- The orbit/home-screen ship corruption was a missing read-back/framebuffer
  feedback path. `Read Color Buffers` is the minimal fix, and it should stay on
  with `Write Color Buffers`.
- The later fly-in/Tower corruption is separate. It was not fixed by depth
  buffer read/write or framebuffer aliasing preference, and broad accuracy
  settings regressed orbit output. Next useful work is likely a narrower RSX
  capture/emulator investigation of the post-launch scene rather than more
  blind config toggling.
