package bap

import (
	"maps"
	"math"
	"testing"
)

func TestAuthoredQuestTerminalAfterQuotaRequiresDurableCurrentProof(t *testing.T) {
	t.Parallel()
	key := StorySensorKey{chamberNightRitual, 1, 29}
	binding := resolvedStrikeBinding{authoredStrikeBinding: authoredStrikeBinding{ID: "telthor", Registry: key.Key, Name: "sq_minibosses", Family: 1, QuestCombatantHash: 0x1ba8ebe4, QuestTerminalAfterQuota: true}, key: key}
	scene := resolvedStrikeScene{authoredStrikeScene: authoredStrikeScene{ID: "grave"}, bindings: map[StorySensorKey]resolvedStrikeBinding{key: binding}}
	demand := SquadSensorState{Generation: resourcePointer(uint32(7)), DesiredMemberCounts: resourcePointer([]int16{0})}
	witness := map[string]any{"cleared": true, "authorityGeneration": float64(7), "generation": float64(7), "completedGeneration": float64(7), "sequence": float64(5)}
	for _, sample := range []struct {
		name   string
		change func(*resolvedStrikeScene, *SquadSensorState, map[string]any, map[string]any)
		want   bool
	}{
		{name: "current-received-completion", want: true},
		{name: "missing-optin", change: func(s *resolvedStrikeScene, _ *SquadSensorState, _ map[string]any, _ map[string]any) {
			b := s.bindings[key]
			b.QuestTerminalAfterQuota = false
			s.bindings[key] = b
		}},
		{name: "zero-constructor", change: func(_ *resolvedStrikeScene, d *SquadSensorState, _ map[string]any, _ map[string]any) {
			d.Generation = resourcePointer(uint32(0))
		}},
		{name: "missing-generation", change: func(_ *resolvedStrikeScene, d *SquadSensorState, _ map[string]any, _ map[string]any) {
			d.Generation = nil
		}},
		{name: "overflow-generation", change: func(_ *resolvedStrikeScene, d *SquadSensorState, _ map[string]any, _ map[string]any) {
			d.Generation = resourcePointer(uint32(0x80000000))
		}},
		{name: "empty-demand", change: func(_ *resolvedStrikeScene, d *SquadSensorState, _ map[string]any, _ map[string]any) {
			d.DesiredMemberCounts = resourcePointer([]int16{})
		}},
		{name: "negative-demand", change: func(_ *resolvedStrikeScene, d *SquadSensorState, _ map[string]any, _ map[string]any) {
			d.DesiredMemberCounts = resourcePointer([]int16{-1})
		}},
		{name: "no-clear", change: func(_ *resolvedStrikeScene, _ *SquadSensorState, _ map[string]any, w map[string]any) {
			delete(w, "cleared")
		}},
		{name: "no-received-generation", change: func(_ *resolvedStrikeScene, _ *SquadSensorState, _ map[string]any, w map[string]any) {
			delete(w, "generation")
		}},
		{name: "wrong-generation", change: func(_ *resolvedStrikeScene, _ *SquadSensorState, _ map[string]any, w map[string]any) {
			w["generation"] = float64(6)
		}},
		{name: "new-allocation", change: func(_ *resolvedStrikeScene, d *SquadSensorState, _ map[string]any, _ map[string]any) {
			d.Generation = resourcePointer(uint32(8))
		}},
		{name: "unqualified-authority", change: func(_ *resolvedStrikeScene, _ *SquadSensorState, _ map[string]any, w map[string]any) {
			w["authorityGeneration"] = float64(6)
		}},
		{name: "partial-without-completion", change: func(_ *resolvedStrikeScene, _ *SquadSensorState, _ map[string]any, w map[string]any) {
			delete(w, "completedGeneration")
		}},
		{name: "foreign-completion", change: func(_ *resolvedStrikeScene, _ *SquadSensorState, _ map[string]any, w map[string]any) {
			w["completedGeneration"] = float64(6)
		}},
		{name: "restart-sequence", change: func(_ *resolvedStrikeScene, _ *SquadSensorState, _ map[string]any, w map[string]any) {
			w["sequence"] = float64(0)
		}},
		{name: "negative-sequence", change: func(_ *resolvedStrikeScene, _ *SquadSensorState, _ map[string]any, w map[string]any) {
			w["sequence"] = float64(-1)
		}},
		{name: "fractional-sequence", change: func(_ *resolvedStrikeScene, _ *SquadSensorState, _ map[string]any, w map[string]any) {
			w["sequence"] = float64(1.5)
		}},
		{name: "nan-sequence", change: func(_ *resolvedStrikeScene, _ *SquadSensorState, _ map[string]any, w map[string]any) {
			w["sequence"] = math.NaN()
		}},
		{name: "overflow-sequence", change: func(_ *resolvedStrikeScene, _ *SquadSensorState, _ map[string]any, w map[string]any) {
			w["sequence"] = float64(0x100000000)
		}},
		{name: "wrong-type", change: func(_ *resolvedStrikeScene, _ *SquadSensorState, _ map[string]any, w map[string]any) {
			w["completedGeneration"] = "7"
		}},
		{name: "foreign-scene", change: func(_ *resolvedStrikeScene, _ *SquadSensorState, s map[string]any, _ map[string]any) {
			s["scene"] = "temple"
		}},
		{name: "interrupted", change: func(_ *resolvedStrikeScene, _ *SquadSensorState, s map[string]any, _ map[string]any) {
			s["interrupted"] = true
		}},
		{name: "completed", change: func(_ *resolvedStrikeScene, _ *SquadSensorState, s map[string]any, _ map[string]any) {
			s["completed"] = true
		}},
		{name: "retry-cleared-observations", change: func(_ *resolvedStrikeScene, _ *SquadSensorState, s map[string]any, _ map[string]any) {
			s["squads"] = map[string]any{}
		}},
		{name: "ambiguous-matches", change: func(s *resolvedStrikeScene, _ *SquadSensorState, _ map[string]any, _ map[string]any) {
			other := binding
			other.key.Index++
			s.bindings[other.key] = other
		}},
	} {
		t.Run(sample.name, func(t *testing.T) {
			current := scene
			current.bindings = maps.Clone(scene.bindings)
			allocation := demand
			observed := maps.Clone(witness)
			state := map[string]any{"scene": "grave", "squads": map[string]any{"telthor": observed}}
			if sample.change != nil {
				sample.change(&current, &allocation, state, observed)
			}
			authority := map[StorySensorKey]missionSensorState{key: allocation}
			if sample.name == "ambiguous-matches" {
				other := key
				other.Index++
				authority[other] = allocation
			}
			got, generation, ok := authoredStrikeQuestCombatant(current, authority, state, 0x1ba8ebe4)
			if ok != sample.want || ok && (got.ID != "telthor" || generation != 7) {
				t.Fatal("post-quota terminal crossed durable ownership", ok, generation, got)
			}
		})
	}
	// The default positive-demand path remains independent of the new opt-in.
	binding.QuestTerminalAfterQuota = false
	scene.bindings[key] = binding
	demand.DesiredMemberCounts = resourcePointer([]int16{1})
	if _, _, ok := authoredStrikeQuestCombatant(scene, map[StorySensorKey]missionSensorState{key: demand}, nil, 0x1ba8ebe4); !ok {
		t.Fatal("positive-demand default changed")
	}
}

