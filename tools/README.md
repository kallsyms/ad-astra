# RPCS3 Automation Tools

`rpcs3ctl.py` is a dependency-free helper for the early Destiny 1 private-server workflow.

RPCS3 has a real IPC layer, PINE, but it is not a full remote-control API. PINE can report emulator status, current title metadata, and read/write emulated memory. Launching, stopping, screenshots, and input still need to be handled outside PINE.

## What I found

- No public RPCS3-specific MCP server turned up in web/GitHub searches.
- There is at least one PCSX2 MCP/debugger project, but it targets a modified PCSX2 client and the PS2 debugger surface, not RPCS3.
- RPCS3's source and config tree show video/audio recording and RSX capture replay, not native input movie/TAS recording or input script playback.
- RPCS3 can boot from the CLI with options such as `--no-gui`, `--headless`, `--fullscreen`, `--input-config`, `--savestate`, and game id boot targets.
- RPCS3 does not expose a general proxy setting. For server redirection, use `Net -> IP swap list` / IP-Host switches. RPCS3's DNS hook answers matching hostname lookups with configured IPv4 addresses before packets leave the emulator.
- Current Destiny network observations live in `notes/network-observations.md`.

## Setup

Enable RPCS3 IPC once:

```sh
python3 tools/rpcs3ctl.py enable-ipc
```

If RPCS3 is already running, restart it after changing IPC settings.

Discover local paths and installed games:

```sh
python3 tools/rpcs3ctl.py discover
```

## Common Commands

Start Destiny through RPCS3:

```sh
python3 tools/rpcs3ctl.py start --wait-pine 10
```

Check process and PINE state:

```sh
python3 tools/rpcs3ctl.py status
python3 tools/rpcs3ctl.py pine title
python3 tools/rpcs3ctl.py pine id
```

Show RPCS3 network redirection settings:

```sh
python3 tools/rpcs3ctl.py network
```

Inspect DNS queries and outbound connect targets from RPCS3's runtime log:

```sh
python3 tools/rpcs3ctl.py dns-log
python3 tools/rpcs3ctl.py dns-log --tail-lines 20000 --events
```

Route game hostnames to a local server:

```sh
python3 tools/rpcs3ctl.py network --add-swap "*.deadorbit.net=127.0.0.1"
```

Multiple mappings are separated internally with `&&`:

```sh
python3 tools/rpcs3ctl.py network --swap-list "host1.example=127.0.0.1&&*.example.net=127.0.0.1"
```

Restart RPCS3 after changing network settings. The mapping affects DNS lookups only; direct IP connections need OS-level packet redirection or a game/client patch.

Create a patched decrypted EBOOT copy that avoids the macOS privileged low UDP binds:

```sh
python3 tools/patch_eboot.py
python3 tools/rpcs3ctl.py start --boot-path "$HOME/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.d1patch.elf"
```

The default patch changes the Demonware game-socket local bind request to UDP `10001` and the later voice-adjacent local bind request to UDP `10002`. See `notes/client-patches.md` before changing ports or patching in place.

For no-sudo SignOn/bdAuth iterations on the repo-local HTTPS server, build with
the local HTTPS port patch:

```sh
python3 tools/patch_eboot.py \
  --output "$HOME/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.d1nosudo.elf" \
  --local-https-port 8443 \
  --ca-cert .d1/certs/d1-local.crt \
  --patch-demonware-auth \
  --patch-content-manifest-signature \
  --patch-content-manifest-defaults
```

This keeps the retail Demonware auth hostnames intact and patches the bdAuth
port immediate instead. Do not add `:8443` to the Demonware auth host strings;
the client already formats bdAuth URLs with a separate port argument.

For the current SignOn bootstrap boundary, use one of the marker-only probes
below, then read the labeled state through PINE:

```sh
python3 tools/patch_eboot.py ... --patch-signon-success-markers
python3 tools/patch_eboot.py ... --patch-signon-pump-markers
python3 tools/read_signon_state.py
```

`--patch-signon-success-markers` records the parsed SignOn success payload and
manager copy. `--patch-signon-pump-markers` records the result-code switch in
`FUN_00b6b8a4`, including whether public state `3` was published.

Create the current marker-only BAP `0x0b` secondary-queue diagnostic EBOOT:

```sh
python3 tools/patch_eboot.py \
  --output "$HOME/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.d1bap0bsecondary.elf" \
  --ca-cert .d1/certs/d1-local.crt \
  --patch-demonware-auth \
  --patch-content-manifest-signature \
  --patch-content-manifest-defaults \
  --patch-bap0b-secondary-markers
```

