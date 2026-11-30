package bap

import (
	"encoding/json"
	"slices"
	"testing"
	"testing/synctest"
	"time"
)

func earthMoonRetailTickInterval(t *testing.T, segment retailPresentationSegment) time.Duration {
	t.Helper()
	var interval time.Duration
	for _, boundary := range segment.Boundaries {
		var record struct {
			ID          string `json:"id"`
			Type        string `json:"type"`
			InnerHex    string `json:"inner_hex"`
			InnerSHA256 string `json:"inner_sha256"`
		}
		if err := json.Unmarshal(boundary, &record); err != nil {
			t.Fatal(err)
		}
		if record.Type != "original_world_globals" {
			continue
		}
		body := retailPresentationBytes(t, record.InnerHex, record.InnerSHA256, record.ID)
		world, err := ParseWorldGlobalsState(body)
		if err != nil || world.TickIntervalMilliseconds <= 0 {
			t.Fatal("original S02 did not qualify its owning clock", record.ID, err)
		}
		current := time.Duration(float64(world.TickIntervalMilliseconds) * float64(time.Millisecond))
		if interval != 0 && interval != current {
			t.Fatal("retail segment changes clock interval", segment.ID)
		}
		interval = current
	}
	if interval == 0 {
		t.Fatal("retail segment has no original S02 clock", segment.ID)
	}
	return interval
}

func earthMoonDarkBeyondPlayableCutoff(t *testing.T, segment retailPresentationSegment) (int64, []string) {
	t.Helper()
	retired := earthMoonRetailIncident(t, segment, 488, IncidentCinematicRetired)
	inner := retailPresentationBytes(t, retired.InnerHex, retired.InnerSHA256, retired.ID)
	incident, err := DecodeStoryIncident(inner[4:])
	if err != nil {
		t.Fatal(err)
	}
	retirement, err := DecodeCinematicIncident(incident)
	if err != nil || retirement.Sensor.Registry != darkBeyondMission || retirement.Sensor.Family != 6 {
		t.Fatal("cutoff lacks original intro retirement", retired.ID, err)
	}
	var currentID string
	for _, input := range segment.OriginalInputs {
		if input.Kind != SAClientAuthoritativeDataUpdate || input.FrameOrder <= retired.FrameOrder || input.FrameOrder >= 535 {
			continue
		}
		inner := retailPresentationBytes(t, input.InnerHex, input.InnerSHA256, input.ID)
		authority, valid := decodeWorldAuthority(inner[4:])
		if !valid {
			t.Fatal("original playable authority did not decode", input.ID)
		}
		if requested := authority.Requested; requested != nil && requested.Index == 8 && requested.Hash == 0x87875158 {
			currentID = input.ID
		}
	}
	for _, output := range segment.OriginalOutputs {
		if output.FrameOrder != 535 || currentID == "" {
			continue
		}
		body := retailPresentationBytes(t, output.InnerHex, output.InnerSHA256, output.ID)
		stream, err := parseSensorInitializationRecords(body)
		if err != nil || !stream.Header.StreamStart {
			t.Fatal("cutoff lacks original playable constructor", output.ID, err)
		}
		for _, record := range stream.Records {
			if record.Key.Key == darkBeyondAccelerator {
				return output.TimestampUS, []string{retired.ID, currentID, output.ID,
					"native cutoff after actual intro retirement and playable8 constructor; cinematic lifecycle is covered separately"}
			}
		}
	}
	t.Fatal("original post-retirement playable8 cutoff is unqualified")
	return 0, nil
}

func earthMoonRetailInput(t *testing.T, segment retailPresentationSegment, frame int, kind SelectedAccountKind) retailPresentationInput {
	t.Helper()
	var matches []retailPresentationInput
	for _, input := range segment.OriginalInputs {
		if input.FrameOrder == frame && input.Kind == kind {
			matches = append(matches, input)
		}
	}
	if len(matches) != 1 {
		t.Fatalf("original input frame%d/kind%d has %d matches in %s", frame, kind, len(matches), segment.ID)
	}
	return matches[0]
}

