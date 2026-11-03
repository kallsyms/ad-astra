package bap

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
)

func capturedTowerCharacterWithdrawal(t *testing.T, s *Session) SelectedAccountRequest {
	t.Helper()
	data, err := os.ReadFile("testdata/tower-change-character-terminal-withdrawal.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Source string `json:"source_window_sha256"`
		Frame  int    `json:"source_frame"`
		Bytes  int    `json:"body_bytes"`
		SHA    string `json:"body_sha256"`
		Body   string `json:"body_hex"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	body, err := hex.DecodeString(fixture.Body)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(body)
	if fixture.Source != "de4e7b7a91c50f1d4579cf4b067cf176b26a9fd82e138cf6041c7f674622aabd" ||
		fixture.Frame != 476 || fixture.Bytes != 23 || len(body) != fixture.Bytes || hex.EncodeToString(digest[:]) != fixture.SHA ||
		!terminalDepartedPrimaryWithdrawal(body) {
		t.Fatal("captured primary Tower terminal withdrawal changed")
	}
	return NewSelectedAccountRequest(s.serviceToken, SAClientAuthoritativeDataUpdate, body, 0)
}

// Reproduce the production room branch as well as the ordinary main C01f9
// invalidations. The captured bodies then provide C20 -> written S17 -> C0e
// -> C1a, in the same order as the Change Character failure.
func sharedTowerCharacterDeparture(t *testing.T) (*Session, *Session, *towerInstance, map[int]SelectedAccountRequest) {
	t.Helper()
	s, requests := towerClaimDepartureContext(t)
	s.selectedCoreOwned = true
	main := s.associatedMain()
	store, err := db.Open(t.Context(), filepath.Join(t.TempDir(), "state.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	s.server.Store, s.server.SharedTower = store, true
	main.outbound = make(chan outboundBatch, 8)
	main.conn = &storyPartialWriteConn{}
	main.cryptoReady, main.crypto = true, newSessionCryptoFromPlaintext(sessionPlaintext())
	room := &towerInstance{host: main, world: s, members: map[*Session]bool{main: true}, streams: map[*Session]int{s: 0}}
	main.sharedTower, main.sharedTowerMain = room, main
	s.sharedTower, s.sharedTowerMain = room, main
	s.server.Registry.towers = []*towerInstance{room}
	if err := main.handleGenerated(t.Context(), Plaintext{ID: MsgGeneratedRequest, Context: 600, Payload: []byte{1, 0xf9, 0}}); err != nil {
		t.Fatal(err)
	}
	if err := main.writeMessages((<-main.outbound).messages); err != nil {
		t.Fatal(err)
	}
	if main.resourceActivity.Selection != (DirectorSelection{}) || !main.resourceActivity.CharacterDeselected ||
		main.resourceActivity.Generation != s.resourceJoinGeneration {
		t.Fatal("actual change-character handler did not retain the departing generation")
	}
	publishCapturedTowerClaim(t, s, requests[1858], requests[1861], false)
	return s, main, room, requests
}

func TestSharedTowerChangeCharacterDrainsThenConsumesOwnedPurge(t *testing.T) {
	s, main, room, requests := sharedTowerCharacterDeparture(t)
	core := s.selectedCore
	if count, err := clearedDepartureOuterRequest(t, s, requests[1865]); err != nil || count == 0 {
		t.Fatal("Tower C0e bypassed its pending publication drain", count, err)
	}
	receipt := s.selectedDeparture
	if !room.retired || !s.sharedTowerDeparted || main.sharedTower != nil || main.closed.Load() ||
		s.selectedCore != nil || s.resourceJoin != nil || receipt == nil || receipt.owner != main ||
		receipt.core != core || receipt.entityClaims == nil {
		t.Fatal("drained Tower leave lost its owner/claim receipt or investment connection")
	}
	if count, err := clearedDepartureOuterRequest(t, s, requests[1867]); err != nil || count != 0 {
		t.Fatal("owned post-deselection purge failed or emitted new authority", count, err)
	}
	if s.selectedDeparture != receipt || s.selectedCore != nil || s.resourceJoin != nil {
		t.Fatal("terminal purge revived an activity admission")
	}
}

func TestSharedTowerCharacterDepartureRejectsUnmatchedOrStalePurge(t *testing.T) {
	for _, trial := range []struct {
		name   string
		change func(*Session, *Session, *SelectedAccountRequest)
	}{
		{"foreign-claim", func(_, _ *Session, req *SelectedAccountRequest) { req.Body[100] = 1 }},
		{"wrong-service-lease", func(s, main *Session, _ *SelectedAccountRequest) {
			lease := main.activityServiceLeases[s.id]
			lease.Token[0] ^= 1
			main.activityServiceLeases[s.id] = lease
		}},
		{"ordinary-deselection", func(_, main *Session, _ *SelectedAccountRequest) { main.resourceActivity.CharacterDeselected = false }},
		{"new-Director-selection", func(_, main *Session, _ *SelectedAccountRequest) {
			if _, err := main.resourceActivity.selectActivity(towerActivity); err != nil {
				panic(err)
			}
		}},
		{"new-admission", func(s, _ *Session, _ *SelectedAccountRequest) {
			s.selectedCore = &selectedAccountCore{Published: true}
		}},
	} {
		t.Run(trial.name, func(t *testing.T) {
			s, main, _, requests := sharedTowerCharacterDeparture(t)
			if _, err := clearedDepartureOuterRequest(t, s, requests[1865]); err != nil {
				t.Fatal(err)
			}
			req := requests[1867]
			trial.change(s, main, &req)
			core := s.selectedCore
			if count, err := clearedDepartureOuterRequest(t, s, req); err == nil || count != 0 {
				t.Fatal("unmatched or stale purge was accepted or emitted authority", count, err)
			}
			if s.selectedCore != core {
				t.Fatal("rejected old purge changed the replacement admission")
			}
		})
	}
}

func TestSharedTowerCharacterDepartureEndsAtActualCharacterSelection(t *testing.T) {
	s, main, _, requests := sharedTowerCharacterDeparture(t)
	if _, err := clearedDepartureOuterRequest(t, s, requests[1865]); err != nil {
		t.Fatal(err)
	}
	_, character, err := main.server.Store.SelectedAccount(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	// Reselecting even the same character is a new C01f8 lifetime.
	payload := make([]byte, 11)
	binary.BigEndian.PutUint16(payload, GeneratedTokenSelectCharacter)
	binary.BigEndian.PutUint64(payload[2:], mustHexKey(t, character.RuntimeKeyHex))
	generation := main.resourceActivity.Generation
	if err := main.handleGenerated(t.Context(), Plaintext{ID: MsgGeneratedRequest, Context: 601, Payload: payload}); err != nil {
		t.Fatal(err)
	}
	for len(main.outbound) != 0 {
		if err := main.writeMessages((<-main.outbound).messages); err != nil {
			t.Fatal(err)
		}
	}
	if main.resourceActivity.CharacterDeselected || main.resourceActivity.Generation != generation+1 {
		t.Fatal("actual C01f8 retained the previous character's cleanup window")
	}
	if activity, _ := main.currentResourceActivity(); activity.ActivityIndex != -1 || activity.Unknown02 != -1 {
		t.Fatal("fresh C01f8 projected the previous activity")
	}
	if count, err := clearedDepartureOuterRequest(t, s, requests[1867]); err == nil || count != 0 {
		t.Fatal("old purge survived actual character selection", count, err)
	}
}

func TestSharedTowerCharacterDepartureAcceptsCapturedEmptyWithdrawal(t *testing.T) {
	s, _, _, requests := sharedTowerCharacterDeparture(t)
	if _, err := clearedDepartureOuterRequest(t, s, requests[1865]); err != nil {
		t.Fatal(err)
	}
	receipt := s.selectedDeparture
	if count, err := clearedDepartureOuterRequest(t, s, capturedTowerCharacterWithdrawal(t, s)); err != nil || count != 0 {
		t.Fatal("captured empty Tower C15 failed or emitted authority", count, err)
	}
	if s.selectedCore != nil || s.resourceJoin != nil || s.selectedDeparture != receipt {
		t.Fatal("terminal C15 revived or replaced the departed admission")
	}
}

func TestSharedTowerCharacterDepartureRejectsChangedWithdrawalOwnerOrReferences(t *testing.T) {
	for _, trial := range []string{"wrong-lease", "new-Director-selection", "actual-character-reselection", "live-Current"} {
		t.Run(trial, func(t *testing.T) {
			s, main, _, requests := sharedTowerCharacterDeparture(t)
			if _, err := clearedDepartureOuterRequest(t, s, requests[1865]); err != nil {
				t.Fatal(err)
			}
			req := capturedTowerCharacterWithdrawal(t, s)
			switch trial {
			case "wrong-lease":
				lease := main.activityServiceLeases[s.id]
				lease.Token[0] ^= 1
				main.activityServiceLeases[s.id] = lease
			case "new-Director-selection":
				if _, err := main.resourceActivity.selectActivity(towerActivity); err != nil {
					t.Fatal(err)
				}
			case "actual-character-reselection":
				_, character, err := main.server.Store.SelectedAccount(t.Context())
				if err != nil {
					t.Fatal(err)
				}
				payload := make([]byte, 11)
				binary.BigEndian.PutUint16(payload, GeneratedTokenSelectCharacter)
				binary.BigEndian.PutUint64(payload[2:], mustHexKey(t, character.RuntimeKeyHex))
				if err := main.handleGenerated(t.Context(), Plaintext{ID: MsgGeneratedRequest, Payload: payload}); err != nil {
					t.Fatal(err)
				}
			case "live-Current":
				req.Body = sharedCrossingAuthority(worldAuthority{WorldPresent: true,
					Current:   &worldReference{bubbleReference: bubbleReference{Index: 24, Ordinal: 24, Hash: EmptyDefinitionHash}},
					Requested: &worldReference{bubbleReference: bubbleReference{Index: -1, Ordinal: -1, Hash: EmptyDefinitionHash}},
					Flags:     resourcePointer(uint8(0)), State: resourcePointer(int8(0))})
			}
			if count, err := clearedDepartureOuterRequest(t, s, req); err == nil || count != 0 {
				t.Fatal("changed owner or active authority survived terminal cleanup", count, err)
			}
			if s.selectedCore != nil || s.resourceJoin != nil {
				t.Fatal("rejected cleanup revived departed authority")
			}
		})
	}
}

func TestSharedTowerFailedLeaveRetainsRoomWithoutCompletedReceipt(t *testing.T) {
	s, _, room, requests := sharedTowerCharacterDeparture(t)
	core := s.selectedCore
	done := make(chan error, 1)
	go func() { done <- s.handleSelectedAccount(t.Context(), Plaintext{Payload: requests[1865].Marshal()}) }()
	batch := nextStoryBatch(t, t.Context(), s)
	s.conn.(*storyPartialWriteConn).fail = true
	if err := finishStoryBatch(s, batch); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if err := awaitLeaveResult(t, t.Context(), done); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if room.retired || s.sharedTowerDeparted || s.selectedCore != core || s.selectedDeparture != nil {
		t.Fatal("partial leave write retired the room or authorized terminal cleanup")
	}
}
