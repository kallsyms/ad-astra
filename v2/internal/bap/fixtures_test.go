package bap

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"strings"
	"testing"
)

func TestPrimaryTowerFixtureSourcesUseNoPeerGoldCapture(t *testing.T) {
	assertGoldSource := func(name, source string) {
		t.Helper()
		if source != towerSoloGoldFixtureSource {
			t.Fatalf("%s source = %q, want %q", name, source, towerSoloGoldFixtureSource)
		}
	}
	assertNotPeerfulTowerSource := func(name, source string) {
		t.Helper()
		if strings.Contains(source, "20260604-192525") {
			t.Fatalf("%s still uses peerful Tower capture %q", name, source)
		}
	}

	assertGoldSource("tower-solo-gold", towerSoloGoldFixtureSource)
	for name, def := range selectedAccountFixtureDefs {
		if strings.HasPrefix(name, "venus-20260728-") {
			if def.source != venusMissionFixtureSource {
				t.Fatalf("%s source = %q, want %q", name, def.source, venusMissionFixtureSource)
			}
			continue
		}
		assertGoldSource(name, def.source)
	}
	for _, def := range generatedResponseFixtureDefs {
		assertGoldSource(def.name, def.source)
	}
	for name, def := range retailPrefaceFixtureDefs {
		assertGoldSource(name, def.source)
	}
	for name, def := range directorActivityStatusFixtureDefs {
		if name == DirectorFixtureWorldMissionSubtype4 {
			if def.source != venusMissionFixtureSource {
				t.Fatalf("%s source = %q, want %q", name, def.source, venusMissionFixtureSource)
			}
			continue
		}
		assertGoldSource(name, def.source)
	}
	assertGoldSource(DefaultCharacterInventoryFixtureName, defaultCharacterInventoryFixtureSource)
	assertGoldSource(BootstrapResourceFixtureName, bootstrapResourceFixtureSource)
	for name, def := range resourceFixtureDefs {
		if strings.HasPrefix(name, "create-warlock-") {
			if def.sourcePath != createCharacterFixtureSource {
				t.Fatalf("%s source = %q, want %q", name, def.sourcePath, createCharacterFixtureSource)
			}
			continue
		}
		if strings.HasPrefix(name, "moon-unlocked-") {
			if def.sourcePath != moonUnlockedInventoryFixtureSource {
				t.Fatalf("%s source = %q, want %q", name, def.sourcePath, moonUnlockedInventoryFixtureSource)
			}
			continue
		}
		if strings.HasPrefix(name, "moon-worldsgrave-") {
			if def.sourcePath != moonWorldsGraveInventoryFixtureSource {
				t.Fatalf("%s source = %q, want %q", name, def.sourcePath, moonWorldsGraveInventoryFixtureSource)
			}
			continue
		}
		if strings.HasPrefix(name, "venus-20260728-") {
			if def.sourcePath != venusMissionInventoryFixtureSource {
				t.Fatalf("%s source = %q, want %q", name, def.sourcePath, venusMissionInventoryFixtureSource)
			}
			continue
		}
		if strings.HasPrefix(name, "reef-20260731-") || strings.HasPrefix(name, "reef-20260730-") {
			want := reefUnlockedInventoryFixtureSource
			if strings.HasPrefix(name, "reef-20260730-") {
				want = reefPreUnlockInventoryFixtureSource
			}
			if def.sourcePath != want {
				t.Fatalf("%s source = %q, want %q", name, def.sourcePath, want)
			}
			continue
		}
		assertGoldSource(name, def.sourcePath)
	}

	assertNotPeerfulTowerSource(fallbackCharacterInventoryFixtureName, fallbackCharacterInventoryFixtureSource)
	for name, def := range activityStateFixtureDefs {
		assertNotPeerfulTowerSource(name, def.source)
	}
}

func TestSelectedAccountLargeOpaqueRowsStayFixtureBacked(t *testing.T) {
	found := make(map[SelectedAccountKind]int)
	for name, def := range selectedAccountFixtureDefs {
		if strings.HasPrefix(name, "venus-20260728-") {
			continue
		}
		if def.source != towerSoloGoldFixtureSource {
			t.Fatalf("%s source = %q, want %q", name, def.source, towerSoloGoldFixtureSource)
		}
		fixture, ok, err := LoadSelectedAccountBurstFixture(name)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if !ok {
			t.Fatalf("%s not loaded", name)
		}
		for _, response := range fixture.Responses {
			if !selectedAccountLargeOpaqueRowKinds[response.RowKind] {
				continue
			}
			found[response.RowKind]++
			if len(response.Body) == 0 {
				t.Fatalf("%s row kind %#x has empty fixture body", name, response.RowKind)
			}
		}
	}

	requiredInTowerSoloGold := []SelectedAccountKind{
		0x00,
		0x01,
		0x02,
		0x04,
		0x05,
		0x12,
		0x17,
	}
	for _, kind := range requiredInTowerSoloGold {
		if found[kind] == 0 {
			t.Fatalf("selected-account row kind %#x was not fixture-backed in tower-solo-gold fixtures", kind)
		}
	}

	req := SelectedAccountRequest{Variant: DefaultSelectedAccountVariant, Kind: SelectedAccountKind(0xff)}
	resp := newSelectedAccountMinimalStatusResponse(req)
	if resp.RowKind != 0x05 || len(resp.Body) != 6 {
		t.Fatalf("synthetic selected-account fallback = kind %#x len %d", resp.RowKind, len(resp.Body))
	}
	if selectedAccountLargeOpaqueRowKinds[resp.RowKind] && len(resp.Body) > 6 {
		t.Fatal("synthetic fallback emitted a large opaque selected-account row")
	}
}

func TestLoadSelectedAccountBurstFixture(t *testing.T) {
	fixture, ok, err := LoadSelectedAccountBurstFixture(SAFixtureTowerSoloSetup)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("selected-account setup fixture not loaded")
	}
	if fixture.Name != SAFixtureTowerSoloSetup ||
		fixture.SourcePath != towerSoloGoldFixtureSource ||
		fixture.ConnIndex != 0 ||
		fixture.RequestContext != 3 ||
		fixture.RequestKind != SAJoinRequest ||
		fixture.RequestBodyLen != 238 ||
		fixture.CapturedFrameOrder != 269 {
		t.Fatalf("selected-account fixture metadata = %+v", fixture)
	}
	if len(fixture.Responses) != 4 {
		t.Fatalf("selected-account setup response count = %d, want 4", len(fixture.Responses))
	}
	wantKinds := []SelectedAccountKind{0x04, 0x05, 0x00, 0x0b}
	wantLens := []int{398, 261, 1536, 7297}
	wantContexts := []uint32{0, 1, 2, 3}
	for i := range wantKinds {
		if fixture.Responses[i].RowKind != wantKinds[i] || len(fixture.Responses[i].Body) != wantLens[i] {
			t.Fatalf("response %d = kind %#x len %d", i, fixture.Responses[i].RowKind, len(fixture.Responses[i].Body))
		}
		if fixture.Responses[i].Context != wantContexts[i] {
			t.Fatalf("response %d context = %d, want %d", i, fixture.Responses[i].Context, wantContexts[i])
		}
	}
}

func TestLoadVenusMissionSelectedAccountFixtures(t *testing.T) {
	tests := []struct {
		name       string
		frameOrder int
		context    uint32
		kind       SelectedAccountKind
		kinds      []SelectedAccountKind
		lens       []int
	}{
		{
			name:       SAFixtureVenusMissionSetup,
			frameOrder: 13812,
			context:    3,
			kind:       SAJoinRequest,
			kinds:      []SelectedAccountKind{0x04, 0x05, 0x00, 0x0b},
			lens:       []int{398, 261, 1536, 7297},
		},
		{
			name:       SAFixtureVenusMissionHeartbeatOne,
			frameOrder: 13826,
			context:    5,
			kind:       SASendClientHeartbeat,
			kinds:      []SelectedAccountKind{0x01, 0x02, 0x05},
			lens:       []int{342, 5, 339},
		},
		{
			name:       SAFixtureVenusMissionHeartbeatTwo,
			frameOrder: 13829,
			context:    8,
			kind:       SASendClientHeartbeat,
			kinds:      []SelectedAccountKind{0x05, 0x01, 0x02, 0x0b, 0x01, 0x02, 0x12},
			lens:       []int{6736, 342, 5, 26, 342, 5, 62},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fixture, ok, err := LoadSelectedAccountBurstFixture(tc.name)
			if err != nil {
				t.Fatal(err)
			}
			if !ok {
				t.Fatal("fixture not loaded")
			}
			if fixture.CapturedFrameOrder != tc.frameOrder ||
				fixture.RequestContext != tc.context ||
				fixture.RequestKind != tc.kind {
				t.Fatalf("fixture metadata = %+v", fixture)
			}
			if len(fixture.Responses) != len(tc.kinds) {
				t.Fatalf("response count = %d, want %d", len(fixture.Responses), len(tc.kinds))
			}
			for i := range tc.kinds {
				if fixture.Responses[i].RowKind != tc.kinds[i] || len(fixture.Responses[i].Body) != tc.lens[i] {
					t.Fatalf("response %d = kind %#x len %d", i, fixture.Responses[i].RowKind, len(fixture.Responses[i].Body))
				}
			}
		})
	}
}

func TestVenusMissionUsesRPCS3CompatibleSharedJoinSetup(t *testing.T) {
	req := SelectedAccountRequest{Kind: SAJoinRequest}
	if got := selectedAccountVenusFixtureNameForRequest(req, 1); got != SAFixtureTowerSoloSetup {
		t.Fatalf("Venus join fixture = %q, want shared RPCS3-compatible %q", got, SAFixtureTowerSoloSetup)
	}
}

func TestSelectedAccountFixtureLiveTokenRewrite(t *testing.T) {
	fixture, ok, err := LoadSelectedAccountBurstFixture(SAFixtureTowerSoloHeartbeatOne)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("selected-account heartbeat fixture not loaded")
	}
	var liveToken [8]byte
	copy(liveToken[:], []byte{1, 2, 3, 4, 5, 6, 7, 8})
	responses := fixture.ResponsesForLiveToken(liveToken)
	if len(responses) != 3 {
		t.Fatalf("heartbeat response count = %d, want 3", len(responses))
	}
	for i, response := range responses {
		if got := hex.EncodeToString(response.ServiceToken[:]); got != "0102030405060708" {
			t.Fatalf("response %d token = %s", i, got)
		}
		payload := response.Marshal()
		parsed, err := ParseSelectedAccountResponse(payload)
		if err != nil {
			t.Fatal(err)
		}
		if parsed.RowKind != response.RowKind || len(parsed.Body) != len(response.Body) {
			t.Fatalf("roundtrip response %d = kind %#x len %d", i, parsed.RowKind, len(parsed.Body))
		}
	}
}

func TestSelectedAccountHeartbeatFixtureResolutionUsesNormalizedBody(t *testing.T) {
	fixture := loadSelectedAccountBurstFixtureForTest(t, SAFixtureTowerSoloHeartbeatOne)
	req, err := ParseSelectedAccountRequest(fixture.CapturedRequestPayload)
	if err != nil {
		t.Fatal(err)
	}
	if got := selectedAccountFixtureNameForRequest(req, 1, fixture.CapturedRequestPayload); got != SAFixtureTowerSoloHeartbeatOne {
		t.Fatalf("heartbeat fixture = %q, want %q", got, SAFixtureTowerSoloHeartbeatOne)
	}

	livePayload := append([]byte(nil), fixture.CapturedRequestPayload...)
	copy(livePayload[0:8], []byte{1, 2, 3, 4, 5, 6, 7, 8})
	if got := selectedAccountFixtureNameForRequest(req, 1, livePayload); got != SAFixtureTowerSoloHeartbeatOne {
		t.Fatalf("heartbeat fixture with live token = %q, want %q", got, SAFixtureTowerSoloHeartbeatOne)
	}

	bodyStart := selectedAccountRequestBodyOffset
	for _, span := range selectedAccountHeartbeatDynamicSpans {
		for i := bodyStart + span[0]; i < bodyStart+span[1] && i < len(livePayload)-4; i++ {
			livePayload[i] ^= 0xa5
		}
	}
	if got := selectedAccountFixtureNameForRequest(req, 1, livePayload); got != SAFixtureTowerSoloHeartbeatOne {
		t.Fatalf("heartbeat fixture with dynamic span drift = %q, want %q", got, SAFixtureTowerSoloHeartbeatOne)
	}

	stablePayload := append([]byte(nil), livePayload...)
	stablePayload[bodyStart+525] ^= 0x01
	if got := selectedAccountFixtureNameForRequest(req, 1, stablePayload); got != "" {
		t.Fatalf("heartbeat fixture with stable byte drift = %q, want none", got)
	}

	word0Payload := append([]byte(nil), fixture.CapturedRequestPayload...)
	word0Payload[bodyStart+3] ^= 0x01
	if got := selectedAccountFixtureNameForRequest(req, 1, word0Payload); got != "" {
		t.Fatalf("heartbeat fixture with word0 drift = %q, want none", got)
	}

	trailerPayload := append([]byte(nil), fixture.CapturedRequestPayload...)
	trailerPayload[len(trailerPayload)-1] ^= 0x01
	if got := selectedAccountFixtureNameForRequest(req, 1, trailerPayload); got != "" {
		t.Fatalf("heartbeat fixture with trailer drift = %q, want none", got)
	}
}

func TestSelectedAccountSetupZeroIdentityRewrite(t *testing.T) {
	fixture, ok, err := LoadSelectedAccountBurstFixture(SAFixtureTowerSoloSetup)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("selected-account setup fixture not loaded")
	}
	livePayload := append([]byte(nil), fixture.CapturedRequestPayload...)
	if len(livePayload) < 41 {
		t.Fatalf("setup request payload too short: %d", len(livePayload))
	}
	capturedIdentity := append([]byte(nil), livePayload[33:41]...)
	if bytes.Equal(capturedIdentity, make([]byte, len(capturedIdentity))) {
		t.Fatal("captured setup identity span is already zero")
	}
	clear(livePayload[33:41])

	responses := fixture.ResponsesForLiveRequest(livePayload)
	if len(responses) != len(fixture.Responses) {
		t.Fatalf("response count = %d, want %d", len(responses), len(fixture.Responses))
	}
	for i, response := range responses {
		if bytes.Contains(response.Body, capturedIdentity) {
			t.Fatalf("response %d still contains captured setup identity %x", i, capturedIdentity)
		}
	}
}

