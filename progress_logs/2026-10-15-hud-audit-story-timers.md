# 2026-10-15 Last Rites and Wolves’ Gambit HUD audit

Audit only: inspected existing screenshots, receipts, current source and primary
retail recordings. No emulator trial, controller input, native write, server/DB
change, commit or push. Existing uncommitted work was preserved.

## Findings

| Question | Finding | Classification |
| --- | --- | --- |
| Does Last Rites need a visible 180-second survival countdown? | The retail survival samples show a survival heading followed by ordinary combat, without a numeric countdown or survival percentage. The saved admitted-stage server image also has no countdown. | No confirmed countdown defect; sampled presentation is compatible with retail. |
| Does Last Rites show its survival heading at the correct transition? | Retail shows `STAY ALIVE`. The available server image is about 31 seconds after the admitted survival start, and the misleadingly named survival preview is actually Results. Retail also hides the heading in later combat samples. | Transition coverage is missing; absence of the heading in the later screenshot does not establish a defect. |
| Does Wolves’ Gambit need a visible 60-second round countdown? | Retail Oracle frames show an objective and a destroyed-count fraction, with no numeric round countdown. The server’s 60 seconds is an explicit reconstruction. | No confirmed countdown defect; adding a round clock would not be justified by this reference. |
| Does Wolves’ Gambit show Oracle objective progress? | Retail shows the Oracle heading and an advancing fraction. Saved active timed-round server frames show neither. Current and final accepted objective projection still disable all five authored F32 objectives during `oracles`. | Confirmed mismatch in the sampled earlier gameplay, with the relevant source behavior surviving the final fix. Final accepted-episode HUD still lacks direct stage coverage. |
| Are Oracle target markers correct? | Retail marks the active Oracle. One earlier server image shows a visible Oracle without an over-target diamond, but its precise timing within the round is not joined here. The better timed images face walls. | Suspected marker mismatch; insufficient settled target-view evidence for a blanket claim. |

## Primary retail comparison

