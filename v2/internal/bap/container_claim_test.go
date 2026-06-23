package bap

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

func TestCapturedContainerClaim0195Classifier(t *testing.T) {
	payload, err := hex.DecodeString("01959495000000000000000096158000000100")
	if err != nil {
		t.Fatal(err)
	}
	req, ok := ParseVaultTransferRequest(payload)
	if !ok {
		t.Fatal("0x0195 claim payload did not parse")
	}
	if !IsCapturedContainerClaim0195(req) {
		t.Fatalf("captured 0x0195 claim not classified: %+v", req)
	}

	transfer, ok := ParseVaultTransferRequest([]byte{
		0x01, 0x95, 0x9a, 0x82,
		0x60, 0x00, 0x00, 0x19, 0xd4, 0x57, 0x93, 0x72,
		0x8e, 0x0e, 0x80, 0x00, 0x00, 0x01, 0x00,
	})
	if !ok {
		t.Fatal("0x0195 vault payload did not parse")
	}
	if IsCapturedContainerClaim0195(transfer) {
		t.Fatalf("vault transfer misclassified as captured claim: %+v", transfer)
	}
}

func TestBuildContainerClaimBundleMatchesSource(t *testing.T) {
	payload, list, err := BuildContainerClaimBundle(ContainerClaimBundleInput{})
	if err != nil {
		t.Fatal(err)
	}
	if len(payload) != 530 {
		t.Fatalf("container claim payload len = %d, want 530", len(payload))
	}
	sum := sha256.Sum256(payload)
	if got := hex.EncodeToString(sum[:4]); got != "4b7f8629" {
		t.Fatalf("container claim payload sha prefix = %s, want 4b7f8629", got)
	}
	if list.ParentCount() != 1 || list.ChildCount() != 2 {
		t.Fatalf("container claim counts = parents %d children %d, want 1/2", list.ParentCount(), list.ChildCount())
	}
	parent := list.Parents[0]
	if parent.Type != 4 || parent.Key != defaultAccountParentKey || parent.Sequence != 0x187 || parent.Flags != 0 {
		t.Fatalf("container claim parent = %+v", parent)
	}
	if parent.Children[0].Token != accountSummaryChildToken || parent.Children[0].Key != defaultAccountParentKey || len(parent.Children[0].Body) != 218 {
		t.Fatalf("container claim child 0 = token %#x key %#x len %d", parent.Children[0].Token, parent.Children[0].Key, len(parent.Children[0].Body))
	}
	if parent.Children[1].Token != selectedCharacterSummaryChildToken || parent.Children[1].Key != selectedCharacterResourceKey || len(parent.Children[1].Body) != 255 {
		t.Fatalf("container claim child 1 = token %#x key %#x len %d", parent.Children[1].Token, parent.Children[1].Key, len(parent.Children[1].Body))
	}
}

func TestBuildContainerClaimBundleRewritesParent(t *testing.T) {
	payload, list, err := BuildContainerClaimBundle(ContainerClaimBundleInput{
		ParentKeyHex: "4000000000001234",
		Sequence:     0x1a2,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(payload) != 530 {
		t.Fatalf("rewritten container claim payload len = %d, want 530", len(payload))
	}
	parent := list.Parents[0]
	if parent.Key != 0x4000000000001234 || parent.Sequence != 0x1a2 {
		t.Fatalf("rewritten container claim parent = %+v", parent)
	}
	if parent.Children[0].Key != 0x4000000000001234 {
		t.Fatalf("rewritten account child key = %#x, want 0x4000000000001234", parent.Children[0].Key)
	}
}
