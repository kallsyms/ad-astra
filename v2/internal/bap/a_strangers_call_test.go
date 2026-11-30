package bap

import (
	"encoding/binary"
	"encoding/hex"

	"reflect"

	"testing"
)

type strangerSourceFixture struct {
	RuntimeContent []struct {
		Path, SHA256 string
	} `json:"runtime_content"`
	Interactions []struct {
		Key, Config, Token string
		Index, Role        int
		DefinitionOffset   int `json:"definition_offset"`
	}
	AIObjectives []struct {
		Config   string
		Policies []struct {
			Row, Selector, Offset int
		}
	} `json:"ai_objectives"`
	Squads []struct {
		Key, Name, Definition string
		Index                 int
		Members               []struct {
			Offset    int
			NameHash  string `json:"name_hash"`
			Templates [][]struct {
				Offset int
				Tag    string
			}
		}
	}
	RawSpans []struct {
		Tag    string
		Offset int
		Raw    string `json:"raw_hex"`
	} `json:"raw_spans"`
}

func (fixture strangerSourceFixture) raw(t *testing.T, tag string, offset, size int) []byte {
	t.Helper()
	for _, span := range fixture.RawSpans {
		if span.Tag != tag {
			continue
		}
		blob, err := hex.DecodeString(span.Raw)
		if err != nil {
			t.Fatal(err)
		}
		start := offset - span.Offset
		if start >= 0 && start+size <= len(blob) {
			return blob[start : start+size]
		}
	}
	t.Fatalf("missing installed span %s+%x/%d", tag, offset, size)
	return nil
}

func (fixture strangerSourceFixture) word(t *testing.T, tag string, offset int) uint32 {
	t.Helper()
	return binary.BigEndian.Uint32(fixture.raw(t, tag, offset, 4))
}

func TestAStrangersCallColdSceneAndFirstCohortAdmission(t *testing.T) {
	t.Parallel()
	selection := DirectorSelection{0xcaa57e48, directorActivityTypeStory}
	definition := activityDefinitions[selection]
	for _, current := range []int32{161, 160, 64, 65} {
		scene, err := destinationPackageScene(definition.Catalog, current)
		if err != nil {
			t.Fatal(err)
		}
		core := &selectedAccountCore{Catalog: definition.Catalog, Selection: selection, Role: SelectedAccountPrimaryStream, Definition: definition.Global}
		if err := definition.Adapter.InitializeScene(core, scene); err != nil {
			t.Fatal("cold initialization", current, err)
		}
		for key, authority := range core.MissionAuthority {
			if key.Variant == 1 || key.Variant == 2 {
				t.Fatal("scene construction admitted combatants before the policy", key, authority)
			}
		}
		if current != 64 {
			continue
		}
		confluxKey := StorySensorKey{strangerAcademy, 4, 47}
		if state, ok := core.MissionAuthority[confluxKey].(ObjectInitialState); !ok || state.Enabled {
			t.Fatal("cold Academy enabled a scan before earned scene admission", core.MissionAuthority[confluxKey])
		}
		commands, err := aStrangersCallPopulation("entry_clear")
		if err != nil {
			t.Fatal(err)
		}
		missionPolicyRecords(t, core, commands)
		for key := range core.MissionAuthority {
			if key.Variant == 1 || key.Variant == 2 {
				t.Fatal("legacy entry effect reintroduced the disproved pre-scan cohort", key)
			}
		}
		commands, err = aStrangersCallPopulation("wave_1")
		if err != nil {
			t.Fatal(err)
		}
		missionPolicyRecords(t, core, commands)
		key := StorySensorKey{strangerAcademy, 1, 9}
		retained := core.MissionAuthority[key]
		state := retained.(SquadSensorState)
		if state.Generation == nil || *state.Generation != 1 || state.DesiredMemberCounts == nil || (*state.DesiredMemberCounts)[0] != 4 {
			t.Fatal("first post-scan cohort lacks finite current-life demand", state)
		}
		if err := definition.Adapter.InitializeScene(core, scene); err != nil || !reflect.DeepEqual(retained, core.MissionAuthority[key]) {
			t.Fatal("ordinary scene refresh reset the admitted cohort", err)
		}
	}
	for _, effect := range []string{"sensor_1", "sensor_2", "academy", "entry_clear", "conflux", "wave_1", "wave_2", "wave_3", "finished"} {
		commands, err := aStrangersCallPopulation(effect)
		if err != nil {
			t.Fatal(effect, err)
		}
		core := &selectedAccountCore{Catalog: "a-strangers-call"}
		missionPolicyRecords(t, core, commands)
	}
}

func TestAStrangersCallObjectivesAndAcademyCheckpointProjection(t *testing.T) {
	t.Parallel()
	for _, objective := range []string{"sensor_1", "sensor_2", "academy", "entry_clear", "conflux", "defense"} {
		commands, err := aStrangersCallObjective(objective)
		if err != nil {
			t.Fatal(err)
		}
		missionPolicyRecords(t, &selectedAccountCore{Catalog: "a-strangers-call"}, commands)
		active := 0
		for _, command := range commands {
			if state, ok := command.State.(PlayerObjectiveState); ok && state.Phase == 3 {
				active++
				if state.Waypoints == nil {
					t.Fatal("active objective lost its authored presentation target", objective)
				}
			}
		}
		if active != 1 {
			t.Fatal("phase exposed multiple active objectives", objective, active)
		}
	}
	policy := aStrangersCallDefinitionFor(181, 10).Checkpoints
	if policy.supports("coast", "sensor_1") || policy.supports("academy", "conflux") ||
		policy.supports("academy", "entry_clear") || !policy.supports("academy", "defense") {
		t.Fatal("checkpoint bypasses a required interaction or omits an active combat phase")
	}
	if _, err := policy.Generate("academy"); err != nil {
		t.Fatal("Academy checkpoint cannot serialize its normal load/lifetime", err)
	}
}
