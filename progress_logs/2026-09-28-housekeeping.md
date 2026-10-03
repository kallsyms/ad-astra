# 2026-09-28 — Final housekeeping before combined acceptance

Bounded follow-up to the remaining-review checklist. No commit/push, gameplay,
console control, native RE, PostgreSQL, or container changes in this stage.
Existing dirty work was preserved; the root agent owns the master checklist.

## Changes

- Changelog now opens normal repositories, direct Git directories, linked
  worktrees/common refs and bare commit-only exports without executing Git.
  The local read-only adapter is necessary because go-git v5.19.2 rejects
  `worktreeConfig` and leaves typed repository/object format fields unset when
  decoding config. It checks raw common settings before enabled per-worktree
  overrides, acknowledges worktree configuration and format-1 SHA-1 only, and
  rejects future/malformed versions, SHA-256 and unknown storage extensions.
  Existing noops remain supported. The existing gcfg parser's valueless marker
  preserves Git's distinction between a bare true boolean and explicit empty
  false. gcfg and go-billy became direct dependencies at their existing versions.
  Config files are never rewritten. Local checkout inspection found format 0
  with `extensions.worktreeconfig=true`; that combination is covered by tests.
- Preserved active Venus reservation, remote-host transport, strike-peer,
  authored launch override, external prep gate and first-entry local sensor
  diagnostics. Help now states reliable peer application replication is
  unsupported, and calls the prep rows generated. Retired key/authority/roster
  options still reject nonneutral values. Removed impossible Oasis resource
  overrides, dreadnaught metric overrides, unused BAP key wiring, unreachable
  Venus-carrier selection, and obsolete authority constants/predicates.
- Resource subscribe/unsubscribe consumers now share the established nine-byte
  `{parent kind:u8, parent key:u64 BE}` codec. Bootstrap compares the typed
  request with the current account; the captured demo-key fallback is gone.
  Acknowledgment ordering and status-only malformed/unmatched behavior remain.
  The existing integration flow now exercises malformed and foreign subscriptions
  before the valid owned subscription, which must still publish its snapshot.
- Removed unreachable registry helpers, unused SignOn hex/default helper,
  obsolete sorted-slot helper, orphaned crypto candidate enumeration/scoring
  and its exclusively used helpers, unused test fixture loaders/rewriters, and
  five trivial production wrappers whose tests now call shared implementations.
  Strict cryptographic algorithms and authenticated offline P2P decoding remain.
- Removed the v1-only `bootflow_probe.py`; retained operable offline package,
  Stage20, saved-RSP, Ghidra, shader, UDP and acquisition helpers. Current reference
  inventory found 14 top-level scripts without nonhistorical callers: one removed,
  two test modules moved into discovery, eleven retained with documented roles.
  This supersedes the old review's unverified historical count of sixteen.
- CI now runs portable `unittest discover -s tools/tests` with pinned NumPy
  2.5.3/Pillow 12.3.0, independently of existing inventory jobs. Image publication
  depends on the new job. Requirements target Python >=3.12. Two previously
  undiscovered manifest/timing test modules moved into that directory.
- Updated current tools examples and private-server development instructions.
  Removed dead replay launcher commands, preserved current physical capture and
  v2 wrapper docs, and marked remaining v1 investigation context historical.
  Default content is embedded `internal/manifest/content/ps3-51273.json`; no
  implicit cwd/macOS content-file search remains. DB/trace/history CLI paths are
  intentionally relative unless configured otherwise.

## Reachability and checks

Both deadcode passes used `golang.org/x/tools/cmd/deadcode@v0.43.0 ./...`, once
with `-test`, rooted in **all seven** remaining main packages: server, auth,
DB copy, fixture catalog, P2P decode, sensor inspect, and `tools/fnv-recover`.
Production-root reports changed 133 →100; test-inclusive reports 56 →28. These
are reachability counts, not outstanding defect counts: retained reports include
independent packet parsers/marshalers, schema/actor variants, fixture-driven
state generators, and intentionally available diagnostic/catalog APIs. None is
used to claim gameplay or capture parity. The new 100 happens to equal the old
review's number but comes from a new run and a different function set.

Owned remote checkout:
`a3950x:/home/nickgregory/d1-generated-acceptance-20260926/check-housekeeping`.
It was copied from `check-signon-cleanup` (1167 files,
`9d4dec9d8e3ac0030e9355765c8173ebdcf669017e6621096d18240c7a5683c1`).
Source was streamed directly over SSH; no local archives/builds/DBs. Overlays
remove only previously manifested source files absent from the next manifest.

Commands, run from that checkout:

```sh
go test ./v2/internal/changelog ./v2/internal/app ./v2/internal/bap \
  ./v2/internal/investment ./internal/signon ./internal/stunwire
go test -tags offlineaudit ./v2/internal/bap -run '^$'
go run honnef.co/go/tools/cmd/staticcheck@v0.8.1 ./...
go run golang.org/x/tools/cmd/deadcode@v0.43.0 ./...
go run golang.org/x/tools/cmd/deadcode@v0.43.0 -test ./...
../housekeeping-python/bin/python -m unittest discover -s tools/tests
```

Results: affected Go suites pass; offlineaudit compilation passes; pinned
staticcheck passes; all present manifested Go files pass gofmt; local
`git diff --check` passes. Python: **283 tests, six expected skips** requiring
an owned local schema ELF, with only the two declared dependencies installed.
CI YAML parses and image needs includes `python-tools`. No browser/native/full
SQLite/PostgreSQL rerun here; combined acceptance owns those checks once.

The fresh remote venv lacked ensurepip; it was populated using the existing
owned pip's `--python` option, without changing host packages. Iteration caught
and removed a stale binary import and one fixture-path constant after deletion.
A documentation replacement initially matched too broad a section; the exact
pre-lane file was restored and bounded edits reapplied, preserving unrelated
current content. These were corrected before delivery.

The affected Go/Python suites and offlineaudit compile used 1186-file manifest
`source-housekeeping-final-manifest.json`, SHA-256
`6865d61c026a36d37b0b3390df442e22c57856e9949b071638e9511306cd7c60`.
The only later source delta removes that unused test fixture constant. Final
staticcheck/format/hash validation covers **1186 files**, manifest
`source-housekeeping-complete-manifest.json`, SHA-256
`243fa032132480bf5692337d14faa3de5d94d03494de9e4ca0b41ed7db16a7d6`.
Scopes include `internal/`, `v2/`, `tools/`, Go modules, `.github/workflows/`,
`Dockerfile`, `.dockerignore`, and `deploy/`; no Docker/deploy file was changed.
Notes and this append-only stage log are documentation outside that build-source
manifest. No test rerun was needed for the final documentation.

Remote evidence is in the checkout's parent: `housekeeping-focused-final.log`,
`housekeeping-offlineaudit-compile.log`, `housekeeping-staticcheck.log`,
`housekeeping-python-final.log`, `housekeeping-python-install.log`,
`housekeeping-main-roots.txt`, and `housekeeping-deadcode{,-tests}-{before,after}.txt`.
All owned check processes completed; gameplay remained stopped. Remaining
combined CI/browser/native transport acceptance is deliberately assigned to the
next lane, not claimed by this housekeeping stage.
