# Iron Tomb chamber and escape source, 2026-12-02

The installed Orbis 01.33 build 56578 mission uses Site 6 map 19, state 0, slice 152. The scene entry is `8179e09d`, the mission resource list is `817a8d42`, and the Site 6 group-2 descriptor is `817a8d44`. The map reference is `817e49a2`. The build manifest identifies activity package `ps4_cosmo_plaguelands_activit_07d4_3.pkg` with SHA-256 `0361e089b8301d4951124b40e80b467fa7ead21031728ac7f66f1ea07819fc09`. [Earlier Site 6 scanner and placement joins](roi-tomb-site6-scanner-source.json)

## Vault passage

| Placement | Sensor and config | Template and motion component | World origin |
| --- | --- | --- | --- |
| Outer vault | `eff29b22/F4/1`, `817a8e89` | `817a8e8a`, `817a8ef1` | (195.345, 884.132, −297.450) |
| Inner vault | `eff29b22/F4/2`, `817a8e8b` | `817a8e8c`, `80ceb8ba` | (92.502, 986.877, −297.450) |
| Left main leaf | `eff29b22/F4/7`, `817a8e92` | `817a8e93`, `80cece56` | (39.293, 1037.285, −293.515) |
| Right main leaf | `eff29b22/F4/8`, `817a8e94` | `817a8e95`, `80cece55` | (42.010, 1040.003, −293.515) |
| Arena blocker | `eff29b22/F4/9`, `817a8e96` | `817a9499`, collision component `817a949a` | (38.215, 1036.020, −299.118) |

The placement template references are at config +`0x4e0` and the origins are at +`0x510`. Outer placement `817a8d6f` binds `817a8e89` in map 19 with no phase restriction. The inner door and both main leaves are independent F4 allocations in the same group. Site 6 F22:89 binds the elevator doors. F22:90 binds the lighting.

The PS4 F4 device-argument consumer dispatches wire channel 0 through `5d344b → 5d26c0`, with applied revision at runtime +`0x730`. Channel 2 dispatches through `5d34f9 → 5d2920` and applies newer position revisions at +`0x740`, with current at +`0x2b8` and target at +`0x2c4`. F22 channel 0 reaches the latter position setter through `5d3eb0`. The exact outer component `817a8ef1` includes `position_on` and `position_off` hashes at +`0xcd0` and +`0xcd4`. Its +`0xcd8` hash is empty, whereas the inner door uses `open` and the main leaves use `position`. Its selector-related operand at +`0xc48` also differs. The runtime comparison settled outer-vault channel 2 at 1, applied revision 2, while channel 0 remained at 1. The Titan crossed under ordinary input from (195.37, 882.67) through (193.45, 884.68) to (188.62, 889.31), establishing target 1 as open for that placement.

The arena blocker template has one component, `817a949a`, whose +`0x600` references Havok resource `817a949b` (SHA-256 `5b7507efb8cacf2d5f4e071098810dc4eebcd79a6806b286792da6e1edaeeaa7`). The `hkpConvexVerticesShape` stores eight vertices at +`0x220` as two transposed groups of four. They form a local box with X ±0.500001, Y ±5 and Z 0–10. Applying the F4 placement rotation and origin yields world bounds (35.361, 1033.166, −302.654) through (46.068, 1043.873, −288.512). During the main door probe both physical leaves were at motion 1 revision 2. The Titan stopped at (41.94, 1038.39, −297.11), which transforms to local (0.958, 1.628, 4.468) against the +X blocker face. The blocker has no device motion component. Its removal is a separate F4 lifetime change when the player earns chamber-door access. The exact retail activation interval for this blocker is unresolved.

## Interactions and Remnants

| Placement | Source position or binding |
| --- | --- |
| Replicator access monitor `de5cc722/F28/48` | Config `817a8de9` +`0x2a0` references F58:87. The octagon spans x12.75–25.41, y1053.74–1066.91 and z−297.81 to −291.81. (21, 1056, −297.19) is inside. |
| First self-destruct prompt, F4:120 | `817a8ee9`, (17.891, 1061.230, −297.017), F32:27 config `817a9591` |
| Second self-destruct prompt, F4:121 | `817a8eea`, (17.885, 1061.235, −297.026), F32:36 config `817a95a1` |
| Shared Ghost scanner, `de5cc722/F63/26` | (18.072, 1061.070, −297.356), 40.0 placement-duration override. Floor at (19, 1060) is z−297.192. |
| Required Iron Axe, `eff29b22/F4/3` | Config `817a8e8d`, template `817a8e8e`, (13.173, 1066.905, −296.647). Approach from (14, 1066, −297.194). |