func earthMoonRetailPlayerInput(t *testing.T, segment retailPresentationSegment, frame int) retailPresentationInput {
	t.Helper()
	for _, input := range segment.OriginalInputs {
		if input.FrameOrder != frame || input.Kind != SAKind06 {
			continue
		}
		inner := retailPresentationBytes(t, input.InnerHex, input.InnerSHA256, input.ID)
		if len(inner) < 4 {
			t.Fatal("original player report lacks its selector", input.ID)
		}
		update, err := DecodeStorySense(inner[4:])
		if err != nil {
			t.Fatal("original player report did not decode", input.ID, err)
		}
		for _, record := range update.Records {
			if record.PlayerState != nil {
				return input
			}
		}
	}
	t.Fatal("original owned player report absent", segment.ID, frame)
	return retailPresentationInput{}
}

func earthMoonRetailCurrentInput(t *testing.T, segment retailPresentationSegment, connection int, index int32, before int) retailPresentationInput {
	t.Helper()
	for _, input := range segment.OriginalInputs {
		if input.Kind != SAClientAuthoritativeDataUpdate || input.ConnIndex != connection || input.FrameOrder >= before {
			continue
		}
		inner := retailPresentationBytes(t, input.InnerHex, input.InnerSHA256, input.ID)
		if len(inner) < 4 {
			t.Fatal("original authority lacks its selector", input.ID)
		}
		authority, valid := decodeWorldAuthority(inner[4:])
		if !valid {
			t.Fatal("original authority did not decode", input.ID)
		}
		if authority.Current != nil && authority.Current.Index == index {
			return input
		}
	}
	t.Fatal("no original committed Current for cutoff", segment.ID, connection, index)
	return retailPresentationInput{}
}

func earthMoonRetailIncident(t *testing.T, segment retailPresentationSegment, frame int, event uint16) retailPresentationInput {
	t.Helper()
	for _, input := range segment.OriginalInputs {
		if input.FrameOrder != frame || input.Kind != SAIncident {
			continue
		}
		inner := retailPresentationBytes(t, input.InnerHex, input.InnerSHA256, input.ID)
		if len(inner) < 4 {
			t.Fatal("original incident lacks its selector", input.ID)
		}
		incident, err := DecodeStoryIncident(inner[4:])
		if err == nil && len(incident.Events) == 1 && incident.Events[0] == event {
			return input
		}
	}
	t.Fatal("original incident absent", segment.ID, frame, event)
	return retailPresentationInput{}
}

func earthMoonRetailAnchors(t *testing.T, segment retailPresentationSegment, frame int, registry uint32) []retailPresentationAnchor {
	t.Helper()
	var anchors []retailPresentationAnchor
	for _, anchor := range segment.Anchors {
		if anchor.FrameOrder == frame && anchor.Resource.key(t).Key == registry {
			anchors = append(anchors, anchor)
		}
	}
	if len(anchors) == 0 {
		t.Fatal("original F5 publication absent", segment.ID, frame)
	}
	return anchors
}

func earthMoonRetailScope(t *testing.T, segment retailPresentationSegment, registry uint32) []StorySensorKey {
	t.Helper()
	var scope []StorySensorKey
	for _, anchor := range segment.Anchors {
		key := anchor.Resource.key(t)
		if key.Key == registry && !slices.Contains(scope, key) {
			scope = append(scope, key)
		}
	}
	return scope
}

