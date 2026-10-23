# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 23:10–23:27

Character, quest and ship-inspection interfaces conceal the world. Supplied continuity and the return to the planning table at 1408 support continued presence in the Tower chamber, but no physical route can be observed during the menus.

Proposed region: Tower; Hall of Guardians identification carried from supplied continuity; native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Position during the interface sequence is concealed.; The ship viewer is not a navigable location or a measured ship placement.

## 23:28–23:29

The Guardian is beside the near edge of the planning table. The view sweeps from the table and stairs toward the nearby banners and figures as navigation mode appears.

Proposed region: Tower Plaza HUD region; planning chamber identified as Hall of Guardians in supplied continuity; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Any short player translation is difficult to separate from camera rotation.; No supplied Tower geometry registers these landmarks.

## 23:30–23:32

The camera settles facing the Guardian near the yellow banner, with the bookshelf, railing and slanted chamber supports behind. The Guardian stays approximately fixed in the composition while the orbit control indicator changes.

Proposed region: Tower Plaza HUD region; planning chamber; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No doorway passage, stair traversal or authored-volume crossing is visible.; An exact stationary world position cannot be measured.

## 23:33–23:33

Black output removes all spatial evidence. Departure from the chamber is plausible, but neither a route nor an arrival location is visible.

Proposed region: unknown; native map: None; confidence: low.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Do not advance the reconstructed location to orbit solely from this black frame.

## Final visible location

```json
{
  "time_seconds": 1412,
  "region": "Tower Plaza HUD region; planning chamber identified as Hall of Guardians in supplied continuity",
  "map_bubble": null,
  "visible_landmarks": [
    "Tall yellow hanging banner immediately beside the Guardian",
    "Long bookshelf behind the Guardian",
    "Raised railing above the bookshelf",
    "Slanted blue-gray chamber supports",
    "Edge of the planning-table area"
  ],
  "player_xyz": null,
  "uncertainty": [
    "This is the last spatially visible sample; 1413 is black.",
    "The narrower Hall of Guardians name comes from supplied continuity rather than a current room-title display.",
    "Orbit departure is plausible, but arrival is unobserved."
  ]
}
```

