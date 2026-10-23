# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 06:30–06:38

Climbs the sandy cable-lined approach, with the tower ahead-left and layered rock on the right, then bends toward the tower's right corner. The continuous tower-to-terminal route and the later Rubicon Wastes label support map 14. Candidate destination S025 is phase_3_mesa_goto.pf_objective_goto._nav_point, key 33ccb0f0:44:88, source 80d0bb84; it is an authored objective point, not a measured player position. The opening subtitle also matches the sequence associated with S043, tv_seq_d_o1_s06, key 3d68033c:58:46, source 80d0bbad.

Proposed region: Rubicon Wastes; native map: 14; confidence: medium.

Source feature candidates: S025, S043.
Controller/resource references: 33ccb0f0:32:3, 3d68033c:5:9.

Uncertainty: Region attribution is retrospective from the continuous route, the label at 469, and supplied aliases.; Neither the cable nor the rock outcrop has an independently identified authored object.; No entry into S043 is measured; the subtitle is already underway at 390.

## 06:38–06:47

Approaches the tower-base wall and circular-faced machinery, looks left toward the ramp, then turns right toward the adjacent rock pocket. S176, sp_simple_tower1._trigger_volume, key 77e0c26a:58:120, source 80d12ced, is a candidate broad tower-area volume because it encloses both tower objective anchors. Its occupancy monitor is family 28, key 77e0c26a, index 64, config 80d12d04, phase 811c9dc5, scope map 14/state fada0975/index 0.

Proposed region: Rubicon Wastes; native map: 14; confidence: medium.

Source feature candidates: S176.
Controller/resource references: 77e0c26a:28:64.

Uncertainty: Association is to the tower vicinity; the wall, equipment, and rock pocket are not individually registered.; Authored volume extent does not establish player occupancy, encounter activation, or collision.

## 06:48–06:55

Faces the rock pocket while fighting, with the ramp edge to the left, then turns toward the ramp during the reload. This remains the same visible tower vicinity associated provisionally with S176; there is no evidence of crossing a new authored boundary during the turn.

Proposed region: Rubicon Wastes; native map: 14; confidence: medium.

Source feature candidates: S176.
Controller/resource references: 77e0c26a:28:64.

Uncertainty: Small movements cannot be metrically reconstructed.; The Phalanx group cannot be assigned to a particular squad from its screen position.

## 06:56–07:14

Ascends the metal ramp toward the illuminated tower facade in stages, repeatedly aiming uphill and lowering the view behind the ramp edge. Reaches the upper platform by 434, continuing toward the nearby authored tower objective cluster S025/S017. Their source positions are about 2.54 coordinate units apart, supporting a shared destination across separate mission phases.

Proposed region: Rubicon Wastes; native map: 14; confidence: medium.

Source feature candidates: S025, S017, S176.
Controller/resource references: 33ccb0f0:32:3, 33ccb0f0:32:6.

Uncertainty: The ramp and platform do not have identified mesh or collision records.; S178, the tower2 volume, is only about two units tall at authored Z 71.12–73.12, roughly twenty units above the tower objective anchors; the visible ascent does not establish entry into it.; Nearby objective coordinates do not imply simultaneous phase activation.

## 07:15–07:20

Turns along the platform's outer edge toward sandstone and dunes, engages the enemy there, then pivots inward. The relative route remains on the elevated tower platform near the S017/S025 destination cluster.

Proposed region: Rubicon Wastes; native map: 14; confidence: medium.

Source feature candidates: S017, S025.
Controller/resource references: none.

Uncertainty: The outer parapet and enemy position have no independent authored registration.

## 07:21–07:35

