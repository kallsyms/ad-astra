package peerprofile

import "testing"

func TestCapacityUsesCurrentPartiesAndBothLimits(t *testing.T) {
	for _, tc := range []struct {
		name                string
		players, groups     uint8
		parties             []uint8
		occupied, available uint8
		one, two, three     uint8
	}{
		{"empty", 6, 3, nil, 0, 6, 3, 3, 2},
		{"multiple", 6, 3, []uint8{2, 1}, 3, 3, 1, 1, 1},
		{"full players", 6, 3, []uint8{3, 3}, 6, 0, 0, 0, 0},
		{"full groups", 6, 2, []uint8{1, 1}, 2, 4, 0, 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state, err := UnpartitionedCapacity(tc.players, tc.groups, tc.parties)
			if err != nil {
				t.Fatal(err)
			}
			if state.OccupiedPlayerSlots != tc.occupied || state.AvailablePlayerSlots != tc.available || state.JoinCapacityByPartySize[0] != tc.one || state.JoinCapacityByPartySize[1] != tc.two || state.JoinCapacityByPartySize[2] != tc.three {
				t.Fatalf("capacity %+v", state)
			}
			var groups, players int
			for i, count := range state.PartySizeCounts {
				groups += int(count)
				players += (i + 1) * int(count)
			}
			if groups != len(tc.parties) || players != int(tc.occupied) {
				t.Fatal("party histogram disagrees with admitted parties")
			}
		})
	}
	for _, parties := range [][]uint8{{0}, {7}, {1, 1, 1, 1}, {21}} {
		if _, err := UnpartitionedCapacity(6, 3, parties); err == nil {
			t.Fatalf("accepted impossible parties %v", parties)
		}
	}
}
