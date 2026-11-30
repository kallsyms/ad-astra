package bap

import (
	"testing"
)

func darkWithinAVActorEnabled(t *testing.T, record initialSensorRecord) bool {
	t.Helper()

	reader := newBubbleReader(record.Data)
	reader.bit()
	if !reader.bit() {
		t.Fatal("fixed-actor authority is absent")
	}
	if reader.bit() {
		reader.u(31)
	}
	reader.u(2)
	reader.u(3)
	enabled := reader.bit()
	if reader.err != nil {
		t.Fatal("fixed-actor prefix was truncated", reader.err)
	}
	return enabled
}
