# Media Observations: The Garden's Spire (`act_mars_m05_warbase`)

## Coverage Summary

All seven video segments (`media/video/part-00.mp4` through `part-06.mp4`) and all seven audio segments (`media/audio/part-00.m4a` through `part-06.m4a`) listed in `media/manifest.json` (`1157.42s` total duration) were directly inspected prior to the context checkpoint. No timeline details were inferred from subtitle tables or general game knowledge.

| Part | Original Time (s) | Duration (s) | Video & Audio Inspected | High-Level Progression |
| --- | --- | --- | --- | --- |
| `part-00` | `0.00 – 180.02` | `180.02` | 100% | Orbit-to-surface fly-in narration & descent music swell (`0s–38s`), Barrens insertion & landing VO (`39s–45s`), Scablands combat (`79s–162s`), Firebase Rubicon entry & arrival VO (`174s–179s`). |
| `part-01` | `180.00 – 360.00` | `180.00` | 100% | `LOCATE THE SPIRE` objective update (`181s`) and exterior Cabal combat across Firebase Rubicon up to the circular tunnel (`180s–360s`). No VO or scripted music cues. |
| `part-02` | `360.00 – 540.00` | `180.00` | 100% | Tunnel into Rubicon Wastes & tower-spotted VO (`382s–390s`), tower combat (`391s–442s`), terminal proximity VO (`443s–444s`), tower scan VO + Cabal alarm + post-alarm VO (`445s–464s`), Iron Line entry VOs (`504s–508s`, `514s–516s`), and ambush alarm + combat music start (`529s–539s`). |
| `part-03` | `540.00 – 720.00` | `180.00` | 100% | Iron Line 3-wave ambush with Cabal horn announcements at Wave 2 (`583s–588s`) and Wave 3 (`622s–628s`), music resolution (`670s–672s`), post-ambush Ghost VO (`674s–678s`), gate lock scan (`684s–696s`), and gate opening with low Cabal underscore (`697s–719s`). |
| `part-04` | `720.00 – 900.01` | `180.01` | 100% | Clearing exit Phalanxes (`720s–737s`), tunnel VO approaching The Legion's Keep (`760s–761s`), entering Darkness Zone (`775s–779s`), bridge overlook VO (`792s–793s`), bridge ramp Spire-spotted VO (`807s–809s`), and bridge/courtyard combat (`810s–899s`). |
| `part-05` | `900.00 – 1080.01` | `180.01` | 100% | Ascending to upper platform while `preboss` Cabal remain alive + Ghost VO (`930s–933s`), clearing `preboss` (`934s–958s`), conduit-spotted VO (`959s–963s`), conduit scan + Ghost VO (`969s–981s`), Spire awakening score (`981s–1016s`), and Primus Sha'aull spawn + boss score (`1017s–1079s`). |
| `part-06` | `1080.00 – 1157.42` | `77.42` | 100% | Primus Sha'aull defeat & boss score outro (`1080s–1099s`), claiming the Eye at the conduit (`1108s–1123s`), `MISSION COMPLETE` banner + final Ghost VO (`1124s–1132s`), and 30s countdown to black (`1125s–1156s`). |

---

## Timestamped Dialogue & Music Observations

### `part-00` (`0.0s – 180.0s`)
1. **`00:12 – 00:29` (`12s – 29s`) — Fly-in Loading Narration (Dialogue)**
   - **Modality**: Audible Ghost speech + visible subtitle during the orbital descent loading screen (no HUD Ghost icon).
   - **Paraphrase**: Ghost explains his plan to charge the Gate Lord's Eye by freeing a Vex Spire held deep inside the Cabal Warbase where Cabal defenses are strongest, warning the Guardian to be ready for war.
   - **Apparent Trigger & Match**: Native client fly-in loading narration prior to playable surface insertion. No server-side F5 controller in `3d68033c` corresponds to this briefing; must remain client-owned.
2. **`00:30 – 00:38` (`30s – 38s`) — Orbital Descent Stinger (Music)**
   - **Modality**: Audible brass/percussion swell during the jumpship dive to Mars, fading to black at `36s–38s`.
   - **Apparent Trigger & Match**: Client fly-in transition audio; not a server-issued F5 controller.
