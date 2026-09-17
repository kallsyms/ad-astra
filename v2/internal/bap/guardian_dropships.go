package bap

import "context"

// Family 2's raw field 2 acknowledges successive path operations; field 7
// acknowledges the passenger operation. In the May28 capture, ship 5 reports
// path 2 at 2333 before S05 2337/2339 starts its drop, passenger 2 at 2358
// before 2366 releases group 14, then path 3 at 2374 before departure.
// Ship 11 repeats this handshake at 2412, 2440 and 2460 for groups 15/16.
// Keep these acknowledgments separate from the player's volume incidents:
// starting the ships alone leaves them hovering without deploying enemies.
func guardianDropshipPrefix(key StorySensorKey) (prefix, started string) {
	if key.Key != 0x9243dffb || key.Variant != 2 {
		return "", ""
	}
	switch key.Index {
	case 5:
		return "divide-first", "divide-entry"
	case 11:
		return "divide-second", "divide-enemies"
	}
	return "", ""
}

type guardianDropshipState struct {
	path, passengers uint64
}

// Client deltas can acknowledge the departure path before passenger release.
// Retain both independent counters and replay only idempotent eligible effects.
func (d *guardianDropshipState) observe(record StorySenseRecord) []string {
	if value, ok := record.NativeFields[2]; ok {
		d.path = max(d.path, value)
	}
	if value, ok := record.NativeFields[7]; ok {
		d.passengers = max(d.passengers, value)
	}
	var effects []string
	if d.path >= 2 {
		effects = append(effects, "drop")
	}
	if d.passengers >= 2 {
		effects = append(effects, "unloaded")
	}
	if d.path >= 3 && d.passengers >= 2 {
		effects = append(effects, "departure")
	}
	return effects
}

func (s *Session) guardianDropshipInput(ctx context.Context, req SelectedAccountRequest) error {
	in, err := DecodeStorySense(req.Marshal()[21:])
	if err != nil {
		return nil
	}
	for _, record := range in.Records {
		prefix, started := guardianDropshipPrefix(record.Sensor)
		if prefix == "" {
			continue
		}
		s.mu.Lock()
		if s.guardianDropships == nil {
			s.guardianDropships = map[int]*guardianDropshipState{}
		}
		state := s.guardianDropships[record.Sensor.Index]
		if state == nil {
			state = &guardianDropshipState{}
			s.guardianDropships[record.Sensor.Index] = state
		}
		effects := state.observe(record)
		s.mu.Unlock()
		prerequisites := map[string]string{"drop": started, "unloaded": prefix + "-drop", "departure": prefix + "-unloaded"}
		for _, stage := range effects {
			s.mu.Lock()
			ready := s.restorationSent["guardian-effect/"+prerequisites[stage]]
			s.mu.Unlock()
			if ready {
				if err := s.sendGuardianEffect(ctx, req, prefix+"-"+stage); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
