package bap

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

func capturedFireteamIdleDeparture(t *testing.T) [4]SelectedAccountRequest {
	t.Helper()
	data, err := os.ReadFile("testdata/fireteam-idle-departure-tail.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		SourceSHA256 string `json:"source_private_slice_sha256"`
		Records      []struct {
			Frame  int
			Kind   SelectedAccountKind `json:"selected_account_kind"`
			Body   string              `json:"inner_hex"`
			SHA256 string              `json:"inner_sha256"`
			Bytes  int                 `json:"inner_bytes"`
		}
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.SourceSHA256 != "67f3f0ff16c3d53ba6f1d5c9ecb08bd600fbcd23c23490b0ab9ce2617240a5ed" || len(fixture.Records) != 4 {
		t.Fatal("native idle departure provenance changed")
	}
	wantFrames := [4]int{6245, 6253, 6265, 6266}
	wantKinds := [4]SelectedAccountKind{SAPeerLeaveRequest, selectedAccountEntityAbdication, SAPeerLeaveRequest, SAClientAuthoritativeDataUpdate}
	var requests [4]SelectedAccountRequest
	for index, record := range fixture.Records {
		body, err := hex.DecodeString(record.Body)
		if err != nil {
			t.Fatal(err)
		}
		hash := sha256.Sum256(body)
		if record.Frame != wantFrames[index] || record.Kind != wantKinds[index] || len(body) != record.Bytes || hex.EncodeToString(hash[:]) != record.SHA256 {
			t.Fatal("native idle cleanup body/order changed", record.Frame)
		}
		requests[index] = NewSelectedAccountRequest([8]byte{}, record.Kind, body, 0)
	}
	mask, err := parseEntityAuthorityMask(requests[1].Body, false)
	if err != nil || mask.SourceMapSlot != 8 || mask.Entities != ([entityMaskBytes]byte{}) {
		t.Fatal("native auxiliary tail is not the empty source8 abdication", err)
	}
	return requests
}

func fireteamIdleDepartureContext(t *testing.T) (*activityInstance, *Session, *Session, [4]SelectedAccountRequest) {
	t.Helper()
	follower, _, auxiliary, _, _, _, _ := missionDeferredReleaseTrial(t)
	activity := follower.missionInstance()
	primary := activity.sockets[0]
	// Ordinary validated C15 establishes the auxiliary's owned source map;
	// retirement must capture it before resetting the stream's wire state.
	current := &worldReference{bubbleReference: bubbleReference{Index: 64, Ordinal: 64, Hash: EmptyDefinitionHash}}
	runDepartureAccountRequest(t, auxiliary, postResetPreloadRequest(auxiliary, worldAuthority{WorldPresent: true, Current: current}))
	auxiliary.mu.Lock()
	owned := auxiliary.towerBubble.current != nil && auxiliary.towerBubble.current.Index == 64
	auxiliary.mu.Unlock()
	if !owned {
		t.Fatal("real auxiliary authority report did not establish the source map")
	}
	requests := capturedFireteamIdleDeparture(t)
	for index := range requests {
		if index < 2 {
			requests[index].ServiceToken = auxiliary.currentServiceToken()
		} else {
			requests[index].ServiceToken = primary.currentServiceToken()
		}
	}
	return activity, primary, auxiliary, requests
}

func TestDepartedFireteamConsumesNativeIdleCleanupWithoutAuthority(t *testing.T) {
	activity, primary, auxiliary, requests := fireteamIdleDepartureContext(t)
	runDepartureAccountRequest(t, auxiliary, requests[0])
	before := activity.game.Snapshot()
	auxiliary.mu.Lock()
	wire := auxiliary.towerBubble
	receipt := auxiliary.selectedDeparture
	allocated := receipt.core.Allocated
	auxiliary.mu.Unlock()
	if receipt.sourceMapSlot == nil || *receipt.sourceMapSlot != 8 {
		t.Fatal("completed leave lost its exact old source namespace")
	}
	for range 2 {
		runDepartureAccountRequest(t, auxiliary, requests[1])
	}
	auxiliary.mu.Lock()
	inert := auxiliary.selectedCore == nil && auxiliary.resourceJoin == nil && !auxiliary.closed.Load() &&
		reflect.DeepEqual(auxiliary.towerBubble, wire) && receipt.core.Allocated == allocated
	auxiliary.mu.Unlock()
	if !inert || !reflect.DeepEqual(activity.game.Snapshot(), before) {
		t.Fatal("empty postleave abdication revived authority or advanced gameplay")
	}
	runDepartureAccountRequest(t, primary, requests[2])
	before = activity.game.Snapshot()
	for range 2 {
		runDepartureAccountRequest(t, primary, requests[3])
	}
	primary.mu.Lock()
	inert = primary.selectedCore == nil && primary.resourceJoin == nil && !primary.closed.Load()
	primary.mu.Unlock()
	if !inert || !reflect.DeepEqual(activity.game.Snapshot(), before) {
		t.Fatal("normalized primary withdrawal revived admission or advanced gameplay")
	}
}

func TestDepartedFireteamAbdicationRejectsUnownedOrLiveInput(t *testing.T) {
	for _, name := range []string{"wrong-source", "nonempty-mask", "truncated", "foreign-token", "new-generation", "replacement-core", "primary-role", "no-successful-leave"} {
		t.Run(name, func(t *testing.T) {
			activity, _, auxiliary, requests := fireteamIdleDepartureContext(t)
			if name == "no-successful-leave" {
				auxiliary.retireSelectedAccountCore()
			} else {
				runDepartureAccountRequest(t, auxiliary, requests[0])
			}
			request := requests[1]
			switch name {
			case "wrong-source":
				request.Body[0]++
			case "nonempty-mask":
				request.Body[1] = 0x80
			case "truncated":
				request.Body = request.Body[:len(request.Body)-1]
			case "foreign-token":
				request.ServiceToken[0] ^= 1
			case "new-generation":
				auxiliary.resourceJoinGeneration++
			case "replacement-core":
				auxiliary.mu.Lock()
				auxiliary.selectedCore = &selectedAccountCore{}
				auxiliary.mu.Unlock()
			case "primary-role":
				auxiliary.selectedDeparture.core.Role = SelectedAccountPrimaryStream
			}
			before := activity.game.Snapshot()
			if err := auxiliary.handleSelectedAccount(t.Context(), Plaintext{Payload: request.Marshal()}); err == nil {
				t.Fatal("nonterminal or foreign abdication acquired retired applicability")
			}
			if !reflect.DeepEqual(activity.game.Snapshot(), before) {
				t.Fatal("rejected cleanup changed shared gameplay")
			}
		})
	}
}

func TestDepartedFireteamWithdrawalRejectsLiveReferencesAndControl(t *testing.T) {
	for _, name := range []string{"live-current", "live-requested", "nonzero-flags", "nonzero-state", "peer-owner", "identity", "reset"} {
		t.Run(name, func(t *testing.T) {
			activity, primary, _, requests := fireteamIdleDepartureContext(t)
			runDepartureAccountRequest(t, primary, requests[2])
			authority, ok := decodeWorldAuthority(requests[3].Body)
			if !ok {
				t.Fatal("captured terminal world authority did not decode")
			}
			switch name {
			case "live-current":
				authority.Current.Index, authority.Current.Ordinal = 64, 64
			case "live-requested":
				authority.Requested.Index, authority.Requested.Ordinal = 64, 64
			case "nonzero-flags":
				authority.Flags = resourcePointer(byte(1))
			case "nonzero-state":
				authority.State = resourcePointer(int8(1))
			case "peer-owner":
				authority.Requested.Peer.Owner = 1
			case "identity":
				authority.Identity = map[int]uint64{3: 1}
			case "reset":
				authority.ResetState = (WorldResetState{}).Marshal()
			}
			request := postResetPreloadRequest(primary, authority)
			before := activity.game.Snapshot()
			if err := primary.handleSelectedAccount(t.Context(), Plaintext{Payload: request.Marshal()}); err == nil {
				t.Fatal("live world update acquired terminal withdrawal applicability")
			}
			if !reflect.DeepEqual(activity.game.Snapshot(), before) {
				t.Fatal("rejected world cleanup advanced gameplay")
			}
		})
	}
}
