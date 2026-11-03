package bap

import (
	"context"
	"strings"
	"time"
)

type guardianMissionState struct {
	weaponDeliveryPending bool
	MovieKeys             [3]StorySensorKey
	Movie                 int
	Started               map[StorySensorKey]bool
	LastIncident          map[StorySensorKey]uint32
	PlayableRequested     bool
	Gameplay              bool
	observed              map[StorySensorKey]observedCinematicState
	nextObservation       uint64
	completionPending     bool
	completionPublished   bool
}

type observedCinematicState struct {
	state     missionSensorState
	revision  uint64
	lifecycle cinematicLifecycle
	// Retained only after a typed activation was bound into a frozen batch.
	// A partial failed write can still cause a valid client Ended incident.
	activationKnown bool
	activation      int32
}

func (core *selectedAccountCore) guardianObservedState(key StorySensorKey) missionSensorState {
	if observed, exists := core.Guardian.observed[key]; exists {
		return observed.state
	}
	return core.MissionAuthority[key]
}

func (core *selectedAccountCore) observeGuardianState(key StorySensorKey, state missionSensorState) {
	previous := core.Guardian.observed[key]
	if movie, ok := core.MissionAuthority[key].(CinematicSensorState); ok && movie.Unknown08 && !previous.activationKnown {
		previous.activationKnown, previous.activation = true, movie.Unknown00
	}
	if core.Guardian.observed == nil {
		core.Guardian.observed = make(map[StorySensorKey]observedCinematicState)
	}
	core.Guardian.nextObservation++
	next := observedCinematicState{state: state, revision: core.Guardian.nextObservation, lifecycle: core.cinematicLifecycle[key]}
	if _, ok := state.(CinematicSensorState); ok && next.lifecycle == cinematicStopping {
		next.activationKnown, next.activation = previous.activationKnown, previous.activation
	}
	core.Guardian.observed[key] = next
}

func (core *selectedAccountCore) acknowledgeGuardianObservations(revisions map[StorySensorKey]uint64) {
	if core.Guardian == nil {
		return
	}
	for key, revision := range revisions {
		if core.Guardian.observed[key].revision == revision {
			if key == core.Guardian.MovieKeys[0] && core.Guardian.Movie == 1 {
				_, retired := core.Guardian.observed[key].state.(CinematicSensorState)
				nextKey := core.Guardian.MovieKeys[1]
				next, idle := core.guardianObservedState(nextKey).(CinematicSensorState)
				if retired && core.Guardian.observed[key].lifecycle == cinematicRetired && idle && core.cinematicLifecycle[nextKey] == cinematicIdle {
					// The next authored intro movie becomes eligible only after
					// this exact retirement write. The owned drain binds its
					// timestamp and encodes a separate subsequent publication.
					if err := startCinematic(&next, core.cinematicLifecycle[nextKey], nil); err != nil {
						continue
					}
					core.setCinematicLifecycle(nextKey, cinematicPlaying)
					core.observeGuardianState(nextKey, next)
					if demand := core.pendingMissionSnapshot(); demand != nil {
						demand.guardian = true
					}
				}
			}
			if key == core.Guardian.MovieKeys[2] && core.Guardian.completionPending {
				if _, ok := core.Guardian.observed[key].state.(CinematicSensorState); ok && core.Guardian.observed[key].lifecycle == cinematicRetired {
					core.Guardian.completionPublished = true
				}
			}
			delete(core.Guardian.observed, key)
		}
	}
}

