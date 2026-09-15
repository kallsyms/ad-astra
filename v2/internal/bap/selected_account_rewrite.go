package bap

import (
	"bytes"
	"encoding/binary"
	"math"
	"math/big"
)

const selectedAccountPeerRecordLen = 60

const venusIshtarActivityKey uint32 = 0x0385bdb2

const (
	venusGlobalActivityStateBodyLen          = 342
	venusActivityDescriptorResolvedIndexBit  = 0x7b8
	venusActivityDescriptorIdentifierBit     = 0x7d0
	venusActivityDescriptorIdentifierHashBit = 0x910
	venusActiveActivityIndexBit              = 0x930
	venusScenarioIdentifierBit               = 0x970

	// Every D1 global-activity row begins with the same fixed prefix: bubble
	// count, 64 signed bubble selectors, an activity-local insertion point,
	// spawn hash, and installed activity-resource checksum. The nested tail's bit offsets vary
	// with the activity-variable map; these offsets are for the compact,
	// variable-free patrol_deltas_com01 carrier captured on 2026-07-30.
	globalActivityBubbleCountBit              = 0x43
	globalActivityBubbleSelectorsBit          = 0x63
	globalActivityInsertionPointBit           = 0x263
	globalActivitySpawnHashBit                = 0x26d
	globalActivityChecksumBit                 = 0x28d
	patrolGlobalActivityStateBodyLen          = 195
	patrolActivityVariableCountBit            = 0x2ae
	patrolActivityDescriptorResolvedIndexBit  = 0x31e
	patrolActivityDescriptorIdentifierBit     = 0x336
	patrolActivityDescriptorIdentifierHashBit = 0x476
	patrolActiveActivityIndexBit              = 0x496
	patrolScenarioIdentifierBit               = 0x4d6
	patrolCarrierWorldserverTimeBit           = 0x2d5
	patrolPlainsGlobalActivityStateBodyLen    = 351
	patrolPlainsActivityVariableCount         = 15
	patrolPlainsDescriptorControlBit          = 0x7f7
	patrolPlainsDescriptorResolvedIndexBit    = 0x7fa
	patrolPlainsDescriptorIdentifierBit       = 0x812
	patrolPlainsDescriptorIdentifierHashBit   = 0x952
	patrolPlainsActiveActivityIndexBit        = 0x972
	patrolPlainsScenarioIdentifierBit         = 0x9b2
	patrolPlainsEndBit                        = 0xaf2

	dreadnaughtPatrolActivityIdentifier       = "hiveship_patrols_1"
	dreadnaughtPatrolActivityIdentifierHash   = uint32(0xbdb85af5)
	dreadnaughtPatrolActivityIndex            = int16(91)
	dreadnaughtTouchdownActivityIndex         = int16(272)
	venusIshtarActivityIdentifier             = "act_venus_m02_southern_tides"
	venusIshtarActivityIdentifierHash         = uint32(0x6d4a34f4)
	venusIshtarActivityIndex                  = int16(184)
	patrolDeltasActivityIdentifier            = "patrol_deltas_com01"
	patrolDeltasActivityIndex                 = int16(90)
	patrolPlainsActivityIdentifier            = "patrol_plains_com01"
	patrolPlainsActivityIdentifierHash        = uint32(0x07c2bdb2)
	patrolPlainsActivityIndex                 = int16(92)
	patrolPlainsCosmodromeAccessActivityIndex = int16(90)
	patrolPlainsBubbleCount                   = 29
	patrolPlainsOasisInsertionPoint           = 46
	patrolPlainsOasisSpawnHash                = uint32(0x198b9b1f)
	patrolPlainsPrimaryActivityChecksum       = uint32(0x3997675b)
)

type activityAuthorityTarget struct {
	identifier     string
	identifierHash uint32
	activityIndex  int16
}

var dreadnaughtActivityAuthorityTargets = map[string]activityAuthorityTarget{
	// mission_touchdown is the level-28 public "The Dreadnaught" activity
	// (0xbe2a2b4d), whose active 1.24 Activity-node short ID is 272. The
	// scenario-root ordinal 83 belongs to a different catalog and resolves to
	// public activity 0x670ac18a (The Summoning Pits) when used here.
	ActivityAuthorityOverrideDreadnaughtTouchdown: {"mission_touchdown", 0x368a1501, dreadnaughtTouchdownActivityIndex},
	ActivityAuthorityOverrideDreadnaughtPatrol:    {dreadnaughtPatrolActivityIdentifier, dreadnaughtPatrolActivityIdentifierHash, dreadnaughtPatrolActivityIndex},
}

var (
	venusEmptyActivityIdentifier     = encodeBiasedU8String("", 40)
	venusIshtarScenarioIdentifier    = encodeBiasedU8String("act_venus_m02_southern_tides", 40)
	dreadnaughtPatrolIdentifier      = encodeBiasedU8String(dreadnaughtPatrolActivityIdentifier, 40)
	venusResolvedActivityIndex184    = encodeBiasedI16(venusIshtarActivityIndex)
	dreadnaughtPatrolIndex91         = encodeBiasedI16(dreadnaughtPatrolActivityIndex)
	venusEmptyActivityIdentifierHash = []byte{0x81, 0x1c, 0x9d, 0xc5}
	dreadnaughtPatrolIdentifierHash  = []byte{0xbd, 0xb8, 0x5a, 0xf5}
)

const (
	venusRosterPayloadLen                  = 4177
	venusRosterFirstCharacterKeyBit        = 0x4c6
	venusRosterFirstCharacterLevelBit      = 0x79b
	venusRosterFirstCharacterLevelFloatBit = 0x7bc
	venusRosterFirstCharacterLevelMaxBit   = 0x7dd

	// The Venus 0x30d274d2 selected-character snapshot is the authoritative
	// in-session counterpart to the generated roster. Schema
	// 0x80801954 -> 0x80801755 places the integer level and two matching
	// fractional-level floats at these MSB-first offsets. The level-10 source
	// values are shape checks, not assumptions about arbitrary row layouts.
	venusCharacterStateBodyLen          = 1954
	venusCharacterStateLevelBit         = 0x14a
	venusCharacterStateLevelFloatBit    = 0x16b
	venusCharacterStateLevelMaxFloatBit = 0x18c
)

var (
	venusRosterFirstCharacterKey    = []byte{0x20, 0x00, 0x00, 0x00, 0x0e, 0xf3, 0x5e, 0xc8}
	venusRosterCapturedLevel10      = []byte{0x80, 0x00, 0x00, 0x0a}
	venusRosterCapturedLevelFloat10 = []byte{0x41, 0x23, 0x04, 0x53}
)

// rewriteResourceListCharacterLevel updates present level fields in gameplay
// schema808017fd.root3 (80801855). It leaves Light, equipment and all absent
// fields unchanged. Selector cards are independently synthesized from the DB.
func rewriteResourceListCharacterLevel(payload []byte, level uint32) ([]byte, int, error) {
	return rewriteResourceListCharacterLevelForKey(payload, level, selectedCharacterResourceKey)
}
func rewriteResourceListCharacterLevelForKey(payload []byte, level uint32, key uint64) ([]byte, int, error) {
	if level == 0 || level > 40 {
		return payload, 0, nil
	}
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		return payload, 0, err
	}
	rewritten := 0
	for pi := range list.Parents {
		p := &list.Parents[pi]
		if p.Type != ResourceParentWorld {
			continue
		}
		for ci := range p.Children {
			c := &p.Children[ci]
			if c.Token != BAP7BTokenCharacterState || c.Key != key || len(c.Body) == 0 {
				continue
			}
			r := newBubbleReader(c.Body)
			skipSelectedAppearancePrefix(r)
			if !r.bit() {
				if r.err != nil {
					return payload, 0, r.err
				}
				continue
			}
			changed := false
			for field := range 3 {
				if !r.bit() {
					continue
				}
				bit := r.BitOffset()
				r.u(32)
				if r.err != nil {
					return payload, 0, r.err
				}
				value := uint64(math.Float32bits(float32(level)))
				if field == 0 {
					value = uint64(level) + 0x80000000
				}
				writeMSBUintBits(c.Body, bit, 32, value)
				changed = true
			}
			if r.err != nil {
				return payload, 0, r.err
			}
			if changed {
				rewritten++
			}
		}
	}
	if rewritten == 0 {
		return payload, 0, nil
	}
	out, err := list.MarshalPayload()
	return out, rewritten, err
}

