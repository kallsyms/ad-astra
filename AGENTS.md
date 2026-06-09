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

### `cmd/`

Go command entry points. `cmd/d1-server/main.go` is the local server binary.
Keep command-line flags and wiring here; put protocol/server behavior in
`internal/`.

### `internal/`

Go implementation packages:

- `internal/signon`: SignOn HTTP flow.
- `internal/http`: local HTTP/content support.
- `internal/manifest`: content manifest handling.
- `internal/bap`: BAP crypto, server, and replay logic.
- `internal/demonware`: Demonware byte buffers, records, crypto, and sessions.
- `internal/lobby`: local lobby behavior.
- `internal/stun`: STUN handling.
- `internal/wire`: shared wire helpers.

Run `gofmt` on Go edits and prefer focused `go test ./...` verification before
handing work back.

### `tools/`

Repo-local scripts for capture, patching, Ghidra/RPCS3 inspection, replay
analysis, and emulator automation. Document new scripts or important changed
usage in `tools/README.md`.

Use `tools/rpcs3ctl.py` as the standard RPCS3 control surface. For RPCS3 tasks,
also follow the `rpcs3-control` agent skill in `.agents/skills/rpcs3-control/`.
The expected emulator setup is the custom RPCS3 build under `.d1/rpcs3-src`
with the local GDB/PINE fixes; do not silently switch to a stock emulator when
debugging protocol or RE behavior.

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
  The current replay baseline is `20260529-003132`, available as
  `-bap-replay-capture titan-light8`. That alias intentionally combines the
  known-good May 27 clear BAP login with May 29 encrypted character/inventory
  traffic. The older `20260527-002932` run remains useful as the first
  character-select breakthrough and Cosmodrome replay comparison point.
- Do not use `captures/ps3/traffic/20260604-192525` as a solo Tower baseline.
  Later pcap review showed sustained UDP to two `:3074` peers before/during the
  selected-account activity stream, so this run is a peerful Tower comparator
  despite earlier notes calling it `tower-solo-gold-20260604`. For solo Tower
  work, use `tower-solo-gold`, which currently points at the confirmed no-peer
  June 8 capture `captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl`.
  The aliases `tower-solo-20260608-231100` and `tower-solo-20260608-231354`
  are additional confirmed no-peer comparison captures. `20260608-231100`
  remains useful, but its post-`0x15` large `0x25` response burst partitions the
  `0x12` state response differently from the current hardware branch, so it is
  not the default active replay base. Keep
  `tower-solo-20260601` as an older derived comparison corpus, not the default.
- The current character-select breakthrough came from replaying real BAP
  traffic, not from the old synthetic Stage20 route. Treat old Stage20 logs as
  historical unless specifically comparing behavior.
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

If delegating to subagents, run only one subagent at a time in this repo. Give
the subagent the current notes/capture paths and require the same standard
tooling: `tools/rpcs3ctl.py` for RPCS3, the custom RPCS3 build with local
GDB/PINE fixes, tracked captures under `captures/ps3/`, and patch manifests
under `progress_logs/patch_manifests/`.