func earthMoonAssertRetailNativeAge(t *testing.T, trial *retailPresentationTrial, mark int, anchors []retailPresentationAnchor) {
	t.Helper()
	for _, anchor := range anchors {
		expected := anchor.Authority.state(t)
		if expected.Marker == SequenceStoppedMarker {
			continue
		}
		matched := false
		for _, observation := range trial.Observations()[mark:] {
			if observation.Refresh || observation.Key != anchor.Resource.key(t) {
				continue
			}
			wantAge := int64(anchor.HeaderSequence) - int64(expected.StartTick)
			actualAge := int64(observation.Header) - int64(observation.State.StartTick)
			if actualAge != wantAge {
				t.Fatalf("original %s activation age %d ticks, serving age %d", anchor.ID, wantAge, actualAge)
			}
			matched = true
			break
		}
		if !matched {
			t.Fatal("no successful publication for original activation", anchor.ID)
		}
	}
}

func earthMoonAssertRetailColdConstructor(t *testing.T, trial *retailPresentationTrial, segment retailPresentationSegment, scene int32, watched []StorySensorKey, before int) {
	t.Helper()
	// Legacy defaults need not have entries in the sparse typed-authority map.
	// Compare the actual scene constructor assembled for publication instead.
	body, err := trial.sessions[1].selectedCore.buildDestinationSensorSnapshot(scene, true, true)
	if err != nil {
		t.Fatal(err)
	}
	stream, err := parseSensorInitializationRecords(body)
	if err != nil {
		t.Fatal(err)
	}
	actual := make(map[StorySensorKey]SequenceSensorState)
	for _, record := range stream.Records {
		if !slices.Contains(watched, record.Key) {
			continue
		}
		state, err := decodeRetailPresentationSequence(record.initialSensorRecord)
		if err != nil {
			t.Fatal(err)
		}
		actual[record.Key] = state
	}
	checked := make(map[StorySensorKey]bool)
	for _, anchor := range segment.Anchors {
		key := anchor.Resource.key(t)
		if anchor.FrameOrder >= before || anchor.Authority.Marker != SequenceStoppedMarker || !slices.Contains(watched, key) {
			continue
		}
		state, exists := actual[key]
		if !exists || !equalRetailPresentationState(state, anchor.Authority.state(t), true) {
			t.Fatal("cold constructor wire differs from original stopped authority", anchor.ID, state, anchor.Authority.state(t))
		}
		checked[key] = true
	}
	if len(checked) != len(watched) {
		t.Fatal("startup case lacks an original cold authority control", len(checked), len(watched))
	}
}

// Guardian's first weapon is produced by its Go serving handler, rather than
// activity.input. This checks the real grant/retry publication separately from
// the unresolved original pickup-to-speech delay; it does not replace that
// missing end-to-end timing case with a script dispatch.
func earthMoonAssertGuardianRetailPair(t *testing.T, batch outboundBatch) {
	t.Helper()
	retail := loadRetailPresentationSegment(t, "guardian-brackets.json", "guardian-weapon-pickup")
	anchors := earthMoonRetailAnchors(t, retail, 1238, 0x3c2f5ed5)
	var actual []retailPresentationObservation
	for _, row := range feedbackBatchRows(t, batch) {
		if row.RowKind != SASensorAuthUpdate {
			continue
		}
		stream, err := parseSensorInitializationRecords(row.Body)
		if err != nil {
			t.Fatal(err)
		}
		for _, record := range stream.Records {
			if record.Key.Key != 0x3c2f5ed5 || record.Key.Variant != 5 {
				continue
			}
			state, err := decodeRetailPresentationSequence(record.initialSensorRecord)
			if err != nil {
				t.Fatal(err)
			}
			actual = append(actual, retailPresentationObservation{Header: stream.Header.Sequence, Key: record.Key, State: state})
		}
	}
	if len(actual) != len(anchors) {
		t.Fatal("weapon grant omitted an original paired controller", actual, anchors)
	}
	for index, anchor := range anchors {
		state := anchor.Authority.state(t)
		if actual[index].Key != anchor.Resource.key(t) || !equalRetailPresentationState(actual[index].State, state, false) ||
			int64(actual[index].Header)-int64(actual[index].State.StartTick) != int64(anchor.HeaderSequence)-int64(state.StartTick) {
			t.Fatal("real grant publication differs from original paired controller", anchor.ID, actual[index])
		}
	}
}

