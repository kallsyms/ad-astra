---
name: rpcs3-control
description: Control, inspect, and configure RPCS3 for this Destiny 1 private-server repo using tools/rpcs3ctl.py. Use when Codex needs to start or stop RPCS3, boot Destiny, check emulator/game status through PINE IPC, capture screenshots, send simple keyboard-mapped controller inputs, run .d1script or YAML feedback input scripts, configure RPCS3 network DNS/IP-host redirection, or diagnose the local RPCS3 automation setup.
---

# RPCS3 Control

## Overview

Use the repo-local `tools/rpcs3ctl.py` helper as the first choice for interacting with RPCS3. Keep actions observable and reversible: inspect with `discover`/`status` before launching, avoid sending inputs unless the user asked for interaction, and stop only the tracked RPCS3 process unless the user explicitly wants all RPCS3 instances stopped.

## Tool Surface

RPCS3 has a PINE IPC layer, but PINE is not a full remote-control API.

Use PINE for:

- Emulator status.
- Current title, game id, executable hash, app version, and RPCS3 version.
- Emulated memory read/write when the task explicitly calls for memory inspection or patching.

Use `rpcs3ctl.py` wrappers for:

- CLI boot/start/stop.
- Screenshots.
- Deterministic remote pad input through the local RPCS3 PINE extension.
- Cursor locating/movement helpers built on screenshots plus remote pad input.
- macOS keyboard event injection against RPCS3's default keyboard pad mapping.
- Line-oriented input scripts and YAML feedback/check flows.
- RPCS3 network config fields used for DNS/IP-host redirection.
- RPCS3 runtime log parsing for DNS queries and outbound connect targets.

Do not assume RPCS3 has native controller-script/TAS playback. As of this repo's tool design, `recording.yml` is video/audio recording config and RSX capture replay is graphics replay, not controller input replay.

Do not assume RPCS3 has a general HTTP or SOCKS proxy option. Use its `Net: IP swap list` DNS hook for hostname redirection. Direct IP connections still need OS-level packet redirection or a game/client patch.

## First Checks

Run these non-invasive checks before changing emulator state:

```sh
python3 tools/rpcs3ctl.py discover
python3 tools/rpcs3ctl.py status
```

`discover` prints the RPCS3 binary path, config dir, detected installed games, and the default boot target. In this repo, Destiny usually resolves to game id `NPUB31202`.

`status` prints the tracked PID, detected RPCS3 processes, and PINE state when the IPC socket exists. A missing IPC socket usually means RPCS3 is not running, IPC is disabled, or no game has started.

## Enable PINE IPC

Enable RPCS3 IPC once:

```sh
python3 tools/rpcs3ctl.py enable-ipc
```

If RPCS3 is already running, restart it after enabling IPC. On macOS, PINE uses a Unix socket under `$TMPDIR` named `rpcs3.sock` for the default port `28012`.

## Start And Stop

Start Destiny through RPCS3 and wait briefly for PINE metadata. The helper
passes RPCS3's `Default` input profile for no-GUI starts so keyboard-pad
automation works:

```sh
python3 tools/rpcs3ctl.py start --wait-pine 10
```

Useful variants:

```sh
python3 tools/rpcs3ctl.py start --game-id NPUB31202
python3 tools/rpcs3ctl.py start --boot-path "$HOME/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.BIN"
python3 tools/rpcs3ctl.py start --input-config OtherProfile
```

Stop the process started by this helper:

```sh
python3 tools/rpcs3ctl.py stop
```

Use `stop --all` only when the user explicitly wants every detected RPCS3 process stopped.

## Network Redirection

Show RPCS3 network settings:

```sh
python3 tools/rpcs3ctl.py network
```

Inspect DNS queries and connect targets from the RPCS3 runtime log:

```sh
python3 tools/rpcs3ctl.py dns-log
python3 tools/rpcs3ctl.py dns-log --tail-lines 20000 --events
```

Use DNS query hostnames as candidates for `--add-swap`. Use connect targets to spot direct IP traffic or the IP chosen after DNS resolution. Read `notes/network-observations.md` for the current Destiny host/domain findings before changing redirects.

Add one DNS/IP-host switch:

```sh
python3 tools/rpcs3ctl.py network --add-swap "*.deadorbit.net=127.0.0.1"
```

Replace all mappings:

```sh
python3 tools/rpcs3ctl.py network --swap-list "host1.example=127.0.0.1&&*.example.net=127.0.0.1"
```

Set DNS or PSN/internet status when needed:

```sh
python3 tools/rpcs3ctl.py network --dns 127.0.0.1 --internet Connected --psn RPCN
```

