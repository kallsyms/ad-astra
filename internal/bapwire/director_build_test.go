package bapwire

import (
	"bytes"
	"testing"

	"github.com/kallsyms/ad-astra/internal/wire"
	"github.com/kallsyms/ad-astra/internal/worldwire"
)

func directorChildForTest(t *testing.T, body []byte, number int) []byte {
	t.Helper()
	fields, err := wire.Parse(body)
	if err != nil {
		t.Fatal(err)
	}
	for _, field := range fields {
		if field.Number == number && field.Type == wire.TypeBytes {
			return field.Bytes
		}
	}
	t.Fatalf("Director protobuf omits byte field%d", number)
	return nil
}

func TestDirectorNativeReservationRetainsClientEnvelope(t *testing.T) {
	descriptor := worldwire.JoinDescriptor{
		Peer:      worldwire.PeerRecord{SecurityID: [8]byte{3}, SecurityKey: [16]byte{7}},
		Unknown3C: [18]byte{11, 13, 17, 19},
	}
	peer := DirectorPeer{Record: descriptor.Peer, Descriptor: &descriptor, Name: "fixture", UnknownField3: 1, UnknownField5: 1}
	reservation := DirectorReservation{Peers: []DirectorPeer{peer}, UnknownField2: 300}
	native, err := reservation.MarshalForBuild(ClientBuildOrbis56578)
	if err != nil {
		t.Fatal(err)
	}
	peerBody := directorChildForTest(t, native, 1)
	recordEnvelope := directorChildForTest(t, peerBody, 1)
	record := directorChildForTest(t, recordEnvelope, 1)
	if len(record) != 78 || !bytes.Equal(record, descriptor.Marshal()) {
		t.Fatal("native reservation truncated or replaced the client's opaque tail")
	}
	legacy, err := reservation.MarshalForBuild(ClientBuildPS3)
	if err != nil || !bytes.Equal(legacy, reservation.Marshal()) {
		t.Fatal("build-aware marshaler changed legacy bytes", err)
	}
	legacyPeer := directorChildForTest(t, legacy, 1)
	legacyEnvelope := directorChildForTest(t, legacyPeer, 1)
	legacyRecord := directorChildForTest(t, legacyEnvelope, 1)
	if len(legacyRecord) != 60 || !bytes.Equal(legacyRecord, descriptor.Peer.Marshal()) {
		t.Fatal("native tail leaked into the PS3 reservation")
	}
	peer.Descriptor = nil
	if _, err := peer.MarshalForBuild(ClientBuildOrbis56578); err == nil {
		t.Fatal("native peer invented an absent client descriptor")
	}
	mismatch := descriptor
	mismatch.Peer.SecurityID[0]++
	peer.Descriptor = &mismatch
	if _, err := peer.MarshalForBuild(ClientBuildOrbis56578); err == nil {
		t.Fatal("native peer accepted another identity's descriptor")
	}
	if _, err := reservation.MarshalForBuild("unknown"); err == nil {
		t.Fatal("unknown build fell back to a legacy reservation")
	}
	if _, err := (DirectorReservation{UnknownField2: 400}).MarshalForBuild(ClientBuildOrbis56578); err != nil {
		t.Fatal("empty native reservation requires a fabricated descriptor", err)
	}
}
