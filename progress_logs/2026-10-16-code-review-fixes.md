# October 16, 2026 — whole-codebase review and fixes

A static review covered every tracked Go file under `v2/` and `internal/`
(about 137k implementation and 165k test lines) as of commit `8da295bf`. The
review ran as 28 file-chunk reviews plus one cross-cutting pass covering Go↔JS
snapshot keys and event names, registration, and duplication. The consolidated findings, with
file:line evidence at that commit, are in
[code-review-2026-10-16/findings.md](code-review-2026-10-16/findings.md).
Untracked `.go` snapshots under `captures/*/analysis/` were not reviewed. Those
copies also break a local `go test ./...` (`go list` errors on their internal
imports). CI is unaffected because they are untracked.

Each fix was traced through `notes/` and the relevant progress logs before
changing it. Unless noted, each fix has a behavior test that was confirmed to
fail against the original code.

## Fixed

- **Seeded equipment had no slot rows.** `seedDefault` granted `container =
  equipped` items without `character_equipment` rows. Subclass XP mirroring,
  equipment quest conditions and slot-occupancy checks ignored them on the
  `tower-solo-gold` research seed. A shared `recordEquippedItemTx` now writes
  them. Migration `equipped-container-slot-rows` backfills unambiguous
  container-only slots and leaves buckets with several equipped items alone.
- **Carry recovery never fired for Last Rites and Lost to Light.** Their scripts
  listened for `strike.carry.required.dead`, which Go never emits. They now use
  the documented `strike.carry.batch-complete`.
- **Self-deadlock in public compact pages.** `sendPublicPeerResources` deferred
  its live-compact unlocks inside a loop, then continued to the next
  same-account peer. The per-peer body is now `sendPublicPeerResource`.
- **Guardian input closed the connection.** The Guardian selected-account handler
  returned `errStoryStreamPending` as a frame error. It now defers the input like
  `handleGeneratedStory`.
- **Ghost interaction reports.** Dark Within accepted 2934/2805 by tag and length
  only, with no owner check. Its constant event ID let an early report consume
  the in-phase identity. The new typed `DecodeGhostInteractionReport` is shared
  by Dark Within, Warmind and Restoration. Warmind and Restoration event IDs are
  unchanged.
- **Nondeterministic sensor order.** Global sensor definitions were appended in
  map order. A shared `sortedStorySensorKeys` now orders them and replaces two
  copied comparators.
- **`writeMessages` rollback after commit.** A post-write observer failure no
  longer rolls back receipts that were already committed. There is no dedicated
  test: the path needs a membership row that the preceding prepare step accepts
  and the observer then rejects.
- **Teardown wait.** `enqueueSelectedAccountResponsesAndWait` now returns on
  connection teardown, like `enqueueBatchAndWait`.
- **Request-scoped timers.** Mission deadline timers and the results countdown
  no longer inherit the cancellation of whichever participant's request armed
  them. Retirement, generation, required-stream and primary-owner checks already
  bound them.
  - `TestMissionResultsCountdownStopsWithOwnedSession` had encoded the old
    behaviour in its "canceled" case. That case is replaced by
    `TestMissionResultsCountdownOutlivesSchedulingRequest`.
  - The Fallen S.A.B.E.R. native-owner fixture test had relied on that
    cancellation to suppress a live, overdue download deadline. It now disables
    its adapter's `Schedule` hook explicitly.
- **Room counters mutated in place.** Mission-room admission mutated shared
  counter pointers that published deltas still alias. It is now copy-on-write,
  like departure and retirement. A `-race` run of the group and admission tests
  passed. There is no dedicated test.
- **C15 nil core.** The authority preflight re-read `selectedCore` after an
  unlocked gap without a nil check. It now matches the later re-read site.
- **Mission script rebind.** A failed rebind left a partial handler table, so
  later events were committed without running. `Dispatch` now rebinds first, or
  refuses the event.