Restart RPCS3 after changing network config. RPCS3 parses IP/Host switches at game startup, and the DNS hook matches host patterns case-insensitively with `*` wildcards.

## Client Patches

Use `tools/patch_eboot.py` when Destiny needs low local UDP binds moved off privileged ports:

```sh
python3 tools/patch_eboot.py
python3 tools/rpcs3ctl.py start --boot-path "$HOME/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.d1patch.elf"
```

The helper writes a patched copy named `EBOOT.d1patch.elf` by default and leaves `EBOOT.BIN` plus the original decrypted `EBOOT.elf` alone. The default ports are UDP `10001` for the Demonware game socket and UDP `10002` for the later voice-adjacent socket. Read `notes/client-patches.md` for the current addresses and verification status before changing the patch.

The updated 1.24 helper has an experimental
`tools/patch_eboot_124_bootstrap.py --patch-content-verification-skip` hook at
VA `0x00363154`, but RPCS3 runtime verification showed it does not remove the
visible content-verification wait. Treat it as failed/diagnostic until a new
hook is found. For physical PS3 output, patch the ELF first and then use
`tools/ps3_self_patch_in_place.py`; do not use generic fSELF/NPDRM wrapping for
this console.

## Inspect PINE

Run metadata queries:

```sh
python3 tools/rpcs3ctl.py pine status
python3 tools/rpcs3ctl.py pine title
python3 tools/rpcs3ctl.py pine id
python3 tools/rpcs3ctl.py pine version
python3 tools/rpcs3ctl.py pine game-version
```

Read or write memory only when the user explicitly requests emulator memory work or the current task requires it:

```sh
python3 tools/rpcs3ctl.py pine read32 0x10000
python3 tools/rpcs3ctl.py pine write32 0x10000 0x12345678
```

Treat writes as invasive. State the target address and value before doing them.

## BAP Marker Reads

For the current Destiny private-server BAP `0x0b` investigation, prefer the
labeled marker reader over raw `read32` loops:

```sh
python3 tools/read_bap0b_markers.py
python3 tools/read_bap0b_markers.py --watch 0.5
```

The matching diagnostic EBOOT is built with:

```sh
python3 tools/patch_eboot.py \
  --output "$HOME/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.d1bap0bsecondary.elf" \
  --ca-cert .d1/certs/d1-local.crt \
  --patch-demonware-auth \
  --patch-content-manifest-signature \
  --patch-content-manifest-defaults \
  --patch-bap0b-secondary-markers
```

For the narrower generated-dispatch probe, use:

```sh
python3 tools/patch_eboot.py \
  --output "$HOME/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.d1bap0bdispatch.elf" \
  --ca-cert .d1/certs/d1-local.crt \
  --patch-demonware-auth \
  --patch-content-manifest-signature \
  --patch-content-manifest-defaults \
  --patch-bap0b-dispatch-markers
```

For the inbound response parser/event-apply boundary, use:

```sh
python3 tools/patch_eboot.py \
  --output "$HOME/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.d1bap0bingressdispatch.elf" \
  --ca-cert .d1/certs/d1-local.crt \
  --patch-demonware-auth \
  --patch-content-manifest-signature \
  --patch-content-manifest-defaults \
  --patch-bap0b-ingress-markers \
  --patch-bap0b-dispatch-markers
```

For the current event-apply queue-admission probe, use:

```sh
python3 tools/patch_eboot.py \
  --output "$HOME/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.d1bapapply.elf" \
  --ca-cert .d1/certs/d1-local.crt \
  --patch-demonware-auth \
  --patch-content-manifest-signature \
  --patch-content-manifest-defaults \
  --patch-bap0b-ingress-markers \
  --patch-bap-event-apply-markers \
  --patch-bap0b-dispatch-markers
```

For the type-0x11 secondary builder boundary, combine the current BAP probes
with:

```sh
python3 tools/patch_eboot.py \
  --output "$HOME/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.d1type11builderprobe.elf" \
  --ca-cert .d1/certs/d1-local.crt \
  --patch-demonware-auth \
  --patch-content-manifest-signature \
  --patch-content-manifest-defaults \
  --patch-bap0b-ingress-markers \
  --patch-bap-event-apply-markers \
  --patch-bap-secondary-router-markers \
  --patch-bap-sim-event-markers \
  --patch-bap-type11-builder-markers
```

Then read `0x0d70..0x0d75` with `tools/read_bap0b_markers.py` to determine
whether `0x00418d80` is reached before the type-0x11 serializer.

For the current route-state gate probe, build:

