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
)

func TestDevilsCheckpointPlayerAuthorityMatchesNative(t *testing.T) {
	// July27 primary9799/9839: complete reset, including neutral sensed state.
	// Neither active nor empty sensed state contains captured identity.
	for _, tc := range []struct {
		name string
		key  uint64
		raw  string
	}{
		{"owned", 0x200000000ef35ec8, "dfffffffe0472771414000000000200000000ef35ec8000c17801000000016ffffffff02393b8a0a00000000000000000000000000006000007fffffff00000000"},
		{"empty", 0, "dfffffffe04727714140000000000000000000000000000c17800ffffffff6ffffffff02393b8a0a00000000000000000000000000006000007fffffff00000000"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			native, _ := hex.DecodeString(tc.raw)
			want := native
			got := devilsCheckpointResetPlayer(tc.key)
			if got.Bits != 520 || !bytes.Equal(got.Data, want) {
				t.Fatalf("reset %d %x want%x", got.Bits, got.Data, want)
			}
		})
	}
	// July27 primary9866: resume admits the player with current content/core
	// and fractional level, and separately enables all unassigned slots.
	want, _ := hex.DecodeString("e0000000a0472771724209182298200000000ef35ec8010c17801000000000")
	r := newBubbleReader(want)
	r.u(2)
	core := readOpaqueBits(r, 72)
	level := math.Float32frombits(uint32(readMSBUintBits(want, 77, 32)))
	got, n, err := buildGuardianShipPlayer(core, 2, 0x200000000ef35ec8, level)
	if err != nil || n != 244 || !bytes.Equal(got, want) {
		t.Fatalf("resume %x %d %v", got, n, err)
	}
	empty, _ := hex.DecodeString("dfffffffe04727714140000000000000000000000000010c17800fffffffe0")
	got, n = guardianEmptyPlayerRecord()
	if n != 244 || !bytes.Equal(got, empty) {
		t.Fatal("empty resume does not match9866")
	}
	timer, _ := hex.DecodeString("c00000001ffffffff0000000100000001000000007f000000800000000")
	got, n = guardianInactiveTimerRecord()
	if n != 228 || !bytes.Equal(got, timer) {
		t.Fatal("reset timer differs from9799/9839")
	}
}

func TestDevilsCheckpointGeneratedPlayersCompleteWithoutCapturedState(t *testing.T) {
	const key = 0x20000000abcdef01
	stats := missionStats{Kills: 17, Primary: 11, Precision: 3, Deaths: 1}
	records, err := devilsCheckpointPlayerRecords(key, stats, nil)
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
	combined, err := devilsCheckpointAppendPlayers(scene, records)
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
	if _, err := checkpointOwnedScene(combined); err == nil {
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
			want, bits, e := guardianCommonPlayerRecord(key, stats)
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
	active, bits, err := buildGuardianShipPlayer(core, 19, key, 15.25)
	if err != nil {
		t.Fatal(err)
	}
	records, err = devilsCheckpointPlayerRecords(key, stats, &initialSensorRecord{active, bits})
	if err != nil || len(records) != 16 {
		t.Fatalf("resume records%d %v", len(records), err)
	}
	for _, r := range records {
		if r.Key.Variant != 12 || r.Bits != 244 || readMSBUintBits(r.Data, 176, 8) != 1 || bitAt(r.Data, 243) != 0 {
			t.Fatal("unexpected resume state")
		}
	}
	if _, err := devilsCheckpointAppendPlayers(combined, records); err == nil {
		t.Fatal("duplicate players accepted")
	}
	if _, err := devilsCheckpointPlayerRecords(0, stats, nil); err == nil {
		t.Fatal("zero identity accepted")
	}
	if _, err := devilsCheckpointPlayerRecords(key+1, stats, &initialSensorRecord{active, bits}); err == nil {
		t.Fatal("foreign active player accepted")
	}
	records[0].Key.Key++
	if _, err := devilsCheckpointAppendPlayers(scene, records); err == nil {
		t.Fatal("foreign registry accepted")
	}
	for i := range len(scene) {
		if _, err := devilsCheckpointAppendPlayers(scene[:i], nil); err == nil {
			t.Fatalf("truncated scene%d accepted", i)
		}
	}
}

func checkpointPlayerTestStore(t *testing.T, ctx context.Context) (*db.Store, db.Account, db.Character) {
	t.Helper()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "checkpoint.sqlite"), "tower-solo-gold")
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
	key, stats, err := devilsCheckpointOwnedPlayerState(ctx, a, s)
	want, _ := parseHexUint64(character.RuntimeKeyHex)
	if err != nil || key != want || stats != (missionStats{Kills: 7, Primary: 4, Precision: 2, Deaths: 1}) {
		t.Fatalf("state%x %+v %v", key, stats, err)
	}
	a.owner = "foreign/character"
	if _, _, err := devilsCheckpointOwnedPlayerState(ctx, a, s); err == nil {
		t.Fatal("foreign launch accepted")
	}
}

