package bap

import (
	"encoding/hex"
	"testing"
)

func TestQuestVendorRequestCaptureAndBounds(t *testing.T) {
	for _, tc := range []struct {
		hex  string
		want QuestVendorRequest
	}{{"038889802380007fffffff00", QuestVendorRequest{9, 35, 0, -1}}, {"038896800180008000004400", QuestVendorRequest{22, 1, 0, 68}}} {
		p, _ := hex.DecodeString(tc.hex)
		got, ok := ParseQuestVendorRequest(p)
		if !ok || got != tc.want {
			t.Fatalf("%x: %+v %v", p, got, ok)
		}
		for n := 0; n < len(p); n++ {
			if _, ok := ParseQuestVendorRequest(p[:n]); ok {
				t.Fatal("accepted truncation")
			}
		}
		p[len(p)-1] = 1
		if _, ok := ParseQuestVendorRequest(p); ok {
			t.Fatal("accepted trailing bits")
		}
	}
}
