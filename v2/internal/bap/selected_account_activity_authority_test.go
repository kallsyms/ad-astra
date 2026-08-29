package bap

import (
	"bytes"
	"encoding/binary"
	"math"
	"testing"
)

func TestRewriteVenusRosterFirstCharacterLevel(t *testing.T) {
	fixture, ok, err := LoadVenusMissionRosterGeneratedResponseFixture()
	if err != nil || !ok {
		t.Fatalf("load Venus roster fixture: ok=%v err=%v", ok, err)
	}
	original := append([]byte(nil), fixture.Payload...)
	out, rewritten := rewriteVenusRosterFirstCharacterLevel(fixture.Payload, 40)
	if !rewritten {
		t.Fatal("Venus roster level was not rewritten")
	}
	var wantInteger [4]byte
	var wantFloat [4]byte
	binary.BigEndian.PutUint32(wantInteger[:], 0x80000028)
	binary.BigEndian.PutUint32(wantFloat[:], math.Float32bits(40))
	if !bitRangeEqual(out, venusRosterFirstCharacterLevelBit, wantInteger[:], 32) ||
		!bitRangeEqual(out, venusRosterFirstCharacterLevelFloatBit, wantFloat[:], 32) ||
		!bitRangeEqual(out, venusRosterFirstCharacterLevelMaxBit, wantFloat[:], 32) {
		t.Fatal("projected roster level fields do not encode level 40")
	}
	if !bytes.Equal(fixture.Payload, original) {
		t.Fatal("roster projection mutated its input")
	}
	restored := append([]byte(nil), out...)
	writeBits(restored, venusRosterFirstCharacterLevelBit, venusRosterCapturedLevel10, 32)
	writeBits(restored, venusRosterFirstCharacterLevelFloatBit, venusRosterCapturedLevelFloat10, 32)
	writeBits(restored, venusRosterFirstCharacterLevelMaxBit, venusRosterCapturedLevelFloat10, 32)
	if !bytes.Equal(restored, original) {
		t.Fatal("roster projection changed bytes outside the three level fields")
	}
	if got, ok := rewriteVenusRosterFirstCharacterLevel(fixture.Payload, 41); ok || !bytes.Equal(got, fixture.Payload) {
		t.Fatal("out-of-range roster level was accepted")
	}
}

func TestRewriteVenusCharacterStateLevel(t *testing.T) {
	fixture, ok, err := LoadNamedResourceFixture(ResourceFixtureVenusMissionAckGateTwo)
	if err != nil || !ok {
		t.Fatalf("load Venus ack-gate fixture: ok=%v err=%v", ok, err)
	}
	original := append([]byte(nil), fixture.Payload...)
	out, rewritten, err := rewriteResourceListCharacterLevel(fixture.Payload, 40)
	if err != nil {
		t.Fatal(err)
	}
	if rewritten != 1 {
		list, parseErr := ParseResourceListPayload(fixture.Payload)
		if parseErr != nil {
			t.Fatalf("rewritten character-state rows = %d, parse fixture: %v", rewritten, parseErr)
		}
		for _, parent := range list.Parents {
			for _, child := range parent.Children {
				if child.Token == BAP7BTokenCharacterState {
					t.Logf("character-state key=%#x len=%d level@14a=%#x float@16b=%#x max@18c=%#x", child.Key, len(child.Body), readMSBUintBits(child.Body, venusCharacterStateLevelBit, 32), readMSBUintBits(child.Body, venusCharacterStateLevelFloatBit, 32), readMSBUintBits(child.Body, venusCharacterStateLevelMaxFloatBit, 32))
				}
			}
		}
		t.Fatalf("rewritten character-state rows = %d, want 1", rewritten)
	}
	list, err := ParseResourceListPayload(out)
	if err != nil {
		t.Fatal(err)
	}
	var body []byte
	for _, parent := range list.Parents {
		for _, child := range parent.Children {
			if child.Token == BAP7BTokenCharacterState && child.Key == selectedCharacterResourceKey && len(child.Body) == venusCharacterStateBodyLen {
				body = child.Body
			}
		}
	}
	if body == nil {
		t.Fatal("projected Venus character-state body is missing")
	}
	var wantInteger [4]byte
	var wantFloat [4]byte
	binary.BigEndian.PutUint32(wantInteger[:], 0x80000028)
	binary.BigEndian.PutUint32(wantFloat[:], math.Float32bits(40))
	if !bitRangeEqual(body, venusCharacterStateLevelBit, wantInteger[:], 32) ||
		!bitRangeEqual(body, venusCharacterStateLevelFloatBit, wantFloat[:], 32) ||
		!bitRangeEqual(body, venusCharacterStateLevelMaxFloatBit, wantFloat[:], 32) {
		t.Fatal("projected character-state level fields do not encode level 40")
	}
	if !bytes.Equal(fixture.Payload, original) {
		t.Fatal("character-state projection mutated its input")
	}
}

