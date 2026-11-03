package worldwire

import (
	"encoding/hex"
	"testing"
)

func TestNativeConnectClosedReasonDomain(t *testing.T) {
	// Native 008c9290 reads five bits, then validates 0 <= reason < 14.
	// Literal packets independently encode kind8/native12, both generations,
	// the reason, a linked-list terminator and zero padding.
	for _, tc := range []struct {
		name     string
		body     string
		reason   uint8
		accepted bool
	}{
		{"zero", "c8000c102030405060708000", 0, true},
		{"last-valid", "c8000c102030405060708068", 13, true},
		{"first-invalid", "c8000c102030405060708070", 14, false},
		{"wire-maximum", "c8000c1020304050607080f8", 31, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body, err := hex.DecodeString(tc.body)
			if err != nil {
				t.Fatal(err)
			}
			messages, err := ParsePeerControlPacket(body)
			if !tc.accepted {
				if err == nil || len(messages) != 0 {
					t.Fatalf("invalid native reason returned messages=%v, error=%v", messages, err)
				}
				return
			}
			if err != nil || len(messages) != 1 {
				t.Fatalf("native close fixture: messages=%v, error=%v", messages, err)
			}
			want := ConnectClosed{RecipientGeneration: 0x10203040, SenderGeneration: 0x50607080, Reason: tc.reason}
			if got, ok := messages[0].(ConnectClosed); !ok || got != want {
				t.Fatalf("native close = %#v, want %#v", messages[0], want)
			}
			if got := hex.EncodeToString(MarshalPeerControlPacket(want)); got != tc.body {
				t.Fatalf("native close encoding = %s, want %s", got, tc.body)
			}
		})
		if !tc.accepted {
			t.Run(tc.name+"-writer", func(t *testing.T) {
				defer func() {
					if recover() == nil {
						t.Fatal("writer accepted an invalid native close reason")
					}
				}()
				MarshalPeerControlPacket(ConnectClosed{Reason: tc.reason})
			})
		}
	}
}

func TestInvalidLaterCloseRejectsWholeControlPacket(t *testing.T) {
	// The first close has valid reason0; the second has invalid reason14.
	// The second kind begins at bit94 (zero-based), not a byte boundary.
	body, err := hex.DecodeString("c8000c1020304050607080048000c1020304050607080700")
	if err != nil {
		t.Fatal(err)
	}
	if messages, err := ParsePeerControlPacket(body); err == nil || len(messages) != 0 {
		t.Fatalf("partially accepted linked packet: messages=%v, error=%v", messages, err)
	}
}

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
