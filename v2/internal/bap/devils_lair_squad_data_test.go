package bap

import (
	"encoding/hex"
	"testing"
)

// Exact C06 bodies (the outer selected-account header is excluded) from live
// trials G/F. Raw records include unrelated coalesced sensors; only the named
// owned squad record admitted by the caller is turned into a game event.
func TestDevilsSquadPopulationPresence(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, body string
		index      int
		sequence   uint32
		state      uint64
		present    bool
		count      uint64
	}{
		{"G-startup1096", "00298c6f2580a006202540004280000000145318de4b01400cc05a0000001300", 25, 38, 3, false, 0},
		{"G-transient1097", "00298c6f2580a00620254000106000000014d318de4b01400cc052800020800000002700", 25, 39, 2, false, 0},
		{"F-populated1064", "00298c6f2580a0062210bc0000003200", 24, 50, 3, true, 2},
		{"F-clear1623", "0028f0d81c03600170000002702393b8b9296607c465141d00005972c7891bc93001088000000000000000000000000600000800000000000000ca631bc96048016d249c50000009249249249249200000006298c6f2580a0062207f95ca000000160000000000000136", 24, 155, 2, true, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body, err := hex.DecodeString(tc.body)
			if err != nil {
				t.Fatal(err)
			}
			batch, err := DecodeStorySense(body)
			if err != nil {
				t.Fatal(err)
			}
			matches := 0
			for _, r := range batch.Records {
				if r.Sensor != (StorySensorKey{0x4c63792c, 1, tc.index}) {
					continue
				}
				matches++
				data := devilsSquadStateData("refinery", 1, "owned-squad", r)
				value, present := data["memberCount"]
				if present != tc.present || present && value != tc.count {
					t.Fatalf("sparse count=%v present=%v", value, present)
				}
				if data["state"] != tc.state || data["sequence"] != tc.sequence || data["scene"] != "refinery" || data["epoch"] != float64(1) || data["name"] != "owned-squad" {
					t.Fatalf("admission metadata: %v", data)
				}
			}
			if matches != 1 {
				t.Fatalf("matched %d records", matches)
			}
		})
	}
}
