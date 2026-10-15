package bap

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

func checkpointWillOwnedRelease(t *testing.T) []byte {
	t.Helper()
	data, err := os.ReadFile("../../../testdata/research/ps3/analysis/20261008-strike-trials/epyc2-will-wipe-release.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		CurrentSourceSlot byte `json:"current_source_slot"`
		Packets           []struct {
			Kind    SelectedAccountKind `json:"kind"`
			BodyHex string              `json:"schema_body_hex"`
		}
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	for _, packet := range fixture.Packets {
		if packet.Kind != 0x20 {
			continue
		}
		body, err := hex.DecodeString(packet.BodyHex)
		if err != nil {
			t.Fatal(err)
		}
		mask, err := parseEntityAuthorityMask(body, false)
		if err != nil || mask.SourceMapSlot != fixture.CurrentSourceSlot {
			t.Fatal("native fixture does not contain the owned C20", err)
		}
		return body
	}
	t.Fatal("native fixture contains no C20")
	return nil
}

func testCheckpointIndependentSourceRelease(t *testing.T, checkpoint *checkpointSession, session *Session, request func(SelectedAccountKind, []byte)) {
	t.Helper()
	data, err := os.ReadFile("../../../testdata/research/ps3/analysis/20261008-strike-trials/epyc2-will-wipe-release.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Packets []struct {
			Kind    SelectedAccountKind `json:"kind"`
			BodyHex string              `json:"schema_body_hex"`
		}
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	var body []byte
	var kind SelectedAccountKind
	for _, packet := range fixture.Packets {
		if packet.Kind != 0x19 && packet.Kind != 0x20 {
			continue
		}
		candidate, err := hex.DecodeString(packet.BodyHex)
		if err != nil {
			t.Fatal(err)
		}
		if len(candidate) > 0 && candidate[0] != byte(checkpoint.state.current.Index>>3) && (body == nil || packet.Kind == 0x19) {
			body, kind = candidate, packet.Kind
		}
	}
	mask, err := parseEntityAuthorityMask(body, kind == 0x19)
	if err != nil || mask.SourceMapSlot == byte(checkpoint.state.current.Index>>3) {
		t.Fatal("fixture does not contain an independent abandonment source", err)
	}
	beforeRelease, beforeStep := checkpoint.release, checkpoint.state.step
	request(kind, body)
	if checkpoint.release != beforeRelease || checkpoint.state.step != beforeStep {
		t.Fatal("independent source altered the checkpoint release or advanced its lifecycle")
	}
	wire := session.restorationWire()
	release := wire.entityReleases[mask.SourceMapSlot]
	if release == nil || !reflect.DeepEqual(release.claimed, mask.Entities) {
		t.Fatal("ordinary authority handling did not retain the independent source's mask")
	}
	if release.withdrawn || release.membershipWithdrawn || wire.current == nil || wire.current.Index != checkpoint.state.current.Index {
		t.Fatal("independent abandonment withdrew the checkpoint's owned Current")
	}
}

func testCheckpointReleaseAfterAcquisition(t *testing.T, checkpoint *checkpointSession, session *Session, request func(SelectedAccountKind, []byte)) {
	t.Helper()
	if checkpoint.state.step < 3 {
		t.Fatal("test did not reach same-map acquisition")
	}
	body := make([]byte, entityMaskBytes+2)
	slot := byte(checkpoint.state.current.Index >> 3)
	body[0], body[len(body)-1] = slot, 0x80
	copy(body[1:], checkpoint.release.Mask[:])
	body[1001] |= 1 // Previously unobserved bit; it cannot prove an old allocation is still present.
	wire := session.restorationWire()
	epoch, owner, release := wire.epoch, wire.sensorOwners[slot], checkpoint.release
	request(0x19, body)
	request(0x19, body)
	if wire.epoch != epoch || wire.sensorOwners[slot] != owner || checkpoint.release != release {
		t.Fatal("old-operation mask purged new allocations after same-map acquisition")
	}
}
