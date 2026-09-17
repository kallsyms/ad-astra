# Destiny RPCS3 configuration

[`config_NPUB31202.yml`](config_NPUB31202.yml) provides portable gameplay settings
based on the local Mac's RPCS3 configuration as of September 15, 2026, with LLVM
CPU recompilation enabled. It includes CPU, graphics, audio, networking
and debugger settings. Console identity, system/HDD identifiers and the fixed
Apple M2 GPU selection are omitted so each host keeps its own values. RPCN
credentials, controller profiles and PINE settings live in separate local files
and are not included.

## Install

With RPCS3 stopped, copy the file into `custom_configs/` under its configuration
directory. For the standard macOS location, from the repository root:

```sh
mkdir -p "$HOME/Library/Application Support/rpcs3/custom_configs"
cp configs/rpcs3/config_NPUB31202.yml \
  "$HOME/Library/Application Support/rpcs3/custom_configs/config_NPUB31202.yml"
```

Back up an existing per-game config before replacing it. On other hosts use
the configuration directory reported by `python3 tools/rpcs3ctl.py discover`.
Use Destiny's custom configuration when booting. Select the local GPU in RPCS3
if its global configuration does not already select the correct adapter.

## Settings and local adjustments

- Graphics use Vulkan at 1280×720/100%, asynchronous shader compilation,
  **Read Color Buffers** and **Write Color Buffers**. Strict rendering and
  strict texture flushing are disabled. These settings accompany the custom
  emulator fixes in [patches/rpcs3](../../patches/rpcs3/README.md); they do not
  replace those fixes.
- Both **PPU Decoder** and **SPU Decoder** use **Recompiler (LLVM)** for gameplay
  performance, with LLVM precompilation enabled. Interpreter modes can still be
  selected in a local copy for debugging.
- Networking targets the public **sandbox** at `149.28.208.10`, with RPCN
  enabled and DNS `1.1.1.1`. Destiny and initial STUN requests both use that
  primary address. The server sends alternate-source STUN responses from
  `140.82.49.139` (`stun-alt.ad-astra.ghost.enterprises`); do not replace the
  primary STUN redirects with that address. STUN-specific patterns precede the
  broader Demonware/SignOn patterns.
- Use the already-patched Destiny client that trusts the server's SignOn
  certificate and connects on port 8443, plus an RPCS3 build compatible with
  public RPCN. See the [verified sandbox setup](../../progress_logs/2026-09-15-public-sandbox-login.md)
  and [RPCS3 patches](../../patches/rpcs3/README.md). This YAML alone does not
  patch the game or configure your RPCN credentials.
- The shared account website is `https://ad-astra.ghost.enterprises`; the
  sandbox API is `https://sandbox.ad-astra.ghost.enterprises`. For local server
  development, change the per-game DNS and game redirects to `127.0.0.1`, and
  STUN redirects to `127.0.0.2` (or addresses reachable from your container).
- `tools/rpcs3ctl.py network` edits the **global** `config.yml`. Once this
  per-game file is installed, edit its `Net` section too, or remove that section
  to inherit the global network settings. Restart RPCS3 after changes.
- GDB uses `127.0.0.1:2345`; change or disable it for additional instances.
  Enable PINE separately with `python3 tools/rpcs3ctl.py enable-ipc`.
- Headless macOS operation additionally needs the custom build and setup in
  [the headless Vulkan notes](../../notes/rpcs3-headless-vulkan.md).

Do not copy console identifiers or RPCN credentials into this template when
refreshing it. Preserve YAML scalars literally: for example, the aspect ratio
`16:9` is an RPCS3 enum, not YAML 1.1's sexagesimal integer interpretation.
