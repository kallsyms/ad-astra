# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 18:10–18:15

On high ground near a ledge and tall tank where the boss died, then turning toward the drops and the grated walkway.

Proposed region: Warbase boss area (inferred from previous context); native map: 28; confidence: low.

Source feature candidates: S021, S016.
Controller/resource references: 33ccb0f0:44:75, f305afe6:58:116.

Uncertainty: pf_kill_boss nav point S021 (37.9,143.7,120.5) and kv_boss_arena S016 are name-based anchors only. The kill position is not registered

## 18:16–18:24

Across the grated walkway into the sandy crater with blue containers and Vex cubes, collecting drops and an ammo box.

Proposed region: Crater/lot beside the pillar platform (inferred); native map: 28; confidence: low.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No supplied feature identifies the crater

## 18:25–18:43

Up the stairs past white containers onto the stone platform, stopping at the spiked pillar socket. A beam joins it to the neighbouring sphere block. The player stays still while the Ghost works the socket.

Proposed region: Spiked eye pillar (inferred); native map: 28; confidence: medium.

Source feature candidates: S367, S360, S361, S362, S019, S023, S363, S364, S012.
Controller/resource references: f305afe6:4:46, 33ccb0f0:4:32, 33ccb0f0:4:36, 33ccb0f0:4:43, 33ccb0f0:44:68, 33ccb0f0:44:80, f305afe6:4:42, f305afe6:4:43, f305afe6:58:108.

Uncertainty: o_minotaur_eye S367 (-33.3,115.0,122.8), o_minoeye_cage S360, button placements S361/S362 and nav points S019/S023 cluster at about (-33.7,115.0,122). This match rests on names plus the observed Ghost-socket interaction and eye state change; Beam is name-consistent with o_laser S363 / vex_pillar S364 about 29 units east; the endpoints are not registered; button_b and button_c share one position, so which one was active is unknown; tv_boss S012 lies at x -45.8..-35, adjacent. Entry is unverified

## 18:44–18:56

During the countdown, down from the pillar platform onto the sand past bodies to a green item, then past a large white Vex dome on a ringed metal platform with a red cable.

Proposed region: Warbase lot around the pillars (inferred); native map: 28; confidence: low.

Source feature candidates: S364, S366.
Controller/resource references: f305afe6:4:43, f305afe6:4:45.

Uncertainty: The Vex dome and red cable fit vex_pillar S364 / o_cable S366 only by appearance and name. This is not registered

## 18:57–19:14

Across the sandy lot to the blue double doors, onto the white-edged dark pad, past the ring-socket crate and white container, up the grated ramp panels to a ledge above an orange-lit open hatch.

Proposed region: Warbase outskirts (unresolved); native map: None; confidence: low.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No supplied feature identifies the doors, pad or hatch. The player may have stayed in map 28 or crossed into another bubble

## 19:15–19:16

Fade to dark or a transition. There is no in-world location.

Proposed region: unknown; native map: None; confidence: low.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Transition type unknown

## Final visible location

```json
{
  "time_seconds": 1154,
  "region": "Warbase outskirts above an orange-lit open hatch (unresolved)",
  "map_bubble": null,
  "visible_landmarks": [
    "ledge overlooking an open hatch with orange interior",
    "Cabal base wall with pylons behind",
    "grated ramp panels just passed"
  ],
  "player_xyz": null,
  "uncertainty": [
    "The screen fades at 1155, and it is unclear whether the hatch was entered",
    "Map 28 is likely but not confirmed"
  ]
}
```

