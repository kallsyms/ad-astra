package bap

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestROIStrikeNodeRespawnRearmsOnlyUnearnedAllocations(t *testing.T) {
	for _, scene := range []string{"bunker", "silos"} {
		t.Run(scene, func(t *testing.T) {
			trial, positive, retired := roiNativeNodeTrial(t)
			if scene == "silos" {
				prefix, err := game.OpenDefinition(t.Context(), t.Name()+"/prefix", "fixture", game.WretchedEyeDefinition(), nil)
				if err != nil {
					t.Fatal(err)
				}
				prepareROIStrikePrefix(t, prefix, "silo-nodes")
				trial = newRetailPresentationTrial(t, retailPresentationOptions{
					Kind: "wretched-eye", Selection: roiWretchedEyeSelection, Scenes: map[int]int32{1: 128},
					CutoffState: prefix.Snapshot().State, CutoffEvidence: []string{"explicit offline reducer prefix through Bunker and Captain"},
				})
			}
			primary, activity := trial.sessions[1], trial.activity
			input := func(request SelectedAccountRequest) {
				t.Helper()
				if err := primary.handleSelectedAccount(t.Context(), Plaintext{Payload: request.Marshal()}); err != nil {
					t.Fatal("outer native input", err)
				}
			}
			input(roiNodeNativePlayerFeedback(t, primary, 2))
			if err := activity.activityAdapter().Project(t.Context(), activity,
				game.Command{Type: "encounter.activate", Objective: "restore-" + scene}, activity.game.Snapshot().State); err != nil {
				t.Fatal(err)
			}
			nodes := roiStrikeNodes[:3]
			if scene == "silos" {
				nodes = roiStrikeNodes[3:]
			}
			key := func(node roiStrikeNode) StorySensorKey { return StorySensorKey{node.Registry, 4, int(node.Index)} }
			positive.Sensor, retired.Sensor = key(nodes[0]), key(nodes[0])
			input(NewSelectedAccountRequest(primary.serviceToken, SAKind06, carryRecoverySenseBatch(positive), 0))
			input(NewSelectedAccountRequest(primary.serviceToken, SAKind06, carryRecoverySenseBatch(retired), 0))
			if scene == "bunker" {
				// This explicit reducer fixture supplies only the already-tested
				// outside squad prerequisite. The node producer remains native.
				for index, name := range []string{"sq_oath_outside", "sq_oath_outside_2", "sq_oath_outside_b_3"} {
					state := activity.game.Snapshot().State
					if err := activity.game.Dispatch(t.Context(), game.Event{ID: fmt.Sprintf("offline/outside/%d", index), Type: "strike.squad", Data: map[string]any{
						"scene": scene, "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"],
						"name": name, "sequence": 1, "generation": 7, "authorityGeneration": 7,
						"quota": []int{1}, "consumedByTemplate": []int{1},
					}}); err != nil {
						t.Fatal(err)
					}
				}
				if err := activity.drain(t.Context()); err != nil {
					t.Fatal(err)
				}
			}
			positive.Sensor = key(nodes[1])
			input(NewSelectedAccountRequest(primary.serviceToken, SAKind06, carryRecoverySenseBatch(positive), 0))
			input(roiNodeNativePlayerLifeFeedback(t, primary, 3, true))
			input(roiNodeNativePlayerLifeFeedback(t, primary, 4, false))
			before := activity.game.Snapshot().State
			if len(before["nativeNodeLives"].(map[string]any)) != 0 {
				t.Fatal("new player life borrowed its predecessor's node witness")
			}
			// The shared lifecycle bridge supplies this event only after its
			// own source/life checks; its captured native producer has a separate
			// suite. Exercise the mission policy and actual writer here.
			respawn := game.Event{ID: "qualified/respawn", Type: "player.respawned", Data: map[string]any{"scene": scene, "epoch": before["sceneEpoch"]}}
			for index, data := range []map[string]any{{"scene": "foreign", "epoch": before["sceneEpoch"]}, {"scene": scene, "epoch": -1}} {
				if err := activity.game.Dispatch(t.Context(), game.Event{ID: fmt.Sprintf("invalid/respawn/%d", index), Type: respawn.Type, Data: data}); err != nil {
					t.Fatal(err)
				}
			}
			if len(activity.game.Snapshot().Pending) != 0 {
				t.Fatal("foreign or stale respawn rearmed nodes")
			}
			trial.connections[1].fail.Store(true)
			if err := activity.game.Dispatch(t.Context(), respawn); err != nil {
				t.Fatal(err)
			}
			if err := activity.drain(t.Context()); err == nil || len(activity.game.Snapshot().Pending) == 0 {
				t.Fatal("failed actual rearm write lost its durable outbox")
			}
			trial.connections[1].fail.Store(false)
			if err := activity.drain(t.Context()); err != nil {
				t.Fatal(err)
			}
			for index, node := range nodes {
				authority, ok := activity.publishedStrikeCaptureAuthority(primary, primary.selectedCore, key(node)).(ObjectInitialState)
				want := int32(2)
				if index == 0 {
					want = 1
				}
				if !ok || authority.Generation != want || authority.Enabled != (index != 0) {
					t.Fatal("rearm replaced an earned node or failed to create a new unearned life", node.Letter, authority)
				}
			}
			retired.Sensor = key(nodes[1])
			input(NewSelectedAccountRequest(primary.serviceToken, SAKind06, carryRecoverySenseBatch(retired), 0))
			retired.State = 2
			retired.Sequence = 3
			input(NewSelectedAccountRequest(primary.serviceToken, SAKind06, carryRecoverySenseBatch(retired), 0))
			if activity.game.Snapshot().State["nodes"].(map[string]any)[nodes[1].Letter] == true {
				t.Fatal("old generation or new first-zero earned a node")
			}
			positive.State, positive.Sequence = 2, 4
			retired.Sequence = 5
			input(NewSelectedAccountRequest(primary.serviceToken, SAKind06, carryRecoverySenseBatch(positive), 0))
			input(NewSelectedAccountRequest(primary.serviceToken, SAKind06, carryRecoverySenseBatch(retired), 0))
			after := activity.game.Snapshot().State
			if after["nodes"].(map[string]any)[nodes[1].Letter] != true || after["nodes"].(map[string]any)[nodes[2].Letter] == true ||
				!reflect.DeepEqual(after["cleared"], before["cleared"]) || !reflect.DeepEqual(after["stats"], before["stats"]) {
				t.Fatal("new node life lost earned progress or credited the untouched sibling")
			}
			if err := activity.game.Dispatch(t.Context(), respawn); err != nil || len(activity.game.Snapshot().Pending) != 0 {
				t.Fatal("duplicate respawn repeated rearm", err)
			}
		})
	}
}
