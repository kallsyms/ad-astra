package bap

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"testing"
	"time"
)

// The terminal C15 retains every native byte except the zeroed outer token.
// Only C0e's opaque20-byte body is sanitized, as stated by the source receipt.
func clearedAuxiliaryDepartureRequest(t *testing.T, s *Session, frame int) SelectedAccountRequest {
	t.Helper()
	data, err := os.ReadFile("testdata/departed-auxiliary-cleared-terminal.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Source  string `json:"source_sha256"`
		Records []struct {
			Frame    int
			Kind     SelectedAccountKind
			Header   uint32 `json:"unknown_header"`
			Envelope string `json:"envelope_hex"`
			SHA      string `json:"envelope_sha256"`
		}
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.Source != "38157dcd7eeb50c6383a0f3a742f7db4b88c004cf7c1f17651b44524cfff8232" || len(fixture.Records) != 2 {
		t.Fatal("terminal cleanup provenance changed")
	}
	for _, record := range fixture.Records {
		if record.Frame != frame {
			continue
		}
		raw, err := hex.DecodeString(record.Envelope)
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != record.SHA {
			t.Fatal("native terminal envelope changed", err)
		}
		request, err := ParseSelectedAccountRequest(raw)
		if err != nil || request.Kind != record.Kind || request.UnknownHeader != 1 || record.Header != 1 {
			t.Fatal("native terminal envelope metadata changed", err)
		}
		request.ServiceToken = s.serviceToken
		return request
	}
	t.Fatal("missing terminal frame", frame)
	return SelectedAccountRequest{}
}

func clearedDepartureOuterRequest(t *testing.T, s *Session, request SelectedAccountRequest) (int, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	s.conn = &storyPartialWriteConn{}
	s.cryptoReady, s.crypto = true, newSessionCryptoFromPlaintext(sessionPlaintext())
	done := make(chan error, 1)
	go func() { done <- s.handleSelectedAccount(ctx, Plaintext{Payload: request.Marshal()}) }()
	messages := 0
	for {
		select {
		case batch := <-s.outbound:
			messages += len(batch.messages)
			if err := finishStoryBatch(s, batch); err != nil {
				t.Fatal(err)
			}
		case err := <-done:
			return messages, err
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
	}
}

func TestDepartedAuxiliaryFullyClearedNativeEnvelopeIsSilent(t *testing.T) {
	activity, main, primary, old := ordinaryDepartureTrial(t)
	originalCore, generation := old.selectedCore, old.resourceJoinGeneration
	marker := StorySensorKey{0xfeedabcd, 4, 1}
	markerState := ObjectInitialState{Enabled: true, Generation: 9}
	originalCore.MissionAuthority[marker] = markerState
	originalCore.Allocated[entityMaskBytes-1] = 0xa0
	allocated := originalCore.Allocated
	authorityCount := len(originalCore.MissionAuthority)
	if _, err := clearedDepartureOuterRequest(t, old, clearedAuxiliaryDepartureRequest(t, old, 9392)); err != nil {
		t.Fatal(err)
	}
	receipt := old.selectedDeparture
	if receipt == nil || receipt.owner != main || receipt.core != originalCore || receipt.generation != generation || old.selectedCore != nil || old.resourceJoin != nil {
		t.Fatal("actual outer leave did not commit the exact departure receipt")
	}
	before := activity.game.Snapshot()
	primaryCore := primary.selectedCore
	tail := clearedAuxiliaryDepartureRequest(t, old, 9404)
	for range 2 {
		if count, err := clearedDepartureOuterRequest(t, old, tail); err != nil || count != 0 {
			t.Fatal("fully cleared terminal tail was rejected or published output", count, err)
		}
	}
	if old.selectedDeparture != receipt || old.selectedCore != nil || old.resourceJoin != nil || old.activity != nil || old.restorationSocket != 0 || old.closed.Load() || old.resourceJoinGeneration != generation || primary.selectedCore != primaryCore ||
		len(originalCore.MissionAuthority) != authorityCount || !reflect.DeepEqual(originalCore.MissionAuthority[marker], markerState) || originalCore.Allocated != allocated || !reflect.DeepEqual(activity.game.Snapshot(), before) || len(primary.outbound) != 0 {
		t.Fatal("terminal no-op changed authority, another stream or earned state")
	}
	fresh := admitFreshPreloadServiceNamed(t, main, "cleared-tail-fresh-world")
	runCheckpointExpiryRequest(t, fresh, ordinaryPreloadCapturedRequest(t, fresh, 13066))
	freshCore, lease := fresh.selectedCore, main.activityServiceLeases[fresh.id]
	before = activity.game.Snapshot()
	if count, err := clearedDepartureOuterRequest(t, old, tail); err != nil || count != 0 {
		t.Fatal("duplicate tail disturbed fresh admission", count, err)
	}
	if fresh.selectedCore != freshCore {
		t.Fatal("old terminal tail replaced the fresh admission core")
	}
	if main.activityServiceLeases[fresh.id] != lease {
		t.Fatal("old terminal tail changed the fresh service lease")
	}
	if queued := len(fresh.outbound); queued != 0 {
		t.Fatalf("fresh admission has %d queued batches after old terminal tail", queued)
	}
	if !reflect.DeepEqual(activity.game.Snapshot(), before) {
		t.Fatal("mission state changed after old terminal tail on replaced admission")
	}
}

func TestDepartedAuxiliaryClearedEnvelopeRejectsForeignScope(t *testing.T) {
	for _, change := range []string{"wrong-token", "missing-receipt", "nil-owner", "foreign-owner", "closed-owner", "closed-transport", "unleased", "join-still-present", "source-generation", "main-generation", "selection", "replacement-core", "wrong-role"} {
		t.Run(change, func(t *testing.T) {
			activity, main, _, old := ordinaryDepartureTrial(t)
			join := old.resourceJoin
			if _, err := clearedDepartureOuterRequest(t, old, clearedAuxiliaryDepartureRequest(t, old, 9392)); err != nil {
				t.Fatal(err)
			}
			request := clearedAuxiliaryDepartureRequest(t, old, 9404)
			switch change {
			case "wrong-token":
				request.ServiceToken[0] ^= 1
			case "missing-receipt":
				old.selectedDeparture = nil
			case "nil-owner":
				old.selectedDeparture.owner = nil
			case "foreign-owner":
				old.selectedDeparture.owner = &Session{id: "foreign-owner"}
			case "closed-owner":
				main.closed.Store(true)
			case "closed-transport":
				old.closed.Store(true)
			case "unleased":
				old.resourceServiceOwned = false
			case "join-still-present":
				old.resourceJoin = join
			case "source-generation":
				old.resourceJoinGeneration++
			case "main-generation":
				main.resourceActivity.Generation++
			case "selection":
				main.resourceActivity.Selection = towerActivity
			case "replacement-core":
				old.selectedCore = &selectedAccountCore{}
			case "wrong-role":
				old.selectedDeparture.core.Role = SelectedAccountPrimaryStream
			}
			before, core := activity.game.Snapshot(), old.selectedCore
			if count, err := clearedDepartureOuterRequest(t, old, request); err == nil || count != 0 {
				t.Fatal("foreign terminal context was consumed or published", count, err)
			}
			if old.selectedCore != core || !reflect.DeepEqual(activity.game.Snapshot(), before) {
				t.Fatal("rejected context changed authority/game state")
			}
		})
	}
}

func TestDepartedAuxiliaryClearedEnvelopeRejectsLiveAuthority(t *testing.T) {
	for _, change := range []string{"current-live", "requested-live", "current-hash", "requested-hash", "current-index", "requested-ordinal", "current-kind", "requested-mode", "current-extra", "current-peer", "requested-peer-owner", "requested-peer-record", "requested-peer-role", "requested-peer-flags", "missing-current", "missing-requested", "missing-state", "missing-flags", "flags", "state", "other-flags", "identity-binding", "identity-array", "reset", "transition", "truncated"} {
		t.Run(change, func(t *testing.T) {
			activity, _, _, old := ordinaryDepartureTrial(t)
			if _, err := clearedDepartureOuterRequest(t, old, clearedAuxiliaryDepartureRequest(t, old, 9392)); err != nil {
				t.Fatal(err)
			}
			request := clearedAuxiliaryDepartureRequest(t, old, 9404)
			d, ok := decodeWorldAuthority(request.Body)
			if !ok || d.Current == nil || d.Requested == nil || d.Requested.Peer == nil {
				t.Fatal("native terminal shape changed")
			}
			switch change {
			case "current-live":
				d.Current.Ordinal, d.Current.Index = 64, 64
			case "requested-live":
				d.Requested.Ordinal, d.Requested.Index = 64, 64
			case "current-hash":
				d.Current.Hash++
			case "requested-hash":
				d.Requested.Hash++
			case "current-index":
				d.Current.Index = 0
			case "requested-ordinal":
				d.Requested.Ordinal = 0
			case "current-kind":
				d.Current.Kind = 1
			case "requested-mode":
				d.Requested.Mode = 1
			case "current-extra":
				d.Current.Extra = resourcePointer(byte(0))
			case "current-peer":
				d.Current.Peer = &worldPeer{Owner: 1}
			case "requested-peer-owner":
				d.Requested.Peer.Owner = 1
			case "requested-peer-record":
				d.Requested.Peer.Record = []byte{1}
			case "requested-peer-role":
				d.Requested.Peer.Role = 1
			case "requested-peer-flags":
				d.Requested.Peer.Flags = 1
			case "missing-current":
				d.Current = nil
			case "missing-requested":
				d.Requested = nil
			case "missing-state":
				d.State = nil
			case "missing-flags":
				d.Flags = nil
			case "flags":
				d.Flags = resourcePointer(byte(1))
			case "state":
				d.State = resourcePointer(int8(1))
			case "other-flags":
				d.OtherFlags = resourcePointer(byte(0))
			case "identity-binding":
				d.Identity[3] = 1
			case "identity-array":
				d.IdentityArrays[8] = make([]byte, 8)
			case "reset":
				d.ResetState = make([]byte, 6)
			case "transition":
				d.SliceTransitionState = make([]byte, 11)
			}
			var writer SchemaBitWriter
			writer.WriteBit(true)
			writeWorldDelta(&writer, d)
			request.Body = writer.Bytes()
			if change == "truncated" {
				request.Body = request.Body[:len(request.Body)-1]
			}
			before := activity.game.Snapshot()
			if count, err := clearedDepartureOuterRequest(t, old, request); err == nil || count != 0 {
				t.Fatal("nonterminal authority acquired post-departure no-op", count, err)
			}
			if old.selectedCore != nil || old.resourceJoin != nil || !reflect.DeepEqual(activity.game.Snapshot(), before) {
				t.Fatal("rejected terminal authority revived admission/game state")
			}
		})
	}
}
