package bap

import (
	"reflect"
	"testing"
	"testing/synctest"
)

// Watch music and narrative controllers together: an unexpected co-dispatch
// must not disappear merely because the expected anchor names one controller.
var devilsLairRetailPresentationScope = []StorySensorKey{
	{0xc65adeef, 5, 0},  // cue1
	{0xc65adeef, 5, 3},  // m02_alarm
	{0xc65adeef, 5, 8},  // s01_xx40
	{0xc65adeef, 5, 10}, // s01_xx45
	{0xc65adeef, 5, 12}, // s01_xx50
	{0xc65adeef, 5, 14}, // s01_xx60
	{0xc65adeef, 5, 16}, // s01_xx70
	{0xc65adeef, 5, 18}, // s01_xx80
	{0xc65adeef, 5, 20}, // s01_xx90
	{0xc65adeef, 5, 22}, // s01_x100
	{0xc65adeef, 5, 25}, // s01_x120, source-only late anchor
	{0xc65adeef, 5, 29}, // s01_x130, source-only late anchor
	{0xc65adeef, 5, 32}, // music_intro01
}

func devilsLairRetailInput(t *testing.T, segment retailPresentationSegment, id string) retailPresentationInput {
	t.Helper()
	for _, input := range segment.OriginalInputs {
		if input.ID == id {
			return input
		}
	}
	t.Fatalf("missing original Devils' Lair input %s", id)
	return retailPresentationInput{}
}

func devilsLairRetailAnchor(t *testing.T, segment retailPresentationSegment, id string) retailPresentationAnchor {
	t.Helper()
	for _, anchor := range segment.Anchors {
		if anchor.ID == id {
			return anchor
		}
	}
	t.Fatalf("missing original Devils' Lair anchor %s", id)
	return retailPresentationAnchor{}
}

func TestDevilsLairRetailOpeningAndSnapshotRetainMusicAge(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		retail := loadRetailPresentationSegment(t, "devils-lair-startup-brackets.json", "devils-lair-startup-refresh")
		ready := devilsLairRetailInput(t, retail, "s0:c2:f1954:i35:o10984")
		started := devilsLairRetailInput(t, retail, "s0:c2:f2069:i45:o12839")
		opening := devilsLairRetailAnchor(t, retail, "s0:c2:f2078:i57:o39818:r1")
		refresh := devilsLairRetailAnchor(t, retail, "s0:c2:f2396:i94:o52191:r46")
		key, expected := opening.Resource.key(t), opening.Authority.state(t)
		refreshKey, retained := refresh.Resource.key(t), refresh.Authority.state(t)
		if refreshKey != key || !reflect.DeepEqual(expected, retained) || expected.StartTick != int32(opening.HeaderSequence-1) {
			t.Fatal("retail opening/refresh no longer establishes one retained activation")
		}
		trial := newRetailPresentationTrial(t, retailPresentationOptions{
			Kind: "devils-lair", Selection: devilsLairActivity, Scenes: map[int]int32{1: 160},
			Startup: true, CutoffState: map[string]any{"phase": "loading"},
			CutoffEvidence: []string{ready.ID, "July29 Rocketyard ordinal20 admitted before the first Ready report; script not started"},
			OriginUS:       ready.TimestampUS,
		})
		trial.Input(t, 1, ready)
		trial.AssertNone(t, 0, devilsLairRetailPresentationScope...)
		mark := trial.Mark()
		trial.Input(t, 1, started)
		var activation *retailPresentationObservation
		for _, observation := range trial.Observations()[mark:] {
			if observation.Key != key {
				for _, watched := range devilsLairRetailPresentationScope {
					if observation.Key == watched {
						t.Fatalf("opening unexpectedly co-dispatched another watched controller: %+v", observation)
					}
				}
			}
			if observation.Key != key || observation.State.Marker == SequenceStoppedMarker {
				continue
			}
			state := observation.State
			if state.Marker != expected.Marker || !reflect.DeepEqual(state.Arguments, expected.Arguments) || state.Source != expected.Source {
				t.Fatalf("original %s and script opening disagree: %+v", opening.ID, state)
			}
			if activation == nil {
				if state.StartTick < 0 || state.StartTick != int32(observation.Header-1) {
					t.Fatal("opening cue did not use a fresh native activation sample", observation)
				}
				activation = &observation
			} else if !reflect.DeepEqual(activation.State, state) {
				t.Fatal("the two opening command sites restarted the same music controller")
			}
		}
		if activation == nil {
			t.Fatalf("Started input %s did not publish original opening controller %s", started.ID, opening.ID)
		}
		mark = trial.Mark()
		trial.Input(t, 1, started)
		// This is a snapshot-retention case, not a replay of the whole Refinery
		// admission handshake. Retail2396 independently proves the same retained
		// activation across that actual admission; this trial advances time only.
		trial.AdvanceTo(t, refresh.TimestampUS)
		trial.Refresh(t, 1)
		found := false
		for _, observation := range trial.Observations()[mark:] {
			if observation.Key != key || observation.State.Marker == SequenceStoppedMarker {
				continue
			}
			if !reflect.DeepEqual(observation.State, activation.State) {
				t.Fatalf("duplicate input or snapshot restarted the music: %+v", observation)
			}
			if observation.Refresh {
				assertRetailPresentationRetainedAge(t, *activation, observation)
				found = true
			}
		}
		if !found {
			t.Fatal("snapshot did not retain the live opening music")
		}
	})
}

