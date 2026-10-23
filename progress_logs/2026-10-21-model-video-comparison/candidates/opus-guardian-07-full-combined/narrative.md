# Event and causal narrative

Unmodified model observations are in [answer.json](answer.json). This readable view is not a verified trigger specification. Audio was not supplied; dialogue observations refer to visible subtitles. Review warnings and limitations are in the comparison report.

[Movement narrative](movement.md) · [Actual task](TASK.md)

| Video time | Kind | Model observation | Evidence frames |
| --- | --- | --- | --- |
| [11:30–11:35](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=690s) (e01) | combat | This continues the fight in the snowy yard in front of a garage. A Dreg body ragdolls on the snow at 690. The player then fires at a Dreg labelled in the open garage doorway beside a rusted yellow truck (damage number 21 at 693). The Dreg retreats or stays inside the dark doorway (694–695). A weapon reload animation plays at 695. Uncertainty: Whether every member of the yard group died is not shown.; This is the same engagement as the previous chunk's garage-front combat. The previous chunk's event IDs are not reused here. | 690, 691, 692, 693, 694, 695 |
| [11:36–11:39](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=696s) (e02) | combat | The player enters the dark garage interior (wooden crates, a red tarp-covered vehicle, debris). A labelled Dreg is at point-blank range at 698. A hit with the number 107 shows at 699. The primary auto rifle shows 0 rounds in the magazine. Uncertainty: The Dreg's death is inferred from the large hit and its absence afterward. No corpse is clearly framed. | 696, 697, 698, 699 |
| [11:40–11:46](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=700s) (e03) | menu | A 'LEVEL UP / LEVEL 2' banner appears immediately after the close-range kill. A small engram-like icon shows near the ammo HUD at 701. Uncertainty: Most likely caused by accumulated XP from the kill, not a mission script. | 700, 701, 702, 703, 704, 705, 706 |
| [11:41–11:47](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=701s) (e04) | movement | The auto rifle is reloaded (25/227 at 701). The player then switches to a second weapon that reloads incrementally from 0 to 5 while crossing a grated floor, climbing metal stairs toward an orange-lit doorway, and reaching a peach/orange-walled room with a white door. Uncertainty: The weapon type is read from HUD silhouettes only. | 701, 702, 703, 704, 705, 706, 707 |
| [11:42–11:47](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=702s) (e05) | dialogue_subtitle | A Ghost speaker icon appears at top right, labelled 'GHOST' from 704. The subtitle paraphrases as: the Ghost detects an old jumpship that could get them out. Uncertainty: The text matches catalog sequence seq_d_o5_10 (binding 3c2f5ed5 family 5 index 30, resource 80cb917d, duration 4.156 s). The roughly 6 s on screen is consistent with 1 fps sampling plus fade. | 702, 703, 704, 705, 706, 707 |
| [11:47–11:52](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=707s) (e06) | objective | An objective notice 'FIND THE SHIP' (with a details hint) appears at the upper left with a white diamond waypoint. The waypoint is at right of center at 707 and left of center at 709–711, guiding the player through doorways. Uncertainty: The native objective controller is not identified from imagery. Candidates are in the causal hypotheses. | 707, 708, 709, 710, 711, 712 |
| [11:48–11:52](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=708s) (e07) | menu | An 'UPGRADE UNLOCKED' notice with an item icon appears while the player moves through orange-walled rooms. Uncertainty: Probably a progression unlock linked to reaching Level 2, not a mission trigger. | 708, 709, 710, 711, 712 |
| [11:49–11:52](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=709s) (e08) | environment | Orange flashes or fire are visible in a doorway ahead (709), beside crates (710) and at the far right (712). They are consistent with Fallen weapon fire or an ambient fire source in the next room. Uncertainty: Enemy fire and an ambient flame prop cannot be told apart. No labelled enemy is visible until 713. | 709, 710, 712 |
| [11:51–11:58](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=711s) (e09) | environment | A location banner appears at the lower left: 'DOCK 13' at 711, then 'DOCK 13 / OLD RUSSIA, EARTH' from 712 until it fades after 718. Uncertainty: A HUD location name is not proof of a native map-bubble change. | 711, 712, 713, 714, 715, 716, 717, 718 |
| [11:52–11:56](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=712s) (e10) | combat | In an office-like dock interior with windows, fluorescent lights and crates, the player aims down sights at a labelled Dreg (713–715). Hit numbers 54 and 51 show. A body lies on the floor by 716. Uncertainty: When these Dregs entered the area is unknown. First visibility is not their spawn time. | 712, 713, 714, 715, 716 |
| [11:57–12:01](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=717s) (e11) | combat | The player takes cover by a large crate and switches to the incremental-reload weapon. Fallen are visible through a window into an adjacent room: a white/purple figure at 718, and a red Dreg and another figure at 720. A bright explosion or blast fills the view at 719 with a labelled target. The reserve ammo jumps (243→318, '+5 / +75' pickup notices at 720). Uncertainty: The 719 blast could be the player's grenade, a shotgun blast or a Fallen weapon effect. | 717, 718, 719, 720, 721 |
| [12:02–12:07](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=722s) (e12) | combat | Close-quarters fight near a corridor with a rolling shutter door. A Dreg lunges at melee range (722). A labelled Vandal stands near the shutter with an arc-lightning effect beside it (723–724), next to a red canister. The player sidesteps past a wall panel (725) and engages a close enemy (726). A ragdoll kill with hit number 108 follows at 727. Uncertainty: The arc effect's source (player ability or enemy) is not determinable.; Whether the 727 victim is the Vandal or the Dreg is not certain. | 722, 723, 724, 725, 726, 727 |
| [12:08–12:11](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=728s) (e13) | movement | With no labelled enemies in view, the player walks through a debris-strewn room past a corrugated door toward an opening with stairs and blue-white lights beyond. Uncertainty: Off-screen enemies may remain. | 728, 729, 730, 731 |
| [12:11–12:13](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=731s) (e14) | environment | First view of a large jumpship suspended by cables inside a lit hangar, beyond the opening. A red cylindrical tank is in the foreground and grass grows on the floor. The player switches back to the auto rifle (16 rounds at 733). | 731, 732, 733 |
| [12:14–12:16](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=734s) (e15) | dialogue_subtitle | The Ghost speaker icon returns. The subtitle paraphrases as: the Ghost spots a ship and tells the player to clear the enemies out. Uncertainty: The text matches catalog sequence seq_d_o5_20 (3c2f5ed5:5:31, resource 80cb917e, 2.244 s). | 734, 735, 736 |
| [12:15–12:17](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=735s) (e16) | enemy_appearance | A named enemy, 'Rohn, Devil Captain', is labelled beneath the jumpship (the label is partly legible at 735 and fully legible at 736). The player fires at it immediately, and a Captain label is still visible at 737. Uncertainty: Its spawn time and whether it was pre-placed or delivered are unknown. | 735, 736, 737 |
| [12:16–12:25](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=736s) (e17) | objective | An objective notice 'CLEAR OUT THE FALLEN' replaces 'FIND THE SHIP' at the upper left. It stays visible through 745 and is gone by 746. Uncertainty: The notice disappearing at 746 is HUD timing, not proof the objective completed. | 736, 737, 738, 739, 740, 741, 742, 743, 744, 745, 746 |
| [12:17–12:17](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=737s) (e18) | combat | An orange/red full-screen damage vignette shows the player taking heavy fire while targeting the Captain. Uncertainty: Interpreted as a player-damage overlay. The damage source is not visible. | 737 |
| [12:18–12:25](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=738s) (e19) | combat | Firefight from cover at the hangar edge. The player shoots from beside a container (738), ducks behind the red tank (739) and retreats behind a dark container (740–741). The player then re-engages the Captain (742), a labelled Dreg (743–744, hit 50) and a labelled Vandal (745) on the lit floor beneath the ship. | 738, 739, 740, 741, 742, 743, 744, 745 |
| [12:26–12:31](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=746s) (e20) | combat | The player moves around the red tank and past a white rounded machine prop. Two or three Fallen are seen together in a lit area under the ship (748). The player closes in on labelled Dregs at 749 and 751. A body is on the ground at 751. | 746, 747, 748, 749, 750, 751 |
| [12:32–12:36](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=752s) (e21) | enemy_appearance | A red Shank drone is visible down an aisle (752). A shielded figure with a blue glow, consistent with the Captain, is behind crates (753). A labelled Shank and a Dreg are at close range with hit numbers 25 and 26 (754). The player backs through a doorway past rolling shutters (755–756). Uncertainty: Whether the Shanks are late reinforcements or were present from the start is unknown. First visibility is not a spawn. | 752, 753, 754, 755, 756 |
| [12:37–12:40](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=757s) (e22) | combat | Close-quarters fight beside a crate under the ship. A Vandal is in melee range next to a corpse (757). A partly visible label ending in '…tain' is at the screen edge (758). A large Captain-type figure with glowing eyes and a blue aura is at point-blank range (759). A labelled Vandal and another Fallen are in front of the crates (760). Uncertainty: The 759 figure is identified as the Captain by its silhouette only. No label is legible in that frame. | 757, 758, 759, 760 |
| [12:41–12:48](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=761s) (e23) | combat | The player falls back, then pushes forward. A red Shank hovers near a white prop (762, 764). 'Rohn, Devil Captain' is labelled and hit with numbers around 24–26 (763). A Fallen stands by a red box (764). A blinding white/blue flash fills the view (765). A labelled Shank is targeted (766–767) and explodes or flashes blue at close range (767). An arc bolt is visible at 768. Uncertainty: The Captain's death is not clearly visible. The 765 flash could be the Captain dying, a shield break, a grenade or an ability. | 761, 762, 763, 764, 765, 766, 767, 768 |
| [12:49–12:52](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=769s) (e24) | combat | The player rounds the white machine prop and kills a labelled Dreg at close range (771–772, hit numbers around 22). Uncertainty: This is the last labelled enemy seen. It does not prove all Fallen were dead. | 769, 770, 771, 772 |
| [12:53–13:00](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=773s) (e25) | waiting | Quiet period: no enemy labels or fire. Fallen bodies lie in the lit grassy patch under the ship. The player walks along the floor past a yellow cargo-lift frame and turns to look up at the suspended jumpship. Uncertainty: A Dreg was still being fired upon at 775–776 (labelled at 775). The final kill is around 776. | 773, 774, 775, 776, 777, 778, 779, 780 |
| [13:01–13:03](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=781s) (e26) | dialogue_subtitle | The Ghost speaker icon appears while the player faces the jumpship. The subtitle paraphrases as: the Ghost will see whether it can get them out. Uncertainty: The text matches catalog sequence seq_d_o5_30 (3c2f5ed5:5:32, resource 80cb917f, 2.527 s). | 781, 782, 783 |
| [13:04–13:09](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=784s) (e27) | loading | Black screen with a white animated hexagonal loading glyph at the lower right. There is no HUD. Uncertainty: Could be a cinematic stream-in rather than a level load. | 784, 785, 786, 787, 788, 789 |
| [13:10–13:14](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=790s) (e28) | cinematic | A letterboxed cutscene fades in. The Guardian walks toward the camera across a cracked hangar floor, with the Ghost floating beside them. | 790, 791, 792, 793, 794 |
| [13:15–13:23](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=795s) (e29) | dialogue_subtitle | Cinematic subtitle, paraphrased: the ship has sat here for centuries without jumping, and the Fallen have not fully stripped it. Shots: close on the Guardian (795–796), a wide shot of the suspended ship with the Guardian below beside the round machine (797–799), and an overhead view where the Ghost flies to the ship and scans it with a blue beam (800–803). Uncertainty: This line was not found in the supplied sequence-metadata text, so its native binding is unknown. | 795, 796, 797, 798, 799, 800, 801, 802, 803 |
| [13:24–13:26](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=804s) (e30) | dialogue_subtitle | Over-shoulder shot of the Guardian looking at the ship while the Ghost scans its hull. The subtitle asks whether it will fly. Uncertainty: The speaker is presumably the Guardian. This is inferred from shot framing only. | 804, 805, 806 |
| [13:27–13:29](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=807s) (e31) | dialogue_subtitle | Close-up of the Ghost scanning the ship's engine area. The subtitle says the Ghost can make it work. The subtitle is fading at 809. Uncertainty: The cinematic continues past this chunk. | 807, 808, 809 |

