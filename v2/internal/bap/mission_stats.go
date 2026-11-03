package bap

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type missionStats struct {
	Kills     int `json:"kills"`
	Precision int `json:"precision"`
	Deaths    int `json:"deaths"`
	Primary   int `json:"primary"`
}

// Terminal combat tags describe the event; typed actor identities determine
// whether it belongs to the reporting character. Damage/medal companions do
// not count again. Tail ambiguity does not affect the shared actor prefix.
func classifyMissionCombat(in StoryIncident) (kind, serial string, precision bool) {
	report, err := DecodeCombatIncident(in)
	if err != nil {
		return "", "", false
	}
	subject := report.Context.Header.Subject
	if incidentHasEvent(in, 1662) && report.Victim.ownedBy(subject) {
		kind = "death"
	} else if incidentHasEvent(in, 1484) && incidentHasEvent(in, 1893) && !incidentHasEvent(in, 1662) && report.Attacker.ownedBy(subject) {
		kind, precision = "kill", incidentHasEvent(in, 1948) && incidentHasEvent(in, 3053)
	} else {
		return "", "", false
	}
	return kind, fmt.Sprintf("%08x", report.Context.Header.Serial), precision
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
// Schema80802ddb fits all36 audited spawn reports (606 wire bits): header,
// enum at native+18, player records at+20/+48, then a vector at+70. Respawns
// have enum2; initial/join reports have0/1, whose distinction is unresolved.
// This adapter still checks tags/size; producer binding remains unrecovered.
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
		if s.restorationSocket != 1 && !a.managedPlayerLifecycle() {
			return nil
		}
		var ok bool
		serial, ok = classifyMissionRespawn(in)
		if !ok {
			return nil
		}
		kind = "respawn"
	}
	ownerAccount, ownerCharacter, ownerKnown := a.ownerIdentity()
	if !ownerKnown {
		return fmt.Errorf("invalid mission owner")
	}
	character, err := s.server.Store.Character(ctx, ownerCharacter)
	if err != nil {
		return err
	}
	if character.AccountID != ownerAccount || character.RuntimeKeyHex != fmt.Sprintf("%016x", readMSBUintBits(in.Payload, 35, 64)) {
		return nil
	}
	identity, admitted := a.missionCombatEventIdentity(s, req, kind, serial)
	event := game.Event{ID: identity, Type: "combat.report", Data: map[string]any{"participant": a.owner, "kind": kind, "precision": precision, "primary": missionPrimaryWeaponKill(in), "xp": missionCombatXP(a.kind, in)}}
	if kind == "death" && !admitted {
		// Only the unbound observer needs the additional primary scene/lease
		// join. Its report owns a personal statistic, never mission effects.
		if canonical, ok := a.missionDeathEventIdentity(s, req, in, serial); ok {
			event.Data["statisticsRecorded"] = true
			if _, err := a.retainMissionPlayerLifecycle(ctx, s, req, event, serial); err != nil {
				return err
			}
			return a.dispatchMissionDeathStatistics(ctx, canonical)
		}
	}
	if kind == "respawn" && !admitted && a.managedPlayerLifecycle() {
		state := a.game.Snapshot().State
		event.Type = "player.respawned"
		event.Data = map[string]any{"scene": state["scene"], "epoch": state["sceneEpoch"]}
		if _, err := a.retainMissionPlayerLifecycle(ctx, s, req, event, serial); err != nil {
			return err
		}
		return a.drain(ctx)
	}
	if !admitted {
		return nil
	}
	// Participant identity comes from the authenticated activity facade. The
	// incident's subject is checked above, but never chooses an investment owner.
	if kind == "death" {
		if canonical, ok := a.missionDeathReceiptIdentity(serial); ok {
			event.Data["statisticsRecorded"] = true
			if handled, err := a.retainMissionPlayerLifecycle(ctx, s, req, event, serial); handled || err != nil {
				if err != nil {
					return err
				}
				return a.dispatchMissionDeathStatistics(ctx, canonical)
			}
			if err := a.dispatchMissionDeathStatistics(ctx, canonical); err != nil {
				return err
			}
			// The attached stream retains its independent combat receipt and
			// original solo/personal failure effects, even if ambient arrived first.
			event.Data["statisticsRecorded"] = true
		}
	}
	var questFact *db.QuestCombatEvidence
	if kind == "kill" {
		questFact = a.questCombatEvidence(s, req, in)
		if questFact != nil {
			event.Data["quest_combat_fact"] = *questFact
		}
	}
	if a.isCrotasEnd() && kind == "death" {
		event.Data["personal"] = s.restorationSocket == 1
		event.Data["epoch"] = a.game.Snapshot().State["sceneEpoch"]
		event.Data["atUnixMilli"] = time.Now().UnixMilli()
	}
	definition, _ := a.activityDefinition()
	if (a.checkpointPolicy() != nil || definition.RespawnRestriction != nil) && kind == "death" {
		solo, teamWipe, permitted := a.checkpointDeathQualification(s, event.ID)
		event.Data["solo"], event.Data["teamWipe"], event.Data["checkpointWipe"] = solo, teamWipe, permitted
		a.addCheckpointTarget(&event)
	}
	if kind == "respawn" {
		event.Type, event.Data = "player.respawned", nil
		if a.checkpointPolicy() != nil {
			state := a.game.Snapshot().State
			event.Data = map[string]any{"scene": state["scene"], "epoch": state["sceneEpoch"]}
		}
		if handled, err := a.retainMissionPlayerLifecycle(ctx, s, req, event, serial); handled || err != nil {
			if err != nil {
				return err
			}
			return a.drain(ctx)
		}
		event = a.checkpointRespawnTarget(s, event)
		if consume, err := a.checkpointRespawnInput(ctx, s, event); consume || err != nil {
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
	if kind == "death" {
		a.commitCheckpointDeathFallback()
	}
	if err := a.drain(ctx); err != nil {
		return err
	}
	if questFact != nil {
		if err := a.publishCombatQuestDecision(ctx, s, ownerAccount, ownerCharacter, event.ID, *questFact); err != nil {
			return err
		}
	}
	if kind == "death" {
		return a.armMissionCheckpoint(ctx, s, event.ID)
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

// Normal/hard Crota globals (activity indices 15/16) select category 736dc439
// and installed Results definition 80aae242. Its descriptor 1 is 232708fc
// "Kills"; descriptor 4 is Lamps Activated and 11 is Oversouls Banished.
// The common story vector cannot be copied positionally into this definition.
// No other descriptor independently matches our Precision/Primary/Deaths
// counters, so keep those in mission state without inventing raid statistics.
func missionScoreboardForSensor(key StorySensorKey, common ActivityScoreboard) (ActivityScoreboard, error) {
	if key != (StorySensorKey{crotasEndCommonRegistry, 15, 0}) || common.Players == nil {
		return common, nil
	}
	players := append([]ActivityScoreboardPlayer(nil), (*common.Players)...)
	for index := range players {
		values := players[index].Statistics
		if values == nil {
			continue
		}
		if len(*values) != 23 {
			return ActivityScoreboard{}, fmt.Errorf("invalid common mission statistic vector")
		}
		// Retain the existing 23-slot wire shape and sparse initialization
		// policy. Clear every present common slot so old projections cannot
		// leave unrelated values under a raid-specific label.
		projected := make([]*float32, len(*values))
		for slot, value := range *values {
			if value != nil {
				projected[slot] = resourcePointer(float32(0))
			}
		}
		if kills := (*values)[0]; kills != nil {
			projected[1] = resourcePointer(*kills)
		}
		players[index].Statistics = &projected
	}
	common.Players = &players
	return common, nil
}

// 808008d0 -> player[0] 808006e0 -> sparse real32[23]. The common story layout
// changes counter projections: kills, primary/precision fractions and
// counts, and the stored Deaths value in slots 20 and 22. Slot 20's native meaning
// and recipient remain unqualified; slot 22's default Results Deaths column is
// separately observed. The enclosing stream supplies epoch and sequence;
// no capture clock or another player's stats are copied.
func buildMissionStatsSensorState(key StorySensorKey, stats missionStats, initialize bool) ([]byte, error) {
	if key.Variant != 15 {
		return nil, fmt.Errorf("statistics require a scoreboard sensor")
	}
	board, err := missionScoreboard(0, stats, initialize)
	if err != nil {
		return nil, err
	}
	board, err = missionScoreboardForSensor(key, board)
	if err != nil {
		return nil, err
	}
	record, err := board.marshal(false)
	if err != nil {
		return nil, err
	}
	return buildMissionRecordBody(key, record.Data, record.Bits)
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
	board, err := missionScoreboard(0, stats, true)
	if err != nil {
		return err
	}
	return a.projectMissionStatsBoard(ctx, board, false)
}

// Aggregate counters remain in old snapshots for mission/solo compatibility.
// Once participant accounting exists, an unseen member owns zero counters.
// A fresh shared launch with no reports must also never copy a peer's total.
func (a *activityInstance) participantMissionStats(state map[string]any, shared bool) (missionStats, error) {
	var raw any
	if participants, exists := state["participantStats"]; exists {
		encoded, err := json.Marshal(participants)
		if err != nil {
			return missionStats{}, err
		}
		var personal map[string]json.RawMessage
		if err := json.Unmarshal(encoded, &personal); err != nil {
			return missionStats{}, err
		}
		var stats missionStats
		if encoded := personal[a.owner]; len(encoded) != 0 {
			if err := json.Unmarshal(encoded, &stats); err != nil {
				return missionStats{}, err
			}
		}
		return stats, nil
	}
	if !shared {
		raw = state["stats"]
	}
	if raw == nil {
		return missionStats{}, nil
	}
	encoded, err := json.Marshal(raw)
	if err != nil {
		return missionStats{}, err
	}
	var stats missionStats
	err = json.Unmarshal(encoded, &stats)
	return stats, err
}

// The common mission outbox calls this once per private facade with its saved
// snapshot. Do not reacquire the runtime mutex from this projection.
func (a *activityInstance) projectParticipantMissionStats(ctx context.Context, state map[string]any) error {
	participants := a.missionProjectionParticipants()
	if len(participants) <= 1 {
		stats, err := a.participantMissionStats(state, len(a.missionParticipants()) > 1)
		if err != nil {
			return err
		}
		return a.projectMissionStatsState(ctx, stats)
	}
	var peers []ActivityScoreboardPlayer
	var own ActivityScoreboardPlayer
	foundOwner := false
	for _, participant := range participants {
		primary := participant.sockets[0]
		if primary == nil || primary.closed.Load() {
			return errStoryStreamPending
		}
		primary.mu.Lock()
		core := primary.selectedCore
		var character uint64
		if core != nil {
			character = core.Join.Identity.CharacterKey
		}
		primary.mu.Unlock()
		if character == 0 {
			return errStoryStreamPending
		}
		stats, err := participant.participantMissionStats(state, true)
		if err != nil {
			return err
		}
		values, err := missionStatisticValues(stats, true)
		if err != nil {
			return err
		}
		player := ActivityScoreboardPlayer{CharacterKey: resourcePointer(character), Statistics: &values, ClearRewards: true}
		if participant == a {
			own, foundOwner = player, true
		} else {
			peers = append(peers, player)
		}
	}
	if !foundOwner {
		return errStoryStreamPending
	}
	// Native reward deltas address the local player's first row. Include the
	// remaining keyed character rows deterministically without private rewards.
	sort.Slice(peers, func(i, j int) bool { return *peers[i].CharacterKey < *peers[j].CharacterKey })
	players := append([]ActivityScoreboardPlayer{own}, peers...)
	return a.projectMissionStatsBoard(ctx, ActivityScoreboard{Players: &players}, true)
}

func (a *activityInstance) projectMissionStatsBoard(ctx context.Context, board ActivityScoreboard, keyedRoster bool) error {
	primary := a.sockets[0]
	if primary == nil || primary.closed.Load() {
		return fmt.Errorf("mission primary unavailable")
	}
	primary.mu.Lock()
	key := activityScoreboardKey
	if primary.selectedCore != nil {
		key = primary.selectedCore.scoreboardSensorKey()
	}
	board, err := missionScoreboardForSensor(key, board)
	if err != nil {
		primary.mu.Unlock()
		return err
	}
	if core := primary.selectedCore; core != nil {
		if !keyedRoster && board.Players != nil && len(*board.Players) != 0 {
			(*board.Players)[0].CharacterKey = resourcePointer(core.Join.Identity.CharacterKey)
		}
		if core.MissionAuthority == nil {
			core.MissionAuthority = map[StorySensorKey]missionSensorState{}
		}
		if old, ok := core.MissionAuthority[key].(ActivityScoreboard); ok {
			board.gameplayClock = old.gameplayClock
			board.ClockReference = old.ClockReference
			board.Teams = old.Teams
			if old.Players != nil && board.Players != nil && len(*board.Players) != 0 {
				own := &(*board.Players)[0]
				for _, prior := range *old.Players {
					matched := prior.CharacterKey != nil && own.CharacterKey != nil && *prior.CharacterKey == *own.CharacterKey
					legacy := len(*old.Players) == 1 && prior.CharacterKey == nil
					if matched || legacy {
						own.Rewards = prior.Rewards
						break
					}
				}
			}
		}
		core.MissionAuthority[key] = board
	}
	// The raid's common registry differs from the story registry. Admission
	// owns that binding; statistics and retained authority must use the same key.
	// Supply every supported counter so scene resets cannot revive old values.
	wireBoard := board
	if !keyedRoster {
		players := append([]ActivityScoreboardPlayer(nil), (*board.Players)...)
		players[0].CharacterKey, players[0].Rewards = nil, nil
		wireBoard = ActivityScoreboard{Players: &players}
	}
	record, err := wireBoard.marshal(false)
	if err != nil {
		primary.mu.Unlock()
		return err
	}
	body, err := buildMissionRecordBody(key, record.Data, record.Bits)
	if err != nil {
		primary.mu.Unlock()
		return err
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
