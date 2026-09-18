package bap

import (
	"bytes"
	"context"
	"encoding/binary"
	"strings"
	"testing"
)

func TestWarmindStartupFixtures(t *testing.T) {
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

func TestWarmindTravelSourceAndIdentity(t *testing.T) {
	for _, c := range []struct {
		kind                string
		role, index, source int
		hash                uint32
	}{
		{"warmind", 4, 72, 88, 0xb60fcbec}, {"restoration", 2, 104, 48, 0xd2fc7db9},
	} {
		s := &Session{activity: &activityInstance{kind: c.kind}, restorationSocket: c.role}
		spec := s.privateTransitionSpec()
		ref := &worldReference{bubbleReference: bubbleReference{Ordinal: int32(c.index), Index: int32(c.index), Hash: c.hash, Kind: 0}}
		if spec.SourceRole != c.role || !spec.reference(ref) {
			t.Fatal("wrong private admission binding", c.kind)
		}
		s.lunarTransition.current = &worldReference{bubbleReference: bubbleReference{Index: int32(c.source)}}
		if s.privateSourceSlot() != c.source>>3 {
			t.Fatal("wrong source owner slot")
		}
		s.lunarTransition.current.Index = 16
		if s.privateSourceSlot() != 2 {
			t.Fatal("slot ignored live source")
		}
		ref.Hash++
		if spec.reference(ref) {
			t.Fatal("accepted unrelated scene")
		}
	}
}

func TestWarmindNativePreloadGenerationAndDestination(t *testing.T) {
	s := &Session{activity: &activityInstance{kind: "warmind"}, restorationSocket: 4}
	f := loadSelectedAccountBurstFixtureForTest(t, "warmind-terrestrial-source-preload")
	req, err := ParseSelectedAccountRequest(f.CapturedRequestPayload)
	if err != nil {
		t.Fatal(err)
	}
	d, ok := decodeWorldAuthority(req.Marshal()[21:])
	if !ok || !s.privateTransitionSpec().reference(d.Requested) {
		t.Fatal("wrong native Warmind reference")
	}
	checked := 0
	for _, row := range f.Responses {
		if row.RowKind == SAReplicateMembership {
			flags := byte(37)
			out := rewritePrivateTransitionFlags(row.Body, &flags, s.privateTransitionSpec())
			r := newBubbleReader(out)
			r.u(32)
			r.u(32)
			r.u(3)
			r.absent()
			if !r.bit() {
				continue
			}
			readWorldReference(r)
			ref := readWorldReference(r)
			if s.privateTransitionSpec().reference(ref) && r.bit() {
				checked++
				if got := r.u(8); r.err != nil || got != 37 {
					t.Fatalf("stale preload generation: got%d err%v", got, r.err)
				}
			}
		}
	}
	if checked != 1 {
		t.Fatalf("checked%d preload generations, want1", checked)
	}
	f = loadSelectedAccountBurstFixtureForTest(t, "warmind-terrestrial-source-scene")
	req, err = ParseSelectedAccountRequest(f.CapturedRequestPayload)
	if err != nil {
		t.Fatal(err)
	}
	s.lunarTransition.stage = 3
	s.lunarTransition.abdicated = true
	s.lunarTransition.requested = d.Requested
	handled, err := s.handleLunarTransition(context.Background(), req)
	if err != nil || !handled || !s.lunarTransition.crossed || s.lunarTransition.stage != 3 {
		t.Fatalf("lost source-role4 admission: %v %v", handled, err)
	}
}

func TestWarmindSameFrameActorRowsArePreserved(t *testing.T) {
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

func TestWarmindOpeningRequestsAreContentKeyed(t *testing.T) {
	for _, suffix := range []string{"sense-start", "player-ready", "steppes-authority-1", "steppes-authority-2", "opening-objective"} {
		f := loadSelectedAccountBurstFixtureForTest(t, "warmind-"+suffix)
		req, err := ParseSelectedAccountRequest(f.CapturedRequestPayload)
		if err != nil {
			t.Fatal(err)
		}
		if got := restorationFixtureForRequest(req, 99); got != "restoration-"+suffix {
			t.Errorf("Warmind%s classified%s (schema%x)", suffix, got, req.Marshal()[21:])
		}
	}
}

func TestWarmindPlayerUsesLiveCharacterIdentity(t *testing.T) {
	rows, err := loadStoryProjection()
	if err != nil {
		t.Fatal(err)
	}
	fixture := loadSelectedAccountBurstFixtureForTest(t, "warmind-setup")
	live := append([]byte(nil), fixture.CapturedRequestPayload...)
	var oldKey, newKey [8]byte
	binary.BigEndian.PutUint64(oldKey[:], selectedCharacterResourceKey)
	binary.BigEndian.PutUint64(newKey[:], 0x200000001234abcd)
	if !replaceAllEqualLengthBits(live, oldKey[:], newKey[:]) {
		t.Fatal("no setup character key")
	}
	session := &Session{activity: &activityInstance{kind: "warmind"}}
	session.noteSelectedAccountSetup(fixture.CapturedRequestPayload, live)
	for _, key := range []storyProjectionRow{{1, 56706, 1139}, {4, 56718, 55}, {1, 57976, 766}, {4, 57983, 67}} {
		original := rows[key]
		expected := append([]byte(nil), original.Body...)
		if !replaceAllEqualLengthBits(expected, oldKey[:], newKey[:]) {
			t.Fatalf("no player key in %+v", key)
		}
		projected := session.rewriteRestorationSharedState([]SelectedAccountResponse{original})[0]
		if !bytes.Equal(projected.Body, expected) {
			t.Fatalf("stale player owner in %+v", key)
		}
		if bytes.Equal(original.Body, expected) {
			t.Fatal("mutated shared fixture")
		}
	}
}