func TestSelectedAccountJoinResultMirrorsCompleteLiveSetup(t *testing.T) {
	fixture, ok, err := LoadSelectedAccountBurstFixture(SAFixtureVenusMissionSetup)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("Venus selected-account setup fixture not loaded")
	}
	livePayload := append([]byte(nil), fixture.CapturedRequestPayload...)
	// These opaque setup fields are outside the older narrow identity-span
	// projector but are part of the kind-0x04 join-result request echo.
	for _, offset := range []int{0x57, 0x6d, 0x72, 0xca} {
		livePayload[offset] ^= 0x5a
	}
	responses := fixture.ResponsesForLiveRequest(livePayload)
	var joinResult *SelectedAccountResponse
	for i := range responses {
		if responses[i].RowKind == 0x04 {
			joinResult = &responses[i]
			break
		}
	}
	if joinResult == nil {
		t.Fatal("Venus setup fixture has no kind-0x04 join result")
	}
	wantMirror := livePayload[selectedAccountRequestBodyOffset+4:]
	if len(joinResult.Body) < len(wantMirror) ||
		!bytes.Equal(joinResult.Body[:len(wantMirror)], wantMirror) {
		t.Fatal("kind-0x04 response does not mirror the complete live setup request")
	}
}

func TestSelectedAccountSetupRewriteAppliesToLaterHeartbeatStatus(t *testing.T) {
	setup, ok, err := LoadSelectedAccountBurstFixture(SAFixtureTowerSoloSetup)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("selected-account setup fixture not loaded")
	}
	heartbeat, ok, err := LoadSelectedAccountBurstFixture(SAFixtureTowerSoloHeartbeatOne)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("selected-account heartbeat fixture not loaded")
	}

	var status SelectedAccountResponse
	for _, response := range heartbeat.Responses {
		if response.RowKind == 0x05 && len(response.Body) == 115 {
			status = response
			break
		}
	}
	if len(status.Body) == 0 {
		t.Fatal("heartbeat fixture missing kind 0x05 len 115 status")
	}

	liveSetup := append([]byte(nil), setup.CapturedRequestPayload...)
	bodyLen, ok := selectedAccountRequestDeclaredBodyLen(liveSetup)
	if !ok {
		t.Fatal("setup request missing body")
	}
	liveBody := liveSetup[17 : 17+bodyLen]
	if len(liveBody) < 0xe8 {
		t.Fatalf("setup request body len = %d, want at least 0xe8", len(liveBody))
	}
	capturedBodyLen, ok := selectedAccountRequestDeclaredBodyLen(setup.CapturedRequestPayload)
	if !ok {
		t.Fatal("captured setup request missing body")
	}
	capturedBody := setup.CapturedRequestPayload[17 : 17+capturedBodyLen]
	capturedSetupIdentity := append([]byte(nil), capturedBody[0x10:0x18]...)
	capturedPackedIdentityTail := append([]byte(nil), capturedBody[0xe2:0xe8]...)
	capturedBitIdentity := append([]byte(nil), capturedBody[0x10:0x16]...)
	if !bytes.Contains(status.Body, capturedSetupIdentity) || !bytes.Contains(status.Body, capturedPackedIdentityTail) {
		t.Fatal("heartbeat status fixture does not contain captured setup identity fields")
	}
	clear(liveBody[0x10:0x18])
	clear(liveBody[0xe0:0xe8])

	rewritten := rewriteSelectedAccountResponseWithSetup(status, setup.CapturedRequestPayload, liveSetup)
	if bytes.Contains(rewritten.Body, capturedSetupIdentity) {
		t.Fatalf("rewritten heartbeat status still contains captured setup identity %x", capturedSetupIdentity)
	}
	if bytes.Contains(rewritten.Body, capturedPackedIdentityTail) {
		t.Fatalf("rewritten heartbeat status still contains captured packed identity tail %x", capturedPackedIdentityTail)
	}
	if containsSelectedAccountBitPattern(rewritten.Body, capturedBitIdentity) {
		t.Fatalf("rewritten heartbeat status still contains captured identity bit pattern %x", capturedBitIdentity)
	}
	if got := rewritten.Body[0x0a:0x10]; !allZeroBytes(got) {
		t.Fatalf("heartbeat status packed identity span = %x, want zero", got)
	}
	if got := rewritten.Body[0x14:0x1c]; !allZeroBytes(got) {
		t.Fatalf("heartbeat status setup identity span = %x, want zero", got)
	}
	if got := rewritten.Body[0x54:0x5a]; !allZeroBytes(got) {
		t.Fatalf("heartbeat status tail identity span = %x, want zero", got)
	}
}

func TestSelectedAccountFixtureKindOrdinalCoverage(t *testing.T) {
	for key, name := range selectedAccountFixtureByKindOrdinal {
		if got := selectedAccountFixtureNameFor(key.kind, key.ordinal); got != name {
			t.Fatalf("fixture lookup kind %#x ordinal %d = %q, want %q", key.kind, key.ordinal, got, name)
		}
		fixture, ok, err := LoadSelectedAccountBurstFixture(name)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if !ok {
			t.Fatalf("%s not loaded", name)
		}
		if fixture.RequestKind != key.kind {
			t.Fatalf("%s request kind = %#x, want %#x", name, fixture.RequestKind, key.kind)
		}
		if len(fixture.Responses) == 0 {
			t.Fatalf("%s has no response burst", name)
		}
	}

	assertSelectedFixtureRows(t, SAFixtureTowerSoloAuthUpdate3,
		[]SelectedAccountKind{0x0b, 0x01, 0x02},
		[]int{1680, 302, 5},
	)
	assertSelectedFixtureRows(t, SAFixtureTowerSoloAuthUpdate4,
		[]SelectedAccountKind{0x05},
		[]int{10800},
	)
	assertSelectedFixtureRows(t, SAFixtureTowerSoloKind06_20,
		[]SelectedAccountKind{0x05, 0x0b},
		[]int{63, 1691},
	)
	assertSelectedFixtureRows(t, SAFixtureTowerSoloKind06_45,
		[]SelectedAccountKind{0x05},
		[]int{74},
	)
	assertSelectedFixtureRows(t, SAFixtureTowerSoloPeerLeave1,
		[]SelectedAccountKind{0x05, 0x0b, 0x17},
		[]int{103, 1701, 1538},
	)
}

func TestSelectedAccountFixtureResolutionRejectsCrossKindReplay(t *testing.T) {
	const unmappedKind SelectedAccountKind = 0x23
	for key, name := range selectedAccountFixtureByKindOrdinal {
		fixture := loadSelectedAccountBurstFixtureForTest(t, name)
		req, err := ParseSelectedAccountRequest(fixture.CapturedRequestPayload)
		if err != nil {
			t.Fatalf("%s request parse: %v", name, err)
		}
		if req.Kind != key.kind {
			t.Fatalf("%s request kind = %#x, want %#x", name, req.Kind, key.kind)
		}
		req.Kind = unmappedKind
		if got := selectedAccountFixtureNamesForRequest(req, key.ordinal, fixture.CapturedRequestPayload); len(got) != 0 {
			t.Fatalf("%s resolved as cross-kind fixture(s) %v", name, got)
		}
	}

	kind06 := loadSelectedAccountBurstFixtureForTest(t, SAFixtureTowerSoloKind06_20)
	req, err := ParseSelectedAccountRequest(kind06.CapturedRequestPayload)
	if err != nil {
		t.Fatal(err)
	}
	req.Kind = SASendClientHeartbeat
	if got := selectedAccountFixtureNamesForRequest(req, 99, kind06.CapturedRequestPayload); len(got) != 0 {
		t.Fatalf("heartbeat request consumed kind 0x06 payload as fixture(s) %v", got)
	}

	setup := loadSelectedAccountBurstFixtureForTest(t, SAFixtureTowerSoloSetup)
	req, err = ParseSelectedAccountRequest(setup.CapturedRequestPayload)
	if err != nil {
		t.Fatal(err)
	}
	req.Kind = SAKind06
	if got := selectedAccountFixtureNamesForRequest(req, 1, setup.CapturedRequestPayload); len(got) != 0 {
		t.Fatalf("kind 0x06 request consumed setup payload as fixture(s) %v", got)
	}
}

func TestSelectedAccountNoResponseSemantics(t *testing.T) {
	if !selectedAccountShouldSuppressResponse(SAKind06, 1) {
		t.Fatal("kind 0x06 ordinal 1 should suppress fallback response")
	}
	if selectedAccountShouldSuppressResponse(SAKind06, 2) {
		t.Fatal("kind 0x06 ordinal 2 has a captured response burst")
	}
	if !selectedAccountShouldSuppressResponse(SAClientAuthoritativeDataUpdate, 1) {
		t.Fatal("auth update ordinal 1 should suppress fallback response")
	}
	if selectedAccountShouldSuppressResponse(SAClientAuthoritativeDataUpdate, 3) {
		t.Fatal("auth update ordinal 3 has a captured response burst")
	}
	if !selectedAccountShouldSuppressResponse(SARequestPeerReservation, 1) {
		t.Fatal("selected-account peer reservation should suppress fallback response")
	}
	if !selectedAccountShouldSuppressResponse(SAReleasePeerReservation, 1) {
		t.Fatal("selected-account peer release should suppress fallback response")
	}
	if !selectedAccountShouldSuppressResponse(SAActivityClientKeepaliveRequest, 7) {
		t.Fatal("activity keepalive ordinal 7 should suppress fallback response until the later state burst is modeled")
	}
	if !selectedAccountShouldSuppressResponse(SAHighWater, 1) {
		t.Fatal("selected-account high-water boundary should stay silent until semantically modeled")
	}
}

func TestSelectedAccountLatePollStatusGate(t *testing.T) {
	req := SelectedAccountRequest{Kind: SAActivityClientKeepaliveRequest}
	session := &Session{}

	if session.shouldAnswerSelectedAccountLatePoll(req, 7) {
		t.Fatal("late keepalive should stay silent before a late world-state burst")
	}

	session.noteSelectedAccountResponseBurst([]SelectedAccountResponse{
		{RowKind: 0x0b, Body: make([]byte, 1680)},
	})
	if session.shouldAnswerSelectedAccountLatePoll(req, 7) {
		t.Fatal("auth-update-sized 0x0b response should not enable late poll status")
	}

	session.noteSelectedAccountResponseBurst([]SelectedAccountResponse{
		{RowKind: 0x0b, Body: make([]byte, 1691)},
	})
	if !session.selectedAccountLatePollStatus {
		t.Fatal("Tower world-state burst should still be recorded for diagnostics")
	}
	if session.shouldAnswerSelectedAccountLatePoll(req, 7) {
		t.Fatal("primary Tower late keepalive should stay silent; minimal 0x05/6 status is candidate-only in smoke45")
	}
	if session.shouldAnswerSelectedAccountLatePoll(req, 6) {
		t.Fatal("mapped keepalive ordinal should still use its fixture path")
	}
	kind06Req := SelectedAccountRequest{Kind: SAKind06}
	if session.shouldAnswerSelectedAccountLatePoll(kind06Req, 99) {
		t.Fatal("late kind 0x06 poll should stay silent before auth9 and post-auth heartbeat")
	}
	session.selectedAccountAuth9Sent = true
	if session.shouldAnswerSelectedAccountLatePoll(kind06Req, 99) {
		t.Fatal("late kind 0x06 poll should stay silent before post-auth heartbeat")
	}
	session.selectedAccountPostAuthHB4Sent = true
	if !session.shouldAnswerSelectedAccountLatePoll(kind06Req, 99) {
		t.Fatal("late unmatched kind 0x06 poll should receive compact status after auth9 and post-auth heartbeat")
	}

	pendingSession := &Session{
		selectedAccountAuth9Sent:       true,
		selectedAccountPostAuthHB4Sent: true,
		selectedAccountPendingAuth9:    true,
	}
	if pendingSession.shouldAnswerSelectedAccountLatePoll(kind06Req, 99) {
		t.Fatal("late kind 0x06 compact status should not bypass pending auth9")
	}

	terminalSession := &Session{
		selectedAccountAuth9Sent:       true,
		selectedAccountPostAuthHB4Sent: true,
		selectedAccountTerminalSent:    true,
	}
	if terminalSession.shouldAnswerSelectedAccountLatePoll(kind06Req, 99) {
		t.Fatal("late kind 0x06 compact status should not fire after terminal burst")
	}
}

func TestSelectedAccountDelayedAuth9ReleaseGate(t *testing.T) {
	releasePayload := selectedAccountKind06C0E009A240Payload(t, []byte{0x00, 0x00, 0x04, 0x84, 0x20}, []byte{0x00, 0x00, 0x01, 0x40})
	releaseReq, err := ParseSelectedAccountRequest(releasePayload)
	if err != nil {
		t.Fatal(err)
	}
	session := &Session{}
	if session.shouldReleaseSelectedAccountDelayedAuth9(releaseReq, releasePayload) {
		t.Fatal("delayed auth9 release should stay silent before the short-world-state burst")
	}

	fixture := loadSelectedAccountBurstFixtureForTest(t, SAFixtureTowerSoloKind06_42)
	shortPayload := selectedAccountKind06C0A006610E4AShortWorldStateSiblingPayload(t, fixture.CapturedRequestPayload, []byte{0x00, 0x00, 0x04, 0x80})
	shortReq, err := ParseSelectedAccountRequest(shortPayload)
	if err != nil {
		t.Fatal(err)
	}
	shortResponses := fixture.ResponsesForLiveRequest(shortPayload)
	session.noteSelectedAccountFixtureBurst(shortReq, shortPayload, []string{SAFixtureTowerSoloKind06_42}, shortResponses)
	if !session.selectedAccountPendingAuth9 {
		t.Fatal("late c0a006610e4a short-world-state burst should arm delayed auth9 release")
	}

	wrongPoll := selectedAccountKind06C0E009A240Payload(t, []byte{0x00, 0x00, 0x04, 0x04, 0x20}, []byte{0x00, 0x00, 0x01, 0x20})
	wrongReq, err := ParseSelectedAccountRequest(wrongPoll)
	if err != nil {
		t.Fatal(err)
	}
	if session.shouldReleaseSelectedAccountDelayedAuth9(wrongReq, wrongPoll) {
		t.Fatal("non-terminal c0e009a240 poll should not release delayed auth9")
	}
	if !session.selectedAccountPendingAuth9 {
		t.Fatal("wrong poll should not consume delayed auth9 state")
	}

	if !session.shouldReleaseSelectedAccountDelayedAuth9(releaseReq, releasePayload) {
		t.Fatal("exact late c0e009a240 poll should release delayed auth9 once")
	}
	if session.selectedAccountPendingAuth9 {
		t.Fatal("delayed auth9 pending flag should clear after release")
	}
	if !session.selectedAccountAuth9Sent {
		t.Fatal("delayed auth9 release should mark auth9 sent")
	}
	if session.shouldReleaseSelectedAccountDelayedAuth9(releaseReq, releasePayload) {
		t.Fatal("delayed auth9 release should not repeat")
	}
}

