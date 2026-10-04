package bap

import (
	"fmt"
	"math"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Only the authored fixed actor has this sensor. The additional dynamic boss
// from the old demand1 policy is not a second source of this health stream.
func devilsSepiksVitalityEvent(role int, scene string, epoch float64, r StorySenseRecord) (game.Event, bool) {
	raw, present := r.NativeFields[8]
	if role != 1 || scene != "lair" || epoch <= 0 || epoch >= 1<<53 || math.Trunc(epoch) != epoch ||
		r.Sensor != (StorySensorKey{0xfe8501fa, 2, 4}) || r.Sequence == 0 || !present || raw > 15 {
		return game.Event{}, false
	}
	return game.Event{ID: fmt.Sprintf("strike/sepiks/vitality/%g/%d", epoch, r.Sequence), Type: "strike.sepiks.vitality", Data: map[string]any{"scene": scene, "epoch": epoch, "sequence": r.Sequence, "raw": raw}}, true
}
