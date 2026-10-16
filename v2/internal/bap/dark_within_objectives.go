package bap

import (
	"context"
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func (a *activityInstance) darkWithinObjectiveInput(ctx context.Context, s *Session, req SelectedAccountRequest) error {
	if s.restorationSocket != 1 {
		return nil
	}
	var event game.Event
	switch req.Kind {
	case SAIncident:
		x, err := DecodeStoryIncident(req.Body)
		if err != nil {
			return nil
		}
		ownerKey, err := a.ownerCharacterKey(ctx, s)
		if err != nil || ownerKey == 0 {
			return err
		}
		if owner, key, err := DecodeSensorIncident2665(x); err == nil && darkWithinSignal(key) {
			if owner != ownerKey {
				return nil
			}
			name := fmt.Sprintf("%08x:%d:%d", key.Key, key.Variant, key.Index)
			event = game.Event{ID: "sensor/" + name, Type: "sensor.signal", Data: map[string]any{"sensor": name}}
		} else if report, err := DecodeGhostInteractionReport(x); err == nil && report.ownedBy(ownerKey) {
			// The producer serial distinguishes reports. An early report must not
			// consume the identity of the one that arrives in deploy_ghost.
			event = game.Event{ID: fmt.Sprintf("lunar-ghost/incident/%d/%08x", report.Event, report.Header.Serial), Type: "interaction.evidence", Data: map[string]any{"incident": report.Event}}
		}
	case SAKind06:
		x, err := DecodeStorySense(req.Body)
		if err != nil {
			return nil
		}
		for _, r := range x.Records {
			if r.Sensor != (StorySensorKey{0x41d61614, 4, 46}) || r.State != 1 || !r.Enabled || r.Sequence == 0 || len(r.Values) != 2 || r.Values[0].Schema != 0x80802021 || !r.Values[0].Bool || r.Values[1].Schema != 0x80802a74 {
				continue
			}
			event = game.Event{ID: fmt.Sprintf("lunar-ghost/sense/%d", r.Sequence), Type: "interaction.evidence", Data: map[string]any{"sensor": true}}
			if err := a.game.Dispatch(ctx, event); err != nil {
				return err
			}
		}
		return a.drain(ctx)
	}
	if event.ID == "" {
		return nil
	}
	if err := a.game.Dispatch(ctx, event); err != nil {
		return err
	}
	return a.drain(ctx)
}

func darkWithinSignal(key StorySensorKey) bool {
	return key.Variant == 29 && (key.Key == 0xff4a0c1a && (key.Index == 13 || key.Index == 14) || key.Key == 0x41d61614 && key.Index >= 47 && key.Index <= 55)
}
