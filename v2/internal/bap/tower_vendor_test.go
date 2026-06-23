package bap

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

var xanderCaptureServiceToken = [8]byte{0x00, 0x00, 0xf1, 0x37, 0x6a, 0x2e, 0x08, 0x8e}

func TestBuildXanderPreSelectorState(t *testing.T) {
	resp, err := BuildXanderPreSelectorState(xanderCaptureServiceToken, 0)
	if err != nil {
		t.Fatal(err)
	}
	if resp.Context != 222 || resp.RowKind != SASensorAuthUpdate || len(resp.Body) != 62 {
		t.Fatalf("response = context %d kind 0x%x body len %d", resp.Context, resp.RowKind, len(resp.Body))
	}
	payload := resp.Marshal()
	sum := sha256.Sum256(payload)
	if got := hex.EncodeToString(sum[:]); got != "9a7384f5ad2257809cd6ee7dd5b42a1c5229a39205758eaff884ed743604c0df" {
		t.Fatalf("payload sha256 = %s", got)
	}
	if got := readBE32(resp.Body, 0x24); got != 0x20000082 {
		t.Fatalf("body word 0x24 = 0x%08x, want 0x20000082", got)
	}
	if got := readBE32(resp.Body, 0x2c); got != 0x20da0575 {
		t.Fatalf("body word 0x2c = 0x%08x, want 0x20da0575", got)
	}
}

func TestBuildXanderOfferMaterializer(t *testing.T) {
	resp, err := BuildXanderOfferMaterializer(xanderCaptureServiceToken, 0)
	if err != nil {
		t.Fatal(err)
	}
	if resp.Context != 223 || resp.RowKind != SAReplicateMembership || len(resp.Body) != 1701 {
		t.Fatalf("response = context %d kind 0x%x body len %d", resp.Context, resp.RowKind, len(resp.Body))
	}
	payload := resp.Marshal()
	sum := sha256.Sum256(payload)
	if got := hex.EncodeToString(sum[:]); got != "c7d62cf56bd530f9b5296b73933011601ad5ad081c3769e1b907a11f6e8027fb" {
		t.Fatalf("payload sha256 = %s", got)
	}
	if got := readBE32(resp.Body, 0x08); got != 0x05401d16 {
		t.Fatalf("family word 0x08 = 0x%08x, want 0x05401d16", got)
	}
	if got := readBE32(resp.Body, 0x0c); got != 0x40aff800 {
		t.Fatalf("family word 0x0c = 0x%08x, want 0x40aff800", got)
	}
	if got := hex.EncodeToString(resp.Body[len(resp.Body)-12:]); got != "030000000040000811c9dc50" {
		t.Fatalf("offer tail = %s", got)
	}
}

func TestBuildXanderQuestAcceptBundleMatchesSource(t *testing.T) {
	payload, list, err := BuildXanderQuestAcceptBundle(XanderQuestAcceptInput{})
	if err != nil {
		t.Fatal(err)
	}
	if len(payload) != 4573 {
		t.Fatalf("payload len = %d, want 4573", len(payload))
	}
	sum := sha256.Sum256(payload)
	if got := hex.EncodeToString(sum[:]); got != "cd816ff616e3588e11971a96a4c59adefab3f7e04c3711feeaf94f92288868d2" {
		t.Fatalf("payload sha256 = %s", got)
	}
	if list.ParentCount() != 1 || list.ChildCount() != 2 {
		t.Fatalf("resource counts = parents %d children %d, want 1/2", list.ParentCount(), list.ChildCount())
	}
	parent := list.Parents[0]
	if parent.Type != 4 || parent.Key != defaultAccountParentKey || parent.Sequence != 0x161 {
		t.Fatalf("parent = %+v", parent)
	}
	selected := parent.Children[0]
	if selected.Token != selectedCharacterSummaryChildToken || selected.Key != 0x200000000ef35ec8 || len(selected.Body) != 4361 {
		t.Fatalf("selected child = token 0x%x key 0x%x len %d", selected.Token, selected.Key, len(selected.Body))
	}
	runtime := parent.Children[1]
	if runtime.Token != runtimeItemChildToken || runtime.Key != xanderQuestAcceptSourceKey || len(runtime.Body) != itemRowBodyLen {
		t.Fatalf("runtime child = token 0x%x key 0x%x len %d", runtime.Token, runtime.Key, len(runtime.Body))
	}
	if got := readMSBUintBits(runtime.Body, itemKindBitOffset, itemKindBitWidth); got != xanderQuestAcceptSourceKind {
		t.Fatalf("runtime item kind = 0x%04x, want 0x972c", got)
	}
}

func TestBuildXanderQuestAcceptBundleRewritesRuntimeReference(t *testing.T) {
	_, list, err := BuildXanderQuestAcceptBundle(XanderQuestAcceptInput{
		Sequence:      0x222,
		RuntimeKeyHex: "60000019d5beef01",
		RawBAPKind:    0x9730,
	})
	if err != nil {
		t.Fatal(err)
	}
	parent := list.Parents[0]
	if parent.Sequence != 0x222 {
		t.Fatalf("sequence = 0x%x, want 0x222", parent.Sequence)
	}
	selected := parent.Children[0]
	if got := countItemReference(selected.Body, 0x60000019d5beef01, 0x9730); got != 1 {
		t.Fatalf("rewritten selected refs = %d, want 1", got)
	}
	if got := countItemReference(selected.Body, xanderQuestAcceptSourceKey, xanderQuestAcceptSourceKind); got != 0 {
		t.Fatalf("captured selected refs still present = %d", got)
	}
	runtime := parent.Children[1]
	if runtime.Key != 0x60000019d5beef01 {
		t.Fatalf("runtime key = 0x%x, want 0x60000019d5beef01", runtime.Key)
	}
	if got := readMSBUintBits(runtime.Body, itemKindBitOffset, itemKindBitWidth); got != 0x9730 {
		t.Fatalf("runtime item kind = 0x%04x, want 0x9730", got)
	}
}

func readBE32(data []byte, offset int) uint32 {
	return uint32(data[offset])<<24 | uint32(data[offset+1])<<16 | uint32(data[offset+2])<<8 | uint32(data[offset+3])
}
