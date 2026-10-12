# Agent Guide

This repository is a Destiny 1 private-server and preservation workspace. It
mixes implementation, reverse-engineering notes, durable capture artifacts, and
local ignored emulator/console state. Future agents should keep those roles
separate.

## Start Here

Read these first when resuming protocol or server work:

- `notes/private-server.md`: current direction and high-level server status.
- `notes/bap-packet-map.md`: current BAP packet understanding.
- `notes/bap-schema-bitstream.md`: current schema/bitstream findings.
- `notes/client-patches.md`: current client patch policy and useful patching
  workflows.
- `notes/network-observations.md`: current network, DNS, SignOn, Demonware,
  BAP, and STUN observations.
- `notes/ps3-eboot-self-patching.md`: physical PS3 SELF patching procedure.
- `notes/rpcs3-remote-pad-control.md`: active design and completion targets for
  deterministic RPCS3 input replay.

Use `progress_logs/` only after reading `notes/` when you need the run history
behind a finding.

## Directory Roles

### `v2/cmd/`

Go command entry points. `v2/cmd/d1-v2-server` is the game server and
`v2/cmd/ad-astra-auth` is the account/OAuth service. The remaining `v2/cmd/`
commands are offline helpers (DB copy, fixture catalog export, P2P decode,
sensor inspection). Keep command-line flags and wiring here; put
protocol/server behavior in `v2/internal/` or the shared `internal/` packages.

### `v2/internal/` and `internal/`

`v2/internal/` holds the server implementation (BAP, STUN, HTTP, DB, API,
missions). `internal/` holds wire codecs shared with it:

- `internal/signon`: SignOn response codec.
- `internal/httpcommon`: shared HTTP routing/body helpers.
- `internal/manifest`: content manifest handling.
- `internal/bapwire`, `internal/bitstream`, `internal/wire`: BAP records,
  MSB-first bitstreams and protobuf-style wire helpers.
- `internal/demonware`: Demonware auth request and ticket layouts.
- `internal/stunwire`, `internal/worldwire`, `internal/peerprofile`: STUN,
  bdDTLS and peer bitstream layouts.

Run `gofmt` on Go edits and focused tests while iterating. Before pushing,
follow the full validation requirements under Code Quality And Pre-Push Checks.

### `tools/`

Repo-local scripts for capture, patching, Ghidra/RPCS3 inspection, replay
analysis, and emulator automation. Document new scripts or important changed
usage in `tools/README.md`.

Use `tools/rpcs3ctl.py` as the standard RPCS3 control surface. For RPCS3 tasks,
also follow the `rpcs3-control` agent skill in `.agents/skills/rpcs3-control/`.
The expected emulator setup is the custom RPCS3 build under `.d1/rpcs3-src`
with the local GDB/PINE fixes; do not silently switch to a stock emulator when
debugging protocol or RE behavior.

### RPCS3 And V2 Server Quick Loop

For any RPCS3 work, first read `.agents/skills/rpcs3-control/SKILL.md` and use
`tools/rpcs3ctl.py`. The current local emulator binary should resolve to:

```sh
python3 tools/rpcs3ctl.py discover
```

Expected RPCS3 binary:
`.d1/rpcs3-src/build-d1-gdb-llvm19-pbfix-sdlhid-off/bin/rpcs3.app/Contents/MacOS/rpcs3`.
Do not use a stock RPCS3 build for protocol, graphics, GDB, or remote-pad work.

Enable PINE IPC once, then restart RPCS3 if it was running:

```sh
python3 tools/rpcs3ctl.py enable-ipc
```

Before a run, check emulator state and avoid accidentally controlling a stale
process:

```sh
python3 tools/rpcs3ctl.py status
python3 tools/rpcs3ctl.py stop
```

RPCS3 network redirection must route Destiny hostnames to the local server and
STUN hostnames to `127.0.0.2`. Inspect it with:

```sh
python3 tools/rpcs3ctl.py network
```

The known-good local mapping is:

```sh
python3 tools/rpcs3ctl.py network \
  --dns 127.0.0.1 \
  --internet Connected \
  --psn RPCN \
  --swap-list "dev-stun.demonware.net=127.0.0.2&&destiny-stun.*.demonware.net=127.0.0.2&&stun*.signon.deadorbit.net=127.0.0.2&&stun*.signon.gravityshavings.net=127.0.0.2&&*.deadorbit.net=127.0.0.1&&*.demonware.net=127.0.0.1&&*.bungie.net=127.0.0.1&&*.d.net=127.0.0.1&&*.gravityshavings.net=127.0.0.1"
```

Restart RPCS3 after changing network settings.

Use a per-run directory under `.d1/runlogs/` for v2 traces, screenshots, and
temporary DB state. Start the v2 server in its own shell/exec session and keep
it running while RPCS3 is active. Use the local SignOn certificate and the
`tower-solo-gold` seed:

```sh
RUN_DIR=.d1/runlogs/<run-label>
mkdir -p "$RUN_DIR"
go run ./v2/cmd/d1-v2-server serve \
  -insecure-local-auth \
  -db "$RUN_DIR/server.sqlite" \
  -http 127.0.0.1:8080 \
  -https 127.0.0.1:8443 \
  -cert .d1/certs/capture-local/signon-wildcard.crt \
  -key .d1/certs/capture-local/signon-wildcard.key \
  -bap-main 127.0.0.1:10000 \
  -bap-activity 127.0.0.1:30001 \
  -stun 127.0.0.2:3478,127.0.0.2:3074 \
  -world-udp 127.0.0.1:3074 \
  -content-base-url http://127.0.0.1:8080/retail/v1 \
  -trace-dir "$RUN_DIR/traces" \
  -seed tower-solo-gold
```

For repeated runs, building a temporary binary is faster than `go run`:

```sh
mkdir -p .d1/bin
go build -o .d1/bin/d1-v2-server ./v2/cmd/d1-v2-server
.d1/bin/d1-v2-server serve <same flags as above>
```

Start Destiny through RPCS3 and verify PINE sees `NPUB31202`:

```sh
python3 tools/rpcs3ctl.py start --wait-pine 20
python3 tools/rpcs3ctl.py status
```

Useful direct controls:

```sh
python3 tools/rpcs3ctl.py screenshot "$RUN_DIR/current.png"
python3 tools/rpcs3ctl.py pad caps
python3 tools/rpcs3ctl.py pad press cross --duration 0.12
python3 tools/rpcs3ctl.py pad press start --duration 0.12
python3 tools/rpcs3ctl.py pad stick left --x 0.85 --y -0.45 --duration 1.2
python3 tools/rpcs3ctl.py pad clear --all
```

Use YAML feedback flows through `uv` so `PyYAML` and `Pillow` are available.
Always pass `--output-dir` during live work; it writes a review screenshot for
each step plus `flow-summary.json`.

```sh
uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_orbit.yml \
  --output-dir "$RUN_DIR/select-titan-orbit"

uv run tools/rpcs3ctl.py flow tools/input_examples/from_charselect_titan_orbit_nogate.yml \
  --output-dir "$RUN_DIR/from-charselect-titan-orbit"

uv run tools/rpcs3ctl.py flow tools/input_examples/orbit_launch_tower_nogate.yml \
  --output-dir "$RUN_DIR/orbit-launch-tower"
```

For the current orbit/character-preview graphics loop, the shortest path is:

1. Start the v2 server.
2. Start RPCS3.
3. Press Cross at the title screen if needed.
4. From character select, run
   `tools/input_examples/from_charselect_titan_orbit_nogate.yml`.
5. In orbit, use `python3 tools/rpcs3ctl.py pad press start --duration 0.12`
   to open the character preview.
6. Capture screenshots with `python3 tools/rpcs3ctl.py screenshot <path>`.

If a flow does not advance, do not assume RPCS3 is frozen. Check:

```sh
python3 tools/rpcs3ctl.py status
python3 tools/rpcs3ctl.py screenshot "$RUN_DIR/stuck.png"
ps -p <rpcs3-pid> -o pid,stat,pcpu,pmem,etime,command
sample <rpcs3-pid> 3 -file "$RUN_DIR/rpcs3-sample.txt"
```

PINE reporting `running` and continued rendering do not prove gameplay is
advancing: native game threads can stall while RPCS3 still presents frames.
Check that bounded controller input changes the owned player or UI state and
that expected gameplay traffic continues before ruling out a stall.

For custom RPCS3 graphics diagnostics, edit the source under `.d1/rpcs3-src`
and rebuild the custom target:

```sh
cmake --build .d1/rpcs3-src/build-d1-gdb-llvm19-pbfix-sdlhid-off --target rpcs3 --parallel 6
```

Many graphics experiments are gated by exact marker files in `/tmp`
(`/private/tmp` on macOS). Create markers with `touch /tmp/<marker>`, and
disable them by moving the exact file to a dated `.disabled-*` name when the
probe is done. Do not leave shader-rewrite markers active across baseline runs.
If a marker changes generated GLSL, add a shader-cache suffix in
`VKGSRender.cpp` before trusting A/B screenshots; otherwise RPCS3 can reuse a
stale compiled shader variant.

At the end of a run, stop the emulator and server and leave the workspace in a
clean baseline state:

```sh
python3 tools/rpcs3ctl.py stop
python3 tools/rpcs3ctl.py status
```

Use `ps` to find and terminate only the v2 server process you started. Preserve
run evidence under `.d1/runlogs/<run-label>/`; move only small, non-secret,
durable evidence into tracked `captures/` or `progress_logs/` paths.

### In-Game Validation Inner Loop

Use this workflow for mission, combat, inventory, and bubble-transition work.
See `notes/rpcs3-world-driving.md` and the relevant sections of `tools/README.md`
for current helper arguments and limitations; do not copy stale memory addresses
from old logs.

1. Give each trial its own server, disposable DB, ports, emulator profile, and
   evidence directory. Record the server revision, character, activity, starting
   progression, and enabled assists. Confirm network redirection targets that
   trial. Use headless RPCS3 (a virtual display/container when appropriate) when
   no desktop session is available. Use **LLVM recompilers for both PPU and SPU**
   for normal gameplay validation, and allow compilation to finish before input.
   Interpreter modes are for a specific diagnostic experiment, not the default.
2. Use deterministic controller scripts for title screens, character selection,
   orbit, and activity launch. Start visual driving only after the character is
   in-world. Use `tools/rpcs3_visual_drive.py` with a checked-in route description
   under `tools/input_examples/routes/`: **Luna in fast mode, low reasoning
   effort**, with one continuous conversation for the entire game session.
   Resume the same thread after an interruption in that session; start a new
   thread after restarting the game. Restrict the driver to screenshots and
   bounded RPCS3 controller actions; the supervising agent owns code, server,
   traces, and system operations. Run only one controller per emulator at a time;
   independent emulator trials may run in parallel.
3. Explore new routes visually first. Record measured player position and view,
   bubble identity, objective/marker changes, interactions, and corresponding
   sensor events at each milestone. Turn successful travel into a reusable
   `tools/rpcs3_mission_route.py` JSON route for later deterministic trials.
   Use guarded memory hops for known travel, then ordinary stick movement across
   trigger volumes and bubble boundaries. Marker or enemy coordinates alone do
   not establish safe landing points. Never bypass failed identity/physics
   guards or blindly retry a write that may already have taken effect.
4. For difficult solo combat, use the existing opt-in player assists:
   `tools/rpcs3_vitality_assist.py` for bounded health/shield scaling or refresh,
   and `tools/rpcs3_super_assist.py` for bounded super refills. Read their current
   supported builds/classes and guards first; super assistance is currently
   validated for Striker. These are diagnostic memory writes, not a proven
   invincibility flag. Revalidate ownership after respawn or loading, preserve
   write journals, and stop helpers on teardown. Do not edit enemy health,
   completion counters, or mission sensors to claim a gameplay pass. Use actual
   controller attacks/interactions and disclose assistance in demos and logs.
