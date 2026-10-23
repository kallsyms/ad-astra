# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 01:30–01:37

The player pivots between a low round industrial structure and metal barricades, then approaches the covered passage while fighting. Scablands is supported by the supplied continuity and the later Nav Mode label, rather than an exact landmark registration.

Proposed region: Scablands; native map: 1; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No specific trench or gate volume can be assigned to this position.

## 01:38–01:42

The player crosses beneath the illuminated canopy between red-banded supports and exits through its opposite sandy opening. S061 is a candidate contextual association with the authored gate-low encounter, not an established occupied volume.

Proposed region: Scablands; native map: 1; confidence: low.

Source feature candidates: S061.
Controller/resource references: 61f2c2cd:28:73.

Uncertainty: S061 is pf_simple_gate_low._trigger_volume, source 80d1238f, resource 61f2c2cd:58:170.; Its family-28 occupancy monitor has config 80d123ad, phase 811c9dc5, scope state 295069d0/map 1/index 0.; The name and covered geometry are compatible, but the rendered atlas provides no registered canopy or camera pose.

## 01:43–01:57

Outside the canopy, movement stays around the base of a cylindrical tower and adjoining tall metal wall, with short advances and turns during close combat.

Proposed region: Scablands; native map: 1; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The tower and wall are not registered to authored origins or volume vertices.

## 01:58–02:09

The player approaches the circular-fitting crates and adjacent ramp, then looks up toward a bannered elevated walkway. The visible elevated combat provides a possible gate-bridge association.

Proposed region: Scablands; native map: 1; confidence: low.

Source feature candidates: S059.
Controller/resource references: 61f2c2cd:28:72, 61f2c2cd:1:28.

Uncertainty: S059 is pf_simple_gate_bridge._trigger_volume, source 80d1238f, resource 61f2c2cd:58:150.; Family-28 monitor index 72/config 80d123ac and family-1 squad index 28/config 80d12452 share phase 811c9dc5 and scope state 295069d0/map 1/index 0.; These are candidates only; S059 overlaps other gate volumes and does not encode the visible walkway surface.

## 02:10–02:21

The player presses along the wall beneath the walkway, looks up at its lip, then fights on or beside adjoining metal flooring before turning toward the rock-backed perimeter.

Proposed region: Scablands; native map: 1; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Elevation changes are visually suggested but no jump arc, platform height, or active collision is registered.

## 02:22–02:42

Movement concentrates around a dark recess beneath layered rock and a sandy pocket containing small metal cover units. The player looks down into the pocket, moves around its front, turns back toward the recess, and finishes the handgun engagement in the open.

Proposed region: Scablands; native map: 1; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The recess is not confidently identified with a package landmark.; Visible enemy movement cannot be assigned to a specific squad controller.

## 02:43–02:51

The player leaves the industrial pocket along a sand path between rock walls, passes a pale upright rock or dead trunk and a rectangular sign-like fixture, then stops near the natural opening to open Nav Mode and mount a vehicle.

Proposed region: Scablands; native map: 1; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: High confidence applies to the named region and visible route, not coordinates or sensor membership.

## 02:52–02:58

The vehicle follows the narrow winding canyon from the Scablands side toward the eventual Rubicon banner. The subtitle-bearing portion is associated with candidate sequence volume S040 through its controller reference, not through measured vehicle position.

Proposed region: Scablands–Firebase Rubicon transition; native map: None; confidence: medium.

Source feature candidates: S040.
Controller/resource references: 3d68033c:5:6.

Uncertainty: S040 is tv_seq_d_o1_s03, resource 3d68033c:58:43, source 80d0bbad, map -1 unresolved.; Sequence controller 3d68033c:5:6 has config 80d0bb8c, phase 811c9dc5, placement map -1, and multiple placement scopes including maps 1 and 20.; Neither the controller scope nor the subtitle identifies the exact canyon crossing point.

## 02:59–03:04

The rider emerges onto an open sandy slope beside a tall right-hand rock face, dismounts, and proceeds toward a Psion. The Firebase Rubicon banner supports region-scale map 20 association. S024 is the authored Rubicon goto nav point, not a measured arrival position.

Proposed region: Firebase Rubicon; native map: 20; confidence: high.

Source feature candidates: S024.
Controller/resource references: 33ccb0f0:29:44, 33ccb0f0:55:87.

Uncertainty: S024 is 33ccb0f0:44:83 from source 80d0bb84.; The phase_1_rubicon_goto player trigger, family 29/index 44/config 80d0069e, references bubble-reference family 55/index 87/config 80d0069f; both are phase 2ce0643f, scope state 06c81f49/map 20/index 0.; The banner does not prove crossing S024 or any exact volume boundary.

## 03:05–03:16

The player rounds the large boulder and follows the descending sandy channel between rocks, fights Psions near the right wall, and passes their bodies and a glowing pickup. S303 is a candidate encounter-area association only.

Proposed region: Firebase Rubicon; native map: 20; confidence: medium.

Source feature candidates: S303.
Controller/resource references: 21709520:29:47.

Uncertainty: S303 is tv_psions, resource 21709520:58:57, source 80d1a7e6.; Its family-29 player trigger index 47/config 80d1a7ec has phase 811c9dc5, scope state 06c81f49/map 20/index 0.; The actor type and region make it relevant, but do not prove the player entered this volume or that it spawned these actors.

## 03:17–03:29

The player advances between upright rocks toward a low illuminated metal bunker, uses the right rock during a reload, then approaches the bunker edge and defeated Phalanx. No finer authored landmark match is established.

Proposed region: Firebase Rubicon; native map: 20; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: High confidence is limited to regional continuity and the visible approach.; The bunker is not registered to a particular authored squad, objective point, or trigger.

## Final visible location

```json
{
  "time_seconds": 209,
  "region": "Firebase Rubicon",
  "map_bubble": 20,
  "visible_landmarks": [
    "Low metal bunker with illuminated roof edge",
    "Sandy approach containing a defeated armored enemy",
    "Upright rocks beside the bunker",
    "Layered rock wall and elevated rectangular sign-like fixture",
    "Dunes beyond the nearby structures"
  ],
  "player_xyz": null,
  "uncertainty": [
    "Region-scale identity follows the 179\u2013180 banner and uninterrupted visible movement.",
    "The bunker and player position are not registered to exact authored geometry.",
    "The last visible Phalanx defeat does not establish complete encounter clearance.",
    "LOCATE THE SPIRE has appeared, but no completion of that objective is shown.",
    "The state at 210 seconds is unseen."
  ]
}
```

