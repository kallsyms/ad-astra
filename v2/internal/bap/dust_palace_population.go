package bap

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Native objective rows select authored firing areas. Population counts and
// grouping reconstruct normal-mode policy; candidate lists are alternatives.
var dustPalaceEncounters = map[string]missionEncounter{
	"palace-entrance": {0, dustPalaceAtrium, "obj_office_cabal01", []missionEncounterGroup{
		{"sq_office_cabal01", 2, 0, []int16{3, 1, 1}},
		{"sq_office_cabal02", 3, 1, []int16{3, 1, 1}},
	}},
	"defense-1": {0, dustPalaceAtrium, "obj_office_cabal02", []missionEncounterGroup{
		{"sq_gate01_cabal01a", 2, 0, []int16{4, 1}}, {"sq_gate01_cabal01b", 3, 1, []int16{4}},
		{"sq_gate01_cabal02", 4, 2, []int16{3, 1}},
		{"sq_gate01_cabal03a", 5, 3, []int16{3, 2}}, {"sq_gate01_cabal03b", 6, 4, []int16{2}},
		{"sq_gate01_miniboss", 7, 5, []int16{1}},
	}},
	"clear-atrium": {0, dustPalaceAtrium, "obj_atrium_cabal01", []missionEncounterGroup{
		{"sq_atriumlower_cabal01a", 2, 0, []int16{4}}, {"sq_atriumlower_cabal01b", 2, 0, []int16{3, 1}},
		{"sq_atriumlower_cabal02a", 3, 1, []int16{4}}, {"sq_atriumlower_cabal02b", 3, 1, []int16{1}},
		{"sq_atriumupper_cabal01", 4, 2, []int16{3, 2}}, {"sq_atriumupper_cabal02", 5, 3, []int16{3, 2}},
	}},
	"defense-2": {0, dustPalaceAtrium, "obj_atrium_cabal02", []missionEncounterGroup{
		{"sq_gate02_cabal01", 2, 0, []int16{3, 1}},
		{"sq_gate02_cabal02a", 3, 1, []int16{3, 1}}, {"sq_gate02_cabal02b", 4, 2, []int16{4}},
		{"sq_gate02_cabal03", 5, 3, []int16{2, 3}}, {"sq_gate02_cabal04", 6, 4, []int16{3, 2}},
		{"sq_gate02_miniboss", 7, 5, []int16{1}},
	}},
	"clear-overwatch": {17, dustPalaceOverwatch, "obj_foyer_cabal01", []missionEncounterGroup{
		{"sq_foyer_psion01", 2, 0, []int16{3, 2}}, {"sq_foyer_psion02", 3, 1, []int16{3}},
		{"sq_foyer_cabal03", 5, 2, []int16{1, 3}}, {"sq_foyer_cabal04", 6, 3, []int16{1, 3}},
		{"sq_foyer_cabal05", 7, 4, []int16{1}},
	}},
	"defense-3": {17, dustPalaceOverwatch, "obj_foyer_cabal02", []missionEncounterGroup{
		{"sq_gate03_cabal01", 2, 0, []int16{3, 1}}, {"sq_gate03_cabal02", 3, 1, []int16{3, 1}},
		{"sq_gate03_psion03", 5, 2, []int16{1, 3}}, {"sq_gate03_psion04", 6, 3, []int16{3, 1}},
		{"sq_gate03_miniboss", 7, 4, []int16{1}},
	}},
	"clear-cortex": {5, dustPalaceCortex, "obj_courtyard_cabal01", []missionEncounterGroup{
		{"sq_courtyard_cabal01a", 1, 0, []int16{4}},
		{"sq_courtyard_cabal01b", 1, 0, []int16{1, 2}},
		{"sq_courtyard_cabal02", 1, 0, []int16{2, 2, 3}},
	}},
	"flayers": {5, dustPalaceCortex, "obj_courtyard_cabal02", []missionEncounterGroup{
		{"sq_gate04_boss01", 12, 8, []int16{1, 3}}, {"sq_gate04_boss02", 13, 9, []int16{1, 2, 3}},
	}},
	"flayer-reinforcements-1": {5, dustPalaceCortex, "obj_courtyard_cabal02", []missionEncounterGroup{
		{"sq_reinf_cabal01", 10, 6, []int16{1, 3, 1}}, {"sq_reinf_cabal02", 10, 6, []int16{1, 3}},
	}},
	"flayer-reinforcements-2": {5, dustPalaceCortex, "obj_courtyard_cabal02", []missionEncounterGroup{
		{"sq_reinf_cabal03", 10, 6, []int16{1, 3}}, {"sq_reinf_cabal04", 10, 6, []int16{1, 3}},
	}},
}

