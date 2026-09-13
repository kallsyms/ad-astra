package bap

import (
	"context"
	"strings"
	"testing"
)

func TestInventoryDebugEventsStayOffActivityStreams(t *testing.T) {
	s := &Session{role: "activity"}
	for _, kind := range []string{"grant_item", "equip_item", "move_item"} {
		if err := s.dispatchDebugEvent(context.Background(), DebugEvent{Type: kind}); err != nil {
			t.Fatal(err)
		}
	}
}

func TestDarkWithinStartupFixtures(t *testing.T) {
	for name := range selectedAccountFixtureDefs {
		if !strings.HasPrefix(name, "dark-within-") {
			continue
		}
		f, ok, err := LoadSelectedAccountBurstFixture(name)
		if err != nil || !ok {
			t.Fatalf("%s: %v", name, err)
		}
		t.Log(name, f.RequestBodyLen, len(f.Responses))
		if name == "dark-within-heartbeat-2" && len(f.Responses) != 7 {
			t.Fatal("startup interleave differs")
		}
	}
	f, ok, err := LoadDirectorActivityStatusFixture("dark-within-director")
	if err != nil || !ok || len(f.Payload) == 0 {
		t.Fatal("missing Dark Within Director", err)
	}
}

func TestDarkWithinAdmissionPeer(t *testing.T) {
	f, ok, err := LoadSelectedAccountBurstFixture("dark-within-admission-peer")
	if err != nil || !ok {
		t.Fatal(err)
	}
	req, err := ParseSelectedAccountRequest(f.CapturedRequestPayload)
	if err != nil {
		t.Fatal(err)
	}
	d, valid := decodeWorldAuthority(req.Marshal()[21:])
	t.Logf("decoded=%v current=%+v requested=%+v", valid, d.Current, d.Requested)
	if d.Current != nil {
		t.Logf("peer=%+v", d.Current.Peer)
	}
	if !darkWithinAdmissionPeer(req) {
		t.Fatal("native admission peer did not match")
	}
}

func TestLunarTransitionFixtures(t *testing.T) {
	for name := range selectedAccountFixtureDefs {
		if !strings.HasPrefix(name, "lunar-") {
			continue
		}
		f, ok, err := LoadSelectedAccountBurstFixture(name)
		if err != nil || !ok || len(f.Responses) == 0 {
			t.Fatalf("%s: %v", name, err)
		}
		t.Log(name, len(f.Responses))
		if strings.HasSuffix(name, "-preload") {
			r, err := ParseSelectedAccountRequest(f.CapturedRequestPayload)
			if err != nil {
				t.Fatal(err)
			}
			d, ok := decodeWorldAuthority(r.Marshal()[21:])
			if !ok || !lunarReference(d.Requested) {
				t.Fatalf("%s wrong reference", name)
			}
		}
	}
}

func TestLunarNativeDestinationPreservesAdmission(t *testing.T) {
	f := loadSelectedAccountBurstFixtureForTest(t, "lunar-source-scene")
	req, err := ParseSelectedAccountRequest(f.CapturedRequestPayload)
	if err != nil {
		t.Fatal(err)
	}
	s := &Session{activity: &activityInstance{kind: "dark-within"}, restorationSocket: 3}
	s.lunarTransition.stage = 3
	s.lunarTransition.abdicated = true
	s.lunarTransition.requested = &worldReference{bubbleReference: bubbleReference{Ordinal: 64, Index: 64, Hash: 0xf6b24ff4, Kind: 0}}
	// The native destination update simultaneously requests the old public
	// area. It must commit the crossing, then wait for the separate purge.
	handled, err := s.handleLunarTransition(context.Background(), req)
	if err != nil || !handled || !s.lunarTransition.crossed || s.lunarTransition.stage != 3 {
		t.Fatalf("destination lost admission: handled=%v crossed=%v stage=%d error=%v", handled, s.lunarTransition.crossed, s.lunarTransition.stage, err)
	}
}

func TestStoryActivationClockPreservesCaptureAndNeverRewinds(t *testing.T) {
	rows, err := loadStoryProjection()
	if err != nil {
		t.Fatal(err)
	}
	stream := towerBubbleState{sensorSequence: 1}
	last := stream.sensorSequence
	for _, key := range storyObjectiveRows["objective.activate/dark_enter_hive"] {
		body := rows[key].Body
		native := uint32(readMSBUintBits(body, 9, 32))
		preserveStoryActivationClock(&stream, body)
		out := stream.sensorResponse([8]byte{}, body)
		got := uint32(readMSBUintBits(out.Body, 9, 32))
		if got < native || got <= last {
			t.Fatalf("clock compressed/rewound: native=%d previous=%d got=%d", native, last, got)
		}
		last = got
	}
	body := rows[storyObjectiveRows["objective.activate/dark_enter_hive"][0]].Body
	preserveStoryActivationClock(&stream, body)
	out := stream.sensorResponse([8]byte{}, body)
	if got := uint32(readMSBUintBits(out.Body, 9, 32)); got != last+1 {
		t.Fatalf("old state rewound clock: %d -> %d", last, got)
	}
}
