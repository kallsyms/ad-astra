package bap

import (
	"context"
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func (a *activityInstance) darkWithinObjectiveInput(ctx context.Context, s *Session, req SelectedAccountRequest) error {
	if err := a.reconcileLegacyEarthCheckpoint(ctx, s); err != nil {
		return err
	}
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
			if key == (StorySensorKey{0x8bd80dbe, 29, 15}) && !a.darkWithinWarningSourceCurrent(s, key, owner) {
				return nil
			}
			name := fmt.Sprintf("%08x:%d:%d", key.Key, key.Variant, key.Index)
			event = game.Event{ID: "sensor/" + name, Type: "sensor.signal", Data: map[string]any{"sensor": name}}
		} else if report, err := DecodeGhostInteractionReport(x); err == nil && a.darkWithinGhostReportOwned(s, x, report, ownerKey) {
			// The producer serial distinguishes reports. An early report must not
			// consume the identity of the one that arrives in deploy_ghost.
			event = game.Event{ID: fmt.Sprintf("lunar-ghost/incident/%d/%08x", report.Event, report.Header.Serial), Type: "interaction.evidence", Data: map[string]any{"incident": report.Event}}
		}
	case SAKind06:
		x, err := DecodeStorySense(req.Body)
		if err != nil {
			return nil
		}
		committed := a.darkWithinCommittedGhostObjects(s, x)
		for index, r := range x.Records {
			if r.Sensor != (StorySensorKey{0x41d61614, 4, 46}) || !ghostObjectInteractionSense(r, a.publishedObjectGeneration(s, r.Sensor)) {
				continue
			}
			if _, fresh := committed[committedObjectSenseKey{r.Sensor, r.Sequence, index}]; !fresh {
				continue
			}
			event = game.Event{ID: fmt.Sprintf("lunar-ghost/sense/%d", r.Sequence), Type: "interaction.evidence", Data: map[string]any{"sensor": true}}
			event.ID = legacyEarthEventScope(a.game.Snapshot().State) + event.ID
			if err := a.game.Dispatch(ctx, event); err != nil {
				return err
			}
		}
		return a.drain(ctx)
	}
	if event.ID == "" {
		return nil
	}
	event.ID = legacyEarthEventScope(a.game.Snapshot().State) + event.ID
	if err := a.game.Dispatch(ctx, event); err != nil {
		return err
	}
	return a.drain(ctx)
}

func darkWithinSignal(key StorySensorKey) bool {
	return key.Variant == 29 && (key.Key == 0xff4a0c1a && (key.Index == 13 || key.Index == 14) ||
		key.Key == 0x41d61614 && key.Index >= 47 && key.Index <= 55 || key.Key == 0x8bd80dbe && key.Index == 15)
}

func (a *activityInstance) darkWithinWarningSourceCurrent(s *Session, key StorySensorKey, owner uint64) bool {
	if a.game == nil || a.game.Snapshot().State["phase"] != "combat" || !a.ownsRoutedWorldSensor(s, key, owner) {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	wire := s.restorationWire()
	return wire.current != nil && wire.current.Index == 64 && missionAdmittedPlayerReady(s.selectedCore, wire)
}
