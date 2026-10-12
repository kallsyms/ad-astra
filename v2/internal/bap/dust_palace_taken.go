package bap

import "github.com/kallsyms/ad-astra/v2/internal/game"

const (
	dustTakenMission   uint32 = 0x2096f353
	dustTakenAtrium    uint32 = 0x1fc59631
	dustTakenOverwatch uint32 = 0xb3175896
	dustTakenCortex    uint32 = 0xe577a382
)

// This selects the installed com01 Taken branch. Native categories, registries,
// AI rows and console resources come from its own verified package graph.
// Quantities and grouping are reconstructed policy, not serialized spawn counts.
// Taken/Vex branch selection is deterministic server policy saved per instance.
func dustPalaceTakenDefinition(node int16, level uint8) activityDefinition {
	return dustPalaceTakenPolicy().definition(node, level)
}

func dustPalaceTakenPolicy() dustPalacePolicy {
	policy := ordinaryDustPalacePolicy()
	policy.Catalog = "dust-palace-taken"
	policy.GameDefinition = game.DustPalaceTakenDefinition
	policy.Mission = dustTakenMission
	policy.Atrium = dustTakenAtrium
	policy.Overwatch = dustTakenOverwatch
	policy.Cortex = dustTakenCortex
	policy.Checksum = 0xe268b60d
	policy.Consoles = []dustPalaceConsole{
		{0, dustTakenAtrium, "pf_io_door1._object", "pf_io_door1._object_filter", 164, 0x80296306},
		{0, dustTakenAtrium, "pf_io_door2._object", "pf_io_door2._object_filter", 165, 0x80296305},
		{17, dustTakenOverwatch, "pf_io_door3._object", "pf_io_door3._object_filter", 138, 0x80296304},
		{5, dustTakenCortex, "pf_io_door4._object", "pf_io_door4._object_filter", 56, 0x80296303},
	}
	policy.Flayers = append([]dustPalaceFlayer(nil), dustPalaceFlayers...)
	for index, squadIndex := range []int{25, 27, 29} {
		policy.Flayers[index].SquadIndex = squadIndex
	}
	policy.Encounters = make(map[string]missionEncounter, len(dustTakenEncounters)+3)
	for name, encounter := range dustTakenEncounters {
		policy.Encounters[name] = encounter
	}
	for name, encounter := range dustVexEncounters {
		policy.Encounters[name] = encounter
	}
	policy.Objects = dustTakenObjects
	// The final Psion Flayer fight is retained in com01, with its own registry
	// and controller indices. Earlier Taken requirements are not borrowed.
	for _, name := range []string{"flayers", "flayer-reinforcements-1", "flayer-reinforcements-2"} {
		encounter := dustPalaceEncounters[name]
		encounter.Registry = dustTakenCortex
		policy.Encounters[name] = encounter
	}
	policy.Objectives = make(map[string]dustPalacePresentation, len(dustPalaceObjectives))
	points := map[string]int16{
		"reach-palace": 69, "console-1": 105, "defense-1": 87,
		"clear-atrium": 66, "console-2": 82, "defense-2": 66,
		"reach-overwatch": 100, "clear-overwatch": 100, "console-3": 103,
		"defense-3": 100, "reach-cortex": 74, "clear-cortex": 74,
		"console-4": 76, "flayers": 74,
	}
	// These exact com01 family44 points in80d0a522 retain the original positions,
	// but have independent indices. They are navigation targets, not landings.
	for name, presentation := range dustPalaceObjectives {
		presentation.Point = points[name]
		if name == "clear-overwatch" || name == "defense-3" {
			presentation.Name = "phase05.pf_kill_taken_penthouse._player_objective"
		}
		policy.Objectives[name] = presentation
	}
	return policy
}