// rewriteVenusRosterFirstCharacterLevel projects the three level values in the
// first character of the known two-character Venus generated 0x00ce fixture.
// The integer is biased by 0x80000000; the two float fields carry the same
// fractional level in the capture. Every source value is shape-checked before
// mutation because this generated-response container is not yet generally
// decoded.
func rewriteVenusRosterFirstCharacterLevel(payload []byte, level uint32) ([]byte, bool) {
	if level == 0 || level > 40 || len(payload) != venusRosterPayloadLen ||
		!bitRangeEqual(payload, venusRosterFirstCharacterKeyBit, venusRosterFirstCharacterKey, 64) ||
		!bitRangeEqual(payload, venusRosterFirstCharacterLevelBit, venusRosterCapturedLevel10, 32) ||
		!bitRangeEqual(payload, venusRosterFirstCharacterLevelFloatBit, venusRosterCapturedLevelFloat10, 32) ||
		!bitRangeEqual(payload, venusRosterFirstCharacterLevelMaxBit, venusRosterCapturedLevelFloat10, 32) {
		return payload, false
	}
	out := append([]byte(nil), payload...)
	var integer [4]byte
	var fractional [4]byte
	binary.BigEndian.PutUint32(integer[:], level+0x80000000)
	binary.BigEndian.PutUint32(fractional[:], math.Float32bits(float32(level)))
	writeBits(out, venusRosterFirstCharacterLevelBit, integer[:], 32)
	writeBits(out, venusRosterFirstCharacterLevelFloatBit, fractional[:], 32)
	writeBits(out, venusRosterFirstCharacterLevelMaxBit, fractional[:], 32)
	return out, true
}

var selectedAccountPeerNATMask = []byte{
	0x00, 0xff, 0x00, 0xff, 0x00, 0x00,
	0x00, 0xff, 0x00, 0xff, 0x00, 0x00,
}

var (
	towerMissionHostAuthority10Tail    = []byte{0xc4, 0x00, 0x03, 0xc4, 0xd1, 0xa8}
	towerMissionHostAuthority10Trailer = []byte{0xc3, 0x2a, 0x10, 0x00}
	towerMissionHostAuthority13Tail    = []byte{0xa8, 0x33, 0x02, 0x39, 0x3b, 0x8b, 0x00, 0x00, 0x00}
	towerMissionHostAuthority13Trailer = []byte{0x30, 0xc4, 0x05, 0x60}
	// These five-byte packed activity keys are isolated by the same-session
	// 22/23-byte authority pair in the 2026-07-30 Eye of a Gate Lord capture
	// and the 2026-07-28 Ishtar response used by the live Venus projection.
	venusEyeAuthorityActivityKey    = []byte{0xf7, 0x4d, 0x0f, 0xc8, 0x40}
	venusIshtarAuthorityActivityKey = []byte{0x81, 0xc2, 0xde, 0xd9, 0x40}
)

type selectedAccountDiffSpan struct {
	start         int
	end           int
	allowZeroLive bool
}

type selectedAccountSetupDerivedRewrite struct {
	captured []byte
	live     []byte
}

type selectedAccountPeerRecordSpan struct {
	startBit int
	endBit   int
}

func rewriteVenusEyeAuthority23ActivityKey(responses []SelectedAccountResponse) ([]SelectedAccountResponse, bool) {
	out := append([]SelectedAccountResponse(nil), responses...)
	rewritten := false
	for i := range out {
		if out[i].RowKind != SAReplicateMembership {
			continue
		}
		body := append([]byte(nil), out[i].Body...)
		if replaceAllEqualLength(body, venusEyeAuthorityActivityKey, venusIshtarAuthorityActivityKey) {
			out[i].Body = body
			rewritten = true
		}
	}
	return out, rewritten
}

// rewriteSelectedAccountActivityKey projects a 32-bit investment activity key
// wherever it is packed in a selected-account membership bitstream. The same
// Ishtar key is observed at bit offset 1 in ordinary membership rows and at a
// byte boundary in the later authority rows, so matching a fixed five-byte
// window is not sufficient.
func rewriteSelectedAccountActivityKey(responses []SelectedAccountResponse, from, to uint32) ([]SelectedAccountResponse, int) {
	if from == to {
		return responses, 0
	}
	var fromBytes [4]byte
	var toBytes [4]byte
	binary.BigEndian.PutUint32(fromBytes[:], from)
	binary.BigEndian.PutUint32(toBytes[:], to)

	out := append([]SelectedAccountResponse(nil), responses...)
	rewritten := 0
	for i := range out {
		if out[i].RowKind != SAReplicateMembership || len(out[i].Body) < len(fromBytes) {
			continue
		}
		body := append([]byte(nil), out[i].Body...)
		bodyRewritten := false
		for startBit := 0; startBit+32 <= len(body)*8; startBit++ {
			if !bitRangeEqual(body, startBit, fromBytes[:], 32) {
				continue
			}
			writeBits(body, startBit, toBytes[:], 32)
			rewritten++
			bodyRewritten = true
			startBit += 31
		}
		if bodyRewritten {
			out[i].Body = body
		}
	}
	return out, rewritten
}

// rewriteVenusGlobalActivityStateForDreadnaught replaces the activity identity
// in the captured Ishtar global-activity row. The public Director selection
// remains unchanged and the Dreadnaught is never projected into Director
// unlock state. Active Activity-node short ID 91 resolves the shipped patrol;
// it must not be generalized from the surrounding package-local root ordinals.
// The client requires this nonnegative Activity-node short ID before it will
// begin the selected-account activity connection; the internal root name/hash
// alone are not a resolver.
func rewriteVenusGlobalActivityStateForDreadnaught(responses []SelectedAccountResponse) ([]SelectedAccountResponse, int) {
	return rewriteVenusGlobalActivityStatePortable(
		responses,
		dreadnaughtPatrolActivityIdentifier,
		dreadnaughtPatrolActivityIdentifierHash,
		dreadnaughtPatrolActivityIndex,
	)
}

func rewriteVenusGlobalActivityStatePortable(responses []SelectedAccountResponse, identifier string, identifierHash uint32, activityIndex int16) ([]SelectedAccountResponse, int) {
	portableIdentifier := encodeBiasedU8String(identifier, 40)
	var portableIdentifierHash [4]byte
	binary.BigEndian.PutUint32(portableIdentifierHash[:], identifierHash)
	portableActivityIndex := encodeBiasedI16(activityIndex)
	out := append([]SelectedAccountResponse(nil), responses...)
	rewritten := 0
	for i := range out {
		body := out[i].Body
		if out[i].RowKind != SAGlobalActivityState || !isCapturedVenusIshtarGlobalActivityState(body) {
			continue
		}
		body = append([]byte(nil), body...)
		writeBits(body, venusActivityDescriptorResolvedIndexBit, portableActivityIndex, 16)
		writeBits(body, venusActivityDescriptorIdentifierBit, portableIdentifier, 40*8)
		writeBits(body, venusActivityDescriptorIdentifierHashBit, portableIdentifierHash[:], 32)
		writeBits(body, venusActiveActivityIndexBit, portableActivityIndex, 16)
		writeBits(body, venusScenarioIdentifierBit, portableIdentifier, 40*8)
		out[i].Body = body
		rewritten++
	}
	return out, rewritten
}

