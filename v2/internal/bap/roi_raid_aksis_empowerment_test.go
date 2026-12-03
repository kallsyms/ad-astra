package bap

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"maps"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func roiRaidAksisEmpowermentFixture(t *testing.T) ([]*activityInstance, []*Session) {
	return roiRaidAksisEmpowermentPartyFixture(t, 4)
}

func roiRaidAksisEmpowermentPartyFixture(t *testing.T, size int) ([]*activityInstance, []*Session) {
	t.Helper()
	var members []*activityInstance
	var sessions []*Session
	for range size {
		member, session := roiRaidInputFixture(t, "guard-boss")
		members, sessions = append(members, member), append(sessions, session)
	}
	host := members[0]
	room := &missionReplicationRoom{primary: true, host: sessions[0], streams: map[*Session]int{}, cores: map[*Session]*selectedAccountCore{}}
	connected := uint32(1<<size) - 1
	room.state.Counters[0], room.state.Counters[1] = resourcePointer(connected), resourcePointer(connected)
	group := &missionGroup{host: host, participants: members, admitted: map[*activityInstance]bool{},
		mains: map[*activityInstance]*Session{}, rooms: map[string]*missionReplicationRoom{"primary": room}}
	for slot, member := range members {
		session := sessions[slot]
		member.game, member.group, member.owner = host.game, group, fmt.Sprintf("account/player%d", slot)
		core := session.selectedCore
		observed := core.Senses[core.primaryPlayerSensorKey()]
		core.MissionGroup, core.MissionGroupSlot, core.MissionRoomKey = group, slot, "primary"
		core.Join.Identity.AccountKey, core.Join.Identity.CharacterKey = uint64(slot+1), 0x12345678+uint64(slot)
		binary.BigEndian.PutUint64(core.Join.Identity.HardwareID[:], uint64(slot+1))
		core.combatAdmissionIdentity = missionCombatAdmissionIdentity(core.Join)
		observed.Sensor = core.primaryPlayerSensorKey()
		core.Senses[observed.Sensor] = observed
		room.streams[session], room.cores[session] = slot, core
		room.state.Slots[slot] = newSelectedAccountGroup(core.Join)
		group.admitted[member], group.mains[member] = true, &Session{activity: member}
	}
	for _, session := range sessions {
		session.selectedCore.Membership = room.state
		session.resourceJoinGeneration = 1
		for _, target := range sessions {
			key := target.selectedCore.primaryPlayerSensorKey()
			session.selectedCore.MissionAuthority[key] = missionPlayerState{initialPlayerSensorState(target.selectedCore.Join.Identity.CharacterKey)}
		}
	}
	_, phase, _ := roiRaidPhase("guard-boss")
	for index, member := range members {
		if err := member.roiRaidPlayerInput(t.Context(), sessions[index],
			SelectedAccountRequest{ServiceToken: sessions[index].serviceToken}, host.game.Snapshot().State, phase); err != nil {
			t.Fatal(err)
		}
	}
	// Explicit prior native startup is acknowledged here. The test below owns
	// the actual source effect publication and its all-recipient commit boundary.
	if err := host.game.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	if err := host.game.Dispatch(t.Context(), game.Event{ID: "qualified-captain-fixture", Type: "roi.actor.spawned", Data: map[string]any{
		"epoch": 1, "source": "3b251237:2:57", "generation": 1, "sequence": 10, "atUnixMilli": time.Now().UnixMilli(),
		"actor": "3b251237:2:57", "actorGeneration": 1, "kind": "cannon-captain", "element": "arc",
	}}); err != nil {
		t.Fatal(err)
	}
	if _, err := roiRaidAksisAssignment(host.game.Snapshot().State, 1); err != nil {
		t.Fatal("source Captain and native lives did not prepare empowerment", err)
	}
	return members, sessions
}

