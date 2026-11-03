package bap

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/db"
)

func TestMissionGroupPatrolNativeReservationThroughOwnPlayerStartup(t *testing.T) {
	// Whole Director selection from the refused paired Moon launch047,
	// C2a record9423/context893. It must traverse the registered Patrol policy,
	// rather than a Story alias used solely to get past peer reservation.
	raw, err := hex.DecodeString("08cebbc3cc0410d7e5ee830d")
	if err != nil {
		t.Fatal(err)
	}
	selection, err := ParseDirectorSelection(raw)
	if err != nil || selection != moonPatrolActivity {
		t.Fatal("actual Moon Patrol selector changed", selection, err)
	}
	leader, follower, _, _ := newMissionGroupPairForSelection(t, selection)
	bindMissionPairLocally(t, leader, follower)
	startPatrolPairInvestmentWriters(t, leader, follower)
	requests := nativeBareMissionRequests(t)
	parseJoin := func(name string) SelectedAccountJoin {
		t.Helper()
		join, err := ParseSelectedAccountJoin(requests[name].Body)
		if err != nil {
			t.Fatal(err)
		}
		return join
	}
	host := admitLocalMissionService(t, leader, "patrol-host-primary", missionGroupJoinIdentity(t, leader, parseJoin("native_leader_primary_join"), 1))
	join := missionGroupJoinIdentity(t, follower, parseJoin("native_guest_bare_primary_join"), 2)
	join.ServiceToken = host.selectedCore.Join.ServiceToken
	reservation := missionGroupReservation(t, host, requests["native_leader_reserves_guest"], 1, join.Identity)
	if err := host.handleGeneratedStory(t.Context(), reservation); err != nil {
		t.Fatal("actual Patrol peer reservation refused", err)
	}
	view := follower.missionInstance()
	if view.group.admitted[view] || len(view.missionParticipants()) != 1 {
		t.Fatal("reservation fabricated the guest's own admission")
	}
	guest := bareMissionTransport(t, follower, "patrol-guest-bare-primary")
	request := bareMissionJoinRequest(t, join)
	if err := guest.observeResourceJoin(t.Context(), request.Marshal()); err != nil {
		t.Fatal(err)
	}
	runTriggerAdmissionRequest(t, guest, request)
	auxiliaryTemplate := parseJoin("native_guest_auxiliary_join")
	hostWorld := admitLocalMissionService(t, leader, "patrol-host-world", missionGroupJoinIdentity(t, leader, auxiliaryTemplate, 1))
	guestWorld := admitLocalMissionService(t, follower, "patrol-guest-world", missionGroupJoinIdentity(t, follower, auxiliaryTemplate, 2))
	if view != guest.selectedCore.MissionProjection || view == leader.missionInstance() ||
		view.id != leader.missionInstance().id || view.sockets[0] != guest ||
		guest.selectedCore.MissionGroupSlot != 1 || host.selectedCore.MissionGroupSlot != 0 ||
		guest.selectedCore.primaryPlayerSensorKey() == host.selectedCore.primaryPlayerSensorKey() {
		t.Fatal("Patrol admission lost the separate authenticated player projection")
	}
	lease := follower.activityServiceLeases[guest.id]
	if lease.Role != SelectedAccountPrimaryStream || lease.Token != host.currentServiceToken() ||
		guestWorld.selectedCore.Role != SelectedAccountCurrentWorldStream ||
		guestWorld.selectedCore.MissionGroupSlot != 1 || guestWorld.selectedCore.MissionRoomKey == "primary" {
		t.Fatal("auxiliary admission displaced the guest's primary lease")
	}
	for _, stream := range []*Session{host, guest, hostWorld, guestWorld} {
		runTriggerAdmissionRequest(t, stream, NewSelectedAccountRequest(stream.currentServiceToken(), SASendClientHeartbeat, []byte{0}, 0))
		missionSequenceCurrent(t, stream, 8)
		if !stream.selectedCore.Published || !stream.selectedCore.ClientSceneInitialized {
			t.Fatal("whole admission/current publication did not initialize the Patrol scene", stream.id)
		}
	}
	if hostWorld.selectedCore.PublicWorld == nil || guestWorld.selectedCore.PublicWorld != hostWorld.selectedCore.PublicWorld {
		t.Fatal("paired Patrol auxiliary streams did not join one normal public world")
	}
	for _, pair := range [][2]*Session{{host, hostWorld}, {guest, guestWorld}} {
		primary, world := pair[0], pair[1]
		if world.selectedCore.Join.Identity.CharacterKey != primary.selectedCore.Join.Identity.CharacterKey {
			t.Fatal("auxiliary stream acquired another player's identity")
		}
		core := primary.selectedCore
		key := core.primaryPlayerSensorKey()
		joinRequest := SelectedAccountRequest{ServiceToken: primary.currentServiceToken()}
		runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, joinRequest, key, 1, 1, true, false))
		if !core.Story.Ready || core.Story.Started {
			t.Fatal("own Ready-only observation did not produce the player-only acknowledgement", primary.id)
		}
		runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, joinRequest, key, 1, 2, true, true))
		if !core.Story.Started || core.currentMissionPlayer(key).Unknown44 != 1 {
			t.Fatal("own Started observation did not commit the whole player acknowledgement", primary.id)
		}
		if primary == host && (guest.selectedCore.Story.Ready || guest.selectedCore.Story.Started) {
			t.Fatal("host feedback advanced the guest's own startup")
		}
		ambientSlot, err := world.selectedCore.localAmbientPlayerIndex()
		if err != nil {
			t.Fatal(err)
		}
		ambientKey := StorySensorKey{0xeaaf16e2, 12, ambientSlot}
		for sequence := uint32(1); sequence <= 2; sequence++ {
			feedback := startupPlayerSensorRequest(t, SelectedAccountRequest{ServiceToken: world.currentServiceToken()}, ambientKey, 1, sequence, true, sequence == 2)
			writeMSBUintBits(feedback.Body, 0, 10, uint64(world.restorationWire().sensorEpoch)<<1)
			runTriggerAdmissionRequest(t, world, feedback)
		}
		ambient, ok := world.selectedCore.MissionAuthority[ambientKey].(missionPlayerState)
		if !ok || ambient.CharacterKey != core.Join.Identity.CharacterKey || !ambient.Core.Ready() || !ambient.Core.Started() {
			t.Fatal("own ambient player feedback did not retain its authenticated character acknowledgement")
		}
	}
	if host.closed.Load() || guest.closed.Load() || hostWorld.closed.Load() || guestWorld.closed.Load() {
		t.Fatal("normal paired Patrol startup closed an admitted transport")
	}
	testPatrolGroupCheckpointOwnership(t, leader, follower, host, guest, hostWorld)
	testPatrolGuestTerminalWithoutAttributedReward(t, leader, follower, host, guest, hostWorld, guestWorld)
}

