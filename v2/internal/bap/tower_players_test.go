package bap

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"
)

func TestTowerPlayerSceneUsesMembershipSlots(t *testing.T) {
	a := &towerInstance{}
	mask := uint32(3)
	a.state.Counters[0] = &mask
	for slot, key := range []uint64{0x2000000000000111, 0x2000000000000222} {
		id := make([]byte, 40)
		binary.BigEndian.PutUint64(id[24:32], key)
		a.state.Slots[slot].Identity = id
	}
	scene, err := towerBubbleSensorSnapshot(24, [8]byte{})
	if err != nil {
		t.Fatal(err)
	}
	for _, only := range []int{-1, 1} {
		body, err := a.playerScene(scene, only)
		if err != nil {
			t.Fatal(err)
		}
		r := newBubbleReader(body)
		r.u(8)
		if r.bit() {
			t.Fatal("map")
		}
		r.u(32)
		full := r.bit()
		if full != (only < 0) {
			t.Fatal("snapshot flag")
		}
		records, players := 0, 0
		for r.bit() {
			key, variant, index := r.u(32), int(r.u(7))-1, int(r.u(16))-32768
			n := int(r.u(32))
			data := readOpaqueBits(r, n)
			records++
			if key == 0x40aebf90 && variant == 12 && (index == 4 || index == 5) {
				expected := uint64(0x2000000000000111)
				if index == 5 {
					expected = 0x2000000000000222
				}
				if (only < 0 && n != 520 || only >= 0 && n != 244) || readMSBUintBits(data, 112, 64) != expected {
					t.Fatal("wrong slot character", index)
				}
				players++
			}
		}
		if !r.padding() {
			t.Fatal("invalid record stream")
		}
		if only < 0 && players != 2 {
			t.Fatal("missing players")
		}
		if only == 1 && (records != 2 || players != 1) {
			t.Fatal("peer delta changed unrelated sensors")
		}
	}
}

func TestTowerPlayerReadinessRetailMirror(t *testing.T) {
	data, err := os.ReadFile("../../../captures/ps3/analysis/20260913-multiplayer/player-readiness.json")
	if err != nil {
		t.Fatal(err)
	}
	var rows []struct {
		Frame  int    `json:"source_frame"`
		Sense  string `json:"sense_hex"`
		Record struct {
			Payload string `json:"payload_hex"`
		} `json:"record"`
	}
	if err := json.Unmarshal(data, &rows); err != nil {
		t.Fatal(err)
	}
	var before, after, sense []byte
	for _, row := range rows {
		switch row.Frame {
		case 1291:
			before, _ = hex.DecodeString(row.Record.Payload)
		case 1335:
			after, _ = hex.DecodeString(row.Record.Payload)
		case 1317:
			sense, _ = hex.DecodeString(row.Sense)
		}
	}
	x, ok := decodeTowerPlayerSense(sense, 0)
	if !ok || x.Sequence != 13 {
		t.Fatal("retail readiness decoding", ok, x)
	}
	for bit := 0; bit < 110; bit++ {
		setBit(before, 2+bit, bitAt(x.Core, bit))
	}
	for bit := 243; bit < 248; bit++ {
		setBit(before, bit, 0)
	}
	if !bytes.Equal(before[:len(after)], after) {
		t.Fatal("readiness reflection differs from retail auth record")
	}
	for _, bad := range [][]byte{nil, sense[:42], append(append([]byte(nil), sense...), 0)} {
		if _, ok := decodeTowerPlayerSense(bad, 0); ok {
			t.Fatal("accepted malformed readiness")
		}
	}
	if _, ok := decodeTowerPlayerSense(sense, 1); ok {
		t.Fatal("client can write another player's sensor")
	}
}