func TestSelectedAccountLateAuth9ReleaseGate(t *testing.T) {
	for _, tc := range []struct {
		name   string
		suffix []byte
	}{
		{name: "smoke67", suffix: []byte{0x00, 0x00, 0x04, 0x04, 0x20}},
		{name: "smoke68", suffix: []byte{0x00, 0x00, 0x04, 0x84, 0x20}},
	} {
		releasePayload := selectedAccountKind06C0E009A240Payload(t, tc.suffix, []byte{0x00, 0x00, 0x01, 0x40})
		releaseReq, err := ParseSelectedAccountRequest(releasePayload)
		if err != nil {
			t.Fatal(err)
		}

		session := &Session{}
		if session.shouldReleaseSelectedAccountLateAuth9(releaseReq, releasePayload) {
			t.Fatalf("%s late auth9 release should stay silent before Tower world-state", tc.name)
		}

		session.noteSelectedAccountResponseBurst([]SelectedAccountResponse{
			{RowKind: 0x0b, Body: make([]byte, 1691)},
		})
		if !session.shouldReleaseSelectedAccountLateAuth9(releaseReq, releasePayload) {
			t.Fatalf("%s late c0e009a240 poll should release auth9 after Tower world-state", tc.name)
		}
		if !session.selectedAccountAuth9Sent {
			t.Fatalf("%s late auth9 release should mark auth9 sent", tc.name)
		}
		if session.shouldReleaseSelectedAccountLateAuth9(releaseReq, releasePayload) {
			t.Fatalf("%s late auth9 release should not repeat", tc.name)
		}

		pendingSession := &Session{
			selectedAccountLatePollStatus: true,
			selectedAccountPendingAuth9:   true,
		}
		if pendingSession.shouldReleaseSelectedAccountLateAuth9(releaseReq, releasePayload) {
			t.Fatalf("%s late auth9 release should not bypass pending delayed-auth9 state", tc.name)
		}
		if !pendingSession.selectedAccountPendingAuth9 {
			t.Fatalf("%s late auth9 candidate should not consume pending delayed-auth9 state", tc.name)
		}
	}

	wrongPoll := selectedAccountKind06C0E009A240Payload(t, []byte{0x00, 0x00, 0x04, 0x04, 0x20}, []byte{0x00, 0x00, 0x01, 0x20})
	wrongReq, err := ParseSelectedAccountRequest(wrongPoll)
	if err != nil {
		t.Fatal(err)
	}
	wrongSession := &Session{selectedAccountLatePollStatus: true}
	if wrongSession.shouldReleaseSelectedAccountLateAuth9(wrongReq, wrongPoll) {
		t.Fatal("wrong-trailer c0e009a240 poll should not release late auth9")
	}
}

func TestSelectedAccountPostAuthHeartbeatGate(t *testing.T) {
	heartbeatPayload := selectedAccountKind06C0E009A240Payload(t, []byte{0x00, 0x00, 0x05, 0x04, 0x20}, []byte{0x00, 0x00, 0x01, 0x60})
	heartbeatReq, err := ParseSelectedAccountRequest(heartbeatPayload)
	if err != nil {
		t.Fatal(err)
	}
	session := &Session{}
	if session.shouldReleaseSelectedAccountPostAuthHeartbeat(heartbeatReq, heartbeatPayload) {
		t.Fatal("post-auth heartbeat should stay silent before auth9 is sent")
	}

	session.selectedAccountAuth9Sent = true
	if !session.shouldReleaseSelectedAccountPostAuthHeartbeat(heartbeatReq, heartbeatPayload) {
		t.Fatal("exact post-auth c0e009a240 poll should release heartbeat status once")
	}
	if !session.selectedAccountPostAuthHB4Sent {
		t.Fatal("post-auth heartbeat release should mark heartbeat sent")
	}
	if session.shouldReleaseSelectedAccountPostAuthHeartbeat(heartbeatReq, heartbeatPayload) {
		t.Fatal("post-auth heartbeat should not repeat")
	}

	terminalSession := &Session{
		selectedAccountAuth9Sent:    true,
		selectedAccountTerminalSent: true,
	}
	if terminalSession.shouldReleaseSelectedAccountPostAuthHeartbeat(heartbeatReq, heartbeatPayload) {
		t.Fatal("post-auth heartbeat should not fire after terminal burst")
	}

	wrongPayload := selectedAccountKind06C0E009A240Payload(t, []byte{0x00, 0x00, 0x05, 0x04, 0x20}, []byte{0x00, 0x00, 0x01, 0x80})
	wrongReq, err := ParseSelectedAccountRequest(wrongPayload)
	if err != nil {
		t.Fatal(err)
	}
	wrongSession := &Session{selectedAccountAuth9Sent: true}
	if wrongSession.shouldReleaseSelectedAccountPostAuthHeartbeat(wrongReq, wrongPayload) {
		t.Fatal("wrong-trailer c0e009a240 poll should not release post-auth heartbeat")
	}
}

func TestSelectedAccountPostShortWorldStateHeartbeatGate(t *testing.T) {
	heartbeatPayload := selectedAccountKind06C0E009A240Payload(t, []byte{0x00, 0x00, 0x04, 0x84, 0x20}, []byte{0x00, 0x00, 0x01, 0x60})
	heartbeatReq, err := ParseSelectedAccountRequest(heartbeatPayload)
	if err != nil {
		t.Fatal(err)
	}
	session := &Session{}
	if session.shouldReleaseSelectedAccountPostShortWorldStateHeartbeat(heartbeatReq, heartbeatPayload) {
		t.Fatal("post-short-state heartbeat should stay silent before auth9")
	}

	session.selectedAccountAuth9Sent = true
	if session.shouldReleaseSelectedAccountPostShortWorldStateHeartbeat(heartbeatReq, heartbeatPayload) {
		t.Fatal("post-short-state heartbeat should stay silent before short-world-state")
	}

	session.selectedAccountShortStateSent = true
	if !session.shouldReleaseSelectedAccountPostShortWorldStateHeartbeat(heartbeatReq, heartbeatPayload) {
		t.Fatal("exact post-short-state c0e009a240 poll should release heartbeat status once")
	}
	if !session.selectedAccountPostAuthHB4Sent {
		t.Fatal("post-short-state heartbeat release should mark heartbeat sent")
	}
	if session.shouldReleaseSelectedAccountPostShortWorldStateHeartbeat(heartbeatReq, heartbeatPayload) {
		t.Fatal("post-short-state heartbeat should not repeat")
	}

	pendingSession := &Session{
		selectedAccountAuth9Sent:      true,
		selectedAccountShortStateSent: true,
		selectedAccountPendingAuth9:   true,
	}
	if pendingSession.shouldReleaseSelectedAccountPostShortWorldStateHeartbeat(heartbeatReq, heartbeatPayload) {
		t.Fatal("post-short-state heartbeat should not bypass pending auth9")
	}

	terminalSession := &Session{
		selectedAccountAuth9Sent:      true,
		selectedAccountShortStateSent: true,
		selectedAccountTerminalSent:   true,
	}
	if terminalSession.shouldReleaseSelectedAccountPostShortWorldStateHeartbeat(heartbeatReq, heartbeatPayload) {
		t.Fatal("post-short-state heartbeat should not fire after terminal burst")
	}

	goldSilentPayload := selectedAccountKind06C0E009A240Payload(t, []byte{0x00, 0x00, 0x04, 0x84, 0x20}, []byte{0x00, 0x00, 0x01, 0x40})
	goldSilentReq, err := ParseSelectedAccountRequest(goldSilentPayload)
	if err != nil {
		t.Fatal(err)
	}
	goldSilentSession := &Session{
		selectedAccountAuth9Sent:      true,
		selectedAccountShortStateSent: true,
	}
	if goldSilentSession.shouldReleaseSelectedAccountPostShortWorldStateHeartbeat(goldSilentReq, goldSilentPayload) {
		t.Fatal("gold silent c0e009a240/00000140 poll should not release heartbeat")
	}

	mergedPayload := selectedAccountKind06C0E009A240PostShortWorldStateMergedPayload(t)
	mergedReq, err := ParseSelectedAccountRequest(mergedPayload)
	if err != nil {
		t.Fatal(err)
	}
	mergedSession := &Session{
		selectedAccountAuth9Sent:      true,
		selectedAccountShortStateSent: true,
	}
	if !mergedSession.shouldReleaseSelectedAccountPostShortWorldStateHeartbeat(mergedReq, mergedPayload) {
		t.Fatal("smoke81 merged post-short-state c0e009a240 poll should release heartbeat status once")
	}
	if !mergedSession.selectedAccountPostAuthHB4Sent {
		t.Fatal("merged post-short-state heartbeat release should mark heartbeat sent")
	}
}

func TestSelectedAccountAuth9FixtureMarksShortWorldState(t *testing.T) {
	fixture := loadSelectedAccountBurstFixtureForTest(t, SAFixtureTowerSoloAuthUpdate9)
	livePayload := selectedAccountKind06C0E009A240Payload(t, []byte{0x00, 0x00, 0x04, 0x04, 0x20}, []byte{0x00, 0x00, 0x01, 0x40})
	liveReq, err := ParseSelectedAccountRequest(livePayload)
	if err != nil {
		t.Fatal(err)
	}
	responses := fixture.ResponsesForLiveRequest(livePayload)
	session := &Session{selectedAccountPendingAuth9: true}
	session.noteSelectedAccountFixtureBurst(liveReq, livePayload, []string{SAFixtureTowerSoloAuthUpdate9}, responses)
	if !session.selectedAccountAuth9Sent {
		t.Fatal("Auth9 fixture should mark auth9 sent")
	}
	if session.selectedAccountPendingAuth9 {
		t.Fatal("Auth9 fixture should clear pending auth9")
	}
	if !session.selectedAccountShortStateSent {
		t.Fatal("Auth9 fixture includes 0x0b/18 and should mark short world-state sent")
	}
}

func TestSelectedAccountLateTerminalGate(t *testing.T) {
	for _, tc := range []struct {
		name   string
		suffix []byte
	}{
		{name: "smoke70", suffix: []byte{0x00, 0x00, 0x05, 0x04, 0x20}},
		{name: "smoke69", suffix: []byte{0x00, 0x00, 0x05, 0x84, 0x20}},
	} {
		terminalPayload := selectedAccountKind06C0E009A240Payload(t, tc.suffix, []byte{0x00, 0x00, 0x01, 0x80})
		terminalReq, err := ParseSelectedAccountRequest(terminalPayload)
		if err != nil {
			t.Fatal(err)
		}
		session := &Session{}
		if session.shouldReleaseSelectedAccountTerminalBurst(terminalReq, terminalPayload) {
			t.Fatalf("%s terminal peer-leave burst should stay silent before auth9 is sent", tc.name)
		}

		session.selectedAccountAuth9Sent = true
		if session.shouldReleaseSelectedAccountTerminalBurst(terminalReq, terminalPayload) {
			t.Fatalf("%s exact post-auth9 terminal poll should stay silent; peer-leave burst is reserved for kind 0x0e", tc.name)
		}
		if session.selectedAccountTerminalSent {
			t.Fatalf("%s suppressed terminal poll should not mark terminal sent", tc.name)
		}

		pendingSession := &Session{
			selectedAccountAuth9Sent:    true,
			selectedAccountPendingAuth9: true,
		}
		if pendingSession.shouldReleaseSelectedAccountTerminalBurst(terminalReq, terminalPayload) {
			t.Fatalf("%s terminal peer-leave burst should not bypass pending auth9", tc.name)
		}
	}

	wrongPayload := selectedAccountKind06C0E009A240Payload(t, []byte{0x00, 0x00, 0x05, 0x84, 0x20}, []byte{0x00, 0x00, 0x01, 0x60})
	wrongReq, err := ParseSelectedAccountRequest(wrongPayload)
	if err != nil {
		t.Fatal(err)
	}
	wrongSession := &Session{selectedAccountAuth9Sent: true}
	if wrongSession.shouldReleaseSelectedAccountTerminalBurst(wrongReq, wrongPayload) {
		t.Fatal("wrong-trailer c0e009a240 poll should not release terminal peer-leave burst")
	}
}

func TestSelectedAccountLateShortWorldStateGate(t *testing.T) {
	fixture := loadSelectedAccountBurstFixtureForTest(t, SAFixtureTowerSoloKind06_42)
	latePayload := selectedAccountKind06C0A006610E4AShortWorldStateSiblingPayload(t, fixture.CapturedRequestPayload, []byte{0x00, 0x00, 0x04, 0x00})
	lateReq, err := ParseSelectedAccountRequest(latePayload)
	if err != nil {
		t.Fatal(err)
	}
	if got := selectedAccountFixtureNameForRequest(lateReq, 1, latePayload); got != "" {
		t.Fatalf("static kind 0x06 c0a006610e4a/00000400 fixture = %q, want none", got)
	}

	session := &Session{}
	if session.shouldAnswerSelectedAccountLateShortWorldState(lateReq, latePayload) {
		t.Fatal("late short-world-state gate should stay silent before Tower world-state")
	}

	session.noteSelectedAccountResponseBurst([]SelectedAccountResponse{
		{RowKind: 0x0b, Body: make([]byte, 1691)},
	})
	if !session.shouldAnswerSelectedAccountLateShortWorldState(lateReq, latePayload) {
		t.Fatal("late c0a006610e4a/00000400 should be answerable after Tower world-state")
	}

	responses := fixture.ResponsesForLiveRequest(latePayload)
	session.noteSelectedAccountFixtureBurst(lateReq, latePayload, []string{SAFixtureTowerSoloKind06_42}, responses)
	if !session.selectedAccountShortStateSent {
		t.Fatal("late c0a006610e4a/00000400 short-world-state burst should mark short state sent")
	}
	if !session.selectedAccountPendingAuth9 {
		t.Fatal("late c0a006610e4a/00000400 short-world-state burst should arm delayed auth9")
	}
	if session.shouldAnswerSelectedAccountLateShortWorldState(lateReq, latePayload) {
		t.Fatal("late short-world-state gate should not repeat while delayed auth9 is pending")
	}

	postAuthSession := &Session{
		selectedAccountLatePollStatus: true,
		selectedAccountAuth9Sent:      true,
	}
	if !postAuthSession.shouldAnswerSelectedAccountLateShortWorldState(lateReq, latePayload) {
		t.Fatal("late c0a006610e4a/00000400 should be answerable after Auth9 when the short state was not sent")
	}
	postAuthSession.noteSelectedAccountFixtureBurst(lateReq, latePayload, []string{SAFixtureTowerSoloKind06_42}, responses)
	if !postAuthSession.selectedAccountShortStateSent {
		t.Fatal("post-Auth late short-world-state burst should mark short state sent")
	}
	if postAuthSession.selectedAccountPendingAuth9 {
		t.Fatal("post-Auth late short-world-state burst should not re-arm delayed auth9")
	}
	if postAuthSession.shouldAnswerSelectedAccountLateShortWorldState(lateReq, latePayload) {
		t.Fatal("post-Auth late short-world-state gate should not repeat after sending")
	}
}

