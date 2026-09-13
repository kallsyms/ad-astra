package bap

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"
)

func TestMissionRewardEncodingMatchesHardware(t *testing.T) {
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
		items = append(items, missionRewardItem{state, item.Quantity, item.Kind})
	}
	got, bits, err := buildMissionRewardRecord(items)
	want, decodeErr := hex.DecodeString(fixture.Record)
	if err != nil || decodeErr != nil || bits != fixture.Bits || !bytes.Equal(got, want) {
		t.Fatalf("native rewards differ: bits=%d err=%v decode=%v", bits, err, decodeErr)
	}
	items[0].State = append([]byte(nil), items[0].State...)
	writeMSBUintBits(items[0].State, 1, 64, 0x60000019ff001234)
	changed, _, err := buildMissionRewardRecord(items)
	if err != nil || readMSBUintBits(changed, 49, 64) != 0x60000019ff001234 {
		t.Fatal("new runtime identity not embedded", err)
	}
	items[0].Quantity = 0
	if _, _, err = buildMissionRewardRecord(items); err == nil {
		t.Fatal("zero reward accepted")
	}
}
