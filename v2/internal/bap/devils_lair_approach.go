package bap

import (
	"fmt"
	"math"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// July27 primary8731: owned2665 for phase03's authored player trigger47,
// followed by phase4/controller map2 at8735, before Blast initial8770.
// This event prepares routing only; admission still owns scene arrival.
// The caller obtains owner from its already verified stored character identity.
func devilsBlastApproachEvent(role int, scene, phase string, epoch float64, owner uint64, in StoryIncident) (game.Event, bool, error) {
	if role != 1 || scene != "refinery" || phase != "reach_blast" || owner == 0 || epoch <= 0 || math.IsNaN(epoch) || math.IsInf(epoch, 0) || math.Trunc(epoch) != epoch || epoch > 9007199254740991 {
		return game.Event{}, false, nil
	}
	player, key, err := DecodeSensorIncident2665(in)
	if err != nil || player != owner {
		return game.Event{}, false, nil
	}
	refinery, err := packageScene("devils-lair", "aa58dac2")
	if err != nil {
		return game.Event{}, false, err
	}
	def, err := refinery.sensorNamed("3c3ec728", "phase03.obj_s1_phase03_m1._player_trigger", 29)
	if err != nil {
		return game.Event{}, false, err
	}
	bound, err := def.sensorKey()
	if err != nil {
		return game.Event{}, false, err
	}
	if key != bound {
		return game.Event{}, false, nil
	}
	return game.Event{ID: fmt.Sprintf("strike/trigger/%g/blast_approach", epoch), Type: "strike.sensor.signal", Data: map[string]any{"name": "blast_approach", "epoch": epoch}}, true, nil
}
