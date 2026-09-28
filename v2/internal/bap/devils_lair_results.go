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
	// 808008a3 has no per-field presence. Its variable map is at106 (6-bit
	// count); the final optional-index vector has a3-bit count at338. Exactly
	//341 bits proves both empty vectors. Never transplant the story controller's
	//407-bit layout with its foreign 6620573f bool variable.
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
	return !(baseline.Bits != 341 || len(baseline.Data) != 43 || baseline.Data[42]&7 != 0 || bitAt(baseline.Data, 1) == 0 || readMSBUintBits(baseline.Data, 106, 6) != 0 || readMSBUintBits(baseline.Data, 338, 3) != 0)
}
