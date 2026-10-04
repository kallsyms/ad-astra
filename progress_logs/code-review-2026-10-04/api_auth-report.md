# API, accounts, HTTP, application wiring and shared persistence review — 2026-10-04

Scope: all 82 files in `api_auth-coverage.json`, 16,368 manifest lines. All source and test files were read completely. OpenAPI JSON was parsed and the complete normalized document inspected, rather than reviewing its whitespace-expanded form. Relevant current notes and the October 3 review were read before evaluating findings. A few additional DB/BAP call sites were followed to establish behavior; this is not a claim of complete coverage of those packages. Exact per-file coverage and hashes are in `api_auth-coverage.json`.

No production changes, commits, emulator actions, or permanent tests were made. Temporary focused probes were preserved as `api-debugapi-probes.go.txt` and `api-accountservice-probes.go.txt` beside this report, then removed from source packages. Output is `api-probe-results.txt`. To reproduce, copy each file into the corresponding package as `review_1004_probe_test.go`, run `go test ./v2/internal/debugapi ./v2/internal/accountservice -run TestReview1004 -v`, and remove the copied tests. The unlock concurrency probe is schedule-dependent; its recorded run reproduced the loss decisively. Parent reviewer owns full-suite/staticcheck/race validation. No live PostgreSQL, deployed browser, or emulator validation is claimed here.

## Confirmed findings

### API-01 — P2: Account service exits before graceful shutdown finishes

**Location:** `v2/cmd/ad-astra-auth/main.go:94–110,120–122` (particularly the return at 122).

**Trigger and impact:** SIGTERM/SIGINT or metrics-listener failure while an HTTP request is active. The cancellation goroutine calls `srv.Shutdown`, which immediately closes the listener and then waits for active requests. `ListenAndServe` returns `http.ErrServerClosed` as soon as the listener is closed; the main path returns immediately, runs the deferred store close, and exits the process without joining the shutdown goroutine. The advertised ten-second drain does not keep the process alive. In-flight login, OAuth token exchange, import, or inventory proxy requests can be interrupted during normal rolling restarts, including after a DB commit but before delivery of the response.

**Evidence:** Direct control-flow inspection of the command. The only owner of the shutdown call is a goroutine; there is no done channel or wait before `run` returns. This is separate from game app shutdown, which does invoke Shutdown synchronously.

**Correction:** Run serving and shutdown under a coordinated lifecycle. Wait for Shutdown to complete before closing the DB or returning from main, report its error, and close outstanding connections if the grace deadline expires. Preserve the existing timeout policy.

**Confidence:** High. **Status:** New relative to October 3 review.

### API-02 — P2: Public game HTTP requests can hold body reads indefinitely

**Location:** `v2/internal/app/server.go:208,226`; `v2/internal/http/server.go:49–60`.

**Trigger and impact:** An unauthenticated client sends complete request headers with a nonempty `Content-Length` (or chunked body) and never completes the body. Both HTTP servers configure only `ReadHeaderTimeout`; after headers there is no body read deadline. The game handler eagerly executes `httpcommon.ReadBody` before routing/authentication. Its size limit does not bound time. Repeated slow requests retain sockets/goroutines and can exhaust connection capacity. There is no need to pass SignOn/RPCN validation or use a valid route. IdleTimeout and WriteTimeout are also absent. This affects the directly exposed game listeners; an external reverse proxy might mitigate it, but is not a substitute for the server's own unbounded behavior.

**Evidence:** Both server constructors and the request entry path inspected. `ReadHeaderTimeout` ceases to protect a request after its headers finish. Contrast the account command, which configures body/write/idle timeouts explicitly. Related cleanup: game shutdown ignores the error from `Shutdown` at `app/server.go:320`; if its grace window expires, active handlers are not force-closed by that call.

**Correction:** Set finite read/body, write, and idle budgets compatible with the PS3 protocol, or enforce per-operation deadlines. On Shutdown timeout, explicitly close connections and ensure request contexts are canceled before releasing shared state. Do not change legacy TLS compatibility merely to address this issue.

**Confidence:** High; source-proven, no traffic load test performed. **Status:** New.

### API-03 — P2: Stateless auth requests create persistent browser sessions

**Location:** `v2/internal/accountservice/server.go:218–250`, particularly unconditional CSRF session mutation at 229–230; `v2/internal/accountservice/store.go:143–145`; `v2/internal/identity/client.go:75,87`.

