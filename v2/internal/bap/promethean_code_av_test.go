package bap

import (
	"context"

	"fmt"
	"math"

	"slices"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type prometheanCodeAVServing struct {
	*retailPresentationTrial
	serial int
}

func newPrometheanCodeAVServing(t *testing.T, state map[string]any, scene int32) *prometheanCodeAVServing {
	t.Helper()
	options := retailPresentationOptions{Kind: "promethean-code", Selection: prometheanCodeSelection, Scenes: map[int]int32{1: scene}}
	if state != nil {
		options.CutoffState = state
		options.CutoffEvidence = []string{"Registered ordinary274 eighteen required finite groups plus actual final scan, no injected controller authority"}
	}
	trial := &prometheanCodeAVServing{retailPresentationTrial: newRetailPresentationTrial(t, options)}
	trial.activity.startedAt = trial.origin
	if trial.activity.game.Snapshot().ActivityHash != prometheanCodeSelection.ActivityHash {
		t.Fatal("normal274 fixture lost persisted selection identity")
	}
	if state == nil {

		trial.send(t, "activity.ready", nil)
		trial.scene(t, scene, prometheanCodeAVScene(scene))
	}
	return trial
}

func (trial *prometheanCodeAVServing) send(t *testing.T, kind string, values map[string]any) {
	t.Helper()
	trial.serial++
	state := trial.activity.game.Snapshot().State
	data := map[string]any{"scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"], "sequence": trial.serial}
	for key, value := range values {
		data[key] = value
	}
	trial.Dispatch(t, game.Event{ID: fmt.Sprintf("promethean-av/%d", trial.serial), Type: kind, Data: data})
}

func (trial *prometheanCodeAVServing) input(t *testing.T, request SelectedAccountRequest) {
	t.Helper()
	if err := trial.tryInput(request); err != nil {
		t.Fatal("registered native input", err)
	}
}

func (trial *prometheanCodeAVServing) tryInput(request SelectedAccountRequest) error {
	session := trial.sessions[1]
	request.ServiceToken = session.serviceToken
	if request.Kind == SAKind06 {
		if _, err := session.destinationCoreSensorFeedback(request); err != nil {
			return err
		}
	}
	trial.activity.mu.Lock()
	var err error
	if request.Kind == SAKind06 {
		err = trial.activity.advanceRetainedStoryStartup(trial.ctx, session, session.selectedCore)
	}
	if err == nil {
		err = trial.activity.input(trial.ctx, session, request)
	}
	if err == nil {
		err = trial.activity.drain(trial.ctx)
	}
	trial.activity.mu.Unlock()
	return err
}

func (trial *prometheanCodeAVServing) admit(t *testing.T) {
	t.Helper()
	trial.serial++
	session := trial.sessions[1]
	core := session.selectedCore
	request := startupPlayerSensorRequest(t, NewSelectedAccountRequest(session.serviceToken, SAKind06, nil, 0),
		core.primaryPlayerSensorKey(), session.restorationWire().current.Index>>3, uint32(10000+trial.serial), true, true)
	trial.input(t, request)
}

func (trial *prometheanCodeAVServing) scene(t *testing.T, index int32, name string) {
	t.Helper()
	session := trial.sessions[1]
	core := session.selectedCore
	session.restorationWire().current = &bubbleReference{Index: index, Ordinal: index, Kind: 1}
	core.PhaseScenes.observeCurrent(*session.restorationWire().current)
	if _, err := core.buildDestinationSensorSnapshot(index, true, true); err != nil {
		t.Fatal(err)
	}
	trial.admit(t)
	if trial.activity.game.Snapshot().State["scene"] != name {
		t.Fatal("actual Current/Started admission", name, trial.activity.game.Snapshot().State)
	}
}

// Original generic C12 framing, explicitly substituting an owned source key.
// These generated inputs are not Lost retail packets or observed coordinates.
func prometheanCodeAVTriggerRequest(t *testing.T, primary *Session, key StorySensorKey, serial uint32, foreign ...bool) SelectedAccountRequest {
	t.Helper()
	_, body, _ := loadAuthoredTriggerReportFixture(t)
	incident, err := DecodeStoryIncident(body)
	if err != nil {
		t.Fatal(err)
	}
	trigger, err := DecodeTriggerIncident(incident)
	if err != nil {
		t.Fatal(err)
	}
	owner := primary.selectedCore.Join.Identity.CharacterKey
	trigger.Header.Serial, trigger.Header.Subject.Key, trigger.Player.CharacterKey = serial, owner, owner
	if len(foreign) > 0 && foreign[0] {
		trigger.Player.CharacterKey++
	}
	trigger.Sensor = SensorReference{key.Key, int8(key.Variant), int16(key.Index)}
	var writer SchemaBitWriter
	for _, write := range []func(*SchemaBitWriter) error{trigger.Header.write, trigger.Player.write, trigger.Sensor.write} {
		if err := write(&writer); err != nil {
			t.Fatal(err)
		}
	}
	writer.WriteUint(uint64(trigger.Unknown48), 32)
	incident.Payload = writer.Bytes()
	body, err = incident.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	return NewSelectedAccountRequest(primary.serviceToken, SAIncident, body, 0)
}

func (trial *prometheanCodeAVServing) trigger(t *testing.T, key StorySensorKey) {
	t.Helper()
	trial.serial++
	trial.input(t, prometheanCodeAVTriggerRequest(t, trial.sessions[1], key, uint32(20000+trial.serial)))
}