func isCapturedVenusIshtarGlobalActivityState(body []byte) bool {
	return len(body) == venusGlobalActivityStateBodyLen &&
		bitRangeEqual(body, venusActivityDescriptorResolvedIndexBit, venusResolvedActivityIndex184, 16) &&
		bitRangeEqual(body, venusActivityDescriptorIdentifierBit, venusEmptyActivityIdentifier, 40*8) &&
		bitRangeEqual(body, venusActivityDescriptorIdentifierHashBit, venusEmptyActivityIdentifierHash, 32) &&
		bitRangeEqual(body, venusActiveActivityIndexBit, venusResolvedActivityIndex184, 16) &&
		bitRangeEqual(body, venusScenarioIdentifierBit, venusIshtarScenarioIdentifier, 40*8)
}

// rewriteVenusGlobalActivityStateForPatrolPlainsOasis replaces the entire
// captured Venus mission state with a real, locally authoritative patrol
// state before projecting patrol_plains_com01 / oasis into it. This is
// deliberately not a Venus tail-identity rewrite: the resulting row has the
// patrol variable-map shape, target 29-bubble map, Oasis insertion point,
// spawn hash, and Plains activity checksum. The Director card can remain
// Ishtar because the selected-account authority row owns the internal
// activity transition. The FNV hash of the requested slice-set name
// ("oasis" = 0x299009a8) is not the checksum field at bit 0x28d.
func rewriteVenusGlobalActivityStateForPatrolPlainsOasis(responses []SelectedAccountResponse, patrolCarrier []byte, activityIndexValue int16) ([]SelectedAccountResponse, int) {
	return rewriteGlobalActivityStateForPatrolPlainsOasis(responses, patrolCarrier, activityIndexValue, true)
}

// rewriteAnyGlobalActivityStateForPatrolPlainsOasis is the explicit
// Cosmodrome-carrier variant of the Venus projection above. Once the main
// session has accepted the Cosmodrome patrol Director selection, the next
// captured global-activity row is only a transport carrier: replace it in
// full, because the target patrol state has a different bitstream length and
// variable-map shape. The caller is responsible for limiting this to the
// patrol-plains override and an active Cosmodrome patrol selection.
func rewriteAnyGlobalActivityStateForPatrolPlainsOasis(responses []SelectedAccountResponse, patrolCarrier []byte, activityIndexValue int16) ([]SelectedAccountResponse, int) {
	return rewriteGlobalActivityStateForPatrolPlainsOasis(responses, patrolCarrier, activityIndexValue, false)
}

func rewriteGlobalActivityStateForPatrolPlainsOasis(responses []SelectedAccountResponse, patrolCarrier []byte, activityIndexValue int16, requireVenusCarrier bool) ([]SelectedAccountResponse, int) {
	if !isCapturedPatrolDeltasGlobalActivityState(patrolCarrier) {
		return responses, 0
	}
	projected, ok := buildPatrolPlainsOasisGlobalActivityState(patrolCarrier, activityIndexValue)
	if !ok {
		return responses, 0
	}

	out := append([]SelectedAccountResponse(nil), responses...)
	rewritten := 0
	for i := range out {
		if out[i].RowKind != SAGlobalActivityState || (requireVenusCarrier && !isCapturedVenusIshtarGlobalActivityState(out[i].Body)) {
			continue
		}
		out[i].Body = append([]byte(nil), projected...)
		rewritten++
	}
	return out, rewritten
}

// buildPatrolPlainsOasisGlobalActivityState constructs the target's native
// variable-map shape instead of relabeling a variable-free Mars patrol row.
// The three leading values come from initializer tag 0x80a585b8, referenced by
// active Activity-node 92; the remaining booleans are the shared captured Mars
// progression state. Keeping this builder common to the main authority path
// makes its state structurally match the external activity replay.
func buildPatrolPlainsOasisGlobalActivityState(patrolCarrier []byte, activityIndexValue int16) ([]byte, bool) {
	if !isCapturedPatrolDeltasGlobalActivityState(patrolCarrier) {
		return nil, false
	}

	projected := make([]byte, patrolPlainsGlobalActivityStateBodyLen)
	writeMSBUintBits(projected, 0, 1, 1)
	writeMSBUintBits(projected, 1, 1, 1)
	writeMSBUintBits(projected, globalActivityBubbleCountBit, 32, 0x80000000+patrolPlainsBubbleCount)
	for i := 0; i < 64; i++ {
		selector := uint64(0x7f)
		if i < patrolPlainsBubbleCount {
			selector = 0x80
		}
		writeMSBUintBits(projected, globalActivityBubbleSelectorsBit+i*8, 8, selector)
	}
	writeMSBUintBits(projected, globalActivityInsertionPointBit, 10, patrolPlainsOasisInsertionPoint+1)
	writeMSBUintBits(projected, globalActivitySpawnHashBit, 32, uint64(patrolPlainsOasisSpawnHash))
	writeMSBUintBits(projected, globalActivityChecksumBit, 32, uint64(patrolPlainsPrimaryActivityChecksum))
	writeMSBUintBits(projected, 0x2ad, 1, 1)
	writeMSBUintBits(projected, patrolActivityVariableCountBit, 6, patrolPlainsActivityVariableCount)

	bit := 0x2b4
	appendBool := func(key uint32, value bool) {
		writeMSBUintBits(projected, bit, 32, uint64(key))
		bit += 32
		writeMSBUintBits(projected, bit, 1, 1)
		bit++
		writeMSBUintBits(projected, bit, 32, 0x80800004)
		bit += 32
		if value {
			writeMSBUintBits(projected, bit, 1, 1)
		}
		bit++
	}
	appendU8Array16 := func(key uint32, values [16]byte) {
		writeMSBUintBits(projected, bit, 32, uint64(key))
		bit += 32
		writeMSBUintBits(projected, bit, 1, 1)
		bit++
		writeMSBUintBits(projected, bit, 32, 0x80804376)
		bit += 32
		for _, value := range values {
			writeMSBUintBits(projected, bit, 8, uint64(value)+0x80)
			bit += 8
		}
	}

	appendBool(0x06e8f892, true)
	appendU8Array16(0x66a8938f, [16]byte{4, 1, 1, 3, 3, 1, 5})
	appendU8Array16(0xf00beea0, [16]byte{1, 10, 15, 1, 1, 20, 30})
	sharedBools := []struct {
		key   uint32
		value bool
	}{
		{0x13bde3ae, false},
		{0x13bde3af, false},
		{0x13bde3ac, false},
		{0x78c87fdd, false},
		{0xcad58de0, false},
		{0xcad58de3, false},
		{0x4bf49688, false},
		{0xd97716a8, false},
		{0x42cf25b4, true},
		{0x039c3505, false},
		{0x8d2661a5, true},
		{0x3f6557c9, true},
	}
	for _, variable := range sharedBools {
		appendBool(variable.key, variable.value)
	}

	writeMSBUintBits(projected, bit, 32, EmptyDefinitionHash)
	bit += 32
	bit++
	writeMSBUintBits(projected, bit, 64, readMSBUintBits(patrolCarrier, patrolCarrierWorldserverTimeBit, 64))
	bit += 64
	writeMSBUintBits(projected, bit, 6, 0)
	bit += 6
	// Captured shipping Tower, Moon, Venus, Mars mission, and patrol states use
	// biased descriptor control value 1. The residual Plains target needs value
	// 2: live A/B runs showed value 1 immediately enters peer-reservation churn,
	// while value 2 advances to the activity-authority state exchange. Keep
	// that non-shipping resolver state coherent with the target's durable name
	// and hash instead of pairing it with the shipping empty-name sentinel.
	writeMSBUintBits(projected, bit, 3, 2)
	bit += 3
	if bit != patrolPlainsDescriptorResolvedIndexBit {
		return nil, false
	}
	writeBits(projected, bit, encodeBiasedI16(activityIndexValue), 16)
	bit += 16
	writeMSBUintBits(projected, bit, 8, 0x7f)
	bit += 8
	if bit != patrolPlainsDescriptorIdentifierBit {
		return nil, false
	}
	writeBits(projected, bit, encodeBiasedU8String(patrolPlainsActivityIdentifier, 40), 40*8)
	bit += 40 * 8
	if bit != patrolPlainsDescriptorIdentifierHashBit {
		return nil, false
	}
	writeMSBUintBits(projected, bit, 32, uint64(patrolPlainsActivityIdentifierHash))
	bit += 32
	if bit != patrolPlainsActiveActivityIndexBit {
		return nil, false
	}
	writeBits(projected, bit, encodeBiasedI16(activityIndexValue), 16)
	bit += 16
	writeMSBUintBits(projected, bit, 16, 0x7fff)
	bit += 16
	writeMSBUintBits(projected, bit, 32, 0x7fffffff)
	bit += 32
	if bit != patrolPlainsScenarioIdentifierBit {
		return nil, false
	}
	writeBits(projected, bit, encodeBiasedU8String(patrolPlainsActivityIdentifier, 40), 40*8)
	bit += 40 * 8
	if bit != patrolPlainsEndBit {
		return nil, false
	}
	return projected, true
}

