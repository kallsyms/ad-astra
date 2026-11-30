package bap

import (
	"testing"
	"time"
)

func TestRaidAvailabilityFollowsAuthoredSchedule(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		at           string
		normal, hard int8
	}{
		{"2014-12-09T08:59:59Z", 1, 1},
		{"2014-12-09T09:00:00Z", 2, 1},
		{"2015-01-06T09:00:00Z", 2, 2},
	} {
		t.Run(test.at, func(t *testing.T) {
			at, err := time.Parse(time.RFC3339, test.at)
			if err != nil {
				t.Fatal(err)
			}
			flags := generatedSummaryState(at).UnlockFlags
			got := map[int16]int8{}
			for _, flag := range flags {
				if _, duplicate := got[flag.ID]; duplicate {
					t.Fatal("duplicate runtime flag", flag.ID)
				}
				got[flag.ID] = flag.Status
			}
			if got[0xe9] != test.normal || got[0xeb] != test.hard {
				t.Fatal("incorrect raid availability", got)
			}
			for _, id := range []int16{0xe8, 0xea, 0x931, 0x932, 0x937, 0x938} {
				if _, present := got[id]; present {
					t.Fatal("availability granted character progression", id)
				}
			}
		})
	}
}
