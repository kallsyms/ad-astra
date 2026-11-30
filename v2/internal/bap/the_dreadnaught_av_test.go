package bap

import (
	"context"

	"fmt"

	"slices"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type dreadnaughtAVServing struct {
	*retailPresentationTrial
	serial int
}

func (trial *dreadnaughtAVServing) send(t *testing.T, kind string, values map[string]any) {
	t.Helper()
	trial.serial++
	state := trial.activity.game.Snapshot().State
	data := map[string]any{"scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"], "sequence": trial.serial}
	for key, value := range values {
		data[key] = value
	}
	trial.Dispatch(t, game.Event{ID: fmt.Sprintf("dread-av/%d", trial.serial), Type: kind, Data: data})
}

func (trial *dreadnaughtAVServing) scene(t *testing.T, index int32, name string) {
	t.Helper()
	trial.serial++
	session := trial.sessions[1]
	core := session.selectedCore
	session.restorationWire().current = &bubbleReference{Index: index, Ordinal: index, Kind: 1}
	core.PhaseScenes.observeCurrent(*session.restorationWire().current)
	if _, err := core.buildDestinationSensorSnapshot(index, true, true); err != nil {
		t.Fatal(err)
	}
	ready := startupPlayerSensorRequest(t, NewSelectedAccountRequest(session.serviceToken, SAKind06, nil, 0), core.primaryPlayerSensorKey(), index>>3, uint32(10001+trial.serial), true, true)
	if _, err := session.destinationCoreSensorFeedback(ready); err != nil {
		t.Fatal(err)
	}
	trial.activity.mu.Lock()
	err := trial.activity.input(trial.ctx, session, ready)
	trial.activity.mu.Unlock()
	if err != nil || trial.activity.game.Snapshot().State["scene"] != name {
		t.Fatal("actual Current/Started admission", name, err, trial.activity.game.Snapshot().State)
	}
}

func (trial *dreadnaughtAVServing) music(t *testing.T, mask uint32) {
	t.Helper()
	mark := trial.MusicMark()
	trial.Refresh(t, 1)
	found := false
	for _, row := range trial.MusicObservations()[mark:] {
		if row.Key == (StorySensorKey{theDreadnaughtDialogue, 11, 30}) {
			found = true
			if !row.Refresh || !slices.Equal(row.State.Arguments, []uint32{mask}) {
				t.Fatal("selected writer changed complete F11 vector", row, mask)
			}
		}
	}
	if !found {
		t.Fatal("selected writer omitted F11", mask)
	}
}

// Captured generic C12 framing with an explicitly substituted source key and
// owned player; this is a generated contract input, not a Dreadnaught retail packet.
func (trial *dreadnaughtAVServing) trigger(t *testing.T, key StorySensorKey, foreign bool) {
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
	trial.serial++
	character := trial.sessions[1].selectedCore.Join.Identity.CharacterKey
	trigger.Header.Serial = uint32(1000 + trial.serial)
	trigger.Header.Subject = IncidentSubject{Kind: 1, Key: character}
	trigger.Player.CharacterKey = character
	if foreign {
		trigger.Player.CharacterKey++
	}
	trigger.Sensor = SensorReference{Registry: key.Key, Family: int8(key.Variant), Index: int16(key.Index)}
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
	trial.activity.mu.Lock()
	err = trial.activity.input(trial.ctx, trial.sessions[1], NewSelectedAccountRequest(trial.sessions[1].serviceToken, SAIncident, body, 0))
	trial.activity.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
}

func (trial *dreadnaughtAVServing) input(t *testing.T, request SelectedAccountRequest) {
	t.Helper()
	session := trial.sessions[1]
	request.ServiceToken = session.serviceToken
	if request.Kind == SAKind06 {
		if _, err := session.destinationCoreSensorFeedback(request); err != nil {
			t.Fatal(err)
		}
	}
	if request.Kind == SAClientAuthoritativeDataUpdate {
		if handled, err := session.handleSelectedAccountCore(trial.ctx, request); !handled || err != nil {
			t.Fatal("owned load feedback", err)
		}
		if err := session.flushSelectedAccountPublication(trial.ctx, session.selectedCore); err != nil {
			t.Fatal(err)
		}
	}
	trial.activity.mu.Lock()
	err := trial.activity.observeMissionCinematic(trial.ctx, session, request)
	if err == nil {
		err = trial.activity.advanceMissionCinematic(trial.ctx, session)
	}
	if err == nil && (trial.activity.cinematic == nil || trial.activity.cinematic.completed) {
		err = trial.activity.input(trial.ctx, session, request)
	}
	if err == nil {
		err = trial.activity.drain(trial.ctx)
	}
	trial.activity.mu.Unlock()
	if err != nil && err != errStoryStreamPending {
		t.Fatal("registered native input", err)
	}
}

func (trial *dreadnaughtAVServing) prepareCompletion(t *testing.T) {
	t.Helper()
	if _, err := trial.main.resourceActivity.selectActivity(theDreadnaughtSelection); err != nil {
		t.Fatal(err)
	}
	primary := trial.sessions[1]
	primary.resourceJoinGeneration = trial.main.resourceActivity.Generation
	trial.main.resourceActivity.admit(primary.resourceJoinGeneration, trial.sessions[1].selectedCore.Join.ServiceToken, trial.sessions[1].selectedCore.Join.Identity.ConnectionIdentity)
	trial.main.resourceActivity.prepare(primary.resourceJoinGeneration, trial.sessions[1].selectedCore.Join.ServiceToken)
	account, character, err := trial.main.accountProjectionState(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	publishInitialMissionLevelForTest(t, trial.main, account, character)
	trial.main.outbound = make(chan outboundBatch, 8)
	trial.main.crypto, trial.main.cryptoReady = newSessionCryptoFromPlaintext(sessionPlaintext()), true
	writerContext, cancelWriter := context.WithCancel(trial.ctx)
	writerDone := make(chan struct{})
	go func() {
		defer close(writerDone)
		for {
			select {
			case <-writerContext.Done():
				return
			case batch := <-trial.main.outbound:
				err := trial.main.writeMessages(batch.messages)
				if batch.done != nil {
					batch.done <- err
				}
			}
		}
	}()
	t.Cleanup(func() { cancelWriter(); <-writerDone })

}
