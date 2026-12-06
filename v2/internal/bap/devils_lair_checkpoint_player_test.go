package bap

import (
	"bytes"
	"context"
	"encoding/hex"
	"math"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/testfixture/dbfixture"
)

func TestDevilsCheckpointGeneratedPlayersCompleteWithoutCapturedState(t *testing.T) {
	t.Parallel()
	const key = 0x20000000abcdef01
	stats := missionStats{Kills: 17, Primary: 11, Precision: 3, Deaths: 1}
	records, err := checkpointPlayerRecords(checkpointTestAdmission(), key, stats, nil)
	if err != nil || len(records) != 18 {
		t.Fatalf("reset records%d %v", len(records), err)
	}
	scene, err := devilsRefineryCheckpointScene()
	if err != nil {
		t.Fatal(err)
	}
	before, err := parseSensorInitializationRecords(scene)
	if err != nil {
		t.Fatal(err)
	}
	combined, err := checkpointAppendPlayers(checkpointTestAdmission(), scene, records)
	if err != nil {
		t.Fatal(err)
	}
	after, err := parseSensorInitializationRecords(combined)
	if err != nil {
		t.Fatal(err)
	}
	if after.HeaderBits != before.HeaderBits || !reflect.DeepEqual(after.Records[:len(before.Records)], before.Records) {
		t.Fatal("scene altered")
	}
	for bit := 0; bit < before.HeaderBits; bit++ {
		if bitAt(scene, bit) != bitAt(combined, bit) {
			t.Fatal("header altered")
		}
	}
	if _, err := checkpointOwnedScene(combined, 0x4786c0e0); err == nil {
		t.Fatal("generated players bypassed source rejection")
	}
	for _, record := range records {
		switch record.Key.Variant {
		case 12:
			expected := uint64(0)
			if record.Key.Index == 5 {
				expected = key
			}
			if record.Bits != 520 || readMSBUintBits(record.Data, 112, 64) != expected || readMSBUintBits(record.Data, 176, 8) != 0 || bitAt(record.Data, 243) != 1 {
				t.Fatalf("bad generated player %+v", record)
			}
			if readMSBUintBits(record.Data, 243, 4) != 0xb || readMSBUintBits(record.Data, 357, 64) != 0 || readMSBUintBits(record.Data, 488, 32) != 0 {
				t.Fatal("sensed reset retained identity/sequence or omitted independent reset")
			}
		case 15:
			want, bits, e := initialMissionScoreboardRecord(key, stats)
			if e != nil || bits != record.Bits || !bytes.Equal(want, record.Data) {
				t.Fatal("stats not generated from current values")
			}
			r := newBubbleReader(record.Data)
			r.u(8)
			if !r.bit() || r.u(64) != key {
				t.Fatal("captured common identity")
			}
			r.absent()
			if !r.bit() || r.u(7) != 23 {
				t.Fatal("incomplete stats")
			}
			var values [23]float32
			for i := range values {
				if !r.bit() {
					t.Fatal("absent owned statistic")
				}
				values[i] = math.Float32frombits(uint32(r.u(32)))
			}
			if values[0] != 17 || values[10] != 11 || values[18] != 3 || values[20] != 1 {
				t.Fatalf("stats%v", values)
			}
		}
	}
	core := make([]byte, 9)
	core[8] = 0xc9
	active, bits, err := buildAdmittedPlayerRecord(core, 19, key, 15.25)
	if err != nil {
		t.Fatal(err)
	}
	records, err = checkpointPlayerRecords(checkpointTestAdmission(), key, stats, &initialSensorRecord{active, bits})
	if err != nil || len(records) != 16 {
		t.Fatalf("resume records%d %v", len(records), err)
	}
	for _, r := range records {
		if r.Key.Variant != 12 || r.Bits != 244 || readMSBUintBits(r.Data, 176, 8) != 1 || bitAt(r.Data, 243) != 0 {
			t.Fatal("unexpected resume state")
		}
	}
	if _, err := checkpointAppendPlayers(checkpointTestAdmission(), combined, records); err == nil {
		t.Fatal("duplicate players accepted")
	}
	if _, err := checkpointPlayerRecords(checkpointTestAdmission(), 0, stats, nil); err == nil {
		t.Fatal("zero identity accepted")
	}
	if _, err := checkpointPlayerRecords(checkpointTestAdmission(), key+1, stats, &initialSensorRecord{active, bits}); err == nil {
		t.Fatal("foreign active player accepted")
	}
	records[0].Key.Key++
	if _, err := checkpointAppendPlayers(checkpointTestAdmission(), scene, records); err == nil {
		t.Fatal("foreign registry accepted")
	}
	for i := range len(scene) {
		if _, err := checkpointAppendPlayers(checkpointTestAdmission(), scene[:i], nil); err == nil {
			t.Fatalf("truncated scene%d accepted", i)
		}
	}
}

