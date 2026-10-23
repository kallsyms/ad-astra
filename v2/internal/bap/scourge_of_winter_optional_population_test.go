package bap

import (
	"encoding/json"
	"math"
	"os"
	"testing"
)

func TestScourgeOfWinterOptionalLowerRoomSourceBoundary(t *testing.T) {
	blob, err := os.ReadFile("testdata/scourge-of-winter-optional-lair-source.json")
	if err != nil {
		t.Fatal(err)
	}
	var raw archiveSourceFixture
	if err := json.Unmarshal(blob, &raw); err != nil {
		t.Fatal(err)
	}
	var source struct {
		Trigger struct {
			Config           string `json:"config_tag"`
			Offset           int    `json:"descriptor_offset"`
			ReferenceOffsets []int  `json:"reference_offsets"`
		} `json:"trigger"`
		Volume struct {
			Config           string `json:"config_tag"`
			Offset           int    `json:"offset"`
			Minimum, Maximum [3]float32
		} `json:"volume"`
	}
	if err := json.Unmarshal(blob, &source); err != nil {
		t.Fatal(err)
	}
	if raw.word(t, source.Trigger.Config, source.Trigger.Offset+36) != scourgeLair ||
		raw.word(t, source.Trigger.Config, source.Trigger.Offset+40) != 0x1d000016 || len(source.Trigger.ReferenceOffsets) != 1 {
		t.Fatal("optional entry does not own the installed lower-room trigger")
	}
	ref := source.Trigger.ReferenceOffsets[0]
	if raw.word(t, source.Trigger.Config, ref) != scourgeLair || raw.word(t, source.Trigger.Config, ref+4) != 0x3a00002c {
		t.Fatal("lower-room trigger lost its exact volume reference")
	}
	for axis := range 3 {
		minimum := math.Float32frombits(raw.word(t, source.Volume.Config, source.Volume.Offset+160+axis*4))
		maximum := math.Float32frombits(raw.word(t, source.Volume.Config, source.Volume.Offset+176+axis*4))
		if minimum != source.Volume.Minimum[axis] || maximum != source.Volume.Maximum[axis] || minimum >= maximum {
			t.Fatal("lower-room boundary disagrees with the raw authored 3D bounds")
		}
	}
	scenes, err := scourgeOfWinterSpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	binding := scenes[184].bindings[StorySensorKey{scourgeLair, 29, 22}]
	if binding.ID != "lair-bottom" || binding.sourceRole() != 1 {
		t.Fatal("optional trigger borrowed the mission registry or world reporter", binding)
	}
	// The pre-existing independently extracted full mission fixture supplies
	// category and AI-policy bytes; its generic population constraint test
	// also checks both newly selected groups against those original bytes.
	fixture := scourgeFixture(t)
	for _, group := range scourgeCohorts["lair-support"].Groups {
		found := false
		for _, squad := range fixture.Squads {
			if squad.Name == group.Name && squad.Key == "993ee7f8" {
				found = len(squad.SourceMembers) == 1 && len(group.Counts) == 1
			}
		}
		if !found {
			t.Fatal("optional support lacks one independently extracted source category", group.Name)
		}
	}
}

func TestScourgeOfWinterOptionalLairColdAdmissionPrerequisitesAndRetirement(t *testing.T) {
	definition := activityDefinitions[scourgeOfWinterSelection]
	core := &selectedAccountCore{Catalog: definition.Catalog, Selection: scourgeOfWinterSelection,
		Definition: definition.Global, Role: SelectedAccountPrimaryStream, PlayerCharacterKey: 0x2000000011f35ec8}
	body, err := core.destinationSensorSnapshot(184, true)
	if err != nil {
		t.Fatal("ordinary cold admission failed", err)
	}
	scourgeAssertRequiredPublication(t, []SelectedAccountResponse{{RowKind: SASensorAuthUpdate, Body: body}}, 184)
	if trigger, ok := core.MissionAuthority[StorySensorKey{scourgeLair, 29, 22}].(TriggerInitialState); !ok || trigger.Enabled {
		t.Fatal("cold admission armed an unearned lower-room trigger")
	}
	for _, state := range []map[string]any{
		{"scene": "lair", "phase": "loading"},
		{"scene": "lair", "phase": "kell-guard"},
		{"scene": "lair", "phase": "find-draksis", "lairSupportActive": true, "guardsCleared": true},
		{"scene": "lair", "phase": "kell-guard", "lairSupportActive": true, "completed": true},
	} {
		commands, err := scourgePopulation("lair-support", state)
		if err != nil {
			t.Fatal(err)
		}
		for _, command := range commands {
			if command.Family == 1 || command.Family == 2 {
				t.Fatal("optional population before prerequisite or after terminal", state)
			}
		}
	}
	state := map[string]any{"scene": "lair", "phase": "kell-guard", "lairSupportActive": true,
		"clearedGroups": map[string]any{"sq_den_ledge01": true}}
	commands, err := scourgePopulation("lair-support", state)
	if err != nil {
		t.Fatal(err)
	}
	missionPolicyRecords(t, core, commands)
	for index, want := range map[int]int16{5: 0, 14: 1} {
		value, ok := core.MissionAuthority[StorySensorKey{scourgeLair, 1, index}].(SquadSensorState)
		if !ok || value.DesiredMemberCounts == nil || len(*value.DesiredMemberCounts) != 1 || (*value.DesiredMemberCounts)[0] != want {
			t.Fatal("partial clear did not preserve finite source-owned demand", index, value)
		}
		if index == 5 && value.Generation != nil && *value.Generation != 0 ||
			index == 14 && (value.Generation == nil || *value.Generation == 0) {
			t.Fatal("cold retired group was allocated or live support omitted", index, value)
		}
	}
	if _, err := core.destinationSensorSnapshot(184, false); err != nil {
		t.Fatal("serving snapshot cannot serialize the added source routes", err)
	}
	commands, err = scourgePopulation("finished", map[string]any{"scene": "lair", "phase": "find-draksis", "guardsCleared": true})
	if err != nil {
		t.Fatal(err)
	}
	missionPolicyRecords(t, core, commands)
	for _, index := range []int{5, 14} {
		value := core.MissionAuthority[StorySensorKey{scourgeLair, 1, index}].(SquadSensorState)
		if value.DesiredMemberCounts == nil || (*value.DesiredMemberCounts)[0] != 0 {
			t.Fatal("earned Guard clear left optional old-scene demand active", index)
		}
	}
}