func TestROIRaidAksisStunWithdrawsBeforeSamePartyEmpowerment(t *testing.T) {
	members, sessions := roiRaidAksisEmpowermentPartyFixture(t, 3)
	host := members[0]
	for _, session := range sessions {
		session.conn.(*storyPartialWriteConn).fail = false
	}
	if err := host.drain(t.Context()); err != nil {
		t.Fatal(err)
	}
	state := host.game.Snapshot().State
	first, err := roiRaidAksisAssignment(state, 1)
	if err != nil {
		t.Fatal(err)
	}
	filterKey := StorySensorKey{roiRaidAksisRegistry, 33, 201}
	holderKey := StorySensorKey{roiRaidAksisRegistry, 24, 55}
	firstFilter := sessions[0].selectedCore.MissionAuthority[filterKey]
	withdrawal, handled, err := roiRaidAksisGateCommands(game.Command{
		Type: "encounter.activate", Objective: "aksis-stun"}, state)
	if err != nil || !handled {
		t.Fatal(err)
	}
	for index, member := range members {
		before := sessions[index].conn.(*storyPartialWriteConn).writes
		if err := member.projectStoryCommands(t.Context(), "earned-stun-withdrawal", withdrawal); err != nil {
			t.Fatal(err)
		}
		filter := sessions[index].selectedCore.MissionAuthority[filterKey].(ObjectFilterState)
		holder := sessions[index].selectedCore.MissionAuthority[holderKey].(HolderSensorState)
		primed := sessions[index].selectedCore.MissionAuthority[StorySensorKey{roiRaidAksisRegistry, 33, 200}].(ObjectFilterState)
		permission := sessions[index].selectedCore.MissionAuthority[StorySensorKey{roiRaidAksisRegistry, 24, 54}].(HolderSensorState)
		if len(filter.Predicates) != 0 || holder.Filter != nullSensorReference() ||
			len(primed.Predicates) != 0 || permission.Filter != nullSensorReference() ||
			sessions[index].conn.(*storyPartialWriteConn).writes == before {
			t.Fatal("earned stun retained old native empowerment attachments")
		}
	}
	// This is a projection fixture for an already earned next assignment. It
	// deliberately retains the identical ordered three target lives, so merely
	// changing a durable command ID cannot masquerade as a fresh native effect.
	aksis := state["aksis"].(map[string]any)
	assignments := aksis["empowermentAssignments"].(map[string]any)
	assignments["2"] = map[string]any{"revision": 2, "epoch": first.Epoch,
		"status": "prepared", "players": first.Players}
	command := game.Command{Type: "encounter.activate", Objective: "aksis-empowerment-2", ID: "same-party"}
	for index, member := range members {
		before := sessions[index].conn.(*storyPartialWriteConn).writes
		if err := member.projectROIRaid(t.Context(), command, state); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(sessions[index].selectedCore.MissionAuthority[filterKey], firstFilter) ||
			!reflect.DeepEqual(sessions[index].selectedCore.MissionAuthority[StorySensorKey{roiRaidAksisRegistry, 33, 200}], firstFilter) ||
			sessions[index].selectedCore.MissionAuthority[StorySensorKey{roiRaidAksisRegistry, 24, 54}].(HolderSensorState).Filter != (SensorReference{roiRaidAksisRegistry, 33, 200}) ||
			sessions[index].selectedCore.MissionAuthority[holderKey].(HolderSensorState).Filter == nullSensorReference() ||
			sessions[index].conn.(*storyPartialWriteConn).writes == before {
			t.Fatal("identical party did not receive a new actual boost publication")
		}
	}
}

func TestROIRaidAksisEmpowermentRequiresEveryRecipientsWholePublication(t *testing.T) {
	members, sessions := roiRaidAksisEmpowermentFixture(t)
	host := members[0]
	for index, session := range sessions {
		// A cold admission has ordinary roster defaults but no separately
		// committed F12 receipt. The same frozen plan must publish those exact
		// source bindings before it can grant personal empowerment.
		for _, target := range sessions {
			delete(session.selectedCore.MissionAuthority, target.selectedCore.primaryPlayerSensorKey())
		}
		session.conn.(*storyPartialWriteConn).fail = index == 2
	}
	if err := host.drain(t.Context()); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("shared empowerment did not reach the failing third writer", err)
	}
	if err := host.roiRaidAksisPostDelivery(t.Context()); err != nil {
		t.Fatal(err)
	}
	state := host.game.Snapshot().State
	if state["aksis"].(map[string]any)["empowermentRevision"] != float64(0) {
		t.Fatal("one or two recipients granted shared empowerment before the third write")
	}
	if len(host.game.Snapshot().Pending) == 0 {
		t.Fatal("the failed shared publication consumed its command")
	}
	publication := getActivityExtension[roiRaidAksisEmpowermentPublication](&host.extensions)
	if publication == nil || len(publication.Bindings) != 3 {
		t.Fatal("cold empowerment lost its exact prepared source bindings")
	}
	for _, binding := range publication.Bindings {
		if !binding.NeedsWrite || !host.publishedROIRaidPlayerProbe(sessions[0], binding, state) {
			t.Fatal("first recipient did not independently commit its cold F12 receipt")
		}
	}
	assignment, err := roiRaidAksisAssignment(state, 1)
	if err != nil {
		t.Fatal(err)
	}
	firstFilter := sessions[0].selectedCore.MissionAuthority[StorySensorKey{roiRaidAksisRegistry, 33, 201}]
	sessions[2].conn.(*storyPartialWriteConn).fail = false
	if err := host.drain(t.Context()); err != nil {
		t.Fatal("ordinary shared retry could not publish the source boost", err)
	}
	state = host.game.Snapshot().State
	if state["aksis"].(map[string]any)["empowermentRevision"] != float64(1) {
		t.Fatal("all successful native recipients did not commit the prepared owners")
	}
	for _, session := range sessions {
		if !reflect.DeepEqual(firstFilter, session.selectedCore.MissionAuthority[StorySensorKey{roiRaidAksisRegistry, 33, 201}]) {
			t.Fatal("retry or later participant changed the frozen source player references")
		}
	}
	for _, target := range assignment.Players {
		player := state["players"].(map[string]any)["id:"+target.ID].(map[string]any)
		if player["empoweredRevision"] != float64(1) {
			t.Fatal("prepared target did not retain personal empowerment")
		}
	}
	if err := host.roiRaidAksisPostDelivery(t.Context()); err != nil || len(host.game.Snapshot().Pending) != 0 {
		t.Fatal("duplicate delivery created more work", err)
	}
}

