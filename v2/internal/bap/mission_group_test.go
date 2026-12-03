package bap

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/db"
)

func missionNativeLaunchRequests(t *testing.T) (SelectedAccountJoin, SelectedAccountRequest) {
	t.Helper()
	data, err := os.ReadFile("../../../captures/rpcs3/analysis/20261016-fireteam-launch-order/native-request-order.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Requests []struct {
			Name    string `json:"name"`
			Payload string `json:"payload_hex"`
		}
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	var join SelectedAccountJoin
	var reservation SelectedAccountRequest
	for _, request := range fixture.Requests {
		payload, err := hex.DecodeString(request.Payload)
		if err != nil {
			t.Fatal(err)
		}
		decoded, err := ParseSelectedAccountRequest(payload)
		if err != nil {
			t.Fatal(err)
		}
		switch decoded.Kind {
		case SAJoinRequest:
			_, join, err = ParseSelectedAccountJoinRequest(payload)
		case SARequestPeerReservation:
			reservation = decoded
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	if join.ServiceToken == 0 || reservation.Kind != SARequestPeerReservation {
		t.Fatal("native fixture lacks the observed join/reservation order")
	}
	return join, reservation
}

func newMissionGroupPair(t *testing.T, additionalNames ...string) (*Session, *Session, SelectedAccountJoin, SelectedAccountRequest) {
	t.Helper()
	return newMissionGroupPairForSelection(t, darkWithinActivity, additionalNames...)
}

func newMissionGroupPairForSelection(t *testing.T, selection DirectorSelection, additionalNames ...string) (*Session, *Session, SelectedAccountJoin, SelectedAccountRequest) {
	t.Helper()
	ctx := t.Context()
	root, err := db.Open(ctx, filepath.Join(t.TempDir(), "mission-pair.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = root.Close() })
	registry := NewRegistry()
	build := activityDefinitions[selection].Build
	var mains []*Session
	names := append([]string{"leader", "follower"}, additionalNames...)
	for index, name := range names {
		account, err := root.ResolveRPCNAccount(ctx, "mission-group-test", name, name)
		if err != nil {
			t.Fatal(err)
		}
		store, err := root.WithAccount(ctx, account.ID)
		if err != nil {
			t.Fatal(err)
		}
		created, err := store.CreateCharacter(ctx, db.CreateCharacterInput{Class: "titan", OrbisNativeDefaults: build == bapwire.ClientBuildOrbis56578})
		if err != nil {
			t.Fatal(err)
		}
		if build == bapwire.ClientBuildOrbis56578 {
			if _, err := store.UpdateCharacterProgression(ctx, created.Character.ID, map[string]any{"guardian_intro": false}); err != nil {
				t.Fatal(err)
			}
		}
		main := &Session{id: name, role: "main", authenticatedAccountID: account.ID,
			server: &Server{Store: store, Registry: registry, RequireAuthentication: true, clientBuild: build}}
		registry.register(main)
		if _, err := main.resourceActivity.selectActivity(selection); err != nil {
			t.Fatal(err)
		}
		if err := main.selectMissionInstance(ctx, true, uint32(index+1), selection); err != nil {
			t.Fatal(err)
		}
		mains = append(mains, main)
	}
	join, reserve := missionNativeLaunchRequests(t)
	return mains[0], mains[1], join, reserve
}

func TestMissionGroupBatchReservationDoesNotPartiallyAdoptValidFirstGuest(t *testing.T) {
	leader, follower, nativeJoin, nativeReservation := newMissionGroupPair(t, "occupied")
	var occupied *Session
	for _, main := range leader.server.Registry.sessionsForRole("main") {
		if main.id == "occupied" {
			occupied = main
		}
	}
	if occupied == nil {
		t.Fatal("missing independent occupied-account control")
	}
	host := admitMissionGroupNativePrimary(t, leader, "host-primary", missionGroupJoinIdentity(t, leader, nativeJoin, 1))
	first := missionGroupJoinIdentity(t, follower, nativeJoin, 2)
	last := missionGroupJoinIdentity(t, occupied, nativeJoin, 3)
	_ = admitMissionGroupNativePrimary(t, occupied, "occupied-primary", last)
	before := follower.missionInstance().group
	request := missionGroupReservation(t, host, nativeReservation, 1, first.Identity, last.Identity)
	if err := host.handleGeneratedStory(t.Context(), request); err == nil {
		t.Fatal("batch containing an admitted foreign world was accepted")
	}
	g := leader.missionInstance().group
	g.mu.Lock()
	defer g.mu.Unlock()
	if follower.missionInstance().group != before || len(g.participants) != 1 || *g.rooms["primary"].state.Counters[1] != 1 {
		t.Fatal("invalid later reservation partially adopted the valid first guest")
	}
}

func TestMissionGroupCampaignCapacityCannotUseWireSlotCapacity(t *testing.T) {
	leader, _, nativeJoin, nativeReservation := newMissionGroupPair(t, "third", "fourth")
	host := admitMissionGroupNativePrimary(t, leader, "host-primary", missionGroupJoinIdentity(t, leader, nativeJoin, 1))
	var identities []SelectedAccountJoinIdentity
	for _, main := range leader.server.Registry.sessionsForRole("main") {
		if main != leader {
			identities = append(identities, missionGroupJoinIdentity(t, main, nativeJoin, byte(len(identities)+2)).Identity)
		}
	}
	request := missionGroupReservation(t, host, nativeReservation, 1, identities...)
	if len(identities) != 3 {
		t.Fatal("capacity negative did not include three independent selected guests")
	}
	if err := host.handleGeneratedStory(t.Context(), request); err == nil {
		t.Fatal("campaign accepted more than three players through the twenty-slot wire schema")
	}
}

func missionGroupJoinIdentity(t *testing.T, main *Session, template SelectedAccountJoin, hardware byte) SelectedAccountJoin {
	t.Helper()
	account, character, err := main.accountProjectionState(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	join := template
	join.Identity.AccountKey, err = parseHexUint64(account.ParentKeyHex)
	if err != nil {
		t.Fatal(err)
	}
	join.Identity.CharacterKey, err = parseHexUint64(character.RuntimeKeyHex)
	if err != nil {
		t.Fatal(err)
	}
	join.Identity.HardwareID[7] = hardware
	if join.Profile.HardwareID != nil {
		join.Profile.HardwareID = resourcePointer(join.Identity.HardwareID)
	}
	return join
}

func admitMissionGroupNativePrimary(t *testing.T, main *Session, name string, join SelectedAccountJoin) *Session {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	session := &Session{id: name, role: "activity", server: main.server, authenticatedAccountID: main.authenticatedAccountID,
		lifetime: ctx, outbound: make(chan outboundBatch, 32), conn: &storyPartialWriteConn{}, cryptoReady: true,
		crypto: newSessionCryptoFromPlaintext(sessionPlaintext())}
	main.server.Registry.register(session)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			select {
			case <-ctx.Done():
				return
			case batch := <-session.outbound:
				err := session.writeMessages(batch.messages)
				if batch.done != nil {
					batch.done <- err
				}
			}
		}
	}()
	t.Cleanup(func() { session.closed.Store(true); cancel(); <-done })
	if err := session.issueActivityServiceLease(nil); err != nil {
		t.Fatal(err)
	}
	token := session.currentServiceToken()
	join.ServiceToken = binary.BigEndian.Uint64(token[:])
	body, err := join.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	req := NewSelectedAccountRequest(token, SAJoinRequest, body, 0)
	if err := session.observeResourceJoin(ctx, req.Marshal()); err != nil {
		t.Fatal(err)
	}
	if err := session.handleGeneratedStory(ctx, req); err != nil {
		t.Fatal(err)
	}
	return session
}

func missionGroupReservation(t *testing.T, source *Session, template SelectedAccountRequest, generation uint32, identities ...SelectedAccountJoinIdentity) SelectedAccountRequest {
	t.Helper()
	var body SchemaBitWriter
	body.WriteUint(uint64(generation), 32)
	body.WriteUint(uint64(len(identities)), 5)
	for _, identity := range identities {
		identity.write(&body)
	}
	template.Body = body.Bytes()
	template.ServiceToken = source.currentServiceToken()
	return template
}

func TestMissionGroupNativeColdReservationRequiresOwnGuestAdmission(t *testing.T) {
	leader, follower, nativeJoin, nativeReservation := newMissionGroupPair(t)
	host := admitMissionGroupNativePrimary(t, leader, "host-primary", missionGroupJoinIdentity(t, leader, nativeJoin, 1))
	guestJoin := missionGroupJoinIdentity(t, follower, nativeJoin, 2)
	before := follower.missionInstance()
	req := missionGroupReservation(t, host, nativeReservation, 1, guestJoin.Identity)
	if err := host.handleGeneratedStory(t.Context(), req); err != nil {
		t.Fatal("native host reservation failed", err)
	}
	hostView, guestView := leader.missionInstance(), follower.missionInstance()
	if hostView == guestView || hostView.id != guestView.id || hostView.game != guestView.game || hostView.owner == guestView.owner || guestView != before {
		t.Fatal("fireteam did not retain private account projections around one runtime")
	}
	if len(hostView.missionParticipants()) != 1 || hostView.group.admitted[guestView] {
		t.Fatal("host reservation manufactured guest admission")
	}
	guestJoin.Identity.ConnectionIdentity++
	guestJoin.Profile.ConnectionIdentity = resourcePointer(guestJoin.Identity.ConnectionIdentity)
	guest := admitMissionGroupNativePrimary(t, follower, "guest-primary", guestJoin)
	if len(hostView.missionParticipants()) != 2 || guest.selectedCore.MissionGroupSlot != 1 || host.selectedCore.primaryPlayerSensorKey() == guest.selectedCore.primaryPlayerSensorKey() {
		t.Fatal("own leased guest admission failed to reserve a separate player dimension")
	}
	if guest.selectedCore.MissionSeed != host.selectedCore.MissionSeed || guest.restorationSocket != 1 || host.restorationSocket != 1 || hostView.sockets[0] != host || guestView.sockets[0] != guest {
		t.Fatal("player membership displaced per-account role/seed ownership")
	}
	guestAuthority := guest.selectedCore.Membership.Slots[1].Authority
	if guest.towerBubble.localGroup != 1 || guestAuthority.Identity[0] != 2 || guestAuthority.Identity[3] != 0 || !bytes.Equal(guestAuthority.IdentityArrays[8], host.selectedCore.Membership.Owner) {
		t.Fatal("cold guest lacks its own membership slot and existing native host binding")
	}
	if host.selectedCore.Membership.Slots[0].Authority.Identity[0] != uint64(*nativeJoin.Profile.Unknown00) {
		t.Fatal("connected guest initialization changed the solo host's native profile")
	}
	for _, mask := range hostView.group.rooms["primary"].state.Counters[:2] {
		if mask == nil || *mask != 3 {
			t.Fatal("shared primary lacks connected/reserved participants")
		}
	}
}

func TestMissionGroupReservationsRejectForeignStaleAndOccupiedWorlds(t *testing.T) {
	for _, name := range []string{"unknown-account", "foreign-character", "stale-generation", "already-admitted"} {
		t.Run(name, func(t *testing.T) {
			leader, follower, nativeJoin, nativeReservation := newMissionGroupPair(t)
			host := admitMissionGroupNativePrimary(t, leader, "host-primary", missionGroupJoinIdentity(t, leader, nativeJoin, 1))
			guestJoin := missionGroupJoinIdentity(t, follower, nativeJoin, 2)
			generation := uint32(1)
			switch name {
			case "unknown-account":
				guestJoin.Identity.AccountKey++
			case "foreign-character":
				guestJoin.Identity.CharacterKey++
			case "stale-generation":
				generation++
			case "already-admitted":
				_ = admitMissionGroupNativePrimary(t, follower, "independent-primary", guestJoin)
			}
			original := follower.missionInstance()
			req := missionGroupReservation(t, host, nativeReservation, generation, guestJoin.Identity)
			if err := host.handleGeneratedStory(t.Context(), req); err == nil {
				t.Fatal("unqualified reservation changed gameplay membership")
			}
			if follower.missionInstance() != original || original.group == leader.missionInstance().group || *leader.missionInstance().group.rooms["primary"].state.Counters[1] != 1 {
				t.Fatal("failed reservation partially adopted or reserved a stranger")
			}
		})
	}
}

func TestMissionGroupGuestPrimaryReplacementResetsOnlyOwnPlayerSlot(t *testing.T) {
	leader, follower, template, reservation := newMissionGroupPair(t)
	host := admitMissionGroupNativePrimary(t, leader, "host-primary", missionGroupJoinIdentity(t, leader, template, 1))
	guestJoin := missionGroupJoinIdentity(t, follower, template, 2)
	if err := host.handleGeneratedStory(t.Context(), missionGroupReservation(t, host, reservation, 1, guestJoin.Identity)); err != nil {
		t.Fatal(err)
	}
	guest := admitMissionGroupNativePrimary(t, follower, "guest-primary", guestJoin)
	guest.mu.Lock()
	old := guest.selectedCore
	hostKey, guestKey := host.selectedCore.primaryPlayerSensorKey(), old.primaryPlayerSensorKey()
	hostState := missionPlayerState{initialPlayerSensorState(host.selectedCore.Join.Identity.CharacterKey)}
	hostState.Core.ContentOrdinal, hostState.Unknown44 = 17, 7
	guestState := missionPlayerState{initialPlayerSensorState(guestJoin.Identity.CharacterKey)}
	guestState.Core.ContentOrdinal, guestState.Unknown44 = 42, 9
	old.MissionAuthority = map[StorySensorKey]missionSensorState{hostKey: hostState, guestKey: guestState}
	old.Story.Ready, old.Story.Started = true, true
	guest.closed.Store(true)
	guest.mu.Unlock()
	replacement := admitMissionGroupNativePrimary(t, follower, "guest-replacement", guestJoin)
	core := replacement.selectedCore
	retainedHost, hostOK := core.MissionAuthority[hostKey].(missionPlayerState)
	resetGuest, guestOK := core.MissionAuthority[guestKey].(missionPlayerState)
	if !core.ResumedMission || core.MissionGroupSlot != 1 || replacement.towerBubble.localGroup != 1 || !hostOK || retainedHost.Core != hostState.Core || retainedHost.Unknown44 != hostState.Unknown44 || retainedHost.CharacterKey != hostState.CharacterKey {
		t.Fatal("guest replacement changed its participant binding or another player's authority")
	}
	if !guestOK || resetGuest.Core != initialPlayerSensorState(guestJoin.Identity.CharacterKey).Core || resetGuest.Unknown44 != 0 || resetGuest.CharacterKey != guestJoin.Identity.CharacterKey {
		t.Fatal("guest replacement did not reset its own player admission readiness")
	}
}

func TestActivityMutexRebindingWaitsForOldHolder(t *testing.T) {
	var old activityMutex
	var target tieredMutex[rankActivityEvents]
	old.Lock()
	started, rebound := make(chan struct{}), make(chan struct{})
	go func() { close(started); old.bind(&target); close(rebound) }()
	<-started
	select {
	case <-rebound:
		t.Fatal("rebound an actively owned mutex")
	case <-time.After(10 * time.Millisecond):
	}
	old.Unlock()
	select {
	case <-rebound:
	case <-time.After(time.Second):
		t.Fatal("idle mutex did not adopt shared serializer")
	}
	old.Lock()
	if target.TryLock() {
		target.Unlock()
		t.Fatal("activity did not lock the adopted serializer")
	}
	old.Unlock()
}

func TestMissionGroupFollowerDepartureKeepsLeaderAndReleasesOnlyItsSlot(t *testing.T) {
	leader, follower, nativeJoin, nativeReservation := newMissionGroupPair(t)
	host := admitMissionGroupNativePrimary(t, leader, "host-primary", missionGroupJoinIdentity(t, leader, nativeJoin, 1))
	guestJoin := missionGroupJoinIdentity(t, follower, nativeJoin, 2)
	request := missionGroupReservation(t, host, nativeReservation, 1, guestJoin.Identity)
	if err := host.handleGeneratedStory(t.Context(), request); err != nil {
		t.Fatal(err)
	}
	guest := admitMissionGroupNativePrimary(t, follower, "guest-primary", guestJoin)
	hostView, guestView := leader.missionInstance(), follower.missionInstance()
	before := hostView.game.Snapshot()
	if err := follower.selectMissionInstance(t.Context(), false, 0, DirectorSelection{}); err != nil {
		t.Fatal(err)
	}
	if !guestView.retired || hostView.retired || leader.missionInstance() != hostView || len(hostView.missionParticipants()) != 1 {
		t.Fatal("follower selection retired the surviving common launch")
	}
	after := hostView.game.Snapshot()
	if after.ID != before.ID || after.Revision != before.Revision {
		t.Fatal("departure rewrote earned encounter state")
	}
	g := hostView.group
	g.mu.Lock()
	room := g.rooms["primary"]
	connected, reserved := *room.state.Counters[0], *room.state.Counters[1]
	_, stillBound := room.cores[guest]
	snapshot := cloneMembershipDelta(room.state)
	g.mu.Unlock()
	if connected != 1 || reserved != 3 || stillBound {
		t.Fatal("departed player retained authority or prematurely lost its native reservation", connected, reserved)
	}
	if err := g.publishMissionMembership(t.Context(), room, snapshot, nil); err != nil {
		t.Fatal("publish actual host departure view", err)
	}
	host.mu.Lock()
	generation, revision := host.selectedCore.Membership.Groups, host.selectedCore.MembershipWireRevision
	host.mu.Unlock()
	if revision == 0 {
		t.Fatal("release has no successfully written native membership")
	}
	release := make([]byte, 16)
	binary.BigEndian.PutUint32(release, generation)
	binary.BigEndian.PutUint32(release[4:], revision)
	copy(release[8:], guestJoin.Identity.HardwareID[:])
	if err := host.handleGeneratedStory(t.Context(), NewSelectedAccountRequest(host.serviceToken, SAReleasePeerReservation, release, 0)); err != nil {
		t.Fatal(err)
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if *room.state.Counters[0] != 1 || *room.state.Counters[1] != 1 {
		t.Fatal("host release changed surviving participant or retained the departed reservation")
	}
}

func TestMissionGroupGuestOwnedWorldCanReserveItsAdmittedLeader(t *testing.T) {
	leader, follower, nativeJoin, nativeReservation := newMissionGroupPair(t)
	leaderJoin := missionGroupJoinIdentity(t, leader, nativeJoin, 1)
	guestJoin := missionGroupJoinIdentity(t, follower, nativeJoin, 2)
	primary := admitMissionGroupNativePrimary(t, leader, "host-primary", leaderJoin)
	if err := primary.handleGeneratedStory(t.Context(), missionGroupReservation(t, primary, nativeReservation, 1, guestJoin.Identity)); err != nil {
		t.Fatal(err)
	}
	_ = admitMissionGroupNativePrimary(t, follower, "guest-primary", guestJoin)
	guestWorld := admitMissionGroupNativePrimary(t, follower, "guest-owned-world", guestJoin)
	if guestWorld.selectedCore.Role != SelectedAccountCurrentWorldStream {
		t.Fatal("control did not construct a separate auxiliary manager")
	}
	request := missionGroupReservation(t, guestWorld, nativeReservation, 1, leaderJoin.Identity)
	if err := guestWorld.handleGeneratedStory(t.Context(), request); err != nil {
		t.Fatal("native room host was confused with the original launch leader", err)
	}
	leaderWorld := admitMissionGroupNativePrimary(t, leader, "leader-joins-guest-world", leaderJoin)
	if leaderWorld.selectedCore.MissionRoomKey != guestWorld.selectedCore.MissionRoomKey || leaderWorld.selectedCore.MissionGroupSlot != 0 || guestWorld.selectedCore.MissionGroupSlot != 1 {
		t.Fatal("the reserved leader did not join the exact guest-owned native manager")
	}
}
