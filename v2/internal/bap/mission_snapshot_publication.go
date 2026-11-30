package bap

import (
	"context"
	"maps"
)

// This is publication demand, not a snapshot prepared ahead of its effects.
// Session.mu protects it. A later request for a different scene supersedes the
// old placement; repeated requests preserve reset/initialization requirements.
type missionSnapshotDemand struct {
	scene                        int32
	sceneRequested               bool
	reset, initialize            bool
	initial, coupled             bool
	guardian, guardianLoad       bool
	city, cityLoad               bool
	destination, destinationLoad bool
	feedback                     map[StorySensorKey]int32
	startup                      bool
	phaseScene                   bool
}

func (d *missionSnapshotDemand) clone() *missionSnapshotDemand {
	if d == nil {
		return nil
	}
	copy := *d
	copy.feedback = maps.Clone(d.feedback)
	return &copy
}

func (d *missionSnapshotDemand) addFeedback(keys map[StorySensorKey]int32, startup bool) {
	if len(keys) != 0 && d.feedback == nil {
		d.feedback = make(map[StorySensorKey]int32)
	}
	maps.Copy(d.feedback, keys)
	d.startup = d.startup || startup
}

// A failed frozen publication still owns these obligations. Newer scene and
// key requests win, while independent activity-wide demands remain pending.
func (d *missionSnapshotDemand) retainEarlier(earlier *missionSnapshotDemand) {
	if earlier == nil {
		return
	}
	if earlier.sceneRequested {
		if !d.sceneRequested {
			d.scene, d.sceneRequested = earlier.scene, true
		}
		if d.scene == earlier.scene {
			d.reset = d.reset || earlier.reset
			d.initialize = d.initialize || earlier.initialize
			d.coupled = d.coupled || earlier.coupled
		}
	}
	d.initial = d.initial || earlier.initial
	d.guardian = d.guardian || earlier.guardian
	d.guardianLoad = d.guardianLoad || earlier.guardianLoad
	d.city = d.city || earlier.city
	d.cityLoad = d.cityLoad || earlier.cityLoad
	d.destination = d.destination || earlier.destination
	d.destinationLoad = d.destinationLoad || earlier.destinationLoad
	d.startup = d.startup || earlier.startup
	d.phaseScene = d.phaseScene || earlier.phaseScene
	for key, scene := range earlier.feedback {
		if _, newer := d.feedback[key]; !newer {
			d.addFeedback(map[StorySensorKey]int32{key: scene}, false)
		}
	}
}

func (core *selectedAccountCore) pendingMissionSnapshot() *missionSnapshotDemand {
	if !core.MissionPublishing || core.StoryRecovery != nil && !core.StoryRecovery.receipt.written.Load() {
		return nil
	}
	if core.DeferredMissionSnapshot == nil {
		core.DeferredMissionSnapshot = &missionSnapshotDemand{}
	}
	return core.DeferredMissionSnapshot
}

func (core *selectedAccountCore) deferMissionSnapshot(index int32, reset, initialize bool) bool {
	demand := core.pendingMissionSnapshot()
	if demand == nil {
		return false
	}
	if !demand.sceneRequested || demand.scene != index {
		demand.scene = index
		demand.reset, demand.initialize, demand.coupled = false, false, false
	}
	demand.sceneRequested = true
	demand.reset = demand.reset || reset
	demand.initialize = demand.initialize || initialize
	return true
}