func TestROIRaidAksisEmpowermentPublishesActualSoloDuoAndFullParty(t *testing.T) {
	for _, size := range []int{1, 2, 6} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			members, sessions := roiRaidAksisEmpowermentPartyFixture(t, size)
			host := members[0]
			assignment, err := roiRaidAksisAssignment(host.game.Snapshot().State, 1)
			if err != nil || len(assignment.Players) != min(3, size) {
				t.Fatal("current party did not prepare its bounded distinct owners", assignment, err)
			}
			for index, session := range sessions {
				for _, target := range sessions {
					delete(session.selectedCore.MissionAuthority, target.selectedCore.primaryPlayerSensorKey())
				}
				session.conn.(*storyPartialWriteConn).fail = index == size-1
			}
			if err := host.drain(t.Context()); !errors.Is(err, io.ErrClosedPipe) {
				t.Fatal("publication did not exercise the actual failing recipient", err)
			}
			if err := host.roiRaidAksisPostDelivery(t.Context()); err != nil {
				t.Fatal(err)
			}
			if host.game.Snapshot().State["aksis"].(map[string]any)["empowermentRevision"] != float64(0) {
				t.Fatal("partial native publication granted ownership")
			}
			sessions[size-1].conn.(*storyPartialWriteConn).fail = false
			if err := host.drain(t.Context()); err != nil {
				t.Fatal("frozen whole-party retry failed", err)
			}
			state := host.game.Snapshot().State
			if state["aksis"].(map[string]any)["empowermentRevision"] != float64(1) {
				t.Fatal("real native publication still imposed a three-client minimum")
			}
			for index, member := range members {
				publication := getActivityExtension[roiRaidAksisEmpowermentPublication](&member.extensions)
				if publication == nil || !reflect.DeepEqual(publication.Assignment, assignment) ||
					len(publication.Bindings) != len(assignment.Players) || !member.storyApplied[publication.DeliveryID] {
					t.Fatal("retry changed the frozen owners or omitted a real recipient")
				}
				for _, pair := range [][2]int{{200, 54}, {201, 55}} {
					filter := sessions[index].selectedCore.MissionAuthority[StorySensorKey{roiRaidAksisRegistry, 33, pair[0]}].(ObjectFilterState)
					holder := sessions[index].selectedCore.MissionAuthority[StorySensorKey{roiRaidAksisRegistry, 24, pair[1]}].(HolderSensorState)
					if len(filter.Predicates) != len(assignment.Players) || holder.Filter != (SensorReference{roiRaidAksisRegistry, 33, int16(pair[0])}) {
						t.Fatal("actual paired native permissions invented or dropped a target", filter, holder)
					}
				}
				for _, binding := range publication.Bindings {
					if !member.publishedROIRaidPlayerProbe(sessions[index], binding, state) {
						t.Fatal("a target borrowed an unpublished or foreign F12 life")
					}
				}
			}
			if err := host.roiRaidAksisPostDelivery(t.Context()); err != nil || len(host.game.Snapshot().Pending) != 0 {
				t.Fatal("duplicate acknowledgement republished ownership", err)
			}
		})
	}
}

