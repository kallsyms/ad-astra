package bap

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/wire"
)

func TestStrikeCapturedStartup(t *testing.T) {
	for name := range selectedAccountFixtureDefs {
		if !strings.HasPrefix(name, "strike-") {
			continue
		}
		f, ok, err := LoadSelectedAccountBurstFixture(name)
		if err != nil || !ok {
			t.Errorf("%s: %v %v", name, ok, err)
			continue
		}
		req, err := ParseSelectedAccountRequest(f.CapturedRequestPayload)
		if err != nil {
			t.Fatal(err)
		}
		t.Log(name, len(f.Responses), req.Kind, len(req.Body))
		if name == "strike-sense-start" && (len(f.Responses) != 1 || f.Responses[0].RowKind != SASensorAuthUpdate || len(f.Responses[0].Body) != 101) {
			t.Error("lost delayed primary sensor activation at frame1963")
		}
		if name == "strike-player-ready" && len(f.Responses) != 3 {
			t.Error("lost post-insertion sensor responses")
		}
		if name == "strike-admission-peer" {
			d, ok := decodeWorldAuthority(req.Marshal()[21:])
			t.Logf("authority: %+v %v requested %+v", d, ok, d.Requested)
			if !strikeAdmissionPeer(req) {
				t.Error("captured peer not recognized")
			}
		}
	}
	f, ok, err := LoadDirectorActivityStatusFixture("strike-director")
	if err != nil || !ok {
		t.Fatalf("director: %v %v", ok, err)
	}
	if len(f.Payload) == 0 {
		t.Fatal("empty director")
	}
}

func TestStrikeDirectorConfigurationAndCancellation(t *testing.T) {
	r := NewRegistry()
	s := &Session{id: "strike", role: "main", authenticatedAccountID: "a", server: &Server{Registry: r}, outbound: make(chan outboundBatch, 1)}
	r.register(s)
	selectActivity := func(raw []byte) []byte {
		t.Helper()
		e := wire.NewEncoder()
		e.Varint(1, 2)
		e.Varint(2, 4)
		e.Varint(3, 123)
		e.Bytes(11, raw)
		if err := s.handleDirector(context.Background(), Plaintext{Context: 42, Payload: e.BytesValue()}); err != nil {
			t.Fatal(err)
		}
		return (<-s.outbound).messages[0].payload
	}
	got := selectActivity(devilsLairSelection)
	f, _, err := LoadDirectorActivityStatusFixture("strike-director")
	if err != nil {
		t.Fatal(err)
	}
	want, ok := RewriteDirectorActivityStatusToken(f.Payload, []byte{123})
	if !ok || !bytes.Equal(got, want) || !s.strikeActive() {
		t.Fatal("strike did not receive its native configuration")
	}
	// The native timeout is nested field4.field1.field3, in seconds.
	fieldBytes := func(raw []byte, number int) []byte {
		t.Helper()
		fs, err := wire.Parse(raw)
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range fs {
			if f.Number == number && f.Type == wire.TypeBytes {
				return f.Bytes
			}
		}
		t.Fatalf("missing field %d", number)
		return nil
	}
	fs, err := wire.Parse(fieldBytes(fieldBytes(got[2:], 4), 1))
	if err != nil {
		t.Fatal(err)
	}
	seconds := uint64(0)
	for _, f := range fs {
		if f.Number == 3 {
			seconds = f.Value
		}
	}
	if seconds != uint64(strikeMatchmakingWait.Seconds()) {
		t.Fatalf("timeout %d", seconds)
	}
	selectActivity(towerDirectorSelectionRaw)
	if s.strikeActive() || len(r.matchmaker.groups) != 0 {
		t.Fatal("cancel left strike state")
	}
	other := wire.NewEncoder()
	other.Varint(1, uint64(devilsLairHash+1))
	other.Varint(2, 4110605575)
	e := wire.NewEncoder()
	e.Varint(2, 4)
	e.Varint(3, 124)
	e.Bytes(11, other.BytesValue())
	if err := s.handleDirector(context.Background(), Plaintext{Context: 43, Payload: e.BytesValue()}); err == nil {
		t.Fatal("unsupported strike silently used another world profile")
	}
	if len(s.outbound) != 0 || len(r.matchmaker.groups) != 0 {
		t.Fatal("unsupported strike queued a launch")
	}
}

func TestStrikePeerConfirmationAndCombinedAcknowledgement(t *testing.T) {
	s := &Session{activity: &activityInstance{kind: "devils-lair"}, restorationSocket: 1}
	for _, name := range []string{"strike-admission-peer", "strike-peer-confirm"} {
		f := loadSelectedAccountBurstFixtureForTest(t, name)
		req, err := ParseSelectedAccountRequest(f.CapturedRequestPayload)
		if err != nil {
			t.Fatal(err)
		}
		if got := s.strikePhase(req, ""); got != name {
			t.Fatalf("%s classified as %q", name, got)
		}
		if len(f.Responses) != 3 {
			t.Fatalf("%s lost membership/account/world wave", name)
		}
	}
	f := loadSelectedAccountBurstFixtureForTest(t, "strike-member-9")
	for _, revision := range []byte{9, 10} {
		raw := append([]byte(nil), f.CapturedRequestPayload...)
		raw[24] = revision
		req, err := ParseSelectedAccountRequest(raw)
		if err != nil {
			t.Fatal(err)
		}
		if got := s.strikePhase(req, ""); got != "restoration-member-9" {
			t.Fatalf("revision %d: %s", revision, got)
		}
	}
}
