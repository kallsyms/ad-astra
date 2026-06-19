# 2026-06-18 RPCS3 / EBOOT Stability Check

Context: the game appeared frozen after exploratory private-server work, so the
working theory shifted from a client/ELF hook problem to a possible bad server
patch.

## Branch / Revert Provenance

- Preserved the exploratory server commit on
  `exploratory/wip-v2-destination-research-20260618` at
  `2a649a0 WIP v2 destination research`.
- Stashed dirty RE work before reverting:
  `stash@{0}: On main: wip before reverting exploratory server patch 2026-06-18`.
- Reverted the exploratory commit on `main` with
  `684ff92 Revert "WIP v2 destination research"`.
- Created `research/quests-cutscenes-inventory-npc-20260618` from the reverted
  `main` and reapplied the RE stash there, resolving
  `tools/decode_bap_schema_bits.py` in favor of the research version.
- `go test ./...` passed after the revert.

## Current Default Boot Target

`tools/rpcs3ctl.py discover` resolves Destiny to:

- game id: `NPUB31202`
- default EBOOT:
  `/Users/nickgregory/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.BIN`
- RPCS3 binary:
  `.d1/rpcs3-src/build-d1-gdb-llvm19-pbfix-sdlhid-off/bin/rpcs3.app/Contents/MacOS/rpcs3`

`tools/rpcs3ctl.py status` showed RPCS3 stopped:

- no tracked PID
- no detected RPCS3 process
- PINE error: `RPCS3 is not running.`

## Default EBOOT Identity

`EBOOT.BIN` is a decrypted 64-bit big-endian PowerPC ELF, not a SELF.

Hashes:

- `EBOOT.BIN`:
  `81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c`
- `EBOOT.1.24.signon8443.signedmanifest.elf`:
  `81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c`
- stock-ish decrypted `EBOOT.elf`:
  `e14e1cedaf85a10ef08a3d4b86d86ff942f222cd27fde9a68d612947169846c6`
- diagnostic `EBOOT.1.24.signon8443.signedmanifest.activityterm.elf`:
  `895d2464b4bc3c820161aa79b282c3c58e9689ab99943b52e256f26bab6ffcbc`

Conclusion: the default game ELF is not stock, but it is the marker-free
`EBOOT.1.24.signon8443.signedmanifest.elf` local-bootstrap build. It is not
the activity-terminal diagnostic build and does not match the raw 1D marker
builds present in `USRDIR`.

The matching sidecar
`EBOOT.1.24.signon8443.signedmanifest.elf.patches.json` lists exactly three
patches:

- force netctl connected-state return value
- route SignOn HTTPS URL format to port 8443
- add the leading slash back to the SignOn path format

No diagnostic marker-cave patches are listed for the default boot EBOOT.

## RPCS3 Config / Source State

The RPCS3 config has invasive debug/hook toggles disabled:

- `Assume External Debugger: false`
- `Hook static functions: false`
- `PPU Debug: false`
- `SPU Debug: false`
- `PPU Decoder: Interpreter (static)`
- `SPU Decoder: Interpreter (dynamic)`

The local RPCS3 tree is the expected custom D1 automation build:

- HEAD: `c61cc7e5e Add D1 automation and trace support`
- branch state: `master...origin/master [ahead 1, behind 50]`
- dirty files:
  - `rpcs3/Emu/RSX/Program/Assembler/FPOpcodes.cpp`
  - `rpcs3/Emu/RSX/Program/Assembler/FPToCFG.cpp`
  - `rpcs3/Emu/RSX/Program/FragmentProgramDecompiler.cpp`
  - `rpcs3/Input/pad_thread.cpp`

The dirty RSX diffs match the tracked invalid-fragment-shader tolerance intent:
unexpected/unimplemented fragment opcodes fail soft instead of aborting
emulation. The dirty `pad_thread.cpp` diff adjusts the remote pad overlay used
by `tools/rpcs3ctl.py` input automation.