func TestSelectedAccountKeepaliveShiftedRPCS3Branch(t *testing.T) {
	req := SelectedAccountRequest{Kind: SAActivityClientKeepaliveRequest}
	if got := selectedAccountFixtureNameForRequest(req, 4, nil); got != "" {
		t.Fatalf("keepalive ordinal 4 fixture = %q, want none", got)
	}
	if !selectedAccountShouldSuppressResponseForRequest(req, 4) {
		t.Fatal("keepalive ordinal 4 should be silent on the smoke32/v1 branch")
	}
	if got := selectedAccountFixtureNameForRequest(req, 6, nil); got != SAFixtureTowerSoloKeepaliveFour {
		t.Fatalf("keepalive ordinal 6 fixture = %q, want %q", got, SAFixtureTowerSoloKeepaliveFour)
	}
	if selectedAccountShouldSuppressResponseForRequest(req, 6) {
		t.Fatal("keepalive ordinal 6 should use the shifted captured fixture")
	}

	assertSelectedFixtureRows(t, SAFixtureTowerSoloKeepaliveFour,
		[]SelectedAccountKind{0x05},
		[]int{22},
	)
}

func TestSelectedAccountAuthUpdateShiftedRPCS3Branch(t *testing.T) {
	req := SelectedAccountRequest{Kind: SAClientAuthoritativeDataUpdate}

	req.Body = make([]byte, 10)
	if got := selectedAccountFixtureNameForRequest(req, 2, nil); got != "" {
		t.Fatalf("auth update ordinal 2 len 10 fixture = %q, want none", got)
	}
	if !selectedAccountShouldSuppressResponseForRequest(req, 2) {
		t.Fatal("auth update ordinal 2 len 10 should be retail-silent")
	}

	req.Body = make([]byte, 13)
	if got := selectedAccountFixtureNameForRequest(req, 3, nil); got != SAFixtureTowerSoloAuthUpdateTwo {
		t.Fatalf("auth update ordinal 3 len 13 fixture = %q, want %q", got, SAFixtureTowerSoloAuthUpdateTwo)
	}
	if selectedAccountShouldSuppressResponseForRequest(req, 3) {
		t.Fatal("auth update ordinal 3 len 13 should use shifted response fixture")
	}

	req.Body = make([]byte, 2)
	if got := selectedAccountFixtureNameForRequest(req, 4, nil); got != SAFixtureTowerSoloAuthUpdate3 {
		t.Fatalf("auth update ordinal 4 len 2 fixture = %q, want %q", got, SAFixtureTowerSoloAuthUpdate3)
	}
	if selectedAccountShouldSuppressResponseForRequest(req, 4) {
		t.Fatal("auth update ordinal 4 len 2 should use shifted response fixture")
	}

	req.Body = make([]byte, 22)
	if got := selectedAccountFixtureNameForRequest(req, 5, nil); got != SAFixtureTowerSoloAuthUpdate4 {
		t.Fatalf("auth update ordinal 5 len 22 fixture = %q, want %q", got, SAFixtureTowerSoloAuthUpdate4)
	}
	if selectedAccountShouldSuppressResponseForRequest(req, 5) {
		t.Fatal("auth update ordinal 5 len 22 should use shifted response fixture")
	}

	req = NewSelectedAccountRequest(
		[8]byte{},
		SAClientAuthoritativeDataUpdate,
		[]byte{0x00, 0x00, 0x00},
		[4]byte{0x00, 0xee, 0x00, 0x00},
	)
	if got := selectedAccountFixtureNameForRequest(req, 4, req.Marshal()); got != "" {
		t.Fatalf("auth update ordinal 4 len 3 fixture = %q, want none", got)
	}
	if !selectedAccountShouldSuppressResponseForRequest(req, 4) {
		t.Fatal("auth update ordinal 4 len 3 should stay silent instead of replaying a shifted fixture")
	}
}

func TestSelectedAccountKind06FixtureLookupUsesContent(t *testing.T) {
	name, fixture := selectedKind06FixtureByBodyLen(t, 8, 24)
	req, err := ParseSelectedAccountRequest(fixture.CapturedRequestPayload)
	if err != nil {
		t.Fatal(err)
	}
	if got := selectedAccountFixtureNameForRequest(req, 1, fixture.CapturedRequestPayload); got != name {
		t.Fatalf("short kind 0x06 content fixture = %q, want %q", got, name)
	}

	livePayload := append([]byte(nil), fixture.CapturedRequestPayload...)
	copy(livePayload[:8], []byte{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff, 0x12, 0x34})
	copy(livePayload[len(livePayload)-4:], []byte{0xde, 0xad, 0xbe, 0xef})
	liveReq, err := ParseSelectedAccountRequest(livePayload)
	if err != nil {
		t.Fatal(err)
	}
	if got := selectedAccountFixtureNameForRequest(liveReq, 1, livePayload); got != name {
		t.Fatalf("short kind 0x06 token/trailer-insensitive fixture = %q, want %q", got, name)
	}

	mutated := append([]byte(nil), livePayload...)
	mutated[17+len(liveReq.Body)-1] ^= 0x55
	mutatedReq, err := ParseSelectedAccountRequest(mutated)
	if err != nil {
		t.Fatal(err)
	}
	if got := selectedAccountFixtureNameForRequest(mutatedReq, 1, mutated); got == name {
		t.Fatalf("short kind 0x06 mutated body still matched fixture %q", name)
	}
}

func TestSelectedAccountKind06FixtureLookupDoesNotFallbackByOrdinal(t *testing.T) {
	name := SAFixtureTowerSoloKind06_5
	fixture, ok, err := LoadSelectedAccountBurstFixture(name)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatalf("%s not loaded", name)
	}
	req, err := ParseSelectedAccountRequest(fixture.CapturedRequestPayload)
	if err != nil {
		t.Fatal(err)
	}
	if got := selectedAccountFixtureNameForRequest(req, 5, fixture.CapturedRequestPayload); got != name {
		t.Fatalf("captured kind 0x06 content fixture = %q, want %q", got, name)
	}

	mutated := append([]byte(nil), fixture.CapturedRequestPayload...)
	bodyLen, ok := selectedAccountRequestDeclaredBodyLen(mutated)
	if !ok {
		t.Fatal("kind 0x06 payload missing body length")
	}
	mutated[17+bodyLen-1] ^= 0x55
	mutatedReq, err := ParseSelectedAccountRequest(mutated)
	if err != nil {
		t.Fatal(err)
	}
	if got := selectedAccountFixtureNameForRequest(mutatedReq, 5, mutated); got != "" {
		t.Fatalf("mutated kind 0x06 ordinal fallback fixture = %q, want none", got)
	}
	if !selectedAccountShouldSuppressResponseForResolvedFixture(mutatedReq, 5, "") {
		t.Fatal("mutated kind 0x06 without content fixture should be silent")
	}
}

func TestSelectedAccountKind06C0A00620256080UsesPhaseSensitiveTrailer(t *testing.T) {
	name := SAFixtureTowerSoloKind06_13
	fixture := loadSelectedAccountBurstFixtureForTest(t, name)
	req, err := ParseSelectedAccountRequest(fixture.CapturedRequestPayload)
	if err != nil {
		t.Fatal(err)
	}
	if got := hex.EncodeToString(req.Body); got != "000000000031986286c0a00620256080000000" {
		t.Fatalf("%s body = %s", name, got)
	}
	if got := selectedAccountFixtureNameForRequest(req, 1, fixture.CapturedRequestPayload); got != name {
		t.Fatalf("captured c0a00620256080 fixture = %q, want %q", got, name)
	}

	liveEarly := selectedAccountKind06PayloadWithTrailer(t, fixture.CapturedRequestPayload, []byte{0x00, 0x00, 0x01, 0x80})
	liveEarlyReq, err := ParseSelectedAccountRequest(liveEarly)
	if err != nil {
		t.Fatal(err)
	}
	if got := selectedAccountFixtureNameForRequest(liveEarlyReq, 1, liveEarly); got != name {
		t.Fatalf("early c0a00620256080 fixture = %q, want %q", got, name)
	}

	for _, tc := range []struct {
		name    string
		trailer []byte
	}{
		{name: "v1-late-silent", trailer: []byte{0x00, 0x00, 0x03, 0x80}},
		{name: "smoke51-late-silent", trailer: []byte{0x00, 0x00, 0x04, 0x00}},
		{name: "gold-late-silent", trailer: []byte{0x00, 0x00, 0x06, 0x00}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			livePayload := selectedAccountKind06PayloadWithTrailer(t, fixture.CapturedRequestPayload, tc.trailer)
			liveReq, err := ParseSelectedAccountRequest(livePayload)
			if err != nil {
				t.Fatal(err)
			}
			if got := selectedAccountFixtureNameForRequest(liveReq, 1, livePayload); got != "" {
				t.Fatalf("%s c0a00620256080 fixture = %q, want none", tc.name, got)
			}
			if !selectedAccountShouldSuppressResponseForResolvedFixture(liveReq, 1, "") {
				t.Fatalf("%s c0a00620256080 should stay silent without fixture", tc.name)
			}
		})
	}
}

func TestSelectedAccountKind06A002FamilyUsesStableHeader(t *testing.T) {
	name := SAFixtureTowerSoloKind06_5
	fixture, ok, err := LoadSelectedAccountBurstFixture(name)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatalf("%s not loaded", name)
	}
	req, err := ParseSelectedAccountRequest(fixture.CapturedRequestPayload)
	if err != nil {
		t.Fatal(err)
	}
	if len(req.Body) != 110 {
		t.Fatalf("%s body len = %d, want 110", name, len(req.Body))
	}

	liveShapes := []struct {
		name       string
		bodyLen    int
		trailerHex []byte
	}{
		{name: "smoke35", bodyLen: 116, trailerHex: []byte{0x00, 0x00, 0x00, 0x40}},
		{name: "smoke46", bodyLen: 115, trailerHex: []byte{0x00, 0x00, 0x00, 0x30}},
	}
	for _, shape := range liveShapes {
		t.Run(shape.name, func(t *testing.T) {
			livePayload := selectedAccountKind06A002LivePayload(t, fixture.CapturedRequestPayload, shape.bodyLen, shape.trailerHex)
			liveReq, err := ParseSelectedAccountRequest(livePayload)
			if err != nil {
				t.Fatal(err)
			}
			if got := selectedAccountFixtureNameForRequest(liveReq, 5, livePayload); got != name {
				t.Fatalf("kind 0x06 a002/621094 family fixture = %q, want %q", got, name)
			}
			if selectedAccountShouldSuppressResponseForResolvedFixture(liveReq, 5, name) {
				t.Fatal("matched kind 0x06 a002/621094 family should not suppress response")
			}
		})
	}

	livePayload := selectedAccountKind06A002LivePayload(t, fixture.CapturedRequestPayload, 115, []byte{0x00, 0x00, 0x00, 0x30})
	mutatedPrefix := append([]byte(nil), livePayload...)
	mutatedPrefix[17+24] ^= 0x55
	mutatedReq, err := ParseSelectedAccountRequest(mutatedPrefix)
	if err != nil {
		t.Fatal(err)
	}
	if got := selectedAccountFixtureNameForRequest(mutatedReq, 5, mutatedPrefix); got != "" {
		t.Fatalf("mutated kind 0x06 a002/621094 family fixture = %q, want none", got)
	}

	wrongTrailer := append([]byte(nil), livePayload...)
	copy(wrongTrailer[len(wrongTrailer)-4:], []byte{0x00, 0x00, 0x00, 0x08})
	wrongTrailerReq, err := ParseSelectedAccountRequest(wrongTrailer)
	if err != nil {
		t.Fatal(err)
	}
	if got := selectedAccountFixtureNameForRequest(wrongTrailerReq, 5, wrongTrailer); got != "" {
		t.Fatalf("wrong-trailer kind 0x06 a002/621094 family fixture = %q, want none", got)
	}
}

func TestSelectedAccountKind06CombinedC0A007E027C12000B4UsesTwoFixtures(t *testing.T) {
	first := loadSelectedAccountBurstFixtureForTest(t, SAFixtureTowerSoloKind06_21)
	second := loadSelectedAccountBurstFixtureForTest(t, SAFixtureTowerSoloKind06_24)
	firstBody, _, ok := selectedAccountKind06BodyAndTrailer(first.CapturedRequestPayload)
	if !ok {
		t.Fatalf("%s missing kind 0x06 body", first.Name)
	}
	secondBody, _, ok := selectedAccountKind06BodyAndTrailer(second.CapturedRequestPayload)
	if !ok {
		t.Fatalf("%s missing kind 0x06 body", second.Name)
	}
	if len(firstBody) != 22 || len(secondBody) != 15 {
		t.Fatalf("fixture body lens = %d/%d, want 22/15", len(firstBody), len(secondBody))
	}

	livePayload := selectedAccountKind06CombinedC0A007E027C12000B4Payload(t, second.CapturedRequestPayload, secondBody, firstBody)
	liveReq, err := ParseSelectedAccountRequest(livePayload)
	if err != nil {
		t.Fatal(err)
	}
	names := selectedAccountFixtureNamesForRequest(liveReq, 1, livePayload)
	wantNames := []string{SAFixtureTowerSoloKind06_21, SAFixtureTowerSoloKind06_24}
	if len(names) != len(wantNames) {
		t.Fatalf("combined kind 0x06 fixture names = %v, want %v", names, wantNames)
	}
	for i := range wantNames {
		if names[i] != wantNames[i] {
			t.Fatalf("combined kind 0x06 fixture names = %v, want %v", names, wantNames)
		}
	}
	if got := selectedAccountFixtureNameForRequest(liveReq, 1, livePayload); got != SAFixtureTowerSoloKind06_21 {
		t.Fatalf("first combined kind 0x06 fixture = %q, want %q", got, SAFixtureTowerSoloKind06_21)
	}

	var responses []SelectedAccountResponse
	for _, name := range names {
		fixture := loadSelectedAccountBurstFixtureForTest(t, name)
		responses = append(responses, fixture.ResponsesForLiveRequest(livePayload)...)
	}
	if len(responses) != 3 {
		t.Fatalf("combined kind 0x06 response count = %d, want 3", len(responses))
	}
	wantKinds := []SelectedAccountKind{0x01, 0x02, 0x05}
	wantLens := []int{302, 5, 45}
	for i := range responses {
		if responses[i].RowKind != wantKinds[i] || len(responses[i].Body) != wantLens[i] {
			t.Fatalf("combined kind 0x06 response %d = kind %#x len %d, want %#x/%d",
				i, responses[i].RowKind, len(responses[i].Body), wantKinds[i], wantLens[i])
		}
	}

	mutated := append([]byte(nil), livePayload...)
	mutated[17+15+10] ^= 0x55
	mutatedReq, err := ParseSelectedAccountRequest(mutated)
	if err != nil {
		t.Fatal(err)
	}
	if got := selectedAccountFixtureNamesForRequest(mutatedReq, 1, mutated); len(got) != 0 {
		t.Fatalf("mutated combined kind 0x06 fixture names = %v, want none", got)
	}

	wrongTrailer := append([]byte(nil), livePayload...)
	copy(wrongTrailer[len(wrongTrailer)-4:], []byte{0x00, 0x00, 0x01, 0x00})
	wrongTrailerReq, err := ParseSelectedAccountRequest(wrongTrailer)
	if err != nil {
		t.Fatal(err)
	}
	if got := selectedAccountFixtureNamesForRequest(wrongTrailerReq, 1, wrongTrailer); len(got) != 0 {
		t.Fatalf("wrong-trailer combined kind 0x06 fixture names = %v, want none", got)
	}
}

