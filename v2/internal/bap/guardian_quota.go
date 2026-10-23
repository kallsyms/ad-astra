package bap

import (
	"context"
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// These are exhausted finite spawn quotas, not kill or reward counters. The
// original May capture reports first-vandal [1] before voice21/music31, and
// Dock initial [1,1] before gating7. Initial_b is an independent, still-live
// cohort at that latter boundary. Alert/reference counts are not clear proof.
func (a *activityInstance) guardianQuotaInput(ctx context.Context, session *Session, update StorySenseUpdate) error {
	session.mu.Lock()
	core, wire := session.selectedCore, session.restorationWire()
	if core == nil || core.Guardian == nil || core.Selection != a.selection || !session.selectedCoreOwned ||
		!core.Published || !core.ClientSceneInitialized || core.PeerWithdrawn ||
		core.PendingMissionSceneLoad != nil || core.Load.GoalPhase != 0 || core.Publication.loadPending() ||
		wire.current == nil || wire.current.Ordinal < 0 || !wire.active || wire.pendingScene != nil ||
		wire.handoff && !wire.purgeReceived || !session.restorationSent["guardian-gameplay-current"] {
		session.mu.Unlock()
		return nil
	}
	player := core.Senses[core.primaryPlayerSensorKey()]
	if player.Sequence == 0 || player.PlayerState == nil || player.LoadEpoch != wire.sensorEpoch ||
		player.PlayerState.Core.ContentOrdinal != wire.current.Index>>3 ||
		!player.PlayerState.Core.Ready() || !player.PlayerState.Core.Started() {
		session.mu.Unlock()
		return nil
	}
	var key StorySensorKey
	var name string
	switch wire.current.Index {
	case 24:
		key, name = StorySensorKey{0xfc0e45a3, 1, 21}, "first-vandal"
	case 104:
		key, name = StorySensorKey{0x062dd95d, 1, 5}, "dock-initial"
	default:
		session.mu.Unlock()
		return nil
	}
	authority := map[StorySensorKey]missionSensorState{key: a.publishedStrikeCaptureAuthority(session, core, key)}
	accepted := core.committedStrikeSquadSenses(update, authority)
	demand, owned := authority[key].(SquadSensorState)
	join, epoch := session.resourceJoinGeneration, wire.sensorEpoch
	session.mu.Unlock()
	if !owned {
		return nil
	}
	for index, original := range update.Records {
		record, fresh := accepted[committedSquadSenseKey{original.Sensor, original.Sequence, index}]
		if !fresh || original.Sensor != key {
			continue
		}
		data, valid := squadPopulationData(record, demand)
		if !valid {
			continue
		}
		data["name"] = name
		id := fmt.Sprintf("guardian-quota/%d/%d/%s/%d", join, epoch, name, record.Sequence)
		if err := a.game.Dispatch(ctx, game.Event{ID: id, Type: "guardian.quota", Data: data}); err != nil {
			return err
		}
	}
	return nil
}
