package bap

import (
	"errors"
	"io"
	"math"
	"reflect"
	"sort"
	"testing"
)

// These are typed native2665 envelopes from the recovered808008b6 layout,
// rebound to exact installed Dark Beyond triggers. They are counterfactual
// admission controls, not original Dark Beyond retail packets.
func darkBeyondAVTrigger(t *testing.T, trial *darkBeyondAVTrial, role int, key StorySensorKey, serial uint32, owner uint64) {
	t.Helper()
	session := trial.sessions[role]
	var payload SchemaBitWriter
	if err := (SensorIncidentHeader{Serial: serial, Subject: IncidentSubject{Kind: 1, Key: owner}}).write(&payload); err != nil {
		t.Fatal(err)
	}
	if err := (SensorIncidentPlayer{CharacterKey: owner}).write(&payload); err != nil {
		t.Fatal(err)
	}
	if err := (SensorReference{key.Key, int8(key.Variant), int16(key.Index)}).write(&payload); err != nil {
		t.Fatal(err)
	}
	payload.WriteUint(0, 32)
	body, err := (StoryIncident{Events: []uint16{2665}, Payload: payload.Bytes()}).Marshal()
	if err != nil {
		t.Fatal(err)
	}
	trial.activity.mu.Lock()
	err = trial.activity.input(trial.ctx, session, NewSelectedAccountRequest(session.serviceToken, SAIncident, body, 0))
	trial.activity.mu.Unlock()
	if err != nil && !errors.Is(err, io.ErrClosedPipe) && !errors.Is(err, errStoryStreamPending) {
		t.Fatal(err)
	}
}

func TestDarkBeyondAVNativeTravelAdmission(t *testing.T) {
	cases := []struct {
		name       string
		invalidate func(*darkBeyondAVTrial) func()
	}{
		{"unpublished", func(trial *darkBeyondAVTrial) func() {
			core := trial.sessions[1].selectedCore
			old := core.Published
			core.Published = false
			return func() { core.Published = old }
		}},
		{"unstarted", func(trial *darkBeyondAVTrial) func() {
			core := trial.sessions[1].selectedCore
			old := core.Story.Started
			core.Story.Started = false
			return func() { core.Story.Started = old }
		}},
		{"foreign-selection", func(trial *darkBeyondAVTrial) func() {
			core := trial.sessions[1].selectedCore
			old := core.Selection
			core.Selection = worldsGraveSelection
			return func() { core.Selection = old }
		}},
		{"stale-load-epoch", func(trial *darkBeyondAVTrial) func() {
			core := trial.sessions[1].selectedCore
			old := core.Load.Epoch
			core.Load.Epoch++
			return func() { core.Load.Epoch = old }
		}},
		{"pending-load", func(trial *darkBeyondAVTrial) func() {
			core := trial.sessions[1].selectedCore
			old := core.Load.GoalPhase
			core.Load.GoalPhase = 2
			return func() { core.Load.GoalPhase = old }
		}},
		{"ready-only-player", func(trial *darkBeyondAVTrial) func() {
			core := trial.sessions[1].selectedCore
			key := core.primaryPlayerSensorKey()
			old := core.Senses[key]
			next := old
			player := *old.PlayerState
			player.Core.Unknown09 = false
			next.PlayerState = &player
			core.Senses[key] = next
			return func() { core.Senses[key] = old }
		}},
		{"foreign-player-map", func(trial *darkBeyondAVTrial) func() {
			core := trial.sessions[1].selectedCore
			key := core.primaryPlayerSensorKey()
			old := core.Senses[key]
			next := old
			player := *old.PlayerState
			player.Core.ContentOrdinal = 3
			next.PlayerState = &player
			core.Senses[key] = next
			return func() { core.Senses[key] = old }
		}},
	}
	for _, sample := range cases {
		t.Run(sample.name, func(t *testing.T) {
			trial := newDarkBeyondAVTrial(t)
			trial.send(t, "activity.ready", nil)
			trial.enter(t, "accelerator", 8)
			trial.publication(t, 8)
			owner := trial.sessions[1].selectedCore.Join.Identity.CharacterKey
			restore := sample.invalidate(trial)
			darkBeyondAVTrigger(t, trial, 1, StorySensorKey{darkBeyondAccelerator, 29, 53}, 501, owner)
			cues := trial.activity.game.Snapshot().State["travelCues"].(map[string]any)
			if cues["equipment-recent"] == true {
				t.Fatal("unadmitted native input earned speech")
			}
			restore()
			darkBeyondAVTrigger(t, trial, 1, StorySensorKey{darkBeyondAccelerator, 29, 53}, 502, owner+1)
			if trial.activity.game.Snapshot().State["travelCues"].(map[string]any)["equipment-recent"] == true {
				t.Fatal("foreign owner earned speech")
			}
			mark := trial.Mark()
			darkBeyondAVTrigger(t, trial, 1, StorySensorKey{darkBeyondAccelerator, 29, 53}, 503, owner)
			count := 0
			for _, row := range trial.Observations()[mark:] {
				if row.Key == (StorySensorKey{darkBeyondHelper, 5, 10}) && row.State.Marker == 0 && !row.Refresh {
					count++
				}
			}
			if count != 1 {
				t.Fatal("owned current native trigger did not publish speech once", count)
			}
			mark = trial.Mark()
			darkBeyondAVTrigger(t, trial, 1, StorySensorKey{darkBeyondAccelerator, 29, 53}, 503, owner)
			trial.AssertNone(t, mark, StorySensorKey{darkBeyondHelper, 5, 10})
		})
	}
}