func TestAuthoredQuestTerminalAfterQuotaBindingIsNarrow(t *testing.T) {
	t.Parallel()
	for _, sample := range []struct {
		name   string
		family int
		hash   uint32
		role   int
	}{
		{"actor", 2, 0x1ba8ebe4, 1}, {"no-name", 1, 0, 1}, {"empty-name", 1, EmptyDefinitionHash, 1}, {"world-role", 1, 0x1ba8ebe4, 2},
	} {
		t.Run(sample.name, func(t *testing.T) {
			spec := chamberNightSpec()
			spec.Scenes = []authoredStrikeScene{{ID: "grave", Index: 88, Bindings: []authoredStrikeBinding{{ID: "invalid", Registry: chamberNightRitual, Name: "sq_minibosses", Family: sample.family, Role: sample.role, QuestCombatantHash: sample.hash, QuestTerminalAfterQuota: true}}}}
			if _, err := spec.resolve(); err == nil {
				t.Fatal("invalid opt-in binding accepted")
			}
		})
	}
}

func TestAuthoredQuestTerminalAfterQuotaInventoryPreservesOptin(t *testing.T) {
	t.Parallel()
	inventory, err := OfflineMissionInventory()
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, mission := range inventory {
		for _, scene := range mission.Scenes {
			for _, binding := range scene.Bindings {
				if !binding.QuestTerminalAfterQuota {
					continue
				}
				if mission.Kind != "chamber-night" || scene.ID != "grave" || binding.ID != "telthor" || binding.Registry != "d53aaa20" || binding.Index != 29 || binding.Family != 1 || binding.QuestCombatantHash != "1ba8ebe4" {
					t.Fatal("opt-in leaked to another source", mission.Kind, scene.ID, binding)
				}
				count++
			}
		}
	}
	if count != 1 {
		t.Fatal("offline inventory lost exact singleton opt-in", count)
	}
}
