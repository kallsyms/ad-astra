package bap

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

func TestMissionRewardEncodingMatchesHardware(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile("../../../captures/ps3/analysis/20260912-mission-reconciliation/reward-record.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Record string
		Bits   int
		Items  []struct {
			State    string
			Quantity uint32
			Kind     uint16
		}
	}
	if err = json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	var items []missionRewardItem
	for _, item := range fixture.Items {
		state, err := hex.DecodeString(item.State)
		if err != nil {
			t.Fatal(err)
		}
		decoded, err := DecodeRuntimeItemState(state)
		if err != nil {
			t.Fatal(err)
		}
		items = append(items, missionRewardItem{decoded, item.Quantity, item.Kind})
	}
	got, bits, err := buildMissionRewardRecord(items)
	want, decodeErr := hex.DecodeString(fixture.Record)
	if err != nil || decodeErr != nil || bits != fixture.Bits || !bytes.Equal(got, want) {
		t.Fatalf("native rewards differ: bits=%d err=%v decode=%v", bits, err, decodeErr)
	}
	// Membership refresh must preserve committed results already on the board.
	character := uint64(91)
	statistics := []*float32{resourcePointer(float32(17)), resourcePointer(float32(4))}
	board := ActivityScoreboard{Players: resourcePointer([]ActivityScoreboardPlayer{{CharacterKey: &character, Statistics: &statistics, Rewards: &items}})}
	record, err := board.marshal(false)
	if err != nil {
		t.Fatal(err)
	}
	for _, sparse := range []bool{false, true} {
		body, bits, err := towerCommonPlayers(record.Data, record.Bits, [20]uint64{character, 92}, sparse)
		if err != nil {
			t.Fatal("committed scoreboard rejected during refresh", err)
		}
		refreshed, reset, err := parseActivityScoreboard(initialSensorRecord{body, bits})
		if err != nil || reset || refreshed.Players == nil {
			t.Fatal("invalid refreshed scoreboard", err)
		}
		player := (*refreshed.Players)[0]
		if !reflect.DeepEqual(player.Statistics, &statistics) || !reflect.DeepEqual(player.Rewards, &items) || player.ClearRewards {
			t.Fatal("membership refresh erased statistics or committed rewards")
		}
	}
	items[0].State.Key = 0x60000019ff001234
	changed, _, err := buildMissionRewardRecord(items)
	if err != nil || readMSBUintBits(changed, 49, 64) != 0x60000019ff001234 {
		t.Fatal("new runtime identity not embedded", err)
	}
	items[0].Quantity = 0
	if _, _, err = buildMissionRewardRecord(items); err == nil {
		t.Fatal("zero reward accepted")
	}
}
