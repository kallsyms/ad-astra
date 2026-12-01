package bap

import (
	"testing"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestOrbisResultsItemsUseExecutableNativeSchemaAndInstalledIndices(t *testing.T) {
	for _, kind := range []uint16{34798, 32997} { // Independent June 16 hardware reward fixture identities.
		definition, known := investment.APIItemByRawKind(kind)
		index, installed := investment.OrbisItemIndex(definition.Hash)
		if !known || !installed {
			t.Fatal("fixture reward has no installed native definition", kind)
		}
		item := missionRewardItem{Kind: kind, Quantity: 1, State: RuntimeItemState{
			Key: 0x6000000012345678, RawKind: kind, MetadataState: 1,
			Talents: investment.InitialTalentState(kind),
		}}
		var writer SchemaBitWriter
		if err := writeMissionRewardItemsForBuild(&writer, []missionRewardItem{item}, bapwire.ClientBuildOrbis56578); err != nil {
			t.Fatal(err)
		}
		reader := newBubbleReader(writer.Bytes())
		reader.build = bapwire.ClientBuildOrbis56578
		if reader.u(3) != 1 || !reader.bit() || reader.u(32) != 0x808019a8 {
			t.Fatal("results item lost its native type-34 wrapper")
		}
		fields, err := scanSelectedSchemaState(reader, 0x80801732, -1, 0, true)
		if err != nil || len(fields) != 8 || fields[0].Value != item.State.Key ||
			fields[3].Value != uint64(uint16(index)^0x8000) || fields[4].Present || fields[5].Present {
			t.Fatal("results embedded legacy item or unqualified gear talents", fields, err)
		}
		if uint32(reader.u(32))^0x80000000 != item.Quantity || reader.u(16) != uint64(uint16(index)^0x8000) || reader.Position != writer.BitLen() {
			t.Fatal("native result quantity/kind or exact bit boundary changed", reader.err)
		}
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