var dustTakenEncounters = map[string]missionEncounter{
	"palace-entrance": {0, dustTakenAtrium, "obj_office_taken", []missionEncounterGroup{
		{"sq_office_intro_faction_fight_taken", 1, 0, []int16{3}},
		{"sq_office_post_faction_fight_taken", 2, 1, []int16{3, 1}},
	}},
	"defense-1": {0, dustTakenAtrium, "obj_office_taken", []missionEncounterGroup{
		{"sq_office_gate_rusher_taken_1", 1, 0, []int16{3}},
		{"sq_office_gate_rusher_taken_2", 2, 1, []int16{3}},
		{"sq_office_gate_mini_boss_taken", 3, 2, []int16{1, 2}},
	}},
	"clear-atrium": {0, dustTakenAtrium, "obj_atrium_taken", []missionEncounterGroup{
		{"sq_atrium_door_blocker_taken", 1, 0, []int16{3}},
		{"sq_atrium_snipers_taken", 2, 1, []int16{3}},
		{"sq_atrium_upstairs_guards_taken_1", 3, 2, []int16{3, 1}},
		{"sq_atrium_upstairs_guards_taken_2", 4, 3, []int16{3}},
		{"sq_atrium_upstairs_fodder_taken", 5, 4, []int16{3}},
	}},
	"defense-2": {0, dustTakenAtrium, "obj_atrium_taken", []missionEncounterGroup{
		{"sq_atrium_upstairs_rusher_taken_1", 1, 0, []int16{3}},
		{"sq_atrium_upstairs_rusher_taken_2", 2, 1, []int16{3}},
		{"sq_atrium_miniboss_taken", 3, 2, []int16{1, 2}},
		{"sq_atrium_miniboss_support_taken[0]", 4, 3, []int16{3}},
		{"sq_atrium_miniboss_support_taken[1]", 5, 4, []int16{3}},
	}},
	"clear-overwatch": {17, dustTakenOverwatch, "obj_foyer_taken", []missionEncounterGroup{
		{"sq_foyer_taken_snipers_right", 1, 0, []int16{3}},
		{"sq_foyer_taken_snipers_left", 2, 1, []int16{3}},
		{"sq_foyer_taken_snipers_exit", 3, 2, []int16{3}},
		{"sq_foyer_taken_replicant_1", 4, 3, []int16{3}},
		{"sq_foyer_taken_door_blockers", 5, 4, []int16{3}},
		{"sq_foyer_taken_door_major_blocker", 6, 5, []int16{1}},
		{"sq_foyer_taken_door_major_blocker_support", 7, 6, []int16{1}},
	}},
	"defense-3": {17, dustTakenOverwatch, "obj_gate_taken", []missionEncounterGroup{
		{"sq_gate_taken_miniboss_1", 1, 0, []int16{1, 2}},
		{"sq_gate_taken_miniboss_2", 2, 1, []int16{1, 2}},
		{"sq_gate_taken_miniboss_support_1", 3, 2, []int16{3}},
		{"sq_gate_taken_miniboss_support_2", 4, 3, []int16{3}},
		{"sq_gate_taken_miniboss_support_3", 5, 4, []int16{3}},
		{"sq_gate_taken_turrets[0]", 6, 5, []int16{1}},
		{"sq_gate_taken_turrets[1]", 7, 6, []int16{1}},
		{"sq_gate_taken_turrets[2]", 8, 7, []int16{1}},
	}},
	"clear-cortex": {5, dustTakenCortex, "obj_courtyard_taken", []missionEncounterGroup{
		{"sq_courtyard_faction_fight_taken", 1, 0, []int16{3, 1}},
		{"sq_courtyard_taken_blockers", 2, 1, []int16{3, 1}},
	}},
}

// Several squads share an authored firing-area selector. These are explicit
// encounter quantities; selectors/attachment rows are joined to com01 AI data.
var dustVexEncounters = map[string]missionEncounter{
	"vex-palace-entrance": {0, dustTakenAtrium, "obj_office_vex", []missionEncounterGroup{
		{"sq_office_intro_vex", 1, 0, []int16{3, 1}},
	}},
	"vex-defense-1": {0, dustTakenAtrium, "obj_office_vex", []missionEncounterGroup{
		{"sq_office_rush_vex[0]", 2, 1, []int16{3, 1}},
		{"sq_office_rush_vex[1]", 2, 1, []int16{3, 1}},
		{"sq_office_rush_vex[2]", 2, 1, []int16{3, 1}},
		{"sq_office_miniboss_vex", 3, 2, []int16{1, 2, 2}},
	}},
	"vex-clear-atrium": {0, dustTakenAtrium, "obj_atrium_vex", []missionEncounterGroup{
		{"sq_atrium_intro_vex", 1, 0, []int16{3, 1}},
		{"sq_atrium_intro_upstairs_vex", 2, 1, []int16{3, 1, 1}},
		{"sq_atrium_turret_vex", 3, 2, []int16{1}},
	}},
	"vex-defense-2": {0, dustTakenAtrium, "obj_atrium_vex", []missionEncounterGroup{
		{"sq_atrium_reinforcement_vex[0]", 2, 1, []int16{3, 1}},
		{"sq_atrium_reinforcement_vex[1]", 2, 1, []int16{3, 1}},
	}},
	"vex-clear-overwatch": {17, dustTakenOverwatch, "obj_foyer_vex", []missionEncounterGroup{
		{"sq_foyer_vex_faction_fight", 1, 0, []int16{3}},
		{"sq_foyer_vex_anchor_1", 2, 1, []int16{3}},
		{"sq_foyer_vex_anchor_2", 3, 2, []int16{3}},
		{"sq_foyer_vex_anchor_3", 4, 3, []int16{3}},
		{"sq_foyer_vex_support", 5, 4, []int16{3}},
	}},
	"vex-defense-3": {17, dustTakenOverwatch, "obj_reactor_vex", []missionEncounterGroup{
		{"sq_reactor_vex_intro", 2, 0, []int16{3}},
		{"sq_reactor_vex_boss", 1, 1, []int16{1, 2}},
		{"sq_reactor_vex_reinforcements[0]", 3, 2, []int16{3, 1}},
		{"sq_reactor_vex_reinforcements[1]", 3, 2, []int16{3, 1}},
		{"sq_reactor_vex_reinforcements[2]", 3, 2, []int16{3, 1}},
		{"sq_reactor_vex_boss_support[0]", 4, 3, []int16{3}},
		{"sq_reactor_vex_boss_support[1]", 4, 3, []int16{3}},
	}},
}

