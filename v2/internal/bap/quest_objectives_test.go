package bap

import (
	"bytes"
	"encoding/hex"
	"testing"
)

func TestQuestObjectiveLiveVectors(t *testing.T) {
	t.Parallel()
	// Independent 33-byte schema-built packet accepted by RPCS3 September 11:
	// selectors were all -1; root.6 alone displayed 2/10 and 10%.
	want, _ := hex.DecodeString("030000000500000065000000010000000100000001000000010000000100000000")
	got, err := BuildQuestObjectiveDelta([]int32{2, 50})
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("encoded %x: %v", got, err)
	}
	decoded, err := DecodeQuestObjectiveDelta(want)
	if err != nil || decoded != [8]int32{2, 50} {
		t.Fatalf("decoded %+v: %v", decoded, err)
	}
	for n := 0; n < len(want); n++ {
		if _, err := DecodeQuestObjectiveDelta(want[:n]); err == nil {
			t.Fatalf("accepted truncation %d", n)
		}
	}
	bad := append([]byte(nil), want...)
	bad[len(bad)-1] |= 1
	if _, err := DecodeQuestObjectiveDelta(bad); err == nil {
		t.Fatal("accepted nonzero padding")
	}
	if _, err := DecodeQuestObjectiveDelta(append(want, 0)); err == nil {
		t.Fatal("accepted trailing byte")
	}
	bad = append([]byte(nil), want...)
	bad[0] |= 0x80
	if _, err := DecodeQuestObjectiveDelta(bad); err == nil {
		t.Fatal("accepted other item fields")
	}
}

func TestQuestObjectiveValidation(t *testing.T) {
	t.Parallel()
	for _, bad := range [][]int32{{-1}, make([]int32, 9)} {
		if _, err := BuildQuestObjectiveDelta(bad); err == nil {
			t.Fatalf("accepted %+v", bad)
		}
	}
	b, err := BuildQuestObjectiveDelta(nil)
	if err != nil {
		t.Fatal(err)
	}
	x, err := DecodeQuestObjectiveDelta(b)
	if err != nil || x != [8]int32{} {
		t.Fatalf("empty objectives %+v: %v", x, err)
	}
}
