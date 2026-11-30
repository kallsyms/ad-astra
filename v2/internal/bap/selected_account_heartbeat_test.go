package bap

import "testing"

func TestClientHeartbeatRejectsInvalidDynamicReport(t *testing.T) {
	t.Parallel()
	if report, err := ParseClientHeartbeat([]byte{0}); err != nil || report.ReportSchema != 0 {
		t.Fatal("optional telemetry was not accepted", err)
	}
	for _, schema := range []uint32{0, 0x808008a3, clientTelemetrySchema} {
		var w SchemaBitWriter
		w.WriteBit(true)
		w.WriteUint(uint64(schema), 32)
		if _, err := ParseClientHeartbeat(w.Bytes()); err == nil {
			t.Fatalf("accepted absent or truncated report %08x", schema)
		}
	}
	for _, body := range [][]byte{nil, {1}, {0, 0}} {
		if _, err := ParseClientHeartbeat(body); err == nil {
			t.Fatal("accepted invalid telemetry extent or padding")
		}
	}
}
