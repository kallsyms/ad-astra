# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 13:10–13:16

From the Keep interior opening out onto an exterior ledge facing the elevated deck/'bridge', looking up at a huge structure.

Proposed region: Exterior beyond the Legion's Keep interior (inferred); native map: -1; confidence: low.

Source feature candidates: S048.
Controller/resource references: 3d68033c:5:24.

Uncertainty: S048 (tv_seq_d_o3_s02) is carried forward on dialogue order only; seq_d_o3_s02 senses 3d68033c:58:51, and its map scope is unresolved (-1)

## 13:17–13:26

Along the walkway to the lit stair doorway, then up the indoor stairs and a long outdoor stair to the upper deck.

Proposed region: Stair ascent onto the bridge deck (inferred); native map: 28; confidence: low.

Source feature candidates: S036.
Controller/resource references: 3d68033c:5:25.

Uncertainty: S036 (tv_seq_d_o3_s03, x 15..69, y -41..15, z 90–115) is sensed by seq_d_o3_s03. Matching it to the 807 subtitle is sequence inference, not visual registration

## 13:27–14:23

Across the upper deck/bridge: open deck with cover blocks, past a lit doorway, then a grated deck between orange-trimmed containers and big cylindrical machinery, ending at a skull-emblem barricade with corpses.

Proposed region: Bridge deck toward the Spire (inferred); native map: 28; confidence: low.

Source feature candidates: S013, S037, S009, S010, S011.
Controller/resource references: f305afe6:29:52, f305afe6:29:48, f305afe6:29:49, f305afe6:29:53, 3d68033c:5:26.

Uncertainty: S013 tv_bridge_approach (x -93..158, y -11..207, z 68–148) is large enough to contain this area; S037 (tv_seq_d_o3_s04) is a long diagonal strip next to S036 and has no listed controller; seq_d_o3_s04 senses 3d68033c:58:40 = S038 (tv_seq_d_o3_s05), not S037; Which deck section matches S010 (bridge_spawn_close, x 71..98, y 12..41) is unknown

## 14:24–14:40

Sniping from behind a wall/container toward the skull-emblem gateway, then along a railed walkway to the gateway's stair entrance.

Proposed region: Far end of the bridge at the gated stair (inferred); native map: 28; confidence: low.

Source feature candidates: S013.
Controller/resource references: f305afe6:29:52.

Uncertainty: No authored feature ID corresponds to the gateway itself

## 14:41–15:09

Up the orange stair tunnel to a higher outdoor level with pylons, grid barricades and skull-emblem structures, in front of a tall dark tower with orange lights.

Proposed region: Upper level near the Spire / warbase arena approach (inferred); native map: 28; confidence: low.

Source feature candidates: S015, S014, S008.
Controller/resource references: f305afe6:29:54, f305afe6:29:50, f305afe6:29:47.

Uncertainty: The candidates rest on names only (phalanx_trench, preboss, hardpoint) plus the Phalanx/Psion presence; no geometry registration; S015 z range 102–147, S014 104–174: consistent with a climb but not proof

## Final visible location

```json
{
  "time_seconds": 909,
  "region": "Upper outdoor level beyond the bridge's gated stair, near the Spire tower (inferred)",
  "map_bubble": 28,
  "visible_landmarks": [
    "grid-pattern barricades",
    "skull-emblem Cabal structures",
    "pylon frames",
    "Cabal corpses",
    "tall dark tower seen at 892\u2013899"
  ],
  "player_xyz": null,
  "uncertainty": [
    "map 28 inferred from feature names and sequence order",
    "Combat likely still ongoing"
  ]
}
```

