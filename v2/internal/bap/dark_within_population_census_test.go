package bap

import (
	"bufio"
	"crypto/sha256"

	"io"
	"os"
	"testing"
)

// The earlier bounded presentation fixture omits the original46378 initial
// actor enables. Read the complete, independently pinned hardware capture so
// those nine initial actors cannot silently disappear from the actual writer.
func darkWithinAVOriginalPositiveActorCensus(t *testing.T) map[StorySensorKey]bool {
	t.Helper()
	path, err := resolveRepoRelativePath(restorationFixtureSource)
	if err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	digest := sha256.New()
	scanner := bufio.NewScanner(io.TeeReader(file, digest))
	scanner.Buffer(make([]byte, 4096), 4<<20)
	positive := map[StorySensorKey]bool{}
	for scanner.Scan() {
		frame, err := parseFixtureFrame(scanner.Bytes())
		if err != nil {
			t.Fatal(err)
		}
		if frame.FrameOrder < 44000 || frame.FrameOrder > 54800 || frame.ID != int(MsgSelectedAccountResp) {
			continue
		}
		response, err := ParseSelectedAccountResponse(frame.Payload)
		if err != nil || response.RowKind != SASensorAuthUpdate {
			continue
		}
		stream, err := parseSensorInitializationRecords(response.Body)
		if err != nil {
			t.Fatal(frame.FrameOrder, err)
		}
		for _, record := range stream.Records {
			if record.Key.Key != 0x41d61614 || record.Key.Variant != 2 || record.Bits <= 2 {
				continue
			}
			if darkWithinAVActorEnabled(t, record.initialSensorRecord) {
				positive[record.Key] = true
			}
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}

	if len(positive) != 15 {
		t.Fatal("ordinary full-source positive actor census changed", len(positive))
	}
	return positive
}
