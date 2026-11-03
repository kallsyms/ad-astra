package bap

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"
)

func decodeTowerPlayerSenseForTest(body []byte, slot int) (*towerPlayerSense, bool) {
	update, err := DecodeStorySense(body)
	if err != nil || len(update.Records) != 1 {
		return nil, false
	}
	r := update.Records[0]
	if r.Sensor != (StorySensorKey{0x40aebf90, 12, slot + 4}) || r.PlayerState == nil {
		return nil, false
	}
	return &towerPlayerSense{State: *r.PlayerState, Sequence: r.Sequence}, true
}

func TestTowerPlayerSceneUsesMembershipSlots(t *testing.T) {
	a := &towerInstance{}
	mask := uint32(3)
	a.state.Counters[0] = &mask
	for slot, key := range []uint64{0x2000000000000111, 0x2000000000000222} {
		id := make([]byte, 40)
		binary.BigEndian.PutUint64(id[24:32], key)
		a.state.Slots[slot].Identity = id
	}
	scene, err := towerBubbleSensorSnapshot(24)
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
				state, err := parsePlayerSensorRecord(initialSensorRecord{data, n})
				if err != nil || only >= 0 && (state.Reset || state.Sense != nil) {
					t.Fatal("player delta reset live observation", err)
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
	x, ok := decodeTowerPlayerSenseForTest(sense, 0)
	if !ok || x.Sequence != 13 {
		t.Fatal("retail readiness decoding", ok, x)
	}
	p, err := parsePlayerSensorRecord(initialSensorRecord{before, 520})
	if err != nil {
		t.Fatal(err)
	}
	p.Authority.Core = x.State.Core
	p.Authority.Adjustments = x.State.Adjustments
	p.Authority.LevelMetric = x.State.LevelMetric
	p.Authority.Unknown38 = x.State.Unknown38
	p.Authority.Unknown39 = x.State.Unknown39
	p.Authority.Unknown3A = x.State.Unknown3A
	p.Sense = nil
	out, err := p.marshal()
	if err != nil {
		t.Fatal(err)
	}
	before = out.Data
	if !bytes.Equal(before[:len(after)], after) {
		t.Fatal("readiness reflection differs from retail auth record")
	}
	for _, bad := range [][]byte{nil, sense[:42], append(append([]byte(nil), sense...), 0)} {
		if _, ok := decodeTowerPlayerSenseForTest(bad, 0); ok {
			t.Fatal("accepted malformed readiness")
		}
	}
	if _, ok := decodeTowerPlayerSenseForTest(sense, 1); ok {
		t.Fatal("client can write another player's sensor")
	}
}

func TestTowerPlayerDeltaPreservesControllerState(t *testing.T) {
	t.Chdir(t.TempDir())
	scene, err := towerBubbleSensorSnapshot(24)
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
		keys := [20]uint64{44, 55, 44, 0, 66}
		out, bits, err := towerCommonPlayers(data, n, keys, true)
		if err != nil {
			t.Fatal(err)
		}
		decoded, reset, err := parseActivityScoreboard(initialSensorRecord{out, bits})
		if err != nil || decoded.Players == nil || len(*decoded.Players) != 3 {
			t.Fatal("invalid scoreboard player delta", err)
		}
		if decoded.Teams != nil || decoded.Unknown43D4 != nil || decoded.ClockReference != nil {
			t.Fatal("player delta overwrote activity state")
		}
		if reset {
			t.Fatal("player delta reset shared controller")
		}
		for i, key := range []uint64{44, 55, 66} {
			if got := (*decoded.Players)[i].CharacterKey; got == nil || *got != key {
				t.Fatal("player delta lost or duplicated current membership")
			}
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
	if _, err := a.observePlayerSenses(stranger, data); err == nil {
		t.Fatal("unregistered sender")
	}
	mask = 1
	if _, err := a.observePlayerSenses(host, data); err == nil {
		t.Fatal("host changed inactive guest")
	}
	mask = 3
	if slots, err := a.observePlayerSenses(host, data); err != nil || len(slots) != 1 || slots[0] != 1 {
		t.Fatal("host guest report lost", slots, err)
	}
	if slots, err := a.observePlayerSenses(host, data); err != nil || len(slots) != 0 {
		t.Fatal("duplicate revision")
	}
	a.playerSense[1] = nil
	if slots, err := a.observePlayerSenses(guest, data); err != nil || len(slots) != 1 || slots[0] != 1 {
		t.Fatal("guest own report rejected")
	}
	// Move the reported index to the host's sensor. A guest cannot write it.
	writeMSBUintBits(data, 50, 16, 32768+4)
	if _, err := a.observePlayerSenses(guest, data); err == nil {
		t.Fatal("guest changed host")
	}
}
