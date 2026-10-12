package bap

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"math"
	"os"
	"testing"
)

func capturedLootPickup(t *testing.T) (StoryIncident, LootPickupIncident) {
	t.Helper()
	data, err := os.ReadFile("testdata/authored-loot-pickup.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Frame struct {
			Frame      int
			Connection int
			Inner      string `json:"inner_hex"`
			SHA256     string `json:"inner_sha256"`
		}
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	body, err := hex.DecodeString(fixture.Frame.Inner)
	if err != nil {
		t.Fatal(err)
	}
	hash := sha256.Sum256(body)
	if fixture.Frame.Frame != 2474 || fixture.Frame.Connection != 4 ||
		hex.EncodeToString(hash[:]) != fixture.Frame.SHA256 || len(body) != 78 {
		t.Fatal("complete owned world pickup fixture changed")
	}
	incident, err := DecodeStoryIncident(body)
	if err != nil {
		t.Fatal(err)
	}
	pickup, err := DecodeLootPickupIncident(incident)
	if err != nil {
		t.Fatal(err)
	}
	return incident, pickup
}

func TestAuthoredLootPickupCompleteCapturedLayout(t *testing.T) {
	incident, pickup := capturedLootPickup(t)
	if pickup.Header.Serial != 0x0aefecb1 || !pickup.ownedBy(0x2000000011f35ec8) ||
		pickup.Actor.UnknownReference != 9699360 || pickup.Target != 0xda728072 || pickup.MapBubble != 0 ||
		pickup.Position != [3]float32{-630.53466796875, -448.85003662109375, 70.01564025878906} ||
		pickup.Actor.Team != 0 || pickup.Actor.Unknown28 != 0x0dbf94478052274f ||
		pickup.Actor.Unknown30 != 1 || pickup.Actor.Unknown31 != 0 || pickup.Actor.Unknown38 != 0x08c6402b6aaa77c0 {
		t.Fatal("grounded cb6 fields differ from the independent native decode", pickup)
	}
	if _, err := DecodeCollectibleIncident(incident); err == nil {
		t.Fatal("loot pickup acquired collectible inventory applicability")
	}
	for _, trial := range []struct {
		name   string
		change func(*StoryIncident)
	}{
		{"collectible_event", func(x *StoryIncident) { x.Events = []uint16{1504} }},
		{"extra_event", func(x *StoryIncident) { x.Events = append(x.Events, 1504) }},
		{"arguments", func(x *StoryIncident) { x.Arguments = []uint32{1} }},
		{"truncated", func(x *StoryIncident) { x.Payload = x.Payload[:73] }},
		{"nonzero_padding", func(x *StoryIncident) { x.Payload[len(x.Payload)-1] |= 1 }},
	} {
		t.Run(trial.name, func(t *testing.T) {
			x := incident
			x.Payload = append([]byte(nil), incident.Payload...)
			x.Events = append([]uint16(nil), incident.Events...)
			trial.change(&x)
			if _, err := DecodeLootPickupIncident(x); err == nil {
				t.Fatal("unsupported pickup wire form was accepted")
			}
		})
	}
}

// Rebase only the two selected-player keys to the authenticated test account.
// Every other native field, including the unassigned raw reference, is retained.
func lootPickupRequest(t *testing.T, session *Session, pickup LootPickupIncident) SelectedAccountRequest {
	t.Helper()
	var payload SchemaBitWriter
	if err := pickup.Header.write(&payload); err != nil {
		t.Fatal(err)
	}
	actor := pickup.Actor
	payload.WriteUint(uint64(actor.UnknownReference), 25)
	payload.WriteBit(actor.Unknown08)
	payload.WriteBit(actor.Unknown09)
	payload.WriteBit(actor.Unknown0A)
	payload.WriteUint(uint64(actor.Unknown0B+1), 2)
	for _, name := range actor.NameHashes {
		payload.WriteUint(uint64(name), 32)
	}
	payload.WriteUint(actor.CharacterKey, 64)
	payload.WriteUint(uint64(actor.Team+3), 6)
	payload.WriteUint(actor.Unknown28, 64)
	payload.WriteUint(uint64(actor.Unknown30+1), 3)
	payload.WriteUint(uint64(actor.Unknown31+1), 2)
	payload.WriteUint(actor.Unknown38, 64)
	payload.WriteUint(uint64(pickup.Target), 32)
	for _, value := range pickup.Position {
		payload.WriteUint(uint64(math.Float32bits(value)), 32)
	}
	payload.WriteUint(uint64(uint32(pickup.MapBubble)^0x80000000), 32)
	body, err := (StoryIncident{Events: []uint16{2863}, Payload: payload.Bytes()}).Marshal()
	if err != nil {
		t.Fatal(err)
	}
	return NewSelectedAccountRequest(session.serviceToken, SAIncident, body, 0)
}