- **Account import currency count.** Currencies kept at an existing local
  balance (`DO NOTHING`) were still counted as imported. They are now reported as
  a warning. No merge rule (sum, cap or replace) is established.
- **Bungie relink error.** Relinking a second Bungie identity surfaced a raw
  UNIQUE error. It is now a clear refusal; one Bungie link per account is the
  documented policy.
- **Orphaned instance on depart failure.** `selectMissionInstance` left the
  session on a retired instance, with an orphaned runtime, when
  `DepartGameParticipant` failed. It now finishes the switch and returns the
  error. There is no dedicated test.
- **Identity lookup fallback.** Without the shared Tower, a lookup batch was
  answered with one key, and 5- or 6-entry batches were rejected. The parser is
  now shared, and every entry gets a key.
- **Last Rites Lens constructor.** Scene commands are first-wins, so the generic
  defaults shadowed the Husk carry/deposit setup. The Husk commands now come
  first. A probe of the whole bap suite for conflicting duplicate constructor
  commands found no other case.
- **Smaller fixes.**
  - `patrolOfferCommands` is now nil-safe for a retired primary core.
  - `bindStoryWorld` no longer binds an expired checkpoint auxiliary twice.
  - Collectible claim replay keys now include the reporting character, since
    serials are per producer.
- **Quest combat aliases.** Quest combat facts (loot allocation and acquisition)
  are now decided once per native occurrence, as Dvalin drops already were. A
  second stream reporting the same kill gets an empty decision.
- **Retired debug surface removed.** `notes` already say `/debug/` is disabled
  in every mode. The removed code is:
  - `ServeHTTP` and the health, sessions, accounts and Rahool decrypt operations;
  - the unscoped equip/move branches;
  - `Dispatcher.Sessions`;
  - the bap Rahool marker.

  `ServeOperation` now requires account scope. The debugapi tests run through
  the production Sandbox path via `sandboxServer` and `serveSandbox`.
- **Logging.**
  - Per-frame BAP logs, unsigned-login request bodies and decoded SignOn fields
    are now at Debug level.
  - The always-true `LogBodies` option is gone.
  - `d1-v2-server` has `-log-level` (default `info`; it was forced to debug).
    Pass `-log-level debug` for the previous per-frame detail.
- **Tests.**
  - The bubble capture comparison no longer passes truncated output or panics on
    longer output.
  - The A Kell Rising duplicate-completion count is taken after the duplicates
    are sent.
  - The Wakening gate test fails if it checked no gate.
  - The RPCN tamper test isolates the signature check.
  - The Sepiks neutral globals are compared to the tracked native capture
    instead of a second server-generated copy.

## Duplication removed

- One `storyCommonRegistry` (`0x4786c0e0`, 48 per-mission aliases) and one
  `strikeCommonRegistry` (`0xf29221f5`, 6 aliases). Production literals now use
  `EmptyDefinitionHash`.
- `primarySensorCommand` replaces 8 identical wrappers.
- `deviceControllerMotion` and `objectDeviceMotion` replace 25 door/device
  helpers. Wrappers remain only where they carry mission-specific comments or
  fixed names.
- `activityInstance.ownerIdentity` and `ownerCharacterKey` replace 23 owner
  splits.
- Hangar Stakes, A Hero's Return, A Key Awaits and Speaker are now declarations
  of `singleFilmCinematic`. The differing fields stay explicit data: scene and
  film name, entry and film slice, map bubble, bubble count, result boundary,
  lifetime `Unknown02` and checksums. Awoken plays two films and is unchanged.
- `backpackGrant` replaces three identical `GrantItemInput` constructions.
- Mission XP bounds come from the definition through `game.Instance.Authorizes`
  instead of a per-kind switch.

## Not changed, with reasons

