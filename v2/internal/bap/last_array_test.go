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

type lastArraySourceFixture struct {
	RuntimeContent []struct{ Path, SHA256 string } `json:"runtime_content"`
	Source         []struct {
		Tag, Class, SHA256 string
		Size               int
		Raw                string `json:"raw_hex"`
	} `json:"source"`
	Controllers []struct {
		Key, Name        string
		Config           string `json:"config_tag"`
		Variant, Index   int
		DescriptorOffset int `json:"descriptor_offset"`
		AI               struct{ Policies []struct{ Row, Selector int } }
	} `json:"controllers"`
}

func lastArrayFixture(t *testing.T) lastArraySourceFixture {
	t.Helper()
	blob, err := os.ReadFile("testdata/last-array-source-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture lastArraySourceFixture
	if err := json.Unmarshal(blob, &fixture); err != nil {
		t.Fatal(err)
	}
	return fixture
}

func (fixture lastArraySourceFixture) raw(t *testing.T, tag string) []byte {
	t.Helper()
	for _, source := range fixture.Source {
		if source.Tag != tag {
			continue
		}
		blob, err := hex.DecodeString(source.Raw)
		if err != nil {
			t.Fatal(err)
		}
		hash := sha256.Sum256(blob)
		if len(blob) != source.Size || hex.EncodeToString(hash[:]) != source.SHA256 {
			t.Fatal("retained installed source hash differs", tag)
		}
		return blob
	}
	t.Fatal("missing installed source", tag)
	return nil
}

func lastArrayRawWord(t *testing.T, blob []byte, offset int) uint32 {
	t.Helper()
	if offset < 0 || offset+4 > len(blob) {
		t.Fatal("source word outside resource", offset)
	}
	return binary.BigEndian.Uint32(blob[offset:])
}

func TestLastArrayInstalledIdentityScopeAndNoLootSense(t *testing.T) {
	fixture := lastArrayFixture(t)
	for _, content := range fixture.RuntimeContent {
		blob, err := readDiskContentJSON(content.Path)
		if err != nil {
			t.Fatal(err)
		}
		hash := sha256.Sum256(blob)
		if hex.EncodeToString(hash[:]) != content.SHA256 {
			t.Fatal("runtime content drift", content.Path)
		}
	}
	definition := activityDefinitions[lastArraySelection]
	scenario := fixture.raw(t, "80cb8089")
	if definition.Kind != "last-array" || definition.Adapter == nil || definition.Global.ActivityIndex != 169 || definition.MissionLevel != 6 ||
		definition.Global.ActivityIdentifier != "act_cosmo_m4_dome_c" ||
		definition.Global.PrimaryChecksum != lastArrayRawWord(t, scenario, 8) ||
		definition.Global.WorldChecksum != lastArrayRawWord(t, scenario, 12) ||
		!definition.PrimaryHostsPrivateGlobals || !definition.PrimaryHostsPrivateAreas {
		t.Fatal("normal169 lost its installed scenario or private resource scope")
	}
	scenes, err := loadPackageScenes()
	if err != nil {
		t.Fatal(err)
	}
	for _, scene := range scenes["last-array"] {
		for _, sensor := range scene.Sensors {
			for _, group := range sensor.ResourceGroups {
				if group == 1 {
					t.Fatal("auxiliary population imported into primary", sensor)
				}
			}
		}
	}
	resolved, err := lastArraySpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	for _, scene := range resolved {
		for _, binding := range scene.bindings {
			if binding.Family == 2 {
				qualified := false
				for _, actor := range lastArrayFixedActors {
					qualified = qualified || binding.ID == actor.ID && binding.Registry == lastArrayRoom && binding.Name == actor.Name && binding.CombatantHash == actor.Combatant && binding.RequireDeathWitness
				}
				if !qualified {
					t.Fatal("unqualified fixed-actor binding became individual kill credit", binding)
				}
			}
		}
	}
	scene, err := destinationPackageScene("last-array", 0)
	if err != nil {
		t.Fatal(err)
	}
	loot, err := scene.sensorNamed("ead551eb", "cosmo_m4_phase00_array.obj_m4_o1b._loot", 35)
	if err != nil || loot.SenseSchema != nil {
		t.Fatal("F35 invented a recovery getter", loot, err)
	}
	source := fixture.raw(t, "80cb97e9")
	root := int(lastArrayRawWord(t, source, 12)) + 12
	if lastArrayRawWord(t, source, root-4) != 0x808024d9 ||
		lastArrayRawWord(t, source, root+0x48) != 0x80cc0124 || lastArrayRawWord(t, source, root+0x88) != 0x80cc0301 ||
		lastArrayRawWord(t, source, root+0x6c) != 0xf0b819f4 || lastArrayRawWord(t, source, root+0x70) != 0x555ccdf4 {
		t.Fatal("Ghost controller entity/pattern/combatant/bubble dependency drift")
	}
	core := &selectedAccountCore{Catalog: "last-array", Selection: lastArraySelection, Role: SelectedAccountPrimaryStream, Definition: definition.Global}
	startup, err := newDestinationStartup(core)
	if err != nil || startup == nil || startup.Complete || startup.Lifetime.Phase != ActivityLifetimeInitial {
		t.Fatal("first enable bypassed actual current/player readiness", startup, err)
	}
}

func TestLastArrayCapturedSearchReportKeepsPrimaryAuthority(t *testing.T) {
	source := lastArrayFixture(t).raw(t, "80cb9640")
	root := int(lastArrayRawWord(t, source, 12)) + 12
	if lastArrayRawWord(t, source, root+0x24) != lastArrayMission ||
		lastArrayRawWord(t, source, root+0x28) != 0x1d000015 {
		t.Fatal("search report controller differs from the installed Family29 index21")
	}
	scenes, err := lastArraySpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	key := StorySensorKey{lastArrayMission, 29, 21}
	search, found := scenes[0].bindings[key]
	if !found || search.ID != "find_ghosts" || search.sourceRole() != 1 || search.Catalog != "" || search.ReportRole != 2 {
		t.Fatal("captured world report changed primary source ownership", search, found)
	}
	for _, scene := range scenes {
		for candidateKey, binding := range scene.bindings {
			pickup := candidateKey == (StorySensorKey{lastArrayMission, 35, 6}) && binding.ID == "ghost_pickup" &&
				binding.PickupToken == lastArrayGhostPickupToken && binding.ReportRole == 2 && binding.sourceRole() == 1
			if candidateKey != key && !pickup && binding.ReportRole != 0 {
				t.Fatal("uncaptured interaction or getter gained world reporting", binding)
			}
		}
	}
	scene, err := destinationPackageScene("last-array", 0)
	if err != nil {
		t.Fatal(err)
	}
	controller, err := scene.sensorNamed("ead551eb", search.Name, 29)
	if err != nil || !reflect.DeepEqual(controller.ResourceGroups, []uint8{0}) {
		t.Fatal("search controller lost its installed primary group0 scope", controller, err)
	}
	annotations, commands, err := lastArrayInitialize(scene)
	if err != nil {
		t.Fatal(err)
	}
	core := &selectedAccountCore{Catalog: "last-array", Selection: lastArraySelection,
		Role: SelectedAccountPrimaryStream, Definition: lastArrayDefinition().Global}
	if err := core.initializeMissionScene(scene, annotations, commands); err != nil {
		t.Fatal(err)
	}
	state, ok := core.MissionAuthority[key].(TriggerInitialState)
	if !ok || !state.Enabled {
		t.Fatal("report opt-in moved or disabled the primary trigger authority", core.MissionAuthority[key])
	}
}

func TestLastArrayPhaseTokensAndInactiveConstructor(t *testing.T) {
	fixture := lastArrayFixture(t)
	for _, interaction := range lastArrayInteractions {
		index := 68
		config := "80cb8e7b"
		if interaction.ID == "finish" {
			index, config = 69, "80cb8e7c"
		}
		blob := fixture.raw(t, config)
		root := int(lastArrayRawWord(t, blob, 12)) + 12
		if lastArrayRawWord(t, blob, root+0x34) != interaction.Token {
			t.Fatal("phase token is not the installed interaction token", interaction.ID)
		}
		commands, err := lastArrayPopulation(interaction.ID)
		if err != nil {
			t.Fatal(err)
		}
		playerUpdates, enabled := 0, 0
		wantTokens := []uint32{interaction.Token}
		wantEnabled := 1
		if interaction.ID == "finish" {
			wantTokens, wantEnabled = []uint32{}, 0
		}
		for _, command := range commands {
			if command.PlayerTokens != nil {
				playerUpdates++
				key, err := command.sensorKey("last-array")
				if err != nil || key != (StorySensorKey{storyCommonRegistry, 12, 5}) || command.Role != 1 ||
					!reflect.DeepEqual(*command.PlayerTokens, wantTokens) {
					t.Fatal("filter was enabled without exact primary player authorization", command, key, err)
				}
			}
			if object, ok := command.State.(ObjectInitialState); ok && object.Enabled {
				enabled++
				key, err := command.sensorKey("last-array")
				if err != nil || key.Index != index {
					t.Fatal("another phase's interaction enabled", key, err)
				}
			}
		}
		if playerUpdates != 1 || enabled != wantEnabled {
			t.Fatal("phase did not publish its exact interaction authorization")
		}
	}
	for _, insertion := range []int32{0, 56, 64, 72} {
		scene, err := destinationPackageScene("last-array", insertion)
		if err != nil {
			t.Fatal(err)
		}
		_, commands, err := lastArrayInitialize(scene)
		if err != nil {
			t.Fatal(err)
		}
		for _, command := range commands {
			if loot, ok := command.State.(LootSensorState); ok && loot.Enabled {
				t.Fatal("constructor activated drop before actual arrival")
			}
			if object, ok := command.State.(ObjectInitialState); ok && object.Enabled {
				if command.Name != "o_door01" && command.Name != "o_auto_door02" {
					t.Fatal("constructor enabled a future terminal")
				}
			}
		}
	}
	commands, err := lastArrayPopulation("recover_ghosts")
	if err != nil || len(commands) != 2 {
		t.Fatal(commands, err)
	}
	loot := commands[0].State.(LootSensorState)
	if !loot.Enabled || loot.Source != nullSensorReference() || loot.Unknown0C != 0 {
		t.Fatal("drop command fabricated item/count/source", loot)
	}
}

func TestLastArraySceneInitializationAndDoorTargetLifetime(t *testing.T) {
	definition := lastArrayDefinition()
	for _, insertion := range []int32{0, 56, 64, 72} {
		scene, err := destinationPackageScene("last-array", insertion)
		if err != nil {
			t.Fatal(err)
		}
		annotations, commands, err := lastArrayInitialize(scene)
		if err != nil {
			t.Fatal(err)
		}
		core := &selectedAccountCore{Catalog: "last-array", Selection: lastArraySelection,
			Role: SelectedAccountPrimaryStream, Definition: definition.Global}
		if err := core.initializeMissionScene(scene, annotations, commands); err != nil {
			t.Fatalf("actual scene initialization at Current%d: %v", insertion, err)
		}
		before := core.prepareMissionCommands().core.MissionAuthority
		if err := core.initializeMissionScene(scene, annotations, commands); err != nil ||
			!reflect.DeepEqual(before, core.MissionAuthority) {
			t.Fatal("scene refresh replaced an existing authority", insertion, err)
		}
		if insertion == 64 {
			key, err := lastArrayDoor(lastArrayUpper, "o_door01", 1).sensorKey(core.Catalog)
			if err != nil {
				t.Fatal(err)
			}
			state, ok := core.MissionAuthority[key].(ObjectInitialState)
			if !ok || !state.Enabled || state.Generation != 1 || len(state.Arguments) != 1 ||
				state.Arguments[0].Fields == nil || state.Arguments[0].Fields.Channel2Target != 1 ||
				state.Arguments[0].Fields.Channel2Revision != 1 || state.Arguments[0].Fields.Channel2ImmediateRevision != 0 ||
				state.Arguments[0].Fields.Channel0Revision != 0 || state.Arguments[0].Fields.Channel0Target != 0 ||
				state.Arguments[0].Fields.Channel1Revision != 0 || state.Arguments[0].Fields.Channel1Target != 0 {
				t.Fatal("constructor did not initialize the upper gate's typed interpolated target", state)
			}
		}
		if insertion != 72 {
			continue
		}
		door := lastArrayDoor(lastArrayRoom, "o_auto_door02", 1)
		key, err := door.sensorKey(core.Catalog)
		if err != nil {
			t.Fatal(err)
		}
		initial := core.MissionAuthority[key].(ObjectInitialState)
		if !initial.Enabled || initial.Generation != 1 || len(initial.Arguments) != 0 {
			t.Fatal("array constructor issued motion before the station phase", initial)
		}
		uninitialized := &selectedAccountCore{}
		if _, err := uninitialized.deviceTargetState(key, door.DeviceTargets); err == nil {
			t.Fatal("station target allocated its own authority")
		}
		station, err := lastArrayPopulation("station")
		if err != nil {
			t.Fatal(err)
		}
		project := func() {
			t.Helper()
			prepared := core.prepareMissionCommands()
			for _, command := range station {
				key, err := command.sensorKey(core.Catalog)
				if err != nil {
					t.Fatal(err)
				}
				state := command.State
				if command.DeviceTargets != nil {
					state, err = prepared.core.deviceTargetState(key, command.DeviceTargets)
					if err != nil {
						t.Fatal(err)
					}
				}
				if _, err := prepared.apply(key, state, command.Restart, 1); err != nil {
					t.Fatal(err)
				}
			}
			prepared.commit(core)
		}
		project()
		opened := core.MissionAuthority[key].(ObjectInitialState)
		if opened.Generation != 1 || !opened.Enabled || len(opened.Arguments) != 1 ||
			opened.Arguments[0].Fields.Channel2Target != 1 || opened.Arguments[0].Fields.Channel2Revision != 1 ||
			opened.Arguments[0].Fields.Channel2ImmediateRevision != 0 ||
			opened.Arguments[0].Fields.Channel0Revision != 0 || opened.Arguments[0].Fields.Channel0Target != 0 ||
			opened.Arguments[0].Fields.Channel1Revision != 0 || opened.Arguments[0].Fields.Channel1Target != 0 {
			t.Fatal("station did not merge the target into its original enabled generation", opened)
		}
		project()
		if !reflect.DeepEqual(opened, core.MissionAuthority[key]) {
			t.Fatal("repeated station projection reset the gate generation or motion revision")
		}
	}
}

func TestLastArrayEncounterRoutesUseInstalledPolicyRows(t *testing.T) {
	fixture := lastArrayFixture(t)
	for id, encounter := range lastArrayEncounters {
		var config string
		for _, controller := range fixture.Controllers {
			if controller.Key == "85639457" && controller.Variant == 3 && controller.Name == encounter.Objective {
				config = controller.Config
			}
		}
		blob := fixture.raw(t, config)
		root := int(lastArrayRawWord(t, blob, 12)) + 12
		field := root + 0x4c
		count := int(lastArrayRawWord(t, blob, field))
		header := field + 4 + int(int32(lastArrayRawWord(t, blob, field+4)))
		if lastArrayRawWord(t, blob, header-4) != 0x80800184 || lastArrayRawWord(t, blob, header+4) != 0x8080050b {
			t.Fatal("AI policy array differs from installed class")
		}
		for _, group := range encounter.Groups {
			if group.Attachment < 0 || int(group.Attachment) >= count ||
				lastArrayRawWord(t, blob, header+16+int(group.Attachment)*28+12) != uint32(group.Selector) {
				t.Fatal("selector/attachment is not its exact authored row", id, group)
			}
		}
		commands, err := lastArrayPopulation(id)
		if err != nil || len(commands) == 0 {
			t.Fatal("encounter candidate/category projection failed", id, err)
		}
		for _, command := range commands {
			if command.Family == 2 {
				t.Fatal("quota policy invented ambiguous fixed-actor terminal witnesses")
			}
		}
	}
}

// The existing hardware Dark Within fixture opens this same named Lunar door.
// Read its argument words independently of the command encoder: Family4 motion
// is the third triple, unlike Family22's first channel. These bytes establish
// channel/revision encoding; Last Array passage still needs a native check.
func TestLastArrayMotionMatchesCapturedDarkWithinGate(t *testing.T) {
	rows, err := loadStoryProjection()
	if err != nil {
		t.Fatal(err)
	}
	key, err := (storySensorCommand{Registry: 0x41d61614, Name: "o_door01", Family: 4}).sensorKey("dark-within")
	if err != nil {
		t.Fatal(err)
	}
	var captured []orderedInitialSensorRecord
	for _, source := range storyObjectiveRows["objective.activate/dark_enter_hive"] {
		batch, err := parseSensorInitializationRecords(rows[source].Body)
		if err != nil {
			t.Fatal(source, err)
		}
		for _, record := range batch.Records {
			if record.Key == key {
				captured = append(captured, record)
			}
		}
	}
	if len(captured) != 1 {
		t.Fatal("expected one captured Lunar door opening", len(captured))
	}
	argumentWords := func(data []byte, bits int) [9]uint32 {
		t.Helper()
		var words [9]uint32
		matches := 0
		for bit := 0; bit+32+9*32 <= bits; bit++ {
			if readMSBUintBits(data, bit, 32) != 0x8080279a {
				continue
			}
			matches++
			for i := range words {
				words[i] = uint32(readMSBUintBits(data, bit+32+i*32, 32))
			}
		}
		if matches != 1 {
			t.Fatal("expected one device argument", matches)
		}
		return words
	}
	actual := argumentWords(captured[0].Data, captured[0].Bits)
	want := [9]uint32{0x80000000, 0x80000000, 0x3f800000, 0x80000000, 0x80000000, 0,
		0x80000001, 0x80000000, 0x3f800000}
	if actual != want {
		t.Fatalf("captured door channel triples: %08x", actual)
	}
	for _, gate := range []storySensorCommand{
		lastArrayDoor(lastArrayUpper, "o_door01", 1),
		lastArrayDoor(lastArrayRoom, "o_auto_door02", 1),
	} {
		original := ObjectInitialState{Generation: 4, Enabled: true, Arguments: []ObjectInitialArgument{
			{Filter: &ObjectFilterArgument{Field0: 1}},
			{Fields: &ObjectArgumentFields{Channel0Revision: 7, Channel0Target: 0.25,
				Channel1Revision: 8, Channel1Target: 0.5}},
		}}
		merged, err := original.withDeviceChannelTargets(gate.DeviceTargets)
		if err != nil {
			t.Fatal(gate.Name, err)
		}
		fields := merged.Arguments[1].Fields
		if merged.Generation != 4 || merged.Arguments[0].Filter.Field0 != 1 ||
			fields.Channel0Revision != 7 || fields.Channel0Target != 0.25 ||
			fields.Channel1Revision != 8 || fields.Channel1Target != 0.5 ||
			original.Arguments[1].Fields.Channel2Revision != 0 {
			t.Fatal("motion changed unrelated arguments or prior authority", gate.Name, merged)
		}
		record, err := merged.record(false)
		if err != nil {
			t.Fatal(err)
		}
		generated := argumentWords(record.Data, record.Bits)
		for i := 6; i < 9; i++ {
			if generated[i] != actual[i] {
				t.Fatal("Family4 motion differs from captured gate triple", gate.Name, generated)
			}
		}
	}
}
