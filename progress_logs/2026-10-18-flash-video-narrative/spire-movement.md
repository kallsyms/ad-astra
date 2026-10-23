# The Garden’s Spire: movement narrative

Model hypotheses, not a verified player path. Times refer to the source video. Each section retains its context overlap; repeated segments are intentional. Feature IDs refer to the supplied partial atlas. Exact player coordinates are unresolved. Review warnings and the findings before using these candidates as trigger evidence.

[Findings](findings.md) · [Event timeline](spire-timeline.md)

## Section 00: core 00:00–01:40

[Original spatial output](chunks/spire/00/route.json) · [Original observations](chunks/spire/00/observations.json)

**00:00–00:11:** Non-playable orbital cinematic; jump ship maneuvers high above Mars before banking right, diving toward the atmosphere, and fading to black.

Proposed region: Mars Orbit; map None; model confidence: low.

Model uncertainty: Cinematic sequence in orbit preceding playable mission spawn; no mission atlas map coverage.

**00:11–00:39:** Non-playable atmospheric descent cutscene and loading transition; jump ship streaks into Mars canyons over Cabal fortifications while Ghost gives briefing dialogue, followed by black loading screen.

Proposed region: Mars Atmosphere / Canyon Approach; map None; model confidence: low.

Model uncertainty: Pre-mission cinematic and loading screen; player has not spawned into the playable world space.

**00:39–00:47:** Player stands on foot at initial spawn point in open desert, panning camera right toward a communications relay and banner, looking upward toward Phobos, then centering aim and deploying Ghost.

Proposed region: The Barrens, Mars; map 18; model confidence: high.

Candidate atlas associations (unverified):

- S254 (same_region): tv_bubble in map 18 encompasses The Barrens authored playable region.
- S579 (near): patrol_beacons[1] origin [730.7, -421.7, 22.9] is located near the eastern perimeter where player spawns beside the communications relay console.
- S258 (near): sp_encounter_simple_dune._trigger_volume [679.5, -470.6, 12.4] occupies the dune field immediately ahead of the eastern spawn point.

Model uncertainty: Exact player feet coordinates unmeasured; initial spawn location matched to Barrens known start region and landmark cluster.

**00:47–01:03:** Player summons and mounts Sparrow, driving westward at high speed across open red sand dunes past scattered debris and rock outcrops toward distant bluffs.

Proposed region: The Barrens, Mars; map 18; model confidence: high.

Candidate atlas associations (unverified):

- S258 (cross): sp_encounter_simple_dune._trigger_volume covers the sand dune field traversed during initial Sparrow acceleration.
- S254 (same_region): tv_bubble in map 18 defines The Barrens outer volume encompassing the dune traversal.
- S262 (approach): sp_encounter_simple_central._trigger_volume [604.5, -503.9, 4.0] lies along the westward path across the central Barrens basin.

Model uncertainty: Sparrow travel crosses open dunes without precise intermediate floor telemetry; direction inferred relative to visual landmarks.

**01:03–01:18:** Player steers Sparrow through a winding, descending canyon corridor flanked by tall sandstone cliffs, transitioning from The Barrens toward Scablands.

Proposed region: Transit corridor between The Barrens and Scablands, Mars; map 20; model confidence: medium.

Candidate atlas associations (unverified):

- S024 (approach): phase_1_rubicon_goto.pf_objective_goto._nav_point [367.6, -343.1, 30.2] in map 20 aligns with the waypoint diamond guiding the player to the canyon entrance route.
- S301 (cross): tv_bubble in map 20 encompasses the transition volume between The Barrens and the western canyon path.
- S254 (cross): tv_bubble in map 18 reaches X=362 at the canyon mouth as the player exits The Barrens.

Model uncertainty: Canyon transit corridor is sparsely populated with authored volumes between map bubble 18/20 and map bubble 26; exact boundary crossing occurs inside the passage.

**01:18–01:25:** Player exits canyon corridor into the open Scablands basin, steers toward the Cabal outpost perimeter, and leaps off the Sparrow onto a low rock ridge to the right.

Proposed region: Scablands, Mars; map 26; model confidence: high.

**Review warning:** Scablands, Mars was assigned map 26; the held-out route identifies map 1.

Candidate atlas associations (unverified):

- S307 (approach): scp_simple_outpost_front._trigger_volume [-512.9, -301.6, -53.4] marks the front defensive boundary of the Scablands Cabal outpost.
- S541 (near): patrol_beacons[2] [-495.5, -336.6, -52.3] is situated on the perimeter near the outpost approach.
- S308 (approach): scp_simple_outpost_left._trigger_volume [-497.1, -294.2, -53.4] borders the left flank of the front outpost approach.

Model uncertainty: Exact dismount coordinates on rock ledge estimated by proximity to outpost front trigger volumes.

**01:25–01:37:** Player moves forward on foot down from the rock ridge into the sunken trench, fires auto rifle at a Cabal Legionary behind metal barricades, reloads while advancing past the barricades, and shoots a Phalanx with a shield guarding the underpass entrance.

Proposed region: Scablands, Mars; map 26; model confidence: high.

**Review warning:** Scablands, Mars was assigned map 26; the held-out route identifies map 1.

Candidate atlas associations (unverified):

- S307 (cross): scp_simple_outpost_front._trigger_volume covers the outer trench barricades and front approach where the Legionary is engaged.
- S308 (approach): scp_simple_outpost_left._trigger_volume spans the underpass portal where the Phalanx defends the roadway passage.
- S326 (near): taken_invasion_party[0].taken_invasion_spawn[0]._navpoint [-551.5, -338.3, -66.7] reflects the enemy engagement elevation and frontline layout.

Model uncertainty: Foot combat movement traverses across outer barrier threshold into underpass threshold; exact weapon kill locations unmeasured.

**01:37–01:42:** Player performs a melee punch animation and sprints eastward through the covered concrete underpass beneath the roadway, passing illuminated support pillars and collecting an Encrypted Engram.

Proposed region: Scablands, Mars; map 26; model confidence: high.

**Review warning:** Scablands, Mars was assigned map 26; the held-out route identifies map 1.

Candidate atlas associations (unverified):

- S308 (cross): scp_simple_outpost_left._trigger_volume [-497.1, -294.2, -53.4] encompasses the covered underpass passage connecting front and rear outpost areas.
- S310 (approach): scp_simple_outpost_back._trigger_volume [-463.5, -308.0, -53.4] begins immediately at the eastern exit of the underpass corridor.

Model uncertainty: Corridor transit is fully bounded within underpass structure; exact player feet coordinates unmeasured.

**01:42–01:50:** Player emerges from underpass into the open fortified courtyard, strafes while firing auto rifle to eliminate a Cabal Psion and an adjacent Legionary, then reloads as another Legionary charges from the left.

Proposed region: Scablands, Mars; map 26; model confidence: high.

**Review warning:** Scablands, Mars was assigned map 26; the held-out route identifies map 1.

Candidate atlas associations (unverified):

- S310 (cross): scp_simple_outpost_back._trigger_volume [-463.5, -308.0, -53.4] encompasses the inner courtyard and silo area where combat occurs.
- S311 (same_region): scp_simple_outpost_back2._trigger_volume duplicates coverage of the inner courtyard outpost zone.
- S336 (near): taken_invasion_party[1].taken_invasion_spawn[1]._navpoint [-464.6, -325.5, -58.6] aligns with enemy positions in the courtyard beside the silos.

Model uncertainty: Courtyard combat occupies context overlap region (100-110s) following core interval boundary (100s); final player coordinates unmeasured.

## Section 01: core 01:40–03:20

[Original spatial output](chunks/spire/01/route.json) · [Original observations](chunks/spire/01/observations.json)

**01:30–01:42:** Player engages Cabal troops from behind sandbag barricades under a bridge, then sprints forward into and through a covered metal canopy walkway supported by vertical cylindrical pillars, exiting into an open sandy courtyard.

Proposed region: Scablands, Mars; map 26; model confidence: high.

**Review warning:** Scablands, Mars was assigned map 26; the held-out route identifies map 1.

Candidate atlas associations (unverified):

- S307 (cross): scp_simple_outpost_front._trigger_volume encompasses the front entrance barricades and the covered underpass structure through which the player advances.
- S308 (near): scp_simple_outpost_left._trigger_volume borders the covered walkway along the left flank.
- S310 (approach): scp_simple_outpost_back._trigger_volume covers the rear courtyard entered as the player emerges from the underpass.

Model uncertainty: Seconds 90 to 100 represent leading context overlap from chunk 0; core interval begins at 100 seconds.; Trigger bounding volume defines an interaction envelope, not floor geometry; player XYZ cannot be determined with foot-level precision.

**01:42–02:01:** Player advances into the open sand courtyard in front of massive cylindrical silos, eliminates a Legionary with rifle fire, defeats a jump-jetting Legionary with a melee punch, and moves across sand drifts past black generator crates.

Proposed region: Scablands, Mars; map 26; model confidence: high.

**Review warning:** Scablands, Mars was assigned map 26; the held-out route identifies map 1.

Candidate atlas associations (unverified):

- S310 (same_region): scp_simple_outpost_back._trigger_volume directly covers the inner courtyard space fronting the storage silos where combat occurs.
- S311 (same_region): scp_simple_outpost_back2._trigger_volume shares the same courtyard bounding footprint as S310.
- S541 (near): patrol_beacons[2] object origin is situated in the central courtyard area.

Model uncertainty: Vertical position within the sandy basin is bounded by the trigger volume (-68.4m to -38.4m) but exact ground elevation is unmeasured.

**02:01–02:20:** Player advances past the black generator crates while eliminating an enemy, moves beneath an elevated walkway with suspended green Cabal banners, loops under the structure, and ascends an inclined metal ramp while melee-striking and shooting an enemy on the ramp.

Proposed region: Scablands, Mars; map 26; model confidence: medium.

**Review warning:** Scablands, Mars was assigned map 26; the held-out route identifies map 1.

Candidate atlas associations (unverified):

- S310 (near): scp_simple_outpost_back._trigger_volume bounds the rear courtyard area extending under and adjacent to the elevated walkway.
- S311 (near): scp_simple_outpost_back2._trigger_volume co-located in rear courtyard adjacent to the overpass.

Model uncertainty: The elevated walkway and metal ramp do not have independent authored trigger volumes in map-26.json; location is inferred from adjacency to the courtyard.

