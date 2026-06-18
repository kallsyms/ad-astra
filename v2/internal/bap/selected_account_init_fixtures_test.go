package bap

import "testing"

func TestParseSelectedAccountInitFixtureSpecs(t *testing.T) {
	t.Parallel()

	specs, err := parseSelectedAccountInitFixtureSpecs("kind=0x25,ordinal=2,mode=append,source=captures/foo.jsonl,conn=1,context=0x7,body_len=1311,trailer=0x011c9dc5,rows=0x12+0x05")
	if err != nil {
		t.Fatalf("parseSelectedAccountInitFixtureSpecs: %v", err)
	}
	if len(specs) != 1 {
		t.Fatalf("len(specs) = %d, want 1", len(specs))
	}
	spec := specs[0]
	if spec.kind == nil || *spec.kind != SASendClientHeartbeat {
		t.Fatalf("kind parsed incorrectly: %#v", spec.kind)
	}
	if spec.ordinal == nil || *spec.ordinal != 2 {
		t.Fatalf("ordinal parsed incorrectly: %#v", spec.ordinal)
	}
	if spec.mode != "append" || spec.source != "captures/foo.jsonl" || spec.conn != 1 || spec.context != 7 {
		t.Fatalf("fixture spec parsed incorrectly: %#v", spec)
	}
	if spec.bodyLen == nil || *spec.bodyLen != 1311 {
		t.Fatalf("body_len parsed incorrectly: %#v", spec.bodyLen)
	}
	if spec.trailer == nil || *spec.trailer != [4]byte{0x01, 0x1c, 0x9d, 0xc5} {
		t.Fatalf("trailer parsed incorrectly: %#v", spec.trailer)
	}
	if !spec.rowKinds[SAIncident] || !spec.rowKinds[SelectedAccountKind(0x05)] || len(spec.rowKinds) != 2 {
		t.Fatalf("row filters parsed incorrectly: %#v", spec.rowKinds)
	}
}

func TestConfiguredSelectedAccountFixturesForRequestFiltersRows(t *testing.T) {
	setup := loadSelectedAccountBurstFixtureForTest(t, SAFixtureTowerSoloSetup)
	req, err := ParseSelectedAccountRequest(setup.CapturedRequestPayload)
	if err != nil {
		t.Fatalf("ParseSelectedAccountRequest: %v", err)
	}
	t.Setenv(selectedAccountInitFixturesEnv, "kind=0x03,ordinal=1,mode=replace,source="+towerSoloGoldFixtureSource+",context=3,rows=0x04")

	configured, err := configuredSelectedAccountFixturesForRequest(req, 1, setup.CapturedRequestPayload)
	if err != nil {
		t.Fatalf("configuredSelectedAccountFixturesForRequest: %v", err)
	}
	if len(configured.replace) != 1 || len(configured.prepend) != 0 || len(configured.append) != 0 {
		t.Fatalf("configured fixture buckets = %#v", configured)
	}
	responses := configured.replace[0].ResponsesForLiveRequest(setup.CapturedRequestPayload)
	if len(responses) != 1 {
		t.Fatalf("len(responses) = %d, want 1", len(responses))
	}
	if responses[0].RowKind != SelectedAccountKind(0x04) {
		t.Fatalf("row kind = 0x%02x, want 0x04", responses[0].RowKind)
	}
}

func TestConfiguredSelectedAccountFixturesForRequestSilent(t *testing.T) {
	setup := loadSelectedAccountBurstFixtureForTest(t, SAFixtureTowerSoloSetup)
	req, err := ParseSelectedAccountRequest(setup.CapturedRequestPayload)
	if err != nil {
		t.Fatalf("ParseSelectedAccountRequest: %v", err)
	}
	t.Setenv(selectedAccountInitFixturesEnv, "kind=0x03,ordinal=1,mode=silent")

	configured, err := configuredSelectedAccountFixturesForRequest(req, 1, setup.CapturedRequestPayload)
	if err != nil {
		t.Fatalf("configuredSelectedAccountFixturesForRequest: %v", err)
	}
	if !configured.silent {
		t.Fatalf("configured.silent = false, want true")
	}
}