func TestSelectedAccountKind06CombinedC0A007E027C0E009A240UsesStatusFixture(t *testing.T) {
	name := SAFixtureTowerSoloKind06_24
	fixture := loadSelectedAccountBurstFixtureForTest(t, name)
	body, _, ok := selectedAccountKind06BodyAndTrailer(fixture.CapturedRequestPayload)
	if !ok {
		t.Fatalf("%s missing kind 0x06 body", fixture.Name)
	}
	if len(body) != 15 {
		t.Fatalf("%s body len = %d, want 15", fixture.Name, len(body))
	}

	livePayload := selectedAccountKind06CombinedC0A007E027C0E009A240Payload(t, fixture.CapturedRequestPayload, body)
	liveReq, err := ParseSelectedAccountRequest(livePayload)
	if err != nil {
		t.Fatal(err)
	}
	if got := selectedAccountFixtureNameForRequest(liveReq, 1, livePayload); got != name {
		t.Fatalf("kind 0x06 c0a007e027/c0e009a240 fixture = %q, want %q", got, name)
	}
	names := selectedAccountFixtureNamesForRequest(liveReq, 1, livePayload)
	if len(names) != 1 || names[0] != name {
		t.Fatalf("kind 0x06 c0a007e027/c0e009a240 fixture names = %v, want [%s]", names, name)
	}

	responses := fixture.ResponsesForLiveRequest(livePayload)
	if len(responses) != 1 {
		t.Fatalf("kind 0x06 c0a007e027/c0e009a240 response count = %d, want 1", len(responses))
	}
	if responses[0].RowKind != 0x05 || len(responses[0].Body) != 45 {
		t.Fatalf("kind 0x06 c0a007e027/c0e009a240 response = %d rows kind %#x len %d, want one 0x05/45",
			len(responses), responses[0].RowKind, len(responses[0].Body))
	}

	mutated := append([]byte(nil), livePayload...)
	mutated[17+15+8] ^= 0x55
	mutatedReq, err := ParseSelectedAccountRequest(mutated)
	if err != nil {
		t.Fatal(err)
	}
	if got := selectedAccountFixtureNameForRequest(mutatedReq, 1, mutated); got != "" {
		t.Fatalf("mutated kind 0x06 c0a007e027/c0e009a240 fixture = %q, want none", got)
	}

	wrongTrailer := append([]byte(nil), livePayload...)
	copy(wrongTrailer[len(wrongTrailer)-4:], []byte{0x00, 0x00, 0x01, 0x00})
	wrongTrailerReq, err := ParseSelectedAccountRequest(wrongTrailer)
	if err != nil {
		t.Fatal(err)
	}
	if got := selectedAccountFixtureNameForRequest(wrongTrailerReq, 1, wrongTrailer); got != "" {
		t.Fatalf("wrong-trailer kind 0x06 c0a007e027/c0e009a240 fixture = %q, want none", got)
	}
}

func TestSelectedAccountKind06C0A006220094WithTailUsesStatusFixture(t *testing.T) {
	name := SAFixtureTowerSoloKind06_28
	fixture := loadSelectedAccountBurstFixtureForTest(t, name)
	body, trailer, ok := selectedAccountKind06BodyAndTrailer(fixture.CapturedRequestPayload)
	if !ok {
		t.Fatalf("%s missing kind 0x06 body", fixture.Name)
	}
	if !selectedAccountKind06C0A006220094Body(body) || !bytes.Equal(trailer, []byte{0x00, 0x00, 0x08, 0x00}) {
		t.Fatalf("%s body/trailer = %x/%x, want c0a006220094/00000800", fixture.Name, body, trailer)
	}

	livePayload := selectedAccountKind06C0A006220094WithTailPayload(t, fixture.CapturedRequestPayload, body)
	liveReq, err := ParseSelectedAccountRequest(livePayload)
	if err != nil {
		t.Fatal(err)
	}
	if got := selectedAccountFixtureNameForRequest(liveReq, 1, livePayload); got != name {
		t.Fatalf("kind 0x06 c0a006220094/tail fixture = %q, want %q", got, name)
	}

	responses := fixture.ResponsesForLiveRequest(livePayload)
	if len(responses) != 1 {
		t.Fatalf("kind 0x06 c0a006220094/tail response count = %d, want 1", len(responses))
	}
	if responses[0].RowKind != 0x05 || len(responses[0].Body) != 62 {
		t.Fatalf("kind 0x06 c0a006220094/tail response = %#x/%d, want 0x05/62",
			responses[0].RowKind, len(responses[0].Body))
	}

	mutatedTail := append([]byte(nil), livePayload...)
	mutatedTail[17+16+6] ^= 0x55
	mutatedTailReq, err := ParseSelectedAccountRequest(mutatedTail)
	if err != nil {
		t.Fatal(err)
	}
	if got := selectedAccountFixtureNameForRequest(mutatedTailReq, 1, mutatedTail); got != "" {
		t.Fatalf("mutated-tail kind 0x06 c0a006220094 fixture = %q, want none", got)
	}

	wrongTrailer := append([]byte(nil), livePayload...)
	copy(wrongTrailer[len(wrongTrailer)-4:], []byte{0x00, 0x00, 0x08, 0x00})
	wrongTrailerReq, err := ParseSelectedAccountRequest(wrongTrailer)
	if err != nil {
		t.Fatal(err)
	}
	if got := selectedAccountFixtureNameForRequest(wrongTrailerReq, 1, wrongTrailer); got != "" {
		t.Fatalf("wrong-trailer kind 0x06 c0a006220094 fixture = %q, want none", got)
	}
}

func TestSelectedAccountKind06C0A00161124AWorldStateSiblingUsesWorldStateFixture(t *testing.T) {
	name := SAFixtureTowerSoloKind06_20
	fixture := loadSelectedAccountBurstFixtureForTest(t, name)
	body, trailer, ok := selectedAccountKind06BodyAndTrailer(fixture.CapturedRequestPayload)
	if !ok {
		t.Fatalf("%s missing kind 0x06 body", fixture.Name)
	}
	if !selectedAccountKind06C0A001E1124ABody(body) || !bytes.Equal(trailer, []byte{0x00, 0x00, 0x00, 0x0c}) {
		t.Fatalf("%s body/trailer = %x/%x, want c0a001e1124a/0000000c", fixture.Name, body, trailer)
	}

	assertWorldStateFixture := func(label string, livePayload []byte) {
		t.Helper()
		liveReq, err := ParseSelectedAccountRequest(livePayload)
		if err != nil {
			t.Fatal(err)
		}
		if got := selectedAccountFixtureNameForRequest(liveReq, 1, livePayload); got != name {
			t.Fatalf("%s fixture = %q, want %q", label, got, name)
		}
		responses := fixture.ResponsesForLiveRequest(livePayload)
		if len(responses) != 2 {
			t.Fatalf("%s response count = %d, want 2", label, len(responses))
		}
		wantKinds := []SelectedAccountKind{0x05, 0x0b}
		wantLens := []int{63, 1691}
		for i := range responses {
			if responses[i].RowKind != wantKinds[i] || len(responses[i].Body) != wantLens[i] {
				t.Fatalf("%s response %d = kind %#x len %d, want %#x/%d",
					label, i, responses[i].RowKind, len(responses[i].Body), wantKinds[i], wantLens[i])
			}
		}
	}

	for _, scalarByte := range []byte{0x20, 0x24, 0x28} {
		livePayload := selectedAccountKind06C0A00161124AWorldStateSiblingPayload(t, fixture.CapturedRequestPayload, scalarByte)
		assertWorldStateFixture("kind 0x06 c0a00161124a sibling", livePayload)
	}

	longPayload := selectedAccountKind06C0A00161124AExtendedWorldStateSiblingPayload(t, fixture.CapturedRequestPayload)
	assertWorldStateFixture("kind 0x06 long c0a00161124a sibling", longPayload)

	mutated := selectedAccountKind06C0A00161124AWorldStateSiblingPayload(t, fixture.CapturedRequestPayload, 0x20)
	mutated[17+40] ^= 0x55
	mutatedReq, err := ParseSelectedAccountRequest(mutated)
	if err != nil {
		t.Fatal(err)
	}
	if got := selectedAccountFixtureNameForRequest(mutatedReq, 1, mutated); got != "" {
		t.Fatalf("mutated kind 0x06 c0a00161124a sibling fixture = %q, want none", got)
	}

	wrongTrailer := selectedAccountKind06C0A00161124AWorldStateSiblingPayload(t, fixture.CapturedRequestPayload, 0x20)
	copy(wrongTrailer[len(wrongTrailer)-4:], []byte{0x00, 0x00, 0x00, 0x80})
	wrongTrailerReq, err := ParseSelectedAccountRequest(wrongTrailer)
	if err != nil {
		t.Fatal(err)
	}
	if got := selectedAccountFixtureNameForRequest(wrongTrailerReq, 1, wrongTrailer); got != "" {
		t.Fatalf("wrong-trailer kind 0x06 c0a00161124a sibling fixture = %q, want none", got)
	}

	mutatedLong := append([]byte(nil), longPayload...)
	mutatedLong[17+11] ^= 0x01
	mutatedLongReq, err := ParseSelectedAccountRequest(mutatedLong)
	if err != nil {
		t.Fatal(err)
	}
	if got := selectedAccountFixtureNameForRequest(mutatedLongReq, 1, mutatedLong); got != "" {
		t.Fatalf("mutated long kind 0x06 c0a00161124a sibling fixture = %q, want none", got)
	}

	wrongLongTrailer := append([]byte(nil), longPayload...)
	copy(wrongLongTrailer[len(wrongLongTrailer)-4:], []byte{0x00, 0x00, 0x02, 0x80})
	wrongLongTrailerReq, err := ParseSelectedAccountRequest(wrongLongTrailer)
	if err != nil {
		t.Fatal(err)
	}
	if got := selectedAccountFixtureNameForRequest(wrongLongTrailerReq, 1, wrongLongTrailer); got != "" {
		t.Fatalf("wrong-trailer long kind 0x06 c0a00161124a sibling fixture = %q, want none", got)
	}
}

func TestSelectedAccountKind06C0A00660257FC0WorldStateSiblingUsesWorldStateFixture(t *testing.T) {
	name := SAFixtureTowerSoloKind06_37
	fixture := loadSelectedAccountBurstFixtureForTest(t, name)
	body, trailer, ok := selectedAccountKind06BodyAndTrailer(fixture.CapturedRequestPayload)
	if !ok {
		t.Fatalf("%s missing kind 0x06 body", fixture.Name)
	}
	if !selectedAccountKind06C0A005210E4ABody(body) || !bytes.Equal(trailer, []byte{0x00, 0x00, 0x02, 0x80}) {
		t.Fatalf("%s body/trailer = %x/%x, want c0a005210e4a/00000280", fixture.Name, body, trailer)
	}

	for _, trailer := range [][]byte{
		{0x00, 0x00, 0x02, 0x80},
		{0x00, 0x00, 0x03, 0x00},
		{0x00, 0x00, 0x03, 0x80},
		{0x00, 0x00, 0x04, 0x00},
	} {
		livePayload := selectedAccountKind06C0A00660257FC0WorldStateSiblingPayload(t, fixture.CapturedRequestPayload, trailer)
		liveReq, err := ParseSelectedAccountRequest(livePayload)
		if err != nil {
			t.Fatal(err)
		}
		if got := selectedAccountFixtureNameForRequest(liveReq, 1, livePayload); got != name {
			t.Fatalf("kind 0x06 c0a00660257fc0 sibling fixture for trailer %x = %q, want %q", trailer, got, name)
		}

		responses := fixture.ResponsesForLiveRequest(livePayload)
		if len(responses) != 3 {
			t.Fatalf("kind 0x06 c0a00660257fc0 sibling response count = %d, want 3", len(responses))
		}
		wantKinds := []SelectedAccountKind{0x0b, 0x01, 0x02}
		wantLens := []int{1691, 302, 5}
		for i := range responses {
			if responses[i].RowKind != wantKinds[i] || len(responses[i].Body) != wantLens[i] {
				t.Fatalf("kind 0x06 c0a00660257fc0 sibling response %d = kind %#x len %d, want %#x/%d",
					i, responses[i].RowKind, len(responses[i].Body), wantKinds[i], wantLens[i])
			}
		}
	}

	mutated := selectedAccountKind06C0A00660257FC0WorldStateSiblingPayload(t, fixture.CapturedRequestPayload, []byte{0x00, 0x00, 0x04, 0x00})
	mutated[17+14] ^= 0x55
	mutatedReq, err := ParseSelectedAccountRequest(mutated)
	if err != nil {
		t.Fatal(err)
	}
	if got := selectedAccountFixtureNameForRequest(mutatedReq, 1, mutated); got != "" {
		t.Fatalf("mutated kind 0x06 c0a00660257fc0 sibling fixture = %q, want none", got)
	}

	wrongTrailer := selectedAccountKind06C0A00660257FC0WorldStateSiblingPayload(t, fixture.CapturedRequestPayload, []byte{0x00, 0x00, 0x07, 0x00})
	wrongReq, err := ParseSelectedAccountRequest(wrongTrailer)
	if err != nil {
		t.Fatal(err)
	}
	if got := selectedAccountFixtureNameForRequest(wrongReq, 1, wrongTrailer); got != "" {
		t.Fatalf("wrong-trailer kind 0x06 c0a00660257fc0 sibling fixture = %q, want none", got)
	}
}

