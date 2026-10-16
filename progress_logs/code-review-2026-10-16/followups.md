# Code review follow-ups (open after commit 0bf6494d)

Hand-off list for the items the October 16 review fixes left open. Background:
[findings.md](findings.md) (review of `8da295bf`, line numbers at that commit) and
[../2026-10-16-code-review-fixes.md](../2026-10-16-code-review-fixes.md) (what was
fixed and why the items below were not).

Ground rules (from `CLAUDE.md`):
- Before changing a mission, protocol or persistence path, read the relevant
  `notes/` and progress logs to understand why it is written that way.
- Prefer behavior tests that fail on the old code over implementation-coupled
  ones.
- Run the full CI-equivalent checks before pushing: gofmt, pinned staticcheck,
  `go test` on SQLite **and** PostgreSQL (`D1_TEST_POSTGRES`), `git diff --check`.
- Use `go list ./v2/... ./internal/... ./tools/...`, not `./...`: untracked
  `.go` snapshots under `captures/` break `go list ./...` locally.
- Disk space on this machine is tight. Run `go clean -cache` if links fail with
  ENOSPC.

## Decided by the user, needs implementation

### 1. Imported currency overwrites the local balance
- Policy: a Bungie account import replaces the local balance for each supported
  currency.
- Current code: `v2/internal/db/import_account.go`, the currency loop. It uses
  `INSERT ... ON CONFLICT DO NOTHING` and warns "kept its existing local
  balance".
- Change to `ON CONFLICT(account_id, public_hash) DO UPDATE SET
  value=excluded.value`, count it as imported, and drop the warning.
- The account component is still imported only once per membership: the
  `bungie_account_imports` reservation returns early when the account was
  already imported. A later character import must therefore still not reset
  spent balances. Keep `TestAccountImportPersistsOnceAndDoesNotRewind` passing.
- Update `TestAccountImportReportsRetainedLocalCurrencyBalance`
  (`import_account_test.go`) to assert the overwrite.
- Update `notes/bungie-import-fidelity.md` (account inventory section) to state
  the policy.

### 2. Daily and weekly progression windows reset like retail
- Policy (user-specified): the daily window resets at **17:00 UTC**; the weekly
  window resets at **Tuesday 17:00 UTC**.
- Data: `reward_progressions.value0/1/2` = current/daily/weekly. The import
  mapping is in `v2/internal/db/import_progressions.go:226`.
- Awards add to all three in `addRewardProgressionTx`
  (`v2/internal/db/progression_baseline.go`), and nothing resets value1/value2.
- Readers publish the values to the client: `db/bounties.go:54`
  (`ListRewardProgressions`) and the progression pushes in bap. A reset must
  therefore also apply on read, or on a schedule, not only when a new award
  arrives.
- Needs a schema change, as a new append-only migration: for example, a
  per-row timestamp of the last update. On the first award or read after a
  boundary, zero value1 (and value2 after a weekly boundary) before adding.
- Decide how existing rows and imported rows are stamped. A sensible choice is
  their import or migration time, so imported daily/weekly values survive until
  the next boundary.
- Check whether the subclass/talent XP triple has the same windows:
  `item_talent_state` XP `[3]int32`, filled from the import in
  `import_talents.go:41` and mirrored to all three by `db/subclass_xp.go`.
  `subclass_xp.go` currently says "counter-reset meanings remain unqualified".
- Tests:
  - `nightfall_strike_awards_test.go:133` currently expects `{1000,1000,1000}`
    after awards in two different weeks. It must change.
  - Add boundary tests: just before and after 17:00 UTC; Monday to Tuesday;
    Tuesday 16:59 to 17:01.
  - Use an injectable clock rather than wall time.

### 3. Keep retried transactions free of slow I/O
- Policy: the shared five-second `persistence.Retry` budget, which includes the
  attempt itself, stays, provided each transaction starts only once everything
  it needs is in hand.
