package bap

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/kallsyms/ad-astra/internal/bapwire"
)

// selectedAccountCore owns one admitted activity stream. Request counters never
// advance this lifecycle: admission, world publication and live references do.
type selectedAccountCore struct {
	PeerWithdrawn               bool // Authentication survives an owned peer reset; gameplay does not.
	MissionPublishing           bool
	PendingMissionSceneLoad     *WorldLoadReference // Prepared target only; whole-write receipt still owns load authority.
	DeferredMissionSnapshot     *missionSnapshotDemand
	Publication                 selectedAccountPublication
	ActivityEvents              activityEventState
	PhaseScenes                 activityPhaseSceneState
	missionSceneObservation     *missionSceneObservation     // One script observation per admitted native Current occurrence.
	missionSceneRestore         *missionSceneRestoreDemand   // Explicit Resume can reconstruct an already observed Current after fresh native readiness.
	missionSceneReadiness       *missionScenePlayerReadiness // Native Current's own received-player floor, independent of B0 constructors.
	PlayerEntry                 *activityPlayerEntry
	entryBinding                activityEntryBinding
	Selection                   DirectorSelection
	StoryRecovery               *storyRecoveryBaseline
	AuxiliaryScene              *worldReference                   // Copied validated admission-owned scene, independent of player membership.
	AuxiliaryTarget             *bubbleReference                  // Explicit public preload target; a primary-hosted private Current is context.
	checkpointAuxiliaryRelease  *checkpointAuxiliarySourceRelease // Committed own release inside one exact checkpoint operation.
	PublicWorld                 *publicWorldState
	Story                       *storyMissionState
	playerAdmissionID           string // Local acknowledgement occurrence; never retained by a replacement core.
	PlayerCharacterKey          uint64
	MissionGroupSlot            int // Authenticated fireteam membership dimension, independent of stream role.
	MissionRoomKey              string
	MissionGroup                *missionGroup
	MissionProjection           *activityInstance
	MissionParticipantRecorded  bool // This primary committed a durable guest participation.
	MissionAdmissionEpoch       byte // Room epoch sampled before this manager's first S04.
	ResumedScene                int32
	MissionSeed                 uint64
	ResumedMission              bool
	City                        *cityArrivalState
	Guardian                    *guardianMissionState
	MissionAuthority            map[StorySensorKey]missionSensorState
	cinematicLifecycle          map[StorySensorKey]cinematicLifecycle // Local requested lifecycle; never decoded from a wire revision.
	checkpointObjectGenerations map[StorySensorKey]int32              // Committed reset allocations; never copied to a new admission.
	MissionClock                uint32
	Startup                     *destinationStartup
	Catalog                     string
	Role                        SelectedAccountStreamRole
	SensorAuthority             map[StorySensorKey]SensorInitialState
	VisitedScenes               map[int32]bool
	VisitedSensors              map[StorySensorKey]bool
	Load                        MembershipLoadState
	Join                        SelectedAccountJoin
	combatAdmissionIdentity     [32]byte // First C03 prefix; retries may update Join for their correlation ACK.
	Membership                  towerMembership
	Definition                  ActivityGlobalDefinition
	Admission                   *ActivityAdmissionLayout
	Globals                     GlobalActivityState
	World                       WorldGlobalsState
	Published                   bool
	ClientSceneInitialized      bool
	respawnRestrictionFloor     uint32 // Readiness before this scene constructor cannot rearm its restriction.
	respawnRestrictionReady     *missionRespawnRestrictionReady
	respawnRestrictionArrival   *missionRespawnRestrictionArrival // Received new-map readiness may precede its actual Current.
	Senses                      map[StorySensorKey]StorySenseRecord
	missionPlayerSequence       *missionPlayerSequenceDomain                        // Receipt-bound native manager sequence domain; never copied into a replacement core.
	authoredTravelReadmission   *authoredTravelReadmission                          // Only set by the private lab's owned same-slice load.
	authoredTravelObservations  authoredTravelObservations                          // Private sequence history under Session.mu.
	extensions                  activityExtensions                                  // Per-activity state protected by Session.mu; never copied into a replacement core.
	passengerSquadWritten       map[StorySensorKey]passengerSquadWrittenAuthority   // Actual per-controller whole-write snapshot; local to this admission.
	passengerSquadProofs        map[StorySensorKey]nativePassengerSquadProof        // Native carrier ACK + published vector; not an explicit F1 identity receive. Never copied into a replacement admission.
	squadGenerationProofs       map[StorySensorKey]nativeSquadGeneration            // Received native identity under unchanged published authority.
	freshSquadSenseGenerations  map[committedSquadSenseKey]committedSquadGeneration // Identity proof per newly committed C06 record, in native order.
	actorGenerationProofs       map[StorySensorKey]nativeActorGeneration            // Received F2 identity, including disabled cold seeds; never transferred to replacement cores.
	freshActorSenseGenerations  map[committedActorSenseKey]committedActorGeneration // Identity only for newly committed owned C06 records.
	freshObjectSenses           map[committedObjectSenseKey]time.Time               // Original receipt time of newly committed F4 records; never transferred to another core.
	freshRaidDispenserSenses    map[int]StorySenseRecord                            // Owned F22 feedback by C06 packet position.
	PlayerSenseOwners           map[StorySensorKey]uint64                           // Validated observation owner; not a sensed schema field.
	passengerSenseRetired       map[StorySensorKey]bool                             // One-way within a mission controller lifetime, independent of authority rollback.
	InspirationRefresh          *int32
	MembershipAcknowledged      uint32
	MembershipWireRevision      uint32 // Successful writes on this exact manager, never a prepared high-water mark.
	HighWater                   *SelectedAccountHighWater
	Allocated                   [entityMaskBytes]byte
}

func (core *selectedAccountCore) currentAuthoredTravelOccurrence() uint64 {
	return core.authoredTravelObservations.currentOccurrence(core.PhaseScenes)
}

