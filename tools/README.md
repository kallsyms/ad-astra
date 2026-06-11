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

Run a physical PS3 against the local custom server while capturing traffic:

```sh
sudo /opt/homebrew/bin/python3 tools/ps3_custom_server_capture.py \
  --listen-ip 192.168.1.196 \
  --interface en7 \
  --ps3-ip 192.168.1.195 \
  --dns-upstream 192.168.1.1
```

Set the PS3 DNS server to `--listen-ip`. By default, the script answers only
SignOn `www*.signon.*` and Demonware bdAuth `panther-ps3-auth3.*.demonware.net`
hostnames with that address, starts `tcpdump`, and starts
`.d1/bin/d1-server-current` with PS3-facing HTTP/HTTPS/BAP/STUN/world-UDP/lobby
listeners. STUN hostnames are deliberately left to upstream DNS so a no-peer
Tower replay does not create local `:3074`/`:3075` NAT traffic before BAP
activity setup. Pass repeated `--domain` flags for one-off broader DNS
intercepts. Unless `--server-bin` or `--no-rebuild-server` is passed, it rebuilds
`.d1/bin/d1-server-current` before capture when Go sources are newer than the
binary; when running under `sudo`, it tries to build as `SUDO_USER` to avoid
root-owned local artifacts. Capture metadata records the binary mtime. It signs
the HTTPS leaf certificate with
`.d1/ps3-capture-ca/ca.pem`, so the PS3 must be running an EBOOT patched to
trust that capture CA. By default this now uses
`-bap-replay-capture tower-solo-gold`, which resolves to the confirmed no-peer
June 8 capture `captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl`.
The aliases `tower-solo-20260608-231100` and `tower-solo-20260608-231354` are
additional confirmed no-peer comparison captures. `20260608-231100` is not the
active replay base because it attaches the selected-account `0x12` state
response to the post-`0x15` large `0x25` burst, while the current hardware
branch expects that response after `0x30`. The historical
`20260604-192525` run is annotated as peerful because its pcap has sustained
UDP to two public `:3074` peers; use `tower-peerful-20260604-192525` only as a
peerful comparator. The script
also passes
`-bap-replay-suppress-launch-skipped-promotion` so the post-`0x11`
`0x7b`/`0x12d` Tower launch tail is not sent before the activity BAP connection
starts. `--endpoint-launch-tail-delay <duration>` can opt into
`-bap-replay-endpoint-launch-tail-delay` timer probes, but the default is `0`
because fixed-time release regressed later hardware runs by sending the deferred
tail before the activity stream had reached the matching phase. With the default
`0` delay, `d1-server` uses its shared BAP replay coordinator to release that
tail when activity selected-account progress reaches the retail marker, logging
`send_reason=activity-selected-account-ordering`. For tail-payload bisection,
pass `--endpoint-launch-tail-frame-limit N`; `0` drops the deferred tail, while
positive values send only the first `N` frames. Pass
`--endpoint-launch-tail-frame-skip 1` to suppress the first deferred tail frame
and still send the later frames. Hardware run `20260601-215237` showed that
`skip=1` still early-porpoises, so use combined skip+limit probes to isolate
individual later frames, or use `--endpoint-launch-tail-frame-limit 0` when
debugging the later main `0x02be` boundary.
The older `tower-solo-20260601` alias is a derived replay from
`captures/ps3/traffic/20260601-195044`: it keeps login/Director setup, removes
the first peerful Tower attempt, and makes the later launch cycle with all-zero
BAP `0x10` the replayed activity handoff. It remains useful as a comparison
corpus, but it is no longer the default. The raw whole-capture diagnostic alias is
`tower-solo-whole-20260601`; use trace-diffing tools rather than server-side
activity-connection walking when comparing those captured `:30001` branches.

For the June 9 hardware regression work, `tools/ps3_custom_server_capture.py`
has two diagnostic compatibility profiles:

```sh
sudo /opt/homebrew/bin/python3 tools/ps3_custom_server_capture.py \
  --listen-ip 192.168.1.196 \
  --interface en7 \
  --ps3-ip 192.168.1.195 \
  --dns-upstream 192.168.1.1 \
  --activity-state-udp-endpoint none \
  --compat-profile tower-20260605-flags
```

`tower-20260605-flags` keeps the current `tower-solo-gold` capture but re-enables
the older selected-account replay flags from the hardware run that reached the
second ship fly-in: deferred no-peer probes, post-probe `0x25`/`0x15`
promotion, post-`0x2f` and post-`0x25` poll continuation, status-only
post-`0x25` poll draining, and preserved pre-activity launch records. The
example keeps `--activity-state-udp-endpoint none` so this test is comparable to
the recent early-porpoise runs.

For the temporary Tower/vault demo, add `--demo-vault-gjallarhorn` to the same
command. The wrapper passes `-bap-demo-vault-gjallarhorn` to `d1-server` and
records it in capture metadata. The flag name is historical: the current demo
replays the captured weapon deposit container update from
`captures/ps3/traffic/20260609-154432` on the main BAP connection. By default
the server injects that captured p4 update on the third activity selected-account
kind-`0x12` interaction, which matches the observed postmaster, postmaster,
vault order in `captures/ps3/traffic/20260609-145012`. If the client sends a
real generated `0x0195` vault/item transfer request, the server answers in-flow
with the captured p4 update plus the matching `0x0b` completion. Override with
`--demo-vault-gjallarhorn-incident-ordinal N` if the interaction order changes.
For the current item-kind probe, the wrapper also passes
`--demo-vault-item-kind 0x8e0f` by default, causing the server to rewrite the
captured Khvostov compact item-kind raw value from `0x8e0e` to `0x8e0f` in the
primary runtime item row and in p4 child-body item references paired with the
same runtime item key. Pass `--demo-vault-item-kind 0` to keep the captured
Khvostov value.

