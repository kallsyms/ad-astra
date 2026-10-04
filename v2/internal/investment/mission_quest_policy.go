package investment

// MissionQuestObjective is a supported server event binding. Authored objective
// identifiers name complete_cosmo0/1/2 and the quest catalog supplies membership
// and targets; neither recovers a general retail completion predicate engine.
type MissionQuestObjective struct {
	RawKind       uint16 `json:"rawKind"`
	ObjectiveHash uint32 `json:"objectiveHash"`
}

func SupportedMissionQuestObjective(activity string) (MissionQuestObjective, bool) {
	policy, ok := MissionRewardByKind(activity)
	if !ok || policy.QuestObjective == nil {
		return MissionQuestObjective{}, false
	}
	return *policy.QuestObjective, true
}