func TestROIRaidAksisEmpowermentRejectsPrivateOrReplacedPlayerReferences(t *testing.T) {
	for _, trial := range []struct {
		name   string
		mutate func([]*activityInstance, []*Session)
	}{
		{"source-missing-roster-target", func(_ []*activityInstance, sessions []*Session) {
			sessions[0].selectedCore.Membership.Slots[1] = sessions[0].selectedCore.Membership.Slots[4]
		}},
		{"source-wrong-target", func(_ []*activityInstance, sessions []*Session) {
			key := sessions[1].selectedCore.primaryPlayerSensorKey()
			sessions[0].selectedCore.MissionAuthority[key] = missionPlayerState{initialPlayerSensorState(99)}
		}},
		{"source-stale-scene", func(_ []*activityInstance, sessions []*Session) { sessions[0].towerBubble.sensorEpoch++ }},
		{"target-replaced-admission", func(_ []*activityInstance, sessions []*Session) {
			sessions[1].selectedCore.Join.CorrelationID++
			sessions[1].selectedCore.combatAdmissionIdentity = missionCombatAdmissionIdentity(sessions[1].selectedCore.Join)
		}},
		{"target-dead", func(members []*activityInstance, _ []*Session) { members[1].checkpointLife.dead = true }},
		{"target-left", func(members []*activityInstance, _ []*Session) { members[0].group.admitted[members[1]] = false }},
	} {
		t.Run(trial.name, func(t *testing.T) {
			members, sessions := roiRaidAksisEmpowermentFixture(t)
			trial.mutate(members, sessions)
			_, handled, err := members[0].roiRaidAksisEmpowermentCommands(game.Command{
				Type: "encounter.activate", Objective: "aksis-empowerment-1"}, members[0].game.Snapshot().State)
			if !handled || err == nil {
				t.Fatal("prepared empowerment accepted a foreign/stale native player reference", err)
			}
		})
	}
}

func TestROIRaidAksisEmpowermentUsesInstalledBoostAndNativePlayerFilterWire(t *testing.T) {
	source := loadROIRaidAksisSource(t)
	var input struct {
		Entities   map[string][]string                 `json:"entities"`
		Components map[string]struct{ Pattern string } `json:"components"`
		Patterns   map[string][]struct {
			AttachedEntity string `json:"attached_entity"`
		} `json:"patterns"`
		Effect  struct{ Values map[string]string } `json:"effect_identifier"`
		Schemas map[string]roiRaidNativeSchema     `json:"native_filter_schemas"`
	}
	loadROIRaidAksisArtifact(t, "roi-raid-aksis-input-v5.json.gz", &input)
	if input.Components["8179e39c"].Pattern != "8179e472" || len(input.Patterns["8179e472"]) != 1 ||
		input.Patterns["8179e472"][0].AttachedEntity != "8179e54a" || input.Effect.Values["8179e5de"] != "d22e9530" {
		t.Fatal("native boost projection lost its actual guardian_boost effect linkage")
	}
	if !slices.Contains(input.Entities["8179e318"], "8179e399") || input.Effect.Values["8179e399"] != "1470a6cb" {
		t.Fatal("native normal-mode permission lost its actual priming effect linkage")
	}
	for tag, schema := range input.Schemas {
		source.Schemas[tag] = schema
	}
	members, _ := roiRaidAksisEmpowermentFixture(t)
	commands, handled, err := members[0].roiRaidAksisEmpowermentCommands(game.Command{
		Type: "encounter.activate", Objective: "aksis-empowerment-1"}, members[0].game.Snapshot().State)
	if err != nil || !handled || len(commands) != 4 {
		t.Fatal("prepared boost did not select its source holder/filter", err)
	}
	for _, command := range commands {
		tag := uint32(0x80800750)
		if command.Family == 24 {
			tag = 0x8080065c
		}
		record, err := command.State.record(false)
		if err != nil {
			t.Fatal(err)
		}
		reader := newBubbleReader(record.Data)
		if reader.bit() || !reader.bit() {
			t.Fatal("empowerment changed native authority wrapper")
		}
		readROIRaidAksisGate(t, reader, source.Schemas, tag, -1)
		if command.Family == 24 && reader.bit() {
			t.Fatal("empowerment manufactured native holder feedback")
		}
		if reader.err != nil || reader.Position != record.Bits {
			t.Fatal("native descriptor does not match boost player-filter publication", reader.Position, record.Bits, reader.err)
		}
	}
	// Cancellation consumes only the cancelled intent. The subsequent wipe
	// remains responsible for withdrawing any partially delivered native effect.
	state := members[0].game.Snapshot().State
	aksis := state["aksis"].(map[string]any)
	assignments := aksis["empowermentAssignments"].(map[string]any)
	assignment := maps.Clone(assignments["1"].(map[string]any))
	assignment["status"] = "cancelled"
	assignments["1"] = assignment
	commands, handled, err = members[0].roiRaidAksisEmpowermentCommands(game.Command{
		Type: "encounter.activate", Objective: "aksis-empowerment-1"}, state)
	if err != nil || !handled || len(commands) != 0 {
		t.Fatal("cancelled assignment was replaced or granted", err)
	}
}
