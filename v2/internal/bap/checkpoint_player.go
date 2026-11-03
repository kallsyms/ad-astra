package bap

import (
	"context"
	"fmt"
)

// July27 primary9799/9839 initialize all sixteen player sensors, common state
// and the timer. Scene filtering must be followed by owned replacements: even
// unassigned player slots participate in the client's initial-sensor barrier.
func checkpointResetPlayer(key uint64) initialSensorRecord {
	authority := initialPlayerSensorState(key)
	sensed := initialPlayerSensorState(0)
	sensed.Unknown6E = 0
	record, err := (PlayerSensorRecord{Reset: true, Authority: &authority, Sense: &PlayerSensorObservation{Reset: true, State: &sensed}}).marshal()
	if err != nil {
		panic(err)
	} // Fixed constructor fields are inside native bounds.
	return record
}

func checkpointPlayerRecords(layout ActivityAdmissionLayout, key uint64, stats missionStats, resume *initialSensorRecord) ([]orderedInitialSensorRecord, error) {
	var characters [20]uint64
	characters[0] = key
	return checkpointPlayerRecordsForGroup(layout, characters, 0, stats, resume)
}

func checkpointPlayerRecordsForGroup(layout ActivityAdmissionLayout, characters [20]uint64, slot int, stats missionStats, resume *initialSensorRecord) ([]orderedInitialSensorRecord, error) {
	if slot < 0 || slot >= layout.PlayerSlots || slot >= len(characters) {
		return nil, fmt.Errorf("invalid checkpoint player slot")
	}
	key := characters[slot]
	if key == 0 {
		return nil, fmt.Errorf("missing checkpoint character key")
	}
	var out []orderedInitialSensorRecord
	add := func(family, index int, record initialSensorRecord) {
		out = append(out, orderedInitialSensorRecord{StorySensorKey{layout.Registry, family, index}, record})
	}
	active := checkpointResetPlayer(key)
	empty := checkpointResetPlayer(0)
	if resume != nil {
		decoded, err := parsePlayerSensorRecord(*resume)
		if err != nil || decoded.Authority == nil || decoded.Authority.CharacterKey != key || decoded.Authority.Unknown44 != 1 || decoded.Sense != nil {
			return nil, fmt.Errorf("invalid checkpoint owned resume record")
		}
		active = *resume
		data, bits := emptyAdmittedPlayerRecord()
		empty = initialSensorRecord{data, bits}
	}
	party := false
	for index, character := range characters {
		party = party || index != slot && character != 0
	}
	for index := range layout.PlayerSlots {
		if index == slot {
			add(12, layout.FirstPlayer+index, active)
		} else if resume == nil {
			add(12, layout.FirstPlayer+index, checkpointResetPlayer(characters[index]))
		} else if !party {
			add(12, layout.FirstPlayer+index, empty)
		}
	}
	if resume == nil {
		common, bits, err := initialMissionScoreboardForSensor(StorySensorKey{layout.Registry, 15, layout.Scoreboard}, key, stats)
		if err != nil {
			return nil, err
		}
		add(15, layout.Scoreboard, initialSensorRecord{common, bits})
		timer, bits := inactivePlayerTimerRecord()
		add(17, layout.Timer, initialSensorRecord{timer, bits})
	}
	return out, nil
}

// Merge only generated owned records after validating the whole scene. Keep
// its epoch/map/clock/start bit and unrelated authoritative records unchanged.
func checkpointAppendPlayers(layout ActivityAdmissionLayout, body []byte, records []orderedInitialSensorRecord) ([]byte, error) {
	parsed, err := parseSensorInitializationRecords(body)
	if err != nil {
		return nil, err
	}
	seen := make(map[StorySensorKey]bool, len(parsed.Records)+len(records))
	for _, r := range parsed.Records {
		seen[r.Key] = true
	}
	for _, r := range records {
		player := r.Key.Variant == 12 && r.Key.Index >= layout.FirstPlayer && r.Key.Index < layout.FirstPlayer+layout.PlayerSlots
		common := r.Key.Variant == 15 && r.Key.Index == layout.Scoreboard || r.Key.Variant == 17 && r.Key.Index == layout.Timer
		if r.Key.Key != layout.Registry || !(player || common) || seen[r.Key] || r.Bits <= 0 || r.Bits > len(r.Data)*8 {
			return nil, fmt.Errorf("invalid checkpoint player supplement %+v", r.Key)
		}
		seen[r.Key] = true
	}
	all := append(append([]orderedInitialSensorRecord(nil), parsed.Records...), records...)
	return marshalSensorStream(parsed.Header, all)
}