**Trigger and impact:** Any request without an existing session cookie, including public docs/discovery, rejected internal authentication, and machine-to-machine introspection. All routes run through `Sessions.LoadAndSave`, and the middleware always inserts a CSRF value into a new session before selecting/authenticating the route. Every such request writes a fresh encrypted `aa_sessions` record and sends a cookie. The default identity client has no cookie jar, so ordinary game authentication/introspection traffic also creates a new browser session on each request. This adds unnecessary auth-DB write load and retains up to roughly two hours of stateless request history before idle expiry/cleanup; ten requests/second means about 72,000 extra live rows. SQLite serializes this load with authentication work on its single connection. This is bounded by cleanup, not an infinite-memory claim.

**Evidence:** Temporary probe sent `GET /docs/openapi.json`, unauthenticated `POST /internal/introspect`, and `GET /.well-known/oauth-authorization-server` without cookies. Responses were 200, 401, 200; all set cookies; the DB contained three new sessions. Probe output and source are retained. Lifetime is 24h, idle timeout 2h (`server.go:150–151`), cleanup is scheduled every ten minutes by the command.

**Correction:** Route stateless service/OAuth endpoints and public assets/docs outside browser session persistence, or create CSRF/session state lazily only for browser flows that require it. Retain session checks where browser authorization is necessary.

**Confidence:** High, reproduced. **Status:** New.

### API-04 — P2: Sandbox event delivery failures are reported as failed mutations after commit

**Location:** `v2/internal/debugapi/server.go:874–888,2494–2527`.

**Scope:** Explicitly enabled authenticated Sandbox mutation API (`/Sandbox/events`), plus direct development use of the debug handler. This is not an unauthenticated production grant endpoint and is not a reason by itself to remove opt-in tooling.

**Trigger and impact:** A valid `grant_item`, `equip_item`, or `move_item` event commits successfully, but the subsequent live-session dispatch returns an error (for example a disconnect). `applyEvent` already holds the persisted item in `result`, then returns the dispatcher error. `handleEvent` discards that result, marks the event failed, and responds HTTP 400 with only the delivery error. A caller cannot distinguish committed state from rejected input. Retrying `grant_item` without a caller-supplied runtime key allocates another item, duplicating the grant. This failure accounting remains even though equip/move were correctly routed through APIMutate in the October 3 fixes.

**Evidence:** Retained focused probe used a failing dispatcher and a seeded scoped account, sent the same grant twice, received `400 {"error":"connection closed"}` twice, and observed inventory count increase by two. The regular Destiny mutation API already treats post-commit refresh errors as deferred delivery rather than reverting its successful operation result.

**Correction:** Separate persistence and delivery outcomes. Return the committed item/event identity with a successful or accepted response and explicit delivery status; never tell callers the mutation failed when only transport failed. Add request-level idempotency for retryable grant operations if supported.

**Confidence:** High, reproduced. **Status:** New continuation in error handling, not a repeat of the resolved ownership/capacity finding.

### API-05 — P2: Concurrent independent unlock-flag changes overwrite one another

**Location:** `v2/internal/debugapi/server.go:406–447,478–480`; cross-file consequence at `v2/internal/db/store.go:639–672`.

**Scope:** Opt-in Sandbox `unlock_flags`/`character_unlock_flags`, direct debug use. No claim that ordinary gameplay uses this handler.

**Trigger and impact:** Two requests update different source slots on the same character. Each reads and decodes the whole unlock flag map before entering the update transaction; each then passes a complete replacement map as one top-level progression patch. The DB transaction correctly loads fresh top-level progression, but overwrites this whole nested map with the caller's stale snapshot. Both requests can return 202 while one independent change is silently lost. Serializing the later DB transaction does not fix an earlier stale read; neither would merely retrying the same already-built patch after a serialization failure.

**Evidence:** Retained concurrency probe launched 32 independent source-slot sets; every response was 202, but the final persisted map contained only three flags. Root DB update implementation was inspected to establish the shallow top-level replacement. This is a semantic lost update, not necessarily a Go data race.

**Correction:** Provide a store operation that reads, changes one source slot, validates, and writes inside the same retried transaction, or enforce an expected progression revision and retry the full read/modify/write operation. Coordinate with persistence review rather than changing general patch semantics accidentally.

**Confidence:** High, reproduced. **Status:** New.

### API-06 — P2: Post-commit debug event recording failures panic instead of returning delivery status

**Location:** `v2/internal/debugapi/server.go:829–835,989–995,2187,2364`; helper `dispatchAndRecordDebugEvent` at 1896–1904.

**Scope:** Opt-in Sandbox/debug quest, item-received and related constructed-dispatch operations.

