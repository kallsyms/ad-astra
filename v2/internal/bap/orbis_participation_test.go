package bap

import (
	"testing"

	"github.com/kallsyms/ad-astra/internal/bapwire"
)

func TestOrbisParticipationPreservesPeerStampAcrossNativeWordArrays(t *testing.T) {
	var w SchemaBitWriter
	w.WriteBit(false) // No transform.
	w.WriteBit(true)  // Network state is present.
	w.WriteUint(0, 2) // No joinability or member changes.
	w.WriteBit(true)
	w.WriteBit(false)
	w.WriteBit(true)
	w.WriteUint(123, 64)
	w.WriteBit(false)
	w.WriteBit(true)
	for _, count := range []int{11, 340} {
		w.WriteBit(true)
		for i := range count {
			w.WriteUint(uint64(i+1), 32)
		}
	}
	body := w.Bytes()
	report, err := parseParticipationReport(body, bapwire.ClientBuildOrbis56578)
	if err != nil {
		t.Fatal(err)
	}
	target, err := report.target(fireteamTarget{})
	if err != nil || target.Stamp != 123 {
		t.Fatalf("decoded stamp %d, error %v", target.Stamp, err)
	}
	for _, malformed := range [][]byte{body[:len(body)-1], append(append([]byte{}, body...), 0)} {
		if _, err := parseParticipationReport(malformed, bapwire.ClientBuildOrbis56578); err == nil {
			t.Fatal("accepted mis-sized participation report")
		}
	}
	if _, err := parseParticipationReport(body, bapwire.ClientBuildPS3); err == nil {
		t.Fatal("PS3 session accepted Orbis-only layout")
	}
}
