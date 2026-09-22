package bap

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"testing"
)

var replayPatrolDeltasAuthorityPayloadHex = "010000f1370709c40500000001000000c3" + hex.EncodeToString(capturedReplayPatrolDeltasGlobalActivityState())

const replayMarsExclusionAuthorityPayloadHex = "010000f134070741310000000100000156" +
	"c00000000000000010000003b0101010101010101010101010101010101010101010101010101010100fefefefefefefefefefefefefefefefefefefefefefefefefefefefefefefefefefefe49408e4ee2fd76932e4e66a8938fc04021bb4241c241c24241c040404040404040407805f750602010dda060606060606060202020202020202004ef78ebb0100000813bde3afc040000204ef78eb30100000878c87fddc040000232b56378301000008cad58de3c040000212fd25a2301000008d97716a8c040000210b3c96d301000009039c3505c0400002234998697010000093f6557c9c040000260472771400000000d4d887d00180c17f80808080808080808080808080808080808080808080808080808080808080808080808080808080811c9dc580c17fff7fffffffe1e3f4dfede1f2f3dfedb0b1dff6e1ecece5f9808080808080808080808080808080808080808080"

func TestRewriteReplayActivityAuthorityPayloadPatrolPlainsOasis(t *testing.T) {
	payload := mustDecodeReplayActivityAuthorityHex(t, replayPatrolDeltasAuthorityPayloadHex)
	original := append([]byte(nil), payload...)
	out, rewritten := rewriteReplayActivityAuthorityPayload(payload, ReplayActivityAuthorityOverridePatrolPlainsOasis)
	if !rewritten {
		t.Fatal("captured patrol authority row was not rewritten")
	}
	if !bytes.Equal(payload, original) {
		t.Fatal("rewrite mutated its input")
	}
	body, ok := capturedSelectedAccountResponseBody(out, 0x01)
	if !ok || len(body) != patrolReplayGlobalActivityStateBodyLen {
		t.Fatalf("projected body shape: ok=%v len=%d", ok, len(body))
	}
	if got := readMSBUintBits(body, patrolReplayGlobalActivityBubbleCountBit, 32); got != 0x8000001d {
		t.Fatalf("bubble count = %#x, want biased 29", got)
	}
	for i := 0; i < 64; i++ {
		want := uint64(0x7f)
		if i < patrolReplayPlainsBubbleCount {
			want = 0x80
		}
		if got := readMSBUintBits(body, patrolReplayGlobalActivityBubbleSelectorsBit+i*8, 8); got != want {
			t.Fatalf("bubble selector %d = %#x, want %#x", i, got, want)
		}
	}
	if got := readMSBUintBits(body, patrolReplayGlobalActivityInsertionPointBit, 10); got != patrolReplayPlainsOasisInsertionPoint+1 {
		t.Fatalf("insertion point = %#x", got)
	}
	if got := readMSBUintBits(body, patrolReplayGlobalActivitySpawnHashBit, 32); got != uint64(patrolReplayPlainsOasisSpawnHash) {
		t.Fatalf("spawn hash = %#x", got)
	}
	if got := readMSBUintBits(body, patrolReplayGlobalActivityChecksumBit, 32); got != uint64(patrolReplayPlainsAuxiliaryActivityChecksum) {
		t.Fatalf("auxiliary activity checksum = %#x", got)
	}
	if !bitRangeEqual(body, patrolReplayActivityDescriptorResolvedIndexBit, encodeReplayBiasedI16(92), 16) ||
		!bitRangeEqual(body, patrolReplayActiveActivityIndexBit, encodeReplayBiasedI16(92), 16) {
		t.Fatal("native Mars patrol activity index 92 was not projected coherently")
	}
	if !bitRangeEqual(body, patrolReplayScenarioIdentifierBit, encodeReplayBiasedU8String("patrol_plains_com01", 40), 40*8) {
		t.Fatal("patrol_plains_com01 scenario identifier was not projected")
	}
	if bytes.Contains(body, encodeReplayBiasedU8String("patrol_deltas_com01", 40)) {
		t.Fatal("projected body still contains patrol_deltas_com01")
	}
}

func TestRewriteReplayActivityAuthorityPayloadReplacesMarsMissionWithPatrolStartupCarrier(t *testing.T) {
	payload := mustDecodeReplayActivityAuthorityHex(t, replayMarsExclusionAuthorityPayloadHex)
	original := append([]byte(nil), payload...)
	out, rewritten := rewriteReplayActivityAuthorityPayload(payload, ReplayActivityAuthorityOverridePatrolPlainsOasis)
	if !rewritten {
		body, ok := capturedSelectedAccountResponseBody(payload, 0x01)
		t.Fatalf("Mars Exclusion Zone authority row was not replaced: body_ok=%v len=%d bubbles=%#x scenario=%v",
			ok,
			len(body),
			readMSBUintBits(body, patrolReplayGlobalActivityBubbleCountBit, 32),
			bytes.Contains(body, encodeReplayBiasedU8String("act_mars_m01_valley", 40)),
		)
	}
	if !bytes.Equal(payload, original) {
		t.Fatal("rewrite mutated its input")
	}
	if got, want := len(out), len(payload)-342+patrolReplayPlainsOasisGlobalActivityStateBodyLen; got != want {
		t.Fatalf("projected payload length = %d, want %d", got, want)
	}
	body, ok := capturedSelectedAccountResponseBody(out, 0x01)
	if !ok || len(body) != patrolReplayPlainsOasisGlobalActivityStateBodyLen {
		t.Fatalf("projected body shape: ok=%v len=%d", ok, len(body))
	}
	if value := readMSBUintBits(body, patrolReplayPlainsOasisActivityDescriptorControlBit, 3); value != 2 {
		t.Fatalf("descriptor control = %#x, want target-specific biased value 2", value)
	}
	if !bitRangeEqual(body, patrolReplayPlainsOasisActivityDescriptorIdentifierBit, encodeReplayBiasedU8String("patrol_plains_com01", 40), 40*8) {
		t.Fatal("target-specific descriptor control did not carry the Plains identifier")
	}
	var descriptorHash [4]byte
	binary.BigEndian.PutUint32(descriptorHash[:], patrolReplayPlainsActivityKey)
	if !bitRangeEqual(body, patrolReplayPlainsOasisActivityDescriptorIdentifierHashBit, descriptorHash[:], 32) {
		t.Fatal("target-specific descriptor control did not carry the Plains identifier hash")
	}
	if got := readMSBUintBits(body, patrolReplayGlobalActivityChecksumBit, 32); got != uint64(patrolReplayPlainsPrimaryActivityChecksum) {
		t.Fatalf("primary activity checksum = %#x", got)
	}
	if !bitRangeEqual(body, patrolReplayPlainsOasisActivityDescriptorResolvedIndexBit, encodeReplayBiasedI16(patrolReplayPlainsActivityIndex), 16) ||
		!bitRangeEqual(body, patrolReplayPlainsOasisActiveActivityIndexBit, encodeReplayBiasedI16(patrolReplayPlainsActivityIndex), 16) ||
		!bitRangeEqual(body, patrolReplayPlainsOasisScenarioIdentifierBit, encodeReplayBiasedU8String("patrol_plains_com01", 40), 40*8) {
		t.Fatal("patrol startup carrier did not become a coherent Plains patrol state")
	}
	if bytes.Contains(body, encodeReplayBiasedU8String("act_mars_m01_valley", 40)) {
		t.Fatal("projected patrol startup carrier still contains act_mars_m01_valley")
	}
	if got := readMSBUintBits(body, patrolReplayActivityVariableCountBit, 6); got != patrolReplayPlainsOasisVariableCount {
		t.Fatalf("patrol startup variable count = %d, want %d", got, patrolReplayPlainsOasisVariableCount)
	}
}

func TestRewriteReplayActivityAuthorityPayloadMarsOrderKeepsResponseKinds(t *testing.T) {
	payload := mustDecodeReplayActivityAuthorityHex(t, replayMarsExclusionAuthorityPayloadHex)
	out, rewritten := rewriteReplayActivityAuthorityPayload(payload, ReplayActivityAuthorityOverridePatrolPlainsOasisMarsOrder)
	if !rewritten {
		t.Fatal("Mars-order authority row was not projected")
	}
	body, ok := capturedSelectedAccountResponseBody(out, 0x01)
	if !ok || len(body) != patrolReplayPlainsOasisGlobalActivityStateBodyLen {
		t.Fatalf("Mars-order global body shape: ok=%v len=%d", ok, len(body))
	}
	if readMSBUintBits(body, patrolReplayGlobalActivityChecksumBit, 32) != uint64(patrolReplayPlainsPrimaryActivityChecksum) ||
		!bitRangeEqual(body, patrolReplayPlainsOasisScenarioIdentifierBit, encodeReplayBiasedU8String("patrol_plains_com01", 40), 40*8) {
		t.Fatal("Mars-order projection lost the Plains/Oasis target")
	}

	replay, err := loadCaptureReplay("captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	session := replay.newSession()
	if !session.selectConnectionByIndex(20) {
		t.Fatal("Mars activity connection 20 not found")
	}
	for _, frame := range session.conn.serverFrames {
		marsBody, bodyOK := capturedSelectedAccountResponseBody(frame.payload, 0x05)
		if !bodyOK {
			continue
		}
		if _, bodyOK = capturedReplayMarsActivityKeyOffsets(marsBody); !bodyOK {
			continue
		}
		swapped, swappedOK := session.rewriteReplayPatrolActivityStateCarrier(frame.payload, ReplayActivityAuthorityOverridePatrolPlainsOasisMarsOrder)
		if swappedOK || !bytes.Equal(swapped, frame.payload) {
			t.Fatal("Mars-order mode swapped the captured kind-0x05 response choreography")
		}
		projected, projectedOK := rewriteReplayActivityAuthorityPayload(frame.payload, ReplayActivityAuthorityOverridePatrolPlainsOasisMarsOrder)
		if !projectedOK {
			t.Fatal("Mars-order mode did not project the large activity-state keys")
		}
		if _, bodyOK = capturedSelectedAccountResponseBody(projected, 0x05); !bodyOK {
			t.Fatal("Mars-order mode changed the activity-state response kind")
		}
		return
	}
	t.Fatal("Mars activity-state carrier not found")
}

func TestRewriteReplayActivityAuthorityPayloadProjectsPrimaryPatrolCarrier(t *testing.T) {
	replay, err := loadCaptureReplay("captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	session := replay.newSession()
	if !session.selectConnectionByIndex(10) {
		t.Fatal("primary Cosmodrome patrol activity connection 10 not found")
	}
	var payload []byte
	for _, frame := range session.conn.serverFrames {
		body, ok := capturedSelectedAccountResponseBody(frame.payload, 0x01)
		if ok && isCapturedReplayPatrolDeltasFullGlobalActivityState(body) {
			payload = frame.payload
			break
		}
	}
	if len(payload) == 0 {
		t.Fatal("full patrol_deltas_com01 authority carrier not found")
	}
	sourceBody, _ := capturedSelectedAccountResponseBody(payload, 0x01)
	sourceTime := readMSBUintBits(sourceBody, patrolReplayDeltasFullWorldserverTimeBit, 64)

	out, rewritten := rewriteReplayActivityAuthorityPayload(payload, ReplayActivityAuthorityOverridePatrolPlainsOasis)
	if !rewritten {
		t.Fatal("primary patrol carrier was not projected")
	}
	body, ok := capturedSelectedAccountResponseBody(out, 0x01)
	if !ok || len(body) != patrolReplayPlainsOasisGlobalActivityStateBodyLen {
		t.Fatalf("projected primary patrol body: ok=%v len=%d", ok, len(body))
	}
	if got := readMSBUintBits(body, patrolReplayDeltasFullWorldserverTimeBit, 64); got != sourceTime {
		t.Fatalf("worldserver time = %#x, want preserved %#x", got, sourceTime)
	}
	if readMSBUintBits(body, patrolReplayGlobalActivityChecksumBit, 32) != uint64(patrolReplayPlainsPrimaryActivityChecksum) ||
		!bitRangeEqual(body, patrolReplayPlainsOasisScenarioIdentifierBit, encodeReplayBiasedU8String("patrol_plains_com01", 40), 40*8) {
		t.Fatal("primary patrol carrier did not become patrol_plains_com01/oasis")
	}
}

func TestStandaloneReplayListenerAppliesExplicitActivityAuthorityOverride(t *testing.T) {
	payload := mustDecodeReplayActivityAuthorityHex(t, replayMarsExclusionAuthorityPayloadHex)
	server := &Server{ReplayActivityAuthorityOverride: ReplayActivityAuthorityOverridePatrolPlainsOasis}
	frame := capturedBAPFrame{id: 0x09}

	out, rewritten := server.rewriteCaptureReplaySelectedAccountPayloads(&bapConnState{}, frame, payload)
	if !rewritten {
		t.Fatal("standalone listener did not apply its explicit activity-authority override")
	}
	body, ok := capturedSelectedAccountResponseBody(out, 0x01)
	if !ok || len(body) != patrolReplayPlainsOasisGlobalActivityStateBodyLen ||
		readMSBUintBits(body, patrolReplayGlobalActivityChecksumBit, 32) != uint64(patrolReplayPlainsPrimaryActivityChecksum) {
		t.Fatal("standalone listener did not emit the Plains patrol authority body")
	}
}

func TestRewriteReplayActivityAuthorityPayloadProjectsLargeMarsActivityStateKeys(t *testing.T) {
	body := make([]byte, patrolReplayMarsActivityStateBodyLen)
	var source [4]byte
	binary.BigEndian.PutUint32(source[:], patrolReplayMarsActivityKey)
	offsets := make([]int, 0, patrolReplayMarsActivityKeyCount)
	for i := 0; i < patrolReplayMarsActivityKeyCount; i++ {
		bit := 43 + i*263
		offsets = append(offsets, bit)
		writeBits(body, bit, source[:], 32)
	}
	payload := make([]byte, 17+len(body))
	payload[0] = 1
	binary.BigEndian.PutUint32(payload[9:13], 0x05)
	binary.BigEndian.PutUint32(payload[13:17], uint32(len(body)))
	copy(payload[17:], body)
	original := append([]byte(nil), payload...)

	out, rewritten := rewriteReplayActivityAuthorityPayload(payload, ReplayActivityAuthorityOverridePatrolPlainsOasis)
	if !rewritten {
		t.Fatal("large Mars activity-state row was not rewritten")
	}
	if !bytes.Equal(payload, original) {
		t.Fatal("rewrite mutated its input")
	}
	projected, ok := capturedSelectedAccountResponseBody(out, 0x05)
	if !ok {
		t.Fatal("projected kind-0x05 body could not be parsed")
	}
	var target [4]byte
	binary.BigEndian.PutUint32(target[:], patrolReplayPlainsActivityKey)
	for _, bit := range offsets {
		if !bitRangeEqual(projected, bit, target[:], 32) {
			t.Fatalf("target activity key missing at bit %d", bit)
		}
	}
}

func TestRewriteReplayActivityAuthorityPayloadRejectsPartialMarsActivityStateKeySet(t *testing.T) {
	body := make([]byte, patrolReplayMarsActivityStateBodyLen)
	var source [4]byte
	binary.BigEndian.PutUint32(source[:], patrolReplayMarsActivityKey)
	writeBits(body, 43, source[:], 32)
	payload := make([]byte, 17+len(body))
	payload[0] = 1
	binary.BigEndian.PutUint32(payload[9:13], 0x05)
	binary.BigEndian.PutUint32(payload[13:17], uint32(len(body)))
	copy(payload[17:], body)

	out, rewritten := rewriteReplayActivityAuthorityPayload(payload, ReplayActivityAuthorityOverridePatrolPlainsOasis)
	if rewritten || !bytes.Equal(out, payload) {
		t.Fatal("partial Mars activity-key set was accepted")
	}
}

func TestCapturedReplayPatrolActivityStateCarrierReplacesMarsMissionState(t *testing.T) {
	replay, err := loadCaptureReplay("captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl")
	if err != nil {
		t.Fatalf("load patrol capture: %v", err)
	}
	carrier, ok := capturedReplayPatrolActivityStateCarrier(replay)
	if !ok {
		t.Fatal("locally authoritative patrol activity-state carrier not found")
	}
	if carrier.connectionIndex != 12 {
		t.Fatalf("patrol carrier connection = %d, want 12", carrier.connectionIndex)
	}
	if len(carrier.body) != patrolReplayDeltasActivityStateBodyLen {
		t.Fatalf("patrol carrier body len = %d", len(carrier.body))
	}

	session := replay.newSession()
	if !session.selectConnectionByIndex(20) {
		t.Fatal("Mars activity connection 20 not found")
	}
	var marsPayload []byte
	for _, frame := range session.conn.serverFrames {
		body, bodyOK := capturedSelectedAccountResponseBody(frame.payload, 0x05)
		if !bodyOK {
			continue
		}
		if _, bodyOK = capturedReplayMarsActivityKeyOffsets(body); bodyOK {
			marsPayload = frame.payload
			break
		}
	}
	if len(marsPayload) == 0 {
		t.Fatal("Mars activity state carrier not found on connection 20")
	}
	var marsGlobalPayload []byte
	for _, frame := range session.conn.serverFrames {
		body, globalOK := capturedSelectedAccountResponseBody(frame.payload, 0x01)
		if globalOK && isCapturedReplayMarsExclusionGlobalActivityState(body) {
			marsGlobalPayload = frame.payload
			break
		}
	}
	if len(marsGlobalPayload) == 0 {
		t.Fatal("Mars global activity authority not found on connection 20")
	}
	if earlyOut, earlyRewritten := session.rewriteReplayPatrolActivityStateCarrier(marsGlobalPayload, ReplayActivityAuthorityOverridePatrolPlainsOasis); earlyRewritten || !bytes.Equal(earlyOut, marsGlobalPayload) {
		t.Fatal("global authority was swapped before the exact Mars state opened the one-shot pair")
	}

	out, rewritten := session.rewriteReplayPatrolActivityStateCarrier(marsPayload, ReplayActivityAuthorityOverridePatrolPlainsOasis)
	if !rewritten {
		t.Fatal("Mars mission state was not replaced with the patrol global authority")
	}
	globalBody, bodyOK := capturedSelectedAccountResponseBody(out, 0x01)
	if !bodyOK || len(globalBody) != patrolReplayGlobalActivityStateBodyLen {
		t.Fatalf("substituted global body shape: ok=%v len=%d", bodyOK, len(globalBody))
	}
	if !bytes.Equal(marsPayload[:9], out[:9]) {
		t.Fatal("global substitution changed the current replay envelope outside the response kind")
	}
	if readMSBUintBits(globalBody, patrolReplayGlobalActivityChecksumBit, 32) != uint64(patrolReplayPlainsAuxiliaryActivityChecksum) ||
		!bitRangeEqual(globalBody, patrolReplayScenarioIdentifierBit, encodeReplayBiasedU8String("patrol_plains_com01", 40), 40*8) {
		t.Fatal("first projected row is not the compact Plains global authority")
	}

	stateOut, stateRewritten := session.rewriteReplayPatrolActivityStateCarrier(marsGlobalPayload, ReplayActivityAuthorityOverridePatrolPlainsOasis)
	if !stateRewritten {
		t.Fatal("Mars global authority was not replaced with the patrol state")
	}
	body, bodyOK := capturedSelectedAccountResponseBody(stateOut, 0x05)
	if !bodyOK || len(body) != patrolReplayDeltasActivityStateBodyLen {
		t.Fatalf("substituted state body shape: ok=%v len=%d", bodyOK, len(body))
	}
	if !bytes.Equal(marsGlobalPayload[:9], stateOut[:9]) {
		t.Fatal("state substitution changed the current replay envelope")
	}
	if !bytes.Equal(body, carrier.body) {
		currentIdentity, currentOK := session.accountIdentity()
		if !currentOK || len(carrier.accountIdentity) != len(currentIdentity) {
			t.Fatal("patrol carrier changed without a valid source-to-current identity projection")
		}
		projected := append([]byte(nil), carrier.body...)
		replaceAllEqualLengthBits(projected, carrier.accountIdentity, currentIdentity)
		if !bytes.Equal(body, projected) {
			t.Fatal("patrol carrier changed outside the expected identity projection")
		}
	}
}

func TestCapturedReplayPatrolDeltasLocalAuthorityControlUsesExactCapturedStatePair(t *testing.T) {
	if !IsKnownReplayActivityAuthorityOverride(ReplayActivityAuthorityOverridePatrolDeltasLocalAuthorityControl) {
		t.Fatal("Deltas local-authority control is not a known override")
	}
	if !replayActivityAuthorityNeedsPatrolStatePhaseBridge(ReplayActivityAuthorityOverridePatrolDeltasLocalAuthorityControl) {
		t.Fatal("Deltas local-authority control does not enable the patrol state-phase bridge")
	}

	replay, err := loadCaptureReplay("captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl")
	if err != nil {
		t.Fatalf("load patrol capture: %v", err)
	}
	carrier, ok := capturedReplayPatrolActivityStateCarrier(replay)
	if !ok {
		t.Fatal("locally authoritative patrol activity-state carrier not found")
	}

	session := replay.newSession()
	if !session.selectConnectionByIndex(20) {
		t.Fatal("Mars activity connection 20 not found")
	}
	var marsStatePayload, marsGlobalPayload []byte
	for _, frame := range session.conn.serverFrames {
		if len(marsStatePayload) == 0 {
			if body, bodyOK := capturedSelectedAccountResponseBody(frame.payload, 0x05); bodyOK {
				if _, bodyOK = capturedReplayMarsActivityKeyOffsets(body); bodyOK {
					marsStatePayload = frame.payload
				}
			}
		}
		if len(marsGlobalPayload) == 0 {
			if body, bodyOK := capturedSelectedAccountResponseBody(frame.payload, 0x01); bodyOK && isCapturedReplayMarsExclusionGlobalActivityState(body) {
				marsGlobalPayload = frame.payload
			}
		}
	}
	if len(marsStatePayload) == 0 || len(marsGlobalPayload) == 0 {
		t.Fatalf("Mars state pair missing: state=%v global=%v", len(marsStatePayload) > 0, len(marsGlobalPayload) > 0)
	}
	globalOnlyOut, rewritten := rewriteReplayActivityAuthorityPayload(marsGlobalPayload, ReplayActivityAuthorityOverridePatrolDeltasLocalAuthorityControl)
	if !rewritten {
		t.Fatal("Mars global row was not replaced with the exact Deltas global state")
	}
	globalOnlyBody, bodyOK := capturedSelectedAccountResponseBody(globalOnlyOut, 0x01)
	if !bodyOK || !bytes.Equal(globalOnlyBody, capturedReplayPatrolDeltasGlobalActivityState()) {
		t.Fatal("Deltas local-authority control did not normalize the Mars global row")
	}

	globalOut, rewritten := session.rewriteReplayPatrolActivityStateCarrier(marsStatePayload, ReplayActivityAuthorityOverridePatrolDeltasLocalAuthorityControl)
	if !rewritten {
		t.Fatal("Mars activity state was not replaced with the exact Deltas global state")
	}
	globalBody, bodyOK := capturedSelectedAccountResponseBody(globalOut, 0x01)
	if !bodyOK || !bytes.Equal(globalBody, capturedReplayPatrolDeltasGlobalActivityState()) {
		t.Fatal("Deltas local-authority control changed the captured compact global state")
	}

	stateOut, rewritten := session.rewriteReplayPatrolActivityStateCarrier(marsGlobalPayload, ReplayActivityAuthorityOverridePatrolDeltasLocalAuthorityControl)
	if !rewritten {
		t.Fatal("Mars global state was not replaced with the captured Deltas activity state")
	}
	stateBody, bodyOK := capturedSelectedAccountResponseBody(stateOut, 0x05)
	if !bodyOK || len(stateBody) != patrolReplayDeltasActivityStateBodyLen {
		t.Fatalf("Deltas activity-state body shape: ok=%v len=%d", bodyOK, len(stateBody))
	}
	wantState := append([]byte(nil), carrier.body...)
	if currentIdentity, currentOK := session.accountIdentity(); currentOK &&
		len(carrier.accountIdentity) == len(currentIdentity) &&
		!bytes.Equal(carrier.accountIdentity, currentIdentity) {
		replaceAllEqualLengthBits(wantState, carrier.accountIdentity, currentIdentity)
	}
	if !bytes.Equal(stateBody, wantState) {
		t.Fatal("Deltas local-authority control changed the captured activity state outside identity normalization")
	}
}

func TestCapturedReplayPatrolDeltasPrimaryLocalAuthorityControlUsesPrimaryStateFamily(t *testing.T) {
	if !IsKnownReplayActivityAuthorityOverride(ReplayActivityAuthorityOverridePatrolDeltasPrimaryLocalAuthorityControl) {
		t.Fatal("primary Deltas local-authority control is not a known override")
	}
	if replayActivityAuthorityNeedsPatrolStatePhaseBridge(ReplayActivityAuthorityOverridePatrolDeltasPrimaryLocalAuthorityControl) {
		t.Fatal("primary Deltas control should preserve connection-20 response order")
	}

	replay, err := loadCaptureReplay("captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl")
	if err != nil {
		t.Fatalf("load patrol capture: %v", err)
	}
	carrier, ok := capturedReplayPatrolPrimaryActivityStateCarrier(replay)
	if !ok {
		t.Fatal("primary patrol activity-state carrier not found")
	}
	if carrier.connectionIndex != 10 || len(carrier.globalBody) != patrolReplayPlainsOasisGlobalActivityStateBodyLen || len(carrier.bootstrapBody) != patrolReplayDeltasPrimaryBootstrapStateBodyLen || len(carrier.activityBody) != patrolReplayDeltasPrimaryActivityStateBodyLen {
		t.Fatalf("primary carrier: connection=%d global_len=%d bootstrap_len=%d activity_len=%d", carrier.connectionIndex, len(carrier.globalBody), len(carrier.bootstrapBody), len(carrier.activityBody))
	}

	session := replay.newSession()
	if !session.selectConnectionByIndex(20) {
		t.Fatal("Mars activity connection 20 not found")
	}
	var marsBootstrapPayload, marsStatePayload, marsGlobalPayload []byte
	for _, frame := range session.conn.serverFrames {
		if len(marsBootstrapPayload) == 0 {
			if body, bodyOK := capturedSelectedAccountResponseBody(frame.payload, 0x05); bodyOK && len(body) == patrolReplayMarsBootstrapStateBodyLen {
				marsBootstrapPayload = frame.payload
			}
		}
		if len(marsStatePayload) == 0 {
			if body, bodyOK := capturedSelectedAccountResponseBody(frame.payload, 0x05); bodyOK {
				if _, bodyOK = capturedReplayMarsActivityKeyOffsets(body); bodyOK {
					marsStatePayload = frame.payload
				}
			}
		}
		if len(marsGlobalPayload) == 0 {
			if body, bodyOK := capturedSelectedAccountResponseBody(frame.payload, 0x01); bodyOK && isCapturedReplayMarsExclusionGlobalActivityState(body) {
				marsGlobalPayload = frame.payload
			}
		}
	}
	if len(marsBootstrapPayload) == 0 || len(marsStatePayload) == 0 || len(marsGlobalPayload) == 0 {
		t.Fatalf("Mars state family missing: bootstrap=%v state=%v global=%v", len(marsBootstrapPayload) > 0, len(marsStatePayload) > 0, len(marsGlobalPayload) > 0)
	}

	wantGlobal := append([]byte(nil), carrier.globalBody...)
	wantBootstrap := append([]byte(nil), carrier.bootstrapBody...)
	wantActivity := append([]byte(nil), carrier.activityBody...)
	if currentIdentity, currentOK := session.accountIdentity(); currentOK &&
		len(carrier.accountIdentity) == len(currentIdentity) &&
		!bytes.Equal(carrier.accountIdentity, currentIdentity) {
		replaceAllEqualLengthBits(wantGlobal, carrier.accountIdentity, currentIdentity)
		replaceAllEqualLengthBits(wantBootstrap, carrier.accountIdentity, currentIdentity)
		replaceAllEqualLengthBits(wantActivity, carrier.accountIdentity, currentIdentity)
	}

	bootstrapOut, rewritten := session.rewriteReplayPatrolActivityStateCarrier(marsBootstrapPayload, ReplayActivityAuthorityOverridePatrolDeltasPrimaryLocalAuthorityControl)
	if !rewritten {
		t.Fatal("Mars bootstrap was not replaced with the primary Deltas bootstrap")
	}
	bootstrapBody, bodyOK := capturedSelectedAccountResponseBody(bootstrapOut, 0x05)
	if !bodyOK || !bytes.Equal(bootstrapBody, wantBootstrap) {
		t.Fatal("primary Deltas bootstrap changed outside identity normalization")
	}
	if !session.patrolPrimaryActivityStateCarrierCached || !session.patrolPrimaryActivityStateCarrierOK {
		t.Fatal("primary Deltas carrier was not cached after the first rewrite")
	}
	cachedCarrier := session.patrolPrimaryActivityStateCarrier

	globalOut, rewritten := session.rewriteReplayPatrolActivityStateCarrier(marsGlobalPayload, ReplayActivityAuthorityOverridePatrolDeltasPrimaryLocalAuthorityControl)
	if !rewritten {
		t.Fatal("Mars global was not replaced with the primary Deltas global")
	}
	globalBody, bodyOK := capturedSelectedAccountResponseBody(globalOut, 0x01)
	if !bodyOK || !bytes.Equal(globalBody, wantGlobal) {
		t.Fatal("primary Deltas global changed outside identity normalization")
	}

	activityOut, rewritten := session.rewriteReplayPatrolActivityStateCarrier(marsStatePayload, ReplayActivityAuthorityOverridePatrolDeltasPrimaryLocalAuthorityControl)
	if !rewritten {
		t.Fatal("Mars activity state was not replaced with the primary Deltas state")
	}
	activityBody, bodyOK := capturedSelectedAccountResponseBody(activityOut, 0x05)
	if !bodyOK || !bytes.Equal(activityBody, wantActivity) {
		t.Fatal("primary Deltas activity state changed outside identity normalization")
	}
	if session.patrolPrimaryActivityStateCarrier.connectionIndex != cachedCarrier.connectionIndex ||
		!bytes.Equal(session.patrolPrimaryActivityStateCarrier.globalBody, cachedCarrier.globalBody) ||
		!bytes.Equal(session.patrolPrimaryActivityStateCarrier.bootstrapBody, cachedCarrier.bootstrapBody) ||
		!bytes.Equal(session.patrolPrimaryActivityStateCarrier.activityBody, cachedCarrier.activityBody) {
		t.Fatal("primary Deltas carrier cache changed across rewrites")
	}

	localStatusSession := replay.newSession()
	if !localStatusSession.selectConnectionByIndex(20) {
		t.Fatal("Mars activity connection 20 not found for local-status control")
	}
	for name, input := range map[string][]byte{
		"bootstrap": marsBootstrapPayload,
		"global":    marsGlobalPayload,
		"activity":  marsStatePayload,
	} {
		oldOut, oldRewritten := session.rewriteReplayPatrolActivityStateCarrier(input, ReplayActivityAuthorityOverridePatrolDeltasPrimaryLocalAuthorityControl)
		newOut, newRewritten := localStatusSession.rewriteReplayPatrolActivityStateCarrier(input, ReplayActivityAuthorityOverridePatrolDeltasPrimaryLocalStatusControl)
		if !oldRewritten || !newRewritten || !bytes.Equal(oldOut, newOut) {
			t.Fatalf("%s state differs between primary authority and local-status controls", name)
		}
	}
}

func TestPatrolDeltasPrimaryMarsBoundaryControlUsesPrimaryStateWithoutBridges(t *testing.T) {
	mode := ReplayActivityAuthorityOverridePatrolDeltasPrimaryMarsBoundaryControl
	if !IsKnownReplayActivityAuthorityOverride(mode) {
		t.Fatal("primary Deltas Mars-boundary control is not a known override")
	}
	if !replayActivityAuthorityUsesPatrolPrimaryStateFamily(mode) {
		t.Fatal("Mars-boundary control did not select the primary Deltas state family")
	}
	if replayActivityAuthorityDelaysPatrolPrimaryStatePhase(mode) {
		t.Fatal("Mars-boundary control enabled the delayed state-phase bridge")
	}
	if replayActivityAuthorityPreservesPatrolPrimaryLocalPost30Status(mode) {
		t.Fatal("Mars-boundary control enabled the local post-0x30 bridge")
	}

	replay, err := loadCaptureReplay("captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl")
	if err != nil {
		t.Fatalf("load patrol capture: %v", err)
	}
	controlSession := replay.newSession()
	boundarySession := replay.newSession()
	if !controlSession.selectConnectionByIndex(20) || !boundarySession.selectConnectionByIndex(20) {
		t.Fatal("Mars activity connection 20 not found")
	}
	for _, frame := range controlSession.conn.serverFrames {
		kind, bodyStart, bodyEnd, ok := capturedSelectedAccountResponseBodyRange(frame.payload)
		if !ok || (kind != 0x01 && kind != 0x05) {
			continue
		}
		body := frame.payload[bodyStart:bodyEnd]
		if kind == 0x01 && !isCapturedReplayMarsExclusionGlobalActivityState(body) {
			continue
		}
		if kind == 0x05 && len(body) != patrolReplayMarsBootstrapStateBodyLen {
			if _, activityState := capturedReplayMarsActivityKeyOffsets(body); !activityState {
				continue
			}
		}
		want, wantRewritten := controlSession.rewriteReplayPatrolActivityStateCarrier(frame.payload, ReplayActivityAuthorityOverridePatrolDeltasPrimaryLocalAuthorityControl)
		got, gotRewritten := boundarySession.rewriteReplayPatrolActivityStateCarrier(frame.payload, mode)
		if !wantRewritten || !gotRewritten || !bytes.Equal(got, want) {
			t.Fatalf("kind 0x%02x differs from primary Deltas control: want_rewritten=%v got_rewritten=%v", kind, wantRewritten, gotRewritten)
		}
	}
}

func TestPatrolPlainsOasisPrimaryLocalStatusChangesOnlyPrimaryGlobalTarget(t *testing.T) {
	mode := ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryLocalStatus
	if !IsKnownReplayActivityAuthorityOverride(mode) {
		t.Fatal("Plains/Oasis primary local-status mode is not a known override")
	}
	if !replayActivityAuthorityUsesPatrolPrimaryStateFamily(mode) ||
		!replayActivityAuthorityDelaysPatrolPrimaryStatePhase(mode) ||
		!replayActivityAuthorityPreservesPatrolPrimaryLocalPost30Status(mode) {
		t.Fatal("Plains/Oasis mode does not preserve the proven primary/local-status topology")
	}

	replay, err := loadCaptureReplay("captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl")
	if err != nil {
		t.Fatalf("load patrol capture: %v", err)
	}
	control := replay.newSession()
	projectedSession := replay.newSession()
	if !control.selectConnectionByIndex(20) || !projectedSession.selectConnectionByIndex(20) {
		t.Fatal("Mars activity connection 20 not found")
	}

	var checkedBootstrap, checkedGlobal, checkedActivity bool
	for _, frame := range control.conn.serverFrames {
		kind, _, _, ok := capturedSelectedAccountResponseBodyRange(frame.payload)
		if !ok || (kind != 0x01 && kind != 0x05) {
			continue
		}
		controlOut, controlRewritten := control.rewriteReplayPatrolActivityStateCarrier(frame.payload, ReplayActivityAuthorityOverridePatrolDeltasPrimaryLocalStatusControl)
		projectedOut, projectedRewritten := projectedSession.rewriteReplayPatrolActivityStateCarrier(frame.payload, mode)
		if !controlRewritten || !projectedRewritten {
			continue
		}

		originalBody, _ := capturedSelectedAccountResponseBody(frame.payload, kind)
		switch {
		case kind == 0x05 && len(originalBody) == patrolReplayMarsBootstrapStateBodyLen:
			if !bytes.Equal(projectedOut, controlOut) {
				t.Fatal("Plains/Oasis mode changed the primary Deltas bootstrap")
			}
			checkedBootstrap = true
		case kind == 0x05:
			if _, exactMarsActivity := capturedReplayMarsActivityKeyOffsets(originalBody); exactMarsActivity {
				if !bytes.Equal(projectedOut, controlOut) {
					t.Fatal("Plains/Oasis mode changed the primary Deltas large activity state")
				}
				checkedActivity = true
			}
		case kind == 0x01 && isCapturedReplayMarsExclusionGlobalActivityState(originalBody):
			controlBody, controlOK := capturedSelectedAccountResponseBody(controlOut, 0x01)
			projectedBody, projectedOK := capturedSelectedAccountResponseBody(projectedOut, 0x01)
			if !controlOK || !projectedOK || !isCapturedReplayPatrolDeltasFullGlobalActivityState(controlBody) {
				t.Fatal("primary Deltas control global fixture is invalid")
			}
			if bytes.Equal(projectedBody, controlBody) || len(projectedBody) != patrolReplayPlainsOasisGlobalActivityStateBodyLen {
				t.Fatal("Plains/Oasis primary global was not projected")
			}
			if readMSBUintBits(projectedBody, patrolReplayGlobalActivityChecksumBit, 32) != uint64(patrolReplayPlainsPrimaryActivityChecksum) ||
				!bitRangeEqual(projectedBody, patrolReplayPlainsOasisActivityDescriptorResolvedIndexBit, encodeReplayBiasedI16(patrolReplayPlainsActivityIndex), 16) ||
				!bitRangeEqual(projectedBody, patrolReplayPlainsOasisActiveActivityIndexBit, encodeReplayBiasedI16(patrolReplayPlainsActivityIndex), 16) ||
				!bitRangeEqual(projectedBody, patrolReplayPlainsOasisScenarioIdentifierBit, encodeReplayBiasedU8String("patrol_plains_com01", 40), 40*8) {
				t.Fatal("Plains/Oasis primary global target fields are incoherent")
			}
			checkedGlobal = true
		}
	}
	if !checkedBootstrap || !checkedGlobal || !checkedActivity {
		t.Fatalf("missing projected primary fixtures: bootstrap=%v global=%v activity=%v", checkedBootstrap, checkedGlobal, checkedActivity)
	}
}

func TestPatrolPlainsOasisPrimaryEarlyStateLocalStatusKeepsTopologyAndPromotesState(t *testing.T) {
	mode := ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryEarlyStateLocalStatus
	if !IsKnownReplayActivityAuthorityOverride(mode) ||
		!replayActivityAuthorityUsesPatrolPrimaryStateFamily(mode) ||
		!replayActivityAuthorityDelaysPatrolPrimaryStatePhase(mode) ||
		!replayActivityAuthorityPromotesPatrolPrimaryStateAtBootstrap25(mode) ||
		!replayActivityAuthorityPreservesPatrolPrimaryLocalPost30Status(mode) {
		t.Fatal("early-state Plains/Oasis mode does not preserve the primary/local-status topology")
	}

	replay, err := loadCaptureReplay("captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl")
	if err != nil {
		t.Fatalf("load patrol capture: %v", err)
	}
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountDelayPatrolActivityStatePhaseTo25: true,
		SelectedAccountPromotePatrolPrimaryStateAt25:     true,
	})
	if !session.selectConnectionByIndex(20) {
		t.Fatal("Mars activity connection 20 not found")
	}

	phaseIndex := -1
	phaseEnd := -1
	var live25 []byte
	for i, frame := range session.conn.events {
		if frame.direction != "client_to_server" || frame.id != 0x08 {
			continue
		}
		frames, end := capturedImmediateServerFrames(session.conn, i+1)
		if capturedPatrolActivityStatePhaseBurst(frames) {
			phaseIndex = i
			phaseEnd = end
			break
		}
		if capturedSelectedAccountRequestKind(frame.payload) == 0x25 {
			live25 = append([]byte(nil), frame.payload...)
		}
	}
	if phaseIndex < 0 || phaseEnd < 0 || len(live25) == 0 {
		t.Fatal("bootstrap heartbeat or primary state phase not found")
	}
	startIndex := session.eventIndex
	bootstrapFrames := []capturedBAPFrame{
		{direction: "server_to_client", frameKind: 1, id: 0x09, payload: selectedAccountResponsePayloadForTest(0x01, patrolReplayMarsExclusionGlobalActivityStateBodyLen)},
		// Promotion runs before the normal server-side Mars-to-primary
		// projection, so exercise the raw captured carrier shape here.
		{direction: "server_to_client", frameKind: 1, id: 0x09, payload: selectedAccountResponsePayloadForTest(0x05, patrolReplayMarsBootstrapStateBodyLen)},
	}
	promoted, ok := session.promotePatrolPrimaryStateAtBootstrap25(live25, bootstrapFrames)
	if !ok || !capturedPatrolActivityStatePhaseBurst(promoted) {
		t.Fatal("full primary state was not promoted to the bootstrap heartbeat")
	}
	if session.eventIndex != startIndex || !session.selectedAccountRespondedLarge15 ||
		!session.patrolPrimaryActivityStatePromotedAtBootstrap || session.patrolPrimaryContinuationSent {
		t.Fatalf("promoted state: event=%d want=%d responded=%v promoted=%v continuation=%v", session.eventIndex, startIndex, session.selectedAccountRespondedLarge15, session.patrolPrimaryActivityStatePromotedAtBootstrap, session.patrolPrimaryContinuationSent)
	}
	if got := capturedSelectedAccountRequestKind(promoted[0].selectedAccountCapturedRequest); got != 0x15 {
		t.Fatalf("promoted captured request kind = %#x, want 0x15", got)
	}
	if got := capturedSelectedAccountRequestKind(promoted[0].selectedAccountLiveRequest); got != 0x25 {
		t.Fatalf("promoted live request kind = %#x, want 0x25", got)
	}
	phaseRequest := session.conn.events[phaseIndex]
	phaseFrames, gotPhaseEnd := capturedImmediateServerFrames(session.conn, phaseIndex+1)
	if gotPhaseEnd != phaseEnd || !session.delayPatrolActivityStatePhaseTo25(0x08, 0x15, phaseRequest.payload, phaseFrames) {
		t.Fatal("original primary state burst was not consumed after bootstrap promotion")
	}
	if len(session.pendingPatrolActivityStateFrames) != 0 {
		t.Fatal("bootstrap-promoted state was queued for duplicate delivery")
	}
}