func initialSelectedAccountMembership(join SelectedAccountJoin) towerMembership {
	m := towerMembership{Revision: 1, Groups: 1, Members: make([]bubbleMember, 40), Owner: append([]byte(nil), join.Identity.HardwareID[:]...)}
	m.Load = (MembershipLoadState{Goal: WorldLoadReference{Index: -1, Hash: EmptyDefinitionHash}}).Marshal()
	for i := range m.Members {
		m.Members[i] = bubbleMember{Index: -1, Group: -1}
	}
	zero, minusOne, absent := uint64(0), int32(-1), uint64(math.MaxUint64)
	empty := SelectedAccountJoin{Profile: SelectedAccountJoinProfile{Unknown00: new(uint8), ClientTag: new([128]byte), Unknown88: &zero, Unknown90: &zero, Unknown98: &zero, ConnectionIdentity: &absent, UnknownA8: &minusOne, UnknownAC: &minusOne, HardwareID: new([8]byte)}}
	for i := range m.Slots {
		m.Slots[i] = newSelectedAccountGroup(empty)
	}
	m.Slots[0] = newSelectedAccountGroup(join)
	m.Counters = [3]*uint32{resourcePointer(uint32(1)), resourcePointer(uint32(1)), resourcePointer(uint32(0))}
	return m
}

func (b *towerBubbleState) generatedResponse(token [8]byte, kind SelectedAccountKind, body []byte) SelectedAccountResponse {
	row := b.response(token, kind, body)

	return row
}

// Full ownership snapshots initialize every authored map slot and the global
// slot. Absent zero-owner fields use the native initializer's zero defaults.
func (b *towerBubbleState) initialSensorOwnership(token [8]byte, count int32, acquire bool, records []orderedInitialSensorRecord) (SelectedAccountResponse, error) {
	state := &SensorOwnershipState{}
	delta := &SensorOwnershipDelta{State: state}
	if !acquire {
		state.Unknown00 = &count
	}
	for i := range b.sensorOwners {
		owner := &b.sensorOwners[i]
		owner.enabled = acquire && (i < int(count) || i == 64)
		delta.Changed[i] = owner.enabled
		if owner.enabled {
			owner.owner = b.sensorOwner
			// First admission starts at one. Same-mission transport replacement
			// retains generations advanced by checkpoint withdraw/reacquire.
			if owner.generation == 0 {
				owner.generation = 1
			}
		}
		slot := &state.Slots[i]
		if owner.enabled {
			slot.Peer = resourcePointer(owner.owner)
			slot.Generation = resourcePointer(owner.generation)
		}
		slot.Ready = owner.ready
	}
	if acquire {
		b.reserveSensorSequence(time.Now())
	} else {
		b.sensorSequence++
	}
	body, err := marshalSensorStream(SensorStreamHeader{Epoch: b.sensorEpoch, Ownership: delta, Sequence: b.sensorSequence, StreamStart: !acquire}, records)
	if err != nil {
		return SelectedAccountResponse{}, err
	}
	return b.generatedResponse(token, SASensorAuthUpdate, body), nil
}

func (s *Session) ownedActivitySelection() DirectorSelection {
	main := s.associatedMain()
	if main == nil {
		return DirectorSelection{}
	}
	main.mu.Lock()
	defer main.mu.Unlock()
	return main.resourceActivity.Selection
}

