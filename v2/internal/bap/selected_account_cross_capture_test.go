package bap

import (
	"bytes"
	"testing"
)

func TestSelectedAccountSetupStateProjectsAcrossHardwareCaptures(t *testing.T) {
	tower, ok, err := LoadSelectedAccountBurstFixture(SAFixtureTowerSoloSetup)
	if err != nil || !ok {
		t.Fatalf("load Tower setup: ok=%v err=%v", ok, err)
	}
	venus, ok, err := LoadSelectedAccountBurstFixture(SAFixtureVenusMissionSetup)
	if err != nil || !ok {
		t.Fatalf("load Venus setup: ok=%v err=%v", ok, err)
	}

	assertSelectedAccountSetupStateProjection(t, "Tower to Venus", tower, venus)
	assertSelectedAccountSetupStateProjection(t, "Venus to Tower", venus, tower)
}

func assertSelectedAccountSetupStateProjection(t *testing.T, label string, source, target SelectedAccountBurstFixture) {
	t.Helper()
	projected := source.ResponsesForLiveRequest(target.CapturedRequestPayload)
	for i := range projected {
		projected[i] = rewriteSelectedAccountResponseWithSetup(
			projected[i],
			source.CapturedRequestPayload,
			target.CapturedRequestPayload,
		)
	}
	got, ok := selectedAccountResponseOfKind(projected, 0x0b)
	if !ok {
		t.Fatalf("%s projection has no kind-0x0b setup-state row", label)
	}
	want, ok := selectedAccountResponseOfKind(target.Responses, 0x0b)
	if !ok {
		t.Fatalf("%s target has no kind-0x0b setup-state row", label)
	}
	if !bytes.Equal(got.Marshal(), want.Marshal()) {
		t.Fatalf("%s kind-0x0b setup-state projection does not match target hardware capture", label)
	}
}

func selectedAccountResponseOfKind(responses []SelectedAccountResponse, kind SelectedAccountKind) (SelectedAccountResponse, bool) {
	for _, response := range responses {
		if response.RowKind == kind {
			return response, true
		}
	}
	return SelectedAccountResponse{}, false
}