**Trigger and impact:** The item/progression mutation succeeds, then inserting its debug-event row fails (database failure or request cancellation between statements). The helper returns a nil map and the error. Four callers execute `dispatch["sequence"] = ...` before checking that error. Assignment into the nil map panics, so the intended `persisted_dispatch_failed` response is unreachable for this failure. net/http recovers by aborting the response/stream, leaving a successful mutation with no useful result for the caller and possible unsafe retries.

**Evidence:** All four call sites were inspected alongside the helper's nil/error early returns. The earlier mutation is already complete at, for example, line 810 for quest replacement and before the item-received dispatch block. This report does not claim that every dispatcher error panics: errors after a result map has been created do not take the nil-map path.

**Correction:** Handle `err` before assigning into the returned map, or make the helper consistently return a nonnil structured delivery result even if recording fails. Preserve and report the persisted mutation result independently.

**Confidence:** High; source-proven, failure injection not run. **Status:** New.

## Smaller correctness findings

- **API-07 — P3, SQLite DSN input rejected by DB copy command.** `v2/cmd/d1-db-copy/main.go:29–32` calls `os.Stat(source)` on every non-PostgreSQL source. `persistence.Open` explicitly supports SQLite URI/query forms (for example `file:/tmp/source.sqlite?mode=rw` and `/tmp/source.sqlite?mode=rw`). Passing one of those valid connection strings makes the copy command stat the literal DSN and fail before opening an existing database. Decode the filename using the same parsing rules before the existence check, while retaining protection against accidentally creating a missing source. Offline command only; high confidence, source-proven, new.
- **API-08 — P3, implemented Activities endpoint absent from bounded metric routes.** `v2/internal/observability/routes.go:37–40` does not include `/2/Account/*/Character/*/Activities`, implemented by `destinyapi/server.go:260`. It is labeled `api/unmatched` instead of its endpoint; successful/failed Activities requests cannot be distinguished from invalid paths in endpoint metrics. Add its route to the shared route list and cover it in route-serving tests. High confidence, source-proven, new.

## Policy observations and explicitly supported scope — not confirmed vulnerabilities

- **Public vault contents require an explicit product decision, not an automatic auth finding.** Anonymous `Account/{membershipId}/Items` at `destinyapi/server.go:198–206` returns all account items, including vault items. The browser uses authenticated `MyAccount/Vault` (`accountservice/web/inventory-api.mjs:16`), so that endpoint's authentication does not make the same data globally private. However, OpenAPI expressly describes Account/Items as “Items across characters and vault” (`openapi.json:146`) and gives it empty security requirements; current notes describe public account/profile reads as anonymous. It would be incorrect to present this as an established bypass of current policy. If vault privacy is intended, filter anonymous aggregate inventory or require ownership; otherwise document prominently that vault contents are public. No unqualified vulnerability is asserted.
- OAuth refresh lifetime remains absolute: dependency code retains RefreshCreateAt unless the reset flag is enabled; the current manager configuration does not enable it. Do not report sliding unlimited refresh solely from setting `RefreshTokenExp` on refresh configuration.
- RPCN account-link proof now checks its signature/freshness and binds it to the browser's signed-in CSRF session. The old “paste anyone's bearer ticket to link” finding is not repeated. Ticket replay by a legitimate bearer is not newly labeled a bug without a stated one-time-use contract.
- Secure Demonware authentication now checks TLS; insecure local auth and synthetic seed behavior are explicit opt-in development modes. The RSA PEM fixture is a public key. No tracked private key was found in this slice.
- Imported Bungie JSON is deliberately retained for snapshot provenance and projected with mutable local item fields taking precedence. Retention itself is not a raw-payload defect. Mutation eligibility/ownership must still use local state; the reviewed paths and regression tests generally do so.
- Offline fixture catalog/export, P2P decode and sensor-inspection commands intentionally consume captures. Their inputs are not unconditional game-server deployment dependencies. Optional browser tests use explicit isolated fixture setup; no temporary research test was left enabled by this review.
- Sandbox supports a restricted whitelist of operations. Rejected unsupported debug dispatch event types are tested intentionally. Capture-derived quest packet metadata, selected slots, and known-incomplete warnings remain explicit diagnostic functionality; this review does not promote them into proof of live game support.
- Changelog Git history is a declared runtime/configuration dependency, not accidental replay I/O. Full deployment assessment is owned by the parent reviewer.
- No concrete additional duplicated-implementation divergence or newly hidden byte-stream replay was established in this slice beyond the failure-handling differences noted above. Similar response projections alone do not establish a bug.

## Coverage

All 82 assigned files were inspected. See `api_auth-coverage.json` for per-file paths, hashes, methods and limits.
