package bap

import (
	"reflect"
	"testing"
)

func TestTheDreadnaughtAllPrivateScenesConstructWithoutServingTokenCommands(t *testing.T) {
	t.Parallel()
	definition := theDreadnaughtDefinition()
	if definition.WorldCatalog != "" || !definition.PrimaryHostsPrivateAreas || !definition.PrimaryHostsPrivateGlobals {
		t.Fatal("private mission installed a public-world constructor")
	}
	for mapID := int32(0); mapID < 20; mapID++ {
		if mapID == 7 {
			continue
		}
		indexes := []int32{mapID * 8}
		if mapID == 16 {
			indexes = append(indexes, mapID*8+1)
		}
		for _, index := range indexes {
			scene, err := destinationPackageScene(definition.Catalog, index)
			if err != nil {
				t.Fatal(err)
			}
			if scene.Public == nil || *scene.Public {
				t.Fatal("authored private scene became public", index)
			}
			core := &selectedAccountCore{Catalog: definition.Catalog, Selection: theDreadnaughtSelection,
				Definition: definition.Global, Role: SelectedAccountPrimaryStream}
			if err := definition.Adapter.InitializeScene(core, scene); err != nil {
				t.Fatalf("cold scene%d: %v", index, err)
			}
			if index == 8 {
				beacon := core.MissionAuthority[StorySensorKey{theDreadnaughtMission, 4, 48}].(ObjectInitialState)
				if beacon.Enabled || len(core.currentMissionPlayer(core.primaryPlayerSensorKey()).ObjectTokens) != 0 {
					t.Fatal("cold Hull constructor armed an unearned beacon")
				}
			}
		}
	}
	core := &selectedAccountCore{Catalog: definition.Catalog, Definition: definition.Global}
	startup, err := newConfiguredDestinationStartup(core, *definition.Adapter.Startup)
	if err != nil || startup.Complete || startup.InitialLoadComplete || startup.Cinematic.Revision != cinematicInitialRevision ||
		startup.CinematicKey == nil || *startup.CinematicKey != (StorySensorKey{theDreadnaughtMission, 6, 0}) || startup.Playable.Index != 128 {
		t.Fatal("intro reconstruction bypassed the pending owned startup lifecycle", err)
	}
	if _, err := startup.records(true); err != nil {
		t.Fatal(err)
	}
}

func TestTheDreadnaughtServingCommandsUsePrimaryTokenAndPhysicalMotionChannel(t *testing.T) {
	t.Parallel()
	commands := theDreadnaughtBeaconCommands(true)
	if len(commands) != 3 || commands[2].Role != 1 || commands[2].Family != 12 ||
		commands[2].PlayerTokens == nil || !reflect.DeepEqual(*commands[2].PlayerTokens, []uint32{theDreadnaughtBeacon}) {
		t.Fatal("private beacon lacks the exact primary player token")
	}
	state := map[string]any{"scene": "cores", "phase": "cores", "scanRevision": float64(1),
		"coreScanned": map[string]any{"breech": true}, "coreDead": map[string]any{}}
	commands, err := theDreadnaughtPopulation("core-state", state)
	if err != nil {
		t.Fatal(err)
	}
	motions := 0
	for _, command := range commands {
		if _, err := command.sensorKey("the-dreadnaught"); err != nil {
			t.Fatal(err)
		}
		if command.Family == 4 {
			object := command.State.(ObjectInitialState)
			if !object.Enabled || len(object.Arguments) != 1 || !object.Arguments[0].ReportBoundEntity {
				t.Fatal("enabled core omits the requested native bound-entity getter")
			}
		}
		if command.Family == 22 {
			motions++
			if command.Name != "phase_touchdown_disable_core.breech_shell_device" ||
				!reflect.DeepEqual(command.DeviceTargets, []DeviceChannelTarget{{Channel: 0, Target: 1}}) {
				t.Fatal("unscanned core moved or object channel2 replaced physical channel0")
			}
		}
	}
	if motions != 1 {
		t.Fatal("scan did not project exactly its own shell motion candidate")
	}
	state["phase"] = "beacon"
	state["coreDead"] = map[string]any{"breech": true, "passage": true, "wall": true}
	if _, err := theDreadnaughtPopulation("core-state", state); err != nil {
		t.Fatal("last core withdrawal failed after the earned beacon transition", err)
	}
	if _, err := theDreadnaughtPopulation("cores", state); err == nil {
		t.Fatal("completed cores reallocated their combat population")
	}
	if _, err := theDreadnaughtPopulation("tank", state); err == nil {
		t.Fatal("three core deaths alone armed the Hull tank")
	}
}

func TestTheDreadnaughtCheckpointRetryRetainsScanAndRearmsFreshGeneration(t *testing.T) {
	t.Parallel()
	trial := newEarnedCheckpointTrial(t, theDreadnaughtDefinition(), theDreadnaughtSpec())
	trial.send("strike.scene.ready", map[string]any{"id": "cores"})
	trial.send("strike.ghost-link", map[string]any{"name": "scan:breech", "authorityRevision": 1,
		"restartRevision": 1, "scanning": false, "normalizedProgress": 1})
	trial.death()
	trial.resetRetry(72)
	state := trial.runtime.Snapshot().State
	if !theDreadnaughtCoreFlag(state, "coreScanned", "breech") || theDreadnaughtCoreFlag(state, "coreDead", "breech") ||
		len(state["coreLive"].(map[string]any)) != 0 || state["scanRevision"] != float64(2) {
		t.Fatal("normal checkpoint lost the scan or imported a bound core death", state)
	}
	if _, err := theDreadnaughtPopulation("cores", state); err != nil {
		t.Fatal(err)
	}
}