**02:20–02:43:** Player steps off the ramp, traverses sand dunes toward a fortified bunker doorway embedded in the red cliff rock, and eliminates a Legionary, a shielded Phalanx, and a Centurion directly outside the entrance.

Proposed region: Scablands, Mars; map 26; model confidence: medium.

**Review warning:** Scablands, Mars was assigned map 26; the held-out route identifies map 1.

Candidate atlas associations (unverified):

- S310 (near): scp_simple_outpost_back._trigger_volume borders the rear courtyard section facing the cliffside bunker entrance.
- S311 (near): scp_simple_outpost_back2._trigger_volume provides co-located coverage for the rear outpost area.

Model uncertainty: The bunker doorway is an architectural feature without a distinct named trigger volume in map-26.json; engagement takes place immediately outside the opening.

**02:43–02:51:** Player turns right away from the bunker doorway, reloads weapon, sprints past an illuminated digital signpost terminal, and enters a rocky canyon passage, bringing up the Ghost Nav Mode overlay near the canyon entrance.

Proposed region: Scablands, Mars; map 26; model confidence: high.

**Review warning:** Scablands, Mars was assigned map 26; the held-out route identifies map 1.

Candidate atlas associations (unverified):

- S310 (cross): Player moves across and exits the northeastern perimeter of scp_simple_outpost_back._trigger_volume toward the canyon pass.
- S311 (cross): Alternative rear volume boundary exited as player departs the outpost.

Model uncertainty: The digital terminal signpost lacks a dedicated object origin in map-26.json; HUD Nav Mode explicitly confirms the player is in SCABLANDS.

**02:51–03:00:** Player summons and mounts a Sparrow hoverbike, boosting forward through a winding, reddish rock canyon corridor connecting Scablands to Firebase Rubicon, emerging as the new location banner appears.

Proposed region: Scablands to Firebase Rubicon transition, Mars; map None; model confidence: high.

Candidate atlas associations (unverified):

- S024 (approach): Player drives toward phase_1_rubicon_goto.pf_objective_goto._nav_point located in Firebase Rubicon.
- S301 (approach): Approaching the outer boundary of Firebase Rubicon map bubble volume tv_bubble.

Model uncertainty: The connecting canyon between Scablands and Firebase Rubicon is an open transit corridor without dedicated authored trigger volumes; map_bubble is null during transit until crossing into bubble 20 at approximately 179-180 seconds.

**03:00–03:29:** Player dismounts Sparrow at canyon mouth, advances on foot along a curving desert trail flanked by weathered boulders and scrub, eliminates three Psions along the path, collects item drops, and engages a Legionary and a shielded Phalanx outside a fortified Cabal metal bunker.

Proposed region: Firebase Rubicon, Meridian Bay, Mars; map 20; model confidence: high.

Candidate atlas associations (unverified):

- S024 (approach): phase_1_rubicon_goto.pf_objective_goto._nav_point corresponds to the mission objective LOCATE THE SPIRE activated upon entering Firebase Rubicon.
- S303 (cross): tv_psions volume encompasses the trail zone where Psion combatants are engaged and defeated between 182s and 195s.
- S301 (same_region): tv_bubble encompasses the entire playable sector of Firebase Rubicon in map bubble 20.
- S302 (near): tv_countdown volume overlaps the trail approaching the bunker structure.

Model uncertainty: Seconds 200 to 209 represent trailing context overlap past the core boundary (core_end_seconds: 200).; Trigger volumes provide regional boundaries rather than a continuous walkable navigation mesh; precise player foot coordinates are unmeasured.

## Section 02: core 03:20–05:00

[Original spatial output](chunks/spire/02/route.json) · [Original observations](chunks/spire/02/observations.json)

**03:10–03:16:** Player walks forward along the reddish sand canyon path between weathered rock walls, firing pulse rifle bursts to eliminate two Psions ahead and collecting Illyrian armor pickups.

Proposed region: Firebase Rubicon, Meridian Bay, Mars; map 20; model confidence: high.

Candidate atlas associations (unverified):

- S024 (approach): Authored mission objective nav point phase_1_rubicon_goto located along the desert canyon approach path
- S040 (cross): Sequence trigger volume tv_seq_d_o1_s03 in map -1 spanning the southern canyon approach into Firebase Rubicon
- S301 (same_region): Map bubble 20 enclosing volume tv_bubble enclosing the Firebase Rubicon entrance canyon and bunker zone

Model uncertainty: Exact player coordinates along the canyon floor are unmeasured; landmark coordinates cite package nav point S024.

**03:16–03:30:** Player advances forward along the narrowing sand path toward the fortified bunker entrance, engaging and eliminating a Legionary and shielded Phalanx atop the bunker roof; super meter fills completely as player reaches the entrance doorway.

Proposed region: Firebase Rubicon, Meridian Bay, Mars; map 20; model confidence: high.

Candidate atlas associations (unverified):

- S303 (cross): Trigger volume tv_psions in map bubble 20 covering the approach immediately outside the bunker entrance
- S302 (approach): Trigger volume tv_countdown in map bubble 20 positioned across the bunker entrance facade
- S041 (approach): Sequence volume tv_seq_d_o1_s04 in map bubble 20 enclosing the bunker structure and passage

Model uncertainty: Core boundary begins at 200s; segment spans context-to-core transition as player reaches the bunker threshold.

**03:30–03:36:** Player crosses the threshold through the rectangular metal doorway into the dim interior bunker corridor, firing pulse rifle bursts to eliminate an interior Psion before turning left.

Proposed region: Firebase Rubicon, Meridian Bay, Mars; map 20; model confidence: high.

Candidate atlas associations (unverified):

- S041 (cross): Sequence trigger volume tv_seq_d_o1_s04 in map bubble 20 enclosing the bunker corridor and interior space
- S302 (cross): Trigger volume tv_countdown spanning the interior threshold of the bunker entrance
- S301 (same_region): Map bubble 20 enclosing volume tv_bubble

Model uncertainty: Interior bunker corridor dimensions are unmeshed in the atlas; package volume S041 provides bounds rather than precise walkable floor.

**03:36–03:40:** Player turns left inside the corridor and activates jump thrusters (Lift) to ascend vertically through an overhead opening onto exterior rocks and an elevated catwalk above the bunker.

Proposed region: Firebase Rubicon, Meridian Bay, Mars; map 20; model confidence: high.

Candidate atlas associations (unverified):

- S041 (cross): Vertical span of tv_seq_d_o1_s04 (Z: 22.8m to 62.8m) encompasses both the lower corridor and upper exit ledge
- S301 (same_region): Map bubble 20 volume tv_bubble

Model uncertainty: Vertical jump elevation is approximate; Z bounds of S041 cover the full vertical transition.

**03:40–03:50:** Player advances forward along an elevated grated metal catwalk lined with defensive metal barricades overlooking the desert canyon below; stops to aim down sights and eliminates a distant enemy positioned beside a communications relay antenna.

Proposed region: Firebase Rubicon, Meridian Bay, Mars; map 20; model confidence: high.

Candidate atlas associations (unverified):

- S041 (cross): tv_seq_d_o1_s04 covers the upper catwalk section directly over the bunker
- S042 (approach): Subsequent sequence volume tv_seq_d_o1_s05 in map -1 situated immediately ahead along the catwalk/ledge trajectory
- S301 (same_region): Enclosing map bubble 20 volume tv_bubble

Model uncertainty: Catwalk orientation is inferred from screen-relative forward motion along the cliff edge overlooking the desert.

**03:50–03:58:** Player drops down from the high catwalk onto a lower metal roof section and adjoining rocky ledge, aiming down sights to eliminate an advancing Legionary at the rock corner.

Proposed region: Firebase Rubicon, Meridian Bay, Mars; map 20; model confidence: medium.

Candidate atlas associations (unverified):

- S042 (near): Sequence trigger volume tv_seq_d_o1_s05 in map -1 covering the transitional ledge and path between the bunker catwalk and open platform
- S041 (cross): Exit boundary of tv_seq_d_o1_s04 at the catwalk descent
- S301 (same_region): tv_bubble polygon encompasses this descent zone horizontally

Model uncertainty: Feature S042 is assigned map_bubble -1 in the atlas package, but lies geometrically within the horizontal bounds of bubble 20.

**03:58–04:08:** Player moves forward along a dirt and rock cliffside path flanking a massive rock outcrop, receiving an Upgrade Unlocked notification and swapping equipped weapon from pulse rifle to hand cannon in anticipation of the upcoming combat space.

Proposed region: Firebase Rubicon, Meridian Bay, Mars; map 20; model confidence: medium.

Candidate atlas associations (unverified):

- S042 (cross): tv_seq_d_o1_s05 spans X: 347.7-397.3, Y: -286.9--253.4 along this cliffside connector path
- S043 (approach): tv_seq_d_o1_s06 in map bubble 14 begins at Y: -254.0 where this connector enters the platform complex
- S181 (approach): sp_dropship_lz_path trigger volume in map 14 approaching the platform

Model uncertainty: Transition point between map bubble 20 and map bubble 14 occurs near Y ~ -254; S042 sits in unresolved map -1 scope overlapping bubble 20.

**04:08–04:30:** Player takes defensive position behind rock cover at the edge of the open platform complex, engaging multiple Legionaries and shielded Phalanxes across the metal deck with pulse rifle; when an aggressive Legionary flanker jumps down from the rocks on the right, player quickly swaps to hand cannon and eliminates it at close range.

Proposed region: Firebase Rubicon, Meridian Bay, Mars; map 14; model confidence: high.

**Review warning:** Firebase Rubicon, Meridian Bay, Mars was assigned map 14; the held-out route identifies map 20.

Candidate atlas associations (unverified):

- S043 (cross): Mission sequence volume tv_seq_d_o1_s06 in map bubble 14 enclosing the entrance to the platform complex
- S181 (near): sp_dropship_lz_path._trigger_volume covering the access corridor to the central platform
- S179 (near): sp_simple_carrot._trigger_volume covering the southern platform approach

Model uncertainty: Player remains largely stationary behind rock cover while engaging enemies; exact position relative to platform threshold is unmeasured.

