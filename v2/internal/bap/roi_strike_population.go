package bap

import "fmt"

// Population sizes and the finite wave schedule are reconstruction policy.
// Selectors/attachments below independently join the installed objective rows
// to their named firing areas in roi-strike-source.json.gz. Candidates remain
// alternatives within a member category and never supply these counts.
var roiStrikeEncounters = map[string]missionEncounter{
	"bridge": {3, roiStrikeBridge, "obj_bridge", []missionEncounterGroup{
		{"sq_oath_bridgeatk[0]", 1, 0, []int16{3}},
		{"sq_oath_bridgedef[0]", 3, 2, []int16{3}},
		{"sq_oath_h_bridgeatk[0]", 11, 10, []int16{3}},
		{"sq_oath_h_bridgedef[0]", 13, 12, []int16{3}},
	}},
	"bunker-outside": {4, roiStrikeBunker, "obj_bunker_outside", []missionEncounterGroup{
		{"sq_oath_outside", 3, 2, []int16{2}},
		{"sq_oath_outside_2", 5, 4, []int16{3}},
		{"sq_oath_outside_b_3", 10, 9, []int16{3}},
	}},
	"bunker-inside-population": {4, roiStrikeBunker, "obj_bunker_inside", []missionEncounterGroup{
		{"sq_oath_inside", 1, 0, []int16{3}},
		{"sq_oath_inside_1", 2, 1, []int16{2}},
	}},
	"bunker-left": {4, roiStrikeBunker, "obj_bunker_inside_left", []missionEncounterGroup{
		{"sq_oath_inleft", 5, 4, []int16{1, 1}},
		{"sq_oath_inleft_3", 6, 5, []int16{3}},
	}},
	"bunker-right": {4, roiStrikeBunker, "obj_bunker_inside_right", []missionEncounterGroup{
		{"sq_oath_inright", 5, 4, []int16{1, 2}},
		{"sq_oath_inright_sniper", 8, 6, []int16{1}},
	}},
	"midboss-support": {4, roiStrikeBunker, "obj_bunker_inside_left", []missionEncounterGroup{
		{"sq_oath_midadds", 1, 0, []int16{3}},
	}},
	"silo-main": {16, roiStrikeSilos, "obj_silo_main", []missionEncounterGroup{
		{"sq_oath_silo1", 1, 0, []int16{3}},
		{"sq_oath_silo2", 4, 3, []int16{3}},
		{"sq_oath_silo3", 8, 7, []int16{3}},
		{"sq_oath_silo4", 11, 10, []int16{2}},
	}},
	"silo-side": {16, roiStrikeSilos, "obj_silo_side", []missionEncounterGroup{
		{"sq_oath_room1_1", 2, 1, []int16{3}},
		{"sq_oath_room2_1", 7, 6, []int16{3}},
		{"sq_oath_room3_1", 9, 8, []int16{2}},
		{"sq_oath_room4", 15, 14, []int16{2}},
	}},
	"boss-guards": {16, roiStrikeSilos, "obj_silo_side", []missionEncounterGroup{
		{"sq_oath_room5", 17, 16, []int16{3}},
		{"sq_oath_room5_1", 18, 17, []int16{1}},
		{"sq_oath_room5_2", 19, 18, []int16{2}},
	}},
	"boss-wave-1": roiStrikeBossWave(0),
	"boss-wave-2": roiStrikeBossWave(1),
	"boss-wave-3": roiStrikeBossWave(2),
}

func roiStrikeBossWave(wave int) missionEncounter {
	groups := []missionEncounterGroup{{Name: fmt.Sprintf("sq_oath_adds[%d]", wave),
		Selector: 9, Attachment: 8, Counts: []int16{4}}}
	for index := wave * 5; index < (wave+1)*5; index++ {
		groups = append(groups, missionEncounterGroup{Name: fmt.Sprintf("sq_oath_addshank[%d]", index),
			Selector: int32(index + 10), Attachment: int32(index + 9), Counts: []int16{1}})
	}
	return missionEncounter{MapBubble: 16, Registry: roiStrikeSilos, Objective: "obj_silo_boss", Groups: groups}
}

