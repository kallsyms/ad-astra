package bap

import "fmt"

// buildDevilsLairPostgameBody reconstructs the common controller transition
// using the strike's own admission layout. It supplies neither statistics nor
// rewards. The end phase index is derived from the authored phase list. Caller
// supplies ownership/identity rewriting and final outgoing clock. No native
// strike ending is available; the preserved opaque tail remains unresolved.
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
	fixture, ok, err := LoadSelectedAccountBurstFixture("strike-player-ready")
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("strike controller admission fixture unavailable")
	}
	var baseline initialSensorRecord
	matches := 0
	key := StorySensorKey{Key: 0x4786c0e0, Variant: 16, Index: 3}
	for _, response := range fixture.Responses {
		if response.RowKind != SASensorAuthUpdate {
			continue
		}
		parsed, err := parseSensorInitializationRecords(response.Body)
		if err != nil {
			return nil, fmt.Errorf("strike controller admission: %w", err)
		}
		for _, record := range parsed.Records {
			if record.Key == key {
				baseline = record.initialSensorRecord
				matches++
			}
		}
	}
	if matches != 1 {
		return nil, fmt.Errorf("strike controller admission has %d matches", matches)
	}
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
	var state uint64
	switch stage {
	case "prepare":
		state = 7 // decoded6: countdown
	case "present":
		state = 8 // decoded7: results
	default:
		return nil, 0, fmt.Errorf("unsupported strike postgame stage %q", stage)
	}
	var w SchemaBitWriter
	w.WriteBit(false)
	w.WriteBit(true) // preserve live constructor; authority only
	w.WriteUint(state, 4)
	w.WriteUint(1, 3)
	w.WriteBit(false)
	w.WriteUint(uint64(uint32(phaseIndex)^0x80000000), 32)
	w.WriteUint(EmptyDefinitionHash, 32)
	w.WriteUint(0x7fffffff, 32)
	for bit := 106; bit < baseline.Bits; bit++ {
		w.WriteBit(bitAt(baseline.Data, bit) != 0)
	}
	return w.Bytes(), w.BitLen(), nil
}

func validDevilsLairController(baseline initialSensorRecord) bool {
	return !(baseline.Bits != 341 || len(baseline.Data) != 43 || baseline.Data[42]&7 != 0 || bitAt(baseline.Data, 1) == 0 || readMSBUintBits(baseline.Data, 106, 6) != 0 || readMSBUintBits(baseline.Data, 338, 3) != 0)
}
