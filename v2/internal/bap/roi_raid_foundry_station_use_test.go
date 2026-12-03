package bap

import (
	"fmt"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func roiRaidFoundryUseFixture(t *testing.T) (*activityInstance, *Session) {
	t.Helper()
	activity, session := roiRaidInputFixture(t, "foundry")
	roiRaidAdmitPlayerFixture(activity, session)
	session.resourceJoinGeneration = 1
	_, phase, _ := roiRaidPhase("foundry")
	request := NewSelectedAccountRequest(session.serviceToken, SAKind06, nil, 0)
	if err := activity.roiRaidPlayerInput(t.Context(), session, request, activity.game.Snapshot().State, phase); err != nil {
		t.Fatal(err)
	}
	if err := activity.game.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	return activity, session
}

func TestROIRaidFoundryActualNamedUseRetainsCurrentTupleAndNativeZeroSerial(t *testing.T) {
	for _, serial := range []uint32{0, 71} {
		t.Run(fmt.Sprint(serial), func(t *testing.T) {
			activity, session := roiRaidFoundryUseFixture(t)
			request := roiRaidSocketRequest(t, session, []uint16{ROIRaidNativeStationUsed}, serial, session.selectedCore.Join.Identity.CharacterKey)
			roiRaidDispatchInput(t, activity, session, request)
			uses := activity.game.Snapshot().State["foundry"].(map[string]any)["nativeStationUses"].(map[string]any)
			key := fmt.Sprintf("id:%x/%016x/%08x", session.selectedCore.combatAdmissionIdentity, session.resourceJoinGeneration, serial)
			use, exists := uses[key].(map[string]any)
			person := roiRaidObservedPlayer(t, activity, session)
			if !exists || len(uses) != 1 || use["serial"] != float64(serial) || use["life"] != person["life"] ||
				use["admission"] != person["admission"] || use["participant"] != person["participant"] ||
				use["nativeSource"] != person["nativeSource"] || use["status"] != "pending" ||
				use["deadline"].(float64)-use["atUnixMilli"].(float64) != 1200 {
				t.Fatal("accepted native use lost its exact source/life or bounded receipt", uses)
			}
			before := use["deadline"]
			roiRaidDispatchInput(t, activity, session, request)
			uses = activity.game.Snapshot().State["foundry"].(map[string]any)["nativeStationUses"].(map[string]any)
			if len(uses) != 1 || uses[key].(map[string]any)["deadline"] != before {
				t.Fatal("duplicate native serial renewed a pending interaction")
			}
			if person["voltage"] != nil {
				t.Fatal("accepted-use receipt manufactured collected voltage")
			}
			for _, charge := range activity.game.Snapshot().State["foundry"].(map[string]any)["stations"].([]any) {
				if charge != float64(0) {
					t.Fatal("unattributed station event charged a spinner")
				}
			}
		})
	}
}

func TestROIRaidFoundryNamedUseRejectsForeignAndRetiredScope(t *testing.T) {
	for _, test := range []struct {
		name   string
		mutate func(*activityInstance, *Session, *SelectedAccountRequest)
	}{
		{"foreign-player", func(_ *activityInstance, session *Session, request *SelectedAccountRequest) {
			*request = roiRaidSocketRequest(t, session, []uint16{ROIRaidNativeStationUsed}, 7, 9)
		}},
		{"wrong-event", func(_ *activityInstance, session *Session, request *SelectedAccountRequest) {
			*request = roiRaidSocketRequest(t, session, []uint16{ROIRaidNativeSocketUsed}, 7, session.selectedCore.Join.Identity.CharacterKey)
		}},
		{"mismatched-subject", func(_ *activityInstance, _ *Session, request *SelectedAccountRequest) {
			incident, _ := DecodeStoryIncident(request.Body)
			writeMSBUintBits(incident.Payload, 35, 64, 9)
			request.Body, _ = incident.Marshal()
		}},
		{"missing-join", func(_ *activityInstance, session *Session, _ *SelectedAccountRequest) {
			session.resourceJoinGeneration = 0
		}},
		{"wrong-token", func(_ *activityInstance, _ *Session, request *SelectedAccountRequest) { request.ServiceToken[7] ^= 1 }},
		{"retired-core", func(_ *activityInstance, session *Session, _ *SelectedAccountRequest) {
			session.selectedCoreOwned = false
		}},
		{"wrong-load", func(_ *activityInstance, session *Session, _ *SelectedAccountRequest) {
			session.towerBubble.sensorEpoch++
		}},
		{"dead-life", func(activity *activityInstance, _ *Session, _ *SelectedAccountRequest) {
			activity.checkpointLife.dead = true
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			activity, session := roiRaidFoundryUseFixture(t)
			request := roiRaidSocketRequest(t, session, []uint16{ROIRaidNativeStationUsed}, 7, session.selectedCore.Join.Identity.CharacterKey)
			test.mutate(activity, session, &request)
			if err := activity.roiRaidInput(t.Context(), session, request); err != nil {
				t.Fatal(err)
			}
			uses, _ := activity.game.Snapshot().State["foundry"].(map[string]any)["nativeStationUses"].(map[string]any)
			if len(uses) != 0 {
				t.Fatal("foreign or retired source recorded a station use")
			}
		})
	}
}
