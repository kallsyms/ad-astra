# Event and causal narrative

Unmodified model observations are in [answer.json](answer.json). This readable view is not a verified trigger specification. Audio was not supplied; dialogue observations refer to visible subtitles. Review warnings and limitations are in the comparison report.

[Movement narrative](movement.md) · [Actual task](TASK.md)

| Video time | Kind | Model observation | Evidence frames |
| --- | --- | --- | --- |
| [23:10–23:10](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=1390s) (e01) | menu | The character equipment screen is open with Arcadia Class Jumpship highlighted. Its tooltip offers Preview. The character header displays level 3. Uncertainty: The highlighted inventory item does not establish when it was acquired. | 1390 |
| [23:11–23:12](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=1391s) (e02) | menu | The interface changes to Progress. An initially sparse Quests page resolves into four quest entries, record books and an empty Bounties section. The cursor is over Bounties, displaying its explanatory tooltip. Uncertainty: The initial sparse page may reflect interface population or a transition; it does not establish a quest-state change. | 1391, 1392 |
| [23:13–23:14](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=1393s) (e03) | menu | Highlighting Nothing Left but the Fall displays its Restoration step. The incomplete requirement directs the player back to the Cosmodrome to recover ship parts and complete Restoration. Experience is listed as the reward; Track, Details and Abandon controls are available. Uncertainty: Displaying the step does not launch the mission or activate tracking. | 1393, 1394 |
| [23:15–23:16](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=1395s) (e04) | menu | The highlight moves to Vanguard Elite. Its Elite Challenges tooltip describes an incomplete requirement to complete a Vanguard Weekly Elite bounty in a Rise of Iron Strike playlist, with Commander Zavala identified as the bounty source. Uncertainty: No bounty acceptance or Strike launch is visible. | 1395, 1396 |
| [23:17–23:17](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=1397s) (e05) | menu | The Legend of the Titan tooltip displays Early Days, an incomplete requirement to reach level 4, and an Armor Upgrade reward. | 1397 |
| [23:18–23:18](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=1398s) (e06) | menu | The tooltip disappears, exposing the four-quest overview. Variations on a Theme shows Shadow Thief Reloaded alongside Restoration, Elite Challenges and Early Days. No completion transition is displayed. Uncertainty: The overview confirms displayed entries, not their original acceptance timing. | 1398 |
| [23:19–23:20](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=1399s) (e07) | menu | The character equipment page returns. Equipment icons appear before the full character model and Arcadia Class Jumpship tooltip resolve. Preview is again available on the highlighted ship. | 1399, 1400 |
| [23:21–23:23](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=1401s) (e08) | loading | The Arcadia Class Jumpship item preview opens with its title and description. The model area remains empty while a faint central loading indicator is visible. Uncertainty: This is an item-preview loading state; neither world travel nor orbit is shown. | 1401, 1402, 1403 |
| [23:24–23:24](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=1404s) (e09) | menu | The preview model appears: a gray-and-orange ship with a long projecting nose, large cylindrical side assemblies and small structures beneath the hull. The item title, description and preview controls remain visible. Uncertainty: The displayed model has no established world-space position or binding to a placed mission object. | 1404 |
| [23:25–23:26](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=1405s) (e10) | menu | The title and description fade away, leaving a model-focused ship preview. The bottom control changes from Hide Menu to Show Menu while Lock and Dismiss remain available. Uncertainty: The exact input that hides the preview information is not recorded. | 1405, 1406 |
| [23:27–23:27](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=1407s) (e11) | menu | The ship preview disappears, revealing the pale character-interface background, account header and character-menu footer. Uncertainty: The intermediate screen does not reveal the player's world position. | 1407 |
| [23:28–23:28](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=1408s) (e12) | environment | The world view returns inside a large Tower chamber. The Guardian stands beside a broad table holding papers, illuminated panels and small objects. Bookshelves, broad steps, angular wall supports and other humanoid figures surround the table. Uncertainty: The Hall of Guardians identification is supported by supplied continuity context; this frame does not independently label the chamber. | 1408 |
| [23:29–23:29](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=1409s) (e13) | menu | Nav Mode appears as the view turns beside the table toward a nearby red-and-gray-clad figure. The HUD labels the location Tower Plaza and offers Go to Orbit. No Tracked Items is displayed with guidance to select quests and bounties for tracking. Uncertainty: Go to Orbit is an available action at this point, not proof of activation.; The Tower Plaza label does not establish that the Guardian moved outdoors. | 1409 |
| [23:30–23:31](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=1410s) (e14) | movement | The camera turns to face the Guardian from the front. A yellow hanging banner is immediately behind the character, with a long bookcase and an elevated railing beneath angular wall panels farther back. Nav Mode and No Tracked Items remain visible. Uncertainty: The changing composition primarily supports camera rotation; small player displacement cannot be measured from these views. | 1410, 1411 |
| [23:32–23:32](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=1412s) (e15) | interaction | A cyan circular indicator is visible around the Y icon beside Go to Orbit. The Guardian remains framed near the yellow banner and bookcase while Nav Mode is still open. Uncertainty: The indicator is consistent with action progress, but a still frame cannot establish the input duration or successful completion. | 1412 |
| [23:33–23:33](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=1413s) (e16) | loading | The game image is completely black. Only the external source-video timestamp remains visible. Uncertainty: A transition after the orbit control is plausible, but no orbit scene, destination, loading symbol or completion confirmation is supplied.; Black output could also reflect another transition or recording interruption. | 1413 |

