package bap

import "testing"

// triggerIncidentBody encodes an 808008b6 trigger incident owned by
// character for the given trigger sensor, using the decoder's field layout.
func triggerIncidentBody(t *testing.T, character uint64, sensor StorySensorKey) []byte {
	t.Helper()
	var w SchemaBitWriter
	header := SensorIncidentHeader{Serial: 1, Subject: IncidentSubject{Kind: 1, Key: character}}
	if err := header.write(&w); err != nil {
		t.Fatal(err)
	}
	if err := (SensorIncidentPlayer{CharacterKey: character}).write(&w); err != nil {
		t.Fatal(err)
	}
	w.WriteUint(uint64(sensor.Key), 32)
	w.WriteUint(uint64(sensor.Variant+1), 7)
	w.WriteUint(uint64(uint16(sensor.Index)^0x8000), 16)
	w.WriteUint(0, 32)
	body, err := (StoryIncident{Events: []uint16{2665}, Payload: w.Bytes()}).Marshal()
	if err != nil {
		t.Fatal(err)
	}
	return body
}

// ghostShortReportBody encodes a header-only 2934 Ghost interaction report.
func ghostShortReportBody(t *testing.T, serial uint32, character uint64) []byte {
	t.Helper()
	var w SchemaBitWriter
	if err := (SensorIncidentHeader{Serial: serial, Subject: IncidentSubject{Kind: 1, Key: character}}).write(&w); err != nil {
		t.Fatal(err)
	}
	body, err := (StoryIncident{Events: []uint16{IncidentGhostInteractionShort}, Payload: w.Bytes()}).Marshal()
	if err != nil {
		t.Fatal(err)
	}
	return body
}
