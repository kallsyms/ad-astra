package bap

import (
	"encoding/hex"
	"testing"
	"testing/synctest"
	"time"
)

// These are bounded, already earned retail cutoffs. The original F12 admits
// their native Current; the real script then restores the preceding gameplay
// phase before the original Ghost request and complete object getter are fed.
// They do not reconstruct earlier kills, pickups or travel from elapsed time.
func venusMarsRetailPriorPlayer(t *testing.T, segment retailPresentationSegment, before int64, mapBubble int32) retailPresentationInput {
	t.Helper()
	var selected retailPresentationInput
	for _, input := range segment.OriginalInputs {
		if input.Kind != SAKind06 || input.TimestampUS >= before || input.TimestampUS <= selected.TimestampUS {
			continue
		}
		body, err := hex.DecodeString(input.SchemaHex)
		if err != nil {
			t.Fatal(err)
		}
		update, err := DecodeStorySense(body)
		if err != nil {
			t.Fatal("complete original prior feedback", input.ID, err)
		}
		for _, record := range update.Records {
			if record.Sensor == (StorySensorKey{storyCommonRegistry, 12, 5}) && record.PlayerState != nil &&
				record.PlayerState.Core.ContentOrdinal == mapBubble &&
				record.PlayerState.Core.Ready() && record.PlayerState.Core.Started() {
				selected = input
			}
		}
	}
	if selected.ID == "" {
		t.Fatal("retail cutoff lacks its original current-map Ready/Started", segment.ID)
	}
	return selected
}

func venusMarsRetailFrameInputs(t *testing.T, segment retailPresentationSegment, frame int) []retailPresentationInput {
	t.Helper()
	var inputs []retailPresentationInput
	for _, input := range segment.OriginalInputs {
		if input.FrameOrder == frame && (input.Kind == SAIncident || input.Kind == SAKind06) {
			inputs = append(inputs, input)
		}
	}
	if len(inputs) < 3 {
		t.Fatal("retail Ghost boundary lost the incident pair or complete getter", segment.ID, frame)
	}
	return inputs
}

func venusMarsRetailAnchor(t *testing.T, segment retailPresentationSegment, frame int, key StorySensorKey) retailPresentationAnchor {
	t.Helper()
	for _, anchor := range segment.Anchors {
		if anchor.FrameOrder == frame && anchor.Resource.key(t) == key {
			return anchor
		}
	}
	t.Fatal("missing independent retail controller", segment.ID, frame, key)
	return retailPresentationAnchor{}
}

func venusMarsRetailEyeGuardCutoff(t *testing.T, segment retailPresentationSegment, before int64) []string {
	t.Helper()
	var positive, zero string
	var liveSequence uint32
	for _, input := range segment.OriginalInputs {
		if input.Kind != SAKind06 || input.TimestampUS >= before {
			continue
		}
		body, err := hex.DecodeString(input.SchemaHex)
		if err != nil {
			t.Fatal(err)
		}
		update, err := DecodeStorySense(body)
		if err != nil {
			t.Fatal(err)
		}
		for _, record := range update.Records {
			if record.Sensor != (StorySensorKey{gateLordCitadel, 1, 19}) || record.NativeFields[6] != 1 {
				continue
			}
			count, present := record.NativeFields[3]
			if present && count > 0 {
				positive, liveSequence = input.ID, record.Sequence
			} else if present && count == 0 && liveSequence > 0 && record.Sequence > liveSequence {
				zero = input.ID
			}
		}
	}
	if positive == "" || zero == "" {
		t.Fatal("Eye cutoff lacks the exact minotaur group's original positive-to-zero evidence")
	}
	return []string{positive, zero}
}

func venusMarsRetailGhostInput(t *testing.T, trial *retailPresentationTrial, role, mark int, scope []StorySensorKey, inputs []retailPresentationInput) {
	t.Helper()
	targetFound := false
	for _, input := range inputs {
		if input.Kind == SAIncident {
			body, err := hex.DecodeString(input.SchemaHex)
			if err != nil {
				t.Fatal(err)
			}
			incident, err := DecodeStoryIncident(body)
			if err != nil {
				t.Fatal("original Ghost incident", input.ID, err)
			}
			if len(incident.Events) == 1 && incident.Events[0] == IncidentGhostInteractionTarget {
				// Target and object feedback share a captured compound timestamp.
				// Their order does not establish a mandatory getter-first rule.
				trial.AssertNone(t, mark, scope...)
				targetFound = true
			}
		}
		trial.Input(t, role, input)
	}
	if !targetFound {
		t.Fatal("original input bracket lacks its target-bearing Ghost event")
	}
}