**04:30–04:44:** Player advances forward past barricades into the central platform area, executes an electric arc melee strike around a supply container corner causing a visual screen flash, collects dropped ammo, and eliminates a shielded Phalanx at point-blank range with pulse rifle bursts around its shield.

Proposed region: Firebase Rubicon, Meridian Bay, Mars; map 14; model confidence: high.

**Review warning:** Firebase Rubicon, Meridian Bay, Mars was assigned map 14; the held-out route identifies map 20.

Candidate atlas associations (unverified):

- S181 (cross): sp_dropship_lz_path._trigger_volume spanning across the central platform corridor
- S043 (cross): tv_seq_d_o1_s06 volume covering platform traversal
- S175 (near): sp_dropship_lz_east._trigger_volume enclosing eastern/central platform zone

Model uncertainty: Dense container placements in the central platform are omitted from the landmark atlas per index contract.

**04:44–05:00:** Player continues advancing forward across the platform along the central catwalk, aiming upward to eliminate an elevated Legionary standing on an overhead catwalk bridge, and then eliminates a Psion taking cover behind a barricade at the far edge of the platform.

Proposed region: Firebase Rubicon, Meridian Bay, Mars; map 14; model confidence: high.

**Review warning:** Firebase Rubicon, Meridian Bay, Mars was assigned map 14; the held-out route identifies map 20.

Candidate atlas associations (unverified):

- S176 (near): sp_simple_tower1._trigger_volume covering the elevated tower/bridge structure spanning over the platform
- S043 (cross): tv_seq_d_o1_s06 spanning across this section of the platform
- S181 (cross): sp_dropship_lz_path._trigger_volume ending near the far platform boundary

Model uncertainty: Core interval concludes at 300s as player approaches the far edge of the platform complex.

**05:00–05:10:** Player advances past barricades and supply containers at the edge of the metal platform, approaching a dark rock archway and carved stone tunnel entrance, aiming down sights to fire pulse rifle bursts at distant enemies positioned inside and around the tunnel entrance.

Proposed region: Firebase Rubicon, Meridian Bay, Mars; map 14; model confidence: high.

**Review warning:** Firebase Rubicon, Meridian Bay, Mars was assigned map 14; the held-out route identifies map 20.

Candidate atlas associations (unverified):

- S173 (approach): sp_simple_tunnel_front._trigger_volume representing the tunnel entrance portal leading into the mountain pass
- S167 (near): sp_simple_garage_ext._trigger_volume covering the exterior structure adjacent to the tunnel portal
- S043 (same_region): Mission sequence volume tv_seq_d_o1_s06 covering the platform approach to the tunnel

Model uncertainty: Segment is in post-core context window (300-310s); player approaches but does not enter the interior tunnel volume before clip terminates.

## Section 03: core 05:00–06:40

[Original spatial output](chunks/spire/03/route.json) · [Original observations](chunks/spire/03/observations.json)

**04:50–04:59:** Player runs forward along an elevated metal walkway bordered by red sandstone canyon walls, veering right to take position behind a low metal barricade while engaging and eliminating two advancing Psions with precision pulse rifle bursts.

Proposed region: Firebase Rubicon, Meridian Bay, Mars; map 14; model confidence: high.

**Review warning:** Firebase Rubicon, Meridian Bay, Mars was assigned map 14; the held-out route identifies map 20.

Candidate atlas associations (unverified):

- S167 (approach): Exterior perimeter trigger volume (sp_simple_garage_ext) covering the elevated canyon walkway and defensive barricades in Firebase Rubicon.
- S175 (near): Exterior landing zone volume (sp_dropship_lz_east) overlapping the canyon approach walkway.

Model uncertainty: Exact player position along the walkway is unresolved within the broad trigger volume.

**04:59–05:14:** Player reloads pulse rifle and advances past modular cargo crates to an overlook above a lower dirt gully; aims down and fires bursts at lower Cabal hostiles (Psions and Legionaries) before throwing an arc grenade onto the metal bridge ramp below.

Proposed region: Firebase Rubicon, Meridian Bay, Mars; map 14; model confidence: high.

**Review warning:** Firebase Rubicon, Meridian Bay, Mars was assigned map 14; the held-out route identifies map 20.

Candidate atlas associations (unverified):

- S167 (same_region): Player remains on the elevated platform area overlooking the gully within sp_simple_garage_ext.
- S171 (near): Encounter volume (tv_strike2_mesa_garage) encompassing the gully and platform structures.

Model uncertainty: Vertical separation between player on the upper walkway ledge and hostiles on the lower bridge ramp.

**05:14–05:28:** Player moves down the dirt slope to the foot of the ascending metal ramp, eliminates an approaching Phalanx on the right, fires past the shield of a defending Phalanx at the crest of the ramp, and ascends the ramp toward the upper platform.

Proposed region: Firebase Rubicon, Meridian Bay, Mars; map 14; model confidence: high.

**Review warning:** Firebase Rubicon, Meridian Bay, Mars was assigned map 14; the held-out route identifies map 20.

Candidate atlas associations (unverified):

- S167 (cross): Ascending the metal ramp traverses the boundary of the exterior platform area (sp_simple_garage_ext).
- S173 (approach): Player ascends directly toward the tunnel front trigger volume (sp_simple_tunnel_front).

Model uncertainty: Exact point along the ramp incline where trigger boundary transition occurs.

**05:28–05:48:** Player crests the ramp onto the upper metal platform outside the tunnel entrance, fires into the tunnel mouth at a Phalanx, turns right to engage Psions near explosive fuel canisters, and trades heavy fire with a newly arrived Colossus before retreating toward cover.

Proposed region: Firebase Rubicon, Meridian Bay, Mars; map 14; model confidence: high.

**Review warning:** Firebase Rubicon, Meridian Bay, Mars was assigned map 14; the held-out route identifies map 20.

Candidate atlas associations (unverified):

- S173 (near): Engagement occurs on the upper platform immediately outside the tunnel portal covered by sp_simple_tunnel_front.
- S172 (near): Trigger volume (sp_simple_garage_psions) associated with platform Psion encounters near the fuel canisters.

Model uncertainty: Intense screen shake and red flash during critical health temporarily obscure exact positioning on the platform.

**05:48–05:56:** Player crouches in stationary hard cover behind a vertical metal partition wall on the platform, waiting while shields and health regenerate to full capacity.

Proposed region: Firebase Rubicon, Meridian Bay, Mars; map 14; model confidence: high.

**Review warning:** Firebase Rubicon, Meridian Bay, Mars was assigned map 14; the held-out route identifies map 20.

Candidate atlas associations (unverified):

- S173 (near): Cover position is located on the platform immediately outside the tunnel mouth inside sp_simple_tunnel_front.

Model uncertainty: Stationary player coordinates behind cover cannot be pinpointed within the broad volume.

**05:56–06:04:** Player steps out from behind cover, eliminates the Colossus with pulse rifle bursts, and walks forward across the platform past the fallen Colossus directly toward and into the large circular tunnel opening as combat music subsides.

Proposed region: Firebase Rubicon, Meridian Bay, Mars; map 14; model confidence: high.

**Review warning:** Firebase Rubicon, Meridian Bay, Mars was assigned map 14; the held-out route identifies map 20.

Candidate atlas associations (unverified):

- S173 (cross): Player crosses the circular tunnel threshold contained in sp_simple_tunnel_front.
- S174 (approach): Player heads into the conduit toward the rear tunnel volume (sp_simple_tunnel_rear).

Model uncertainty: Exact second of crossing the physical portal threshold vs trigger volume boundary.

**06:04–06:21:** Player jogs continuously through a winding underground conduit tunnel with curved ribbed metal walls, orange/red vertical light fixtures, bulkhead arches, storage crates, and an illuminated computer console, without encountering hostiles.

Proposed region: Firebase Rubicon conduit to Rubicon Wastes transit tunnel, Meridian Bay, Mars; map 14; model confidence: medium.

Candidate atlas associations (unverified):

- S174 (cross): Interior tunnel travel passes through the rear tunnel volume (sp_simple_tunnel_rear) towards the mountain pass exit.

Model uncertainty: Internal conduit winding geometry is largely unrepresented by trigger volumes between S174 and the Rubicon Wastes exit.; Map bubble handoff from bubble 14 to bubble 6 occurs along this subterranean passage.

**06:21–06:32:** Player emerges from the tunnel exit portal onto an open cliff overlook as the RUBICON WASTES location banner appears and Ghost assigns the ASSAULT THE TOWER objective; player turns right and runs downhill along a red dirt path beside thick black power cables leading toward the base of the tower.

Proposed region: Rubicon Wastes, Meridian Bay, Mars; map 6; model confidence: high.

**Review warning:** Rubicon Wastes, Meridian Bay, Mars was assigned map 6; the held-out route identifies map 14.

Candidate atlas associations (unverified):

- S086 (approach): Downhill dirt path leads toward the encounter path volume (pf_encounter_simple_path) at the tower base.
- S080 (approach): Objective waypoint targets the observation tower overhead (pf_encounter_simple_tower_anchor).

Model uncertainty: Transition point between the tunnel exit portal and map bubble 6 trigger coverage.

**06:32–06:50:** Player approaches the fortified bunker structure at the base of the observation tower, eliminates Cabal hostiles outside the barricades alongside nearby allied players, rounds the corner of the bunker where an allied death occurs, and opens fire on two Phalanxes emerging from a rocky alcove as the clip terminates.

Proposed region: Rubicon Wastes, Meridian Bay, Mars; map 6; model confidence: high.

**Review warning:** Rubicon Wastes, Meridian Bay, Mars was assigned map 6; the held-out route identifies map 14.

Candidate atlas associations (unverified):

- S087 (near): Combat engagement takes place immediately outside the dark fortified bunker base of the tower covered by pf_encounter_dropship_bunker.
- S086 (cross): Player moves along the dirt perimeter path (pf_encounter_simple_path) rounding the bunker structure.
- S080 (near): Base structures lie directly under the tower anchor volume (pf_encounter_simple_tower_anchor).

Model uncertainty: Clip ends during an active firefight against oncoming Phalanxes rounding the bunker corner.

## Section 04: core 06:40–08:20

[Original spatial output](chunks/spire/04/route.json) · [Original observations](chunks/spire/04/observations.json)

**06:30–06:37:** Player sprints across open red sand dunes toward the lower base and exterior metal ramp of the observation tower.

