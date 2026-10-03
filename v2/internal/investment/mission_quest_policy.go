package investment

// MissionQuestObjective is a supported server event binding. Authored objective
// identifiers name complete_cosmo0/1/2 and the quest catalog supplies membership
// and targets; neither recovers a general retail completion predicate engine.
type MissionQuestObjective struct {
	RawKind       uint16
	ObjectiveHash uint32
}

func SupportedMissionQuestObjective(activity string) (MissionQuestObjective, bool) {
	switch activity {
	case "restoration":
		return MissionQuestObjective{RawKind: 0x98b5, ObjectiveHash: 726714903}, true
	case "dark-within":
		return MissionQuestObjective{RawKind: 0x98b7, ObjectiveHash: 2024917207}, true
	case "warmind":
		return MissionQuestObjective{RawKind: 0x98b7, ObjectiveHash: 2024917204}, true
	default:
		return MissionQuestObjective{}, false
	}
}