func startPatrolPairInvestmentWriters(t *testing.T, mains ...*Session) {
	t.Helper()
	for _, main := range mains {
		main.outbound = make(chan outboundBatch, 32)
		startTriggerAdmissionWriter(t, main)
		account, character, err := main.accountProjectionState(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if _, err := main.server.Store.UpsertActivitySession(t.Context(), db.ActivitySessionInput{
			ID: main.id, AccountID: account.ID, CharacterID: character.ID, Kind: "main",
		}); err != nil {
			t.Fatal(err)
		}
	}
}

func TestMissionGroupPatrolReloadRetainsGuestBeforeNextEventObservation(t *testing.T) {
	leader, follower, template, reservation := newMissionGroupPairForSelection(t, moonPatrolActivity)
	startPatrolPairInvestmentWriters(t, leader, follower)
	host := admitMissionGroupNativePrimary(t, leader, "reload-host", missionGroupJoinIdentity(t, leader, template, 1))
	activity := leader.missionInstance()
	if err := activity.loadPublicEvents(t.Context(), host); err != nil {
		t.Fatal(err)
	}
	// An already active solo occurrence is a disclosed offline fixture. No
	// event callback runs between the following real C0c/C03 admission and leave.
	activity.publicEvents.Events[8] = &patrolPublicEvent{SiteID: "moon_world/1/25211add/pf_event_countdown_dropship[0]",
		Occurrence: 1, Phase: publicEventDefend, Deadline: time.Now().Add(time.Minute).UnixMilli()}
	activity.publicEvents.dirty = true
	if err := activity.persistPublicEvents(t.Context(), host); err != nil {
		t.Fatal(err)
	}
	join := missionGroupJoinIdentity(t, follower, template, 2)
	if err := host.handleGeneratedStory(t.Context(), missionGroupReservation(t, host, reservation, 1, join.Identity)); err != nil {
		t.Fatal(err)
	}
	guest := admitMissionGroupNativePrimary(t, follower, "reload-transient-guest", join)
	guest.departMissionTransport()
	activity.mu.Lock()
	activity.publicEvents = nil
	activity.group.publicEvents = nil
	activity.group.mu.Lock()
	activity.group.publicEventJoinEpoch = 0
	activity.group.mu.Unlock()
	err := activity.loadPublicEvents(t.Context(), host)
	activity.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	epoch, grouped, _ := activity.publicEventParticipationContext()
	if epoch != 1 || grouped || activity.publicEvents.Events[8].UnattributedParticipation {
		t.Fatal("reload failed to recover the unobserved admission without fabricating an already-persisted event latch", epoch, grouped)
	}
	requests := nativeBareMissionRequests(t)
	auxiliary, err := ParseSelectedAccountJoin(requests["native_guest_auxiliary_join"].Body)
	if err != nil {
		t.Fatal(err)
	}
	world := admitMissionGroupNativePrimary(t, leader, "reload-host-world", missionGroupJoinIdentity(t, leader, auxiliary, 1))
	runTriggerAdmissionRequest(t, world, NewSelectedAccountRequest(world.currentServiceToken(), SASendClientHeartbeat, []byte{0}, 0))
	missionSequenceCurrent(t, world, 8)
	if !activity.publicEvents.Events[8].UnattributedParticipation {
		t.Fatal("first normal event callback after restart laundered the transient guest")
	}
	account, character, _ := activity.ownerIdentity()
	saved, err := leader.server.Store.LoadPublicEventCheckpoint(t.Context(), account, character, activity.id)
	var restored map[int32]*patrolPublicEvent
	if err != nil || json.Unmarshal(saved.State, &restored) != nil || !restored[8].UnattributedParticipation || saved.ParticipationEpoch != 1 {
		t.Fatal("first callback did not durably latch the recovered admission", saved, err)
	}
}

func testPatrolGroupCheckpointOwnership(t *testing.T, leader, follower, host, guest, hostWorld *Session) {
	t.Helper()
	hostView, guestView := leader.missionInstance(), follower.missionInstance()
	if hostView.publicEvents == nil || guestView.publicEvents != hostView.publicEvents {
		t.Fatal("guest startup created a second public-event checkpoint revision")
	}
	state := hostView.publicEvents
	initialRevision := state.Revision
	// A deliberately active CPU fixture makes a reset observable. These are not
	// native gameplay observations or authority supplied to a runtime client.
	epoch, _, _ := hostView.publicEventParticipationContext()
	event := &patrolPublicEvent{SiteID: "moon_world/1/25211add/pf_event_countdown_dropship[0]",
		Phase: publicEventDefend, Occurrence: 7, Wave: 2, UnattributedParticipation: true, ParticipationEpoch: epoch,
		owner: hostWorld.selectedCore, monitorOwner: hostWorld.selectedCore, lastMonitorSequence: 19,
		queuedMonitor: &publicEventMonitorObservation{core: hostWorld.selectedCore, occurrence: 7},
		publication:   &publicEventPublication{source: hostWorld, core: hostWorld.selectedCore}}
	state.Events[8], state.dirty = event, true
	if err := hostView.persistPublicEvents(t.Context(), host); err != nil {
		t.Fatal(err)
	}
	before := *event
	if err := guestView.loadPublicEvents(t.Context(), guest); err != nil {
		t.Fatal(err)
	}
	runTriggerAdmissionRequest(t, guest, NewSelectedAccountRequest(guest.currentServiceToken(), SASendClientHeartbeat, []byte{0}, 0))
	if state != guestView.publicEvents || state.Events[8] != event || !reflect.DeepEqual(before, *event) {
		t.Fatal("guest bootstrap reset another manager's live event/queued publication")
	}
	// The original scoped store outlives the original main's connection, while
	// membership leadership may migrate to the still-admitted guest.
	leader.closed.Store(true)
	guestView.group.mu.Lock()
	guestView.group.host = guestView
	guestView.group.mu.Unlock()
	state.dirty = true
	if err := guestView.persistPublicEvents(t.Context(), guest); err != nil {
		t.Fatal("leader migration lost the immutable checkpoint owner", err)
	}
	account, character, _ := hostView.ownerIdentity()
	saved, err := leader.server.Store.LoadPublicEventCheckpoint(t.Context(), account, character, hostView.id)
	if err != nil || saved.Revision != state.Revision || state.Revision != initialRevision+2 {
		t.Fatal("guest save forked the shared CAS stream", saved.Revision, state.Revision, err)
	}
	for _, negative := range []string{"unadmitted", "foreign-main", "stale-main", "foreign-selection", "foreign-instance", "foreign-owner"} {
		t.Run(negative, func(t *testing.T) {
			group := guestView.group
			if negative == "stale-main" {
				follower.mu.Lock()
				follower.activity = nil
				follower.mu.Unlock()
				defer func() {
					follower.mu.Lock()
					follower.activity = guestView
					follower.mu.Unlock()
				}()
			}
			group.mu.Lock()
			originalSelection, originalID := guestView.selection, guestView.id
			originalMain, originalOwner := group.mains[guestView], group.publicEventStore.owner
			switch negative {
			case "unadmitted":
				group.admitted[guestView] = false
			case "foreign-main":
				group.mains[guestView] = leader
			case "foreign-selection":
				guestView.selection = cosmodromePatrolActivity
			case "foreign-instance":
				guestView.id += "-foreign"
			case "foreign-owner":
				group.publicEventStore.owner = guestView.owner
			}
			group.mu.Unlock()
			defer func() {
				group.mu.Lock()
				guestView.selection, guestView.id = originalSelection, originalID
				group.mains[guestView], group.publicEventStore.owner = originalMain, originalOwner
				group.admitted[guestView] = true
				group.mu.Unlock()
			}()
			state.dirty = true
			if err := guestView.persistPublicEvents(t.Context(), guest); err == nil {
				t.Fatal("unqualified facade changed the canonical owner checkpoint")
			}
			if state.Revision != saved.Revision {
				t.Fatal("refused checkpoint advanced shared revision")
			}
		})
	}
	var rewards int
	if err := leader.server.Store.DB().QueryRowContext(t.Context(), "SELECT count(*) FROM quest_fact_receipts").Scan(&rewards); err != nil || rewards != 0 {
		t.Fatal("startup or checkpoint reconciliation created a reward receipt", rewards, err)
	}
	leader.closed.Store(false)
	guestView.group.mu.Lock()
	guestView.group.host = hostView
	guestView.group.mu.Unlock()
}

func testPatrolGuestTerminalWithoutAttributedReward(t *testing.T, leader, follower, host, guest, hostWorld, guestWorld *Session) {
	t.Helper()
	hostWorld.retireSelectedAccountCore()
	host.retireSelectedAccountCore()
	leader.closed.Store(true)
	missionSequenceCurrent(t, guestWorld, 8)
	core, activity := guestWorld.selectedCore, follower.missionInstance()
	if team, bound := publicEventPlayerTeam(core); !bound || team != 0 {
		t.Fatal("migrated guest lacks the actual ambient player/team binding for the independent capture fixture", team, bound)
	}
	core.PublicWorld.mu.Lock()
	owned := core.PublicWorld.Owners[8].matches(guestWorld, core)
	core.PublicWorld.mu.Unlock()
	if !owned || activity.group.host != activity {
		t.Fatal("terminal control did not migrate actual world/primary authority to the guest")
	}
	sites, err := publicEventSites()
	if err != nil {
		t.Fatal(err)
	}
	site, found := publicEventSiteByID(sites, "moon_world/1/25211add/pf_event_countdown_dropship[0]")
	if !found {
		t.Fatal("installed Moon site absent")
	}
	var fixture struct{ Frames []saberNativeCaptureFrame }
	raw, err := os.ReadFile("testdata/saber-capture-native-owner-transition.json")
	if err != nil || json.Unmarshal(raw, &fixture) != nil || len(fixture.Frames) != 2 {
		t.Fatal("independent whole native patrol receiver fixture absent", err)
	}
	baseline, err := hex.DecodeString(fixture.Frames[0].BodyHex)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := DecodeStorySense(baseline)
	if err != nil || len(decoded.Records) != 1 || decoded.Records[0].Sensor != site.Spawner.key() {
		t.Fatal("whole capture fixture changed receiver", err)
	}
	object, _ := decoded.Records[0].ObjectState()
	capture, ok := object.Capture()
	if !ok || capture.ResetRevision != 3 {
		t.Fatal("fixture changed native reset revision")
	}
	filter := site.Filter.key()
	core.MissionAuthority[site.Spawner.key()] = ObjectInitialState{Generation: object.Generation, Enabled: true,
		Arguments: []ObjectInitialArgument{{Capture: &ObjectCaptureArgument{Revision: 1, ResetRevision: 3, Filter: &filter}}}}
	epoch, _, _ := activity.publicEventParticipationContext()
	event := &patrolPublicEvent{SiteID: site.id(), Occurrence: 1, Phase: publicEventDefend, Wave: 7,
		Deadline: time.Now().Add(time.Minute).UnixMilli(), Participated: true, ParticipationEpoch: epoch,
		owner: core, published: core, publishedPhase: publicEventDefend, publishedWave: 7}
	activity.publicEvents.Events[8] = event
	for _, frame := range fixture.Frames {
		body, err := hex.DecodeString(frame.BodyHex)
		if err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(body)
		if hex.EncodeToString(sum[:]) != frame.BodySHA256 {
			t.Fatal("original whole native capture body hash changed")
		}
		// Preserve this original F4 body except the enclosing admission epoch.
		writeMSBUintBits(body, 0, 10, uint64(guestWorld.restorationWire().sensorEpoch)<<1)
		runTriggerAdmissionRequest(t, guestWorld, NewSelectedAccountRequest(guestWorld.currentServiceToken(), SAKind06, body, 0))
	}
	if event.Phase != publicEventSuccess || !event.Rewarded || !event.UnattributedParticipation || event.RewardDisposition != publicEventRewardUnattributed {
		t.Fatal("guest native terminal failed to settle explicit unattributed reward decision", event)
	}
	terminalTime := event.CompletedAt
	duplicate, err := hex.DecodeString(fixture.Frames[1].BodyHex)
	if err != nil {
		t.Fatal(err)
	}
	writeMSBUintBits(duplicate, 0, 10, uint64(guestWorld.restorationWire().sensorEpoch)<<1)
	runTriggerAdmissionRequest(t, guestWorld, NewSelectedAccountRequest(guestWorld.currentServiceToken(), SAKind06, duplicate, 0))
	runTriggerAdmissionRequest(t, guestWorld, NewSelectedAccountRequest(guestWorld.currentServiceToken(), SASendClientHeartbeat, []byte{0}, 0))
	account, character, _ := leader.missionInstance().ownerIdentity()
	saved, err := leader.server.Store.LoadPublicEventCheckpoint(t.Context(), account, character, activity.id)
	var restored map[int32]*patrolPublicEvent
	if err != nil || json.Unmarshal(saved.State, &restored) != nil || restored[8] == nil ||
		restored[8].RewardDisposition != publicEventRewardUnattributed || !restored[8].UnattributedParticipation || restored[8].CompletedAt != terminalTime {
		t.Fatal("reload lost occurrence-specific reward refusal", err)
	}
	var receipts int
	if err := follower.server.Store.DB().QueryRowContext(t.Context(), "SELECT count(*) FROM quest_fact_receipts").Scan(&receipts); err != nil || receipts != 0 {
		t.Fatal("aggregate guest success created an attributed host/guest reward", receipts, err)
	}
}

func TestMissionGroupPatrolNextSoloOccurrenceRestoresNormalRewardDecision(t *testing.T) {
	main, source, site, event, _ := warsatCaptureTrial(t)
	// The admission regression above exercises the real guest epoch increment.
	// Model a guest that already departed between two controller callbacks:
	// current membership is solo, but this active occurrence must retain the
	// earlier participation ambiguity before any new completion decision.
	main.activity.group.mu.Lock()
	main.activity.group.publicEventJoinEpoch++
	main.activity.group.mu.Unlock()
	heartbeat := NewSelectedAccountRequest(source.serviceToken, SASendClientHeartbeat, nil, 0)
	// This existing fixture isolates publication receipts; the event input,
	// checkpoint CAS and ordinary reward helper remain the production paths.
	source.outbound = make(chan outboundBatch, 16)
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	defer func() { cancel(); <-done }()
	go func() {
		defer close(done)
		for {
			select {
			case <-ctx.Done():
				return
			case batch := <-source.outbound:
				if batch.done != nil {
					batch.done <- nil
				}
			}
		}
	}()
	if err := main.activity.publicEventInput(t.Context(), main, source, heartbeat); err != nil || !event.UnattributedParticipation {
		t.Fatal("guest departure laundered the current occurrence into solo participation", err)
	}
	account, character, _ := main.activity.ownerIdentity()
	saved, err := main.server.Store.LoadPublicEventCheckpoint(t.Context(), account, character, main.activity.id)
	var restored map[int32]*patrolPublicEvent
	if err != nil || json.Unmarshal(saved.State, &restored) != nil || !restored[8].UnattributedParticipation {
		t.Fatal("restart lost the active occurrence's participation refusal", err)
	}
	event.Phase, event.Rewarded = publicEventSuccess, true
	event.RewardDisposition = publicEventRewardUnattributed
	event.CompletedAt = time.Now().Add(-publicEventCadence - time.Second).UnixMilli()
	for range 2 {
		if err := main.activity.publicEventInput(t.Context(), main, source, heartbeat); err != nil {
			t.Fatal(err)
		}
	}
	if event.Phase != publicEventDeploy || event.UnattributedParticipation || event.RewardDisposition != "" || event.Rewarded {
		t.Fatal("next genuinely solo occurrence retained the old group reward refusal", event)
	}
	sites, err := publicEventSites()
	if err != nil {
		t.Fatal(err)
	}
	site, found := publicEventSiteByID(sites, event.SiteID)
	if !found {
		t.Fatal("next occurrence selected an unknown installed site")
	}
	event.Phase, event.Participated = publicEventDefend, true
	core := source.selectedCore
	filter := site.Filter.key()
	core.MissionAuthority[site.Spawner.key()] = ObjectInitialState{Generation: 9, Enabled: true,
		Arguments: []ObjectInitialArgument{{Capture: &ObjectCaptureArgument{Revision: int32(event.Occurrence), ResetRevision: int32(event.Occurrence)*2 + 1, Filter: &filter}}}}
	now := time.Now()
	for i, team := range []int32{-2, 0} {
		record := warsatCaptureRecord(site, uint32(i+1), team, []uint8{14, 0}[i])
		record.Values[0].Integers[1] = int32(event.Occurrence)*2 + 1
		observeWarsatCapture(core, site, event, record, now.Add(time.Duration(i)*time.Millisecond))
	}
	if err := main.activity.publicEventInput(t.Context(), main, source, heartbeat); err != nil || !event.Rewarded || event.RewardDisposition != "" {
		t.Fatal("solo terminal did not return to the normal guarded reward helper", err)
	}
	var receipts int
	if err := main.server.Store.DB().QueryRowContext(t.Context(), "SELECT count(*) FROM quest_fact_receipts").Scan(&receipts); err != nil || receipts != 1 {
		t.Fatal("solo decision did not commit its once-only receipt", receipts, err)
	}
}

func TestMissionGroupPatrolRejectsUnqualifiedBareGuest(t *testing.T) {
	for _, negative := range []string{"unbound-stream", "foreign-account", "foreign-character", "unreserved"} {
		t.Run(negative, func(t *testing.T) {
			leader, follower, template, reservation := newMissionGroupPairForSelection(t, moonPatrolActivity)
			bindMissionPairLocally(t, leader, follower)
			host := admitLocalMissionService(t, leader, "patrol-host", missionGroupJoinIdentity(t, leader, template, 1))
			join := missionGroupJoinIdentity(t, follower, template, 2)
			join.ServiceToken = host.selectedCore.Join.ServiceToken
			if negative != "unreserved" {
				if err := host.handleGeneratedStory(t.Context(), missionGroupReservation(t, host, reservation, 1, join.Identity)); err != nil {
					t.Fatal(err)
				}
			}
			stream := bareMissionTransport(t, follower, "patrol-rejected-guest")
			switch negative {
			case "unbound-stream":
				delete(stream.server.LocalAccountBindings, connectionHost(stream.remote))
			case "foreign-account":
				stream.server.LocalAccountBindings[connectionHost(stream.remote)] = leader.registryAccountID()
			case "foreign-character":
				join.Identity.CharacterKey++
			}
			if err := stream.observeResourceJoin(t.Context(), bareMissionJoinRequest(t, join).Marshal()); err == nil {
				t.Fatal("Patrol capability bypassed the guest identity/reservation guard")
			}
			if stream.resourceServiceOwned || stream.selectedCore != nil || follower.missionInstance().sockets[0] != nil {
				t.Fatal("rejected Patrol join acquired a primary stream")
			}
		})
	}
}

func TestMissionGroupPlayerLimitRequiresSupportedCooperativeProtocol(t *testing.T) {
	for _, selection := range []DirectorSelection{darkWithinActivity, cosmodromePatrolActivity, moonPatrolActivity, venusPatrolActivity, marsPatrolActivity} {
		definition := activityDefinitions[selection]
		activity := activityInstance{selection: selection, policy: &definition}
		if activity.playerLimit() != 3 {
			t.Fatal("registered cooperative Story/Patrol lost its three-player limit", selection)
		}
	}
	for _, activityType := range []uint32{directorActivityTypeSocial, directorActivityTypeStrike, directorActivityTypeStrikePlaylist, directorActivityTypeNightfall, directorActivityTypeMoonRaid, directorActivityTypeCinematic, 0xffffffff} {
		definition := activityDefinitions[moonPatrolActivity]
		activity := activityInstance{selection: DirectorSelection{moonPatrolActivity.ActivityHash, activityType}, policy: &definition}
		if activity.playerLimit() != 1 {
			t.Fatal("unimplemented cooperative activity category gained admission", activityType)
		}
	}
	definition := activityDefinitions[moonPatrolActivity]
	definition.StoryProtocol = false
	activity := activityInstance{selection: moonPatrolActivity, policy: &definition}
	if activity.playerLimit() != 1 {
		t.Fatal("Patrol category alone bypassed the protocol capability")
	}
}