func assertVenusMarsRetailFreshVoice(t *testing.T, trial *retailPresentationTrial, mark int, anchor retailPresentationAnchor, input retailPresentationInput) {
	t.Helper()
	if anchor.Authority.StartTick != int32(anchor.HeaderSequence-1) {
		t.Fatal("retail voice is retained authority rather than a fresh activation", anchor.ID)
	}
	for _, observation := range trial.Observations()[mark:] {
		if observation.Key != anchor.Resource.key(t) || observation.Refresh {
			continue
		}
		if observation.State.StartTick != int32(observation.Header-1) {
			t.Fatal("fresh voice lost its actual publication-clock sample", anchor.ID, observation)
		}
		// The upper bound is the independently observed response bracket, not
		// a new production delay. Original authored sequences keep their own
		// internal delays; no capture travel interval becomes a timer.
		fromInput := observation.At - time.Duration(input.TimestampUS-trial.originUS)*time.Microsecond
		upper := time.Duration(anchor.TimestampUS-input.TimestampUS)*time.Microsecond + sensorClockTick
		if fromInput < 0 || fromInput > upper {
			t.Fatal("voice crossed its original input-relative response bracket", anchor.ID, fromInput, upper)
		}
	}
}

func TestVenusMarsRetailIshtarAnalysisUsesOriginalGhostInput(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		segment := loadRetailPresentationSegment(t, "ishtar-brackets.json", "ishtar-analysis-repeats")
		inputs := venusMarsRetailFrameInputs(t, segment, 16235)
		prior := venusMarsRetailPriorPlayer(t, segment, inputs[0].TimestampUS, 21)
		key := StorySensorKey{0x7e8804eb, 5, 11}
		anchor := venusMarsRetailAnchor(t, segment, 16241, key)
		trial := newRetailPresentationTrial(t, retailPresentationOptions{
			Kind: "ishtar-collective", Selection: ishtarCollectiveSelection, Scenes: map[int]int32{1: 168},
			OwnerCharacterKey: 0x200000000ef35ec8, OriginUS: prior.TimestampUS,
			CutoffState:    map[string]any{"phase": "analyze", "scene": "", "ready": true, "coreRecovered": true},
			CutoffEvidence: []string{prior.ID, "retail16180: F16 phase02/map21 and enabled analyze object; upstream core recovery is outside this cutoff"},
		})
		trial.Input(t, 1, prior)
		mark := trial.Mark()
		venusMarsRetailGhostInput(t, trial, 1, mark, []StorySensorKey{key}, inputs)
		trial.Assert(t, mark, []StorySensorKey{key}, anchor)
		assertVenusMarsRetailFreshVoice(t, trial, mark, anchor, inputs[0])
		mark = trial.Mark()
		for _, input := range inputs {
			trial.Input(t, 1, input)
		}
		trial.AssertNone(t, mark, key)
	})
}

func TestVenusMarsRetailEyeScanAcknowledgesBeforeUnresolvedRouteLine(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		segment := loadRetailPresentationSegment(t, "venus-mars-brackets.json", "eye-conflux-output-gap")
		inputs := venusMarsRetailFrameInputs(t, segment, 31865)
		prior := venusMarsRetailPriorPlayer(t, segment, inputs[0].TimestampUS, 4)
		guardEvidence := venusMarsRetailEyeGuardCutoff(t, segment, inputs[0].TimestampUS)
		key, later := StorySensorKey{0x3854b365, 5, 8}, StorySensorKey{0x3854b365, 5, 9}
		anchor := venusMarsRetailAnchor(t, segment, 31874, key)
		trial := newRetailPresentationTrial(t, retailPresentationOptions{
			Kind: "eye-of-a-gate-lord", Selection: eyeGateLordSelection, Scenes: map[int]int32{1: 32, 2: 32},
			OwnerCharacterKey: 0x200000000ef35ec8, OriginUS: prior.TimestampUS,
			CutoffState:    map[string]any{"phase": "scan-node", "scene": "", "clearedGroups": map[string]any{"conflux-guards": true}},
			CutoffEvidence: append(guardEvidence, prior.ID, "retail public scan object e7880c24:F4:41 is already enabled; earlier combat input is outside this cutoff"),
		})
		trial.Input(t, 1, prior)
		mark := trial.Mark()
		venusMarsRetailGhostInput(t, trial, 2, mark, []StorySensorKey{key, later}, inputs)
		trial.Assert(t, mark, []StorySensorKey{key, later}, anchor)
		assertVenusMarsRetailFreshVoice(t, trial, mark, anchor, inputs[0])
		mark = trial.Mark()
		for _, input := range inputs {
			trial.Input(t, 2, input)
		}
		trial.AssertNone(t, mark, key, later)
	})
}

