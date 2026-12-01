package bap

import "github.com/kallsyms/ad-astra/internal/bapwire"

// The actual wire identity scopes the baseline, including character switches.
// No database level is substituted for state successfully sent to this client.
type missionWorldLevelKey struct {
	parent, character uint64
}

func (s *Session) publishedMissionLevel(key missionWorldLevelKey) (int, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	level, ok := s.publishedMissionLevels[key]
	return level, ok
}

// Called only after the complete transport write succeeds. Unrelated or
// unsupported rows do not create a baseline. Initial and later full p0 records
// refresh the same entry; sparse fractional updates leave it unchanged.
func (s *Session) observePublishedMissionLevels(payload []byte) {
	if s.role != "main" {
		return
	}
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		return
	}
	for _, parent := range list.Parents {
		if parent.Type != ResourceParentWorld {
			continue
		}
		for _, child := range parent.Children {
			if child.Token != worldCharacterChecksum(s.activityBuild()) {
				continue
			}
			level, present := missionWorldIntegerLevelForBuild(child.Body, s.activityBuild())
			if !present {
				continue
			}
			s.mu.Lock()
			if s.publishedMissionLevels == nil {
				s.publishedMissionLevels = make(map[missionWorldLevelKey]int)
			}
			s.publishedMissionLevels[missionWorldLevelKey{parent.Key, child.Key}] = level
			s.mu.Unlock()
		}
	}
}

func missionWorldIntegerLevel(body []byte) (int, bool) {
	return missionWorldIntegerLevelForBuild(body, bapwire.ClientBuildPS3)
}

func missionWorldIntegerLevelForBuild(body []byte, build bapwire.ClientBuild) (int, bool) {
	r := newBubbleReader(body)
	r.build = build
	root, err := scanSelectedSchema(r, SchemaWorldCharacter, -1, 0)
	if err != nil || !root[3].Present {
		return 0, false
	}
	r.Position = root[3].Start + 1
	fields, err := scanSelectedSchema(r, SchemaCharacterBuild, -1, 0)
	if err != nil || !fields[0].Present {
		return 0, false
	}
	level := int(int32(uint32(readMSBUintBits(body, fields[0].Start+1, 32)) ^ 0x80000000))
	return level, level >= 1 && level <= 40
}
