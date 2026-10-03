package stun

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"github.com/kallsyms/ad-astra/internal/peerprofile"
	"github.com/kallsyms/ad-astra/internal/worldwire"
)

// The local connection state comes from that sender's EARLIER request. Every
// input precedes the target; target bytes are used only for comparison. Two
// connection neighborhoods and both roles are covered, in one independent run.
func TestRetailConnectionCausalResponses(t *testing.T) {
	retailConnectionResponses(t)
}

type causalConnectionResponse struct {
	plaintext    []byte
	localFrame   int
	localRequest []byte
}

func retailConnectionResponses(t *testing.T) map[int]causalConnectionResponse {
	t.Helper()
	var fixture struct {
		Packets []struct {
			Frame int    `json:"frame"`
			Hex   string `json:"plaintext_hex"`
		} `json:"packets"`
		Cases []struct {
			LocalState      int   `json:"local_state_frame"`
			Inputs          []int `json:"input_frames"`
			Target          int   `json:"target_frame"`
			LaterAcceptance int   `json:"later_acceptance_frame"`
		} `json:"cases"`
	}
	raw, err := os.ReadFile("testdata/retail-20260911-connections.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	packets := make(map[int][]byte)
	for _, packet := range fixture.Packets {
		body, err := hex.DecodeString(packet.Hex)
		if err != nil {
			t.Fatal(err)
		}
		packets[packet.Frame] = body
	}
	generated := make(map[int]causalConnectionResponse)
	for _, tc := range fixture.Cases {
		t.Run(fmt.Sprintf("frame%d", tc.Target), func(t *testing.T) {
			messages, err := worldwire.ParsePeerControlPacket(packets[tc.LocalState])
			if err != nil || len(messages) != 1 {
				t.Fatalf("local state: %v", err)
			}
			local, ok := messages[0].(worldwire.ConnectRequest)
			if !ok || tc.LocalState >= tc.Target {
				t.Fatal("local state must be an earlier request")
			}
			a := &peerConnectionAttempt{
				connection:       peerprofile.ConnectionAttempt{Generation: local.Generation, InitialSequence: local.InitialSequence, Address: local.Address},
				requestPublished: true,
			}
			var replies [][]byte
			for _, frame := range tc.Inputs {
				if frame >= tc.Target {
					t.Fatal("input reaches expected target")
				}
				replies = append(replies, a.handleControl(packets[frame], 0)...)
			}
			if len(replies) != 1 || !bytes.Equal(replies[0], packets[tc.Target]) {
				t.Fatalf("generated response differs: got %x, want %x", replies, packets[tc.Target])
			}
			generated[tc.Target] = causalConnectionResponse{plaintext: replies[0], localFrame: tc.LocalState, localRequest: packets[tc.LocalState]}
			if tc.LaterAcceptance != 0 {
				a.handleControl(packets[tc.LaterAcceptance], 0)
				if !a.accepted() {
					t.Fatal("same transaction rejected after recoverable refusal")
				}
			}
		})
	}
	return generated
}
