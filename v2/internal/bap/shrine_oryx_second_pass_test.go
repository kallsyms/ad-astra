package bap

import (
	"encoding/hex"
	"encoding/json"
	"testing"
	"testing/synctest"
)

func shrineOryxSecondPassEnding(t *testing.T, trial *shrineOryxAVTrial, boundary string, musicMarker uint8, destroy, finished bool) {
	t.Helper()
	session := trial.sessions[1]
	rows, err := session.destinationCoreSensorSnapshot(NewSelectedAccountRequest(session.serviceToken, SAActivityClientRequestRefresh, nil, 0))
	if err != nil {
		t.Fatal(err)
	}
	if err := session.writeMessages(selectedAccountResponseBatch(rows)); err != nil {
		t.Fatal(err)
	}
	want := map[int]uint8{1: musicMarker, 2: SequenceStoppedMarker, 13: SequenceStoppedMarker, 14: SequenceStoppedMarker}
	if destroy {
		want[13] = 0
	}
	if finished {
		want[2], want[14] = 0, 0
	}
	seen := map[int]bool{}
	var records []map[string]any
	for _, row := range rows {
		if row.RowKind != SASensorAuthUpdate {
			continue
		}
		stream, err := parseSensorInitializationRecords(row.Body)
		if err != nil {
			t.Fatal(err)
		}
		for _, record := range stream.Records {
			if record.Key.Key != shrineOryxHelper || record.Key.Variant != 5 {
				continue
			}
			marker, relevant := want[record.Key.Index]
			if !relevant {
				continue
			}
			state, err := decodeRetailPresentationSequence(record.initialSensorRecord)
			if err != nil {
				t.Fatal(err)
			}
			seen[record.Key.Index] = true
			records = append(records, map[string]any{"index": record.Key.Index, "state": state, "bits": record.Bits, "record_hex": hex.EncodeToString(record.Data)})
			if state.Marker != marker {
				t.Errorf("%s: controller %d belongs to a different ending boundary: got %d, want %d", boundary, record.Key.Index, state.Marker, marker)
			}
		}
	}
	if len(seen) != len(want) {
		t.Fatal("successful selected refresh omitted ending authorities", boundary, seen)
	}
	state := trial.activity.game.Snapshot().State
	encoded, err := json.Marshal(map[string]any{"boundary": boundary, "phase": state["phase"], "completed": state["completed"], "records": records})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("D1_SHRINE_ENDING_JSON=%s", encoded)
}

func TestShrineOryxSecondPassBossAndMachineOwnDistinctEndingBoundaries(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		// The existing prelude explicitly admits typed travel/chamber premises.
		// The boundary under review uses native Sardok feedback and immutable
		// original core birth/terminal/removal bytes through ordinary ingress.
		trial := shrineOryxAVGhost(t, 0x2000000011f35ec8)
		shrineOryxSecondPassEnding(t, trial, "Ghost prompt", 0, false, false)
		trial.send(t, "strike.interaction", map[string]any{"name": "ghost"})
		requests := shrineOryxRecordedCoreRequests(t, trial.sessions[1])
		trial.native(t, requests["birth"])
		trial.killNative(t, "sardok", 900)
		if trial.activity.game.Snapshot().State["phase"] != "destroy-shrine" || trial.activity.game.Snapshot().State["completed"] == true {
			t.Fatal("Sardok death completed the distinct machine objective")
		}
		shrineOryxSecondPassEnding(t, trial, "Sardok death", SequenceStoppedMarker, true, false)
		trial.native(t, requests["terminal"])
		if trial.activity.game.Snapshot().State["completed"] == true {
			t.Fatal("bare terminal completed without newer core removal")
		}
		shrineOryxSecondPassEnding(t, trial, "core terminal before removal", SequenceStoppedMarker, true, false)
		trial.native(t, requests["removal"])
		if trial.activity.game.Snapshot().State["completed"] != true || len(trial.activity.game.Snapshot().Pending) != 0 {
			t.Fatal("original core terminal/removal did not settle completion")
		}
		shrineOryxSecondPassEnding(t, trial, "newer core removal", SequenceStoppedMarker, true, true)
	})
}
