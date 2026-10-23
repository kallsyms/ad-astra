# Guardian Rising (`story_cosmo_m0`) Presentation Reconstruction Trial Report

## 1. Media Coverage Audited

All 8 segments of the supplied reference playthrough (`media/manifest.json`, total duration `1414.027392s` / `23:34`) were directly inspected across both video (`mp4`) and audio (`wav`):

| Segment | Video File | Audio File | Time Range (s) | Time Range (MM:SS) | Coverage Status |
| --- | --- | --- | --- | --- | --- |
| Part 00 | `media/part-00.mp4` | `media/part-00.wav` | `0.0 - 180.0` | `00:00 - 03:00` | Complete (`100%`) |
| Part 01 | `media/part-01.mp4` | `media/part-01.wav` | `180.0 - 360.0` | `03:00 - 06:00` | Complete (`100%`) |
| Part 02 | `media/part-02.mp4` | `media/part-02.wav` | `360.0 - 540.0` | `06:00 - 09:00` | Complete (`100%`) |
| Part 03 | `media/part-03.mp4` | `media/part-03.wav` | `540.0 - 720.0` | `09:00 - 12:00` | Complete (`100%`) |
| Part 04 | `media/part-04.mp4` | `media/part-04.wav` | `720.0 - 900.0` | `12:00 - 15:00` | Complete (`100%`) |
| Part 05 | `media/part-05.mp4` | `media/part-05.wav` | `900.0 - 1080.0` | `15:00 - 18:00` | Complete (`100%`) |
| Part 06 | `media/part-06.mp4` | `media/part-06.wav` | `1080.0 - 1260.0` | `18:00 - 21:00` | Complete (`100%`) |
| Part 07 | `media/part-07.mp4` | `media/part-07.wav` | `1260.0 - 1414.027392` | `21:00 - 23:34` | Complete (`100%`) |