func TestPatrolPlainsOasisPrimaryBootstrapSliceChangesOnlyGlobalBootstrapPair(t *testing.T) {
	mode := ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatus
	if !IsKnownReplayActivityAuthorityOverride(mode) ||
		!replayActivityAuthorityUsesPatrolPrimaryStateFamily(mode) ||
		!replayActivityAuthorityDelaysPatrolPrimaryStatePhase(mode) ||
		!replayActivityAuthorityPromotesPatrolPrimaryStateAtBootstrap25(mode) ||
		!replayActivityAuthorityPreservesPatrolPrimaryLocalPost30Status(mode) {
		t.Fatal("bootstrap-slice mode does not preserve the early-state primary/local-status topology")
	}

	replay, err := loadCaptureReplay("captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl")
	if err != nil {
		t.Fatalf("load patrol capture: %v", err)
	}
	control := replay.newSession()
	projectedSession := replay.newSession()
	if !control.selectConnectionByIndex(20) || !projectedSession.selectConnectionByIndex(20) {
		t.Fatal("Mars activity connection 20 not found")
	}

	var marsGlobal []byte
	for _, frame := range control.conn.serverFrames {
		if body, ok := capturedSelectedAccountResponseBody(frame.payload, 0x01); ok && isCapturedReplayMarsExclusionGlobalActivityState(body) {
			marsGlobal = frame.payload
			break
		}
	}
	if len(marsGlobal) == 0 {
		t.Fatal("Mars global fixture not found")
	}

	controlOut, controlRewritten := control.rewriteReplayPatrolActivityStateCarrier(marsGlobal, ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryEarlyStateLocalStatus)
	projectedOut, projectedRewritten := projectedSession.rewriteReplayPatrolActivityStateCarrier(marsGlobal, mode)
	if !controlRewritten || !projectedRewritten {
		t.Fatalf("global rewrite failed: control=%v projected=%v", controlRewritten, projectedRewritten)
	}
	controlBody, controlOK := capturedSelectedAccountResponseBody(controlOut, 0x01)
	projectedBody, projectedOK := capturedSelectedAccountResponseBody(projectedOut, 0x01)
	if !controlOK || !projectedOK || len(controlBody) != len(projectedBody) {
		t.Fatalf("global body mismatch: control_ok=%v projected_ok=%v control_len=%d projected_len=%d", controlOK, projectedOK, len(controlBody), len(projectedBody))
	}
	if got := readMSBUintBits(projectedBody, patrolReplayGlobalActivityInsertionPointBit, 10); got != patrolReplayPlainsOasisBootstrapSliceOrdinal+1 {
		t.Fatalf("bootstrap slice ordinal wire value = %#x, want %#x", got, patrolReplayPlainsOasisBootstrapSliceOrdinal+1)
	}
	if got := readMSBUintBits(projectedBody, patrolReplayGlobalActivitySpawnHashBit, 32); got != uint64(patrolReplayPlainsOasisBootstrapSliceKey) {
		t.Fatalf("bootstrap slice key = %#x, want %#x", got, patrolReplayPlainsOasisBootstrapSliceKey)
	}

	restored := append([]byte(nil), projectedBody...)
	writeMSBUintBits(restored, patrolReplayGlobalActivityInsertionPointBit, 10, readMSBUintBits(controlBody, patrolReplayGlobalActivityInsertionPointBit, 10))
	writeMSBUintBits(restored, patrolReplayGlobalActivitySpawnHashBit, 32, readMSBUintBits(controlBody, patrolReplayGlobalActivitySpawnHashBit, 32))
	if !bytes.Equal(restored, controlBody) {
		t.Fatal("bootstrap-slice mode changed data outside decoded global-state +0x54/+0x58")
	}
}

func TestPatrolPlainsOasisSplitUpdateOasisSwitchesGlobalPairOnlyAfterCompletion(t *testing.T) {
	mode := ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasis
	if !IsKnownReplayActivityAuthorityOverride(mode) ||
		!replayActivityAuthorityUsesPatrolPrimaryStateFamily(mode) ||
		!replayActivityAuthorityDelaysPatrolPrimaryStatePhase(mode) ||
		!replayActivityAuthorityPromotesPatrolPrimaryStateAtBootstrap25(mode) ||
		!replayActivityAuthorityPreservesPatrolPrimaryLocalPost30Status(mode) ||
		!replayActivityAuthorityProjectsPatrolPlainsMembership(mode) ||
		!replayActivityAuthorityProjectsPatrolPlainsMembershipLoadEvent(mode) ||
		!replayActivityAuthorityAllowsPatrolMembershipEvent24SequenceAdvance(mode) ||
		!replayActivityAuthorityAdaptsPatrolPostMembershipSplitUpdate(mode) {
		t.Fatal("late-Oasis mode does not preserve the complete split-update topology")
	}

	replay, err := loadCaptureReplay("captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl")
	if err != nil {
		t.Fatalf("load patrol capture: %v", err)
	}
	session := replay.newSession()
	if !session.selectConnectionByIndex(20) {
		t.Fatal("Mars activity connection 20 not found")
	}

	var marsGlobal []byte
	for _, frame := range session.conn.serverFrames {
		if body, ok := capturedSelectedAccountResponseBody(frame.payload, 0x01); ok && isCapturedReplayMarsExclusionGlobalActivityState(body) {
			marsGlobal = frame.payload
			break
		}
	}
	if len(marsGlobal) == 0 {
		t.Fatal("Mars global fixture not found")
	}

	session.patrolPostMembershipSplitStage = patrolPostMembershipSplitWant11
	earlyOut, earlyRewritten := session.rewriteReplayPatrolActivityStateCarrier(marsGlobal, mode)
	session.patrolPostMembershipSplitStage = patrolPostMembershipSplitComplete
	lateOut, lateRewritten := session.rewriteReplayPatrolActivityStateCarrier(marsGlobal, mode)
	if !earlyRewritten || !lateRewritten {
		t.Fatalf("global rewrite failed: early=%v late=%v", earlyRewritten, lateRewritten)
	}
	earlyBody, earlyOK := capturedSelectedAccountResponseBody(earlyOut, 0x01)
	lateBody, lateOK := capturedSelectedAccountResponseBody(lateOut, 0x01)
	if !earlyOK || !lateOK || len(earlyBody) != patrolReplayPlainsOasisGlobalActivityStateBodyLen || len(lateBody) != len(earlyBody) {
		t.Fatalf("global body mismatch: early_ok=%v late_ok=%v early_len=%d late_len=%d", earlyOK, lateOK, len(earlyBody), len(lateBody))
	}
	if got := readMSBUintBits(earlyBody, patrolReplayGlobalActivityInsertionPointBit, 10); got != patrolReplayPlainsOasisBootstrapSliceOrdinal+1 {
		t.Fatalf("early bootstrap ordinal wire value = %#x", got)
	}
	if got := readMSBUintBits(earlyBody, patrolReplayGlobalActivitySpawnHashBit, 32); got != uint64(patrolReplayPlainsOasisBootstrapSliceKey) {
		t.Fatalf("early bootstrap key = %#x", got)
	}
	if got := readMSBUintBits(lateBody, patrolReplayGlobalActivityInsertionPointBit, 10); got != patrolReplayPlainsOasisInsertionPoint+1 {
		t.Fatalf("late Oasis insertion wire value = %#x", got)
	}
	if got := readMSBUintBits(lateBody, patrolReplayGlobalActivitySpawnHashBit, 32); got != uint64(patrolReplayPlainsOasisSpawnHash) {
		t.Fatalf("late Oasis spawn hash = %#x", got)
	}
	if got := readMSBUintBits(lateBody, patrolReplayGlobalActivityChecksumBit, 32); got != uint64(patrolReplayPlainsPrimaryActivityChecksum) {
		t.Fatalf("late Plains activity checksum = %#x", got)
	}

	restored := append([]byte(nil), lateBody...)
	writeMSBUintBits(restored, patrolReplayGlobalActivityInsertionPointBit, 10, readMSBUintBits(earlyBody, patrolReplayGlobalActivityInsertionPointBit, 10))
	writeMSBUintBits(restored, patrolReplayGlobalActivitySpawnHashBit, 32, readMSBUintBits(earlyBody, patrolReplayGlobalActivitySpawnHashBit, 32))
	if !bytes.Equal(restored, earlyBody) {
		t.Fatal("late-Oasis transition changed data outside decoded global-state +0x54/+0x58")
	}
}

