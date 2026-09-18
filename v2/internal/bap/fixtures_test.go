package bap

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"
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
		if strings.HasPrefix(name, "strike-") {
			if def.source != strikeFixtureSource {
				t.Fatalf("%s wrong strike source", name)
			}
			continue
		}
		if strings.HasPrefix(name, "city-") {
			if def.source != cityArrivalSource {
				t.Fatalf("%s wrong City source", name)
			}
			continue
		}
		if strings.HasPrefix(name, "guardian-") {
			if def.source != guardianSource {
				t.Fatalf("%s wrong Guardian source", name)
			}
			continue
		}
		if strings.HasPrefix(name, "devils-refinery-") {
			if def.source != devilsRefineryFixtureSource {
				t.Fatalf("%s wrong Refinery source: %s", name, def.source)
			}
			continue
		}
		if strings.HasPrefix(name, "restoration-") || strings.HasPrefix(name, "mothyards-") || strings.HasPrefix(name, "shore-") || strings.HasPrefix(name, "warmind-") || strings.HasPrefix(name, "dark-within-") || strings.HasPrefix(name, "lunar-") {
			if def.source != restorationFixtureSource {
				t.Fatalf("%s wrong Restoration source: %s", name, def.source)
			}
			continue
		}
		if name == SAFixtureMarsPatrolActivityState || name == SAFixtureCosmodromePatrolSetup || strings.HasPrefix(name, "patrol-") {
			if def.source != marsExclusionFixtureSource {
				t.Fatalf("%s source = %q, want %q", name, def.source, marsExclusionFixtureSource)
			}
			continue
		}
		if strings.HasPrefix(name, "venus-20260728-") {
			if def.source != venusMissionFixtureSource {
				t.Fatalf("%s source = %q, want %q", name, def.source, venusMissionFixtureSource)
			}
			continue
		}
		if strings.HasPrefix(name, "venus-eye-20260730-") {
			if def.source != venusEyeMissionFixtureSource {
				t.Fatalf("%s source = %q, want %q", name, def.source, venusEyeMissionFixtureSource)
			}
			continue
		}
		if strings.HasPrefix(name, "tower-20260529-mission-host-") {
			if def.source != towerMissionHostFixtureSource {
				t.Fatalf("%s source = %q, want %q", name, def.source, towerMissionHostFixtureSource)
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
		if strings.HasPrefix(name, "strike-") {
			if def.source != strikeFixtureSource {
				t.Fatalf("%s wrong strike source", name)
			}
			continue
		}
		if strings.HasPrefix(name, "city-") {
			if def.source != cityArrivalSource {
				t.Fatalf("%s wrong City source", name)
			}
			continue
		}
		if strings.HasPrefix(name, "guardian-") {
			if def.source != guardianSource {
				t.Fatalf("%s wrong Guardian source", name)
			}
			continue
		}
		if strings.HasPrefix(name, "restoration-") || strings.HasPrefix(name, "mothyards-") || strings.HasPrefix(name, "shore-") || strings.HasPrefix(name, "warmind-") || strings.HasPrefix(name, "dark-within-") || strings.HasPrefix(name, "lunar-") {
			if def.source != restorationFixtureSource {
				t.Fatalf("%s wrong Restoration source: %s", name, def.source)
			}
			continue
		}
		if name == DirectorFixtureMoonDarkBeyondSubtype4 {
			if def.source != moonDarkBeyondFixtureSource {
				t.Fatalf("%s source = %q, want %q", name, def.source, moonDarkBeyondFixtureSource)
			}
			continue
		}
		if name == DirectorFixtureMarsExclusionZoneSubtype4 || name == DirectorFixtureCosmodromePatrolSubtype4 {
			if def.source != marsExclusionFixtureSource {
				t.Fatalf("%s source = %q, want %q", name, def.source, marsExclusionFixtureSource)
			}
			continue
		}
		if name == DirectorFixtureWorldMissionSubtype4 || name == DirectorFixtureVenusPeerReservationStatus {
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
		if strings.HasPrefix(name, "strike-") {
			if def.sourcePath != strikeFixtureSource {
				t.Fatalf("%s wrong strike source", name)
			}
			continue
		}
		if strings.HasPrefix(name, "city-") {
			if def.sourcePath != cityArrivalSource {
				t.Fatalf("%s wrong City source", name)
			}
			continue
		}
		if strings.HasPrefix(name, "guardian-") {
			if def.sourcePath != guardianSource {
				t.Fatalf("%s wrong Guardian source", name)
			}
			continue
		}
		if strings.HasPrefix(name, "restoration-") || strings.HasPrefix(name, "mothyards-") || strings.HasPrefix(name, "shore-") || strings.HasPrefix(name, "warmind-") || strings.HasPrefix(name, "dark-within-") || strings.HasPrefix(name, "lunar-") {
			if def.sourcePath != restorationFixtureSource {
				t.Fatalf("%s wrong Restoration source: %s", name, def.sourcePath)
			}
			continue
		}
		if name == "zavala-restoration-p0" || name == "zavala-restoration-p4" {
			if def.sourcePath != "captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl" {
				t.Fatalf("%s wrong quest source: %s", name, def.sourcePath)
			}
			continue
		}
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
		if strings.HasPrefix(name, "mars-exclusion-zone-") {
			if def.sourcePath != marsExclusionFixtureSource {
				t.Fatalf("%s source = %q, want %q", name, def.sourcePath, marsExclusionFixtureSource)
			}
			continue
		}
		if strings.HasPrefix(name, "cosmodrome-patrol-") {
			if def.sourcePath != marsExclusionFixtureSource {
				t.Fatalf("%s source = %q, want %q", name, def.sourcePath, marsExclusionFixtureSource)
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

func TestWarmPatrolPlainsOasisActivityAuthorityFixture(t *testing.T) {
	if err := WarmPatrolPlainsOasisActivityAuthorityFixture(); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{
		ResourceFixtureCosmodromePatrolPostDirectorOne,
		ResourceFixtureCosmodromePatrolPostDirectorTwo,
		ResourceFixtureCosmodromePatrolActivityPrepOne,
		ResourceFixtureCosmodromePatrolActivityPrepTwo,
		ResourceFixtureCosmodromePatrolActivityPrepThree,
		ResourceFixtureCosmodromePatrolActivityPrepFour,
	} {
		resourceFixtureCache.RLock()
		cached, ok := resourceFixtureCache.entries[name]
		resourceFixtureCache.RUnlock()
		if !ok || cached.err != nil || !cached.ok {
			t.Fatalf("fixture %q was not successfully cached: %#v", name, cached)
		}
	}
}

func TestSelectedAccountLargeOpaqueRowsStayFixtureBacked(t *testing.T) {
	found := make(map[SelectedAccountKind]int)
	for name, def := range selectedAccountFixtureDefs {
		if name == SAFixtureMarsPatrolActivityState || name == SAFixtureCosmodromePatrolSetup || strings.HasPrefix(name, "venus-20260728-") || strings.HasPrefix(name, "venus-eye-20260730-") {
			continue
		}
		wantSource := towerSoloGoldFixtureSource
		if strings.HasPrefix(name, "strike-") {
			wantSource = strikeFixtureSource
		}
		if strings.HasPrefix(name, "patrol-") {
			wantSource = marsExclusionFixtureSource
		}
		if strings.HasPrefix(name, "city-") {
			if def.source != cityArrivalSource {
				t.Fatalf("%s wrong City source", name)
			}
			continue
		}
		if strings.HasPrefix(name, "guardian-") {
			if def.source != guardianSource {
				t.Fatalf("%s wrong Guardian source", name)
			}
			continue
		}
		if strings.HasPrefix(name, "restoration-") || strings.HasPrefix(name, "mothyards-") || strings.HasPrefix(name, "shore-") || strings.HasPrefix(name, "warmind-") || strings.HasPrefix(name, "dark-within-") || strings.HasPrefix(name, "lunar-") {
			wantSource = restorationFixtureSource
		}
		if strings.HasPrefix(name, "tower-20260529-") {
			wantSource = towerMissionHostFixtureSource
		}
		if strings.HasPrefix(name, "devils-refinery-") {
			wantSource = devilsRefineryFixtureSource
		}
		if def.source != wantSource {
			t.Fatalf("%s source = %q, want %q", name, def.source, wantSource)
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
		{
			name:       SAFixtureVenusMissionMembership6,
			frameOrder: 13935,
			context:    27,
			kind:       SAMembershipAcknowledgement,
			kinds:      []SelectedAccountKind{0x05},
			lens:       []int{6},
		},
		{
			name:       SAFixtureVenusMissionWorldHandoff,
			frameOrder: 13963,
			context:    31,
			kind:       SAClientAuthoritativeDataUpdate,
			kinds:      []SelectedAccountKind{0x0b, 0x01, 0x02, 0x05, 0x0b},
			lens:       []int{116, 342, 5, 5856, 1886},
		},
		{
			name:       SAFixtureVenusMissionHandoffMember7,
			frameOrder: 14013,
			context:    32,
			kind:       SAMembershipAcknowledgement,
			kinds:      []SelectedAccountKind{0x01, 0x02},
			lens:       []int{342, 5},
		},
		{
			name:       SAFixtureVenusMissionHandoffKind06,
			frameOrder: 14019,
			context:    34,
			kind:       SAKind06,
			kinds:      []SelectedAccountKind{0x05},
			lens:       []int{101},
		},
		{
			name:       SAFixtureVenusMissionPeerPrep,
			frameOrder: 14094,
			context:    40,
			kind:       SAClientAuthoritativeDataUpdate,
			kinds:      []SelectedAccountKind{0x0b, 0x01, 0x02},
			lens:       []int{1769, 342, 5},
		},
		{
			name:       SAFixtureVenusMissionPostPeerAuth,
			frameOrder: 14107,
			context:    42,
			kind:       SAClientAuthoritativeDataUpdate,
			kinds:      []SelectedAccountKind{0x0b, 0x01, 0x02},
			lens:       []int{38, 342, 5},
		},
		{
			name:       SAFixtureVenusEyePrimaryAuthority23,
			frameOrder: 31132,
			context:    120,
			kind:       SAClientAuthoritativeDataUpdate,
			kinds:      []SelectedAccountKind{0x05, 0x0b, 0x01, 0x02},
			lens:       []int{22, 1779, 342, 5},
		},
		{
			name:       SAFixtureVenusEyeWorldAuthority23,
			frameOrder: 31117,
			context:    89,
			kind:       SAClientAuthoritativeDataUpdate,
			kinds:      []SelectedAccountKind{0x05, 0x0b, 0x01, 0x02},
			lens:       []int{45, 39, 195, 5},
		},
		{
			name:       SAFixtureVenusMissionHostSetup,
			frameOrder: 14192,
			context:    3,
			kind:       SAJoinRequest,
			kinds:      []SelectedAccountKind{0x04, 0x05, 0x00, 0x0b, 0x01, 0x02, 0x05},
			lens:       []int{398, 43, 1536, 7297, 195, 5, 339},
		},
		{
			name:       SAFixtureVenusMissionHostState,
			frameOrder: 14209,
			context:    6,
			kind:       SAClientAuthoritativeDataUpdate,
			kinds:      []SelectedAccountKind{0x05},
			lens:       []int{1245},
		},
		{
			name:       SAFixtureVenusMissionHostAuthorize,
			frameOrder: 14215,
			context:    8,
			kind:       SAClientAuthoritativeDataUpdate,
			kinds:      []SelectedAccountKind{0x0b, 0x01, 0x02},
			lens:       []int{216, 195, 5},
		},
		{
			name:       SAFixtureVenusMissionHostMember3,
			frameOrder: 14224,
			context:    9,
			kind:       SAMembershipAcknowledgement,
			kinds:      []SelectedAccountKind{0x0b, 0x01, 0x02},
			lens:       []int{116, 195, 5},
		},
		{
			name:       SAFixtureVenusMissionHostMember4,
			frameOrder: 14232,
			context:    10,
			kind:       SAMembershipAcknowledgement,
			kinds:      []SelectedAccountKind{0x0b},
			lens:       []int{19},
		},
		{
			name:       SAFixtureVenusMissionHostStateSync,
			frameOrder: 14262,
			context:    12,
			kind:       SelectedAccountKind(0x20),
			kinds:      []SelectedAccountKind{0x05},
			lens:       []int{6},
		},
		{
			name:       SAFixtureVenusMissionHostLocalFinish,
			frameOrder: 25735,
			context:    312,
			kind:       SAClientAuthoritativeDataUpdate,
			kinds:      []SelectedAccountKind{0x05, 0x0b, 0x2a, 0x01, 0x02},
			lens:       []int{63, 1701, 2, 302, 5},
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

func TestVenusMissionSuppressesTowerRefreshInspirationsResponse(t *testing.T) {
	req := SelectedAccountRequest{Kind: SARefreshInspirations}
	names, overridden := selectedAccountVenusFixtureNamesOverride(req, 1)
	if !overridden || len(names) != 0 {
		t.Fatalf("Venus refresh override = names %#v overridden %v, want explicit silence", names, overridden)
	}

	req.Kind = SAJoinRequest
	names, overridden = selectedAccountVenusFixtureNamesOverride(req, 1)
	if !overridden || !sameStrings(names, []string{SAFixtureTowerSoloSetup}) {
		t.Fatalf("Venus join override = names %#v overridden %v", names, overridden)
	}

	for _, tc := range []struct {
		kind    SelectedAccountKind
		ordinal int
		trailer uint32
	}{
		{kind: SAMembershipAcknowledgement, ordinal: 3, trailer: 5},
		{kind: SASendClientHeartbeat, ordinal: 4},
	} {
		req = SelectedAccountRequest{Kind: tc.kind}
		binary.BigEndian.PutUint32(req.Trailer[:], tc.trailer)
		names, overridden = selectedAccountVenusFixtureNamesOverride(req, tc.ordinal)
		if !overridden || len(names) != 0 {
			t.Fatalf("Venus capture-silent kind %#x ordinal %d = names %#v overridden %v",
				tc.kind, tc.ordinal, names, overridden)
		}
	}
}

func TestVenusMissionLateCompactAuthRemainsSilent(t *testing.T) {
	req := SelectedAccountRequest{
		Kind:    SAClientAuthoritativeDataUpdate,
		Body:    []byte{0x00, 0x00, 0x00},
		Trailer: [4]byte{0x00, 0xee, 0x00, 0x00},
	}
	names, overridden := selectedAccountVenusFixtureNamesOverride(req, 10)
	if !overridden || len(names) != 0 {
		t.Fatalf("late compact Venus auth override = names %#v overridden %v", names, overridden)
	}
}

func TestVenusMissionWorldHandoffUsesBodyShapeNotOrdinal(t *testing.T) {
	for _, tc := range []struct {
		name    string
		ordinal int
		body    []byte
	}{
		{name: "hardware-c2", ordinal: 9, body: append(make([]byte, 4), append([]byte{0xc2}, make([]byte, 125)...)...)},
		{name: "rpcs3-b1", ordinal: 10, body: append(make([]byte, 4), append([]byte{0xb1}, make([]byte, 116)...)...)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := SelectedAccountRequest{Kind: SAClientAuthoritativeDataUpdate, Body: tc.body}
			names, overridden := selectedAccountVenusFixtureNamesOverride(req, tc.ordinal)
			if !overridden || !sameStrings(names, []string{SAFixtureVenusMissionWorldHandoff}) {
				t.Fatalf("handoff override = names %#v overridden %v", names, overridden)
			}
		})
	}
}

func TestLoadVenusWorldSelectedAccountFixtures(t *testing.T) {
	tests := []struct {
		name       string
		frameOrder int
		context    uint32
		kind       SelectedAccountKind
		kinds      []SelectedAccountKind
		lens       []int
	}{
		{
			name:       SAFixtureVenusWorldSetup,
			frameOrder: 13939,
			context:    3,
			kind:       SAJoinRequest,
			kinds:      []SelectedAccountKind{0x04, 0x05, 0x00, 0x0b, 0x01, 0x02, 0x05},
			lens:       []int{398, 43, 1536, 7297, 195, 5, 339},
		},
		{
			name:       SAFixtureVenusWorldInit,
			frameOrder: 13960,
			context:    10,
			kind:       SAClientAuthoritativeDataUpdate,
			kinds:      []SelectedAccountKind{0x05, 0x0b, 0x01, 0x02, 0x05},
			lens:       []int{6, 117, 195, 5, 29108},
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
			if fixture.CapturedFrameOrder != tc.frameOrder || fixture.RequestContext != tc.context || fixture.RequestKind != tc.kind {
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

func TestVenusWorldResponseBatchPlanPreservesCapturedWaves(t *testing.T) {
	for _, tc := range []struct {
		fixture string
		want    []selectedAccountResponseBatchPlan
	}{
		{
			fixture: SAFixtureVenusMissionWorldHandoff,
			want: []selectedAccountResponseBatchPlan{
				{start: 0, end: 3},
				{start: 3, end: 5, delayBefore: 97 * time.Millisecond},
			},
		},
		{
			fixture: SAFixtureVenusMissionHandoffMember7,
			want: []selectedAccountResponseBatchPlan{
				{start: 0, end: 2, delayBefore: 78 * time.Millisecond},
			},
		},
		{
			fixture: SAFixtureVenusMissionHandoffKind06,
			want: []selectedAccountResponseBatchPlan{
				{start: 0, end: 1, delayBefore: 502 * time.Millisecond},
			},
		},
		{
			fixture: SAFixtureVenusWorldSetup,
			want: []selectedAccountResponseBatchPlan{
				{start: 0, end: 4},
				{start: 4, end: 7, delayBefore: 301 * time.Millisecond},
			},
		},
		{
			fixture: SAFixtureVenusWorldInit,
			want: []selectedAccountResponseBatchPlan{
				{start: 0, end: 4},
				{start: 4, end: 5, delayBefore: 94 * time.Millisecond},
			},
		},
		{
			fixture: SAFixtureVenusMissionPeerPrep,
			want: []selectedAccountResponseBatchPlan{
				{start: 0, end: 1, delayBefore: 137 * time.Millisecond},
				{start: 1, end: 3, delayBefore: 297 * time.Millisecond},
			},
		},
		{
			fixture: SAFixtureVenusMissionHostSetup,
			want: []selectedAccountResponseBatchPlan{
				{start: 0, end: 4},
				{start: 4, end: 7, delayBefore: 296 * time.Millisecond},
			},
		},
		{
			fixture: SAFixtureVenusMissionPostPeerAuth,
			want: []selectedAccountResponseBatchPlan{
				{start: 0, end: 3, delayBefore: 250 * time.Millisecond},
			},
		},
		{
			fixture: SAFixtureVenusWorldPostPeerAuth,
			want: []selectedAccountResponseBatchPlan{
				{start: 0, end: 3, delayBefore: 250 * time.Millisecond},
			},
		},
		{
			fixture: SAFixtureVenusEyePrimaryAuthority23,
			want: []selectedAccountResponseBatchPlan{
				{start: 0, end: 1, delayBefore: 109 * time.Millisecond},
				{start: 1, end: 2, delayBefore: 94 * time.Millisecond},
				{start: 2, end: 4, delayBefore: 296 * time.Millisecond},
			},
		},
		{
			fixture: SAFixtureVenusEyeWorldAuthority23,
			want: []selectedAccountResponseBatchPlan{
				{start: 0, end: 4, delayBefore: 405 * time.Millisecond},
			},
		},
		{
			fixture: SAFixtureVenusMissionHostState,
			want: []selectedAccountResponseBatchPlan{
				{start: 0, end: 1, delayBefore: 185 * time.Millisecond},
			},
		},
		{
			fixture: SAFixtureVenusMissionHostAuthorize,
			want: []selectedAccountResponseBatchPlan{
				{start: 0, end: 3, delayBefore: 94 * time.Millisecond},
			},
		},
		{
			fixture: SAFixtureVenusMissionHostMember3,
			want: []selectedAccountResponseBatchPlan{
				{start: 0, end: 3, delayBefore: 83 * time.Millisecond},
			},
		},
		{
			fixture: SAFixtureVenusMissionHostMember4,
			want: []selectedAccountResponseBatchPlan{
				{start: 0, end: 1, delayBefore: 487 * time.Millisecond},
			},
		},
		{
			fixture: SAFixtureVenusMissionHostStateSync,
			want: []selectedAccountResponseBatchPlan{
				{start: 0, end: 1, delayBefore: 28 * time.Millisecond},
			},
		},
		{
			fixture: SAFixtureTowerMissionHostLocalState,
			want:    []selectedAccountResponseBatchPlan{{start: 0, end: 3}},
		},
		{
			fixture: SAFixtureTowerMissionHostLocalAuth,
			want: []selectedAccountResponseBatchPlan{
				{start: 0, end: 3},
				{start: 3, end: 4, delayBefore: 100 * time.Millisecond},
			},
		},
		{
			fixture: SAFixtureTowerMissionHostLocalHB,
			want: []selectedAccountResponseBatchPlan{
				{start: 0, end: 1},
				{start: 1, end: 3, delayBefore: 166 * time.Millisecond},
			},
		},
	} {
		t.Run(tc.fixture, func(t *testing.T) {
			fixture, ok, err := LoadSelectedAccountBurstFixture(tc.fixture)
			if err != nil || !ok {
				t.Fatalf("load fixture: ok=%v err=%v", ok, err)
			}
			got, ok := venusWorldResponseBatchPlan([]string{tc.fixture}, fixture.Responses)
			if !ok {
				t.Fatal("fixture did not select a captured response-wave plan")
			}
			if len(got) != len(tc.want) {
				t.Fatalf("plan length = %d, want %d", len(got), len(tc.want))
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Fatalf("plan[%d] = %+v, want %+v", i, got[i], tc.want[i])
				}
			}
		})
	}
}

func TestVenusWorldSelectedAccountOverrideIsPhaseIsolated(t *testing.T) {
	names, overridden := selectedAccountVenusWorldFixtureNamesOverride(SelectedAccountRequest{Kind: SAJoinRequest}, 1, nil)
	if !overridden || !sameStrings(names, []string{SAFixtureVenusWorldSetup}) {
		t.Fatalf("world setup override = names %#v overridden %v", names, overridden)
	}
	worldInit, ok, err := LoadSelectedAccountBurstFixture(SAFixtureVenusWorldInit)
	if err != nil || !ok {
		t.Fatalf("load world init fixture: ok=%v err=%v", ok, err)
	}
	worldInitRequest, err := ParseSelectedAccountRequest(worldInit.CapturedRequestPayload)
	if err != nil {
		t.Fatal(err)
	}
	names, overridden = selectedAccountVenusWorldFixtureNamesOverride(worldInitRequest, 3, worldInitRequest.Marshal())
	if !overridden || !sameStrings(names, []string{SAFixtureVenusWorldInit}) {
		t.Fatalf("world init override = names %#v overridden %v body_len=%d body_prefix=%x", names, overridden, len(worldInitRequest.Body), worldInitRequest.Body[:min(4, len(worldInitRequest.Body))])
	}
	worldAuth5, ok, err := LoadSelectedAccountBurstFixture(SAFixtureVenusWorldAuthUpdate5)
	if err != nil || !ok {
		t.Fatalf("load world auth-update-5 fixture: ok=%v err=%v", ok, err)
	}
	worldAuth5Request, err := ParseSelectedAccountRequest(worldAuth5.CapturedRequestPayload)
	if err != nil {
		t.Fatal(err)
	}
	names, overridden = selectedAccountVenusWorldFixtureNamesOverride(worldAuth5Request, 4, worldAuth5Request.Marshal())
	if !overridden || !sameStrings(names, []string{SAFixtureVenusWorldAuthUpdate5}) {
		t.Fatalf("world auth-update-5 override = names %#v overridden %v", names, overridden)
	}
	wrongAuth := SelectedAccountRequest{Kind: SAClientAuthoritativeDataUpdate, Body: []byte{0xee, 0, 0}}
	names, overridden = selectedAccountVenusWorldFixtureNamesOverride(wrongAuth, 4, wrongAuth.Marshal())
	if !overridden || len(names) != 0 {
		t.Fatalf("wrong-shaped world auth update = names %#v overridden %v, want explicit silence", names, overridden)
	}
	names, overridden = selectedAccountVenusWorldFixtureNamesOverride(SelectedAccountRequest{Kind: SASendClientHeartbeat}, 1, nil)
	if !overridden || len(names) != 0 {
		t.Fatalf("unmapped world request = names %#v overridden %v, want explicit silence", names, overridden)
	}

	for _, tc := range []struct {
		ordinal int
		trailer uint32
		want    string
	}{
		{ordinal: 2, trailer: 3, want: SAFixtureVenusWorldMembership2},
		{ordinal: 6, trailer: 7, want: SAFixtureVenusWorldMembership3},
		{ordinal: 8, trailer: 9, want: SAFixtureVenusWorldMembership4},
		{ordinal: 9, trailer: 10, want: SAFixtureVenusWorldMembership5},
	} {
		req := SelectedAccountRequest{Kind: SAMembershipAcknowledgement}
		binary.BigEndian.PutUint32(req.Trailer[:], tc.trailer)
		names, overridden = selectedAccountVenusWorldFixtureNamesOverride(req, tc.ordinal, req.Marshal())
		if !overridden || !sameStrings(names, []string{tc.want}) {
			t.Fatalf("world membership trailer %d = names %#v overridden %v", tc.trailer, names, overridden)
		}
	}
	req := SelectedAccountRequest{Kind: SAMembershipAcknowledgement}
	binary.BigEndian.PutUint32(req.Trailer[:], 4)
	names, overridden = selectedAccountVenusWorldFixtureNamesOverride(req, 3, req.Marshal())
	if !overridden || len(names) != 0 {
		t.Fatalf("silent world membership trailer 4 = names %#v overridden %v", names, overridden)
	}
}

func TestVenusWorldKind06OverrideUsesRequestSignature(t *testing.T) {
	fixture, ok, err := LoadSelectedAccountBurstFixture(SAFixtureVenusWorldKind06_19)
	if err != nil || !ok {
		t.Fatalf("load Venus world kind-06 fixture: ok=%v err=%v", ok, err)
	}
	req, err := ParseSelectedAccountRequest(fixture.CapturedRequestPayload)
	if err != nil {
		t.Fatal(err)
	}
	// The matching live request used trailer 0x300 and arrived at ordinal 20;
	// the hardware request used 0x380 and happened to be the 19th kind-06 row.
	binary.BigEndian.PutUint32(req.Trailer[:], 0x300)
	names, overridden := selectedAccountVenusWorldFixtureNamesOverride(req, 20, req.Marshal())
	if !overridden || !sameStrings(names, []string{SAFixtureVenusWorldKind06_19}) {
		t.Fatalf("world kind-06 signature override = names %#v overridden %v", names, overridden)
	}
}

func TestVenusWorldUnmatchedLateKind06RemainsSilent(t *testing.T) {
	req := NewSelectedAccountRequest([8]byte{}, SAKind06, make([]byte, 20), [4]byte{0, 0, 11, 0})
	names, overridden := selectedAccountVenusWorldFixtureNamesOverride(req, 35, req.Marshal())
	if !overridden || len(names) != 0 {
		t.Fatalf("unmatched late Venus kind-06 override = names %#v overridden %v, want explicit silence", names, overridden)
	}
}

func TestVenusMissionHostMembershipUsesEpochTrailer(t *testing.T) {
	for _, tc := range []struct {
		ordinal int
		trailer uint32
		want    string
	}{
		{ordinal: 1, trailer: 2},
		{ordinal: 2, trailer: 3, want: SAFixtureVenusMissionHostMember3},
		{ordinal: 7, trailer: 4, want: SAFixtureVenusMissionHostMember4},
	} {
		req := SelectedAccountRequest{Kind: SAMembershipAcknowledgement}
		binary.BigEndian.PutUint32(req.Trailer[:], tc.trailer)
		names, overridden := selectedAccountVenusMissionHostFixtureNamesOverride(req, tc.ordinal)
		if !overridden {
			t.Fatalf("mission-host membership trailer %d was not phase-isolated", tc.trailer)
		}
		if tc.want == "" && len(names) != 0 {
			t.Fatalf("mission-host membership trailer %d = names %#v, want explicit silence", tc.trailer, names)
		}
		if tc.want != "" && !sameStrings(names, []string{tc.want}) {
			t.Fatalf("mission-host membership trailer %d = names %#v, want %q", tc.trailer, names, tc.want)
		}
	}
}

func TestVenusMissionHostAuthoritativeUsesBodyShape(t *testing.T) {
	for _, tc := range []struct {
		bodyLen int
		ordinal int
		want    string
	}{
		{bodyLen: 377, ordinal: 1, want: SAFixtureVenusMissionHostState},
		{bodyLen: 100, ordinal: 2, want: SAFixtureVenusMissionHostAuthorize},
		{bodyLen: 163, ordinal: 1},
		{bodyLen: 10, ordinal: 2},
		{bodyLen: 13, ordinal: 3, want: SAFixtureTowerMissionHostLocalAuth},
		{bodyLen: 3, ordinal: 3},
		{bodyLen: 171, ordinal: 1},
	} {
		req := SelectedAccountRequest{Kind: SAClientAuthoritativeDataUpdate, Body: make([]byte, tc.bodyLen)}
		names, overridden := selectedAccountVenusMissionHostFixtureNamesOverride(req, tc.ordinal)
		if !overridden {
			t.Fatalf("mission-host body len %d was not phase-isolated", tc.bodyLen)
		}
		if tc.want == "" && len(names) != 0 {
			t.Fatalf("mission-host body len %d = names %#v, want explicit silence", tc.bodyLen, names)
		}
		if tc.want != "" && !sameStrings(names, []string{tc.want}) {
			t.Fatalf("mission-host body len %d = names %#v, want %q", tc.bodyLen, names, tc.want)
		}
	}
}

func TestVenusMissionHostLocalHeartbeatUsesTowerBodyFamily(t *testing.T) {
	req := SelectedAccountRequest{Kind: SASendClientHeartbeat, Body: make([]byte, 1311)}
	for _, tc := range []struct {
		ordinal int
		want    string
	}{
		{ordinal: 1, want: SAFixtureTowerMissionHostLocalState},
		{ordinal: 2, want: SAFixtureTowerMissionHostLocalHB},
	} {
		names, overridden := selectedAccountVenusMissionHostFixtureNamesOverride(req, tc.ordinal)
		if !overridden {
			t.Fatalf("local mission-host heartbeat %d = overridden %v names %#v", tc.ordinal, overridden, names)
		}
		if tc.want == "" && len(names) != 0 {
			t.Fatalf("local mission-host heartbeat %d = names %#v, want explicit silence", tc.ordinal, names)
		}
		if tc.want != "" && !sameStrings(names, []string{tc.want}) {
			t.Fatalf("local mission-host heartbeat %d = names %#v, want %q", tc.ordinal, names, tc.want)
		}
	}

	tail := SelectedAccountRequest{Kind: SAClientAuthoritativeDataUpdate, Body: make([]byte, 3)}
	names, overridden := selectedAccountVenusMissionHostFixtureNamesOverride(tail, 3)
	if !overridden || len(names) != 0 {
		t.Fatalf("post-heartbeat three-byte tail = overridden %v names %#v, want silence", overridden, names)
	}
}

func TestVenusMissionHostMergedRetryRefreshRemainsSilent(t *testing.T) {
	req := SelectedAccountRequest{Kind: SARefreshInspirations, Body: make([]byte, 4)}
	names, overridden := selectedAccountVenusMissionHostFixtureNamesOverride(req, 1)
	if !overridden || len(names) != 0 {
		t.Fatalf("merged retry refresh = overridden %v names %#v", overridden, names)
	}
}

func TestTowerMissionHostLocalFixturesAndRequestMirrorProjection(t *testing.T) {
	for _, tc := range []struct {
		name       string
		wantKinds  []SelectedAccountKind
		wantBodies []int
	}{
		{SAFixtureTowerMissionHostLocalState, []SelectedAccountKind{0x05, 0x01, 0x02}, []int{538, 302, 5}},
		{SAFixtureTowerMissionHostLocalAuth, []SelectedAccountKind{0x0b, 0x01, 0x02, 0x00}, []int{26, 302, 5, 1536}},
		{SAFixtureTowerMissionHostLocalHB, []SelectedAccountKind{0x0b, 0x01, 0x02}, []int{1691, 302, 5}},
	} {
		fixture, ok, err := LoadSelectedAccountBurstFixture(tc.name)
		if err != nil || !ok {
			t.Fatalf("load %s: ok=%v err=%v", tc.name, ok, err)
		}
		if fixture.SourcePath != towerMissionHostFixtureSource || len(fixture.Responses) != len(tc.wantKinds) {
			t.Fatalf("%s source/responses = %q/%d", tc.name, fixture.SourcePath, len(fixture.Responses))
		}
		for i := range tc.wantKinds {
			if fixture.Responses[i].RowKind != tc.wantKinds[i] || len(fixture.Responses[i].Body) != tc.wantBodies[i] {
				t.Fatalf("%s response[%d] = kind %#x body %d", tc.name, i, fixture.Responses[i].RowKind, len(fixture.Responses[i].Body))
			}
		}
	}

	authFixture, _, _ := LoadSelectedAccountBurstFixture(SAFixtureTowerMissionHostLocalAuth)
	live10 := NewSelectedAccountRequest([8]byte{}, SAClientAuthoritativeDataUpdate,
		[]byte{0, 0, 0, 0, 0xc4, 0, 3, 0xc4, 0xdd, 0xa8}, [4]byte{0xb7, 0x1c, 0xa0, 0})
	stateFixture, _, _ := LoadSelectedAccountBurstFixture(SAFixtureTowerMissionHostLocalState)
	rewrittenState, ok := rewriteSelectedAccountMissionHostStateAuthority10Mirror(stateFixture.Responses, live10)
	if !ok || !bitRangeEqual(rewrittenState[0].Body, 4249, live10.Body[6:], len(live10.Body[6:])*8) ||
		!bitRangeEqual(rewrittenState[0].Body, 4281, live10.Trailer[:], 23) {
		t.Fatal("10-byte local authority tail was not projected into the state row")
	}
	live171 := NewSelectedAccountRequest([8]byte{}, SAClientAuthoritativeDataUpdate, make([]byte, 171), [4]byte{})
	mergedMirror := []byte{0x03, 0xc4, 0xdd, 0xa8, 0xb7, 0x1c, 0xa0}
	writeBits(live171.Body, 1140, mergedMirror, 55)
	rewrittenMergedState, ok := rewriteSelectedAccountMissionHostStateAuthority171Mirror(stateFixture.Responses, live171)
	if !ok || !bitRangeEqual(rewrittenMergedState[0].Body, 4249, mergedMirror, 55) {
		t.Fatal("171-byte merged local authority mirror was not projected into the state row")
	}
	rewrittenMergedAuth, ok := rewriteSelectedAccountMissionHostAuthority171Mirror(authFixture.Responses, live171)
	if !ok || !bitRangeEqual(rewrittenMergedAuth[0].Body, 72, []byte{0xc4, 0x00, 0x03, 0xc4, 0xdd, 0xa8}, 48) ||
		!bitRangeEqual(rewrittenMergedAuth[0].Body, 120, []byte{0xb7, 0x1c, 0xa0, 0x00}, 32) {
		t.Fatal("171-byte merged local authority mirror was not projected into the membership row")
	}
	rewrittenAuth, ok := rewriteSelectedAccountMissionHostAuthority10Mirror(authFixture.Responses, live10)
	if !ok || !bitRangeEqual(rewrittenAuth[0].Body, 72, live10.Body[4:], len(live10.Body[4:])*8) ||
		!bitRangeEqual(rewrittenAuth[0].Body, 120, live10.Trailer[:], len(live10.Trailer)*8) {
		t.Fatal("10-byte local authority mirror was not projected")
	}

	heartbeatFixture, _, _ := LoadSelectedAccountBurstFixture(SAFixtureTowerMissionHostLocalHB)
	live13 := NewSelectedAccountRequest([8]byte{}, SAClientAuthoritativeDataUpdate,
		[]byte{0, 0, 0, 0, 0xa8, 2, 0, 0, 0, 1, 0, 0, 0}, [4]byte{0, 0xa4, 5, 0x60})
	rewrittenHB, ok := rewriteSelectedAccountMissionHostAuthority13Mirror(heartbeatFixture.Responses, live13)
	if !ok || !bitRangeEqual(rewrittenHB[0].Body, 72, live13.Body[4:], len(live13.Body[4:])*8) ||
		!bitRangeEqual(rewrittenHB[0].Body, 144, live13.Trailer[:], len(live13.Trailer)*8) {
		t.Fatal("13-byte local authority mirror was not projected")
	}
}

func TestVenusWorldResponsesRewriteLinkedActivityToken(t *testing.T) {
	linkedActivity, ok, err := LoadSelectedAccountBurstFixture(SAFixtureVenusMissionSetup)
	if err != nil || !ok {
		t.Fatalf("load linked Venus activity setup: ok=%v err=%v", ok, err)
	}
	world, ok, err := LoadSelectedAccountBurstFixture(SAFixtureVenusWorldSetup)
	if err != nil || !ok {
		t.Fatalf("load Venus world setup: ok=%v err=%v", ok, err)
	}
	liveRequest, err := ParseSelectedAccountRequest(world.CapturedRequestPayload)
	if err != nil {
		t.Fatal(err)
	}
	liveRequest.ServiceToken = [8]byte{0, 0, 0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff}
	liveBody, err := ParseSelectedAccountSetup03Body(liveRequest.Body)
	if err != nil {
		t.Fatal(err)
	}
	liveBody.AccountIdentityAt10 = [8]byte{}
	liveBody.UnkBodyE0 = [8]byte{0, 0x18}
	liveRequest.Body = liveBody.Marshal()
	livePayload := liveRequest.Marshal()
	projectedPayload, ok := projectVenusWorldRoutedJoin(world.CapturedRequestPayload, livePayload)
	if !ok {
		t.Fatal("Venus world live join projection failed")
	}
	projectedRequest, projectedBody, err := ParseSelectedAccountSetup03Request(projectedPayload)
	if err != nil {
		t.Fatal(err)
	}
	if projectedRequest.ServiceToken != liveRequest.ServiceToken {
		t.Fatalf("projected service token = %x, want live %x", projectedRequest.ServiceToken, liveRequest.ServiceToken)
	}
	if projectedBody.AccountIdentityAt10 != liveBody.AccountIdentityAt10 || projectedBody.UnkBodyE0 != liveBody.UnkBodyE0 {
		t.Fatalf("projected account/MAC identity = %x/%x, want live %x/%x",
			projectedBody.AccountIdentityAt10, projectedBody.UnkBodyE0,
			liveBody.AccountIdentityAt10, liveBody.UnkBodyE0)
	}
	responses := world.ResponsesForLiveRequest(projectedPayload)
	for i := range responses {
		responses[i] = rewriteSelectedAccountResponseWithSetup(responses[i], world.CapturedRequestPayload, projectedPayload)
	}
	linkedLiveToken := [8]byte{0, 0, 0x11, 0x22, 0x33, 0x44, 0x55, 0x66}
	responses = rewriteVenusWorldLinkedActivityToken(responses, linkedLiveToken)
	if len(responses) != len(world.Responses) {
		t.Fatalf("response count = %d, want %d", len(responses), len(world.Responses))
	}
	for i, response := range responses {
		if bytes.Contains(response.Body, linkedActivity.CapturedToken[:]) {
			t.Fatalf("response %d retains linked activity token %x", i, linkedActivity.CapturedToken)
		}
	}
	foundLinkedLiveToken := false
	for _, response := range responses {
		foundLinkedLiveToken = foundLinkedLiveToken || bytes.Contains(response.Body, linkedLiveToken[:])
	}
	if !foundLinkedLiveToken {
		t.Fatalf("world responses do not retain the first activity token %x", linkedLiveToken)
	}
}

func TestVenusWorldMembershipProjectsLiveClientPeerRecord(t *testing.T) {
	auth, ok, err := LoadSelectedAccountBurstFixture(SAFixtureVenusWorldAuthUpdate1)
	if err != nil || !ok {
		t.Fatalf("load Venus world authoritative update: ok=%v err=%v", ok, err)
	}
	capturedRecord, ok := selectedAccountPeerRecord(auth.CapturedRequestPayload)
	if !ok {
		t.Fatal("captured Venus world authoritative update has no unique peer record")
	}
	if got := capturedRecord[8:14]; !bytes.Equal(got, []byte{0xc0, 0xa8, 0x01, 0xc3, 0x02, 0x0c}) {
		t.Fatalf("captured private endpoint = %x", got)
	}

	membership, ok, err := LoadSelectedAccountBurstFixture(SAFixtureVenusWorldMembership2)
	if err != nil || !ok || len(membership.Responses) == 0 {
		t.Fatalf("load Venus world membership: ok=%v responses=%d err=%v", ok, len(membership.Responses), err)
	}
	originalRecord, ok := selectedAccountPeerRecord(membership.Responses[0].Body)
	if !ok {
		t.Fatal("captured Venus membership response has no unique peer record")
	}

	liveRecord := append([]byte(nil), capturedRecord...)
	copy(liveRecord[0:8], []byte{0x10, 0x11, 0x12, 0x13, 0x14, 0x15, 0x16, 0x17})
	copy(liveRecord[8:14], []byte{0xc0, 0xa8, 0x01, 0xc4, 0x03, 0x0c})
	copy(liveRecord[26:32], []byte{0x7f, 0x00, 0x00, 0x01, 0x02, 0x0c})
	copy(liveRecord[44:60], []byte{0x20, 0x21, 0x22, 0x23, 0x24, 0x25, 0x26, 0x27, 0x28, 0x29, 0x2a, 0x2b, 0x2c, 0x2d, 0x2e, 0x2f})

	session := &Session{}
	authRequest := append([]byte(nil), auth.CapturedRequestPayload...)
	authSpan := selectedAccountPeerRecordSpans(authRequest)[0]
	writeBits(authRequest, authSpan.startBit, liveRecord, selectedAccountPeerRecordLen*8)
	session.noteSelectedAccountClientPeerRecord(authRequest)
	rewritten := session.rewriteSelectedAccountResponsesWithClientPeerRecord(membership.Responses)
	gotRecord, ok := selectedAccountPeerRecord(rewritten[0].Body)
	if !ok {
		t.Fatal("rewritten Venus membership response has no unique peer record")
	}
	if !bytes.Equal(gotRecord[0:32], liveRecord[0:32]) || !bytes.Equal(gotRecord[44:60], liveRecord[44:60]) {
		t.Fatalf("rewritten peer transport identity = %x", gotRecord)
	}
	if !bytes.Equal(gotRecord[32:44], originalRecord[32:44]) {
		t.Fatalf("membership-owned record span changed: got %x want %x", gotRecord[32:44], originalRecord[32:44])
	}
}

func TestVenusPeerReservationEchoesCapturedClientPeerRecord(t *testing.T) {
	auth, ok, err := LoadSelectedAccountBurstFixture(SAFixtureVenusWorldAuthUpdate1)
	if err != nil || !ok {
		t.Fatalf("load Venus world authoritative update: ok=%v err=%v", ok, err)
	}
	capturedClient, ok := selectedAccountPeerRecord(auth.CapturedRequestPayload)
	if !ok {
		t.Fatal("captured Venus world authoritative update has no unique peer record")
	}
	fixture, ok, err := LoadSelectedAccountBurstFixture(SAFixtureVenusMissionPeerPrep)
	if err != nil || !ok || len(fixture.Responses) == 0 {
		t.Fatalf("load Venus peer reservation: ok=%v responses=%d err=%v", ok, len(fixture.Responses), err)
	}
	original, ok := selectedAccountPeerRecord(fixture.Responses[0].Body)
	if !ok {
		t.Fatal("captured Venus peer reservation has no unique peer record")
	}
	if !bytes.Equal(original, capturedClient) {
		t.Fatalf("hardware peer-prep record does not echo prior client record:\npeer-prep %x\nclient    %x", original, capturedClient)
	}
}

func TestVenusPeerReservationProjectsCompleteLiveClientRecord(t *testing.T) {
	fixture, ok, err := LoadSelectedAccountBurstFixture(SAFixtureVenusMissionPeerPrep)
	if err != nil || !ok || len(fixture.Responses) == 0 {
		t.Fatalf("load Venus peer reservation: ok=%v responses=%d err=%v", ok, len(fixture.Responses), err)
	}
	original, ok := selectedAccountPeerRecord(fixture.Responses[0].Body)
	if !ok {
		t.Fatal("captured Venus peer reservation has no unique peer record")
	}
	live := append([]byte(nil), original...)
	copy(live[0:8], []byte{0x10, 0x11, 0x12, 0x13, 0x14, 0x15, 0x16, 0x17})
	copy(live[8:14], []byte{0x7f, 0x00, 0x00, 0x01, 0x03, 0x0c})
	copy(live[26:32], []byte{0x7f, 0x00, 0x00, 0x01, 0x04, 0x0c})
	copy(live[44:60], []byte{0x20, 0x21, 0x22, 0x23, 0x24, 0x25, 0x26, 0x27, 0x28, 0x29, 0x2a, 0x2b, 0x2c, 0x2d, 0x2e, 0x2f})

	rewritten, changed := rewriteSelectedAccountResponsePeerRecordExact(fixture.Responses[0], live)
	if !changed {
		t.Fatal("Venus peer-reservation transport projection did not find a peer record")
	}
	got, ok := selectedAccountPeerRecord(rewritten.Body)
	if !ok {
		t.Fatal("rewritten Venus peer reservation has no unique peer record")
	}
	if !bytes.Equal(got, live) {
		t.Fatalf("rewritten peer record = %x, want complete live record %x", got, live)
	}
}

func TestVenusMissionHostProjectsWorldClientPeerRecord(t *testing.T) {
	worldAuth, ok, err := LoadSelectedAccountBurstFixture(SAFixtureVenusWorldAuthUpdate1)
	if err != nil || !ok {
		t.Fatalf("load Venus world authoritative update: ok=%v err=%v", ok, err)
	}
	capturedRecord, ok := selectedAccountPeerRecord(worldAuth.CapturedRequestPayload)
	if !ok {
		t.Fatal("captured Venus world authoritative update has no unique peer record")
	}
	liveRecord := append([]byte(nil), capturedRecord...)
	copy(liveRecord[0:8], []byte{0x31, 0x32, 0x33, 0x34, 0x35, 0x36, 0x37, 0x38})
	copy(liveRecord[8:14], []byte{0x7f, 0x00, 0x00, 0x01, 0x02, 0x0c})
	copy(liveRecord[26:32], []byte{0x7f, 0x00, 0x00, 0x01, 0x02, 0x0c})
	copy(liveRecord[44:60], []byte{0x41, 0x42, 0x43, 0x44, 0x45, 0x46, 0x47, 0x48, 0x49, 0x4a, 0x4b, 0x4c, 0x4d, 0x4e, 0x4f, 0x50})

	registry := NewRegistry()
	server := &Server{Registry: registry}
	world := &Session{server: server, worldMissionSecondaryActivity: true}
	authRequest := append([]byte(nil), worldAuth.CapturedRequestPayload...)
	authSpan := selectedAccountPeerRecordSpans(authRequest)[0]
	writeBits(authRequest, authSpan.startBit, liveRecord, selectedAccountPeerRecordLen*8)
	world.noteSelectedAccountClientPeerRecord(authRequest)
	if got := registry.worldMissionClientPeerRecordSnapshot(); !bytes.Equal(got, liveRecord) {
		t.Fatalf("registry peer record = %x, want %x", got, liveRecord)
	}

	hostFixture, ok, err := LoadSelectedAccountBurstFixture(SAFixtureVenusMissionHostAuthorize)
	if err != nil || !ok {
		t.Fatalf("load Venus mission-host authorization: ok=%v err=%v", ok, err)
	}
	host := &Session{server: server, worldMissionHostActivity: true}
	originalSpans := 0
	for _, response := range hostFixture.Responses {
		originalSpans += len(selectedAccountPeerRecordSpans(response.Body))
	}
	if originalSpans == 0 {
		t.Fatal("mission-host authorization fixture has no peer records")
	}
	rewritten := host.rewriteSelectedAccountResponsesWithClientPeerRecord(hostFixture.Responses)
	found := false
	for _, response := range rewritten {
		for _, span := range selectedAccountPeerRecordSpans(response.Body) {
			got := extractBits(response.Body, span.startBit, selectedAccountPeerRecordLen*8)
			if bytes.Equal(got[0:32], liveRecord[0:32]) && bytes.Equal(got[44:60], liveRecord[44:60]) {
				found = true
			}
		}
	}
	if !found {
		t.Fatal("mission-host authorization did not project the world socket's live peer record")
	}
}

func TestVenusActivityPrepResourceRewritesLiveConnectionIdentity(t *testing.T) {
	setup, ok, err := LoadSelectedAccountBurstFixture(SAFixtureVenusMissionSetup)
	if err != nil || !ok {
		t.Fatalf("load Venus activity setup: ok=%v err=%v", ok, err)
	}
	resource, ok, err := LoadNamedResourceFixture(ResourceFixtureVenusMissionActivityPrepThree)
	if err != nil || !ok {
		t.Fatalf("load Venus activity prep resource: ok=%v err=%v", ok, err)
	}
	liveRequest, liveBody, err := ParseSelectedAccountSetup03Request(setup.CapturedRequestPayload)
	if err != nil {
		t.Fatal(err)
	}
	liveRequest.ServiceToken = [8]byte{0, 0, 0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff}
	liveBody.UnkBodyD1 = [9]byte{1, 2, 3, 4, 5, 6, 7, 8, 9}
	liveRequest.Body = liveBody.Marshal()

	got, rewritten := rewriteVenusActivityPrepResourcePayloadAt(resource.Payload, setup.CapturedRequestPayload, liveRequest.Marshal(), 0x6a690355)
	if !rewritten {
		t.Fatal("Venus activity-prep resource was not rewritten")
	}
	_, capturedBody, err := ParseSelectedAccountSetup03Request(setup.CapturedRequestPayload)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(got, venusActivityPrepPackedServiceToken(setup.CapturedToken)) || bytes.Contains(got, capturedBody.UnkBodyD1[:]) {
		t.Fatal("rewritten activity-prep resource retains captured connection identity")
	}
	if !bytes.Contains(got, venusActivityPrepPackedServiceToken(liveRequest.ServiceToken)) {
		t.Fatalf("rewritten activity-prep resource does not contain live service token: %x", got)
	}
	if !bytes.Contains(got, liveBody.UnkBodyD1[:]) {
		t.Fatalf("rewritten activity-prep resource does not contain live D1 handle: %x", got)
	}
}

func TestCosmodromePatrolSetupFixtureAnchorsActivityPrepIdentity(t *testing.T) {
	fixture, ok, err := LoadSelectedAccountBurstFixture(SAFixtureCosmodromePatrolSetup)
	if err != nil || !ok {
		t.Fatalf("load Cosmodrome patrol setup: ok=%v err=%v", ok, err)
	}
	if fixture.CapturedFrameOrder != 13479 || fixture.RequestContext != 3 {
		t.Fatalf("Cosmodrome setup anchor = frame %d context %d, want frame 13479 context 3", fixture.CapturedFrameOrder, fixture.RequestContext)
	}
	if fixture.RequestKind != SAJoinRequest || fixture.RequestBodyLen != 238 {
		t.Fatalf("Cosmodrome setup shape = kind %#x body %d, want kind %#x body 238", fixture.RequestKind, fixture.RequestBodyLen, SAJoinRequest)
	}
	if _, _, err := ParseSelectedAccountSetup03Request(fixture.CapturedRequestPayload); err != nil {
		t.Fatalf("parse Cosmodrome patrol setup: %v", err)
	}
}

func TestVenusActivityPrepSelectedCharacterRewritesBitPackedServiceToken(t *testing.T) {
	setup, ok, err := LoadSelectedAccountBurstFixture(SAFixtureVenusMissionSetup)
	if err != nil || !ok {
		t.Fatalf("load Venus activity setup: ok=%v err=%v", ok, err)
	}
	resource, ok, err := LoadNamedResourceFixture(ResourceFixtureVenusMissionActivityPrepTwo)
	if err != nil || !ok {
		t.Fatalf("load Venus selected-character activity prep resource: ok=%v err=%v", ok, err)
	}
	liveRequest, _, err := ParseSelectedAccountSetup03Request(setup.CapturedRequestPayload)
	if err != nil {
		t.Fatal(err)
	}
	liveRequest.ServiceToken = [8]byte{0, 0, 0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff}

	expected := append([]byte(nil), resource.Payload...)
	if !replaceAllEqualLengthBits(expected, setup.CapturedToken[:], liveRequest.ServiceToken[:]) {
		t.Fatal("fixture does not contain the captured service token at bit granularity")
	}
	got, rewritten := rewriteVenusActivityPrepResourcePayloadAt(resource.Payload, setup.CapturedRequestPayload, liveRequest.Marshal(), 0x6a690355)
	if !rewritten {
		t.Fatal("Venus selected-character activity prep resource was not rewritten")
	}
	if !bytes.Equal(got, expected) {
		t.Fatalf("bit-packed token rewrite mismatch:\n got %x\nwant %x", got, expected)
	}
}

func TestCosmodromePatrolActivityPrepProjectsPlainsIdentity(t *testing.T) {
	tests := []struct {
		name            string
		token           uint32
		bodyLen         int
		indexBit        int
		wantRootOrdinal bool
	}{
		{ResourceFixtureCosmodromePatrolActivityPrepOne, BAP7BTokenCompactActivity, cosmodromePatrolPrepCompactBodyLen, cosmodromePatrolPrepCompactIndexBit, false},
		{ResourceFixtureCosmodromePatrolActivityPrepTwo, BAP7BTokenSelectedActivity, cosmodromePatrolPrepBroadBodyLen, cosmodromePatrolPrepBroadIndexBit, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fixture, ok, err := LoadNamedResourceFixture(tt.name)
			if err != nil || !ok {
				t.Fatalf("load fixture: ok=%v err=%v", ok, err)
			}
			got, rewritten, err := rewriteCosmodromePatrolActivityPrepForPlains(fixture.Payload)
			if err != nil {
				t.Fatal(err)
			}
			if rewritten != 1 {
				t.Fatalf("rewritten rows = %d, want 1", rewritten)
			}
			list, err := ParseResourceListPayload(got)
			if err != nil {
				t.Fatal(err)
			}
			child, ok := findResourceChild(list, tt.token, selectedCharacterResourceKey)
			if !ok || len(child.Body) != tt.bodyLen {
				t.Fatalf("projected child: ok=%v len=%d", ok, len(child.Body))
			}
			if !bitRangeEqual(child.Body, tt.indexBit, encodeBiasedI16(patrolPlainsActivityIndex), 16) {
				t.Fatal("projected activity-prep row does not carry Plains node index")
			}
			if tt.wantRootOrdinal {
				gotRootOrdinal := readMSBUintBits(child.Body, cosmodromePatrolPrepBroadRootOrdinalBit, 32)
				wantRootOrdinal := biasedActivityRootOrdinalZero + uint64(patrolPlainsActivityRootOrdinal)
				if gotRootOrdinal != wantRootOrdinal {
					t.Fatalf("projected root ordinal = %#x, want %#x", gotRootOrdinal, wantRootOrdinal)
				}
			}
		})
	}

	fixture, ok, err := LoadNamedResourceFixture(ResourceFixtureVenusMissionActivityPrepOne)
	if err != nil || !ok {
		t.Fatalf("load Venus control fixture: ok=%v err=%v", ok, err)
	}
	got, rewritten, err := rewriteCosmodromePatrolActivityPrepForPlains(fixture.Payload)
	if err != nil {
		t.Fatal(err)
	}
	if rewritten != 0 || !bytes.Equal(got, fixture.Payload) {
		t.Fatal("Venus control fixture was unexpectedly projected")
	}
}

func TestMarsExclusionActivityPrepProjectsPlainsIdentity(t *testing.T) {
	tests := map[string]int{
		ResourceFixtureMarsExclusionActivityPrepZero:  0,
		ResourceFixtureMarsExclusionActivityPrepOne:   1,
		ResourceFixtureMarsExclusionActivityPrepTwo:   1,
		ResourceFixtureMarsExclusionActivityPrepThree: 0,
		ResourceFixtureMarsExclusionActivityPrepFour:  0,
	}
	for name, wantRewritten := range tests {
		fixture, ok, err := LoadNamedResourceFixture(name)
		if err != nil || !ok {
			t.Fatalf("load %s: ok=%v err=%v", name, ok, err)
		}
		got, rewritten, err := rewriteMarsExclusionActivityPrepForPlains(fixture.Payload)
		if err != nil {
			t.Fatalf("rewrite %s: %v", name, err)
		}
		if rewritten != wantRewritten {
			t.Fatalf("%s rewritten=%d, want %d", name, rewritten, wantRewritten)
		}
		if rewritten == 0 && !bytes.Equal(got, fixture.Payload) {
			t.Fatalf("%s changed without a matching Mars identity", name)
		}
	}
}

func TestMarsExclusionProgressionActivationProjectsPlainsIdentity(t *testing.T) {
	fixtures, err := LoadMarsExclusionProgressionResourceFixtures()
	if err != nil {
		t.Fatal(err)
	}
	var rewrittenFrames []int
	var rewrittenContexts []uint32
	for _, fixture := range fixtures {
		got, rewritten, err := rewriteMarsExclusionActivationForPlains(fixture.Payload)
		if err != nil {
			t.Fatalf("rewrite frame %d: %v", fixture.FrameOrder, err)
		}
		if rewritten == 0 {
			if !bytes.Equal(got, fixture.Payload) {
				t.Fatalf("frame %d changed without an exact 192/13 row", fixture.FrameOrder)
			}
			continue
		}
		if rewritten != 1 {
			t.Fatalf("frame %d rewrote %d rows, want 1", fixture.FrameOrder, rewritten)
		}
		rewrittenFrames = append(rewrittenFrames, fixture.FrameOrder)
		rewrittenContexts = append(rewrittenContexts, fixture.Context)
		list, err := ParseResourceListPayload(got)
		if err != nil {
			t.Fatalf("parse rewritten frame %d: %v", fixture.FrameOrder, err)
		}
		child, ok := findResourceChild(list, BAP7BTokenSelectedActivity, selectedCharacterResourceKey)
		if !ok {
			t.Fatalf("frame %d lost selected-character activity row", fixture.FrameOrder)
		}
		if !bitRangeEqual(child.Body, cosmodromePatrolPrepBroadIndexBit, encodeBiasedI16(patrolPlainsActivityIndex), 16) {
			t.Fatalf("frame %d does not carry Plains activity index", fixture.FrameOrder)
		}
		if gotRoot := readMSBUintBits(child.Body, cosmodromePatrolPrepBroadRootOrdinalBit, 32); gotRoot != biasedActivityRootOrdinalZero+uint64(patrolPlainsActivityRootOrdinal) {
			t.Fatalf("frame %d root ordinal = %#x, want Plains root", fixture.FrameOrder, gotRoot)
		}
	}
	wantFrames := []int{36943, 37045}
	if !slices.Equal(rewrittenFrames, wantFrames) {
		t.Fatalf("rewritten frames = %v, want %v", rewrittenFrames, wantFrames)
	}
	wantContexts := []uint32{492, 498}
	if !slices.Equal(rewrittenContexts, wantContexts) {
		t.Fatalf("rewritten contexts = %v, want %v", rewrittenContexts, wantContexts)
	}
}

func TestVenusActivityPrepSelectedCharacterRewritesUnixTime(t *testing.T) {
	setup, ok, err := LoadSelectedAccountBurstFixture(SAFixtureVenusMissionSetup)
	if err != nil || !ok {
		t.Fatalf("load Venus activity setup: ok=%v err=%v", ok, err)
	}
	resource, ok, err := LoadNamedResourceFixture(ResourceFixtureVenusMissionActivityPrepTwo)
	if err != nil || !ok {
		t.Fatalf("load Venus selected-character activity prep resource: ok=%v err=%v", ok, err)
	}

	const nowUnix = uint32(0x6a6d0000)
	got, rewritten := rewriteVenusActivityPrepResourcePayloadAt(resource.Payload, setup.CapturedRequestPayload, setup.CapturedRequestPayload, nowUnix)
	if !rewritten {
		t.Fatal("Venus selected-character activity prep timestamp was not rewritten")
	}
	list, err := ParseResourceListPayload(got)
	if err != nil {
		t.Fatal(err)
	}
	child, ok := findResourceChild(list, BAP7BTokenSelectedActivity, selectedCharacterResourceKey)
	if !ok {
		t.Fatal("rewritten selected-character resource is missing")
	}
	spans, err := selectedFieldSpans(child.Body)
	if err != nil {
		t.Fatal(err)
	}
	for root, field := range map[int]int{9: 4, 14: 0} {
		r := newBubbleReader(child.Body)
		r.nbit = spans[root].Start + 1
		fields, err := scanSelectedSchema(r, selectedSchemas[SchemaSelectedCharacter].Fields[root].Nested, -1, 0)
		if err != nil {
			t.Fatal(err)
		}
		if got := readMSBUintBits(child.Body, fields[field].Start+1, 64); got != uint64(nowUnix) {
			t.Fatalf("Unix field%d.%d = %x, want %x", root, field, got, nowUnix)
		}
	}
}

func TestVenusActivityPrepSelectedCharacterRewritesSessionClocks(t *testing.T) {
	setup, ok, err := LoadSelectedAccountBurstFixture(SAFixtureVenusMissionSetup)
	if err != nil || !ok {
		t.Fatalf("load Venus setup: ok=%v err=%v", ok, err)
	}
	resource, ok, err := LoadNamedResourceFixture(ResourceFixtureVenusMissionActivityPrepTwo)
	if err != nil || !ok {
		t.Fatalf("load Venus activity prep resource: ok=%v err=%v", ok, err)
	}
	clocks := venusActivityPrepClocks{
		Unix:          0x6a690355,
		GlobalTicks:   0x12345,
		SelectedTicks: 0x6789,
		RewriteTicks:  true,
	}
	got, rewritten := rewriteVenusActivityPrepResourcePayloadWithClocks(
		resource.Payload,
		setup.CapturedRequestPayload,
		setup.CapturedRequestPayload,
		clocks,
	)
	if !rewritten {
		t.Fatal("expected session clock rewrite")
	}
	list, err := ParseResourceListPayload(got)
	if err != nil {
		t.Fatalf("parse rewritten resource: %v", err)
	}
	child, ok := findResourceChild(list, BAP7BTokenSelectedActivity, selectedCharacterResourceKey)
	if !ok {
		t.Fatal("selected-character child missing")
	}
	spans, err := selectedFieldSpans(child.Body)
	if err != nil {
		t.Fatal(err)
	}
	r := newBubbleReader(child.Body)
	r.nbit = spans[9].Start + 1
	fields, err := scanSelectedSchema(r, selectedSchemas[SchemaSelectedCharacter].Fields[9].Nested, -1, 0)
	if err != nil {
		t.Fatal(err)
	}
	for field, want := range map[int]uint32{2: clocks.GlobalTicks, 3: clocks.SelectedTicks} {
		got := uint32(readMSBUintBits(child.Body, fields[field].Start+1, 32)) ^ 0x80000000
		if got != want {
			t.Fatalf("clock field%d = %x, want%x", field, got, want)
		}
	}
}

func TestVenusLateClockResourceRewritesSessionClocks(t *testing.T) {
	resource, ok, err := LoadNamedResourceFixture(ResourceFixtureVenusMissionLatePeerStateOne)
	if err != nil || !ok {
		t.Fatalf("load Venus late clock resource: ok=%v err=%v", ok, err)
	}
	clocks := venusActivityPrepClocks{
		Unix:          0x6a7a7abc,
		GlobalTicks:   0x12345,
		SelectedTicks: 0x6789,
		RewriteTicks:  true,
	}
	got, rewritten := rewriteVenusLateClockResourcePayload(resource.Payload, clocks)
	if !rewritten {
		t.Fatal("expected late clock resource rewrite")
	}
	list, err := ParseResourceListPayload(got)
	if err != nil {
		t.Fatalf("parse rewritten late clock resource: %v", err)
	}
	child, ok := findResourceChild(list, BAP7BTokenSelectedActivity, selectedCharacterResourceKey)
	if !ok {
		t.Fatal("late selected-activity child missing")
	}
	if len(child.Body) != 20 {
		t.Fatalf("late selected-activity body len = %d, want 20", len(child.Body))
	}
	if gotGlobal := binary.BigEndian.Uint32(child.Body[2:6]); gotGlobal != clocks.GlobalTicks {
		t.Fatalf("late global ticks = 0x%x, want 0x%x", gotGlobal, clocks.GlobalTicks)
	}
	if gotSelected := binary.BigEndian.Uint32(child.Body[6:10]); gotSelected != clocks.SelectedTicks {
		t.Fatalf("late selected ticks = 0x%x, want 0x%x", gotSelected, clocks.SelectedTicks)
	}
	if gotDoubleUnix := binary.BigEndian.Uint64(child.Body[10:18]); gotDoubleUnix != uint64(clocks.Unix)*2 {
		t.Fatalf("late doubled Unix = 0x%x, want 0x%x", gotDoubleUnix, uint64(clocks.Unix)*2)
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

	first02BE, ok, err := LoadGeneratedResponseFixtureForOrdinal(GeneratedTokenActivityParticipation, 1)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("generated 0x02be ordinal 1 fixture not loaded")
	}
	second02BE, ok, err := LoadGeneratedResponseFixtureForOrdinal(GeneratedTokenActivityParticipation, 2)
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
		first02BE.Token != GeneratedTokenActivityParticipation || second02BE.Token != GeneratedTokenActivityParticipation ||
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

func TestLoadMoonDarkBeyondDirectorActivityStatusFixture(t *testing.T) {
	fixture, ok, err := LoadDirectorActivityStatusFixture(DirectorFixtureMoonDarkBeyondSubtype4)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("Moon Dark Beyond director/activity subtype 4 fixture not loaded")
	}
	if fixture.SourcePath != moonDarkBeyondFixtureSource ||
		fixture.FrameOrder != 246 ||
		fixture.Subtype != DirectorActivitySubtypeDirectorSelection ||
		len(fixture.Payload) != 190 {
		t.Fatalf("Moon director/activity fixture metadata = %+v len=%d", fixture, len(fixture.Payload))
	}
	if got := hex.EncodeToString(fixture.Payload[:7]); got != "00c808041095d1" {
		t.Fatalf("Moon director/activity fixture head = %s", got)
	}
}

func TestLoadMarsExclusionZoneDirectorActivityStatusFixture(t *testing.T) {
	fixture, ok, err := LoadDirectorActivityStatusFixture(DirectorFixtureMarsExclusionZoneSubtype4)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("Mars Exclusion Zone director/activity subtype 4 fixture not loaded")
	}
	if fixture.SourcePath != marsExclusionFixtureSource ||
		fixture.FrameOrder != 37912 ||
		fixture.Subtype != DirectorActivitySubtypeDirectorSelection ||
		len(fixture.Payload) != 191 {
		t.Fatalf("Mars director/activity fixture metadata = %+v len=%d", fixture, len(fixture.Payload))
	}
	if got := hex.EncodeToString(fixture.Payload[:7]); got != "00c8080410f9db" {
		t.Fatalf("Mars director/activity fixture head = %s", got)
	}
}

func TestLoadCosmodromePatrolDirectorActivityStatusFixture(t *testing.T) {
	fixture, ok, err := LoadDirectorActivityStatusFixture(DirectorFixtureCosmodromePatrolSubtype4)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("Cosmodrome patrol director/activity subtype 4 fixture not loaded")
	}
	if fixture.SourcePath != marsExclusionFixtureSource ||
		fixture.FrameOrder != 13451 ||
		fixture.Subtype != DirectorActivitySubtypeDirectorSelection ||
		len(fixture.Payload) != 191 {
		t.Fatalf("Cosmodrome patrol director/activity fixture metadata = %+v len=%d", fixture, len(fixture.Payload))
	}
	if got := hex.EncodeToString(fixture.Payload[:7]); got != "00c8080410b4d4" {
		t.Fatalf("Cosmodrome patrol director/activity fixture head = %s", got)
	}
}

func TestLoadAndRewriteVenusPeerReservationDirectorActivityStatusFixture(t *testing.T) {
	fixture, ok, err := LoadDirectorActivityStatusFixture(DirectorFixtureVenusPeerReservationStatus)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("Venus peer-reservation director/activity fixture not loaded")
	}
	if fixture.SourcePath != venusMissionFixtureSource ||
		fixture.FrameOrder != 14102 ||
		fixture.Subtype != DirectorActivitySubtypePeerReservation ||
		len(fixture.Payload) != 110 {
		t.Fatalf("Venus peer-reservation fixture metadata = %+v len=%d", fixture, len(fixture.Payload))
	}
	if got := hex.EncodeToString(fixture.Payload[:7]); got != "00c8080110c4eb" {
		t.Fatalf("Venus peer-reservation fixture head = %s", got)
	}

	liveToken := []byte{0xac, 0x02}
	rewritten, ok := RewriteDirectorActivityStatusToken(fixture.Payload, liveToken)
	if !ok {
		t.Fatal("Venus peer-reservation token rewrite failed")
	}
	endpoint, err := SockAddrForEndpoint("127.0.0.1:3074")
	if err != nil {
		t.Fatal(err)
	}
	rewritten, records := RewriteDirectorActivityStatusPeerEndpoints(rewritten, endpoint)
	if records != 1 {
		t.Fatalf("rewritten peer records = %d, want 1", records)
	}
	if got := hex.EncodeToString(rewritten[:7]); got != "00c8080110ac02" {
		t.Fatalf("rewritten Venus peer-reservation fixture head = %s", got)
	}
	if got := hex.EncodeToString(rewritten[23:29]); got != "7f000001020c" {
		t.Fatalf("rewritten private endpoint = %s", got)
	}
	if got := hex.EncodeToString(rewritten[41:47]); got != "7f000001020c" {
		t.Fatalf("rewritten public endpoint = %s", got)
	}
	if !bytes.Contains(rewritten, []byte("Pintor032920")) {
		t.Fatal("peer name was not preserved")
	}
	if bytes.Contains(rewritten, []byte{192, 168, 1, 100, 0x02, 0x0c}) ||
		bytes.Contains(rewritten, []byte{190, 71, 97, 172, 0x02, 0x0c}) {
		t.Fatal("captured peer endpoint survived rewrite")
	}
	if got := hex.EncodeToString(fixture.Payload[31:37]); got != "c0a80164020c" {
		t.Fatalf("fixture payload was mutated: private endpoint = %s", got)
	}
}

func TestVenusPeerReservationStatusPreservesHostIdentityAndUsesWorldEndpoint(t *testing.T) {
	registry := NewRegistry()
	liveRecord := make([]byte, selectedAccountPeerRecordLen)
	copy(liveRecord, []byte{
		0x10, 0x11, 0x12, 0x13, 0x14, 0x15, 0x16, 0x17,
		0xc0, 0xa8, 0x01, 0xc4, 0x02, 0x0c,
	})
	copy(liveRecord[14:26], selectedAccountPeerNATMask)
	copy(liveRecord[26:32], []byte{0xbe, 0x47, 0x61, 0xac, 0x02, 0x0c})
	copy(liveRecord[32:44], []byte{0x30, 0x31, 0x32, 0x33, 0x34, 0x35, 0x36, 0x37, 0x38, 0x39, 0x3a, 0x3b})
	copy(liveRecord[44:60], []byte{0x40, 0x41, 0x42, 0x43, 0x44, 0x45, 0x46, 0x47, 0x48, 0x49, 0x4a, 0x4b, 0x4c, 0x4d, 0x4e, 0x4f})
	registry.noteWorldMissionClientPeerRecord(liveRecord)
	session := &Session{server: &Server{Registry: registry, WorldEndpoint: "127.0.0.1:3075"}}
	if session.hasDirectorPeerSetup() {
		t.Fatal("fresh session reports a completed Director peer setup")
	}
	session.noteDirectorPeerSetup(DirectorActivityRequest{PeerName: "RPCS3_7KCJ0UIUcU"}, 0x02757555)
	if !session.hasDirectorPeerSetup() {
		t.Fatal("Director peer setup state was not retained")
	}
	req := DirectorActivityRequest{
		Subtype:  DirectorActivitySubtypePeerReservation,
		TokenRaw: []byte{0xac, 0x02},
	}
	payload, ok := session.venusPeerReservationStatus(req)
	if !ok {
		t.Fatal("Venus peer-reservation response was not built")
	}
	if got := hex.EncodeToString(payload[:7]); got != "00c8080110ac02" {
		t.Fatalf("Venus peer-reservation response head = %s", got)
	}
	if got := hex.EncodeToString(payload[23:29]); got != "7f000001030c" {
		t.Fatalf("rewritten private endpoint = %s", got)
	}
	if got := hex.EncodeToString(payload[41:47]); got != "7f000001030c" {
		t.Fatalf("rewritten public endpoint = %s", got)
	}
	if got := hex.EncodeToString(payload[15:23]); got != "36e86051aba87a95" {
		t.Fatalf("captured host session id = %s", got)
	}
	if got := hex.EncodeToString(payload[59:75]); got != "159f0c41c1246971b28f712b6049a586" {
		t.Fatalf("captured host security key = %s", got)
	}
	if !bytes.Contains(payload, []byte("Pintor032920")) {
		t.Fatal("captured host name was not preserved")
	}
	if bytes.Contains(payload, []byte("RPCS3_7KCJ0UIUcU")) {
		t.Fatal("local client identity replaced the remote host")
	}
}

func TestVenusPeerDialUsesLiveDirectorRecordOnce(t *testing.T) {
	registry := NewRegistry()
	var calls int
	var gotRecord []byte
	var gotName string
	session := &Session{server: &Server{
		Registry:                    registry,
		RemoteHostJoinSequenceReady: true,
		VenusPeerDial: func(record []byte, peerName string) {
			calls++
			gotRecord = append([]byte(nil), record...)
			gotName = peerName
		},
	}}
	record := make([]byte, selectedAccountPeerRecordLen)
	copy(record[:8], []byte{0xa5, 0x70, 0x0e, 0x16, 0xb9, 0x42, 0x8f, 0xe8})
	copy(record[44:60], []byte{0x74, 0x34, 0x94, 0x28, 0x77, 0xf7, 0x40, 0xc7, 0xa5, 0x8e, 0x2f, 0x94, 0xc3, 0xc0, 0x5d, 0xa3})
	session.noteDirectorPeerSetup(DirectorActivityRequest{
		PeerRecord: record,
		PeerName:   "RPCS3_7KCJ0UIUcU",
	}, directorPeerHandleSeed)
	session.notifyVenusPeerDial()
	if calls != 1 {
		t.Fatalf("Venus peer dial calls = %d, want 1", calls)
	}
	if !bytes.Equal(gotRecord, record) {
		t.Fatalf("Venus peer dial record = %x, want %x", gotRecord, record)
	}
	if gotName != "RPCS3_7KCJ0UIUcU" {
		t.Fatalf("Venus peer dial name = %q", gotName)
	}
}

func TestRemoteHostJoinCanReserveBeforeClientPeerSetup(t *testing.T) {
	session := &Session{
		server: &Server{
			Registry:                          NewRegistry(),
			VenusPeerReservationSequenceReady: true,
			RemoteHostJoinSequenceReady:       true,
		},
		worldMissionSelected: true,
	}
	if !session.canReturnVenusPeerReservation() {
		t.Fatal("remote-host join did not permit an immediate peer reservation")
	}
	session.server.RemoteHostJoinSequenceReady = false
	if session.canReturnVenusPeerReservation() {
		t.Fatal("local-host replay permitted reservation before client peer setup")
	}
	session.noteDirectorPeerSetup(DirectorActivityRequest{}, directorPeerHandleSeed)
	if !session.canReturnVenusPeerReservation() {
		t.Fatal("local-host replay did not permit reservation after peer setup")
	}
}

func TestDirectorPeerSetupStatusHandleAllocatesAndEchoes(t *testing.T) {
	session := &Session{server: &Server{Registry: NewRegistry()}}
	first := session.directorPeerSetupStatusHandle(DirectorActivityRequest{Subtype: DirectorActivitySubtypePeerSetup})
	second := session.directorPeerSetupStatusHandle(DirectorActivityRequest{Subtype: DirectorActivitySubtypePeerSetup})
	if first != directorPeerHandleSeed || second != directorPeerHandleSeed+directorPeerHandleStep {
		t.Fatalf("allocated handles = %#x/%#x", first, second)
	}
	echoed := session.directorPeerSetupStatusHandle(DirectorActivityRequest{
		Subtype:                DirectorActivitySubtypePeerSetup,
		PeerSetupHandle:        0x02757555,
		PeerSetupHandlePresent: true,
	})
	if echoed != 0x02757555 {
		t.Fatalf("echoed handle = %#x", echoed)
	}
}

func TestVenusLatePreludeDeadlineClaimsSecondNonzeroPeerSetupOnce(t *testing.T) {
	session := &Session{
		server: &Server{
			Registry:                          NewRegistry(),
			VenusPeerReservationSequenceReady: true,
		},
		worldMissionSelected: true,
	}
	if session.claimVenusLatePreludeDeadline(DirectorActivityRequest{}) {
		t.Fatal("peer setup without an identity armed the late prelude")
	}
	if session.claimVenusLatePreludeDeadline(DirectorActivityRequest{
		PeerSetupIdentityState: make([]byte, 20),
		PeerSetupPhase:         1,
		PeerSetupPhasePresent:  true,
	}) {
		t.Fatal("zero peer identity armed the late prelude")
	}
	first := make([]byte, 20)
	first[0] = 1
	if session.claimVenusLatePreludeDeadline(DirectorActivityRequest{
		PeerSetupIdentityState: first,
		PeerSetupPhase:         0,
		PeerSetupPhasePresent:  true,
	}) {
		t.Fatal("phase-zero peer setup armed the late prelude")
	}
	second := make([]byte, 20)
	second[len(second)-1] = 1
	secondReq := DirectorActivityRequest{
		PeerSetupIdentityState: second,
		PeerSetupPhase:         1,
		PeerSetupPhasePresent:  true,
	}
	if !session.claimVenusLatePreludeDeadline(secondReq) {
		t.Fatal("second nonzero peer setup did not arm the late prelude")
	}
	if session.claimVenusLatePreludeDeadline(secondReq) {
		t.Fatal("late prelude deadline armed more than once")
	}
}

func TestVenusZeroPeerSetupResponseHoldRequiresPostPreludeAllZeroPhaseOne(t *testing.T) {
	registry := NewRegistry()
	session := &Session{
		server: &Server{
			Registry:                          registry,
			VenusPeerReservationSequenceReady: true,
		},
		worldMissionSelected: true,
	}
	zero := DirectorActivityRequest{
		Subtype:                DirectorActivitySubtypePeerSetup,
		PeerSetupIdentityState: make([]byte, 20),
		PeerSetupPhase:         1,
		PeerSetupPhasePresent:  true,
	}
	if session.shouldHoldVenusMissionZeroPeerSetupResponse(zero) {
		t.Fatal("pre-prelude zero setup enabled the response hold")
	}
	if !registry.consumeWorldMissionLatePrelude() {
		t.Fatal("failed to mark the late prelude sent")
	}
	if !session.shouldHoldVenusMissionZeroPeerSetupResponse(zero) {
		t.Fatal("post-prelude zero setup did not enable the response hold")
	}
	nonzero := zero
	nonzero.PeerSetupIdentityState = append([]byte(nil), zero.PeerSetupIdentityState...)
	nonzero.PeerSetupIdentityState[0] = 1
	if session.shouldHoldVenusMissionZeroPeerSetupResponse(nonzero) {
		t.Fatal("nonzero setup enabled the response hold")
	}
	phaseZero := zero
	phaseZero.PeerSetupPhase = 0
	if session.shouldHoldVenusMissionZeroPeerSetupResponse(phaseZero) {
		t.Fatal("phase-zero setup enabled the response hold")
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

func TestVenusMissionLatePreludeReleaseMatchesObservedWorldSensors(t *testing.T) {
	prefix := []byte{0x00, 0x00, 0x00, 0x00, 0x00, 0x3d, 0x55, 0xe2, 0xdc, 0x43, 0x60}
	for _, tc := range []struct {
		name    string
		bodyLen int
		trailer [4]byte
	}{
		{name: "compact", bodyLen: 43, trailer: [4]byte{0x00, 0x00, 0x00, 0x20}},
		{name: "expanded", bodyLen: 56, trailer: [4]byte{0x00, 0x00, 0x00, 0x90}},
		{name: "expanded-epoch-2", bodyLen: 57, trailer: [4]byte{0x00, 0x00, 0x02, 0x00}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			registry := NewRegistry()
			session := &Session{
				server:                        &Server{Registry: registry},
				worldMissionSecondaryActivity: true,
			}
			req := SelectedAccountRequest{
				Kind:    SAKind06,
				Body:    append(append([]byte(nil), prefix...), make([]byte, tc.bodyLen-len(prefix))...),
				Trailer: tc.trailer,
			}
			if !session.shouldReleaseVenusMissionLatePrelude(req) {
				t.Fatal("late Venus world sensor did not release the prelude")
			}
			if session.shouldReleaseVenusMissionLatePrelude(req) {
				t.Fatal("late Venus world sensor released the prelude twice")
			}
		})
	}

	wrongRegistry := NewRegistry()
	wrongSession := &Session{
		server:                        &Server{Registry: wrongRegistry},
		worldMissionSecondaryActivity: true,
	}
	wrongReq := SelectedAccountRequest{
		Kind:    SAKind06,
		Body:    append(append([]byte(nil), prefix...), make([]byte, 32)...),
		Trailer: [4]byte{0x00, 0x00, 0x00, 0x20},
	}
	wrongReq.Body[5] = 0x3e
	if wrongSession.shouldReleaseVenusMissionLatePrelude(wrongReq) {
		t.Fatal("unrelated world sensor released the prelude")
	}
	wrongReq.Body[5] = prefix[5]
	wrongReq.Trailer = [4]byte{0x00, 0x00, 0x00, 0x90}
	if wrongSession.shouldReleaseVenusMissionLatePrelude(wrongReq) {
		t.Fatal("mismatched world sensor length/trailer released the prelude")
	}
}

func TestVenusMissionPeerPrepArmMatchesEarlierWorldSensor(t *testing.T) {
	requests := []SelectedAccountRequest{
		{
			Kind: SAKind06,
			Body: []byte{
				0x00, 0x00, 0x00, 0x00, 0x00, 0x37, 0x3a, 0xa0, 0x63, 0x00,
				0xa0, 0x07, 0xe0, 0x25, 0x61, 0x00, 0x00, 0x00, 0x00,
			},
			Trailer: [4]byte{0x00, 0x00, 0x01, 0x80},
		},
		{
			Kind: SAKind06,
			Body: []byte{
				0x00, 0x00, 0x00, 0x00, 0x00, 0x37, 0x3a, 0xa0, 0x63, 0x00,
				0xa0, 0x07, 0xe0, 0x25, 0x61, 0x20, 0x40, 0x00, 0x00, 0x00,
			},
			Trailer: [4]byte{0x00, 0x00, 0x03, 0x00},
		},
	}
	for i, req := range requests {
		registry := NewRegistry()
		session := &Session{
			role:                          "activity",
			server:                        &Server{Registry: registry},
			worldMissionSecondaryActivity: true,
		}
		if !session.shouldArmVenusMissionPeerPrep(req) {
			t.Fatalf("earlier Venus world sensor variant %d did not arm peer prep", i)
		}
		if session.shouldArmVenusMissionPeerPrep(req) {
			t.Fatalf("earlier Venus world sensor variant %d armed peer prep twice", i)
		}
	}

	wrongRegistry := NewRegistry()
	wrongSession := &Session{
		role:                          "activity",
		server:                        &Server{Registry: wrongRegistry},
		worldMissionSecondaryActivity: true,
	}
	wrongReq := requests[0]
	wrongReq.Body = append([]byte(nil), requests[0].Body...)
	wrongReq.Body[11] = 0x03
	if wrongSession.shouldArmVenusMissionPeerPrep(wrongReq) {
		t.Fatal("later a003 world sensor armed peer prep")
	}
}

func TestVenusPostPeerAuthority23DispatchesPerRoleAndKeepsCommitLatch(t *testing.T) {
	primary := &Session{}
	world := &Session{worldMissionSecondaryActivity: true}
	primary.markVenusPostPeerAuthPending()
	world.markVenusPostPeerAuthPending()

	req23 := SelectedAccountRequest{Kind: SAClientAuthoritativeDataUpdate, Body: make([]byte, 23)}
	if names, ok := primary.consumeVenusPostPeerAuth(req23); !ok || !slices.Equal(names, []string{SAFixtureVenusEyePrimaryAuthority23}) {
		t.Fatalf("primary 23-byte authority dispatch = %#v, %v", names, ok)
	}
	if names, ok := world.consumeVenusPostPeerAuth(req23); !ok || !slices.Equal(names, []string{SAFixtureVenusEyeWorldAuthority23}) {
		t.Fatalf("world 23-byte authority dispatch = %#v, %v", names, ok)
	}

	req22 := SelectedAccountRequest{Kind: SAClientAuthoritativeDataUpdate, Body: make([]byte, 22)}
	if names, ok := primary.consumeVenusPostPeerAuth(req22); !ok || !slices.Equal(names, []string{SAFixtureVenusMissionPostPeerAuth}) {
		t.Fatalf("primary 22-byte authority commit = %#v, %v", names, ok)
	}
	if names, ok := world.consumeVenusPostPeerAuth(req22); !ok || !slices.Equal(names, []string{SAFixtureVenusWorldPostPeerAuth}) {
		t.Fatalf("world 22-byte authority commit = %#v, %v", names, ok)
	}
	if names, ok := world.consumeVenusPostPeerAuth(req22); ok || len(names) != 0 {
		t.Fatalf("world authority latch remained armed after commit: %#v, %v", names, ok)
	}
}

func TestVenusMissionPeerPrepAndWorldStateFixturesAreAsymmetric(t *testing.T) {
	primary, ok, err := LoadSelectedAccountBurstFixture(SAFixtureVenusMissionPeerPrep)
	if err != nil || !ok {
		t.Fatalf("load primary peer-prep fixture: ok=%v err=%v", ok, err)
	}
	world, ok, err := LoadSelectedAccountBurstFixture(SAFixtureVenusWorldKind06_34)
	if err != nil || !ok {
		t.Fatalf("load world state fixture: ok=%v err=%v", ok, err)
	}
	primaryReq, err := ParseSelectedAccountRequest(primary.CapturedRequestPayload)
	if err != nil {
		t.Fatal(err)
	}
	worldReq, err := ParseSelectedAccountRequest(world.CapturedRequestPayload)
	if err != nil {
		t.Fatal(err)
	}
	if primaryReq.Kind != SAClientAuthoritativeDataUpdate || len(primaryReq.Body) != 13 {
		t.Fatalf("primary peer-prep request = kind 0x%02x body_len %d", primaryReq.Kind, len(primaryReq.Body))
	}
	if worldReq.Kind != SAKind06 || len(worldReq.Body) != 126 {
		t.Fatalf("world state request = kind 0x%02x body_len %d", worldReq.Kind, len(worldReq.Body))
	}
	if primary.CapturedToken == world.CapturedToken {
		t.Fatal("primary and world fixtures unexpectedly share a service token")
	}
	assertKinds := func(label string, responses []SelectedAccountResponse, want ...SelectedAccountKind) {
		t.Helper()
		if len(responses) != len(want) {
			t.Fatalf("%s response count = %d, want %d", label, len(responses), len(want))
		}
		for i := range want {
			if responses[i].RowKind != want[i] {
				t.Fatalf("%s response[%d] kind = 0x%02x, want 0x%02x", label, i, responses[i].RowKind, want[i])
			}
		}
	}
	assertKinds("primary", primary.Responses, 0x0b, 0x01, 0x02)
	assertKinds("world", world.Responses, 0x05, 0x0b, 0x01, 0x02)
}

func TestVenusMissionHeartbeatPeerPrepWaitRequiresWorldSecondary(t *testing.T) {
	registry := NewRegistry()
	server := &Server{Registry: registry}
	primary := &Session{id: "activity-primary", role: "activity", server: server}
	heartbeat := SelectedAccountRequest{Kind: SASendClientHeartbeat, Body: make([]byte, 1311)}
	registry.register(primary)
	if !primary.shouldUseVenusMissionHeartbeatPeerPrepFallback(heartbeat) {
		t.Fatal("heartbeat fallback was disabled before the Director late prelude")
	}
	if primary.hasWorldMissionSecondaryActivity() {
		t.Fatal("primary-only activity registry reported a world secondary")
	}

	host := &Session{id: "activity-host", role: "activity", server: server, worldMissionHostActivity: true}
	registry.register(host)
	if primary.hasWorldMissionSecondaryActivity() {
		t.Fatal("mission-host activity incorrectly enabled the peer-prep wait")
	}

	world := &Session{id: "activity-world", role: "activity", server: server, worldMissionSecondaryActivity: true}
	registry.register(world)
	if !primary.hasWorldMissionSecondaryActivity() {
		t.Fatal("registered world-secondary activity did not enable the peer-prep wait")
	}
	if !registry.consumeWorldMissionLatePrelude() {
		t.Fatal("failed to mark the Director late prelude sent")
	}
	if primary.shouldUseVenusMissionHeartbeatPeerPrepFallback(heartbeat) {
		t.Fatal("heartbeat fallback remained enabled after the Director late prelude")
	}
}

func TestVenusMissionNativeAuthorityLazilyPublishesPeerPrep(t *testing.T) {
	registry := NewRegistry()
	server := &Server{Registry: registry, WorldEndpoint: "127.0.0.1:3074"}
	primary := &Session{id: "activity-primary", role: "activity", server: server}
	world := &Session{id: "activity-world", role: "activity", server: server, worldMissionSecondaryActivity: true}
	registry.register(primary)
	registry.register(world)

	peerPrep, err := world.ensureVenusMissionPeerPrepForNativeAuthority(context.Background(), 6, 60)
	if err != nil {
		t.Fatal(err)
	}
	if peerPrep == nil {
		t.Fatal("native world authority did not prepare peer prep")
	}
	if peerPrep.primary != primary || peerPrep.world != world || len(peerPrep.primaryResponses) != 3 || len(peerPrep.worldResponses) != 4 {
		t.Fatalf("prepared peer prep = %#v", peerPrep)
	}
	if primary.venusMissionPeerPrepSnapshot() != peerPrep || world.venusMissionPeerPrepSnapshot() != peerPrep {
		t.Fatal("native authority did not publish one shared peer-prep burst")
	}
	if peerPrep.triggerOrdinal != 6 || peerPrep.triggerContext != 60 {
		t.Fatalf("native trigger = ordinal %d context %d", peerPrep.triggerOrdinal, peerPrep.triggerContext)
	}
	got, err := primary.ensureVenusMissionPeerPrepForNativeAuthority(context.Background(), 12, 50)
	if err != nil || got != peerPrep {
		t.Fatalf("primary native authority observed peer prep = %#v, %v", got, err)
	}
}

func TestVenusMissionPeerPrepCompletionLatchWaitsForPrimaryHead(t *testing.T) {
	primary := &Session{}
	burst := &venusMissionPeerPrepBurst{primary: primary, world: &Session{}, worldStateSeen: true}
	primary.storeVenusMissionPeerPrep(burst)
	if !burst.noteDirectorReservation(primary) {
		t.Fatal("Director reservation did not arm peer-prep completion")
	}

	if got := primary.takeVenusMissionPeerPrepAfterHead(); got != nil {
		t.Fatal("peer-prep completion consumed the burst before the primary head")
	}
	burst.mu.Lock()
	burst.primaryHeadSent = true
	burst.primaryHeadCommitted = true
	burst.mu.Unlock()
	if got := primary.takeVenusMissionPeerPrepAfterHead(); got != burst {
		t.Fatal("peer-prep completion did not consume the burst after the primary head")
	}
	if got := primary.takeVenusMissionPeerPrepAfterHead(); got != nil {
		t.Fatal("peer-prep completion consumed the burst twice")
	}
}

func TestVenusMissionPeerPrepDirectHeadAllowsDirectorCompletion(t *testing.T) {
	primary := &Session{}
	burst := &venusMissionPeerPrepBurst{primary: primary, world: &Session{}, worldStateSeen: true}
	primary.storeVenusMissionPeerPrep(burst)
	if !burst.noteDirectorReservation(primary) {
		t.Fatal("Director reservation did not arm peer-prep completion")
	}
	burst.mu.Lock()
	burst.primaryHeadSent = true
	burst.primaryHeadCommitted = true
	burst.primaryBatchSent = true
	burst.mu.Unlock()

	if got := primary.takeVenusMissionPeerPrepAfterHead(); got != burst {
		t.Fatal("Director completion did not claim the tail after a directly dispatched head")
	}
}

func TestVenusMissionWorldAuthorityClaimsPrimaryHead(t *testing.T) {
	t.Parallel()

	primaryResponses := []SelectedAccountResponse{{RowKind: 0x0b}, {RowKind: 0x01}, {RowKind: 0x02}}
	primary := &Session{}
	world := &Session{worldMissionSecondaryActivity: true}
	burst := &venusMissionPeerPrepBurst{
		primary:          primary,
		world:            world,
		primaryResponses: primaryResponses,
	}
	if _, ok := burst.claimNativePrimaryFromWorldAuthority(world); ok {
		t.Fatal("world authority claimed the primary head before authority was observed")
	}
	if !burst.noteNativeWorldAuthority(world) {
		t.Fatal("world authority was not recorded")
	}
	got, ok := burst.claimNativePrimaryFromWorldAuthority(world)
	if !ok || !slices.EqualFunc(got, primaryResponses, func(a, b SelectedAccountResponse) bool { return a.RowKind == b.RowKind }) {
		t.Fatalf("world-authority primary claim = %#v, %v", got, ok)
	}
	ready, _ := burst.completionReady()
	if ready {
		t.Fatal("primary head alone marked the paired completion ready")
	}
	if !burst.noteDirectorReservation(primary) {
		t.Fatal("Director reservation was not recorded")
	}
	if !burst.markPrimaryHeadCommitted(primary) {
		t.Fatal("primary head write was not committed")
	}
	burst.mu.Lock()
	burst.worldStateSeen = true
	burst.mu.Unlock()
	ready, reservationAt := burst.completionReady()
	if !ready || reservationAt.IsZero() {
		t.Fatalf("paired completion readiness = %t at %v", ready, reservationAt)
	}
	if _, ok := burst.claimNativePrimaryFromWorldAuthority(world); ok {
		t.Fatal("world authority claimed the primary head twice")
	}
}

func TestVenusMissionPrimaryAuthorityOwnsPrimaryHead(t *testing.T) {
	t.Parallel()

	primaryResponses := []SelectedAccountResponse{{RowKind: 0x0b}, {RowKind: 0x01}, {RowKind: 0x02}}
	primary := &Session{}
	world := &Session{worldMissionSecondaryActivity: true}
	burst := &venusMissionPeerPrepBurst{
		primary:          primary,
		world:            world,
		primaryResponses: primaryResponses,
	}
	if !burst.noteNativeWorldAuthority(world) {
		t.Fatal("world authority was not recorded")
	}
	if !burst.noteNativePrimaryAuthority(primary) {
		t.Fatal("primary authority was not recorded")
	}
	if !burst.primaryAuthorityWasSeen() {
		t.Fatal("primary authority was not visible to the world-side recovery")
	}
	if _, ok := burst.claimNativePrimaryFromWorldAuthority(world); ok {
		t.Fatal("world authority stole the head after primary authority was observed")
	}
	got, ok := burst.claimNativeRole(primary)
	if !ok || !slices.EqualFunc(got, primaryResponses, func(a, b SelectedAccountResponse) bool { return a.RowKind == b.RowKind }) {
		t.Fatalf("primary-authority claim = %#v, %v", got, ok)
	}
}

func TestVenusMissionPeerPrepNativeSequenceClaimsBothLogicalBatches(t *testing.T) {
	t.Parallel()

	burst := &venusMissionPeerPrepBurst{}
	if !burst.claimNativeSequence() {
		t.Fatal("first native sequence claim = false, want true")
	}
	burst.mu.Lock()
	primaryHeadSent := burst.primaryHeadSent
	primaryBatchSent := burst.primaryBatchSent
	worldBatchSent := burst.worldBatchSent
	burst.mu.Unlock()
	if !primaryHeadSent || !primaryBatchSent || !worldBatchSent {
		t.Fatalf("claimed state = head:%t primary:%t world:%t, want all true", primaryHeadSent, primaryBatchSent, worldBatchSent)
	}
	if burst.claimNativeSequence() {
		t.Fatal("second native sequence claim = true, want false")
	}
}

func TestVenusMissionLateKind12BarrierUsesSecondWorldRequest(t *testing.T) {
	t.Parallel()

	world := &Session{worldMissionSecondaryActivity: true}
	world.noteVenusMissionLateKind12(SAIncident, 1)
	if !world.venusMissionLateKind12At.IsZero() {
		t.Fatal("first world kind-0x12 armed the late resource barrier")
	}
	world.noteVenusMissionLateKind12(SAIncident, 2)
	want := world.venusMissionLateKind12At
	if want.IsZero() {
		t.Fatal("second world kind-0x12 did not arm the late resource barrier")
	}
	got, seen, err := world.waitForVenusMissionLateKind12(context.Background(), 10*time.Millisecond)
	if err != nil {
		t.Fatalf("wait for late kind-0x12: %v", err)
	}
	if !seen || !got.Equal(want) {
		t.Fatalf("late kind-0x12 barrier = %v, %t; want %v, true", got, seen, want)
	}
}

func TestVenusMissionNativeWorldStateRequestShapes(t *testing.T) {
	for _, tc := range []struct {
		name string
		req  SelectedAccountRequest
		want bool
	}{
		{
			name: "hardware full state",
			req:  SelectedAccountRequest{Kind: SAKind06, Body: make([]byte, 126)},
			want: true,
		},
		{
			name: "local compact state",
			req:  SelectedAccountRequest{Kind: SAKind06, Body: make([]byte, 43)},
			want: true,
		},
		{
			name: "local expanded state",
			req:  SelectedAccountRequest{Kind: SAKind06, Body: make([]byte, 85)},
			want: true,
		},
		{
			name: "wrong kind",
			req:  SelectedAccountRequest{Kind: SAClientAuthoritativeDataUpdate, Body: make([]byte, 126)},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := isVenusMissionNativeWorldStateRequest(tc.req); got != tc.want {
				t.Fatalf("isVenusMissionNativeWorldStateRequest() = %t, want %t", got, tc.want)
			}
		})
	}
}

func TestVenusMissionPeerPrepNativeRoleClaimsFollowSocketOrder(t *testing.T) {
	t.Parallel()

	primaryResponses := []SelectedAccountResponse{{RowKind: 0x0b}, {RowKind: 0x01}}
	worldResponses := []SelectedAccountResponse{{RowKind: 0x05}, {RowKind: 0x0b}}
	primary := &Session{}
	world := &Session{worldMissionSecondaryActivity: true}
	burst := &venusMissionPeerPrepBurst{
		primary:          primary,
		world:            world,
		primaryResponses: primaryResponses,
		worldResponses:   worldResponses,
	}

	if !burst.noteNativeWorldAuthority(world) {
		t.Fatal("world native authority did not arm its state response")
	}
	burst.mu.Lock()
	primarySent, worldSeen, worldSent := burst.primaryBatchSent, burst.worldAuthoritySeen, burst.worldBatchSent
	burst.mu.Unlock()
	if primarySent || !worldSeen || worldSent {
		t.Fatalf("world authority flags = primary:%t seen:%t sent:%t", primarySent, worldSeen, worldSent)
	}
	if burst.noteNativeWorldAuthority(world) {
		t.Fatal("duplicate world native authority succeeded")
	}

	gotWorld, ok := burst.claimNativeWorldState(world)
	if !ok || !slices.EqualFunc(gotWorld, worldResponses, func(a, b SelectedAccountResponse) bool { return a.RowKind == b.RowKind }) {
		t.Fatalf("world state claim = %#v, %v", gotWorld, ok)
	}
	burst.mu.Lock()
	primarySent, worldSent = burst.primaryBatchSent, burst.worldBatchSent
	burst.mu.Unlock()
	if primarySent || !worldSent {
		t.Fatalf("world-first claim flags = primary:%t world:%t", primarySent, worldSent)
	}
	if _, ok := burst.claimNativeWorldState(world); ok {
		t.Fatal("duplicate world state claim succeeded")
	}

	gotPrimary, ok := burst.claimNativeRole(primary)
	if !ok || !slices.EqualFunc(gotPrimary, primaryResponses, func(a, b SelectedAccountResponse) bool { return a.RowKind == b.RowKind }) {
		t.Fatalf("primary role claim = %#v, %v", gotPrimary, ok)
	}
	burst.mu.Lock()
	primaryHead, primarySent, worldSent := burst.primaryHeadSent, burst.primaryBatchSent, burst.worldBatchSent
	burst.mu.Unlock()
	if !primaryHead || !primarySent || !worldSent {
		t.Fatalf("completed role claims = head:%t primary:%t world:%t", primaryHead, primarySent, worldSent)
	}
}

func TestVenusMissionPeerPrepNativeResponsePlanPreservesCaptureOrderWithinLocalDeadline(t *testing.T) {
	t.Parallel()

	primary := &Session{}
	world := &Session{worldMissionSecondaryActivity: true}
	primaryPlan, ok := venusMissionPeerPrepNativeResponsePlan(primary, primary, world, 3)
	if !ok || len(primaryPlan) != 2 || primaryPlan[0] != (selectedAccountResponseBatchPlan{start: 0, end: 1, delayBefore: 137 * time.Millisecond}) || primaryPlan[1] != (selectedAccountResponseBatchPlan{start: 1, end: 3, delayBefore: 148 * time.Millisecond}) {
		t.Fatalf("primary native response plan = %#v, %v", primaryPlan, ok)
	}
	worldPlan, ok := venusMissionPeerPrepNativeResponsePlan(world, primary, world, 4)
	if !ok || len(worldPlan) != 1 || worldPlan[0] != (selectedAccountResponseBatchPlan{start: 0, end: 4}) {
		t.Fatalf("world native response plan = %#v, %v", worldPlan, ok)
	}
	if _, ok := venusMissionPeerPrepNativeResponsePlan(primary, primary, world, 2); ok {
		t.Fatal("malformed primary response count received a native plan")
	}
	if _, ok := venusMissionPeerPrepNativeResponsePlan(&Session{}, primary, world, 4); ok {
		t.Fatal("unrelated session received a native response plan")
	}
}

func TestVenusMissionPeerPrepNativePairedCommitCoordinatesRoles(t *testing.T) {
	t.Parallel()

	primary := &Session{}
	world := &Session{worldMissionSecondaryActivity: true}
	burst := &venusMissionPeerPrepBurst{primary: primary, world: world}
	worldReady := make(chan error, 1)
	go func() {
		worldReady <- burst.waitForNativeWorldCommit(context.Background())
	}()

	select {
	case err := <-worldReady:
		t.Fatalf("primary wait completed before world commit armed: %v", err)
	case <-time.After(10 * time.Millisecond):
	}
	if burst.armNativeWorldCommit(primary) {
		t.Fatal("primary session armed the world commit")
	}
	if !burst.armNativeWorldCommit(world) {
		t.Fatal("world session did not arm the paired commit")
	}
	select {
	case err := <-worldReady:
		if err != nil {
			t.Fatalf("primary wait failed after world commit armed: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("primary wait did not complete after world commit armed")
	}
	if burst.armNativeWorldCommit(world) {
		t.Fatal("world commit was armed twice")
	}

	pairedDone := make(chan error, 1)
	go func() {
		pairedDone <- burst.waitForNativePairedCommit(context.Background())
	}()
	select {
	case err := <-pairedDone:
		t.Fatalf("paired wait completed before commit: %v", err)
	case <-time.After(10 * time.Millisecond):
	}
	wantErr := errors.New("paired write failed")
	if !burst.finishNativePairedCommit(wantErr) {
		t.Fatal("paired commit did not finish")
	}
	select {
	case err := <-pairedDone:
		if !errors.Is(err, wantErr) {
			t.Fatalf("paired wait error = %v, want %v", err, wantErr)
		}
	case <-time.After(time.Second):
		t.Fatal("paired wait did not complete")
	}
	if burst.finishNativePairedCommit(nil) {
		t.Fatal("paired commit finished twice")
	}
}

func TestVenusMissionPeerPrepFallbackPlanPreservesRolesAndCapturePacing(t *testing.T) {
	t.Parallel()

	primary := &Session{}
	world := &Session{worldMissionSecondaryActivity: true}
	primaryResponses := []SelectedAccountResponse{{RowKind: 0x0b}, {RowKind: 0x01}, {RowKind: 0x02}}
	worldResponses := []SelectedAccountResponse{{RowKind: 0x05}, {RowKind: 0x0b}, {RowKind: 0x01}, {RowKind: 0x02}}
	plan, ok := venusMissionPeerPrepFallbackResponsePlan(primary, world, primaryResponses, worldResponses)
	if !ok || len(plan) != 3 {
		t.Fatalf("fallback response plan = %#v, %v", plan, ok)
	}
	if plan[0].target != primary || len(plan[0].responses) != 1 || plan[0].responses[0].RowKind != 0x0b || plan[0].delayBefore != 137*time.Millisecond {
		t.Fatalf("fallback primary head = %#v", plan[0])
	}
	if plan[1].target != primary || len(plan[1].responses) != 2 || plan[1].responses[0].RowKind != 0x01 || plan[1].responses[1].RowKind != 0x02 || plan[1].delayBefore != 297*time.Millisecond {
		t.Fatalf("fallback primary tail = %#v", plan[1])
	}
	if plan[2].target != world || !slices.EqualFunc(plan[2].responses, worldResponses, func(a, b SelectedAccountResponse) bool { return a.RowKind == b.RowKind }) || plan[2].delayBefore != 11*time.Millisecond {
		t.Fatalf("fallback world batch = %#v", plan[2])
	}
	if _, ok := venusMissionPeerPrepFallbackResponsePlan(primary, world, primaryResponses[:2], worldResponses); ok {
		t.Fatal("malformed primary fallback responses received a plan")
	}
}

func TestVenusEyeAuthority23ProjectsIshtarActivityKey(t *testing.T) {
	for _, tc := range []struct {
		fixture string
		bodyLen int
	}{
		{fixture: SAFixtureVenusEyePrimaryAuthority23, bodyLen: 1779},
		{fixture: SAFixtureVenusEyeWorldAuthority23, bodyLen: 39},
	} {
		t.Run(tc.fixture, func(t *testing.T) {
			fixture := loadSelectedAccountBurstFixtureForTest(t, tc.fixture)
			responses, rewritten := rewriteVenusEyeAuthority23ActivityKey(fixture.Responses)
			if !rewritten {
				t.Fatal("Eye authority activity key was not rewritten")
			}
			if len(responses) != 4 || responses[1].RowKind != SAReplicateMembership || len(responses[1].Body) != tc.bodyLen {
				t.Fatalf("projected authority response shape = %#v", responses)
			}
			if bytes.Contains(responses[1].Body, venusEyeAuthorityActivityKey) {
				t.Fatal("projected authority retained the Eye mission activity key")
			}
			if !bytes.Contains(responses[1].Body, venusIshtarAuthorityActivityKey) {
				t.Fatal("projected authority is missing the Ishtar activity key")
			}
		})
	}
}

func TestVenusEyeWorldAuthority23UsesNativeIshtarMembership(t *testing.T) {
	eye := loadSelectedAccountBurstFixtureForTest(t, SAFixtureVenusEyeWorldAuthority23)
	ishtar := loadSelectedAccountBurstFixtureForTest(t, SAFixtureVenusWorldPostPeerAuth)
	eyeResponses, _ := rewriteVenusEyeAuthority23ActivityKey(eye.Responses)
	responses, rewritten := rewriteVenusEyeWorldAuthority23MembershipForIshtar(eyeResponses, ishtar.Responses)
	if !rewritten {
		t.Fatal("Eye world membership was not replaced with native Ishtar membership")
	}
	if len(responses) != 4 || responses[1].RowKind != SAReplicateMembership || len(responses[1].Body) != 38 {
		t.Fatalf("composed authority response shape = %#v", responses)
	}
	if !bytes.Equal(responses[1].Body, ishtar.Responses[0].Body) {
		t.Fatal("composed authority response does not use the native Ishtar membership body")
	}
	if bytes.Contains(responses[1].Body, venusEyeAuthorityActivityKey) ||
		!bytes.Contains(responses[1].Body, venusIshtarAuthorityActivityKey) {
		t.Fatal("composed authority membership has the wrong activity key")
	}
}

func TestRewriteSelectedAccountActivityKeyAcrossPackedAlignments(t *testing.T) {
	const patrolPlainsCOM01ActivityKey = uint32(0x07c2bdb2)
	responses := []SelectedAccountResponse{
		{
			RowKind: SAReplicateMembership,
			Body:    []byte{0xaa, 0x70, 0x81, 0xc2, 0xde, 0xd9, 0x40, 0x00},
		},
		{
			RowKind: SAReplicateMembership,
			Body:    []byte{0xac, 0x00, 0x03, 0x85, 0xbd, 0xb2, 0x80},
		},
		{
			RowKind: SAKind06,
			Body:    []byte{0x03, 0x85, 0xbd, 0xb2},
		},
	}

	got, count := rewriteSelectedAccountActivityKey(responses, 0x0385bdb2, patrolPlainsCOM01ActivityKey)
	if count != 2 {
		t.Fatalf("rewritten activity keys = %d, want 2", count)
	}
	if want := []byte{0xaa, 0x70, 0x83, 0xe1, 0x5e, 0xd9, 0x40, 0x00}; !bytes.Equal(got[0].Body, want) {
		t.Fatalf("bit-offset-1 activity key = %x, want %x", got[0].Body, want)
	}
	if want := []byte{0xac, 0x00, 0x07, 0xc2, 0xbd, 0xb2, 0x80}; !bytes.Equal(got[1].Body, want) {
		t.Fatalf("byte-aligned activity key = %x, want %x", got[1].Body, want)
	}
	if !bytes.Equal(got[2].Body, responses[2].Body) {
		t.Fatal("non-membership response was rewritten")
	}
	if bytes.Equal(got[0].Body, responses[0].Body) || bytes.Equal(got[1].Body, responses[1].Body) {
		t.Fatal("input response bodies were mutated")
	}
}

func TestVenusMissionLatePreludeFixtures(t *testing.T) {
	primary, ok, err := LoadSelectedAccountBurstFixture(SAFixtureVenusMissionLateSensors)
	if err != nil || !ok {
		t.Fatalf("load late primary sensor fixture: ok=%v err=%v", ok, err)
	}
	world, ok, err := LoadSelectedAccountBurstFixture(SAFixtureVenusWorldKind06_33)
	if err != nil || !ok {
		t.Fatalf("load late world sensor fixture: ok=%v err=%v", ok, err)
	}
	assertKinds := func(label string, responses []SelectedAccountResponse, want ...SelectedAccountKind) {
		t.Helper()
		if len(responses) != len(want) {
			t.Fatalf("%s response count = %d, want %d", label, len(responses), len(want))
		}
		for i := range want {
			if responses[i].RowKind != want[i] {
				t.Fatalf("%s response[%d] kind = 0x%02x, want 0x%02x", label, i, responses[i].RowKind, want[i])
			}
		}
	}
	assertKinds("primary", primary.Responses, 0x05, 0x05)
	assertKinds("world", world.Responses, 0x05)
}