func TestRewriteVenusGlobalActivityStateForDreadnaught(t *testing.T) {
	fixture, ok, err := LoadSelectedAccountBurstFixture(SAFixtureVenusMissionHeartbeatOne)
	if err != nil || !ok {
		t.Fatalf("load Venus heartbeat fixture: ok=%v err=%v", ok, err)
	}

	original := make([]SelectedAccountResponse, len(fixture.Responses))
	copy(original, fixture.Responses)
	out, rewritten := rewriteVenusGlobalActivityStateForDreadnaught(fixture.Responses)
	if rewritten != 1 {
		t.Fatalf("rewritten global activity rows = %d, want 1", rewritten)
	}

	var got SelectedAccountResponse
	for _, response := range out {
		if response.RowKind == SAGlobalActivityState {
			got = response
			break
		}
	}
	if len(got.Body) != venusGlobalActivityStateBodyLen {
		t.Fatalf("projected global activity body len = %d, want %d", len(got.Body), venusGlobalActivityStateBodyLen)
	}
	assertSelectedAccountBitsEqual(t, got.Body, venusActivityDescriptorResolvedIndexBit, dreadnaughtPatrolIndex91, 16, "descriptor activity index")
	assertSelectedAccountBitsEqual(t, got.Body, venusActivityDescriptorIdentifierBit, dreadnaughtPatrolIdentifier, 40*8, "descriptor identifier")
	assertSelectedAccountBitsEqual(t, got.Body, venusActivityDescriptorIdentifierHashBit, dreadnaughtPatrolIdentifierHash, 32, "descriptor identifier hash")
	assertSelectedAccountBitsEqual(t, got.Body, venusActiveActivityIndexBit, dreadnaughtPatrolIndex91, 16, "active activity index")
	assertSelectedAccountBitsEqual(t, got.Body, venusScenarioIdentifierBit, dreadnaughtPatrolIdentifier, 40*8, "scenario identifier")

	for i := range fixture.Responses {
		if !bytes.Equal(fixture.Responses[i].Body, original[i].Body) {
			t.Fatalf("input response %d was mutated", i)
		}
	}
}

func TestRewriteVenusGlobalActivityStateForDreadnaughtRejectsDifferentScenario(t *testing.T) {
	fixture, ok, err := LoadSelectedAccountBurstFixture(SAFixtureVenusMissionHeartbeatOne)
	if err != nil || !ok {
		t.Fatalf("load Venus heartbeat fixture: ok=%v err=%v", ok, err)
	}
	responses := append([]SelectedAccountResponse(nil), fixture.Responses...)
	for i := range responses {
		if responses[i].RowKind != SAGlobalActivityState {
			continue
		}
		responses[i].Body = append([]byte(nil), responses[i].Body...)
		writeBits(responses[i].Body, venusScenarioIdentifierBit, encodeBiasedU8String("different_activity", 40), 40*8)
	}

	out, rewritten := rewriteVenusGlobalActivityStateForDreadnaught(responses)
	if rewritten != 0 {
		t.Fatalf("rewritten mismatched global activity rows = %d, want 0", rewritten)
	}
	for i := range responses {
		if !bytes.Equal(out[i].Body, responses[i].Body) {
			t.Fatalf("mismatched response %d changed", i)
		}
	}
}