## Candidate causal relationships

These are hypotheses. A source resource existing or referencing a volume does not prove the original server activation time.

### 1. Effects: e03, e04, e05

Moving the interface cursor onto each quest entry causes its corresponding step tooltip to appear.

Model confidence: **high**; support label: `observation_only`.

Cause candidates: e02. Features: none. Controller/resource references: none.

Alternatives: A selection input rather than hover alone may be required.

Evidence needed: Input records or denser frames showing cursor entry and tooltip onset.

### 2. Effects: e08

Activating Preview on the highlighted Arcadia Class Jumpship opens the item-preview interface.

Model confidence: **high**; support label: `observation_only`.

Cause candidates: e07. Features: none. Controller/resource references: none.

Alternatives: An equivalent item-details input may invoke the same preview.

Evidence needed: The input event between the highlighted inventory item and preview opening.

### 3. Effects: e09

The preview's model becomes available after the empty loading state, allowing the ship to render.

Model confidence: **medium**; support label: `observation_only`.

Cause candidates: e08. Features: none. Controller/resource references: none.

Alternatives: A deliberate reveal delay or another rendering gate could produce the same sequence.

Evidence needed: Asset-readiness and preview-render state events; the samples alone do not identify the loading mechanism.

### 4. Effects: e10

A preview information-toggle action hides the title and description while keeping the model displayed.

Model confidence: **medium**; support label: `observation_only`.

Cause candidates: e09. Features: none. Controller/resource references: none.

Alternatives: The interface may automatically hide its information after inactivity.

Evidence needed: A recorded toggle input or preview-interface timing definition.

### 5. Effects: e11, e12

Dismissal of the ship preview and character interface restores the Tower world view.

Model confidence: **high**; support label: `observation_only`.

Cause candidates: e10. Features: none. Controller/resource references: none.

Alternatives: A single close-all action could replace separate dismissals.

Evidence needed: Input events across 1406–1408 to distinguish one action from multiple interface closures.

### 6. Effects: e16

A Go to Orbit action may progress or complete after the circular Y indicator appears, initiating the black transition.

Model confidence: **medium**; support label: `observation_only`.

Cause candidates: e13, e15. Features: none. Controller/resource references: none.

Alternatives: Another transition could follow an incomplete or canceled orbit action.; The black frame could result from recording interruption.

Evidence needed: Continuation showing orbit or another destination, together with action-completion or transition-state evidence. Trigger acceptance could precede visible blackout.

## Remaining unknowns