3. **`00:40 – 00:44` (`40s – 44s`) — Barrens Opening Landing VO (Dialogue)**
   - **Modality**: Audible Ghost speech + visible subtitle + top-right HUD Ghost icon, starting ~1–2s after transmatting into The Barrens (`NEW MISSION: THE GARDEN'S SPIRE` banner at `39s–43s`).
   - **Paraphrase**: Ghost announces arrival on the surface and urges fighting their way into the Cabal Warbase.
   - **Apparent Trigger & Match**: Playable insertion in `barrens` (`map_bubble: 18`), ~25 native ticks after entering `ActivityLifetimePlaying` (or initial `activity.ready`). Matches `3d68033c:5:4` (`seq_d_o1_s01`, tag `80d00a67`, dur `2.732s`, `mode: 0`).
4. **Unobserved in `part-00`: `seq_d_o1_s02` (`3d68033c:5:5`)**
   - Between `79s` and `171s`, the player rides into Scablands, fights Cabal (`84s–162s`), and rides through the canyon toward Firebase Rubicon. The package controller `3d68033c:5:5` (`seq_d_o1_s02`, `mode: 2`, bound to spatial volume `3d68033c:58:42` `tv_seq_d_o1_s02` in `map_bubble: 16`, paraphrased: warning the Guardian to brace themselves as they come up on the Warbase) **never played** in the reference walkthrough and has no `family: 29` trigger sensor in `sensor-catalog.json`.
5. **`02:54 – 02:59` (`174s – 179s`) — Firebase Rubicon Arrival VO (Dialogue)**
   - **Modality**: Audible Ghost speech + visible subtitle + top-right HUD Ghost icon as the player rides through the canyon into `FIREBASE RUBICON` (area banner at `178s–179s`, objective updates to `LOCATE THE SPIRE` at `181s`).
   - **Paraphrase**: Ghost says he needs to locate the Spire and tells the Guardian to keep moving while he scans for a good vantage point.
   - **Apparent Trigger & Match**: Crossing the `"rubicon"` goto trigger (`33ccb0f0:29:44` `phase_1_rubicon_goto.pf_objective_goto._player_trigger` in `map_bubble: 20`), which overlaps `tv_seq_d_o1_s03` (`3d68033c:58:43`). Matches `3d68033c:5:6` (`seq_d_o1_s03`, tag `80d00a69`, dur `3.903s`, `mode: 2`).

### `part-01` (`180.0s – 360.0s`)
- **No Dialogue or Scripted Music**: The player fights Cabal across Firebase Rubicon (`180s–360s`). Only weapon/combat SFX and ambient Mars wind are audible. Package controllers `seq_d_o1_s04` (`3d68033c:5:7`) and `seq_d_o1_s05` (`3d68033c:5:8`) are unvoiced `0.25s` developer stubs (`audio_resource: ffffffff`).

### `part-02` (`360.0s – 540.0s`)
6. **`00:25 – 00:30` (`385s – 390s`) — Rubicon Wastes Entry / Observation Tower Spotted VO (Dialogue)**
   - **Modality**: Audible Ghost speech + visible subtitle + top-right HUD Ghost icon immediately after exiting the circular tunnel into `RUBICON WASTES` (`382s–384s`) as the objective updates to `ASSAULT THE TOWER` (`385s`).
   - **Paraphrase**: Ghost points out the observation tower ahead and says there must be a way to locate the Spire from there.
   - **Apparent Trigger & Match**: Crossing the `"mesa"` goto trigger (`33ccb0f0:29:45` `phase_3_mesa_goto.pf_objective_goto._player_trigger` in `map_bubble: 14`), which overlaps `tv_seq_d_o1_s06` (`3d68033c:58:46`). Matches `3d68033c:5:9` (`seq_d_o1_s06`, tag `80d00a6c`, dur `3.995s`, `mode: 2`).