```sh
sudo /opt/homebrew/bin/python3 tools/ps3_custom_server_capture.py \
  --listen-ip 192.168.1.196 \
  --interface en7 \
  --ps3-ip 192.168.1.195 \
  --dns-upstream 192.168.1.1 \
  --compat-profile tower-20260605
```

`tower-20260605` intentionally recreates the older mixed replay profile:
main replay from
`captures/ps3/traffic/20260604-192525/decrypted/decrypted_bap.jsonl`, activity
replay from
`captures/ps3/traffic/20260604-192149/decrypted/decrypted_bap.jsonl` connection
`1`, `0x12d` activity-state endpoint policy `drop`, no deferred launch-tail
suppression, and the same selected-account compatibility flags as
`tower-20260605-flags`. Treat this as a diagnostic branch-control profile, not
as the source-of-truth no-peer Tower baseline.

Separately, the script sets
`-bap-replay-activity-state-udp-endpoint <listen-ip>:3074`, which rewrites any
captured `0x12d` activity/world UDP endpoint to the Mac so the pcap can capture
client bdDTLS/world attempts. The generated server command binds that port with
`-world-udp <listen-ip>:3074`, not the generic STUN listener, so tokenized
`0x12d` activity/world packets are logged separately while known Demonware
NAT/bdDTLS packets still fall back to the existing handler. The current solo
Tower baseline has no `0x12d` AWS/world endpoint; activity state moves through
the selected-account BAP stream after the `0x06/0x07` activity handshake. Use
repeated `--server-arg` flags for one-off d1-server experiments.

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
a simple edit-distance ranking for capture connection alignment. It separates
declared body bytes from selected-account trailer bytes so selector/trailer
drift is visible. Use it before adding more selected-account replay special
cases. Pass `--events` when response grouping might hide a delayed or
server-initiated selected-account row; that mode prints raw chronological
`0x08`/`0x09` order without inferring which request a response belongs to.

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

Decode an individual `0x7b` child body through the v1.24 static schema:

```sh
python3 tools/decode_bap_schema_bits.py \
  --handle 0x80801810 \
  --jsonl captures/ps3/traffic/20260601-195044/decrypted/decrypted_bap_solo_tower_branch.jsonl \
  --context 32 \
  --max-depth 4
```

Use `--handle` for the resolved schema handle that corresponds to the child
token, and `--child-token` when a context has multiple children. The output
prints schema field paths, row offsets, presence bits, scalar values, and
bias-decoded signed values. Pass `--full-body` only when the complete payload
hex is needed; large rows are truncated in the label by default.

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
differential analysis, not protocol implementation. `compare` includes
selected-account `0x08`/`0x09` rows by default because they control the current
Tower activity branch; pass `--exclude-selected-account` only for older
resource-row-focused comparisons. Pass `--strict-payloads` when same-id/same-len
protobuf-like packets such as `0x2a`, `0x2b`, or `0xab` might differ in body
content.

For Tower launch trace diffing, use the newer byte-aware comparator. The
example below compares the derived June 1 no-external-UDP branch against the
peerful June 4 `192525` branch; do not label the latter as solo/gold in new
analysis.

```sh
python3 tools/diff_bap_traces.py summary \
  captures/ps3/traffic/20260601-195044/decrypted/decrypted_bap.jsonl \
  captures/ps3/traffic/20260604-192525/decrypted/decrypted_bap.jsonl

python3 tools/diff_bap_traces.py compare \
  --left-label june1-solo --right-label june4-peerful \
  captures/ps3/traffic/20260601-195044/decrypted/decrypted_bap_solo_tower_branch.jsonl \
  captures/ps3/traffic/20260604-192525/decrypted/decrypted_bap.jsonl

python3 tools/diff_bap_traces.py bytes \
  --left-label june1-solo --right-label june4-peerful \
  captures/ps3/traffic/20260601-195044/decrypted/decrypted_bap_solo_tower_branch.jsonl \
  captures/ps3/traffic/20260604-192525/decrypted/decrypted_bap.jsonl
```

By default `compare` auto-picks the activity selected-account connection and
starts at client kind `0x03` (`join_request`). It aligns packets by structural
identity, reports changed body byte spans, and searches changed words in
earlier frames so dynamic session/account values can be traced back to their
source. For main-connection launch windows, use `--focus conn --left-conn 0
--right-conn 0 --start-id 0x10 --start-direction c2s`.
Use `bytes` when you want only raw offset-level packet data differences; it
uses the same alignment and start-window options but does not print recurrence
or counter interpretation. For selected-account `0x08/0x09` packets it prints
the envelope token, envelope header, body, and trailer separately so body
analysis does not hide session-token or declared-length drift.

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

YAML feedback flows support `wait_image` with either one `image:` reference or
an `images:` list. When a list is provided, `tools/rpcs3ctl.py flow` captures
one screenshot per poll and uses the best similarity across all references.
The canonical Tower flow uses this to accept both the older black-screen orbit
prompt reference and the newer `Write Color Buffers` rendered orbit prompt.

## Longer-Term Direction

For menu/login automation this script should be enough. For reliable analog stick motion, a custom RPCS3 input handler or an OS virtual-controller backend will be cleaner than keypress automation.
The active design for that replacement is `notes/rpcs3-remote-pad-control.md`.