func TestRewriteVenusGlobalActivityStateUsesPortableIshtarIdentity(t *testing.T) {
	fixture, ok, err := LoadSelectedAccountBurstFixture(SAFixtureVenusMissionHeartbeatOne)
	if err != nil || !ok {
		t.Fatalf("load Venus heartbeat fixture: ok=%v err=%v", ok, err)
	}
	out, rewritten := rewriteVenusGlobalActivityStatePortable(
		fixture.Responses,
		venusIshtarActivityIdentifier,
		venusIshtarActivityIdentifierHash,
		venusIshtarActivityIndex,
	)
	if rewritten != 1 {
		t.Fatalf("rewritten global activity rows = %d, want 1", rewritten)
	}
	got, ok := selectedAccountResponseOfKind(out, SAGlobalActivityState)
	if !ok {
		t.Fatal("portable Ishtar projection has no global activity row")
	}
	wantIdentifier := encodeBiasedU8String(venusIshtarActivityIdentifier, 40)
	wantHash := []byte{0x6d, 0x4a, 0x34, 0xf4}
	assertSelectedAccountBitsEqual(t, got.Body, venusActivityDescriptorResolvedIndexBit, venusResolvedActivityIndex184, 16, "descriptor activity index")
	assertSelectedAccountBitsEqual(t, got.Body, venusActivityDescriptorIdentifierBit, wantIdentifier, 40*8, "descriptor identifier")
	assertSelectedAccountBitsEqual(t, got.Body, venusActivityDescriptorIdentifierHashBit, wantHash, 32, "descriptor identifier hash")
	assertSelectedAccountBitsEqual(t, got.Body, venusActiveActivityIndexBit, venusResolvedActivityIndex184, 16, "active activity index")
	assertSelectedAccountBitsEqual(t, got.Body, venusScenarioIdentifierBit, wantIdentifier, 40*8, "scenario identifier")
}

