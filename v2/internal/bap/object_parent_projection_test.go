package bap

import (
	"encoding/json"
	"testing"
)

func TestObjectParentProjectionRequiresCurrentRequestedReport(t *testing.T) {
	t.Parallel()
	const character uint64 = 0x2000000011f35ec8
	parent := StoryValue{Schema: 0x80800478, BoundEntity: &ObjectBoundEntitySenseState{
		HasParent: true, ParentCharacterKey: character,
	}}
	for _, trial := range []struct {
		name       string
		values     []StoryValue
		requested  bool
		generation int32
		present    bool
	}{
		{name: "exact parent", requested: true, values: []StoryValue{parent}, generation: 3, present: true},
		{name: "omitted parent", requested: true, generation: 3},
		{name: "unsolicited parent", values: []StoryValue{parent}, generation: 3},
		{name: "duplicate parent", requested: true, values: []StoryValue{parent, parent}, generation: 3},
		{name: "replaced object", requested: true, values: []StoryValue{parent}, generation: 2},
	} {
		t.Run(trial.name, func(t *testing.T) {
			authority := ObjectInitialState{Enabled: true, Generation: 3}
			if trial.requested {
				authority.Arguments = []ObjectInitialArgument{{ReportBoundEntity: true}}
			}
			record := StorySenseRecord{Sensor: StorySensorKey{1, 4, 2}, Sequence: 7,
				State: trial.generation, Enabled: true, Values: trial.values}
			_, event, _ := authoredStrikeSenseData(record, authority)
			_, present := event["parentCharacterKey"]
			if present != trial.present {
				t.Fatal("incorrect attachment report admission", event)
			}
			if !present {
				return
			}
			encoded, err := json.Marshal(event)
			if err != nil {
				t.Fatal(err)
			}
			var decoded map[string]any
			if err := json.Unmarshal(encoded, &decoded); err != nil {
				t.Fatal(err)
			}
			if decoded["parentCharacterKey"] != "2000000011f35ec8" || decoded["hasParent"] != true {
				t.Fatal("JSON projection lost the full parent identity", string(encoded))
			}
			if _, rawValues := decoded["values"]; rawValues {
				t.Fatal("raw numeric character keys reached the JavaScript event")
			}
		})
	}
}

func TestAttachmentParentResolvesExactPublishedFireteamSlot(t *testing.T) {
	t.Parallel()
	const registry uint32 = 0x4786c0e0
	const selected uint64 = 0x2000000011f35ec8
	const teammate uint64 = selected + 1
	core := &selectedAccountCore{Admission: &ActivityAdmissionLayout{
		Registry: registry, FirstPlayer: 5, PlayerSlots: 16,
	}, MissionAuthority: map[StorySensorKey]missionSensorState{
		{registry, 12, 5}: missionPlayerState{initialPlayerSensorState(selected)},
		{registry, 12, 6}: missionPlayerState{initialPlayerSensorState(teammate)},
		{registry, 12, 7}: missionPlayerState{initialPlayerSensorState(0)},
	}}
	players := authoredStrikePlayerReferences(core)
	if len(players) != 2 || players[selected] != (SensorReference{registry, 12, 5}) ||
		players[teammate] != (SensorReference{registry, 12, 6}) {
		t.Fatal("full keys were rounded or another participant was excluded", players)
	}
	core.MissionAuthority[StorySensorKey{registry, 12, 8}] = missionPlayerState{initialPlayerSensorState(teammate)}
	core.MissionAuthority[StorySensorKey{registry, 12, 30}] = missionPlayerState{initialPlayerSensorState(selected + 2)}
	core.MissionAuthority[StorySensorKey{registry + 1, 12, 5}] = missionPlayerState{initialPlayerSensorState(selected + 3)}
	players = authoredStrikePlayerReferences(core)
	if len(players) != 1 || players[selected] != (SensorReference{registry, 12, 5}) {
		t.Fatal("duplicate or foreign player controller admitted an attachment target", players)
	}
}
