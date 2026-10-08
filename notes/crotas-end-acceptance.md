# Crota remaining acceptance matrix

Snapshot: October8,2026, after the production Director Resume and synthetic low-health terminal-path acceptance.
This is a test plan; accepted subsets are identified below. Current evidence and native
contracts remain in [Crota](crotas-end.md) and [rewards](crotas-end-rewards.md).

Use the built revision containing each feature, record its hash and activity
instance, and validate PID/ELF/player ownership after each load or death. Runtime
enemy health, encounter state and completion writes cannot establish a pass.
Player travel/combat assists must be disclosed. Stop vitality refresh **and
restore ordinary player limits** before measuring healing or lethal effects;
merely stopping refresh can leave enlarged vitality. Do not treat HUD bars as
authoritative: correlate read-only vitality, native feedback and actual outcomes.

## Accepted terminal path

The user narrowed the remaining finish criterion to confidence in Crota death
and reward delivery, explicitly authorizing a one-shot health precondition.
That check passed: two native body remaining fields were lowered to1%, then
ordinary shield gunfire and a real Sword hit produced Crota's terminal report.
The server committed Finale loot (Swordbreaker and two Radiant Shards), normal
weekly credit, completion history106 and checkpoint clearing. Results and
ordinary return to orbit worked; Swordbreaker appeared in the native inventory.
Inventory, receipts and weekly claims were identical after orbit, with no
duplicate grant. See `captures/rpcs3/analysis/20261007-crota-review/crota-terminal-acceptance.json`.

This is not a full-health raid clear. Results display0kills despite18stored
kills, and their reward tiles are empty because encounter loot uses separate
inventory delivery. These presentation gaps and the broader checks below are
retained follow-up work, not claimed passes.

## Further trial order

1. Normal Finale: healing comparison, shield/sword cycle, actual kill, rewards,
   results and orbit. Use the current trial; do not replay Council solely for
   these checks. A fixture-started Finale is encounter acceptance, not a full run.
2. Separate timed-enrage trial: Oversoul destruction, replacement and an
   unassisted expiry. A successful kill trial cannot also prove its lethal wipe.
3. Three isolated ordinary Director launches: fresh, saved Resume, explicit
   Restart. These test transport and admission without another raid clear.
4. Optional chest trials at Abyss and Hall; then Hard-specific encounters.

## Normal Finale

| Check | Smallest valid sequence and evidence |
| --- | --- |
| Presence and Chalice healing | Start the crystal normally. With ordinary player vitality, take limited real damage without Chalice, retreat behind cover, and measure no ordinary regeneration. Follow `crotas_end_finale_chalice_approach.json`, collect with Square, observe the native buff, then compare recovery under cover. Exclude gear/ability healing. Pickup already passed; healing did not because vitality assistance was active. Chalice entity8108e412 and `cbf226c5/o_health_chalice` identify the object; `ho_no_regen` is the Presence holder. |
| Shield break, kneel and sword body damage | Use `crotas_end_finale_crystal_approach.json` and the measured `crotas_end_finale_upper_platform.json`. Kill a real Swordbearer, pick up its relic and deplete Crota's shield with ordinary attacks. Record bound actor10, full owner/resource handles, family2 body8/shield9, visible kneel and native body change after actual sword swings. A real Thunderlord burst depleted native shield to zero, followed by recovery; see `captures/rpcs3/analysis/20261007-crota-review/crota-native-shield-break.json`. A subsequent real sword hit reduced native body1→0.925545, with shield recovery and persisted body code13; see `captures/rpcs3/analysis/20261007-crota-review/crota-sword-body-damage.json`. One PS3 light/light/heavy combo also produced three native body steps1→0.925545→0.851091→0.720795 before shield recovery; see `captures/rpcs3/analysis/20261007-crota-review/crota-light-light-heavy-combo.json`. Cumulative body damage across separate cycles is also accepted; see `captures/rpcs3/analysis/20261007-crota-review/crota-repeated-body-cycles.json`. Final death/rewards passed in the separately labeled1% body trial above. Observe recovery and a second cycle to exclude a permanently vulnerable boss. |
| Final death and cleanup | Continue actual sword cycles until terminal C12 combatant91f04fce is admitted. Require one boss, `mission_complete`, actor10 retired, Presence/Chalice/Oversoul retired, and no old cohort respawn. Zero vitality, disappearance or quota exhaustion alone is insufficient. |
| Reward and results transport | Snapshot inventory and weekly claims before the kill; inspect the immutable Finale award, stored items and projected inventory afterward. Separately inspect the mission completion receipt, normal completion history, cleared durable checkpoint, native results/countdown and return to orbit. Current shared completion policy schedules results30seconds after its durable receipt. Verify the client can launch again. Reload inventory/reconnect and confirm the same keys/quantities, without a second reward roll. |
| Deferred reward presentation | Use a separate disposable full-inventory fixture only if native overflow acceptance is needed. Earn the reward normally, confirm retained pending bundle, free sufficient capacity through ordinary inventory actions, and confirm one delivery. Existing tests already cover transactions, races, retries and capacity; no extra raid clears are needed to repeat those static checks. |

