package bap

import (
	"errors"
	"io"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/internal/bapwire"
)

func roiRaidProbeRosterFixture(t *testing.T) (*activityInstance, *Session, *activityInstance, *Session) {
	t.Helper()
	host, source, guest, other := roiRaidTwoAdmittedPlayersInPhase(t, "nest-boss")
	room := host.group.rooms["primary"]
	source.selectedCore.Membership = room.state
	source.resourceJoinGeneration = 1
	other.resourceJoinGeneration = 1
	return host, source, guest, other
}

func TestROIRaidPlayerProbeRequiresSourceRosterAndWholeWrittenAuthority(t *testing.T) {
	host, source, _, other := roiRaidProbeRosterFixture(t)
	state := host.game.Snapshot().State
	character := other.selectedCore.Join.Identity.CharacterKey
	binding, command, current, err := host.prepareROIRaidPlayerProbe(source, character, state, "probe-test")
	if err != nil || !current || command == nil || binding.Player != "0000000012345679" || binding.Life != 1 ||
		binding.Reference != (SensorReference{roiRaidCommonRegistry, 12, 5}) {
		t.Fatal("guest needs its actual source-simulator slot and an ordinary cold F12 publication", binding, command, current, err)
	}
	if host.publishedROIRaidPlayerProbe(source, binding, state) {
		t.Fatal("prepared cold F12 became a prior successful publication")
	}
	key := StorySensorKey{binding.Reference.Registry, 12, int(binding.Reference.Index)}
	// This explicit retained authority models the writer's committed after-state;
	// the separate frozen-write test exercises the real writer below.
	source.selectedCore.MissionAuthority[key] = command.State
	host.storyApplied = map[string]bool{"probe-test": true}
	if !host.publishedROIRaidPlayerProbe(source, binding, state) {
		t.Fatal("committed exact source F12 cannot qualify the personal filter")
	}
	other.selectedCore.Join.CorrelationID++
	other.selectedCore.combatAdmissionIdentity = missionCombatAdmissionIdentity(other.selectedCore.Join)
	if host.publishedROIRaidPlayerProbe(source, binding, state) {
		t.Fatal("replacement target admission borrowed the retired personal life")
	}
}

func TestROIRaidPlayerProbePreservesMergedAuthorityAndRejectsAmbiguity(t *testing.T) {
	host, source, _, _ := roiRaidProbeRosterFixture(t)
	state := host.game.Snapshot().State
	character := source.selectedCore.Join.Identity.CharacterKey
	key := source.selectedCore.primaryPlayerSensorKey()
	authority := initialPlayerSensorState(character)
	authority.ObjectTokens = []uint32{1, 2, 3}
	authority.Unknown44, authority.OrbisUnknown28 = 1, -1
	authority.Adjustments = []PlayerAdjustment{{Unknown00: 7, Unknown04: 9}}
	source.selectedCore.MissionAuthority[key] = missionPlayerState{authority}
	want := source.selectedCore.currentMissionPlayer(key)
	binding, command, current, err := host.prepareROIRaidPlayerProbe(source, character, state, "probe-test")
	if err != nil || !current || command != nil {
		t.Fatal("already published own F12 was unnecessarily replaced", command, current, err)
	}
	if retained := source.selectedCore.currentMissionPlayer(key); !reflect.DeepEqual(retained, want) {
		t.Fatal("personal probe changed source tokens, readiness or current authority")
	}
	guard := binding.publicationGuard()
	if err := guard.validateStoryPublication(source, source.selectedCore); err != nil {
		t.Fatal("fresh source binding rejected", err)
	}
	source.selectedCore.Membership.Slots[1] = newSelectedAccountGroup(source.selectedCore.Join)
	if _, _, valid, err := host.prepareROIRaidPlayerProbe(source, character, state, "probe-test"); err != nil || valid {
		t.Fatal("ambiguous source F12 roster accepted", valid, err)
	}
	if err := guard.validateStoryPublication(source, source.selectedCore); err == nil {
		t.Fatal("frozen probe followed a changed or ambiguous roster")
	}
}

