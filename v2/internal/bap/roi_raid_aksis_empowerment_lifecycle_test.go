package bap

import (
	"errors"
	"fmt"
	"io"
	"reflect"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func roiRaidAksisPublishedPermissionFixture(t *testing.T) ([]*activityInstance, []*Session) {
	t.Helper()
	members, sessions := roiRaidAksisEmpowermentFixture(t)
	for _, session := range sessions {
		session.conn.(*storyPartialWriteConn).fail = false
	}
	if err := members[0].drain(t.Context()); err != nil {
		t.Fatal(err)
	}
	for _, session := range sessions {
		primed := session.selectedCore.MissionAuthority[StorySensorKey{roiRaidAksisRegistry, 33, 200}].(ObjectFilterState)
		boost := session.selectedCore.MissionAuthority[StorySensorKey{roiRaidAksisRegistry, 33, 201}].(ObjectFilterState)
		if len(primed.Predicates) != 3 || !reflect.DeepEqual(primed, boost) {
			t.Fatal("normal-mode priming and boost did not freeze the same three source players")
		}
	}
	return members, sessions
}

func roiRaidAksisLosePermissionFixture(t *testing.T, members []*activityInstance, sessions []*Session, index int) {
	t.Helper()
	members[index].checkpointLife.dead = true
	player := fmt.Sprintf("%016x", sessions[index].selectedCore.Join.Identity.CharacterKey)
	if err := members[0].game.Dispatch(t.Context(), game.Event{ID: "qualified-loss/" + player, Type: "roi.player.lost", Data: map[string]any{
		"epoch": 1, "source": "qualified-native-loss/" + player, "generation": 1, "sequence": index + 100,
		"atUnixMilli": time.Now().UnixMilli(), "player": player, "playerLife": 1,
	}}); err != nil {
		t.Fatal(err)
	}
}

func assertROIRaidAksisSurvivingPermissions(t *testing.T, sessions []*Session, want int, lost uint64) {
	t.Helper()
	for _, session := range sessions {
		core := session.selectedCore
		primed := core.MissionAuthority[StorySensorKey{roiRaidAksisRegistry, 33, 200}].(ObjectFilterState)
		boost := core.MissionAuthority[StorySensorKey{roiRaidAksisRegistry, 33, 201}].(ObjectFilterState)
		if len(primed.Predicates) != want || !reflect.DeepEqual(primed, boost) {
			t.Fatal("native priming/boost did not preserve the exact surviving owners", primed, boost)
		}
		for _, raw := range primed.Predicates {
			predicate := raw.(PlayerSensorReferenceFilterPredicate)
			player := core.MissionAuthority[StorySensorKey{predicate.Player.Registry, 12, int(predicate.Player.Index)}].(missionPlayerState)
			if player.CharacterKey == lost {
				t.Fatal("lost or replaced life retained native back permission")
			}
		}
	}
}

func TestROIRaidAksisLostPlayerRequiresWholePairedPermissionRemoval(t *testing.T) {
	members, sessions := roiRaidAksisPublishedPermissionFixture(t)
	host := members[0]
	before, err := roiRaidAksisAssignment(host.game.Snapshot().State, 1)
	if err != nil {
		t.Fatal(err)
	}
	roiRaidAksisLosePermissionFixture(t, members, sessions, 1)
	commands, handled, err := host.roiRaidAksisEmpowermentCommands(game.Command{
		Type: "encounter.activate", Objective: "raid-player-lost", ID: "historical-life-fixture"}, host.game.Snapshot().State)
	if err != nil || !handled || len(commands) != 4 {
		t.Fatal("lost-player marker did not prepare both real native effect pairs", err)
	}
	guard, qualified := commands[0].PublicationGuard.(roiRaidAksisPermissionPruneGuard)
	if !qualified || !reflect.DeepEqual(guard.Assignment, before) || guard.RetainedMask != 5 {
		t.Fatal("frozen cleanup lost the original revision/life tuples", guard)
	}
	sessions[2].conn.(*storyPartialWriteConn).fail = true
	if err := host.drain(t.Context()); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("missing actual third-recipient loss publication failure", err)
	}
	if len(host.game.Snapshot().Pending) == 0 {
		t.Fatal("partial native removal acknowledged the durable lost-player marker")
	}
	sessions[2].conn.(*storyPartialWriteConn).fail = false
	if err := host.drain(t.Context()); err != nil {
		t.Fatal("ordinary retry failed to remove the lost native permission", err)
	}
	lost := sessions[1].selectedCore.Join.Identity.CharacterKey
	assertROIRaidAksisSurvivingPermissions(t, sessions, 2, lost)
	after, err := roiRaidAksisAssignment(host.game.Snapshot().State, 1)
	if err != nil || !reflect.DeepEqual(before, after) {
		t.Fatal("native lifecycle cleanup rewrote historical prepared lives", err)
	}
	state := host.game.Snapshot().State
	players := state["players"].(map[string]any)
	for _, index := range []int{0, 2} {
		id := fmt.Sprintf("id:%016x", sessions[index].selectedCore.Join.Identity.CharacterKey)
		if players[id].(map[string]any)["empoweredRevision"] != float64(1) {
			t.Fatal("one lost owner revoked another genuine owner's logical assignment")
		}
	}
	for _, session := range sessions {
		before := session.conn.(*storyPartialWriteConn).writes
		if err := host.roiRaidAksisPostDelivery(t.Context()); err != nil || session.conn.(*storyPartialWriteConn).writes != before {
			t.Fatal("duplicate reconciliation created another native grant/write", err)
		}
	}
}

