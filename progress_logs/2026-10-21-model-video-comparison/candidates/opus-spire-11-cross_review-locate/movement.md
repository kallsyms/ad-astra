# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 18:10–18:14

The player stands on raised ground with a grated walkway and ledge in front. A tall tank and a crate wall are visible where the boss broke apart. The view turns toward the drops and the walkway (1093–1094).

Proposed region: The Legion's Keep (map 28 alias, given as context; the partial 'THE LEGION'S…' text at 1092 fits it); native map: 28; confidence: low.

Source feature candidates: S021, S005.
Controller/resource references: 33ccb0f0:44:75, 33ccb0f0:32:37, 33ccb0f0:61:107, f305afe6:44:113.

Uncertainty: S021 (pf_kill_boss nav point, 37.9,143.7,120.5) and S005 (ap_ogre_announce, 38.3,143.4,124.4) only anchor the boss objective by name. The boss death point and player position are not registered; Correction to the prior entry: S016 kv_boss_arena (f305afe6:58:116) has no controllers and a floor at z 126.8, above S021's z 120.5. It is likely an upper-airspace volume and should not be cited as the player's location; Map 28 rests on the phase_8 bubble_reference 33ccb0f0:55:104 'warbase', the map-28 placement of the phase_8 objects and the banner fragment. The view is not registered

## 18:15–18:24

The player crosses the grated walkway with the waypoint marker ahead (1097–1098), drops into a sandy crater with blue barrel containers and Vex cubes, and walks over drops and a white ammo box among Cabal bodies.

Proposed region: The Legion's Keep (alias; inferred); native map: 28; confidence: low.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No supplied feature identifies the crater; Horizontal distance from S021 to the eye cluster (S367) is about 77 units, and the run took about 13 s (1095–1108). That is consistent with a direct run but does not register the path

## 18:25–18:27

The player climbs out of the crater past stairs and white containers onto the stone platform. The waypoint diamond sits over the socket pillar (1107).

Proposed region: Eye pillar platform (inferred); native map: 28; confidence: low.

Source feature candidates: S019, S023.
Controller/resource references: 33ccb0f0:44:68, 33ccb0f0:44:80.

Uncertainty: The waypoint is consistent with the button_b/button_c nav points at (-33.96,114.99,121.86). Both points share the same position, and their quaternions are sign-flipped copies, so they encode the same rotation. The marker therefore cannot tell which objective is active

## 18:28–18:46

The player is at the Ghost socket on the stone pillar and stays nearly still from 1109 to 1123 while the Ghost works the socket and the sphere changes state. The pillar is still in view through the start of MISSION COMPLETE, and at 1126 the view pulls back.

Proposed region: Eye socket pillar, warbase (inferred); native map: 28; confidence: medium.

Source feature candidates: S367, S360, S361, S362, S019, S023, S012, S363.
Controller/resource references: f305afe6:4:46, 33ccb0f0:4:32, 33ccb0f0:4:36, 33ccb0f0:4:43, 33ccb0f0:44:68, 33ccb0f0:44:80, f305afe6:58:108, f305afe6:29:51, f305afe6:4:42.

Uncertainty: S367 o_minotaur_eye (-33.33,114.99,122.77), S360 o_minoeye_cage (-32.95,114.92,121.72) and the S361/S362 placements (-33.72,114.98,122.64) lie within about 1.1 units of each other. The match rests on names plus the Ghost-deploy prompt and the sphere state change; Scope distinction missed before: S363–S367 belong to 'specops_warbase_key' under key f305afe6 with the unset phase hash 811c9dc5 (static layer). S360–S362 are phase_8_warbase objects under 33ccb0f0 (phase 5cd3a17b). No supplied edge links them; S363 o_laser (-3.95,114.99,122.77) shares y and z exactly with o_minotaur_eye and sits about 29.4 units away along +x. That fits an authored laser aimed at the eye, but the 1108 beam looks short, between two adjacent blocks, so the visible beam is not registered to S363; S012 tv_boss (x -45.8..-35.0, y 111.5..122.9, z 120.3..125.3; pt_boss f305afe6:29:51) starts about 1.7 units west of the eye origin. The player may have stood inside it while interacting, but the facing convention and player position are unregistered; In 1108 two sphere blocks are visible, so which one is the interacted socket is somewhat ambiguous

## 18:47–18:52

The player drops off the pillar platform onto sand past a dead Cabal and approaches the green glowing drop by stacked dark crates. A stone block and grated ramp are visible at 1132.

Proposed region: Warbase lot below the eye platform (inferred); native map: 28; confidence: low.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No feature identifies this lot

## 18:53–18:57

The player passes a white Vex dome block on a metal ring platform, with a red cable on the ground and Cabal bodies nearby, then turns toward a lamp arm and blue doors.

Proposed region: Warbase lot (inferred); native map: 28; confidence: low.

Source feature candidates: S364, S366, S018.
Controller/resource references: f305afe6:4:43, f305afe6:4:45, 33ccb0f0:44:62.

Uncertainty: S364 vex_pillar (-4.77,114.09,122.65) and S366 o_cable (-2.79,115.13,114.72) fit by appearance and name only. The phase_7_5 ascend nav point S018 (-2.81,115.15,117.84) is almost on top of o_cable, so if this is the vex_pillar the player is at the earlier ascend location; Alternative: the dome is the eye pillar seen from below, or generic Vex scenery. The 1108 ring platform under the socket blocks looks similar

## 18:57–19:14

The player crosses a sandy lot past dead Legionaries to blue double doors under a lamp arm, then a dark white-edged pad, past a ring-socket crate and a white strapped container, up grated ramp panels to a ledge above an orange-lit open hatch with the Cabal base wall behind.

Proposed region: Warbase outskirts (unresolved); native map: None; confidence: low.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No supplied feature identifies the doors, pad or hatch; About 20 s of running could stay inside map 28's large volumes (for example S008 tv_hardpoint spans about 300×380 units), but this is not registered. A bubble crossing cannot be excluded

## 19:15–19:16

Fade to black, then a dark grey screen with faint curved shapes. There is no in-world location.

Proposed region: unknown; native map: None; confidence: low.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Transition type unknown; frame 1157 not supplied

## Final visible location

```json
{
  "time_seconds": 1154,
  "region": "Warbase outskirts above an orange-lit open hatch (unresolved; probably still The Legion's Keep / map 28)",
  "map_bubble": null,
  "visible_landmarks": [
    "ledge overlooking an open hatch with orange interior",
    "Cabal base wall with pylons and lit windows behind",
    "grated ramp panels just passed",
    "ring-socket crate and white strapped container below (1148\u20131149)"
  ],
  "player_xyz": null,
  "uncertainty": [
    "The screen fades at 1155 and it is unclear whether the hatch was entered",
    "No supplied feature registers this spot; map 28 is likely but not confirmed"
  ]
}
```

