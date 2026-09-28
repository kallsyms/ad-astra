package bap

import (
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Named scene bindings and admitted primary ownership precede persistent event
// dedup. Nonaction observations still advance the script's sequence watermark.
func warmindPipeEncounterEvent(role int, phase any, bindings map[string]warmindInteraction, r StorySenseRecord) (game.Event, bool) {
	if role != 1 || phase != "infiltrate_skywatch" || r.Sequence == 0 {
		return game.Event{}, false
	}
	for _, name := range []string{"pipe_spawn02", "pipe_room02a", "pipe_room02b"} {
		b, exists := bindings[name]
		if !exists || b.name != name || b.role != role || r.Sensor != b.key {
			continue
		}
		data := map[string]any{"sensor": name, "sequence": r.Sequence}
		kind := "warmind.pipe.squad"
		if name == "pipe_spawn02" {
			// 808005c3 at native011f99bc: mandatory bool,bool,biased32,biased32.
			// Native58532 is [true,true,1,0];58612 is [false,false,0,0].
			for field := 0; field < 4; field++ {
				value, present := r.NativeFields[field]
				if !present || value > 0xffffffff || field < 2 && value > 1 {
					return game.Event{}, false
				}
			}
			data["present"] = r.NativeFields[0] == 1 && r.NativeFields[1] == 1 && r.NativeFields[2] == 0x80000001 && r.NativeFields[3] == 0x80000000
			kind = "warmind.pipe.monitor"
		} else {
			state, present := r.NativeFields[7]
			if !present || state > 7 {
				return game.Event{}, false
			}
			data["state"] = state
		}
		return game.Event{ID: fmt.Sprintf("warmind/pipe/%s/%d", name, r.Sequence), Type: kind, Data: data}, true
	}
	return game.Event{}, false
}
