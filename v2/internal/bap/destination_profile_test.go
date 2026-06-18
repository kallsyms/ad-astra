package bap

import (
	"bytes"
	"encoding/hex"
	"testing"

	"github.com/kallsyms/d1-server/v2/internal/wire"
)

func TestDestinationProfileForDirectorRequest(t *testing.T) {
	payload, err := hex.DecodeString("080210041897d8f68bb4d493a4695a0c0889ddb6f00610f4b3a6a406")
	if err != nil {
		t.Fatal(err)
	}
	req, err := ParseDirectorActivityRequest(payload)
	if err != nil {
		t.Fatal(err)
	}
	profile := destinationProfileForDirectorRequest(req)
	if profile != destinationProfileCosmodrome {
		t.Fatalf("profile = %q, want %q", profile, destinationProfileCosmodrome)
	}
	if got := directorSelectionFixtureForProfile(profile); got != DirectorFixtureCosmodromeInitialSubtype4 {
		t.Fatalf("director fixture = %q", got)
	}
}

func TestForcedDestinationProfileWinsOverDirectorSelector(t *testing.T) {
	enc := wire.NewEncoder()
	enc.Varint(1, 2)
	enc.Varint(2, uint64(DirectorActivitySubtypeDirectorSelection))
	enc.Varint(3, 0x1234)
	enc.Bytes(11, directorSelectionTowerKey)
	req, err := ParseDirectorActivityRequest(enc.BytesValue())
	if err != nil {
		t.Fatal(err)
	}
	session := &Session{server: &Server{DestinationProfile: "cosmodrome"}}
	if got := session.chooseDestinationProfile(req); got != destinationProfileCosmodrome {
		t.Fatalf("forced profile = %q, want %q", got, destinationProfileCosmodrome)
	}
}

func TestBootstrapResourceFixtureFollowsDestinationProfile(t *testing.T) {
	if got := bootstrapResourceFixtureForProfile("cosmodrome"); got != ResourceFixtureCosmodromeBootstrap {
		t.Fatalf("cosmodrome bootstrap fixture = %q, want %q", got, ResourceFixtureCosmodromeBootstrap)
	}
	fixture, ok, err := LoadNamedResourceFixture(ResourceFixtureCosmodromeBootstrap)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("cosmodrome bootstrap fixture was not loaded")
	}
	if fixture.SourcePath != cosmodromeFirstMissionFixtureSource || fixture.FrameOrder != 374 {
		t.Fatalf("fixture metadata = %+v", fixture)
	}
	if fixture.Context != 1 {
		t.Fatalf("fixture context = %d, want 1", fixture.Context)
	}
	if len(fixture.Payload) != 17271 {
		t.Fatalf("fixture payload len = %d, want 17271", len(fixture.Payload))
	}
	if got := bootstrapResourceFixtureForProfile("tower"); got != BootstrapResourceFixtureName {
		t.Fatalf("tower bootstrap fixture = %q, want %q", got, BootstrapResourceFixtureName)
	}
}

func TestCosmodromePostDirectorBatchesArmFromDirectorSelection(t *testing.T) {
	session := &Session{destinationProfile: destinationProfileCosmodrome}
	if got := session.nextPostDirector02BEBatch(); got != 0 {
		t.Fatalf("unarmed batch = %d, want 0", got)
	}
	session.armPostDirector02BEBatches()
	if got := session.nextPostDirector02BEBatch(); got != 1 {
		t.Fatalf("first armed batch = %d, want 1", got)
	}
	if got := session.nextPostDirector02BEBatch(); got != 2 {
		t.Fatalf("second armed batch = %d, want 2", got)
	}
}

func TestCosmodromeSuppressesUncapturedActivityFallbacks(t *testing.T) {
	for _, kind := range []SelectedAccountKind{
		SAActivityClientRequestRefresh,
		SAClientAuthoritativeDataUpdate,
		SASendClientHeartbeat,
		SAPeerLeaveRequest,
		SARefreshInspirations,
	} {
		req := SelectedAccountRequest{Kind: kind}
		if !selectedAccountShouldSuppressResponseForProfile(destinationProfileCosmodrome, req, 3, "") {
			t.Fatalf("kind %#x was not suppressed", kind)
		}
	}
}

func TestDirectorPeerSetupHandleMatchesCapturedTowerStatus(t *testing.T) {
	enc := wire.NewEncoder()
	enc.Varint(1, 2)
	enc.Varint(2, uint64(DirectorActivitySubtypePeerSetup))
	enc.Varint(3, 0x1234)
	req, err := ParseDirectorActivityRequest(enc.BytesValue())
	if err != nil {
		t.Fatal(err)
	}
	payload := BuildHandleDirectorStatus(req, directorPeerSetupHandleForProfile(destinationProfileCosmodrome))
	if !bytes.Contains(payload, []byte{0x2a, 0x05, 0x08, 0x98, 0xb6, 0xc4, 0x0f}) {
		t.Fatalf("peer setup status does not contain captured handle: %x", payload)
	}
}