## Candidate causal relationships

These are hypotheses. A source resource existing or referencing a volume does not prove the original server activation time.

### 1. Effects: e03, e07

XP threshold crossed by the close-range kill at 699. The UPGRADE UNLOCKED notice follows the level-up.

Model confidence: **medium**; support label: `observation_only`.

Cause candidates: e02. Features: none. Controller/resource references: none.

Alternatives: A scripted XP grant on an objective step.

Evidence needed: Per-kill XP telemetry or a replay with a different kill order.

### 2. Effects: e05, e06

Completion of the graveyard/exit encounter, or advancement to the hangar phase, starts seq_d_o5_10 (3c2f5ed5:5:30). It is followed by the 'FIND THE SHIP' objective, plausibly cosmo_m0_phase03_hangar.obj_m0_goto_hangar or obj_m0_m04a (incoming sequences 992bb471:5:21 and 992bb471:5:24 have null resources).

Model confidence: **low**; support label: `static_supported`.

Cause candidates: e01, e02. Features: G100, G053. Controller/resource references: 3c2f5ed5:29:53.

Alternatives: Player entry into a volume such as tv_hangar1 (G100) triggered the line.; An encounter-death count from the garage group triggered it.

Evidence needed: Native objective-state logs or a replay where the player enters the garage without killing the last Dreg.