Detailed timestamped observations from the media pass are recorded in [media-observations.md](file:///private/tmp/d1-argon-baseline-20261018/guardian/media-observations.md) and linked to static assets and code hooks in [cue-ledger.json](file:///private/tmp/d1-argon-baseline-20261018/guardian/cue-ledger.json).

---

## 2. Static Evidence Gathered

From the supplied static exports (`static/packages/0409_story_cosmo_m0_*` and `static/tag-blobs/006a1980.bin`) and the mission registries in `v2/internal/bap/story_sensor_catalog.go`:

1. **Audio & Music Registry (`0x3c2f5ed5`)**:
   - Contains all mission-specific dialogue (`seq_d_*`), music (`seq_m_cue1`, `seq_m_cue2`, `seq_m_ascent`), and ambient drone (`seq_drone_1`, `seq_drone_2`, `seq_drone_3`) sequence controllers in sensor family `5`.
   - Binary inspection of `static/tag-blobs/006a1980.bin` mapped each `0x3c2f5ed5` family-`5` sequence controller (`offset 624` -> sound bank `1217` tag -> string table in each sound bank) to its exact internal cue name and duration:
     - `seq_d_o1_10` (`5:38`) -> `00621712.bin` (`o1_10_revival`, `24.42s`)
     - `seq_d_o2_10` (`5:24`) -> `00611712.bin` (`o2_10_going_in`, `2.75s`)
     - `seq_d_o2_20` (`5:25`) -> `00531712.bin` (`o2_20_better_find_something`, `2.24s`)
     - `seq_d_o2_30` (`5:26`) -> `00601712.bin` (`o2_30_the_dark`, `3.09s`, `mode: 2`, client volume `3c2f5ed5:58:76` `tv_flashlight`)
     - `seq_d_o2_40` (`5:27`) -> `005c1712.bin` (`o2_40_hold_on`, `2.13s`)
     - `seq_d_o2_50` (`5:28`) -> `005b1712.bin` (`o2_50_light_react`, `3.16s`)
     - `seq_d_o2_60` (`5:29`) -> `00521712.bin` (`o2_60_lights_on`, `1.45s`)
     - `seq_d_o2_70` (`5:30`) -> `00591712.bin` (`o2_70_not_good`, `2.86s`)
     - `seq_d_o2_80` (`5:31`) -> `00541712.bin` (`o2_80_take_this`, `2.82s`)
     - `seq_d_o2_90` (`5:32`) -> `005e1712.bin` (`o2_90_found_rifle`, `4.94s`)
     - `seq_d_o2_95` (`5:37`) -> `00671712.bin` (`o2_95_fallen_attack`, `1.48s`)
     - `seq_d_o3_10` (`5:19`) -> `004e1712.bin` (`o3_10_fallen_chatter`, `4.91s`)
     - `seq_d_o3_20` (`5:20`) -> `00501712.bin` (`o3_20_exit_to_divide`, `6.25s`)
     - `seq_d_o3_30` (`5:21`) -> `004d1712.bin` (`o3_30_loot_room`, `2.75s`, `mode: 2`, client volume `3c2f5ed5:58:79` `tv_lootcache`)
     - `seq_d_o3_40` (`5:22`) -> `004b1712.bin` (`o3_40_trip_mine`, `1.38s`, `mode: 2`, client volume `3c2f5ed5:58:80` `tv_mine`)
     - `seq_d_o3_50` (`5:23`) -> `004a1712.bin` (`o3_50_keep_moving`, `6.22s`, `mode: 2`, client volume `3c2f5ed5:58:81` `tv_trans_graveyard`)
     - `seq_d_o3_60` (`5:39`) -> `00631712.bin` (`o3_60_reinforcements`, `2.38s`)
     - `seq_d_o4_10` (`5:40`) -> `00661712.bin` (`o4_10_get_you_back`, `7.72s`)
     - `seq_d_o4_20` (`5:41`) -> `00641712.bin` (`o4_20_bad_shape`, `3.43s`)
     - `seq_d_o4_30` (`5:16`) -> `00461712.bin` (`o4_30_long_time`, `11.49s`)
     - `seq_d_o4_40` (`5:17`) -> `00451712.bin` (`o4_40_ketch_react`, `10.67s`)
     - `seq_d_o4_45` (`5:18`) -> `00431712.bin` (`o4_45_dropship_react`, `2.74s`)
     - `seq_d_o5_10` (`5:14`) -> `003f1712.bin` (`o5_10_hangar`, `7.64s`)
     - `seq_d_o5_20` (`5:15`) -> `003d1712.bin` (`o5_20_trans_prep`, `7.36s`)
     - `seq_d_o5_30` (`5:34`) -> `00551712.bin` (`o5_30_all_dead`, `27.61s`)
2. **Music Multi-Choice Bitmasks (`seq_m_cue1`, `seq_m_cue2`, `seq_m_ascent`)**:
   - `seq_m_cue1` (`0x3c2f5ed5:5:36`, `mode: 0`) has 6 cumulative choice bits (`mask_bit: 1, 2, 4, 8, 16, 32` -> cumulative arguments `0x01`, `0x03`, `0x07`, `0x0f`, `0x1f`, `0x3f`) and stops with `SequenceStoppedMarker` (`0xff`) and `0x3f` at `breach-exit`.
   - `seq_m_cue2` (`0x3c2f5ed5:5:35`, `mode: 2`) has 3 choice entries (`mask_bit: 1, 2, 4` -> cumulative arguments `0x03` and `0x07`): choice 0 (`mask_bit: 1`) and the sequence's activation predicate (`offset 528`) reference `3c2f5ed5:58:94` (`tv_music_hangar_start`), choice 1 (`mask_bit: 2`) references `3c2f5ed5:58:86` (`tv_hangar1`), and choice 2 (`mask_bit: 4`) is unconditional (`0xff00ffff`) for the Dock 13 boss fight. It stops with `SequenceStoppedMarker` (`0xff`) and `0x07` at `ship-ready`, when `seq_m_ascent` (`0x3c2f5ed5:5:33`) starts with `Marker: 0`.
3. **Stripped Empty Effect Slices in Baseline**:
   - Two existing effect cases in [guardian_effect_commands.go](file:///private/tmp/d1-argon-baseline-20261018/guardian/v2/internal/bap/guardian_effect_commands.go) (`case "corridor-approach":` and `case "breach-exit":`) were left with empty command slices (`return []storySensorCommand{}, nil`) when presentation commands were stripped from the baseline, confirming that `corridor-approach` (`fc0e45a3:29:109`) and `breach-exit` (`fc0e45a3:29:119`) existed solely to publish presentation commands (`seq_d_o2_95` and `seq_d_o3_20` + `seq_m_cue1` stop).

---

## 3. Changes Made

### [guardian_combat.go](file:///private/tmp/d1-argon-baseline-20261018/guardian/v2/internal/bap/guardian_combat.go)
- Added two presentation-only player trigger sensors to [`guardianCombatEffects`](file:///private/tmp/d1-argon-baseline-20261018/guardian/v2/internal/bap/guardian_combat.go#L38-L61):
  - `{0xfc0e45a3, 29, 113}: "bridge-approach"` (`pt_bridge`, triggers `seq_d_o3_10`)
  - `{0x3c2f5ed5, 29, 55}: "drone-end"` (`pt_audio_drone_end`, stops `seq_drone_1`, `seq_drone_2`, `seq_drone_3`)

### [guardian_scene_commands.go](file:///private/tmp/d1-argon-baseline-20261018/guardian/v2/internal/bap/guardian_scene_commands.go)
- In [`guardianSceneEntryCommands`](file:///private/tmp/d1-argon-baseline-20261018/guardian/v2/internal/bap/guardian_scene_commands.go#L509-L529) (`case 112:`), initialized the `0x3c2f5ed5` music, dialogue, and ambient drone sequence controllers in the stopped state (`Marker: 255`) using `primarySequenceCommand(0x3c2f5ed5, "seq_m_cue1", SequenceStoppedMarker, 0)`, `primarySequenceCommand(0x3c2f5ed5, "seq_m_cue2", SequenceStoppedMarker, 0)`, and `stopSequenceCommand(0x3c2f5ed5, ...)`, matching the scene initialization pattern in `dark-within` and `warmind`.

### [guardian_effect_commands.go](file:///private/tmp/d1-argon-baseline-20261018/guardian/v2/internal/bap/guardian_effect_commands.go)
- Restored typed `primarySequenceCommand` and `stopSequenceCommand` calls across [`guardianEffectCommands`](file:///private/tmp/d1-argon-baseline-20261018/guardian/v2/internal/bap/guardian_effect_commands.go#L1-L2102):
  - `"outside"`: starts `seq_d_o1_10`, `seq_drone_1`, and `seq_m_cue1` (`0x00000001`).
  - `"inside"`: starts `seq_d_o2_10`, `seq_drone_2`, and advances `seq_m_cue1` (`0x00000003`).
  - `"encounter-entered"`: starts `seq_d_o2_20`, arms `seq_d_o2_30` (`mode: 2` volume-gated on `tv_flashlight`), and starts `seq_drone_3`.
  - `"weapon-objective"`: stops `seq_d_o2_30` and starts `seq_d_o2_40`.
  - `"ghost-activate"`: starts `seq_d_o2_50`.
  - `"ghost-release"`: advances `seq_m_cue1` (`0x00000007`).
  - `"lights-5"`: starts `seq_d_o2_70`.
  - `"pickup-armed"`: starts `seq_d_o2_80`.
  - `"weapon-acquired"`: starts `seq_d_o2_90` and advances `seq_m_cue1` (`0x0000000f`).
  - `"corridor-approach"`: starts `seq_d_o2_95`.
  - `"corridor-fourth-enemies"`: advances `seq_m_cue1` (`0x0000001f`) and arms the `mode: 2` volume-gated Breach cues (`seq_d_o3_30`, `seq_d_o3_40`, `seq_d_o3_50`).
  - `"bridge-approach"`: starts `seq_d_o3_10`.
  - `"drone-end"`: stops `seq_drone_1`, `seq_drone_2`, and `seq_drone_3`.
  - `"breach-exit-enemies"`: advances `seq_m_cue1` (`0x0000003f`).
  - `"breach-exit"`: starts `seq_d_o3_20`, stops `seq_d_o3_30`, `seq_d_o3_40`, `seq_d_o3_50`, and stops `seq_m_cue1` (`SequenceStoppedMarker`, `0x0000003f`).
  - `"divide-objective"`: starts `seq_d_o4_30`.
  - `"divide-introduction"`: starts `seq_d_o4_40`.
  - `"divide-enemies"`: starts `seq_d_o4_45` and arms `seq_m_cue2` (`0x00000003`).
  - `"dock-objective"`: starts `seq_d_o5_10` and ensures `seq_m_cue2` (`0x00000003`) is active.
  - `"dock-boss"`: starts `seq_d_o5_20` and advances `seq_m_cue2` (`0x00000007`).
  - `"ship-ready"`: starts `seq_d_o5_30`, stops `seq_m_cue2` (`SequenceStoppedMarker`, `0x00000007`), and starts `seq_m_ascent` (`0`).

No mission progression gates, encounter barriers, or guessed timers were introduced. Existing `effectsApplied` ownership guards in `story_mission_effects.go` preserve once-only delivery, and `publishSensorCommands` / `trackMusicControllerState` preserve music controller age across non-restart updates.

---

## 4. Remaining Uncertainties & Omitted Cues

1. **Unobserved Dialogue Controllers (`seq_d_o2_60`, `seq_d_o3_60`, `seq_d_o4_10`, `seq_d_o4_20`)**:
   - These four sequence controllers in `0x3c2f5ed5` are initialized in the stopped state (`Marker: 255`) in `guardianSceneEntryCommands` (`case 112:`), but are not started during gameplay because they were not observed in the reference media and would conflict with observed cues (`seq_d_o2_70` at `lights-5` and `seq_d_o4_30` at `divide-objective`).
2. **Lifecycle Window of `mode: 2` Volume-Gated Sequences (`seq_d_o3_30`, `seq_d_o3_40`, `seq_d_o3_50`, `seq_m_cue2`)**:
   - `seq_d_o3_30` (`tv_lootcache`), `seq_d_o3_40` (`tv_mine`), and `seq_d_o3_50` (`tv_trans_graveyard`) are armed at `corridor-fourth-enemies` and stopped at `breach-exit`. Because `tv_trans_graveyard` (`3c2f5ed5:58:81`) lies in the tunnel between `breach-exit` (`fc0e45a3:29:119`) and `divide-objective` (`992bb471:29:38`), if the client requires `seq_d_o3_50` to remain in `Marker: 0` until `divide-objective`, `seq_d_o3_50` could instead be armed at `breach-exit` and stopped at `divide-objective`.
   - Similarly, `seq_m_cue2` (`mode: 2`) references `tv_music_hangar_start` (`3c2f5ed5:58:94`) and `tv_hangar1` (`3c2f5ed5:58:86`), which have no `29` (`player_trigger`) sensors; arming `seq_m_cue2` with `0x00000003` at `divide-enemies` and `dock-objective` relies on the client evaluating those `58` trigger volumes locally.
