# RPCS3 Headless Vulkan

This repository's custom RPCS3 build can run Destiny with the real Vulkan
renderer in a macOS session that has no usable desktop or screen. This is a
local, marker-gated extension to RPCS3's normal `--headless` mode. It is useful
for unattended private-server runs because ordinary RPCS3 GUI startup can fail
with `Cannot create window: no screens available`, while upstream-style
headless operation selects the Null renderer and Destiny does not advance
through its rendered title flow.

The implementation is tracked in
`patches/rpcs3/d1-headless-vulkan-offscreen.patch`. Use it only with the custom
RPCS3 source and build under `.d1/rpcs3-src`; do not substitute a stock RPCS3
binary when using this workflow.

## What The Patch Does

The feature is enabled only when the exact file below exists:

```text
/tmp/d1-rpcs3-headless-vulkan-v2
```

With that marker present and RPCS3 configured to use Vulkan, the patch:

- prevents headless startup from replacing Vulkan with the Null renderer;
- requests `VK_EXT_headless_surface` instead of the macOS Metal-window surface;
- creates a Vulkan surface without a native window;
- supplies a minimal 1280x720, 60 Hz graphics-frame object and video callbacks;
- runs the normal `VKGSRender` path; and
- exposes an in-renderer PNG screenshot path through the repo's custom PINE
  screenshot opcode.

This path was developed and tested on macOS with MoltenVK. It requires
`VK_EXT_headless_surface`; RPCS3 logs an explicit error and stops setup if that
extension is unavailable.

The marker is deliberately outside RPCS3's normal configuration. Leaving it
present can also change Vulkan surface selection for later GUI runs, so always
disable it after the experiment.

## Prerequisites

Confirm that the repository resolves the intended custom binary:

```sh
python3 tools/rpcs3ctl.py discover
```

The expected binary is:

```text
.d1/rpcs3-src/build-d1-gdb-llvm19-pbfix-sdlhid-off/bin/rpcs3.app/Contents/MacOS/rpcs3
```

Enable PINE once, restarting RPCS3 afterward if it was already running:

```sh
python3 tools/rpcs3ctl.py enable-ipc
```

RPCS3's `Video: Renderer` setting must be `Vulkan`. The current configuration
can be checked without editing it:

```sh
rg -n -C 2 'Renderer: Vulkan' \
  "$HOME/Library/Application Support/rpcs3/config.yml"
```

The remote-pad input and native-screenshot commands also depend on the custom
PINE extensions in this build. Check remote-pad support after boot with
`python3 tools/rpcs3ctl.py pad caps`.

## Build Or Rebuild

The patch should already be present in the current custom source tree. From a
clean or newly recreated `.d1/rpcs3-src` checkout, first determine whether it
has already been applied:

```sh
cd .d1/rpcs3-src
git apply --reverse --check ../../patches/rpcs3/d1-headless-vulkan-offscreen.patch
```

If that reverse check fails and a normal `git apply --check` succeeds, apply
the patch. The macOS swapchain file may require the documented whitespace
option because upstream uses CRLF line endings:

```sh
git apply --ignore-space-change \
  ../../patches/rpcs3/d1-headless-vulkan-offscreen.patch
```

Rebuild the same custom target used by the rest of the repository:

```sh
cd ../..
cmake --build .d1/rpcs3-src/build-d1-gdb-llvm19-pbfix-sdlhid-off \
  --target rpcs3 --parallel 6
```

Do not reapply the patch blindly to the long-lived ignored source tree. It may
already contain this patch and other local GDB, PINE, graphics, and remote-pad
changes.

## Per-Run Procedure

Use a distinct run directory and stop any stale tracked RPCS3 process first:

```sh
RUN_DIR=.d1/runlogs/<run-label>
mkdir -p "$RUN_DIR"
python3 tools/rpcs3ctl.py status
python3 tools/rpcs3ctl.py stop
```

Create the exact marker, choose the PNG that the renderer will overwrite, and
start Destiny in true headless mode:

```sh
touch /tmp/d1-rpcs3-headless-vulkan-v2
D1_RPCS3_HEADLESS_SCREENSHOT="$PWD/$RUN_DIR/live.png" \
  python3 tools/rpcs3ctl.py start --headless --wait-pine 20
python3 tools/rpcs3ctl.py status
```