func TestRetailPresentationAuxiliaryCutoffRetainsOwnershipGuards(t *testing.T) {
	t.Parallel()
	for _, missing := range []string{"membership reference", "public scene owner"} {
		t.Run(missing, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				segment := loadRetailPresentationSegment(t, "venus-mars-brackets.json", "eye-conflux-output-gap")
				inputs := venusMarsRetailFrameInputs(t, segment, 31865)
				trial := newRetailPresentationTrial(t, retailPresentationOptions{
					Kind: "eye-of-a-gate-lord", Selection: eyeGateLordSelection, Scenes: map[int]int32{1: 32, 2: 32},
					OwnerCharacterKey: 0x200000000ef35ec8, OriginUS: inputs[0].TimestampUS,
				})
				session := trial.sessions[2]
				core := session.selectedCore
				reference, committed := core.sceneReference(session.restorationWire())
				slot, found := core.localMembershipGroup()
				if !found || !committed || reference == nil || reference.Index != 32 ||
					core.Membership.Slots[slot].Authority.Current.Peer.Owner != core.Join.ServiceToken || core.PublicWorld == nil {
					t.Fatal("declared auxiliary cutoff did not retain an admitted owner and Current")
				}
				if missing == "membership reference" {
					core.Membership.Slots[slot].Authority.Current = nil
					core.Membership.Slots[slot].Authority.Requested = nil
					core.AuxiliaryScene = nil
				} else {
					core.PublicWorld.mu.Lock()
					delete(core.PublicWorld.Owners, 32)
					core.PublicWorld.mu.Unlock()
				}
				mark, before := trial.Mark(), len(core.Senses)
				for _, input := range inputs {
					if input.Kind != SAKind06 {
						continue
					}
					_, request := trial.request(t, 2, input)
					if _, err := session.destinationCoreSensorFeedback(request); err == nil {
						t.Fatal("complete original public feedback escaped its ownership guard", missing)
					}
				}
				if len(core.Senses) != before {
					t.Fatal("rejected original batch partially committed observations", missing)
				}
				trial.AssertNone(t, mark, StorySensorKey{0x3854b365, 5, 8}, StorySensorKey{0x3854b365, 5, 9})
			})
		})
	}
}

func TestVenusMarsRetailSpireWakeRetainsMusicAgeBeforeVoice(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		segment := loadRetailPresentationSegment(t, "venus-mars-brackets.json", "garden-spire-wake")
		inputs := venusMarsRetailFrameInputs(t, segment, 59855)
		priorPlayer := venusMarsRetailPriorPlayer(t, segment, inputs[0].TimestampUS, 28)
		music, voice, premature := StorySensorKey{gardensSpireNarrative, 5, 1}, StorySensorKey{gardensSpireNarrative, 5, 30}, StorySensorKey{gardensSpireNarrative, 5, 32}
		priorAnchor := venusMarsRetailAnchor(t, segment, 59796, music)
		mask := venusMarsRetailAnchor(t, segment, 59857, music)
		line := venusMarsRetailAnchor(t, segment, 59866, voice)
		if mask.Authority.StartTick != priorAnchor.Authority.StartTick || mask.Authority.Marker != priorAnchor.Authority.Marker {
			t.Fatal("retail music change no longer proves retained activation")
		}
		trial := newRetailPresentationTrial(t, retailPresentationOptions{
			Kind: "gardens-spire", Selection: marsGardensSpireActivity, Scenes: map[int]int32{1: 224},
			OwnerCharacterKey: 0x200000000ef35ec8, OriginUS: priorPlayer.TimestampUS,
			CutoffState:    map[string]any{"phase": "wake", "scene": "", "gateScanned": true, "warbaseReached": true, "prebossCleared": true, "ascended": true},
			CutoffEvidence: []string{priorPlayer.ID, priorAnchor.ID, "retail59796: F16 phase_8_warbase/map28; preceding mask1 start and upstream encounter proof are outside this cutoff"},
		})
		trial.Input(t, 1, priorPlayer)
		prior := trial.PriorSequence(t, 1, priorAnchor)
		if prior.Header-uint32(prior.State.StartTick) != priorAnchor.HeaderSequence-uint32(priorAnchor.Authority.StartTick) {
			t.Fatal("normalizing the cutoff changed native music age")
		}
		mark := trial.Mark()
		venusMarsRetailGhostInput(t, trial, 1, mark, []StorySensorKey{music, voice, premature}, inputs)
		trial.Assert(t, mark, []StorySensorKey{music, voice, premature}, mask, line)
		assertVenusMarsRetailFreshVoice(t, trial, mark, line, inputs[0])
		var updated retailPresentationObservation
		for _, observation := range trial.Observations()[mark:] {
			if observation.Key == music {
				updated = observation
			}
		}
		assertRetailPresentationRetainedAge(t, prior, updated)
		mark = trial.Mark()
		for _, input := range inputs {
			trial.Input(t, 1, input)
		}
		trial.AssertNone(t, mark, music, voice, premature)
		trial.Refresh(t, 1)
		refreshed := false
		for _, observation := range trial.Observations()[mark:] {
			if observation.Key == music && observation.Refresh {
				assertRetailPresentationRetainedAge(t, updated, observation)
				refreshed = true
			}
		}
		if !refreshed {
			t.Fatal("ordinary refresh omitted the earned music state")
		}
	})
}