Proposed region: Rubicon Wastes; map 14; model confidence: medium.

Candidate atlas associations (unverified):

- S176 (approach): Exterior observation tower volume in Rubicon Wastes
- S043 (near): Mission sequence volume encompassing tower base and surrounding terrain
- S024 (near): Phase 1 Rubicon navpoint in adjacent border bubble

Model uncertainty: Exact player trajectory and proximity to trigger boundaries cannot be measured without camera-to-world registration.

**06:37–06:47:** Player moves past modular metal crates and turns left into a narrow rocky corridor flanked by boulder cliffs and a dead tree trunk at the base of the tower.

Proposed region: Rubicon Wastes; map 14; model confidence: medium.

Candidate atlas associations (unverified):

- S043 (same_region): Mission sequence volume covering the perimeter terrain and lower structures around the tower base
- S176 (near): Base perimeter of the observation tower structure

Model uncertainty: Corridor terrain between rock face and tower base lacks discrete package navpoint landmarks.

**06:47–06:55:** Player navigates the rocky corridor while engaging shielded Cabal Phalanxes and a Psion with auto rifle fire and melee strikes, then circles back toward the ramp.

Proposed region: Rubicon Wastes; map 14; model confidence: medium.

Candidate atlas associations (unverified):

- S043 (same_region): Ground sequence volume adjacent to the tower base
- S176 (near): Exterior observation tower structure base

Model uncertainty: Local combat loop occurs entirely on dirt terrain outside authored package origins.

**06:55–07:07:** Player turns toward the observation tower and ascends the long exterior metal ramp along the tower structure under hostile fire from a Colossus and Legionaries.

Proposed region: Rubicon Wastes; map 14; model confidence: high.

Candidate atlas associations (unverified):

- S176 (cross): Vertical trigger volume covering the exterior structure and ramps of the observation tower
- S025 (approach): Phase 3 Mesa objective goto navpoint at the top landing of the ramp
- S043 (cross): Sequence volume spanning lower ramp elevation

Model uncertainty: Exact elevation gain along ramp is visible but player feet coordinates are unmeasured.

**07:07–07:20:** Player advances across the upper exterior platform toward the tower entrance doorway while eliminating the remaining Cabal Colossus and Legionary.

Proposed region: Rubicon Wastes; map 14; model confidence: high.

Candidate atlas associations (unverified):

- S025 (near): Authored objective goto navpoint placed on the upper entrance platform
- S176 (same_region): Exterior platform enclosure of the observation tower
- S044 (approach): Sequence trigger volume beginning at the control room entrance threshold

**07:20–07:37:** Player enters the interior tower control room, walks forward to the computer console, and stands stationary while deploying Ghost to scan the terminal with a blue holographic light beam.

Proposed region: Rubicon Wastes; map 14; model confidence: high.

Candidate atlas associations (unverified):

- S474 (interact): Authored interactive console button object where Ghost is deployed
- S017 (interact): Phase 4 Mesa objective button navpoint positioned directly at the console
- S044 (same_region): Sequence volume encompassing the interior control room chamber
- S035 (near): Alarm trigger navpoint at the console coordinates triggered at the end of the scan

**07:37–07:44:** Player turns away from the console, exits through the control room doorway onto the exterior elevated walkway overlooking the desert as base sirens sound and objective updates to CROSS THE FIELD.

Proposed region: Rubicon Wastes; map 14; model confidence: high.

Candidate atlas associations (unverified):

- S044 (cross): Exiting the control room interior sequence volume
- S035 (near): Mesa alarm activity navpoint activated upon terminal completion
- S176 (same_region): Exterior observation tower walkway structure

**07:44–07:51:** Player drops down vertically from the elevated metal walkway onto the desert sand dunes, sprints forward, opens Ghost Nav Mode, and summons a Sparrow vehicle.

Proposed region: Rubicon Wastes; map 14; model confidence: medium.

Candidate atlas associations (unverified):

- S043 (cross): Ground terrain sequence volume surrounding the base of the tower
- S176 (near): Disembarking the footprint of the tower structure onto the dunes below

Model uncertainty: Player drop point from walkway onto sand is estimated visually without camera calibration.

**07:51–08:05:** Player drives the Sparrow at high boost across the open desert dunes and trenches of Rubicon Wastes under hostile Cabal fire, passing a fortified bunker structure on the right toward the mountain conduit opening.

Proposed region: Rubicon Wastes; map 14; model confidence: medium.

Candidate atlas associations (unverified):

- S167 (near): Exterior volume for the fortified Cabal bunker/garage passed on the right during traversal
- S171 (same_region): Regional strike volume spanning the valley floor between tower and bunker
- S045 (approach): Sequence volume positioned ahead along the approach to the conduit tunnel

Model uncertainty: High-speed vehicle traversal crosses open desert terrain between authored trigger volumes.

**08:05–08:12:** Player rides the Sparrow through the curved cylindrical metal conduit tunnel over metal floor grating past interior bulkhead lights.

Proposed region: Rubicon Wastes; map 14; model confidence: medium.

Candidate atlas associations (unverified):

- S173 (cross): Trigger volume enclosing the transit tunnel entrance and interior passage
- S045 (cross): Unzoned sequence volume along the tunnel transit corridor
- S046 (approach): Sequence volume at the downstream end of the tunnel passage in bubble 9

Model uncertainty: Conduit tunnel forms an unzoned transition corridor connecting map bubbles 14 and 9.

**08:12–08:23:** Player arrives at the end of the conduit tunnel, dismounts from the Sparrow onto the metal ramp platform, and walks forward on foot toward the sealed circular bulkhead blast door as the Iron Line area banner appears.

Proposed region: Iron Line; map 9; model confidence: high.

Candidate atlas associations (unverified):

- S046 (cross): Sequence trigger volume covering the tunnel exit ramp leading up to the gatehouse blast door
- S031 (approach): Trigger volume encompassing the gatehouse blast door portal threshold
- S026 (approach): Phase 5 Gatehouse goto objective navpoint positioned at the blast door
- S353 (approach): Authored object origin for the circular ambush blast door

Model uncertainty: Region banner IRON LINE appears at 501s while player is on the ramp approaching the blast door.

**08:23–08:30:** Taken corruption bursts open and tears apart the circular blast door; player advances on foot through the breached circular gateway into the dark, rocky interior cavern of Iron Line as objective updates to OPEN THE GATE.

Proposed region: Iron Line; map 9; model confidence: high.

Candidate atlas associations (unverified):

- S353 (cross): Circular ambush blast door object breached and crossed by the player
- S031 (cross): Gatehouse trigger wall volume across the blast door threshold
- S020 (near): Phase 6 Gatehouse trigger wall navpoint at the blast door threshold
- S030 (same_region): Climax volume covering the interior space beyond the gatehouse blast door

Model uncertainty: Camera view enters darkness zone inside cavern; boundary of interior cavern walkable geometry is unresolved.

## Section 05: core 08:20–10:00

[Original spatial output](chunks/spire/05/route.json) · [Original observations](chunks/spire/05/observations.json)

**08:10–08:13:** Player operates a Sparrow vehicle traveling forward through a curved industrial transit tunnel before dismounting at the base of an inclined metal ramp.

Proposed region: Iron Line transit tunnel, Meridian Bay, Mars; map -1; model confidence: medium.

Candidate atlas associations (unverified):

- S045 (cross): Authored sequence volume tv_seq_d_o2_s01 in map -1 spans the approach transit conduit entering the Iron Line complex.

Model uncertainty: Transit conduit interior lacks explicit room floor mesh in atlas; precise player coordinates unresolved.

**08:13–08:21:** Player walks on foot up an inclined metal ramp with illuminated edge strips toward a closed circular bulkhead doorway.

Proposed region: Iron Line transit tunnel, Meridian Bay, Mars; map -1; model confidence: medium.

Candidate atlas associations (unverified):

- S045 (cross): tv_seq_d_o2_s01 bounds cover the inclined ramp leading to the bulkhead gate.

Model uncertainty: Ramp profile within conduit is not individually modeled as walkable mesh.

**08:21–08:26:** Player steps through the circular blast door threshold as a swirling Taken energy rift erupts across the archway, passing through the portal directly into the subterranean cavern.

Proposed region: Iron Line, Meridian Bay, Mars; map 9; model confidence: high.

Candidate atlas associations (unverified):

- S046 (cross): Authored trigger volume tv_seq_d_o2_s02 encloses the southern threshold into map bubble 9.

Model uncertainty: Transit portal position is visually confirmed at the bulkhead boundary, but exact player local XYZ coordinate is uncalibrated.

**08:26–08:37:** Player walks forward across the reddish-brown cavern floor toward the central Cabal bunker complex before turning leftward toward the cavern wall.

Proposed region: Iron Line, Meridian Bay, Mars; map 9; model confidence: high.

Candidate atlas associations (unverified):

- S046 (cross): tv_seq_d_o2_s02 covers the southern entry zone across the cavern floor.
- S352 (approach): Authored entity o_device_invis_ambush sits at [67.62, -140.36, 56.32] in the central courtyard area ahead.

Model uncertainty: Cavern dirt floor lacks explicit mesh coordinates.

**08:37–08:51:** Player turns left past the twin floodlight stand into a narrow rocky defile, ascending an earthen slope onto an elevated rock outcrop overlooking the bunker.

Proposed region: Iron Line, Meridian Bay, Mars; map 9; model confidence: medium.

Candidate atlas associations (unverified):

- S001 (near): Authored activity point ap_wave_announce2 sits on the elevated western rock flank at [28.25, -149.83, 67.12], matching the overlook elevation (Z ≈ 67).

Model uncertainty: Natural rock defile and overlook ledge boundaries are not discrete polygonal entities in atlas.

**08:51–09:02:** Player steps down from the rocky outcrop onto the metal walkway and drops down toward the lower ramp as multiple Taken blights erupt across the courtyard triggering the ambush.

Proposed region: Iron Line, Meridian Bay, Mars; map 9; model confidence: high.

Candidate atlas associations (unverified):

- S031 (cross): pf_trigger_wall._trigger_volume encompasses the central bunker walkways and courtyard where the ambush begins.
- S352 (near): o_device_invis_ambush at [67.62, -140.36, 56.32] anchors the ambush trigger zone in the courtyard.

Model uncertainty: Trigger volume spans multiple vertical tiers between the walkway and the lower courtyard.

