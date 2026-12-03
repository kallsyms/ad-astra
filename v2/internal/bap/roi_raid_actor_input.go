package bap

// Native F2 freshness receipts are consumed once for the whole original C06.
// Filtering a batch or asking separately for each encounter actor would change
// record indices or retire another actor's receipt before its handler sees it.
// This transient bundle lives only under the shared input/event lock; durable
// actor witnesses still belong to the reducer.
type roiRaidActorInputBatch struct {
	Session        *Session
	Core           *selectedAccountCore
	JoinGeneration uint64
	Admission      [32]byte
	LoadEpoch      byte
	Authority      map[StorySensorKey]ActorSensorState
	Committed      map[committedActorSenseKey]StorySenseRecord
}

func (activity *activityInstance) roiRaidCollectActorSenses(session *Session, update StorySenseUpdate) {
	session.mu.Lock()
	defer session.mu.Unlock()
	core := session.selectedCore
	if core == nil {
		return
	}
	authorities := make(map[StorySensorKey]missionSensorState)
	actors := make(map[StorySensorKey]ActorSensorState)
	for _, record := range update.Records {
		if record.Sensor.Variant != 2 {
			continue
		}
		if demand, published := activity.publishedStrikeCaptureAuthority(session, core, record.Sensor).(ActorSensorState); published {
			authorities[record.Sensor], actors[record.Sensor] = demand, demand
		}
	}
	setActivityExtension(&activity.extensions, &roiRaidActorInputBatch{
		Session: session, Core: core, JoinGeneration: session.resourceJoinGeneration,
		Admission: core.combatAdmissionIdentity, LoadEpoch: core.Load.Epoch,
		Authority: actors, Committed: core.committedStrikeActorSenses(update, authorities),
	})
}

func (activity *activityInstance) roiRaidActorSenses(session *Session) *roiRaidActorInputBatch {
	batch := getActivityExtension[roiRaidActorInputBatch](&activity.extensions)
	if batch == nil || batch.Session != session || session.closed.Load() {
		return nil
	}
	session.mu.Lock()
	defer session.mu.Unlock()
	if session.selectedCore != batch.Core || session.resourceJoinGeneration != batch.JoinGeneration ||
		batch.Core.combatAdmissionIdentity != batch.Admission || batch.Core.Load.Epoch != batch.LoadEpoch {
		return nil
	}
	return batch
}
