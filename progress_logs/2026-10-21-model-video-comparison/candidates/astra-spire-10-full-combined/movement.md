# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 16:30–16:57

Remain near the stepped console overlooking the circular pillar platform. Tilt upward to follow the upper assembly's separation, dissolution, and final luminous remnant. The paired circular mechanisms and connecting beam support an assembly-level association with the authored laser, pillar, elevated garden_key origin, cable, and eye records.

Proposed region: The Legion’s Keep, console-side view of central pillar; native map: 28; confidence: medium.

Source feature candidates: S360, S363, S364, S365, S366, S367.
Controller/resource references: 33ccb0f0:4:32, f305afe6:4:42, f305afe6:4:43, f305afe6:4:44, f305afe6:4:45, f305afe6:4:46.

Uncertainty: The association identifies a distinctive assembly, not individual animated meshes or a registered camera pose.; Feet and immediate floor are mostly outside the upward view.

## 16:58–17:10

Lower the view to the paired mechanisms, turn left toward the short bridge and dark arch, and engage the boss across the bridge approach. The console and pillar remain nearby visual references.

Proposed region: The Legion’s Keep, central machinery and bridge approach; native map: 28; confidence: medium.

Source feature candidates: S364, S367.
Controller/resource references: f305afe6:4:43, f305afe6:4:46.

Uncertainty: The visible bridge cannot be equated with a particular named bridge volume solely from its appearance.; Neither S012 entry nor arrival at the S021 boss objective point is demonstrated.

## 17:11–17:17

Run around the outer base of the circular machinery, alongside the heavy cable, and enter a low covered space with orange ceiling lights. Turn inside to face back through an exterior opening.

Proposed region: The Legion’s Keep, covered space beside central machinery; native map: 28; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The atlas supplies no registered floor, roof, or entrance geometry for this route.; The visible cable is not independently proven to be the mesh represented by S366.

## 17:18–17:48

Fight from within the same low covered space, repeatedly looking through the broad exterior opening and shifting behind a dark rectangular obstruction. The boss and other enemies approach the opening while the player alternates firing and reloading.

Proposed region: The Legion’s Keep, low covered firing position; native map: 28; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Regional continuity is supported by the uninterrupted route; the covered position has no secure feature identifier.; No authored boundary crossing can be reconstructed from these views.

## 17:49–17:55

Exit by the side opening, climb the blue-edged ramp panels, and turn onto the open arena surface around large rectangular cover blocks.

Proposed region: The Legion’s Keep, open arena beside block cover; native map: 28; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The route is visually continuous but cannot be placed on a measured atlas trajectory.; The authored kv_boss_arena volume is not a representation of this walkable surface.

## 17:56–18:06

Engage the boss across the open space, turn toward the circular machinery to reload, and then fight a close Legionary beside tall block cover near the blue-edged walkway.

Proposed region: The Legion’s Keep, central arena circulation; native map: 28; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The changing view does not resolve a precise elevation or compass direction.; No individual cover block has a verified supplied identifier.

## 18:07–18:14

Face the boss near the ramp and adjacent open platform, close enough to see its particle-filled defeat animation prominently. Turn across the arena during subsequent shots and reloads.

Proposed region: The Legion’s Keep, ramp-side open platform; native map: 28; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The location banner at 1092 does not supply an exact bubble boundary or player coordinate.

## 18:15–18:24

Move across the metal platform near the bridge, circle the central machinery, and proceed into a sandy area beside upright blue panels. Pass several fallen enemies and glowing pickups before turning back toward the console route.

Proposed region: The Legion’s Keep, platform and adjoining sandy arena; native map: 28; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Pickup positions and travel distances are not measured.; No supplied feature identifies each body, drop, or panel.

## 18:25–18:29

Follow the sandy route past the white container, turn toward the objective-marked stepped console, and approach its circular face until the Deploy Ghost prompt appears. The nearby tall pillar and connecting beam re-establish the initial assembly.

Proposed region: The Legion’s Keep, circular console interaction position; native map: 28; confidence: medium.

Source feature candidates: S019, S023, S360, S361, S362, S364, S367.
Controller/resource references: 33ccb0f0:4:32, 33ccb0f0:4:36, 33ccb0f0:4:43, f305afe6:4:43, f305afe6:4:46.

Uncertainty: S019 and S023 share the same authored objective point, while S361 and S362 are nearly coincident placements; position alone cannot select the active phase.; The post-boss objective favors the button_c interpretation, but a runtime binding is absent.; The prompt establishes apparent interaction availability, not its exact radius or successful use.

## Final visible location

```json
{
  "time_seconds": 1109,
  "region": "The Legion\u2019s Keep, directly before the stepped circular console",
  "map_bubble": 28,
  "visible_landmarks": [
    "Large circular face of the short pale stepped console",
    "Tall pale pillar immediately beyond",
    "Connecting white beam visible during the final approach",
    "Short bridge and dark arched opening to the left",
    "Deploy Ghost interaction prompt"
  ],
  "player_xyz": null,
  "uncertainty": [
    "This is a visual assembly association, not an exact pose registration.",
    "The post-boss button_c interpretation is plausible but not uniquely selected by overlapping authored placements.",
    "The final prompt does not establish deployment, collection of the eye, or mission completion."
  ]
}
```

