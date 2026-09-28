package bap

import (
	"fmt"
	"hash/fnv"
	"strconv"
	"strings"
)

// Late phases use authored objective names and the Lair's map slot. Package
// object80cb930d explicitly places phase05 and phase06 in map21. Applying those
// phases on the mission's owned objective commands is reconstruction, not a
// captured Sepiks script. Phase07's empty objective has no inferred activation.
func devilsLairLatePhaseController(command string) ([]byte, bool, error) {
	var objective string
	switch command {
	case "objective.activate/devils_lair_reach_lair":
		objective = "phase05.obj_s1_phase05_m1._player_objective"
	case "objective.activate/devils_lair_sepiks_guards":
		objective = "phase05.obj_s1_phase05_m2._player_objective"
	case "objective.activate/devils_lair_sepiks":
		objective = "phase06.obj_s1_phase06_m1._player_objective"
	default:
		return nil, false, nil
	}
	scene, err := devilsLairSepiksSceneDefinition()
	if err != nil {
		return nil, true, err
	}
	def, err := scene.sensorNamed("3c3ec728", objective, 32)
	if err != nil {
		return nil, true, err
	}
	if def.AuthSchema == nil || *def.AuthSchema != "80802a1b" || def.SenseSchema != nil || !def.Global || scene.MapBubble != 21 {
		return nil, true, fmt.Errorf("unsupported strike late phase placement")
	}
	phase, _, _ := strings.Cut(def.Name, ".")
	index, err := strconv.Atoi(strings.TrimPrefix(phase, "phase"))
	if err != nil {
		return nil, true, err
	}
	h := fnv.New32() // authored D1 name hashes use FNV-1, not FNV-1a
	_, _ = h.Write([]byte(phase))
	baseline, err := devilsLairWalkerController()
	if err != nil {
		return nil, true, err
	}
	r, err := rewriteDevilsLairPhaseController(baseline, int32(index), h.Sum32(), scene.MapBubble)
	if err != nil {
		return nil, true, err
	}
	body, err := buildMissionRecordBody(StorySensorKey{0x4786c0e0, 16, 3}, r.Data, r.Bits)
	return body, true, err
}

// Fresh Walker controller state. The retained mission supplies elapsed clocks;
// this constructor never imports an earlier player's activation time.
func devilsLairWalkerController() (initialSensorRecord, error) {
	life := initialActivityLifetimeState(ActivityLifetimePlaying)
	life.PhaseIndex, life.PhaseHash, life.MapBubble = 4, 0x45bc13aa, 2
	return life.record(false)
}

func rewriteDevilsLairPhaseController(baseline initialSensorRecord, phaseIndex int32, phaseHash uint32, mapBubble int32) (initialSensorRecord, error) {
	if !validDevilsLairController(baseline) {
		return initialSensorRecord{}, fmt.Errorf("unsupported strike controller authority layout")
	}
	count, err := devilsLairPostgamePhaseIndex()
	if err != nil {
		return initialSensorRecord{}, err
	}
	if phaseIndex < 0 || phaseIndex >= count || mapBubble < 0 || mapBubble >= 65 || phaseHash == EmptyDefinitionHash {
		return initialSensorRecord{}, fmt.Errorf("invalid strike active phase")
	}
	life, err := readActivityLifetimeRecord(baseline)
	if err != nil {
		return initialSensorRecord{}, err
	}
	life.Phase, life.Unknown01, life.Unknown02 = ActivityLifetimePlaying, -1, true
	life.PhaseIndex, life.PhaseHash, life.MapBubble = phaseIndex, phaseHash, mapBubble
	return life.record(false)
}
