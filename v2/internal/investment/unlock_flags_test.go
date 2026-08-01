package investment

import (
	"reflect"
	"strings"
	"testing"
)

func TestUnlockFlagDefinitionsMatchKnownRows(t *testing.T) {
	if got := Definitions(); len(got) != UnlockFlagCount {
		t.Fatalf("definition count = %d, want %d", len(got), UnlockFlagCount)
	}
	tests := []struct {
		sourceSlot int
		publicHash uint32
		runtimeID  uint16
	}{
		{0, 0xfc3e54e3, 0x0022},
		{62, 0x8e61ff49, 0x00aa},
		{70, 0xc08af40b, 0x00b9},
		{879, 0x7fce2e45, 0x0ecf},
		{1627, 0x9652a0d7, 0x178c},
	}
	for _, test := range tests {
		definition, ok := DefinitionBySourceSlot(test.sourceSlot)
		if !ok {
			t.Fatalf("source slot %d missing", test.sourceSlot)
		}
		if definition.PublicHash != test.publicHash || definition.RuntimeID != test.runtimeID {
			t.Fatalf("source slot %d = %+v", test.sourceSlot, definition)
		}
		if byHash, ok := DefinitionByPublicHash(test.publicHash); !ok || byHash.SourceSlot != test.sourceSlot {
			t.Fatalf("public hash 0x%08x = %+v, %v", test.publicHash, byHash, ok)
		}
		if byRuntime, ok := DefinitionByRuntimeID(test.runtimeID); !ok || byRuntime.SourceSlot != test.sourceSlot {
			t.Fatalf("runtime ID 0x%04x = %+v, %v", test.runtimeID, byRuntime, ok)
		}
	}
}

func TestUnlockFlagDefinitionsIncludeDerivedConsumerCatalog(t *testing.T) {
	if got := NamedDefinitionCount(); got != 339 {
		t.Fatalf("named definition count = %d, want 339", got)
	}
	tests := []struct {
		sourceSlot       int
		nameContains     string
		usageKind        string
		evidenceContains string
	}{
		{62, "Ishtar Sink, Venus", "public_director_book_visibility", "DestinyDirectorBookDefinition"},
		{70, "Meridian Bay, Mars", "active_director_compound_expression", "expression 116"},
		{469, "Regicide", "active_director_node_requirement", "node 0x010e"},
		{879, "The Dreadnaught", "active_director_node_requirement", "node 0x0110"},
	}
	for _, test := range tests {
		definition, ok := DefinitionBySourceSlot(test.sourceSlot)
		if !ok {
			t.Fatalf("source slot %d missing", test.sourceSlot)
		}
		if !strings.Contains(definition.Name, test.nameContains) {
			t.Fatalf("source slot %d name = %q", test.sourceSlot, definition.Name)
		}
		found := false
		for _, usage := range definition.Usages {
			if usage.Kind == test.usageKind && strings.Contains(usage.Evidence, test.evidenceContains) {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("source slot %d usages = %+v", test.sourceSlot, definition.Usages)
		}
	}
}

func TestUnlockFlagDefinitionResultsDoNotExposeCatalogSlices(t *testing.T) {
	definition, ok := DefinitionBySourceSlot(70)
	if !ok || len(definition.Usages) == 0 {
		t.Fatalf("source slot 70 = %+v, %v", definition, ok)
	}
	definition.Usages[0].Description = "mutated"
	again, _ := DefinitionBySourceSlot(70)
	if again.Usages[0].Description == "mutated" {
		t.Fatal("DefinitionBySourceSlot exposed the registry usage slice")
	}
}

func TestCharacterUnlockFlagsRoundTrip(t *testing.T) {
	values, err := CharacterUnlockFlags(`{"last_destination":"reef","unlock_flags":{"879":7,"62":3,"70":5}}`)
	if err != nil {
		t.Fatal(err)
	}
	want := map[int]uint8{62: 3, 70: 5, 879: 7}
	if !reflect.DeepEqual(values, want) {
		t.Fatalf("values = %#v, want %#v", values, want)
	}
	encoded, err := EncodeCharacterUnlockFlags(values)
	if err != nil {
		t.Fatal(err)
	}
	if encoded["62"] != 3 || encoded["70"] != 5 || encoded["879"] != 7 {
		t.Fatalf("encoded = %#v", encoded)
	}
}

func TestCharacterUnlockFlagsRejectsInvalidState(t *testing.T) {
	tests := []string{
		`{"unlock_flags":{"1628":7}}`,
		`{"unlock_flags":{"070":7}}`,
		`{"unlock_flags":{"70":8}}`,
		`{"unlock_flags":{"70":1.5}}`,
		`{"unlock_flags":[]}`,
	}
	for _, progression := range tests {
		if _, err := CharacterUnlockFlags(progression); err == nil {
			t.Fatalf("CharacterUnlockFlags(%s) succeeded", progression)
		}
	}
}
