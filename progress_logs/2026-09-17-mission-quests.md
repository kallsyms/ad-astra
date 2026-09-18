# 2026-09-17: Owned mission quest progress and separate XP

Follow-up to the read-only evidence in
`progress_logs/mission-completion-20260917-evidence/`. Implemented new database
and BAP helpers, without editing the shared mission completion integration.

`Store.ApplyMissionQuestProgress(ctx, accountID, characterID, instanceID)`
requires both the owned game instance and its committed `mission-complete`
award receipt. Explicit bindings credit only one objective:

- Restoration: owned `98b5`, objective726714903.
- Dark Within: owned `98b7`, objective2024917207 (first counter).
- Warmind: owned `98b7`, objective2024917204 (second counter).

Secrets of the Fallen requires both persisted counters, in either mission
order. The helper does not infer the other objective from mission history.
A missing baseline for this multi-objective step returns the typed
`db.ErrMissionQuestBaseline` without a receipt or mutation. Initialize its
complete known starting counters through `ApplyQuestProgress` and retry;
never replace unknown imported progress with guessed zeroes. Restoration's
single objective can be set without an existing counter row because there is
no unrelated counter to preserve.

On completed step eligibility, one transaction removes the old owned quest,
grants its package-selected successor, initializes successor counters, awards
the separately observed500XP to progression slots3/5, updates character level,
and saves `quest_reward_claims` plus a per-mission processing receipt. The
receipt event is `mission-quest-progress` in the existing `activity_awards`
table; it does not modify the separate mission award. Decisions with no matching
owned quest are also recorded, preventing a retry from crediting a subsequently
acquired quest. Previously claimed steps and imported completed parent quests
award nothing. No parent completion, display-only Armor Upgrade or vendor
turn-in is fabricated.

The package successor API for these steps is
`investment.StoryQuestStepByRawKind`. The more general-looking
`QuestChainStepByKind` currently searches only executable reward-policy chains
and does **not** include these base-campaign steps. This corrects the earlier
integration suggestion in the completion evidence README. Existing key
generation, grant/reference allocation, progress rows, imported history and
quest claim tables are reused; no schema migration or broad reward refactor
was needed. XP and item replacement roll back together on failure.

`activityInstance.advanceMissionQuests(ctx, main)` verifies that `main` owns
this activity and selects its character before processing. It publishes
current DB-derived inventory/counters and uses the existing authoritative
retirement/tombstone path. A transport failure after commit retains the
durable result; retries project current state and re-send the retired key,
without granting another successor or500XP.

Root integration must call that helper after the mission award is committed,
including recovery paths before a pending-reward early return could bypass
quest handling. This commit supplies the helper but does not edit
`mission_completion.go`. A missing baseline is an explicit prerequisite error;
the caller can report that condition separately from the earned mission award.

Tests cover both mission orders and their AND requirement, separate500XP,
owned-only authorization, missing mission receipts, absent-step decisions,
reopen/retry, reacquired steps, imported completion guards, typed baseline
errors and recovery, successor initialization, late-overflow transaction
rollback and failed-delivery tombstone retries.

Validation passed: `go test ./v2/internal/db ./v2/internal/bap
./v2/internal/game`, followed by focused `TestMissionQuest` checks after the
final successor-validation and concurrent-retry additions. `gofmt` and
`git diff --check` passed. No live playthrough was performed for this helper.
