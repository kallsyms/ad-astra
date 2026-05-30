package bap

import (
	"encoding/hex"
	"testing"
)

func TestParseEquipItemRequest(t *testing.T) {
	tests := []struct {
		name    string
		payload []byte
		itemKey uint64
		tail    byte
	}{
		{
			name:    "khvostov equip capture",
			payload: []byte{0x01, 0x93, 0x60, 0x00, 0x00, 0x19, 0xd4, 0x57, 0x93, 0x72, 0x00},
			itemKey: 0x60000019d4579372,
			tail:    0x00,
		},
		{
			name:    "marshal equip capture",
			payload: []byte{0x01, 0x93, 0x60, 0x00, 0x00, 0x19, 0xd4, 0x48, 0x45, 0x97, 0x00},
			itemKey: 0x60000019d4484597,
			tail:    0x00,
		},
		{
			name:    "chest equip capture",
			payload: []byte{0x01, 0x93, 0x60, 0x00, 0x00, 0x19, 0xd4, 0x24, 0x16, 0xa6, 0x00},
			itemKey: 0x60000019d42416a6,
			tail:    0x00,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, ok := ParseEquipItemRequest(test.payload)
			if !ok {
				t.Fatal("ParseEquipItemRequest rejected capture payload")
			}
			if got.ItemKey != test.itemKey || got.Tail != test.tail {
				t.Fatalf("ParseEquipItemRequest = %#v, want item_key=0x%016x tail=0x%02x", got, test.itemKey, test.tail)
			}
		})
	}
}

func TestParseEquipItemRequestRejectsUnknownShapes(t *testing.T) {
	for _, payload := range [][]byte{
		nil,
		{0x01},
		{0x01, 0x93},
		{0x01, 0x94, 0x60, 0x00, 0x00, 0x19, 0xd4, 0x57, 0x93, 0x72, 0x00},
		{0x01, 0x93, 0x60, 0x00, 0x00, 0x19, 0xd4, 0x57, 0x93, 0x72, 0x00, 0x00},
	} {
		if got, ok := ParseEquipItemRequest(payload); ok {
			t.Fatalf("ParseEquipItemRequest(%x) = %#v, want reject", payload, got)
		}
	}
}

func TestParseChangeCharacterRequest(t *testing.T) {
	request, ok := ParseChangeCharacterRequest([]byte{0x01, 0xf9, 0x00})
	if !ok {
		t.Fatal("ParseChangeCharacterRequest rejected capture payload")
	}
	if request.Tail != 0x00 {
		t.Fatalf("tail = 0x%02x, want 0x00", request.Tail)
	}

	if got, ok := ParseChangeCharacterRequest([]byte{0x01, 0xf9}); ok {
		t.Fatalf("ParseChangeCharacterRequest accepted short payload: %#v", got)
	}
}

func TestParseSelectCharacterRequest(t *testing.T) {
	request, ok := ParseSelectCharacterRequest([]byte{
		0x01, 0xf8, 0x20, 0x00, 0x00, 0x00, 0x0e, 0xf3, 0x5e, 0xc8, 0x00,
	})
	if !ok {
		t.Fatal("ParseSelectCharacterRequest rejected capture payload")
	}
	if request.CharacterKey != 0x200000000ef35ec8 || request.Tail != 0x00 {
		t.Fatalf("ParseSelectCharacterRequest = %#v, want key=0x200000000ef35ec8 tail=0", request)
	}

	if got, ok := ParseSelectCharacterRequest([]byte{0x01, 0xf8}); ok {
		t.Fatalf("ParseSelectCharacterRequest accepted short payload: %#v", got)
	}
}

func TestBuildIdentityLookupResponse(t *testing.T) {
	request, err := hex.DecodeString("000107ff52504353335f374b434a3055495563550000000000000000000000000000000000000000")
	if err != nil {
		t.Fatal(err)
	}
	response, ok := buildIdentityLookupResponse(request)
	if !ok {
		t.Fatal("buildIdentityLookupResponse rejected 40-byte request")
	}
	want := "00c8" + hex.EncodeToString(request) + "4000000007bad13f"
	if got := hex.EncodeToString(response); got != want {
		t.Fatalf("identity lookup response = %s, want %s", got, want)
	}

	if response, ok := buildIdentityLookupResponse(request[:len(request)-1]); ok {
		t.Fatalf("buildIdentityLookupResponse accepted short request: %x", response)
	}
}

func TestGeneratedRequestLogAttrs(t *testing.T) {
	attrs := attrsToMap(generatedRequestLogAttrs(0x0a, []byte{
		0x01, 0x93, 0x60, 0x00, 0x00, 0x19, 0xd4, 0x57, 0x93, 0x72, 0x00,
	}))
	if got, want := attrs["generated_token"], "0x0193"; got != want {
		t.Fatalf("generated_token = %v, want %v", got, want)
	}
	if got, want := attrs["generated_item_key"], "0x60000019d4579372"; got != want {
		t.Fatalf("generated_item_key = %v, want %v", got, want)
	}
	if got, want := attrs["generated_tail"], "0x00"; got != want {
		t.Fatalf("generated_tail = %v, want %v", got, want)
	}

	attrs = attrsToMap(generatedRequestLogAttrs(0x0a, []byte{0x01, 0xf9, 0x00}))
	if got, want := attrs["generated_token"], "0x01f9"; got != want {
		t.Fatalf("generated_token = %v, want %v", got, want)
	}
	if got, want := attrs["generated_tail"], "0x00"; got != want {
		t.Fatalf("generated_tail = %v, want %v", got, want)
	}

	attrs = attrsToMap(generatedRequestLogAttrs(0x0a, []byte{
		0x01, 0xf8, 0x20, 0x00, 0x00, 0x00, 0x0e, 0xf3, 0x5e, 0xc8, 0x00,
	}))
	if got, want := attrs["generated_token"], "0x01f8"; got != want {
		t.Fatalf("generated_token = %v, want %v", got, want)
	}
	if got, want := attrs["generated_character_key"], "0x200000000ef35ec8"; got != want {
		t.Fatalf("generated_character_key = %v, want %v", got, want)
	}

	if attrs := generatedRequestLogAttrs(0x0b, []byte{0x01, 0x93}); len(attrs) != 0 {
		t.Fatalf("non-request attrs = %v, want none", attrs)
	}
}