7. **`01:23 – 01:24` (`443s – 444s`) — Observation Tower Terminal Proximity Prompt VO (Dialogue)**
   - **Modality**: Audible Ghost speech + visible subtitle + top-right HUD Ghost icon as the player walks up to the terminal on top of the observation tower (`Deploy Ghost` prompt appears at `443s–446s`, before interaction at `445s`).
   - **Paraphrase**: Ghost briefly suggests trying the terminal.
   - **Apparent Trigger & Match**: Matches `3d68033c:5:10` (`seq_d_o1_s07`, tag `80d00a6d`, dur `0.951s`, `mode: 2`), which references spatial volume `3d68033c:58:47` (`tv_seq_d_o1_s07`, a tight box `[404.69..414.41, -151.43..-138.62, 41.39..81.39]` around the tower console).
   - **Uncertainty**: `3d68033c:58:47` has no `family: 29` player trigger in `sensor-catalog.json`, and `77e0c26a`'s tower occupancy monitors are `family: 28` AI monitors with different bounds (`sp_simple_tower1` covers the entire `125m x 117m` tower area; `sp_simple_tower2` is at `z=71..73`).
8. **`01:32 – 01:44` (`452s – 464s`) — Tower Terminal Scan VO, Cabal Alarm, and Post-Alarm VO (Dialogue + Alarm)**
   - **Modality**: Player deploys Ghost at the tower terminal (`445s–447s`, `"tower"` interaction `77e0c26a:4:54`). Three back-to-back cues play before the objective updates to `CROSS THE FIELD` (`463s`):
     1. **`452s – 457s` (`01:32 – 01:37`)**: Ghost VO (audible speech + subtitle + HUD Ghost icon) searching the terminal, locating the Spire, and noting it lies behind another defense line. Matches `3d68033c:5:11` (`seq_d_o1_s08`, tag `80d00a6e`, dur `4.797s`, `mode: 1`, bound to `3d68033c:55:52` `mesa`).
     2. **`457s – 460s` (`01:37 – 01:40`)**: Loud Cabal alarm klaxon/horn echoing across the wastes. Matches `3d68033c:5:3` (`seq_alarm_mesa`, tag `80d00ad3`, dur `0.0s`, `mode: 1`, bound to `3d68033c:55:52` `mesa` and activity point `3d68033c:44:41` `ap_alarm_mesa`).
     3. **`460s – 464s` (`01:40 – 01:44`)**: Ghost VO (audible speech + subtitle + HUD Ghost icon) remarking that if the Cabal didn't already know they were here, they do now. Matches `3d68033c:5:12` (`seq_d_o1_s09`, tag `80d00a6f`, dur `3.307s`, `mode: 1`, bound to `3d68033c:55:52` `mesa`).
   - **Apparent Trigger & Match**: All three controllers are `mode: 1` sequences bound to `3d68033c:55:52` (`mesa`) and triggered by the `"tower"` interaction (`77e0c26a:4:54`), using their authored internal sequence delays.
9. **`02:24 – 02:28` (`504s – 508s`) — Iron Line Entry VO (Dialogue)**
   - **Modality**: Audible Ghost speech + visible subtitle + top-right HUD Ghost icon as the player enters `IRON LINE` (`501s`), `Respawning Restricted` appears (`502s`), the circular entry door opens (`502s–507s`), and the objective updates to `OPEN THE GATE` (`505s`).
   - **Paraphrase**: Ghost remarks hesitantly that the Cabal seem to have invited them in.
   - **Apparent Trigger & Match**: Crossing the `"gatehouse"` goto trigger (`33ccb0f0:29:46` `phase_5_gatehouse_goto.pf_objective_goto._player_trigger` in `map_bubble: 9`), which overlaps `tv_seq_d_o2_s01` (`3d68033c:58:48`). Matches `3d68033c:5:13` (`seq_d_o2_s01`, tag `80d00a70`, dur `3.388s`, `mode: 2`).
10. **`02:34 – 02:36` (`514s – 516s`) — Iron Line Cavern Approach ("It's a trap") VO (Dialogue)**
    - **Modality**: Audible Ghost speech + visible subtitle + top-right HUD Ghost icon as the player walks deeper into the empty Iron Line cavern (`10s` after `"gatehouse"` entry, `13s` before `"wall"`).
    - **Paraphrase**: Ghost warns that it feels like a trap.
    - **Apparent Trigger & Match**: Matches `3d68033c:5:14` (`seq_d_o2_s02`, tag `80d00a71`, dur `1.298s`, `mode: 2`), which references spatial volume `3d68033c:58:49` (`tv_seq_d_o2_s02`, `x: 26.3..101.6, y: -184.0..-127.0, z: 46.7..86.7`).
    - **Uncertainty**: `3d68033c:58:49` has no dedicated `family: 29` trigger in `3d68033c`; `map_bubble: 9` only has `db9e22b4:29:46` (`pt_bubble`, volume `tv_bubble` `x: -24.7..92.8, y: -178.4..-25.8`) between `"gatehouse"` and `"wall"`.