```sh
python3 tools/patch_eboot.py \
  --output "$HOME/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.d1routestate.elf" \
  --ca-cert .d1/certs/d1-local.crt \
  --patch-demonware-auth \
  --patch-content-manifest-signature \
  --patch-content-manifest-defaults \
  --patch-bap0b-ingress-markers \
  --patch-bap-secondary-router-markers \
  --patch-bap-sim-event-markers \
  --patch-bap-type11-builder-markers \
  --patch-bap-route-state-markers
```

This marker set is for the generated BAP `0x0b` route-enable state. The key
labels are `route_setter_*`, `route_mode_*`, `router_gate1_ret`, and
`router_gate2_ret`. Prefer the router gate labels for the actual route decision;
the broad `0x0066c2d4` route-gate snapshot can be overwritten by later callers.

For the route-enabled builder selection probe, build:

```sh
python3 tools/patch_eboot.py \
  --output "$HOME/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.d1routesource.elf" \
  --ca-cert .d1/certs/d1-local.crt \
  --patch-demonware-auth \
  --patch-content-manifest-signature \
  --patch-content-manifest-defaults \
  --patch-bap-route-state-markers \
  --patch-bap-route-source-markers \
  --patch-bap-route-dispatch-markers
```

This marker set records whether the alternate route-enabled builder path
`0x00302f14` passes its gate and calls `0x00302728`. The route-dispatch marker
also records registry slot initialization/readiness checks and the slot handler
selected by dispatcher `0x0011faf0`; check labels `route_dispatch_*` with
`tools/read_bap0b_markers.py`. Route-source reuses the route-copy cave, so do
not combine it with `--patch-bap-route-copy-markers`. Route-dispatch reuses the
type-0x11 builder cave, so do not combine it with
`--patch-bap-type11-builder-markers`.
A temporary generic constructor hook at `0x00d24a4c` crashed before the first
BAP `0xfa` keepalive and is intentionally not part of this flag.

As of `EBOOT.d1routedispatch4.elf`, the route-dispatch marker flag also records
the id `0x0b` scheduler/materializer path through labels
`route_id0b_scheduler_*`, `route_id0b_materialize_*`, and
`route_id0b_handler_*`. The 2026-05-11 run reached the normal generated-`0x0b`
then `centipede` boundary, with scheduler wrapper `0x00302400` reached `0xa2`
times but runtime threshold `DAT_0176ea28 == 0xffffffff`. That negative
threshold prevents calls to materializer `0x00301af0`, so the current server
flow is blocked before id `0x0b` registry materialization. The zero-byte marker
file `.d1/runlogs/markers-routedispatch4-after-cross-20260511.txt` is invalid
due to a shutdown race; use the progress-log values instead.

For the alternate direct id `0x0b` materializer path, add
`--patch-bap-id0b-direct-gate-markers`. It records labels
`route_id0b_direct_pre_*` at `0x0029e710` and
`route_id0b_direct_done_*` at `0x0029e71c`, using cave `0x01273cb0`. The
prepared artifact is `EBOOT.d1id0bgate.elf`; dry-run and disassembly validation
passed, but the first runtime trial was invalid: it stayed at title after Cross,
only NAT traffic reached the server, RPCS3 paused with SPU `Unknown STOP code:
0x4d`, and both direct-gate counts remained zero. Do not use
`EBOOT.d1id0bgate.elf` as protocol evidence until the cave placement or marker
combination is revised. Do not combine this flag with
`--patch-bap-event-queue-markers`, the disabled world-goal marker flag, or broad
scheduler-inner markers.

Do not use `--patch-bap-world-goal-markers` or `EBOOT.d1worldgoal.elf` for now.
The 2026-05-11 world-controller-goal-data marker trampoline crashed before
SignOn/BAP traffic, and `tools/patch_eboot.py` now rejects that flag until the
trampoline is reworked.

Resolve live BAP `0x7b` parent/child descriptor handles through PINE with:

```sh
python3 tools/resolve_bap7b_descriptors.py
```

Use this after Destiny has booted far enough for PINE reads to work. The script
prints the live descriptor table, schema registry pointers, child handles,
resolved schema addresses, and child header tokens used by `0x7b` payloads.

These markers are observational only. Do not treat marker-patched bootflow
progress as proof of a clean server implementation unless the same behavior is
later reproduced without diagnostic markers.

The 2026-05-11 dispatch-only run reproduced clean `centipede` after generated
BAP id `0x0b`, but `last_tag` remained zero and neither `0x0041a00c` nor
`0x004182c8` fired. If investigating this response next, instrument the handoff
from `0x004181cc`/`0x00417740` event apply into the later queued
consumer/scheduler path before adding more generated schema callback markers.

