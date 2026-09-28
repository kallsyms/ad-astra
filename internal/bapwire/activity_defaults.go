package bapwire

import "encoding/binary"

// These sparse records are historical opt-in diagnostic push modes. Ordinary
// C12c handling uses the live report and the shared ActivityStateIPv4 codec.
func LocalActivityMode4() []byte {
	return (ActivityStateIPv4{ActivityStateCommon: ActivityStateCommon{Report: ActivityStateReport{PeerKeyLength: 36}}}).Marshal()
}

func LocalActivityMode16() []byte {
	s := ActivityStateMode16{ActivityStateCommon: ActivityStateCommon{Unknown10: 1, Unknown50: 1, Report: ActivityStateReport{PeerKeyLength: 36}}, Unknown68: [8]uint16{1, 0, 0, 0, 0, 0, 0, 1}, WorldToken: 1}
	copy(s.Unknown00[:], "d1-local-12d-key")
	binary.BigEndian.PutUint64(s.Unknown58[:8], 1)
	// Preserve the old diagnostic's deliberately synthetic 36-byte table key.
	var reportBytes [40]byte
	binary.BigEndian.PutUint16(reportBytes[:2], 36)
	copy(reportBytes[2:38], "d1-local-selected-activity-key-0001")
	report, _ := ParseActivityStateReport(reportBytes[:])
	s.Report = report
	return s.Marshal()
}