func TestTowerCommonPlayerVectorMatchesRetail(t *testing.T) {
	raw, err := os.ReadFile("../../../captures/ps3/analysis/20260913-multiplayer/common-players.json")
	if err != nil {
		t.Fatal(err)
	}
	var reference struct {
		Record struct {
			Payload string `json:"payload_hex"`
		}
	}
	if err := json.Unmarshal(raw, &reference); err != nil {
		t.Fatal(err)
	}
	retail, err := hex.DecodeString(reference.Record.Payload)
	if err != nil {
		t.Fatal(err)
	}
	scene, err := towerBubbleSensorSnapshot(24, [8]byte{})
	if err != nil {
		t.Fatal(err)
	}
	r := newBubbleReader(scene)
	r.u(8)
	if r.bit() {
		t.Fatal("unexpected map")
	}
	r.u(32)
	r.bit()
	for r.bit() {
		key, variant, index := r.u(32), int(r.u(7))-1, int(r.u(16))-32768
		n := int(r.u(32))
		data := readOpaqueBits(r, n)
		if key != 0x40aebf90 || variant != 15 || index != 0 {
			continue
		}
		keys := [20]uint64{0x200000000ef7f0cf, 0x200000000ef7f187, 0x200000000ef35ec8}
		out, bits, err := towerCommonPlayers(data, n, keys, true)
		if err != nil {
			t.Fatal(err)
		}
		if bits != 900+837*2 {
			t.Fatal("auth length", bits)
		}
		for bit := 0; bit < 8+837*3; bit++ {
			if bitAt(out, bit) != bitAt(retail, bit) {
				t.Fatalf("retail player vector differs at bit %d", bit)
			}
		}
		if bitAt(out, bits-1) != 0 {
			t.Fatal("auth delta overwrites sense")
		}
		return
	}
	t.Fatal("missing common player record")
}

func TestTowerWorldHostReportsGuestSense(t *testing.T) {
	// Live host C06 immediately after guest-slot binding. The payload is
	// only sensor state; it contains no transport keys or account identity.
	data, _ := hex.DecodeString("002815d7f203600170000000702393b8b92100903bf0000000000000000000060000080000000000000010")
	host, guest, stranger := &Session{id: "host"}, &Session{id: "guest"}, &Session{id: "stranger"}
	mask := uint32(3)
	a := &towerInstance{world: host, streams: map[*Session]int{host: 0, guest: 1}}
	a.state.Counters[0] = &mask
	if _, ok := a.observePlayerSense(stranger, data); ok {
		t.Fatal("unregistered sender")
	}
	mask = 1
	if _, ok := a.observePlayerSense(host, data); ok {
		t.Fatal("host changed inactive guest")
	}
	mask = 3
	if slot, ok := a.observePlayerSense(host, data); !ok || slot != 1 {
		t.Fatal("host guest report lost", slot, ok)
	}
	if _, ok := a.observePlayerSense(host, data); ok {
		t.Fatal("duplicate revision")
	}
	a.playerSense[1] = nil
	if slot, ok := a.observePlayerSense(guest, data); !ok || slot != 1 {
		t.Fatal("guest own report rejected")
	}
	// Move the reported index to the host's sensor. A guest cannot write it.
	writeMSBUintBits(data, 50, 16, 32768+4)
	if _, ok := a.observePlayerSense(guest, data); ok {
		t.Fatal("guest changed host")
	}
}

func TestTowerBootstrapSensorSequenceCannotGoBackwards(t *testing.T) {
	registry := NewRegistry()
	server := &Server{SharedTower: true, Registry: registry}
	main := &Session{server: server, role: "main"}
	a := &towerInstance{host: main, members: map[*Session]bool{main: true}}
	peer := &Session{server: server, role: "activity", sharedTower: a, sharedTowerMain: main}
	peer.towerBubble.sensorSequence = 130
	body := make([]byte, 6)
	writeMSBUintBits(body, 9, 32, 100)
	row := peer.projectSoloTowerIdentity(SelectedAccountResponse{RowKind: SASensorAuthUpdate, Body: body})
	if readMSBUintBits(row.Body, 9, 32) != 131 {
		t.Fatal("stale sensor clock sent to client")
	}
	if readMSBUintBits(body, 9, 32) != 100 {
		t.Fatal("shared fixture mutated")
	}
}
