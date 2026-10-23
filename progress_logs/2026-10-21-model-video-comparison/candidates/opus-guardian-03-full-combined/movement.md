# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 04:50–05:14

Cinematic camera only: an optic POV, the alien group on rocky ground, then the low camera beside wrecks along the long industrial wall as the Ghost approaches and opens its field.

Proposed region: Cosmodrome highway outside wall (supplied alias; visual resemblance only); native map: None; confidence: low.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Letterboxed cinematic. The camera is not the player and has no registered pose.

## 05:18–06:04

Stationary first-person rez POV beside a rusted vehicle in the car field. The wall runs along the right and toward the background, with the sphere-stacked tower on it. The Ghost hovers ahead, then flies toward the wall and out of view. The camera only looks around (hand inspection, pan right toward the wall).

Proposed region: Cosmodrome highway outside wall (supplied alias); native map: 14; confidence: low.

Source feature candidates: G086, G141, G060, G106, G168.
Controller/resource references: none.

Uncertainty: The candidate rez area is tv_player_rez G086 (map 14, key 3c2f5ed5:58:72, X≈371–389, Y≈-982 to -937, base z≈6.6). It overlaps tv_first_obj G060 and tv_music_cue_start G106 (map -1), and the o_ghost_ab_int origin G141 is at (379.7, -958.9, 11.8). The wall would then lie ~140–160 units north (+Y) near the tv_in_wall volumes, consistent with the wall seen ahead and right, but this is not registered.; The intro skeleton G168 at (340.2, -912.7, 2.7) is another nearby authored landmark. The rusted vehicle in view cannot be matched to it.; The scene could be a scripted camera, not the live player camera.

## 06:12–06:24

The player walks forward from the rez area along the snowy dirt path and between rows of rusted cars toward the ENTER THE WALL waypoint on the wall facade.

Proposed region: Cosmodrome highway outside wall (supplied alias); native map: 14; confidence: low.

Source feature candidates: G050, G048, G049, G066, G067, G087, G057.
Controller/resource references: 992bb471:5:4, 3c2f5ed5:5:3.

Uncertainty: The tv_ab family (G050/G066 tv_ab, G048/G067 tv_ab_1, G049 tv_ab_2) spans the band between the rez area and the wall. Which of them the player crossed is unknown.; The objective nav point is G057 (375.7, -796.6, 13.4). Matching the on-screen diamond to it is plausible but unregistered.

## 06:25–06:32

The player crosses the concrete apron at the wall base past sheds and an arrow sign, enters a doorway with a collapsed green door, and goes inside the wall.

Proposed region: Wall entrance (visual); map-14 alias context; native map: 14; confidence: low.

Source feature candidates: G087, G071, G069, G104, G107.
Controller/resource references: 992bb471:5:5.

Uncertainty: Candidate volumes: tv_toward_wall G087 (X 323–356, Y -835 to -810); obj_m0_phase00_m1 trigger G071 (X 315–376, Y -822 to -789); tv_in_wall G069 (X 316–330, Y -823 to -794); tv_in_wall_2 G104 and tv_music_in_wall G107 (map -1, unresolved scope). The door is not registered to any of them.

## 06:33–06:42

The player climbs interior stairways and narrow corridors, then walks out onto a railed catwalk in a large orange-lit hall with slanted windows and big yellow pipes. FIND A WEAPON is shown.

Proposed region: Inside the wall (visual); native map: None; confidence: low.

Source feature candidates: G056, G111, G070, G023.
Controller/resource references: 3c2f5ed5:5:9, 992bb471:5:12.

Uncertainty: The bubble handoff from map 14 to map 3 is not observed. The get_weapon nav point G056 (410.8, -794.4, 18.5) and weapon origin G111 lie east (+X) of the entrance volumes, consistent with traversing east inside the wall but unregistered.

## 06:43–06:49

With the flashlight vignette and radar active, the player crosses a catwalk landing and climbs a staircase toward panels, then looks up at a cross-braced steel lattice. The location banner reads THE BREACH.

Proposed region: The Breach (HUD banner); native map: None; confidence: low.

Source feature candidates: G089, G090, G023.
Controller/resource references: 3c2f5ed5:5:10, 3c2f5ed5:5:36.

Uncertainty: Candidates: tv_fallen_above G089 (map -1, X 327–342, Y -805 to -792, z 10–18), tv_flashlight G090 (map -1, X 346–384, Y -809 to -788, z 12–23), and sov_breach G023 (map 3, X 310–431, Y -803 to -741). All are plausible but none is registered. Map -1 scope is unresolved.

## Final visible location

```json
{
  "time_seconds": 409,
  "region": "The Breach (HUD banner), inside the wall",
  "map_bubble": null,
  "visible_landmarks": [
    "cross-braced steel lattice and a vertical cylindrical column overhead",
    "top of an interior staircase with rusty panels",
    "flashlight vignette; radar with red wedge at top"
  ],
  "player_xyz": null,
  "uncertainty": [
    "Likely in the map-3 Breach area near tv_fallen_above G089 / tv_flashlight G090 / sov_breach G023, but this is unregistered. Map 3 is a candidate, not confirmed."
  ]
}
```

