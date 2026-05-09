package demonware

import (
	"encoding/hex"
	"testing"
)

func TestByteBufferEncodesTypedValues(t *testing.T) {
	buf := NewByteBuffer()
	buf.UByte(0xab)
	buf.UInt32(0x11223344)
	buf.UInt64(0x1122334455667788)
	buf.Blob([]byte{0xaa, 0xbb})

	got := hex.EncodeToString(buf.Bytes())
	want := "03ab08443322110a88776655443322111302000000aabb"
	if got != want {
		t.Fatalf("bytebuffer = %s, want %s", got, want)
	}
}

func TestBuildLobbyPushPayload(t *testing.T) {
	got := hex.EncodeToString(BuildLobbyPushPayload(0xab, []byte{1, 2, 3}))
	want := "08ab000000010203"
	if got != want {
		t.Fatalf("push payload = %s, want %s", got, want)
	}
}
