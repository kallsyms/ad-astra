package bap

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestROIDownloadNativeOverwatchArrivalRequiresSettledTransition(t *testing.T) {
	chapter := roiDownloadChapter()
	main, primary, join := roiFilmTrial(t, chapter.Selection)
	core := primary.selectedCore
	advance := func(request SelectedAccountRequest) {
		t.Helper()
		if _, err := runCinematicStoryRequest(t, primary, request, false); err != nil {
			t.Fatal(err)
		}
		if _, err := runCinematicStoryOperation(t, primary, func(ctx context.Context) error {
			return primary.flushSelectedAccountPublication(ctx, core)
		}, false); err != nil {
			t.Fatal(err)
		}
	}
	advance(NewSelectedAccountRequest(join.ServiceToken, SASendClientHeartbeat, []byte{0}, 0))
	var binding SchemaBitWriter
	binding.WriteBit(true)
	writeWorldDelta(&binding, worldAuthority{Identity: map[int]uint64{0: 3, 3: core.Join.ServiceToken}})
	advance(NewSelectedAccountRequest(join.ServiceToken, SAClientAuthoritativeDataUpdate, binding.Bytes(), 0))
	advance(movieCurrentRequest(join, 40, chapter.InitialSpawn))
	advance(roiCampaignNativePlayerFeedback(t, primary, 5, 1, false))
	initial := WorldLoadReference{Unknown00: 1, Index: 40, Hash: chapter.InitialSpawn}
	advance(startupLoadRequest(join, 3, initial))
	advance(startupLoadRequest(join, 0, initial))
	advance(roiCampaignNativePlayerFeedback(t, primary, 5, 2, true))
	state := main.activity.game.Snapshot().State
	if state["phase"] != "enter-clovis-bray" || state["scene"] != "slice-40" ||
		len(state["earnedStages"].(map[string]any)) != 0 || state["completed"] == true {
		t.Fatal("native Cortex admission borrowed Overwatch arrival credit", state)
	}
	life, ok := core.MissionAuthority[StorySensorKey{storyCommonRegistry, 16, 3}].(ActivityLifetimeState)
	if !ok || life.MapBubble != 5 || life.PhaseIndex != 0 || life.SpawnOverrideSlice != 40 || life.SpawnGroupName != chapter.InitialSpawn {
		t.Fatal("native Cortex entry lost its current map or authored group", life)
	}
	var armed int
	for key, authority := range core.MissionAuthority {
		if key.Key != roiDownloadCortex || key.Variant != 1 {
			continue
		}
		if squad, ok := authority.(SquadSensorState); ok && squad.DesiredMemberCounts != nil &&
			len(*squad.DesiredMemberCounts) != 0 && (*squad.DesiredMemberCounts)[0] == 1 {
			armed++
		}
	}
	if armed != 8 {
		t.Fatal("actual native startup omitted the opening Cabal", armed)
	}
	resolved, err := chapter.spec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	// The native corridor volume's dialogue trigger has no objective credit.
	arrival := StorySensorKey{roiDownloadMission, 29, 26}
	trigger := func(owner uint64) SelectedAccountRequest {
		t.Helper()
		body, err := toOrbisIncident.translate(triggerIncidentBody(t, owner, arrival))
		if err != nil {
			t.Fatal(err)
		}
		return NewSelectedAccountRequest(primary.serviceToken, SAIncident, body, 0)
	}
	advance(trigger(core.Join.Identity.CharacterKey))
	if state := main.activity.game.Snapshot().State; state["phase"] != "enter-clovis-bray" ||
		len(state["earnedStages"].(map[string]any)) != 0 {
		t.Fatal("a different map's native trigger earned arrival in the Cortex", state)
	}
	const overwatchGroup = 0xf285167a
	var requested SchemaBitWriter
	requested.WriteBit(true)
	writeWorldDelta(&requested, worldAuthority{Requested: &worldReference{bubbleReference: bubbleReference{
		Ordinal: 136, Index: 136, Hash: overwatchGroup, Kind: 1, Mode: 0,
	}}})
	advance(NewSelectedAccountRequest(join.ServiceToken, SAClientAuthoritativeDataUpdate, requested.Bytes(), 0))
	if state := main.activity.game.Snapshot().State; state["scene"] != "slice-40" || state["phase"] != "enter-clovis-bray" {
		t.Fatal("native Overwatch request earned arrival before entering the scene", state)
	}
	advance(movieCurrentRequest(join, 136, overwatchGroup))
	advance(roiCampaignNativePlayerFeedback(t, primary, 17, 3, false))
	if state := main.activity.game.Snapshot().State; state["scene"] != "slice-40" || state["phase"] != "enter-clovis-bray" {
		t.Fatal("native Overwatch Current/Ready earned arrival before Started", state)
	}
	advance(roiCampaignNativePlayerFeedback(t, primary, 17, 4, true))
	if state := main.activity.game.Snapshot().State; state["scene"] != "slice-136" || state["phase"] != "access-laboratory" ||
		state["earnedStages"].(map[string]any)["enter-clovis-bray"] != true || state["completed"] == true {
		t.Fatal("settled Overwatch transition did not stop at laboratory access", state)
	}
	var panel StorySensorKey
	for key, binding := range resolved[136].bindings {
		if binding.ID == "laboratory-access" {
			panel = key
		}
	}
	object, ok := core.MissionAuthority[panel].(ObjectInitialState)
	if panel.Variant != 4 || !ok || !object.Enabled || object.Generation <= 0 {
		t.Fatal("earned native arrival did not publish the managed laboratory interaction", object)
	}
	var overwatchCohorts int
	for key, authority := range core.MissionAuthority {
		if key.Key == roiDownloadPenthouse && key.Variant == 1 {
			if squad, ok := authority.(SquadSensorState); ok && squad.DesiredMemberCounts != nil &&
				len(*squad.DesiredMemberCounts) > 0 && (*squad.DesiredMemberCounts)[0] == 1 {
				overwatchCohorts++
			}
		}
	}
	if overwatchCohorts != 9 {
		t.Fatal("earned Overwatch arrival omitted the approach Cabal", overwatchCohorts)
	}
	advance(trigger(core.Join.Identity.CharacterKey))
	if current := core.MissionAuthority[panel].(ObjectInitialState); current.Generation != object.Generation ||
		main.activity.game.Snapshot().State["phase"] != "access-laboratory" {
		t.Fatal("duplicate arrival restarted or completed the laboratory interaction", current)
	}
}