### 3. Effects: e09

Crossing into a named location region labelled Dock 13 produced the HUD location banner.

Model confidence: **low**; support label: `unresolved`.

Cause candidates: e06. Features: none. Controller/resource references: none.

Alternatives: The banner may be tied to bubble 13 activation rather than a separate region volume.

Evidence needed: The location-name volume source or bubble-transition telemetry.

### 4. Effects: e10, e11, e12

Fallen pre-placed or activated in the Dock 13 offices when the player reached the hangar approach (pt_hangar1 or pt_main_room sensors).

Model confidence: **low**; support label: `static_supported`.

Cause candidates: e06. Features: G100, G045. Controller/resource references: 3c2f5ed5:29:53, 062dd95d:29:16.

Alternatives: These were stragglers from the garage group.; They were ambient placements with no trigger.

Evidence needed: Spawn timestamps compared with player-volume entry times for G100/G045.

### 5. Effects: e15, e16, e17

The player reached the hangar opening with the ship in sight. Entering the obj_m0_m04a player trigger (G065, 992bb471:29:41) completed FIND THE SHIP, which played seq_d_o5_20 (3c2f5ed5:5:31) and started obj_m0_m04b (CLEAR OUT THE FALLEN, tied to the G062 volume).

Model confidence: **medium**; support label: `static_supported`.

