package bap

import (
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Called only for a fully decoded C06 on this activity's admitted session.
// Admission precedes event dedup, so another phase/role cannot poison the
// legitimate squad sequence. The script owns the durable active/clear policy.
func warmindPipeRoomEvent(role int, phase any, binding warmindInteraction, r StorySenseRecord) (game.Event, bool) {
	if phase != "infiltrate_skywatch" || role != 1 || binding.role != role || binding.name != "pipe_room" || r.Sensor != binding.key || r.Sequence == 0 {
		return game.Event{}, false
	}
	state, present := r.NativeFields[7]
	if !present || (state != 4 && state != 2) {
		return game.Event{}, false
	}
	return game.Event{ID: fmt.Sprintf("warmind/piperoom/%d", r.Sequence), Type: "warmind.piperoom.state", Data: map[string]any{"squad": binding.name, "state": state, "sequence": r.Sequence}}, true
}
