package bap

import (
	"encoding/hex"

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

		if len(blob) != source.Size {
			t.Fatal("retained installed source hash differs", tag)
		}
		return blob
	}
	t.Fatal("missing installed source", tag)
	return nil
}

func TestLastArraySceneInitializationAndDoorTargetLifetime(t *testing.T) {
	t.Parallel()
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

// The existing hardware Dark Within fixture opens this same named Lunar door.
// Read its argument words independently of the command encoder: Family4 motion
// is the third triple, unlike Family22's first channel. These bytes establish
// channel/revision encoding; Last Array passage still needs a native check.
func TestLastArrayMotionMatchesCapturedDarkWithinGate(t *testing.T) {
	t.Parallel()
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