func isCapturedPatrolDeltasGlobalActivityState(body []byte) bool {
	if len(body) != patrolGlobalActivityStateBodyLen ||
		readMSBUintBits(body, globalActivityBubbleCountBit, 32) != 0x80000016 ||
		readMSBUintBits(body, globalActivityInsertionPointBit, 10) != 49 ||
		readMSBUintBits(body, globalActivitySpawnHashBit, 32) != 0xa9276ae3 ||
		readMSBUintBits(body, globalActivityChecksumBit, 32) != 0xe354f1ea ||
		readMSBUintBits(body, patrolActivityVariableCountBit, 6) != 0 ||
		!bitRangeEqual(body, patrolActivityDescriptorResolvedIndexBit, encodeBiasedI16(patrolDeltasActivityIndex), 16) ||
		!bitRangeEqual(body, patrolActivityDescriptorIdentifierBit, venusEmptyActivityIdentifier, 40*8) ||
		!bitRangeEqual(body, patrolActivityDescriptorIdentifierHashBit, venusEmptyActivityIdentifierHash, 32) ||
		!bitRangeEqual(body, patrolActiveActivityIndexBit, encodeBiasedI16(patrolDeltasActivityIndex), 16) ||
		!bitRangeEqual(body, patrolScenarioIdentifierBit, encodeBiasedU8String(patrolDeltasActivityIdentifier, 40), 40*8) {
		return false
	}
	for i := 0; i < 64; i++ {
		want := uint64(0x7f)
		if i < 22 {
			want = 0x80
		}
		if readMSBUintBits(body, globalActivityBubbleSelectorsBit+i*8, 8) != want {
			return false
		}
	}
	return true
}

func encodeBiasedI16(value int16) []byte {
	out := make([]byte, 2)
	binary.BigEndian.PutUint16(out, uint16(value)+0x8000)
	return out
}

func encodeBiasedU8String(value string, width int) []byte {
	out := make([]byte, width)
	for i := range out {
		out[i] = 0x80
	}
	for i := 0; i < len(value) && i < len(out); i++ {
		out[i] = value[i] + 0x80
	}
	return out
}

// rewriteVenusEyeWorldAuthority23MembershipForIshtar replaces the one
// mission-specific membership row in the Eye-of-a-Gate-Lord 23-byte authority
// burst with the native Ishtar Collective row captured at the equivalent
// post-peer boundary. The Eye row is one byte longer and retains active-state
// bits beyond the packed activity key, so rewriting only that key still causes
// the Ishtar client to abdicate authority immediately after the response.
// Keep the Eye status/account rows and their capture-backed timing; only the
// membership body is sourced from the Ishtar fixture.
func rewriteVenusEyeWorldAuthority23MembershipForIshtar(responses, ishtarResponses []SelectedAccountResponse) ([]SelectedAccountResponse, bool) {
	out := append([]SelectedAccountResponse(nil), responses...)
	var ishtarMembership []byte
	for _, response := range ishtarResponses {
		if response.RowKind == SAReplicateMembership && len(response.Body) == 38 &&
			bytes.Contains(response.Body, venusIshtarAuthorityActivityKey) {
			ishtarMembership = response.Body
			break
		}
	}
	if len(ishtarMembership) == 0 {
		return responses, false
	}
	for i := range out {
		if out[i].RowKind != SAReplicateMembership || len(out[i].Body) != 39 {
			continue
		}
		out[i].Body = append([]byte(nil), ishtarMembership...)
		return out, true
	}
	return responses, false
}

// selectedAccountPeerRecordSpans finds the 60-byte Demonware peer records
// embedded directly in selected-account authoritative and membership rows.
// Unlike Director protobuf peer records, these are neither byte-aligned nor
// prefixed by 0a 3c. Use the fixed NAT mask and the two non-zero sockaddrs to
// anchor their MSB-first bitstream shape.
func selectedAccountPeerRecordSpans(payload []byte) []selectedAccountPeerRecordSpan {
	var spans []selectedAccountPeerRecordSpan
	recordBits := selectedAccountPeerRecordLen * 8
	maskBits := len(selectedAccountPeerNATMask) * 8
	for maskStartBit := 14 * 8; maskStartBit+maskBits <= len(payload)*8; maskStartBit++ {
		if !bitRangeEqual(payload, maskStartBit, selectedAccountPeerNATMask, maskBits) {
			continue
		}
		startBit := maskStartBit - 14*8
		endBit := startBit + recordBits
		if endBit > len(payload)*8 {
			continue
		}
		record := extractBits(payload, startBit, recordBits)
		privateEndpoint := record[8:14]
		publicEndpoint := record[26:32]
		if allZeroBytes(privateEndpoint) || allZeroBytes(publicEndpoint) ||
			binary.LittleEndian.Uint16(privateEndpoint[4:6]) == 0 ||
			binary.LittleEndian.Uint16(publicEndpoint[4:6]) == 0 {
			continue
		}
		spans = append(spans, selectedAccountPeerRecordSpan{startBit: startBit, endBit: endBit})
		maskStartBit = endBit - 1
	}
	return spans
}

func selectedAccountPeerRecord(payload []byte) ([]byte, bool) {
	spans := selectedAccountPeerRecordSpans(payload)
	if len(spans) != 1 {
		return nil, false
	}
	return extractBits(payload, spans[0].startBit, spans[0].endBit-spans[0].startBit), true
}

// rewriteSelectedAccountResponsePeerRecords projects the live client's
// transport identity into captured membership rows. The response deliberately
// changes bytes 32:44 (account identity plus membership flags), so retain that
// response-owned span while replacing the session id, both endpoints, and the
// security-key tail from the live authoritative update.
func rewriteSelectedAccountResponsePeerRecords(response SelectedAccountResponse, liveRecord []byte) (SelectedAccountResponse, bool) {
	if len(liveRecord) != selectedAccountPeerRecordLen {
		return response, false
	}
	spans := selectedAccountPeerRecordSpans(response.Body)
	if len(spans) == 0 {
		return response, false
	}
	response.Body = append([]byte(nil), response.Body...)
	for _, span := range spans {
		writeBits(response.Body, span.startBit, liveRecord[0:32], 32*8)
		writeBits(response.Body, span.startBit+44*8, liveRecord[44:60], 16*8)
	}
	return response, true
}

// rewriteSelectedAccountResponsePeerRecordExact is reserved for peer-prep
// rows which echo the complete record previously published by the client.
// Ordinary membership rows own bytes 32:44 and must continue using the
// partial transport projection above.
func rewriteSelectedAccountResponsePeerRecordExact(response SelectedAccountResponse, liveRecord []byte) (SelectedAccountResponse, bool) {
	if len(liveRecord) != selectedAccountPeerRecordLen {
		return response, false
	}
	spans := selectedAccountPeerRecordSpans(response.Body)
	if len(spans) == 0 {
		return response, false
	}
	response.Body = append([]byte(nil), response.Body...)
	for _, span := range spans {
		writeBits(response.Body, span.startBit, liveRecord, selectedAccountPeerRecordLen*8)
	}
	return response, true
}

