# RPCS3 Remote Pad Control Spec

Status: implemented and runtime-validated for low-level pad input, cursor
locate, cursor-driven character selection, and the canonical Director/Tower
launch flow. Current Tower HUD validation is blocked by selected-account
server/protocol state after activity handoff, not by input delivery.

Current implementation artifacts:

- RPCS3 source patch: `patches/rpcs3/d1-remote-pad-control.patch`
- Python control surface: `tools/rpcs3ctl.py pad ...`
- Cursor control surface: `tools/rpcs3ctl.py cursor ...`

## Runtime Validation

2026-05-29 validation against Destiny 1 `01.24` in the custom RPCS3 build:

- `tools/rpcs3ctl.py pad caps` returned protocol version `1`.
- Remote `pad press cross` dismissed Destiny error UI and advanced title/menu
  screens without macOS keyboard injection.
- A no-keyboard bootflow reached the character selection screen using only
  remote pad presses.
- `cursor locate` identified the live Destiny menu cursor on character select,
  including faded cursor frames and cursor-over-card hover states.
- Current Tower validation flow
  `tools/input_examples/select_titan_launch_tower.yml` uses a feedback cursor
  click on the Titan hover/log-in point: `x=752`, `y=320`, tolerance `45`,
  samples `2`. Smoke44 completed the full canonical flow with this target,
  including Director/Tower launch, `0x2a/0x2b`, `0x10/0x11`, activity BAP, and
  selected-account `0x08/0x09` traffic.
- The older character-select target `x=842`, `y=390`, tolerance `35` can
  produce the real generated request `0x01f8`, but smoke42 showed it can also
  hover the Titan row and then keep driving toward a stale center target.
  Prefer the smoke44 target above for canonical validation.
- Smoke40/smoke41 produced `0x01f8` with a different live character key
  (`0x200000000ef38648`), while smoke44 produced the seeded DB key
  (`0x200000000ef35ec8`). Treat token emission as the input success condition
  and keep runtime-key drift in the server layer.
- Smoke44 ended on black loading/spinner after activity selected-account
  traffic, so the current blocker is selected-account protocol/state rather
  than Director Launch-button feedback.
- After selection, the server replay path answered subsequent `0x02bd` and
  `0x02be` generated requests, then later hit the current server/protocol
  boundary (`weasel`). That is outside the input-control layer.

Useful validation artifacts:

- `.d1/runlogs/cursor-charselect-click-exact-20260529.jsonl`
- `.d1/screenshots/remote-pad-cursor-click-exact-after.png`
- `.d1/runlogs/server-20260529-*-remote-pad-cursor-click-validation.log`

## Purpose

Replace the current macOS keyboard-event input path with a deterministic
controller-state path for RPCS3 automation.

The motivating workflow is Destiny menu automation that can do more than timed
button taps, for example:

- Select a character.
- Move the Director cursor to a destination.
- Click a destination and then click Launch.
- Repeat those flows during server, packet, and replay development without
  depending on window focus, macOS Accessibility delivery, keyboard layout, or
  fragile sleeps.

## Current State

The current repo control surface is `tools/rpcs3ctl.py`.

- `tap`, `hold`, `combo`, and `.d1script` commands ultimately post Quartz
  keyboard events through `MacKeyboard`.
- `.d1script` is line-oriented and time-based: `wait`, `tap`, `hold`, `combo`,
  and `screenshot`.
- PINE is available, but upstream PINE is a memory/status/title/version IPC
  protocol. It does not currently expose controller injection.
- The local RPCS3 source already centralizes game-visible pad state through
  `Pad`, `pad_thread::apply_copilots`, and `cellPadGetData`.

Important local references:

- `tools/rpcs3ctl.py`
- `.agents/skills/rpcs3-control/SKILL.md`
- `.d1/rpcs3-src/3rdparty/pine/pine_server.h`
- `.d1/rpcs3-src/rpcs3/Emu/Io/pad_types.h`
- `.d1/rpcs3-src/rpcs3/Input/pad_thread.cpp`
- `.d1/rpcs3-src/rpcs3/Emu/Cell/Modules/cellPad.cpp`

`.d1/rpcs3-src` is ignored local state. Any RPCS3 implementation work must also
leave a durable repo-tracked patch or apply script so the custom build can be
recreated.

## Design Choice

Use the custom RPCS3 build as the input boundary.

Do not build the first version around host OS virtual-controller drivers:

- Windows has mature virtual gamepad stacks such as ViGEm, but that would move
  this workflow to Windows-specific kernel-driver infrastructure.
- Linux has `uinput`, which is a good option if the emulator moves to Linux.
- macOS virtual gamepad support is not a simple, stable user-space equivalent.
  DriverKit/HID solutions add signing, entitlement, install, and maintenance
  burden.