11. **`02:49 – 02:59` (`529s – 539s`, continuing into `part-03`) — Iron Line Ambush Wave 1 Alarm & Combat Music (Alarm + Music)**
    - **Modality**: As the player climbs the left ledge and crosses `"wall"` (`529s`), the objective changes to `SURVIVE THE AMBUSH` (`530s`), a Cabal alarm horn sounds (`529s–531s`), and Cabal ambush combat music starts (`530s–539s`).
    - **Apparent Trigger & Match**: Crossing `"wall"` (`33ccb0f0:29:47` `phase_6_gatehouse.pf_trigger_wall._player_trigger` in `map_bubble: 9`) and activating `"ambush-1"`. Matches `db9e22b4:5:42` (`seq_alarm`, tag `80d00ac9`) and `db9e22b4:5:43` (`seq_wave_announce1`, tag `80d00aca`). (Note: `3d68033c:5:16` `seq_d_o2_s03` did not play).

### `part-03` (`540.0s – 720.0s`)
12. **`00:43 – 00:48` (`583s – 588s`) — Iron Line Ambush Wave 2 Horn (Alarm + Music)**
    - **Modality**: Cabal horn/siren sounds and combat music intensifies as Wave 2 spawns from the side doors.
    - **Apparent Trigger & Match**: Clearing `"ambush-1"` and activating `"ambush-2"`. Matches `db9e22b4:5:44` (`seq_wave_announce2`, tag `80d00aca`).
13. **`01:22 – 01:28` (`622s – 628s`) — Iron Line Ambush Wave 3 Horn (Alarm + Music)**
    - **Modality**: Cabal horn/siren sounds and brass/percussion combat music peaks as Wave 3 (Colossus miniboss + reinforcements) spawns.
    - **Apparent Trigger & Match**: Clearing `"ambush-2"` and activating `"ambush-3"`. Matches `db9e22b4:5:45` (`seq_wave_announce3`, tag `80d00aca`).
14. **`02:14 – 02:18` (`674s – 678s`) — Post-Ambush Gate Prompt VO (Dialogue)**
    - **Modality**: Final Wave 3 enemy dies at `670s`, combat music plays a resolution stinger at `671s–672s`, Ghost speaks at `674s–678s` (audible speech + subtitle + HUD Ghost icon) as the objective updates to `OPEN THE GATE` (`676s`), prior to the player scanning the gate lock at `684s`.
    - **Paraphrase**: Ghost tells the Guardian to get ready, joking about what usually happens when he opens doors.
    - **Apparent Trigger & Match**: Clearing `"ambush-3"` (transition to `"gate"` stage). Matches `3d68033c:5:20` (`seq_d_o2_s065`, tag `80d00a77`, dur `1.551s`, `mode: 1`, bound to `3d68033c:55:53` `gatehouse`). (Note: `3d68033c:5:19` `seq_d_o2_s06` did not play).
15. **`02:37 – 02:59` (`697s – 719s`, fading out in `part-04` at `737s`) — Gate Opening & Exit Guard Underscore (Music)**
    - **Modality**: After Ghost scans the gate lock (`684s–696s`), the Darkness Zone lifts (`697s`), the objective updates to `STORM THE KEEP` (`698s`), and the large red gate opens (`702s–707s`) with low rhythmic Cabal percussion while the `"exit"` Phalanx cohort engages.
    - **Apparent Trigger & Match**: Native combat/encounter underscore accompanying the `"gate"` interaction (`33ccb0f0:4:45`) and `"exit"` cohort spawn.

