# Common implementations and typed Sandbox dispatch

September 28, 2026 (work began September 27). Sole delegated repository lane
from `2026-09-27-remaining-review-cleanup.md`; root reviewed design and source.
Prior migrations/account/transport/release changes were preserved. No emulator,
gameplay, native RE, commit or push. Builds, databases and browser artifacts
stayed remote because local disk was constrained.

## Changes and boundaries

- Game metric classification now uses serving's escaped paths, normalized host,
  shared HTTP predicates and fallback policy. API/disabled-debug prefixes retain
  mux precedence; arbitrary `/retail/` paths are no longer mislabeled as a
  nonexistent content route. A regression checks actual HTTP responses as well
  as their route labels, including encoded paths and fallback precedence.
- Identity URL validation is separate from client credentials. Accountservice
  no longer constructs a fake credential-bearing Client to validate its origin.
  API origin/consumer credentials, HTTPS/loopback restrictions, and existing
  redirect query/fragment/userinfo rules remain. Shared `securetoken.New`
  generates 32 cryptographic bytes with raw URL-safe base64; old forwarding
  wrappers were removed and fatal entropy failure remains fail-closed.
- Demo inventory/history/offers/native values and customization reverse lookup
  parse embedded catalogs once. Demo callers receive independent maps/slices;
  item/talent nested arrays are value-copied. Isolation tests mutate both top
  level and nested returned state and then check a fresh call. Shared two-bit
  decoding retains length/range validation. Customization duplicates remain
  addressable by native index.
- Both character-reference allocation passes share effective bucket selection
  for alternate subclasses and postmaster items. Existing slot retention,
  capacity, pending rewards and ownership behavior are unchanged.
- CLI defaults now come from `app.DefaultConfig`; environment overrides remain.
  Direct zero-Config callers still default only the historical required fields.
  Optional empty listeners/features, zero budget and external activity-listener
  semantics are preserved and tested.
- Sandbox and the internal diagnostic adapter call the same explicit operation
  dispatcher, without changing request URLs. Account-facing dispatch itself
  enforces the allowlist and query guard. Every POST handler uses typed decoding
  before dry-run planning or mutation; trailing JSON rejects. Known mixed-case
  fields still work. Events validate and canonicalize the consumed typed payload,
  including nested grant references and the actual shared BAP probe request.
  No arbitrary recursive JSON key walking remains. Unused ignored metadata is
  no longer treated as authority. Only a narrow owner lookup distinguishes new
  grant keys from existing foreign items; it never exposes foreign data.
  Scoped Store writes and receipt checks remain independent enforcement, and
  dispatch remains account-targeted. Rejection tests check no inventory/event
  side effects, dry-run ownership, duplicate nested merges and response envelopes.

Allowed operations/events did not expand. Raw-event injection, cutscene launch
and postmaster pull remain unsupported. The unreachable-from-Sandbox internal
cutscene diagnostic intentionally retains historical operator evidence and an
explicit unsupported response; it is not presented as a product capability.

## Exact source and checks

Owned base: `a3950x:/home/nickgregory/d1-generated-acceptance-20260926/`.
Checkout `check-common-implementations` was copied from `check-versioned-persistence`
(1,153-file manifest `e28f354fbf82166d14c57ce5c5c9f8a66d2c0f65002df602964624bfa5376672`).
The ignored stream helper uses the prior snapshot's source scope and creates
archives remotely. No local build or archive was created.

Broad validation used 1,161-file `source-common-review-manifest.json`, SHA-256
`9dbbff54e9187e1a5a2dc48f12b744ea146416cc34b31a4295c202768564270c`:

```sh
go test ./...
D1_TEST_POSTGRES='postgres://ad_astra:ci-only-password@127.0.0.1:55438/ad_astra_test?sslmode=disable' go test ./...
go test -race ./v2/internal/debugapi ./v2/internal/destinyapi ./v2/internal/accountservice ./v2/internal/investment ./v2/internal/app ./v2/internal/observability ./v2/internal/identity ./v2/internal/securetoken
node --test tools/tests/inventory_model.test.mjs
../deployment-python/bin/python tools/tests/inventory_browser.py --offline-icons --output-dir ../common-inventory-browser
```

All passed: full SQLite/PostgreSQL17 Go, affected races, all 11 model tests and
actual inventory browser integration. Playwright is pinned 1.63.0. The browser
harness builds the current opt-in fixture, with disposable auth/game httptest
APIs; it does not construct app.Run or changelog history, so no changelog
workaround or Git configuration change was needed. Browser/fixture processes
exited normally; screenshots/result stay in the remote output directory.

Initial iterations caught a removed-wrapper syntax/import oversight and a test
type typo; both were fixed before broad validation. Staticcheck then flagged the
capitalized new trailing-JSON sentinel. The sole post-suite source delta is
`debugapi/requests.go`: lowercase internal sentinel, explicit unchanged
`"Trailing JSON"` Sandbox response mapping. Root requested narrow revalidation
instead of repeating all broad suites for this error-string-only change.

Final delivery: 1,161-file `source-common-delivery-manifest.json`, SHA-256
`1f8522909c31b78e39bce2549925e33d2e35316b7590fb8201258bdb2cc923de`;
archive `source-common-delivery.tar.gz`, SHA-256
`0e5565aab2f0546a96f702ffe82e79be081662f7e288c0ab62ddfd73776a5202`.
On this final tree, forced `TestSandbox|Test.*(Malformed|Invalid|Trailing)`
destinyapi tests pass (the debugapi package compiled but had no matching tests),
and `go run honnef.co/go/tools/cmd/staticcheck@v0.8.1 ./...` passes. All 657
present Go files pass gofmt, final source hashes are verified, and
`git diff --check` passes. Notes are outside the executable-source manifest.

Logs in the owned base are `common-final-go-{sqlite,postgres}.log`,
`common-final-race.log`, `common-final-inventory-{model,browser}.log`,
`common-delivery-focused.log`, and `common-delivery-staticcheck.log`.
Go tests use 1.26.3; pinned staticcheck selects 1.26.8. Broad checks apply to the
review manifest plus the explicitly checked tiny delta, not an invented claim
that all suites were restarted on the delivery manifest. Final all-lane checks
remain the coordinator's later stage.

PostgreSQL used owned loopback container `d1-common-pg-20260928` with the CI
`postgres:17-alpine` image. Cleanup and final verification receipt follow below.

### Delivery receipt

The owned PostgreSQL container and its anonymous volume were removed with
`docker rm -fv d1-common-pg-20260928`. All six unrelated running containers
remain untouched. Browser fixture log ends in PASS (4.462s). Final local source
file set and all hashes match the remote delivery manifest; no source edits
followed the narrow checks. Final formatting/diff review passes.

Final focused-log SHA-256:
`b14b3d75bc2377aafd4442fbfe04f2e91646cf24bbc7b627cd2be53d735516ec`.
Final staticcheck-log SHA-256:
`c874d151f98fc794aad587ac2f7ee751e4f7120de5cf894660a848966d27f9b5`.
Current notes are `notes/ad-astra-api-and-accounts.md` and
`notes/server-auth-and-storage.md`. Root's master was not edited. This bounded
lane is complete with no blocker and no additional gameplay claim.
