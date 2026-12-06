# Agent guide for the private PS4 branch

This branch serves Destiny 1 CUSA00219, application 01.33, build `56578.17.04.12.1251.evil`. Use a fresh game database dedicated to this build. Keep changes and images private and respect the checkout’s pre-push guard.

## Start here

- [PS4 port status](notes/ps4-port.md) records verified gameplay, known gaps and supporting evidence.
- [Orbis lab instructions](tools/ps4/README.md) cover shadPS4, shadNet, catalog verification and package tools.
- [Shared tools and tests](tools/README.md) and [local service builds](deploy/README.md) describe current entry points.

## Repository layout

`v2/cmd/d1-v2-server` is the game server. `v2/cmd/ad-astra-auth` is the companion account/OAuth service. Commands own flags and wiring. Keep server behavior under `v2/internal/` and shared wire, SignOn and manifest codecs under `internal/`. Use the installed PS4 catalog to resolve public identities to build-local indices.

Use `notes/ps4-port.md` for current findings and `progress_logs/ps4-port/` for trial evidence. Older PS3 records under `captures/ps3/`, `notes/` and `progress_logs/` provide historical provenance. Qualify shared layouts, constants and fixtures against the PS4 build. Keep captures with authentication data, game binaries, credentials, keys, private snapshots and bulk media in ignored local storage. Cite durable evidence by repo-relative path.

## Implementation and validation

Keep protocol decoding, persistent state, mission policy and test assistance separate. Ground tests in independent fixtures or behavior through normal entry points. Run gofmt and focused tests for Go edits. Follow applicable [CI checks](.github/workflows/ci.yml), including formatting, vet, pinned staticcheck, Go tests, lock-order tests, PostgreSQL or browser checks when relevant, and `git diff --check`. Review all changed paths before committing.

Use the private shadPS4 setup for gameplay trials. Isolate identities, state, ports and evidence for each trial. Give each emulator one controller owner. Verify requested outcomes through both client and server, record any assists, and tear down owned processes and temporary configuration. Parallel workers should agree upon file and trial ownership.
