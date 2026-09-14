# 2026-09-14 — module rename, CI, and service images

The preceding character-selection preview work is preserved in commit
`3344eb1`, with its verified armed-preview result and unarmed limitation in
`notes/character-roster.md` and `progress_logs/2026-09-14-character-preview.md`.
No remaining preview experiments needed reverting at the start of this task;
the working tree was clean.

Renamed the module and current source imports to `github.com/kallsyms/ad-astra`.
Changed the local origin to `git@github.com:kallsyms/ad-astra.git`. Historical
capture/progress-log references were deliberately retained as history.
The generated-binary ignore rule is now anchored at `/d1-server`; its previous
unanchored spelling also matched the `cmd/d1-server/` source directory.

Added PR/main formatting, staticcheck and SQLite/PostgreSQL test jobs, plus
main-only GHCR publication of the active game/API and independent auth service.
Images have immutable full-SHA tags. Every action is pinned, publication waits
for checks and container smoke tests, and neither branch runs nor main image
jobs are canceled by newer commits. Docker layers, modules and compiler cache
mounts are preserved separately. `deploy/README.md` documents image names,
configuration, capture mounts and exact local commands.

All 260 tracked Go files were already accepted by gofmt. Staticcheck v0.8.1
initially reported 120 diagnostics: unused research helpers, HTTP/error style,
sequential bit-reader expressions, dead assignments and deprecated legacy
curve operations. Removed unused private helpers (retained in Git history),
made the bit-reader tests consume named fields explicitly, and fixed style and
dead assignments. Retained narrowly explained line-level exceptions for
secp224k1 RPCN key handling and P-224 Demonware ECDH; modern standard-library
replacement APIs do not support those required curves. No global suppression.
An initially overbroad replacement of the replay end-index assignment was caught
by the existing replay tests; the final edit discards only the one return value
that was actually unused. Other replay call sites retain their original state
updates.

Validation:

- `go test ./...` passed on this Mac using `GOTOOLCHAIN=go1.26.3`, matching CI.
- The full suite passed again with `D1_TEST_POSTGRES` pointing to disposable
  PostgreSQL 17 in Docker on A3950X, reached through a loopback SSH tunnel.
- The exact CI staticcheck command passed using Go 1.26.3; gofmt and
  `git diff --check` also passed.
- Actionlint v1.7.12 accepted the workflow, including its matrix and expressions.
- Both final Linux amd64 Docker targets built on A3950X (the Mac Docker daemon
  was not running). Game image: 32,251,569 bytes; auth: 21,114,545 bytes.
- Both images passed `tools/check_container_image.py`: UID 65532, read-only
  root filesystem, temporary SQLite, real HTTP/API/discovery and metrics.
  Game API mutation without configured identity authentication was rejected.
- Rebuilding the game image reused all Docker layers; export took 0.1 seconds.
  GHCR authentication/publication and GHA cache transfer await a GitHub run;
  no image was pushed during local testing.

Temporary service containers and database state were cleaned up. Local detailed
logs are ignored under `.d1/runlogs/ci-20260914/`; remote build logs are under
`/home/nickgregory/ad-astra-ci-20260914/`. No emulator was started for this task.