func TestSelectedAccountKind06C0A00660257FE0MembershipSiblingUsesMembershipFixture(t *testing.T) {
	name := SAFixtureTowerSoloKind06_45
	fixture := loadSelectedAccountBurstFixtureForTest(t, name)
	body, trailer, ok := selectedAccountKind06BodyAndTrailer(fixture.CapturedRequestPayload)
	if !ok {
		t.Fatalf("%s missing kind 0x06 body", fixture.Name)
	}
	if !selectedAccountKind06C0A00660257FE0A0400000Body(body) || !bytes.Equal(trailer, []byte{0x00, 0x00, 0x00, 0x10}) {
		t.Fatalf("%s body/trailer = %x/%x, want c0a00660257fe0a0400000/00000010", fixture.Name, body, trailer)
	}

	livePayload := selectedAccountKind06C0A00660257FE080000000MembershipSiblingPayload(t, fixture.CapturedRequestPayload, []byte{0x00, 0x00, 0x07, 0x00})
	liveReq, err := ParseSelectedAccountRequest(livePayload)
	if err != nil {
		t.Fatal(err)
	}
	if got := selectedAccountFixtureNameForRequest(liveReq, 1, livePayload); got != name {
		t.Fatalf("kind 0x06 c0a00660257fe0 membership sibling fixture = %q, want %q", got, name)
	}

	responses := fixture.ResponsesForLiveRequest(livePayload)
	if len(responses) != 1 {
		t.Fatalf("kind 0x06 c0a00660257fe0 membership sibling response count = %d, want 1", len(responses))
	}
	if responses[0].RowKind != 0x05 || len(responses[0].Body) != 74 {
		t.Fatalf("kind 0x06 c0a00660257fe0 membership sibling response = %#x/%d, want 0x05/74",
			responses[0].RowKind, len(responses[0].Body))
	}

	mutated := selectedAccountKind06C0A00660257FE080000000MembershipSiblingPayload(t, fixture.CapturedRequestPayload, []byte{0x00, 0x00, 0x07, 0x00})
	mutated[17+14] ^= 0x55
	mutatedReq, err := ParseSelectedAccountRequest(mutated)
	if err != nil {
		t.Fatal(err)
	}
	if got := selectedAccountFixtureNameForRequest(mutatedReq, 1, mutated); got != "" {
		t.Fatalf("mutated kind 0x06 c0a00660257fe0 membership sibling fixture = %q, want none", got)
	}

	wrongTrailer := selectedAccountKind06C0A00660257FE080000000MembershipSiblingPayload(t, fixture.CapturedRequestPayload, []byte{0x00, 0x00, 0x04, 0x00})
	wrongReq, err := ParseSelectedAccountRequest(wrongTrailer)
	if err != nil {
		t.Fatal(err)
	}
	if got := selectedAccountFixtureNameForRequest(wrongReq, 1, wrongTrailer); got != "" {
		t.Fatalf("wrong-trailer kind 0x06 c0a00660257fe0 membership sibling fixture = %q, want none", got)
	}
}

func TestSelectedAccountKind06C0A006210E4ALateWorldStateUsesWorldStateFollowups(t *testing.T) {
	name := SAFixtureTowerSoloKind06_37
	fixture := loadSelectedAccountBurstFixtureForTest(t, name)
	body, trailer, ok := selectedAccountKind06BodyAndTrailer(fixture.CapturedRequestPayload)
	if !ok {
		t.Fatalf("%s missing kind 0x06 body", fixture.Name)
	}
	if !selectedAccountKind06C0A005210E4ABody(body) || !bytes.Equal(trailer, []byte{0x00, 0x00, 0x02, 0x80}) {
		t.Fatalf("%s body/trailer = %x/%x, want c0a005210e4a/00000280", fixture.Name, body, trailer)
	}

	livePayload := selectedAccountKind06C0A006210E4APayload(t, fixture.CapturedRequestPayload, []byte{0x00, 0x00, 0x03, 0x80})
	liveReq, err := ParseSelectedAccountRequest(livePayload)
	if err != nil {
		t.Fatal(err)
	}
	if got := selectedAccountFixtureNameForRequest(liveReq, 1, livePayload); got != name {
		t.Fatalf("kind 0x06 c0a006210e4a late-world-state fixture = %q, want %q", got, name)
	}

	responses := fixture.ResponsesForLiveRequest(livePayload)
	if len(responses) != 3 {
		t.Fatalf("kind 0x06 c0a006210e4a late-world-state response count = %d, want 3", len(responses))
	}
	wantKinds := []SelectedAccountKind{0x0b, 0x01, 0x02}
	wantLens := []int{1691, 302, 5}
	for i := range responses {
		if responses[i].RowKind != wantKinds[i] || len(responses[i].Body) != wantLens[i] {
			t.Fatalf("kind 0x06 c0a006210e4a late-world-state response %d = kind %#x len %d, want %#x/%d",
				i, responses[i].RowKind, len(responses[i].Body), wantKinds[i], wantLens[i])
		}
	}
}

func TestSelectedAccountKind06C0A006210E4ARegularWorldStateKeepsBaseFixture(t *testing.T) {
	name := SAFixtureTowerSoloKind06_35
	fixture := loadSelectedAccountBurstFixtureForTest(t, name)
	body, trailer, ok := selectedAccountKind06BodyAndTrailer(fixture.CapturedRequestPayload)
	if !ok {
		t.Fatalf("%s missing kind 0x06 body", fixture.Name)
	}
	if !selectedAccountKind06C0A006210E4ABody(body) || !bytes.Equal(trailer, []byte{0x00, 0x00, 0x05, 0x00}) {
		t.Fatalf("%s body/trailer = %x/%x, want c0a006210e4a/00000500", fixture.Name, body, trailer)
	}

	livePayload := selectedAccountKind06C0A006210E4APayload(t, fixture.CapturedRequestPayload, []byte{0x00, 0x00, 0x05, 0x00})
	liveReq, err := ParseSelectedAccountRequest(livePayload)
	if err != nil {
		t.Fatal(err)
	}
	if got := selectedAccountFixtureNameForRequest(liveReq, 1, livePayload); got != name {
		t.Fatalf("kind 0x06 c0a006210e4a base fixture = %q, want %q", got, name)
	}

	responses := fixture.ResponsesForLiveRequest(livePayload)
	if len(responses) != 1 {
		t.Fatalf("kind 0x06 c0a006210e4a base response count = %d, want 1", len(responses))
	}
	if responses[0].RowKind != 0x0b || len(responses[0].Body) != 1691 {
		t.Fatalf("kind 0x06 c0a006210e4a base response = %#x/%d, want 0x0b/1691",
			responses[0].RowKind, len(responses[0].Body))
	}
}

func TestSelectedAccountKind06C0A00621104ALateShortWorldStateSiblingUsesShortWorldStateFixture(t *testing.T) {
	name := SAFixtureTowerSoloKind06_42
	fixture := loadSelectedAccountBurstFixtureForTest(t, name)
	body, trailer, ok := selectedAccountKind06BodyAndTrailer(fixture.CapturedRequestPayload)
	if !ok {
		t.Fatalf("%s missing kind 0x06 body", fixture.Name)
	}
	if !selectedAccountKind06C0A00861024ABody(body) || !bytes.Equal(trailer, []byte{0x00, 0x00, 0x02, 0x00}) {
		t.Fatalf("%s body/trailer = %x/%x, want c0a00861024a/00000200", fixture.Name, body, trailer)
	}

	livePayload := selectedAccountKind06C0A00621104ALateShortWorldStateSiblingPayload(t, fixture.CapturedRequestPayload, []byte{0x00, 0x00, 0x06, 0x00})
	liveReq, err := ParseSelectedAccountRequest(livePayload)
	if err != nil {
		t.Fatal(err)
	}
	if got := selectedAccountFixtureNameForRequest(liveReq, 1, livePayload); got != name {
		t.Fatalf("kind 0x06 c0a00621104a late sibling fixture = %q, want %q", got, name)
	}

	responses := fixture.ResponsesForLiveRequest(livePayload)
	if len(responses) != 3 {
		t.Fatalf("kind 0x06 c0a00621104a late sibling response count = %d, want 3", len(responses))
	}
	wantKinds := []SelectedAccountKind{0x0b, 0x01, 0x02}
	wantLens := []int{18, 302, 5}
	for i := range responses {
		if responses[i].RowKind != wantKinds[i] || len(responses[i].Body) != wantLens[i] {
			t.Fatalf("kind 0x06 c0a00621104a late sibling response %d = kind %#x len %d, want %#x/%d",
				i, responses[i].RowKind, len(responses[i].Body), wantKinds[i], wantLens[i])
		}
	}

	mutated := selectedAccountKind06C0A00621104ALateShortWorldStateSiblingPayload(t, fixture.CapturedRequestPayload, []byte{0x00, 0x00, 0x06, 0x00})
	mutated[17+13] ^= 0x55
	mutatedReq, err := ParseSelectedAccountRequest(mutated)
	if err != nil {
		t.Fatal(err)
	}
	if got := selectedAccountFixtureNameForRequest(mutatedReq, 1, mutated); got != "" {
		t.Fatalf("mutated kind 0x06 c0a00621104a late sibling fixture = %q, want none", got)
	}

	earlySilentTrailer := selectedAccountKind06C0A00621104ALateShortWorldStateSiblingPayload(t, fixture.CapturedRequestPayload, []byte{0x00, 0x00, 0x02, 0x80})
	earlyReq, err := ParseSelectedAccountRequest(earlySilentTrailer)
	if err != nil {
		t.Fatal(err)
	}
	if got := selectedAccountFixtureNameForRequest(earlyReq, 1, earlySilentTrailer); got != "" {
		t.Fatalf("early-trailer kind 0x06 c0a00621104a late sibling fixture = %q, want none", got)
	}
}

func TestSelectedAccountKind06C0A006610E4AShortWorldStateSiblingUsesShortWorldStateFixture(t *testing.T) {
	name := SAFixtureTowerSoloKind06_42
	fixture := loadSelectedAccountBurstFixtureForTest(t, name)
	body, trailer, ok := selectedAccountKind06BodyAndTrailer(fixture.CapturedRequestPayload)
	if !ok {
		t.Fatalf("%s missing kind 0x06 body", fixture.Name)
	}
	if !selectedAccountKind06C0A00861024ABody(body) || !bytes.Equal(trailer, []byte{0x00, 0x00, 0x02, 0x00}) {
		t.Fatalf("%s body/trailer = %x/%x, want c0a00861024a/00000200", fixture.Name, body, trailer)
	}

	for _, trailer := range [][]byte{
		{0x00, 0x00, 0x03, 0x80},
		{0x00, 0x00, 0x04, 0x80},
	} {
		livePayload := selectedAccountKind06C0A006610E4AShortWorldStateSiblingPayload(t, fixture.CapturedRequestPayload, trailer)
		liveReq, err := ParseSelectedAccountRequest(livePayload)
		if err != nil {
			t.Fatal(err)
		}
		names := selectedAccountFixtureNamesForRequest(liveReq, 1, livePayload)
		if len(names) != 1 || names[0] != name {
			t.Fatalf("kind 0x06 c0a006610e4a sibling fixture for trailer %x = %v, want [%q]", trailer, names, name)
		}

		responses := fixture.ResponsesForLiveRequest(livePayload)
		if len(responses) != 3 {
			t.Fatalf("kind 0x06 c0a006610e4a sibling response count = %d, want 3", len(responses))
		}
		wantKinds := []SelectedAccountKind{0x0b, 0x01, 0x02}
		wantLens := []int{18, 302, 5}
		for i := range responses {
			if responses[i].RowKind != wantKinds[i] || len(responses[i].Body) != wantLens[i] {
				t.Fatalf("kind 0x06 c0a006610e4a sibling response %d = kind %#x len %d, want %#x/%d",
					i, responses[i].RowKind, len(responses[i].Body), wantKinds[i], wantLens[i])
			}
		}
	}

	mutated := selectedAccountKind06C0A006610E4AShortWorldStateSiblingPayload(t, fixture.CapturedRequestPayload, []byte{0x00, 0x00, 0x04, 0x80})
	mutated[17+13] ^= 0x55
	mutatedReq, err := ParseSelectedAccountRequest(mutated)
	if err != nil {
		t.Fatal(err)
	}
	if got := selectedAccountFixtureNameForRequest(mutatedReq, 1, mutated); got != "" {
		t.Fatalf("mutated kind 0x06 c0a006610e4a sibling fixture = %q, want none", got)
	}

	earlyTrailer := selectedAccountKind06C0A006610E4AShortWorldStateSiblingPayload(t, fixture.CapturedRequestPayload, []byte{0x00, 0x00, 0x04, 0x00})
	earlyReq, err := ParseSelectedAccountRequest(earlyTrailer)
	if err != nil {
		t.Fatal(err)
	}
	if got := selectedAccountFixtureNameForRequest(earlyReq, 1, earlyTrailer); got != "" {
		t.Fatalf("early-trailer kind 0x06 c0a006610e4a sibling fixture = %q, want none", got)
	}
}