func (trial *prometheanCodeAVServing) prepareCompletion(t *testing.T) {
	t.Helper()
	if _, err := trial.main.resourceActivity.selectActivity(prometheanCodeSelection); err != nil {
		t.Fatal(err)
	}
	primary := trial.sessions[1]
	primary.resourceJoinGeneration = trial.main.resourceActivity.Generation
	trial.main.resourceActivity.admit(primary.resourceJoinGeneration, primary.selectedCore.Join.ServiceToken, primary.selectedCore.Join.Identity.ConnectionIdentity)
	trial.main.resourceActivity.prepare(primary.resourceJoinGeneration, primary.selectedCore.Join.ServiceToken)
	account, character, err := trial.main.accountProjectionState(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	publishInitialMissionLevelForTest(t, trial.main, account, character)
	trial.main.outbound = make(chan outboundBatch, 8)
	trial.main.crypto, trial.main.cryptoReady = newSessionCryptoFromPlaintext(sessionPlaintext()), true
	ctx, cancel := context.WithCancel(trial.ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			select {
			case <-ctx.Done():
				return
			case batch := <-trial.main.outbound:
				err := trial.main.writeMessages(batch.messages)
				if batch.done != nil {
					batch.done <- err
				}
			}
		}
	}()
	t.Cleanup(func() { cancel(); <-done })
}

func (trial *prometheanCodeAVServing) clear(t *testing.T, registry uint32, name string) {
	t.Helper()
	key := earnedCheckpointSensor(t, "promethean-code", registry, name, 1)
	state, ok := trial.sessions[1].selectedCore.MissionAuthority[key].(SquadSensorState)
	if !ok {
		t.Fatal("source cohort absent from actual publication", name, trial.activity.game.Snapshot().State)
	}
	if state.Generation == nil || state.DesiredMemberCounts == nil {
		t.Fatal("unallocated current quota", name, state)
	}
	trial.serial++
	trial.input(t, NewSelectedAccountRequest([8]byte{}, SAKind06,
		enemyOfMyEnemyQuotaBody(t, key, uint32(30000+trial.serial), *state.Generation, *state.DesiredMemberCounts), 0))
}

func (trial *prometheanCodeAVServing) resume(t *testing.T, scene int32, name string) {
	t.Helper()
	trial.serial++
	trial.activity.mu.Lock()
	err := trial.activity.activityAdapter().Resume(trial.ctx, trial.activity, fmt.Sprintf("promethean-resume/%d", trial.serial))
	trial.activity.mu.Unlock()
	if err != nil {
		t.Fatal("observer replacement", err)
	}
	trial.scene(t, scene, name)
}

func prometheanCodeAVScene(index int32) string {
	if index == 40 {
		return "bunker"
	}
	if index == 128 {
		return "mine"
	}
	return fmt.Sprintf("route-%d", index>>3)
}

func (trial *prometheanCodeAVServing) scan(t *testing.T, scanning bool, progress float32, revision int32) {
	t.Helper()
	trial.input(t, trial.scanRequest(scanning, progress, revision))
}

func (trial *prometheanCodeAVServing) scanRequest(scanning bool, progress float32, revision int32) SelectedAccountRequest {
	trial.serial++
	key := StorySensorKey{prometheanCodeMission, 63, 16}
	var writer SchemaBitWriter
	writer.WriteUint(0, 10)
	writer.WriteBit(true)
	writer.WriteUint(uint64(key.Key), 32)
	writer.WriteUint(uint64(key.Variant+1), 7)
	writer.WriteUint(uint64(key.Index+32768), 16)
	writer.WriteBit(true)
	writer.WriteBit(scanning)
	writer.WriteUint(uint64(math.Float32bits(progress)), 32)
	writer.WriteUint(uint64(uint32(revision)^0x80000000), 32)
	writer.WriteUint(uint64(60000+trial.serial), 32)
	writer.WriteBit(false)
	return NewSelectedAccountRequest([8]byte{}, SAKind06, writer.Bytes(), 0)
}

func (trial *prometheanCodeAVServing) music(t *testing.T, mask uint32) {
	t.Helper()
	mark := trial.MusicMark()
	trial.Refresh(t, 1)
	found := false
	for _, row := range trial.MusicObservations()[mark:] {
		if row.Key == (StorySensorKey{prometheanCodeAudio, 11, 21}) {
			found = true
			if !slices.Equal(row.State.Arguments, []uint32{mask}) {
				t.Fatal("selected writer changed complete allowed word", row, mask)
			}
		}
	}
	if !found {
		t.Fatal("selected writer omitted F11", mask)
	}
	trial.admit(t)
}

func (trial *prometheanCodeAVServing) codes(t *testing.T) {
	t.Helper()
	trial.scene(t, 40, "bunker")
	for _, group := range prometheanCodeEncounters["bunker"].Groups {
		trial.clear(t, prometheanCodeBunker, group.Name)
	}
	trial.trigger(t, StorySensorKey{prometheanCodeBunker, 29, 8})
	trial.scene(t, 128, "mine")
	for _, stage := range []string{"entry", "hall", "depths"} {
		for _, group := range prometheanCodeEncounters[stage].Groups {
			trial.clear(t, prometheanCodeMine, group.Name)
		}
	}
	if trial.activity.game.Snapshot().State["phase"] != "codes" {
		t.Fatal("registered collectors lost required18-group route")
	}
}