No current evidence was found of an active RPCS3 static-function hook,
debugger-mode game-code hook, or diagnostic EBOOT being used by the default
Destiny boot path.

## Addendum: RSP Breakpoint Crash During Inventory Probe

A later inventory `0x0194` live probe used the same default boot ELF and local
server, but armed GDB/RSP breakpoints for the generated item-family wrappers
before exercising the inventory UI. RPCS3 closed the remote connection
immediately after continue and then exited before any useful BAP traffic was
written; the run trace
`.d1/runlogs/inventory-0194-action-probe-20260618/decrypted_bap.jsonl` stayed
empty.

The RPCS3 log shows SPU segfaults followed by:

```text
Verification failed (object: 0x0)
.../rpcs3/util/atomic.cpp:479[:3] in cond_free(...)
Build: 0.0.40-19351-c61cc7e5 Alpha | master | local_build
```

Interpretation: this is evidence that the current RSP breakpoint probe can
destabilize the custom RPCS3 process when armed early. It is not evidence of a
bad game ELF, active diagnostic EBOOT, or bad server packet: the BAP trace was
zero bytes and the client never reached the inventory exercise.

## Patch Database

RPCS3's global patch catalogue contains the public Destiny 1.24 `HTTPS Bypass`
entry for `NPUB31202`, but no separate enabled-patch state or per-game custom
config was found under the RPCS3 config directory. The default `EBOOT.BIN`
already has repo-local SignOn routing baked in, so the catalogue entry being
present is not by itself evidence of an active runtime patch.

## Addendum: No-RSP Stability Smoke

To separate the prior RSP breakpoint crash from ordinary server/client
stability, I ran a clean local replay smoke without GDB/RSP breakpoints or
live memory hooks. The server used the current branch binary with
`-bap-replay-capture titan-light8`, no peer UDP endpoint, and wrote:

- `.d1/runlogs/no-rsp-stability-smoke-20260618/decrypted_bap.jsonl`
- `.d1/runlogs/no-rsp-stability-smoke-20260618/flow/`

The deterministic flow was:

```sh
uv run tools/rpcs3ctl.py flow \
  tools/input_examples/select_titan_inventory_primary.yml \
  --output-dir .d1/runlogs/no-rsp-stability-smoke-20260618/flow
```

Result:

- The flow completed with status `ok`.
- It reached character select, opened the Titan loadout, hovered the primary
  slot, and opened the primary item detail path.
- `tools/rpcs3ctl.py status` still reported Destiny running through PINE after
  the flow completed.
- The BAP trace contained 117 decrypted records by shutdown.
- The server logged a normal BAP client disconnect and session summary after
  RPCS3 was stopped.

The local `.d1/rpcs3.log` tail still contains the earlier 14:09 RSP crash
signature (`SPU` segfaults plus `cond_free` verification failure), but those
fatal lines precede the later Destiny-running marker in that log and are not
evidence for the 14:19 no-RSP smoke. The clean smoke gives positive evidence
that the default marker-free local-bootstrap EBOOT and current replay server
can survive a normal inventory UI path when RSP breakpoints are not armed.

## Addendum: Current Clean-ELF / Hook Recheck

Rechecked the active boot target after a later frozen-at-title report during a
Tower/Xander compatibility probe.

`tools/rpcs3ctl.py discover` still resolves Destiny to the installed game-id
target:

```text
/Users/nickgregory/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.BIN
```

The running RPCS3 command used the game id path, not an explicit alternate
diagnostic ELF:

```text
.../rpcs3 --no-gui --input-config Default %RPCS3_GAMEID%:NPUB31202
```

The active `EBOOT.BIN` is a decrypted PowerPC ELF and byte-matches the named
marker-free local-bootstrap build:

```text
81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c  EBOOT.BIN
81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c  EBOOT.1.24.signon8443.signedmanifest.elf
cmp result: identical
```

The matching sidecar
`EBOOT.1.24.signon8443.signedmanifest.elf.patches.json` still lists only the
three expected non-diagnostic local-bootstrap patches:

- force netctl connected-state return value
- route SignOn HTTPS URL format to local port `8443`
- keep the SignOn request path absolute after moving `/` out of the URL format

Current RPCS3 config has the invasive hook/debug toggles disabled:

```text
Assume External Debugger: false
Hook static functions: false
PPU Debug: false
SPU Debug: false
PPU Decoder: Interpreter (static)
SPU Decoder: Interpreter (dynamic)
```

Only the expected custom RPCS3 source-tree modifications were found: the remote
pad overlay in `rpcs3/Input/pad_thread.cpp`, plus RSX invalid fragment-shader
fail-soft edits in the fragment-program assembler/decompiler files. No
evidence was found of a diagnostic EBOOT, active static-function hook, or
enabled per-game runtime patch being used by the default Destiny boot path.

The frozen compatibility run
`.d1/runlogs/xander-compat-flags-nopush-20260619/` never advanced beyond title
screen/NAT traffic. The screenshot
`.d1/runlogs/xander-compat-flags-nopush-20260619/current-after-spu-fatal.png`
shows the title screen. The server log contains only Demonware NAT probe and
keepalive packets; no useful BAP/Tower selected-account stream was produced.
The local `.d1/rpcs3.log` still shows the same SPU segfault plus `cond_free`
verification-failure signature, so this run is invalid for NPC-state evidence.

RPCS3 and the server wrapper were stopped after the check. `tools/rpcs3ctl.py
status` reported no tracked PID and no detected RPCS3 processes, and a final
`pgrep` found no remaining `d1-server`, `ps3_custom_server_capture.py`, or
`rpcs3` process.

## Addendum: 2026-06-19 Main Revert And Boot Target Recheck

After the later suspicion that the bad state may be in exploratory server code
rather than the client, preserved the current research tips and verified the
reverted main branch:

- `main` is at `684ff92 Revert "WIP v2 destination research"` and is clean.
- Preserved exploratory branch tips:
  - `exploratory/current-research-tip-20260619-full` -> `e02f258`
  - `exploratory/current-research-tip-20260619` -> `4488e22`
- Continued ongoing RE work on
  `research/quests-cutscenes-inventory-npc-20260618`.

Re-ran non-invasive RPCS3 checks:

```sh
python3 tools/rpcs3ctl.py discover
python3 tools/rpcs3ctl.py status
python3 tools/rpcs3ctl.py network
```

Results:

- RPCS3 is not running: no tracked PID, no detected RPCS3 process, and PINE
  reports `RPCS3 is not running.`
- `discover` still resolves Destiny `NPUB31202` to default boot target
  `/Users/nickgregory/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.BIN`.
- `EBOOT.BIN` is byte-identical to
  `EBOOT.1.24.signon8443.signedmanifest.elf`:
  `81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c`.
- The raw/decrypted `EBOOT.elf` is a different older/local baseline hash:
  `e14e1cedaf85a10ef08a3d4b86d86ff942f222cd27fde9a68d612947169846c6`.
- The matching `EBOOT.1.24.signon8443.signedmanifest.elf.patches.json` still
  lists only the expected three local-bootstrap patches: netctl connected
  state, SignOn HTTPS port `8443`, and SignOn path slash.
- RPCS3's patch catalogue contains a Destiny `HTTPS Bypass` definition, but no
  enabled patch state or separate per-game custom config was found. The GUI
  persistent settings strings only mention `NPUB31202` timestamps/ids.
- Network redirection is the expected local-server setup: general Destiny
  hosts to `127.0.0.1`, STUN-specific hosts to `127.0.0.2`, DNS
  `127.0.0.1`, PSN `RPCN`.

Conclusion: the default game ELF is not retail-stock, but it remains the known
marker-free local-bootstrap ELF and not a diagnostic hook build. I found no
currently running RPCS3 process, no active static-function/debug hook config,
and no enabled RPCS3 patch entry affecting the default boot target. The safer
stability suspect remains exploratory server behavior; `main` now preserves
the revert while the exploratory work is available on side branches.