### `part-04` (`720.0s – 900.0s`)
16. **`00:40 – 00:41` (`760s – 761s`) — Tunnel Approach to The Legion's Keep VO (Dialogue)**
    - **Modality**: Audible Ghost speech + visible subtitle + top-right HUD Ghost icon while walking through the tunnel after opening the inner circular door (`754s–757s`) and before `THE LEGION'S KEEP` banner (`775s`).
    - **Paraphrase**: Ghost notes that they are getting close.
    - **Apparent Trigger & Match**: Matches `3d68033c:5:23` (`seq_d_o3_s01`, tag `80d00a7a`, dur `1.031s`, `mode: 2`), which references spatial volume `3d68033c:58:50` (`tv_seq_d_o3_s01`, `x: -35.5..-1.8, y: -65.5..-31.6, z: 65.8..95.8`).
    - **Uncertainty**: `3d68033c:58:50` has no `family: 29` trigger sensor in `sensor-catalog.json`; the tunnel lies along the scene transition between `gatehouse` (`map_bubble: 9`), `route-26` (`map_bubble: 26`), and `warbase` (`map_bubble: 28`).
17. **`01:12 – 01:13` (`792s – 793s`) — Legion's Keep Bridge Overlook VO (Dialogue)**
    - **Modality**: Audible Ghost speech + visible subtitle + top-right HUD Ghost icon as the player steps onto the canyon overlook in The Legion's Keep.
    - **Paraphrase**: Ghost says they need to cross that bridge.
    - **Apparent Trigger & Match**: Crossing the `"warbase"` goto trigger (`33ccb0f0:29:50` `phase_7_warbase_goto.pf_objective_goto._player_trigger` in `map_bubble: 28`), which overlaps `tv_seq_d_o3_s03` (`3d68033c:58:38`). Matches `3d68033c:5:25` (`seq_d_o3_s03`, tag `80d00a7c`, dur `1.495s`, `mode: 2`).
18. **`01:27 – 01:29` (`807s – 809s`) — Bridge Ramp / Spire Straight Ahead VO (Dialogue)**
    - **Modality**: Audible Ghost speech + visible subtitle + top-right HUD Ghost icon as the player reaches the top of the ramp at the bridge entrance where the Vex Spire is visible and Cabal jump down onto the bridge.
    - **Paraphrase**: Ghost points out the Spire straight ahead.
    - **Apparent Trigger & Match**: Matches `3d68033c:5:26` (`seq_d_o3_s04`, tag `80d00a7d`, dur `1.493s`, `mode: 2`), bound to `3d68033c:58:40` (`tv_seq_d_o3_s04`, `x: 43.3..80.8, y: -9.8..32.3, z: 97.6..122.6`), which closely matches the authored `family: 29` trigger `f305afe6:29:48` (`pt_bridge_spawn`, `tv_bridge_spawn` `x: 43.3..72.3, y: -8.3..25.6, z: 100.3..115.3`).

### `part-05` (`900.0s – 1080.0s`)
19. **`00:30 – 00:33` (`930s – 933s`) — Upper Spire Platform Ascend VO (Dialogue)**
    - **Modality**: Audible Ghost speech + visible subtitle + top-right HUD Ghost icon as the player walks up onto the upper Spire platform while `preboss` Cabal are still alive and the objective banner displays `HOLD OFF THE CABAL` (`931s`).
    - **Paraphrase**: Ghost tells the Guardian to handle the Cabal while he wakes the Eye.
    - **Apparent Trigger & Match**: Crossing the `"ascend"` trigger (`33ccb0f0:29:51` `phase_7_5_warbase.pf_trigger_ascend._player_trigger` in `map_bubble: 28`) while `!prebossCleared`. Matches `3d68033c:5:28` (`seq_d_o3_s06`, tag `80d00a7f`, dur `2.586s`, `mode: 1`, bound to `3d68033c:55:54` `warbase`).
20. **`00:59 – 01:03` (`959s – 963s`) — Preboss Cleared / Conduit Spotted VO (Dialogue)**
    - **Modality**: Audible Ghost speech + visible subtitle + top-right HUD Ghost icon immediately after the last `preboss` Psion is killed (`956s`) and the objective updates to `WAKE THE EYE` (`966s`).
    - **Paraphrase**: Ghost spots a conduit connected to the Spire and asks the Guardian to get him close.
    - **Apparent Trigger & Match**: Transition to the `"wake"` phase (`prebossCleared && ascended`). Matches `3d68033c:5:29` (`seq_d_o3_s07`, tag `80d00a80`, dur `3.356s`, `mode: 1`, bound to `3d68033c:55:54` `warbase`).
