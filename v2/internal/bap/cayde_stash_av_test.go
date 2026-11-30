package bap

import (
	"fmt"

	"slices"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type caydeStashAVServing struct {
	*retailPresentationTrial
	serial int
}

func (trial *caydeStashAVServing) send(t *testing.T, kind string, values map[string]any) {
	t.Helper()
	trial.serial++
	state := trial.activity.game.Snapshot().State
	data := map[string]any{"scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"], "sequence": trial.serial}
	for key, value := range values {
		data[key] = value
	}
	trial.Dispatch(t, game.Event{ID: fmt.Sprintf("cayde-av/%d", trial.serial), Type: kind, Data: data})
}

func (trial *caydeStashAVServing) scene(t *testing.T, index int32, name string) {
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

func (trial *caydeStashAVServing) music(t *testing.T, mask uint32) {
	t.Helper()
	mark := trial.MusicMark()
	trial.Refresh(t, 1)
	found := false
	for _, row := range trial.MusicObservations()[mark:] {
		if row.Key == (StorySensorKey{caydeStashDialogue, 11, 31}) {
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
// owned player; this is a generated contract input, not a Cayde retail packet.
func (trial *caydeStashAVServing) trigger(t *testing.T, key StorySensorKey, foreign bool) {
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
