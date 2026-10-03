//go:build offlineaudit

package bap

import (
	"bytes"
	"encoding/hex"
	"testing"
)

// Independent complete records, including their 191-bit extent. June16 frame
// 1932 (4e11ec55:28:4) and July30 frame2790 (992bb471:28:33) have the same
// inactive body; June16 frame45482 (a2f66e1a:28:37) has active authority.
// These expected bytes never initialize the state supplied to the serializer.
func TestOfflinePlayerMonitorIndependentInitialRecords(t *testing.T) {
	for _, test := range []struct {
		name  string
		state PlayerMonitorState
		hex   string
	}{
		{"inactive-two-runs", PlayerMonitorState{Unknown00: nullSensorReference()}, "e0472771403fffc000000059000000010000000000000000"},
		{"active-binding", PlayerMonitorState{Unknown00: SensorReference{0xa2f66e1a, 33, 36}, Unknown08: 1}, "e8bd9b8691401240000000d9000000010000000000000000"},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := test.state.recordWithInitialSense(true, &PlayerMonitorSense{})
			want, decodeErr := hex.DecodeString(test.hex)
			if err != nil || decodeErr != nil || got.Bits != 191 || !bytes.Equal(got.Data, want) {
				t.Fatalf("complete initial record %d/%x: %v %v", got.Bits, got.Data, err, decodeErr)
			}
		})
	}
}
