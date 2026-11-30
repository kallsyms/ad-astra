package bap

import (
	"context"
	"fmt"
	"reflect"
	"strconv"
	"testing"
	"time"
)

// Exercise admission and the wire readiness boundary for every enabled strike.
// Script-only tests cannot catch an omitted projection stage or an initializer
// that never supplied the lifetime authority required by the startup adapter.
func TestInstalledStrikesStartFromGeneratedAdmission(t *testing.T) {
	t.Parallel()
	for node, installed := range installedStrikeActivities {
		definition, enabled := activityDefinitions[installed.Selection]
		if !enabled {
			continue
		}
		for _, separate := range []bool{false, true} {
			name := fmt.Sprintf("%s/%d/combined", definition.Kind, node)
			if separate {
				name = fmt.Sprintf("%s/%d/separate", definition.Kind, node)
			}
			t.Run(name, func(t *testing.T) {
				ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
				defer cancel()
				main := newPeerPublicationSession(t, NewRegistry(), nil, name)
				if _, err := main.resourceActivity.selectActivity(installed.Selection); err != nil {
					t.Fatal(err)
				}
				if err := main.selectMissionInstance(ctx, true, 1, installed.Selection); err != nil {
					t.Fatal(err)
				}
				activity := main.missionInstance()
				session, join := admitGeneratedMissionForTest(t, main, "primary", installed.Selection)
				if err := session.attachGeneratedMission(definition.Kind); err != nil {
					t.Fatal(err)
				}
				if _, err := session.publishSelectedAccountCore(join); err != nil {
					t.Fatal(err)
				}
				core := session.selectedCore
				// Native Current echoes the admitted insertion's spawn hash, not
				// the package scene-state hash used by ordinary crossings.
				session.towerBubble.current = &bubbleReference{Ordinal: core.Definition.InitialInsertion,
					Index: core.Definition.InitialInsertion, Hash: core.Definition.InitialSpawnHash, Kind: 1}
				core.ClientSceneInitialized = true
				startWriter := func(target *Session) {
					t.Helper()
					target.conn = &storyPartialWriteConn{}
					target.cryptoReady = true
					target.crypto = newSessionCryptoFromPlaintext(sessionPlaintext())
					target.outbound = make(chan outboundBatch, 8)
					writerDone := make(chan struct{})
					go func() {
						defer close(writerDone)
						for {
							select {
							case <-ctx.Done():
								return
							case batch := <-target.outbound:
								err := target.writeMessages(batch.messages)
								if batch.done != nil {
									batch.done <- err
								}
							}
						}
					}()
					t.Cleanup(func() { cancel(); <-writerDone })
				}
				startWriter(session)
				feedback := func(sequence uint32, started bool) {
					t.Helper()
					request := startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(),
						core.Definition.InitialInsertion>>3, sequence, true, started)
					if err := session.handleGeneratedStory(ctx, request); err != nil {
						t.Fatal(err)
					}
				}
				if separate {
					feedback(1, false)
				}
				feedback(2, true)
				if adapter := definition.Adapter; adapter != nil && adapter.WorldSceneRole != nil &&
					adapter.WorldSceneRole(&selectedAccountCore{Role: SelectedAccountCurrentWorldStream, Catalog: definition.WorldCatalog,
						Selection: installed.Selection}, core.Definition.InitialInsertion) != 0 {
					if len(activity.game.Snapshot().Pending) == 0 {
						t.Fatal("world-owned opening effect completed before world admission")
					}
					world, worldJoin := admitGeneratedMissionForTest(t, main, "current-world", installed.Selection, 124)
					startWriter(world)
					scene, err := destinationPackageScene(definition.WorldCatalog, core.Definition.InitialInsertion)
					if err != nil {
						t.Fatal(err)
					}
					hash, err := strconv.ParseUint(scene.StateHash, 16, 32)
					if err != nil {
						t.Fatal(err)
					}
					var body SchemaBitWriter
					body.WriteBit(true)
					writeWorldDelta(&body, worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{
						Index: core.Definition.InitialInsertion, Ordinal: core.Definition.InitialInsertion, Hash: uint32(hash), Kind: 1}}})
					request := NewSelectedAccountRequest(worldJoin.ServiceToken, SAClientAuthoritativeDataUpdate, body.Bytes(), 0)
					if err := world.handleGeneratedStory(ctx, request); err != nil {
						t.Fatal(err)
					}
					if world.activity != activity || activity.sockets[1] != world || world.restorationSocket != 2 {
						t.Fatal("current world did not acquire the exact authored service role")
					}
				}
				snapshot := activity.game.Snapshot()
				if !core.Story.Started || !snapshot.Seen["opening-ready"] ||
					snapshot.State["phase"] == "loading" || len(snapshot.Pending) != 0 {
					t.Fatalf("strike did not finish startup: started=%v snapshot=%+v", core.Story.Started, snapshot)
				}
				if definition.Adapter != nil && definition.Adapter.ReconcileScene != nil && snapshot.State["scene"] == "" {
					t.Fatal("ready player never entered the initial scene without an entity purge")
				}
				if snapshot.ActivityHash != installed.Selection.ActivityHash {
					t.Fatal("startup changed the admitted activity variant")
				}
				feedback(3, true)
				if !reflect.DeepEqual(snapshot.State, activity.game.Snapshot().State) {
					t.Fatal("repeated readiness restarted mission progress")
				}
			})
		}
	}
}
