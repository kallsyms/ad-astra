package bap

import "testing"

func TestLiveAIObjectiveRecordKeepsCompleteNativeSenseBoundary(t *testing.T) {
	t.Parallel()
	record, err := zeroAIObjectiveInitialState().record(true)
	if err != nil {
		t.Fatal(err)
	}
	// Existing independent hardware/native layout requires228 bits, including
	// the absent sense tail. Omitting that bit shifts the following controller.
	assertCompleteAIObjectiveInitial(t, record)
	if record.Bits != 228 {
		t.Fatal("live AI objective changed native record extent", record.Bits)
	}
}
