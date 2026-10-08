package bap

import (
	"context"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// FNV1("r1_s2_raid_moon0_ultra0"), combatant identity in template8108e353.
// Actor config8108e2d9 binds its member "boss" to entity8108e476.
const crotasEndCrotaCombatant uint32 = 0x91f04fce

var crotasEndCrotaActor = StorySensorKey{crotasEndFinaleRegistry, 2, 10}

func (a *activityInstance) crotasEndBossCombat(ctx context.Context, s *Session, in StoryIncident) (bool, error) {
	kind, serial, _ := classifyMissionCombat(in)
	if kind != "kill" {
		return false, nil
	}
	report, err := DecodeCombatIncident(in)
	if err != nil || report.Victim.Identity.CombatantNameHash == nil {
		return false, nil
	}
	var phase string
	var actor StorySensorKey
	switch *report.Victim.Identity.CombatantNameHash {
	case crotasEndIrYutCombatant:
		phase, actor = "council", StorySensorKey{crotasEndCouncilRegistry, 2, 37}
	case crotasEndCrotaCombatant:
		phase, actor = "finale", crotasEndCrotaActor
	default:
		return false, nil
	}
	return true, a.crotasEndBossKilled(ctx, s, phase, actor, report.Context.Header.Subject.Key, serial)
}

func (a *activityInstance) crotasEndBossKilled(ctx context.Context, s *Session, phase string, actor StorySensorKey, reporter uint64, serial string) error {
	snapshot := a.game.Snapshot()
	if snapshot.State["phase"] != phase {
		return nil
	}
	s.mu.Lock()
	core, wire := s.selectedCore, s.restorationWire()
	valid := core != nil && core.Role == SelectedAccountPrimaryStream && core.ClientSceneInitialized &&
		core.Join.Identity.CharacterKey == reporter &&
		wire.current != nil && wire.current.Index == 32 && wire.pendingScene == nil
	if valid {
		demand, ok := core.MissionAuthority[actor].(ActorSensorState)
		valid = ok && demand.Enabled
	}
	s.mu.Unlock()
	if !valid {
		return nil
	}
	if err := a.game.Dispatch(ctx, game.Event{
		ID: a.crotasEndObservationID(phase + "/boss-kill/" + serial), Type: "raid." + phase + ".boss",
		Data: map[string]any{"epoch": snapshot.State["sceneEpoch"], "atUnixMilli": time.Now().UnixMilli(), "killed": true},
	}); err != nil {
		return err
	}
	return a.drain(ctx)
}

// actorVitalityData retains sparse observations, including the allocation
// generation. A retained allocation identifier is not a current binding proof.
// Native00257e88 supplies only full/zero defaults when unbound; intermediate
// vitality therefore witnesses the bound getter. Retirement never means death.
func actorVitalityData(record StorySenseRecord, demand ActorSensorState) (map[string]any, bool) {
	if record.Sensor.Variant != 2 || record.Sequence == 0 || !demand.Enabled || demand.Generation == nil {
		return nil, false
	}
	retired, present := record.NativeFields[10]
	if !present || retired > 1 {
		return nil, false
	}
	data := map[string]any{"sequence": record.Sequence, "authorityGeneration": *demand.Generation, "retired": retired != 0}
	for field, name := range map[int]string{0: "generation", 8: "bodyVitality", 9: "shieldVitality"} {
		if value, ok := record.NativeFields[field]; ok {
			if (field == 0 && value > 0x7fffffff) || (field != 0 && value > 15) {
				return nil, false
			}
			data[name] = value
		}
	}
	return data, true
}

func (a *activityInstance) crotasEndCrotaVitalityData(record StorySenseRecord) (map[string]any, bool) {
	if record.Sensor != crotasEndCrotaActor {
		return nil, false
	}
	s := a.sockets[0]
	if s == nil || s.closed.Load() {
		return nil, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.selectedCore == nil {
		return nil, false
	}
	demand, ok := s.selectedCore.MissionAuthority[record.Sensor].(ActorSensorState)
	if !ok {
		return nil, false
	}
	return actorVitalityData(record, demand)
}