- Bungie import already satisfies this: `ImportBungieCharacter`
  (`v2/internal/db/import.go`) receives a fully fetched `identity.Snapshot`.
- Audit the other `persistence.Retry`, `retryWrite` and `retryValue` callers
  (about 32 in `v2/internal/db`, plus `accountservice`) for network or other
  slow work inside the attempt closure. Move any you find before the
  transaction.
- If there are none, record that in the progress log. No code change is
  needed.

## Resolved, no change needed
- Anonymous `GET /D1/Platform/Destiny/2/Account/{id}/Items/` keeps listing vault
  items. This matches `accountservice/apidocs/openapi.json` (`security: []`).
- RPCN ticket purpose binding: dropped. Account linking already checks its
  challenge cookie.

## Still open: needs RE, native evidence or a decision

### 4. Tower and mission-room entity IDs are never freed
- `allocateWorldEntities` (`v2/internal/bap/tower_shared_state.go`) only ORs bits
  into the allocation mask. `mission_group_admission.go` does the same.
- Every guest join takes 100 IDs from pool 0, which has 4096. A long-lived shared
  Tower room exhausts it after roughly 40 joins, and every later join fails.
- Host-migration recovery reassigns unowned bits to the host instead of freeing
  them.
- No native "free" message has been identified. Purge (client 0x1a, server 0x18)
  semantics are only partly reverse-engineered (`notes/bubble-transitions.md`,
  `notes/client-world-architecture-static-re.md`).
- Needed:
  - RE of when the client treats an entity slot as reusable. Candidates: after
    an acknowledged purge, or after recovery.
  - Captures of retail join/leave churn.
  - A native multi-client churn trial before changing allocation.
  - Then a join/leave churn regression test.

### 5. Legacy Moon/Mars/Venus survey entries and playable hash
- `builtinActivityDefinitions` still defines `moonDarkBeyondActivity`,
  `venusIshtarActivity` and `marsExclusionZoneActivity`.
  `registerMainStoryActivities` silently overwrites them.
- The `kind == "moon"/"mars"/"venus"` selection flags and the legacy
  `newDestinationStartup` catalog switch are unreachable in production.
- About 16 captured-frame startup tests still use them as fixtures:
  - `useBuiltinDestinationSurveyForTest`;
  - `cinematicStoryTrial`, which relies on the legacy Moon fallback when its
    adapter has no `Startup`;
  - `TestConfiguredDestinationStartupMatchesLegacyMoonRecords`.
- Porting them to configured profiles exposed a **retail-parity question**:
  - The legacy Moon playable goal uses `InitialSpawnHash` `0x87875158`, which
    matches the June 16 capture.
  - Dark Beyond's configured `Startup.Playable.Hash` is `EmptyDefinitionHash`
    (`v2/internal/bap/dark_beyond.go`).
  - With the configured profile, `TestScriptedDestinationCapturedCinematicToPlayable`
    stalls at frame 323 in GoalPhase 2.
  - Check the Mars and Venus profiles the same way.
- Needed:
  - Decide the correct playable hash, from captures or a native trial.
  - Then port the tests to configured profiles.
  - Delete the legacy entries, flags and constructor.
  - Make `registerMainStoryActivities` reject duplicate keys, as
    `registerInstalledStrike` does.

### 6. Fireteam Crota's End: respawns swallowed with no checkpoint to arm
- `checkpointSession.respawn` (`v2/internal/bap/checkpoint_session.go`) consumes
  every respawn while script state `checkpointRequired` is true.
- The bridge totem wipe (`game/scripts/crotas_end.js`) sets that flag. Checkpoints
  only arm for a solo roster (`checkpointAdmittedRoster`, `crotas_end.go`), so a
  fireteam wipe leaves players unable to respawn.
- Shadow Call has the same pattern (`shadow_call.js`).
- Depends on the unrecovered retail party-wipe policy (`notes/private-server.md`:
  "group wipes remain separate").
