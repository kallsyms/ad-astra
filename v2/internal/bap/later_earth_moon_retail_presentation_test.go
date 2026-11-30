package bap

import (
	"testing"
	"testing/synctest"
	"time"
)

// These independent full-registry scopes include narrative, score and delayed
// speech controllers, so an unexpected co-dispatch cannot hide from a case.
func laterEarthMoonRetailScope(registry uint32, last int) []StorySensorKey {
	scope := make([]StorySensorKey, 0, last+1)
	for index := 0; index <= last; index++ {
		scope = append(scope, StorySensorKey{registry, 5, index})
	}
	return scope
}

func laterEarthMoonRetailInput(t *testing.T, segment retailPresentationSegment, id string) retailPresentationInput {
	t.Helper()
	for _, input := range segment.OriginalInputs {
		if input.ID == id {
			return input
		}
	}
	t.Fatalf("missing original later Earth/Moon input %s", id)
	return retailPresentationInput{}
}

func laterEarthMoonRetailAnchor(t *testing.T, segment retailPresentationSegment, registry uint32, index int, frame int) retailPresentationAnchor {
	t.Helper()
	key := StorySensorKey{registry, 5, index}
	var result retailPresentationAnchor
	for _, anchor := range segment.Anchors {
		if anchor.FrameOrder == frame && anchor.Resource.key(t) == key {
			result = anchor
		}
	}
	if result.ID == "" {
		t.Fatalf("missing original later Earth/Moon F5 anchor %v at frame%d", key, frame)
	}
	return result
}

func TestChamberNightRetailFirstCrackUsesOriginalPublicInputOnce(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		retail := loadRetailPresentationSegment(t, "earth-moon-july-brackets.json", "chamber-first-scan")
		player := laterEarthMoonRetailInput(t, retail, "s0:c11:f38736:i53:o13277")
		interact := laterEarthMoonRetailInput(t, retail, "s0:c12:f38737:i113:o15465")
		voice := laterEarthMoonRetailAnchor(t, retail, chamberNightHelper, 10, 38753)
		inner := retailPresentationBytes(t, interact.InnerHex, interact.InnerSHA256, interact.ID)
		incident, err := DecodeStoryIncident(inner[4:])
		if err != nil {
			t.Fatal(err)
		}
		interaction, err := DecodeInteractionIncident(incident)
		if err != nil {
			t.Fatal("original first crack is not a complete interaction", err)
		}
		trial := newRetailPresentationTrial(t, retailPresentationOptions{
			Kind: "chamber-night", Selection: chamberNightSelection,
			Scenes: map[int]int32{1: 16, 2: 16}, OwnerCharacterKey: interaction.Player.CharacterKey,
			CutoffState:    map[string]any{"phase": "scan-cracks"},
			CutoffEvidence: []string{player.ID, "July26 primary/public Current Hellmouth precedes the first native crack; no crack earned at cutoff"},
			OriginUS:       player.TimestampUS,
		})
		scope := laterEarthMoonRetailScope(chamberNightHelper, 23)
		trial.Input(t, 1, player)
		mark := trial.Mark()
		trial.Input(t, 1, interact)
		trial.AssertNone(t, mark, scope...)
		trial.Input(t, 2, interact)
		trial.Assert(t, mark, scope, voice)
		laterEarthMoonAssertFreshAndRefresh(t, trial, mark, voice)
		mark = trial.Mark()
		trial.Input(t, 2, interact)
		trial.AssertNone(t, mark, scope...)
	})
}

// Every baseline authority is independently earlier than the interaction.
// Only the accepted original interaction is allowed to produce new output.
func laterEarthMoonRetailOwner(t *testing.T, input retailPresentationInput) uint64 {
	t.Helper()
	inner := retailPresentationBytes(t, input.InnerHex, input.InnerSHA256, input.ID)
	incident, err := DecodeStoryIncident(inner[4:])
	if err != nil {
		t.Fatal(err)
	}
	interaction, err := DecodeInteractionIncident(incident)
	if err != nil {
		t.Fatal(err)
	}
	return interaction.Player.CharacterKey
}

func laterEarthMoonAssertFreshAndRefresh(t *testing.T, trial *retailPresentationTrial, mark int, voice retailPresentationAnchor) {
	t.Helper()
	var start retailPresentationObservation
	found := false
	for _, observation := range trial.Observations()[mark:] {
		if observation.Key == voice.Resource.key(t) && !observation.Refresh {
			if found {
				t.Fatal("speech published more than once", observation)
			}
			start, found = observation, true
		}
	}
	if !found || voice.Authority.StartTick != int32(voice.HeaderSequence-1) || start.State.StartTick != int32(start.Header-1) {
		t.Fatal("speech did not retain the capture's fresh activation age", voice.ID, start)
	}
	mark = trial.Mark()
	time.Sleep(time.Second) // Virtual time exercises retention without producing a new cue.
	trial.Refresh(t, 1)
	found = false
	for _, observation := range trial.Observations()[mark:] {
		if observation.Key == start.Key && observation.Refresh {
			assertRetailPresentationRetainedAge(t, start, observation)
			if !equalRetailPresentationState(start.State, observation.State, true) {
				t.Fatal("refresh changed speech authority")
			}
			found = true
		}
	}
	if !found {
		t.Fatal("refresh omitted active speech")
	}
}

