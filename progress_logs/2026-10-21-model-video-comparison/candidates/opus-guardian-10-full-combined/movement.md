# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 16:30–16:37

Cinematic framing. The Guardian stands on the plaza's curved walkway facing the wide stairs and the white spire. The position is camera-authored, not player-controlled.

Proposed region: Tower plaza (cinematic; not in the mission atlas); native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The supplied atlas covers only the Cosmodrome guardian mission. No Tower geometry is supplied.

## 16:38–18:04

Loading screen. No position.

Proposed region: unknown; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: None listed.

## 18:05–18:07

Spawn-in on the lower circular plaza, facing the central wide stairs and the domed entrance.

Proposed region: Tower Plaza, The Last City, Earth (HUD banner); native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The region is set by the HUD banner. No map bubble applies.

## 18:08–18:12

Short detour left across the lawn to the outer railing overlooking the city and Traveler, next to a parked jumpship.

Proposed region: Tower Plaza; native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Distances cannot be measured from the frames.

## 18:13–18:29

The player returns over the circular plaza, climbs the central stairs (1097–1099) and walks across the upper courtyard past the vendor kiosks toward the domed entrance under the spire, following the waypoint.

Proposed region: Tower Plaza; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The player is still outdoors at the end of the clip and has not visibly entered the hall.

## Final visible location

```json
{
  "time_seconds": 1109,
  "region": "Tower Plaza, The Last City, Earth (HUD banner at 1086\u20131092)",
  "map_bubble": null,
  "visible_landmarks": [
    "Domed entrance under the central white spire with flanking side stairs",
    "Waypoint diamond at the entrance",
    "Blue-and-white pillar kiosk and crate at right with a character tagged 'Duffy'",
    "Upper paved courtyard above the central wide stairs"
  ],
  "player_xyz": null,
  "uncertainty": [
    "Not part of the mission atlas, so no bubble or XYZ applies.",
    "The player has not yet visibly entered the Hall of Guardians."
  ]
}
```

