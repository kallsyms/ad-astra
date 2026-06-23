package bap

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

func TestBuildRahoolDecryptionBundleRewritesSequence(t *testing.T) {
	payload, list, err := BuildRahoolDecryptionBundle(RahoolDecryptionEngramTo8149, 0x222)
	if err != nil {
		t.Fatal(err)
	}
	if len(payload) != 4657 {
		t.Fatalf("payload len = %d, want 4657", len(payload))
	}
	sum := sha256.Sum256(payload)
	if got := hex.EncodeToString(sum[:]); got != "f847a59bc27e2dbe4cf5c7dc68c75f8dd1eacbc2d72b80c3a55c42296dac98ee" {
		t.Fatalf("payload sha256 = %s", got)
	}
	if list.ParentCount() != 1 || list.ChildCount() != 4 {
		t.Fatalf("resource counts = parents %d children %d, want 1/4", list.ParentCount(), list.ChildCount())
	}
	parent := list.Parents[0]
	if parent.Type != 4 || parent.Key != defaultAccountParentKey || parent.Sequence != 0x222 {
		t.Fatalf("parent = %+v", parent)
	}
	want := []struct {
		token uint32
		key   uint64
		len   int
	}{
		{BAP7BTokenRuntimeItem, 0x60000019d5b19ad0, 0},
		{BAP7BTokenRuntimeItem, 0x60000019d5b179f9, 155},
		{BAP7BTokenAccountContainer, defaultAccountParentKey, 24},
		{BAP7BTokenSelectedActivity, 0x200000000ef35ec8, 4389},
	}
	for i, wantChild := range want {
		child := parent.Children[i]
		if child.Token != wantChild.token || child.Key != wantChild.key || len(child.Body) != wantChild.len {
			t.Fatalf("child %d = token 0x%x key 0x%x len %d, want token 0x%x key 0x%x len %d",
				i, child.Token, child.Key, len(child.Body), wantChild.token, wantChild.key, wantChild.len)
		}
	}
	if got := readMSBUintBits(parent.Children[1].Body, itemKindBitOffset, itemKindBitWidth); got != 0x8149 {
		t.Fatalf("decrypted item kind = 0x%04x, want 0x8149", got)
	}
}