func TestROIDownloadOverwatchReadyCannotBorrowEarlierScene(t *testing.T) {
	for _, name := range []string{"direct", "other-origin", "earlier-observation"} {
		t.Run(name, func(t *testing.T) {
			runtime, err := game.OpenDefinition(t.Context(), t.Name(), "owner", roiDownloadChapter().gameDefinition(), nil)
			if err != nil {
				t.Fatal(err)
			}
			serial := 0
			send := func(kind, scene string) {
				t.Helper()
				serial++
				state := runtime.Snapshot().State
				if err := runtime.Dispatch(t.Context(), game.Event{ID: fmt.Sprint(serial), Type: kind, Data: map[string]any{
					"id": scene, "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"],
				}}); err != nil {
					t.Fatal(err)
				}
			}
			send("activity.created", "")
			send("activity.ready", "")
			if name == "other-origin" {
				send("strike.scene.ready", "slice-0")
			}
			if name == "earlier-observation" {
				send("strike.scene.ready", "slice-40")
				send("strike.observation.restarted", "")
			}
			send("strike.scene.ready", "slice-136")
			if state := runtime.Snapshot().State; state["phase"] != "enter-clovis-bray" ||
				len(state["earnedStages"].(map[string]any)) != 0 {
				t.Fatal("Overwatch readiness borrowed an absent current Cortex scene", state)
			}
		})
	}
}