// rewriteSelectedAccountMissionHostAuthority10Mirror projects the compact
// local host's preceding 10-byte authority request into the May 29 no-peer
// membership row. The captured row packs body[4:] at bit 72 and the request
// trailer at bit 120; neither field is byte-family-compatible with RPCS3.
func rewriteSelectedAccountMissionHostAuthority10Mirror(responses []SelectedAccountResponse, live SelectedAccountRequest) ([]SelectedAccountResponse, bool) {
	if live.Kind != SAClientAuthoritativeDataUpdate || len(live.Body) != 10 {
		return responses, false
	}
	out := append([]SelectedAccountResponse(nil), responses...)
	rewritten := false
	for i := range out {
		if out[i].RowKind != SAReplicateMembership || len(out[i].Body) != 26 ||
			!bitRangeEqual(out[i].Body, 72, towerMissionHostAuthority10Tail, len(towerMissionHostAuthority10Tail)*8) ||
			!bitRangeEqual(out[i].Body, 120, towerMissionHostAuthority10Trailer, len(towerMissionHostAuthority10Trailer)*8) {
			continue
		}
		out[i].Body = append([]byte(nil), out[i].Body...)
		writeBits(out[i].Body, 72, live.Body[4:], len(live.Body[4:])*8)
		writeBits(out[i].Body, 120, live.Trailer[:], len(live.Trailer)*8)
		rewritten = true
	}
	return out, rewritten
}

// rewriteSelectedAccountMissionHostStateAuthority10Mirror projects the compact
// authority tail into the state row emitted after the host's initial
// 163-byte/10-byte/heartbeat request batch. Body bytes 6:10 begin at bit 4249
// of the 538-byte kind-0x05 body, followed by the first 23 trailer bits; the
// row ends before the trailer's final nine zero bits.
func rewriteSelectedAccountMissionHostStateAuthority10Mirror(responses []SelectedAccountResponse, live SelectedAccountRequest) ([]SelectedAccountResponse, bool) {
	if live.Kind != SAClientAuthoritativeDataUpdate || len(live.Body) != 10 {
		return responses, false
	}
	out := append([]SelectedAccountResponse(nil), responses...)
	rewritten := false
	for i := range out {
		if out[i].RowKind != SelectedAccountKind(0x05) || len(out[i].Body) != 538 ||
			!bitRangeEqual(out[i].Body, 4249, towerMissionHostAuthority10Tail[2:], len(towerMissionHostAuthority10Tail[2:])*8) ||
			!bitRangeEqual(out[i].Body, 4281, towerMissionHostAuthority10Trailer, 23) {
			continue
		}
		out[i].Body = append([]byte(nil), out[i].Body...)
		writeBits(out[i].Body, 4249, live.Body[6:], len(live.Body[6:])*8)
		writeBits(out[i].Body, 4281, live.Trailer[:], 23)
		rewritten = true
	}
	return out, rewritten
}

// rewriteSelectedAccountMissionHostStateAuthority171Mirror handles the retry
// family in which RPCS3 folds the same 55 selector/trailer bits into its
// 171-byte state request at bit 1140 instead of sending a separate 10-byte
// request. The leading 03c4 marker identifies the packed mirror.
func rewriteSelectedAccountMissionHostStateAuthority171Mirror(responses []SelectedAccountResponse, live SelectedAccountRequest) ([]SelectedAccountResponse, bool) {
	if live.Kind != SAClientAuthoritativeDataUpdate || len(live.Body) != 171 ||
		!bitRangeEqual(live.Body, 1140, []byte{0x03, 0xc4}, 16) {
		return responses, false
	}
	mirror := extractBits(live.Body, 1140, 55)
	out := append([]SelectedAccountResponse(nil), responses...)
	rewritten := false
	for i := range out {
		if out[i].RowKind != SelectedAccountKind(0x05) || len(out[i].Body) != 538 ||
			!bitRangeEqual(out[i].Body, 4249, towerMissionHostAuthority10Tail[2:], len(towerMissionHostAuthority10Tail[2:])*8) ||
			!bitRangeEqual(out[i].Body, 4281, towerMissionHostAuthority10Trailer, 23) {
			continue
		}
		out[i].Body = append([]byte(nil), out[i].Body...)
		writeBits(out[i].Body, 4249, mirror, 55)
		rewritten = true
	}
	return out, rewritten
}

// rewriteSelectedAccountMissionHostAuthority171Mirror reconstructs the
// 10-byte authority mirror used by the 26-byte membership row from the retry
// request's merged 55-bit fragment. The omitted c400 prefix and final nine
// zero trailer bits are stable in both the captured and local authority form.
func rewriteSelectedAccountMissionHostAuthority171Mirror(responses []SelectedAccountResponse, live SelectedAccountRequest) ([]SelectedAccountResponse, bool) {
	if live.Kind != SAClientAuthoritativeDataUpdate || len(live.Body) != 171 ||
		!bitRangeEqual(live.Body, 1140, []byte{0x03, 0xc4}, 16) {
		return responses, false
	}
	mirror := extractBits(live.Body, 1140, 55)
	tail := make([]byte, 6)
	copy(tail, []byte{0xc4, 0x00})
	writeBits(tail, 16, mirror, 32)
	var trailer [4]byte
	writeBits(trailer[:], 0, extractBits(mirror, 32, 23), 23)

	out := append([]SelectedAccountResponse(nil), responses...)
	rewritten := false
	for i := range out {
		if out[i].RowKind != SAReplicateMembership || len(out[i].Body) != 26 ||
			!bitRangeEqual(out[i].Body, 72, towerMissionHostAuthority10Tail, len(towerMissionHostAuthority10Tail)*8) ||
			!bitRangeEqual(out[i].Body, 120, towerMissionHostAuthority10Trailer, len(towerMissionHostAuthority10Trailer)*8) {
			continue
		}
		out[i].Body = append([]byte(nil), out[i].Body...)
		writeBits(out[i].Body, 72, tail, len(tail)*8)
		writeBits(out[i].Body, 120, trailer[:], len(trailer)*8)
		rewritten = true
	}
	return out, rewritten
}

// rewriteSelectedAccountMissionHostAuthority13Mirror performs the equivalent
// projection for the heartbeat membership snapshot. Its 13-byte authority
// body tail begins at bit 72 and its trailer begins at bit 144.
func rewriteSelectedAccountMissionHostAuthority13Mirror(responses []SelectedAccountResponse, live SelectedAccountRequest) ([]SelectedAccountResponse, bool) {
	if live.Kind != SAClientAuthoritativeDataUpdate || len(live.Body) != 13 {
		return responses, false
	}
	out := append([]SelectedAccountResponse(nil), responses...)
	rewritten := false
	for i := range out {
		if out[i].RowKind != SAReplicateMembership || len(out[i].Body) != 1691 ||
			!bitRangeEqual(out[i].Body, 72, towerMissionHostAuthority13Tail, len(towerMissionHostAuthority13Tail)*8) ||
			!bitRangeEqual(out[i].Body, 144, towerMissionHostAuthority13Trailer, len(towerMissionHostAuthority13Trailer)*8) {
			continue
		}
		out[i].Body = append([]byte(nil), out[i].Body...)
		writeBits(out[i].Body, 72, live.Body[4:], len(live.Body[4:])*8)
		writeBits(out[i].Body, 144, live.Trailer[:], len(live.Trailer)*8)
		rewritten = true
	}
	return out, rewritten
}

func extractBits(payload []byte, bitOffset, bitCount int) []byte {
	out := make([]byte, (bitCount+7)/8)
	for bit := 0; bit < bitCount; bit++ {
		setBit(out, bit, bitAt(payload, bitOffset+bit))
	}
	return out
}

