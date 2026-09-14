package app

import (
	"context"
	"testing"
)

func TestRosterLevelOverrideValidation(t *testing.T) {
	if err := validateRosterLevelOverride(40); err != nil {
		t.Fatal(err)
	}
	if err := validateRosterLevelOverride(41); err == nil {
		t.Fatal("level 41 override was accepted")
	}
}

func TestShouldInitiateVenusInboundPeer(t *testing.T) {
	if !shouldInitiateVenusInboundPeer(Config{VenusPeerReservationSequence: true}) {
		t.Fatal("capture-backed Venus sequence should retain the inbound local-host experiment")
	}
	if shouldInitiateVenusInboundPeer(Config{
		VenusPeerReservationSequence: true,
		RemoteHostJoinSequence:       true,
	}) {
		t.Fatal("remote-host join sequence must leave transport initiation to the client")
	}
	if shouldInitiateVenusInboundPeer(Config{RemoteHostJoinSequence: true}) {
		t.Fatal("remote-host join sequence does not itself request an inbound peer")
	}
}

func TestRetailContentBaseURLDefaultsToHTTPListener(t *testing.T) {
	got := retailContentBaseURL(Config{
		HTTPAddr:  "127.0.0.1:8080",
		HTTPSAddr: "127.0.0.1:8443",
	})
	const want = "http://127.0.0.1:8080/retail/v1"
	if got != want {
		t.Fatalf("retailContentBaseURL = %q, want %q", got, want)
	}
}

func TestRetailContentBaseURLOverride(t *testing.T) {
	got := retailContentBaseURL(Config{
		HTTPAddr:       "127.0.0.1:8080",
		ContentBaseURL: " http://127.0.0.1:9090/custom ",
	})
	const want = "http://127.0.0.1:9090/custom"
	if got != want {
		t.Fatalf("retailContentBaseURL = %q, want %q", got, want)
	}
}

func TestAuthenticationConfigurationFailsClosed(t *testing.T) {
	for _, cfg := range []Config{
		{},
		{RPCNPublicKeyFile: "key.pem", InsecureLocalAuth: true},
		{RPCNPublicKeyFile: "key.pem", LocalAccountBindingsFile: "bindings.json"},
		{RPCNPublicKeyFile: "key.pem", HTTPSCleartextOK: true},
	} {
		if err := Run(context.Background(), cfg); err == nil {
			t.Fatal("unsafe authentication configuration accepted")
		}
	}
}