func TestPatrolPlainsOasisEventSwitchesPostMembershipGlobalAndFinalLoadEvent(t *testing.T) {
	mode := ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisEvent
	if !IsKnownReplayActivityAuthorityOverride(mode) ||
		!replayActivityAuthorityUsesPatrolPrimaryStateFamily(mode) ||
		!replayActivityAuthorityDelaysPatrolPrimaryStatePhase(mode) ||
		!replayActivityAuthorityPromotesPatrolPrimaryStateAtBootstrap25(mode) ||
		!replayActivityAuthorityPreservesPatrolPrimaryLocalPost30Status(mode) ||
		!replayActivityAuthorityProjectsPatrolPlainsMembership(mode) ||
		!replayActivityAuthorityProjectsPatrolPlainsMembershipLoadEvent(mode) ||
		!replayActivityAuthorityAllowsPatrolMembershipEvent24SequenceAdvance(mode) ||
		!replayActivityAuthorityAdaptsPatrolPostMembershipSplitUpdate(mode) {
		t.Fatal("Oasis-event mode does not preserve the complete split-update topology")
	}
	if got := readMSBUintBits(patrolReplayOasisMembershipLoadEventBits[:], 0, 3); got != 3 {
		t.Fatalf("Oasis event raw state=%#x, want biased state 3", got)
	}
	if got := readMSBUintBits(patrolReplayOasisMembershipLoadEventBits[:], 3, 8); got != 1 {
		t.Fatalf("Oasis event flag=%#x, want 1", got)
	}
	if got := readMSBUintBits(patrolReplayOasisMembershipLoadEventBits[:], 11, 10); got != patrolReplayPlainsOasisInsertionPoint+1 {
		t.Fatalf("Oasis event raw ordinal=%#x, want biased %d", got, patrolReplayPlainsOasisInsertionPoint+1)
	}
	if got := readMSBUintBits(patrolReplayOasisMembershipLoadEventBits[:], 21, 32); got != uint64(patrolReplayPlainsOasisSpawnHash) {
		t.Fatalf("Oasis event key=%#x, want %#x", got, patrolReplayPlainsOasisSpawnHash)
	}

	replay, err := loadCaptureReplay("captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl")
	if err != nil {
		t.Fatalf("load patrol capture: %v", err)
	}
	session := replay.newSession()
	if !session.selectConnectionByIndex(20) {
		t.Fatal("Mars activity connection 20 not found")
	}

	var marsGlobal []byte
	for _, frame := range session.conn.serverFrames {
		if body, ok := capturedSelectedAccountResponseBody(frame.payload, 0x01); ok && isCapturedReplayMarsExclusionGlobalActivityState(body) {
			marsGlobal = frame.payload
			break
		}
	}
	if len(marsGlobal) == 0 {
		t.Fatal("Mars global fixture not found")
	}

	earlyOut, earlyRewritten := session.rewriteReplayPatrolActivityStateCarrier(marsGlobal, mode)
	session.patrolPrimaryPostMembershipSent = true
	postOut, postRewritten := session.rewriteReplayPatrolActivityStateCarrier(marsGlobal, mode)
	if !earlyRewritten || !postRewritten {
		t.Fatalf("global rewrite failed: early=%v post=%v", earlyRewritten, postRewritten)
	}
	earlyBody, earlyOK := capturedSelectedAccountResponseBody(earlyOut, 0x01)
	postBody, postOK := capturedSelectedAccountResponseBody(postOut, 0x01)
	if !earlyOK || !postOK || len(earlyBody) != patrolReplayPlainsOasisGlobalActivityStateBodyLen || len(postBody) != len(earlyBody) {
		t.Fatalf("global body mismatch: early_ok=%v post_ok=%v early_len=%d post_len=%d", earlyOK, postOK, len(earlyBody), len(postBody))
	}
	if got := readMSBUintBits(earlyBody, patrolReplayGlobalActivityInsertionPointBit, 10); got != patrolReplayPlainsOasisBootstrapSliceOrdinal+1 {
		t.Fatalf("early bootstrap ordinal wire value=%#x", got)
	}
	if got := readMSBUintBits(earlyBody, patrolReplayGlobalActivitySpawnHashBit, 32); got != uint64(patrolReplayPlainsOasisBootstrapSliceKey) {
		t.Fatalf("early bootstrap key=%#x", got)
	}
	if got := readMSBUintBits(postBody, patrolReplayGlobalActivityInsertionPointBit, 10); got != patrolReplayPlainsOasisInsertionPoint+1 {
		t.Fatalf("post-membership Oasis ordinal wire value=%#x", got)
	}
	if got := readMSBUintBits(postBody, patrolReplayGlobalActivitySpawnHashBit, 32); got != uint64(patrolReplayPlainsOasisSpawnHash) {
		t.Fatalf("post-membership Oasis key=%#x", got)
	}
	if got := readMSBUintBits(postBody, patrolReplayGlobalActivityChecksumBit, 32); got != uint64(patrolReplayPlainsPrimaryActivityChecksum) {
		t.Fatalf("post-membership Plains checksum=%#x", got)
	}
	restored := append([]byte(nil), postBody...)
	writeMSBUintBits(restored, patrolReplayGlobalActivityInsertionPointBit, 10, readMSBUintBits(earlyBody, patrolReplayGlobalActivityInsertionPointBit, 10))
	writeMSBUintBits(restored, patrolReplayGlobalActivitySpawnHashBit, 32, readMSBUintBits(earlyBody, patrolReplayGlobalActivitySpawnHashBit, 32))
	if !bytes.Equal(restored, earlyBody) {
		t.Fatal("post-membership Oasis global changed data outside decoded pair")
	}

	seen := make(map[int]int)
	for _, frame := range session.conn.serverFrames {
		body, ok := capturedSelectedAccountResponseBody(frame.payload, 0x0b)
		if !ok || len(replayTestBitPatternOffsetsN(body, patrolReplayMarsMembershipLoadEventBits[:], patrolReplayMembershipLoadEventBitCount)) == 0 {
			continue
		}
		original := append([]byte(nil), frame.payload...)
		out, count, bitOffset := rewriteReplayPatrolPlainsMembershipLoadEvent(frame.payload, mode)
		if count != 1 {
			t.Fatalf("body_len=%d rewrite count=%d, want 1", len(body), count)
		}
		projectedBody, _ := capturedSelectedAccountResponseBody(out, 0x0b)
		wantBits := patrolReplayPlainsMembershipLoadEventBits[:]
		if len(body) == 1713 {
			wantBits = patrolReplayOasisMembershipLoadEventBits[:]
		}
		if got := replayTestBitPatternOffsetsN(projectedBody, wantBits, patrolReplayMembershipLoadEventBitCount); !equalReplayIntSlices(got, []int{bitOffset}) {
			t.Fatalf("body_len=%d projected offsets=%#v, want %#v", len(body), got, []int{bitOffset})
		}
		want := append([]byte(nil), original...)
		wantBody, _ := capturedSelectedAccountResponseBody(want, 0x0b)
		writeBits(wantBody, bitOffset, wantBits, patrolReplayMembershipLoadEventBitCount)
		if !bytes.Equal(out, want) {
			t.Fatalf("body_len=%d projection changed bits outside exact event tuple", len(body))
		}
		seen[len(body)]++
	}
	for _, bodyLen := range []int{7297, 1704, 1680, 1713} {
		if seen[bodyLen] != 1 {
			t.Fatalf("body_len=%d carrier count=%d, want 1", bodyLen, seen[bodyLen])
		}
	}
}

func TestPatrolPlainsOasisFinalEventGatesLaterGlobals(t *testing.T) {
	mode := ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisFinalEvent
	if !IsKnownReplayActivityAuthorityOverride(mode) ||
		!replayActivityAuthorityUsesPatrolPrimaryStateFamily(mode) ||
		!replayActivityAuthorityDelaysPatrolPrimaryStatePhase(mode) ||
		!replayActivityAuthorityPromotesPatrolPrimaryStateAtBootstrap25(mode) ||
		!replayActivityAuthorityPreservesPatrolPrimaryLocalPost30Status(mode) ||
		!replayActivityAuthorityProjectsPatrolPlainsMembership(mode) ||
		!replayActivityAuthorityProjectsPatrolPlainsMembershipLoadEvent(mode) ||
		!replayActivityAuthorityAllowsPatrolMembershipEvent24SequenceAdvance(mode) ||
		!replayActivityAuthorityAdaptsPatrolPostMembershipSplitUpdate(mode) ||
		!replayActivityAuthorityProjectsPatrolOasisFinalLoadEvent(mode) {
		t.Fatal("Oasis-final-event mode does not preserve the complete split-update topology")
	}

	replay, err := loadCaptureReplay("captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl")
	if err != nil {
		t.Fatalf("load patrol capture: %v", err)
	}
	session := replay.newSession()
	if !session.selectConnectionByIndex(20) {
		t.Fatal("Mars activity connection 20 not found")
	}

	var marsGlobal []byte
	var finalEvent capturedBAPFrame
	for _, frame := range session.conn.serverFrames {
		if body, ok := capturedSelectedAccountResponseBody(frame.payload, 0x01); ok && isCapturedReplayMarsExclusionGlobalActivityState(body) && len(marsGlobal) == 0 {
			marsGlobal = frame.payload
		}
		if body, ok := capturedSelectedAccountResponseBody(frame.payload, 0x0b); ok && len(body) == 1713 && len(replayTestBitPatternOffsetsN(body, patrolReplayMarsMembershipLoadEventBits[:], patrolReplayMembershipLoadEventBitCount)) == 1 {
			finalEvent = frame
		}
	}
	if len(marsGlobal) == 0 || len(finalEvent.payload) == 0 {
		t.Fatalf("missing fixtures: global=%d final_event=%d", len(marsGlobal), len(finalEvent.payload))
	}

	// Run434 set this flag before rewriting its 1680/global/marker response
	// batch. The new mode must ignore that earlier boundary and keep the global
	// on the scenario-bootstrap pair until the 1713-byte event itself is sent.
	session.patrolPrimaryPostMembershipSent = true
	earlyOut, earlyRewritten := session.rewriteReplayPatrolActivityStateCarrier(marsGlobal, mode)
	if !earlyRewritten {
		t.Fatal("pre-final-event global rewrite failed")
	}
	earlyBody, earlyOK := capturedSelectedAccountResponseBody(earlyOut, 0x01)
	if !earlyOK {
		t.Fatal("pre-final-event global body missing")
	}
	if got := readMSBUintBits(earlyBody, patrolReplayGlobalActivityInsertionPointBit, 10); got != patrolReplayPlainsOasisBootstrapSliceOrdinal+1 {
		t.Fatalf("pre-final-event ordinal wire value=%#x, want bootstrap", got)
	}
	if got := readMSBUintBits(earlyBody, patrolReplayGlobalActivitySpawnHashBit, 32); got != uint64(patrolReplayPlainsOasisBootstrapSliceKey) {
		t.Fatalf("pre-final-event key=%#x, want bootstrap", got)
	}
	if session.patrolOasisLocalEventSent {
		t.Fatal("local-event gate was armed before rewriting the final carrier")
	}

	server := &Server{ReplayActivityAuthorityOverride: mode}
	state := &bapConnState{replay: session}
	projectedEvent, rewritten := server.rewriteCaptureReplaySelectedAccountPayloads(state, finalEvent, finalEvent.payload)
	if !rewritten || !session.patrolOasisLocalEventSent {
		t.Fatalf("final event rewrite/gate failed: rewritten=%v gate=%v", rewritten, session.patrolOasisLocalEventSent)
	}
	eventBody, eventOK := capturedSelectedAccountResponseBody(projectedEvent, 0x0b)
	if !eventOK {
		t.Fatal("projected final event body missing")
	}
	bitOffset, offsetOK := patrolReplayMembershipLoadEventBitOffset(len(eventBody))
	if !offsetOK {
		t.Fatalf("unexpected final event body len=%d", len(eventBody))
	}
	if got := readMSBUintBits(eventBody, bitOffset+11, 10); got != patrolReplayPlainsOasisInsertionPoint+1 {
		t.Fatalf("final event ordinal wire value=%#x, want local Oasis", got)
	}
	if got := readMSBUintBits(eventBody, bitOffset+21, 32); got != uint64(patrolReplayPlainsOasisSpawnHash) {
		t.Fatalf("final event key=%#x, want local Oasis", got)
	}

	lateOut, lateRewritten := session.rewriteReplayPatrolActivityStateCarrier(marsGlobal, mode)
	if !lateRewritten {
		t.Fatal("post-final-event global rewrite failed")
	}
	lateBody, lateOK := capturedSelectedAccountResponseBody(lateOut, 0x01)
	if !lateOK {
		t.Fatal("post-final-event global body missing")
	}
	if got := readMSBUintBits(lateBody, patrolReplayGlobalActivityInsertionPointBit, 10); got != patrolReplayPlainsOasisInsertionPoint+1 {
		t.Fatalf("post-final-event ordinal wire value=%#x, want local Oasis", got)
	}
	if got := readMSBUintBits(lateBody, patrolReplayGlobalActivitySpawnHashBit, 32); got != uint64(patrolReplayPlainsOasisSpawnHash) {
		t.Fatalf("post-final-event key=%#x, want local Oasis", got)
	}
	if got := readMSBUintBits(lateBody, patrolReplayGlobalActivityChecksumBit, 32); got != uint64(patrolReplayPlainsPrimaryActivityChecksum) {
		t.Fatalf("post-final-event checksum=%#x, want Plains checksum", got)
	}
	restored := append([]byte(nil), lateBody...)
	writeMSBUintBits(restored, patrolReplayGlobalActivityInsertionPointBit, 10, readMSBUintBits(earlyBody, patrolReplayGlobalActivityInsertionPointBit, 10))
	writeMSBUintBits(restored, patrolReplayGlobalActivitySpawnHashBit, 32, readMSBUintBits(earlyBody, patrolReplayGlobalActivitySpawnHashBit, 32))
	if !bytes.Equal(restored, earlyBody) {
		t.Fatal("event-gated global changed data outside decoded pair")
	}
}

func TestPatrolPlainsOasisMembershipModeProjectsOnlyMarsSecondaryKeys(t *testing.T) {
	mode := ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembership
	if !IsKnownReplayActivityAuthorityOverride(mode) ||
		!replayActivityAuthorityUsesPatrolPrimaryStateFamily(mode) ||
		!replayActivityAuthorityDelaysPatrolPrimaryStatePhase(mode) ||
		!replayActivityAuthorityPromotesPatrolPrimaryStateAtBootstrap25(mode) ||
		!replayActivityAuthorityPreservesPatrolPrimaryLocalPost30Status(mode) ||
		!replayActivityAuthorityProjectsPatrolPlainsMembership(mode) {
		t.Fatal("membership mode does not preserve the bootstrap-slice topology")
	}

	replay, err := loadCaptureReplay("captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl")
	if err != nil {
		t.Fatalf("load patrol capture: %v", err)
	}
	session := replay.newSession()
	if !session.selectConnectionByIndex(20) {
		t.Fatal("Mars activity connection 20 not found")
	}
	local, localOK := capturedReplayPatrolPrimaryLocalMembershipCarrier(session.conn)
	post, postOK := capturedReplayPatrolPrimaryLocalPostMembershipCarrier(session.conn)
	if !localOK || len(local.frames) == 0 || !postOK || len(post.frames) == 0 {
		t.Fatalf("membership carriers: local=%v/%d post=%v/%d", localOK, len(local.frames), postOK, len(post.frames))
	}

	tests := []struct {
		name        string
		payload     []byte
		wantOffsets []int
	}{
		{name: "local-membership", payload: local.frames[0].payload, wantOffsets: []int{0x71, 0x137}},
		{name: "post-membership", payload: post.frames[0].payload, wantOffsets: []int{0x8a}},
	}
	var source [4]byte
	var projected [4]byte
	var primary [4]byte
	binary.BigEndian.PutUint32(source[:], patrolReplayMarsSecondaryMembershipKey)
	binary.BigEndian.PutUint32(projected[:], patrolReplayPlainsSecondaryMembershipKey)
	binary.BigEndian.PutUint32(primary[:], 0x80000090)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			original := append([]byte(nil), tt.payload...)
			body, ok := capturedSelectedAccountResponseBody(original, 0x0b)
			if !ok {
				t.Fatal("fixture is not kind-0x0b")
			}
			if got := replayTestBitPatternOffsets(body, source[:]); !equalReplayIntSlices(got, tt.wantOffsets) {
				t.Fatalf("source offsets=%#v, want %#v", got, tt.wantOffsets)
			}
			primaryBefore := replayTestBitPatternOffsets(body, primary[:])
			out, count := rewriteReplayPatrolPlainsMembership(tt.payload, mode)
			if count != len(tt.wantOffsets) {
				t.Fatalf("rewrite count=%d, want %d", count, len(tt.wantOffsets))
			}
			if !bytes.Equal(tt.payload, original) {
				t.Fatal("membership projection mutated its input")
			}
			want := append([]byte(nil), original...)
			wantBody, _ := capturedSelectedAccountResponseBody(want, 0x0b)
			for _, bitOffset := range tt.wantOffsets {
				writeBits(wantBody, bitOffset, projected[:], 32)
			}
			if !bytes.Equal(out, want) {
				t.Fatal("membership projection changed bits outside the exact secondary keys")
			}
			outBody, _ := capturedSelectedAccountResponseBody(out, 0x0b)
			if got := replayTestBitPatternOffsets(outBody, source[:]); len(got) != 0 {
				t.Fatalf("source key remains at offsets %#v", got)
			}
			if got := replayTestBitPatternOffsets(outBody, projected[:]); !equalReplayIntSlices(got, tt.wantOffsets) {
				t.Fatalf("projected offsets=%#v, want %#v", got, tt.wantOffsets)
			}
			if primaryAfter := replayTestBitPatternOffsets(outBody, primary[:]); !equalReplayIntSlices(primaryAfter, primaryBefore) {
				t.Fatalf("primary key offsets changed: before=%#v after=%#v", primaryBefore, primaryAfter)
			}
		})
	}
}

func TestPatrolPlainsOasisMembershipProjectionIsIsolatedAndIntegrated(t *testing.T) {
	replay, err := loadCaptureReplay("captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl")
	if err != nil {
		t.Fatalf("load patrol capture: %v", err)
	}
	session := replay.newSession()
	if !session.selectConnectionByIndex(20) {
		t.Fatal("Mars activity connection 20 not found")
	}
	carrier, ok := capturedReplayPatrolPrimaryLocalMembershipCarrier(session.conn)
	if !ok || len(carrier.frames) == 0 {
		t.Fatal("Mars local membership carrier not found")
	}
	payload := carrier.frames[0].payload
	if out, count := rewriteReplayPatrolPlainsMembership(payload, ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatus); count != 0 || !bytes.Equal(out, payload) {
		t.Fatal("existing bootstrap-slice mode unexpectedly changed membership")
	}
	global := mustDecodeReplayActivityAuthorityHex(t, replayMarsExclusionAuthorityPayloadHex)
	if out, count := rewriteReplayPatrolPlainsMembership(global, ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembership); count != 0 || !bytes.Equal(out, global) {
		t.Fatal("membership mode changed a non-kind-0x0b response")
	}

	server := &Server{ReplayActivityAuthorityOverride: ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembership}
	out, rewritten := server.rewriteCaptureReplaySelectedAccountPayloads(nil, capturedBAPFrame{id: 0x09}, payload)
	if !rewritten {
		t.Fatal("server selected-account path did not apply membership projection")
	}
	body, bodyOK := capturedSelectedAccountResponseBody(out, 0x0b)
	if !bodyOK {
		t.Fatal("integrated projection lost the kind-0x0b response shape")
	}
	var projected [4]byte
	binary.BigEndian.PutUint32(projected[:], patrolReplayPlainsSecondaryMembershipKey)
	if got := replayTestBitPatternOffsets(body, projected[:]); !equalReplayIntSlices(got, []int{0x71, 0x137}) {
		t.Fatalf("integrated projected offsets=%#v, want %#v", got, []int{0x71, 0x137})
	}
}

func TestPatrolPlainsOasisMembershipLoadEventProjectsOnlyExactCarriers(t *testing.T) {
	mode := ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEvent
	if !IsKnownReplayActivityAuthorityOverride(mode) ||
		!replayActivityAuthorityUsesPatrolPrimaryStateFamily(mode) ||
		!replayActivityAuthorityDelaysPatrolPrimaryStatePhase(mode) ||
		!replayActivityAuthorityPromotesPatrolPrimaryStateAtBootstrap25(mode) ||
		!replayActivityAuthorityPreservesPatrolPrimaryLocalPost30Status(mode) ||
		!replayActivityAuthorityProjectsPatrolPlainsMembership(mode) ||
		!replayActivityAuthorityProjectsPatrolPlainsMembershipLoadEvent(mode) {
		t.Fatal("membership-event mode does not preserve the bootstrap-slice membership topology")
	}
	if got := readMSBUintBits(patrolReplayMarsMembershipLoadEventBits[:], 0, 3); got != 3 {
		t.Fatalf("Mars event raw state=%#x, want biased state 3", got)
	}
	if got := readMSBUintBits(patrolReplayMarsMembershipLoadEventBits[:], 3, 8); got != 1 {
		t.Fatalf("Mars event flag=%#x, want 1", got)
	}
	if got := readMSBUintBits(patrolReplayMarsMembershipLoadEventBits[:], 11, 10); got != 0x92 {
		t.Fatalf("Mars event raw ordinal=%#x, want biased 0x92", got)
	}
	if got := readMSBUintBits(patrolReplayPlainsMembershipLoadEventBits[:], 11, 10); got != 0x49 {
		t.Fatalf("target event raw ordinal=%#x, want biased 0x49", got)
	}
	if got := readMSBUintBits(patrolReplayPlainsMembershipLoadEventBits[:], 21, 32); got != uint64(patrolReplayPlainsOasisBootstrapSliceKey) {
		t.Fatalf("target event key=%#x, want %#x", got, patrolReplayPlainsOasisBootstrapSliceKey)
	}

	replay, err := loadCaptureReplay("captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl")
	if err != nil {
		t.Fatalf("load patrol capture: %v", err)
	}
	session := replay.newSession()
	if !session.selectConnectionByIndex(20) {
		t.Fatal("Mars activity connection 20 not found")
	}
	wantOffsets := map[int]int{
		7297: 58189,
		1704: 13554,
		1680: 13381,
		1713: 13642,
	}
	seen := make(map[int]int)
	var integrationPayload []byte
	for _, frame := range session.conn.serverFrames {
		body, ok := capturedSelectedAccountResponseBody(frame.payload, 0x0b)
		if !ok {
			continue
		}
		sourceOffsets := replayTestBitPatternOffsetsN(
			body,
			patrolReplayMarsMembershipLoadEventBits[:],
			patrolReplayMembershipLoadEventBitCount,
		)
		if len(sourceOffsets) == 0 {
			continue
		}
		wantOffset, expected := wantOffsets[len(body)]
		if !expected || !equalReplayIntSlices(sourceOffsets, []int{wantOffset}) {
			t.Fatalf("unexpected source carrier body_len=%d offsets=%#v", len(body), sourceOffsets)
		}
		original := append([]byte(nil), frame.payload...)
		out, count, bitOffset := rewriteReplayPatrolPlainsMembershipLoadEvent(frame.payload, mode)
		if count != 1 || bitOffset != wantOffset {
			t.Fatalf("body_len=%d rewrite count/offset=%d/%d, want 1/%d", len(body), count, bitOffset, wantOffset)
		}
		if !bytes.Equal(frame.payload, original) {
			t.Fatalf("body_len=%d projection mutated its input", len(body))
		}
		want := append([]byte(nil), original...)
		wantBody, _ := capturedSelectedAccountResponseBody(want, 0x0b)
		writeBits(wantBody, wantOffset, patrolReplayPlainsMembershipLoadEventBits[:], patrolReplayMembershipLoadEventBitCount)
		if !bytes.Equal(out, want) {
			t.Fatalf("body_len=%d projection changed bits outside the exact event tuple", len(body))
		}
		outBody, _ := capturedSelectedAccountResponseBody(out, 0x0b)
		if got := replayTestBitPatternOffsetsN(outBody, patrolReplayMarsMembershipLoadEventBits[:], patrolReplayMembershipLoadEventBitCount); len(got) != 0 {
			t.Fatalf("body_len=%d source event remains at offsets %#v", len(body), got)
		}
		if got := replayTestBitPatternOffsetsN(outBody, patrolReplayPlainsMembershipLoadEventBits[:], patrolReplayMembershipLoadEventBitCount); !equalReplayIntSlices(got, []int{wantOffset}) {
			t.Fatalf("body_len=%d target offsets=%#v, want %#v", len(body), got, []int{wantOffset})
		}
		seen[len(body)]++
		if integrationPayload == nil {
			integrationPayload = original
		}
	}
	if len(seen) != len(wantOffsets) {
		t.Fatalf("source carrier shapes seen=%v, want all %v", seen, wantOffsets)
	}
	for bodyLen := range wantOffsets {
		if seen[bodyLen] != 1 {
			t.Fatalf("body_len=%d carrier count=%d, want 1", bodyLen, seen[bodyLen])
		}
	}

	if out, count, bitOffset := rewriteReplayPatrolPlainsMembershipLoadEvent(integrationPayload, ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembership); count != 0 || bitOffset != -1 || !bytes.Equal(out, integrationPayload) {
		t.Fatal("prior membership-only mode unexpectedly projected the load event")
	}
	corrupt := append([]byte(nil), integrationPayload...)
	corruptBody, _ := capturedSelectedAccountResponseBody(corrupt, 0x0b)
	corruptOffset, _ := patrolReplayMembershipLoadEventBitOffset(len(corruptBody))
	setBit(corruptBody, corruptOffset+11, bitAt(corruptBody, corruptOffset+11)^1)
	if out, count, bitOffset := rewriteReplayPatrolPlainsMembershipLoadEvent(corrupt, mode); count != 0 || bitOffset != -1 || !bytes.Equal(out, corrupt) {
		t.Fatal("source-mismatched carrier unexpectedly projected the load event")
	}
	global := mustDecodeReplayActivityAuthorityHex(t, replayMarsExclusionAuthorityPayloadHex)
	if out, count, bitOffset := rewriteReplayPatrolPlainsMembershipLoadEvent(global, mode); count != 0 || bitOffset != -1 || !bytes.Equal(out, global) {
		t.Fatal("non-membership response unexpectedly projected the load event")
	}

	server := &Server{ReplayActivityAuthorityOverride: mode}
	out, rewritten := server.rewriteCaptureReplaySelectedAccountPayloads(nil, capturedBAPFrame{id: 0x09}, integrationPayload)
	if !rewritten {
		t.Fatal("server selected-account path did not apply membership-event projection")
	}
	outBody, bodyOK := capturedSelectedAccountResponseBody(out, 0x0b)
	if !bodyOK {
		t.Fatal("integrated projection lost the kind-0x0b response shape")
	}
	wantOffset, _ := patrolReplayMembershipLoadEventBitOffset(len(outBody))
	if got := replayTestBitPatternOffsetsN(outBody, patrolReplayPlainsMembershipLoadEventBits[:], patrolReplayMembershipLoadEventBitCount); !equalReplayIntSlices(got, []int{wantOffset}) {
		t.Fatalf("integrated target offsets=%#v, want %#v", got, []int{wantOffset})
	}
}

