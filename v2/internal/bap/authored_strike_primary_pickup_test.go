package bap

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func capturedPrimaryLootPickup(t *testing.T) (StoryIncident, LootPickupIncident) {
	t.Helper()
	blob, err := os.ReadFile("testdata/worlds-grave-key-callback.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Frame      int
		Connection int
		Inner      string `json:"inner_hex"`
		SHA256     string `json:"inner_sha256"`
	}
	if err := json.Unmarshal(blob, &fixture); err != nil {
		t.Fatal(err)
	}
	body, err := hex.DecodeString(fixture.Inner)
	if err != nil {
		t.Fatal(err)
	}
	hash := sha256.Sum256(body)
	if fixture.Frame != 1937 || fixture.Connection != 1 || len(body) != 78 ||
		fixture.SHA256 != "2b17a6b9a7734238c825e8c05af2566d66f875a8996976241a92b668b8b2a7a5" ||
		hex.EncodeToString(hash[:]) != fixture.SHA256 {
		t.Fatal("complete private primary callback fixture changed")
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

func TestAuthoredPrimaryLootPickupCompleteCapturedLayout(t *testing.T) {
	incident, pickup := capturedPrimaryLootPickup(t)
	if pickup.Header.Serial != 0x193eacea || !pickup.ownedBy(0x2000000011f35ec8) ||
		pickup.Target != worldsGraveKeyToken || pickup.MapBubble != 5 || pickup.Actor.UnknownReference != 9699376 ||
		pickup.Position != [3]float32{-4.206500053405762, -83.57715606689453, -57.81888198852539} {
		t.Fatal("private cb6 fields differ from the independent native decode", pickup)
	}
	if _, err := DecodeCollectibleIncident(incident); err == nil {
		t.Fatal("private callback acquired collectible inventory applicability")
	}
}

// Exercise the ordinary C03, first heartbeat and both normal scene admissions.
// No socket, core, authority, lifetime or readiness field is populated by hand.
// Only the captured report's two selected-player keys are rebased to the lease.
func primaryLootPickupContext(t *testing.T) (*activityInstance, *Session, LootPickupIncident) {
	t.Helper()
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	main.outbound = make(chan outboundBatch, 8)
	startTriggerAdmissionWriter(t, main)
	if _, err := main.resourceActivity.selectActivity(worldsGraveSelection); err != nil {
		t.Fatal(err)
	}
	if err := main.selectMissionInstance(t.Context(), true, 1, worldsGraveSelection); err != nil {
		t.Fatal(err)
	}
	activity := main.missionInstance()
	primary, join := admitTriggerReporter(t, main, "private-pickup-primary", 1234)
	runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	core := primary.selectedCore
	if core.Catalog != "worlds-grave" || core.Role != SelectedAccountPrimaryStream ||
		activity.sockets[0] != primary || primary.activity != activity || primary.restorationSocket != 1 || core.Story.Started {
		t.Fatal("ordinary authenticated C03/heartbeat did not construct the cold primary")
	}
	current := func(index int32, hash uint32) {
		t.Helper()
		var writer SchemaBitWriter
		writer.WriteBit(true)
		writeWorldDelta(&writer, worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{
			Ordinal: index, Index: index, Hash: hash, Kind: 0, Mode: 0}}})
		runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SAClientAuthoritativeDataUpdate, writer.Bytes(), 0))
	}
	current(8, EmptyDefinitionHash)
	player := core.primaryPlayerSensorKey()
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, player, 1, 1, true, false))
	if core.Story.Started || activity.game.Snapshot().State["phase"] != "loading" {
		t.Fatal("normal Archer Ready-only prematurely started the mission")
	}
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, player, 1, 2, true, true))
	if !core.Story.Started || activity.game.Snapshot().State["scene"] != "route-1" {
		t.Fatal("normal Archer Started did not admit its actual scene")
	}
	var requested SchemaBitWriter
	requested.WriteBit(true)
	writeWorldDelta(&requested, worldAuthority{Requested: &worldReference{bubbleReference: bubbleReference{
		Ordinal: 40, Index: 40, Hash: 0x048a1dad, Kind: 0, Mode: 0}}, State: resourcePointer(int8(2))})
	runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SAClientAuthoritativeDataUpdate, requested.Bytes(), 0))
	var arrived SchemaBitWriter
	arrived.WriteBit(true)
	writeWorldDelta(&arrived, worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{
		Ordinal: 40, Index: 40, Hash: 0x048a1dad, Kind: 0, Mode: 0}}, Requested: &worldReference{bubbleReference: bubbleReference{
		Ordinal: -1, Index: -1, Hash: EmptyDefinitionHash, Kind: 0, Mode: 0}}, State: resourcePointer(int8(0))})
	runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SAClientAuthoritativeDataUpdate, arrived.Bytes(), 0))
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(), 5, 3, true, false))
	if activity.game.Snapshot().State["scene"] == "circle" {
		t.Fatal("Circle Ready-only acquired Started eligibility")
	}
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(), 5, 4, true, true))
	state := activity.game.Snapshot().State
	loot, found := core.MissionAuthority[StorySensorKey{worldsGraveMission, 35, 9}].(LootSensorState)
	life, playing := core.MissionAuthority[core.lifetimeSensorKey()].(ActivityLifetimeState)
	if state["scene"] != "circle" || state["phase"] != "kranox" || !found || !loot.Enabled ||
		!core.Published || !core.ClientSceneInitialized || !playing || life.Phase != ActivityLifetimePlaying {
		t.Fatal("actual private Current40/Ready5/Started did not commit the key controller", state)
	}
	_, pickup := capturedPrimaryLootPickup(t)
	pickup.Header.Subject.Key = core.Join.Identity.CharacterKey
	pickup.Actor.CharacterKey = pickup.Header.Subject.Key
	return activity, primary, pickup
}

