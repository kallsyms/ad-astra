# 2026-09-26 — durable runtime identity allocation

## Confirmed defect and scope

The generated bootstrap acceptance trial granted and deleted transient quest IDs
`60000019d657b331`/`60000019d657b332`, then observed later automatic grants reuse
those IDs without restarting the server. The old item allocator scanned only
current items and bounty/quest claims. The character allocator similarly scanned
current characters. Neither retained the allocation history of ordinary deleted
objects. See `progress_logs/2026-09-26-generated-bootstrap-acceptance.md` for the
live trial; this bounded follow-up did not boot RPCS3 or change its stopped
containers, runtime databases, binaries, client patches, or deployment files.

## Implementation

- `v2/internal/db/runtime_keys.go` owns checked type-2 character and type-6 item
  allocation. `runtime_key_high_water` records the largest committed identity
  in each resource namespace, with no account/character foreign key that could
  cascade on deletion. Atomic SQL allocation and all explicit observation happen
  inside the mutation transaction. Failed mutations roll back their allocations.
- Character allocation retains its existing first ID and `0x100` step. Item
  allocation retains its existing first ID and unit step; starter inventory keeps
  its established `6001000000000000` minimum. Each starter/imported item now goes
  through the checked allocator rather than incrementing a local integer beyond
  its namespace. Exhaustion fails before crossing into another resource type.
- `store.go` records the explicit demo character and every shared item grant.
  Public `GrantItem` already required the type-6 namespace. Internal insert paths
  now validate that same namespace while observing keys. Explicit same-account
  upserts and lower explicit import keys remain supported; observation never
  lowers the allocation boundary. This is not a prohibition on explicit operator
  reuse of an identity.
- Startup recovers surviving character/item IDs and retained bounty, quest and
  Bungie item receipt keys. Deleted Bungie characters with standard generated
  character IDs also contribute their retained import identity. Invalid legacy
  keys are ignored for allocation rather than crossing namespaces. Recovery runs
  before startup repairs and never rewinds an existing watermark.
- `copy.go` includes the high-water table in transactional offline copies. Empty
  databases do not create speculative watermark rows, so the destination-empty
  check remains meaningful. SQLite-to-PostgreSQL copies preserve deleted IDs.
- `NextItemRuntimeKey` is now a plain read-only preview, with no transaction or
  reservation. Repeated dry runs return the same candidate absent other writes.
  All four preparers in `debugapi/server.go` mark automatically selected keys
  with internal-only `GrantItemInput.RuntimeKeyIsPreview` (`json:"-"`). The real
  grant/replacement transaction reserves and checks that exact candidate. A stale
  plan fails atomically; it cannot upsert a concurrent grant or reuse its identity
  after that competing item has been deleted. Explicit API IDs retain their
  existing semantics. Packet plans and committed identities cannot diverge.

### SQLite cross-store transaction boundary

PostgreSQL already serializes mutation transactions across stores/processes with
its transaction-scoped advisory lock. SQLite previously configured one connection
per Store, but independent Stores still began deferred transactions. A read of
ownership followed by allocation could fail when another Store had acquired the
writer, even with the configured busy timeout.

SQLite now sets the driver's `_txlock=immediate` option while retaining existing
DSN parameters and the five-second busy timeout. Mutation transactions reserve
the writer before dependent reads; ordinary reads remain concurrent. There are
no explicit read-only transaction callers in the DB package, and the preview
no longer opens any transaction.

An independent control changed only `_txlock` back to `deferred` in the isolated
remote checkout and ran the cross-Store authenticated-grant test ten times. All
ten trials failed with `SQLITE_BUSY`, typically committing 12 of 24 grants. The
source was restored before normal checks. The immediate version commits all 24
distinct grants. Full control output is retained remotely as
`runtime-keys-deferred-control.log`; no control mutation remains in the code.

## Migration limitation

There is no way to recover a legacy identity deleted before this migration if
no surviving row or receipt records it. The migration does not invent a
historical maximum or promise to recover those unknown identities. It protects
all new committed automatic allocations and the retained legacy evidence.
Offline edits/imports should occur with server writers stopped; reopening
recovers their higher IDs. Direct concurrent raw SQL inserts bypassing Store
mutation APIs are outside this contract.

## Validation and exact source

Local free space was approximately 515 MiB, so builds and Go tests ran only on
the authorized `a3950x` host. New owned checkout:

`/home/nickgregory/d1-generated-acceptance-20260926/check-runtime-keys`

The source archive uses the existing snapshot helper over all tracked and
untracked present files in `internal/`, `v2/`, `tools/`, `go.mod` and `go.sum`.
All 1111 source files were independently hashed after transfer, with no extra
files in those source directories. Final source manifest:

`source-runtime-keys-preview-manifest.json`