func TestROIDownloadOpeningCortexPrecedesOverwatch(t *testing.T) {
	raw, err := os.ReadFile("../../../progress_logs/ps4-port/roi-download-cortex-start-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	var source struct {
		Initial    int32  `json:"initial_slice"`
		Next       int32  `json:"next_slice"`
		Group      string `json:"selected_group"`
		Candidates []struct {
			Group      string    `json:"group"`
			Count      int       `json:"count"`
			Projection []float64 `json:"relative_to_first_contact_forward_projection"`
		} `json:"negative_candidates"`
		Population []string `json:"opening_population"`
	}
	if err := json.Unmarshal(raw, &source); err != nil {
		t.Fatal(err)
	}
	if source.Initial != 40 || source.Next != 136 || len(source.Candidates) != 5 {
		t.Fatal("missing independent Cortex/Overwatch source join")
	}
	for _, candidate := range source.Candidates {
		if candidate.Group == source.Group && candidate.Count != 3 {
			t.Fatal("opening lost its authored fireteam points")
		}
		for _, distance := range candidate.Projection {
			if (candidate.Group == source.Group) != (distance < 0) {
				t.Fatal("opening group no longer uniquely precedes first contact")
			}
		}
	}
	group, err := strconv.ParseUint(source.Group, 16, 32)
	if err != nil {
		t.Fatal(err)
	}
	chapter := roiDownloadChapter()
	definition := chapter.definition()
	if definition.Global.InitialInsertion != source.Initial || definition.Global.InitialSpawnHash != uint32(group) ||
		definition.Adapter.Startup.Playable.Index != source.Initial || chapter.Stages[0].Map*8 != source.Next {
		t.Fatal("Download bypassed the opening Cortex or changed its real Overwatch objective")
	}
	state := map[string]any{"stageIndex": float64(0), "phase": "enter-clovis-bray", "scene": "slice-40", "interactionRevision": float64(1)}
	commands, err := chapter.effects(game.Command{Type: "encounter.activate", Objective: "current"}, state)
	if err != nil {
		t.Fatal(err)
	}
	armed := map[string]bool{}
	for _, command := range commands {
		if command.Registry != roiDownloadCortex || command.Family != 1 {
			continue
		}
		quota, ok := command.State.(SquadSensorState)
		if !ok || quota.DesiredMemberCounts == nil || len(*quota.DesiredMemberCounts) == 0 ||
			quota.AIObjective == nil || quota.AIObjective.Index != 2 || quota.Unknown68 == nil || *quota.Unknown68 != 4 ||
			quota.ObjectiveAttachment == nil || *quota.ObjectiveAttachment != 2 {
			t.Fatal("opening Cabal lost its authored demand/routing", command.Name)
		}
		for _, amount := range *quota.DesiredMemberCounts {
			if amount != 1 {
				t.Fatal("opening demand invented extra alternatives")
			}
		}
		armed[command.Name] = true
	}
	for _, name := range source.Population {
		if !armed[name] {
			t.Fatal("omitted opening Cabal", name)
		}
	}
	if len(armed) != len(source.Population) {
		t.Fatal("unexpected opening population")
	}
	if len(chapter.TransitPopulation(&chapter.Stages[1], 40)) != 0 || len(chapter.TransitPopulation(&chapter.Stages[0], 136)) != 0 {
		t.Fatal("Cortex opening population leaked to a later stage/map")
	}
}

func TestROIDownloadShaftMovesItsOwnLeafAfterConsoleUse(t *testing.T) {
	chapter := roiDownloadChapter()
	leaf := StorySensorKey{Key: roiDownloadAtrium, Variant: 22, Index: 23}
	drop := StorySensorKey{Key: roiDownloadMission, Variant: 29, Index: 27}
	core := &selectedAccountCore{MissionAuthority: map[StorySensorKey]missionSensorState{leaf: DeviceControllerState{}}}
	earned := map[string]any{}
	state := map[string]any{"stageIndex": float64(3), "interactionRevision": float64(10),
		"scene": "slice-0", "earnedStages": earned}

	project := func(mode string, target float32, revision int16, expectDrop bool) {
		t.Helper()
		commands, err := chapter.effects(game.Command{Type: "encounter.activate", Objective: mode}, state)
		if err != nil {
			t.Fatal(err)
		}
		var leaves, drops int
		for _, command := range commands {
			if command.Family != 22 && command.Family != 29 {
				continue
			}
			key, err := command.sensorKey(chapter.Catalog)
			if err != nil {
				t.Fatal(err)
			}
			switch key {
			case leaf:
				leaves++
				if command.Role != 1 || command.Restart || len(command.DeviceTargets) != 1 ||
					command.DeviceTargets[0] != (DeviceChannelTarget{Channel: 0, Target: target}) {
					t.Fatal("shaft leaf lost its scoped interpolated motion", command)
				}
				applied, err := core.deviceTargetState(key, command.DeviceTargets)
				if err != nil {
					t.Fatal(err)
				}
				want := DeviceControllerState{Channels: [3]DeviceControllerChannel{{Target: target, Revision: revision}}}
				if applied != want {
					t.Fatal("shaft target changed unrelated channels or motion revision", applied)
				}
				core.MissionAuthority[key] = applied
			case drop:
				drops++
				if trigger, ok := command.State.(TriggerInitialState); !ok || trigger.Enabled != expectDrop {
					t.Fatal("physical drop trigger differs from the current objective", command)
				}
			}
		}
		if leaves != 1 || drops != 1 {
			t.Fatal("shaft leaf and physical drop trigger require distinct authority", leaves, drops)
		}
	}

	project("current", 0, 1, false)
	earned["open-elevator-shaft"] = true
	state["stageIndex"], state["interactionRevision"] = float64(4), float64(11)
	project("current", 1, 2, true)
	project("retry", 1, 2, true)
	core.MissionAuthority[leaf] = DeviceControllerState{}
	project("retry", 1, 1, true)
}

