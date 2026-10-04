package bap

import (
	"fmt"
	"strconv"
	"strings"
)

// Late phases use authored objective names and the Lair's map slot. Package
// object80cb930d explicitly places phase05 and phase06 in map21. Applying those
// phases on the mission's owned objective commands is reconstruction, not a
// captured Sepiks script. Phase07's empty objective has no inferred activation.
func devilsLairLatePhaseController(command string) ([]byte, bool, error) {
	commands, handled, err := devilsLairLateCommands(command)
	if err != nil || !handled {
		return nil, handled, err
	}
	for _, c := range commands {
		if _, ok := c.State.(ActivityLifetimeState); !ok {
			continue
		}
		key, err := c.sensorKey("devils-lair")
		if err != nil {
			return nil, true, err
		}
		record, err := c.State.record(false)
		if err != nil {
			return nil, true, err
		}
		body, err := buildMissionRecordBody(key, record.Data, record.Bits)
		return body, true, err
	}
	return nil, false, nil
}

func devilsLairAuthoredLatePhase(objective string) (ActivityLifetimeState, error) {
	scene, err := devilsLairSepiksSceneDefinition()
	if err != nil {
		return ActivityLifetimeState{}, err
	}
	def, err := scene.sensorNamed("3c3ec728", objective, 32)
	if err != nil {
		return ActivityLifetimeState{}, err
	}
	if def.AuthSchema == nil || *def.AuthSchema != "80802a1b" || def.SenseSchema != nil || !def.Global {
		return ActivityLifetimeState{}, fmt.Errorf("unsupported strike late phase placement")
	}
	phase, _, _ := strings.Cut(def.Name, ".")
	index, err := strconv.Atoi(strings.TrimPrefix(phase, "phase"))
	if err != nil {
		return ActivityLifetimeState{}, err
	}
	life := initialActivityLifetimeState(ActivityLifetimePlaying)
	life.PhaseIndex, life.PhaseHash, life.MapBubble = int32(index), authoredPhaseHash(phase), scene.MapBubble
	return life, nil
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

func validDevilsLairController(baseline initialSensorRecord) bool {
	state, err := readActivityLifetimeRecord(baseline)
	return err == nil && len(state.Parameters) == 0 && len(state.Unknown4E8) == 0
}
