package bap

import (
	"bufio"
	"fmt"
	"os"
	"sync"
)

var storyObjectiveRows = map[string][]storyProjectionRow{
	"encounter.activate/dark_lunar_47":     {{1, 46527, 176}},
	"encounter.activate/dark_lunar_48":     {{1, 46551, 92}, {1, 46551, 49}, {1, 46561, 60}},
	"encounter.activate/dark_lunar_49":     {{1, 46565, 45}},
	"encounter.activate/dark_lunar_50":     {{1, 46578, 153}},
	"encounter.activate/dark_lunar_51":     {{1, 46811, 69}},
	"encounter.activate/dark_lunar_52":     {{1, 46890, 73}},
	"encounter.activate/dark_lunar_53":     {{1, 47116, 60}},
	"encounter.activate/dark_lunar_54":     {{1, 47190, 50}},
	"encounter.activate/dark_lunar_55":     {{1, 47451, 75}},
	"results.prepare/dark_within":          {{1, 51422, 123}, {1, 51422, 68}, {1, 51422, 42}, {1, 51456, 63}, {1, 51481, 29}},
	"results.present/dark_within":          {{1, 53386, 107}},
	"objective.complete/dark_hive":         {{1, 51261, 46}, {1, 51261, 397}, {1, 51261, 147}, {1, 51299, 45}},
	"objective.activate/dark_clear_hive":   {{1, 46827, 463}, {1, 46827, 555}},
	"objective.activate/dark_deploy_ghost": {{1, 46292, 366}, {1, 46312, 413}, {1, 46312, 766}},
	// The reference pairs Ghost completion with interaction/controller
	// changes and four initial Hive actor activations, before combat motion.
	"objective.activate/dark_enter_hive":     {{1, 46345, 1023}, {1, 46349, 100}, {1, 46365, 69}, {1, 46371, 100}, {1, 46378, 233}, {1, 46398, 85}, {1, 46409, 36}, {1, 46415, 78}, {1, 46419, 78}, {1, 46419, 414}, {1, 46423, 78}},
	"objective.activate/dark_reach_skywatch": {{1, 45091, 363}},
	"objective.complete/crash_site":          {{1, 2642, 365}, {2, 2644, 69}, {1, 2646, 686}, {1, 2652, 59}, {2, 2654, 47}},
	// Finish the named ship interaction object, then release its cage.
	// These native lifecycle rows follow the owned ship interaction evidence.
	"objective.activate/restoration_ship_scan_return": {{2, 2823, 84}, {1, 2832, 82}},
	"objective.activate/access_cosmodrome_network":    {{1, 2840, 343}, {1, 2840, 750}, {2, 2843, 69}, {2, 2851, 51}},
	"objective.complete/restoration_ship_scan":        {{2, 2873, 84}},
}
var storyProjectionCache struct {
	sync.Once
	rows  map[storyProjectionRow]SelectedAccountResponse
	extra map[storyProjectionRow][]SelectedAccountResponse
	err   error
}

func loadStoryProjection() (map[storyProjectionRow]SelectedAccountResponse, error) {
	storyProjectionCache.Do(func() {
		rows := make(map[storyProjectionRow]SelectedAccountResponse)
		storyProjectionCache.rows = rows
		storyProjectionCache.extra = make(map[storyProjectionRow][]SelectedAccountResponse)
		wanted := make(map[storyProjectionRow]bool)
		for _, list := range storyObjectiveRows {
			for _, key := range list {
				wanted[key] = true
			}
		}
		path, err := resolveRepoRelativePath(restorationFixtureSource)
		if err != nil {
			storyProjectionCache.err = err
			return
		}
		f, err := os.Open(path)
		if err != nil {
			storyProjectionCache.err = err
			return
		}
		defer f.Close()
		scanner := bufio.NewScanner(f)
		scanner.Buffer(make([]byte, 4096), 4<<20)
		connection := -1
		for scanner.Scan() {
			frame, err := parseFixtureFrame(scanner.Bytes())
			if err != nil {
				storyProjectionCache.err = err
				return
			}
			if frame.Kind == "bap_connection" {
				connection++
				continue
			}
			if frame.ID != int(MsgSelectedAccountResp) {
				continue
			}
			response, err := ParseSelectedAccountResponse(frame.Payload)
			if err != nil {
				storyProjectionCache.err = err
				return
			}
			if response.RowKind != SASensorAuthUpdate {
				continue
			}
			frameConnection := connection
			if frame.HasConnIndex {
				frameConnection = frame.ConnIndex
			}
			role := frameConnection - 1 // Restoration's primary is connection 2.
			if frameConnection >= 9 && frameConnection <= 11 {
				role = frameConnection - 8 // Dark Within primary/world/public host.
			}
			if frameConnection >= 13 && frameConnection <= 16 {
				role = frameConnection - 12
			}
			key := storyProjectionRow{role, frame.FrameOrder, len(response.Body)}
			if wanted[key] {
				if _, exists := rows[key]; exists {
					storyProjectionCache.extra[key] = append(storyProjectionCache.extra[key], response)
				} else {
					rows[key] = response
				}
			}
		}
		if err := scanner.Err(); err != nil {
			storyProjectionCache.err = err
			return
		}
		for key := range wanted {
			if _, ok := rows[key]; !ok {
				storyProjectionCache.err = fmt.Errorf("missing story state row %+v", key)
				return
			}
		}
	})
	return storyProjectionCache.rows, storyProjectionCache.err
}