func roiStrikeEncounterCommands(encounter missionEncounter, state map[string]any, retire bool) ([]storySensorCommand, error) {
	// Retained clears survive a map unload. Do not replace a finished cohort
	// with the constructor's positive demand during an earned continuation.
	cleared, _ := state["cleared"].(map[string]any)
	var commands []storySensorCommand
	for _, group := range encounter.Groups {
		selected := encounter
		selected.Groups = []missionEncounterGroup{group}
		batch, err := missionEncounterCommands(roiStrikeCatalog, selected, retire || cleared[group.Name] == true)
		if err != nil {
			return nil, err
		}
		commands = append(commands, batch...)
	}
	return commands, nil
}

type roiStrikeFixedDefinition struct {
	Registry                uint32
	MapBubble               int32
	Squad, Actor, Objective string
	SquadIndex              int
	Member                  uint32
	Selector, Attachment    int32
}

var (
	roiStrikeCaptain = roiStrikeFixedDefinition{roiStrikeBunker, 4, "sq_oath_midboss", "sq_oath_midboss__captain", "obj_bunker_inside", 38, 0x4dc4aacb, 3, 2}
	roiStrikeKovik   = roiStrikeFixedDefinition{roiStrikeSilos, 16, "sq_oath_boss", "sq_oath_boss__korvik", "obj_silo_boss", 71, 0xe24ce7ff, 1, 0}
	roiStrikeOgre    = roiStrikeFixedDefinition{roiStrikeSilos, 16, "sq_oath_boss_1", "sq_oath_boss_1__blind_ogre", "obj_silo_boss", 73, 0x7d60afe8, 9, 8}
)

func roiStrikeFixedActor(actor roiStrikeFixedDefinition, enabled, restart bool) ([]storySensorCommand, error) {
	scene, err := destinationPackageScene(roiStrikeCatalog, actor.MapBubble*8)
	if err != nil {
		return nil, err
	}
	members, err := missionSquadMembers(roiStrikeCatalog, scene, actor.Registry, actor.Squad)
	if err != nil {
		return nil, err
	}
	return missionSquadCommands(scene, missionSquadDefinition{
		Registry: actor.Registry, Name: actor.Squad, Objective: actor.Objective,
		Selector: actor.Selector, Attachment: actor.Attachment, Members: members,
		FixedActors: []missionFixedActorDefinition{{Name: actor.Actor, SquadIndex: actor.SquadIndex,
			MemberNameHash: actor.Member, State: ActorSensorState{Enabled: enabled}}},
	}, []int16{0}, restart)
}

func roiStrikeActorRoute(actor roiStrikeFixedDefinition, selector, attachment int32) []storySensorCommand {
	objective := int16(9)
	if actor.Registry == roiStrikeBunker {
		objective = 15
	}
	return []storySensorCommand{primarySensorCommand(actor.Registry, actor.Squad, 1,
		missionRoutedSquadState(SensorReference{actor.Registry, 3, objective}, selector, attachment, []int16{0}))}
}

func roiStrikeOgreInvulnerability(enabled bool) []storySensorCommand {
	filter := nullSensorReference()
	var predicates []ObjectFilterPredicate
	if enabled {
		filter = SensorReference{roiStrikeSilos, 33, 138}
		predicates = []ObjectFilterPredicate{ActorFilterPredicate{Actor: SensorReference{roiStrikeSilos, 2, 74}}}
	}
	return []storySensorCommand{
		primarySensorCommand(roiStrikeSilos, "filter_ogre", 33, ObjectFilterState{Predicates: predicates}),
		primarySensorCommand(roiStrikeSilos, "ogre_invul", 24, HolderSensorState{Filter: filter}),
	}
}