func (f SelectedAccountBurstFixture) ResponsesForLiveRequest(livePayload []byte) []SelectedAccountResponse {
	liveReq, err := ParseSelectedAccountRequest(livePayload)
	if err != nil {
		return f.ResponsesForLiveToken(f.CapturedToken)
	}
	out := make([]SelectedAccountResponse, 0, len(f.Responses))
	for _, response := range f.Responses {
		// Match the original captured echo before any partial identity/token
		// rewrites change it. Otherwise the exact-prefix guard always fails
		// when those fields differ and leaves stale peer data in the reply.
		response, _ = rewriteSelectedAccountJoinResultMirror(response, f.CapturedRequestPayload, livePayload)
		payload := response.Marshal()
		payload, _ = rewriteSelectedAccountTokenPayload(payload, f.CapturedToken[:], liveReq.ServiceToken[:])
		payload, _ = rewriteSelectedAccountRequestPayload(payload, f.CapturedRequestPayload, livePayload)
		payload, _ = rewriteSelectedAccountSetupDerivedPayload(payload, f.CapturedRequestPayload, livePayload)
		rewritten, err := ParseSelectedAccountResponse(payload)
		if err != nil {
			response.ServiceToken = liveReq.ServiceToken
			response.Body = rewriteSelectedAccountTokenBytes(response.Body, f.CapturedToken[:], liveReq.ServiceToken[:])
			out = append(out, response)
			continue
		}
		rewritten.Context = response.Context
		out = append(out, rewritten)
	}
	return out
}

// The setup kind-0x04 row starts with an exact echo of the join request from
// body offset +4 through the four-byte request trailer. Projecting only known
// identity spans is insufficient when a newer client/capture changes another
// opaque setup field. Preserve the captured row tail, but source the complete
// echoed prefix from the live request.
func rewriteSelectedAccountJoinResultMirror(response SelectedAccountResponse, capturedRequest, liveRequest []byte) (SelectedAccountResponse, bool) {
	if response.RowKind != 0x04 ||
		len(capturedRequest) != len(liveRequest) ||
		len(capturedRequest) < selectedAccountRequestBodyOffset+4 {
		return response, false
	}
	capturedMirror := capturedRequest[selectedAccountRequestBodyOffset+4:]
	liveMirror := liveRequest[selectedAccountRequestBodyOffset+4:]
	if len(response.Body) < len(capturedMirror) ||
		!bytes.Equal(response.Body[:len(capturedMirror)], capturedMirror) {
		return response, false
	}
	response.Body = append([]byte(nil), response.Body...)
	copy(response.Body[:len(liveMirror)], liveMirror)
	return response, true
}

func rewriteSelectedAccountResponseWithSetup(response SelectedAccountResponse, capturedSetup, liveSetup []byte) SelectedAccountResponse {
	payload := response.Marshal()
	rewritten := false
	if rewrittenPayload, ok := rewriteSelectedAccountRequestPayload(payload, capturedSetup, liveSetup); ok {
		payload = rewrittenPayload
		rewritten = true
	}
	if rewrittenPayload, ok := rewriteSelectedAccountSetupIdentityPayload(payload, capturedSetup, liveSetup); ok {
		payload = rewrittenPayload
		rewritten = true
	}
	if rewrittenPayload, ok := rewriteSelectedAccountSetupDerivedPayload(payload, capturedSetup, liveSetup); ok {
		payload = rewrittenPayload
		rewritten = true
	}
	// Sensor records pack the activity service reference at different bit
	// offsets depending on the preceding ownership map and records. The
	// shifted byte mirror above only reaches the small startup snapshot.
	// The intro 0x12 admission response also embeds two such references.
	if response.RowKind == SASensorAuthUpdate || response.RowKind == 0x12 {
		captured, cok := parseSelectedAccountSetupDerivedFields(capturedSetup)
		live, lok := parseSelectedAccountSetupDerivedFields(liveSetup)
		if cok && lok && !allZeroBytes(captured.serviceTokenSuffix) {
			out := append([]byte(nil), payload...)
			if replaceAllEqualLengthBits(out[17:], captured.serviceTokenSuffix, live.serviceTokenSuffix) {
				payload, rewritten = out, true
			}
		}
	}
	if rewrittenPayload, ok := rewriteSelectedAccountIdentityBitsPayload(payload, capturedSetup, liveSetup); ok {
		payload = rewrittenPayload
		rewritten = true
	}
	if rewrittenPayload, ok := rewriteSelectedAccountSetupBitMirrorsPayload(payload, capturedSetup, liveSetup); ok {
		payload = rewrittenPayload
		rewritten = true
	}
	if !rewritten {
		return response
	}
	parsed, err := ParseSelectedAccountResponse(payload)
	if err != nil {
		return response
	}
	parsed.Context = response.Context
	return parsed
}

func rewriteSelectedAccountTokenPayload(payload, capturedToken, liveToken []byte) ([]byte, bool) {
	if len(payload) < 17 || payload[0] != DefaultSelectedAccountVariant || !selectedAccountTokensCanRewrite(capturedToken, liveToken) {
		return payload, false
	}
	out := append([]byte(nil), payload...)
	rewritten := false
	if bytes.Equal(out[1:9], capturedToken) {
		copy(out[1:9], liveToken)
		rewritten = true
	}
	bodyStart, bodyEnd, ok := selectedAccountResponseBodyBounds(payload)
	if ok {
		rewritten = replaceAllEqualLength(out[bodyStart:bodyEnd], capturedToken, liveToken) || rewritten
		if capturedBodyToken, liveBodyToken, ok := selectedAccountBodyTokenVariant(capturedToken, liveToken); ok {
			rewritten = replaceAllEqualLength(out[bodyStart:bodyEnd], capturedBodyToken, liveBodyToken) || rewritten
		}
	}
	if !rewritten {
		return payload, false
	}
	return out, true
}

func rewriteSelectedAccountTokenBytes(body, capturedToken, liveToken []byte) []byte {
	out := append([]byte(nil), body...)
	replaceAllEqualLength(out, capturedToken, liveToken)
	if capturedBodyToken, liveBodyToken, ok := selectedAccountBodyTokenVariant(capturedToken, liveToken); ok {
		replaceAllEqualLength(out, capturedBodyToken, liveBodyToken)
	}
	return out
}

func selectedAccountTokensCanRewrite(capturedToken, liveToken []byte) bool {
	return len(capturedToken) == 8 &&
		len(liveToken) == 8 &&
		!bytes.Equal(capturedToken, liveToken) &&
		!allZeroBytes(capturedToken) &&
		!allZeroBytes(liveToken)
}

func selectedAccountBodyTokenVariant(capturedToken, liveToken []byte) ([]byte, []byte, bool) {
	if len(capturedToken) != 8 || len(liveToken) != 8 {
		return nil, nil, false
	}
	if !bytes.Equal(capturedToken[:2], []byte{0x00, 0x00}) || !bytes.Equal(liveToken[:2], []byte{0x00, 0x00}) {
		return nil, nil, false
	}
	capturedBodyToken := capturedToken[2:]
	liveBodyToken := liveToken[2:]
	if bytes.Equal(capturedBodyToken, liveBodyToken) || allZeroBytes(capturedBodyToken) {
		return nil, nil, false
	}
	return capturedBodyToken, liveBodyToken, true
}

func rewriteSelectedAccountRequestPayload(payload, capturedRequest, liveRequest []byte) ([]byte, bool) {
	spans := selectedAccountSetupLiveMirrorSpans(capturedRequest, liveRequest)
	if len(spans) == 0 {
		return payload, false
	}
	_, bodyStart, bodyEnd, ok := selectedAccountResponseBodyRange(payload)
	if !ok {
		return payload, false
	}
	out := append([]byte(nil), payload...)
	if !rewriteSelectedAccountRequestSpansInRange(out[bodyStart:bodyEnd], capturedRequest, liveRequest, spans) {
		return payload, false
	}
	return out, true
}

