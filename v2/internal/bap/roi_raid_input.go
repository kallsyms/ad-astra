package bap

import (
	"context"
	"encoding/binary"
	"fmt"
	"maps"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

var roiRaidTriggerNames = map[StorySensorKey]string{
	{roiRaidScenarioRegistry, 29, 222}: "foundry_phase.pt_complete_phase",
	{roiRaidScenarioRegistry, 29, 228}: "nest_boss_phase.pt_complete_phase",
	{roiRaidScenarioRegistry, 29, 229}: "nest_exit_phase.pt_complete_phase",
	{roiRaidSiegeRegistry, 29, 108}:    "pt_encounter_complete",
	{roiRaidScenarioRegistry, 29, 241}: "horizon_trench_phase.pt_complete_phase",
}

func roiRaidPhaseExitTrigger(phase string) (StorySensorKey, bool) {
	var key StorySensorKey
	switch phase {
	case "foundry":
		key = StorySensorKey{roiRaidScenarioRegistry, 29, 222}
	case "nest-boss":
		key = StorySensorKey{roiRaidScenarioRegistry, 29, 228}
	case "nest-exit":
		key = StorySensorKey{roiRaidScenarioRegistry, 29, 229}
	case "horizon":
		key = StorySensorKey{roiRaidSiegeRegistry, 29, 108}
	case "horizon-trench":
		key = StorySensorKey{roiRaidScenarioRegistry, 29, 241}
	default:
		return StorySensorKey{}, false
	}
	return key, true
}

func (activity *activityInstance) roiRaidReporterCurrent(session *Session, request SelectedAccountRequest, phase roiRaidPhaseContract) bool {
	if session == nil || session.closed.Load() || activity.sockets[0] != session || activity.retired || session.activity != activity {
		return false
	}
	session.mu.Lock()
	defer session.mu.Unlock()
	core, wire := session.selectedCore, session.restorationWire()
	return session.restorationSocket == 1 && session.selectedCoreOwned && core != nil &&
		core.Selection == roiRaidNormalSelection && core.Catalog == roiRaidCatalog &&
		binary.BigEndian.Uint64(request.ServiceToken[:]) == core.Join.ServiceToken &&
		core.Load.Epoch == wire.sensorEpoch && missionAdmittedPlayerReady(core, wire) &&
		wire.current.Index == phase.MapBubble<<3
}

// Retain physical evidence before generic combat statistics can attempt a
// whole-write publication. A failed stats write must not lose the C12 witness
// required by a later current-generation retired actor getter.
func (activity *activityInstance) roiRaidActivityInput(ctx context.Context, session *Session, request SelectedAccountRequest) error {
	if activity.game == nil {
		return nil
	}
	defer activity.scheduleROIRaidDeadline(ctx)
	if err := activity.roiRaidFoundryRequestInput(ctx, session, request); err != nil {
		return err
	}
	if err := activity.roiRaidInput(ctx, session, request); err != nil {
		return err
	}
	if err := activity.missionCombatInput(ctx, session, request); err != nil {
		return err
	}
	if activity.sockets[0] == nil || activity.sockets[0].closed.Load() {
		return nil // Retired transport input cannot publish an absent primary.
	}
	return activity.drain(ctx)
}

// This is the production adapter's bounded observation bridge. It consumes
// actual decoded C12/C06 producers; it supplies no invented gameplay reports.
// Each mechanic retains its separate source and lifetime fences. Unsupported
// mechanisms retain their durable command and keep the candidate unregistered.
func (activity *activityInstance) roiRaidInput(ctx context.Context, session *Session, request SelectedAccountRequest) error {
	if activity.game == nil {
		return nil
	}
	state := activity.game.Snapshot().State
	phaseName, _ := state["phase"].(string)
	_, phase, exists := roiRaidPhase(phaseName)
	if !exists || state["interrupted"] == true || state["completed"] == true ||
		!activity.roiRaidReporterCurrent(session, request, phase) {
		return nil
	}
	if err := activity.roiRaidDepartedPlayers(ctx, state); err != nil {
		return err
	}
	if err := activity.roiRaidPlayerInput(ctx, session, request, state, phase); err != nil {
		return err
	}
	state = activity.game.Snapshot().State
	switch request.Kind {
	case SAIncident:
		if err := activity.roiRaidAksisInput(ctx, session, request, state, phase); err != nil {
			return err
		}
		state = activity.game.Snapshot().State
		incident, err := DecodeStoryIncident(request.Body)
		if err != nil {
			return nil
		}
		if err := activity.roiRaidSiegeCaptainsInput(ctx, session, request, state, phase); err != nil {
			return err
		}
		if err := activity.roiRaidSiegeSocketInput(ctx, session, incident, state, phase); err != nil {
			return err
		}
		if err := activity.roiRaidFoundryStationUseInput(ctx, session, incident, state, phase); err != nil {
			return err
		}
		if err := activity.roiRaidFoundrySivaReceiptInput(ctx, session, incident, activity.game.Snapshot().State, phase); err != nil {
			return err
		}
		if err := activity.roiRaidChargeInput(ctx, session, incident, activity.game.Snapshot().State, phase); err != nil {
			return err
		}
		state = activity.game.Snapshot().State
		trigger, err := DecodeTriggerIncident(incident)
		if err == nil {
			return activity.roiRaidTriggerInput(ctx, session, trigger, state, phase)
		}
		return activity.roiRaidTerminalInput(ctx, session, incident, state, phase)
	case SAKind06:
		// Destination admission and gameplay consume the same normalized C06.
		// A mixed Orbis batch has already moved its native F12 word to metadata.
		update, err := decodeSelectedSense(request)
		if err != nil {
			return nil
		}
		activity.roiRaidCollectActorSenses(session, update)
		defer clearActivityExtension[roiRaidActorInputBatch](&activity.extensions)
		if err := activity.roiRaidBossSenseInput(ctx, session, update, state, phase); err != nil {
			return err
		}
		if err := activity.roiRaidAksisInput(ctx, session, request, activity.game.Snapshot().State, phase); err != nil {
			return err
		}
		if phase.Name == "guard" {
			if err := activity.roiRaidContainmentVentInput(ctx, session, update); err != nil {
				return err
			}
		}
		if err := activity.roiRaidFoundryMonitorInput(ctx, session, update, activity.game.Snapshot().State, phase); err != nil {
			return err
		}
		if err := activity.roiRaidFoundryBeaconInput(ctx, session, update, activity.game.Snapshot().State, phase); err != nil {
			return err
		}
		if err := activity.roiRaidFoundryStationInput(ctx, session, update, activity.game.Snapshot().State, phase); err != nil {
			return err
		}
		if phase.Name == "foundry" {
			if err := activity.roiRaidFoundryChargeMotion(ctx, session, update); err != nil {
				return err
			}
		}
		if err := activity.roiRaidVosikInput(ctx, session, request, activity.game.Snapshot().State, phase); err != nil {
			return err
		}
		if err := activity.roiRaidSiegeCaptainsInput(ctx, session, request, activity.game.Snapshot().State, phase); err != nil {
			return err
		}
		if err := activity.roiRaidSiegeInput(ctx, session, request, activity.game.Snapshot().State, phase); err != nil {
			return err
		}
		if err := activity.roiRaidMonitorInput(ctx, session, update, activity.game.Snapshot().State, phase); err != nil {
			return err
		}
		return nil
	}
	return nil
}

func roiRaidBossSensor(phase string) (StorySensorKey, string, bool) {
	switch phase {
	case "foundry":
		return StorySensorKey{roiRaidFoundryRegistry, 2, 50}, "vosik", true
	case "nest-boss":
		return StorySensorKey{roiRaidVosikRegistry, 2, 10}, "vosik", true
	case "guard-boss":
		return StorySensorKey{roiRaidAksisRegistry, 2, 93}, "aksis", true
	default:
		return StorySensorKey{}, "", false
	}
}

// Native real32 quantization preserves endpoints and decodes interior codes
// as(code-.5)/(N-2). See notes/bap-schema-bitstream.md. A zero code is never
// promoted to a terminal: it can also be an unbound/default getter.
func roiRaidVitalityFraction(code uint64) (float64, bool) {
	if code > 15 {
		return 0, false
	}
	if code == 0 || code == 15 {
		return float64(code) / 15, true
	}
	return (float64(code) - 0.5) / 14, true
}

func (activity *activityInstance) roiRaidBossSenseInput(ctx context.Context, session *Session, update StorySenseUpdate, state map[string]any, phase roiRaidPhaseContract) error {
	key, kind, supported := roiRaidBossSensor(phase.Name)
	if !supported {
		return nil
	}
	batch := activity.roiRaidActorSenses(session)
	if batch == nil {
		return nil
	}
	demand, published := batch.Authority[key]
	if !published || !demand.Enabled || demand.Generation == nil || *demand.Generation == 0 {
		return nil
	}
	committed := batch.Committed
	generation, loadEpoch := *demand.Generation, batch.LoadEpoch
	for recordIndex, original := range update.Records {
		if original.Sensor != key {
			continue
		}
		record, fresh := committed[committedActorSenseKey{key, original.Sequence, recordIndex}]
		if !fresh || record.LoadEpoch != loadEpoch || record.NativeFields[0] != uint64(generation) {
			continue
		}
		bodyCode, hasBody := record.NativeFields[8]
		retired, hasRetired := record.NativeFields[10]
		// An intermediate positive getter is a genuine bound damage witness.
		// Missing fields, retirement and a first zero cannot manufacture one.
		if !hasRetired || retired > 1 || hasBody && bodyCode > 15 {
			continue
		}
		source := fmt.Sprintf("%08x:2:%d", key.Key, key.Index)
		data := map[string]any{"epoch": state["sceneEpoch"], "source": source,
			"generation": generation, "sequence": record.Sequence, "atUnixMilli": time.Now().UnixMilli(),
			"actor": source, "actorGeneration": generation, "kind": kind}
		id := fmt.Sprintf("roi/actor/%v/%s/%d/%d", state["sceneEpoch"], source, generation, record.Sequence)
		if hasBody && bodyCode > 0 && retired == 0 {
			if err := activity.game.Dispatch(ctx, game.Event{ID: id + "/live", Type: "roi.actor.spawned", Data: data}); err != nil {
				return err
			}
		}
		shield, hasShield := record.NativeFields[9]
		nativeVosikVitals := phase.Name == "nest-boss" && batch.Admission != ([32]byte{}) && batch.JoinGeneration != 0 &&
			(!hasShield || shield <= 15)
		if nativeVosikVitals || (hasBody && hasShield && shield <= 15) {
			if hasBody {
				data["bodyCode"] = bodyCode
			}
			if hasShield {
				data["shieldCode"] = shield
			}
			data["retired"] = retired != 0
			if nativeVosikVitals {
				data["nativeVosikVitals"] = true
				data["sourceAdmission"] = fmt.Sprintf("%x", batch.Admission)
				data["sourceJoin"] = fmt.Sprintf("%016x", batch.JoinGeneration)
				data["loadEpoch"] = loadEpoch
			}
			if err := activity.game.Dispatch(ctx, game.Event{ID: id + "/vitality", Type: "roi.actor.vitality", Data: data}); err != nil {
				return err
			}
			if hasBody && bodyCode == 0 && retired == 1 && phase.Name != "foundry" {
				data["nativeTerminal"], data["nativeCorroboration"] = true, true
				if err := activity.game.Dispatch(ctx, game.Event{ID: id + "/terminal", Type: "roi.actor.terminal", Data: data}); err != nil {
					return err
				}
			}
		}
		if phase.Name == "foundry" || phase.Name == "nest-boss" {
			if err := activity.roiRaidBossShieldSenseInput(ctx, session, phase, batch, record, data); err != nil {
				return err
			}
		}
		if retired != 0 {
			continue
		}
		if hasBody && bodyCode > 0 && bodyCode < 15 {
			fraction, _ := roiRaidVitalityFraction(bodyCode) // Range checked above.
			data["health"], data["nativeDamage"] = fraction, true
			if err := activity.game.Dispatch(ctx, game.Event{ID: id + "/damage", Type: "roi.boss.damage", Data: data}); err != nil {
				return err
			}
		}
	}
	return nil
}

// The installed normal candidate rosters independently join these boss
// combatant names and fixed member5cfe4c22. The established typed ordinary
// terminal class is reused as reconstruction; live Orbis qualification remains
// outstanding. No C12 alone kills a boss: it fences an already bound getter,
// then requires a later same-generation retired-zero native observation.
func (activity *activityInstance) roiRaidTerminalInput(ctx context.Context, session *Session, incident StoryIncident, state map[string]any, phase roiRaidPhaseContract) error {
	key, kind, supported := roiRaidBossSensor(phase.Name)
	if !supported || phase.Name == "foundry" {
		return nil
	}
	report, err := DecodeCombatIncident(incident)
	if err != nil || !authoredStrikeOrdinaryActorKillReport(incident, report) || report.Context.Unknown3C != phase.MapBubble {
		return nil
	}
	wanted := uint32(0x31ef8182)
	if phase.Name == "guard-boss" {
		wanted = 0xfd294e14
	}
	if *report.Victim.Identity.CombatantNameHash != wanted || *report.Victim.Unknown10 != 0x5cfe4c22 {
		return nil
	}
	session.mu.Lock()
	core := session.selectedCore
	demand, published := activity.publishedStrikeCaptureAuthority(session, core, key).(ActorSensorState)
	valid := report.Context.Header.Subject.Key == core.Join.Identity.CharacterKey && published && demand.Enabled && demand.Generation != nil && *demand.Generation > 0
	var generation uint32
	if valid {
		generation = *demand.Generation
	}
	character := core.Join.Identity.CharacterKey
	session.mu.Unlock()
	if !valid {
		return nil
	}
	source := fmt.Sprintf("%08x:2:%d", key.Key, key.Index)
	data := map[string]any{"epoch": state["sceneEpoch"], "source": source, "generation": generation,
		"sequence": report.Context.Header.Serial, "atUnixMilli": time.Now().UnixMilli(),
		"actor": source, "actorGeneration": generation, "kind": kind}
	id := fmt.Sprintf("roi/terminal-report/%016x/%s/%d", character, source, report.Context.Header.Serial)
	if err := activity.game.Dispatch(ctx, game.Event{ID: id, Type: "roi.actor.terminal.reported", Data: data}); err != nil {
		return err
	}
	return nil
}

func (activity *activityInstance) roiRaidTriggerInput(ctx context.Context, session *Session, trigger TriggerIncident, state map[string]any, phase roiRaidPhaseContract) error {
	session.mu.Lock()
	living := !activity.checkpointLife.dead && missionInteractionPlayerReady(session.selectedCore, session.restorationWire())
	session.mu.Unlock()
	if !living {
		return nil
	}
	key := StorySensorKey{trigger.Sensor.Registry, int(trigger.Sensor.Family), int(trigger.Sensor.Index)}
	expected, exists := roiRaidPhaseExitTrigger(phase.Name)
	if !exists || expected != key || trigger.Header.Serial == 0 {
		return nil
	}
	session.mu.Lock()
	core := session.selectedCore
	character := core.Join.Identity.CharacterKey
	demand, armed := activity.publishedStrikeCaptureAuthority(session, core, key).(TriggerInitialState)
	valid := armed && demand.Enabled && trigger.ownedBy(character)
	session.mu.Unlock()
	if !valid {
		return nil
	}
	combat := phase.Name == "foundry" || phase.Name == "nest-boss"
	if combat && state["phaseCleared"] != true {
		return nil
	}
	if phase.Name == "horizon" {
		siege, _ := state["siege"].(map[string]any)
		if siege["stage"] != "operational" {
			return nil
		}
	}
	id := fmt.Sprintf("roi/trigger/%016x/%08x/%d/%d", character, key.Key, key.Index, trigger.Header.Serial)
	data := map[string]any{"epoch": state["sceneEpoch"], "phase": phase.Name,
		"source":     fmt.Sprintf("%08x:%d:%d", key.Key, key.Variant, key.Index),
		"generation": state["sceneEpoch"], "sequence": trigger.Header.Serial, "atUnixMilli": time.Now().UnixMilli()}
	if phase.Name == "horizon" {
		data["nativeFinalWallCrossing"] = true // Actual authored encounter-complete trigger.
		if err := activity.game.Dispatch(ctx, game.Event{ID: id + "/departed", Type: "roi.siege.departed", Data: data}); err != nil {
			return err
		}
	} else if !combat {
		data["nativeCrossing"] = true // This map's enabled authored travel-exit producer.
		if err := activity.game.Dispatch(ctx, game.Event{ID: id + "/travel", Type: "roi.travel.completed", Data: data}); err != nil {
			return err
		}
	}
	if err := activity.game.Dispatch(ctx, game.Event{ID: id, Type: "roi.phase.exited", Data: data}); err != nil {
		return err
	}
	return nil
}

func (activity *activityInstance) roiRaidMonitorInput(ctx context.Context, session *Session, update StorySenseUpdate, state map[string]any, phase roiRaidPhaseContract) error {
	index := 223
	if phase.Name == "guard-caves" {
		index = 244
	} else if phase.Name != "nest" {
		return nil
	}
	key := StorySensorKey{roiRaidScenarioRegistry, 28, index}
	for _, record := range update.Records {
		if record.Sensor != key || record.Sequence == 0 {
			continue
		}
		session.mu.Lock()
		core, wire := session.selectedCore, session.restorationWire()
		retained, committed := core.Senses[key]
		demand, published := activity.publishedStrikeCaptureAuthority(session, core, key).(PlayerMonitorState)
		observed, valid := playerMonitorSense(record)
		epoch, integral := state["sceneEpoch"].(float64)
		valid = valid && integral && epoch >= 1 && epoch <= 0x7fffffff && epoch == float64(int32(epoch)) &&
			committed && retained.Sequence == record.Sequence && retained.LoadEpoch == record.LoadEpoch &&
			maps.Equal(retained.NativeFields, record.NativeFields) && record.LoadEpoch == wire.sensorEpoch &&
			published && demand.Filter == nullSensorReference() && demand.Unknown08 == int32(epoch) &&
			observed.Unknown08 == demand.Unknown08 && observed.AnyMatched && observed.MatchedCount > 0
		travelSequence, current := core.authoredTravelSenseSequence(record)
		session.mu.Unlock()
		if !valid || !current {
			continue
		}
		if travelSequence == 0 {
			travelSequence = uint64(record.Sequence)
		}
		id := fmt.Sprintf("roi/monitor/%v/%08x/%d/%d/%d", state["sceneEpoch"], key.Key, key.Index, record.LoadEpoch, travelSequence)
		data := map[string]any{"epoch": state["sceneEpoch"], "phase": phase.Name,
			"source": fmt.Sprintf("%08x:%d:%d", key.Key, key.Variant, key.Index), "generation": state["sceneEpoch"],
			"sequence": travelSequence, "atUnixMilli": time.Now().UnixMilli(), "nativeCrossing": true}
		if err := activity.game.Dispatch(ctx, game.Event{ID: id + "/travel", Type: "roi.travel.completed", Data: data}); err != nil {
			return err
		}
		if err := activity.game.Dispatch(ctx, game.Event{ID: id, Type: "roi.phase.exited", Data: data}); err != nil {
			return err
		}
		return nil
	}
	return nil
}
