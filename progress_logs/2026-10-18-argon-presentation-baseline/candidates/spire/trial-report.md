# Trial Report: The Garden's Spire (`gardens-spire`) Dialogue & Music Reconstruction

## 1. Executive Summary
This trial reconstructed and implemented the server-driven dialogue, alarm, and music presentation for **The Garden's Spire** (`gardens-spire`, `act_mars_m05_warbase`, activity index `197`, scenario `80d00058`) using only:
- Full multi-modal inspection (100% coverage) of the 7 supplied video segments (`media/video/part-00.mp4`..`part-06.mp4`) and 7 audio tracks (`media/audio/part-00.m4a`..`part-06.m4a`, `1157.42s` total).
- Static package exports (`data/export/sensor-catalog.json`, `data/export/encounter-graphs.json`, `data/export/world-Map.json`) and unpacked `mars_act_m05_warbase_0399` (`0x3d68033c`, `0x33ccb0f0`, `0x77e0c26a`, `0xdb9e22b4`, `0xf305afe6`) descriptors.
- The gameplay-only mission baseline (`v2/internal/bap/gardens_spire.go`, `v2/internal/bap/gardens_spire_population.go`, `v2/internal/bap/venus_mars_presentation.go`, and `v2/internal/game/scripts/gardens_spire.js`).

No runtime capture, emulator, or oracle feedback was used, and no gameplay progression predicates were gated on presentation state.

---