func (a *activityInstance) flushStorySnapshots(ctx context.Context, owner *storyDeliveryOwner) error {
	s := owner.target
	for {
		unlockGroups := lockStoryPublicationGroups(owner.guards)
		s.mu.Lock()
		if s.selectedCore != owner.core || s.resourceJoinGeneration != owner.generation || s.closed.Load() {
			s.mu.Unlock()
			unlockGroups()
			return errStoryStreamPending
		}
		core := owner.core
		for _, guard := range owner.guards {
			if err := validateStoryPublicationGuardWithGroupLocked(guard, s, core); err != nil {
				s.mu.Unlock()
				unlockGroups()
				return err
			}
		}
		unlockGroups()
		owner.advanceWrittenSnapshot()
		// Builders run under this lock; publication ownership remains held while
		// the resulting frozen batch waits for its writer.
		core.MissionPublishing = false
		if owner.snapshot == nil && core.DeferredMissionSnapshot != nil {
			demand := core.DeferredMissionSnapshot
			wire := s.restorationWire()
			awaitingCurrent := core.ResumedMission && wire.current == nil && core.PhaseScenes.current.Index >= 0
			if demand.phaseScene && (wire.handoff && !wire.purgeReceived || awaitingCurrent) {
				// Current can precede the old source's purge. Keep typed scene
				// demand until the existing entity lifecycle permits reacquisition.
				core.MissionPublishing = true
				s.mu.Unlock()
				return nil
			}
			var rows []SelectedAccountResponse
			var err error
			var cinematic *cinematicStatePublication
			var scenePublication *missionScenePublication
			if demand.initial {
				rows, err = s.publishSelectedAccountCoreLocked(s.serviceToken)
			}
			if err == nil && demand.sceneRequested && demand.phaseScene {
				scenePublication, err = s.prepareOwnedPhaseScene(demand)
				if err == nil && scenePublication != nil {
					rows = append(rows, scenePublication.rows...)
				}
			}
			if err == nil && demand.sceneRequested && !demand.phaseScene && (!demand.initial || demand.coupled) {
				body, buildErr := core.buildDestinationSensorSnapshot(demand.scene, demand.reset, demand.initialize)
				err = buildErr
				if err == nil {
					b := s.restorationWire()
					var globals []byte
					if demand.coupled {
						globals, err = core.Globals.Marshal()
						if err == nil {
							rows = append(rows, b.generatedResponse(s.serviceToken, SAReplicateMembership, core.Membership.marshal()))
						}
					}
					if err == nil {
						_, committed := core.sceneReference(b)
						if demand.reset {
							rows = append(rows, s.destinationSceneRowsLocked(s.serviceToken, demand.scene, committed, body)...)
						} else {
							rows = append(rows, b.sensorResponse(s.serviceToken, body))
						}
						if demand.coupled {
							rows = append(rows, b.generatedResponse(s.serviceToken, SAGlobalActivityState, globals), b.generatedResponse(s.serviceToken, 2, core.World.Marshal()))
							if committed {
								core.ClientSceneInitialized, b.active = true, true
							}
						}
					}
				}
			}
			if err == nil && demand.guardian {
				cinematic, err = s.prepareGuardianStatePublication(s.serviceToken, demand.guardianLoad)
				if err == nil {
					rows = append(rows, cinematic.rows...)
					*s.restorationWire() = cinematic.wire
				}
			}
			if err == nil && demand.city {
				cinematic, err = s.prepareCityStatePublication(s.serviceToken, demand.cityLoad)
				if err == nil {
					rows = append(rows, cinematic.rows...)
					*s.restorationWire() = cinematic.wire
				}
			}
			if err == nil && demand.destination {
				cinematic, err = s.prepareDestinationStatePublication(s.serviceToken, demand.destinationLoad)
				if err == nil {
					rows = append(rows, cinematic.rows...)
					*s.restorationWire() = cinematic.wire
				}
			}
			if err == nil {
				// Only rows actually prepared from current authority cover demand.
				// An initial request can already be satisfied and produce no rows.
				covered := map[StorySensorKey]bool{}
				for _, row := range rows {
					if row.RowKind != SASensorAuthUpdate {
						continue
					}
					parsed, parseErr := parseSensorInitializationRecords(row.Body)
					if parseErr != nil {
						err = parseErr
						break
					}
					for _, record := range parsed.Records {
						covered[record.Key] = true
					}
				}
				feedback := maps.Clone(demand.feedback)
				for key := range feedback {
					if covered[key] {
						delete(feedback, key)
					}
				}
				startupPending := demand.startup
				if startupPending && core.Startup != nil {
					startup, buildErr := core.Startup.records(false)
					if buildErr != nil {
						err = buildErr
					}
					startupPending = false
					for key := range startup {
						startupPending = startupPending || !covered[key]
					}
				}
				if err == nil {
					extra, buildErr := s.destinationFeedbackRowsLocked(s.serviceToken, feedback, startupPending)
					err = buildErr
					rows = append(rows, extra...)
				}
			}
			if err != nil {
				core.MissionPublishing = true
				s.mu.Unlock()
				return err
			}
			// Initial publication can already be satisfied by a replacement's
			// baseline. Clear that demand without manufacturing a write receipt.
			if len(rows) != 0 {
				receipt := &missionPublicationReceipt{core: core, generation: owner.generation, guards: append([]storyPublicationGuard(nil), owner.guards...)}
				for i := range rows {
					if scenePublication == nil && rows[i].missionPublication != nil {
						scenePublication = rows[i].missionPublication.scene
					}
					rows[i].missionPublication = receipt
				}
				var after map[StorySensorKey]missionSensorState
				if scenePublication != nil {
					if owner.baseline == nil {
						owner.baseline = make(map[StorySensorKey]missionSensorState)
					}
					for key := range scenePublication.states {
						if _, exists := owner.baseline[key]; !exists {
							owner.baseline[key] = core.MissionAuthority[key]
						}
					}
					receipt.scene = scenePublication
					receipt.commitStates = scenePublication.states
					receipt.events = scenePublication.events
					after = scenePublication.states
				}
				if cinematic != nil {
					if owner.baseline == nil {
						owner.baseline = make(map[StorySensorKey]missionSensorState)
					}
					for key := range cinematic.states {
						if _, exists := owner.baseline[key]; !exists {
							owner.baseline[key] = cinematic.baseline[key]
						}
					}
					if demand.city || demand.destination {
						if demand.city {
							core.bindCityPublicationObservations(cinematic)
						}
						if receipt.commitStates == nil {
							receipt.commitStates = make(map[StorySensorKey]missionSensorState)
						}
						maps.Copy(receipt.commitStates, cinematic.states)
					} else {
						core.retainMissionSensorStates(cinematic.states)
						core.bindGuardianPublicationObservations(cinematic)
					}
					if cinematic.membership != nil {
						core.Membership = *cinematic.membership
					}
					receipt.clock = cinematic.clock
					receipt.cinematicObservations = cinematic.observations
					receipt.events = append(receipt.events, cinematic.events...)
					receipt.cityNext = cinematic.cityNext
					receipt.destinationLoad = cinematic.destinationLoad
					if after == nil {
						after = make(map[StorySensorKey]missionSensorState)
					}
					maps.Copy(after, cinematic.states)
				}
				owner.snapshot = &storyDeliveryBatch{rows: rows, receipt: receipt, after: after}
				owner.snapshotDemand = demand.clone()
			}
			core.DeferredMissionSnapshot = nil
		}
		batch := owner.snapshot
		core.MissionPublishing = batch != nil
		if batch == nil && s.ownsSensorIdle(s.sensorIdle) {
			s.scheduleSensorIdle(s.sensorIdle)
		}
		s.mu.Unlock()
		if batch == nil {
			return nil
		}

		if err := s.sendFrozenStoryBatch(ctx, batch); err != nil {
			return err
		}

	}
}
