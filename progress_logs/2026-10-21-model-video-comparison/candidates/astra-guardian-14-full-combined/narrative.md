# Event and causal narrative

Unmodified model observations are in [answer.json](answer.json). This readable view is not a verified trigger specification. Audio was not supplied; dialogue observations refer to visible subtitles. Review warnings and limitations are in the comparison report.

[Movement narrative](movement.md) · [Actual task](TASK.md)

| Video time | Kind | Model observation | Evidence frames |
| --- | --- | --- | --- |
| [23:10–23:10](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=1390s) (e01) | menu | The character screen is open with Arcadia Class Jumpship highlighted and Preview available. The character is level 3. The ship description says it has been serviced. Uncertainty: The tooltip does not establish when the ship was acquired or repaired. | 1390 |
| [23:11–23:12](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=1391s) (e02) | menu | The interface switches to Progress. The initially empty quest area populates with four quests: Nothing Left but the Fall, Vanguard Elite, Variations on a Theme and Legend of the Titan. The cursor is near the empty Bounties section, whose tooltip describes optional missions. Uncertainty: Population of the page is not evidence of newly accepting these quests. | 1391, 1392 |
| [23:13–23:14](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=1393s) (e03) | menu | Restoration is highlighted under Nothing Left but the Fall. Its tooltip instructs returning to the Cosmodrome for ship parts and completing Restoration. The step is incomplete and offers experience; Track, Details and Abandon controls appear. Uncertainty: No tracking, abandonment or mission launch is demonstrated. The written Ghost quotation is quest text, not a dialogue subtitle. | 1393, 1394 |
| [23:15–23:16](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=1395s) (e04) | menu | Elite Challenges is highlighted under Vanguard Elite. The incomplete step calls for a Vanguard Weekly Elite bounty in a Rise of Iron Strike playlist and identifies Commander Zavala as the bounty source. Uncertainty: Displaying this requirement does not establish bounty acceptance or progress. | 1395, 1396 |
| [23:17–23:17](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=1397s) (e05) | menu | Early Days is highlighted under Legend of the Titan. The tooltip requires level 4, shows the step incomplete and lists an armor upgrade reward. | 1397 |
| [23:18–23:20](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=1398s) (e06) | menu | The quest tooltip disappears. The interface returns through a partially populated character screen to the character model with Arcadia Class Jumpship highlighted again and Preview available. Uncertainty: No equipment change is established. | 1398, 1399, 1400 |
| [23:21–23:23](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=1401s) (e07) | loading | The Arcadia Class Jumpship inspection page opens with its title, description and inspection controls. The model area remains empty with a loading indicator. Uncertainty: This is item-preview loading; it does not show travel or an in-world ship. | 1401, 1402, 1403 |
| [23:24–23:24](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=1404s) (e08) | menu | A gray ship with orange panels appears in the inspection viewer, shown obliquely with its long nose pointing toward the lower left and paired cylindrical engine structures extending to either side. Uncertainty: The preview orientation provides no player or ship world coordinates. | 1404 |
| [23:25–23:26](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=1405s) (e09) | menu | The ship title and description fade away while the model remains visible. The bottom control changes to Show Menu, alongside Lock and Dismiss. Uncertainty: The interface supports a Hide Menu action having occurred, but the input itself is not recorded. No lock-state change is established. | 1405, 1406 |
| [23:27–23:27](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=1407s) (e10) | menu | The ship inspection view closes to a mostly empty character-interface background with the player banner, cursor and character-screen controls visible. Uncertainty: The brief return through the character interface does not establish a world-loading operation. | 1407 |
| [23:28–23:28](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=1408s) (e11) | environment | The world view returns in an occupied chamber. The Guardian stands beside a large illuminated planning table covered with papers and equipment. Bookshelves line the left side; shallow stairs, hanging banners and several figures are visible across the room. Uncertainty: The supplied continuity identifies this as the Hall of Guardians; that narrower room name is not displayed in this frame. | 1408 |
| [23:29–23:29](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=1409s) (e12) | menu | Navigation mode opens while the view turns across the table-side area. The HUD labels the location Tower Plaza, offers Go to Orbit and reports No Tracked Items. A small floating Ghost-like object is visible near the Guardian. Uncertainty: The available Go to Orbit prompt alone does not establish activation. No Tracked Items describes tracking status, not the absence of quests. | 1409 |
| [23:30–23:31](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=1410s) (e13) | movement | The camera turns to face the Guardian from the front. The Guardian holds an arm raised near a tall yellow banner; a long bookshelf and elevated railing occupy the background. Navigation mode remains open. Uncertainty: Camera rotation dominates the change in composition. A substantial walking displacement is not demonstrated. | 1410, 1411 |
| [23:31–23:32](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=1411s) (e14) | interaction | A circular indicator around the Go to Orbit button becomes more prominent and cyan while the Guardian remains in the same table-side composition. This is consistent with holding the departure control. Uncertainty: The controller input and the exact completion time of any hold are not directly available. | 1411, 1412 |
| [23:33–23:33](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=1413s) (e15) | loading | The game image is entirely black; only the external source-video timestamp remains. This follows the Go to Orbit indicator change. Uncertainty: Black output is observed, but loading or departure is inferred. No orbit scene, destination screen or subsequent mission appears before coverage ends. | 1413 |