func TestPatrolPlainsOasisMembershipEventSequenceAdvanceAdmitsOnlyExactPostEventRequest(t *testing.T) {
	mode := ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvance
	if !IsKnownReplayActivityAuthorityOverride(mode) ||
		!replayActivityAuthorityUsesPatrolPrimaryStateFamily(mode) ||
		!replayActivityAuthorityDelaysPatrolPrimaryStatePhase(mode) ||
		!replayActivityAuthorityPromotesPatrolPrimaryStateAtBootstrap25(mode) ||
		!replayActivityAuthorityPreservesPatrolPrimaryLocalPost30Status(mode) ||
		!replayActivityAuthorityProjectsPatrolPlainsMembership(mode) ||
		!replayActivityAuthorityProjectsPatrolPlainsMembershipLoadEvent(mode) ||
		!replayActivityAuthorityAllowsPatrolMembershipEvent24SequenceAdvance(mode) {
		t.Fatal("sequence-advance mode does not preserve the membership-event topology")
	}
	if replayActivityAuthorityAllowsPatrolMembershipEvent24SequenceAdvance(ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEvent) {
		t.Fatal("run-429 membership-event mode unexpectedly enables sequence admission")
	}
	server := &Server{ReplayActivityAuthorityOverride: mode}
	if !server.captureReplaySessionOptions(true).SelectedAccountAllowPatrolMembershipEvent24Advance {
		t.Fatal("activity replay did not enable the exact sequence admission")
	}
	if server.captureReplaySessionOptions(false).SelectedAccountAllowPatrolMembershipEvent24Advance {
		t.Fatal("main replay unexpectedly enabled the activity-only sequence admission")
	}

	replay, err := loadCaptureReplay("captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl")
	if err != nil {
		t.Fatalf("load patrol capture: %v", err)
	}
	control := replay.newSession()
	if !control.selectConnectionByIndex(20) {
		t.Fatal("Mars activity connection 20 not found")
	}
	eventIndex := -1
	var capturedFrame capturedBAPFrame
	for i, frame := range control.conn.events {
		if frame.direction == "client_to_server" && frame.id == 0x08 && frame.frameOrder == patrolMembershipEvent24SequenceAdvanceFrameOrder {
			eventIndex = i
			capturedFrame = frame
			break
		}
	}
	if eventIndex < 0 {
		t.Fatal("captured post-membership kind-0x24 frame 38034 not found")
	}
	livePayload := append([]byte(nil), capturedFrame.payload...)
	binary.BigEndian.PutUint32(livePayload[21:25], 8)
	if !capturedPatrolMembershipEvent24SequenceAdvanceMatches(capturedFrame, 0x08, livePayload) {
		t.Fatal("exact captured 7 -> live 8 request did not satisfy the narrow matcher")
	}
	wrongFrame := capturedFrame
	wrongFrame.frameOrder--
	if capturedPatrolMembershipEvent24SequenceAdvanceMatches(wrongFrame, 0x08, livePayload) {
		t.Fatal("wrong capture frame order satisfied the narrow matcher")
	}
	wrongSequence := append([]byte(nil), livePayload...)
	binary.BigEndian.PutUint32(wrongSequence[21:25], 9)
	if capturedPatrolMembershipEvent24SequenceAdvanceMatches(capturedFrame, 0x08, wrongSequence) {
		t.Fatal("non-8 live sequence satisfied the narrow matcher")
	}

	control.eventIndex = eventIndex
	if frames, ok := control.framesForClientTimeline(0x08, 35, livePayload); !ok || len(frames) != 0 {
		t.Fatalf("run-429 control did not skip to the later captured no-response sequence 8: ok=%v frames=%d", ok, len(frames))
	}
	if control.eventIndex <= eventIndex+1 {
		t.Fatalf("run-429 control event index=%d, want advance past responding frame at %d", control.eventIndex, eventIndex)
	}
	enabled := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPatrolMembershipEvent24Advance: true,
	})
	if !enabled.selectConnectionByIndex(20) {
		t.Fatal("Mars activity connection 20 not found for enabled session")
	}
	enabled.eventIndex = eventIndex
	frames, ok := enabled.framesForClientTimeline(0x08, 35, livePayload)
	if !ok {
		t.Fatal("sequence-advance mode did not admit the exact live request")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x01, 0x02, 0x0b})
	wantBodyLens := []int{342, 5, 1679}
	for i, frame := range frames {
		_, bodyStart, bodyEnd, bodyOK := capturedSelectedAccountResponseBodyRange(frame.payload)
		if !bodyOK || bodyEnd-bodyStart != wantBodyLens[i] {
			t.Fatalf("response %d body len=%d ok=%v, want %d", i, bodyEnd-bodyStart, bodyOK, wantBodyLens[i])
		}
	}
}

func TestPatrolPlainsOasisPostMembershipSplitUpdateReleasesExactCapturedBatch(t *testing.T) {
	mode := ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdate
	if !IsKnownReplayActivityAuthorityOverride(mode) ||
		!replayActivityAuthorityUsesPatrolPrimaryStateFamily(mode) ||
		!replayActivityAuthorityDelaysPatrolPrimaryStatePhase(mode) ||
		!replayActivityAuthorityPromotesPatrolPrimaryStateAtBootstrap25(mode) ||
		!replayActivityAuthorityPreservesPatrolPrimaryLocalPost30Status(mode) ||
		!replayActivityAuthorityProjectsPatrolPlainsMembership(mode) ||
		!replayActivityAuthorityProjectsPatrolPlainsMembershipLoadEvent(mode) ||
		!replayActivityAuthorityAllowsPatrolMembershipEvent24SequenceAdvance(mode) ||
		!replayActivityAuthorityAdaptsPatrolPostMembershipSplitUpdate(mode) {
		t.Fatal("split-update mode does not preserve the sequence-advance topology")
	}
	if replayActivityAuthorityAdaptsPatrolPostMembershipSplitUpdate(ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvance) {
		t.Fatal("run-430 sequence-advance mode unexpectedly enables split-update adaptation")
	}
	server := &Server{ReplayActivityAuthorityOverride: mode}
	if !server.captureReplaySessionOptions(true).SelectedAccountAdaptPatrolPostMembershipSplit {
		t.Fatal("activity replay did not enable the exact split-update adaptation")
	}
	if server.captureReplaySessionOptions(false).SelectedAccountAdaptPatrolPostMembershipSplit {
		t.Fatal("main replay unexpectedly enabled the activity-only split-update adaptation")
	}

	replay, err := loadCaptureReplay("captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl")
	if err != nil {
		t.Fatalf("load patrol capture: %v", err)
	}
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPatrolMembershipEvent24Advance: true,
		SelectedAccountAdaptPatrolPostMembershipSplit:      true,
	})
	if !session.selectConnectionByIndex(20) {
		t.Fatal("Mars activity connection 20 not found")
	}
	advanceIndex := -1
	var capturedAdvance []byte
	for i, frame := range session.conn.events {
		if frame.direction == "client_to_server" && frame.id == 0x08 && frame.frameOrder == patrolMembershipEvent24SequenceAdvanceFrameOrder {
			advanceIndex = i
			capturedAdvance = append([]byte(nil), frame.payload...)
			break
		}
	}
	if advanceIndex < 0 {
		t.Fatal("captured frame-38034 admission request not found")
	}
	liveAdvance := append([]byte(nil), capturedAdvance...)
	binary.BigEndian.PutUint32(liveAdvance[21:25], 8)
	session.eventIndex = advanceIndex
	frames, ok := session.framesForClient(0x08, 33, liveAdvance)
	if !ok {
		t.Fatal("exact sequence admission was not accepted")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x01, 0x02, 0x0b})
	if session.patrolPostMembershipSplitStage != patrolPostMembershipSplitWant11 {
		t.Fatalf("post-admission stage=%d, want kind-0x11", session.patrolPostMembershipSplitStage)
	}

	live11 := mustDecodeReplayActivityAuthorityHex(t, "0000f13407074131010000001100000008000000000000000880000009")
	first15 := mustDecodeReplayActivityAuthorityHex(t, "0000f1340707413101000000150000001600000000b1260472771600000121480102393b8afffffffea1c0")
	liveSequence9 := mustDecodeReplayActivityAuthorityHex(t, "0000f134070741310100000024000000040000000000000009")
	second15 := mustDecodeReplayActivityAuthorityHex(t, "0000f1340707413101000000150000000c00000000890112604727716000000000")

	for _, step := range []struct {
		name      string
		context   uint32
		payload   []byte
		wantStage int
	}{
		{name: "kind11", context: 34, payload: live11, wantStage: patrolPostMembershipSplitWantFirst15},
		{name: "first15", context: 35, payload: first15, wantStage: patrolPostMembershipSplitWantSequence9},
		{name: "sequence9", context: 36, payload: liveSequence9, wantStage: patrolPostMembershipSplitWantSecond15},
	} {
		stepFrames, stepOK := session.framesForClient(0x08, step.context, step.payload)
		if !stepOK || len(stepFrames) != 0 {
			t.Fatalf("%s stage: ok=%v frames=%d, want accepted without response", step.name, stepOK, len(stepFrames))
		}
		if session.patrolPostMembershipSplitStage != step.wantStage {
			t.Fatalf("%s stage=%d, want %d", step.name, session.patrolPostMembershipSplitStage, step.wantStage)
		}
	}

	frames, ok = session.framesForClient(0x08, 37, second15)
	if !ok {
		t.Fatal("second split kind-0x15 did not release captured response batch")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05, 0x0b, 0x01, 0x02, 0x0b})
	wantBodyLens := []int{8704, 1711, 342, 5, 1679}
	for i, frame := range frames {
		_, bodyStart, bodyEnd, bodyOK := capturedSelectedAccountResponseBodyRange(frame.payload)
		if !bodyOK || bodyEnd-bodyStart != wantBodyLens[i] {
			t.Fatalf("response %d body len=%d ok=%v, want %d", i, bodyEnd-bodyStart, bodyOK, wantBodyLens[i])
		}
	}
	if session.patrolPostMembershipSplitStage != patrolPostMembershipSplitComplete {
		t.Fatalf("terminal split stage=%d, want complete", session.patrolPostMembershipSplitStage)
	}
	if session.eventIndex >= len(session.conn.events) ||
		!capturedPatrolPostMembershipSequence(session.conn.events[session.eventIndex], 38061, 10) {
		t.Fatalf("post-batch event index=%d does not point at captured sequence 10", session.eventIndex)
	}
}

func TestPatrolPlainsOasisPostMembershipSplitUpdateRejectsWrongStageAndShape(t *testing.T) {
	replay, err := loadCaptureReplay("captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl")
	if err != nil {
		t.Fatalf("load patrol capture: %v", err)
	}
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAdaptPatrolPostMembershipSplit: true,
	})
	if !session.selectConnectionByIndex(20) {
		t.Fatal("Mars activity connection 20 not found")
	}
	for i, frame := range session.conn.events {
		if capturedPatrolPostMembershipSequence(frame, patrolPostMembershipSequence8FrameOrder, 8) {
			session.eventIndex = i
			break
		}
	}
	session.patrolPostMembershipSplitStage = patrolPostMembershipSplitWant11
	first15 := mustDecodeReplayActivityAuthorityHex(t, "0000f1340707413101000000150000001600000000b1260472771600000121480102393b8afffffffea1c0")
	if frames, ok := session.replayPatrolPostMembershipSplitUpdateFrames(1, first15); ok || len(frames) != 0 {
		t.Fatal("out-of-order first kind-0x15 was admitted before kind-0x11")
	}
	live11 := mustDecodeReplayActivityAuthorityHex(t, "0000f13407074131010000001100000008000000000000000880000009")
	bad11 := append([]byte(nil), live11...)
	bad11[len(bad11)-1]++
	if frames, ok := session.replayPatrolPostMembershipSplitUpdateFrames(1, bad11); ok || len(frames) != 0 {
		t.Fatal("wrong kind-0x11 trailer was admitted")
	}

	control := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPatrolMembershipEvent24Advance: true,
	})
	if !control.selectConnectionByIndex(20) {
		t.Fatal("Mars activity connection 20 not found for run-430 control")
	}
	control.eventIndex = session.eventIndex
	control.patrolPostMembershipSplitStage = patrolPostMembershipSplitWant11
	if frames, ok := control.replayPatrolPostMembershipSplitUpdateFrames(1, live11); ok || len(frames) != 0 {
		t.Fatal("run-430 control unexpectedly admitted split-update stage")
	}
}

func replayTestBitPatternOffsets(body, pattern []byte) []int {
	if len(pattern) == 0 {
		return nil
	}
	var offsets []int
	patternBits := len(pattern) * 8
	for bitOffset := 0; bitOffset+patternBits <= len(body)*8; bitOffset++ {
		if bitRangeEqual(body, bitOffset, pattern, patternBits) {
			offsets = append(offsets, bitOffset)
		}
	}
	return offsets
}

func replayTestBitPatternOffsetsN(body, pattern []byte, patternBits int) []int {
	if len(pattern) == 0 || patternBits <= 0 || patternBits > len(pattern)*8 {
		return nil
	}
	var offsets []int
	for bitOffset := 0; bitOffset+patternBits <= len(body)*8; bitOffset++ {
		if bitRangeEqual(body, bitOffset, pattern, patternBits) {
			offsets = append(offsets, bitOffset)
		}
	}
	return offsets
}

func equalReplayIntSlices(left, right []int) bool {
	if len(left) != len(right) {
		return false
	}
	for i := range left {
		if left[i] != right[i] {
			return false
		}
	}
	return true
}

func TestPatrolPlainsOasisPrimaryBootstrapSliceReadyRepublishesOnSixthPoll(t *testing.T) {
	mode := ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceReadyRepublish
	if !IsKnownReplayActivityAuthorityOverride(mode) ||
		!replayActivityAuthorityUsesPatrolPrimaryStateFamily(mode) ||
		!replayActivityAuthorityDelaysPatrolPrimaryStatePhase(mode) ||
		!replayActivityAuthorityPromotesPatrolPrimaryStateAtBootstrap25(mode) ||
		!replayActivityAuthorityPreservesPatrolPrimaryLocalPost30Status(mode) ||
		!replayActivityAuthorityRepublishesPatrolPrimaryReadyState(mode) {
		t.Fatal("ready-republish mode does not preserve the bootstrap-slice topology")
	}

	replay, err := loadCaptureReplay("captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl")
	if err != nil {
		t.Fatalf("load patrol capture: %v", err)
	}
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountRepublishPatrolPrimaryReadyState: true,
	})
	if !session.selectConnectionByIndex(20) {
		t.Fatal("Mars activity connection 20 not found")
	}

	var marsGlobal []byte
	for _, frame := range session.conn.serverFrames {
		if body, ok := capturedSelectedAccountResponseBody(frame.payload, 0x01); ok && isCapturedReplayMarsExclusionGlobalActivityState(body) {
			marsGlobal = frame.payload
			break
		}
	}
	if len(marsGlobal) == 0 {
		t.Fatal("Mars global fixture not found")
	}
	for i := 0; i < 5; i++ {
		out, rewritten := session.rewriteReplayPatrolActivityStateCarrier(marsGlobal, mode)
		body, bodyOK := capturedSelectedAccountResponseBody(out, 0x01)
		if !rewritten || !bodyOK ||
			readMSBUintBits(body, patrolReplayGlobalActivityInsertionPointBit, 10) != patrolReplayPlainsOasisBootstrapSliceOrdinal+1 ||
			!bitRangeEqual(body, patrolReplayPlainsOasisScenarioIdentifierBit, encodeReplayBiasedU8String("patrol_plains_com01", 40), 40*8) {
			t.Fatalf("target global %d was not projected", i+1)
		}
	}
	if session.patrolActivityAuthorityGlobalRows != 5 {
		t.Fatalf("target global rows = %d, want 5", session.patrolActivityAuthorityGlobalRows)
	}

	poll := selectedAccountRequestPayloadForTest(0x0f, []byte{0}, nil)
	for i := 1; i < 6; i++ {
		if frames, ok := session.replayPatrolPrimaryReadyGlobalStateFrames(poll); ok || len(frames) != 0 {
			t.Fatalf("poll %d republished early: ok=%v frames=%d", i, ok, len(frames))
		}
	}
	frames, ok := session.replayPatrolPrimaryReadyGlobalStateFrames(poll)
	if !ok || len(frames) != 1 {
		t.Fatalf("sixth poll republish: ok=%v frames=%d", ok, len(frames))
	}
	body, bodyOK := capturedSelectedAccountResponseBody(frames[0].payload, 0x01)
	if !bodyOK || len(body) != patrolReplayPlainsOasisGlobalActivityStateBodyLen ||
		readMSBUintBits(body, patrolReplayGlobalActivityInsertionPointBit, 10) != patrolReplayPlainsOasisBootstrapSliceOrdinal+1 ||
		readMSBUintBits(body, patrolReplayGlobalActivitySpawnHashBit, 32) != uint64(patrolReplayPlainsOasisBootstrapSliceKey) ||
		!bitRangeEqual(body, patrolReplayPlainsOasisScenarioIdentifierBit, encodeReplayBiasedU8String("patrol_plains_com01", 40), 40*8) {
		t.Fatal("sixth-poll republish does not contain the exact target global state")
	}
	if !session.patrolPrimaryReadyRepublished || session.patrolPrimaryReadyRepublishPollCount != 6 {
		t.Fatalf("republish state: sent=%v polls=%d", session.patrolPrimaryReadyRepublished, session.patrolPrimaryReadyRepublishPollCount)
	}
	if duplicate, duplicateOK := session.replayPatrolPrimaryReadyGlobalStateFrames(poll); duplicateOK || len(duplicate) != 0 {
		t.Fatal("ready global state republished more than once")
	}
}

func TestPatrolPlainsOasisPrimaryLocalStatusAfterFirstGlobalStagesTarget(t *testing.T) {
	mode := ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryLocalStatusAfterFirstGlobal
	if !IsKnownReplayActivityAuthorityOverride(mode) ||
		!replayActivityAuthorityUsesPatrolPrimaryStateFamily(mode) ||
		!replayActivityAuthorityDelaysPatrolPrimaryStatePhase(mode) ||
		!replayActivityAuthorityPreservesPatrolPrimaryLocalPost30Status(mode) {
		t.Fatal("staged Plains/Oasis mode does not preserve the proven primary/local-status topology")
	}

	replay, err := loadCaptureReplay("captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl")
	if err != nil {
		t.Fatalf("load patrol capture: %v", err)
	}
	control := replay.newSession()
	staged := replay.newSession()
	if !control.selectConnectionByIndex(20) || !staged.selectConnectionByIndex(20) {
		t.Fatal("Mars activity connection 20 not found")
	}

	var marsGlobal []byte
	for _, frame := range control.conn.serverFrames {
		if body, ok := capturedSelectedAccountResponseBody(frame.payload, 0x01); ok && isCapturedReplayMarsExclusionGlobalActivityState(body) {
			marsGlobal = frame.payload
			break
		}
	}
	if len(marsGlobal) == 0 {
		t.Fatal("Mars global fixture not found")
	}

	controlOut, controlRewritten := control.rewriteReplayPatrolActivityStateCarrier(marsGlobal, ReplayActivityAuthorityOverridePatrolDeltasPrimaryLocalStatusControl)
	firstOut, firstRewritten := staged.rewriteReplayPatrolActivityStateCarrier(marsGlobal, mode)
	if !controlRewritten || !firstRewritten || !bytes.Equal(firstOut, controlOut) {
		t.Fatal("first staged global did not remain coherent primary Deltas state")
	}
	secondOut, secondRewritten := staged.rewriteReplayPatrolActivityStateCarrier(marsGlobal, mode)
	if !secondRewritten || bytes.Equal(secondOut, controlOut) {
		t.Fatal("second staged global was not projected to Plains/Oasis")
	}
	secondBody, ok := capturedSelectedAccountResponseBody(secondOut, 0x01)
	if !ok ||
		readMSBUintBits(secondBody, patrolReplayGlobalActivityChecksumBit, 32) != uint64(patrolReplayPlainsPrimaryActivityChecksum) ||
		!bitRangeEqual(secondBody, patrolReplayPlainsOasisScenarioIdentifierBit, encodeReplayBiasedU8String("patrol_plains_com01", 40), 40*8) {
		t.Fatal("second staged global does not carry the Plains/Oasis target")
	}
}

func TestPatrolActivityStatePhaseBridgePreservesSkippedMarsBurst(t *testing.T) {
	replay, err := loadCaptureReplay("captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl")
	if err != nil {
		t.Fatalf("load patrol capture: %v", err)
	}
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountPreservePatrolActivityStatePhase: true,
	})
	if !session.selectConnectionByIndex(20) {
		t.Fatal("Mars activity connection 20 not found")
	}

	phaseRequestIndex := -1
	var phaseRequest []byte
	var laterHeartbeat []byte
	for i, frame := range session.conn.events {
		if frame.direction != "client_to_server" || frame.id != 0x08 || capturedSelectedAccountRequestKind(frame.payload) != 0x15 {
			continue
		}
		frames, end := capturedImmediateServerFrames(session.conn, i+1)
		if !capturedPatrolActivityStatePhaseBurst(frames) {
			continue
		}
		phaseRequestIndex = i
		phaseRequest = append([]byte(nil), frame.payload...)
		for j := end; j < len(session.conn.events); j++ {
			next := session.conn.events[j]
			if next.direction == "client_to_server" && next.id == 0x08 && capturedSelectedAccountRequestKind(next.payload) == 0x25 {
				laterHeartbeat = append([]byte(nil), next.payload...)
				break
			}
		}
		break
	}
	if phaseRequestIndex < 0 || len(laterHeartbeat) == 0 {
		t.Fatal("Mars authoritative-data burst or following heartbeat not found")
	}

	session.eventIndex = phaseRequestIndex
	if _, ok := session.selectedAccountFallbackFrames(laterHeartbeat); !ok {
		t.Fatal("early live heartbeat did not advance to captured Mars heartbeat")
	}
	if len(session.pendingPatrolActivityStateFrames) == 0 {
		t.Fatal("intervening full activity-state burst was discarded")
	}

	frames, ok := session.takePendingPatrolActivityStatePhaseFrames(phaseRequest)
	if !ok || !capturedPatrolActivityStatePhaseBurst(frames) {
		t.Fatal("following live authoritative-data request did not receive preserved full-state burst")
	}
	if len(session.pendingPatrolActivityStateFrames) != 0 || len(session.pendingPatrolActivityStateCapturedRequest) != 0 {
		t.Fatal("preserved activity-state phase was not one-shot")
	}
}