func init() {
	for command, rows := range map[string][]storyProjectionRow{
		"objective.complete/restoration_network":     {{1, 3265, 1070}, {2, 3268, 84}, {2, 3273, 63}, {2, 3311, 84}},
		"objective.activate/restoration_warp_drive":  {{1, 3317, 207}, {1, 3317, 58}, {1, 3325, 350}, {2, 3403, 107}},
		"encounter.activate/restoration_dock_entry":  {{1, 3670, 80}},
		"encounter.activate/restoration_archon":      {{1, 4098, 45}, {1, 4103, 95}, {1, 4103, 350}, {1, 4118, 73}},
		"objective.activate/restoration_archon":      {{1, 4133, 36}, {1, 4158, 1116}},
		"encounter.activate/restoration_archon_wave": {{1, 4133, 64}, {1, 4146, 122}, {1, 4155, 64}},
		"objective.complete/restoration_fallen":      {{1, 5138, 1108}, {1, 5141, 161}, {1, 5323, 82}},
		"results.prepare/restoration":                {{1, 5352, 147}, {1, 5352, 68}, {1, 5352, 42}, {1, 5358, 63}, {1, 5371, 29}},
		"results.present/restoration":                {{1, 5478, 107}},
	} {
		storyObjectiveRows[command] = rows
	}
}

func init() {
	for name, rows := range warmindScanProjectionRows() {
		storyObjectiveRows[name] = rows
	}
	for name, rows := range warmindDefenseProjectionRows() {
		storyObjectiveRows[name] = rows
	}
	for name, rows := range map[string][]storyProjectionRow{
		"encounter.activate/warmind_pipe_room02":         {{1, 58536, 80}},
		"encounter.activate/warmind_pipe_reinforcement":  {{1, 58597, 50}},
		"encounter.activate/warmind_pipe_room_door":      {{1, 58520, 85}},
		"objective.activate/warmind_link_sparrow":        {{1, 55224, 56}, {1, 55224, 750}},
		"objective.activate/warmind_reach_shore":         {{1, 55813, 1030}, {3, 55818, 147}, {1, 55827, 45}, {1, 55869, 135}, {1, 55910, 36}, {1, 55924, 343}},
		"objective.activate/warmind_scan_amplifiers":     {{1, 56635, 45}, {1, 56681, 364}, {1, 56706, 1139}, {4, 56718, 55}},
		"objective.activate/warmind_amplifier_ship":      {{1, 57291, 1184}, {4, 57293, 147}, {4, 57303, 67}},
		"objective.activate/warmind_amplifier_coast":     {{1, 57910, 1097}, {4, 57911, 147}, {4, 57915, 63}},
		"objective.activate/warmind_infiltrate_skywatch": {{1, 57924, 50}, {1, 57957, 45}, {1, 57962, 464}, {1, 57976, 36}, {1, 57976, 766}, {4, 57983, 67}},
		"objective.activate/warmind_defend_ghost":        {{1, 59164, 343}, {1, 59164, 702}, {1, 59173, 45}, {1, 59241, 36}},
	} {
		storyObjectiveRows[name] = rows
	}
}