func TestRewriteVenusGlobalActivityStateForPatrolPlainsOasis(t *testing.T) {
	venus, ok, err := LoadSelectedAccountBurstFixture(SAFixtureVenusMissionHeartbeatOne)
	if err != nil || !ok {
		t.Fatalf("load Venus heartbeat fixture: ok=%v err=%v", ok, err)
	}
	carrier, ok, err := LoadMarsPatrolGlobalActivityStateBody()
	if err != nil || !ok {
		t.Fatalf("load Mars patrol activity-state carrier: ok=%v err=%v", ok, err)
	}
	if !isCapturedPatrolDeltasGlobalActivityState(carrier) {
		t.Fatal("captured Mars patrol row failed its source-shape guard")
	}

	out, rewritten := rewriteVenusGlobalActivityStateForPatrolPlainsOasis(venus.Responses, carrier, patrolPlainsActivityIndex)
	if rewritten != 1 {
		t.Fatalf("rewritten global activity rows = %d, want 1", rewritten)
	}
	got, ok := selectedAccountResponseOfKind(out, SAGlobalActivityState)
	if !ok {
		t.Fatal("patrol-plains projection has no global activity row")
	}
	if len(got.Body) != patrolPlainsGlobalActivityStateBodyLen {
		t.Fatalf("projected global activity body len = %d, want %d", len(got.Body), patrolPlainsGlobalActivityStateBodyLen)
	}
	if value := readMSBUintBits(got.Body, globalActivityBubbleCountBit, 32); value != 0x8000001d {
		t.Fatalf("bubble count = %#x, want biased 29", value)
	}
	for i := 0; i < 64; i++ {
		want := uint64(0x7f)
		if i < patrolPlainsBubbleCount {
			want = 0x80
		}
		if value := readMSBUintBits(got.Body, globalActivityBubbleSelectorsBit+i*8, 8); value != want {
			t.Fatalf("bubble selector %d = %#x, want %#x", i, value, want)
		}
	}
	if value := readMSBUintBits(got.Body, globalActivityInsertionPointBit, 10); value != patrolPlainsOasisInsertionPoint+1 {
		t.Fatalf("Oasis insertion point = %#x, want biased %d", value, patrolPlainsOasisInsertionPoint)
	}
	if value := readMSBUintBits(got.Body, globalActivitySpawnHashBit, 32); value != uint64(patrolPlainsOasisSpawnHash) {
		t.Fatalf("Oasis spawn hash = %#x, want %#x", value, patrolPlainsOasisSpawnHash)
	}
	if value := readMSBUintBits(got.Body, globalActivityChecksumBit, 32); value != uint64(patrolPlainsPrimaryActivityChecksum) {
		t.Fatalf("Plains activity checksum = %#x, want %#x", value, patrolPlainsPrimaryActivityChecksum)
	}
	if value := readMSBUintBits(got.Body, patrolActivityVariableCountBit, 6); value != patrolPlainsActivityVariableCount {
		t.Fatalf("activity variable count = %d, want %d", value, patrolPlainsActivityVariableCount)
	}
	if value := readMSBUintBits(got.Body, patrolPlainsDescriptorControlBit, 3); value != 2 {
		t.Fatalf("descriptor control = %#x, want target-specific biased value 2", value)
	}
	if value := readMSBUintBits(got.Body, 0x2b4, 32); value != 0x06e8f892 {
		t.Fatalf("first target variable key = %#x, want first_play", value)
	}
	wantIndex := encodeBiasedI16(patrolPlainsActivityIndex)
	assertSelectedAccountBitsEqual(t, got.Body, patrolPlainsDescriptorResolvedIndexBit, wantIndex, 16, "descriptor activity index")
	assertSelectedAccountBitsEqual(t, got.Body, patrolPlainsDescriptorIdentifierBit, encodeBiasedU8String(patrolPlainsActivityIdentifier, 40), 40*8, "named residual patrol descriptor identifier")
	var descriptorHash [4]byte
	binary.BigEndian.PutUint32(descriptorHash[:], patrolPlainsActivityIdentifierHash)
	assertSelectedAccountBitsEqual(t, got.Body, patrolPlainsDescriptorIdentifierHashBit, descriptorHash[:], 32, "named residual patrol descriptor hash")
	assertSelectedAccountBitsEqual(t, got.Body, patrolPlainsActiveActivityIndexBit, wantIndex, 16, "active Mars patrol node")
	assertSelectedAccountBitsEqual(t, got.Body, patrolPlainsScenarioIdentifierBit, encodeBiasedU8String(patrolPlainsActivityIdentifier, 40), 40*8, "patrol-plains scenario identifier")
	if bytes.Contains(got.Body, venusIshtarScenarioIdentifier) {
		t.Fatal("projected patrol state still contains the Ishtar scenario identifier")
	}
}

func TestRewriteVenusGlobalActivityStateForPatrolPlainsOasisRejectsMutatedCarrier(t *testing.T) {
	venus, ok, err := LoadSelectedAccountBurstFixture(SAFixtureVenusMissionHeartbeatOne)
	if err != nil || !ok {
		t.Fatalf("load Venus heartbeat fixture: ok=%v err=%v", ok, err)
	}
	carrier, ok, err := LoadMarsPatrolGlobalActivityStateBody()
	if err != nil || !ok {
		t.Fatalf("load Mars patrol activity-state carrier: ok=%v err=%v", ok, err)
	}
	writeMSBUintBits(carrier, globalActivityChecksumBit, 32, 0)
	out, rewritten := rewriteVenusGlobalActivityStateForPatrolPlainsOasis(venus.Responses, carrier, patrolPlainsActivityIndex)
	if rewritten != 0 || !selectedAccountResponsesEqual(out, venus.Responses) {
		t.Fatal("mutated patrol carrier was accepted")
	}
}

func TestSessionProjectsDreadnaughtAuthorityOnlyDuringWorldMission(t *testing.T) {
	fixture, ok, err := LoadSelectedAccountBurstFixture(SAFixtureVenusMissionHeartbeatOne)
	if err != nil || !ok {
		t.Fatalf("load Venus heartbeat fixture: ok=%v err=%v", ok, err)
	}
	session := &Session{
		server: &Server{ActivityAuthorityOverride: ActivityAuthorityOverrideDreadnaughtPatrol},
	}
	if got := session.projectSelectedAccountActivityAuthority(fixture.Responses); !selectedAccountResponsesEqual(got, fixture.Responses) {
		t.Fatal("authority projection changed a non-world session")
	}
	session.worldMissionSelected = true
	got := session.projectSelectedAccountActivityAuthority(fixture.Responses)
	if selectedAccountResponsesEqual(got, fixture.Responses) {
		t.Fatal("authority projection did not change an active world-mission session")
	}
}

