package bap

import (
	"fmt"
	"math"
)

// InteractionIncident is native 80802f35, used by event2805. The target is
// an authored interaction token, not a runtime entity or sensor array index.
type InteractionIncident struct {
	Header SensorIncidentHeader
	Player SensorIncidentPlayer
	Target uint32
	// Position reports the interaction component's computed use point.
	Position  [3]float32
	Unknown60 uint32
}

func DecodeInteractionIncident(in StoryIncident) (InteractionIncident, error) {
	var out InteractionIncident
	if len(in.Events) != 1 || in.Events[0] != 2805 || len(in.Arguments) != 0 {
		return out, fmt.Errorf("unsupported interaction incident")
	}
	r := newBubbleReader(in.Payload)
	out.Header, out.Player = readIncidentHeader(r), readIncidentPlayer(r)
	out.Target = uint32(r.u(32))
	for i := range out.Position {
		out.Position[i] = math.Float32frombits(uint32(r.u(32)))
		if math.IsNaN(float64(out.Position[i])) || math.IsInf(float64(out.Position[i]), 0) {
			return InteractionIncident{}, fmt.Errorf("non-finite interaction position")
		}
	}
	out.Unknown60 = uint32(r.u(32))
	if err := storyPadding(r, len(in.Payload)); err != nil {
		return InteractionIncident{}, err
	}
	return out, nil
}

func (in InteractionIncident) ownedBy(character uint64) bool {
	return character != 0 && in.Header.Subject.Kind == 1 && in.Header.Subject.Key == character && in.Player.CharacterKey == character
}

// ObjectiveAbandonIncident is event 121 from NavMode's Abandon Objective.
// The trailing value identifies the primary scenario service, even when the
// event arrives on the world stream. The native schema binding is unresolved:
// both 80800587 and 80800735 have this header-plus-u64 layout.
type ObjectiveAbandonIncident struct {
	Header       SensorIncidentHeader
	ServiceToken uint64
}

func DecodeObjectiveAbandonIncident(in StoryIncident) (ObjectiveAbandonIncident, error) {
	var out ObjectiveAbandonIncident
	if len(in.Events) != 1 || in.Events[0] != 121 || len(in.Arguments) != 0 {
		return out, fmt.Errorf("unsupported objective abandonment incident")
	}
	r := newBubbleReader(in.Payload)
	out.Header = readIncidentHeader(r)
	out.ServiceToken = r.u(64)
	if err := storyPadding(r, len(in.Payload)); err != nil {
		return ObjectiveAbandonIncident{}, err
	}
	return out, nil
}

// Ghost interaction reports are the event pair a Ghost deployment produces:
// 2934 carries only the incident header (80800c87, 99 bits) and 2805 is the
// target-bearing InteractionIncident. Neither identifies the mission
// interaction by itself; callers still require the matching sensed object.
const (
	IncidentGhostInteractionShort  uint16 = 2934
	IncidentGhostInteractionTarget uint16 = 2805
)

type GhostInteractionReport struct {
	Event  uint16
	Header SensorIncidentHeader
	// Player is present only for the target-bearing 2805 form.
	Player *SensorIncidentPlayer
}

func DecodeGhostInteractionReport(in StoryIncident) (GhostInteractionReport, error) {
	if len(in.Events) != 1 || len(in.Arguments) != 0 {
		return GhostInteractionReport{}, fmt.Errorf("unsupported Ghost interaction incident")
	}
	switch in.Events[0] {
	case IncidentGhostInteractionShort:
		r := newBubbleReader(in.Payload)
		header := readIncidentHeader(r)
		if err := storyPadding(r, len(in.Payload)); err != nil {
			return GhostInteractionReport{}, err
		}
		return GhostInteractionReport{Event: IncidentGhostInteractionShort, Header: header}, nil
	case IncidentGhostInteractionTarget:
		interaction, err := DecodeInteractionIncident(in)
		if err != nil {
			return GhostInteractionReport{}, err
		}
		return GhostInteractionReport{Event: IncidentGhostInteractionTarget, Header: interaction.Header, Player: &interaction.Player}, nil
	}
	return GhostInteractionReport{}, fmt.Errorf("unsupported Ghost interaction incident")
}

func (in GhostInteractionReport) ownedBy(character uint64) bool {
	if character == 0 || in.Header.Subject.Kind != 1 || in.Header.Subject.Key != character {
		return false
	}
	return in.Player == nil || in.Player.CharacterKey == character
}