```json
{
  "issue": "The Tower chamber cannot be assigned to the mission's hangar records.",
  "details": "The current HUD identifies Tower Plaza. The inspected map-13 records belong to Cosmodrome hangar content, and neither their names nor their rendered arrangement establishes a match to this chamber. These records are rejected candidates, not movement anchors.",
  "sources": [
    "geometry/index.json",
    "geometry/map-13.json",
    "geometry/map-13.png",
    "geometry/map-13-iso.png",
    "geometry/encounter-graph.json"
  ],
  "candidate_records_not_associated": [
    {
      "feature_id": "G065",
      "name": "cosmo_m0_phase03_hangar.obj_m0_m04a._trigger_volume",
      "map_bubble": 13,
      "resource_key": "992bb471:58:61",
      "controller_id": "992bb471:29:41",
      "controller_key": "992bb471",
      "controller_family": 29,
      "controller_family_name": "player_trigger",
      "controller_index": 41,
      "phase_hash": "420d62e9",
      "scope": {
        "state_hash": "194d9275",
        "map_bubble": 13,
        "state_index": 0
      },
      "source_ids": {
        "volume_source_tag": "80cb9125",
        "object": "80cb8683",
        "placed_tag": "80cb8687",
        "config_tag": "80cb86a0",
        "definition_sha256": "f058a4cdbcc15a7ddc3f35c93cacef7db1df3be1bb04b182af0da6fcc8f7d16a"
      }
    },
    {
      "feature_id": "G101",
      "name": "tv_hangar2",
      "map_bubble": 13,
      "resource_key": "3c2f5ed5:58:87",
      "controller_id": "3c2f5ed5:29:54",
      "controller_key": "3c2f5ed5",
      "controller_family": 29,
      "controller_family_name": "player_trigger",
      "controller_index": 54,
      "phase_hash": "811c9dc5",
      "scope": {
        "state_hash": "194d9275",
        "map_bubble": 13,
        "state_index": 0
      },
      "source_ids": {
        "volume_source_tag": "80cb915b",
        "object": "80cb8684",
        "placed_tag": "80cb8689",
        "config_tag": "80cb86a2",
        "definition_sha256": "e248f81531bca7b9941cfe5ab4b4b247e45584df608c39e2d070e9038994860b"
      }
    }
  ],
  "needed_to_discriminate": "Tower-specific authored geometry and controller records with an independently supported spatial registration."
}
```

```json
{
  "issue": "The inventory ship preview has no demonstrated binding to the mission's placed ship.",
  "details": "The item title and rendered ship establish the previewed inventory item. They do not establish use of the mission object controller or its authored origin.",
  "evidence_frames": [
    1390,
    1400,
    1401,
    1404,
    1405,
    1406
  ],
  "candidate_record_not_associated": {
    "feature_id": "G137",
    "name": "o_ship",
    "map_bubble": 13,
    "controller_id": "062dd95d:4:2",
    "controller_key": "062dd95d",
    "controller_family": 4,
    "controller_family_name": "object",
    "controller_index": 2,
    "phase_hash": "811c9dc5",
    "scope": {
      "state_hash": "194d9275",
      "map_bubble": 13,
      "state_index": 0
    },
    "source_ids": {
      "object": "80cb8685",
      "placed_tag": "80cb868f",
      "config_tag": "80cb86b8",
      "template": "80cb8c7b",
      "definition_sha256": "b66c0a016923f44d034a2970b94b34fc1f698153ad1855fec675e37997d9d87e"
    }
  },
  "needed_to_discriminate": "An explicit asset or inventory-template binding; even a shared asset would not register the preview to the placed object's world position."
}
```

```json
{
  "issue": "Departure is suggested but its completion and destination are unseen.",
  "details": "The circular Go to Orbit indicator at 1412 and black frame at 1413 extend the continuity account beyond its earlier available-action state. They still do not confirm arrival in orbit or a mission launch.",
  "evidence_frames": [
    1409,
    1411,
    1412,
    1413
  ],
  "needed_to_discriminate": "Subsequent frames or registered travel-state events."
}
```

```json
{
  "issue": "Earlier quest acceptance, reward commitment and subclass selection remain outside direct evidence.",
  "details": "The current frames verify the displayed inventory ship, quest entries, incomplete Restoration and Early Days requirements, and later No Tracked Items display. They do not independently resolve the earlier acceptance inputs, notification timing or subclass-selection uncertainty carried in previous-context.json.",
  "evidence_frames": [
    1390,
    1392,
    1393,
    1394,
    1397,
    1398,
    1400,
    1409,
    1412
  ],
  "needed_to_discriminate": "The corresponding earlier input and state transitions, or an explicit subsequent state view."
}
```