func TestSessionProjectsPatrolPlainsAuthorityDuringCosmodromePatrolSelection(t *testing.T) {
	fixture, ok, err := LoadSelectedAccountBurstFixture(SAFixtureTowerSoloHeartbeatOne)
	if err != nil || !ok {
		t.Fatalf("load Tower heartbeat fixture: ok=%v err=%v", ok, err)
	}
	session := &Session{
		server: &Server{ActivityAuthorityOverride: ActivityAuthorityOverridePatrolPlainsOasis},
	}
	if got := session.projectSelectedAccountActivityAuthority(fixture.Responses); !selectedAccountResponsesEqual(got, fixture.Responses) {
		t.Fatal("patrol-plains authority changed an unselected Cosmodrome carrier")
	}
	session.cosmodromePatrolSelected = true
	got := session.projectSelectedAccountActivityAuthority(fixture.Responses)
	global, ok := selectedAccountResponseOfKind(got, SAGlobalActivityState)
	if !ok || len(global.Body) != patrolPlainsGlobalActivityStateBodyLen {
		t.Fatalf("Cosmodrome-carried patrol-plains state: ok=%v len=%d", ok, len(global.Body))
	}
	assertSelectedAccountBitsEqual(t, global.Body, patrolPlainsActiveActivityIndexBit, encodeBiasedI16(patrolPlainsActivityIndex), 16, "active Plains activity index")
	assertSelectedAccountBitsEqual(t, global.Body, patrolPlainsScenarioIdentifierBit, encodeBiasedU8String(patrolPlainsActivityIdentifier, 40), 40*8, "Plains scenario identifier")
}

func TestSessionStagesPatrolPlainsAuthorityUntilWorldSocket(t *testing.T) {
	fixture, ok, err := LoadSelectedAccountBurstFixture(SAFixtureVenusMissionHeartbeatOne)
	if err != nil || !ok {
		t.Fatalf("load Venus heartbeat fixture: ok=%v err=%v", ok, err)
	}
	session := &Session{
		server:               &Server{ActivityAuthorityOverride: ActivityAuthorityOverridePatrolPlainsOasisStaged},
		worldMissionSelected: true,
	}

	primary := session.projectSelectedAccountActivityAuthority(fixture.Responses)
	primaryGlobal, ok := selectedAccountResponseOfKind(primary, SAGlobalActivityState)
	if !ok {
		t.Fatal("staged primary projection has no global activity row")
	}
	if len(primaryGlobal.Body) != venusGlobalActivityStateBodyLen {
		t.Fatalf("staged primary body len = %d, want Venus carrier len %d", len(primaryGlobal.Body), venusGlobalActivityStateBodyLen)
	}
	assertSelectedAccountBitsEqual(t, primaryGlobal.Body, venusActivityDescriptorResolvedIndexBit, encodeBiasedI16(patrolPlainsActivityIndex), 16, "staged primary descriptor index")
	assertSelectedAccountBitsEqual(t, primaryGlobal.Body, venusScenarioIdentifierBit, encodeBiasedU8String(patrolPlainsActivityIdentifier, 40), 40*8, "staged primary scenario identifier")

	session.worldMissionSecondaryActivity = true
	world := session.projectSelectedAccountActivityAuthority(fixture.Responses)
	worldGlobal, ok := selectedAccountResponseOfKind(world, SAGlobalActivityState)
	if !ok {
		t.Fatal("staged world projection has no global activity row")
	}
	if len(worldGlobal.Body) != patrolPlainsGlobalActivityStateBodyLen {
		t.Fatalf("staged world body len = %d, want Oasis state len %d", len(worldGlobal.Body), patrolPlainsGlobalActivityStateBodyLen)
	}
	if value := readMSBUintBits(worldGlobal.Body, globalActivityChecksumBit, 32); value != uint64(patrolPlainsPrimaryActivityChecksum) {
		t.Fatalf("staged world activity checksum = %#x, want %#x", value, patrolPlainsPrimaryActivityChecksum)
	}
}

