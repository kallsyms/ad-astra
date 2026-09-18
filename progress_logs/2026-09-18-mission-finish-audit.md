# Mission finish audit and unresolved quest handling — 2026-09-18

Read-only reference source:
`captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl`.
Used strict S05 record framing from `tools/analyze_story_sensors.py` and existing
mission completion evidence in
`progress_logs/mission-completion-20260917-evidence/retail-completion.json`.
No new binary RE, emulator control, profile mutation or bulk extraction.

## Final effects and ordinary award path

The current selected effects include Restoration5138/1108,5141/161,5323/82;
results preparation5352/147,68,42,5358/63,5371/29; and presentation5478/107.
The hardware progression test reaches completion only at5315, after Riksis5133
and the last supporting group. The final script does not accept a client
completion command; it requires the named squads' witnessed active/clear state.

Warmind includes the array activation/control set60627/49,60632/350,60638/143,
60654/114,60661/100,60664/1166; destruction acknowledgment60748/94 and objective/
player closure60751/1037; results preparation60774/147,68,42,60778/63,60792/372,
60822/29,60833/29; and presentation60901/107. Native60744 is the accepted array
state1 destruction report;60752 is already acknowledged state2 and is rejected.
No additional essential final closure row was established by this bounded scan.
Recurring family12 movement records and generated families15/17 are not grounds
for copying all final traffic. This is static coverage, not live completion proof.

Observed policies still agree: Restoration history42, activity163/status2,
1800 mission XP and Scoutmail/Calcutta-LR1; Warmind history44, activity167/status4,
3700 mission XP and Gatewatch Type3/Marshal-A1. Quest advancement adds500 only
for the owned eligible step, independently from mission XP. Item delivery uses
the package bucket layout after Continue, preserving committed reward identities.

## Concrete error and bounded fix

Before this change, `mission_completion.go` committed `mission-complete`, then
returned every quest error before publishing results/countdown. An owned98b7
without a quest_progress row triggers `ErrMissionQuestBaseline` at
`db/mission_quests.go:175`; the DB helper correctly refuses to invent its other
objective. The unintended consequence was a completed mission stuck before
results. Warmind owner independently confirmed live L already has explicit
values[1,0,0,0,0,0,0,0], so this is not an explanation of L's private entry issue.

The adapter now catches only that typed baseline error, logs it and continues
mission completion. No quest state or success receipt is fabricated. All other
errors retain their previous behavior. A test confirms ordinary mission XP,
pending items, countdown scheduling and Continue, then supplies a trusted full
baseline and retries completion twice after delivery: exactly one98b8 successor
and one separate500XP claim, without replaying mission XP or restaging loot.

## Remaining recovery limits (not changed)

`activity.go:68` creates a random instance on a new launch.
`mission_delivery.go:34` recovers pending loot from old receipts but does not
reconcile their quests. The only production call to ApplyMissionQuestProgress
is the live completion helper. An interrupted/abandoned quest decision therefore
needs an explicit owned completion retry; reconnect alone does not recover it.
A generic late scan must not silently credit a quest acquired after the mission.

The completion countdown is also a one-shot in-memory timer. Its callback logs
Dispatch errors while leaving resultsScheduled true. If the event fails to
persist, subsequent ordinary drains have no results command to retry, and the
timer is not rearmed. A failure after Dispatch succeeds is different: its
persisted results command remains in the outbox for delivery retry. This narrow
baseline patch deliberately does not alter the timer policy.

Validation: focused completion tests and full
`go test ./v2/internal/bap ./v2/internal/db` passed.