func TestSelectedAccountKind06C0A001E1124AWithC1200074TailUsesWorldStateFixture(t *testing.T) {
	name := SAFixtureTowerSoloKind06_20
	fixture := loadSelectedAccountBurstFixtureForTest(t, name)
	body, trailer, ok := selectedAccountKind06BodyAndTrailer(fixture.CapturedRequestPayload)
	if !ok {
		t.Fatalf("%s missing kind 0x06 body", fixture.Name)
	}
	if len(body) != 57 || !bytes.Equal(trailer, []byte{0x00, 0x00, 0x00, 0x0c}) {
		t.Fatalf("%s body/trailer = %d/%x, want 57/0000000c", fixture.Name, len(body), trailer)
	}

	livePayload := selectedAccountKind06C0A001E1124AWithC1200074TailPayload(t, fixture.CapturedRequestPayload, body)
	liveReq, err := ParseSelectedAccountRequest(livePayload)
	if err != nil {
		t.Fatal(err)
	}
	if got := selectedAccountFixtureNameForRequest(liveReq, 1, livePayload); got != name {
		t.Fatalf("kind 0x06 c0a001e1124a/c1200074 fixture = %q, want %q", got, name)
	}

	responses := fixture.ResponsesForLiveRequest(livePayload)
	if len(responses) != 2 {
		t.Fatalf("kind 0x06 c0a001e1124a/c1200074 response count = %d, want 2", len(responses))
	}
	wantKinds := []SelectedAccountKind{0x05, 0x0b}
	wantLens := []int{63, 1691}
	for i := range responses {
		if responses[i].RowKind != wantKinds[i] || len(responses[i].Body) != wantLens[i] {
			t.Fatalf("kind 0x06 c0a001e1124a/c1200074 response %d = kind %#x len %d, want %#x/%d",
				i, responses[i].RowKind, len(responses[i].Body), wantKinds[i], wantLens[i])
		}
	}

	mutatedPrefix := append([]byte(nil), livePayload...)
	mutatedPrefix[17+56] ^= 0x55
	mutatedPrefixReq, err := ParseSelectedAccountRequest(mutatedPrefix)
	if err != nil {
		t.Fatal(err)
	}
	if got := selectedAccountFixtureNameForRequest(mutatedPrefixReq, 1, mutatedPrefix); got != "" {
		t.Fatalf("mutated-prefix kind 0x06 c0a001e1124a/c1200074 fixture = %q, want none", got)
	}

	mutatedTail := append([]byte(nil), livePayload...)
	mutatedTail[17+57+10] ^= 0x55
	mutatedTailReq, err := ParseSelectedAccountRequest(mutatedTail)
	if err != nil {
		t.Fatal(err)
	}
	if got := selectedAccountFixtureNameForRequest(mutatedTailReq, 1, mutatedTail); got != "" {
		t.Fatalf("mutated-tail kind 0x06 c0a001e1124a/c1200074 fixture = %q, want none", got)
	}
}

func selectedAccountKind06CombinedC0A007E027C12000B4Payload(t *testing.T, capturedPayload, prefixBody, childBody []byte) []byte {
	t.Helper()
	if len(prefixBody) != 15 {
		t.Fatalf("prefix body len = %d, want 15", len(prefixBody))
	}
	if len(childBody) < 13 {
		t.Fatalf("child body len = %d, want at least 13", len(childBody))
	}
	const bodyLen = 35
	livePayload := make([]byte, 17+bodyLen+4)
	copy(livePayload[:17], capturedPayload[:17])
	binary.BigEndian.PutUint32(livePayload[13:17], bodyLen)
	copy(livePayload[:8], []byte{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff, 0x12, 0x34})
	body := livePayload[17 : 17+bodyLen]
	copy(body[:15], prefixBody)
	copy(body[15:18], []byte{0x00, 0x00, 0x01})
	copy(body[18:26], childBody[5:13])
	copy(livePayload[17+bodyLen:], []byte{0x00, 0x00, 0x00, 0x08})
	return livePayload
}

func selectedAccountKind06CombinedC0A007E027C0E009A240Payload(t *testing.T, capturedPayload, prefixBody []byte) []byte {
	t.Helper()
	if len(prefixBody) != 15 {
		t.Fatalf("prefix body len = %d, want 15", len(prefixBody))
	}
	const bodyLen = 32
	livePayload := make([]byte, 17+bodyLen+4)
	copy(livePayload[:17], capturedPayload[:17])
	binary.BigEndian.PutUint32(livePayload[13:17], bodyLen)
	copy(livePayload[:8], []byte{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff, 0x12, 0x34})
	body := livePayload[17 : 17+bodyLen]
	copy(body[:15], prefixBody)
	copy(body[15:], []byte{
		0x00, 0x00, 0x01, 0x31, 0x98, 0x62, 0x86, 0xc0,
		0xe0, 0x09, 0xa2, 0x40, 0x00, 0x00, 0x02, 0x04,
		0x20,
	})
	copy(livePayload[17+bodyLen:], []byte{0x00, 0x00, 0x00, 0xa0})
	return livePayload
}

func selectedAccountKind06C0A001E1124AWithC1200074TailPayload(t *testing.T, capturedPayload, capturedBody []byte) []byte {
	t.Helper()
	if len(capturedBody) != 57 {
		t.Fatalf("captured body len = %d, want 57", len(capturedBody))
	}
	const bodyLen = 78
	livePayload := make([]byte, 17+bodyLen+4)
	copy(livePayload[:17], capturedPayload[:17])
	binary.BigEndian.PutUint32(livePayload[13:17], bodyLen)
	copy(livePayload[:8], []byte{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff, 0x12, 0x34})
	body := livePayload[17 : 17+bodyLen]
	copy(body[:len(capturedBody)], capturedBody)
	copy(body[len(capturedBody):], []byte{
		0x00, 0x00, 0x00, 0x0f, 0x19, 0x86, 0x28, 0x6c,
		0x12, 0x00, 0x07, 0x40, 0x00, 0x00, 0x00, 0x00,
		0x00, 0x00, 0x00, 0x00, 0x00,
	})
	copy(livePayload[17+bodyLen:], []byte{0x00, 0x00, 0x00, 0x80})
	return livePayload
}

func selectedAccountKind06C0A00161124AWorldStateSiblingPayload(t *testing.T, capturedPayload []byte, scalarByte byte) []byte {
	t.Helper()
	const bodyLen = 57
	livePayload := make([]byte, 17+bodyLen+4)
	copy(livePayload[:17], capturedPayload[:17])
	binary.BigEndian.PutUint32(livePayload[13:17], bodyLen)
	copy(livePayload[:8], []byte{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff, 0x12, 0x34})
	body := livePayload[17 : 17+bodyLen]
	copy(body, []byte{
		0x00, 0x00, 0x00, 0x00, 0x00, 0x31, 0x98, 0x62,
		0x86, 0xc0, 0xa0, 0x01, 0x61, 0x12, 0x4a, 0x00,
		0x00, 0x00, 0x01, 0xe3, 0x30, 0xc5, 0x0d,
		0x81, 0x40, 0x06, 0x42, scalarByte, 0x94, 0x00, 0x00,
		0x00, 0x05, 0xc6, 0x61, 0x8a, 0x1b, 0x02, 0x80,
		0x1d, 0x84, 0x31, 0x28, 0x00, 0x00, 0x00, 0x07,
		0x8c, 0xc3, 0x14, 0x36, 0x05, 0x00, 0x47, 0x08,
		0x52, 0x50,
	})
	copy(livePayload[17+bodyLen:], []byte{0x00, 0x00, 0x00, 0x0c})
	return livePayload
}

func selectedAccountKind06C0A00161124AExtendedWorldStateSiblingPayload(t *testing.T, capturedPayload []byte) []byte {
	t.Helper()
	body := selectedAccountKind06C0A00161124AExtendedWorldStateSiblingBodyBytes
	const bodyLen = 182
	if len(body) != bodyLen {
		t.Fatalf("extended c0a00161124a body len = %d, want %d", len(body), bodyLen)
	}
	livePayload := make([]byte, 17+bodyLen+4)
	copy(livePayload[:17], capturedPayload[:17])
	binary.BigEndian.PutUint32(livePayload[13:17], bodyLen)
	copy(livePayload[:8], []byte{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff, 0x12, 0x34})
	copy(livePayload[17:17+bodyLen], body)
	copy(livePayload[17+bodyLen:], []byte{0x00, 0x00, 0x01, 0x80})
	return livePayload
}

func selectedAccountKind06C0A00660257FC0WorldStateSiblingPayload(t *testing.T, capturedPayload, trailer []byte) []byte {
	t.Helper()
	if len(trailer) != 4 {
		t.Fatalf("trailer length = %d, want 4", len(trailer))
	}
	const bodyLen = 19
	livePayload := make([]byte, 17+bodyLen+4)
	copy(livePayload[:17], capturedPayload[:17])
	binary.BigEndian.PutUint32(livePayload[13:17], bodyLen)
	copy(livePayload[:8], []byte{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff, 0x12, 0x34})
	copy(livePayload[17:17+bodyLen], []byte{
		0x00, 0x00, 0x00, 0x00, 0x00, 0x31, 0x98, 0x62,
		0x86, 0xc0, 0xa0, 0x06, 0x60, 0x25, 0x7f, 0xc0,
		0x00, 0x00, 0x00,
	})
	copy(livePayload[17+bodyLen:], trailer)
	return livePayload
}

func selectedAccountKind06C0A00660257FE080000000MembershipSiblingPayload(t *testing.T, capturedPayload, trailer []byte) []byte {
	t.Helper()
	if len(trailer) != 4 {
		t.Fatalf("trailer length = %d, want 4", len(trailer))
	}
	const bodyLen = 20
	livePayload := make([]byte, 17+bodyLen+4)
	copy(livePayload[:17], capturedPayload[:17])
	binary.BigEndian.PutUint32(livePayload[13:17], bodyLen)
	copy(livePayload[:8], []byte{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff, 0x12, 0x34})
	copy(livePayload[17:17+bodyLen], []byte{
		0x00, 0x00, 0x00, 0x00, 0x00, 0x31, 0x98, 0x62,
		0x86, 0xc0, 0xa0, 0x06, 0x60, 0x25, 0x7f, 0xe0,
		0x80, 0x00, 0x00, 0x00,
	})
	copy(livePayload[17+bodyLen:], trailer)
	return livePayload
}

func selectedAccountKind06C0A006210E4APayload(t *testing.T, capturedPayload, trailer []byte) []byte {
	t.Helper()
	if len(trailer) != 4 {
		t.Fatalf("trailer length = %d, want 4", len(trailer))
	}
	const bodyLen = 16
	livePayload := make([]byte, 17+bodyLen+4)
	copy(livePayload[:17], capturedPayload[:17])
	binary.BigEndian.PutUint32(livePayload[13:17], bodyLen)
	copy(livePayload[:8], []byte{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff, 0x12, 0x34})
	copy(livePayload[17:17+bodyLen], []byte{
		0x00, 0x00, 0x00, 0x00, 0x00, 0x31, 0x98, 0x62,
		0x86, 0xc0, 0xa0, 0x06, 0x21, 0x0e, 0x4a, 0x00,
	})
	copy(livePayload[17+bodyLen:], trailer)
	return livePayload
}

func selectedAccountKind06C0A00621104ALateShortWorldStateSiblingPayload(t *testing.T, capturedPayload, trailer []byte) []byte {
	t.Helper()
	if len(trailer) != 4 {
		t.Fatalf("trailer length = %d, want 4", len(trailer))
	}
	const bodyLen = 16
	livePayload := make([]byte, 17+bodyLen+4)
	copy(livePayload[:17], capturedPayload[:17])
	binary.BigEndian.PutUint32(livePayload[13:17], bodyLen)
	copy(livePayload[:8], []byte{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff, 0x12, 0x34})
	copy(livePayload[17:17+bodyLen], []byte{
		0x00, 0x00, 0x00, 0x00, 0x00, 0x31, 0x98, 0x62,
		0x86, 0xc0, 0xa0, 0x06, 0x21, 0x10, 0x4a, 0x00,
	})
	copy(livePayload[17+bodyLen:], trailer)
	return livePayload
}

func selectedAccountKind06C0A006610E4AShortWorldStateSiblingPayload(t *testing.T, capturedPayload, trailer []byte) []byte {
	t.Helper()
	if len(trailer) != 4 {
		t.Fatalf("trailer length = %d, want 4", len(trailer))
	}
	const bodyLen = 16
	livePayload := make([]byte, 17+bodyLen+4)
	copy(livePayload[:17], capturedPayload[:17])
	binary.BigEndian.PutUint32(livePayload[13:17], bodyLen)
	copy(livePayload[:8], []byte{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff, 0x12, 0x34})
	copy(livePayload[17:17+bodyLen], []byte{
		0x00, 0x00, 0x00, 0x00, 0x00, 0x31, 0x98, 0x62,
		0x86, 0xc0, 0xa0, 0x06, 0x61, 0x0e, 0x4a, 0x00,
	})
	copy(livePayload[17+bodyLen:], trailer)
	return livePayload
}

func selectedAccountKind06C0E009A240Payload(t *testing.T, suffix, trailer []byte) []byte {
	t.Helper()
	if len(suffix) != 5 {
		t.Fatalf("suffix length = %d, want 5", len(suffix))
	}
	if len(trailer) != 4 {
		t.Fatalf("trailer length = %d, want 4", len(trailer))
	}
	var token [8]byte
	copy(token[:], []byte{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff, 0x12, 0x34})
	body := []byte{
		0x00, 0x00, 0x00, 0x00, 0x00, 0x31, 0x98, 0x62,
		0x86, 0xc0, 0xe0, 0x09, 0xa2, 0x40,
	}
	body = append(body, suffix...)
	var trailerArr [4]byte
	copy(trailerArr[:], trailer)
	return NewSelectedAccountRequest(token, SAKind06, body, trailerArr).Marshal()
}

func selectedAccountKind06C0E009A240PostShortWorldStateMergedPayload(t *testing.T) []byte {
	t.Helper()
	var token [8]byte
	copy(token[:], []byte{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff, 0x12, 0x34})
	body := []byte{
		0x00, 0x00, 0x00, 0x00, 0x00, 0x31, 0x98, 0x62,
		0x86, 0xc0, 0xe0, 0x09, 0xa2, 0x40, 0x00, 0x00,
		0x04, 0x84, 0x20, 0x00, 0x00, 0x01, 0x78, 0xcc,
		0x31, 0x43, 0x60, 0x50, 0x03, 0x30, 0x12, 0xb0,
		0x3f, 0xe0, 0x00, 0x00, 0x00,
	}
	return NewSelectedAccountRequest(token, SAKind06, body, [4]byte{0x00, 0x00, 0x05, 0x00}).Marshal()
}

func selectedAccountKind06C0A006220094WithTailPayload(t *testing.T, capturedPayload, capturedBody []byte) []byte {
	t.Helper()
	if !selectedAccountKind06C0A006220094Body(capturedBody) {
		t.Fatalf("captured body = %x, want c0a006220094 body", capturedBody)
	}
	const bodyLen = 29
	livePayload := make([]byte, 17+bodyLen+4)
	copy(livePayload[:17], capturedPayload[:17])
	binary.BigEndian.PutUint32(livePayload[13:17], bodyLen)
	copy(livePayload[:8], []byte{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff, 0x12, 0x34})
	body := livePayload[17 : 17+bodyLen]
	copy(body[:len(capturedBody)], capturedBody)
	copy(body[len(capturedBody):], []byte{
		0x00, 0x00, 0x0a, 0xc6, 0x61, 0x8a, 0x1b,
		0x02, 0x80, 0x19, 0x88, 0x22, 0x50,
	})
	copy(livePayload[17+bodyLen:], []byte{0x00, 0x00, 0x00, 0x1c})
	return livePayload
}

