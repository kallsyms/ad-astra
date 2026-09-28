package bapwire

import "testing"

func TestGeneratedSummaryRejectsOutOfBoundsVectors(t *testing.T) {
	for _, state := range []GeneratedSummaryState{
		{Unknown10: make([]int16, 21)},
		{Unknown3C: make([]SummaryUnknown3CEntry, 51)},
		{Unknown108: make([]SummaryUnknown108Entry, 51)},
		{Unknown29C: make([]SummaryUnknown29CEntry, 6)},
		{Unknown2E0: make([]uint32, 51)},
		{Unknown3C: []SummaryUnknown3CEntry{{Unknown02: 3}}},
	} {
		if _, err := (GeneratedSummaryResponse{Status: 200, State: state}).Marshal(); err == nil {
			t.Fatal("serialized value outside native capacity")
		}
		if _, err := (GeneratedProfileResponse{Status: 200, State: state}).Marshal(); err == nil {
			t.Fatal("profile bypassed shared capacity check")
		}
	}
}