func TestVenusMarsRetailExclusionVentAndControlKeepSeparateVoices(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		segment := loadRetailPresentationSegment(t, "venus-mars-brackets.json", "exclusion-vent-control")
		vent := venusMarsRetailFrameInputs(t, segment, 38307)
		control := venusMarsRetailFrameInputs(t, segment, 38376)
		prior := venusMarsRetailPriorPlayer(t, segment, vent[0].TimestampUS, 18)
		ventKey, controlKey := StorySensorKey{0x11b7a83e, 5, 8}, StorySensorKey{0x11b7a83e, 5, 11}
		trial := newRetailPresentationTrial(t, retailPresentationOptions{
			Kind: "exclusion-zone", Selection: marsExclusionZoneActivity, Scenes: map[int]int32{1: 144},
			OwnerCharacterKey: 0x200000000ef35ec8, OriginUS: prior.TimestampUS,
			CutoffState:    map[string]any{"phase": "vent", "scene": ""},
			CutoffEvidence: []string{prior.ID, "retail playable144 and vent enabled before38307; original F6 admission is outside this cutoff"},
		})
		trial.Input(t, 1, prior)
		for _, stage := range []struct {
			inputs []retailPresentationInput
			frame  int
			key    StorySensorKey
		}{{vent, 38318, ventKey}, {control, 38383, controlKey}} {
			anchor := venusMarsRetailAnchor(t, segment, stage.frame, stage.key)
			mark := trial.Mark()
			venusMarsRetailGhostInput(t, trial, 1, mark, []StorySensorKey{ventKey, controlKey}, stage.inputs)
			trial.Assert(t, mark, []StorySensorKey{ventKey, controlKey}, anchor)
			assertVenusMarsRetailFreshVoice(t, trial, mark, anchor, stage.inputs[0])
			mark = trial.Mark()
			for _, input := range stage.inputs {
				trial.Input(t, 1, input)
			}
			trial.AssertNone(t, mark, ventKey, controlKey)
		}
	})
}

func TestVenusMarsRetailStrangerSensorsUseOriginalPublicInput(t *testing.T) {
	t.Parallel()
	for _, scenario := range []struct {
		name, segment, phase           string
		inputFrame, outputFrame, index int
	}{
		{"first sensor", "strangers-call-public-interaction", "sensor_1", 61815, 61821, 9},
		{"second sensor", "strangers-call-second-sensor-gap", "sensor_2", 62404, 62410, 11},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				segment := loadRetailPresentationSegment(t, "earth-moon-july-brackets.json", scenario.segment)
				inputs := venusMarsRetailFrameInputs(t, segment, scenario.inputFrame)
				prior := venusMarsRetailPriorPlayer(t, segment, inputs[0].TimestampUS, 20)
				key := StorySensorKey{0x529d4bdc, 5, scenario.index}
				scope := []StorySensorKey{{0x529d4bdc, 5, 9}, {0x529d4bdc, 5, 11}, {0x529d4bdc, 5, 12}}
				anchor := venusMarsRetailAnchor(t, segment, scenario.outputFrame, key)
				trial := newRetailPresentationTrial(t, retailPresentationOptions{
					Kind: "a-strangers-call", Selection: DirectorSelection{0xcaa57e48, directorActivityTypeStory},
					Scenes: map[int]int32{1: 160, 2: 160}, OwnerCharacterKey: 0x200000000ef35ec8, OriginUS: prior.TimestampUS,
					CutoffState:    map[string]any{"phase": scenario.phase, "scene": "", "ready": true},
					CutoffEvidence: []string{prior.ID, "original public object is already enabled in the coastal sensor phase; earlier intro and travel are outside this cutoff"},
				})
				trial.Input(t, 1, prior)
				mark := trial.Mark()
				venusMarsRetailGhostInput(t, trial, 2, mark, scope, inputs)
				trial.Assert(t, mark, scope, anchor)
				assertVenusMarsRetailFreshVoice(t, trial, mark, anchor, inputs[0])
				mark = trial.Mark()
				for _, input := range inputs {
					trial.Input(t, 2, input)
				}
				trial.AssertNone(t, mark, scope...)
			})
		})
	}
}