- SDL virtual joysticks are useful inside an SDL process, which again implies
  patching RPCS3 rather than controlling stock RPCS3 externally.

Given that this repo already depends on a custom RPCS3 build with local GDB/PINE
fixes, a small remote-pad extension is the lowest-friction deterministic path.

## Architecture

### RPCS3 Remote Pad State

Add a small D1-specific remote pad state to the custom RPCS3 source. The state
is per emulated pad port and contains:

- `enabled`: whether the remote overlay is active.
- `connected`: whether the pad should be treated as connected when the overlay
  is active.
- `buttons`: bitmask for digital buttons.
- `lx`, `ly`, `rx`, `ry`: raw game-visible stick axes, `0..255`, with `128`
  neutral. For Y axes, `0` means up and `255` means down.
- `l2`, `r2`: analog trigger pressure, `0..255`.
- `ttl_ms`: safety timeout for the state.
- `sequence`: monotonic host-provided sequence number for debugging and stale
  write detection.
- `updated_at`: RPCS3-side timestamp used for timeout clearing.

The overlay should default to neutral input:

- all buttons released
- sticks at `128`
- triggers at `0`

### PINE Extension

Add D1 vendor opcodes to the custom PINE server. Suggested opcode range:
`0xd0..0xd3`, because upstream currently uses low numbered opcodes and `0xff`
for unimplemented.

Initial commands:

- `D1PadSetV1` (`0xd0`): set one port's complete remote state.
- `D1PadClearV1` (`0xd1`): neutralize and disable one port, or all ports.
- `D1PadGetV1` (`0xd2`): return current remote state for diagnostics.
- `D1PadCapsV1` (`0xd3`): return protocol version and supported ports.

`D1PadSetV1` should be fixed-size and little-endian, matching PINE's existing
helpers. A concrete payload shape:

```text
u8  opcode = 0xd0
u8  port
u8  enabled
u8  connected
u32 buttons
u8  lx
u8  ly
u8  rx
u8  ry
u8  l2
u8  r2
u16 ttl_ms
u32 sequence
```

Suggested button bits:

```text
0  dpad_up
1  dpad_down
2  dpad_left
3  dpad_right
4  start
5  select
6  ps
7  cross
8  square
9  circle
10 triangle
11 l1
12 r1
13 l3
14 r3
15 l2
16 r2
```

Analog triggers and digital trigger bits are intentionally separate. Script
helpers may set both for convenience.

### RPCS3 Pad Integration

Initial implementation should overlay remote state after normal handler polling
and copilot merge, before `cellPadGetData` observes `m_buttons_external` and
`m_sticks_external`.

The practical patch point is `pad_thread::apply_copilots`:

1. Normal handlers update `pad->m_buttons` and `pad->m_sticks`.
2. `apply_copilots` copies those values into `m_buttons_external` and
   `m_sticks_external`.
3. If D1 remote overlay is enabled for that port and not timed out, overwrite
   `m_buttons_external` and `m_sticks_external` with remote state.
4. If the overlay has timed out, clear it to neutral and leave normal input
   behavior intact.

This avoids changing the RPCS3 input configuration UI and avoids requiring a new
pad handler profile for the first version. A cleaner dedicated handler can be a
later refactor if this becomes long-lived.

Safety requirements:

- Remote input must be disabled by default.
- `D1PadClearV1` must release all buttons and center sticks.
- Any remote state with an expired TTL must auto-clear.
- Remote state must clear on emulator stop, pad reset, and process exit.
- The implementation must never require macOS window focus or Accessibility
  permissions for controller input.

### Python Tooling

Extend `tools/rpcs3ctl.py` rather than adding a separate one-off client.

New low-level commands:

```sh
python3 tools/rpcs3ctl.py pad caps
python3 tools/rpcs3ctl.py pad get --port 0
python3 tools/rpcs3ctl.py pad clear --port 0
python3 tools/rpcs3ctl.py pad set --port 0 --lx 128 --ly 0 --rx 128 --ry 128
python3 tools/rpcs3ctl.py pad press cross --duration 0.08
python3 tools/rpcs3ctl.py pad hold l1 --duration 0.25
python3 tools/rpcs3ctl.py pad stick left --x 0 --y -1 --duration 0.4
```

Human-facing normalized stick helpers should accept `-1.0..1.0`, where:

- `x=-1` means left
- `x=1` means right
- `y=-1` means up
- `y=1` means down

The PINE wire value remains raw `0..255`.

Extend `.d1script` with controller-state commands while preserving the old
commands for compatibility:

```text
pad clear
pad press cross 0.08
pad hold l1 0.25
pad stick left x=0 y=-1 duration=0.4
pad state lx=128 ly=0 rx=128 ry=128 buttons=cross,l1 ttl_ms=500
wait 0.5
screenshot
```

Script execution must clear remote input on normal exit and on Ctrl-C.

### Cursor Movement Primitive

The desired high-level API is:

```sh
python3 tools/rpcs3ctl.py cursor goto --x 842 --y 448
python3 tools/rpcs3ctl.py cursor click --x 842 --y 448
```

This should be implemented above remote pad state, not by sending host mouse or
keyboard events.

The first version can be feedback-based:

1. Capture an RPCS3 screenshot.
2. Locate the Destiny UI cursor by template, color/shape heuristic, or a
   repo-provided detector.
3. Send analog stick state toward the target.
4. Repeat until the cursor is within tolerance for a stable number of samples.
5. Press `cross` when requested.

This is not frame-exact TAS. It is deterministic input injection plus visual
feedback robust enough for menu automation.

The implemented detector is intentionally dependency-free. It parses PNG
screenshots directly, searches for low-chroma bright cursor-ring components,
clusters ring fragments when the cursor overlaps Destiny UI cards, ignores the
known lower-left character-select chrome, and records candidate details in the
JSON output. `cursor goto`/`cursor click` append JSONL traces with measured
cursor positions, distance, stale-step count, and emitted stick state.

Later, if RE finds the UI cursor coordinates in emulated memory, the feedback
source can switch from screenshots to PINE memory reads.

## Completion Targets

### Target 1: RPCS3 Low-Level Pad Injection

Done when:

- The custom RPCS3 build accepts `D1PadCapsV1`, `D1PadSetV1`,
  `D1PadGetV1`, and `D1PadClearV1`.
- `tools/rpcs3ctl.py pad caps` can prove the running emulator supports the
  D1 remote-pad protocol.
- `tools/rpcs3ctl.py pad press cross --duration 0.08` advances a Destiny menu
  without focusing the RPCS3 window or using macOS keyboard events.
- `tools/rpcs3ctl.py pad set --lx/--ly/--rx/--ry` produces observable analog
  movement in a menu or in-game.
- Remote input clears on explicit `pad clear` and after TTL expiry.
- The RPCS3 patch is reproducible from a repo-tracked patch or apply script.

### Target 2: Scripted Controller Sequences

Done when:

- `.d1script` supports remote pad commands for press, hold, stick movement,
  full state set, clear, wait, and screenshot.
- Existing old scripts still parse, or fail with a clear compatibility message.
- Aborting a script releases all buttons and centers sticks.
- A script can boot from a known Destiny menu state and select a character
  without host keyboard injection.

### Target 3: Cursor Positioning

Done when:

- `cursor locate` reports a plausible Destiny cursor position from screenshots
  in the Director or another cursor-driven menu.
- `cursor goto --x N --y M` reaches a target within a documented tolerance,
  initially `<= 20 px`, and remains within tolerance for at least two
  consecutive samples.
- The cursor command logs each measured position and emitted stick vector to a
  small JSONL trace for tuning.
- Failed cursor movement exits by clearing remote pad state.

### Target 4: Basic Director Launch Demo

Done when a single command or script can, from a documented starting state:

- Select the intended character.
- Reach the Director.
- Move the cursor to one hard-coded destination.
- Select that destination.
- Click Launch.

Acceptance target: 3 successful runs out of 3 from the same starting state using
only PINE remote-pad input and screenshots/PINE status for observation.

### Target 5: Operational Documentation

Done when:

- `tools/README.md` documents the new pad commands and script syntax.
- `.agents/skills/rpcs3-control/SKILL.md` tells future agents to prefer remote
  pad commands over Quartz keyboard injection when available.
- The spec points at the durable RPCS3 patch or apply script.
- Failure modes are documented: unsupported RPCS3 build, PINE disabled, stale
  socket, missing screenshot permission for cursor feedback, and lost cursor
  detection.

## Open Questions

- Should the first RPCS3 patch be a direct overlay in `pad_thread`, or should it
  introduce a formal `pad_handler::d1_remote` from the start?
- Should remote input forcibly mark port 0 connected, or require the existing
  Default input profile to create a connected pad?
- What exact screenshot detector is reliable across Director, character select,
  and orbit screens?
- Is a 20 px cursor tolerance enough for destination selection, or does the
  Director need destination-specific snap/click calibration?

## Non-Goals

- Full TAS/movie recording and replay.
- Controlling a physical PS3.
- Replacing protocol/server RE work.
- Depending on macOS virtual HID drivers.
- Upstreaming this as-is to RPCS3.
