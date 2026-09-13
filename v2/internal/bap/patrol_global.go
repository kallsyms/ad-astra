package bap

import "fmt"

// The shared Mothyards transport fixtures come from The Dark Within. Patrol
// must retain its own activity identity on the public host. September 11
// Patrol connection 4 frames 5182/5374 independently confirm the compact
// descriptor's index 90 and patrol_deltas_com01 name. The insertion reference
// changes to 48/a9276ae3 at crossing on all three streams.
func patrolMothyardsGlobal(body []byte, crossed bool) ([]byte, error) {
	if (len(body) != 195 && len(body) != 351) || readMSBUintBits(body, globalActivityBubbleCountBit, 32) != 0x80000016 {
		return nil, fmt.Errorf("unexpected Patrol Mothyards global layout")
	}
	out := append([]byte(nil), body...)
	if len(out) == 195 {
		if readMSBUintBits(out, patrolActivityVariableCountBit, 6) != 0 {
			return nil, fmt.Errorf("unexpected public-host variable map")
		}
		writeBits(out, patrolActivityDescriptorResolvedIndexBit, encodeBiasedI16(patrolDeltasActivityIndex), 16)
		writeBits(out, patrolActiveActivityIndexBit, encodeBiasedI16(patrolDeltasActivityIndex), 16)
		writeBits(out, patrolScenarioIdentifierBit, encodeBiasedU8String(patrolDeltasActivityIdentifier, 40), 320)
	}
	if crossed {
		writeMSBUintBits(out, globalActivityInsertionPointBit, 10, 49)
		writeMSBUintBits(out, globalActivitySpawnHashBit, 32, 0xa9276ae3)
	}
	return out, nil
}