The combined ingress+dispatch run hit `last_tag=0x0b13`: parser return `1`,
consumed `0x40`, payload length `0x2f`, and `apply_ret=0x43db1500`. The
generated-completion consumer still did not fire. The next useful marker target
is inside `0x00417740`, not the encrypted socket layer or `0x004182c8` itself.

The combined ingress+event-apply+dispatch run hit `last_tag=0x0b24`: validator
returned `1`, row allocation returned `0x43db1500`, the row was inserted with
count becoming `1`, and generated-dispatch markers stayed zero. Current
boundary: the generated `0x0b` is structurally parsed and queued by
`0x00417740`, but the queued row is not drained into `0x004182c8` before the
client closes BAP/lobby and shows `centipede`. Next targets are the drain path
around `0x004185b8`/`0x0041865c`, manager queue predicates, and server response
ordering/semantics.

As of the current BAP `0x0b` work, the marker reader also labels
`parser_lookup_shifted_index`, `parser_lookup_table_base`,
`parser_lookup_result`, and `parser_lookup_lr`. For id `0x0b`, a shifted index
of `0x2c` means the table lookup used id `0x0b`.

The same marker reader now labels post-retire pump fields through the
`0x00414940` bootflow loop, `bootflow_caller_epilogue_*`, and first scheduler
callbacks after the loop returns to `0x0079740c`. The parser table, the
`0x00418cf4` slot-0 call, the `0x007c47d8` caller, the `0x007c4c7c` outer
caller, the `0x007c5318` high caller, the `0x007c5cf4` state-machine tick, the
first `0x00414940` loop, the scheduler event target `0x00122090`, and its
first inner callback target `0x002fef8c` all returned or were non-null in the
marker-only run. Stage 19 was still parked at state `+0x30=7`, `+0x34=2`.

Caveat: the current tick-call marker wraps `bl 0x007c5cf4` from inside the
marker cave, so `state_machine_epilogue_saved_lr` may show the cave return
address. Use `bootflow_caller_epilogue_saved_lr` for the outer return boundary.

Latest scheduler marker labels to check first:

```text
scheduler_global_target
scheduler_event_target
scheduler_inner_target
scheduler_inner_ret
scheduler_lookup_ret
```

The current marker set also records later `0x00122090` state at `0x001220e8`,
`0x0012210c`, and `0x00122174`. In the latest run, `0x00121e40` returned `0`,
which disassembles as an empty ring/queue pop and follows the normal
`beq 0x00122100` exit. Do not treat that as the null-PC source.

If `last_tag` is still `0x0bf2` with target `0x002fef8c`, the next useful
instrumentation point is inside `0x002fef8c` or around its direct subcalls, not
the BAP parser table or the empty completion queue in `0x00122090`.

Do not use `tools/patch_eboot.py --patch-scheduler-inner-markers` as a baseline
diagnostic. The broad wrapper version is too invasive: one cave address executed
as runtime zeroes, and the retargeted loaded-cave version paused before SignOn
with SPU STOP `0x8c`. Prefer adding one or two narrow call-site markers instead.

## Screenshots

Capture the RPCS3 window:

```sh
python3 tools/rpcs3ctl.py screenshot
```

The helper saves screenshots under `.d1/screenshots/` by default. macOS may require Screen Recording permission for the terminal app.

## Inputs

Use input injection only after RPCS3 is running and the user expects
interaction. Prefer deterministic remote pad input when `pad caps` succeeds:

```sh
python3 tools/rpcs3ctl.py pad caps
python3 tools/rpcs3ctl.py pad press cross --duration 0.08
python3 tools/rpcs3ctl.py pad stick left --x 1 --y 0 --duration 0.25
python3 tools/rpcs3ctl.py pad clear --all
```

The remote pad path requires the custom RPCS3 patch tracked at
`patches/rpcs3/d1-remote-pad-control.patch`. It does not require macOS window
focus or Accessibility keyboard-event delivery.

Use cursor helpers for Destiny menu targets when coordinates are easier than
raw stick timing:

```sh
python3 tools/rpcs3ctl.py cursor locate
python3 tools/rpcs3ctl.py cursor goto --x 842 --y 390 --tolerance 25
python3 tools/rpcs3ctl.py cursor click --x 842 --y 390 --trace .d1/runlogs/cursor.jsonl
```

The cursor detector captures the RPCS3 window and refuses accidental full-screen
captures when window bounds are unavailable unless `--full-screen` is explicit.
Use `--trace` when tuning movement; it records each measured cursor position and
emitted pad state as JSONL.