SHA256 `0bb17c0536473e9610972442cd46cfd3d023065f1db0be9332fa32638dff1f9c`.

The offline checkout contains all 2241 independently hash-verified capture/log
test prerequisites from the preceding acceptance lane. Their manifest SHA256 is
`a8f5fa4005fbdb96cc52762a0fe8f3d7774bb3a2185cba9d680862baa98ecd2e`.
These prerequisites were never mounted into a serving container.

Behavior tests cover deletion/reopen, starter identity preservation, read-only
previews, failed mutation rollback, explicit upserts/import ordering, independent
Store concurrency, stale prepared grants/replacements, legacy receipt recovery,
namespace exhaustion, rollback of a partially allocated starter loadout, and
offline copy. Existing API/reward/import tests cover the unchanged surrounding
semantics; no full-payload assertion was introduced.

The isolated PostgreSQL17 test container is
`d1-runtime-keys-pg-20260926`, bound only to loopback port55439 with the CI-only
test database/credential. No unrelated container or process was stopped.
Final checks and cleanup are recorded in the addendum below.

## 2026-09-26 addendum — retained reward receipt recovery

The preview-aware source above passed full repository SQLite/PostgreSQL17 tests,
pinned staticcheck, full DB/debugapi SQLite race tests, focused PostgreSQL DB race
tests, and the Linux build. Before handing off, the migration audit identified
additional recoverable historical IDs inside durable typed receipts. They must
not be described as lost merely because the current item row was deleted.

Recovery now also decodes `QuestRewardClaim` successor/granted-item identities,
`ActivityAward` item identities (including the Warmind sparrow receipt), and the
character progression's `mission_item_grants` map. It does not scan arbitrary
hex strings, treat a false grant-map entry as a grant, or mutate reward receipts.
Sparse older receipts contribute only the known fields present. Malformed legacy
JSON or invalid resource IDs are ignored, consistent with malformed legacy key
columns; this cannot establish an identity history from corrupt data.

Independent migration cases insert sparse historical receipts without inventory
rows, reopen, and require allocation beyond their known IDs. Higher-looking
unrelated strings and false grant-map entries are ignored. Quest/activity receipt
JSON remains byte-identical after opening; existing character-startup history
repairs retain their normal behavior.

The superseding exact source is `source-runtime-keys-receipts-manifest.json`,
1111 independently verified files, SHA256
`321cc53064f47be5793fd634b4c989573ccaeb6a2bf98db0353f0852026a9f5d`.
No extra source files were present in the retained remote checkout. The same
2241 verified prerequisites remain unchanged. Full checks are repeated against
this superseding source before handoff.

## Final validation and stopped handoff

All of the following passed against the superseding `321cc530...` source:

- `go test ./...` with SQLite.
- `D1_TEST_POSTGRES=postgres://ad_astra:ci-only-password@127.0.0.1:55439/ad_astra_test?sslmode=disable go test ./...`
  with PostgreSQL17 and isolated test schemas.
- `go run honnef.co/go/tools/cmd/staticcheck@v0.8.1 ./...`.
- `go test -race ./v2/internal/db ./v2/internal/debugapi` (DB105.936s,
  debugapi23.106s).
- PostgreSQL `go test -race ./v2/internal/db -run 'RuntimeKey|StarterAllocation|CopyDurableState' -count=1`
  (12.801s).
- All622 present tracked/task-added Go files formatted; `git diff --check` clean.

Remote logs are retained beside the checkout:
`runtime-keys-receipts-migration.log`, `runtime-keys-receipts-go-test.log`,
`runtime-keys-receipts-go-test-postgres.log`,
`runtime-keys-receipts-staticcheck.log`,
`runtime-keys-receipts-race-sqlite.log`, and
`runtime-keys-receipts-race-postgres.log`.

The Linux candidate was built with
`CGO_ENABLED=0 go build -o ../d1-v2-server-runtime-keys-receipts ./v2/cmd/d1-v2-server`.
Retained executable:

`a3950x:/home/nickgregory/d1-generated-acceptance-20260926/d1-v2-server-runtime-keys-receipts`

SHA256 `d6bb8dbccf67bf1fad5fa0ea8f0bbd4e91c9ed847b9926a41a5d9ac2ad663802`.

After validation, all1111 local source files still matched the final manifest.
The task-owned PostgreSQL container and its anonymous data volume were stopped
and removed. No check helpers remain running. The generated runtime servers and
clients remain stopped with their prior5192 serving binary; this new candidate
was **not installed or launched**. The next gameplay lane can install it using
the existing stopped-infrastructure handoff procedure.

No commit/push occurred. Inventory UI/browser, image checks, remaining dynamic
gameplay acceptance, Mars/Venus diagnosis and deployment capture removal remain
with the broader orchestration task.