21. **`01:17 – 01:21` (`977s – 981s`) — Wake Conduit Scan VO (Dialogue)**
    - **Modality**: Player deploys Ghost at the Vex conduit (`969s–970s`, `"wake"` interaction `33ccb0f0:4:36`); as the scan finishes (`977s–981s`), Ghost speaks (audible speech + subtitle + HUD Ghost icon).
    - **Paraphrase**: Ghost admits he has no idea what is about to happen.
    - **Apparent Trigger & Match**: Interacting with `"wake"` (`33ccb0f0:4:36`). Matches `3d68033c:5:30` (`seq_d_o3_s08`, tag `80d00a81`, dur `2.941s`, `mode: 1`, bound to `3d68033c:55:54` `warbase`).
22. **`01:21 – 01:56` (`981s – 1016s`) — Vex Spire Awakening Score (Music)**
    - **Modality**: Dramatic 30–35s brass and choral awakening music swells as the Vex conduit beams into the Spire, Cabal cables detach, and the Vex Spire reassembles (`981s–1020s`).
    - **Apparent Trigger & Match**: Triggered by the `"wake"` interaction (`33ccb0f0:4:36`). Matches `3d68033c:5:2` (`seq_music_ascent`, tag `80d08bfc`, one-shot `duration: 30.0s`, `mode: 1`, `choice_count: 0`, bound to `3d68033c:55:54` `warbase`).
23. **`01:57 – 02:59` (`1017s – 1079s`, continuing in `part-06` `1080s – 1099s`) — Primus Sha'aull Boss Combat Music (Music)**
    - **Modality**: Driving Cabal brass/percussion boss score plays as Primus Sha'aull spawns (`1022s`, `FACE PRIMUS SHA'AULL` at `1023s`) and continues throughout the boss fight.
    - **Apparent Trigger & Match**: Matches `3d68033c:5:1` (`seq_music_warbase`, tag `80d00a66`, `mode: 2`, `choice_count: 4`, bound to `3d68033c:55:54` `warbase`), started during the `"primus"` encounter and stopped/resolved when Primus Sha'aull dies (`1089s–1099s`).

### `part-06` (`1080.0s – 1157.4s`)
24. **`00:09 – 00:19` (`1089s – 1099s`) — Primus Sha'aull Defeat & Boss Music Resolution (Music)**
    - **Modality**: Primus Sha'aull is killed at `1089s–1092s`, the Darkness Zone lifts (`1092s`), the objective updates to `CLAIM THE EYE` (`1095s`), and the boss combat score plays a brass resolution outro (`1091s–1099s`) before fading to ambient hum.
    - **Apparent Trigger & Match**: Defeating `"primus"` (`primusDefeated = true`, transition to `"claim"`).
25. **`00:45 – 00:52` (`1125s – 1132s`) — Claim the Eye / Mission Complete Outro VO (Dialogue)**
    - **Modality**: Player deploys Ghost at the Vex conduit (`1108s–1110s`, `"claim"` interaction `33ccb0f0:4:43`), Ghost scans/charges the Eye with Vex SFX (`1111s–1123s`; note `seq_d_o3_s10` did not play), `MISSION COMPLETE: THE GARDEN'S SPIRE` and `MISSION END: Seconds remaining: 29` appear (`1124s–1125s`), and Ghost speaks (`1125s–1132s`, audible speech + subtitle + HUD Ghost icon).
    - **Paraphrase**: Ghost confirms the Eye is charged and declares that it is time to enter the Black Garden and finish this.
    - **Apparent Trigger & Match**: Interacting with `"claim"` (`33ccb0f0:4:43`). Matches `3d68033c:5:34` (`seq_d_o3_s12`, tag `80d00a85`, dur `6.727s`, `mode: 1`, bound to `3d68033c:55:54` `warbase`; note `3d68033c:5:37` `seq_d_o3_s15` is the shorter `2.987s` conditional variant).
