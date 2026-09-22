package bap

import (
	"bytes"
	"encoding/hex"
	"testing"
)

// Native July27 primary8813 activates sq_tank__tank generation1 while the
// squad's single dynamic-member slot has demand0. A fixed actor is not supplied
// by that dynamic demand. AA demonstrated two live Sepiks with actor4 + demand1.
func TestDevilsLairSepiksFixedBossNativeWalker(t *testing.T) {
	fixture, err := readDevilsLairProjection(bytes.NewReader(strikeProjectionFixture(t)))
	if err != nil {
		t.Fatal(err)
	}
	native, err := readInitialSensorRecords(fixture.rows[storyProjectionRow{1, 8813, 190}].Body)
	if err != nil {
		t.Fatal(err)
	}
	squad := native[StorySensorKey{0x634863c2, 1, 3}]
	expected, _ := hex.DecodeString("6c690c7841200008c00020000000600065f142000000050848")
	if squad.Bits != 199 || !bytes.Equal(squad.Data, expected) {
		t.Fatal("native Walker squad fixture changed")
	}
	// Field0's explicit AI ref ends at58; fields1/2 are absent. Root3 is the
	// counted s16 array (4-bit count, values biased32768), then root4 and5.
	r := newBubbleReader(squad.Data)
	if r.bit() || !r.bit() || !r.bit() || r.u(32) != 0x634863c2 || r.u(7) != 4 || r.u(16) != 0x8000 || r.u(2) != 0 || !r.bit() || r.u(4) != 1 || r.u(16) != 0x8000 || r.bit() || !r.bit() || r.u(31) != 1 || r.err != nil {
		t.Fatal("native fixed-actor squad demand is not zero")
	}
	actor := native[StorySensorKey{0x634863c2, 2, 4}]
	expected, _ = hex.DecodeString("600000005300")
	if actor.Bits != 45 || !bytes.Equal(actor.Data, expected) {
		t.Fatal("native fixed actor changed")
	}
	guardsBody, err := devilsLairSepiksEncounterEffect("guards")
	if err != nil {
		t.Fatal(err)
	}
	guards, err := readInitialSensorRecords(guardsBody)
	if err != nil {
		t.Fatal(err)
	}
	bossActor := guards[StorySensorKey{0xfe8501fa, 2, 4}]
	if bossActor.Bits != actor.Bits || !bytes.Equal(bossActor.Data, actor.Data) {
		t.Fatal("Sepiks fixed actor is not native generation1/enabled authority")
	}
	bossBody, err := devilsLairSepiksEncounterEffect("boss")
	if err != nil {
		t.Fatal(err)
	}
	boss, err := readInitialSensorRecords(bossBody)
	if err != nil {
		t.Fatal(err)
	}
	if len(boss) != 2 {
		t.Fatal("boss effect scope changed")
	}
	if _, ok := boss[StorySensorKey{0xfe8501fa, 2, 4}]; ok {
		t.Fatal("boss stage reissues actor generation")
	}
	current := boss[StorySensorKey{0xfe8501fa, 1, 3}]
	r = newBubbleReader(current.Data)
	if r.bit() || !r.bit() || !r.bit() || r.u(32) != 0xfe8501fa || r.u(7) != 4 || r.u(16) != 0x8001 || r.u(2) != 0 || !r.bit() || r.u(4) != 1 {
		t.Fatal("Sepiks squad prefix changed")
	}
	if got := int(r.u(16)) - 32768; got != 0 {
		t.Fatalf("fixed Sepiks actor already enabled: additional demand=%d, want0", got)
	}
	if r.bit() || !r.bit() || r.u(31) != 1 {
		t.Fatal("squad activation field5 removed")
	}
	if r.u(6) != 0 || !r.bit() || r.u(6) != 4 || !r.bit() || r.u(5) != 7 {
		t.Fatal("boss routing is not authored slot3/policy6")
	}
	if r.bit() || r.u(2) != 1 || r.u(3) != 1 || r.bit() || r.bit() || r.err != nil || r.Position != current.Bits {
		t.Fatal("unrelated squad state changed")
	}
}
