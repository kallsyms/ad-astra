package bap

import (
	"fmt"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Turrets, crossing, Meksis and enabled rig are disclosed trusted prefixes.
// Acquisition below uses the actual native F4 committed-parent translator;
// installation uses native C12 normalization and the production input adapter.
func roiRaidSiegeSocketFixture(t *testing.T, socket int, received time.Time) (*activityInstance, *Session, roiRaidPhaseContract) {
	t.Helper()
	activity, session, phase := roiRaidSiegeCarryFixture(t)
	session.resourceJoinGeneration = 1
	for index, kind := range []string{"roi.actor.spawned", "roi.actor.terminal"} {
		if err := activity.game.Dispatch(t.Context(), game.Event{
			ID: fmt.Sprintf("socket-prefix/meksis/%d", index), Type: kind,
			Data: map[string]any{"epoch": 1, "source": "socket-prefix/meksis", "generation": 1,
				"sequence": index + 1, "atUnixMilli": time.Now().UnixMilli(), "actor": "socket-prefix/meksis",
				"actorGeneration": 1, "kind": "meksis", "nativeTerminal": true},
		}); err != nil {
			t.Fatal(err)
		}
	}
	if err := activity.game.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	session.selectedCore.MissionAuthority[StorySensorKey{roiRaidSiegeRegistry, 4, 0}] = ObjectInitialState{Enabled: true, Generation: 4}
	part := roiRaidSiegeParts[socket]
	key := StorySensorKey{roiRaidSiegeRegistry, 4, part.Index}
	session.selectedCore.MissionAuthority[key] = ObjectInitialState{Enabled: true, Generation: 8,
		Arguments: []ObjectInitialArgument{{ReportBoundEntity: true}}}
	record := StorySenseRecord{Sensor: key, State: 8, Sequence: 10, Enabled: true,
		Values: []StoryValue{{Schema: 0x80800478, BoundEntity: &ObjectBoundEntitySenseState{
			HasParent: true, ParentCharacterKey: session.selectedCore.Join.Identity.CharacterKey}}}}
	roiRaidSiegePartPacket(t, activity, session, phase, record, received, true)
	return activity, session, phase
}

func roiRaidSocketRequest(t *testing.T, session *Session, nativeEvents []uint16, serial uint32, character uint64) SelectedAccountRequest {
	t.Helper()
	payload := roiRaidNamedPlayerFixture(t)
	writeMSBUintBits(payload, 0, 32, uint64(serial))
	writeMSBUintBits(payload, 35, 64, character)
	writeMSBUintBits(payload, 99, 64, character)
	body, err := (StoryIncident{Events: nativeEvents, Payload: payload}).Marshal()
	if err != nil {
		t.Fatal(err)
	}
	canonical, err := fromOrbisIncident.translate(body)
	if err != nil {
		t.Fatal(err)
	}
	return NewSelectedAccountRequest(session.serviceToken, SAIncident, canonical, 0)
}

func TestROIRaidSiegeActualSocketConsumesOnlyCurrentMatchingHeldPart(t *testing.T) {
	for socket, native := range [...]uint16{ROIRaidNativeSocketA, ROIRaidNativeSocketB, ROIRaidNativeSocketC} {
		t.Run(fmt.Sprintf("socket-%d", socket), func(t *testing.T) {
			activity, session, phase := roiRaidSiegeSocketFixture(t, socket, time.Now())
			request := roiRaidSocketRequest(t, session, []uint16{native, ROIRaidNativeSocketUsed}, 71, session.selectedCore.Join.Identity.CharacterKey)
			roiRaidDispatchInput(t, activity, session, request)
			roiRaidDispatchInput(t, activity, session, request)
			state := activity.game.Snapshot().State
			installed := state["siege"].(map[string]any)["installed"].([]any)
			identity := roiRaidSiegePartIdentity(roiRaidSiegeParts[socket])
			item := state["pickups"].(map[string]any)["id:"+identity].(map[string]any)
			owner := roiRaidObservedPlayer(t, activity, session)
			if installed[socket] != true || item["consumed"] != true || item["owner"] != nil || owner["held"] != nil {
				t.Fatal("accepted socket failed to consume exactly its carried source part", installed, item, owner)
			}
			for index, value := range installed {
				if index != socket && value != false {
					t.Fatal("one named action installed another socket")
				}
			}
			// Native consumption can retire this same bound object afterwards.
			// A consumed part is no longer the part-lost failure case.
			record := StorySenseRecord{Sensor: StorySensorKey{roiRaidSiegeRegistry, 4, roiRaidSiegeParts[socket].Index},
				State: 8, Sequence: 11, Values: []StoryValue{{Schema: 0x80800478, BoundEntity: &ObjectBoundEntitySenseState{}}}}
			roiRaidSiegePartPacket(t, activity, session, phase, record, time.Now(), true)
			state = activity.game.Snapshot().State
			if state["interrupted"] == true || state["completed"] == true || state["phaseCleared"] == true {
				t.Fatal("consumed part retirement became a loss or raid completion", state)
			}
		})
	}
}

func TestROIRaidSiegeSocketRejectsForeignStaleAmbiguousAndExpiredInputs(t *testing.T) {
	for _, test := range []struct {
		name   string
		events []uint16
		mutate func(*activityInstance, *Session, *SelectedAccountRequest)
	}{
		{"common-only", []uint16{ROIRaidNativeSocketUsed}, nil},
		{"wrong-socket", []uint16{ROIRaidNativeSocketB}, nil},
		{"ambiguous-sockets", []uint16{ROIRaidNativeSocketA, ROIRaidNativeSocketB}, nil},
		{"duplicate-action", []uint16{ROIRaidNativeSocketA, ROIRaidNativeSocketA}, nil},
		{"zero-serial", []uint16{ROIRaidNativeSocketA}, func(_ *activityInstance, _ *Session, request *SelectedAccountRequest) {
			incident, _ := DecodeStoryIncident(request.Body)
			writeMSBUintBits(incident.Payload, 0, 32, 0)
			request.Body, _ = incident.Marshal()
		}},
		{"foreign-player", []uint16{ROIRaidNativeSocketA}, func(_ *activityInstance, session *Session, request *SelectedAccountRequest) {
			*request = roiRaidSocketRequest(t, session, []uint16{ROIRaidNativeSocketA}, 71, 9)
		}},
		{"unpublished-rig", []uint16{ROIRaidNativeSocketA}, func(_ *activityInstance, session *Session, _ *SelectedAccountRequest) {
			delete(session.selectedCore.MissionAuthority, StorySensorKey{roiRaidSiegeRegistry, 4, 0})
		}},
		{"disabled-rig", []uint16{ROIRaidNativeSocketA}, func(_ *activityInstance, session *Session, _ *SelectedAccountRequest) {
			session.selectedCore.MissionAuthority[StorySensorKey{roiRaidSiegeRegistry, 4, 0}] = ObjectInitialState{Generation: 4}
		}},
		{"new-part-generation", []uint16{ROIRaidNativeSocketA}, func(_ *activityInstance, session *Session, _ *SelectedAccountRequest) {
			session.selectedCore.MissionAuthority[StorySensorKey{roiRaidSiegeRegistry, 4, 36}] = ObjectInitialState{Enabled: true, Generation: 9,
				Arguments: []ObjectInitialArgument{{ReportBoundEntity: true}}}
		}},
		{"cold-player", []uint16{ROIRaidNativeSocketA}, func(_ *activityInstance, session *Session, _ *SelectedAccountRequest) {
			session.selectedCore.Senses[session.selectedCore.primaryPlayerSensorKey()].PlayerState.Core.Unknown09 = false
		}},
		{"retired-transport", []uint16{ROIRaidNativeSocketA}, func(_ *activityInstance, session *Session, _ *SelectedAccountRequest) {
			session.closed.Store(true)
		}},
		{"wrong-token", []uint16{ROIRaidNativeSocketA}, func(_ *activityInstance, _ *Session, request *SelectedAccountRequest) {
			request.ServiceToken[7] ^= 1
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			activity, session, _ := roiRaidSiegeSocketFixture(t, 0, time.Now())
			request := roiRaidSocketRequest(t, session, test.events, 71, session.selectedCore.Join.Identity.CharacterKey)
			if test.mutate != nil {
				test.mutate(activity, session, &request)
			}
			// The adapter's actual input gate rejects before its final writer.
			if err := activity.roiRaidInput(t.Context(), session, request); err != nil {
				t.Fatal(err)
			}
			state := activity.game.Snapshot().State
			if state["siege"].(map[string]any)["installed"].([]any)[0] != false {
				t.Fatal("invalid native socket report installed the part")
			}
		})
	}
	t.Run("expired-carry", func(t *testing.T) {
		activity, session, _ := roiRaidSiegeSocketFixture(t, 0, time.Now().Add(-20*time.Second))
		request := roiRaidSocketRequest(t, session, []uint16{ROIRaidNativeSocketA}, 71, session.selectedCore.Join.Identity.CharacterKey)
		if err := activity.roiRaidInput(t.Context(), session, request); err != nil {
			t.Fatal(err)
		}
		if activity.game.Snapshot().State["siege"].(map[string]any)["installed"].([]any)[0] != false {
			t.Fatal("expired original native carry bound installed a part")
		}
	})
}