func TestAuthoredPrimaryLootPickupThroughAuthenticatedAdmission(t *testing.T) {
	activity, primary, pickup := primaryLootPickupContext(t)
	request := lootPickupRequest(t, primary, pickup)
	runTriggerAdmissionRequest(t, primary, request)
	snapshot := activity.game.Snapshot()
	if snapshot.State["keyReported"] != true || snapshot.State["keyEarned"] != false || snapshot.State["phase"] != "kranox" {
		t.Fatal("actual primary callback did not record only the separate key report", snapshot.State)
	}
	runTriggerAdmissionRequest(t, primary, request)
	if current := activity.game.Snapshot(); current.Revision != snapshot.Revision {
		t.Fatal("duplicate private callback changed durable progress", current.State)
	}
}

func TestAuthoredPrimaryLootPickupRejectsForeignAndUnsettledContexts(t *testing.T) {
	for _, trial := range []struct {
		name   string
		change func(*activityInstance, *Session, *LootPickupIncident)
	}{
		{"wrong_subject", func(_ *activityInstance, _ *Session, p *LootPickupIncident) {
			p.Header.Subject.Key++
			p.Actor.CharacterKey++
		}},
		{"wrong_actor", func(_ *activityInstance, _ *Session, p *LootPickupIncident) { p.Actor.CharacterKey++ }},
		{"wrong_target", func(_ *activityInstance, _ *Session, p *LootPickupIncident) { p.Target++ }},
		{"wrong_map", func(_ *activityInstance, _ *Session, p *LootPickupIncident) { p.MapBubble++ }},
		{"zero_serial", func(_ *activityInstance, _ *Session, p *LootPickupIncident) { p.Header.Serial = 0 }},
		{"foreign_socket", func(a *activityInstance, _ *Session, _ *LootPickupIncident) { a.sockets[0] = nil }},
		{"not_owned", func(_ *activityInstance, s *Session, _ *LootPickupIncident) { s.selectedCoreOwned = false }},
		{"closed", func(_ *activityInstance, s *Session, _ *LootPickupIncident) { s.closed.Store(true) }},
		{"foreign_selection", func(_ *activityInstance, s *Session, _ *LootPickupIncident) {
			s.selectedCore.Selection = fistOfCrotaSelection
		}},
		{"foreign_catalog", func(_ *activityInstance, s *Session, _ *LootPickupIncident) { s.selectedCore.Catalog = "fist-of-crota" }},
		{"unpublished", func(_ *activityInstance, s *Session, _ *LootPickupIncident) { s.selectedCore.Published = false }},
		{"withdrawn", func(_ *activityInstance, s *Session, _ *LootPickupIncident) { s.selectedCore.PeerWithdrawn = true }},
		{"pending_write", func(_ *activityInstance, s *Session, _ *LootPickupIncident) { s.selectedCore.MissionPublishing = true }},
		{"loading", func(_ *activityInstance, s *Session, _ *LootPickupIncident) { s.selectedCore.Load.GoalPhase = 2 }},
		{"different_current", func(_ *activityInstance, s *Session, _ *LootPickupIncident) { s.restorationWire().current.Index = 8 }},
		{"missing_player", func(_ *activityInstance, s *Session, _ *LootPickupIncident) {
			delete(s.selectedCore.Senses, s.selectedCore.primaryPlayerSensorKey())
		}},
		{"not_ready", func(_ *activityInstance, s *Session, _ *LootPickupIncident) {
			s.selectedCore.Senses[s.selectedCore.primaryPlayerSensorKey()].PlayerState.Core.Unknown08 = false
		}},
		{"not_started", func(_ *activityInstance, s *Session, _ *LootPickupIncident) {
			s.selectedCore.Senses[s.selectedCore.primaryPlayerSensorKey()].PlayerState.Core.Unknown09 = false
		}},
		{"wrong_player_ordinal", func(_ *activityInstance, s *Session, _ *LootPickupIncident) {
			s.selectedCore.Senses[s.selectedCore.primaryPlayerSensorKey()].PlayerState.Core.ContentOrdinal = 1
		}},
		{"not_playing", func(_ *activityInstance, s *Session, _ *LootPickupIncident) {
			s.selectedCore.MissionAuthority[s.selectedCore.lifetimeSensorKey()] = initialActivityLifetimeState(ActivityLifetimeReady)
		}},
		{"disabled", func(_ *activityInstance, s *Session, _ *LootPickupIncident) {
			s.selectedCore.MissionAuthority[StorySensorKey{worldsGraveMission, 35, 9}] = LootSensorState{}
		}},
	} {
		t.Run(trial.name, func(t *testing.T) {
			activity, primary, pickup := primaryLootPickupContext(t)
			trial.change(activity, primary, &pickup)
			scenes, err := worldsGraveSpec().resolve()
			if err != nil {
				t.Fatal(err)
			}
			if err := activity.authoredStrikeInput(t.Context(), primary, lootPickupRequest(t, primary, pickup), scenes); err != nil {
				t.Fatal(err)
			}
			if activity.game.Snapshot().State["keyReported"] != false || activity.game.Snapshot().State["keyEarned"] != false {
				t.Fatal("foreign or unsettled primary callback acquired key progress")
			}
		})
	}
}