**09:02–09:24:** Player maneuvers around the lower ramp and central rock barrier while fighting close-quarters Taken Legionaries and Psions.

Proposed region: Iron Line, Meridian Bay, Mars; map 9; model confidence: medium.

Candidate atlas associations (unverified):

- S030 (same_region): sv_mars_m5_gatehouse_climax_so encloses the active encounter arena.
- S000 (approach): ap_wave_announce1 at [45.23, -98.28, 66.62] marks the forward platform / ramp focus.

Model uncertainty: Close-quarters combat maneuvers around central rock obstacle lack precise trajectory tracking.

**09:24–09:32:** Player ascends the metal walkway ramp and scrambles onto elevated industrial conduit pipes; after receiving a shield blast from a Taken Phalanx, player takes cover behind a red metal bunker wall section.

Proposed region: Iron Line, Meridian Bay, Mars; map 9; model confidence: medium.

Candidate atlas associations (unverified):

- S031 (same_region): pf_trigger_wall._trigger_volume covers the upper elevated ramps and pipe structures.

Model uncertainty: Elevated pipe surface and barricade prop geometry are unrepresented in trigger volumes.

**09:32–09:47:** Player jumps across to the adjacent platform near orange storage canisters, eliminates the Taken Phalanx with rifle fire, then runs directly to the red bunker bulkhead wall to inspect a sealed circular blast door mechanism.

Proposed region: Iron Line, Meridian Bay, Mars; map 9; model confidence: high.

Candidate atlas associations (unverified):

- S353 (interact): ambush_door object origin at [41.22, -91.26, 64.03] directly corresponds to the sealed circular door inspected by the player.
- S359 (interact): phase_6_gatehouse.pf_placement_button_door._object at [41.09, -91.15, 63.08] represents the console button at the sealed door.
- S022 (near): phase_6_gatehouse.pf_objective_button_door._nav_point at [41.46, -91.74, 61.92] anchors the door interaction nav point.

Model uncertainty: Player is at point-blank proximity to the door console, but precise foot standoff distance is unmeasured.

**09:47–10:03:** Player turns 180 degrees away from the sealed door back toward the central arena, takes cover behind a low metal barrier on the platform edge, and engages advancing Taken Psions and an airborne Taken Centurion.

Proposed region: Iron Line, Meridian Bay, Mars; map 9; model confidence: high.

Candidate atlas associations (unverified):

- S000 (near): ap_wave_announce1 at [45.23, -98.28, 66.62] is positioned immediately adjacent to the upper platform edge where player holds defensive cover.
- S002 (approach): ap_wave_announce3 at [95.98, -95.48, 62.72] marks the eastern spawn flank where Wave 3 enemies advance.

Model uncertainty: Player holds defensive position behind cover on platform edge; exact foot position unmeasured.

**10:03–10:10:** Player advances off the upper defensive platform toward the center, eliminates a hostile on the ground, then sprints upward along the central inclined platform ramp past orange storage canisters while firing at enemies ahead as the clip ends.

Proposed region: Iron Line, Meridian Bay, Mars; map 9; model confidence: medium.

Candidate atlas associations (unverified):

- S030 (same_region): sv_mars_m5_gatehouse_climax_so covers the central platform ramp and ongoing combat encounter.
- S000 (cross): ap_wave_announce1 at [45.23, -98.28, 66.62] lies along the central platform ramp corridor traversed by the player.

Model uncertainty: Final movement up the metal platform ramp continues across the clip boundary; terminal foot coordinates uncalibrated.

## Section 06: core 10:00–11:40

[Original spatial output](chunks/spire/06/route.json) · [Original observations](chunks/spire/06/observations.json)

**09:50–10:06:** Player strafes and aims on the elevated perimeter metal walkway, engaging hostiles on the walkway and near the lower doorway, defeating an advancing Psion, an airborne Centurion on the overhead blue piping, and a Legionary below.

Proposed region: Iron Line, Meridian Bay, Mars; map 9; model confidence: medium.

Candidate atlas associations (unverified):

- S030 (same_region): Phase 6 gatehouse climax volume (phase_6_gatehouse.sv_mars_m5_gatehouse_climax_so) covering the gatehouse arena and walkway structures.
- S046 (near): Sequence volume (tv_seq_d_o2_s02) covering the southern elevated approach above the lower tunnel.

Model uncertainty: Player XYZ coordinates along the elevated walkway are unmeasured; the atlas does not contain walkable floor meshes.

**10:06–10:19:** Player moves along the perimeter walkway past rounded spherical fuel canisters, firing down the ramp to eliminate an enemy and shooting upward at a hostile on the overhead conduit piping.

Proposed region: Iron Line, Meridian Bay, Mars; map 9; model confidence: medium.

Candidate atlas associations (unverified):

- S030 (same_region): Encounter climax volume enclosing the perimeter walkway and ramp structures.
- S046 (near): Sequence volume (tv_seq_d_o2_s02) enclosing the southern walkway section by the spherical fuel canisters.
- S001 (near): Wave announce marker (ap_wave_announce2) at [28.25, -149.83, 67.12] in the southern platform sector.

Model uncertainty: Spherical fuel canisters lack discrete authored landmark origins; player coordinates are unmeasured.

**10:19–10:34:** Player moves up an inclined metal ramp toward portable barriers and white utility crates on the upper deck, pausing to fire down into the circular tunnel at advancing Cabal reinforcements before retreating behind barrier cover to reload.

Proposed region: Iron Line, Meridian Bay, Mars; map 9; model confidence: medium.

Candidate atlas associations (unverified):

- S031 (same_region): Gatehouse trigger wall volume (phase_6_gatehouse.pf_trigger_wall._trigger_volume) encompassing the upper platform deck and overlook railing.
- S030 (same_region): Master climax volume covering the gatehouse combat encounter.
- S352 (near): Ambush logic origin (o_device_invis_ambush) at [67.62, -140.36, 56.32] in the central courtyard sector below.

Model uncertainty: Upper deck platform surface and portable barrier cover are unmodeled floor geometry; player feet XYZ is unmeasured.

**10:34–10:54:** Player traverses across the upper deck past a white vertical support column, engages hostiles along the walkway (eliminating a Legionary and Phalanx), and leaps forward to trigger a Striker Titan Super (Fist of Havoc) ground slam onto the deck among clustered enemies near red canisters.

Proposed region: Iron Line, Meridian Bay, Mars; map 9; model confidence: medium.

Candidate atlas associations (unverified):

- S031 (same_region): Trigger wall volume enclosing the upper platform combat zone.
- S030 (same_region): Encounter climax volume enclosing the active combat encounter.
- S000 (near): Wave announce marker (ap_wave_announce1) at [45.23, -98.28, 66.62] near the northern end of the upper platform.

Model uncertainty: Super impact point near red canisters is visually confirmed, but specific deck coordinates lack floor mesh registration.

**10:54–11:12:** Player maneuvers on the upper platform around barriers during the Level 17 level-up display, engaging a Legionary behind cover and eliminating a final Phalanx to clear the upper walkway.

Proposed region: Iron Line, Meridian Bay, Mars; map 9; model confidence: medium.

Candidate atlas associations (unverified):

- S031 (same_region): Trigger wall volume covering the upper deck where final hostiles are cleared.
- S000 (near): Wave announce marker (ap_wave_announce1) at [45.23, -98.28, 66.62].
- S030 (same_region): Encounter climax volume encompassing the combat platform.

Model uncertainty: Upper walkway surface coordinates are unmeasured.

**11:12–11:24:** Player runs down the ramp away from the elevated platform into the central ground plaza, runs over an item drop collecting Illyrian Type 0 gauntlets, and sprints across the courtyard toward the circular red blast door console as the OPEN THE GATE objective appears.

Proposed region: Iron Line, Meridian Bay, Mars; map 9; model confidence: high.

Candidate atlas associations (unverified):

- S031 (cross): Traversing across the courtyard interior enclosed by phase_6_gatehouse.pf_trigger_wall._trigger_volume toward the door wall.
- S026 (approach): Navigation point (phase_5_gatehouse_goto.pf_objective_goto._nav_point) at [41.28, -91.48, 61.93] directing movement directly to the gate.
- S353 (approach): Main gatehouse blast door (ambush_door) at [41.22, -91.26, 64.03] approached by player across the courtyard.

Model uncertainty: Courtyard ground path trajectory is visually identified, but exact continuous coordinates are unmeasured.

**11:24–11:44:** Player stops at the central console on the red blast door, interacts to deploy Ghost, and waits stationary in front of the console while Ghost emits a blue scanning beam, the IRON LINE banner appears, and the blast door lock rotates.

Proposed region: Iron Line, Meridian Bay, Mars; map 9; model confidence: high.

Candidate atlas associations (unverified):

- S359 (interact): Gatehouse button door object (phase_6_gatehouse.pf_placement_button_door._object) at [41.09, -91.15, 63.08] directly activated by the player to deploy Ghost.
- S358 (near): Ghost placement anchor (phase_6_gatehouse.o_m05_ghost) at [42.42, -89.75, 63.63] where Ghost hovers during the scanning sequence.
- S353 (near): Main blast door entity (ambush_door) at [41.22, -91.26, 64.03] undergoing unlock rotation.
- S022 (near): Objective button nav point (phase_6_gatehouse.pf_objective_button_door._nav_point) at [41.46, -91.74, 61.92].

Model uncertainty: Player stands facing the console landmark within ~1m, but exact player feet coordinates are not independently instrumented.

**11:44–11:50:** As the massive red blast doors slide open, player retreats rightward from the doorway threshold to take defensive cover behind a metal barrier, aiming back toward the courtyard.

Proposed region: Iron Line, Meridian Bay, Mars; map 9; model confidence: high.

Candidate atlas associations (unverified):

- S353 (near): Blast door object (ambush_door) at [41.22, -91.26, 64.03] sliding open.
- S357 (near): Right door mechanism origin (mc_door_right) at [55.22, -81.72, 76.88] in the direction of the player's rightward retreat.
- S020 (near): Gatehouse wall trigger nav point (phase_6_gatehouse.pf_trigger_wall._nav_point) at [41.29, -91.46, 61.93].

Model uncertainty: Defensive cover barrier on the right threshold is visible world geometry without an independent landmark origin in Map 9; exact player feet XYZ is unmeasured.

