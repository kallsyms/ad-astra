package bap

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type missionStats struct {
	Kills     int `json:"kills"`
	Precision int `json:"precision"`
	Deaths    int `json:"deaths"`
	Primary   int `json:"primary"`
}

// June 16 solo missions: these reports reconcile with the authoritative
// family-15 counters. Companion medal/damage tags do not count as extra kills.
func classifyMissionCombat(in StoryIncident) (kind, serial string, precision bool) {
	if len(in.Arguments) != 0 || len(in.Payload) < 168 || len(in.Payload) > 220 || len(in.Payload)%4 != 0 || readMSBUintBits(in.Payload, 32, 3) != 2 {
		return "", "", false
	}
	has := func(v uint16) bool {
		for _, x := range in.Events {
			if x == v {
				return true
			}
		}
		return false
	}
	if !has(606) {
		return "", "", false
	}
	// Live Devils' Lair J: a fatal fall reports Misadventure with168 bytes,
	// rather than the176+ byte enemy damage class. Keep this short form
	// restricted to its observed death tags; it must never credit a kill.
	if len(in.Payload) < 176 && !(len(in.Payload) == 168 && has(1165) && has(1662) && has(2658) && has(2184) && !has(1484)) {
		return "", "", false
	}
	if has(1484) && has(1893) && !has(1662) {
		kind, precision = "kill", has(1948) && has(3053)
	} else if has(1662) && has(2184) {
		kind = "death"
	} else {
		return "", "", false
	}
	return kind, hex.EncodeToString(in.Payload[:4]), precision
}

// Tag2396 matches the native player-stat10 primary-weapon count in all three
// June16 story missions (20/28/27), and every visually confirmed primary kill
// in Restoration Q. Require a valid kill incident before interpreting the tag.
func missionPrimaryWeaponKill(in StoryIncident) bool {
	kind, _, _ := classifyMissionCombat(in)
	if kind != "kill" {
		return false
	}
	for _, tag := range in.Events {
		if tag == 2396 {
			return true
		}
	}
	return false
}

// Native Warmind56885/57627 and Restoration T's actual Square respawn
// report this exact incident class. Initial spawn469/2841/1623 is different.
func classifyMissionRespawn(in StoryIncident) (string, bool) {
	if len(in.Arguments) != 0 || len(in.Payload) != 76 || readMSBUintBits(in.Payload, 32, 3) != 2 || len(in.Events) != 3 {
		return "", false
	}
	want := map[uint16]bool{469: true, 2952: true, 174: true}
	for _, tag := range in.Events {
		if !want[tag] {
			return "", false
		}
		delete(want, tag)
	}
	return hex.EncodeToString(in.Payload[:4]), len(want) == 0
}

func (a *activityInstance) missionCombatInput(ctx context.Context, s *Session, req SelectedAccountRequest) error {
	if req.Kind != SAIncident || s.server == nil || s.server.Store == nil {
		return nil
	}
	in, err := DecodeStoryIncident(req.Body)
	if err != nil {
		return nil
	}
	kind, serial, precision := classifyMissionCombat(in)
	if kind == "" {
		if s.restorationSocket != 1 {
			return nil
		}
		var ok bool
		serial, ok = classifyMissionRespawn(in)
		if !ok {
			return nil
		}
		kind = "respawn"
	}
	owner := strings.SplitN(a.owner, "/", 2)
	if len(owner) != 2 {
		return fmt.Errorf("invalid mission owner")
	}
	character, err := s.server.Store.Character(ctx, owner[1])
	if err != nil {
		return err
	}
	if character.AccountID != owner[0] || character.RuntimeKeyHex != fmt.Sprintf("%016x", readMSBUintBits(in.Payload, 35, 64)) {
		return nil
	}
	event := game.Event{ID: fmt.Sprintf("combat/%d/%s/%s", s.restorationSocket, kind, serial), Type: "combat.report", Data: map[string]any{"kind": kind, "precision": precision, "primary": missionPrimaryWeaponKill(in), "xp": missionCombatXP(a.kind, in)}}
	if kind == "respawn" {
		event.Type, event.Data = "player.respawned", nil
		if a.kind == "devils-lair" {
			state := a.game.Snapshot().State
			event.Data = map[string]any{"scene": state["scene"], "epoch": state["sceneEpoch"]}
		}
		if consume, err := a.devilsCheckpoint.respawn(ctx, a, s, event); consume || err != nil {
			return err
		}
		if err := a.game.Dispatch(ctx, event); err != nil {
			return err
		}
		return a.drain(ctx)
	}
	// June 16 frame 51219: the final Wizard's owned kill report. Generic
	// damage, cleanup and public-stream kills must not finish this encounter.
	if a.kind == "dark-within" && s.restorationSocket == 1 && darkWithinWizardKill(in) {
		event.Data["encounter"] = "dark_wizard"
	}
	if err := a.game.Dispatch(ctx, event); err != nil {
		return err
	}
	if err := a.drain(ctx); err != nil {
		return err
	}
	if kind == "death" {
		return a.armDevilsCheckpoint(ctx, s, event.ID)
	}
	return nil
}

func darkWithinWizardKill(in StoryIncident) bool {
	kind, _, _ := classifyMissionCombat(in)
	if kind != "kill" {
		return false
	}
	var wizard, encounter bool
	for _, tag := range in.Events {
		wizard = wizard || tag == 2620
		encounter = encounter || tag == 402
	}
	return wizard && encounter
}

