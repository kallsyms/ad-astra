package bap

import (
	"context"
	"fmt"
	"time"
)

// The Ghost/light show is a scripted sequence after the player reaches the
// catwalk. These relative timings and serializers are a bounded reconstruction
// of hardware frames 1083..1194, not a general interpretation of family 40.
// Run Z established that these server updates turn on the room lights, and
// that family 4:0 responds without a controller interaction. The second phase
// waits for that live state acknowledgment; neither elapsed login time nor a teleport
// grants the weapon. The pickup still requires its separate live incident.
type guardianSceneCue struct {
	after  time.Duration
	effect string
}

var guardianGhostCues = []guardianSceneCue{
	{2300 * time.Millisecond, "ghost-scene-1"},
	{5300 * time.Millisecond, "ghost-scene-2"},
	{7 * time.Second, "ghost-scene-3"},
	{10800 * time.Millisecond, "ghost-activate"},
	{11200 * time.Millisecond, "ghost-response"},
}

var guardianLightCues = []guardianSceneCue{
	{3400 * time.Millisecond, "lights-1"},
	{4200 * time.Millisecond, "lights-2"},
	{4600 * time.Millisecond, "lights-3"},
	{5100 * time.Millisecond, "lights-4"},
	{5700 * time.Millisecond, "lights-5"},
	{6400 * time.Millisecond, "weapon-scene-1"},
	{7100 * time.Millisecond, "weapon-scene-2"},
	{7800 * time.Millisecond, "weapon-scene-3"},
	{8500 * time.Millisecond, "weapon-scene-4"},
	{10700 * time.Millisecond, "weapon-scene-5"},
	{12300 * time.Millisecond, "pickup-armed"},
}

func guardianDueCues(now, start time.Time, cues []guardianSceneCue) []string {
	if start.IsZero() {
		return nil
	}
	var out []string
	for _, cue := range cues {
		if now.Sub(start) >= cue.after {
			out = append(out, cue.effect)
		}
	}
	return out
}

// Driven by the existing serialized client-message loop, including keepalives.
// No detached timer survives a session, and duplicate messages cannot restart
// the scene or resend effects. A late tick preserves capture ordering.
func (s *Session) advanceGuardianScene(ctx context.Context, req SelectedAccountRequest, now time.Time) error {
	s.mu.Lock()
	ghost, lights, dock := s.guardianSceneStarted, s.guardianLightsStarted, s.guardianDockStarted
	s.mu.Unlock()
	effects := guardianDueCues(now, dock, []guardianSceneCue{{4300 * time.Millisecond, "dock-reinforcements"}})
	effects = append(effects, guardianDueCues(now, ghost, guardianGhostCues)...)
	effects = append(effects, guardianDueCues(now, lights, guardianLightCues)...)
	for _, effect := range effects {
		if err := s.sendGuardianEffect(ctx, req, effect); err != nil {
			return err
		}
	}
	return nil
}

func guardianGhostStateAcknowledged(data []byte) bool {
	x, err := DecodeStorySense(data)
	if err != nil {
		x, err = decodeGuardianCombinedGhostState(data)
	}
	if err != nil {
		return false
	}
	for _, r := range x.Records {
		if r.Sensor != (StorySensorKey{0xfc0e45a3, 4, 0}) || r.State != 1 || !r.Enabled || len(r.Values) != 1 {
			continue
		}
		v := r.Values[0]
		if v.Schema == 0x80802a74 && len(v.Reals) == 3 && v.Reals[0] == 1 && v.Reals[1] == 0 && v.Reals[2] == 1 {
			return true
		}
	}
	return false
}

// Live AB921 batches a bounded family2:87 status and the family4:0 state.
// AA883 adds family1:77; audit30 has family1 alone, and audit35 has
// family1:86 followed by a compact family2:87. Validate those complete,
// observed prefixes (only their sequence words vary), then
// use the normal family4 decoder through the original message's padding.
// This is not a byte-pattern search inside an otherwise unknown payload.
func decodeGuardianCombinedGhostState(data []byte) (StorySenseUpdate, error) {
	r := newBubbleReader(data)
	out := StorySenseUpdate{Prefix: uint16(r.u(10))}
	if out.Prefix != 0 && out.Prefix != 512 {
		return out, fmt.Errorf("unsupported guardian combined prefix")
	}
	// Auxiliary records have variable-length state. Only these fully observed
	// encodings are understood here; their trailing sequence is independent.
	// Match at a record boundary, never scan arbitrary payload bytes for Ghost.
	type auxiliary struct {
		prefix string
		bits   int
	}
	forms := []auxiliary{
		{"fe0722d18380578a000000060000000421", 136}, // family2:87, AB
		{"fe0722d182804d80bc", 72},                  // family1:77, AA
		{"fe0722d1828056842178", 79},                // family1:86, audit35
		{"fe0722d18380578a000000041080", 105},       // family2:87, audit35
	}
	consumed := 0
	for consumed < 2 {
		matched := false
		for _, form := range forms {
			if r.BitOffset()+form.bits+32 > len(data)*8 {
				continue
			}
			prefix, _ := decodeEmbeddedHex(form.prefix)
			equal := true
			for bit := range form.bits {
				if readMSBUintBits(data, r.BitOffset()+bit, 1) != readMSBUintBits(prefix, bit, 1) {
					equal = false
					break
				}
			}
			if !equal {
				continue
			}
			for range form.bits {
				r.u(1)
			}
			r.u(32) // Independent auxiliary sequence.
			matched = true
			consumed++
			break
		}
		if !matched {
			break
		}
	}
	if consumed == 0 {
		return out, fmt.Errorf("unsupported guardian combined records")
	}
	return decodeStorySenseTail(r, len(data), out)
}

// Active C06 traffic suppresses the client's idle keepalive requests. Replying
// only to those requests left a 20-second server-silent interval in runs Z/AA,
// followed by baboon (world-controller error 0x68). Keep the existing empty
// S05 status alive during sensed traffic too; unknown C06 payloads are not
// echoed or treated as mission progress.
func (s *Session) guardianSensedTrafficStatus(ctx context.Context, req SelectedAccountRequest, now time.Time) error {
	s.mu.Lock()
	if !s.restorationSent["guardian-gameplay-current"] || now.Sub(s.guardianLastStatus) < 2*time.Second {
		s.mu.Unlock()
		return nil
	}
	response := s.restorationWire().sensorResponse(req.ServiceToken, newSelectedAccountMinimalStatusResponse(req).Body)
	s.guardianLastStatus = now
	s.mu.Unlock()
	return s.sendSelectedAccountResponsesAndWait(ctx, []SelectedAccountResponse{response})
}