func TestROIRaidPlayerProbeDoesNotBorrowReporterLife(t *testing.T) {
	host, source, guest, other := roiRaidProbeRosterFixture(t)
	host.checkpointLife.dead = true
	state := host.game.Snapshot().State
	binding, _, valid, err := host.prepareROIRaidPlayerProbe(source, other.selectedCore.Join.Identity.CharacterKey, state, "probe-test")
	if err != nil || !valid || binding.Player != "0000000012345679" {
		t.Fatal("dead simulator lost the living admitted guest's independent binding", valid, err)
	}
	guest.checkpointLife.dead = true
	if host.publishedROIRaidPlayerProbe(source, binding, state) {
		t.Fatal("dead target borrowed the simulator's lifetime")
	}
}

func TestROIRaidGuestSimulatorColdHostProbeRetainsExplicitHostReference(t *testing.T) {
	host, primary, guest, source := roiRaidProbeRosterFixture(t)
	source.selectedCore.Membership = host.group.rooms["primary"].state
	key := primary.selectedCore.primaryPlayerSensorKey()
	delete(source.selectedCore.MissionAuthority, key)
	binding, command, valid, err := guest.prepareROIRaidPlayerProbe(source,
		primary.selectedCore.Join.Identity.CharacterKey, host.game.Snapshot().State, "guest-host-probe")
	if err != nil || !valid || command == nil || !command.PreservePlayerReference ||
		binding.Reference != (SensorReference{roiRaidCommonRegistry, 12, 4}) {
		t.Fatal("guest source cannot retain the authenticated host's actual F12", binding, command, valid, err)
	}
	resolved, err := command.sensorKey(roiRaidCatalog)
	if err != nil || resolved != key || command.State.(missionPlayerState).CharacterKey != binding.Character {
		t.Fatal("explicit host probe changed native controller or authority", resolved, err)
	}
}

func TestROIRaidColdPlayerProbeFreezesActualNativeWriteAndRetry(t *testing.T) {
	raid, initial := roiRaidInputFixture(t, "nest-boss")
	activity, source, connection, written := resumeAllocationFixture(t)
	activity.kind, activity.policy, activity.selection, activity.game = raid.kind, raid.policy, raid.selection, raid.game
	source.selectedCore, source.towerBubble, source.serviceToken = initial.selectedCore, initial.towerBubble, initial.serviceToken
	source.server = &Server{clientBuild: bapwire.ClientBuildOrbis56578}
	roiRaidAdmitPlayerFixture(activity, source)
	_, phase, _ := roiRaidPhase("nest-boss")
	if err := activity.roiRaidPlayerInput(t.Context(), source,
		SelectedAccountRequest{ServiceToken: source.serviceToken}, activity.game.Snapshot().State, phase); err != nil {
		t.Fatal(err)
	}
	state := activity.game.Snapshot().State
	key := source.selectedCore.primaryPlayerSensorKey()
	delete(source.selectedCore.MissionAuthority, key)
	binding, command, valid, err := activity.prepareROIRaidPlayerProbe(source, source.selectedCore.Join.Identity.CharacterKey, state, "cold-personal-probe")
	if err != nil || !valid || command == nil {
		t.Fatal("cold own source F12 was not prepared", valid, err)
	}
	connection.fail = true
	if err := activity.projectStoryCommands(t.Context(), "cold-personal-probe", []storySensorCommand{*command}); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("probe bypassed actual native transport", err)
	}
	failed := <-written
	if activity.publishedROIRaidPlayerProbe(source, binding, state) {
		t.Fatal("failed native F12 write became a personal authorization")
	}
	connection.fail = false
	if err := activity.projectStoryCommands(t.Context(), "cold-personal-probe", nil); err != nil {
		t.Fatal("frozen native probe retry", err)
	}
	retried := <-written
	if !reflect.DeepEqual(failed, retried) || !activity.publishedROIRaidPlayerProbe(source, binding, state) {
		t.Fatal("retry replaced the source F12 or failed to qualify its whole write")
	}
	record := resumeAllocationRecord(t, retried, key)
	reader := newBubbleReader(record.Data)
	reader.build = bapwire.ClientBuildOrbis56578
	reader.bit() // A first explicit authority may initialize its authority buffer.
	if !reader.bit() {
		t.Fatal("ordinary probe omitted its source F12 authority")
	}
	player := readPlayerSensorState(reader)
	if reader.bit() || reader.err != nil || reader.Position != record.Bits ||
		player.CharacterKey != binding.Character || player.OrbisUnknown28 != -1 ||
		player.Core != command.State.(missionPlayerState).Core {
		t.Fatal("actual native source F12 identity/layout differs", player, reader.err)
	}
}
