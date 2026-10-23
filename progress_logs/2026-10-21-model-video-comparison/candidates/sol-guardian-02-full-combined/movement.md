# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 03:10–03:35

Black presentation supplies no physical path, camera position or destination. The temporary notice and changing indicator do not localize the player.

Proposed region: unknown; native map: None; confidence: low.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Continuity notes also leave this location unresolved; their earlier event IDs are not used as current evidence.

## 03:36–03:48

The cinematic fades into the captioned Cosmodrome landscape and reveals the horizon below the clouds. This locates the depicted setting broadly, before the highway landmarks become clear.

Proposed region: Cosmodrome, Old Russia, Earth; native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: 992bb471:6:1, 992bb471:6:2.

Uncertainty: Controller IDs are competing intro playback candidates, not identified active controllers.; The regional caption alone does not resolve a native map bubble.

## 03:49–04:11

From an elevated outlook the cinematic camera tracks right, bringing broken highway edges, trees, rows of wrecked cars and finally a damaged overhead sign into view.

Proposed region: Cosmodrome highway outside wall; native map: 14; confidence: medium.

Source feature candidates: none.
Controller/resource references: 992bb471:6:1, 992bb471:6:2.

Uncertainty: Map 14 is a contextual cinematic-setting association supported by the index and subsequent wall-side imagery, not a measured camera or player registration.; The rendered atlas has no environment surfaces matching individual cars, trees or the sign.

## 04:12–04:14

A cut relocates the viewpoint below two broken elevated roadway ends, with streetlights and wrecked vehicles above.

Proposed region: Cosmodrome highway outside wall; native map: 14; confidence: medium.

Source feature candidates: none.
Controller/resource references: 992bb471:6:1, 992bb471:6:2.

Uncertainty: No continuous route from the preceding elevated camera is recoverable.

## 04:15–04:26

Ground-level shots pass an overturned vehicle beside a concrete barrier, then look across the car field toward trees and a distant rounded tower. A massive wall becomes visible along the right side.

Proposed region: Cosmodrome highway outside wall; native map: 14; confidence: medium.

Source feature candidates: none.
Controller/resource references: 992bb471:6:1, 992bb471:6:2.

Uncertainty: Cuts and changing camera angles prevent a continuous metric path.; No authored trigger boundary can be placed against these landmarks.

## 04:27–04:37

An overhead shot crosses a strip between cars, followed by a lower view across car roofs. The drone moves left to center in the lower view and then leaves the frame.

Proposed region: Cosmodrome highway outside wall; native map: 14; confidence: medium.

Source feature candidates: none.
Controller/resource references: 992bb471:6:1, 992bb471:6:2.

Uncertainty: The drone's path is visible only in projection and is not the player's path.; Gameplay Ghost actor and performance controllers belong to a different supplied state scope and are not assigned to this cinematic drone.

## 04:38–04:46

The camera holds beside the van's open side and front compartment, where skeletal remains are visible. The drone approaches the compartment, hovers near it, then comes toward the camera and exits view.

Proposed region: Cosmodrome highway outside wall; native map: 14; confidence: medium.

Source feature candidates: G168.
Controller/resource references: 992bb471:4:0, 992bb471:6:1, 992bb471:6:2.

Uncertainty: G168 is a candidate correspondence for the visible skeleton, supported by its intro scope and object type; its exact visual identity is unverified.; The authored skeleton origin is not the van's measured position, camera position or player position.

## 04:47–04:50

An optical vignette pans across pale ground, vegetation and wrecks under purple circular graphics. No camera-to-map transform or travel direction can be recovered.

Proposed region: Cosmodrome highway outside wall; native map: 14; confidence: low.

Source feature candidates: none.
Controller/resource references: 992bb471:6:1, 992bb471:6:2.

Uncertainty: Association with the preceding drone is inferred from editing.; The optical view does not establish entry into a scan volume.

## 04:51–04:59

The viewpoint faces three armed figures positioned among wrecks, with trees and distant tower forms behind them. Their posture changes are local to the shot; the camera then moves away toward sky and a tree.

Proposed region: Cosmodrome highway outside wall; native map: 14; confidence: medium.

Source feature candidates: none.
Controller/resource references: 992bb471:6:1, 992bb471:6:2.

Uncertainty: No supplied actor placement is independently matched to these figures.; Their position relative to the van or drone cannot be measured across the cuts.

## 05:00–05:07

The camera advances through the wreck field with the large wall on the left, a pale rocky path ahead, and cars and trees to the right. The drone hovers ahead and subsequently approaches as the camera tilts upward.

Proposed region: Cosmodrome highway outside wall; native map: 14; confidence: medium.

Source feature candidates: none.
Controller/resource references: 992bb471:6:1, 992bb471:6:2.

Uncertainty: Facing along the wall does not establish crossing G087, G069 or any objective volume.; No playable viewpoint or input-driven movement is established.

## 05:08–05:09

The upward-facing camera closes on the opening drone against the sky, with the upper wall behind and below it. Its separated shell pieces surround the luminous center.

Proposed region: Cosmodrome highway outside wall; native map: 14; confidence: medium.

Source feature candidates: none.
Controller/resource references: 992bb471:6:1, 992bb471:6:2.

Uncertainty: The depicted location remains a cinematic setting association.; Neither the camera nor a player body is registered to the authored resurrection volume.

## Final visible location

```json
{
  "time_seconds": 309,
  "region": "Cosmodrome highway outside wall",
  "map_bubble": 14,
  "visible_landmarks": [
    "Upper portion of the massive panelled wall",
    "Sky above the wall",
    "Drone with separated shell pieces and a luminous blue central field"
  ],
  "player_xyz": null,
  "uncertainty": [
    "This is the depicted cinematic setting, not a registered player location.",
    "The camera remains in letterboxed presentation without a gameplay HUD.",
    "The opening effect has not visibly completed and no control handoff or revived body is shown.",
    "No exact correspondence to G086 or another authored volume is established."
  ]
}
```

