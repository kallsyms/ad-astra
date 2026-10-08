package investment

// ActivityCheckpointPolicy binds durable character progress to the retail
// Director's ordered checkpoint flags. Normal and Hard have separate saves.
// 80a60d9f/808017f8 supplies these six entries; ordinal0 is the entrance,
// followed by the five named scenario phases (notes/crotas-end.md).
type ActivityCheckpointPolicy struct {
	Activity     string
	HistorySlots []int
	Weekly       bool
}

var activityCheckpointPolicies = []ActivityCheckpointPolicy{
	{"crotas-end", []int{477, 478, 479, 480, 481, 482}, true},
	{"crotas-end-hard", []int{483, 484, 485, 486, 487, 488}, true},
}

func ActivityCheckpointPolicies() []ActivityCheckpointPolicy {
	out := make([]ActivityCheckpointPolicy, len(activityCheckpointPolicies))
	for i, p := range activityCheckpointPolicies {
		out[i] = p
		out[i].HistorySlots = append([]int(nil), p.HistorySlots...)
	}
	return out
}

func CheckpointPolicy(activity string) (ActivityCheckpointPolicy, bool) {
	for _, p := range ActivityCheckpointPolicies() {
		if p.Activity == activity {
			return p, true
		}
	}
	return ActivityCheckpointPolicy{}, false
}
