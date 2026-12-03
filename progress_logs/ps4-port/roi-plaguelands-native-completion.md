# 2026-12-02 — The Plaguelands native completion

This continuation used the existing native Orbis56578 solo Hunter and the
legitimately earned ten-stage Trenches checkpoint. The live client and serving
binary were not rebuilt or replaced during play. The server executable was
`d1-v2-server-plague-artillery-r2`, SHA-256
`1848a2ef5db4b66d2a3fe14616b58994114a2d7c3d09d691c2ac2db867592dbe`.
The instance was `the-plaguelands-1de0215f4e40f522d30469cdcc0ea36e`.
Raw screenshots, traces, the postgame database snapshot and assist journals
remain private in the authenticated lab state; this log retains only compact,
non-secret results.

## Native terminal play

All three Trenches artillery guns were destroyed in the same Hunter life with
ordinary controller attacks. Each source-qualified native F4 lifetime withdrew
only after live, bound observation, and the actual objective advanced to
Destroy the Walker. No enemy health, completion counter, mission sensor or
quest state was edited.

The Perfected Walker's exact native actor was F2 sensor `56182075:2:37`,
combatant `95e05fbd`. Actual Golden Gun and Hung Jury hits reduced the native
body field from 14 through 9, 8 and 7, then reduced its visible boss meter to
zero. The Walker collapsed and smoked, and the client displayed
`MISSION END: Seconds remaining: 5`.

The native Activity Rewards screen showed level 40, Light 300, 57 kills,
20 deaths and two reward slots. The Mission Summary identified The Plaguelands,
Old Russia, duration 2:39:39, 57 kills, 20 deaths, zero precision kills and
zero orbs. Holding native Triangle continued from Results. The complete
post-mission cinematic played without a skip, then the client returned to Orbit
with level 40, `+300`, `UPGRADE` and `Set Destination` visible.

The durable activity award receipt records event `mission-complete`, activity
hash `2446491566`, policy `the-plaguelands`, zero item grants and completion
command `strike/25/5/1/160/actor/perfected-walker/1/325/1`. The completed
Plaguelands quest instance `600100000000001d` was retired with objective value
1 and revision 2. Successor quest `600100000000001e`, A New Path, public hash
`3345400586`, was created at revision 1 with objective selector 1481 and value
0. The activity-policy log reports `applied=true items=0`; the separate quest
callback reports not-applicable because the atomic completion award had already
applied the successor. The generic `native_activity_results` table remained
empty, despite the fully rendered and navigable native Results UI; the durable
award receipt and quest rows are the persisted completion evidence.

SQLite's online backup API captured a consistent postgame snapshot without
stopping or replacing the serving process. The private backup is
`runs/roi-temple-return/plague56-final-postgame.sqlite` in the lab workspace,
SHA-256 `dd76c4512a809e07da36fd48f86d5f3f8346a3044643835d70445cd5c03d1b53`.
`PRAGMA integrity_check` returned `ok`. A read-only query confirmed the exact
mission-complete award receipt, its credited retired/granted quest keys, the
A New Path `quest_progress` row and the matching quest inventory item.

## Disclosed assists and teardown

Only the owned Hunter received the existing bounded player assists. Its four
vitality maxima were temporarily scaled to 6500, 6500, 8500 and 8500, and
bounded health fractions and Golden Gun refills were used. All attacks remained
native controller attacks. No helper wrote an enemy, objective, completion or
reward value.

The final helper stopped normally after its bounded elapsed interval and no
helper process remained at Orbit. The transient in-world player component was
destroyed by mission teardown before an explicit vitality-maxima restore could
be performed; the guarded reader then correctly refused because there was no
local in-world player. A write to the stale component was not attempted. These
values belonged to the destroyed activity object, not persistent inventory,
profile or emulator configuration.

## 2026-12-02 · Independent saved-encounter review

The primary native trace shows F4:83 withdraw at generation 2, load epoch 1,
frame 4340, then bind live again at generation 3, load epoch 2, frame 4898.
The serving build recreated previously destroyed attachments on reload. The
final clear completed all three in one life at generation 5 and load epoch 4.
The [retained fixture](../../v2/internal/bap/testdata/roi-plaguelands-artillery-retirement.json)
contains the final life's exact live/withdrawal pairs. Frame numbers refer to
the private `connection-001.bap.jsonl` trace for the primary activity stream.

| Attachment | Bound live frame | Withdrawal frame |
| --- | --- | --- |
| `56182075:4:82` | 9122 | 15297 |
| `56182075:4:83` | 9123 | 10026 |
| `56182075:4:84` | 9122 | 10913 |

The post-run fix retains only the three authored artillery proofs when the
current saved encounter is retried. An older journal can recover a missing
proof from a well-formed retirement receipt within its saved observation
history. Both F4 allocation and F22 motion use that same proof. A credited
attachment receives disabled F4 authority and motion target 0. The checkpoint
constructor leaves the guns unallocated until retry enables the uncredited
attachments for the next lifetime. Three distinct proofs advance to Destroy
the Walker. Each fresh activity starts with empty proof state.

The regressions replay the captured C06 shapes against current test authority,
inspect the real checkpoint constructor and published F4 and F22 state, and
exercise the mission's retry and migration handlers. The native clear used the
preceding serving build. Native gameplay across a wipe with this fix remains
unverified.

On `epyc2`, the campaign and registered checkpoint-constructor selections
passed in BAP (5.249s) and game (0.310s). The full `TestROI` selection in the
game package passed in 10.737s. The focused artillery and generator race
tests passed in BAP (20.629s).

After review, the coordinator rechecked the final SQLite backup against its
recorded SHA-256 and stopped the campaign Hunter client and its server on
`epyc2`. The authenticated checkpoint and postgame evidence remain available
for a later session.

The coordinator's integrated post-review snapshot included the three final
reviewed campaign files and the previously missing Foundry fixture. The full
default `go test ./...` suite passed on `epyc2`. This run also included the
updated Dreadnaught audit fingerprint and the Chamber of Night fixture's
ordinary client scene transition.