func TestEarthMoonRetailDarkWithinWizardWarningVolume(t *testing.T) {
	t.Parallel()
	for _, phase := range []string{"enter_hive", "combat"} {
		t.Run(phase, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				retail := loadRetailPresentationSegment(t, "initial-brackets.json", "dark-within-wizard-warning")
				trigger := earthMoonRetailInput(t, retail, 47321, SAIncident)
				prior := earthMoonRetailPlayerInput(t, retail, 47311)
				anchors := earthMoonRetailAnchors(t, retail, 47324, 0x8bd80dbe)
				scope := earthMoonRetailScope(t, retail, 0x8bd80dbe)
				trial := newRetailPresentationTrial(t, retailPresentationOptions{
					Kind: "dark-within", Selection: darkWithinActivity, Scenes: map[int]int32{1: 64},
					OwnerCharacterKey: 0x200000000ef35ec8,
					CutoffState:       map[string]any{"phase": phase, "scene": "lunar", "sceneEpoch": 1, "observationEpoch": 0},
					CutoffEvidence:    []string{prior.ID, "retail46345 Ghost completion and46827 Hive objective precede47321; enter_hive is the negative phase control"},
					OriginUS:          prior.TimestampUS,
				})
				trial.Observe(t, 1, prior)
				mark := trial.Mark()
				trial.AssertNone(t, mark, scope...)
				trial.Input(t, 1, trigger)
				if phase != "combat" {
					trial.AssertNone(t, mark, scope...)
					return
				}
				trial.Assert(t, mark, scope, anchors...)
				earthMoonAssertRetailNativeAge(t, trial, mark, anchors)
				var published []retailPresentationObservation
				for _, observation := range trial.Observations()[mark:] {
					if slices.Contains(scope, observation.Key) {
						published = append(published, observation)
					}
				}
				mark = trial.Mark()
				trial.Input(t, 1, trigger)
				trial.AssertNone(t, mark, scope...)
				time.Sleep(time.Second)
				trial.Refresh(t, 1)
				for _, observation := range trial.Observations()[mark:] {
					if observation.Key != anchors[0].Resource.key(t) || !observation.Refresh {
						continue
					}
					if !equalRetailPresentationState(observation.State, published[0].State, true) {
						t.Fatal("duplicate volume or refresh replayed Wizard warning", observation)
					}
					assertRetailPresentationRetainedAge(t, published[0], observation)
					return
				}
				t.Fatal("actual refresh omitted the retained warning controller")
			})
		})
	}
}