func TestSessionProjectsPatrolPlainsForcedDestinationWithoutCatalogIndex(t *testing.T) {
	fixture, ok, err := LoadSelectedAccountBurstFixture(SAFixtureTowerSoloHeartbeatOne)
	if err != nil || !ok {
		t.Fatalf("load Tower heartbeat fixture: ok=%v err=%v", ok, err)
	}
	session := &Session{
		server:                   &Server{ActivityAuthorityOverride: ActivityAuthorityOverridePatrolPlainsOasisForced},
		cosmodromePatrolSelected: true,
	}
	got := session.projectSelectedAccountActivityAuthority(fixture.Responses)
	global, ok := selectedAccountResponseOfKind(got, SAGlobalActivityState)
	if !ok || len(global.Body) != patrolPlainsGlobalActivityStateBodyLen {
		t.Fatalf("forced-destination patrol-plains state: ok=%v len=%d", ok, len(global.Body))
	}
	absent := encodeBiasedI16(-1)
	assertSelectedAccountBitsEqual(t, global.Body, patrolPlainsDescriptorResolvedIndexBit, absent, 16, "absent descriptor activity index")
	assertSelectedAccountBitsEqual(t, global.Body, patrolPlainsActiveActivityIndexBit, absent, 16, "absent active activity index")
	assertSelectedAccountBitsEqual(t, global.Body, patrolPlainsDescriptorIdentifierBit, encodeBiasedU8String(patrolPlainsActivityIdentifier, 40), 40*8, "named activity identifier")
	var identifierHash [4]byte
	binary.BigEndian.PutUint32(identifierHash[:], patrolPlainsActivityIdentifierHash)
	assertSelectedAccountBitsEqual(t, global.Body, patrolPlainsDescriptorIdentifierHashBit, identifierHash[:], 32, "named activity identifier hash")
	assertSelectedAccountBitsEqual(t, global.Body, patrolPlainsScenarioIdentifierBit, encodeBiasedU8String(patrolPlainsActivityIdentifier, 40), 40*8, "named scenario identifier")
}

func TestSessionProjectsPatrolPlainsSplitDescriptorAndActiveIndices(t *testing.T) {
	fixture, ok, err := LoadSelectedAccountBurstFixture(SAFixtureVenusMissionHeartbeatOne)
	if err != nil || !ok {
		t.Fatalf("load Venus heartbeat fixture: ok=%v err=%v", ok, err)
	}
	session := &Session{
		server:               &Server{ActivityAuthorityOverride: ActivityAuthorityOverridePatrolPlainsOasisSplitIndex},
		worldMissionSelected: true,
	}
	got := session.projectSelectedAccountActivityAuthority(fixture.Responses)
	global, ok := selectedAccountResponseOfKind(got, SAGlobalActivityState)
	if !ok || len(global.Body) != patrolPlainsGlobalActivityStateBodyLen {
		t.Fatalf("split-index global state: ok=%v len=%d", ok, len(global.Body))
	}
	assertSelectedAccountBitsEqual(t, global.Body, patrolPlainsDescriptorResolvedIndexBit, encodeBiasedI16(patrolPlainsActivityIndex), 16, "Plains descriptor index")
	assertSelectedAccountBitsEqual(t, global.Body, patrolPlainsActiveActivityIndexBit, encodeBiasedI16(patrolPlainsCosmodromeAccessActivityIndex), 16, "Cosmodrome admission index")
	assertSelectedAccountBitsEqual(t, global.Body, patrolPlainsScenarioIdentifierBit, encodeBiasedU8String(patrolPlainsActivityIdentifier, 40), 40*8, "Plains scenario identifier")
}

