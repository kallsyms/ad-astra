package bap

import (
	"context"
	"encoding/binary"
	"errors"
	"io"
	"reflect"
	"sync"
	"testing"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/internal/wire"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestROIRaidOuterDirectorJoinCurrentAndNativeStartup(t *testing.T) {
	// This test-only admission is the same candidate used by the isolated
	// native trial. It does not publish a partly implemented raid in production.
	previous, existed := activityDefinitions[roiRaidNormalSelection]
	activityDefinitions[roiRaidNormalSelection] = roiRaidCandidateDefinition()
	t.Cleanup(func() {
		if existed {
			activityDefinitions[roiRaidNormalSelection] = previous
		} else {
			delete(activityDefinitions, roiRaidNormalSelection)
		}
	})
	for _, separate := range []bool{false, true} {
		name := "combined"
		if separate {
			name = "ready-then-started"
		}
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
			main.server.clientBuild = bapwire.ClientBuildOrbis56578
			_, guardian, err := main.accountProjectionState(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := main.server.Store.UpdateCharacterProgression(ctx, guardian.ID, map[string]any{"guardian_intro": false}); err != nil {
				t.Fatal(err)
			}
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
			selection.Bytes(11, roiRaidNormalSelection.Marshal())
			if err := main.handleDirector(ctx, Plaintext{Context: 1, Payload: selection.BytesValue()}); err != nil {
				t.Fatal("ordinary Director selection", err)
			}
			activity := main.missionInstance()
			if activity == nil || activity.selection != roiRaidNormalSelection {
				t.Fatal("ordinary selection lost the exact normal raid node")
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
					t.Fatal("actual selected-account startup", request.Kind, err)
				}
			}
			input(NewSelectedAccountRequest(token, SAJoinRequest, body, 0))
			input(NewSelectedAccountRequest(token, SASendClientHeartbeat, []byte{0}, 0))
			var current SchemaBitWriter
			current.WriteBit(true)
			writeWorldDelta(&current, worldAuthority{Identity: map[int]uint64{0: 3, 3: join.ServiceToken},
				Current: &worldReference{bubbleReference: bubbleReference{Index: 21 << 3, Ordinal: 21 << 3, Hash: EmptyDefinitionHash, Kind: 1}}})
			input(NewSelectedAccountRequest(token, SAClientAuthoritativeDataUpdate, current.Bytes(), 0))
			feedback := func(sequence uint32, started bool) {
				key := primary.selectedCore.primaryPlayerSensorKey()
				player := initialPlayerSensorState(0)
				player.Core = PlayerCore{ContentOrdinal: 21, DefinitionHash: EmptyDefinitionHash, Unknown08: true, Unknown09: started}
				player.OrbisUnknown28, player.LevelMetric = -1, 60
				var feedback SchemaBitWriter
				feedback.WriteUint(0, 10)
				feedback.WriteBit(true)
				feedback.WriteUint(uint64(key.Key), 32)
				feedback.WriteUint(uint64(key.Variant+1), 7)
				feedback.WriteUint(uint64(key.Index+32768), 16)
				feedback.WriteBit(true)
				if err := player.writeForBuild(&feedback, bapwire.ClientBuildOrbis56578); err != nil {
					t.Fatal(err)
				}
				feedback.WriteUint(uint64(sequence), 32)
				feedback.WriteBit(false)
				input(NewSelectedAccountRequest(token, SAKind06, feedback.Bytes(), 0))
			}
			if separate {
				feedback(1, false)
				if activity.game.Snapshot().State["started"] == true {
					t.Fatal("Ready alone started the raid script")
				}
			}
			feedback(2, true)
			snapshot := activity.game.Snapshot()
			if !primary.selectedCore.Story.Started || snapshot.State["started"] != true || snapshot.State["phase"] != "foundry" || len(snapshot.Pending) != 0 {
				t.Fatal("actual native startup did not deliver the opening", primary.selectedCore.Story, snapshot.Pending)
			}
			life := primary.selectedCore.MissionAuthority[primary.selectedCore.lifetimeSensorKey()].(ActivityLifetimeState)
			if life.Phase != ActivityLifetimePlaying || life.MapBubble != 21 || life.PhaseHash != roiRaidPhases[0].Hash {
				t.Fatal("startup lost the authored Foundry lifetime", life)
			}
			enabled := make(map[int]bool)
			for key, authority := range primary.selectedCore.MissionAuthority {
				if key.Key == roiRaidFoundryRegistry && key.Variant == 4 && key.Index >= 3 && key.Index <= 42 {
					if object, ok := authority.(ObjectInitialState); ok && object.Enabled {
						enabled[key.Index] = true
					}
				}
			}
			foundry := snapshot.State["foundry"].(map[string]any)
			openingOffers := foundry["beaconOpening"].([]any)
			if len(enabled) != roiRaidFoundryOpeningBeaconCount || len(openingOffers) != len(enabled) {
				t.Fatal("ordinary startup did not publish its seeded beacon budget", enabled, openingOffers)
			}
			for _, index := range openingOffers {
				if !enabled[int(index.(float64))] {
					t.Fatal("ordinary startup enabled a different asset from its durable selection", index, enabled)
				}
			}
		})
	}
}