func TestDevilsLairRetailTrashTriggerPublishesVoiceOnce(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		retail := loadRetailPresentationSegment(t, "devils-lair-brackets.json", "devils-lair-refinery")
		before := devilsLairRetailInput(t, retail, "s0:c1:f3257:i267:o53835")
		trigger := devilsLairRetailInput(t, retail, "s0:c1:f3257:i268:o53886")
		voice := devilsLairRetailAnchor(t, retail, "s0:c1:f3262:i219:o85985:r0")
		inner := retailPresentationBytes(t, trigger.InnerHex, trigger.InnerSHA256, trigger.ID)
		incident, err := DecodeStoryIncident(inner[4:])
		if err != nil {
			t.Fatal(err)
		}
		owner, _, err := DecodeSensorIncident2665(incident)
		if err != nil {
			t.Fatal("original trash trigger is not a complete typed2665", err)
		}
		trial := newRetailPresentationTrial(t, retailPresentationOptions{
			Kind: "devils-lair", Selection: devilsLairActivity, Scenes: map[int]int32{1: 152, 2: 152},
			OwnerCharacterKey: owner,
			CutoffState: map[string]any{"ready": true, "scene": "refinery", "sceneEpoch": 1,
				"phase": "barrier", "interrupted": false},
			CutoffEvidence: []string{"July27 primary3145 original Refinery admission precedes the owned trash volume", before.ID},
			OriginUS:       before.TimestampUS,
		})
		mark := trial.Mark()
		// The preceding C15 is a timestamp/cutoff anchor. This bounded case
		// does not claim to replay its unresolved authority-control path.
		trial.AdvanceTo(t, before.TimestampUS)
		trial.AssertNone(t, mark, devilsLairRetailPresentationScope...)
		// Reuse the unchanged original bytes on the wrong source as a negative
		// control; the original trigger belongs to the primary stream.
		trial.Input(t, 2, trigger)
		trial.AssertNone(t, mark, devilsLairRetailPresentationScope...)
		trial.Input(t, 1, trigger)
		trial.Assert(t, mark, devilsLairRetailPresentationScope, voice)
		var start retailPresentationObservation
		for _, observation := range trial.Observations()[mark:] {
			if observation.Key == voice.Resource.key(t) {
				start = observation
			}
		}
		if start.State.StartTick < 0 || start.State.StartTick != int32(start.Header-1) {
			t.Fatal("trash trigger did not publish a fresh native activation", start)
		}
		mark = trial.Mark()
		trial.Input(t, 1, trigger)
		trial.AssertNone(t, mark, devilsLairRetailPresentationScope...)
		trial.AdvanceTo(t, voice.TimestampUS+1_000_000)
		trial.Refresh(t, 1)
		found := false
		for _, observation := range trial.Observations()[mark:] {
			if observation.Refresh && observation.Key == start.Key {
				if !equalRetailPresentationState(observation.State, start.State, true) {
					t.Fatal("trash voice refresh changed the activation", observation)
				}
				assertRetailPresentationRetainedAge(t, start, observation)
				found = true
			}
		}
		if !found {
			t.Fatal("refresh lost the captured trash voice controller")
		}
	})
}
