package bap

import (
	"context"
	"reflect"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/internal/bapwire"
)

func TestROIStrikeColdGeneratedAdmissionPublishesOpening(t *testing.T) {
	for _, separate := range []bool{false, true} {
		name := "combined"
		if separate {
			name = "ready-then-started"
		}
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()
			definition := roiWretchedEyeDefinition()
			// This is an unlocked offline account fixture for protocol admission,
			// not evidence of campaign or entitlement acquisition in a client.
			main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
			main.server.clientBuild = bapwire.ClientBuildOrbis56578
			allowStrikePrivateMultiplayer(t, main)
			if _, err := main.resourceActivity.selectActivity(roiWretchedEyeSelection); err != nil {
				t.Fatal(err)
			}
			if err := main.selectMissionInstance(ctx, true, 1, roiWretchedEyeSelection); err != nil {
				t.Fatal(err)
			}
			activity := main.missionInstance()
			session, join := admitGeneratedMissionForTest(t, main, "primary", roiWretchedEyeSelection)
			if err := session.attachGeneratedMission(definition.Kind); err != nil {
				t.Fatal(err)
			}
			if _, err := session.publishSelectedAccountCore(join); err != nil {
				t.Fatal(err)
			}
			core := session.selectedCore
			session.towerBubble.current = &bubbleReference{Ordinal: 24, Index: 24, Hash: EmptyDefinitionHash, Kind: 1}
			core.ClientSceneInitialized = true
			session.conn = &storyPartialWriteConn{}
			session.cryptoReady = true
			session.crypto = newSessionCryptoFromPlaintext(sessionPlaintext())
			session.outbound = make(chan outboundBatch, 8)
			done := make(chan struct{})
			go func() {
				defer close(done)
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
			}()
			t.Cleanup(func() {
				activity.cancelMissionDeadline()
				cancel()
				<-done
			})
			feedback := func(sequence uint32, started bool) {
				t.Helper()
				key := core.primaryPlayerSensorKey()
				player := initialPlayerSensorState(0)
				player.Core = PlayerCore{ContentOrdinal: 3, DefinitionHash: EmptyDefinitionHash, Unknown08: true, Unknown09: started}
				player.OrbisUnknown28 = -1
				var writer SchemaBitWriter
				writer.WriteUint(0, 10)
				writer.WriteBit(true)
				writer.WriteUint(uint64(key.Key), 32)
				writer.WriteUint(uint64(key.Variant+1), 7)
				writer.WriteUint(uint64(key.Index+32768), 16)
				writer.WriteBit(true)
				if err := player.writeForBuild(&writer, bapwire.ClientBuildOrbis56578); err != nil {
					t.Fatal(err)
				}
				writer.WriteUint(uint64(sequence), 32)
				writer.WriteBit(false)
				// The outer selected-account handler performs this native decode
				// before dispatching the same shared gameplay input path.
				shared, err := orbisSenseForMission(writer.Bytes())
				if err != nil {
					t.Fatal(err)
				}
				if err := session.handleGeneratedStory(ctx, NewSelectedAccountRequest(join.ServiceToken, SAKind06, shared, 0)); err != nil {
					t.Fatal(err)
				}
			}
			if separate {
				feedback(1, false)
			}
			feedback(2, true)
			snapshot := activity.game.Snapshot()
			if !core.Story.Started || snapshot.State["scene"] != "bridge" || snapshot.State["phase"] != "approach" || len(snapshot.Pending) != 0 {
				t.Fatalf("cold admission did not finish actual opening projection: %+v", snapshot)
			}
			key := StorySensorKey{roiStrikeBridge, 1, 1}
			population, ok := core.MissionAuthority[key].(SquadSensorState)
			if !ok || population.Generation == nil || *population.Generation == 0 || population.DesiredMemberCounts == nil || (*population.DesiredMemberCounts)[0] != 3 {
				t.Fatal("cold opening omitted its installed bridge allocation", population)
			}
			feedback(3, true)
			if !reflect.DeepEqual(snapshot.State, activity.game.Snapshot().State) {
				t.Fatal("repeated Started reset strike progress")
			}
		})
	}
}
