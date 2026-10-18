package bap

import (
	"context"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Scene observation belongs to one admitted primary manager, its actual
// Current occurrence and its native reset epoch. The shared script sceneEpoch
// cannot identify that occurrence: another participant can legitimately move
// the shared scene while this manager remains in its previous bubble.
type missionSceneObservation struct {
	session     *Session
	generation  uint64
	identity    SelectedAccountJoinIdentity
	service     uint64
	selection   DirectorSelection
	catalog     string
	occurrence  uint64
	sensorEpoch byte
	index       int32
}

type missionScenePlayerReadiness struct {
	observation     missionSceneObservation
	after           uint32
	consumed        uint32
	receivedCurrent bool
}

// The actual Current boundary owns this floor, not a B0/scene constructor.
// An excursion and return cannot borrow a predeparture F12 still in Senses.
// Only the existing exact early-arrival proof can carry a report received
// before Current, including a receipt-qualified restarted sequence domain.
func (core *selectedAccountCore) observeMissionSceneCurrent(s *Session) {
	wire := s.restorationWire()
	if core.Role != SelectedAccountPrimaryStream || core.Catalog == "" || wire.current == nil {
		return
	}
	observation := core.currentMissionSceneObservation(s, wire)
	previous := core.missionSceneReadiness
	if previous != nil && previous.receivedCurrent && previous.observation == observation {
		return // Duplicate Current cannot raise the floor past one-shot Started.
	}
	player := core.Senses[core.primaryPlayerSensorKey()]
	floor, consumed := uint32(0), uint32(0)
	if previous != nil && previous.observation.sensorEpoch == observation.sensorEpoch && player.LoadEpoch == observation.sensorEpoch {
		floor, consumed = player.Sequence, previous.consumed
	}
	arrival := core.respawnRestrictionArrival
	if arrival.owns(s, core) && !arrival.used && arrival.current != nil && *arrival.current == *wire.current &&
		player.LoadEpoch == arrival.epoch && player.Sequence >= arrival.sequence && player.PlayerState != nil &&
		player.PlayerState.Core.ContentOrdinal == arrival.ordinal {
		floor = arrival.floor
		if floor == 0 {
			consumed = 0 // The written scripted load established a new manager.
		}
	}
	core.missionSceneReadiness = &missionScenePlayerReadiness{observation: observation, after: floor, consumed: consumed, receivedCurrent: true}
}

// Direct adapter construction has an existing initialized-Current contract.
// Actual protocol Current changes use the boundary above. A native reset can
// keep Current unchanged, so a new local epoch also gets its own floor here.
func (core *selectedAccountCore) missionScenePlayerFresh(observation missionSceneObservation, player StorySenseRecord) bool {
	ready := core.missionSceneReadiness
	if ready == nil || ready.observation != observation {
		floor := uint32(0)
		received := ready != nil && ready.receivedCurrent
		if received && ready.observation.sensorEpoch == observation.sensorEpoch {
			floor = ready.consumed
		}
		ready = &missionScenePlayerReadiness{observation: observation, after: floor, consumed: floor, receivedCurrent: received}
		core.missionSceneReadiness = ready
	}
	return player.Sequence > ready.after
}

// Resume is a separate, explicit reconstruction demand. Its readiness floor
// is captured before the script dispatch: a one-shot Started received during
// that dispatch must remain usable. New/unobserved native admissions already
// have their own arrival proof and need no additional report or floor.
type missionSceneRestoreDemand struct {
	core        *selectedAccountCore
	observation missionSceneObservation
	after       uint32
}

func (a *activityInstance) resumeMissionScene(ctx context.Context, event game.Event) error {
	demand := a.prepareMissionSceneRestore()
	seen, err := a.game.EventSeen(ctx, event.ID)
	if err != nil || seen {
		return err
	}
	if err := a.game.Dispatch(ctx, event); err != nil {
		return err
	}
	a.commitMissionSceneRestore(demand)
	return nil
}

func (a *activityInstance) prepareMissionSceneRestore() *missionSceneRestoreDemand {
	s := a.sockets[0]
	if s == nil || s.closed.Load() {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	core, wire := s.selectedCore, s.restorationWire()
	if core == nil || core.PeerWithdrawn || wire.current == nil || wire.current.Index < 0 ||
		core.missionSceneObservation == nil {
		return nil
	}
	observation := core.currentMissionSceneObservation(s, wire)
	if *core.missionSceneObservation != observation {
		return nil
	}
	return &missionSceneRestoreDemand{core: core, observation: observation,
		after: core.Senses[core.primaryPlayerSensorKey()].Sequence}
}

func (a *activityInstance) commitMissionSceneRestore(demand *missionSceneRestoreDemand) {
	if demand == nil {
		return
	}
	s := demand.observation.session
	s.mu.Lock()
	defer s.mu.Unlock()
	core, wire := s.selectedCore, s.restorationWire()
	if a.sockets[0] != s || s.closed.Load() || core != demand.core || core.PeerWithdrawn ||
		wire.current == nil || wire.current.Index < 0 ||
		core.currentMissionSceneObservation(s, wire) != demand.observation {
		return
	}
	core.missionSceneRestore = demand
}

// Session.mu is held. Production Current admission already observes this
// reference; observing it again is idempotent, including duplicate C15 reports.
func (core *selectedAccountCore) currentMissionSceneObservation(s *Session, wire *towerBubbleState) missionSceneObservation {
	core.PhaseScenes.observeCurrent(*wire.current)
	return missionSceneObservation{session: s, generation: s.resourceJoinGeneration,
		identity: core.Join.Identity, service: core.Join.ServiceToken,
		selection: core.Selection, catalog: core.Catalog,
		occurrence: core.PhaseScenes.occurrence, sensorEpoch: wire.sensorEpoch,
		index: wire.current.Index}
}

// The activity event lock serializes scene Dispatch with checkpoint resets and
// primary replacement. Current reports on this primary are processed in order.
// Still revalidate the exact manager before retaining the consumed occurrence;
// a retired owner cannot consume a replacement's or a later Current's arrival.
func (s *Session) commitMissionSceneObservation(core *selectedAccountCore, observation missionSceneObservation) {
	s.mu.Lock()
	defer s.mu.Unlock()
	wire := s.restorationWire()
	if s.closed.Load() || s.selectedCore != core || core.PeerWithdrawn || wire.current == nil ||
		wire.current.Index < 0 || core.currentMissionSceneObservation(s, wire) != observation {
		return
	}
	core.missionSceneObservation = &observation
	core.missionSceneRestore = nil
	if ready := core.missionSceneReadiness; ready != nil && ready.observation == observation {
		ready.consumed = core.Senses[core.primaryPlayerSensorKey()].Sequence
	}
}