// The portal's native event/spawn components retain their own behavior. Paired
// polyps have authored base vitality450 and a zero-crossing death request.
// Empty sq_taken child aggregators are never assigned invented quota counts.
var dustTakenObjects = map[string][]dustPalaceBranchObject{
	"palace-entrance": {
		{"office-0", "pf_office_blight[0].o_blight", "pf_office_blight[0].o_polyp", 0, dustTakenAtrium},
		{"office-1", "pf_office_blight[1].o_blight", "pf_office_blight[1].o_polyp", 0, dustTakenAtrium},
		{"", "pf_office_blight_faction_support.blight", "", 0, dustTakenAtrium},
	},
	"defense-1": {
		{"office-miniboss", "pf_office_blight_miniboss_spawn.o_blight", "pf_office_blight_miniboss_spawn.o_polyp", 0, dustTakenAtrium},
		{"", "pf_office_blight_miniboss_support_spawn_1.blight", "", 0, dustTakenAtrium},
		{"", "pf_office_blight_miniboss_support_spawn_2.blight", "", 0, dustTakenAtrium},
	},
	"clear-atrium": {
		{"atrium-downstairs", "pf_atrium_blight_downstairs_spawn.o_blight", "pf_atrium_blight_downstairs_spawn.o_polyp", 0, dustTakenAtrium},
		{"atrium-0", "pf_atrium_blight[0].o_blight", "pf_atrium_blight[0].o_polyp", 0, dustTakenAtrium},
		{"atrium-1", "pf_atrium_blight[1].o_blight", "pf_atrium_blight[1].o_polyp", 0, dustTakenAtrium},
		{"", "pf_atrium_blight_lower_stairs.blight", "", 0, dustTakenAtrium},
		{"", "pf_atrium_blight_lower_courtyard_1.blight", "", 0, dustTakenAtrium},
		{"", "pf_atrium_blight_lower_courtyard_2.blight", "", 0, dustTakenAtrium},
	},
	"defense-2": {
		{"atrium-support-0", "pf_atrium_blight_support_spawn[0].o_blight", "pf_atrium_blight_support_spawn[0].o_polyp", 0, dustTakenAtrium},
		{"atrium-support-1", "pf_atrium_blight_support_spawn[1].o_blight", "pf_atrium_blight_support_spawn[1].o_polyp", 0, dustTakenAtrium},
		{"", "pf_atrium_blight_miniboss_spawn.blight", "", 0, dustTakenAtrium},
	},
	"clear-overwatch": {
		{"penthouse-0", "pf_penthouse_blight[0].o_blight", "pf_penthouse_blight[0].o_polyp", 17, dustTakenOverwatch},
		{"penthouse-1", "pf_penthouse_blight[1].o_blight", "pf_penthouse_blight[1].o_polyp", 17, dustTakenOverwatch},
		{"penthouse-2", "pf_penthouse_blight[2].o_blight", "pf_penthouse_blight[2].o_polyp", 17, dustTakenOverwatch},
		{"", "pf_gate_replicant_blight_spawn.blight", "", 17, dustTakenOverwatch},
	},
	"defense-3": {
		{"gate-0", "pf_gate_blight[0].o_blight", "pf_gate_blight[0].o_polyp", 17, dustTakenOverwatch},
		{"gate-1", "pf_gate_blight[1].o_blight", "pf_gate_blight[1].o_polyp", 17, dustTakenOverwatch},
		{"gate-2", "pf_gate_blight[2].o_blight", "pf_gate_blight[2].o_polyp", 17, dustTakenOverwatch},
		{"gate-3", "pf_gate_blight[3].o_blight", "pf_gate_blight[3].o_polyp", 17, dustTakenOverwatch},
		{"", "pf_gate_miniboss_spawn_1.blight", "", 17, dustTakenOverwatch},
		{"", "pf_gate_miniboss_spawn_2.blight", "", 17, dustTakenOverwatch},
		{"", "pf_gate_miniboss_support_spawn_1.blight", "", 17, dustTakenOverwatch},
		{"", "pf_gate_miniboss_support_spawn_2.blight", "", 17, dustTakenOverwatch},
		{"", "pf_gate_miniboss_support_spawn_3.blight", "", 17, dustTakenOverwatch},
	},
	"clear-cortex": {
		{"", "pf_courtyard_blight_spawn.blight", "", 5, dustTakenCortex},
	},
}