func TestEarthMoonRetailStartupSeparatesLandingPresentation(t *testing.T) {
	t.Parallel()
	for _, sample := range []struct {
		kind                                     string
		selection                                DirectorSelection
		registry                                 uint32
		ready, started, firstFrame, landingFrame int
	}{
		{"restoration", restorationActivity, 0x0de80b0d, 2125, 2210, 2221, 2254},
		{"dark-within", darkWithinActivity, 0x8bd80dbe, 44956, 44997, 45006, 45040},
		{"warmind", warmindActivity, 0x82945a01, 55082, 55122, 55125, 55169},
		{"dark-beyond", moonDarkBeyondActivity, 0xd66ce681, 415, 434, 561, 576},
	} {
		t.Run(sample.kind, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				filename, scene := "initial-brackets.json", int32(56)
				if sample.kind == "dark-beyond" {
					filename, scene = "dark-beyond-brackets.json", 8
				}
				retail := loadRetailPresentationSegment(t, filename, sample.kind+"-startup")
				ready := earthMoonRetailPlayerInput(t, retail, sample.ready)
				started := earthMoonRetailPlayerInput(t, retail, sample.started)
				initial := earthMoonRetailAnchors(t, retail, sample.firstFrame, sample.registry)
				landing := earthMoonRetailAnchors(t, retail, sample.landingFrame, sample.registry)
				scope := earthMoonRetailScope(t, retail, sample.registry)
				tick := earthMoonRetailTickInterval(t, retail)
				captureTicks := landing[0].Authority.StartTick - initial[0].Authority.StartTick
				if captureTicks <= 0 || len(landing) != 1 {
					t.Fatal("original landing does not establish a separate activation", retail.ID)
				}
				interval := time.Duration(captureTicks) * tick
				evidence := []string{ready.ID, "original Current56 and initial lifetime precede first native Ready; no gameplay progression seeded"}
				origin := ready.TimestampUS
				if sample.kind == "dark-beyond" {
					origin, evidence = earthMoonDarkBeyondPlayableCutoff(t, retail)
				}
				trial := newRetailPresentationTrial(t, retailPresentationOptions{
					Kind: sample.kind, Selection: sample.selection, Scenes: map[int]int32{1: scene}, Startup: true,
					CutoffState:    map[string]any{"phase": "loading"},
					CutoffEvidence: evidence,
					OriginUS:       origin,
				})
				var coldScope []StorySensorKey
				for _, anchor := range append(slices.Clone(initial), landing...) {
					coldScope = append(coldScope, anchor.Resource.key(t))
				}
				if sample.kind == "dark-within" {
					warning := loadRetailPresentationSegment(t, "initial-brackets.json", "dark-within-wizard-warning")
					for _, anchor := range earthMoonRetailAnchors(t, warning, 47324, sample.registry) {
						coldScope = append(coldScope, anchor.Resource.key(t))
					}
				}
				earthMoonAssertRetailColdConstructor(t, trial, retail, scene, coldScope, sample.firstFrame)
				mark := trial.Mark()
				if sample.kind == "dark-beyond" {
					// Retired488 and playable constructor535 qualify this native
					// cutoff. Original434 is retained readiness from the movie's
					// same map ordinal, rather than a newly fabricated player report.
					trial.Observe(t, 1, ready)
					trial.Observe(t, 1, started)
					core := trial.sessions[1].selectedCore
					if core.Startup == nil || core.Startup.Complete {
						t.Fatal("cutoff lost the registered intro lifecycle")
					}
					trial.activity.mu.Lock()
					err := trial.activity.advanceRetainedStoryStartup(trial.ctx, trial.sessions[1], core)
					trial.activity.mu.Unlock()
					if err != nil {
						t.Fatal(err)
					}
					trial.AssertNone(t, mark, scope...)
					core.Startup.Complete = true // Only the validated native cutoff.
					started = earthMoonRetailInput(t, retail, 554, SAKind06)
				} else {
					trial.Input(t, 1, ready)
				}
				trial.AssertNone(t, mark, scope...)
				mark = trial.Mark()
				trial.Input(t, 1, started)
				trial.Assert(t, mark, scope, initial...)
				earthMoonAssertRetailNativeAge(t, trial, mark, initial)
				var first retailPresentationObservation
				initialAuthority := make(map[StorySensorKey]retailPresentationObservation)
				for _, observation := range trial.Observations()[mark:] {
					if slices.Contains(coldScope, observation.Key) {
						initialAuthority[observation.Key] = observation
					}
					if observation.Key == initial[0].Resource.key(t) {
						first = observation
					}
				}
				// Keep the real gameplay startup separate from the observed later
				// landing presentation. F16/F32 are not held behind this interval.
				if trial.activity.game.Snapshot().State["phase"] == "loading" {
					t.Fatal("landing presentation held gameplay startup")
				}
				pending, _ := trial.activity.game.Snapshot().State["startupPresentation"].(map[string]any)
				deadline, deadlineOK := pending["deadline"].(float64)
				target, targetOK := pending["targetTick"].(float64)
				if !deadlineOK || !targetOK || int32(target)-first.State.StartTick != captureTicks {
					t.Fatal("scheduled native target differs from original activation interval", pending, first, captureTicks)
				}
				// The native world has its own tick grid. Packet arrival can fall
				// between ticks; use its deadline to drive the boundary, then
				// compare the actual outgoing activation clocks independently.
				untilDeadline := time.Until(time.UnixMilli(int64(deadline)))
				if untilDeadline <= time.Millisecond {
					t.Fatal("landing did not retain a future native interval", pending)
				}
				mark = trial.Mark()
				time.Sleep(untilDeadline - time.Millisecond)
				synctest.Wait()
				trial.AssertNone(t, mark, scope...)
				time.Sleep(time.Millisecond)
				synctest.Wait()
				trial.Assert(t, mark, scope, landing...)
				earthMoonAssertRetailNativeAge(t, trial, mark, landing)
				var landed retailPresentationObservation
				for _, observation := range trial.Observations()[mark:] {
					if observation.Key == landing[0].Resource.key(t) {
						landed = observation
					}
				}
				if landed.State.StartTick-first.State.StartTick != captureTicks {
					t.Fatal("serving activation clocks lost the original startup interval", first, landed, captureTicks)
				}
				mark = trial.Mark()
				trial.Input(t, 1, started)
				time.Sleep(interval)
				synctest.Wait()
				trial.AssertNone(t, mark, scope...)
				trial.Refresh(t, 1)
				retained := false
				retainedInitial := make(map[StorySensorKey]bool)
				for _, observation := range trial.Observations()[mark:] {
					if prior, exists := initialAuthority[observation.Key]; exists && observation.Refresh {
						assertRetailPresentationRetainedAge(t, prior, observation)
						retainedInitial[observation.Key] = true
					}
					if observation.Refresh && observation.Key == landed.Key {
						assertRetailPresentationRetainedAge(t, landed, observation)
						retained = true
					}
				}
				if !retained {
					t.Fatal("refresh omitted captured landing authority")
				}
				if len(retainedInitial) != len(initialAuthority) {
					t.Fatal("refresh omitted or reset an original Playing controller")
				}
			})
		})
	}
}

