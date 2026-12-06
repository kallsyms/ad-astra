package bap

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

type roiRaidFoundryNativeLoadRow struct {
	Frame      int    `json:"frame"`
	Kind       uint32 `json:"kind"`
	Header     uint32 `json:"header"`
	BodyHex    string `json:"body_hex"`
	BodySHA256 string `json:"body_sha256"`
}

func roiRaidFoundryNativeLoadRows(t *testing.T) []roiRaidFoundryNativeLoadRow {
	return roiRaidFoundryNativeLoadRowsFromFile(t, "roi-raid-foundry-native-nest-load.json")
}

func roiRaidFoundryNativeLoadRowsFromFile(t *testing.T, name string) []roiRaidFoundryNativeLoadRow {
	t.Helper()
	raw, err := os.ReadFile("../../../progress_logs/ps4-port/" + name)
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Version int                           `json:"version"`
		Build   string                        `json:"client_build"`
		Rows    []roiRaidFoundryNativeLoadRow `json:"records"`
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.Version != 1 || fixture.Build != "orbis-56578" || len(fixture.Rows) != 11 {
		t.Fatal("unexpected native load fixture")
	}
	for _, row := range fixture.Rows {
		body, err := hex.DecodeString(row.BodyHex)
		if err != nil {
			t.Fatal(err)
		}
		digest := sha256.Sum256(body)
		if hex.EncodeToString(digest[:]) != row.BodySHA256 || row.Kind != 6 && row.Kind != 21 {
			t.Fatalf("native body provenance changed at frame %d", row.Frame)
		}
	}
	return fixture.Rows
}

func TestROIRaidFoundryNativeSparseLoadOrder(t *testing.T) {
	rows := roiRaidFoundryNativeLoadRowsFromFile(t, "roi-raid-foundry-native-nest-load-sparse.json")
	trial := roiRaidFoundryRequestTrial(t, nil)
	session := trial.sessions[1]
	for _, row := range rows {
		body, _ := hex.DecodeString(row.BodyHex)
		roiRaidFoundryRequestIngress(t, session,
			NewSelectedAccountRequest(session.serviceToken, SelectedAccountKind(row.Kind), body, row.Header))
		want := "foundry"
		if row.Frame >= 3782 {
			want = "nest" // The final Goal-idle packet follows actual target F12.
		}
		state := trial.activity.game.Snapshot().State
		if state["phase"] != want || state["completed"] == true {
			t.Fatalf("sparse native frame %d phase %v, want %s", row.Frame, state["phase"], want)
		}
	}
}

// These are the real C15/C06 bodies and their original order. Only the test's
// authenticated envelope replaces the omitted service token. In particular,
// target Ready/Started arrives before the final load acknowledgement.
func TestROIRaidFoundryNativeLoadOrderRequiresEveryBoundary(t *testing.T) {
	rows := roiRaidFoundryNativeLoadRows(t)
	for _, test := range []struct {
		name            string
		skipFrame       int
		skipPlayer      bool
		changeTransport bool
		wantNest        bool
	}{
		{name: "actual order", wantNest: true},
		{name: "missing actual Current", skipFrame: 868},
		{name: "missing native player", skipPlayer: true},
		{name: "missing final load acknowledgement", skipFrame: 881},
		{name: "unobserved transport scalar", changeTransport: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			trial := roiRaidFoundryRequestTrial(t, nil)
			session := trial.sessions[1]
			before := trial.activity.game.Snapshot().State
			for _, row := range rows {
				if row.Frame == test.skipFrame || test.skipPlayer && row.Kind == 6 {
					continue
				}
				body, _ := hex.DecodeString(row.BodyHex)
				request := NewSelectedAccountRequest(session.serviceToken, SelectedAccountKind(row.Kind), body, row.Header)
				if row.Frame == 853 || row.Frame == 861 {
					authority, ok := decodeWorldAuthority(body)
					if !ok || authority.Requested == nil || authority.Requested.Extra == nil {
						t.Fatal("native loader continuation lost its optional scalar")
					}
					want := byte(1)
					if row.Frame == 861 {
						want = 0
					}
					if *authority.Requested.Extra != want {
						t.Fatal("native loader scalar changed")
					}
					if test.changeTransport && row.Frame == 853 {
						authority.Requested.Extra = resourcePointer(byte(2))
						request = roiRaidFoundryAuthorityRequest(session, authority)
					}
				}
				roiRaidFoundryRequestIngress(t, session, request)
				state := trial.activity.game.Snapshot().State
				wantPhase := "foundry"
				if test.wantNest && row.Frame >= 881 {
					wantPhase = "nest"
				}
				if state["phase"] != wantPhase {
					t.Fatalf("frame %d phase %v, want %s", row.Frame, state["phase"], wantPhase)
				}
				if row.Frame == 853 && !test.changeTransport {
					proof := getActivityExtension[roiRaidFoundryRequest](&session.selectedCore.extensions)
					if proof == nil || proof.canceled || session.restorationWire().current.Index != -1 {
						t.Fatal("same-target native withdrawal canceled its original request")
					}
				}
			}
			after := trial.activity.game.Snapshot().State
			if !reflect.DeepEqual(before["stats"], after["stats"]) || after["completed"] == true ||
				!reflect.DeepEqual(before["foundry"], after["foundry"]) {
				t.Fatal("adjacent load changed earned combat or terminal state")
			}
			if test.wantNest && (after["sceneEpoch"] != float64(5) || after["phaseCleared"] == true) {
				t.Fatal("load granted more than the first Nest travel phase")
			}
		})
	}
}

func TestROIRaidFoundryTransportScalarsCannotCreateInitialRequest(t *testing.T) {
	for _, scalar := range []byte{0, 1, 2} {
		trial := roiRaidFoundryRequestTrial(t, nil)
		session := trial.sessions[1]
		reference := worldReference{bubbleReference: bubbleReference{
			Index: 192, Ordinal: 192, Hash: roiRaidNestEntranceHash}, Extra: resourcePointer(scalar)}
		roiRaidFoundryRequestIngress(t, session, roiRaidFoundryAuthorityRequest(session,
			worldAuthority{Requested: &reference}))
		if getActivityExtension[roiRaidFoundryRequest](&session.selectedCore.extensions) != nil ||
			trial.activity.game.Snapshot().State["phase"] != "foundry" {
			t.Fatalf("transport scalar %d fabricated initial request permission", scalar)
		}
	}
}
