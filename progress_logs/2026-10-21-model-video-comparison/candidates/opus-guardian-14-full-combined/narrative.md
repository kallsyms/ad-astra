# Event and causal narrative

Unmodified model observations are in [answer.json](answer.json). This readable view is not a verified trigger specification. Audio was not supplied; dialogue observations refer to visible subtitles. Review warnings and limitations are in the comparison report.

[Movement narrative](movement.md) · [Actual task](TASK.md)

| Video time | Kind | Model observation | Evidence frames |
| --- | --- | --- | --- |
| [23:10–23:10](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=1390s) (e01) | menu | Character tab (the continuation from the previous chunk). The cursor is on the ship slot, showing the 'ARCADIA CLASS JUMPSHIP' (Ship) tooltip with the Preview option. The roster notice in the top right shows OptimusPrimeDLG at level 3. | 1390 |
| [23:11–23:12](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=1391s) (e02) | menu | The player switches to the Progress tab. The Quests page (Page 1/1, 4/32) loads, with the cursor on the Bounties header and its tooltip ('Additional missions for Guardians…'). Four quest cards appear: Nothing Left but the Fall (step 2 Restoration), Vanguard Elite (1 Elite Challenges), Variations on a Theme (1 Shadow Thief Reloaded) and Legend of the Titan (1 Early Days). Bounties shows 0/16. | 1391, 1392 |
| [23:13–23:14](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=1393s) (e03) | menu | The player hovers the 'Restoration' quest step. In paraphrase, Ghost's flavor text says they might find a warp drive. The objective is to return to the Cosmodrome, find parts so the ship can travel between planets, and complete the mission 'Restoration'. It is marked Incomplete, with an Experience reward and Track/Details/Abandon options. Track is not visibly pressed. Uncertainty: Whether Track was pressed cannot be seen. The later 'No Tracked Items' panel suggests it was not. | 1393, 1394 |
| [23:15–23:16](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=1395s) (e04) | menu | The player hovers the 'Elite Challenges' step of Vanguard Elite: complete a Vanguard Weekly Elite bounty in a Rise of Iron Strike playlist. It is marked Incomplete. | 1395, 1396 |
| [23:17–23:18](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=1397s) (e05) | menu | The player hovers the 'Early Days' step of Legend of the Titan: reach Level 4, marked Incomplete, with an Armor Upgrade reward. At 1398 the tooltip closes and the cursor sits between the cards. | 1397, 1398 |
| [23:19–23:20](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=1399s) (e06) | menu | The player goes back to the Character tab. At 1399 the gear columns are visible but the character model is still loading, and the value 3675 shows under the subclass area. At 1400 the cursor is on the ship slot again and the ARCADIA CLASS JUMPSHIP tooltip with Preview is shown. Uncertainty: 3675 is not labeled in the frame. | 1399, 1400 |
| [23:21–23:23](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=1401s) (e07) | menu | The ship preview/inspect screen opens with the title ARCADIA CLASS JUMPSHIP, the SHIP flavor text and Hide Menu/Lock/Dismiss prompts. The model area is empty while a loading spinner shows. | 1401, 1402, 1403 |
| [23:24–23:26](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=1404s) (e08) | menu | The 3D model of the Arcadia jumpship (grey and orange) loads at 1404. At 1405 the menu text fades (the prompt changes to 'Show Menu'), and by 1406 the model is shown without the overlay. | 1404, 1405, 1406 |
| [23:27–23:27](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=1407s) (e09) | menu | The preview is dismissed and the Character tab briefly appears, faded, during the transition out. Uncertainty: Whether this frame shows the menu closing or reopening comes from its faded appearance. The next frame shows no menu. | 1407 |
| [23:28–23:28](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=1408s) (e10) | movement | The menu is closed and the player is back in third person in the Tower social space. The Titan stands beside the Vanguard table (with its table props and the yellow-floored rotunda), NPCs are at the table, and bookshelves and a balcony window are on the left. No HUD prompt is visible. Uncertainty: The NPC identities are not labeled in this frame. The previous chunk had Zavala at this table. | 1408 |
| [23:29–23:32](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=1409s) (e11) | menu | Nav Mode opens with the 'NAV MODE' Ghost icon in the top right, the area label 'TOWER PLAZA' on the left, the 'Y GO TO ORBIT' prompt in the bottom left, and the Tracked Items panel reading 'No Tracked Items'. The camera turns from a rear view toward the yellow banner pillar and tiered wooden seating (1409) to a front view of the Titan (1410–1412), with the bookshelf wall, the railing and the upper balcony area behind. Uncertainty: The rotation may be the player moving or Nav Mode camera framing. Both are plausible. | 1409, 1410, 1411, 1412 |
| [23:30–23:32](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=1410s) (e12) | interaction | A ring appears around the Y button of the GO TO ORBIT prompt and looks progressively fuller from 1410 to 1412. This looks like a hold-to-confirm Go To Orbit input. Uncertainty: At this 640px resolution the ring fill cannot be measured reliably. It could be a static decoration. | 1410, 1411, 1412 |
| [23:33–23:33](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=1413s) (e13) | loading | The screen is fully black apart from a tiny unreadable mark near the bottom right. This is consistent with the fade or loading transition that starts after Go To Orbit is confirmed. Uncertainty: The black frame could also be a capture cut or another fade. No orbit or loading screen is visible within this interval, and no frame exists for 1414. | 1413 |

## Candidate causal relationships

These are hypotheses. A source resource existing or referencing a volume does not prove the original server activation time.

### 1. Effects: e13

The player held Y on the Nav Mode 'GO TO ORBIT' prompt, which started the fade from the Tower to orbit.

Model confidence: **medium**; support label: `observation_only`.

Cause candidates: e11, e12. Features: none. Controller/resource references: none.

Alternatives: A video edit or cut in the recording; Some other fade, such as a disconnect or a menu-driven travel

Evidence needed: Frames after 1413 that show the orbit/ship loading or the Director, or higher-resolution frames confirming the Y hold ring fills to completion.

### 2. Effects: e11

The tracked-items panel reads 'No Tracked Items' because the player never pressed Track on the Restoration quest step, despite viewing it at 1393–1394.

Model confidence: **low**; support label: `observation_only`.

Cause candidates: e03. Features: none. Controller/resource references: none.

Alternatives: Quests may need explicit tracking regardless, while the step remains active server-side; The panel may only list bounties or explicitly tracked items

Evidence needed: An input log, or a frame showing the Track prompt being pressed and the panel's state afterward.

### 3. Effects: e07, e08

The ship tooltip offers a 'Preview' option, and selecting it opens the 3D inspect screen. The Arcadia ship was granted earlier, as the previous chunk showed after the mission and quest completion.

Model confidence: **high**; support label: `observation_only`.

Cause candidates: e06. Features: none. Controller/resource references: none.

Alternatives: None listed.

Evidence needed: Not needed for the UI flow. Exactly when the ship was granted lies outside this interval.

## Remaining unknowns

- Did the player actually go to orbit at 1413? This needs the next chunk.

- Was the Restoration quest ever tracked? The panel showed 'No Tracked Items'.

- What does 3675 on the Character screen mean? It is unlabeled.

- The next mission (presumably Restoration in the Cosmodrome, per the quest text) has not been reached in this interval, and the quest text is not proof of what the player chooses.

