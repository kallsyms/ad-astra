package bap

import (
	"context"
	"fmt"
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
		in, err := DecodeStoryIncident(req.Body)
		if err != nil {
			return nil
		}
		ownerKey, err := a.ownerCharacterKey(ctx, s)
		if err != nil || ownerKey == 0 {
			return err
		}
		player, key, err := DecodeSensorIncident2665(in)
		if err == nil && player == ownerKey {
			if !a.ownsRoutedWorldSensor(s, key, player) {
				return nil
			}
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
		} else if report, err := DecodeGhostInteractionReport(in); err == nil && report.ownedBy(ownerKey) {
			expected := phase == "link_sparrow" && s.restorationSocket == 3 || phase == "scan_amplifiers" && s.restorationSocket == 4 || phase == "infiltrate_skywatch" && s.restorationSocket == 1
			if expected {
				if err := dispatch(fmt.Sprintf("incident/%d/%08x", report.Event, report.Header.Serial), "interaction.evidence", map[string]any{"incident": report.Event}); err != nil {
					return err
				}
			}
		}
	case SAKind06:
		in, err := DecodeStorySense(req.Body)
		if err != nil {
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