The screenshot environment variable is read by the spawned RPCS3 process, so
it must be set on the `start` command or exported before startup. If it is
omitted, the renderer writes to:

```text
/tmp/d1-rpcs3-headless.png
```

The marker does not itself select the RPCS3 binary, renderer, or game. The
helper selects the repository's custom binary and boots `NPUB31202`; the
RPCS3 configuration supplies Vulkan.

## Input And Screenshots

Use the PINE remote-pad path for input. It does not need a focused macOS
window:

```sh
python3 tools/rpcs3ctl.py pad caps
python3 tools/rpcs3ctl.py pad press cross --duration 0.12
python3 tools/rpcs3ctl.py pad press start --duration 0.12
python3 tools/rpcs3ctl.py pad clear --all
```

Request a screenshot from the renderer with:

```sh
python3 tools/rpcs3ctl.py screenshot --native
```

`--native` triggers the screenshot through PINE. A positional path passed to
`rpcs3ctl.py screenshot` is not used in this mode; the destination was fixed by
`D1_RPCS3_HEADLESS_SCREENSHOT` at RPCS3 startup. Each request overwrites that
same PNG, so copy each useful frame before requesting the next one:

```sh
cp "$RUN_DIR/live.png" "$RUN_DIR/frame-01.png"
```

The request is handled by the render thread. If a script needs to consume the
image immediately, wait until the file appears or its modification time
changes. RPCS3's log records successful writes as `D1 headless screenshot
saved to ...`.

Do not use the ordinary command below as the primary capture path in a
no-screen session:

```sh
python3 tools/rpcs3ctl.py screenshot "$RUN_DIR/frame.png"
```

That form invokes macOS window/screen capture and requires an actual RPCS3
window plus Screen Recording permission. It can fail even though the headless
Vulkan renderer and game are healthy.

The current YAML feedback-flow implementation also uses ordinary window
screenshots. Its image-recognition steps therefore are not automatically
headless-Vulkan-compatible. Use direct remote-pad commands and native
screenshots unless the flow tooling has explicitly gained a native capture
backend.

## Health Checks And Troubleshooting

Treat PINE state and renderer output separately:

```sh
python3 tools/rpcs3ctl.py status
python3 tools/rpcs3ctl.py pine id
python3 tools/rpcs3ctl.py pad caps
```

- `status` reporting `running` proves that the emulated title is alive, not
  that Vulkan produced the desired screen.
- A changing native PNG proves that the renderer is advancing even when no
  desktop window exists.
- No PINE socket usually means IPC was not enabled, RPCS3 needs restarting, or
  the title has not booted far enough.
- An absent PNG after `screenshot --native` can mean an old custom build, a
  missing PINE screenshot extension, a stopped render thread, or an invalid
  destination directory. Check the RPCS3 run log.
- `D1 headless Vulkan requested, but VK_EXT_headless_surface is unavailable`
  means the active Vulkan implementation cannot support this path.
- If the log says Vulkan was replaced by the Null renderer, verify the exact
  marker existed before startup and that `Video: Renderer` is `Vulkan`.
- A normal `screenshot` failure about screens or window bounds is not evidence
  that RPCS3 is frozen; request a native screenshot and inspect `status`.

The headless surface solves the absence of a window. It does not change
Destiny's server protocol, destination choice, content ownership, graphics
correctness, or timing behavior. Protocol conclusions should still be grounded
in BAP/world traces and repeat runs.

## Cleanup

Stop only the RPCS3 process tracked by the helper, then move the exact marker
to a uniquely named disabled file:

```sh
python3 tools/rpcs3ctl.py pad clear --all
python3 tools/rpcs3ctl.py stop
python3 tools/rpcs3ctl.py status
mv /tmp/d1-rpcs3-headless-vulkan-v2 \
  /tmp/d1-rpcs3-headless-vulkan-v2.disabled-<date>-<run-label>
```

Moving instead of deleting the marker makes it obvious which experiment left
or disabled the override. Confirm the exact active marker no longer exists
before the next GUI or baseline run.