func TestEarthMoonRetailWarmindTerminalUpdatesRetainedMusicChoice(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		retail := loadRetailPresentationSegment(t, "initial-brackets.json", "warmind-array-output-gap")
		priorPlayer := earthMoonRetailPlayerInput(t, retail, 59105)
		short := earthMoonRetailIncident(t, retail, 59162, 2934)
		interaction := earthMoonRetailIncident(t, retail, 59162, 2805)
		object := earthMoonRetailInput(t, retail, 59162, SAKind06)
		before := earthMoonRetailAnchors(t, retail, 59104, 0x82945a01)
		deployment := earthMoonRetailAnchors(t, retail, 59173, 0x82945a01)
		after := earthMoonRetailAnchors(t, retail, 59228, 0x82945a01)
		var music retailPresentationAnchor
		for _, anchor := range before {
			if anchor.Resource.Index == 23 {
				music = anchor
			}
		}
		if music.ID == "" || len(after) != 1 || after[0].Resource.key(t) != music.Resource.key(t) ||
			after[0].Authority.StartTick != music.Authority.StartTick || after[0].Authority.Marker != music.Authority.Marker {
			t.Fatal("retail no longer establishes an argument-only music update")
		}
		trial := newRetailPresentationTrial(t, retailPresentationOptions{
			Kind: "warmind", Selection: warmindActivity, Scenes: map[int]int32{1: 72},
			OwnerCharacterKey: 0x200000000ef35ec8,
			CutoffState:       map[string]any{"phase": "infiltrate_skywatch", "scene": "terrestrial", "sceneEpoch": 1, "observationEpoch": 0},
			CutoffEvidence:    []string{priorPlayer.ID, music.ID, "retail57976 terminal target and59104 earlier music precede real59162 deployment"},
			OriginUS:          music.TimestampUS,
		})
		trial.Observe(t, 1, priorPlayer)
		var prior retailPresentationObservation
		for _, anchor := range before {
			observation := trial.PriorSequence(t, 1, anchor)
			if observation.Key == music.Resource.key(t) {
				prior = observation
			}
		}
		scope := earthMoonRetailScope(t, retail, 0x82945a01)
		mark := trial.Mark()
		trial.Input(t, 1, short)
		trial.Input(t, 1, interaction)
		trial.AssertNone(t, mark, scope...)
		trial.Input(t, 1, object)
		expected := append(slices.Clone(deployment), after...)
		trial.Assert(t, mark, scope, expected...)
		earthMoonAssertRetailNativeAge(t, trial, mark, deployment)
		var updated retailPresentationObservation
		for _, observation := range trial.Observations()[mark:] {
			if observation.Key == prior.Key {
				updated = observation
				assertRetailPresentationRetainedAge(t, prior, updated)
			}
		}
		mark = trial.Mark()
		trial.Input(t, 1, short)
		trial.Input(t, 1, interaction)
		trial.Input(t, 1, object)
		trial.AssertNone(t, mark, scope...)
		time.Sleep(time.Second)
		trial.Refresh(t, 1)
		retained := false
		for _, observation := range trial.Observations()[mark:] {
			if observation.Refresh && observation.Key == updated.Key {
				assertRetailPresentationRetainedAge(t, updated, observation)
				retained = true
			}
		}
		if !retained {
			t.Fatal("refresh omitted the updated music authority")
		}
		t.Log("bounded continuation covers the owned terminal and mask1-to3 retained activation; original59104 producer and terminal-to-wave scheduling remain unresolved")
	})
}