func selectedAccountSetupLiveMirrorSpans(capturedRequest, liveRequest []byte) []selectedAccountDiffSpan {
	if _, _, ok := parseSelectedAccountSetup03RequestForRewrite(capturedRequest); !ok {
		return nil
	}
	if _, _, ok := parseSelectedAccountSetup03RequestForRewrite(liveRequest); !ok {
		return nil
	}
	allowed := []selectedAccountDiffSpan{
		selectedAccountSetupPayloadSpan(selectedAccountSetup03Body04Offset, 4, false),
		selectedAccountSetupPayloadSpan(selectedAccountSetup03Body0BOffset, 5, false),
		selectedAccountSetupPayloadSpan(selectedAccountSetup03AccountID10Offset, 8, true),
		selectedAccountSetupPayloadSpan(selectedAccountSetup03Body18Offset, 8, false),
		selectedAccountSetupPayloadSpan(selectedAccountSetup03Body30Offset, 8, false),
		selectedAccountSetupPayloadSpan(selectedAccountSetup03BodyD1Offset, 9, false),
		selectedAccountSetupPayloadSpan(selectedAccountSetup03BodyE0Offset, 8, true),
	}
	var spans []selectedAccountDiffSpan
	for _, span := range allowed {
		if span.start < 0 || span.end > len(capturedRequest) || span.end > len(liveRequest) {
			continue
		}
		if bytes.Equal(capturedRequest[span.start:span.end], liveRequest[span.start:span.end]) {
			continue
		}
		spans = append(spans, span)
	}
	return spans
}

func rewriteSelectedAccountSetupDerivedPayload(payload, capturedRequest, liveRequest []byte) ([]byte, bool) {
	responseKind, bodyStart, bodyEnd, ok := selectedAccountResponseBodyRange(payload)
	if !ok {
		return payload, false
	}
	pairs := selectedAccountSetupDerivedRewritePairs(responseKind, capturedRequest, liveRequest)
	if len(pairs) == 0 {
		return payload, false
	}
	out := append([]byte(nil), payload...)
	rewritten := false
	for _, pair := range pairs {
		if len(pair.captured) == 0 || len(pair.captured) != len(pair.live) || bytes.Equal(pair.captured, pair.live) {
			continue
		}
		rewritten = replaceAllEqualLength(out[bodyStart:bodyEnd], pair.captured, pair.live) || rewritten
	}
	if !rewritten {
		return payload, false
	}
	return out, true
}

func rewriteSelectedAccountSetupIdentityPayload(payload, capturedRequest, liveRequest []byte) ([]byte, bool) {
	_, bodyStart, bodyEnd, ok := selectedAccountResponseBodyRange(payload)
	if !ok {
		return payload, false
	}
	spans := selectedAccountSetupIdentityRewriteSpans(capturedRequest, liveRequest)
	if len(spans) == 0 {
		return payload, false
	}
	out := append([]byte(nil), payload...)
	if !rewriteSelectedAccountRequestSpansInRange(out[bodyStart:bodyEnd], capturedRequest, liveRequest, spans) {
		return payload, false
	}
	return out, true
}

func selectedAccountSetupIdentityRewriteSpans(capturedRequest, liveRequest []byte) []selectedAccountDiffSpan {
	if _, _, ok := parseSelectedAccountSetup03RequestForRewrite(capturedRequest); !ok {
		return nil
	}
	if _, _, ok := parseSelectedAccountSetup03RequestForRewrite(liveRequest); !ok {
		return nil
	}
	candidates := []selectedAccountDiffSpan{
		selectedAccountSetupPayloadSpan(selectedAccountSetup03AccountID10Offset, 8, true),
		selectedAccountSetupPayloadSpan(selectedAccountSetup03BodyE0Offset, 8, true),
		selectedAccountSetupPayloadSpan(selectedAccountSetup03BodyE0Offset+2, 6, true),
	}
	var spans []selectedAccountDiffSpan
	for _, span := range candidates {
		if span.start < 0 || span.end > len(capturedRequest) || span.end > len(liveRequest) {
			continue
		}
		if bytes.Equal(capturedRequest[span.start:span.end], liveRequest[span.start:span.end]) {
			continue
		}
		spans = append(spans, span)
	}
	return spans
}

func rewriteSelectedAccountIdentityBitsPayload(payload, capturedRequest, liveRequest []byte) ([]byte, bool) {
	_, bodyStart, bodyEnd, ok := selectedAccountResponseBodyRange(payload)
	if !ok {
		return payload, false
	}
	capturedIdentity, ok := selectedAccountSetupAccountIdentity(capturedRequest)
	if !ok || allZeroBytes(capturedIdentity) {
		return payload, false
	}
	liveIdentity, ok := selectedAccountSetupAccountIdentity(liveRequest)
	if !ok || len(liveIdentity) != len(capturedIdentity) || bytes.Equal(capturedIdentity, liveIdentity) {
		return payload, false
	}
	out := append([]byte(nil), payload...)
	if !replaceAllEqualLengthBits(out[bodyStart:bodyEnd], capturedIdentity, liveIdentity) {
		return payload, false
	}
	return out, true
}

// The kind-0x0b setup state encodes several join-request fields at non-byte
// aligned offsets. Two hardware setup pairs (Tower and Venus) demonstrate the
// exact mirrors below, and the RPCS3 request varies several more of them. Raw
// byte replacement cannot reach these values; replace the observed bit
// sequences while retaining the surrounding packed flags.
func rewriteSelectedAccountSetupBitMirrorsPayload(payload, capturedRequest, liveRequest []byte) ([]byte, bool) {
	responseKind, bodyStart, bodyEnd, ok := selectedAccountResponseBodyRange(payload)
	if !ok || responseKind != 0x0b {
		return payload, false
	}
	if _, _, ok := parseSelectedAccountSetup03RequestForRewrite(capturedRequest); !ok {
		return payload, false
	}
	if _, _, ok := parseSelectedAccountSetup03RequestForRewrite(liveRequest); !ok {
		return payload, false
	}
	spans := []selectedAccountDiffSpan{
		selectedAccountSetupPayloadSpan(selectedAccountSetup03AccountID10Offset, selectedAccountSetup03AccountIDMatchLen, true),
		selectedAccountSetupPayloadSpan(selectedAccountSetup03Body18Offset, 8, false),
		selectedAccountSetupPayloadSpan(selectedAccountSetup03Body30Offset, 8, false),
		selectedAccountSetupPayloadSpan(0x39, 3, false),
		selectedAccountSetupPayloadSpan(0x3e, 2, false),
		selectedAccountSetupPayloadSpan(0x46, 6, false),
		selectedAccountSetupPayloadSpan(0x5c, 3, false),
		selectedAccountSetupPayloadSpan(0x61, 10, false),
		selectedAccountSetupPayloadSpan(0xb8, 9, false),
		selectedAccountSetupPayloadSpan(selectedAccountSetup03BodyD1Offset, 9, false),
		selectedAccountSetupPayloadSpan(selectedAccountSetup03BodyE0Offset, 8, true),
		selectedAccountSetupPayloadSpan(selectedAccountSetup03BodyE0Offset+2, 6, true),
	}
	out := append([]byte(nil), payload...)
	rewritten := false
	for _, span := range spans {
		if span.start < 0 || span.end > len(capturedRequest) || span.end > len(liveRequest) {
			continue
		}
		oldValue := capturedRequest[span.start:span.end]
		newValue := liveRequest[span.start:span.end]
		if len(oldValue) < 2 || bytes.Equal(oldValue, newValue) || allZeroBytes(oldValue) {
			continue
		}
		if allZeroBytes(newValue) && !span.allowZeroLive {
			continue
		}
		rewritten = replaceAllEqualLengthBits(out[bodyStart:bodyEnd], oldValue, newValue) || rewritten
	}
	if !rewritten {
		return payload, false
	}
	return out, true
}

func selectedAccountSetupAccountIdentity(payload []byte) ([]byte, bool) {
	_, body, ok := parseSelectedAccountSetup03RequestForRewrite(payload)
	if !ok {
		return nil, false
	}
	return body.AccountIdentityMatchBytes(), true
}