func TestWorldsGraveRetailConsoleDeployKeepsMusicAge(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		retail := loadRetailPresentationSegment(t, "earth-moon-july-brackets.json", "worlds-grave-terminal")
		player := laterEarthMoonRetailInput(t, retail, "s0:c1:f8397:i5436:o624369")
		interact := laterEarthMoonRetailInput(t, retail, "s0:c1:f8465:i5453:o632422")
		voice := laterEarthMoonRetailAnchor(t, retail, worldsGraveHelper, 14, 8471)
		priorMusic := laterEarthMoonRetailAnchor(t, retail, worldsGraveHelper, 1, 8409)
		trial := newRetailPresentationTrial(t, retailPresentationOptions{
			Kind: "worlds-grave", Selection: worldsGraveSelection, Scenes: map[int]int32{1: 88, 2: 88}, SensorEpochs: map[int]byte{1: 1},
			OwnerCharacterKey: laterEarthMoonRetailOwner(t, interact),
			CutoffState:       map[string]any{"phase": "console", "keyEarned": true, "scene": "", "sceneEpoch": 1, "needsRestore": true, "sceneToRestore": "grave"},
			CutoffEvidence:    []string{player.ID, "Original map11 player and enabled console precede accepted Ghost deploy; key already earned, Ghost not deployed"},
			OriginUS:          player.TimestampUS,
		})
		trial.Input(t, 1, player)
		trial.AdvanceTo(t, priorMusic.TimestampUS)
		prior := trial.PriorSequence(t, 1, priorMusic)
		scope := laterEarthMoonRetailScope(worldsGraveHelper, 17)
		mark := trial.Mark()
		trial.Input(t, 2, interact)
		trial.AssertNone(t, mark, scope...)
		trial.Input(t, 1, interact)
		trial.Assert(t, mark, scope, voice)
		laterEarthMoonAssertFreshAndRefresh(t, trial, mark, voice)
		retained := false
		for _, observation := range trial.Observations()[mark:] {
			if observation.Key == prior.Key && observation.Refresh {
				assertRetailPresentationRetainedAge(t, prior, observation)
				if !equalRetailPresentationState(prior.State, observation.State, true) {
					t.Fatal("unrelated speech changed music authority")
				}
				retained = true
			}
		}
		if !retained {
			t.Fatal("refresh omitted existing music")
		}
		mark = trial.Mark()
		trial.Input(t, 1, interact)
		trial.AssertNone(t, mark, scope...)
	})
}

func TestLastArrayRetailDeployUpdatesMusicAndRetiresStationSpeech(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		retail := loadRetailPresentationSegment(t, "earth-moon-july-brackets.json", "last-array-deploy")
		player := laterEarthMoonRetailInput(t, retail, "s0:c6:f18627:i1968:o291561")
		interact := laterEarthMoonRetailInput(t, retail, "s0:c6:f18648:i1979:o292370")
		priorMusic := laterEarthMoonRetailAnchor(t, retail, 0xf9e600a7, 19, 17713)
		trial := newRetailPresentationTrial(t, retailPresentationOptions{
			Kind: "last-array", Selection: lastArraySelection, Scenes: map[int]int32{1: 72, 2: 72}, SensorEpochs: map[int]byte{1: 1},
			OwnerCharacterKey: laterEarthMoonRetailOwner(t, interact),
			CutoffState:       map[string]any{"phase": "terminal", "ready": true, "recoveredGhosts": 3, "stationCleared": true},
			CutoffEvidence:    []string{player.ID, "Original map9 player, station speech and enabled terminal precede first deploy in this epoch"},
			OriginUS:          priorMusic.TimestampUS,
		})
		music := trial.PriorSequence(t, 1, priorMusic)
		for _, index := range []int{7, 8, 9} {
			trial.PriorSequence(t, 1, laterEarthMoonRetailAnchor(t, retail, 0xf9e600a7, index, 17713))
		}
		trial.Input(t, 1, player)
		scope := laterEarthMoonRetailScope(0xf9e600a7, 21)
		mark := trial.Mark()
		trial.Input(t, 2, interact)
		trial.AssertNone(t, mark, scope...)
		trial.Input(t, 1, interact)
		var expected []retailPresentationAnchor
		for _, anchor := range retail.Anchors {
			if anchor.FrameOrder == 18653 {
				expected = append(expected, anchor)
			}
		}
		trial.Assert(t, mark, scope, expected...)
		voice := laterEarthMoonRetailAnchor(t, retail, 0xf9e600a7, 10, 18653)
		updatedMusic := laterEarthMoonRetailAnchor(t, retail, 0xf9e600a7, 19, 18653)
		if priorMusic.Authority.StartTick != updatedMusic.Authority.StartTick || priorMusic.HeaderSequence >= updatedMusic.HeaderSequence {
			t.Fatal("retail music update no longer proves retained native age")
		}
		laterEarthMoonAssertFreshAndRefresh(t, trial, mark, voice)
		found := false
		for _, observation := range trial.Observations()[mark:] {
			if observation.Key == music.Key {
				assertRetailPresentationRetainedAge(t, music, observation)
				if len(observation.State.Arguments) != 1 || observation.State.Arguments[0] != 15 {
					t.Fatal("deploy/refresh lost captured music parameter", observation)
				}
				found = true
			}
		}
		if !found {
			t.Fatal("deploy omitted retained music")
		}
		stopped := make(map[int]bool)
		for _, observation := range trial.Observations()[mark:] {
			if observation.Key.Key == lastArrayPresentation && observation.Key.Index >= 7 && observation.Key.Index <= 9 {
				if observation.State.Marker != SequenceStoppedMarker || observation.State.StartTick != -1 {
					t.Fatal("station speech remained live", observation)
				}
				if observation.Refresh {
					stopped[observation.Key.Index] = true
				}
			}
		}
		if len(stopped) != 3 {
			t.Fatal("refresh lost a station speech stop", stopped)
		}
		mark = trial.Mark()
		trial.Input(t, 1, interact)
		trial.AssertNone(t, mark, scope...)
	})
}