func TestDarkBeyondAVPreparedTriggerCannotBorrowEnable(t *testing.T) {
	trial := newDarkBeyondAVTrial(t)
	trial.send(t, "activity.ready", nil)
	trial.enter(t, "accelerator", 8)
	trial.publication(t, 8)
	command := storySensorCommand{Role: 1, Registry: darkBeyondAccelerator, Family: 29, Name: "pt_accel_enter", State: TriggerInitialState{Enabled: false}}
	trial.activity.mu.Lock()
	err := trial.activity.projectStoryCommands(trial.ctx, "dark-disable-trigger", []storySensorCommand{command})
	trial.activity.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	trial.connections[1].fail.Store(true)
	command.State = TriggerInitialState{Enabled: true}
	trial.activity.mu.Lock()
	err = trial.activity.projectStoryCommands(trial.ctx, "dark-prepare-enable", []storySensorCommand{command})
	trial.activity.mu.Unlock()
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("control did not prepare a failed immutable write", err)
	}
	owner := trial.sessions[1].selectedCore.Join.Identity.CharacterKey
	darkBeyondAVTrigger(t, trial, 1, StorySensorKey{darkBeyondAccelerator, 29, 53}, 801, owner)
	if trial.activity.game.Snapshot().State["travelCues"].(map[string]any)["equipment-recent"] == true {
		t.Fatal("prepared authority was mistaken for published trigger enable")
	}
	trial.connections[1].fail.Store(false)
	trial.activity.mu.Lock()
	err = trial.activity.drain(trial.ctx)
	trial.activity.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	// The same authored enable must actually complete its whole write first.
	trial.activity.mu.Lock()
	err = trial.activity.projectStoryCommands(trial.ctx, "dark-prepare-enable", []storySensorCommand{command})
	trial.activity.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	darkBeyondAVTrigger(t, trial, 1, StorySensorKey{darkBeyondAccelerator, 29, 53}, 802, owner)
	if trial.activity.game.Snapshot().State["travelCues"].(map[string]any)["equipment-recent"] != true {
		t.Fatal("published current trigger could not progress")
	}
}

