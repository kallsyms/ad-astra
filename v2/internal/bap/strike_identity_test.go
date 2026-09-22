package bap

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func TestStrikeBootstrapUsesLiveAccountIdentity(t *testing.T) {
	f := loadSelectedAccountBurstFixtureForTest(t, "strike-setup")
	req, err := ParseSelectedAccountRequest(f.CapturedRequestPayload)
	if err != nil {
		t.Fatal(err)
	}
	_, data, ok := selectedAccountSchemaBody(req)
	if !ok {
		t.Fatal("missing join identity")
	}
	data = append([]byte(nil), data...)
	for i := 12; i < 36; i++ {
		data[i] ^= 0x35
	}
	binary.BigEndian.PutUint64(data[36:44], selectedCharacterResourceKey+0x1000000)
	found := false
	for _, row := range f.Responses {
		if row.RowKind != SAReplicateMembership {
			continue
		}
		before, ok := decodeTowerMembership(row.Body)
		if !ok {
			t.Fatal("membership decode")
		}
		original := append([]byte(nil), row.Body...)
		out := projectSoloSceneIdentity(row, data)
		after, ok := decodeTowerMembership(out.Body)
		if !ok || !bytes.Equal(after.Slots[0].Identity[:32], data[12:44]) || !bytes.Equal(after.Slots[0].Identity[32:], before.Slots[0].Identity[32:]) {
			t.Fatal("live identity/server nonce not preserved")
		}
		if !bytes.Equal(original, row.Body) {
			t.Fatal("mutated shared fixture")
		}
		found = true
	}
	if !found {
		t.Fatal("no membership fixture")
	}
	var oldKey [8]byte
	binary.BigEndian.PutUint64(oldKey[:], selectedCharacterResourceKey)
	changed := 0
	for _, name := range []string{"strike-heartbeat-2", "strike-handoff", "strike-player-ready"} {
		f := loadSelectedAccountBurstFixtureForTest(t, name)
		for _, row := range f.Responses {
			if row.RowKind != SASensorAuthUpdate {
				continue
			}
			probe := append([]byte(nil), row.Body...)
			if !replaceAllEqualLengthBits(probe, oldKey[:], data[36:44]) {
				continue
			}
			original := append([]byte(nil), row.Body...)
			out := projectSoloSceneIdentity(row, data)
			if !bytes.Equal(out.Body, probe) || !bytes.Equal(original, row.Body) {
				t.Fatal("sensed character binding/fixture isolation")
			}
			changed++
		}
	}
	if changed == 0 {
		t.Fatal("reference contains no sensed character identity")
	}
}
