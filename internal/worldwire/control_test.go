package worldwire

import (
	"encoding/hex"
	"testing"
)

func TestNativeRefusalControlFixtures(t *testing.T) {
	for _, tc := range []struct {
		body   string
		kind   PeerMessageKind
		reason uint8
	}{
		{"c6000c0000000000000c4540", PeerConnectRefuse, 2},
		{"cd0018cb270b4d732282da4134b404be8e49ba10", PeerJoinRefuse, 4},
	} {
		body, _ := hex.DecodeString(tc.body)
		messages, err := ParsePeerControlPacket(body)
		if err != nil || len(messages) != 1 || messages[0].peerKind() != tc.kind {
			t.Fatalf("native control: %v %v", messages, err)
		}
		switch message := messages[0].(type) {
		case ConnectRefuse:
			if message.InitialSequence != 0xc45 || message.Reason != tc.reason {
				t.Fatalf("connect refusal = %+v", message)
			}
		case JoinRefuse:
			if message.SessionID != 0xcb270b4d732282da || message.JoinID != 0x4134b404be8e49ba || message.Reason != tc.reason {
				t.Fatalf("join refusal = %+v", message)
			}
		}
		for i := 0; i < len(body); i++ {
			if _, err := ParsePeerControlPacket(body[:i]); err == nil {
				t.Fatalf("accepted truncated control length %d", i)
			}
		}
		wrongSize := append([]byte(nil), body...)
		wrongSize[2]++
		if _, err := ParsePeerControlPacket(wrongSize); err == nil {
			t.Fatal("accepted incorrect native object size")
		}
		if _, err := ParsePeerControlPacket(append(append([]byte(nil), body...), 0)); err == nil {
			t.Fatal("accepted trailing bytes after linked packet")
		}
		body[len(body)-1] |= 1
		if _, err := ParsePeerControlPacket(body); err == nil {
			t.Fatal("accepted nonzero trailing padding")
		}
	}
}
