package bap

import (
	"context"
	"testing"
)

func towerPlayerObservationBatch(t *testing.T, sequence uint32, keys ...StorySensorKey) []byte {
	t.Helper()
	var w SchemaBitWriter
	w.WriteUint(512, 10)
	for _, key := range keys {
		w.WriteBit(true)
		w.WriteUint(uint64(key.Key), 32)
		w.WriteUint(uint64(key.Variant+1), 7)
		w.WriteUint(uint64(key.Index+32768), 16)
		w.WriteBit(true)
		state := initialPlayerSensorState(999)
		state.Core.ContentOrdinal, state.Core.Unknown08 = 3, true
		state.LevelMetric = 17
		state.Adjustments = []PlayerAdjustment{{Unknown00: 1, Unknown04: 2}}
		state.ObjectTokens = []uint32{123, 456}
		if err := state.write(&w); err != nil {
			t.Fatal(err)
		}
		w.WriteUint(uint64(sequence), 32)
	}
	w.WriteBit(false)
	return w.Bytes()
}

func TestTowerRejectsUnownedObservationBatchWithoutMutation(t *testing.T) {
	t.Parallel()
	main := newPeerPublicationSession(t, NewRegistry(), nil, "Tower-observation-owner")
	_, _ = main.resourceActivity.selectActivity(towerActivity)
	s, _ := admitGeneratedMissionForTest(t, main, "primary", towerActivity)
	s.selectedCore.Published = true
	owned := StorySensorKey{0x40aebf90, 12, 4}
	for _, foreign := range []StorySensorKey{{0x01020304, 12, 4}, {0x40aebf90, 12, 5}} {
		body := towerPlayerObservationBatch(t, 1, owned, foreign)
		request := NewSelectedAccountRequest(s.serviceToken, SAKind06, body, 0)
		if handled, err := s.handleSelectedAccountCore(context.Background(), request); !handled || err == nil {
			t.Fatal("unowned batch accepted", handled, err)
		}
		if len(s.selectedCore.Senses) != 0 {
			t.Fatal("rejected batch retained its valid prefix")
		}
	}
	request := NewSelectedAccountRequest(s.serviceToken, SAKind06, towerPlayerObservationBatch(t, 1, owned), 0)
	rows, err := s.towerCoreSensorFeedback(request)
	if err != nil || len(rows) != 1 || len(s.selectedCore.Senses) != 1 {
		t.Fatal("valid variable-length player observation rejected", err)
	}
	records := feedbackRecordKeys(t, rows)
	player, err := parsePlayerSensorRecord(records[owned])
	if err != nil || player.Authority.CharacterKey != s.selectedCore.Join.Identity.CharacterKey || len(player.Authority.Adjustments) != 1 || player.Authority.LevelMetric != 17 {
		t.Fatal("owned variable observation lost identity or state", err)
	}
}

func TestSharedTowerPlayerBatchIsAtomicAndSupportsVariableRecords(t *testing.T) {
	t.Parallel()
	host, guest := &Session{}, &Session{}
	room := &towerInstance{world: host, streams: map[*Session]int{host: 0, guest: 1}}
	room.state.Counters[0] = resourcePointer(uint32(3))
	hostKey, guestKey := StorySensorKey{0x40aebf90, 12, 4}, StorySensorKey{0x40aebf90, 12, 5}
	if _, err := room.observePlayerSenses(guest, towerPlayerObservationBatch(t, 1, guestKey, hostKey)); err == nil {
		t.Fatal("guest changed another admitted player")
	}
	if room.playerSense != ([20]*towerPlayerSense{}) {
		t.Fatal("failed batch committed a prefix")
	}
	body := towerPlayerObservationBatch(t, 2, hostKey, guestKey)
	if slots, err := room.observePlayerSenses(host, body); err != nil || len(slots) != 2 {
		t.Fatal("host's valid player batch rejected", slots, err)
	}
	for _, slot := range []int{0, 1} {
		state := room.playerSense[slot]
		if state.Sequence != 2 || len(state.State.Adjustments) != 1 || len(state.State.ObjectTokens) != 2 {
			t.Fatal("variable player fields lost")
		}
	}
	if slots, err := room.observePlayerSenses(host, body); err != nil || len(slots) != 0 {
		t.Fatal("duplicate batch republished player state", err)
	}
	prior := room.playerSense
	if _, err := room.observePlayerSenses(host, body[:len(body)-1]); err == nil || prior != room.playerSense {
		t.Fatal("truncated batch changed retained state")
	}
}