// Caller holds a.mu; use the launch owner and persisted game counters, never
// a captured character/score or the newly selected character of another launch.
func checkpointOwnedPlayerState(ctx context.Context, a *activityInstance, s *Session) (uint64, missionStats, error) {
	var stats missionStats
	if a == nil || a.game == nil || s == nil || s.server == nil || s.server.Store == nil {
		return 0, stats, fmt.Errorf("checkpoint player store unavailable")
	}
	account, character, err := s.accountProjectionState(ctx)
	if err != nil {
		return 0, stats, err
	}
	if a.owner != account.ID+"/"+character.ID || character.AccountID != account.ID {
		return 0, stats, fmt.Errorf("checkpoint character ownership changed")
	}
	key, err := parseHexUint64(character.RuntimeKeyHex)
	if err != nil || key == 0 {
		return 0, stats, fmt.Errorf("invalid checkpoint character key")
	}
	stats, err = a.participantMissionStats(a.game.Snapshot().State, len(a.missionParticipants()) > 1)
	if err != nil {
		return 0, stats, err
	}
	return key, stats, nil
}

func checkpointCurrentPlayerRecords(ctx context.Context, a *activityInstance, s *Session, layout ActivityAdmissionLayout, resume *initialSensorRecord) ([]orderedInitialSensorRecord, error) {
	key, stats, err := checkpointOwnedPlayerState(ctx, a, s)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	core := s.selectedCore
	if core == nil {
		s.mu.Unlock()
		return nil, errStoryStreamPending
	}
	characters, slot := core.missionPlayerCharacters(), core.MissionGroupSlot
	board, haveBoard := core.MissionAuthority[core.scoreboardSensorKey()].(ActivityScoreboard)
	s.mu.Unlock()
	if slot < 0 || slot >= len(characters) || characters[slot] != key {
		return nil, fmt.Errorf("checkpoint local player binding changed")
	}
	records, err := checkpointPlayerRecordsForGroup(layout, characters, slot, stats, resume)
	if err != nil || resume != nil || a.checkpoint.party == nil || !haveBoard {
		return records, err
	}
	// Shared resets retain all participants' earned statistics, not another
	// participant's aggregate copied into this account's own scoreboard slot.
	for index := range records {
		if records[index].Key.Variant == 15 {
			records[index].initialSensorRecord, err = board.marshal(true)
		}
	}
	return records, err
}

// These inputs belong only to one armed operation. C11 unload invalidates its
// previous content, and C06 may precede or follow the new ordinal independently.
type checkpointPlayerAdmission struct {
	ordinal  *int32
	core     []byte
	sequence uint32
}

func (p *checkpointPlayerAdmission) observe(playerKey StorySensorKey, kind SelectedAccountKind, body []byte) {
	p.observeEpoch(playerKey, kind, body, nil)
}

func (p *checkpointPlayerAdmission) observeEpoch(playerKey StorySensorKey, kind SelectedAccountKind, body []byte, epoch *byte) {
	switch kind {
	case SAActivityClientRequestRefresh:
		refresh, err := ParseActivityClientRefresh(body)
		if err != nil {
			return
		}
		ordinal := refresh.MapBubbleIndex
		p.ordinal = nil
		if ordinal < 0 {
			p.core = nil
			p.sequence = 0
			return
		}
		p.ordinal = &ordinal
	case SAKind06:
		sense, err := DecodeStorySense(body)
		if err != nil || epoch != nil && byte(sense.Prefix>>1) != *epoch {
			return
		}
		for _, r := range sense.Records {
			if r.Sensor != playerKey || len(r.PlayerCore) != 9 || r.Sequence <= p.sequence {
				continue
			}
			p.core = append([]byte(nil), r.PlayerCore...)
			p.sequence = r.Sequence
		}
	}
}

func (p checkpointPlayerAdmission) ready() bool {
	if p.ordinal == nil || len(p.core) != 9 || p.sequence == 0 {
		return false
	}
	r := newBubbleReader(p.core)
	core := readPlayerCore(r)
	// This is the existing owned-life readiness condition. Unknown0A keeps
	// its raw name; its incident-correlated meaning is not a general getter.
	return r.err == nil && core.ContentOrdinal == *p.ordinal && core.DefinitionHash == EmptyDefinitionHash &&
		core.Ready() && core.Started() && !core.Unknown0A
}

// C11 and F12 agreement is necessary but cannot borrow a different loaded map.
// The armed Current is the immutable target for this checkpoint operation.
func (c *checkpointSession) playerReady() bool {
	return c.state != nil && c.player.ready() && *c.player.ordinal == c.state.current.Index>>3
}

func checkpointResumePlayer(ctx context.Context, s *Session, p checkpointPlayerAdmission, key uint64) (initialSensorRecord, error) {
	if !p.ready() {
		return initialSensorRecord{}, fmt.Errorf("checkpoint player admission incomplete")
	}
	_, character, err := s.accountProjectionState(ctx)
	if err != nil {
		return initialSensorRecord{}, err
	}
	current, err := parseHexUint64(character.RuntimeKeyHex)
	if err != nil || current != key {
		return initialSensorRecord{}, fmt.Errorf("checkpoint resume character changed")
	}
	values, _, err := loadCharacterProgressions(ctx, s.server.Store, character)
	if err != nil {
		return initialSensorRecord{}, err
	}
	fractionalLevel := float32(character.Level) + storedLevelFraction(values)
	metric := characterEffectiveRank(fractionalLevel, character.Light)
	data, bits, err := buildAdmittedPlayerRecord(p.core, *p.ordinal, key, metric)
	return initialSensorRecord{data, bits}, err
}