5. Check screenshots **and** server traces/persisted state at each objective.
   Verify enemies actually appear, real kills/interactions advance objectives,
   transitions settle, and the client remains connected. Use purposeful digital
   and stick input between combat bursts: teleporting and repeated supers alone
   do not satisfy the gameplay idle watchdog. A driver's `done` response, an
   empty room, or a successful teleport is not proof of objective completion.
6. Validate the requested end state: checkpoints/re-entry when relevant, results
   and rewards, and the return to orbit or automatic next destination. Preserve
   a compact evidence summary and reusable route; state remaining gaps explicitly.
   Stop only owned processes and restore temporary assists/configuration. Keep
   bulk trial media ignored and remove failed disposable recordings when their
   useful diagnostic evidence has been retained.

### `notes/`

Current source-of-truth findings, techniques, and active understanding. Keep
this directory concise and factual:

- Update `notes/` when a finding becomes the current model.
- Remove or revise stale claims when better evidence replaces them.
- Do not dump chronological run logs, speculative dead ends, or raw tool output
  here.
- Prefer repo-relative paths to durable artifacts, such as
  `captures/ps3/traffic/...`, not ignored `.d1/...` paths.

### `progress_logs/`

Append-only chronological records of work performed. Use these for run
narratives, experiment details, failed attempts, command shapes, and evidence
that is useful history but not the current source of truth.

Rules:

- Add a new dated log or append a clearly dated addendum to an existing relevant
  log.
- Do not rewrite, delete, or condense old progress logs unless the user
  explicitly asks for repo cleanup.
- When a progress log depends on a patched EBOOT/ELF, reference the relevant
  patch manifest by repo-relative path under `progress_logs/patch_manifests/`.
  The manifest name is the durable provenance record; local patched binaries in
  `.d1` are not.
- If a progress log points at an artifact that future agents need, move that
  artifact out of `.d1` into an appropriate tracked directory first, then use
  the tracked path.

### `progress_logs/patch_manifests/`

Tracked JSON sidecar manifests for EBOOT/ELF patches. These record offsets,
old/new bytes or hashes, source/output paths, and patch intent.

Rules:

- Store patch sidecar JSON here after generating useful patched binaries.
- Preserve context with subdirectories such as `ps3-capture/` or
  `ps3-capture-update-ca/`.
- Do not track the patched game binaries themselves.
- Reference these manifests from progress logs and notes when explaining which
  patched binary was used.

### `patches/rpcs3/`

Tracked patch files for the ignored custom RPCS3 source tree. Use these to
recreate local emulator changes that are required by repo tooling. Apply from
`.d1/rpcs3-src` unless the patch README says otherwise.

### `captures/`

Tracked durable capture artifacts. Current PS3 capture material lives under
`captures/ps3/`.

- `captures/ps3/traffic/`: timestamped hardware PS3 capture runs, including
  pcaps, DNS logs, HTTPS logs, captured HTTP objects, decrypted BAP output, and
  decrypted Demonware output.
- `captures/ps3/analysis/`: derived BAP payload extracts and row dumps.
- `captures/ps3/content/`: normalized captured content files such as the
  1.24/Taken King manifest.

Keep this small and intentional. Do not add local root CA keys, RAP/klicense
material, full game binaries, patched EBOOT/SELF outputs, RPCS3 build trees,
Ghidra projects, or bulk screenshots.

### `.d1/`

Ignored local working state. This may contain large builds, local logs,
temporary captures, Ghidra projects, console dumps, keys, certs, generated
patched binaries, screenshots, and emulator state.

Do not assume `.d1` artifacts are durable or available to future agents. If an
artifact is small, non-secret, legally appropriate, and needed as shared
evidence, move it to a tracked location and update references. Never commit
console-private material, CA private keys, RAP/klicense data, full game dumps,
or patched game binaries.

### `.agents/`

