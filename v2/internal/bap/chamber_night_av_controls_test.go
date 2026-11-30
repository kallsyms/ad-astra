package bap

import (
	"slices"

	"testing"
)

type chamberNightAVCohort struct {
	Generation, Seed uint32
	Counts           []int16
}

// Decode the successful serialized writer, rather than the prepared map.
func (trial *chamberNightAVTrial) populations(t *testing.T) map[StorySensorKey]chamberNightAVCohort {
	t.Helper()
	mark := trial.PopulationMark()
	trial.publish(t, trial.sessions[1].restorationWire().current.Index)
	result := map[StorySensorKey]chamberNightAVCohort{}
	for _, row := range trial.PopulationObservations()[mark:] {
		if row.Key.Variant != 1 {
			continue
		}
		generation, seed, counts := wolvesGambitSquadWireIdentity(t, row.Record)
		value := chamberNightAVCohort{Counts: counts}
		if generation != nil {
			value.Generation = *generation
		}
		if seed != nil {
			value.Seed = *seed
		}
		result[row.Key] = value
	}
	return result
}

func (trial *chamberNightAVTrial) sequence(t *testing.T, index int, marker uint8, mask uint32, prior *SequenceSensorState) SequenceSensorState {
	t.Helper()
	mark := trial.Mark()
	trial.publish(t, trial.sessions[1].restorationWire().current.Index)
	for _, row := range trial.Observations()[mark:] {
		if row.Key != (StorySensorKey{chamberNightHelper, 5, index}) {
			continue
		}
		if row.State.Marker != marker || marker == 0 && row.State.StartTick < 0 || marker == 0 && index == 1 && !slices.Equal(row.State.Arguments, []uint32{mask}) || marker == SequenceStoppedMarker && row.State.StartTick != -1 {
			t.Fatal("wrong actual sequence authority", row)
		}
		if prior != nil && row.State.StartTick != prior.StartTick {
			t.Fatal("restoration changed activation age", prior, row.State)
		}
		return row.State
	}
	t.Fatal("actual writer omitted controller", index)
	return SequenceSensorState{}
}

func chamberNightAVTemple(t *testing.T, owners ...uint64) *chamberNightAVTrial {
	t.Helper()
	trial := newChamberNightAVTrial(t, owners...)
	trial.start(t)
	trial.enter(t, "hellmouth", 16)
	for _, name := range []string{"crack-a", "crack-b"} {
		trial.send(t, "strike.interaction", map[string]any{"name": name})
	}
	trial.enter(t, "temple", 24)
	return trial
}

func chamberNightAVGrave(t *testing.T, owners ...uint64) *chamberNightAVTrial {
	t.Helper()
	trial := chamberNightAVTemple(t, owners...)
	trial.send(t, "strike.trigger", map[string]any{"name": "gate-approach"})
	trial.gateMovie(t)
	trial.enter(t, "grave", 88)
	return trial
}

func (trial *chamberNightAVTrial) monitor(t *testing.T, key StorySensorKey) TriggerInitialState {
	t.Helper()
	session := trial.sessions[1]
	rows, err := session.destinationCoreSensorSnapshot(NewSelectedAccountRequest(session.serviceToken, SAActivityClientRequestRefresh, nil, 0))
	if err != nil {
		t.Fatal(err)
	}
	messages := selectedAccountResponseBatch(rows)
	if err = session.writeMessages(messages); err != nil {
		t.Fatal(err)
	}
	for _, message := range messages {
		if message.msgID != MsgSelectedAccountResp {
			continue
		}
		row, err := ParseSelectedAccountResponse(message.payload)
		if err != nil {
			t.Fatal(err)
		}
		if row.RowKind != SASensorAuthUpdate {
			continue
		}
		stream, err := parseSensorInitializationRecords(row.Body)
		if err != nil {
			t.Fatal(err)
		}
		for _, record := range stream.Records {
			if record.Key != key {
				continue
			}
			r := newBubbleReader(record.Data)
			r.bit()
			if !r.bit() {
				t.Fatal("source monitor has no actual authority", key)
			}
			state := TriggerInitialState{Enabled: r.bit(), ActivationTick: int32(uint32(r.u(32)) ^ 0x80000000)}
			if r.err != nil || r.BitOffset() != record.Bits {
				t.Fatal("actual native monitor extent changed", key, record.Bits, r.BitOffset(), r.err)
			}
			return state
		}
	}
	t.Fatal("actual writer omitted source monitor", key)
	return TriggerInitialState{}
}
