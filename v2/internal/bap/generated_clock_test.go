package bap

import (
	"bytes"
	"encoding/hex"
	"testing"
	"time"
)

func TestGeneratedSummaryClockMatchesCaptureTimeAndIsReplaced(t *testing.T) {
	// Hardware intro frame446, frame_ts1780038064.847382.
	body, _ := hex.DecodeString("00c800cd1bfffffffffffffffc00000001a864e6c208107004b800000028800000074000")
	if got := readMSBUintBits(body, 102, 64); got != 1780038064 {
		t.Fatalf("capture clock %d", got)
	}
	now := time.Unix(1900000000, 0)
	out := projectGeneratedClock(body, now)
	if got := readMSBUintBits(out, 102, 64); got != uint64(now.Unix()) {
		t.Fatal(got)
	}
	restored := projectGeneratedClock(out, time.Unix(1780038064, 0))
	if !bytes.Equal(restored, body) {
		t.Fatal("changed other summary fields")
	}
	fixture, ok, err := LoadGeneratedResponseFixtureForOrdinal(GeneratedTokenProfileGate, 1)
	if err != nil || !ok {
		t.Fatal(err)
	}
	out = projectGeneratedClock(fixture.Payload, now)
	if len(out) != 56 || readMSBUintBits(out, 262, 64) != uint64(now.Unix()) {
		t.Fatal("profile clock not projected")
	}
	common := NewGeneratedStatus(GeneratedTokenSummary, 32).Marshal()
	if !bytes.Equal(projectGeneratedClock(common, now), common) {
		t.Fatal("modified completion instead of clock")
	}
}

func TestSummaryResponseRemainsTypedAfterMultipleActivities(t *testing.T) {
	s := &Session{}
	for _, ordinal := range []int{1, 2, 3, 20} {
		msg, err := s.generatedCompletionMessage(GeneratedTokenSummary, ordinal, 852)
		if err != nil {
			t.Fatal(err)
		}
		if msg.context != 852 || msg.msgID != MsgGeneratedResponse || len(msg.payload) != 36 {
			t.Fatalf("summary %d lost typed response: %+v", ordinal, msg)
		}
		out := projectGeneratedClock(msg.payload, time.Unix(1900000000, 0))
		if got := readMSBUintBits(out, 102, 64); got != 1900000000 {
			t.Fatalf("summary %d retained a replay clock: %d", ordinal, got)
		}
	}
}
