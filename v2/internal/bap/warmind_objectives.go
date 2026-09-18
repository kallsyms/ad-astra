package bap

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type warmindInteraction struct {
	role int
	key  StorySensorKey
	name string
}

func (a *activityInstance) warmindObjectiveInput(ctx context.Context, s *Session, req SelectedAccountRequest) error {
	bindings, err := warmindBindings()
	if err != nil {
		return err
	}
	phase, _ := a.game.Snapshot().State["phase"].(string)
	dispatch := func(id, kind string, data map[string]any) error {
		data["atUnixMilli"] = time.Now().UnixMilli()
		return a.game.Dispatch(ctx, game.Event{ID: phase + "/" + id, Type: kind, Data: data})
	}
	switch req.Kind {
	case SAIncident:
		in, err := DecodeStoryIncident(req.Marshal()[21:])
		if err != nil {
			return nil
		}
		owner := strings.SplitN(a.owner, "/", 2)
		if len(owner) != 2 || s.server == nil || s.server.Store == nil {
			return nil
		}
		c, err := s.server.Store.Character(ctx, owner[1])
		if err != nil {
			return err
		}
		validOwner := func(key uint64) bool { return c.AccountID == owner[0] && c.RuntimeKeyHex == fmt.Sprintf("%016x", key) }
		player, key, err := DecodeSensorIncident2665(in)
		if err == nil && validOwner(player) {
			name := ""
			for _, candidate := range []string{"shore_arrival", "guards_entrance", "guards_room"} {
				binding := bindings[candidate]
				if s.restorationSocket == binding.role && key == binding.key {
					name = candidate
				}
			}
			if name != "" {
				if err := dispatch(name, "sensor.signal", map[string]any{"sensor": name}); err != nil {
					return err
				}
			}
		} else if len(in.Events) == 1 && len(in.Arguments) == 0 && ((in.Events[0] == 2934 && len(in.Payload) == 13) || (in.Events[0] == 2805 && len(in.Payload) == 58)) && validOwner(readMSBUintBits(in.Payload, 35, 64)) {
			expected := phase == "link_sparrow" && s.restorationSocket == 3 || phase == "scan_amplifiers" && s.restorationSocket == 4 || phase == "infiltrate_skywatch" && s.restorationSocket == 1
			if expected {
				if err := dispatch(fmt.Sprintf("incident/%d/%x", in.Events[0], in.Payload[:4]), "interaction.evidence", map[string]any{"incident": in.Events[0]}); err != nil {
					return err
				}
			}
		}
	case SAKind06:
		in, err := DecodeStorySense(req.Marshal()[21:])
		if err != nil || in.Prefix != 0 {
			return nil
		}
		for _, r := range in.Records {
			if event, ok := warmindPipeEncounterEvent(s.restorationSocket, a.game.Snapshot().State["phase"], bindings, r); ok {
				if err := a.game.Dispatch(ctx, event); err != nil {
					return err
				}
			}
			if event, ok := warmindPipeRoomEvent(s.restorationSocket, a.game.Snapshot().State["phase"], bindings["pipe_room"], r); ok {
				if err := a.game.Dispatch(ctx, event); err != nil {
					return err
				}
			}
			if s.restorationSocket == 1 {
				if event, ok := warmindDefenseEvent(r); ok && warmindDefensePhaseAllows(a.game.Snapshot().State["phase"], r) {
					if err := a.game.Dispatch(ctx, event); err != nil {
						return err
					}
				}
			}
			if r.State != 1 || !r.Enabled || r.Sequence == 0 || len(r.Values) != 2 || r.Values[0].Schema != 0x80802021 || !r.Values[0].Bool || r.Values[1].Schema != 0x80802a74 {
				continue
			}
			for _, name := range []string{"sparrow_link", "amplifier_ship", "amplifier_coast", "skywatch_terminal"} {
				binding := bindings[name]
				if s.restorationSocket == binding.role && r.Sensor == binding.key {
					if err := dispatch(fmt.Sprintf("interaction/%s/%d", binding.name, r.Sequence), "interaction.evidence", map[string]any{"sensor": binding.name}); err != nil {
						return err
					}
				}
			}
		}
	}
	return a.drain(ctx)
}

func init() {
	for name, rows := range warmindScanProjectionRows() {
		storyObjectiveRows[name] = rows
	}
	for name, rows := range warmindDefenseProjectionRows() {
		storyObjectiveRows[name] = rows
	}
	for name, rows := range map[string][]storyProjectionRow{
		"encounter.activate/warmind_pipe_room02":         {{1, 58536, 80}},
		"encounter.activate/warmind_pipe_reinforcement":  {{1, 58597, 50}},
		"encounter.activate/warmind_pipe_room_door":      {{1, 58520, 85}},
		"objective.activate/warmind_link_sparrow":        {{1, 55224, 56}, {1, 55224, 750}},
		"objective.activate/warmind_reach_shore":         {{1, 55813, 1030}, {3, 55818, 147}, {1, 55827, 45}, {1, 55869, 135}, {1, 55910, 36}, {1, 55924, 343}},
		"objective.activate/warmind_scan_amplifiers":     {{1, 56635, 45}, {1, 56681, 364}, {1, 56706, 1139}, {4, 56718, 55}},
		"objective.activate/warmind_amplifier_ship":      {{1, 57291, 1184}, {4, 57293, 147}, {4, 57303, 67}},
		"objective.activate/warmind_amplifier_coast":     {{1, 57910, 1097}, {4, 57911, 147}, {4, 57915, 63}},
		"objective.activate/warmind_infiltrate_skywatch": {{1, 57924, 50}, {1, 57957, 45}, {1, 57962, 464}, {1, 57976, 36}, {1, 57976, 766}, {4, 57983, 67}},
		"objective.activate/warmind_defend_ghost":        {{1, 59164, 343}, {1, 59164, 702}, {1, 59173, 45}, {1, 59241, 36}},
	} {
		storyObjectiveRows[name] = rows
	}
}

func warmindDefensePhaseAllows(phase any, r StorySenseRecord) bool {
	if r.Sensor.Variant == 4 {
		return phase == "destroy_array"
	}
	switch r.Sensor.Index {
	case 30, 31, 32:
		return phase == "defend_wave_1"
	case 33, 35, 37, 38, 39:
		return phase == "defend_wave_2"
	case 40, 42:
		return phase == "defend_wave_3"
	}
	return false
}