func TestROIRaidNativeStartupLifetimeNeedsWholeWrite(t *testing.T) {
	activity, session := roiRaidInputFixture(t, "foundry")
	scene, err := destinationPackageScene(roiRaidCatalog, 21<<3)
	if err != nil {
		t.Fatal(err)
	}
	layout, err := destinationAdmissionLayout(scene)
	if err != nil {
		t.Fatal(err)
	}
	session.selectedCore.Admission = &layout
	key := session.selectedCore.lifetimeSensorKey()
	life := roiRaidPhaseLifetime(0)
	life.Phase, life.Unknown4C4 = ActivityLifetimeReady, 713
	session.selectedCore.MissionAuthority[key] = life
	command := game.Command{Type: "activity.player-ready", Objective: activity.kind, ID: "native-startup"}
	id := command.Type + "/" + command.Objective + "/" + command.ID
	if err := activity.projectROIRaid(t.Context(), command, activity.game.Snapshot().State); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("startup did not use the actual failing writer", err)
	}
	if activity.storyApplied[id] || activity.storyPending[id] == nil {
		t.Fatal("failed startup publication acquired a receipt")
	}
	session.conn = &storyPartialWriteConn{}
	if err := activity.projectROIRaid(t.Context(), command, activity.game.Snapshot().State); err != nil {
		t.Fatal(err)
	}
	got := session.selectedCore.MissionAuthority[key].(ActivityLifetimeState)
	if got.Phase != ActivityLifetimePlaying || got.Unknown4C4 != 713 || got.MapBubble != 21 || !activity.storyApplied[id] {
		t.Fatal("startup retry lost the original retained lifetime", got)
	}
	writes := session.conn.(*storyPartialWriteConn).writes
	if err := activity.projectROIRaid(t.Context(), game.Command{Type: "activity.opening-objective", Objective: activity.kind}, activity.game.Snapshot().State); err != nil {
		t.Fatal(err)
	}
	if session.conn.(*storyPartialWriteConn).writes != writes {
		t.Fatal("opening marker invented an objective before activity.ready")
	}
}

func TestROIRaidColdLifetimePreservesCheckpointAndAdmission(t *testing.T) {
	definition := roiRaidCandidateDefinition()
	scene, err := destinationPackageScene(roiRaidCatalog, 21<<3)
	if err != nil {
		t.Fatal(err)
	}
	layout, err := destinationAdmissionLayout(scene)
	if err != nil {
		t.Fatal(err)
	}
	core := &selectedAccountCore{Catalog: roiRaidCatalog, Selection: roiRaidNormalSelection,
		Definition: definition.Global, Role: SelectedAccountPrimaryStream, Admission: &layout}
	if err := definition.Adapter.InitializeScene(core, scene); err != nil {
		t.Fatal(err)
	}
	key := core.lifetimeSensorKey()
	life, exists := core.MissionAuthority[key].(ActivityLifetimeState)
	if !exists || life.Phase != ActivityLifetimeInitial || life.MapBubble != 21 ||
		life.PhaseHash != roiRaidPhases[0].Hash || core.Story != nil {
		t.Fatal("cold constructor must retain source phase without fabricating readiness", life)
	}
	checkpoint := roiRaidPhaseLifetime(9)
	checkpoint.Phase, checkpoint.Unknown4C4 = ActivityLifetimeReady, 713
	core.MissionAuthority[key] = checkpoint
	other, err := destinationPackageScene(roiRaidCatalog, 9<<3)
	if err != nil {
		t.Fatal(err)
	}
	if err := definition.Adapter.InitializeScene(core, other); err != nil {
		t.Fatal(err)
	}
	if got := core.MissionAuthority[key]; !reflect.DeepEqual(got, checkpoint) {
		t.Fatal("scene refresh overwrote the retained checkpoint lifetime", got)
	}
}
