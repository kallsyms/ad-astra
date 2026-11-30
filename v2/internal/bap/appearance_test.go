package bap

import (
	"encoding/hex"
	"testing"
)

func TestCreateIdentityAllCombinationsAndMalformed(t *testing.T) {
	t.Parallel()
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
