package bap

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

var restorationBindings = sync.OnceValues(func() (map[string]StorySensorKey, error) {
	result := map[string]StorySensorKey{}
	for _, binding := range []struct {
		id, scene, registry, name string
		family                    int
	}{
		{"ship", "ae426d94", "d7f68da0", "obj_placement_m0_5_o1._object", 4},
		{"network", "ae426d94", "d7f68da0", "obj_placement_m0_5_o2._object", 4},
		{"dock_entry", "d3ee6535", "7556a7bb", "pt_final_fallback", 29},
		{"dock_5", "d3ee6535", "7556a7bb", "sq_amb_fallen_north_2", 1},
		{"dock_6", "d3ee6535", "7556a7bb", "sq_amb_fallen_south_1", 1},
		{"archon_2", "d3ee6535", "b41e2f1d", "sq_amb_fallen_ultra", 1},
		{"archon_4", "d3ee6535", "b41e2f1d", "sq_amb_fallen_vandal_1", 1},
		{"archon_6", "d3ee6535", "b41e2f1d", "sq_amb_fallen_vandal_2", 1},
		{"archon_8", "d3ee6535", "b41e2f1d", "sq_amb_fallen_vandal_3", 1},
	} {
		scene, err := packageScene("restoration", binding.scene)
		if err != nil {
			return nil, err
		}
		def, err := scene.sensorNamed(binding.registry, binding.name, binding.family)
		if err != nil {
			return nil, err
		}
		result[binding.id], err = def.sensorKey()
		if err != nil {
			return nil, err
		}
	}
	return result, nil
})

// Inputs are scoped to the admitted stream and decoded in full before they can
// change mission state. Resource names are local to Restoration's package.
func (a *activityInstance) restorationMissionInput(ctx context.Context, s *Session, req SelectedAccountRequest) error {
	bindings, err := restorationBindings()
	if err != nil {
		return err
	}
	if err := a.missionCombatInput(ctx, s, req); err != nil {
		return err
	}
	phase, _ := a.game.Snapshot().State["phase"].(string)
	owns := func(owner uint64) bool {
		parts := strings.SplitN(a.owner, "/", 2)
		if len(parts) != 2 || s.server == nil || s.server.Store == nil {
			return false
		}
		character, err := s.server.Store.Character(ctx, parts[1])
		return err == nil && character.AccountID == parts[0] && character.RuntimeKeyHex == fmt.Sprintf("%016x", owner)
	}

	schema := req.Marshal()[21:]
	var events []game.Event
	switch req.Kind {
	case SAIncident:
		x, err := DecodeStoryIncident(schema)
		if err != nil {
			return nil
		}
		if s.restorationSocket == 2 && (phase == "crash_site" || phase == "access_cosmodrome_network") && len(x.Events) == 1 && len(x.Arguments) == 0 {
			id := x.Events[0]
			if (id == 2934 && len(x.Payload) == 13 || id == 2805 && len(x.Payload) == 58) && owns(readMSBUintBits(x.Payload, 35, 64)) {
				events = append(events, game.Event{ID: fmt.Sprintf("%s/incident/%d", phase, id), Type: "interaction.evidence", Data: map[string]any{"incident": id}})
			}
		}
		if s.restorationSocket == 1 && phase == "find_warp_drive" {
			owner, key, err := DecodeSensorIncident2665(x)
			if err == nil && key == bindings["dock_entry"] && owns(owner) {
				events = append(events, game.Event{ID: "dock/entry", Type: "sensor.signal", Data: map[string]any{"sensor": "dock_entry"}})
			}
		}
	case SAKind06:
		x, err := DecodeStorySense(schema)
		if err != nil || x.Prefix != 0 {
			return nil
		}
		for _, r := range x.Records {
			if s.restorationSocket == 2 {
				ghost := r
				if phase == "access_cosmodrome_network" && r.Sensor == bindings["network"] {
					ghost.Sensor = bindings["ship"] // same complete interaction schema, distinct authored endpoint
				}
				if (phase == "crash_site" && r.Sensor == bindings["ship"] || phase == "access_cosmodrome_network" && r.Sensor == bindings["network"]) && restorationGhostSense(ghost) {
					events = append(events, game.Event{ID: fmt.Sprintf("%s/sense/%d", phase, r.Sequence), Type: "interaction.evidence", Data: map[string]any{"sensor": true}})
				}
			}
			if s.restorationSocket != 1 || r.Sensor.Variant != 1 || r.Sequence == 0 {
				continue
			}
			name := ""
			for id, key := range bindings {
				if r.Sensor == key {
					name = id
					break
				}
			}
			state, ok := r.NativeFields[7]
			if name != "" && ok {
				events = append(events, game.Event{ID: fmt.Sprintf("group/%s/%d", name, r.Sequence), Type: "encounter.state", Data: map[string]any{"group": name, "state": state, "sequence": r.Sequence}})
			}
		}
	}
	for _, event := range events {
		if event.Type == "interaction.evidence" {
			event.Data["atUnixMilli"] = time.Now().UnixMilli()
		}
		if event.Type == "encounter.state" {
			current, _ := a.game.Snapshot().State["phase"].(string)
			group, _ := event.Data["group"].(string)
			if !(current == "dock_combat" && strings.HasPrefix(group, "dock_") || current == "archon_combat" && strings.HasPrefix(group, "archon_")) {
				continue
			}
		}
		if err := a.game.Dispatch(ctx, event); err != nil {
			return err
		}
	}
	return a.drain(ctx)
}

func init() {
	for command, rows := range map[string][]storyProjectionRow{
		"objective.complete/restoration_network":     {{1, 3265, 1070}, {2, 3268, 84}, {2, 3273, 63}, {2, 3311, 84}},
		"objective.activate/restoration_warp_drive":  {{1, 3317, 207}, {1, 3317, 58}, {1, 3325, 350}, {2, 3403, 107}},
		"encounter.activate/restoration_dock_entry":  {{1, 3670, 80}},
		"encounter.activate/restoration_archon":      {{1, 4098, 45}, {1, 4103, 95}, {1, 4103, 350}, {1, 4118, 73}},
		"objective.activate/restoration_archon":      {{1, 4133, 36}, {1, 4158, 1116}},
		"encounter.activate/restoration_archon_wave": {{1, 4133, 64}, {1, 4146, 122}, {1, 4155, 64}},
		"objective.complete/restoration_fallen":      {{1, 5138, 1108}, {1, 5141, 161}, {1, 5323, 82}},
		"results.prepare/restoration":                {{1, 5352, 147}, {1, 5352, 68}, {1, 5352, 42}, {1, 5358, 63}, {1, 5371, 29}},
		"results.present/restoration":                {{1, 5478, 107}},
	} {
		storyObjectiveRows[command] = rows
	}
}
