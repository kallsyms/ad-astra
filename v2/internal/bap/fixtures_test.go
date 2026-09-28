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
	if _, _, err := ParseSelectedAccountJoinRequest(fixture.CapturedRequestPayload); err != nil {
		t.Fatalf("parse Cosmodrome patrol setup: %v", err)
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
	if fixture.State.Report.PeerKeyLength != 0x24 || fixture.State.ModePrefix != 0x0c02 || fixture.State.WorldToken != 0xaae1b8b0 {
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

// decodeEmbeddedHex is only needed by independent capture fixtures in tests.
func decodeEmbeddedHex(value string) ([]byte, error) {
	return hex.DecodeString(strings.Join(strings.Fields(value), ""))
}

// requestFromHistoricalCaptureParts assembles older authored test vectors whose
// source split placed the C08 header inside the first part. The returned request
// always exposes the native envelope, including the complete schema body.
func requestFromHistoricalCaptureParts(token [8]byte, kind SelectedAccountKind, prefix []byte, suffix [4]byte) SelectedAccountRequest {
	full := append(append([]byte(nil), prefix...), suffix[:]...)
	return NewSelectedAccountRequest(token, kind, full[4:], binary.BigEndian.Uint32(full[:4]))
}