func newGuardianMissionState(core *selectedAccountCore) (*guardianMissionState, error) {
	state := &guardianMissionState{Started: map[StorySensorKey]bool{}, LastIncident: map[StorySensorKey]uint32{}}
	core.MissionAuthority = map[StorySensorKey]missionSensorState{}
	for i, name := range []string{"cosmo_m0_phase00_highway_intro.pf_104_res._cinematic", "cosmo_m0_phase00_highway_intro.pf_104_res_fp._cinematic", "cosmo_m0_phase04_outro.pf_105_cto._cinematic"} {
		key, err := (storySensorCommand{Registry: 0x992bb471, Name: name, Family: 6}).sensorKey("guardian")
		if err != nil {
			return nil, err
		}
		state.MovieKeys[i] = key
		core.MissionAuthority[key] = CinematicSensorState{Revision: cinematicInitialRevision, Source: nullSensorReference(), Team: -1}
	}
	life := initialActivityLifetimeState(ActivityLifetimeInitial)
	life.PhaseIndex = 0
	life.PhaseHash = authoredPhaseHash("cosmo_m0_phase00_highway_intro")
	life.MapBubble = 14
	core.MissionAuthority[StorySensorKey{storyCommonRegistry, 16, 3}] = life
	return state, nil
}
func (core *selectedAccountCore) guardianLifetime() ActivityLifetimeState {
	return core.guardianObservedState(StorySensorKey{storyCommonRegistry, 16, 3}).(ActivityLifetimeState)
}
func (core *selectedAccountCore) setGuardianLifetime(life ActivityLifetimeState) {
	core.observeGuardianState(StorySensorKey{storyCommonRegistry, 16, 3}, life)
}
func (core *selectedAccountCore) advanceGuardianIntro(clock uint32) (bool, error) {
	state := core.Guardian
	if state == nil || !core.Published {
		return false, nil
	}
	life := core.guardianLifetime()
	if state.PlayableRequested {
		if !state.Gameplay && core.Load.Goal.Index == 112 && core.Load.GoalPhase == 0 && !core.Publication.loadPending() {
			state.Gameplay = true
			life.Phase = ActivityLifetimePlaying
			core.setGuardianLifetime(life)
			return true, nil
		}
		return false, nil
	}
	if state.Movie != 0 {
		return false, nil
	}
	player, ok := core.Senses[StorySensorKey{storyCommonRegistry, 12, 5}]
	if !ok || player.PlayerState == nil || player.PlayerState.Core.ContentOrdinal != 14 || !player.PlayerState.Core.Ready() {
		return false, nil
	}
	changed := false
	if life.Phase == ActivityLifetimeInitial {
		life.Phase = ActivityLifetimeReady
		changed = true
	}
	if player.PlayerState.Core.Started() && life.Phase == ActivityLifetimeReady && core.Load.GoalPhase == 0 && !core.Publication.loadPending() {
		movie := core.guardianObservedState(state.MovieKeys[0]).(CinematicSensorState)
		if err := startCinematic(&movie, core.cinematicLifecycle[state.MovieKeys[0]], &clock); err != nil {
			return false, err
		}
		core.setCinematicLifecycle(state.MovieKeys[0], cinematicPlaying)
		core.observeGuardianState(state.MovieKeys[0], movie)
		life.Phase = ActivityLifetimeCinematic
		changed = true
	}
	if changed {
		core.setGuardianLifetime(life)
	}
	return changed, nil
}
func (core *selectedAccountCore) observeGuardianCinematic(event uint16, in CinematicIncident) (bool, error) {
	state := core.Guardian
	if state == nil || !in.ownedBy(core.Join.Identity.CharacterKey) || state.Movie >= len(state.MovieKeys) {
		return false, nil
	}
	key := StorySensorKey{in.Sensor.Registry, int(in.Sensor.Family), int(in.Sensor.Index)}
	if key != state.MovieKeys[state.Movie] {
		return false, nil
	}
	movie := core.guardianObservedState(key).(CinematicSensorState)
	var previous *uint32
	if serial, ok := state.LastIncident[key]; ok {
		previous = &serial
	}
	feedback, changed, accepted := applyCinematicIncident(&movie, cinematicFeedback{Lifecycle: core.cinematicLifecycle[key], Started: state.Started[key], LastSerial: previous}, core.Join.Identity.CharacterKey, key, true, event, in)
	if !accepted {
		return false, nil
	}
	state.Started[key] = feedback.Started
	core.setCinematicLifecycle(key, feedback.Lifecycle)
	if event == IncidentCinematicRetired {
		state.Movie++
		switch state.Movie {
		case 2:
			state.PlayableRequested = true
			core.Load.GoalPhase = 2
			core.Load.Goal = WorldLoadReference{Unknown00: 2, Index: 112, Hash: 0xeaec2335}
			core.Membership.Load = core.Load.Marshal()
			core.Globals.ReferenceIndex = 112
			life := core.guardianLifetime()
			life.PhaseIndex = 1
			life.PhaseHash = authoredPhaseHash("cosmo_m0_phase00_highway")
			core.setGuardianLifetime(life)
		case 3:
			state.completionPending = true
		}
	}
	state.LastIncident[key] = in.Header.Serial
	if changed {
		core.observeGuardianState(key, movie)
	}
	return changed, nil
}

