package bap

import "testing"

func TestSensorPublicationSnapshotExactKeysTokenEpochAndImmutableBytes(t *testing.T) {
	t.Parallel()
	s := idlePublicationSession(t)
	s.towerBubble.sensorEpoch = 3
	key, foreign := StorySensorKey{0xd7f68da0, 28, 63}, StorySensorKey{0xd7f68da0, 28, 61}
	state := PlayerMonitorState{Filter: nullSensorReference()}
	full, err := state.recordWithInitialSense(true, &PlayerMonitorSense{})
	if err != nil {
		t.Fatal(err)
	}
	body, err := marshalSensorUpdates(map[StorySensorKey]initialSensorRecord{key: full, foreign: full})
	if err != nil {
		t.Fatal(err)
	}
	messages := selectedAccountResponseBatch([]SelectedAccountResponse{s.restorationWire().sensorResponse(s.serviceToken, body)})
	keys := map[StorySensorKey]bool{key: true}
	snapshot := captureSensorPublicationSnapshot(messages, s.serviceToken, 3, keys)
	if snapshot == nil || len(snapshot.Records) != 1 || snapshot.Token != s.serviceToken || snapshot.Epoch != 3 ||
		!sensorPublicationAuthorityMatches(snapshot.Records[key], state) {
		t.Fatal("actual selected S05 record or getter tail was lost")
	}
	if captureSensorPublicationSnapshot(messages, [8]byte{9}, 3, keys) != nil ||
		captureSensorPublicationSnapshot(messages, s.serviceToken, 4, keys) != nil ||
		captureSensorPublicationSnapshot(messages, s.serviceToken, 3, nil) != nil {
		t.Fatal("snapshot crossed its exact token, epoch or caller key selection")
	}
	for i := range messages[0].payload {
		messages[0].payload[i] = 0
	}
	if !sensorPublicationAuthorityMatches(snapshot.Records[key], state) {
		t.Fatal("snapshot aliases the mutable outbound buffer")
	}
	if sensorPublicationAuthorityMatches(snapshot.Records[key], PlayerMonitorState{Filter: nullSensorReference(), Unknown08: 1}) ||
		sensorPublicationAuthorityMatches(snapshot.Records[key], SequenceSensorState{}) {
		t.Fatal("snapshot granted mismatching authority or an unsupported family")
	}
}

func TestSensorPublicationSnapshotLaterAbsentAuthorityDoesNotBorrowEarlierFullRecord(t *testing.T) {
	t.Parallel()
	s := idlePublicationSession(t)
	key := StorySensorKey{0xd7f68da0, 1, 30}
	state := SquadSensorState{Generation: resourcePointer(uint32(1)), DesiredMemberCounts: resourcePointer([]int16{1, 2})}
	full, err := state.record(false)
	if err != nil {
		t.Fatal(err)
	}
	makeMessage := func(record initialSensorRecord) outboundMessage {
		t.Helper()
		body, err := marshalSensorUpdates(map[StorySensorKey]initialSensorRecord{key: record})
		if err != nil {
			t.Fatal(err)
		}
		return selectedAccountResponseBatch([]SelectedAccountResponse{s.restorationWire().sensorResponse(s.serviceToken, body)})[0]
	}
	messages := []outboundMessage{makeMessage(full), makeMessage(initialSensorRecord{[]byte{0x80}, 2})}
	snapshot := captureSensorPublicationSnapshot(messages, s.serviceToken, 0, map[StorySensorKey]bool{key: true})
	if snapshot == nil || snapshot.Records[key].Bits != 2 || sensorPublicationAuthorityMatches(snapshot.Records[key], state) {
		t.Fatal("later empty/reset authority borrowed an earlier full generation/vector")
	}
}
