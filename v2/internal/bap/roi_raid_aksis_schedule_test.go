package bap

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func roiRaidAksisScheduleState() map[string]any {
	return map[string]any{
		"started": true, "sceneEpoch": float64(7), "phase": "guard-boss",
		"aksis": map[string]any{
			"stage": "charges", "cycle": float64(0), "stun": float64(0), "impacts": float64(3),
			"empowermentRevision": float64(1), "stunnedRevision": float64(0),
			"empowermentAssignments": map[string]any{"1": map[string]any{
				"status": "published", "epoch": float64(7), "cycle": float64(0), "stun": float64(0),
				"players": []any{map[string]any{"id": "actual-solo-owner", "life": float64(1)}},
			}},
			"shieldChargeObservation": map[string]any{
				"epoch": float64(7), "cycle": float64(0), "impacts": float64(3),
				"actor": "3b251237:2:93", "actorGeneration": float64(4),
				"source": "native-projectile", "generation": float64(4), "sequence": float64(3), "at": float64(100),
			},
		},
		"observations": map[string]any{"id:charge-impact/native-projectile": map[string]any{
			"generation": float64(4), "sequence": float64(3), "at": float64(100),
		}},
	}
}

func cloneROIRaidScheduleState(t *testing.T, state map[string]any) map[string]any {
	t.Helper()
	encoded, err := json.Marshal(state)
	if err != nil {
		t.Fatal(err)
	}
	var result map[string]any
	if err := json.Unmarshal(encoded, &result); err != nil {
		t.Fatal(err)
	}
	return result
}

func TestROIRaidAksisScheduleNeedsAcceptedActualBossChargeAndPublishedEmpowerment(t *testing.T) {
	for _, trial := range []struct {
		name   string
		mutate func(map[string]any, map[string]any)
	}{
		{"no-charge-cursor", func(_ map[string]any, a map[string]any) { delete(a, "shieldChargeObservation") }},
		{"no-accepted-ledger", func(s, _ map[string]any) { delete(s, "observations") }},
		{"foreign-actor", func(_ map[string]any, a map[string]any) {
			a["shieldChargeObservation"].(map[string]any)["actor"] = "another-boss"
		}},
		{"old-boss-generation", func(_ map[string]any, a map[string]any) {
			a["shieldChargeObservation"].(map[string]any)["actorGeneration"] = float64(3)
		}},
		{"changed-sequence", func(_ map[string]any, a map[string]any) {
			a["shieldChargeObservation"].(map[string]any)["sequence"] = float64(4)
		}},
		{"old-cycle", func(_ map[string]any, a map[string]any) {
			a["shieldChargeObservation"].(map[string]any)["cycle"] = float64(1)
		}},
		{"only-two-impacts", func(_ map[string]any, a map[string]any) { a["impacts"] = float64(2) }},
		{"unpublished", func(_ map[string]any, a map[string]any) {
			a["empowermentAssignments"].(map[string]any)["1"].(map[string]any)["status"] = "prepared"
		}},
		{"already-stunned-revision", func(_ map[string]any, a map[string]any) { a["stunnedRevision"] = float64(1) }},
		{"old-epoch", func(s, _ map[string]any) { s["sceneEpoch"] = float64(8) }},
		{"interrupted", func(s, _ map[string]any) { s["interrupted"] = true }},
		{"completed", func(s, _ map[string]any) { s["completed"] = true }},
		{"final-stand", func(_ map[string]any, a map[string]any) { a["stage"] = "final-stand" }},
	} {
		t.Run(trial.name, func(t *testing.T) {
			state := roiRaidAksisScheduleState()
			trial.mutate(state, state["aksis"].(map[string]any))
			if got := roiRaidAksisScheduleDecision(game.Snapshot{ID: "earned-instance", State: state}, 1000, 4); got != nil {
				t.Fatal("unearned or stale precondition scheduled a teleport", got)
			}
		})
	}
	state := roiRaidAksisScheduleState()
	before := cloneROIRaidScheduleState(t, state)
	first := roiRaidAksisScheduleDecision(game.Snapshot{ID: "earned-instance", State: state}, 1000, 4)
	if first == nil || first.Type != "roi.aksis.teleport" || first.Data["deadline"] != int64(6000) || !reflect.DeepEqual(before, state) {
		t.Fatal("qualified solo state did not produce a pure bounded teleport decision", first)
	}
	if second := roiRaidAksisScheduleDecision(game.Snapshot{ID: "earned-instance", State: state}, 1000, 4); !reflect.DeepEqual(first, second) {
		t.Fatal("retry reselected or changed the frozen decision")
	}
}

