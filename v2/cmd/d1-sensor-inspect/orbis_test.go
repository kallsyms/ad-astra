package main

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"io"
	"strings"
	"testing"
)

func TestCLIOrbisNativePlayerReportPreservesCapturedDialect(t *testing.T) {
	// Authenticated 1.33 Cosmodrome first-player readiness capture, with its
	// player identity anonymized. Also independently exercised by the native
	// protocol fixture in bap/orbis_world_test.go; no local encoder supplies it.
	const native = "8028f0d81c03600170000001d02393b8b1a0fe000001fffffffc000000000000000000060000080000000000000010"
	body, err := hex.DecodeString(native)
	if err != nil {
		t.Fatal(err)
	}
	input := row(3, 1, 1.5, requestHex(body))
	var output bytes.Buffer
	if err := run([]string{"-input", "-", "-client-build", "orbis-56578"}, strings.NewReader(input), &output, io.Discard); err != nil {
		t.Fatal(err)
	}
	var decoded report
	if err := json.Unmarshal(output.Bytes(), &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.ClientBuild != "orbis-56578" || decoded.DecodedBatches != 1 || len(decoded.Failures) != 0 || len(decoded.Latest) != 1 {
		t.Fatalf("native report: %+v", decoded)
	}
	player := decoded.Latest[0].Record.PlayerState
	if player == nil || player.OrbisUnknown28 != -1 || !player.Core.Ready() || player.Core.Started() {
		t.Fatalf("captured native readiness was lost: %+v", player)
	}
	// The same bytes must not silently select a dialect from a registry key or
	// a successful-looking prefix. The caller chooses the captured schema.
	legacy, err := inspect(strings.NewReader(input), allFilters())
	if err != nil || legacy.ClientBuild != "ps3" || len(legacy.Failures) == 0 || len(legacy.Latest) != 0 {
		t.Fatalf("legacy decoder accepted the native player layout: %+v (%v)", legacy, err)
	}
	if err := run([]string{"-input", "-", "-client-build", "orbis"}, strings.NewReader(input), io.Discard, io.Discard); err == nil {
		t.Fatal("accepted an unqualified client build")
	}
}