func checkpointPlayerTestStore(t *testing.T, ctx context.Context) (*db.Store, db.Account, db.Character) {
	t.Helper()
	store, err := dbfixture.Open(ctx, filepath.Join(t.TempDir(), "checkpoint.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	account, character, err := store.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	return store, account, character
}

func TestDevilsCheckpointPlayerStateRequiresLaunchOwner(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store, account, character := checkpointPlayerTestStore(t, ctx)
	g, err := game.OpenDefinition(ctx, "player-state", "owner", game.Definition{Activity: "devils-lair", Source: `(function(ctx){ctx.on("seed",function(){ctx.state.stats={kills:7,primary:4,precision:2,deaths:1};});})`}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := g.Dispatch(ctx, game.Event{ID: "seed", Type: "seed"}); err != nil {
		t.Fatal(err)
	}
	a := &activityInstance{owner: account.ID + "/" + character.ID, game: g}
	s := &Session{server: &Server{Store: store}}
	key, stats, err := checkpointOwnedPlayerState(ctx, a, s)
	want, _ := parseHexUint64(character.RuntimeKeyHex)
	if err != nil || key != want || stats != (missionStats{Kills: 7, Primary: 4, Precision: 2, Deaths: 1}) {
		t.Fatalf("state%x %+v %v", key, stats, err)
	}
	a.owner = "foreign/character"
	if _, _, err := checkpointOwnedPlayerState(ctx, a, s); err == nil {
		t.Fatal("foreign launch accepted")
	}
}

func TestDevilsCheckpointPlayerAdmissionIndependentFreshInputs(t *testing.T) {
	t.Parallel()
	native, _ := hex.DecodeString("80a8f0d81c03600170000000502393b8b921048c114c000000000000000000060000080000000000000010")
	content, _ := hex.DecodeString("0000003780000002")
	unloaded, _ := hex.DecodeString("000000377fffffff")
	for _, senseFirst := range []bool{false, true} {
		var p checkpointPlayerAdmission
		if senseFirst {
			p.observe(StorySensorKey{0x4786c0e0, 12, 5}, SAKind06, native)
		} else {
			p.observe(StorySensorKey{0x4786c0e0, 12, 5}, SAActivityClientRequestRefresh, content)
		}
		if p.ready() {
			t.Fatal("partial admission ready")
		}
		if senseFirst {
			p.observe(StorySensorKey{0x4786c0e0, 12, 5}, SAActivityClientRequestRefresh, content)
		} else {
			p.observe(StorySensorKey{0x4786c0e0, 12, 5}, SAKind06, native)
		}
		if !p.ready() || p.sequence != 1 || hex.EncodeToString(p.core) != "80000002811c9dc5c9" {
			t.Fatalf("native admission%+v", p)
		}
		before := append([]byte(nil), p.core...)
		stale := append([]byte(nil), native...)
		writeMSBUintBits(stale, 67, 32, 0x80000009)
		p.observe(StorySensorKey{0x4786c0e0, 12, 5}, SAKind06, stale) // same sequence cannot overwrite fresh metadata
		if !bytes.Equal(before, p.core) {
			t.Fatal("duplicate sequence replaced core")
		}
		p.observe(StorySensorKey{0x4786c0e0, 12, 5}, SAActivityClientRequestRefresh, unloaded)
		if p.ready() || p.core != nil || p.sequence != 0 {
			t.Fatal("unload retained prior player lifetime")
		}
		p.observe(StorySensorKey{0x4786c0e0, 12, 5}, SAActivityClientRequestRefresh, content)
		foreign := append([]byte(nil), native...)
		writeMSBUintBits(foreign, 11, 32, 0x11111111)
		p.observe(StorySensorKey{0x4786c0e0, 12, 5}, SAKind06, foreign)
		if p.ready() {
			t.Fatal("foreign player core admitted")
		}
		p.observe(StorySensorKey{0x4786c0e0, 12, 5}, SAKind06, native[:len(native)-1])
		if p.ready() {
			t.Fatal("truncated batch admitted")
		}
		wrong := append([]byte(nil), native...)
		writeMSBUintBits(wrong, 67, 32, 0x80000009)
		p.observe(StorySensorKey{0x4786c0e0, 12, 5}, SAKind06, wrong)
		if p.ready() {
			t.Fatal("mismatched content admitted")
		}
	}
}

func checkpointTestAdmission() ActivityAdmissionLayout {
	return ActivityAdmissionLayout{Registry: 0x4786c0e0, FirstPlayer: 5, PlayerSlots: 16, Scoreboard: 0, Timer: 2, Lifetime: 3}
}
