package bap

import (
	"context"

	"fmt"

	"sort"

	"testing"

	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type scourgeAVTrial struct {
	*retailPresentationTrial
	serial uint32
}

func newScourgeAVTrial(t *testing.T, cutoff map[string]any, current int32, sensorEpoch ...byte) *scourgeAVTrial {
	t.Helper()
	options := retailPresentationOptions{
		Kind: "scourge-of-winter", Selection: scourgeOfWinterSelection, Scenes: map[int]int32{1: current},
		CutoffState: cutoff, OwnerCharacterKey: 0x2000000011f35ec8,
		CutoffEvidence: []string{"Registered earned policy; declared decoder-boundary stimuli are not original Scourge capture packets"},
	}
	if len(sensorEpoch) > 1 {
		t.Fatal("one captured primary stream epoch is required")
	}
	if len(sensorEpoch) == 1 {
		options.SensorEpochs = map[int]byte{1: sensorEpoch[0]}
		options.CutoffEvidence = append(options.CutoffEvidence, "Declared original native getter prefix; packet bytes remain unchanged")
	}
	trial := &scourgeAVTrial{retailPresentationTrial: newRetailPresentationTrial(t, options), serial: 1000}
	trial.activity.startedAt = time.Now()
	primary := trial.sessions[1]
	clock := primary.restorationWire().sensorClock()
	admitStrikePresentationSceneForTest(t, primary)
	primary.restorationWire().restoreSensorClock(clock)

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
	return trial
}

func (trial *scourgeAVTrial) send(t *testing.T, kind string, values map[string]any) {
	t.Helper()
	trial.serial++
	data := map[string]any{}
	for key, value := range values {
		data[key] = value
	}
	state := trial.activity.game.Snapshot().State
	for key, field := range map[string]string{"scene": "scene", "epoch": "sceneEpoch", "observationEpoch": "observationEpoch"} {
		if _, exists := data[key]; !exists {
			data[key] = state[field]
		}
	}
	data["sequence"] = trial.serial
	trial.Dispatch(t, game.Event{ID: fmt.Sprintf("scourge-av/%d", trial.serial), Type: kind, Data: data})
}

func (trial *scourgeAVTrial) enter(t *testing.T, id string, current int32) {
	t.Helper()
	primary := trial.sessions[1]
	wire := primary.restorationWire()
	wire.current = &bubbleReference{Index: current, Ordinal: current, Kind: 1}
	primary.selectedCore.PhaseScenes.observeCurrent(*wire.current)
	if _, err := primary.selectedCore.buildDestinationSensorSnapshot(current, true, true); err != nil {
		t.Fatal(err)
	}
	clock := wire.sensorClock()
	admitStrikePresentationSceneForTest(t, primary)
	wire.restoreSensorClock(clock)
	trial.send(t, "strike.scene.ready", map[string]any{"id": id})
}

func (trial *scourgeAVTrial) input(t *testing.T, request SelectedAccountRequest) {
	t.Helper()
	session := trial.sessions[1]
	if request.Kind == SAKind06 {
		if _, err := session.destinationCoreSensorFeedback(request); err != nil {
			t.Fatal(err)
		}
	}
	trial.activity.mu.Lock()
	defer trial.activity.mu.Unlock()
	if err := trial.activity.input(trial.ctx, session, request); err != nil {
		t.Fatal("actual registered native-input adapter", err)
	}
}

// Source-identity relocation through the real incident codec. The native layout
// comes from an independent captured trigger; these are not original188 bytes.
func (trial *scourgeAVTrial) trigger(t *testing.T, registry uint32, index int16) {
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
	trigger.Header.Serial = trial.serial
	trigger.Sensor = SensorReference{registry, 29, index}
	var writer SchemaBitWriter
	for _, encode := range []func(*SchemaBitWriter) error{trigger.Header.write, trigger.Player.write, trigger.Sensor.write} {
		if err := encode(&writer); err != nil {
			t.Fatal(err)
		}
	}
	writer.WriteUint(uint64(trigger.Unknown48), 32)
	incident.Payload = writer.Bytes()
	raw, err := incident.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	trial.input(t, NewSelectedAccountRequest(trial.sessions[1].serviceToken, SAIncident, raw, 0))
}

func scourgeAVKey(t *testing.T, registry uint32, family int, name string) StorySensorKey {
	t.Helper()
	key, err := (storySensorCommand{Role: 1, Registry: registry, Family: family, Name: name}).sensorKey("scourge-of-winter")
	if err != nil {
		t.Fatal(err)
	}
	return key
}

func (trial *scourgeAVTrial) music(t *testing.T, index int) SequenceSensorState {
	t.Helper()
	mark := trial.Mark()
	trial.Refresh(t, 1)
	for _, row := range trial.Observations()[mark:] {
		if row.Key == (StorySensorKey{scourgeNarrative, 5, index}) {
			return row.State
		}
	}
	t.Fatal("actual selected writer omitted music authority", index)
	return SequenceSensorState{}
}

func (trial *scourgeAVTrial) active(t *testing.T, mark, index int) {
	t.Helper()
	for _, row := range trial.Observations()[mark:] {
		if !row.Refresh && row.Key == (StorySensorKey{scourgeNarrative, 5, index}) && row.State.Marker == 0 && row.State.StartTick >= 0 {
			return
		}
	}
	t.Fatal("no successful live writer activation", index)
}

func (trial *scourgeAVTrial) quota(t *testing.T, registry uint32, name string, consumed []int) {
	t.Helper()
	key := scourgeAVKey(t, registry, 1, name)
	value, ok := trial.sessions[1].selectedCore.MissionAuthority[key].(SquadSensorState)
	if !ok || value.Generation == nil || *value.Generation == 0 || value.DesiredMemberCounts == nil {
		t.Fatal("quota lacks current actual allocation", name, value)
	}
	quota := make([]int, len(*value.DesiredMemberCounts))
	positive := false
	for index, count := range *value.DesiredMemberCounts {
		quota[index] = int(count)
		positive = positive || count > 0
	}
	if !positive {
		return
	}
	if consumed == nil {
		consumed = quota
	}
	trial.send(t, "strike.squad", map[string]any{"name": name, "generation": *value.Generation,
		"authorityGeneration": *value.Generation, "quota": quota, "consumedByTemplate": consumed})
}

func (trial *scourgeAVTrial) clear(t *testing.T, index int, except string) {
	t.Helper()
	registry := scourgeDock
	if index == 2 {
		registry = scourgeKetch
	}
	names := make([]string, 0, len(scourgeAVQuotas[index]))
	for name := range scourgeAVQuotas[index] {
		if name != except {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	for _, name := range names {
		trial.quota(t, registry, name, nil)
	}
}

func (trial *scourgeAVTrial) kill(t *testing.T, id string) {
	t.Helper()
	var source scourgeFixedActor
	for _, candidate := range scourgeActors {
		if candidate.ID == id {
			source = candidate
		}
	}
	key := scourgeAVKey(t, source.Registry, 2, source.Name)
	actor, ok := trial.sessions[1].selectedCore.MissionAuthority[key].(ActorSensorState)
	if !ok || !actor.Enabled || actor.Generation == nil {
		t.Fatal("fixed terminal lacks current actual allocation", id, actor)
	}
	data := map[string]any{"name": id, "generation": *actor.Generation, "authorityGeneration": *actor.Generation,
		"bodyVitality": 12, "retired": false}
	trial.send(t, "strike.actor", data)
	trial.send(t, "strike.actor.killed", map[string]any{"name": id, "authorityGeneration": *actor.Generation,
		"killed": true, "requiresDeathWitness": true, "allowsRetiredDeathWitness": true})
	data["bodyVitality"], data["retired"] = 0, true
	trial.send(t, "strike.actor", data)
}

// The independent ordinary terminal layout is relocated only by the decoded
// victim identity, map and serial. It is representative native input, not a
// claim that this packet was captured in activity188.
func scourgeAVNativeTerminal(t *testing.T, source []byte, actor scourgeFixedActor, serial uint32) SelectedAccountRequest {
	t.Helper()
	incident, err := DecodeStoryIncident(source)
	if err != nil {
		t.Fatal(err)
	}
	reader := newBubbleReader(incident.Payload)
	readCombatContext(reader)
	readCombatActor(reader)
	reader.u(3)
	if !reader.bit() {
		t.Fatal("independent victim has no combatant identity")
	}
	combatantOffset := reader.Position
	reader.u(32)
	reader.u(3)
	reader.u(2)
	reader.u(6)
	reader.u(2)
	if reader.bit() {
		reader.u(32)
	}
	if !reader.bit() {
		t.Fatal("independent victim has no member identity")
	}
	memberOffset := reader.Position
	reader.u(32)
	if reader.err != nil {
		t.Fatal(reader.err)
	}
	writeMSBUintBits(incident.Payload, combatantOffset, 32, uint64(actor.Combatant))
	writeMSBUintBits(incident.Payload, memberOffset, 32, uint64(actor.Member))
	report, err := DecodeCombatIncident(incident)
	if err != nil || !authoredStrikeOrdinaryActorKillReport(incident, report) ||
		*report.Victim.Identity.CombatantNameHash != actor.Combatant || *report.Victim.Unknown10 != actor.Member {
		t.Fatal("source identity failed complete native decoding", err)
	}
	raw, err := incident.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	return risingTideEncodeTerminalContext(t, raw, actor.Map, serial)
}
