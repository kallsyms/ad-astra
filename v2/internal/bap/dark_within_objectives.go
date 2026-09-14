package bap

import (
	"context"
	"fmt"
	"strings"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func (a *activityInstance) darkWithinObjectiveInput(ctx context.Context, s *Session, req SelectedAccountRequest) error {
	if s.restorationSocket != 1 {
		return nil
	}
	var event game.Event
	switch req.Kind {
	case SAIncident:
		x, err := DecodeStoryIncident(req.Marshal()[21:])
		if err != nil {
			return nil
		}
		owner, key, err := DecodeSensorIncident2665(x)
		if err == nil && darkWithinSignal(key) {
			parts := strings.SplitN(a.owner, "/", 2)
			if len(parts) != 2 || s.server == nil || s.server.Store == nil {
				return nil
			}
			c, err := s.server.Store.Character(ctx, parts[1])
			if err != nil {
				return err
			}
			if c.AccountID != parts[0] || c.RuntimeKeyHex != fmt.Sprintf("%016x", owner) {
				return nil
			}
			name := fmt.Sprintf("%08x:%d:%d", key.Key, key.Variant, key.Index)
			event = game.Event{ID: "sensor/" + name, Type: "sensor.signal", Data: map[string]any{"sensor": name}}
		} else if len(x.Events) == 1 && len(x.Arguments) == 0 && ((x.Events[0] == 2934 && len(x.Payload) == 13) || (x.Events[0] == 2805 && len(x.Payload) == 58)) {
			event = game.Event{ID: fmt.Sprintf("lunar-ghost/incident/%d", x.Events[0]), Type: "interaction.evidence", Data: map[string]any{"incident": x.Events[0]}}
		}
	case SAKind06:
		x, err := DecodeStorySense(req.Marshal()[21:])
		if err != nil || x.Prefix != 0 {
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