type dustPalaceFlayer struct {
	ID, Squad, Actor     string
	SquadIndex           int
	Member, Combatant    uint32
	Selector, Attachment int32
}

// Candidate80801348 identities are independent of the named fixed members.
var dustPalaceFlayers = []dustPalaceFlayer{
	{"arc-flayer", "sq_gate04_flayer1", "sq_gate04_flayer1__arc_flayer", 22, 0x351ff17b, 0x11a5959f, 7, 3},
	{"solar-flayer", "sq_gate04_flayer2", "sq_gate04_flayer2__thermal_flayer", 24, 0x74972524, 0x11a5959e, 8, 4},
	{"void-flayer", "sq_gate04_flayer3", "sq_gate04_flayer3__void_flayer", 26, 0xf4342b1b, 0x11a5959d, 9, 5},
}

func dustPalaceBosses() ([]storySensorCommand, error) {
	return ordinaryDustPalacePolicy().bosses()
}

func (policy dustPalacePolicy) bosses() ([]storySensorCommand, error) {
	scene, err := destinationPackageScene(policy.Catalog, 40)
	if err != nil {
		return nil, err
	}
	var commands []storySensorCommand
	for _, boss := range policy.Flayers {
		members, err := missionSquadMembers(policy.Catalog, scene, policy.Cortex, boss.Squad)
		if err != nil {
			return nil, err
		}
		batch, err := missionSquadCommands(scene, missionSquadDefinition{
			Registry: policy.Cortex, Name: boss.Squad, Objective: "obj_courtyard_cabal02",
			Selector: boss.Selector, Attachment: boss.Attachment, Members: members,
			FixedActors: []missionFixedActorDefinition{{Name: boss.Actor, SquadIndex: boss.SquadIndex,
				MemberNameHash: boss.Member, State: ActorSensorState{Enabled: true}}},
		}, []int16{0}, true)
		if err != nil {
			return nil, err
		}
		commands = append(commands, batch...)
	}
	return commands, nil
}

func (policy dustPalacePolicy) retire(mapBubble int32) ([]storySensorCommand, error) {
	var commands []storySensorCommand
	for _, name := range slices.Sorted(maps.Keys(policy.Encounters)) {
		encounter := policy.Encounters[name]
		if encounter.MapBubble != mapBubble {
			continue
		}
		batch, err := missionEncounterCommands(policy.Catalog, encounter, true)
		if err != nil {
			return nil, err
		}
		commands = append(commands, batch...)
	}
	for _, effect := range slices.Sorted(maps.Keys(policy.Objects)) {
		for _, object := range policy.Objects[effect] {
			if object.MapBubble == mapBubble {
				commands = append(commands, policy.objectCommands(object, false)...)
			}
		}
	}
	if mapBubble == 5 {
		for _, boss := range policy.Flayers {
			commands = append(commands, storySensorCommand{Role: 1, Registry: policy.Cortex,
				Name: boss.Actor, Family: 2, State: ActorSensorState{Enabled: false}})
		}
	}
	return commands, nil
}

func (policy dustPalacePolicy) population(name string) ([]storySensorCommand, error) {
	encounter, ok := policy.Encounters[name]
	if !ok {
		return nil, fmt.Errorf("unknown Dust Palace population %q", name)
	}
	var commands []storySensorCommand
	stage := strings.TrimPrefix(name, "vex-")
	if stage == "palace-entrance" || stage == "clear-overwatch" || stage == "clear-cortex" {
		batch, err := policy.retire(encounter.MapBubble)
		if err != nil {
			return nil, err
		}
		commands = append(commands, batch...)
	}
	batch, err := missionEncounterCommands(policy.Catalog, encounter, false)
	return append(commands, batch...), err
}