- **Tower and mission-room entity IDs are never freed.** About 40 joins exhaust
  pool 0 in a long-lived room. No native free message is recovered, and purge
  semantics are only partly reverse-engineered (`notes/bubble-transitions.md`,
  `notes/client-world-architecture-static-re.md`). This needs RE plus a native
  multi-client churn trial.
- **`Account/{id}/Items/` returns vault items without authentication.** The
  OpenAPI document declares this endpoint public. It is a policy decision.
- **Reward progression daily/weekly windows never reset.** These values reach
  the client, and no reset schedule or semantics are established.
- **Respawns are swallowed while `checkpointRequired` is set and no checkpoint
  can arm** (a fireteam Crota's End totem wipe). This depends on the unrecovered
  retail party-wipe policy.
- **Actor-cohort proof resets on a transient ineligible scope.** This matches
  the documented "exactly one eligible authoritative group" proof rule.
- **The `persistence.Retry` five-second budget includes the attempt itself.**
  This is documented in `notes/private-server.md` and tested. Long imports may
  need a separate budget.
- **Hardening for review.**
  - Bind RPCN tickets to a purpose; account linking already checks its
    challenge cookie.
  - Limit STUN admission per host.
  - Add a bdDTLS replay window.
- **The two self-contained `offlineaudit` regression tests stay behind the
  tag.** That is documented policy for hardware payload comparisons.
- **Not done: removing the legacy Moon/Mars/Venus survey entries and
  constructor.** They are unreachable in production but are the fixture for
  about 16 captured-frame startup tests. Porting those tests to the configured
  profiles exposed a retail-parity divergence:
  - The legacy playable goal hash is `InitialSpawnHash` (`0x87875158`), which
    matches the June 16 capture.
  - Dark Beyond's configured `Startup` uses `EmptyDefinitionHash`.
  - The captured test then stalls in GoalPhase 2 at frame 323.

  This needs a decision on the correct hash, so the change was reverted.
- **Store.EquipItem and MoveItem remain.** Only tests use them now.

## Validation

All checks ran on this tree:

- `gofmt` on every tracked Go file.
- `git diff --check`.
- Pinned `staticcheck@v0.8.1` over all tracked packages, and again with
  `-tags offlineaudit` for `v2/internal/bap`.
- `go vet -tags offlineaudit ./v2/internal/bap`.
- `go test` over `./v2/... ./internal/... ./tools/...`: 31 packages pass on
  SQLite, and again with `D1_TEST_POSTGRES` against a local PostgreSQL 17
  cluster.

No emulator or native validation was run. The deadline-context, ghost-report
ownership, carry-recovery and logging changes affect live behavior and should
get a native trial before they are relied on.

## 2026-10-16 follow-up: legacy combat receipts and device polarity

Review of `0bf6494d` found that pre-upgrade combat event receipts lacked the
new occurrence identity. Replaying an old kill under a different event ID
could evaluate it again, even after replaying its original receipt. Added a
startup migration that copies saved requests and decisions into occurrence
receipts in bounded batches. Existing occurrence decisions remain untouched;
requests lacking native lifetime/source evidence keep only their original
event identity. No quest eligibility or reward allocation runs in this repair.

The upgrade regression failed before the fix for both DROP and EMPTY. It now
verifies alias-first replay after reopening, preserves the original result and
allocations, and checks that acquiring a quest after an EMPTY kill cannot turn
that old kill into a drop. Updated the equipment migration fixture to remove
all subsequent migration history when simulating its older database version.

Shared device helpers now describe numeric targets rather than universal
open/closed polarity. The S.A.B.E.R. shore hatch retracts at target 0; other
devices can open at 1. This changes names/comments only, with identical output.

Validation: full DB package tests passed on SQLite and an isolated local
PostgreSQL 17 cluster; full BAP package tests passed. Pinned staticcheck v0.8.1
passed for both packages, with gofmt and `git diff --check` clean. No RPCS3 run
was needed for this migration and terminology correction.
