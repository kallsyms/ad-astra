package bap

import (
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

// ActivityParticipationReport is a diagnostic projection of participation.
// Unknown3D9 is only the supported 0/1 subset of native root.1.1.6; its bool
// representation does not establish a native Boolean or readiness meaning.
type ActivityParticipationReport struct {
	SessionMemberSlots int8 `json:"FriendSlots"`
	BlockingFlags      uint8
	Unknown3D9         bool `json:"Ready"`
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
	fieldValue, err := participationField(body, 1, 1, 6)
	if err != nil {
		return out, err
	}
	if fieldValue != 128 && fieldValue != 129 {
		return out, fmt.Errorf("unsupported participation diagnostic-subset value %d", fieldValue)
	}
	out.SessionMemberSlots, out.BlockingFlags, out.Unknown3D9 = int8(phase^128), uint8(state), fieldValue == 129
	return out, nil
}
