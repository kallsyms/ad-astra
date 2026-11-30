package bap

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

func dreadnaughtFixture(t *testing.T) comingWarSourceFixture {
	t.Helper()
	raw, err := os.ReadFile("testdata/the-dreadnaught-source-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture comingWarSourceFixture
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	return fixture
}

func TestTheDreadnaughtDefinitionMatchesInstalledChecksumsAndOrderedDeclarations(t *testing.T) {
	fixture := dreadnaughtFixture(t)
	for _, source := range []struct{ path, hash string }{
		{"content/the-dreadnaught_sensor_catalog.json", fixture.CatalogSHA},
		{"content/the-dreadnaught_mission_candidates.json", fixture.CandidatesSHA},
	} {
		raw, err := readDiskContentJSON(source.path)
		if err != nil {
			t.Fatal(err)
		}
		hash := sha256.Sum256(raw)
		if hex.EncodeToString(hash[:]) != source.hash {
			t.Fatal("runtime content differs from the frozen source export", source.path)
		}
	}
	definition := theDreadnaughtDefinition()
	header := fixture.span(t, "8127000c", 0)
	if definition.Global.PrimaryChecksum != binary.BigEndian.Uint32(header[8:12]) ||
		definition.Global.WorldChecksum != binary.BigEndian.Uint32(header[12:16]) ||
		definition.Global.ActivityIndex != 272 || definition.Global.ActivityIdentifier != "mission_touchdown" ||
		definition.MissionLevel != 28 || theDreadnaughtSelection.ActivityHash != 0xbe2a2b4d ||
		theDreadnaughtSelection.ActivityType != directorActivityTypeStory || !reflect.DeepEqual(definition.Global.DisabledBubbles, []int{7}) {
		t.Fatal("normal activity identity or authored bubble set was substituted")
	}
	variables := definition.Global.InitialVariables
	if len(variables) != 4 {
		t.Fatal("expected the explicit reconstructed objective pair plus two installed real declarations")
	}
	for index, tag := range []string{"80a5ea33", "80a5ea2b"} {
		raw := fixture.span(t, tag, 0)
		variable := variables[index+2]
		if binary.BigEndian.Uint32(raw[36:40]) != 0x808008cc || variable.Key != binary.BigEndian.Uint32(raw[40:44]) ||
			variable.Value.Schema != activityVariableReal ||
			variable.Value.Real != []float32{2, -4}[index] {
			t.Fatal("base and declared overlay conversion/order differ from the complete installed lists")
		}
	}
}

func TestTheDreadnaughtCoreBindingsKeepScanDeviceAndTurretRolesSeparate(t *testing.T) {
	fixture := dreadnaughtFixture(t)
	scenes, err := theDreadnaughtSpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	for index, tags := range []struct{ shell, scan, device string }{
		{"812703fc", "8127036c", "81270370"}, {"812703fe", "8127036d", "81270371"}, {"812703ff", "8127036e", "81270372"},
	} {
		shell := fixture.span(t, tags.shell, 820)
		placement := fixture.span(t, tags.shell, 960)
		scan := fixture.span(t, tags.scan, 424)
		device := fixture.span(t, tags.device, 448)
		if binary.BigEndian.Uint32(shell[52:56]) != EmptyDefinitionHash || binary.BigEndian.Uint32(placement[:4]) != 0x812703fd ||
			!reflect.DeepEqual(placement[112:120], scan[72:80]) || !reflect.DeepEqual(placement[112:120], device[72:80]) {
			t.Fatal("core shell, scan and physical motion GUID do not share the exact installed placement")
		}
		binding := scenes[72].bindings[StorySensorKey{theDreadnaughtMission, 4, 10 + index}]
		if binding.ID != theDreadnaughtCoreNames[index] || binding.ObjectToken != 0 ||
			binding.ObjectDestructionReport {
			t.Fatal("empty-token shell acquired a destruction-report alias", binding)
		}
	}
	actor := fixture.span(t, "8127022a", 2660)
	binding := scenes[8].bindings[StorySensorKey{theDreadnaughtHull, 2, 8}]
	if binding.ID != "goliath" || binding.MemberNameHash != binary.BigEndian.Uint32(actor[52:56]) || !binding.RequireDeathWitness {
		t.Fatal("Goliath does not bind its exact fixed pilot with native death proof")
	}
	for _, offset := range []int{276, 532, 788} {
		identity := fixture.span(t, "81270239", offset)
		if binding.CombatantHash != binary.BigEndian.Uint32(identity[16:20]) || binding.CombatantHash != 0x8e0b7325 {
			t.Fatal("Goliath combatant was taken from another initializer field")
		}
	}
	beacon := fixture.span(t, "81270253", 820)
	if binary.BigEndian.Uint32(beacon[52:56]) != theDreadnaughtBeacon ||
		scenes[8].bindings[StorySensorKey{theDreadnaughtMission, 4, 48}].InteractionToken != theDreadnaughtBeacon {
		t.Fatal("beacon interaction substituted a controller index for its source token")
	}
}

func TestTheDreadnaughtAllPrivateScenesConstructWithoutServingTokenCommands(t *testing.T) {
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