Approaches the cream console between tower supports, stops within visible interaction range, deploys Ghost, and remains facing the panel. The strongest authored match is S017, phase_4_mesa.pf_objective_button._nav_point, map 14, key 33ccb0f0:44:61, source 80d0bb84, at authored XYZ [406.535,-144.995,51.344]. S017 and the earlier goto point S025 both lie inside S044's polygon and elevation interval. S044 is tv_seq_d_o1_s07, key 3d68033c:58:47, source 80d0bbad; its associated sequence's subtitle matches the displayed terminal suggestion. The button objective controller is family 32/index 6, config 80d0bb7a; the object slot is family 61/index 91, config 80d0bb7d; both use key 33ccb0f0 and phase a3ff7388.

Proposed region: Rubicon Wastes; native map: 14; confidence: high.

Source feature candidates: S017, S025, S044.
Controller/resource references: 33ccb0f0:32:6, 33ccb0f0:61:91, 3d68033c:5:10.

Uncertainty: High confidence concerns the terminal/objective association, not exact player coordinates.; S017 is an activity point, not the console mesh origin or player feet.; The slot-reference definition does not resolve the visible console's instantiated object.; The objective and slot controllers retain placement map -1 and replicated scopes, including map 14/state fada0975/index 0; these are not independent position measurements.; S044 occupancy and interaction acceptance are distinct unobserved internal events.

## 07:36–07:44

Turns out of the terminal recess, glances back at the supports, and circles toward the platform edge overlooking dunes and the lower field. This is departure from the visually identified S017/S044 vicinity. CROSS THE FIELD appears before the descent.

Proposed region: Rubicon Wastes; native map: 14; confidence: medium.

Source feature candidates: S017, S044.
Controller/resource references: 33ccb0f0:32:9.

Uncertainty: No exact exit from S044 is measurable.; The candidate phase_5_gatehouse_goto objective describes the next destination, not a change of the player's current map.; Controller 33ccb0f0:32:9 is family 32/index 9, phase d44b7882, config 80d0bb66, placement map -1 with replicated scopes.

## 07:45–07:49

Descends from the platform to sand below a rock overhang and faces the downhill waypoint. Navigation at 469 explicitly identifies Rubicon Wastes; the supplied alias maps that region to bubble 14. No authored landing point is identified.

Proposed region: Rubicon Wastes; native map: 14; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The alias is supplied context, not a newly discovered boundary.; Neither landing height nor a native map-entry instant is established.

## 07:50–07:56

Mounts and rides downhill through the sandy field, keeping rocks left and a long illuminated installation right. This is visible travel away from the tower toward the gatehouse objective. S167, sp_simple_garage_ext._trigger_volume, map 14, key 77e0c26a:58:80, source 80d12ced, is a tentative candidate for the installation's exterior vicinity, not a registered crossing. Its family-28 occupancy monitor is 77e0c26a:28:59, config 80d12cff, phase 811c9dc5, scope map 14/state fada0975/index 0.

Proposed region: Rubicon Wastes; native map: 14; confidence: low.

Source feature candidates: S167.
Controller/resource references: 77e0c26a:28:59.

Uncertainty: The visible route is clear, but the installation-to-garage association rests on regional ordering and landmark type without a registered pose.; Passing the installation does not establish entering its volume or activating its encounter.

## 07:57–08:03

Curves away from the installation, winds between rocks, then approaches the emblem-marked fortified entrance past barriers and armored figures. S173, sp_simple_tunnel_front._trigger_volume, map 14, key 77e0c26a:58:102, source 80d12ced, is a tentative entrance-area candidate. The associated occupancy monitor is family 28/index 62, key 77e0c26a, config 80d12d02, phase 811c9dc5, scope map 14/state fada0975/index 0.

Proposed region: Rubicon Wastes; native map: 14; confidence: low.

Source feature candidates: S173.
Controller/resource references: 77e0c26a:28:62.

Uncertainty: Tunnel-front naming and regional ordering support a candidate, not an exact entrance identification.; The interval's endpoint is not established as the boundary between maps 14 and 9.

## 08:04–08:08

Rides into the dim rock-and-metal passage, follows a bend around an obstruction, passes a teammate, and reaches a metal ramp framed by circular ribs. The connection from the Rubicon Wastes exterior toward Iron Line is visible, but no particular authored tunnel segment or boundary is registered.