func TestPatrolPrimaryActivityStatePhaseDelaysToHeartbeat(t *testing.T) {
	replay, err := loadCaptureReplay("captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl")
	if err != nil {
		t.Fatalf("load patrol capture: %v", err)
	}
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountDelayPatrolActivityStatePhaseTo25: true,
	})
	if !session.selectConnectionByIndex(20) {
		t.Fatal("Mars activity connection 20 not found")
	}

	var phaseRequest, heartbeat []byte
	var phaseFrames []capturedBAPFrame
	for i, frame := range session.conn.events {
		if frame.direction != "client_to_server" || frame.id != 0x08 || capturedSelectedAccountRequestKind(frame.payload) != 0x15 {
			continue
		}
		frames, end := capturedImmediateServerFrames(session.conn, i+1)
		if !capturedPatrolActivityStatePhaseBurst(frames) {
			continue
		}
		phaseRequest = append([]byte(nil), frame.payload...)
		phaseFrames = append([]capturedBAPFrame(nil), frames...)
		for j := end; j < len(session.conn.events); j++ {
			next := session.conn.events[j]
			if next.direction == "client_to_server" && next.id == 0x08 && capturedSelectedAccountRequestKind(next.payload) == 0x25 {
				heartbeat = append([]byte(nil), next.payload...)
				break
			}
		}
		break
	}
	if len(phaseRequest) == 0 || len(heartbeat) == 0 {
		t.Fatal("Mars primary state phase or following heartbeat not found")
	}
	if !session.delayPatrolActivityStatePhaseTo25(0x08, 0x15, phaseRequest, phaseFrames) {
		t.Fatal("primary state phase was not delayed")
	}
	if frames, ok := session.takePendingPatrolActivityStatePhaseFrames(phaseRequest); ok || len(frames) != 0 {
		t.Fatal("delayed primary state phase was released to another 0x15")
	}
	frames, ok := session.takePendingPatrolActivityStatePhaseFrames(heartbeat)
	if !ok || len(frames) == 0 {
		t.Fatal("following heartbeat did not receive the delayed primary state phase")
	}
	if len(session.pendingPatrolActivityStateFrames) != 0 || len(session.pendingPatrolActivityStateCapturedRequest) != 0 {
		t.Fatal("delayed primary state phase was not one-shot")
	}
}

func TestPatrolPrimaryActivityStateDoesNotDelayAfterContinuationHeartbeat(t *testing.T) {
	replay, err := loadCaptureReplay("captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl")
	if err != nil {
		t.Fatalf("load patrol capture: %v", err)
	}
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountDelayPatrolActivityStatePhaseTo25: true,
	})
	if !session.selectConnectionByIndex(20) {
		t.Fatal("Mars activity connection 20 not found")
	}

	var phaseRequest []byte
	var phaseFrames, continuationFrames []capturedBAPFrame
	for i, frame := range session.conn.events {
		if frame.direction != "client_to_server" || frame.id != 0x08 {
			continue
		}
		frames, _ := capturedImmediateServerFrames(session.conn, i+1)
		switch {
		case len(phaseFrames) == 0 && capturedSelectedAccountRequestKind(frame.payload) == 0x15 && capturedPatrolActivityStatePhaseBurst(frames):
			phaseRequest = append([]byte(nil), frame.payload...)
			phaseFrames = append([]capturedBAPFrame(nil), frames...)
		case len(continuationFrames) == 0 && capturedReplayPatrolPrimaryContinuationBurst(frames):
			continuationFrames = append([]capturedBAPFrame(nil), frames...)
		}
		if len(phaseFrames) != 0 && len(continuationFrames) != 0 {
			break
		}
	}
	if len(phaseFrames) == 0 || len(continuationFrames) == 0 {
		t.Fatalf("Mars phase fixtures missing: state=%d continuation=%d", len(phaseFrames), len(continuationFrames))
	}

	projectedContinuation := session.rewriteCapturedServerFramesForClient(continuationFrames, 0x08, nil, nil)
	for i := range projectedContinuation {
		if payload, rewritten := session.rewriteReplayPatrolActivityStateCarrier(projectedContinuation[i].payload, ReplayActivityAuthorityOverridePatrolDeltasPrimaryLocalStatusControl); rewritten {
			projectedContinuation[i].payload = payload
		}
	}
	session.notePatrolPrimaryContinuationFrames(projectedContinuation)
	if !session.patrolPrimaryContinuationSent {
		t.Fatal("projected normal-timeline continuation was not recognized")
	}
	if session.delayPatrolActivityStatePhaseTo25(0x08, 0x15, phaseRequest, phaseFrames) {
		t.Fatal("activity state was delayed after its continuation heartbeat had already passed")
	}
	if len(session.pendingPatrolActivityStateFrames) != 0 {
		t.Fatal("activity state was parked after its continuation heartbeat had already passed")
	}
}

func TestPatrolPrimaryPost30PollStatusesReplaceMarsPollSlots(t *testing.T) {
	replay, err := loadCaptureReplay("captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl")
	if err != nil {
		t.Fatalf("load patrol capture: %v", err)
	}
	carriers, ok := capturedReplayPatrolPrimaryPost30PollStatusCarriers(replay)
	if !ok || len(carriers) != 2 {
		t.Fatalf("primary Deltas poll carriers: ok=%v count=%d", ok, len(carriers))
	}
	for i, carrier := range carriers {
		if capturedSelectedAccountRequestKind(carrier.request) != 0x0f || len(carrier.frames) == 0 {
			t.Fatalf("carrier %d has invalid request or empty response", i)
		}
		found22 := false
		for _, frame := range carrier.frames {
			if body, bodyOK := capturedSelectedAccountResponseBody(frame.payload, 0x05); bodyOK && len(body) == 22 {
				found22 = true
			}
		}
		if !found22 {
			t.Fatalf("carrier %d lacks the 22-byte Deltas status", i)
		}
	}

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountDelayPatrolActivityStatePhaseTo25: true,
	})
	if !session.selectConnectionByIndex(20) {
		t.Fatal("Mars activity connection 20 not found")
	}
	for i, frame := range session.conn.events {
		if frame.direction == "client_to_server" && frame.id == 0x08 && capturedSelectedAccountRequestKind(frame.payload) == 0x30 {
			_, end := capturedImmediateServerFrames(session.conn, i+1)
			session.eventIndex = end
			session.syncServerIndexToEventIndex(end)
			session.selectedAccountPromoted30 = true
			session.patrolPrimarySaw30 = true
			break
		}
	}
	for i, carrier := range carriers {
		frames, replayed := session.replayPatrolPrimaryPost30PollStatusFrames(carrier.request)
		if !replayed || len(frames) == 0 {
			t.Fatalf("Deltas poll status %d was not replayed", i)
		}
		found22 := false
		for _, frame := range frames {
			if body, bodyOK := capturedSelectedAccountResponseBody(frame.payload, 0x05); bodyOK && len(body) == 22 {
				found22 = true
			}
		}
		if !found22 {
			t.Fatalf("replayed poll status %d lacks the Deltas body", i)
		}
	}
	if session.patrolPrimaryPost30PollStatusIndex != 2 {
		t.Fatalf("poll status index=%d, want 2", session.patrolPrimaryPost30PollStatusIndex)
	}
}

func TestPatrolPrimaryLocalStatusControlPreservesMarsPollAndReleasesMembership(t *testing.T) {
	if !IsKnownReplayActivityAuthorityOverride(ReplayActivityAuthorityOverridePatrolDeltasPrimaryLocalStatusControl) {
		t.Fatal("primary Deltas local-status control is not a known override")
	}
	if !replayActivityAuthorityDelaysPatrolPrimaryStatePhase(ReplayActivityAuthorityOverridePatrolDeltasPrimaryLocalStatusControl) {
		t.Fatal("local-status control did not retain the primary Deltas state-phase bridge")
	}
	if !replayActivityAuthorityPreservesPatrolPrimaryLocalPost30Status(ReplayActivityAuthorityOverridePatrolDeltasPrimaryLocalStatusControl) {
		t.Fatal("local-status control did not enable the Mars post-0x30 status cadence")
	}

	replay, err := loadCaptureReplay("captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl")
	if err != nil {
		t.Fatalf("load patrol capture: %v", err)
	}
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountDelayPatrolActivityStatePhaseTo25: true,
		SelectedAccountPreservePatrolPrimaryLocalPost30:  true,
	})
	if !session.selectConnectionByIndex(20) {
		t.Fatal("Mars activity connection 20 not found")
	}
	statusCarriers, ok := capturedReplayPatrolPrimaryPost30PollStatusCarriers(replay)
	if !ok || len(statusCarriers) == 0 {
		t.Fatal("primary Deltas poll carrier not found")
	}
	session.patrolPrimarySaw30 = true
	if frames, replayed := session.replayPatrolPrimaryPost30PollStatusFrames(statusCarriers[0].request); replayed || len(frames) != 0 {
		t.Fatal("local-status control substituted a Deltas post-0x30 status")
	}
	if session.patrolPrimaryPost30PollStatusIndex != 0 {
		t.Fatalf("local-status control advanced Deltas status index to %d", session.patrolPrimaryPost30PollStatusIndex)
	}

	membershipCarrier, ok := capturedReplayPatrolPrimaryLocalMembershipCarrier(session.conn)
	if !ok {
		t.Fatal("Mars local-host membership carrier not found")
	}
	session.patrolPrimaryContinuationSent = true
	frames, replayed := session.replayPatrolPrimaryLocalMembershipFrames(membershipCarrier.request)
	if !replayed || len(frames) != 3 {
		t.Fatalf("local-status membership replay: replayed=%v frame_count=%d", replayed, len(frames))
	}
}

func TestPatrolPrimaryLocalMembershipCarrierFindsMarsHostBurst(t *testing.T) {
	replay, err := loadCaptureReplay("captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl")
	if err != nil {
		t.Fatalf("load patrol capture: %v", err)
	}
	session := replay.newSession()
	if !session.selectConnectionByIndex(20) {
		t.Fatal("Mars activity connection 20 not found")
	}
	carrier, ok := capturedReplayPatrolPrimaryLocalMembershipCarrier(session.conn)
	if !ok {
		t.Fatal("primary Mars local-host membership carrier not found")
	}
	if kind := capturedSelectedAccountRequestKind(carrier.request); kind != 0x15 {
		t.Fatalf("carrier request kind=%#x, want 0x15", kind)
	}
	if bodyLen, bodyOK := capturedSelectedAccountRequestDeclaredBodyLen(carrier.request); !bodyOK || bodyLen != 13 {
		t.Fatalf("carrier request body: ok=%v len=%d, want 13", bodyOK, bodyLen)
	}
	if len(carrier.frames) != 3 {
		t.Fatalf("carrier frame count=%d, want 3", len(carrier.frames))
	}
	membership, membershipOK := capturedSelectedAccountResponseBody(carrier.frames[0].payload, 0x0b)
	global, globalOK := capturedSelectedAccountResponseBody(carrier.frames[1].payload, 0x01)
	marker, markerOK := capturedSelectedAccountResponseBody(carrier.frames[2].payload, 0x02)
	if !membershipOK || len(membership) != 1704 || !globalOK || !isCapturedReplayMarsExclusionGlobalActivityState(global) || !markerOK || len(marker) != 5 {
		t.Fatalf("carrier shapes: membership_ok=%v membership_len=%d global_ok=%v global_len=%d marker_ok=%v marker_len=%d", membershipOK, len(membership), globalOK, len(global), markerOK, len(marker))
	}
}

func TestPatrolPrimaryContinuationMovesFromHeartbeatToAuthoritativeData(t *testing.T) {
	replay, err := loadCaptureReplay("captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl")
	if err != nil {
		t.Fatalf("load patrol capture: %v", err)
	}
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountDelayPatrolActivityStatePhaseTo25: true,
	})
	if !session.selectConnectionByIndex(20) {
		t.Fatal("Mars activity connection 20 not found")
	}
	var live15 []byte
	for i, frame := range session.conn.events {
		if frame.direction != "client_to_server" || frame.id != 0x08 || capturedSelectedAccountRequestKind(frame.payload) != 0x15 {
			continue
		}
		frames, end := capturedImmediateServerFrames(session.conn, i+1)
		if !capturedPatrolActivityStatePhaseBurst(frames) {
			continue
		}
		live15 = append([]byte(nil), frame.payload...)
		session.eventIndex = end
		session.syncServerIndexToEventIndex(end)
		break
	}
	if len(live15) == 0 {
		t.Fatal("Mars primary state phase not found")
	}
	frames, ok := session.replayPatrolPrimaryContinuationFrames(live15)
	if !ok || !capturedReplayPatrolPrimaryContinuationBurst(frames) {
		t.Fatal("parked Mars heartbeat continuation was not released to live 0x15")
	}
	if !session.patrolPrimaryContinuationSent {
		t.Fatal("continuation was not marked one-shot")
	}
	if frames, ok := session.replayPatrolPrimaryContinuationFrames(live15); ok || len(frames) != 0 {
		t.Fatal("primary continuation replayed more than once")
	}
}

func TestPatrolPrimaryContinuationOnLive30MarksTransition(t *testing.T) {
	replay, err := loadCaptureReplay("captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl")
	if err != nil {
		t.Fatalf("load patrol capture: %v", err)
	}
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountDelayPatrolActivityStatePhaseTo25: true,
	})
	if !session.selectConnectionByIndex(20) {
		t.Fatal("Mars activity connection 20 not found")
	}

	for i, frame := range session.conn.events {
		if frame.direction != "client_to_server" || frame.id != 0x08 || capturedSelectedAccountRequestKind(frame.payload) != 0x15 {
			continue
		}
		frames, end := capturedImmediateServerFrames(session.conn, i+1)
		if !capturedPatrolActivityStatePhaseBurst(frames) {
			continue
		}
		session.eventIndex = end
		session.syncServerIndexToEventIndex(end)
		break
	}
	live30 := selectedAccountRequestPayloadForTest(0x30, []byte{0, 0, 0, 0}, []byte{0x80, 0, 0, 0})
	frames, ok := session.replayPatrolPrimaryContinuationFrames(live30)
	if !ok || !capturedReplayPatrolPrimaryContinuationBurst(frames) {
		t.Fatal("Mars continuation was not released to live 0x30")
	}
	if !session.selectedAccountPromoted30 || !session.patrolPrimarySaw30 {
		t.Fatalf("live 0x30 transition not recorded: promoted=%v saw30=%v", session.selectedAccountPromoted30, session.patrolPrimarySaw30)
	}
	for i := session.eventIndex; i < len(session.conn.events); i++ {
		next := session.conn.events[i]
		if next.direction != "client_to_server" {
			continue
		}
		if kind := capturedSelectedAccountRequestKind(next.payload); kind != 0x0f {
			t.Fatalf("cursor remained before captured post-0x30 polls: next kind=%#x", kind)
		}
		return
	}
	t.Fatal("no captured post-0x30 poll remains")
}

func TestPatrolPrimaryEarlyHeartbeatKeepsContinuationForLive30(t *testing.T) {
	replay, err := loadCaptureReplay("captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl")
	if err != nil {
		t.Fatalf("load patrol capture: %v", err)
	}
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountDelayPatrolActivityStatePhaseTo25: true,
	})
	if !session.selectConnectionByIndex(20) {
		t.Fatal("Mars activity connection 20 not found")
	}

	var phaseIndex, phaseEnd int
	var heartbeat []byte
	phaseIndex = -1
	for i, frame := range session.conn.events {
		if frame.direction != "client_to_server" || frame.id != 0x08 || capturedSelectedAccountRequestKind(frame.payload) != 0x15 {
			continue
		}
		frames, end := capturedImmediateServerFrames(session.conn, i+1)
		if !capturedPatrolActivityStatePhaseBurst(frames) {
			continue
		}
		phaseIndex, phaseEnd = i, end
		for j := end; j < len(session.conn.events); j++ {
			next := session.conn.events[j]
			if next.direction == "client_to_server" && next.id == 0x08 && capturedSelectedAccountRequestKind(next.payload) == 0x25 {
				heartbeat = append([]byte(nil), next.payload...)
				break
			}
		}
		break
	}
	if phaseIndex < 0 || len(heartbeat) == 0 {
		t.Fatal("Mars primary state/heartbeat fixtures not found")
	}
	session.eventIndex = phaseIndex
	session.syncServerIndexToEventIndex(phaseIndex)
	frames, ok := session.replayPatrolPrimaryStateAtEarlyHeartbeat(heartbeat)
	if !ok || !capturedPatrolActivityStatePhaseBurst(frames) {
		t.Fatal("early heartbeat did not receive the primary state")
	}
	if session.eventIndex != phaseEnd || !session.selectedAccountRespondedLarge15 || session.patrolPrimaryContinuationSent {
		t.Fatalf("early heartbeat state: event=%d want=%d responded=%v continuation=%v", session.eventIndex, phaseEnd, session.selectedAccountRespondedLarge15, session.patrolPrimaryContinuationSent)
	}

	compact15 := selectedAccountRequestPayloadForTest(0x15, make([]byte, 163), []byte{0, 0, 0, 0})
	short15 := selectedAccountRequestPayloadForTest(0x15, make([]byte, 10), []byte{0, 0, 0, 0})
	if !session.consumePatrolPrimaryPreContinuation15(compact15) || !session.consumePatrolPrimaryPreContinuation15(short15) {
		t.Fatal("pre-continuation authority rows were not consumed")
	}
	live30 := selectedAccountRequestPayloadForTest(0x30, []byte{0, 0, 0, 0}, []byte{0x80, 0, 0, 0})
	frames, ok = session.replayPatrolPrimaryContinuationFrames(live30)
	if !ok || !capturedReplayPatrolPrimaryContinuationBurst(frames) || !session.patrolPrimaryContinuationSent {
		t.Fatal("continuation was not retained for live 0x30")
	}
}

func TestPatrolPrimaryLocalMembershipReleasesAtLiveMemberRow(t *testing.T) {
	replay, err := loadCaptureReplay("captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl")
	if err != nil {
		t.Fatalf("load patrol capture: %v", err)
	}
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountDelayPatrolActivityStatePhaseTo25: true,
	})
	if !session.selectConnectionByIndex(20) {
		t.Fatal("Mars activity connection 20 not found")
	}
	carrier, ok := capturedReplayPatrolPrimaryLocalMembershipCarrier(session.conn)
	if !ok {
		t.Fatal("Mars local-host membership carrier not found")
	}
	session.patrolPrimaryContinuationSent = true
	session.patrolPrimaryPost30PollStatusIndex = 2
	frames, replayed := session.replayPatrolPrimaryLocalMembershipFrames(carrier.request)
	if !replayed || len(frames) != 3 {
		t.Fatalf("membership replay: replayed=%v frame_count=%d", replayed, len(frames))
	}
	membership, membershipOK := capturedSelectedAccountResponseBody(frames[0].payload, 0x0b)
	if !membershipOK || len(membership) != 1704 {
		t.Fatalf("membership body: ok=%v len=%d, want 1704", membershipOK, len(membership))
	}
	if !session.patrolPrimaryMembershipSent || session.eventIndex != carrier.end {
		t.Fatalf("membership state: sent=%v event_index=%d want=%d", session.patrolPrimaryMembershipSent, session.eventIndex, carrier.end)
	}
	if frames, replayed := session.replayPatrolPrimaryLocalMembershipFrames(carrier.request); replayed || len(frames) != 0 {
		t.Fatal("primary local-host membership replayed more than once")
	}
}

func TestPatrolCombinedLocalMembershipReleasesSameHostBurst(t *testing.T) {
	mode := ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisFinalEventCombinedMembership
	if !IsKnownReplayActivityAuthorityOverride(mode) ||
		!replayActivityAuthorityUsesPatrolPrimaryStateFamily(mode) ||
		!replayActivityAuthorityProjectsPatrolPlainsMembership(mode) ||
		!replayActivityAuthorityProjectsPatrolPlainsMembershipLoadEvent(mode) ||
		!replayActivityAuthorityAllowsPatrolMembershipEvent24SequenceAdvance(mode) ||
		!replayActivityAuthorityAdaptsPatrolPostMembershipSplitUpdate(mode) ||
		!replayActivityAuthorityProjectsPatrolOasisFinalLoadEvent(mode) ||
		!replayActivityAuthorityGatesPatrolOasisGlobalsOnFinalLoadEvent(mode) ||
		!replayActivityAuthorityAllowsPatrolCombinedLocalMembership(mode) {
		t.Fatal("combined-membership mode does not preserve the final-event topology")
	}
	server := &Server{ReplayActivityAuthorityOverride: mode}
	options := server.captureReplaySessionOptions(true)
	if !options.SelectedAccountAllowPatrolCombinedLocalMembership {
		t.Fatal("activity replay did not enable the combined membership adapter")
	}
	if server.captureReplaySessionOptions(false).SelectedAccountAllowPatrolCombinedLocalMembership {
		t.Fatal("main replay unexpectedly enabled the combined membership adapter")
	}
	controlServer := &Server{ReplayActivityAuthorityOverride: ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisFinalEvent}
	if controlServer.captureReplaySessionOptions(true).SelectedAccountAllowPatrolCombinedLocalMembership {
		t.Fatal("Run435 mode was retroactively widened")
	}

	replay, err := loadCaptureReplay("captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl")
	if err != nil {
		t.Fatalf("load patrol capture: %v", err)
	}
	carrierSession := replay.newSession()
	if !carrierSession.selectConnectionByIndex(20) {
		t.Fatal("Mars activity connection 20 not found")
	}
	carrier, ok := capturedReplayPatrolPrimaryLocalMembershipCarrier(carrierSession.conn)
	if !ok {
		t.Fatal("Mars local-host membership carrier not found")
	}

	// Run424 and Run435 carried the same bit-packed shape with a varying
	// two-byte activity-local fragment at body[18:20]. Both must match, while a
	// later unrelated 24-byte update from Run435 must not.
	bodies := [][]byte{
		{0x00, 0x00, 0x00, 0x00, 0xa8, 0x93, 0x02, 0x39, 0x3b, 0x8b, 0x00, 0x00, 0x00, 0x90, 0xa4, 0x05, 0x6a, 0x01, 0x24, 0xa0, 0x47, 0x27, 0x71, 0x60},
		{0x00, 0x00, 0x00, 0x00, 0xa8, 0x93, 0x02, 0x39, 0x3b, 0x8b, 0x00, 0x00, 0x00, 0x90, 0xa4, 0x05, 0x6a, 0x01, 0x12, 0x60, 0x47, 0x27, 0x71, 0x60},
	}
	for i, body := range bodies {
		payload := selectedAccountRequestPayloadForTest(0x15, body, []byte{0, 0, 0, 0})
		if !livePatrolPrimaryCombinedLocalMembership(payload) {
			t.Fatalf("observed combined membership variant %d did not match", i)
		}
		session := replay.newSessionWithOptions(options)
		if !session.selectConnectionByIndex(20) {
			t.Fatal("Mars activity connection 20 not found")
		}
		session.patrolPrimaryContinuationSent = true
		session.patrolPrimaryPost30PollStatusIndex = 2
		frames, replayed := session.replayPatrolPrimaryLocalMembershipFrames(payload)
		if !replayed || len(frames) != 3 {
			t.Fatalf("variant %d combined membership replay: replayed=%v frame_count=%d", i, replayed, len(frames))
		}
		membership, membershipOK := capturedSelectedAccountResponseBody(frames[0].payload, 0x0b)
		global, globalOK := capturedSelectedAccountResponseBody(frames[1].payload, 0x01)
		marker, markerOK := capturedSelectedAccountResponseBody(frames[2].payload, 0x02)
		if !membershipOK || len(membership) != 1704 || !globalOK || !isCapturedReplayMarsExclusionGlobalActivityState(global) || !markerOK || len(marker) != 5 {
			t.Fatalf("variant %d response shapes: membership=%v/%d global=%v marker=%v/%d", i, membershipOK, len(membership), globalOK, markerOK, len(marker))
		}
		if !session.patrolPrimaryMembershipSent || session.eventIndex != carrier.end {
			t.Fatalf("variant %d session state: sent=%v event=%d want=%d", i, session.patrolPrimaryMembershipSent, session.eventIndex, carrier.end)
		}
	}

	unrelated := selectedAccountRequestPayloadForTest(0x15, []byte{
		0x00, 0x00, 0x00, 0x00, 0xb1, 0x26, 0x04, 0x72, 0x77, 0x16, 0x00, 0x00,
		0x01, 0x21, 0x44, 0x09, 0x6b, 0x01, 0x12, 0x60, 0x47, 0x27, 0x71, 0x60,
	}, []byte{0, 0, 0, 0})
	if livePatrolPrimaryCombinedLocalMembership(unrelated) {
		t.Fatal("later unrelated 24-byte update matched the membership adapter")
	}

	var marsGlobal []byte
	var finalEvent capturedBAPFrame
	for _, frame := range carrierSession.conn.serverFrames {
		if body, ok := capturedSelectedAccountResponseBody(frame.payload, 0x01); ok && isCapturedReplayMarsExclusionGlobalActivityState(body) && len(marsGlobal) == 0 {
			marsGlobal = frame.payload
		}
		if body, ok := capturedSelectedAccountResponseBody(frame.payload, 0x0b); ok && len(body) == 1713 && len(replayTestBitPatternOffsetsN(body, patrolReplayMarsMembershipLoadEventBits[:], patrolReplayMembershipLoadEventBitCount)) == 1 {
			finalEvent = frame
		}
	}
	if len(marsGlobal) == 0 || len(finalEvent.payload) == 0 {
		t.Fatal("missing final-event gate fixtures")
	}
	eventSession := replay.newSessionWithOptions(options)
	if !eventSession.selectConnectionByIndex(20) {
		t.Fatal("Mars activity connection 20 not found")
	}
	eventSession.patrolPrimaryPostMembershipSent = true
	earlyGlobal, earlyRewritten := eventSession.rewriteReplayPatrolActivityStateCarrier(marsGlobal, mode)
	if !earlyRewritten {
		t.Fatal("combined mode pre-event global rewrite failed")
	}
	earlyBody, _ := capturedSelectedAccountResponseBody(earlyGlobal, 0x01)
	if got := readMSBUintBits(earlyBody, patrolReplayGlobalActivityInsertionPointBit, 10); got != patrolReplayPlainsOasisBootstrapSliceOrdinal+1 {
		t.Fatalf("combined mode pre-event global ordinal=%#x, want bootstrap", got)
	}
	projectedEvent, eventRewritten := server.rewriteCaptureReplaySelectedAccountPayloads(&bapConnState{replay: eventSession}, finalEvent, finalEvent.payload)
	if !eventRewritten || !eventSession.patrolOasisLocalEventSent {
		t.Fatalf("combined mode final event gate failed: rewritten=%v gate=%v", eventRewritten, eventSession.patrolOasisLocalEventSent)
	}
	projectedEventBody, _ := capturedSelectedAccountResponseBody(projectedEvent, 0x0b)
	eventBit, _ := patrolReplayMembershipLoadEventBitOffset(len(projectedEventBody))
	if got := readMSBUintBits(projectedEventBody, eventBit+11, 10); got != patrolReplayPlainsOasisInsertionPoint+1 {
		t.Fatalf("combined mode final event ordinal=%#x, want local Oasis", got)
	}
	lateGlobal, lateRewritten := eventSession.rewriteReplayPatrolActivityStateCarrier(marsGlobal, mode)
	if !lateRewritten {
		t.Fatal("combined mode post-event global rewrite failed")
	}
	lateBody, _ := capturedSelectedAccountResponseBody(lateGlobal, 0x01)
	if got := readMSBUintBits(lateBody, patrolReplayGlobalActivityInsertionPointBit, 10); got != patrolReplayPlainsOasisInsertionPoint+1 {
		t.Fatalf("combined mode post-event global ordinal=%#x, want local Oasis", got)
	}
}