func admittedLootPickupContext(t *testing.T) (*activityInstance, *Session, *Session, LootPickupIncident) {
	t.Helper()
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	main.outbound = make(chan outboundBatch, 8)
	startTriggerAdmissionWriter(t, main)
	if _, err := main.resourceActivity.selectActivity(lastArraySelection); err != nil {
		t.Fatal(err)
	}
	if err := main.selectMissionInstance(t.Context(), true, 1, lastArraySelection); err != nil {
		t.Fatal(err)
	}
	activity := main.missionInstance()
	primary, _ := admitTriggerReporter(t, main, "pickup-primary", 1234)
	runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	peerOwner, _ := admitTriggerReporter(t, main, "pickup-earlier-world-owner", 122)
	var world *Session
	for _, packet := range triggerAdmissionFixture(t) {
		if packet.Kind == SAJoinRequest {
			world, _ = admitTriggerReporter(t, main, "pickup-current-world", 124)
			peerOwner = world
			continue
		}
		session := primary
		if packet.Connection == 4 {
			session = world
		}
		runTriggerAdmissionRequest(t, session, triggerAdmissionRequest(t, packet, session, peerOwner))
	}
	state := activity.game.Snapshot().State
	lootKey := StorySensorKey{lastArrayMission, 35, 6}
	loot, found := primary.selectedCore.MissionAuthority[lootKey].(LootSensorState)
	if world == nil || world.activity != activity || activity.sockets[1] != world || world.restorationSocket != 2 ||
		state["scene"] != "skywatch" || state["phase"] != "recover_ghosts" || !found || !loot.Enabled {
		t.Fatal("real C03/Current/Ready/arrival order did not enable the primary loot controller", state)
	}
	if _, exists := world.selectedCore.MissionAuthority[lootKey]; exists {
		t.Fatal("world reporter acquired primary loot authority")
	}
	_, pickup := capturedLootPickup(t)
	pickup.Header.Subject.Key = world.selectedCore.Join.Identity.CharacterKey
	pickup.Actor.CharacterKey = pickup.Header.Subject.Key
	return activity, primary, world, pickup
}

func TestAuthoredLootPickupThroughAuthenticatedAdmission(t *testing.T) {
	activity, _, world, pickup := admittedLootPickupContext(t)
	request := lootPickupRequest(t, world, pickup)
	runTriggerAdmissionRequest(t, world, request)
	snapshot := activity.game.Snapshot()
	if snapshot.State["recoveredGhosts"] != float64(1) || snapshot.State["phase"] != "recover_ghosts" {
		t.Fatal("captured source-owned pickup did not recover exactly one Ghost", snapshot.State)
	}
	runTriggerAdmissionRequest(t, world, request)
	if current := activity.game.Snapshot(); current.Revision != snapshot.Revision || current.State["recoveredGhosts"] != float64(1) {
		t.Fatal("duplicate pickup changed durable progress", current.State)
	}
}

