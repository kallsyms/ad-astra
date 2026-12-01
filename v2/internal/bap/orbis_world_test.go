package bap

import (
	"encoding/hex"
	"testing"

	"github.com/kallsyms/ad-astra/internal/bapwire"
)

func TestOrbisNativePlayerReadyReport(t *testing.T) {
	// First player report from the authenticated 1.33 Cosmodrome load.
	// Only the sensed row is retained, with the player identity anonymized.
	row, err := hex.DecodeString("8028f0d81c03600170000001d02393b8b1a0fe000001fffffffc000000000000000000060000080000000000000010")
	if err != nil {
		t.Fatal(err)
	}
	native, err := decodeStorySenseForBuild(row, bapwire.ClientBuildOrbis56578)
	if err != nil || len(native.Records) != 1 {
		t.Fatalf("native player report: %v (%v)", native, err)
	}
	r := native.Records[0]
	if r.PlayerState == nil || r.PlayerState.OrbisUnknown28 != -1 {
		t.Fatalf("native player assignment: %+v", r.PlayerState)
	}
	shared, err := orbisSenseForMission(row)
	if err != nil {
		t.Fatal(err)
	}
	sense, err := DecodeStorySense(shared)
	if err != nil || len(sense.Records) != 1 {
		t.Fatalf("mission input: %v (%v)", sense, err)
	}
	player := sense.Records[0]
	if player.Sensor != (StorySensorKey{0x4786c0e0, 12, 5}) || player.Sequence != r.Sequence ||
		player.PlayerState == nil || player.PlayerState.Core.ContentOrdinal != 14 ||
		!player.PlayerState.Core.Ready() || player.PlayerState.Core.Started() {
		t.Fatalf("mission didn't receive the native readiness transition: %+v", player)
	}
}

func TestOrbisIncidentIdentityAcrossBuilds(t *testing.T) {
	// Cross-build capture pairs for both directions on admission and playback.
	for _, pair := range []struct{ shared, native uint16 }{
		{2938, 3732}, {2120, 2681}, {1393, 1726}, {734, 891}, {2665, 3403},
	} {
		if toOrbisIncident[pair.shared] != pair.native || fromOrbisIncident[pair.native] != pair.shared {
			t.Fatalf("incident identity changed: %+v", pair)
		}
	}
	if _, ok := toOrbisIncident[2114]; ok {
		t.Fatal("removed 1.24 incident has an Orbis identity")
	}
}

func TestOrbisOutsideObjectMatchesNativeDescriptor(t *testing.T) {
	object, err := (ObjectInitialState{Generation: 7, Enabled: true}).record(true)
	if err != nil {
		t.Fatal(err)
	}
	key := StorySensorKey{0xecf574b5, 4, 0}
	stream, err := marshalSensorStream(SensorStreamHeader{}, []orderedInitialSensorRecord{{key, object}})
	if err != nil {
		t.Fatal(err)
	}
	stream, err = orbisSensorAuthority(stream)
	if err != nil {
		t.Fatal(err)
	}
	batch, err := parseSensorInitializationRecords(stream)
	if err != nil || len(batch.Records) != 1 {
		t.Fatalf("object batch: %+v (%v)", batch, err)
	}
	record := batch.Records[0]
	r := newBubbleReader(record.Data)
	r.build = bapwire.ClientBuildOrbis56578
	reset, hasAuthority := r.bit(), r.bit()
	if !reset || !hasAuthority {
		t.Fatal("object reset or authority absent")
	}
	fields, err := scanSelectedSchemaState(r, 0x808007d9, -1, 0, true)
	if err != nil {
		t.Fatal(err)
	}
	if fields[0].Value != 0x80000007 || fields[1].Value != 0x80000000 || fields[2].Value != 1 ||
		r.bit() || r.BitOffset() != record.Bits {
		t.Fatalf("native generation, created state or frame boundary changed: %+v", fields)
	}
}
