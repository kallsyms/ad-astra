# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 14:50–14:57

Fight from the metal platform toward a pale diagonal support, then turn right toward a second support while tracking a Psion.

Proposed region: The Legion’s Keep; native map: 28; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Regional assignment follows provisional continuity and later arena landmarks; the individual supports are not registered to authored coordinates.

## 14:58–15:09

Move around the tall dark crate on the upper platform, glance down toward a body, and repeatedly peek toward dark blocks and the pale-topped block below.

Proposed region: The Legion’s Keep; native map: 28; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The crate and combat positions lack exact atlas matches.

## 15:10–15:18

Look right along the wall, aim down across the lower cover, turn toward a close Psion, then return to the blocks ahead while beginning to advance.

Proposed region: The Legion’s Keep; native map: 28; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Camera turns obscure the exact footpath around the crate.

## 15:19–15:28

Pass the freestanding panel, cross onto sand, and climb the shallow rocky approach. Turn right toward the steps, upright panels, and white pillar. S014 and S032 are possible broad approach-volume associations, not demonstrated crossings.

Proposed region: The Legion’s Keep; native map: 28; confidence: low.

Source feature candidates: S014, S032.
Controller/resource references: f305afe6:29:50, 33ccb0f0:29:51.

Uncertainty: The atlas contains authored volume footprints rather than floor geometry.; Neither sensor acceptance nor a precise entry time can be inferred from this ascent.

## 15:29–15:36

Fight uphill beside the central steps, with leaning panels and pale cover ahead and the large white pillar to the right. Shift the view between elevated enemies and the central platform.

Proposed region: The Legion’s Keep; native map: 28; confidence: medium.

Source feature candidates: S364.
Controller/resource references: f305afe6:4:43.

Uncertainty: S364 is a plausible identification of the distinctive pillar, supported more strongly by its later relationship to the console; it does not locate the player.

## 15:37–15:46

Move left along the enclosing wall and ascend the sandy side lane behind leaning panels, then advance while fighting opponents ahead.

Proposed region: The Legion’s Keep; native map: 28; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No supplied identifier securely identifies this particular lane or cover panel.

## 15:47–15:56

Remain in the upper sandy lane, tracking a close airborne opponent and then aiming toward smaller enemies beside pale cover and upright panels.

Proposed region: The Legion’s Keep; native map: 28; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Combat camera motion prevents a continuous reconstruction of player translation.

## 15:57–16:03

Turn back toward the central pillar and body-strewn arena, then follow the raised perimeter past white machinery. Approach the shorter circular-faced structure beside the taller pillar.

Proposed region: The Legion’s Keep; native map: 28; confidence: medium.

Source feature candidates: S360, S364, S367.
Controller/resource references: 33ccb0f0:4:32, f305afe6:4:43, f305afe6:4:46.

Uncertainty: The taller-pillar and eye-console arrangement supports a cluster-level match; individual visible subcomponents remain ambiguous.

## 16:04–16:12

Stand close to the shorter structure's circular face, adjust the view around its edge, recenter on it, and deploy Ghost. Candidate authored console placements S361 and S362 are nearly coincident and share the eye-console device group.

Proposed region: The Legion’s Keep; native map: 28; confidence: medium.

Source feature candidates: S019, S023, S360, S361, S362, S367.
Controller/resource references: 33ccb0f0:4:32, 33ccb0f0:4:36, 33ccb0f0:4:43, f305afe6:4:46.

Uncertainty: The prompt and deployment do not distinguish button_b from button_c.; Activity points and object origins are not measured player positions.

## 16:13–16:23

Back slightly away from the console and hold the circular face in view while Ghost moves around it and the central lens opens.

Proposed region: The Legion’s Keep; native map: 28; confidence: medium.

Source feature candidates: S360, S361, S362, S367.
Controller/resource references: 33ccb0f0:4:32, 33ccb0f0:4:36, 33ccb0f0:4:43, f305afe6:4:46.

Uncertainty: The exact interaction stage and active console variant are unresolved.

## 16:24–16:32

Look upward and shift the framing to include the taller pillar and shorter console together. Watch the beam linking their circular faces.

Proposed region: The Legion’s Keep; native map: 28; confidence: medium.

Source feature candidates: S363, S364, S366, S367.
Controller/resource references: f305afe6:4:42, f305afe6:4:43, f305afe6:4:45, f305afe6:4:46.

Uncertainty: Names and relative authored placement support these candidate associations, but rendered assets and component ownership are not supplied.; Some apparent displacement may be camera rotation rather than player translation.

## 16:33–16:49

Keep looking upward at the taller pillar as its cables release and upper blocks separate, float, and dissolve. End facing the remaining shaft and small luminous remnant.

Proposed region: The Legion’s Keep; native map: 28; confidence: medium.

Source feature candidates: S364, S365, S366.
Controller/resource references: f305afe6:4:43, f305afe6:4:44, f305afe6:4:45.

Uncertainty: S365 is authored above the pillar base, making it a candidate for the upper assembly; its precise visual identity is unverified.; No player coordinates or exact final orientation are registered.

## Final visible location

```json
{
  "time_seconds": 1009,
  "region": "The Legion\u2019s Keep",
  "map_bubble": 28,
  "visible_landmarks": [
    "Remaining tall white pillar shaft",
    "Small luminous grid-like remnant above the shaft",
    "Large dark structure to the left",
    "Open dark sky behind the transformed assembly"
  ],
  "player_xyz": null,
  "uncertainty": [
    "The player appears to remain near the eye-console area while looking upward, but exact position and orientation are unregistered.",
    "No mission completion or subsequent objective state is visible.",
    "The interval ends before the transformation's later consequences can be assessed."
  ]
}
```

