# Retail Restoration and Warmind completion audit, 2026-09-17

Source: `captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl`
and its neighboring human `LOG`. The compact scalar evidence and source SHA256
are in `retail-completion.json`. No packet secrets, binary assets or private
account material are included. This was read-only capture/schema analysis,
without an emulator or server run.

## Separate mission and quest awards

| Mission | Native activity / level | Mission hash | Completion history | Observed mission XP | Pending rewards |
| --- | --- | --- | --- | --- | --- |
| Restoration | 163 / 2 | 3120351939 | 42 | 1800 | Scoutmail `80cf`, Calcutta-LR1 `87e7` |
| The Warmind | 167 / 4 | 3120351937 | 44 | 3700 | Gatewatch Type 3 `80e2`, Marshal-A1 `87ea` |

Restoration selected slot3 moves `[850,2850,2850]` at5313 to
`[1350,3350,3350]` at5332 while replacing quest step `98b5` with `98b6`.
Frame5341 separately adds1800, reaching `[3150,5150,5150]`, stages its two
rewards, and marks history42 true. Slot5 mirrors both increments.

Warmind's final combat subclass update60615 has `[15480,12270,12270]`.
Quest replacement60760 changes this to `[15980,12770,12770]`, exactly+500.
Mission reward60772 then changes it to `[19680,16470,16470]`, separately+3700.
The two selected XP slots mirror60760 and60772. Thus3700 excludes both the
preceding quest500 and combat through the last kill60609. It is a suitable
explicit capture-matching mission grant; the composition of any internal bonus
and the general difficulty/level scaling formula remain unknown. The previous
1800 Warmind policy was a historical-guide fallback, not this retail result.

The observed equipment pairs are fixed preservation choices, not a recovered
loot RNG policy. Scoutmail and Gatewatch Type3 use arms bucket3551918588;
Calcutta-LR1 uses special bucket2465295065; Marshal-A1 uses primary1498876634.
Resolve item definitions rather than inheriting Dark Within's chest/primary
pair. The current `mission_delivery.go` already uses generic inventory layouts;
older notes describing primary/chest-only delivery are stale.

## Completion, countdown, results and Continue

Family16 index3 under key4786c0e0, schema808008a3, has the same fully decoded
407-bit transitions in both missions:

| Mission | Objective finished, root0=3 | Countdown, root0=6 | Results, root0=7 | Reward tiles |
| --- | --- | --- | --- | --- |
| Restoration | 5141 | 5352 | 5478 | 5382 |
| Warmind | 60638 | 60774 | 60901 | 60792 |

Each controller record includes its two-bit record mode. Reward-tile records
are family15/schema808008d0,2658bits, and fully decode after that prefix.
Combat can continue after the initial controller3 transition: Restoration's
last kill is5310, while its control transition is5141. Final incident totals
are22kills/7precision/0deaths for Restoration and63/6/2 for Warmind, with exact
envelope deduplication per connection. The Warmind totals match the human LOG.

`808017b9.root.3` in selected activity state matches the authored mission
level: Restoration2, Dark Within3, Warmind4. Do not call that scalar a
standalone completion status. The actual family16 controller transition and
mission evidence establish completion. Selected completion state uses native
activity163/167, not the public mission hash.

Restoration pending slots163/164 appear at5341; Continue request0068 at5707
is followed by5713 moving the same item identities to55/103 and clearing
163/164. Warmind pending slots163/164 appear at60772; Continue61413 is
followed by61417 moving the same identities to57/98 and clearing163/164,
38.339ms later. Summary requests00cd at5659/61367 do not deliver items.
Restoration5713 has an unresolved198-bit tail in the full selected decoder;
the earlier membership prefix is fully decoded and proves the transfer.

Restoration5341 sets history42 true and527 false. Warmind60772 sets44,456,457
true and535 false. Only42/44 are joined to mission completion definitions in
this audit; copying the other flags as arbitrary mission rewards is unjustified.

## Owned quest progress

The package-checked ordered successors agree with capture replacements:

| Owned step | Objective hashes / selectors | Successor | Captured replacement |
| --- | --- | --- | --- |
| `98b5` Restoration, hash823930634 | 726714903 /871 | `98b6` Talk to Zavala,3931214577 | 5332 |
| `98b7` Secrets of the Fallen,583722351 | 2024917207 /873;2024917204 /874 | `98b8` Talk to Zavala,3931214578 | 60760 |

Both belong to parent447067225, Nothing Left but the Fall. The first Secrets
counter changes to1 at Dark Within completion51399; the second remains0.
Warmind subsequently retires that step. Its two objectives are joint
requirements: a Warmind-only event must not fabricate Dark Within credit.
The separate500XP accompanies each observed step replacement. Item display
declarations list Experience0 and, for Secrets, Armor Upgrade0; those zero
values cannot be interpreted as an unconditional extra equipment grant.
Do not grant500 or create a successor when the matching quest is absent, already
claimed or belongs to another character. Do not complete the parent quest at
these intermediate steps.

## Existing APIs and integration boundaries

`Store.ApplyActivityAward` owns immutable mission receipts, XP, items and
native history in one transaction. For `mission-complete` it resolves the
stored instance's activity policy and replaces supplied slot3/5 amounts with
that policy. Update the mission policy itself to use newly established retail
XP; adding a second caller-side XP grant would be wrong. Pending item receipts
and `DeliverActivityAward` preserve identity and defer usable inventory until
Continue. Retries must project the persisted receipt.

`Store.ApplyQuestProgress` preserves positional numeric counters and event
receipts. `QuestChainStepByKind` supplies package-checked successors.
`ClaimQuestReward` supplies a transaction pattern and once-per-character-step
`quest_reward_claims`, including protection against imported completed parent
quests. Its current executable policy registry covers Marks and specific
vendor rewards, not these two500XP story transitions. These steps require an
explicit mission-triggered policy/integration; do not route them through an
unrelated vendor or Marks policy or auto-complete all objectives.

Validation used the existing strict resource parser, selected schema decoder,
item decoder and story sensor framing. All cited completion/controller/reward
records consume their exact meaningful bit lengths; known trailing padding is
zero. The generated evidence intentionally omits unparsed selected tail data.
