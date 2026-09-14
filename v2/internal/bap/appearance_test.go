package bap

import (
	"bytes"
	"encoding/hex"
	"testing"

	"github.com/kallsyms/d1-server/v2/internal/db"
)

func TestCreateAppearanceHardwareRoundTrip(t *testing.T) {
	// Hardware 20260528-235221: C0a frame363 -> S7b frame364 selected
	// character. The appearance block is identical at bits27 and94.
	body, _ := hex.DecodeString("c0603050491010101125b127f111712d912db12dcfffeffff12a3122502393b8af9f877f7f5fcd6f7f1fa77f87af9da58400")
	selected, _ := hex.DecodeString("900000000779c32470180c16092202020224b624fe222e25b225b625b9fffdfffe2546244a04727715e000000377fff80000")
	c := db.Character{Class: "warlock", Race: "human", Gender: "masculine", Level: 1,
		AppearanceJSON: db.AppearanceJSONFromRawCreatePayload("warlock", "human", "masculine", body)}
	appearance, err := db.CharacterAppearance(c.AppearanceJSON)
	if err != nil {
		t.Fatal(err)
	}
	for i := range db.CharacterAppearanceBits {
		if readMSBUintBits(appearance, i, 1) != readMSBUintBits(selected, 94+i, 1) {
			t.Fatalf("hardware appearance bit%d", i)
		}
	}
	card, err := buildRosterCard(c, 0x200000000ef38648)
	if err != nil {
		t.Fatal(err)
	}
	for i := range 234 {
		if readMSBUintBits(card, 94+i, 1) != readMSBUintBits(selected, 94+i, 1) {
			t.Fatalf("roster appearance bit%d", i)
		}
	}
	// A distinctly different live female Awoken Titan must replace the captured
	// identity and every appearance bit, without changing the resource tail.
	live, _ := hex.DecodeString("c0e0701044f0501050cd10d050ce30d570d590d5afffeffff0d190caf02393b8ae96861e9d9efdbe5e1e5586ae4eaf1eac00")
	req, ok := ParseCreateCharacterRequest(append([]byte{1, 0xf5}, live...))
	if !ok || req.Class != "titan" || req.Race != "awoken" || req.Gender != "feminine" {
		t.Fatalf("live identity: %+v", req)
	}
	c.Class, c.Race, c.Gender = req.Class, req.Race, req.Gender
	c.AppearanceJSON = db.AppearanceJSONFromRawCreatePayload(c.Class, c.Race, c.Gender, live)
	appearance, err = db.CharacterAppearance(c.AppearanceJSON)
	if err != nil {
		t.Fatal(err)
	}
	out, err := projectAppearanceBody(selected, c, appearance)
	if err != nil {
		t.Fatal(err)
	}
	for i := range 27 {
		if readMSBUintBits(out, 66+i, 1) != readMSBUintBits(live, i, 1) {
			t.Fatalf("identity bit%d", i)
		}
	}
	for i := range 234 {
		if readMSBUintBits(out, 94+i, 1) != readMSBUintBits(live, 27+i, 1) {
			t.Fatalf("appearance bit%d", i)
		}
	}
	for i := 328; i < len(out)*8; i++ {
		if readMSBUintBits(out, i, 1) != readMSBUintBits(selected, i, 1) {
			t.Fatalf("changed tail bit%d", i)
		}
	}
	sparse := buildSelectedEquipmentBody([20]uint64{1, 2, 3})
	got, err := projectAppearanceBody(sparse, c, appearance)
	if err != nil || !bytes.Equal(got, sparse) {
		t.Fatalf("sparse delta changed: %v", err)
	}
	c.RuntimeKeyHex = "200000000ef38748"
	input, err := (ResourceList{Parents: []ResourceParent{{Type: 4, Key: defaultAccountParentKey, Children: []ResourceChild{
		{Token: BAP7BTokenSelectedActivity, Key: 0x200000000ef38748, Body: selected},
		{Token: BAP7BTokenSelectedActivity, Key: 0x200000000ef38648, Body: selected},
	}}}}).MarshalPayload()
	if err != nil {
		t.Fatal(err)
	}
	projected, err := projectCharacterAppearance(input, c)
	if err != nil {
		t.Fatal(err)
	}
	list, err := ParseResourceListPayload(projected)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(list.Parents[0].Children[0].Body, out) || !bytes.Equal(list.Parents[0].Children[1].Body, selected) {
		t.Fatal("appearance projection crossed character boundary")
	}
}

func TestCreateIdentityAllCombinationsAndMalformed(t *testing.T) {
	for race := range 3 {
		for gender := range 2 {
			for class := range 3 {
				var w SchemaBitWriter
				for _, v := range []int{race, gender, class} {
					w.WriteBit(true)
					w.WriteUint(uint64(128+v), 8)
				}
				for range 234 {
					w.WriteBit(false)
				}
				req, ok := ParseCreateCharacterRequest(append([]byte{1, 0xf5}, w.Bytes()...))
				if !ok || req.Race != []string{"human", "awoken", "exo"}[race] || req.Gender != []string{"masculine", "feminine"}[gender] || req.Class != []string{"titan", "hunter", "warlock"}[class] {
					t.Fatalf("%d/%d/%d: %+v", race, gender, class, req)
				}
			}
		}
	}
	for _, hexBody := range []string{"", "c06030", "406030" + "00000000000000000000000000000000000000000000000000000000000000000000000000000000", "c1e030" + "00000000000000000000000000000000000000000000000000000000000000000000000000000000", "c060b0" + "00000000000000000000000000000000000000000000000000000000000000000000000000000000"} {
		body, _ := hex.DecodeString(hexBody)
		if _, ok := ParseCreateCharacterRequest(append([]byte{1, 0xf5}, body...)); ok {
			t.Fatalf("accepted malformed %s", hexBody)
		}
	}
}
