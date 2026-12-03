package bap

import (
	"math"
	"testing"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestOrbisResultsItemsUseExecutableNativeSchemaAndInstalledIndices(t *testing.T) {
	// The native Wretched Eye completion stages these two award definitions.
	var rewards []missionRewardItem
	var indices []uint64
	for _, kind := range []uint16{35046, 32896} {
		definition, known := investment.APIItemByRawKind(kind)
		index, installed := investment.OrbisItemIndex(definition.Hash)
		if !known || !installed {
			t.Fatal("fixture reward has no installed native definition", kind)
		}
		rewards = append(rewards, missionRewardItem{Kind: kind, Quantity: 1, State: RuntimeItemState{
			Key: 0x6000000012345678 + uint64(len(rewards)), RawKind: kind, MetadataState: 1,
			Talents: investment.InitialTalentState(kind),
		}})
		indices = append(indices, uint64(uint16(index)^0x8000))
	}
	for _, test := range []struct {
		name  string
		count int
	}{{"empty", 0}, {"one-item", 1}, {"two-items", 2}} {
		t.Run(test.name, func(t *testing.T) {
			testOrbisResultsScoreboard(t, rewards[:test.count], indices[:test.count])
		})
	}
}

func testOrbisResultsScoreboard(t *testing.T, rewards []missionRewardItem, indices []uint64) {
	t.Helper()
	const characterKey = 0x2000000012345678
	clock := ActivityClockReference{Ticks: 73, WorldID: resourcePointer(uint64(99))}
	board := ActivityScoreboard{
		Players: resourcePointer([]ActivityScoreboardPlayer{{
			CharacterKey: resourcePointer(uint64(characterKey)),
			Statistics:   resourcePointer([]*float32{resourcePointer(float32(27))}),
			Rewards:      &rewards,
		}}),
		ConfigurationKey: resourcePointer(uint32(EmptyDefinitionHash)),
		ClockReference:   &clock,
	}
	record, err := board.marshal(false)
	if err != nil {
		t.Fatal(err)
	}
	body, err := buildMissionRecordBody(StorySensorKey{roiStrikeCommon, 15, 0}, record.Data, record.Bits)
	if err != nil {
		t.Fatal(err)
	}
	body, err = orbisSensorAuthority(body)
	if err != nil {
		t.Fatal(err)
	}
	stream, err := parseSensorInitializationRecords(body)
	if err != nil || len(stream.Records) != 1 {
		t.Fatal("invalid native scoreboard batch", err)
	}
	native := stream.Records[0]
	reader := newBubbleReader(native.Data)
	reader.build = bapwire.ClientBuildOrbis56578
	if reader.bit() || !reader.bit() {
		t.Fatal("expected a present scoreboard delta")
	}
	fields, err := scanSelectedSchemaState(reader, 0x808008d0, -1, 0, true)
	if err != nil || reader.Position != native.Bits || !reader.padding() {
		t.Fatalf("native scoreboard did not consume the complete record at %d/%d bits: %v", reader.Position, native.Bits, err)
	}
	player := fields[0].Children[1].Children[0].Children
	statistic := player[2].Children[1].Children[0]
	if player[0].Value != characterKey || math.Float32frombits(uint32(statistic.Value)) != 27 {
		t.Fatal("native scoreboard lost the player or statistics")
	}
	vector := player[3].Children
	if vector[0].Value != uint64(len(rewards)) || len(vector[1].Children) != len(rewards) {
		t.Fatal("native scoreboard lost an item row")
	}
	for index, item := range vector[1].Children {
		if item.Value != 0x808019a8 || len(item.Children) != 4 {
			t.Fatal("results item lost its native type-34 wrapper or mandatory fields", index)
		}
		state := item.Children[0].Children
		if state[0].Value != rewards[index].State.Key || state[3].Value != indices[index] || state[4].Present || state[5].Present ||
			item.Children[1].Value^0x80000000 != uint64(rewards[index].Quantity) || item.Children[2].Value != indices[index] ||
			item.Children[3].Value != EmptyDefinitionHash {
			t.Fatal("native result item identity, quantity, kind, talent omission or default changed", index)
		}
	}
	if fields[4].Value != EmptyDefinitionHash || fields[5].Children[0].Value^0x80000000 != uint64(clock.Ticks) ||
		fields[5].Children[1].Value != *clock.WorldID {
		t.Fatal("reward rows displaced the scoreboard configuration or clock")
	}
}

func TestOrbisCompletionStatusUsesNativeProfileAndActivityIndex(t *testing.T) {
	const nativeWallsIndex = 389
	token := [8]byte{1, 2, 3, 4, 5, 6, 7, 8}
	body := buildMissionCompletedStatusFor(token, nativeWallsIndex, 38)
	fields := orbisInvestmentSpans(t, body, SchemaSelectedCharacter)
	if len(fields) != 18 || !fields[6].Present {
		t.Fatal("completion did not fit the native selected-character schema", fields)
	}
	for index, field := range fields {
		if index != 6 && field.Present {
			t.Fatal("completion status rewrote unrelated native profile state", index)
		}
	}
	status := fields[6].Children
	if len(status) != 6 || status[0].Value != nativeWallsIndex+0x8000 || status[3].Value != 38+0x80000000 || status[4].Value != 0x0102030405060708 {
		t.Fatal("native activity index or owned service identity changed", status)
	}
}
