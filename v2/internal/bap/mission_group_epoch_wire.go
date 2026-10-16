package bap

import "fmt"

type missionJoinWireState struct {
	group       *missionGroup
	room        *missionReplicationRoom
	core        *selectedAccountCore
	newBaseline bool
}

// The first S04 enters this connection's serial writer before the manager is
// eligible for next-only epoch barriers. Sampling the room and registering that
// eligibility under the same lock as crossing reservation closes both orderings:
// an earlier baseline receives the next barrier; a later one starts at it.
func (s *Session) prepareMissionJoinWireRows(rows []SelectedAccountResponse) (*missionJoinWireState, error) {
	g, room := s.missionGroupRoom()
	if g == nil || room == nil {
		return nil, nil
	}
	s.mu.Lock()
	core, epoch := s.selectedCore, s.towerBubble.epoch
	s.mu.Unlock()
	if core == nil || core.MissionGroup != g {
		return nil, nil
	}
	state := &missionJoinWireState{group: g, room: room, core: core}
	var joins []int
	for index, row := range rows {
		if row.RowKind == 4 {
			if _, err := ParseSelectedAccountJoinResult(row.Body); err != nil {
				return nil, err
			}
			joins = append(joins, index)
		}
	}
	if len(joins) == 0 {
		return state, nil
	}
	g.mu.Lock()
	if room.cores[s] != core {
		g.mu.Unlock()
		return nil, fmt.Errorf("mission join writer lost exact admission")
	}
	state.newBaseline = room.epochReady[s] != core
	if state.newBaseline && room.entityEpoch != nil {
		epoch = *room.entityEpoch
	}
	if room.epochReady == nil {
		room.epochReady = make(map[*Session]*selectedAccountCore)
	}
	room.epochReady[s] = core
	g.mu.Unlock()
	for _, index := range joins {
		result, _ := ParseSelectedAccountJoinResult(rows[index].Body)
		result.ReplicationEpoch = epoch
		body, err := result.Marshal()
		if err != nil {
			s.failMissionJoinWireRows(state)
			return nil, err
		}
		rows[index].Body = body
	}
	return state, nil
}

func (s *Session) failMissionJoinWireRows(state *missionJoinWireState) {
	if state == nil || !state.newBaseline {
		return
	}
	state.group.mu.Lock()
	if state.room.epochReady[s] == state.core {
		delete(state.room.epochReady, s)
	}
	state.group.mu.Unlock()
}

// Epoch observations are synchronous with the serial writer. A repeated C03
// then uses the last written local epoch even if a crossing barrier is queued.
// Failed writes never advance the native manager's baseline.
func (s *Session) commitMissionJoinWireRows(state *missionJoinWireState, rows []SelectedAccountResponse) {
	if state == nil {
		return
	}
	s.mu.Lock()
	if s.selectedCore != state.core || s.closed.Load() {
		s.mu.Unlock()
		return
	}
	epochChanged := false
	for _, row := range rows {
		switch row.RowKind {
		case 4:
			if result, err := ParseSelectedAccountJoinResult(row.Body); err == nil {
				s.towerBubble.epoch = result.ReplicationEpoch
				epochChanged = true
			}
		case 0x2a, 0x17, 0x18:
			s.towerBubble.observe(row)
			epochChanged = true
		case SASensorAuthUpdate:
			if len(row.Body) != 0 {
				s.towerBubble.sensorEpoch = row.Body[0]
			}
		}
	}
	epoch := s.towerBubble.epoch
	s.mu.Unlock()
	if epochChanged {
		state.group.mu.Lock()
		// Solo controls use the existing entity machine. Retain its room epoch
		// too, so a later authenticated participant enters the current manager.
		if len(state.group.participants) == 1 && state.room.cores[s] == state.core {
			state.room.entityEpoch = resourcePointer(epoch)
		}
		state.group.mu.Unlock()
	}
}
