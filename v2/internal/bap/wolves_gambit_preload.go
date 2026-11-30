package bap

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
)

const wolvesGambitPreloadPrefix = "wolves220/passive-public-gate-preload/"

const wolvesGambitPublicGateRegistry uint32 = 0x726e51de

const wolvesGambitPublicGateName = "vex_infinity_portal_gate"

// Config80ff54ae binds the current map28 gate to vex_warp_ruins_gate through
// placement80ffa064/ordinal0/80aad787. Future map2's four nutblocks are not
// allocated in the native current registry and cannot open this public gate.
// Target1 uses the existing device motion command; its effect remains native.
func wolvesGambitPublicGateConstructors() []storySensorCommand {
	return []storySensorCommand{{Role: 1, Registry: wolvesGambitPublicGateRegistry, Name: wolvesGambitPublicGateName, Family: 4,
		State: ObjectInitialState{Enabled: true, Arguments: []ObjectInitialArgument{{Fields: &ObjectArgumentFields{
			Channel0Revision: 1, Channel0Target: 1, Channel2Revision: 1,
		}}}}}}
}

// Actual map2 admission retains its four independently authored local doors.
func wolvesGambitDoorConstructors() []storySensorCommand {
	commands := make([]storySensorCommand, 0, len(wolvesGambitRuinsDoors))
	for _, name := range wolvesGambitRuinsDoors {
		commands = append(commands, storySensorCommand{Role: 1, Registry: wolvesRuins, Name: name, Family: 4,
			State: ObjectInitialState{Enabled: true, Arguments: []ObjectInitialArgument{{Fields: &ObjectArgumentFields{
				Channel0Revision: 1, Channel0Target: 1, Channel2Revision: 1,
			}}}}})
	}
	return commands
}

func wolvesGambitDoorKeys() [1]StorySensorKey {
	return [1]StorySensorKey{{wolvesGambitPublicGateRegistry, 4, 0}}
}

// All fields are captured once before preparation. A replacement may recover
// its normal baseline, but may not borrow this source's requested activation.
type wolvesGambitDoorPreloadScope struct {
	session           *Session
	core              *selectedAccountCore
	generation        uint64
	account           uint64
	character         uint64
	token             [8]byte
	requestGeneration byte
	current           bubbleReference
	requested         bubbleReference
	before            [1]missionSensorState
}

func (scope wolvesGambitDoorPreloadScope) validateStoryPublication(s *Session, core *selectedAccountCore) error {
	if s != scope.session || core != scope.core || s.resourceJoinGeneration != scope.generation ||
		!wolvesGambitPreloadAdmission(s, core) || core.Join.Identity.AccountKey != scope.account ||
		core.Join.Identity.CharacterKey != scope.character || s.serviceToken != scope.token ||
		core.Story == nil || core.Story.RequestGeneration != scope.requestGeneration {
		return errStoryPublicationScope
	}
	wire := s.restorationWire()
	if wire.current == nil || wire.requested == nil || *wire.current != scope.current || *wire.requested != scope.requested ||
		!wolvesGambitPreloadSourceReady(core, wire) {
		return errStoryPublicationScope
	}
	return nil
}

// Caller holds Session.mu. Normal handleGeneratedStory already authenticated
// this request and validated its catalog references before invoking the adapter.
func wolvesGambitPreloadAdmission(s *Session, core *selectedAccountCore) bool {
	return s.resourceServiceOwned && wolvesGambitPreloadIdentity(s, core)
}

func wolvesGambitPreloadIdentity(s *Session, core *selectedAccountCore) bool {
	return core != nil && !s.closed.Load() && s.selectedCoreOwned && s.restorationSocket == 1 &&
		core.Role == SelectedAccountPrimaryStream && core.Catalog == "wolves-gambit" && core.Selection == wolvesGambitSelection &&
		s.resourceJoin != nil && s.resourceJoinGeneration != 0 && core.Join.Identity.AccountKey != 0 &&
		core.Join.Identity.CharacterKey != 0 && core.PlayerCharacterKey == core.Join.Identity.CharacterKey &&
		s.resourceJoin.Identity == core.Join.Identity && s.resourceJoin.ServiceToken == core.Join.ServiceToken
}

