package bap

import (
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"

	"github.com/kallsyms/ad-astra/internal/bitstream"
)

func capturedServiceSelectForTest(t *testing.T, variant byte, ordinal int8) []byte {
	t.Helper()
	raw, err := os.ReadFile("testdata/service_select_host_prefix.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Prefix string `json:"host_prefix_hex"`
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	prefix, err := hex.DecodeString(fixture.Prefix)
	if err != nil {
		t.Fatal(err)
	}
	// Independently recovered checkpoint field, not a call to the production codec.
	bitstream.WriteUintAt(prefix, 57, 8, uint64(uint8(ordinal)^0x80))
	body := make([]byte, 0x100f)
	body[0] = variant
	offset := 1
	if variant == 1 {
		offset = 0x203
	}
	binary.BigEndian.PutUint16(body[offset+0x202:], uint16(len(prefix)))
	copy(body[offset+0x204:], prefix)
	return body
}

func TestServiceSelectDecodesDirectorIntent(t *testing.T) {
	t.Parallel()
	for _, variant := range []byte{1, 3} {
		for _, ordinal := range []int8{-1, 0, 5} {
			body := capturedServiceSelectForTest(t, variant, ordinal)
			request, err := ParseServiceSelectRequest(body)
			if err != nil {
				t.Fatal(err)
			}
			d := request.HostRequest.Descriptor
			if d.ResolvedIndex != 15 || d.CheckpointOrdinal != ordinal || d.IdentifierHash != EmptyDefinitionHash || d.Identifier != [40]byte{} {
				t.Fatalf("lost captured Director identity: %+v", d)
			}
		}
	}
	for _, mutate := range []func([]byte) []byte{
		func(b []byte) []byte { return b[:len(b)-1] },
		func(b []byte) []byte { b[0] = 2; return b },
		func(b []byte) []byte { binary.BigEndian.PutUint16(b[1:], 513); return b },
		func(b []byte) []byte { binary.BigEndian.PutUint16(b[0x203:], 0xc01); return b },
		func(b []byte) []byte { binary.BigEndian.PutUint16(b[0x203:], 52); return b },
	} {
		if _, err := ParseServiceSelectRequest(mutate(capturedServiceSelectForTest(t, 3, -1))); err == nil {
			t.Fatal("accepted invalid request extent")
		}
	}
}

func TestServiceLeaseRetainsOnlyPrimaryLaunchIntent(t *testing.T) {
	t.Parallel()
	main := newPeerPublicationSession(t, NewRegistry(), nil, "director-intent")
	_, _ = main.resourceActivity.selectActivity(crotasEndActivity)
	open := func(id string) *Session {
		s := &Session{id: id, role: "activity", server: main.server, authenticatedAccountID: main.authenticatedAccountID}
		main.server.Registry.register(s)
		return s
	}
	request := func(ordinal int8) *ServiceSelectRequest {
		r, err := ParseServiceSelectRequest(capturedServiceSelectForTest(t, 3, ordinal))
		if err != nil {
			t.Fatal(err)
		}
		return &r
	}
	primary := open("primary-intent")
	resume := request(5)
	if err := primary.issueActivityServiceLease(resume); err != nil {
		t.Fatal(err)
	}
	token := primary.currentServiceToken()
	if err := primary.issueActivityServiceLease(resume); err != nil || primary.currentServiceToken() != token {
		t.Fatal("retry changed admission", err)
	}
	if err := primary.issueActivityServiceLease(request(-1)); err == nil {
		t.Fatal("retry silently replaced Resume with Restart")
	}
	if err := open("aux-intent").issueActivityServiceLease(request(-1)); err != nil {
		t.Fatal(err)
	}
	if got := main.resourceActivity.RequestedActivity; got == nil || got.CheckpointOrdinal != 5 {
		t.Fatal("auxiliary overwrote primary intent", got)
	}
	_, _ = main.resourceActivity.selectActivity(towerActivity)
	if main.resourceActivity.RequestedActivity != nil {
		t.Fatal("selection retained obsolete checkpoint")
	}
	_, _ = main.resourceActivity.selectActivity(crotasEndActivity)
	if err := open("restart-intent").issueActivityServiceLease(request(-1)); err != nil {
		t.Fatal(err)
	}
	if main.resourceActivity.RequestedActivity.CheckpointOrdinal != -1 {
		t.Fatal("fresh choice lost to prior Resume")
	}
	for _, invalid := range []*ServiceSelectRequest{request(-2), request(-1)} {
		if invalid.HostRequest.Descriptor.CheckpointOrdinal == -1 {
			invalid.HostRequest.Descriptor.ResolvedIndex++
		}
		if err := open("invalid-intent").issueActivityServiceLease(invalid); err == nil {
			t.Fatal("invalid launch accepted")
		}
	}
	if main.resourceActivity.RequestedActivity.CheckpointOrdinal != -1 {
		t.Fatal("invalid launch changed admission")
	}
}

func TestServiceSelectHardwareCheckpoint(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile("testdata/service_select_host_prefix.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Resume struct {
			Prefix  string `json:"host_prefix_hex"`
			Index   int16  `json:"requested_activity_index"`
			Ordinal int8   `json:"checkpoint_ordinal"`
		} `json:"hardware_resume"`
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	prefix, err := hex.DecodeString(fixture.Resume.Prefix)
	if err != nil {
		t.Fatal(err)
	}
	body := capturedServiceSelectForTest(t, 3, -1)
	copy(body[0x205:], prefix)
	request, err := ParseServiceSelectRequest(body)
	if err != nil {
		t.Fatal(err)
	}
	if d := request.HostRequest.Descriptor; d.ResolvedIndex != fixture.Resume.Index || d.CheckpointOrdinal != fixture.Resume.Ordinal {
		t.Fatalf("lost physical PS3 checkpoint: %+v", d)
	}
}