func TestAuthoredLootPickupRejectsForeignAndUnsettledContexts(t *testing.T) {
	for _, trial := range []struct {
		name   string
		change func(*activityInstance, *Session, *Session, *LootPickupIncident)
	}{
		{"wrong_subject", func(_ *activityInstance, _, _ *Session, x *LootPickupIncident) {
			x.Header.Subject.Key++
			x.Actor.CharacterKey++
		}},
		{"wrong_target", func(_ *activityInstance, _, _ *Session, x *LootPickupIncident) { x.Target++ }},
		{"wrong_map", func(_ *activityInstance, _, _ *Session, x *LootPickupIncident) { x.MapBubble++ }},
		{"zero_serial", func(_ *activityInstance, _, _ *Session, x *LootPickupIncident) { x.Header.Serial = 0 }},
		{"foreign_world_socket", func(a *activityInstance, _, _ *Session, _ *LootPickupIncident) { a.sockets[1] = nil }},
		{"world_not_owned", func(_ *activityInstance, _, w *Session, _ *LootPickupIncident) { w.selectedCoreOwned = false }},
		{"world_not_published", func(_ *activityInstance, _, w *Session, _ *LootPickupIncident) { w.selectedCore.Published = false }},
		{"world_pending_write", func(_ *activityInstance, _, w *Session, _ *LootPickupIncident) {
			w.selectedCore.MissionPublishing = true
		}},
		{"world_loading", func(_ *activityInstance, _, w *Session, _ *LootPickupIncident) { w.selectedCore.Load.GoalPhase = 2 }},
		{"foreign_selection", func(_ *activityInstance, _, w *Session, _ *LootPickupIncident) {
			w.selectedCore.Selection = ishtarCollectiveSelection
		}},
		{"foreign_account", func(_ *activityInstance, _, w *Session, _ *LootPickupIncident) {
			w.selectedCore.Join.Identity.AccountKey++
		}},
		{"primary_not_published", func(_ *activityInstance, p, _ *Session, _ *LootPickupIncident) { p.selectedCore.Published = false }},
		{"primary_pending_write", func(_ *activityInstance, p, _ *Session, _ *LootPickupIncident) {
			p.selectedCore.MissionPublishing = true
		}},
		{"primary_loading", func(_ *activityInstance, p, _ *Session, _ *LootPickupIncident) { p.selectedCore.Load.GoalPhase = 2 }},
		{"different_current", func(_ *activityInstance, p, _ *Session, _ *LootPickupIncident) {
			p.restorationWire().current.Index = 64
		}},
		{"player_not_ready", func(_ *activityInstance, p, _ *Session, _ *LootPickupIncident) {
			delete(p.selectedCore.Senses, p.selectedCore.primaryPlayerSensorKey())
		}},
		{"not_playing", func(_ *activityInstance, p, _ *Session, _ *LootPickupIncident) {
			p.selectedCore.MissionAuthority[p.selectedCore.lifetimeSensorKey()] = initialActivityLifetimeState(ActivityLifetimeReady)
		}},
		{"disabled_controller", func(_ *activityInstance, p, _ *Session, _ *LootPickupIncident) {
			p.selectedCore.MissionAuthority[StorySensorKey{lastArrayMission, 35, 6}] = LootSensorState{}
		}},
	} {
		t.Run(trial.name, func(t *testing.T) {
			activity, primary, world, pickup := admittedLootPickupContext(t)
			trial.change(activity, primary, world, &pickup)
			scenes, err := lastArraySpec().resolve()
			if err != nil {
				t.Fatal(err)
			}
			if err := activity.authoredStrikeInput(t.Context(), world, lootPickupRequest(t, world, pickup), scenes); err != nil {
				t.Fatal(err)
			}
			if activity.game.Snapshot().State["recoveredGhosts"] != float64(0) {
				t.Fatal("foreign or unsettled pickup granted recovery")
			}
		})
	}
}

func TestAuthoredLootPickupRejectedOccurrenceCannotBorrowLaterPublication(t *testing.T) {
	for _, pending := range []bool{false, true} {
		name := "disabled"
		if pending {
			name = "uncommitted_write"
		}
		t.Run(name, func(t *testing.T) {
			activity, primary, world, pickup := admittedLootPickupContext(t)
			key := StorySensorKey{lastArrayMission, 35, 6}
			original := primary.selectedCore.MissionAuthority[key]
			if pending {
				primary.selectedCore.MissionPublishing = true
			} else {
				primary.selectedCore.MissionAuthority[key] = LootSensorState{}
			}
			scenes, err := lastArraySpec().resolve()
			if err != nil {
				t.Fatal(err)
			}
			request := lootPickupRequest(t, world, pickup)
			if err := activity.authoredStrikeInput(t.Context(), world, request, scenes); err != nil {
				t.Fatal(err)
			}
			rejected := activity.game.Snapshot()
			if rejected.State["recoveredGhosts"] != float64(0) {
				t.Fatal("unpublished occurrence acquired eligibility")
			}
			primary.selectedCore.MissionPublishing = false
			primary.selectedCore.MissionAuthority[key] = original
			runTriggerAdmissionRequest(t, world, request)
			if state := activity.game.Snapshot(); state.Revision != rejected.Revision || state.State["recoveredGhosts"] != float64(0) {
				t.Fatal("rejected serial acquired a later publication", state.State)
			}
		})
	}
}