func warmindScanProjectionRows() map[string][]storyProjectionRow {
	return map[string][]storyProjectionRow{
		"objective.activate/warmind_amplifier_ship_release_9":   {{4, 57344, 147}},
		"objective.activate/warmind_amplifier_ship_release_10":  {{4, 57349, 69}},
		"objective.activate/warmind_amplifier_ship_release_11":  {{4, 57357, 147}},
		"objective.activate/warmind_amplifier_coast_release_9":  {{4, 57973, 147}},
		"objective.activate/warmind_amplifier_coast_release_10": {{4, 57981, 69}},
		"objective.activate/warmind_amplifier_coast_release_11": {{4, 57991, 147}},
	}
}

func warmindDefenseProjectionRows() map[string][]storyProjectionRow {
	return map[string][]storyProjectionRow{
		"encounter.activate/warmind_wave_1":        {{1, 59206, 44}, {1, 59212, 68}, {1, 59228, 402}},
		"encounter.activate/warmind_wave_2":        {{1, 59594, 46}, {1, 59621, 44}, {1, 59648, 44}, {1, 59677, 44}, {1, 59700, 44}},
		"encounter.activate/warmind_wave_3":        {{1, 60277, 62}, {1, 60294, 62}},
		"objective.activate/warmind_destroy_array": {{1, 60627, 49}, {1, 60632, 350}, {1, 60638, 143}, {1, 60654, 114}, {1, 60661, 100}, {1, 60664, 1166}},
		"objective.complete/warmind_array":         {{1, 60748, 94}, {1, 60751, 1037}},
		"results.prepare/warmind":                  {{1, 60774, 147}, {1, 60774, 68}, {1, 60774, 42}, {1, 60778, 63}, {1, 60792, 372}, {1, 60822, 29}, {1, 60833, 29}},
		"results.present/warmind":                  {{1, 60901, 107}},
	}
}

func init() {
	storyObjectiveRows["scene/warmind_mothyards"] = []storyProjectionRow{{1, 55641, 5213}}
	storyObjectiveRows["scene/warmind_shore"] = []storyProjectionRow{{1, 56603, 5179}}
	storyObjectiveRows["encounter.activate/warmind_guards_entrance"] = []storyProjectionRow{{1, 58883, 142}}
	storyObjectiveRows["encounter.activate/warmind_guards_room"] = []storyProjectionRow{{1, 58887, 72}, {1, 58890, 72}, {1, 58901, 72}}
}