func TestAuthoredPrimaryLootPickupRejectedSerialCannotBorrowReentry(t *testing.T) {
	for _, pending := range []bool{false, true} {
		name := "disabled"
		if pending {
			name = "uncommitted_write"
		}
		t.Run(name, func(t *testing.T) {
			activity, primary, pickup := primaryLootPickupContext(t)
			key := StorySensorKey{worldsGraveMission, 35, 9}
			original := primary.selectedCore.MissionAuthority[key]
			if pending {
				primary.selectedCore.MissionPublishing = true
			} else {
				primary.selectedCore.MissionAuthority[key] = LootSensorState{}
			}
			request := lootPickupRequest(t, primary, pickup)
			runTriggerAdmissionRequest(t, primary, request)
			if activity.game.Snapshot().State["keyReported"] != false {
				t.Fatal("uncommitted occurrence acquired eligibility")
			}
			primary.selectedCore.MissionPublishing = false
			primary.selectedCore.MissionAuthority[key] = original
			if err := activity.activityAdapter().Resume(t.Context(), activity, "primary-pickup-reentry"); err != nil {
				t.Fatal(err)
			}
			join := NewSelectedAccountRequest(primary.serviceToken, SAJoinRequest, nil, 0)
			runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, primary.selectedCore.primaryPlayerSensorKey(), 5, 5, true, false))
			runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, primary.selectedCore.primaryPlayerSensorKey(), 5, 6, true, true))
			before := activity.game.Snapshot()
			if before.State["scene"] != "circle" || before.State["phase"] != "kranox" {
				t.Fatal("normal fresh player feedback failed to restore the actual current scene", before.State)
			}
			runTriggerAdmissionRequest(t, primary, request)
			if current := activity.game.Snapshot(); current.Revision != before.Revision || current.State["keyReported"] != false {
				t.Fatal("rejected serial borrowed later readiness or controller publication", current.State)
			}
			pickup.Header.Serial++ // Labelled new policy occurrence; not another native capture.
			runTriggerAdmissionRequest(t, primary, lootPickupRequest(t, primary, pickup))
			if activity.game.Snapshot().State["keyReported"] != true || activity.game.Snapshot().State["keyEarned"] != false {
				t.Fatal("new serial in a fresh admitted scene failed to record the report")
			}
		})
	}
}

func TestAuthoredPrimaryLootPickupDoesNotAcceptPublicPrimaryReports(t *testing.T) {
	activity, primary, _, pickup := admittedLootPickupContext(t)
	runTriggerAdmissionRequest(t, primary, lootPickupRequest(t, primary, pickup))
	if activity.game.Snapshot().State["recoveredGhosts"] != float64(0) {
		t.Fatal("public world report was accepted on the primary socket")
	}
	spec := lastArraySpec()
	for i := range spec.Scenes {
		for j := range spec.Scenes[i].Bindings {
			if spec.Scenes[i].Bindings[j].PickupToken != 0 {
				spec.Scenes[i].Bindings[j].ReportRole = 1
			}
		}
	}
	if _, err := spec.resolve(); err == nil || !strings.Contains(err.Error(), "private primary-owned") {
		t.Fatal("primary report opt-in escaped private controller scope", err)
	}
}