Agent-local skills. The important current skill is `rpcs3-control`, which
documents how to operate RPCS3 through `tools/rpcs3ctl.py`.

### `Ps3GhidraScripts/`

Vendored/helper Ghidra scripts for PS3 binary loading and analysis. Treat this
as tooling support. Do not mix Ghidra project databases into this directory.

### Root Generated Artifacts

Files such as `d1-server`, `destiny.gpr`, `destiny.rep/`, `destiny.lock`,
`.DS_Store`, and `oo2core_3_win64.dll` are local/generated or third-party
artifacts in this workspace. Do not use them as documentation anchors, and do
not expand their use without checking whether they should stay ignored/local.

## Capture And Replay Conventions

- Ground protocol claims in hardware captures under `captures/ps3/traffic/`.
- Prefer minimizing and understanding replayed packets before adding new client
  force patches.
- If you create a new capture run that should be durable, place it under
  `captures/ps3/traffic/<timestamp>/` and update any code defaults or docs that
  should reference it.

## Patch Provenance

When using a patched EBOOT/ELF:

- Name the local binary in the progress log if useful.
- Also reference the patch manifest in
  `progress_logs/patch_manifests/<context>/<name>.patches.json`.
- If the patcher emitted a sidecar JSON only under `.d1`, move that sidecar into
  `progress_logs/patch_manifests/` before finishing.
- Keep patch manifests as records. Do not edit old manifests to describe a new
  patch; add a new manifest.

## Code Quality And Pre-Push Checks

- Write human-reviewable code: normal formatting, descriptive names, small
  cohesive functions, and explicit control flow. Avoid minified Go/JavaScript,
  dense one-liners, and opaque inline tables when named definitions would make
  behavior easier to inspect. Name understood protocol values and enums; explain
  remaining unknown values with evidence rather than inventing meanings.
- Keep protocol decoding, persistent state, mission policy, and test assistance
  separate. Prefer state-derived behavior over replay constants. Document the
  source and limits of reconstructed defaults, reward policies, and wire layouts.
- Tests should check behavior against independent fixtures or meaningful
  invariants. Keep test code as readable as production code; do not silence a
  linter just to avoid clarifying an expression.
- Before **every push**, run the applicable checks from the current
  `.github/workflows/ci.yml` against the exact tree being pushed. Checks need not
  run between every local commit. At minimum, check formatting of all tracked Go
  files, run the workflow's pinned staticcheck version across `./...`, run
  `go test ./...`, and run `git diff --check`. Include the workflow's PostgreSQL
  test configuration and inventory UI/model/browser checks when their code or
  dependencies are affected. Re-read the workflow rather than relying on a
  remembered staticcheck version or test command.
- Fix failures before pushing. If local resources are insufficient, validate an
  exact copy on a suitable remote build host. If a required check cannot run,
  report the blocker instead of claiming validation or silently skipping it.
  Documentation-only changes need formatting/link/diff review, not an emulator
  run or unchanged-code test suite.
- After pushing, check the GitHub Actions result with `gh`. Fix any new failure;
  do not equate a successful push with passing CI. Report checks still pending
  accurately.

## Git Hygiene

- Keep `notes/` as current truth and `progress_logs/` as history.
- Use repo-relative paths in docs.
- Do not commit large generated state, secrets, console-private data, or game
  binaries.
- Before committing, run `git status --short` and verify that only intended
  files are staged.
- Preserve user or prior-agent work you did not make. Do not revert unrelated
  changes.

## Coordination

Subagents may work in parallel with explicit ownership of files, tasks, and
trial hosts. Coordinate changes to shared code and access to shared RE tools;
each emulator must have one controller owner. Independent trials must use
separate server state, emulator profiles, and RPCN identities. The coordinating
agent tracks ownership, reviews results, and integrates shared changes.

Give each subagent the current notes/capture paths and require the same standard
tooling: `tools/rpcs3ctl.py` for RPCS3, the custom RPCS3 build with local
GDB/PINE fixes, tracked captures under `captures/ps3/`, and patch manifests
under `progress_logs/patch_manifests/`.