func TestDreadnaughtActivityAuthorityTargets(t *testing.T) {
	want := map[string]activityAuthorityTarget{
		ActivityAuthorityOverrideDreadnaughtTouchdown: {"mission_touchdown", 0x368a1501, 272},
		ActivityAuthorityOverrideDreadnaughtPatrol:    {"hiveship_patrols_1", 0xbdb85af5, 91},
	}
	if len(dreadnaughtActivityAuthorityTargets) != len(want) {
		t.Fatalf("Dreadnaught authority target count = %d, want %d", len(dreadnaughtActivityAuthorityTargets), len(want))
	}
	for mode, target := range want {
		if got := dreadnaughtActivityAuthorityTargets[mode]; got != target {
			t.Errorf("target %q = %#v, want %#v", mode, got, target)
		}
		if !IsKnownActivityAuthorityOverride(mode) {
			t.Errorf("target %q rejected by validation", mode)
		}
	}
	if IsKnownActivityAuthorityOverride("dreadnaught-destroyer") {
		t.Fatal("unvalidated package-local Dreadnaught alias was accepted")
	}
}

func TestPatrolPlainsMarsActivationOverrideIsKnownAndRetainsFinalPrep(t *testing.T) {
	if !IsKnownActivityAuthorityOverride(ActivityAuthorityOverridePatrolPlainsOasisMarsActivation) {
		t.Fatal("Mars activation override was rejected by validation")
	}
	if !isPatrolPlainsOasisMarsActivationOverride(ActivityAuthorityOverridePatrolPlainsOasisMarsActivation) {
		t.Fatal("Mars activation override did not enable the early projection")
	}
	if !isPatrolPlainsOasisMarsPrepOverride(ActivityAuthorityOverridePatrolPlainsOasisMarsActivation) {
		t.Fatal("Mars activation override did not retain the final preparation projection")
	}
}

func TestRewriteVenusGlobalActivityStateUsesDreadnaughtTouchdownNode272(t *testing.T) {
	fixture, ok, err := LoadSelectedAccountBurstFixture(SAFixtureVenusMissionHeartbeatOne)
	if err != nil || !ok {
		t.Fatalf("load Venus heartbeat fixture: ok=%v err=%v", ok, err)
	}
	target := dreadnaughtActivityAuthorityTargets[ActivityAuthorityOverrideDreadnaughtTouchdown]
	out, rewritten := rewriteVenusGlobalActivityStatePortable(
		fixture.Responses,
		target.identifier,
		target.identifierHash,
		target.activityIndex,
	)
	if rewritten != 1 {
		t.Fatalf("rewritten global activity rows = %d, want 1", rewritten)
	}
	got, ok := selectedAccountResponseOfKind(out, SAGlobalActivityState)
	if !ok {
		t.Fatal("touchdown projection has no global activity row")
	}
	wantIndex := encodeBiasedI16(272)
	wantIdentifier := encodeBiasedU8String("mission_touchdown", 40)
	wantHash := []byte{0x36, 0x8a, 0x15, 0x01}
	assertSelectedAccountBitsEqual(t, got.Body, venusActivityDescriptorResolvedIndexBit, wantIndex, 16, "descriptor activity index")
	assertSelectedAccountBitsEqual(t, got.Body, venusActivityDescriptorIdentifierBit, wantIdentifier, 40*8, "descriptor identifier")
	assertSelectedAccountBitsEqual(t, got.Body, venusActivityDescriptorIdentifierHashBit, wantHash, 32, "descriptor identifier hash")
	assertSelectedAccountBitsEqual(t, got.Body, venusActiveActivityIndexBit, wantIndex, 16, "active activity index")
	assertSelectedAccountBitsEqual(t, got.Body, venusScenarioIdentifierBit, wantIdentifier, 40*8, "scenario identifier")
}

func assertSelectedAccountBitsEqual(t *testing.T, body []byte, bitOffset int, want []byte, bitCount int, label string) {
	t.Helper()
	got := extractBits(body, bitOffset, bitCount)
	if !bytes.Equal(got, want) {
		t.Fatalf("%s = %x, want %x", label, got, want)
	}
}

func selectedAccountResponsesEqual(a, b []SelectedAccountResponse) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Context != b[i].Context || a[i].Variant != b[i].Variant ||
			a[i].ServiceToken != b[i].ServiceToken || a[i].RowKind != b[i].RowKind ||
			!bytes.Equal(a[i].Body, b[i].Body) {
			return false
		}
	}
	return true
}