func TestPatrolOasisPreCopyEventProjectsOnlyThirdAndFinalCarriers(t *testing.T) {
	mode := ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisPreCopyEventCombinedMembership
	if !IsKnownReplayActivityAuthorityOverride(mode) ||
		!replayActivityAuthorityUsesPatrolPrimaryStateFamily(mode) ||
		!replayActivityAuthorityProjectsPatrolPlainsMembership(mode) ||
		!replayActivityAuthorityProjectsPatrolPlainsMembershipLoadEvent(mode) ||
		!replayActivityAuthorityAllowsPatrolMembershipEvent24SequenceAdvance(mode) ||
		!replayActivityAuthorityAdaptsPatrolPostMembershipSplitUpdate(mode) ||
		!replayActivityAuthorityProjectsPatrolOasisFinalLoadEvent(mode) ||
		!replayActivityAuthorityProjectsPatrolOasisPreCopyLoadEvent(mode) ||
		!replayActivityAuthorityGatesPatrolOasisGlobalsOnFinalLoadEvent(mode) ||
		!replayActivityAuthorityAllowsPatrolCombinedLocalMembership(mode) {
		t.Fatal("pre-copy-event mode does not preserve the combined final-event topology")
	}
	server := &Server{ReplayActivityAuthorityOverride: mode}
	if !server.captureReplaySessionOptions(true).SelectedAccountAllowPatrolCombinedLocalMembership {
		t.Fatal("pre-copy-event mode did not enable the combined membership adapter")
	}

	replay, err := loadCaptureReplay("captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl")
	if err != nil {
		t.Fatalf("load patrol capture: %v", err)
	}
	session := replay.newSession()
	if !session.selectConnectionByIndex(20) {
		t.Fatal("Mars activity connection 20 not found")
	}
	events := make(map[int]capturedBAPFrame)
	var marsGlobal []byte
	for _, frame := range session.conn.serverFrames {
		if body, ok := capturedSelectedAccountResponseBody(frame.payload, 0x01); ok && isCapturedReplayMarsExclusionGlobalActivityState(body) && len(marsGlobal) == 0 {
			marsGlobal = frame.payload
		}
		body, ok := capturedSelectedAccountResponseBody(frame.payload, 0x0b)
		if !ok || len(replayTestBitPatternOffsetsN(body, patrolReplayMarsMembershipLoadEventBits[:], patrolReplayMembershipLoadEventBitCount)) != 1 {
			continue
		}
		events[len(body)] = frame
	}
	if len(marsGlobal) == 0 || len(events) != 4 {
		t.Fatalf("missing fixtures: global=%d event_shapes=%d", len(marsGlobal), len(events))
	}

	for _, bodyLen := range []int{7297, 1704, 1680, 1713} {
		frame := events[bodyLen]
		original := append([]byte(nil), frame.payload...)
		out, count, bitOffset := rewriteReplayPatrolPlainsMembershipLoadEvent(frame.payload, mode)
		if count != 1 || !bytes.Equal(frame.payload, original) {
			t.Fatalf("body_len=%d rewrite_count=%d input_mutated=%v", bodyLen, count, !bytes.Equal(frame.payload, original))
		}
		body, _ := capturedSelectedAccountResponseBody(out, 0x0b)
		wantBits := patrolReplayPlainsMembershipLoadEventBits[:]
		if bodyLen == 1680 || bodyLen == 1713 {
			wantBits = patrolReplayOasisMembershipLoadEventBits[:]
		}
		if !bitRangeEqual(body, bitOffset, wantBits, patrolReplayMembershipLoadEventBitCount) {
			t.Fatalf("body_len=%d did not receive the expected event tuple", bodyLen)
		}
		want := append([]byte(nil), original...)
		wantBody, _ := capturedSelectedAccountResponseBody(want, 0x0b)
		writeBits(wantBody, bitOffset, wantBits, patrolReplayMembershipLoadEventBitCount)
		if !bytes.Equal(out, want) {
			t.Fatalf("body_len=%d changed bits outside the exact event tuple", bodyLen)
		}
	}

	controlMode := ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisFinalEventCombinedMembership
	controlOut, count, bitOffset := rewriteReplayPatrolPlainsMembershipLoadEvent(events[1680].payload, controlMode)
	if count != 1 {
		t.Fatalf("control 1680 rewrite count=%d, want 1", count)
	}
	controlBody, _ := capturedSelectedAccountResponseBody(controlOut, 0x0b)
	if !bitRangeEqual(controlBody, bitOffset, patrolReplayPlainsMembershipLoadEventBits[:], patrolReplayMembershipLoadEventBitCount) {
		t.Fatal("Run436 control mode was widened to the local pre-copy event")
	}

	gateSession := replay.newSession()
	if !gateSession.selectConnectionByIndex(20) {
		t.Fatal("Mars activity connection 20 not found for global gate")
	}
	gateState := &bapConnState{replay: gateSession}
	if _, rewritten := server.rewriteCaptureReplaySelectedAccountPayloads(gateState, events[1680], events[1680].payload); !rewritten {
		t.Fatal("integrated 1680-byte event rewrite failed")
	}
	if gateSession.patrolOasisLocalEventSent {
		t.Fatal("1680-byte pre-copy event armed the final-event global gate early")
	}
	preFinal, rewritten := gateSession.rewriteReplayPatrolActivityStateCarrier(marsGlobal, mode)
	if !rewritten {
		t.Fatal("pre-final global rewrite failed")
	}
	preFinalBody, _ := capturedSelectedAccountResponseBody(preFinal, 0x01)
	if got := readMSBUintBits(preFinalBody, patrolReplayGlobalActivityInsertionPointBit, 10); got != patrolReplayPlainsOasisBootstrapSliceOrdinal+1 {
		t.Fatalf("pre-final global ordinal=%#x, want bootstrap", got)
	}
	if _, rewritten := server.rewriteCaptureReplaySelectedAccountPayloads(gateState, events[1713], events[1713].payload); !rewritten {
		t.Fatal("integrated 1713-byte event rewrite failed")
	}
	if !gateSession.patrolOasisLocalEventSent {
		t.Fatal("1713-byte event did not arm the final-event global gate")
	}
	postFinal, rewritten := gateSession.rewriteReplayPatrolActivityStateCarrier(marsGlobal, mode)
	if !rewritten {
		t.Fatal("post-final global rewrite failed")
	}
	postFinalBody, _ := capturedSelectedAccountResponseBody(postFinal, 0x01)
	if got := readMSBUintBits(postFinalBody, patrolReplayGlobalActivityInsertionPointBit, 10); got != patrolReplayPlainsOasisInsertionPoint+1 {
		t.Fatalf("post-final global ordinal=%#x, want local Oasis", got)
	}
}

func TestPatrolOasisHostMembershipEventProjectsLastThreeCarriers(t *testing.T) {
	mode := ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisHostMembershipEventCombinedMembership
	if !IsKnownReplayActivityAuthorityOverride(mode) ||
		!replayActivityAuthorityUsesPatrolPrimaryStateFamily(mode) ||
		!replayActivityAuthorityProjectsPatrolPlainsMembership(mode) ||
		!replayActivityAuthorityProjectsPatrolPlainsMembershipLoadEvent(mode) ||
		!replayActivityAuthorityAllowsPatrolMembershipEvent24SequenceAdvance(mode) ||
		!replayActivityAuthorityAdaptsPatrolPostMembershipSplitUpdate(mode) ||
		!replayActivityAuthorityProjectsPatrolOasisFinalLoadEvent(mode) ||
		!replayActivityAuthorityProjectsPatrolOasisPreCopyLoadEvent(mode) ||
		!replayActivityAuthorityProjectsPatrolOasisHostMembershipLoadEvent(mode) ||
		!replayActivityAuthorityGatesPatrolOasisGlobalsOnFinalLoadEvent(mode) ||
		!replayActivityAuthorityAllowsPatrolCombinedLocalMembership(mode) {
		t.Fatal("host-membership-event mode does not preserve the combined final-event topology")
	}
	server := &Server{ReplayActivityAuthorityOverride: mode}
	if !server.captureReplaySessionOptions(true).SelectedAccountAllowPatrolCombinedLocalMembership {
		t.Fatal("host-membership-event mode did not enable the combined membership adapter")
	}

	replay, err := loadCaptureReplay("captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl")
	if err != nil {
		t.Fatalf("load patrol capture: %v", err)
	}
	session := replay.newSession()
	if !session.selectConnectionByIndex(20) {
		t.Fatal("Mars activity connection 20 not found")
	}
	events := make(map[int]capturedBAPFrame)
	var marsGlobal []byte
	for _, frame := range session.conn.serverFrames {
		if body, ok := capturedSelectedAccountResponseBody(frame.payload, 0x01); ok && isCapturedReplayMarsExclusionGlobalActivityState(body) && len(marsGlobal) == 0 {
			marsGlobal = frame.payload
		}
		body, ok := capturedSelectedAccountResponseBody(frame.payload, 0x0b)
		if ok && len(replayTestBitPatternOffsetsN(body, patrolReplayMarsMembershipLoadEventBits[:], patrolReplayMembershipLoadEventBitCount)) == 1 {
			events[len(body)] = frame
		}
	}
	if len(marsGlobal) == 0 || len(events) != 4 {
		t.Fatalf("missing fixtures: global=%d event_shapes=%d", len(marsGlobal), len(events))
	}

	for _, bodyLen := range []int{7297, 1704, 1680, 1713} {
		frame := events[bodyLen]
		original := append([]byte(nil), frame.payload...)
		out, count, bitOffset := rewriteReplayPatrolPlainsMembershipLoadEvent(frame.payload, mode)
		if count != 1 || !bytes.Equal(frame.payload, original) {
			t.Fatalf("body_len=%d rewrite_count=%d input_mutated=%v", bodyLen, count, !bytes.Equal(frame.payload, original))
		}
		wantBits := patrolReplayOasisMembershipLoadEventBits[:]
		if bodyLen == 7297 {
			wantBits = patrolReplayPlainsMembershipLoadEventBits[:]
		}
		body, _ := capturedSelectedAccountResponseBody(out, 0x0b)
		if !bitRangeEqual(body, bitOffset, wantBits, patrolReplayMembershipLoadEventBitCount) {
			t.Fatalf("body_len=%d did not receive the expected event tuple", bodyLen)
		}
		want := append([]byte(nil), original...)
		wantBody, _ := capturedSelectedAccountResponseBody(want, 0x0b)
		writeBits(wantBody, bitOffset, wantBits, patrolReplayMembershipLoadEventBitCount)
		if !bytes.Equal(out, want) {
			t.Fatalf("body_len=%d changed bits outside the exact event tuple", bodyLen)
		}
	}

	preCopyMode := ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisPreCopyEventCombinedMembership
	controlOut, count, bitOffset := rewriteReplayPatrolPlainsMembershipLoadEvent(events[1704].payload, preCopyMode)
	if count != 1 {
		t.Fatalf("Run437 control 1704 rewrite count=%d, want 1", count)
	}
	controlBody, _ := capturedSelectedAccountResponseBody(controlOut, 0x0b)
	if !bitRangeEqual(controlBody, bitOffset, patrolReplayPlainsMembershipLoadEventBits[:], patrolReplayMembershipLoadEventBitCount) {
		t.Fatal("Run437 control mode was widened to the local host-membership event")
	}

	gateSession := replay.newSession()
	if !gateSession.selectConnectionByIndex(20) {
		t.Fatal("Mars activity connection 20 not found for global gate")
	}
	gateState := &bapConnState{replay: gateSession}
	if _, rewritten := server.rewriteCaptureReplaySelectedAccountPayloads(gateState, events[1704], events[1704].payload); !rewritten {
		t.Fatal("integrated 1704-byte event rewrite failed")
	}
	if gateSession.patrolOasisLocalEventSent {
		t.Fatal("1704-byte host-membership event armed the final-event global gate early")
	}
	preFinal, rewritten := gateSession.rewriteReplayPatrolActivityStateCarrier(marsGlobal, mode)
	if !rewritten {
		t.Fatal("pre-final global rewrite failed")
	}
	preFinalBody, _ := capturedSelectedAccountResponseBody(preFinal, 0x01)
	if got := readMSBUintBits(preFinalBody, patrolReplayGlobalActivityInsertionPointBit, 10); got != patrolReplayPlainsOasisBootstrapSliceOrdinal+1 {
		t.Fatalf("pre-final global ordinal=%#x, want bootstrap", got)
	}
	if _, rewritten := server.rewriteCaptureReplaySelectedAccountPayloads(gateState, events[1713], events[1713].payload); !rewritten {
		t.Fatal("integrated 1713-byte event rewrite failed")
	}
	if !gateSession.patrolOasisLocalEventSent {
		t.Fatal("1713-byte event did not arm the final-event global gate")
	}
}

func TestPatrolOasisAllLocalEventsProjectsEveryCarrier(t *testing.T) {
	mode := ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisAllLocalEventsCombinedMembership
	if !IsKnownReplayActivityAuthorityOverride(mode) ||
		!replayActivityAuthorityUsesPatrolPrimaryStateFamily(mode) ||
		!replayActivityAuthorityProjectsPatrolPlainsMembership(mode) ||
		!replayActivityAuthorityProjectsPatrolPlainsMembershipLoadEvent(mode) ||
		!replayActivityAuthorityAllowsPatrolMembershipEvent24SequenceAdvance(mode) ||
		!replayActivityAuthorityAdaptsPatrolPostMembershipSplitUpdate(mode) ||
		!replayActivityAuthorityProjectsPatrolOasisFinalLoadEvent(mode) ||
		!replayActivityAuthorityProjectsPatrolOasisPreCopyLoadEvent(mode) ||
		!replayActivityAuthorityProjectsPatrolOasisHostMembershipLoadEvent(mode) ||
		!replayActivityAuthorityProjectsPatrolOasisInitialSnapshotLoadEvent(mode) ||
		!replayActivityAuthorityGatesPatrolOasisGlobalsOnFinalLoadEvent(mode) ||
		!replayActivityAuthorityAllowsPatrolCombinedLocalMembership(mode) {
		t.Fatal("all-local-events mode does not preserve the combined final-event topology")
	}
	server := &Server{ReplayActivityAuthorityOverride: mode}
	if !server.captureReplaySessionOptions(true).SelectedAccountAllowPatrolCombinedLocalMembership {
		t.Fatal("all-local-events mode did not enable the combined membership adapter")
	}

	replay, err := loadCaptureReplay("captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl")
	if err != nil {
		t.Fatalf("load patrol capture: %v", err)
	}
	session := replay.newSession()
	if !session.selectConnectionByIndex(20) {
		t.Fatal("Mars activity connection 20 not found")
	}
	events := make(map[int]capturedBAPFrame)
	var marsGlobal []byte
	for _, frame := range session.conn.serverFrames {
		if body, ok := capturedSelectedAccountResponseBody(frame.payload, 0x01); ok && isCapturedReplayMarsExclusionGlobalActivityState(body) && len(marsGlobal) == 0 {
			marsGlobal = frame.payload
		}
		body, ok := capturedSelectedAccountResponseBody(frame.payload, 0x0b)
		if ok && len(replayTestBitPatternOffsetsN(body, patrolReplayMarsMembershipLoadEventBits[:], patrolReplayMembershipLoadEventBitCount)) == 1 {
			events[len(body)] = frame
		}
	}
	if len(marsGlobal) == 0 || len(events) != 4 {
		t.Fatalf("missing fixtures: global=%d event_shapes=%d", len(marsGlobal), len(events))
	}

	for _, bodyLen := range []int{7297, 1704, 1680, 1713} {
		frame := events[bodyLen]
		original := append([]byte(nil), frame.payload...)
		out, count, bitOffset := rewriteReplayPatrolPlainsMembershipLoadEvent(frame.payload, mode)
		if count != 1 || !bytes.Equal(frame.payload, original) {
			t.Fatalf("body_len=%d rewrite_count=%d input_mutated=%v", bodyLen, count, !bytes.Equal(frame.payload, original))
		}
		body, _ := capturedSelectedAccountResponseBody(out, 0x0b)
		if !bitRangeEqual(body, bitOffset, patrolReplayOasisMembershipLoadEventBits[:], patrolReplayMembershipLoadEventBitCount) {
			t.Fatalf("body_len=%d did not receive the local event tuple", bodyLen)
		}
		want := append([]byte(nil), original...)
		wantBody, _ := capturedSelectedAccountResponseBody(want, 0x0b)
		writeBits(wantBody, bitOffset, patrolReplayOasisMembershipLoadEventBits[:], patrolReplayMembershipLoadEventBitCount)
		if !bytes.Equal(out, want) {
			t.Fatalf("body_len=%d changed bits outside the exact event tuple", bodyLen)
		}
	}

	hostMode := ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisHostMembershipEventCombinedMembership
	controlOut, count, bitOffset := rewriteReplayPatrolPlainsMembershipLoadEvent(events[7297].payload, hostMode)
	if count != 1 {
		t.Fatalf("Run438 control 7297 rewrite count=%d, want 1", count)
	}
	controlBody, _ := capturedSelectedAccountResponseBody(controlOut, 0x0b)
	if !bitRangeEqual(controlBody, bitOffset, patrolReplayPlainsMembershipLoadEventBits[:], patrolReplayMembershipLoadEventBitCount) {
		t.Fatal("Run438 control mode was widened to the local initial event")
	}

	gateSession := replay.newSession()
	if !gateSession.selectConnectionByIndex(20) {
		t.Fatal("Mars activity connection 20 not found for global gate")
	}
	gateState := &bapConnState{replay: gateSession}
	if _, rewritten := server.rewriteCaptureReplaySelectedAccountPayloads(gateState, events[7297], events[7297].payload); !rewritten {
		t.Fatal("integrated 7297-byte event rewrite failed")
	}
	if gateSession.patrolOasisLocalEventSent {
		t.Fatal("7297-byte initial event armed the final-event global gate early")
	}
	preFinal, rewritten := gateSession.rewriteReplayPatrolActivityStateCarrier(marsGlobal, mode)
	if !rewritten {
		t.Fatal("pre-final global rewrite failed")
	}
	preFinalBody, _ := capturedSelectedAccountResponseBody(preFinal, 0x01)
	if got := readMSBUintBits(preFinalBody, patrolReplayGlobalActivityInsertionPointBit, 10); got != patrolReplayPlainsOasisBootstrapSliceOrdinal+1 {
		t.Fatalf("pre-final global ordinal=%#x, want bootstrap", got)
	}
	if _, rewritten := server.rewriteCaptureReplaySelectedAccountPayloads(gateState, events[1713], events[1713].payload); !rewritten {
		t.Fatal("integrated 1713-byte event rewrite failed")
	}
	if !gateSession.patrolOasisLocalEventSent {
		t.Fatal("1713-byte event did not arm the final-event global gate")
	}
}

func TestPatrolPrimaryLocalPostMembershipCarrierFindsMarsHostBurst(t *testing.T) {
	replay, err := loadCaptureReplay("captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl")
	if err != nil {
		t.Fatalf("load patrol capture: %v", err)
	}
	session := replay.newSession()
	if !session.selectConnectionByIndex(20) {
		t.Fatal("Mars activity connection 20 not found")
	}
	carrier, ok := capturedReplayPatrolPrimaryLocalPostMembershipCarrier(session.conn)
	if !ok {
		t.Fatal("primary Mars local-host post-membership carrier not found")
	}
	if kind := capturedSelectedAccountRequestKind(carrier.request); kind != 0x15 {
		t.Fatalf("carrier request kind=%#x, want 0x15", kind)
	}
	if bodyLen, bodyOK := capturedSelectedAccountRequestDeclaredBodyLen(carrier.request); !bodyOK || bodyLen != 2 {
		t.Fatalf("carrier request body: ok=%v len=%d, want 2", bodyOK, bodyLen)
	}
	if len(carrier.frames) != 3 {
		t.Fatalf("carrier frame count=%d, want 3", len(carrier.frames))
	}
	membership, membershipOK := capturedSelectedAccountResponseBody(carrier.frames[0].payload, 0x0b)
	global, globalOK := capturedSelectedAccountResponseBody(carrier.frames[1].payload, 0x01)
	marker, markerOK := capturedSelectedAccountResponseBody(carrier.frames[2].payload, 0x02)
	if !membershipOK || len(membership) != 1680 || !globalOK || !isCapturedReplayMarsExclusionGlobalActivityState(global) || !markerOK || len(marker) != 5 {
		t.Fatalf("carrier shapes: membership_ok=%v membership_len=%d global_ok=%v global_len=%d marker_ok=%v marker_len=%d", membershipOK, len(membership), globalOK, len(global), markerOK, len(marker))
	}
}

