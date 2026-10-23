# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 11:30–11:44

Stationary facing the red round-seal door while the Ghost scans, then turns right toward a second round seal on the same wall.

Proposed region: Iron Line gatehouse (banner confirms Iron Line, Meridian Bay); native map: 9; confidence: medium.

Source feature candidates: S359, S353, S358, S022.
Controller/resource references: 33ccb0f0:4:22, 33ccb0f0:4:12, 33ccb0f0:32:19.

Uncertainty: Matching the door to the button_door/ambush_door/o_m05_ghost cluster around (41,-91,62–64) relies on names and roles plus previous-chunk continuity, not geometric registration

## 11:44–11:49

Through the red girder structure to an opening facing grey barricades, a white pylon and red-lit rock.

Proposed region: Iron Line gatehouse (inferred); native map: 9; confidence: low.

Source feature candidates: S003.
Controller/resource references: none.

Uncertainty: Being inside bubble 9 (tv_bubble S003) is inferred from continuity only

## 11:49–12:17

Holds the opening and the red bulkhead cover beside it, with the red barrel cluster to the right, and fights the Phalanx squad out under the dark overhang near the white structure.

Proposed region: Just beyond the gatehouse opening (inferred); native map: 9; confidence: low.

Source feature candidates: S003.
Controller/resource references: none.

Uncertainty: The Phalanx position cannot be registered to any supplied spawn record; Wave-announce activity points S000–S002 exist in map 9 but no visual ties this fight to them

## 12:18–12:30

Crosses the sandy courtyard past Cabal corpses and wheel stacks, climbs a grated ramp between white pylons, and continues onto a metal walkway into a rock cave.

Proposed region: unknown; native map: None; confidence: low.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No supplied feature can be matched to the courtyard or ramp

## 12:31–12:37

Walks through the large round vault door in the rock, past its blue-lit central seal.

Proposed region: unknown; native map: None; confidence: low.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: mc_door_a/b and mc_door_left/right (S354–S357, z≈76) are door-named origins near the gatehouse; nothing ties them to this vault door

## 12:38–12:53

Through amber-lit corridors and a tunnel room with crates and tyres, out through a doorway in a curved metal wall, and on into a dark railed chamber. The Ghost's 'getting close' subtitle shows at 760.

Proposed region: unknown; native map: -1; confidence: low.

Source feature candidates: S047.
Controller/resource references: 3d68033c:5:23.

Uncertainty: S047 (tv_seq_d_o3_s01, map -1 unresolved, x −35..−2, y −65..−32, z 66–96) is a candidate only because it is the first volume-linked o3 dialogue sequence and lies NW of the gate door at a higher elevation. It is not registered; Map -1 scope is unresolved

## 12:54–13:11

Into the Legion's Keep interior: a blue-grey industrial hall with ledges, climbing up toward a window/opening onto the night exterior.

Proposed region: The Legion's Keep (displayed banner); native map: None; confidence: low.

Source feature candidates: S027.
Controller/resource references: 33ccb0f0:32:23, 33ccb0f0:29:50.

Uncertainty: S027 (phase_7_warbase_goto nav point, map 28, around (35.6,−47.6,97.6)) is a candidate goto point for 'Storm the Keep'. That is a name/role inference, not a match to visible geometry; The banner may be driven by a location volume that was not supplied

## 13:12–13:23

On an outdoor ledge looking at the elevated structure the Ghost calls a bridge; looks up at a huge structure; runs along the walkway to a lit stair doorway and climbs.

Proposed region: Exterior beyond the Keep interior (inferred); native map: -1; confidence: low.

Source feature candidates: S048.
Controller/resource references: 3d68033c:5:24.

Uncertainty: S048 (tv_seq_d_o3_s02, x −5..28, y −45..−11, z 90–115) is a candidate from sequence order only; Map 28 volumes for the bridge (S013, S009, S010) cover a much larger area further north; the player is not shown on the bridge

## 13:24–13:29

Climbs outdoor stairs under the moon to an upper deck with crates. The Ghost announces the Spire straight ahead, and airborne figures appear.

Proposed region: Upper deck after the stairs, approaching the bridge/Spire (inferred); native map: 28; confidence: low.

Source feature candidates: S036, S038.
Controller/resource references: 3d68033c:5:25, 3d68033c:5:26.

Uncertainty: S036 (tv_seq_d_o3_s03, map 28, a diagonal strip from about (15,0) to (69,−29), z 90–115) is the next volume-linked sequence after S048 and lies next to it, NE. The match is sequential inference only; seq_d_o3_s04 refers to volume 3d68033c:58:40, which is named tv_seq_d_o3_s05 (S038); the s04/s05 naming mismatch is unresolved

## Final visible location

```json
{
  "time_seconds": 809,
  "region": "Upper outdoor deck after climbing the stairs beyond the Legion's Keep interior, facing toward the Spire/bridge (inferred)",
  "map_bubble": null,
  "visible_landmarks": [
    "crates and cover blocks on the upper deck",
    "lit doorway or structure ahead",
    "moon in the night sky",
    "large lit angular structure at upper right",
    "two airborne figures above the deck"
  ],
  "player_xyz": null,
  "uncertainty": [
    "Map 28 / S036 is a candidate only, from dialogue-sequence order",
    "Enemies appearing at 809 suggest combat is about to begin; not confirmed"
  ]
}
```