func TestROIRaidAksisScheduleContainmentSelectsOnlyDistinctRoundTargets(t *testing.T) {
	for round, count := range []int{2, 3, 7} {
		state := map[string]any{"started": true, "phase": "guard", "sceneEpoch": float64(7),
			"containment": map[string]any{"round": float64(round), "stage": "cannons", "nodes": map[string]any{}}}
		snapshot := game.Snapshot{ID: "earned-instance", State: state}
		event := roiRaidAksisScheduleDecision(snapshot, 1000, 0)
		if event == nil || event.Type != "roi.containment.targets" {
			t.Fatal("ready containment did not select targets")
		}
		nodes := event.Data["nodes"].([]int)
		if len(nodes) != count || len(slices.Compact(slices.Clone(nodes))) != count || nodes[0] < 0 || nodes[len(nodes)-1] > 6 {
			t.Fatal("round selected an invalid distinct source subset", nodes)
		}
		state["containment"].(map[string]any)["targets"] = nodes
		if event := roiRaidAksisScheduleDecision(snapshot, 2000, 0); event != nil {
			t.Fatal("restore reselected an existing round", event)
		}
	}
}

func TestROIRaidAksisScheduleDamageUsesOriginalBackReceiptAndCutoff(t *testing.T) {
	for _, stun := range []int{1, 2, 3} {
		state := roiRaidAksisScheduleState()
		value := state["aksis"].(map[string]any)
		value["stage"], value["stun"], value["position"] = "damage", float64(stun), float64(2)
		value["stunnedRevision"], value["empowermentRevision"] = float64(stun), float64(stun+1)
		value["empowermentAssignments"] = map[string]any{fmt.Sprint(stun + 1): map[string]any{
			"status": "published", "epoch": float64(7), "cycle": float64(0), "stun": float64(stun), "players": []any{"actual-owner"},
		}}
		duration := game.ROIRaidAksisShortDamageMillis
		if stun == 3 {
			duration = game.ROIRaidAksisLongDamageMillis
		}
		window := map[string]any{"epoch": float64(7), "cycle": float64(0), "stun": float64(stun),
			"source": "aksis/back/source/join", "generation": float64(4), "sequence": float64(5), "at": float64(1000)}
		value["damageWindow"], value["damageDeadline"] = window, float64(1000+duration)
		state["observations"].(map[string]any)["id:aksis-stun/aksis/back/source/join"] = map[string]any{
			"generation": float64(4), "sequence": float64(5), "at": float64(1000),
		}
		snapshot := game.Snapshot{ID: "earned-instance", State: state}
		if event := roiRaidAksisScheduleDecision(snapshot, 999+duration, 4); event != nil {
			t.Fatal("damage window ended before its actual back-use deadline")
		}
		event := roiRaidAksisScheduleDecision(snapshot, 90000, 4)
		if event == nil || event.Data["atUnixMilli"] != 1000+duration {
			t.Fatal("late wakeup extended or lost the original damage cutoff", event)
		}
		if stun < 3 {
			if event.Type != "roi.aksis.teleport" || event.Data["position"] == 2 || event.Data["deadline"] != 1000+duration+game.ROIRaidAksisStunWindowMillis {
				t.Fatal("later teleport repeated the last position or retimed the back window", event)
			}
		} else if event.Type != "roi.aksis.density" || event.Data["deadline"] != 1000+duration+game.ROIRaidAksisDensityWindowMillis {
			t.Fatal("third real stun did not schedule density at the original cutoff", event)
		}
		window["generation"] = float64(3)
		if event := roiRaidAksisScheduleDecision(snapshot, 90000, 4); event != nil {
			t.Fatal("replacement boss borrowed an old back-use timer")
		}
	}
}
