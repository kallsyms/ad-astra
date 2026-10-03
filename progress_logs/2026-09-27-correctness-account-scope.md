# Correctness and account-scope cleanup

September 27, 2026. Bounded first two groups from
`2026-09-27-remaining-review-cleanup.md`, starting at `a0a5019`. The original
September 26 review remains historical. No game/emulator runtime, controller,
assist, client patch, commit or push was used.

## Small defects and their actual scope

- Schema writer: the exported native catalog has 39 counted-array wrappers,
  each with a required scalar immediately before the array. The reviewed
  stale-`last` behavior is therefore latent in this catalog, not a demonstrated
  retail packet defect. Catalog SHA256:
  `6544e69998aac5c41fb09d654e78aebdabf7ab017e16f592b4154c5b9d1f3f70`.
  `tools/generate_selected_schema.py` marks the native `aux0=0x01000000`
  nested-count relationship. Existing native active/inactive slot retention
  remains documented in `notes/package-sensor-state.md`. A stateless writer
  cannot use an unrelated earlier scalar or infer retained client memory when
  the immediate count is unavailable. It now rejects that shape. Omitting the
  entire optional array still emits only absence; present count zero remains
  distinct. A small synthetic future-descriptor regression checks rejection,
  omission, explicit zero and explicit count. No catalog-wide mirrored golden
  test, schema change, native reset policy or guessed zero was added.
- `ActivePassivePerks` now skips nonpositive PropertyCount just as active ability
  resolution already does. Its regression keeps a legitimate randomized perk
  while excluding invalid zero/negative property steps.
- Legacy sequence hashing is named `legacyFNV1Hash32`. The multiply-then-XOR
  algorithm and callers' bytes are unchanged. No STUN decoder/protocol edits.
- Removed unreachable HTTP `body_truncated` log augmentation; oversized bodies
  still return 413 before reaching normal request logging.
- Removed the unreachable `PullFromPostmaster` reference-rebuild condition.
  The API and Store continue to reject that unsupported action without mutation;
  this stage does not pretend that projected postmaster inventory implements
  transfer eligibility/capacity behavior. Both public endpoint rejection and a
  valid owned postmaster item's no-mutation behavior are covered.

## Account flow and reachable Store survey

Read current API/account architecture before changes. `chooseAccount` now uses
`FindRPCNAccount`, preserving the existing issuer/user binding without creating,
renaming or touching timestamps. Authenticated Vault/Sandbox requests for an
unbound link fail with an explicit game-login/import instruction (existing
endpoint error envelopes remain 400 for Vault, 403 for Sandbox). Explicit
verified `IssueLogin` and authenticated import retain account creation/update.
Tests use a renamed provider principal and a never-played identity, compare
stored account values/timestamps, then confirm first game login creates a
usable empty account. Existing accountservice import integration starts with
an empty game DB, imports through `/AdAstra/Import/`, and verifies idempotence;
it passed in the full suite. Public profile reads and current-membership list
behavior are unchanged. No browser/UI implementation changed: inventory uses
existing membership discovery/explicit membership IDs; this was not a new UI
workflow and no browser acceptance claim is made.

The Sandbox adapter reaches 23 Store entry points across debugapi/server.go,
quest_progress.go and bounties.go. Its field-name walking remains an early
validation layer; it is no longer the only check for these operations.

| Entry points | Store ownership/behavior reviewed |
| --- | --- |
| ListAccounts, ListCharacters, ListItems, SelectedAccount, Character, ItemByRuntimeKey, ItemsForCharacter | Existing scoped predicates retained. Item/character and shared-vault ownership are enforced. |
| Account, SelectedItemReference, ListSelectedItemReferences | Added account/character scope. Account also prevents a scoped WithAccount view rebinding to another account; empty account IDs cannot create an unscoped view. |
| ListQuestProgress, ListBountyClaims, ListRewardProgressions | Added character-owner predicates; tests populate live progress and durable receipts rather than checking empty tables. |
| UpdateCharacterProgression, EquipItem, MoveItem, DeleteItemByRuntimeKey | Existing scoped reads/transaction checks retained; existing cross-account tests reused rather than duplicated. |
| GrantItem, ReplaceDebugItem | Existing item/account and character transaction checks retained. Nested SelectedRef must refer to the actual granted item/character, including replacement's common grant path; otherwise the whole mutation/allocation rolls back. |
| ApplyQuestProgress | New scoped character check inside the transaction precedes active-item access AND redeemed-event retry lookup. A deleted item cannot bypass ownership through its durable receipt. |
| InsertDebugEvent, MarkDebugEvent | New immutable event owner derived from scoped Store. Explicit session ownership is checked in the INSERT…SELECT, avoiding a separate lookup/write race. Mark predicates on event owner. |
| NextItemRuntimeKey | Read-only global namespace preview, no reservation, inventory content or mutation. Actual allocation/conflict checks remain inside the grant transaction. |