- Minimum safe change, for review: consume only when a checkpoint is armed or
  pending, and otherwise let the encounter stay visibly interrupted.

### 7. Should the self-contained `offlineaudit` regression tests run in CI?
- These two run against tracked hardware fixtures only, yet sit behind the build
  tag, so CI never runs them:
  - `v2/internal/bap/offline_player_monitor_test.go`;
  - `v2/internal/bap/offline_activity_incident_test.go`.
- The documented policy (`progress_logs/2026-09-29-replay-parity-completion.md`)
  keeps hardware payload comparisons opt-in.
- Options:
  - Untag these two.
  - Add a CI job that runs `go test -tags offlineaudit` for the subset that needs
    no environment variables.
  - Leave as is.
- The tagged suite as a whole cannot pass unattended, because a missing
  environment variable sometimes fails and sometimes skips a test. Make missing
  inputs consistently `t.Skip`.

### 8. STUN admission can be exhausted by one host
- `v2/internal/stun/session_limits.go`, `server.go` (Init handling).
- A session and its P-224 key are allocated per Init before any cookie round
  trip.
- The limits are 32 per exact `ip:port`, 1024 globally and 64 handshakes/s
  globally. One host rotating source ports keeps the table full, and rejected
  Inits leave no log or metric.
- Suggested change:
  - Cap per source IP rather than per `ip:port`.
  - Rate-limit per IP.
  - Add a rejected-admission metric.
  - Possibly use a stateless HMAC cookie before allocating the session.
- Validate that the native client's Init/cookie flow still works.

### 9. bdDTLS data has no replay window
- `v2/internal/stun/server.go` data receive path and
  `internal/stunwire/bddtls.go`.
- Packets are MAC-checked, but the receive sequence (`packet[4:8]`) is never
  tracked. A replayed `ConnectClosed` or `ConnectRequest` is accepted.
- Before choosing strictness, check whether the native receive path (`00b5xxxx`)
  keeps a sliding window.
- Then add a highest-seen sequence plus a bitmap window per session, reset on
  rekey.

### 10. Actor-cohort proof resets during transient readiness gaps
- `v2/internal/bap/authored_strike_actor_cohort.go` (`actorCohortState`,
  `reconcileActorCohortScopes`) and `authored_strike_input.go`
  (`invalidateActorCohortProofs`, `terminalReady`).
- A role-1 input that arrives while the server is not `terminalReady` wipes the
  collected cohort proof. Examples: `MissionPublishing` is set, or a scene load
  is pending.
- The already-recorded terminal receipts are durable, so those kills can never
  count again. This is a possible soft-lock, for example Gate Lord's transfer
  gates.
- The current reset matches the documented rule "exactly one eligible
  authoritative group" (`notes/static-encounter-reconstruction.md`), so this
  needs a decision. One option: separate identity/ownership admission from
  transient server readiness, either by deferring occurrences or by resetting
  only on a true epoch change.
- Regression to add: kill gate 1, then a pending publication, then C06, then
  kill gates 2 to 6; the cohort must complete.

### 11. `Store.EquipItem` / `Store.MoveItem` are test-only
- Their only production caller (the unscoped debugapi path) was removed.
- `MoveItem` still accepts any container and does not maintain
  `character_equipment` invariants.
- Rewrite the db and bap tests that use them to go through `APIMutate`
  (`EquipItem` / `TransferItem`), then delete them. Alternatively, make them
  enforce the same invariants.

## Broader backlog (not part of this hand-off)
The structural items in [findings.md](findings.md) remain:
- the ~10k lines of replayed literal effect tables (`story_effect_commands.go`,
  `guardian_effect_commands.go`, `devils_lair_*_commands.go`);
- per-mission cohort, fixed-actor and lifetime tables;
- the typed snapshot envelope.

Treat them as separate projects.
