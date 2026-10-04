package bap

import "fmt"

// buildDevilsLairPostgameBody reconstructs the common controller transition
// using the common typed activity lifetime. It supplies neither statistics nor
// rewards. The end phase index is derived from the authored phase list. Caller
// supplies ownership/identity rewriting and final outgoing clock. No native
// strike ending is available; phase selection remains explicit reconstruction.
func buildDevilsLairPostgameBody(stage string) ([]byte, error) {
	phaseIndex, err := devilsLairPostgamePhaseIndex()
	if err != nil {
		return nil, err
	}
	scene, err := packageScene("devils-lair", "9c04bad4")
	if err != nil {
		return nil, err
	}
	definition, err := scene.sensorNamed("4786c0e0", "lifetime", 16)
	if err != nil || definition.Index != 3 || definition.AuthSchema == nil || *definition.AuthSchema != "808008a3" || definition.SenseSchema != nil {
		return nil, fmt.Errorf("strike controller catalog binding unavailable")
	}
	baseline, err := initialActivityLifetimeState(ActivityLifetimePlaying).record(false)
	if err != nil {
		return nil, err
	}
	key := StorySensorKey{Key: 0x4786c0e0, Variant: 16, Index: 3}
	data, bits, err := rewriteDevilsLairPostgameController(baseline, stage, phaseIndex)
	if err != nil {
		return nil, err
	}
	return buildMissionRecordBody(key, data, bits)
}

func rewriteDevilsLairPostgameController(baseline initialSensorRecord, stage string, phaseIndex int32) ([]byte, int, error) {
	// The strike lifetime owns no mission parameter or optional-index entries.
	if !validDevilsLairController(baseline) {
		return nil, 0, fmt.Errorf("unsupported strike controller authority layout")
	}
	endPhase, err := devilsLairPostgamePhaseIndex()
	if err != nil {
		return nil, 0, err
	}
	if phaseIndex != endPhase {
		return nil, 0, fmt.Errorf("strike postgame phase index does not match authored phase count")
	}
	life, err := readActivityLifetimeRecord(baseline)
	if err != nil {
		return nil, 0, err
	}
	switch stage {
	case "prepare":
		life.Phase = ActivityLifetimeCountdown
	case "present":
		life.Phase = ActivityLifetimeResults
	default:
		return nil, 0, fmt.Errorf("unsupported strike postgame stage %q", stage)
	}
	life.Unknown01, life.Unknown02 = 0, false
	life.PhaseIndex, life.PhaseHash, life.MapBubble = phaseIndex, EmptyDefinitionHash, -1
	record, err := life.record(false)
	return record.Data, record.Bits, err
}

func validDevilsLairController(baseline initialSensorRecord) bool {
	state, err := readActivityLifetimeRecord(baseline)
	return err == nil && len(state.Parameters) == 0 && len(state.Unknown4E8) == 0
}
