# Warmind pipe-room route encounters

Native trial X on October 3 validated these encounters through the current
generated path: actual first-room clear opened the door, monitor 49 activated
room02, its clears released the reinforcement, and actual upper-guard clears
permitted the terminal. The mission then completed all three defense waves,
Tap destruction, rewards and Continue. The capture frame references below are
policy provenance, not runtime payload sources. See
[X proof](../captures/rpcs3/analysis/20261003-native-warmind-x/proof.json).

The captured default private initial58400 activates pipe-room squads11/12.
Door58520 remains gated by the previously implemented named squad11 witnessed
raw4-to2 policy. Completing that first room alone does not populate the next
part of the route.

The additional route encounters now use these scoped, persisted mission rules:

| Input on owned primary during `infiltrate_skywatch` | Authored binding | Effect |
|---|---|---|
| Player-monitor fields[true,true,1,0], increasing sequence | `pm_fallen_piperoom_spawn02`,85639451:28:49 | Activate13/15 using native58536/80, once |
| Both room02 squads observed raw3 or4, then newer raw2, after the owned activation above | `sq_fallen_piperoom02a` (:1:13) and `sq_fallen_piperoom02b` (:1:15) | Activate `sq_fallen_piperoom_reinf01` (:1:16) using native58597/50, once |

These are capture-supported mission annotations, not recovered retail script
predicates. Monitor49's native positive report58532 precedes activation58536;
its exit58612 carries[false,false,0,0]. Both squads clear at58581 before
reinforcement58597. Squad15 reports3 then2 without a4 observation, so the
first-room door's stricter4-to2 witness is not copied to this encounter.
Monitor50 first enters at58611, after reinforcement is already activated; it
is deliberately not the initial reinforcement gate. No timer, number of kills,
or guessed player position participates.

Schema808005c3 contains AnyMatched, AllMatched, MatchedCount and an echo
of authority+08 (66 bits); the sensed envelope adds its presence bit and
sequence. Native00c13308 establishes the first three meanings by mask
intersection, equality and population count. AllMatched alone can be true
for an empty filter and does not establish presence.
Missing fields, absent sensed state, malformed/truncated framing, foreign
monitor/registry, wrong role/phase and zero sequence cannot activate these
encounters. Nonaction observations advance their sequence watermark. Activity
state stores activation, observations, clears and the reinforcement latch;
reopening or duplicated reports cannot repeat the commands. Later presence
clears an earlier cleared latch before the pair has completed.

Native58536 gives squad13 counts[1,1], Field5=1, and squad15 counts[2],
Field5=1. Native58597 gives squad16 counts[3,1], Field5=1. Their already-installed
AI binding is85639451:3:1. The exact native authority rows also retain their
captured selector/seed/routing fields; this change does not claim a generated
spawn policy or change initializer modes. Tier2 alternatives14/17/18 remain
outside the normal-difficulty policy.

Compact source evidence and static schema provenance:
[`warmind-pipe-encounters.json`](../progress_logs/mission-player-state-20260917-evidence/warmind-pipe-encounters.json).

## Native interruption acceptance (October 4)

The final review-repair candidate passed two actual enemy deaths and ordinary
respawns during unfinished room02. Three actual rifle kills earned the first
pipe-room door before interruption. Both room02 squads' cleanup raw 2 reports
remained inactive/uncleared, including newer reports after respawn; fresh raw 4
for 13 and raw 3 for 15 re-established active witnesses on return. The earned door
remained open, reinforcement remained false, and final stats retained 3 kills and
2 deaths. A final native view shows a live attacking Vandal after the second
recovery. Ordinary respawn retained existing NPC identities; this is distinct
from checkpoint recreation. See the compact
[interruption proof](../captures/rpcs3/analysis/20261004-review-repairs/warmind-interruption/README.md).
Player-only vitality/travel assistance and original-limit restoration are
recorded there. This bounded check does not repeat full mission completion or
recover additional retail scheduling semantics.
