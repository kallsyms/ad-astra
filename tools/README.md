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

Run an input script:

```sh
python3 tools/rpcs3ctl.py script tools/input_examples/menu_probe.d1script
```

Input injection and window screenshots use macOS accessibility/screen-recording permissions. Grant those to the terminal app running the script if macOS blocks events or capture.

## Input Script Format

The format is intentionally small:

```text
# comments are ignored
wait 1.0
tap cross
hold ls_up 0.5
combo l1 r1 0.2
screenshot
```

Supported input names match RPCS3's default keyboard pad mapping: `cross`, `circle`, `square`, `triangle`, `start`, `select`, `ps`, `dpad_up`, `dpad_down`, `dpad_left`, `dpad_right`, `ls_up`, `ls_down`, `ls_left`, `ls_right`, `rs_up`, `rs_down`, `rs_left`, `rs_right`, `l1`, `l2`, `l3`, `r1`, `r2`, `r3`.

## Longer-Term Direction

For menu/login automation this script should be enough. For reliable analog stick motion, a custom RPCS3 input handler or an OS virtual-controller backend will be cleaner than keypress automation.
