# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 18:10–18:17

Turn away from the fragmenting large figure and traverse the platform around central raised machinery and illuminated steps. The persistent arena landmarks and partial location banner support continuing within the Legion's Keep candidate area.

Proposed region: The Legion’s Keep; native map: 28; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Map 28 is a candidate localization, not a registered camera pose.; The region alias is supplied context.; The banner does not identify an exact boundary crossing.

## 18:18–18:24

Leave the platform for lower dusty ground beside paired blue panels, pass fallen bodies, and run over a white pickup before turning toward an incline.

Proposed region: The Legion’s Keep; native map: 28; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No supplied feature identifies the bodies, pickup, or precise traversed incline.; Weapon handling occludes part of the route.

## 18:25–18:27

Climb the dusty incline past a pale barrier toward the objective diamond and the short circular-faced console beside taller pale machinery. This is consistent with returning to the authored eye-console cluster.

Proposed region: The Legion’s Keep; native map: 28; confidence: medium.

Source feature candidates: S019, S023, S361, S362, S367.
Controller/resource references: 33ccb0f0:4:36, 33ccb0f0:4:43, f305afe6:4:46.

Uncertainty: The landmark association is supported by arrangement and subsequent interaction, without metric registration.; Overlapping button_b and button_c placements cannot be distinguished visually.

## 18:28–18:33

Approach and stop directly in front of the short white console's circular lens, with the taller pillar behind it. Remain facing the same console through prompt display and Ghost deployment.

Proposed region: The Legion’s Keep; native map: 28; confidence: medium.

Source feature candidates: S019, S023, S360, S361, S362, S367.
Controller/resource references: 33ccb0f0:4:32, 33ccb0f0:4:36, 33ccb0f0:4:43, f305afe6:4:46.

Uncertainty: The post-fight objective favors button_c as the active stage, but appearance does not prove the variant.; The console origins and objective activity points are not player coordinates.; Proximity to the authored tv_boss volume is insufficient to establish a fresh trigger entry.

## 18:34–18:43

Hold approximately the same viewpoint at the circular-faced console while Ghost moves around it and its illuminated center changes. No substantial displacement is apparent.

Proposed region: The Legion’s Keep; native map: 28; confidence: medium.

Source feature candidates: S360, S361, S362, S367.
Controller/resource references: 33ccb0f0:4:32, 33ccb0f0:4:36, 33ccb0f0:4:43, f305afe6:4:46.

Uncertainty: Small position changes cannot be excluded.; The atlas does not identify the visible animated components independently.

## 18:44–18:49

Tilt upward along the pale pillar as completion UI appears, look back down toward the changed console, then turn away and move onto dusty ground beside pale blocks and fallen bodies.

Proposed region: The Legion’s Keep; native map: 28; confidence: medium.

Source feature candidates: S360, S361, S362, S367.
Controller/resource references: 33ccb0f0:4:32, 33ccb0f0:4:36, 33ccb0f0:4:43, f305afe6:4:46.

Uncertainty: Feature associations apply to the console landmark at the start of this segment.; The taller visible pillar cannot be uniquely assigned to an authored mesh from origins alone.

## 18:50–18:55

Approach the green glowing item beside a dark ribbed stack, turn back across the arena toward the pale machinery, and pass a large corpse and a white pickup on open ground.

Proposed region: The Legion’s Keep; native map: 28; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The ground objects and traversed floor have no verified feature identifiers.; No native volume crossing can be reconstructed from this route.

## 18:56–19:04

Scan the terraced arena, then follow its dusty edge toward paired upright blue panels and a slanted support. Step onto the nearby white-edged dark plate.

Proposed region: The Legion’s Keep; native map: 28; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The direction is relative to visible landmarks; no source-axis heading is established.; No authored controller can be assigned to the plate from its appearance.

## 19:05–19:10

Turn left across the lower arena, proceed between a square block with circular insets and pale strapped crates, and approach the broad ribbed ramp.

Proposed region: The Legion’s Keep; native map: 28; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The supplied atlas has no full surfaces with which to register this route.

## 19:11–19:14

Ascend the ribbed ramp past a fallen body, reach the raised metal deck, and look down into its rectangular orange-lit opening.

Proposed region: The Legion’s Keep; native map: 28; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No descent through the opening is shown.; No exact authored feature or native boundary is identified for the opening.

## 19:15–19:16

The world view is replaced by a dark loading screen; movement and destination cannot be observed.

Proposed region: unknown; native map: None; confidence: low.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The prior arena localization cannot be assigned to the loading screen or its unseen destination.

## Final visible location

```json
{
  "time_seconds": 1154,
  "region": "The Legion\u2019s Keep",
  "map_bubble": 28,
  "visible_landmarks": [
    "Raised metal deck reached by a broad ribbed ramp",
    "Rectangular opening with an orange-lit interior",
    "Distant industrial walls and towers",
    "Mission End HUD"
  ],
  "player_xyz": null,
  "uncertainty": [
    "This is the last visible gameplay location, not a location assigned to the loading screen.",
    "Map 28 is supported by continuity within the arena but has no registered player pose.",
    "No supplied identifier uniquely matches the deck opening.",
    "The screen is dark at 1155 and shows a loading indicator at 1156; the destination is unseen."
  ]
}
```