func (s *Session) admitSelectedAccountCore(ctx context.Context, req SelectedAccountRequest, selection DirectorSelection) ([]SelectedAccountResponse, error) {
	activity, err := activityDefinitionForBuild(selection, s.activityBuild())
	if err != nil {
		return nil, err
	}
	if !s.activityPermission(selection) {
		return nil, fmt.Errorf("activity admission requires current private multiplayer permission")
	}
	_, join, err := ParseSelectedAccountJoinRequest(req.Marshal())
	if err != nil {
		return nil, err
	}
	definition, err := activityGlobalDefinitionFromEntry(selection, activity)
	if err != nil {
		return nil, err
	}
	definition.ActivityIndex, err = s.clientActivityIndex(selection, definition.ActivityIndex)
	if err != nil {
		return nil, err
	}
	if s.server != nil && s.server.clientBuild == bapwire.ClientBuildOrbis56578 {
		scenario, err := orbisScenarioForActivity(activity)
		if err != nil {
			return nil, err
		}
		definition.PrimaryChecksum = scenario.PrivateChecksum
		definition.WorldChecksum = scenario.PublicChecksum
		definition.BubbleCount = scenario.BubbleCount
	}
	variables, err := s.ownedActivityGlobalVariables(ctx, join.Identity.CharacterKey)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	leased := s.resourceServiceOwned
	s.mu.Unlock()
	orbisOptions := OrbisActivityOptions{Unknown06: -1}
	checkpointOrdinal := int8(-1)
	if leased {
		main := s.associatedMain()
		if main == nil {
			return nil, fmt.Errorf("activity admission lost service owner")
		}
		main.resourcePublishMu.Lock()
		defer main.resourcePublishMu.Unlock()
		if err := s.validateActivityServiceLease(join); err != nil {
			return nil, err
		}
		if s.ownedActivitySelection() != selection {
			return nil, fmt.Errorf("activity selection changed during admission")
		}
		main.mu.Lock()
		if descriptor := main.activityServiceLeases[s.id].RequestedActivity; descriptor != nil {
			orbisOptions = descriptor.Orbis
		}
		main.mu.Unlock()
		checkpointOrdinal, err = s.prepareCheckpointAdmission(ctx, main, selection, join.Identity.CharacterKey, &definition)
		if err != nil {
			return nil, err
		}
	}
	global, err := definition.State(ActivityGlobalInputs{Role: s.selectedAccountStreamRole(), InstanceTime: time.Now(), CharacterGlobals: variables})
	if err != nil {
		return nil, err
	}

	if s.server != nil && s.server.clientBuild == bapwire.ClientBuildOrbis56578 {
		global.Descriptor.Build = s.server.clientBuild
		global.Descriptor.Orbis = orbisOptions
	}
	global.Descriptor.CheckpointOrdinal = checkpointOrdinal
	core := &selectedAccountCore{Catalog: activity.Catalog, VisitedScenes: map[int32]bool{}, VisitedSensors: map[StorySensorKey]bool{}, Join: join, Membership: initialSelectedAccountMembership(join), Definition: definition, Globals: global, World: initialWorldGlobalsState()}
	core.combatAdmissionIdentity = missionCombatAdmissionIdentity(join)
	core.Role = s.selectedAccountStreamRole()
	core.PlayerCharacterKey = join.Identity.CharacterKey
	if core.PlayerCharacterKey == 0 && s.server != nil && s.server.Store != nil {
		_, character, err := s.accountProjectionState(ctx)
		if err != nil {
			return nil, err
		}
		core.PlayerCharacterKey, err = strconv.ParseUint(character.RuntimeKeyHex, 16, 64)
		if err != nil {
			return nil, err
		}
	}
	core.MissionSeed = join.ServiceToken
	core.Selection = selection
	if core.Catalog != "" {
		scene, err := destinationPackageScene(core.Catalog, definition.InitialInsertion)
		if err != nil {
			return nil, err
		}
		layout, err := destinationAdmissionLayout(scene)
		if err != nil {
			return nil, err
		}
		core.Admission = &layout
		if checkpointOrdinal >= 0 && core.Role == SelectedAccountPrimaryStream {
			policy := activity.Checkpoints
			scenePolicy := policy.Scenes[policy.DirectorScenes[checkpointOrdinal]].Scene
			life := policy.Lifetime(scenePolicy.EntryPhaseIndex)
			life.Phase = ActivityLifetimeInitial
			core.MissionAuthority = map[StorySensorKey]missionSensorState{core.lifetimeSensorKey(): life}
		}
	}
	core.Load = MembershipLoadState{Goal: WorldLoadReference{Index: -1, Hash: EmptyDefinitionHash}}
	if core.Role == SelectedAccountPrimaryStream && definition.InitialLoad == InitialActivityLoadCinematic {
		core.Load.GoalPhase = 2
		core.Load.Goal = WorldLoadReference{Unknown00: 1, Index: definition.InitialInsertion, Hash: definition.InitialSpawnHash}
	}
	core.Membership.Load = core.Load.Marshal()
	if core.Catalog != "" && core.Role != SelectedAccountPrimaryStream {
		core.Catalog = activity.WorldCatalog
	}
	if kind := generatedStoryKind(selection); kind != "" {
		core.Story = &storyMissionState{Kind: kind}

	}
	core.Startup, err = newDestinationStartup(core)
	if err != nil {
		return nil, err
	}
	if core.Catalog == "city" && core.Role == SelectedAccountPrimaryStream {
		core.City, err = newCityArrivalState(core)
		if err != nil {
			return nil, err
		}
	}
	if core.Catalog == "guardian" && core.Role == SelectedAccountPrimaryStream {
		core.Guardian, err = newGuardianMissionState(core)
		if err != nil {
			return nil, err
		}
	}
	if adapter := core.activityAdapter(); adapter != nil && adapter.Social != nil && adapter.Social.PrepareAdmission != nil {
		if err := adapter.Social.PrepareAdmission(ctx, s, core); err != nil {
			return nil, err
		}
	}
	grant, err := allocateWorldEntities(&core.Allocated, [3]int{initialPlayerEntityGrant, 0, 0})
	if err != nil {
		return nil, err
	}

	// Resource observation and admission serialization are separate operations.
	// A selection between them must not admit the old lease into the new world.
	if leased {
		main := s.associatedMain()
		if main == nil {
			return nil, fmt.Errorf("activity admission lost service owner")
		}

		s.bindPublicWorldLifetime(main, core)

		if err := s.resumeGeneratedMission(ctx, main, core); err != nil {
			return nil, err
		}
		grant, err = s.prepareMissionGroupAdmission(ctx, main, core, grant)
		if err != nil {
			return nil, err
		}

	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.selectedCore != nil {
		if s.selectedCore.Join.Identity != join.Identity || s.selectedCore.Join.ServiceToken != join.ServiceToken {
			return nil, fmt.Errorf("activity stream already has another admitted identity")
		}
		// A retransmitted join receives its current snapshot, without another grant.
		core = s.selectedCore
		core.Join = join
		b := &s.towerBubble
		b.advanceSensorClock(time.Now())
		result, err := s.selectedAccountHostState(b.epoch, b.sensorSequence).JoinResult(join)
		if err != nil {
			return nil, err
		}
		body, err := result.Marshal()
		if err != nil {
			return nil, err
		}
		if baseline := core.Publication.loadBaseline; baseline != nil {
			// This membership is frozen in the admission burst. The subsequent
			// baseline receipt must not sample a newer mutable revision.
			baseline.cityLoad = &cityLoadPublication{revision: core.Membership.Revision, load: core.Load}
			if err := core.prepareActivityBaselineEntry(baseline); err != nil {
				return nil, err
			}
		}
		return []SelectedAccountResponse{b.generatedResponse(req.ServiceToken, 4, body), b.generatedResponse(req.ServiceToken, SAReplicateMembership, core.Membership.marshal())}, nil
	}
	initialSensors, err := core.admissionSensorRecords()
	if err != nil {
		return nil, err
	}
	s.selectedCore = core
	s.towerBubble.orbisPlayerAssignments = nil
	s.towerBubble.build = global.Descriptor.Build
	s.selectedDeparture = nil
	s.selectedCoreOwned = true
	b := &s.towerBubble
	b.tower = isSharedSocialDestination(selection)
	if core.MissionGroup != nil {
		b.admittedGroup, b.localGroup = true, core.MissionGroupSlot
		b.epoch = core.MissionAdmissionEpoch
	}

	if !core.ResumedMission {
		b.sensorClockAt = time.Now()
		b.sensorClockFrame = b.sensorSequence
	}
	b.advanceSensorClock(time.Now())
	result, err := s.selectedAccountHostState(b.epoch, b.sensorSequence).JoinResult(join)
	if err != nil {
		return nil, err
	}
	body, err := result.Marshal()
	if err != nil {
		return nil, err
	}
	b.sensorOwner = binary.BigEndian.Uint64(join.Identity.HardwareID[:])
	b.members = append([]bubbleMember(nil), core.Membership.Members...)
	b.revision = core.Membership.Revision
	if baseline := core.Publication.loadBaseline; baseline != nil {
		// This membership is frozen in the admission burst. The subsequent
		// baseline receipt must not sample a newer mutable revision.
		baseline.cityLoad = &cityLoadPublication{revision: core.Membership.Revision, load: core.Load}
		if err := core.prepareActivityBaselineEntry(baseline); err != nil {
			return nil, err
		}
	}
	ownership, err := b.initialSensorOwnership(req.ServiceToken, definition.BubbleCount, false, initialSensors)
	if err != nil {
		return nil, err
	}
	return []SelectedAccountResponse{b.generatedResponse(req.ServiceToken, 4, body), ownership, b.generatedResponse(req.ServiceToken, 0, grant), b.generatedResponse(req.ServiceToken, SAReplicateMembership, core.Membership.marshal())}, nil
}

func (s *Session) publishSelectedAccountCore(req SelectedAccountRequest) ([]SelectedAccountResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.publishSelectedAccountCoreLocked(req.ServiceToken)
}

// Caller holds Session.mu; contexts and sensor sequence are allocated here.
func (s *Session) publishSelectedAccountCoreLocked(token [8]byte) ([]SelectedAccountResponse, error) {
	core := s.selectedCore
	if core == nil {
		return nil, fmt.Errorf("activity world publication before admission")
	}
	if core.Published {
		if baseline := core.Publication.loadBaseline; baseline != nil && len(baseline.rows) != 0 {
			return clonePublicationRows(baseline.rows), nil
		}
		if recovery := core.StoryRecovery; recovery != nil && len(recovery.rows) != 0 && !recovery.receipt.written.Load() {
			return clonePublicationRows(recovery.rows), nil
		}
		return nil, nil
	}
	indexForDemand := core.Definition.InitialInsertion
	if core.ResumedMission {
		indexForDemand = core.ResumedScene
	}
	if reference, _ := core.sceneReference(&s.towerBubble); reference != nil {
		indexForDemand = reference.Index
	}
	if core.deferMissionSnapshot(indexForDemand, true, false) {
		core.DeferredMissionSnapshot.initial = true
		return nil, nil
	}
	body, err := core.Globals.Marshal()
	if err != nil {
		return nil, err
	}
	b := &s.towerBubble
	b.global = body
	b.world = core.World.Marshal()
	ownership, err := b.initialSensorOwnership(token, core.Definition.BubbleCount, true, nil)
	if err != nil {
		return nil, err
	}
	rows := []SelectedAccountResponse{b.generatedResponse(token, SAGlobalActivityState, body), b.generatedResponse(token, 2, b.world), ownership}
	var characters [20]uint64
	characters[0] = core.Join.Identity.CharacterKey
	var scene []byte
	startClock := core.Role == SelectedAccountPrimaryStream && core.Catalog != "" && !core.Definition.GameplayClockInitiallyPaused && !core.ResumedMission
	if startClock {
		board := core.admissionScoreboard(core.scoreboardSensorKey()).(ActivityScoreboard)
		board.ClockReference = &ActivityClockReference{WorldID: resourcePointer(core.Join.ServiceToken)}
		core.MissionAuthority[core.scoreboardSensorKey()] = board
	}
	index := core.Definition.InitialInsertion
	if core.ResumedMission {
		index = core.ResumedScene
	}
	if core.Catalog == "" {
		scene, err = towerBubbleSensorSnapshot(core.Definition.InitialInsertion, characters)
	} else if core.Role == SelectedAccountPrimaryStream && index >= 0 {
		core.MissionClock = b.sensorSequence
		scene, err = core.destinationSensorSnapshot(index, true)
	} else if reference, _ := core.sceneReference(b); reference != nil && reference.Index >= 0 {
		index = reference.Index
		core.MissionClock = b.sensorSequence
		if err := s.claimPublicScene(core, index); err != nil {
			return nil, err
		}
		scene, err = core.destinationSensorSnapshot(index, true)
	}
	if err != nil {
		return nil, err
	}
	if scene != nil {
		row := b.sensorResponse(token, scene)
		if startClock {
			// An open world's running clock begins at its first scene
			// publication, without waiting for a scripted Playing command.
			clock, err := newGameplayClock(core.Join.ServiceToken, b.sensorSequence)
			if err != nil {
				return nil, err
			}
			row.missionPublication = &missionPublicationReceipt{core: core, generation: s.resourceJoinGeneration, clock: clock}
		}
		rows = append(rows, row)
		b.snapshotSent = true
		core.VisitedScenes[index] = true
	}
	if recovery := core.StoryRecovery; recovery != nil && recovery.complete {
		if scene == nil {
			return nil, fmt.Errorf("replacement mission recovery has no baseline scene")
		}
		for i := range rows {
			rows[i].missionPublication = recovery.receipt
		}
		recovery.rows = clonePublicationRows(rows)
	}
	if baseline := core.Publication.loadBaseline; baseline != nil {
		receipt := &selectedAccountPublicationReceipt{core: core, generation: s.resourceJoinGeneration, prepared: baseline, baseline: true}
		// The writer commits receipts only after the complete burst succeeds.
		rows[len(rows)-1].selectedPublication = receipt
		baseline.rows = clonePublicationRows(rows)
	}
	core.Published = true
	return rows, nil
}

func (s *Session) handleSelectedAccountCore(ctx context.Context, req SelectedAccountRequest) (bool, error) {
	return s.handleSelectedAccountCoreWithAuthorityPublication(ctx, req, nil)
}

// The optional publisher belongs only to an already-authenticated retained
// checkpoint Requested. Normal requests keep their existing immediate sender.
func (s *Session) handleSelectedAccountCoreWithAuthorityPublication(ctx context.Context, req SelectedAccountRequest, publishAuthority func([]SelectedAccountResponse) error) (bool, error) {
	if s.role != "activity" {
		return false, nil
	}
	selection := s.ownedActivitySelection()
	s.mu.Lock()
	owned := s.selectedCoreOwned
	s.mu.Unlock()
	if !usesSelectedAccountCore(selection) && !owned {
		return false, nil
	}
	if req.Kind != SAJoinRequest {
		unlock, err := s.lockDestinationAdmission(req)
		if err != nil {
			return true, err
		}
		core := s.selectedCore
		withdrawnGameplay := core != nil && core.PeerWithdrawn && (req.Kind == SAKind06 || req.Kind == SAIncident)
		unlock()
		if core == nil {
			return true, fmt.Errorf("activity request before admission or after departure")
		}
		if withdrawnGameplay {
			return true, fmt.Errorf("withdrawn peer cannot report gameplay")
		}
		if handled, err := s.handleMissionPeerReservation(ctx, req); handled || err != nil {
			return handled, err
		}
		if handled, err := s.handleMissionGroupCrossing(ctx, req); handled || err != nil {
			return handled, err
		}
		if core.Catalog != "" && (req.Kind == 0x20 || req.Kind == 0x19 || req.Kind == 0x1a) {
			handled, err := s.handlePrivateBubble(ctx, req, req.Body, func(bubbleReference) ([]byte, error) { return nil, nil })
			if !handled && err == nil {
				err = fmt.Errorf("unsupported destination authority mask request")
			}
			return true, err
		}
	}
	switch req.Kind {
	case SAJoinRequest:
		if !usesSelectedAccountCore(selection) {
			return true, fmt.Errorf("join no longer matches a generated selected activity")
		}
		rows, err := s.admitSelectedAccountCore(ctx, req, selection)
		if err != nil {
			return true, err
		}
		s.mu.Lock()
		admitted, generation := s.selectedCore, s.resourceJoinGeneration
		s.mu.Unlock()
		if admitted != nil && admitted.Startup != nil && admitted.Role == SelectedAccountPrimaryStream {
			kind := admitted.Catalog
			if admitted.Story != nil {
				kind = admitted.Story.Kind
			}
			if err := s.attachGeneratedMission(kind); err != nil {
				return true, err
			}
		}
		if err := s.sendGeneratedAccountResponses(ctx, rows); err != nil {
			return true, err
		}
		s.mu.Lock()
		core := s.selectedCore
		// Auxiliary clients and a reconnecting primary wait for world globals
		// after admission. Neither sends the fresh primary's C25 until that
		// baseline arrives; keepalives alone cannot release their world load.
		if core != nil && core == admitted && s.resourceJoinGeneration == generation &&
			(core.Role == SelectedAccountCurrentWorldStream || core.ResumedMission) && !core.Published {
			core.Publication.initial = true
			s.scheduleSelectedAccountPublication(ctx, core)
		}
		s.mu.Unlock()
		return true, nil
	case SAClientAuthoritativeDataUpdate:
		s.mu.Lock()
		core := s.selectedCore
		active := s.towerBubble.active
		s.mu.Unlock()
		if core == nil {
			return true, fmt.Errorf("authority update before admission")
		}
		authority, ok := decodeWorldAuthority(req.Body)
		if !ok {
			return true, fmt.Errorf("invalid activity authority update")
		}
		if active && core.Catalog == "" && authority.SliceTransitionState == nil {
			if handled, err := s.handleTowerBubble(ctx, req, 0, 0); handled || err != nil {
				return handled, err
			}
		}
		preflightUnlock, err := s.lockDestinationAdmission(req)
		if err != nil {
			return true, err
		}
		// Another stream can retire this admission while it was unlocked.
		core = s.selectedCore
		if core == nil {
			preflightUnlock()
			return true, fmt.Errorf("activity admission retired before authority update")
		}
		_, localGroupFound := core.localMembershipGroup()
		if !localGroupFound {
			preflightUnlock()
			return true, fmt.Errorf("authority update has no unique admitted group")
		}
		if publishAuthority != nil && core.MissionPublishing {
			preflightUnlock()
			return true, errCheckpointAuxiliaryPublicationBusy
		}
		preflightUnlock()
		if err := s.validatePublicWorldReferences(core, authority); err != nil {
			return true, err
		}
		if err := s.publishAuthorityPeer(ctx, authority); err != nil {
			return true, err
		}
		var goal *WorldSliceTransitionState
		if authority.SliceTransitionState != nil {
			parsed, err := ParseWorldSliceTransitionState(authority.SliceTransitionState)
			if err != nil {
				return true, err
			}
			goal = &parsed
		}
		// Serialize scene publication with synchronous entity ownership changes.
		s.bubbleMu.Lock()
		bubbleLocked := true
		defer func() {
			if bubbleLocked {
				s.bubbleMu.Unlock()
			}
		}()
		// Validate cross-session public-world references before holding s.mu,
		// since validation inspects missionGroup.mu and peer session state.
		s.mu.Lock()
		preCore := s.selectedCore
		s.mu.Unlock()
		if err := s.validatePublicWorldReferences(preCore, authority); err != nil {
			return true, err
		}
		unlock, err := s.lockDestinationAdmission(req)
		if err != nil {
			return true, err
		}
		core = s.selectedCore
		if core == nil {
			unlock()
			return true, fmt.Errorf("activity admission retired before authority update")
		}
		if core != preCore {
			unlock()
			if err := s.validatePublicWorldReferences(core, authority); err != nil {
				return true, err
			}
			unlock, err = s.lockDestinationAdmission(req)
			if err != nil {
				return true, err
			}
			if s.selectedCore != core {
				unlock()
				return true, fmt.Errorf("activity admission retired before authority update")
			}
		}
		if publishAuthority != nil && core.MissionPublishing {
			unlock()
			return true, errCheckpointAuxiliaryPublicationBusy
		}
		// A received authority control starts its own semantic occurrence. A
		// prior entity-release proof cannot survive Current/Requested changes,
		// even if the source later returns to the same tuple in this core.
		core.checkpointAuxiliaryRelease = nil
		localGroup, ok := core.localMembershipGroup()
		if !ok {
			unlock()
			return true, fmt.Errorf("authority update lost admitted group")
		}
		if core.Role != SelectedAccountPrimaryStream {
			reference, _ := core.auxiliarySceneReference(&authority)
			if reference != nil && reference.Index >= 0 {
				if err := s.claimPublicScene(core, reference.Index); err != nil {
					unlock()
					return true, err
				}
				core.AuxiliaryScene = cloneWorldReference(reference)
			}
		}
		b := &s.towerBubble
		beforeMembers := append([]bubbleMember(nil), core.Membership.Members...)
		beforeLoad := append([]byte(nil), core.Membership.Load...)
		var loadTransition *selectedAccountLoadTransition
		if goal != nil && goal.Reference == core.Load.Goal {
			// The client completes this exact requested load, then acknowledges
			// the committed goal by returning to idle. Reordered/repeated reports
			// cannot restart loading or commit a different slice.
			if core.Load.GoalPhase == 2 && goal.Phase == 3 || core.Load.GoalPhase == 3 && goal.Phase == 0 {
				next := core.Load
				next.GoalPhase = goal.Phase
				loadTransition = &selectedAccountLoadTransition{before: core.Load, after: next}
			}
		}
		var withdrawalSource *uint8
		if authority.Current != nil && authority.Current.Index < 0 && b.current != nil {
			if slot, valid := sensorSlotForBubble(b.current.Index); valid && b.sensorOwner != 0 && b.sensorOwners[slot].enabled && b.sensorOwners[slot].owner == b.sensorOwner {
				withdrawalSource = resourcePointer(uint8(slot))
			}
		}
		if authority.Requested != nil {
			core.observeAuthoredTravelRequested(s, authority.Requested)
		}
		if authority.Current != nil {
			v := authority.Current.bubbleReference
			core.observeAuthoredTravelCurrent(s, v, authority.Requested)
			core.observeMissionPlayerSequenceCurrent(s, v.Index)
			core.observeRespawnRestrictionCurrent(s, v)
			if b.current == nil || b.current.Index != v.Index {
				// Seamless travel can replace Current without an intervening
				// withdrawal. Globals published before their destination loads
				// may still be absent from the native registry. Initialize the
				// committed slice from retained authority, even when its keys
				// were visited during an earlier preload.
				core.ClientSceneInitialized = false
				// The retained Moon capture resets the player sequence2→1
				// between cinematic9 and playable8, which share content ordinal1.
				// A scripted destination must await this playable manager's own
				// readiness instead of reusing the movie's Ready/Started report.
				if core.Role == SelectedAccountPrimaryStream && core.Story != nil && !core.Story.PlayerReadmission &&
					core.Startup != nil && core.Startup.CinematicKey != nil && core.Startup.PlayableRequested &&
					!core.Story.Started && v.Index == core.Startup.Playable.Index {
					delete(core.Senses, core.primaryPlayerSensorKey())
				}
				if core.missionCinematicLoadTarget(v.Index) {
					delete(core.Senses, core.primaryPlayerSensorKey())
				}
			}
			core.PhaseScenes.observeCurrent(v)
			b.setCurrent(&v)
			core.observeMissionSceneCurrent(s)
			if v.Index < 0 {
				// An explicit withdrawal retires this client's committed scene.
				// An omitted Current in a sparse update does not. Authored
				// visitation and retained mission state survive this boundary.
				core.ClientSceneInitialized = false
			}
		}
		if authority.Requested != nil {
			v := authority.Requested.bubbleReference
			b.requested = &v
			core.observeMissionPlayerSequenceRequested(s, v.Index)
		}
		if authority.Flags != nil {
			b.memberVersion = *authority.Flags
		}
		_, ownsCurrent := core.auxiliarySceneReference(&authority)
		if authority.Current != nil && core.Role != SelectedAccountPrimaryStream && !ownsCurrent {
			core.ClientSceneInitialized = false
			b.active = false
		}
		if authority.Current != nil && authority.Current.Index >= 0 && (core.Role == SelectedAccountPrimaryStream || ownsCurrent) {
			core.Globals.ReferenceIndex, core.Globals.ReferenceHash = authority.Current.Index, authority.Current.Hash
			var err error
			b.global, err = core.Globals.Marshal()
			if err != nil {
				unlock()
				return true, err
			}
		}
		state := authority.State
		if core.Story != nil {
			var reported int8
			if state != nil {
				reported = *state
			}
			observed := core.Story.observeWorldStage(authority, reported)
			// Mission phase retention must not invent a field in this wire delta.
			if state != nil {
				state = &observed
			}
		}
		b.localGroup = localGroup
		b.reconcileMembers(state)
		delta := towerMembership{Revision: max(core.Membership.Revision, b.revision) + 1, Groups: core.Membership.Groups, Members: append([]bubbleMember(nil), b.members...), Load: core.Membership.Load}
		delta.Slots[localGroup].Authority = &authority
		core.mergeMembership(delta)
		if loadTransition != nil {
			core.Publication.pending.load = loadTransition
		}
		if err := s.projectPublicMemberPeers(core, &delta); err != nil {
			unlock()
			return true, err
		}
		// Projection may change the descriptor, owner token or kind after
		// reconciliation. Suppress the member array only after comparing all
		// resulting fields against the immutable preceding snapshot. Members and
		// load share one presence bit. An owner replacement must also retain it.
		if sameBubbleMembers(beforeMembers, delta.Members) && bytes.Equal(beforeLoad, delta.Load) && delta.Owner == nil {
			delta.Members = nil
			delta.Load = nil
		}
		b.revision = delta.Revision
		if core.Membership.enableRequestedRecipients() {
			delta.Counters[2] = core.Membership.Counters[2]
		}
		sceneReference, committed := core.sceneReference(b)
		// Ordinary replication has a pending/prepare/flush lifetime. Scene
		// initialization and authored command changes retain their existing
		// coupled batch; shared strike publication has its own room owner.
		// Empty abdication can arrive while an auxiliary is only preloaded.
		// Keep its source release pending until this stream owns Current;
		// sparse readiness/foreign Current must not reacquire it. First preload
		// still has its independent unvisited-scene publication boundary.
		handoffReady := b.handoff && (core.Role == SelectedAccountPrimaryStream || committed)
		needsDestinationScene := core.Catalog != "" && sceneReference != nil && sceneReference.Index >= 0 &&
			(committed && !core.ClientSceneInitialized || !core.VisitedScenes[sceneReference.Index] || handoffReady)
		needsScene := core.Published && (needsDestinationScene ||
			core.Catalog == "" && sceneReference != nil && sceneReference.Index >= 0 && !b.active)
		if core.Published && needsDestinationScene && core.ownsPhaseScenePublication() && s.activity != nil {
			index := sceneReference.Index
			initialize := committed && !core.ClientSceneInitialized
			// The scene may wait for the old source's purge, then become
			// obsolete when Current is withdrawn. Its client authority delta
			// still needs replication (notably a separately reported Requested
			// and load handshake). Keep that demand in the common coordinator;
			// an immediate coupled scene publication reconciles it normally.
			core.Publication.stage(delta, nil)
			if loadTransition != nil {
				s.scheduleSelectedAccountPublication(ctx, core)
			}
			unlock()
			if err := s.sendOwnedPhaseScene(ctx, req, core, index, initialize); err != nil {
				return true, err
			}
			s.bubbleMu.Unlock()
			bubbleLocked = false
			return true, s.publishDestinationStartup(ctx)
		}
		var startupChanged bool
		if !needsScene && core.Catalog != "" && core.Catalog != "devils-lair" {
			b.advanceSensorClock(time.Now())
			startupChanged, err = core.advanceDestinationStartup(b.sensorSequence)
			if err != nil {
				unlock()
				return true, err
			}
			if !startupChanged {
				var globals []SelectedAccountResponse
				if core.Published {
					globals = []SelectedAccountResponse{
						NewSelectedAccountResponse(req.ServiceToken, SAGlobalActivityState, b.global),
						NewSelectedAccountResponse(req.ServiceToken, 2, core.World.Marshal()),
					}
				}
				if withdrawalSource != nil {
					core.Publication.stageWithdrawal(delta, globals, *withdrawalSource)
				} else {
					core.Publication.stage(delta, globals)
				}
				urgent := core.Publication.pending.urgent
				if !urgent {
					s.scheduleSelectedAccountPublication(ctx, core)
				}
				unlock()
				s.bubbleMu.Unlock()
				bubbleLocked = false
				if urgent {
					return true, s.flushSelectedAccountPublication(ctx, core)
				}
				return true, nil
			}
		}
		// Coupled scene/command batches keep their application boundary. The
		// shared immediate sender reconciles older pending membership fields.
		publishesGlobals := core.Published && core.Catalog != "" && (authority.Current != nil || authority.Requested != nil || authority.State != nil)
		rows := []SelectedAccountResponse{b.generatedResponse(req.ServiceToken, SAReplicateMembership, delta.marshal())}
		if core.Published && sceneReference != nil && sceneReference.Index >= 0 {
			if err := s.claimPublicScene(core, sceneReference.Index); err != nil {
				unlock()
				return true, err
			}
			if core.Catalog == "" && !b.active {
				// Publication can precede the client's scene construction. Native
				// 001de590 clears the new sensor stream's +614 gate; 001df644
				// ignores deltas until stream-start. Initialize the committed
				// scene once, independently of the earlier admission snapshot.
				var characters [20]uint64
				characters[0] = core.Join.Identity.CharacterKey
				scene, err := towerBubbleSensorSnapshot(sceneReference.Index, characters)
				if err != nil {
					unlock()
					return true, err
				}
				rows = append(rows, b.sceneResponses(req.ServiceToken, scene)...)
				b.snapshotSent = true
			}
			if needsDestinationScene {
				core.MissionClock = b.sensorSequence
				scene, err := core.buildDestinationSensorSnapshot(sceneReference.Index, true, committed && !core.ClientSceneInitialized)
				if err != nil {
					unlock()
					return true, err
				}
				if scene == nil {
					core.DeferredMissionSnapshot.coupled = true
					unlock()
					return true, nil
				}
				rows = append(rows, s.destinationSceneRowsLocked(req.ServiceToken, sceneReference.Index, committed, scene)...)
			}
			// Authored visitation and pre-load publication do not establish
			// initialization of resources loaded by the committed scene.
			if committed {
				core.ClientSceneInitialized = true
				b.active = true
			}
		}
		if publishesGlobals {
			rows = append(rows, b.generatedResponse(req.ServiceToken, SAGlobalActivityState, b.global), b.generatedResponse(req.ServiceToken, 2, core.World.Marshal()))
		}
		b.advanceSensorClock(time.Now())
		changed := startupChanged
		if !changed {
			changed, err = core.advanceDestinationStartup(b.sensorSequence)
		}
		if err != nil {
			unlock()
			return true, err
		}
		if changed && s.activity == nil {
			core.retainMissionSensorState(StorySensorKey{storyCommonRegistry, 16, 3}, core.Startup.Lifetime)
			records, err := core.Startup.records(false)
			if err != nil {
				unlock()
				return true, err
			}
			body, err := marshalSensorUpdates(records)
			if err != nil {
				unlock()
				return true, err
			}
			rows = append(rows, b.sensorResponse(req.ServiceToken, body))
		}
		if loadTransition != nil {
			s.scheduleSelectedAccountPublication(ctx, core)
		}
		unlock()
		var publicationErr error
		if publishAuthority != nil {
			publicationErr = publishAuthority(rows)
		} else {
			publicationErr = s.sendGeneratedAccountResponses(ctx, rows)
		}
		if publicationErr != nil {
			return true, publicationErr
		}
		s.bubbleMu.Unlock()
		bubbleLocked = false
		return true, s.publishDestinationStartup(ctx)
	case SAKind06:
		s.mu.Lock()
		destination := s.selectedCore != nil && s.selectedCore.Catalog != ""
		s.mu.Unlock()
		var rows []SelectedAccountResponse
		var err error
		if destination {
			rows, err = s.destinationCoreSensorFeedback(req)
		} else {
			rows, err = s.towerCoreSensorFeedback(req)
		}
		if err != nil {
			return true, err
		}
		if err := s.sendGeneratedAccountResponses(ctx, rows); err != nil {
			return true, err
		}
		return true, s.publishDestinationStartup(ctx)
	case SAActivityClientKeepaliveRequest:
		s.mu.Lock()
		if s.selectedCore != nil && s.selectedCore.PeerWithdrawn {
			s.mu.Unlock()
			return true, nil // Authenticated transport liveness, no gameplay status.
		}
		if s.ownsSensorIdle(s.sensorIdle) {
			s.mu.Unlock()
			return true, nil
		}
		status := newSelectedAccountMinimalStatusResponse(req)
		row := s.towerBubble.sensorResponse(req.ServiceToken, status.Body)

		s.mu.Unlock()
		return true, s.sendGeneratedAccountResponses(ctx, []SelectedAccountResponse{row})
	case SARefreshInspirations:
		if len(req.Body) != 4 {
			return true, fmt.Errorf("invalid inspiration refresh")
		}
		unknown00 := int32(binary.BigEndian.Uint32(req.Body) ^ 0x80000000)
		s.mu.Lock()
		if s.selectedCore != nil {
			s.selectedCore.InspirationRefresh = &unknown00
		}
		s.mu.Unlock()
		// The server currently owns no inspiration entries. Incident 2426
		// precedes this request in other captures and is not its result.
		return true, nil
	case SAClientIdentityUpdate:
		identity, err := ParseSelectedAccountJoinIdentity(req.Body)
		if err != nil {
			return true, err
		}
		s.mu.Lock()
		core := s.selectedCore
		if core == nil {
			s.mu.Unlock()
			return true, fmt.Errorf("identity update before admission")
		}
		previous := identity.ConnectionIdentity
		identity.ConnectionIdentity = core.Join.Identity.ConnectionIdentity
		if identity != core.Join.Identity {
			s.mu.Unlock()
			return true, fmt.Errorf("identity update changed admitted player")
		}
		identity.ConnectionIdentity = previous
		delta := towerMembership{Revision: core.Membership.Revision + 1, Groups: core.Membership.Groups}
		localGroup, ok := core.localMembershipGroup()
		if !ok {
			s.mu.Unlock()
			return true, fmt.Errorf("identity update has no unique admitted group")
		}
		delta.Slots[localGroup].Identity = identity.Marshal()
		core.mergeMembership(delta)
		row := s.towerBubble.generatedResponse(req.ServiceToken, SAReplicateMembership, delta.marshal())
		s.mu.Unlock()
		return true, s.sendGeneratedAccountResponses(ctx, []SelectedAccountResponse{row})
	case SAMembershipAcknowledgement:
		if len(req.Body) != 4 {
			return true, fmt.Errorf("invalid membership acknowledgement")
		}
		revision := binary.BigEndian.Uint32(req.Body)
		s.mu.Lock()
		core := s.selectedCore
		s.mu.Unlock()
		shared := false
		if core != nil && core.MissionGroup != nil {
			core.MissionGroup.mu.Lock()
			shared = len(core.MissionGroup.participants) > 1
			core.MissionGroup.mu.Unlock()
		}
		s.mu.Lock()
		if core != nil && s.selectedCore == core {
			limit := core.Membership.Revision
			if shared {
				limit = core.MembershipWireRevision
			}
			if revision > core.MembershipAcknowledged && revision <= limit {
				core.MembershipAcknowledged = revision
			}
		}
		s.mu.Unlock()
		return true, nil
	case SAConnectivityFailure, SAReportLagSwitch, SAConnectionQualityReport:
		// Informational client metrics do not change authoritative world state.
		return true, nil
	case SAHighWater:
		report, err := ParseSelectedAccountHighWater(req.Body)
		if err != nil {
			return true, err
		}
		s.mu.Lock()
		if s.selectedCore != nil {
			s.selectedCore.HighWater = &report
		}
		s.mu.Unlock()
		return true, nil
	case SAPeerLeaveRequest:
		if _, err := ParseSelectedAccountPeerLeaveBody(req.Body); err != nil {
			return true, err
		}
		s.mu.Lock()
		core := s.selectedCore
		s.mu.Unlock()
		return true, s.leaveSelectedAccount(ctx, core)
	case SAIncident:
		changed, err := s.destinationCoreIncident(req)
		if err != nil || !changed {
			return true, err
		}
		return true, s.sendOwnedCinematicState(ctx, req, false, "destination-state")
	case SAAllocateEntityIndices, SAFreeEntityIndices:
		return s.updateSelectedEntitySlots(ctx, req)
	case SAActivityClientRequestRefresh:
		if _, err := ParseActivityClientRefresh(req.Body); err != nil {
			return true, err
		}
		s.mu.Lock()
		if s.selectedCore != nil && s.selectedCore.PeerWithdrawn {
			s.mu.Unlock()
			return true, nil // The validated revision cannot refresh a retired scene.
		}
		destination := s.selectedCore != nil && s.selectedCore.Catalog != ""
		s.mu.Unlock()
		var rows []SelectedAccountResponse
		var err error
		if destination {
			rows, err = s.destinationCoreSensorSnapshot(req)
		} else {
			rows, err = s.towerCoreSensorSnapshot(req)
		}
		if err != nil {
			return true, err
		}
		return true, s.sendGeneratedAccountResponses(ctx, rows)
	case SASendClientHeartbeat:
		var build bapwire.ClientBuild
		if s.server != nil {
			build = s.server.clientBuild
		}
		if _, err := parseClientHeartbeat(req.Body, build); err != nil {
			return true, err
		}
		// This direct heartbeat publication has no surrounding story batch
		// owner. Retain its first primary burst with the existing baseline
		// receipt so a failed write cannot consume the initialization attempt.
		unlock, err := s.lockDestinationAdmission(req)
		if err != nil {
			return true, err
		}
		core := s.selectedCore
		if core != nil && core.PeerWithdrawn {
			unlock()
			return true, nil // Telemetry does not restore collectibles or startup.
		}
		if core != nil && !core.Published && core.Role == SelectedAccountPrimaryStream && core.Publication.loadBaseline == nil {
			core.Publication.loadBaseline = &selectedAccountPreparedPublication{}
		}
		rows, err := s.publishSelectedAccountCoreLocked(req.ServiceToken)
		if err == nil && core != nil && core.Published {
			if reference, _ := core.sceneReference(&s.towerBubble); reference != nil {
				changed := core.advancePublicCollectibles(s, reference.Index, time.Now())
				if demand := core.pendingMissionSnapshot(); demand != nil {
					demand.addFeedback(changed, false)
				} else if len(changed) > 0 {
					var feedback []SelectedAccountResponse
					feedback, err = s.destinationFeedbackRowsLocked(req.ServiceToken, changed, false)
					rows = append(rows, feedback...)
				}
			}
		}
		unlock()
		if err != nil {
			return true, err
		}
		if err := s.sendGeneratedAccountResponses(ctx, rows); err != nil {
			return true, err
		}
		return true, s.publishActivityPreparation(ctx)
	}
	s.mu.Lock()
	destination := s.selectedCore != nil && s.selectedCore.Catalog != ""
	s.mu.Unlock()
	if destination {
		return true, fmt.Errorf("unsupported generated destination request kind %#x", req.Kind)
	}
	// Ownership remains latched after departure or a Director selection change.
	// Unknown messages cannot select a captured phase for this stream.
	if handled, err := s.handleTowerBubble(ctx, req, 0, 0); handled || err != nil {
		return handled, err
	}
	return true, nil
}