Read the labeled marker window while RPCS3 is running:

```sh
python3 tools/read_bap0b_markers.py
python3 tools/read_bap0b_markers.py --watch 0.5
```

Create the current focused BAP response queue-admission diagnostic EBOOT:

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

Stop the tracked RPCS3 process:

```sh
python3 tools/rpcs3ctl.py stop
```

Take a screenshot:

```sh
python3 tools/rpcs3ctl.py screenshot
```

Send a single default keyboard-mapped input:

```sh
python3 tools/rpcs3ctl.py tap cross
python3 tools/rpcs3ctl.py hold ls_up 1.0
python3 tools/rpcs3ctl.py combo l1 r1 --duration 0.2
```

When the custom RPCS3 build includes `patches/rpcs3/d1-remote-pad-control.patch`,
prefer deterministic remote pad input over keyboard injection:

```sh
python3 tools/rpcs3ctl.py pad caps
python3 tools/rpcs3ctl.py pad press cross --duration 0.08
python3 tools/rpcs3ctl.py pad stick left --x 1 --y 0 --duration 0.25
python3 tools/rpcs3ctl.py pad set --lx 128 --ly 0 --ttl-ms 500
python3 tools/rpcs3ctl.py pad clear --all
```

Cursor helpers use screenshots plus a lightweight built-in PNG detector, then
drive the cursor with the remote pad overlay:

```sh
python3 tools/rpcs3ctl.py cursor locate
python3 tools/rpcs3ctl.py cursor goto --x 842 --y 448 --trace .d1/runlogs/cursor.jsonl
python3 tools/rpcs3ctl.py cursor click --x 842 --y 448
```

Use `--trace` when tuning cursor movement. The JSONL trace records each
measured cursor position plus the emitted stick state and duration. Cursor
screenshots must come from the RPCS3 window; the helper refuses accidental
full-screen cursor captures unless `--full-screen` is explicit.

Run an input script:

```sh
python3 tools/rpcs3ctl.py script tools/input_examples/menu_probe.d1script
```

Run a feedback/check flow with YAML:

```sh
uv run tools/rpcs3ctl.py flow tools/input_examples/flow_example.yml
uv run tools/rpcs3ctl.py flow my-flow.yml --output-dir .d1/runlogs/flow-review
```

Flow scripts use the inline `uv` dependencies in `tools/rpcs3ctl.py` for
`PyYAML` and `Pillow`. They are meant for deterministic menu automation with
screen feedback rather than blind sleeps. Relative paths in a flow are resolved
from the YAML file's directory. Supported step forms include:

```yaml
steps:
  - wait_image: {image: reference.png, threshold: 0.93, timeout: 60}
  - move_cursor: {x: 842, y: 390, tolerance: 25}
  - assert_text: {contains: "Create New Guardian", timeout: 10}
  - press: cross
  - click: {x: 842, y: 390}
  - stick: {stick: left, x: 0.0, y: -1.0, duration: 0.25}
  - wait: 1.0
```

`wait_image` captures into a temporary file once per polling interval and
compares against the reference with a downsampled Pillow similarity score.
`assert_text` uses `tesseract` from `PATH` for OCR when that step is present.
Polling screenshots are not retained. Passing `--output-dir` writes one review
PNG after each completed step, a failure PNG for a failed step, and
`flow-summary.json`.

Summarize selected-account activity streams and compare a live server runlog
against hardware captures:

```sh
python3 tools/analyze_selected_account.py \
  .d1/runlogs/server-tower-latest.log \
  captures/ps3/traffic/20260529-001245/decrypted/decrypted_bap_titan_light8_tower_merge.jsonl \
  --compare
```

The tool prints client kind sequences, response bursts after each request, and
a simple edit-distance ranking for capture connection alignment. Use it before
adding more selected-account replay special cases.

Input injection and window screenshots use macOS accessibility/screen-recording permissions. Grant those to the terminal app running the script if macOS blocks events or capture.

Generate a focused RPCS3 GDB command file for the current BAP event-replay
blocker:

```sh
python3 tools/rpcs3_gdb_probe.py event-replay
gdb -q -x .d1/gdb/event-replay.gdb
```