func TestEarthMoonRetailRestorationGhostInteractionPresentation(t *testing.T) {
	t.Parallel()
	for _, sample := range []struct {
		name, phase                string
		playerFrame, frame, output int
	}{
		{"ship", "crash_site", 2210, 2637, 2652},
		{"network", "access_cosmodrome_network", 3215, 3262, 3265},
	} {
		t.Run(sample.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				retail := loadRetailPresentationSegment(t, "initial-brackets.json", "restoration-"+sample.name+"-interaction")
				player := earthMoonRetailPlayerInput(t, retail, sample.playerFrame)
				short := earthMoonRetailIncident(t, retail, sample.frame, 2934)
				interaction := earthMoonRetailIncident(t, retail, sample.frame, 2805)
				object := earthMoonRetailInput(t, retail, sample.frame, SAKind06)
				current := earthMoonRetailCurrentInput(t, retail, object.ConnIndex, 56, sample.frame)
				anchors := earthMoonRetailAnchors(t, retail, sample.output, 0x0de80b0d)
				scope := earthMoonRetailScope(t, retail, 0x0de80b0d)
				trial := newRetailPresentationTrial(t, retailPresentationOptions{
					Kind: "restoration", Selection: restorationActivity, Scenes: map[int]int32{1: 56, 2: 56},
					OwnerCharacterKey: 0x200000000ef35ec8,
					CutoffState:       map[string]any{"phase": sample.phase, "scene": "route-7-0", "sceneEpoch": 1, "observationEpoch": 0},
					CutoffEvidence:    []string{player.ID, current.ID, "original world Current56 owns Steppes endpoints52/53; requested48 is a distinct preload, not Current; prior scan progression is outside this bounded case"},
					OriginUS:          short.TimestampUS,
				})
				mark := trial.Mark()
				// The original primary and auxiliary roles are distinct. An
				// identical primary-stream incident cannot earn this world action.
				trial.Input(t, 1, short)
				trial.Input(t, 1, interaction)
				trial.AssertNone(t, mark, scope...)
				trial.Input(t, 2, short)
				trial.Input(t, 2, interaction)
				trial.AssertNone(t, mark, scope...)
				trial.Input(t, 2, object)
				trial.Assert(t, mark, scope, anchors...)
				earthMoonAssertRetailNativeAge(t, trial, mark, anchors)
				var published []retailPresentationObservation
				for _, observation := range trial.Observations()[mark:] {
					if slices.Contains(scope, observation.Key) {
						published = append(published, observation)
					}
				}
				mark = trial.Mark()
				trial.Input(t, 2, short)
				trial.Input(t, 2, interaction)
				trial.Input(t, 2, object)
				trial.AssertNone(t, mark, scope...)
				time.Sleep(time.Second)
				trial.Refresh(t, 1)
				retained := 0
				for _, prior := range published {
					for _, observation := range trial.Observations()[mark:] {
						if !observation.Refresh || observation.Key != prior.Key {
							continue
						}
						if prior.State.Marker == SequenceStoppedMarker {
							if !equalRetailPresentationState(prior.State, observation.State, true) {
								t.Fatal("refresh changed the captured stop", observation)
							}
						} else {
							assertRetailPresentationRetainedAge(t, prior, observation)
						}
						retained++
						break
					}
				}
				if retained != len(anchors) {
					t.Fatal("refresh omitted an accepted Ghost presentation controller", retained, len(anchors))
				}
			})
		})
	}
}