func TestPatrolPrimaryLocalPostMembershipReleasesAtOrdinalFive(t *testing.T) {
	replay, err := loadCaptureReplay("captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl")
	if err != nil {
		t.Fatalf("load patrol capture: %v", err)
	}
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountDelayPatrolActivityStatePhaseTo25: true,
	})
	if !session.selectConnectionByIndex(20) {
		t.Fatal("Mars activity connection 20 not found")
	}
	carrier, ok := capturedReplayPatrolPrimaryLocalPostMembershipCarrier(session.conn)
	if !ok {
		t.Fatal("Mars local-host post-membership carrier not found")
	}
	session.patrolPrimaryMembershipSent = true
	live24 := selectedAccountRequestPayloadForTest(0x24, []byte{0, 0, 0, 0}, []byte{0, 0, 0, 5})
	frames, replayed := session.replayPatrolPrimaryLocalPostMembershipFrames(live24)
	if !replayed || len(frames) != 3 {
		t.Fatalf("post-membership replay: replayed=%v frame_count=%d", replayed, len(frames))
	}
	membership, membershipOK := capturedSelectedAccountResponseBody(frames[0].payload, 0x0b)
	if !membershipOK || len(membership) != 1680 {
		t.Fatalf("membership body: ok=%v len=%d, want 1680", membershipOK, len(membership))
	}
	if !session.patrolPrimaryPostMembershipSent || session.eventIndex != carrier.end {
		t.Fatalf("post-membership state: sent=%v event_index=%d want=%d", session.patrolPrimaryPostMembershipSent, session.eventIndex, carrier.end)
	}
	if frames, replayed := session.replayPatrolPrimaryLocalPostMembershipFrames(live24); replayed || len(frames) != 0 {
		t.Fatal("primary local-host post-membership replayed more than once")
	}
	live24Ordinal4 := selectedAccountRequestPayloadForTest(0x24, []byte{0, 0, 0, 0}, []byte{0, 0, 0, 4})
	session.patrolPrimaryPostMembershipSent = false
	if frames, replayed := session.replayPatrolPrimaryLocalPostMembershipFrames(live24Ordinal4); replayed || len(frames) != 0 {
		t.Fatal("primary local-host post-membership released at the wrong ordinal")
	}
}

func TestPatrolPrimaryLocalStatusPostMembershipUsesNativeShort15Boundary(t *testing.T) {
	replay, err := loadCaptureReplay("captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl")
	if err != nil {
		t.Fatalf("load patrol capture: %v", err)
	}
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountDelayPatrolActivityStatePhaseTo25: true,
		SelectedAccountPreservePatrolPrimaryLocalPost30:  true,
	})
	if !session.selectConnectionByIndex(20) {
		t.Fatal("Mars activity connection 20 not found")
	}
	carrier, ok := capturedReplayPatrolPrimaryLocalPostMembershipCarrier(session.conn)
	if !ok {
		t.Fatal("Mars local-host post-membership carrier not found")
	}
	session.patrolPrimaryMembershipSent = true
	live24 := selectedAccountRequestPayloadForTest(0x24, []byte{0, 0, 0, 0}, []byte{0, 0, 0, 5})
	if frames, replayed := session.replayPatrolPrimaryLocalPostMembershipFrames(live24); replayed || len(frames) != 0 {
		t.Fatal("local-status post-membership burst released at ordinal five")
	}
	frames, replayed := session.replayPatrolPrimaryLocalPostMembershipFrames(carrier.request)
	if !replayed || len(frames) != 3 {
		t.Fatalf("native short-15 post-membership replay: replayed=%v frame_count=%d", replayed, len(frames))
	}
	membership, membershipOK := capturedSelectedAccountResponseBody(frames[0].payload, 0x0b)
	if !membershipOK || len(membership) != 1680 || !session.patrolPrimaryPostMembershipSent {
		t.Fatalf("native short-15 membership: ok=%v len=%d sent=%v", membershipOK, len(membership), session.patrolPrimaryPostMembershipSent)
	}
	wrong15 := selectedAccountRequestPayloadForTest(0x15, []byte{0, 0}, []byte{0, 0, 0xa1, 0x80})
	session.patrolPrimaryPostMembershipSent = false
	if frames, replayed := session.replayPatrolPrimaryLocalPostMembershipFrames(wrong15); replayed || len(frames) != 0 {
		t.Fatal("local-status post-membership burst released to the wrong short-15 selector")
	}
}

func TestRewriteReplayActivityAuthorityPayloadCosmoAccessChangesOnlyIndexChoice(t *testing.T) {
	payload := mustDecodeReplayActivityAuthorityHex(t, replayPatrolDeltasAuthorityPayloadHex)
	out, rewritten := rewriteReplayActivityAuthorityPayload(payload, ReplayActivityAuthorityOverridePatrolPlainsOasisCosmoAccess)
	if !rewritten {
		t.Fatal("captured patrol authority row was not rewritten")
	}
	body, _ := capturedSelectedAccountResponseBody(out, 0x01)
	if !bitRangeEqual(body, patrolReplayActiveActivityIndexBit, encodeReplayBiasedI16(90), 16) {
		t.Fatal("Cosmodrome-access diagnostic did not preserve activity index 90")
	}
	if !bitRangeEqual(body, patrolReplayScenarioIdentifierBit, encodeReplayBiasedU8String("patrol_plains_com01", 40), 40*8) ||
		readMSBUintBits(body, patrolReplayGlobalActivityChecksumBit, 32) != uint64(patrolReplayPlainsAuxiliaryActivityChecksum) {
		t.Fatal("Cosmodrome-access diagnostic changed the requested scenario or auxiliary activity checksum")
	}
}