Cause candidates: e14. Features: G065, G054, G062, G101, G046. Controller/resource references: 992bb471:29:41, 3c2f5ed5:29:54, 062dd95d:29:17.

Alternatives: pt_hangar2 (G101) or pt_fallen_ship (G046) sensors started the dialogue and the Captain encounter independently of the objective.; The Captain was already active before the player saw him.

Evidence needed: Objective completion and dialogue start timestamps relative to player XYZ crossing G065, G101 and G046.

### 6. Effects: e21, e22, e23

Reinforcement waves (Shanks, extra Vandals) were released mid-fight by pt_fallen_backup or pt_grenade_reinforce sensors, or by an encounter death count.

Model confidence: **low**; support label: `static_supported`.

Cause candidates: e19, e20. Features: G047, G044. Controller/resource references: 062dd95d:29:18, 062dd95d:29:15.

Alternatives: All enemies were present from the start and only came into view later.

Evidence needed: Actor spawn logs and player position relative to G047/G044 at 745–755.

### 7. Effects: e26, e27, e28

Killing the remaining hangar Fallen completed obj_m0_m04b (completion sequence 992bb471:5:28). This played seq_d_o5_30 (3c2f5ed5:5:32) and then transitioned to the ship cinematic or the m05 step (obj_placement_m0_m05, G139).

Model confidence: **medium**; support label: `static_supported`.

Cause candidates: e24, e25. Features: G062, G139, G137. Controller/resource references: none.

Alternatives: The player's proximity to the ship (G139 or G054 area) triggered the line or the cinematic after the clear.; A timer after the clear.

Evidence needed: An objective-completion event timestamp and whether the cinematic waits for a player position or interaction.

### 8. Effects: e23

The white flash at 765 may be the Devil Captain's death or shield break.

Model confidence: **low**; support label: `unresolved`.

Cause candidates: unresolved. Features: none. Controller/resource references: none.

Alternatives: Player grenade or ability.; Shank explosion.

Evidence needed: A higher frame rate or a kill feed for 763–768.

## Remaining unknowns

- Which native objective displays 'FIND THE SHIP' (obj_m0_goto_hangar vs obj_m0_m04a).

- Whether 'CLEAR OUT THE FALLEN' corresponds to obj_m0_m04b and what its completion condition is.

- The exact moment of the Devil Captain's death.

- Whether the Shanks and later Vandals were reinforcements or pre-placed.

- What triggers the cutscene at 784: the objective clear, a timer, or player proximity to the ship.

- Whether the Dock 13 banner reflects a map-bubble change from 12 to 13.

- What triggered seq_d_o5_10 at about 702.

- The source of the arc-lightning effects at 723 and 768.