func selectedAccountKind06PayloadWithTrailer(t *testing.T, capturedPayload []byte, trailer []byte) []byte {
	t.Helper()
	if len(trailer) != 4 {
		t.Fatalf("trailer len = %d, want 4", len(trailer))
	}
	livePayload := append([]byte(nil), capturedPayload...)
	copy(livePayload[:8], []byte{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff, 0x12, 0x34})
	copy(livePayload[len(livePayload)-4:], trailer)
	return livePayload
}

func selectedAccountKind06A002LivePayload(t *testing.T, capturedPayload []byte, bodyLen int, trailer []byte) []byte {
	t.Helper()
	if len(trailer) != 4 {
		t.Fatalf("trailer len = %d, want 4", len(trailer))
	}
	livePayload := make([]byte, 17+bodyLen+4)
	copy(livePayload[:17], capturedPayload[:17])
	binary.BigEndian.PutUint32(livePayload[13:17], uint32(bodyLen))
	copy(livePayload[:8], []byte{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff, 0x12, 0x34})
	copy(livePayload[17:17+25], capturedPayload[17:17+25])
	for i := 17 + 25; i < 17+bodyLen; i++ {
		livePayload[i] = byte(0x40 + (i % 0x35))
	}
	copy(livePayload[17+bodyLen:], trailer)
	return livePayload
}

func TestSelectedAccountLargeKind06FixtureLookupUsesStablePrefix(t *testing.T) {
	name, fixture := selectedKind06FixtureByBodyLen(t, 900, 960)
	req, err := ParseSelectedAccountRequest(fixture.CapturedRequestPayload)
	if err != nil {
		t.Fatal(err)
	}
	if got := selectedAccountFixtureNameForRequest(req, 1, fixture.CapturedRequestPayload); got != name {
		t.Fatalf("large kind 0x06 content fixture = %q, want %q", got, name)
	}

	livePayload := append([]byte(nil), fixture.CapturedRequestPayload...)
	bodyLen, ok := selectedAccountRequestDeclaredBodyLen(livePayload)
	if !ok {
		t.Fatal("large kind 0x06 payload missing body length")
	}
	bodyStart := 17
	bodyEnd := bodyStart + bodyLen
	if bodyLen < 160 {
		t.Fatalf("large kind 0x06 body len = %d, want >= 160", bodyLen)
	}
	copy(livePayload[:8], []byte{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff, 0x12, 0x34})
	copy(livePayload[bodyEnd:], []byte{0x00, 0x00, 0x00, 0x20})
	livePayload[bodyStart+150] ^= 0x5a
	liveReq, err := ParseSelectedAccountRequest(livePayload)
	if err != nil {
		t.Fatal(err)
	}
	if got := selectedAccountFixtureNameForRequest(liveReq, 1, livePayload); got != name {
		t.Fatalf("large kind 0x06 stable-prefix fixture = %q, want %q", got, name)
	}

	mutatedPrefix := append([]byte(nil), livePayload...)
	mutatedPrefix[bodyStart+32] ^= 0x5a
	mutatedReq, err := ParseSelectedAccountRequest(mutatedPrefix)
	if err != nil {
		t.Fatal(err)
	}
	if got := selectedAccountFixtureNameForRequest(mutatedReq, 1, mutatedPrefix); got == name {
		t.Fatalf("large kind 0x06 mutated prefix still matched fixture %q", name)
	}
}

func assertSelectedFixtureRows(t *testing.T, name string, wantKinds []SelectedAccountKind, wantLens []int) {
	t.Helper()
	fixture := loadSelectedAccountBurstFixtureForTest(t, name)
	if len(fixture.Responses) != len(wantKinds) || len(fixture.Responses) != len(wantLens) {
		t.Fatalf("%s response count = %d, want %d", name, len(fixture.Responses), len(wantKinds))
	}
	for i := range fixture.Responses {
		if fixture.Responses[i].RowKind != wantKinds[i] || len(fixture.Responses[i].Body) != wantLens[i] {
			t.Fatalf("%s response %d = kind %#x len %d", name, i, fixture.Responses[i].RowKind, len(fixture.Responses[i].Body))
		}
	}
}

func loadSelectedAccountBurstFixtureForTest(t *testing.T, name string) SelectedAccountBurstFixture {
	t.Helper()
	fixture, ok, err := LoadSelectedAccountBurstFixture(name)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatalf("%s not loaded", name)
	}
	return fixture
}

func selectedKind06FixtureByBodyLen(t *testing.T, minLen, maxLen int) (string, SelectedAccountBurstFixture) {
	t.Helper()
	for _, name := range selectedAccountKind06FixtureNames {
		fixture, ok, err := LoadSelectedAccountBurstFixture(name)
		if err != nil {
			t.Fatal(err)
		}
		if !ok {
			t.Fatalf("%s not loaded", name)
		}
		if fixture.RequestBodyLen >= minLen && fixture.RequestBodyLen <= maxLen {
			return name, fixture
		}
	}
	t.Fatalf("no kind 0x06 fixture with body len in [%d,%d]", minLen, maxLen)
	return "", SelectedAccountBurstFixture{}
}

func containsSelectedAccountBitPattern(payload, pattern []byte) bool {
	if len(pattern) == 0 || len(pattern) > len(payload) {
		return false
	}
	patternBits := len(pattern) * 8
	for bitOffset := 0; bitOffset+patternBits <= len(payload)*8; bitOffset++ {
		if bitRangeEqual(payload, bitOffset, pattern, patternBits) {
			return true
		}
	}
	return false
}

func TestLoadGeneratedResponseFixture(t *testing.T) {
	fixture, ok, err := LoadGeneratedResponseFixture(0x00ce)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("generated 0x00ce fixture not loaded")
	}
	if fixture.Name != GeneratedFixtureTowerSoloRoster ||
		fixture.SourcePath != towerSoloGoldFixtureSource ||
		fixture.FrameOrder != 110 ||
		fixture.Token != 0x00ce ||
		fixture.Ordinal != 1 ||
		len(fixture.Payload) != 4177 {
		t.Fatalf("generated fixture = %+v len=%d", fixture, len(fixture.Payload))
	}
	if got := hex.EncodeToString(fixture.Payload[:5]); got != "00c800ce18" {
		t.Fatalf("generated fixture head = %s", got)
	}

	firstSummary, ok, err := LoadGeneratedResponseFixtureForOrdinal(0x00cd, 1)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("generated 0x00cd ordinal 1 fixture not loaded")
	}
	secondSummary, ok, err := LoadGeneratedResponseFixtureForOrdinal(0x00cd, 2)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("generated 0x00cd ordinal 2 fixture not loaded")
	}
	if firstSummary.FrameOrder != 181 || secondSummary.FrameOrder != 504 ||
		firstSummary.Ordinal != 1 || secondSummary.Ordinal != 2 ||
		len(firstSummary.Payload) != 36 || len(secondSummary.Payload) != 36 {
		t.Fatalf("summary fixtures = %+v %+v", firstSummary, secondSummary)
	}
	if hex.EncodeToString(firstSummary.Payload) == hex.EncodeToString(secondSummary.Payload) {
		t.Fatal("summary fixtures should be occurrence-distinct")
	}
	if got := hex.EncodeToString(secondSummary.Payload); got != "00c800cd1bfffffffffffffffc00000001a89ec1d608107004b800000028800000074000" {
		t.Fatalf("second summary payload = %s", got)
	}

	first02BE, ok, err := LoadGeneratedResponseFixtureForOrdinal(0x02be, 1)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("generated 0x02be ordinal 1 fixture not loaded")
	}
	second02BE, ok, err := LoadGeneratedResponseFixtureForOrdinal(0x02be, 2)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("generated 0x02be ordinal 2 fixture not loaded")
	}
	director0068, ok, err := LoadGeneratedResponseFixtureForOrdinal(0x0068, 1)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("generated 0x0068 fixture not loaded")
	}
	if first02BE.FrameOrder != 191 || second02BE.FrameOrder != 208 ||
		first02BE.Token != 0x02be || second02BE.Token != 0x02be ||
		len(first02BE.Payload) != 9 || len(second02BE.Payload) != 9 {
		t.Fatalf("0x02be fixtures = %+v %+v", first02BE, second02BE)
	}
	if director0068.FrameOrder != 214 || director0068.Token != 0x0068 || len(director0068.Payload) != 9 {
		t.Fatalf("0x0068 fixture = %+v len=%d", director0068, len(director0068.Payload))
	}
}

func TestLoadVenusMissionRosterGeneratedResponseFixture(t *testing.T) {
	fixture, ok, err := LoadVenusMissionRosterGeneratedResponseFixture()
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("Venus generated 0x00ce roster fixture not loaded")
	}
	if fixture.Name != GeneratedFixtureVenusMissionRoster ||
		fixture.SourcePath != venusMissionInventoryFixtureSource ||
		fixture.FrameOrder != 566 ||
		fixture.Token != 0x00ce ||
		fixture.Ordinal != 1 ||
		len(fixture.Payload) != 4177 {
		t.Fatalf("Venus generated fixture = %+v len=%d", fixture, len(fixture.Payload))
	}
	if got := hex.EncodeToString(fixture.Payload[:5]); got != "00c800ce18" {
		t.Fatalf("Venus generated fixture head = %s", got)
	}
}

func TestLoadCreateEmptyRosterGeneratedResponseFixture(t *testing.T) {
	fixture, ok, err := LoadCreateEmptyRosterGeneratedResponseFixture()
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("create empty roster fixture not loaded")
	}
	if fixture.Name != GeneratedFixtureCreateEmptyRoster ||
		fixture.SourcePath != createCharacterFixtureSource ||
		fixture.FrameOrder != 256 ||
		fixture.Token != 0x00ce ||
		fixture.Ordinal != 1 ||
		len(fixture.Payload) != 2149 {
		t.Fatalf("create empty roster fixture = %+v len=%d", fixture, len(fixture.Payload))
	}
	if got := hex.EncodeToString(fixture.Payload[:5]); got != "00c800ce18" {
		t.Fatalf("create empty roster head = %s", got)
	}
}

func TestLoadRetailPrefaceFixture(t *testing.T) {
	fixture, ok, err := LoadRetailPrefaceFixture("")
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("retail preface fixture not loaded")
	}
	if fixture.Name != RetailPrefaceFixtureTowerSoloGold ||
		fixture.SourcePath != towerSoloGoldFixtureSource ||
		fixture.FrameOrder != 99 ||
		fixture.Context != 0 ||
		len(fixture.Payload) != 130 {
		t.Fatalf("retail preface fixture metadata = %+v len=%d", fixture, len(fixture.Payload))
	}
	if got := hex.EncodeToString(fixture.Payload[:12]); got != "00c844455354494e5901acd9" {
		t.Fatalf("retail preface fixture head = %s", got)
	}
	if got := hex.EncodeToString(fixture.Payload[10:]); got == hex.EncodeToString(NewRetailPrefaceResponse(nil).Marshal()[10:]) {
		t.Fatal("retail preface fixture opaque material should not be the zero synthetic fallback")
	}
}

func TestLoadDirectorActivityStatusFixture(t *testing.T) {
	fixture, ok, err := LoadDirectorActivityStatusFixture(DirectorFixtureTowerSoloSubtype4)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("director/activity subtype 4 fixture not loaded")
	}
	if fixture.Name != DirectorFixtureTowerSoloSubtype4 ||
		fixture.SourcePath != towerSoloGoldFixtureSource ||
		fixture.FrameOrder != 227 ||
		fixture.Subtype != DirectorActivitySubtypeDirectorSelection ||
		len(fixture.Payload) != 189 {
		t.Fatalf("director/activity fixture metadata = %+v len=%d", fixture, len(fixture.Payload))
	}
	if got := hex.EncodeToString(fixture.Payload[:7]); got != "00c8080410e09f" {
		t.Fatalf("director/activity fixture head = %s", got)
	}

	rewritten, ok := RewriteDirectorActivityStatusToken(fixture.Payload, []byte{0xac, 0x02})
	if !ok {
		t.Fatal("director/activity fixture token rewrite failed")
	}
	if got := hex.EncodeToString(rewritten[:8]); got != "00c8080410ac0222" {
		t.Fatalf("rewritten director/activity fixture head = %s", got)
	}
	if len(rewritten) != 181 {
		t.Fatalf("rewritten director/activity fixture len = %d, want 181", len(rewritten))
	}
}

func TestLoadWorldMissionDirectorActivityStatusFixture(t *testing.T) {
	fixture, ok, err := LoadDirectorActivityStatusFixture(DirectorFixtureWorldMissionSubtype4)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("world-mission director/activity subtype 4 fixture not loaded")
	}
	if fixture.SourcePath != venusMissionFixtureSource ||
		fixture.FrameOrder != 13785 ||
		fixture.Subtype != DirectorActivitySubtypeDirectorSelection ||
		len(fixture.Payload) != 191 {
		t.Fatalf("world-mission director/activity fixture metadata = %+v len=%d", fixture, len(fixture.Payload))
	}
	if got := hex.EncodeToString(fixture.Payload[:7]); got != "00c80804108292" {
		t.Fatalf("world-mission director/activity fixture head = %s", got)
	}
}

func TestLoadActivityStateFixture(t *testing.T) {
	fixture, ok, err := LoadActivityStateFixture("")
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("activity-state fixture not loaded")
	}
	if fixture.Name != ActivityStateFixtureHardware20260609PeerOne ||
		fixture.SourcePath != activityStateFixtureSource ||
		fixture.FrameOrder != 723 ||
		fixture.Context != 22 {
		t.Fatalf("activity-state fixture metadata = %+v", fixture)
	}
	if fixture.State.Report.Marker != 0x24 || fixture.State.TailMarker != 0x0c020004 || fixture.State.WorldToken != 0xaae1b8b0 {
		t.Fatalf("activity-state fixture state = %+v", fixture.State)
	}

	endpoint, err := SockAddrForEndpoint("127.0.0.1:3074")
	if err != nil {
		t.Fatal(err)
	}
	state := fixture.State
	state.RewriteWorldEndpoint(endpoint)
	payload := state.Marshal()
	if got := hex.EncodeToString(payload[0x1a:0x20]); got != "7f000001020c" {
		t.Fatalf("rewritten private endpoint = %s", got)
	}
	if got := hex.EncodeToString(payload[0x2c:0x32]); got != "7f000001020c" {
		t.Fatalf("rewritten public endpoint = %s", got)
	}
	if got := hex.EncodeToString(payload[0x6c:0x70]); got != "7f000001" {
		t.Fatalf("rewritten world IP = %s", got)
	}
}
