# Persistent quest objectives

`db.Store.ApplyQuestProgress` is the generic, transactional objective-progress
entry point for trusted gameplay handlers and the local debug API. It is not
specific to Spinmetal, Arc kills, or a particular runtime key. The generated
investment catalog contains **744 numeric quest/bounty definitions**, joined
from the public item/objective manifest to the v1.24 active compact-item table.

## State and mutation rules

- State belongs to one character-owned, active runtime quest/bounty item.
  The item, account ownership and selected reference must agree.
- Public objective hashes identify updates. The item's ordered definition
  maps them to the eight positional `80801732.root.6` wire slots.
- `set` changes the specified counters; `increment` adds to them. Unspecified
  objectives stay unchanged. Values must be nonnegative int32; addition uses
  int64 and clamps to each objective's positive completion target.
- An uninitialized legacy quest requires an explicit `set` of **every** defined
  objective. Captured client progress is not silently imported or assumed zero.
  A new acquisition handler should supply its known starting snapshot.
- Counters, definition snapshot, revision, timestamp and the event receipt
  commit in one SQLite transaction. Repeating the same per-item `event_id`
  with the same request does not apply it twice and returns the current state.
  Reusing it for different contents fails. `expected_revision` optionally
  protects an absolute update from a stale writer.
- Deleting an item cascades to progress/receipts. Changing its character,
  kind or public hash clears incompatible state. Replacing its selected slot
  makes the old instance inactive; old progress cannot restore that membership.
- Definition changes require an explicit migration rather than silently
  reinterpreting existing counters in a different order.

`objectives_complete` means **all saved counters reached their targets**.
It is not a persisted claim, questline completion, reward receipt or permission
to turn in an item. Quest transitions/rewards remain separate transactions;
see `notes/quest-completion.md`. The harvest incident's eligibility/rare-drop
policy also remains separate. This change does not interpret every Spinmetal
harvest as a Zeptocyte Core award or every kill as an eligible ability kill.

## Projection and delivery

`ProjectPersistedQuestProgress` overlays active managed quest rows and selected
references during inventory projection and at the main-session resource send
boundary. This covers login, activity-launch fixtures and later captured
catch-up packets: they cannot replace saved counters with captured values or
replace a managed quest's selected slot. Unrelated runtime item fields are
preserved. Sparse counter deltas are applied after the item fields. No client
or emulator patch is involved.

`quest_progress_sync` dispatch only reads persisted state. Persistence happens
once before dispatch, so multiple sessions cannot multiply a credit. Failed
live delivery does not roll back the write; the API reports `persisted:true`
and `delivery_error`. A retry with the same event ID resends current state,
and the next login restores it. Main-session projections and queue insertion
are serialized; activity or other-character sessions do not receive the sync.
SQLite uses one configured connection so connection-local foreign-key pragmas
and serialized write transactions apply consistently.

Only initialized, DB-managed quest instances receive this overlay. Unmanaged
capture-only inventory remains legacy state. The older Essential Elements
`quest_objective_probe` remains a transient diagnostic for unmanaged instances;
it rejects a quest with persistent progress instead of silently appearing to
change counters that the DB overlay would immediately restore.

## API and reusable commands

`GET /debug/quests/progress?character_id=<id>` returns saved active progress
and objective definitions for the character's supported DB quest/bounty items.
`POST /debug/quests/progress` accepts:

```json
{
  "character_id": "titan-light8",
  "runtime_key_hex": "<current runtime item key>",
  "event_id": "unique-gameplay-event-id",
  "mode": "increment",
  "objectives": [{"objective_hash": 2634200877, "value": 1}]
}
```

Use `tools/quest_progress.py` to read state or submit a checked-in file. It
prints a mutation without sending unless `--send` is supplied. Always reuse
an event ID for retries of one award, and use a new ID for a different award.
The old counter-probe specs use a different, diagnostic-only format.

```sh
python3 tools/quest_progress.py --character titan-light8 \
  --base-url http://192.168.1.196:8080 --output .d1/runlogs/<run>/quests.json

python3 tools/quest_progress.py \
  tools/input_examples/quests/essential_elements_arc_persist.json \
  --character titan-light8 --runtime-key <current-key> \
  --event-id test-baseline-1 --base-url http://192.168.1.196:8080 \
  --output .d1/runlogs/<run>/saved.json --send
```

`essential_elements_arc_credit.json` supplies a one-objective increment;
`eliksni_hunting_persist.json` demonstrates a different definition and target.
Gameplay code should call `ApplyQuestProgress` with a validated event, then
request a sync; it should not route an unvalidated client incident directly
to this trusted mutation interface.

## Catalog provenance and validation

`tools/generate_quest_objectives.py` reads a public SQLite manifest and the
extracted `80a5f241` compact-item table. Output is
`v2/internal/investment/quest_objectives.json`, embedded in the server. It
contains input SHA256 values, raw/public item mappings, names, ordered hashes
and targets. It includes item types 4/12 with one to eight distinct objectives
and positive int32 targets. Items without numeric targets are not guessed.
No game binaries, Ghidra data or live emulator memory are required at runtime.

Tests cover multiple quests/bounties and a seven-objective quest, positional
ordering, partial updates, clamping, invalid hashes/ownership, revision
conflicts, concurrent duplicate delivery, deletion/identity changes, database
reopening, offline/failed delivery and stale captured resource projection.

Live headless RPCS3 verification on September 12 restored Essential Elements
from 9/10 to its saved Completed state and Slay Enemies from 23/50 to its saved
24/50 after restarting **both** server and emulator against the same database.
No progress write was sent during the second login. A retried increment then
returned `applied:false` with unchanged value/revision. Durable evidence:
`captures/rpcs3/analysis/20260912-quest-persistence/trial.json` and accompanying
screenshots; history in `progress_logs/2026-09-12-quest-progress-persistence.md`.

September12 definition follow-up: ordered successors and advertised reward
metadata are now extracted in `notes/quest-definition-rules.md` (96 active
chains/510 steps). Generic advancement need not hard-code those links. Trigger
eligibility and the atomic replacement/claim/reward transaction remain separate
from this objective-counter persistence layer.