func selectedAccountSetupDerivedRewritePairs(responseKind SelectedAccountKind, capturedRequest, liveRequest []byte) []selectedAccountSetupDerivedRewrite {
	captured, ok := parseSelectedAccountSetupDerivedFields(capturedRequest)
	if !ok {
		return nil
	}
	live, ok := parseSelectedAccountSetupDerivedFields(liveRequest)
	if !ok {
		return nil
	}
	switch responseKind {
	case 0x05:
		return []selectedAccountSetupDerivedRewrite{{
			captured: selectedAccountShiftLeftBE(captured.serviceTokenSuffix, 2, 7, 0),
			live:     selectedAccountShiftLeftBE(live.serviceTokenSuffix, 2, 7, 0),
		}}
	case 0x0b:
		return []selectedAccountSetupDerivedRewrite{
			{
				captured: selectedAccountShiftLeftBE(captured.field18, 6, 9, 0x10),
				live:     selectedAccountShiftLeftBE(live.field18, 6, 9, 0x10),
			},
			{
				captured: selectedAccountShiftLeftBE(captured.field30, 6, 9, 0x39),
				live:     selectedAccountShiftLeftBE(live.field30, 6, 9, 0x39),
			},
			{
				captured: selectedAccountShiftRightBE(captured.fieldD1, 4, 9),
				live:     selectedAccountShiftRightBE(live.fieldD1, 4, 9),
			},
		}
	default:
		return nil
	}
}

type selectedAccountSetupDerivedFields struct {
	serviceTokenSuffix []byte
	field18            []byte
	field30            []byte
	fieldD1            []byte
}

func parseSelectedAccountSetupDerivedFields(payload []byte) (selectedAccountSetupDerivedFields, bool) {
	var fields selectedAccountSetupDerivedFields
	request, body, ok := parseSelectedAccountSetup03RequestForRewrite(payload)
	if !ok {
		return fields, false
	}
	if request.ServiceToken[0] != 0 || request.ServiceToken[1] != 0 {
		return fields, false
	}
	fields.serviceTokenSuffix = append([]byte(nil), request.ServiceToken[2:8]...)
	fields.field18 = append([]byte(nil), body.UnkBody18[:]...)
	fields.field30 = append([]byte(nil), body.UnkBody30[:]...)
	fields.fieldD1 = append([]byte(nil), body.UnkBodyD1[:]...)
	return fields, true
}

func parseSelectedAccountSetup03RequestForRewrite(payload []byte) (SelectedAccountRequest, SelectedAccountSetup03Body, bool) {
	request, body, err := ParseSelectedAccountSetup03Request(payload)
	if err != nil {
		return SelectedAccountRequest{}, SelectedAccountSetup03Body{}, false
	}
	return request, body, true
}

func selectedAccountSetupPayloadSpan(bodyOffset, length int, allowZeroLive bool) selectedAccountDiffSpan {
	start := selectedAccountRequestBodyOffset + bodyOffset
	return selectedAccountDiffSpan{
		start:         start,
		end:           start + length,
		allowZeroLive: allowZeroLive,
	}
}

func rewriteSelectedAccountRequestSpansInRange(out, capturedRequest, liveRequest []byte, spans []selectedAccountDiffSpan) bool {
	rewritten := false
	for _, span := range spans {
		oldValue := capturedRequest[span.start:span.end]
		newValue := liveRequest[span.start:span.end]
		if len(oldValue) < 4 || bytes.Equal(oldValue, newValue) || allZeroBytes(oldValue) {
			continue
		}
		if allZeroBytes(newValue) && !span.allowZeroLive {
			continue
		}
		rewritten = replaceAllEqualLength(out, oldValue, newValue) || rewritten
	}
	return rewritten
}

func selectedAccountRequestKind(payload []byte) SelectedAccountKind {
	if len(payload) < 13 {
		return 0
	}
	return SelectedAccountKind(binary.BigEndian.Uint32(payload[9:13]))
}

func selectedAccountRequestDeclaredBodyLen(payload []byte) (int, bool) {
	if len(payload) < 17 {
		return 0, false
	}
	bodyLen := int(binary.BigEndian.Uint32(payload[13:17]))
	if bodyLen < 0 || 17+bodyLen+4 > len(payload) {
		return 0, false
	}
	return bodyLen, true
}

func selectedAccountResponseBodyRange(payload []byte) (SelectedAccountKind, int, int, bool) {
	if len(payload) < 17 || payload[0] != DefaultSelectedAccountVariant {
		return 0, 0, 0, false
	}
	bodyLen := int(binary.BigEndian.Uint32(payload[13:17]))
	if bodyLen < 0 || 17+bodyLen > len(payload) {
		return 0, 0, 0, false
	}
	return SelectedAccountKind(binary.BigEndian.Uint32(payload[9:13])), 17, 17 + bodyLen, true
}

func selectedAccountResponseBodyBounds(payload []byte) (int, int, bool) {
	_, start, end, ok := selectedAccountResponseBodyRange(payload)
	return start, end, ok
}

func selectedAccountShiftLeftBE(value []byte, shift uint, outLen int, orValue uint64) []byte {
	if outLen <= 0 {
		return nil
	}
	n := new(big.Int).SetBytes(value)
	n.Lsh(n, shift)
	if orValue != 0 {
		n.Or(n, new(big.Int).SetUint64(orValue))
	}
	return selectedAccountFixedWidthBigInt(n, outLen)
}

func selectedAccountShiftRightBE(value []byte, shift uint, outLen int) []byte {
	if outLen <= 0 {
		return nil
	}
	n := new(big.Int).SetBytes(value)
	n.Rsh(n, shift)
	return selectedAccountFixedWidthBigInt(n, outLen)
}

func selectedAccountFixedWidthBigInt(n *big.Int, outLen int) []byte {
	out := make([]byte, outLen)
	encoded := n.Bytes()
	if len(encoded) > outLen {
		encoded = encoded[len(encoded)-outLen:]
	}
	copy(out[outLen-len(encoded):], encoded)
	return out
}

func replaceAllEqualLength(buf, oldValue, newValue []byte) bool {
	if len(oldValue) == 0 || len(oldValue) != len(newValue) || bytes.Equal(oldValue, newValue) {
		return false
	}
	replaced := false
	for search := 0; search+len(oldValue) <= len(buf); {
		index := bytes.Index(buf[search:], oldValue)
		if index < 0 {
			break
		}
		index += search
		copy(buf[index:index+len(newValue)], newValue)
		search = index + len(newValue)
		replaced = true
	}
	return replaced
}

func replaceAllEqualLengthBits(buf, oldValue, newValue []byte) bool {
	if len(oldValue) == 0 || len(oldValue) != len(newValue) || bytes.Equal(oldValue, newValue) {
		return false
	}
	patternBits := len(oldValue) * 8
	totalBits := len(buf) * 8
	replaced := false
	for bitOffset := 0; bitOffset+patternBits <= totalBits; {
		if bitRangeEqual(buf, bitOffset, oldValue, patternBits) {
			writeBits(buf, bitOffset, newValue, patternBits)
			bitOffset += patternBits
			replaced = true
			continue
		}
		bitOffset++
	}
	return replaced
}

func bitRangeEqual(buf []byte, bitOffset int, pattern []byte, patternBits int) bool {
	for i := 0; i < patternBits; i++ {
		if bitAt(buf, bitOffset+i) != bitAt(pattern, i) {
			return false
		}
	}
	return true
}

func writeBits(buf []byte, bitOffset int, pattern []byte, patternBits int) {
	for i := 0; i < patternBits; i++ {
		setBit(buf, bitOffset+i, bitAt(pattern, i))
	}
}

func bitAt(buf []byte, bitOffset int) byte {
	return (buf[bitOffset/8] >> (7 - uint(bitOffset%8))) & 1
}

func setBit(buf []byte, bitOffset int, value byte) {
	mask := byte(1 << (7 - uint(bitOffset%8)))
	if value == 0 {
		buf[bitOffset/8] &^= mask
		return
	}
	buf[bitOffset/8] |= mask
}

func allZeroBytes(data []byte) bool {
	for _, b := range data {
		if b != 0 {
			return false
		}
	}
	return true
}
