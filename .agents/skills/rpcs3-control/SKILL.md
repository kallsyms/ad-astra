---
name: rpcs3-control
description: Control, inspect, and configure RPCS3 for this Destiny 1 private-server repo using tools/rpcs3ctl.py. Use when Codex needs to start or stop RPCS3, boot Destiny, check emulator/game status through PINE IPC, capture screenshots, send simple keyboard-mapped controller inputs, run .d1script input scripts, configure RPCS3 network DNS/IP-host redirection, or diagnose the local RPCS3 automation setup.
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
- macOS keyboard event injection against RPCS3's default keyboard pad mapping.
- Line-oriented input scripts.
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

Start Destiny through RPCS3 and wait briefly for PINE metadata:

```sh
python3 tools/rpcs3ctl.py start --wait-pine 10
```

Useful variants:

```sh
python3 tools/rpcs3ctl.py start --game-id NPUB31202
python3 tools/rpcs3ctl.py start --boot-path "$HOME/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.BIN"
python3 tools/rpcs3ctl.py start --input-config Default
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

## Screenshots

Capture the RPCS3 window:

```sh
python3 tools/rpcs3ctl.py screenshot
```

The helper saves screenshots under `.d1/screenshots/` by default. macOS may require Screen Recording permission for the terminal app.

## Inputs

Use input injection only after RPCS3 is running and the user expects interaction. The helper maps RPCS3's default keyboard pad bindings:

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

## Troubleshooting

If PINE fails, run `status` and verify that `enable-ipc` has been run and RPCS3 was restarted.

If `start` fails, run `discover` and use the printed EBOOT path with `--boot-path`.

If inputs do not work, confirm RPCS3 is frontmost, macOS Accessibility permission is granted, and RPCS3 is using the default keyboard pad mapping or the matching `--input-config`.

If screenshots are blank or denied, grant macOS Screen Recording permission and retry `screenshot --full-screen` to distinguish window bounds problems from OS permission problems.