## Section 07: core 11:40–13:20

[Original spatial output](chunks/spire/07/route.json) · [Original observations](chunks/spire/07/observations.json)

**11:30–11:45:** Player stands stationary facing the closed circular Cabal blast door while Ghost scans the wall console terminal; the central locking mechanism rotates counterclockwise and both blast door panels slide open horizontally.

Proposed region: Iron Line, Meridian Bay, Mars; map 9; model confidence: high.

Candidate atlas associations (unverified):

- S359 (interact): Door control button terminal console phase_6_gatehouse.pf_placement_button_door._object scanned by Ghost
- S353 (approach): Authored circular blast door entity ambush_door that unlocks and retracts
- S358 (near): Ghost deployment location phase_6_gatehouse.o_m05_ghost beside the terminal
- S031 (same_region): Trigger volume phase_6_gatehouse.pf_trigger_wall._trigger_volume surrounding the gatehouse door

Model uncertainty: Precise player standing coordinates within the corridor are unmeasured; landmark coordinates identify the door terminal console and blast door.

**11:45–11:55:** Player advances forward through the retracted circular blast doorway onto an elevated exterior platform landing overlooking the dirt courtyard as combat music begins and Cabal Phalanxes appear ahead.

Proposed region: Iron Line, Meridian Bay, Mars; map 9; model confidence: high.

Candidate atlas associations (unverified):

- S353 (cross): Player crosses the threshold of the opened circular blast door ambush_door
- S031 (cross): Gatehouse wall trigger volume phase_6_gatehouse.pf_trigger_wall._trigger_volume
- S020 (near): Navigation waypoint phase_6_gatehouse.pf_trigger_wall._nav_point at the doorway threshold

Model uncertainty: Walking speed and precise trajectory across the threshold platform are unmeasured.

**11:55–12:18:** Player holds position by the doorway frame, sidestepping into cover to the left and aiming down sights to eliminate advancing Cabal Phalanxes and an Imperial Phalanx before delivering a final melee blow.

Proposed region: Iron Line, Meridian Bay, Mars; map 9; model confidence: high.

Candidate atlas associations (unverified):

- S353 (near): Combat engagement takes place right outside and immediately adjacent to ambush_door
- S030 (same_region): Phase climax volume phase_6_gatehouse.sv_mars_m5_gatehouse_climax_so encompassing the gatehouse exterior combat
- S352 (same_region): Authored ambush controller o_device_invis_ambush for hostile wave spawn

Model uncertainty: Localized strafing movements and peeking from cover are not tracked by discrete sensor triggers.

**12:18–12:26:** Player sprints forward down off the metal landing and across the Martian red dirt trench terrain heading toward an inclined metal grating ramp.

Proposed region: Iron Line, Meridian Bay, Mars; map -1; model confidence: medium.

Candidate atlas associations (unverified):

- S047 (cross): Sequential progression volume tv_seq_d_o3_s01 spanning the trench between the gatehouse landing and ramp base
- S030 (cross): Gatehouse climax boundary phase_6_gatehouse.sv_mars_m5_gatehouse_climax_so encompassing trench departure

Model uncertainty: Feature S047 resides in map -1 (unresolved map scope); dirt terrain lacks discrete mesh polygons in the landmark atlas.

**12:26–12:35:** Player runs up the inclined metal grating ramp, jumps over a metal parapet barrier, and advances along the elevated platform walkway toward a circular rock-embedded vault door.

Proposed region: Iron Line, Meridian Bay, Mars; map -1; model confidence: medium.

Candidate atlas associations (unverified):

- S048 (cross): Sequential progression volume tv_seq_d_o3_s02 covering the ascending ramp and upper platform approach
- S027 (approach): Next phase navigation waypoint phase_7_warbase_goto.pf_objective_goto._nav_point marking the entrance portal

Model uncertainty: Transition between map -1 volume S048 and map 28 boundary occurs along this walkway; vertical elevation gain is observed visually.

**12:35–12:38:** Player pauses briefly at the end of the walkway as the circular vault door set into the rock wall rotates its central hub counterclockwise and retracts open.

Proposed region: Iron Line / The Legion's Keep transition; map 28; model confidence: high.

Candidate atlas associations (unverified):

- S027 (near): Phase 7 entrance navigation waypoint phase_7_warbase_goto.pf_objective_goto._nav_point at the rock portal threshold
- S036 (approach): Sequence volume tv_seq_d_o3_s03 positioned immediately inside the entrance portal

Model uncertainty: No standalone door object origin entity is present in map 28; S027 activity point anchors the portal doorway position.

**12:38–12:49:** Player traverses through the opened circular vault door into a lighted interior hallway, turning right around stacked cargo crates while Ghost announces 'We're getting close.', and passes through an inner doorway arch.

Proposed region: The Legion's Keep; map 28; model confidence: high.

Candidate atlas associations (unverified):

- S036 (cross): Sequence progression volume tv_seq_d_o3_s03 covering the lighted hallway and crate chamber

Model uncertainty: Interior walls, door frames, and crate placement details are not explicitly meshed in the trigger atlas.

**12:49–12:59:** Player ascends an inclined dark tunnel corridor lined with amber floor guide lights along both walls as HUD displays area banner 'THE LEGION'S KEEP' and 'DARKNESS ZONE'.

Proposed region: The Legion's Keep; map 28; model confidence: high.

Candidate atlas associations (unverified):

- S037 (cross): Sequence progression volume tv_seq_d_o3_s04 encompassing the dark ramp corridor leading into the keep

Model uncertainty: Continuous elevation gain along the ramp corridor is observed visually without continuous floor coordinates.

**12:59–13:11:** Player reaches the top of the ramp corridor as HUD updates objective to 'CAPTURE THE SPIRE', walks across an interior observation room with large panoramic windows overlooking the chasm and massive Cabal ship, and steps out onto an exterior ledge.

Proposed region: The Legion's Keep; map 28; model confidence: high.

Candidate atlas associations (unverified):

- S037 (cross): Sequence volume tv_seq_d_o3_s04 encompassing the observation chamber room
- S013 (approach): Bridge approach trigger volume tv_bridge_approach overlapping the exterior exit ledge

Model uncertainty: Ledge geometry and window frame partitions are contained within broad trigger boundaries.

**13:11–13:20:** Player drops down from the observation ledge onto the lower bridge concourse and moves toward the bridge ramp while Ghost says 'We have to cross that bridge.'.

Proposed region: The Legion's Keep; map 28; model confidence: high.

Candidate atlas associations (unverified):

- S013 (cross): Bridge approach volume tv_bridge_approach spanning the concourse and bridge ramp approach
- S008 (same_region): Hardpoint area trigger volume tv_hardpoint covering the bridge superstructure

Model uncertainty: Concourse drop height and exact lateral foot placement are unmeasured.

**13:20–13:30:** Player sprints up the grated metal bridge ramp and jumps up an elevated threshold facing the Spire ahead as Ghost announces 'There's the Spire! Straight ahead.' and two Cabal troops descend from above using jump-jets.

Proposed region: The Legion's Keep; map 28; model confidence: high.

Candidate atlas associations (unverified):

- S010 (cross): Trigger volume tv_bridge_spawn_close covering the initial bridge ramp where Cabal troops descend
- S038 (cross): Sequential progression volume tv_seq_d_o3_s05 traversing along the bridge toward the Spire
- S009 (approach): Bridge spawn trigger volume tv_bridge_spawn covering the bridge deck and enemy encounter area
- S011 (approach): Hostile unit trigger volume tv_legionary_sq2 for the descending bridge combatants

Model uncertainty: Player is in mid-sprint ascending the bridge ramp as the clip ends; bridge structure extends further into map 28.

## Section 08: core 13:20–15:00

[Original spatial output](chunks/spire/08/route.json) · [Original observations](chunks/spire/08/observations.json)

**13:10–13:20:** Player advances forward along a covered industrial metal gantry concourse under a curved overhanging ceiling, looking outward toward a massive Cabal command ship hovering in the night sky, and approaches two inclined corrugated metal ramps leading up to an illuminated rectangular portal archway.

Proposed region: The Legion's Keep; map 28; model confidence: medium.

Candidate atlas associations (unverified):

- S027 (approach): phase_7_warbase_goto objective nav point [35.56, -47.63, 97.65] marking the bridge approach concourse immediately prior to the bridge entrance
- S036 (cross): tv_seq_d_o3_s03 sequence trigger volume covering the concourse and base of the bridge entry ramps
- S048 (near): tv_seq_d_o3_s02 trigger volume in unresolved map -1 scope covering the prior observation ledge / concourse transition

Model uncertainty: Player coordinates along the gantry concourse are unregistered to world geometry; Trigger volumes reflect authored script zones rather than walkable floor surfaces

**13:20–13:26:** Player ascends two successive corrugated metal incline ramps through an illuminated rectangular archway portal, gaining elevation to emerge onto the open bridge catwalk.

Proposed region: The Legion's Keep; map 28; model confidence: medium.

Candidate atlas associations (unverified):

- S036 (cross): tv_seq_d_o3_s03 sequence trigger volume encapsulating the ramp incline and portal transition
- S010 (approach): tv_bridge_spawn_close trigger volume located at the bridge portal exit threshold

Model uncertainty: Elevation gain across the two ramps is observed visually but lacks exact vertical registration

**13:26–13:45:** Player emerges onto the open bridge catwalk, faces forward toward the distant Spire as two Cabal Legionaries drop in via jump thrusters, and advances forward while firing pulse rifle bursts and delivering a melee strike to eliminate both hostiles.

Proposed region: The Legion's Keep; map 28; model confidence: high.

Candidate atlas associations (unverified):

- S010 (cross): tv_bridge_spawn_close trigger volume positioned at the initial bridge span where the two Legionaries land
- S009 (near): tv_bridge_spawn volume covering the broader forward bridge deck
- S037 (cross): tv_seq_d_o3_s04 sequence trigger volume covering the bridge span

Model uncertainty: Trigger envelopes overlap extensively along the bridge corridor; Exact player position during combat maneuvering is uncalibrated

**13:45–13:57:** Player runs along the grated walkway into an enclosed covered underpass structure in the middle of the bridge, engaging and defeating an advancing Psion and multiple Legionaries around central barricades with rifle fire and a melee strike.

