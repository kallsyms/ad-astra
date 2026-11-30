package bap

import (
	"context"
	"strings"
	"testing"
)

func TestInventoryDebugEventsStayOffActivityStreams(t *testing.T) {
	t.Parallel()
	s := &Session{role: "activity"}
	for _, kind := range []string{"grant_item", "equip_item", "move_item"} {
		if err := s.dispatchDebugEvent(context.Background(), DebugEvent{Type: kind}); err != nil {
			t.Fatal(err)
		}
	}
}

func TestDarkWithinStartupFixtures(t *testing.T) {
	t.Parallel()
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
