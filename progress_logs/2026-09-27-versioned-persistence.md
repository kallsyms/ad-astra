# Versioned transactional persistence

September 27, 2026. Bounded migrations/shared-persistence group from
`2026-09-27-remaining-review-cleanup.md`. Parent coordinated and reviewed;
this was the sole repository delegate. Existing correctness/account-scope,
strict transport and release-lifecycle work was preserved. No game/emulator
runtime, client/controller, RE, commit or push was used. The only new service
was an owned disposable PostgreSQL 17 test container.

## Implementation and adoption boundaries

`v2/internal/persistence` now owns configured driver opening, placeholder
binding, advisory-locked transaction creation and the migration engine. The
game Store retains handwritten SQL/typed records, its PostgreSQL bool-to-integer
argument adaptation and write lock `1144083249`. Accountservice retains its
models, AES-GCM credential/session encryption, integer Unix expiry semantics,
SQLx query interface and separate write lock `1144083250`. These global domain
locks deliberately remain correctness guards for multi-step allocation,
identity and receipt/token writes; no granular-lock claim is made.

SQLite still uses one connection per Store and `_txlock=immediate`. Required
busy-timeout, foreign-key and WAL PRAGMAs are now DSN connection initialization,
so replacement connections retain them. Directory creation handles local
`file:` URI paths/escaping and skips in-memory forms; nonlocal SQLite URI hosts
fail explicitly. Review caught the initial naive `file:` directory handling
before final validation. Tests actually write and reopen escaped/nested URI
databases and exercise memory lifetimes, concurrent opening and replacement
connection settings.

Game history is `schema_migrations(version,name,applied_at)` with seven named
ordered steps:

1. Adopt schema, including the known missing legacy parent-key and nullable
   debug-event owner columns, explicit dialect triggers and PG UTC default.
2. Recover durable runtime-key watermarks before repair can remove old rows.
3. Repair deterministic account parent keys and install uniqueness.
4. Repair alternate-subclass and early starter equipment buckets.
5. Repair imported character history.
6. Materialize explicitly marked legacy demo inventory.
7. Initialize missing history for legacy game-created characters.

All pending DDL/repairs/version records share one transaction under the domain
lock. Every repair query uses that supplied transaction; none queries the Store
pool while holding SQLite's only connection. The former repair wrappers needed
only by independent tests were moved into those tests. Fresh seed, import and
new-character initialization remain their explicit write paths; startup no
longer rescans all legacy rows. Current demo seeds already persist their full
inventory/history/version and run after schema migrations. Watermarks continue
to advance inside current imports/upserts/allocations.

The old unused empty version table is adopted by adding migration names.
Nonempty unnamed histories are ambiguous and rejected. Future versions, gaps
and mismatched names also fail clearly. This is an upgrade for documented old
schemas, not arbitrary schema reconciliation. External raw SQL adding IDs after
adoption must maintain watermarks; reopening is not an implicit offline-import
scan. Existing Store import/copy paths retain that invariant.

Auth uses a separate `aa_schema_migrations` namespace and transactional initial
schema adoption. Migration history is never used to infer account credentials
or to create a game account on a membership read. Nullable debug-event ownership
remains unguessed: old NULL owners stay operator-only; current scoped callers
still fail closed.

DDL no longer undergoes blanket string replacement. Ordinary numeric columns
use SQL BIGINT; SQLite generated IDs keep the required true INTEGER rowid alias,
while PostgreSQL uses explicit identity declarations. Dialect trigger lists are
separate. Go timestamps remain UTC RFC3339Nano; the PostgreSQL game-instance
default now emits UTC RFC3339 at native microsecond precision, rather than
session-zone `CURRENT_TIMESTAMP::text`. Existing timestamp strings, including
space/offset forms, remain byte-for-byte unchanged. Audit found no game timestamp
text expiry/order comparisons; login/auth expiry uses integer Unix units.
Actual default-created rows are parsed by the regression, not merely checked
against a SQL expression.

`CopyTo` required no scope change: version metadata remains destination-owned,
fresh watermark tables are empty, and durable identity/receipt rows are copied
transactionally. A destination containing retired watermarks is intentionally
not empty. Queued debug events, live credentials and session state stay excluded.
Existing SQLite→backend→SQLite and retired-watermark copy regressions pass.

## Behavior checks and review corrections

Existing downgrade fixtures now remove current migration records when they
simulate an unversioned schema. One initial exhaustion regression had changed a
runtime key directly but retained current history; it correctly stopped relying
on recurring startup recovery after its fixture was updated. The initial build
also caught one unused import. Neither failure was hidden with a production
rescan or bypass.

Coverage includes missing parent/debug-owner columns, duplicate identity repair,
legacy rows and deleted-item reward receipts, existing imported data, retired
watermarks, failed/stale allocation rollback, quest receipt retries, normal
cross-Store allocation, fresh seed/new-character/import initialization and
durable cross-backend copies. New bounded regressions additionally establish:

- Migration failure rolls back schema, data and version records; retry succeeds.
- Future/gapped/ambiguous unnamed histories fail instead of being stamped.
- Concurrent game/auth adoption succeeds; a deliberately non-idempotent step
  executes exactly once through two Store handles.
- Later qualifying data and migration timestamps remain untouched on reopen,
  proving completed repairs are not repeated startup scans.
- Inventory identities and historical timestamp text survive adoption;
  generated timestamp defaults are compatible UTC.
- Existing auth users/password hashes, encrypted session bytes and expiries
  survive concurrent adoption, and the same key decrypts the retained session.

Existing accountservice HTTP integration covers login, authorization-code
redemption, refresh/isolation/revocation and authenticated first-use game import.
No UI workflow or endpoint contract changed in this lane; browser/model/image
checks were not repeated and no browser acceptance is claimed.

## Exact source and validation

Owned remote base:
`a3950x:/home/nickgregory/d1-generated-acceptance-20260926/`.
`check-versioned-persistence` was copied from the exact `check-release-lifecycle`
baseline (1,148 files, manifest
`3d715faf63d984b434bb3004049ac43ff27f7c2666e9528972959bd1401ab014`).
Current tracked/dirty/untracked source was streamed into a remote archive and
overlaid on that check workspace, without a local archive/build/DB. The small
ignored helper `.d1/runlogs/generated-acceptance-20260926/stream-persistence.py`
uses the same source scope as the existing snapshot helper:
`internal`, `v2`, `tools`, `go.mod`, `go.sum`.

Final source archive: `source-versioned-persistence-final.tar.gz`.
Manifest in the checkout: `source-versioned-persistence-final-manifest.json`,
1,153 files, SHA-256
`e28f354fbf82166d14c57ce5c5c9f8a66d2c0f65002df602964624bfa5376672`.
All entries were hash-verified after validation; all 649 present Go files pass
gofmt. Documentation is outside this source manifest and was reviewed separately
with `git diff --check`; doc edits do not require rerunning unchanged binaries.

Commands from the exact remote checkout:

```sh
go test ./...
D1_TEST_POSTGRES='postgres://ad_astra:ci-only-password@127.0.0.1:55438/ad_astra_test?sslmode=disable' go test ./...
go run honnef.co/go/tools/cmd/staticcheck@v0.8.1 ./...
go test -race ./v2/internal/persistence ./v2/internal/db ./v2/internal/accountservice ./v2/internal/destinyapi
```

Full SQLite Go, full PostgreSQL Go and pinned staticcheck pass. Separate final
focused db/accountservice/persistence runs passed on both backends (DB 5.744s
SQLite, 67.179s PostgreSQL). PostgreSQL uses the CI `postgres:17-alpine` image,
container `d1-versioned-persistence-pg-20260927`, loopback-only port 55438 and
disposable credentials. Race completion, log hashes and container removal are
recorded in the delivery receipt below.

### Final delivery receipt

All four affected-package race suites passed: persistence 1.181s, DB 110.280s,
accountservice 11.963s, destinyapi 16.743s. Full suites ran with Go 1.26.3;
version-qualified staticcheck selected Go 1.26.8. Both local and remote source
were rechecked against all 1,153 manifest entries after checks, with no missing,
extra or changed local source entries. `git diff --check` passes. No further
production edits followed source review.

All artifacts below are under the owned remote base listed above:

| Artifact | SHA-256 |
| --- | --- |
| `source-versioned-persistence-final.tar.gz` | `413b87d0b063d2aaa5530f64a9f870cf82c9736c4431fbd557dafe8794bd360f` |
| `versioned-persistence-final-go-sqlite.log` | `95ae22730b7b55352a0dfaeae3c5385f0b72747c92f69ecd6baaf85661e3a4fc` |
| `versioned-persistence-final-go-postgres.log` | `a84dab7ad0d67a9f4d90844757c4ca86d312cd455c9de3601dfa485fcd9db877` |
| `versioned-persistence-final-staticcheck.log` | `c874d151f98fc794aad587ac2f7ee751e4f7120de5cf894660a848966d27f9b5` |
| `versioned-persistence-final-race.log` | `d824aa49145cc54214c052998072c4e7ec7eef592b588a3faef0bdbd696ca459` |

The owned PostgreSQL container was removed. The six preexisting running
containers (`tf2-archive-steam-client-setup`, `keen_zhukovsky`, both
`d1-tower-pair-*-20260913`, `palworld_tasks_1`, `buildx_buildkit_mybuilder0`)
remain unchanged. No owned game runtime was started or altered. Current notes
are `notes/server-auth-and-storage.md` and the migration pointer in
`notes/ad-astra-api-and-accounts.md`; these documentation edits are deliberately
outside the executable-source manifest. Remaining deliberate constraints are
the coarse domain write locks, documented legacy-shape support, unavailable
already-deleted pre-watermark identities, and preserved historical timestamp
representations. The bounded lane is complete.
