package bap

import (
	"context"
	"fmt"
)

const SchemaActivityParticipation uint32 = 0x8080193c

// Initialize the participation transform independently of any previous session.
// 8080179e has a zero position/vector, four zero words and a unit scale. The
// network participation block remains absent until live admission supplies it.
func writeInitialParticipation(w *SchemaBitWriter) {
	w.WriteBit(true) // selected field7
	w.WriteBit(true) // transform
	w.WriteBit(true) // three real32 values, each presence marked
	for range 3 {
		w.WriteBit(true)
		w.WriteUint(0, 32)
	}
	w.WriteBit(true) // four fixed words
	for range 4 {
		w.WriteUint(0, 32)
	}
	w.WriteBit(true)
	w.WriteUint(0x3f800000, 32)
	w.WriteBit(false) // no previous network session
}

// ActivityParticipationReport is the compact state in C02be, not a request
// ordinal. The two native state selectors are kept separate: their complete
// enum meanings are not yet known. Ready is root.1.1.6, observed changing after
// the activity preparation resources have been applied.
type ActivityParticipationReport struct {
	Phase int8
	State uint8
	Ready bool
}

func participationField(body []byte, path ...int) (uint64, error) {
	r := newBubbleReader(body)
	handle := SchemaActivityParticipation
	for depth, index := range path {
		spans, err := scanSelectedSchema(r, handle, -1, 0)
		if err != nil {
			return 0, err
		}
		if index >= len(spans) || !spans[index].Present {
			return 0, fmt.Errorf("missing participation field %v", path[:depth+1])
		}
		f := selectedSchemas[handle].Fields[index]
		r.Position = spans[index].Start
		if f.Presence {
			r.bit()
		}
		if depth == len(path)-1 {
			return r.u(f.Width), r.err
		}
		handle = f.Nested
	}
	return 0, fmt.Errorf("empty participation path")
}

func DecodeActivityParticipation(body []byte) (ActivityParticipationReport, error) {
	var out ActivityParticipationReport
	if _, err := schemaFieldSpans(body, SchemaActivityParticipation); err != nil {
		return out, err
	}
	phase, err := participationField(body, 1, 0, 0, 1)
	if err != nil {
		return out, err
	}
	state, err := participationField(body, 1, 0, 0, 3)
	if err != nil {
		return out, err
	}
	ready, err := participationField(body, 1, 1, 6)
	if err != nil {
		return out, err
	}
	if ready != 128 && ready != 129 {
		return out, fmt.Errorf("invalid participation ready value %d", ready)
	}
	out.Phase, out.State, out.Ready = int8(phase^128), uint8(state), ready == 129
	return out, nil
}

// Repeated reports while a video plays must not consume later loading steps.
// The retail intro reports progress 2/4, 5/4, 0/5, 0/5 ready, 2/4.
// A freshly synthesized character begins at 0/0 instead of a captured session.
func guardianParticipationStage(report ActivityParticipationReport, previous int) int {
	switch {
	case previous == 0:
		return 1
	case report.Phase == 5 && report.State == 4 && previous < 2:
		return 2
	case report.Phase == 0 && report.State == 5 && report.Ready && previous < 4:
		return 4
	case report.Phase == 0 && report.State == 5 && previous < 3:
		return 3
	case report.Phase == 2 && report.State == 4 && report.Ready && previous < 5:
		return 5
	}
	return previous
}

func (s *Session) handleGuardianParticipation(ctx context.Context, payload []byte, responseContext uint32) error {
	report, err := DecodeActivityParticipation(payload[2:])
	if err != nil {
		return err
	}
	s.mu.Lock()
	previous := s.guardianParticipationStage
	stage := guardianParticipationStage(report, previous)
	s.guardianParticipationStage = stage
	s.mu.Unlock()
	if stage == previous {
		return s.sendEncrypted(ctx, MsgGeneratedResponse, responseContext, NewGeneratedStatus(GeneratedTokenActivityParticipation, (s.peekResourceSequence()-1)<<4).Marshal())
	}
	// Reports are snapshots: the client can skip a transient state between
	// reports (observed after Change Character). Catch up resource preparation
	// in order, without making the missing intermediate report a prerequisite.
	var names []string
	for next := previous + 1; next <= stage; next++ {
		names = append(names, guardianParticipationResources(next)...)
		if next == 2 {
			s.markAckGateResourcesPending()
		}
	}
	if err := s.sendResourceFixtures(ctx, names...); err != nil {
		return err
	}
	return s.sendEncrypted(ctx, MsgGeneratedResponse, responseContext, NewGeneratedStatus(GeneratedTokenActivityParticipation, (s.peekResourceSequence()-1)<<4).Marshal())
}

func guardianParticipationResources(stage int) []string {
	switch stage {
	case 1:
		return []string{"guardian-sync-1"}
	case 2:
		return []string{"guardian-sync-2"}
	case 3:
		return []string{"guardian-post-1", "guardian-post-2"}
	case 4:
		return []string{"guardian-sync-4"}
	case 5:
		return []string{"guardian-sync-5a", "guardian-sync-5b"}
	}
	return nil
}
