package bap

import "encoding/binary"

// Availability is passive receiver evidence. It neither grants a terminal nor
// updates the active mission actor while a checkpoint proposal holds gameplay.
type publishedActorAvailability struct {
	Generation, Sequence uint32
	Retired              bool
	BodyVitality         *uint64
}

func (observation publishedActorAvailability) eventData(name string) map[string]any {
	data := map[string]any{"name": name, "generation": observation.Generation,
		"authorityGeneration": observation.Generation, "sequence": observation.Sequence, "retired": observation.Retired}
	if observation.BodyVitality != nil {
		data["bodyVitality"] = *observation.BodyVitality
	}
	return data
}

// The session mutex is held. records contains only this batch's committed
// record/index identities, projected by committedStrikeActorSenses. Never
// reconstruct freshness from the script's actor sequence: a classified pending
// checkpoint intentionally prevents that script from accepting ordinary actors.
func (a *activityInstance) publishedStrikeActorAvailability(session *Session, scene resolvedStrikeScene,
	records map[committedActorSenseKey]StorySenseRecord) map[committedActorSenseKey]publishedActorAvailability {
	if session == nil || session.closed.Load() || a.retired || a.sockets[0] != session ||
		session.activity != a || session.restorationSocket != 1 {
		return nil
	}
	core, wire := session.selectedCore, session.restorationWire()
	if core == nil || !session.selectedCoreOwned || core.Role != SelectedAccountPrimaryStream ||
		core.Selection != a.selection || a.policy == nil || core.Catalog != a.policy.Catalog ||
		!core.Published || core.PeerWithdrawn || !core.ClientSceneInitialized ||
		wire.current == nil || wire.current.Index != scene.Index || wire.pendingScene != nil ||
		wire.handoff && !wire.purgeReceived || core.Load.Epoch != wire.sensorEpoch ||
		!authoredStrikeSceneMatches(core, wire.current, scene) || !missionAdmittedPlayerReady(core, wire) {
		return nil
	}
	identity := core.Join.Identity
	player, playerOwned := core.MissionAuthority[core.primaryPlayerSensorKey()].(missionPlayerState)
	if session.resourceJoin == nil || session.resourceJoin.Identity != identity ||
		core.Join.ServiceToken != binary.BigEndian.Uint64(session.serviceToken[:]) || identity.AccountKey == 0 || identity.CharacterKey == 0 ||
		core.PlayerCharacterKey != identity.CharacterKey || !playerOwned || player.CharacterKey != identity.CharacterKey {
		return nil
	}
	qualified := make(map[committedActorSenseKey]publishedActorAvailability)
	for occurrence, record := range records {
		binding, bound := scene.bindings[record.Sensor]
		if !bound || !binding.TrackActorAvailability || binding.sourceRole() != 1 || binding.Family != 2 {
			continue
		}
		published, owned := a.publishedStrikeCaptureAuthority(session, core, record.Sensor).(ActorSensorState)
		if !owned || !published.Enabled || published.Generation == nil || *published.Generation == 0 {
			continue
		}
		// The final highwater can be later than this record in one accepted
		// packet. Keep every committed occurrence so sparse body/retirement
		// deltas merge in packet order, without guessing omitted fields.
		latest := core.Senses[record.Sensor]
		if latest.LoadEpoch != wire.sensorEpoch || latest.Sequence < record.Sequence ||
			record.NativeFields[0] != uint64(*published.Generation) {
			continue
		}
		if _, accepted := actorVitalityData(record, published); !accepted {
			continue
		}
		observation := publishedActorAvailability{Generation: *published.Generation, Sequence: record.Sequence,
			Retired: record.NativeFields[10] != 0}
		if body, present := record.NativeFields[8]; present {
			observation.BodyVitality = &body
		}
		qualified[occurrence] = observation
	}
	return qualified
}