func TestRewriteReplayActivityAuthorityPayloadGeometryOnlyPreservesPatrolIdentityAndState(t *testing.T) {
	replay, err := loadCaptureReplay("captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	session := replay.newSession()
	if !session.selectConnectionByIndex(10) {
		t.Fatal("primary Cosmodrome patrol activity connection 10 not found")
	}
	var payload []byte
	for _, frame := range session.conn.serverFrames {
		body, ok := capturedSelectedAccountResponseBody(frame.payload, 0x01)
		if ok && isCapturedReplayPatrolDeltasFullGlobalActivityState(body) {
			payload = frame.payload
			break
		}
	}
	if len(payload) == 0 {
		t.Fatal("full patrol_deltas_com01 authority carrier not found")
	}
	sourceBody, _ := capturedSelectedAccountResponseBody(payload, 0x01)
	out, rewritten := rewriteReplayActivityAuthorityPayload(payload, ReplayActivityAuthorityOverridePatrolPlainsOasisGeometryOnly)
	if !rewritten {
		t.Fatal("geometry-only projection did not rewrite the primary patrol carrier")
	}
	body, ok := capturedSelectedAccountResponseBody(out, 0x01)
	if !ok || len(body) != len(sourceBody) {
		t.Fatalf("geometry-only body shape: ok=%v len=%d want=%d", ok, len(body), len(sourceBody))
	}
	if readMSBUintBits(body, patrolReplayGlobalActivityBubbleCountBit, 32) != 0x8000001d ||
		readMSBUintBits(body, patrolReplayGlobalActivityInsertionPointBit, 10) != patrolReplayPlainsOasisInsertionPoint+1 ||
		readMSBUintBits(body, patrolReplayGlobalActivitySpawnHashBit, 32) != uint64(patrolReplayPlainsOasisSpawnHash) ||
		readMSBUintBits(body, patrolReplayGlobalActivityChecksumBit, 32) != uint64(patrolReplayPlainsPrimaryActivityChecksum) {
		t.Fatal("geometry-only projection did not install the Plains spatial fields and primary checksum")
	}
	if !bitRangeEqual(body, patrolReplayPlainsOasisActivityDescriptorResolvedIndexBit, encodeReplayBiasedI16(patrolReplayDeltasActivityIndex), 16) ||
		!bitRangeEqual(body, patrolReplayPlainsOasisActiveActivityIndexBit, encodeReplayBiasedI16(patrolReplayDeltasActivityIndex), 16) ||
		!bitRangeEqual(body, patrolReplayPlainsOasisScenarioIdentifierBit, encodeReplayBiasedU8String("patrol_deltas_com01", 40), 40*8) {
		t.Fatal("geometry-only projection changed the captured patrol identity")
	}
	if got := readMSBUintBits(body, patrolReplayActivityVariableCountBit, 6); got != patrolReplayPlainsOasisVariableCount {
		t.Fatalf("geometry-only variable count = %d, want preserved %d", got, patrolReplayPlainsOasisVariableCount)
	}

	restored := append([]byte(nil), body...)
	writeMSBUintBits(restored, patrolReplayGlobalActivityBubbleCountBit, 32, readMSBUintBits(sourceBody, patrolReplayGlobalActivityBubbleCountBit, 32))
	for i := 0; i < 64; i++ {
		writeMSBUintBits(restored, patrolReplayGlobalActivityBubbleSelectorsBit+i*8, 8, readMSBUintBits(sourceBody, patrolReplayGlobalActivityBubbleSelectorsBit+i*8, 8))
	}
	writeMSBUintBits(restored, patrolReplayGlobalActivityInsertionPointBit, 10, readMSBUintBits(sourceBody, patrolReplayGlobalActivityInsertionPointBit, 10))
	writeMSBUintBits(restored, patrolReplayGlobalActivitySpawnHashBit, 32, readMSBUintBits(sourceBody, patrolReplayGlobalActivitySpawnHashBit, 32))
	writeMSBUintBits(restored, patrolReplayGlobalActivityChecksumBit, 32, readMSBUintBits(sourceBody, patrolReplayGlobalActivityChecksumBit, 32))
	if !bytes.Equal(restored, sourceBody) {
		t.Fatal("geometry-only projection changed data outside the spatial prefix")
	}
}

func TestRewriteReplayActivityAuthorityPayloadPreserveStateChangesOnlyGeometryAndScenario(t *testing.T) {
	replay, err := loadCaptureReplay("captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	session := replay.newSession()
	if !session.selectConnectionByIndex(10) {
		t.Fatal("primary Cosmodrome patrol activity connection 10 not found")
	}
	var payload []byte
	for _, frame := range session.conn.serverFrames {
		body, ok := capturedSelectedAccountResponseBody(frame.payload, 0x01)
		if ok && isCapturedReplayPatrolDeltasFullGlobalActivityState(body) {
			payload = frame.payload
			break
		}
	}
	if len(payload) == 0 {
		t.Fatal("full patrol_deltas_com01 authority carrier not found")
	}
	sourceBody, _ := capturedSelectedAccountResponseBody(payload, 0x01)
	geometryPayload, geometryRewritten := rewriteReplayActivityAuthorityPayload(payload, ReplayActivityAuthorityOverridePatrolPlainsOasisGeometryOnly)
	if !geometryRewritten {
		t.Fatal("geometry-only projection did not rewrite the primary patrol carrier")
	}
	geometryBody, _ := capturedSelectedAccountResponseBody(geometryPayload, 0x01)

	out, rewritten := rewriteReplayActivityAuthorityPayload(payload, ReplayActivityAuthorityOverridePatrolPlainsOasisPreserveState)
	if !rewritten {
		t.Fatal("preserve-state projection did not rewrite the primary patrol carrier")
	}
	body, ok := capturedSelectedAccountResponseBody(out, 0x01)
	if !ok || len(body) != len(sourceBody) {
		t.Fatalf("preserve-state body shape: ok=%v len=%d want=%d", ok, len(body), len(sourceBody))
	}
	if !bitRangeEqual(body, patrolReplayPlainsOasisScenarioIdentifierBit, encodeReplayBiasedU8String("patrol_plains_com01", 40), 40*8) {
		t.Fatal("preserve-state projection did not install the Plains scenario")
	}
	restored := append([]byte(nil), body...)
	writeBits(restored, patrolReplayPlainsOasisScenarioIdentifierBit, encodeReplayBiasedU8String("patrol_deltas_com01", 40), 40*8)
	if !bytes.Equal(restored, geometryBody) {
		t.Fatal("preserve-state projection changed data beyond the geometry fields and scenario")
	}
}

func TestRewriteReplayActivityAuthorityPayloadScenarioOnlyPreservesCarrierState(t *testing.T) {
	payload := mustDecodeReplayActivityAuthorityHex(t, replayPatrolDeltasAuthorityPayloadHex)
	sourceBody, ok := capturedSelectedAccountResponseBody(payload, 0x01)
	if !ok {
		t.Fatal("patrol authority fixture has no global-activity body")
	}

	out, rewritten := rewriteReplayActivityAuthorityPayload(payload, ReplayActivityAuthorityOverridePatrolPlainsOasisScenarioOnly)
	if !rewritten {
		t.Fatal("scenario-only projection did not rewrite the compact patrol carrier")
	}
	body, ok := capturedSelectedAccountResponseBody(out, 0x01)
	if !ok {
		t.Fatal("scenario-only projection has no global-activity body")
	}
	if !bitRangeEqual(body, patrolReplayScenarioIdentifierBit, encodeReplayBiasedU8String("patrol_plains_com01", 40), 40*8) {
		t.Fatal("scenario-only projection did not install the Plains scenario")
	}
	restored := append([]byte(nil), body...)
	writeBits(restored, patrolReplayScenarioIdentifierBit, encodeReplayBiasedU8String("patrol_deltas_com01", 40), 40*8)
	if !bytes.Equal(restored, sourceBody) {
		t.Fatal("scenario-only projection changed carrier state beyond the scenario identifier")
	}
}

func TestRewriteReplayActivityAuthorityPayloadDescriptorScenarioKeepsActiveCarrier(t *testing.T) {
	payload := mustDecodeReplayActivityAuthorityHex(t, replayPatrolDeltasAuthorityPayloadHex)
	sourceBody, ok := capturedSelectedAccountResponseBody(payload, 0x01)
	if !ok {
		t.Fatal("patrol authority fixture has no global-activity body")
	}

	out, rewritten := rewriteReplayActivityAuthorityPayload(payload, ReplayActivityAuthorityOverridePatrolPlainsOasisDescriptorScenario)
	if !rewritten {
		t.Fatal("descriptor-scenario projection did not rewrite the compact patrol carrier")
	}
	body, ok := capturedSelectedAccountResponseBody(out, 0x01)
	if !ok {
		t.Fatal("descriptor-scenario projection has no global-activity body")
	}
	if !bitRangeEqual(body, patrolReplayActivityDescriptorResolvedIndexBit, encodeReplayBiasedI16(patrolReplayPlainsActivityIndex), 16) {
		t.Fatal("descriptor-scenario projection did not install resolved index 92")
	}
	if !bitRangeEqual(body, patrolReplayActiveActivityIndexBit, encodeReplayBiasedI16(patrolReplayDeltasActivityIndex), 16) {
		t.Fatal("descriptor-scenario projection changed admitted active index 90")
	}
	if !bitRangeEqual(body, patrolReplayScenarioIdentifierBit, encodeReplayBiasedU8String("patrol_plains_com01", 40), 40*8) {
		t.Fatal("descriptor-scenario projection did not install the Plains scenario")
	}
	restored := append([]byte(nil), body...)
	writeBits(restored, patrolReplayActivityDescriptorResolvedIndexBit, encodeReplayBiasedI16(patrolReplayDeltasActivityIndex), 16)
	writeBits(restored, patrolReplayScenarioIdentifierBit, encodeReplayBiasedU8String("patrol_deltas_com01", 40), 40*8)
	if !bytes.Equal(restored, sourceBody) {
		t.Fatal("descriptor-scenario projection changed carrier state beyond the descriptor and scenario")
	}
}

func TestRewriteReplayActivityAuthorityPayloadIndexOnlyChangesGeometryAndIndices(t *testing.T) {
	replay, err := loadCaptureReplay("captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	session := replay.newSession()
	if !session.selectConnectionByIndex(10) {
		t.Fatal("primary Cosmodrome patrol activity connection 10 not found")
	}
	var payload []byte
	for _, frame := range session.conn.serverFrames {
		body, ok := capturedSelectedAccountResponseBody(frame.payload, 0x01)
		if ok && isCapturedReplayPatrolDeltasFullGlobalActivityState(body) {
			payload = frame.payload
			break
		}
	}
	if len(payload) == 0 {
		t.Fatal("full patrol_deltas_com01 authority carrier not found")
	}
	sourceBody, _ := capturedSelectedAccountResponseBody(payload, 0x01)
	geometryPayload, geometryRewritten := rewriteReplayActivityAuthorityPayload(payload, ReplayActivityAuthorityOverridePatrolPlainsOasisGeometryOnly)
	if !geometryRewritten {
		t.Fatal("geometry-only projection did not rewrite the primary patrol carrier")
	}
	geometryBody, _ := capturedSelectedAccountResponseBody(geometryPayload, 0x01)

	out, rewritten := rewriteReplayActivityAuthorityPayload(payload, ReplayActivityAuthorityOverridePatrolPlainsOasisIndexOnly)
	if !rewritten {
		t.Fatal("index-only projection did not rewrite the primary patrol carrier")
	}
	body, ok := capturedSelectedAccountResponseBody(out, 0x01)
	if !ok || len(body) != len(sourceBody) {
		t.Fatalf("index-only body shape: ok=%v len=%d want=%d", ok, len(body), len(sourceBody))
	}
	index := encodeReplayBiasedI16(patrolReplayPlainsActivityIndex)
	if !bitRangeEqual(body, patrolReplayPlainsOasisActivityDescriptorResolvedIndexBit, index, 16) ||
		!bitRangeEqual(body, patrolReplayPlainsOasisActiveActivityIndexBit, index, 16) {
		t.Fatal("index-only projection did not install active node 92 coherently")
	}
	if !bitRangeEqual(body, patrolReplayPlainsOasisScenarioIdentifierBit, encodeReplayBiasedU8String("patrol_deltas_com01", 40), 40*8) {
		t.Fatal("index-only projection changed the captured Cosmodrome scenario")
	}
	restored := append([]byte(nil), body...)
	writeMSBUintBits(restored, patrolReplayPlainsOasisActivityDescriptorResolvedIndexBit, 16, readMSBUintBits(geometryBody, patrolReplayPlainsOasisActivityDescriptorResolvedIndexBit, 16))
	writeMSBUintBits(restored, patrolReplayPlainsOasisActiveActivityIndexBit, 16, readMSBUintBits(geometryBody, patrolReplayPlainsOasisActiveActivityIndexBit, 16))
	if !bytes.Equal(restored, geometryBody) {
		t.Fatal("index-only projection changed data beyond Oasis geometry and the two activity indices")
	}
}

func TestRewriteReplayActivityAuthorityPayloadDescriptorBridgeKeepsAdmittedIndex(t *testing.T) {
	replay, err := loadCaptureReplay("captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	session := replay.newSession()
	if !session.selectConnectionByIndex(10) {
		t.Fatal("primary Cosmodrome patrol activity connection 10 not found")
	}
	var payload []byte
	for _, frame := range session.conn.serverFrames {
		body, ok := capturedSelectedAccountResponseBody(frame.payload, 0x01)
		if ok && isCapturedReplayPatrolDeltasFullGlobalActivityState(body) {
			payload = frame.payload
			break
		}
	}
	if len(payload) == 0 {
		t.Fatal("full patrol_deltas_com01 authority carrier not found")
	}
	sourceBody, _ := capturedSelectedAccountResponseBody(payload, 0x01)
	geometryPayload, geometryRewritten := rewriteReplayActivityAuthorityPayload(payload, ReplayActivityAuthorityOverridePatrolPlainsOasisGeometryOnly)
	if !geometryRewritten {
		t.Fatal("geometry-only projection did not rewrite the primary patrol carrier")
	}
	geometryBody, _ := capturedSelectedAccountResponseBody(geometryPayload, 0x01)

	out, rewritten := rewriteReplayActivityAuthorityPayload(payload, ReplayActivityAuthorityOverridePatrolPlainsOasisDescriptorBridge)
	if !rewritten {
		t.Fatal("descriptor-bridge projection did not rewrite the primary patrol carrier")
	}
	body, ok := capturedSelectedAccountResponseBody(out, 0x01)
	if !ok || len(body) != len(sourceBody) {
		t.Fatalf("descriptor-bridge body shape: ok=%v len=%d want=%d", ok, len(body), len(sourceBody))
	}
	if !bitRangeEqual(body, patrolReplayPlainsOasisActivityDescriptorResolvedIndexBit, encodeReplayBiasedI16(patrolReplayPlainsActivityIndex), 16) {
		t.Fatal("descriptor bridge did not resolve hidden Plains descriptor index 92")
	}
	if !bitRangeEqual(body, patrolReplayPlainsOasisActiveActivityIndexBit, encodeReplayBiasedI16(patrolReplayDeltasActivityIndex), 16) {
		t.Fatal("descriptor bridge did not preserve admitted active index 90")
	}
	if !bitRangeEqual(body, patrolReplayPlainsOasisScenarioIdentifierBit, encodeReplayBiasedU8String("patrol_plains_com01", 40), 40*8) {
		t.Fatal("descriptor bridge did not install the Plains scenario")
	}

	restored := append([]byte(nil), body...)
	writeMSBUintBits(restored, patrolReplayPlainsOasisActivityDescriptorResolvedIndexBit, 16, readMSBUintBits(geometryBody, patrolReplayPlainsOasisActivityDescriptorResolvedIndexBit, 16))
	writeBits(restored, patrolReplayPlainsOasisScenarioIdentifierBit, encodeReplayBiasedU8String("patrol_deltas_com01", 40), 40*8)
	if !bytes.Equal(restored, geometryBody) {
		t.Fatal("descriptor bridge changed data beyond Oasis geometry, the resolved descriptor, and the scenario")
	}
}

func TestRewriteReplayActivityAuthorityPayloadDescriptorBridgeProjectsMarsCarrier(t *testing.T) {
	payload := mustDecodeReplayActivityAuthorityHex(t, replayMarsExclusionAuthorityPayloadHex)
	sourceBody, ok := capturedSelectedAccountResponseBody(payload, 0x01)
	if !ok || !isCapturedReplayMarsExclusionGlobalActivityState(sourceBody) {
		t.Fatal("Mars Exclusion Zone authority fixture did not match its exact shape")
	}

	for _, target := range []string{
		ReplayActivityAuthorityOverridePatrolPlainsOasisDescriptorBridge,
		ReplayActivityAuthorityOverridePatrolPlainsOasisDescriptorBridgeKeys,
	} {
		t.Run(target, func(t *testing.T) {
			out, rewritten := rewriteReplayActivityAuthorityPayload(payload, target)
			if !rewritten {
				t.Fatal("descriptor bridge did not rewrite the live Mars carrier shape")
			}
			body, ok := capturedSelectedAccountResponseBody(out, 0x01)
			if !ok || len(body) != len(sourceBody) {
				t.Fatalf("Mars descriptor-bridge body shape: ok=%v len=%d want=%d", ok, len(body), len(sourceBody))
			}

			expected := append([]byte(nil), sourceBody...)
			projectReplayPatrolPlainsOasisGeometry(expected)
			writeBits(expected, patrolReplayMarsActivityDescriptorResolvedIndexBit, encodeReplayBiasedI16(patrolReplayPlainsActivityIndex), 16)
			writeBits(expected, patrolReplayMarsScenarioIdentifierBit, encodeReplayBiasedU8String("patrol_plains_com01", 40), 40*8)
			if !bytes.Equal(body, expected) {
				t.Fatal("Mars descriptor bridge changed data beyond Oasis geometry, resolved descriptor index, and scenario")
			}
			if !bitRangeEqual(body, patrolReplayMarsActiveActivityIndexBit, encodeReplayBiasedI16(patrolReplayMarsActivityIndex), 16) {
				t.Fatal("Mars descriptor bridge did not preserve admitted active index 193")
			}
			if got := readMSBUintBits(body, patrolReplayGlobalActivityChecksumBit, 32); got != uint64(patrolReplayPlainsPrimaryActivityChecksum) {
				t.Fatalf("Mars descriptor bridge activity checksum = %#x, want %#x", got, patrolReplayPlainsPrimaryActivityChecksum)
			}
		})
	}
}

func TestRewriteReplayActivityAuthorityPayloadCoherentIndexProjectsMarsCarrier(t *testing.T) {
	payload := mustDecodeReplayActivityAuthorityHex(t, replayMarsExclusionAuthorityPayloadHex)
	sourceBody, ok := capturedSelectedAccountResponseBody(payload, 0x01)
	if !ok || !isCapturedReplayMarsExclusionGlobalActivityState(sourceBody) {
		t.Fatal("Mars Exclusion Zone authority fixture did not match its exact shape")
	}

	out, rewritten := rewriteReplayActivityAuthorityPayload(payload, ReplayActivityAuthorityOverridePatrolPlainsOasisCoherentIndex)
	if !rewritten {
		t.Fatal("coherent-index projection did not rewrite the live Mars carrier shape")
	}
	body, ok := capturedSelectedAccountResponseBody(out, 0x01)
	if !ok || len(body) != len(sourceBody) {
		t.Fatalf("Mars coherent-index body shape: ok=%v len=%d want=%d", ok, len(body), len(sourceBody))
	}

	expected := append([]byte(nil), sourceBody...)
	projectReplayPatrolPlainsOasisGeometry(expected)
	index := encodeReplayBiasedI16(patrolReplayPlainsActivityIndex)
	writeBits(expected, patrolReplayMarsActivityDescriptorResolvedIndexBit, index, 16)
	writeBits(expected, patrolReplayMarsActiveActivityIndexBit, index, 16)
	writeBits(expected, patrolReplayMarsScenarioIdentifierBit, encodeReplayBiasedU8String("patrol_plains_com01", 40), 40*8)
	if !bytes.Equal(body, expected) {
		t.Fatal("Mars coherent-index projection changed data beyond Oasis geometry, both activity indices, and scenario")
	}
	if got := readMSBUintBits(body, patrolReplayGlobalActivityChecksumBit, 32); got != uint64(patrolReplayPlainsPrimaryActivityChecksum) {
		t.Fatalf("Mars coherent-index activity checksum = %#x, want %#x", got, patrolReplayPlainsPrimaryActivityChecksum)
	}
}

func TestRewriteReplayActivityAuthorityPayloadForcedDestinationProjectsMarsCarrier(t *testing.T) {
	payload := mustDecodeReplayActivityAuthorityHex(t, replayMarsExclusionAuthorityPayloadHex)
	sourceBody, ok := capturedSelectedAccountResponseBody(payload, 0x01)
	if !ok || !isCapturedReplayMarsExclusionGlobalActivityState(sourceBody) {
		t.Fatal("Mars Exclusion Zone authority fixture did not match its exact shape")
	}

	out, rewritten := rewriteReplayActivityAuthorityPayload(payload, ReplayActivityAuthorityOverridePatrolPlainsOasisForcedDestination)
	if !rewritten {
		t.Fatal("forced-destination projection did not rewrite the live Mars carrier shape")
	}
	body, ok := capturedSelectedAccountResponseBody(out, 0x01)
	if !ok || len(body) != len(sourceBody) {
		t.Fatalf("Mars forced-destination body shape: ok=%v len=%d want=%d", ok, len(body), len(sourceBody))
	}

	expected := append([]byte(nil), sourceBody...)
	projectReplayPatrolPlainsOasisGeometry(expected)
	absentIndex := encodeReplayBiasedI16(-1)
	identifier := encodeReplayBiasedU8String("patrol_plains_com01", 40)
	var identifierHash [4]byte
	binary.BigEndian.PutUint32(identifierHash[:], patrolReplayPlainsActivityKey)
	writeBits(expected, patrolReplayMarsActivityDescriptorResolvedIndexBit, absentIndex, 16)
	writeBits(expected, patrolReplayMarsActivityDescriptorIdentifierBit, identifier, 40*8)
	writeBits(expected, patrolReplayMarsActivityDescriptorIdentifierHashBit, identifierHash[:], 32)
	writeBits(expected, patrolReplayMarsActiveActivityIndexBit, absentIndex, 16)
	writeBits(expected, patrolReplayMarsScenarioIdentifierBit, identifier, 40*8)
	if !bytes.Equal(body, expected) {
		t.Fatal("Mars forced-destination projection changed data beyond Oasis geometry and forced descriptor state")
	}
	if got := readMSBUintBits(body, patrolReplayGlobalActivityChecksumBit, 32); got != uint64(patrolReplayPlainsPrimaryActivityChecksum) {
		t.Fatalf("Mars forced-destination activity checksum = %#x, want %#x", got, patrolReplayPlainsPrimaryActivityChecksum)
	}
}

func TestRewriteReplayActivityAuthorityPayloadNamedIndexProjectsMarsCarrier(t *testing.T) {
	payload := mustDecodeReplayActivityAuthorityHex(t, replayMarsExclusionAuthorityPayloadHex)
	sourceBody, ok := capturedSelectedAccountResponseBody(payload, 0x01)
	if !ok || !isCapturedReplayMarsExclusionGlobalActivityState(sourceBody) {
		t.Fatal("Mars Exclusion Zone authority fixture did not match its exact shape")
	}

	out, rewritten := rewriteReplayActivityAuthorityPayload(payload, ReplayActivityAuthorityOverridePatrolPlainsOasisNamedIndex)
	if !rewritten {
		t.Fatal("named-index projection did not rewrite the live Mars carrier shape")
	}
	body, ok := capturedSelectedAccountResponseBody(out, 0x01)
	if !ok || len(body) != len(sourceBody) {
		t.Fatalf("Mars named-index body shape: ok=%v len=%d want=%d", ok, len(body), len(sourceBody))
	}

	expected := append([]byte(nil), sourceBody...)
	projectReplayPatrolPlainsOasisGeometry(expected)
	index := encodeReplayBiasedI16(patrolReplayPlainsActivityIndex)
	identifier := encodeReplayBiasedU8String("patrol_plains_com01", 40)
	var identifierHash [4]byte
	binary.BigEndian.PutUint32(identifierHash[:], patrolReplayPlainsActivityKey)
	writeBits(expected, patrolReplayMarsActivityDescriptorResolvedIndexBit, index, 16)
	writeBits(expected, patrolReplayMarsActivityDescriptorIdentifierBit, identifier, 40*8)
	writeBits(expected, patrolReplayMarsActivityDescriptorIdentifierHashBit, identifierHash[:], 32)
	writeBits(expected, patrolReplayMarsActiveActivityIndexBit, index, 16)
	writeBits(expected, patrolReplayMarsScenarioIdentifierBit, identifier, 40*8)
	if !bytes.Equal(body, expected) {
		t.Fatal("Mars named-index projection changed data beyond Oasis geometry and named target descriptor")
	}
}

func TestRewriteReplayActivityAuthorityPayloadDescriptorBridgeKeysProjectsMarsState(t *testing.T) {
	replay, err := loadCaptureReplay("captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	session := replay.newSession()
	if !session.selectConnectionByIndex(20) {
		t.Fatal("Mars activity connection 20 not found")
	}
	for _, frame := range session.conn.serverFrames {
		marsBody, ok := capturedSelectedAccountResponseBody(frame.payload, 0x05)
		if !ok {
			continue
		}
		offsets, ok := capturedReplayMarsActivityKeyOffsets(marsBody)
		if !ok {
			continue
		}

		out, rewritten := rewriteReplayActivityAuthorityPayload(frame.payload, ReplayActivityAuthorityOverridePatrolPlainsOasisDescriptorBridgeKeys)
		if !rewritten {
			t.Fatal("descriptor-key bridge did not rewrite the Mars activity-state keys")
		}
		projected, ok := capturedSelectedAccountResponseBody(out, 0x05)
		if !ok || len(projected) != len(marsBody) {
			t.Fatalf("descriptor-key bridge changed the state carrier shape: ok=%v len=%d want=%d", ok, len(projected), len(marsBody))
		}
		var target [4]byte
		binary.BigEndian.PutUint32(target[:], patrolReplayPlainsActivityKey)
		for _, bit := range offsets {
			if !bitRangeEqual(projected, bit, target[:], 32) {
				t.Fatalf("Plains activity key missing at bit %d", bit)
			}
		}
		if swapped, swappedOK := session.rewriteReplayPatrolActivityStateCarrier(frame.payload, ReplayActivityAuthorityOverridePatrolPlainsOasisDescriptorBridgeKeys); swappedOK || !bytes.Equal(swapped, frame.payload) {
			t.Fatal("descriptor-key bridge swapped the captured Mars response choreography")
		}
		return
	}
	t.Fatal("Mars activity-state carrier not found")
}

func TestRewriteReplayActivityAuthorityPayloadNamedIndexKeysProjectsMarsState(t *testing.T) {
	replay, err := loadCaptureReplay("captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	session := replay.newSession()
	if !session.selectConnectionByIndex(20) {
		t.Fatal("Mars activity connection 20 not found")
	}
	for _, frame := range session.conn.serverFrames {
		marsBody, ok := capturedSelectedAccountResponseBody(frame.payload, 0x05)
		if !ok {
			continue
		}
		offsets, ok := capturedReplayMarsActivityKeyOffsets(marsBody)
		if !ok {
			continue
		}

		out, rewritten := rewriteReplayActivityAuthorityPayload(frame.payload, ReplayActivityAuthorityOverridePatrolPlainsOasisNamedIndexKeys)
		if !rewritten {
			t.Fatal("named-index-keys projection did not rewrite the Mars activity-state keys")
		}
		projected, ok := capturedSelectedAccountResponseBody(out, 0x05)
		if !ok || len(projected) != len(marsBody) {
			t.Fatalf("named-index-keys changed the state carrier shape: ok=%v len=%d want=%d", ok, len(projected), len(marsBody))
		}
		var target [4]byte
		binary.BigEndian.PutUint32(target[:], patrolReplayPlainsActivityKey)
		for _, bit := range offsets {
			if !bitRangeEqual(projected, bit, target[:], 32) {
				t.Fatalf("Plains activity key missing at bit %d", bit)
			}
		}
		return
	}
	t.Fatal("Mars activity-state carrier not found")
}

func TestRewriteReplayActivityAuthorityPayloadSliceOnlyChangesActivityChecksum(t *testing.T) {
	payload := mustDecodeReplayActivityAuthorityHex(t, replayPatrolDeltasAuthorityPayloadHex)
	sourceBody, _ := capturedSelectedAccountResponseBody(payload, 0x01)
	out, rewritten := rewriteReplayActivityAuthorityPayload(payload, ReplayActivityAuthorityOverridePatrolPlainsOasisSliceOnly)
	if !rewritten {
		t.Fatal("slice-only projection did not rewrite the compact patrol carrier")
	}
	body, ok := capturedSelectedAccountResponseBody(out, 0x01)
	if !ok || len(body) != len(sourceBody) {
		t.Fatalf("slice-only body shape: ok=%v len=%d want=%d", ok, len(body), len(sourceBody))
	}
	if got := readMSBUintBits(body, patrolReplayGlobalActivityChecksumBit, 32); got != uint64(patrolReplayPlainsAuxiliaryActivityChecksum) {
		t.Fatalf("auxiliary activity checksum = %#x, want %#x", got, patrolReplayPlainsAuxiliaryActivityChecksum)
	}
	restored := append([]byte(nil), body...)
	writeMSBUintBits(restored, patrolReplayGlobalActivityChecksumBit, 32, readMSBUintBits(sourceBody, patrolReplayGlobalActivityChecksumBit, 32))
	if !bytes.Equal(restored, sourceBody) {
		t.Fatal("slice-only projection changed data outside the activity checksum")
	}
}

func TestReplayActivityAuthorityLateSwitchWaitsForFifthFullPatrolRow(t *testing.T) {
	payload := mustDecodeReplayActivityAuthorityHex(t, replayPatrolDeltasAuthorityPayloadHex)
	body, ok := capturedSelectedAccountResponseBody(payload, 0x01)
	if !ok {
		t.Fatal("patrol authority fixture has no global-activity body")
	}
	fullBody := make([]byte, patrolReplayPlainsOasisGlobalActivityStateBodyLen)
	copy(fullBody, body)
	writeMSBUintBits(fullBody, patrolReplayGlobalActivityInsertionPointBit, 10, 57)
	writeMSBUintBits(fullBody, patrolReplayGlobalActivitySpawnHashBit, 32, 0x811c9dc5)
	writeMSBUintBits(fullBody, patrolReplayGlobalActivityChecksumBit, 32, 0x6a556a7f)
	writeMSBUintBits(fullBody, patrolReplayActivityVariableCountBit, 6, patrolReplayPlainsOasisVariableCount)
	writeBits(fullBody, patrolReplayPlainsOasisActivityDescriptorResolvedIndexBit, encodeReplayBiasedI16(patrolReplayDeltasActivityIndex), 16)
	writeBits(fullBody, patrolReplayPlainsOasisActiveActivityIndexBit, encodeReplayBiasedI16(patrolReplayDeltasActivityIndex), 16)
	writeBits(fullBody, patrolReplayPlainsOasisScenarioIdentifierBit, encodeReplayBiasedU8String("patrol_deltas_com01", 40), 40*8)
	fullPayload, replaced := replaceReplaySelectedAccountResponseBody(payload, fullBody)
	if !replaced || !isCapturedReplayPatrolDeltasFullGlobalActivityState(fullBody) {
		t.Fatal("failed to construct full patrol authority fixture")
	}

	session := &captureReplaySession{}
	for ordinal := 1; ordinal <= 4; ordinal++ {
		if target, project := session.replayActivityAuthorityProjectionTarget(fullPayload, ReplayActivityAuthorityOverridePatrolPlainsOasisLateSwitch); project || target != "" {
			t.Fatalf("row %d projected early: target=%q project=%v", ordinal, target, project)
		}
	}
	target, project := session.replayActivityAuthorityProjectionTarget(fullPayload, ReplayActivityAuthorityOverridePatrolPlainsOasisLateSwitch)
	if !project || target != ReplayActivityAuthorityOverridePatrolPlainsOasis {
		t.Fatalf("fifth row target=%q project=%v", target, project)
	}
}

func TestReplayActivityAuthorityPatrolNativeControlPreservesCapturedPayload(t *testing.T) {
	if !IsKnownReplayActivityAuthorityOverride(ReplayActivityAuthorityOverridePatrolNativeControl) {
		t.Fatal("patrol native control is not a known activity authority override")
	}

	payload := mustDecodeReplayActivityAuthorityHex(t, replayPatrolDeltasAuthorityPayloadHex)
	session := &captureReplaySession{}
	target, project := session.replayActivityAuthorityProjectionTarget(payload, ReplayActivityAuthorityOverridePatrolNativeControl)
	if project || target != "" {
		t.Fatalf("native control projection target=%q project=%v, want no projection", target, project)
	}
	if out, rewritten := session.rewriteReplayPatrolActivityStateCarrier(payload, ReplayActivityAuthorityOverridePatrolNativeControl); rewritten || !bytes.Equal(out, payload) {
		t.Fatal("native control rewrote the captured patrol activity-state carrier")
	}
}

func TestReplayActivityAuthorityMarsSwitchRow2PreservesFirstGlobalRow(t *testing.T) {
	replay, err := loadCaptureReplay("captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	session := replay.newSession()
	if !session.selectConnectionByIndex(20) {
		t.Fatal("Mars activity connection 20 not found")
	}
	var globals [][]byte
	var largeState []byte
	for _, frame := range session.conn.serverFrames {
		if body, ok := capturedSelectedAccountResponseBody(frame.payload, 0x01); ok && isCapturedReplayMarsExclusionGlobalActivityState(body) {
			globals = append(globals, frame.payload)
		}
		if body, ok := capturedSelectedAccountResponseBody(frame.payload, 0x05); ok {
			if _, ok := capturedReplayMarsActivityKeyOffsets(body); ok {
				largeState = frame.payload
			}
		}
	}
	if len(globals) < 2 || len(largeState) == 0 {
		t.Fatalf("Mars switch fixtures: globals=%d large_state=%v", len(globals), len(largeState) > 0)
	}
	if target, project := session.replayActivityAuthorityProjectionTarget(globals[0], ReplayActivityAuthorityOverridePatrolPlainsOasisMarsSwitchRow2); project || target != "" {
		t.Fatalf("first Mars global row projected early: target=%q project=%v", target, project)
	}
	if target, project := session.replayActivityAuthorityProjectionTarget(largeState, ReplayActivityAuthorityOverridePatrolPlainsOasisMarsSwitchRow2); project || target != "" {
		t.Fatalf("pre-switch Mars state projected early: target=%q project=%v", target, project)
	}
	target, project := session.replayActivityAuthorityProjectionTarget(globals[1], ReplayActivityAuthorityOverridePatrolPlainsOasisMarsSwitchRow2)
	if !project || target != ReplayActivityAuthorityOverridePatrolPlainsOasisMarsOrder {
		t.Fatalf("second Mars global target=%q project=%v", target, project)
	}
	target, project = session.replayActivityAuthorityProjectionTarget(largeState, ReplayActivityAuthorityOverridePatrolPlainsOasisMarsSwitchRow2)
	if !project || target != ReplayActivityAuthorityOverridePatrolPlainsOasisMarsOrder {
		t.Fatalf("post-switch Mars state target=%q project=%v", target, project)
	}
}

func TestReplayActivityAuthorityMarsAfterFirstGlobalProjectsFollowingState(t *testing.T) {
	replay, err := loadCaptureReplay("captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	session := replay.newSession()
	if !session.selectConnectionByIndex(20) {
		t.Fatal("Mars activity connection 20 not found")
	}
	var globals [][]byte
	var largeState []byte
	for _, frame := range session.conn.serverFrames {
		if body, ok := capturedSelectedAccountResponseBody(frame.payload, 0x01); ok && isCapturedReplayMarsExclusionGlobalActivityState(body) {
			globals = append(globals, frame.payload)
		}
		if body, ok := capturedSelectedAccountResponseBody(frame.payload, 0x05); ok {
			if _, ok := capturedReplayMarsActivityKeyOffsets(body); ok {
				largeState = frame.payload
			}
		}
	}
	if len(globals) < 2 || len(largeState) == 0 {
		t.Fatalf("Mars staged fixtures: globals=%d large_state=%v", len(globals), len(largeState) > 0)
	}
	if target, project := session.replayActivityAuthorityProjectionTarget(globals[0], ReplayActivityAuthorityOverridePatrolPlainsOasisMarsAfterFirstGlobal); project || target != "" {
		t.Fatalf("first Mars global row projected: target=%q project=%v", target, project)
	}
	target, project := session.replayActivityAuthorityProjectionTarget(largeState, ReplayActivityAuthorityOverridePatrolPlainsOasisMarsAfterFirstGlobal)
	if !project || target != ReplayActivityAuthorityOverridePatrolPlainsOasisMarsOrder {
		t.Fatalf("first Mars large state target=%q project=%v", target, project)
	}
	projected, rewritten := rewriteReplayActivityAuthorityPayload(largeState, target)
	if !rewritten || bytes.Equal(projected, largeState) {
		t.Fatal("first Mars large state was not projected after the native global")
	}
	target, project = session.replayActivityAuthorityProjectionTarget(globals[1], ReplayActivityAuthorityOverridePatrolPlainsOasisMarsAfterFirstGlobal)
	if !project || target != ReplayActivityAuthorityOverridePatrolPlainsOasisMarsOrder {
		t.Fatalf("second Mars global target=%q project=%v", target, project)
	}
}

func TestReplayActivityAuthoritySwitchRow4WaitsForFourthFullPatrolRow(t *testing.T) {
	payload := mustDecodeReplayActivityAuthorityHex(t, replayPatrolDeltasAuthorityPayloadHex)
	body, ok := capturedSelectedAccountResponseBody(payload, 0x01)
	if !ok {
		t.Fatal("patrol authority fixture has no global-activity body")
	}
	fullBody := make([]byte, patrolReplayPlainsOasisGlobalActivityStateBodyLen)
	copy(fullBody, body)
	writeMSBUintBits(fullBody, patrolReplayGlobalActivityInsertionPointBit, 10, 57)
	writeMSBUintBits(fullBody, patrolReplayGlobalActivitySpawnHashBit, 32, 0x811c9dc5)
	writeMSBUintBits(fullBody, patrolReplayGlobalActivityChecksumBit, 32, 0x6a556a7f)
	writeMSBUintBits(fullBody, patrolReplayActivityVariableCountBit, 6, patrolReplayPlainsOasisVariableCount)
	writeBits(fullBody, patrolReplayPlainsOasisActivityDescriptorResolvedIndexBit, encodeReplayBiasedI16(patrolReplayDeltasActivityIndex), 16)
	writeBits(fullBody, patrolReplayPlainsOasisActiveActivityIndexBit, encodeReplayBiasedI16(patrolReplayDeltasActivityIndex), 16)
	writeBits(fullBody, patrolReplayPlainsOasisScenarioIdentifierBit, encodeReplayBiasedU8String("patrol_deltas_com01", 40), 40*8)
	fullPayload, replaced := replaceReplaySelectedAccountResponseBody(payload, fullBody)
	if !replaced || !isCapturedReplayPatrolDeltasFullGlobalActivityState(fullBody) {
		t.Fatal("failed to construct full patrol authority fixture")
	}

	session := &captureReplaySession{}
	for ordinal := 1; ordinal <= 3; ordinal++ {
		if target, project := session.replayActivityAuthorityProjectionTarget(fullPayload, ReplayActivityAuthorityOverridePatrolPlainsOasisSwitchRow4); project || target != "" {
			t.Fatalf("row %d projected early: target=%q project=%v", ordinal, target, project)
		}
	}
	target, project := session.replayActivityAuthorityProjectionTarget(fullPayload, ReplayActivityAuthorityOverridePatrolPlainsOasisSwitchRow4)
	if !project || target != ReplayActivityAuthorityOverridePatrolPlainsOasis {
		t.Fatalf("fourth row target=%q project=%v", target, project)
	}
}

func TestReplayActivityAuthorityStagedRow4BridgesDescriptorBeforeFullProjection(t *testing.T) {
	payload := mustDecodeReplayActivityAuthorityHex(t, replayPatrolDeltasAuthorityPayloadHex)
	body, ok := capturedSelectedAccountResponseBody(payload, 0x01)
	if !ok {
		t.Fatal("patrol authority fixture has no global-activity body")
	}
	fullBody := make([]byte, patrolReplayPlainsOasisGlobalActivityStateBodyLen)
	copy(fullBody, body)
	writeMSBUintBits(fullBody, patrolReplayGlobalActivityInsertionPointBit, 10, 57)
	writeMSBUintBits(fullBody, patrolReplayGlobalActivitySpawnHashBit, 32, 0x811c9dc5)
	writeMSBUintBits(fullBody, patrolReplayGlobalActivityChecksumBit, 32, 0x6a556a7f)
	writeMSBUintBits(fullBody, patrolReplayActivityVariableCountBit, 6, patrolReplayPlainsOasisVariableCount)
	writeBits(fullBody, patrolReplayPlainsOasisActivityDescriptorResolvedIndexBit, encodeReplayBiasedI16(patrolReplayDeltasActivityIndex), 16)
	writeBits(fullBody, patrolReplayPlainsOasisActiveActivityIndexBit, encodeReplayBiasedI16(patrolReplayDeltasActivityIndex), 16)
	writeBits(fullBody, patrolReplayPlainsOasisScenarioIdentifierBit, encodeReplayBiasedU8String("patrol_deltas_com01", 40), 40*8)
	fullPayload, replaced := replaceReplaySelectedAccountResponseBody(payload, fullBody)
	if !replaced || !isCapturedReplayPatrolDeltasFullGlobalActivityState(fullBody) {
		t.Fatal("failed to construct full patrol authority fixture")
	}

	session := &captureReplaySession{}
	for ordinal := 1; ordinal <= 3; ordinal++ {
		if target, project := session.replayActivityAuthorityProjectionTarget(fullPayload, ReplayActivityAuthorityOverridePatrolPlainsOasisStagedRow4); project || target != "" {
			t.Fatalf("row %d projected early: target=%q project=%v", ordinal, target, project)
		}
	}
	target, project := session.replayActivityAuthorityProjectionTarget(fullPayload, ReplayActivityAuthorityOverridePatrolPlainsOasisStagedRow4)
	if !project || target != ReplayActivityAuthorityOverridePatrolPlainsOasisDescriptorScenario {
		t.Fatalf("fourth row target=%q project=%v", target, project)
	}
	target, project = session.replayActivityAuthorityProjectionTarget(fullPayload, ReplayActivityAuthorityOverridePatrolPlainsOasisStagedRow4)
	if !project || target != ReplayActivityAuthorityOverridePatrolPlainsOasis {
		t.Fatalf("fifth row target=%q project=%v", target, project)
	}
}

func TestRewriteReplayActivityAuthorityPayloadSplitIndexSeparatesDescriptorAndAdmission(t *testing.T) {
	payload := mustDecodeReplayActivityAuthorityHex(t, replayPatrolDeltasAuthorityPayloadHex)
	out, rewritten := rewriteReplayActivityAuthorityPayload(payload, ReplayActivityAuthorityOverridePatrolPlainsOasisSplitIndex)
	if !rewritten {
		t.Fatal("split-index projection did not rewrite the compact patrol carrier")
	}
	body, ok := capturedSelectedAccountResponseBody(out, 0x01)
	if !ok {
		t.Fatal("split-index projection has no global-activity body")
	}
	if !bitRangeEqual(body, patrolReplayActivityDescriptorResolvedIndexBit, encodeReplayBiasedI16(patrolReplayPlainsActivityIndex), 16) {
		t.Fatal("split-index projection did not select Plains descriptor index 92")
	}
	if !bitRangeEqual(body, patrolReplayActiveActivityIndexBit, encodeReplayBiasedI16(patrolReplayDeltasActivityIndex), 16) {
		t.Fatal("split-index projection did not retain admitted active index 90")
	}
	if !bitRangeEqual(body, patrolReplayScenarioIdentifierBit, encodeReplayBiasedU8String("patrol_plains_com01", 40), 40*8) ||
		readMSBUintBits(body, patrolReplayGlobalActivityChecksumBit, 32) != uint64(patrolReplayPlainsAuxiliaryActivityChecksum) {
		t.Fatal("split-index projection lost the target scenario or auxiliary activity checksum")
	}
}

func TestRewriteReplayActivityAuthorityPayloadRejectsWrongShape(t *testing.T) {
	payload := mustDecodeReplayActivityAuthorityHex(t, replayPatrolDeltasAuthorityPayloadHex)
	body, _ := capturedSelectedAccountResponseBody(payload, 0x01)
	writeMSBUintBits(body, patrolReplayGlobalActivityChecksumBit, 32, 0)
	out, rewritten := rewriteReplayActivityAuthorityPayload(payload, ReplayActivityAuthorityOverridePatrolPlainsOasis)
	if rewritten || !bytes.Equal(out, payload) {
		t.Fatal("mutated carrier shape was accepted")
	}
}

func mustDecodeReplayActivityAuthorityHex(t *testing.T, value string) []byte {
	t.Helper()
	out, err := hex.DecodeString(value)
	if err != nil {
		t.Fatal(err)
	}
	return out
}