## Candidate causal relationships

These are hypotheses. A source resource existing or referencing a volume does not prove the original server activation time.

### 1. Effects: e07, e08

Selecting the displayed Preview action for Arcadia Class Jumpship opens its inspection viewer; subsequent asset availability permits the model to appear.

Model confidence: **high**; support label: `observation_only`.

Cause candidates: e06. Features: none. Controller/resource references: none.

Alternatives: The model delay could reflect presentation scheduling rather than asset loading alone.

Evidence needed: Input timing and viewer asset-ready or presentation-state records would separate selection, loading completion and model display.

### 2. Effects: e09

The inspection viewer's Hide Menu action suppresses the title and description while preserving the ship model.

Model confidence: **high**; support label: `observation_only`.

Cause candidates: e08. Features: none. Controller/resource references: none.

Alternatives: An automatic interface-hide behavior could produce the same visual transition.

Evidence needed: A recorded Hide Menu input or the viewer's automatic-hide rules.

### 3. Effects: e10, e11

Dismissal of the inspection viewer and then the character interface returns presentation to the already occupied Tower chamber.

Model confidence: **high**; support label: `observation_only`.

Cause candidates: e09. Features: none. Controller/resource references: none.

Alternatives: A single dismissal command could unwind both interfaces through an intermediate character-screen frame.

Evidence needed: Input records or more frequent frames showing the interface stack transitions.

### 4. Effects: e14, e15

Holding Go to Orbit in navigation mode reaches its confirmation threshold and initiates a departure transition.

Model confidence: **medium**; support label: `observation_only`.

Cause candidates: e12, e13. Features: none. Controller/resource references: none.

Alternatives: The ring could reflect a different button-feedback state, followed by an unrelated transition.; The black frame could be a recording interruption rather than game loading.

Evidence needed: Input duration, the completed hold state, and post-1413 frames showing orbit or another destination. Native departure initiation may precede visible blackout.

### 5. Effects: e15

The mission's authored outro cinematic causes the final black frame.

Model confidence: **low**; support label: `unresolved`.

Cause candidates: unresolved. Features: none. Controller/resource references: 992bb471:6:29.

Alternatives: The visible Go to Orbit control is a more immediate candidate.; A generic interface or recording transition could account for the blackout.

Evidence needed: An execution trace binding cinematic family 6, key 992bb471, index 29 to this transition. The supplied definition alone provides no such binding.

## Remaining unknowns

- Restoration is incomplete at 1393–1394. No visible action launches it, and a possible Go to Orbit departure does not establish Restoration as the next destination.

- Quest acceptance times, earlier ship acquisition, prior experience awards and earlier subclass selections remain unresolved; the present menus do not recover those transactions.

- No Tracked Items at 1409–1412 supports the absence of currently tracked items, but cannot exclude an unsampled tracking change and reversal.

- Excluded spatial candidate G101/tv_hangar2: map 13, volume key 3c2f5ed5:58:87, source tag 80cb915b; player_trigger family 29, key 3c2f5ed5, index 54, config 80cb86a2, object 80cb8684, placed tag 80cb8689, phase 811c9dc5, scope state_hash 194d9275/map 13/state_index 0. Neither its name nor the inspected renders bind it to this Tower chamber.

- Excluded ship-placement candidate G137/o_ship: map 13, object family 4, key 062dd95d, index 2, source/config 80cb86b8, object 80cb8685, placed tag 80cb868f, template 80cb8c7b, phase 811c9dc5, scope state_hash 194d9275/map 13/state_index 0. Its authored origin is not the inventory-preview ship's world position or the player's position.

- The outro candidate 992bb471:6:29 is cinematic family 6, config 80cb8704, object 80cb8701, placed tag 80cb8702, phase 439d9d22, scope state_hash 439d9d22/map 13/state_index 1. Its controller map is -1, unresolved. No execution evidence associates it with the preview or final blackout.

- The supplied static evidence does not specify the Tower navigation-mode predicate, orbit-button hold threshold, departure transaction or scene-transition completion condition.