func wolvesGambitPreloadSourceReady(core *selectedAccountCore, wire *towerBubbleState) bool {
	if !core.Published || !core.ClientSceneInitialized || core.PeerWithdrawn || core.PendingMissionSceneLoad != nil ||
		core.Load.GoalPhase != 0 || core.Publication.loadPending() || !wire.active || wire.pendingScene != nil ||
		wire.handoff && !wire.purgeReceived || core.Story == nil || !core.Story.Ready || !core.Story.Started {
		return false
	}
	player := core.Senses[core.primaryPlayerSensorKey()]
	life, playing := core.MissionAuthority[core.lifetimeSensorKey()].(ActivityLifetimeState)
	owned, bound := core.MissionAuthority[core.primaryPlayerSensorKey()].(missionPlayerState)
	return playing && life.Phase == ActivityLifetimePlaying && life.MapBubble == 28 &&
		bound && owned.CharacterKey == core.Join.Identity.CharacterKey && player.Sequence > 0 && player.PlayerState != nil &&
		player.PlayerState.Core.ContentOrdinal == 28 && player.PlayerState.Core.Ready() && player.PlayerState.Core.Started()
}

func wolvesGambitPreloadInput(ordinary func(context.Context, *activityInstance, *Session, SelectedAccountRequest) error) func(context.Context, *activityInstance, *Session, SelectedAccountRequest) error {
	return func(ctx context.Context, activity *activityInstance, session *Session, request SelectedAccountRequest) error {
		if !activity.wolvesGambitPreloadRequest(session, request) {
			return ordinary(ctx, activity, session, request)
		}
		if err := activity.cancelWolvesGambitPreload(session); err != nil {
			return err
		}
		if err := ordinary(ctx, activity, session, request); err != nil {
			return err
		}
		return activity.publishWolvesGambitPreload(ctx, session, request)
	}
}

func (a *activityInstance) wolvesGambitPreloadProducer(session *Session) bool {
	if !a.wolvesGambitPreloadActivity(session) {
		return false
	}
	session.mu.Lock()
	defer session.mu.Unlock()
	return wolvesGambitPreloadAdmission(session, session.selectedCore)
}

func (a *activityInstance) wolvesGambitPreloadActivity(session *Session) bool {
	if a.game == nil || session == nil || a.retired || a.sockets[0] != session || session.activity != a || a.selection != wolvesGambitSelection {
		return false
	}
	snapshot := a.game.Snapshot()
	if snapshot.ID != a.id || snapshot.Owner != a.owner || snapshot.Activity != "wolves-gambit" ||
		snapshot.ActivityHash != wolvesGambitSelection.ActivityHash {
		return false
	}
	return true
}

type wolvesGambitDoorPreload struct {
	id    string
	scope wolvesGambitDoorPreloadScope
}

func (a *activityInstance) wolvesGambitPreloadRequest(session *Session, request SelectedAccountRequest) bool {
	if !a.wolvesGambitPreloadProducer(session) {
		return false
	}
	session.mu.Lock()
	defer session.mu.Unlock()
	return request.ServiceToken == session.serviceToken
}

// Called under the activity lock, before ordinary reconciliation. Retain the
// original gate baseline even after successful delivery, so request withdrawal
// cannot leave speculative authority behind. Actual map2 initialization wins.
func (a *activityInstance) cancelWolvesGambitPreload(session *Session) error {
	active := getActivityExtension[wolvesGambitDoorPreload](&a.extensions)
	if active == nil || !a.wolvesGambitPreloadActivity(session) {
		return nil
	}
	session.mu.Lock()
	core := session.selectedCore
	// Losing this already-admitted source's service lease retires its own
	// speculative work. It cannot create authority or cancel another producer.
	pastSource := session == active.scope.session && core == active.scope.core &&
		session.resourceJoinGeneration == active.scope.generation && session.serviceToken == active.scope.token &&
		wolvesGambitPreloadIdentity(session, core)
	if !wolvesGambitPreloadAdmission(session, core) && !pastSource {
		session.mu.Unlock()
		return nil
	}
	if core.Join.Identity.AccountKey != active.scope.account || core.Join.Identity.CharacterKey != active.scope.character {
		session.mu.Unlock()
		return nil
	}
	valid := active.scope.validateStoryPublication(session, core) == nil
	session.mu.Unlock()
	if valid {
		return nil
	}
	plan := a.storyPending[active.id]
	if plan != nil {
		for _, batch := range plan.batches {
			batch.receipt.retired.Store(true)
		}
		owner := plan.owners[1]
		if owner.recovery != nil {
			owner.recovery.receipt.retired.Store(true)
		}
		if owner.snapshot != nil {
			owner.snapshot.receipt.retired.Store(true)
		}
	}
	session.mu.Lock()
	if session.selectedCore == core {
		wire := session.restorationWire()
		if wire.current == nil || wire.current.Index != 16 {
			for i, key := range wolvesGambitDoorKeys() {
				if active.scope.before[i] == nil {
					delete(core.MissionAuthority, key)
				} else {
					core.MissionAuthority[key] = active.scope.before[i]
				}
			}
		}
		if plan != nil {
			owner := plan.owners[1]
			if owner.core == core && owner.target == session {
				if core.StoryRecovery == owner.recovery {
					core.StoryRecovery = nil
				}
				// Preserve deferred demand; normal reconciliation may publish it
				// after this speculative gate state has been removed.
				if owner.snapshotDemand != nil {
					if core.DeferredMissionSnapshot == nil {
						core.DeferredMissionSnapshot = owner.snapshotDemand.clone()
					} else {
						core.DeferredMissionSnapshot.retainEarlier(owner.snapshotDemand)
					}
				}
				core.MissionPublishing = false
			}
		}
	}
	session.mu.Unlock()
	delete(a.storyPending, active.id)
	clearActivityExtension[wolvesGambitDoorPreload](&a.extensions)
	return nil
}