Proposed region: unknown; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: High confidence applies to relative movement only.; The small S174 tunnel-rear volume cannot be assigned to this bend merely from its name.

## 08:09–08:13

Continues mounted through the ribbed corridor toward vertical lamps and crates, slows among the furnishings, and dismounts. The vehicle remains available through the Ride Sparrow prompt.

Proposed region: unknown; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No supplied geometry identifies a mandatory dismount boundary.; The mounted route is not registered to either native map.

## 08:14–08:21

Runs up the inclined metal corridor along warm floor-edge lights, passing ribs, pipes, debris, and lamps toward its crate-lined end. The Iron Line title starts at the endpoint. This supplies a visible approach interval for the map-9 transition hypothesis without fixing its crossing time.

Proposed region: unknown; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The title may lag native bubble registration.; The Taken notice at 499 is not a location measurement.

## 08:22–08:25

Moves around crates and approaches the circular blue-lit doorway while Iron Line and the respawn restriction are displayed. Map 9 follows the displayed region plus the supplied alias. A relevant authored arrival mechanism is phase_5_gatehouse_goto.pf_objective_goto._player_trigger, family 29/index 46, key 33ccb0f0, config 80d00641, phase d44b7882, map 9/state 3a1e396e/index 0, referencing the gatehouse bubble controller 33ccb0f0:55:92, config 80d00643. The invitation subtitle supplies a separate candidate association to S045, tv_seq_d_o2_s01, key 3d68033c:58:48, source 80d0bbad; S045 retains unresolved map -1.

Proposed region: Iron Line; native map: 9; confidence: medium.

Source feature candidates: S045.
Controller/resource references: 33ccb0f0:29:46, 33ccb0f0:55:92, 3d68033c:5:13.

Uncertainty: The displayed map context does not resolve S045's native map scope.; No registered position demonstrates an S045 crossing or a bubble report at these timestamps.; The circular doorway has not been matched to an authored door object.

## 08:26–08:29

Passes into the larger rocky passage, looks left beneath dark overhanging forms, then faces along the dirt route toward the waypoint ahead-right. The plausible next authored destination is the map-9 gatehouse cluster: S026, phase_5_gatehouse_goto nav point; S020, phase_6_gatehouse trigger-wall nav point; and S022, phase_6_gatehouse button-door nav point, all from source 80d0bb84 and clustered near authored XYZ [41.3,-91.5,61.9]. These are candidate destinations, not the player's position or identified objects in the current view.

Proposed region: Iron Line; native map: 9; confidence: medium.

Source feature candidates: S026, S020, S022.
Controller/resource references: 33ccb0f0:32:13, 33ccb0f0:29:47, 33ccb0f0:32:19.

Uncertainty: The waypoint's exact target is not independently registered.; The phase-6 controllers use phase 59f177c7; the family-29 trigger has map-9 scope, while family-32 objective placements retain map -1 and replicated scopes.; The player has not been shown reaching the clustered gatehouse activity points.; Movement after 509 is unseen.

## Final visible location

```json
{
  "time_seconds": 509,
  "region": "Iron Line",
  "map_bubble": 9,
  "visible_landmarks": [
    "Rocky passage beyond the circular blue-lit doorway",
    "Dark overhanging forms across the ceiling and left side",
    "Illuminated rough rock on the left",
    "Dirt route and scattered rubble ahead",
    "Small upright lights against the right rock wall",
    "Objective waypoint farther ahead-right"
  ],
  "player_xyz": null,
  "uncertainty": [
    "Map 9 is associated through the recently displayed Iron Line title and supplied alias, not a registered player pose.",
    "The player is visibly beyond the entrance, but occupancy of S031 or arrival at S020/S022/S026 is not established.",
    "The circular doorway and destination gate have not been registered to specific authored object instances.",
    "The gate named by the current objective is not conclusively visible.",
    "The 510-second endpoint is unseen."
  ]
}
```

