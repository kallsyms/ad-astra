# 2026-09-15: Fix Linux STUN compilation in GitHub CI

Run https://github.com/kallsyms/ad-astra/actions/runs/34931851384 failed
staticcheck and both test matrix jobs at `0ad5fa3`. All three failures share
one compiler error: `syscall.SO_REUSEPORT` is undefined on Linux. Formatting
passed; image publication was skipped because it depends on these checks.

Reproduced with a Linux/amd64 test cross-compile from the Mac. Changed the two
STUN socket-option calls to the existing `golang.org/x/sys/unix` dependency,
which supplies the platform-specific option constants on both Linux and Darwin.
Retained `syscall.RawConn` for net.ListenConfig's callback signature and kept
existing error propagation.

Added a real UDP listener regression test: read back SO_REUSEADDR and
SO_REUSEPORT, then bind a second listener to the same loopback port. Darwin
returns the option bit rather than Linux's one, so enabled means nonzero.

Local verification before commit:

- macOS `go test ./...` and pinned staticcheck v0.8.1 passed; gofmt clean.
- Linux/amd64 Go1.26.3 on a3950x: `go test ./...` passed with SQLite and with
  PostgreSQL17 using D1_TEST_POSTGRES. Pinned staticcheck v0.8.1 passed.
- Docker builds for d1-server and auth passed, followed by both existing
  check_container_image.py smoke tests (non-root/read-only startup, disposable
  SQLite storage, HTTP and metrics).
- git diff --check passed.

Remote tests used a separate /tmp/d1-ci-fix-20260915 source directory and a
new disposable PostgreSQL container on loopback port55439. The first remote
copy omitted capture fixtures; those test failures were setup failures, resolved
by copying the tracked fixture inputs and rerunning both matrices. No test
was disabled. Existing emulator containers and service processes were untouched.

## Hosted verification

Committed/pushed as `f3f6eb8`. GitHub Actions run
https://github.com/kallsyms/ad-astra/actions/runs/35017529701 completed successfully:
gofmt, staticcheck, SQLite tests, PostgreSQL tests, and both GHCR image
publications (auth and d1-server) all passed.
