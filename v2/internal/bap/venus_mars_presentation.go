package bap

import (
	"fmt"
	"strings"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// venusMarsPresentationSources lists event-issued narrative sequences. Exact
// installed controller/config/target joins and retail event anchors are retained
// in testdata/venus-mars-presentation-source.json. Movie, actor-performance and
// AI-owned effects are intentionally left to their existing native producers.
var venusMarsPresentationSources = map[uint32][]string{
	0x77151182: { // a-kell-rising
		"landing_dialog",
		"tank_dialog",
		"tank_done_dialog",
		"baby_exit_dialog",
		"dock_exit_dialog",
		"skolas_ambush_dialog",
		"skolas_flee_dialog",
		"cannon_dialog",
		"skolas_intro_dialog",
		"mission_complete_dialog",
	},
	0xa1506a45: { // the-silent-fang
		"landing_dialog",
		"traps_dialog",
		"escape_dialog",
		"highway_enter_dialog",
		"fang_dialog",
		"mission_done_dialog",
	},
	0x0f0a7e94: { // ruling-house
		"landing_dialog",
		"grotto_enter_dialog",
		"servitor_a_done_dialog",
		"refinery_enter_dialog",
		"refinery_mid_dialog",
		"servitor_b_approach_dialog",
		"servitor_b_done_dialog",
		"refinery_exit_dialog",
		"rocketyard_enter_dialog",
		"command_enter_dialog",
		"mission_done_dialog",
	},
	0x38ad3280: { // wolves-gambit
		"oracle_1_dialog",
		"oracle_2_dialog",
		"oracle_3_dialog",
		"oracle_last_dialog",
		"landing_dialog",
		"warp_ruins_enter_dialog",
		"raid_bridge_enter_dialog",
		"fallen_kill_dialog",
		"mission_done_dialog",
	},
	0x532e5a33: { // queens-ransom
		"landing_dialog",
		"grav_view_dialog",
		"grav_enter_dialog",
		"jump_enter_dialog",
		"jump_mid_dialog",
		"jump_end_dialog",
		"clouds_dialog",
		"skolas_spawn_dialog",
		"tower_done_dialog",
		"mission_done_dialog",
	},
	0x11b7a83e: { // exclusion-zone
		"seq_dialog_plains_vent_complete",
		"seq_dialog_plains_control_complete",
		"seq_dialog_plains_base_complete",
		"seq_dialog_checkpoint_console_complete",
		"seq_dialog_checkpoint_loot_complete",
		"seq_dialog_valley_monitor_complete",
	},
	0xe44359c7: { // black-garden
		"seq_dialog_plains_intro",
		"seq_dialog_checkpoint_valley_transition",
		"seq_dialog_valley_teleport",
		"seq_dialog_catacombs_wander",
		"seq_dialog_uppergarden_ledge",
		"seq_dialog_uppergarden_kill",
		"seq_dialog_uppergarden_kill_complete",
		"seq_dialog_lowergarden_arena",
		"seq_dialog_lowergarden_spire",
		"seq_dialog_lowergarden_kiosk_complete",
		"seq_dialog_lowergarden_door_open",
		"seq_dialog_lowergarden_kill",
		"seq_dialog_lowergarden_kill_progress",
	},
	0x529d4bdc: { // a-strangers-call
		"md_vn01_010_15",
		"md_vn01_010_60",
		"md_vn01_010_70",
		"md_vn01_010_80",
		"md_vn01_020_30",
		"md_vn01_020_60",
	},
	0x7e8804eb: { // ishtar-collective
		"seq_vn02_010_s010",
		"seq_vn02_010_s015",
		"seq_vn02_010_s024",
		"seq_vn02_020_s010",
		"seq_vn02_020_s020",
		"seq_vn02_020_s030",
		"seq_vn02_020_s040",
		"seq_vn02_020_s060",
		"seq_vn02_020_s065",
		"seq_vn02_020_s080",
	},
	0xa7fdba00: { // the-archive
		"seq_vn05_010_s010",
		"seq_vn05_010_s030",
		"seq_vn05_010_s060",
		"seq_vn05_010_s070",
		"seq_vn05_020_s010",
		"seq_vn05_020_s020",
		"seq_vn05_020_s040",
		"seq_vn05_020_s070",
		"seq_vn05_020_s090",
		"seq_vn05_020_s100",
		"seq_vn05_020_s110",
		"seq_vn05_020_s127",
		"seq_vn05_020_s130",
	},
	0x9ed3bc2b: { // scourge-of-winter
		"md_vn06_010_10",
		"md_vn06_010_25",
		"md_vn06_010_30",
		"md_vn06_010_34",
		"md_vn06_010_36",
		"md_vn06_010_50",
		"md_vn06_020_20",
		"md_vn06_020_40",
		"md_vn06_020_60",
	},
	0x3854b365: { // eye-of-a-gate-lord
		"venus_m07_intro_music",
		"venus_m07_music_cue1",
		"venus_m07_music_cue2",
		"md_vn07_010_10",
		"md_vn07_010_30",
		"md_vn07_010_40",
		"md_vn07_020_10",
		"md_vn07_020_20",
		"md_vn07_020_50",
		"md_vn07_020_60",
		"md_vn07_020_70",
		"md_vn07_020_80",
		"md_vn07_020_100",
		"md_vn07_020_120",
	},
	0xc588d132: { // buried-city
		"seq_d_downtown_obj_s02",
		"seq_d_penthouse_obj_s03",
	},
	0x3d68033c: { // gardens-spire
		"seq_d_o1_s08",
		"seq_d_o3_s08",
	},
	0x04e6ac69: { // rising-tide
		"seq_d_bg_obj_s01",
		"seq_d_lobby_dark_s01",
		"seq_d_subway_obj_s01",
	},
}

func venusMarsPresentationCommands(registry uint32, command game.Command) ([]storySensorCommand, bool, error) {
	if command.Type != "encounter.activate" || !strings.HasPrefix(command.Objective, "presentation/") {
		return nil, false, nil
	}
	name := strings.TrimPrefix(command.Objective, "presentation/")
	for _, allowed := range venusMarsPresentationSources[registry] {
		if name == allowed {
			return []storySensorCommand{primarySequenceCommand(registry, name, 0)}, true, nil
		}
	}
	return nil, true, fmt.Errorf("unregistered Venus/Mars presentation %08x/%s", registry, name)
}

// venusMarsPresentationInitializer adopts only opted-in narrative controllers
// missing from the older gameplay registry baseline. A generic reset does not
// prove a native stopped marker. The ordinary initializeMissionScene path keeps
// established authority on refresh/crossing, and cinematic subscenes keep their
// separate constructor policy.
func venusMarsPresentationInitializer(registry uint32, initialize func(packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error)) func(packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
	return func(scene packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
		annotations, commands, err := initialize(scene)
		if err != nil || scene.StateIndex != 0 {
			return annotations, commands, err
		}
		stopped, err := stoppedSequenceInitialCommands(scene, registry, venusMarsPresentationSources[registry]...)
		if err != nil {
			return nil, nil, err
		}
		return annotations, append(commands, stopped...), nil
	}
}
