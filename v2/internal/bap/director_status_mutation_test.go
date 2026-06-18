package bap

import (
	"encoding/hex"
	"strings"
	"testing"
)

func TestDirectorSelectionListField2ToField1(t *testing.T) {
	fixture, ok, err := LoadDirectorActivityStatusFixture(DirectorFixtureTowerSoloSubtype4)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("director fixture missing")
	}
	payload := append([]byte(nil), fixture.Payload...)
	count, err := directorSelectionListField2ToField1(payload)
	if err != nil {
		t.Fatal(err)
	}
	if count != 4 {
		t.Fatalf("mutation count = %d, want 4", count)
	}
	if len(payload) != len(fixture.Payload) {
		t.Fatalf("payload len = %d, want %d", len(payload), len(fixture.Payload))
	}
	if got := hex.EncodeToString(payload); strings.Count(got, "121d08") != 0 {
		t.Fatalf("mutated payload still contains field-2 candidate tag: %s", got)
	}
	if got := hex.EncodeToString(payload); strings.Count(got, "0a1d08") != 4 {
		t.Fatalf("mutated payload field-1 long candidate count = %d, want 4", strings.Count(got, "0a1d08"))
	}
}

func TestDirectorSelectionStatusFromFixturePreservesLiveToken(t *testing.T) {
	tower, ok, err := LoadDirectorActivityStatusFixture(DirectorFixtureTowerSoloSubtype4)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("tower director fixture missing")
	}
	live, ok := RewriteDirectorActivityStatusToken(tower.Payload, []byte{0xac, 0x02})
	if !ok {
		t.Fatal("tower token rewrite failed")
	}
	mutated, err := directorSelectionStatusFromFixture(DirectorFixtureCosmodromeInitialSubtype4, live)
	if err != nil {
		t.Fatal(err)
	}
	if len(mutated) != 183 {
		t.Fatalf("mutated len = %d, want 183", len(mutated))
	}
	token, ok := protoRawVarintField(mutated, 2, 0x10)
	if !ok {
		t.Fatal("mutated payload missing token")
	}
	if got := hex.EncodeToString(token); got != "ac02" {
		t.Fatalf("mutated token = %s, want ac02", got)
	}
	if got := hex.EncodeToString(mutated[:8]); got != "00c8080410ac0222" {
		t.Fatalf("mutated head = %s", got)
	}
}
