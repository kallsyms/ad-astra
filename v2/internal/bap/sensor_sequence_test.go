package bap

import (
	"bytes"
	"testing"
)

func TestSensorSequenceRebasePolicies(t *testing.T) {
	for _, tc := range []struct {
		name    string
		policy  sensorSequencePolicy
		current uint32
		want    uint32
		changed bool
	}{
		{"older bootstrap", retainEqualSensorSequence, 6, 7, true},
		{"equal bootstrap", retainEqualSensorSequence, 5, 5, false},
		{"equal transition", advanceEqualSensorSequence, 5, 6, true},
		{"newer transition", advanceEqualSensorSequence, 4, 5, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Epoch 0x12, sequence 5 at bit 9, followed by unrelated flags.
			body := []byte{0x12, 0, 0, 0, 2, 0xd5, 0x73}
			before := append([]byte(nil), body...)
			row, sequence, changed := rebaseSensorSequence(SelectedAccountResponse{RowKind: SASensorAuthUpdate, Body: body}, tc.current, tc.policy)
			if sequence != tc.want || changed != tc.changed {
				t.Fatalf("sequence=%d changed=%v", sequence, changed)
			}
			if !bytes.Equal(body, before) || row.Body[0] != 0x12 || row.Body[5]&0x7f != 0x55 || row.Body[6] != 0x73 {
				t.Fatal("changed input or unrelated fields")
			}
		})
	}
}