Both retail chamber scans use the same station. The first **Scan** prompt initiates self-destruct and causes Felwinter's suspended body to pull upward and drop the Axe. The HUD objective is **Take the Axe**, and the interaction prompt is **Pick Up Relic**. Felwinter descends after the pickup. Jolder and Gheleon are presented together after Felwinter's defeat. The three fixed actors are `eff29b22/F2/66,68,70`, and the installed F40 presentation controllers 125, 126 and 127 name the corresponding F1 squads 65, 67 and 69 at config +`0x2b8`. The F44:277–279 intro effect positions are (12.616, 1066.748, −297.154), (3.407, 1085.715, −301.384) and (−7.922, 1077.726, −301.384), from `817a8e0c` rows `0x7d0`, `0x800` and `0x830`. The combatant templates have a local origin. The intro effect positions alone do not prove native combatant insertion. The current server stages progress on actual fixed-actor deaths. They do not replay every retail emergence or explosion effect. [Retail solo scan and Axe pickup](https://www.youtube.com/watch?v=fdwRAmYHtRw), [fixed combatant joins](roi-tomb-fixed-combatants.json)

Site 6 navigation points are packed in `817a95bb`. Position offsets for chamber entry, console access, first scan, Axe, boss and second scan are `0x400`, `0x5e0`, `0x490`, `0x430`, `0x460` and `0x580`, respectively. These are F44:52, 90, 63, 59, 60 and 81. The Axe waypoint is near (16.790, 1062.494, −296.068). Its pickup lies about six metres beyond the marker.

PS4 default Axe controls use R1 for light swings and R2 for the heavy slam. Light kills can return two charges. Standing within range of a lit brazier shows **Rekindling** while the Axe recharges. The Axe breaks the Remnants' active shields. Conventional weapons can damage the body while its shield is down. The nearest brazier on the scanner's upper floor is (25.709, 1062.775, −297.163). Other urn origins in F4:10–15 order are shown below. [Retail Axe mechanics](https://gameranx.com/features/id/76416/article/destiny-rise-of-iron-everything-you-need-to-know-about-the-iron-axe/), [shield behavior](https://www.destinypedia.com/Remnant_Iron_Lord), [retail rekindling](https://www.youtube.com/watch?v=fdwRAmYHtRw&t=35s)

| F4 slot | Config | Urn position |
| --- | --- | --- |
| 10 | `817a8e97` | (−28.522, 1099.136, −301.420) |
| 11 | `817a8e98` | (−44.370, 1071.078, −299.933) |
| 12 | `817a8e99` | (25.709, 1062.775, −297.163) |
| 13 | `817a8e9a` | (34.761, 1099.216, −304.328) |
| 14 | `817a8e9b` | (−20.909, 1047.730, −304.322) |
| 15 | `817a8e9c` | (9.106, 1123.687, −299.933) |

## Countdown, route and retry

The retail HUD switches to **Escape the Explosion** near 19:40 of the recording. The first clearly legible countdown sample is 0:51 near 19:48 and the last sample before crossing is 0:29. A 60-second timer starting with the second scan agrees with those observations. The objective card obscures the initial displayed value. The countdown applies to F32:39 config `817a95a4`, definition +`0x538`. The installed F44:79 route point is (199.533554, 879.901001, −296.636780) from `817a95bb` position +`0x550`. F28:51 config `817a8dec` +`0x2a0` binds F58:77 in `817a95bc` row `0x1020`. The volume starts just beyond the outer door on the return trip. (195, 883, −297.52) is the first occupied mesh point on the screened path, and (198, 880, −297.69) is comfortably inside. The neighboring F28:50 door-close monitor binds F58:76 and is earlier along the corridor. [Retail countdown and escape](https://www.youtube.com/watch?v=TdEyKIsOaJw&t=1178s)

The static return route covers roughly 250 metres across the admitted Site 6 map. Follow the existing entry path in reverse. From (19, 1060, −297.192), take the console lip through (21.5, 1054.5, −297.192), (22, 1054, −297.854), and (22.5, 1053.5, −297.189). Then follow the table. Yaw is `atan2(dY, dX)` from the current waypoint. This mesh export covers the walking surface and excludes client-controlled objects and enemies. The installed outer checks are supported by the separate native crossing. Use the route to identify the corridor and check actual doors and lips in the client.

| Return waypoint | X | Y | Floor Z | Approximate incoming yaw |
| --- | ---: | ---: | ---: | ---: |
| Chamber edge | 34 | 1048 | −297.15 | −26° |
| Inside main doorway | 38 | 1044 | −296.83 | −45° |
| Outside main doorway | 46 | 1037 | −296.79 | −41° |
| East ramp start | 54 | 1029 | −297.24 | −45° |
| Ramp | 62 | 1019 | −296.40 | −51° |
| Ramp crest | 78 | 1002 | −295.55 | −47° |
| Inner-vault approach | 85 | 995 | −296.24 | −45° |
| Inner vault | 93 | 985 | −296.70 | −51° |
| Far end of straight corridor | 99 | 979 | −297.54 | −45° |
| Mid-corridor | 144 | 934 | −297.54 | −45° |
| Near outer-vault approach | 189 | 889 | −297.54 | −45° |
| Escape volume | 199.5 | 881.5 | −297.69 | −36° |

Expiry activates the named F30:147 toggle `replicator_explosion_killvolume_toggle`, config `817a8e36` +`0x228`, with the installed F58:280 `replicator_explosion_killvolume` in `817a8e0d` row `0x2700`. The native hard-wipe service handles the solo timeout and fresh checkpoint readiness. The constructor clears the blast volume before a fresh spawn. On a confirmed retry the encounter returns to the final scan with its earned combat and a fresh interaction revision. The checkpoint uses installed chamber group `3e774ad3` near (24.588, 1054.635, −297.179). The published escape spawn group `cf6e9041` is inside the success volume and cannot serve as a pre-scan retry group. A successful exit clears the objective countdown and closes the outer vault through channel 2 before the existing ending fade. The countdown and recovery are reconstructed policy. The live run has yet to independently qualify expiration and recovery. [Installed respawn groups and volumes](roi-tomb-site6-respawn-source.json)

## December 2, 2026 UTC · Axe and fixed Remnant receivers

The exact installed ground spawn points come from the count-one
`8080132b` array in each squad definition. Its field is `+0x30` and the
point row begins at `+0x3c0`. Use the live fixed-actor handle for aim once
the actor moves.

| Site 6 fixed actor | F2 config | F1 squad and definition | World XYZ | C12 combatant |
| --- | --- | --- | --- | --- |
| F2:66 | `817a8e19` | F1:65, `817a8e5e` | (12.479, 1066.888, −297.203) | `460a312b` |
| F2:68 | `817a8e1a` | F1:67, `817a8e5f` | (3.406, 1085.712, −301.462) | `21d3c0a5` |
| F2:70 | `817a8e1b` | F1:69, `817a8e60` | (−7.910, 1077.722, −301.446) | `fdbcf085` |

All three report member `cfbda243`. F3:32 `817a8e11` uses selector 2
for policy row 0. Fixed F2 allocation is independent of the corresponding
F1 member's zero dynamic demand. The 56578 common `80800810` getter
publishes body and shield values without any server request flag. C06
`808005d9` field 0 carries the actor generation, fields 8 and 9 carry
optional quantized body and shield values, and field 10 carries retirement.
Use the existing fixed-actor body observer and
`d1-sensor-inspect -input TRACE -client-build orbis-56578 -key eff29b22 -variant 2 -history`
to correlate a live actor with its generation and C06 fields. A qualified
terminal C12 names the selected owner, exact combatant and squad member.
The adapter requires matching current-life F2 death evidence. The two
last Remnants earn separate proofs in the same stage. A checkpoint retry
clears current-stage combat observations while preserving stages already
earned. The exact Remnant C12 and live shield break remained pending at
this offline cutoff. [Common 56578 vitality getter](roi-raid-foundry-vitality-observation.md)

F4:3 uses config `817a8e8d` and template `817a8e8e`. Template component
5 is the native carry definition `817c2e0f` of class `80802580`. Its
definition root is `0x5b8`; the `+0x490` operand names carried child
`817c2e20` and the `+0x4b0` release-child operand is empty. The urns
share template `817c28cd`, whose component `817c28d4` is the installed
condition volume definition of class `80aacc68`. Current authority enables
those F4 placements after the first scan. Actual rekindling and heavy-attack
recoil remain native play checks.

The Axe pickup now requires an admitted C06 record from the current
resource epoch and a current-generation, rising sequence with a live
bound entity attached to the selected F12 player. A matching replacement
generation may start at sequence 1. A previously observed live Axe whose
current bound-entity getter reports death can restart before the first
pickup or during either boss stage. A missing or stale observation and an
ordinary live drop cannot force a restart. A foreign parent cannot earn the
pickup. Ordinary promotion to
the Felwinter stage retains the held object's generation. The focused Orbis
outer-ingress test covers these cases. The campaign, Tomb, cinematic, carry
and Foundry-recharge Go cohorts passed locally. The frozen rev160 native
candidate predates the two Axe fixes.