func TestDevilsCheckpointPlayerAdmissionIndependentFreshInputs(t *testing.T) {
	native, _ := hex.DecodeString("80a8f0d81c03600170000000502393b8b921048c114c000000000000000000060000080000000000000010")
	content, _ := hex.DecodeString("0000003780000002")
	unloaded, _ := hex.DecodeString("000000377fffffff")
	for _, senseFirst := range []bool{false, true} {
		var p devilsCheckpointPlayerAdmission
		if senseFirst {
			p.observe(SAKind06, native)
		} else {
			p.observe(SAActivityClientRequestRefresh, content)
		}
		if p.ready() {
			t.Fatal("partial admission ready")
		}
		if senseFirst {
			p.observe(SAActivityClientRequestRefresh, content)
		} else {
			p.observe(SAKind06, native)
		}
		if !p.ready() || p.sequence != 1 || hex.EncodeToString(p.core) != "80000002811c9dc5c9" {
			t.Fatalf("native admission%+v", p)
		}
		before := append([]byte(nil), p.core...)
		stale := append([]byte(nil), native...)
		writeMSBUintBits(stale, 67, 32, 0x80000009)
		p.observe(SAKind06, stale) // same sequence cannot overwrite fresh metadata
		if !bytes.Equal(before, p.core) {
			t.Fatal("duplicate sequence replaced core")
		}
		p.observe(SAActivityClientRequestRefresh, unloaded)
		if p.ready() || p.core != nil || p.sequence != 0 {
			t.Fatal("unload retained prior player lifetime")
		}
		p.observe(SAActivityClientRequestRefresh, content)
		foreign := append([]byte(nil), native...)
		writeMSBUintBits(foreign, 11, 32, 0x11111111)
		p.observe(SAKind06, foreign)
		if p.ready() {
			t.Fatal("foreign player core admitted")
		}
		p.observe(SAKind06, native[:len(native)-1])
		if p.ready() {
			t.Fatal("truncated batch admitted")
		}
		wrong := append([]byte(nil), native...)
		writeMSBUintBits(wrong, 67, 32, 0x80000009)
		p.observe(SAKind06, wrong)
		if p.ready() {
			t.Fatal("mismatched content admitted")
		}
	}
}

func TestDevilsCheckpointRetryProjectionPreservesBarrierTokens(t *testing.T) {
	fixture, err := devilsLairProjectionCache()
	if err != nil {
		t.Fatal(err)
	}
	core, _ := hex.DecodeString("80000013811c9dc5c9")
	data, bits, err := buildGuardianShipPlayer(core, 19, 0x20000000abcdef01, 40)
	if err != nil {
		t.Fatal(err)
	}
	live := initialSensorRecord{data, bits}
	seen := 0
	for _, row := range devilsLairProjectionRows["objective.activate/devils_lair_barrier"] {
		body := fixture.rows[row].Body
		before, err := parseSensorInitializationRecords(body)
		if err != nil {
			t.Fatal(err)
		}
		got, err := devilsCheckpointProjectPlayer(body, live)
		if err != nil {
			t.Fatal(err)
		}
		after, err := parseSensorInitializationRecords(got)
		if err != nil {
			t.Fatal(err)
		}
		for i, r := range before.Records {
			changed := after.Records[i]
			if r.Key != (StorySensorKey{0x4786c0e0, 12, 5}) {
				if !reflect.DeepEqual(r, changed) {
					t.Fatal("unrelated record changed")
				}
				continue
			}
			seen++
			tokenStart, tokenEnd, err := playerObjectTokenSpan(r.initialSensorRecord)
			if err != nil {
				t.Fatal(err)
			}
			if readMSBUintBits(r.Data, tokenStart, 4) != 1 || readMSBUintBits(r.Data, tokenStart+4, 32) != 0x1c450a3d {
				t.Fatal("test lost native console token")
			}
			reader := newBubbleReader(r.Data)
			reader.Position = 74
			fields, err := scanSelectedSchema(reader, 0x80802619, -1, 0)
			if err != nil {
				t.Fatal(err)
			}
			level := fields[1]
			if readMSBUintBits(changed.Data, level.Start, 32) != uint64(math.Float32bits(40)) || readMSBUintBits(changed.Data, 2, 32) != 0x80000013 {
				t.Fatal("live core/level not projected")
			}
			if changed.Bits != r.Bits {
				t.Fatal("record extent changed")
			}
			for bit := 0; bit < r.Bits; bit++ {
				if (bit >= 2 && bit < 74) || (bit >= level.Start && bit < level.End) {
					continue
				}
				if bitAt(changed.Data, bit) != bitAt(r.Data, bit) {
					t.Fatalf("unrelated player bit%d changed (token span%d..%d)", bit, tokenStart, tokenEnd)
				}
			}
		}
	}
	if seen != 1 {
		t.Fatalf("owned players found%d", seen)
	}
	// Invalid authority and sensed overlays are rejected rather than offset-guessed.
	bad := live
	bad.Data = append([]byte(nil), data...)
	setBit(bad.Data, 243, 1)
	if _, err := devilsCheckpointProjectPlayer(fixture.rows[storyProjectionRow{1, 4103, 766}].Body, bad); err == nil {
		t.Fatal("sensed resume accepted")
	}
}
