package bap

import "fmt"

// ClientHeartbeat is the selected-account telemetry envelope, native80800d06.
// The report is optional and has its own native dynamic type. Telemetry never
// authorizes a phase change or supplies another player's world state.
type ClientHeartbeat struct {
	ReportSchema uint32
}

const clientTelemetrySchema = 0x80802f50

func ParseClientHeartbeat(body []byte) (ClientHeartbeat, error) {
	var report ClientHeartbeat
	r := newBubbleReader(body)
	if r.bit() {
		report.ReportSchema = uint32(r.u(32))
		if report.ReportSchema != clientTelemetrySchema {
			return ClientHeartbeat{}, fmt.Errorf("unsupported client telemetry schema %08x", report.ReportSchema)
		}
		if _, err := scanSelectedSchema(r, report.ReportSchema, -1, 0); err != nil {
			return ClientHeartbeat{}, fmt.Errorf("invalid client heartbeat telemetry: %w", err)
		}
	}
	if !r.padding() {
		return ClientHeartbeat{}, fmt.Errorf("invalid client heartbeat telemetry extent")
	}
	return report, nil
}
