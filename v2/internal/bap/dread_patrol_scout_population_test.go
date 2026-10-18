package bap

import (
	"context"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func dreadPatrolScoutHasDemand(state SquadSensorState) bool {
	if state.DesiredMemberCounts == nil {
		return false
	}
	for _, count := range *state.DesiredMemberCounts {
		if count > 0 {
			return true
		}
	}
	return false
}

func TestDreadPatrolScoutPopulationJoinsExactPrivateHullSource(t *testing.T) {
	var source struct {
		Scenario       string
		StateHash      string   `json:"state_hash"`
		PrivateObjects []string `json:"private_objects"`
		Candidates     []struct {
			Key, Name string
			Index     int
			Members   []publicSquadMember
		}
		Controllers []struct {
			Key, Name, Object string
			Variant, Index    int
			Groups            []int  `json:"resource_groups"`
			DescriptorHex     string `json:"descriptor_hex"`
			AI                struct {
				Policies []struct{ Row, Selector int }
			}
		}
	}
	blob, err := os.ReadFile("testdata/dread-patrol-scout-population-source.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(blob, &source); err != nil {
		t.Fatal(err)
	}
	if source.Scenario != "812700e8" || source.StateHash != "db741359" || len(source.Controllers) != 4 || len(source.Candidates) != 2 {
		t.Fatal("scouting source belongs to another activity or slice")
	}
	scene, err := destinationPackageScene("dread-patrol", 8)
	if err != nil {
		t.Fatal(err)
	}
	for _, controller := range source.Controllers {
		if controller.Key != "4e8d6ed0" || !reflect.DeepEqual(controller.Groups, []int{2}) {
			t.Fatal("private skirmish was borrowed from shared group1", controller)
		}
		raw, err := hex.DecodeString(controller.DescriptorHex)
		if err != nil || len(raw) != 80 || binary.BigEndian.Uint32(raw[36:]) != 0x4e8d6ed0 ||
			binary.BigEndian.Uint32(raw[40:]) != uint32(controller.Variant)<<24|uint32(controller.Index) {
			t.Fatal("source controller descriptor changed", err)
		}
		sensor, err := scene.sensorNamed(controller.Key, controller.Name, controller.Variant)
		if err != nil || sensor.Index != controller.Index {
			t.Fatal("serving roster lost an exact private source binding", controller, err)
		}
		if controller.Variant == 3 && (len(controller.AI.Policies) != 1 || controller.AI.Policies[0].Selector != 1 || controller.AI.Policies[0].Row != 0) {
			t.Fatal("scout route became an ambiguous policy choice")
		}
	}
	for _, candidate := range source.Candidates {
		members, err := missionSquadMembers("dread-patrol", scene, 0x4e8d6ed0, candidate.Name)
		if err != nil || len(members) != 1 || !reflect.DeepEqual(members, candidate.Members) || len(members[0].Alternatives[0]) != 1 {
			t.Fatal("source category was omitted or candidate alternatives became counts", candidate.Name, err)
		}
	}
	scenes, err := dreadPatrolSpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	for _, index := range []int{10, 18, 19, 48, 49, 61, 70} {
		if binding := scenes[8].bindings[StorySensorKey{0x4e8d6ed0, 1, index}]; binding.ID != "" {
			t.Fatal("scout policy silently included champion, dropship or alternate camp", index)
		}
	}
}

func TestDreadPatrolScoutPopulationActualAdapterFiniteLifetimeAndSnapshot(t *testing.T) {
	d := dreadPatrolDefinition()
	scene, err := destinationPackageScene(d.Catalog, 8)
	if err != nil {
		t.Fatal(err)
	}
	core := &selectedAccountCore{Catalog: d.Catalog, Selection: dreadPatrolSelection,
		Definition: d.Global, Role: SelectedAccountPrimaryStream}
	if err := d.Mission.InitializeScene(core, scene); err != nil {
		t.Fatal(err)
	}
	activity := &activityInstance{kind: d.Kind}
	session := &Session{selectedCore: core, selectedCoreOwned: true, activity: activity,
		restorationSocket: 1, outbound: make(chan outboundBatch, 1), conn: &storyPartialWriteConn{},
		cryptoReady: true, crypto: newSessionCryptoFromPlaintext(sessionPlaintext())}
	activity.sockets[0] = session
	keys := []StorySensorKey{{0x4e8d6ed0, 1, 32}, {0x4e8d6ed0, 1, 59}}
	var liveGeneration uint32
	for _, step := range []struct {
		id        string
		beacon    bool
		cleared   bool
		completed bool
		want      []bool
	}{
		{"unearned", false, false, false, []bool{false, false}},
		{"scout", true, false, false, []bool{true, true}},
		{"repeated-presence", true, false, false, []bool{true, true}},
		{"restored-clear", true, true, false, []bool{false, true}},
		{"completed", true, true, true, []bool{false, false}},
	} {
		state := map[string]any{"scene": "hull", "phase": "scout", "scoutRevision": float64(2),
			"beacons": []any{step.beacon, false, false}, "completed": step.completed,
			"scoutClears": map[string]any{"scout:sp_enc_ca_plateau_e._squad[0]": step.cleared}}
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		done := make(chan error, 1)
		effect := "current"
		if step.id == "unearned" {
			// Actual scene.ready calls restore(true) before the first beacon.
			effect = "retry"
		}
		go func() {
			done <- d.Mission.Project(ctx, activity, game.Command{ID: step.id, Type: "encounter.activate", Objective: effect}, state)
		}()
		batch := nextStoryBatch(t, ctx, session)
		if err := finishStoryBatch(session, batch); err != nil {
			cancel()
			t.Fatal(err)
		}
		if err := <-done; err != nil {
			cancel()
			t.Fatal(err)
		}
		cancel()
		for index, key := range keys {
			squad, ok := core.MissionAuthority[key].(SquadSensorState)
			if !ok || dreadPatrolScoutHasDemand(squad) != step.want[index] || squad.Generation == nil {
				t.Fatal("finite scout demand changed", step.id, key, squad)
			}
			if index == 0 && step.id == "scout" {
				liveGeneration = *squad.Generation
			} else if index == 0 && step.id == "repeated-presence" && *squad.Generation != liveGeneration {
				t.Fatal("scout occupancy restarted finite actors")
			}
		}
		body, err := core.destinationSensorSnapshot(8, true)
		if err != nil {
			t.Fatal("actual scout population snapshot", err)
		}
		if _, err := parseSensorInitializationRecords(body); err != nil {
			t.Fatal(err)
		}
	}
}