func TestROIDownloadArchivePopulationsUseSeparateFloors(t *testing.T) {
	chapter := roiDownloadChapter()
	// F3:5's installed selector/row pairs for sets 45/93/92/35/34 upstairs
	// and sets 41/42/39/43/44 in the lower engineering area.
	for _, tc := range []struct {
		phase string
		stage int
		want  map[int][2]int32
	}{
		{"approach", 3, map[int][2]int32{7: {1, 0}, 8: {3, 1}, 9: {2, 2}, 10: {5, 3}, 11: {4, 4}}},
		{"drop", 4, nil},
		{"archives", 5, map[int][2]int32{12: {11, 9}, 13: {12, 10}, 14: {9, 7}, 15: {13, 11}, 16: {14, 12}}},
	} {
		t.Run(tc.phase, func(t *testing.T) {
			state := map[string]any{"stageIndex": float64(tc.stage), "scene": "slice-0",
				"interactionRevision": float64(tc.stage + 10)}
			commands, err := chapter.effects(game.Command{Type: "encounter.activate", Objective: "current"}, state)
			if err != nil {
				t.Fatal(err)
			}
			seen := make(map[int]bool)
			for _, command := range commands {
				if command.Family != 1 {
					continue
				}
				key, err := command.sensorKey(chapter.Catalog)
				if err != nil {
					t.Fatal(err)
				}
				route, expected := tc.want[key.Index]
				quota, typed := command.State.(SquadSensorState)
				if key.Key != roiDownloadAtrium || !expected || seen[key.Index] || !typed || quota.AIObjective == nil ||
					*quota.AIObjective != (SensorReference{Registry: roiDownloadAtrium, Family: 3, Index: 5}) ||
					quota.Unknown68 == nil || *quota.Unknown68 != route[0] || quota.ObjectiveAttachment == nil ||
					*quota.ObjectiveAttachment != route[1] || quota.DesiredMemberCounts == nil {
					t.Fatal("Atrium squad projected outside its physical floor", key, command)
				}
				for _, count := range *quota.DesiredMemberCounts {
					if count != 1 {
						t.Fatal("Atrium routing changed the authored category demand", key, quota)
					}
				}
				seen[key.Index] = true
			}
			if len(seen) != len(tc.want) {
				t.Fatal("Atrium population incomplete", seen)
			}
			if tc.stage != 5 {
				return
			}
			witnesses := chapter.Stages[tc.stage].Witnesses
			if len(witnesses) != len(tc.want) {
				t.Fatal("archive clear must require precisely the lower engineering groups", witnesses)
			}
			for _, witness := range witnesses {
				key, err := (storySensorCommand{Role: 1, Registry: witness.Registry, Name: witness.Name, Family: witness.Family}).sensorKey(chapter.Catalog)
				if err != nil || witness.Type != "squad" || !seen[key.Index] {
					t.Fatal("archive clear borrowed an approach witness", witness, err)
				}
			}
		})
	}
}
