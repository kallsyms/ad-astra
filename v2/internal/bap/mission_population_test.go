package bap

import "testing"

func TestMissionPopulationSeparatesFixedActorsFromDynamicDemand(t *testing.T) {
	t.Parallel()
	scene := packageSceneDefinition{StateHash: "population-test", Sensors: []SensorInitialDefinition{
		{Key: "00000001", Name: "squad", Variant: 1, Index: 4},
		{Key: "00000001", Name: "boss", Variant: 2, Index: 5},
		{Key: "00000001", Name: "objective", Variant: 3, Index: 3},
	}}
	definition := missionSquadDefinition{Registry: 1, Name: "squad", Objective: "objective", Selector: 2, Attachment: 1,
		Members: []publicSquadMember{
			{NameHash: "00000002", Alternatives: [3][]string{{"80d4d5ed"}}},
			{NameHash: "00000003", Alternatives: [3][]string{{"80d5f981"}}},
		},
		FixedActors: []missionFixedActorDefinition{{Name: "boss", SquadIndex: 4, MemberNameHash: 2, State: ActorSensorState{Enabled: true}}},
	}
	counts := []int16{0, 3}
	commands, err := missionSquadCommands(scene, definition, counts, true)
	if err != nil || len(commands) != 2 {
		t.Fatal(commands, err)
	}
	counts[1] = 0
	state := commands[0].State.(SquadSensorState)
	if (*state.DesiredMemberCounts)[0] != 0 || (*state.DesiredMemberCounts)[1] != 3 || !commands[1].State.(ActorSensorState).Enabled {
		t.Fatal("fixed and dynamic actor ownership was lost or later caller edits changed the command")
	}
	for _, test := range []struct {
		name   string
		change func(*missionSquadDefinition) []int16
	}{
		{"duplicate boss", func(*missionSquadDefinition) []int16 { return []int16{1, 3} }},
		{"foreign squad", func(d *missionSquadDefinition) []int16 { d.FixedActors[0].SquadIndex = 7; return []int16{0, 3} }},
		{"unknown member", func(d *missionSquadDefinition) []int16 { d.FixedActors[0].MemberNameHash = 99; return []int16{0, 3} }},
		{"missing category", func(*missionSquadDefinition) []int16 { return []int16{0} }},
		{"unsupported tier", func(d *missionSquadDefinition) []int16 { d.CandidateSet = 1; return []int16{0, 3} }},
		{"missing objective", func(d *missionSquadDefinition) []int16 { d.Objective = "foreign"; return []int16{0, 3} }},
	} {
		t.Run(test.name, func(t *testing.T) {
			invalid := definition
			invalid.FixedActors = append([]missionFixedActorDefinition(nil), definition.FixedActors...)
			counts := test.change(&invalid)
			if commands, err := missionSquadCommands(scene, invalid, counts, true); err == nil || len(commands) != 0 {
				t.Fatal("invalid population produced a partial command set", commands, err)
			}
		})
	}
}
