# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 11:30–11:43

Remain immediately in front of the red gate fitting while Ghost works and the lock rotates. The functional arrangement supports a tentative match to the clustered gate, button and Ghost origins.

Proposed region: Iron Line, red gate fitting; native map: 9; confidence: medium.

Source feature candidates: S022, S353, S358, S359.
Controller/resource references: db9e22b4:4:1, 33ccb0f0:4:12, 33ccb0f0:4:22, 33ccb0f0:32:19.

Uncertainty: S022 is activity point 33ccb0f0:44:78, source 80d0bb84; S353 is object db9e22b4:4:1, source 80d0066e, phase 811c9dc5.; S358 and S359 are objects 33ccb0f0:4:12 and 33ccb0f0:4:22, sources 80d0066b and 80d0066c, phase 59f177c7. Their scope is map 9/state 3a1e396e.; Objective family 32/key 33ccb0f0/index 19 has config 80d0bb75 and placement map -1 despite its map-9 scoped instance. The match is functional, not camera registration.

## 11:44–11:51

Back away along the gate-side slope and move behind the nearby tall cabinet, turning between the newly opened gate and the chamber's equipment platforms.

Proposed region: Iron Line, gate-side cover; native map: 9; confidence: medium.

Source feature candidates: S353.
Controller/resource references: db9e22b4:4:1.

Uncertainty: The gate association remains tentative; the cabinet and slope have no identified source features.

## 11:52–12:17

Fight at the chamber-side edge of the open gateway, retreating behind the cabinet and repeatedly exposing the sightline toward the red column and approaching shield bearers.

Proposed region: Iron Line, open gate combat approach; native map: 9; confidence: medium.

Source feature candidates: S353.
Controller/resource references: db9e22b4:4:1.

Uncertainty: The visible combat is not sufficient to assign individual actors to authored exit squads.

## 12:18–12:22

Advance beyond the red gateway and fallen enemies into the rocky adjoining space, then turn toward the broad ramp and white supports.

Proposed region: Iron Line exit approach; native map: 9; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Map 9 is a regional continuity inference; no exact native boundary is visible.

## 12:23–12:30

Cross the orange ground, climb the main ramp, and follow the upper inclined surfaces around a pale equipment housing toward the rock wall.

Proposed region: Rocky connector beyond the Iron Line gate; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Relative movement is clear, but these landmarks cannot be assigned securely to map-9 door origins or a native map boundary.

## 12:31–12:39

Approach the circular rock-wall door, wait at close range as its assembly moves aside, then pass into the amber-lit ramp corridor.

Proposed region: Circular doorway and interior connector; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The circular door is not securely identified as any of S354-S357. Their names and elevated origins alone are insufficient.

## 12:40–12:48

Continue uphill into the rounded storage room, pass around the crate rack, and turn toward the small side doorway. The displayed closeness subtitle supports a sequence-content association, not a measured position in its candidate volume.

Proposed region: Interior connector before The Legion's Keep; native map: None; confidence: medium.

Source feature candidates: S047.
Controller/resource references: 3d68033c:5:23.

Uncertainty: S047 is source 80d0bbad, volume 3d68033c:58:50, tv_seq_d_o3_s01, explicitly map -1.; S047 is only a candidate trigger association. No entry or containment is established.; Sequence family 5/key 3d68033c/index 23 has placement map -1 and multiple scoped instances; subtitle identity cannot determine the current map.

## 12:49–12:58

Follow the amber-lit passage to its end, turn right, and continue along the sloping corridor until The Legion's Keep and Darkness Zone banners appear.

Proposed region: Connector into The Legion's Keep; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The banner supports the destination region, but the earlier portion of this segment and exact map transition remain unresolved.

## 12:59–13:08

Enter the machinery room, circle its large pale base, climb a short ramp, and turn past barrels toward the exterior opening. This is a plausible arrival segment for the authored warbase goto destination.

Proposed region: The Legion's Keep, entrance machinery room; native map: 28; confidence: medium.

Source feature candidates: S027.
Controller/resource references: 33ccb0f0:32:23.

Uncertainty: S027 is map-28 activity point 33ccb0f0:44:100, source 80d0bb84; it is not a trigger volume or player coordinate.; Controller 33ccb0f0:32:23, config 80d0bb6c, belongs to phase 9ceb3562 and retains placement map -1. Arrival at S027 is unmeasured.

## 13:09–13:16

Emerge beneath the low structure onto the exterior ledge, survey the bridge, turn toward its right-side access route, then look up at the large illuminated vessel.

Proposed region: The Legion's Keep, exterior bridge approach; native map: 28; confidence: medium.

Source feature candidates: S036.
Controller/resource references: 3d68033c:5:25.

Uncertainty: The bridge subtitle matches sequence content, making S036 a candidate association rather than a registered crossing.; S036 is map-28 volume 3d68033c:58:38, source 80d0bbad. Sequence 3d68033c:5:25 has config 80d0bb9f, placement map -1, phase 811c9dc5, and a map-28/state-162aa800 scoped instance.

## 13:17–13:23

Follow the exterior ledge beside the slanted wall, pass through the lit underpass, and climb its short ramp to the next landing.

Proposed region: The Legion's Keep, right-side bridge access; native map: 28; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The atlas has overlapping approach and spawn volumes but no registered camera path or walkable geometry to establish their crossings.

## 13:24–13:29

Turn left up the broad ramp, reach the upper deck, round the large dark crate, and look toward the distant tower and airborne figures. The displayed Spire subtitle supports a tentative association with the next authored dialogue volume.

Proposed region: The Legion's Keep, upper deck approaching the Spire; native map: 28; confidence: medium.

Source feature candidates: S037.
Controller/resource references: 3d68033c:5:26.

Uncertainty: S037 is map-28 volume 3d68033c:58:39, source 80d0bbad.; Sequence 3d68033c:5:26 has config 80d0bba0, placement map -1, phase 811c9dc5, and a map-28/state-162aa800 scoped instance.; Neither the subtitle nor the airborne figures establishes a measured S037 entry or a bridge-spawn trigger crossing.

## Final visible location

```json
{
  "time_seconds": 809,
  "region": "The Legion's Keep, upper exterior deck approaching the Spire",
  "map_bubble": 28,
  "visible_landmarks": [
    "Upper deck reached by the broad left-turn ramp",
    "Large dark crate just passed",
    "Low barriers and a bright rectangular structure ahead",
    "Distant narrow tower in the direction identified by the Ghost subtitle",
    "Large illuminated vessel or structure overhead to the right",
    "Two airborne humanoid figures ahead"
  ],
  "player_xyz": null,
  "uncertainty": [
    "Map 28 is a regional association supported by the Keep banner, supplied alias and continuous route, not a registered camera pose.",
    "The exact relationship to S037, S009, S010 or S013 is unmeasured.",
    "The figures' identities, landing and subsequent encounter are unseen.",
    "No frame 810 is supplied."
  ]
}
```

