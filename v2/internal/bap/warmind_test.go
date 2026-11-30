package bap

import (
	"strings"
	"testing"
)

func TestWarmindStartupFixtures(t *testing.T) {
	t.Parallel()
	for name := range selectedAccountFixtureDefs {
		if !strings.HasPrefix(name, "warmind-") {
			continue
		}
		f, ok, err := LoadSelectedAccountBurstFixture(name)
		if err != nil || !ok {
			t.Errorf("%s: %v", name, err)
			continue
		}
		t.Log(name, f.RequestBodyLen, len(f.Responses))
		if name == "warmind-heartbeat-2" && len(f.Responses) != 9 {
			t.Fatal("startup interleave differs")
		}
	}
	f, ok, err := LoadDirectorActivityStatusFixture("warmind-director")
	if err != nil || !ok || len(f.Payload) == 0 {
		t.Fatal("missing Warmind Director", err)
	}
}

func TestWarmindSameFrameActorRowsArePreserved(t *testing.T) {
	t.Parallel()
	rows, err := loadStoryProjection()
	if err != nil {
		t.Fatal(err)
	}
	key := storyProjectionRow{1, 58887, 72}
	if len(rows[key].Body) != 72 || len(storyProjectionCache.extra[key]) != 1 {
		t.Fatal("same-sized actor activations lost")
	}
}

func TestWarmindAuthoredBindingsMatchHardware(t *testing.T) {
	t.Parallel()
	bindings, err := warmindBindings()
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]StorySensorKey{
		"sparrow_link": {0xa2f66e1a, 4, 25}, "amplifier_ship": {0x96268dc5, 4, 44}, "amplifier_coast": {0x96268dc5, 4, 43}, "skywatch_terminal": {0x85639451, 4, 47}, "array": {0x85639451, 4, 48}, "shore_arrival": {0x79d97fdd, 29, 20}, "guards_entrance": {0x85639451, 29, 52}, "guards_room": {0x85639451, 29, 53},
	} {
		if bindings[name].key != want {
			t.Errorf("%s: got%v want%v", name, bindings[name].key, want)
		}
	}
}

func TestWarmindDefensePhaseAdmission(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		phase          string
		index, variant int
		want           bool
	}{
		{"defend_wave_1", 30, 1, true}, {"defend_wave_1", 33, 1, false},
		{"defend_wave_2", 33, 1, true}, {"infiltrate_skywatch", 30, 1, false},
		{"defend_wave_3", 40, 1, true}, {"defend_wave_3", 48, 4, false},
		{"destroy_array", 48, 4, true},
	} {
		r := StorySenseRecord{Sensor: StorySensorKey{0x85639451, tc.variant, tc.index}}
		if got := warmindDefensePhaseAllows(tc.phase, r); got != tc.want {
			t.Errorf("%+v: %v", tc, got)
		}
	}
}