The Last Rites reference is ZackScottGames’ PS4 recording, published 2015-09-17:
[Last Rites at 21:00](https://www.youtube.com/watch?v=t0xarbgTlNw&t=1260).
The inspected 1260-second frame shows `STAY ALIVE` with `for details`, and no
numeric survival clock or percentage. Combat samples at 1290, 1320, 1350, 1380
and 1410 seconds have no numeric survival countdown; the heading is also absent
in those later samples. At 1410 Eris’ rescue dialogue is active, and at 1440 the
player is outside the arena. The 1470-second frame shows a separate mission-end
seconds-remaining widget. That ending clock must not be mistaken for a survival
clock. These are sampled observations, not a claim about every frame or build.

The Wolves reference is Ninja Pups’ original recording:
[Oracle encounter at 3:35](https://www.youtube.com/watch?v=7XoV3xStAXY&t=215).
At 215 seconds the heading is `DESTROY THE ORACLES`, with an objective diamond
over the active glowing Oracle. At
[225 seconds](https://www.youtube.com/watch?v=7XoV3xStAXY&t=225), its fraction is
`1 of 6`; the inspected 235/245/255/265-second frames advance to 2/3/4/5 of 6.
Those frames show no numeric encounter countdown. At 285 seconds the heading
changes to `KILL WOLF GUARDS`. The fraction records destroyed Oracles, rather
than a remaining count.

The primary videos were already retained remotely. Last Rites’ existing
`captures/ps3/analysis/20261013-last-rites-source/payload/retail-reference.json`
pins its original video SHA256
`e725443b474c658621b803ca2f0b618077fa1284a92688422ea45e4ecd919228`;
the original was rehashed read-only and matched. Wolves’ existing local research
metadata identifies the video as `7XoV3xStAXY`, duration 432 seconds, original
SHA256 `c847d9ce32d4395ed60fb8dc328525a0c612e0fd9e2556c25081cefdaa2efc78`.
The complete original stream was read and rehashed before extracting frames.
Only temporary frame images under `/tmp/d1-hud-story-timer-audit/` were created;
third-party video/frame copies were not added to the repository. URLs and exact
timestamps above are the durable retail locators. PS4 footage establishes the
observed retail presentation, without proving PS3 wire semantics.

## Actual saved images inspected with `view_image`

All paths below are repository relative and all five image hashes were rechecked
against their existing receipt pins.

| Image | Observed HUD | Scope |
| --- | --- | --- |
| `captures/ps3/analysis/20261013-last-rites-native-completion/previews/admitted1-preview.jpg` | First-person courtyard view, weapon/ammo and shield HUD; no survival heading, numeric clock or survival percentage visible. | Actual active-stage sample, not the survival-start transition. |
| `captures/ps3/analysis/20261013-last-rites-native-completion/previews/survival1-preview.jpg` | Activity Rewards, 0 kills / 0 precision / 21 deaths, Continue. | Results only; filename is misleading and supplies no survival HUD evidence. |
| `captures/rpcs3/analysis/20261014-wolves-gambit-six-position-oracle-stall/oracle56-timed10-after.jpg` | Weapon/ammo and shield HUD, an off-screen objective indicator; no Oracle heading, fraction or numeric clock. Crosshair faces a structural wall. | Within an earlier active G97 timed round, after three independently qualified native Oracle terminals. Does not establish absence of all target markers. |
| `captures/rpcs3/analysis/20261014-wolves-gambit-six-position-oracle-stall/oracle64-timed10-after.jpg` | Same missing heading/fraction/clock; crosshair faces structural panels with an off-screen objective indicator. | Same earlier G97 round, after four native terminals and before expiry. Target occlusion limits marker conclusions. |
| `captures/rpcs3/analysis/20261014-wolves-gambit-opening-oracle-damage-partial/same-generation-real-rifle.jpg` | Visible glowing Oracle under real rifle fire, no over-target objective diamond, Oracle heading, fraction or numeric clock; a separate indicator sits at the left edge. | Earlier damage/partial-round evidence, not the final accepted G7 round. Exact screenshot-to-deadline join remains unqualified here. |

Last Rites’ final review actually lives at
`captures/ps3/analysis/20261013-last-rites-native-completion/independent-final-review.json`,
not the similarly suggested `captures/rpcs3/` namespace. Its survival start is
1791916488.151 and deadline 1791916668.151. The original admitted screenshot’s
mtime in `evidence/final-health-and-media1.json` is 1791916519.022048108, about
30.87 seconds after that start. Its lack of a heading is compatible with the
later retail samples. The original misleading survival screenshot has mtime
1791916782.093825953, after completion, consistent with its visible Results.

For Wolves, the independent G97 review qualifies initial live generation at
1792005550.1287715 and later reset at 1792005610.1019998. The runner captures
the 56 image within 1792005577.5749986–1792005586.9856966 and the 64 image
within 1792005595.6392972–1792005605.0761352. Both are before reset. Three/four
current-generation native terminal proofs precede the corresponding captures;
the earlier review explicitly does not add a full persisted G97 event-by-event
audit. The relevant evidence is in
`captures/rpcs3/analysis/20261014-wolves-gambit-six-position-oracle-stall/independent-partial/independent-oracle-round10-stall-review.json`
and `oracle-close-timed10.stdout` in that directory.

Wolves’ final acceptance at
`captures/rpcs3/analysis/20261014-wolves-gambit-native-completion/independent-final-review.json`
proves the genuine G7 six-Oracle round and native ending, but its viewed final
images are Results/Orbit. It is not a direct HUD review of the accepted Oracle
round. Earlier G97 screenshots must not be relabeled as final G7 footage.

## Source relationship and limits

`v2/internal/bap/last_rites.go` activates the authored
`lens_bomb_phase.survive_taken_objective._player_objective` during both survive
and extract. It does not supply an F32 timer. `last_rites.js` explicitly calls
its 180000 milliseconds a reconstruction, rather than a recovered retail timer.
Neither fact proves a missing presentation: the visible retail reference does
not require a numeric survival clock.

`wolvesGambitObjective` in `v2/internal/bap/wolves_gambit.go` sets an empty active
objective during `oracles`. The function’s exact text SHA256 is
`6c1e64f3e7c53c187f38fed5c27525b7b04d8d42f32c1fc0e17ae628d3244ad3` in all three:

- Current working tree.
- `captures/ps3/analysis/20261013-wolves-gambit220-source/wolves_gambit.go.objective-corrected.txt`.
- `captures/rpcs3/analysis/20261014-wolves-gambit-cold-generation-normal-composition/source/v2/internal/bap/wolves_gambit.go`.

Thus the final actor-generation correction did not change that projection.
The existing `oracleDead` facts and final acceptance establish gameplay
progress, without themselves establishing a visible HUD count. The 60000
milliseconds in `v2/internal/game/wolves_gambit_definition.go` remains explicitly
guide reconstruction, not an exact retail-duration claim.

Current `notes/mission-objective-markers.md` distinguishes F32 ShowTimer from
running clock state and from F17, object timers, actor-effect timers and world
countdown controllers. Only Shadow Call and patrol Warsats currently opt into
the new F32 clock presentation. Absence of this opt-in alone was not used as
proof against either mission. The Oracle heading/count finding uses actual
stage images plus the unchanged projection; the countdown finding uses the
direct retail samples.

## Smallest remaining verification

No timer implementation follows from this audit. For Last Rites, one image
within the survival-objective transition would settle whether the authored
survival heading appears; the 31-second image cannot settle it. For Wolves,
capture the final production source in one Oracle round before a kill and
immediately after the first genuine current-generation terminal, with the
active Oracle unobscured. Join those two images to phase/deadline and native
terminal evidence. That single short comparison settles heading/count progress
and target markers without another full mission replay. No such gameplay trial
was performed in this audit.