func TestEarthMoonRetailDarkWithinHiveCrossingRetainsArmedController(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		retail := loadRetailPresentationSegment(t, "initial-brackets.json", "dark-within-hive-transition")
		player := earthMoonRetailPlayerInput(t, retail, 46214)
		interior := earthMoonRetailInput(t, retail, 46802, SAIncident)
		crossing := earthMoonRetailInput(t, retail, 46805, SAIncident)
		priorAnchors := earthMoonRetailAnchors(t, retail, 46221, 0x8bd80dbe)
		interiorAnchors := earthMoonRetailAnchors(t, retail, 46811, 0x8bd80dbe)
		musicAnchors := earthMoonRetailAnchors(t, retail, 46827, 0x8bd80dbe)
		scope := earthMoonRetailScope(t, retail, 0x8bd80dbe)
		trial := newRetailPresentationTrial(t, retailPresentationOptions{
			Kind: "dark-within", Selection: darkWithinActivity, Scenes: map[int]int32{1: 64},
			OwnerCharacterKey: 0x200000000ef35ec8,
			CutoffState:       map[string]any{"phase": "enter_hive", "scene": "lunar", "sceneEpoch": 1, "observationEpoch": 0},
			CutoffEvidence:    []string{player.ID, "original46221 retained startup controller6/music14 follow earlier owned Ghost completion; no new crossing activation is seeded"},
			OriginUS:          player.TimestampUS,
		})
		trial.Observe(t, 1, player)
		var armed, music retailPresentationObservation
		for _, anchor := range priorAnchors {
			switch anchor.Resource.Index {
			case 6:
				armed = trial.PriorSequence(t, 1, anchor)
			case 14:
				music = trial.PriorSequence(t, 1, anchor)
			}
		}
		if armed.Key.Key == 0 || music.Key.Key == 0 {
			t.Fatal("original cutoff lacks armed startup and ongoing music")
		}
		mark := trial.Mark()
		trial.Input(t, 1, interior)
		trial.Assert(t, mark, scope, interiorAnchors...)
		earthMoonAssertRetailNativeAge(t, trial, mark, interiorAnchors)
		mark = trial.Mark()
		trial.Input(t, 1, crossing)
		trial.Assert(t, mark, scope, musicAnchors...)
		for _, observation := range trial.Observations()[mark:] {
			if observation.Key == music.Key {
				assertRetailPresentationRetainedAge(t, music, observation)
			}
		}
		mark = trial.Mark()
		trial.Input(t, 1, interior)
		trial.Input(t, 1, crossing)
		trial.AssertNone(t, mark, scope...)
		time.Sleep(time.Second)
		trial.Refresh(t, 1)
		for _, observation := range trial.Observations()[mark:] {
			if observation.Refresh && observation.Key == armed.Key {
				assertRetailPresentationRetainedAge(t, armed, observation)
				return
			}
		}
		t.Fatal("refresh omitted the originally armed startup controller")
	})
}
