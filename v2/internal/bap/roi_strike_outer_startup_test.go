package bap

import (
	"context"
	"encoding/binary"
	"sync"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/internal/wire"
)

func TestROIStrikeOuterDirectorJoinCurrentAndEntryPublication(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	main.server.clientBuild = bapwire.ClientBuildOrbis56578
	allowStrikePrivateMultiplayer(t, main)
	// Explicit non-intro admission fixture. A newly created character is
	// otherwise routed through the introductory activity before a C03 core.
	_, guardian, err := main.accountProjectionState(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := main.server.Store.UpdateCharacterProgression(ctx, guardian.ID, map[string]any{"guardian_intro": false}); err != nil {
		t.Fatal(err)
	}
	entries := make(chan ActivityPlayerIncident, 16)
	words := make(chan int32, 128)
	var writers sync.WaitGroup
	start := func(session *Session) {
		session.lifetime, session.outbound = ctx, make(chan outboundBatch, 32)
		session.conn = &storyPartialWriteConn{}
		session.cryptoReady, session.crypto = true, newSessionCryptoFromPlaintext(sessionPlaintext())
		writers.Go(func() {
			for {
				select {
				case <-ctx.Done():
					return
				case batch := <-session.outbound:
					err := session.writeMessages(batch.messages)
					if err == nil {
						for _, message := range batch.messages {
							if message.msgID != MsgSelectedAccountResp {
								continue
							}
							row, parseErr := ParseSelectedAccountResponse(message.payload)
							if parseErr == nil && row.RowKind == SASensorAuthUpdate {
								stream, streamErr := parseSensorInitializationRecords(row.Body)
								if streamErr == nil {
									for _, record := range stream.Records {
										if record.Key == (StorySensorKey{0x4786c0e0, 12, 5}) && record.Bits >= 2 && bitAt(record.Data, 1) != 0 {
											words <- nativeAuthorityPlayerWord(t, row.Body, record.Key)
										}
									}
								}
							}
							if parseErr != nil || row.RowKind != SAIncident {
								continue
							}
							incident, parseErr := DecodeStoryIncident(row.Body)
							if parseErr != nil {
								continue
							}
							if player, parseErr := DecodeActivityPlayerIncident(incident.Payload); parseErr == nil {
								entries <- player
							}
						}
					}
					if batch.done != nil {
						batch.done <- err
					}
				}
			}
		})
	}
	start(main)
	t.Cleanup(func() { cancel(); writers.Wait() })
	selection := wire.NewEncoder()
	selection.Varint(2, uint64(DirectorActivitySubtypeDirectorSelection))
	selection.Varint(3, 1)
	selection.Bytes(11, roiWretchedEyeSelection.Marshal())
	if err := main.handleDirector(ctx, Plaintext{Context: 1, Payload: selection.BytesValue()}); err != nil {
		t.Fatal("outer Director selection", err)
	}
	activity := main.missionInstance()
	if activity == nil || activity.selection != roiWretchedEyeSelection {
		t.Fatal("outer selection did not retain ordinary node426")
	}
	t.Cleanup(activity.cancelMissionDeadline)
	account, character, err := main.accountProjectionState(ctx)
	if err != nil {
		t.Fatal(err)
	}
	accountKey, _ := parseHexUint64(account.ParentKeyHex)
	characterKey, _ := parseHexUint64(character.RuntimeKeyHex)
	primary := &Session{id: t.Name() + "/primary", role: "activity", server: main.server, authenticatedAccountID: main.authenticatedAccountID}
	main.server.Registry.register(primary)
	start(primary)
	t.Cleanup(primary.retireSelectedAccountCore)
	if err := primary.issueActivityServiceLease(nil); err != nil {
		t.Fatal(err)
	}
	token := primary.currentServiceToken()
	join := SelectedAccountJoin{ServiceToken: binary.BigEndian.Uint64(token[:]), Identity: SelectedAccountJoinIdentity{
		AccountKey: accountKey, CharacterKey: characterKey, HardwareID: [8]byte{1, 2, 3, 4, 5, 6, 7, 8}, ConnectionIdentity: 1234,
	}}
	body, err := join.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	input := func(request SelectedAccountRequest) {
		t.Helper()
		if err := primary.handleSelectedAccount(ctx, Plaintext{Payload: request.Marshal()}); err != nil {
			t.Fatal("outer selected-account input", request.Kind, err)
		}
	}
	input(NewSelectedAccountRequest(token, SAJoinRequest, body, 0))
	input(NewSelectedAccountRequest(token, SASendClientHeartbeat, []byte{0}, 0))
	var current SchemaBitWriter
	current.WriteBit(true)
	writeWorldDelta(&current, worldAuthority{Identity: map[int]uint64{0: 3, 3: join.ServiceToken},
		Current: &worldReference{bubbleReference: bubbleReference{Index: 24, Ordinal: 24, Hash: EmptyDefinitionHash, Kind: 0}}})
	input(NewSelectedAccountRequest(token, SAClientAuthoritativeDataUpdate, current.Bytes(), 0))
	input(NewSelectedAccountRequest(token, SAKind06, wretchedNativeReadyBody(t), 0))
	if err := primary.flushSelectedAccountPublication(ctx, primary.selectedCore); err != nil {
		t.Fatal("native Ready publication", err)
	}
	if primary.selectedCore.Story.Started || activity.game.Snapshot().State["phase"] != "loading" {
		t.Fatal("acknowledging actual assignment fabricated Started")
	}
	key := primary.selectedCore.primaryPlayerSensorKey()
	if word, ok := primary.restorationWire().orbisPlayerAssignments[characterKey]; !ok || word != 0 {
		t.Fatal("actual admitted native assignment was discarded", word, ok)
	}
	for {
		select {
		case word := <-words:
			if word != 0 {
				continue
			}
		case <-ctx.Done():
			t.Fatal("actual native Ready did not receive assignment zero")
		}
		break
	}
	// A duplicate sequence and an old load epoch cannot replace the admitted
	// value, even when they contain a structurally valid native observation.
	input(NewSelectedAccountRequest(token, SAKind06, nativePlayerFeedback(t, key, 512, 1, 1, false), 0))
	input(NewSelectedAccountRequest(token, SAKind06, nativePlayerFeedback(t, key, 514, 2, 1, false), 0))
	if primary.restorationWire().orbisPlayerAssignments[characterKey] != 0 {
		t.Fatal("duplicate or wrong-epoch observation replaced the assignment")
	}
	input(NewSelectedAccountRequest(token, SAKind06, nativePlayerFeedback(t, key, 512, 2, 0, true), 0))
	if err := primary.flushSelectedAccountPublication(ctx, primary.selectedCore); err != nil {
		t.Fatal("outer entry publication", err)
	}
	select {
	case entry := <-entries:
		if entry.ActivityHash != 3101766066 || entry.Unknown48 != 0xb9d966e7 || entry.ScenarioHash != authoredNameHash("strike_oath") || entry.Player.CharacterKey != characterKey {
			t.Fatal("outer entry lost native descriptor/scenario/owner", entry)
		}
	case <-ctx.Done():
		t.Fatal("outer publisher omitted Wretched Eye activity entry")
	}
	snapshot := activity.game.Snapshot()
	if !primary.selectedCore.Story.Started || snapshot.State["phase"] != "approach" || snapshot.State["scene"] != "bridge" || len(snapshot.Pending) != 0 {
		t.Fatalf("outer cold start did not settle: story=%+v load=%+v phase=%v scene=%v pending=%d", primary.selectedCore.Story, primary.selectedCore.Load,
			snapshot.State["phase"], snapshot.State["scene"], len(snapshot.Pending))
	}
}
