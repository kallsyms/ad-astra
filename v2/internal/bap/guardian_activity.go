package bap

import (
	"context"
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func (s *Session) guardianActivityInput(ctx context.Context, req SelectedAccountRequest) error {
	a, _, err := s.attachStoryInstance()
	if err != nil || a == nil {
		return err
	}
	if a.kind != "guardian-intro" {
		return fmt.Errorf("guardian admitted to incompatible activity")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.retired {
		return nil
	}
	if err := a.missionCombatInput(ctx, s, req); err != nil {
		return err
	}
	if req.Kind == SAIncident {
		in, err := DecodeStoryIncident(req.Marshal()[21:])
		if err != nil {
			return nil
		}
		key, sensor, err := DecodeSensorIncident2665(in)
		if err != nil || sensor != (StorySensorKey{0x062dd95d, 29, 16}) {
			return nil
		}
		live, err := s.guardianCharacterKey(ctx)
		if err != nil {
			return err
		}
		if key != live {
			return nil
		}
		if err := a.game.Dispatch(ctx, game.Event{ID: "dock-started", Type: "guardian.boss.started"}); err != nil {
			return err
		}
		s.mu.Lock()
		if s.guardianDockStarted.IsZero() {
			s.guardianDockStarted = time.Now()
		}
		s.mu.Unlock()
	}
	if req.Kind == SAKind06 {
		in, err := DecodeStorySense(req.Marshal()[21:])
		if err != nil {
			return nil
		}
		for _, record := range in.Records {
			if record.Sensor == (StorySensorKey{0x4786c0e0, 12, 5}) && len(record.PlayerCore) == 9 {
				s.mu.Lock()
				if s.guardianPlayerCore == nil || record.Sequence > s.guardianPlayerSequence {
					s.guardianPlayerCore = append([]byte(nil), record.PlayerCore...)
					s.guardianPlayerSequence = record.Sequence
				}
				s.mu.Unlock()
			}
			if record.Sensor.Key != 0x062dd95d || record.Sensor.Variant != 1 || record.Sensor.Index < 8 || record.Sensor.Index > 12 {
				continue
			}
			if err := a.game.Dispatch(ctx, game.Event{ID: fmt.Sprintf("dock-state/%d/%d", record.Sensor.Index, record.Sequence), Type: "guardian.encounter.state", Data: map[string]any{"index": record.Sensor.Index, "state": record.NativeFields[7]}}); err != nil {
				return err
			}
		}
	}
	return a.drain(ctx)
}
