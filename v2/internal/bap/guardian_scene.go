package bap

import (
	"context"
	"time"
)

// The Ghost/light show is a scripted sequence after the player reaches the
// catwalk. These relative timings and serializers are a bounded reconstruction
// of hardware frames 1083..1194, not a general interpretation of family 40.
// Run Z established that these server updates turn on the room lights, and
// that family 4:0 responds without a controller interaction. The second phase
// waits for that live state acknowledgment; neither elapsed login time nor a teleport
// grants the weapon. The pickup still requires its separate live incident.
// The authored nux_ghost descriptor binds actor fc0e45a3:2:95, but supplies no
// recovered durations for this table. Captured performance argument appends
// are server outputs, not client completion events. These remain empirical
// wall-clock delays, distinct from family5 sequence activation ticks.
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
	var ghost, lights, dock time.Time
	if s.guardian != nil {
		ghost, lights, dock = s.guardian.sceneStarted, s.guardian.lightsStarted, s.guardian.dockStarted
	}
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

// Active C06 traffic suppresses the client's idle keepalive requests:
// native00272570 checks last-send+de8 against interval+6bac, and successful
// C06 sends update that same timestamp (00272bc4). This is transport behavior
// shared by activities. The receive-timeout condition remains unrecovered.
// Replying only to those requests left a 20-second server-silent interval in runs Z/AA,
// followed by baboon (world-controller error 0x68). Keep the existing empty
// S05 status alive during sensed traffic too; unknown C06 payloads are not
// echoed or treated as mission progress.
func (s *Session) guardianSensedTrafficStatus(ctx context.Context, req SelectedAccountRequest, now time.Time) error {
	s.mu.Lock()
	if !s.claimSenseStatus(req, now, introStatusInterval, &s.lastSenseStatus, s.restorationSent["guardian-gameplay-current"]) {
		s.mu.Unlock()
		return nil
	}
	response := s.senseStatusResponse(req, nil)
	s.mu.Unlock()
	return s.sendSelectedAccountResponsesAndWait(ctx, []SelectedAccountResponse{response})
}
