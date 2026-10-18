package bap

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestVenusMarsPresentationUsesInstalledControllersThroughActivityEffects(t *testing.T) {
	blob, err := os.ReadFile("testdata/venus-mars-presentation-source.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		NormalNodes map[string]int16 `json:"normal_nodes"`
		Controllers []struct {
			Catalog      string
			Registry     string
			Family       int
			Index        int
			Name         string
			AuthSchema   string  `json:"auth_schema"`
			SceneIndices []int32 `json:"scene_indices"`
			Global       bool    `json:"global_placement"`
			Definitions  []struct {
				ConfigSHA string `json:"config_sha256"`
				Sequence  struct {
					Resource string `json:"resource_tag"`
				} `json:"sequence"`
			}
		}
	}
	if err := json.Unmarshal(blob, &fixture); err != nil {
		t.Fatal(err)
	}
	specs := map[string]authoredStrikeSpec{
		"a-strangers-call": aStrangersCallSpec(), "ishtar-collective": ishtarCollectiveSpec(),
		"the-archive": theArchiveSpec(), "scourge-of-winter": scourgeOfWinterSpec(),
		"eye-of-a-gate-lord": eyeGateLordSpec(), "exclusion-zone": exclusionZoneSpec(),
		"buried-city": buriedCitySpec(), "gardens-spire": gardensSpireSpec(),
		"rising-tide": risingTideSpec(), "black-garden": blackGardenSpec(),
		"a-kell-rising": aKellRisingSpec(), "the-silent-fang": silentFangSpec(),
		"ruling-house": rulingHouseSpec(), "wolves-gambit": wolvesGambitSpec(),
		"queens-ransom": queensRansomSpec(),
	}
	definitions := map[string]activityDefinition{}
	selections := map[string]DirectorSelection{}
	for selection, definition := range activityDefinitions {
		if node, ok := fixture.NormalNodes[definition.Catalog]; ok && definition.Global.ActivityIndex == node {
			definitions[definition.Catalog] = definition
			selections[definition.Catalog] = selection
		}
	}
	covered := map[string]bool{}
	qualified := map[string]bool{}
	for _, source := range fixture.Controllers {
		qualified[source.Registry+"/"+source.Name] = true
		t.Run(source.Catalog+"/"+source.Name, func(t *testing.T) {
			if source.Family != 5 || source.AuthSchema != "808029a1" || !source.Global ||
				len(source.SceneIndices) == 0 || len(source.Definitions) == 0 {
				t.Fatal("source fixture lost its typed global controller binding")
			}
			for _, definition := range source.Definitions {
				if len(definition.ConfigSHA) != 64 || definition.Sequence.Resource == "ffffffff" || definition.Sequence.Resource == "" {
					t.Fatal("null or unqualified sequence target admitted")
				}
			}
			registry, err := strconv.ParseUint(source.Registry, 16, 32)
			if err != nil {
				t.Fatal(err)
			}
			commands, err := specs[source.Catalog].Effects(game.Command{Type: "encounter.activate", Objective: "presentation/" + source.Name}, nil)
			if err != nil || len(commands) != 1 {
				t.Fatal("ordinary activity effect did not resolve cue", err)
			}
			command := commands[0]
			state, ok := command.State.(SequenceSensorState)
			if command.Role != 1 || command.Registry != uint32(registry) || command.Name != source.Name ||
				command.Family != 5 || command.Restart || !ok || state.Marker != 0 || state.Source != nullSensorReference() {
				t.Fatal("activity effect changed installed identity or native sequence semantics", command)
			}
			key, err := command.sensorKey(source.Catalog)
			if err != nil || key.Index != source.Index {
				t.Fatal("serving catalog differs from independent source index", key, err)
			}
			for _, index := range source.SceneIndices {
				scene, err := destinationPackageScene(source.Catalog, index)
				if err != nil {
					t.Fatal(err)
				}
				found := false
				for _, sensor := range scene.Sensors {
					if sensor.Key == source.Registry && sensor.Variant == 5 && sensor.Index == source.Index && sensor.Name == source.Name {
						found = true
					}
				}
				if !found {
					t.Fatal("cue missing from its independently declared scene", index)
				}
				definition, registered := definitions[source.Catalog]
				if !registered || definition.Mission == nil || definition.Mission.InitializeScene == nil {
					t.Fatal("normal registered activity lacks its serving initializer")
				}
				core := &selectedAccountCore{Catalog: source.Catalog, Selection: selections[source.Catalog], Role: SelectedAccountPrimaryStream}
				if err := definition.Mission.InitializeScene(core, scene); err != nil {
					t.Fatal("cold serving constructor refused source scene", index, err)
				}
				initial, ok := core.MissionAuthority[key].(SequenceSensorState)
				if !ok || initial.Marker != SequenceStoppedMarker || initial.StartTick != -1 || initial.Source != nullSensorReference() {
					t.Fatal("cold cue did not receive explicit native stopped authority", index, core.MissionAuthority[key])
				}
				playing := SequenceSensorState{Marker: 0, StartTick: 123, Source: nullSensorReference()}
				core.MissionAuthority[key] = playing
				if err := definition.Mission.InitializeScene(core, scene); err != nil {
					t.Fatal("ordinary scene refresh refused", err)
				}
				if retained, ok := core.MissionAuthority[key].(SequenceSensorState); !ok || retained.Marker != playing.Marker || retained.StartTick != playing.StartTick {
					t.Fatal("constructor reset already playing narrative", core.MissionAuthority[key])
				}
			}
			covered[source.Catalog] = true
		})
	}
	for registry, names := range venusMarsPresentationSources {
		for _, name := range names {
			if !qualified[fmt.Sprintf("%08x/%s", registry, name)] {
				t.Fatal("runtime cue lacks independent source qualification", registry, name)
			}
		}
	}
	if len(covered) != len(specs) {
		t.Fatal("source fixture failed to cover every assigned activity", len(covered))
	}
	if _, handled, err := venusMarsPresentationCommands(0x532e5a33, game.Command{Type: "encounter.activate", Objective: "presentation/tank_dialog"}); !handled || err == nil {
		t.Fatal("Queen's Ransom borrowed A Kell Rising's controller name")
	}
	if _, handled, err := venusMarsPresentationCommands(0xe44359c7, game.Command{Type: "encounter.activate", Objective: "presentation/seq_dialog_lowergarden_outro"}); !handled || err == nil {
		t.Fatal("unsupported post-movie Mars return line was reintroduced")
	}
}

func TestVenusMarsPresentationConstructorDoesNotAdoptMovieOrMissingSources(t *testing.T) {
	initialize := venusMarsPresentationInitializer(0x529d4bdc, func(packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
		return nil, nil, nil
	})
	if _, commands, err := initialize(packageSceneDefinition{StateIndex: 1}); err != nil || len(commands) != 0 {
		t.Fatal("playable narrative constructors entered a movie subscene", commands, err)
	}
	if _, _, err := initialize(packageSceneDefinition{StateIndex: 0}); err == nil {
		t.Fatal("missing declared controller was silently accepted")
	}
}