## 2. What Was Observed in Video & Audio (`media-observations.md` / `cue-ledger.json`)
All 7 video and 7 audio parts were inspected in full (`0.0s–1157.42s`):
- **`part-00` (`0s–180s`)**:
  - `12s–29s`: Orbit-to-surface fly-in narration (Ghost briefing on charging the Gate Lord's Eye at the Spire inside the Cabal Warbase) + `30s–38s` atmospheric descent music stinger.
  - `40s–44s`: Playable landing VO in **The Barrens** (`seq_d_o1_s01`, `3d68033c:5:4`).
  - `174s–179s`: **Firebase Rubicon** canyon arrival VO (`seq_d_o1_s03`, `3d68033c:5:6`) as the objective updates from `ENTER THE BASE` to `LOCATE THE SPIRE`.
- **`part-01` (`180s–360s`)**:
  - Exterior combat across Firebase Rubicon up to the circular tunnel door (`180s–360s`). Zero Ghost dialogue lines or scripted music transitions occur in this segment.
- **`part-02` (`360s–540s`)**:
  - `385s–390s`: **Rubicon Wastes** entry VO (`seq_d_o1_s06`, `3d68033c:5:9`) as the objective updates to `ASSAULT THE TOWER`.
  - `443s–444s`: Proximity prompt VO (`seq_d_o1_s07`, `3d68033c:5:10`) as the player steps into the `10m × 13m` volume around the observation tower terminal (`tv_seq_d_o1_s07`).
  - `452s–457s`, `457s–460s`, `460s–464s`: Tower terminal scan VO 1 (`seq_d_o1_s08`, `3d68033c:5:11`), Cabal klaxon alarm (`seq_alarm_mesa`, `3d68033c:5:3`), and post-alarm VO 2 (`seq_d_o1_s09`, `3d68033c:5:12`) after interacting with the tower console (`77e0c26a:4:54`).
  - `504s–508s`: **Iron Line** entry VO (`seq_d_o2_s01`, `3d68033c:5:13`) on crossing the `"gatehouse"` entry trigger (`OPEN THE GATE`).
  - `514s–516s`: Iron Line cavern approach VO (`seq_d_o2_s02`, `3d68033c:5:14`, `"It's a trap."`) while walking across the quiet cavern floor before the upper ledge.
  - `529s–539s`: Cabal ambush alarm and Wave 1 horn (`seq_alarm` `db9e22b4:5:42`, `seq_wave_announce1` `db9e22b4:5:43`) and combat music onset when crossing the `"wall"` trigger (`SURVIVE THE AMBUSH`).
- **`part-03` (`540s–720s`)**:
  - `583s–588s`: Wave 2 Cabal horn (`seq_wave_announce2`, `db9e22b4:5:44`) on `ambush-2` cohort spawn.
  - `622s–628s`: Wave 3 Cabal horn (`seq_wave_announce3`, `db9e22b4:5:45`) on `ambush-3` miniboss wave spawn.
  - `674s–678s`: Post-ambush VO (`seq_d_o2_s065`, `3d68033c:5:20`) right after the final Wave 3 enemy dies (`670s`) and the objective updates to `OPEN THE GATE`, 10 seconds before the player scans the gate lock (`684s`).
  - `697s–719s`: Gate opening motion and `exit` Phalanx cohort spawn (`STORM THE KEEP`).
- **`part-04` (`720s–900s`)**:
  - `760s–761s`: Interior tunnel proximity VO (`seq_d_o3_s01`, `3d68033c:5:23`, `"Getting close."`) while walking through the tunnel between Iron Line and The Legion's Keep (`tv_seq_d_o3_s01`).
  - `792s–793s`: **The Legion's Keep** canyon overlook VO (`seq_d_o3_s03`, `3d68033c:5:25`) on crossing the `"warbase"` trigger.
  - `807s–809s`: Bridge ramp VO (`seq_d_o3_s04`, `3d68033c:5:26`, `"There's the Spire! Straight ahead."`) upon entering the bridge ramp volume (`tv_seq_d_o3_s04` / `pt_bridge_spawn`).
- **`part-05` (`900s–1080s`)**:
  - `930s–933s`: Upper Spire platform VO (`seq_d_o3_s06`, `3d68033c:5:28`) upon crossing `"ascend"` while preboss Cabal defenders are still alive.
  - `959s–963s`: Spire conduit ready VO (`seq_d_o3_s07`, `3d68033c:5:29`) right after the last preboss Cabal defender dies and the `WAKE THE EYE` interaction arms.
  - `977s–981s`: Conduit scan VO (`seq_d_o3_s08`, `3d68033c:5:30`) after interacting with the `"wake"` conduit (`969s`), followed immediately by:
  - `981s–1016s`: 30-second Spire awakening brass/choral music cue (`seq_music_ascent`, `3d68033c:5:2`, `duration=30.0s`) during the Vex Spire transformation.
  - `1017s–1079s`: Primus Sha'aull boss spawn (`FACE PRIMUS SHA'AULL`) and Cabal boss score (`seq_music_warbase`, `3d68033c:5:1`).
- **`part-06` (`1080s–1157.42s`)**:
  - `1089s–1099s`: Primus Sha'aull defeat, `CLAIM THE EYE` transition, and boss music resolution stinger (`seq_music_warbase` stopped).
  - `1125s–1132s`: Mission Complete outro VO (`seq_d_o3_s12`, `3d68033c:5:34`, `duration=6.727s`) upon completing the `"claim"` conduit interaction (`MISSION COMPLETE: THE GARDEN'S SPIRE`).

---

## 3. Evidence vs. Inference & Static Package Joins

### Direct Static Evidence
1. **Narrative Registry `0x3d68033c` (`mars_act_m05_warbase_0399`)**:
   - Contains 37 family-5 (`F5`) sequence controllers (`3d68033c:5:1`..`37`), 3 family-55 encounter bindings (`3d68033c:55:52` `mesa`, `3d68033c:55:53` `gatehouse`, `3d68033c:55:54` `warbase`), 1 activity point (`3d68033c:44:41` `ap_alarm_mesa`), and 13 family-58 trigger volumes (`3d68033c:58:38`..`50`).
   - Binary inspection of the `8080081c` sequence descriptors in `mars_act_m05_warbase_0399` established the exact audio bank (`80d00a98`, `80d00ab6`, `80d00a9b`, `80d08bfe`), playback duration, playback mode (`0`, `1`, `2`), encounter binding (`offset 496`), and spatial trigger volume reference (`offset 528`) for all 37 sequences.
   - Eleven sequences in `0x3d68033c` (`seq_d_o1_s04`, `seq_d_o1_s05`, `seq_d_o2_s025`, `seq_d_o2_s04`, `seq_d_o2_s05`, `seq_d_o2_s07`, `seq_d_o2_s08`, `seq_d_o3_s02`, `seq_d_o3_s05`, `seq_d_o3_s09`, `seq_d_o3_s11`, `seq_d_o3_s13`, `seq_d_o3_s14`) have `audio_resource = 0xffffffff` and `duration = 0.25s` (unvoiced developer placeholder stubs).
2. **Gatehouse Registry `0xdb9e22b4`**:
   - Contains 4 family-5 alarm/horn controllers (`db9e22b4:5:42` `seq_alarm`, `db9e22b4:5:43` `seq_wave_announce1`, `db9e22b4:5:44` `seq_wave_announce2`, `db9e22b4:5:45` `seq_wave_announce3`) bound to `db9e22b4:55:47` (`gatehouse_m05`), plus `db9e22b4:29:46` (`pt_bubble`, volume `tv_bubble` spanning the Iron Line cavern).
3. **Warbase Registry `0xf305afe6`**:
   - Contains authored family-29 player triggers `f305afe6:29:48` (`pt_bridge_spawn`, volume `tv_bridge_spawn` `x: 43.3..72.3, y: -8.3..25.6, z: 100.3..115.3`) and `f305afe6:29:49` (`pt_bridge_spawn_close`). The volume `tv_bridge_spawn` coincides with `tv_seq_d_o3_s04` (`3d68033c:58:40`, `x: 43.3..80.8, y: -9.8..32.3, z: 97.6..122.6`).

### Inference & Approximations
- **Non-Gating Spatial Presentation Triggers**:
  - `seq_d_o3_s04` (`807s–809s`): Bound `f305afe6:29:48` (`pt_bridge_spawn`) as `"bridge-spire"` in `map_bubble: 28` because its bounding box matches `tv_seq_d_o3_s04`.
  - `seq_d_o2_s02` (`514s–516s`): Bound `db9e22b4:29:46` (`pt_bubble`) as `"gatehouse-trap"` in `map_bubble: 9` after `gatehouseReached && !wallReached`, as `tv_seq_d_o2_s02` (`3d68033c:58:49`) has no separate `family: 29` sensor in `0x3d68033c`.
  - `seq_d_o3_s01` (`760s–761s`): Fired on `strike.scene.ready` when entering intermediate tunnel scene `"route-26"` after `gateScanned && !warbaseReached`, approximating `tv_seq_d_o3_s01` (`3d68033c:58:50`).
- **Parameterized Boss Music (`seq_music_warbase`, `3d68033c:5:1`)**:
  - `3d68033c:5:1` references `80d00a9b` with `choice_count = 4`. Because static package exports do not label the 4 choice indices and `TASK.md` forbids enabling all bitmask bits on a parameterized F5 controller, we issue conservative unparameterized start (`marker = 0`) on `"primus"` cohort activation and stop (`SequenceStoppedMarker = 0xff`) on `"claim"` activation after `primusDefeated`.

---

## 4. Implemented Cues vs. Intentionally Omitted / Unresolved Cues

### Implemented Cues
| Cue ID | Sequence / Controller | Trigger in Code | Location |
|---|---|---|---|
| `obs-03` | `3d68033c:5:4` (`seq_d_o1_s01`) | Initial `activity.ready` in The Barrens | `gardens_spire.js:81-86`, `venus_mars_presentation.go:98` |
| `obs-05` | `3d68033c:5:6` (`seq_d_o1_s03`) | `strike.trigger` `"rubicon"` (`map_bubble 20`) | `gardens_spire.js:101-105`, `venus_mars_presentation.go:99` |
| `obs-07` | `3d68033c:5:9` (`seq_d_o1_s06`) | `strike.trigger` `"mesa"` (`map_bubble 14`) | `gardens_spire.js:105-109`, `venus_mars_presentation.go:100` |
| `obs-09` | `3d68033c:5:11` (`seq_d_o1_s08`) | `strike.interaction` `"tower"` (`map_bubble 14`) | `gardens_spire.js:145-152`, `venus_mars_presentation.go:101` |
| `obs-10` | `3d68033c:5:3` (`seq_alarm_mesa`) | `strike.interaction` `"tower"` (`map_bubble 14`) | `gardens_spire.js:145-152`, `venus_mars_presentation.go:97` |
| `obs-11` | `3d68033c:5:12` (`seq_d_o1_s09`) | `strike.interaction` `"tower"` (`map_bubble 14`) | `gardens_spire.js:145-152`, `venus_mars_presentation.go:102` |
| `obs-12` | `3d68033c:5:13` (`seq_d_o2_s01`) | `strike.trigger` `"gatehouse"` (`map_bubble 9`) | `gardens_spire.js:110-114`, `venus_mars_presentation.go:103` |
| `obs-13` | `3d68033c:5:14` (`seq_d_o2_s02`) | `strike.trigger` `"gatehouse-trap"` (`db9e22b4:29:46` `pt_bubble`) | `gardens_spire.go:86`, `gardens_spire_population.go:151-152`, `gardens_spire.js:114-117` |
| `obs-14` | `db9e22b4:5:42` (`seq_alarm`), `db9e22b4:5:43` (`seq_wave_announce1`) | `encounter.activate` `"ambush-1"` (`map_bubble 9`) | `gardens_spire_population.go:260-263` |
| `obs-16` | `db9e22b4:5:44` (`seq_wave_announce2`) | `encounter.activate` `"ambush-2"` (`map_bubble 9`) | `gardens_spire_population.go:264-265` |
| `obs-17` | `db9e22b4:5:45` (`seq_wave_announce3`) | `encounter.activate` `"ambush-3"` (`map_bubble 9`) | `gardens_spire_population.go:266-267` |
| `obs-18` | `3d68033c:5:20` (`seq_d_o2_s065`) | `finishAmbush("ambush-3")` completion | `gardens_spire.js:56-61`, `venus_mars_presentation.go:105` |
| `obs-20` | `3d68033c:5:23` (`seq_d_o3_s01`) | `strike.scene.ready` entering `"route-26"` after `gateScanned` | `gardens_spire.js:93-95`, `venus_mars_presentation.go:106` |
| `obs-21` | `3d68033c:5:25` (`seq_d_o3_s03`) | `strike.trigger` `"warbase"` (`map_bubble 28`) | `gardens_spire.js:122-127`, `venus_mars_presentation.go:107` |
| `obs-22` | `3d68033c:5:26` (`seq_d_o3_s04`) | `strike.trigger` `"bridge-spire"` (`f305afe6:29:48` `pt_bridge_spawn`) | `gardens_spire.go:89`, `gardens_spire_population.go:157-158`, `gardens_spire.js:127-130` |
| `obs-23` | `3d68033c:5:28` (`seq_d_o3_s06`) | `strike.trigger` `"ascend"` when `!prebossCleared` | `gardens_spire.js:131-138`, `venus_mars_presentation.go:109` |
| `obs-24` | `3d68033c:5:29` (`seq_d_o3_s07`) | Entering `"wake"` phase (`prebossCleared && ascended && !wakeScanned`) | `gardens_spire.js:43-46`, `venus_mars_presentation.go:110` |
| `obs-25` | `3d68033c:5:30` (`seq_d_o3_s08`) | `strike.interaction` `"wake"` (`map_bubble 28`) | `gardens_spire.js:158-164`, `venus_mars_presentation.go:111` |
| `obs-26` | `3d68033c:5:2` (`seq_music_ascent`) | `strike.interaction` `"wake"` (`map_bubble 28`, 30s Spire awakening) | `gardens_spire.js:158-164`, `venus_mars_presentation.go:113` |
| `obs-27` | `3d68033c:5:1` (`seq_music_warbase`) | Start on `"primus"` cohort; stop (`0xff`) on `"claim"` after `primusDefeated` | `gardens_spire_population.go:268-269, 279-281` |
| `obs-29` | `3d68033c:5:34` (`seq_d_o3_s12`) | `strike.interaction` `"claim"` (`map_bubble 28`) | `gardens_spire.js:165-173`, `venus_mars_presentation.go:112` |

### Intentionally Omitted / Unresolved Cues
- **Client-Owned Loading Presentation (`obs-01`, `obs-02`, `12s–38s`)**: The orbital briefing and descent music swell are owned natively by the client loading transition before playable admission and have no server F5 sequence in `0x3d68033c`.
- **Tower Terminal Proximity Prompt (`obs-08`, `seq_d_o1_s07`, `3d68033c:5:10`, `443s–444s`)**: Directly references `family: 58` trigger volume `tv_seq_d_o1_s07` (`3d68033c:58:47`, `10m × 13m` around the terminal) with no `family: 29` `player_trigger` sensor in `sensor-catalog.json`. The `77e0c26a` tower monitors (`sp_simple_tower1._player_monitor`, `sp_simple_tower2._player_monitor`) are `family: 28` AI firing-area monitors with incompatible bounds (`125m × 117m` and `z: 71..73`). Per `TASK.md`, we did not invent a timer from the single walkthrough's 58-second combat interval or fire the prompt at the wrong moment.
- **Voiced Sequences Absent From Media (`obs-04` `seq_d_o1_s02`, `obs-15` `seq_d_o2_s03` & `seq_d_o2_s06`, `obs-28` `seq_d_o3_s10`, and conditional variant `seq_d_o3_s15`)**: Confirmed absent in the reference video/audio and omitted.
- **Unvoiced 0.25s Placeholder Stubs (`seq_d_o1_s04`, `seq_d_o1_s05`, `seq_d_o2_s025`, `seq_d_o2_s04`, `seq_d_o2_s05`, `seq_d_o2_s07`, `seq_d_o2_s08`, `seq_d_o3_s02`, `seq_d_o3_s05`, `seq_d_o3_s09`, `seq_d_o3_s11`, `seq_d_o3_s13`, `seq_d_o3_s14`)**: Have `audio_resource = 0xffffffff` and `duration = 0.25s`; omitted.

---

## 5. Changed Files & Verification
### Changed & Created Files
1. `v2/internal/bap/venus_mars_presentation.go` — Registered the 17 supported `0x3d68033c` narrative sequences in `venusMarsPresentationSources`.
2. `v2/internal/bap/gardens_spire.go` — Added non-gating presentation triggers `"gatehouse-trap"` (`db9e22b4:29:46` `pt_bubble`) and `"bridge-spire"` (`f305afe6:29:48` `pt_bridge_spawn`).
3. `v2/internal/bap/gardens_spire_population.go` — Enabled `"gatehouse-trap"` and `"bridge-spire"` triggers in `gardensSpireTriggerEnabled`; added Iron Line ambush alarm/wave horns (`seq_alarm`, `seq_wave_announce1..3`) and Primus Sha'aull boss music start/stop (`seq_music_warbase`) in `gardensSpirePopulation`.
4. `v2/internal/game/scripts/gardens_spire.js` — Wired once-only `common.presentation(ctx, ...)` calls and non-gating presentation trigger handlers while keeping all gameplay progression predicates unchanged.
5. `cue-ledger.json` — Structured ledger of all 29 observed/static cues, 7-part media coverage, controller/resource joins, implementation locations, and uncertainties.
6. `media-observations.md` — Concise chronological media observation notes across all 7 video/audio parts.
7. `trial-report.md` — This engineering report.

### Static Verification Performed
- `gofmt -w v2/internal/bap/venus_mars_presentation.go v2/internal/bap/gardens_spire.go v2/internal/bap/gardens_spire_population.go`
- `node --check v2/internal/game/scripts/gardens_spire.js`
- `python3 -m json.tool cue-ledger.json > /dev/null`