func missionStatisticValues(stats missionStats, initialize bool) ([]*float32, error) {
	if stats.Kills < 0 || stats.Precision < 0 || stats.Deaths < 0 || stats.Precision > stats.Kills || stats.Primary < 0 || stats.Primary > stats.Kills || stats.Kills > 1<<24 || stats.Deaths > 1<<24 {
		return nil, fmt.Errorf("invalid mission statistics")
	}
	values := map[int]float32{0: float32(stats.Kills), 4: 0, 10: float32(stats.Primary), 11: 0, 18: float32(stats.Precision), 20: float32(stats.Deaths), 22: float32(stats.Deaths)}
	if initialize {
		for i := 0; i < 23; i++ {
			if _, exists := values[i]; !exists {
				values[i] = 0
			}
		}
	}
	if stats.Kills != 0 {
		values[4] = float32(stats.Precision) / float32(stats.Kills)
		values[11] = float32(stats.Primary) / float32(stats.Kills)
	}
	vector := make([]*float32, 23)
	for index, value := range values {
		vector[index] = resourcePointer(value)
	}
	return vector, nil
}

func missionScoreboard(key uint64, stats missionStats, initialize bool) (ActivityScoreboard, error) {
	values, err := missionStatisticValues(stats, initialize)
	if err != nil {
		return ActivityScoreboard{}, err
	}
	player := ActivityScoreboardPlayer{Statistics: &values}
	if key != 0 {
		player.CharacterKey = &key
	}
	return ActivityScoreboard{Players: resourcePointer([]ActivityScoreboardPlayer{player})}, nil
}

// 808008d0 -> player[0] 808006e0 -> sparse real32[23]. This delta only
// changes validated counters: kills, primary/precision fractions and counts, and the
// two native solo death counters. The record's enclosing stream supplies its
// epoch and sequence; no capture clock or another player's stats are copied.
func buildMissionStatsSensorState(stats missionStats, initialize bool) ([]byte, error) {
	board, err := missionScoreboard(0, stats, initialize)
	if err != nil {
		return nil, err
	}
	record, err := board.marshal(false)
	if err != nil {
		return nil, err
	}
	return buildMissionRecordBody(StorySensorKey{0x4786c0e0, 15, 0}, record.Data, record.Bits)
}

func (a *activityInstance) projectMissionStatsState(ctx context.Context, state any) error {
	var stats missionStats
	b, err := json.Marshal(state)
	if err != nil {
		return err
	}
	if err = json.Unmarshal(b, &stats); err != nil {
		return err
	}
	// Supply every supported counter; a new scene retains this owned vector.
	// Categories without a server policy remain zero.
	body, err := buildMissionStatsSensorState(stats, true)
	if err != nil {
		return err
	}
	primary := a.sockets[0]
	if primary == nil || primary.closed.Load() {
		return fmt.Errorf("mission primary unavailable")
	}
	primary.mu.Lock()
	if core := primary.selectedCore; core != nil {
		board, err := missionScoreboard(core.Join.Identity.CharacterKey, stats, true)
		if err != nil {
			primary.mu.Unlock()
			return err
		}
		if core.MissionAuthority == nil {
			core.MissionAuthority = map[StorySensorKey]missionSensorState{}
		}
		key := StorySensorKey{0x4786c0e0, 15, 0}
		if old, ok := core.MissionAuthority[key].(ActivityScoreboard); ok {
			board.gameplayClock = old.gameplayClock
			board.ClockReference = old.ClockReference
			if old.Players != nil && len(*old.Players) > 0 {
				(*board.Players)[0].Rewards = (*old.Players)[0].Rewards
			}
		}
		core.MissionAuthority[key] = board
	}
	response := primary.restorationWire().sensorResponse(primary.serviceToken, body)
	primary.mu.Unlock()
	if err := primary.sendSelectedAccountResponsesAndWait(ctx, []SelectedAccountResponse{response}); err != nil {
		return err
	}
	return nil
}

// This policy reproduces every coalesced Dark Within XP snapshot in June16:
// combat35/140/615/655, final935 combat +3500 completion. Unknown or
// ambiguous classes earn no guessed XP; other activities need their own rules.
func darkWithinCombatXP(in StoryIncident) int32 {
	kind, _, _ := classifyMissionCombat(in)
	if kind != "kill" {
		return 0
	}
	var value int32
	matches := 0
	for _, tag := range in.Events {
		switch tag {
		case 2942:
			value = 15
			matches++
		case 1286, 2547:
			value = 20
			matches++
		case 2633:
			value = 35
			matches++
		case 1899:
			value = 55
			matches++
		case 2620:
			value = 200
			matches++
		}
	}
	if matches != 1 {
		return 0
	}
	return value
}

// Combat XP is scoped to the missions for which captures establish a policy.
// Strike scripts intentionally do not award per-kill XP; do not feed them the
// unrelated Dark Within estimates. Unknown activities have no inferred grant.
func missionCombatXP(activity string, in StoryIncident) int32 {
	switch activity {
	case "guardian-intro":
		return guardianCombatXP(in)
	case "restoration", "warmind":
		return cosmodromeStoryCombatXP(activity, in)
	case "dark-within":
		return darkWithinCombatXP(in)
	default:
		return 0
	}
}
