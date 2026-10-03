package bap

import (
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"maps"
)

// activityEventState belongs to the admitted world lifetime. Retail's initial
// serial seed is unknown; a fresh producer chooses its own random seed. Same
// lifetime replacement retains allocated serials and pending typed events.
// Session.mu protects this value alongside the existing publication owners.
type activityEventState struct {
	initialized bool
	nextSerial  uint32
	subjectKey  uint64
	pending     map[string]activityEventPublication
	written     map[string]bool
}

type activityEventPayload interface {
	Marshal() ([]byte, error)
}

type activityEventPublication struct {
	id      string
	serial  uint32
	tags    [5]uint16
	count   int
	payload activityEventPayload // Only the three immutable value structs below.
}

func (state activityEventState) clone() activityEventState {
	state.pending = maps.Clone(state.pending)
	state.written = maps.Clone(state.written)
	return state
}

func (state *activityEventState) freeze(id string, subject uint64, payload activityEventPayload, tags ...uint16) (activityEventPublication, bool, error) {
	if id == "" || subject == 0 || len(tags) == 0 || len(tags) > 5 {
		return activityEventPublication{}, false, fmt.Errorf("activity event lacks owned identity or tags")
	}
	if state.initialized && state.subjectKey != subject {
		return activityEventPublication{}, false, fmt.Errorf("activity event world identity changed")
	}
	if state.written[id] {
		return activityEventPublication{}, false, nil
	}
	if event, exists := state.pending[id]; exists {
		return event, true, nil
	}
	if !state.initialized {
		var seed [4]byte
		if _, err := rand.Read(seed[:]); err != nil {
			return activityEventPublication{}, false, err
		}
		state.initialized, state.nextSerial, state.subjectKey = true, binary.BigEndian.Uint32(seed[:]), subject
	}
	header := SensorIncidentHeader{Serial: state.nextSerial, Subject: IncidentSubject{Kind: incidentSubjectDomain2, Key: subject}}
	switch value := payload.(type) {
	case ActivityPhaseIncident:
		value.Header = header
		payload = value
	case ActivityPlayerIncident:
		value.Header = header
		payload = value
	case ActivityResultIncident:
		value.Header = header
		payload = value
	default:
		return activityEventPublication{}, false, fmt.Errorf("unsupported mutable activity event payload %T", payload)
	}
	event := activityEventPublication{id: id, serial: header.Serial, payload: payload, count: len(tags)}
	copy(event.tags[:], tags)
	if _, err := event.marshal(); err != nil {
		return activityEventPublication{}, false, err
	}
	if state.pending == nil {
		state.pending = make(map[string]activityEventPublication)
	}
	state.pending[id] = event
	state.nextSerial++
	return event, true, nil
}

func (event activityEventPublication) marshal() ([]byte, error) {
	payload, err := event.payload.Marshal()
	if err != nil {
		return nil, err
	}
	return (StoryIncident{Events: event.tags[:event.count], Payload: payload}).Marshal()
}

func (state *activityEventState) acknowledge(events []activityEventPublication) {
	for _, event := range events {
		pending, exists := state.pending[event.id]
		if !exists || pending.serial != event.serial {
			continue
		}
		if state.written == nil {
			state.written = make(map[string]bool)
		}
		state.written[event.id] = true
		delete(state.pending, event.id)
	}
}
