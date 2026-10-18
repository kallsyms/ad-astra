package bap

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

func TestLastArrayLunarPopulationMatchesIndependentPrivateSource(t *testing.T) {
	raw, err := os.ReadFile("testdata/last-array-lunar-population-source.json")
	if err != nil {
		t.Fatal(err)
	}
	var source struct {
		MapBubble     int32  `json:"map_bubble"`
		ResourceGroup int    `json:"resource_group"`
		StateHash     string `json:"state_hash"`
		Groups        []struct {
			Key     string              `json:"key"`
			Index   int                 `json:"index"`
			Name    string              `json:"name"`
			Members []publicSquadMember `json:"members"`
		} `json:"groups"`
		Areas []struct {
			Minimum [3]float64 `json:"minimum"`
			Maximum [3]float64 `json:"maximum"`
		} `json:"firing_areas"`
		AI []struct {
			Index int `json:"index"`
			AI    struct {
				Policies []struct {
					Row      int      `json:"row"`
					Selector int32    `json:"selector"`
					Areas    []string `json:"firing_area_sets"`
				} `json:"policies"`
			} `json:"ai"`
		} `json:"ai"`
		Sets []struct {
			Key string `json:"key"`
		} `json:"firing_area_sets"`
	}
	if err := json.Unmarshal(raw, &source); err != nil {
		t.Fatal(err)
	}
	if source.MapBubble != 8 || source.StateHash != "bb2a1cc3" || source.ResourceGroup != 2 || len(source.Groups) != 7 || len(source.Areas) != 3 {
		t.Fatal("independent source scope changed")
	}
	for _, area := range source.Areas {
		for axis := range 3 {
			if area.Minimum[axis] >= area.Maximum[axis] {
				t.Fatal("source AI area has no local extent", area)
			}
		}
	}
	scene, err := destinationPackageScene("last-array", 64)
	if err != nil {
		t.Fatal(err)
	}
	state := map[string]any{"scene": "lunar_upper", "ready": true, "lunarReleased": true}
	commands, err := lastArrayPopulationForState("lunar-skirmish", state)
	if err != nil || len(commands) != len(source.Groups) {
		t.Fatal("complete source skirmish projection", commands, err)
	}
	definition := lastArrayDefinition()
	core := &selectedAccountCore{Catalog: "last-array", Selection: lastArraySelection,
		Role: SelectedAccountPrimaryStream, Definition: definition.Global}
	if err := definition.Mission.InitializeScene(core, scene); err != nil {
		t.Fatal(err)
	}
	for _, group := range source.Groups {
		members, err := missionSquadMembers("last-array", scene, lastArrayUpper, group.Name)
		if err != nil || !reflect.DeepEqual(members, group.Members) {
			t.Fatal("installed normal alternatives differ from independent source", group.Name, err)
		}
		found := false
		for _, command := range commands {
			if command.Name != group.Name {
				continue
			}
			key, err := command.sensorKey("last-array")
			if err != nil || key.Index != group.Index || key.Variant != 1 || key.Key != lastArrayUpper {
				t.Fatal("private source controller identity changed", group.Name, err)
			}
			quota := command.State.(SquadSensorState)
			if quota.DesiredMemberCounts == nil || len(*quota.DesiredMemberCounts) != len(group.Members) {
				t.Fatal("normal demand differs from source category width", group.Name)
			}
			routeFound := false
			for _, objective := range source.AI {
				if quota.AIObjective == nil || int(quota.AIObjective.Index) != objective.Index ||
					quota.AIObjective.Registry != lastArrayUpper || quota.AIObjective.Family != 3 {
					continue
				}
				for _, policy := range objective.AI.Policies {
					if quota.Unknown68 == nil || quota.ObjectiveAttachment == nil ||
						*quota.Unknown68 != policy.Selector || int(*quota.ObjectiveAttachment) != policy.Row {
						continue
					}
					for _, area := range policy.Areas {
						for _, set := range source.Sets {
							routeFound = routeFound || set.Key == area
						}
					}
				}
			}
			if !routeFound {
				t.Fatal("new cohort route does not reach source-qualified local AI geometry", group.Name)
			}
			if _, _, err := core.applyMissionSensorCommand(key, command.State, command.Restart, 1); err != nil {
				t.Fatal("actual cold-scene projection refused", group.Name, err)
			}
			found = true
		}
		if !found {
			t.Fatal("independently authored controller omitted", group.Name)
		}
	}
	body, err := core.destinationSensorSnapshot(64, true)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := parseSensorInitializationRecords(body); err != nil {
		t.Fatal("actual native publication did not frame", err)
	}
}

func TestLastArrayLunarOptionalProjectionIsFiniteAndAdmissionScoped(t *testing.T) {
	for _, changes := range []map[string]any{
		{"scene": "skywatch"}, {"ready": false}, {"lunarReleased": false}, {"completed": true},
	} {
		state := map[string]any{"scene": "lunar_upper", "ready": true, "lunarReleased": true}
		for key, value := range changes {
			state[key] = value
		}
		commands, err := lastArrayPopulationForState("lunar-skirmish", state)
		if err != nil || len(commands) != 0 {
			t.Fatal("unearned optional projection", changes, commands, err)
		}
	}
	state := map[string]any{"scene": "lunar_upper", "ready": true, "lunarReleased": true,
		"optionalClears": map[string]any{"sq_hive_upper01": true}}
	commands, err := lastArrayPopulationForState("lunar-skirmish", state)
	if err != nil {
		t.Fatal(err)
	}
	for _, command := range commands {
		if command.Name == "sq_hive_upper01" && !reflect.DeepEqual(*command.State.(SquadSensorState).DesiredMemberCounts, []int16{0}) {
			t.Fatal("retained optional clear was replenished")
		}
	}
}