func (s *Session) guardianGeneratedInput(ctx context.Context, req SelectedAccountRequest) (bool, error) {
	unlock, err := s.lockDestinationAdmission(req)
	if err != nil {
		return true, err
	}
	core := s.selectedCore
	if core == nil || core.Guardian == nil {
		unlock()
		return false, nil
	}
	b := s.restorationWire()
	b.advanceSensorClock(time.Now())
	changed, loadChanged := false, false
	if req.Kind == SAIncident {
		in, err := DecodeStoryIncident(req.Body)
		if err != nil {
			unlock()
			return true, err
		}
		if len(in.Events) == 1 && (in.Events[0] == IncidentCinematicStarted || in.Events[0] == IncidentCinematicEnded || in.Events[0] == IncidentCinematicRetired) {
			event, err := DecodeCinematicIncident(in)
			if err != nil {
				unlock()
				return true, err
			}
			previous := core.Load.Goal
			changed, err = core.observeGuardianCinematic(in.Events[0], event)
			if err != nil {
				unlock()
				return true, err
			}
			loadChanged = previous != core.Load.Goal
			unlock()
			if changed {
				if err := s.sendGuardianOwnedState(ctx, req, loadChanged); err != nil {
					return true, err
				}
				return true, nil
			}
			return true, nil
		}
	}
	changed, err = core.advanceGuardianIntro(b.sensorSequence)
	if err != nil {
		unlock()
		return true, err
	}
	if s.restorationSent == nil {
		s.restorationSent = map[string]bool{}
	}
	s.restorationSent["guardian-setup"] = true
	if b.current != nil {
		if b.current.Index == 112 {
			s.restorationSent["guardian-gameplay-current"] = true
		}
		if b.current.Index == 24 {
			s.restorationSent["guardian-wall-current"] = true
		}
	}
	gameplay := core.Guardian.Gameplay
	s.restorationSent["guardian-gameplay-spawn"] = gameplay
	unlock()
	if changed {
		if err := s.sendGuardianOwnedState(ctx, req, false); err != nil {
			return true, err
		}
	}
	if gameplay {
		if err := s.sendGuardianEffect(ctx, req, "ready"); err != nil {
			return true, err
		}
	}
	return false, nil
}

func (core *selectedAccountCore) initializeGuardianScene(scene packageSceneDefinition, index int32) error {
	if core.Guardian == nil {
		return nil
	}
	if index == 24 {
		if err := core.initializeGuardianVolumePresentation(scene); err != nil {
			return err
		}
	}
	if core.SensorAuthority == nil {
		core.SensorAuthority = map[StorySensorKey]SensorInitialState{}
	}
	// Volume sensors are live from scene entry. Objective commands can explicitly
	// rearm one later with a fresh activation tick; refresh retains that tick.
	for _, def := range scene.Sensors {
		key, err := def.sensorKey()
		if err != nil {
			return err
		}
		if _, exists := core.MissionAuthority[key]; exists {
			continue
		}
		switch def.Variant {
		case 29:
			core.MissionAuthority[key] = TriggerInitialState{Enabled: true}
		case 3:
			core.SensorAuthority[key] = SensorInitialState{AIObjective: zeroAIObjectiveInitialState()}
		case 1:
			var objective string
			switch def.Key {
			case "fc0e45a3":
				if def.Name != "sq_nux_ghost" && def.Name != "sq_fallen_nest1" && def.Name != "sq_fallen_nest2" {
					objective = "obj_breach_fallen01"
				}
			case "9243dffb":
				if !strings.HasPrefix(def.Name, "sq_fallen_dropship_") {
					objective = "obj_fallen_m0"
				}
			case "062dd95d":
				objective = "obj_m0_hangar_fallen"
			}
			if objective != "" {
				source, err := scene.sensorNamed(def.Key, objective, 3)
				if err != nil {
					return err
				}
				reference, err := source.sensorKey()
				if err != nil {
					return err
				}
				core.MissionAuthority[key] = SquadSensorState{AIObjective: resourcePointer(SensorReference{reference.Key, int8(reference.Variant), int16(reference.Index)}), Unknown60: resourcePointer(uint32(1)), Unknown68: resourcePointer(int32(-1)), ObjectiveAttachment: resourcePointer(int32(-1))}
			}
		}
	}
	if core.VisitedScenes[index] {
		return nil
	}
	for _, command := range guardianSceneEntryCommands(index) {
		key, err := command.sensorKey("guardian")
		if err != nil {
			return err
		}
		if core.VisitedSensors[key] {
			continue
		}
		if _, _, err := core.applyGuardianCommand(command, core.MissionClock); err != nil {
			return err
		}
	}
	return nil
}