Proposed region: The Legion's Keep; map 28; model confidence: medium.

Candidate atlas associations (unverified):

- S037 (cross): tv_seq_d_o3_s04 sequence progression volume encompassing the central covered underpass span
- S011 (near): tv_legionary_sq2 trigger volume covering Cabal infantry waves advancing through the bridge underpass
- S004 (near): ap_wave_announce1 activity point [42.64, 66.35, 113.50] located in the central bridge underpass corridor

Model uncertainty: Internal division between open catwalk and underpass canopy is not isolated in package trigger polygons

**13:57–14:24:** Player maneuvers between metal crates and side barriers within and exiting the covered underpass, engaging a Legionary and two advancing Phalanxes by targeting exposed limbs to stagger and eliminate them, then advances past fallen enemies along the walkway.

Proposed region: The Legion's Keep; map 28; model confidence: medium.

Candidate atlas associations (unverified):

- S037 (cross): tv_seq_d_o3_s04 sequence volume covering the underpass exit and walkway corridor
- S015 (near): tv_phalanx_trench encounter trigger volume matching the observed Phalanx shield combat along this section

Model uncertainty: Player shifts laterally between local cover objects not individually cataloged in the landmark atlas

**14:24–14:41:** Player halts beside the conduit barrier on the right side of the catwalk, scopes in with a sniper rifle across the gorge to eliminate a distant Colossus, fires hand cannon rounds toward secondary targets, and then sprints forward across the illuminated open bridge span toward an entrance portal flanked by Cabal skull banners.

Proposed region: The Legion's Keep; map 28; model confidence: medium.

Candidate atlas associations (unverified):

- S038 (cross): tv_seq_d_o3_s05 sequence volume covering the forward open bridge deck and the skull portal entrance
- S013 (cross): tv_bridge_approach volume covering the northern span of the bridge catwalk up to the far portal
- S006 (approach): ap_wave_announce_drop1 activity point [7.63, 97.39, 128.09] located on the far elevated bridge structure across the gap

Model uncertainty: Colossus eliminated at long range across the chasm gap; enemy origin point is separate from player stance; Player sprint trajectory across the open span lacks intermediate tracking anchors

**14:41–14:45:** Player enters through the skull-banner portal into an enclosed inclined metal transit tunnel, running and sliding down the ramp before jumping out through the exit opening onto an elevated exterior platform at the base of the Spire.

Proposed region: The Legion's Keep; map 28; model confidence: medium.

Candidate atlas associations (unverified):

- S038 (cross): tv_seq_d_o3_s05 sequence progression volume containing the transit ramp tunnel connecting the bridge to the Spire platform
- S014 (approach): tv_preboss trigger volume enclosing the transition from the transit ramp onto the Spire approach platform

Model uncertainty: Transit tunnel interior geometry is fully enclosed with minimal discrete landmark features

**14:45–15:10:** Player emerges onto the elevated exterior platform directly beneath the towering Spire, shoots a Psion immediately upon exit, engages a Phalanx and another Psion beside support pillars, advances forward and jumps toward a cluster of square metal crates, crouching behind one to reload and peek-shoot at remaining Phalanxes as the clip concludes.

Proposed region: The Legion's Keep; map 28; model confidence: high.

Candidate atlas associations (unverified):

- S032 (cross): phase_7_5_warbase.pf_trigger_ascend._trigger_volume encompassing the exterior platform at the base of the Spire warbase
- S014 (cross): tv_preboss trigger volume covering combat encounters across the exterior platform leading to the Spire base
- S018 (approach): phase_7_5_warbase.pf_trigger_ascend._nav_point [-2.81, 115.15, 117.84] situated along the platform axis toward the Spire base
- S038 (cross): tv_seq_d_o3_s05 sequence volume covering the platform area

Model uncertainty: Specific metal crate cluster used for cover is not individually designated in atlas landmark points; Overlapping phase boundaries (phase 7.5 vs phase 8 warbase) share platform space

## Section 09: core 15:00–16:40

[Original spatial output](chunks/spire/09/route.json) · [Original observations](chunks/spire/09/observations.json)

**14:50–14:58:** Player maneuvers across the elevated metal walkway gantry, firing an arc pulse rifle around deployable metal barriers and containers to eliminate a Phalanx and a Psion.

Proposed region: Legion's Keep; map 28; model confidence: medium.

Candidate atlas associations (unverified):

- S036 (near): Authored approach volume tv_seq_d_o3_s03 positioned along the entry gantry corridor leading to the warbase
- S010 (approach): tv_bridge_spawn_close volume encompassing the near-bridge catwalk threshold

Model uncertainty: Exact player coordinates along the catwalk are unmeasured without floor mesh or camera registration; Authored trigger volumes overlap broadly along the walkway corridor

**14:58–15:18:** Player advances forward along the metal platform past deployable cover, crouches behind a square crate to eliminate a shielded Phalanx, then sprints and jumps over a fallen Cabal body to melee two Psions stationed near containers at the end of the walkway.

Proposed region: Legion's Keep; map 28; model confidence: high.

Candidate atlas associations (unverified):

- S037 (cross): Corridor volume tv_seq_d_o3_s04 spanning the transition from the walkway approach toward the interior base grounds
- S004 (near): Activity point ap_wave_announce1 located near the gantry exit corridor

Model uncertainty: Preceding chunk endpoint at 910s aligns with the crate cover, but exact player foot placement is unmeasured

**15:19–15:26:** Player traverses an ascending dirt canyon pathway bounded by rocky hillsides and angled industrial Cabal metal struts, climbing toward an illuminated open plaza.

Proposed region: Legion's Keep; map 28; model confidence: high.

Candidate atlas associations (unverified):

- S015 (cross): Authored volume tv_phalanx_trench covering the transitional canyon/trench incline into the main base
- S009 (approach): tv_bridge_spawn volume extending over the base entry boundary

Model uncertainty: Slope gradient and elevation rise are visible on screen but not tied to exact world height coordinates

**15:26–15:38:** Player emerges into the open illuminated plaza facing curved steps leading up to a fortified Cabal bunker; upon taking heavy concussive explosive fire from Legionaries, player retreats backward down the dirt slope to recover shields.

Proposed region: Legion's Keep; map 28; model confidence: high.

Candidate atlas associations (unverified):

- S011 (cross): Combat encounter volume tv_legionary_sq2 covering the courtyard entry and staircase threshold
- S034 (near): phase_7_5_warbase.sv_mars_m5_climax_1_so volume enclosing the lower courtyard encounter space

Model uncertainty: Exact retreat distance down the incline is observed relative to screen frame but uncalibrated in world meters

**15:38–15:56:** Player equips a hand cannon and flanks upward along the left dirt embankment onto an elevated ledge, eliminating Legionaries, defeating a thruster-propelled Centurion at close range with gunshots and melee, and picking off a Psion behind a low concrete barrier before descending back to the plaza floor.

Proposed region: Legion's Keep; map 28; model confidence: high.

Candidate atlas associations (unverified):

- S014 (cross): tv_preboss volume encompassing the upper tiered flanking ledge and bunker forecourt
- S008 (near): tv_hardpoint main encounter boundary volume covering the courtyard arena

Model uncertainty: Height offset of the left embankment ledge relative to courtyard ground is estimated visually

**15:57–16:11:** Player reloads weapon and walks across the open courtyard directly to a large stone pillar featuring a circular mechanical aperture, approaching within arm length and interacting to deploy Ghost into the central socket.

Proposed region: Legion's Keep; map 28; model confidence: high.

Candidate atlas associations (unverified):

- S364 (interact): specops_warbase_key.vex_pillar origin at [-4.77, 114.09, 122.65] directly matching the interacted stone conduit pillar
- S018 (approach): phase_7_5_warbase.pf_trigger_ascend._nav_point at [-2.81, 115.15, 117.84] coincident with the pillar interaction point
- S366 (near): specops_warbase_key.o_cable origin at [-2.79, 115.13, 114.72] representing the heavy cables attached to the pillar

Model uncertainty: Player standing position is closely adjacent to S364 within arm reach, but exact player foot XYZ is not tracked in package

**16:11–16:49:** Player steps back several paces from the stone pillar and remains stationary in the courtyard, looking upward while the pillar iris opens, emits a blinding flash, projects a horizontal laser beam to the adjacent matching pillar, disconnects cables, and fractures into floating geometric cubic blocks that levitate into rings before dissipating into motes, leaving an antenna spire atop the pillar.

Proposed region: Legion's Keep; map 28; model confidence: high.

Candidate atlas associations (unverified):

- S364 (near): Primary stone pillar specops_warbase_key.vex_pillar at [-4.77, 114.09, 122.65] undergoing physical deconstruction
- S363 (near): specops_warbase_key.o_laser origin at [-3.95, 114.99, 122.77] precisely matching the horizontal laser beam projector origin
- S365 (near): specops_warbase_key.garden_key origin at [-3.28, 113.76, 137.91] representing the elevated spire antenna formed atop the pillar
- S367 (near): specops_warbase_key.o_minotaur_eye at [-33.33, 114.99, 122.77] matching the laser target socket on the secondary pillar

Model uncertainty: Player position is stationary a few paces south/back from the pillar, but exact standing coordinates are unmeasured

## Section 10: core 16:40–18:20

[Original spatial output](chunks/spire/10/route.json) · [Original observations](chunks/spire/10/observations.json)

**16:30–16:58:** Player stands stationary on the elevated circular stone platform, facing the stone pillar mechanism while observing the deconstruction and energy beam activation sequence.

Proposed region: The Legion's Keep; map 28; model confidence: high.

Candidate atlas associations (unverified):

- S367 (near): Circular aperture conduit on left stone pillar matches package origin specops_warbase_key.o_minotaur_eye where the Vex eye mechanism is seated.
- S364 (near): Opposite stone pillar receiving the horizontal energy beam corresponds to specops_warbase_key.vex_pillar.
- S365 (near): Floating geometric blocks and upper spire antenna match specops_warbase_key.garden_key situated ~15m above pillar base.

Model uncertainty: Exact player foot position on the platform is unmeasured due to absence of camera registration and collision mesh.

**16:58–17:10:** Player turns approximately 90 degrees left, steps forward along the platform edge, aims down sights across the courtyard walkway, and fires primary rifle bursts at Primus Sha'aull before taking incoming fire.

