# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 00:00–00:38

Cinematic and loading only. There is no player-controlled position.

Proposed region: unknown; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: None listed.

## 00:39–00:46

Spawn point in The Barrens: a dune slope next to a flag pole, a Cabal-style supply crate and a sandstone mesa, with ruined towers in haze on the horizon. The player turns in place, then calls up the Ghost menu.

Proposed region: The Barrens (HUD at 46); native map: 18; confidence: medium.

Source feature candidates: S254.
Controller/resource references: 75179c09:58:52.

Uncertainty: Bubble 18 comes from the supplied known_start and the 'THE BARRENS' HUD. Being inside the S254 tv_bubble footprint (x 362–774, y -730..-328) is not registered.

## 00:47–01:18

Sparrow traversal across dunes and through sandstone canyons, generally following the white waypoint diamond. The HUD still reads 'THE BARRENS' at 61. The route passes wreck debris and rock arches.

Proposed region: The Barrens; native map: 18; confidence: low.

Source feature candidates: S039, S040.
Controller/resource references: 3d68033c:58:42, 3d68033c:58:43, 33ccb0f0:44:83.

Uncertainty: The direction of travel isn't registered. A path from the Barrens bubble toward the map-20 'rubicon' nav point S024 (367.6,-343.1,30.2) would plausibly cross the map -1 dialogue volumes S039 tv_seq_d_o1_s02 or S040 tv_seq_d_o1_s03. No subtitle was visible here, so crossing them is unconfirmed.; Map -1 scope is unresolved.

## 01:19–01:25

The player crests the last dunes; the 'SCABLANDS' notice appears and the Cabal base with cylindrical towers is ahead. The player reaches a rock berm on the base's edge and ends up on foot at 85.

Proposed region: Scablands, Meridian Bay (HUD); native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The bubble 18→20 transition is not established. The region text change marks a zone boundary, but no authored boundary is identified.

## 01:26–01:49

Inside the outer Cabal outpost: dome pods and barricade blocks (86–93), then under an elevated walkway with support pillars (94–101), then pushing toward the base of a large cylindrical tower (102–109).

Proposed region: Scablands Cabal outpost; native map: 20; confidence: low.

Source feature candidates: S301, S024, S302, S303, S041.
Controller/resource references: 21709520:58:55, 33ccb0f0:44:83, 21709520:55:114.

Uncertainty: Bubble 20 ('rubicon': tv_bubble S301, objective nav point S024) is the likeliest destination for the first goto objective, but this is inference from names and adjacency, not registered.; There is no evidence placing the player inside S302 tv_countdown, S303 tv_psions or S041 tv_seq_d_o1_s04.

## Final visible location

```json
{
  "time_seconds": 109,
  "region": "Scablands Cabal outpost (HUD region at 80\u201385)",
  "map_bubble": 20,
  "visible_landmarks": [
    "large cylindrical tower",
    "crate walls",
    "elevated walkway seen at 94\u2013101",
    "heavily armored Cabal near the tower base"
  ],
  "player_xyz": null,
  "uncertainty": [
    "Bubble 20 is inferred from the phase_1_rubicon_goto nav point S024 and is not registered"
  ]
}
```