That probe installs software breakpoints at `0x00419dcc` and the two following
branch targets, continues the stopped target, and prints the game-instance
branch globals, event row, and manager queue state when the generated BAP `0x0b`
response is replayed. RPCS3's GDB stub stops the emulated target on attach, so
run `continue` after inspecting values if the probe is generated without
`--continue-after-hit`. The stub rejected hardware breakpoints during the
2026-05-10 event-replay trial; use `--break-kind hbreak` only as an experiment.

The more relevant current probe follows the generated response through local
dispatch and parser/queue code:

```sh
python3 tools/rpcs3_gdb_probe.py response-dispatch --continue-after-hit
gdb -q -x .d1/gdb/response-dispatch.gdb
```

That installs breakpoints at `0x008248b0`, `0x00419d90`, `0x004181cc`,
`0x00418270`, `0x004182b4`, `0x00417740`, `0x0041865c`, and `0x004182c8`.
Use it with a short diagnostic `-bap-0a-delay` so GDB is attached before the
server sends generated BAP id `0x0b`. The generated command files tell GDB to
pass through RPCS3's recurring `SIGTRAP` at `0x000f7cf8`; if the emulator still
pauses there, run `continue`.

Resolve live BAP `0x7b` parent/child descriptor handles through PINE:

```sh
python3 tools/resolve_bap7b_descriptors.py
```

Run this after Destiny is booted with PINE available. It prints the live BAP
table pointer, schema registry pointer, parent slots, child descriptor handles,
resolved schema addresses, and child header tokens needed when constructing
`0x7b` server pushes.

Summarize decrypted retail BAP `0x7b` pushes from a capture:

```sh
python3 tools/analyze_bap7b_capture.py \
  captures/ps3/traffic/20260529-003132/decrypted/decrypted_bap.jsonl \
  --timeline \
  --dump-payloads captures/ps3/analysis/bap7b-payloads
```

The analyzer parses parent/child headers, groups child tokens and keys, searches
the child payloads for known Stage20/resource marker words, and can dump each
child payload as a standalone blob for follow-up schema or package probes.

Compare May 28/29 decrypted BAP captures and inspect generated-request
exchanges:

```sh
python3 tools/diff_bap_capture.py summary captures/ps3/traffic/20260529-003132/decrypted/decrypted_bap.jsonl
python3 tools/diff_bap_capture.py compare --limit 30 \
  /tmp/d1-capture-decrypt/20260528-234639/decrypted_bap.jsonl \
  /tmp/d1-capture-decrypt/20260528-234941/decrypted_bap.jsonl
python3 tools/diff_bap_capture.py exchange --token 0x0193 --scan-keys \
  captures/ps3/traffic/20260529-003132/decrypted/decrypted_bap.jsonl
python3 tools/diff_bap_capture.py exchange --token 0x01f8 \
  /tmp/d1-capture-decrypt/20260529-001245/decrypted_bap.jsonl
```

This tool normalizes away obvious context/sequence noise and is meant for
differential analysis, not protocol implementation.

For runtime replay, `tools/rpcs3_rsp_probe.py` has a `bap7b-child-apply` group
that logs child header tokens, parent key/type, token-to-class lookup returns,
schema decode call state, and target resource rows.

Do not use `tools/patch_eboot.py --patch-bap-world-goal-markers` right now.
The current world-controller-goal-data marker trampoline crashed before
SignOn/BAP traffic in the 2026-05-11 probe, and the patcher rejects the flag
until that trampoline is reworked.

## Input Script Format

The format is intentionally small:

```text
# comments are ignored
wait 1.0
tap cross
hold ls_up 0.5
combo l1 r1 0.2
pad press cross 0.08
pad stick left x=1 y=0 duration=0.25
pad state lx=128 ly=0 buttons=cross ttl_ms=500
pad clear
screenshot
```

Supported input names match RPCS3's default keyboard pad mapping: `cross`, `circle`, `square`, `triangle`, `start`, `select`, `ps`, `dpad_up`, `dpad_down`, `dpad_left`, `dpad_right`, `ls_up`, `ls_down`, `ls_left`, `ls_right`, `rs_up`, `rs_down`, `rs_left`, `rs_right`, `l1`, `l2`, `l3`, `r1`, `r2`, `r3`.

## Longer-Term Direction

For menu/login automation this script should be enough. For reliable analog stick motion, a custom RPCS3 input handler or an OS virtual-controller backend will be cleaner than keypress automation.
The active design for that replacement is `notes/rpcs3-remote-pad-control.md`.