Proposed region: The Legion's Keep; map 28; model confidence: high.

Candidate atlas associations (unverified):

- S012 (near): Player targets Primus Sha'aull emerging from the boss encounter boundary tv_boss across the courtyard walkway.
- S011 (same_region): Accompanying Cabal Legionary squad occupies the combat zone bounded by tv_legionary_sq2.

Model uncertainty: Player remains on the elevated platform edge while targets occupy the opposite walkway.

**17:10–17:16:** Player retreats rightward, leaps off the elevated platform edge, dropping downward into the entrance of a covered trench tunnel under heavy enemy fire.

Proposed region: The Legion's Keep; map 28; model confidence: high.

Candidate atlas associations (unverified):

- S015 (cross): Player drops from the elevated platform into the covered trench tunnel defined by tv_phalanx_trench, transitioning downward to trench elevation (~Z 102).

Model uncertainty: Vertical drop trajectory and exact landing position within the trench threshold are unmeasured.

**17:16–17:47:** Player maneuvers within the covered trench tunnel, moving between the outer aperture and an interior partition wall for shield recovery, firing Arc grenade, primary rifle bursts, sniper critical shot, and melee strikes against enemies advancing at the threshold.

Proposed region: The Legion's Keep; map 28; model confidence: high.

Candidate atlas associations (unverified):

- S015 (cross): Player actively maneuvers, takes cover, and engages advancing enemies entirely within the subterranean trench volume tv_phalanx_trench.
- S012 (near): Primus Sha'aull advances to the trench opening and is engaged from within the tunnel threshold.

Model uncertainty: Exact interior partition layout and subterranean walkable floor mesh are not represented in authored trigger volumes.

**17:47–17:54:** Player turns 180 degrees away from the front combat threshold and sprints out through the rear exit of the trench tunnel, ascending an outdoor dirt slope surfaced with rectangular metal traction plates.

Proposed region: The Legion's Keep; map 28; model confidence: high.

Candidate atlas associations (unverified):

- S015 (cross): Player exits the rear boundary of tv_phalanx_trench emerging onto the outdoor slope.
- S009 (cross): Player transitions out toward the bridge/courtyard approach volume tv_bridge_spawn.

Model uncertainty: Outdoor terrain slope geometry is not modeled as walkable mesh in the atlas.

**17:54–18:15:** Player advances forward across the open courtyard, fires rifle bursts at Primus Sha'aull around concrete barriers, defeats an elevated Legionary, and ascends a metal ramp where Primus Sha'aull lands; executes point-blank sidearm rapid fire until the boss disintegrates.

Proposed region: The Legion's Keep; map 28; model confidence: high.

Candidate atlas associations (unverified):

- S021 (near): Player defeats Primus Sha'aull in the boss arena at the metal ramp, directly fulfilling phase_8_warbase.pf_kill_boss._nav_point.
- S016 (same_region): Combat engagement occurs within the overarching arena kill volume kv_boss_arena.
- S012 (near): Final boss confrontation occurs on the ramp adjoining tv_boss.

Model uncertainty: Exact path around courtyard barriers to the ramp is unmeasured.

**18:15–18:28:** Player turns toward the new objective waypoint ('CLAIM THE EYE'), collects dropped loot, sprints across the yard, jumps over rock ledges and ascends dirt and metal ramps returning to the elevated stone spire platform.

Proposed region: The Legion's Keep; map 28; model confidence: high.

Candidate atlas associations (unverified):

- S019 (approach): Player follows the 'CLAIM THE EYE' objective waypoint directing toward phase_8_warbase.pf_objective_button_b._nav_point at the pillar conduit.
- S367 (approach): Return path converges onto specops_warbase_key.o_minotaur_eye on the elevated stone platform.

Model uncertainty: Ascent route over natural rock ledges and ramps is unmeasured in trigger-volume geometry.

**18:28–18:30:** Player halts directly in front of the circular aperture conduit on the stone pillar, bringing up the '[Square] Deploy Ghost' interaction prompt at clip conclusion.

Proposed region: The Legion's Keep; map 28; model confidence: high.

Candidate atlas associations (unverified):

- S367 (interact): Player stands directly at the conduit face to deploy Ghost into specops_warbase_key.o_minotaur_eye.
- S361 (interact): Prompt corresponds directly to button placement object phase_8_warbase.pf_placement_button_b._object.
- S360 (near): Conduit cage housing corresponds to phase_8_warbase.o_minoeye_cage.

Model uncertainty: Clip terminates exactly as the prompt appears before Ghost deployment animation executes.

## Section 11: core 18:20–19:17

[Original spatial output](chunks/spire/11/route.json) · [Original observations](chunks/spire/11/observations.json)

**18:10–18:19:** Player stands on the raised circular metal platform as Primus Sha'aull disintegrates, then traverses forward across radial floor plates toward the perimeter edge and steps.

Proposed region: The Legion's Keep; map 28; model confidence: high.

Candidate atlas associations (unverified):

- S021 (near): Authored boss kill nav point (phase_8_warbase.pf_kill_boss._nav_point) where Primus Sha'aull is defeated on the elevated circular platform
- S005 (near): Activity point (ap_ogre_announce) situated on the upper arena platform near the boss encounter area
- S016 (same_region): Boss arena volume envelope (kv_boss_arena) encompassing the encounter perimeter

Model uncertainty: Exact player coordinates on the circular metal platform are unmeasured; landmark coordinates refer to the package boss kill nav point S021.

**18:19–18:24:** Player steps off the elevated metal platform rim, dropping downward onto the red dirt slope below, and advances forward across the dirt terrain past fallen Cabal corpses and ammo pickups.

Proposed region: The Legion's Keep; map 28; model confidence: medium.

Candidate atlas associations (unverified):

- S021 (near): Platform departure point adjacent to the boss kill nav point (phase_8_warbase.pf_kill_boss._nav_point)
- S006 (approach): Activity point (ap_wave_announce_drop1) situated along the descent path between the boss platform and the central basin
- S033 (same_region): Phase 8 warbase climax volume (sv_mars_m5_climax_2_so) covering the descent terrain

Model uncertainty: Path across unmeshed red dirt slope between the elevated platform and the stone structure lacks discrete package path triggers.

**18:24–18:29:** Player sprints forward along the descending red dirt pathway, passing dead Cabal combatants and metal containers, approaching the weathered stone pillar structure and coming to a halt directly facing its circular aperture.

Proposed region: The Legion's Keep; map 28; model confidence: high.

Candidate atlas associations (unverified):

- S019 (approach): Objective interaction nav point (phase_8_warbase.pf_objective_button_b._nav_point) at the circular Ghost deployment aperture on the stone pillar
- S360 (approach): Authored object origin for the Minotaur eye cage structure (phase_8_warbase.o_minoeye_cage) housing the aperture
- S364 (near): Companion Vex stone pillar (specops_warbase_key.vex_pillar) passed on the right side during approach to the aperture

Model uncertainty: Authored feature points represent object origins and interaction nodes rather than continuous player footing.

**18:29–18:46:** Player stands stationary facing the circular aperture on the stone pillar, holding the deploy button to place the Ghost inside, then waits as the aperture mechanism spins, glows, and charges the Eye through mission completion.

Proposed region: The Legion's Keep; map 28; model confidence: high.

Candidate atlas associations (unverified):

- S019 (interact): Authored objective interaction nav point (phase_8_warbase.pf_objective_button_b._nav_point) for the 'Deploy Ghost' prompt at the circular aperture
- S361 (interact): Object placement entity (phase_8_warbase.pf_placement_button_b._object) for the interactive button node on the pillar aperture
- S367 (interact): Object origin for the Vex eye (specops_warbase_key.o_minotaur_eye) placed inside the aperture conduit to be charged
- S364 (near): Companion Vex pillar (specops_warbase_key.vex_pillar) linked by conduit cables/laser opposite the interaction platform

Model uncertainty: Stationary interaction point is tightly bounded by authored placement objects S360, S361, S367 and nav point S019, but exact player standing position is unmeasured.

**18:46–18:53:** Player turns roughly 90 degrees right away from the stone pillar aperture and walks across the red dirt ground toward a dark metal supply crate and dead Cabal soldier, collecting a glowing green engram.

Proposed region: The Legion's Keep; map 28; model confidence: high.

Candidate atlas associations (unverified):

- S360 (near): Departure point from the Minotaur eye cage structure (phase_8_warbase.o_minoeye_cage) as the player turns rightward
- S364 (near): Companion Vex pillar (specops_warbase_key.vex_pillar) situated adjacent to the dirt area where loot dropped
- S028 (near): Activity point (phase_7_5_warbase.ap_clear_obj) located in the adjacent dirt clearing

Model uncertainty: Loot drop location is dynamic; movement across the dirt ground is guided by item visibility rather than an authored mission path.

**18:53–19:04:** Player advances forward along the perimeter cliffside dirt path, keeping the circular platform structure on the left and the canyon overlook on the right, passing Cabal metal crates, industrial cooling panels, and metal railings.

Proposed region: The Legion's Keep; map 28; model confidence: medium.

Candidate atlas associations (unverified):

- S008 (same_region): Broad warbase hardpoint trigger envelope (tv_hardpoint) covering the upper perimeter facilities and canyon overlook
- S034 (same_region): Climax encounter volume (phase_7_5_warbase.sv_mars_m5_climax_1_so) spanning the upper warbase facility walkway

Model uncertainty: Walkway along the cliffside perimeter lacks distinct point markers in map-28; covered generally by broad facility trigger envelopes.

**19:04–19:15:** Player runs down an angled metal ramp onto a lower metallic deck, crosses the deck past large Cabal containers, approaches a raised platform section with an open illuminated square floor hatch, and jumps toward the hatch opening as the countdown timer runs out.

Proposed region: The Legion's Keep; map 28; model confidence: medium.

Candidate atlas associations (unverified):

- S032 (near): Warbase ascend trigger volume (phase_7_5_warbase.pf_trigger_ascend._trigger_volume) encompassing ramp and deck elevation transitions
- S008 (same_region): Broad hardpoint facility envelope (tv_hardpoint) containing the lower metallic deck structures

Model uncertainty: Specific lower deck ramp and illuminated floor hatch lack discrete authored activity points or object origins in map-28; geometry remains unresolved beyond general facility bounds.