The original [January guide](https://www.bungie.net/en/Forums/Post/91730331)
supports the shield/sword distinction, timed Oversoul and crystal timing.
The [February guide](https://destinytracker.com/guides/13/crotas-end-guide)
supports the healing comparison. Exact damage-window duration remains a native
measurement, not an assumed five-second stopwatch requirement.

## Oversoul

Timed enrage provides the currently testable solo trigger: keep the attempt
active through the twelve-minute crystal-anchored deadline. Solo player death
already resets the encounter and intentionally does not supply a death-triggered
Oversoul trial. A genuine multi-player death-trigger trial requires shared raid
admission, which is absent.

Record `f8b8a075:4:3` live object/generation and its ten-second native timer,
`crota.oversoul.deadline`, screenshots and ordinary shots. Destroy an attack
before its deadline; its live-to-absent feedback must cancel the old impact.
During enrage, expect a fresh attack rather than overlapping copies. On a later
attack, stop attacks and observe expiry: `cbf226c5/ho_meteor_impact` attaches its
authored one-second delayed hit. To claim lethality, use ordinary vitality and
attribute the actual death to the damage source; unrelated enemies or chronology
alone do not prove it. Then verify automatic Finale retry clears the attack.
Visibility/expiry policy was observed in earlier trials, but assisted survival
did not establish damage, shootability or a successful cancellation.

## Optional chests

| Chest | Shortest route and required observations |
| --- | --- |
| Abyss | Enter/resume Abyss and read the persisted `abyssChest.candidate`. Start from a measured Abyss route, then navigate ordinarily to that room. The seven object origins in `raid-chests.json` are **not** safe player landings. Confirm exactly the chosen chest/door indication is present: chest controllers `f72adf7f:4:16..22`, doors9..15, entity8108e0db. Actual owned event1504 target8b4df551 at the selected origin must create the chest award. Reconnect preserves the candidate; a real wipe may choose the same or another candidate, so one repeated location is not a failure. |
| Hall | Resume/start Hall, use measured `crotas_end_hall_approach.json`, then cross its entry monitor normally. Kill both Shriekers and reach the chest room before the sixty-second deadline. Preserve `chestSaved`, then actually use entity8108e438/controller `d60047f1:4:3`; target8b4df550 and origin(-724.87665,817.83203,-1123.91602) distinguish use from door occupancy. No measured chest-room landing is currently supplied. Door preservation alone must not award loot. An expired-chest passage to Council already passed, so repeat that branch only after relevant changes. |

For each use, compare the weekly claim and awarded material inventory, then
re-enter normally and ensure no second weekly grant. Current policy gives one
shared Normal/Hard chest credit; a Hard interaction after a Normal claim should
remain locked out. Transaction/reset boundaries are already covered offline.
Native chest visibility, interaction and loot presentation remain unaccepted.
The [original chest guide](https://destinyraider.wordpress.com/crotas-end/chests/)
and [February walkthrough](https://destinytracker.com/guides/13/crotas-end-guide)
are behavior references; current room RNG and material amounts are reconstructed.

## Hard-specific checks

| Difference | Minimal targeted trial |
| --- | --- |
| Admission and difficulty | Select actual Hard node16, confirm requested activity1836893119 and appropriate native level/difficulty. Do not relabel a Normal fixture. |
| Bridge totems | Use `crotas_end_far_bank_west.json` only with verified ownership/scene. During earned far-bank defense, observe the periodic far-totem charge; ordinary occupancy of either far plate must suppress both, and leaving both must permit the wipe. No assists when asserting lethal damage. Current thirty-second cadence is reconstructed. |
| Council timing | Start Council normally from its authored spawn; compare the start timestamp, ninety-second song preparation and final thirty-second Liturgy. Normal's real lethal expiry and IrYut kill already passed, but that does not validate Hard's shorter deadline. |
| No Chalice, added enemies | In Hard Finale confirm no Chalice object, Presence remains, Swordbearer11 is accompanied by Gatekeeper37/entity81096217, and the Gatekeeper retires after the Swordbearer's accepted depletion. Kill both Boomers on one tower; the follow-up must be Wizard81096219 in squad31/32, not Normal Knight810964df. Repeat with a surviving Wizard to ensure no stacked cohort, then kill it and check the next eligible refill. Guides disagree between every pair and every other pair; present policy chooses each fully depleted pair, not a recovered retail counter. |
| Low-health enrage | Bring Crota low using actual sword damage. Observe actor10 generation, intermediate body samples, living body code1/2 and a subsequent newly reported positive shield sample. Confirm exactly one transition to enrage. Do not set health or assume code2 equals exact15%; it represents2/15. Shield recovery is a stand-up proxy. The [contemporary Hard guide](https://www.bungie.net/en/Forums/Post/94881102?page=0&path=1&sort=0) supports the approximate low-health trigger, not this reconstructed quantization. |
| Sustained enrage | Kill both actual Ogres27/29 and verify one fresh pair; leaving one alive must prevent replacement. Observe Oversoul replacement separately. Duplicate/reconnect/outbox behavior is already covered statically; do not spend repeated live trials reproducing each test. |
| Hard reward credit | On a fresh character/week, an actual Hard encounter completion should consume both available difficulty credits; Normal-first leaves only Hard credit. Verify the relevant stored claims and immutable decisions. No extra full clears solely to repeat the already tested ordering matrix. |

## Durable Director Resume/Restart

Follow the three-clone experiment in [the checkpoint contract](crotas-end.md#director-checkpoint-launch-contract-october-7).
Ordinary Director Resume5 has passed against an explicitly labeled offline fixture created through the owned admission/advance operations; see `captures/rpcs3/analysis/20261007-crota-review/director-finale-resume.json`. It loaded a playable Finale without granting rewards for skipped encounters. Fresh and explicit Restart remain pending.

Use a genuinely earned save, or explicitly label an offline fixture produced by
the same owned admission/advance operations. Raw history flags are insufficient.

- Fresh and explicit Restart must carry checkpoint-1 in ordinary BAP0006;
  Resume must carry its exact saved ordinal. Decode retained packets with
  `tools/decode_service_select.py`; do not infer intent from002a or old history.
- Resume must initialize the correct scene, lifetime and authored spawn, with
  a playable camera and no rewards for skipped encounters. Restart must clear
  that difficulty's save and enter the beginning. A socket replacement must
  retain the current attempt rather than applying another restart.
- An actual subsequent advance must update the durable save; final completion
  clears it. Tuesday expiry and stale/forged admissions are already offline
  behavior tests, so waiting for a real weekly boundary adds no useful evidence.

## Explicit limits

No static production defect was established by this bounded checklist review.
Several paragraphs in the main note retain older 'unverified' wording despite
later acceptance; use the latest dated evidence (Council cleanup, fixed Crota
binding, Sword/Chalice pickups, Ogre kills and real retry) instead of rerunning
them. The native terminal kill/reward path is accepted with synthetic low-health
preconditioning; a full-health fight clear remains unclaimed.

Shared raid admission, party-wide rewards, inter-player Chalice transfer,
death-triggered group Oversoul and group/no-revive recovery are outside the
current owner-only model. An isolated solo pass cannot certify these. Exotic,
cosmetic and Crux rewards and retail loot probabilities remain unimplemented or
unrecovered as documented in the reward note; no dynamic checklist can turn
the current reconstructed pool into retail parity.
