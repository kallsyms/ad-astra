package bap

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"reflect"
	"testing"
	"time"
)

func capturedPublicDepartureRequest(t *testing.T, session *Session, frame int) SelectedAccountRequest {
	t.Helper()
	data, err := os.ReadFile("testdata/departed-public-terminal-control.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		SourceSHA string `json:"source_sha256"`
		Records   []struct {
			Frame int
			Kind  SelectedAccountKind `json:"source_kind"`
			Body  string              `json:"inner_hex"`
			Hash  string              `json:"inner_sha256"`
		}
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.SourceSHA != "d208ecfb02597b9c4ba1a7267bf55737ebc06507e2fc0c78d870e92a86eea281" {
		t.Fatal("original public departure provenance changed")
	}
	for _, record := range fixture.Records {
		if record.Frame != frame {
			continue
		}
		body, err := hex.DecodeString(record.Body)
		if err != nil {
			t.Fatal(err)
		}
		digest := sha256.Sum256(body)
		if hex.EncodeToString(digest[:]) != record.Hash {
			t.Fatal("original public departure body changed")
		}
		return NewSelectedAccountRequest(session.serviceToken, record.Kind, body, 0)
	}
	t.Fatal("missing captured public departure frame", frame)
	return SelectedAccountRequest{}
}

// Use the outer selected-account dispatcher, including the departed-tail hook.
// The existing prelude admits the ordinary public role through its real lease.
func runPublicDepartureOuterRequest(t *testing.T, session *Session, request SelectedAccountRequest) {
	t.Helper()
	wait, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	session.conn = &storyPartialWriteConn{}
	session.cryptoReady, session.crypto = true, newSessionCryptoFromPlaintext(sessionPlaintext())
	done := make(chan error, 1)
	go func() { done <- session.handleSelectedAccount(session.lifetime, Plaintext{Payload: request.Marshal()}) }()
	for {
		select {
		case batch := <-session.outbound:
			if err := finishStoryBatch(session, batch); err != nil {
				t.Fatal(err)
			}
		case err := <-done:
			if err != nil {
				t.Fatal(err)
			}
			return
		case <-wait.Done():
			t.Fatal(wait.Err())
		}
	}
}

func TestDepartedPublicTerminalWithdrawalCompletesCapturedTail(t *testing.T) {
	activity, main, primary, old := ordinaryDepartureTrial(t)
	leave := capturedPublicDepartureRequest(t, old, 9996)
	tail := capturedPublicDepartureRequest(t, old, 9997)
	if !terminalDepartedWorldWithdrawal(tail.Body) {
		t.Fatal("captured empty withdrawal did not decode as terminal")
	}
	runPublicDepartureOuterRequest(t, old, leave)
	if old.selectedCore != nil || old.resourceJoin != nil || old.selectedDeparture == nil || old.selectedDeparture.owner != main {
		t.Fatal("successful outer C0e did not retain its completed departure receipt")
	}
	before := activity.game.Snapshot()
	primaryCore := primary.selectedCore
	for range 2 {
		runPublicDepartureOuterRequest(t, old, tail)
	}
	if old.selectedCore != nil || old.resourceJoin != nil || old.activity != nil || old.restorationSocket != 0 ||
		old.closed.Load() || primary.selectedCore != primaryCore || !reflect.DeepEqual(activity.game.Snapshot(), before) {
		t.Fatal("terminal tail revived authority, changed earned state or retired another stream")
	}
	// A late duplicate from the old transport cannot affect a fresh role/lease.
	fresh := admitFreshPreloadServiceNamed(t, main, "tail-fresh-world")
	runCheckpointExpiryRequest(t, fresh, ordinaryPreloadCapturedRequest(t, fresh, 13066))
	lease := main.activityServiceLeases[fresh.id]
	core := fresh.selectedCore
	before = activity.game.Snapshot()
	runPublicDepartureOuterRequest(t, old, tail)
	if fresh.selectedCore != core || main.activityServiceLeases[fresh.id] != lease || !reflect.DeepEqual(activity.game.Snapshot(), before) {
		t.Fatal("old terminal tail affected fresh admission")
	}
}

func TestDepartedPublicTerminalWithdrawalRejectsOtherContexts(t *testing.T) {
	for _, trial := range []struct {
		name   string
		change func(*Session, *SelectedAccountRequest)
	}{
		{"wrong_token", func(_ *Session, req *SelectedAccountRequest) { req.ServiceToken[0] ^= 1 }},
		{"malformed", func(_ *Session, req *SelectedAccountRequest) { req.Body = req.Body[:1] }},
		{"captured_nonterminal_requested", func(s *Session, req *SelectedAccountRequest) { *req = capturedPublicDepartureRequest(t, s, 8825) }},
		{"closed_transport", func(s *Session, _ *SelectedAccountRequest) { s.closed.Store(true) }},
		{"closed_owner", func(s *Session, _ *SelectedAccountRequest) { s.selectedDeparture.owner.closed.Store(true) }},
		{"missing_successful_receipt", func(s *Session, _ *SelectedAccountRequest) { s.selectedDeparture.owner = nil }},
		{"unleased_transport", func(s *Session, _ *SelectedAccountRequest) { s.resourceServiceOwned = false }},
		{"replacement_generation", func(s *Session, _ *SelectedAccountRequest) { s.resourceJoinGeneration++ }},
		{"replacement_core", func(s *Session, _ *SelectedAccountRequest) { s.selectedCore = &selectedAccountCore{} }},
		{"primary_departure", func(s *Session, _ *SelectedAccountRequest) {
			s.selectedDeparture.core.Role = SelectedAccountPrimaryStream
		}},
		{"retired_selection", func(s *Session, _ *SelectedAccountRequest) {
			if _, err := s.selectedDeparture.owner.resourceActivity.selectActivity(towerActivity); err != nil {
				t.Fatal(err)
			}
		}},
	} {
		t.Run(trial.name, func(t *testing.T) {
			activity, _, _, old := ordinaryDepartureTrial(t)
			runPublicDepartureOuterRequest(t, old, capturedPublicDepartureRequest(t, old, 9996))
			request := capturedPublicDepartureRequest(t, old, 9997)
			trial.change(old, &request)
			before := activity.game.Snapshot()
			core := old.selectedCore
			if err := old.handleSelectedAccount(t.Context(), Plaintext{Payload: request.Marshal()}); err == nil {
				t.Fatal("foreign, replaced or nonterminal tail acquired applicability")
			}
			if old.selectedCore != core || !reflect.DeepEqual(activity.game.Snapshot(), before) {
				t.Fatal("rejected tail changed authority or earned state")
			}
		})
	}
}

func TestDepartedPublicTerminalWithdrawalRejectsAuthorityChanges(t *testing.T) {
	for _, trial := range []struct {
		name   string
		change func(*worldAuthority)
	}{
		{"current_scene", func(d *worldAuthority) {
			d.Current = &worldReference{bubbleReference: bubbleReference{Ordinal: 8, Index: 8, Hash: EmptyDefinitionHash, Kind: 1}}
		}},
		{"identity_binding", func(d *worldAuthority) { d.Identity[3] = 1 }},
		{"peer_owner", func(d *worldAuthority) { d.Requested.Peer.Owner = 1 }},
		{"peer_record", func(d *worldAuthority) { d.Requested.Peer.Record = []byte{1} }},
		{"nonterminal_state", func(d *worldAuthority) { d.State = resourcePointer(int8(3)) }},
		{"sideband_flags", func(d *worldAuthority) { d.Flags = resourcePointer(byte(0)) }},
		{"world_reset", func(d *worldAuthority) { d.ResetState = make([]byte, 6) }},
		{"slice_transition", func(d *worldAuthority) { d.SliceTransitionState = make([]byte, 11) }},
	} {
		t.Run(trial.name, func(t *testing.T) {
			activity, _, _, old := ordinaryDepartureTrial(t)
			runPublicDepartureOuterRequest(t, old, capturedPublicDepartureRequest(t, old, 9996))
			request := capturedPublicDepartureRequest(t, old, 9997)
			authority, valid := decodeWorldAuthority(request.Body)
			if !valid || authority.Requested.Peer == nil {
				t.Fatal("captured terminal descriptor changed")
			}
			trial.change(&authority)
			var writer SchemaBitWriter
			writer.WriteBit(true)
			writeWorldDelta(&writer, authority)
			request.Body = writer.Bytes()
			before := activity.game.Snapshot()
			if err := old.handleSelectedAccount(t.Context(), Plaintext{Payload: request.Marshal()}); err == nil {
				t.Fatal("post-departure feedback attempted a new authority operation")
			}
			if old.selectedCore != nil || old.resourceJoin != nil || !reflect.DeepEqual(activity.game.Snapshot(), before) {
				t.Fatal("rejected authority operation revived the retired admission")
			}
		})
	}
}