APIItemTracked, an adjacent account-facing projection read, is now joined to
owned items. ActivitySession reads also respect scoped ownership. These are
not claims that arbitrary raw DB access or every internal Store method is an
authentication boundary: the unscoped root Store remains trusted operator/server
access. Session management is not a Sandbox route. `UpsertActivitySession` can
still reassign a session in trusted internal use; tests show that later session
reassignment neither transfers event ownership nor removes the original
creator's access to that event. No transport/session redesign was added.

`quest_objective_probe` dispatch was also checked: registry dispatch selects the
authenticated account's main sessions; the handler looks up the owned selected
character/item and rejects persisted-progress quests. It sends only its bounded
diagnostic projection, with no persistence/award.

## Debug-event migration handoff

The coordinator approved the narrow ownership column required by this lane.
Fresh schema: `v2/internal/db/migrations.go`, nullable
`debug_events.owner_account_id TEXT REFERENCES accounts(id)`.
Legacy hooks: SQLite `Store.migrate` in store.go uses existing `ensureColumn`;
PostgreSQL `migratePostgres` in dialect.go uses `ADD COLUMN IF NOT EXISTS` inside
its existing transaction. The later versioned-migration lane should absorb
these hooks rather than create another ownership policy.

Existing ownerless events remain NULL, fail closed for scoped callers and remain
usable by the unscoped operator. Ownership is never backfilled from payload JSON
or guessed from a mutable session. Tests remove the column to construct the
pre-change schema, retain an ownerless row, reopen/upgrade on SQLite and
PostgreSQL, check own/foreign/ownerless writes and failed-write state, and reopen
again to establish idempotence. `CopyTo` intentionally excludes debug_events and
queued commands; no durable-copy scope was expanded.

## Validation and exact source

Local disk was constrained; builds/databases ran on a3950x. Isolated checkout:
`/home/nickgregory/d1-generated-acceptance-20260926/check-correctness-account`,
created from the owned `check-mission-stages` baseline and overlaid with an exact
snapshot of current source. No paused runtime mounts or DB were changed.

Final archive `source-correctness-account-final.tar.gz`, 1143 files; manifest
`source-correctness-account-final-manifest.json` SHA256:
`e8809129e8d4c2697aface580259030965814e5cc392a9ff672391e681663c97`.
Both are retained in that owned base and local ignored runlogs. Every manifest
file was verified byte-for-byte in the checkout. Current notes/stage logs are
outside the helper's source-file scope; subsequent edits were documentation only.

Initial focused package suites passed. A later test readability cleanup briefly
misbound a fixture helper's Character result as an error; its compile failure
was corrected before the final snapshot. The successful final runs supersede
that intermediate snapshot, with no production workaround.

Final commands from the remote checkout:

```sh
go test ./...
D1_TEST_POSTGRES='postgres://ad_astra:ci-only-password@127.0.0.1:55437/ad_astra_test?sslmode=disable' \
  go test ./...
go run honnef.co/go/tools/cmd/staticcheck@v0.8.1 ./...
go test -race ./internal/bapwire ./internal/stunwire ./v2/internal/investment \
  ./v2/internal/db ./v2/internal/destinyapi ./v2/internal/debugapi
```

Full SQLite and PostgreSQL 17 suites and pinned staticcheck pass. Logs in the
owned base: `correctness-final-sqlite.log`, `correctness-final-postgres.log`,
`correctness-final-staticcheck.log`, `correctness-final-race.log`.
All Go files pass gofmt; `git diff --check` passes. The PostgreSQL 17-alpine
container `d1-correctness-pg-20260927` is task-owned and disposable, with isolated
per-test schemas. Final race completion/teardown is recorded below.

No blocker remains in the implementation scope. The next protocol, transport,
versioned migration and other cleanup lanes remain the coordinator's separate
work; they are not silently marked complete here.

Final completion: all six focused race packages passed (DB 111.190s,
Destiny API 16.956s, debug API 23.588s). The task-owned PostgreSQL container was
stopped and removed by its `--rm` policy after both database suites completed.
The five pre-existing remote containers were preserved. No game runtime was
started or modified; no outstanding task-owned helper remains.