func TestDarkBeyondAVNativeTempleDestructionUsesPublishedActors(t *testing.T) {
	trial := darkBeyondAVTemple(t, 0x2000000011f35ec8)
	trial.send(t, "strike.interaction", map[string]any{"name": "dead-guardian"})
	trial.guardianMovie(t)
	trial.publication(t, 24)
	fixture := loadActorLifecycleFixture(t)
	frames := map[int]actorLifecycleFrame{}
	for _, sample := range fixture.Cases {
		state := trial.actor(t, sample.Name)
		if !state.Enabled || *state.Generation != fixture.Birth.Generation {
			t.Fatal("actual writer differs from source current generation", sample.Name, state)
		}
		for _, frame := range []actorLifecycleFrame{sample.Initial, sample.Before, sample.Terminal, sample.After} {
			if old, ok := frames[frame.Frame]; ok && old.SHA256 != frame.SHA256 {
				t.Fatal("conflicting independent source frame")
			}
			frames[frame.Frame] = frame
		}
	}
	var order []int
	for frame := range frames {
		order = append(order, frame)
	}
	sort.Ints(order)
	send := func(frame actorLifecycleFrame) {
		t.Helper()
		request := actorLifecycleRequest(t, frame)
		session := trial.sessions[1]
		request = NewSelectedAccountRequest(session.serviceToken, request.Kind, request.Body, 0)
		if request.Kind == SAKind06 {
			if _, err := session.destinationCoreSensorFeedback(request); err != nil {
				t.Fatal(err)
			}
		}
		trial.activity.mu.Lock()
		err := trial.activity.input(trial.ctx, session, request)
		trial.activity.mu.Unlock()
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, frame := range order {
		send(frames[frame])
	}
	state := trial.activity.game.Snapshot().State
	if state["phase"] != "temple-court" || state["hiveCleared"] != true || state["completed"] == true {
		t.Fatal("native terminal cohort did not admit only Wizard", state)
	}
	for _, sample := range fixture.Cases {
		if state["clearedActors"].(map[string]any)[sample.Name] != true {
			t.Fatal("published current actor was not cleared", sample.Name)
		}
	}
	for _, name := range []string{"gate-thrall-a", "gate-thrall-b", "gate-thrall-c"} {
		actor := state["actors"].(map[string]any)[name].(map[string]any)
		if actor["destructionReported"] != true || actor["killReported"] == true {
			t.Fatal("NPC destruction became a personal kill terminal", name, actor)
		}
	}
	vurok := trial.actor(t, "vurok")
	for _, frame := range order {
		send(frames[frame])
	}
	if !reflect.DeepEqual(vurok, trial.actor(t, "vurok")) {
		t.Fatal("duplicate native terminals replaced the Wizard allocation")
	}
}

func darkBeyondAVInteraction(t *testing.T, trial *darkBeyondAVTrial, role int, target uint32, serial uint32) {
	t.Helper()
	// Original accelerator Square/Deploy incident supplies the complete native
	// layout. Only this test's admitted owner, serial and exact target are rebound.
	body, _ := darkBeyondAnchorInteractionFixture(t)
	incident, err := DecodeStoryIncident(body)
	if err != nil {
		t.Fatal(err)
	}
	original, err := DecodeInteractionIncident(incident)
	if err != nil {
		t.Fatal(err)
	}
	owner := trial.sessions[role].selectedCore.Join.Identity.CharacterKey
	original.Header.Serial = serial
	original.Header.Subject = IncidentSubject{Kind: 1, Key: owner}
	original.Player.CharacterKey = owner
	var bits SchemaBitWriter
	if err := original.Header.write(&bits); err != nil {
		t.Fatal(err)
	}
	if err := original.Player.write(&bits); err != nil {
		t.Fatal(err)
	}
	bits.WriteUint(uint64(target), 32)
	for _, position := range original.Position {
		bits.WriteUint(uint64(math.Float32bits(position)), 32)
	}
	bits.WriteUint(uint64(original.Unknown60), 32)
	incident.Payload = bits.Bytes()
	body, err = incident.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	session := trial.sessions[role]
	trial.activity.mu.Lock()
	err = trial.activity.input(trial.ctx, session, NewSelectedAccountRequest(session.serviceToken, SAIncident, body, 0))
	trial.activity.mu.Unlock()
	if err != nil && !errors.Is(err, errStoryStreamPending) {
		t.Fatal(err)
	}
}

func TestDarkBeyondAVNativeInteractionsKeepWorldFilmAndRewardsBoundaries(t *testing.T) {
	trial := newDarkBeyondAVTrial(t)
	trial.send(t, "activity.ready", nil)
	trial.enter(t, "accelerator", 8)
	trial.publication(t, 8)
	darkBeyondAVInteraction(t, trial, 1, darkBeyondGhostToken, 900)
	if trial.activity.game.Snapshot().State["completed"] == true {
		t.Fatal("future Ghost skipped mission")
	}
	darkBeyondAVInteraction(t, trial, 1, darkBeyondAcceleratorToken, 901)
	actors, _ := trial.publication(t, 8)
	if !actors["interior-back-1"] || trial.activity.game.Snapshot().State["defenseWave"] != float64(1) {
		t.Fatal("owned Ghost scan did not allocate first fight", actors)
	}
	cohort := trial.publishedCohorts["sq_drop_initial"]
	darkBeyondAVInteraction(t, trial, 1, darkBeyondAcceleratorToken, 901)
	trial.publication(t, 8)
	if trial.publishedCohorts["sq_drop_initial"] != cohort {
		t.Fatal("duplicate native scan replaced generation")
	}
	trial.clear(t, "sq_drop_initial", []int{3, 1})
	trial.clear(t, "sq_drop_d", []int{3, 1, 1, 1})
	trial.enter(t, "anchor", 48)
	darkBeyondAVInteraction(t, trial, 1, darkBeyondAnchorToken, 902)
	if trial.activity.game.Snapshot().State["anchorScanned"] == true {
		t.Fatal("primary borrowed public Anchor object")
	}
	darkBeyondAVInteraction(t, trial, 2, darkBeyondAnchorToken, 903)
	if trial.activity.game.Snapshot().State["anchorScanned"] != true {
		t.Fatal("owned world scan failed")
	}
	trial.enter(t, "temple", 24)
	darkBeyondAVInteraction(t, trial, 1, darkBeyondGhostToken, 904)
	darkBeyondAVInteraction(t, trial, 1, darkBeyondGuardianToken, 905)
	if trial.activity.game.Snapshot().State["phase"] != "guardian-cinematic" {
		t.Fatal("Guardian native interaction skipped its movie")
	}
	trial.guardianMovie(t)
	for _, name := range []string{"gate-knight", "gate-acolyte-a", "gate-acolyte-b", "gate-acolyte-c", "gate-thrall-a", "gate-thrall-b", "gate-thrall-c"} {
		trial.destroy(t, name)
	}
	darkBeyondAVInteraction(t, trial, 1, darkBeyondGhostToken, 906)
	if trial.activity.game.Snapshot().State["completed"] == true {
		t.Fatal("Ghost skipped the live Wizard")
	}
	trial.clear(t, "sq_court_low_b", []int{3, 1})
	trial.destroy(t, "vurok")
	darkBeyondAVInteraction(t, trial, 1, darkBeyondGhostToken, 907)
	darkBeyondAVInteraction(t, trial, 1, darkBeyondGhostToken, 907)
	if state := trial.activity.game.Snapshot().State; state["completed"] != true || state["phase"] != "mission_complete" {
		t.Fatal("actual final Ghost did not drain registered completion", state)
	}
}
