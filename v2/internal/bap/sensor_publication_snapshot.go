package bap

import "slices"

// A consumer supplies its bounded set of authored keys. This is an immutable
// snapshot of actual encoded S05 rows, not a second map of prepared authority.
// The consumer still owns admission/join/scene validity and whole-write commit.
type sensorPublicationSnapshot struct {
	Token   [8]byte
	Epoch   byte
	Records map[StorySensorKey]initialSensorRecord
}

func captureSensorPublicationSnapshot(messages []outboundMessage, token [8]byte, epoch byte, keys map[StorySensorKey]bool) *sensorPublicationSnapshot {
	if len(keys) == 0 {
		return nil
	}
	snapshot := &sensorPublicationSnapshot{Token: token, Epoch: epoch, Records: make(map[StorySensorKey]initialSensorRecord)}
	for _, message := range messages {
		if message.msgID != MsgSelectedAccountResp {
			continue
		}
		row, err := ParseSelectedAccountResponse(message.payload)
		if err != nil || row.RowKind != SASensorAuthUpdate || row.ServiceToken != token {
			continue
		}
		stream, err := parseSensorInitializationRecords(row.Body)
		if err != nil || stream.Header.Epoch != epoch {
			continue
		}
		for _, record := range stream.Records {
			if keys[record.Key] {
				// Keep empty/absent authorities too: a later reset must not
				// borrow an earlier complete record from this same batch.
				snapshot.Records[record.Key] = initialSensorRecord{slices.Clone(record.Data), record.Bits}
			}
		}
	}
	if len(snapshot.Records) == 0 {
		return nil
	}
	return snapshot
}

// F1/F28 records frame sensed state separately after authority. Compare their
// complete encoded authority, excluding only reset and that final sensed-tail
// presence bit. A shorter/sparse authority cannot prove a full baseline.
func sensorPublicationAuthorityMatches(published initialSensorRecord, state missionSensorState) bool {
	switch state.(type) {
	case SquadSensorState, PlayerMonitorState:
	default:
		return false
	}
	expected, err := missionCommandRecord(state, false)
	if err != nil || expected.Bits < 3 || published.Bits < expected.Bits {
		return false
	}
	for bit := 1; bit < expected.Bits-1; bit++ {
		if bitAt(published.Data, bit) != bitAt(expected.Data, bit) {
			return false
		}
	}
	return true
}