func (a *activityInstance) publishWolvesGambitPreload(ctx context.Context, session *Session, request SelectedAccountRequest) error {
	if !a.wolvesGambitPreloadRequest(session, request) {
		return nil
	}
	state := a.game.Snapshot().State
	if state["scene"] != "route-28" || state["phase"] != "ruins-approach" || state["completed"] == true || state["interrupted"] == true {
		return nil
	}
	session.mu.Lock()
	core, wire := session.selectedCore, session.restorationWire()
	valid := wolvesGambitPreloadAdmission(session, core) && wolvesGambitPreloadSourceReady(core, wire) &&
		wire.current != nil && wire.current.Index == 224 && wire.current.Ordinal == 224 && wire.current.Hash == 0x0385bdb2 && wire.current.Kind == 0 && wire.current.Mode == 0 &&
		wire.requested != nil && *wire.requested == (bubbleReference{Ordinal: 16, Index: 16, Hash: 0x575c33a4, Kind: 0, Mode: 0})
	if !valid {
		session.mu.Unlock()
		return nil
	}
	scope := wolvesGambitDoorPreloadScope{session: session, core: core, generation: session.resourceJoinGeneration,
		account: core.Join.Identity.AccountKey, character: core.Join.Identity.CharacterKey, token: session.serviceToken,
		requestGeneration: core.Story.RequestGeneration, current: *wire.current, requested: *wire.requested}
	id := fmt.Sprintf("%s%p/%d/%d", wolvesGambitPreloadPrefix, core, session.resourceJoinGeneration, core.MissionClock)
	preload := getActivityExtension[wolvesGambitDoorPreload](&a.extensions)
	if preload != nil {
		id = preload.id
	}
	if plan := a.storyPending[id]; plan != nil {
		session.mu.Unlock()
		return a.projectStoryCommands(ctx, id, nil)
	}
	if core.MissionPublishing || len(a.storyPending) != 0 {
		session.mu.Unlock()
		return errStoryStreamPending
	}
	opened := true
	for i, key := range wolvesGambitDoorKeys() {
		prior := core.MissionAuthority[key]
		object, present := prior.(ObjectInitialState)
		if prior != nil && !present {
			session.mu.Unlock()
			return fmt.Errorf("passive door has a foreign authority type")
		}
		if present {
			// Retain a deep immutable prepublication value, including omissions.
			blob, err := json.Marshal(object)
			if err != nil {
				session.mu.Unlock()
				return err
			}
			var copy ObjectInitialState
			if err := json.Unmarshal(blob, &copy); err != nil {
				session.mu.Unlock()
				return err
			}
			scope.before[i] = copy
		}
		motion := false
		for _, argument := range object.Arguments {
			motion = motion || argument.Fields != nil && argument.Fields.Channel2Revision > 0 && argument.Fields.Channel2Target == 1
		}
		opened = opened && present && object.Enabled && motion
	}
	session.mu.Unlock()
	if opened {
		return nil
	}
	if preload == nil {
		preload = &wolvesGambitDoorPreload{id: id, scope: scope}
		setActivityExtension(&a.extensions, preload)
	}
	commands := wolvesGambitPublicGateConstructors()
	commands = append(commands, storySensorCommand{Role: 1, Registry: wolvesGambitPublicGateRegistry, Name: wolvesGambitPublicGateName, Family: 4,
		DeviceTargets: []DeviceChannelTarget{{Channel: objectDeviceMotionChannel, Target: 1}}})
	for i := range commands {
		commands[i].PublicationGuard = preload.scope
	}
	err := a.projectStoryCommands(ctx, id, commands)
	if errors.Is(err, errStoryPublicationScope) {
		return a.cancelWolvesGambitPreload(session)
	}
	return err
}
