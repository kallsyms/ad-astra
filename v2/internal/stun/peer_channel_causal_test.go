package stun

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/internal/peerprofile"
	"github.com/kallsyms/ad-astra/internal/stunwire"
	"github.com/kallsyms/ad-astra/internal/worldwire"
)

func (a *peerConnectionAttempt) flushEstablishment(now int64) ([]byte, error) {
	body, commit, err := a.prepareInitialChannel(now)
	if err == nil && commit != nil {
		commit()
	}
	return body, err
}

// These are two connection neighborhoods in ONE independent retail run. Local
// state and response input precede both targets. No target is decoded into the
// generator. The owner clock is only constrained to be beyond the native
// 2044-unit saturation threshold; exact dispatch clock recovery is unnecessary
// for these first sends. Opposite-direction 512/12948 have unsaturated delay
// fields and are deliberately not claimed by this clock-independent oracle.
func TestRetailInitialReliableAndAckCausal(t *testing.T) {
	retailInitialReliableResponses(t)
}

func retailInitialReliableResponses(t *testing.T) map[int]causalConnectionResponse {
	t.Helper()
	generated := make(map[int]causalConnectionResponse)
	var fixture struct {
		Packets []struct {
			Frame int    `json:"frame"`
			Hex   string `json:"plaintext_hex"`
		} `json:"packets"`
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
	for _, tc := range []struct {
		local, response, target int
		establishment, ack      string
	}{
		{507, 508, 510, "0ada05b8ffa80195470008000000880000009400", "02da05b8ffc0"},
		{12943, 12944, 12946, "0de005c8ffa8019547000800000098000000a000", "05e005c8ffc0"},
	} {
		t.Run(fmt.Sprintf("frame%d", tc.target), func(t *testing.T) {
			messages, err := worldwire.ParsePeerControlPacket(packets[tc.local])
			if err != nil || len(messages) != 1 {
				t.Fatalf("earlier local request: %v", err)
			}
			request, ok := messages[0].(worldwire.ConnectRequest)
			if !ok {
				t.Fatal("local state is not a request")
			}
			attempt := &peerConnectionAttempt{
				connection: peerprofile.ConnectionAttempt{
					Generation:      request.Generation,
					InitialSequence: request.InitialSequence,
					Address:         request.Address,
				},
				requestPublished: true,
			}
			if replies := attempt.handleControl(packets[tc.response], 9_900); len(replies) != 0 {
				t.Fatalf("unexpected immediate control outputs: %x", replies)
			}
			prepared, discard, err := attempt.prepareInitialChannel(10_000)
			if err != nil || discard == nil || hex.EncodeToString(prepared) != tc.establishment {
				t.Fatalf("failed preparing first output: %x (%v)", prepared, err)
			}
			// Simulate encryption/write rejection: deliberately do not commit.
			if !attempt.establishmentPending || attempt.establishmentCarrier != nil {
				t.Fatal("unsent preparation consumed queued establishment")
			}
			session := &demonwareBDDTLSSession{
				peerAttempt: attempt, handshakeState: bddtlsEstablished, clientTag: []byte{1, 2},
				keys: &stunwire.BDDTLSKeys{CipherKey: bytes.Repeat([]byte{3}, 16), HMACKey: bytes.Repeat([]byte{4}, 24)},
			}
			for i, expected := range []string{tc.establishment, tc.ack} {
				// Exercise the actual native delay saturation, then the unchanged
				// receive-head rule. Neither clock is fitted to target bytes.
				outputs := pumpPlaintexts(t, session, 10_000+int64(i)*100)
				if len(outputs) != 1 {
					t.Fatalf("full pump outputs: %x", outputs)
				}
				body := outputs[0]
				if hex.EncodeToString(body) != expected {
					t.Fatalf("output %d: got %x (%v), want %s", i, body, err, expected)
				}
				generated[tc.target+i] = causalConnectionResponse{plaintext: body, localFrame: tc.local, localRequest: packets[tc.local]}
			}
			attempt.handleControl(packets[tc.response], 9_900)
			body, err := attempt.flushEstablishment(10_200)
			if err != nil || hex.EncodeToString(body) != tc.ack {
				t.Fatalf("duplicate response requeued establishment: %x (%v)", body, err)
			}
		})
	}
	for _, tc := range []struct {
		local, refusal, request, target int
	}{
		{504, 506, 507, 509},
		{12940, 12942, 12943, 12945},
	} {
		t.Run(fmt.Sprintf("retry%d", tc.target), func(t *testing.T) {
			messages, err := worldwire.ParsePeerControlPacket(packets[tc.local])
			if err != nil || len(messages) != 1 {
				t.Fatalf("earlier local request: %v", err)
			}
			request, ok := messages[0].(worldwire.ConnectRequest)
			if !ok {
				t.Fatal("local state is not a request")
			}
			a := &peerConnectionAttempt{connection: peerprofile.ConnectionAttempt{
				Generation:      request.Generation,
				InitialSequence: request.InitialSequence,
				Address:         request.Address,
			}}
			if _, err := a.initialPayloads(0); err != nil {
				t.Fatal(err)
			}
			a.handleControl(packets[tc.refusal], 200)
			a.handleControl(packets[tc.request], 300)
			if body, _ := a.prepareRequestRetry(499); body != nil {
				t.Fatal("soft refusal caused retry before native interval")
			}
			body, commit := a.prepareRequestRetry(500)
			if commit == nil || !reflect.DeepEqual(body, packets[tc.target]) {
				t.Fatalf("eligible retry differs: %x, want %x", body, packets[tc.target])
			}
			commit()
			if duplicate, _ := a.prepareRequestRetry(500); duplicate != nil {
				t.Fatal("same pump time repeated request")
			}
			generated[tc.target] = causalConnectionResponse{plaintext: body, localFrame: tc.local, localRequest: packets[tc.local]}
		})
	}
	return generated
}

func TestInitialChannelModuleTransitionDoesNotAckOrRedeliver(t *testing.T) {
	// Earlier local request504 and remote request507 own these generations and
	// sequences. The incoming body is retail510, not an expected output.
	a := &peerConnectionAttempt{
		connection:       peerprofile.ConnectionAttempt{Generation: 0x88, InitialSequence: 0x71b8},
		requestPublished: true,
	}
	remote := worldwire.ConnectRequest{Generation: 0x94, InitialSequence: 0x2356c}
	a.handleControl(worldwire.MarshalPeerControlPacket(remote), 0)
	body, err := hex.DecodeString("0ada05b8ffa80195470008000000880000009400")
	if err != nil {
		t.Fatal(err)
	}
	before := *a
	if err := a.receiveInitialChannel(body[:len(body)-1], 100); err == nil || !reflect.DeepEqual(*a, before) {
		t.Fatal("truncated carrier changed connection state")
	}
	// Native fourth-module status 2 skips the following opaque module data.
	// Change only that declared field; this is a behavior case, not retail parity.
	body[19] |= 0x10
	body = append(body, 0xff, 0x81)
	if err := a.receiveInitialChannel(body, 100); err != nil {
		t.Fatal(err)
	}
	if !a.accepted() || !a.establishmentReceived || !a.establishmentPending {
		t.Fatal("crossed-open establishment was not delivered")
	}
	generated, err := a.flushEstablishment(134)
	if err != nil {
		t.Fatal(err)
	}
	packet, err := worldwire.ParseChannelPacket(generated)
	if err != nil {
		t.Fatal(err)
	}
	if packet.Header.Ack.SequenceLow != uint8(remote.InitialSequence&127) || len(packet.Streams[0]) != 1 {
		t.Fatalf("mismatched-module carrier was acknowledged or establishment missing: %+v", packet)
	}
	if err := a.receiveInitialChannel(body, 150); err != nil {
		t.Fatal(err)
	}
	if a.establishmentPending {
		t.Fatal("retry redelivered first reliable message")
	}
	generated, err = a.flushEstablishment(184)
	if err != nil {
		t.Fatal(err)
	}
	packet, err = worldwire.ParseChannelPacket(generated)
	if err != nil || packet.Header.Sequenced || packet.Header.Ack.SequenceLow != uint8(remote.InitialSequence&127) {
		t.Fatalf("retry acknowledged carrier or queued establishment again: %+v (%v)", packet, err)
	}
}
