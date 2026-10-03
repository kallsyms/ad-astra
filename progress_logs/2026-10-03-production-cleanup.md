# Database concurrency and obsolete diagnostic cleanup — 2026-10-03

Base commit: `b1ff85d` (`Restore generated server parity and consolidate protocol state`).
The requested scope was the remaining database serialization and stale diagnostic
items from `2026-09-26-server-review-remaining-issues.md`.

## Completed work

- [x] Replace game/auth domain-wide PostgreSQL write locks with serializable
  transactions and bounded whole-operation retry. All 29 transactional game
  mutation entry points and the account service's atomic callback participate.
  SQLite retains immediate single-writer transactions. Schema migration keeps
  its separate advisory lock and read-committed transaction so concurrent
  startup sees the preceding migration after acquiring the lock.
- [x] Retry only serialization failures (`40001`) and deadlocks (`40P01`), at
  most 16 attempts, with cancellable jittered backoff. Domain/constraint failures
  and uncertain commit outcomes are not retried. Preserve an observed SQL abort
  when a domain handler/OAuth library replaces its error. Reset OAuth response
  buffers and captured token outputs per attempt; publish only after commit.
- [x] Make simultaneous first RPCN account creation and optional demo seeding
  compatible with the retry policy. Existing identity ownership is reread; a
  concurrent insert does not silently remap an identity or duplicate a seed.
- [x] Remove retired identity/roster/authority flags, launch carrier overrides,
  external activity file gates, mixed cleartext/TLS listening, server peer-dial
  and remote-host modes, and incomplete shared-strike admission/publication.
  Strike searches now remain separate solo searches. Shared Tower is retained.
  Keep the ordinary solo strike publication/checkpoint lock.
- [x] Remove Warmind/Restoration initialization selectors and diagnostic subsets.
  The existing accepted policies (`objects` / `members`) remain the ordinary
  typed generation paths. Capture-replacement helpers used only by offline
  tests no longer compile into the server.
- [x] Remove fake SignOn account-detail modes, synthetic activity templates,
  arbitrary packet injection cases, nonpersistent quest-objective probes,
  unsupported cutscene endpoint, and unsolicited generated completion injection.
  Remove unused inventory-bisection names and obsolete tests. Persisted account
  administration, local authentication/demo fixtures, tracing and actual
  request completions remain supported.
- [x] Update the physical PS3 capture launcher to use the ordinary TLS listener.
  Remove the transient quest-probe CLI/spec; the supported quest-progress tool
  uses durable state. Update current server, account, mission and tooling notes;
  preserve historical progress logs and capture evidence.

## Validation

Performed on the working tree using a separate source copy on a3950x, isolated
PostgreSQL 17 container/database, and disposable test data. No live game server,
console or emulator session was changed.

- Full `go test ./...` on SQLite and PostgreSQL 17.
- Pinned `staticcheck@v0.8.1 ./...`.
- PostgreSQL race checks for persistence retries, independent-account writes,
  competing preference updates, first-login identity creation, concurrent demo
  seeding, concurrent create/import at the character limit, and OAuth code
  redemption. The independent-account test pauses both transactions before
  either commits, proving that a global write mutex no longer blocks them.
- One-off comparison against the pre-cleanup initialization functions:
  Warmind `objects` and Restoration `members` generate identical serialized
  scene bytes. Passed; the temporary comparison test was removed.
- Existing native-fixture, generated mission/ownership, checkpoint, transport,
  shared-Tower, API and account-service regressions remain in the full Go suite.
- Offline Python suite: 289 tests, six expected skips for proprietary ELF inputs.
- Inventory Node model tests and Chromium browser integration.
- Both amd64 Docker targets built and passed non-root startup, SQLite, HTTP,
  embedded-content/authentication and metrics smoke checks.
- Go formatting and `git diff --check`.

No emulator trial was used to claim additional gameplay support. Mission policy,
unknown protocol fields and complete reliable server-originated world replication
remain separate work. Removing an incomplete shared-strike experiment does not
promote it to supported multiplayer behavior. Deployment from the former
locking implementation should drain old writers before starting the new policy.
