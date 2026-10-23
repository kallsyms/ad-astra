# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 08:10–08:14

In the crate hall after the fight, the player turns toward the red-lit passage with a floodlight.

Proposed region: The Breach interior, crate hall; native map: 3; confidence: low.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Carried over from the previous chunk. The previous candidates G005/G083/G080 are name-based only and are not cited again here.

## 08:15–08:29

Along the railed catwalk under red tarps, up steps to the loot-cache platform. The player opens the cache, then turns left.

Proposed region: The Breach, catwalk to loot cache; native map: 3; confidence: medium.

Source feature candidates: G006, G092, G093, G119.
Controller/resource references: fc0e45a3:29:113, 3c2f5ed5:5:23.

Uncertainty: G006 tv_bridge (X 528–538, Y -772..-750), G092 tv_halfway (Y -780..-775) and G093 tv_lootcache (X 506–544, Y -747..-726) line up roughly north–south. The G119 o_chest_primary_weapon origin is at about (535, -737, 17).; seq_d_o3_30 lists 3c2f5ed5:58:79 (G093) as a reference candidate.; The player's position is not registered.

## 08:29–08:41

Down the grated passage from the cache platform into a corridor crossed by red lasers, with pipes, a tripod lamp and a wired red mine device. The player continues toward a bright light and meets a Dreg at an opening in the floor grate.

Proposed region: The Breach, tripmine corridor; native map: 3; confidence: medium.

Source feature candidates: G094, G084, G018, G007, G008, G123, G124, G130, G131.
Controller/resource references: 3c2f5ed5:29:49, fc0e45a3:29:104, fc0e45a3:29:114, fc0e45a3:29:115, 3c2f5ed5:5:24.

Uncertainty: G094 tv_mine (X 506–544, Y -729..-709) sits right next to G093 on the north side and is referenced by seq_d_o3_40. Seeing lasers just after leaving the cache fits that layout.; The o_floor_grate_2a/2b origins (~508, -722, 14) fall inside G008 tv_corr_spawn_b_melee and could match the Dreg at the grate opening (520). That link is by name and position only.; Tripwire origins G130 (504, -724) and G131 (495, -718) mark the corridor heading west. Matching the specific beams seen is not possible.

## 08:41–09:13

Westward (inferred) through dark passages into graffiti-covered crate rooms with orange and white Fallen pods and ring graffiti. The player fights Dregs, passes the pillared room, and moves on past orange pods.

Proposed region: The Breach, Fallen-occupied rooms between the tripmine corridor and the large hall; native map: 3; confidence: low.

Source feature candidates: G009, G125, G126, G127, G128, G129, G102.
Controller/resource references: fc0e45a3:29:116, 3c2f5ed5:29:55.

Uncertainty: The tripwire origins G125–G129 (X ~468–480, Y -730..-718) and G009 tv_corr_spawn_b_rear (X 482–497) mark a corridor west of the mine volume. Lasers are still visible at 529–532, but the room-by-room match is not verified.; G102 tv_audio_drone_end (map -1, X 450–460, Y -718..-705) has unresolved scope.

## 09:14–09:46

Onto a ledge overlooking a large red-lit space with a round hole, then into a big hall with teal and orange stripes, girders, white pods, an arched doorway and staircases. Vandals and Dregs are fought here. The player then climbs the stairs.

Proposed region: The Breach, large striped hall (garage candidate); native map: 3; confidence: low.

Source feature candidates: G013, G010, G001, G014, G081, G114.
Controller/resource references: fc0e45a3:29:117, fc0e45a3:29:106, fc0e45a3:29:107.

Uncertainty: G013 tv_garage_fallback (X 389–469, Y -731..-696) and G010 tv_fallen_vandal_spawn (X 425–446, Y -734..-683) are the authored candidates for a large room holding Vandals west of the tripwires. The match uses names and the order of events only.; G081 ap_ambush_finalroom (map -1, 428, -704, 10) has unresolved scope.; G014 tv_fallen_vandal_fallback is far to the south (Y -811..-788) and is listed only as a name collision. It is not a location claim.

## 09:47–09:54

Through a dim grated pipe space into a wet drainage tunnel with flares, past a large caged ventilation fan, and into a dark concrete tunnel toward daylight.

Proposed region: Breach exit tunnel; native map: 3; confidence: low.

Source feature candidates: G015, G095.
Controller/resource references: fc0e45a3:29:119, 3c2f5ed5:29:50.

Uncertainty: G015 tv_exit (X 401–421, Y -691..-681) and G095 tv_trans_graveyard (X 379–405, Y -686..-671) sit at the northwest edge of map 3, toward the map-12 graveyard volumes. The tunnel would plausibly lie between them, but this is not registered.

## 09:55–10:09

Out of the tunnel mouth, past barrels into a snowy compound with derelict tanks, a raised control building and the sphere-topped lattice tower. The player looks up at the tower and at the warp effect in the sky.

Proposed region: The Divide, Old Russia (HUD banner); native map: 12; confidence: low.

Source feature candidates: G072, G103, G096, G029, G030.
Controller/resource references: 992bb471:29:38, 3c2f5ed5:29:51, 9243dffb:29:23, 9243dffb:29:24.

Uncertainty: G072 obj_goto_graveyard trigger volume and G103 tv_graveyard_reveal share a footprint (X 346–367, Y -662..-643). G096 tv_ghost_scan overlaps it. That spot is just west of G095 and fits a tunnel mouth, but this is not registered.; G029 tv_ketch_cue and G030 tv_ketch (X 264–392, Y -716..-576) cover the same general area and are candidates for the 'Incoming!' arrival.; map 12 is inferred from proximity between volumes, not from the banner.

## Final visible location

```json
{
  "time_seconds": 609,
  "region": "The Divide, Old Russia, just outside the Breach exit tunnel",
  "map_bubble": 12,
  "visible_landmarks": [
    "sphere-topped lattice tower with a red beacon",
    "raised control building at right (seen 597\u2013600)",
    "snow-covered ground and derelict tanks",
    "fading blue-white warp disturbance over the distant skyline at left",
    "tall antenna mast and a candelabra-like structure at mid-distance"
  ],
  "player_xyz": null,
  "uncertainty": [
    "map 12 is inferred from where G072/G103/G029 sit near the map-3 exit volumes, not from registration.",
    "The player is probably near the tunnel mouth within the G029/G030 footprint, but this is not measured."
  ]
}
```

