package bap

import (
	"fmt"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// The encounter prefix is trusted reducer setup. These tests exercise the
// native F4 decoder, committed-packet fence and personal carry translator; they
// do not qualify the unresolved turret/core/socket producers or live gameplay.
func roiRaidSiegeCarryFixture(t *testing.T) (*activityInstance, *Session, roiRaidPhaseContract) {
	t.Helper()
	activity, session := roiRaidInputFixture(t, "horizon")
	roiRaidAdmitPlayerFixture(activity, session)
	_, phase, _ := roiRaidPhase("horizon")
	request := NewSelectedAccountRequest(session.serviceToken, SAKind06, nil, 0)
	if err := activity.roiRaidPlayerInput(t.Context(), session, request, activity.game.Snapshot().State, phase); err != nil {
		t.Fatal(err)
	}
	roiRaidSiegeRepairPrefix(t, activity)
	return activity, session, phase
}

func roiRaidSiegeRepairPrefix(t *testing.T, activity *activityInstance) {
	t.Helper()
	sequence := 0
	send := func(kind string, data map[string]any) {
		t.Helper()
		sequence++
		data["epoch"], data["source"], data["generation"] = float64(1), kind, 1
		data["sequence"], data["atUnixMilli"] = sequence, time.Now().UnixMilli()
		if err := activity.game.Dispatch(t.Context(), game.Event{ID: fmt.Sprintf("prefix/%d", sequence), Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	for index := range 2 {
		send("roi.siege.turret", map[string]any{"turret": index, "nativeTerminal": true})
	}
	send("roi.siege.breach", map[string]any{"nativeBreach": true})
	send("roi.siege.repair", map[string]any{"nativeWallCrossing": true, "deadline": time.Now().Add(2 * time.Minute).UnixMilli()})
	send("roi.actor.spawned", map[string]any{"actor": "prefix/captain", "actorGeneration": 7, "kind": "parts-captain"})
	send("roi.actor.terminal", map[string]any{"actor": "prefix/captain", "actorGeneration": 7, "nativeTerminal": true})
	if err := activity.game.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
}

func roiRaidSiegePartPacket(t *testing.T, activity *activityInstance, session *Session, phase roiRaidPhaseContract,
	record StorySenseRecord, received time.Time, committed bool) {
	t.Helper()
	// This unit boundary explicitly supplies the exact record's admission
	// receipt. The outer destination ingress owns populating this map.
	session.selectedCore.freshObjectSenses = nil
	if committed {
		session.selectedCore.freshObjectSenses = map[committedObjectSenseKey]time.Time{
			{record.Sensor, record.Sequence, 0}: received,
		}
	}
	body := carryRecoverySenseBatch(record)
	prefix := uint16(session.selectedCore.Load.Epoch) << 1
	body[0], body[1] = byte(prefix>>2), body[1]&0x3f|byte(prefix<<6)
	request := NewSelectedAccountRequest(session.serviceToken, SAKind06, body, 0)
	if err := activity.roiRaidSiegeInput(t.Context(), session, request, activity.game.Snapshot().State, phase); err != nil {
		t.Fatal(err)
	}
}

func TestROIRaidSiegePartProjectionResolvesInstalledAssets(t *testing.T) {
	activity, _, _ := roiRaidSiegeCarryFixture(t)
	commands, handled, err := roiRaidSiegeCommands(game.Command{Type: "encounter.activate", Objective: "siege-parts"}, activity.game.Snapshot().State)
	if err != nil || !handled || len(commands) != 3 {
		t.Fatal("qualified parts-captain did not enable three physical assets", commands, handled, err)
	}
	scene, err := destinationPackageScene(roiRaidCatalog, 23<<3)
	if err != nil {
		t.Fatal(err)
	}
	seen := make(map[int]bool)
	for _, command := range commands {
		definition, err := scene.sensorNamed("89ee93a7", command.Name, command.Family)
		if err != nil || seen[definition.Index] {
			t.Fatal("missing or duplicate installed part", command.Name, err)
		}
		seen[definition.Index] = true
		state, ok := command.State.(ObjectInitialState)
		if !ok || !state.Enabled || len(state.Arguments) != 1 || !state.Arguments[0].ReportBoundEntity {
			t.Fatal("part authority does not request the native parent", command)
		}
		if _, err := command.State.record(false); err != nil {
			t.Fatal("part authority cannot serialize", err)
		}
	}
	state := activity.game.Snapshot().State
	state["actors"] = map[string]any{}
	if _, _, err := roiRaidSiegeCommands(game.Command{Type: "encounter.activate", Objective: "siege-parts"}, state); err == nil {
		t.Fatal("missing source terminal enabled ordinary parts")
	}
}

func TestROIRaidSiegeBoundObjectSequenceFollowsItsCurrentAllocation(t *testing.T) {
	indices := []int{0, roiRaidSiegeParts[0].Index, roiRaidSiegeParts[1].Index, roiRaidSiegeParts[2].Index}
	for _, index := range indices {
		key := StorySensorKey{roiRaidSiegeRegistry, 4, index}
		core := &selectedAccountCore{Selection: roiRaidNormalSelection, Catalog: roiRaidCatalog,
			Senses: map[StorySensorKey]StorySenseRecord{key: {Sensor: key, Sequence: 95, State: 2}},
			MissionAuthority: map[StorySensorKey]missionSensorState{key: ObjectInitialState{
				Enabled: true, Generation: 3, Arguments: []ObjectInitialArgument{{ReportBoundEntity: true}},
			}},
		}
		current := StorySenseRecord{Sensor: key, Sequence: 1, State: 3}
		old := StorySenseRecord{Sensor: key, Sequence: 96, State: 2}
		if !core.admitSenseSequence(current) || core.admitSenseSequence(old) {
			t.Fatal("old allocation interfered with an exact native rig or part generation", key)
		}
		core.Senses[key] = current
		if core.admitSenseSequence(current) || core.admitSenseSequence(old) {
			t.Fatal("duplicate or replaced allocation accepted after current generation seed", key)
		}
	}
}

func TestROIRaidSiegeNativeParentRequiresCurrentCommittedOwnedGeneration(t *testing.T) {
	for _, trial := range []struct {
		name       string
		generation int32
		parent     uint64
		committed  bool
		bound      bool
		wantOwned  bool
	}{
		{"owned", 8, 0x12345678, true, true, true},
		{"foreign-owner", 8, 0x12345679, true, true, false},
		{"nonplayer-parent", 8, 0, true, true, false},
		{"old-generation", 7, 0x12345678, true, true, false},
		{"uncommitted", 8, 0x12345678, false, true, false},
		{"absent-parent-response", 8, 0x12345678, true, false, false},
	} {
		t.Run(trial.name, func(t *testing.T) {
			activity, session, phase := roiRaidSiegeCarryFixture(t)
			part := roiRaidSiegeParts[0]
			key := StorySensorKey{roiRaidSiegeRegistry, 4, part.Index}
			session.selectedCore.MissionAuthority[key] = ObjectInitialState{Generation: 8, Enabled: true,
				Arguments: []ObjectInitialArgument{{ReportBoundEntity: true}}}
			record := StorySenseRecord{Sensor: key, State: trial.generation, Sequence: 10, Enabled: true}
			if trial.bound {
				record.Values = []StoryValue{{Schema: 0x80800478, BoundEntity: &ObjectBoundEntitySenseState{
					HasParent: true, ParentCharacterKey: trial.parent}}}
			}
			received := time.Now()
			roiRaidSiegePartPacket(t, activity, session, phase, record, received, trial.committed)
			pickups := activity.game.Snapshot().State["pickups"].(map[string]any)
			item, _ := pickups["id:"+roiRaidSiegePartIdentity(part)].(map[string]any)
			owned := item != nil && item["owner"] == "0000000012345678"
			if owned != trial.wantOwned {
				t.Fatal("native parent authorization mismatch", item)
			}
			if owned && item["carryDeadline"] != float64(received.Add(10*time.Second).UnixMilli()) {
				t.Fatal("carry deadline did not come from the installed ten-second timer", item)
			}
			if activity.game.Snapshot().State["siege"].(map[string]any)["installed"].([]any)[0] != false {
				t.Fatal("parent report manufactured a socket installation")
			}
		})
	}
}

func TestROIRaidSiegeNativeDropRepickAndBoundLossKeepOnePhysicalPart(t *testing.T) {
	activity, session, phase := roiRaidSiegeCarryFixture(t)
	part := roiRaidSiegeParts[0]
	key := StorySensorKey{roiRaidSiegeRegistry, 4, part.Index}
	session.selectedCore.MissionAuthority[key] = ObjectInitialState{Generation: 8, Enabled: true,
		Arguments: []ObjectInitialArgument{{ReportBoundEntity: true}}}
	readItem := func() map[string]any {
		t.Helper()
		items := activity.game.Snapshot().State["pickups"].(map[string]any)
		item, _ := items["id:"+roiRaidSiegePartIdentity(part)].(map[string]any)
		return item
	}
	sequence := uint32(10)
	received := time.Now()
	send := func(live bool, bound *ObjectBoundEntitySenseState) {
		t.Helper()
		sequence++
		record := StorySenseRecord{Sensor: key, State: 8, Sequence: sequence, Enabled: live}
		if bound != nil {
			record.Values = []StoryValue{{Schema: 0x80800478, BoundEntity: bound}}
		}
		roiRaidSiegePartPacket(t, activity, session, phase, record, received, true)
	}
	loose := &ObjectBoundEntitySenseState{}
	owned := &ObjectBoundEntitySenseState{HasParent: true, ParentCharacterKey: 0x12345678}
	send(false, loose)
	if readItem() != nil || activity.game.Snapshot().State["interrupted"] == true {
		t.Fatal("first zero created a part or manufactured its destruction")
	}
	send(true, owned)
	firstDeadline := readItem()["carryDeadline"]
	received = received.Add(time.Second)
	send(true, owned)
	if readItem()["carryDeadline"] != firstDeadline {
		t.Fatal("repeated attachment renewed the carried part's timer")
	}
	send(true, loose)
	if readItem()["owner"] != nil || readItem()["generation"] != float64(8) {
		t.Fatal("drop replaced or retained ownership of the original allocation", readItem())
	}
	player := activity.game.Snapshot().State["players"].(map[string]any)["id:0000000012345678"].(map[string]any)
	if player["exhaustedUntil"] != float64(received.Add(10*time.Second).UnixMilli()) {
		t.Fatal("release did not retain the source modifier's ten-second lifetime", player)
	}
	send(true, owned)
	if readItem()["owner"] != nil {
		t.Fatal("same player bypassed its exhaustion interval")
	}
	received = received.Add(roiRaidSiegeExhaustionDuration + time.Millisecond)
	send(true, owned)
	if readItem()["owner"] != "0000000012345678" {
		t.Fatal("fresh native repickup of the original part was rejected", readItem())
	}
	send(false, nil)
	if activity.game.Snapshot().State["interrupted"] == true {
		t.Fatal("missing bound response manufactured a lost-part wipe")
	}
	send(false, loose)
	state := activity.game.Snapshot().State
	if state["interrupted"] != true || state["failure"] != "siege-part-lost" {
		t.Fatal("qualified death of the known native part did not require recovery", state["failure"])
	}
	if state["siege"].(map[string]any)["installed"].([]any)[0] != false {
		t.Fatal("lost part counted as an installed socket")
	}
}

func TestROIRaidSiegeNativeRelayKeepsOneAllocationAcrossSparseParentReports(t *testing.T) {
	activity, session, _, guest := roiRaidTwoAdmittedPlayersInPhase(t, "horizon")
	roiRaidSiegeRepairPrefix(t, activity)
	_, phase, _ := roiRaidPhase("horizon")
	part := roiRaidSiegeParts[0]
	identity := roiRaidSiegePartIdentity(part)
	key := StorySensorKey{roiRaidSiegeRegistry, 4, part.Index}
	session.selectedCore.MissionAuthority[key] = ObjectInitialState{Generation: 8, Enabled: true,
		Arguments: []ObjectInitialArgument{{ReportBoundEntity: true}}}
	readItem := func() map[string]any {
		return activity.game.Snapshot().State["pickups"].(map[string]any)["id:"+identity].(map[string]any)
	}
	received := time.Now()
	send := func(sequence uint32, parent uint64) {
		t.Helper()
		record := StorySenseRecord{Sensor: key, State: 8, Sequence: sequence, Enabled: true,
			Values: []StoryValue{{Schema: 0x80800478, BoundEntity: &ObjectBoundEntitySenseState{
				HasParent: true, ParentCharacterKey: parent}}}}
		roiRaidSiegePartPacket(t, activity, session, phase, record, received, true)
	}
	send(10, session.selectedCore.Join.Identity.CharacterKey)
	if readItem()["owner"] != "0000000012345678" {
		t.Fatal("first current native carrier was not retained", readItem())
	}
	received = received.Add(time.Second)
	// No sampled parentless report separates these actual parent identities.
	send(11, guest.selectedCore.Join.Identity.CharacterKey)
	item := readItem()
	if item["owner"] != "0000000012345679" || item["generation"] != float64(8) {
		t.Fatal("relay duplicated the part or retained its previous native carrier", item)
	}
	players := activity.game.Snapshot().State["players"].(map[string]any)
	previous := players["id:0000000012345678"].(map[string]any)
	current := players["id:0000000012345679"].(map[string]any)
	if previous["held"] != nil || previous["exhaustedUntil"] != float64(received.Add(10*time.Second).UnixMilli()) || current["held"] != identity {
		t.Fatal("relay did not exclusively transfer hands and retain previous exhaustion", previous, current)
	}
	deadline := item["carryDeadline"]
	if deadline != float64(received.Add(10*time.Second).UnixMilli()) {
		t.Fatal("new native carrier did not receive its own bounded countdown", item)
	}
	received = received.Add(time.Second)
	send(12, guest.selectedCore.Join.Identity.CharacterKey)
	if readItem()["carryDeadline"] != deadline {
		t.Fatal("repeated guest attachment renewed its countdown", readItem())
	}
	for _, installed := range activity.game.Snapshot().State["siege"].(map[string]any)["installed"].([]any) {
		if installed != false {
			t.Fatal("an ordinary relay manufactured an installed socket")
		}
	}
}

func TestROIRaidSiegeWorldReporterUsesGuestOwnLivingAdmission(t *testing.T) {
	for _, livingGuest := range []bool{true, false} {
		t.Run(fmt.Sprintf("living-guest-%t", livingGuest), func(t *testing.T) {
			activity, session, other, guest := roiRaidTwoAdmittedPlayersInPhase(t, "horizon")
			_, phase, _ := roiRaidPhase("horizon")
			roiRaidSiegeRepairPrefix(t, activity)
			activity.checkpointLife.dead = true
			session.selectedCore.Senses[session.selectedCore.primaryPlayerSensorKey()].PlayerState.Core.Unknown0A = true
			other.checkpointLife.dead = !livingGuest
			guest.selectedCore.Senses[guest.selectedCore.primaryPlayerSensorKey()].PlayerState.Core.Unknown0A = !livingGuest
			for _, view := range []struct {
				activity *activityInstance
				session  *Session
			}{{activity, session}, {other, guest}} {
				if err := view.activity.roiRaidPlayerInput(t.Context(), view.session,
					SelectedAccountRequest{ServiceToken: view.session.serviceToken}, activity.game.Snapshot().State, phase); err != nil {
					t.Fatal(err)
				}
			}
			part := roiRaidSiegeParts[0]
			key := StorySensorKey{roiRaidSiegeRegistry, 4, part.Index}
			session.selectedCore.MissionAuthority[key] = ObjectInitialState{Generation: 8, Enabled: true,
				Arguments: []ObjectInitialArgument{{ReportBoundEntity: true}}}
			record := StorySenseRecord{Sensor: key, State: 8, Sequence: 10, Enabled: true,
				Values: []StoryValue{{Schema: 0x80800478, BoundEntity: &ObjectBoundEntitySenseState{
					HasParent: true, ParentCharacterKey: guest.selectedCore.Join.Identity.CharacterKey}}}}
			roiRaidSiegePartPacket(t, activity, session, phase, record, time.Now(), true)
			item := activity.game.Snapshot().State["pickups"].(map[string]any)["id:"+roiRaidSiegePartIdentity(part)].(map[string]any)
			if (item["owner"] == "0000000012345679") != livingGuest {
				t.Fatal("dead reporter borrowed or rejected the target guest's own living admission", item)
			}
		})
	}
}