func TestROIRaidAksisReconnectedLifeCannotInheritOriginalPriming(t *testing.T) {
	members, sessions := roiRaidAksisPublishedPermissionFixture(t)
	target := sessions[1]
	target.selectedCore.Join.CorrelationID++
	target.selectedCore.combatAdmissionIdentity = missionCombatAdmissionIdentity(target.selectedCore.Join)
	_, phase, _ := roiRaidPhase("guard-boss")
	if err := members[1].roiRaidPlayerInput(t.Context(), target,
		SelectedAccountRequest{ServiceToken: target.serviceToken}, members[0].game.Snapshot().State, phase); err != nil {
		t.Fatal(err)
	}
	if err := members[0].roiRaidAksisPostDelivery(t.Context()); err != nil {
		t.Fatal(err)
	}
	assertROIRaidAksisSurvivingPermissions(t, sessions, 2, target.selectedCore.Join.Identity.CharacterKey)
	id := fmt.Sprintf("id:%016x", target.selectedCore.Join.Identity.CharacterKey)
	player := members[0].game.Snapshot().State["players"].(map[string]any)[id].(map[string]any)
	if player["life"] != float64(2) || player["empoweredRevision"] != nil {
		t.Fatal("replacement C03 borrowed the previous life's empowerment", player)
	}
}

func TestROIRaidAksisPermissionPruneRetriesCannotRestoreAnotherLostLife(t *testing.T) {
	members, sessions := roiRaidAksisPublishedPermissionFixture(t)
	members[1].checkpointLife.dead = true
	sessions[0].conn.(*storyPartialWriteConn).fail = true
	if err := members[0].roiRaidAksisPostDelivery(t.Context()); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("missing failed native maintenance publication", err)
	}
	if getActivityExtension[roiRaidAksisPermissionPrune](&members[0].extensions) == nil {
		t.Fatal("failed permission pruning did not retain its frozen plan")
	}
	members[2].checkpointLife.dead = true
	sessions[0].conn.(*storyPartialWriteConn).fail = false
	if err := members[0].roiRaidAksisPostDelivery(t.Context()); err != nil {
		t.Fatal("new loss could not retire the obsolete pending permission plan", err)
	}
	assertROIRaidAksisSurvivingPermissions(t, sessions, 1, sessions[1].selectedCore.Join.Identity.CharacterKey)
	for _, session := range sessions {
		filter := session.selectedCore.MissionAuthority[StorySensorKey{roiRaidAksisRegistry, 33, 200}].(ObjectFilterState)
		predicate := filter.Predicates[0].(PlayerSensorReferenceFilterPredicate)
		key := StorySensorKey{predicate.Player.Registry, 12, int(predicate.Player.Index)}
		if session.selectedCore.MissionAuthority[key].(missionPlayerState).CharacterKey != sessions[0].selectedCore.Join.Identity.CharacterKey {
			t.Fatal("obsolete cleanup restored the second lost life or selected a new owner")
		}
	}
}

func TestROIRaidAksisLostMarkerCanReplacePendingMaintenance(t *testing.T) {
	members, sessions := roiRaidAksisPublishedPermissionFixture(t)
	members[1].checkpointLife.dead = true
	sessions[0].conn.(*storyPartialWriteConn).fail = true
	if err := members[0].roiRaidAksisPostDelivery(t.Context()); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("missing failed native maintenance plan", err)
	}
	roiRaidAksisLosePermissionFixture(t, members, sessions, 1)
	sessions[0].conn.(*storyPartialWriteConn).fail = false
	if err := members[0].drain(t.Context()); err != nil {
		t.Fatal("durable lost-player cleanup stalled behind the older maintenance plan", err)
	}
	if len(members[0].game.Snapshot().Pending) != 0 {
		t.Fatal("whole native cleanup retained its lifecycle marker")
	}
	assertROIRaidAksisSurvivingPermissions(t, sessions, 2, sessions[1].selectedCore.Join.Identity.CharacterKey)
}