// Offline admission evidence retained for structural decoder tests only.
func init() {

	// Capture-backed startup only. Gameplay state is not advanced by elapsed time.
	for name, pair := range map[string][2]int{
		"restoration-setup": {1913, 3}, "restoration-heartbeat-1": {1927, 5},
		"restoration-heartbeat-2": {1930, 7}, "restoration-keepalive-1": {1953, 9},
		"restoration-keepalive-2": {1960, 10}, "restoration-authority-2": {1975, 14},
		"restoration-authority-3": {1983, 16}, "restoration-keepalive-4": {1989, 18},
		"restoration-keepalive-5": {1993, 19},
		"restoration-authority-4": {2005, 22}, "restoration-authority-5": {2027, 25},
		"restoration-member-7": {2038, 26}, "restoration-handoff": {2070, 31},
		"restoration-member-9": {2121, 32}, "restoration-sense-start": {2125, 34},
		"restoration-player-ready":        {2210, 43},
		"restoration-steppes-authority-1": {2228, 44},
		"restoration-steppes-authority-2": {2239, 46},
	} {
		selectedAccountFixtureDefs[name] = selectedAccountBurstDef{name: name, source: restorationFixtureSource,
			conn: 2, frameOrder: pair[0], context: uint32(pair[1])}
	}
	for name, pair := range map[string][2]int{
		"restoration-secondary-setup":        {2047, 3},
		"restoration-secondary-init":         {2066, 10},
		"restoration-secondary-sense-ready":  {2127, 15},
		"restoration-secondary-member-3":     {2096, 11},
		"restoration-secondary-authority-18": {2138, 23},
		"restoration-secondary-player-ready": {2211, 36},
	} {
		selectedAccountFixtureDefs[name] = selectedAccountBurstDef{name: name, source: restorationFixtureSource, conn: 3, frameOrder: pair[0], context: uint32(pair[1])}
	}
	for name, def := range map[string]selectedAccountBurstDef{
		"restoration-opening-objective":   {conn: 2, frameOrder: 2249, context: 47, responseFrameOrder: 2286},
		"restoration-secondary-steppes-1": {conn: 3, frameOrder: 2229, context: 38, responseFrameOrder: 2237},
		"restoration-secondary-steppes-2": {conn: 3, frameOrder: 2236, context: 42, responseFrameOrder: 2244},
	} {
		def.name, def.source = name, restorationFixtureSource
		selectedAccountFixtureDefs[name] = def
	}
}
func init() {

	for suffix, pair := range map[string][2]int{
		"setup": {44750, 3}, "heartbeat-1": {44764, 5}, "heartbeat-2": {44766, 7},
		"keepalive-1": {44788, 9}, "keepalive-2": {44795, 10}, "authority-2": {44810, 14}, "authority-3": {44818, 16},
		"keepalive-4": {44824, 18}, "keepalive-5": {44828, 19}, "authority-4": {44840, 22}, "authority-5": {44863, 25},
		"member-7": {44872, 26}, "handoff": {44903, 31}, "member-9": {44940, 32}, "sense-start": {44956, 34},
		"player-ready": {44997, 38}, "steppes-authority-1": {45012, 39}, "steppes-authority-2": {45023, 41},
	} {
		name := "dark-within-" + suffix
		selectedAccountFixtureDefs[name] = selectedAccountBurstDef{name: name, source: restorationFixtureSource, conn: 9, frameOrder: pair[0], context: uint32(pair[1])}
	}
	for suffix, pair := range map[string][2]int{
		"secondary-setup": {44880, 3}, "secondary-init": {44901, 10}, "secondary-sense-ready": {44961, 15},
		"secondary-member-3": {44942, 11}, "secondary-authority-18": {44968, 19}, "secondary-player-ready": {44998, 25},
	} {
		name := "dark-within-" + suffix
		selectedAccountFixtureDefs[name] = selectedAccountBurstDef{name: name, source: restorationFixtureSource, conn: 10, frameOrder: pair[0], context: uint32(pair[1])}
	}
	for suffix, def := range map[string]selectedAccountBurstDef{
		"secondary-admission-peer": {conn: 10, frameOrder: 44894, context: 6, responseFrameOrder: 44895},
		"admission-peer":           {conn: 9, frameOrder: 44859, context: 24, responseFrameOrder: 44862},
		"secondary-authority-18":   {conn: 10, frameOrder: 44968, context: 19, responseFrameOrder: 44970},
		"opening-objective":        {conn: 9, frameOrder: 45033, context: 42, responseFrameOrder: 45035},
		"secondary-steppes-1":      {conn: 10, frameOrder: 45013, context: 27, responseFrameOrder: 45024},
		"secondary-steppes-2":      {conn: 10, frameOrder: 45021, context: 32, responseFrameOrder: 45027},
	} {
		def.name = "dark-within-" + suffix
		def.source = restorationFixtureSource
		selectedAccountFixtureDefs[def.name] = def
	}
}
func init() {

	for suffix, pair := range map[string][2]int{
		"setup": {54872, 3}, "heartbeat-1": {54886, 5}, "heartbeat-2": {54889, 8},
		"keepalive-1": {54914, 10}, "keepalive-2": {54920, 11}, "authority-2": {54933, 15}, "authority-3": {54940, 17},
		"keepalive-4": {54948, 19}, "keepalive-5": {54953, 20}, "authority-4": {54964, 23}, "authority-5": {54987, 26},
		"member-7": {54996, 27}, "handoff": {55028, 32}, "member-9": {55078, 33}, "sense-start": {55082, 35},
		"player-ready": {55122, 39}, "steppes-authority-1": {55139, 40}, "steppes-authority-2": {55150, 42},
	} {
		name := "warmind-" + suffix
		selectedAccountFixtureDefs[name] = selectedAccountBurstDef{name: name, source: restorationFixtureSource, conn: 13, frameOrder: pair[0], context: uint32(pair[1])}
	}
	for suffix, pair := range map[string][2]int{
		"secondary-setup": {55006, 3}, "secondary-init": {55026, 10}, "secondary-sense-ready": {55083, 15},
		"secondary-member-3": {55066, 11}, "secondary-authority-18": {55091, 19}, "secondary-player-ready": {55123, 25},
	} {
		name := "warmind-" + suffix
		selectedAccountFixtureDefs[name] = selectedAccountBurstDef{name: name, source: restorationFixtureSource, conn: 14, frameOrder: pair[0], context: uint32(pair[1])}
	}
	for suffix, def := range map[string]selectedAccountBurstDef{
		"secondary-admission-peer": {conn: 14, frameOrder: 55021, context: 6, responseFrameOrder: 55030},
		"admission-peer":           {conn: 13, frameOrder: 54980, context: 25, responseFrameOrder: 54986},
		"secondary-authority-18":   {conn: 14, frameOrder: 55091, context: 19, responseFrameOrder: 55094},
		"opening-objective":        {conn: 13, frameOrder: 55161, context: 43, responseFrameOrder: 55162},
		"secondary-steppes-1":      {conn: 14, frameOrder: 55135, context: 29, responseFrameOrder: 55146},
		"secondary-steppes-2":      {conn: 14, frameOrder: 55153, context: 33, responseFrameOrder: 55156},
	} {
		def.name = "warmind-" + suffix
		def.source = restorationFixtureSource
		selectedAccountFixtureDefs[def.name] = def
	}
}
func init() {
	for name, def := range map[string]selectedAccountBurstDef{
		"warmind-terrestrial-primary-preload": {conn: 13, frameOrder: 58221, context: 345, responseFrameOrder: 58223},
		"warmind-terrestrial-primary-loaded":  {conn: 13, frameOrder: 58263, context: 349, responseFrameOrder: 58268},
		"warmind-terrestrial-primary-ready":   {conn: 13, frameOrder: 58318, context: 354, responseFrameOrder: 58321},
		"warmind-terrestrial-source-preload":  {conn: 16, frameOrder: 58219, context: 909, responseFrameOrder: 58227},
		"warmind-terrestrial-source-loaded":   {conn: 16, frameOrder: 58262, context: 942, responseFrameOrder: 58266},
		"warmind-terrestrial-source-ready":    {conn: 16, frameOrder: 58319, context: 996, responseFrameOrder: 58327},
		"warmind-terrestrial-primary-scene":   {conn: 13, frameOrder: 58386, context: 362, responseFrameOrder: 58400},
		"warmind-terrestrial-source-scene":    {conn: 16, frameOrder: 58392, context: 1030, responseFrameOrder: 58414},
	} {
		def.name, def.source = name, restorationFixtureSource
		selectedAccountFixtureDefs[name] = def
	}

}
func init() {
	for name, def := range map[string]selectedAccountBurstDef{
		"lunar-primary-preload": {conn: 9, frameOrder: 45900, context: 119, responseFrameOrder: 45901},
		"lunar-primary-loaded":  {conn: 9, frameOrder: 46137, context: 163, responseFrameOrder: 46143},
		"lunar-primary-ready":   {conn: 9, frameOrder: 46175, context: 168, responseFrameOrder: 46177},
		"lunar-source-preload":  {conn: 11, frameOrder: 45899, context: 206, responseFrameOrder: 45906},
		"lunar-source-loaded":   {conn: 11, frameOrder: 46138, context: 285, responseFrameOrder: 46141},
		"lunar-source-ready":    {conn: 11, frameOrder: 46174, context: 300, responseFrameOrder: 46183},
		"lunar-primary-scene":   {conn: 9, frameOrder: 46214, context: 175, responseFrameOrder: 46221},
		"lunar-source-scene":    {conn: 11, frameOrder: 46213, context: 313, responseFrameOrder: 46231},
	} {
		def.name, def.source = name, restorationFixtureSource
		selectedAccountFixtureDefs[name] = def
	}
}
func init() {
	for name, def := range map[string]selectedAccountBurstDef{
		"primary-preload": {conn: 2, frameOrder: 3509, context: 170, responseFrameOrder: 3510},
		"primary-ready":   {conn: 2, frameOrder: 3565, context: 177, responseFrameOrder: 3567},
		"primary-scene":   {conn: 2, frameOrder: 3615, context: 184, responseFrameOrder: 3640},
		"source-preload":  {conn: 3, frameOrder: 3507, context: 336, responseFrameOrder: 3515},
		"source-ready":    {conn: 3, frameOrder: 3563, context: 356, responseFrameOrder: 3571},
		"source-scene":    {conn: 3, frameOrder: 3614, context: 370, responseFrameOrder: 3631},
	} {
		def.name = "restoration-dock-" + name
		def.source = restorationFixtureSource
		selectedAccountFixtureDefs[def.name] = def
	}
}