Use keyboard injection as a fallback. The helper maps RPCS3's default keyboard
pad bindings:

```sh
python3 tools/rpcs3ctl.py tap cross
python3 tools/rpcs3ctl.py hold ls_up 1.0
python3 tools/rpcs3ctl.py combo l1 r1 --duration 0.2
```

Supported controller-style names include `cross`, `circle`, `square`, `triangle`, `start`, `select`, `ps`, `dpad_up`, `dpad_down`, `dpad_left`, `dpad_right`, `ls_up`, `ls_down`, `ls_left`, `ls_right`, `rs_up`, `rs_down`, `rs_left`, `rs_right`, `l1`, `l2`, `l3`, `r1`, `r2`, and `r3`.

On macOS, keyboard injection requires Accessibility permission for the terminal app.

## Input Scripts

Use `.d1script` files for repeatable menu probing:

```sh
python3 tools/rpcs3ctl.py script tools/input_examples/menu_probe.d1script
```

Dry-run a script before sending real input:

```sh
python3 tools/rpcs3ctl.py script tools/input_examples/menu_probe.d1script --dry-run
```

Script commands:

```text
wait 1.0
tap cross
hold ls_up 0.5
combo l1 r1 0.2
screenshot
```

Keep scripts short and checkpoint with screenshots. Timing is wall-clock based, so do not treat scripts as deterministic gameplay automation.

Use YAML `flow` scripts when menu automation needs screen feedback:

```sh
uv run tools/rpcs3ctl.py flow tools/input_examples/flow_example.yml --dry-run
uv run tools/rpcs3ctl.py flow my-flow.yml --output-dir .d1/runlogs/flow-review
```

Use `uv run` for `flow`; `tools/rpcs3ctl.py` has inline script metadata for
`PyYAML` and `Pillow`. Direct `python3` is fine for stdlib-only commands, and
also works for `flow` only if those packages are already installed.

Common YAML shape:

```yaml
name: character-select-smoke
defaults:
  timeout: 30
  screenshot_interval: 1.0
  similarity_threshold: 0.93
  cursor:
    tolerance: 25
    samples: 2
steps:
  - wait_image: {image: reference.png, threshold: 0.93, timeout: 60}
  - move_cursor: {x: 842, y: 390}
  - assert_text: {contains: "Create New Guardian", timeout: 10}
  - press: cross
  - click: {x: 842, y: 390}
  - stick: {stick: left, x: 0.0, y: -1.0, duration: 0.25}
  - wait: 1.0
  - screenshot: after-step.png
```

Supported flow steps:

- `wait_image`: poll screenshots until the current screen reaches a similarity
  threshold against `image`/`path`/`reference`; optional `timeout`, `interval`,
  `threshold`, and `region`.
- `move_cursor`: move the Destiny cursor to `x`, `y` using the remote pad.
- `click`: move the cursor to `x`, `y`, then press `cross`.
- `assert_text`: OCR the screen and require `text`, `contains`, or `matches`.
- `press` / `hold`: send remote pad button input such as `cross` or
  `[l1, r1]`.
- `stick`: hold a normalized left/right stick vector with `x` and `y` in
  `-1.0..1.0`.
- `wait`: sleep for seconds.
- `screenshot`: capture a named checkpoint screenshot.

Relative paths are resolved from the YAML file's directory. `wait_image` polls
through a temporary screenshot path and overwrites it each interval. Do not
retain every poll screenshot. Pass `--output-dir` only when review artifacts
are needed; it saves one PNG after each completed step, a failure PNG on
failure, and `flow-summary.json`. `assert_text` requires `tesseract` on `PATH`.

## Troubleshooting

If PINE fails, run `status` and verify that `enable-ipc` has been run and RPCS3 was restarted.

If `start` fails, run `discover` and use the printed EBOOT path with `--boot-path`.

If inputs do not work, confirm RPCS3 is frontmost, macOS Accessibility
permission is granted, and the runtime log says `Pad 0: device='Keyboard',
handler=Keyboard`. No-GUI starts should get this via the helper's default
`--input-config Default`.

If screenshots are blank or denied, grant macOS Screen Recording permission and retry `screenshot --full-screen` to distinguish window bounds problems from OS permission problems.

2026-05-11: `EBOOT.d1serverbase.elf` is the current marker-free baseline build for private-server runs. It includes only the needed local-server patches and no diagnostic marker caves. Use it when checking whether a server change improves the actual game behavior; reserve marker EBOOTs for narrowed RE questions.
